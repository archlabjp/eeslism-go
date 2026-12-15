// EESLISM Go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/akamensky/argparse"
	eeslism "github.com/archlabjp/eeslism-go/eeslism"
)

/*
main (Main Entry Point of EESLISM Go)

この関数は、EESLISM Goプログラムのメインエントリポイントであり、
コマンドライン引数の解析、初期設定、
そして建物のエネルギーシミュレーションの実行を統括します。

建築環境工学的な観点:
  - **コマンドライン引数の処理**: `filename` は入力データファイル名。建物の形状、材料特性、
    設備機器、スケジュールなど、シミュレーションに必要な全ての情報が記述されたファイルを指定します。
    `efl_path`(--efl)は EFL(Energy Flow Language)ファイルのディレクトリ。気象データファイルや、
    機器のカタログデータなどが格納されたディレクトリを指定します。
    これらの引数は、シミュレーションの入力条件を定義し、
    様々な建物のエネルギー性能を評価するための柔軟性を提供します。
  - **シミュレーションの実行**: `eeslism.EntryContext(ctx, *filename, *efl_path, opts)` を呼び出すことで、
    実際のエネルギーシミュレーションが開始されます。
    `eeslism.EntryContext`関数は、入力データの読み込み、モデルの初期化、
    時間ステップごとの計算ループ、そして結果の出力といった一連のプロセスを統括します。
  - **ログ出力**: `log.SetFlags(log.Lmicroseconds)` は、
    ログメッセージにマイクロ秒単位のタイムスタンプを含める設定です。
    これは、シミュレーションの実行時間や、
    特定のイベントの発生時刻を詳細に追跡し、
    デバッグや性能分析に役立ちます。

この関数は、建物のエネルギーシミュレーションプログラムの起動と実行を制御し、
ユーザーが指定した条件に基づいて、
建物のエネルギー性能を評価するための重要な役割を果たします。
*/
func main() {
	log.SetFlags(log.Lmicroseconds)

	// コマンドライン引数の処理
	parser := argparse.NewParser("EESLISIM Go", "a general-purpose simulation program for building thermal-environmental control systems consisting of both buildings and facilities")

	filename := parser.StringPositional(&argparse.Options{
		Required: true,
		Help:     "Input data file name"})

	efl_path := parser.String("", "efl", &argparse.Options{
		Default: "Base",
		Help:    "EFLファイルのディレクトリ"})

	showVersion := parser.Flag("", "version", &argparse.Options{
		Help: "版・コミット・ビルド日時を表示して終了する"})

	err := parser.Parse(os.Args)
	if *showVersion {
		// 入力ファイルが無くても表示する(-h と同じく、ほかの引数は見ない)。
		fmt.Println(currentVersion())
		os.Exit(0)
	}
	if err != nil {
		// 不明なオプション・値の無い --efl などの解析エラー。エラーと使い方を標準エラーに出し、
		// 計算はせずに入力の誤りと同じ終了コード 1 で終わる(-h/--help は argparse が
		// 使い方を標準出力に出して終了コード 0 で終える)。
		fmt.Fprint(os.Stderr, parser.Usage(err))
		os.Exit(exitCodeUsage)
	}

	// if len(*efl_path) > 0 {
	// 	os.Chdir(*efl_path)
	// }

	// Ctrl-C(SIGINT)・SIGTERM で計算を中断する(Go 独自。C版は SIGINT で即終了)。
	// 1回目のシグナルで ctx を取り消し、EntryContext は計算の区切りで止まって開いたファイルを
	// 閉じてから *InterruptedError を返す。取り消しと同時に signal.Stop でシグナルの横取りをやめるので、
	// 2回目の Ctrl-C は Go の既定動作(即終了)になる。
	// シグナルが来なければ計算・出力・終了コードは EntryWithOptions(context.Background())と同じ。
	// 取り消しの理由(context.Cause)は自分で "<シグナル> signal received" にする。
	// signal.NotifyContext の Cause は Go の版で変わる(1.23 は "context canceled"、1.26 は
	// "interrupt signal received")ため使わない。
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		select {
		case sig := <-sigCh:
			signal.Stop(sigCh)
			cancel(fmt.Errorf("%v signal received", sig))
		case <-ctx.Done():
		}
	}()

	// Entry と同じく os.Stdout / os.Stderr に出す。PropagatePanics により、Go の panic
	// (Go 版のバグや想定外の入力による実行時エラー)は *PanicError に変えず、従来どおり
	// Go ランタイムの panic 表示(発生箇所からのスタックトレース)・終了コード 2 で終わる。
	opts := eeslism.EntryOptions{Stdout: os.Stdout, Stderr: os.Stderr, PropagatePanics: true}
	// テキスト入力の経路(Building 経由 = viaBuilding を含む)はすべて EntryContext の中で ctx を見る。
	if err := eeslism.EntryContext(ctx, *filename, *efl_path, opts); err != nil {
		// C版が exit(code) していた致命的エラー。メッセージは Entry が出力済みなので
		// 何も表示せず、C版と同じ終了コードで終了する。
		var exitErr *eeslism.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.Code)
		}
		// シグナルによる中断。中断した計算(関数名)を表示し、SIGINT の慣例の 130 で終了する。
		var intErr *eeslism.InterruptedError
		if errors.As(err, &intErr) {
			fmt.Fprintln(os.Stderr, interruptMessage(intErr, context.Cause(ctx)))
			os.Exit(exitCodeInterrupted)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// exitCodeUsage はコマンドライン引数の解析に失敗したときの終了コード(入力の誤りと同じ 1)。
const exitCodeUsage = 1

// exitCodeInterrupted はシグナルで計算を中断したときの終了コード(128 + SIGINT の 2。シェルの慣例)。
// SIGTERM による中断も同じ値にする。
const exitCodeInterrupted = 130

// interruptMessage はシグナルで中断したときに標準エラーへ出す1行を作る。
// cause は context.Cause(ctx)(例: "interrupt signal received")。
func interruptMessage(e *eeslism.InterruptedError, cause error) string {
	where := ""
	if e.Func != "" {
		where = fmt.Sprintf("(中断箇所: %s)", e.Func)
	}
	if cause == nil {
		cause = e.Err
	}
	return fmt.Sprintf("eeslism: シグナルを受けて計算を中断しました%s: %v", where, cause)
}
