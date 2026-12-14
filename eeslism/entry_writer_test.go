package eeslism

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// EntryWithOptions の標準出力・標準エラーの出力先(EntryOptions.Stdout / Stderr)の検証。
//
// 進捗・Eprint/Errprint・Preexit・デバッグ出力などは、実行ごとの出力先
// (SIMCONTL.Stdout / Stderr)に書かれる。Entry は os.Stdout / os.Stderr を渡すのと同じ。

// captureStdio は f() 実行中に os.Stdout / os.Stderr へ書かれた内容を捕捉して返す。
// captureStdout と同じく os.Stdout / os.Stderr を差し替えるので、並行テストとは併用できない。
func captureStdio(t *testing.T, f func()) (stdout, stderr string) {
	t.Helper()
	pipe := func() (*os.File, *os.File, chan string) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe failed: %v", err)
		}
		done := make(chan string, 1)
		go func() {
			var sb strings.Builder
			io.Copy(&sb, r)
			r.Close()
			done <- sb.String()
		}()
		return r, w, done
	}
	_, wo, doneo := pipe()
	_, we, donee := pipe()
	origOut, origErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = wo, we
	func() {
		defer func() {
			os.Stdout, os.Stderr = origOut, origErr
			wo.Close()
			we.Close()
			stdout, stderr = <-doneo, <-donee
		}()
		f()
	}()
	return stdout, stderr
}

// writeInputVariant は src を dir にコピーする。PRINT 行(`PRINT 1/1-1/7 *wd ;`)を
// print に置き換える(空なら置き換えない)。Entry に渡すパスを返す。
func writeInputVariant(t *testing.T, src, dir, print string) string {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("failed to read input: %v", err)
	}
	s := string(data)
	if print != "" {
		const printLine = "PRINT 1/1-1/7 *wd ;"
		if !strings.Contains(s, printLine) {
			t.Fatalf("input does not contain %q", printLine)
		}
		s = strings.Replace(s, printLine, print, 1)
	}
	p := filepath.Join(dir, filepath.Base(src))
	if err := os.WriteFile(p, []byte(s), 0644); err != nil {
		t.Fatalf("failed to write input copy: %v", err)
	}
	return p
}

// normDir は出力中の作業ディレクトリ(入力ファイルのディレクトリ。実行ごとに異なる)を
// "<DIR>" に置き換える(出力ファイル名の表示 "== File  Output=..." 等に含まれるため)。
func normDir(s, inputPath string) string {
	return strings.ReplaceAll(s, filepath.Dir(inputPath), "<DIR>")
}

const writerTestInput = "../tests/comparison/testdata/L1_basic/simple_room_vent/simple_room_vent_test.txt"

// TestEntryWithOptions_WriterReceivesAllOutput は、EntryWithOptions に渡した Writer に
// 標準出力相当の出力が全部入り(Entry が os.Stdout に出すものとバイト一致)、
// os.Stdout / os.Stderr には何も出ないことを検証する。
// *debug(Simc.Debug)を付けたケースでは、デバッグ出力(xprroom 等)・日別詳細出力の
// 経路も Writer に入ることを確かめる。
func TestEntry_WriterReceivesAllOutput(t *testing.T) {
	absEflPath := absBasePath(t)
	for _, tc := range []struct {
		name, print string
		clean       bool // stdout_guard の allowlist に収まるはず
	}{
		{"normal", "", true},
		{"log_debug", "PRINT 1/1-1/2 *wd *log *debug ;", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 基準: Entry(os.Stdout / os.Stderr へ出す CLI と同じ経路)
			p1 := writeInputVariant(t, writerTestInput, t.TempDir(), tc.print)
			var err1 error
			wantOut, wantErr := captureStdio(t, func() { err1 = Entry(p1, absEflPath) })
			if err1 != nil {
				t.Fatalf("Entry failed: %v", err1)
			}
			if wantOut == "" {
				t.Fatal("Entry produced no stdout (検証にならない)")
			}

			// EntryWithOptions: Writer に入り、os.Stdout / os.Stderr には出ない
			p2 := writeInputVariant(t, writerTestInput, t.TempDir(), tc.print)
			var gotOut, gotErr bytes.Buffer
			var err2 error
			osOut, osErr := captureStdio(t, func() {
				err2 = EntryWithOptions(p2, absEflPath, EntryOptions{Stdout: &gotOut, Stderr: &gotErr})
			})
			if err2 != nil {
				t.Fatalf("EntryWithOptions failed: %v", err2)
			}
			if osOut != "" {
				t.Errorf("os.Stdout に出力された (%d bytes): %q", len(osOut), tail(osOut, 400))
			}
			if osErr != "" {
				t.Errorf("os.Stderr に出力された: %q", tail(osErr, 400))
			}
			if got, want := normDir(gotOut.String(), p2), normDir(wantOut, p1); got != want {
				t.Errorf("Writer の内容が Entry の標準出力と一致しない\n got %d bytes, tail %q\nwant %d bytes, tail %q",
					len(got), tail(got, 400), len(want), tail(want, 400))
			}
			if normDir(gotErr.String(), p2) != normDir(wantErr, p1) {
				t.Errorf("Stderr Writer = %q, want %q", gotErr.String(), wantErr)
			}
			if tc.clean {
				// stdout_guard の allowlist は Writer の内容にもそのまま使える
				assertStdoutClean(t, gotOut.String())
			}

			// 出力ファイルは出力先の指定に依らず同じ
			assertSnapshotsEqual(t, snapshotOutputFilesIn(t, filepath.Dir(p1)), snapshotOutputFilesIn(t, filepath.Dir(p2)))
		})
	}
}

