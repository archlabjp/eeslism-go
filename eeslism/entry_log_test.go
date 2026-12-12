package eeslism

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestEntry_LogOptionDoesNotPanic は、PRINT 行に `*log` を付けて
// ログファイル(.log)への日別詳細出力を有効にしても Entry() が panic せず、
// .es 出力が `*log` なしの実行と完全に一致することを検証する。
//
// `*log` のログ出力経路は通常実行では通らないため、以前は次の nil 参照が
// 見過ごされていた(いずれも C 版でも同じ箇所で NULL 参照して落ちる未定義動作):
//   - Sysupv の "up->cmp->name=" 出力で up が nil (vwv_test_vav)
//   - Flinprt で割り当てのない FLIN の Vart が nil (pcm_wall_test。SYSCMP で
//     組み込みの _OA と同名の FLI を定義している)
//
// Pflow での Cbcmp[i] == nil (simple_cooling_test) は、流量が決まらない入力として
// C 版(パッチ後)と同じく Pflow で EXIT_PFLOW の致命的エラーになる。正常終了しない
// ためここには含めず、*log 付きで *ExitError(EXIT_PFLOW) が返ることを
// TestEntry_ExitErrorCodes/simple_cooling_pflow_with_log で検証している。
func TestEntry_LogOptionDoesNotPanic(t *testing.T) {
	cases := []struct {
		input string
		// ログに出ていれば、修正前に panic していた箇所を通過したとみなせる行
		mustLog string
	}{
		{"../tests/comparison/testdata/L2_equipment/vav/vwv_test_vav.txt", "up->cmp->name="},
		{"../tests/comparison/testdata/L3_system/pcm_wall/pcm_wall_test.txt", "<< Flinprt >>"},
	}

	absEflPath, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatalf("failed to resolve efl path: %v", err)
	}
	printRe := regexp.MustCompile(`(?m)^(\s*PRINT[^;\n]*);`)

	for _, tc := range cases {
		inputName := filepath.Base(tc.input)
		t.Run(strings.TrimSuffix(inputName, ".txt"), func(t *testing.T) {
			data, err := os.ReadFile(tc.input)
			if err != nil {
				t.Fatalf("failed to read input: %v", err)
			}
			if strings.Contains(string(data), "*log") {
				t.Fatal("input already contains *log")
			}
			logData := printRe.ReplaceAll(data, []byte("$1 *log ;"))
			if string(logData) == string(data) {
				t.Fatal("input has no PRINT line to add *log to")
			}

			run := func(label string, content []byte) string {
				t.Helper()
				// 出力は入力ファイルと同じディレクトリに作られるため、実行ごとに
				// 一時ディレクトリへ入力を置き、絶対パスで渡す
				dir := t.TempDir()
				p := filepath.Join(dir, inputName)
				if err := os.WriteFile(p, content, 0644); err != nil {
					t.Fatalf("%s: failed to write input copy: %v", label, err)
				}
				var entryErr error
				captureStdout(t, func() {
					defer func() {
						if r := recover(); r != nil {
							entryErr = fmt.Errorf("panic: %v", r)
						}
					}()
					entryErr = Entry(p, absEflPath)
				})
				if entryErr != nil {
					t.Fatalf("%s: Entry failed: %v", label, entryErr)
				}
				return dir
			}

			plainDir := run("without *log", data)
			logDir := run("with *log", logData)

			logName := strings.TrimSuffix(inputName, ".txt") + ".log"
			logContent, err := os.ReadFile(filepath.Join(logDir, logName))
			if err != nil {
				t.Fatalf("failed to read log file: %v", err)
			}
			if !strings.Contains(string(logContent), tc.mustLog) {
				t.Errorf("log file does not contain %q (修正前に panic していた出力箇所を通っていない)", tc.mustLog)
			}

			// .es には入力ファイルのパスが含まれるので、実行ごとに異なる dir を置き換えて比較する
			snapshotES := func(dir string) map[string]string {
				snapshot := snapshotESFiles(t, dir)
				r := strings.NewReplacer(dir, "<DIR>", strings.ReplaceAll(dir, "/", "\\"), "<DIR>")
				for name, content := range snapshot {
					snapshot[name] = r.Replace(content)
				}
				return snapshot
			}
			want := snapshotES(plainDir)
			if len(want) == 0 {
				t.Fatal("without *log: no .es output was generated")
			}
			assertSnapshotsEqual(t, want, snapshotES(logDir))
		})
	}
}
