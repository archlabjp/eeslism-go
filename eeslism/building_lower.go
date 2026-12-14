package eeslism

import (
	"fmt"
	"math"
	"strconv"
)

/*
building_lower.go (Building → InputDocument)

lower は Building を既存の buildModel が受け取る InputDocument に戻す。
lift が解決したテキストの都合は、build が同じ値を得る明示的な書き方で書く:

  - 外表面: 外壁・屋根・外気床・窓は `<外表面名>:` ラベル(直前と同じなら省く)、
    それ以外の部位は `e=`。
  - 隣室: 内壁・天井・内部床で隣室温度係数が未指定(または負)なら `(<隣室名>):` ラベル
    (直前と同じなら省く。隣室なしで直前のラベルが残っているときは `c=1` を書いて
    引き継ぎを止める。build の結果は同じ)、それ以外は `r=`。
  - 室の `*sfe` は true の室ごとに書く(build は以降の室に引き継ぐので Validate が単調性を検査)。
  - 日除けの `type=` は毎行書く。
  - 換気・居住者・機器は室の並びで1室1行。
  - 単位: m → mm、J → kJ(unitInverse で元のテキストの値に戻す)。

セクションは liftSectionOrder の順に書き、Raw は After のセクションの直後に置く。
*/

// lowerInputDocument は Building を InputDocument にする。参照先の ID が Building に
// 無い(未解決の "?名前" ではない)場合はエラー。
func (b *Building) lowerInputDocument() (*InputDocument, error) {
	return b.lower(false)
}

// lowerForBuild は buildModel に渡す InputDocument にする(Run)。Building から直接構築する
// セクション(builtFromBuilding)は中身の無いセクション(構築の位置だけ)にし、文書の building に b を置く。
func (b *Building) lowerForBuild() (*InputDocument, error) {
	return b.lower(true)
}

func (b *Building) lower(forBuild bool) (*InputDocument, error) {
	l := &lowerer{b: b}
	doc := &InputDocument{}
	if forBuild {
		doc.building = b
	}

	// スケジュール(buildModel に渡す文書では Building から構築するので書かない)
	if !forBuild {
		doc.Schtb = &SchtbInput{}
		for _, s := range b.Seasons.items {
			doc.Schtb.Seasons = append(doc.Schtb.Seasons, SeasonDef{Name: s.Name, Periods: append([]SeasonPeriod(nil), s.Periods...)})
		}
		for _, w := range b.WeekdaySets.items {
			doc.Schtb.Weekdays = append(doc.Schtb.Weekdays, WeekdayDef{Name: w.Name, Days: append([]string(nil), w.Days...)})
		}
		for _, d := range b.DaySchedules.items {
			doc.Schtb.ValueSchedules = append(doc.Schtb.ValueSchedules, DayValueSchedule{Name: d.Name, Periods: append([]DayValuePeriod(nil), d.Periods...)})
		}
		for _, d := range b.DaySwitches.items {
			doc.Schtb.SwitchSchedules = append(doc.Schtb.SwitchSchedules, DaySwitchSchedule{Name: d.Name, Periods: append([]DaySwitchPeriod(nil), d.Periods...)})
		}
		doc.Schnm = &SchnmInput{}
		for _, s := range b.Schedules.items {
			def := AnnualScheduleDef{Kind: SchnmValue, Name: s.Name}
			for _, e := range s.Entries {
				def.Entries = append(def.Entries, AnnualScheduleEntry{
					Day: l.dayScheduleName(e.Day), Season: l.seasonName(e.Season), Weekday: l.weekdayName(e.Weekdays)})
			}
			doc.Schnm.Schedules = append(doc.Schnm.Schedules, def)
		}
		for _, s := range b.SwitchSchedules.items {
			def := AnnualScheduleDef{Kind: SchnmSwitch, Name: s.Name}
			for _, e := range s.Entries {
				def.Entries = append(def.Entries, AnnualScheduleEntry{
					Day: l.daySwitchName(e.Day), Season: l.seasonName(e.Season), Weekday: l.weekdayName(e.Weekdays)})
			}
			doc.Schnm.Schedules = append(doc.Schnm.Schedules, def)
		}
	}
	if b.WeekStart != nil {
		w := *b.WeekStart
		doc.Week = &w
	}

	emitRaw := func(after string) {
		for _, r := range b.Raw {
			if r.After == after {
				doc.Sections = append(doc.Sections, r.Section)
			}
		}
	}
	emitRaw("")
	for _, k := range liftSectionOrder {
		var sec InputSection
		var ok bool
		switch k {
		case "EQPCAT", "SYSCMP", "SYSPTH", "CONTL":
			sec, ok = l.systemSection(k)
		case "COORDNT", "DIVID", "OBS", "TREE", "POLYGON", "SHDSCHTB":
			sec, ok = l.geometrySection(k)
		default:
			sec, ok = l.section(k)
		}
		if ok && forBuild && builtFromBuilding[k] {
			sec = InputSection{Name: k}
			if k == "WALL" && b.Materials.Len() > 0 && !b.needsCatalogAli() {
				// 材料は Building にある(nil なら applyInputDocument が wbmlist を読む。
				// "ali" が無いときもカタログから引く: Format のテキストを C 版が計算するときと同じ)
				sec.WallCatalog = []WallMaterial{}
			}
			// 標準圧縮機特性・ポンプの特性は Building にある(nil なら applyInputDocument が
			// reflist.efl・pumpfanlst.efl を読む)
			if k == "EQPCAT" && b.Compressors.Len() > 0 {
				sec.RefCompressors = []RefCompressorSpec{}
			}
			if k == "EQPCAT" && len(b.PumpFanCurves) > 0 {
				sec.PumpFanCurves = []PumpFanCurveSpec{}
			}
		}
		if ok {
			doc.Sections = append(doc.Sections, sec)
		}
		emitRaw(k)
	}
	// liftSectionOrder に無い After の Raw は最後に置く
	known := map[string]bool{"": true}
	for _, k := range liftSectionOrder {
		known[k] = true
	}
	for _, r := range b.Raw {
		if !known[r.After] {
			doc.Sections = append(doc.Sections, r.Section)
		}
	}
	if l.err != nil {
		return nil, l.err
	}
	return doc, nil
}

