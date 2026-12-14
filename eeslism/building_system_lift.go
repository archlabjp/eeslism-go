package eeslism

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

/*
building_system_lift.go (EQPCAT/SYSCMP/SYSPTH/CONTL の InputDocument → Building)

名前による参照は build と同じ規則でハンドルに解決する(解決できない名前は "?名前")。
テキストの約束事は次のように解く:

  - SYSCMP の `<室名> -Nin n` は Room.SupplyAirInlets。組込み要素 `_CW`/`_OA` に `-type FLI -V … *` を
    書いた行は C版でも設定が捨てられる(使われない FLIN が1つ増えるだけ)ので落とす。
  - `-V`/`-S`/`-Tinit` のトークン列は機種ごとの型(InflowParams・RoomACParams・RoomACDetailParams・
    InitialTemp)に、EQPCAT STANK の `-S` は TankLayout に読む。
  - 経路の `<名前>[<識別子>]`・`<名前>/<スケジュール>`・`<名前>:<ラベル>` は PathNode の各欄。
  - 制御式の名前は C版 ctlvptr の探索順(設定値スケジュール → 切替スケジュール → 気象変数 → 外表面 →
    経路 → 名前付き末端経路 → VCFILE → システム要素)で VarRef にする。

Building で表せない書き方(解釈できない `-V` の中身、組込み要素への機器の指定、同じ室の -Nin の
重複など)は *LiftError。
*/

// liftSystem は EQPCAT・SYSCMP・SYSPTH・CONTL を Building に入れる(外皮・スケジュールの後に呼ぶ)。
//
// src は DTO の要素 → 元の行(InputDocument.srcPos。nil なら位置を記録しない)。
func liftSystem(b *Building, eq, cmp, pth, ctl *InputSection, src posTable) error {
	if eq != nil {
		if err := liftEqcat(b, eq, src); err != nil {
			return err
		}
	}
	l := &sysLifter{b: b, src: src}
	if cmp != nil && cmp.Compnt != nil {
		if err := l.components(cmp.Compnt); err != nil {
			return err
		}
	}
	if pth != nil && pth.Path != nil {
		l.paths(pth.Path)
	}
	l.resolveComponentRefs()
	l.sealComponentTexts()
	if ctl != nil && ctl.Contl != nil {
		l.controls(ctl.Contl)
	}
	return l.err
}

// ---------------------------------------------------------------------------
// EQPCAT
// ---------------------------------------------------------------------------

