package eeslism

/*
出力ファイル(.es)の読み取り(Go 独自。C版に対応するものは無い)。

計算結果は .es ファイル(EntryOptions.Output)に書かれる。ReadES はそれを読み、
欄の名前で時系列を取り出せる表(ESTable)にする。.es を手で解析しなくて済むようにするためのもの。

	out := eeslism.NewMemOutput()
	err := eeslism.Run(ctx, b, eeslism.EntryOptions{Output: out, Name: "case"})
	rm, err := out.Table("case_rm.es")
	tr, _ := rm.Series("Living_Tr") // 室温の時系列
	for i, tm := range rm.Times() { fmt.Println(tm.Month, tm.Day, tm.Time, tr[i]) }

対応する書式(doc/library_api_design.md「計算結果の取り出し」):

  - ES 形式: 1行目が "_rm#" のような種別で始まり、-cat の一覧・"#"・欄の宣言
    ("名前 種別 書式" の3つ組。_sc.es のように複数行に分かれてよい)・時刻ごとのレコード
    (時刻の行 + 値。値は複数行に分かれてよい)・"-999" で終わるもの。
    時刻別の _rm.es・_sc.es、日別の _dr.es・_dc.es、月別の _mr.es・_mc.es、月-時刻別の _mt.es、
    要素別熱損失の _dqe.es・_rqe.es が該当する。
  - 表形式: 表題の行・数の行の後に、タブ区切りの見出し行("Mon Day Time ..." や
    "Mo Nd ...")と値の行が続くもの。_wd.es・_dwd.es・_mwd.es(気象)、_sf.es・_dsf.es
    (室内表面)・_sfa.es・_sfq.es・_rq.es・_dqr.es 等が該当する。見出しの Mon/Mo・Day/Nd・
    Time/time/tt は時刻(Times)になり、欄の名前には含めない。_sf.es の室名の欄のように
    見出しの区切りとしてだけある欄は、値が空(Series では NaN)の欄として含める。

欄の名前は一意とは限らない(C版の出力のまま。ESTable.Names 参照)。C版の出力そのものが
宣言と値の数で食い違っているファイル(DESI の日集計 _dc.es: 宣言 68 欄・値 70 個)はエラーになる。

それ以外の書式(_re.es・_sp.es・_tk.es・_pm.es・_wl.es・_wk.es・_bdh.es 等。欄の名前を持たない
もの)はエラー(ErrESFormat を包んだもの)を返す。
*/

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"strconv"
	"strings"
)

// ErrESFormat は ReadES が読めない書式・壊れた .es のときに返すエラー(errors.Is で判定する)。
var ErrESFormat = errors.New("eeslism: .es の書式を解釈できません")

// ESTime は .es の1レコードの時刻。ファイルの種類によって持たない欄は 0 になる。
type ESTime struct {
	Month int     // 月
	Day   int     // 日(月-時刻別 _mt.es・月別では表に書かれていなければ 0)
	Time  float64 // 時刻。.es と同じく 時 + 分/100(1.00 は 1:00、0.30 は 0:30、24.00 は 24:00)。日別・月別では 0
}

/*
ESTable は .es ファイル1つ分の表(ReadES の結果)。欄の名前で時系列を取り出す。

値の i 番目は Times()[i] の時刻のもの。値は .es に書かれた数値そのもの(書式で丸められた値)。
*/
type ESTable struct {
	// Kind は ES 形式の種別("_rm"・"_sc"・"_dc" 等。1行目の "#" より前)。表形式では ""。
	Kind string
	// Title は表題(ES 形式の -t、表形式の1行目。末尾の ";" と前後の空白を除いたもの)。
	Title string
	// TimeMode は時刻の欄の並び("MDT"・"MD"・"MT" 等。ES 形式の -tmid。表形式では見出しから
	// "M"・"D"・"T" を並べたもの)。
	TimeMode string

	names []string
	types []string // ES 形式の欄の種別(t・x・q 等)。表形式では ""
	index map[string]int
	cols  [][]string // cols[欄][レコード]
	times []ESTime
	units map[string]string // ES 形式の -u(種別 → 単位)
}

