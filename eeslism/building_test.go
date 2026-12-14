package eeslism

import (
	"encoding/json"
	"errors"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func fptr(v float64) *float64 { return &v }

// newBoxBuilding は1室の箱型の建物を一から作る(テスト・例で使う)。
func newBoxBuilding() *Building {
	b := NewBuilding()
	b.Title = "box"
	b.Run = &RunOptions{
		Files: RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run:   &RunSpec{Start: &MonthDay{Month: 1, Day: 1}, End: &MonthDay{Month: 1, Day: 1}},
	}
	b.Exterior.GroundReflectance = 0.2
	south := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "south", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute}})
	b.ExteriorSurfaces.Add(ExteriorSurface{Name: "north", Azimuth: ExteriorAzimuth{Kind: AzimuthRelative, Ref: south, Degrees: 180}})
	hor := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "Hor"})

	ali := b.Materials.Add(Material{Name: "ali", Conductivity: 9.3})
	alo := b.Materials.Add(Material{Name: "alo", Conductivity: 23})
	rc := b.Materials.Add(Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})
	gw := b.Materials.Add(Material{Name: "GW", Conductivity: 0.045, VolumetricHeatCapacity: 13e3})

	ext := b.Walls.Add(Wall{Kind: SurfaceExternalWall, Name: "ExtWall", Layers: []Layer{
		{Material: ali},
		{Material: gw, Thickness: fptr(0.05)},
		{Material: rc, Thickness: fptr(0.15)},
		{Material: alo},
	}})
	roof := b.Walls.Add(Wall{Kind: SurfaceRoof, Name: "Roof", Layers: []Layer{
		{Material: gw, Thickness: fptr(0.1)},
		{Material: rc, Thickness: fptr(0.15)},
	}})
	win := b.Windows.Add(Window{WindowDef: WindowDef{Name: "Glass", SolarTransmittance: fptr(0.79), ThermalResistance: fptr(0.16)}})

	b.Rooms.Add(Room{Name: "Room1", Volume: fptr(100), Alc: ConstValue(4.6), Surfaces: []*Surface{
		{Kind: SurfaceExternalWall, Exterior: south, Wall: ext, Area: fptr(12)},
		{Kind: SurfaceWindow, Exterior: south, Area: fptr(3), Windows: []WindowUse{{Window: win}}},
		{Kind: SurfaceRoof, Exterior: hor, Wall: roof, Area: fptr(40)},
	}})
	return b
}

func TestBuilding_AddGetByNameAll(t *testing.T) {
	b := newBoxBuilding()
	if err := b.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	id, ok := b.Rooms.IDByName("Room1")
	if !ok || b.Rooms.Get(id).Name != "Room1" || b.Rooms.ByName("Room1") != b.Rooms.Get(id) {
		t.Fatalf("IDByName/Get/ByName mismatch: %q %v", id, ok)
	}
	if b.Rooms.ByName("none") != nil {
		t.Error("ByName of a missing name should be nil")
	}
	var names []string
	for w := range b.Walls.All() {
		names = append(names, w.Name)
	}
	if strings.Join(names, ",") != "ExtWall,Roof" {
		t.Errorf("All() = %v", names)
	}
	for id, m := range b.Materials.IDs() {
		if m.ID != id || b.Materials.IndexOf(id) < 0 {
			t.Errorf("IDs(): %q vs %q", id, m.ID)
		}
		break
	}
	// ID は別のコレクションと重ならない接頭辞付き
	if !strings.HasPrefix(string(id), "room") || !strings.HasPrefix(string(b.Walls.At(0).ID), "wall") {
		t.Errorf("unexpected ID forms: %q %q", id, b.Walls.At(0).ID)
	}
}

