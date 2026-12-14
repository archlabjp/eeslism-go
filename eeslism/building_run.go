/*
building_run.go (Building の計算・テキストからの読み込み。Go 独自)

	入力テキスト ─ParseBuilding→ Building ─Run→ 計算(.es は EntryOptions.Output へ)
	                                 └─Format→ 入力テキスト

Run は Building からテキスト経路と同じ applyBuilding(実行条件の適用)・buildModel(モデル構築)・
計算を行う。テキスト経路(CLI・EntryContext)も parse → lift した Building から同じ処理で計算する
(eeinputText → eeinputBuilding)。
doc/library_api_design.md「建物モデル Building」参照。
*/
package eeslism

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
)

// defaultBuildingName は EntryOptions.Name が空のときの Run / ParseBuilding の入力名。
const defaultBuildingName = "building"

// defaultCatalogDir は EntryOptions.CatalogFS が nil のときの Run / ParseBuilding の
// カタログのディレクトリ(OS。CLI の --efl の既定と同じ)。
const defaultCatalogDir = "Base"

// errRunOutputRequired は Run に出力先が無いときのエラー。
var errRunOutputRequired = errors.New("eeslism: Run には EntryOptions.Output を指定してください(Building には書き出す場所の元になる入力ファイルが無いため)")

// errNilBuilding は Run / Format に nil の Building を渡したときのエラー。
var errNilBuilding = errors.New("eeslism: nil Building")

// Run は Building を計算する(Go 独自の関数。C版に対応する関数は無い)。
//
//	out := eeslism.NewMemOutput()
//	err := eeslism.Run(ctx, b, eeslism.EntryOptions{
//		CatalogFS: os.DirFS("Base"), // 気象データ・dayweek.efl・reflist.efl 等
//		Output:    out,              // 必須
//		Name:      "case",           // 出力名(case_rm.es 等)。省略時 "building"
//	})
//	rm, _ := out.File("case_rm.es")
//
// 最初に b.Validate() を呼び、問題があれば計算せずにその ValidationErrors を返す。
// b は変更しない(内部モデルは b から直接構築する。buildModel)。
//
// 計算はテキスト経路(EntryContext)と同じ「Building → 実行条件の適用 → モデル構築 →
// 計算」で、同じ内容のテキストを EntryContext で計算した結果と .es は一致する
// (テキストを読む段の通常メッセージ "=== ..." 等は出さない。中間ファイル .ewk も作らない)。
//
// opts.Output は必須(nil ならエラー)。opts.Name が入力ファイル名に当たり、出力ファイル名
// (拡張子を除いた名前 + "_rm.es" 等、または GDAT の out=)・.es の見出しになる。空なら "building"。
//
// カタログ(dayweek.efl、Building の材料が無い WALL の wbmlist.efl、Compressors・PumpFanCurves が空の EQPCAT の
// reflist.efl・pumpfanlst.efl)と気象データ(GDAT の FILE w=)は opts.CatalogFS の
// ルートから読む。nil なら OS のディレクトリ "Base"(CLI の既定)から読む。
// Building に無いファイル(PCMTables に無い PCM の物性値テーブル、VCFILE のデータ)は
// opts.InputFS から読む(PCM テーブルは Name のディレクトリ起点、VCFILE はルート起点。
// nil なら見つからない扱い)。opts.Input は使わない。
//
// エラーの種類・ctx による中断・出力の後始末・並行実行は EntryContext と同じ
// (*ExitError / *PanicError / *InterruptedError。開いた出力はすべて閉じてから返る)。
func Run(ctx context.Context, b *Building, opts EntryOptions) error {
	if ctx == nil {
		return errNilContext
	}
	if b == nil {
		return errNilBuilding
	}
	if err := b.Validate(); err != nil {
		return err
	}
	if opts.Output == nil {
		return errRunOutputRequired
	}
	if cerr := ctx.Err(); cerr != nil {
		return &InterruptedError{Err: cerr, Func: "Run"}
	}
	name := opts.Name
	if name == "" {
		name = defaultBuildingName
	}
	files, efl_path, err := buildingRunFiles(opts)
	if err != nil {
		return err
	}

	return runEntry(ctx, efl_path, opts, files, func(Simc *SIMCONTL) (*Model, []*FLOUT, string) {
		return readBuilding(Simc, b, name, efl_path)
	})
}