// Names は欄の名前を .es の並び順で返す(新しいスライス)。C版の出力には同じ名前の欄が
// ありうる(_sf.es の室ごとの "0-E_Ts" 等)ので、名前は一意とは限らない。同じ名前の2つ目以降の
// 欄は SeriesAt / StringsAt に Names での位置を渡して取り出す。
func (t *ESTable) Names() []string { return append([]string(nil), t.names...) }

// Len はレコード(時刻)の数を返す。
func (t *ESTable) Len() int { return len(t.times) }

// Times は各レコードの時刻を返す(新しいスライス)。
func (t *ESTable) Times() []ESTime { return append([]ESTime(nil), t.times...) }

// Series は欄 name の時系列を数値で返す(新しいスライス)。数値でない値
// (制御の欄の "F"・"-"、見出しの区切りの空の欄等)は NaN。name が無ければ nil, false。
// 同じ名前の欄が複数あれば最初のもの。
func (t *ESTable) Series(name string) ([]float64, bool) {
	i, ok := t.index[name]
	if !ok {
		return nil, false
	}
	return t.SeriesAt(i), true
}

// SeriesAt は Names()[i] の欄の時系列を数値で返す(新しいスライス。Series 参照)。
// i が範囲外なら panic する。
func (t *ESTable) SeriesAt(i int) []float64 {
	col := t.cols[i]
	v := make([]float64, len(col))
	for k, s := range col {
		v[k] = esParseFloat(s)
	}
	return v
}

// Strings は欄 name の時系列を .es に書かれた文字列のまま返す(新しいスライス)。
// name が無ければ nil, false。同じ名前の欄が複数あれば最初のもの。
func (t *ESTable) Strings(name string) ([]string, bool) {
	i, ok := t.index[name]
	if !ok {
		return nil, false
	}
	return t.StringsAt(i), true
}

// StringsAt は Names()[i] の欄の時系列を文字列のまま返す(新しいスライス)。
// i が範囲外なら panic する。
func (t *ESTable) StringsAt(i int) []string { return append([]string(nil), t.cols[i]...) }

// Unit は欄 name の単位を返す(ES 形式の -u で種別に対応付けられたもの。"C"・"W"・"kg/kg" 等)。
// 単位の宣言が無い種別・表形式・name が無いときは ""。
func (t *ESTable) Unit(name string) string {
	i, ok := t.index[name]
	if !ok || t.types[i] == "" {
		return ""
	}
	return t.units[t.types[i]]
}

