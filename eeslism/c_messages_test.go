// C版と標準出力のメッセージ(文言・数値)を一致させるためのテスト。
//
// tests/comparison/testdata の全比較ケースを C版と Go版で実行し、標準出力・
// 標準エラーを行の多重集合として突き合わせて見つかった差分のうち、単体で
// 押さえられるものをここで固定する。期待値はいずれも C版の実出力。
package eeslism

import (
	"strings"
	"testing"
)

// C版の題目は eesprera → eespre → Eeinput を経て語間の空白が2つになり、
// 前に2つ、後ろに(`;` が独立した語なら)3つの空白が付く。
func TestCTitleText(t *testing.T) {
	cases := []struct {
		name, bdata0, want string
	}{
		// C版の実出力: "  L1-02  Simple  Room  with  Window  Test   "
		{"separate semicolon", "TITLE\n\tL1-02 Simple Room with Window Test ;\nGDAT\n", "  L1-02  Simple  Room  with  Window  Test   "},
		{"attached semicolon", "TITLE  Test Case;\n", "  Test  Case "},
		{"same line", "TITLE Basic Test ;\n*\n", "  Basic  Test   "},
		{"no title", "GDAT\n FILE w=a.has ;\n*\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := cTitleText(c.bdata0); got != c.want {
				t.Errorf("cTitleText = %q, want %q", got, c.want)
			}
		})
	}
}

// C版 eespre の末尾書き換え(fseek(fb, ad-4) → " *\n")で、`END` で終わる入力は
// `E` と `*` になる。`*` で終わる入力は変わらない。
func TestCEespreTail(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"END", "E", true},
		{"FINISH", "FINI", true},
		{"EN", "", true},
		{"*", "*", false},
		{";", ";", false},
	}
	for _, c := range cases {
		got, ok := cEespreTail(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("cEespreTail(%q) = (%q, %v), want (%q, %v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

// 入力が `END` で終わるときの C版の出力:
//
//	=== E
//	xxx <Eeinput> xxx xxxxx (Eeinput) xxxxx :   E
//	=== *
//
// 本体の SCHTB データセット(`%s` 行は振り分け済みで空)は警告を出さない。
// ROOM の終端 `*` は Roomdata が消費するので "=== *" は末尾の1回だけ。
func TestParseInputDocument_SectionMarkers(t *testing.T) {
	Simc := NewSIMCONTL()
	Simc.Title = "  Test   " // Eespre が設定する値
	var Wd WDAT
	bdata := "TITLE\nTest ;\nSCHTB\n*\nROOM\nR1 Vol=1.0 ;\n*\n*\nEND\n"

	var stdout strings.Builder
	Simc.Stdout = &stdout
	parseInputDocument("../Base", bdata, "", "*\n", "*\n", Simc, 0, &Wd)
	out := stdout.String()

	want := "=== TITLE\n  Test   \n=== SCHTB\n=== ROOM\n=== E\nxxx <Eeinput> xxx xxxxx (Eeinput) xxxxx :   E\n=== *\n"
	if out != want {
		t.Errorf("stdout =\n%s\nwant\n%s", out, want)
	}
}

// 入力が余分な `*` で終わるとき(多くの入力)、C版はそこで読み取りを終える。
func TestParseInputDocument_StopsAtStar(t *testing.T) {
	Simc := NewSIMCONTL()
	var Wd WDAT
	bdata := "SCHTB\n*\n*\nNOSUCH\n"

	var stdout strings.Builder
	Simc.Stdout = &stdout
	parseInputDocument("../Base", bdata, "", "*\n", "*\n", Simc, 0, &Wd)
	out := stdout.String()

	want := "=== SCHTB\n=== *\n"
	if out != want {
		t.Errorf("stdout =\n%s\nwant\n%s", out, want)
	}
}

// C版 Gdata の RUN 行は `;` で読み取りを終えるので `xxx <Gdata> xxx ;` は出ない。
func TestParseGdatRun_NoSemicolonWarning(t *testing.T) {
	var stdout strings.Builder
	var r RunSpec
	parseGdatRun([]string{"RUN", "(1/1)", "1/1-1/7", ";"}, &r, msgOut{Stdout: &stdout})
	out := stdout.String()
	if out != "" {
		t.Errorf("stdout = %q, want empty", out)
	}
}

// C版 Eprint は ferr が NULL(ログ未オープン)なら標準出力にだけ出す。
// Go版も Gdata がログを開くまでは SIMCONTL.Ferr = nil。
func TestNewSIMCONTL_FerrIsNil(t *testing.T) {
	if f := NewSIMCONTL().Ferr; f != nil {
		t.Errorf("NewSIMCONTL().Ferr = %v, want nil (C版 e79.c の ferr = NULL)", f)
	}
}

// C版 preexit と同じ案内を出す。
func TestPreexit_Message(t *testing.T) {
	var stdout strings.Builder
	Preexit(&stdout)
	out := stdout.String()
	if want := "Press Hit Return Key .......\n"; out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

// C版 rmacddat は `*` を含むトークンで読み取りを終えるので、終端の `*` を
// 不正なキーとして報告しない。
func TestRmacddat_StopsAtStar(t *testing.T) {
	hcload := createDetailedRMACDataHCLOAD()
	var stdout strings.Builder
	rmacddat(hcload, msgOut{Stdout: &stdout})
	out := stdout.String()
	if strings.Contains(out, "<rmacddat>") {
		t.Errorf("終端の * が報告されている:\n%s", out)
	}
}

// C版 DATAIN.c InputCount と同じく、`;` で区切られた定義の数を数える。
func TestInputCount(t *testing.T) {
	tokens := NewEeTokens("TREE\n treeA t1 -xyz 0 0 0 ;\n treeA t2\n -xyz 1 1 1 ;\n*\n")
	tokens.GetToken() // TREE
	section := tokens.GetSection()
	if got := InputCount(section, ";"); got != 2 {
		t.Errorf("InputCount = %d, want 2", got)
	}
	if section.GetPos() != 0 {
		t.Errorf("InputCount が読み取り位置を動かした")
	}
}