// buildingRunFiles は Run / ParseBuilding の入出力先を作る。入力側は InputFS 上の
// スラッシュ区切りの名前として扱い(InputFS が nil なら参照ファイルは見つからない扱い)、
// カタログは CatalogFS のルート(nil なら OS の defaultCatalogDir)。
func buildingRunFiles(opts EntryOptions) (*runFiles, string, error) {
	opts.Input = nil
	efl_path := "."
	if opts.CatalogFS == nil {
		efl_path = defaultCatalogDir
	}
	files, err := newRunFiles(efl_path, opts)
	if err != nil {
		return nil, "", err
	}
	files.slash = true
	return files, efl_path, nil
}

// readBuilding は Run の入力読み込み・モデル構築(テキスト経路の eeReadInput に当たる。
// 注釈の除去・前処理・パースは無い)。
func readBuilding(Simc *SIMCONTL, b *Building, name, efl_path string) (*Model, []*FLOUT, string) {
	Psyint()
	Simc.File = name
	Simc.Loc = NewLOCAT()

	Ipath := strings.TrimSuffix(name, filepath.Ext(name))
	M, Flout := eeinputBuilding(b, Ipath, efl_path, Simc, false, nil)
	expandDynamicCurtains(Simc, M)
	return M, Flout, name
}

// ensureSystemSections は、室があるのに SYSCMP・SYSPTH の無い文書の末尾に空の SYSCMP・SYSPTH を
// 足す(Run・Format)。室の要素(SYSCMP)と室の結線(SYSPTH の Roomelm)は機器が無くても必要で、
// 無いと室温を計算できない(Go 版は入力エラー「室の要素がありません」、C版はクラッシュ)。
// C版 eespre にはかつて同じ補完があった(現在はコメントアウト:
// `if (syscmp == 0) fprintf(fb, " SYSCMP\n *\n")` 等。末尾に足していた)。
// 段階3で lower が室があれば SYSCMP・SYSPTH を書くようになったので、Run・Format では通常何もしない
// (lower の規則が変わっても外皮だけの Building が計算できるよう残す)。
// テキスト経路は C版と同じく補わない。
func ensureSystemSections(doc *InputDocument) {
	hasRoom, hasCmp, hasPth := false, false, false
	for _, sec := range doc.Sections {
		switch sec.Name {
		case "ROOM":
			hasRoom = true
		case "SYSCMP":
			hasCmp = true
		case "SYSPTH":
			hasPth = true
		}
	}
	if !hasRoom {
		return
	}
	if !hasCmp {
		doc.Sections = append(doc.Sections, InputSection{Name: "SYSCMP", Compnt: new(CompntInput)})
	}
	if !hasPth {
		doc.Sections = append(doc.Sections, InputSection{Name: "SYSPTH", Path: new(PathInput)})
	}
}

// buildingInputErrorExit はテキストを Building にできない入力(lift の *LiftError・Validate の
// ValidationErrors)を入力エラーとして打ち切る(終了コード 1)。メッセージは Eprint の形式で、
// 問題の要素(パスと元の入力の行番号)を1件1行で出す。
func buildingInputErrorExit(ferr msgOut, err error) {
	var ves ValidationErrors
	var le *LiftError
	code := 1
	switch {
	case errors.As(err, &ves):
		for _, e := range ves {
			Eprint(ferr, "<Building>", e.Error())
		}
	case errors.As(err, &le):
		Eprint(ferr, "<Building>", strings.TrimPrefix(le.Error(), "eeslism: "))
		if le.code != 0 {
			code = le.code
		}
	default:
		Eprint(ferr, "<Building>", strings.TrimPrefix(err.Error(), "eeslism: "))
	}
	Preexit(ferr.stdout())
	eeslismExit(code)
}

// ParseError は ParseBuilding の入力エラー(テキストの解析で C版が exit する入力)。
//
// Msg は C版と同じ文言のエラーメッセージ(標準出力に出る "xxx <関数名> xxx ..." の行。
// 警告を含め解析中に出たものを出た順に並べ、最後の行が打ち切りの原因)。Err は
// *ExitError(Code が C版の終了コード)。
type ParseError struct {
	Msg string
	Err error
}

func (e *ParseError) Error() string {
	if e.Msg == "" {
		return e.Err.Error()
	}
	return strings.TrimRight(e.Msg, "\n")
}

func (e *ParseError) Unwrap() error { return e.Err }

