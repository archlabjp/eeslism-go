package eeslism

import (
	"bufio"

	"fmt"
	"io"
	"strconv"
	"strings"
)

/*
esondat (Energy Simulation Output Data Input)

この関数は、建物のエネルギーシミュレーション結果ファイルから、
ヘッダー情報（タイトル、気象データファイル名、時間ID、単位、データ数など）を読み込み、
対応する構造体（`ESTL`）に格納します。

建築環境工学的な観点:
  - **シミュレーション結果のメタデータ**: シミュレーション結果を正確に解釈し、
    他のシミュレーションと比較するためには、
    その結果がどのような条件で得られたものかを示すメタデータが不可欠です。
    この関数は、以下の情報を提供します。
  - `Estl.Title`: シミュレーションのタイトル。
  - `Estl.Wdatfile`: 使用した気象データファイル名。
  - `Estl.Tid`: 入力データ種別（時刻別、日別など）。
  - `Estl.Unit`: 出力データの単位。
  - `Estl.Ntime`, `Estl.dtm`: データ数、計算時間間隔。
  - `Estl.Timeid`: 時刻データの表示形式。
  - `Estl.Flid`: ファイルの識別子。
  - `Estl.Catnm`: 要素カタログ名データ（機器数、データ項目数など）。
  - `Estl.Wdloc`: 地域情報（地名、緯度、経度など）。
  - **出力ファイルの解析**: シミュレーション結果ファイルは、
    通常、特定のフォーマットで記述されています。
    この関数は、そのフォーマットを解析し、
    必要な情報を抽出します。
  - **データ構造の準備**: 読み込んだメタデータに基づいて、
    シミュレーション結果のデータ構造（`TLIST`など）を準備します。

この関数は、建物のエネルギーシミュレーション結果を分析し、
省エネルギー設計、快適性評価、
および運用改善のための意思決定を支援するための重要な役割を果たします。
*/
func esondat(fi io.Reader, Estl *ESTL, ferr msgOut) {
	var i, j, Nparm, Ndat int
	var catnm, C *CATNM

	rs := esRuneScanner(fi)
	Estl.Catnm = nil

	for {
		s, ok := esScanToken(rs)
		if !ok {
			break
		}

		// C版 (`ee/epsinput.c`) のループ条件は
		// `while (fscanf(fi, "%s", s), *s != '#')` で、**先頭が `#`** の
		// トークン(ヘッダ部の終端を示す単独の `#`)で読み取りを終える。
		// なお `_Wdata#` のような**末尾**が `#` のトークンはファイル種別
		// 記号(flid)で、ここでは終端にならない(下の default 参照)。
		// C版は EOF でも `#` が来るまで回り続ける(無限ループ)が、Go 版は抜ける。
		if s[0] == '#' {
			break
		}

		switch s {
		case "-t":
			// fscanf(fi, " %[^;];", s)
			esSkipSpace(rs)
			if t, ok := esScanSet(rs, ';'); ok {
				esScanLiteral(rs, ';')
				Estl.Title = t
			}
		case "-w":
			s, _ = esScanToken(rs)
			Estl.Wdatfile = s
		case "-tid":
			// 時刻別データであることの指定。fscanf(fi, " %c", &Estl->tid)
			esSkipSpace(rs)
			if c, ok := esScanChar(rs); ok {
				Estl.Tid = c
			}
		case "-u":
			i := 0
			for {
				s, ok := esScanToken(rs)
				if !ok || s == ";" {
					break
				}
				Estl.Unit[i] = s
				i++
				Estl.Nunit = i
			}
		case "-Ntime":
			// 項目ごとの全データ数
			Estl.Ntime = esondatInt(rs, s, ferr)
		case "-dtm":
			// 時間間隔 [s]
			Estl.dtm = esondatInt(rs, s, ferr)
		case "-tmid":
			// 時刻データの表示法(MDT 等)
			s, _ = esScanToken(rs)
			Estl.Timeid = s
		case "-cat":
			N := CATNMMAX
			if N > 0 {
				Estl.Catnm = make([]CATNM, N)
			}

			if Estl.Catnm != nil {
				for ss := 0; ss < N; ss++ {
					C = &Estl.Catnm[ss]
					C.Name = ""
					C.N = 0
					C.Ncdata = 0
				}
			}

			Estl.Ndata = 0
			catidx := 0
			for {
				catnm = &Estl.Catnm[catidx]

				s, ok := esScanToken(rs)
				if !ok || s == "*" {
					break
				}
				catnm.Name = s
				catnm.Ncdata = 0
				catnm.N = esondatInt(rs, "-cat "+s, ferr)
				for i = 0; i < catnm.N; i++ {
					// fscanf(fi, "%s %d %d", s, &Nparm, &Ndat)
					esScanToken(rs)
					Nparm = esondatInt(rs, "-cat "+s, ferr)
					Ndat = esondatInt(rs, "-cat "+s, ferr)
					for j = 0; j < Nparm-1; j++ {
						esScanToken(rs)
					}
					Estl.Ndata += Ndat
					catnm.Ncdata += Ndat
				}
				catidx++
			}
		case "-wdloc":
			// 地名。fscanf(fi, "%[^;];", s) は先頭の空白を読み飛ばさない。
			if t, ok := esScanSet(rs, ';'); ok {
				esScanLiteral(rs, ';')
				Estl.Wdloc = t + " ;"
			}
		case "-Ndata":
			// 各時刻ごとのデータ個数
			Estl.Ndata = esondatInt(rs, s, ferr)
		default:
			if s[len(s)-1] == '#' {
				Estl.Flid = s
			} else {
				// C版は警告を出して読み捨てる。Go 版は入力エラー。
				inputErrorExit(ferr, "<esondat>", fmt.Sprintf("%s: VCFILE のデータファイルの見出しに不明な指定があります", s), 1)
			}
		}
	}

	if Estl.Title != "" {
		fmt.Fprintf(ferr.stdout(), "esondat  title=%s\n", Estl.Title)
	}

	if Estl.Title != "" {
		fmt.Fprintf(ferr.stdout(), "esondat  w=%s\n", Estl.Wdatfile)
	}

	fmt.Fprintf(ferr.stdout(), "esondat  tid=%c\n", Estl.Tid)
	fmt.Fprintf(ferr.stdout(), "esondat  Ntime=%d\n", Estl.Ntime)
	fmt.Fprintf(ferr.stdout(), "esondat  tmdt=%s\n", Estl.Timeid)
	fmt.Fprintf(ferr.stdout(), "esondat  flid=%s\n", Estl.Flid)
}

