package eeslism

import (
	"fmt"
	"strings"
)

/*
building_lift.go (InputDocument → Building)

lift はテキスト経路の InputDocument を Building にする。名前による参照を build と
同じ規則(多くは先頭一致、PCM 家具だけは最後の一致、壁体は名前と部位の組)で
ハンドルに解決し、テキストの都合を解決済みの値に直す:

  - ROOM の `<外表面名>:` `(<隣室名>):` ラベルの引き継ぎ → 部位ごとの Exterior / NextRoom
  - ROOM の室レベル `*sfe` の引き継ぎ → 室ごとの PrintSurfaceElements
  - SUNBRK の `type=` の引き継ぎ → 日除けごとの Type
  - RAICH/VENT・RESI・APPL の室ごとの行(同じ室が複数回なら項目ごとに後勝ち)→ Room の欄
  - 単位: 層厚・中空層厚・通気層厚 mm → m、材料の容積比熱 kJ → J

解決できない名前は "?<名前>"(UnresolvedRef)として残し、lower が名前に戻す。

Building で表せない入力は *LiftError で返す(この場合 CLI は Building を経由しない):
同じセクション(TITLE/GDAT/EXSRF/SUNBRK/PCM/WALL/WINDOW/ROOM)の複数回出現、
依存関係に反するセクションの順序(例: ROOM の後の WALL)、VENT/RESI/APPL の未定義の室名。
*/

// LiftError は InputDocument を Building で表せない理由。
type LiftError struct {
	Section string // セクション名
	Msg     string
	// Pos は問題の行(セクション名の行、未定義の室を書いた VENT/RESI/APPL の行、または機器・系統・
	// 制御で表せない値を書いた行: STANK の -S・SYSCMP の -V/-S・-Tinit は表せない語の行、それ以外は
	// その要素・制御の行)の元の入力テキストの行番号(1始まり)。0 は不明(ParseBuilding 以外で作った
	// InputDocument)。
	Pos int

	// code は CLI(テキスト経路)が打ち切るときの終了コード(0 は 1)。構築が同じ入力を C版の
	// 終了コードで止めていたもの(FLI の t= が無い = EXIT_FLIN 等)は、その終了コードを保つ。
	code int
}

// Error は "eeslism: 行 N: セクション を Building で表せません: 説明" を返す(Pos が 0 なら "行 N: " を付けない)。
func (e *LiftError) Error() string {
	if e.Pos > 0 {
		return fmt.Sprintf("eeslism: 行 %d: %s を Building で表せません: %s", e.Pos, e.Section, e.Msg)
	}
	return fmt.Sprintf("eeslism: %s を Building で表せません: %s", e.Section, e.Msg)
}

// liftSectionOrder は Building が表すセクションの、lower が書く順序。
var liftSectionOrder = []string{"TITLE", "GDAT", "EXSRF", "PCM", "WALL", "WINDOW", "SUNBRK",
	"COORDNT", "DIVID", "OBS", "TREE", "POLYGON", "SHDSCHTB", // 日影計算の幾何(building_geometry_lift.go)
	"ROOM", "RESI", "APPL", "VENT",
	"EQPCAT", "SYSCMP", "SYSPTH", "CONTL"}

// liftDeps は「キーのセクションの構築が値のセクションで構築したものを引く」依存関係
// (build が前のセクションで構築された内容を名前で引く、または上書きする。記録用)。
// テキストの順がこれに反しても lift は拒まず、構築はテキストの順に行う(Building.buildOrder)。
var liftDeps = map[string][]string{
	"WALL":   {"PCM"},
	"EQPCAT": {"PCM"}, // STHEAT の PCM=
	"ROOM":   {"EXSRF", "PCM", "WALL", "WINDOW", "SUNBRK"},
	"RESI":   {"ROOM", "GDAT"}, // RESI の comfrt= が GDAT の PMV 出力指定を上書きする
	"APPL":   {"ROOM"},
	"VENT":   {"ROOM"},
	// SYSCMP は室・放射パネル(ROOM・WALL)と機器カタログ(EQPCAT)を名前で引き、
	// SYSPTH は要素(SYSCMP)を、CONTL は要素・経路を引く
	"SYSCMP": {"ROOM", "WALL", "EQPCAT"},
	"SYSPTH": {"SYSCMP", "ROOM"},
	"CONTL":  {"SYSCMP", "SYSPTH", "EXSRF", "ROOM"},
	// COORDNT の BDP は -exs で外表面を名前で引く
	"COORDNT": {"EXSRF"},
}

