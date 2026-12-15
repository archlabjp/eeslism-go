package eeslism

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// 機器・系統・制御(building_system*.go)の DOM 操作・Validate・lift の単体テスト。
// 比較テストの全入力での往復は building_roundtrip_test.go、Format は building_format_test.go、
// 一から組んだ系統の計算と C 版の一致は building_system_example_test.go。

// TestBuildingSystem_DOM: ByName・All・Remove(参照されていればエラー)・Clone・JSON。
func TestBuildingSystem_DOM(t *testing.T) {
	b := radiantFloorSystem()
	boiler := b.Components.ByName("Boiler")
	n := 0
	for range b.Components.All() {
		n++
	}
	if boiler == nil || b.Components.Len() != 2 || n != 2 {
		t.Fatalf("Components: boiler %v, %d elements", boiler, n)
	}
	cat := b.Boilers.ByName("floorboiler")
	if cat == nil || boiler.Catalog != cat.ID {
		t.Fatalf("boiler catalog %q, want %v", boiler.Catalog, cat)
	}

	// 参照されている要素・カタログ・室・経路は消せない(参照元のパスを返す)
	for _, tc := range []struct {
		name string
		rm   func() error
		want string
	}{
		{"catalog", func() error { return b.Boilers.Remove(cat.ID) }, "components[Boiler].catalog"},
		{"component", func() error { return b.Components.Remove(boiler.ID) }, "systemPaths[FloorHeatingPath].branches[0].nodes[1].element"},
		{"room", func() error { return b.Rooms.Remove(b.Rooms.ByName("LivingRoom").ID) }, "controls[0].if.left.element"},
		{"room (panel surface)", func() error { return b.Rooms.Remove(b.Rooms.ByName("LivingRoom").ID) }, "nodes[2].element"},
		{"path", func() error { return b.SystemPaths.Remove(b.SystemPaths.ByName("FloorHeatingPath").ID) }, "controls[0].settings[0].left.path"},
	} {
		err := tc.rm()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: Remove err = %v, want mention of %s", tc.name, err, tc.want)
		}
	}
	// 参照の無い制御は消せる。消すと LOAD の参照が無くなり、ボイラのカタログは消せないまま
	if err := b.Controls.Remove(b.Controls.At(1).ID); err != nil {
		t.Fatal(err)
	}

	// 改名は参照(ハンドル)に追随する
	boiler.Name = "MainBoiler"
	b.SystemPaths.At(0).Name = "Heating"
	var buf bytes.Buffer
	if err := b.Format(&buf); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"MainBoiler -c floorboiler ;", "> (0.128) CircPump MainBoiler FloorPanel >", "Heating=ON"} {
		if !strings.Contains(buf.String(), s) {
			t.Errorf("Format after rename lacks %q:\n%s", s, buf.String())
		}
	}

	// Clone・JSON は同じ文書になる
	c := b.Clone()
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	j := NewBuilding()
	if err := json.Unmarshal(data, j); err != nil {
		t.Fatal(err)
	}
	for name, x := range map[string]*Building{"clone": c, "json": j} {
		var got bytes.Buffer
		if err := x.Format(&got); err != nil {
			t.Fatal(err)
		}
		if got.String() != buf.String() {
			t.Errorf("%s differs:\n%s", name, got.String())
		}
	}
	// Clone は独立(要素の編集が元に響かない)
	c.Components.At(0).Name = "X"
	if b.Components.At(0).Name == "X" {
		t.Error("Clone shares components")
	}
}

