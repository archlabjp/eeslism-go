package eeslism

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 入力テキストの位置(ValidationError.Pos・LiftError.Pos)のテスト。building_pos.go 参照。

// posLineOf は text の中で正規表現 re に一致する nth 番目(1始まり)の行の行番号(1始まり)を返す。
// 行は注釈(`!` 以降)を除いて照合する。見つからなければ 0。
func posLineOf(t *testing.T, text, re string, nth int) int {
	t.Helper()
	rx := regexp.MustCompile(re)
	n := 0
	for i, l := range strings.Split(text, "\n") {
		if rx.MatchString(processLine(l)) {
			n++
			if n == nth {
				return i + 1
			}
		}
	}
	t.Fatalf("no line #%d matches %q", nth, re)
	return 0
}

// TestBuildingPos_FuzzRegress: ファジングの回帰ケースのうち Building の段階で検出する38件
// (Validate 30件、*LiftError 8件。TestBuilding_ValidateFuzzRegress の一部)で、エラーの Pos が
// 問題の要素を書いた行を指す。期待する行は入力テキストから正規表現で求める(re が空なら 0 =
// テキストに対応する行が無い)。機器・系統の要素(SYSCMP の要素・SYSPTH の経路)の Validate の
// エラー、値・式の欄の名前の Validate のエラー(RESI・外表面・部位・カーテン)と、機器の
// *LiftError(表せない値を書いた行)も含む。
func TestBuildingPos_FuzzRegress(t *testing.T) {
	type want struct {
		key string // "Path Code"、または LiftError なら "lift"
		re  string // 期待する行(注釈を除いた行)の正規表現。空なら Pos は 0
		nth int    // re に一致する何番目の行か(0 は 1 とみなす)
	}
	cases := map[string]want{
		"Windowschdlr_no_switch_schedule":    {"rooms[TestRoom].surfaces[1].windowSwitch required", `-W SouthWindow SouthWindow`, 0},
		"RMcf_collector_layer_at_end":        {"walls[SolarRoof].layers[0] invalid", `-R:SolarRoof`, 0},
		"027_Radshfc":                        {"rooms[TestRoom].surfaces required", `^\s*TestRoom\s*$`, 0},
		"030_Rmexct":                         {"walls[0].layers required", `^WALL\s+0;`, 0},
		"033_Roomelm":                        {"walls[FloorPanel].layers[0] invalid", `-f:FloorPanel`, 0},
		"055_Wallfdc":                        {"walls[Floor].layers required", `-F:Floor\s`, 0},
		"057_Wallfdc":                        {"walls[SolarRoof].layers[0] invalid", `-R:SolarRoof`, 0},
		"060_Windowschdlr":                   {"walls[0].layers required", `^WALL\s+0;`, 0},
		"061_Windowschdlr":                   {"walls[2].layers required", `^WALL\s`, 0},
		"062_Windowschdlr":                   {"walls[0].layers required", `^WALL\s+0;`, 0},
		"050_Sysupv":                         {"walls[0].layers required", `^WALL\s`, 0},
		"068_buildRoom":                      {"rooms[E].surfaces[0].kind required", `^ROOM\s+E\s`, 0},
		"069_buildRoom":                      {"rooms[6].surfaces[0].windowSwitch dangling-ref", `^ROOM\s+6\s`, 0},
		"070_buildRoom":                      {"rooms[LivingRoom].surfaces[0].wall required", `^ROOM\s+LivingRoom\s`, 0},
		"071_buildRoom":                      {"rooms[R].surfaces[0].nextRoom dangling-ref", `^ROOM\s+R\s`, 0},
		"GDAT_missing":                       {"run required", "", 0},
		"GDAT_no_RUN":                        {"run.run required", `^GDAT\s*$`, 0},
		"GDAT_FILE_w_missing_without_VCFILE": {"run.files.weather required", `^GDAT\s*$`, 0},
		"SCHNM_season_not_found":             {"switchSchedules[ACSSNLD].entries[0].season dangling-ref", `^\s*%sn\s+-s\s+ACSSNLD\s`, 0},
		"SCHNM_weekday_not_found":            {"switchSchedules[ACSSNLD].entries[0].weekdays dangling-ref", `^\s*%sn\s+-s\s+ACSSNLD\s`, 0},
		"SCHNM_value_schedule_not_found":     {"schedules[LDResi].entries[0].day dangling-ref", `^\s*%sn\s+-v\s+LDResi\s`, 0},
		"SCHNM_switch_schedule_not_found":    {"switchSchedules[ACSSNLD].entries[0].day dangling-ref", `^\s*%sn\s+-s\s+ACSSNLD\s`, 0},
		// 機器・系統(GDAT は無いが、要素の位置はある)
		"016_Elmalloc":   {"components[-].catalog required", `^SYSCMP\s+-\s*$`, 0},
		"064_buildPath":  {"systemPaths[A].branches[0].nodes[0].element dangling-ref", `^SYSPTH\s+A\s+>\s*$`, 0},
		"065_buildPath":  {"systemPaths[A].branches[2].nodes required", `^SYSPTH\s+A\s`, 0},
		"150_pflowstrct": {"systemPaths[A].branches[0].nodes required", `^SYSPTH\s+A\s+>\s+>\s*$`, 0},
		// 値・式の欄の名前(RESI の行、外表面の行、部位の行、カーテンを書いた部位の行)
		"001_Qischdlr":                 {"rooms[CBE].occupants.human.occupancy.expr dangling-ref", `^\s*CBE\s+H=`, 0},
		"020_Htrcf":                    {"exteriorSurfaces[sroof].alo.ref.expr dangling-ref", `^\s*sroof\s.*alo=abc`, 0},
		"029_Rmexct":                   {"rooms[LD].surfaces[2].fsol.expr dangling-ref", `fsol=x1`, 0},
		"contrlif_unresolved_variable": {"rooms[TestRoom].surfaces[4].curtain.condition.right.element dangling-ref", `if \(east_Iw \(east_Iw`, 0},
		// *LiftError: 未定義の室への APPL/VENT の行、依存先より後にあるセクション・2回目のセクションの名前の行
		"063_buildAppl": {"lift", `^APPL\s`, 0},
		"067_buildResi": {"lift", `^ROOM\s*$`, 1},
		"076_buildVent": {"lift", `^VENT\s+m\b`, 0},
		"147_pelmci":    {"lift", `^EXSRF\b`, 2},
		"157_rmacdat":   {"lift", `^EXSRF\b`, 2},
		// 機器の *LiftError: 表せない値(STANK の -S の語)を書いた行
		"038_Stankint":    {"lift", `^\s*-S\s+N=5\s.*\sDSc-1\s`, 0},
		"041_Stankmemloc": {"lift", `^EQPCAT\s+STANK\s+testtank\s.*-S\s+N=\.`, 0},
		"168_stoint":      {"lift", `^EQPCAT\s.*STANK\s+testtank\s.*-S\s+5\s`, 0},
	}
	cat := fuzzCatalog(t)
	seen := 0
	for _, cs := range [][]fuzzRegressCase{fuzzRegressCasesCore, fuzzRegressCasesA, fuzzRegressCasesB, fuzzRegressCasesC} {
		for _, tc := range cs {
			w, ok := cases[tc.name]
			if !ok {
				continue
			}
			seen++
			input := fuzzRegressInput(t, tc)
			wantPos := 0
			if w.re != "" {
				wantPos = posLineOf(t, input, w.re, max(w.nth, 1))
			}
			b, err := ParseBuilding(strings.NewReader(input), EntryOptions{CatalogFS: cat, Name: "fuzz.txt"})
			if w.key == "lift" {
				var le *LiftError
				if !errors.As(err, &le) {
					t.Errorf("%s: err = %v, want *LiftError", tc.name, err)
					continue
				}
				if le.Pos != wantPos {
					t.Errorf("%s: LiftError.Pos = %d, want %d (%v)", tc.name, le.Pos, wantPos, le)
				}
				if !strings.Contains(le.Error(), "行 ") {
					t.Errorf("%s: LiftError.Error() = %q, want 行 N:", tc.name, le.Error())
				}
				continue
			}
			if err != nil {
				t.Errorf("%s: ParseBuilding: %v", tc.name, err)
				continue
			}
			var ves ValidationErrors
			if !errors.As(b.Validate(), &ves) {
				t.Errorf("%s: Validate returned no ValidationErrors", tc.name)
				continue
			}
			found := false
			for _, ve := range ves {
				if ve.Path+" "+ve.Code == w.key {
					found = true
					if ve.Pos != wantPos {
						t.Errorf("%s: %s: Pos = %d, want %d", tc.name, w.key, ve.Pos, wantPos)
					}
				}
				// テキストに対応する行が無いのは GDAT が無いときだけ
				if (ve.Pos == 0) != (ve.Path == "run") {
					t.Errorf("%s: %s %s: Pos = %d", tc.name, ve.Path, ve.Code, ve.Pos)
				}
			}
			if !found {
				t.Errorf("%s: %q not detected: %v", tc.name, w.key, ves)
			}
		}
	}
	if seen != len(cases) {
		t.Errorf("found %d of %d cases", seen, len(cases))
	}
}

