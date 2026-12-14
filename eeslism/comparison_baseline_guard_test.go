// 比較テスト基準値(c_output)の欠落・退化ガード
//
// 背景: c_output の *.es はかつて .gitignore 対象で git 管理外だったため、ローカルで
// 基準値が失われても git status には現れなかった(現在は年間計算の2件 untrackedBaselines を除き
// 追跡している)。それにもかかわらず比較テストは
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
// 使い方: 比較テスト(TestComparisonBytes)が各ケースの冒頭で requireComparisonBaseline を呼ぶ。
//
// go_output(保存済みの Go 版出力)は、それを読む静的比較(旧 TestComparison_*)を廃止したので
// 検査しない(comparison_test.go 冒頭参照)。
//
// 退化の検査はもう1段ある。基準値のファイルが揃っていても、ケースの主対象の機器が一度も動かず、
// その熱量の欄が c_output で全時刻 0 なら、C と Go が同じ「何もしない」出力を出して一致している
// だけで、機器の移植は検証されていない。TestComparisonBaselineNonTrivial がこれを検知する
// (comparisonTargetEquipment・knownTrivialBaselines)。
package eeslism

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// comparisonTestdataRel は eeslism パッケージから見た比較テストデータのルート。
const comparisonTestdataRel = "../tests/comparison/testdata"

// comparisonTestdataMarker は任意のパス(相対/絶対)から登録簿キーを切り出す目印。
const comparisonTestdataMarker = "tests/comparison/testdata/"

// knownBaselineAnomalies は「c_output が正常に揃わないことが既知・意図的」な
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
//	./tests/comparison/regenerate_c_output.sh <レベル>/<ケース>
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
}

// untrackedBaselines は容量のため git で追跡していない C版基準値の登録簿(.gitignore と対応)。
// キーは knownBaselineAnomalies と同じ形式、値は理由。
//
// c_output の .es は追跡しているので新しい clone(CI 等)でも比較できるが、ここに挙げた
// 基準値だけは clone に無い。c_output ディレクトリが無いときに限り「想定どおりの欠落」として
// 理由を表示して比較を外す。ディレクトリがあれば(基準値を再生成した手元の checkout)通常どおり
// 検査するので、空・0バイトなどの退化は従来どおり検知する。
var untrackedBaselines = map[string]string{
	"L4_annual/standard_house":                      "年間計算 annual_test.txt の基準値(約240MB)。容量のため git 管理外(.gitignore)",
	"L4_annual/standard_house/variants/annual_test": "standard_house と同じ入力の variants 側の基準値(約240MB)。容量のため git 管理外(.gitignore)",
}

// untrackedBaselineAbsent は key が git 管理外の基準値で、かつ caseDir に c_output ディレクトリが
// 無い(新しい clone 等)ときに、その理由と true を返す。
func untrackedBaselineAbsent(caseDir, key string) (string, bool) {
	reason, ok := untrackedBaselines[key]
	if !ok || isDir(filepath.Join(caseDir, "c_output")) {
		return "", false
	}
	return reason, true
}

// baselineAnomaly は1ケースの c_output の異常を表す。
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

// inspectBaseline はケースディレクトリの c_output を検査して異常を列挙する。
func inspectBaseline(caseDir string) baselineAnomaly {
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

	return a
}

