package eeslism

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// ---------------------------------------------------------------------------
// 共通のテストデータ
//
// 実データ(tests/comparison/testdata)は日影・幾何グループのキーのうち
//
//	SBLK 全種(HISASI / BARUKONI / SODEKABE / MADOHIYOKE)の全キー
//	WD 行の全キー、RMP の -grpx / -rgb、BDP の -exs
//	OBS の r_tri / i_tri、TREE の -WH4、POLYGON の RMP 種別
//
// を一度も通らない。以下のサンプルはそれらを**すべて**含むようにしてある
// (規範「比較テストが届かない領域は DTO 単体テストで埋める」)。
// ---------------------------------------------------------------------------

// newShadowSection は Eeinput の `GetSection()` が返すのと同じ形の
// トークン列を作る。すなわち**行頭 `*` までで終わり、その後ろに
// トークンが残らない**。parseCoordnt は BDP ブロックの終端 `*` を
// 読み切った時点で入力が尽きることを前提にしているため、
// テストでもこの形を渡す必要がある。
func newShadowSection(s string) *EeTokens {
	return NewEeTokens(s).GetSection()
}

// coordntSampleText は COORDNT の1 BDP ブロック。SBLK 4 種と、
// WD 無しの RMP・WD 付きの RMP を含む。
const coordntSampleText = "BDP bdp1 -xyz 1.5 2.5 3.5 -WA 180.0 -WB 90.0 -WH 4.0 3.0 ;\n" +
	"SBLK HISASI      hs1 -xy 0.5 1.2 -DW 0.9 2.0 -a 15.0 -rgb 0.31 0.32 0.33 ;\n" +
	"SBLK BARUKONI    bl1 -xy 0.1 0.2 -DHWh 1.0 1.1 2.2 0.15 -ref 0.35 -rgb 0.41 0.42 0.43 ;\n" +
	"SBLK SODEKABE    sd1 -xy 0.3 0.4 -DH 0.7 2.1 -a 25.0 -rgb 0.51 0.52 0.53 ;\n" +
	"SBLK MADOHIYOKE  mh1 -xy 0.6 0.7 -DHW 0.4 1.3 1.4 -rgb 0.61 0.62 0.63 ;\n" +
	"RMP rmpA wallA -xyb 1.0 0.0 -WH 2.0 1.8 -ref 0.3 ;\n" +
	"RMP rmpB wallB -xyb 2.0 0.5 -WH 1.2 1.1 -ref 0.25 -grpx 2.0 -rgb 0.71 0.72 0.73 ;\n" +
	"WD  win1 -xyr 0.2 0.4 -WH 1.0 1.2 -ref 0.05 -grpx 1.5 -rgb 0.81 0.82 0.83 ;\n" +
	"WD  win2 -xyr 0.6 0.4 -WH 0.5 0.6 ;\n" +
	"*\n"

// coordntSampleInput は coordntSampleText と等価な手組み DTO。
func coordntSampleInput() *CoordntInput {
	return &CoordntInput{
		Bdps: []BdpDef{{
			Name:    "bdp1",
			Origin:  &Point3D{X: 1.5, Y: 2.5, Z: 3.5},
			Azimuth: Float64Ptr(180.0),
			Tilt:    Float64Ptr(90.0),
			Size:    &SizeWH{W: 4.0, H: 3.0},
			Sunbreaks: []SunbreakDef{
				{
					Type:   SunbreakHisasi,
					Name:   "hs1",
					Origin: &Point2D{X: 0.5, Y: 1.2},
					Size:   &SunbreakSize{Depth: 0.9, Width: 2.0},
					Angle:  Float64Ptr(15.0),
					Color:  &ColorRGB{R: 0.31, G: 0.32, B: 0.33},
				},
				{
					Type:        SunbreakBarukoni,
					Name:        "bl1",
					Origin:      &Point2D{X: 0.1, Y: 0.2},
					Size:        &SunbreakSize{Depth: 1.0, Height: 1.1, Width: 2.2, FloorThickness: 0.15},
					Reflectance: Float64Ptr(0.35),
					Color:       &ColorRGB{R: 0.41, G: 0.42, B: 0.43},
				},
				{
					Type:   SunbreakSodekabe,
					Name:   "sd1",
					Origin: &Point2D{X: 0.3, Y: 0.4},
					Size:   &SunbreakSize{Depth: 0.7, Height: 2.1},
					Angle:  Float64Ptr(25.0),
					Color:  &ColorRGB{R: 0.51, G: 0.52, B: 0.53},
				},
				{
					Type:   SunbreakMadohiyoke,
					Name:   "mh1",
					Origin: &Point2D{X: 0.6, Y: 0.7},
					Size:   &SunbreakSize{Depth: 0.4, Height: 1.3, Width: 1.4},
					Color:  &ColorRGB{R: 0.61, G: 0.62, B: 0.63},
				},
			},
			Rmps: []RmpDef{
				{
					Name:        "rmpA",
					WallName:    "wallA",
					Origin:      &Point2D{X: 1.0, Y: 0.0},
					Size:        &SizeWH{W: 2.0, H: 1.8},
					Reflectance: Float64Ptr(0.3),
				},
				{
					Name:           "rmpB",
					WallName:       "wallB",
					Origin:         &Point2D{X: 2.0, Y: 0.5},
					Size:           &SizeWH{W: 1.2, H: 1.1},
					Reflectance:    Float64Ptr(0.25),
					GroundDistance: Float64Ptr(2.0),
					Color:          &ColorRGB{R: 0.71, G: 0.72, B: 0.73},
					Windows: []RmpWindowDef{
						{
							Name:           "win1",
							Origin:         &Point2D{X: 0.2, Y: 0.4},
							Size:           &SizeWH{W: 1.0, H: 1.2},
							Reflectance:    Float64Ptr(0.05),
							GroundDistance: Float64Ptr(1.5),
							Color:          &ColorRGB{R: 0.81, G: 0.82, B: 0.83},
						},
						{
							Name:   "win2",
							Origin: &Point2D{X: 0.6, Y: 0.4},
							Size:   &SizeWH{W: 0.5, H: 0.6},
						},
					},
				},
			},
		}},
	}
}