// esondatInt は見出しの整数を読む。読めなければ入力エラーで止める(Go 独自の補助関数。
// C版の fscanf("%d") は読めなくても検査せず、前の値・0 のまま続行する)。
func esondatInt(rs io.RuneScanner, key string, ferr msgOut) int {
	v, ok := esScanInt(rs)
	if !ok {
		inputErrorExit(ferr, "<esondat>", fmt.Sprintf("%s: VCFILE のデータファイルの見出しの値が整数として読めません", key), 1)
	}
	return v
}

/* ----------------------------------------------------------- */

/*
esoint (Energy Simulation Output Data Initialization)

この関数は、シミュレーション結果の各項目（温度、熱量、エネルギーなど）のデータ構造（`TLIST`）を初期化し、
出力形式や集計方法を設定します。

建築環境工学的な観点:
  - **シミュレーション結果の項目定義**: シミュレーション結果は、
    様々な種類のデータ（温度、熱量、エネルギーなど）から構成されます。
    この関数は、各項目のデータ種別（`Vtype`）、データ処理種別（`Stype`）、
    データ型（`Ptype`）を設定し、
    それぞれの項目がどのように集計され、出力されるかを定義します。
  - **データ処理種別の自動判定**: `Tlist.Vtype`に基づいて、
    データ処理種別（`Tlist.Stype`）を自動的に判定します。
    例えば、`H`, `Q`, `E`（積算値）の場合は`'t'`（積算）、
    `t`, `x`, `r`（瞬時値）の場合は`'a'`（平均）と設定します。
  - **出力形式の設定 (fofmt)**:
    `fofmt`関数を呼び出すことで、
    各項目の出力形式（小数点以下の桁数など）を設定します。
    これにより、出力ファイルの可読性を向上させます。
  - **選択項目の設定**: `Estl.Rq`や`Estl.Vreq`に基づいて、
    出力する項目を選択します。
    これにより、ユーザーが関心のある特定のデータのみを抽出できます。

この関数は、建物のエネルギーシミュレーション結果を分析し、
省エネルギー設計、快適性評価、
および運用改善のための意思決定を支援するための重要な役割を果たします。
*/
func esoint(fi io.Reader, err string, Ntime int, Estl *ESTL, _Tlist []TLIST, ferr msgOut) {
	var nm, id string
	var V *rune
	var st int
	var cat *CATNM
	var R *RQLIST
	var n int
	var catIdx = 0

	cat = nil
	R = nil
	V = nil

	// C版は `if (Estl->catnm == NULL) cat = Estl->catnm;` と条件が逆で、
	// ヘッダに `-cat` があると cat が NULL のまま `cat->Ncdata` を参照して
	// SIGSEGV になる(`-cat` 付きの VCFILE データは C版では読めない)。
	// さらに C版の `if (n++ >= cat->Ncdata) { cat++; n = 0; }` は2番目以降の
	// カテゴリに1項目ずつ多く割り当てる。Go 版は意図どおり先頭カテゴリから
	// Ncdata 個ずつ割り当てる(cname は VCFILE の値の参照には使われない)。
	if Estl.Catnm != nil {
		cat = &Estl.Catnm[0]
	}

	rs := esRuneScanner(fi)

	for i := 0; i < Estl.Ndata; i++ {
		Tlist := &_Tlist[i]
		// fscanf(fi, " %[^_]_%s %c %c", nm, id, &Tlist->vtype, &Tlist->ptype)
		//
		// Go の fmt はスキャンセット `%[^_]` を持たないので1指示ずつ再現する。
		// C の fscanf は照合に失敗した時点で止まり、残りの変数は前回の値のまま
		// になる(nm/id は前の項目の値、vtype/ptype は未設定)。
		esSkipSpace(rs)
		if v, ok := esScanSet(rs, '_'); ok {
			nm = v
			if esScanLiteral(rs, '_') {
				if v, ok := esScanToken(rs); ok {
					id = v
					esSkipSpace(rs)
					if c, ok := esScanChar(rs); ok {
						Tlist.Vtype = c
						esSkipSpace(rs)
						if c, ok := esScanChar(rs); ok {
							Tlist.Ptype = c
						}
					}
				}
			}
		}

		switch Tlist.Vtype {
		case 'H', 'Q', 'E', 'q', 'e', 'm':
			Tlist.Stype = 't'
		case 'T', 'X', 'R', 't', 'x', 'r':
			Tlist.Stype = 'a'
		case 'c':
			Tlist.Stype = 'c'
		default:
			// C版は id の末尾文字で判定する(id が空なら直前の文字を読む未定義動作)。
			last := byte(0)
			if len(id) > 0 {
				last = id[len(id)-1]
			}
			switch last {
			case 'n', 'c':
				Tlist.Stype = 'n'
			case 'm', 'h', 'e', 'p':
				Tlist.Stype = 'm'
			default:
				// C版は警告を出して続行し、集計の種類が決まらないまま読む。Go 版は入力エラー。
				s := fmt.Sprintf("%s_%s %c %c: VCFILE のデータファイルの項目の種類が分かりません", nm, id, Tlist.Vtype, Tlist.Ptype)
				inputErrorExit(ferr, "<esoint>", s, 1)
			}
		}

		if Estl.Catnm != nil {
			if n >= cat.Ncdata {
				catIdx++
				cat = &Estl.Catnm[catIdx]
				n = 0
			}
			Tlist.Cname = cat.Name
			n++
		} else {
			Tlist.Cname = "*"
		}

		Tlist.Name = nm
		Tlist.Id = id
		Tlist.Req = false

		if len(Estl.Rq) == 0 && len(Estl.Vreq) == 0 {
			Tlist.Req = true
		} else {
			for j := 0; j < len(Estl.Rq); j++ {
				// C版は `R++` で要求リストを順に見る。
				R = &Estl.Rq[j]
				if (Tlist.Name == R.Name || R.Name == "*") &&
					(Tlist.Id == R.Id || R.Id == "*") {
					Tlist.Req = true
					break
				} else if st = strings.IndexRune(Tlist.Name, ':'); st != -1 {

					if Tlist.Name[:st] == R.Name[:st] && R.Id == "*" {
						Tlist.Req = true
						break
					}
				}
			}

			for j := 0; j < len(Estl.Vreq); j++ {
				V = &Estl.Vreq[j]
				if *V == Tlist.Vtype {
					Tlist.Req = true
					break
				}
			}
		}

		switch Tlist.Ptype {
		case 'f':
			Tlist.Fval = make([]float64, Ntime)
		case 'd':
			Tlist.Ival = make([]int, Ntime)
		case 'c':
			Tlist.Cval = make([]rune, Ntime)
		}

		fofmt(Estl, Tlist)
	}
}