// posTestInput は注釈・空行・`%s`/`%sn` 行(ROOM の途中を含む)・WEEK・複数行にわたる論理行を
// 含む入力。`! @名前` の行を期待する行とする(注釈なので解析には影響しない)。
const posTestInput = `! 位置のテスト(注釈・空行・%s 行・WEEK・論理行の折り返し)
TITLE pos test ;

WEEK                                     ! @week
	1/1=Thu ;
GDAT                                     ! @gdat
	FILE w=tokyo_3column_SI.has ;   ! 気象データ
	RUN 1/1-1/2 ;                        ! @run
*
%s -wkd Wd Mon Tue Wed Thu Fri ;         ! @wkd
%s -v DayOn 001-(1)-2400 ;               ! @dayon
! 注釈だけの行

%sn -v VS Bogus:-Wd ;                    ! @vs
EXSRF
	r=0.2 ;                              ! @exsrf
	south a=0 ;                          ! @south
	! north a=180 ;
	Hor ;                                ! @hor
*
WALL
	-E:ExtWall GPB-12 FPS-50 RC-150 ;    ! @extwall
	-R:Roof                              ! @roof
		FPS-100 GPB-12 ;
	-i:Empty ;                           ! @empty
*
WINDOW
	Glass t=0.65 B=0.15 R=0.5 ;          ! @glass
*
ROOM
Living                                   ! @living
	Vol=54 south: -E ExtWall 10 ;        ! @s0
	%s -v Unused 001-(1)-2400 ;          ! @unused
	-W Glass 3.5 ;                       ! @s1

	! 注釈
	-E NoSuchWall 3 ;                    ! @s2
	Hor: -R                              ! @s3
		Roof 20 ;
*
Bed                                      ! @bed
	Vol=20 south: -E ExtWall 8 ;
	Hor: -R Roof 10 ;
*
*
RESI
	! 在室者
	Living H=(1,VS,3) ;                  ! @resi
*
APPL
	Living L=(100,x,DayOn)               ! @appl
		As=(0.5,0.5,DayOn) ;
*
VENT
	Living Inf=(0.5,DayOn) ;             ! @vent
	Living - Living v=VS ;               ! @irv
*
`

