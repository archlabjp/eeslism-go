package eeslism

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// 日影計算の幾何(building_geometry*.go)のテスト。

// geometryCases は比較テストの入力のうち日影の幾何のセクションを含むもの。
var geometryCases = []string{
	"L2_equipment/coordnt/coordnt_test.txt",
	"L2_equipment/coordnt_sblk/coordnt_sblk_test.txt",
	"L2_equipment/coordnt_sblk/coordnt_sblk_test_barukoni.txt",
	"L2_equipment/coordnt_sblk/coordnt_sblk_test_hisasi.txt",
	"L2_equipment/coordnt_sblk/coordnt_sblk_test_madohiyoke.txt",
	"L2_equipment/coordnt_sblk/coordnt_sblk_test_sodekabe.txt",
	"L2_equipment/coordnt_wd/coordnt_wd_test.txt",
	"L2_equipment/coordnt_wd/coordnt_wd_test_bdp_exs.txt",
	"L2_equipment/coordnt_wd/coordnt_wd_test_multi_rmp.txt",
	"L2_equipment/divid/divid_test.txt",
	"L2_equipment/divid/divid_test_nodivid.txt",
	"L2_equipment/obs/obs_test.txt",
	"L2_equipment/obs_triangle/obs_triangle_test.txt",
	"L2_equipment/polygon/polygon_test.txt",
	"L2_equipment/polygon_rmp/polygon_rmp_test.txt",
	"L2_equipment/tree_shadow/tree_shadow_test.txt",
	"L2_equipment/tree_shadow_seasonal/tree_shadow_seasonal_test.txt",
}

// parseGeometryText はテキストを ParseBuilding で読む。
func parseGeometryText(t *testing.T, text string) *Building {
	t.Helper()
	b, err := ParseBuilding(strings.NewReader(text), EntryOptions{CatalogFS: fuzzCatalog(t)})
	if err != nil {
		t.Fatalf("ParseBuilding: %v", err)
	}
	return b
}

// lowerSection は b を lower した文書のセクション name を返す(無ければ nil)。
func lowerSection(t *testing.T, b *Building, name string) *InputSection {
	t.Helper()
	doc, err := b.lowerInputDocument()
	if err != nil {
		t.Fatalf("lower: %v", err)
	}
	for i := range doc.Sections {
		if doc.Sections[i].Name == name {
			return &doc.Sections[i]
		}
	}
	return nil
}

// loweredRmpNames は lower した ROOM の部位の rmp= を並べる。
func loweredRmpNames(t *testing.T, b *Building) []string {
	t.Helper()
	var out []string
	if s := lowerSection(t, b, "ROOM"); s != nil {
		for _, r := range s.Room.Rooms {
			for _, sd := range r.Surfaces {
				if sd.RmpName != "" {
					out = append(out, sd.RmpName)
				}
			}
		}
	}
	return out
}

