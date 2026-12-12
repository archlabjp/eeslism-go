/*
cancel.go (context による計算の中断)

EntryContext に渡された context.Context の取り消し・期限切れを計算の途中で検出し、
計算を打ち切る仕組み(Go 独自。C版に対応するものは無い)。
doc/library_api_design.md「context による中断」参照。

  - 実行ごとの状態として SIMCONTL.cancel(*cancelPoll)に持たせる(パッケージ変数は使わない)。
    SIMCONTL を持たない計算関数には msgOut.cancel(Simc.msg() が設定する)か引数で渡す。
  - 中断を検出したら eeslismInterrupt で *InterruptedError を値とする panic を起こし、
    EntryContext の入口で recover して error として返す(eeslismExit と同じ2段構え)。
    途中で開いたファイルは EntryContext の defer が閉じる。
  - 取り消しのできない context(context.Background 等。Done() が nil)では cancelPoll は nil で、
    確認はすべて nil 判定1回で終わる(CLI の計算速度は変わらない)。
*/
package eeslism

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

/*
InterruptedError は、EntryContext に渡した context.Context が取り消された・期限が切れたため
計算を途中で打ち切ったことを表す error である(Go 独自の型。C版に対応するものは無い)。

入力・計算の異常による *ExitError / *PanicError とは別の種類で、errors.As(err, &exitErr) /
errors.As(err, &panicErr) には掛からない。Unwrap は ctx.Err() を返すので、

	if errors.Is(err, context.DeadlineExceeded) { ... } // 期限切れ
	if errors.Is(err, context.Canceled) { ... }         // 取り消し

で判定できる。中断の理由(context.Cause)が要る場合は呼び出し側の ctx から取る。
*/
type InterruptedError struct {
	// Err は中断を検出した時点の ctx.Err()(context.Canceled または context.DeadlineExceeded)。
	Err error

	// Func は中断を検出した関数(パッケージ名を除いた名前。例: "SHADOW"・"FNPCMStatefun"・
	// "(*simRun).dayLoop"・"EntryContext")。どの計算で時間が掛かっていたかの手がかり。
	Func string
}

func (e *InterruptedError) Error() string {
	if e.Func == "" {
		return fmt.Sprintf("eeslism: 計算を中断しました: %v", e.Err)
	}
	return fmt.Sprintf("eeslism: 計算を中断しました (%s): %v", e.Func, e.Err)
}

// Unwrap は ctx.Err() を返す(errors.Is(err, context.Canceled) 等のため)。
func (e *InterruptedError) Unwrap() error { return e.Err }

// errNilContext は EntryContext に nil の ctx を渡したときのエラー。
var errNilContext = errors.New("eeslism: nil Context")

/*
cancelPoll は1回の実行の中断確認(Go 独自の型)。SIMCONTL.cancel に持たせる。

nil は「中断しない」(取り消しのできない context、または SIMCONTL を直接作る単体テスト)で、
メソッドはすべて nil レシーバで何もしない。1回の実行は1つの goroutine で走るので排他は要らない。
*/
type cancelPoll struct {
	ctx  context.Context
	done <-chan struct{}
	n    uint32 // tick の呼び出し回数
}

// cancelTickMask: tick は (cancelTickMask+1) 回に1回だけ ctx を確認する。
// 内側のループ(日影の格子点・モンテカルロの光線・PCM の温度分割)の1回は
// 数十 ns〜数 µs なので、確認の間隔は最悪でも数 ms に収まる。
const cancelTickMask = 1<<10 - 1

// newCancelPoll は ctx の確認器を作る。取り消しのできない context なら nil。
func newCancelPoll(ctx context.Context) *cancelPoll {
	done := ctx.Done()
	if done == nil {
		return nil
	}
	return &cancelPoll{ctx: ctx, done: done}
}

// check は ctx が取り消されていれば計算を打ち切る(毎回確認する。時間ステップ・収束計算の
// 反復など、1回の処理が十分重い所で使う)。確認はチャネルの非ブロッキング受信1回。
func (c *cancelPoll) check() {
	if c == nil {
		return
	}
	select {
	case <-c.done:
		eeslismInterrupt(c.ctx.Err())
	default:
	}
}

// tick は (cancelTickMask+1) 回に1回 check する(1回の処理が軽い内側のループで使う)。
func (c *cancelPoll) tick() {
	if c == nil {
		return
	}
	c.n++
	if c.n&cancelTickMask == 0 {
		c.check()
	}
}

/*
eeslismInterrupt は *InterruptedError を値とする panic で計算を打ち切る(Go 独自の補助関数)。

eeslismExit と同じく EntryContext の defer が panic の発生元(runtime.gopanic の直下の
フレーム)で判別して recover する。PropagatePanics でも回収する(中断はバグではないため)。
*/
//go:noinline
func eeslismInterrupt(err error) {
	ie := &InterruptedError{Err: err}
	// 0: runtime.Callers, 1: eeslismInterrupt, 2: check, 3: 呼び出し元(tick ならさらに1つ上)
	var pcs [8]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		if f.Function != "" && !strings.HasPrefix(f.Function, cancelPollMethodPrefix) {
			ie.Func = shortFuncName(f.Function)
			break
		}
		if !more {
			break
		}
	}
	panic(ie)
}

var (
	// eeslismInterruptFuncName は eeslismInterrupt の完全修飾名(panicFromEeslismExit が使う)。
	eeslismInterruptFuncName = runtime.FuncForPC(reflect.ValueOf(eeslismInterrupt).Pointer()).Name()
	// cancelPollMethodPrefix は cancelPoll のメソッドの完全修飾名の接頭辞(中断箇所から除く)。
	cancelPollMethodPrefix = eeslismPkgPrefix + "(*cancelPoll)."
)
