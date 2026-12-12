package eeslism

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// 致命的エラー(eeslismExit)以外の panic(Go 版のバグや想定外の入力による実行時エラー、
// パーサの panic)を、ライブラリ入口(Entry / EntryWithOptions)が recover して
// *PanicError として返し、呼び出し元のプロセスを落とさないことの検証。
// CLI(main.go)は EntryOptions.PropagatePanics で従来どおり Go ランタイムの
// panic 表示・終了コード 2 になる(TestCLI_PanicKeepsGoRuntimeOutput)。

const (
	simpleVentInput = "../tests/comparison/testdata/L1_basic/simple_room_vent/simple_room_vent_test.txt"
)

// panicCase は Entry の途中で起こす panic と、期待する panic の値・発生箇所。
//
// 壊れた入力による panic はファジングでほぼすべて入力エラー(*ExitError)に直したため
// (doc/library_api_design.md「ファジング」)、*PanicError の経路は EntryOptions.testHook
// (パッケージ内テスト専用)で、正常な入力の計算途中に panic を差し込んで検証する。
type panicCase struct {
	name   string
	stage  string // testHook の段階("input": 入力読み込み直後, "day": 日ループ先頭)
	panics func() // その段階で panic を起こす
	addLog bool   // PRINT 行に *log を付ける

	wantFunc  string                    // PanicError.Func に含まれるべき関数名
	wantValue string                    // panic の値の文字列表現に含まれるべき文字列
	checkVal  func(t *testing.T, v any) // panic の値の型の確認
}

func wantRuntimeError(t *testing.T, v any) {
	t.Helper()
	if _, ok := v.(runtime.Error); !ok {
		t.Errorf("panic value = %v (%T), want runtime.Error", v, v)
	}
}

var panicTestZero int // ゼロ除算をコンパイル時に検出させないための変数

var entryPanicCases = []panicCase{
	{
		// 日ループ中(気象データを開いた後)の実行時エラー: ゼロ除算
		name:      "day_divide_by_zero",
		stage:     "day",
		panics:    func() { _ = 1 / panicTestZero },
		wantFunc:  "eeslism.",
		wantValue: "integer divide by zero",
		checkVal:  wantRuntimeError,
	},
	{
		// 入力読み込み直後に strconv のエラーをそのまま panic する(旧パーサの panic(err) 相当)
		name:  "input_strconv_error",
		stage: "input",
		panics: func() {
			_, err := strconv.ParseFloat("abc", 64)
			panic(err)
		},
		wantFunc:  "eeslism.",
		wantValue: `parsing "abc": invalid syntax`,
		checkVal: func(t *testing.T, v any) {
			t.Helper()
			if _, ok := v.(*strconv.NumError); !ok {
				t.Errorf("panic value = %v (%T), want *strconv.NumError", v, v)
			}
		},
	},
	{
		// 入力読み込み直後(ログファイルを開いた後)の nil 参照
		name:  "input_nil_deref",
		stage: "input",
		panics: func() {
			var rm *ROOM
			_ = rm.Name
		},
		wantFunc:  "eeslism.",
		wantValue: "nil pointer dereference",
		checkVal:  wantRuntimeError,
	},
	{
		// 文字列の panic
		name:      "input_string",
		stage:     "input",
		panics:    func() { panic("Invalid ble 'Q'") },
		wantFunc:  "eeslism.",
		wantValue: "Invalid ble 'Q'",
		checkVal: func(t *testing.T, v any) {
			t.Helper()
			if _, ok := v.(string); !ok {
				t.Errorf("panic value = %v (%T), want string", v, v)
			}
		},
	},
}

// hook は tc.stage で tc.panics を呼ぶ EntryOptions.testHook を返す。
func (tc panicCase) hook() func(string) {
	return func(stage string) {
		if stage == tc.stage {
			tc.panics()
		}
	}
}

// preparePanicCaseInput は正常な入力(simple_room_vent)を dir に書き、Entry に渡すパスを返す。
func preparePanicCaseInput(t *testing.T, tc panicCase, dir string) string {
	t.Helper()
	return prepareExitCaseInput(t, exitCase{input: simpleVentInput, addLog: tc.addLog}, dir)
}