// TestBuildingSystem_ValidateCodes: 機器・系統・制御の検査を、正しい系統を1か所ずつ壊して確かめる。
func TestBuildingSystem_ValidateCodes(t *testing.T) {
	f := buildingF64
	cases := []struct {
		name string
		edit func(b *Building)
		want string
	}{
		{"duplicate component", func(b *Building) { b.Components.Add(Component{Name: "Boiler", Type: ComponentValve}) }, "components[2].name duplicate"},
		{"component named like room", func(b *Building) { b.Components.Add(Component{Name: "LivingRoom", Type: ComponentValve}) }, "components[2].name duplicate"},
		{"component named like panel", func(b *Building) { b.Components.Add(Component{Name: "FloorPanel", Type: ComponentValve}) }, "components[2].name duplicate"},
		{"duplicate catalog", func(b *Building) { b.Pipes.Add(Pipe{PipeCatDef: PipeCatDef{Name: "floorboiler"}}) }, "pipes[0].name duplicate"},
		{"no catalog nor type", func(b *Building) { b.Components.Add(Component{Name: "X"}) }, "components[X].catalog required"},
		{"unknown type", func(b *Building) { b.Components.Add(Component{Name: "X", Type: "ROOM"}) }, "components[X].type range"},
		{"dangling catalog", func(b *Building) { b.Components.At(0).Catalog = CatalogID(UnresolvedRef("nocat")) }, "components[Boiler].catalog dangling-ref"},
		{"inflow required", func(b *Building) { b.Components.Add(Component{Name: "In", Type: ComponentInflow}) }, "components[In].inflow required"},
		{"monitor without pair", func(b *Building) {
			b.Components.Add(Component{Name: "V1", Type: ComponentValve, Monitor: "br1"})
		}, "components[V1].monitor unsupported"},
		{"rmac params on boiler", func(b *Building) { b.Components.At(0).RoomAC = &RoomACParams{Qh: f(1)} }, "components[Boiler].roomAC invalid"},
		{"no boiler rating", func(b *Building) { b.Boilers.At(0).Rating = nil }, "boilers[floorboiler].rating required"},
		{"tank layout", func(b *Building) {
			tk := b.Tanks.Add(Tank{Name: "tank", Layout: &TankLayout{Divisions: 3, Ports: []TankPort{{Ident: "C", InLayer: 4, OutLayer: 1}}}})
			b.Components.Add(Component{Name: "Tank", Catalog: tk})
		}, "tanks[tank].layout.ports[0].inLayer range"},
		{"tank initial layers", func(b *Building) {
			tk := b.Tanks.Add(Tank{Name: "tank", Layout: &TankLayout{Divisions: 3}})
			b.Components.Add(Component{Name: "Tank", Catalog: tk, InitialTemp: &InitialTemp{Layers: []LayerTemp{{Temp: 20}}}})
		}, "components[Tank].initialTemp.layers range"},
		{"tank divisions", func(b *Building) {
			tk := b.Tanks.Add(Tank{Name: "tank", Layout: &TankLayout{Divisions: 0}})
			b.Components.Add(Component{Name: "Tank", Catalog: tk})
		}, "tanks[tank].layout.divisions range"},
		{"omvav without controlled panels", func(b *Building) {
			om := b.OMVAVs.Add(OMVAVUnit{OMVavCatDef: OMVavCatDef{Name: "omcat", Gmax: f(0.3), Gmin: f(0.05)}})
			b.Components.Add(Component{Name: "OM", Catalog: om})
		}, "components[OM].controlledPanels required"},
		{"controlled coil kind", func(b *Building) {
			b.Components.Add(Component{Name: "VWV", Type: ComponentValve, ControlledCoil: ElementID(b.Components.At(0).ID)})
		}, "components[VWV].controlledCoil kind-mismatch"},
		{"fluid", func(b *Building) { b.SystemPaths.At(0).Fluid = "X" }, "systemPaths[FloorHeatingPath].fluid range"},
		{"air element in water path", func(b *Building) {
			br := b.SystemPaths.At(0).Branches[0]
			br.Nodes = append(br.Nodes, &PathNode{Element: OutdoorAir})
		}, "systemPaths[FloorHeatingPath].branches[0].nodes[3].element kind-mismatch"},
		{"empty branch", func(b *Building) { b.SystemPaths.At(0).Branches[0].Nodes = nil }, "systemPaths[FloorHeatingPath].branches[0].nodes required"},
		{"dangling path element", func(b *Building) {
			b.SystemPaths.At(0).Branches[0].Nodes[0].Element = ElementID(UnresolvedRef("Nope"))
		}, "systemPaths[FloorHeatingPath].branches[0].nodes[0].element dangling-ref"},
		{"control op", func(b *Building) { b.Controls.At(0).If.Op = "=>" }, "controls[0].if.op range"},
		{"control dangling", func(b *Building) {
			b.Controls.At(0).If.Left = ElementVar(ElementID(UnresolvedRef("Nobody")), "Tr")
		}, "controls[0].if.left.element dangling-ref"},
		{"control ambiguous", func(b *Building) {
			// 経路と同名の設定値スケジュールがあると、経路名はスケジュールとして読まれる
			b.DaySchedules.Add(DaySchedule{Name: "FloorHeatingPath"})
		}, "controls[0].settings[0].left ambiguous-ref"},
		{"right literal", func(b *Building) {
			b.Components.At(1).Name = "ON"
			b.Controls.At(0).Settings[0].Right = ElementVar(ElementID(b.Components.At(1).ID), "")
		}, "controls[0].settings[0].right ambiguous-ref"},
		{"valve kind", func(b *Building) {
			b.Controls.Add(Control{Valve: &ValveSetting{Valve: ElementID(b.Components.At(0).ID)}})
		}, "controls[2].valve.valve kind-mismatch"},
		{"load without element var", func(b *Building) {
			b.Controls.At(1).Settings[0].Left = VarRef{Path: b.SystemPaths.At(0).ID}
		}, "controls[1].settings[0].left kind-mismatch"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := radiantFloorSystem()
			if err := b.Validate(); err != nil {
				t.Fatalf("base: %v", err)
			}
			tc.edit(b)
			err := b.Validate()
			var ves ValidationErrors
			if !errors.As(err, &ves) {
				t.Fatalf("Validate = %v, want ValidationErrors", err)
			}
			var got []string
			for _, ve := range ves {
				got = append(got, ve.Path+" "+ve.Code)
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

// TestBuildingSystem_LiftParams: -V・-Tinit・STANK -S の型への読み取りと、表せない書き方の LiftError。
func TestBuildingSystem_LiftParams(t *testing.T) {
	lay, err := parseTankLayout([]string{"N=5", "C:1-5", "D:5_d=0.025_3.5", "E:2_eff=0.5", "F:3_KA=10"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(tankLayoutTokens(lay), " "); got != "N=5 C:1-5 D:5_d=0.025_3.5 E:2_eff=0.5 F:3_KA=10" {
		t.Errorf("tank layout round trip: %s", got)
	}
	for _, bad := range [][]string{{"N=x"}, {"C1-5"}, {"C:1_z=3"}, {"N=5", "N=6"}} {
		if _, err := parseTankLayout(bad); err == nil {
			t.Errorf("parseTankLayout(%v) accepted", bad)
		}
	}
	for _, tc := range []struct {
		toks []string
		want string
	}{
		{[]string{"40"}, "40"},
		{[]string{"E"}, "E"},
		{[]string{"(25", "30", "E", "40", ")"}, "(25 30 E 40 )"},
		{[]string{"(25", "30)"}, "(25 30 )"},
	} {
		it, err := parseInitialTemp(tc.toks)
		if err != nil {
			t.Errorf("%v: %v", tc.toks, err)
			continue
		}
		if got := strings.Join(initialTempTokens(it), " "); got != tc.want {
			t.Errorf("%v → %s, want %s", tc.toks, got, tc.want)
		}
	}
	for _, bad := range [][]string{{"x"}, {"(25", "30"}, {"1", "2"}} {
		if _, err := parseInitialTemp(bad); err == nil {
			t.Errorf("parseInitialTemp(%v) accepted", bad)
		}
	}
}
