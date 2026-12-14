/*
building_build.go (buildModel の構築元。Go 独自)

buildModel は Building の型から直接 Model を構築する
(doc/library_api_design.md「buildModel の Building 直受け(段階②)」)。

	テキスト(CLI・EntryContext): テキスト ─parse→ InputDocument ─lift→ Building ─buildXxx(b)→ Model
	Run:                          Building ─Validate→ Building ─buildXxx(b)→ Model

構築処理 buildXxx(b *Building, ...) はセクションごとに1つだけで、両方の経路が共有する。

構築は参照を名前に戻してから、C版と同じ規則で内部モデルを名前で引く(refs)。未解決の参照
("?名前")はその名前のまま引くので、C版と同じ入力エラーになる。Validate を通った Building は
名前が重複しないので、名前で引いても ID と同じ要素になる。

C版の関数名の読み込み関数(Exsfdata・Walldata 等。テスト用)は、そのセクションの DTO だけを
lift した Building(liftedSection)から構築する。
*/
package eeslism

import (
	"encoding/json"
	"slices"
	"sort"
)

// hasSection は Building にセクション k(liftSectionOrder の名前)があるか。lower はあるセクション
// だけを書き、buildModel はあるセクションだけを構築する。
func (b *Building) hasSection(k string) bool {
	switch k {
	case "TITLE":
		return b.Title != ""
	case "GDAT":
		return b.Run != nil
	case "EXSRF":
		return b.Exterior != nil || b.ExteriorSurfaces.Len() > 0
	case "PCM":
		return b.PCMs.Len() > 0 || len(b.PCMTables) > 0
	case "WALL":
		return b.Walls.Len() > 0
	case "WINDOW":
		return b.Windows.Len() > 0
	case "SUNBRK":
		return b.Sunbreaks.Len() > 0
	case "ROOM":
		return b.Rooms.Len() > 0
	case "RESI":
		for _, r := range b.Rooms.items {
			if r.Occupants != nil {
				return true
			}
		}
		return false
	case "APPL":
		for _, r := range b.Rooms.items {
			if r.Appliances != nil {
				return true
			}
		}
		return false
	case "VENT":
		for _, r := range b.Rooms.items {
			if r.Ventilation != nil {
				return true
			}
		}
		return b.InterRoomVents.Len() > 0
	case "EQPCAT":
		return len(b.catalogs()) > 0 || b.Compressors.Len() > 0 || len(b.PumpFanCurves) > 0
	case "SYSCMP":
		// 室の要素(SYSCMP)と室の結線(SYSPTH の Roomelm)は機器が無くても必要
		return b.Rooms.Len() > 0 || b.Components.Len() > 0
	case "SYSPTH":
		return b.Rooms.Len() > 0 || b.SystemPaths.Len() > 0
	case "CONTL":
		return b.Controls.Len() > 0
	case "DIVID":
		return b.ShadowOptions != nil
	case "COORDNT":
		return b.Facades.Len() > 0
	case "OBS":
		return b.Obstacles.Len() > 0
	case "TREE":
		return b.Trees.Len() > 0
	case "POLYGON":
		return b.Polygons.Len() > 0
	case "SHDSCHTB":
		return b.ShadingSchedules.Len() > 0
	}
	return false
}

// buildStep は構築の順の1つ(Building.buildOrder)。sec が nil なら Building のセクション kind、
// nil でなければ同じセクションが2回以上あるテキストの前のセクション(後のもので置き換わる)の DTO で、
// 構築の時点でそのセクションだけを lift して構築する(liftedSection。C版と同じくテキストの位置で
// 構築し、入力エラーもテキストと同じに出る)。
type buildStep struct {
	kind string
	sec  *InputSection
}

// sectionOrder は構築(buildModel)・lower の順(liftSectionOrder の名前。Building に無いものも含む)。
// 既定は liftSectionOrder。テキストから lift した Building でテキストの順が既定と違えばテキストの順
// (buildOrder)で、そこに無いセクションは既定の順の直前のセクションの後に置く。
func (b *Building) sectionOrder() []buildStep {
	var order []buildStep
	if b.buildOrder == nil {
		for _, k := range liftSectionOrder {
			order = append(order, buildStep{kind: k})
		}
		return order
	}
	order = slices.Clone(b.buildOrder)
	index := func(k string) int {
		return slices.IndexFunc(order, func(s buildStep) bool { return s.kind == k && s.sec == nil })
	}
	for i, k := range liftSectionOrder {
		if index(k) >= 0 {
			continue
		}
		at := 0
		for j := i - 1; j >= 0; j-- {
			if p := index(liftSectionOrder[j]); p >= 0 {
				at = p + 1
				break
			}
		}
		order = slices.Insert(order, at, buildStep{kind: k})
	}
	return order
}