/*
fofmt (Format Output for Simulation Results)

この関数は、シミュレーション結果の各項目（温度、熱量、エネルギーなど）の
出力形式（小数点以下の桁数など）を設定します。

建築環境工学的な観点:
  - **出力の可読性向上**: シミュレーション結果を人間が読みやすく、
    また他の解析ツールで利用しやすいように、
    適切な数値の表示形式を設定します。
    例えば、温度は小数点以下1桁、絶対湿度は小数点以下4桁など、
    データの特性に応じたフォーマットを適用します。
  - **単位の表示**: `Tlist.Unit = Estl.Unit[2]` のように、
    各項目の単位を設定します。
    これにより、出力データの意味を明確にし、
    誤解を防ぎます。

この関数は、建物のエネルギーシミュレーションにおいて、
出力データの品質を向上させるための重要な役割を果たします。
*/
func fofmt(Estl *ESTL, Tlist *TLIST) {
	var fmt string

	switch Tlist.Vtype {
	case 't', 'T':
		// 温度は小数点以下１桁
		fmt = "%8.1f"
	case 'r', 'R':
		// 相対湿度は整数
		fmt = "%8.0f"
	case 'x', 'X':
		// 絶対湿度は小数点以下４桁
		fmt = "%8.4f"
	case 'q', 'e', 'Q', 'E':
		// 熱量は小数点以下1桁
		fmt = "%8.1f"
	case 'H':
		// 積算熱量は整数
		fmt = "%8d"
	case 'h':
		// 発生時刻は整数
		fmt = "%8d"
	case 'm':
		// 最小値は整数
		fmt = "%8d"
	case 'n':
		// 最大値は整数
		fmt = "%04d"
	case 'c':
		fmt = "%c"
	default:
		panic("TLIST.Vtype is wrong. Only 't', 'T', 'r', 'R', 'x', 'X', 'q', 'e', 'Q', 'E")
	}

	Tlist.Fmt = fmt

	// C版 (`ee/epsinput.c`) は `for (j = 0; j < Estl->Nunit; j++)`。
	// `Estl.Unit` は VTYPEMAX 個の枠を持ち、実際に読み込まれた個数は
	// `Nunit` なので、len ではなく Nunit で回さないと未設定の枠
	// (空文字列)を添字参照して panic する。
	for j := 0; j < Estl.Nunit && j < len(Estl.Unit); j++ {
		if Estl.Unit[j] == "" || Estl.Unit[j][0] != byte(Tlist.Vtype) {
			continue
		}
		// C版は一致した添字にかかわらず unit[2] を代入する(C版どおり)。
		if len(Estl.Unit) > 2 {
			Tlist.Unit = Estl.Unit[2]
		}
	}
}

