package eeslism

import (
	"strings"
	"testing"
)

// runEespreForTest は Eespre を一時ディレクトリに作業ファイルを書かせて実行する。
func runEespreForTest(t *testing.T, input string) (bdata, schtba, schnma string) {
	t.Helper()
	Simc := NewSIMCONTL()
	var stdout strings.Builder
	Simc.Stdout = &stdout
	key := 0
	bdata, schtba, schnma, _ = Eespre(Simc, input, t.TempDir()+"/", &key)
	return bdata, schtba, schnma
}

// SCHNM の直後の最初の `%sn` 行も schnma に振り分ける。
//
// C版 eespre はトークン単位で `%sn` を探すので、SCHNM の直後の行も読む。
// 以前の Go 版は論理行の先頭だけを見ていたため、"SCHNM %sn -v Gain ... ;" が
// 1つの論理行になって `%sn` 行が本体(bdata)に混ざり、Gain が未定義になっていた。
// 期待値は同じ入力で C版が書いた schnma.ewk と同じ並び(空白の幅だけが違う)。
func TestEespre_SCHNMFirstLine(t *testing.T) {
	input := `TITLE
	SCHNM repro ;
SCHTB
	%s -wkd Weekday Mon Tue Wed Thu Fri ;
	%s -v GainWd 000-(0.2)-0800 0801-(1.0)-2000 2001-(0.2)-2400 ;
	%s -v GainWe 000-(0.5)-2400 ;
*
SCHNM
	%sn -v Gain GainWd:-Weekday GainWe:-Weekend ;
	%sn -v Lat LatWd:-Weekday LatWe:-Weekend ;
*
*
`
	bdata, schtba, schnma := runEespreForTest(t, input)

	wantSchnma := "-v Gain GainWd:-Weekday GainWe:-Weekend ; \n" +
		"-v Lat LatWd:-Weekday LatWe:-Weekend ; \n" +
		"*\n"
	if schnma != wantSchnma {
		t.Errorf("schnma =\n%q\nwant\n%q", schnma, wantSchnma)
	}
	wantSchtba := "-wkd Weekday Mon Tue Wed Thu Fri ; \n" +
		"-v GainWd 000-(0.2)-0800 0801-(1.0)-2000 2001-(0.2)-2400 ; \n" +
		"-v GainWe 000-(0.5)-2400 ; \n" +
		"*\n"
	if schtba != wantSchtba {
		t.Errorf("schtba =\n%q\nwant\n%q", schtba, wantSchtba)
	}
	if strings.Contains(bdata, "%s") || strings.Contains(bdata, "Gain") {
		t.Errorf("bdata にスケジュールの行が残っている:\n%s", bdata)
	}
	if !strings.Contains(bdata, "SCHNM\n*\n") {
		t.Errorf("bdata に空の SCHNM データセットが無い:\n%s", bdata)
	}
}

// EQPCAT の直後の最初の `%s` 行も schtba に振り分け、機器カタログは本体に残す。
func TestEespre_EQPCATFirstLine(t *testing.T) {
	input := `EQPCAT
	%s -v Gain 000-(0.2)-0800 0801-(1.0)-2000 2001-(0.2)-2400 ;
	BOI testboi Qo=5000 eff=0.85 ;
*
*
`
	bdata, schtba, _ := runEespreForTest(t, input)

	wantSchtba := "-v Gain 000-(0.2)-0800 0801-(1.0)-2000 2001-(0.2)-2400 ; \n*\n"
	if schtba != wantSchtba {
		t.Errorf("schtba =\n%q\nwant\n%q", schtba, wantSchtba)
	}
	if strings.Contains(bdata, "%s") || strings.Contains(bdata, "Gain") {
		t.Errorf("bdata にスケジュールの行が残っている:\n%s", bdata)
	}
	if !strings.Contains(bdata, "EQPCAT BOI testboi Qo=5000 eff=0.85 ;\n*\n") {
		t.Errorf("bdata の EQPCAT データセットが崩れている:\n%s", bdata)
	}
}

// section_marker に無いセクション名(C版 Eeinput が読むもの)の直後でも
// `%s` / `%sn` 行を取りこぼさない。C版 eespre はセクション名の一覧を持たない。
func TestEespre_ScheduleAfterAnySectionName(t *testing.T) {
	for _, sec := range []string{"SCHNM", "EQPCAT", "VCFILE", "RAICH", "DIVID", "COORDNT",
		"OBS", "TREE", "POLYGON", "SHDSCHTB", "SCHTB", "VENT", "SYSCMP", "CONTL"} {
		for _, mark := range []string{"%s", "%sn"} {
			input := sec + "\n\t" + mark + " -v X 000-(1)-2400 ;\n*\n*\n"
			bdata, schtba, schnma := runEespreForTest(t, input)
			got := schtba
			if mark == "%sn" {
				got = schnma
			}
			if want := "-v X 000-(1)-2400 ; \n*\n"; got != want {
				t.Errorf("%s %s: schedule = %q, want %q", sec, mark, got, want)
			}
			if want := sec + "\n*\n"; !strings.HasPrefix(bdata, want) {
				t.Errorf("%s %s: bdata = %q, want prefix %q", sec, mark, bdata, want)
			}
		}
	}
}
