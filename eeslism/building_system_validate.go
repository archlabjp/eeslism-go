package eeslism

import (
	"fmt"
	"strings"
)

/*
building_system_validate.go (機器・系統・制御の参照の列挙と検査)

参照(forEachSystemRef)は Remove の被参照の判定と Validate の参照切れ(dangling-ref)に使う。
Validate の検査(validator.system)はテキスト経路で build・計算の途中で入力エラー・panic に
なるもののうち Building の段階で分かるもの:

  - 名前: カタログ名・要素名の空と重複、組込み要素(_CW・_OA・室)・放射パネルとの重複
  - 要素: カタログと種類の排他・種類の値・種類ごとの必須項目(流入境界条件の温度等)・
    種類に合わない設定(-V の型・-Tinit・-monitor 等)・値の範囲
  - 経路: 名前・流体・節点の無い末端経路・流体と要素の食い違い
  - 制御: 比較演算子・必須の左辺/右辺・温調弁の種類
  - 名前に戻すと別のものに解決される参照(ambiguous-ref)
*/

// forEachSystemRef は機器・系統・制御の参照(ハンドル)を列挙する(forEachRef から呼ぶ)。
func (b *Building) forEachSystemRef(visit refVisitor) {
	vr := func(path string, v *ValueRef) {
		if v != nil && v.Schedule != "" {
			visit(path+".schedule", string(v.Schedule))
		}
	}
	varRef := func(path string, v *VarRef) { visitVarRef(visit, path, v) }
	for i, c := range b.Boilers.items {
		vr(elemPath("boilers", i, c.Name)+".rating", c.Rating)
	}
	for i, c := range b.HeatPumps.items {
		if c.Compressor != "" {
			visit(elemPath("heatPumps", i, c.Name)+".compressor", string(c.Compressor))
		}
	}
	for i, c := range b.StorageHeaters.items {
		if c.PCM != "" {
			visit(elemPath("storageHeaters", i, c.Name)+".pcm", string(c.PCM))
		}
	}
	for i, c := range b.Components.items {
		p := elemPath("components", i, c.Name)
		if c.Catalog != "" {
			visit(p+".catalog", string(c.Catalog))
		}
		varRef(p+".env", c.Env)
		if c.Room != "" {
			visit(p+".room", string(c.Room))
		}
		if c.Exterior != "" {
			visit(p+".exterior", string(c.Exterior))
		}
		if c.ControlledCoil != "" {
			visit(p+".controlledCoil", string(c.ControlledCoil))
		}
		if c.ControlledPanel != "" {
			visit(p+".controlledPanel", string(c.ControlledPanel))
		}
		for j, e := range c.ControlledPanels {
			visit(fmt.Sprintf("%s.controlledPanels[%d]", p, j), string(e))
		}
		if c.Monitor != "" {
			visit(p+".monitor", string(c.Monitor))
		}
		if f := c.Inflow; f != nil {
			varRef(p+".inflow.temperature", &f.Temperature)
			varRef(p+".inflow.humidity", f.Humidity)
		}
	}
	for i, sp := range b.SystemPaths.items {
		p := elemPath("systemPaths", i, sp.Name)
		for j, br := range sp.Branches {
			bp := fmt.Sprintf("%s.branches[%d]", p, j)
			if br.Flow != nil {
				varRef(bp+".flow.ref", br.Flow.Ref)
			}
			if br.Rate != nil {
				varRef(bp+".rate.ref", br.Rate.Ref)
			}
			for k, nd := range br.Nodes {
				np := fmt.Sprintf("%s.nodes[%d]", bp, k)
				if nd.Element != "" {
					visit(np+".element", string(nd.Element))
				}
				if nd.BatchSchedule != "" {
					visit(np+".batchSchedule", string(nd.BatchSchedule))
				}
			}
		}
	}
	for i, c := range b.Controls.items {
		p := fmt.Sprintf("controls[%d]", i)
		cond := func(cp string, x *Condition) { visitCondition(visit, cp, x) }
		cond(p+".if", c.If)
		for j := range c.And {
			cond(fmt.Sprintf("%s.and[%d]", p, j), &c.And[j])
		}
		cond(p+".or", c.Or)
		for j := range c.Settings {
			s := &c.Settings[j]
			sp := fmt.Sprintf("%s.settings[%d]", p, j)
			if s.Load != nil && s.Load.Switch != "" {
				visit(sp+".load.switch", string(s.Load.Switch))
			}
			if s.LoadElement != "" {
				visit(sp+".loadElement", string(s.LoadElement))
			}
			varRef(sp+".left", &s.Left)
			varRef(sp+".right", &s.Right)
		}
		if v := c.Valve; v != nil {
			visit(p+".valve.valve", string(v.Valve))
			varRef(p+".valve.init", v.Init)
			varRef(p+".valve.tout", v.Tout)
		}
	}
}