func TestBuilding_RemoveReferenced(t *testing.T) {
	b := newBoxBuilding()
	win := b.Windows.At(0).ID
	err := b.Windows.Remove(win)
	if err == nil || !strings.Contains(err.Error(), "rooms[Room1].surfaces[1].windows[0].window") {
		t.Fatalf("Remove of a referenced window: err = %v", err)
	}
	if b.Windows.Len() != 1 {
		t.Fatal("referenced window was removed")
	}
	// 参照を外せば削除できる
	r := b.Rooms.At(0)
	r.Surfaces = r.Surfaces[:1:1]
	r.Surfaces = append(r.Surfaces, &Surface{Kind: SurfaceRoof, Exterior: b.ExteriorSurfaces.At(2).ID, Wall: b.Walls.At(1).ID, Area: fptr(40)})
	if err := b.Windows.Remove(win); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if b.Windows.Len() != 0 || b.Windows.Has(win) {
		t.Fatal("window was not removed")
	}
	// 既定壁体(Wall を空にした部位が使う壁体)も参照として数える
	r.Surfaces[1].Wall = ""
	if err := b.Walls.Remove(b.Walls.At(0).ID); err == nil || !strings.Contains(err.Error(), "既定壁体") {
		t.Errorf("Remove of a default wall: err = %v", err)
	}
	if err := b.Rooms.Remove("room999"); err == nil {
		t.Error("Remove of a missing ID should fail")
	}
}

func TestBuilding_CloneIndependent(t *testing.T) {
	b := newBoxBuilding()
	want, _ := json.Marshal(b)
	c := b.Clone()
	got, _ := json.Marshal(c)
	if string(got) != string(want) {
		t.Fatalf("Clone differs:\n%s\n%s", want, got)
	}
	// クローンの編集(要素・入れ子・ポインタ・スライス・追加・削除)は元に影響しない
	c.Rooms.At(0).Name = "Changed"
	*c.Rooms.At(0).Volume = 1
	c.Rooms.At(0).Surfaces[0].Area = fptr(99)
	*c.Walls.At(0).Layers[1].Thickness = 0.5
	c.Walls.At(0).Layers[0].Material = c.Materials.At(1).ID
	c.Rooms.At(0).Alc.Expr = "5"
	c.Materials.Add(Material{Name: "X", Conductivity: 1})
	c.Run.Run.Start.Day = 2
	after, _ := json.Marshal(b)
	if string(after) != string(want) {
		t.Fatalf("editing the clone changed the original:\n%s\n%s", want, after)
	}
	// クローンでも同じ ID で引ける・Remove の参照検査がクローン側で働く
	if c.Rooms.Get(b.Rooms.At(0).ID) == nil {
		t.Error("clone does not keep IDs")
	}
	if err := c.Windows.Remove(c.Windows.At(0).ID); err == nil {
		t.Error("Remove on a clone should see the clone's references")
	}
}

func TestBuilding_JSONRoundTrip(t *testing.T) {
	b := newBoxBuilding()
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	var b2 Building
	if err := json.Unmarshal(data, &b2); err != nil {
		t.Fatal(err)
	}
	data2, _ := json.MarshalIndent(&b2, "", "  ")
	if string(data) != string(data2) {
		t.Fatalf("JSON round trip differs:\n%s\n%s", data, data2)
	}
	// 参照は ID で JSON に書かれる
	if !strings.Contains(string(data), `"wall": "wall1"`) {
		t.Errorf("JSON does not reference the wall by ID:\n%s", data)
	}
	// lower の結果も同じ
	d1, err := b.lowerInputDocument()
	if err != nil {
		t.Fatal(err)
	}
	d2, err := b2.Clone().lowerInputDocument()
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(d1, d2, docCmpOpts); diff != "" {
		t.Fatalf("lower after JSON differs:\n%s", diff)
	}
	// 読み込んだ Building に追加しても ID が重ならない
	id := b2.Rooms.Add(Room{Name: "Room2"})
	if id == b.Rooms.At(0).ID {
		t.Errorf("new ID %q collides", id)
	}
}

