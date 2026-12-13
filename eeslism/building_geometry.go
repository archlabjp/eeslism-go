package eeslism

import (
	"fmt"
	"strings"
)

/*
building_geometry.go (Building の日影計算の幾何: DIVID・COORDNT・OBS・TREE・POLYGON・SHDSCHTB)

外部障害物による日影・形態係数の計算(C版 higuchi 追加分。e79.go の newShadowCalc)の入力を
Building の型で表す。テキストとの対応:

	DIVID     → Building.ShadowOptions(ShadowOptions)
	COORDNT   → Building.Facades(Facade。BDP 1つ = 1要素。SBLK は Facade.Sunblocks、RMP は
	            Facade.Faces、WD は ReceivingFace.Windows)
	OBS       → Building.Obstacles(Obstacle)
	TREE      → Building.Trees(Tree)
	POLYGON   → Building.Polygons(Polygon)
	SHDSCHTB  → Building.ShadingSchedules(ShadingSchedule)

名前による対応はハンドル(ID)で持つ:

  - 室の部位の `rmp=<受照面名>` → Surface.ShadingFace(FaceID)。受照面は RMP(ReceivingFace)・
    WD(FaceWindow)・種類 RMP の多角形(Polygon。FaceID(PolygonID))のどれか。
  - BDP の `-exs <外表面名>` → Facade.Exterior(ExteriorID)。
  - SHDSCHTB の対象 `<被受照面名>` → ShadingSchedule.Target(CasterID)と Part。被受照面(影を落とす面)を
    作る要素は日よけ(Sunblock)・障害物(Obstacle)・樹木(Tree)・種類 OBS の多角形(Polygon)。

改名すると lower が新しい名前を書くので参照は追随する。lift で解決できなかった名前は "?名前"
(UnresolvedRef)で持つ。C版はこれらの名前が見つからなくても入力エラーにせず計算する(`rmp=` と
SHDSCHTB は何にも結び付かず、`-exs` はメッセージを出して方位角・傾斜角 0)ので、Validate も
"?名前" をエラーにしない(lower が同じ名前を書き、テキストと同じ計算になる)。

単位は SI(長さ m、角度 deg)。テキストで mm の DIVID の `DE` だけ lower/lift が換算する。
日影計算は COORDNT(Facades)が1つ以上あるときだけ行われる(Facades が無ければ他の幾何は計算に効かない)。
*/

// ---------------------------------------------------------------------------
// ハンドル(ID)
// ---------------------------------------------------------------------------

// FacadeID は建物の外形面(COORDNT の BDP 1つ)のハンドル。
type FacadeID string

// SunblockID は外形面に付く日よけ(COORDNT の SBLK)のハンドル。Building 全体で一意
// ("sblk1"…。lift が振る。プログラムで作るときは Building.FacadeSunblock で振る)。
type SunblockID string

// FaceID は受照面(日影計算の結果を室の部位に渡す面)のハンドル。次のいずれか:
//   - 外形面の RMP(ReceivingFace.ID。"rmp1"…)
//   - RMP の窓 WD(FaceWindow.ID。"wd1"…)
//   - 種類 RMP の多角形(FaceID(PolygonID))
//
// RMP・WD の ID は Building 全体で一意(lift が振る。プログラムで作るときは
// Building.FacadeFace / Building.FacadeWindow で振る)。
type FaceID string

// ObstacleID は外部障害物(OBS の1行)のハンドル。
type ObstacleID string

// TreeID は樹木(TREE の1行)のハンドル。
type TreeID string

// PolygonID は多角形(POLYGON の1行)のハンドル。
type PolygonID string

// ShadingScheduleID は日射遮蔽率のスケジュール(SHDSCHTB の1行)のハンドル。
type ShadingScheduleID string

// CasterID は被受照面(影を落とす面)を作る要素のハンドル。次のいずれか:
// SunblockID・ObstacleID・TreeID・PolygonID(種類 OBS)。CasterID(id) で変換して使う。
type CasterID string

// ---------------------------------------------------------------------------
// 型
// ---------------------------------------------------------------------------

// ShadowOptions は日影計算の分割・精度(DIVID)。
type ShadowOptions struct {
	// CellSize は影の計算で壁面を分割する微小四角形の一辺 [m](`DE`。テキストは mm)。nil なら 0.1 m。
	CellSize *float64 `json:"cellSize,omitempty"`
	// MonteCarloRays は形態係数を求めるモンテカルロ法の射出数(`MONT`)。0 以下なら形態係数を
	// 計算しない。nil なら 1000。
	MonteCarloRays *int `json:"monteCarloRays,omitempty"`

	// textCellMM は lift が読んだテキストの DE [mm](JSON には出ない。cellSizeMM)。
	textCellMM *float64
}