// requireComparisonBaseline は比較テストの実行前に基準値の健全性を検査する。
//
// 比較不能な欠落があれば、登録簿にあれば理由付き SKIP、無ければ FAIL する。
// 必ず該当ケースの t.Run サブテスト内から呼ぶこと(親テスト全体を巻き込まないため)。
func requireComparisonBaseline(t *testing.T, caseDir string) {
	t.Helper()

	key := baselineCaseKey(caseDir)
	a := inspectBaseline(caseDir)
	if len(a.Blocking) == 0 {
		return
	}
	detail := strings.Join(a.Blocking, "; ")

	if reason, registered := knownBaselineAnomalies[key]; registered {
		t.Skipf("known baseline gap [%s]: %s (%s)", key, reason, detail)
		return
	}

	t.Fatalf("比較基準値が欠落しています [%s]: %s\n"+
		"  c_output の *.es は git で追跡しています。git status で消えたファイルを確認し、git checkout で戻すか、\n"+
		"  再生成:  ./tests/comparison/regenerate_c_output.sh %s\n"+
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
// 比較テスト(TestComparisonBytes)は入力 .txt から基準値の置き場所を辿るため、
// 入力に対応しないディレクトリ(出力だけ残った variants 等)の異常は見えない。
// 本テストがテストデータ側からディレクトリを走査することでその穴を塞ぐ。
func TestComparisonBaselineIntegrity(t *testing.T) {
	cases, err := listComparisonCases(comparisonTestdataRel)
	if err != nil {
		t.Fatalf("比較テストデータを列挙できません(%s): %v", comparisonTestdataRel, err)
	}
	if len(cases) == 0 {
		t.Fatalf("比較テストデータが1件も見つかりません: %s", comparisonTestdataRel)
	}

	// 入力 .txt に対応する基準値キーも加える。c_output が無く go_output 等も無い variants
	// ディレクトリ(C版が異常終了する既知の入力など)は git に無いので、新しい clone では
	// ディレクトリ走査だけでは見えない。
	inputs, _, err := discoverComparisonInputs(comparisonTestdataRel)
	if err != nil {
		t.Fatalf("比較テストの入力を列挙できません(%s): %v", comparisonTestdataRel, err)
	}
	caseSet := make(map[string]bool, len(cases))
	for _, key := range cases {
		caseSet[key] = true
	}
	for _, in := range inputs {
		if !caseSet[in.Key] {
			caseSet[in.Key] = true
			cases = append(cases, in.Key)
		}
	}
	sort.Strings(cases)

	registeredSeen := make(map[string]bool, len(knownBaselineAnomalies))

	for _, key := range cases {
		caseDir := filepath.Join(comparisonTestdataRel, key)
		if reason, absent := untrackedBaselineAbsent(caseDir, key); absent {
			t.Logf("[UNTRACKED] %s: c_output が無いので検査しない(想定どおり) — %s", key, reason)
			continue
		}
		problems := inspectBaseline(caseDir).all()
		reason, registered := knownBaselineAnomalies[key]
		if registered {
			registeredSeen[key] = true
		}

		switch {
		case len(problems) > 0 && !registered:
			t.Errorf("基準値が欠落/退化しています [%s]: %s\n"+
				"  c_output の *.es は git で追跡しています。git status で消えたファイルを確認し、git checkout で戻すか、\n"+
				"  再生成:  ./tests/comparison/regenerate_c_output.sh %s\n"+
				"  C版が異常終了して生成できない場合は、eeslism/comparison_baseline_guard_test.go の\n"+
				"  knownBaselineAnomalies に理由(C版の終了コード・原因)付きで登録してください。",
				key, strings.Join(problems, "; "), key)

		case len(problems) == 0 && registered:
			t.Errorf("登録簿が実態とズレています [%s]: %q として登録されていますが、"+
				"現在 c_output は正常です。"+
				"eeslism/comparison_baseline_guard_test.go の knownBaselineAnomalies から削除してください。",
				key, reason)

		case len(problems) > 0:
			t.Logf("[KNOWN] %s: %s (%s)", key, reason, strings.Join(problems, "; "))
		}
	}

	// git 管理外の基準値は clone に variants ディレクトリごと無いことがあるので、
	// 陳腐化はケース(<レベル>/<ケース>)の有無で判定する。
	for key, reason := range untrackedBaselines {
		caseKey, _, _ := strings.Cut(key, "/variants/")
		if !caseSet[caseKey] {
			t.Errorf("untrackedBaselines のケースがありません [%s] (%q)。"+
				"ケースを消したのなら untrackedBaselines と .gitignore からも消してください", key, reason)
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

// ---------------------------------------------------------------------------
// 自明な基準値(主対象の機器の熱量が全時刻 0)の検知
// ---------------------------------------------------------------------------

// comparisonTargetEquipment はケースディレクトリ(<レベル>/<ケース>)ごとの主対象の機器。
// 値は c_output の -cat に現れる種別名(BOI・HCC・PIPE 等。ファン・ダクトは PUMP・PIPE と
// して出る)。nil は「機器を対象としないケース」(外皮・日影・PCM 壁など)。
//
// 全ケースディレクトリの宣言を必須にしている(宣言の無いケースは FAIL)。新しいケースを足したら
// ここに主対象を書くこと。そうすれば、機器が一度も動かない入力を足したときに
// TestComparisonBaselineNonTrivial が検知する。
// 種別を複数書いたときは、c_output に現れたそれぞれについて判定し、1つでも全時刻 0 なら自明とする。
var comparisonTargetEquipment = map[string][]string{
	"L1_basic/contl_logic":                    {"HCLD"},
	"L1_basic/exsrf_alo_calc":                 nil, // 外表面熱伝達率・fsolm・OTc・家具。機器なし(室自身の作用温度 LOAD)
	"L1_basic/simple_room_full":               nil,
	"L1_basic/simple_room_internal_heat":      nil,
	"L1_basic/simple_room_natural_convection": nil,
	"L1_basic/simple_room_schedule":           nil,
	"L1_basic/simple_room_vent":               nil,
	"L1_basic/simple_room_vent_scheduled":     nil,
	"L1_basic/simple_room_window_switch":      nil,
	"L1_basic/two_room_vent":                  nil, // 室間換気と Hcap。機器なし(RoomB は室自身の LOAD:H)
	"L2_equipment/air_collector":              {"COL"},
	"L2_equipment/boiler_heating":             {"BOI"},
	"L2_equipment/boiler_qmin":                {"BOI", "REFA"}, // refa_unlim_test は REFA だけ
	"L2_equipment/comfort":                    nil,
	"L2_equipment/cooling_coil":               {"HCC"},
	"L2_equipment/coordnt":                    nil,
	"L2_equipment/coordnt_sblk":               nil,
	"L2_equipment/coordnt_wd":                 nil,
	"L2_equipment/desiccant":                  {"DESICCANT"},
	"L2_equipment/divid":                      nil,
	"L2_equipment/duct":                       {"PIPE"}, // DUCT は -cat で PIPE として出る
	"L2_equipment/evpcooling":                 {"EVPCOOLING"},
	"L2_equipment/fan":                        {"PUMP", "PIPE"}, // FAN は PUMP、DUCT は PIPE として出る
	"L2_equipment/hcld_latent":                {"HCLD"},
	"L2_equipment/hcld_simple":                {"HCLD"},
	"L2_equipment/hcldw_boiler":               {"HCLD", "BOI"}, // HCLDW は HCLD として出る
	"L2_equipment/heat_pump":                  {"REFA"},
	"L2_equipment/heat_pump_cooling":          {"REFA"},
	"L2_equipment/helm":                       nil,
	"L2_equipment/hex":                        {"HEX"},
	"L2_equipment/obs":                        nil,
	"L2_equipment/obs_triangle":               nil,
	"L2_equipment/omvav":                      {"RPNL"}, // OMVAV 自体は _sc に出ないので集熱面(RPNL)で見る
	"L2_equipment/polygon":                    nil,
	"L2_equipment/polygon_rmp":                nil,
	"L2_equipment/pump_pipe":                  {"PUMP", "PIPE"},
	"L2_equipment/pv":                         {"PV"},
	"L2_equipment/qmeas":                      {"QMEAS"},
	"L2_equipment/rmac":                       {"HCLD"}, // RMAC/RMACD は HCLD として出る
	"L2_equipment/rmac_overload":              {"HCLD"},
	"L2_equipment/room_humidity_load":         {"HCLD"},
	"L2_equipment/solar_collector":            {"COL"},
	"L2_equipment/stheat":                     {"STHEAT"},
	"L2_equipment/storage_tank":               {"STANK"},
	"L2_equipment/sunbrk":                     nil,
	"L2_equipment/sunbrk_type_hl":             nil,
	"L2_equipment/thex":                       {"THEX"},
	"L2_equipment/tree_shadow":                nil,
	"L2_equipment/tree_shadow_seasonal":       nil,
	"L2_equipment/valv":                       {"BOI"},         // 弁は _sc に出ないので熱源で見る
	"L2_equipment/vav":                        {"HCLD", "BOI"}, // VAV/VWV は熱量欄を持たないので熱源で見る
	"L2_equipment/vav_cooling":                {"HCLD"},
	"L2_equipment/vav_modulating":             {"HCLD"}, // VAV は熱量欄を持たないので熱源で見る
	"L2_equipment/vwv":                        {"HCC"},
	"L2_equipment/vwv_hcc_modulating":         {"HCC", "BOI"},
	"L2_equipment/vwv_panel":                  {"RPNL", "BOI"},
	"L3_system/pcm_wall":                      nil,
	"L3_system/radiant_ceiling":               {"RPNL"},
	"L3_system/radiant_floor":                 {"RPNL"},
	"L3_system/solar_wall":                    {"RPNL"},
	"L4_annual/standard_house":                {"HCLD"},
}

// knownTrivialBaselines は主対象の機器の熱量が c_output で全時刻 0 になっている(自明な)
// 基準値の登録簿。キーは基準値のキー、値は理由。C と Go が同じ「何もしない」出力を出して
// 一致しているだけで、機器の計算は検証されていない。入力を直して外すのが本来の対処
// (doc/test_coverage_audit_2026-12.md の 6章 6位)。
//
// TestComparisonBaselineNonTrivial は、登録の無い自明な基準値と、自明でなくなった登録を
// どちらも FAIL にする。
var knownTrivialBaselines = map[string]string{
	"L2_equipment/qmeas":                                         "QMEAS の H 端と C 端の温度が常に等しく Qt=0",
	"L2_equipment/qmeas/variants/qmeas_air_simple":               "空気側の QMEAS。系統がファンだけで Qt=0",
	"L2_equipment/qmeas/variants/qmeas_air_test":                 "空気側の QMEAS。系統が一度も ON にならず Qt=0(HCC も 0)",
	"L3_system/radiant_ceiling":                                  "冷房パネル。冷水が室温より低くならずパネルの Q=0",
	"L3_system/radiant_ceiling/variants/radiant_ceiling_cooling": "radiant_ceiling と同じ入力(メインの基準値と variants の両方がある)",
	"L2_equipment/duct":                                          "DUCT の Q が全時刻 0",
	"L2_equipment/duct/variants/duct_test":                       "duct と同じ入力。DUCT の Q が全時刻 0",
	"L2_equipment/fan":                                           "DUCT の Q が全時刻 0(ファンの E は日積算が負の -24Wh という不自然な値)",
	"L2_equipment/fan/variants/fan_test":                         "fan と同じ入力。DUCT の Q が全時刻 0",
	"L2_equipment/pump_pipe/variants/solar_pump_test":            "PUMP・PIPE とも全時刻 0(集熱ポンプが一度も動かない)",
	"L3_system/radiant_floor/variants/radiant_floor":             "床暖房パネルの Q が全時刻 0",
	"L3_system/radiant_floor/variants/radiant_floor_debug":       "床暖房パネルの Q が全時刻 0(名前に反して *debug も使っていない)",
	"L4_annual/standard_house":                                   "annual_test の HCLD 4台が全時刻 0",
	"L4_annual/standard_house/variants/annual_test":              "standard_house と同じ入力。HCLD 4台が全時刻 0",
}

// esCatElements は .es の -cat 節から「種別 → 要素名」を取り出す。
// 種別の行は字下げなしの「種別 台数」、要素の行はそれ以外(字下げあり、または
// "RoomAC 4 36 14 14 8" のように3語以上)。
func esCatElements(data []byte) map[string][]string {
	out := map[string][]string{}
	lines := strings.Split(string(data), "\n")
	in := false
	typ := ""
	for _, l := range lines {
		tl := strings.TrimSpace(l)
		if !in {
			if tl == "-cat" {
				in = true
			}
			continue
		}
		if strings.HasPrefix(tl, "*") || tl == "#" {
			break
		}
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		if len(f) == 2 && !strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "\t") {
			if _, err := fmt.Sscanf(f[1], "%d", new(int)); err == nil {
				typ = f[0]
				continue
			}
		}
		if typ != "" {
			out[typ] = append(out[typ], f[0])
		}
	}
	return out
}

// targetHeatState は1種別の判定結果。
type targetHeatState struct {
	seen    bool // 熱量の欄(種別 q・Q・e・E)を1つ以上読めた
	nonZero bool // 0 でない値が1つでもあった
}

// inspectTargetHeat は c_output の _sc・_dc・_mc を読み、主対象の種別ごとに熱量の欄が
// 0 でない値を持つかを調べる。要素 "Tank:2CD" の欄は "Tank:C_Q" のように書かれるので、
// 要素名の ":" より前で前方一致させる。ReadES で読めないファイル(C版の _dc の欄数の
// 食い違い等)は使わない。
func inspectTargetHeat(cDir string, targets []string) map[string]*targetHeatState {
	st := map[string]*targetHeatState{}
	for _, typ := range targets {
		st[typ] = &targetHeatState{}
	}
	files, _ := filepath.Glob(filepath.Join(cDir, "*.es"))
	for _, f := range files {
		if !(strings.HasSuffix(f, "_sc.es") || strings.HasSuffix(f, "_dc.es") || strings.HasSuffix(f, "_mc.es")) {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil || len(data) == 0 {
			continue
		}
		cat := esCatElements(data)
		tbl, err := ReadES(strings.NewReader(string(data)))
		if err != nil {
			continue
		}
		for _, typ := range targets {
			for _, elm := range cat[typ] {
				base, _, _ := strings.Cut(elm, ":")
				for i, name := range tbl.names {
					if !strings.HasPrefix(name, base+"_") && !strings.HasPrefix(name, base+":") {
						continue
					}
					switch tbl.types[i] {
					case "q", "Q", "e", "E":
					default:
						continue
					}
					st[typ].seen = true
					for _, v := range tbl.cols[i] {
						if x, err := strconv.ParseFloat(v, 64); err == nil && x != 0 {
							st[typ].nonZero = true
							break
						}
					}
				}
			}
		}
	}
	return st
}

// TestComparisonBaselineNonTrivial は、各基準値で主対象の機器の熱量の欄が全時刻 0 になって
// いないかを調べる(comparisonTargetEquipment・knownTrivialBaselines)。
//
//	登録なし + 自明         → FAIL(機器が一度も動かない入力が比較ケースに加わった)
//	登録あり + 自明でない   → FAIL(入力を直したなら登録を外す)
//	主対象が c_output に無い → FAIL(基準値の退化。C版パーサの取りこぼし等)
//
// c_output が1件も無い環境(新しい clone 等)では SKIP する(全消失は TestComparisonBaselineIntegrity が検知)。
func TestComparisonBaselineNonTrivial(t *testing.T) {
	inputs, _, err := discoverComparisonInputs(comparisonTestdataRel)
	if err != nil {
		t.Fatalf("比較テストデータを列挙できません(%s): %v", comparisonTestdataRel, err)
	}
	if !comparisonHaveCOutput(inputs) {
		t.Skip("C版の基準値(c_output)が1件もありません(TestComparisonBytes 参照)")
	}

	// ケースディレクトリの宣言の過不足。
	caseDirs := map[string]bool{}
	for _, in := range inputs {
		caseDirs[path.Dir(in.Rel)] = true
	}
	for cd := range caseDirs {
		if _, ok := comparisonTargetEquipment[cd]; !ok {
			t.Errorf("ケース %s の主対象の機器が comparisonTargetEquipment に宣言されていません"+
				"(-cat の種別名。機器を対象としないケースなら nil)", cd)
		}
	}
	for cd := range comparisonTargetEquipment {
		if !caseDirs[cd] {
			t.Errorf("comparisonTargetEquipment のケース %s がありません(ケースを消したのなら宣言も消す)", cd)
		}
	}

	seenKey := map[string]bool{}
	var keys []string
	cdirOf := map[string]string{}
	caseOf := map[string]string{}
	for _, in := range inputs {
		for _, b := range in.Baselines {
			if !seenKey[b.Key] {
				seenKey[b.Key] = true
				keys = append(keys, b.Key)
				cdirOf[b.Key] = b.COutDir
				caseOf[b.Key] = path.Dir(in.Rel)
			}
		}
	}
	sort.Strings(keys)

	for _, key := range keys {
		if _, ok := knownBaselineAnomalies[key]; ok {
			continue // 基準値そのものが壊れている(別の登録簿で管理)
		}
		targets := comparisonTargetEquipment[caseOf[key]]
		if len(targets) == 0 {
			continue
		}
		st := inspectTargetHeat(cdirOf[key], targets)
		var zero, present []string
		for _, typ := range targets {
			s := st[typ]
			if !s.seen {
				continue
			}
			present = append(present, typ)
			if !s.nonZero {
				zero = append(zero, typ)
			}
		}
		reason, known := knownTrivialBaselines[key]
		switch {
		case len(present) == 0:
			t.Errorf("[%s] 主対象の機器 %v の熱量の欄が c_output の _sc/_dc/_mc にありません(基準値の退化か、宣言の誤り)",
				key, targets)
		case len(zero) > 0 && !known:
			t.Errorf("[%s] 主対象の機器 %v の熱量の欄が c_output で全時刻 0 です。C と Go が同じ「何もしない」出力で"+
				"一致しているだけで、機器の計算を検証していません。機器が動く入力にするか、"+
				"knownTrivialBaselines に理由付きで登録してください", key, zero)
		case len(zero) == 0 && known:
			t.Errorf("[%s] knownTrivialBaselines に %q として登録されていますが、主対象 %v の熱量は 0 ではありません。"+
				"登録を削除してください", key, reason, present)
		case known:
			t.Logf("[KNOWN TRIVIAL] %s: %v が全時刻 0 — %s", key, zero, reason)
		}
	}
	for key, reason := range knownTrivialBaselines {
		if !seenKey[key] {
			if why, absent := untrackedBaselineAbsent(filepath.Join(comparisonTestdataRel, key), key); absent {
				t.Logf("[UNTRACKED] %s: c_output が無いので自明性を判定しない(想定どおり) — %s", key, why)
				continue
			}
			t.Errorf("knownTrivialBaselines のキーに当たる基準値がありません [%s] (%q)", key, reason)
		}
	}
}
