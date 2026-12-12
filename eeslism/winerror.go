/*
winerror.go (Error Codes for Building Energy Simulation)

このファイルは、建物のエネルギーシミュレーションプログラムにおける
様々なエラーコードを定義します。

*/
package eeslism

import (
	"fmt"
	"reflect"
	"runtime"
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

// eeslismExitFuncName は eeslismExit の完全修飾関数名(panicFromEeslismExit が使う)。
var eeslismExitFuncName = runtime.FuncForPC(reflect.ValueOf(eeslismExit).Pointer()).Name()

/*
panicFromEeslismExit は、現在進行中の panic が eeslismExit から起きたものかを
recover せずに判定する(Entry の defer から呼ぶ。Go 独自の補助関数)。

defer 関数は panic を起こしたゴルーチンのスタックの上で実行されるため、
コールスタックを辿ると runtime.gopanic の直下に panic を起こした関数が見える。
それが eeslismExit のときだけ true を返す。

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
			return f.Function == eeslismExitFuncName
		}
		if f.Function == "runtime.gopanic" {
			afterGopanic = true
		}
		if !more {
			return false
		}
	}
}