func liftEqcat(b *Building, sec *InputSection, src posTable) error {
	in := sec.Eqcat
	if in == nil {
		in = new(EqcatInput)
	}
	// 参照カタログ(buildEqcat と同じく DTO 内蔵 → カタログファイルの順)
	for _, c := range append(append([]RefCompressorSpec(nil), in.Compressors...), sec.RefCompressors...) {
		b.Compressors.Add(Compressor{RefCompressorSpec: c})
	}
	b.PumpFanCurves = append(append([]PumpFanCurveSpec(nil), in.PumpFanCurves...), sec.PumpFanCurves...)
	// カタログファイルから読んだ分を記録する(Format はこれと同じ内容のときだけ省いて書ける)
	b.eqcatOrigin = &eqcatOrigin{
		compressors: append([]RefCompressorSpec(nil), sec.RefCompressors...),
		curves:      append([]PumpFanCurveSpec(nil), sec.PumpFanCurves...),
	}

	for i, d := range in.Coils {
		addAt(b, &b.Coils, Coil{HccCatDef: HccCatDef{Name: d.Name, Et: cloneF(d.Et), Eh: cloneF(d.Eh), KA: cloneF(d.KA)}}, src[&in.Coils[i]])
	}
	for i, d := range in.Boilers {
		c := Boiler{Name: d.Name, UnlimitedCapacity: d.UnlimitedCapacity, Energy: d.Energy, PartLoad: d.PartLoad,
			BelowMin: d.BelowMin, Qmin: cloneF(d.Qmin), Efficiency: cloneF(d.Efficiency), PumpPower: cloneF(d.PumpPower)}
		if d.Rating != "" {
			c.Rating = b.valueRefPtr(d.Rating) // Boicaint: 設定値スケジュール → envptr
		}
		addAt(b, &b.Boilers, c, src[&in.Boilers[i]])
	}
	for i, d := range in.Collectors {
		addAt(b, &b.Collectors, Collector{CollCatDef: CollCatDef{Name: d.Name, Kind: d.Kind, B0: cloneF(d.B0), B1: cloneF(d.B1),
			Fd: cloneF(d.Fd), Ac: cloneF(d.Ac), Ag: cloneF(d.Ag)}}, src[&in.Collectors[i]])
	}
	for i, d := range in.PVs {
		addAt(b, &b.PVs, PVArray{PVCatDef: clonePVCatDef(d)}, src[&in.PVs[i]])
	}
	for i, d := range in.Refrigerators {
		c := HeatPump{Name: d.Name, HeatSource: d.HeatSource, UnlimitedCapacity: d.UnlimitedCapacity,
			PartLoad: d.PartLoad, Modes: append([]string(nil), d.Modes...), Cool: cloneRefaRating(d.Cool),
			Heat: cloneRefaRating(d.Heat), PumpPower: cloneF(d.PumpPower)}
		if d.Compressor != "" {
			c.Compressor = CompressorID(UnresolvedRef(d.Compressor))
			// buildRefaCat は圧縮機の Type(cname)で最初に一致したものを使う
			for _, cp := range b.Compressors.items {
				if cp.Type == d.Compressor {
					c.Compressor = cp.ID
					break
				}
			}
		}
		addAt(b, &b.HeatPumps, c, src[&in.Refrigerators[i]])
	}
	for i, d := range in.Pipes {
		addAt(b, &b.Pipes, Pipe{PipeCatDef: PipeCatDef{Name: d.Name, Kind: d.Kind, Ko: cloneF(d.Ko)}}, src[&in.Pipes[i]])
	}
	// 表せない書き方があっても最後まで読む(セクションだけの lift は失敗しない。sectionBuilding)。
	// エラーは最初のもの。
	var lerr error
	for i, d := range in.Tanks {
		c := Tank{Name: d.Name, Vol: cloneF(d.Vol), KAside: cloneF(d.KAside), KAtop: cloneF(d.KAtop),
			KAbtm: cloneF(d.KAbtm), Gxr: cloneF(d.Gxr)}
		if d.Spec != nil {
			lay, err := parseTankLayout(d.Spec)
			if err != nil && lerr == nil {
				// 位置は表せない語の行(分からなければカタログの行)
				lerr = &LiftError{Section: "EQPCAT", Msg: fmt.Sprintf("STANK %s: %v", d.Name, err),
					Pos: tokenPos(src, d.Spec, err, src[&in.Tanks[i]])}
			}
			if err == nil {
				c.Layout = lay
			}
			c.textSpec, c.textLayout = append([]string{}, d.Spec...), tankLayoutKey(c.Layout)
		}
		addAt(b, &b.Tanks, c, src[&in.Tanks[i]])
	}
	for i, d := range in.HeatExchangers {
		addAt(b, &b.HeatExchangers, HeatExchanger{HexCatDef: HexCatDef{Name: d.Name, Eff: cloneF(d.Eff), KA: cloneF(d.KA)}}, src[&in.HeatExchangers[i]])
	}
	for i, d := range in.Pumps {
		addAt(b, &b.Pumps, Pump{PumpCatDef: clonePumpCatDef(d)}, src[&in.Pumps[i]])
	}
	for i, d := range in.Vavs {
		addAt(b, &b.VAVs, VAVUnit{VavCatDef: VavCatDef{Name: d.Name, Kind: d.Kind, Gmax: cloneF(d.Gmax), Gmin: cloneF(d.Gmin), DTset: cloneF(d.DTset)}}, src[&in.Vavs[i]])
	}
	for i, d := range in.OMVavs {
		addAt(b, &b.OMVAVs, OMVAVUnit{OMVavCatDef: OMVavCatDef{Name: d.Name, Gmax: cloneF(d.Gmax), Gmin: cloneF(d.Gmin)}}, src[&in.OMVavs[i]])
	}
	for i, d := range in.StorageHeaters {
		c := StorageHeater{Name: d.Name, Q: cloneF(d.Q), Hcap: cloneF(d.Hcap), KA: cloneF(d.KA), Eff: cloneF(d.Eff)}
		if d.PCMName != "" {
			// Stheatint は最後に一致した PCM を使う
			c.PCM = PCMID(UnresolvedRef(d.PCMName))
			for _, p := range b.PCMs.items {
				if p.Name == d.PCMName {
					c.PCM = p.ID
				}
			}
		}
		addAt(b, &b.StorageHeaters, c, src[&in.StorageHeaters[i]])
	}
	for i, d := range in.TotalHeatExchangers {
		addAt(b, &b.TotalHeatExchangers, TotalHeatExchanger{ThexCatDef: ThexCatDef{Name: d.Name, Et: cloneF(d.Et), Eh: cloneF(d.Eh)}}, src[&in.TotalHeatExchangers[i]])
	}
	for i, d := range in.Desiccants {
		addAt(b, &b.Desiccants, Desiccant{Name: d.Name, ParticleDiameter: cmToM(d.R), Mass: gToKg(d.Ms),
			PackingDensity: gcm3ToKgm3(d.Rows), Uad: cloneF(d.Uad), A: cloneF(d.A),
			textR: cloneF(d.R), textMs: cloneF(d.Ms), textRows: cloneF(d.Rows)}, src[&in.Desiccants[i]])
	}
	for i, d := range in.EvapCoolers {
		addAt(b, &b.EvapCoolers, EvapCooler{EvacCatDef: EvacCatDef{Name: d.Name, N: cloneI(d.N), Nlayer: cloneI(d.Nlayer),
			Awet: cloneF(d.Awet), Adry: cloneF(d.Adry), Hwet: cloneF(d.Hwet), Hdry: cloneF(d.Hdry)}}, src[&in.EvapCoolers[i]])
	}
	return lerr
}