// obsSampleText は OBS の4形状すべて。
const obsSampleText = "rect  r1 -xyz 0.0 20.0 0.0 -WH 4.0 10.0 -WaWb 0.0 90.0 -ref 0.3 -rgb 0.11 0.12 0.13 ;\n" +
	"cube  c1 -xyz 10.0 25.0 0.0 -WDH 6.0 5.0 8.0 -Wa 45.0 -ref0 0.4 -ref1 0.3 -ref2 0.2 -ref3 0.1 -rgb 0.21 0.22 0.23 ;\n" +
	"r_tri t1 -xyz 1.0 2.0 3.0 -WH 5.0 6.0 -WaWb 10.0 80.0 -ref 0.15 ;\n" +
	"i_tri t2 -xyz 4.0 5.0 6.0 -WH 7.0 8.0 -WaWb 20.0 70.0 ;\n" +
	"*\n"

func obsSampleInput() *ObsInput {
	return &ObsInput{
		Obstacles: []ObsDef{
			{
				Shape:       ObsShapeRect,
				Name:        "r1",
				Origin:      &Point3D{X: 0.0, Y: 20.0, Z: 0.0},
				Size:        &ObsSize{Width: 4.0, Height: 10.0},
				Orientation: &ObsOrientation{Azimuth: 0.0, Tilt: 90.0},
				Reflectance: Float64Ptr(0.3),
				Color:       &ColorRGB{R: 0.11, G: 0.12, B: 0.13},
			},
			{
				Shape:            ObsShapeCube,
				Name:             "c1",
				Origin:           &Point3D{X: 10.0, Y: 25.0, Z: 0.0},
				Size:             &ObsSize{Width: 6.0, Depth: 5.0, Height: 8.0},
				Orientation:      &ObsOrientation{Azimuth: 45.0},
				FaceReflectance0: Float64Ptr(0.4),
				FaceReflectance1: Float64Ptr(0.3),
				FaceReflectance2: Float64Ptr(0.2),
				FaceReflectance3: Float64Ptr(0.1),
				Color:            &ColorRGB{R: 0.21, G: 0.22, B: 0.23},
			},
			{
				Shape:       ObsShapeRTri,
				Name:        "t1",
				Origin:      &Point3D{X: 1.0, Y: 2.0, Z: 3.0},
				Size:        &ObsSize{Width: 5.0, Height: 6.0},
				Orientation: &ObsOrientation{Azimuth: 10.0, Tilt: 80.0},
				Reflectance: Float64Ptr(0.15),
			},
			{
				Shape:       ObsShapeITri,
				Name:        "t2",
				Origin:      &Point3D{X: 4.0, Y: 5.0, Z: 6.0},
				Size:        &ObsSize{Width: 7.0, Height: 8.0},
				Orientation: &ObsOrientation{Azimuth: 20.0, Tilt: 70.0},
			},
		},
	}
}

// treeSampleText は TREE。`-W4` と(Go 版だけの別名)`-WH4` の両方を含む。
const treeSampleText = "treeA tree1 -xyz 2.0 15.0 0.0 -WH1 0.3 2.0 -WH2 3.0 1.5 -WH3 4.0 2.0 -W4 2.0 ;\n" +
	"treeA tree2 -xyz 5.0 16.0 0.5 -WH1 0.4 2.5 -WH4 1.5 ;\n" +
	"*\n"

func treeSampleInput() *TreeInput {
	return &TreeInput{
		Trees: []TreeDef{
			{
				Type:           TreeTypeA,
				Name:           "tree1",
				Origin:         &Point3D{X: 2.0, Y: 15.0, Z: 0.0},
				Trunk:          &SizeWH{W: 0.3, H: 2.0},
				CanopyLower:    &SizeWH{W: 3.0, H: 1.5},
				CanopyUpper:    &SizeWH{W: 4.0, H: 2.0},
				CanopyTopWidth: Float64Ptr(2.0),
			},
			{
				Type:           TreeTypeA,
				Name:           "tree2",
				Origin:         &Point3D{X: 5.0, Y: 16.0, Z: 0.5},
				Trunk:          &SizeWH{W: 0.4, H: 2.5},
				CanopyTopWidth: Float64Ptr(1.5),
			},
		},
	}
}

// polygonSampleText は POLYGON。実データが使わない `RMP` 種別も含む。
const polygonSampleText = "OBS 3 tri1 shade1 -xyz 0.0 15.0 0.0 5.0 20.0 0.0 10.0 15.0 0.0 -ref 0.3 -refg 0.2 -grpx 2.0 -rgb 0.71 0.72 0.73 ;\n" +
	"RMP 4 rect1 wall1 -xyz 0.0 0.0 0.0 1.0 0.0 0.0 1.0 0.0 2.0 0.0 0.0 2.0 ;\n" +
	"*\n"