// liftKind はセクション名を Building のセクション名にする(RAICH は VENT と同じ)。
// Building で表さないセクションなら "".
func liftKind(name string) string {
	switch name {
	case "RAICH":
		return "VENT"
	case "TITLE", "GDAT", "EXSRF", "PCM", "WALL", "WINDOW", "SUNBRK", "ROOM", "RESI", "APPL", "VENT",
		"EQPCAT", "SYSCMP", "SYSPTH", "CONTL",
		"COORDNT", "DIVID", "OBS", "TREE", "POLYGON", "SHDSCHTB":
		return name
	}
	return ""
}

// liftInputDocument は InputDocument を Building にする。
func liftInputDocument(doc *InputDocument) (*Building, error) {
	b := &Building{}
	b.init()
	src := doc.srcPos // DTO の要素 → 元の行(ParseBuilding のときだけ。nil の表は常に 0)

	// --- セクションの出現、Raw の位置、構築の順 ---
	// 同じセクションが2回以上あれば Building は最後のものを表す。前のものは C版と同じく
	// テキストの位置で構築してから後のもので置き換える(構築の順 buildOrder に前のセクションの
	// DTO を残す。前のものの入力エラーもテキストと同じに出る)。VENT・RESI・APPL は何回あっても
	// よい(行ごとに室に加える。構築は最初の位置で1回)。
	last := map[string]int{}
	first := map[string]int{}
	after := ""
	for i := range doc.Sections {
		sec := &doc.Sections[i]
		k := liftKind(sec.Name)
		if k == "" {
			b.Raw = append(b.Raw, RawSection{After: after, Section: *sec})
			continue
		}
		if _, seen := first[k]; !seen {
			first[k] = i
		}
		last[k] = i
		after = k
	}
	// 構築の順(テキストの順)。lower の既定の順と違うとき、または前のセクションがあるときだけ
	// 記録する(Building.buildOrder)。依存先より前に書いたセクションは、C版と同じくその時点で
	// 構築済みのものだけを名前で引く(見つからない参照の扱いも C版と同じ)。
	{
		var steps []buildStep
		superseded := false
		for i := range doc.Sections {
			k := liftKind(doc.Sections[i].Name)
			switch {
			case k == "":
			case k == "VENT" || k == "RESI" || k == "APPL":
				if first[k] == i {
					steps = append(steps, buildStep{kind: k})
				}
			case last[k] == i:
				steps = append(steps, buildStep{kind: k})
			default:
				steps = append(steps, buildStep{kind: k, sec: &doc.Sections[i]})
				superseded = true
			}
		}
		var canon []string
		for _, k := range liftSectionOrder {
			if _, ok := last[k]; ok {
				canon = append(canon, k)
			}
		}
		same := len(steps) == len(canon)
		for i := 0; same && i < len(steps); i++ {
			same = steps[i].kind == canon[i]
		}
		if superseded || !same {
			b.buildOrder = steps
		}
	}

	// --- スケジュール ---
	liftSchedules(b, doc.Schtb, doc.Schnm, src)
	if doc.Week != nil {
		w := *doc.Week
		b.WeekStart = &w
		b.setPos(b.WeekStart, src[doc.Week])
	}

	// --- 依存関係の順に各セクション ---
	find := func(k string) *InputSection { // 同じセクションが2回以上あれば最後のもの
		if i, ok := last[k]; ok {
			return &doc.Sections[i]
		}
		return nil
	}
	if s := find("TITLE"); s != nil {
		b.Title = titleFromC(s.Title)
		b.titleC = s.Title
	}
	if s := find("GDAT"); s != nil && s.Gdat != nil {
		b.Run = cloneRunOptions(s.Gdat)
		b.setPos(b.Run, src[s])
		if b.Run.Run != nil {
			b.setPos(b.Run.Run, src[s.Gdat.Run])
		}
	}
	if s := find("EXSRF"); s != nil && s.Exsrf != nil {
		liftExsrf(b, s.Exsrf, src)
		b.setPosIfNone(b.Exterior, src[s])
	}
	if s := find("PCM"); s != nil && s.PCM != nil {
		liftPCM(b, s.PCM, src)
	}
	if s := find("WALL"); s != nil && s.Wall != nil {
		liftWall(b, s.Wall, s.WallCatalog, src)
	}
	if s := find("WINDOW"); s != nil && s.Window != nil {
		liftWindow(b, s.Window, src)
	}
	if s := find("SUNBRK"); s != nil && s.Sunbrk != nil {
		liftSunbrk(b, s.Sunbrk, src)
	}
	// 日影計算の幾何(building_geometry_lift.go)。部位の rmp= が受照面を引くので ROOM より前
	liftGeometry(b, find, src)
	var curtains []pendingCurtain
	if s := find("ROOM"); s != nil && s.Room != nil {
		curtains = liftRoom(b, s.Room, src)
	}
	for i := range doc.Sections {
		sec := &doc.Sections[i]
		var err error
		switch liftKind(sec.Name) {
		case "VENT":
			if sec.Vent != nil {
				err = liftVent(b, sec.Vent, src)
			}
		case "RESI":
			if sec.Resi != nil {
				err = liftResi(b, sec.Resi, src)
			}
		case "APPL":
			if sec.Appl != nil {
				err = liftAppl(b, sec.Appl, src)
			}
		}
		if err != nil {
			return nil, err
		}
	}

	// --- 機器・系統・制御(building_system_lift.go) ---
	b.assignPanelIDs()
	if err := liftSystem(b, find("EQPCAT"), find("SYSCMP"), find("SYSPTH"), find("CONTL"), src); err != nil {
		return nil, err
	}
	// カーテンの条件式は要素・経路も引く(ctlvptr)ので、機器・系統を読んだ後に解決する
	b.liftCurtains(curtains)
	return b, nil
}