// cellSizeMM は CellSize [mm](build 用。CellSize は nil でないこと)。lift が読んだテキストの値から
// CellSize が変わっていなければその値、そうでなければ lower と同じ逆換算(mmFromM)。
func (o *ShadowOptions) cellSizeMM() float64 {
	if o.textCellMM != nil && *o.textCellMM/1000. == *o.CellSize {
		return *o.textCellMM
	}
	return *mmFromM(o.CellSize)
}

// Facade は建物の外形面(COORDNT の `BDP`。壁面・屋根面)。面内の座標系の原点(左下)と向きを持ち、
// 日よけ(Sunblocks)と受照面(Faces)をその面内の座標で置く。並び順が受照面・被受照面の順。
type Facade struct {
	ID   FacadeID `json:"id"`
	Name string   `json:"name"`
	// Origin は左下頂点の座標 [m](`-xyz`)。nil なら原点。
	Origin *Point3D `json:"origin,omitempty"`
	// Exterior は向きを取る外表面(`-exs`)。その方位角・傾斜角を使う(Azimuth・Tilt があればそちらが優先)。
	Exterior ExteriorID `json:"exterior,omitempty"`
	// Azimuth は方位角 [deg](`-WA`)、Tilt は傾斜角 [deg](`-WB`)。nil なら Exterior の値(それも無ければ 0)。
	Azimuth *float64 `json:"azimuth,omitempty"`
	Tilt    *float64 `json:"tilt,omitempty"`
	// Size は面の巾・高さ [m](`-WH`)。計算では使われない(C版も読み捨てる)。
	Size *SizeWH `json:"size,omitempty"`
	// Sunblocks は面に付く日よけ(`SBLK`)。
	Sunblocks []*Sunblock `json:"sunblocks,omitempty"`
	// Faces は面内の受照面(`RMP`)。
	Faces []*ReceivingFace `json:"faces,omitempty"`
}

// Sunblock は外形面に付く日よけ(`SBLK <種類> <名前> ...`)。フィールドは SunbreakDef と同じ
// (Type は SunbreakHisasi 等。どの寸法・角度・反射率が書けるかは種類で決まる)。
// SUNBRK の日除け(Sunbreak)とは別物で、こちらは被受照面になる立体形状。
type Sunblock struct {
	ID SunblockID `json:"id,omitempty"`
	SunbreakDef
}

// ReceivingFace は受照面(`RMP <名前> <壁名称> ...`)。室の部位が Surface.ShadingFace で参照し、
// 日影・日射・形態係数の計算結果を受け取る。
type ReceivingFace struct {
	ID   FaceID `json:"id,omitempty"`
	Name string `json:"name"`
	// WallName は壁名称(`<wallname>`)。計算では使われない(C版も)が、テキストでは必須の語。
	WallName string `json:"wallName"`
	// Origin は外形面の中での左下頂点 [m](`-xyb`)。
	Origin *Point2D `json:"origin,omitempty"`
	// Size は巾・高さ [m](`-WH`)。
	Size *SizeWH `json:"size,omitempty"`
	// Reflectance は日射反射率 [-](`-ref`。既定 0)。
	Reflectance *float64 `json:"reflectance,omitempty"`
	// GroundDistance は前面地面の代表点までの距離 [m](`-grpx`。既定 1)。
	GroundDistance *float64 `json:"groundDistance,omitempty"`
	// Color は CG 確認用の色(`-rgb`。計算に効かない。既定 (0.9, 0.9, 0.9))。
	Color *ColorRGB `json:"color,omitempty"`
	// Windows は受照面の中の窓(`WD`)。
	Windows []*FaceWindow `json:"windows,omitempty"`
}

// FaceWindow は受照面の中の窓(`WD <名前> ...`)。それ自体も受照面で、室の窓の部位が
// Surface.ShadingFace で参照する。フィールドは RmpWindowDef と同じ(Origin は受照面の中での左下 [m])。
type FaceWindow struct {
	ID FaceID `json:"id,omitempty"`
	RmpWindowDef
}

// Obstacle は外部障害物(OBS の1行)。フィールドは ObsDef と同じ(Shape は ObsShapeRect 等。
// どの寸法・向き・反射率が書けるかは形状で決まる)。
type Obstacle struct {
	ID ObstacleID `json:"id"`
	ObsDef
}

// Tree は樹木(TREE の1行)。フィールドは TreeDef と同じ(Type は TreeTypeA)。
type Tree struct {
	ID TreeID `json:"id"`
	TreeDef
}

