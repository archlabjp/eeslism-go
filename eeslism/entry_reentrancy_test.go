package eeslism

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// TestEntry_TwiceProducesIdenticalOutput は、同一プロセス内で Entry() を
// 2 回連続で呼んだときに 2 回目の出力が 1 回目と完全に一致することを検証する。
//
// これは「ライブラリとして使う」ための最低条件である。C 版の static 変数を
// 移植したパッケージ変数(現在は SIMCONTL.Runtime に移設済み)が
// 呼び出し間で残ると、2 回目の日平均の除数や気象データの日次キャッシュが
// 壊れて別の結果になる。
//
// 意図的に ResetGlobalState() を呼ばずに Entry() だけを 2 回呼ぶ。
// リセットは Entry() 自身の責務であり、呼び出し側に強制してはならない。
// (テストハーネスが明示的にリセットしていたから逐次実行が通っていた、
// という状態に後戻りしないための回帰テスト)
func TestEntry_TwiceProducesIdenticalOutput(t *testing.T) {
	const srcInput = "../tests/comparison/testdata/L1_basic/simple_room_vent/simple_room_vent_test.txt"

	absEflPath, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatalf("failed to resolve efl path: %v", err)
	}
	data, err := os.ReadFile(srcInput)
	if err != nil {
		t.Fatalf("failed to read input: %v", err)
	}

	// 入力ファイルと同じディレクトリに .es / .ewk / .log が生成されるため、
	// テスト用の一時ディレクトリで実行してテストデータを汚さない
	workDir := t.TempDir()
	inputName := filepath.Base(srcInput)
	if err := os.WriteFile(filepath.Join(workDir, inputName), data, 0644); err != nil {
		t.Fatalf("failed to write input copy: %v", err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer os.Chdir(origDir)

	run := func(label string) map[string]string {
		var entryErr error
		entryErr = entryQuiet(inputName, absEflPath)
		if entryErr != nil {
			t.Fatalf("%s: Entry failed: %v", label, entryErr)
		}
		return snapshotESFiles(t, ".")
	}

	first := run("1st run")
	if len(first) == 0 {
		t.Fatal("1st run: no .es output was generated")
	}

	// 2 回目が本当に書き直したことを保証するため、1 回目の出力を消してから実行する
	removeESFiles(t, ".")
	second := run("2nd run")

	assertSnapshotsEqual(t, first, second)
}

// TestEntry_ConcurrentRunsProduceIdenticalOutput は、Entry() を 2 つの goroutine で
// 同時に実行しても、それぞれの出力(.es とログファイル .log)が単独実行と
// 完全に一致することを検証する。`go test -race` で実行し、データ競合が
// 報告されないことも合わせて確認する。
//
// 実行時状態は SIMCONTL(Runtime を含む)に、ログの出力先も SIMCONTL.Ferr に
// 持たせているため、並行実行の間で共有される可変状態は無いはずである。
// `*log` を付けてログファイルを開かせ、日別詳細出力(Dayprn)のデバッグ出力を
// 書かせることで、ログの出力先が実行間で混ざらないことも確かめる。
//
// Eprint / Errprint のエラーメッセージも SIMCONTL.Ferr に書くので、それらを含めて
// ログを全量比較する。正しい入力では Eprint が出ない(入力の誤りは入力エラーで止める)ので、
// 末尾に END を足して入力エラーで止まる入力でも、ログ(Eprint の行を含む)と標準出力が
// 単独実行と一致することを確かめる。
//
// 作業ディレクトリはプロセスで共有されるため os.Chdir は使わず、
// 入力ファイルを実行ごとの一時ディレクトリに置いて絶対パスで渡す
// (出力ファイルは入力ファイルと同じディレクトリに作られる)。
func TestEntry_ConcurrentRunsProduceIdenticalOutput(t *testing.T) {
	const srcInput = "../tests/comparison/testdata/L1_basic/simple_room_vent/simple_room_vent_test.txt"
	const runs = 3

	absEflPath, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatalf("failed to resolve efl path: %v", err)
	}
	data, err := os.ReadFile(srcInput)
	if err != nil {
		t.Fatalf("failed to read input: %v", err)
	}
	const printLine = "PRINT 1/1-1/7 *wd ;"
	if !strings.Contains(string(data), printLine) {
		t.Fatalf("input does not contain %q", printLine)
	}
	data = []byte(strings.Replace(string(data), printLine, "PRINT 1/1-1/7 *wd *log ;", 1))

	inputName := filepath.Base(srcInput)
	prepare := func() string {
		dir := t.TempDir()
		p := filepath.Join(dir, inputName)
		if err := os.WriteFile(p, data, 0644); err != nil {
			t.Fatalf("failed to write input copy: %v", err)
		}
		return p
	}

	// 基準: 単独実行
	single := prepare()
	singleOut, singleErr := entryStdout(single, absEflPath)
	if singleErr != nil {
		t.Fatalf("single run: Entry failed: %v", singleErr)
	}
	want := snapshotOutputFilesIn(t, filepath.Dir(single))
	if len(want) == 0 {
		t.Fatal("single run: no output was generated")
	}
	logName := strings.TrimSuffix(inputName, ".txt") + ".log"
	if want[logName] == "" {
		t.Fatal("single run: log file is empty (*log が効いていない)")
	}

	// 並行実行
	inputs := make([]string, runs)
	for i := range inputs {
		inputs[i] = prepare()
	}
	// 標準出力相当は実行ごとの Writer に受ける(os.Stdout は差し替えない)
	errs := make([]error, runs)
	outs := make([]string, runs)
	var wg sync.WaitGroup
	for i := range inputs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("panic: %v", r)
				}
			}()
			outs[i], errs[i] = entryStdout(inputs[i], absEflPath)
		}(i)
	}
	wg.Wait()

	for i := range inputs {
		if errs[i] != nil {
			t.Errorf("concurrent run %d: Entry failed: %v", i, errs[i])
			continue
		}
		if got, want := normDir(outs[i], inputs[i]), normDir(singleOut, single); got != want {
			t.Errorf("concurrent run %d: 標準出力が単独実行と一致しない\n got tail %q\nwant tail %q", i, tail(got, 300), tail(want, 300))
		}
		got := snapshotOutputFilesIn(t, filepath.Dir(inputs[i]))
		assertSnapshotsEqual(t, want, got)
	}

	// Eprint の出力先: 入力エラー(末尾の END)で止まる入力を単独・並行で実行する
	data = append(data, []byte("\nEND\n")...)
	single = prepare()
	singleOut, singleErr = entryStdout(single, absEflPath)
	if singleErr == nil {
		t.Fatal("single run (END): Entry succeeded, want input error")
	}
	wantErr := snapshotOutputFilesIn(t, filepath.Dir(single))
	if !eprintLineRe.MatchString(wantErr[logName]) {
		t.Fatal("single run (END): log file has no Eprint / Errprint message (Eprint の出力先の検証にならない)")
	}
	for i := range inputs {
		inputs[i] = prepare()
	}
	for i := range inputs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			outs[i], errs[i] = entryStdout(inputs[i], absEflPath)
		}(i)
	}
	wg.Wait()
	for i := range inputs {
		if errs[i] == nil || errs[i].Error() != singleErr.Error() {
			t.Errorf("concurrent run (END) %d: err = %v, want %v", i, errs[i], singleErr)
			continue
		}
		if got, want := normDir(outs[i], inputs[i]), normDir(singleOut, single); got != want {
			t.Errorf("concurrent run (END) %d: 標準出力が単独実行と一致しない\n got tail %q\nwant tail %q", i, tail(got, 300), tail(want, 300))
		}
		assertSnapshotsEqual(t, wantErr, snapshotOutputFilesIn(t, filepath.Dir(inputs[i])))
	}
}