// entryPanic は tc の panic を差し込んで EntryWithOptions を呼ぶ(標準出力は out、nil なら捨てる)。
func entryPanic(tc panicCase, p, eflPath string, out io.Writer) error {
	if out == nil {
		out = io.Discard
	}
	return EntryWithOptions(p, eflPath, EntryOptions{Stdout: out, Stderr: os.Stderr, testHook: tc.hook()})
}

// checkPanicError は err が tc に合う *PanicError であることを検証する。
func checkPanicError(t *testing.T, tc panicCase, err error) {
	t.Helper()
	var pe *PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("Entry error = %v (%T), want *PanicError", err, err)
	}
	var ee *ExitError
	if errors.As(err, &ee) {
		t.Errorf("*PanicError unexpectedly unwraps to *ExitError")
	}
	if pe.Value == nil {
		t.Fatal("PanicError.Value is nil")
	}
	tc.checkVal(t, pe.Value)
	if !strings.Contains(pe.Error(), tc.wantValue) {
		t.Errorf("Error() = %q, want it to contain %q", pe.Error(), tc.wantValue)
	}
	if !strings.HasPrefix(pe.Func, eeslismPkgPrefix) || !strings.Contains(pe.Func, tc.wantFunc) {
		t.Errorf("Func = %q, want eeslism function containing %q", pe.Func, tc.wantFunc)
	}
	if pe.File == "" || pe.Line <= 0 {
		t.Errorf("File:Line = %q:%d, want the panic location", pe.File, pe.Line)
	}
	// Error() は「どの関数(ファイル:行)で何が起きたか」を1行で示す
	short := shortFuncName(pe.Func)
	if want := short + " (" + filepath.Base(pe.File) + ":" + strconv.Itoa(pe.Line) + ") で panic: "; !strings.Contains(pe.Error(), want) {
		t.Errorf("Error() = %q, want it to contain %q", pe.Error(), want)
	}
	if strings.Contains(pe.Error(), "\n") {
		t.Errorf("Error() should be a single line: %q", pe.Error())
	}
	// Stack は panic の発生箇所から入口までのスタックトレース
	stack := string(pe.Stack)
	for _, want := range []string{"goroutine ", short, "EntryWithOptions"} {
		if !strings.Contains(stack, want) {
			t.Errorf("Stack does not contain %q:\n%s", want, stack)
		}
	}
	// 値が error なら Unwrap で元の値に届く
	if ve, ok := pe.Value.(error); ok {
		if !errors.Is(err, ve) {
			t.Errorf("errors.Is(err, panic value) = false")
		}
		if errors.Unwrap(pe) != ve {
			t.Errorf("errors.Unwrap(pe) = %v, want %v", errors.Unwrap(pe), ve)
		}
	} else if errors.Unwrap(pe) != nil {
		t.Errorf("errors.Unwrap(pe) = %v, want nil for non-error panic value", errors.Unwrap(pe))
	}
}

// TestEntry_PanicReturnsPanicError は、panic で終わる入力で EntryWithOptions が
// プロセスを落とさずに *PanicError(値・発生箇所・スタック)を返すことを検証する。
func TestEntry_PanicReturnsPanicError(t *testing.T) {
	absEflPath := absBasePath(t)
	for _, tc := range entryPanicCases {
		t.Run(tc.name, func(t *testing.T) {
			p := preparePanicCaseInput(t, tc, t.TempDir())
			var err error
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("EntryWithOptions panicked: %v", r)
					}
				}()
				err = entryPanic(tc, p, absEflPath, nil)
			}()
			checkPanicError(t, tc, err)
		})
	}
}

// TestEntry_PanicReturnsPanicError_Entry は、互換の入口 Entry が使う既定のオプション
// (entryOptions)が panic を recover する側(PropagatePanics=false)であり、その既定のまま
// panic を差し込むと *PanicError が返ることを検証する(CLI 以外のライブラリ利用者向けの既定)。
func TestEntry_PanicReturnsPanicError_Entry(t *testing.T) {
	opts := entryOptions()
	if opts.PropagatePanics || opts.Stdout != os.Stdout || opts.Stderr != os.Stderr {
		t.Fatalf("entryOptions() = %+v, want os.Stdout/os.Stderr without PropagatePanics", opts)
	}
	absEflPath := absBasePath(t)
	tc := entryPanicCases[0]
	p := preparePanicCaseInput(t, tc, t.TempDir())
	opts.testHook = tc.hook()
	var err error
	captureStdout(t, func() { err = EntryWithOptions(p, absEflPath, opts) })
	checkPanicError(t, tc, err)
}

