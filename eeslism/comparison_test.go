// .es の許容誤差付き比較(compareFiles)
//
// C版との比較は TestComparisonBytes(comparison_bytes_test.go)が担う。今の Go 版を全比較ケースで
// 実行し、c_output の .es とバイト比較する(差は区分付きの許可リストで管理する)。
//
// 以前ここにあった次のテストは、TestComparisonBytes に包含されるため 2026-12 に廃止した。
//   - TestComparison_* / TestPhysicsComparison_*: 保存済みの go_output(2026-08 生成)と c_output を
//     compareFiles で比べていた。今のコードを実行しないので、今の Go 版の検証になっていなかった。
//     判定も緩く、失敗の閾値は実質 1%(0.1% 未満は WithinTol、1% 未満は Warning)、|C| ≤ 1 の値は
//     どれだけ違っても警告止まり、行数・字句数の不一致と数値でない字句(制御状態の記号)は無視、
//     3字句以下の行は読み飛ばしていた。solar_wall は「温度が最大28℃乖離」という古い NOTE のまま
//     配線されていなかった(今は全19ファイルが C版とバイト一致し、TestComparisonBytes が比べる)。
//   - TestSimulation_*: 今の Go 版を実行していたが6系統だけで、比較は上と同じ compareFiles だった。
//
// compareFiles は、git 管理下の C版出力と比べる Building のテスト(building_geometry_example_test.go・
// building_system_example_test.go)が、libm の差の出る通常ビルドで使う許容差の比較として残している
// (-tags cmath ではそれらのテストもバイト比較する)。上の緩さはそのままなので、C版との一致の
// 判定に新しく使わないこと。
package eeslism

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// CompareConfig は比較設定を保持する
type CompareConfig struct {
	Tolerance         float64 // 許容相対誤差（デフォルト0.001 = 0.1%）
	WarnTol           float64 // 警告閾値（デフォルト0.01 = 1%）
	AbsTol            float64 // 許容絶対誤差（小さな値用）
	NearZeroThreshold float64 // ゼロ近傍判定閾値
	TempAbsTol        float64 // 温度用許容絶対誤差（デフォルト0.1度）
}

// FieldInfo はESファイルのフィールド情報
type FieldInfo struct {
	Name       string
	TypeChar   string // H, h, T, t, Q, q, E, e, etc.
	FormatChar string // d (integer), f (float)
	IsMetadata bool   // True if statistical metadata (time/count)
}

// CompareResult は比較結果を保持する
type CompareResult struct {
	FileName    string
	TotalValues int
	Matched     int
	WithinTol   int
	Warnings    int
	Failures    int
	MaxRelErr   float64
	MaxAbsErr   float64
	MaxErrLine  int
	MaxErrCol   int

	// フィールドタイプ別統計
	PhysicsTotal       int
	PhysicsDifferent   int
	PhysicsMaxRelErr   float64
	PhysicsMaxAbsErr   float64

	// 温度フィールド（絶対誤差で評価）
	TempTotal          int
	TempDifferent      int
	TempMaxAbsErr      float64

	NearZeroTotal      int
	NearZeroDifferent  int
	NearZeroMaxAbsErr  float64

	MetadataTotal      int
	MetadataDifferent  int
}

// DefaultCompareConfig はデフォルトの比較設定を返す
func DefaultCompareConfig() CompareConfig {
	return CompareConfig{
		Tolerance:         0.001,  // 0.1%
		WarnTol:           0.01,   // 1%
		AbsTol:            1e-10,
		NearZeroThreshold: 1.0,    // ゼロ近傍閾値
		TempAbsTol:        0.1,    // 温度許容絶対誤差 0.1度
	}
}

