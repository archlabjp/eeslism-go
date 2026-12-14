// EXSRF セクションの DTO 層(dto_exsrf.go / eebslib.go の parseExsrf・buildExsrf)のテスト。
//
// 検証したいこと:
//  1. parseExsrf: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildExsrf: **手で組んだ DTO** から内部モデル EXSFS が構築できること
//     (= プログラマティック経路が動く証拠)
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の EXSFS が得られること
//
// C版との数値一致は tests/comparison の 97 ケース(TestCompar*)が担保する。
// テキスト経路も必ず parseExsrf → buildExsrf を通るため、比較テストが
// そのまま DTO→構築 の検証になっている。
package eeslism

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// exsrfSection は EXSRF セクションを含むテキストから、
// Exsfdata / parseExsrf に渡すのと同じ *EeTokens を作る。
func exsrfSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "EXSRF" {
		t.Fatalf("exsrfSection: 先頭トークンが EXSRF ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な EXSRF セクション。
// 相対方位角(+/-/偏角なし)、傾斜角、面ごとの反射率、面ごとの alo、
// 特殊名 Hor / EarthSf、地中面 Z を一通り含む。
const exsrfSampleText = `EXSRF
	r=0.1 ;
	south   a=0.   alo=25 ;
	west    a=south+90.0 alo=25 ;
	east    a=south-90.0 alo=Calc ;
	sroof   a=south t=24.2 r=0.15 ;
	Hor     alo=23.3 ;
	EarthSf ;
	earth   Z=1.5 d=0.5e-6 ;
*
`

// exsrfSampleInput は exsrfSampleText と等価な DTO を手で組み立てたもの。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func exsrfSampleInput() *ExsrfInput {
	return &ExsrfInput{
		GroundReflectance: 0.1,
		Surfaces: []ExsrfSurface{
			{Name: "south", Azimuth: AzimuthDeg(0.0), Alo: AloValue(25)},
			{Name: "west", Azimuth: AzimuthFrom("south", 90.0), Alo: AloValue(25)},
			{Name: "east", Azimuth: AzimuthFrom("south", -90.0), Alo: AloCalc()},
			{Name: "sroof", Azimuth: AzimuthFrom("south", 0.0),
				Tilt: Float64Ptr(24.2), GroundReflectance: Float64Ptr(0.15)},
			{Name: "Hor", Alo: AloValue(23.3)},
			{Name: "EarthSf"},
			{Name: "earth", GroundDepth: Float64Ptr(1.5), SoilDiffusivity: Float64Ptr(0.5e-6)},
		},
	}
}

// --------------------------------------------------------------------
// 1. parseExsrf: トークン列 → DTO
// --------------------------------------------------------------------

func TestParseExsrf(t *testing.T) {
	got := parseExsrf(exsrfSection(t, exsrfSampleText), stderrMsg())

	if diff := cmp.Diff(exsrfSampleInput(), got); diff != "" {
		t.Errorf("parseExsrf() の DTO が期待と異なる (-want +got):\n%s", diff)
	}
}

func TestParseExsrf_AloDefault(t *testing.T) {
	cases := []struct {
		name string
		head string
		want AloSpec
	}{
		{"未指定", "r=0.2 ;", AloSpec{}},
		{"数値", "alo=25.5 ;", AloValue(25.5)},
		{"Calc", "alo=Calc ;", AloCalc()},
		{"名前", "alo=aloSch ;", AloRef("aloSch")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := parseExsrf(exsrfSection(t, "EXSRF\n\t"+c.head+"\n\tsouth a=0 ;\n*\n"), stderrMsg())
			if diff := cmp.Diff(c.want, in.AloDefault); diff != "" {
				t.Errorf("AloDefault (-want +got):\n%s", diff)
			}
			if len(in.Surfaces) != 1 || in.Surfaces[0].Name != "south" {
				t.Errorf("既定値行の後の外表面が読めていない: %+v", in.Surfaces)
			}
		})
	}
}