// TestBuilding_RawPassthrough は Building で表さないセクション(VCFILE・日影の幾何)が
// Raw にそのまま入り、lower で元の位置関係(直前の表現済みセクションの後)に戻ることを確かめる。
func TestBuilding_RawPassthrough(t *testing.T) {
	doc := parseCaseDocument(t, "L2_equipment/boiler_heating/vcfile_qo_test.txt")
	b, err := liftInputDocument(doc)
	if err != nil {
		t.Fatal(err)
	}
	var raw []string
	for _, r := range b.Raw {
		raw = append(raw, r.After+">"+r.Section.Name)
	}
	t.Logf("Raw: %v", raw)
	want := map[string]bool{"VCFILE": false}
	for _, r := range b.Raw {
		if _, ok := want[r.Section.Name]; ok {
			want[r.Section.Name] = true
		}
		switch r.Section.Name {
		case "TITLE", "GDAT", "EXSRF", "WALL", "WINDOW", "SUNBRK", "PCM", "ROOM", "VENT", "RAICH", "RESI", "APPL",
			"EQPCAT", "SYSCMP", "SYSPTH", "CONTL", "COORDNT", "DIVID", "OBS", "TREE", "POLYGON", "SHDSCHTB":
			t.Errorf("modeled section %s is in Raw", r.Section.Name)
		}
	}
	for n, ok := range want {
		if !ok {
			t.Errorf("section %s is not in Raw", n)
		}
	}
	// Raw のセクションは lower 後もそのまま(同じ値)で、順序も保たれる
	out, err := b.lowerInputDocument()
	if err != nil {
		t.Fatal(err)
	}
	var orig, got []InputSection
	for _, s := range doc.Sections {
		if liftKind(s.Name) == "" {
			orig = append(orig, s)
		}
	}
	for _, s := range out.Sections {
		if liftKind(s.Name) == "" {
			got = append(got, s)
		}
	}
	if diff := cmp.Diff(orig, got, docCmpOpts); diff != "" {
		t.Errorf("Raw sections changed (-orig +lowered):\n%s", diff)
	}
	// Raw は JSON でも往復する(表現済みのフィールドは JSON に出ない)
	data, err := json.Marshal(b.Raw)
	if err != nil {
		t.Fatal(err)
	}
	var raw2 []RawSection
	if err := json.Unmarshal(data, &raw2); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(b.Raw, raw2, docCmpOpts); diff != "" {
		t.Errorf("Raw JSON round trip differs:\n%s", diff)
	}
	// Raw に表現済みのセクションを入れると JSON 化できない(二重管理を防ぐ)
	bad := []RawSection{{Section: InputSection{Name: "WALL", Wall: &WallInput{}}}}
	if _, err := json.Marshal(bad); err == nil {
		t.Error("Marshal of a modeled section in Raw should fail")
	}
	bad = []RawSection{{Section: InputSection{Name: "OBS", Obs: &ObsInput{}}}}
	if _, err := json.Marshal(bad); err == nil {
		t.Error("Marshal of a geometry section in Raw should fail")
	}
}

// TestBuilding_EditMatchesTextEdit は Building の編集で計算した結果が、同じ編集をテキストに
// 施して計算した結果とバイト一致することを確かめる(Building が入力の意味を保っていること)。
func TestBuilding_EditMatchesTextEdit(t *testing.T) {
	const rel = "L1_basic/simple_room_vent/simple_room_vent_test.txt"
	text, err := os.ReadFile(filepath.Join(buildingCaseRoot, rel))
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(text), "TestRoom  Vol=100.0", "TestRoom  Vol=150.0", 1)
	edited = strings.Replace(edited, "-E:ExtWall  RC-150 FPS-50 GPB-12", "-E:ExtWall  RC-150 FPS-100 GPB-12", 1)
	if edited == string(text) {
		t.Fatal("text edit did not apply")
	}
	// テキストを編集した入力で計算
	want := runEditedCase(t, rel, edited, nil)
	got := runEditedCase(t, rel, string(text), func(d *InputDocument) *InputDocument {
		b, err := liftInputDocument(d)
		if err != nil {
			t.Fatalf("lift: %v", err)
		}
		b = b.Clone()
		*b.Rooms.ByName("TestRoom").Volume = 150
		w := b.Walls.ByName("ExtWall")
		for i, l := range w.Layers {
			if l.Material != "" && b.Materials.Get(l.Material).Name == "FPS" {
				w.Layers[i].Thickness = fptr(0.1) // m
			}
		}
		out, err := b.lowerInputDocument()
		if err != nil {
			t.Fatalf("lower: %v", err)
		}
		return out
	})
	// 入力テキストとその前処理結果(.ewk)は違って当然なので、計算結果(.es)と標準出力を比べる
	for _, o := range []caseOutputs{want, got} {
		for name := range o.files {
			if !strings.HasSuffix(name, ".es") {
				delete(o.files, name)
			}
		}
	}
	compareCaseOutputs(t, "Building edit vs text edit", want, got)
	base := runEditedCase(t, rel, string(text), nil)
	if string(base.files["simple_room_vent_test_rm.es"]) == string(got.files["simple_room_vent_test_rm.es"]) {
		t.Error("the edit did not change the result")
	}
}

