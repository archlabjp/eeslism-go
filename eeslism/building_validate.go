package eeslism

import (
	"fmt"
	"math"
	"strings"
)

// ValidationError は Building の検査で見つかった問題1つ。
type ValidationError struct {
	// Path は問題の場所。例: "rooms[居間].surfaces[2].windows[0].window"。
	// 名前のある要素は名前、無い要素は添字で表す。
	Path string `json:"path"`
	// Code は問題の種類。
	//   "required"       必須の項目が無い
	//   "range"          値が範囲外
	//   "dangling-ref"   参照先が無い(未定義の名前 "?名前" を含む)
	//   "kind-mismatch"  参照先の種類が合わない(部位と壁体の部位、年間スケジュールの日など)
	//   "duplicate"      名前の重複(lower で名前に戻すと別の要素を指してしまう)
	//   "ambiguous-ref"  参照が名前に戻すと別の要素に解決される
	//   "order"          並び順の制約違反(方位の相対指定は前の外表面だけを参照できる等)
	//   "unsupported"    C 版の入力書式で表せない組み合わせ
	//   "invalid"        その他の不整合
	Code string `json:"code"`
	// Msg は説明。
	Msg string `json:"msg"`
	// Pos は問題の要素を書いた元の入力テキストの行番号(1始まり)。0 は不明。
	// ParseBuilding で読んだ Building の要素だけが位置を持つ(Path が指す要素、無ければその親の
	// 要素の行)。JSON から作った Building・プログラムで追加した要素・テキストに対応する行の無い
	// 問題(GDAT が無い等)では 0。材料は入力テキストではなくカタログにあるので、`wbmlist=` で
	// カタログを指定した場合はその行、既定のカタログなら 0。
	Pos int `json:"pos,omitempty"`
}

// Error は "行 N: パス: 説明 (種類)" を返す(Pos が 0 なら "行 N: " を付けない)。
func (e ValidationError) Error() string {
	if e.Pos > 0 {
		return fmt.Sprintf("行 %d: %s: %s (%s)", e.Pos, e.Path, e.Msg, e.Code)
	}
	return fmt.Sprintf("%s: %s (%s)", e.Path, e.Msg, e.Code)
}

// ValidationErrors は Validate が見つけた問題の一覧。
type ValidationErrors []ValidationError

func (es ValidationErrors) Error() string {
	var sb strings.Builder
	for i, e := range es {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(e.Error())
	}
	return sb.String()
}

// Validate は Building を検査し、問題をまとめて ValidationErrors で返す(問題が無ければ nil)。
//
// 検査するのは外皮の範囲の必須項目・値の範囲・参照切れ・名前の重複・室の部位の整合など、
// テキスト経路では build・計算の途中で入力エラー(C 版の Eprint と終了)になるもののうち
// Building の段階で分かるもの。値・式の欄の名前(ValueRef.Expr・VarRef.Expr)は build と同じ探索順で
// 解決できるかを検査する(building_validate_expr.go)。Raw の中身は検査しない。
func (b *Building) Validate() error {
	v := &validator{b: b}
	v.run()
	v.schedules()
	v.exterior()
	v.materialsAndWalls()
	v.windowsSunbreaksPCMs()
	v.rooms()
	v.system()
	v.geometry() // 日影計算の幾何(building_geometry_validate.go)
	v.refs()
	if len(v.errs) == 0 {
		return nil
	}
	b.fillPos(v.errs) // 元の入力テキストの行番号(ParseBuilding で読んだ要素だけ)
	return v.errs
}

type validator struct {
	b    *Building
	errs ValidationErrors
}

func (v *validator) add(path, code, format string, a ...any) {
	v.errs = append(v.errs, ValidationError{Path: path, Code: code, Msg: fmt.Sprintf(format, a...)})
}