func polygonSampleInput() *PolygonInput {
	return &PolygonInput{
		Polygons: []PolygonDef{
			{
				Kind:     PolygonKindObs,
				Name:     "tri1",
				WallName: "shade1",
				Vertices: []Point3D{
					{X: 0.0, Y: 15.0, Z: 0.0},
					{X: 5.0, Y: 20.0, Z: 0.0},
					{X: 10.0, Y: 15.0, Z: 0.0},
				},
				Reflectance:       Float64Ptr(0.3),
				GroundReflectance: Float64Ptr(0.2),
				GroundDistance:    Float64Ptr(2.0),
				Color:             &ColorRGB{R: 0.71, G: 0.72, B: 0.73},
			},
			{
				Kind:     PolygonKindRmp,
				Name:     "rect1",
				WallName: "wall1",
				Vertices: []Point3D{
					{X: 0.0, Y: 0.0, Z: 0.0},
					{X: 1.0, Y: 0.0, Z: 0.0},
					{X: 1.0, Y: 0.0, Z: 2.0},
					{X: 0.0, Y: 0.0, Z: 2.0},
				},
			},
		},
	}
}

const shdschtbSampleText = "SouthTree 1/1-0.9-3/15 3/16-0.5-4/30 5/1-0.0-9/30 10/1-0.3-11/15 11/16-0.8-12/31 ;\n" +
	"EastTree 6/1-0.25-8/31 ;\n" +
	"*\n"

func shdschtbSampleInput() *ShdschtbInput {
	return &ShdschtbInput{
		Schedules: []ShadScheduleDef{
			{
				LpName: "SouthTree",
				Periods: []ShadPeriod{
					{Start: MonthDay{1, 1}, End: MonthDay{3, 15}, ShadingRate: 0.9},
					{Start: MonthDay{3, 16}, End: MonthDay{4, 30}, ShadingRate: 0.5},
					{Start: MonthDay{5, 1}, End: MonthDay{9, 30}, ShadingRate: 0.0},
					{Start: MonthDay{10, 1}, End: MonthDay{11, 15}, ShadingRate: 0.3},
					{Start: MonthDay{11, 16}, End: MonthDay{12, 31}, ShadingRate: 0.8},
				},
			},
			{
				LpName:  "EastTree",
				Periods: []ShadPeriod{{Start: MonthDay{6, 1}, End: MonthDay{8, 31}, ShadingRate: 0.25}},
			},
		},
	}
}

// ---------------------------------------------------------------------------
// DIVID
// ---------------------------------------------------------------------------

func TestParseDivid_AllKeys(t *testing.T) {
	in := parseDivid(newShadowSection("DE 120 MONT 500 ;\n*\n"), msgOut{})

	want := &DividInput{WallDivision: Float64Ptr(120), MonteCarloRays: IntPtr(500)}
	if diff := cmp.Diff(want, in); diff != "" {
		t.Errorf("parseDivid mismatch (-want +got):\n%s", diff)
	}
}

// キーを書かなければ nil のまま = Entry() の初期値を触らない。
func TestParseDivid_OmittedKeysAreNil(t *testing.T) {
	in := parseDivid(newShadowSection("MONT 0 ;\n*\n"), msgOut{})

	if in.WallDivision != nil {
		t.Errorf("WallDivision: want nil, got %v", *in.WallDivision)
	}
	if in.MonteCarloRays == nil || *in.MonteCarloRays != 0 {
		t.Errorf("MonteCarloRays: want 0, got %v", in.MonteCarloRays)
	}
}

// buildDivid は「書かれていない項目に触らない」。
func TestBuildDivid_KeepsCallerDefaults(t *testing.T) {
	DE := 100.0
	monten := 1000

	buildDivid(liftedDivid(&DividInput{}), &monten, &DE)
	if DE != 100.0 || monten != 1000 {
		t.Errorf("empty DTO must not touch defaults: DE=%f monten=%d", DE, monten)
	}

	buildDivid(liftedDivid(&DividInput{WallDivision: Float64Ptr(50)}), &monten, &DE)
	if DE != 50.0 || monten != 1000 {
		t.Errorf("DE only: DE=%f monten=%d", DE, monten)
	}

	buildDivid(liftedDivid(&DividInput{MonteCarloRays: IntPtr(0)}), &monten, &DE)
	if DE != 50.0 || monten != 0 {
		t.Errorf("MONT only: DE=%f monten=%d", DE, monten)
	}
}

func TestDivid_TextAndHandBuiltAgree(t *testing.T) {
	fromText := parseDivid(newShadowSection("DE 120 MONT 500 ;\n*\n"), msgOut{})
	byHand := &DividInput{WallDivision: Float64Ptr(120), MonteCarloRays: IntPtr(500)}

	if diff := cmp.Diff(byHand, fromText); diff != "" {
		t.Errorf("DTO mismatch (-hand +text):\n%s", diff)
	}

	deA, montA := 100.0, 1000
	deB, montB := 100.0, 1000
	buildDivid(liftedDivid(fromText), &montA, &deA)
	buildDivid(liftedDivid(byHand), &montB, &deB)
	if deA != deB || montA != montB {
		t.Errorf("build mismatch: text=(%f,%d) hand=(%f,%d)", deA, montA, deB, montB)
	}
}

// ---------------------------------------------------------------------------
// COORDNT
// ---------------------------------------------------------------------------

func TestParseCoordnt_AllKeys(t *testing.T) {
	in := parseCoordnt(newShadowSection(coordntSampleText), msgOut{})

	if diff := cmp.Diff(coordntSampleInput(), in); diff != "" {
		t.Errorf("parseCoordnt mismatch (-want +got):\n%s", diff)
	}
}

// bdpCmpOptions は BBDP 以下の内部構造体を全フィールド比較するための設定。
// 巡回参照は無いので cmp.AllowUnexported で足りる(SYSPTH のような
// テキスト射影は不要)。
func bdpCmpOptions() cmp.Option {
	return cmp.AllowUnexported(BBDP{}, RRMP{}, MADO{}, sunblk{})
}

