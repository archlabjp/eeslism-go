package eeslism

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

// SYSPTH まわりの入力エラーのメッセージを確かめる回帰テスト。
//
//   - 機器の出入口がどの経路にもつながっていない(pathConnectCheck)。以前は計算に入ってから
//     spcheatWarn の「内部エラー」で止まっていた。C版で正しく動く形(片側だけ使う HCLDW など)は
//     止めないことも確かめる。
//   - 流入境界 FLI の置き方の誤りの案内(pelmHint)。
//   - 流量名・CONTL の名前が解決できないとき、`<kynameptr>` などの行が本来のメッセージの前に
//     重ねて出ないこと。

const (
	covThex      = covTD + "L2_equipment/thex/thex_test.txt"
	covStheatEnv = covTD + "L2_equipment/stheat/stheat_env_test.txt"
	covStank     = covTD + "L2_equipment/storage_tank/storage_tank_test.txt"
	covDesi      = covTD + "L2_equipment/desiccant/desiccant_test.txt"
	covHcldw     = covTD + "L2_equipment/hcldw_boiler/hcldw_boiler_test.txt"
	covBoilerHt  = covTD + "L2_equipment/boiler_heating/boiler_heating.txt"
)

const pathNotConnected = "の出入口が SYSPTH のどの経路にもつながっていません"

// 機器の出入口がどの経路にもつながっていない入力は、経路を読んだ段階で止まる。
// どの機器のどの出入口かがメッセージで分かること、spcheat の内部エラーに届かないことを確かめる。
func TestEntry_PathConnectStops(t *testing.T) {
	cases := []covCase{
		covEC("THEX_exhaust_side_unconnected", covThex,
			covR1("> (0.05) TestRoom HeatExchanger[E] ExhaustFan > ;", "> (0.05) TestRoom ExhaustFan > ;"),
			"xxx <Pathdata> xxx THEX HeatExchanger の 排気側 [E] "+pathNotConnected, "C は NULL を参照して落ちる"),
		covEC("THEX_supply_side_unconnected", covThex,
			covR1("> (0.05) _OA HeatExchanger[O] SupplyFan TestRoom > ;", "> (0.05) _OA SupplyFan TestRoom > ;"),
			"xxx <Pathdata> xxx THEX HeatExchanger の 給気側 [O] "+pathNotConnected, "C は NULL を参照して落ちる"),
		covEC("THEX_not_on_any_path", covThex,
			covR1("\tHeatExchanger -c", "\tHeatExchangerX -c testhex ;\n\tHeatExchanger -c"),
			"xxx <Pathdata> xxx THEX HeatExchangerX の 排気側 [E]・給気側 [O] "+pathNotConnected, "C は NULL を参照して落ちる"),
		covEC("HCC_water_side_unconnected", covVWV,
			covR1("> (0.01) Boiler VWVUnit HeatingCoil > ;", "> (0.01) Boiler VWVUnit > ;"),
			"xxx <Pathdata> xxx HCC HeatingCoil の 水側 "+pathNotConnected+"(片側だけでは計算できません。両側をそれぞれの経路に置いてください)",
			"C は spcheat の警告(比熱 -9999)のあと、連立方程式が解けずに止まる"),
		covEC("HCC_air_side_unconnected", covVWV,
			covR1("> (0.05) _OA HeatingCoil SupplyFan TestRoom > ;", "> (0.05) _OA SupplyFan TestRoom > ;"),
			"xxx <Pathdata> xxx HCC HeatingCoil の 空気側 "+pathNotConnected, "C は spcheat の警告のあと、連立方程式が解けずに止まる"),
		covEC("HEX_hot_side_unconnected", covHex,
			covR1("Boiler HeatExchanger[H] HotOutPipe", "Boiler HotOutPipe"),
			"xxx <Pathdata> xxx HEX HeatExchanger の 高温側 [H] "+pathNotConnected, "C は spcheat の警告(比熱 -9999)を出して続ける"),
		covEC("STHEAT_not_on_any_path", covStheatEnv,
			covR1("> (0.05) StorageHeater Fan TestRoom > ;", "> (0.05) _OA Fan TestRoom > ;"),
			"xxx <Pathdata> xxx STHEAT StorageHeater "+pathNotConnected, "C は spcheat の警告(比熱 -9999)を出して続ける"),
		covEC("DESICCANT_not_on_any_path", covDesi,
			covR1("\tDesiccant -c desicat -room TestRoom ;", "\tDesiccant -c desicat -room TestRoom ;\n\tDesiccantX -c desicat -room TestRoom ;"),
			"xxx <Pathdata> xxx DESICCANT DesiccantX "+pathNotConnected, "C は spcheat の警告(比熱 -9999)を出して続ける"),
		covEC("STANK_port_unconnected", covStank,
			covR1("\tDischargePath -sys B -f W\n\t\t> (0.05) Tank[D] > ;\n", ""),
			"xxx <Pathdata> xxx STANK Tank の [D] "+pathNotConnected, "C は NULL を参照して落ちる"),
		covEC("EVPCOOLING_wet_side_unconnected", covEvac,
			covR1("TestRoom EvapCooler[W] WetFan", "TestRoom WetFan"),
			"xxx <Pathdata> xxx EVPCOOLING EvapCooler の Wet 側 [W] "+pathNotConnected+"(Dry 側 [D] だけでは計算できません)",
			"C は Evaccfv の連立方程式が解けずに止まる(終了コード 15)"),
	}
	runCovCases(t, cases)
	for _, tc := range cases {
		t.Run(tc.name+"/no_spcheat", func(t *testing.T) {
			out := runPathCase(t, tc.inputErrorCase)
			if strings.Contains(out, "<spcheat>") {
				t.Errorf("spcheat の内部エラーに届いている:\n%s", out)
			}
		})
	}
}