type lowerer struct {
	b   *Building
	err error
}

func (l *lowerer) fail(format string, a ...any) {
	if l.err == nil {
		l.err = fmt.Errorf("eeslism: lower: "+format, a...)
	}
}

// name は参照 id の名前を返す。未解決の参照("?名前")はその名前。
func lowerName[T any, ID ~string](l *lowerer, c *Collection[T, ID], id ID, what string) string {
	if id == "" {
		return ""
	}
	if n, ok := unresolvedName(string(id)); ok {
		return n
	}
	if p := c.Get(id); p != nil {
		return c.elem(p).elemName()
	}
	l.fail("%s %s がありません", what, id)
	return ""
}

func (l *lowerer) dayScheduleName(id ScheduleID) string {
	if l.b.DaySchedules.Has(id) || id == "" {
		return lowerName(l, &l.b.DaySchedules, id, "1日の設定値スケジュール")
	}
	return lowerName(l, &l.b.Schedules, id, "1日の設定値スケジュール")
}

func (l *lowerer) daySwitchName(id SwitchID) string {
	if l.b.DaySwitches.Has(id) || id == "" {
		return lowerName(l, &l.b.DaySwitches, id, "1日の切替スケジュール")
	}
	return lowerName(l, &l.b.SwitchSchedules, id, "1日の切替スケジュール")
}

func (l *lowerer) seasonName(id SeasonID) string {
	return lowerName(l, &l.b.Seasons, id, "季節設定")
}

func (l *lowerer) weekdayName(id WeekdaySetID) string {
	return lowerName(l, &l.b.WeekdaySets, id, "曜日設定")
}

// scheduleName は設定値スケジュール(1日 or 年間)の名前。
func (l *lowerer) scheduleName(id ScheduleID) string {
	if id == "" {
		return ""
	}
	if l.b.DaySchedules.Has(id) {
		return lowerName(l, &l.b.DaySchedules, id, "スケジュール")
	}
	return lowerName(l, &l.b.Schedules, id, "スケジュール")
}

func (l *lowerer) switchName(id SwitchID) string {
	if id == "" {
		return ""
	}
	if l.b.DaySwitches.Has(id) {
		return lowerName(l, &l.b.DaySwitches, id, "切替スケジュール")
	}
	return lowerName(l, &l.b.SwitchSchedules, id, "切替スケジュール")
}

// value は ValueRef をテキストの名前にする。
func (l *lowerer) value(v ValueRef) string {
	if v.Schedule != "" {
		return l.scheduleName(v.Schedule)
	}
	return v.Expr
}

func (l *lowerer) valuePtr(v *ValueRef) string {
	if v == nil {
		return ""
	}
	return l.value(*v)
}