// parseTankLayout は STANK の `-S` のトークン列を TankLayout にする(Stankmemloc と同じ解釈)。
// Stankmemloc が読み飛ばす語・入力エラーになる語はエラー(Building で表さない)。
func parseTankLayout(spec []string) (*TankLayout, error) {
	lay := &TankLayout{}
	seenN := false
	for i, ss := range spec {
		if strings.HasPrefix(ss, "N=") {
			n, err := strconv.Atoi(ss[2:])
			if err != nil || seenN {
				return nil, tokErrorf(i, "槽分割 %q を表せません", ss)
			}
			lay.Divisions, seenN = n, true
			continue
		}
		c := strings.IndexByte(ss, ':')
		if c != 1 {
			return nil, tokErrorf(i, "流入出口 %q を表せません", ss)
		}
		p := TankPort{Ident: ss[:1]}
		after := ss[c+1:]
		if k := strings.IndexByte(after, '-'); k >= 0 {
			in, err1 := strconv.Atoi(after[:k])
			out, err2 := strconv.Atoi(after[k+1:])
			if err1 != nil || err2 != nil {
				return nil, tokErrorf(i, "流入出口 %q を表せません", ss)
			}
			p.InLayer, p.OutLayer = in, out
		} else if k := strings.IndexByte(after, '_'); k >= 0 {
			in, err := strconv.Atoi(after[:k])
			if err != nil {
				return nil, tokErrorf(i, "流入出口 %q を表せません", ss)
			}
			p.InLayer = in
			hx := &TankHeatExchanger{}
			rest := after[k+1:]
			eq := strings.IndexByte(rest, '=')
			if rest == "" || eq < 0 {
				return nil, tokErrorf(i, "内蔵熱交換器 %q を表せません", ss)
			}
			val := rest[eq+1:]
			switch rest[0] {
			case 'e':
				v, err := strconv.ParseFloat(val, 64)
				if err != nil {
					return nil, tokErrorf(i, "内蔵熱交換器 %q を表せません", ss)
				}
				hx.Effectiveness = &v
			case 'K':
				v, err := strconv.ParseFloat(val, 64)
				if err != nil {
					return nil, tokErrorf(i, "内蔵熱交換器 %q を表せません", ss)
				}
				hx.KA = &v
			case 'd':
				s := strings.IndexByte(val, '_')
				if s < 0 {
					return nil, tokErrorf(i, "内蔵熱交換器 %q を表せません", ss)
				}
				d, err1 := strconv.ParseFloat(val[:s], 64)
				l, err2 := strconv.ParseFloat(val[s+1:], 64)
				if err1 != nil || err2 != nil {
					return nil, tokErrorf(i, "内蔵熱交換器 %q を表せません", ss)
				}
				hx.Diameter, hx.Length = &d, &l
			default:
				return nil, tokErrorf(i, "内蔵熱交換器 %q を表せません", ss)
			}
			p.HeatExchanger = hx
		} else {
			return nil, tokErrorf(i, "流入出口 %q を表せません", ss)
		}
		lay.Ports = append(lay.Ports, p)
	}
	return lay, nil
}

// ---------------------------------------------------------------------------
// SYSCMP・SYSPTH・CONTL
// ---------------------------------------------------------------------------

type sysLifter struct {
	b   *Building
	src posTable // DTO の要素 → 元の行(InputDocument.srcPos。nil なら位置を記録しない)
	err error
	// errLine は fail のエラーの位置(いま読んでいる要素の行)
	errLine int
	// 要素の名前の参照(全要素を登録した後に解決する)
	pending []func()
	// section はセクションだけの lift(sectionBuilding)。組込み要素(_CW・_OA・室)と同じ名前の行も
	// 要素にし、Building で表せない書き方も失敗にせず表せる所まで読む(構築はテキストの DTO を使う)。
	section bool
	// compTexts は要素とそのテキストの DTO(参照を解決した後に textDef にする。sealComponentTexts)。
	compTexts []compText
}

type compText struct {
	id ComponentID
	d  *CompntDef
}

// sealComponentTexts は要素にテキストの DTO を記録する(参照をすべて解決した後に呼ぶ)。
func (l *sysLifter) sealComponentTexts() {
	refs := l.b.refs()
	for _, t := range l.compTexts {
		c := l.b.Components.Get(t.id)
		c.text = newTextDef(*t.d, refs.componentDef(c))
	}
	l.compTexts = nil
}

func (l *sysLifter) fail(section, format string, a ...any) {
	if l.err == nil {
		l.err = &LiftError{Section: section, Msg: fmt.Sprintf(format, a...), Pos: l.errLine}
	}
}

// elementRef は名前を要素のハンドルにする(FindComponent と同じく並び順で最初)。
func (l *sysLifter) elementRef(name string) ElementID {
	if id, ok := l.b.elementIDByName(name); ok {
		return id
	}
	return ElementID(UnresolvedRef(name))
}

// isBuiltinName は SYSCMP で組込み要素(_CW・_OA・室)への追記になる名前か(buildCompo の Ncrm)。
func (b *Building) isBuiltinName(name string) (*Room, bool) {
	if name == CITYWATER_NAME || name == OUTDRAIR_NAME {
		return nil, true
	}
	if r := b.Rooms.ByName(name); r != nil {
		return r, true
	}
	return nil, false
}