func TestBuildCoordnt_TextAndHandBuiltAgree(t *testing.T) {
	Exsf := &EXSFS{}

	var fromText []*BBDP
	buildCoordnt(liftedCoordnt(parseCoordnt(newShadowSection(coordntSampleText), msgOut{})), &fromText, Exsf, msgOut{})

	var byHand []*BBDP
	buildCoordnt(liftedCoordnt(coordntSampleInput()), &byHand, Exsf, msgOut{})

	if diff := cmp.Diff(byHand, fromText, bdpCmpOptions()); diff != "" {
		t.Errorf("BBDP mismatch (-hand +text):\n%s", diff)
	}
}

// 幾何データ(座標・寸法)が内部モデルに正しく入ることの確認。
func TestBuildCoordnt_Geometry(t *testing.T) {
	var bp []*BBDP
	buildCoordnt(liftedCoordnt(coordntSampleInput()), &bp, &EXSFS{}, msgOut{})

	if len(bp) != 1 {
		t.Fatalf("len(bp): want 1, got %d", len(bp))
	}
	b := bp[0]
	if b.bdpname != "bdp1" {
		t.Errorf("bdpname: want bdp1, got %s", b.bdpname)
	}
	if b.x0 != 1.5 || b.y0 != 2.5 || b.z0 != 3.5 {
		t.Errorf("origin: want 1.5,2.5,3.5 got %f,%f,%f", b.x0, b.y0, b.z0)
	}
	if b.Wa != 180.0 || b.Wb != 90.0 {
		t.Errorf("Wa,Wb: want 180,90 got %f,%f", b.Wa, b.Wb)
	}

	if len(b.SBLK) != 4 {
		t.Fatalf("len(SBLK): want 4, got %d", len(b.SBLK))
	}
	// HISASI: -DW は D,W に入り H,h は 0 のまま
	hs := b.SBLK[0]
	if hs.sbfname != sunbrkType_HISASI || hs.snbname != "hs1" {
		t.Errorf("HISASI names: got %s,%s", hs.sbfname, hs.snbname)
	}
	if hs.D != 0.9 || hs.W != 2.0 || hs.H != 0.0 || hs.h != 0.0 || hs.WA != 15.0 {
		t.Errorf("HISASI dims: got D=%f W=%f H=%f h=%f WA=%f", hs.D, hs.W, hs.H, hs.h, hs.WA)
	}
	// BARUKONI: -DHWh は D,H,W,h の順
	bl := b.SBLK[1]
	if bl.D != 1.0 || bl.H != 1.1 || bl.W != 2.2 || bl.h != 0.15 || bl.ref != 0.35 {
		t.Errorf("BARUKONI dims: got D=%f H=%f W=%f h=%f ref=%f", bl.D, bl.H, bl.W, bl.h, bl.ref)
	}
	// SODEKABE: -DH
	sd := b.SBLK[2]
	if sd.D != 0.7 || sd.H != 2.1 || sd.W != 0.0 || sd.WA != 25.0 {
		t.Errorf("SODEKABE dims: got D=%f H=%f W=%f WA=%f", sd.D, sd.H, sd.W, sd.WA)
	}
	// MADOHIYOKE: -DHW
	mh := b.SBLK[3]
	if mh.D != 0.4 || mh.H != 1.3 || mh.W != 1.4 || mh.h != 0.0 {
		t.Errorf("MADOHIYOKE dims: got D=%f H=%f W=%f h=%f", mh.D, mh.H, mh.W, mh.h)
	}

	if len(b.RMP) != 2 {
		t.Fatalf("len(RMP): want 2, got %d", len(b.RMP))
	}
	rA := b.RMP[0]
	if rA.rmpname != "rmpA" {
		t.Errorf("rmpA name: got %s", rA.rmpname)
	}
	if rA.xb0 != 1.0 || rA.yb0 != 0.0 || rA.Rw != 2.0 || rA.Rh != 1.8 || rA.ref != 0.3 {
		t.Errorf("rmpA geometry: got %f,%f,%f,%f,%f", rA.xb0, rA.yb0, rA.Rw, rA.Rh, rA.ref)
	}
	if len(rA.WD) != 0 {
		t.Errorf("rmpA WD: want 0, got %d", len(rA.WD))
	}

	rB := b.RMP[1]
	if len(rB.WD) != 2 {
		t.Fatalf("rmpB WD: want 2, got %d", len(rB.WD))
	}
	w1 := rB.WD[0]
	if w1.winname != "win1" || w1.xr != 0.2 || w1.yr != 0.4 || w1.Ww != 1.0 || w1.Wh != 1.2 {
		t.Errorf("win1: got %s %f %f %f %f", w1.winname, w1.xr, w1.yr, w1.Ww, w1.Wh)
	}
	if w1.ref != 0.05 || w1.grpx != 1.5 {
		t.Errorf("win1 ref,grpx: got %f,%f", w1.ref, w1.grpx)
	}
}