// visitVarRef は VarRef のハンドル(要素・スケジュール・切替・外表面・経路・末端経路)を訪ねる。
func visitVarRef(visit refVisitor, path string, v *VarRef) {
	if v == nil {
		return
	}
	for _, h := range []struct{ seg, id string }{{"element", string(v.Element)}, {"schedule", string(v.Schedule)},
		{"switch", string(v.Switch)}, {"exterior", string(v.Exterior)}, {"path", string(v.Path)}, {"branch", string(v.Branch)}} {
		if h.id != "" {
			visit(path+"."+h.seg, h.id)
		}
	}
}

// visitCondition は条件式(制御・カーテン)の VarRef のハンドルを訪ねる。
func visitCondition(visit refVisitor, path string, x *Condition) {
	if x == nil {
		return
	}
	visitVarRef(visit, path+".left", &x.Left)
	visitVarRef(visit, path+".left2", x.Left2)
	visitVarRef(visit, path+".right", &x.Right)
}

// systemRefExists は forEachSystemRef の参照 id(パスの最後の要素 seg)の参照先があるか。
// 機器・系統・制御の参照でなければ ok=false。
func (b *Building) systemRefExists(seg, id string) (exists, ok bool) {
	switch {
	case seg == "catalog":
		_, e := b.catalogByID(CatalogID(id))
		return e, true
	case seg == "compressor":
		return b.Compressors.Has(CompressorID(id)), true
	case seg == "element" || seg == "controlledCoil" || seg == "controlledPanel" || seg == "valve" ||
		seg == "loadElement" || strings.HasPrefix(seg, "controlledPanels["):
		_, e := b.elementByID(ElementID(id))
		return e, true
	case seg == "room":
		return b.Rooms.Has(RoomID(id)), true
	case seg == "switch" || seg == "batchSchedule":
		return b.DaySwitches.Has(SwitchID(id)) || b.SwitchSchedules.Has(SwitchID(id)), true
	case seg == "path":
		return b.SystemPaths.Has(SystemPathID(id)), true
	case seg == "branch" || seg == "monitor":
		_, br := b.branchByID(BranchID(id))
		return br != nil, true
	}
	return false, false
}

