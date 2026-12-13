// WALL セクションの DTO 層(dto_wall.go / blinit.go の parseWall・buildWall)のテスト。
//
// 検証したいこと:
//  1. parseWall: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildWall: **手で組んだ DTO** から内部モデル []*WALL が構築できること
//     (= プログラマティック経路が動く証拠)。カタログ参照版と、
//     カタログファイルなし(catalog=nil)で物性値を DTO に直接置く版の両方。
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の []*WALL が得られること
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// テキスト経路も必ず parseWall → buildWall を通るため、比較テストが
// そのまま DTO→構築 の検証になっている。
package eeslism

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// wallSection は WALL セクションを含むテキストから、
// Walldata / parseWall に渡すのと同じ *EeTokens を作る。
func wallSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "WALL" {
		t.Fatalf("wallSection: 先頭トークンが WALL ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な WALL セクション。
// 部位のみ指定(既定壁体)、部位+名前、部位指定なし、屋根/天井の層順反転、
// 分割数指定、厚さなしの層、PCM 参照、放射パネル `<P>`、
// 建材一体型空気集熱器 `<C>` + type/tra/Ksu... を一通り含む。
const wallSampleText = `WALL
	-E:Exwall	GPB-12  GWI16-66 AS2  PWD-12 ;
	-i		GPB-12  AS1  GPB-12 ;
	-c:C1FPCM	PWD(SBPCM_1)-2  PWD(SBPCM_1)-2  STL-3 ;
	-F:DOMA		C-120	SL-1500/3 ;
	-f:FloorPanel	WDB-12 <P> WDB-9 FPS-100 ;
	-R:SolarRoof	FPS-100 <C> GPB-12 type=A1 tra=0.8 Ksu=8.0 Ksd=4.0 fcu=0.5 fcd=0.5 t=50 Esu=0.9 Esd=0.9 ;
	Vir		Ei=1.0  Eo=1.0  CPR-0.1 ;
*
`

// wallSampleInput は wallSampleText と等価な DTO を手で組み立てたもの。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func wallSampleInput() *WallInput {
	return &WallInput{
		Walls: []WallDef{
			{Ble: "E", Name: "Exwall", Layers: []WallLayer{
				WallMaterialLayer("GPB", 12),
				WallMaterialLayer("GWI16", 66),
				WallResistanceLayer("AS2"),
				WallMaterialLayer("PWD", 12),
			}},
			{Ble: "i", Layers: []WallLayer{
				WallMaterialLayer("GPB", 12),
				WallResistanceLayer("AS1"),
				WallMaterialLayer("GPB", 12),
			}},
			{Ble: "c", Name: "C1FPCM", Layers: []WallLayer{
				WallMaterialLayer("PWD", 2).WithPCM("SBPCM", 1),
				WallMaterialLayer("PWD", 2).WithPCM("SBPCM", 1),
				WallMaterialLayer("STL", 3),
			}},
			{Ble: "F", Name: "DOMA", Layers: []WallLayer{
				WallMaterialLayer("C", 120),
				WallDividedLayer("SL", 1500, 3),
			}},
			{Ble: "f", Name: "FloorPanel", Layers: []WallLayer{
				WallMaterialLayer("WDB", 12),
				WallPanelLayer(),
				WallMaterialLayer("WDB", 9),
				WallMaterialLayer("FPS", 100),
			}},
			{Ble: "R", Name: "SolarRoof",
				ColType: "A1",
				Tra:     Float64Ptr(0.8),
				Ksu:     Float64Ptr(8.0),
				Ksd:     Float64Ptr(4.0),
				Fcu:     Float64Ptr(0.5),
				Fcd:     Float64Ptr(0.5),
				Esu:     Float64Ptr(0.9),
				Esd:     Float64Ptr(0.9),

				AirLayerThickness: Float64Ptr(50),
				Layers: []WallLayer{
					WallMaterialLayer("FPS", 100),
					WallPanelLayer(),
					WallMaterialLayer("GPB", 12),
				}},
			{Name: "Vir", Ei: Float64Ptr(1.0), Eo: Float64Ptr(1.0), Layers: []WallLayer{
				WallMaterialLayer("CPR", 0.1),
			}},
		},
	}
}

// wallSampleCatalog は wallSampleText が参照する材料のカタログ。
// 値は Base/wbmlist.efl と同じ意味(熱伝導率 [W/mK]、容積比熱 [kJ/m3K])。
func wallSampleCatalog() []WallMaterial {
	return []WallMaterial{
		{Code: "ali", Cond: 9.3, Cro: 0.0},
		{Code: "alo", Cond: 23.0, Cro: 0.0},
		{Code: "GPB", Cond: 0.221, Cro: 830.0},
		{Code: "GWI16", Cond: 0.045, Cro: 13.0},
		{Code: "AS1", Cond: 0.09, Cro: 0.0},
		{Code: "AS2", Cond: 0.18, Cro: 0.0},
		{Code: "PWD", Cond: 0.16, Cro: 720.0},
		{Code: "STL", Cond: 53.0, Cro: 3759.0},
		{Code: "C", Cond: 1.6, Cro: 1896.0},
		{Code: "SL", Cond: 1.05, Cro: 3340.0},
		{Code: "WDB", Cond: 0.19, Cro: 716.0},
		{Code: "FPS", Cond: 0.037, Cro: 25.0},
		{Code: "CPR", Cond: 370.0, Cro: 3144.0},
	}
}

// --------------------------------------------------------------------
// 1. parseWall: トークン列 → DTO
// --------------------------------------------------------------------

func TestParseWall(t *testing.T) {
	got := parseWall(wallSection(t, wallSampleText), stderrMsg())

	if diff := cmp.Diff(wallSampleInput(), got); diff != "" {
		t.Errorf("parseWall() の DTO が期待と異なる (-want +got):\n%s", diff)
	}
}

func TestParseWallLayer(t *testing.T) {
	cases := []struct {
		token string
		want  WallLayer
	}{
		{"RC-150", WallMaterialLayer("RC", 150)},
		{"SL-1500/3", WallDividedLayer("SL", 1500, 3)},
		{"AS1", WallResistanceLayer("AS1")},
		{"<P>", WallPanelLayer()},
		{"<C>", WallPanelLayer()},
		{"<P>:80.3", WallPanelLayerEff(80.3)},
		{"GPB(PCMtest_0.5)-12", WallMaterialLayer("GPB", 12).WithPCM("PCMtest", 0.5)},
		{"haspeePWD(SBPCM_1)-2", WallMaterialLayer("haspeePWD", 2).WithPCM("SBPCM", 1)},
		// 厚さのない層にも PCM は書ける(字句解釈上)
		{"AS1(PCMtest_0.2)", WallResistanceLayer("AS1").WithPCM("PCMtest", 0.2)},
		// C版と同じく "alo"/"ali" もいったん層として読む(捨てるのは buildWall)
		{"alo", WallResistanceLayer("alo")},
	}
	for _, c := range cases {
		t.Run(c.token, func(t *testing.T) {
			if diff := cmp.Diff(c.want, parseWallLayer(c.token, stderrMsg())); diff != "" {
				t.Errorf("parseWallLayer(%q) (-want +got):\n%s", c.token, diff)
			}
		})
	}
}

// パネル熱通過有効度の書き方に対する C版 blinit.c の解釈を固定する回帰テスト。
//
//	st = &layer[jj][0] + 3;
//	if (*st == ':') Wa->effpnl = atof(st + 1); else Wa->effpnl = 0.7;
//
// C版はトークンの**4文字目**(添字3)を見るので、
//   - `<P>:80.3` … 添字3が ':' → atof("80.3") = 80.3
//   - `<P:80.3>` … 添字3が '8' → 効率指定ではないので既定値
//   - `<P>` / `<C>` … 添字3が '\0' → 既定値
//
// Go版は添字2を見ていたため `<P>:80.3` が既定値になり、`<P:80.3>` は
// ParseFloat("80.3>") に失敗して panic していた。
func TestParseWallLayer_PanelEfficiencyMatchesCVersion(t *testing.T) {
	cases := []struct {
		token string
		want  *float64 // nil = 指定なし(buildWall で 0.7 になる)
	}{
		{"<P>:80.3", Float64Ptr(80.3)},
		{"<P>:0.8", Float64Ptr(0.8)},
		{"<P:80.3>", nil}, // C版は効率指定とみなさない(panic もしない)
		{"<P>", nil},
		{"<C>", nil},
		{"<P", nil}, // C版が '\0' を読む位置。Go では範囲外参照を避ける
	}
	for _, c := range cases {
		t.Run(c.token, func(t *testing.T) {
			got := parseWallLayer(c.token, stderrMsg())
			if !got.Panel {
				t.Fatalf("parseWallLayer(%q).Panel = false, want true", c.token)
			}
			if diff := cmp.Diff(c.want, got.PanelEfficiency); diff != "" {
				t.Errorf("PanelEfficiency (-want +got):\n%s", diff)
			}
		})
	}

	// buildWall まで通したときの WALL.effpnl
	in := &WallInput{
		Materials: []WallMaterial{{Code: "ali", Cond: 9.3}, {Code: "RC", Cond: 1.6, Cro: 1896.0}},
		Walls: []WallDef{
			{Ble: "f", Name: "A", Layers: []WallLayer{
				WallMaterialLayer("RC", 100), parseWallLayer("<P>:0.8", stderrMsg()),
			}},
			{Ble: "f", Name: "B", Layers: []WallLayer{
				WallMaterialLayer("RC", 100), parseWallLayer("<P:0.8>", stderrMsg()),
			}},
		},
	}
	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(in, nil), nil, &walls, &dfwl, nil, stderrMsg())

	if walls[0].effpnl != 0.8 {
		t.Errorf("`<P>:0.8` の effpnl = %v, want 0.8", walls[0].effpnl)
	}
	if walls[1].effpnl != 0.7 {
		t.Errorf("`<P:0.8>` の effpnl = %v, want 0.7 (既定値)", walls[1].effpnl)
	}
}