func (l *lowerer) alo(a ExteriorAlo) AloSpec {
	out := AloSpec{Kind: a.Kind, Value: a.Value}
	if a.Kind == AloSpecName {
		out.Name = l.valuePtr(a.Ref)
	}
	return out
}

// section は Building のセクション k を InputSection にする。書くものが無ければ false。
func (l *lowerer) section(k string) (InputSection, bool) {
	b := l.b
	sec := InputSection{Name: k}
	switch k {
	case "TITLE":
		if b.Title == "" {
			return sec, false
		}
		if b.titleC != "" && titleFromC(b.titleC) == b.Title {
			sec.Title = b.titleC // 読んだ題目から変わっていない
		} else {
			sec.Title = titleToC(b.Title)
		}
	case "GDAT":
		if b.Run == nil {
			return sec, false
		}
		sec.Gdat = cloneRunOptions(b.Run)
		sec.gdatApplied = gdatResultOf(sec.Gdat)
	case "EXSRF":
		if b.Exterior == nil && b.ExteriorSurfaces.Len() == 0 {
			return sec, false
		}
		sec.Exsrf = l.exsrf()
	case "PCM":
		if b.PCMs.Len() == 0 && len(b.PCMTables) == 0 {
			return sec, false
		}
		in := &PCMInput{Tables: append([]PCMTable(nil), b.PCMTables...)}
		for _, p := range b.PCMs.items {
			in.PCMs = append(in.PCMs, clonePCMDef(p.PCMDef))
		}
		sec.PCM = in
	case "WALL":
		if b.Walls.Len() == 0 {
			return sec, false
		}
		sec.Wall, sec.WallCatalog = l.wall()
	case "WINDOW":
		if b.Windows.Len() == 0 {
			return sec, false
		}
		in := &WindowInput{}
		for _, w := range b.Windows.items {
			in.Windows = append(in.Windows, cloneWindowDef(w.WindowDef))
		}
		sec.Window = in
	case "SUNBRK":
		if b.Sunbreaks.Len() == 0 {
			return sec, false
		}
		in := &SunbrkInput{}
		for _, s := range b.Sunbreaks.items {
			in.Sunbreaks = append(in.Sunbreaks, SunbrkDef{
				Name: s.Name, Type: s.Type, Reverse: s.Reverse,
				WindowHeight: cloneF(s.WindowHeight), WindowWidth: cloneF(s.WindowWidth),
				Depth: cloneF(s.Depth), Top: cloneF(s.Top), Bottom: cloneF(s.Bottom),
				Left: cloneF(s.Left), Right: cloneF(s.Right),
			})
		}
		sec.Sunbrk = in
	case "ROOM":
		if b.Rooms.Len() == 0 {
			return sec, false
		}
		sec.Room = l.room()
	case "RESI":
		in := &ResiInput{}
		for _, r := range b.Rooms.items {
			o := r.Occupants
			if o == nil {
				continue
			}
			d := ResiDef{RoomName: r.Name}
			if h := o.Human; h != nil {
				d.Human = &ResiHuman{Count: h.Count, OccupancyScheduleName: l.value(h.Occupancy), WorkLevelScheduleName: l.value(h.WorkLevel)}
			}
			if c := o.Comfort; c != nil {
				d.Comfort = &ResiComfort{MetScheduleName: l.value(c.Met), CloScheduleName: l.value(c.Clo), WindVelocityScheduleName: l.value(c.WindVelocity)}
			}
			in.Rooms = append(in.Rooms, d)
		}
		if len(in.Rooms) == 0 {
			return sec, false
		}
		sec.Resi = in
	case "APPL":
		in := &ApplInput{}
		for _, r := range b.Rooms.items {
			a := r.Appliances
			if a == nil {
				continue
			}
			d := ApplDef{RoomName: r.Name}
			if x := a.Light; x != nil {
				d.Light = &ApplLight{Value: x.Power, Type: x.Type, ScheduleName: l.value(x.Schedule)}
			}
			if x := a.Sensible; x != nil {
				d.SensibleHeat = &ApplSensibleHeat{Convective: x.Convective, Radiative: x.Radiative, ScheduleName: l.value(x.Schedule)}
			}
			if x := a.Latent; x != nil {
				d.LatentHeat = &ApplLoad{Value: x.Value, ScheduleName: l.value(x.Schedule)}
			}
			if x := a.Electricity; x != nil {
				d.Electricity = &ApplLoad{Value: x.Value, ScheduleName: l.value(x.Schedule)}
			}
			if x := a.Gas; x != nil {
				d.Gas = &ApplLoad{Value: x.Value, ScheduleName: l.value(x.Schedule)}
			}
			in.Rooms = append(in.Rooms, d)
		}
		if len(in.Rooms) == 0 {
			return sec, false
		}
		sec.Appl = in
	case "VENT":
		in := &VentInput{}
		for _, r := range b.Rooms.items {
			v := r.Ventilation
			if v == nil {
				continue
			}
			d := VentDef{RoomName: r.Name}
			if x := v.Outdoor; x != nil {
				d.Vent = &VentAirFlow{Rate: x.Rate, ScheduleName: l.value(x.Schedule)}
			}
			if x := v.Infiltration; x != nil {
				d.Inf = &VentAirFlow{Rate: x.Rate, ScheduleName: l.value(x.Schedule)}
			}
			in.Rooms = append(in.Rooms, d)
		}
		for _, v := range b.InterRoomVents.items {
			in.InterRooms = append(in.InterRooms, InterRoomVentDef{
				RoomName1:    lowerName(l, &b.Rooms, v.Room1, "室"),
				RoomName2:    lowerName(l, &b.Rooms, v.Room2, "室"),
				ScheduleName: l.scheduleName(v.Schedule),
			})
		}
		if len(in.Rooms) == 0 && len(in.InterRooms) == 0 {
			return sec, false
		}
		sec.Vent = in
	}
	return sec, true
}