// Polygon は多角形(POLYGON の1行)。種類 RMP は受照面(室の部位が FaceID(id) で参照する)、
// 種類 OBS は被受照面(障害物)。フィールドは PolygonDef と同じ(頂点数は len(Vertices)。3 以上)。
type Polygon struct {
	ID PolygonID `json:"id"`
	PolygonDef
}

// ShadingSchedule は被受照面の日射遮蔽率の季節変化(SHDSCHTB の1行。落葉樹など)。
// 対象の被受照面すべてに Periods を当てる(同じ対象の行が複数あれば後の行が上書きする)。
type ShadingSchedule struct {
	ID ShadingScheduleID `json:"id"`
	// Target は対象の要素(日よけ・障害物・樹木・種類 OBS の多角形)。
	Target CasterID `json:"target"`
	// Part は要素の中の面(テキストの被受照面名の接頭辞・接尾辞)。"" は要素の名前そのものの面
	// (樹木は葉部の16面、バルコニー・直方体は1面目、それ以外は唯一の面)。
	// バルコニー(SunbreakBarukoni)は "2"〜"5"、直方体の障害物(ObsShapeCube)は "2"〜"4"
	// (被受照面名 "<Part><名前>")、樹木は幹の "m1"〜"m4"(被受照面名 "<名前>-<Part>")。
	Part string `json:"part,omitempty"`
	// Periods は期間ごとの日射遮蔽率(12 個まで)。
	Periods []ShadPeriod `json:"periods,omitempty"`
}

// ---------------------------------------------------------------------------
// コレクション・element
// ---------------------------------------------------------------------------

// initGeometry は幾何のコレクションの ID 接頭辞と Building への逆参照を設定する(init から呼ぶ)。
func (b *Building) initGeometry() {
	b.Facades.b, b.Facades.prefix = b, "bdp"
	b.Obstacles.b, b.Obstacles.prefix = b, "obs"
	b.Trees.b, b.Trees.prefix = b, "tree"
	b.Polygons.b, b.Polygons.prefix = b, "poly"
	b.ShadingSchedules.b, b.ShadingSchedules.prefix = b, "shd"
}

func (e *Facade) elemID() string               { return string(e.ID) }
func (e *Facade) setElemID(id string)          { e.ID = FacadeID(id) }
func (e *Facade) elemName() string             { return e.Name }
func (e *Obstacle) elemID() string             { return string(e.ID) }
func (e *Obstacle) setElemID(id string)        { e.ID = ObstacleID(id) }
func (e *Obstacle) elemName() string           { return e.Name }
func (e *Tree) elemID() string                 { return string(e.ID) }
func (e *Tree) setElemID(id string)            { e.ID = TreeID(id) }
func (e *Tree) elemName() string               { return e.Name }
func (e *Polygon) elemID() string              { return string(e.ID) }
func (e *Polygon) setElemID(id string)         { e.ID = PolygonID(id) }
func (e *Polygon) elemName() string            { return e.Name }
func (e *ShadingSchedule) elemID() string      { return string(e.ID) }
func (e *ShadingSchedule) setElemID(id string) { e.ID = ShadingScheduleID(id) }
func (e *ShadingSchedule) elemName() string    { return "" }

// ---------------------------------------------------------------------------
// 入れ子の要素の ID
// ---------------------------------------------------------------------------

// FacadeFace は外形面 facade の index 番目の受照面(RMP)のハンドルを返す。ID が無ければ新しく振る。
// 受照面が無ければ ""。
func (b *Building) FacadeFace(facade FacadeID, index int) FaceID {
	f := b.Facades.Get(facade)
	if f == nil || index < 0 || index >= len(f.Faces) || f.Faces[index] == nil {
		return ""
	}
	rf := f.Faces[index]
	if rf.ID == "" {
		rf.ID = FaceID(b.newGeometryID("rmp"))
	}
	return rf.ID
}

// FacadeWindow は外形面 facade の face 番目の受照面の index 番目の窓(WD)のハンドルを返す。
// ID が無ければ新しく振る。窓が無ければ ""。
func (b *Building) FacadeWindow(facade FacadeID, face, index int) FaceID {
	f := b.Facades.Get(facade)
	if f == nil || face < 0 || face >= len(f.Faces) || f.Faces[face] == nil {
		return ""
	}
	rf := f.Faces[face]
	if index < 0 || index >= len(rf.Windows) || rf.Windows[index] == nil {
		return ""
	}
	w := rf.Windows[index]
	if w.ID == "" {
		w.ID = FaceID(b.newGeometryID("wd"))
	}
	return w.ID
}