// TestEntry_PropagatePanics は、EntryOptions.PropagatePanics のとき(CLI の経路)、
// 致命的エラー以外の panic を recover せず元の値のまま呼び出し元へ伝えることを検証する。
// 致命的エラーは PropagatePanics でも *ExitError で返る。
func TestEntry_PropagatePanics(t *testing.T) {
	absEflPath := absBasePath(t)
	p := preparePanicCaseInput(t, entryPanicCases[0], t.TempDir())

	var recovered any
	var entryErr error
	func() {
		defer func() { recovered = recover() }()
		entryErr = EntryWithOptions(p, absEflPath, EntryOptions{Stdout: io.Discard, PropagatePanics: true, testHook: entryPanicCases[0].hook()})
	}()
	if recovered == nil {
		t.Fatalf("Entry did not panic (err = %v)", entryErr)
	}
	re, ok := recovered.(runtime.Error)
	if !ok {
		t.Fatalf("panic value = %v (%T), want the original runtime.Error", recovered, recovered)
	}
	if !strings.Contains(re.Error(), "integer divide by zero") {
		t.Errorf("panic value = %q, want integer divide by zero", re.Error())
	}

	// 致命的エラーは PropagatePanics でも error で返る
	ep := prepareExitCaseInput(t, entryExitCases[0], t.TempDir())
	err := EntryWithOptions(ep, absEflPath, EntryOptions{PropagatePanics: true})
	var ee *ExitError
	if !errors.As(err, &ee) || ee.Code != entryExitCases[0].wantCode {
		t.Errorf("Entry error = %v, want ExitError code %d", err, entryExitCases[0].wantCode)
	}
}

// TestEntry_PanicThenNormalRunIsUnaffected は、panic で終わった実行のあと同じプロセスで
// 正常な実行を続けても、結果(出力ファイル・標準出力)が単独実行と一致する
// (panic による状態汚染が無い)ことを検証する。
func TestEntry_PanicThenNormalRunIsUnaffected(t *testing.T) {
	absEflPath := absBasePath(t)
	normalCase := exitCase{input: simpleVentInput}

	before := prepareExitCaseInput(t, normalCase, t.TempDir())
	beforeOut, err := entryStdout(before, absEflPath)
	if err != nil {
		t.Fatalf("normal run before panics: %v", err)
	}
	want := snapshotOutputFilesIn(t, filepath.Dir(before))

	for _, tc := range entryPanicCases {
		var pe *PanicError
		if err := entryPanic(tc, preparePanicCaseInput(t, tc, t.TempDir()), absEflPath, nil); !errors.As(err, &pe) {
			t.Fatalf("%s: Entry error = %v, want *PanicError", tc.name, err)
		}
	}

	after := prepareExitCaseInput(t, normalCase, t.TempDir())
	afterOut, err := entryStdout(after, absEflPath)
	if err != nil {
		t.Fatalf("normal run after panics: %v", err)
	}
	assertSnapshotsEqual(t, want, snapshotOutputFilesIn(t, filepath.Dir(after)))
	if got, w := normDir(afterOut, after), normDir(beforeOut, before); got != w {
		t.Errorf("標準出力が panic 前の実行と一致しない\n got tail %q\nwant tail %q", tail(got, 300), tail(w, 300))
	}
}

