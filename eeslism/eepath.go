/*
eepath.go (Data Structures for System Paths and Components)

このファイルは、建物のエネルギーシミュレーションにおける熱媒（空気、水など）の
流れる経路（パス）や、その経路を構成する機器（コンポーネント）に関するデータ構造を定義します。
これらの構造体は、熱搬送システムや空調システムのモデル化、
エネルギー消費量予測、および制御ロジックの適用に不可欠です。

建築環境工学的な観点:
- **システム構成のモデル化**: 建物のエネルギーシステムは、
  熱源設備、熱搬送設備、空調設備など、様々な機器が配管やダクトで接続されて構成されます。
  このファイルで定義される`COMPNT`（コンポーネント）、`ELOUT`（機器出口）、`ELIN`（機器入口）、
  `PELM`（経路要素）、`PLIST`（末端経路）、`MPATH`（システム経路）などの構造体は、
  これらの複雑なシステム構成を階層的にモデル化することを可能にします。
- **熱媒の種類と状態**: `FliudType`は、
  経路を流れる熱媒の種類（空気の温度、空気の湿度、水など）を定義します。
  `ELIOType`は、機器の入出力ポートにおける熱媒の状態（温度、湿度、熱量など）を識別します。
  これにより、熱媒の種類に応じた適切な熱計算や、
  顕熱と潜熱の分離処理を正確に行うことができます。
- **流量制御と運転モード**: `ControlSWType`は、
  経路や機器の運転状態（ON/OFF、負荷追従、バッチ運転など）を定義します。
  `VAVType`は、VAV（Variable Air Volume）ユニットのタイプを定義し、
  流量制御のモデル化を可能にします。
- **システム統合とエネルギーフロー**: これらのデータ構造は、
  個々の機器の性能だけでなく、
  システム全体での熱媒の流れやエネルギーフローを追跡するために用いられます。
  これにより、システム全体のエネルギー効率を評価し、
  エネルギーの無駄を特定し、
  省エネルギー対策の効果を定量的に把握できます。

このファイルは、建物のエネルギーシミュレーションにおいて、
熱搬送システムや空調システムの複雑な構成と運転を正確にモデル化し、
エネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
package eeslism

import (
	"errors"
	"strconv"
	"strings"
)

type EqpType string

const (
	ROOM_TYPE       EqpType = "ROOM"       // 室
	RDPANEL_TYPE    EqpType = "RPNL"       // 放射パネル
	HCCOIL_TYPE     EqpType = "HCC"        // 冷温水コイル
	BOILER_TYPE     EqpType = "BOI"        // ボイラ－
	COLLECTOR_TYPE  EqpType = "COL"        // 太陽熱集熱器
	ACOLLECTOR_TYPE EqpType = "ACOL"       // 太陽熱集熱器
	REFACOMP_TYPE   EqpType = "REFA"       // ヒートポンプ（圧縮式冷凍機）
	STANK_TYPE      EqpType = "STANK"      // 蓄熱槽
	HEXCHANGR_TYPE  EqpType = "HEX"        // 熱交換器
	STHEAT_TYPE     EqpType = "STHEAT"     // 電気蓄熱暖房器
	THEX_TYPE       EqpType = "THEX"       // 全熱交換器
	DESI_TYPE       EqpType = "DESICCANT"  // デシカント槽
	EVAC_TYPE       EqpType = "EVPCOOLING" // 気化冷却器
	VAV_TYPE        EqpType = "VAV"
	VWV_TYPE        EqpType = "VWV"
)

const (
	COLLECTOR_PDT  = 'w'
	ACOLLECTOR_PDT = 'a'
)

type CATType string
type VAVType rune
type PathType rune

const (
	// ---- Satoh Debug VAV  2000/10/30 ----
	VAV_PDT VAVType = 'A' // 空気
	VWV_PDT VAVType = 'W' // 温水
)

const (
	PIPEDUCT_TYPE EqpType = "PIPE"
	DUCT_TYPE     EqpType = "DUCT"

	PUMP_TYPE EqpType = "PUMP"

	FAN_TYPE EqpType = "FAN"
)

const (
	PIPE_PDT = 'P'
	DUCT_PDT = 'D'

	PUMP_PF = 'P'
	FAN_PF  = 'F'

	PUMP_C  = "C"
	PUMP_Vv = "Vv"
	PUMP_Vr = "Vr"

	FAN_C  = "C"
	FAN_Vd = "Vd"
	FAN_Vs = "Vs"
	FAN_Vp = "Vp"
	FAN_Vr = "Vr"

	PV_TYPE = "PV"

	DIVERG_TYPE   = "B"  // 通過流体が水の分岐要素
	CONVRG_TYPE   = "C"  // 通過流体が水の合流要素
	DIVGAIR_TYPE  = "BA" // 通過流体が空気の分岐要素
	CVRGAIR_TYPE  = "CA" // 通過流体が空気の合流要素
	DIVERGCA_TYPE = "_B"
	CONVRGCA_TYPE = "_C"

	FLIN_TYPE  = "FLI" // 流入境界条件(システム経路への流入条件)
	GLOAD_TYPE = "GLD"

	HCLOAD_TYPE  = "HCLD"  // 仮想空調機コイル(直膨コイル)
	HCLOADW_TYPE = "HCLDW" // 仮想空調機コイル(冷・温水コイル)
	RMAC_TYPE    = "RMAC"  // ルームエアコン
	RMACD_TYPE   = "RMACD"

	QMEAS_TYPE = "QMEAS" // カロリーメータ
	VALV_TYPE  = "V"     // 弁およびダンパー
	TVALV_TYPE = "VT"    // 温調弁（水系統のみ）

	OMVAV_TYPE = "OMVAV"
	OAVAV_TYPE = "OAVAV"

	OUTDRAIR_NAME = "_OA" // パラメータ(C版 OUTDRAIR_PARM "t=Ta x=xa *")は Compodata で COMPNT.Params に直接設定する

	CITYWATER_NAME = "_CW" // パラメータ(C版 CITYWATER_PARM "t=Twsup *")は Compodata で COMPNT.Params に直接設定する
)

type ControlSWType rune

// 通過する流体の種類（a:空気（温度）、x:空気（湿度）、W:水））
type FliudType rune

const (
	AIR_FLD   FliudType = 'A' // 空気??
	AIRt_FLD  FliudType = 't' // 空気（温度）
	AIRa_FLD  FliudType = 'a' // 空気（温度）
	AIRx_FLD  FliudType = 'x' // 空気（湿度）
	WATER_FLD FliudType = 'W' // 水

	HEATING_SYS = 'a'
	HVAC_SYS    = 'A'
	DHW_SYS     = 'W'

	THR_PTYP PathType = 'T'
	CIR_PTYP PathType = 'C'
	BRC_PTYP PathType = 'B'

	DIVERG_LPTP PathType = 'b' // 水または空気の*分岐*
	CONVRG_LPTP PathType = 'c' // 水または空気の*合流*
	IN_LPTP     PathType = 'i' // 経路の先頭が流入境界条件
	OUT_LPTP    PathType = 'o' // 最後尾要素が水または空気の分岐または合流である場合

	OFF_SW   ControlSWType = 'x' // 経路が停止中
	ON_SW    ControlSWType = '-' // 経路が動作中
	LOAD_SW  ControlSWType = 'F'
	FLWIN_SW ControlSWType = 'I'
	BATCH_SW ControlSWType = 'B'

	COOLING_LOAD  ControlSWType = 'C'
	HEATING_LOAD  ControlSWType = 'H'
	HEATCOOL_LOAD ControlSWType = 'L'

	COOLING_SW ControlSWType = 'C'
	HEATING_SW ControlSWType = 'H'

	TANK_FULL                 = 'F'
	TANK_EMPTY                = 'E'
	TANK_EMPTMP               = -777.0
	BTFILL      ControlSWType = 'F'
	BTDRAW      ControlSWType = 'D'

	SYSV_EQV = 'v'
	LOAD_EQV = 'L'
)

type COMPNT struct {
	Name       string        // 機器名称
	Roomname   string        // 機器の設置室名称（-room）
	Eqptype    EqpType       // 機器タイプ（"PIPE"など）
	Envname    string        // 配管等の周囲条件名称（-env）
	Exsname    string        // 方位名称
	Hccname    string        // VWV制御するときの制御対象熱交換器名称
	Rdpnlname  string        // VWV制御するときの制御対象床暖房（未完成）
	Idi        []ELIOType    // 入口の識別記号 (len(Idi) == Nin)
	Ido        []ELIOType    // 出口の識別記号（熱交換器の'C'、'H'や全熱交換器の'E'、'O'など）(len(Ido) == Nout)
	Params     []string      // SYSCMPの"-S"/"-V"ブロックのトークン列（終端の"*"を含まない）。C版 tparm。読み出しは tparmTokens()
	TInit      []string      // SYSCMPの"-Tinit"のトークン列。C版 tparm（Params と同じ欄を共有する）。読み出しは tparmTokens()
	Wetparm    bool          // "-wet" 指定の有無（湿りコイルの出口相対湿度一定モデル）。C版 wetparm == "wet"
	Omparm     string        // 集熱器が直列接続の場合に流れ方向に記載する
	Airpathcpy bool          // 空気経路の場合はtrue（湿度経路用にpathをコピーする）
	Control    ControlSWType
	Eqp        Equipment     // 機器特有の構造体へのポインタ（C版 void *eqp）。DIVERG/CONVRG 等の機器構造体を持たない要素では nil
	Neqp       int
	Ncat       int
	Nout       int           // 出口の数
	Nin        int           // 入口の数
	Nivar      int
	Ac         float64       // 集熱器面積[m2]
	PVcap      float64       // 太陽電池容量[W]
	Area       float64       // 太陽電池アレイ面積[m2]
	Ivparm     *float64
	Eqpeff     float64       // ボイラ室内置き時の室内供給熱量率 [-]
	Elouts     []*ELOUT      // 機器出口の構造体へのポインタ（Nout個）
	Elins      []*ELIN       // 機器入口の構造体へのポインタ（Nin個）
	//	valv	*Valv

	Valvcmp *COMPNT       // 三方弁の対となるValvのComptへのポインタ
	//	x,			/* バルブ開度 */
	//	xinit ;
	//	char	org ;		/* CONTRLで指定されているとき'y' それ以外は'n' */
	//	char	*OMfanName ;	// Valvが参照するファン風量
	MonPlistName string        // VALVで分岐などを流量比率で行う場合の観測対象のPlist名称
	MPCM         float64       // 電気蓄熱暖房器内臓PCMの容量[m3]
}