// 最大出力温度係数のキーは C版 blinit.c の strncmp(s,"apmax",5) に合わせて
// `apmax=`。Go版は `apamax=` という綴りになっていた。
func TestParseWall_ApmaxKeyMatchesCVersion(t *testing.T) {
	var in *WallInput
	out := captureMsg(func(o msgOut) {
		in = parseWall(wallSection(t, "WALL\n\t-R:PVRoof apmax=-0.41 ap=8.0 RC-100 ;\n*\n"), o)
	})
	if strings.Contains(out, "<Walldata>") {
		t.Errorf("`apmax=` が未知キー扱いされている: %q", out)
	}

	wd := in.Walls[0]
	if wd.Apmax == nil || *wd.Apmax != -0.41 {
		t.Errorf("Apmax = %v, want -0.41", wd.Apmax)
	}
	// C版は "apmax" を "ap" より先に判定するので、両者は混同されない
	if wd.Ap == nil || *wd.Ap != 8.0 {
		t.Errorf("Ap = %v, want 8.0", wd.Ap)
	}

	// buildWall まで通すと PVWALLCAT に入る(既定値 -0.41 / 10.0 を上書きする)
	in.Materials = []WallMaterial{{Code: "ali", Cond: 9.3}, {Code: "RC", Cond: 1.6, Cro: 1896.0}}
	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(in, nil), nil, &walls, &dfwl, nil, stderrMsg())
	if walls[0].PVwallcat.Apmax != -0.41 || walls[0].PVwallcat.Ap != 8.0 {
		t.Errorf("PVwallcat: Apmax=%v Ap=%v", walls[0].PVwallcat.Apmax, walls[0].PVwallcat.Ap)
	}

	// 旧綴り `apamax=` は C版に無いキーなので、未知キーとして警告される
	out = captureMsg(func(o msgOut) {
		in = parseWall(wallSection(t, "WALL\n\t-R:PVRoof apamax=-0.41 RC-100 ;\n*\n"), o)
	})
	if !strings.Contains(out, "<Walldata>") || !strings.Contains(out, "apamax=-0.41") {
		t.Errorf("旧綴り `apamax=` は未知キーとして警告されるべき: %q", out)
	}
	if in.Walls[0].Apmax != nil {
		t.Errorf("旧綴り `apamax=` で Apmax が設定されている: %v", in.Walls[0].Apmax)
	}
}