// parseESHeader はESファイルのヘッダーを解析してフィールド情報を取得
func parseESHeader(path string) ([]FieldInfo, int) {
	var fields []FieldInfo
	dataStart := 0

	file, err := os.Open(path)
	if err != nil {
		return fields, 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	inHeader := false
	lineNum := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lineNum++

		// ヘッダー開始マーカー
		if line == "#" {
			inHeader = true
			continue
		}

		if inHeader {
			// データ行の開始を検出（数字で始まる行または-999）
			if len(line) > 0 && (line[0] >= '0' && line[0] <= '9' || strings.HasPrefix(line, "-999")) {
				dataStart = lineNum
				break
			}

			// フィールド定義を解析
			// 例: "SupplyFan_Hq H d SupplyFan_Q Q f ..."
			tokens := strings.Fields(line)
			j := 0
			for j+2 < len(tokens) {
				name := tokens[j]
				typeChar := tokens[j+1]
				formatChar := tokens[j+2]

				// 統計メタデータの判定
				// H d: 時間カウント (Hours)
				// h d: 時刻 (hour/time)
				isMetadata := (typeChar == "H" || typeChar == "h") && formatChar == "d"

				fields = append(fields, FieldInfo{
					Name:       name,
					TypeChar:   typeChar,
					FormatChar: formatChar,
					IsMetadata: isMetadata,
				})
				j += 3
			}
		}
	}

	// sfq.es形式（TSV、#マーカーなし）の検出
	if len(fields) == 0 {
		file.Seek(0, 0)
		scanner = bufio.NewScanner(file)
		lineNum = 0
		for scanner.Scan() {
			line := scanner.Text()
			lineNum++
			// TSVヘッダー行を検出（Mo\tNd\ttime...）
			if strings.Contains(line, "\t") && strings.Contains(line, "Mo") && strings.Contains(line, "Nd") {
				cols := strings.Split(strings.TrimSpace(line), "\t")
				for _, col := range cols[3:] { // Mo, Nd, time をスキップ
					fields = append(fields, FieldInfo{
						Name:       col,
						TypeChar:   "f",
						FormatChar: "f",
						IsMetadata: false,
					})
				}
				dataStart = lineNum + 1
				break
			}
		}
	}

	return fields, dataStart
}