// Equipment は COMPNT.Eqp に格納できる機器固有構造体（C版 COMPNT.eqp の void* の中身）を表す。
//
// 任意の値が Eqp に入らないよう、格納され得る構造体のポインタ型だけがマーカーメソッド
// isEquipment を実装する。機器ごとの処理は C 版と同様に Eqptype による分岐と
// 型アサーションで書き分ける（C 版関数との対応を保つため、共通操作のメソッド化はしない）。
//
// Eqptype と Eqp の動的型の対応（eesyselmalc_s.go Mecsysalloc / eecmpdat_s.go Compodata）:
//
//	ROOM_TYPE → *ROOM, RDPANEL_TYPE → *RDPNL, HCCOIL_TYPE → *HCC, HEXCHANGR_TYPE → *HEX,
//	BOILER_TYPE → *BOI, COLLECTOR_TYPE/ACOLLECTOR_TYPE → *COLL, PV_TYPE → *PV,
//	REFACOMP_TYPE → *REFA, PUMP_TYPE → *PUMP, PIPEDUCT_TYPE → *PIPE, STANK_TYPE → *STANK,
//	FLIN_TYPE → *FLIN, HCLOAD_TYPE/HCLOADW_TYPE/RMAC_TYPE/RMACD_TYPE → *HCLOAD,
//	VAV_TYPE/VWV_TYPE → *VAV, STHEAT_TYPE → *STHEAT, DESI_TYPE → *DESI, EVAC_TYPE → *EVAC,
//	VALV_TYPE/TVALV_TYPE → *VALV, OMVAV_TYPE → *OMVAV, QMEAS_TYPE → *QMEAS, THEX_TYPE → *THEX
//
// 複数の Eqptype が同じ構造体を共有する（VAV/VWV など）ため、Eqptype の部分集合で分岐する
// 箇所は型ではなく Eqptype で判定すること。
type Equipment interface {
	isEquipment()
}