// TestEntry_PanicConcurrentWithNormalRuns は、panic で終わる実行と正常な実行を並行に
// 行っても、panic が他の実行に波及せず、正常な実行の結果が単独実行と一致することを検証する。
// go test -race で recover の経路にデータ競合が無いことも確かめる。
func TestEntry_PanicConcurrentWithNormalRuns(t *testing.T) {
	absEflPath := absBasePath(t)
	normalCase := exitCase{input: simpleVentInput}

	single := prepareExitCaseInput(t, normalCase, t.TempDir())
	singleOut, singleErr := entryStdout(single, absEflPath)
	if singleErr != nil {
		t.Fatalf("single run: Entry failed: %v", singleErr)
	}
	want := snapshotOutputFilesIn(t, filepath.Dir(single))

	type job struct {
		path  string
		panic *panicCase // nil なら正常終了を期待
	}
	jobs := []job{{preparePanicCaseInput(t, entryPanicCases[0], t.TempDir()), &entryPanicCases[0]}}
	for i := 0; i < 2; i++ {
		jobs = append(jobs, job{prepareExitCaseInput(t, normalCase, t.TempDir()), nil})
	}

	errs := make([]error, len(jobs))
	outs := make([]string, len(jobs))
	var wg sync.WaitGroup
	for i := range jobs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if jobs[i].panic != nil {
				var sb strings.Builder
				errs[i] = entryPanic(*jobs[i].panic, jobs[i].path, absEflPath, &sb)
				outs[i] = sb.String()
				return
			}
			outs[i], errs[i] = entryStdout(jobs[i].path, absEflPath)
		}(i)
	}
	wg.Wait()

	for i, j := range jobs {
		if j.panic != nil {
			checkPanicError(t, *j.panic, errs[i])
			continue
		}
		if errs[i] != nil {
			t.Errorf("job %d: Entry failed: %v", i, errs[i])
			continue
		}
		assertSnapshotsEqual(t, want, snapshotOutputFilesIn(t, filepath.Dir(j.path)))
		if got, w := normDir(outs[i], j.path), normDir(singleOut, single); got != w {
			t.Errorf("job %d: 標準出力が単独実行と一致しない\n got tail %q\nwant tail %q", i, tail(got, 300), tail(w, 300))
		}
	}
}

// TestEntry_PanicDoesNotLeakFileDescriptors は、panic で Entry が途中終了しても、
// それまでに開いた気象データ・ログファイル等のディスクリプタが閉じられ、
// 繰り返し呼んでも積み上がらないことを検証する。
func TestEntry_PanicDoesNotLeakFileDescriptors(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("open FD の数え上げに /proc/self/fd を使うため linux 限定")
	}
	absEflPath := absBasePath(t)

	// 日ループ中のゼロ除算(気象データを開いた後)と、
	// ログファイル(*log)を開いた後の入力読み込み直後の nil 参照の2種
	withLog := entryPanicCases[2]
	withLog.addLog = true
	cases := []panicCase{entryPanicCases[0], withLog}
	run := func() {
		t.Helper()
		for _, tc := range cases {
			p := preparePanicCaseInput(t, tc, t.TempDir())
			var pe *PanicError
			if err := entryPanic(tc, p, absEflPath, nil); !errors.As(err, &pe) {
				t.Fatalf("%s: Entry error = %v, want *PanicError", tc.name, err)
			}
			if tc.addLog {
				if _, err := os.Stat(strings.TrimSuffix(p, ".txt") + ".log"); err != nil {
					t.Fatalf("%s: log file was not opened: %v", tc.name, err)
				}
			}
		}
	}

	run()
	base := countOpenFDs(t)
	const runs = 5
	for i := 0; i < runs; i++ {
		run()
	}
	if after := countOpenFDs(t); after > base {
		t.Errorf("panic で終わる Entry() を %d 回呼んで open FD が %d → %d に増加した(リークの疑い)", runs, base, after)
	}
}

