package eeslism

import (
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

// runSingleTest runs a single test file with panic recovery
func runSingleTest(t *testing.T, testFile, eflPath string) {
	var entryErr error
	var stdout strings.Builder
	func() {
		// panic を回収して、それまでの stdout の検証まで到達できるようにする
		defer func() {
			if r := recover(); r != nil {
				t.Logf("Panic recovered: %v\nStack trace:\n%s", r, debug.Stack())
			}
		}()
		ResetGlobalState()
		entryErr = EntryWithOptions(testFile, eflPath, EntryOptions{Stdout: &stdout, Stderr: os.Stderr})
		if entryErr != nil {
			t.Logf("Entry returned error: %v", entryErr)
		}
	}()
	// C版が exit していた致命的エラー(*ExitError)で終わった場合、標準出力には
	// C版と同じ診断出力(Matinv の係数行列ダンプ等)が出るため allowlist 検証はしない
	var ee *ExitError
	if errors.As(entryErr, &ee) {
		return
	}
	// stdout がデバッグ print 等で汚染されていないことを検証(stdout_guard_test.go)
	assertStdoutClean(t, stdout.String())
}

// comparisonNotInputs は比較テストデータ内の .txt のうち、EESLISM の入力ではないもの。
// pcm_spc_table.txt は pcm_wall_table_test.txt が spcheattable= で参照する PCM 比熱テーブル
// (knownBaselineAnomalies 参照)。
var comparisonNotInputs = map[string]bool{
	"L3_system/pcm_wall/pcm_spc_table.txt": true,
}

// TestCoverage_AllComparisonCases は比較テストの全入力(tests/comparison/testdata 配下の .txt)を
// 実行する(カバレッジ計測用。出力の正しさは TestComparisonBytes が見る)。
// 入力は手書きの一覧ではなく discoverComparisonInputs でディレクトリから集める
// (以前の手書き一覧は、存在しない5件を指し、実在する22件を漏らしていた)。
// C版も異常終了する既知の入力(vwv_hcldw_test・simple_cooling_test)は Entry が *ExitError を返す。
func TestCoverage_AllComparisonCases(t *testing.T) {
	baseDir := comparisonTestdataRel
	eflPath := "../Base"

	inputs, _, err := discoverComparisonInputs(baseDir)
	if err != nil {
		t.Fatalf("比較テストデータを列挙できません(%s): %v", baseDir, err)
	}
	var testFiles []string
	for _, in := range inputs {
		if !comparisonNotInputs[in.Rel] {
			testFiles = append(testFiles, in.Rel)
		}
	}
	if len(testFiles) == 0 {
		t.Fatalf("比較テストの入力が1件も見つかりません: %s", baseDir)
	}

	absEflPath, err := filepath.Abs(eflPath)
	if err != nil {
		t.Fatalf("Failed to get absolute efl path: %v", err)
	}
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}

	for _, tf := range testFiles {
		testFile := filepath.Join(baseDir, tf)
		t.Run(tf, func(t *testing.T) {
			// 入力が参照するデータファイル(VCFILE の `-f` 等)は C版どおり
			// カレントディレクトリ起点で解決されるため、regenerate_c_output.sh /
			// snapshot.sh / TestComparison と同じくケースのディレクトリで実行する。
			if err := os.Chdir(filepath.Dir(testFile)); err != nil {
				t.Fatalf("Failed to change to test directory: %v", err)
			}
			defer os.Chdir(origDir)
			runSingleTest(t, filepath.Base(testFile), absEflPath)
		})
	}
}