func (*ROOM) isEquipment()   {}
func (*RDPNL) isEquipment()  {}
func (*HCC) isEquipment()    {}
func (*HEX) isEquipment()    {}
func (*BOI) isEquipment()    {}
func (*COLL) isEquipment()   {}
func (*PV) isEquipment()     {}
func (*REFA) isEquipment()   {}
func (*PUMP) isEquipment()   {}
func (*PIPE) isEquipment()   {}
func (*STANK) isEquipment()  {}
func (*FLIN) isEquipment()   {}
func (*HCLOAD) isEquipment() {}
func (*VAV) isEquipment()    {}
func (*STHEAT) isEquipment() {}
func (*DESI) isEquipment()   {}
func (*EVAC) isEquipment()   {}
func (*VALV) isEquipment()   {}
func (*OMVAV) isEquipment()  {}
func (*QMEAS) isEquipment()  {}
func (*THEX) isEquipment()   {}

// tparmTokens は C 版 COMPNT.tparm 欄の内容を、入力ファイルに書かれたトークン列として返す。
//
// C 版では `-V`/`-S` ブロックと `-Tinit` が同じ tparm 欄を共有し、後から書いた方が残る
// (DTO では TInit が勝つ。両方書く入力は不正)。各機器の読み取り関数(flindat, rmacdat,
// rmacddat, Stankint, Stheatinit)はこの欄をトークン単位で読む。
//
// `-V`/`-S` ブロック由来の場合は、入力どおり終端の "*" を最後の要素として含める
// (flindat/rmacdat はこれを読み取り終了記号として扱い、rmacddat は読み取り対象として扱う)。
// 欄が空(どちらも未指定)なら nil を返す。
//
// 返すスライスは COMPNT の保持するスライスと backing array を共有しないので、
// 呼び出し側が変更してよい。
func (c *COMPNT) tparmTokens() []string {
	if c.TInit != nil {
		return append([]string(nil), c.TInit...)
	}
	if c.Params != nil {
		toks := make([]string, 0, len(c.Params)+1)
		toks = append(toks, c.Params...)
		return append(toks, "*")
	}
	return nil
}