// titleText は C版の形の題目(Simc.Title・TITLE セクション)。読んだ題目から Title が変わっていなければ
// 読んだ C版の形、変わっていれば cTitleText と同じ形(titleToC)。
func (b *Building) titleText() string {
	if b.titleC != "" && titleFromC(b.titleC) == b.Title {
		return b.titleC
	}
	return titleToC(b.Title)
}

// liftedSchedules は SCHTB・SCHNM の DTO だけを lift した Building(Schtable・Schdata・テスト用。
// nil のものは無いものとする)。
func liftedSchedules(tb *SchtbInput, nm *SchnmInput) *Building {
	b := &Building{}
	b.init()
	liftSchedules(b, tb, nm, nil)
	return b
}

// annualScheduleDefs は年間の設定値・切替スケジュールを、構築する順に名前の形で返す(buildSchnm)。
// lift した Building(すべてに SCHNM での並びがある)はテキストの順、それ以外は設定値 → 切替の順
// (lower が書く順)。
func (b *Building) annualScheduleDefs() []AnnualScheduleDef {
	refs := b.refs()
	type item struct {
		def AnnualScheduleDef
		seq int
	}
	var items []item
	textOrder := true
	for _, s := range b.Schedules.items {
		def := AnnualScheduleDef{Kind: SchnmValue, Name: s.Name}
		for _, e := range s.Entries {
			def.Entries = append(def.Entries, AnnualScheduleEntry{
				Day: refs.dayScheduleName(e.Day), Season: refs.seasonName(e.Season), Weekday: refs.weekdayName(e.Weekdays)})
		}
		items = append(items, item{def, s.seq})
		textOrder = textOrder && s.seq > 0
	}
	for _, s := range b.SwitchSchedules.items {
		def := AnnualScheduleDef{Kind: SchnmSwitch, Name: s.Name}
		for _, e := range s.Entries {
			def.Entries = append(def.Entries, AnnualScheduleEntry{
				Day: refs.daySwitchName(e.Day), Season: refs.seasonName(e.Season), Weekday: refs.weekdayName(e.Weekdays)})
		}
		items = append(items, item{def, s.seq})
		textOrder = textOrder && s.seq > 0
	}
	if textOrder {
		sort.SliceStable(items, func(i, j int) bool { return items[i].seq < items[j].seq })
	}
	defs := make([]AnnualScheduleDef, len(items))
	for i, it := range items {
		defs[i] = it.def
	}
	return defs
}