// 部位コード・壁体名の3通りの書き方。
// 名前のない `-<ble>` はその部位の既定壁体を意味する(DFWL への登録は buildWall)。
func TestParseWall_BleAndName(t *testing.T) {
	in := parseWall(wallSection(t, "WALL\n\t-E:Ex\tRC-150 ;\n\t-i\tRC-150 ;\n\tPlain\tRC-150 ;\n*\n"), stderrMsg())

	want := []struct{ ble, name string }{{"E", "Ex"}, {"i", ""}, {"", "Plain"}}
	if len(in.Walls) != len(want) {
		t.Fatalf("壁体数 = %d, want %d", len(in.Walls), len(want))
	}
	for i, w := range want {
		if in.Walls[i].Ble != w.ble || in.Walls[i].Name != w.name {
			t.Errorf("Walls[%d] = {Ble:%q Name:%q}, want {Ble:%q Name:%q}",
				i, in.Walls[i].Ble, in.Walls[i].Name, w.ble, w.name)
		}
	}
}

// 同一行に同じキーが複数回書かれた場合。
// C版 blinit.c は逐次代入なので後勝ちで、DTO もキーごとに1フィールドなので後勝ち。
// EXSRF の alo= のような「DTO では表せない中間状態」は WALL には生じない。
// 層(`<P>` を含む)は順序付きリストなので、重複してもそのまま保持できる。
func TestParseWall_DuplicateKeyIsLastWins(t *testing.T) {
	in := parseWall(wallSection(t, "WALL\n\t-E:Dup Ei=0.8 Ei=0.5 RC-150 <P> RC-100 <C> ;\n*\n"), stderrMsg())

	wd := in.Walls[0]
	if wd.Ei == nil || *wd.Ei != 0.5 {
		t.Errorf("Ei = %v, want 0.5 (後勝ち)", wd.Ei)
	}
	want := []WallLayer{
		WallMaterialLayer("RC", 150),
		WallPanelLayer(),
		WallMaterialLayer("RC", 100),
		WallPanelLayer(),
	}
	if diff := cmp.Diff(want, wd.Layers); diff != "" {
		t.Errorf("重複した <P> も含めて層は順序どおり保持されるべき (-want +got):\n%s", diff)
	}
}

