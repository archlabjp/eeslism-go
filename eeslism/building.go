/*
building.go (ライブラリ利用者向けの建物モデル Building)

Building は EESLISM の入力のうち建物(外皮)と機器・系統・制御を、テキスト書式の都合から
切り離して表す公開 DOM です。設計の全体像は doc/library_api_design.md「建物モデル Building」を参照。

		入力テキスト ──parseInputDocument──→ InputDocument ──lift──→ Building
		                                                     ←─lower──┘
		InputDocument ──buildModel──→ Model ──→ 計算

	  - InputDocument はテキストに忠実な構文木(C 版との一致を守る層)。
	  - Building は利用者が組み立て・編集・検査(Validate)する層。参照は名前ではなく
	    Add が返すハンドル(ID)で持ち、単位は SI、テキストの都合(直前行のラベル引き継ぎ、
	    同じセクションの複数回出現、並び順の暗黙の意味)を持ち込まない。
	  - Building → InputDocument(lower)→ 既存の buildModel で計算する。
	    機器・系統・制御は building_system.go、日影計算の幾何は building_geometry.go。
	    Building がまだ表現しない機能(VCFILE)は Raw(InputDocument の断片)で素通しする。

# ハンドル(ID)

各要素は Add が返す ID(型付きの文字列。例: "room3")で参照する。名前(Name)は表示属性で、
改名しても参照は壊れない。ID は Building の中で一意で、JSON でもこの文字列で参照を表す。
Clone は同じ ID のまま深いコピーを作るので、元の Building で得た ID でクローン側の
対応する要素を引ける。

"?<名前>" という形の ID は「名前で書かれていたが解決できなかった参照」(lift が
テキストの未定義名から作る)を表す。Validate は dangling-ref として報告し、lower は
名前のまま InputDocument に戻す(C 版と同じ入力エラーを再現するため)。

# 単位

すべて SI(長さ m、熱容量 J、時間 s)。温度は EESLISM 全体の慣習どおり ℃。
テキストの mm(壁の層厚・中空層厚・通気層厚)・kJ(材料の容積比熱)への換算は lower が行う。
lower→lift の往復で浮動小数点が変わらないよう、lower は「build が使う換算式で元の値に
戻る数のうち、10進表記が最短のもの」を選ぶ(unitInverse)。テキスト由来の値は
有効数字15桁以下なら必ず元の値に戻る。

# 未指定と既定値

省略可能な数値は *float64 / *int(nil = 未指定)。既定値は build が与える。
EffectiveDefaults は既定値が定数で決まる項目を埋めた複製を返す(値は build と同じ)。

# 順序

コレクションの要素は追加順に並び、lower はその順で InputDocument に書く。
計算・出力の順序(室の並び = 出力の室の順、部位の並び = 室内表面番号、窓の候補の順など)は
この順序で決まる。セクションの順序は Building が持たず、lower が依存関係どおりの
固定順(TITLE, GDAT, EXSRF, PCM, WALL, WINDOW, SUNBRK, ROOM, RESI, APPL, VENT)で書く。

型は公開 API を見据えているが、まだ流動的である(dto.go の注意書きと同じ)。
*/
package eeslism

