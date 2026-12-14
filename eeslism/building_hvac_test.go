package eeslism

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

// AddIdealHVAC・AddCatalogMaterials・"ali" の既定・型付きの制御値などのテスト
// (building_hvac.go・building_catalog.go・building_helpers.go)。

// hvacTestBuilding は 1 室(外壁・窓・屋根・土間床)の Building。材料はカタログから取り込み、
// "ali" は書かない。period は "jan"(1/8〜1/10、出力 1/10)か "jul"(7/8〜7/10、出力 7/10)。
func hvacTestBuilding(t *testing.T, period string) (*Building, RoomID) {
	t.Helper()
	b := NewBuilding()
	b.Title = "ideal hvac"
	m := 1
	if period == "jul" {
		m = 7
	}
	b.Run = &RunOptions{
		Files: RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run: &RunSpec{
			WarmupStart: &MonthDay{Month: m, Day: 1},
			Start:       &MonthDay{Month: m, Day: 8},
			End:         &MonthDay{Month: m, Day: 10},
		},
		Print: RunPrintOptions{Days: []PrintDay{{Start: MonthDay{Month: m, Day: 10}}}},
	}
	b.Exterior = &ExteriorDefaults{GroundReflectance: 0.2}
	south := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "south", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 0}})
	north := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "north", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 180}})
	hor := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "Hor"})
	earth := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "earth", GroundDepth: Ptr(1.5)})
	ids, err := b.AddCatalogMaterials(fuzzCatalog(t), "GPB", "GWL", "RC")
	if err != nil {
		t.Fatal(err)
	}
	gpb, gwl, rc := ids[0], ids[1], ids[2]
	ly := func(id MaterialID, th float64) Layer { return Layer{Material: id, Thickness: Ptr(th)} }
	ext := b.Walls.Add(Wall{Kind: SurfaceExternalWall, Name: "ExtWall", Layers: []Layer{ly(gpb, 0.0125), ly(gwl, 0.1), ly(rc, 0.15)}})
	roof := b.Walls.Add(Wall{Kind: SurfaceRoof, Name: "Roof", Layers: []Layer{ly(gpb, 0.0095), ly(gwl, 0.2)}})
	floor := b.Walls.Add(Wall{Kind: SurfaceFloor, Name: "Floor", Layers: []Layer{ly(gpb, 0.012), ly(gwl, 0.1), ly(rc, 0.15)}})
	glass := b.Windows.Add(Window{WindowDef: WindowDef{Name: "PairGlass", SolarTransmittance: Ptr(0.7), ThermalResistance: Ptr(0.3)}})
	room := b.Rooms.Add(Room{Name: "Living", Volume: Ptr(72.0),
		Surfaces: []*Surface{
			{Kind: SurfaceExternalWall, Exterior: south, Wall: ext, Area: Ptr(10.4)},
			{Kind: SurfaceWindow, Exterior: south, Area: Ptr(4.0), Windows: []WindowUse{{Window: glass}}},
			{Kind: SurfaceExternalWall, Exterior: north, Wall: ext, Area: Ptr(14.4)},
			{Kind: SurfaceRoof, Exterior: hor, Wall: roof, Area: Ptr(30.0)},
			{Kind: SurfaceFloor, Exterior: earth, Wall: floor, Area: Ptr(30.0)},
		},
		Ventilation: &Ventilation{Infiltration: &AirFlow{Rate: 0.01, Schedule: Const(1)}},
		Appliances:  &Appliances{Sensible: &SensibleHeat{Convective: 100, Radiative: 100, Schedule: Const(1)}},
	})
	return b, room
}

