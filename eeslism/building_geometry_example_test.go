package eeslism

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// shadedBuilding は一から組んだ「南に隣家がある1室」の Building(testdata/building_geometry_example の基準)。
//
// 室の南面の外形面(BDP。向きは外表面 south から)に、外壁の受照面(RMP)とその中の窓(WD)を置き、
// 室の南の外壁・窓の部位が Surface.ShadingFace でそれぞれを参照する。南に 6 m 離れて高さ 6 m の
// 隣家の壁(長方形の障害物)が立つ(方位角 0 = 南向きの面の外向きの法線は -y。南は y の小さい側)。
// 冬の低い日射が隣家に遮られる。
func shadedBuilding() *Building {
	f := buildingF64
	b := NewBuilding()
	b.Title = "Room shaded by the house to the south"
	b.Run = &RunOptions{
		Files: RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run: &RunSpec{
			WarmupStart: &MonthDay{Month: 1, Day: 1},
			Start:       &MonthDay{Month: 1, Day: 8},
			End:         &MonthDay{Month: 1, Day: 10},
		},
		Print: RunPrintOptions{Days: []PrintDay{{Start: MonthDay{Month: 1, Day: 8}, End: &MonthDay{Month: 1, Day: 10}}}},
	}
	b.Exterior = &ExteriorDefaults{GroundReflectance: 0.2}
	south := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "south", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 0}})
	north := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "north", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 180}})
	east := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "east", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: -90}})
	west := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "west", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 90}})
	hor := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "Hor"})

	// 材料は Base/wbmlist.efl と同じ名前・値(Format は wbmlist= を書かずにカタログを使う)
	b.Materials.Add(Material{Name: "ali", Conductivity: 9.3})
	rc := b.Materials.Add(Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})
	fps := b.Materials.Add(Material{Name: "FPS", Conductivity: 0.037, VolumetricHeatCapacity: 35e3})
	gpb := b.Materials.Add(Material{Name: "GPB", Conductivity: 0.17, VolumetricHeatCapacity: 1030e3})
	ext := b.Walls.Add(Wall{Kind: SurfaceExternalWall, Name: "ExtWall", Layers: []Layer{
		{Material: gpb, Thickness: f(0.012)}, {Material: fps, Thickness: f(0.05)}, {Material: rc, Thickness: f(0.15)}}})
	roof := b.Walls.Add(Wall{Kind: SurfaceRoof, Name: "Roof", Layers: []Layer{
		{Material: gpb, Thickness: f(0.012)}, {Material: fps, Thickness: f(0.1)}}})
	glass := b.Windows.Add(Window{WindowDef: WindowDef{Name: "Glass",
		SolarTransmittance: f(0.65), AbsorbedSolarGain: f(0.15), ThermalResistance: f(0.5)}})

	// 日影計算の幾何: 室の南面(幅 6 m・高さ 3 m。左下が (0, 10, 0))と、その中の窓(幅 3 m・高さ 1.5 m)
	b.ShadowOptions = &ShadowOptions{CellSize: f(0.1), MonteCarloRays: IntPtr(500)}
	facade := b.Facades.Add(Facade{Name: "SouthFacade", Origin: &Point3D{X: 0, Y: 10, Z: 0}, Exterior: south,
		Faces: []*ReceivingFace{{Name: "SouthWallFace", WallName: "Living", Size: &SizeWH{W: 6, H: 3}, Reflectance: f(0.1),
			Windows: []*FaceWindow{{RmpWindowDef: RmpWindowDef{Name: "SouthWinFace",
				Origin: &Point2D{X: 1.5, Y: 0.8}, Size: &SizeWH{W: 3, H: 1.5}}}}}}})
	wallFace := b.FacadeFace(facade, 0)
	winFace := b.FacadeWindow(facade, 0, 0)
	// 南の隣家の壁(6 m 南、幅 10 m・高さ 6 m)
	b.Obstacles.Add(Obstacle{ObsDef: ObsDef{Shape: ObsShapeRect, Name: "NeighborHouse",
		Origin: &Point3D{X: -2, Y: 4, Z: 0}, Size: &ObsSize{Width: 10, Height: 6},
		Orientation: &ObsOrientation{Azimuth: 0, Tilt: 90}, Reflectance: f(0.2)}})

	b.Rooms.Add(Room{Name: "Living", Volume: f(6 * 5 * 3), Surfaces: []*Surface{
		{Kind: SurfaceExternalWall, Exterior: south, Wall: ext, Area: f(13.5), ShadingFace: wallFace},
		{Kind: SurfaceWindow, Exterior: south, Area: f(4.5), Windows: []WindowUse{{Window: glass}}, ShadingFace: winFace},
		{Kind: SurfaceExternalWall, Exterior: north, Wall: ext, Area: f(18)},
		{Kind: SurfaceExternalWall, Exterior: east, Wall: ext, Area: f(15)},
		{Kind: SurfaceExternalWall, Exterior: west, Wall: ext, Area: f(15)},
		{Kind: SurfaceRoof, Exterior: hor, Wall: roof, Area: f(30)},
	}})
	return b
}

