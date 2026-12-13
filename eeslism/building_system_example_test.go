package eeslism

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

// radiantFloorSystem は一から組んだ「ボイラ + ポンプ + 床暖房パネル」の Building
// (L3_system/radiant_floor に循環ポンプを足した系統)。testdata/building_system_example の基準。
func radiantFloorSystem() *Building {
	f := buildingF64
	b := NewBuilding()
	b.Title = "Radiant floor heating built in Go"
	b.Run = &RunOptions{
		Files: RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run:   &RunSpec{Start: &MonthDay{Month: 1, Day: 1}, End: &MonthDay{Month: 1, Day: 2}},
		Print: RunPrintOptions{Days: []PrintDay{{Start: MonthDay{Month: 1, Day: 1}, End: &MonthDay{Month: 1, Day: 2}}}},
	}
	b.Exterior = &ExteriorDefaults{GroundReflectance: 0.2}
	south := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "south", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 0}})
	north := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "north", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 180}})
	east := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "east", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 90}})
	west := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "west", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 270}})
	hor := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "Hor"})

	// 材料は Base/wbmlist.efl と同じ名前・値(Format は wbmlist= を書かずにカタログを使う)
	b.Materials.Add(Material{Name: "ali", Conductivity: 9.3})
	rc := b.Materials.Add(Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})
	fps := b.Materials.Add(Material{Name: "FPS", Conductivity: 0.037, VolumetricHeatCapacity: 35e3})
	gpb := b.Materials.Add(Material{Name: "GPB", Conductivity: 0.17, VolumetricHeatCapacity: 1030e3})
	wdb := b.Materials.Add(Material{Name: "WDB", Conductivity: 0.19, VolumetricHeatCapacity: 716e3})
	// 層は室内側から。Panel の層が発熱面
	ext := b.Walls.Add(Wall{Kind: SurfaceExternalWall, Name: "ExtWall", Layers: []Layer{
		{Material: gpb, Thickness: f(0.012)}, {Material: fps, Thickness: f(0.05)}, {Material: rc, Thickness: f(0.15)}}})
	roof := b.Walls.Add(Wall{Kind: SurfaceRoof, Name: "Roof", Layers: []Layer{
		{Material: gpb, Thickness: f(0.012)}, {Material: fps, Thickness: f(0.1)}}})
	floorPanel := b.Walls.Add(Wall{Kind: SurfaceInnerFloor, Name: "FloorPanel", Layers: []Layer{
		{Material: wdb, Thickness: f(0.012)}, {Panel: true}, {Material: wdb, Thickness: f(0.009)}, {Material: fps, Thickness: f(0.1)}}})
	// 床下室側から見た同じ床(層の並びは床下室側から)
	ceiling := b.Walls.Add(Wall{Kind: SurfaceCeiling, Name: "CeilingPanel", Layers: []Layer{
		{Material: fps, Thickness: f(0.1)}, {Material: wdb, Thickness: f(0.009)}, {Panel: true}, {Material: wdb, Thickness: f(0.012)}}})
	floor := b.Walls.Add(Wall{Kind: SurfaceFloor, Name: "Floor", Layers: []Layer{
		{Material: gpb, Thickness: f(0.012)}, {Material: fps, Thickness: f(0.1)}, {Material: rc, Thickness: f(0.15)}}})
	earth := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "earth", GroundDepth: f(1.5)})

	living := b.Rooms.Add(Room{Name: "LivingRoom", Volume: f(100), Alc: ExprValue("4.6")})
	under := b.Rooms.Add(Room{Name: "Foundation", Volume: f(40), Alc: ExprValue("4.6")})
	lr := b.Rooms.Get(living)
	lr.Surfaces = []*Surface{
		{Kind: SurfaceExternalWall, Exterior: south, Wall: ext, Area: f(20)},
		{Kind: SurfaceExternalWall, Exterior: north, Wall: ext, Area: f(20)},
		{Kind: SurfaceExternalWall, Exterior: east, Wall: ext, Area: f(12.5)},
		{Kind: SurfaceExternalWall, Exterior: west, Wall: ext, Area: f(12.5)},
		{Kind: SurfaceRoof, Exterior: hor, Wall: roof, Area: f(40)},
		// 床暖房パネル(床下室に接する内部床。要素名 FloorPanel がシステム要素の名前)
		{Kind: SurfaceInnerFloor, NextRoom: under, Wall: floorPanel, Area: f(40), Alc: ExprValue("6.6"), ElementName: "FloorPanel"},
	}
	fr := b.Rooms.Get(under)
	fr.Surfaces = []*Surface{
		// 床暖房パネルの裏面(面積は要素名で対になる部位から)
		{Kind: SurfaceCeiling, NextRoom: living, Wall: ceiling, Alc: ExprValue("6.6"), ElementName: "FloorPanel"},
		{Kind: SurfaceExternalWall, Exterior: south, Wall: ext, Area: f(8)},
		{Kind: SurfaceExternalWall, Exterior: north, Wall: ext, Area: f(8)},
		{Kind: SurfaceFloor, Exterior: earth, Wall: floor, Area: f(40), Alc: ExprValue("2.2")},
	}
	panel := b.SurfaceElement(living, 5) // 床暖房パネルのハンドル

	// 機器カタログ・要素
	boiCat := b.Boilers.Add(Boiler{Name: "floorboiler", Rating: ExprValue("3200")})
	pumpCat := b.Pumps.Add(Pump{PumpCatDef: PumpCatDef{Name: "circpump", Kind: string(PUMP_TYPE), Type: "C",
		Go: f(0.128), Wo: f(60), Qef: f(0.1)}})
	boiler := b.Components.Add(Component{Name: "Boiler", Catalog: boiCat})
	pump := b.Components.Add(Component{Name: "CircPump", Catalog: pumpCat})

	// 経路: ポンプ → ボイラ → 床暖房パネル(並び順が流れの向き)
	heating := b.SystemPaths.Add(SystemPath{Name: "FloorHeatingPath", System: "A", Fluid: FluidWater,
		Branches: []*PathBranch{{Flow: &FlowSpec{Value: f(0.128)}, Nodes: []*PathNode{
			{Element: ElementID(pump)}, {Element: ElementID(boiler)}, {Element: panel}}}}})

	// 制御: 床表面温度が 25℃ 未満なら運転、ボイラ出口 45℃ の負荷計算
	b.Controls.Add(Control{
		If:       &Condition{Left: ElementVar(ElementID(living), "FloorPanel_Ts"), Op: "<", Right: ExprVar("25")},
		Settings: []Setting{{Left: VarRef{Path: heating}, Right: ExprVar("ON")}}})
	b.Controls.Add(Control{Settings: []Setting{{Load: &LoadMode{}, LoadElement: ElementID(boiler),
		Left: ElementVar(ElementID(boiler), "Tout"), Right: ExprVar("45")}}})
	return b
}