// posMark は posTestInput の `! @name` の行番号。
func posMark(t *testing.T, name string) int {
	t.Helper()
	return posLineOf(t, strings.ReplaceAll(posTestInput, "!", "#"), `#\s*@`+regexp.QuoteMeta(name)+`\s*$`, 1)
}

func parsePosTestInput(t *testing.T) *Building {
	t.Helper()
	b, err := ParseBuilding(strings.NewReader(posTestInput), EntryOptions{CatalogFS: fuzzCatalog(t), Name: "pos.txt"})
	if err != nil {
		t.Fatalf("ParseBuilding: %v", err)
	}
	return b
}

// TestBuildingPos_CommentsAndSchedules: 注釈・空行・`%s`/`%sn` 行・WEEK・論理行の折り返しがあっても
// Validate の Pos と各要素の位置が元の行を指す。
func TestBuildingPos_CommentsAndSchedules(t *testing.T) {
	b := parsePosTestInput(t)

	var ves ValidationErrors
	if !errors.As(b.Validate(), &ves) {
		t.Fatal("Validate returned no ValidationErrors")
	}
	want := map[string]string{
		"schedules[VS].entries[0].day dangling-ref":   "vs",
		"walls[Empty].layers required":                "empty",
		"rooms[Living].surfaces[2].wall dangling-ref": "s2",
		"interRoomVents[0] invalid":                   "irv",
	}
	got := map[string]int{}
	for _, ve := range ves {
		got[ve.Path+" "+ve.Code] = ve.Pos
	}
	for k, mark := range want {
		pos, ok := got[k]
		if !ok {
			t.Errorf("%s: not detected: %v", k, ves)
			continue
		}
		if w := posMark(t, mark); pos != w {
			t.Errorf("%s: Pos = %d, want %d", k, pos, w)
		}
	}
	if len(ves) != 4 {
		t.Errorf("Validate = %v, want 4 errors", ves)
	}

	// 各要素の位置
	room := func(name string) *Room { return b.Rooms.ByName(name) }
	living := room("Living")
	for _, c := range []struct {
		key  any
		mark string
	}{
		{b.WeekStart, "week"},
		{b.Run, "gdat"},
		{b.Run.Run, "run"},
		{b.WeekdaySets.ByName("Wd"), "wkd"},
		{b.DaySchedules.ByName("DayOn"), "dayon"},
		{b.DaySchedules.ByName("Unused"), "unused"},
		{b.Schedules.ByName("VS"), "vs"},
		{b.Exterior, "exsrf"},
		{b.ExteriorSurfaces.ByName("south"), "south"},
		{b.ExteriorSurfaces.ByName("Hor"), "hor"},
		{b.Walls.ByName("ExtWall"), "extwall"},
		{b.Walls.ByName("Roof"), "roof"},
		{b.Walls.ByName("Empty"), "empty"},
		{b.Windows.ByName("Glass"), "glass"},
		{living, "living"},
		{living.Surfaces[0], "s0"},
		{living.Surfaces[1], "s1"},
		{living.Surfaces[2], "s2"},
		{living.Surfaces[3], "s3"},
		{room("Bed"), "bed"},
		{living.Occupants, "resi"},
		{living.Occupants.Human, "resi"},
		{living.Appliances, "appl"},
		{living.Appliances.Light, "appl"},
		{living.Appliances.Sensible, "appl"},
		{living.Ventilation, "vent"},
		{living.Ventilation.Infiltration, "vent"},
		{b.InterRoomVents.At(0), "irv"},
	} {
		if got, w := b.pos[c.key], posMark(t, c.mark); got != w {
			t.Errorf("@%s (%T): pos = %d, want %d", c.mark, c.key, got, w)
		}
	}
	// 材料は入力テキストに無い(既定のカタログ)
	for m := range b.Materials.All() {
		if p := b.pos[m]; p != 0 {
			t.Errorf("material %s: pos = %d, want 0", m.Name, p)
		}
	}
}