// system は機器・系統・制御を検査する。
func (v *validator) system() {
	b := v.b

	// --- カタログ ---
	cats := b.catalogs()
	seen := map[string]bool{}
	for i, c := range cats {
		p := catalogPath(b, c)
		if c.name == "" {
			v.add(p+".name", "required", "名前がありません")
			continue
		}
		if seen[c.name] {
			v.add(p+".name", "duplicate", "カタログ名 %q が重複しています(先のカタログが使われます)", c.name)
		}
		seen[c.name] = true
		_ = i
	}
	for i, c := range b.Boilers.items {
		p := elemPath("boilers", i, c.Name)
		v.valueRef(p+".rating", c.Rating)
		if c.Rating == nil {
			v.add(p+".rating", "required", "定格能力(Qo)がありません")
		}
	}
	for i, c := range b.HeatPumps.items {
		p := elemPath("heatPumps", i, c.Name)
		if c.Compressor == "" {
			v.add(p+".compressor", "required", "圧縮機(c=)がありません")
		}
	}
	for i, c := range b.Tanks.items {
		p := elemPath("tanks", i, c.Name)
		if c.Layout == nil {
			v.add(p+".layout", "required", "槽分割と流入出口(-S)がありません")
			continue
		}
		if c.Layout.Divisions < 1 {
			v.add(p+".layout.divisions", "range", "槽分割数 %d は 1 以上にしてください", c.Layout.Divisions)
		}
		ids := map[string]bool{}
		for j, pt := range c.Layout.Ports {
			pp := fmt.Sprintf("%s.layout.ports[%d]", p, j)
			if len(pt.Ident) != 1 {
				v.add(pp+".ident", "range", "経路識別子 %q は1文字にしてください", pt.Ident)
			} else if ids[pt.Ident] {
				v.add(pp+".ident", "duplicate", "経路識別子 %q が重複しています", pt.Ident)
			}
			ids[pt.Ident] = true
			layer := func(f string, n int) {
				if n < 1 || n > c.Layout.Divisions {
					v.add(pp+"."+f, "range", "層 %d は 1〜%d にしてください", n, c.Layout.Divisions)
				}
			}
			layer("inLayer", pt.InLayer)
			if pt.HeatExchanger == nil {
				layer("outLayer", pt.OutLayer)
			}
		}
	}

	// --- 要素 ---
	builtin := map[string]string{CITYWATER_NAME: "給水", OUTDRAIR_NAME: "外気"}
	for _, r := range b.Rooms.items {
		builtin[r.Name] = "室"
	}
	panelNames := map[string]bool{}
	for _, p := range b.panels() {
		panelNames[p.name] = true
	}
	compNames := map[string]bool{}
	checkName := func(p, name string) {
		switch {
		case name == "":
			v.add(p, "required", "名前がありません")
		case builtin[name] != "":
			v.add(p, "duplicate", "名前 %q は%sの名前と同じです(SYSCMP では%sへの指定になります)", name, builtin[name], builtin[name])
		case panelNames[name]:
			v.add(p, "duplicate", "名前 %q は放射パネル(部位の要素名)と同じです", name)
		case compNames[name]:
			v.add(p, "duplicate", "名前 %q のシステム要素が既にあります", name)
		}
		compNames[name] = true
	}
	known := map[string]bool{DIVERG_TYPE: true, DIVGAIR_TYPE: true, CONVRG_TYPE: true, CVRGAIR_TYPE: true,
		FLIN_TYPE: true, HCLOAD_TYPE: true, HCLOADW_TYPE: true, RMAC_TYPE: true, RMACD_TYPE: true,
		VALV_TYPE: true, TVALV_TYPE: true, QMEAS_TYPE: true}
	for i, c := range b.Components.items {
		p := elemPath("components", i, c.Name)
		checkName(fmt.Sprintf("components[%d].name", i), c.Name)
		if c.PairName != "" {
			checkName(fmt.Sprintf("components[%d].pairName", i), c.PairName)
			if c.Type != VALV_TYPE && c.Type != TVALV_TYPE {
				v.add(p+".pairName", "unsupported", "三方弁の組(PairName)は弁(V・VT)だけに書けます")
			}
		}
		kind := b.componentKind(c)
		switch {
		case c.Catalog == "" && c.Type == "":
			v.add(p+".catalog", "required", "カタログ(-c)も種類(-type)もありません")
		case c.Catalog != "" && c.Type != "":
			v.add(p+".type", "invalid", "カタログ(-c)と種類(-type)の両方があります")
		case c.Type != "" && !known[c.Type]:
			v.add(p+".type", "range", "種類 %q はカタログを持たない要素の種類(B BA C CA V VT FLI HCLD HCLDW RMAC RMACD QMEAS)ではありません", c.Type)
		}
		if c.Inlets != nil && *c.Inlets < 0 {
			v.add(p+".inlets", "range", "入口の数 %d は 0 以上にしてください", *c.Inlets)
		}
		if c.Outlets != nil && *c.Outlets < 0 {
			v.add(p+".outlets", "range", "出口の数 %d は 0 以上にしてください", *c.Outlets)
		}
		for j, s := range c.InPorts {
			if len(s) != 1 {
				v.add(fmt.Sprintf("%s.inPorts[%d]", p, j), "range", "識別記号 %q は1文字にしてください", s)
			}
		}
		for j, s := range c.OutPorts {
			if len(s) != 1 {
				v.add(fmt.Sprintf("%s.outPorts[%d]", p, j), "range", "識別記号 %q は1文字にしてください", s)
			}
		}
		v.nonNegative(p+".length", c.Length)
		if c.Env != nil && c.Room != "" {
			v.add(p+".env", "invalid", "周囲温度(-env)と設置室(-room)の両方があります")
		}
		if c.RoomHeatEff != nil && c.Room == "" {
			v.add(p+".roomHeatEff", "required", "室内供給熱量率には設置室(Room)が必要です")
		}
		v.frac(p+".roomHeatEff", c.RoomHeatEff, 0, 1, false)
		if c.Monitor != "" && c.PairName == "" {
			v.add(p+".monitor", "unsupported", "流量比率の観測(-monitor)は三方弁(PairName のある弁)だけに書けます")
		}
		if c.WetRHout != nil && !c.Wet {
			v.add(p+".wetRHout", "invalid", "出口相対湿度は除湿計算(Wet)のときだけ使います")
		}
		v.frac(p+".wetRHout", c.WetRHout, 0, 100, true)
		typed := 0
		for _, t := range []bool{c.Inflow != nil, c.RoomAC != nil, c.RoomACDetail != nil, c.InitialTemp != nil} {
			if t {
				typed++
			}
		}
		if typed > 1 {
			v.add(p, "invalid", "Inflow・RoomAC・RoomACDetail・InitialTemp は1つだけ書けます")
		}
		if kind == FLIN_TYPE && c.Inflow == nil {
			v.add(p+".inflow", "required", "流入境界条件の温度(Inflow)がありません")
		}
		if c.Inflow != nil && kind != FLIN_TYPE {
			v.add(p+".inflow", "invalid", "Inflow は流入境界条件(FLI)だけに書けます")
		}
		if c.RoomAC != nil && kind != RMAC_TYPE {
			v.add(p+".roomAC", "invalid", "RoomAC はルームエアコン(RMAC)だけに書けます")
		}
		if c.RoomACDetail != nil && kind != RMACD_TYPE {
			v.add(p+".roomACDetail", "invalid", "RoomACDetail はルームエアコン(RMACD)だけに書けます")
		}
		if t := c.InitialTemp; t != nil {
			if kind != STANK_TYPE && kind != STHEAT_TYPE && kind != "" {
				v.add(p+".initialTemp", "invalid", "初期温度は蓄熱槽・電気蓄熱暖房器だけに書けます")
			}
			n := 0
			for _, x := range []bool{t.Value != nil, t.Empty, t.Layers != nil} {
				if x {
					n++
				}
			}
			if n != 1 {
				v.add(p+".initialTemp", "invalid", "Value・Empty・Layers のどれか1つを書いてください")
			}
			if t.Layers != nil {
				if kind != STANK_TYPE {
					v.add(p+".initialTemp.layers", "invalid", "層ごとの初期温度は蓄熱槽だけに書けます")
				} else if e, ok := b.catalogByID(c.Catalog); ok {
					if tk := b.Tanks.Get(e.id); tk != nil && tk.Layout != nil && len(t.Layers) < tk.Layout.Divisions {
						v.add(p+".initialTemp.layers", "range", "層の初期温度が %d 個で槽分割数 %d より少ない", len(t.Layers), tk.Layout.Divisions)
					}
				}
			}
			if t.Empty && kind == STHEAT_TYPE {
				v.add(p+".initialTemp.empty", "invalid", "電気蓄熱暖房器は空(Empty)にできません")
			}
		}
		if c.ControlledCoil != "" {
			if e, ok := b.elementByID(c.ControlledCoil); ok && e.kind != HCCOIL_TYPE && e.kind != HCLOADW_TYPE {
				v.add(p+".controlledCoil", "kind-mismatch", "%s は冷温水コイル(HCC・HCLDW)ではありません", e.name)
			}
		}
		if c.ControlledPanel != "" {
			if e, ok := b.elementByID(c.ControlledPanel); ok && e.kind != RDPANEL_TYPE {
				v.add(p+".controlledPanel", "kind-mismatch", "%s は放射パネルではありません", e.name)
			}
		}
		for j, id := range c.ControlledPanels {
			if e, ok := b.elementByID(id); ok && e.kind != RDPANEL_TYPE {
				v.add(fmt.Sprintf("%s.controlledPanels[%d]", p, j), "kind-mismatch", "%s は放射パネル・集熱器ではありません", e.name)
			}
		}
		if kind == OMVAV_TYPE && len(c.ControlledPanels) == 0 {
			v.add(p+".controlledPanels", "required", "OMVAV の制御対象(-control)がありません")
		}
		v.varRefAmbiguous(p+".env", c.Env, varCtxEnv)
		if c.Inflow != nil {
			v.varRefAmbiguous(p+".inflow.temperature", &c.Inflow.Temperature, varCtxEnv)
			v.varRefAmbiguous(p+".inflow.humidity", c.Inflow.Humidity, varCtxEnv)
		}
	}
	for i, r := range b.Rooms.items {
		if r.SupplyAirInlets != nil && *r.SupplyAirInlets < 0 {
			v.add(elemPath("rooms", i, r.Name)+".supplyAirInlets", "range", "給気口の数 %d は 0 以上にしてください", *r.SupplyAirInlets)
		}
	}

	// --- 経路 ---
	v.names("systemPaths", b.SystemPaths.Len(), func(i int) string { return b.SystemPaths.At(i).Name })
	brIDs := map[BranchID]bool{}
	for i, sp := range b.SystemPaths.items {
		p := elemPath("systemPaths", i, sp.Name)
		if sp.Fluid != FluidWater && sp.Fluid != FluidAir && sp.Fluid != FluidAirTemp {
			v.add(p+".fluid", "range", "流体 %q は W・A・a のどれかにしてください", sp.Fluid)
		}
		for j, br := range sp.Branches {
			bp := fmt.Sprintf("%s.branches[%d]", p, j)
			if br.ID != "" {
				if brIDs[br.ID] {
					v.add(bp+".id", "duplicate", "末端経路の ID %q が重複しています", br.ID)
				}
				brIDs[br.ID] = true
			}
			if len(br.Nodes) == 0 {
				v.add(bp+".nodes", "required", "要素がありません")
				continue
			}
			for _, f := range []struct {
				n string
				f *FlowSpec
			}{{"flow", br.Flow}, {"rate", br.Rate}} {
				if f.f != nil {
					if f.f.Value != nil && f.f.Ref != nil {
						v.add(bp+"."+f.n, "invalid", "数値と参照の両方があります")
					}
					v.varRefValue(bp+"."+f.n+".ref", f.f.Ref, varCtxSchEnv)
				}
			}
			for k, nd := range br.Nodes {
				np := fmt.Sprintf("%s.nodes[%d]", bp, k)
				if nd.Element == "" {
					v.add(np+".element", "required", "要素がありません")
					continue
				}
				if len(nd.Port) > 1 {
					v.add(np+".port", "range", "経路識別子 %q は1文字にしてください", nd.Port)
				}
				v.elementAmbiguous(np+".element", nd.Element, false)
				e, ok := b.elementByID(nd.Element)
				if !ok {
					continue
				}
				if nd.BatchSchedule != "" && e.kind != STANK_TYPE {
					v.add(np+".batchSchedule", "invalid", "バッチ運転のスケジュールは蓄熱槽だけに書けます")
				}
				// 流体と要素の食い違い(水の経路に空気の分岐・合流・外気、空気の経路に水の分岐・合流・給水)
				water := sp.Fluid == FluidWater
				switch {
				case water && (e.kind == DIVGAIR_TYPE || e.kind == CVRGAIR_TYPE || e.kind == ROOM_TYPE || nd.Element == OutdoorAir):
					v.add(np+".element", "kind-mismatch", "%s は水の経路に置けません", e.name)
				case !water && sp.Fluid != "" && (e.kind == DIVERG_TYPE || e.kind == CONVRG_TYPE || nd.Element == CityWater):
					v.add(np+".element", "kind-mismatch", "%s は空気の経路に置けません", e.name)
				}
			}
		}
	}
	// --- 制御 ---
	for i, c := range b.Controls.items {
		p := fmt.Sprintf("controls[%d]", i)
		cond := func(cp string, x *Condition) {
			if x == nil || (*x == Condition{}) {
				return
			}
			v.condition(cp, x)
		}
		cond(p+".if", c.If)
		for j := range c.And {
			cond(fmt.Sprintf("%s.and[%d]", p, j), &c.And[j])
		}
		cond(p+".or", c.Or)
		if c.Valve != nil {
			if len(c.Settings) > 0 || c.If != nil || len(c.And) > 0 || c.Or != nil {
				v.add(p+".valve", "unsupported", "温調弁(Valve)の行に条件・設定は書けません")
			}
			if c.Valve.Valve == "" {
				v.add(p+".valve.valve", "required", "温調弁がありません")
			} else if e, ok := b.elementByID(c.Valve.Valve); ok && e.kind != TVALV_TYPE {
				v.add(p+".valve.valve", "kind-mismatch", "%s は温調弁(VT)ではありません", e.name)
			}
			v.varRefValue(p+".valve.init", c.Valve.Init, varCtxSchEnv)
			v.varRefValue(p+".valve.tout", c.Valve.Tout, varCtxSchEnv)
			v.elementAmbiguous(p+".valve.valve", c.Valve.Valve, false)
		} else if len(c.Settings) == 0 {
			v.add(p+".settings", "required", "設定式がありません")
		}
		for j := range c.Settings {
			s := &c.Settings[j]
			sp := fmt.Sprintf("%s.settings[%d]", p, j)
			if s.Left == (VarRef{}) {
				v.add(sp+".left", "required", "左辺がありません")
			}
			if s.Load != nil {
				if s.Load.Mode != "" && s.Load.Mode != "H" && s.Load.Mode != "C" {
					v.add(sp+".load.mode", "range", "モード %q は H・C のどちらかにしてください", s.Load.Mode)
				}
				if s.Load.Mode != "" && s.Load.Switch != "" {
					v.add(sp+".load", "invalid", "モードと切替スケジュールの両方があります")
				}
				if s.Left.Element == "" && s.Left != (VarRef{}) {
					v.add(sp+".left", "kind-mismatch", "負荷計算の設定値の左辺はシステム要素の変数にしてください")
				}
				v.varRefAmbiguous(sp+".left", &s.Left, varCtxLoad)
				v.elementAmbiguous(sp+".loadElement", s.LoadElement, true)
			} else {
				if s.LoadElement != "" {
					v.add(sp+".loadElement", "invalid", "負荷計算(Load)の無い設定に機器(LoadElement)は書けません")
				}
				v.varRefAmbiguous(sp+".left", &s.Left, varCtxCtl)
			}
			v.rightAmbiguous(sp+".right", &s.Right)
		}
	}
}

