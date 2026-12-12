/*
winerror.go (Error Codes for Building Energy Simulation)

このファイルは、建物のエネルギーシミュレーションプログラムにおける
様々なエラーコードを定義します。

*/
package eeslism

import (
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
)

const (
	EXIT_BDATA  = 2
	EXIT_WFILE  = 3
	EXIT_SUPW   = 4
	EXIT_DAYWEK = 5 // 曜日設定ファイルが開けない
	EXIT_SCHTB  = 6 // スケジュ－ル表が開けない
	EXIT_SCHNM  = 7 // 季節、曜日によるスケジュ－ル表の組み合わせが開けない
	EXIT_WBMLST = 8
	EXIT_PFLOW  = 9
	EXIT_VCFILE = 10
	EXIT_FLIN   = 11
	EXIT_WEEK   = 12
	EXIT_REFA   = 13
	EXIT_ALLOC  = 14
	EXIT_MATINV = 15
	EXIT_MOND   = 16
	EXIT_GTSUPW = 17
	EXIT_INPUT  = 18
	EXIT_NONSPT = 19
	EXIT_ZPRI   = 20
)

// exitCodeNames は EXIT_* の名前(ExitError.Error の表示用)。
var exitCodeNames = map[int]string{
	EXIT_BDATA:  "EXIT_BDATA",
	EXIT_WFILE:  "EXIT_WFILE",
	EXIT_SUPW:   "EXIT_SUPW",
	EXIT_DAYWEK: "EXIT_DAYWEK",
	EXIT_SCHTB:  "EXIT_SCHTB",
	EXIT_SCHNM:  "EXIT_SCHNM",
	EXIT_WBMLST: "EXIT_WBMLST",
	EXIT_PFLOW:  "EXIT_PFLOW",
	EXIT_VCFILE: "EXIT_VCFILE",
	EXIT_FLIN:   "EXIT_FLIN",
	EXIT_WEEK:   "EXIT_WEEK",
	EXIT_REFA:   "EXIT_REFA",
	EXIT_ALLOC:  "EXIT_ALLOC",
	EXIT_MATINV: "EXIT_MATINV",
	EXIT_MOND:   "EXIT_MOND",
	EXIT_GTSUPW: "EXIT_GTSUPW",
	EXIT_INPUT:  "EXIT_INPUT",
	EXIT_NONSPT: "EXIT_NONSPT",
	EXIT_ZPRI:   "EXIT_ZPRI",
}

/*
ExitError は、C版が exit(code) でプロセスを終了していた致命的エラーにより
Entry が計算を打ち切ったことを表す error である。

C版(および以前の Go 版)は入力エラー・特異行列・ファイルが開けない等の
致命的エラーで、エラーメッセージ(Eprint 等)と "Press Hit Return Key ......."
(Preexit)を標準出力に出したのち exit(EXIT_xxx) していた。Go 版では
ライブラリとして呼ばれたときに呼び出し元のプロセスごと落ちないよう、
その箇所で eeslismExit(code) により *ExitError を値とする panic を起こし、
Entry の入口で recover して error として返す(doc/library_api_design.md
「os.Exit→panic 置換 + 入口で recover の2段構え」)。

メッセージは従来どおり終了前に標準出力(EntryOptions.Stdout)・ログへ出し終えているので、
ExitError 自体は終了コードだけを運ぶ。CLI(main.go)は errors.As で取り出した
Code をそのまま os.Exit に渡し、追加の表示はしない(C版と同じ終了コード・
同じ標準出力/標準エラーを保つため)。

	var ee *eeslism.ExitError
	if errors.As(err, &ee) {
		os.Exit(ee.Code)
	}
*/
type ExitError struct {
	Code int // 終了コード。C版と同じ EXIT_* (winerror.h) または 1

	// pending は打ち切りの時点ではまだ出力していない標準出力向けメッセージ
	// (eeslismExitMsg)。Entry が recover したとき EntryOptions.Stdout に書く。
	pending string
}

func (e *ExitError) Error() string {
	if name, ok := exitCodeNames[e.Code]; ok {
		return fmt.Sprintf("eeslism: 致命的エラーで計算を中断しました (終了コード %d, %s)", e.Code, name)
	}
	return fmt.Sprintf("eeslism: 致命的エラーで計算を中断しました (終了コード %d)", e.Code)
}