// TestBuildingGeometry_LiftCases: 比較テストの幾何の入力を lift すると、名前の参照がハンドルに解決され、
// 幾何は Raw に残らず、各要素が元の行の位置を持つ。
func TestBuildingGeometry_LiftCases(t *testing.T) {
	cat := fuzzCatalog(t)
	for _, rel := range geometryCases {
		t.Run(rel, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(buildingCaseRoot, filepath.FromSlash(rel)))
			if err != nil {
				t.Fatal(err)
			}
			b, err := ParseBuilding(bytes.NewReader(data), EntryOptions{CatalogFS: cat})
			if err != nil {
				t.Fatal(err)
			}
			if err := b.Validate(); err != nil {
				t.Fatalf("Validate: %v", err)
			}
			for _, r := range b.Raw {
				t.Errorf("section %s is in Raw", r.Section.Name)
			}
			// 部位の受照面はすべて解決される
			for r := range b.Rooms.All() {
				for j, s := range r.Surfaces {
					if s.ShadingFace == "" {
						continue
					}
					if _, ok := b.faceByID(s.ShadingFace); !ok {
						t.Errorf("rooms[%s].surfaces[%d].shadingFace = %q is not a face", r.Name, j, s.ShadingFace)
					}
				}
			}
			for s := range b.ShadingSchedules.All() {
				if _, ok := b.casterByID(s.Target); !ok {
					t.Errorf("shading schedule target %q is not resolved", s.Target)
				}
			}
			// 位置: 要素の行に名前(外形面は BDP、日よけは SBLK、受照面は RMP、窓は WD)がある
			lines := strings.Split(string(data), "\n")
			check := func(what string, key any, words ...string) {
				t.Helper()
				p := b.pos[key]
				if p <= 0 || p > len(lines) {
					t.Errorf("%s: pos = %d", what, p)
					return
				}
				for _, w := range words {
					if !strings.Contains(lines[p-1], w) {
						t.Errorf("%s: line %d %q does not contain %q", what, p, lines[p-1], w)
					}
				}
			}
			if b.ShadowOptions != nil {
				check("shadowOptions", b.ShadowOptions, "DE")
			}
			for f := range b.Facades.All() {
				check("facade "+f.Name, f, "BDP", f.Name)
				for _, s := range f.Sunblocks {
					check("sunblock "+s.Name, s, "SBLK", s.Name)
				}
				for _, rf := range f.Faces {
					check("face "+rf.Name, rf, "RMP", rf.Name)
					for _, w := range rf.Windows {
						check("window "+w.Name, w, "WD", w.Name)
					}
				}
			}
			for o := range b.Obstacles.All() {
				check("obstacle "+o.Name, o, o.Shape, o.Name)
			}
			for tr := range b.Trees.All() {
				check("tree "+tr.Name, tr, tr.Type, tr.Name)
			}
			for p := range b.Polygons.All() {
				check("polygon "+p.Name, p, p.Kind)
			}
			for s := range b.ShadingSchedules.All() {
				c, _ := b.casterByID(s.Target)
				check("shading schedule", s, lpName(c, s.Part))
			}
		})
	}

	// 個別の解決
	b, _ := parseCaseBuilding(t, "L2_equipment/coordnt_wd/coordnt_wd_test.txt")
	var faces []string
	for _, r := range b.Rooms.At(0).Surfaces {
		if f, ok := b.faceByID(r.ShadingFace); ok {
			faces = append(faces, f.path)
		}
	}
	if want := []string{"facades[SouthWall].faces[0]", "facades[SouthWall].faces[0].windows[0]", "facades[SouthWall].faces[0].windows[1]"}; !cmp.Equal(faces, want) {
		t.Errorf("coordnt_wd faces = %v, want %v", faces, want)
	}
	b, _ = parseCaseBuilding(t, "L2_equipment/coordnt_wd/coordnt_wd_test_bdp_exs.txt")
	if f := b.Facades.At(0); b.ExteriorSurfaces.Get(f.Exterior) == nil || b.ExteriorSurfaces.Get(f.Exterior).Name != "south" {
		t.Errorf("bdp_exs exterior = %q", f.Exterior)
	}
	b, _ = parseCaseBuilding(t, "L2_equipment/polygon_rmp/polygon_rmp_test.txt")
	poly, _ := b.Polygons.IDByName("SouthPoly")
	for _, s := range b.Rooms.At(0).Surfaces[:2] {
		if s.ShadingFace != FaceID(poly) {
			t.Errorf("polygon_rmp shadingFace = %q, want %q", s.ShadingFace, poly)
		}
	}
	b, _ = parseCaseBuilding(t, "L2_equipment/tree_shadow/tree_shadow_test.txt")
	tree, _ := b.Trees.IDByName("SouthTree")
	if s := b.ShadingSchedules.At(0); s.Target != CasterID(tree) || s.Part != "" || len(s.Periods) != 5 {
		t.Errorf("tree schedule = %+v", s)
	}
	b, _ = parseCaseBuilding(t, "L2_equipment/divid/divid_test.txt")
	if o := b.ShadowOptions; o == nil || o.CellSize == nil || *o.CellSize != 0.1 || o.MonteCarloRays == nil || *o.MonteCarloRays != 1000 {
		t.Errorf("shadowOptions = %+v", o)
	}
}

