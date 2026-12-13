package eeslism

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// context による中断(EntryContext、cancel.go)のテスト。
// doc/library_api_design.md「context による中断」参照。

// ctxAnnualDir は年間計算(L4_annual)のケースのディレクトリ。
const ctxAnnualDir = "../tests/comparison/testdata/L4_annual/standard_house"

// ctxSlowCase は既知の「遅い入力」(C版も同じく遅い。壊れた入力のファジングで
// ハングとして見つかったもの)。シードに最小限の置換を施して作る。
type ctxSlowCase struct {
	name     string
	seed     string // testdata/fuzzseeds のファイル名、または .txt のパス
	old, new string // 置換(old が空なら置換しない)
	before   string // new を差し込む位置の行(old が空のとき。その行の直前に差し込む)
	wantFunc string // 中断を検出する関数(InterruptedError.Func)。そこで回り続けている
}

var ctxSlowCases = []ctxSlowCase{
	// 窓の高さが負: 日影計算の格子(SHADOW の loopA/loopB)が巨大になる。C版 108 秒・Go 58 秒
	{name: "window_negative_height", seed: "sblk_shadow.txt",
		old: "-xyb 1.0 0.8 -WH 2.0 1.5", new: "-xyb 1.0 0.8 -WH 2.0 -273.15", wantFunc: "SHADOW"},
	// 日影計算の格子の大きさ DE が微小: 同じく SHADOW
	{name: "shadow_tiny_grid", seed: "sblk_shadow.txt",
		before: "COORDNT", new: "DIVID\n\tDE 0.01 MONT 1000 ;\n*\n", wantFunc: "SHADOW"},
	// モンテカルロ法の光線数が巨大: 前処理(newShadowCalc の FFACTOR_LP)で回り続ける
	{name: "montecarlo_huge_rays", seed: "sblk_shadow.txt",
		before: "COORDNT", new: "DIVID\n\tDE 100 MONT 2000000000 ;\n*\n", wantFunc: "FFACTOR_LP"},
	// PCM の比熱の数値積分の分割数が巨大: FNPCMStatefun の温度分割のループ(収束計算の中)
	{name: "pcm_divtemp_1e9", seed: "pcm_wall.txt",
		old: "DivTemp=10", new: "DivTemp=1e9", wantFunc: "FNPCMStatefun"},
	// 収束しない系で最大収束回数が巨大: 収束計算のループ(vavLoop)
	{name: "convergence_maxiterate", seed: "../tests/comparison/testdata/L2_equipment/evpcooling/evpcooling_test.txt",
		old: "RUN (7/15) 7/20-7/22 ;", new: "RUN (7/15) 7/20-7/22 MaxIterate=2000000000 ;", wantFunc: "(*simRun).vavLoop"},
}

// ctxReturnSlack は期限を過ぎてから返るまでに許す遅れ。
// 確かめたいのは「期限で速やかに止まる」ことで、止まらなければ年間計算は十数秒
// (-race ではその数倍)、ctxSlowCases は数十秒以上かかる。遅れの許容をそれより十分短い
// 数秒にしておけば、止まらない退行は検出しつつ、高負荷のマシン(load average 11 で
// 100ms を超えた)や -race の遅さでは落ちない。
const ctxReturnSlack = 3 * time.Second

// ctxSlowDeadlines は遅い入力の中断テストで順に試す期限。
func ctxSlowDeadlines(first time.Duration) []time.Duration {
	return []time.Duration{first, 4 * first, 16 * first}
}

// assertReturnedSoon は期限 deadline の計算が開始から elapsed で返ったとき、
// 期限からの遅れが ctxReturnSlack 以内であることを確かめる。
func assertReturnedSoon(t *testing.T, elapsed, deadline time.Duration) {
	t.Helper()
	if late := elapsed - deadline; late > ctxReturnSlack {
		t.Errorf("returned %v after the deadline %v (elapsed %v), want < %v", late, deadline, elapsed, ctxReturnSlack)
	}
}