// 未指定キーの既定値(C版が各読み取り関数に散らして書いているもの)。
func TestBuildCoordnt_Defaults(t *testing.T) {
	in := &CoordntInput{Bdps: []BdpDef{{
		Name: "bdp",
		Sunbreaks: []SunbreakDef{
			{Type: SunbreakHisasi, Name: "hs"},
			{Type: SunbreakBarukoni, Name: "bl"},
			{Type: SunbreakSodekabe, Name: "sd"},
			{Type: SunbreakMadohiyoke, Name: "mh"},
		},
		Rmps: []RmpDef{{Name: "rmp", WallName: "w", Windows: []RmpWindowDef{{Name: "wd"}}}},
	}}}

	var bp []*BBDP
	buildCoordnt(liftedCoordnt(in), &bp, &EXSFS{}, msgOut{})
	b := bp[0]

	// BDP: すべて 0
	if b.x0 != 0 || b.y0 != 0 || b.z0 != 0 || b.Wa != 0 || b.Wb != 0 {
		t.Errorf("BDP defaults not zero: %+v", *b)
	}
	// SBLK: 4種とも rgb = (0, 0.2, 0)、ref = 0
	for _, sb := range b.SBLK {
		if sb.rgb != [3]float64{0.0, 0.2, 0.0} {
			t.Errorf("SBLK %s rgb: want (0,0.2,0), got %v", sb.sbfname, sb.rgb)
		}
		if sb.ref != 0.0 {
			t.Errorf("SBLK %s ref: want 0, got %f", sb.sbfname, sb.ref)
		}
	}
	// RMP: rgb = (0.9,0.9,0.9)、grpx = 1.0、ref = 0
	rp := b.RMP[0]
	if rp.rgb != [3]float64{0.9, 0.9, 0.9} {
		t.Errorf("RMP rgb: want (0.9,0.9,0.9), got %v", rp.rgb)
	}
	if rp.grpx != 1.0 || rp.ref != 0.0 {
		t.Errorf("RMP grpx,ref: want 1.0,0.0 got %f,%f", rp.grpx, rp.ref)
	}
	// WD: rgb = (0, 0.3, 0.8)、grpx = 1.0、ref = 0
	wp := rp.WD[0]
	if wp.rgb != [3]float64{0.0, 0.3, 0.8} {
		t.Errorf("WD rgb: want (0,0.3,0.8), got %v", wp.rgb)
	}
	if wp.grpx != 1.0 || wp.ref != 0.0 {
		t.Errorf("WD grpx,ref: want 1.0,0.0 got %f,%f", wp.grpx, wp.ref)
	}
}

// `-exs` は EXSRF の方位角・傾斜角を BDP に写す。実データが通らない経路。
func TestBuildCoordnt_ExsfNameResolution(t *testing.T) {
	Exsf := &EXSFS{Exs: []*EXSF{
		{Name: "SouthWall", Wa: 180.0, Wb: 90.0},
		{Name: "Roof", Wa: 0.0, Wb: 30.0},
	}}

	in := parseCoordnt(newShadowSection("BDP b1 -xyz 0 0 0 -exs Roof ;\n*\n"), msgOut{})
	if in.Bdps[0].ExsfName != "Roof" {
		t.Fatalf("ExsfName: want Roof, got %q", in.Bdps[0].ExsfName)
	}
	if in.Bdps[0].Azimuth != nil || in.Bdps[0].Tilt != nil {
		t.Error("parse must not resolve -exs into Azimuth/Tilt")
	}

	var bp []*BBDP
	buildCoordnt(liftedCoordnt(in), &bp, Exsf, msgOut{})
	if bp[0].Wa != 0.0 || bp[0].Wb != 30.0 {
		t.Errorf("resolved Wa,Wb: want 0,30 got %f,%f", bp[0].Wa, bp[0].Wb)
	}
	if bp[0].exsfname != "Roof" {
		t.Errorf("exsfname: want Roof, got %s", bp[0].exsfname)
	}
}

// `-exs` と `-WA`/`-WB` を併記した場合、buildCoordnt は -exs を先に解決してから
// -WA/-WB で上書きする(C版はトークン順。doc/library_api_design.md 参照)。
func TestBuildCoordnt_ExplicitAngleOverridesExsf(t *testing.T) {
	Exsf := &EXSFS{Exs: []*EXSF{{Name: "Roof", Wa: 0.0, Wb: 30.0}}}

	var bp []*BBDP
	buildCoordnt(liftedCoordnt(&CoordntInput{Bdps: []BdpDef{{
		Name:     "b1",
		ExsfName: "Roof",
		Azimuth:  Float64Ptr(45.0),
	}}}), &bp, Exsf, msgOut{})

	if bp[0].Wa != 45.0 {
		t.Errorf("Wa: want 45 (explicit -WA wins), got %f", bp[0].Wa)
	}
	if bp[0].Wb != 30.0 {
		t.Errorf("Wb: want 30 (from -exs), got %f", bp[0].Wb)
	}
}

// buildCoordnt は *bp へ追記する(テキスト経路が BDP ブロック単位で呼ぶため)。
func TestBuildCoordnt_AppendsToExistingSlice(t *testing.T) {
	bp := []*BBDP{}
	buildCoordnt(liftedCoordnt(&CoordntInput{Bdps: []BdpDef{{Name: "a"}}}), &bp, &EXSFS{}, msgOut{})
	buildCoordnt(liftedCoordnt(&CoordntInput{Bdps: []BdpDef{{Name: "b"}}}), &bp, &EXSFS{}, msgOut{})

	if len(bp) != 2 || bp[0].bdpname != "a" || bp[1].bdpname != "b" {
		t.Errorf("append semantics broken: %d entries", len(bp))
	}
}

// 次の RMP 行で終端した場合に読み込み位置が戻ることの確認(WD 無しの場合)。
func TestParseCoordnt_MultipleRmpWithoutWindows(t *testing.T) {
	in := parseCoordnt(newShadowSection(
		"BDP b1 ;\n"+
			"RMP r1 w1 -WH 1.0 1.0 ;\n"+
			"RMP r2 w2 -WH 2.0 2.0 ;\n"+
			"RMP r3 w3 -WH 3.0 3.0 ;\n"+
			"*\n"), msgOut{})

	rmps := in.Bdps[0].Rmps
	if len(rmps) != 3 {
		t.Fatalf("len(Rmps): want 3, got %d", len(rmps))
	}
	for i, want := range []string{"r1", "r2", "r3"} {
		if rmps[i].Name != want {
			t.Errorf("Rmps[%d].Name: want %s, got %s", i, want, rmps[i].Name)
		}
	}
}

