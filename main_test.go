package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// envRunMain が設定されていれば、テストバイナリはテストの代わりに main() を実行する
// (CLI を別プロセスとして起動し、シグナルを送るため。go build を要しない)。
const envRunMain = "EESLISM_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(envRunMain) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// TestCLI_InterruptBySIGINT: 計算中の CLI に SIGINT を送ると、計算を中断した旨(中断箇所)を
// 標準エラーに出して終了コード 130 で終わる。
//
// 入力は日影計算が極端に遅くなるもの(窓の高さが負。eeslism/entry_context_test.go の
// ctxSlowCases の window_negative_height。中断しなければ数十秒以上かかる)。
// 高負荷のマシンでも時間に依存しないよう、シグナルは CLI が標準出力に最初の行を書いた後
// (= シグナルの横取りを設定した後)に送り、終了までは長い上限で待つ。
func TestCLI_InterruptBySIGINT(t *testing.T) {
	switch runtime.GOOS {
	case "windows", "js", "wasip1", "plan9":
		t.Skipf("SIGINT を送れない(%s)", runtime.GOOS)
	}

	src, err := os.ReadFile(filepath.Join("eeslism", "testdata", "fuzzseeds", "sblk_shadow.txt"))
	if err != nil {
		t.Fatal(err)
	}
	const oldText, newText = "-xyb 1.0 0.8 -WH 2.0 1.5", "-xyb 1.0 0.8 -WH 2.0 -273.15"
	if !bytes.Contains(src, []byte(oldText)) {
		t.Fatalf("%q not found in the seed", oldText)
	}
	input := bytes.Replace(src, []byte(oldText), []byte(newText), 1)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "case.txt"), input, 0o644); err != nil {
		t.Fatal(err)
	}
	efl, err := filepath.Abs("Base")
	if err != nil {
		t.Fatal(err)
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "case.txt", "--efl", efl)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), envRunMain+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	// 標準出力は最後まで読み続ける(読まないとパイプが詰まり、書き込みで止まって中断を確認できない)。
	started := make(chan struct{})
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		r := bufio.NewReader(stdout)
		if _, err := r.ReadString('\n'); err == nil {
			close(started)
		}
		io.Copy(io.Discard, r)
	}()

	const limit = 5 * time.Minute
	select {
	case <-started:
	case <-time.After(limit):
		cmd.Process.Kill()
		<-drained
		cmd.Wait()
		t.Fatalf("CLI が %v 以内に標準出力へ書かなかった。stderr:\n%s", limit, stderr.String())
	case <-drained:
		cmd.Wait()
		t.Fatalf("CLI が標準出力に何も書かずに終わった。stderr:\n%s", stderr.String())
	}

	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		<-drained
		done <- cmd.Wait()
	}()
	var waitErr error
	select {
	case waitErr = <-done:
	case <-time.After(limit):
		cmd.Process.Kill()
		<-done
		t.Fatalf("SIGINT の後 %v 以内に終了しなかった。stderr:\n%s", limit, stderr.String())
	}

	var exitErr *exec.ExitError
	if !errors.As(waitErr, &exitErr) {
		t.Fatalf("終了コード 130 を期待したが err=%v。stderr:\n%s", waitErr, stderr.String())
	}
	if code := exitErr.ExitCode(); code != exitCodeInterrupted {
		t.Fatalf("終了コード %d(%v)、want %d。stderr:\n%s", code, exitErr, exitCodeInterrupted, stderr.String())
	}
	msg := stderr.String()
	for _, want := range []string{"eeslism: シグナルを受けて計算を中断しました(中断箇所: ", "interrupt signal received"} {
		if !strings.Contains(msg, want) {
			t.Errorf("stderr に %q が無い:\n%s", want, msg)
		}
	}
	t.Logf("stderr: %s", strings.TrimSpace(msg))
}
