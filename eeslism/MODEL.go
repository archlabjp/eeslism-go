package eeslism

type bekt struct {
	ps [][]float64 // ベクトルの向きを判別する変数
}

//付設障害物

// sunbrkType は日よけの種類の内部判定値。入力文字列そのものは DTO の SunbreakDef.Type が保持する。
type sunbrkType int

const (
	sunbrkType_NONE       sunbrkType = iota // 未設定、または下記以外
	sunbrkType_HISASI                       // SunbreakHisasi ("HISASI"): 庇
	sunbrkType_BARUKONI                     // SunbreakBarukoni ("BARUKONI"): バルコニー
	sunbrkType_SODEKABE                     // SunbreakSodekabe ("SODEKABE"): 袖壁
	sunbrkType_MADOHIYOKE                   // SunbreakMadohiyoke ("MADOHIYOKE"): 窓日よけ
)

// sunbrkTypeOf は入力の日よけ種類文字列を sunbrkType に変換する。
func sunbrkTypeOf(s string) sunbrkType {
	switch s {
	case SunbreakHisasi:
		return sunbrkType_HISASI
	case SunbreakBarukoni:
		return sunbrkType_BARUKONI
	case SunbreakSodekabe:
		return sunbrkType_SODEKABE
	case SunbreakMadohiyoke:
		return sunbrkType_MADOHIYOKE
	}
	return sunbrkType_NONE
}

// String は C版の文字列表記を返す（未設定・その他は ""）。
func (t sunbrkType) String() string {
	switch t {
	case sunbrkType_HISASI:
		return SunbreakHisasi
	case sunbrkType_BARUKONI:
		return SunbreakBarukoni
	case sunbrkType_SODEKABE:
		return SunbreakSodekabe
	case sunbrkType_MADOHIYOKE:
		return SunbreakMadohiyoke
	}
	return ""
}

// obsShape は外部障害物の形状の内部判定値。入力文字列そのものは DTO の ObsDef.Shape が保持する。
type obsShape int

const (
	obsShape_NONE  obsShape = iota // 未設定、または下記以外
	obsShape_RECT                  // ObsShapeRect ("rect"): 長方形(平面)
	obsShape_CUBE                  // ObsShapeCube ("cube"): 直方体
	obsShape_R_TRI                 // ObsShapeRTri ("r_tri"): 直角三角形
	obsShape_I_TRI                 // ObsShapeITri ("i_tri"): 二等辺三角形
)

// obsShapeOf は入力の障害物形状文字列を obsShape に変換する。
func obsShapeOf(s string) obsShape {
	switch s {
	case ObsShapeRect:
		return obsShape_RECT
	case ObsShapeCube:
		return obsShape_CUBE
	case ObsShapeRTri:
		return obsShape_R_TRI
	case ObsShapeITri:
		return obsShape_I_TRI
	}
	return obsShape_NONE
}

// String は C版の文字列表記を返す（未設定・その他は ""）。
func (s obsShape) String() string {
	switch s {
	case obsShape_RECT:
		return ObsShapeRect
	case obsShape_CUBE:
		return ObsShapeCube
	case obsShape_R_TRI:
		return ObsShapeRTri
	case obsShape_I_TRI:
		return ObsShapeITri
	}
	return ""
}

// 日よけ
type sunblk struct {
	sbfname    sunbrkType // 日よけの種類 := HISASI or BARUKONI or SODEKABE or MADOHIYOKE*/
	snbname    string     // 付設障害物名
	rgb        [3]float64 // 色
	x, y       float64
	D, W, H, h float64
	WA         float64
	ref        float64 // 反射率
}

// 窓
type MADO struct {
	winname string     // 窓名称
	xr, yr  float64    // 左下頂点座標
	Ww, Wh  float64    // 巾、高さ
	ref     float64    // 反射率
	grpx    float64    // 前面地面の代表点までの距離 初期値=1
	rgb     [3]float64 // 色
}

// RMP
type RRMP struct {
	rmpname  string     // RMP名称
	ref      float64    // 反射率
	xb0, yb0 float64    // 左下頂点座標
	Rw, Rh   float64    // 巾、高さ
	grpx     float64    // 前面地面の代表点までの距離 初期値=1
	rgb      [3]float64 // 色
	WD       []*MADO    // 窓
}

// BDP
// NOTE: BDPには、RPMと日よけが含まれる
type BBDP struct {
	bdpname    string    // BDP名
	x0, y0, z0 float64   // 左下頂点座標
	Wa         float64   // 方位角 [deg]
	Wb         float64   // 傾斜角 [deg]
	RMP        []*RRMP   // RM/
	SBLK       []*sunblk // 日よけ (SBLK)

	// Satoh修正（2018/1/23）
	exsfname string
}

// 外部障害物(OBStacle)
type OBS struct {
	fname   obsShape   // rect or cube or r_tri or i_tri-- (r_triとi_triの違いは?) */
	obsname string     // 名前
	x, y, z float64    //左下頂点座標
	H, D, W float64    //巾、奥行き、高さ
	Wa      float64    //方位角
	Wb      float64    //傾斜角
	ref     [4]float64 //反射率
	rgb     [3]float64 //色
}

// treeType は樹木の形状タイプの内部判定値。入力文字列そのものは DTO の TreeDef.Type が保持する。
type treeType int

const (
	treeType_NONE treeType = iota // 未設定、または TreeTypeA 以外（形状を生成しない）
	treeType_A                    // TreeTypeA ("treeA")
)