// monthDays は各月の日数(EESLISM は閏年を扱わないが 2/29 は書けるので 29 とする)。
var monthDays = [13]int{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func (v *validator) date(path string, m, d int) {
	if m < 1 || m > 12 || d < 1 || d > monthDays[m] {
		v.add(path, "range", "月日 %d/%d が不正です", m, d)
	}
}

func (v *validator) run() {
	r := v.b.Run
	if r == nil {
		v.add("run", "required", "計算条件(GDAT)がありません")
		return
	}
	if r.Files.Weather == "" {
		hasVcfile := false
		for _, s := range v.b.Raw {
			if s.Section.Vcfile != nil {
				hasVcfile = true
			}
		}
		if !hasVcfile {
			v.add("run.files.weather", "required", "気象データファイルも VCFILE もありません")
		}
	}
	if r.Run == nil {
		v.add("run.run", "required", "計算期間(RUN)がありません")
	} else {
		s := r.Run
		if s.Periodic == nil && (s.Start == nil || s.End == nil) {
			v.add("run.run.start", "required", "計算期間の開始日・終了日がありません")
		}
		for _, d := range []struct {
			p  string
			md *MonthDay
		}{{"run.run.warmupStart", s.WarmupStart}, {"run.run.start", s.Start}, {"run.run.end", s.End}, {"run.run.periodic", s.Periodic}} {
			if d.md != nil {
				v.date(d.p, d.md.Month, d.md.Day)
			}
		}
		if s.TimeStep != nil && (*s.TimeStep < 60 || 86400%*s.TimeStep != 0) {
			v.add("run.run.timeStep", "range", "時間間隔 %d s は 60 以上で 1 日を割り切る値にしてください", *s.TimeStep)
		}
		if s.RepeatDays != nil && *s.RepeatDays < 1 {
			v.add("run.run.repeatDays", "range", "繰り返し日数 %d は 1 以上にしてください", *s.RepeatDays)
		}
		if s.MaxIterate != nil && *s.MaxIterate < 1 {
			v.add("run.run.maxIterate", "range", "最大収束回数 %d は 1 以上にしてください", *s.MaxIterate)
		}
	}
	for i, d := range r.Print.Days {
		p := fmt.Sprintf("run.print.days[%d]", i)
		v.date(p+".start", d.Start.Month, d.Start.Day)
		if d.End != nil {
			v.date(p+".end", d.End.Month, d.End.Day)
		}
	}
	if w := v.b.WeekStart; w != nil {
		v.date("weekStart", w.Month, w.Day)
		if !isDayweekName(w.Weekday) {
			v.add("weekStart.weekday", "range", "曜日名 %q が不正です(Mon〜Sun, Hol)", w.Weekday)
		}
	}
}

func isDayweekName(s string) bool {
	for _, d := range DAYweek {
		if s == d {
			return true
		}
	}
	return false
}

// names は名前の空・重複を検査する。
func (v *validator) names(coll string, n int, name func(int) string) {
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		nm := name(i)
		p := elemPath(coll, i, nm)
		if nm == "" {
			v.add(p+".name", "required", "名前がありません")
			continue
		}
		if seen[nm] {
			// 名前では前の要素と区別できないので添字で示す
			v.add(fmt.Sprintf("%s[%d].name", coll, i), "duplicate", "名前 %q が重複しています", nm)
		}
		seen[nm] = true
	}
}