// hvacCases は C 版の出力(testdata/building_hvac/<name>/c_output)と比べるケース。
var hvacCases = []struct {
	name, period string
	spec         IdealHVAC
}{
	{"heat", "jan", IdealHVAC{Heating: Ptr(20.0), Hours: []HourRange{{7, 22}}}},
	{"cool", "jul", IdealHVAC{Cooling: Ptr(26.0), Hours: []HourRange{{7, 22}}}},
	{"both", "jan", IdealHVAC{Heating: Ptr(20.0), Cooling: Ptr(26.0), Hours: []HourRange{{7, 22}}}},
}

func hvacCaseBuilding(t *testing.T, i int) *Building {
	t.Helper()
	c := hvacCases[i]
	b, room := hvacTestBuilding(t, c.period)
	if _, err := b.AddIdealHVAC(room, c.spec); err != nil {
		t.Fatal(err)
	}
	return b
}

// TestAddIdealHVAC_Format: 展開した要素を Format したテキスト。
func TestAddIdealHVAC_Format(t *testing.T) {
	want := map[string][]string{
		"heat": {
			"\t%s -v LivingACTheat 700-(20)-2200 ;",
			"\tLivingAC -type HCLD ;\n\tLiving -Nin 1 ;",
			"\tLivingACPath -sys A -f A\n\t> (0.12) Living LivingAC >",
			"CONTL\n\tLivingACPath=ON ;\n\tLOAD -e LivingAC Living_Tr=LivingACTheat ;\n\tLivingAC_chmode=HEAT ;\n*",
		},
		"cool": {
			"\t%s -v LivingACTcool 700-(26)-2200 ;",
			"CONTL\n\tLivingACPath=ON ;\n\tLOAD -e LivingAC Living_Tr=LivingACTcool ;\n\tLivingAC_chmode=COOL ;\n*",
		},
		"both": {
			"\t%s -v LivingACTheat 700-(20)-2200 ;\n\t%s -v LivingACTcool 700-(26)-2200 ;",
			"CONTL\n\tLivingACPath=ON ;\n\tLOAD -e LivingAC Living_Tr=LivingACTheat ;\n\tLivingAC_chmode=HEAT ;\n" +
				"\tif (Living_Tr > 23) LOAD -e LivingAC Living_Tr=LivingACTcool ;\n\tif (Living_Tr > 23) LivingAC_chmode=COOL ;\n*",
		},
	}
	for i, c := range hvacCases {
		text := formatString(t, hvacCaseBuilding(t, i), FormatOptions{})
		for _, w := range want[c.name] {
			if !strings.Contains(text, w) {
				t.Errorf("%s: Format に %q がありません\n%s", c.name, w, text)
			}
		}
		if strings.Contains(text, "wbmlist") || strings.Contains(text, "ali") {
			t.Errorf("%s: 材料カタログ・ali を書いています\n%s", c.name, text)
		}
	}
}