// runEditedCase はケースのディレクトリを複製し、入力を text に置き換えて計算する。
func runEditedCase(t *testing.T, rel, text string, hook func(*InputDocument) *InputDocument) caseOutputs {
	t.Helper()
	in := copyCaseDir(t, rel)
	if err := os.WriteFile(in, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
	return runCaseFile(t, in, hook)
}

// TestUnitInverseRoundTrip は単位換算の逆変換が浮動小数点で厳密に往復することを確かめる
// (lift で SI にした値を lower で元のテキスト単位に戻すと、build が同じ値を得る)。
func TestUnitInverseRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	vals := []float64{0, 1, 12, 50, 0.1, 0.3, 150, 1e-9, 1e9, 1896, 0.0451, 12.5, 3.3333333333333335}
	for i := 0; i < 20000; i++ {
		switch i % 3 {
		case 0:
			vals = append(vals, r.Float64()*1000)
		case 1:
			vals = append(vals, math.Round(r.Float64()*1e4)/10)
		default:
			vals = append(vals, math.Float64frombits(r.Uint64()>>2)) // 広い範囲
		}
	}
	for _, x := range vals {
		if math.IsInf(x, 0) || math.IsNaN(x) {
			continue
		}
		// テキストの mm → SI の m → テキストの mm
		if si := *mmToM(&x); *mmToM(mmFromM(&si)) != si {
			t.Fatalf("mm: x=%v si=%v back=%v", x, si, *mmFromM(&si))
		}
		if si := croToSI(x); croToSI(croFromSI(si)) != si {
			t.Fatalf("cro: x=%v si=%v back=%v", x, si, croFromSI(si))
		}
	}
	// 人が SI で書いた値(0.05 m 等)は短い mm(50)に戻る
	if got := *mmFromM(fptr(0.05)); got != 50 {
		t.Errorf("mmFromM(0.05) = %v, want 50", got)
	}
	if got := croFromSI(1896e3); got != 1896 {
		t.Errorf("croFromSI(1896e3) = %v, want 1896", got)
	}
}

// TestBuilding_LiftErrors は Building で表せない InputDocument を lift が *LiftError で拒み、
// 同じセクションの2回目・依存先より前のセクションは拒まずに構築の順(buildOrder)に記録することを確かめる。
func TestBuilding_LiftErrors(t *testing.T) {
	doc := parseCaseDocument(t, "L1_basic/simple_room_vent/simple_room_vent_test.txt")
	var idx = map[string]int{}
	for i, s := range doc.Sections {
		idx[s.Name] = i
	}
	type want struct {
		lift  bool     // *LiftError
		order []string // 構築の順(前のセクションは "-名前")
	}
	cases := map[string]struct {
		mut  func(d *InputDocument)
		want want
	}{
		"duplicate EXSRF": {func(d *InputDocument) {
			d.Sections = append(d.Sections, d.Sections[idx["EXSRF"]])
		}, want{order: []string{"TITLE", "GDAT", "-EXSRF", "WALL", "WINDOW", "ROOM", "VENT", "EQPCAT", "SYSCMP", "SYSPTH", "EXSRF"}}},
		"ROOM before WALL": {func(d *InputDocument) {
			d.Sections[idx["WALL"]], d.Sections[idx["ROOM"]] = d.Sections[idx["ROOM"]], d.Sections[idx["WALL"]]
		}, want{order: []string{"TITLE", "GDAT", "EXSRF", "ROOM", "WINDOW", "WALL", "VENT", "EQPCAT", "SYSCMP", "SYSPTH"}}},
		"VENT unknown room": {func(d *InputDocument) {
			d.Sections = append(d.Sections, InputSection{Name: "VENT", Vent: &VentInput{Rooms: []VentDef{{RoomName: "Nowhere"}}}})
		}, want{lift: true}},
	}
	for name, tc := range cases {
		d := *doc
		d.Sections = append([]InputSection(nil), doc.Sections...)
		tc.mut(&d)
		b, err := liftInputDocument(&d)
		var le *LiftError
		if tc.want.lift {
			if !errors.As(err, &le) {
				t.Errorf("%s: err = %v, want *LiftError", name, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: err = %v", name, err)
			continue
		}
		var got []string
		for _, st := range b.buildOrder {
			k := st.kind
			if st.sec != nil {
				k = "-" + k
			}
			got = append(got, k)
		}
		if strings.Join(got, " ") != strings.Join(tc.want.order, " ") {
			t.Errorf("%s: buildOrder = %v, want %v", name, got, tc.want.order)
		}
	}
}
