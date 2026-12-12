// 比較テスト基準値(c_output / go_output)の欠落ガード
//
// 背景: c_output/go_output の *.es は .gitignore 対象で git 管理外のため、ローカルで
// 基準値が失われても git status には現れない。それにもかかわらず比較テストは
// 「c_output が無いケースは実行しない / variant は continue で読み飛ばす」実装だった
// ため、基準値が消えるとそのケースは SKIP ですらなくテスト出力から丸ごと消え、
// 比較テストが空虚に PASS していた(L4_annual の基準値退化 = コミット 6c6cf4f と同型の穴。
// 実際に L2_equipment/vwv/variants/vwv_hcldw_test の c_output 消失で再発した)。
//
// 対策: 基準値が揃わないケースを knownBaselineAnomalies に理由付きで登録し、
//
//	登録あり + 比較不能   → t.Skip(理由付き。テスト出力に SKIP として現れる)
//	登録なし + 比較不能   → FAIL (基準値が黙って消えたことを検知する)
//	登録あり + 異常なし   → FAIL (TestComparisonBaselineIntegrity が登録簿の陳腐化を検知)
//
// とすることで「安全網が黙って縮む」ことを構造的に不可能にする。
//
// 使い方: 比較テストのヘルパーの冒頭で呼ぶ。
//
//	requireComparisonBaseline(t, caseDir, true)  // 保存済み go_output と静的比較する場合
//	requireComparisonBaseline(t, caseDir, false) // Go版をその場で実行して比較する場合
package eeslism

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// comparisonTestdataRel は eeslism パッケージから見た比較テストデータのルート。
const comparisonTestdataRel = "../tests/comparison/testdata"

// comparisonTestdataMarker は任意のパス(相対/絶対)から登録簿キーを切り出す目印。
const comparisonTestdataMarker = "tests/comparison/testdata/"

// knownBaselineAnomalies は「c_output / go_output が正常に揃わないことが既知・意図的」な
// 比較テストケースの登録簿。
//
//	キー: tests/comparison/testdata/ からの相対パス
//	      (例 "L2_equipment/vwv/variants/vwv_hcldw_test")
//	値  : 理由。SKIP メッセージにそのまま出るので、C版の終了コードと原因を書くこと。
//
// 【登録簿に追加する前に】
// まず基準値の再生成を試すこと(C版は入力待ちで固まるため `< /dev/null` 必須。
// スクリプトは `echo "" | timeout 120` で対処済み):
//
//	./tests/comparison/regenerate_c_output.sh --both <レベル>/<ケース>
//
// C版が異常終了して基準値を作れないケースに限り、ここに登録する。
//
// 【登録簿の同期は TestComparisonBaselineIntegrity が強制する】
// 異常が解消したのに登録が残っている / 登録されていないケースに異常がある、
// のいずれも FAIL する。登録簿が実態からズレたまま放置されることはない。
var knownBaselineAnomalies = map[string]string{
	// C版が特異行列で異常終了する(2026-07-31 再確認)。
	//   open_eeslism/build/eeslism vwv_hcldw_test.txt < /dev/null
	//   → "xxx <matinv> xxx 対角要素に０があります  matrix=9x9  i=9  [<Syseqv>]"
	//   → exit code 15。生成される .es は _bdh.es 以外すべて 0 バイト。
	// Go版も同じ係数行列で同じ箇所(Syseqv の matinv, exit 15)で異常終了する
	// (Go版の i= 表記は pivot 行の添字で、C版とメッセージのみ異なる)。
	// 入力(VWV の -hcc に HCLDW を指定する構成)自体が degenerate で、
	// C版の入力を作り直さない限り基準値は得られないため恒久SKIP。
	"L2_equipment/vwv/variants/vwv_hcldw_test": "C版が特異行列で異常終了(exit 15, <matinv> 対角要素に0, matrix=9x9, Syseqv)し基準値を生成できない",

	// そもそもEESLISM入力ファイルではない。pcm_spc_table.txt は
	// pcm_wall_table_test.txt が `spcheattable=pcm_spc_table.txt` で参照する
	// PCM比熱テーブル(温度/エンタルピ 4行のデータ)。
	// regenerate_c_output.sh --all-variants がディレクトリ内の全 *.txt を
	// 入力とみなすため variants/pcm_spc_table/ が副産物として作られた。
	// C版に入力として食わせると segfault する(2026-07-31 再確認: exit 139)。
	"L3_system/pcm_wall/variants/pcm_spc_table": "テスト入力ではなくPCM比熱テーブルのデータファイル(pcm_wall_table_test.txt が参照)。C版に入力すると segfault(exit 139)",

	// 流量が決まらない病的な入力(RMACD -> 室 の経路に流量 (Go) を与えていない)。
	// 分岐・合流が無いので流量連立方程式が立たず、Mpath->cbcmp[0] が NULL のまま
	// Pflow が参照する。C版は NULL 参照で segfault(exit 139)していた。
	// C版パッチ(cbcmp NULL を入力エラーとする)後は C版・Go版とも
	//   "xxx <Pflow> xxx ACPath: 流量が未設定の末端経路があります NGv=1 i=0" → exit 9 (EXIT_PFLOW)。
	// c_output の .es は 19件中18件が 0 バイト(実質 _bdh.es しか比較できないが一致する)。
	"L2_equipment/vav_cooling/variants/simple_cooling_test": "経路の流量が未設定で決まらない病的な入力。C版・Go版とも Pflow でエラー終了(exit 9)。基準値は _bdh.es 以外すべて0バイト",

	// C版が途中で異常終了した基準値の残骸(c_output の .es 19件中18件が 0 バイト)。
	// デバッグ用に作られた variant で、同内容の比較は radiant_floor_norunup /
	// radiant_norunup_debug など他の variant がカバーしている。
	// 再生成しても同じ結果になるため、退化した基準値として記録のみ残す。
	"L3_system/radiant_floor/variants/radiant_floor_debug": "C版が途中で異常終了した退化基準値(.es 19件中18件が0バイト)。デバッグ用variantのため再生成せず記録のみ",
}