/*
tmdata (Time Data Input for Simulation Results)

この関数は、シミュレーション結果ファイルから、
年、月、日、曜日、時刻などの時間データを読み込み、
対応する構造体（`TMDT`）に格納します。

建築環境工学的な観点:
  - **時間データの同期**: シミュレーション結果は、
    特定の時間軸に沿って生成されます。
    この関数は、結果ファイルから時間データを正確に読み込み、
    シミュレーションの時刻と同期させます。
  - **周期定常計算の考慮**: `perio`パラメータは、
    周期定常計算が行われているかどうかを示します。
    周期定常計算の場合、時間データの読み込み方法が異なる場合があります。
  - **データ読み込みの制御**: `Vcfile.Ic`や`Vcfile.Ad`は、
    ファイル内の読み込み位置を管理し、
    データの欠落や重複を防ぎます。
  - **数値変換**: C版と同じく atoi / atof の意味論(数値として読める
    先頭部分だけを変換し、読めなければ 0)で時刻データを解釈します。

この関数は、建物のエネルギーシミュレーション結果を分析し、
省エネルギー設計、快適性評価、
および運用改善のための意思決定を支援するための重要な役割を果たします。
*/
func tmdata(Vcfile *VCFILE, Tmdt *TMDT, Daytm *DAYTM, perio bool) int {
	fi := Vcfile.Fi
	Estl := &Vcfile.Estl
	r := 1

	// C版は FILE* に対する fscanf("%s") で空白(改行を含む)区切りのトークンを
	// 読み、読み位置は FILE* が保持する。呼び出しごとに bufio.Scanner を
	// 作り直すと、先読みした分が次の呼び出し(esdatgt / 次時刻の tmdata)から
	// 失われるので、Vcfile.Fi(io.RuneScanner)から1トークンずつ直接読む。
	rs := esRuneScanner(fi)

	for {
		s, ok := esScanToken(rs)
		if !ok {
			break
		}

		// データの終了は "-999"(C版は文字列比較)または "end"。
		if s == "-999" || s == "end" {
			// 周期定常計算の場合は何回でも読み込む
			if Vcfile.Ic != 2 || perio {
				_, err := fi.Seek(Vcfile.Ad, io.SeekStart)
				if err != nil {
					panic(err)
				}
				Vcfile.Ic++
			} else {
				return 0
			}
		} else {
			D := 0
			if len(Tmdt.Dat) != len(Estl.Timeid) {
				Tmdt.Dat = make([]*string, len(Estl.Timeid))
			}
			for i := 0; i < len(Estl.Timeid); i++ {
				if i > 0 {
					// C版は EOF でも s を前の値のまま使い続ける
					if v, ok := esScanToken(rs); ok {
						s = v
					}
				}

				switch Estl.Timeid[i] {
				case 'Y': //年
					Tmdt.CYear = s
					Tmdt.Year = esAtoi(s)
					Tmdt.Dat[i] = &Tmdt.CYear

					if Tmdt.Year == Daytm.Year {
						D++
					}
				case 'M': //月
					Tmdt.CMon = s
					Tmdt.Mon = esAtoi(s)
					Tmdt.Dat[i] = &Tmdt.CMon

					if Tmdt.Mon == Daytm.Mon {
						D++
					}
				case 'D': //日
					Tmdt.CDay = s
					Tmdt.Day = esAtoi(s)
					Tmdt.Dat[i] = &Tmdt.CDay

					if Tmdt.Day == Daytm.Day {
						D++
					}
				case 'W': //曜日
					Tmdt.CWkday = s
					Tmdt.Dat[i] = &Tmdt.CWkday
				case 'T': //時刻
					Tmdt.CTime = s
					if st := strings.IndexByte(s, ':'); st != -1 {
						s = s[:st] + "." + s[st+1:]
					}
					Tmdt.Time = int(cAtof(s)*100.0 + 0.5)
					Tmdt.Dat[i] = &Tmdt.CTime

					if Tmdt.Time-int(100.0*Daytm.Time+0.5) == 0 {
						D++
					}
				}
			}

			if D == len(Estl.Timeid) {
				return 1
			} else {
				// fscanf(fi, "%*s") を Ndata 回
				for i := 0; i < Estl.Ndata; i++ {
					esScanToken(rs)
				}
			}
		}
	}

	return r
}

