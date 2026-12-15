package eeslism

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// liftFuzzRegressCase はファジングの回帰ケースの入力をパースして lift する。
// パースで入力エラーになった(Building を作る前に止まる)ときは parsed=false。
func liftFuzzRegressCase(t *testing.T, tc fuzzRegressCase) (b *Building, liftErr error, parsed bool) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fuzz.txt")
	if err := os.WriteFile(p, []byte(fuzzRegressInput(t, tc)), 0644); err != nil {
		t.Fatal(err)
	}
	var doc *InputDocument
	err := EntryWithOptions(p, fuzzEflPath(t), EntryOptions{Stdout: io.Discard, Stderr: io.Discard,
		docHook: func(d *InputDocument) *InputDocument {
			doc = d
			panic(errStopAfterParse)
		}})
	var pe *PanicError
	if !errors.As(err, &pe) || pe.Value != errStopAfterParse {
		return nil, nil, false
	}
	b, liftErr = liftInputDocument(doc)
	return b, liftErr, true
}

// TestBuilding_ValidateFuzzRegress は、ファジングで見つかった壊れた入力(entry_fuzz_regress*_test.go)
// のうち外皮の入力エラーを Building の段階(lift の *LiftError または Validate)で検出できることを
// 確かめる。テキスト経路ではいずれも build・計算の途中で *ExitError になる入力。
//
// 機器・系統・制御の入力エラーは wantSystem(lift の *LiftError と Validate)。
// 検出できないもの(パースで止まるもの、内部変数名の解決・実行時のエラー)は
// 対象外で、件数だけを記録する。
func TestBuilding_ValidateFuzzRegress(t *testing.T) {
	// ケース名 → 期待する検出(LiftError なら "lift"、Validate なら Path と Code の組を1つ以上含む)
	want := map[string][]string{
		"Windowschdlr_no_switch_schedule":    {"rooms[TestRoom].surfaces[1].windowSwitch required"},
		"RMcf_collector_layer_at_end":        {"walls[SolarRoof].layers[0] invalid"},
		"027_Radshfc":                        {"rooms[TestRoom].surfaces required"},
		"030_Rmexct":                         {"walls[0].layers required"},
		"033_Roomelm":                        {"walls[FloorPanel].layers[0] invalid"},
		"055_Wallfdc":                        {"walls[Floor].layers required"},
		"057_Wallfdc":                        {"walls[SolarRoof].layers[0] invalid"},
		"060_Windowschdlr":                   {"walls[0].layers required"},
		"061_Windowschdlr":                   {"walls[2].layers required"},
		"062_Windowschdlr":                   {"walls[0].layers required"},
		"050_Sysupv":                         {"walls[0].layers required"},
		"068_buildRoom":                      {"rooms[E].surfaces[0].kind required"},
		"071_buildRoom":                      {"rooms[R].surfaces[0].nextRoom dangling-ref"},
		"GDAT_missing":                       {"run required"},
		"GDAT_no_RUN":                        {"run.run required"},
		"GDAT_FILE_w_missing_without_VCFILE": {"run.files.weather required"},
		"SCHNM_season_not_found":             {"switchSchedules[ACSSNLD].entries[0].season dangling-ref"},
		"SCHNM_weekday_not_found":            {"switchSchedules[ACSSNLD].entries[0].weekdays dangling-ref"},
		"SCHNM_value_schedule_not_found":     {"schedules[LDResi].entries[0].day dangling-ref"},
		"SCHNM_switch_schedule_not_found":    {"switchSchedules[ACSSNLD].entries[0].day dangling-ref"},
		// 以下は短く切ったシードで GDAT が無い(テキスト経路では別の入力エラーが先に出る)
		"016_Elmalloc":   {"run required"},
		"064_buildPath":  {"run required"},
		"150_pflowstrct": {"run required"},
		"063_buildAppl":  {"lift"},
		"076_buildVent":  {"lift"},
		// reach_*(手前の検査に掛からない、誤りが1つだけの入力)
		"reach_idscw_unknown_window_switch": {"rooms[TestRoom].surfaces[1].windowSwitch dangling-ref"},
		"reach_buildResi_unknown_room":      {"lift"},
	}
	// 機器・系統・制御(building_system_*.go)で検出するもの
	for k, v := range wantSystem {
		want[k] = v
	}
	// 値・式の欄の名前(building_validate_expr.go)で検出するもの
	for k, v := range wantExpr {
		want[k] = v
	}
	var all []fuzzRegressCase
	for _, cs := range [][]fuzzRegressCase{fuzzRegressCasesCore, fuzzRegressCasesA, fuzzRegressCasesB, fuzzRegressCasesC} {
		all = append(all, cs...)
	}
	seen := map[string]bool{}
	nParse, nUndetected := 0, 0
	for _, tc := range all {
		b, liftErr, parsed := liftFuzzRegressCase(t, tc)
		exp, expected := want[tc.name]
		seen[tc.name] = true
		var got []string
		switch {
		case !parsed:
			nParse++
		case liftErr != nil:
			var le *LiftError
			if !errors.As(liftErr, &le) {
				t.Errorf("%s: lift error %v is not *LiftError", tc.name, liftErr)
			}
			got = []string{"lift"}
		default:
			if err := b.Validate(); err != nil {
				var ves ValidationErrors
				if !errors.As(err, &ves) {
					t.Fatalf("%s: Validate returned %T", tc.name, err)
				}
				for _, ve := range ves {
					got = append(got, ve.Path+" "+ve.Code)
				}
			}
		}
		if !expected {
			if parsed && len(got) == 0 {
				nUndetected++
			} else if len(got) > 0 {
				t.Errorf("%s: unexpectedly detected at Building level: %v (add it to want if it is an envelope error)", tc.name, got)
			}
			continue
		}
		for _, e := range exp {
			found := false
			for _, g := range got {
				found = found || g == e
			}
			if !found {
				t.Errorf("%s: want %q in %v", tc.name, e, got)
			}
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("unknown regress case %s", name)
		}
	}
	t.Logf("%d regress cases: %d detected at Building level (%d by equipment/system/control, %d by names in value/expression fields), %d stop at parse, %d not detectable (runtime)",
		len(all), len(want), len(wantSystem), len(wantExpr), nParse, nUndetected)
}