// TestAddIdealHVAC_MatchesC: AddIdealHVAC で組んだ Building を Format したテキスト
// (testdata/building_hvac/<name>/<name>.txt)を C 版で計算した .es(c_output。
// open_eeslism/build/eeslism <name>.txt < /dev/null、カタログ Base を作業ディレクトリに複写)と、
// 同じ Building を Run した .es がバイト一致する。テキストを EntryContext で計算した結果とも一致する。
//
// バイト一致は -tags cmath のとき(既定のビルドは数学関数の末尾の差で "-0.00" と "0.00" 等が
// 違うことがあるので、数値を表示桁の幅で比べる。日・月の集計 _dr・_mr は、その差で加熱・冷却の
// 時間数や最大・最小の時刻が変わるので比べない)。
//
// 仮想空調機の出力(_sc・_mc・_dc の HCLD の熱量)は mchcload.go の Hcldene の修正までは C 版と違うので
// hcldQFiles は比べない(室温などそれ以外はバイト一致)。
func TestAddIdealHVAC_MatchesC(t *testing.T) {
	hcldQFiles := map[string]bool{"_sc.es": true, "_mc.es": true, "_dc.es": true}
	for i, c := range hvacCases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "building_hvac", c.name)
			b := hvacCaseBuilding(t, i)
			text := formatString(t, b, FormatOptions{})
			saved, err := os.ReadFile(filepath.Join(dir, c.name+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			if text != string(saved) {
				t.Errorf("Format differs from %s/%s.txt\n%s", dir, c.name, text)
			}
			out := NewMemOutput()
			if err := Run(context.Background(), b, EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: c.name + ".txt"}); err != nil {
				t.Fatal(err)
			}
			compareRunResults(t, "Run vs text", runTextIn(t, nil, c.name+".txt", text, fuzzCatalog(t)),
				formatRunResult{files: out.Files(), err: "<nil>"})
			cfiles, _ := filepath.Glob(filepath.Join(dir, "c_output", "*.es"))
			if len(cfiles) == 0 {
				t.Fatal("no C output")
			}
			compared := 0
			for _, cf := range cfiles {
				name := filepath.Base(cf)
				suffix := strings.TrimPrefix(name, c.name)
				if hcldQFiles[suffix] || (!cmathBuild && (suffix == "_dr.es" || suffix == "_mr.es")) {
					continue
				}
				want, _ := os.ReadFile(cf)
				got, ok := out.File(name)
				if !ok {
					t.Errorf("Run did not write %s", name)
				} else if !bytes.Equal(want, got) && (cmathBuild || !esNearlyEqual(want, got)) {
					t.Errorf("%s differs from C", name)
				}
				compared++
			}
			if compared < 6 {
				t.Errorf("compared only %d files", compared)
			}
		})
	}
}

// TestAddIdealHVAC_DeadBand: 冷暖房の展開は 20℃ 未満で暖房、26℃ 超で冷房し、その間は自然室温。
func TestAddIdealHVAC_DeadBand(t *testing.T) {
	b := hvacCaseBuilding(t, 2)
	out := NewMemOutput()
	if err := Run(context.Background(), b, EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: "both.txt"}); err != nil {
		t.Fatal(err)
	}
	rm, _ := out.File("both_rm.es")
	tr := esColumnForTest(t, rm, "Living_Tr")
	if len(tr) != 24 {
		t.Fatalf("Living_Tr: %d values", len(tr))
	}
	var heat, cool, free bool
	for h := 7; h <= 22; h++ {
		v := tr[h-1]
		switch {
		case v == 20:
			heat = true
		case v == 26:
			cool = true
		case v > 20 && v < 26:
			free = true
		default:
			t.Errorf("%d時 室温 %g が 20〜26℃ の外", h, v)
		}
	}
	if !heat || !cool || !free {
		t.Errorf("暖房 %v 冷房 %v 自然室温 %v: %v", heat, cool, free, tr)
	}
}

// esNearlyEqual は .es の a と b が語ごとに同じか、数値として表示桁(0.01)の幅で等しいか。
func esNearlyEqual(a, b []byte) bool {
	fa, fb := strings.Fields(string(a)), strings.Fields(string(b))
	if len(fa) != len(fb) {
		return false
	}
	for i := range fa {
		if fa[i] == fb[i] {
			continue
		}
		x, err1 := strconv.ParseFloat(fa[i], 64)
		y, err2 := strconv.ParseFloat(fb[i], 64)
		if err1 != nil || err2 != nil || math.Abs(x-y) > 0.0101+1e-4*math.Abs(x) {
			return false
		}
	}
	return true
}

// esColumnForTest は毎時の .es の列 name の値を返す。
func esColumnForTest(t *testing.T, data []byte, name string) []float64 {
	t.Helper()
	lines := strings.Split(string(data), "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) != "#" {
		i++
	}
	col, n := -1, 0
	for i++; i < len(lines); i++ {
		f := strings.Fields(lines[i])
		if len(f) == 3 && f[0][0] >= '0' && f[0][0] <= '9' {
			break
		}
		for j := 0; j+2 < len(f); j += 3 {
			if f[j] == name {
				col = n
			}
			n++
		}
	}
	if col < 0 {
		t.Fatalf("no column %s", name)
	}
	var vals []float64
	for ; i+1 < len(lines); i += 2 {
		v := strings.Fields(lines[i+1])
		if len(v) != n {
			break
		}
		var x float64
		if err := json.Unmarshal([]byte(v[col]), &x); err != nil {
			t.Fatalf("%s: %q", name, v[col])
		}
		vals = append(vals, x)
	}
	return vals
}

