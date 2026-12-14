package eeslism

import (
	"fmt"
	"strconv"
	"strings"
)

/*
building_system_format.go (EQPCAT/SYSCMP/SYSPTH/CONTL の InputDocument → 入力テキスト)

parseEqcat・parseCompo・parsePath・parseContl の逆。書いたテキストをパースすると同じ DTO に戻る
(TestBuilding_FormatSystemRoundTrip)。テキストに書けない名前(空白・`;`・`*` を含む等)・
パーサが別の意味に読む書き方(SYSCMP で `-`・`=` を含む名前等)はエラー。
*/

// sysTok は名前・値を1語として書けるか検査する。
type sysFormatter struct {
	t   *textWriter
	err error
}

func (f *sysFormatter) fail(format string, a ...any) {
	if f.err == nil {
		f.err = fmt.Errorf("eeslism: Format: "+format, a...)
	}
}

// word は s を1語として返す(書けなければエラーを記録)。
func (f *sysFormatter) word(what, s string) string {
	if s == "" || strings.ContainsAny(s, " \t\n\r;!") || s[0] == '*' {
		f.fail("%s %q は入力に書けません", what, s)
	}
	return s
}

func ff(p *float64) string { return strconv.FormatFloat(*p, 'g', -1, 64) }

func (f *sysFormatter) kv(toks []string, key string, p *float64) []string {
	if p != nil {
		toks = append(toks, key+"="+ff(p))
	}
	return toks
}