// catalogPath はカタログの Validate のパス。
func catalogPath(b *Building, c catalogEntry) string {
	type coll struct {
		name string
		n    int
		at   func(int) (CatalogID, string)
	}
	for _, x := range []coll{
		{"coils", b.Coils.Len(), func(i int) (CatalogID, string) { e := b.Coils.At(i); return e.ID, e.Name }},
		{"boilers", b.Boilers.Len(), func(i int) (CatalogID, string) { e := b.Boilers.At(i); return e.ID, e.Name }},
		{"collectors", b.Collectors.Len(), func(i int) (CatalogID, string) { e := b.Collectors.At(i); return e.ID, e.Name }},
		{"pvs", b.PVs.Len(), func(i int) (CatalogID, string) { e := b.PVs.At(i); return e.ID, e.Name }},
		{"heatPumps", b.HeatPumps.Len(), func(i int) (CatalogID, string) { e := b.HeatPumps.At(i); return e.ID, e.Name }},
		{"pipes", b.Pipes.Len(), func(i int) (CatalogID, string) { e := b.Pipes.At(i); return e.ID, e.Name }},
		{"tanks", b.Tanks.Len(), func(i int) (CatalogID, string) { e := b.Tanks.At(i); return e.ID, e.Name }},
		{"heatExchangers", b.HeatExchangers.Len(), func(i int) (CatalogID, string) { e := b.HeatExchangers.At(i); return e.ID, e.Name }},
		{"pumps", b.Pumps.Len(), func(i int) (CatalogID, string) { e := b.Pumps.At(i); return e.ID, e.Name }},
		{"vavs", b.VAVs.Len(), func(i int) (CatalogID, string) { e := b.VAVs.At(i); return e.ID, e.Name }},
		{"omvavs", b.OMVAVs.Len(), func(i int) (CatalogID, string) { e := b.OMVAVs.At(i); return e.ID, e.Name }},
		{"storageHeaters", b.StorageHeaters.Len(), func(i int) (CatalogID, string) { e := b.StorageHeaters.At(i); return e.ID, e.Name }},
		{"desiccants", b.Desiccants.Len(), func(i int) (CatalogID, string) { e := b.Desiccants.At(i); return e.ID, e.Name }},
		{"evapCoolers", b.EvapCoolers.Len(), func(i int) (CatalogID, string) { e := b.EvapCoolers.At(i); return e.ID, e.Name }},
		{"totalHeatExchangers", b.TotalHeatExchangers.Len(), func(i int) (CatalogID, string) {
			e := b.TotalHeatExchangers.At(i)
			return e.ID, e.Name
		}},
	} {
		for i := 0; i < x.n; i++ {
			if id, _ := x.at(i); id == c.id {
				// 重複名は名前では区別できないので添字で示す
				return fmt.Sprintf("%s[%d]", x.name, i)
			}
		}
	}
	return "catalogs[" + c.name + "]"
}

