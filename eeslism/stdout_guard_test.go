// stdout 汚染ガード
//
// 背景: デバッグ print による stdout 汚染が長期間検出されなかった(dff8ec4 で除去)。
// 原因は「比較テストは .es ファイルのみ比較し、stdout を誰も検証していない」こと。
// さらに go test は非 verbose 実行時、PASS したパッケージの生 stdout を表示しない
// ため、目視でも気づけない。再発防止として、Entry() 実行を伴うテストで stdout が
// 既知の正規出力(C版由来の進捗表示・診断メッセージ等)のみであることを検証する。
//
// 使い方:
//
//	stdout, entryErr := entryStdout(file, eflPath) // EntryWithOptions で Writer に受ける
//	if entryErr != nil { t.Fatalf(...) }
//	assertStdoutClean(t, stdout)
//
// (CLI と同じ os.Stdout 経路を確かめたいときは captureStdout で Entry を囲む)
//
// 新しい正規出力(C版に対応する print)を追加した場合は、allowedStdoutPatterns に
// 出典コメント付きでパターンを追加すること。
package eeslism

import (
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
)

// forbiddenStdoutPatterns は、1行でも一致したら即 FAIL とする禁止パターン。
// 先頭領域(後述)を含む全行に適用される。
var forbiddenStdoutPatterns = []*regexp.Regexp{
	// デバッグ print の典型署名(46538dc で混入 → dff8ec4 で除去した実績パターン)
	regexp.MustCompile(`DEBUG`),
}