// eprintLineRe は Eprint / Errprint が書き出す ERRFMTA ("xxx %s xxx %s\n") 形式の行
var eprintLineRe = regexp.MustCompile(`(?m)^xxx .* xxx .*$`)

// TestEntry_DoesNotLeakFileDescriptors は Entry() を繰り返し呼んでも
// ファイルディスクリプタが積み上がらないことを検証する。
//
// 気象データファイル(Simc.Fwdata / Fwdata2)と VCFILE(vcfile.Fi)は
// Entry() の中で os.Open されるが、以前はどこでも Close されておらず、
// 長時間プロセスで Entry() を繰り返すと FD が枯渇した。
func TestEntry_DoesNotLeakFileDescriptors(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("open FD の数え上げに /proc/self/fd を使うため linux 限定")
	}

	const srcInput = "../tests/comparison/testdata/L1_basic/simple_room_vent/simple_room_vent_test.txt"

	absEflPath, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatalf("failed to resolve efl path: %v", err)
	}
	data, err := os.ReadFile(srcInput)
	if err != nil {
		t.Fatalf("failed to read input: %v", err)
	}

	workDir := t.TempDir()
	inputName := filepath.Base(srcInput)
	if err := os.WriteFile(filepath.Join(workDir, inputName), data, 0644); err != nil {
		t.Fatalf("failed to write input copy: %v", err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer os.Chdir(origDir)

	runEntry := func() {
		var entryErr error
		entryErr = entryQuiet(inputName, absEflPath)
		if entryErr != nil {
			t.Fatalf("Entry failed: %v", entryErr)
		}
	}

	// 1回目で計上される一過性の FD(GC 待ちなど)を基準線から除くため、
	// 1回走らせてから計測を開始する
	runEntry()
	base := countOpenFDs(t)

	const runs = 5
	for i := 0; i < runs; i++ {
		runEntry()
	}
	after := countOpenFDs(t)

	// 修正前は 1 回の Entry ごとに気象データの 2 本(Fwdata/Fwdata2)が漏れていた
	if after > base {
		t.Errorf("Entry() を %d 回呼んで open FD が %d → %d に増加した(リークの疑い)", runs, base, after)
	}
}

// countOpenFDs は現プロセスが開いているファイルディスクリプタ数を返す(linux 限定)
func countOpenFDs(t *testing.T) int {
	t.Helper()

	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatalf("failed to read /proc/self/fd: %v", err)
	}
	// ReadDir 自身が使うディレクトリの FD が 1 本含まれるが、
	// 前後で同条件なので差分の比較には影響しない
	return len(entries)
}