// geometryPartsText は日よけ・直方体・樹木の部分の面を SHDSCHTB の対象にした入力。
const geometryPartsText = `TITLE parts ;
GDAT
	FILE w=tokyo_3column_SI.has ;
	RUN 1/1-1/2 ;
*
EXSRF
	r=0.1 ;
	south a=0 ;
*
WALL
	-E:ExtWall RC-150 ;
*
COORDNT
	BDP S -xyz 0 10 0 -exs south ;
	SBLK BARUKONI Bal -xy 1 2 -DHWh 1 1 2 0.1 -ref 0.2 ;
	RMP F Room -WH 6 3 ;
	*
*
OBS
	cube Box -xyz 0 0 0 -WDH 2 2 2 -Wa 0 -ref0 0.1 ;
	rect Panel -xyz 5 0 0 -WH 2 2 -WaWb 0 90 ;
*
TREE
	treeA Oak -xyz 3 3 0 -WH1 0.3 2 -WH2 3 1.5 -WH3 4 2 -W4 2 ;
*
SHDSCHTB
	3Bal 1/1-0.5-12/31 ;
	Bal 1/1-0.1-12/31 ;
	2Box 1/1-0.2-12/31 ;
	Oak-m2 1/1-0.3-12/31 ;
	Oak 1/1-0.9-3/31 4/1-0.1-12/31 ;
	Nothing 1/1-0.4-12/31 ;
*
ROOM
Room Vol=50
	south: -E ExtWall 18 rmp=F ;
	-E ExtWall 1 rmp=Unknown ;
*
*
`

// TestBuildingGeometry_Parts: SHDSCHTB の被受照面名は (要素, 面) に解決され、改名に追随して lower される。
// 見つからない名前は "?名前" のまま(C版は無視して計算するので Validate のエラーにしない)。
func TestBuildingGeometry_Parts(t *testing.T) {
	b := parseGeometryText(t, geometryPartsText)
	if err := b.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	bal := b.Facades.At(0).Sunblocks[0].ID
	box, _ := b.Obstacles.IDByName("Box")
	oak, _ := b.Trees.IDByName("Oak")
	type tp struct {
		Target CasterID
		Part   string
	}
	var got []tp
	for s := range b.ShadingSchedules.All() {
		got = append(got, tp{s.Target, s.Part})
	}
	want := []tp{{CasterID(bal), "3"}, {CasterID(bal), ""}, {CasterID(box), "2"}, {CasterID(oak), "m2"}, {CasterID(oak), ""},
		{CasterID(UnresolvedRef("Nothing")), ""}}
	if !cmp.Equal(got, want) {
		t.Errorf("targets = %v, want %v", got, want)
	}
	if s := b.Rooms.At(0).Surfaces[1]; s.ShadingFace != FaceID(UnresolvedRef("Unknown")) {
		t.Errorf("unresolved rmp = %q", s.ShadingFace)
	}

	// 改名すると lower が新しい名前を書く
	b.Facades.At(0).Sunblocks[0].Name = "Balcony"
	b.Obstacles.ByName("Box").Name = "Cube"
	b.Trees.ByName("Oak").Name = "Elm"
	b.Facades.At(0).Faces[0].Name = "Front"
	var names []string
	for _, s := range lowerSection(t, b, "SHDSCHTB").Shdschtb.Schedules {
		names = append(names, s.LpName)
	}
	if want := []string{"3Balcony", "Balcony", "2Cube", "Elm-m2", "Elm", "Nothing"}; !cmp.Equal(names, want) {
		t.Errorf("lowered lpnames = %v, want %v", names, want)
	}
	if got, want := loweredRmpNames(t, b), []string{"Front", "Unknown"}; !cmp.Equal(got, want) {
		t.Errorf("lowered rmp = %v, want %v", got, want)
	}
	if err := b.Validate(); err != nil {
		t.Errorf("Validate after rename: %v", err)
	}
}