// compareFiles は2つのファイルを比較する
func compareFiles(refPath, testPath string, config CompareConfig) CompareResult {
	result := CompareResult{
		FileName: filepath.Base(refPath),
	}

	// ヘッダー解析
	fields, _ := parseESHeader(refPath)

	refLines, err := readDataLines(refPath)
	if err != nil {
		return result
	}

	testLines, err := readDataLines(testPath)
	if err != nil {
		return result
	}

	minLines := len(refLines)
	if len(testLines) < minLines {
		minLines = len(testLines)
	}

	// TSV形式かどうか判定
	isTSV := false
	if len(refLines) > 0 {
		isTSV = strings.Contains(refLines[0], "\t")
	}

	// 各行を比較
	for lineNum := 0; lineNum < minLines; lineNum++ {
		refLine := refLines[lineNum]
		testLine := testLines[lineNum]

		// -999行はスキップ
		if strings.HasPrefix(strings.TrimSpace(refLine), "-999") {
			continue
		}

		var refTokens, testTokens []string
		var dataOffset int

		if isTSV {
			refTokens = strings.Split(refLine, "\t")
			testTokens = strings.Split(testLine, "\t")
			dataOffset = 3 // Mo, Nd, time
		} else {
			refTokens = strings.Fields(refLine)
			testTokens = strings.Fields(testLine)

			// 空行はスキップ
			if len(refTokens) == 0 || len(testTokens) == 0 {
				continue
			}

			// 日付のみの行（2-3トークン）は比較をスキップ
			if len(refTokens) <= 3 {
				first := refTokens[0]
				if len(first) > 0 && first[0] >= '0' && first[0] <= '9' {
					// 日付行（例: "01 31" or "01 01 1.00"）はスキップ
					continue
				}
			}

			// 日付プレフィックスがない行（最初のトークンが数字で始まらないか、多くのトークンを持つ）
			if len(refTokens) > 0 {
				first := refTokens[0]
				if len(first) > 0 && first[0] >= '0' && first[0] <= '9' && len(refTokens) <= 5 {
					// 少ないトークン数で数字始まり = 日付プレフィックスあり（例: "01 01 1.00 value value"）
					dataOffset = 2
					if len(refTokens) > 2 && strings.Contains(refTokens[2], ".") {
						dataOffset = 3
					}
				} else if len(first) > 0 && !(first[0] >= '0' && first[0] <= '9') {
					// 数字で始まらない = データ行（例: "F 0.128 40.46..."）
					dataOffset = 0
				} else {
					// 多くのトークンで数字始まり = データ行（例: "744 40.5 1160700..."）
					dataOffset = 0
				}
			} else {
				dataOffset = 0
			}
		}

		// フィールドごとに比較
		fieldIdx := 0
		for i := dataOffset; i < len(refTokens) && i < len(testTokens); i++ {
			refVal, refErr := strconv.ParseFloat(refTokens[i], 64)
			testVal, testErr := strconv.ParseFloat(testTokens[i], 64)

			if refErr != nil || testErr != nil {
				// 解析できない場合もfieldIdxをインクリメント（文字型フィールドなど）
				fieldIdx++
				continue
			}

			result.TotalValues++
			relErr, absErr := calculateError(refVal, testVal)
			isDifferent := absErr > config.AbsTol

			// フィールドタイプに基づく分類
			isMetadata := false
			if fieldIdx < len(fields) {
				field := fields[fieldIdx]
				fieldIdx++

				if field.IsMetadata {
					// 統計メタデータ
					isMetadata = true
					result.MetadataTotal++
					if isDifferent {
						result.MetadataDifferent++
					}
				} else if field.TypeChar == "t" || field.TypeChar == "T" {
					// 温度フィールド: 絶対誤差0.1度で評価
					result.TempTotal++
					isTempDifferent := absErr > config.TempAbsTol
					if isTempDifferent {
						result.TempDifferent++
						if absErr > result.TempMaxAbsErr {
							result.TempMaxAbsErr = absErr
						}
					}
				} else if math.Abs(refVal) <= config.NearZeroThreshold {
					// ゼロ近傍の物理値
					result.NearZeroTotal++
					if isDifferent {
						result.NearZeroDifferent++
						if absErr > result.NearZeroMaxAbsErr {
							result.NearZeroMaxAbsErr = absErr
						}
					}
				} else {
					// 通常の物理値（熱量など）: 相対誤差で評価
					result.PhysicsTotal++
					if isDifferent {
						result.PhysicsDifferent++
						if relErr > result.PhysicsMaxRelErr {
							result.PhysicsMaxRelErr = relErr
						}
						if absErr > result.PhysicsMaxAbsErr {
							result.PhysicsMaxAbsErr = absErr
						}
					}
				}
			} else {
				// フィールド情報がない場合は従来の分類
				if math.Abs(refVal) <= config.NearZeroThreshold {
					result.NearZeroTotal++
					if isDifferent {
						result.NearZeroDifferent++
					}
				} else {
					result.PhysicsTotal++
					if isDifferent {
						result.PhysicsDifferent++
					}
				}
			}

			// 従来の分類（互換性のため）
			// NearZero値とメタデータは相対誤差が無意味なので、Failuresから除外
			isNearZero := math.Abs(refVal) <= config.NearZeroThreshold
			if absErr < config.AbsTol {
				result.Matched++
			} else if relErr < config.Tolerance {
				result.WithinTol++
			} else if relErr < config.WarnTol {
				result.Warnings++
			} else if isNearZero || isMetadata {
				// NearZero値とメタデータは相対誤差が大きくても警告止まり
				result.Warnings++
			} else {
				result.Failures++
			}

			// 最大誤差の更新
			if relErr > result.MaxRelErr {
				result.MaxRelErr = relErr
				result.MaxAbsErr = absErr
				result.MaxErrLine = lineNum + 1
				result.MaxErrCol = i + 1
			}
		}
	}

	return result
}

// readDataLines はファイルからデータ行のみを読み込む（ヘッダーをスキップ）
func readDataLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	inData := false

	for scanner.Scan() {
		line := scanner.Text()

		// データ部分の開始を検出（数字で始まる行）
		if !inData {
			trimmed := strings.TrimSpace(line)
			if len(trimmed) > 0 {
				firstChar := trimmed[0]
				if firstChar >= '0' && firstChar <= '9' {
					inData = true
				}
			}
		}

		if inData {
			lines = append(lines, line)
		}
	}

	return lines, scanner.Err()
}

// calculateError は相対誤差と絶対誤差を計算
func calculateError(ref, test float64) (relErr, absErr float64) {
	// NaN同士は一致とみなす
	if math.IsNaN(ref) && math.IsNaN(test) {
		return 0.0, 0.0
	}
	// 片方だけNaNの場合は最大誤差
	if math.IsNaN(ref) || math.IsNaN(test) {
		return 1.0, math.MaxFloat64
	}

	absErr = math.Abs(test - ref)

	if math.Abs(ref) > 1e-15 {
		relErr = absErr / math.Abs(ref)
	} else if absErr > 1e-15 {
		relErr = 1.0 // 参照が0で差がある場合は100%誤差
	} else {
		relErr = 0.0 // 両方とも0
	}

	return relErr, absErr
}