// FacadeSunblock は外形面 facade の index 番目の日よけ(SBLK)のハンドル(SHDSCHTB の対象に使う)を
// 返す。ID が無ければ新しく振る。日よけが無ければ ""。
func (b *Building) FacadeSunblock(facade FacadeID, index int) CasterID {
	f := b.Facades.Get(facade)
	if f == nil || index < 0 || index >= len(f.Sunblocks) || f.Sunblocks[index] == nil {
		return ""
	}
	s := f.Sunblocks[index]
	if s.ID == "" {
		s.ID = SunblockID(b.newGeometryID("sblk"))
	}
	return CasterID(s.ID)
}

// geometryNestedIDs は外形面の入れ子の要素(日よけ・受照面・窓)の ID を返す(空は除く)。
func (b *Building) geometryNestedIDs() map[string]bool {
	used := map[string]bool{}
	for _, f := range b.Facades.items {
		for _, s := range f.Sunblocks {
			if s != nil && s.ID != "" {
				used[string(s.ID)] = true
			}
		}
		for _, rf := range f.Faces {
			if rf == nil {
				continue
			}
			if rf.ID != "" {
				used[string(rf.ID)] = true
			}
			for _, w := range rf.Windows {
				if w != nil && w.ID != "" {
					used[string(w.ID)] = true
				}
			}
		}
	}
	return used
}

// newGeometryID は入れ子の要素の、まだ使われていない ID(prefix + 番号)を作る。
func (b *Building) newGeometryID(prefix string) string {
	used := b.geometryNestedIDs()
	for n := 1; ; n++ {
		id := fmt.Sprintf("%s%d", prefix, n)
		if !used[id] {
			return id
		}
	}
}

// assignGeometryIDs は ID の無い入れ子の要素に ID を振る(lift)。
func (b *Building) assignGeometryIDs() {
	for _, f := range b.Facades.items {
		for i := range f.Sunblocks {
			b.FacadeSunblock(f.ID, i)
		}
		for i, rf := range f.Faces {
			b.FacadeFace(f.ID, i)
			if rf == nil {
				continue
			}
			for j := range rf.Windows {
				b.FacadeWindow(f.ID, i, j)
			}
		}
	}
}