// liftedSection は sec だけを lift した Building を返す(C版の関数名の読み込み関数 Exsfdata 等と
// DTO の単体テスト用。buildModel の経路ではない)。他のセクションへの参照は未解決の "?名前" になる。
// exs は ROOM のときの構築済みの外表面(C版 Roomdata と同じく、e= の外表面が無ければラベルの外表面を使う)。
func liftedSection(sec *InputSection, exs []*EXSF) *Building {
	b := &Building{}
	b.init()
	switch sec.Name {
	case "EXSRF":
		liftExsrf(b, sec.Exsrf, nil)
	case "PCM":
		liftPCM(b, sec.PCM, nil)
	case "WINDOW":
		liftWindow(b, sec.Window, nil)
	case "SUNBRK":
		liftSunbrk(b, sec.Sunbrk, nil)
	case "WALL":
		liftWall(b, sec.Wall, sec.WallCatalog, nil)
	case "ROOM":
		for _, e := range exs {
			b.ExteriorSurfaces.Add(ExteriorSurface{Name: e.Name})
		}
		b.liftCurtains(liftRoom(b, sec.Room, nil))
	// VENT・RESI・APPL は室の属性なので、行ごとに仮の室(行の室名)を作ってそこに lift する。
	// 同じ室の行もまとめないので、構築は C版と同じく行の順に室を引く(未定義の室は構築が
	// 入力エラーにする)。
	case "RAICH", "VENT":
		for i := range sec.Vent.Rooms {
			liftVentRow(b, b.rowRoom(sec.Vent.Rooms[i].RoomName), &sec.Vent.Rooms[i], 0)
		}
		liftInterRoomVents(b, sec.Vent, nil)
	case "RESI":
		for i := range sec.Resi.Rooms {
			liftResiRow(b, b.rowRoom(sec.Resi.Rooms[i].RoomName), &sec.Resi.Rooms[i], 0)
		}
	case "APPL":
		for i := range sec.Appl.Rooms {
			liftApplRow(b, b.rowRoom(sec.Appl.Rooms[i].RoomName), &sec.Appl.Rooms[i], 0)
		}
	// 機器カタログ。参照カタログ(reflist.efl・pumpfanlst.efl)は Compressors・PumpFanCurves に入れる。
	// STANK の `-S` で表せない語はテキストのまま残す(Tank.textSpec。lift のエラーは捨てる)。
	case "EQPCAT":
		_ = liftEqcat(b, sec, nil)
	// 要素。組込み要素(_CW・_OA・室)と同じ名前の行も要素にし、表せない書き方も読み続ける
	// (構築はテキストの DTO を使う。Component.text)。
	case "SYSCMP":
		if sec.Compnt != nil {
			l := &sysLifter{b: b, section: true}
			_ = l.components(sec.Compnt)
			l.resolveComponentRefs()
			l.sealComponentTexts()
		}
	// 経路。要素の名前は未解決の "?名前" になり、構築はテキストの DTO を使う(SystemPath.text)。
	case "SYSPTH":
		if sec.Path != nil {
			(&sysLifter{b: b}).paths(sec.Path)
		}
	// 制御。名前は未解決の "?名前" になり、構築はテキストの DTO を使う(Control.text)。
	case "CONTL":
		if sec.Contl != nil {
			(&sysLifter{b: b}).controls(sec.Contl)
		}
	// 日影計算の幾何。BDP の外表面・SHDSCHTB の被受照面は未解決の名前になる(構築は名前で引く)。
	case "DIVID", "COORDNT", "OBS", "TREE", "POLYGON", "SHDSCHTB":
		liftGeometry(b, func(k string) *InputSection {
			if k == sec.Name {
				return sec
			}
			return nil
		}, nil)
	}
	return b
}

// rowRoom は VENT・RESI・APPL の1行のための仮の室を足す(liftedSection)。
func (b *Building) rowRoom(name string) *Room {
	return b.Rooms.Get(b.Rooms.Add(Room{Name: name}))
}

// liftedDivid・liftedCoordnt・liftedObs・liftedTree・liftedPolygon・liftedShdschtb は日影計算の
// 幾何の DTO だけを lift した Building(dividdata 等・テスト用)。
func liftedDivid(in *DividInput) *Building {
	return liftedSection(&InputSection{Name: "DIVID", Divid: in}, nil)
}

func liftedCoordnt(in *CoordntInput) *Building {
	return liftedSection(&InputSection{Name: "COORDNT", Coordnt: []*CoordntInput{in}}, nil)
}

func liftedObs(in *ObsInput) *Building {
	return liftedSection(&InputSection{Name: "OBS", Obs: in}, nil)
}

func liftedTree(in *TreeInput) *Building {
	return liftedSection(&InputSection{Name: "TREE", Tree: in}, nil)
}

func liftedPolygon(in *PolygonInput) *Building {
	return liftedSection(&InputSection{Name: "POLYGON", Polygon: in}, nil)
}

func liftedShdschtb(in *ShdschtbInput) *Building {
	return liftedSection(&InputSection{Name: "SHDSCHTB", Shdschtb: in}, nil)
}

// liftedEqcat は EQPCAT の DTO と参照カタログだけを lift した Building(Eqcadata・テスト用)。
func liftedEqcat(in *EqcatInput, compressors []RefCompressorSpec, curves []PumpFanCurveSpec) *Building {
	return liftedSection(&InputSection{Name: "EQPCAT", Eqcat: in, RefCompressors: compressors, PumpFanCurves: curves}, nil)
}

// liftedExsrf は EXSRF の DTO だけを lift した Building(Exsfdata・テスト用)。
func liftedExsrf(in *ExsrfInput) *Building {
	return liftedSection(&InputSection{Name: "EXSRF", Exsrf: in}, nil)
}

// liftedPCM は PCM の DTO だけを lift した Building(PCMdata・テスト用)。
func liftedPCM(in *PCMInput) *Building {
	return liftedSection(&InputSection{Name: "PCM", PCM: in}, nil)
}

// liftedWindow は WINDOW の DTO だけを lift した Building(Windowdata・テスト用)。
func liftedWindow(in *WindowInput) *Building {
	return liftedSection(&InputSection{Name: "WINDOW", Window: in}, nil)
}