// elementAmbiguous は要素のハンドルを名前に戻すと別の要素に解決されるかを検査する
// (last は名前の最後の一致で引く参照 = LOAD の -e)。
func (v *validator) elementAmbiguous(path string, id ElementID, last bool) {
	if id == "" {
		return
	}
	if _, un := unresolvedName(string(id)); un {
		return
	}
	n, ok := v.b.elementName(id)
	if !ok {
		return
	}
	var got ElementID
	for _, e := range v.b.elements() {
		if e.name == n {
			got = e.id
			if !last {
				break
			}
		}
	}
	if got != id {
		v.add(path, "ambiguous-ref", "名前 %q は別のシステム要素に解決されます", n)
	}
}

// conditionOps は条件式の比較演算子。
var conditionOps = map[string]bool{">": true, ">=": true, "<": true, "<=": true, "==": true, "!=": true}

// condition は条件式(制御の if/and/or、カーテンの条件)を検査する。
func (v *validator) condition(cp string, x *Condition) {
	if !conditionOps[x.Op] {
		v.add(cp+".op", "range", "比較演算子 %q は > >= < <= == != のどれかにしてください", x.Op)
	}
	if x.Left == (VarRef{}) {
		v.add(cp+".left", "required", "左辺がありません")
	}
	if x.Right == (VarRef{}) {
		v.add(cp+".right", "required", "右辺がありません")
	}
	v.varRefAmbiguous(cp+".left", &x.Left, varCtxCtl)
	v.varRefAmbiguous(cp+".left2", x.Left2, varCtxCtl)
	v.rightAmbiguous(cp+".right", &x.Right)
}