// baselineAnomaly は1ケースの c_output / go_output の異常を表す。
type baselineAnomaly struct {
	// Blocking は比較そのものが成立しない異常(基準値が1件も無い等)。
	// 該当すると登録済みなら SKIP、未登録なら FAIL になる。
	Blocking []string
	// Degraded は比較は動くが基準値が退化している異常(0バイト基準値など)。
	// 個別テストは続行するが、TestComparisonBaselineIntegrity は登録を要求する。
	Degraded []string
}

// all は Blocking と Degraded を連結して返す。
func (a baselineAnomaly) all() []string {
	out := make([]string, 0, len(a.Blocking)+len(a.Degraded))
	out = append(out, a.Blocking...)
	out = append(out, a.Degraded...)
	return out
}

// baselineCaseKey は任意のケースディレクトリパスから登録簿キーを求める。
// 相対パス("../tests/comparison/testdata/...")・絶対パスのどちらでも動くよう、
// カレントディレクトリに依存しない文字列切り出しで実装する
// (シミュレーション実行テストは chdir するため)。
func baselineCaseKey(caseDir string) string {
	p := filepath.ToSlash(filepath.Clean(caseDir))
	if i := strings.Index(p, comparisonTestdataMarker); i >= 0 {
		return p[i+len(comparisonTestdataMarker):]
	}
	return p
}

// esFilesIn はディレクトリ直下の .es ファイル名を返す。
// all は全件、nonEmpty は 0 バイトでないもの。
// 0 バイトの .es は「C版が途中で異常終了して中身を書けなかった残骸」であり、
// 基準値としての情報量がゼロなので区別する。
func esFilesIn(dir string) (all []string, nonEmpty []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".es" {
			continue
		}
		all = append(all, e.Name())
		info, err := e.Info()
		if err == nil && info.Size() > 0 {
			nonEmpty = append(nonEmpty, e.Name())
		}
	}
	sort.Strings(all)
	sort.Strings(nonEmpty)
	return all, nonEmpty
}

