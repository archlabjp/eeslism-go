/*
dto_room.go (ROOM セクションの DTO)

ROOM セクション(室と室構成部材)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/ROOM.md を参照。

	ROOM
	    LD  Vol=51.67  *s *q  alc=4.6
	        south:  -E  Exwall  fsol=0.057          7.27 ;
	                -W  Window  fsol=0.055  sb=SB1  6.93 ;
	        (Hall1F):  -i  i=LD2H1wl  8.74 ;
	        (Fnd):     -f  F1F  alc=2.2  i=LD2Fnfl  *p  21.53 ;
	    *
	    K   Vol=19.87
	        ...
	    *
	*

対応する内部モデルは ROOM / RMSRF(build.go)。変換は buildRoom(blrmdata.go)が行う。

# セクション間参照はすべて「名前」で持つ

ROOM は入力セクションの中で最も参照が多く、EXSRF・SUNBRK・WINDOW・WALL・PCM・
SCHTB(スケジュール)・他の ROOM を参照します。規範どおり **DTO は名前だけを持ち、
添字やポインタへの解決は buildRoom が行います**。

	入力の書き方          DTO のフィールド            内部モデル
	------------------    ------------------------    --------------------------
	e=<name> / `<name>:`  ExsName / ExsLabel          RMSRF.exs   (Exsf.Exs の添字)
	sb=<name>             SunbrkName                  RMSRF.sb    (Rmvls.Snbk の添字)
	窓名(`-W` の後)       Windows[].Name              RMSRF.window(*WINDOW)
	壁体名(`-W` 以外)     WallName                    RMSRF.wd    (Rmvls.Wall の添字)
	r=<name> / `(<name>):` NextRoomName/NextRoomLabel RMSRF.nxrm  (Rmvls.Room の添字)
	PCMFurn=(<name>,<m>)  PCMFurn.Name                ROOM.PCM    (*PCM)
	alc= / alr= / fsol= 等 名前の文字列               `&Schdl.Val[k]` または envptr

# ラベルの引き継ぎ(carry-over)【要注意】

部位行の先頭に書く `<外表面名>:` と `(<隣室名>):` は、**書かれた行以降のすべての部位**
(次の室に移っても)に既定値として引き継がれます。C版 blrmdata.c の `dexsname` /
`dnxrname` が室ループの外側のローカル変数だからです。

DTO は「その行にラベルが書かれたか」だけを ExsLabel / NextRoomLabel に持ち、
引き継ぎの再現は buildRoom がループ変数として行います(SUNBRK の `type=` と同型)。
空文字列は「その行にラベルを書かなかった」を意味します。

`*sfe`(要素別壁体表面温度の出力指定)も同じく引き継がれます
(RoomDef.PrintSurfaceElements の doc コメント参照)。

# 1論理行 = 1部位

現行のテキスト解析は `;` 区切りの論理行ごとに部位を1つ作ります。室への設定
(`Vol=` など)は独立した行に書いても直後の部位行と同じ論理行に併合されるため、
「部位ラベル `<name>:` より前に現れた設定が室への設定、後は部位への設定」という
規則で振り分けられます(この振り分けは字句解釈なので parseRoom の担当)。
したがって **室への設定は最初の部位ラベルより前に書く**必要があります。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// 部位コード `-<ble>` に書ける値。内部モデルの BLEType に対応する。
const (
	RoomBleExternalWall = "E" // 外壁
	RoomBleRoof         = "R" // 屋根
	RoomBleFloor        = "F" // 床(外気・地中に接する)
	RoomBleInnerWall    = "i" // 内壁
	RoomBleCeil         = "c" // 天井(内部)
	RoomBleInnerFloor   = "f" // 床(内部)
	RoomBleWindow       = "W" // 窓
)

// RoomInput は ROOM セクション(室リスト)全体の入力を表す DTO。
//
// 内部モデルは `[]*ROOM` と `[]*RMSRF`(および両者を結ぶ TRNX / RPANEL / RDPNL)。
type RoomInput struct {
	// Rooms は室の定義。**記述順に意味がある**
	// (部位ラベルの引き継ぎが室をまたぐ。ファイル冒頭のコメント参照)。
	//
	// 内部フィールド: Rmvls.Room
	Rooms []RoomDef `json:"rooms,omitempty"`
}

// RoomDef は ROOM の1室、すなわち室名から `*` までの定義を表す DTO。
//
// 内部モデル ROOM に対応する。数値項目は `*float64`(nil=未指定)、
// スケジュール参照は名前の文字列("" = 未指定)で持ち、
// 既定値の適用と名前解決は buildRoom が行う。
type RoomDef struct {
	// Name は室名称 `<rmname>`。他の室の `r=` / `(<rmname>):` から参照される。
	//
	// 内部フィールド: ROOM.Name
	Name string `json:"name"`

	// ------------------------------------------------------------------
	// 室への設定(最初の部位ラベルより前に書く)
	// ------------------------------------------------------------------

	// Volume は `Vol=<vol>` 室容積 [m3]。
	//
	// 入力ファイルには `Vol=3.5*4.2*2.7` のように間口・奥行き・高さの積でも
	// 書けるが、内部モデルが持つのは容積だけなので DTO も**積を取った値**を持つ。
	//
	// 内部フィールド: ROOM.VRM
	Volume *float64 `json:"volume,omitempty"`

	// HeatCapacity は `Hcap=<hcap>` 室内空気に付加する熱容量 [J/K]。
	//
	// 内部フィールド: ROOM.Hcap
	HeatCapacity *float64 `json:"heatCapacity,omitempty"`

	// MoistCapacity は `Mxcap=<mxcap>` 室内空気に付加する湿気容量 [kg/(kg/kg)]。
	//
	// 内部フィールド: ROOM.Mxcap
	MoistCapacity *float64 `json:"moistCapacity,omitempty"`

	// FloorSolarRatio は `flrsr=<flrsr>` 床の日射吸収比率 [-]。
	// 設定値スケジュール名または内部変数名。未指定なら既定値 0.3。
	//
	// 内部フィールド: ROOM.flrsr(`&Schdl.Val[k]` に解決される)
	FloorSolarRatio string `json:"floorSolarRatio,omitempty"`

	// FurnitureSolarRatio は `fsolm=<fsolm>` 家具への日射吸収割合 [-]。
	// 設定値スケジュール名または内部変数名。
	//
	// 内部フィールド: ROOM.fsolm
	FurnitureSolarRatio string `json:"furnitureSolarRatio,omitempty"`

	// Alc は `alc=<alc>` 室内表面熱伝達率 [W/(m2·K)]。
	// 設定値スケジュール名または内部変数名。
	//
	// 内部フィールド: ROOM.alc
	Alc string `json:"alc,omitempty"`

	// MCAP は `MCAP=<mcap>` 室内に置かれた物体の熱容量 [J/K]。
	// 設定値スケジュール名または内部変数名。
	//
	// 内部フィールド: ROOM.MCAP
	MCAP string `json:"mcap,omitempty"`

	// CM は `CM=<cm>` 室内に置かれた物体と室内空気との間の熱コンダクタンス [W/K]。
	// 設定値スケジュール名または内部変数名。
	//
	// 内部フィールド: ROOM.CM
	CM string `json:"cm,omitempty"`

	// OTcWeight は `OTc=<otc>` 作用温度設定時の対流成分重み係数 [-]。
	// 設定値スケジュール名または内部変数名。
	//
	// 内部フィールド: ROOM.OTsetCwgt
	OTcWeight string `json:"otcWeight,omitempty"`

	// PCMFurn は `PCMFurn=(<pcmname>,<mass>)` PCM 内蔵家具。
	// nil なら PCM 家具なし。
	//
	// 内部フィールド: ROOM.PCM / ROOM.PCMfurnname / ROOM.mPCM
	PCMFurn *RoomPCMFurn `json:"pcmFurn,omitempty"`

	// FormFactorN は `Fij <N>` 形態係数を直接与えるときの室内表面数 N。
	// nil なら形態係数は面積割で近似計算される(ROOM.fij = 'A')。
	//
	// 内部フィールド: ROOM.fij('F' になる) / ROOM.F の確保サイズ N*N
	FormFactorN *int `json:"formFactorN,omitempty"`

	// FormFactors は `Fij <N> <f11> <f12> ... ;` で与える形態係数の並び。
	// N*N 個に満たない場合、残りは 0 のままになる。
	//
	// 内部フィールド: ROOM.F
	FormFactors []float64 `json:"formFactors,omitempty"`

	// Rsrnx は `rsrnx` 共用壁でない内壁で隣室側表面放射を考慮する。
	//
	// 内部フィールド: ROOM.rsrnx
	Rsrnx bool `json:"rsrnx,omitempty"`

	// PrintSurface は `*s` 室内表面温度・部位別表面熱流・表面熱伝達率の出力指定。
	//
	// 内部フィールド: ROOM.sfpri
	PrintSurface bool `json:"printSurface,omitempty"`

	// PrintHeatGain は `*q` 日射熱取得・室内発熱・隙間風熱取得要素の出力指定。
	//
	// 内部フィールド: ROOM.eqpri
	PrintHeatGain bool `json:"printHeatGain,omitempty"`

	// PrintSurfaceElements は `*sfe`(部位ラベルより前に書いたもの)
	// 要素別壁体表面温度の出力指定。
	//
	// **この指定は以降のすべての室に引き継がれる**(C版は室ごとにリセットするが、
	// 現行 Go 版のローカル変数 sfemark は関数スコープでリセットされない。
	// 挙動を変えないため DTO/buildRoom もこれに合わせている)。
	// また、この指定は部位側の `*sfe`(RoomSurfaceDef.PrintSurfaceElements)を
	// **上書きする**。
	//
	// 内部フィールド: RMSRF.sfepri(室ではなく各部位に配られる)
	PrintSurfaceElements bool `json:"printSurfaceElements,omitempty"`

	// ------------------------------------------------------------------
	// 部位
	// ------------------------------------------------------------------

	// Surfaces は室を構成する部位(壁・床・天井・窓)の定義。
	// **記述順に意味がある**(部位ラベルの引き継ぎと、室内表面番号 RMSRF.n の順序)。
	//
	// 内部フィールド: Rmvls.Sd / ROOM.rsrf
	Surfaces []RoomSurfaceDef `json:"surfaces,omitempty"`
}

// RoomPCMFurn は `PCMFurn=(<pcmname>,<mass>)` PCM 内蔵家具の指定。
//
// PCM セクションで定義された PCM を**名前で**参照する(WALL の層と同じ規範)。
type RoomPCMFurn struct {
	// Name は PCM 名称。PCM セクションの `<pcmname>` と一致させる。
	// 見つからない場合はエラーとなり、プロセスが終了する。
	//
	// 内部フィールド: ROOM.PCMfurnname → ROOM.PCM
	Name string `json:"name"`

	// Mass は PCM の量 [m3](家具の PCM 体積)。
	//
	// 内部フィールド: ROOM.mPCM
	Mass float64 `json:"mass"`
}

// RoomSurfaceDef は室を構成する部位1つ(入力の1論理行)を表す DTO。
//
// 内部モデル RMSRF に対応する。
type RoomSurfaceDef struct {
	// ------------------------------------------------------------------
	// 部位ラベル(引き継がれる既定値)
	// ------------------------------------------------------------------

	// ExsLabel は `<外表面名>:` 形式のラベル。外表面(EXSRF)名の既定値になる。
	// 空文字列は「この行にラベルを書かなかった」を意味し、直前に書かれたラベルが
	// 引き継がれる(ファイル冒頭のコメント参照)。
	//
	// `e=` を書いた部位ではそちらが優先される。
	//
	// 内部フィールド: RMSRF.exs(Exsf.Exs の添字に解決される)
	ExsLabel string `json:"exsLabel,omitempty"`

	// NextRoomLabel は `(<隣室名>):` 形式のラベル。隣室名の既定値になる。
	// ExsLabel と同じく、書かなかった行は直前のラベルを引き継ぐ。
	//
	// `r=` を書いた部位、および `c=` で隣室温度係数を与えた部位では使われない。
	//
	// 内部フィールド: RMSRF.nxrmname → RMSRF.nxrm
	NextRoomLabel string `json:"nextRoomLabel,omitempty"`

	// ------------------------------------------------------------------
	// 部位の種類・寸法
	// ------------------------------------------------------------------

	// Ble は部位コード `-<ble>`。RoomBleExternalWall などの定数を使う。
	//
	// 内部フィールド: RMSRF.ble
	Ble string `json:"ble,omitempty"`

	// Area は面積 [m2]。入力ファイルでは次の3通りに書ける。
	//
	//	15.0      … 数値をそのまま書く
	//	3.0*5.0   … 幅×高さ
	//	A=15.0    … キーで書く
	//
	// 内部モデルが持つのは面積だけなので、DTO も `3.0*5.0` は**積を取った値**を持つ。
	// nil のままだと共用内壁の相手側(A が負)としてしか成立せず、
	// そうでなければ面積入力エラーになる。
	//
	// 内部フィールド: RMSRF.A
	Area *float64 `json:"area,omitempty"`

	// ------------------------------------------------------------------
	// 壁体・窓の参照
	// ------------------------------------------------------------------

	// WallName は壁体名(WALL セクションで定義した `<wname>`)。
	// `-W`(窓)以外の部位で、部位コードの後ろに名前だけを書いたものが入る。
	// 空なら部位コードに応じた既定壁体(DFWL)が使われる。
	//
	// 注意: 同じ行に壁体名を複数書いた場合、DTO には最後のものだけが残る
	// (C版/現行 Go 版は 1 つ目から順に検索し、見つからなければその場で終了する)。
	// 書式仕様にも実データにも存在しない書き方なので許容する。
	//
	// 内部フィールド: RMSRF.wd(Rmvls.Wall の添字に解決される)
	WallName string `json:"wallName,omitempty"`

	// Windows は窓の参照。`-W` の後ろに書いた窓名が記述順に入る
	// (窓変更設定 `sw=` で切り替える候補を複数書ける。最大10個)。
	//
	// 内部フィールド: RMSRF.window / RMSRF.fnd / RMSRF.fnmrk(窓種類数は len(fnmrk))
	Windows []RoomWindowRef `json:"windows,omitempty"`

	// Curtain は `if (<条件式>) <窓名>` 動的に開閉するカーテン(窓)の指定。
	// nil なら指定なし。
	//
	// 内部フィールド: RMSRF.Ctlif / RMSRF.DynamicCode / RMSRF.ifwin
	Curtain *RoomSurfaceCurtain `json:"curtain,omitempty"`

	// ------------------------------------------------------------------
	// 境界条件
	// ------------------------------------------------------------------

	// ExsName は `e=<name>` 外表面名(EXSRF セクションで定義)。
	// 空ならラベル `<外表面名>:` の引き継ぎ値が使われる。
	//
	// 内部フィールド: RMSRF.exs
	ExsName string `json:"exsName,omitempty"`

	// SunbrkName は `sb=<name>` 日よけ名(SUNBRK セクションで定義)。
	//
	// 内部フィールド: RMSRF.sb(Rmvls.Snbk の添字に解決される)
	SunbrkName string `json:"sunbrkName,omitempty"`

	// NextRoomName は `r=<name>` 隣室名。
	// 空ならラベル `(<隣室名>):` の引き継ぎ値が使われる
	// (ただし NextRoomCoef を与えた部位では隣室を持たない)。
	//
	// 内部フィールド: RMSRF.nxrmname → RMSRF.nxrm / RMSRF.nextroom
	NextRoomName string `json:"nextRoomName,omitempty"`

	// NextRoomCoef は `c=<c>` 隣室温度係数 [-]。nil なら 1.0。
	//
	// 0 以上の値を与えると「隣室を参照しない」扱いになり、ラベルによる
	// 隣室名の引き継ぎが行われない(C版 blrmdata.c の `Sd->c < 0.0` 判定)。
	//
	// 内部フィールド: RMSRF.c
	NextRoomCoef *float64 `json:"nextRoomCoef,omitempty"`

	// Tnxt は `tnxt=<tnxt>` 当該部位への入射日射の隣接空間への分配率 [-]。
	// nil なら壁体(WALL)の `tnxt=` が使われる。
	//
	// 内部フィールド: RMSRF.tnxt
	Tnxt *float64 `json:"tnxt,omitempty"`

	// ------------------------------------------------------------------
	// 表面熱伝達率・日射吸収比率(いずれもスケジュール名 or 内部変数名)
	// ------------------------------------------------------------------

	// Alc は `alc=<alc>` 室内側対流熱伝達率 [W/(m2·K)]。
	//
	// 内部フィールド: RMSRF.alicsch
	Alc string `json:"alc,omitempty"`

	// Alr は `alr=<alr>` 室内側放射熱伝達率 [W/(m2·K)]。
	//
	// 内部フィールド: RMSRF.alirsch
	Alr string `json:"alr,omitempty"`

	// Fsol は `fsol=<fsol>` 部位室内表面の日射吸収比率 [-]。
	// 指定すると室の「吸収比率を固定した部位数」ROOM.Nfsolfix が 1 増える。
	//
	// 内部フィールド: RMSRF.fsol / RMSRF.ffix_flg
	Fsol string `json:"fsol,omitempty"`

	// ------------------------------------------------------------------
	// 名前づけ
	// ------------------------------------------------------------------

	// PanelName は `i=<name>` 放射暖冷房パネル/部位一体型集熱器の要素名。
	// SYSCMP / SYSPTH からこの名前で参照される。
	// 共用内壁の左右を結びつけるキーにもなる。
	//
	// 内部フィールド: RMSRF.Name
	PanelName string `json:"panelName,omitempty"`

	// RmpName は `rmp=<name>` RMP 名(日影計算用の受照面名)。
	//
	// 内部フィールド: RMSRF.Sname
	RmpName string `json:"rmpName,omitempty"`

	// WindowSwitchName は `sw=<name>` 窓変更設定名(SCHTB の切替設定)。
	//
	// 内部フィールド: RMSRF.fnsw(Schdl.Scw の添字に解決される)
	WindowSwitchName string `json:"windowSwitchName,omitempty"`

	// ------------------------------------------------------------------
	// 空気式集熱器 / 太陽電池一体型
	// ------------------------------------------------------------------

	// PVCap は `PVcap=<pvcap>` 太陽電池アレイの定格発電量 [W]。
	// 指定すると太陽電池付き(RMSRF.PVwallFlg)になる。
	//
	// 内部フィールド: RMSRF.PVwall.PVcap / RMSRF.PVwallFlg
	PVCap *float64 `json:"pvCap,omitempty"`

	// Wsu は `Wsu=<wsu>` 集熱屋根の通気層上側の幅 [m]。
	//
	// 内部フィールド: RMSRF.dblWsu
	Wsu *float64 `json:"wsu,omitempty"`

	// Wsd は `Wsd=<wsd>` 集熱屋根の通気層下側の幅 [m]。
	//
	// 内部フィールド: RMSRF.dblWsd
	Wsd *float64 `json:"wsd,omitempty"`

	// Ndiv は `Ndiv=<ndiv>` 空気式集熱器の流れ方向(入口から出口)の分割数。
	//
	// 内部フィールド: RMSRF.Ndiv / RMSRF.Tc の確保サイズ
	Ndiv *int `json:"ndiv,omitempty"`

	// ------------------------------------------------------------------
	// 出力指定
	// ------------------------------------------------------------------

	// PrintWallTemp は `*p` 壁体内部温度の出力指定。
	//
	// 内部フィールド: RMSRF.wlpri
	PrintWallTemp bool `json:"printWallTemp,omitempty"`

	// PrintShadow は `*shd` 日よけの影面積の出力指定。
	//
	// 内部フィールド: RMSRF.shdpri
	PrintShadow bool `json:"printShadow,omitempty"`

	// PrintSurfaceElements は `*sfe`(部位ラベルより後ろに書いたもの)
	// 要素別壁体表面温度の出力指定。
	//
	// 注意: 現行 Go 版は部位の読み取り後に室側の `*sfe`
	// (RoomDef.PrintSurfaceElements の引き継ぎ値)で**上書きする**ため、
	// この指定は単独では効果がない。挙動を変えないため DTO も同じ扱いにしている。
	//
	// 内部フィールド: RMSRF.sfepri
	PrintSurfaceElements bool `json:"printSurfaceElements,omitempty"`
}

// RoomWindowRef は部位が参照する窓(WINDOW セクションで定義)。
type RoomWindowRef struct {
	// Mark は窓変更設定 `sw=` で使う窓コード。
	// 入力ファイルでは `<mark>:<winname>` のように窓名の前に 1 文字書く。
	// 空文字列ならコードなし。
	//
	// 内部フィールド: RMSRF.fnmrk[]
	Mark string `json:"mark,omitempty"`

	// Name は窓名称。WINDOW セクションの `<winname>` と一致させる。
	//
	// 内部フィールド: RMSRF.fnd[](Rmvls.Window の添字)/ RMSRF.window
	Name string `json:"name"`
}

// RoomSurfaceCurtain は `if (<条件式>) <窓名>` 動的に開閉するカーテンの指定。
type RoomSurfaceCurtain struct {
	// Condition は条件式(外側の括弧を除いたもの)。例: `LD_Tr > 27`。
	//
	// 内部フィールド: RMSRF.DynamicCode
	Condition string `json:"condition"`

	// WindowName は条件が成立したときに使う窓の名称。
	//
	// 内部フィールド: RMSRF.ifwin
	WindowName string `json:"windowName"`

	// WindowsBefore は `if` より前に書かれた窓名(Windows)の数。
	// C版は窓名・`if` の窓を記述順に読み、そのたびに RMSRF.Rwall を上書きする
	// ので、構築直後の Rwall は「最後に書かれたもの」になる。その順序の再現に使う。
	WindowsBefore int `json:"windowsBefore,omitempty"`
}
