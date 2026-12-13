package eeslism

import "testing"

// 入力の読み込み・Building.Validate では止まらず、計算の準備(経路の結線・日影の座標)で
// panic していた入力の回帰テスト。仕組みは entry_fuzz_regress_test.go を参照。
//
// どちらも Building.Validate では検出しない(lift・Validate とも通る)ため、
// TestBuilding_ValidateFuzzRegressExpr のような Building 段階の検査は持たない。
var fuzzRegressCasesCalc = []fuzzRegressCase{
	{
		// 温調弁の対がある経路で、合流点 MixPoint を経路の最後の要素にした(後ろに分岐点などが無い)。
		// 旧 Go は Valvinit|mcvalv.go:67 で、出口が経路に続かない MixPoint の Elouts[0].Lpath(nil)を
		// 参照して panic(終了コード 2)。最後の経路を `> (0.015) MixPoint BranchPt >` にすれば正常終了する。
		name: "Valvinit_mixpoint_at_path_end",
		seed: "boiler.txt",
		replace: [][2]string{{
			"\nEQPCAT\n\tBOI testboi Qo=3200 ;\n*\n\nSYSCMP\n\tBoiler -c testboi ;\n*\n\nSYSPTH\n\tHeatingPath -sys A -f W\n\t\t> (0.05) Boiler > ;\n*\n\nCONTL\n\tHeatingPath=HeatingSchedule ;\n\n\tLOAD -e Boiler Boiler_Tout=45 ;\n\n\t%s -s HeatingSchedule 600-(-)-2200 ;\n*\n",
			"\nEQPCAT\n\tBOI testboi Qo=3200 ;\n*\n\nSYSCMP\n\tBoiler -c testboi ;\n\t(HotValv ColdValv) -type VT ;\n\tMixPoint -type C -Nin 2 ;\n\tCW_Hot -type FLI -V t=Twsup * ;\n\tCW_Cold -type FLI -V t=Twsup * ;\n*\n\nSYSPTH\n\tDHWPath -sys D -f W\n\t\t> CW_Hot Boiler HotValv MixPoint >\n\t\t> CW_Cold ColdValv MixPoint >\n\t\t> (0.015) MixPoint > ;\n*\n\nCONTL\n\tDHWPath=ON ;\n\tTVALV HotValv -init 0.5 -Tout 40 ;\n\tLOAD:H Boiler_Tout=60 ;\n*\n",
		}},
		wantCode: 1,
		wantOut:  "xxx <Valvinit> xxx Name=HotValv 経路の最後の要素 MixPoint の下流に経路がありません\n",
		cNote:    "C は Valvinit で NULL の lpath を参照してセグメンテーション違反(終了コード 139)。メッセージは無い",
	},
	{
		// 外形面(COORDNT の BDP)がある入力で、POLYGON の OBS に頂点が2つの多角形を書いた。
		// 旧 Go は LP_COORDNT|COORDNT.go:1629 で法線計算(HOUSEN2)の P[2] が範囲外になり panic(終了コード 2)。
		name: "LP_COORDNT_obs_polygon_two_vertices",
		seed: "tree_polygon.txt",
		replace: [][2]string{{
			"\tRMP SouthWin1 TestRoom -xyb 0.2 0.6 -WH 3.0 1.8 -ref 0.3 ;\n\t*\n*\n",
			"\tRMP SouthWin1 TestRoom -xyb 0.2 0.6 -WH 3.0 1.8 -ref 0.3 ;\n\t*\n*\n\nPOLYGON\n\tOBS 2 ShadeWall shade1\n\t\t-xyz 0.0 16.0 0.0  8.0 16.0 0.0\n\t\t-ref 0.3 -refg 0.2 -grpx 1.5 -rgb 0.7 0.7 0.7 ;\n*\n",
		}},
		wantCode: 1,
		wantOut:  "error--**COORDNT-lp OBS ShadeWall 多角形の頂点が3つ未満です N=2\nPress Hit Return Key .......\n",
		cNote:    "C は頂点配列の外を読む未定義動作。この入力ではゴミ値のまま計算を続けて終了コード 0(頂点0個なら INOROUT の error inorout で終了コード 1)",
	},
	{
		// 同上で頂点が0個(`OBS 0 ... -xyz` の後ろが空)。旧 Go は P[0] が範囲外で panic。
		name: "LP_COORDNT_obs_polygon_no_vertex",
		seed: "tree_polygon.txt",
		replace: [][2]string{{
			"\tRMP SouthWin1 TestRoom -xyb 0.2 0.6 -WH 3.0 1.8 -ref 0.3 ;\n\t*\n*\n",
			"\tRMP SouthWin1 TestRoom -xyb 0.2 0.6 -WH 3.0 1.8 -ref 0.3 ;\n\t*\n*\n\nPOLYGON\n\tOBS 0 ShadeWall shade1\n\t\t-xyz\n\t\t-ref 0.3 -refg 0.2 -grpx 1.5 -rgb 0.7 0.7 0.7 ;\n*\n",
		}},
		wantCode: 1,
		wantOut:  "error--**COORDNT-lp OBS ShadeWall 多角形の頂点が3つ未満です N=0\nPress Hit Return Key .......\n",
		cNote:    "C は INOROUT で `error inorout` と NaN の座標を出して終了コード 1",
	},
}

func TestEntry_FuzzRegressCalc(t *testing.T) {
	runFuzzRegressCases(t, fuzzRegressCasesCalc)
}
