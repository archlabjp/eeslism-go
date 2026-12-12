package eeslism

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// ファイル入出力の差し替え(EntryOptions.InputFS / Input / CatalogFS / Output、fileio.go)の検証。
// doc/library_api_design.md「ファイル I/O 抽象化」。

// fileioTestdata は tests/comparison/testdata の絶対パス(テストが t.Chdir するので初期化時に決める)。
var fileioTestdata, _ = filepath.Abs("../tests/comparison/testdata")

// fileioCase は比較に使う入力1つ。dir は tests/comparison/testdata 以下のケースディレクトリ、
// file はその直下の入力ファイル名。edits は入力の置換(old → new、1回)。
type fileioCase struct {
	name  string
	dir   string
	file  string
	edits [][2]string
	hook  func(stage string) // EntryOptions.testHook(*PanicError の経路)
}

var fileioCases = []fileioCase{
	{name: "simple_room_log", dir: "L1_basic/simple_room_full", file: "simple_room_full_test.txt",
		edits: [][2]string{{"*wd ;", "*wd *log ;"}}}, // *log(<出力名>.log に処理経過)
	{name: "simple_room_schedule", dir: "L1_basic/simple_room_schedule", file: "simple_room_schedule_test.txt"},
	{name: "coordnt_shadow_log", dir: "L2_equipment/coordnt", file: "coordnt_test.txt",
		edits: [][2]string{{"*wd ;", "*wd *log ;"}}}, // 日影(.gchi 7本)+ *log
	{name: "tree_shadow", dir: "L2_equipment/tree_shadow", file: "tree_shadow_test.txt"},
	{name: "sunbrk", dir: "L2_equipment/sunbrk", file: "sunbrk_test.txt"},
	{name: "vav", dir: "L2_equipment/vav", file: "vav_test.txt"},
	{name: "storage_tank", dir: "L2_equipment/storage_tank", file: "storage_tank_test.txt"},
	{name: "vcfile", dir: "L2_equipment/boiler_heating", file: "vcfile_qo_test.txt"}, // VCFILE(vcfile_qo.dat)
	{name: "pcm_table", dir: "L3_system/pcm_wall", file: "pcm_wall_table_test.txt"},  // PCM テーブル(pcm_spc_table.txt)
	{name: "radiant_floor", dir: "L3_system/radiant_floor", file: "radiant_floor_test.txt"},
	// 異常終了: 入力段の *ExitError(.ewk だけ書かれる)
	{name: "exit_input", dir: "L3_system/pcm_wall", file: "pcm_spc_table.txt"},
	// 異常終了: 気象データが無い *ExitError(.ewk・.log・日影の .gchi が書かれた後)
	{name: "exit_weather", dir: "L2_equipment/coordnt", file: "coordnt_test.txt",
		edits: [][2]string{{"*wd ;", "*wd *log ;"}, {"w=tokyo_3column_SI.has", "w=missing.has"}}},
	// 異常終了: 日ループ先頭の *PanicError(.es は書かれず、_bdh.es・.log・.gchi は書かれた後)
	{name: "panic_day", dir: "L2_equipment/coordnt", file: "coordnt_test.txt",
		edits: [][2]string{{"*wd ;", "*wd *log ;"}},
		hook: func(stage string) {
			if stage == "day" {
				_ = 1 / panicTestZero
			}
		}},
}

// fileioEflPath は ../Base の絶対パス。
func fileioEflPath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// fileioInputs はケースディレクトリ直下の入力(.txt・.dat)を読み、edits を入力ファイルに施して返す。
func fileioInputs(t *testing.T, tc fileioCase) map[string][]byte {
	t.Helper()
	dir := filepath.Join(fileioTestdata, tc.dir)
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, e := range ents {
		if !e.Type().IsRegular() {
			continue
		}
		if ext := filepath.Ext(e.Name()); ext != ".txt" && ext != ".dat" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = b
	}
	s := string(files[tc.file])
	for _, ed := range tc.edits {
		if !strings.Contains(s, ed[0]) {
			t.Fatalf("%s does not contain %q", tc.file, ed[0])
		}
		s = strings.Replace(s, ed[0], ed[1], 1)
	}
	files[tc.file] = []byte(s)
	return files
}

