package eeslism

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ファジング(entry_fuzz_test.go)で見つかった panic の回帰テスト。
//
// 各ケースは短期間化したシード(testdata/fuzzseeds)に最小限の置換を施した壊れた入力で、
// Entry が *PanicError ではなく C版どおり(または C版がクラッシュ・未定義動作・ハングの
// 場合は Go 版の入力エラー)の *ExitError を返し、標準出力にエラーメッセージを出すことを確かめる。
// 置換は探索で見つかった入力をシードとの行差分に縮めたもの(doc/library_api_design.md「ファジング」)。

type fuzzRegressCase struct {
	name     string
	seed     string      // testdata/fuzzseeds/<seed>
	replace  [][2]string // 先頭から順に1回ずつ置換する {old, new}
	wantCode int         // *ExitError.Code
	wantOut  string      // 標準出力に含まれるべき文字列(エラーメッセージ)
	cNote    string      // C版の挙動(記録用)
}

// fuzzRegressInput はケースの入力テキストを作る。
func fuzzRegressInput(t *testing.T, tc fuzzRegressCase) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fuzzSeedDir, tc.seed))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, r := range tc.replace {
		if !strings.Contains(s, r[0]) {
			t.Fatalf("seed %s does not contain %q", tc.seed, r[0])
		}
		s = strings.Replace(s, r[0], r[1], 1)
	}
	return s
}

// runFuzzRegressCases は各ケースを Entry に与えて、期待する *ExitError と
// 標準出力のメッセージを確かめる。
func runFuzzRegressCases(t *testing.T, cases []fuzzRegressCase) {
	t.Helper()
	catalog := fuzzCatalog(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			_, err := fuzzEntryMem(fuzzRegressInput(t, tc), catalog, EntryOptions{Stdout: &out})
			var pe *PanicError
			if errors.As(err, &pe) {
				t.Fatalf("Entry returned *PanicError: %v", pe)
			}
			var ee *ExitError
			if !errors.As(err, &ee) {
				t.Fatalf("Entry error = %v, want *ExitError(%d)\nstdout:\n%s", err, tc.wantCode, out.String())
			}
			if ee.Code != tc.wantCode {
				t.Errorf("ExitError.Code = %d, want %d", ee.Code, tc.wantCode)
			}
			if !strings.Contains(out.String(), tc.wantOut) {
				t.Errorf("stdout does not contain %q:\n%s", tc.wantOut, out.String())
			}
		})
	}
}