// allowedStdoutPatterns は、Entry() 実行中の正規 stdout 出力の allowlist。
// 最初の "=== " 行以降の各行は、いずれかのパターンに完全一致しなければ FAIL。
// 全パターンは tests/comparison/testdata の全比較ケース(main + variants)を C版と Go版で実行して照合した出力
// (+出典ソース行の確認)に基づく。C版と同様に Eprint/Errprint はエラーファイル
// (Ferr)だけでなく stdout にも出力される仕様のため、それらも正規出力に含む。
var allowedStdoutPatterns = []*regexp.Regexp{
	// 空行
	regexp.MustCompile(`^\s*$`),

	// --- 入力解析フェーズ ---
	// セクション解析マーカー「=== TITLE」「=== *」など (eeinput_s.go:686)
	// ※「=== TITLE」直後のタイトル自由文1行は assertStdoutClean が文脈で許可する
	regexp.MustCompile(`^=== (\*|[A-Z][A-Z0-9_]*)$`),
	// 出力ファイル名の表示 (eeinput_s.go、C版 eeinput_s.c:197)
	regexp.MustCompile(`^== File  Output=.*$`),
	// C版由来の通知メッセージ ERRFMTA形式 "xxx %s xxx %s" (u_ees3lb.go Eprint/Errprint)
	// 例: xxx <Eeinput> xxx xxxxx (Eeinput) xxxxx :   E
	//     xxx PUMP oir FAN xxx <PumpFanPLC>  PFtype=F  type=(null)
	// ※ `xxx Compodata xxx <カタログ名>` は eqpcat の戻り値取り違えで
	//   「カタログが見つかったとき」に出ていたもの。修正済みなので
	//   正常な入力では出ない(未定義のカタログ名を書いたときだけ出る)。
	regexp.MustCompile(`^xxx .* xxx.*$`),
	// 同 ERRFMT形式 "xxxxx %s xxxxx : " (mceqcadat.go ほか)
	// 例: xxxxx Eqcadata xxxxx :  Qmax
	regexp.MustCompile(`^xxxxx .* xxxxx :.*$`),
	// GDAT: 計算時間間隔の表示 (eegndata.go:223)
	regexp.MustCompile(`^<<Gdata>> dtm=\d+$`),
	// DIVID: 壁体分割・モンテカルロ点数 (eeinput_s.go:907-908)
	regexp.MustCompile(`^deviding of wall mm: [0-9.]+$`),
	regexp.MustCompile(`^number of point in montekalro: \d+$`),
	// TREE / POLYGON の定義数 (eeinput_s.go、C版 DATAIN.c treedata/polydata)
	regexp.MustCompile(`^<treedata> Ntree=\d+$`),
	regexp.MustCompile(`^<polydata> Npoly=\d+$`),
	// システム変数ポインタ設定の通知 (eenvptr.go:59, 64)
	regexp.MustCompile(`^<\*envptr>( .*)?$`),
	regexp.MustCompile(`^xxxx  .*$`),
	// VCFILE データファイルのヘッダ解析結果 (epsinput.go esondat、C版 ee/epsinput.c と同文)
	regexp.MustCompile(`^esondat  (title|w|tid|Ntime|tmdt|flid)=.*$`),

	// --- 気象データ・地表面温度 ---
	// (気象データ読み込み進捗 "Mon=%d  Day=%d" / "C Mon=%s Day=%s" は C版で
	//  コメントアウトされているので出さない)
	// 地表面温度の計算 (wdread.go:602, 678)
	regexp.MustCompile(`^地表面温度の計算(開始|終了)$`),

	// --- シミュレーションループ ---
	// 日別進捗表示 "1/1 *" "7/19)" など (e79.go:581-588)
	regexp.MustCompile(`^\d{1,2}/\d{1,2}\)?( \*)?$`),
	// 形態係数計算の開始・終了 (e79.go:597-613)
	regexp.MustCompile(`^form_factor calcuration (start|end)(:shad\[\d+\]=-?[0-9.]+,shad\[\d+\]=-?[0-9.]+)?$`),
	// モンテカルロ法による形態係数の結果 (MONTE_CARLO.go:220)
	regexp.MustCompile(`^\S+ faia=-?[0-9.]+ faig=-?[0-9.]+ faib=-?[0-9.]+$`),
	// 収束ループが LOOP_MAX 回で収束しなかったときの通知 (e79.go vavLoop、C版 e79.c:1193-1194)
	regexp.MustCompile(`^収束しませんでした。 MAX=\d+$`),
	// 空気集熱器一体型PVの総合熱伝達率収束計算 (blsolarwall.go:480, 487)
	regexp.MustCompile(`^xxxxxx <FNKc> name=.* (acc|acr)=-?[0-9.]+$`),
	// 集熱面温度異常時のC版由来の通知 (blsolarwall.go:575)
	regexp.MustCompile(`^Error$`),
	// VWVユニットの通知 (mcvav.go:105, 213)
	regexp.MustCompile(`^xxxxxxxxx .* xxxxxxxxxxx$`),
	regexp.MustCompile(`^<VAVene> VWV SetDifferencialTemp\.=-?[0-9.]+$`),
	// OMVAV の風量反復が Gmax まで収束しなかったときの通知 (mcomvav.go:189、C版 mcomvav.c:191)
	regexp.MustCompile(`^\S+  風量が収束しませんでした。 G=-?[0-9.]+$`),

	// --- 異常終了 ---
	// 致命的エラー時の案内 (u_ees3lb.go Preexit、C版 u_ees3lb.c preexit)
	regexp.MustCompile(`^Press Hit Return Key \.\.\.\.\.\.\.$`),
}

// captureStdout は f() 実行中に os.Stdout へ書かれた内容を捕捉して返す。
//
// eeslism パッケージの標準出力相当の出力は、実行ごとの出力先
// (SIMCONTL.Stdout = EntryOptions.Stdout)に書かれる。Entry は呼び出し時の
// os.Stdout をそれに渡すので、Entry を囲めば os.Stdout の差し替えで捕捉できる。
// ただし NewSIMCONTL は作成時の os.Stdout を保持するので、f() の外で作った
// SIMCONTL の出力は捕捉できない。新しいテストでは os.Stdout を差し替えず、
// entryStdout / captureMsg / SIMCONTL.Stdout に Writer を渡すこと
// (captureStdout は「os.Stdout に何も出ないこと」の確認に使う)。
// パイプのカーネルバッファ(約64KB)を超える出力(年間計算ケース等)で書き込みが
// ブロックしないよう、別 goroutine で読み続ける。
//
// 注意: os.Stdout はプロセス全体で共有のため、並行テスト(t.Parallel)や
// goroutine で並行に走る Entry とは併用できない。本パッケージのテストは全て
// 逐次実行である(t.Parallel 不使用)。並行実行の出力は EntryWithOptions で受ける。
func captureStdout(t *testing.T, f func()) string {
	t.Helper()

	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("captureStdout: os.Pipe failed: %v", err)
	}
	os.Stdout = w

	done := make(chan string, 1)
	go func() {
		var sb strings.Builder
		io.Copy(&sb, r)
		r.Close()
		done <- sb.String()
	}()

	// f() が panic しても os.Stdout を復元し、reader goroutine を終了させる
	out := func() (out string) {
		defer func() {
			os.Stdout = orig
			w.Close()
			out = <-done
		}()
		f()
		return
	}()
	return out
}