// pendingCurtain は名前の解決を機器・系統の lift の後に回したカーテンの条件式。
type pendingCurtain struct {
	curtain *Curtain
	text    string
}

// liftCurtains はカーテンの条件式を Condition にする。読んだテキストも残す(Curtain.conditionText)。
func (b *Building) liftCurtains(curtains []pendingCurtain) {
	for _, c := range curtains {
		c.curtain.Condition = b.liftCondition(parseContlCond(c.text))
		c.curtain.text = c.text
		c.curtain.textCode = c.curtain.conditionCode(b.refs())
	}
}

// ---------------------------------------------------------------------------
// 名前解決
// ---------------------------------------------------------------------------

// resolveName は coll の中で名前が name の最初の要素の ID を返す。無ければ "?name"。
func resolveName[T any, ID ~string](c *Collection[T, ID], name string) ID {
	if id, ok := c.IDByName(name); ok {
		return id
	}
	return ID(UnresolvedRef(name))
}

// valueRef は「設定値スケジュール名または内部変数名」を ValueRef にする
// (schdlValPtr と同じく、1日の設定値スケジュール → 年間スケジュールの順に探す)。
func (b *Building) valueRef(name string) ValueRef {
	if id, ok := b.scheduleByName(name); ok {
		return ValueRef{Schedule: id}
	}
	return ValueRef{Expr: name}
}

func (b *Building) valueRefPtr(name string) *ValueRef {
	if name == "" {
		return nil
	}
	v := b.valueRef(name)
	return &v
}

// scheduleByName は SCHDL.Sch の並び(1日の設定値スケジュール、年間スケジュール)で
// 最初に名前が一致するものを返す(idsch と同じ)。
func (b *Building) scheduleByName(name string) (ScheduleID, bool) {
	if id, ok := b.DaySchedules.IDByName(name); ok {
		return id, true
	}
	return b.Schedules.IDByName(name)
}

// switchByName は SCHDL.Scw の並び(1日の切替スケジュール、年間)で最初に一致するもの。
func (b *Building) switchByName(name string) (SwitchID, bool) {
	if id, ok := b.DaySwitches.IDByName(name); ok {
		return id, true
	}
	return b.SwitchSchedules.IDByName(name)
}

// ---------------------------------------------------------------------------
// セクションごと
// ---------------------------------------------------------------------------

// src は DTO の要素 → 元の行(InputDocument.srcPos。nil なら位置を記録しない)。以下の liftXxx も同じ。
func liftSchedules(b *Building, tb *SchtbInput, nm *SchnmInput, src posTable) {
	if tb != nil {
		for i, s := range tb.Seasons {
			addAt(b, &b.Seasons, Season{Name: s.Name, Periods: append([]SeasonPeriod(nil), s.Periods...)}, src[&tb.Seasons[i]])
		}
		for i, w := range tb.Weekdays {
			addAt(b, &b.WeekdaySets, WeekdaySet{Name: w.Name, Days: append([]string(nil), w.Days...)}, src[&tb.Weekdays[i]])
		}
		for i, d := range tb.ValueSchedules {
			addAt(b, &b.DaySchedules, DaySchedule{Name: d.Name, Periods: append([]DayValuePeriod(nil), d.Periods...)}, src[&tb.ValueSchedules[i]])
		}
		for i, d := range tb.SwitchSchedules {
			addAt(b, &b.DaySwitches, DaySwitch{Name: d.Name, Periods: append([]DaySwitchPeriod(nil), d.Periods...)}, src[&tb.SwitchSchedules[i]])
		}
	}
	if nm == nil {
		return
	}
	for di, def := range nm.Schedules {
		line := src[&nm.Schedules[di]]
		switch def.Kind {
		case SchnmValue:
			s := Schedule{Name: def.Name}
			for _, e := range def.Entries {
				var se ScheduleEntry
				if e.Day != "" {
					se.Day = resolveName(&b.DaySchedules, e.Day)
				}
				if e.Season != "" {
					se.Season = resolveName(&b.Seasons, e.Season)
				}
				if e.Weekday != "" {
					se.Weekdays = resolveName(&b.WeekdaySets, e.Weekday)
				}
				s.Entries = append(s.Entries, se)
			}
			s.seq = di + 1
			addAt(b, &b.Schedules, s, line)
		case SchnmSwitch:
			s := SwitchSchedule{Name: def.Name}
			for _, e := range def.Entries {
				var se SwitchEntry
				if e.Day != "" {
					se.Day = resolveName(&b.DaySwitches, e.Day)
				}
				if e.Season != "" {
					se.Season = resolveName(&b.Seasons, e.Season)
				}
				if e.Weekday != "" {
					se.Weekdays = resolveName(&b.WeekdaySets, e.Weekday)
				}
				s.Entries = append(s.Entries, se)
			}
			s.seq = di + 1
			addAt(b, &b.SwitchSchedules, s, line)
		}
	}
}