// 片側だけを使う形、どの経路にも置かない形のうち、C版で正しく動く(C版と出力がバイト一致する)
// ものは止めない。
func TestEntry_PathConnectAccepts(t *testing.T) {
	cases := []inputErrorCase{
		{name: "HCLDW_air_side_only", src: covHcldw, replace: covR1("> (0.2) Boiler Coil > ;", "> (0.2) Boiler > ;")},
		{name: "HCLDW_water_side_only", src: covHcldw, replace: covR1("> (0.3) Coil TestRoom > ;", "> (0.3) TestRoom > ;")},
		{name: "EVPCOOLING_wet_side_only", src: covEvac, replace: covR1("_OA EvapCooler[D] DryFan", "_OA DryFan")},
		{name: "HCC_not_on_any_path", src: covVWV, replace: covR1("\tVWVUnit -c vwvcat", "\tHeatingCoilX -c testhcc ;\n\tVWVUnit -c vwvcat")},
		{name: "HEX_not_on_any_path", src: covHex, replace: covR1("\tHeatExchanger -c hexcat ;", "\tHeatExchanger -c hexcat ;\n\tHeatExchangerX -c hexcat ;")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			err := EntryContext(context.Background(), "fuzz.txt", ".", EntryOptions{
				Stdout:    &out,
				InputFS:   fstest.MapFS{"fuzz.txt": {Data: []byte(inputErrorInput(t, tc))}},
				CatalogFS: inputErrorCatalog(t, tc),
				Output:    NewMemOutput(),
			})
			if err != nil {
				t.Fatalf("Entry error = %v\nstdout:\n%s", err, out.String())
			}
			if strings.Contains(out.String(), "<spcheat>") || strings.Contains(out.String(), pathNotConnected) {
				t.Errorf("止めない形なのにメッセージが出ている:\n%s", out.String())
			}
		})
	}
}

// runPathCase はケースを Entry に与えて標準出力を返す(エラーの種類は runCovCases が確かめる)。
func runPathCase(t *testing.T, tc inputErrorCase) string {
	t.Helper()
	var out strings.Builder
	_ = EntryContext(context.Background(), "fuzz.txt", ".", EntryOptions{
		Stdout:    &out,
		InputFS:   fstest.MapFS{"fuzz.txt": {Data: []byte(inputErrorInput(t, tc))}},
		CatalogFS: inputErrorCatalog(t, tc),
		Output:    NewMemOutput(),
	})
	return out.String()
}