func (l *sysLifter) components(in *CompntInput) error {
	b := l.b
	type item struct {
		d  *CompntDef
		id ComponentID
	}
	var items []item
	// fail は表せない書き方のエラー(セクションだけの lift では読み続ける)
	fail := func(err error) error {
		if l.section {
			return nil
		}
		return err
	}
	for i := range in.Components {
		d := &in.Components[i]
		line := l.src[d] // 要素の行(SYSCMP の各行の先頭の名前の行)
		if d.PairName == "" && !l.section {
			if r, ok := b.isBuiltinName(d.Name); ok {
				err := liftBuiltinEntry(r, d, line)
				if err == nil {
					continue
				}
				if err != errBuiltinOther {
					return err
				}
				// -Nin 以外も書いた行は、テキストと同じく組込み要素と同じ名前の要素として残す
				// (buildCompo は組込み要素への追記として扱い、-Nin 以外は Eqsys への副作用だけが残る)
			}
		}
		c := Component{Name: d.Name, PairName: d.PairName, Type: d.Type,
			Inlets: cloneI(d.Nin), Outlets: cloneI(d.Nout),
			InPorts: append([]string(nil), d.InPorts...), OutPorts: append([]string(nil), d.OutPorts...),
			Length: cloneF(d.Length), RoomHeatEff: cloneF(d.RoomHeatEff), Wet: d.Wet, WetRHout: cloneF(d.WetRHout),
			PCMWeight: cloneF(d.PCMWeight), Ac: cloneF(d.Ac), PVcap: cloneF(d.PVcap), Area: cloneF(d.Area)}
		if d.InPorts == nil {
			c.InPorts = nil
		}
		if d.OutPorts == nil {
			c.OutPorts = nil
		}
		// -c と -type の両方: buildCompo はカタログで種類を決めてから -type で上書きする(両方を残す)
		if d.Catalog != "" {
			if e, ok := b.catalogByName(d.Catalog); ok {
				c.Catalog = e.id
			} else {
				c.Catalog = CatalogID(UnresolvedRef(d.Catalog))
			}
		}
		// -V/-S と -Tinit の両方: 構築は -Tinit だけを読む(COMPNT.tparmTokens。-V/-S は使われない)
		if d.Params != nil && d.TInit == nil {
			if err := fail(liftComponentParams(b, &c, d, l.src, line)); err != nil {
				return err
			}
		}
		if d.TInit != nil {
			t, err := parseInitialTemp(d.TInit)
			if err != nil {
				if err := fail(&LiftError{Section: "SYSCMP", Msg: fmt.Sprintf("%s: -Tinit %v", d.Name, err),
					Pos: tokenPos(l.src, d.TInit, err, line)}); err != nil {
					return err
				}
			} else {
				c.InitialTemp = t
			}
		}
		id := addAt(b, &b.Components, c, line)
		items = append(items, item{d, id})
		l.compTexts = append(l.compTexts, compText{id, d})
	}
	// 名前の参照は全要素(室・パネル・SYSCMP)が揃ってから解決する
	for _, it := range items {
		d, c := it.d, b.Components.Get(it.id)
		if d.Env != "" {
			v := l.varRef(d.Env, varCtxEnv)
			c.Env = &v
		}
		if d.Room != "" {
			c.Room = resolveName(&b.Rooms, d.Room)
		}
		if d.Exs != "" {
			c.Exterior = resolveName(&b.ExteriorSurfaces, d.Exs)
		}
		if d.HccName != "" {
			c.ControlledCoil = l.elementRefKind(d.HccName, HCCOIL_TYPE, HCLOADW_TYPE)
		}
		if d.PanelName != "" {
			c.ControlledPanel = l.elementRefKind(d.PanelName, RDPANEL_TYPE)
		}
		if d.Control != "" {
			for _, n := range strings.Split(d.Control, "-") {
				c.ControlledPanels = append(c.ControlledPanels, l.elementRef(n))
			}
		}
		if d.Monitor != "" {
			name := d.Monitor
			cc := c
			l.pending = append(l.pending, func() { cc.Monitor = l.branchByPlistName(name) })
		}
	}
	return nil
}

// elementRefKind は名前 name で種類が kinds のどれかの最初の要素(hccptr・rdpnlptr は種類が
// 合うまで探す)。無ければ名前で最初の要素(Validate が種類の食い違いにする)、それも無ければ未解決。
func (l *sysLifter) elementRefKind(name string, kinds ...EqpType) ElementID {
	for _, e := range l.b.elements() {
		if e.name != name {
			continue
		}
		for _, k := range kinds {
			if e.kind == k {
				return e.id
			}
		}
	}
	return l.elementRef(name)
}

// errBuiltinOther は組込み要素と同じ名前の SYSCMP の行に、Room.SupplyAirInlets で表せない指定
// (室の -Nin 以外)があること(liftBuiltinEntry)。その行は要素として残す。
var errBuiltinOther = errors.New("builtin entry with other options")