func (b *Building) liftAlo(a AloSpec) ExteriorAlo {
	out := ExteriorAlo{Kind: a.Kind, Value: a.Value}
	if a.Kind == AloSpecName {
		out.Ref = b.valueRefPtr(a.Name)
		if out.Ref == nil {
			out.Ref = &ValueRef{}
		}
	}
	return out
}

func liftExsrf(b *Building, in *ExsrfInput, src posTable) {
	b.Exterior = &ExteriorDefaults{Alo: b.liftAlo(in.AloDefault), GroundReflectance: in.GroundReflectance}
	b.setPos(b.Exterior, src[in])
	for i, sf := range in.Surfaces {
		e := ExteriorSurface{
			Name:              sf.Name,
			Azimuth:           ExteriorAzimuth{Kind: sf.Azimuth.Kind, Degrees: sf.Azimuth.Degrees},
			Tilt:              cloneF(sf.Tilt),
			GroundReflectance: cloneF(sf.GroundReflectance),
			Alo:               b.liftAlo(sf.Alo),
			GroundDepth:       cloneF(sf.GroundDepth),
			SoilDiffusivity:   cloneF(sf.SoilDiffusivity),
		}
		if sf.Azimuth.Kind == AzimuthRelative {
			// buildExsrf は自分より前に定義された外表面だけを探す(今ある要素がそれ)
			e.Azimuth.Ref = resolveName(&b.ExteriorSurfaces, sf.Azimuth.Ref)
		}
		addAt(b, &b.ExteriorSurfaces, e, src[&in.Surfaces[i]])
	}
}

func liftPCM(b *Building, in *PCMInput, src posTable) {
	b.PCMTables = append([]PCMTable(nil), in.Tables...)
	for i, d := range in.PCMs {
		addAt(b, &b.PCMs, PhaseChangeMaterial{PCMDef: clonePCMDef(d)}, src[&in.PCMs[i]])
	}
}

func liftWindow(b *Building, in *WindowInput, src posTable) {
	for i, d := range in.Windows {
		addAt(b, &b.Windows, Window{WindowDef: cloneWindowDef(d)}, src[&in.Windows[i]])
	}
}

