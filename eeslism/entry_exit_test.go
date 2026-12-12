package eeslism

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// C版が exit(code) で終了していた致命的エラー(eeslismExit)を、Entry が
// プロセスを終了させずに *ExitError として返すことの検証。
// 以前はこれらの入力が os.Exit でテストバイナリごと終了したため、
// プロセス内のテストにできなかった(entry_log_test.go の simple_cooling_test、
// coverage_all_test.go から外していた vwv_hcldw_test 等)。

// catchExitError は f を実行し、eeslismExit による panic を回収して *ExitError を返す。
// f が正常に戻れば nil。*ExitError 以外の panic はそのまま伝える。
func catchExitError(t *testing.T, f func()) (ee *ExitError) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*ExitError)
			if !ok {
				panic(r)
			}
			ee = e
		}
	}()
	f()
	return nil
}

// exitCase は致命的エラーで終了する入力と、期待する終了コード・標準出力の断片
type exitCase struct {
	name      string
	input     string // 入力ファイル(t.TempDir にコピーして実行する)。空なら存在しないファイルを渡す
	addLog    bool   // PRINT 行に *log を付ける
	wantCode  int
	wantInOut []string // 標準出力に含まれるべき行(C版と同じ文言)
}

var entryExitCases = []exitCase{
	{
		// 流量が決まらない経路。C版(パッチ後)・Go版とも Pflow でエラー終了する
		name:     "simple_cooling_pflow",
		input:    "../tests/comparison/testdata/L2_equipment/vav_cooling/simple_cooling_test.txt",
		wantCode: EXIT_PFLOW,
		wantInOut: []string{
			"xxx <Pflow> xxx ACPath: 流量が未設定の末端経路があります NGv=1 i=0",
			"Press Hit Return Key .......",
		},
	},
	{
		// entry_log_test.go の TestEntry_LogOptionDoesNotPanic から外していたケース
		// (*log 付きで Pflow まで進み、同じく EXIT_PFLOW で終了する)
		name:     "simple_cooling_pflow_with_log",
		input:    "../tests/comparison/testdata/L2_equipment/vav_cooling/simple_cooling_test.txt",
		addLog:   true,
		wantCode: EXIT_PFLOW,
		wantInOut: []string{
			"xxx <Pflow> xxx ACPath: 流量が未設定の末端経路があります NGv=1 i=0",
		},
	},
	{
		// C版・Go版とも Syseqv の特異行列で終了する(comparison_baseline_guard_test.go)
		name:     "vwv_hcldw_matinv",
		input:    "../tests/comparison/testdata/L2_equipment/vwv/vwv_hcldw_test.txt",
		wantCode: EXIT_MATINV,
		wantInOut: []string{
			"Press Hit Return Key .......",
		},
	},
	{
		// 間仕切り壁の面積が解決できず A=-999 のまま残る(main_test.go の Test_Sample)
		name:     "radiant_floor_area_unresolved",
		input:    "../samples/radiant_floor_heating.txt",
		wantCode: 1,
		wantInOut: []string{
			"Room=Bedroom  ble=i  A=-999.000000",
			"Press Hit Return Key .......",
		},
	},
	{
		// 入力ファイルが開けない(C版 eesprera と同じ終了コード)
		name:     "missing_input",
		input:    "",
		wantCode: EXIT_INPUT,
		wantInOut: []string{
			"Press Hit Return Key .......",
		},
	},
}

// prepareExitCaseInput は tc の入力を dir にコピーし、Entry に渡すパスを返す。
func prepareExitCaseInput(t *testing.T, tc exitCase, dir string) string {
	t.Helper()
	if tc.input == "" {
		return filepath.Join(dir, "no_such_input.txt")
	}
	data, err := os.ReadFile(tc.input)
	if err != nil {
		t.Fatalf("failed to read input: %v", err)
	}
	if tc.addLog {
		s := string(data)
		i := strings.Index(s, "PRINT")
		if i < 0 {
			t.Fatal("input has no PRINT line")
		}
		j := strings.Index(s[i:], ";")
		if j < 0 {
			t.Fatal("PRINT line is not terminated")
		}
		s = s[:i+j] + " *log " + s[i+j:]
		data = []byte(s)
	}
	p := filepath.Join(dir, filepath.Base(tc.input))
	if err := os.WriteFile(p, data, 0644); err != nil {
		t.Fatalf("failed to write input copy: %v", err)
	}
	return p
}

func absBasePath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatalf("failed to resolve efl path: %v", err)
	}
	return p
}

