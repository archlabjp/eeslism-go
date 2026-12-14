/*
building_build.go (buildModel の構築元。Go 独自)

buildModel は移行済みのセクション(builtFromBuilding)を Building の型から直接構築する
(doc/library_api_design.md「buildModel の Building 直受け(段階②)」)。

	Run・CLI(viaBuilding が通したとき): Building 全体 ─buildXxx(b)→ Model
	CLI(それ以外): InputSection ─lift(そのセクションだけ)→ Building ─buildXxx(b)→ Model

構築処理 buildXxx(b *Building, ...) はセクションごとに1つだけで、両方の経路が共有する。
テキスト経路で Building 全体を作れない入力(lift・Validate が拒む壊れた入力)は、そのセクションだけを
lift した Building から構築する。セクションの lift はセクション内の書き方(ラベルの引き継ぎ・単位)を
解くだけで失敗しない。他のセクションへの参照は未解決の "?名前" のまま残る。

構築は参照を必ず名前に戻してから、C版と同じ規則で内部モデルを名前で引く(refs)。ID で直接
引かないので、セクションだけの Building(参照が "?名前")と Building 全体(参照が ID)で同じ
内部モデルになり、入力エラーの文言・終了コードも C版と同じになる。Validate を通った Building は
名前が重複しないので、名前で引いても ID と同じ要素になる。
*/
package eeslism

import (
	"encoding/json"
	"sort"
)

// builtFromBuilding は buildModel が Building から直接構築するセクション。
// それ以外のセクションは InputDocument の DTO から構築する(移行中)。
var builtFromBuilding = map[string]bool{
	"EXSRF": true, "PCM": true, "WINDOW": true, "SUNBRK": true, "WALL": true,
	"ROOM": true, "RAICH": true, "VENT": true, "RESI": true, "APPL": true,
	"DIVID": true, "COORDNT": true, "OBS": true, "TREE": true, "POLYGON": true, "SHDSCHTB": true,
	"EQPCAT": true, "SYSCMP": true, "SYSPTH": true, "CONTL": true,
}