// errUnexpectedNewline は改行トークン("\n")を値として読もうとしたときのエラー。
// tparm 欄を空白連結した文字列から fmt.Sscanf で読んでいた旧実装が返していた
// エラー("unexpected newline")とメッセージを揃えてある。
var errUnexpectedNewline = errors.New("unexpected newline")

// parseTparmFloat は tparm 欄全体を1つの数値として読む(C 版 `atof(tparm)` に対応。
// Stankint の単一温度形式、Stheatinit の初期温度)。
//
// トークンが1つのときはそれを strconv.ParseFloat で読む。0 個(未指定)や複数トークンは
// 数値として解釈できないので、欄を空白連結した文字列を ParseFloat に渡していた旧実装と
// 同じ *strconv.NumError を返す(エラーメッセージに入力の表記を残すため)。
func parseTparmFloat(toks []string) (float64, error) {
	if len(toks) == 1 {
		return strconv.ParseFloat(toks[0], 64)
	}
	return 0, &strconv.NumError{Func: "ParseFloat", Num: strings.Join(toks, " "), Err: strconv.ErrSyntax}
}

type ELOUT struct {
	Id      ELIOType      // 出口の識別番号（熱交換器の'C'、'H'や全熱交換器の'E'、'O'など）
	Fluid   FliudType     // 通過する流体の種類（a:空気（温度）、x:空気（湿度）、W:水））
	Control ControlSWType // 経路の制御
	Sysld   bool          // 負荷を計算する場合は true、成り行きの場合は false（C版 'y'/'n'）
	G       float64       // 流量
	Q       float64       // 熱量
	Sysv    float64       // 連立方程式の答え
	Load    float64
	Co      float64       // 連立方程式の定数
	Coeffo  float64       // 出口の係数
	Coeffin []float64     // 入口の係数（入口複数の場合はそれぞれの係数）
	Sv      int
	Sld     int
	Cmp     *COMPNT       // 機器出口の構造体が属する機器(逆参照)
	Elins   []*ELIN       // 機器出口の構造体が関連する機器入口
	Lpath   *PLIST        // 機器出口が属する末端経路
	Eldobj  *ELOUT
	Emonitr *ELOUT
}

// 経路識別子
type ELIOType rune

const (
	ELIO_None  ELIOType = 0
	ELIO_G     ELIOType = 'G'
	ELIO_C     ELIOType = 'C' // 冷風?
	ELIO_H     ELIOType = 'H' // 温風?
	ELIO_D     ELIOType = 'D' // Tdry
	ELIO_d     ELIOType = 'd' // xdry
	ELIO_V     ELIOType = 'V' // Twet
	ELIO_v     ELIOType = 'v' // xwet
	ELIO_e     ELIOType = 'e' // 排気系統（エンタルピー） ?
	ELIO_E     ELIOType = 'E' // 排気系統（温度）?
	ELIO_O     ELIOType = 'O' // 給気系統（温度） ?
	ELIO_o     ELIOType = 'o' // 給気系統（エンタルピー） ?
	ELIO_x     ELIOType = 'x' // 空気湿度
	ELIO_f     ELIOType = 'f'
	ELIO_r     ELIOType = 'r'
	ELIO_W     ELIOType = 'W' // 温水温度
	ELIO_w     ELIOType = 'w'
	ELIO_t     ELIOType = 't' // 空気温度
	ELIO_i     ELIOType = 'i'
	ELIO_ASTER ELIOType = '*' // 流入経路
	ELIO_SPACE ELIOType = ' '
	ELIO_IN    ELIOType = '>'
)

