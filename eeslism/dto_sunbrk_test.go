// SUNBRK セクションの DTO 層(dto_sunbrk.go / blinit.go の parseSunbrk・buildSunbrk)の
// テスト。
//
// 検証したいこと:
//  1. parseSunbrk: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildSunbrk: **手で組んだ DTO** から内部モデル []*SNBK が構築できること
//     (= プログラマティック経路が動く証拠)。特に typstr による入力チェックと
//     袖壁の左右判別が DTO 経由でも正しく効くこと
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の []*SNBK が得られること
//
// C版との数値一致は tests/comparison の比較ケース(sunbrk / sunbrk_type_hl /
// standard_house)が担保する。テキスト経路も必ず parseSunbrk → buildSunbrk を
// 通るため、比較テストがそのまま DTO→構築 の検証になっている。
package eeslism

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// sunbrkSection は SUNBRK セクションを含むテキストから、
// Snbkdata / parseSunbrk に渡すのと同じ *EeTokens を作る。
func sunbrkSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "SUNBRK" {
		t.Fatalf("sunbrkSection: 先頭トークンが SUNBRK ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な SUNBRK セクション。全 5 タイプと反転指定を含み、
// どのエントリも typstr のパターンに合致する(= 警告が出ない)ようにしてある。
const sunbrkSampleText = `SUNBRK
	SouthShade	type=H	window=H1.8xW2.0	D=0.8 T=0.2 L=0.1 R=0.1 ;
	EastShade	type=S	window=H1.2xW1.5	D=0.6 T=0.0 B=0.0 L=0.8 R=0.0 ;
	SouthShadeHL
		type=HL
		window=H1.8xW2.0
		D=0.8 T=0.2 ;
	EastShadeSL	type=SL	window=H1.2xW1.5	D=0.6 L=0.8 R=0.0 ;
	WestLouver	type=K	window=H1.2xW1.5	D=0.5 T=0.2 B=0.2 L=0.3 R=0.3 ;
	RevShade	type=-H	window=H2100xW3300	D=910 T=480 L=290 R=50 ;
*
`

// sunbrkSampleInput は sunbrkSampleText と等価な DTO を手で組み立てたもの。
func sunbrkSampleInput() *SunbrkInput {
	return &SunbrkInput{
		Sunbreaks: []SunbrkDef{
			{
				Name: "SouthShade", Type: SunbrkTypeH,
				WindowHeight: Float64Ptr(1.8), WindowWidth: Float64Ptr(2.0),
				Depth: Float64Ptr(0.8), Top: Float64Ptr(0.2),
				Left: Float64Ptr(0.1), Right: Float64Ptr(0.1),
			},
			{
				Name: "EastShade", Type: SunbrkTypeS,
				WindowHeight: Float64Ptr(1.2), WindowWidth: Float64Ptr(1.5),
				Depth: Float64Ptr(0.6), Top: Float64Ptr(0.0), Bottom: Float64Ptr(0.0),
				Left: Float64Ptr(0.8), Right: Float64Ptr(0.0),
			},
			{
				Name: "SouthShadeHL", Type: SunbrkTypeHL,
				WindowHeight: Float64Ptr(1.8), WindowWidth: Float64Ptr(2.0),
				Depth: Float64Ptr(0.8), Top: Float64Ptr(0.2),
			},
			{
				Name: "EastShadeSL", Type: SunbrkTypeSL,
				WindowHeight: Float64Ptr(1.2), WindowWidth: Float64Ptr(1.5),
				Depth: Float64Ptr(0.6), Left: Float64Ptr(0.8), Right: Float64Ptr(0.0),
			},
			{
				Name: "WestLouver", Type: SunbrkTypeK,
				WindowHeight: Float64Ptr(1.2), WindowWidth: Float64Ptr(1.5),
				Depth: Float64Ptr(0.5), Top: Float64Ptr(0.2), Bottom: Float64Ptr(0.2),
				Left: Float64Ptr(0.3), Right: Float64Ptr(0.3),
			},
			{
				Name: "RevShade", Type: SunbrkTypeH, Reverse: true,
				WindowHeight: Float64Ptr(2100), WindowWidth: Float64Ptr(3300),
				Depth: Float64Ptr(910), Top: Float64Ptr(480),
				Left: Float64Ptr(290), Right: Float64Ptr(50),
			},
		},
	}
}

// --------------------------------------------------------------------
// 1. parseSunbrk: トークン列 → DTO
// --------------------------------------------------------------------

func TestParseSunbrk(t *testing.T) {
	got := parseSunbrk(sunbrkSection(t, sunbrkSampleText), stderrMsg())

	if diff := cmp.Diff(sunbrkSampleInput(), got); diff != "" {
		t.Errorf("parseSunbrk() の DTO が期待と異なる (-want +got):\n%s", diff)
	}
}

// `type=` を書かなかったエントリは DTO でも Type が空になる
// (直前のエントリからの引き継ぎは buildSunbrk の担当なので parse では起きない)。
func TestParseSunbrk_TypeIsNotCarriedOverInDTO(t *testing.T) {
	in := parseSunbrk(sunbrkSection(t,
		"SUNBRK\n\tA type=H window=H1.0xW2.0 D=0.5 T=0.1 L=0.1 R=0.1 ;\n"+
			"\tB window=H1.0xW2.0 D=0.5 T=0.1 L=0.1 R=0.1 ;\n*\n"), stderrMsg())

	if in.Sunbreaks[0].Type != SunbrkTypeH {
		t.Errorf("A.Type = %q, want %q", in.Sunbreaks[0].Type, SunbrkTypeH)
	}
	if in.Sunbreaks[1].Type != "" {
		t.Errorf("B.Type = %q, want \"\" (type= を書いていない)", in.Sunbreaks[1].Type)
	}
}

// 反転指定 `type=-<type>` は Type と Reverse に分解される。
func TestParseSunbrk_ReverseFlag(t *testing.T) {
	in := parseSunbrk(sunbrkSection(t,
		"SUNBRK\n\tA type=-H window=H1.0xW2.0 ;\n\tB type=SL window=H1.0xW2.0 ;\n*\n"), stderrMsg())

	if in.Sunbreaks[0].Type != "H" || !in.Sunbreaks[0].Reverse {
		t.Errorf("A = {Type:%q Reverse:%v}, want {\"H\" true}",
			in.Sunbreaks[0].Type, in.Sunbreaks[0].Reverse)
	}
	if in.Sunbreaks[1].Type != "SL" || in.Sunbreaks[1].Reverse {
		t.Errorf("B = {Type:%q Reverse:%v}, want {\"SL\" false}",
			in.Sunbreaks[1].Type, in.Sunbreaks[1].Reverse)
	}
}

// `window=` の値の読み取り。
//
// C版 blinit.c は sscanf("%c%lfx%c%lf") で読んでから 'H'/'W' を振り分けるので、
// H と W はどちらが先でもよく、同じ記号が2回現れれば後勝ちになる。
func TestParseSunbrkWindow_MatchesCVersion(t *testing.T) {
	cases := []struct {
		v             string
		height, width *float64
	}{
		{"H1.8xW2.0", Float64Ptr(1.8), Float64Ptr(2.0)},
		{"H2100xW3300", Float64Ptr(2100), Float64Ptr(3300)},
		// C版は k[0]/k[1] を見て振り分けるので W が先でもよい
		{"W2.0xH1.8", Float64Ptr(1.8), Float64Ptr(2.0)},
		// 同じ記号が2回なら後勝ちで、もう一方は未指定のまま
		{"H1.8xH2.5", Float64Ptr(2.5), nil},
		{"W1.0xW2.5", nil, Float64Ptr(2.5)},
		// C版の sscanf は2つ目までしか読まない
		{"H1.8xW2.0xW9.9", Float64Ptr(1.8), Float64Ptr(2.0)},
	}
	for _, c := range cases {
		t.Run(c.v, func(t *testing.T) {
			h, w := parseSunbrkWindow(c.v, "", "", stderrMsg())
			if diff := cmp.Diff(c.height, h); diff != "" {
				t.Errorf("height (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(c.width, w); diff != "" {
				t.Errorf("width (-want +got):\n%s", diff)
			}
		})
	}
}

// --------------------------------------------------------------------
// 2. buildSunbrk: 手で組んだ DTO → []*SNBK
// --------------------------------------------------------------------

func TestBuildSunbrk_FromHandWrittenDTO(t *testing.T) {
	var snbk []*SNBK
	out := captureMsg(func(o msgOut) { buildSunbrk(liftedSunbrk(sunbrkSampleInput()), &snbk, o) })

	if strings.Contains(out, "<Snbkdata>") {
		t.Errorf("正当な入力で警告が出ている: %q", out)
	}
	if len(snbk) != 6 {
		t.Fatalf("日除けの数 = %d, want 6", len(snbk))
	}

	want := []struct {
		name string
		typ  int
		ksi  int
	}{
		{"SouthShade", 1, 0},   // 一般の庇
		{"EastShade", 2, 0},    // 袖壁(左右)
		{"SouthShadeHL", 5, 0}, // 長い庇
		{"EastShadeSL", 6, 0},  // 長い袖壁(左右)
		{"WestLouver", 9, 0},   // 格子ルーバー
		{"RevShade", 1, 1},     // 反転した一般の庇
	}
	for i, w := range want {
		if snbk[i].Name != w.name || snbk[i].Type != w.typ || snbk[i].Ksi != w.ksi {
			t.Errorf("Snbk[%d] = {Name:%q Type:%d Ksi:%d}, want {%q %d %d}",
				i, snbk[i].Name, snbk[i].Type, snbk[i].Ksi, w.name, w.typ, w.ksi)
		}
	}

	// 寸法の内部フィールドへの割り当て(T→H1, B→H2, L→W1, R→W2)
	s := snbk[1] // EastShade
	if s.H != 1.2 || s.W != 1.5 || s.D != 0.6 || s.H1 != 0.0 || s.H2 != 0.0 || s.W1 != 0.8 || s.W2 != 0.0 {
		t.Errorf("EastShade の寸法: %+v", *s)
	}
	r := snbk[5] // RevShade
	if r.H != 2100 || r.W != 3300 || r.D != 910 || r.H1 != 480 || r.W1 != 290 || r.W2 != 50 {
		t.Errorf("RevShade の寸法: %+v", *r)
	}
}

// 袖壁(S / SL)は、与えられた寸法の組み合わせによって内部の種別が
// 「左右」「左のみ」「右のみ」に分かれる。
// C版 blinit.c の typstr テーブルによる判定が DTO 経由でも効くこと。
func TestBuildSunbrk_TypstrSelectsSideWallVariant(t *testing.T) {
	base := func(typ string) SunbrkDef {
		return SunbrkDef{
			Name: "SW", Type: typ,
			WindowHeight: Float64Ptr(1.2), WindowWidth: Float64Ptr(1.5),
			Depth: Float64Ptr(0.6),
		}
	}
	withTB := func(d SunbrkDef) SunbrkDef {
		d.Top, d.Bottom = Float64Ptr(0.0), Float64Ptr(0.0)
		return d
	}

	// 袖壁(type=S, 内部 2): "HWDTLRB" が左右。L か R が欠けると 3 / 4 になる。
	sBoth := withTB(base(SunbrkTypeS))
	sBoth.Left, sBoth.Right = Float64Ptr(0.8), Float64Ptr(0.4)
	sLeft := withTB(base(SunbrkTypeS))
	sLeft.Left = Float64Ptr(0.8)
	sRight := withTB(base(SunbrkTypeS))
	sRight.Right = Float64Ptr(0.4)

	// 長い袖壁(type=SL, 内部 6): "HWD.LR." が左右。T/B は与えない。
	slBoth := base(SunbrkTypeSL)
	slBoth.Left, slBoth.Right = Float64Ptr(0.8), Float64Ptr(0.4)
	slLeft := base(SunbrkTypeSL)
	slLeft.Left = Float64Ptr(0.8)
	slRight := base(SunbrkTypeSL)
	slRight.Right = Float64Ptr(0.4)

	cases := []struct {
		label string
		def   SunbrkDef
		want  int
	}{
		{"S 左右", sBoth, 2},
		{"S 左のみ", sLeft, 3},
		{"S 右のみ", sRight, 4},
		{"SL 左右", slBoth, 6},
		{"SL 左のみ", slLeft, 7},
		{"SL 右のみ", slRight, 8},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			var snbk []*SNBK
			out := captureMsg(func(o msgOut) {
				buildSunbrk(liftedSunbrk(&SunbrkInput{Sunbreaks: []SunbrkDef{c.def}}), &snbk, o)
			})
			if strings.Contains(out, "<Snbkdata>") {
				t.Errorf("警告が出ている: %q", out)
			}
			if snbk[0].Type != c.want {
				t.Errorf("Type = %d, want %d", snbk[0].Type, c.want)
			}
		})
	}
}

// タイプに対して寸法の組み合わせが合っていないと入力エラーで止める
// (庇 type=H に B= を与えるなど。C版は警告して続ける)。
func TestBuildSunbrk_TypstrMismatchStops(t *testing.T) {
	// 一般の庇の正しいパターンは "HWDTLR."(B を与えない)
	d := SunbrkDef{
		Name: "BadEaves", Type: SunbrkTypeH,
		WindowHeight: Float64Ptr(1.8), WindowWidth: Float64Ptr(2.0),
		Depth: Float64Ptr(0.8), Top: Float64Ptr(0.2),
		Left: Float64Ptr(0.1), Right: Float64Ptr(0.1),
		Bottom: Float64Ptr(0.0), // これがあると "HWDTLRB" になり不一致
	}

	var snbk []*SNBK
	out, ee := captureMsgExit(t, func(o msgOut) {
		buildSunbrk(liftedSunbrk(&SunbrkInput{Sunbreaks: []SunbrkDef{d}}), &snbk, o)
	})
	if ee == nil || ee.Code != 1 {
		t.Fatalf("buildSunbrk(HWDTLRB) = %v, want *ExitError(1)", ee)
	}
	if !strings.Contains(out, "<Snbkdata>") || !strings.Contains(out, "BadEaves  type=1 HWDTLRB") {
		t.Errorf("寸法の組み合わせ不一致のメッセージが出ていない: %q", out)
	}

	// D を与えない(= "HW.TLR.")場合も止める
	d2 := d
	d2.Bottom, d2.Depth = nil, nil
	out, ee = captureMsgExit(t, func(o msgOut) {
		buildSunbrk(liftedSunbrk(&SunbrkInput{Sunbreaks: []SunbrkDef{d2}}), &snbk, o)
	})
	if ee == nil || !strings.Contains(out, "HW.TLR.") {
		t.Errorf("D 欠落で止まっていない: %v %q", ee, out)
	}

	// 袖壁で L も R も無い(C版は警告も出さず両側の袖壁として計算していた)
	d3 := SunbrkDef{
		Name: "BadSide", Type: SunbrkTypeS,
		WindowHeight: Float64Ptr(1.2), WindowWidth: Float64Ptr(1.5),
		Depth: Float64Ptr(0.6), Top: Float64Ptr(0.0), Bottom: Float64Ptr(0.0),
	}
	out, ee = captureMsgExit(t, func(o msgOut) {
		buildSunbrk(liftedSunbrk(&SunbrkInput{Sunbreaks: []SunbrkDef{d3}}), &snbk, o)
	})
	if ee == nil || !strings.Contains(out, "BadSide  type=2 HWDT..B") {
		t.Errorf("袖壁の L・R 欠落で止まっていない: %v %q", ee, out)
	}
}

// 不正なタイプ名と、先頭の日除けの type= 欠落は入力エラーで止める
// (C版は警告して、直前のタイプ・先頭ならタイプ 0 で続ける)。
func TestBuildSunbrk_InvalidOrMissingTypeStops(t *testing.T) {
	for _, tc := range []struct {
		name string
		def  SunbrkDef
		want string
	}{
		{"invalid", SunbrkDef{Name: "X", Type: "Z"}, "X `Z` is invalid"},
		{"reverse_only", SunbrkDef{Name: "X", Reverse: true}, "X `` is invalid"},
		{"missing", SunbrkDef{Name: "X", WindowHeight: Float64Ptr(1), WindowWidth: Float64Ptr(1), Depth: Float64Ptr(1)}, "X type= がありません"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var snbk []*SNBK
			out, ee := captureMsgExit(t, func(o msgOut) {
				buildSunbrk(liftedSunbrk(&SunbrkInput{Sunbreaks: []SunbrkDef{tc.def}}), &snbk, o)
			})
			if ee == nil || ee.Code != 1 {
				t.Fatalf("buildSunbrk = %v, want *ExitError(1)", ee)
			}
			if !strings.Contains(out, "<Snbkdata>") || !strings.Contains(out, tc.want) {
				t.Errorf("stdout does not contain %q: %q", tc.want, out)
			}
		})
	}
}