/*
eeslismExit は C版の exit(code) に相当する(Go 独自の補助関数)。

プロセスは終了させず、*ExitError を値とする panic で現在の Entry の処理を
即座に打ち切る。panic は Entry の defer で回収されて error になるため、
Entry 内の defer(入力ファイル・ログファイル等のクローズ)は通常どおり走る。

Entry の外(単体テストから個別の関数を直接呼んだ場合など)では回収されないので、
通常の panic として呼び出し元へ伝わる。
*/
//go:noinline
func eeslismExit(code int) {
	panic(&ExitError{Code: code})
}

/*
eeslismExitMsg は、出力先を持たない関数(湿り空気の物性関数 FNPws/FNXp 等)から
メッセージ付きで計算を打ち切る(Go 独自の補助関数)。

msg は Entry が recover したときに EntryOptions.Stdout へ書かれる(C版が printf で
標準出力に出していた文言をそのまま渡す)。打ち切り方と終了コードは eeslismExit と同じ。
呼び出し元が数十か所に広がる純粋関数へ出力先を通す代わりに、出力を Entry の入口まで
運ぶ(パッケージ変数は使わない)。
*/
//go:noinline
func eeslismExitMsg(code int, msg string) {
	panic(&ExitError{Code: code, pending: msg})
}

// eeslismExitFuncName / eeslismExitMsgFuncName は eeslismExit / eeslismExitMsg の
// 完全修飾関数名(panicFromEeslismExit が使う)。
var (
	eeslismExitFuncName    = runtime.FuncForPC(reflect.ValueOf(eeslismExit).Pointer()).Name()
	eeslismExitMsgFuncName = runtime.FuncForPC(reflect.ValueOf(eeslismExitMsg).Pointer()).Name()
)

/*
panicFromEeslismExit は、現在進行中の panic が eeslismExit から起きたものかを
recover せずに判定する(Entry の defer から呼ぶ。Go 独自の補助関数)。

defer 関数は panic を起こしたゴルーチンのスタックの上で実行されるため、
コールスタックを辿ると runtime.gopanic の直下に panic を起こした関数が見える。
それが eeslismExit(eeslismExitMsg)か、context による中断の eeslismInterrupt(cancel.go)の
ときだけ true を返す(値は *ExitError か *InterruptedError)。

型(*ExitError)で判別せずスタックで判別するのは、eeslismExit 以外の panic
(Go 版のバグ・未対処の入力による実行時エラー等)を recover しないためである。
一度 recover して再 panic すると、未回収 panic の表示が
"panic: ... [recovered, repanicked]" に変わったり、スタックトレースの起点が
panic の発生箇所から Entry に変わったりして、CLI の標準エラー出力とデバッグ情報が
変わってしまう。recover しなければ従来とまったく同じ表示・終了コード(2)になる。
*/
func panicFromEeslismExit() bool {
	var pcs [64]uintptr
	// 0: runtime.Callers, 1: panicFromEeslismExit
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	afterGopanic := false
	for {
		f, more := frames.Next()
		if afterGopanic {
			return f.Function == eeslismExitFuncName || f.Function == eeslismExitMsgFuncName ||
				f.Function == eeslismInterruptFuncName
		}
		if f.Function == "runtime.gopanic" {
			afterGopanic = true
		}
		if !more {
			return false
		}
	}
}