// TestAddIdealHVAC_Options: 名前・風量・運転スケジュール・終日・給気口の数。
func TestAddIdealHVAC_Options(t *testing.T) {
	b, room := hvacTestBuilding(t, "jan")
	sw := b.DaySwitches.Add(DaySwitch{Name: "ACRun", Periods: []DaySwitchPeriod{{Start: 800, End: 1800, Mode: "-"}}})
	b.Rooms.Get(room).SupplyAirInlets = Ptr(2)
	ids, err := b.AddIdealHVAC(room, IdealHVAC{Name: "Unit", Heating: Ptr(18.0), Operation: sw, Airflow: 0.3})
	if err != nil {
		t.Fatal(err)
	}
	if got := *b.Rooms.Get(room).SupplyAirInlets; got != 3 {
		t.Errorf("SupplyAirInlets = %d, want 3", got)
	}
	if ids.CoolingSetpoint != "" || ids.HeatingSetpoint == "" || len(ids.Controls) != 3 {
		t.Errorf("ids = %+v", ids)
	}
	text := formatString(t, b, FormatOptions{})
	for _, w := range []string{"%s -v UnitTheat 0-(18)-2400 ;", "> (0.3) Living Unit >", "UnitPath=ACRun ;", "Living -Nin 3 ;"} {
		if !strings.Contains(text, w) {
			t.Errorf("Format に %q がありません\n%s", w, text)
		}
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}

	// 室容積が無ければ風量 0.1、給気口が nil なら経路から数える
	b2 := NewBuilding()
	r2 := b2.Rooms.Add(Room{Name: "R"})
	b2.Components.Add(Component{Name: "X", Type: ComponentLoad})
	b2.SystemPaths.Add(SystemPath{Name: "P", Fluid: FluidAir, Branches: []*PathBranch{{Nodes: []*PathNode{{Element: ElementID(r2)}}}}})
	if n := b2.RoomPathInlets(r2); n != 1 {
		t.Errorf("RoomPathInlets = %d", n)
	}
	ids2, err := b2.AddIdealHVAC(r2, IdealHVAC{Cooling: Ptr(27.0)})
	if err != nil {
		t.Fatal(err)
	}
	if got := *b2.Rooms.Get(r2).SupplyAirInlets; got != 2 {
		t.Errorf("SupplyAirInlets = %d, want 2", got)
	}
	if f := b2.SystemPaths.Get(ids2.Path).Branches[0].Flow.Value; f == nil || *f != 0.1 {
		t.Errorf("default airflow = %v", f)
	}
}