// liftBuiltinEntry は組込み要素と同じ名前の SYSCMP の行(buildCompo は既存の要素への追記として
// 扱う)を読む。室の `-Nin` だけが効く。`_CW`/`_OA` に `-type FLI`(と `-V`)だけを書いた行は
// C版でも捨てられるので落とす。それ以外は表せない。
// line はその行の位置(エラーの Pos)。
func liftBuiltinEntry(r *Room, d *CompntDef, line int) error {
	rest := *d
	rest.Name, rest.Nin = "", nil
	if r == nil {
		rest.Params = nil
		if rest.Type == FLIN_TYPE {
			rest.Type = ""
		}
	}
	if !isZeroCompntDef(&rest) || (r == nil && d.Nin != nil) {
		return errBuiltinOther
	}
	if r != nil && d.Nin != nil {
		if r.SupplyAirInlets != nil {
			return &LiftError{Section: "SYSCMP", Msg: fmt.Sprintf("室 %s の -Nin が2回あります", d.Name), Pos: line}
		}
		r.SupplyAirInlets = cloneI(d.Nin)
	}
	return nil
}

func isZeroCompntDef(d *CompntDef) bool {
	return d.Name == "" && d.PairName == "" && d.Catalog == "" && d.Type == "" && d.Nin == nil && d.Nout == nil &&
		d.InPorts == nil && d.OutPorts == nil && d.Length == nil && d.Env == "" && d.Room == "" &&
		d.RoomHeatEff == nil && d.Exs == "" && d.Params == nil && d.TInit == nil && d.HccName == "" &&
		d.PanelName == "" && !d.Wet && d.WetRHout == nil && d.Control == "" && d.Monitor == "" &&
		d.PCMWeight == nil && d.Ac == nil && d.PVcap == nil && d.Area == nil
}

// liftComponentParams は `-V`/`-S` の中身を要素の種類ごとの型にする。
//
// line は要素の行(エラーの位置。表せない語の行が分かればその行)。
func liftComponentParams(b *Building, c *Component, d *CompntDef, src posTable, line int) error {
	// badAt は i 番目の語(i < 0 なら最初の語)を表せないエラー
	badAt := func(i int, format string, a ...any) error {
		return &LiftError{Section: "SYSCMP", Msg: fmt.Sprintf("%s -V: ", d.Name) + fmt.Sprintf(format, a...),
			Pos: tokenPos(src, d.Params, tokErrorf(max(i, 0), ""), line)}
	}
	bad := func(format string, a ...any) error { return badAt(-1, format, a...) }
	for i, t := range d.Params {
		if t == "\n" || strings.Contains(t, "*") {
			return badAt(i, "改行・`*` を含む語は表せません")
		}
	}
	switch d.Type {
	case FLIN_TYPE:
		// flindat: t=<温度> x=<湿度>(Flinint が envptr で解決)
		var tv, xv *string
		for i, t := range d.Params {
			k := strings.IndexByte(t, '=')
			if k < 0 {
				// 構築(flindat)と同じ終了コードで打ち切る
				err := badAt(i, "%q を表せません", t)
				err.(*LiftError).code = EXIT_FLIN
				return err
			}
			v := t[k+1:]
			switch t[:k] {
			case "t":
				if tv != nil {
					return badAt(i, "t= が2回あります")
				}
				tv = &v
			case "x":
				if xv != nil {
					return badAt(i, "x= が2回あります")
				}
				xv = &v
			default:
				// t・x 以外の名前は flindat が読み捨てる
			}
		}
		if tv == nil {
			// 構築(flindat)と同じ終了コードで打ち切る
			err := bad("t= がありません")
			err.(*LiftError).code = EXIT_FLIN
			return err
		}
		l := &sysLifter{b: b}
		p := &InflowParams{Temperature: l.varRef(*tv, varCtxEnv)}
		if xv != nil {
			x := l.varRef(*xv, varCtxEnv)
			p.Humidity = &x
		}
		c.Inflow = p
	case RMAC_TYPE:
		p := &RoomACParams{}
		fields := map[string]**float64{"Qh": &p.Qh, "Qhmax": &p.Qhmax, "Qc": &p.Qc, "Qcmax": &p.Qcmax, "COPc": &p.COPc, "COPh": &p.COPh}
		if err := liftKeyValues(d.Params, fields, &p.Extra, true); err != nil {
			return badAt(tokErrorAt(err), "%v", err)
		}
		c.RoomAC = p
	case RMACD_TYPE:
		p := &RoomACDetailParams{}
		fields := map[string]**float64{"Qc": &p.Qc, "Qcmax": &p.Qcmax, "Qcmin": &p.Qcmin, "Ec": &p.Ec, "Ecmax": &p.Ecmax,
			"Ecmin": &p.Ecmin, "Qh": &p.Qh, "Qhmax": &p.Qhmax, "Qhmin": &p.Qhmin, "Eh": &p.Eh, "Ehmax": &p.Ehmax,
			"Ehmin": &p.Ehmin, "Gi": &p.Gi, "Go": &p.Go}
		if err := liftKeyValues(d.Params, fields, &p.Extra, false); err != nil {
			return badAt(tokErrorAt(err), "%v", err)
		}
		c.RoomACDetail = p
	default:
		return bad("種類 %q の -V/-S は表せません", d.Type)
	}
	return nil
}