// TestEntry_ExitErrorCodes は、C版が exit していた入力で Entry がプロセスを
// 終了させずに、C版と同じ終了コードの *ExitError を返すことを検証する。
// 終了前のメッセージ(Eprint / Preexit)も従来どおり標準出力に出ること。
func TestEntry_ExitErrorCodes(t *testing.T) {
	absEflPath := absBasePath(t)
	for _, tc := range entryExitCases {
		t.Run(tc.name, func(t *testing.T) {
			p := prepareExitCaseInput(t, tc, t.TempDir())

			var entryErr error
			out, entryErr := entryStdout(p, absEflPath)

			var ee *ExitError
			if !errors.As(entryErr, &ee) {
				t.Fatalf("Entry error = %v (%T), want *ExitError", entryErr, entryErr)
			}
			if ee.Code != tc.wantCode {
				t.Errorf("ExitError.Code = %d, want %d", ee.Code, tc.wantCode)
			}
			for _, want := range tc.wantInOut {
				if !strings.Contains(out, want+"\n") {
					t.Errorf("stdout does not contain %q\nstdout tail: %q", want, tail(out, 400))
				}
			}
		})
	}
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// TestEntry_ExitErrorDoesNotLeakFileDescriptors は、致命的エラーで Entry が
// 途中終了しても、それまでに開いた気象データ・ログファイル等のディスクリプタが
// Entry の defer で閉じられ、繰り返し呼んでも積み上がらないことを検証する。
// (os.Exit していた頃は defer が走らなかったが、プロセスごと終了するので問題に
// ならなかった。ライブラリとして呼ぶと Entry の度に漏れる)
func TestEntry_ExitErrorDoesNotLeakFileDescriptors(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("open FD の数え上げに /proc/self/fd を使うため linux 限定")
	}
	absEflPath := absBasePath(t)

	// *log 付きの Pflow エラー: 気象データ(2本)とログファイルを開いた後、
	// 日ループの途中で終了する
	tc := entryExitCases[1]
	run := func() {
		t.Helper()
		p := prepareExitCaseInput(t, tc, t.TempDir())
		var entryErr error
		entryErr = entryQuiet(p, absEflPath)
		var ee *ExitError
		if !errors.As(entryErr, &ee) || ee.Code != tc.wantCode {
			t.Fatalf("Entry error = %v, want ExitError code %d", entryErr, tc.wantCode)
		}
	}

	run()
	base := countOpenFDs(t)
	const runs = 5
	for i := 0; i < runs; i++ {
		run()
	}
	if after := countOpenFDs(t); after > base {
		t.Errorf("致命的エラーで終わる Entry() を %d 回呼んで open FD が %d → %d に増加した(リークの疑い)", runs, base, after)
	}
}

// TestEntry_ExitErrorConcurrentWithNormalRuns は、致命的エラーで終わる Entry と
// 正常に終わる Entry を並行に実行しても、互いに影響しない(エラーが他の実行に
// 波及せず、正常な実行の出力が単独実行と一致する)ことを検証する。
// go test -race で eeslismExit / recover の経路にデータ競合が無いことも確かめる。
func TestEntry_ExitErrorConcurrentWithNormalRuns(t *testing.T) {
	absEflPath := absBasePath(t)
	const normalInput = "../tests/comparison/testdata/L1_basic/simple_room_vent/simple_room_vent_test.txt"
	normalCase := exitCase{input: normalInput}

	// 基準: 正常ケースの単独実行
	single := prepareExitCaseInput(t, normalCase, t.TempDir())
	singleOut, singleErr := entryStdout(single, absEflPath)
	if singleErr != nil {
		t.Fatalf("single run: Entry failed: %v", singleErr)
	}
	want := snapshotOutputFilesIn(t, filepath.Dir(single))

	type job struct {
		path      string
		wantCode  int      // 0 なら正常終了を期待
		wantInOut []string // 致命的エラーのとき標準出力に含まれるべき行
	}
	var jobs []job
	for _, i := range []int{0, 2, 4} { // Pflow / 特異行列 / 入力ファイルなし
		tc := entryExitCases[i]
		jobs = append(jobs, job{prepareExitCaseInput(t, tc, t.TempDir()), tc.wantCode, tc.wantInOut})
	}
	for i := 0; i < 2; i++ {
		jobs = append(jobs, job{prepareExitCaseInput(t, normalCase, t.TempDir()), 0, nil})
	}

	// 標準出力相当は実行ごとの Writer に受ける(os.Stdout は差し替えない)
	errs := make([]error, len(jobs))
	outs := make([]string, len(jobs))
	var wg sync.WaitGroup
	for i := range jobs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			outs[i], errs[i] = entryStdout(jobs[i].path, absEflPath)
		}(i)
	}
	wg.Wait()

	for i, j := range jobs {
		if j.wantCode == 0 {
			if errs[i] != nil {
				t.Errorf("job %d (%s): Entry failed: %v", i, filepath.Base(j.path), errs[i])
				continue
			}
			assertSnapshotsEqual(t, want, snapshotOutputFilesIn(t, filepath.Dir(j.path)))
			if got, w := normDir(outs[i], j.path), normDir(singleOut, single); got != w {
				t.Errorf("job %d (%s): 標準出力が単独実行と一致しない\n got tail %q\nwant tail %q", i, filepath.Base(j.path), tail(got, 300), tail(w, 300))
			}
			continue
		}
		var ee *ExitError
		if !errors.As(errs[i], &ee) || ee.Code != j.wantCode {
			t.Errorf("job %d (%s): Entry error = %v, want ExitError code %d", i, filepath.Base(j.path), errs[i], j.wantCode)
		}
		// 致命的エラーのメッセージも、その実行の Writer に入る
		for _, w := range j.wantInOut {
			if !strings.Contains(outs[i], w+"\n") {
				t.Errorf("job %d (%s): stdout does not contain %q\ntail: %q", i, filepath.Base(j.path), w, tail(outs[i], 300))
			}
		}
	}
}