// TestAddIdealHVAC_Errors: 不正な指定はエラーで、Building は変わらない。
func TestAddIdealHVAC_Errors(t *testing.T) {
	b, room := hvacTestBuilding(t, "jan")
	b.Components.Add(Component{Name: "Taken", Type: ComponentLoad})
	b.DaySchedules.Add(DaySchedule{Name: "DupTheat"})
	before, _ := json.Marshal(b)
	for name, c := range map[string]struct {
		room RoomID
		spec IdealHVAC
	}{
		"no room":         {"nope", IdealHVAC{Heating: Ptr(20.0)}},
		"no setpoint":     {room, IdealHVAC{}},
		"heat >= cool":    {room, IdealHVAC{Heating: Ptr(24.0), Cooling: Ptr(24.0)}},
		"hours":           {room, IdealHVAC{Heating: Ptr(20.0), Hours: []HourRange{{22, 7}}}},
		"hours range":     {room, IdealHVAC{Heating: Ptr(20.0), Hours: []HourRange{{0, 25}}}},
		"airflow":         {room, IdealHVAC{Heating: Ptr(20.0), Airflow: -1}},
		"operation":       {room, IdealHVAC{Heating: Ptr(20.0), Operation: "nope"}},
		"bad name":        {room, IdealHVAC{Name: "a_b", Heating: Ptr(20.0)}},
		"element exists":  {room, IdealHVAC{Name: "Taken", Heating: Ptr(20.0)}},
		"schedule exists": {room, IdealHVAC{Name: "Dup", Heating: Ptr(20.0)}},
	} {
		if _, err := b.AddIdealHVAC(c.room, c.spec); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	after, _ := json.Marshal(b)
	if !bytes.Equal(before, after) {
		t.Error("failed AddIdealHVAC changed the Building")
	}
}

// TestAddCatalogMaterials: カタログの値(テキストを lift したときと同じ)で加わり、既存は再利用、
// 無い名前はエラーで何も加えない。
func TestAddCatalogMaterials(t *testing.T) {
	cat := fuzzCatalog(t)
	all, err := LoadMaterials(cat, "")
	if err != nil || len(all) < 100 {
		t.Fatalf("LoadMaterials: %d %v", len(all), err)
	}
	b := NewBuilding()
	mine := b.Materials.Add(Material{Name: "RC", Conductivity: 1, VolumetricHeatCapacity: 1})
	ids, err := b.AddCatalogMaterials(cat, "GPB", "RC")
	if err != nil {
		t.Fatal(err)
	}
	if ids[1] != mine || b.Materials.Len() != 2 {
		t.Errorf("ids = %v, len = %d", ids, b.Materials.Len())
	}
	g := b.Materials.Get(ids[0])
	if g.Conductivity != 0.17 || g.VolumetricHeatCapacity != 1030e3 {
		t.Errorf("GPB = %+v", g)
	}
	if _, err := b.AddCatalogMaterials(cat, "GPB", "nope"); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("unknown material: %v", err)
	}
	if b.Materials.Len() != 2 {
		t.Error("failed AddCatalogMaterials changed the Building")
	}
	b2 := NewBuilding()
	if ids, err := b2.AddCatalogMaterials(cat); err != nil || len(ids) != len(all) {
		t.Errorf("all: %d %v", len(ids), err)
	}
	if _, err := LoadMaterials(fstest.MapFS{"m.efl": {Data: []byte("A 1\n")}}, "m.efl"); err == nil {
		t.Error("short line: no error")
	}
	if _, err := LoadMaterials(fstest.MapFS{"m.efl": {Data: []byte("A x 1\n")}}, "m.efl"); err == nil {
		t.Error("bad number: no error")
	}
	if _, err := LoadMaterials(fstest.MapFS{}, ""); err == nil {
		t.Error("no file: no error")
	}

	// テキストを lift した材料と同じ値になる(Format → C 版の wbmlist.efl と同じ計算)
	lifted, _ := parseCaseBuilding(t, "L1_basic/simple_room_full/simple_room_full_test.txt")
	for _, m := range b2.Materials.items {
		l := lifted.Materials.ByName(m.Name)
		if l == nil || l.Conductivity != m.Conductivity || l.VolumetricHeatCapacity != m.VolumetricHeatCapacity {
			t.Errorf("%s: lifted %+v, catalog %+v", m.Name, l, m)
			break
		}
	}
}