// TestBuildingSystem_FromScratchMatchesC: 一から組んだ機器・系統・制御を含む Building を Run した .es が、
// Format したテキスト(testdata/building_system_example/radiant_floor.txt)と、それを C 版で計算した
// .es(c_output)と一致する。
//
// -tags cmath ではすべての .es が C 版とバイト一致する。通常ビルドでは _dc.es・_mc.es(機器の日・月集計)の
// 最大・最小の発生時刻だけが C 版と異なることがある: ボイラが定格(3200 W)で頭打ちになる時刻が続き、
// 各時刻の熱量 Q が 3200 の前後で最終桁だけ違う(例 C 3200.0000000000005 / Go 3199.9999999999964)ため、
// maxmark・minmark(C と同じ >=・<=)がどの時刻を採るかが変わる。最終桁の差は math.Pow と glibc の pow の
// 違いから来る(整数乗の pow(T+273.15, 4)・pow(T, 3): wdread.go の夜間放射、blhcflib.go の Radcf0)。
// 数学関数の最終桁の差は受け入れているので、通常ビルドではそのファイルを比較テストと同じ許容差で比べる。
func TestBuildingSystem_FromScratchMatchesC(t *testing.T) {
	const dir = "testdata/building_system_example"
	b := radiantFloorSystem()
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	var text bytes.Buffer
	if err := b.Format(&text); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("EESLISM_UPDATE_EXAMPLE") != "" {
		if err := os.WriteFile(filepath.Join(dir, "radiant_floor.txt"), text.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(filepath.Join(dir, "radiant_floor.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if text.String() != string(want) {
		t.Errorf("Format differs from %s/radiant_floor.txt\n%s", dir, text.String())
	}
	out := NewMemOutput()
	if err := Run(context.Background(), b, EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: "radiant_floor.txt"}); err != nil {
		t.Fatal(err)
	}
	// Format のテキストを CLI 経路で計算しても同じ
	got := runTextIn(t, nil, "radiant_floor.txt", text.String(), fuzzCatalog(t))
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
		if !bytes.Equal(c, g) {
			if cmathBuild {
				t.Errorf("%s: Run is not byte-identical to C with -tags cmath", n)
				continue
			}
			// 通常ビルドでは最大・最小の発生時刻が数学関数の最終桁の差で変わりうるので、
			// 比較テストと同じ許容差で値を比べる(時刻・回数のメタデータは数えるだけ)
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
		if !bytes.Equal(g, got.files[n]) {
			t.Errorf("%s: Run differs from Format → EntryContext", n)
		}
	}

	// テキストから読み直した Building は同じ系統を表す(ハンドルは振り直しても同じ構造)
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