// liftKeyValues は `<キー>=<数値>` の並びを読む。既知のキー以外の語は extra に入れる
// (rmacdat・rmacddat は警告を出して読み飛ばす)。rmac は rmacdat(未知のキーは `=` を含むと
// キーだけ、含まないと語を警告)か。数値として読めない値・同じキーの重複はエラー。
func liftKeyValues(toks []string, fields map[string]**float64, extra *[]string, rmac bool) error {
	for i, t := range toks {
		k := strings.IndexByte(t, '=')
		if k < 0 {
			*extra = append(*extra, t)
			continue
		}
		dst, ok := fields[t[:k]]
		if !ok {
			*extra = append(*extra, t)
			continue
		}
		if *dst != nil {
			return tokErrorf(i, "%s= が2回あります", t[:k])
		}
		v, err := strconv.ParseFloat(t[k+1:], 64)
		if err != nil {
			return tokErrorf(i, "%q を表せません", t)
		}
		*dst = &v
	}
	_ = rmac
	return nil
}

// parseInitialTemp は `-Tinit` のトークン列(単一の温度、または `(<T1> … <Tn>)`)を読む。
func parseInitialTemp(toks []string) (*InitialTemp, error) {
	if len(toks) == 0 {
		return nil, fmt.Errorf("値がありません")
	}
	if len(toks) == 1 && toks[0] == string(TANK_EMPTY) {
		return &InitialTemp{Empty: true}, nil
	}
	if !strings.HasPrefix(toks[0], "(") {
		if len(toks) != 1 {
			return nil, tokErrorf(0, "%q を表せません", strings.Join(toks, " "))
		}
		v, err := strconv.ParseFloat(toks[0], 64)
		if err != nil {
			return nil, tokErrorf(0, "%q を表せません", toks[0])
		}
		return &InitialTemp{Value: &v}, nil
	}
	t := &InitialTemp{Layers: []LayerTemp{}}
	closed := false
	for i, s := range toks {
		if i == 0 {
			s = s[1:]
		}
		if closed {
			return nil, tokErrorf(i, "%q を表せません", strings.Join(toks, " "))
		}
		if strings.HasSuffix(s, ")") {
			s = s[:len(s)-1]
			closed = true
		}
		if s == "" {
			continue
		}
		if strings.ContainsAny(s, "()\n") {
			return nil, tokErrorf(i, "%q を表せません", strings.Join(toks, " "))
		}
		if s[0] == TANK_EMPTY {
			if s != "E" {
				return nil, tokErrorf(i, "%q を表せません", s)
			}
			t.Layers = append(t.Layers, LayerTemp{Empty: true})
			continue
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, tokErrorf(i, "%q を表せません", s)
		}
		t.Layers = append(t.Layers, LayerTemp{Temp: v})
	}
	if !closed || len(t.Layers) == 0 {
		return nil, tokErrorf(0, "%q を表せません", strings.Join(toks, " "))
	}
	return t, nil
}

func (l *sysLifter) paths(in *PathInput) {
	b := l.b
	nbr := 0
	for i := range in.Paths {
		mp := &in.Paths[i]
		p := SystemPath{Name: mp.Name, System: mp.Sys, Fluid: mp.Fluid}
		for j := range mp.Plists {
			pl := &mp.Plists[j]
			nbr++
			br := &PathBranch{ID: BranchID(fmt.Sprintf("br%d", nbr)), Name: pl.Name,
				Flow: l.flowSpec(pl.Flow), Rate: l.flowSpec(pl.Rate)}
			b.setPos(br, l.src[pl])
			for k := range pl.Elements {
				e := &pl.Elements[k]
				nd := &PathNode{Element: l.elementRef(e.Name), Port: e.Ident}
				b.setPos(nd, l.src[e])
				if e.BatchSchedule != nil {
					if id, ok := b.switchByName(*e.BatchSchedule); ok {
						nd.BatchSchedule = id
					} else {
						nd.BatchSchedule = SwitchID(UnresolvedRef(*e.BatchSchedule))
					}
				}
				if e.Label != nil {
					s := *e.Label
					nd.Label = &s
				}
				br.Nodes = append(br.Nodes, nd)
			}
			p.Branches = append(p.Branches, br)
		}
		id := addAt(b, &b.SystemPaths, p, l.src[mp])
		pp := b.SystemPaths.Get(id)
		pp.text = newTextDef(*mp, b.refs().pathDef(pp))
	}
}

func (l *sysLifter) flowSpec(f *PathFlowSpec) *FlowSpec {
	if f == nil {
		return nil
	}
	switch f.Kind {
	case PathFlowValue:
		v := f.Value
		return &FlowSpec{Value: &v}
	case PathFlowName:
		if f.Name == "" {
			return &FlowSpec{Ref: &VarRef{}} // Validate が required にする
		}
		v := l.varRef(f.Name, varCtxSchEnv)
		return &FlowSpec{Ref: &v}
	}
	return &FlowSpec{}
}

// varRefPtrSchEnv は設定値スケジュール → envptr の順に引く名前(温調弁の -init・-Tout)を VarRef にする
// (空なら nil)。
func (b *Building) varRefPtrSchEnv(name string) *VarRef {
	if name == "" {
		return nil
	}
	v := b.resolveVar(name, varCtxSchEnv)
	return &v
}