// TestBuildingGeometry_DOM: Add/Get/ByName/All、参照のある Remove のエラー、Clone の独立性、JSON の往復。
func TestBuildingGeometry_DOM(t *testing.T) {
	b := shadedBuilding()
	if b.Facades.Len() != 1 || b.Obstacles.Len() != 1 {
		t.Fatalf("facades %d obstacles %d", b.Facades.Len(), b.Obstacles.Len())
	}
	fid := b.Facades.At(0).ID
	if b.Facades.Get(fid) != b.Facades.ByName("SouthFacade") {
		t.Error("Get/ByName mismatch")
	}
	n := 0
	for range b.Obstacles.All() {
		n++
	}
	if n != 1 {
		t.Errorf("All() = %d", n)
	}
	face := b.FacadeFace(fid, 0)
	win := b.FacadeWindow(fid, 0, 0)
	if face == "" || win == "" || face == win || b.FacadeFace(fid, 0) != face || b.FacadeFace(fid, 5) != "" {
		t.Errorf("face handles %q %q", face, win)
	}

	// 部位が受照面を参照しているので外形面は削除できない(参照元のパスを含む)
	err := b.Facades.Remove(fid)
	if err == nil || !strings.Contains(err.Error(), "rooms[Living].surfaces[0].shadingFace") ||
		!strings.Contains(err.Error(), "rooms[Living].surfaces[1].shadingFace") {
		t.Errorf("Remove referenced facade: %v", err)
	}
	// 外形面が外表面を参照している
	south, _ := b.ExteriorSurfaces.IDByName("south")
	if err := b.ExteriorSurfaces.Remove(south); err == nil || !strings.Contains(err.Error(), "facades[SouthFacade].exterior") {
		t.Errorf("Remove exterior referenced by facade: %v", err)
	}
	// 遮蔽率スケジュールが障害物を参照している
	obs := b.Obstacles.At(0).ID
	sid := b.ShadingSchedules.Add(ShadingSchedule{Target: CasterID(obs), Periods: []ShadPeriod{{Start: MonthDay{1, 1}, End: MonthDay{12, 31}, ShadingRate: 0.5}}})
	if err := b.Obstacles.Remove(obs); err == nil || !strings.Contains(err.Error(), "shadingSchedules[0].target") {
		t.Errorf("Remove obstacle referenced by schedule: %v", err)
	}
	if err := b.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}

	// Clone は独立(同じ ID)、JSON でも同じ文書になる
	c := b.Clone()
	c.Facades.At(0).Faces[0].Windows[0].Name = "Changed"
	if b.Facades.At(0).Faces[0].Windows[0].Name == "Changed" {
		t.Error("Clone shares the window")
	}
	if c.FacadeWindow(fid, 0, 0) != win {
		t.Error("Clone changed the window ID")
	}
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	j := NewBuilding()
	if err := json.Unmarshal(data, j); err != nil {
		t.Fatal(err)
	}
	d1, err := b.lowerInputDocument()
	if err != nil {
		t.Fatal(err)
	}
	d2, err := j.lowerInputDocument()
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(d1, d2, docCmpOpts); diff != "" {
		t.Errorf("JSON round trip differs:\n%s", diff)
	}
	if !strings.Contains(string(data), `"shadingFace":"`+string(win)+`"`) {
		t.Errorf("JSON does not hold the face handle %s", win)
	}

	// 参照元を消せば削除できる
	if err := j.ShadingSchedules.Remove(sid); err != nil {
		t.Fatal(err)
	}
	if err := j.Obstacles.Remove(obs); err != nil {
		t.Errorf("Remove unreferenced obstacle: %v", err)
	}
	for _, s := range j.Rooms.At(0).Surfaces {
		s.ShadingFace = ""
	}
	if err := j.Facades.Remove(fid); err != nil {
		t.Errorf("Remove unreferenced facade: %v", err)
	}
	if err := j.Validate(); err != nil {
		t.Errorf("Validate after removing geometry: %v", err)
	}
}