// 未知のキー(既存の比較ケース qmeas にある `Kpm=0.05`)は
// C版と同様に警告を出して読み飛ばす。DTO には残らない。
func TestParseWall_UnknownKeyIsSkipped(t *testing.T) {
	var in *WallInput
	out := captureMsg(func(o msgOut) {
		in = parseWall(wallSection(t, "WALL\n\t-F:Floor GPB-12 Kpm=0.05 ;\n*\n"), o)
	})

	if !strings.Contains(out, "<Walldata>") || !strings.Contains(out, "Kpm=0.05") {
		t.Errorf("未知キーの警告が出ていない: %q", out)
	}
	want := []WallDef{{Ble: "F", Name: "Floor", Layers: []WallLayer{WallMaterialLayer("GPB", 12)}}}
	if diff := cmp.Diff(want, in.Walls); diff != "" {
		t.Errorf("未知キー以外は読めているべき (-want +got):\n%s", diff)
	}
}

// 材料定義リスト(wbmlist.efl)のパーサ。
func TestParseWbmlist(t *testing.T) {
	const text = `!	部材リスト
RC	1.600E+00	1.896E+03	!	コンクリート

ali	9.300E+00	0.000E+00	!	内表面熱伝達率
*
IGNORED	1.0	1.0
`
	want := []WallMaterial{
		{Code: "RC", Cond: 1.6, Cro: 1896.0},
		{Code: "ali", Cond: 9.3, Cro: 0.0},
	}
	if diff := cmp.Diff(want, parseWbmlist(text, stderrMsg())); diff != "" {
		t.Errorf("parseWbmlist() (-want +got):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 2. buildWall: 手で組んだ DTO → []*WALL
// --------------------------------------------------------------------

func TestBuildWall_FromHandWrittenDTO(t *testing.T) {
	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(wallSampleInput(), wallSampleCatalog()), nil, &walls, &dfwl, nil, stderrMsg())

	if len(walls) != 7 {
		t.Fatalf("壁体数 = %d, want 7", len(walls))
	}

	// (a) 外壁: 名前・部位・層構成(先頭に "ali" が自動挿入される)
	ex := walls[0]
	if ex.name != "Exwall" || ex.ble != BLE_ExternalWall {
		t.Errorf("walls[0]: name=%q ble=%c", ex.name, ex.ble)
	}
	gotCodes := make([]string, len(ex.welm))
	for i, w := range ex.welm {
		gotCodes[i] = w.Code
	}
	wantCodes := []string{"ali", "GPB", "GWI16", "AS2", "PWD"}
	if diff := cmp.Diff(wantCodes, gotCodes); diff != "" {
		t.Errorf("walls[0].welm の材料コード (-want +got):\n%s", diff)
	}
	// 厚さは mm → m に変換される。厚さなしの層(AS2)は L=0 で熱抵抗が 1/λ になる。
	if ex.welm[1].L != 0.012 || ex.welm[3].L != 0.0 {
		t.Errorf("walls[0] の厚さ: GPB=%v AS2=%v", ex.welm[1].L, ex.welm[3].L)
	}
	if math.Abs(ex.R[3]-1.0/0.18) > 1e-12 {
		t.Errorf("厚さなしの層の熱抵抗 = %v, want 1/0.18", ex.R[3])
	}
	// 容積比熱は kJ/m3K → J/m3K に変換される
	if ex.welm[1].Cro != 830.0*1000.0 {
		t.Errorf("walls[0].welm[1].Cro = %v, want %v", ex.welm[1].Cro, 830.0*1000.0)
	}
	// 既定値: Ei/Eo=0.9, as=0.7
	if ex.Ei != 0.9 || ex.Eo != 0.9 || ex.as != 0.7 {
		t.Errorf("既定値が適用されていない: Ei=%v Eo=%v as=%v", ex.Ei, ex.Eo, ex.as)
	}

	// (b) 部位のみ指定の壁体は DFWL に登録される
	if dfwl.i != 1 {
		t.Errorf("dfwl.i = %d, want 1 (`-i` は2番目の壁体)", dfwl.i)
	}
	if dfwl.E != 0 || dfwl.R != 0 {
		// `-E:Exwall` / `-R:SolarRoof` は名前つきなので既定壁体にはならない(初期値のまま)
		t.Errorf("名前つきの壁体が既定壁体として登録されている: E=%d R=%d", dfwl.E, dfwl.R)
	}

	// (c) 天井(c)は層順が反転する: 入力 PWD, PWD, STL → 室内側から STL, PWD, PWD
	ceil := walls[2]
	if ceil.welm[1].Code != "STL" || ceil.welm[2].Code != "PWD" || ceil.welm[3].Code != "PWD" {
		t.Errorf("天井の層順が反転していない: %v", ceil.welm)
	}

	// (d) 分割数: `SL-1500/3` は内部分割数 ND=2、`C-120` は自動で ND=1
	doma := walls[3]
	if doma.welm[1].ND != 1 {
		t.Errorf("C-120 の内部分割数 = %d, want 1 (自動)", doma.welm[1].ND)
	}
	if doma.welm[2].ND != 2 {
		t.Errorf("SL-1500/3 の内部分割数 = %d, want 2 (=3-1)", doma.welm[2].ND)
	}

	// (e) 放射パネル: <P> の位置が Ip、効率の既定値は 0.7、壁種別は P
	panel := walls[4]
	if panel.Ip != 1 || panel.effpnl != 0.7 || panel.WallType != WallType_P {
		t.Errorf("放射パネル: Ip=%d effpnl=%v WallType=%c", panel.Ip, panel.effpnl, panel.WallType)
	}

	// (f) 建材一体型空気集熱器: tra>0 なので WallType=C、総合熱貫流率が計算される
	col := walls[5]
	if col.WallType != WallType_C {
		t.Errorf("集熱器の WallType = %c, want %c", col.WallType, WallType_C)
	}
	if col.Kcu != 0.5*8.0 || col.Kcd != 0.5*4.0 || col.Kc != 6.0 {
		t.Errorf("集熱器の熱貫流率: Kcu=%v Kcd=%v Kc=%v", col.Kcu, col.Kcd, col.Kc)
	}
	if col.air_layer_t != 0.05 {
		t.Errorf("通気層の厚さ = %v [m], want 0.05 (t=50 [mm])", col.air_layer_t)
	}
	// 屋根なので層順が反転し、<C> は反転後の並びで数えた位置になる
	if col.welm[1].Code != "GPB" || col.welm[2].Code != "FPS" || col.Ip != 1 {
		t.Errorf("屋根集熱器の層: %v Ip=%d", col.welm, col.Ip)
	}

	// (g) 部位指定なしの壁体、Ei/Eo の明示指定
	vir := walls[6]
	if vir.ble != ' ' || vir.name != "Vir" || vir.Ei != 1.0 || vir.Eo != 1.0 {
		t.Errorf("walls[6]: ble=%q name=%q Ei=%v Eo=%v", vir.ble, vir.name, vir.Ei, vir.Eo)
	}
}

// 材料カタログを一切使わず(catalog=nil)、DTO に物性値を直接書くだけで
// 壁体が組めること。プログラマティック利用者がカタログファイルに
// 依存しないで済むことの実証。
func TestBuildWall_WithoutCatalog(t *testing.T) {
	in := &WallInput{
		// 物性値を DTO に直接持たせる(wbmlist.efl は読まない)。
		// 室内側先頭には "ali" 層が自動挿入されるので、"ali" も定義しておく。
		Materials: []WallMaterial{
			{Code: "ali", Cond: 9.3, Cro: 0.0},
			{Code: "myConcrete", Cond: 1.6, Cro: 1896.0},
			{Code: "myInsulation", Cond: 0.04, Cro: 13.0},
		},
		Walls: []WallDef{
			{Ble: "E", Name: "HandMade", Layers: []WallLayer{
				WallMaterialLayer("myConcrete", 150),
				WallMaterialLayer("myInsulation", 100),
			}},
		},
	}

	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(in, nil /* カタログファイルなし */), nil, &walls, &dfwl, nil, stderrMsg())

	if len(walls) != 1 {
		t.Fatalf("壁体数 = %d, want 1", len(walls))
	}
	w := walls[0]

	// 物性が DTO 内蔵カタログから解決されている
	if w.welm[1].Cond != 1.6 || w.welm[1].Cro != 1896.0*1000.0 {
		t.Errorf("myConcrete の物性: Cond=%v Cro=%v", w.welm[1].Cond, w.welm[1].Cro)
	}

	// 熱抵抗・熱容量が計算できている
	// (ali は表面熱伝達率なので Rwall/CAPwall には算入されない)
	wantRwall := 0.150/1.6 + 0.100/0.04
	if math.Abs(w.Rwall-wantRwall) > 1e-12 {
		t.Errorf("Rwall = %v, want %v", w.Rwall, wantRwall)
	}
	wantCAP := 1896.0*1000.0*0.150 + 13.0*1000.0*0.100
	if math.Abs(w.CAPwall-wantCAP) > 1e-6 {
		t.Errorf("CAPwall = %v, want %v", w.CAPwall, wantCAP)
	}
	// 節点への展開(Walli)まで済んでいる: ali(1) + 150mm(ND=2→3) + 100mm(ND=1→2)
	if w.M != 5 {
		t.Errorf("節点数 M = %d, want 5", w.M)
	}
	if len(w.res) != w.M+3 || len(w.cap) != w.M+3 {
		t.Errorf("res/cap の長さ = %d/%d", len(w.res), len(w.cap))
	}
}

// DTO 内蔵カタログは buildWall の引数 catalog より優先される。
func TestBuildWall_InlineMaterialsOverrideCatalog(t *testing.T) {
	in := &WallInput{
		Materials: []WallMaterial{{Code: "RC", Cond: 2.0, Cro: 2000.0}},
		Walls: []WallDef{
			{Name: "W", Layers: []WallLayer{WallMaterialLayer("RC", 100)}},
		},
	}
	catalog := []WallMaterial{
		{Code: "ali", Cond: 9.3},
		{Code: "RC", Cond: 1.6, Cro: 1896.0},
	}

	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(in, catalog), nil, &walls, &dfwl, nil, stderrMsg())

	if walls[0].welm[1].Cond != 2.0 {
		t.Errorf("RC.Cond = %v, want 2.0 (DTO 内蔵カタログが優先)", walls[0].welm[1].Cond)
	}
}

