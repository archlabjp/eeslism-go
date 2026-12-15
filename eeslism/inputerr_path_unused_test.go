package eeslism

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

// SYSCMP で定義したのに SYSPTH のどの経路にも置いていない要素の警告(pathUnusedWarn)。
// 止めずに1回だけ警告し、室・組み込みの流入境界・BA/CA の湿度用の写し・PV には出さない。

const (
	covVWV2   = covTD + "L2_equipment/vav/vwv_test2.txt"
	covPVTest = covTD + "L2_equipment/pv/pv_test.txt"
)

const pathUnusedSuffix = " は SYSCMP で定義されていますが、SYSPTH のどの経路にも置かれていないので計算に使われません"

// pathUnusedLines は標準出力のうち pathUnusedWarn の警告の行。
func pathUnusedLines(out string) []string {
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasSuffix(l, pathUnusedSuffix) {
			lines = append(lines, l)
		}
	}
	return lines
}

// runUnusedCase は入力を EntryContext で計算し、標準出力と出力を返す(エラーなら FAIL)。
func runUnusedCase(t *testing.T, tc inputErrorCase) (string, *MemOutput) {
	t.Helper()
	var out strings.Builder
	o := NewMemOutput()
	err := EntryContext(context.Background(), "fuzz.txt", ".", EntryOptions{
		Stdout:    &out,
		InputFS:   fstest.MapFS{"fuzz.txt": {Data: []byte(inputErrorInput(t, tc))}},
		CatalogFS: inputErrorCatalog(t, tc),
		Output:    o,
	})
	if err != nil {
		t.Fatalf("Entry error = %v(警告だけで止めないはず)\nstdout:\n%s", err, out.String())
	}
	return out.String(), o
}

func TestEntry_PathUnusedWarn(t *testing.T) {
	cases := []struct {
		tc   inputErrorCase
		want []string // 警告の行(出た順)
	}{
		// 比較ケース vwv_test2: VWVUnit を宣言だけしている。室 TestRoom(SYSCMP の -Nin の行)と
		// 使っていない _CW には出さない
		{inputErrorCase{name: "vwv_test2", src: covVWV2},
			[]string{"xxx <Pathdata> xxx VWV VWVUnit" + pathUnusedSuffix}},
		// 空気の分岐 BA は湿度用の写し Div.x を自動で作るが、警告は宣言した Div だけ。
		// 分岐・合流・利用者の流入境界・仮想空調機・機器もそれぞれ1行ずつ(C版はどれも正常終了し、.es は同じ)
		{inputErrorCase{name: "BA_C_FLI_HCLD_BOI", src: covVWV2, replace: covR1("\tBoiler -c boicat ;",
			"\tBoiler -c boicat ;\n\tDiv -type BA -Nout 2 ;\n\tCw -type C -Nin 2 ;\n\tTin -type FLI -V t=Ta * ;\n\tHl -type HCLD ;\n\tBx -c boicat ;")},
			[]string{
				"xxx <Pathdata> xxx VWV VWVUnit" + pathUnusedSuffix,
				"xxx <Pathdata> xxx BA Div" + pathUnusedSuffix,
				"xxx <Pathdata> xxx C Cw" + pathUnusedSuffix,
				"xxx <Pathdata> xxx FLI Tin" + pathUnusedSuffix,
				"xxx <Pathdata> xxx HCLD Hl" + pathUnusedSuffix,
				"xxx <Pathdata> xxx BOI Bx" + pathUnusedSuffix,
			}},
		// どの経路にも置かない HCC・HEX(pathConnectCheck は止めない)
		{inputErrorCase{name: "HCC_not_on_any_path", src: covVWV, replace: covR1("\tVWVUnit -c vwvcat", "\tHeatingCoilX -c testhcc ;\n\tVWVUnit -c vwvcat")},
			[]string{"xxx <Pathdata> xxx HCC HeatingCoilX" + pathUnusedSuffix}},
		{inputErrorCase{name: "HEX_not_on_any_path", src: covHex, replace: covR1("\tHeatExchanger -c hexcat ;", "\tHeatExchanger -c hexcat ;\n\tHeatExchangerX -c hexcat ;")},
			[]string{"xxx <Pathdata> xxx HEX HeatExchangerX" + pathUnusedSuffix}},
		// すべての要素を経路に置いた入力・PV(経路に置かない機器)には出さない
		{inputErrorCase{name: "all_placed", src: covVWV}, nil},
		{inputErrorCase{name: "PV", src: covPVTest}, nil},
	}
	for _, c := range cases {
		t.Run(c.tc.name, func(t *testing.T) {
			out, _ := runUnusedCase(t, c.tc)
			got := pathUnusedLines(out)
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("警告 =\n%s\nwant\n%s\nstdout:\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"), out)
			}
		})
	}
}

