package eeslism

import (
	"fmt"
	"strconv"
	"strings"
)

/*
building_system_lower.go (EQPCAT/SYSCMP/SYSPTH/CONTL の Building → InputDocument)

  - カタログは機種ごとの並び(EqcatInput の各リスト)。標準圧縮機特性は Compressors をすべて
    RefCompressors に置く(空なら nil。Run の applyBuilding がカタログの reflist.efl を読む)。
  - 要素は Components の並び。室の給気口(Room.SupplyAirInlets)は要素の後に `<室名> -Nin n` で書く
    (buildCompo は室への追記の位置に依らない)。
  - `-V`/`-Tinit`/STANK の `-S` は型の値から build が読むトークン列にする(数値は最短の10進表記)。
  - 経路・末端経路・節点・制御は並び順のまま。名前はハンドルの今の名前(+ "_" + 変数名)。
  - SYSCMP・SYSPTH は室があれば(要素・経路が無くても)書く(室の要素と結線に必要。C版 eespre の
    かつての補完と同じ)。
*/

// lowerSystem は機器・系統・制御のセクションを返す(セクション名 → 内容。無いものは ok=false)。
func (l *lowerer) systemSection(k string) (InputSection, bool) {
	b := l.b
	sec := InputSection{Name: k}
	switch k {
	case "EQPCAT":
		if len(b.catalogs()) == 0 && b.Compressors.Len() == 0 && len(b.PumpFanCurves) == 0 {
			return sec, false
		}
		sec.Eqcat, sec.RefCompressors, sec.PumpFanCurves = l.eqcat()
	case "SYSCMP":
		if b.Rooms.Len() == 0 && b.Components.Len() == 0 {
			return sec, false
		}
		sec.Compnt = l.components()
	case "SYSPTH":
		if b.Rooms.Len() == 0 && b.SystemPaths.Len() == 0 {
			return sec, false
		}
		sec.Path = l.paths()
	case "CONTL":
		if b.Controls.Len() == 0 {
			return sec, false
		}
		sec.Contl = l.controls()
	default:
		return sec, false
	}
	return sec, true
}

