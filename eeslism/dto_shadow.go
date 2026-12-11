/*
dto_shadow.go (日影・幾何グループ DIVID / COORDNT / OBS / TREE / POLYGON / SHDSCHTB の DTO)

日影計算のための幾何データ入力を、テキスト形式に依存しない Go の値として表現します。
対応する C 版は `DATAIN.c`(SHDSCHTB のみ `eeinput_s.c`)。

	DIVID
	    DE 100 MONT 1000 ;
	*
	COORDNT
	    BDP SouthWall -xyz 0.0 10.0 0.0 -WA 180.0 -WB 90.0 -WH 4.0 3.0 ;
	    SBLK HISASI hisasi1 -xy 0.5 2.0 -DW 0.6 3.0 -a 0.0 ;
	    RMP SouthWin1 LivingRoom -xyb 1.0 0.0 -WH 2.0 1.8 -ref 0.3 ;
	    WD  win1 -xyr 0.2 0.4 -WH 1.0 1.2 ;
	    *
	*
	OBS
	    rect Building1 -xyz 0.0 20.0 0.0 -WH 4.0 10.0 -WaWb 0.0 90.0 -ref 0.3 ;
	    cube Building2 -xyz 10.0 25.0 0.0 -WDH 6.0 5.0 8.0 -Wa 45.0 -ref0 0.4 ;
	*
	TREE
	    treeA SouthTree -xyz 2.0 15.0 0.0 -WH1 0.3 2.0 -WH2 3.0 1.5 -WH3 4.0 2.0 -W4 2.0 ;
	*
	POLYGON
	    OBS 3 TriangleShade shade1 -xyz 0.0 15.0 0.0 5.0 20.0 0.0 10.0 15.0 0.0 -ref 0.3 ;
	*
	SHDSCHTB
	    SouthTree 1/1-0.9-3/15 3/16-0.5-4/30 5/1-0.0-9/30 ;
	*

# 6セクションを1ファイルにまとめた理由

いずれも「日影計算に使う幾何と、その季節スケジュール」という1つの目的のための
入力で、`DATAIN.c` という1つの C ファイルに同居している(SHDSCHTB だけは
`eeinput_s.c` 内だが、対象は TREE などの被受照面名で、意味的にこの群に属する)。
また互いに参照し合う(SHDSCHTB → TREE/OBS の名前、POLYGON → WALL の名前)ため、
セクションごとにファイルを割ると読み手が往復することになる。

# 派生量は DTO に出さない【重要】

`Entry()` の初期化段(`e79.go`)が行う `LP_COORDNT` / `OP_COORDNT` / `DAINYUU_MP` /
`GRGPOINT` / `FFACTOR_LP` などは、ここで読み込んだ BDP・OBS・TREE・POLYGON から
**被受照面(LP)・受照面(OP)の座標を導出する処理**であり、入力ではない。
規範どおり DTO には含めず、build も行わない(EXSRF の Cwa/Swb、WALL の Kcu/Kcd と
同じ扱い)。build が作るのは `BBDP` / `OBS` / `TREE` / `POLYGN` / `SHADTB` という
「入力をそのまま持つ構造体」までである。

# 幾何の共通値型

`-xyz` / `-xy` / `-WH` / `-rgb` は複数セクションに現れる**タプル**なので、
規範「presence が意味を持つ値は `*T`、タプル全体に付ける」に従い、
名前付きの小さな struct を定義して `*Point3D` のように持つ。
`nil` は「そのキーが書かれなかった」を意味する。

内部モデルにも `XYZ`(MODEL.go)という3次元座標型があるが、これは
`POLYGN.P` などが直接使う**内部モデルの語彙**なので、DTO 側では
`Point3D` を別に定義して build で詰め替える(規範「内部構造体を公開 API に
しない」)。将来 `Model` を切るときに 3D 点型が2つある点は整理の余地がある。

# 番兵値と既定値

C 版の既定値(RGB の 0.7/0.9/(0,0.2,0)、`-grpx` の 1.0 など)は
すべて build の責務。DTO は `nil` で「書かれなかった」を表す。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// ---------------------------------------------------------------------------
// 幾何の共通値型
// ---------------------------------------------------------------------------

// Point2D は2次元座標。`-xy <x> <y>`(SBLK)、`-xyb <x> <y>`(RMP)、
// `-xyr <x> <y>`(WD)に対応する。
type Point2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Point3D は3次元座標。`-xyz <x> <y> <z>` に対応する。
//
// 内部モデルの XYZ(MODEL.go)に相当するが、DTO 層では別型にしてある
// (ファイル冒頭「幾何の共通値型」参照)。
type Point3D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// SizeWH は「巾・高さ」の組。`-WH <W> <H>`(BDP/RMP/WD/OBS)、
// `-WH1`〜`-WH3`(TREE)に対応する。
type SizeWH struct {
	// W は巾。
	W float64 `json:"w"`

	// H は高さ。
	H float64 `json:"h"`
}

// ColorRGB は `-rgb <r> <g> <b>`。CG 確認用の描画色で、熱計算には影響しない。
type ColorRGB struct {
	R float64 `json:"r"`
	G float64 `json:"g"`
	B float64 `json:"b"`
}

// ---------------------------------------------------------------------------
// DIVID
// ---------------------------------------------------------------------------

// DividInput は DIVID セクション(日影計算の分割・精度指定)の入力を表す DTO。
//
// 内部モデルを持たず、`Entry()` のローカル変数 `DE` / `monten` を書き換える。
// どちらも「書かれていなければ `Entry()` 側の初期値(DE=100.0 [mm]、
// monten=1000)のまま」なので、presence を `*T` で表す。
type DividInput struct {
	// WallDivision は `DE <DE>` 影計算で壁面を分割する微小四角形の一辺 [mm]。
	// nil なら Entry() の初期値 100.0 のまま。
	//
	// 内部フィールド: e79.go の DE
	WallDivision *float64 `json:"wallDivision,omitempty"`

	// MonteCarloRays は `MONT <monten>` モンテカルロ法の射出数。
	// 0 以下にすると形態係数計算(FFACTOR_LP / MONTE_CARLO)が省略される。
	// nil なら Entry() の初期値 1000 のまま。
	//
	// 内部フィールド: e79.go の monten
	MonteCarloRays *int `json:"monteCarloRays,omitempty"`
}

// ---------------------------------------------------------------------------
// COORDNT
// ---------------------------------------------------------------------------

// 日よけ `SBLK <sbfname> ...` の種類。
const (
	SunbreakHisasi     = "HISASI"     // 庇
	SunbreakBarukoni   = "BARUKONI"   // バルコニー
	SunbreakSodekabe   = "SODEKABE"   // 袖壁
	SunbreakMadohiyoke = "MADOHIYOKE" // 窓日よけ
)

// CoordntInput は COORDNT セクション(対象建物データ)の入力を表す DTO。
//
// 内部モデルは `[]*BBDP`。
//
// テキスト経路では BDP ブロックが行頭 `*` で閉じる2階層構造のため、
// `Eeinput` が BDP ブロックごとに `GetSection()` して `bdpdata` を呼び、
// buildCoordnt は `*bp` へ**追記**する(ROOM の2パス走査と同じ事情)。
// 手組みの DTO なら Bdps に全 BDP を並べて1回で build できる。
type CoordntInput struct {
	// Bdps は建物面(BDP)の定義。記述順が `Entry()` の OP/LP 面の並び順を
	// 決めるため、**順序に意味がある**。
	Bdps []BdpDef `json:"bdps,omitempty"`
}

// BdpDef は `BDP <bdpname> ...` の1件と、それに付随する SBLK / RMP を表す DTO。
//
// 内部モデルは BBDP。
type BdpDef struct {
	// Name は BDP 名 `<bdpname>`。
	//
	// 内部フィールド: BBDP.bdpname
	Name string `json:"name"`

	// Origin は `-xyz <x0> <y0> <z0>` 左下頂点の3次元座標。
	//
	// 内部フィールド: BBDP.x0 / y0 / z0
	Origin *Point3D `json:"origin,omitempty"`

	// Azimuth は `-WA <Wa>` 方位角 [deg]。
	//
	// 内部フィールド: BBDP.Wa
	Azimuth *float64 `json:"azimuth,omitempty"`

	// Tilt は `-WB <Wb>` 傾斜角 [deg]。
	//
	// 内部フィールド: BBDP.Wb
	Tilt *float64 `json:"tilt,omitempty"`

	// Size は `-WH <exw> <exh>` 建物面の巾・高さ。
	//
	// 内部フィールド: BBDP.exw / exh
	Size *SizeWH `json:"size,omitempty"`

	// ExsfName は `-exs <exsfname>` 外表面名。EXSRF セクションで定義された
	// 名前を指し、buildCoordnt がその方位角・傾斜角を BDP に写す。
	//
	// **`-WA` / `-WB` との併記時の解決順**は buildCoordnt のコメント参照。
	//
	// 内部フィールド: BBDP.exsfname(および Wa / Wb)
	ExsfName string `json:"exsfName,omitempty"`

	// Sunbreaks は `SBLK` 行(日よけ)。記述順に意味がある。
	//
	// 内部フィールド: BBDP.SBLK
	Sunbreaks []SunbreakDef `json:"sunbreaks,omitempty"`

	// Rmps は `RMP` 行(室の主面)。記述順に意味がある。
	//
	// 内部フィールド: BBDP.RMP
	Rmps []RmpDef `json:"rmps,omitempty"`
}

// SunbreakDef は `SBLK <sbfname> <snbname> ...` の1件を表す DTO。
//
// 内部モデルは sunblk。**種類(Type)によって書けるキーが違う**ため、
// テキスト経路では parse が種類ごとに検証する(不正キーは C 版と同じく
// メッセージを出して終了)。
//
// 注意: SUNBRK セクションの日除け(SNBK / SunbrkDef)とは別物。
// あちらは窓面の日射遮蔽率を解析的に求めるモデルで、こちらは
// 日影計算の被受照面(LP)を作るための立体形状である。
type SunbreakDef struct {
	// Type は日よけの種類 `<sbfname>`。SunbreakHisasi などの定数を使う。
	//
	// 内部フィールド: sunblk.sbfname
	Type string `json:"type"`

	// Name は付設障害物名 `<snbname>`。
	//
	// 内部フィールド: sunblk.snbname
	Name string `json:"name"`

	// Origin は `-xy <x> <y>` 取り付け位置(BDP 面内の相対座標)。全種類共通。
	//
	// 内部フィールド: sunblk.x / y
	Origin *Point2D `json:"origin,omitempty"`

	// Size は寸法。書けるキーは種類ごとに1つだけで、
	// どのフィールドが埋まるかは SunbreakSize のコメント参照。
	//
	// 内部フィールド: sunblk.D / H / W / h
	Size *SunbreakSize `json:"size,omitempty"`

	// Angle は `-a <WA>` 傾斜角 [deg]。HISASI と SODEKABE のみ。
	//
	// 内部フィールド: sunblk.WA
	Angle *float64 `json:"angle,omitempty"`

	// Reflectance は `-ref <ref>` 反射率 [-]。BARUKONI のみ。
	//
	// 内部フィールド: sunblk.ref
	Reflectance *float64 `json:"reflectance,omitempty"`

	// Color は `-rgb <r> <g> <b>`。全種類共通。nil なら既定値 (0, 0.2, 0)。
	//
	// 内部フィールド: sunblk.rgb
	Color *ColorRGB `json:"color,omitempty"`
}

// SunbreakSize は日よけの寸法。どのフィールドが使われるかは
// SunbreakDef.Type と、テキストに書かれたキーで決まる。
//
//	HISASI     : `-DW   <D> <W>`          → Depth, Width
//	BARUKONI   : `-DHWh <D> <H> <W> <h>`  → Depth, Height, Width, FloorThickness
//	SODEKABE   : `-DH   <D> <H>`          → Depth, Height
//	MADOHIYOKE : `-DHW  <D> <H> <W>`      → Depth, Height, Width
//
// 使われないフィールドは 0 のまま(内部モデル sunblk も 0 初期化される)。
type SunbreakSize struct {
	// Depth は D。窓面からの突出寸法。
	Depth float64 `json:"depth"`

	// Height は H。SODEKABE / BARUKONI / MADOHIYOKE で使う。
	Height float64 `json:"height,omitempty"`

	// Width は W。HISASI / BARUKONI / MADOHIYOKE で使う。
	Width float64 `json:"width,omitempty"`

	// FloorThickness は h。BARUKONI の床の厚さ。
	FloorThickness float64 `json:"floorThickness,omitempty"`
}

// RmpDef は `RMP <rmpname> <wallname> ...` の1件を表す DTO。
//
// 内部モデルは RRMP。
type RmpDef struct {
	// Name は RMP 名 `<rmpname>`。ROOM の外表面名と突き合わされる。
	//
	// 内部フィールド: RRMP.rmpname
	Name string `json:"name"`

	// WallName は壁名称 `<wallname>`。
	//
	// 内部フィールド: RRMP.wallname
	WallName string `json:"wallName"`

	// Origin は `-xyb <xb0> <yb0>` 左下頂点座標(BDP 面内の相対座標)。
	//
	// 内部フィールド: RRMP.xb0 / yb0
	Origin *Point2D `json:"origin,omitempty"`

	// Size は `-WH <Rw> <Rh>` 巾・高さ。
	//
	// 内部フィールド: RRMP.Rw / Rh
	Size *SizeWH `json:"size,omitempty"`

	// Reflectance は `-ref <ref>` 反射率 [-]。nil なら 0.0。
	//
	// 内部フィールド: RRMP.ref
	Reflectance *float64 `json:"reflectance,omitempty"`

	// GroundDistance は `-grpx <grpx>` 前面地面の代表点までの距離。
	// nil なら既定値 1.0。
	//
	// 内部フィールド: RRMP.grpx
	GroundDistance *float64 `json:"groundDistance,omitempty"`

	// Color は `-rgb <r> <g> <b>`。nil なら既定値 (0.9, 0.9, 0.9)。
	//
	// 内部フィールド: RRMP.rgb
	Color *ColorRGB `json:"color,omitempty"`

	// Windows は RMP に続く `WD` 行(窓)。記述順に意味がある。
	//
	// 内部フィールド: RRMP.WD
	Windows []RmpWindowDef `json:"windows,omitempty"`
}

// RmpWindowDef は `WD <winname> ...` の1件を表す DTO。
//
// 内部モデルは MADO。WINDOW セクションの窓(WindowDef)とは別物で、
// こちらは日影計算のための窓の**位置と寸法**である。
type RmpWindowDef struct {
	// Name は窓名称 `<winname>`。
	//
	// 内部フィールド: MADO.winname
	Name string `json:"name"`

	// Origin は `-xyr <xr> <yr>` 左下頂点座標(RMP 面内の相対座標)。
	//
	// 内部フィールド: MADO.xr / yr
	Origin *Point2D `json:"origin,omitempty"`

	// Size は `-WH <Ww> <Wh>` 巾・高さ。
	//
	// 内部フィールド: MADO.Ww / Wh
	Size *SizeWH `json:"size,omitempty"`

	// Reflectance は `-ref <ref>` 反射率 [-]。nil なら 0.0。
	//
	// 内部フィールド: MADO.ref
	Reflectance *float64 `json:"reflectance,omitempty"`

	// GroundDistance は `-grpx <grpx>` 前面地面の代表点までの距離。
	// nil なら既定値 1.0。
	//
	// 内部フィールド: MADO.grpx
	GroundDistance *float64 `json:"groundDistance,omitempty"`

	// Color は `-rgb <r> <g> <b>`。nil なら既定値 (0.0, 0.3, 0.8)。
	//
	// 内部フィールド: MADO.rgb
	Color *ColorRGB `json:"color,omitempty"`
}

// ---------------------------------------------------------------------------
// OBS
// ---------------------------------------------------------------------------

// 外部障害物 `<fname>` の形状。
const (
	ObsShapeRect = "rect"  // 長方形(平面)
	ObsShapeCube = "cube"  // 直方体
	ObsShapeRTri = "r_tri" // 直角三角形
	ObsShapeITri = "i_tri" // 二等辺三角形
)

// ObsInput は OBS セクション(外部障害物)の入力を表す DTO。
//
// 内部モデルは `[]*OBS`。
type ObsInput struct {
	// Obstacles は外部障害物の定義。記述順に意味がある。
	Obstacles []ObsDef `json:"obstacles,omitempty"`
}

// ObsDef は OBS の1論理行を表す DTO。
//
// 内部モデル OBS が形状によらず1つの struct なのと同じく、DTO も
// 1つの struct で表し、**どのフィールドが有効かを Shape が決める**。
// テキスト経路では parse が形状ごとに書けるキーを検証する。
type ObsDef struct {
	// Shape は形状 `<fname>`。ObsShapeRect などの定数を使う。
	//
	// 内部フィールド: OBS.fname
	Shape string `json:"shape"`

	// Name は障害物名 `<obsname>`。
	//
	// 内部フィールド: OBS.obsname
	Name string `json:"name"`

	// Origin は `-xyz <x> <y> <z>` 左下頂点座標。全形状共通。
	//
	// 内部フィールド: OBS.x / y / z
	Origin *Point3D `json:"origin,omitempty"`

	// Size は寸法。rect / r_tri / i_tri は `-WH <W> <H>`、
	// cube は `-WDH <W> <D> <H>`(ObsSize のコメント参照)。
	//
	// 内部フィールド: OBS.W / D / H
	Size *ObsSize `json:"size,omitempty"`

	// Orientation は向き。rect / r_tri / i_tri は `-WaWb <Wa> <Wb>`、
	// cube は `-Wa <Wa>`(ObsOrientation のコメント参照)。
	//
	// 内部フィールド: OBS.Wa / Wb
	Orientation *ObsOrientation `json:"orientation,omitempty"`

	// Reflectance は `-ref <ref>` 反射率 [-]。rect / r_tri / i_tri のみ。
	// nil なら 0.0。
	//
	// 内部フィールド: OBS.ref[0]
	Reflectance *float64 `json:"reflectance,omitempty"`

	// FaceReflectance0 は cube の `-ref0 <ref>`。nil なら 0.0。
	//
	// 内部フィールド: OBS.ref[0]
	FaceReflectance0 *float64 `json:"faceReflectance0,omitempty"`

	// FaceReflectance1 は cube の `-ref1 <ref>`。nil なら 0.0。
	//
	// 内部フィールド: OBS.ref[1]
	FaceReflectance1 *float64 `json:"faceReflectance1,omitempty"`

	// FaceReflectance2 は cube の `-ref2 <ref>`。nil なら 0.0。
	//
	// 内部フィールド: OBS.ref[2]
	FaceReflectance2 *float64 `json:"faceReflectance2,omitempty"`

	// FaceReflectance3 は cube の `-ref3 <ref>`。nil なら 0.0。
	//
	// 内部フィールド: OBS.ref[3]
	FaceReflectance3 *float64 `json:"faceReflectance3,omitempty"`

	// Color は `-rgb <r> <g> <b>`。全形状共通。nil なら既定値 (0.7, 0.7, 0.7)。
	//
	// 内部フィールド: OBS.rgb
	Color *ColorRGB `json:"color,omitempty"`
}

// ObsSize は外部障害物の寸法。
//
//	rect / r_tri / i_tri : `-WH  <W> <H>`      → Width, Height (Depth は未使用)
//	cube                 : `-WDH <W> <D> <H>`  → Width, Depth, Height
type ObsSize struct {
	// Width は巾 W。
	Width float64 `json:"width"`

	// Depth は奥行き D。cube のみ。
	Depth float64 `json:"depth,omitempty"`

	// Height は高さ H。
	Height float64 `json:"height"`
}

// ObsOrientation は外部障害物の向き。
//
//	rect / r_tri / i_tri : `-WaWb <Wa> <Wb>` → Azimuth, Tilt
//	cube                 : `-Wa <Wa>`        → Azimuth (Tilt は未使用)
type ObsOrientation struct {
	// Azimuth は方位角 Wa [deg]。
	Azimuth float64 `json:"azimuth"`

	// Tilt は傾斜角 Wb [deg]。cube では未使用。
	Tilt float64 `json:"tilt,omitempty"`
}

// ---------------------------------------------------------------------------
// TREE
// ---------------------------------------------------------------------------

// TreeTypeA は樹木の形状タイプ `treeA`。C 版もこれ以外を受け付けない。
const TreeTypeA = "treeA"

// TreeInput は TREE セクション(樹木)の入力を表す DTO。
//
// 内部モデルは `[]*TREE`。
type TreeInput struct {
	// Trees は樹木の定義。記述順に意味がある。
	Trees []TreeDef `json:"trees,omitempty"`
}

// TreeDef は TREE の1論理行を表す DTO。
//
// 内部モデルは TREE。樹木1本は日影計算上 20 枚の被受照面(LP)に展開される
// (LP_COORDNT 参照)が、それは派生量なので DTO には出さない。
type TreeDef struct {
	// Type は樹木の形状タイプ `<treetype>`。TreeTypeA のみ。
	//
	// 内部フィールド: TREE.treetype
	Type string `json:"type"`

	// Name は樹木名 `<treename>`。SHDSCHTB の対象名にもなる。
	//
	// 内部フィールド: TREE.treename
	Name string `json:"name"`

	// Origin は `-xyz <x> <y> <z>` 幹部下面の中心座標。
	//
	// 内部フィールド: TREE.x / y / z
	Origin *Point3D `json:"origin,omitempty"`

	// Trunk は `-WH1 <W1> <H1>` 幹の太さ・高さ。
	//
	// 内部フィールド: TREE.W1 / H1
	Trunk *SizeWH `json:"trunk,omitempty"`

	// CanopyLower は `-WH2 <W2> <H2>` 葉部下面の巾・葉部下側の高さ。
	//
	// 内部フィールド: TREE.W2 / H2
	CanopyLower *SizeWH `json:"canopyLower,omitempty"`

	// CanopyUpper は `-WH3 <W3> <H3>` 葉部中央の巾・葉部上側の高さ。
	//
	// 内部フィールド: TREE.W3 / H3
	CanopyUpper *SizeWH `json:"canopyUpper,omitempty"`

	// CanopyTopWidth は `-W4 <W4>` 葉部上面の巾。
	//
	// 内部フィールド: TREE.W4
	CanopyTopWidth *float64 `json:"canopyTopWidth,omitempty"`
}

// ---------------------------------------------------------------------------
// POLYGON
// ---------------------------------------------------------------------------

// 多角形 `<polyknd>` の種類。
const (
	PolygonKindRmp = "RMP" // 受照面(かつ被受照面)
	PolygonKindObs = "OBS" // 被受照面(障害物)
)

// PolygonInput は POLYGON セクション(多角形障害物・受照面の直接入力)の
// 入力を表す DTO。
//
// 内部モデルは `[]*POLYGN`。
type PolygonInput struct {
	// Polygons は多角形の定義。記述順に意味がある。
	Polygons []PolygonDef `json:"polygons,omitempty"`
}

// PolygonDef は POLYGON の1論理行を表す DTO。
//
// 内部モデルは POLYGN。
type PolygonDef struct {
	// Kind は種類 `<polyknd>`。PolygonKindRmp / PolygonKindObs。
	//
	// 内部フィールド: POLYGN.polyknd
	Kind string `json:"kind"`

	// Name は多角形名 `<polyname>`。
	//
	// 内部フィールド: POLYGN.polyname
	Name string `json:"name"`

	// WallName は壁名称 `<wallname>`。
	//
	// 内部フィールド: POLYGN.wallname
	WallName string `json:"wallName"`

	// Vertices は `-xyz` に並ぶ頂点座標。
	//
	// テキストでは頂点数 `<polyd>` を名前の前に書き、`-xyz` はその数だけ
	// 座標を読む。DTO では**頂点数はリストの長さ**で表す
	// (`-xyz` を省いた場合、parse は宣言された数だけゼロ座標を並べる)。
	//
	// 内部フィールド: POLYGN.P(頂点数は len(P))
	Vertices []Point3D `json:"vertices,omitempty"`

	// Reflectance は `-ref <ref>` 反射率 [-]。nil なら 0.0。
	//
	// 内部フィールド: POLYGN.ref
	Reflectance *float64 `json:"reflectance,omitempty"`

	// GroundReflectance は `-refg <refg>` 前面地面の反射率 [-]。nil なら 0.0。
	//
	// 内部フィールド: POLYGN.refg
	GroundReflectance *float64 `json:"groundReflectance,omitempty"`

	// GroundDistance は `-grpx <grpx>` 前面地面の代表点までの距離。
	// nil なら既定値 1.0。
	//
	// 内部フィールド: POLYGN.grpx
	GroundDistance *float64 `json:"groundDistance,omitempty"`

	// Color は `-rgb <r> <g> <b>`。nil なら既定値 (0.9, 0.9, 0.9)。
	//
	// 内部フィールド: POLYGN.rgb
	Color *ColorRGB `json:"color,omitempty"`
}

// ---------------------------------------------------------------------------
// SHDSCHTB
// ---------------------------------------------------------------------------

// ShdschtbInput は SHDSCHTB セクション(落葉スケジュール = 被受照面の
// 日射遮蔽率の季節変化)の入力を表す DTO。
//
// 内部モデルは `[]*SHADTB`。
type ShdschtbInput struct {
	// Schedules は被受照面ごとのスケジュール。記述順に意味はない
	// (`Entry()` が LP 面名で突き合わせる)が、リストのまま保持する。
	Schedules []ShadScheduleDef `json:"schedules,omitempty"`
}

// ShadScheduleDef は SHDSCHTB の1論理行を表す DTO。
//
//	<lpname> <mm>/<dd>-<遮蔽率>-<mm>/<dd> ... ;
//
// 内部モデルは SHADTB。
type ShadScheduleDef struct {
	// LpName は対象の被受照面(LP)名。TREE の名前や、日よけの付設障害物名
	// などから `Entry()` が導出した LP 面名と突き合わせる。
	//
	// 内部フィールド: SHADTB.lpname
	LpName string `json:"lpName"`

	// Periods は日付範囲ごとの日射遮蔽率。
	//
	// **内部モデル SHADTB の配列長は 12 なので 13 個以上は書けない**
	// (C 版も同じ長さで、超えると配列外書き込みになる)。
	//
	// 内部フィールド: SHADTB.indatn / ndays / ndaye / shad
	Periods []ShadPeriod `json:"periods,omitempty"`
}

// ShadPeriod は `<mm>/<dd>-<遮蔽率>-<mm>/<dd>` という1トークンを表す DTO。
//
// MonthDay は GDAT と共通(dto_gdat.go)。通日への変換(nennkann)は
// buildShdschtb が行う。
type ShadPeriod struct {
	// Start は開始日。
	//
	// 内部フィールド: SHADTB.ndays[i](通日に変換される)
	Start MonthDay `json:"start"`

	// End は終了日。
	//
	// 内部フィールド: SHADTB.ndaye[i](通日に変換される)
	End MonthDay `json:"end"`

	// ShadingRate は日射遮蔽率 [-]。0.0 で遮蔽なし、1.0 で完全遮蔽。
	//
	// 内部フィールド: SHADTB.shad[i]
	ShadingRate float64 `json:"shadingRate"`
}