func liftWall(b *Building, in *WallInput, catalog []WallMaterial, src posTable) {
	// buildWall の材料リストと同じ並び(DTO 内蔵 → カタログ)
	for i, m := range in.Materials {
		addAt(b, &b.Materials, Material{Name: m.Code, Conductivity: m.Cond, VolumetricHeatCapacity: croToSI(m.Cro)}, src[&in.Materials[i]])
	}
	for i, m := range catalog {
		addAt(b, &b.Materials, Material{Name: m.Code, Conductivity: m.Cond, VolumetricHeatCapacity: croToSI(m.Cro)}, src[&catalog[i]])
	}
	for wi, wd := range in.Walls {
		w := Wall{
			Kind: wd.Ble, Name: wd.Name,
			Ei: cloneF(wd.Ei), Eo: cloneF(wd.Eo), As: cloneF(wd.As), Tnxt: cloneF(wd.Tnxt),
			CollectorType: wd.ColType, Tra: cloneF(wd.Tra), Ksu: cloneF(wd.Ksu), Ksd: cloneF(wd.Ksd),
			Ru: cloneF(wd.Ru), Rd: cloneF(wd.Rd), Fcu: cloneF(wd.Fcu), Fcd: cloneF(wd.Fcd),
			Kc: cloneF(wd.Kc), Esu: cloneF(wd.Esu), Esd: cloneF(wd.Esd), Eg: cloneF(wd.Eg),
			Eb: cloneF(wd.Eb), Ag: cloneF(wd.Ag),
			GapThickness:      mmToM(wd.Ta),
			AirLayerThickness: mmToM(wd.AirLayerThickness),
			KHD:               cloneF(wd.KHD), KPD: cloneF(wd.KPD), KPM: cloneF(wd.KPM), KPA: cloneF(wd.KPA),
			EffInv: cloneF(wd.EffInv), Apmax: cloneF(wd.Apmax), Ap: cloneF(wd.Ap), Rcoloff: cloneF(wd.Rcoloff),
		}
		for _, l := range wallLayersIndoorFirst(wd.Ble, wd.Layers) {
			ly := Layer{Panel: l.Panel, PanelEfficiency: cloneF(l.PanelEfficiency),
				Thickness: mmToM(l.Thickness), Divisions: cloneI(l.Divisions), textMM: cloneF(l.Thickness)}
			if !l.Panel {
				ly.Material = resolveName(&b.Materials, l.Code)
			}
			if l.PCM != nil {
				ly.PCM = &LayerPCM{PCM: resolveName(&b.PCMs, l.PCM.Name), Rate: l.PCM.Rate}
			}
			w.Layers = append(w.Layers, ly)
		}
		addAt(b, &b.Walls, w, src[&in.Walls[wi]])
	}
}

// wallLayersIndoorFirst はテキストの層の並びを室内側からの並びにする
// (屋根 R・天井 c はテキストでは外側から書く。buildWall と同じ反転)。
// 反転は自分自身の逆なので lower も同じ関数を使う。
func wallLayersIndoorFirst[L any](ble string, layers []L) []L {
	if ble == "" || (ble[0] != 'R' && ble[0] != 'c') {
		return layers
	}
	out := make([]L, len(layers))
	for j := range layers {
		out[j] = layers[len(layers)-1-j]
	}
	return out
}

func liftSunbrk(b *Building, in *SunbrkInput, src posTable) {
	typ := "" // C版の type の引き継ぎ(buildSunbrk の Type と同じ)
	for i, sd := range in.Sunbreaks {
		t := typ
		if sd.Type != "" || sd.Reverse {
			switch sd.Type {
			case SunbrkTypeH, SunbrkTypeHL, SunbrkTypeS, SunbrkTypeSL, SunbrkTypeK:
				typ = sd.Type
			}
			// 書かれたタイプはそのまま(不正なタイプ・`type=-` は Validate が拒み、テキスト経路では
			// buildSunbrk が C版と同じ警告を出して直前のタイプを引き継ぐ)
			t = sd.Type
		}
		addAt(b, &b.Sunbreaks, Sunbreak{
			Name: sd.Name, Type: t, Reverse: sd.Reverse,
			WindowHeight: cloneF(sd.WindowHeight), WindowWidth: cloneF(sd.WindowWidth),
			Depth: cloneF(sd.Depth), Top: cloneF(sd.Top), Bottom: cloneF(sd.Bottom),
			Left: cloneF(sd.Left), Right: cloneF(sd.Right),
		}, src[&in.Sunbreaks[i]])
	}
}

// surfaceUsesExsLabel は部位の種類が外表面ラベルを使うか(外壁・屋根・外気床・窓)。
func surfaceUsesExsLabel(kind string) bool {
	return kind != "" && strings.ContainsRune("ERFW", rune(kind[0]))
}

// surfaceUsesNextRoomLabel は隣室ラベルを使うか(内壁・天井・内部床で隣室温度係数が未指定か負)。
func surfaceUsesNextRoomLabel(kind string, coef *float64) bool {
	return kind != "" && strings.ContainsRune("icf", rune(kind[0])) && (coef == nil || *coef < 0.0)
}

// wallKindMatches は部位 surfKind が部位 wallKind の壁体を名前で参照できるか
// (buildRoom と同じ。床 f と天井 c は相互に参照可)。
func wallKindMatches(wallKind, surfKind string) bool {
	w, s := byte(0), byte(0)
	if wallKind != "" {
		w = wallKind[0]
	}
	if surfKind != "" {
		s = surfKind[0]
	}
	return w == s || (w == 'f' && s == 'c') || (w == 'c' && s == 'f')
}

// wallByName は buildRoom と同じく名前と部位が合う最初の壁体を返す。
func (b *Building) wallByName(name, surfKind string) (WallID, bool) {
	for _, w := range b.Walls.items {
		if w.Name == name && wallKindMatches(w.Kind, surfKind) {
			return w.ID, true
		}
	}
	return "", false
}