// fmtTok は数値をトークンにする(パースすると同じ値に戻る最短の10進表記。指数表記なし)。
func fmtTok(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func (l *lowerer) catalogName(id CatalogID) string {
	if id == "" {
		return ""
	}
	if n, ok := unresolvedName(string(id)); ok {
		return n
	}
	if e, ok := l.b.catalogByID(id); ok {
		return e.name
	}
	l.fail("カタログ %s がありません", id)
	return ""
}

func (l *lowerer) eqcat() (*EqcatInput, []RefCompressorSpec, []PumpFanCurveSpec) {
	b := l.b
	in := &EqcatInput{}
	for _, c := range b.Coils.items {
		in.Coils = append(in.Coils, HccCatDef{Name: c.Name, Et: cloneF(c.Et), Eh: cloneF(c.Eh), KA: cloneF(c.KA)})
	}
	for _, c := range b.Boilers.items {
		in.Boilers = append(in.Boilers, BoiCatDef{Name: c.Name, UnlimitedCapacity: c.UnlimitedCapacity, Energy: c.Energy,
			PartLoad: c.PartLoad, BelowMin: c.BelowMin, Rating: l.valuePtr(c.Rating), Qmin: cloneF(c.Qmin),
			Efficiency: cloneF(c.Efficiency), PumpPower: cloneF(c.PumpPower)})
	}
	for _, c := range b.Collectors.items {
		in.Collectors = append(in.Collectors, CollCatDef{Name: c.Name, Kind: c.Kind, B0: cloneF(c.B0), B1: cloneF(c.B1),
			Fd: cloneF(c.Fd), Ac: cloneF(c.Ac), Ag: cloneF(c.Ag)})
	}
	for _, c := range b.PVs.items {
		in.PVs = append(in.PVs, clonePVCatDef(c.PVCatDef))
	}
	for _, c := range b.HeatPumps.items {
		d := RefaCatDef{Name: c.Name, HeatSource: c.HeatSource, UnlimitedCapacity: c.UnlimitedCapacity,
			PartLoad: c.PartLoad, Modes: append([]string(nil), c.Modes...), Cool: cloneRefaRating(c.Cool),
			Heat: cloneRefaRating(c.Heat), PumpPower: cloneF(c.PumpPower)}
		d.Compressor = l.compressorName(c.Compressor)
		in.Refrigerators = append(in.Refrigerators, d)
	}
	for _, c := range b.Pipes.items {
		in.Pipes = append(in.Pipes, PipeCatDef{Name: c.Name, Kind: c.Kind, Ko: cloneF(c.Ko)})
	}
	for _, c := range b.Tanks.items {
		d := StankCatDef{Name: c.Name, Vol: cloneF(c.Vol), KAside: cloneF(c.KAside), KAtop: cloneF(c.KAtop),
			KAbtm: cloneF(c.KAbtm), Gxr: cloneF(c.Gxr)}
		if c.Layout != nil {
			d.Spec = tankLayoutTokens(c.Layout)
		}
		in.Tanks = append(in.Tanks, d)
	}
	for _, c := range b.HeatExchangers.items {
		in.HeatExchangers = append(in.HeatExchangers, HexCatDef{Name: c.Name, Eff: cloneF(c.Eff), KA: cloneF(c.KA)})
	}
	for _, c := range b.Pumps.items {
		in.Pumps = append(in.Pumps, clonePumpCatDef(c.PumpCatDef))
	}
	for _, c := range b.VAVs.items {
		in.Vavs = append(in.Vavs, VavCatDef{Name: c.Name, Kind: c.Kind, Gmax: cloneF(c.Gmax), Gmin: cloneF(c.Gmin), DTset: cloneF(c.DTset)})
	}
	for _, c := range b.OMVAVs.items {
		in.OMVavs = append(in.OMVavs, OMVavCatDef{Name: c.Name, Gmax: cloneF(c.Gmax), Gmin: cloneF(c.Gmin)})
	}
	for _, c := range b.StorageHeaters.items {
		in.StorageHeaters = append(in.StorageHeaters, StheatCatDef{Name: c.Name, Q: cloneF(c.Q), Hcap: cloneF(c.Hcap),
			KA: cloneF(c.KA), Eff: cloneF(c.Eff), PCMName: lowerName(l, &b.PCMs, c.PCM, "PCM")})
	}
	for _, c := range b.TotalHeatExchangers.items {
		in.TotalHeatExchangers = append(in.TotalHeatExchangers, ThexCatDef{Name: c.Name, Et: cloneF(c.Et), Eh: cloneF(c.Eh)})
	}
	for _, c := range b.Desiccants.items {
		in.Desiccants = append(in.Desiccants, DesiCatDef{Name: c.Name,
			R:    inverseUnit(c.ParticleDiameter, 100, func(x float64) float64 { return x / 100.0 }),
			Ms:   inverseUnit(c.Mass, 1000, func(x float64) float64 { return x / 1000.0 }),
			Rows: inverseUnit(c.PackingDensity, 0.001, func(x float64) float64 { return x * 1000.0 }),
			Uad:  cloneF(c.Uad), A: cloneF(c.A)})
	}
	for _, c := range b.EvapCoolers.items {
		in.EvapCoolers = append(in.EvapCoolers, EvacCatDef{Name: c.Name, N: cloneI(c.N), Nlayer: cloneI(c.Nlayer),
			Awet: cloneF(c.Awet), Adry: cloneF(c.Adry), Hwet: cloneF(c.Hwet), Hdry: cloneF(c.Hdry)})
	}
	var comps []RefCompressorSpec
	for _, c := range b.Compressors.items {
		comps = append(comps, c.RefCompressorSpec)
	}
	curves := append([]PumpFanCurveSpec(nil), b.PumpFanCurves...)
	return in, comps, curves
}

// compressorName は圧縮機のハンドルをテキストの `c=` の名前(圧縮機の Type)にする。
func (l *lowerer) compressorName(id CompressorID) string {
	if id == "" {
		return ""
	}
	if n, ok := unresolvedName(string(id)); ok {
		return n
	}
	if cp := l.b.Compressors.Get(id); cp != nil {
		return cp.Type
	}
	l.fail("圧縮機 %s がありません", id)
	return ""
}

// inverseUnit は SI の値 p をテキストの単位に戻す(scale 倍の近似から、conv で p に戻る最短の表記)。
func inverseUnit(p *float64, scale float64, conv func(float64) float64) *float64 {
	if p == nil {
		return nil
	}
	v := unitInverse(*p, *p*scale, conv)
	return &v
}

// tankLayoutTokens は TankLayout を STANK の `-S` のトークン列にする。
func tankLayoutTokens(t *TankLayout) []string {
	toks := []string{"N=" + strconv.Itoa(t.Divisions)}
	for _, p := range t.Ports {
		s := p.Ident + ":" + strconv.Itoa(p.InLayer)
		if hx := p.HeatExchanger; hx != nil {
			switch {
			case hx.Effectiveness != nil:
				s += "_eff=" + fmtTok(*hx.Effectiveness)
			case hx.KA != nil:
				s += "_KA=" + fmtTok(*hx.KA)
			case hx.Diameter != nil || hx.Length != nil:
				var d, l float64
				if hx.Diameter != nil {
					d = *hx.Diameter
				}
				if hx.Length != nil {
					l = *hx.Length
				}
				s += "_d=" + fmtTok(d) + "_" + fmtTok(l)
			default:
				s += "_eff=0"
			}
		} else {
			s += "-" + strconv.Itoa(p.OutLayer)
		}
		toks = append(toks, s)
	}
	return toks
}

// elementName は要素のハンドルをテキストの名前にする。
func (l *lowerer) elementName(id ElementID) string {
	if id == "" {
		return ""
	}
	if n, ok := l.b.elementName(id); ok {
		return n
	}
	l.fail("システム要素 %s がありません", id)
	return ""
}

// varName は VarRef をテキストの名前にする。
func (l *lowerer) varName(v VarRef) string {
	b := l.b
	switch {
	case v.Element != "":
		return joinVarName(l.elementName(v.Element), v.Var)
	case v.Schedule != "":
		return l.scheduleName(v.Schedule)
	case v.Switch != "":
		return l.switchName(v.Switch)
	case v.Exterior != "":
		return joinVarName(lowerName(l, &b.ExteriorSurfaces, v.Exterior, "外表面"), v.Var)
	case v.Path != "":
		return joinVarName(lowerName(l, &b.SystemPaths, v.Path, "システム経路"), v.Var)
	case v.Branch != "":
		if n, ok := unresolvedName(string(v.Branch)); ok {
			return joinVarName(n, v.Var)
		}
		_, br := b.branchByID(v.Branch)
		if br == nil {
			l.fail("末端経路 %s がありません", v.Branch)
			return ""
		}
		n, ok := b.branchLabelName(br)
		if !ok {
			l.fail("末端経路 %s に名前(節点の Label)がありません", v.Branch)
		}
		return joinVarName(n, v.Var)
	}
	return v.Expr
}

// varNamePtr は varName の nil 許容版(nil は "")。
func (l *lowerer) varNamePtr(v *VarRef) string {
	if v == nil {
		return ""
	}
	return l.varName(*v)
}

// components は要素(と室の給気口)を名前の形にする(lower が使う)。
func (l *lowerer) components() *CompntInput {
	b := l.b
	in := &CompntInput{}
	for _, c := range b.Components.items {
		in.Components = append(in.Components, l.componentDef(c))
	}
	for _, r := range b.Rooms.items {
		if r.SupplyAirInlets != nil {
			in.Components = append(in.Components, CompntDef{Name: r.Name, Nin: cloneI(r.SupplyAirInlets)})
		}
	}
	return in
}

// componentDef は要素1つを名前の形(SYSCMP の DTO)にする。
func (l *lowerer) componentDef(c *Component) CompntDef {
	b := l.b
	d := CompntDef{Name: c.Name, PairName: c.PairName, Catalog: l.catalogName(c.Catalog), Type: c.Type,
		Nin: cloneI(c.Inlets), Nout: cloneI(c.Outlets), Length: cloneF(c.Length),
		RoomHeatEff: cloneF(c.RoomHeatEff), Wet: c.Wet, WetRHout: cloneF(c.WetRHout),
		PCMWeight: cloneF(c.PCMWeight), Ac: cloneF(c.Ac), PVcap: cloneF(c.PVcap), Area: cloneF(c.Area)}
	if c.InPorts != nil {
		d.InPorts = append([]string{}, c.InPorts...)
	}
	if c.OutPorts != nil {
		d.OutPorts = append([]string{}, c.OutPorts...)
	}
	if c.Env != nil {
		d.Env = l.varName(*c.Env)
	}
	d.Room = lowerName(l, &b.Rooms, c.Room, "室")
	d.Exs = lowerName(l, &b.ExteriorSurfaces, c.Exterior, "外表面")
	d.HccName = l.elementName(c.ControlledCoil)
	d.PanelName = l.elementName(c.ControlledPanel)
	d.Control = l.controlledPanelsName(c)
	d.Monitor = l.monitorName(c.Monitor)
	d.Params = l.componentParams(c)
	if t := c.InitialTemp; t != nil {
		d.TInit = initialTempTokens(t)
	}
	return d
}

// controlledPanelsName は OMVAV の `-control` の名前(`<名前>-<名前>…`。無ければ "")。
func (l *lowerer) controlledPanelsName(c *Component) string {
	if len(c.ControlledPanels) == 0 {
		return ""
	}
	names := make([]string, len(c.ControlledPanels))
	for i, p := range c.ControlledPanels {
		names[i] = l.elementName(p)
	}
	return strings.Join(names, "-")
}

// monitorName は `-monitor` の末端経路の名前(無ければ "")。
func (l *lowerer) monitorName(id BranchID) string {
	if id == "" {
		return ""
	}
	if n, ok := unresolvedName(string(id)); ok {
		return n
	}
	if n, ok := l.b.branchPlistName(id); ok {
		return n
	}
	l.fail("末端経路 %s がありません", id)
	return ""
}

// componentParams は要素の `-V` の語(流入境界条件・ルームエアコン。無ければ nil)。
// lower が書く語と、構築が COMPNT.Params に渡すトークン列は同じ。
func (l *lowerer) componentParams(c *Component) []string {
	switch {
	case c.Inflow != nil:
		params := []string{"t=" + l.varName(c.Inflow.Temperature)}
		if c.Inflow.Humidity != nil {
			params = append(params, "x="+l.varName(*c.Inflow.Humidity))
		}
		return params
	case c.RoomAC != nil:
		p := c.RoomAC
		return keyValueTokens([]string{"Qh", "Qhmax", "Qc", "Qcmax", "COPc", "COPh"},
			[]*float64{p.Qh, p.Qhmax, p.Qc, p.Qcmax, p.COPc, p.COPh}, p.Extra)
	case c.RoomACDetail != nil:
		p := c.RoomACDetail
		return keyValueTokens(
			[]string{"Qc", "Qcmax", "Qcmin", "Ec", "Ecmax", "Ecmin", "Qh", "Qhmax", "Qhmin", "Eh", "Ehmax", "Ehmin", "Gi", "Go"},
			[]*float64{p.Qc, p.Qcmax, p.Qcmin, p.Ec, p.Ecmax, p.Ecmin, p.Qh, p.Qhmax, p.Qhmin, p.Eh, p.Ehmax, p.Ehmin, p.Gi, p.Go},
			p.Extra)
	}
	return nil
}

func keyValueTokens(keys []string, vals []*float64, extra []string) []string {
	toks := []string{}
	for i, k := range keys {
		if vals[i] != nil {
			toks = append(toks, k+"="+fmtTok(*vals[i]))
		}
	}
	return append(toks, extra...)
}

func initialTempTokens(t *InitialTemp) []string {
	switch {
	case t.Empty:
		return []string{string(TANK_EMPTY)}
	case t.Layers != nil:
		toks := []string{}
		for i, ly := range t.Layers {
			s := fmtTok(ly.Temp)
			if ly.Empty {
				s = string(TANK_EMPTY)
			}
			if i == 0 {
				s = "(" + s
			}
			toks = append(toks, s)
		}
		if len(toks) == 0 {
			toks = append(toks, "(")
		}
		return append(toks, ")")
	case t.Value != nil:
		return []string{fmtTok(*t.Value)}
	}
	return nil
}

// paths は経路を名前の形にする(lower が使う)。
func (l *lowerer) paths() *PathInput {
	in := &PathInput{}
	for _, p := range l.b.SystemPaths.items {
		in.Paths = append(in.Paths, l.pathDef(p))
	}
	return in
}

// pathDef は経路1つを名前の形(SYSPTH の DTO)にする。
func (l *lowerer) pathDef(p *SystemPath) MainPathDef {
	mp := MainPathDef{Name: p.Name, Sys: p.System, Fluid: p.Fluid}
	for _, br := range p.Branches {
		pl := PathListDef{Name: br.Name, Flow: l.flowSpec(br.Flow), Rate: l.flowSpec(br.Rate)}
		for _, nd := range br.Nodes {
			e := PathElementDef{Name: l.elementName(nd.Element), Ident: nd.Port}
			if nd.BatchSchedule != "" {
				s := l.switchName(nd.BatchSchedule)
				e.BatchSchedule = &s
			}
			if nd.Label != nil {
				s := *nd.Label
				e.Label = &s
			}
			pl.Elements = append(pl.Elements, e)
		}
		mp.Plists = append(mp.Plists, pl)
	}
	return mp
}

func (l *lowerer) flowSpec(f *FlowSpec) *PathFlowSpec {
	switch {
	case f == nil:
		return nil
	case f.Value != nil:
		return PathFlowConst(*f.Value)
	case f.Ref != nil:
		return PathFlowRef(l.varName(*f.Ref))
	}
	return &PathFlowSpec{}
}

// controls は制御を名前の形にする(lower が使う)。
func (l *lowerer) controls() *ContlInput {
	in := &ContlInput{}
	for _, c := range l.b.Controls.items {
		in.Controls = append(in.Controls, l.controlDef(c))
	}
	return in
}

// controlDef は制御1つを名前の形(CONTL の DTO)にする。
func (l *lowerer) controlDef(c *Control) ContlDef {
	d := ContlDef{}
	if c.If != nil {
		x := l.cond(c.If)
		d.If = &x
	}
	for i := range c.And {
		d.And = append(d.And, l.cond(&c.And[i]))
	}
	if c.Or != nil {
		x := l.cond(c.Or)
		d.Or = &x
	}
	for _, s := range c.Settings {
		st := ContlSet{Lft: l.varName(s.Left), Rgt: l.varName(s.Right)}
		if s.Load != nil {
			st.Load = &ContlLoad{Switch: l.loadSwitchName(s.Load)}
			st.LoadComp = l.elementName(s.LoadElement)
		}
		d.Sets = append(d.Sets, st)
	}
	if v := c.Valve; v != nil {
		d.Valv = &ContlValv{Name: l.elementName(v.Valve), Init: l.varNamePtr(v.Init), Tout: l.varNamePtr(v.Tout)}
	}
	return d
}

// loadSwitchName は `LOAD:` の後ろの名前(切替スケジュール名・モード文字。`LOAD` 単独は nil)。
func (l *lowerer) loadSwitchName(ld *LoadMode) *string {
	switch {
	case ld.Switch != "":
		n := l.switchName(ld.Switch)
		return &n
	case ld.Mode != "":
		m := ld.Mode
		return &m
	}
	return nil
}

// cond は条件式を名前の形(ContlCond。lower が書く条件式・構築の buildContlCond・カーテンの条件式)にする。
func (l *lowerer) cond(c *Condition) ContlCond {
	out := ContlCond{Lft1: l.varName(c.Left), Op: c.Op, Rgt: l.varName(c.Right)}
	if c.Left2 != nil {
		s := l.varName(*c.Left2)
		out.Lft2 = &s
	}
	return out
}

var _ = fmt.Sprintf