func (v *validator) schedules() {
	b := v.b
	v.names("seasons", b.Seasons.Len(), func(i int) string { return b.Seasons.At(i).Name })
	v.names("weekdaySets", b.WeekdaySets.Len(), func(i int) string { return b.WeekdaySets.At(i).Name })
	// 設定値スケジュールは1日と年間が同じ名前空間(SCHDL.Sch)
	vals := append(collNames(&b.DaySchedules), collNames(&b.Schedules)...)
	v.names("schedules", len(vals), func(i int) string { return vals[i] })
	sws := append(collNames(&b.DaySwitches), collNames(&b.SwitchSchedules)...)
	v.names("switchSchedules", len(sws), func(i int) string { return sws[i] })

	for i, s := range b.Seasons.items {
		for j, p := range s.Periods {
			pp := fmt.Sprintf("%s.periods[%d]", elemPath("seasons", i, s.Name), j)
			v.date(pp+".start", p.StartMonth, p.StartDay)
			v.date(pp+".end", p.EndMonth, p.EndDay)
		}
	}
	for i, w := range b.WeekdaySets.items {
		for j, d := range w.Days {
			if !isDayweekName(d) {
				v.add(fmt.Sprintf("%s.days[%d]", elemPath("weekdaySets", i, w.Name), j), "range", "曜日名 %q が不正です", d)
			}
		}
	}
	for i, s := range b.Schedules.items {
		for j, e := range s.Entries {
			p := fmt.Sprintf("%s.entries[%d].day", elemPath("schedules", i, s.Name), j)
			if e.Day == "" {
				v.add(p, "required", "1日の設定値スケジュールがありません")
			} else if b.Schedules.Has(e.Day) {
				v.add(p, "kind-mismatch", "年間スケジュールは日のスケジュールに使えません")
			}
		}
	}
	for i, s := range b.SwitchSchedules.items {
		for j, e := range s.Entries {
			p := fmt.Sprintf("%s.entries[%d].day", elemPath("switchSchedules", i, s.Name), j)
			if e.Day == "" {
				v.add(p, "required", "1日の切替スケジュールがありません")
			} else if b.SwitchSchedules.Has(e.Day) {
				v.add(p, "kind-mismatch", "年間切替スケジュールは日の切替スケジュールに使えません")
			}
		}
	}
}

func collNames[T any, ID ~string](c *Collection[T, ID]) []string {
	out := make([]string, 0, c.Len())
	for _, p := range c.items {
		out = append(out, c.elem(p).elemName())
	}
	return out
}

func (v *validator) frac(path string, p *float64, lo, hi float64, loOpen bool) {
	if p == nil {
		return
	}
	x := *p
	if math.IsNaN(x) || x > hi || x < lo || (loOpen && x == lo) {
		if loOpen {
			v.add(path, "range", "%g は %g より大きく %g 以下にしてください", x, lo, hi)
		} else {
			v.add(path, "range", "%g は %g 以上 %g 以下にしてください", x, lo, hi)
		}
	}
}

func (v *validator) positive(path string, p *float64) {
	if p != nil && !(*p > 0 && !math.IsInf(*p, 0)) {
		v.add(path, "range", "%g は正の有限値にしてください", *p)
	}
}

func (v *validator) nonNegative(path string, p *float64) {
	if p != nil && !(*p >= 0 && !math.IsInf(*p, 0)) {
		v.add(path, "range", "%g は 0 以上の有限値にしてください", *p)
	}
}

func (v *validator) valueRef(path string, r *ValueRef) {
	if r == nil {
		return
	}
	switch {
	case r.Schedule == "" && r.Expr == "":
		v.add(path, "required", "スケジュールも内部変数名もありません")
	case r.Schedule != "" && r.Expr != "":
		v.add(path, "invalid", "スケジュールと内部変数名の両方があります")
	case r.Expr != "":
		if _, ok := v.b.scheduleByName(r.Expr); ok {
			v.add(path, "ambiguous-ref", "内部変数名 %q と同じ名前の設定値スケジュールがあります", r.Expr)
		} else {
			v.valueExpr(path, r)
		}
	}
}

func (v *validator) alo(path string, a ExteriorAlo) {
	switch a.Kind {
	case AloSpecValue:
		v.positive(path+".value", &a.Value)
	case AloSpecName:
		if a.Ref == nil {
			v.add(path+".ref", "required", "スケジュールまたは内部変数名がありません")
		} else {
			v.valueRef(path+".ref", a.Ref)
		}
	}
}