// TestBuildingGeometry_ValidateCodes: 幾何の検査(必須・範囲・参照切れ・種類・書けない値)。
func TestBuildingGeometry_ValidateCodes(t *testing.T) {
	cases := []struct {
		name string
		edit func(b *Building)
		path string
		code string
	}{
		{"cell size", func(b *Building) { b.ShadowOptions.CellSize = buildingF64(0) }, "shadowOptions.cellSize", "range"},
		{"facade name", func(b *Building) { b.Facades.At(0).Name = "" }, "facades[0].name", "required"},
		{"face wall name", func(b *Building) { b.Facades.At(0).Faces[0].WallName = "" }, "facades[SouthFacade].faces[0].wallName", "required"},
		{"face reflectance", func(b *Building) { b.Facades.At(0).Faces[0].Reflectance = buildingF64(1.5) }, "facades[SouthFacade].faces[0].reflectance", "range"},
		{"window size", func(b *Building) { b.Facades.At(0).Faces[0].Windows[0].Size.W = -1 }, "facades[SouthFacade].faces[0].windows[0].size.w", "range"},
		{"duplicate nested id", func(b *Building) { b.Facades.At(0).Faces[0].Windows[0].ID = b.Facades.At(0).Faces[0].ID },
			"facades[SouthFacade].faces[0].windows[0].id", "duplicate"},
		{"sunblock type", func(b *Building) {
			b.Facades.At(0).Sunblocks = []*Sunblock{{SunbreakDef: SunbreakDef{Type: "AWNING", Name: "a"}}}
		}, "facades[SouthFacade].sunblocks[0].type", "invalid"},
		{"sunblock angle", func(b *Building) {
			b.Facades.At(0).Sunblocks = []*Sunblock{{SunbreakDef: SunbreakDef{Type: SunbreakBarukoni, Name: "a", Angle: buildingF64(10)}}}
		}, "facades[SouthFacade].sunblocks[0].angle", "unsupported"},
		{"sunblock size", func(b *Building) {
			b.Facades.At(0).Sunblocks = []*Sunblock{{SunbreakDef: SunbreakDef{Type: SunbreakHisasi, Name: "a", Size: &SunbreakSize{Depth: 1, Height: 2}}}}
		}, "facades[SouthFacade].sunblocks[0].size.height", "unsupported"},
		{"obstacle shape", func(b *Building) { b.Obstacles.At(0).Shape = "sphere" }, "obstacles[NeighborHouse].shape", "invalid"},
		{"obstacle reflectance", func(b *Building) { b.Obstacles.At(0).Reflectance = buildingF64(-0.1) }, "obstacles[NeighborHouse].reflectance", "range"},
		{"cube single reflectance", func(b *Building) { b.Obstacles.At(0).Shape = ObsShapeCube }, "obstacles[NeighborHouse].reflectance", "unsupported"},
		{"rect face reflectance", func(b *Building) { b.Obstacles.At(0).FaceReflectance1 = buildingF64(0.1) }, "obstacles[NeighborHouse].faceReflectance1", "unsupported"},
		{"tree type", func(b *Building) { b.Trees.Add(Tree{TreeDef: TreeDef{Type: "treeB", Name: "t"}}) }, "trees[t].type", "invalid"},
		{"polygon vertices", func(b *Building) {
			b.Polygons.Add(Polygon{PolygonDef: PolygonDef{Kind: PolygonKindObs, Name: "p", WallName: "w", Vertices: []Point3D{{}, {X: 1}}}})
		}, "polygons[p].vertices", "range"},
		{"polygon kind", func(b *Building) {
			b.Polygons.Add(Polygon{PolygonDef: PolygonDef{Kind: "XYZ", Name: "p", WallName: "w", Vertices: make([]Point3D, 3)}})
		}, "polygons[p].kind", "invalid"},
		{"schedule target", func(b *Building) { b.ShadingSchedules.Add(ShadingSchedule{}) }, "shadingSchedules[0].target", "required"},
		{"schedule dangling", func(b *Building) { b.ShadingSchedules.Add(ShadingSchedule{Target: "tree9"}) }, "shadingSchedules[0].target", "dangling-ref"},
		{"schedule part", func(b *Building) {
			b.ShadingSchedules.Add(ShadingSchedule{Target: CasterID(b.Obstacles.At(0).ID), Part: "2"})
		}, "shadingSchedules[0].part", "kind-mismatch"},
		{"schedule rate", func(b *Building) {
			b.ShadingSchedules.Add(ShadingSchedule{Target: CasterID(b.Obstacles.At(0).ID),
				Periods: []ShadPeriod{{Start: MonthDay{1, 1}, End: MonthDay{12, 31}, ShadingRate: 2}}})
		}, "shadingSchedules[0].periods[0].shadingRate", "range"},
		{"schedule date", func(b *Building) {
			b.ShadingSchedules.Add(ShadingSchedule{Target: CasterID(b.Obstacles.At(0).ID),
				Periods: []ShadPeriod{{Start: MonthDay{2, 30}, End: MonthDay{12, 31}}}})
		}, "shadingSchedules[0].periods[0].start", "range"},
		{"schedule periods", func(b *Building) {
			b.ShadingSchedules.Add(ShadingSchedule{Target: CasterID(b.Obstacles.At(0).ID), Periods: make([]ShadPeriod, 13)})
		}, "shadingSchedules[0].periods", "range"},
		{"schedule rmp polygon", func(b *Building) {
			p := b.Polygons.Add(Polygon{PolygonDef: PolygonDef{Kind: PolygonKindRmp, Name: "p", WallName: "w", Vertices: make([]Point3D, 3)}})
			b.ShadingSchedules.Add(ShadingSchedule{Target: CasterID(p)})
		}, "shadingSchedules[0].target", "kind-mismatch"},
		{"schedule ambiguous", func(b *Building) {
			o := b.Obstacles.Add(Obstacle{ObsDef: ObsDef{Shape: ObsShapeRect, Name: "NeighborHouse"}})
			b.ShadingSchedules.Add(ShadingSchedule{Target: CasterID(o)})
		}, "shadingSchedules[0].target", "ambiguous-ref"},
		{"face dangling", func(b *Building) { b.Rooms.At(0).Surfaces[0].ShadingFace = "rmp9" }, "rooms[Living].surfaces[0].shadingFace", "dangling-ref"},
		{"face ambiguous", func(b *Building) {
			f := b.Facades.At(0)
			f.Faces = append([]*ReceivingFace{{Name: "SouthWinFace", WallName: "w"}}, f.Faces...)
		}, "rooms[Living].surfaces[1].shadingFace", "ambiguous-ref"},
		{"face surface without exterior", func(b *Building) {
			s := b.Rooms.At(0).Surfaces[0]
			b.Rooms.At(0).Surfaces = append([]*Surface{{Kind: SurfaceInnerWall, Area: buildingF64(1), ShadingFace: s.ShadingFace}}, b.Rooms.At(0).Surfaces...)
		}, "rooms[Living].surfaces[0].shadingFace", "required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := shadedBuilding()
			tc.edit(b)
			err := b.Validate()
			var ves ValidationErrors
			if !errors.As(err, &ves) {
				t.Fatalf("Validate = %v, want %s %s", err, tc.path, tc.code)
			}
			for _, e := range ves {
				if e.Path == tc.path && e.Code == tc.code {
					return
				}
			}
			t.Errorf("Validate = %v, want %s (%s)", err, tc.path, tc.code)
		})
	}

	// 外表面の無い建物に受照面があると日影計算ができない
	b := shadedBuilding()
	for _, r := range b.Rooms.items {
		r.Surfaces = nil
	}
	b.Rooms = Collection[Room, RoomID]{b: b, prefix: "room"}
	b.Facades.At(0).Exterior = ""
	b.ExteriorSurfaces = Collection[ExteriorSurface, ExteriorID]{b: b, prefix: "exs"}
	var ves ValidationErrors
	if err := b.Validate(); !errors.As(err, &ves) || !strings.Contains(err.Error(), "facades[SouthFacade].faces[0]: 受照面") {
		t.Errorf("Validate without exteriors = %v", err)
	}

	// 日影計算をしない(外形面が無い)なら頂点の少ない多角形は使われない(C版も計算する)
	b = shadedBuilding()
	for _, s := range b.Rooms.At(0).Surfaces {
		s.ShadingFace = ""
	}
	if err := b.Facades.Remove(b.Facades.At(0).ID); err != nil {
		t.Fatal(err)
	}
	b.Polygons.Add(Polygon{PolygonDef: PolygonDef{Kind: PolygonKindObs, Name: "p", WallName: "w", Vertices: []Point3D{{}, {X: 1}}}})
	if err := b.Validate(); err != nil {
		t.Errorf("Validate without facades: %v", err)
	}
}