// entryStdout は EntryWithOptions を呼び、標準出力相当の出力を文字列で返す。
// os.Stdout を差し替えないので並行実行でも使える。標準エラー相当は os.Stderr に出す
// (captureStdout と同じく、go test の出力に残す)。
func entryStdout(inFile, eflPath string) (string, error) {
	var sb strings.Builder
	err := EntryWithOptions(inFile, eflPath, EntryOptions{Stdout: &sb, Stderr: os.Stderr})
	return sb.String(), err
}

// entryQuiet は EntryWithOptions を標準出力相当を捨てて呼ぶ(標準エラー相当は os.Stderr)。
func entryQuiet(inFile, eflPath string) error {
	return EntryWithOptions(inFile, eflPath, EntryOptions{Stdout: io.Discard, Stderr: os.Stderr})
}

// assertStdoutClean は captureStdout / entryStdout で得た出力が正規パターンのみで構成される
// ことを検証する。想定外の行(デバッグ print の混入など)があればテストを FAIL
// させる。
//
// 先頭領域の扱い: 最初の "=== " 行(セクション解析開始)より前の行は allowlist
// 照合の対象外とする。かつて Go 版は前処理済み入力ファイルの全文をここに
// エコーしていた(C版には無い出力のため削除済み)。ただし
// forbiddenStdoutPatterns(DEBUG 等)は先頭領域を含む全行に適用する。
func assertStdoutClean(t *testing.T, output string) {
	t.Helper()

	const maxReport = 20 // FAIL 時のログ肥大を防ぐため報告行数を制限
	violations := 0
	report := func(format string, args ...interface{}) {
		violations++
		if violations <= maxReport {
			t.Errorf(format, args...)
		}
	}

	inEcho := true        // 先頭領域(最初の "=== " 行より前)内か
	titleFollows := false // 直前の行が "=== TITLE" か(直後の1行はタイトル自由文)

	for i, line := range strings.Split(output, "\n") {
		// 禁止パターンは先頭領域を含む全行を検査
		for _, re := range forbiddenStdoutPatterns {
			if re.MatchString(line) {
				report("stdout line %d: forbidden pattern %q matched: %q", i+1, re.String(), line)
			}
		}

		if strings.HasPrefix(line, "=== ") {
			inEcho = false
		}
		if inEcho {
			continue
		}

		// タイトル自由文 (eeinput_s.go が "=== TITLE" の直後に出力)
		if titleFollows {
			titleFollows = false
			continue
		}
		if line == "=== TITLE" {
			titleFollows = true
			continue
		}

		allowed := false
		for _, re := range allowedStdoutPatterns {
			if re.MatchString(line) {
				allowed = true
				break
			}
		}
		if !allowed {
			report("stdout line %d: unexpected output (not in allowlist): %q", i+1, line)
		}
	}

	if violations > maxReport {
		t.Errorf("... and %d more unexpected stdout lines (total %d)", violations-maxReport, violations)
	}
	if violations > 0 {
		t.Errorf("stdout に想定外の出力があります。デバッグ print の混入を確認してください。" +
			"正規の出力(C版由来)であれば eeslism/stdout_guard_test.go の allowedStdoutPatterns に追加してください。")
	}
}
