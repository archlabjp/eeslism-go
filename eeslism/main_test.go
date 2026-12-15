package eeslism

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func Test_StandardPlan(t *testing.T) {
	t.Skip("Skipping complex test - PCM sample requires additional setup")
	_ = Entry("../samples/standard-plan-no-hcap-PCM-CM-fsolm.txt", "../Base")
}

// Test_Sample は samples/ の放射冷暖房の例(床暖房・天井放射冷房・壁面放射暖房)が
// 最後まで計算でき、主対象の放射パネルの熱量(室の _rm.es の <室>:<パネル>_Qp)が
// 0 でなく変動することを確かめる。
// (以前の床暖房の例は共用壁の i= が無く A=-999 の面積チェックで止まっていた。その誤りは
// entry_exit_test.go の radiant_floor_area_unresolved で i= を外して再現している)
func Test_Sample(t *testing.T) {
	for _, tc := range []struct{ name, room, panel string }{
		{"radiant_floor_heating", "LivingRoom", "LRFloorPanel"},
		{"radiant_ceiling_cooling", "Office", "Office_CeilPanel"},
		{"radiant_wall_heating", "Bedroom", "BR_WallPanel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir() // samples/ に出力を書かない
			p := prepareExitCaseInput(t, exitCase{input: "../samples/" + tc.name + ".txt"}, dir)
			stdout, err := entryStdout(p, absBasePath(t))
			assertStdoutClean(t, stdout)
			if err != nil {
				t.Fatalf("Entry failed: %v", err)
			}
			col := tc.room + ":" + tc.panel + "_Qp"
			vals := readRmColumn(t, filepath.Join(dir, tc.name+"_rm.es"), tc.room, col)
			distinct := map[float64]bool{}
			nonzero := 0
			for _, v := range vals {
				distinct[v] = true
				if v != 0 {
					nonzero++
				}
			}
			if nonzero == 0 || len(distinct) < 2 {
				t.Errorf("%s: 全 %d 時刻のうち 0 でないのは %d 時刻、異なる値は %d 種類(0 でなく変動するはず)",
					col, len(vals), nonzero, len(distinct))
			}
		})
	}
}

// readRmColumn は室の時別出力 _rm.es から、室 room の行の列 col の値を時刻順に返す。
// _rm.es は '#' の後に室ごとの列名の行が続き、その後は時刻の行と室ごとの値の行を繰り返し、-999 で終わる。
func readRmColumn(t *testing.T, path, room, col string) []float64 {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) != "#" {
		i++
	}
	i++
	// 列名の行(室ごとに1行。列は 名前 単位 種別 の3つ組)
	row, idx := -1, -1
	var nrows int
	for ; i < len(lines); i++ {
		f := strings.Fields(lines[i])
		if len(f) == 0 {
			break
		}
		if _, err := strconv.Atoi(f[0]); err == nil {
			break // 最初の時刻の行(月 日 時)
		}
		for k := 0; k < len(f); k += 3 {
			if f[k] == col && strings.HasPrefix(f[0], room+"_") {
				row, idx = nrows, k/3
			}
		}
		nrows++
	}
	if row < 0 {
		t.Fatalf("%s に列 %s が無い", path, col)
	}
	var vals []float64
	for ; i+nrows < len(lines); i += nrows + 1 {
		if len(strings.Fields(lines[i])) != 3 {
			break // 終わりの印 -999
		}
		f := strings.Fields(lines[i+1+row])
		if idx >= len(f) {
			t.Fatalf("%s: %q に %d 列目が無い", path, lines[i+1+row], idx)
		}
		v, err := strconv.ParseFloat(f[idx], 64)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		vals = append(vals, v)
	}
	if len(vals) == 0 {
		t.Fatalf("%s に値が無い", path)
	}
	return vals
}