func (v *validator) exterior() {
	b := v.b
	if b.Exterior != nil {
		v.alo("exterior.alo", b.Exterior.Alo)
		g := b.Exterior.GroundReflectance
		v.frac("exterior.groundReflectance", &g, 0, 1, false)
	}
	v.names("exteriorSurfaces", b.ExteriorSurfaces.Len(), func(i int) string { return b.ExteriorSurfaces.At(i).Name })
	for i, e := range b.ExteriorSurfaces.items {
		p := elemPath("exteriorSurfaces", i, e.Name)
		if e.Azimuth.Kind == AzimuthRelative {
			if j := b.ExteriorSurfaces.IndexOf(e.Azimuth.Ref); j >= i {
				v.add(p+".azimuth.ref", "order", "方位の基準は前に並んだ外表面でなければなりません")
			}
		}
		v.frac(p+".groundReflectance", e.GroundReflectance, 0, 1, false)
		v.alo(p+".alo", e.Alo)
		v.nonNegative(p+".groundDepth", e.GroundDepth)
		v.positive(p+".soilDiffusivity", e.SoilDiffusivity)
	}
	// 外表面の無い Building に外部に面する部位があると build は入力エラー
	if b.Exterior == nil && b.ExteriorSurfaces.Len() > 0 {
		v.add("exterior", "required", "外表面があるのに外表面の既定値(EXSRF)がありません")
	}
}

func (v *validator) materialsAndWalls() {
	b := v.b
	for i, m := range b.Materials.items {
		p := elemPath("materials", i, m.Name)
		if m.Name == "" {
			v.add(p+".name", "required", "材料コードがありません")
		}
		c, h := m.Conductivity, m.VolumetricHeatCapacity
		v.positive(p+".conductivity", &c)
		v.nonNegative(p+".volumetricHeatCapacity", &h)
	}
	if b.Walls.Len() > 0 {
		if _, ok := b.Materials.IDByName("ali"); !ok {
			v.add("materials", "required", "壁体の室内側に使う材料 \"ali\"(内表面熱伝達率)がありません")
		}
	}
	for i, w := range b.Walls.items {
		p := elemPath("walls", i, w.Name)
		if w.Kind != "" && !strings.ContainsRune("ERFicf", rune(w.Kind[0])) || len(w.Kind) > 1 {
			v.add(p+".kind", "range", "部位 %q が不正です(E R F i c f)", w.Kind)
		}
		if w.Name == "" && w.Kind == "" {
			v.add(p+".name", "required", "名前も部位もありません(参照できません)")
		}
		for j, w2 := range b.Walls.items[:i] {
			if w.Name != "" && w2.Name == w.Name && wallKindMatches(w2.Kind, w.Kind) {
				v.add(p+".name", "duplicate", "壁体 %q(部位 %q)が walls[%d] と重複しています", w.Name, w.Kind, j)
				break
			}
		}
		v.frac(p+".ei", w.Ei, 0, 1, true)
		v.frac(p+".eo", w.Eo, 0, 1, true)
		v.frac(p+".as", w.As, 0, 1, false)
		v.nonNegative(p+".gapThickness", w.GapThickness)
		v.nonNegative(p+".airLayerThickness", w.AirLayerThickness)

		// 層: 材料層が1つ以上、発熱面の目印は材料層に挟まれていること(Wallfdc)、節点数
		nodes, nmat, firstMat, lastMat, panel := 0, 0, -1, -1, -1
		for j, l := range w.Layers {
			lp := fmt.Sprintf("%s.layers[%d]", p, j)
			if l.Panel {
				panel = j
				v.frac(lp+".panelEfficiency", l.PanelEfficiency, 0, 1, true)
				continue
			}
			if l.Material == "" {
				v.add(lp+".material", "required", "材料がありません")
			} else if m := b.Materials.Get(l.Material); m != nil {
				if first := b.Materials.ByName(m.Name); first != m {
					v.add(lp+".material", "ambiguous-ref", "材料コード %q は先に並んだ別の材料に解決されます", m.Name)
				}
			}
			if l.Material != "" {
				code := lowerMaterialCode(b, l.Material)
				if l.Thickness == nil && (code == "ali" || code == "alo") {
					continue // build が読み飛ばす(層にならない)
				}
			}
			nmat++
			if firstMat < 0 {
				firstMat = j
			}
			lastMat = j
			nd := 0
			if l.Thickness != nil {
				t := *l.Thickness
				// 厚さ 0 は厚さ無し(材料の値を熱コンダクタンスとして使う)と同じ扱い(Walli)
				if !(t >= 0) || math.IsInf(t, 0) {
					v.add(lp+".thickness", "range", "厚さ %g m は 0 以上の有限値にしてください", t)
					continue
				}
				if l.Divisions != nil {
					if *l.Divisions < 1 {
						v.add(lp+".divisions", "range", "分割数 %d は 1 以上にしてください", *l.Divisions)
						continue
					}
					nd = *l.Divisions - 1
				} else if mm := t * 1000; mm >= 50 {
					nd = int((mm - 50) / 50)
				}
			} else if l.Divisions != nil {
				v.add(lp+".divisions", "invalid", "厚さの無い層に分割数は指定できません")
			}
			nodes += nd + 1
			if l.PCM != nil {
				v.frac(lp+".pcm.rate", &l.PCM.Rate, 0, 1, true)
			}
		}
		if nodes > maxWallNodes {
			v.add(p+".layers", "range", "節点数 %d が多すぎます(最大 %d)", nodes, maxWallNodes)
		}
		if nmat == 0 {
			v.add(p+".layers", "required", "材料層がありません")
		} else if panel >= 0 && (panel < firstMat || panel > lastMat) {
			v.add(fmt.Sprintf("%s.layers[%d]", p, panel), "invalid", "発熱面・集熱面の目印の室内側と外側の両方に材料層が必要です")
		}
	}
}

