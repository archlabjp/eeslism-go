// WINDOW セクションの DTO 層(dto_window.go / blinit.go の parseWindow・buildWindow)のテスト。
//
// 検証したいこと:
//  1. parseWindow: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildWindow: **手で組んだ DTO** から内部モデル []*WINDOW が構築できること
//     (= プログラマティック経路が動く証拠)
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の []*WINDOW が得られること
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// テキスト経路も必ず parseWindow → buildWindow を通るため、比較テストが
// そのまま DTO→構築 の検証になっている。
package eeslism

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// windowSection は WINDOW セクションを含むテキストから、
// Windowdata / parseWindow に渡すのと同じ *EeTokens を作る。
func windowSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "WINDOW" {
		t.Fatalf("windowSection: 先頭トークンが WINDOW ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な WINDOW セクション。
// 既定値のままの項目、Ei/Eo の明示、入射角特性(引用符あり/なし)、
// `-RStrans` フラグ、複数行にまたがる論理行を一通り含む。
const windowSampleText = `WINDOW
	SouthWindow	t=0.65 B=0.15 R=0.50 ;
	Door		t=0 B=0.1581 R=0.065 Ei=0.85 Eo=0.88 ;
	LowEGlass
		t=0.40 B=0.10 R=0.80
		Cidtype='N' -RStrans ;
	Plain		Cidtype=N ;
*
`

// windowSampleInput は windowSampleText と等価な DTO を手で組み立てたもの。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func windowSampleInput() *WindowInput {
	return &WindowInput{
		Windows: []WindowDef{
			{
				Name:               "SouthWindow",
				SolarTransmittance: Float64Ptr(0.65),
				AbsorbedSolarGain:  Float64Ptr(0.15),
				ThermalResistance:  Float64Ptr(0.50),
			},
			{
				Name:               "Door",
				SolarTransmittance: Float64Ptr(0),
				AbsorbedSolarGain:  Float64Ptr(0.1581),
				ThermalResistance:  Float64Ptr(0.065),
				Ei:                 Float64Ptr(0.85),
				Eo:                 Float64Ptr(0.88),
			},
			{
				Name:               "LowEGlass",
				SolarTransmittance: Float64Ptr(0.40),
				AbsorbedSolarGain:  Float64Ptr(0.10),
				ThermalResistance:  Float64Ptr(0.80),
				Cidtype:            "N",
				RStrans:            true,
			},
			{
				Name:    "Plain",
				Cidtype: "N",
			},
		},
	}
}

// --------------------------------------------------------------------
// 1. parseWindow: トークン列 → DTO
// --------------------------------------------------------------------

func TestParseWindow(t *testing.T) {
	got := parseWindow(windowSection(t, windowSampleText), stderrMsg())

	if diff := cmp.Diff(windowSampleInput(), got); diff != "" {
		t.Errorf("parseWindow() の DTO が期待と異なる (-want +got):\n%s", diff)
	}
}

// C版 blinit.c の Windowdata は
//
//	if      (*s == 't')                       W->tgtn  = atof(st);
//	else if (*s == 'B')                       W->Bn    = atof(st);
//	else if (*s == 'R')                       W->Rwall = atof(st);
//	else if (strncmp(s, "Ei", 2) == 0)        W->Ei    = atof(st);
//	else if (strncmp(s, "Eo", 2) == 0)        W->Eo    = atof(st);
//	else if (strncmp(s, "Cidtype", 7) == 0)   ...
//	else                                      Eprint(...)
//
// と、先頭1文字ないし前方一致でキーを判定する。書式仕様上のキー
// (t / B / R / Ei / Eo / Cidtype / sunbrk と `-RStrans`)がすべて
// Go 版の完全一致 switch と同じ分岐に落ちることを固定する。
func TestParseWindow_KeyDispatchMatchesCVersion(t *testing.T) {
	var in *WindowInput
	out := captureMsg(func(o msgOut) {
		in = parseWindow(windowSection(t,
			"WINDOW\n\tW t=0.1 B=0.2 R=0.3 Ei=0.4 Eo=0.5 Cidtype=N -RStrans ;\n*\n"), o)
	})
	if strings.Contains(out, "<Windowdata>") {
		t.Errorf("正当なキーが未知キー扱いされている: %q", out)
	}

	want := WindowDef{
		Name:               "W",
		SolarTransmittance: Float64Ptr(0.1),
		AbsorbedSolarGain:  Float64Ptr(0.2),
		ThermalResistance:  Float64Ptr(0.3),
		Ei:                 Float64Ptr(0.4),
		Eo:                 Float64Ptr(0.5),
		Cidtype:            "N",
		RStrans:            true,
	}
	if diff := cmp.Diff(want, in.Windows[0]); diff != "" {
		t.Errorf("キーの割り当てが期待と異なる (-want +got):\n%s", diff)
	}
}

// 書式仕様(format/WINDOW.md)には `sunbrk=` の記載があるが、
// C版・Go版とも WINDOW では解釈せず未知キーとして警告する
// (日除けとの対応付けは ROOM の `sb=` が行う)。
// 比較ケース sunbrk_type_hl の入力にこの書き方が実在する。
func TestParseWindow_UnknownKeyIsSkipped(t *testing.T) {
	cases := []string{"sunbrk=SouthShadeHL", "glass=6", "frame=20"}

	for _, key := range cases {
		t.Run(key, func(t *testing.T) {
			var in *WindowInput
			out := captureMsg(func(o msgOut) {
				in = parseWindow(windowSection(t,
					"WINDOW\n\tW t=0.65 "+key+" ;\n*\n"), o)
			})
			if !strings.Contains(out, "<Windowdata>") || !strings.Contains(out, key) {
				t.Errorf("未知キーの警告が出ていない: %q", out)
			}
			want := []WindowDef{{Name: "W", SolarTransmittance: Float64Ptr(0.65)}}
			if diff := cmp.Diff(want, in.Windows); diff != "" {
				t.Errorf("未知キー以外は読めているべき (-want +got):\n%s", diff)
			}
		})
	}
}

// 入射角特性は引用符で囲んでもよい。
func TestParseWindow_CidtypeQuotes(t *testing.T) {
	in := parseWindow(windowSection(t, "WINDOW\n\tA Cidtype='N' ;\n\tB Cidtype=N ;\n*\n"), stderrMsg())

	for i, w := range in.Windows {
		if w.Cidtype != "N" {
			t.Errorf("Windows[%d].Cidtype = %q, want \"N\"", i, w.Cidtype)
		}
	}
}

// 同一行に同じキーが複数回書かれた場合、C版は逐次代入なので後勝ち。
// DTO もキーごとに1フィールドなので後勝ちで一致する。
func TestParseWindow_DuplicateKeyIsLastWins(t *testing.T) {
	in := parseWindow(windowSection(t, "WINDOW\n\tW t=0.1 t=0.9 Ei=0.2 Ei=0.8 ;\n*\n"), stderrMsg())

	wd := in.Windows[0]
	if wd.SolarTransmittance == nil || *wd.SolarTransmittance != 0.9 {
		t.Errorf("t = %v, want 0.9 (後勝ち)", wd.SolarTransmittance)
	}
	if wd.Ei == nil || *wd.Ei != 0.8 {
		t.Errorf("Ei = %v, want 0.8 (後勝ち)", wd.Ei)
	}
}

// --------------------------------------------------------------------
// 2. buildWindow: 手で組んだ DTO → []*WINDOW
// --------------------------------------------------------------------

func TestBuildWindow_FromHandWrittenDTO(t *testing.T) {
	var windows []*WINDOW
	buildWindow(liftedWindow(windowSampleInput()), &windows, stderrMsg())

	if len(windows) != 4 {
		t.Fatalf("窓の数 = %d, want 4", len(windows))
	}

	// (a) 未指定の項目には NewWINDOW の既定値が入る
	w := windows[0]
	if w.Name != "SouthWindow" {
		t.Errorf("Name = %q", w.Name)
	}
	if w.tgtn != 0.65 || w.Bn != 0.15 || w.Rwall != 0.50 {
		t.Errorf("tgtn=%v Bn=%v Rwall=%v", w.tgtn, w.Bn, w.Rwall)
	}
	if w.Ei != 0.9 || w.Eo != 0.9 {
		t.Errorf("既定値が適用されていない: Ei=%v Eo=%v, want 0.9 0.9", w.Ei, w.Eo)
	}
	if w.Cidtype != "N" {
		t.Errorf("Cidtype = %q, want \"N\" (既定値)", w.Cidtype)
	}
	if w.RStrans {
		t.Error("RStrans = true, want false (既定値)")
	}

	// (b) 明示した Ei/Eo は既定値を上書きする
	d := windows[1]
	if d.Ei != 0.85 || d.Eo != 0.88 {
		t.Errorf("Ei=%v Eo=%v, want 0.85 0.88", d.Ei, d.Eo)
	}

	// (c) -RStrans
	if !windows[2].RStrans {
		t.Error("LowEGlass.RStrans = false, want true")
	}
}

// 同じ名前の窓が2つあると警告が出る。
func TestBuildWindow_DuplicateNameIsReported(t *testing.T) {
	in := &WindowInput{Windows: []WindowDef{
		{Name: "W1"}, {Name: "W2"}, {Name: "W1"},
	}}

	var windows []*WINDOW
	out := captureMsg(func(o msgOut) { buildWindow(liftedWindow(in), &windows, o) })

	if !strings.Contains(out, "WindowName Already Defined") || !strings.Contains(out, "(W1)") {
		t.Errorf("重複名の警告が出ていない: %q", out)
	}
	if len(windows) != 3 {
		t.Errorf("警告を出しても窓は3つ作られるべき: %d", len(windows))
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の []*WINDOW が得られる。
func TestWindow_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Windowdata(= parseWindow → buildWindow)
	var fromText []*WINDOW
	Windowdata(windowSection(t, windowSampleText), &fromText, stderrMsg())

	// (b) プログラマティック経路: 手で組んだ DTO → buildWindow
	var fromDTO []*WINDOW
	buildWindow(liftedWindow(windowSampleInput()), &fromDTO, stderrMsg())

	if diff := cmp.Diff(fromText, fromDTO, cmp.AllowUnexported(WINDOW{})); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で WINDOW が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(fromText) != 4 {
		t.Fatalf("窓の数 = %d, want 4", len(fromText))
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestWindowInput_JSONRoundTrip(t *testing.T) {
	orig := parseWindow(windowSection(t, windowSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back WindowInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ窓が組める
	var fromOrig, fromBack []*WINDOW
	buildWindow(liftedWindow(orig), &fromOrig, stderrMsg())
	buildWindow(liftedWindow(&back), &fromBack, stderrMsg())
	if diff := cmp.Diff(fromOrig, fromBack, cmp.AllowUnexported(WINDOW{})); diff != "" {
		t.Errorf("JSON 往復前後で WINDOW が一致しない (-before +after):\n%s", diff)
	}
}