// TestBuildingPos_JSONCloneEdit: JSON から作った Building は位置を持たない(Pos 0)。Clone は位置を
// 引き継ぎ、後から追加した要素の問題は Pos 0。Error() は Pos があるときだけ "行 N: " を付ける。
func TestBuildingPos_JSONCloneEdit(t *testing.T) {
	b := parsePosTestInput(t)
	orig := b.Validate().(ValidationErrors)

	// JSON
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(`"pos"`)) || bytes.Contains(data, []byte(`srcLine`)) {
		t.Errorf("JSON contains a position: %s", data)
	}
	j := NewBuilding()
	if err := json.Unmarshal(data, j); err != nil {
		t.Fatal(err)
	}
	jv := j.Validate().(ValidationErrors)
	if len(jv) != len(orig) {
		t.Fatalf("JSON Building: %d errors, want %d", len(jv), len(orig))
	}
	for i, ve := range jv {
		if ve.Pos != 0 {
			t.Errorf("JSON Building: %s: Pos = %d, want 0", ve.Path, ve.Pos)
		}
		if ve.Path != orig[i].Path || ve.Code != orig[i].Code {
			t.Errorf("JSON Building: error %d = %v, want %v", i, ve, orig[i])
		}
		if strings.HasPrefix(ve.Error(), "行 ") {
			t.Errorf("Error() with Pos 0 = %q", ve.Error())
		}
	}

	// Clone(EffectiveDefaults も Clone を通る)
	for name, c := range map[string]*Building{"Clone": b.Clone(), "EffectiveDefaults": b.EffectiveDefaults()} {
		cv := c.Validate().(ValidationErrors)
		if len(cv) != len(orig) {
			t.Fatalf("%s: %d errors, want %d", name, len(cv), len(orig))
		}
		for i := range cv {
			if cv[i] != orig[i] {
				t.Errorf("%s: error %d = %+v, want %+v", name, i, cv[i], orig[i])
			}
		}
	}

	// 編集: 追加した要素は位置が無い。元の要素の位置は残る
	c := b.Clone()
	c.Walls.Add(Wall{Kind: SurfaceInnerWall, Name: "Added"}) // 材料層が無い
	c.Rooms.ByName("Bed").Surfaces = append(c.Rooms.ByName("Bed").Surfaces,
		&Surface{Kind: SurfaceExternalWall, Wall: WallID(UnresolvedRef("Nothing")), Area: new(float64), Exterior: c.ExteriorSurfaces.At(0).ID})
	cv := c.Validate().(ValidationErrors)
	byPath := map[string]ValidationError{}
	for _, ve := range cv {
		byPath[ve.Path+" "+ve.Code] = ve
	}
	for k, wantPos := range map[string]int{
		"walls[Added].layers required":             0,
		"rooms[Bed].surfaces[2].wall dangling-ref": 0,
		"walls[Empty].layers required":             posMark(t, "empty"),
	} {
		ve, ok := byPath[k]
		if !ok {
			t.Errorf("edited: %s not detected: %v", k, cv)
			continue
		}
		if ve.Pos != wantPos {
			t.Errorf("edited: %s: Pos = %d, want %d", k, ve.Pos, wantPos)
		}
	}
	// 元の Building は Clone の編集の影響を受けない
	if len(b.pos) == 0 || b.pos[b.Walls.ByName("Empty")] != posMark(t, "empty") {
		t.Error("original positions changed")
	}

	// Error() の形
	e := byPath["walls[Empty].layers required"]
	if want := "行 " + strconv.Itoa(e.Pos) + ": walls[Empty].layers: " + e.Msg + " (required)"; e.Error() != want {
		t.Errorf("Error() = %q, want %q", e.Error(), want)
	}
	if got := (ValidationError{Path: "p", Code: "c", Msg: "m"}).Error(); got != "p: m (c)" {
		t.Errorf("Error() without Pos = %q", got)
	}
}