// lowerMaterialCode は材料 id のコード(未解決なら元の名前)。
func lowerMaterialCode(b *Building, id MaterialID) string {
	if n, ok := unresolvedName(string(id)); ok {
		return n
	}
	if m := b.Materials.Get(id); m != nil {
		return m.Name
	}
	return ""
}

func (v *validator) windowsSunbreaksPCMs() {
	b := v.b
	v.names("windows", b.Windows.Len(), func(i int) string { return b.Windows.At(i).Name })
	for i, w := range b.Windows.items {
		p := elemPath("windows", i, w.Name)
		v.frac(p+".solarTransmittance", w.SolarTransmittance, 0, 1, false)
		v.frac(p+".absorbedSolarGain", w.AbsorbedSolarGain, 0, 1, false)
		v.nonNegative(p+".thermalResistance", w.ThermalResistance)
		v.frac(p+".ei", w.Ei, 0, 1, true)
		v.frac(p+".eo", w.Eo, 0, 1, true)
	}

	v.names("sunbreaks", b.Sunbreaks.Len(), func(i int) string { return b.Sunbreaks.At(i).Name })
	for i, s := range b.Sunbreaks.items {
		p := elemPath("sunbreaks", i, s.Name)
		// buildSunbrk はタイプと与えた寸法の組が合わないと警告する。余分な寸法は使われないだけ
		// なので、ここでは必要な寸法が揃っているかだけを見る。
		var need string
		switch s.Type {
		case SunbrkTypeH:
			need = "HWDTLR"
		case SunbrkTypeHL:
			need = "HWDT"
		case SunbrkTypeK:
			need = "HWDTLRB"
		case SunbrkTypeS:
			need = "HWDTB"
		case SunbrkTypeSL:
			need = "HWD"
		case "":
			v.add(p+".type", "required", "日除けのタイプがありません")
			continue
		default:
			v.add(p+".type", "range", "日除けのタイプ %q が不正です(H S HL SL K)", s.Type)
			continue
		}
		code := sunbreakCode(s)
		var miss []string
		for _, c := range need {
			if !strings.ContainsRune(code, c) {
				miss = append(miss, string(c))
			}
		}
		if (s.Type == SunbrkTypeS || s.Type == SunbrkTypeSL) && s.Left == nil && s.Right == nil {
			miss = append(miss, "L または R")
		}
		if len(miss) > 0 {
			v.add(p, "required", "タイプ %s に必要な寸法 %s がありません", s.Type, strings.Join(miss, ", "))
		}
	}

	v.names("pcms", b.PCMs.Len(), func(i int) string { return b.PCMs.At(i).Name })
	for i, m := range b.PCMs.items {
		p := elemPath("pcms", i, m.Name)
		if m.SpecificHeatTable != "" {
			continue
		}
		req := func(names string, vals ...*float64) {
			var miss []string
			for k, n := range strings.Fields(names) {
				if vals[k] == nil {
					miss = append(miss, n)
				}
			}
			if len(miss) > 0 {
				v.add(p, "required", "%s がありません", strings.Join(miss, ", "))
			}
		}
		req("condl conds crol cros tl ts", m.Condl, m.Conds, m.Crol, m.Cros, m.Tl, m.Ts)
		pp := m.Params
		if pp == nil {
			pp = &PCMParams{}
		}
		ctype := 2
		if m.Ctype != nil {
			ctype = *m.Ctype
		}
		switch ctype {
		case 1, 2:
			req("ql", m.Ql)
		case 3:
			req("ql tp params.T params.B", m.Ql, m.Tp, pp.CapT, pp.CapB)
		case 4:
			req("tp params.a params.b", m.Tp, pp.A, pp.B)
		case 5:
			req("tp params.bs params.bl params.a", m.Tp, pp.Bs, pp.Bl, pp.A)
		case 6:
			req("ql tp params.skew params.omega", m.Ql, m.Tp, pp.Skew, pp.Omega)
		case 7:
			req("params.a params.b params.c params.d params.e params.f", pp.A, pp.B, pp.C, pp.D, pp.E, pp.F)
		default:
			v.add(p+".ctype", "range", "特性曲線番号 %d が不正です(1〜7)", ctype)
		}
	}
}