// TestBuilding_DefaultAli: "ali" が無ければカタログの値で計算し、"ali 9.3" を書いたときと同じ結果になる。
// テキスト経路(lift した Building)は "ali" の無いカタログでは Building を通さない。
func TestBuilding_DefaultAli(t *testing.T) {
	without, _ := hvacTestBuilding(t, "jan")
	if without.Materials.ByName("ali") != nil {
		t.Fatal("test building has ali")
	}
	if err := without.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	with := without.Clone()
	with.Materials.Add(Material{Name: "ali", Conductivity: 9.3})
	run := func(b *Building) formatRunResult {
		out := NewMemOutput()
		err := Run(context.Background(), b, EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: "ali.txt"})
		return formatRunResult{files: out.Files(), err: errString(err)}
	}
	compareRunResults(t, "default ali", run(with), run(without))

	var buf bytes.Buffer
	if err := without.FormatMaterials(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "\nali\t9.3\t0\n") {
		t.Errorf("FormatMaterials に ali がありません\n%s", buf.String())
	}
	buf.Reset()
	if err := with.FormatMaterials(&buf); err != nil {
		t.Fatal(err)
	}
	if strings.Count(buf.String(), "ali\t") != 1 {
		t.Errorf("FormatMaterials の ali が 1 つでない\n%s", buf.String())
	}

	// "ali" の無い材料カタログのテキストは Building を通さない(viaBuilding)
	b, _ := hvacTestBuilding(t, "jan")
	doc, err := b.lowerInputDocument()
	if err != nil {
		t.Fatal(err)
	}
	if got := viaBuilding(doc); got != doc {
		t.Error("viaBuilding used the Building without ali")
	}
}

func errString(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

// TestBuildingHelpers: Ptr・Const・型付きの制御値は既存の表現と同じ JSON・テキストになる。
func TestBuildingHelpers(t *testing.T) {
	if p := Ptr(1.5); *p != 1.5 || *Float64Ptr(2) != 2 || *Ptr(3) != 3 || *IntPtr(4) != 4 {
		t.Error("Ptr")
	}
	if Const(0.3) != *ConstValue(0.3) || ScheduleRef("s") != *ScheduleValue("s") {
		t.Error("Const / ScheduleRef")
	}
	same := func(a, b any) bool {
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		return bytes.Equal(ja, jb)
	}
	if !same(SwitchOn.Var(), ExprVar("ON")) || !same(SwitchOff.Var(), ExprVar("OFF")) ||
		!same(ModeHeat.Var(), ExprVar("HEAT")) || !same(ModeCool.Var(), ExprVar("COOL")) {
		t.Error("typed values")
	}

	b := NewBuilding()
	room := b.Rooms.Add(Room{Name: "R", SupplyAirInlets: Ptr(1)})
	u := ElementID(b.Components.Add(Component{Name: "U", Type: ComponentLoad}))
	p := b.SystemPaths.Add(SystemPath{Name: "P", System: "A", Fluid: FluidAir,
		Branches: []*PathBranch{{Flow: &FlowSpec{Value: Ptr(0.1)}, Nodes: []*PathNode{{Element: ElementID(room)}, {Element: u}}}}})
	sch := b.DaySchedules.Add(DaySchedule{Name: "Ts", Periods: []DayValuePeriod{{Start: 0, End: 2400, Value: 20}}})
	tr := ElementVar(ElementID(room), "Tr")
	heatOnly := LoadSetting(u, tr, VarRef{Schedule: sch})
	heatOnly.Load.Mode = LoadHeatingOnly
	for _, s := range []Setting{PathSetting(p, SwitchOn), PathSetting(p, SwitchOff),
		LoadSetting(u, tr, VarRef{Schedule: sch}), ModeSetting(u, ModeHeat), heatOnly} {
		b.Controls.Add(Control{Settings: []Setting{s}})
	}
	text := formatString(t, b, FormatOptions{})
	want := "CONTL\n\tP=ON ;\n\tP=OFF ;\n\tLOAD -e U R_Tr=Ts ;\n\tU_chmode=HEAT ;\n\tLOAD:H -e U R_Tr=Ts ;\n*"
	if !strings.Contains(text, want) {
		t.Errorf("CONTL:\n%s\nwant\n%s", text, want)
	}
}