func liftRoom(b *Building, in *RoomInput, src posTable) (curtains []pendingCurtain) {
	// 隣室の参照のため室を先に全部登録する
	ids := make([]RoomID, len(in.Rooms))
	for i, rd := range in.Rooms {
		ids[i] = addAt(b, &b.Rooms, Room{Name: rd.Name}, src[&in.Rooms[i]])
	}
	roomRef := func(name string) RoomID {
		if name == "" {
			return ""
		}
		return resolveName(&b.Rooms, name)
	}

	var dexsname, dnxrname string // ラベルの引き継ぎ(buildRoom と同じ)
	sfemark := false
	for i := range in.Rooms {
		rd := &in.Rooms[i]
		r := b.Rooms.Get(ids[i])
		r.Volume = cloneF(rd.Volume)
		r.HeatCapacity = cloneF(rd.HeatCapacity)
		r.MoistCapacity = cloneF(rd.MoistCapacity)
		r.FloorSolarRatio = b.valueRefPtr(rd.FloorSolarRatio)
		r.FurnitureSolarRatio = b.valueRefPtr(rd.FurnitureSolarRatio)
		r.Alc = b.valueRefPtr(rd.Alc)
		r.MCAP = b.valueRefPtr(rd.MCAP)
		r.CM = b.valueRefPtr(rd.CM)
		r.OTcWeight = b.valueRefPtr(rd.OTcWeight)
		if rd.PCMFurn != nil {
			// buildRoom は最後に一致した PCM を使う
			id := PCMID(UnresolvedRef(rd.PCMFurn.Name))
			for _, p := range b.PCMs.items {
				if p.Name == rd.PCMFurn.Name {
					id = p.ID
				}
			}
			r.PCMFurniture = &PCMFurniture{PCM: id, Volume: rd.PCMFurn.Mass}
		}
		if rd.FormFactorN != nil {
			r.FormFactors = &FormFactors{N: *rd.FormFactorN, Values: append([]float64(nil), rd.FormFactors...)}
		}
		r.Rsrnx = rd.Rsrnx
		r.PrintSurface = rd.PrintSurface
		r.PrintHeatGain = rd.PrintHeatGain
		if rd.PrintSurfaceElements {
			sfemark = true
		}
		r.PrintSurfaceElements = sfemark

		for si := range rd.Surfaces {
			sd := &rd.Surfaces[si]
			if sd.ExsLabel != "" {
				dexsname = sd.ExsLabel
			}
			if sd.NextRoomLabel != "" {
				dnxrname = sd.NextRoomLabel
			}
			s := &Surface{
				Kind:          sd.Ble,
				Area:          cloneF(sd.Area),
				NextRoomCoef:  cloneF(sd.NextRoomCoef),
				Tnxt:          cloneF(sd.Tnxt),
				Alc:           b.valueRefPtr(sd.Alc),
				Alr:           b.valueRefPtr(sd.Alr),
				Fsol:          b.valueRefPtr(sd.Fsol),
				ElementName:   sd.PanelName,
				ShadingFace:   b.faceRefByName(sd.RmpName),
				PVCap:         cloneF(sd.PVCap),
				Wsu:           cloneF(sd.Wsu),
				Wsd:           cloneF(sd.Wsd),
				Ndiv:          cloneI(sd.Ndiv),
				PrintWallTemp: sd.PrintWallTemp,
				PrintShadow:   sd.PrintShadow,
			}
			if sd.WallName != "" {
				if id, ok := b.wallByName(sd.WallName, sd.Ble); ok {
					s.Wall = id
				} else {
					s.Wall = WallID(UnresolvedRef(sd.WallName))
				}
			}
			for _, wr := range sd.Windows {
				s.Windows = append(s.Windows, WindowUse{Mark: wr.Mark, Window: resolveName(&b.Windows, wr.Name)})
			}
			if c := sd.Curtain; c != nil {
				s.Curtain = &Curtain{Window: resolveName(&b.Windows, c.WindowName),
					InitialResistance: c.WindowsBefore == len(sd.Windows)}
				curtains = append(curtains, pendingCurtain{s.Curtain, c.Condition})
			}
			// 外表面: e= があればそれ。外壁・屋根・外気床・窓で e= が無い(見つからない)ならラベル
			if sd.ExsName != "" {
				if id, ok := b.ExteriorSurfaces.IDByName(sd.ExsName); ok {
					s.Exterior = id
					s.exteriorByE = true
				} else if !surfaceUsesExsLabel(sd.Ble) || b.ExteriorSurfaces.Len() == 0 {
					s.Exterior = ExteriorID(UnresolvedRef(sd.ExsName))
					s.exteriorByE = true
				}
			}
			if s.Exterior == "" && surfaceUsesExsLabel(sd.Ble) {
				s.Exterior = resolveName(&b.ExteriorSurfaces, dexsname)
			}
			if sd.SunbrkName != "" {
				s.Sunbreak = resolveName(&b.Sunbreaks, sd.SunbrkName)
			}
			// 隣室: 内壁・天井・内部床で c= が無ければラベル、それ以外は r=
			if surfaceUsesNextRoomLabel(sd.Ble, sd.NextRoomCoef) {
				s.NextRoom = roomRef(dnxrname)
			} else {
				s.NextRoom = roomRef(sd.NextRoomName)
			}
			if sd.WindowSwitchName != "" {
				if id, ok := b.switchByName(sd.WindowSwitchName); ok {
					s.WindowSwitch = id
				} else {
					s.WindowSwitch = SwitchID(UnresolvedRef(sd.WindowSwitchName))
				}
			}
			b.setPos(s, src[sd]) // ラベルの引き継ぎで明示した外表面・隣室も、この部位の行
			r.Surfaces = append(r.Surfaces, s)
		}
	}
	return curtains
}