type ELIN struct {
	Id     ELIOType // 入口の識別番号（熱交換器の'C'、'H'や全熱交換器の'E'、'O'など）
	Sysvin float64  // 連立方程式の答え
	Upo    *ELOUT   // 上流の機器の出口
	Upv    *ELOUT   // 上流の機器の出口(停止している場合はnil)
	Lpath  *PLIST   // 機器入口が属する末端経路
}

// SYSPTHに記載の機器
type PELM struct {
	Co  ELIOType // SYSPTHに記載の機器の出口の識別番号（熱交換器の'C'、'H'や全熱交換器の'E'、'O'など）
	Ci  ELIOType // SYSPTHに記載の機器の入口の識別番号（熱交換器の'C'、'H'や全熱交換器の'E'、'O'など）
	Cmp *COMPNT  // SYSPTH記載の機器の構造体
	//  Pelmx *PELM      // PELM構造体へのポインタ（コメントアウトされているため、Goのコードでは除外）
	Out *ELOUT // 機器の出口
	In  *ELIN  // 機器の入口
}

// 末端経路(主経路・または部分経路)
type PLIST struct {
	UnknownFlow int           // 末端経路が流量未知なら1、既知なら0
	Name        string        // 末端経路の名前
	Type        PathType      // 貫流経路か循環経路かの判定
	Control     ControlSWType // 経路の制御情報
	Batch       bool          // バッチ運転を行う蓄熱槽のあるときtrue
	Org         bool          // 入力された経路のときtrue、複写された経路（空気系統の湿度経路）のとき false
	Plistname   string        // 末端経路の名前
	Lvc         int
	Nvalv       int           // 経路中のバルブ数
	Nvav        int           // 経路中のVAVユニットの数
	NOMVAV      int           // OM用変風量制御ユニット数
	N           int           // 流量計算の時の番号
	// Go / Rate は SYSPTH の `(流量)` / 流量比率の解決先(resolvePathFlow)。数値なら
	// 定数だが、名前なら設定値スケジュールの現在値 &Schdl.Val[k] や envptr の
	// 参照先を指し、毎時刻変わる(CONTL の代入で書き換わることもある)。
	Go          *float64      // 流量の計算に使用される係数
	Gcalc       float64       // 温調弁によって計算された流量を記憶する変数
	G           float64       // 流量
	Rate        *float64      // 流量分配比
	Pelm        []*PELM       // 末端経路内の機器（バルブ、カロリーメータを除く)　OMVAVも除くべき？
	Plmvb       *PELM         // ??
	Lpair       *PLIST
	Plistx      *PLIST        // 空気系当時の湿度系統
	Valv        *VALV         // 弁・ダンパーへの参照 (V,VT用)
	Mpath       *MPATH        // システム経路 MPATH への逆参照
	OMvav       *OMVAV        // OMVAVへの参照 (OMVAV用)
}

// SYSPTHにおける';'で区切られる経路
// SYSPTH (1)--(N) MPATH (1)--(N) PLIST (1) -- (N) PELM
type MPATH struct {
	Name    string        // 経路名称
	Sys     byte          // 系統番号
	Type    PathType      // 貫流経路か循環経路かの判定
	Fluid   FliudType     // 流体種別
	Control ControlSWType // 経路の制御情報
	NGv     int           // ガス導管数
	Ncv     int           // 制御弁数
	Lvcmx   int           // 制御弁の接続数の最大値
	Plist   []*PLIST      // 末端経路
	Pl      []*PLIST      // 末端経路を格納する配列へのポインタ
	Rate    bool          // 流量比率(Plist[x].Rate)が入力されている経路ならtrue
	G0      *float64      // 流量比率設定時の既知流量へのポインタ(他の末端経路の計算値 Plist.G を指す)
	Cbcmp   []*COMPNT     // 流量連立方程式を解くときに使用する分岐・合流機器
}

type SYSEQ struct {
}

type VALV struct {
	Name     string
	Count    int
	X        float64       // バルブ開度
	// Xinit / Tset はスケジュール現在値 &Schdl.Val[k] か envptr の参照先を指す
	// (毎時刻変わる)。Tin / Tout / MGo は経路上の計算値を指す。
	Xinit    *float64      // バルブ開度の初期値
	Org      bool          // CONTRLで指定されているとき true
	Cmp      *COMPNT
	Cmb      *COMPNT
	Mon      *COMPNT
	Tin      *float64
	Tset     *float64
	Tout     *float64
	MGo      *float64
	Plist    *PLIST        // 接続している末端経路への参照
	MonPlist *PLIST
}