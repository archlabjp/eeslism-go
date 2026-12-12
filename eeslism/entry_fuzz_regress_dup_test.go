package eeslism

import "testing"

// ファジングで見つかった、SYSCMP に同じ名前のシステム要素を2つ書いた入力の回帰テスト。
// 仕組みは entry_fuzz_regress_test.go を参照。
//
// C版 Compodata は名前の重複を検査せず、名前で要素を探す箇所(SYSPTH の経路は先頭、
// CONTL の LOAD -e の負荷監視の結線など)で指す要素が食い違ったまま計算を続ける。
// ボイラ・VAV・全熱交換器・蓄熱槽・弁・カロリーメータ・冷凍機などでは NULL を参照して落ちる。
// Go 版は buildCompo(compoDupCheck)で入力エラーとして停止する(終了コード 1)。
var fuzzRegressCasesDup = []fuzzRegressCase{
	{
		// 旧 Go は Boiene|mcboiler.go:338 で Emonitr(nil)を参照して panic。
		// LOAD -e Boiler の負荷監視が2つ目のボイラ(経路に無い)に張られ、
		// 負荷を持つ1つ目のボイラの Emonitr が nil のまま残っていた。
		name: "Compodata_duplicate_boiler",
		seed: "radiant_floor.txt",
		replace: [][2]string{
			{"\tBoiler -c floorboiler ;\n", "\tBoiler -c floorboiler ;\n\tBoiler -c floorboiler ;\n"},
			{"Boiler_Tout=45", "Boiler_Tout=-0"},
		},
		wantCode: 1,
		wantOut:  "xxx <Compodata> xxx Name=Boiler 同じ名前のシステム要素が既に定義されています\n",
		cNote:    "C は Boiene でセグメンテーション違反(終了コード 139)",
	},
	{
		name:     "Compodata_duplicate_vav",
		seed:     "vav.txt",
		replace:  [][2]string{{"\tVAVUnit -c vavcat ;\n", "\tVAVUnit -c vavcat ;\n\tVAVUnit -c vavcat ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Compodata> xxx Name=VAVUnit 同じ名前のシステム要素が既に定義されています\n",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		name:     "Compodata_duplicate_thex",
		seed:     "thex.txt",
		replace:  [][2]string{{"\tHeatExchanger -c testhex ;\n", "\tHeatExchanger -c testhex ;\n\tHeatExchanger -c testhex ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Compodata> xxx Name=HeatExchanger 同じ名前のシステム要素が既に定義されています\n",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 室名と同じ名前の SYSCMP 要素は組込みの室要素への追記(C版どおり)なので、
		// 重複定義として扱わない(thex.txt の `TestRoom -Nin 1 ;` が通ることの確認を兼ねる)。
		// 三方弁の対の名前が既存の要素と重複する場合は停止する。
		name:     "Compodata_duplicate_pair_valve",
		seed:     "thex.txt",
		replace:  [][2]string{{"\tHeatExchanger -c testhex ;\n", "\tHeatExchanger -c testhex ;\n\t(ValvA SupplyFan) -type VT ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Compodata> xxx Name=SupplyFan 同じ名前のシステム要素が既に定義されています\n",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
}

func TestEntry_FuzzRegressDup(t *testing.T) {
	runFuzzRegressCases(t, fuzzRegressCasesDup)
}