func TestCoordnt_JSONRoundTrip(t *testing.T) {
	orig := coordntSampleInput()

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var back CoordntInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON round trip mismatch (-orig +back):\n%s", diff)
	}
}

// ---------------------------------------------------------------------------
// OBS
// ---------------------------------------------------------------------------

func TestParseObs_AllShapesAllKeys(t *testing.T) {
	in := parseObs(newShadowSection(obsSampleText), msgOut{})

	if diff := cmp.Diff(obsSampleInput(), in); diff != "" {
		t.Errorf("parseObs mismatch (-want +got):\n%s", diff)
	}
}

func TestBuildObs_TextAndHandBuiltAgree(t *testing.T) {
	var fromText []*OBS
	buildObs(liftedObs(parseObs(newShadowSection(obsSampleText), msgOut{})), &fromText)

	var byHand []*OBS
	buildObs(liftedObs(obsSampleInput()), &byHand)

	if len(fromText) != len(byHand) {
		t.Errorf("len(obs): text=%d hand=%d", len(fromText), len(byHand))
	}
	if diff := cmp.Diff(byHand, fromText, cmp.AllowUnexported(OBS{})); diff != "" {
		t.Errorf("OBS mismatch (-hand +text):\n%s", diff)
	}
}

func TestBuildObs_Geometry(t *testing.T) {
	var obs []*OBS
	buildObs(liftedObs(obsSampleInput()), &obs)

	if len(obs) != 4 {
		t.Fatalf("count: len=%d", len(obs))
	}

	// rect: -WH は W,H。D は 0 のまま。-ref は ref[0]
	r := obs[0]
	if r.W != 4.0 || r.H != 10.0 || r.D != 0.0 {
		t.Errorf("rect W,H,D: got %f,%f,%f", r.W, r.H, r.D)
	}
	if r.Wa != 0.0 || r.Wb != 90.0 {
		t.Errorf("rect Wa,Wb: got %f,%f", r.Wa, r.Wb)
	}
	if r.ref != [4]float64{0.3, 0, 0, 0} {
		t.Errorf("rect ref: want [0.3 0 0 0], got %v", r.ref)
	}

	// cube: -WDH は W,D,H の順。-Wa は Wa のみ(Wb は 0)
	c := obs[1]
	if c.W != 6.0 || c.D != 5.0 || c.H != 8.0 {
		t.Errorf("cube W,D,H: got %f,%f,%f", c.W, c.D, c.H)
	}
	if c.Wa != 45.0 || c.Wb != 0.0 {
		t.Errorf("cube Wa,Wb: got %f,%f", c.Wa, c.Wb)
	}
	if c.ref != [4]float64{0.4, 0.3, 0.2, 0.1} {
		t.Errorf("cube ref: got %v", c.ref)
	}

	// 三角形も rect と同じキー構成
	if obs[2].W != 5.0 || obs[2].H != 6.0 || obs[2].ref[0] != 0.15 {
		t.Errorf("r_tri: got W=%f H=%f ref0=%f", obs[2].W, obs[2].H, obs[2].ref[0])
	}
	if obs[3].fname != obsShape_I_TRI || obs[3].ref != [4]float64{} {
		t.Errorf("i_tri: fname=%s ref=%v", obs[3].fname, obs[3].ref)
	}
}

func TestBuildObs_Defaults(t *testing.T) {
	var obs []*OBS
	buildObs(liftedObs(&ObsInput{Obstacles: []ObsDef{
		{Shape: ObsShapeRect, Name: "r"},
		{Shape: ObsShapeCube, Name: "c"},
	}}), &obs)

	for _, o := range obs {
		if o.rgb != [3]float64{0.7, 0.7, 0.7} {
			t.Errorf("%s rgb: want (0.7,0.7,0.7), got %v", o.fname, o.rgb)
		}
		if o.ref != [4]float64{} {
			t.Errorf("%s ref: want all 0, got %v", o.fname, o.ref)
		}
	}
}

func TestObs_JSONRoundTrip(t *testing.T) {
	orig := obsSampleInput()

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var back ObsInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON round trip mismatch (-orig +back):\n%s", diff)
	}
}

// ---------------------------------------------------------------------------
// TREE
// ---------------------------------------------------------------------------

func TestParseTree_AllKeys(t *testing.T) {
	in := parseTree(newShadowSection(treeSampleText), msgOut{})

	if diff := cmp.Diff(treeSampleInput(), in); diff != "" {
		t.Errorf("parseTree mismatch (-want +got):\n%s", diff)
	}
}

func TestBuildTree_TextAndHandBuiltAgree(t *testing.T) {
	var fromText []*TREE
	buildTree(liftedTree(parseTree(newShadowSection(treeSampleText), msgOut{})), &fromText)

	var byHand []*TREE
	buildTree(liftedTree(treeSampleInput()), &byHand)

	if diff := cmp.Diff(byHand, fromText, cmp.AllowUnexported(TREE{})); diff != "" {
		t.Errorf("TREE mismatch (-hand +text):\n%s", diff)
	}
}