// TestBuildingGeometry_Pos: Validate のエラーの Pos が幾何の要素を書いた行を指す。
func TestBuildingGeometry_Pos(t *testing.T) {
	b := parseGeometryText(t, geometryPartsText)
	b.Obstacles.ByName("Panel").Reflectance = buildingF64(2)
	b.Facades.At(0).Faces[0].Windows = []*FaceWindow{{RmpWindowDef: RmpWindowDef{Name: "added", Reflectance: buildingF64(2)}}}
	b.ShadingSchedules.At(2).Periods[0].ShadingRate = -1
	b.Facades.At(0).Sunblocks[0].Reflectance = buildingF64(3)
	err := b.Validate()
	var ves ValidationErrors
	if !errors.As(err, &ves) {
		t.Fatalf("Validate = %v", err)
	}
	lines := strings.Split(geometryPartsText, "\n")
	want := map[string]string{
		"obstacles[Panel].reflectance":               "rect Panel",
		"shadingSchedules[2].periods[0].shadingRate": "2Box",
		"facades[S].sunblocks[0].reflectance":        "SBLK BARUKONI",
		"facades[S].faces[0].windows[0].reflectance": "", // 追加した窓は位置なし
	}
	for _, e := range ves {
		w, ok := want[e.Path]
		if !ok {
			t.Errorf("unexpected %v", e)
			continue
		}
		delete(want, e.Path)
		if w == "" {
			if e.Pos != 0 {
				t.Errorf("%s: Pos = %d, want 0", e.Path, e.Pos)
			}
			continue
		}
		if e.Pos <= 0 || !strings.Contains(lines[e.Pos-1], w) {
			t.Errorf("%s: Pos = %d, want the line with %q", e.Path, e.Pos, w)
		}
	}
	for p := range want {
		t.Errorf("missing error %s", p)
	}
}