// TestNewPanicError は newPanicError が panic の発生箇所(runtime のフレームを飛ばした
// eeslism パッケージ内のフレーム)を特定し、panic 中でなければ nil を返すことを検証する。
func TestNewPanicError(t *testing.T) {
	if pe := newPanicError(); pe != nil {
		t.Errorf("not panicking: got %+v, want nil", pe)
	}

	catch := func(f func()) (pe *PanicError) {
		defer func() {
			pe = newPanicError()
			if pe != nil {
				pe.Value = recover()
			}
		}()
		f()
		return nil
	}

	var zero int
	pe := catch(func() { _ = 1 / zero })
	if pe == nil || !strings.HasPrefix(pe.Func, eeslismPkgPrefix+"TestNewPanicError") {
		t.Errorf("runtime error: got %+v, want Func in TestNewPanicError", pe)
	}
	if _, ok := pe.Value.(runtime.Error); !ok {
		t.Errorf("Value = %T, want runtime.Error", pe.Value)
	}

	// 標準ライブラリ内の panic は、それを呼んだ eeslism の関数を発生箇所とする
	n := -1
	pe = catch(func() { _ = strings.Repeat("x", n) })
	if pe == nil || !strings.HasPrefix(pe.Func, eeslismPkgPrefix+"TestNewPanicError") {
		t.Errorf("stdlib panic: got Func %q, want the eeslism caller", pe.Func)
	}
	if !strings.Contains(string(pe.Stack), "strings.Repeat") {
		t.Errorf("Stack does not contain strings.Repeat:\n%s", pe.Stack)
	}

	if got := (&PanicError{Value: "boom"}).Error(); got != "eeslism: panic: boom" {
		t.Errorf("Error() without location = %q", got)
	}
	if got := shortFuncName("github.com/archlabjp/eeslism-go/eeslism.(*simRun).dayLoop"); got != "(*simRun).dayLoop" {
		t.Errorf("shortFuncName = %q", got)
	}
}

// TestCLI_PanicKeepsGoRuntimeOutput は、CLI(main.go)の経路(PropagatePanics: true)では
// 従来どおり Go の panic が recover されず、Go ランタイムの panic 表示(発生箇所を起点とする
// スタックトレース)と終了コード 2 で終わることを検証する。
//
// 壊れた入力による panic は入力エラーに直したので、panic は testHook で差し込む。testHook は
// パッケージ外(main)から設定できないため、main.go と同じ呼び出しをするヘルパーを
// テストバイナリの子プロセスで実行する(テストのゴルーチンの外で panic させ、testing の
// recover を通さない)。main.go が PropagatePanics: true で呼んでいることはソースで確認する。
func TestCLI_PanicKeepsGoRuntimeOutput(t *testing.T) {
	if p := os.Getenv("EESLISM_CLI_PANIC_HELPER"); p != "" {
		done := make(chan struct{})
		go func() {
			defer close(done)
			tc := entryPanicCases[0]
			// main.go と同じオプション(+ panic の差し込み)
			EntryWithOptions(p, os.Getenv("EESLISM_CLI_PANIC_EFL"), EntryOptions{
				Stdout: os.Stdout, Stderr: os.Stderr, PropagatePanics: true, testHook: tc.hook()})
		}()
		<-done
		t.Fatal("EntryWithOptions returned without panicking")
	}

	src, err := os.ReadFile("../main.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "PropagatePanics: true") {
		t.Fatalf("main.go does not call EntryWithOptions with PropagatePanics: true")
	}

	absEflPath := absBasePath(t)
	dir := t.TempDir()
	p := preparePanicCaseInput(t, entryPanicCases[0], dir)
	cmd := exec.Command(os.Args[0], "-test.run=^TestCLI_PanicKeepsGoRuntimeOutput$")
	cmd.Env = append(os.Environ(), "EESLISM_CLI_PANIC_HELPER="+p, "EESLISM_CLI_PANIC_EFL="+absEflPath)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
		t.Fatalf("exit = %v, want exit code 2\nstderr:\n%s", err, stderr.String())
	}
	se := stderr.String()
	if !regexp.MustCompile(`^panic: runtime error: integer divide by zero\n\ngoroutine \d+ \[running\]:\n`).MatchString(se) {
		t.Errorf("stderr does not start with the Go runtime panic header:\n%s", se)
	}
	if strings.Contains(se, "recovered") || strings.Contains(se, "PanicError") {
		t.Errorf("stderr shows a recovered/re-panicked panic:\n%s", se)
	}
	// スタックトレースの起点は panic の発生箇所(recover 処理や再 panic ではない)
	lines := strings.Split(se, "\n")
	if len(lines) < 4 || !strings.HasPrefix(lines[3], eeslismPkgPrefix) || strings.Contains(lines[3], "EntryWithOptions.func") {
		t.Errorf("first stack frame = %q, want the panicking eeslism function", lines[3])
	}
}