func TestBuildTree_Geometry(t *testing.T) {
	var tree []*TREE
	buildTree(liftedTree(treeSampleInput()), &tree)

	if len(tree) != 2 {
		t.Fatalf("len(tree): want 2, got %d", len(tree))
	}
	tr := tree[0]
	if tr.treetype != treeType_A || tr.treename != "tree1" {
		t.Errorf("type,name: got %s,%s", tr.treetype, tr.treename)
	}
	if tr.x != 2.0 || tr.y != 15.0 || tr.z != 0.0 {
		t.Errorf("xyz: got %f,%f,%f", tr.x, tr.y, tr.z)
	}
	if tr.W1 != 0.3 || tr.H1 != 2.0 {
		t.Errorf("W1,H1: got %f,%f", tr.W1, tr.H1)
	}
	if tr.W2 != 3.0 || tr.H2 != 1.5 {
		t.Errorf("W2,H2: got %f,%f", tr.W2, tr.H2)
	}
	if tr.W3 != 4.0 || tr.H3 != 2.0 {
		t.Errorf("W3,H3: got %f,%f", tr.W3, tr.H3)
	}
	if tr.W4 != 2.0 {
		t.Errorf("W4: got %f", tr.W4)
	}

	// 未指定のキーは 0 のまま
	tr2 := tree[1]
	if tr2.W2 != 0 || tr2.H2 != 0 || tr2.W3 != 0 || tr2.H3 != 0 {
		t.Errorf("tree2 canopy defaults: got %f,%f,%f,%f", tr2.W2, tr2.H2, tr2.W3, tr2.H3)
	}
	if tr2.W4 != 1.5 {
		t.Errorf("tree2 W4 (via -WH4 alias): got %f", tr2.W4)
	}
}

func TestTree_JSONRoundTrip(t *testing.T) {
	orig := treeSampleInput()

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var back TreeInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON round trip mismatch (-orig +back):\n%s", diff)
	}
}

// ---------------------------------------------------------------------------
// POLYGON
// ---------------------------------------------------------------------------

func TestParsePolygon_AllKeys(t *testing.T) {
	in := parsePolygon(newShadowSection(polygonSampleText), msgOut{})

	if diff := cmp.Diff(polygonSampleInput(), in); diff != "" {
		t.Errorf("parsePolygon mismatch (-want +got):\n%s", diff)
	}
}

// `-xyz` を省いても、宣言した頂点数だけゼロ座標が並ぶ
// (C版が polyd 個の領域を確保するのに対応)。
func TestParsePolygon_VertexCountWithoutXyz(t *testing.T) {
	in := parsePolygon(newShadowSection("OBS 5 p1 w1 -ref 0.2 ;\n*\n"), msgOut{})

	if got := len(in.Polygons[0].Vertices); got != 5 {
		t.Fatalf("len(Vertices): want 5, got %d", got)
	}
	for i, v := range in.Polygons[0].Vertices {
		if v != (Point3D{}) {
			t.Errorf("Vertices[%d]: want zero, got %+v", i, v)
		}
	}

	var poly []*POLYGN
	buildPolygon(liftedPolygon(in), &poly)
	if len(poly[0].P) != 5 {
		t.Errorf("len(P): want 5, got %d", len(poly[0].P))
	}
}

func TestBuildPolygon_TextAndHandBuiltAgree(t *testing.T) {
	var fromText []*POLYGN
	buildPolygon(liftedPolygon(parsePolygon(newShadowSection(polygonSampleText), msgOut{})), &fromText)

	var byHand []*POLYGN
	buildPolygon(liftedPolygon(polygonSampleInput()), &byHand)

	if diff := cmp.Diff(byHand, fromText, cmp.AllowUnexported(POLYGN{})); diff != "" {
		t.Errorf("POLYGN mismatch (-hand +text):\n%s", diff)
	}
}

func TestBuildPolygon_Geometry(t *testing.T) {
	var poly []*POLYGN
	buildPolygon(liftedPolygon(polygonSampleInput()), &poly)

	if len(poly) != 2 {
		t.Fatalf("len(poly): want 2, got %d", len(poly))
	}
	p := poly[0]
	if p.polyknd != polyKind_OBS || p.polyname != "tri1" {
		t.Errorf("kind,name: got %s,%s", p.polyknd, p.polyname)
	}
	if len(p.P) != 3 {
		t.Errorf("len(P): want 3, got %d", len(p.P))
	}
	want := []XYZ{{0, 15, 0}, {5, 20, 0}, {10, 15, 0}}
	if diff := cmp.Diff(want, p.P); diff != "" {
		t.Errorf("vertices mismatch:\n%s", diff)
	}
	if p.ref != 0.3 || p.grpx != 2.0 {
		t.Errorf("ref,grpx: got %f,%f", p.ref, p.grpx)
	}

	// 既定値: grpx=1.0, rgb=(0.9,0.9,0.9), ref=0
	q := poly[1]
	if q.grpx != 1.0 {
		t.Errorf("default grpx: want 1.0, got %f", q.grpx)
	}
	if q.rgb != [3]float64{0.9, 0.9, 0.9} {
		t.Errorf("default rgb: want (0.9,0.9,0.9), got %v", q.rgb)
	}
	if q.ref != 0.0 {
		t.Errorf("default ref: got %f", q.ref)
	}
}

func TestPolygon_JSONRoundTrip(t *testing.T) {
	orig := polygonSampleInput()

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var back PolygonInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON round trip mismatch (-orig +back):\n%s", diff)
	}
}

// ---------------------------------------------------------------------------
// SHDSCHTB
// ---------------------------------------------------------------------------

func TestParseShdschtb_AllEntries(t *testing.T) {
	in := parseShdschtb(newShadowSection(shdschtbSampleText), stderrMsg())

	if diff := cmp.Diff(shdschtbSampleInput(), in); diff != "" {
		t.Errorf("parseShdschtb mismatch (-want +got):\n%s", diff)
	}
}