// Table は出力ファイル name を ReadES で読む(MemOutput.File と同じ名前で指定する)。
// ファイルが無ければ fs.ErrNotExist を包んだエラーを返す。
func (m *MemOutput) Table(name string) (*ESTable, error) {
	b, ok := m.File(name)
	if !ok {
		return nil, fmt.Errorf("eeslism: 出力 %s がありません: %w", name, fs.ErrNotExist)
	}
	t, err := ReadES(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

// ReadES は .es ファイルを読んで表にする。対応する書式はファイル先頭のコメント参照。
// 読めない書式・壊れた内容なら ErrESFormat を包んだエラーを返す。
func ReadES(r io.Reader) (*ESTable, error) {
	var lines []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 64*1024*1024)
	for sc.Scan() {
		lines = append(lines, strings.TrimRight(sc.Text(), "\r"))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("%w: 空のファイル", ErrESFormat)
	}
	if first := strings.TrimSpace(lines[0]); strings.HasPrefix(first, "_") && strings.HasSuffix(first, "#") {
		return readESFormat(lines)
	}
	return readESTabular(lines)
}

// esFormatErr は ES 形式の解釈の失敗(行番号は1始まり)。
func esFormatErr(line int, format string, a ...any) error {
	return fmt.Errorf("%w: %d 行目: %s", ErrESFormat, line, fmt.Sprintf(format, a...))
}

// esToken は欄の宣言のトークン1つ(行番号はエラーの表示用)。
type esToken struct {
	s    string
	line int
}

// readESFormat は ES 形式("_xx#" で始まるもの)を読む。
func readESFormat(lines []string) (*ESTable, error) {
	t := &ESTable{Kind: strings.TrimSuffix(strings.TrimSpace(lines[0]), "#"), units: map[string]string{}}

	// 見出し("#" の行まで)
	i := 1
	for ; i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		if l == "#" {
			break
		}
		key, val, _ := strings.Cut(l, " ")
		val = strings.TrimSpace(val)
		switch key {
		case "-t":
			t.Title = strings.TrimSpace(strings.TrimSuffix(val, ";"))
		case "-tmid":
			t.TimeMode = val
		case "-u":
			for _, u := range strings.Fields(val) {
				if typ, unit, ok := strings.Cut(u, "_"); ok {
					t.units[typ] = unit
				}
			}
		}
	}
	if i >= len(lines) {
		return nil, esFormatErr(len(lines), `"#" の行がありません`)
	}
	if t.TimeMode == "" {
		return nil, esFormatErr(1, "-tmid がありません")
	}
	ntime := len(t.TimeMode)

	// 欄の宣言(名前 種別 書式 の3つ組)。すべて数値の行(最初の時刻の行)の手前まで
	var toks []esToken
	recStart := -1
	for i++; i < len(lines); i++ {
		f := strings.Fields(lines[i])
		if len(f) == 0 {
			continue
		}
		if esAllNumeric(f) {
			recStart = i
			break
		}
		for _, s := range f {
			toks = append(toks, esToken{s: s, line: i + 1})
		}
	}
	names, types, err := esParseDecls(toks)
	if err != nil {
		return nil, err
	}
	t.names, t.types = names, types
	t.buildIndex()
	t.cols = make([][]string, len(names))
	if recStart < 0 {
		return t, nil // レコードが無い(期間外など)
	}

	// レコード: 時刻の行(ntime 個だけ)+ 値 len(names) 個(1行以上。レコードの境目は行の境目)。
	// "-999" で終わる
	nv := len(names)
	got := nv // 今のレコードで読んだ値の数(nv なら次は時刻の行)
	for ; i < len(lines); i++ {
		f := strings.Fields(lines[i])
		if len(f) == 0 {
			continue
		}
		if got < nv {
			if got+len(f) > nv {
				return nil, esFormatErr(i+1, "レコードの値の数が欄の数(%d)と合いません", nv)
			}
			for _, v := range f {
				t.cols[got] = append(t.cols[got], v)
				got++
			}
			continue
		}
		if f[0] == "-999" {
			break
		}
		if len(f) != ntime {
			return nil, esFormatErr(i+1, "時刻の行(%d 個)ではありません(欄 %d 個)", ntime, nv)
		}
		var tm ESTime
		for k, v := range f {
			x, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return nil, esFormatErr(i+1, "時刻 %q が数値ではありません", v)
			}
			switch t.TimeMode[k] {
			case 'M':
				tm.Month = int(x)
			case 'D':
				tm.Day = int(x)
			case 'T':
				tm.Time = x
			}
		}
		t.times = append(t.times, tm)
		got = 0
	}
	if got < nv {
		return nil, esFormatErr(len(lines), "最後のレコードの値が欄の数(%d)に足りません", nv)
	}
	return t, nil
}

// esParseDecls は欄の宣言のトークン列("名前 種別 書式" の並び)から名前と種別を取り出す。
// 書式(1文字)の直後に次の名前が空白なしで続いているもの(C版の出力にある。例: HCLD の
// 水系統 "X_Ql q fX_cw c c")は、書式の1文字と次の名前に分ける。
func esParseDecls(toks []esToken) (names, types []string, err error) {
	for p := 0; p < len(toks); {
		if p+2 >= len(toks) {
			return nil, nil, esFormatErr(toks[p].line, "欄の宣言 %q が「名前 種別 書式」になっていません", toks[p].s)
		}
		names = append(names, toks[p].s)
		types = append(types, toks[p+1].s)
		if f := toks[p+2].s; len(f) > 1 {
			// 書式と次の名前がつながっている
			toks[p+2].s = f[1:]
			p += 2
			continue
		}
		p += 3
	}
	return names, types, nil
}