/*
esdatgt (Energy Simulation Data Get)

この関数は、シミュレーション結果ファイルから、
各項目（温度、熱量、エネルギーなど）の実際のデータ値を読み込み、
対応する`TLIST`構造体に格納します。

建築環境工学的な観点:
  - **シミュレーション結果のデータ抽出**: シミュレーション結果ファイルは、
    通常、数値データが羅列された形式で記述されています。
    この関数は、各項目のデータ型（`Tlist[j].Ptype`）に応じて、
    文字列を浮動小数点数（`float64`）、整数（`int`）、
    または文字（`rune`）に変換し、
    対応する`Fval`, `Ival`, `Cval`配列に格納します。
  - **選択項目の考慮**: `Tlist[j].Req` の条件は、
    ユーザーが選択した項目のみを読み込むことを意味します。
    これにより、必要なデータのみを効率的に抽出し、
    メモリ使用量を削減できます。
  - **データ履歴の構築**: `Tlist[j].Fval[i]` のように、
    各項目のデータが時系列で格納されることで、
    シミュレーション期間中の値の変化を追跡できます。
  - **数値変換**: C版と同じく atof / atoi の意味論(数値として読める
    先頭部分だけを変換し、読めなければ 0)でデータを解釈します。

この関数は、建物のエネルギーシミュレーション結果を分析し、
省エネルギー設計、快適性評価、
および運用改善のための意思決定を支援するための重要な役割を果たします。
*/
//
// 戻り値は数値として読めなかった項目の説明(すべて読めたら "")。C版は atof / atoi で
// 黙って 0 にし(欠測の表記は無い)、データが途中で終わっても前の値のまま続ける。
// Go 版は呼び出し側(Vcfinput)が入力エラーとして止める。
func esdatgt(fi io.Reader, i int, Ndata int, Tlist []TLIST) (bad string) {
	// tmdata と同じく、読み位置は fi 自身が保持する(1トークンずつ読む)。
	rs := esRuneScanner(fi)
	for j := 0; j < Ndata; j++ {
		// C版 fscanf(fi, "%s", s) は EOF のとき s を前の値のまま残す。
		// 前の値は持ち越さず、読めなければ何もしない。
		s, ok := esScanToken(rs)
		if !ok {
			if bad == "" {
				bad = fmt.Sprintf("%s_%s: データがありません(ファイルの終わり)", Tlist[j].Name, Tlist[j].Id)
			}
			continue
		}
		if Tlist[j].Req || Tlist[j].Vtype == 'h' || Tlist[j].Vtype == 'H' {
			switch Tlist[j].Ptype {
			case 'f':
				if _, err := strconv.ParseFloat(s, 64); err != nil && bad == "" {
					bad = fmt.Sprintf("%s_%s の値 %s が数値として読めません", Tlist[j].Name, Tlist[j].Id, s)
				}
				Tlist[j].Fval[i] = cAtof(s)
			case 'd':
				if _, err := strconv.Atoi(s); err != nil && bad == "" {
					bad = fmt.Sprintf("%s_%s の値 %s が整数として読めません", Tlist[j].Name, Tlist[j].Id, s)
				}
				Tlist[j].Ival[i] = esAtoi(s)
			case 'c':
				Tlist[j].Cval[i] = rune(s[0])
			}
		}
	}
	return bad
}