// roomForLine は VENT/RESI/APPL の行の室名を室にする(idroom と同じく最初の一致)。
// line はその行の元の入力テキストの行番号(*LiftError の Pos)。
func (b *Building) roomForLine(section, name string, line int) (*Room, error) {
	if r := b.Rooms.ByName(name); r != nil {
		return r, nil
	}
	return nil, &LiftError{Section: section, Msg: fmt.Sprintf("室 %q が ROOM にありません", name), Pos: line}
}

func liftVent(b *Building, in *VentInput, src posTable) error {
	for i := range in.Rooms {
		line := src[&in.Rooms[i]]
		r, err := b.roomForLine("VENT", in.Rooms[i].RoomName, line)
		if err != nil {
			return err
		}
		liftVentRow(b, r, &in.Rooms[i], line)
	}
	liftInterRoomVents(b, in, src)
	return nil
}

// liftVentRow は VENT の1行を室 r の換気にする(同じ室の行が複数あれば項目ごとに後勝ち)。
func liftVentRow(b *Building, r *Room, vd *VentDef, line int) {
	if r.Ventilation == nil {
		r.Ventilation = &Ventilation{}
	}
	b.setPosIfNone(r.Ventilation, line)
	if vd.Vent != nil {
		r.Ventilation.Outdoor = &AirFlow{Rate: vd.Vent.Rate, Schedule: b.valueRef(vd.Vent.ScheduleName)}
		b.setPos(r.Ventilation.Outdoor, line)
	}
	if vd.Inf != nil {
		r.Ventilation.Infiltration = &AirFlow{Rate: vd.Inf.Rate, Schedule: b.valueRef(vd.Inf.ScheduleName)}
		b.setPos(r.Ventilation.Infiltration, line)
	}
}

func liftInterRoomVents(b *Building, in *VentInput, src posTable) {
	for i, d := range in.InterRooms {
		v := InterRoomVent{Room1: resolveName(&b.Rooms, d.RoomName1), Room2: resolveName(&b.Rooms, d.RoomName2)}
		if id, ok := b.scheduleByName(d.ScheduleName); ok {
			v.Schedule = id
		} else {
			v.Schedule = ScheduleID(UnresolvedRef(d.ScheduleName))
		}
		addAt(b, &b.InterRoomVents, v, src[&in.InterRooms[i]])
	}
}

func liftResi(b *Building, in *ResiInput, src posTable) error {
	for i := range in.Rooms {
		line := src[&in.Rooms[i]]
		r, err := b.roomForLine("RESI", in.Rooms[i].RoomName, line)
		if err != nil {
			return err
		}
		liftResiRow(b, r, &in.Rooms[i], line)
	}
	return nil
}

// liftResiRow は RESI の1行を室 r の居住者にする(同じ室の行が複数あれば項目ごとに後勝ち)。
func liftResiRow(b *Building, r *Room, rd *ResiDef, line int) {
	if r.Occupants == nil {
		r.Occupants = &Occupants{}
	}
	b.setPosIfNone(r.Occupants, line)
	if h := rd.Human; h != nil {
		r.Occupants.Human = &Human{Count: h.Count, Occupancy: b.valueRef(h.OccupancyScheduleName),
			WorkLevel: b.valueRef(h.WorkLevelScheduleName)}
		b.setPos(r.Occupants.Human, line)
	}
	if c := rd.Comfort; c != nil {
		r.Occupants.Comfort = &Comfort{Met: b.valueRef(c.MetScheduleName), Clo: b.valueRef(c.CloScheduleName),
			WindVelocity: b.valueRef(c.WindVelocityScheduleName)}
		b.setPos(r.Occupants.Comfort, line)
	}
}