// TestBuildingGeometry_Format: 種類・形状ごとのキーで書いたテキストを読むと同じ Building に戻り、
// テキストを書き直しても変わらない。
func TestBuildingGeometry_Format(t *testing.T) {
	b := parseGeometryText(t, geometryPartsText)
	b.Trees.Add(Tree{TreeDef: TreeDef{Type: TreeTypeA, Name: "Pine", CanopyTopWidth: buildingF64(1.25)}})
	b.Polygons.Add(Polygon{PolygonDef: PolygonDef{Kind: PolygonKindObs, Name: "Tri", WallName: "w",
		Vertices: []Point3D{{X: 0, Y: -3, Z: 0}, {X: 4, Y: -3, Z: 0}, {X: 2, Y: -3, Z: 0.000123}}, GroundReflectance: buildingF64(0.25)}})
	b.ShadowOptions = &ShadowOptions{CellSize: buildingF64(0.05)}
	var t1 bytes.Buffer
	if err := b.Format(&t1); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\tDE 50 ;\n", "-DHWh 1 1 2 0.1 -ref 0.2", "cube Box -xyz 0 0 0 -WDH 2 2 2 -Wa 0 -ref0 0.1 ;",
		"OBS 3 Tri w -xyz 0 -3 0 4 -3 0 2 -3 0.000123 -refg 0.25 ;", "Oak-m2 1/1-0.3-12/31 ;", "rmp=Unknown"} {
		if !strings.Contains(t1.String(), want) {
			t.Errorf("Format does not contain %q:\n%s", want, t1.String())
		}
	}
	b2 := parseGeometryText(t, t1.String())
	var t2 bytes.Buffer
	if err := b2.Format(&t2); err != nil {
		t.Fatal(err)
	}
	if t1.String() != t2.String() {
		t.Errorf("Format → ParseBuilding → Format differs:\n%s\n---\n%s", t1.String(), t2.String())
	}
	d1, _ := b.lowerInputDocument()
	d2, _ := b2.lowerInputDocument()
	for _, name := range []string{"COORDNT", "DIVID", "OBS", "TREE", "POLYGON", "SHDSCHTB"} {
		var s1, s2 *InputSection
		for i := range d1.Sections {
			if d1.Sections[i].Name == name {
				s1 = &d1.Sections[i]
			}
		}
		for i := range d2.Sections {
			if d2.Sections[i].Name == name {
				s2 = &d2.Sections[i]
			}
		}
		if diff := cmp.Diff(s1, s2, docCmpOpts); diff != "" {
			t.Errorf("%s differs after Format → ParseBuilding:\n%s", name, diff)
		}
	}
}