// ----------------------------------------------------------------------------
// C の fscanf 相当の字句読み取り(esondat / esoint / tmdata / esdatgt 用)
//
// Go の fmt.Fscanf は C の fscanf と次の点で異なるため使わない。
//
//   - 改行を空白として扱わない(入力中の改行は書式中の改行としか一致せず、
//     "%s" の前に改行があると "unexpected newline" で失敗する)。
//     複数行にわたる `.es` のヘッダが1行目で止まっていた。
//   - スキャンセット `%[^;]` / `%[^_]` を実装していない。
//
// どれも io.RuneScanner 上で1文字ずつ読み、照合に使わなかった1文字は
// UnreadRune で戻すので、C の FILE* と同じく読み位置が呼び出しをまたいで
// 正確に保たれる(Vcfile.Ad の記録や Seek による巻き戻しもそのまま効く)。
// ----------------------------------------------------------------------------

// esRuneScanner は fi を io.RuneScanner として返す。
// VCFILE のデータは buildVcfile が bytes.Reader / strings.Reader で渡すので
// 通常はそのまま使える。そうでない Reader は bufio.Reader で包むが、その場合の
// 先読み分は fi 側からは失われるので、一度きりの読み取りにしか使えない。
func esRuneScanner(fi io.Reader) io.RuneScanner {
	if rs, ok := fi.(io.RuneScanner); ok {
		return rs
	}
	return bufio.NewReader(fi)
}