// chdirTest は作業ディレクトリを dir に変え、テストの終わりに戻す(go.mod が 1.23 なので t.Chdir の代わり)。
// 並列テスト(t.Parallel)では使わないこと。
func chdirTest(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func writeFiles(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func mapFSOf(files map[string][]byte) fstest.MapFS {
	m := fstest.MapFS{}
	for n, b := range files {
		m[n] = &fstest.MapFile{Data: b}
	}
	return m
}

// dirFiles は dir 以下の通常ファイルを(スラッシュ区切りの相対名 → 中身)で返す。
func dirFiles(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		files[filepath.ToSlash(rel)] = b
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// fileioResult は1回の実行の結果。
type fileioResult struct {
	err    string
	stdout string
	files  map[string][]byte
}

// errSummary はエラーを比較できる文字列にする(*PanicError はスタックを除く)。
func errSummary(err error) string {
	var pe *PanicError
	var ee *ExitError
	switch {
	case err == nil:
		return "<nil>"
	case errors.As(err, &pe):
		return fmt.Sprintf("PanicError %s %v", shortFuncName(pe.Func), pe.Value)
	case errors.As(err, &ee):
		return fmt.Sprintf("ExitError %d", ee.Code)
	}
	return err.Error()
}

// runFileioDisk は CLI と同じ実行(パス指定・OS のファイルシステム)を、入力を置いた
// 作業ディレクトリで行い、新しくできたファイルを返す(CLI の `cd dir && eeslism file efl`)。
func runFileioDisk(t *testing.T, tc fileioCase, eflAbs string) fileioResult {
	t.Helper()
	dir := t.TempDir()
	inputs := fileioInputs(t, tc)
	writeFiles(t, dir, inputs)
	chdirTest(t, dir)

	var stdout bytes.Buffer
	err := EntryWithOptions(tc.file, eflAbs, EntryOptions{Stdout: &stdout, Stderr: io.Discard, testHook: tc.hook})

	files := dirFiles(t, dir)
	for n := range inputs {
		delete(files, n)
	}
	return fileioResult{err: errSummary(err), stdout: stdout.String(), files: files}
}

// runFileioMem は同じ入力を InputFS / CatalogFS / MemOutput で実行する。
func runFileioMem(t *testing.T, tc fileioCase, input, catalog fs.FS, work bool) fileioResult {
	t.Helper()
	out := NewMemOutput()
	var stdout bytes.Buffer
	err := EntryWithOptions(tc.file, ".", EntryOptions{
		Stdout: &stdout, Stderr: io.Discard, testHook: tc.hook,
		InputFS: input, CatalogFS: catalog, Output: out, WriteWorkFiles: work,
	})
	return fileioResult{err: errSummary(err), stdout: stdout.String(), files: out.Files()}
}

func sortedNames(m map[string][]byte) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// assertSameResult は2つの実行結果(エラー・標準出力・ファイルの集合と中身)が完全に一致することを確かめる。
func assertSameResult(t *testing.T, label string, want, got fileioResult) {
	t.Helper()
	if want.err != got.err {
		t.Errorf("%s: err = %s, want %s", label, got.err, want.err)
	}
	if want.stdout != got.stdout {
		t.Errorf("%s: stdout differs (%d bytes vs %d bytes)", label, len(got.stdout), len(want.stdout))
	}
	if !reflect.DeepEqual(sortedNames(want.files), sortedNames(got.files)) {
		t.Fatalf("%s: files differ\n got: %v\nwant: %v", label, sortedNames(got.files), sortedNames(want.files))
	}
	for n, b := range want.files {
		if !bytes.Equal(b, got.files[n]) {
			t.Errorf("%s: %s differs (%d bytes vs %d bytes)", label, n, len(got.files[n]), len(b))
		}
	}
}

// TestEntry_MemOutputMatchesDisk は、MemOutput(WriteWorkFiles)で実行した結果のファイル集合・中身・
// 標準出力・エラーが、ディスクに書く CLI 相当の実行と完全に一致することを確かめる。
// 日影(.gchi)・PCM テーブル・*log・VCFILE 参照と、異常終了(*ExitError / *PanicError)で
// 途中まで書かれるファイルを含む。WriteWorkFiles なしでは .ewk だけが無いことも確かめる。
func TestEntry_MemOutputMatchesDisk(t *testing.T) {
	eflAbs := fileioEflPath(t)
	for _, tc := range fileioCases {
		t.Run(tc.name, func(t *testing.T) {
			disk := runFileioDisk(t, tc, eflAbs)
			if len(disk.files) == 0 {
				t.Fatal("disk run wrote no files")
			}
			// *log を付けたケースではログが空でない(比較が空虚にならないこと)
			for _, ed := range tc.edits {
				if strings.Contains(ed[1], "*log") {
					if b := disk.files[strings.TrimSuffix(tc.file, ".txt")+".log"]; len(b) == 0 {
						t.Errorf("log file is empty")
					}
				}
			}

			src := t.TempDir() // InputFS 用の(書き込まれない)入力ディレクトリ
			writeFiles(t, src, fileioInputs(t, tc))
			mem := runFileioMem(t, tc, os.DirFS(src), os.DirFS(eflAbs), true)
			assertSameResult(t, "MemOutput+WriteWorkFiles", disk, mem)

			// WriteWorkFiles なし(ライブラリの既定): .ewk を除いて一致
			memNoWork := runFileioMem(t, tc, os.DirFS(src), os.DirFS(eflAbs), false)
			wantNoWork := fileioResult{err: disk.err, stdout: disk.stdout, files: map[string][]byte{}}
			for n, b := range disk.files {
				if !strings.HasSuffix(n, ".ewk") {
					wantNoWork.files[n] = b
				}
			}
			assertSameResult(t, "MemOutput", wantNoWork, memNoWork)

			// 入力ディレクトリには何も書かれていない
			if got := dirFiles(t, src); len(got) != len(fileioInputs(t, tc)) {
				t.Errorf("input dir has new files: %v", sortedNames(got))
			}
			t.Logf("%s: %d files, err=%s", tc.file, len(disk.files), disk.err)
		})
	}
}

// TestEntry_MapFSWritesNothingToDisk は、入力・カタログを fstest.MapFS で、出力を MemOutput で渡すと
// ディスクに一切書かれない(作業ディレクトリ・入力の元ディレクトリに新しいファイルができない)ことと、
// 結果が os.DirFS で渡したときと一致することを確かめる。io.Reader で入力を渡す経路も確かめる。
func TestEntry_MapFSWritesNothingToDisk(t *testing.T) {
	eflAbs := fileioEflPath(t)
	catalog, err := loadMapFS(eflAbs)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range fileioCases {
		if tc.hook != nil {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			inputs := fileioInputs(t, tc)
			srcDir := filepath.Join(fileioTestdata, tc.dir)
			srcBefore := dirFiles(t, srcDir)
			eflBefore := dirFiles(t, eflAbs)

			work := t.TempDir()
			chdirTest(t, work)

			got := runFileioMem(t, tc, mapFSOf(inputs), catalog, true)

			// 入力を io.Reader で渡す(参照ファイルは InputFS)
			out := NewMemOutput()
			var stdout bytes.Buffer
			err := EntryWithOptions(tc.file, "", EntryOptions{
				Stdout: &stdout, Input: bytes.NewReader(inputs[tc.file]),
				InputFS: mapFSOf(inputs), CatalogFS: catalog, Output: out, WriteWorkFiles: true,
			})
			assertSameResult(t, "Input io.Reader", got,
				fileioResult{err: errSummary(err), stdout: stdout.String(), files: out.Files()})

			if ents, _ := os.ReadDir(work); len(ents) != 0 {
				t.Errorf("work dir has files: %v", ents)
			}
			if after := dirFiles(t, srcDir); !reflect.DeepEqual(sortedNames(srcBefore), sortedNames(after)) {
				t.Errorf("input source dir changed")
			}
			if after := dirFiles(t, eflAbs); !reflect.DeepEqual(sortedNames(eflBefore), sortedNames(after)) {
				t.Errorf("catalog dir changed")
			}

			// os.DirFS で渡したときと同じ結果
			src := t.TempDir()
			writeFiles(t, src, inputs)
			want := runFileioMem(t, tc, os.DirFS(src), os.DirFS(eflAbs), true)
			assertSameResult(t, "MapFS vs DirFS", want, got)
		})
	}
}

// TestEntry_MemOutputConcurrent は、同じ入力(同じ InputFS・CatalogFS)を MemOutput で
// 並行に3本実行しても互いに干渉せず、結果が単独実行と一致することを確かめる(-race で実行する)。
func TestEntry_MemOutputConcurrent(t *testing.T) {
	eflAbs := fileioEflPath(t)
	catalog := os.DirFS(eflAbs)
	for _, name := range []string{"coordnt_shadow_log", "pcm_table", "vcfile"} {
		var tc fileioCase
		for _, c := range fileioCases {
			if c.name == name {
				tc = c
			}
		}
		t.Run(name, func(t *testing.T) {
			src := t.TempDir()
			writeFiles(t, src, fileioInputs(t, tc))
			input := os.DirFS(src)
			want := runFileioMem(t, tc, input, catalog, true)

			const n = 3
			results := make([]fileioResult, n)
			var wg sync.WaitGroup
			for i := range n {
				wg.Add(1)
				go func() {
					defer wg.Done()
					out := NewMemOutput()
					var stdout bytes.Buffer
					err := EntryWithOptions(tc.file, ".", EntryOptions{
						Stdout: &stdout, InputFS: input, CatalogFS: catalog, Output: out, WriteWorkFiles: true,
					})
					results[i] = fileioResult{err: errSummary(err), stdout: stdout.String(), files: out.Files()}
				}()
			}
			wg.Wait()
			for i, r := range results {
				assertSameResult(t, fmt.Sprintf("run %d", i), want, r)
			}
			if got := dirFiles(t, src); len(got) != len(fileioInputs(t, tc)) {
				t.Errorf("input dir has new files: %v", sortedNames(got))
			}
		})
	}
}

// trackingOutput は Create した書き込み先が全部閉じられたかを数える OutputFS。
type trackingOutput struct {
	mu     sync.Mutex
	inner  OutputFS
	open   map[string]int
	nCreat int
}

type trackingWriter struct {
	io.WriteCloser
	o    *trackingOutput
	name string
}

func (o *trackingOutput) Create(name string) (io.WriteCloser, error) {
	w, err := o.inner.Create(name)
	if err != nil {
		return nil, err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.open == nil {
		o.open = map[string]int{}
	}
	o.open[name]++
	o.nCreat++
	return &trackingWriter{WriteCloser: w, o: o, name: name}, nil
}

func (w *trackingWriter) Close() error {
	w.o.mu.Lock()
	w.o.open[w.name]--
	if w.o.open[w.name] == 0 {
		delete(w.o.open, w.name)
	}
	w.o.mu.Unlock()
	return w.WriteCloser.Close()
}

// TestEntry_OutputClosedOnAbnormalExit は、正常終了・*ExitError・*PanicError のいずれでも、
// Output から作った書き込み先がすべて(1回ずつ)閉じられてから EntryWithOptions が返ることを確かめる。
func TestEntry_OutputClosedOnAbnormalExit(t *testing.T) {
	eflAbs := fileioEflPath(t)
	for _, tc := range fileioCases {
		switch tc.name {
		case "coordnt_shadow_log", "exit_input", "exit_weather", "panic_day":
		default:
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			out := &trackingOutput{inner: NewMemOutput()}
			err := EntryWithOptions(tc.file, ".", EntryOptions{
				testHook: tc.hook,
				InputFS:  mapFSOf(fileioInputs(t, tc)), CatalogFS: os.DirFS(eflAbs), Output: out, WriteWorkFiles: true,
			})
			t.Logf("err=%s created=%d", errSummary(err), out.nCreat)
			if out.nCreat == 0 {
				t.Fatal("nothing was created")
			}
			if len(out.open) != 0 {
				t.Errorf("not closed (or closed twice): %v", out.open)
			}
		})
	}
}

// TestEntry_FileIOOptionErrors は EntryOptions の入出力指定の誤りを計算前のエラーにすることを確かめる。
func TestEntry_FileIOOptionErrors(t *testing.T) {
	in := fstest.MapFS{"a.txt": {Data: []byte("TITLE x ;\n*\n")}}
	work := t.TempDir()
	chdirTest(t, work)

	// InputFS だけで Output が無い: OS の作業ディレクトリに書かないようエラー
	if err := EntryWithOptions("a.txt", "", EntryOptions{InputFS: in}); !errors.Is(err, errOutputRequired) {
		t.Errorf("InputFS without Output: err = %v", err)
	}
	if err := EntryWithOptions("a.txt", "", EntryOptions{Input: strings.NewReader("")}); !errors.Is(err, errOutputRequired) {
		t.Errorf("Input without Output: err = %v", err)
	}
	// CatalogFS 内のディレクトリ名として不正な efl_path
	err := EntryWithOptions("a.txt", "../Base", EntryOptions{InputFS: in, CatalogFS: in, Output: NewMemOutput()})
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Errorf("invalid efl_path for CatalogFS: err = %v (%T)", err, err)
	}
	if ents, _ := os.ReadDir(work); len(ents) != 0 {
		t.Errorf("work dir has files: %v", ents)
	}

	// 入力ファイルが InputFS に無い: C版と同じ入力エラー(EXIT_INPUT)
	var stdout bytes.Buffer
	err = EntryWithOptions("missing.txt", "", EntryOptions{Stdout: &stdout, InputFS: in, Output: NewMemOutput()})
	var ee *ExitError
	if !errors.As(err, &ee) || ee.Code != EXIT_INPUT || !strings.Contains(stdout.String(), "<eesprera>") {
		t.Errorf("missing input: err = %v stdout = %q", err, stdout.String())
	}
}

// TestDirOutput_MatchesMemOutput は DirOutput に書いた結果が MemOutput と一致し、
// 入力の元ディレクトリには書かれないことを確かめる。
func TestDirOutput_MatchesMemOutput(t *testing.T) {
	eflAbs := fileioEflPath(t)
	tc := fileioCases[2] // coordnt_shadow_log
	src := t.TempDir()
	writeFiles(t, src, fileioInputs(t, tc))
	outDir := t.TempDir()
	var stdout bytes.Buffer
	err := EntryWithOptions(tc.file, ".", EntryOptions{
		Stdout: &stdout, InputFS: os.DirFS(src), CatalogFS: os.DirFS(eflAbs), Output: DirOutput(outDir),
	})
	got := fileioResult{err: errSummary(err), stdout: stdout.String(), files: dirFiles(t, outDir)}
	want := runFileioMem(t, tc, os.DirFS(src), os.DirFS(eflAbs), false)
	assertSameResult(t, "DirOutput", want, got)
	if n := len(dirFiles(t, src)); n != len(fileioInputs(t, tc)) {
		t.Errorf("input dir has new files")
	}
}

// TestMemOutput は MemOutput 単体の振る舞い(名前の正規化・作り直し・Close 後の書き込み)を確かめる。
func TestMemOutput(t *testing.T) {
	var m MemOutput // ゼロ値で使える
	w, _ := m.Create("./a/b.es")
	io.WriteString(w, "x")
	if b, ok := m.File("a/b.es"); !ok || string(b) != "x" {
		t.Errorf("File = %q %v", b, ok)
	}
	w.Close()
	if _, err := w.Write([]byte("y")); err == nil {
		t.Error("write after close succeeded")
	}
	e, _ := m.Create("empty.log")
	e.Close()
	if b, ok := m.File("empty.log"); !ok || b == nil || len(b) != 0 {
		t.Errorf("empty file = %v %v", b, ok)
	}
	w2, _ := m.Create("a/b.es") // 作り直すと空になる(os.Create と同じ)
	w2.Close()
	if b, _ := m.File("a/b.es"); len(b) != 0 {
		t.Errorf("recreated file = %q", b)
	}
	if got := m.Names(); !reflect.DeepEqual(got, []string{"a/b.es", "empty.log"}) {
		t.Errorf("Names = %v", got)
	}
}