// PCM は DTO では**名前**で参照し、buildWall(→Walli)が PCM のリストから引き当てる。
func TestBuildWall_PCMNameResolution(t *testing.T) {
	pcmA := &PCM{Name: "PCMa"}
	pcmB := &PCM{Name: "PCMb"}

	in := &WallInput{
		Materials: []WallMaterial{
			{Code: "ali", Cond: 9.3},
			{Code: "GPB", Cond: 0.221, Cro: 830.0},
		},
		Walls: []WallDef{
			{Ble: "i", Name: "PCMwall", Layers: []WallLayer{
				WallMaterialLayer("GPB", 12).WithPCM("PCMb", 0.5),
				WallMaterialLayer("GPB", 12),
				// 定義されていない PCM 名。C版と同様にエラーにはならず、
				// PCM は nil のまま含有率だけが設定される。
				WallMaterialLayer("GPB", 12).WithPCM("Unknown", 0.25),
			}},
		},
	}

	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(in, nil), nil, &walls, &dfwl, []*PCM{pcmA, pcmB}, stderrMsg())

	w := walls[0]
	if !w.PCMflg {
		t.Error("PCM を含む壁体では PCMflg が true であるべき")
	}
	if w.PCM[1] != pcmB {
		t.Errorf("welm[1] の PCM = %v, want PCMb", w.PCM[1])
	}
	if w.PCMrate[1] != 0.5 {
		t.Errorf("welm[1] の含有率 = %v, want 0.5", w.PCMrate[1])
	}
	if w.PCM[2] != nil || w.PCMrate[2] != FNAN {
		t.Errorf("PCM なしの層: PCM=%v rate=%v", w.PCM[2], w.PCMrate[2])
	}
	if w.PCM[3] != nil || w.PCMrate[3] != 0.25 {
		t.Errorf("未定義の PCM 名の層: PCM=%v rate=%v (want nil, 0.25)", w.PCM[3], w.PCMrate[3])
	}
	// 節点への展開でも PCM が引き継がれている(ali=1節点、GPB-12 は ND=0 なので1節点)
	if w.PCMLyr[1] != pcmB || w.PCMrateLyr[1] != 0.5 {
		t.Errorf("節点1の PCM = %v rate=%v", w.PCMLyr[1], w.PCMrateLyr[1])
	}
}