// varRefAmbiguous は VarRef を名前に戻して読み直すと同じものを指すかを検査する。
func (v *validator) varRefAmbiguous(path string, r *VarRef, ctx varCtx) {
	if r == nil || *r == (VarRef{}) {
		return
	}
	if r.handles() > 1 || (r.handles() == 1 && r.Expr != "") {
		v.add(path, "invalid", "参照(Element・Schedule・Switch・Exterior・Path・Branch)と Expr は1つだけ書けます")
		return
	}
	if r.handles() == 0 {
		v.varExpr(path, r.Expr, ctx) // 値・気象変数・VCFILE の変数(Expr)
		return
	}
	if r.Element != "" {
		if _, un := unresolvedName(string(r.Element)); un {
			return
		}
	}
	l := &lowerer{b: v.b}
	name := l.varName(*r)
	if l.err != nil {
		return // 参照切れは refs が報告する
	}
	if got := v.b.resolveVar(name, ctx); got != *r {
		v.add(path, "ambiguous-ref", "名前 %q は別のものに解決されます", name)
	}
}

// rightAmbiguous は条件式・設定式の右辺を検査する(値として読まれる名前は Expr にする)。
func (v *validator) rightAmbiguous(path string, r *VarRef) {
	if r.handles() == 0 {
		if !isRgtLiteral(r.Expr) {
			v.varExpr(path, r.Expr, varCtxCtl)
		}
		return
	}
	l := &lowerer{b: v.b}
	if name := l.varName(*r); l.err == nil && isRgtLiteral(name) {
		v.add(path, "ambiguous-ref", "名前 %q は値として読まれます", name)
		return
	}
	v.varRefAmbiguous(path, r, varCtxCtl)
}