// `*log` があれば警告はログにも出る(Eprint の作法)。
func TestEntry_PathUnusedWarnLog(t *testing.T) {
	tc := inputErrorCase{name: "log", src: covVWV2, replace: covR1("PRINT 1/1-1/3 *wd ;", "PRINT 1/1-1/3 *wd *log ;")}
	_, o := runUnusedCase(t, tc)
	log, ok := o.File("fuzz.log")
	if !ok {
		t.Fatalf("fuzz.log がない: %v", o.Names())
	}
	if got := pathUnusedLines(string(log)); len(got) != 1 || got[0] != "xxx <Pathdata> xxx VWV VWVUnit"+pathUnusedSuffix {
		t.Errorf("ログの警告 = %q\nlog:\n%s", got, log)
	}
}

// Building の Run でも、テキストの経路と同じ警告が Stdout に1回だけ出る(ParseBuilding は
// モデルを組み立てないので出さない)。
func TestRun_PathUnusedWarn(t *testing.T) {
	data := inputErrorInput(t, inputErrorCase{src: covVWV2})
	cat := fuzzCatalog(t)
	var ps bytes.Buffer
	b, err := ParseBuilding(strings.NewReader(data), EntryOptions{CatalogFS: cat, Name: "vwv_test2.txt", Stdout: &ps})
	if err != nil {
		t.Fatal(err)
	}
	if got := pathUnusedLines(ps.String()); len(got) != 0 {
		t.Errorf("ParseBuilding で警告が出た: %q", got)
	}
	var so bytes.Buffer
	if err := Run(context.Background(), b, EntryOptions{CatalogFS: cat, Output: NewMemOutput(), Name: "vwv_test2.txt", Stdout: &so}); err != nil {
		t.Fatalf("Run: %v\n%s", err, so.String())
	}
	if got := pathUnusedLines(so.String()); len(got) != 1 || got[0] != "xxx <Pathdata> xxx VWV VWVUnit"+pathUnusedSuffix {
		t.Errorf("Run の警告 = %q\nstdout:\n%s", got, so.String())
	}
}

// カロリーメータ QMEAS は [G]・[H]・[C] のどれかが経路に無いと C版は Qmeaselm で落ちる
// (Go 版の旧実装も nil 参照で panic)。警告ではなく入力エラーで止める(pathConnectQmeas)。
func TestEntry_PathConnectQmeas(t *testing.T) {
	const covQmeasAir = covTD + "L2_equipment/qmeas/qmeas_air_simple.txt"
	const hint = "(カロリーメータは AirMeter[G]・AirMeter[H]・AirMeter[C] をそれぞれ経路に置いてください)"
	cases := []covCase{
		covEC("QMEAS_not_on_any_path", covVWV2, covR1("\tBoiler -c boicat ;", "\tBoiler -c boicat ;\n\tQm -type QMEAS ;"),
			"xxx <Pathdata> xxx QMEAS Qm の 流量 [G]・高温側 [H]・低温側 [C] が SYSPTH のどの経路にも置かれていません(カロリーメータは Qm[G]・Qm[H]・Qm[C] をそれぞれ経路に置いてください)",
			"C は Qmeaselm で落ちる(終了コード 139)"),
		covEC("QMEAS_C_missing", covQmeasAir, covR1("_OA AirMeter[C] SupplyFan", "_OA SupplyFan"),
			"xxx <Pathdata> xxx QMEAS AirMeter の 低温側 [C] が SYSPTH のどの経路にも置かれていません"+hint, "C は NULL を参照して落ちる"),
		covEC("QMEAS_G_missing", covQmeasAir, covR1("AirMeter[H] AirMeter[G] TestRoom", "AirMeter[H] TestRoom"),
			"xxx <Pathdata> xxx QMEAS AirMeter の 流量 [G] が SYSPTH のどの経路にも置かれていません"+hint, "C は NULL を参照して落ちる"),
	}
	runCovCases(t, cases)
	for _, tc := range cases {
		t.Run(tc.name+"/no_warning", func(t *testing.T) {
			if got := pathUnusedLines(runPathCase(t, tc.inputErrorCase)); len(got) != 0 {
				t.Errorf("止める前に警告が出ている: %q", got)
			}
		})
	}
}