// TestBuildingGeometry_FromScratchMatchesC: 一から組んだ日影の幾何(外形面・受照面・窓・障害物)を含む
// Building を Run した .es が、Format したテキスト(testdata/building_geometry_example/shaded.txt)を
// CLI 経路で計算した .es と一致し、それを C 版で計算した .es(c_output。open_eeslism/build/eeslism
// shaded.txt < /dev/null、カタログは Base を作業ディレクトリに複写)と一致する。
// -tags cmath ではバイト一致、通常ビルドでは比較テストと同じ許容差(compareFiles)で比べる。
func TestBuildingGeometry_FromScratchMatchesC(t *testing.T) {
	const dir = "testdata/building_geometry_example"
	b := shadedBuilding()
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	var text bytes.Buffer
	if err := b.Format(&text); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("EESLISM_UPDATE_EXAMPLE") != "" {
		if err := os.WriteFile(filepath.Join(dir, "shaded.txt"), text.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(filepath.Join(dir, "shaded.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if text.String() != string(want) {
		t.Errorf("Format differs from %s/shaded.txt\n%s", dir, text.String())
	}
	out := NewMemOutput()
	if err := Run(context.Background(), b, EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: "shaded.txt"}); err != nil {
		t.Fatal(err)
	}
	got := runTextIn(t, nil, "shaded.txt", text.String(), fuzzCatalog(t))
	cfiles, err := filepath.Glob(filepath.Join(dir, "c_output", "*.es"))
	if err != nil || len(cfiles) == 0 {
		t.Fatalf("no C output: %v", err)
	}
	for _, cf := range cfiles {
		c, _ := os.ReadFile(cf)
		n := filepath.Base(cf)
		g, ok := out.File(n)
		if !ok {
			t.Errorf("Run did not write %s", n)
			continue
		}
		if !bytes.Equal(g, got.files[n]) {
			t.Errorf("%s: Run differs from Format → EntryContext", n)
		}
		if bytes.Equal(c, g) {
			continue
		}
		if cmathBuild {
			t.Errorf("%s: Run is not byte-identical to C with -tags cmath", n)
			continue
		}
		gp := filepath.Join(t.TempDir(), n)
		if err := os.WriteFile(gp, g, 0o644); err != nil {
			t.Fatal(err)
		}
		r := compareFiles(cf, gp, DefaultCompareConfig())
		if r.Failures > 0 || r.TotalValues == 0 {
			t.Errorf("%s: Run differs from C: %d values, %d failures, max rel err %g at line %d col %d",
				n, r.TotalValues, r.Failures, r.MaxRelErr, r.MaxErrLine, r.MaxErrCol)
		} else {
			t.Logf("%s: not byte-identical to C (%d/%d metadata values differ), values within tolerance",
				n, r.MetadataDifferent, r.MetadataTotal)
		}
	}

	// 隣家が日射を遮っている(受照面の影の面積率 _shadow.gchi に 0 でない値があり、障害物を除くと
	// 室の計算結果が変わる)
	g, _ := out.File("shaded_shadow.gchi")
	shadowed := 0
	for _, l := range strings.Split(string(g), "\n") {
		if f := strings.Fields(l); len(f) == 5 && (f[3] != "0.00" || f[4] != "0.00") {
			shadowed++
		}
	}
	if shadowed == 0 {
		t.Errorf("no shadow on the south faces:\n%s", g)
	}
	nb := b.Clone()
	if err := nb.Obstacles.Remove(nb.Obstacles.At(0).ID); err != nil {
		t.Fatal(err)
	}
	open := NewMemOutput()
	if err := Run(context.Background(), nb, EntryOptions{CatalogFS: fuzzCatalog(t), Output: open, Name: "shaded.txt"}); err != nil {
		t.Fatal(err)
	}
	shaded, _ := out.File("shaded_rm.es")
	unshaded, _ := open.File("shaded_rm.es")
	if bytes.Equal(shaded, unshaded) {
		t.Error("removing the obstacle does not change the room results")
	}

	// テキストから読み直した Building は同じ幾何を表す
	b2, err := ParseBuilding(bytes.NewReader(text.Bytes()), EntryOptions{CatalogFS: fuzzCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	var text2 bytes.Buffer
	if err := b2.Format(&text2); err != nil {
		t.Fatal(err)
	}
	if text2.String() != text.String() {
		t.Errorf("Format → ParseBuilding → Format differs\n%s", text2.String())
	}
}