// wantExpr は TestBuilding_ValidateFuzzRegress のうち値・式の欄の名前の検査
// (ValueRef.Expr・VarRef.Expr・カーテンの条件式)で検出する回帰ケース。
var wantExpr = map[string][]string{
	// RESI の在室率に未定義のスケジュール名(C はセグメンテーション違反)
	"001_Qischdlr": {"rooms[CBE].occupants.human.occupancy.expr dangling-ref"},
	// EXSRF の alo= に未定義の名前(C はセグメンテーション違反)
	"020_Htrcf": {"exteriorSurfaces[sroof].alo.ref.expr dangling-ref"},
	// 部位の fsol= に未定義の名前(C はセグメンテーション違反)
	"029_Rmexct": {"rooms[LD].surfaces[2].fsol.expr dangling-ref"},
	// カーテンの条件式が壊れている(C は NULL 参照で落ちる)
	"contrlif_unresolved_variable": {"rooms[TestRoom].surfaces[4].curtain.condition.op range",
		"rooms[TestRoom].surfaces[4].curtain.condition.right.element dangling-ref"},
}

// wantSystem は TestBuilding_ValidateFuzzRegress のうち機器・系統・制御の lift・Validate で
// 検出する回帰ケース(段階3で検出できるようになったもの)。
// EQPCAT の書き誤り(`=` の前後が空、使えないキー、カタログ名が無い等)を含むケースは
// カタログの読み込み(<Eqcadata>)が入力エラーで止めるため、ここには入れない(parse で止まる)。
var wantSystem = map[string][]string{
	"Compodata_type_ROOM":     {"lift"},
	"FLI_without_t":           {"lift"},
	"FLI_unresolved_variable": {"components[_OAK].inflow.humidity.element dangling-ref"},
	"014_Elmalloc":            {"components[LD):].pairName unsupported"},
	"015_Elmalloc":            {"lift"},
	"023_OMflowcalc":          {"components[OMController].controlledPanels[0] dangling-ref"},
	"025_PVene":               {"components[PVmodule1].exterior dangling-ref"},
	"026_Pathprint":           {"systemPaths[HeatingPath].fluid range"},
	"028_Refaint":             {"heatPumps[testhp].compressor required"},
	"046_Stankmemloc":         {"lift"},
	"051_Sysvar":              {"lift"},
	"155_rmacdat":             {"lift"},
	"156_rmacdat":             {"lift"},
	"158_rmacdat":             {"lift"},
	"159_rmacdat":             {"lift"},
	"160_rmacdat":             {"lift"},
	"166_stofc":               {"tanks[testtank].layout.ports[0].inLayer range"},
	"167_stofc":               {"tanks[testtank].layout.ports[0].outLayer range"},

	// reach_*(手前の検査に掛からない、誤りが1つだけの入力)
	"reach_Boicaint_Qo_unresolved":           {"boilers[testboi].rating.expr dangling-ref"},
	"reach_Refaint_unknown_compressor":       {"heatPumps[testhp].compressor dangling-ref"},
	"reach_Stheatcfv_room_unresolved":        {"components[StorageHeater].room dangling-ref"},
	"reach_Stankmemloc_zero_divisions":       {"tanks[testtank].layout.divisions range"},
	"reach_Pathdata_unknown_element":         {"systemPaths[HeatingPath].branches[0].nodes[1].element dangling-ref"},
	"reach_Pathdata_empty_branch":            {"systemPaths[HeatingPath].branches[0].nodes required"},
	"reach_Stank_hx_diameter_without_length": {"lift"},
}