// Test_eeflcloseInput は eeflcloseInput() が気象データファイルと VCFILE の
// ディスクリプタを実際に閉じ、フィールドを nil にすることを直接検証する。
//
// テキスト経路の vcfile.Fi はメモリ上のリーダ(openVcfileData)で閉じる
// ものが無いため、*os.File を差し込んだ場合の後始末はこの単体テストでのみ
// 担保される。
func Test_eeflcloseInput(t *testing.T) {
	dir := t.TempDir()
	newTempFile := func(name string) *os.File {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("dummy"), 0644); err != nil {
			t.Fatalf("failed to create %s: %v", name, err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatalf("failed to open %s: %v", name, err)
		}
		return f
	}

	fw1 := newTempFile("w1")
	fw2 := newTempFile("w2")
	vc := newTempFile("vc")

	Simc := &SIMCONTL{
		Fwdata:  fw1,
		Fwdata2: fw2,
		Vcfile:  []VCFILE{{Fi: vc}},
	}

	Simc.eeflcloseInput()

	for name, f := range map[string]*os.File{"Fwdata": fw1, "Fwdata2": fw2, "Vcfile[0].Fi": vc} {
		if _, err := f.Read(make([]byte, 1)); err == nil {
			t.Errorf("%s: 閉じられていない(読み取りが成功した)", name)
		}
	}
	if Simc.Fwdata != nil || Simc.Fwdata2 != nil || Simc.Vcfile[0].Fi != nil {
		t.Error("クローズ後のフィールドが nil になっていない(二重クローズの危険)")
	}

	// nil 状態での再呼び出しが panic しないこと(defer と Eeflclose の重複に備える)
	Simc.eeflcloseInput()
}

// snapshotESFiles は dir 直下の .es ファイルを {ファイル名: 内容} で読み取る
func snapshotESFiles(t *testing.T, dir string) map[string]string {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(dir, "*.es"))
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	snapshot := make(map[string]string, len(paths))
	for _, p := range paths {
		content, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("failed to read %s: %v", p, err)
		}
		snapshot[filepath.Base(p)] = string(content)
	}
	return snapshot
}

// snapshotOutputFilesIn は dir 直下の .es とログファイル(.log)を {ファイル名: 内容} で読み取る。
// 出力には入力ファイルのパス(区切りは '\\' に変換されている)が含まれるため、
// 実行ごとに異なる dir を "<DIR>" に置き換えて比較できるようにする。
func snapshotOutputFilesIn(t *testing.T, dir string) map[string]string {
	t.Helper()

	snapshot := snapshotOutputFiles(t, dir)
	r := strings.NewReplacer(dir, "<DIR>", strings.ReplaceAll(dir, "/", "\\"), "<DIR>")
	for name, content := range snapshot {
		snapshot[name] = r.Replace(content)
	}
	return snapshot
}

// snapshotOutputFiles は dir 直下の .es とログファイル(.log)を {ファイル名: 内容} で読み取る
func snapshotOutputFiles(t *testing.T, dir string) map[string]string {
	t.Helper()

	snapshot := snapshotESFiles(t, dir)
	paths, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	for _, p := range paths {
		content, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("failed to read %s: %v", p, err)
		}
		snapshot[filepath.Base(p)] = string(content)
	}
	return snapshot
}

func removeESFiles(t *testing.T, dir string) {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(dir, "*.es"))
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	for _, p := range paths {
		if err := os.Remove(p); err != nil {
			t.Fatalf("failed to remove %s: %v", p, err)
		}
	}
}

// assertSnapshotsEqual は 2 つの出力スナップショットを比較し、
// 差異があれば最初の食い違い行を添えて FAIL させる
func assertSnapshotsEqual(t *testing.T, first, second map[string]string) {
	t.Helper()

	names := make([]string, 0, len(first))
	for name := range first {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		got, ok := second[name]
		if !ok {
			t.Errorf("%s: 2回目の実行で出力されなかった", name)
			continue
		}
		if got == first[name] {
			continue
		}
		t.Errorf("%s: 2回目の実行結果が1回目と一致しない%s", name, firstDiffLine(first[name], got))
	}
	for name := range second {
		if _, ok := first[name]; !ok {
			t.Errorf("%s: 1回目の実行では出力されなかった", name)
		}
	}
}

// firstDiffLine は最初に食い違った行を人が読める形で返す
func firstDiffLine(a, b string) string {
	al := strings.Split(a, "\n")
	bl := strings.Split(b, "\n")
	n := len(al)
	if len(bl) < n {
		n = len(bl)
	}
	for i := 0; i < n; i++ {
		if al[i] != bl[i] {
			return "\n  line " + strconv.Itoa(i+1) + ":\n    1st: " + al[i] + "\n    2nd: " + bl[i]
		}
	}
	if len(al) != len(bl) {
		return "\n  行数が異なる: 1st=" + strconv.Itoa(len(al)) + " 2nd=" + strconv.Itoa(len(bl))
	}
	return ""
}