// sunbreakCode は buildSunbrk の入力チェック用の寸法の組の文字列。
func sunbreakCode(s *Sunbreak) string {
	c := []byte(".......")
	for k, f := range []*float64{s.WindowHeight, s.WindowWidth, s.Depth, s.Top, s.Left, s.Right, s.Bottom} {
		if f != nil {
			c[k] = "HWDTLRB"[k]
		}
	}
	return string(c)
}

func (v *validator) rooms() {
	b := v.b
	v.names("rooms", b.Rooms.Len(), func(i int) string { return b.Rooms.At(i).Name })
	sfe := false
	// 共用内壁の相手(面積が正の内壁・天井・内部床)の要素名
	partners := map[string]bool{}
	for _, r := range b.Rooms.items {
		for _, s := range r.Surfaces {
			if s.ElementName != "" && s.Area != nil && *s.Area > 0 && s.Kind != "" && strings.ContainsRune("icf", rune(s.Kind[0])) {
				partners[s.ElementName] = true
			}
		}
	}
	for i, r := range b.Rooms.items {
		p := elemPath("rooms", i, r.Name)
		if sfe && !r.PrintSurfaceElements {
			v.add(p+".printSurfaceElements", "unsupported", "前の室で要素別壁体表面温度の出力を指定した後の室では false にできません")
		}
		sfe = sfe || r.PrintSurfaceElements
		v.nonNegative(p+".volume", r.Volume)
		v.nonNegative(p+".heatCapacity", r.HeatCapacity)
		v.nonNegative(p+".moistCapacity", r.MoistCapacity)
		v.valueRef(p+".floorSolarRatio", r.FloorSolarRatio)
		v.valueRef(p+".furnitureSolarRatio", r.FurnitureSolarRatio)
		v.valueRef(p+".alc", r.Alc)
		v.valueRef(p+".mcap", r.MCAP)
		v.valueRef(p+".cm", r.CM)
		v.valueRef(p+".otcWeight", r.OTcWeight)
		if f := r.FormFactors; f != nil {
			if f.N != len(r.Surfaces) {
				v.add(p+".formFactors.n", "invalid", "形態係数の面数 %d が部位数 %d と違います", f.N, len(r.Surfaces))
			}
			if len(f.Values) > f.N*f.N {
				v.add(p+".formFactors.values", "range", "形態係数が %d 個あります(最大 N*N=%d)", len(f.Values), f.N*f.N)
			}
		}
		if len(r.Surfaces) == 0 {
			v.add(p+".surfaces", "required", "部位がありません")
		}
		for j, s := range r.Surfaces {
			v.surface(fmt.Sprintf("%s.surfaces[%d]", p, j), s, partners)
		}
		if vt := r.Ventilation; vt != nil {
			if vt.Outdoor != nil {
				v.valueRef(p+".ventilation.outdoor.schedule", &vt.Outdoor.Schedule)
			}
			if vt.Infiltration != nil {
				v.valueRef(p+".ventilation.infiltration.schedule", &vt.Infiltration.Schedule)
			}
		}
		if o := r.Occupants; o != nil {
			if o.Human != nil {
				v.valueRef(p+".occupants.human.occupancy", &o.Human.Occupancy)
				v.valueRef(p+".occupants.human.workLevel", &o.Human.WorkLevel)
			}
			if o.Comfort != nil {
				v.valueRef(p+".occupants.comfort.met", &o.Comfort.Met)
				v.valueRef(p+".occupants.comfort.clo", &o.Comfort.Clo)
				v.valueRef(p+".occupants.comfort.windVelocity", &o.Comfort.WindVelocity)
			}
		}
		if a := r.Appliances; a != nil {
			for _, x := range []struct {
				n string
				r *ValueRef
			}{
				{"light", schedOf(a.Light != nil, func() *ValueRef { return &a.Light.Schedule })},
				{"sensible", schedOf(a.Sensible != nil, func() *ValueRef { return &a.Sensible.Schedule })},
				{"latent", schedOf(a.Latent != nil, func() *ValueRef { return &a.Latent.Schedule })},
				{"electricity", schedOf(a.Electricity != nil, func() *ValueRef { return &a.Electricity.Schedule })},
				{"gas", schedOf(a.Gas != nil, func() *ValueRef { return &a.Gas.Schedule })},
			} {
				v.valueRef(p+".appliances."+x.n+".schedule", x.r)
			}
		}
	}
	for i, iv := range b.InterRoomVents.items {
		if iv.Room1 == iv.Room2 && iv.Room1 != "" {
			v.add(fmt.Sprintf("interRoomVents[%d]", i), "invalid", "同じ室どうしの換気です")
		}
	}
}