// posCheckColl はコレクションの各要素が位置を持ち、その行に要素の名前があることを check で確かめる。
func posCheckColl[T any, ID ~string](check func(what string, key any, words ...string), coll string, c *Collection[T, ID]) {
	for _, p := range c.items {
		n := c.elem(p).elemName()
		check(coll+" "+n, p, n)
	}
}

// TestBuildingPos_AllCases: 比較テストの入力から ParseBuilding した Building で、材料・圧縮機
// (カタログファイルの内容)以外のすべての要素が位置を持ち、その行(注釈を除く)に要素の名前
// (名前の無い要素は部位の記号など)が書かれている。機器・系統・制御の要素(EQPCAT のカタログ、
// SYSCMP の要素、SYSPTH の経路・末端経路(`>`)・節点、CONTL の制御(先頭の語))も含む。
// 既定は代表ケース、EESLISM_BUILDING_ALL=1 で全入力。
func TestBuildingPos_AllCases(t *testing.T) {
	cases := buildingRepresentativeCases
	if os.Getenv("EESLISM_BUILDING_ALL") != "" {
		cases = buildingAllCases(t)
	}
	cat := fuzzCatalog(t)
	for _, rel := range cases {
		t.Run(rel, func(t *testing.T) {
			path := filepath.Join(buildingCaseRoot, filepath.FromSlash(rel))
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			b, err := ParseBuilding(bytes.NewReader(data), EntryOptions{CatalogFS: cat, Name: filepath.Base(path)})
			if err != nil {
				t.Fatalf("ParseBuilding: %v", err)
			}
			lines := strings.Split(string(data), "\n")
			check := func(what string, key any, words ...string) {
				t.Helper()
				p := b.pos[key]
				if p <= 0 || p > len(lines) {
					t.Errorf("%s: pos = %d", what, p)
					return
				}
				l := processLine(lines[p-1])
				for _, w := range words {
					if w != "" && strings.Contains(l, w) {
						return
					}
				}
				t.Errorf("%s: line %d %q does not contain %q", what, p, strings.TrimSpace(l), words)
			}
			if b.Run != nil {
				check("run", b.Run, "GDAT")
				if b.Run.Run != nil {
					check("run.run", b.Run.Run, "RUN")
				}
			}
			if b.WeekStart != nil {
				check("weekStart", b.WeekStart, "WEEK")
			}
			if b.Exterior != nil && b.ExteriorSurfaces.Len() > 0 {
				check("exterior", b.Exterior, "=", "EXSRF")
			}
			for e := range b.ExteriorSurfaces.All() {
				check("exteriorSurfaces "+e.Name, e, e.Name)
			}
			for m := range b.Materials.All() {
				if p := b.pos[m]; p != 0 {
					check("materials "+m.Name, m, "wbmlist=")
				}
			}
			for p := range b.PCMs.All() {
				check("pcms "+p.Name, p, p.Name)
			}
			for w := range b.Walls.All() {
				check("walls "+w.Name, w, w.Name, "-"+w.Kind)
			}
			for w := range b.Windows.All() {
				check("windows "+w.Name, w, w.Name)
			}
			for s := range b.Sunbreaks.All() {
				check("sunbreaks "+s.Name, s, s.Name)
			}
			for r := range b.Rooms.All() {
				check("rooms "+r.Name, r, r.Name)
				for j, s := range r.Surfaces {
					check("rooms "+r.Name+" surface "+strconv.Itoa(j), s, "-"+s.Kind)
				}
				if v := r.Ventilation; v != nil {
					check("ventilation "+r.Name, v, r.Name)
					for _, a := range []*AirFlow{v.Outdoor, v.Infiltration} {
						if a != nil {
							check("airflow "+r.Name, a, r.Name)
						}
					}
				}
				if o := r.Occupants; o != nil {
					check("occupants "+r.Name, o, r.Name)
					if o.Human != nil {
						check("human "+r.Name, o.Human, r.Name)
					}
					if o.Comfort != nil {
						check("comfort "+r.Name, o.Comfort, r.Name)
					}
				}
				if a := r.Appliances; a != nil {
					check("appliances "+r.Name, a, r.Name)
					for _, k := range []any{a.Light, a.Sensible, a.Latent, a.Electricity, a.Gas} {
						switch x := k.(type) {
						case *Light:
							if x != nil {
								check("light "+r.Name, x, r.Name)
							}
						case *SensibleHeat:
							if x != nil {
								check("sensible "+r.Name, x, r.Name)
							}
						case *Load:
							if x != nil {
								check("load "+r.Name, x, r.Name)
							}
						}
					}
				}
			}
			for v := range b.InterRoomVents.All() {
				r1 := ""
				if r := b.Rooms.Get(v.Room1); r != nil {
					r1 = r.Name
				}
				check("interRoomVents", v, r1)
			}
			for s := range b.Seasons.All() {
				check("seasons "+s.Name, s, s.Name)
			}
			for s := range b.WeekdaySets.All() {
				check("weekdaySets "+s.Name, s, s.Name)
			}
			for s := range b.DaySchedules.All() {
				check("daySchedules "+s.Name, s, s.Name)
			}
			for s := range b.DaySwitches.All() {
				check("daySwitches "+s.Name, s, s.Name)
			}
			for s := range b.Schedules.All() {
				check("schedules "+s.Name, s, s.Name)
			}
			for s := range b.SwitchSchedules.All() {
				check("switchSchedules "+s.Name, s, s.Name)
			}

			// 機器カタログ(機器種別キーワードとカタログ名の行)
			posCheckColl(check, "coils", &b.Coils)
			posCheckColl(check, "boilers", &b.Boilers)
			posCheckColl(check, "collectors", &b.Collectors)
			posCheckColl(check, "pvs", &b.PVs)
			posCheckColl(check, "heatPumps", &b.HeatPumps)
			posCheckColl(check, "pipes", &b.Pipes)
			posCheckColl(check, "tanks", &b.Tanks)
			posCheckColl(check, "heatExchangers", &b.HeatExchangers)
			posCheckColl(check, "pumps", &b.Pumps)
			posCheckColl(check, "vavs", &b.VAVs)
			posCheckColl(check, "omvavs", &b.OMVAVs)
			posCheckColl(check, "storageHeaters", &b.StorageHeaters)
			posCheckColl(check, "totalHeatExchangers", &b.TotalHeatExchangers)
			posCheckColl(check, "desiccants", &b.Desiccants)
			posCheckColl(check, "evapCoolers", &b.EvapCoolers)
			// システム要素(要素名の行)
			posCheckColl(check, "components", &b.Components)
			// システム経路(経路名の行)・末端経路(`>` の行)・節点(要素名の行)
			for p := range b.SystemPaths.All() {
				check("systemPaths "+p.Name, p, p.Name)
				for j, br := range p.Branches {
					bw := "systemPaths " + p.Name + " branch " + strconv.Itoa(j)
					check(bw, br, ">")
					for k, nd := range br.Nodes {
						name := strings.TrimPrefix(string(nd.Element), "?")
						if e, ok := b.elementByID(nd.Element); ok {
							name = e.name
						}
						check(bw+" node "+strconv.Itoa(k), nd, name)
					}
				}
			}
			// 制御(先頭の語の行)
			for i, c := range b.Controls.items {
				var w string
				switch {
				case c.If != nil:
					w = "if"
				case len(c.Settings) > 0 && c.Settings[0].Load != nil:
					w = "LOAD"
				case len(c.Settings) > 0:
					w = "="
				case c.Valve != nil:
					w = "TVALV"
				}
				check("controls "+strconv.Itoa(i), c, w)
			}

			// CLI の経路(Eeinput)は位置を記録しない
			doc := parseCaseDocument(t, rel)
			if doc.srcPos != nil {
				t.Error("CLI path recorded positions")
			}
		})
	}
}