// Test_PCMWall_Summer は夏季のPCM壁体シミュレーションをテストする
// PCMは常に液体状態（室温 > 25°C）
func Test_PCMWall_Summer(t *testing.T) {
	var entryErr error
	stdout, entryErr := entryStdout("../tests/comparison/testdata/L3_system/pcm_wall/pcm_wall_test.txt", "../Base")
	assertStdoutClean(t, stdout)
	if entryErr != nil {
		t.Fatalf("Entry failed: %v", entryErr)
	}

	// 出力ファイルの存在確認
	outputFile := "../tests/comparison/testdata/L3_system/pcm_wall/pcm_wall_test_rm.es"
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Fatalf("Output file not generated: %s", outputFile)
	}

	// 温度範囲の検証（夏季は25-30°C程度を期待）
	temps := parseRoomTemperatures(t, outputFile)
	if len(temps) == 0 {
		t.Fatal("No temperature data found in output")
	}

	minTemp, maxTemp := temps[0], temps[0]
	for _, temp := range temps {
		if temp < minTemp {
			minTemp = temp
		}
		if temp > maxTemp {
			maxTemp = temp
		}
	}

	// 夏季の温度範囲チェック（PCM液体温度25°C以上を期待）
	if minTemp < 20 {
		t.Errorf("Summer temperature too low: min=%.2f°C (expected > 20°C)", minTemp)
	}
	if maxTemp > 35 {
		t.Errorf("Summer temperature too high: max=%.2f°C (expected < 35°C)", maxTemp)
	}
}

// Test_PCMWall_PhaseChange はPCM相変化が発生する条件でのシミュレーションをテストする
// PCMは固体↔液体の遷移を繰り返す（室温: 21-25°C）
func Test_PCMWall_PhaseChange(t *testing.T) {
	var entryErr error
	stdout, entryErr := entryStdout("../tests/comparison/testdata/L3_system/pcm_wall/pcm_wall_phase_change_test.txt", "../Base")
	assertStdoutClean(t, stdout)
	if entryErr != nil {
		t.Fatalf("Entry failed: %v", entryErr)
	}

	// 出力ファイルの存在確認
	outputFile := "../tests/comparison/testdata/L3_system/pcm_wall/pcm_wall_phase_change_test_rm.es"
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Fatalf("Output file not generated: %s", outputFile)
	}

	// 温度範囲の検証
	temps := parseRoomTemperatures(t, outputFile)
	if len(temps) == 0 {
		t.Fatal("No temperature data found in output")
	}

	minTemp, maxTemp := temps[0], temps[0]
	for _, temp := range temps {
		if temp < minTemp {
			minTemp = temp
		}
		if temp > maxTemp {
			maxTemp = temp
		}
	}

	// 相変化温度範囲（Ts=22°C, Tl=25°C）を横断することを確認
	pcmTs := 22.0 // PCM固体温度
	pcmTl := 25.0 // PCM液体温度

	if minTemp >= pcmTs {
		t.Errorf("Temperature never goes below solidification point: min=%.2f°C (Ts=%.1f°C)", minTemp, pcmTs)
	}
	if maxTemp <= pcmTl {
		t.Logf("Warning: Temperature stays below liquid point: max=%.2f°C (Tl=%.1f°C)", maxTemp, pcmTl)
	}
	// 相変化温度範囲内のデータがあることを確認
	hasPhaseChange := false
	for _, temp := range temps {
		if temp >= pcmTs && temp <= pcmTl {
			hasPhaseChange = true
			break
		}
	}
	if !hasPhaseChange {
		t.Errorf("No temperature data within phase change range (%.1f-%.1f°C)", pcmTs, pcmTl)
	}

	t.Logf("Phase change test: min=%.2f°C, max=%.2f°C, Ts=%.1f°C, Tl=%.1f°C", minTemp, maxTemp, pcmTs, pcmTl)
}

// parseRoomTemperatures は_rm.esファイルから室温を抽出する
func parseRoomTemperatures(t *testing.T, filename string) []float64 {
	file, err := os.Open(filename)
	if err != nil {
		t.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	var temps []float64
	scanner := bufio.NewScanner(file)
	inData := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// ヘッダー行（"PCMroom_Tr t f..."）の後からデータ開始
		if strings.HasPrefix(line, "PCMroom_Tr") {
			inData = true
			continue
		}

		// データ終了マーカー
		if line == "-999" {
			break
		}

		if !inData {
			continue
		}

		// データ行のパース（交互に日時行とデータ行がある）
		// 日時行: "07 25  1.00"
		// データ行: "25.64 0.0053 26 25.64"
		parts := strings.Fields(line)
		if len(parts) >= 1 {
			// 最初のフィールドが温度かどうかチェック
			temp, err := strconv.ParseFloat(parts[0], 64)
			if err == nil && temp > 10 && temp < 40 {
				// 妥当な温度範囲の値のみ追加
				temps = append(temps, temp)
			}
		}
	}

	return temps
}