// branchByPlistName は末端経路名(name= か既定の Path<N>)の末端経路(最初のもの)。
func (l *sysLifter) branchByPlistName(name string) BranchID {
	n := 0
	for _, p := range l.b.SystemPaths.items {
		for _, br := range p.Branches {
			pn := br.Name
			if pn == "" {
				pn = fmt.Sprintf("Path%d", n)
			}
			n++
			if pn == name {
				return br.ID
			}
		}
	}
	return BranchID(UnresolvedRef(name))
}

func (l *sysLifter) resolveComponentRefs() {
	for _, f := range l.pending {
		f()
	}
	l.pending = nil
}

func (l *sysLifter) controls(in *ContlInput) {
	for i := range in.Controls {
		d := &in.Controls[i]
		line := l.src[d]
		l.errLine = line
		c := Control{}
		if d.If != nil {
			x := l.cond(d.If)
			c.If = &x
		}
		for i := range d.And {
			c.And = append(c.And, l.cond(&d.And[i]))
		}
		if d.Or != nil {
			x := l.cond(d.Or)
			c.Or = &x
		}
		for _, s := range d.Sets {
			st := Setting{}
			ctx := varCtxCtl
			if s.Load != nil {
				ctx = varCtxLoad
				lm := &LoadMode{}
				if s.Load.Switch != nil {
					sw := *s.Load.Switch
					if sw == "H" || sw == "C" {
						lm.Mode = sw
					} else if id, ok := l.b.switchByName(sw); ok {
						lm.Switch = id
					} else {
						lm.Switch = SwitchID(UnresolvedRef(sw))
					}
				}
				st.Load = lm
				if s.LoadComp != "" {
					st.LoadElement = l.lastElementRef(s.LoadComp)
				}
			} else if s.LoadComp != "" {
				// -e は LOAD が無いと使われない(テキストでは書けない形)
				l.fail("CONTL", "-e %s に LOAD がありません", s.LoadComp)
			}
			st.Left = l.varRef(s.Lft, ctx)
			st.Right = l.rgt(s.Rgt)
			c.Settings = append(c.Settings, st)
		}
		if v := d.Valv; v != nil {
			vs := &ValveSetting{Valve: l.elementRef(v.Name)}
			vs.Init = l.b.varRefPtrSchEnv(v.Init)
			vs.Tout = l.b.varRefPtrSchEnv(v.Tout)
			c.Valve = vs
		}
		id := addAt(l.b, &l.b.Controls, c, line)
		cc := l.b.Controls.Get(id)
		cc.text = newTextDef(*d, l.b.refs().controlDef(cc))
	}
}

// lastElementRef は名前で最後に一致する要素(contlLoadComp は最後の一致を使う)。
func (l *sysLifter) lastElementRef(name string) ElementID {
	var id ElementID
	for _, e := range l.b.elements() {
		if e.name == name {
			id = e.id
		}
	}
	if id == "" {
		return ElementID(UnresolvedRef(name))
	}
	return id
}

func (l *sysLifter) cond(c *ContlCond) Condition { return l.b.liftCondition(c) }

// liftCondition は条件式(制御・カーテン。buildContlCond)を Condition にする。
func (b *Building) liftCondition(c *ContlCond) Condition {
	if c.isEmpty() {
		return Condition{}
	}
	out := Condition{Left: b.resolveVar(c.Lft1, varCtxCtl), Op: c.Op, Right: b.liftRgt(c.Rgt)}
	if c.Lft2 != nil {
		v := b.resolveVar(*c.Lft2, varCtxCtl)
		out.Left2 = &v
	}
	return out
}

// rgt は条件式・設定式の右辺(ctlrgtptr: 数値・ON/OFF/COOL/HEAT・'<文字>' は値、それ以外は名前)。
func (l *sysLifter) rgt(s string) VarRef { return l.b.liftRgt(s) }

func (b *Building) liftRgt(s string) VarRef {
	if isRgtLiteral(s) {
		return VarRef{Expr: s}
	}
	return b.resolveVar(s, varCtxCtl)
}

// isRgtLiteral は右辺が名前ではなく値として読まれるか(ctlrgtptr)。
func isRgtLiteral(s string) bool {
	switch s {
	case "", "ON", "OFF", "COOL", "HEAT":
		return true
	}
	return isstrdigit(s) || (strings.HasPrefix(s, "'") && len(s) > 2)
}

// 名前の解決の文脈。
type varCtx int

const (
	varCtxCtl  varCtx = iota // ctlvptr(制御式。スケジュール・経路・外表面も)
	varCtxEnv                // envptr(数値・気象変数・VCFILE・要素。-env・流入境界条件)
	varCtxLoad               // loadptr(LOAD の左辺。要素だけ)
	// varCtxSchEnv は設定値スケジュール → envptr(経路の流量・流量比率、温調弁の -init・-Tout。
	// resolvePathFlow・Valvinit)。
	varCtxSchEnv
)

// varRef は名前 s を VarRef にする(文脈 ctx の探索順。ctlvptr / envptr / loadptr)。
func (l *sysLifter) varRef(s string, ctx varCtx) VarRef {
	return l.b.resolveVar(s, ctx)
}

