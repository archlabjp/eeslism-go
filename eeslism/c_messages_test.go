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

// データセット名の通常メッセージ "=== <名前>"。
// 本体の SCHTB データセット(`%s` 行は振り分け済みで空)は警告を出さない。
// ROOM の終端 `*` は Roomdata が消費するので "=== *" は末尾の1回だけ。
func TestParseInputDocument_SectionMarkers(t *testing.T) {
	Simc := NewSIMCONTL()
	Simc.Title = "  Test   " // Eespre が設定する値
	bdata := "TITLE\nTest ;\nSCHTB\n*\nROOM\nR1 Vol=1.0 ;\n*\n*\n*\n"

	var stdout strings.Builder
	Simc.Stdout = &stdout
	parseInputDocument("../Base", bdata, "", "*\n", "*\n", Simc, 0, nil)
	out := stdout.String()

	want := "=== TITLE\n  Test   \n=== SCHTB\n=== ROOM\n=== *\n"
	if out != want {
		t.Errorf("stdout =\n%s\nwant\n%s", out, want)
	}
}

// データセットの並びの誤りは入力エラー。C版は
//   - 入力末尾の `END` を eespre が `E` と `*` に書き換え、`<Eeinput> E` の警告を出して終える。
//   - 不明なデータセット名(`AAPL` のような綴り誤り)は警告を出し、本体の語を1語ずつ
//     データセット名として読み進める(本体中の `*` で入力が終わったとみなし、以降を黙って捨てる)。
//   - `%s` / `%sn` を付けない旧書式の SCHTB / SCHNM は読み方が崩れる。
func TestParseInputDocument_BadDatasetStops(t *testing.T) {
	cases := []struct{ name, bdata, want string }{
		{"END", "SCHTB\n*\nROOM\nR1 Vol=1.0 ;\n*\n*\nEND\n", "xxx <Eeinput> xxx END: 入力の最後に END は使えません"},
		{"末尾の余分な語", "SCHTB\n*\nFOO\n", "xxx <Eeinput> xxx FOO: 入力の最後に余分な語があります"},
		{"不明なデータセット名", "SCHTB\n*\nAAPL\nLight -room R1 ;\n*\n*\n", "xxx <Eeinput> xxx AAPL: 不明なデータセット名です"},
		{"旧書式の SCHTB", "SCHTB\n-v X 0-(1)-2400 ;\n*\n*\n", "xxx <Eeinput> xxx SCHTB: SCHTB の中に %s で始まらない語 -v があります。定義は各行の先頭に %s を付けて"},
		{"旧書式の SCHNM", "SCHNM\n-v X Y ;\n*\n*\n", "xxx <Eeinput> xxx SCHNM: SCHNM の中に %sn で始まらない語 -v があります。定義は各行の先頭に %sn を付けて"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			Simc := NewSIMCONTL()
			var stdout strings.Builder
			Simc.Stdout = &stdout
			ee := catchExitError(t, func() {
				parseInputDocument("../Base", c.bdata, "", "*\n", "*\n", Simc, 0, nil)
			})
			if ee == nil || ee.Code != 1 {
				t.Fatalf("入力エラーで止まらない: %v (stdout=%q)", ee, stdout.String())
			}
			if !strings.Contains(stdout.String(), c.want) {
				t.Errorf("stdout = %q, want %q を含む", stdout.String(), c.want)
			}
		})
	}
}

// 入力の最後の `*`(データセット名の位置にある `*`)で読み取りを終える(多くの入力)。
func TestParseInputDocument_StopsAtStar(t *testing.T) {
	Simc := NewSIMCONTL()
	bdata := "SCHTB\n*\n*\n"

	var stdout strings.Builder
	Simc.Stdout = &stdout
	parseInputDocument("../Base", bdata, "", "*\n", "*\n", Simc, 0, nil)
	out := stdout.String()

	want := "=== SCHTB\n=== *\n"
	if out != want {
		t.Errorf("stdout =\n%s\nwant\n%s", out, want)
	}
}

// 最後の `*` の後にデータがあれば入力エラー。C版はそこで読み取りを終え、後ろのデータセットを
// 黙って捨てる(データセットの間に余分な `*` があると以降が読まれない)。
func TestParseInputDocument_DataAfterEndStarStops(t *testing.T) {
	cases := []struct{ name, bdata, want string }{
		{"余分な * の後のデータセット", "SCHTB\n*\n*\nEXSRF\nr=0.2 ;\n*\n", "xxx <Eeinput> xxx EXSRF: 入力の終わりを示す * の後にデータがあります"},
		{"最後の * の後の END", "SCHTB\n*\n*\nEND\n", "xxx <Eeinput> xxx END: 入力の最後に END は使えません"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			Simc := NewSIMCONTL()
			var stdout strings.Builder
			Simc.Stdout = &stdout
			ee := catchExitError(t, func() {
				parseInputDocument("../Base", c.bdata, "", "*\n", "*\n", Simc, 0, nil)
			})
			if ee == nil || ee.Code != 1 {
				t.Fatalf("入力エラーで止まらない: %v (stdout=%q)", ee, stdout.String())
			}
			if !strings.Contains(stdout.String(), c.want) {
				t.Errorf("stdout = %q, want %q を含む", stdout.String(), c.want)
			}
		})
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