func (l *lowerer) exsrf() *ExsrfInput {
	b := l.b
	in := &ExsrfInput{}
	if b.Exterior != nil {
		in.AloDefault = l.alo(b.Exterior.Alo)
		in.GroundReflectance = b.Exterior.GroundReflectance
	}
	for _, e := range b.ExteriorSurfaces.items {
		sf := ExsrfSurface{
			Name:              e.Name,
			Azimuth:           Azimuth{Kind: e.Azimuth.Kind, Degrees: e.Azimuth.Degrees},
			Tilt:              cloneF(e.Tilt),
			GroundReflectance: cloneF(e.GroundReflectance),
			Alo:               l.alo(e.Alo),
			GroundDepth:       cloneF(e.GroundDepth),
			SoilDiffusivity:   cloneF(e.SoilDiffusivity),
		}
		if e.Azimuth.Kind == AzimuthRelative {
			sf.Azimuth.Ref = lowerName(l, &b.ExteriorSurfaces, e.Azimuth.Ref, "外表面")
		}
		in.Surfaces = append(in.Surfaces, sf)
	}
	return in
}

func (l *lowerer) wall() (*WallInput, []WallMaterial) {
	b := l.b
	var catalog []WallMaterial
	for _, m := range b.Materials.items {
		catalog = append(catalog, WallMaterial{Code: m.Name, Cond: m.Conductivity, Cro: croFromSI(m.VolumetricHeatCapacity)})
	}
	in := &WallInput{}
	for _, w := range b.Walls.items {
		wd := WallDef{
			Ble: w.Kind, Name: w.Name,
			Ei: cloneF(w.Ei), Eo: cloneF(w.Eo), As: cloneF(w.As), Tnxt: cloneF(w.Tnxt),
			ColType: w.CollectorType, Tra: cloneF(w.Tra), Ksu: cloneF(w.Ksu), Ksd: cloneF(w.Ksd),
			Ru: cloneF(w.Ru), Rd: cloneF(w.Rd), Fcu: cloneF(w.Fcu), Fcd: cloneF(w.Fcd),
			Kc: cloneF(w.Kc), Esu: cloneF(w.Esu), Esd: cloneF(w.Esd), Eg: cloneF(w.Eg),
			Eb: cloneF(w.Eb), Ag: cloneF(w.Ag),
			Ta:                mmFromM(w.GapThickness),
			AirLayerThickness: mmFromM(w.AirLayerThickness),
			KHD:               cloneF(w.KHD), KPD: cloneF(w.KPD), KPM: cloneF(w.KPM), KPA: cloneF(w.KPA),
			EffInv: cloneF(w.EffInv), Apmax: cloneF(w.Apmax), Ap: cloneF(w.Ap), Rcoloff: cloneF(w.Rcoloff),
		}
		var layers []WallLayer
		for _, ly := range w.Layers {
			wl := WallLayer{Panel: ly.Panel, PanelEfficiency: cloneF(ly.PanelEfficiency),
				Thickness: mmFromM(ly.Thickness), Divisions: cloneI(ly.Divisions)}
			if !ly.Panel {
				wl.Code = lowerName(l, &b.Materials, ly.Material, "材料")
			}
			if ly.PCM != nil {
				wl.PCM = &WallLayerPCM{Name: lowerName(l, &b.PCMs, ly.PCM.PCM, "PCM"), Rate: ly.PCM.Rate}
			}
			layers = append(layers, wl)
		}
		wd.Layers = wallLayersIndoorFirst(w.Kind, layers)
		in.Walls = append(in.Walls, wd)
	}
	return in, catalog
}