// TestEntryWithOptions_DiscardPrintsNothing は、io.Discard や nil(EntryOptions のゼロ値)を
// 渡せば os.Stdout / os.Stderr に一切表示しないことを検証する。致命的エラーで
// 終わる入力(メッセージと "Press Hit Return Key" を出す)も含める。
func TestEntry_DiscardPrintsNothing(t *testing.T) {
	absEflPath := absBasePath(t)
	inputs := []struct {
		name string
		path func(dir string) string
	}{
		{"normal", func(dir string) string { return writeInputVariant(t, writerTestInput, dir, "") }},
		{"exit_pflow", func(dir string) string { return prepareExitCaseInput(t, entryExitCases[0], dir) }},
		{"exit_missing_input", func(dir string) string { return prepareExitCaseInput(t, entryExitCases[4], dir) }},
	}
	opts := map[string]EntryOptions{
		"discard": {Stdout: io.Discard, Stderr: io.Discard},
		"nil":     {},
	}
	for _, in := range inputs {
		for oname, o := range opts {
			t.Run(in.name+"/"+oname, func(t *testing.T) {
				p := in.path(t.TempDir())
				osOut, osErr := captureStdio(t, func() { EntryWithOptions(p, absEflPath, o) })
				if osOut != "" || osErr != "" {
					t.Errorf("os.Stdout = %q, os.Stderr = %q, want both empty", tail(osOut, 400), tail(osErr, 400))
				}
			})
		}
	}
}

// TestEntryWithOptions_ExitErrorMessageGoesToWriter は、致命的エラー(*ExitError)で
// 終わるときも、終了前のメッセージ(Eprint・Preexit・行列表示等)が渡した Writer に入り、
// os.Stdout / os.Stderr には出ないことを検証する。内容は Entry の標準出力・標準エラーと一致する。
func TestEntry_ExitErrorMessageGoesToWriter(t *testing.T) {
	absEflPath := absBasePath(t)

	cases := append([]exitCase(nil), entryExitCases...)
	// parseExsrf の r= 範囲外(C版は標準エラーに出して続ける)。Go 版は他の入力エラーと同じく
	// 標準出力に出して止める
	cases = append(cases, exitCase{name: "exsrf_r_out_of_range", wantCode: 1,
		wantInOut: []string{"xxx <Exsfdata> xxx r=1.5 の設置値が不適切です(地面の日射反射率は 0 以上 1 以下の数値にしてください)"}})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prepare := func(dir string) string {
				if tc.name == "exsrf_r_out_of_range" {
					p := writeInputVariant(t, writerTestInput, dir, "")
					data, _ := os.ReadFile(p)
					s := strings.Replace(string(data), "r=0.2 ;", "r=1.5 ;", 1)
					if err := os.WriteFile(p, []byte(s), 0644); err != nil {
						t.Fatal(err)
					}
					return p
				}
				return prepareExitCaseInput(t, tc, dir)
			}

			// 基準: Entry(CLI と同じ経路)の標準出力・標準エラー
			p1 := prepare(t.TempDir())
			var err1 error
			wantOut, wantErr := captureStdio(t, func() { err1 = Entry(p1, absEflPath) })

			p2 := prepare(t.TempDir())
			var gotOut, gotErr bytes.Buffer
			var err2 error
			osOut, osErr := captureStdio(t, func() {
				err2 = EntryWithOptions(p2, absEflPath, EntryOptions{Stdout: &gotOut, Stderr: &gotErr})
			})

			for _, err := range []error{err1, err2} {
				var ee *ExitError
				if !errors.As(err, &ee) || ee.Code != tc.wantCode {
					t.Fatalf("error = %v, want *ExitError code %d", err, tc.wantCode)
				}
			}
			if osOut != "" || osErr != "" {
				t.Errorf("os.Stdout = %q, os.Stderr = %q, want both empty", tail(osOut, 400), tail(osErr, 400))
			}
			if got, want := normDir(gotOut.String(), p2), normDir(wantOut, p1); got != want {
				t.Errorf("Stdout Writer が Entry の標準出力と一致しない\n got tail %q\nwant tail %q", tail(got, 400), tail(want, 400))
			}
			if normDir(gotErr.String(), p2) != normDir(wantErr, p1) {
				t.Errorf("Stderr Writer = %q, want %q", gotErr.String(), wantErr)
			}
			for _, want := range tc.wantInOut {
				if !strings.Contains(gotOut.String(), want+"\n") {
					t.Errorf("Stdout Writer does not contain %q\ntail: %q", want, tail(gotOut.String(), 400))
				}
			}
			if gotErr.Len() != 0 {
				t.Errorf("Stderr Writer = %q, want empty", gotErr.String())
			}
		})
	}
}