// TestEntry_NonExitPanicIsNotRecovered は、eeslismExit 以外の panic(ここでは
// 入力ではない PCM 比熱テーブルを入力として渡したときのゼロ除算)を Entry が
// error に変えず、元の panic 値のまま呼び出し元へ伝えることを検証する。
// CLI では従来どおり Go ランタイムの panic 表示・終了コード 2 になる
// (snapshot の L3_system/pcm_wall/pcm_spc_table と同じ)。
func TestEntry_NonExitPanicIsNotRecovered(t *testing.T) {
	absEflPath := absBasePath(t)
	p := prepareExitCaseInput(t, exitCase{input: "../tests/comparison/testdata/L3_system/pcm_wall/pcm_spc_table.txt"}, t.TempDir())

	var recovered any
	var entryErr error
	func() {
		defer func() { recovered = recover() }()
		entryErr = entryQuiet(p, absEflPath)
	}()
	if recovered == nil {
		t.Fatalf("Entry did not panic (err = %v)", entryErr)
	}
	if _, ok := recovered.(*ExitError); ok {
		t.Fatalf("panic value is *ExitError, want the original runtime error")
	}
	re, ok := recovered.(runtime.Error)
	if !ok {
		t.Fatalf("panic value = %v (%T), want runtime.Error", recovered, recovered)
	}
	if !strings.Contains(re.Error(), "integer divide by zero") {
		t.Errorf("panic value = %q, want integer divide by zero", re.Error())
	}
}

// TestEeslismExit_OutsideEntryPanics は、Entry の外で eeslismExit が呼ばれた場合
// (関数を直接呼ぶ単体テスト等)はプロセスを終了させず、*ExitError の panic として
// 呼び出し元へ伝わることを検証する。
func TestEeslismExit_OutsideEntryPanics(t *testing.T) {
	ee := catchExitError(t, func() { eeslismExit(EXIT_PFLOW) })
	if ee == nil || ee.Code != EXIT_PFLOW {
		t.Fatalf("got %v, want ExitError code %d", ee, EXIT_PFLOW)
	}
}

// TestPanicFromEeslismExit は panicFromEeslismExit が panic の発生元を正しく判別する
// ことを検証する(eeslismExit からの panic だけ true。panic 中でなければ false)。
func TestPanicFromEeslismExit(t *testing.T) {
	if panicFromEeslismExit() {
		t.Error("not panicking: got true, want false")
	}

	check := func(name string, f func(), want bool) {
		t.Helper()
		var got bool
		func() {
			defer func() {
				got = panicFromEeslismExit()
				recover()
			}()
			f()
		}()
		if got != want {
			t.Errorf("%s: panicFromEeslismExit() = %v, want %v", name, got, want)
		}
	}
	check("eeslismExit", func() { eeslismExit(1) }, true)
	check("eeslismExit (nested call)", func() { func() { eeslismExit(EXIT_MATINV) }() }, true)
	check("plain panic", func() { panic("boom") }, false)
	// 値が *ExitError でも eeslismExit 以外から起きた panic は対象外
	check("panic(&ExitError{})", func() { panic(&ExitError{Code: 3}) }, false)
	var zero int
	check("runtime error", func() { _ = 1 / zero }, false)
}

func TestExitError_Error(t *testing.T) {
	if got := (&ExitError{Code: EXIT_PFLOW}).Error(); !strings.Contains(got, "終了コード 9") || !strings.Contains(got, "EXIT_PFLOW") {
		t.Errorf("Error() = %q", got)
	}
	if got := (&ExitError{Code: 1}).Error(); !strings.Contains(got, "終了コード 1") {
		t.Errorf("Error() = %q", got)
	}
}