// 日付は DTO では月日のまま。通日への変換は build の担当。
func TestBuildShdschtb_DateRangeExpansion(t *testing.T) {
	var shadtb []*SHADTB
	buildShdschtb(liftedShdschtb(shdschtbSampleInput()), &shadtb)

	if len(shadtb) != 2 {
		t.Fatalf("len(shadtb): want 2, got %d", len(shadtb))
	}

	s := shadtb[0]
	if s.lpname != "SouthTree" {
		t.Errorf("lpname: want SouthTree, got %s", s.lpname)
	}
	if s.indatn != 5 {
		t.Fatalf("indatn: want 5, got %d", s.indatn)
	}

	wantDays := []struct {
		start, end int
		shad       float64
	}{
		{nennkann(1, 1), nennkann(3, 15), 0.9},
		{nennkann(3, 16), nennkann(4, 30), 0.5},
		{nennkann(5, 1), nennkann(9, 30), 0.0},
		{nennkann(10, 1), nennkann(11, 15), 0.3},
		{nennkann(11, 16), nennkann(12, 31), 0.8},
	}
	for i, w := range wantDays {
		if s.ndays[i] != w.start || s.ndaye[i] != w.end || s.shad[i] != w.shad {
			t.Errorf("period %d: want (%d,%d,%f), got (%d,%d,%f)",
				i, w.start, w.end, w.shad, s.ndays[i], s.ndaye[i], s.shad[i])
		}
	}

	// 年の両端が通日 1 と 365 になる
	if s.ndays[0] != 1 {
		t.Errorf("1/1 must be day 1, got %d", s.ndays[0])
	}
	if s.ndaye[4] != 365 {
		t.Errorf("12/31 must be day 365, got %d", s.ndaye[4])
	}

	// 使われていない要素は 0 のまま
	for i := s.indatn; i < 12; i++ {
		if s.ndays[i] != 0 || s.ndaye[i] != 0 || s.shad[i] != 0 {
			t.Errorf("slot %d must stay zero", i)
		}
	}
}

// e79.go が行う「通日 → LP面の日射遮蔽率」の展開が、build した SHADTB から
// 期待どおりに得られることを確認する(展開そのものは e79.go の責務)。
func TestBuildShdschtb_DailyShadingRateLookup(t *testing.T) {
	var shadtb []*SHADTB
	buildShdschtb(liftedShdschtb(shdschtbSampleInput()), &shadtb)
	s := shadtb[0]

	// e79.go と同じ引き方
	lookup := func(day int) float64 {
		for l := 0; l < s.indatn; l++ {
			if day >= s.ndays[l] && day <= s.ndaye[l] {
				return s.shad[l]
			}
		}
		return 0.0
	}

	cases := []struct {
		month, day int
		want       float64
	}{
		{1, 1, 0.9},
		{3, 15, 0.9},
		{3, 16, 0.5},
		{4, 30, 0.5},
		{5, 1, 0.0},
		{9, 30, 0.0},
		{10, 1, 0.3},
		{11, 15, 0.3},
		{11, 16, 0.8},
		{12, 31, 0.8},
	}
	for _, c := range cases {
		if got := lookup(nennkann(c.month, c.day)); got != c.want {
			t.Errorf("%d/%d: want %f, got %f", c.month, c.day, c.want, got)
		}
	}
}

func TestBuildShdschtb_TextAndHandBuiltAgree(t *testing.T) {
	var fromText []*SHADTB
	buildShdschtb(liftedShdschtb(parseShdschtb(newShadowSection(shdschtbSampleText), stderrMsg())), &fromText)

	var byHand []*SHADTB
	buildShdschtb(liftedShdschtb(shdschtbSampleInput()), &byHand)

	if diff := cmp.Diff(byHand, fromText, cmp.AllowUnexported(SHADTB{})); diff != "" {
		t.Errorf("SHADTB mismatch (-hand +text):\n%s", diff)
	}
}

func TestShdschtb_JSONRoundTrip(t *testing.T) {
	orig := shdschtbSampleInput()

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var back ShdschtbInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON round trip mismatch (-orig +back):\n%s", diff)
	}
}

// ---------------------------------------------------------------------------
// 実データ(比較テスト)が通る形の回帰
// ---------------------------------------------------------------------------

// tests/comparison/testdata/L2_equipment/tree_shadow_seasonal の入力と同じ形。
func TestShadowGroup_ComparisonCaseShape(t *testing.T) {
	// COORDNT
	var bp []*BBDP
	buildCoordnt(liftedCoordnt(parseCoordnt(newShadowSection(
		"BDP SouthWall -xyz 0.0 10.0 0.0 -WA 180.0 -WB 90.0 -WH 4.0 3.0 ;\n"+
			"RMP SouthWin1 TestRoom -xyb 0.2 0.6 -WH 3.0 1.8 -ref 0.3 ;\n"+
			"*\n"), msgOut{})), &bp, &EXSFS{}, msgOut{})
	if len(bp) != 1 || len(bp[0].RMP) != 1 {
		t.Fatalf("COORDNT: got %d BDP", len(bp))
	}

	// TREE
	var tree []*TREE
	buildTree(liftedTree(parseTree(newShadowSection(
		"treeA  SouthTree  -xyz 2.0 15.0 0.0  -WH1 0.3 2.0  -WH2 3.0 1.5  -WH3 4.0 2.0  -W4 2.0 ;\n*\n"), msgOut{})), &tree)
	if len(tree) != 1 || tree[0].treename != "SouthTree" {
		t.Fatalf("TREE: %d entries", len(tree))
	}

	// SHDSCHTB
	var shadtb []*SHADTB
	buildShdschtb(liftedShdschtb(parseShdschtb(newShadowSection(
		"SouthTree  1/1-0.9-3/15  3/16-0.5-4/30  5/1-0.0-9/30  10/1-0.3-11/15  11/16-0.8-12/31 ;\n*\n"), stderrMsg())), &shadtb)
	if len(shadtb) != 1 || shadtb[0].indatn != 5 {
		t.Fatalf("SHDSCHTB: %d entries", len(shadtb))
	}
}