// geometryChildren は外形面 id の入れ子の要素の ID(Remove が参照を数える)。外形面でなければ nil。
func (b *Building) geometryChildren(id string) []string {
	f := b.Facades.Get(FacadeID(id))
	if f == nil {
		return nil
	}
	var out []string
	for _, s := range f.Sunblocks {
		if s != nil && s.ID != "" {
			out = append(out, string(s.ID))
		}
	}
	for _, rf := range f.Faces {
		if rf == nil {
			continue
		}
		if rf.ID != "" {
			out = append(out, string(rf.ID))
		}
		for _, w := range rf.Windows {
			if w != nil && w.ID != "" {
				out = append(out, string(w.ID))
			}
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// 受照面・被受照面の横断
// ---------------------------------------------------------------------------

// faceEntry は受照面1つ(C版 MP 面の並び: 外形面ごとに RMP とその WD、次に種類 RMP の多角形)。
type faceEntry struct {
	id   FaceID
	name string
	path string
}

// faces は受照面を C版の MP 面の順(名前の解決は先頭一致)で返す。
func (b *Building) faces() []faceEntry {
	var out []faceEntry
	for i, f := range b.Facades.items {
		fp := elemPath("facades", i, f.Name)
		for j, rf := range f.Faces {
			if rf == nil {
				continue
			}
			rp := fmt.Sprintf("%s.faces[%d]", fp, j)
			out = append(out, faceEntry{rf.ID, rf.Name, rp})
			for k, w := range rf.Windows {
				if w != nil {
					out = append(out, faceEntry{w.ID, w.Name, fmt.Sprintf("%s.windows[%d]", rp, k)})
				}
			}
		}
	}
	for i, p := range b.Polygons.items {
		if p.Kind == PolygonKindRmp {
			out = append(out, faceEntry{FaceID(p.ID), p.Name, elemPath("polygons", i, p.Name)})
		}
	}
	return out
}

// faceByID は受照面 id を返す。
func (b *Building) faceByID(id FaceID) (faceEntry, bool) {
	if id == "" {
		return faceEntry{}, false
	}
	for _, f := range b.faces() {
		if f.id == id {
			return f, true
		}
	}
	return faceEntry{}, false
}

// faceRefByName は rmp= の名前を受照面のハンドルにする(先頭一致。無ければ "?name")。
func (b *Building) faceRefByName(name string) FaceID {
	if name == "" {
		return ""
	}
	for _, f := range b.faces() {
		if f.name == name {
			return f.id // ID の無い面(プログラムで追加した面)なら ""(lift は先に ID を振る)
		}
	}
	return FaceID(UnresolvedRef(name))
}

// casterEntry は被受照面を作る要素1つ(C版 LP_COORDNT の並び: 外形面ごとの日よけ、障害物、
// 樹木、種類 OBS の多角形)。
type casterEntry struct {
	id    CasterID
	name  string
	kind  string // "sunblock" "obstacle" "tree" "polygon"
	shape string // 日よけの種類・障害物の形状
	path  string
}

// casters は被受照面を作る要素を C版の LP 面の順で返す。
func (b *Building) casters() []casterEntry {
	var out []casterEntry
	for i, f := range b.Facades.items {
		fp := elemPath("facades", i, f.Name)
		for j, s := range f.Sunblocks {
			if s != nil {
				out = append(out, casterEntry{CasterID(s.ID), s.Name, "sunblock", s.Type, fmt.Sprintf("%s.sunblocks[%d]", fp, j)})
			}
		}
	}
	for i, o := range b.Obstacles.items {
		out = append(out, casterEntry{CasterID(o.ID), o.Name, "obstacle", o.Shape, elemPath("obstacles", i, o.Name)})
	}
	for i, t := range b.Trees.items {
		out = append(out, casterEntry{CasterID(t.ID), t.Name, "tree", t.Type, elemPath("trees", i, t.Name)})
	}
	for i, p := range b.Polygons.items {
		if p.Kind == PolygonKindObs {
			out = append(out, casterEntry{CasterID(p.ID), p.Name, "polygon", p.Kind, elemPath("polygons", i, p.Name)})
		}
	}
	return out
}

// casterParts は要素の面(ShadingSchedule.Part に書ける値)。
func casterParts(c casterEntry) []string {
	switch {
	case c.kind == "sunblock" && c.shape == SunbreakBarukoni:
		return []string{"", "2", "3", "4", "5"}
	case c.kind == "obstacle" && c.shape == ObsShapeCube:
		return []string{"", "2", "3", "4"}
	case c.kind == "tree":
		return []string{"", "m1", "m2", "m3", "m4"}
	}
	return []string{""}
}

// lpName は要素 c の面 part の被受照面名(C版 LP_COORDNT が付ける名前)。
func lpName(c casterEntry, part string) string {
	if part == "" {
		return c.name
	}
	if c.kind == "tree" {
		return c.name + "-" + part
	}
	return part + c.name
}

// casterByName は SHDSCHTB の被受照面名を (要素, 面) にする(LP 面の順で最初に一致するもの)。
func (b *Building) casterByName(name string) (CasterID, string, bool) {
	for _, c := range b.casters() {
		for _, part := range casterParts(c) {
			if lpName(c, part) == name {
				return c.id, part, true
			}
		}
	}
	return "", "", false
}

// casterByID は要素 id を返す。
func (b *Building) casterByID(id CasterID) (casterEntry, bool) {
	if id == "" {
		return casterEntry{}, false
	}
	for _, c := range b.casters() {
		if c.id == id {
			return c, true
		}
	}
	return casterEntry{}, false
}

// ---------------------------------------------------------------------------
// 参照の走査
// ---------------------------------------------------------------------------

// forEachGeometryRef は幾何の参照(外形面の外表面、部位の受照面、遮蔽率スケジュールの対象)を訪ねる
// (forEachRef から呼ぶ)。"?名前" の参照は訪ねない: C版はこれらの名前が見つからなくても計算する
// ので Validate の dangling-ref にしない(削除の被参照にもならない)。
func (b *Building) forEachGeometryRef(visit refVisitor) {
	for i, f := range b.Facades.items {
		if f.Exterior != "" && !isUnresolved(string(f.Exterior)) {
			visit(elemPath("facades", i, f.Name)+".exterior", string(f.Exterior))
		}
	}
	for i, r := range b.Rooms.items {
		for j, s := range r.Surfaces {
			if s != nil && s.ShadingFace != "" && !isUnresolved(string(s.ShadingFace)) {
				visit(fmt.Sprintf("%s.surfaces[%d].shadingFace", elemPath("rooms", i, r.Name), j), string(s.ShadingFace))
			}
		}
	}
	for i, s := range b.ShadingSchedules.items {
		if s.Target != "" && !isUnresolved(string(s.Target)) {
			visit(fmt.Sprintf("shadingSchedules[%d].target", i), string(s.Target))
		}
	}
}

func isUnresolved(id string) bool { return strings.HasPrefix(id, unresolvedPrefix) }