func (l *lowerer) room() *RoomInput {
	b := l.b
	in := &RoomInput{}
	var curExs, curNxr string // lower した入力でのラベルの引き継ぎ値
	for _, r := range b.Rooms.items {
		rd := RoomDef{
			Name:                 r.Name,
			Volume:               cloneF(r.Volume),
			HeatCapacity:         cloneF(r.HeatCapacity),
			MoistCapacity:        cloneF(r.MoistCapacity),
			FloorSolarRatio:      l.valuePtr(r.FloorSolarRatio),
			FurnitureSolarRatio:  l.valuePtr(r.FurnitureSolarRatio),
			Alc:                  l.valuePtr(r.Alc),
			MCAP:                 l.valuePtr(r.MCAP),
			CM:                   l.valuePtr(r.CM),
			OTcWeight:            l.valuePtr(r.OTcWeight),
			Rsrnx:                r.Rsrnx,
			PrintSurface:         r.PrintSurface,
			PrintHeatGain:        r.PrintHeatGain,
			PrintSurfaceElements: r.PrintSurfaceElements,
		}
		if p := r.PCMFurniture; p != nil {
			rd.PCMFurn = &RoomPCMFurn{Name: lowerName(l, &b.PCMs, p.PCM, "PCM"), Mass: p.Volume}
		}
		if f := r.FormFactors; f != nil {
			rd.FormFactorN = IntPtr(f.N)
			rd.FormFactors = append([]float64(nil), f.Values...)
		}
		for _, s := range r.Surfaces {
			sd := RoomSurfaceDef{
				Ble:              s.Kind,
				Area:             cloneF(s.Area),
				NextRoomCoef:     cloneF(s.NextRoomCoef),
				Tnxt:             cloneF(s.Tnxt),
				Alc:              l.valuePtr(s.Alc),
				Alr:              l.valuePtr(s.Alr),
				Fsol:             l.valuePtr(s.Fsol),
				PanelName:        s.ElementName,
				RmpName:          l.faceName(s.ShadingFace),
				WindowSwitchName: l.switchName(s.WindowSwitch),
				PVCap:            cloneF(s.PVCap),
				Wsu:              cloneF(s.Wsu),
				Wsd:              cloneF(s.Wsd),
				Ndiv:             cloneI(s.Ndiv),
				PrintWallTemp:    s.PrintWallTemp,
				PrintShadow:      s.PrintShadow,
			}
			if s.Wall != "" {
				sd.WallName = lowerName(l, &b.Walls, s.Wall, "壁体")
			}
			for _, w := range s.Windows {
				sd.Windows = append(sd.Windows, RoomWindowRef{Mark: w.Mark, Name: lowerName(l, &b.Windows, w.Window, "窓")})
			}
			if c := s.Curtain; c != nil {
				cc := l.cond(&c.Condition)
				sd.Curtain = &RoomSurfaceCurtain{Condition: contlCondString(&cc), WindowName: lowerName(l, &b.Windows, c.Window, "窓")}
				if c.InitialResistance {
					sd.Curtain.WindowsBefore = len(s.Windows)
				}
			}
			// 外表面
			exs := lowerName(l, &b.ExteriorSurfaces, s.Exterior, "外表面")
			if surfaceUsesExsLabel(s.Kind) {
				if exs != curExs && exs != "" {
					sd.ExsLabel = exs
					curExs = exs
				}
			} else {
				sd.ExsName = exs
			}
			if s.Sunbreak != "" {
				sd.SunbrkName = lowerName(l, &b.Sunbreaks, s.Sunbreak, "日除け")
			}
			// 隣室
			nxr := lowerName(l, &b.Rooms, s.NextRoom, "室")
			if surfaceUsesNextRoomLabel(s.Kind, s.NextRoomCoef) {
				switch {
				case nxr != "" && nxr != curNxr:
					sd.NextRoomLabel = nxr
					curNxr = nxr
				case nxr == "" && curNxr != "":
					// 引き継がれたラベルを止める(c<0 は build で 1.0 になるので結果は同じ)
					sd.NextRoomCoef = Float64Ptr(1.0)
				}
			} else {
				sd.NextRoomName = nxr
			}
			rd.Surfaces = append(rd.Surfaces, sd)
		}
		in.Rooms = append(in.Rooms, rd)
	}
	return in
}