// TestBuildingGeometry_WithExprRefs: 制御・カーテンの式の参照(VarRef)と幾何の参照が同じ Building にあるとき、
// Remove は両方の参照元を数え、式に幾何の名前(受照面・障害物)を書くと解決できない名前として検出される
// (C 版の ctlvptr も受照面・障害物の名前は引かない)。
func TestBuildingGeometry_WithExprRefs(t *testing.T) {
	b := shadedBuilding()
	south, _ := b.ExteriorSurfaces.IDByName("south")
	room := b.Rooms.At(0).ID
	b.Controls.Add(Control{If: &Condition{Left: VarRef{Exterior: south, Var: "Idre"}, Op: ">", Right: ExprVar("100")},
		Settings: []Setting{{Left: ElementVar(ElementID(room), "Tr"), Right: ExprVar("20")}}})
	err := b.ExteriorSurfaces.Remove(south)
	if err == nil {
		t.Fatal("Remove of the referenced exterior succeeded")
	}
	for _, want := range []string{"facades[SouthFacade].exterior", "controls[0].if.left", "rooms[Living].surfaces[0].exterior"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Remove error does not list %s: %v", want, err)
		}
	}
	// 室を消そうとすると、制御の参照と(部位を通じた)受照面は別々に数えられる
	if err := b.Rooms.Remove(room); err == nil || !strings.Contains(err.Error(), "controls[0]") {
		t.Errorf("Remove room referenced by control: %v", err)
	}
	if err := b.Facades.Remove(b.Facades.At(0).ID); err == nil || !strings.Contains(err.Error(), "shadingFace") ||
		strings.Contains(err.Error(), "controls[") {
		t.Errorf("Remove facade: %v", err)
	}

	// 式に受照面・障害物の名前を書いても幾何には解決されない
	for _, name := range []string{"SouthWallFace", "NeighborHouse"} {
		c := b.Clone()
		c.Controls.Add(Control{If: &Condition{Left: ExprVar(name), Op: ">", Right: ExprVar("1")},
			Settings: []Setting{{Left: ElementVar(ElementID(room), "Tr"), Right: ExprVar("20")}}})
		err := c.Validate()
		var ves ValidationErrors
		if !errors.As(err, &ves) {
			t.Errorf("%s: Validate = %v", name, err)
			continue
		}
		found := false
		for _, e := range ves {
			if strings.HasPrefix(e.Path, "controls[1]") && e.Code == "dangling-ref" && strings.Contains(e.Msg, name) {
				found = true
			} else if !strings.HasPrefix(e.Path, "controls[1]") {
				t.Errorf("%s: unexpected %v", name, e)
			}
		}
		if !found {
			t.Errorf("%s: no dangling-ref for the expression: %v", name, err)
		}
	}
}