// TestEntryWithOptions_ConcurrentWritersDoNotMix は、EntryWithOptions を 3 本並行に
// 実行しても、各実行の Writer の内容が単独実行時と一致し、他の実行の出力が混ざらない
// ことを検証する(go test -race で出力先の共有が無いことも確かめる)。
// 入力の異なる実行(正常 2 種 + 致命的エラー 1 種)を混ぜ、混入があれば必ず差が出るようにする。
func TestEntry_ConcurrentWritersDoNotMix(t *testing.T) {
	absEflPath := absBasePath(t)
	type job struct {
		name    string
		prepare func(dir string) string
	}
	jobs := []job{
		{"normal", func(dir string) string { return writeInputVariant(t, writerTestInput, dir, "") }},
		{"log_debug", func(dir string) string {
			return writeInputVariant(t, writerTestInput, dir, "PRINT 1/1-1/2 *wd *log *debug ;")
		}},
		{"exit_pflow", func(dir string) string { return prepareExitCaseInput(t, entryExitCases[0], dir) }},
	}

	run := func(p string) (string, string, error) {
		var out, errw bytes.Buffer
		err := EntryWithOptions(p, absEflPath, EntryOptions{Stdout: &out, Stderr: &errw})
		return normDir(out.String(), p), normDir(errw.String(), p), err
	}

	// 基準: 単独実行
	wantOut := make([]string, len(jobs))
	wantErrOut := make([]string, len(jobs))
	wantErr := make([]error, len(jobs))
	for i, j := range jobs {
		wantOut[i], wantErrOut[i], wantErr[i] = run(j.prepare(t.TempDir()))
		if wantOut[i] == "" {
			t.Fatalf("%s: single run produced no stdout", j.name)
		}
	}

	// 並行実行(各 job を 2 回ずつ = 6 本)
	const reps = 2
	n := len(jobs) * reps
	paths := make([]string, n)
	for k := range paths {
		paths[k] = jobs[k%len(jobs)].prepare(t.TempDir())
	}
	gotOut := make([]string, n)
	gotErrOut := make([]string, n)
	gotErr := make([]error, n)
	var wg sync.WaitGroup
	for k := range paths {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					gotErr[k] = fmt.Errorf("panic: %v", r)
				}
			}()
			gotOut[k], gotErrOut[k], gotErr[k] = run(paths[k])
		}(k)
	}
	wg.Wait()

	for k := range paths {
		i := k % len(jobs)
		name := jobs[i].name
		if fmt.Sprint(gotErr[k]) != fmt.Sprint(wantErr[i]) {
			t.Errorf("%s #%d: error = %v, want %v", name, k, gotErr[k], wantErr[i])
		}
		if gotOut[k] != wantOut[i] {
			t.Errorf("%s #%d: Stdout Writer が単独実行と一致しない (got %d bytes, want %d bytes)\n got tail %q\nwant tail %q",
				name, k, len(gotOut[k]), len(wantOut[i]), tail(gotOut[k], 300), tail(wantOut[i], 300))
		}
		if gotErrOut[k] != wantErrOut[i] {
			t.Errorf("%s #%d: Stderr Writer = %q, want %q", name, k, gotErrOut[k], wantErrOut[i])
		}
	}
}