// ---------------------------------------------------------------------------
// GDAT の構築段の値
// ---------------------------------------------------------------------------

// gdatResultOf は buildGdat が返す GdatResult(構築段が使う計算期間・初期温度・出力指定)を、
// Simc に触らずに計算する。buildGdat と同じ規則(TestGdatResultOfMatchesBuildGdat で検査)。
// 不正な月日は 0 とする(テキスト経路では buildGdat がパース段で入力エラーにしている)。
func gdatResultOf(in *RunOptions) GdatResult {
	var out GdatResult
	nday := func(d MonthDay) int {
		if d.Month < 1 || d.Day < 1 || d.Month > 13 || d.Day > 31 {
			return 0
		}
		return FNNday(d.Month, d.Day)
	}
	if r := in.Run; r != nil {
		out.Tini = 15.0
		if r.InitialTemp != nil {
			out.Tini = *r.InitialTemp
		}
		if r.WarmupStart != nil {
			out.Dayxs = nday(*r.WarmupStart)
		}
		if r.Start != nil && r.End != nil {
			out.Days = nday(*r.Start)
			out.Daye = nday(*r.End)
			if r.WarmupStart == nil {
				out.Dayxs = out.Days
			}
		}
		if r.Periodic != nil {
			out.Days = nday(*r.Periodic)
			out.Dayxs = out.Days
		}
		if r.RepeatDays != nil {
			out.Daye = out.Days + *r.RepeatDays - 1
		}
	}
	if in.Print.Weather {
		out.Wdpri = 1
	}
	if in.Print.RoomEnvironment {
		out.Revpri = 1
	}
	if in.Print.PMV {
		out.Pmvpri = 1
	}
	return out
}

// ---------------------------------------------------------------------------
// 単位の換算
// ---------------------------------------------------------------------------

// mmToM は buildWall と同じ式(mm / 1000.0)で mm を m にする。
func mmToM(mm *float64) *float64 {
	if mm == nil {
		return nil
	}
	v := *mm / 1000.0
	return &v
}

// mmFromM は mmToM の逆。
func mmFromM(m *float64) *float64 {
	if m == nil {
		return nil
	}
	v := unitInverse(*m, *m*1000.0, func(x float64) float64 { return x / 1000.0 })
	return &v
}

// croToSI は Walli と同じ式(Cro * 1000.)で kJ/(m3·K) を J/(m3·K) にする。
func croToSI(kj float64) float64 { return kj * 1000. }

// croFromSI は croToSI の逆。
func croFromSI(j float64) float64 {
	return unitInverse(j, j/1000., func(x float64) float64 { return x * 1000. })
}

/*
unitInverse は換算 conv の逆を求める。approx の前後数 ULP のうち conv(x) == si となる x を探し、
その中で10進表記(strconv 'g' -1)が最短のもの(同じ長さなら approx に近いもの)を返す。
見つからなければ approx を返す(利用者が SI で与えた値が換算の像に無い場合。build が使う値は
si と最大 1 ULP 程度ずれる)。

テキストの値は有効数字15桁以下なら、隣の倍精度数の最短表記は16桁以上になるので、
元の値が必ず選ばれる(lower→lift→lower で浮動小数点が変わらない。
TestUnitInverseRoundTrip で検査)。
*/
func unitInverse(si, approx float64, conv func(float64) float64) float64 {
	if math.IsNaN(si) || math.IsInf(si, 0) || si == 0 {
		return approx
	}
	best, bestLen, found := approx, 0, false
	x := approx
	for i := 0; i < 4; i++ {
		x = math.Nextafter(x, math.Inf(-1))
	}
	for i := 0; i <= 8; i++ {
		if conv(x) == si {
			n := len(strconv.FormatFloat(x, 'g', -1, 64))
			if !found || n < bestLen || (n == bestLen && math.Abs(x-approx) < math.Abs(best-approx)) {
				best, bestLen, found = x, n, true
			}
		}
		x = math.Nextafter(x, math.Inf(1))
	}
	return best
}