func schedOf(ok bool, f func() *ValueRef) *ValueRef {
	if !ok {
		return nil
	}
	return f()
}

func (v *validator) surface(p string, s *Surface, partners map[string]bool) {
	b := v.b
	kind := byte(0)
	if len(s.Kind) == 1 && strings.ContainsRune("ERFicfW", rune(s.Kind[0])) {
		kind = s.Kind[0]
	} else {
		v.add(p+".kind", "required", "部位の種類 %q が不正です(E R F i c f W)", s.Kind)
	}

	// 面積: 正、または共用内壁の相手側(未指定・負で、同じ要素名の面積正の部位がある)
	switch {
	case s.Area != nil && *s.Area > 0 && !math.IsInf(*s.Area, 0):
	case (s.Area == nil || *s.Area < 0) && s.ElementName != "" && partners[s.ElementName] && kind != 0 && strings.ContainsRune("icf", rune(kind)):
	default:
		v.add(p+".area", "required", "面積がありません(共用内壁の相手側なら要素名で対になる部位が必要です)")
	}

	if kind == 'W' {
		if len(s.Windows) == 0 {
			v.add(p+".windows", "required", "窓がありません")
		}
	} else if kind != 0 && s.Area != nil && *s.Area > 0 {
		// 壁体: 指定が無ければ部位の既定壁体
		if s.Wall == "" {
			if b.defaultWall(string(kind)) == nil {
				v.add(p+".wall", "required", "壁体の指定も部位 %c の既定壁体もありません", kind)
			}
		} else if w := b.Walls.Get(s.Wall); w != nil {
			if !wallKindMatches(w.Kind, s.Kind) {
				v.add(p+".wall", "kind-mismatch", "壁体 %q の部位 %q は部位 %q に使えません", w.Name, w.Kind, s.Kind)
			} else if w.Name == "" {
				v.add(p+".wall", "invalid", "名前の無い壁体は参照できません(既定壁体なら wall を空にします)")
			} else if id, _ := b.wallByName(w.Name, s.Kind); id != w.ID {
				v.add(p+".wall", "ambiguous-ref", "壁体 %q は先に並んだ別の壁体に解決されます", w.Name)
			}
		}
	}
	if len(s.Windows) > 1 && s.WindowSwitch == "" {
		v.add(p+".windowSwitch", "required", "窓の候補が %d 個あるのに切替スケジュールがありません", len(s.Windows))
	}
	if kind != 0 && strings.ContainsRune("ERFW", rune(kind)) && s.Exterior == "" {
		v.add(p+".exterior", "required", "外壁・屋根・外気床・窓には外表面が必要です")
	}
	if c := s.Curtain; c != nil {
		if c.Condition == (Condition{}) {
			v.add(p+".curtain.condition", "required", "条件式がありません")
		} else {
			v.condition(p+".curtain.condition", &c.Condition)
		}
	}
	v.frac(p+".tnxt", s.Tnxt, 0, 1, false)
	v.positive(p+".pvCap", s.PVCap)
	v.positive(p+".wsu", s.Wsu)
	v.positive(p+".wsd", s.Wsd)
	if s.Ndiv != nil && *s.Ndiv < 1 {
		v.add(p+".ndiv", "range", "分割数 %d は 1 以上にしてください", *s.Ndiv)
	}
	v.valueRef(p+".alc", s.Alc)
	v.valueRef(p+".alr", s.Alr)
	v.valueRef(p+".fsol", s.Fsol)
}