// pelmHint は流入境界 FLI の誤りを、流体の違いと置き場所の違いで言い分ける。
func TestPelmHint(t *testing.T) {
	flin := func(name string, ids ...ELIOType) *COMPNT {
		c := &COMPNT{Name: name, Eqptype: FLIN_TYPE}
		for _, id := range ids {
			c.Elouts = append(c.Elouts, &ELOUT{Id: id})
		}
		return c
	}
	oa := flin("_OA", ELIO_t, ELIO_x)
	cw := flin("_CW", ELIO_W)
	tin := flin("Tin", ELIO_W) // 利用者の `-V t=...` だけの FLI
	cases := []struct {
		name  string
		cmp   *COMPNT
		id    ELIOType
		pflow FliudType
		decl  FliudType
		in    bool
		want  string
	}{
		{"air FLI at head of water path", oa, 0, WATER_FLD, WATER_FLD, false,
			"(流入境界 _OA は空気(-f A)の流入境界なので、水(-f W)の経路には置けません)"},
		{"air FLI at tail of water path", oa, 0, WATER_FLD, WATER_FLD, true,
			"(流入境界 _OA は空気(-f A)の流入境界なので、水(-f W)の経路には置けません。また、流入境界は経路の先頭にしか置けません)"},
		{"water FLI on air path", cw, 0, AIRa_FLD, AIR_FLD, false,
			"(流入境界 _CW は水(-f W)の流入境界なので、空気(-f A)の経路には置けません)"},
		{"water FLI on humidity path", cw, 0, AIRx_FLD, AIR_FLD, false,
			"(流入境界 _CW は水(-f W)の流入境界なので、空気(-f A)の経路には置けません)"},
		{"city water on air temperature path", cw, 0, AIRa_FLD, AIRa_FLD, false,
			"(流入境界 _CW は水(-f W)の流入境界なので、温度だけの空気(-f a)の経路には置けません)"},
		{"temperature-only FLI on air path", tin, 0, AIRa_FLD, AIR_FLD, false,
			"(流入境界 Tin は水(-f W)か温度だけの空気(-f a)の流入境界なので、空気(-f A)の経路には置けません)"},
		{"temperature-only FLI in the middle of air temperature path", tin, 0, AIRa_FLD, AIRa_FLD, true,
			"(流入境界 FLI は経路の先頭にしか置けません)"},
		{"air FLI in the middle of air path", oa, 0, AIRa_FLD, AIR_FLD, true,
			"(流入境界 FLI は経路の先頭にしか置けません)"},
		{"FLI without outlets", flin("Bad"), 0, WATER_FLD, WATER_FLD, true,
			"(流入境界 FLI は経路の先頭にしか置けません)"},
		{"port id", &COMPNT{Name: "HX", Eqptype: HEXCHANGR_TYPE}, 'Z', WATER_FLD, WATER_FLD, false,
			"(識別記号 [Z] を確かめてください)"},
		{"no port id", &COMPNT{Name: "Fan", Eqptype: PUMP_TYPE}, ELIO_SPACE, WATER_FLD, WATER_FLD, true,
			"(経路の流体 -f と機器の種類が合っているか確かめてください)"},
		{"zero port id", &COMPNT{Name: "Fan", Eqptype: PUMP_TYPE}, 0, WATER_FLD, WATER_FLD, false,
			"(経路の流体 -f と機器の種類が合っているか確かめてください)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := pelmHint(c.cmp, c.id, c.pflow, c.decl, c.in); got != c.want {
				t.Errorf("pelmHint = %q, want %q", got, c.want)
			}
		})
	}
	if got := pathFluidName('Q'); got != "流体 Q " {
		t.Errorf("pathFluidName('Q') = %q", got)
	}
}