// 放射パネルの発熱面位置と熱通過有効度。
// 発熱面位置が複数書かれた場合は C版と同じく最後のものが有効になる。
func TestBuildWall_PanelPositionAndEfficiency(t *testing.T) {
	in := &WallInput{
		Materials: []WallMaterial{{Code: "ali", Cond: 9.3}, {Code: "RC", Cond: 1.6, Cro: 1896.0}},
		Walls: []WallDef{
			{Ble: "f", Name: "Eff", Layers: []WallLayer{
				WallMaterialLayer("RC", 100),
				WallPanelLayerEff(0.85),
				WallMaterialLayer("RC", 100),
			}},
			{Ble: "f", Name: "Twice", Layers: []WallLayer{
				WallMaterialLayer("RC", 100),
				WallPanelLayer(),
				WallMaterialLayer("RC", 100),
				WallPanelLayerEff(0.85),
			}},
		},
	}
	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(in, nil), nil, &walls, &dfwl, nil, stderrMsg())

	if walls[0].Ip != 1 || walls[0].effpnl != 0.85 {
		t.Errorf("Eff: Ip=%d effpnl=%v, want 1, 0.85", walls[0].Ip, walls[0].effpnl)
	}
	if walls[1].Ip != 2 || walls[1].effpnl != 0.85 {
		t.Errorf("Twice: Ip=%d effpnl=%v, want 2, 0.85 (後勝ち)", walls[1].Ip, walls[1].effpnl)
	}
}