// liftedSunbrk は SUNBRK の DTO だけを lift した Building(Snbkdata・テスト用)。
func liftedSunbrk(in *SunbrkInput) *Building {
	return liftedSection(&InputSection{Name: "SUNBRK", Sunbrk: in}, nil)
}

// liftedWall は WALL の DTO と材料カタログだけを lift した Building(Walldata・テスト用)。
func liftedWall(in *WallInput, catalog []WallMaterial) *Building {
	return liftedSection(&InputSection{Name: "WALL", Wall: in, WallCatalog: catalog}, nil)
}

// liftedVent・liftedResi・liftedAppl は VENT・RESI・APPL の DTO だけを lift した Building
// (Ventdata・Residata・Appldata・テスト用)。
func liftedVent(in *VentInput) *Building {
	return liftedSection(&InputSection{Name: "VENT", Vent: in}, nil)
}

func liftedResi(in *ResiInput) *Building {
	return liftedSection(&InputSection{Name: "RESI", Resi: in}, nil)
}

func liftedAppl(in *ApplInput) *Building {
	return liftedSection(&InputSection{Name: "APPL", Appl: in}, nil)
}

// liftedRoom は ROOM の DTO だけを lift した Building(Roomdata・テスト用)。exs は構築済みの外表面。
func liftedRoom(in *RoomInput, exs []*EXSF) *Building {
	return liftedSection(&InputSection{Name: "ROOM", Room: in}, exs)
}

// conditionCode はカーテンの条件式の文字列表現(lower と同じ)。
func (c *Curtain) conditionCode(refs *lowerer) string {
	cc := refs.cond(&c.Condition)
	return contlCondString(&cc)
}

// conditionText は build が使うカーテンの条件式のテキスト。lift した条件式から変わっていなければ
// 読んだテキスト、変わっていれば lower と同じ文字列表現。
func (c *Curtain) conditionText(refs *lowerer) string {
	code := c.conditionCode(refs)
	if c.text != "" && code == c.textCode {
		return c.text
	}
	return code
}

// refs は構築が参照を名前に戻すための表(lower と同じ規則。未解決の "?名前" はその名前)。
// 構築元の Building は lift か Validate を通っているので、参照先が無い ID は現れない。
func (b *Building) refs() *lowerer { return &lowerer{b: b} }

// textDef は lift が読んだテキストの DTO(def)と、そのときに Building の要素を名前の形に戻した
// 結果(code。JSON)。機器・系統・制御(SYSCMP・SYSPTH・CONTL)の要素が非公開で持つ(JSON には出ない)。
//
// 構築は要素を名前の形に戻して(lower と同じ)C版の規則で内部モデルを引くが、名前の形への戻し方は
// テキストの書き方を残さない(数値の書き方、`<名前>_` の末尾の `_`、Building で表せない `-V` の語、
// 組込み要素への指定など)。そこで要素が lift したときから変わっていなければテキストの DTO を使い、
// 入力エラーの文言・数値をテキストと同じにする(Curtain.text と同じ考え方)。
type textDef[T any] struct {
	def  T
	code string
}

// newTextDef は lift した要素のテキストの DTO def と、そのときの名前の形 lowered を記録する。
func newTextDef[T any](def T, lowered T) *textDef[T] {
	return &textDef[T]{def: def, code: jsonCode(lowered)}
}

// pick は構築に使う名前の形: 要素が lift したときから変わっていなければ(lowered が同じなら)
// テキストの DTO、そうでなければ lowered。
func (t *textDef[T]) pick(lowered T) T {
	if t != nil && jsonCode(lowered) == t.code {
		return t.def
	}
	return lowered
}

func jsonCode(v any) string {
	j, err := json.Marshal(v)
	if err != nil {
		return "\x00" + err.Error()
	}
	return string(j)
}

// liftedContl は CONTL の DTO だけを lift した Building(Contrldata・テスト用)。
func liftedContl(in *ContlInput) *Building {
	return liftedSection(&InputSection{Name: "CONTL", Contl: in}, nil)
}

// liftedPath は SYSPTH の DTO だけを lift した Building(Pathdata・テスト用)。
func liftedPath(in *PathInput) *Building {
	return liftedSection(&InputSection{Name: "SYSPTH", Path: in}, nil)
}

// liftedCompnt は SYSCMP の DTO だけを lift した Building(Compodata・テスト用)。
func liftedCompnt(in *CompntInput) *Building {
	return liftedSection(&InputSection{Name: "SYSCMP", Compnt: in}, nil)
}