// fuzzRegressCasesCore は出力先を持たない関数(FNPws 等)の打ち切り(eeslismExitMsg)と、
// グループ A〜C の後の探索(tests/fuzz/run_fuzz.sh)で見つかったものの回帰ケース。
var fuzzRegressCasesCore = []fuzzRegressCase{
	{
		// 吹出し温度の設定値が絶対零度: FNPws の Tabs=0 のゼロ割警告。
		// 以前は fmt.Printf で os.Stdout に直接出ていた(EntryOptions.Stdout を素通り)。
		name:     "FNPws_absolute_zero",
		seed:     "rmac.txt",
		replace:  [][2]string{{"000-(15.0)-2400", "000-(-273.15)-2400"}},
		wantCode: 1,
		wantOut:  "xxxx ゼロ割が発生しています Tabs=0.000000\n",
		cNote:    "C は同じ警告を printf で繰り返し出して続行(終了コード 0)",
	},
	{
		// 候補窓が2つ(切替)なのに窓切替スケジュールが無い: 旧 Go は
		// Windowschdlr|blrmschd.go:54 で isw[0] の範囲外参照。
		name:     "Windowschdlr_no_switch_schedule",
		seed:     "room_schedule.txt",
		replace:  [][2]string{{"-W SouthWindow 4.5 ;", "-W SouthWindow SouthWindow 4.5 ;"}},
		wantCode: 1,
		wantOut:  "xxx <Windowschdlr> xxx Room=TestRoom",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 集熱面 <C> の後ろに層が無い壁(`;` で層の並びが切れる): 旧 Go は
		// RMcf|blroom.go:79 で UX[mp] (mp=-1) の範囲外参照。
		name: "RMcf_collector_layer_at_end",
		seed: "omvav.txt",
		replace: [][2]string{{"-R:SolarRoof FPS-100 <C> GPB-12",
			"-R:SolarRoof FPS-100 <C> ; GPB-12"}},
		wantCode: 1,
		// `;` の後ろの `GPB-12 type=A1 tra=...` が部位コードの無い壁体 GPB-12 になり、
		// tra= があるのに <P> が無いので、その壁体で入力エラーになる(SolarRoof の層構成の誤りは
		// Building の検査 walls[SolarRoof].layers[0] invalid が見つける)。
		wantOut: "xxx <Walldata> xxx GPB-12 建築一体型空気集熱の空気流通層<P>が未定義です",
		cNote:   "C は double free で abort(終了コード 134)",
	},
	{
		// SYSCMP で `-type` を2つ書き、室の種別 ROOM になった: 旧 Go は
		// Elmalloc|eesyselmalc_s.go:85 で室の実体(nil)を *ROOM に型変換して panic。
		name:     "Compodata_type_ROOM",
		seed:     "rmac.txt",
		replace:  [][2]string{{"RoomAC -type RMAC -V", "RoomAC -type RMAC ROOM -V"}},
		wantCode: 1,
		wantOut:  "xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: 種類 \"ROOM\" の -V/-S は表せません\n",
		cNote:    "C は同じ Eprint のあとセグメンテーション違反(終了コード 139)",
	},
	{
		// CONTL の `%s` 行が `;` 無しで入力の終端に達した: 旧 Go は `%s` 行を黙って
		// 切り出して計算を最後まで行っていた(panic ではないが C との挙動差。
		// 窓高さ 2147483648 と組み合わさると Monte Carlo の形態係数計算が長くハングに見えた)。
		name:     "eespre_schedule_line_without_semicolon",
		seed:     "tree_polygon.txt",
		replace:  [][2]string{{"%s -s StopSchedule 0-(-)-0 ;\n*\n*\n", "%s -s "}},
		wantCode: 1,
		wantOut:  "xxx <eespre> xxx %s -s: %s の行が ; で終わっていません(行の最後に ; を書いてください)\n",
		cNote:    "C は `;` を探して EOF まで読み、セグメンテーション違反(終了コード 139)",
	},
	{
		// 蓄熱槽の水側の出入口だけの経路を空気系(-f A)にした: 旧 Go は
		// pflowstrct|eepathlib_s.go:471 で要素の無い末端経路の Pelm[0] を参照。
		name:     "pflowstrct_empty_branch",
		seed:     "stank_coil.txt",
		replace:  [][2]string{{"DischargePath -sys B -f W", "DischargePath -sys B -f A"}},
		wantCode: 1,
		wantOut:  "xxx <pflowstrct> xxx Path=DischargePath.x 経路に要素がありません\n",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	// 以下の reach_* は、入力エラーの検査を手前に足したことで、ファジングで見つかった壊れた入力
	// (グループ A〜C の括弧内のケース)が手前の検査で止まるようになり、元の打ち切り箇所に
	// 届かなくなったものの代わり。手前の検査に掛からないよう誤りを1つだけ入れて、元の
	// 打ち切り箇所(C版が落ちる・未定義動作になる箇所)に届くことを確かめる。
	{
		// OMVAV の制御対象(集熱屋根)を CONTL の LOAD で結んでいない: 計算中の OMflowcalc で集熱屋根が解決できない(022_OMflowcalc の到達先)。
		name:     "reach_OMflowcalc_no_load_panel",
		seed:     "omvav.txt",
		replace:  [][2]string{{"\tLOAD -e OMController SolarPanel_Tout=55 ;\n", ""}},
		wantCode: 1,
		wantOut:  "xxx <OMflowcalc> xxx Name=OMController",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 条件式に集熱屋根(放射パネル)の無い内部変数 _Tout を書いた: rdpnlvptr が名前を解決できない(022_OMflowcalc の到達先)。
		name:     "reach_rdpnlvptr_unknown_key",
		seed:     "omvav.txt",
		replace:  [][2]string{{"\tSolarPath=SolarSchedule ;\n", "\tSolarPath=SolarSchedule ;\n\tif (SolarPanel_Tout > 30.0) SolarPath=OFF ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <ctifdecode> xxx SolarPanel_Tout > 30.0: 条件式の左辺 SolarPanel_Tout の名前が解決できません",
		cNote:    "C は <kynameptr>・<ctlvptr> の警告を出して続行(終了コード 0)",
	},
	{
		// ボイラーの定格能力 Qo= が数値・スケジュール名・内部変数名のどれでもない(004_Boicfv・034_Roomene の到達先)。
		name:     "reach_Boicaint_Qo_unresolved",
		seed:     "boiler.txt",
		replace:  [][2]string{{"BOI testboi Qo=3200 ;", "BOI testboi Qo=NoSuchSchedule ;"}},
		wantCode: 1,
		wantOut:  "xxx <Boicaint> xxx BOI testboi Qo=NoSuchSchedule",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 冷温水コイルのカタログに温度効率 et= も KA= も無い(019_Hcccfv の到達先)。
		name:     "reach_Hcccfv_no_et_nor_KA",
		seed:     "heat_pump.txt",
		replace:  [][2]string{{"HCC testhcc et=0.7 ;", "HCC testhcc eh=0.6 ;"}},
		wantCode: 1,
		wantOut:  "xxx <Hcccfv> xxx Name=HeatingCoil et/KA が不正です",
		cNote:    "C は `Hcc HeatingCoil  Undefined Character et or KA` を出して効率未定義のまま計算し、<matinv> の警告のあと終了コード 15",
	},
	{
		// ヒートポンプの圧縮機の種類 c= が reflist.efl に無い(028_Refaint の到達先)。
		name:     "reach_Refaint_unknown_compressor",
		seed:     "heat_pump.txt",
		replace:  [][2]string{{"c=R m=H", "c=Z m=H"}},
		wantCode: 1,
		wantOut:  "xxx <Refaint> xxx Name=HeatPump",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// ヒートポンプの代入できない内部変数(chmode 以外)に代入した: refaswptr が名前を解決できない(019_Hcccfv の到達先)。
		name:     "reach_refaswptr_unknown_key",
		seed:     "heat_pump.txt",
		replace:  [][2]string{{"\tLOAD -e HeatPump", "\tHeatPump_chmodx=HEAT ;\n\tLOAD -e HeatPump"}},
		wantCode: 1,
		wantOut:  "xxx <Contrldata> xxx  HeatPump_chmodx = HEAT: 設定式の名前が解決できません",
		cNote:    "C は同じ警告を出して代入を捨てて続行(終了コード 0)",
	},
	{
		// 電気蓄熱暖房器の設置室 -room が ROOM に無い(047_Stheatcfv の到達先)。
		name:     "reach_Stheatcfv_room_unresolved",
		seed:     "stheat.txt",
		replace:  [][2]string{{"-room TestRoom", "-room NoRoom"}},
		wantCode: 1,
		wantOut:  "xxx <Stheatcfv> xxx Name=StorageHeater -env/-room が不正です",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 蓄熱槽の槽分割数が N=0(149_pelmco の到達先)。
		name:     "reach_Stankmemloc_zero_divisions",
		seed:     "stank_coil.txt",
		replace:  [][2]string{{"-S N=5", "-S N=0"}},
		wantCode: 1,
		wantOut:  "xxx <Stankmemloc> xxx Name=Tank N=0",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 室に給気の入口(-Nin 1)があるのに、どの経路もその室に入らない(035_Roomvar の到達先)。
		name:     "reach_Roomelm_supply_inlet_unconnected",
		seed:     "stheat.txt",
		replace:  [][2]string{{"> (0.05) StorageHeater TestRoom >", "> (0.05) StorageHeater >"}},
		wantCode: 1,
		wantOut:  "xxx <Roomelm> xxx Room=TestRoom 給気の入口 1 が経路(SYSPTH)に接続されていません",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 要素名(i=)のある集熱屋根(放射パネル)がどの経路にも無い(036_Roomvar の到達先)。
		name:     "reach_Roomelm_panel_unconnected",
		seed:     "omvav.txt",
		replace:  [][2]string{{"> _OA SolarPanel OMController SupplyFan TestRoom >", "> _OA OMController SupplyFan TestRoom >"}},
		wantCode: 1,
		wantOut:  "xxx <Roomelm> xxx SolarPanel 放射パネルが経路(SYSPTH)に接続されていません",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// SYSPTH の末端経路に SYSCMP・ROOM に無い要素名(064_buildPath の到達先)。
		name:     "reach_Pathdata_unknown_element",
		seed:     "boiler.txt",
		replace:  [][2]string{{"> (0.05) Boiler >", "> (0.05) Boiler NoSuchElem >"}},
		wantCode: 1,
		wantOut:  "xxx Pathdata xxx NoSuchElem",
		cNote:    "C は同じ Errprint を出してその要素を捨てて続行(終了コード 0)",
	},
	{
		// 要素を1つも持たない末端経路 `> (0.05) >`(065_buildPath・150_pflowstrct の到達先)。
		name:     "reach_Pathdata_empty_branch",
		seed:     "boiler.txt",
		replace:  [][2]string{{"> (0.05) Boiler >", "> (0.05) >"}},
		wantCode: 1,
		wantOut:  "xxx Pathdata xxx HeatingPath",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 末端経路(> … >)を1つも持たない経路(031_Roomelm・032_Roomelm・026_Pathprint の到達先)。
		name:     "reach_Pathdata_no_branch",
		seed:     "boiler.txt",
		replace:  [][2]string{{"\t\t> (0.05) Boiler > ;", "\t\t;"}},
		wantCode: 1,
		wantOut:  "xxx Pathdata xxx HeatingPath",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 窓の sw= に SCHTB に無い切替スケジュール名(069_buildRoom の到達先)。
		name:     "reach_idscw_unknown_window_switch",
		seed:     "window_switch.txt",
		replace:  [][2]string{{"sw=WSW 6.0", "sw=NoSuchSW 6.0"}},
		wantCode: 1,
		wantOut:  "xxx <idscw> xxx xxxxx Roomdata xxxxx : sw=NoSuchSW",
		cNote:    "C は同じ警告を出して続行(終了コード 0。窓変更で範囲外を参照しうる)",
	},
	{
		// 部位の面積 A= が数値でない(121_parseRoom の到達先)。
		name:     "reach_Roomdata_area_not_number",
		seed:     "room_schedule.txt",
		replace:  [][2]string{{"north: -E 20.0 ;", "north: -E A=abc ;"}},
		wantCode: 1,
		wantOut:  "xxx <Roomdata> xxx Room=TestRoom s=A=abc",
		cNote:    "C は面積 0 のまま計算し、<matinv> の警告のあと終了コード 15",
	},
	{
		// 天井の隣室温度係数 c= が数値でない(122_parseRoom の到達先)。
		name:     "reach_Roomdata_next_room_coef_not_number",
		seed:     "room_schedule.txt",
		replace:  [][2]string{{"\t\tearth: -F 40.0 ;\n", "\t\tearth: -F 40.0 ;\n\t\t(TestRoom): -c 10.0 c=abc ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Roomdata> xxx Room=TestRoom s=c=abc",
		cNote:    "C は atof で 0 にして続行(終了コード 0)",
	},
	{
		// VENT の室の行に `=` の無い語(134_parseVent の到達先)。
		name:     "reach_Ventedata_token_without_eq",
		seed:     "room_schedule.txt",
		replace:  [][2]string{{"Vent=(0.03,VentSchedule) ;", "Vent=(0.03,VentSchedule) Inf ;"}},
		wantCode: 1,
		wantOut:  "xxx <Ventedata> xxx Room=TestRoom  Inf",
		cNote:    "C は strchr の NULL を参照してセグメンテーション違反(終了コード 139)",
	},
	{
		// RESI に ROOM に無い室名(067_buildResi の到達先)。
		name:     "reach_buildResi_unknown_room",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"\tLD\t\tH=(1,LDResi,3) ;", "\tNoRoom\t\tH=(1,LDResi,3) ;"}},
		wantCode: 1,
		wantOut:  "RESI を Building で表せません: 室 \"NoRoom\" が ROOM にありません",
		cNote:    "C は黙って続行(終了コード 0)",
	},
	{
		// 蓄熱槽の内蔵熱交換器の d= に管長が無い(`d=<管径>_<管長>` の `_` が無い)(041_Stankmemloc ほか の到達先)。
		name:     "reach_Stank_hx_diameter_without_length",
		seed:     "stank_coil.txt",
		replace:  [][2]string{{"C:1_d=0.025_3.5", "C:1_d=0.025"}},
		wantCode: 1,
		wantOut:  "内蔵熱交換器 \"C:1_d=0.025\" を表せません",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
}

func TestEntry_FuzzRegressCore(t *testing.T) {
	runFuzzRegressCases(t, fuzzRegressCasesCore)
}