// 層として書かれた "alo"/"ali" は C版と同様に読み飛ばされる。
func TestBuildWall_AliAloLayersAreDropped(t *testing.T) {
	in := &WallInput{
		Materials: []WallMaterial{{Code: "ali", Cond: 9.3}, {Code: "RC", Cond: 1.6, Cro: 1896.0}},
		Walls: []WallDef{
			{Name: "W", Layers: []WallLayer{
				WallResistanceLayer("ali"),
				WallMaterialLayer("RC", 100),
				WallResistanceLayer("alo"),
			}},
		},
	}
	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(in, nil), nil, &walls, &dfwl, nil, stderrMsg())

	if len(walls[0].welm) != 2 || walls[0].welm[1].Code != "RC" {
		t.Errorf("welm = %v, want [ali RC] (層として書いた ali/alo は無視される)", walls[0].welm)
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の []*WALL が得られる。
func TestWall_TextAndProgrammaticPathsAgree(t *testing.T) {
	// 材料カタログのテキスト(wbmlist.efl 相当)を、手組み用のカタログから作る
	var sb strings.Builder
	for _, m := range wallSampleCatalog() {
		sb.WriteString(m.Code)
		sb.WriteString("\t")
		sb.WriteString(strconv.FormatFloat(m.Cond, 'g', -1, 64))
		sb.WriteString("\t")
		sb.WriteString(strconv.FormatFloat(m.Cro, 'g', -1, 64))
		sb.WriteString("\t!\tcomment\n")
	}
	sb.WriteString("*\n")

	pcm := []*PCM{{Name: "SBPCM"}}

	// (a) テキスト経路: Walldata(= parseWall → buildWall)
	var fromText []*WALL
	dfwlText := DFWL{}
	Walldata(wallSection(t, wallSampleText), sb.String(), &fromText, &dfwlText, pcm, stderrMsg())

	// (b) プログラマティック経路: 手で組んだ DTO → buildWall
	var fromDTO []*WALL
	dfwlDTO := DFWL{}
	buildWall(liftedWall(wallSampleInput(), wallSampleCatalog()), nil, &fromDTO, &dfwlDTO, pcm, stderrMsg())

	if diff := cmp.Diff(fromText, fromDTO, cmp.AllowUnexported(WALL{}, PCM{}, PCMPARAM{}, CHARTABLE{})); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で WALL が一致しない (-text +dto):\n%s", diff)
	}
	if dfwlText != dfwlDTO {
		t.Errorf("DFWL が一致しない: text=%+v dto=%+v", dfwlText, dfwlDTO)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(fromText) != 7 {
		t.Fatalf("壁体数 = %d, want 7", len(fromText))
	}
	if !fromText[2].PCMflg || fromText[2].PCM[3] != pcm[0] {
		t.Errorf("PCM の名前解決が効いていない: PCMflg=%v", fromText[2].PCMflg)
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestWallInput_JSONRoundTrip(t *testing.T) {
	orig := parseWall(wallSection(t, wallSampleText), stderrMsg())
	orig.Materials = wallSampleCatalog() // カタログ内蔵の DTO も往復できること

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back WallInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ壁体が組める
	var fromOrig, fromBack []*WALL
	d1, d2 := DFWL{}, DFWL{}
	buildWall(liftedWall(orig, nil), nil, &fromOrig, &d1, nil, stderrMsg())
	buildWall(liftedWall(&back, nil), nil, &fromBack, &d2, nil, stderrMsg())
	if diff := cmp.Diff(fromOrig, fromBack, cmp.AllowUnexported(WALL{})); diff != "" {
		t.Errorf("JSON 往復前後で WALL が一致しない (-before +after):\n%s", diff)
	}
}