// 流入境界の置き方の誤りを入力全体で確かめる(pelmco・pelmci の両方)。
func TestEntry_FLIPlacementHint(t *testing.T) {
	runCovCases(t, []covCase{
		covEC("OA_at_head_of_water_path", covVWV,
			covR1("> (0.01) Boiler VWVUnit HeatingCoil >", "> (0.01) _OA Boiler VWVUnit HeatingCoil >"),
			"xxx Pathdata <pelmco> xxx _OA: 経路の流体に合う _OA の出口がありません(流入境界 _OA は空気(-f A)の流入境界なので、水(-f W)の経路には置けません)",
			"C は警告を出して出口の無いまま続行する"),
		covEC("OA_at_tail_of_water_path", covVWV,
			covR1("> (0.01) Boiler VWVUnit HeatingCoil >", "> (0.01) Boiler VWVUnit HeatingCoil _OA >"),
			"xxx Pathdata <pelmci> xxx _OA: 経路の流体に合う _OA の入口がありません(流入境界 _OA は空気(-f A)の流入境界なので、水(-f W)の経路には置けません。また、流入境界は経路の先頭にしか置けません)",
			"C は警告を出して入口・出口の無いまま続行する"),
		covEC("OA_in_middle_of_air_path", covVWV,
			covR1("> (0.05) _OA HeatingCoil SupplyFan TestRoom >", "> (0.05) _OA HeatingCoil _OA SupplyFan TestRoom >"),
			"xxx Pathdata <pelmci> xxx _OA: 経路の流体に合う _OA の入口がありません(流入境界 FLI は経路の先頭にしか置けません)",
			"C は警告を出して入口の無いまま続行する"),
	})
}

// 名前が解決できないとき、`<kynameptr>`・`<ctlvptr>`・`<ctlrgtptr>`・envptr の行を本来の
// メッセージの前に重ねて出さない。どの名前が悪いかは本来のメッセージに入っている。
func TestEntry_UnresolvedNameSingleMessage(t *testing.T) {
	cases := []covCase{
		covEC("SYSPTH_flow_name", covBoilerHt, covR1("> (0.05) Boiler", "> (NoSuchFlow) Boiler"),
			"xxx <Pathdata> xxx 流量 (NoSuchFlow) / [NoSuchFlow]: 数値でも、設定値スケジュール・変数の名前でもありません", ""),
		covEC("CONTL_set_rhs", covBoilerHt, covR1("LOAD -e Boiler Boiler_Tout=45 ;", "LOAD -e Boiler Boiler_Tout=NoSuchVar ;"),
			"xxx <Contrldata> xxx  Boiler_Tout = NoSuchVar: 設定式の名前が解決できません(右辺 NoSuchVar)", ""),
		covEC("CONTL_switch_rhs", covBoilerHt, covR1("HeatingPath=HeatingSchedule ;", "HeatingPath=NoSuchSw ;"),
			"xxx <Contrldata> xxx  HeatingPath = NoSuchSw: 設定式の名前が解決できません(右辺 NoSuchSw)", ""),
		covEC("CONTL_set_lhs", covBoilerHt, covR1("HeatingPath=HeatingSchedule ;", "NoSuchPath=HeatingSchedule ;"),
			"xxx <Contrldata> xxx  NoSuchPath = HeatingSchedule: 設定式の名前が解決できません(左辺 NoSuchPath)", ""),
		covEC("CONTL_set_rhs_bad_number", covBoilerHt, covR1("LOAD -e Boiler Boiler_Tout=45 ;", "LOAD -e Boiler Boiler_Tout=4.5.1 ;"),
			"xxx <Contrldata> xxx  Boiler_Tout = 4.5.1: 設定式の名前が解決できません(右辺 4.5.1)", ""),
		covEC("CONTL_if_rhs", covBoilerHt, covR1("HeatingPath=HeatingSchedule ;", "if ( Ta > NoSuchVar ) HeatingPath=HeatingSchedule ;"),
			"xxx <ctifdecode> xxx Ta > NoSuchVar: 条件式の右辺 NoSuchVar が解決できません", ""),
		covEC("CONTL_if_lhs", covBoilerHt, covR1("HeatingPath=HeatingSchedule ;", "if ( NoSuchVar > 10 ) HeatingPath=HeatingSchedule ;"),
			"xxx <ctifdecode> xxx NoSuchVar > 10: 条件式の左辺 NoSuchVar の名前が解決できません", ""),
	}
	runCovCases(t, cases)
	for _, tc := range cases {
		t.Run(tc.name+"/single", func(t *testing.T) {
			out := runPathCase(t, tc.inputErrorCase)
			for _, extra := range []string{"<kynameptr>", "<ctlvptr>", "<ctlrgtptr>", "<*envptr>", "xxxx  "} {
				if strings.Contains(out, extra) {
					t.Errorf("%s の行が重ねて出ている:\n%s", extra, out)
				}
			}
		})
	}
}