// ctxSlowInput はケースの入力テキストを作る。
func ctxSlowInput(t *testing.T, tc ctxSlowCase) string {
	t.Helper()
	p := tc.seed
	if !strings.Contains(p, "/") {
		p = filepath.Join("testdata", "fuzzseeds", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	switch {
	case tc.old != "":
		if !strings.Contains(s, tc.old) {
			t.Fatalf("%s: %q not found in %s", tc.name, tc.old, p)
		}
		s = strings.Replace(s, tc.old, tc.new, 1)
	case tc.before != "":
		i := strings.Index(s, "\n"+tc.before+"\n")
		if i < 0 {
			t.Fatalf("%s: line %q not found in %s", tc.name, tc.before, p)
		}
		s = s[:i+1] + tc.new + s[i+1:]
	}
	return s
}

// ctxRunMem は input をメモリ上の入出力で EntryContext に渡す(カタログは fuzzCatalog)。
func ctxRunMem(ctx context.Context, t *testing.T, input string, opts EntryOptions) (*MemOutput, error) {
	t.Helper()
	out := NewMemOutput()
	opts.InputFS = mapFSOf(map[string][]byte{"case.txt": []byte(input)})
	opts.CatalogFS = fuzzCatalog(t)
	opts.Output = out
	return out, EntryContext(ctx, "case.txt", ".", opts)
}

// ctxAnnualInput は年間計算の入力を返す。
func ctxAnnualInput(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ctxAnnualDir, "annual_test.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// assertInterrupted は err が want を包んだ *InterruptedError であることを確かめる。
func assertInterrupted(t *testing.T, err error, want error) *InterruptedError {
	t.Helper()
	var ie *InterruptedError
	if !errors.As(err, &ie) {
		t.Fatalf("err = %T %v, want *InterruptedError", err, err)
	}
	if !errors.Is(err, want) {
		t.Fatalf("errors.Is(%v, %v) = false", err, want)
	}
	var ee *ExitError
	var pe *PanicError
	if errors.As(err, &ee) || errors.As(err, &pe) {
		t.Fatalf("InterruptedError must not match *ExitError / *PanicError: %v", err)
	}
	return ie
}

// TestEntry_ContextCanceledBeforeStart: 開始前に取り消し済みの ctx なら、何も読み書きせずにすぐ返る。
func TestEntry_ContextCanceledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout bytes.Buffer
	start := time.Now()
	out, err := ctxRunMem(ctx, t, ctxAnnualInput(t), EntryOptions{Stdout: &stdout})
	elapsed := time.Since(start)
	ie := assertInterrupted(t, err, context.Canceled)
	if ie.Func != "EntryContext" {
		t.Errorf("Func = %q, want EntryContext", ie.Func)
	}
	if elapsed > 50*time.Millisecond {
		t.Errorf("returned after %v, want immediately", elapsed)
	}
	if names := out.Names(); len(names) != 0 {
		t.Errorf("files created: %v", names)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout written: %q", stdout.String())
	}
	if want := "eeslism: 計算を中断しました (EntryContext): context canceled"; err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}

	// 期限切れも同じ
	dctx, dcancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer dcancel()
	_, err = ctxRunMem(dctx, t, ctxAnnualInput(t), EntryOptions{})
	assertInterrupted(t, err, context.DeadlineExceeded)
}

// TestEntry_ContextNil: nil の ctx はエラー(計算しない)。
func TestEntry_ContextNil(t *testing.T) {
	//lint:ignore SA1012 nil ctx の扱いを確かめる
	err := EntryContext(nil, "case.txt", ".", EntryOptions{}) //nolint:staticcheck
	if !errors.Is(err, errNilContext) {
		t.Fatalf("err = %v, want errNilContext", err)
	}
}

// TestEntry_ContextAnnualDeadline: 年間計算(通常十数秒)を数百 ms の期限で止められ、
// 期限から十分短い時間で返る。途中まで書いた出力に .es(_bdh.es を除く)は無い。
func TestEntry_ContextAnnualDeadline(t *testing.T) {
	const deadline = 300 * time.Millisecond
	input := ctxAnnualInput(t)
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	start := time.Now()
	out, err := ctxRunMem(ctx, t, input, EntryOptions{WriteWorkFiles: true})
	elapsed := time.Since(start)
	assertInterrupted(t, err, context.DeadlineExceeded)
	assertReturnedSoon(t, elapsed, deadline)
	t.Logf("elapsed %v, err %v", elapsed, err)

	// 途中終了時に残るもの: 前処理の .ewk・<出力名>.log・_bdh.es(計算前に書く)。.es は最後に一括で書くので無い。
	names := out.Names()
	t.Logf("files: %v", names)
	for _, n := range names {
		if strings.HasSuffix(n, ".es") && !strings.HasSuffix(n, "_bdh.es") {
			t.Errorf("unexpected .es after interruption: %s", n)
		}
	}
	for _, want := range []string{"case.log", "casebdata.ewk"} {
		if _, ok := out.File(want); !ok {
			t.Errorf("%s not written before interruption (files %v)", want, names)
		}
	}
}

// TestEntry_ContextSlowInputs: 既知の遅い入力(C版も遅い)が期限で止まり、どのループで
// 回っていたか(InterruptedError.Func)が分かる。
func TestEntry_ContextSlowInputs(t *testing.T) {
	const deadline = 300 * time.Millisecond
	for _, tc := range ctxSlowCases {
		t.Run(tc.name, func(t *testing.T) {
			input := ctxSlowInput(t, tc)
			// 負荷が高いと、期限の時点で計算がまだ遅いループの手前の段階にいることがある
			// (例: SHADOW の前の MONTE_CARLO で中断)。そのときは期限を延ばしてやり直し、
			// 遅いループそのものが中断できることを確かめる。
			for i, d := range ctxSlowDeadlines(deadline) {
				ctx, cancel := context.WithTimeout(context.Background(), d)
				start := time.Now()
				_, err := ctxRunMem(ctx, t, input, EntryOptions{})
				elapsed := time.Since(start)
				cancel()
				ie := assertInterrupted(t, err, context.DeadlineExceeded)
				assertReturnedSoon(t, elapsed, d)
				t.Logf("deadline %v, elapsed %v: %v", d, elapsed, err)
				if ie.Func == tc.wantFunc {
					break
				}
				if i == len(ctxSlowDeadlines(deadline))-1 {
					t.Errorf("interrupted in %q, want %q", ie.Func, tc.wantFunc)
				}
			}
		})
	}
}

// TestEntry_ContextPropagatePanics: PropagatePanics でも中断は error で返る(panic にしない)。
func TestEntry_ContextPropagatePanics(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	opts := EntryOptions{PropagatePanics: true, testHook: func(stage string) {
		if stage == "day" {
			cancel()
		}
	}}
	_, err := ctxRunMem(ctx, t, ctxAnnualInput(t), opts)
	ie := assertInterrupted(t, err, context.Canceled)
	if ie.Func != "(*simRun).dayLoop" {
		t.Errorf("Func = %q, want (*simRun).dayLoop", ie.Func)
	}
}

// TestEntry_ContextNoLeak: 中断のあと FD が増えず、ゴルーチンが残らない
// (OS のディスクに書く経路と、メモリの経路の両方)。
func TestEntry_ContextNoLeak(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("open FD の数え上げに /proc/self/fd を使うため linux 限定")
	}
	eflAbs := absBasePath(t)
	pcm := ctxSlowInput(t, ctxSlowCases[3])    // 収束計算の中の PCM(気象データ・ログを開いた後)
	window := ctxSlowInput(t, ctxSlowCases[0]) // 日影(.gchi を開いた後)
	runDisk := func(input string) {
		dir := t.TempDir()
		p := filepath.Join(dir, "case.txt")
		if err := os.WriteFile(p, []byte(input+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		err := EntryContext(ctx, p, eflAbs, EntryOptions{})
		assertInterrupted(t, err, context.DeadlineExceeded)
	}
	runMem := func(input string) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		_, err := ctxRunMem(ctx, t, input, EntryOptions{})
		assertInterrupted(t, err, context.DeadlineExceeded)
	}
	runDisk(pcm)
	runDisk(window)
	runMem(pcm)
	runtime.GC()
	baseFD := countOpenFDs(t)
	baseG := runtime.NumGoroutine()
	for i := 0; i < 3; i++ {
		runDisk(pcm)
		runDisk(window)
		runMem(pcm)
		runMem(window)
	}
	if after := countOpenFDs(t); after > baseFD {
		t.Errorf("open FD %d → %d after interrupted runs", baseFD, after)
	}
	// context.WithTimeout のタイマーのゴルーチン等が片付くまで少し待つ
	var g int
	for i := 0; i < 50; i++ {
		if g = runtime.NumGoroutine(); g <= baseG {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if g > baseG {
		buf := make([]byte, 1<<20)
		t.Errorf("goroutines %d → %d after interrupted runs\n%s", baseG, g, buf[:runtime.Stack(buf, true)])
	}
}

// ctxCaseInputs は並行・再実行のテストに使う短い正常ケース(日影・PCM・VAV・年間住宅の1日)。
var ctxNormalSeeds = []string{"sblk_shadow.txt", "pcm_wall.txt", "vav.txt", "annual_house.txt"}

func ctxNormalInput(t *testing.T, seed string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "fuzzseeds", seed))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ctxResult は1回の実行の出力(ファイル・標準出力・エラー)。
type ctxResult struct {
	files  map[string][]byte
	stdout string
	err    string
}

func ctxRun(ctx context.Context, t *testing.T, input string) ctxResult {
	t.Helper()
	var stdout bytes.Buffer
	out, err := ctxRunMem(ctx, t, input, EntryOptions{Stdout: &stdout, Stderr: io.Discard, WriteWorkFiles: true})
	r := ctxResult{files: out.Files(), stdout: stdout.String()}
	if err != nil {
		r.err = err.Error()
	}
	return r
}

func diffCtxResult(t *testing.T, label string, got, want ctxResult) {
	t.Helper()
	if got.err != want.err {
		t.Errorf("%s: err %q, want %q", label, got.err, want.err)
	}
	if got.stdout != want.stdout {
		t.Errorf("%s: stdout differs", label)
	}
	var names []string
	for n := range want.files {
		names = append(names, n)
	}
	for n := range got.files {
		if _, ok := want.files[n]; !ok {
			t.Errorf("%s: extra file %s", label, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if g, ok := got.files[n]; !ok {
			t.Errorf("%s: missing file %s", label, n)
		} else if !bytes.Equal(g, want.files[n]) {
			t.Errorf("%s: %s differs", label, n)
		}
	}
}

// TestEntry_ContextNotCanceledMatches: 中断しない ctx(取り消し可能だが取り消さない)の結果は
// EntryWithOptions(context.Background)と完全に一致する(確認の経路を通っても結果は変わらない)。
// 中断のあと同じプロセスで正常実行しても一致する。
func TestEntry_ContextNotCanceledMatches(t *testing.T) {
	for _, seed := range ctxNormalSeeds {
		t.Run(seed, func(t *testing.T) {
			input := ctxNormalInput(t, seed)
			want := ctxRun(context.Background(), t, input)
			if want.err != "" {
				t.Fatalf("baseline failed: %s", want.err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			diffCtxResult(t, "cancellable ctx", ctxRun(ctx, t, input), want)

			// 途中で中断してから、同じ入力を正常に実行
			ictx, icancel := context.WithCancel(context.Background())
			_, err := ctxRunMem(ictx, t, input, EntryOptions{testHook: func(stage string) {
				if stage == "day" {
					icancel()
				}
			}})
			assertInterrupted(t, err, context.Canceled)
			diffCtxResult(t, "after interruption", ctxRun(context.Background(), t, input), want)
		})
	}
}

// TestEntry_ContextConcurrent: 並行実行で1本を中断しても、他の結果は単独実行と一致する(-race)。
func TestEntry_ContextConcurrent(t *testing.T) {
	want := map[string]ctxResult{}
	for _, seed := range ctxNormalSeeds {
		want[seed] = ctxRun(context.Background(), t, ctxNormalInput(t, seed))
	}
	slow := ctxSlowInput(t, ctxSlowCases[3]) // PCM DivTemp=1e9
	annual := ctxAnnualInput(t)

	var wg sync.WaitGroup
	results := make([]ctxResult, len(ctxNormalSeeds))
	errs := make([]error, 2)
	// 中断する2本: 遅い入力を期限で、年間計算を途中で cancel
	ctx1, cancel1 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel1()
	ctx2, cancel2 := context.WithCancel(context.Background())
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, errs[0] = ctxRunMem(ctx1, t, slow, EntryOptions{})
	}()
	go func() {
		defer wg.Done()
		time.AfterFunc(150*time.Millisecond, cancel2)
		_, errs[1] = ctxRunMem(ctx2, t, annual, EntryOptions{})
	}()
	for i, seed := range ctxNormalSeeds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			results[i] = ctxRun(ctx, t, ctxNormalInput(t, seed))
		}()
	}
	wg.Wait()
	assertInterrupted(t, errs[0], context.DeadlineExceeded)
	assertInterrupted(t, errs[1], context.Canceled)
	for i, seed := range ctxNormalSeeds {
		diffCtxResult(t, fmt.Sprintf("concurrent %s", seed), results[i], want[seed])
	}
}

// TestFuzzSlowInputsInterrupted: ファジングのハーネス(runFuzzEntry)で既知の遅い入力を回すと、
// 期限で中断されて(slow)返り、試行のゴルーチンが残らない(以前はタイマーで見切って
// ゴルーチンを残していた)。
func TestFuzzSlowInputsInterrupted(t *testing.T) {
	catalog := fuzzCatalog(t)
	base := runtime.NumGoroutine()
	for _, tc := range ctxSlowCases {
		// 負荷で手前の段階で中断されたときは期限を延ばしてやり直す(TestEntry_ContextSlowInputs 参照)。
		ds := ctxSlowDeadlines(200 * time.Millisecond)
		for i, d := range ds {
			out := runFuzzEntry(t, ctxSlowInput(t, tc), catalog, d)
			if out.hung || !out.slow {
				t.Fatalf("%s: hung=%v slow=%v err=%v\n%s", tc.name, out.hung, out.slow, out.err, out.stack)
			}
			var ie *InterruptedError
			if errors.As(out.err, &ie) && ie.Func == tc.wantFunc {
				break
			}
			if i == len(ds)-1 {
				t.Errorf("%s: err = %v, want interruption in %s", tc.name, out.err, tc.wantFunc)
			}
		}
	}
	var g int
	for i := 0; i < 50; i++ {
		if g = runtime.NumGoroutine(); g <= base {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("goroutines %d → %d after slow fuzz inputs", base, g)
}