// isDir はディレクトリとして存在するかを返す。
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// inspectBaseline はケースディレクトリの c_output / go_output を検査して異常を列挙する。
// requireGoOutput=false のときは go_output を検査しない
// (Go版をその場で実行して比較するテストは保存済み go_output を使わないため)。
func inspectBaseline(caseDir string, requireGoOutput bool) baselineAnomaly {
	var a baselineAnomaly

	cDir := filepath.Join(caseDir, "c_output")
	cAll, cNonEmpty := esFilesIn(cDir)
	switch {
	case !isDir(cDir):
		a.Blocking = append(a.Blocking, "c_output ディレクトリが存在しない")
	case len(cAll) == 0:
		a.Blocking = append(a.Blocking, "c_output に .es が1件も無い")
	case len(cNonEmpty) == 0:
		a.Blocking = append(a.Blocking,
			fmt.Sprintf("c_output の .es が全て0バイト(%d件)", len(cAll)))
	case len(cNonEmpty) < len(cAll):
		a.Degraded = append(a.Degraded,
			fmt.Sprintf("c_output に0バイトの .es が %d/%d 件(C版が途中で異常終了した基準値の残骸)",
				len(cAll)-len(cNonEmpty), len(cAll)))
	}

	if !requireGoOutput {
		return a
	}

	gDir := filepath.Join(caseDir, "go_output")
	gAll, gNonEmpty := esFilesIn(gDir)
	switch {
	case !isDir(gDir):
		a.Blocking = append(a.Blocking, "go_output ディレクトリが存在しない")
	case len(gAll) == 0:
		a.Blocking = append(a.Blocking, "go_output に .es が1件も無い")
	case len(gNonEmpty) == 0:
		a.Blocking = append(a.Blocking,
			fmt.Sprintf("go_output の .es が全て0バイト(%d件)", len(gAll)))
	}

	// 中身のある基準値に対応するGo版出力が無い = その分の比較が黙って行われない。
	if len(cNonEmpty) > 0 && len(gAll) > 0 {
		have := make(map[string]bool, len(gAll))
		for _, f := range gAll {
			have[f] = true
		}
		var missing []string
		for _, f := range cNonEmpty {
			if !have[f] {
				missing = append(missing, f)
			}
		}
		if len(missing) > 0 {
			a.Degraded = append(a.Degraded,
				fmt.Sprintf("go_output に対応ファイルが無い基準値が %d/%d 件 (%s)",
					len(missing), len(cNonEmpty), strings.Join(missing, " ")))
		}
	}

	return a
}

// requireComparisonBaseline は比較テストの実行前に基準値の健全性を検査する。
//
//	requireGoOutput=true  … 保存済み go_output と静的比較するテスト用
//	requireGoOutput=false … Go版をその場で実行して比較するテスト用
//
// 比較不能な欠落があれば、登録簿にあれば理由付き SKIP、無ければ FAIL する。
// 必ず該当ケースの t.Run サブテスト内から呼ぶこと(親テスト全体を巻き込まないため)。
func requireComparisonBaseline(t *testing.T, caseDir string, requireGoOutput bool) {
	t.Helper()

	key := baselineCaseKey(caseDir)
	a := inspectBaseline(caseDir, requireGoOutput)
	if len(a.Blocking) == 0 {
		return
	}
	detail := strings.Join(a.Blocking, "; ")

	if reason, registered := knownBaselineAnomalies[key]; registered {
		t.Skipf("known baseline gap [%s]: %s (%s)", key, reason, detail)
		return
	}

	t.Fatalf("比較基準値が欠落しています [%s]: %s\n"+
		"  c_output/go_output の *.es は .gitignore 対象(git管理外)のため、消えても git status では気づけません。\n"+
		"  再生成:  ./tests/comparison/regenerate_c_output.sh --both %s\n"+
		"  C版が異常終了して生成できない場合は、eeslism/comparison_baseline_guard_test.go の\n"+
		"  knownBaselineAnomalies に理由(C版の終了コード・原因)付きで登録してください。",
		key, detail, key)
}