// refs は参照切れと参照先の種類を検査する。
func (v *validator) refs() {
	b := v.b
	exists := func(path, id string) bool {
		seg := path[strings.LastIndex(path, ".")+1:]
		if e, ok := b.systemRefExists(seg, id); ok {
			return e
		}
		switch {
		case strings.HasSuffix(path, "azimuth.ref"):
			return b.ExteriorSurfaces.Has(ExteriorID(id))
		case strings.HasSuffix(path, ".material"):
			return b.Materials.Has(MaterialID(id))
		case strings.HasSuffix(path, ".pcm"):
			return b.PCMs.Has(PCMID(id))
		case seg == "wall":
			return b.Walls.Has(WallID(id))
		case seg == "window":
			return b.Windows.Has(WindowID(id))
		case seg == "exterior":
			return b.ExteriorSurfaces.Has(ExteriorID(id))
		case seg == "sunbreak":
			return b.Sunbreaks.Has(SunbreakID(id))
		case seg == "nextRoom" || seg == "room1" || seg == "room2":
			return b.Rooms.Has(RoomID(id))
		case seg == "windowSwitch":
			return b.DaySwitches.Has(SwitchID(id)) || b.SwitchSchedules.Has(SwitchID(id))
		case seg == "season":
			return b.Seasons.Has(SeasonID(id))
		case seg == "weekdays":
			return b.WeekdaySets.Has(WeekdaySetID(id))
		case seg == "day" && strings.HasPrefix(path, "switchSchedules"):
			return b.DaySwitches.Has(SwitchID(id)) || b.SwitchSchedules.Has(SwitchID(id))
		case seg == "day" || seg == "schedule":
			return b.DaySchedules.Has(ScheduleID(id)) || b.Schedules.Has(ScheduleID(id))
		}
		return true
	}
	b.forEachRef(func(path, id string) {
		if id == "" {
			return // 必須の検査は各要素の検査で行う
		}
		if n, ok := unresolvedName(id); ok {
			v.add(path, "dangling-ref", "%q が定義されていません", n)
			return
		}
		if !exists(path, id) {
			v.add(path, "dangling-ref", "参照先 %s がありません", id)
		}
	})
}