// 全体設定(alo=・r=)は先頭行に限らない。C版 Exsfdata は外表面名の位置に alo=・r= が来たら
// 既定値を書き換え、外表面は定義した時点の既定値を持つ。先頭行が外表面でもよい。
// (L1_basic/exsrf_alo_calc の比較ケースと、C版で同じ出力になることを確かめた入力)
func TestParseExsrf_GlobalSettingsAnywhere(t *testing.T) {
	cases := []struct {
		name string
		text string
		want *ExsrfInput
	}{
		{"先頭行が外表面", "south a=0 ;\n\tnorth a=180 ;",
			&ExsrfInput{Surfaces: []ExsrfSurface{
				{Name: "south", Azimuth: AzimuthDeg(0)},
				{Name: "north", Azimuth: AzimuthDeg(180)},
			}}},
		{"2行目の alo=Calc", "r=0.2 ;\n\talo=Calc ;\n\tsouth a=0 ;",
			&ExsrfInput{GroundReflectance: 0.2, AloDefault: AloCalc(), Surfaces: []ExsrfSurface{
				{Name: "south", Azimuth: AzimuthDeg(0)},
			}}},
		{"外表面の後の全体設定は後の外表面だけに効く",
			"south a=0 ;\n\tHor ;\n\tr=0.3 ;\n\talo=aloSch ;\n\twest a=270 alo=Calc ;\n\talo=12 ;\n\teast a=90 ;",
			&ExsrfInput{GroundReflectance: 0.3, AloDefault: AloValue(12), Surfaces: []ExsrfSurface{
				{Name: "south", Azimuth: AzimuthDeg(0), GroundReflectance: Float64Ptr(0), Alo: AloValue(ALO)},
				{Name: "Hor", Alo: AloValue(ALO)},
				{Name: "west", Azimuth: AzimuthDeg(270), Alo: AloRef("aloSch")},
				{Name: "east", Azimuth: AzimuthDeg(90)},
			}}},
		{"スケジュールの後の全体の alo=Calc は既定値を変えない",
			"alo=aloSch ;\n\tsouth a=0 ;\n\talo=Calc ;\n\tnorth a=180 ;",
			&ExsrfInput{AloDefault: AloRef("aloSch"), Surfaces: []ExsrfSurface{
				{Name: "south", Azimuth: AzimuthDeg(0)},
				{Name: "north", Azimuth: AzimuthDeg(180)},
			}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := parseExsrf(exsrfSection(t, "EXSRF\n\t"+c.text+"\n*\n"), stderrMsg())
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("parseExsrf() (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseExsrf_Azimuth(t *testing.T) {
	cases := []struct {
		token string
		want  Azimuth
	}{
		{"a=0.", AzimuthDeg(0.0)},
		{"a=-90", AzimuthDeg(-90.0)},
		{"a=180.0", AzimuthDeg(180.0)},
		{"a=south", AzimuthFrom("south", 0.0)},
		{"a=south+90.0", AzimuthFrom("south", 90.0)},
		{"a=south-90.0", AzimuthFrom("south", -90.0)},
	}
	for _, c := range cases {
		t.Run(c.token, func(t *testing.T) {
			in := parseExsrf(exsrfSection(t, "EXSRF\n\tr=0 ;\n\tx "+c.token+" ;\n*\n"), stderrMsg())
			if diff := cmp.Diff(c.want, in.Surfaces[0].Azimuth); diff != "" {
				t.Errorf("Azimuth (-want +got):\n%s", diff)
			}
		})
	}
}

// 未知のキー(既存の比較ケース solar_collector / pump_pipe にある `w=30.0`)は
// C版と同様に警告を出して読み飛ばす。DTO には残らない。
func TestParseExsrf_UnknownKeyIsSkipped(t *testing.T) {
	var in *ExsrfInput
	out := captureMsg(func(o msgOut) {
		in = parseExsrf(exsrfSection(t, "EXSRF\n\tr=0.2 ;\n\tCollSurf a=0.0 w=30.0 ;\n*\n"), o)
	})

	if !strings.Contains(out, "<Exsfdata>") || !strings.Contains(out, "w=30.0") {
		t.Errorf("未知キーの警告が出ていない: %q", out)
	}
	want := []ExsrfSurface{{Name: "CollSurf", Azimuth: AzimuthDeg(0.0)}}
	if diff := cmp.Diff(want, in.Surfaces); diff != "" {
		t.Errorf("未知キー以外は読めているべき (-want +got):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 2. buildExsrf: 手で組んだ DTO → EXSFS
// --------------------------------------------------------------------

func TestBuildExsrf_FromHandWrittenDTO(t *testing.T) {
	in := &ExsrfInput{
		GroundReflectance: 0.2,
		Surfaces: []ExsrfSurface{
			{Name: "south", Azimuth: AzimuthDeg(0.0), Alo: AloValue(25)},
			{Name: "west", Azimuth: AzimuthFrom("south", 90.0)},
			{Name: "Hor"},
			{Name: "EarthSf"},
			{Name: "earth", GroundDepth: Float64Ptr(1.5)},
		},
	}

	var exsf EXSFS
	buildExsrf(liftedExsrf(in), &exsf, &SCHDL{}, NewSIMCONTL())

	if len(exsf.Exs) != 5 {
		t.Fatalf("外表面数 = %d, want 5", len(exsf.Exs))
	}
	if !exsf.EarthSrfFlg {
		t.Error("EarthSf があるので EarthSrfFlg は true であるべき")
	}
	if exsf.Alotype != Alotype_Fix {
		t.Errorf("既定 Alotype = %c, want %c (alo= 未指定)", exsf.Alotype, Alotype_Fix)
	}
	if exsf.Alosch == nil || *exsf.Alosch != ALO {
		t.Errorf("既定 Alosch = %v, want %v", exsf.Alosch, ALO)
	}

	south := exsf.Exs[0]
	if south.Typ != EXSFType_S || south.Wa != 0.0 || south.Wb != 90.0 || south.Rg != 0.2 {
		t.Errorf("south: Typ=%c Wa=%v Wb=%v Rg=%v", south.Typ, south.Wa, south.Wb, south.Rg)
	}
	if south.Alo == nil || *south.Alo != 25.0 {
		t.Errorf("south.alo: val=%v", south.Alo)
	}
	// 鉛直面: Fs=0.5, Wz=cos(90°)=0, Ws=sin(90°)*cos(0°)=1
	// (mathCos/mathSin は C版互換の近似計算なので厳密には一致しない)
	const tol = 1e-8
	if math.Abs(south.Fs-0.5) > tol || math.Abs(south.Wz) > tol || math.Abs(south.Ws-1.0) > tol {
		t.Errorf("south の日射パラメータ: Fs=%v Wz=%v Ws=%v", south.Fs, south.Wz, south.Ws)
	}

	// 相対方位角が解決されている
	if west := exsf.Exs[1]; west.Wa != 90.0 {
		t.Errorf("west.Wa = %v, want 90 (south+90)", west.Wa)
	}
	// alo 未指定の面は既定値ポインタをそのまま共有する(C版の挙動)
	if exsf.Exs[1].Alo != exsf.Alosch {
		t.Error("alo 未指定の面は EXSFS.Alosch を共有すべき")
	}

	// Hor: 傾斜角0、前面反射率の既定値は適用されない
	hor := exsf.Exs[2]
	if hor.Wb != 0.0 || hor.Rg != 0.0 {
		t.Errorf("Hor: Wb=%v Rg=%v, want 0, 0", hor.Wb, hor.Rg)
	}
	if math.Abs(hor.Fs-1.0) > tol {
		t.Errorf("Hor.Fs = %v, want 1.0", hor.Fs)
	}

	// EarthSf: 地表面種別、日射パラメータは計算されない
	earthSf := exsf.Exs[3]
	if earthSf.Typ != EXSFType_e || earthSf.Fs != 0.0 {
		t.Errorf("EarthSf: Typ=%c Fs=%v", earthSf.Typ, earthSf.Fs)
	}

	// earth: Z 指定で地下扱い、d 未指定なら 0.36e-6
	earth := exsf.Exs[4]
	if earth.Typ != EXSFType_E || earth.Z != 1.5 || earth.Erdff != 0.36e-6 {
		t.Errorf("earth: Typ=%c Z=%v Erdff=%v", earth.Typ, earth.Z, earth.Erdff)
	}
	if earth.Fs != 0.0 {
		t.Errorf("earth は地下なので日射パラメータは未計算のはず: Fs=%v", earth.Fs)
	}
}

// スケジュール参照は DTO では**名前**として持ち、buildExsrf が
// &SCHDL.Val[k] に解決する。以後スケジュール値の更新が外表面に伝わる。
func TestBuildExsrf_ScheduleNameResolution(t *testing.T) {
	schdl := &SCHDL{
		Sch: []SCH{{name: "aloA"}, {name: "aloB"}},
		Val: []float64{11.0, 22.0},
	}
	in := &ExsrfInput{
		AloDefault: AloRef("aloA"),
		Surfaces: []ExsrfSurface{
			{Name: "inherit"},
			{Name: "own", Alo: AloRef("aloB")},
		},
	}

	var exsf EXSFS
	buildExsrf(liftedExsrf(in), &exsf, schdl, NewSIMCONTL())

	if exsf.Alotype != Alotype_Schedule || exsf.Alosch != &schdl.Val[0] {
		t.Fatalf("既定 alo がスケジュール aloA に解決されていない: type=%c", exsf.Alotype)
	}
	if exsf.Exs[0].Alo != &schdl.Val[0] {
		t.Error("alo 未指定の面は既定スケジュールを継承すべき")
	}
	if exsf.Exs[1].Alo != &schdl.Val[1] {
		t.Error("alo=aloB がスケジュール aloB に解決されていない")
	}

	// スケジュール値を更新すると参照側にも反映される
	schdl.Val[1] = 33.0
	if *exsf.Exs[1].Alo != 33.0 {
		t.Errorf("スケジュール値の更新が伝播していない: %v", *exsf.Exs[1].Alo)
	}
}

func TestBuildExsrf_AloCalc(t *testing.T) {
	in := &ExsrfInput{
		AloDefault: AloCalc(),
		Surfaces: []ExsrfSurface{
			{Name: "inherit"},
			{Name: "fixed", Alo: AloValue(25)},
		},
	}
	var exsf EXSFS
	buildExsrf(liftedExsrf(in), &exsf, &SCHDL{}, NewSIMCONTL())

	if exsf.Alotype != Alotype_V {
		t.Errorf("alo=Calc なら EXSFS.Alotype = %c, got %c", Alotype_V, exsf.Alotype)
	}
	if *exsf.Exs[1].Alo != 25.0 {
		t.Errorf("面ごとの alo=25 が優先されていない: %v", *exsf.Exs[1].Alo)
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の EXSFS が得られる。
func TestExsrf_TextAndProgrammaticPathsAgree(t *testing.T) {
	schdl := &SCHDL{}

	// (a) テキスト経路: Exsfdata(= parseExsrf → buildExsrf)
	var fromText EXSFS
	Exsfdata(exsrfSection(t, exsrfSampleText), "", &fromText, schdl, NewSIMCONTL())

	// (b) プログラマティック経路: 手で組んだ DTO → buildExsrf
	var fromDTO EXSFS
	buildExsrf(liftedExsrf(exsrfSampleInput()), &fromDTO, schdl, NewSIMCONTL())

	if diff := cmp.Diff(&fromText, &fromDTO); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で EXSFS が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(fromText.Exs) != 7 {
		t.Fatalf("外表面数 = %d, want 7", len(fromText.Exs))
	}
	if fromText.Exs[1].Wa != 90.0 || fromText.Exs[2].Wa != -90.0 {
		t.Errorf("相対方位角の解決が誤り: west=%v east=%v", fromText.Exs[1].Wa, fromText.Exs[2].Wa)
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestExsrfInput_JSONRoundTrip(t *testing.T) {
	orig := parseExsrf(exsrfSection(t, exsrfSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back ExsrfInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}
}