// esIsSpace は C の isspace と同じ空白文字の判定。
func esIsSpace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

// esSkipSpace は書式中の空白指示(" ")と同じく、空白(改行を含む)を読み飛ばす。
func esSkipSpace(rs io.RuneScanner) {
	for {
		c, _, err := rs.ReadRune()
		if err != nil {
			return
		}
		if !esIsSpace(c) {
			rs.UnreadRune()
			return
		}
	}
}

// esScanToken は fscanf("%s") 相当。空白を読み飛ばし、次の空白の手前までを返す。
// 1文字も読めなければ(EOF) ok=false。
func esScanToken(rs io.RuneScanner) (string, bool) {
	esSkipSpace(rs)
	var b strings.Builder
	for {
		c, _, err := rs.ReadRune()
		if err != nil {
			break
		}
		if esIsSpace(c) {
			rs.UnreadRune()
			break
		}
		b.WriteRune(c)
	}
	return b.String(), b.Len() > 0
}

// esScanSet は fscanf("%[^stop]") 相当。stop の手前まで(空白・改行も含む)を
// 読み、stop 自体は読まずに残す。1文字も読めなければ ok=false(照合失敗)。
func esScanSet(rs io.RuneScanner, stop rune) (string, bool) {
	var b strings.Builder
	for {
		c, _, err := rs.ReadRune()
		if err != nil {
			break
		}
		if c == stop {
			rs.UnreadRune()
			break
		}
		b.WriteRune(c)
	}
	return b.String(), b.Len() > 0
}

// esScanLiteral は書式中の通常文字 c の照合。一致すれば読み進めて true、
// しなければ読んだ1文字を戻して false。
func esScanLiteral(rs io.RuneScanner, c rune) bool {
	r, _, err := rs.ReadRune()
	if err != nil {
		return false
	}
	if r != c {
		rs.UnreadRune()
		return false
	}
	return true
}

// esScanChar は fscanf("%c") 相当(空白を読み飛ばさずに1文字読む)。
func esScanChar(rs io.RuneScanner) (rune, bool) {
	c, _, err := rs.ReadRune()
	if err != nil {
		return 0, false
	}
	return c, true
}

// esScanInt は fscanf("%d") 相当。空白を読み飛ばし、符号と数字の並びを読む。
// 数字が1つも無ければ ok=false(読んだ符号は戻せないが、C も同様に消費する)。
func esScanInt(rs io.RuneScanner) (int, bool) {
	esSkipSpace(rs)
	var b strings.Builder
	c, _, err := rs.ReadRune()
	if err != nil {
		return 0, false
	}
	if c == '+' || c == '-' {
		b.WriteRune(c)
	} else {
		rs.UnreadRune()
	}
	digits := 0
	for {
		c, _, err := rs.ReadRune()
		if err != nil {
			break
		}
		if c < '0' || c > '9' {
			rs.UnreadRune()
			break
		}
		b.WriteRune(c)
		digits++
	}
	if digits == 0 {
		return 0, false
	}
	v, err := strconv.Atoi(b.String())
	if err != nil {
		return 0, false
	}
	return v, true
}

// esAtoi は C の atoi 相当(先頭の空白・符号・数字の並びだけを変換し、
// 変換できなければ 0)。
func esAtoi(s string) int {
	v, _ := esScanInt(strings.NewReader(s))
	return v
}