func formatEqcat(t *textWriter, in *EqcatInput) error {
	f := &sysFormatter{t: t}
	t.raw("EQPCAT\n")
	if in == nil {
		in = &EqcatInput{}
	}
	if len(in.Compressors) > 0 || len(in.PumpFanCurves) > 0 {
		f.fail("EQPCAT の Compressors・PumpFanCurves はテキストに書けません(reflist.efl・pumpfanlst.efl に置いてください)")
	}
	line := func(kind, name string, toks []string) {
		t.line(append(append([]string{kind, f.word("カタログ名", name)}, toks...), ";")...)
	}
	for _, d := range in.Coils {
		var k []string
		k = f.kv(k, "et", d.Et)
		k = f.kv(k, "eh", d.Eh)
		k = f.kv(k, "KA", d.KA)
		line(string(HCCOIL_TYPE), d.Name, k)
	}
	for _, d := range in.Boilers {
		var k []string
		if d.UnlimitedCapacity {
			k = append(k, "-U")
		}
		if d.PartLoad != "" {
			k = append(k, "p="+f.word("p=", d.PartLoad))
		}
		if d.Energy != "" {
			k = append(k, "en="+f.word("en=", d.Energy))
		}
		if d.BelowMin != "" {
			k = append(k, "blwQmin="+d.BelowMin)
		}
		if d.Rating != "" {
			k = append(k, "Qo="+f.word("Qo=", d.Rating))
		}
		k = f.kv(k, "Qmin", d.Qmin)
		k = f.kv(k, "eff", d.Efficiency)
		k = f.kv(k, "Ph", d.PumpPower)
		line(string(BOILER_TYPE), d.Name, k)
	}
	for _, d := range in.Collectors {
		var k []string
		k = f.kv(k, "b0", d.B0)
		k = f.kv(k, "b1", d.B1)
		k = f.kv(k, "Fd", d.Fd)
		k = f.kv(k, "Ac", d.Ac)
		k = f.kv(k, "Ag", d.Ag)
		kind := d.Kind
		if kind == "" {
			kind = string(COLLECTOR_TYPE)
		}
		line(kind, d.Name, k)
	}
	for _, d := range in.PVs {
		var k []string
		k = f.kv(k, "PVcap", d.PVcap)
		k = f.kv(k, "Area", d.Area)
		k = f.kv(k, "KHD", d.KHD)
		k = f.kv(k, "KPD", d.KPD)
		k = f.kv(k, "KPM", d.KPM)
		k = f.kv(k, "KPA", d.KPA)
		k = f.kv(k, "EffInv", d.EffInv)
		k = f.kv(k, "apmax", d.Apmax)
		if d.InstallType != "" {
			k = append(k, "InstallType="+f.word("InstallType=", d.InstallType))
		}
		line(PV_TYPE, d.Name, k)
	}
	for _, d := range in.Refrigerators {
		var k []string
		if d.HeatSource != "" {
			k = append(k, "a="+f.word("a=", d.HeatSource))
		}
		if d.UnlimitedCapacity {
			k = append(k, "-U")
		}
		if d.Compressor != "" {
			k = append(k, "c="+f.word("c=", d.Compressor))
		}
		if d.PartLoad != "" {
			k = append(k, "p="+f.word("p=", d.PartLoad))
		}
		// 定格値は直前の m= のモードに入る。同じモードが複数あれば最後のものに書く
		lastOf := map[string]int{}
		for i, m := range d.Modes {
			lastOf[m] = i
		}
		for i, m := range d.Modes {
			k = append(k, "m="+f.word("m=", m))
			var r *RefaRating
			switch {
			case m == "C" && lastOf[m] == i:
				r = d.Cool
			case m == "H" && lastOf[m] == i:
				r = d.Heat
			}
			if r != nil {
				k = f.kv(k, "Qo", r.Qo)
				k = f.kv(k, "Go", r.Go)
				k = f.kv(k, "Two", r.Two)
				k = f.kv(k, "eo", r.Eo)
				k = f.kv(k, "Qex", r.Qex)
				k = f.kv(k, "Gex", r.Gex)
				k = f.kv(k, "Tex", r.Tex)
				k = f.kv(k, "eex", r.Eex)
				k = f.kv(k, "W", r.Wo)
			}
		}
		if (d.Cool != nil && !containsStr(d.Modes, "C")) || (d.Heat != nil && !containsStr(d.Modes, "H")) {
			f.fail("REFA %s: 定格値のモードが Modes にありません", d.Name)
		}
		k = f.kv(k, "Ph", d.PumpPower)
		line(string(REFACOMP_TYPE), d.Name, k)
	}
	for _, d := range in.Pipes {
		kind := d.Kind
		if kind == "" {
			kind = string(PIPEDUCT_TYPE)
		}
		line(kind, d.Name, f.kv(nil, "Ko", d.Ko))
	}
	for _, d := range in.Tanks {
		var k []string
		k = f.kv(k, "Vol", d.Vol)
		k = f.kv(k, "KAside", d.KAside)
		k = f.kv(k, "KAtop", d.KAtop)
		k = f.kv(k, "KAbtm", d.KAbtm)
		if d.Spec != nil {
			k = append(k, "-S")
			for _, s := range d.Spec {
				k = append(k, f.word("STANK -S", s))
			}
			k = append(k, "*")
		}
		// Stankdata は語ごとに gxr を消すので最後に書く
		k = f.kv(k, "gxr", d.Gxr)
		line(string(STANK_TYPE), d.Name, k)
	}
	for _, d := range in.HeatExchangers {
		var k []string
		k = f.kv(k, "eff", d.Eff)
		k = f.kv(k, "KA", d.KA)
		line(string(HEXCHANGR_TYPE), d.Name, k)
	}
	for _, d := range in.Pumps {
		var k []string
		if d.Type != "" {
			k = append(k, "type="+f.word("type=", d.Type))
		}
		if d.Type == "P" {
			if d.Go != nil || d.Wo != nil {
				f.fail("PUMP %s: type=P では Go・Wo は書けません", d.Name)
			}
			if s := d.Solar; s != nil {
				k = f.kv(k, "a0", s.A0)
				k = f.kv(k, "a1", s.A1)
				k = f.kv(k, "a2", s.A2)
				k = f.kv(k, "Ic", s.Ic)
			}
		} else {
			if d.Solar != nil {
				f.fail("PUMP %s: Solar は type=P のときだけ書けます", d.Name)
			}
			k = f.kv(k, "Go", d.Go)
			k = f.kv(k, "Wo", d.Wo)
		}
		k = f.kv(k, "qef", d.Qef)
		kind := d.Kind
		if kind == "" {
			kind = string(PUMP_TYPE)
		}
		line(kind, d.Name, k)
	}
	for _, d := range in.Vavs {
		var k []string
		k = f.kv(k, "Gmax", d.Gmax)
		k = f.kv(k, "Gmin", d.Gmin)
		k = f.kv(k, "dTset", d.DTset)
		kind := d.Kind
		if kind == "" {
			kind = string(VAV_TYPE)
		}
		line(kind, d.Name, k)
	}
	for _, d := range in.OMVavs {
		var k []string
		k = f.kv(k, "Gmax", d.Gmax)
		k = f.kv(k, "Gmin", d.Gmin)
		line(string(OMVAV_TYPE), d.Name, k)
	}
	for _, d := range in.StorageHeaters {
		var k []string
		k = f.kv(k, "Q", d.Q)
		k = f.kv(k, "Hcap", d.Hcap)
		k = f.kv(k, "KA", d.KA)
		k = f.kv(k, "eff", d.Eff)
		if d.PCMName != "" {
			k = append(k, "PCM="+f.word("PCM=", d.PCMName))
		}
		line(string(STHEAT_TYPE), d.Name, k)
	}
	for _, d := range in.TotalHeatExchangers {
		var k []string
		k = f.kv(k, "et", d.Et)
		k = f.kv(k, "eh", d.Eh)
		line(string(THEX_TYPE), d.Name, k)
	}
	for _, d := range in.Desiccants {
		var k []string
		k = f.kv(k, "Uad", d.Uad)
		k = f.kv(k, "A", d.A)
		k = f.kv(k, "ms", d.Ms)
		k = f.kv(k, "r", d.R)
		k = f.kv(k, "rows", d.Rows)
		line(string(DESI_TYPE), d.Name, k)
	}
	for _, d := range in.EvapCoolers {
		var k []string
		if d.N != nil {
			k = append(k, "N="+strconv.Itoa(*d.N))
		}
		if d.Nlayer != nil {
			k = append(k, "Nlayer="+strconv.Itoa(*d.Nlayer))
		}
		k = f.kv(k, "Awet", d.Awet)
		k = f.kv(k, "Adry", d.Adry)
		k = f.kv(k, "hwet", d.Hwet)
		k = f.kv(k, "hdry", d.Hdry)
		line(string(EVAC_TYPE), d.Name, k)
	}
	t.raw("*\n")
	return f.err
}