// TestBuildingPos_SystemLiftErrors: 機器・系統の *LiftError の Pos が表せない値を書いた行
// (-V・-Tinit・-S は表せない語の行、それ以外は要素の行)を指す。`! @x` の行を期待する行とする。
func TestBuildingPos_SystemLiftErrors(t *testing.T) {
	cases := []struct{ name, input string }{
		{"-V の語", "SYSCMP\n\tIn -type FLI\n\t\t-V t=10\n\t\tbogus * ;   ! @x\n*\n"},
		{"-Tinit の語", "EQPCAT\n\tSTANK T Vol=1 -S N=2 C:1-2 * ;\n*\nSYSCMP\n\tTk -c T -Tinit (10\n\t\tabc) ;   ! @x\n*\n"},
		{"-S の語", "EQPCAT\n\tSTANK T Vol=1\n\t\t-S N=2\n\t\tC:1-2 Z ;   ! @x\n\t\t* ;\n*\n"},
		{"-c と -type", "SYSCMP\n\tA -c X ;\n\tB -c X   ! @x\n\t\t-type FLI ;\n*\n"},
	}
	for _, tc := range cases {
		want := posLineOf(t, strings.ReplaceAll(tc.input, "!", "#"), `#\s*@x\s*$`, 1)
		_, err := ParseBuilding(strings.NewReader(tc.input), EntryOptions{CatalogFS: fuzzCatalog(t), Name: "pos.txt"})
		var le *LiftError
		if !errors.As(err, &le) {
			t.Errorf("%s: err = %v, want *LiftError", tc.name, err)
			continue
		}
		t.Logf("%s: %v", tc.name, le)
		if le.Pos != want {
			t.Errorf("%s: Pos = %d, want %d (%v)", tc.name, le.Pos, want, le)
		}
	}
}