import (
	"encoding/json"
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// ハンドル(ID)
// ---------------------------------------------------------------------------

// ExteriorID は外表面(EXSRF の1面)のハンドル。
type ExteriorID string

// MaterialID は壁体材料(wbmlist の1行)のハンドル。
type MaterialID string

// WallID は壁体構成(WALL の1行)のハンドル。
type WallID string

// WindowID は窓(WINDOW の1行)のハンドル。
type WindowID string

// SunbreakID は日除け(SUNBRK の1行)のハンドル。
type SunbreakID string

// PCMID は潜熱蓄熱材(PCM の1行)のハンドル。
type PCMID string

// RoomID は室(ROOM の1室)のハンドル。
type RoomID string

// InterRoomVentID は室間相互換気(VENT の `室1 - 室2` 行)のハンドル。
type InterRoomVentID string

// SeasonID は季節設定(SCHTB `-ssn`)のハンドル。
type SeasonID string

// WeekdaySetID は曜日設定(SCHTB `-wkd`)のハンドル。
type WeekdaySetID string

// ScheduleID は設定値スケジュールのハンドル。1日の設定値スケジュール(DaySchedules、
// SCHTB `-v`。年間一定のスケジュールとしても参照できる)と年間スケジュール
// (Schedules、SCHNM `-v`)が同じ型を使う。
type ScheduleID string

// SwitchID は切替スケジュールのハンドル。1日の切替スケジュール(DaySwitches、
// SCHTB `-s`)と年間の切替スケジュール(SwitchSchedules、SCHNM `-s`)が同じ型を使う。
type SwitchID string

// unresolvedPrefix は解決できなかった名前参照を表す ID の接頭辞。
const unresolvedPrefix = "?"

// UnresolvedRef は名前 name への未解決の参照を表す ID 文字列 "?name" を返す。
// テキストから lift したときに未定義の名前を保つために使われる。利用者が作る必要は通常ない。
func UnresolvedRef(name string) string { return unresolvedPrefix + name }

// unresolvedName は id が未解決の参照なら元の名前と true を返す。
func unresolvedName(id string) (string, bool) {
	if strings.HasPrefix(id, unresolvedPrefix) {
		return id[len(unresolvedPrefix):], true
	}
	return "", false
}

// ---------------------------------------------------------------------------
// コレクション
// ---------------------------------------------------------------------------

// element は Collection の要素(*T)が実装するメソッド。
type element interface {
	elemID() string
	setElemID(string)
	elemName() string
}

// Collection は ID で引ける要素の並び。追加順を保つ。
// Building のフィールドとしてだけ使う(ゼロ値の Building でも Add/Get/All は使えるが、
// 参照検査を伴う Remove は NewBuilding・Clone・JSON 読み込み・lift で作った Building でのみ動く)。
type Collection[T any, ID ~string] struct {
	b      *Building
	prefix string
	next   int
	items  []*T
}

func (c *Collection[T, ID]) elem(p *T) element { return any(p).(element) }

// Add は v の複製を末尾に追加し、新しい ID を返す。v の ID フィールドは無視される。
func (c *Collection[T, ID]) Add(v T) ID {
	p := new(T)
	*p = v
	id := c.newID()
	c.elem(p).setElemID(string(id))
	c.items = append(c.items, p)
	return id
}

// newID はまだ使われていない ID を作る。
func (c *Collection[T, ID]) newID() ID {
	for {
		c.next++
		id := c.prefix + strconv.Itoa(c.next)
		if c.index(id) < 0 {
			return ID(id)
		}
	}
}

func (c *Collection[T, ID]) index(id string) int {
	for i, p := range c.items {
		if c.elem(p).elemID() == id {
			return i
		}
	}
	return -1
}

// Get は id の要素を返す。無ければ nil。
func (c *Collection[T, ID]) Get(id ID) *T {
	if i := c.index(string(id)); i >= 0 {
		return c.items[i]
	}
	return nil
}

// Has は id の要素があるかどうかを返す。
func (c *Collection[T, ID]) Has(id ID) bool { return c.index(string(id)) >= 0 }

// IndexOf は id の要素の並び順(0 始まり)を返す。無ければ -1。
func (c *Collection[T, ID]) IndexOf(id ID) int { return c.index(string(id)) }

// ByName は名前が name の最初の要素を返す。無ければ nil。
func (c *Collection[T, ID]) ByName(name string) *T {
	for _, p := range c.items {
		if c.elem(p).elemName() == name {
			return p
		}
	}
	return nil
}

// IDByName は名前が name の最初の要素の ID を返す。無ければ "" と false。
func (c *Collection[T, ID]) IDByName(name string) (ID, bool) {
	for _, p := range c.items {
		e := c.elem(p)
		if e.elemName() == name {
			return ID(e.elemID()), true
		}
	}
	return "", false
}

// Len は要素数を返す。
func (c *Collection[T, ID]) Len() int { return len(c.items) }

// All は要素を追加順に返すイテレータ。
//
//	for r := range b.Rooms.All() { ... }
func (c *Collection[T, ID]) All() iter.Seq[*T] {
	return func(yield func(*T) bool) {
		for _, p := range c.items {
			if !yield(p) {
				return
			}
		}
	}
}

// IDs は (ID, 要素) を追加順に返すイテレータ。
func (c *Collection[T, ID]) IDs() iter.Seq2[ID, *T] {
	return func(yield func(ID, *T) bool) {
		for _, p := range c.items {
			if !yield(ID(c.elem(p).elemID()), p) {
				return
			}
		}
	}
}

// At は i 番目(0 始まり)の要素を返す。
func (c *Collection[T, ID]) At(i int) *T { return c.items[i] }

// Remove は id の要素を削除する。Building の他の要素から参照されている場合は
// 削除せずにエラーを返す(参照元のパスをエラーに含める)。
func (c *Collection[T, ID]) Remove(id ID) error {
	i := c.index(string(id))
	if i < 0 {
		return fmt.Errorf("eeslism: %s が見つかりません", id)
	}
	if c.b == nil {
		return fmt.Errorf("eeslism: Remove は NewBuilding で作った Building で使ってください")
	}
	if refs := c.b.referrers(string(id)); len(refs) > 0 {
		return fmt.Errorf("eeslism: %s は参照されているため削除できません: %s", id, strings.Join(refs, ", "))
	}
	c.items = append(c.items[:i:i], c.items[i+1:]...)
	return nil
}

// MarshalJSON は要素の配列として書く。
func (c Collection[T, ID]) MarshalJSON() ([]byte, error) {
	if c.items == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(c.items)
}

// UnmarshalJSON は要素の配列を読む(ID は JSON に書かれたものをそのまま使う)。
func (c *Collection[T, ID]) UnmarshalJSON(data []byte) error {
	var items []*T
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	c.items = items
	return nil
}

// ---------------------------------------------------------------------------
// Building
// ---------------------------------------------------------------------------

// Building は建物(外皮)の公開モデル。NewBuilding で作る。
//
// 段階1で表現するのは TITLE、GDAT、WEEK、SCHTB/SCHNM、EXSRF、WALL(と材料カタログ)、
// WINDOW、SUNBRK、PCM、ROOM、RAICH/VENT、RESI、APPL。それ以外のセクションは Raw。
type Building struct {
	// Title は題目(TITLE)。題目の語を空白1つで連結した素の文字列("Residential House" 等)。
	// 計算・出力(.es の -t 行)で使う題目は、テキストの題目と同じ C 版の形
	// (cTitleText。"  Residential  House   ")に lower が直す。語の区切りは ASCII の空白類だけで、
	// 全角空白 "　" だけの語も1語として持つ。
	Title string `json:"title,omitempty"`
	// titleC は lift が読んだ C 版の形の題目(JSON には出ない)。Title がそこから変わっていなければ
	// lower はこれをそのまま使う(`foo;` のように titleToC で同じ形に戻らない題目も保つ)。
	titleC string

	// buildOrder はテキストのセクションの順が lower の既定の順(liftSectionOrder)と違うとき、または
	// 同じセクションが2回以上あるときに lift が記録した構築の順(JSON には出ない。Clone は引き継ぐ)。
	// buildModel・lower はこの順にする(sectionOrder)。依存先より前に書いたセクションは、C版と同じく
	// その時点で構築済みのものだけを引く。
	buildOrder []buildStep

	// Run は計算条件(GDAT)。nil は GDAT が無いことを表す(計算できない)。
	// 単位は RunOptions の各フィールドの doc を参照(時間間隔 [s]、開始時刻 [時]、初期温度 [℃])。
	Run *RunOptions `json:"run,omitempty"`

	// WeekStart は曜日の起算日(WEEK)。nil なら dayweek.efl の既定。
	WeekStart *WeekInput `json:"weekStart,omitempty"`

	// Exterior は外表面の既定値(EXSRF の先頭行)。nil は EXSRF が無いことを表す。
	// NewBuilding は空の既定値(固定値 23 W/(m2·K)・反射率 0)を入れる。
	Exterior *ExteriorDefaults `json:"exterior,omitempty"`

	ExteriorSurfaces Collection[ExteriorSurface, ExteriorID] `json:"exteriorSurfaces"`
	Materials        Collection[Material, MaterialID]        `json:"materials"`
	PCMs             Collection[PhaseChangeMaterial, PCMID]  `json:"pcms"`
	// PCMTables は PCM の物性値テーブルの内蔵カタログ(PCMInput.Tables)。
	// PCM の SpecificHeatTable / ConductivityTable の名前はまずここから、無ければ
	// 入力ファイルと同じディレクトリのファイルから引かれる。
	PCMTables      []PCMTable                                 `json:"pcmTables,omitempty"`
	Walls          Collection[Wall, WallID]                   `json:"walls"`
	Windows        Collection[Window, WindowID]               `json:"windows"`
	Sunbreaks      Collection[Sunbreak, SunbreakID]           `json:"sunbreaks"`
	Rooms          Collection[Room, RoomID]                   `json:"rooms"`
	InterRoomVents Collection[InterRoomVent, InterRoomVentID] `json:"interRoomVents"`

	Seasons         Collection[Season, SeasonID]         `json:"seasons"`
	WeekdaySets     Collection[WeekdaySet, WeekdaySetID] `json:"weekdaySets"`
	DaySchedules    Collection[DaySchedule, ScheduleID]  `json:"daySchedules"`
	DaySwitches     Collection[DaySwitch, SwitchID]      `json:"daySwitches"`
	Schedules       Collection[Schedule, ScheduleID]     `json:"schedules"`
	SwitchSchedules Collection[SwitchSchedule, SwitchID] `json:"switchSchedules"`

	// pos は要素 → 元の入力テキストの行番号(ParseBuilding が lift で記録する。JSON には出ない。
	// Clone は引き継ぐ)。Validate が ValidationError.Pos に使う(building_pos.go)。
	pos posTable

	// 機器カタログ(EQPCAT。機種ごと。並び順がカタログの順)。building_system.go 参照。
	Coils               Collection[Coil, CatalogID]               `json:"coils"`
	Boilers             Collection[Boiler, CatalogID]             `json:"boilers"`
	Collectors          Collection[Collector, CatalogID]          `json:"collectors"`
	PVs                 Collection[PVArray, CatalogID]            `json:"pvs"`
	HeatPumps           Collection[HeatPump, CatalogID]           `json:"heatPumps"`
	Pipes               Collection[Pipe, CatalogID]               `json:"pipes"`
	Tanks               Collection[Tank, CatalogID]               `json:"tanks"`
	HeatExchangers      Collection[HeatExchanger, CatalogID]      `json:"heatExchangers"`
	Pumps               Collection[Pump, CatalogID]               `json:"pumps"`
	VAVs                Collection[VAVUnit, CatalogID]            `json:"vavs"`
	OMVAVs              Collection[OMVAVUnit, CatalogID]          `json:"omvavs"`
	StorageHeaters      Collection[StorageHeater, CatalogID]      `json:"storageHeaters"`
	TotalHeatExchangers Collection[TotalHeatExchanger, CatalogID] `json:"totalHeatExchangers"`
	Desiccants          Collection[Desiccant, CatalogID]          `json:"desiccants"`
	EvapCoolers         Collection[EvapCooler, CatalogID]         `json:"evapCoolers"`
	// Compressors は標準圧縮機特性(reflist.efl)、PumpFanCurves はポンプ・ファンの部分負荷特性
	// (pumpfanlst.efl)。テキストから読んだ Building ではカタログファイルの内容が入る。
	// 入力テキストには書けない(C 版も Go 版もカタログの固定名ファイルから読む)。Format は
	// カタログと同じ内容のときだけ省いて書き、違えばエラー(FormatOptions.EquipmentCatalogFiles 参照)。
	Compressors   Collection[Compressor, CompressorID] `json:"compressors"`
	PumpFanCurves []PumpFanCurveSpec                   `json:"pumpFanCurves,omitempty"`
	// eqcatOrigin は lift がカタログ(reflist.efl・pumpfanlst.efl)から読んだ Compressors・PumpFanCurves の
	// 内容(JSON には出ない。Clone は引き継ぐ)。Format が編集の有無を見るのに使う(building_format.go)。
	eqcatOrigin *eqcatOrigin

	// Components はシステム要素(SYSCMP)。並び順が要素の順。
	Components Collection[Component, ComponentID] `json:"components"`
	// SystemPaths はシステム経路(SYSPTH)。並び順が経路の順。
	SystemPaths Collection[SystemPath, SystemPathID] `json:"systemPaths"`
	// Controls は制御(CONTL)。並び順が評価の順。
	Controls Collection[Control, ControlID] `json:"controls"`

	// 日影計算の幾何(DIVID・COORDNT・OBS・TREE・POLYGON・SHDSCHTB)。building_geometry.go 参照。
	ShadowOptions    *ShadowOptions                                 `json:"shadowOptions,omitempty"`
	Facades          Collection[Facade, FacadeID]                   `json:"facades"`
	Obstacles        Collection[Obstacle, ObstacleID]               `json:"obstacles"`
	Trees            Collection[Tree, TreeID]                       `json:"trees"`
	Polygons         Collection[Polygon, PolygonID]                 `json:"polygons"`
	ShadingSchedules Collection[ShadingSchedule, ShadingScheduleID] `json:"shadingSchedules"`

	// Raw は Building でまだ表現しないセクション(VCFILE)。
	// lower はそのまま InputDocument に戻す。Raw の中の名前参照は
	// 名前のままなので、Building 側の要素を改名しても追随しない。
	Raw []RawSection `json:"raw,omitempty"`
}

// NewBuilding は空の Building を作る。Exterior には空の既定値が入る。
func NewBuilding() *Building {
	b := &Building{Exterior: &ExteriorDefaults{}}
	b.init()
	return b
}

// init はコレクションの ID 接頭辞と Building への逆参照を設定する。
func (b *Building) init() {
	b.ExteriorSurfaces.b, b.ExteriorSurfaces.prefix = b, "exs"
	b.Materials.b, b.Materials.prefix = b, "mat"
	b.PCMs.b, b.PCMs.prefix = b, "pcm"
	b.Walls.b, b.Walls.prefix = b, "wall"
	b.Windows.b, b.Windows.prefix = b, "win"
	b.Sunbreaks.b, b.Sunbreaks.prefix = b, "sb"
	b.Rooms.b, b.Rooms.prefix = b, "room"
	b.InterRoomVents.b, b.InterRoomVents.prefix = b, "irv"
	b.Seasons.b, b.Seasons.prefix = b, "ssn"
	b.WeekdaySets.b, b.WeekdaySets.prefix = b, "wkd"
	b.DaySchedules.b, b.DaySchedules.prefix = b, "dsch"
	b.DaySwitches.b, b.DaySwitches.prefix = b, "dscw"
	b.Schedules.b, b.Schedules.prefix = b, "sch"
	b.SwitchSchedules.b, b.SwitchSchedules.prefix = b, "scw"
	b.Coils.b, b.Coils.prefix = b, "hcc"
	b.Boilers.b, b.Boilers.prefix = b, "boi"
	b.Collectors.b, b.Collectors.prefix = b, "col"
	b.PVs.b, b.PVs.prefix = b, "pv"
	b.HeatPumps.b, b.HeatPumps.prefix = b, "refa"
	b.Pipes.b, b.Pipes.prefix = b, "pipe"
	b.Tanks.b, b.Tanks.prefix = b, "stank"
	b.HeatExchangers.b, b.HeatExchangers.prefix = b, "hex"
	b.Pumps.b, b.Pumps.prefix = b, "pump"
	b.VAVs.b, b.VAVs.prefix = b, "vav"
	b.OMVAVs.b, b.OMVAVs.prefix = b, "omvav"
	b.StorageHeaters.b, b.StorageHeaters.prefix = b, "stheat"
	b.TotalHeatExchangers.b, b.TotalHeatExchangers.prefix = b, "thex"
	b.Desiccants.b, b.Desiccants.prefix = b, "desi"
	b.EvapCoolers.b, b.EvapCoolers.prefix = b, "evac"
	b.Compressors.b, b.Compressors.prefix = b, "cmpr"
	b.Components.b, b.Components.prefix = b, "cmp"
	b.SystemPaths.b, b.SystemPaths.prefix = b, "path"
	b.Controls.b, b.Controls.prefix = b, "ctl"
	b.initGeometry()
}

// MarshalJSON は Building を JSON にする(参照は ID 文字列)。
func (b *Building) MarshalJSON() ([]byte, error) {
	type plain Building
	return json.Marshal((*plain)(b))
}

// UnmarshalJSON は JSON から Building を読む。
func (b *Building) UnmarshalJSON(data []byte) error {
	type plain Building
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*b = Building(p)
	b.init()
	return nil
}

// Clone は深いコピーを返す。ID はそのまま引き継ぐので、元の Building で得た ID で
// クローン側の対応する要素を引ける。クローンの編集は元に影響しない。
func (b *Building) Clone() *Building {
	data, err := json.Marshal(b)
	if err != nil {
		panic(fmt.Sprintf("eeslism: Building.Clone: %v", err))
	}
	c := new(Building)
	if err := json.Unmarshal(data, c); err != nil {
		panic(fmt.Sprintf("eeslism: Building.Clone: %v", err))
	}
	c.titleC = b.titleC
	c.buildOrder = slices.Clone(b.buildOrder) // 前のセクションの DTO は共有(変更しない)
	// カタログから読んだ Compressors・PumpFanCurves(JSON に出ない。Format が使う)
	c.eqcatOrigin = b.eqcatOrigin.clone()
	b.clonePos(c) // 元の入力テキストの位置(JSON に出ない)
	// Raw の原文(JSON に出ない。Format が使う)を引き継ぐ
	if len(c.Raw) == len(b.Raw) {
		for i := range c.Raw {
			if c.Raw[i].Section.Name == b.Raw[i].Section.Name {
				c.Raw[i].Section.src = append(rawSource(nil), b.Raw[i].Section.src...)
			}
		}
	}
	return c
}

// ---------------------------------------------------------------------------
// 値の参照(スケジュール or 内部変数・定数)
// ---------------------------------------------------------------------------

// ValueRef は「設定値スケジュール名または内部変数名」を書ける位置の値。
// Schedule と Expr のどちらか一方だけを使う。
//
// テキストでは名前だけを書き、build はまず設定値スケジュール(1日の設定値スケジュール、
// 次に年間スケジュールの順)を名前で探し、無ければ内部変数名・数値として解釈する(envptr)。
// lift はスケジュールに解決できた名前を Schedule に、それ以外を Expr に入れる。
type ValueRef struct {
	// Schedule は設定値スケジュール(DaySchedules または Schedules の要素)。
	Schedule ScheduleID `json:"schedule,omitempty"`
	// Expr は内部変数名(例: "Ta")または数値(例: "0.3")。Schedule が空のときだけ使う。
	Expr string `json:"expr,omitempty"`
}

// ScheduleValue は設定値スケジュール id を参照する ValueRef を返す。
func ScheduleValue(id ScheduleID) *ValueRef { return &ValueRef{Schedule: id} }

// ExprValue は内部変数名・数値 expr を参照する ValueRef を返す。
func ExprValue(expr string) *ValueRef { return &ValueRef{Expr: expr} }

// ConstValue は定数 v を参照する ValueRef を返す(Expr に数値を書く)。
func ConstValue(v float64) *ValueRef {
	return &ValueRef{Expr: strconv.FormatFloat(v, 'g', -1, 64)}
}

// ---------------------------------------------------------------------------
// 外表面(EXSRF)
// ---------------------------------------------------------------------------

// ExteriorDefaults は外表面の既定値(EXSRF の先頭行 `alo=` `r=`)。
type ExteriorDefaults struct {
	// Alo は外表面総合熱伝達率の既定値。Kind が AloSpecUnset なら固定値 23 W/(m2·K)。
	// 外表面ごとの Alo が未指定のときと、室の対流熱伝達率の計算(Htrcf)で使われる。
	Alo ExteriorAlo `json:"alo"`
	// GroundReflectance は前面地物の日射反射率 [-] の既定値(0〜1)。
	// 名前が "Hor" / "EarthSf" の外表面には適用されない(C 版と同じ)。
	GroundReflectance float64 `json:"groundReflectance,omitempty"`
}

// ExteriorAlo は外表面総合熱伝達率 `alo=` の指定。
type ExteriorAlo struct {
	// Kind は指定の種別(AloSpecUnset / AloSpecCalc / AloSpecValue / AloSpecName)。
	Kind AloSpecKind `json:"kind,omitempty"`
	// Value は Kind == AloSpecValue のときの固定値 [W/(m2·K)]。
	Value float64 `json:"value,omitempty"`
	// Ref は Kind == AloSpecName のときのスケジュールまたは内部変数。
	Ref *ValueRef `json:"ref,omitempty"`
}

// ExteriorSurface は外表面1面(EXSRF の1行)。
type ExteriorSurface struct {
	ID ExteriorID `json:"id"`
	// Name は外表面名。"Hor"(水平面)と "EarthSf"(地表面境界)は特別扱い
	// (傾斜角の既定 0°、反射率の既定値を適用しない。EarthSf は種別が地表面になる)。
	Name string `json:"name"`
	// Azimuth は方位角(南=0°、西=+90°)。
	Azimuth ExteriorAzimuth `json:"azimuth"`
	// Tilt は傾斜角 [°](水平=0、鉛直=90)。nil なら Hor/EarthSf は 0°、それ以外は 90°。
	Tilt *float64 `json:"tilt,omitempty"`
	// GroundReflectance は前面地物の日射反射率 [-]。nil なら Exterior.GroundReflectance
	// (Hor/EarthSf では 0)。
	GroundReflectance *float64 `json:"groundReflectance,omitempty"`
	// Alo は外表面総合熱伝達率。Kind が AloSpecUnset なら Exterior.Alo。
	Alo ExteriorAlo `json:"alo"`
	// GroundDepth は地中深さ [m]。非 nil なら地下の外表面(日射計算の対象外)。
	GroundDepth *float64 `json:"groundDepth,omitempty"`
	// SoilDiffusivity は土の熱拡散率 [m2/s]。nil なら 0.36e-6。
	SoilDiffusivity *float64 `json:"soilDiffusivity,omitempty"`
}

// ExteriorAzimuth は方位角の指定。
type ExteriorAzimuth struct {
	// Kind は AzimuthUnset(0°) / AzimuthAbsolute / AzimuthRelative。
	Kind AzimuthKind `json:"kind,omitempty"`
	// Degrees は AzimuthAbsolute なら方位角 [°]、AzimuthRelative なら Ref からの偏角 [°]。
	Degrees float64 `json:"degrees,omitempty"`
	// Ref は AzimuthRelative の基準となる外表面。ExteriorSurfaces の中で
	// 自分より前に並んでいなければならない。
	Ref ExteriorID `json:"ref,omitempty"`
}

// ---------------------------------------------------------------------------
// 材料・壁体(WALL)
// ---------------------------------------------------------------------------

// Material は壁体材料(wbmlist.efl の1行)。
type Material struct {
	ID MaterialID `json:"id"`
	// Name は材料コード。同じコードが複数あると先に並んだものが使われる。
	// 壁体の室内側先頭には必ずコード "ali"(内表面熱伝達率)の材料が使われる。Materials に
	// "ali" が無ければ、計算(Run)はカタログ(EntryOptions.CatalogFS)の wbmlist.efl の "ali" を使う
	// (Format のテキストを C 版が計算するときと同じ。標準カタログでは 9.3 W/(m2·K))。
	Name string `json:"name"`
	// Conductivity は熱伝導率 [W/(m·K)](厚さの無い層では熱コンダクタンス [W/(m2·K)])。
	Conductivity float64 `json:"conductivity"`
	// VolumetricHeatCapacity は容積比熱 [J/(m3·K)](テキストのカタログは kJ/(m3·K))。
	VolumetricHeatCapacity float64 `json:"volumetricHeatCapacity"`
}

// Wall は壁体構成(WALL の1行)。
type Wall struct {
	ID WallID `json:"id"`
	// Kind は部位(RoomBleExternalWall 等の "E" "R" "F" "i" "c" "f")。空なら部位指定なし。
	Kind string `json:"kind,omitempty"`
	// Name は壁体名。空(かつ Kind が非空)なら「その部位の既定壁体」で、
	// 壁体を指定しない部位(Surface.Wall が空)に使われる(同じ部位に複数あれば最後のもの)。
	// 名前が同じでも部位が違えば別の壁体として参照できる(床 f と天井 c は互いに参照可)。
	Name string `json:"name,omitempty"`

	Ei   *float64 `json:"ei,omitempty"`   // 室内表面放射率 [-]。nil なら 0.9
	Eo   *float64 `json:"eo,omitempty"`   // 外表面放射率 [-]。nil なら 0.9
	As   *float64 `json:"as,omitempty"`   // 外表面日射吸収率 [-]。nil なら 0.7
	Tnxt *float64 `json:"tnxt,omitempty"` // 入射日射の隣接空間への分配率 [-]

	// 建材一体型空気集熱器・通気層(層に Panel の目印があり Tra > 0 のとき)
	CollectorType string   `json:"collectorType,omitempty"` // 集熱器のタイプ "A1" "A2" "A2P" "A3" "W3"
	Tra           *float64 `json:"tra,omitempty"`           // 透過率×吸収率 τα [-]
	Ksu           *float64 `json:"ksu,omitempty"`           // 通気層上側→屋外の熱貫流率 [W/(m2·K)]
	Ksd           *float64 `json:"ksd,omitempty"`           // 通気層下側→裏面の熱貫流率 [W/(m2·K)]
	Ru            *float64 `json:"ru,omitempty"`            // 通気層→上面の熱抵抗 [m2·K/W]
	Rd            *float64 `json:"rd,omitempty"`            // 通気層→裏面の熱抵抗 [m2·K/W]
	Fcu           *float64 `json:"fcu,omitempty"`           // Kcu/Ksu [-]
	Fcd           *float64 `json:"fcd,omitempty"`           // Kcd/Ksd [-]
	Kc            *float64 `json:"kc,omitempty"`            // Kcu+Kcd [W/(m2·K)]
	Esu           *float64 `json:"esu,omitempty"`           // 通気層内上側の放射率 [-]。nil なら 0.9
	Esd           *float64 `json:"esd,omitempty"`           // 通気層内下側の放射率 [-]。nil なら 0.9
	Eg            *float64 `json:"eg,omitempty"`            // 透過体の中空層側放射率 [-]。nil なら 0.9
	Eb            *float64 `json:"eb,omitempty"`            // 集熱板の中空層側放射率 [-]。nil なら 0.9
	Ag            *float64 `json:"ag,omitempty"`            // 透過体の日射吸収率 [-]
	// GapThickness は中空層の厚さ [m](テキスト `ta=` は mm)。
	GapThickness *float64 `json:"gapThickness,omitempty"`
	// AirLayerThickness は通気層の厚さ [m](テキスト `t=` は mm)。
	AirLayerThickness *float64 `json:"airLayerThickness,omitempty"`

	// 太陽電池一体型
	KHD     *float64 `json:"khd,omitempty"`     // 日射量年変動補正係数 [-]。nil なら 1.0
	KPD     *float64 `json:"kpd,omitempty"`     // 経時変化補正係数 [-]。nil なら 0.95
	KPM     *float64 `json:"kpm,omitempty"`     // アレイ負荷整合補正係数 [-]。nil なら 0.94
	KPA     *float64 `json:"kpa,omitempty"`     // アレイ回路補正係数 [-]。nil なら 0.97
	EffInv  *float64 `json:"effInv,omitempty"`  // インバータ実効効率 [-]。nil なら 0.9
	Apmax   *float64 `json:"apmax,omitempty"`   // 最大出力温度係数 [%/℃]。nil なら -0.41
	Ap      *float64 `json:"ap,omitempty"`      // 太陽電池裏面の対流熱伝達率 [W/(m2·K)]。nil なら 10.0
	Rcoloff *float64 `json:"rcoloff,omitempty"` // 通気停止時の熱抵抗 [m2·K/W]

	// Layers は層構成。**常に室内側から**並べる(テキストの屋根 R・天井 c は外側からの
	// 並びなので lift/lower が反転する)。
	Layers []Layer `json:"layers,omitempty"`
}

// Layer は壁体の層1つ。Panel が true なら材料層ではなく放射パネル・集熱面の位置の目印。
type Layer struct {
	// Panel は発熱面・集熱面の位置の目印(テキストの `<P>` / `<C>`)。
	Panel bool `json:"panel,omitempty"`
	// PanelEfficiency はパネル熱通過有効度 [-](Panel のときだけ)。nil なら 0.7。
	PanelEfficiency *float64 `json:"panelEfficiency,omitempty"`
	// Material は材料。
	Material MaterialID `json:"material,omitempty"`
	// Thickness は厚さ [m](テキストは mm)。nil は厚さの無い層(Conductivity を
	// 熱コンダクタンスとして使う)。
	Thickness *float64 `json:"thickness,omitempty"`
	// Divisions は分割総数。nil なら厚さから自動(50mm 未満は分割なし、以降 50mm ごと)。
	Divisions *int `json:"divisions,omitempty"`
	// PCM はこの層に含浸させた潜熱蓄熱材。
	PCM *LayerPCM `json:"pcm,omitempty"`

	// textMM は lift が読んだテキストの厚さ [mm](JSON には出ない)。build は分割数と入力エラーの
	// 文言に mm の値を使うので、Thickness がそこから変わっていなければテキストの値をそのまま使う
	// (thicknessMM)。
	textMM *float64
}

// thicknessMM は層の厚さ [mm](build 用。Thickness は nil でないこと)。lift が読んだテキストの値から
// Thickness が変わっていなければその値、そうでなければ lower と同じ逆換算(mmFromM)。
func (l *Layer) thicknessMM() float64 {
	if l.textMM != nil && *l.textMM/1000.0 == *l.Thickness {
		return *l.textMM
	}
	return *mmFromM(l.Thickness)
}

// LayerPCM は層が含む潜熱蓄熱材。
type LayerPCM struct {
	PCM  PCMID   `json:"pcm"`
	Rate float64 `json:"rate"` // 体積含有率 [-]
}

// ---------------------------------------------------------------------------
// 窓・日除け・PCM
// ---------------------------------------------------------------------------

// Window は窓(WINDOW の1行)。フィールドは WindowDef と同じ(すべて SI)。
type Window struct {
	ID WindowID `json:"id"`
	WindowDef
}

// Sunbreak は日除け(SUNBRK の1行)。寸法は比でしか使われないので単位は任意
// (m を推奨。窓の寸法と揃えること)。
type Sunbreak struct {
	ID   SunbreakID `json:"id"`
	Name string     `json:"name"`
	// Type は日除けのタイプ(SunbrkTypeH / S / HL / SL / K)。
	// テキストと違い、直前の日除けからの引き継ぎは無い(lift が解決済み)。
	Type string `json:"type"`
	// Reverse は日影部分と日照部分の反転(テキストの `type=-H`)。
	Reverse bool `json:"reverse,omitempty"`
	// どの寸法を与えたかでタイプの細分(袖壁の左右など)が決まるので、未指定は nil のまま。
	WindowHeight *float64 `json:"windowHeight,omitempty"` // 開口部の高さ
	WindowWidth  *float64 `json:"windowWidth,omitempty"`  // 開口部の幅
	Depth        *float64 `json:"depth,omitempty"`        // 出幅 D
	Top          *float64 `json:"top,omitempty"`          // 開口上端→日除け上端 T
	Bottom       *float64 `json:"bottom,omitempty"`       // 開口下端→日除け下端 B
	Left         *float64 `json:"left,omitempty"`         // 開口左端→日除け左端 L
	Right        *float64 `json:"right,omitempty"`        // 開口右端→日除け右端 R
}

// PhaseChangeMaterial は潜熱蓄熱材(PCM の1行)。フィールドは PCMDef と同じ(すべて SI)。
// SpecificHeatTable / ConductivityTable はテーブル名(Building.PCMTables か、
// 入力ファイルと同じディレクトリのファイル名)。
type PhaseChangeMaterial struct {
	ID PCMID `json:"id"`
	PCMDef
}

// ---------------------------------------------------------------------------
// 室(ROOM / VENT / RESI / APPL)
// ---------------------------------------------------------------------------

// Room は室(ROOM の1室)と、その室への換気・居住者・機器の設定。
type Room struct {
	ID   RoomID `json:"id"`
	Name string `json:"name"`

	Volume        *float64 `json:"volume,omitempty"`        // 室容積 [m3]
	HeatCapacity  *float64 `json:"heatCapacity,omitempty"`  // 室内空気に付加する熱容量 [J/K]
	MoistCapacity *float64 `json:"moistCapacity,omitempty"` // 室内空気に付加する湿気容量 [kg/(kg/kg)]

	FloorSolarRatio     *ValueRef `json:"floorSolarRatio,omitempty"`     // 床の日射吸収比率 [-](既定 0.3)
	FurnitureSolarRatio *ValueRef `json:"furnitureSolarRatio,omitempty"` // 家具への日射吸収割合 [-]
	Alc                 *ValueRef `json:"alc,omitempty"`                 // 室内表面熱伝達率 [W/(m2·K)]
	MCAP                *ValueRef `json:"mcap,omitempty"`                // 室内の物体の熱容量 [J/K]
	CM                  *ValueRef `json:"cm,omitempty"`                  // 物体と室内空気の熱コンダクタンス [W/K]
	OTcWeight           *ValueRef `json:"otcWeight,omitempty"`           // 作用温度設定時の対流成分重み [-]

	// PCMFurniture は PCM 内蔵家具。
	PCMFurniture *PCMFurniture `json:"pcmFurniture,omitempty"`
	// FormFactors は形態係数の直接入力。nil なら面積割で近似。
	FormFactors *FormFactors `json:"formFactors,omitempty"`

	Rsrnx         bool `json:"rsrnx,omitempty"`         // 共用壁でない内壁で隣室側表面放射を考慮
	PrintSurface  bool `json:"printSurface,omitempty"`  // 室内表面温度等の出力(*s)
	PrintHeatGain bool `json:"printHeatGain,omitempty"` // 日射・室内発熱取得の出力(*q)
	// PrintSurfaceElements は要素別壁体表面温度の出力(*sfe)。C 版互換の制約で、
	// ある室で true にすると以降に並ぶすべての室でも true でなければならない
	// (Validate が検査する)。
	PrintSurfaceElements bool `json:"printSurfaceElements,omitempty"`

	// Surfaces は部位。並び順が室内表面番号になる。
	Surfaces []*Surface `json:"surfaces,omitempty"`

	// Ventilation は外気導入・すきま風(VENT)。nil なら設定なし。
	Ventilation *Ventilation `json:"ventilation,omitempty"`
	// Occupants は人体発熱・熱環境(RESI)。nil なら設定なし。
	Occupants *Occupants `json:"occupants,omitempty"`
	// Appliances は照明・機器発熱(APPL)。nil なら設定なし。
	Appliances *Appliances `json:"appliances,omitempty"`

	// SupplyAirInlets は室への給気口の数(SYSCMP の `<室名> -Nin <数>`)。室はシステム要素として
	// 組み込まれ、経路(SystemPaths)で室に流入する空気の入口がこの数だけ増える。nil なら指定なし。
	SupplyAirInlets *int `json:"supplyAirInlets,omitempty"`
}

// PCMFurniture は PCM 内蔵家具。
type PCMFurniture struct {
	PCM    PCMID   `json:"pcm"`
	Volume float64 `json:"volume"` // PCM の体積 [m3]
}

// FormFactors は形態係数の直接入力。
type FormFactors struct {
	N      int       `json:"n"`                // 室内表面数
	Values []float64 `json:"values,omitempty"` // f11 f12 ... (N*N 個まで。不足分は 0)
}

// 部位の種類(Surface.Kind)。値は RoomBleExternalWall 等と同じ。
const (
	SurfaceExternalWall = RoomBleExternalWall // 外壁
	SurfaceRoof         = RoomBleRoof         // 屋根
	SurfaceFloor        = RoomBleFloor        // 外気・地中に接する床
	SurfaceInnerWall    = RoomBleInnerWall    // 内壁
	SurfaceCeiling      = RoomBleCeil         // 天井(内部)
	SurfaceInnerFloor   = RoomBleInnerFloor   // 床(内部)
	SurfaceWindow       = RoomBleWindow       // 窓
)

// Surface は室の部位1つ(壁・床・天井・窓)。
type Surface struct {
	// ID は部位のハンドル。放射パネル・部位一体型集熱器をシステム要素として参照するときだけ
	// 使う(Building.SurfaceElement が振る。lift は要素名のある部位に振る)。
	ID SurfaceID `json:"id,omitempty"`
	// Kind は部位の種類(SurfaceExternalWall 等)。
	Kind string `json:"kind"`
	// Area は面積 [m2]。nil(または負)は共用内壁の相手側で、同じ ElementName を持つ
	// 面積正の内壁・天井・床と対になる。
	Area *float64 `json:"area,omitempty"`
	// Wall は壁体。空なら Kind の既定壁体(名前が無く部位が Kind の最後の Wall)、それも
	// 無ければ Walls の最初の壁体(C 版互換。既定壁体番号の初期値が 0 のため)。窓では使わない。
	Wall WallID `json:"wall,omitempty"`
	// Windows は窓の候補(Kind が窓のとき 1 つ以上)。2 つ以上なら WindowSwitch で切り替える。
	Windows []WindowUse `json:"windows,omitempty"`
	// Curtain は条件で開閉するカーテン(窓)。
	Curtain *Curtain `json:"curtain,omitempty"`

	// Exterior は外表面。外壁・屋根・外気床・窓では必須。
	Exterior ExteriorID `json:"exterior,omitempty"`
	// Sunbreak は日除け。
	Sunbreak SunbreakID `json:"sunbreak,omitempty"`
	// NextRoom は隣室。
	NextRoom RoomID `json:"nextRoom,omitempty"`
	// NextRoomCoef は隣室温度係数 [-]。nil なら 1.0。
	NextRoomCoef *float64 `json:"nextRoomCoef,omitempty"`
	// Tnxt は入射日射の隣接空間への分配率 [-]。nil なら壁体の値。
	Tnxt *float64 `json:"tnxt,omitempty"`

	Alc  *ValueRef `json:"alc,omitempty"`  // 室内側対流熱伝達率 [W/(m2·K)]
	Alr  *ValueRef `json:"alr,omitempty"`  // 室内側放射熱伝達率 [W/(m2·K)]
	Fsol *ValueRef `json:"fsol,omitempty"` // 室内表面の日射吸収比率 [-]

	// ElementName は放射パネル・部位一体型集熱器の要素名(`i=`)。SYSCMP/SYSPTH から
	// この名前で参照され、共用内壁の左右を結ぶキーにもなる。
	ElementName string `json:"elementName,omitempty"`
	// ShadingFace は日影計算の受照面(`rmp=`。外形面の RMP・WD、種類 RMP の多角形)。
	// 日影計算(Building.Facades がある場合)の日射・形態係数をこの面から受け取る。
	ShadingFace FaceID `json:"shadingFace,omitempty"`
	// WindowSwitch は窓の切替スケジュール(`sw=`)。
	WindowSwitch SwitchID `json:"windowSwitch,omitempty"`

	PVCap *float64 `json:"pvCap,omitempty"` // 太陽電池アレイの定格発電量 [W]
	Wsu   *float64 `json:"wsu,omitempty"`   // 集熱屋根の通気層上側の幅 [m]
	Wsd   *float64 `json:"wsd,omitempty"`   // 集熱屋根の通気層下側の幅 [m]
	Ndiv  *int     `json:"ndiv,omitempty"`  // 空気式集熱器の流れ方向の分割数

	PrintWallTemp bool `json:"printWallTemp,omitempty"` // 壁体内部温度の出力(*p)
	PrintShadow   bool `json:"printShadow,omitempty"`   // 日除けの影面積の出力(*shd)

	// exteriorByE は lift がテキストの `e=<外表面名>` から Exterior を決めたこと(JSON には出ない)。
	// 外壁・屋根・外気床・窓は通常ラベル `<外表面名>:` で書くが、e= で書いた部位は、外表面が
	// 1つも無いときに C版が e= の入力エラーを出す(buildRoom。roomSurfaceExterior)。
	exteriorByE bool
}

// WindowUse は部位が使う窓の候補。
type WindowUse struct {
	// Mark は窓の切替スケジュールで使う窓コード(1 文字)。空ならコードなし。
	Mark   string   `json:"mark,omitempty"`
	Window WindowID `json:"window"`
}

// Curtain は条件で開閉するカーテン(`if (<条件式>) <窓名>`)。
type Curtain struct {
	// Condition は条件式。テキストの `LD_Tr > 27` は
	// Condition{Left: ElementVar(ElementID(ld), "Tr"), Op: ">", Right: ExprVar("27")}。
	// 名前は制御(CONTL)の条件式と同じく VarRef で持ち、lower が名前に戻す(改名に追随する)。
	Condition Condition `json:"condition"`
	Window    WindowID  `json:"window"`
	// InitialResistance が true なら構築直後の部位の熱抵抗をこの窓の値にする
	// (テキストで `if` を窓名より後ろに書いた場合。false なら最後の候補窓の値)。
	InitialResistance bool `json:"initialResistance,omitempty"`

	// text・textCode は lift が読んだテキストの条件式と、そのときの Condition の文字列表現
	// (JSON には出ない)。Condition がそこから変わっていなければ build はテキストの条件式を
	// そのまま使う(conditionText)。
	text, textCode string
}

// Ventilation は外気導入・すきま風。実際の風量は Rate × スケジュール値。
type Ventilation struct {
	Outdoor      *AirFlow `json:"outdoor,omitempty"`      // 外気導入(Vent=)
	Infiltration *AirFlow `json:"infiltration,omitempty"` // すきま風(Inf=)
}

// AirFlow は基準風量とスケジュール。
type AirFlow struct {
	Rate     float64  `json:"rate"` // 基準風量 [kg/s]
	Schedule ValueRef `json:"schedule"`
}

// Occupants は居住者(RESI)。
type Occupants struct {
	// Human は人体発熱。nil なら設定なし。
	Human *Human `json:"human,omitempty"`
	// Comfort は熱環境(PMV)の条件。非 nil なら PMV を出力する。
	Comfort *Comfort `json:"comfort,omitempty"`
}

// Human は人体発熱。在室人数 = Count × Occupancy。
type Human struct {
	Count     float64  `json:"count"` // 基準人数 [人]
	Occupancy ValueRef `json:"occupancy"`
	WorkLevel ValueRef `json:"workLevel"`
}

// Comfort は PMV 計算の条件。
type Comfort struct {
	Met          ValueRef `json:"met"`          // 代謝率 [met]
	Clo          ValueRef `json:"clo"`          // 着衣量 [clo]
	WindVelocity ValueRef `json:"windVelocity"` // 室内風速 [m/s]
}

// Appliances は照明・機器(APPL)。各項目 nil なら設定なし。
type Appliances struct {
	Light       *Light        `json:"light,omitempty"`
	Sensible    *SensibleHeat `json:"sensible,omitempty"`
	Latent      *Load         `json:"latent,omitempty"`
	Electricity *Load         `json:"electricity,omitempty"`
	Gas         *Load         `json:"gas,omitempty"`
}

// Light は照明。
type Light struct {
	Power    float64  `json:"power"`          // 基準消費電力 [W]
	Type     string   `json:"type,omitempty"` // 器具タイプ(先頭1文字だけが使われる)
	Schedule ValueRef `json:"schedule"`
}

// SensibleHeat は機器顕熱。
type SensibleHeat struct {
	Convective float64  `json:"convective"` // 対流成分 [W]
	Radiative  float64  `json:"radiative"`  // 放射成分 [W]
	Schedule   ValueRef `json:"schedule"`
}

// Load は基準値とスケジュール(機器潜熱・電力・ガス)。
type Load struct {
	Value    float64  `json:"value"` // 基準値 [W]
	Schedule ValueRef `json:"schedule"`
}

// InterRoomVent は室間相互換気。2室の間で双方向に空気が入れ替わる。
type InterRoomVent struct {
	ID    InterRoomVentID `json:"id"`
	Room1 RoomID          `json:"room1"`
	Room2 RoomID          `json:"room2"`
	// Schedule は換気量 [kg/s] の設定値スケジュール(内部変数は使えない)。
	Schedule ScheduleID `json:"schedule"`
}

// ---------------------------------------------------------------------------
// スケジュール(SCHTB / SCHNM)
// ---------------------------------------------------------------------------

// Season は季節設定。
type Season struct {
	ID      SeasonID       `json:"id"`
	Name    string         `json:"name"`
	Periods []SeasonPeriod `json:"periods,omitempty"`
}

// WeekdaySet は曜日設定。Days は "Mon" "Tue" "Wed" "Thu" "Fri" "Sat" "Sun" "Hol"。
type WeekdaySet struct {
	ID   WeekdaySetID `json:"id"`
	Name string       `json:"name"`
	Days []string     `json:"days,omitempty"`
}

// DaySchedule は1日の設定値スケジュール。年間一定のスケジュールとしても参照できる。
type DaySchedule struct {
	ID      ScheduleID       `json:"id"`
	Name    string           `json:"name"`
	Periods []DayValuePeriod `json:"periods,omitempty"`
}

// DaySwitch は1日の切替スケジュール。年間一定の切替スケジュールとしても参照できる。
type DaySwitch struct {
	ID      SwitchID          `json:"id"`
	Name    string            `json:"name"`
	Periods []DaySwitchPeriod `json:"periods,omitempty"`
}

// Schedule は年間の設定値スケジュール。Entries は後のものが先のものを上書きする。
type Schedule struct {
	ID      ScheduleID      `json:"id"`
	Name    string          `json:"name"`
	Entries []ScheduleEntry `json:"entries,omitempty"`

	// seq は lift が読んだ SCHNM での並び(1始まり。0 は不明。JSON には出ない。annualScheduleDefs)。
	seq int
}

// ScheduleEntry は年間設定値スケジュールの1要素。
type ScheduleEntry struct {
	Day      ScheduleID   `json:"day"`                // 1日の設定値スケジュール(DaySchedules の要素)
	Season   SeasonID     `json:"season,omitempty"`   // 空なら年間
	Weekdays WeekdaySetID `json:"weekdays,omitempty"` // 空なら全曜日
}

// SwitchSchedule は年間の切替スケジュール。
type SwitchSchedule struct {
	ID      SwitchID      `json:"id"`
	Name    string        `json:"name"`
	Entries []SwitchEntry `json:"entries,omitempty"`

	// seq は Schedule.seq と同じ。
	seq int
}

// SwitchEntry は年間切替スケジュールの1要素。
type SwitchEntry struct {
	Day      SwitchID     `json:"day"` // 1日の切替スケジュール(DaySwitches の要素)
	Season   SeasonID     `json:"season,omitempty"`
	Weekdays WeekdaySetID `json:"weekdays,omitempty"`
}

// ---------------------------------------------------------------------------
// Raw(未モデル化のセクション)
// ---------------------------------------------------------------------------

// RawSection は Building でまだ表現しないセクションをそのまま運ぶ。
type RawSection struct {
	// After は、元の入力でこのセクションの直前にあった Building のセクション名
	// (liftSectionOrder の名前。"TITLE" "GDAT" … "COORDNT" … "CONTL")。
	// 空なら先頭。lower はそのセクションの直後(同じ After の Raw どうしは並び順)に書く。
	After string `json:"after,omitempty"`
	// Section はセクションの中身(InputDocument の断片)。
	Section InputSection `json:"section"`
}

// rawSectionJSON は RawSection.Section を JSON にするときの形(空のフィールドを省く)。
type rawSectionJSON struct {
	Name   string       `json:"name"`
	Vcfile *VcfileInput `json:"vcfile,omitempty"`
}

// MarshalJSON は未モデル化セクションの中身だけを書く。
func (r RawSection) MarshalJSON() ([]byte, error) {
	s := &r.Section
	if s.Title != "" || s.Gdat != nil || s.Exsrf != nil || s.Sunbrk != nil || s.PCM != nil ||
		s.Wall != nil || s.WallCatalog != nil || s.Window != nil || s.Room != nil ||
		s.Vent != nil || s.Resi != nil || s.Appl != nil || s.Eqcat != nil || s.RefCompressors != nil ||
		s.PumpFanCurves != nil || s.Compnt != nil || s.Path != nil || s.Contl != nil ||
		s.Divid != nil || s.Coordnt != nil || s.Obs != nil || s.Tree != nil || s.Polygon != nil || s.Shdschtb != nil {
		return nil, fmt.Errorf("eeslism: RawSection %s に Building で表すセクションの内容があります", s.Name)
	}
	return json.Marshal(struct {
		After   string         `json:"after,omitempty"`
		Section rawSectionJSON `json:"section"`
	}{r.After, rawSectionJSON{Name: s.Name, Vcfile: s.Vcfile}})
}

// UnmarshalJSON は MarshalJSON の形を読む。
func (r *RawSection) UnmarshalJSON(data []byte) error {
	var v struct {
		After   string         `json:"after"`
		Section rawSectionJSON `json:"section"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	s := v.Section
	r.After = v.After
	r.Section = InputSection{Name: s.Name, Vcfile: s.Vcfile}
	return nil
}

// ---------------------------------------------------------------------------
// element の実装
// ---------------------------------------------------------------------------

func (e *ExteriorSurface) elemID() string         { return string(e.ID) }
func (e *ExteriorSurface) setElemID(id string)    { e.ID = ExteriorID(id) }
func (e *ExteriorSurface) elemName() string       { return e.Name }
func (e *Material) elemID() string                { return string(e.ID) }
func (e *Material) setElemID(id string)           { e.ID = MaterialID(id) }
func (e *Material) elemName() string              { return e.Name }
func (e *Wall) elemID() string                    { return string(e.ID) }
func (e *Wall) setElemID(id string)               { e.ID = WallID(id) }
func (e *Wall) elemName() string                  { return e.Name }
func (e *Window) elemID() string                  { return string(e.ID) }
func (e *Window) setElemID(id string)             { e.ID = WindowID(id) }
func (e *Window) elemName() string                { return e.Name }
func (e *Sunbreak) elemID() string                { return string(e.ID) }
func (e *Sunbreak) setElemID(id string)           { e.ID = SunbreakID(id) }
func (e *Sunbreak) elemName() string              { return e.Name }
func (e *PhaseChangeMaterial) elemID() string     { return string(e.ID) }
func (e *PhaseChangeMaterial) setElemID(s string) { e.ID = PCMID(s) }
func (e *PhaseChangeMaterial) elemName() string   { return e.Name }
func (e *Room) elemID() string                    { return string(e.ID) }
func (e *Room) setElemID(id string)               { e.ID = RoomID(id) }
func (e *Room) elemName() string                  { return e.Name }
func (e *InterRoomVent) elemID() string           { return string(e.ID) }
func (e *InterRoomVent) setElemID(id string)      { e.ID = InterRoomVentID(id) }
func (e *InterRoomVent) elemName() string         { return "" }
func (e *Season) elemID() string                  { return string(e.ID) }
func (e *Season) setElemID(id string)             { e.ID = SeasonID(id) }
func (e *Season) elemName() string                { return e.Name }
func (e *WeekdaySet) elemID() string              { return string(e.ID) }
func (e *WeekdaySet) setElemID(id string)         { e.ID = WeekdaySetID(id) }
func (e *WeekdaySet) elemName() string            { return e.Name }
func (e *DaySchedule) elemID() string             { return string(e.ID) }
func (e *DaySchedule) setElemID(id string)        { e.ID = ScheduleID(id) }
func (e *DaySchedule) elemName() string           { return e.Name }
func (e *DaySwitch) elemID() string               { return string(e.ID) }
func (e *DaySwitch) setElemID(id string)          { e.ID = SwitchID(id) }
func (e *DaySwitch) elemName() string             { return e.Name }
func (e *Schedule) elemID() string                { return string(e.ID) }
func (e *Schedule) setElemID(id string)           { e.ID = ScheduleID(id) }
func (e *Schedule) elemName() string              { return e.Name }
func (e *SwitchSchedule) elemID() string          { return string(e.ID) }
func (e *SwitchSchedule) setElemID(id string)     { e.ID = SwitchID(id) }
func (e *SwitchSchedule) elemName() string        { return e.Name }

// ---------------------------------------------------------------------------
// 参照の走査
// ---------------------------------------------------------------------------

// refVisitor は Building 内の参照1つを受け取る。path は参照元のパス、id は参照先。
type refVisitor func(path string, id string)

// forEachRef は Building 内のすべてのハンドル参照を訪ねる
// (Validate の参照切れ検査と Remove の被参照検査が使う)。
func (b *Building) forEachRef(visit refVisitor) {
	vr := func(path string, v *ValueRef) {
		if v != nil && v.Schedule != "" {
			visit(path+".schedule", string(v.Schedule))
		}
	}
	alo := func(path string, a ExteriorAlo) {
		if a.Kind == AloSpecName {
			vr(path+".ref", a.Ref)
		}
	}
	if b.Exterior != nil {
		alo("exterior.alo", b.Exterior.Alo)
	}
	for i, e := range b.ExteriorSurfaces.items {
		p := elemPath("exteriorSurfaces", i, e.Name)
		if e.Azimuth.Kind == AzimuthRelative {
			visit(p+".azimuth.ref", string(e.Azimuth.Ref))
		}
		alo(p+".alo", e.Alo)
	}
	for i, w := range b.Walls.items {
		p := elemPath("walls", i, w.Name)
		for j, l := range w.Layers {
			lp := fmt.Sprintf("%s.layers[%d]", p, j)
			if !l.Panel {
				visit(lp+".material", string(l.Material))
			}
			if l.PCM != nil {
				visit(lp+".pcm.pcm", string(l.PCM.PCM))
			}
		}
	}
	for i, r := range b.Rooms.items {
		p := elemPath("rooms", i, r.Name)
		vr(p+".floorSolarRatio", r.FloorSolarRatio)
		vr(p+".furnitureSolarRatio", r.FurnitureSolarRatio)
		vr(p+".alc", r.Alc)
		vr(p+".mcap", r.MCAP)
		vr(p+".cm", r.CM)
		vr(p+".otcWeight", r.OTcWeight)
		if r.PCMFurniture != nil {
			visit(p+".pcmFurniture.pcm", string(r.PCMFurniture.PCM))
		}
		for j, s := range r.Surfaces {
			sp := fmt.Sprintf("%s.surfaces[%d]", p, j)
			if s.Wall != "" {
				visit(sp+".wall", string(s.Wall))
			}
			for k, w := range s.Windows {
				visit(fmt.Sprintf("%s.windows[%d].window", sp, k), string(w.Window))
			}
			if s.Curtain != nil {
				visit(sp+".curtain.window", string(s.Curtain.Window))
				visitCondition(visit, sp+".curtain.condition", &s.Curtain.Condition)
			}
			if s.Exterior != "" {
				visit(sp+".exterior", string(s.Exterior))
			}
			if s.Sunbreak != "" {
				visit(sp+".sunbreak", string(s.Sunbreak))
			}
			if s.NextRoom != "" {
				visit(sp+".nextRoom", string(s.NextRoom))
			}
			if s.WindowSwitch != "" {
				visit(sp+".windowSwitch", string(s.WindowSwitch))
			}
			vr(sp+".alc", s.Alc)
			vr(sp+".alr", s.Alr)
			vr(sp+".fsol", s.Fsol)
		}
		if v := r.Ventilation; v != nil {
			if v.Outdoor != nil {
				vr(p+".ventilation.outdoor", &v.Outdoor.Schedule)
			}
			if v.Infiltration != nil {
				vr(p+".ventilation.infiltration", &v.Infiltration.Schedule)
			}
		}
		if o := r.Occupants; o != nil {
			if o.Human != nil {
				vr(p+".occupants.human.occupancy", &o.Human.Occupancy)
				vr(p+".occupants.human.workLevel", &o.Human.WorkLevel)
			}
			if o.Comfort != nil {
				vr(p+".occupants.comfort.met", &o.Comfort.Met)
				vr(p+".occupants.comfort.clo", &o.Comfort.Clo)
				vr(p+".occupants.comfort.windVelocity", &o.Comfort.WindVelocity)
			}
		}
		if a := r.Appliances; a != nil {
			if a.Light != nil {
				vr(p+".appliances.light", &a.Light.Schedule)
			}
			if a.Sensible != nil {
				vr(p+".appliances.sensible", &a.Sensible.Schedule)
			}
			if a.Latent != nil {
				vr(p+".appliances.latent", &a.Latent.Schedule)
			}
			if a.Electricity != nil {
				vr(p+".appliances.electricity", &a.Electricity.Schedule)
			}
			if a.Gas != nil {
				vr(p+".appliances.gas", &a.Gas.Schedule)
			}
		}
	}
	for i, v := range b.InterRoomVents.items {
		p := fmt.Sprintf("interRoomVents[%d]", i)
		visit(p+".room1", string(v.Room1))
		visit(p+".room2", string(v.Room2))
		visit(p+".schedule", string(v.Schedule))
	}
	for i, s := range b.Schedules.items {
		p := elemPath("schedules", i, s.Name)
		for j, e := range s.Entries {
			ep := fmt.Sprintf("%s.entries[%d]", p, j)
			visit(ep+".day", string(e.Day))
			if e.Season != "" {
				visit(ep+".season", string(e.Season))
			}
			if e.Weekdays != "" {
				visit(ep+".weekdays", string(e.Weekdays))
			}
		}
	}
	for i, s := range b.SwitchSchedules.items {
		p := elemPath("switchSchedules", i, s.Name)
		for j, e := range s.Entries {
			ep := fmt.Sprintf("%s.entries[%d]", p, j)
			visit(ep+".day", string(e.Day))
			if e.Season != "" {
				visit(ep+".season", string(e.Season))
			}
			if e.Weekdays != "" {
				visit(ep+".weekdays", string(e.Weekdays))
			}
		}
	}
	b.forEachSystemRef(visit)
	b.forEachGeometryRef(visit)
}

// referrers は id を参照している箇所のパスを返す。名前の無い既定壁体は、
// 壁体を指定しない同じ部位の部位からも暗黙に参照される。
func (b *Building) referrers(id string) []string {
	var refs []string
	b.forEachRef(func(path, ref string) {
		if ref == id {
			refs = append(refs, path)
		}
	})
	// 三方弁の2つ目の弁・室の放射パネルの部位は、要素(室)と一緒に消える
	also := map[string]bool{}
	if c := b.Components.Get(ComponentID(id)); c != nil && c.PairName != "" {
		also[string(SecondValve(c.ID))] = true
	}
	if r := b.Rooms.Get(RoomID(id)); r != nil {
		for _, s := range r.Surfaces {
			if s.ID != "" {
				also[string(s.ID)] = true
			}
		}
	}
	for _, c := range b.geometryChildren(id) { // 外形面の日よけ・受照面・窓
		also[c] = true
	}
	if len(also) > 0 {
		b.forEachRef(func(path, ref string) {
			if also[ref] {
				refs = append(refs, path)
			}
		})
	}
	if w := b.Walls.Get(WallID(id)); w != nil {
		for i, r := range b.Rooms.items {
			for j, s := range r.Surfaces {
				if s.Wall == "" && s.Kind != "" && s.Kind != SurfaceWindow && b.defaultWall(s.Kind) == w {
					refs = append(refs, fmt.Sprintf("%s.surfaces[%d] (既定壁体)", elemPath("rooms", i, r.Name), j))
				}
			}
		}
	}
	return refs
}

// needsCatalogAli は、壁体があるのに材料 "ali"(室内側の表面熱伝達)が b.Materials に無いか。
// そのとき計算はカタログの wbmlist.efl の "ali" を使う(Material の説明)。
func (b *Building) needsCatalogAli() bool {
	if b.Walls.Len() == 0 {
		return false
	}
	_, ok := b.Materials.IDByName("ali")
	return !ok
}

// defaultAli は FormatMaterials が "ali" の無い Building に書き足す値(Base/wbmlist.efl と同じ)。
var defaultAli = WallMaterial{Code: "ali", Cond: 9.3, Cro: 0}

// defaultWall は壁体を指定しない部位 kind が使う壁体を返す。名前が無く部位が kind の
// 最後の壁体、それが無ければ最初の壁体(buildRoom の既定壁体番号 DFWL の初期値が 0 のため)。
// 壁体が1つも無ければ nil。
func (b *Building) defaultWall(kind string) *Wall {
	var d *Wall
	for _, w := range b.Walls.items {
		if kind != "" && w.Name == "" && w.Kind != "" && w.Kind[0] == kind[0] {
			d = w
		}
	}
	if d == nil && b.Walls.Len() > 0 {
		d = b.Walls.items[0]
	}
	return d
}

// elemPath は "rooms[居間]" のようなパスを作る。名前が無ければ添字。
func elemPath(coll string, i int, name string) string {
	if name == "" {
		return fmt.Sprintf("%s[%d]", coll, i)
	}
	return fmt.Sprintf("%s[%s]", coll, name)
}

// ---------------------------------------------------------------------------
// 既定値
// ---------------------------------------------------------------------------

// EffectiveDefaults は、既定値が定数で決まる未指定(nil)の項目に build と同じ既定値を
// 入れた複製を返す。lower して計算した結果は元の Building と同じになる。
//
// 埋める項目: 外表面の傾斜角・反射率・土の熱拡散率、壁体の放射率・日射吸収率・
// 太陽電池の補正係数・パネル有効度、窓の透過率・吸収日射取得率・熱抵抗・放射率・
// 入射角特性、PCM の特性曲線番号・温度分割数・重み係数・収束判定、GDAT の時間間隔・
// 初期温度。既定値が文脈で変わるもの(部位の Tnxt・隣室温度係数、PCM の
// minTempChange 等)や、未指定と既定値の指定で挙動が変わるものは nil のまま。
func (b *Building) EffectiveDefaults() *Building {
	c := b.Clone()
	f := func(p **float64, v float64) {
		if *p == nil {
			*p = Float64Ptr(v)
		}
	}
	n := func(p **int, v int) {
		if *p == nil {
			*p = IntPtr(v)
		}
	}
	dfrg := 0.0
	if c.Exterior != nil {
		dfrg = c.Exterior.GroundReflectance
	}
	for _, e := range c.ExteriorSurfaces.items {
		special := e.Name == "Hor" || e.Name == "EarthSf"
		if special {
			f(&e.Tilt, 0.0)
			f(&e.GroundReflectance, 0.0)
		} else {
			f(&e.Tilt, 90.0)
			f(&e.GroundReflectance, dfrg)
		}
		f(&e.SoilDiffusivity, 0.36e-6)
	}
	for _, w := range c.Walls.items {
		f(&w.Ei, 0.9)
		f(&w.Eo, 0.9)
		f(&w.As, 0.7)
		f(&w.Esu, 0.9)
		f(&w.Esd, 0.9)
		f(&w.Eg, 0.9)
		f(&w.Eb, 0.9)
		f(&w.KHD, 1.0)
		f(&w.KPD, 0.95)
		f(&w.KPM, 0.94)
		f(&w.KPA, 0.97)
		f(&w.EffInv, 0.9)
		f(&w.Apmax, -0.41)
		f(&w.Ap, 10.0)
		for i := range w.Layers {
			if w.Layers[i].Panel {
				f(&w.Layers[i].PanelEfficiency, 0.7)
			}
		}
	}
	for _, w := range c.Windows.items {
		f(&w.SolarTransmittance, 0.0)
		f(&w.AbsorbedSolarGain, 0.0)
		f(&w.ThermalResistance, 0.0)
		f(&w.Ei, 0.9)
		f(&w.Eo, 0.9)
		if w.Cidtype == "" {
			w.Cidtype = "N"
		}
	}
	for _, p := range c.PCMs.items {
		n(&p.Ctype, 2)
		n(&p.DivTemp, 1)
		f(&p.NWeight, 0.5)
		f(&p.IterateJudge, 0.05)
	}
	if c.Run != nil && c.Run.Run != nil {
		n(&c.Run.Run.TimeStep, 3600)
		f(&c.Run.Run.InitialTemp, 15.0)
	}
	return c
}