// ParseBuilding は入力テキストを読んで Building を返す(Go 独自の関数)。
//
//	b, err := eeslism.ParseBuilding(strings.NewReader(text), eeslism.EntryOptions{
//		CatalogFS: os.DirFS("Base"), // dayweek.efl・wbmlist.efl・reflist.efl・pumpfanlst.efl
//	})
//
// 解析はテキスト経路(CLI)と同じパーサで行う。カタログ(曜日設定・壁体の材料・EQPCAT が
// 参照する圧縮機/ポンプの特性)は opts.CatalogFS のルート(nil なら OS の "Base")から読み、
// 壁体の材料は Building.Materials に、EQPCAT が参照する特性は Building.Compressors・PumpFanCurves に入る
// (Run はカタログを読み直さない)。
//
// 解析で C版が exit する入力は *ParseError(Msg が C版と同じ文言、Err が *ExitError)を返す。
// プロセスを終了せず panic もしない(Go 版の panic は *PanicError。opts.PropagatePanics なら伝える)。
// Building で表せない書き方(表すセクションの重複・順序違反等)は *LiftError。
// Validate は呼ばない(Run が呼ぶ)。
//
// opts.Stdout には CLI と同じ解析中の標準出力("=== GDAT" 等とエラーメッセージ)を書く(nil なら捨てる)。
// opts.Name は入力名(既定 "building")で、題目・出力名の表示に使うだけ(Building には入らない)。
// ファイルは一切書かない(ログファイル・中間ファイルは捨てる)。opts.Output・InputFS・Input は使わない。
func ParseBuilding(r io.Reader, opts EntryOptions) (b *Building, err error) {
	if r == nil {
		return nil, errors.New("eeslism: ParseBuilding: nil Reader")
	}
	var captured bytes.Buffer
	stdout := io.Writer(&captured)
	if opts.Stdout != nil {
		stdout = io.MultiWriter(opts.Stdout, &captured)
	}

	defer func() {
		if panicFromEeslismExit() {
			switch v := recover().(type) {
			case *ExitError:
				if v.pending != "" {
					io.WriteString(stdout, v.pending)
				}
				err = &ParseError{Msg: eprintLines(captured.String()), Err: v}
			case *InterruptedError:
				err = v
			}
			b = nil
			return
		}
		if opts.PropagatePanics {
			return
		}
		if pe := newPanicError(); pe != nil {
			pe.Value = recover()
			b, err = nil, pe
		}
	}()

	name := opts.Name
	if name == "" {
		name = defaultBuildingName
	}
	efl_path := "."
	if opts.CatalogFS == nil {
		efl_path = defaultCatalogDir
	}
	files, err := newRunFiles(efl_path, EntryOptions{CatalogFS: opts.CatalogFS})
	if err != nil {
		return nil, err
	}
	files.slash = true
	files.inputR = r
	files.out = discardOutput{}
	defer files.closeAll()

	Simc := NewSIMCONTL()
	Simc.files = files
	Simc.Stdout = stdout
	Simc.Stderr = opts.Stderr
	if Simc.Stderr == nil {
		Simc.Stderr = io.Discard
	}
	defer Simc.closeLogFile()
	Simc.File = name
	Simc.Loc = NewLOCAT()

	var key int
	// 元の入力の行番号を DTO → Building に運ぶ(Validate の ValidationError.Pos)
	bdata0, lineMap := eesprera(name, files, Simc.msg())
	EWKFile := strings.TrimSuffix(name, filepath.Ext(name))
	bdata, schtba, schnma, week, src := eespre(Simc, bdata0, lineMap, EWKFile, &key)
	doc := parseInputDocument(efl_path, bdata, week, schtba, schnma, Simc, key, src)
	return liftInputDocument(doc)
}

// eprintLines は標準出力のうち Eprint(ERRFMTA "xxx %s xxx %s")形式の行を出た順に返す。
// 無ければ空でない最後の行(C版が Eprint 以外の書式で出したメッセージ)。
func eprintLines(out string) string {
	var b strings.Builder
	last := ""
	for _, l := range strings.SplitAfter(out, "\n") {
		t := strings.TrimRight(l, "\n")
		if strings.HasPrefix(t, "xxx ") && strings.Contains(t[4:], " xxx ") {
			b.WriteString(t + "\n")
		}
		if t != "" && t != "Press Hit Return Key ......." {
			last = t + "\n"
		}
	}
	if b.Len() == 0 {
		return last
	}
	return b.String()
}

// discardOutput は書いた内容を捨てる OutputFS(ParseBuilding のログファイル・中間ファイル)。
type discardOutput struct{}

func (discardOutput) Create(string) (io.WriteCloser, error) { return nopWriteCloser{io.Discard}, nil }

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
