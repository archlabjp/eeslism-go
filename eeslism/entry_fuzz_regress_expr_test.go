package eeslism

import (
	"errors"
	"testing"
)

// 値・式の欄に書いた未定義の名前(内部変数名として解決できない名前)で、テキスト経路が
// panic していたものの回帰テスト。仕組みは entry_fuzz_regress_test.go を参照。
//
// どちらも envptr が C版と同じ "xxxx  <名前>" を出したあと、nil の参照先を計算中に
// 読んで panic していた。Go 版は envptr の表示のあと入力エラー(終了コード 1)で止める。
// 同じ入力は Building.Validate でも dangling-ref として検出できる(wantExprRegress)。
var fuzzRegressCasesExpr = []fuzzRegressCase{
	{
		// EXSRF の先頭行(既定値の行)の alo= に未定義の名前: 旧 Go は既定値 Alosch が nil のまま
		// 外表面に引き継がれ、Htrcf|blhcflib.go:126 で nil を参照して panic(終了コード 2)。
		// 面ごとの alo= の未定義(020_Htrcf)と同じく envptr の表示のあと停止する。
		name:     "Exsfdata_default_alo_undefined",
		seed:     "boiler.txt",
		replace:  [][2]string{{"\tr=0.2 ;\n", "\tr=0.2 alo=Undef ;\n"}},
		wantCode: 1,
		wantOut:  "xxxx  Undef\nPress Hit Return Key .......\n",
		cNote:    "C は envptr の警告(xxxx  Undef)のあと、壊れた状態で続行し気象データを開けず停止する(xxx <eeflopen> xxx tokyo_3column_SI、終了コード 3)",
	},
	{
		// 温調弁(TVALV)の -Tout に未定義の名前: 旧 Go は Tset が nil のまま続行し、
		// Valvene|mcvalv.go:93 で nil を参照して panic(終了コード 2)。
		// ボイラの経路を給湯の混合経路(温調弁の対)に置き換えた入力(-Tout 40 なら正常終了する)。
		name: "ValvControl_Tout_undefined",
		seed: "boiler.txt",
		replace: [][2]string{{
			"\nEQPCAT\n\tBOI testboi Qo=3200 ;\n*\n\nSYSCMP\n\tBoiler -c testboi ;\n*\n\nSYSPTH\n\tHeatingPath -sys A -f W\n\t\t> (0.05) Boiler > ;\n*\n\nCONTL\n\tHeatingPath=HeatingSchedule ;\n\n\tLOAD -e Boiler Boiler_Tout=45 ;\n\n\t%s -s HeatingSchedule 600-(-)-2200 ;\n*\n",
			"\nEQPCAT\n\tBOI testboi Qo=3200 ;\n*\n\nSYSCMP\n\tBoiler -c testboi ;\n\t(HotValv ColdValv) -type VT ;\n\tMixPoint -type C -Nin 2 ;\n\tBranchPt -type B -Nout 1 ;\n\tCW_Hot -type FLI -V t=Twsup * ;\n\tCW_Cold -type FLI -V t=Twsup * ;\n*\n\nSYSPTH\n\tDHWPath -sys D -f W\n\t\t> CW_Hot Boiler HotValv MixPoint >\n\t\t> CW_Cold ColdValv MixPoint >\n\t\t> (0.015) MixPoint BranchPt > ;\n*\n\nCONTL\n\tDHWPath=ON ;\n\tTVALV HotValv -init 0.5 -Tout Nobody_Tout ;\n\tLOAD:H Boiler_Tout=60 ;\n*\n",
		}},
		wantCode: 1,
		wantOut:  "xxxx  Nobody_Tout\nPress Hit Return Key .......\n",
		cNote:    "C は envptr の警告(xxxx  Nobody_Tout)のあと Valvene でセグメンテーション違反(終了コード 139)",
	},
}

// wantExprRegress は fuzzRegressCasesExpr の各入力を Building に lift して Validate したときに
// 含まれるべき検出(Path と Code の組)。
var wantExprRegress = map[string]string{
	"Exsfdata_default_alo_undefined": "exterior.alo.ref.expr dangling-ref",
	"ValvControl_Tout_undefined":     "controls[1].valve.tout.element dangling-ref",
}

func TestEntry_FuzzRegressExpr(t *testing.T) {
	runFuzzRegressCases(t, fuzzRegressCasesExpr)
}

// TestBuilding_ValidateFuzzRegressExpr は fuzzRegressCasesExpr の入力が Building の段階
// (Validate)でも名前の未定義として検出できることを確かめる。
func TestBuilding_ValidateFuzzRegressExpr(t *testing.T) {
	for _, tc := range fuzzRegressCasesExpr {
		t.Run(tc.name, func(t *testing.T) {
			want, ok := wantExprRegress[tc.name]
			if !ok {
				t.Fatalf("no expectation for %s", tc.name)
			}
			b, liftErr, parsed := liftFuzzRegressCase(t, tc)
			if !parsed || liftErr != nil {
				t.Fatalf("parsed=%v liftErr=%v", parsed, liftErr)
			}
			var got []string
			if err := b.Validate(); err != nil {
				var ves ValidationErrors
				if !errors.As(err, &ves) {
					t.Fatalf("Validate returned %T", err)
				}
				for _, ve := range ves {
					got = append(got, ve.Path+" "+ve.Code)
				}
			}
			for _, g := range got {
				if g == want {
					return
				}
			}
			t.Errorf("want %q in %v", want, got)
		})
	}
}