func liftAppl(b *Building, in *ApplInput, src posTable) error {
	for i := range in.Rooms {
		line := src[&in.Rooms[i]]
		r, err := b.roomForLine("APPL", in.Rooms[i].RoomName, line)
		if err != nil {
			return err
		}
		liftApplRow(b, r, &in.Rooms[i], line)
	}
	return nil
}

// liftApplRow は APPL の1行を室 r の機器にする(同じ室の行が複数あれば項目ごとに後勝ち)。
func liftApplRow(b *Building, r *Room, ad *ApplDef, line int) {
	if r.Appliances == nil {
		r.Appliances = &Appliances{}
	}
	a := r.Appliances
	b.setPosIfNone(a, line)
	if l := ad.Light; l != nil {
		a.Light = &Light{Power: l.Value, Type: l.Type, Schedule: b.valueRef(l.ScheduleName)}
		b.setPos(a.Light, line)
	}
	if s := ad.SensibleHeat; s != nil {
		a.Sensible = &SensibleHeat{Convective: s.Convective, Radiative: s.Radiative, Schedule: b.valueRef(s.ScheduleName)}
		b.setPos(a.Sensible, line)
	}
	if l := ad.LatentHeat; l != nil {
		a.Latent = &Load{Value: l.Value, Schedule: b.valueRef(l.ScheduleName)}
		b.setPos(a.Latent, line)
	}
	if l := ad.Electricity; l != nil {
		a.Electricity = &Load{Value: l.Value, Schedule: b.valueRef(l.ScheduleName)}
		b.setPos(a.Electricity, line)
	}
	if l := ad.Gas; l != nil {
		a.Gas = &Load{Value: l.Value, Schedule: b.valueRef(l.ScheduleName)}
		b.setPos(a.Gas, line)
	}
}

// ---------------------------------------------------------------------------
// 複製の補助
// ---------------------------------------------------------------------------

func cloneF(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneI(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneMD(p *MonthDay) *MonthDay {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneRunOptions(in *RunOptions) *RunOptions {
	out := *in
	if r := in.Run; r != nil {
		rr := RunSpec{
			WarmupStart: cloneMD(r.WarmupStart), Start: cloneMD(r.Start), End: cloneMD(r.End),
			Periodic: cloneMD(r.Periodic), RepeatDays: cloneI(r.RepeatDays), TimeStep: cloneI(r.TimeStep),
			StartTime: cloneI(r.StartTime), MaxIterate: cloneI(r.MaxIterate), InitialTemp: cloneF(r.InitialTemp),
		}
		out.Run = &rr
	}
	if in.Print.Days != nil {
		out.Print.Days = make([]PrintDay, len(in.Print.Days))
		for i, d := range in.Print.Days {
			out.Print.Days[i] = PrintDay{Start: d.Start, End: cloneMD(d.End)}
		}
	}
	return &out
}

func clonePCMDef(d PCMDef) PCMDef {
	out := d
	out.Ql, out.Condl, out.Conds = cloneF(d.Ql), cloneF(d.Condl), cloneF(d.Conds)
	out.Crol, out.Cros, out.Ts, out.Tl, out.Tp = cloneF(d.Crol), cloneF(d.Cros), cloneF(d.Ts), cloneF(d.Tl), cloneF(d.Tp)
	out.Ctype, out.DivTemp = cloneI(d.Ctype), cloneI(d.DivTemp)
	out.MinTempChange, out.NWeight, out.IterateJudge = cloneF(d.MinTempChange), cloneF(d.NWeight), cloneF(d.IterateJudge)
	if d.Params != nil {
		p := *d.Params
		p.A, p.B, p.C, p.D, p.E, p.F = cloneF(p.A), cloneF(p.B), cloneF(p.C), cloneF(p.D), cloneF(p.E), cloneF(p.F)
		p.CapB, p.CapT, p.Bs, p.Bl, p.Skew, p.Omega = cloneF(p.CapB), cloneF(p.CapT), cloneF(p.Bs), cloneF(p.Bl), cloneF(p.Skew), cloneF(p.Omega)
		out.Params = &p
	}
	return out
}

func cloneWindowDef(d WindowDef) WindowDef {
	out := d
	out.SolarTransmittance, out.AbsorbedSolarGain = cloneF(d.SolarTransmittance), cloneF(d.AbsorbedSolarGain)
	out.ThermalResistance, out.Ei, out.Eo = cloneF(d.ThermalResistance), cloneF(d.Ei), cloneF(d.Eo)
	return out
}