func containsStr(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

// compWord は SYSCMP の値の語(parseCompo は `-` で始まる語をオプション、`-`・`=` を含む語を
// Ac=/PVcap=/Area= として読むので、それらは書けない)。
func (f *sysFormatter) compWord(what, s string) string {
	f.word(what, s)
	if strings.HasPrefix(s, "-") || strings.ContainsAny(s, "-=") || strings.HasPrefix(s, "(") {
		f.fail("SYSCMP の %s %q は入力に書けません(`-`・`=` を含む語はパーサが別の意味に読みます)", what, s)
	}
	return s
}

func formatCompnt(t *textWriter, in *CompntInput) error {
	f := &sysFormatter{t: t}
	t.raw("SYSCMP\n")
	if in == nil {
		in = &CompntInput{}
	}
	for _, d := range in.Components {
		var k []string
		if d.PairName != "" {
			k = append(k, "("+f.compWord("要素名", d.Name), f.compWord("要素名", d.PairName)+")")
		} else {
			if d.Name == "*" || strings.HasPrefix(d.Name, "(") {
				f.fail("SYSCMP の要素名 %q は入力に書けません", d.Name)
			}
			k = append(k, f.word("要素名", d.Name))
		}
		opt := func(o, v string) {
			if v != "" {
				k = append(k, o, f.compWord(o, v))
			}
		}
		opt("-c", d.Catalog)
		opt("-type", d.Type)
		if d.Nin != nil {
			k = append(k, "-Nin", strconv.Itoa(*d.Nin))
		}
		if d.Nout != nil {
			k = append(k, "-Nout", strconv.Itoa(*d.Nout))
		}
		if d.InPorts != nil {
			k = append(k, "-in")
			for _, p := range d.InPorts {
				k = append(k, f.compWord("-in", p))
			}
		}
		if d.OutPorts != nil {
			k = append(k, "-out")
			for _, p := range d.OutPorts {
				k = append(k, f.compWord("-out", p))
			}
		}
		if d.Length != nil {
			k = append(k, "-L", f.compWord("-L", ff(d.Length)))
		}
		opt("-env", d.Env)
		switch {
		case d.RoomHeatEff != nil:
			k = append(k, "-roomheff", f.compWord("-roomheff", d.Room), ff(d.RoomHeatEff))
		default:
			opt("-room", d.Room)
		}
		opt("-exs", d.Exs)
		if d.Params != nil {
			if len(d.Params) == 0 {
				f.fail("SYSCMP %s: 空の -V は書けません", d.Name)
			}
			k = append(k, "-V")
			for _, p := range d.Params {
				if p == "*" {
					f.fail("SYSCMP %s: -V に `*` は書けません", d.Name)
				}
				k = append(k, f.word("-V", p))
			}
			k = append(k, "*")
		}
		if d.TInit != nil {
			k = append(k, "-Tinit")
			for i, p := range d.TInit {
				if i > 0 && i < len(d.TInit)-1 && strings.Contains(p, ")") {
					f.fail("SYSCMP %s: -Tinit %v は入力に書けません", d.Name, d.TInit)
				}
				k = append(k, f.word("-Tinit", p))
			}
		}
		opt("-hcc", d.HccName)
		opt("-pfloor", d.PanelName)
		if d.Wet {
			k = append(k, "-wet")
			if d.WetRHout != nil {
				k = append(k, f.compWord("-wet", ff(d.WetRHout)))
			}
		} else if d.WetRHout != nil {
			f.fail("SYSCMP %s: -wet の無い出口相対湿度は書けません", d.Name)
		}
		opt("-control", d.Control)
		opt("-monitor", d.Monitor)
		if d.PCMWeight != nil {
			k = append(k, "-PCMweight", f.compWord("-PCMweight", ff(d.PCMWeight)))
		}
		if d.Ac != nil {
			k = append(k, "Ac="+ff(d.Ac))
		}
		if d.PVcap != nil {
			k = append(k, "PVcap="+ff(d.PVcap))
		}
		if d.Area != nil {
			k = append(k, "Area="+ff(d.Area))
		}
		t.line(append(k, ";")...)
	}
	t.raw("*\n")
	return f.err
}

func formatPath(t *textWriter, in *PathInput) error {
	f := &sysFormatter{t: t}
	t.raw("SYSPTH\n")
	if in == nil {
		in = &PathInput{}
	}
	for _, mp := range in.Paths {
		if mp.Name == "*" || mp.Name == ">" {
			f.fail("SYSPTH の経路名 %q は書けません", mp.Name)
		}
		k := []string{f.word("経路名", mp.Name)}
		if mp.Sys != "" {
			k = append(k, "-sys", f.word("-sys", mp.Sys))
		}
		if mp.Fluid != "" {
			k = append(k, "-f", f.word("-f", mp.Fluid))
		}
		t.line(k...)
		for _, pl := range mp.Plists {
			k := []string{">"}
			if pl.Name != "" {
				k = append(k, "name="+f.word("name=", pl.Name))
			}
			flow := func(open, close string, s *PathFlowSpec) {
				if s == nil {
					return
				}
				switch s.Kind {
				case PathFlowValue:
					k = append(k, open+strconv.FormatFloat(s.Value, 'g', -1, 64)+close)
				case PathFlowName:
					if s.Name == "" || strings.ContainsAny(s.Name, ")]") {
						f.fail("SYSPTH の流量名 %q は書けません", s.Name)
					}
					if _, ok := scanFloatPrefix(s.Name); ok {
						f.fail("SYSPTH の流量名 %q は数値として読まれます", s.Name)
					}
					k = append(k, open+f.word("流量名", s.Name)+close)
				default:
					f.fail("SYSPTH の流量が空です")
				}
			}
			flow("(", ")", pl.Flow)
			flow("[", "]", pl.Rate)
			for _, e := range pl.Elements {
				if e.Name == "" || e.Name == ">" || strings.ContainsAny(e.Name, "/:[") ||
					e.Name[0] == '(' || e.Name[0] == '[' || strings.HasPrefix(e.Name, "name=") {
					f.fail("SYSPTH の要素名 %q は書けません", e.Name)
				}
				s := e.Name
				switch {
				case e.Label != nil:
					if e.Ident != "" {
						f.fail("SYSPTH %s: 経路識別子とラベルの両方は書けません", e.Name)
					}
					if strings.ContainsAny(*e.Label, "/") {
						f.fail("SYSPTH のラベル %q は書けません", *e.Label)
					}
					s += ":" + *e.Label
				case e.Ident != "":
					s += "[" + e.Ident + "]"
				}
				if e.BatchSchedule != nil {
					s += "/" + *e.BatchSchedule
				}
				k = append(k, f.word("要素", s))
			}
			t.line(append(k, ">")...)
		}
		t.line(";")
	}
	t.raw("*\n")
	return f.err
}

func formatContl(t *textWriter, in *ContlInput) error {
	f := &sysFormatter{t: t}
	t.raw("CONTL\n")
	if in == nil {
		in = &ContlInput{}
	}
	cond := func(c *ContlCond) string {
		if c.Lft1 == "" || c.Op == "" || c.Rgt == "" || strings.Contains(c.Lft1, "-") ||
			(c.Lft2 != nil && (*c.Lft2 == "" || strings.Contains(*c.Lft2, "-"))) {
			f.fail("CONTL の条件式 %q は書けません", contlCondString(c))
		}
		f.word("条件式", c.Lft1)
		// `!=` は比較演算子(前処理 processLine は `!=` をコメントの始まりとみなさない)
		if c.Op != "!=" {
			f.word("条件式", c.Op)
		}
		f.word("条件式", c.Rgt)
		if strings.ContainsAny(c.Lft1+c.Op+c.Rgt, "()") {
			f.fail("CONTL の条件式 %q は書けません", contlCondString(c))
		}
		return "(" + contlCondString(c) + ")"
	}
	for _, d := range in.Controls {
		var k []string
		if d.If != nil {
			k = append(k, "if", cond(d.If))
		}
		for i := range d.And {
			k = append(k, "AND", cond(&d.And[i]))
		}
		if d.Or != nil {
			k = append(k, "OR", cond(d.Or))
		}
		for _, s := range d.Sets {
			if s.Load != nil {
				if s.Load.Switch != nil {
					k = append(k, "LOAD:"+f.word("LOAD:", *s.Load.Switch))
				} else {
					k = append(k, "LOAD")
				}
				if s.LoadComp != "" {
					k = append(k, "-e", f.word("-e", s.LoadComp))
				}
			} else if s.LoadComp != "" {
				f.fail("CONTL: -e %s に LOAD がありません", s.LoadComp)
			}
			if s.Lft == "" || strings.Contains(s.Lft, "=") || s.Lft == "if" || s.Lft == "AND" || s.Lft == "OR" {
				f.fail("CONTL の設定式の左辺 %q は書けません", s.Lft)
			}
			k = append(k, f.word("設定式", s.Lft+"="+s.Rgt))
		}
		if v := d.Valv; v != nil {
			k = append(k, "TVALV", f.word("TVALV", v.Name))
			if v.Init != "" {
				k = append(k, "-init", f.word("-init", v.Init))
			}
			if v.Tout != "" {
				k = append(k, "-Tout", f.word("-Tout", v.Tout))
			}
		}
		if len(k) == 0 {
			f.fail("CONTL: 空の制御は書けません")
			continue
		}
		t.line(append(k, ";")...)
	}
	t.raw("*\n")
	return f.err
}