// treeTypeOf は入力の形状タイプ文字列を treeType に変換する。
func treeTypeOf(s string) treeType {
	if s == TreeTypeA {
		return treeType_A
	}
	return treeType_NONE
}

// String は C版の文字列表記を返す（未設定・その他は ""）。
func (t treeType) String() string {
	if t == treeType_A {
		return TreeTypeA
	}
	return ""
}

// 樹木 (TREE)
type TREE struct {
	treetype treeType // 樹木の形（C版の文字列 "treeA" 等。テキスト入力は treeA 以外をエラーにする）
	treename string  // 名前
	x, y, z  float64 // 幹部下面の中心座標
	W1       float64 // W1=幹太さ
	W2       float64 // W2=葉部下面巾
	W3       float64 // W3=葉部中央巾
	W4       float64 // W4=葉部上面巾
	H1       float64 // H1=幹高さ
	H2       float64 // H2=葉部下側高さ
	H3       float64 // H3=葉部上側高さ
}

// 日射遮蔽率 (SHADe TaBle)
type SHADTB struct {
	lpname       string      //対象LP(被受照面)名 => P_MENN.opname
	indatn       int         //入力データの数
	ndays, ndaye [12]int     //スケジュール開始日と終了日
	shad         [12]float64 //日射遮蔽率
}

// 多角形の頂点座標
type XYZ struct {
	X, Y, Z float64
}

//OPW:受照窓面 (WinDow MENN)
type WD_MENN struct {
	opwname string     // 名前
	P       []XYZ      // 頂点
	ref     float64    // 反射率
	grpx    float64    // 前面地面の代表点までの距離 初期値=1-
	sumw    float64    // 窓面の影面積の割合
	rgb     [3]float64 // 色R,G,B
}

//OP（受照面）,LP（被受照面）,MP(OP+OPW)
type P_MENN struct {
	opname              string       //面の名前
	rgb                 [3]float64   //色
	wd                  int          //窓の数
	exs                 int          //方位番号(Exsf.Exsのインデックス)
	grpx                float64      //前面地面の代表点までの距離 初期値=1-
	faia                float64      //天空に対する形態係数
	faig                float64      //地面に対する形態係数
	faiwall             [500]float64 //外部障害物に対する形態係数
	grpfaia             float64      //前面地面代表点から見た天空の形態係数
	sum                 float64      //壁面の影面積
	ref                 float64      // 反射率 [-]
	refg                float64      // 前面地面の反射率 [-]
	wa                  float64      //面の方位角
	wb                  float64      //面の傾斜角
	Ihor, Idre, Idf, Iw float64      //日射量
	Reff                float64      //大気放射量
	rn                  float64      //夜間放射量
	Te                  float64      //面の表面温度
	Teg                 float64      //前面地面の表面温度
	shad                [366]float64 //面の日射遮蔽率
	Eo                  float64      //放射率 [-]
	Nopw                int
	opw                 []WD_MENN
	P                   []XYZ //頂点座標(頂点数=何角形か は len(P))
	e                   XYZ   //法線ベクトル
	G                   XYZ   //中心点
	grp                 XYZ   //前面地面代表点
	sbflg               int   //付設障害物フラグ　付設障害物の場合：１、その他：０
	wlflg               int   //外表面の種類 窓：1 壁：0
}

// polyKind はポリゴン種類の内部判定値。入力文字列そのものは DTO の PolygonDef.Kind が保持する。
type polyKind int

const (
	polyKind_NONE polyKind = iota // 未設定、または RMP/OBS 以外
	polyKind_RMP                  // PolygonKindRmp ("RMP"): 受照面(かつ被受照面)
	polyKind_OBS                  // PolygonKindObs ("OBS"): 被受照面(障害物)
)

// polyKindOf は入力のポリゴン種類文字列を polyKind に変換する。
func polyKindOf(s string) polyKind {
	switch s {
	case PolygonKindRmp:
		return polyKind_RMP
	case PolygonKindObs:
		return polyKind_OBS
	}
	return polyKind_NONE
}

// String は C版の文字列表記を返す（未設定・その他は ""）。
func (k polyKind) String() string {
	switch k {
	case polyKind_RMP:
		return PolygonKindRmp
	case polyKind_OBS:
		return PolygonKindObs
	}
	return ""
}

//LP(ポリゴン)直接入力用
type POLYGN struct {
	polyknd  polyKind   //ポリゴン種類(RMP or OBS or WD)-- NOTE: 読み込み時にはWDは考慮されずエラーになる */
	polyname string     //名前
	ref      float64    //反射率
	P        []XYZ      //頂点(何角形か? 3,4,5,6 は len(P))
	grpx     float64    //前面地面の代表点までの距離 初期値=1-
	rgb      [3]float64 //色
}

//-Sdstr 影面積のストア 110413 higuchi add-
type SHADSTR struct {
	sdsum []float64 //影面積
}

//- 110413 higuchi end --

// 外部障害物の数
// NOPLPMP: Number of Orientation Plane, Lighting Plane, Mediating Plane ?
type NOPLPMP struct {
	Nop int // 外部障害物(受光面)の数   Number of Orientation Plane ??
	Nlp int // 外部障害物(被受光面)の数  Number of Lighting Plane ??
	Nmp int // 外部障害物の数(合計)     Number of Mediating Plane ??
}