// scheduleBuilding はスケジュール(SCHTB・SCHNM)の構築元の Building を返す。文書が Building を
// lower したものならその Building 全体、そうでなければスケジュールだけを lift した Building。
func (doc *InputDocument) scheduleBuilding() *Building {
	if doc.building != nil {
		return doc.building
	}
	return liftedSchedules(doc.Schtb, doc.Schnm)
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

// buildingFor は sec の構築元の Building を返す。文書が Building を lower したもの
// (Run・viaBuilding)ならその Building 全体、そうでなければ sec だけを lift した Building。
func (doc *InputDocument) buildingFor(sec *InputSection) *Building {
	return doc.buildingForRoom(sec, nil)
}

// buildingForRoom は buildingFor と同じ。ROOM のセクションだけを lift するときは、構築済みの
// 外表面 exs の名前で部位の e= を解く(C版 buildRoom と同じく、e= の外表面が無ければ
// ラベルの外表面を使う。liftRoom)。
func (doc *InputDocument) buildingForRoom(sec *InputSection, exs []*EXSF) *Building {
	if doc.building != nil {
		return doc.building
	}
	return sectionBuilding(sec, exs)
}

// sectionBuilding は sec だけを lift した Building を返す(テキスト経路の構築元)。
// 他のセクションへの参照は未解決の "?名前" になる。exs は ROOM のときの構築済みの外表面
// (buildingForRoom)。
func sectionBuilding(sec *InputSection, exs []*EXSF) *Building {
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

// rowRoom は VENT・RESI・APPL の1行のための仮の室を足す(sectionBuilding)。
func (b *Building) rowRoom(name string) *Room {
	return b.Rooms.Get(b.Rooms.Add(Room{Name: name}))
}

// liftedDivid・liftedCoordnt・liftedObs・liftedTree・liftedPolygon・liftedShdschtb は日影計算の
// 幾何の DTO だけを lift した Building(dividdata 等・テスト用)。
func liftedDivid(in *DividInput) *Building {
	return sectionBuilding(&InputSection{Name: "DIVID", Divid: in}, nil)
}

func liftedCoordnt(in *CoordntInput) *Building {
	return sectionBuilding(&InputSection{Name: "COORDNT", Coordnt: []*CoordntInput{in}}, nil)
}

func liftedObs(in *ObsInput) *Building {
	return sectionBuilding(&InputSection{Name: "OBS", Obs: in}, nil)
}

func liftedTree(in *TreeInput) *Building {
	return sectionBuilding(&InputSection{Name: "TREE", Tree: in}, nil)
}

func liftedPolygon(in *PolygonInput) *Building {
	return sectionBuilding(&InputSection{Name: "POLYGON", Polygon: in}, nil)
}

func liftedShdschtb(in *ShdschtbInput) *Building {
	return sectionBuilding(&InputSection{Name: "SHDSCHTB", Shdschtb: in}, nil)
}

// liftedEqcat は EQPCAT の DTO と参照カタログだけを lift した Building(Eqcadata・テスト用)。
func liftedEqcat(in *EqcatInput, compressors []RefCompressorSpec, curves []PumpFanCurveSpec) *Building {
	return sectionBuilding(&InputSection{Name: "EQPCAT", Eqcat: in, RefCompressors: compressors, PumpFanCurves: curves}, nil)
}

// liftedExsrf は EXSRF の DTO だけを lift した Building(Exsfdata・テスト用)。
func liftedExsrf(in *ExsrfInput) *Building {
	return sectionBuilding(&InputSection{Name: "EXSRF", Exsrf: in}, nil)
}

// liftedPCM は PCM の DTO だけを lift した Building(PCMdata・テスト用)。
func liftedPCM(in *PCMInput) *Building {
	return sectionBuilding(&InputSection{Name: "PCM", PCM: in}, nil)
}

// liftedWindow は WINDOW の DTO だけを lift した Building(Windowdata・テスト用)。
func liftedWindow(in *WindowInput) *Building {
	return sectionBuilding(&InputSection{Name: "WINDOW", Window: in}, nil)
}

// liftedSunbrk は SUNBRK の DTO だけを lift した Building(Snbkdata・テスト用)。
func liftedSunbrk(in *SunbrkInput) *Building {
	return sectionBuilding(&InputSection{Name: "SUNBRK", Sunbrk: in}, nil)
}

// liftedWall は WALL の DTO と材料カタログだけを lift した Building(Walldata・テスト用)。
func liftedWall(in *WallInput, catalog []WallMaterial) *Building {
	return sectionBuilding(&InputSection{Name: "WALL", Wall: in, WallCatalog: catalog}, nil)
}

// liftedVent・liftedResi・liftedAppl は VENT・RESI・APPL の DTO だけを lift した Building
// (Ventdata・Residata・Appldata・テスト用)。
func liftedVent(in *VentInput) *Building {
	return sectionBuilding(&InputSection{Name: "VENT", Vent: in}, nil)
}

func liftedResi(in *ResiInput) *Building {
	return sectionBuilding(&InputSection{Name: "RESI", Resi: in}, nil)
}

func liftedAppl(in *ApplInput) *Building {
	return sectionBuilding(&InputSection{Name: "APPL", Appl: in}, nil)
}

// liftedRoom は ROOM の DTO だけを lift した Building(Roomdata・テスト用)。exs は構築済みの外表面。
func liftedRoom(in *RoomInput, exs []*EXSF) *Building {
	return sectionBuilding(&InputSection{Name: "ROOM", Room: in}, exs)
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
	return sectionBuilding(&InputSection{Name: "CONTL", Contl: in}, nil)
}

// liftedPath は SYSPTH の DTO だけを lift した Building(Pathdata・テスト用)。
func liftedPath(in *PathInput) *Building {
	return sectionBuilding(&InputSection{Name: "SYSPTH", Path: in}, nil)
}

// liftedCompnt は SYSCMP の DTO だけを lift した Building(Compodata・テスト用)。
func liftedCompnt(in *CompntInput) *Building {
	return sectionBuilding(&InputSection{Name: "SYSCMP", Compnt: in}, nil)
}