/*
PanicError は、致命的エラー(eeslismExit)以外の panic により Entry / EntryWithOptions が
計算を打ち切ったことを表す error である(Go 独自の型。C版に対応するものは無い)。

C版にはない Go 版のバグや、想定外の入力による実行時エラー(範囲外アクセス・nil 参照・
ゼロ除算等)、パーサの panic(数値の解釈に失敗した strconv のエラー等)が該当する。
ライブラリとして呼んだときに呼び出し元のプロセスを落とさないよう、Entry の入口で
recover して返す(doc/library_api_design.md「panic のエラー化」)。

	var pe *eeslism.PanicError
	if errors.As(err, &pe) {
		log.Printf("%v\n%s", pe, pe.Stack)
	}
	var re runtime.Error // panic の値が error なら Unwrap で届く
	if errors.As(err, &re) { ... }

Value と発生箇所(Func/File/Line)で panic を区別できるので、壊れた入力を大量に
与える試験(ファジング)では同じ不具合の重複をまとめる鍵に使える。
*/
type PanicError struct {
	// Value は recover() が返した panic の値(runtime.Error・error・string 等)。
	Value any

	// Stack は panic 発生時の goroutine のスタックトレース(runtime/debug.Stack の形式)。
	// 先頭付近は recover 処理と runtime.gopanic のフレームで、その下に panic を起こした
	// 関数から Entry までのフレームが並ぶ。
	Stack []byte

	// Func・File・Line は panic を起こした箇所。runtime パッケージ内のフレーム
	// (runtime.panicdivide・runtime.sigpanic 等)を飛ばし、eeslism パッケージ内で
	// 最も内側のフレームを採る(strconv 等の標準ライブラリ内で起きた panic なら、
	// それを呼んだ eeslism の関数)。eeslism パッケージのフレームが無ければ
	// runtime 以外で最も内側のフレーム。Func は完全修飾名
	// (例: "github.com/archlabjp/eeslism-go/eeslism.Rmexct")。特定できなければ空。
	Func string
	File string
	Line int
}

// Error は「どの関数で何が起きたか」を1行で返す。例:
//
//	eeslism: Rmexct (blrmaceqcf.go:211) で panic: runtime error: invalid memory address or nil pointer dereference
func (e *PanicError) Error() string {
	if e.Func == "" {
		return fmt.Sprintf("eeslism: panic: %v", e.Value)
	}
	return fmt.Sprintf("eeslism: %s (%s:%d) で panic: %v", shortFuncName(e.Func), filepath.Base(e.File), e.Line, e.Value)
}

// Unwrap は panic の値が error(runtime.Error・*strconv.NumError 等)ならそれを返す。
// errors.As / errors.Is で元の値に届く。error でなければ nil。
func (e *PanicError) Unwrap() error {
	err, _ := e.Value.(error)
	return err
}

// shortFuncName は完全修飾の関数名からパッケージのパスを除く
// ("github.com/archlabjp/eeslism-go/eeslism.(*simRun).dayLoop" → "(*simRun).dayLoop")。
func shortFuncName(name string) string {
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	if i := strings.Index(name, "."); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// eeslismPkgPrefix は eeslism パッケージの関数の完全修飾名の接頭辞
// ("github.com/archlabjp/eeslism-go/eeslism.")。
var eeslismPkgPrefix = eeslismExitFuncName[:strings.LastIndex(eeslismExitFuncName, ".")+1]

/*
newPanicError は、進行中の panic の発生箇所とスタックトレースを持つ *PanicError を返す
(Value は呼び出し側が recover() の値を入れる)。panic 中でなければ nil。
Go 独自の補助関数。

Entry の defer から、recover する前に呼ぶ(panicFromEeslismExit と同じく、
defer 関数は panic を起こしたゴルーチンのスタックの上で実行されるので、
runtime.gopanic より下のフレームを辿ると発生箇所が分かる)。
*/
func newPanicError() *PanicError {
	var pcs [128]uintptr
	// 0: runtime.Callers, 1: newPanicError
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	afterGopanic := false
	var origin, firstNonRuntime runtime.Frame
	for {
		f, more := frames.Next()
		if afterGopanic && !strings.HasPrefix(f.Function, "runtime.") {
			if firstNonRuntime.Function == "" {
				firstNonRuntime = f
			}
			if strings.HasPrefix(f.Function, eeslismPkgPrefix) {
				origin = f
				break
			}
		}
		if !afterGopanic && f.Function == "runtime.gopanic" {
			afterGopanic = true
		}
		if !more {
			break
		}
	}
	if !afterGopanic {
		return nil
	}
	if origin.Function == "" {
		origin = firstNonRuntime
	}
	return &PanicError{
		Stack: debug.Stack(),
		Func:  origin.Function,
		File:  origin.File,
		Line:  origin.Line,
	}
}