// resolveVar は名前 s を VarRef にする。解決できなければ Element に未解決の参照を入れる。
func (b *Building) resolveVar(s string, ctx varCtx) VarRef {
	if ctx == varCtxCtl || ctx == varCtxSchEnv {
		if id, ok := b.scheduleByName(s); ok {
			return VarRef{Schedule: id}
		}
	}
	if ctx == varCtxCtl {
		if id, ok := b.switchByName(s); ok {
			return VarRef{Switch: id}
		}
	}
	if (ctx == varCtxEnv || ctx == varCtxSchEnv) && isStrDigit(s) {
		return VarRef{Expr: s}
	}
	if ctx == varCtxSchEnv {
		ctx = varCtxEnv // 以降は envptr と同じ
	}
	head, rest, _ := splitVarName(s)
	if s == "" {
		return VarRef{Element: ElementID(UnresolvedRef(""))}
	}
	if ctx != varCtxLoad {
		if isWeatherVar(head) {
			return VarRef{Expr: s}
		}
	}
	if ctx != varCtxLoad && (rest == "Idre" || rest == "Idf" || rest == "Iw") {
		if id, ok := b.ExteriorSurfaces.IDByName(head); ok {
			return VarRef{Exterior: id, Var: rest}
		}
	}
	if ctx == varCtxCtl {
		if p, ok := b.SystemPaths.IDByName(head); ok {
			return VarRef{Path: p, Var: rest}
		}
		for _, p := range b.SystemPaths.items {
			for _, br := range p.Branches {
				if n, ok := b.branchLabelName(br); ok && n == head && br.ID != "" {
					return VarRef{Branch: br.ID, Var: rest}
				}
			}
		}
	}
	if ctx != varCtxLoad && b.isVcfileName(head) {
		return VarRef{Expr: s}
	}
	if id, ok := b.elementIDByName(head); ok {
		return VarRef{Element: id, Var: rest}
	}
	return VarRef{Element: ElementID(UnresolvedRef(head)), Var: rest}
}

// isVcfileName は Raw の VCFILE に名前 name の定義があるか。
func (b *Building) isVcfileName(name string) bool {
	for _, r := range b.Raw {
		if v := r.Section.Vcfile; v != nil {
			for _, d := range v.Vcfiles {
				if d.Name == name {
					return true
				}
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 補助
// ---------------------------------------------------------------------------

func clonePVCatDef(d PVCatDef) PVCatDef {
	out := d
	out.PVcap, out.Area, out.KHD, out.KPD, out.KPM = cloneF(d.PVcap), cloneF(d.Area), cloneF(d.KHD), cloneF(d.KPD), cloneF(d.KPM)
	out.KPA, out.EffInv, out.Apmax = cloneF(d.KPA), cloneF(d.EffInv), cloneF(d.Apmax)
	return out
}

func cloneRefaRating(r *RefaRating) *RefaRating {
	if r == nil {
		return nil
	}
	return &RefaRating{Qo: cloneF(r.Qo), Go: cloneF(r.Go), Two: cloneF(r.Two), Eo: cloneF(r.Eo), Qex: cloneF(r.Qex),
		Gex: cloneF(r.Gex), Tex: cloneF(r.Tex), Eex: cloneF(r.Eex), Wo: cloneF(r.Wo)}
}

func clonePumpCatDef(d PumpCatDef) PumpCatDef {
	out := d
	out.Go, out.Wo, out.Qef = cloneF(d.Go), cloneF(d.Wo), cloneF(d.Qef)
	if d.Solar != nil {
		out.Solar = &SolarPumpCoeff{A0: cloneF(d.Solar.A0), A1: cloneF(d.Solar.A1), A2: cloneF(d.Solar.A2), Ic: cloneF(d.Solar.Ic)}
	}
	return out
}

// 単位の換算(デシカント槽)。lift の式。lower は unitInverse で逆を求める。
func cmToM(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p / 100.0
	return &v
}

func gToKg(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p / 1000.0
	return &v
}

func gcm3ToKgm3(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p * 1000.0
	return &v
}

// ---------------------------------------------------------------------------
// lift のエラーの位置
// ---------------------------------------------------------------------------

// tokError は語の並びの at 番目の語を表せないエラー(lift の *LiftError の位置に使う。
// Error() は文言だけ)。
type tokError struct {
	at  int
	msg string
}

func (e *tokError) Error() string { return e.msg }

func tokErrorf(at int, format string, a ...any) error {
	return &tokError{at: at, msg: fmt.Sprintf(format, a...)}
}

// tokErrorAt は err が指す語の添字(tokError でなければ -1)。
func tokErrorAt(err error) int {
	var te *tokError
	if errors.As(err, &te) {
		return te.at
	}
	return -1
}

// tokenPos は err が指す語 toks[i] の元の行(parse が &toks[i] に記録したもの)。分からなければ fallback。
func tokenPos(src posTable, toks []string, err error, fallback int) int {
	if i := tokErrorAt(err); i >= 0 && i < len(toks) {
		if l := src[&toks[i]]; l > 0 {
			return l
		}
	}
	return fallback
}