// listComparisonCases は tests/comparison/testdata 配下の全ケースディレクトリを
// 登録簿キー形式で列挙する。
// 構造は  <レベル>/<ケース>  と  <レベル>/<ケース>/variants/<バリアント>  の2階層。
func listComparisonCases(root string) ([]string, error) {
	levels, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	var cases []string
	for _, lv := range levels {
		if !lv.IsDir() || !strings.HasPrefix(lv.Name(), "L") {
			continue
		}
		caseEntries, err := os.ReadDir(filepath.Join(root, lv.Name()))
		if err != nil {
			return nil, err
		}
		for _, ce := range caseEntries {
			if !ce.IsDir() {
				continue
			}
			caseKey := lv.Name() + "/" + ce.Name()
			cases = append(cases, caseKey)

			variantEntries, err := os.ReadDir(filepath.Join(root, lv.Name(), ce.Name(), "variants"))
			if err != nil {
				continue // variants が無いケースは正常
			}
			for _, ve := range variantEntries {
				if ve.IsDir() {
					cases = append(cases, caseKey+"/variants/"+ve.Name())
				}
			}
		}
	}
	sort.Strings(cases)
	return cases, nil
}

// TestComparisonBaselineIntegrity は比較テストデータ全体を走査し、
// 「基準値の異常」と「登録簿」が完全に一致していることを検証する。
//
// 個別の比較テスト(TestComparison_*)は自分が参照するケースしか見ないため、
// バリアントディレクトリごと消えた場合など、テスト関数の配線から漏れた欠落は
// 検出できない。本テストがテストデータ側から走査することでその穴を塞ぐ。
func TestComparisonBaselineIntegrity(t *testing.T) {
	cases, err := listComparisonCases(comparisonTestdataRel)
	if err != nil {
		t.Fatalf("比較テストデータを列挙できません(%s): %v", comparisonTestdataRel, err)
	}
	if len(cases) == 0 {
		t.Fatalf("比較テストデータが1件も見つかりません: %s", comparisonTestdataRel)
	}

	registeredSeen := make(map[string]bool, len(knownBaselineAnomalies))

	for _, key := range cases {
		caseDir := filepath.Join(comparisonTestdataRel, key)
		problems := inspectBaseline(caseDir, true).all()
		reason, registered := knownBaselineAnomalies[key]
		if registered {
			registeredSeen[key] = true
		}

		switch {
		case len(problems) > 0 && !registered:
			t.Errorf("基準値が欠落/退化しています [%s]: %s\n"+
				"  c_output/go_output の *.es は .gitignore 対象(git管理外)のため、消えても git status では気づけません。\n"+
				"  再生成:  ./tests/comparison/regenerate_c_output.sh --both %s\n"+
				"  C版が異常終了して生成できない場合は、eeslism/comparison_baseline_guard_test.go の\n"+
				"  knownBaselineAnomalies に理由(C版の終了コード・原因)付きで登録してください。",
				key, strings.Join(problems, "; "), key)

		case len(problems) == 0 && registered:
			t.Errorf("登録簿が実態とズレています [%s]: %q として登録されていますが、"+
				"現在 c_output/go_output は正常です。"+
				"eeslism/comparison_baseline_guard_test.go の knownBaselineAnomalies から削除してください。",
				key, reason)

		case len(problems) > 0:
			t.Logf("[KNOWN] %s: %s (%s)", key, reason, strings.Join(problems, "; "))
		}
	}

	for key, reason := range knownBaselineAnomalies {
		if !registeredSeen[key] {
			t.Errorf("登録簿のケースディレクトリが存在しません [%s] (%q)。"+
				"ケースごと削除されたか、キーの綴りが誤っています。"+
				"ケースを廃止したのであれば knownBaselineAnomalies から削除してください。",
				key, reason)
		}
	}
}