// TestBuilding_ValidateCodes は Validate の各検査を、正しい建物に1か所ずつ壊す編集をして確かめる。
func TestBuilding_ValidateCodes(t *testing.T) {
	cases := []struct {
		name string
		edit func(b *Building)
		want string // "Path Code"
	}{
		{"duplicate room", func(b *Building) { b.Rooms.Add(Room{Name: "Room1", Surfaces: b.Rooms.At(0).Surfaces}) }, "rooms[1].name duplicate"},
		{"dangling wall", func(b *Building) { b.Rooms.At(0).Surfaces[0].Wall = "wall999" }, "rooms[Room1].surfaces[0].wall dangling-ref"},
		{"unresolved name", func(b *Building) { b.Rooms.At(0).Surfaces[0].Exterior = ExteriorID(UnresolvedRef("west")) }, "rooms[Room1].surfaces[0].exterior dangling-ref"},
		{"duplicate wall", func(b *Building) {
			b.Walls.Add(Wall{Kind: SurfaceExternalWall, Name: "ExtWall", Layers: b.Walls.At(0).Layers})
		}, "walls[ExtWall].name duplicate"},
		{"no wall at all", func(b *Building) {
			// 壁体名の無い部位は部位の既定壁体(無ければ WALL の先頭。C版 dfwl の初期値 0)を使う。
			// WALL が1つも無いと使える壁体が無い
			for _, s := range b.Rooms.At(0).Surfaces {
				s.Wall = ""
			}
			b.Walls.items = nil
		}, "rooms[Room1].surfaces[0].wall required"},
		{"wall kind", func(b *Building) { b.Rooms.At(0).Surfaces[0].Wall = b.Walls.At(1).ID }, "rooms[Room1].surfaces[0].wall kind-mismatch"},
		{"no exterior", func(b *Building) { b.Rooms.At(0).Surfaces[2].Exterior = "" }, "rooms[Room1].surfaces[2].exterior required"},
		{"window without windows", func(b *Building) { b.Rooms.At(0).Surfaces[1].Windows = nil }, "rooms[Room1].surfaces[1].windows required"},
		{"area", func(b *Building) { b.Rooms.At(0).Surfaces[0].Area = nil }, "rooms[Room1].surfaces[0].area required"},
		{"emissivity", func(b *Building) { b.Walls.At(0).Ei = fptr(0) }, "walls[ExtWall].ei range"},
		{"window emissivity", func(b *Building) { b.Windows.At(0).Ei = fptr(-0.0) }, "windows[Glass].ei range"},
		{"thickness", func(b *Building) { b.Walls.At(0).Layers[1].Thickness = fptr(-1) }, "walls[ExtWall].layers[1].thickness range"},
		{"divisions", func(b *Building) { d := 0; b.Walls.At(0).Layers[1].Divisions = &d }, "walls[ExtWall].layers[1].divisions range"},
		{"too many nodes", func(b *Building) { d := 2000; b.Walls.At(0).Layers[1].Divisions = &d }, "walls[ExtWall].layers range"},
		{"relative azimuth order", func(b *Building) {
			b.ExteriorSurfaces.At(0).Azimuth = ExteriorAzimuth{Kind: AzimuthRelative, Ref: b.ExteriorSurfaces.At(1).ID}
		}, "exteriorSurfaces[south].azimuth.ref order"},
		{"ambiguous expr", func(b *Building) {
			b.DaySchedules.Add(DaySchedule{Name: "4.6"})
		}, "rooms[Room1].alc ambiguous-ref"},
		{"sfe order", func(b *Building) {
			b.Rooms.At(0).PrintSurfaceElements = true
			b.Rooms.Add(Room{Name: "Room2", Surfaces: []*Surface{{Kind: SurfaceInnerWall, Area: fptr(1)}}})
		}, "rooms[Room2].printSurfaceElements unsupported"},
		{"sunbreak dims", func(b *Building) { b.Sunbreaks.Add(Sunbreak{Name: "sb", Type: SunbrkTypeH, Depth: fptr(1)}) }, "sunbreaks[sb] required"},
		{"run dates", func(b *Building) { b.Run.Run.End = &MonthDay{Month: 2, Day: 30} }, "run.run.end range"},
		{"time step", func(b *Building) { s := 0; b.Run.Run.TimeStep = &s }, "run.run.timeStep range"},
		{"annual schedule day", func(b *Building) {
			s := b.Schedules.Add(Schedule{Name: "S1"})
			b.Schedules.Add(Schedule{Name: "S2", Entries: []ScheduleEntry{{Day: s}}})
		}, "schedules[S2].entries[0].day kind-mismatch"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := newBoxBuilding()
			tc.edit(b)
			err := b.Validate()
			var ves ValidationErrors
			if !errors.As(err, &ves) {
				t.Fatalf("Validate = %v, want ValidationErrors", err)
			}
			var got []string
			for _, ve := range ves {
				got = append(got, ve.Path+" "+ve.Code)
				if ve.Msg == "" {
					t.Errorf("empty Msg for %s", ve.Path)
				}
			}
			for _, g := range got {
				if g == tc.want {
					return
				}
			}
			t.Errorf("want %q in:\n%s", tc.want, strings.Join(got, "\n"))
		})
	}
}