// buildIndex は名前の索引を作る。同じ名前が2回以上あれば最初の欄を指す
// (C版の出力には同じ名前の欄がある。_sf.es の室ごとの "0-E_Ts"、DESI の日集計の "_Ht" 等)。
func (t *ESTable) buildIndex() {
	t.index = make(map[string]int, len(t.names))
	for i := len(t.names) - 1; i >= 0; i-- {
		t.index[t.names[i]] = i
	}
}

// readESTabular は表形式(タブ区切りの見出し行を持つもの)を読む。
func readESTabular(lines []string) (*ESTable, error) {
	t := &ESTable{Title: strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(lines[0]), ";"))}

	// 見出し行: 最初の欄が Mon / Mo の行(表題・数の行の後)
	h := -1
	for i := 0; i < len(lines) && i < 8; i++ {
		f := strings.Split(lines[i], "\t")
		if strings.TrimSpace(f[0]) == "Mon" || strings.TrimSpace(f[0]) == "Mo" {
			h = i
			break
		}
	}
	if h < 0 {
		return nil, fmt.Errorf("%w: ES 形式でも表形式(Mon/Mo で始まる見出し行)でもありません", ErrESFormat)
	}
	header := esSplitTabs(lines[h])
	var timeCols []int
	var valCols []int
	for k, n := range header {
		switch n {
		case "Mon", "Mo":
			t.TimeMode += "M"
			timeCols = append(timeCols, k)
		case "Day", "Nd":
			t.TimeMode += "D"
			timeCols = append(timeCols, k)
		case "Time", "time", "tt":
			t.TimeMode += "T"
			timeCols = append(timeCols, k)
		default:
			valCols = append(valCols, k)
		}
	}

	var rows [][]string
	for i := h + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		if strings.TrimSpace(lines[i]) == "-999" {
			break
		}
		f := esSplitTabs(lines[i])
		if len(f) > len(header) {
			// 末尾の空の欄だけなら許す
			for _, s := range f[len(header):] {
				if s != "" {
					return nil, esFormatErr(i+1, "値の数(%d)が見出しの欄の数(%d)より多い", len(f), len(header))
				}
			}
			f = f[:len(header)]
		}
		if len(f) < len(header) {
			return nil, esFormatErr(i+1, "値の数(%d)が見出しの欄の数(%d)より少ない", len(f), len(header))
		}
		var tm ESTime
		for k, c := range timeCols {
			v, err := strconv.ParseFloat(f[c], 64)
			if err != nil {
				return nil, esFormatErr(i+1, "時刻 %q が数値ではありません", f[c])
			}
			switch t.TimeMode[k] {
			case 'M':
				tm.Month = int(v)
			case 'D':
				tm.Day = int(v)
			case 'T':
				tm.Time = v
			}
		}
		t.times = append(t.times, tm)
		rows = append(rows, f)
	}

	for _, c := range valCols {
		col := make([]string, len(rows))
		for r, f := range rows {
			col[r] = f[c]
		}
		t.names = append(t.names, header[c])
		t.types = append(t.types, "")
		t.cols = append(t.cols, col)
	}
	t.buildIndex()
	return t, nil
}

// esSplitTabs はタブで区切り、各欄の前後の空白を除く。行末のタブによる最後の空の欄は除く。
func esSplitTabs(l string) []string {
	f := strings.Split(l, "\t")
	for k := range f {
		f[k] = strings.TrimSpace(f[k])
	}
	if n := len(f); n > 0 && f[n-1] == "" {
		f = f[:n-1]
	}
	return f
}

// esAllNumeric は f がすべて数値か。
func esAllNumeric(f []string) bool {
	for _, s := range f {
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return false
		}
	}
	return true
}

// esParseFloat は .es の値を数値にする。C の printf の非数(nan・-nan)・無限大(inf・-inf)も読む。
// 数値でなければ NaN。
func esParseFloat(s string) float64 {
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return v
	}
	return math.NaN() // "-nan"(strconv は符号付きの nan を読まない)・制御の欄の "F"・"-" 等
}