// C版 blinit.c の `type` は while ループの外側のローカル変数なので、
// `type=` を書かなかったエントリは**直前のエントリのタイプを引き継ぐ**。
// 一方 ksi は SNBK ごとに 0 に初期化されるので引き継がれない。
// この(意図的とは考えにくいが実挙動である)仕様を DTO 経由でも保つ。
func TestBuildSunbrk_TypeCarriesOverMatchesCVersion(t *testing.T) {
	const text = `SUNBRK
	A	type=H	window=H1.8xW2.0	D=0.8 T=0.2 L=0.1 R=0.1 ;
	B	window=H1.8xW2.0	D=0.8 T=0.2 L=0.1 R=0.1 ;
	C	type=-K	window=H1.2xW1.5	D=0.5 T=0.2 B=0.2 L=0.3 R=0.3 ;
	D	window=H1.2xW1.5	D=0.5 T=0.2 B=0.2 L=0.3 R=0.3 ;
*
`
	var snbk []*SNBK
	out := captureMsg(func(o msgOut) { Snbkdata(sunbrkSection(t, text), "SUNBRK", &snbk, o) })
	if strings.Contains(out, "<Snbkdata>") {
		t.Errorf("警告が出ている: %q", out)
	}

	want := []struct {
		name string
		typ  int
		ksi  int
	}{
		{"A", 1, 0},
		{"B", 1, 0}, // type= 省略 → 直前の 1 を引き継ぐ
		{"C", 9, 1},
		{"D", 9, 0}, // タイプは引き継ぐが反転指定は引き継がない
	}
	for i, w := range want {
		if snbk[i].Name != w.name || snbk[i].Type != w.typ || snbk[i].Ksi != w.ksi {
			t.Errorf("Snbk[%d] = {Name:%q Type:%d Ksi:%d}, want {%q %d %d}",
				i, snbk[i].Name, snbk[i].Type, snbk[i].Ksi, w.name, w.typ, w.ksi)
		}
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の []*SNBK が得られる。
func TestSunbrk_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Snbkdata(= parseSunbrk → buildSunbrk)
	var fromText []*SNBK
	Snbkdata(sunbrkSection(t, sunbrkSampleText), "SUNBRK", &fromText, stderrMsg())

	// (b) プログラマティック経路: 手で組んだ DTO → buildSunbrk
	var fromDTO []*SNBK
	buildSunbrk(liftedSunbrk(sunbrkSampleInput()), &fromDTO, stderrMsg())

	if diff := cmp.Diff(fromText, fromDTO); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で SNBK が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(fromText) != 6 {
		t.Fatalf("日除けの数 = %d, want 6", len(fromText))
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestSunbrkInput_JSONRoundTrip(t *testing.T) {
	orig := parseSunbrk(sunbrkSection(t, sunbrkSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back SunbrkInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ日除けが組める
	var fromOrig, fromBack []*SNBK
	buildSunbrk(liftedSunbrk(orig), &fromOrig, stderrMsg())
	buildSunbrk(liftedSunbrk(&back), &fromBack, stderrMsg())
	if diff := cmp.Diff(fromOrig, fromBack); diff != "" {
		t.Errorf("JSON 往復前後で SNBK が一致しない (-before +after):\n%s", diff)
	}
}
