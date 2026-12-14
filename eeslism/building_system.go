/*
building_system.go (Building の機器・系統・制御)

Building の段階3: EQPCAT(機器カタログ)・SYSCMP(システム要素)・SYSPTH(経路)・CONTL(制御)を
Building の型で表す。設計は doc/library_api_design.md「Building の機器・系統・制御」を参照。

	カタログ(機種ごとのコレクション) ←─ Component.Catalog(CatalogID)
	要素(Components)・室・放射パネル・_CW/_OA ←─ ElementID(経路の節点・制御の変数)
	経路(SystemPaths): 系統 → 末端経路(Branch) → 節点(PathNode) の並び。並び順 = 流れの向き
	制御(Controls): 追加順に評価される。式の名前は VarRef(要素・スケジュール等のハンドル + 変数名)

組込み要素(テキストで SYSCMP に書かなくても存在する要素):

  - 室: RoomID がそのまま要素のハンドル(ElementID)。SYSCMP の `<室名> -Nin n` は
    Room.SupplyAirInlets で表す。
  - 放射パネル・部位一体型集熱器: 部位(Surface)の ID(SurfaceID)が要素のハンドル。
    パネル名(テキストの要素名)は Surface.ElementName。
  - 給水 `_CW`・取り入れ外気 `_OA`: 固定のハンドル CityWater / OutdoorAir。
*/
package eeslism

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// ハンドル
// ---------------------------------------------------------------------------

// CatalogID は機器カタログ(EQPCAT の1行)のハンドル。機種ごとのコレクション
// (Boilers・Pumps …)が同じ型を使い、接頭辞で機種が分かる("boi1"・"pump2" 等)。
type CatalogID string

// CompressorID は標準圧縮機特性(reflist.efl の1行)のハンドル。
type CompressorID string

// ComponentID はシステム要素(SYSCMP の1行)のハンドル。
type ComponentID string

// ElementID は経路・制御から参照できるシステム要素のハンドル。次のいずれか:
//
//   - ComponentID(SYSCMP の要素)。三方弁の2つ目の弁は SecondValve(id)
//   - RoomID(室)
//   - SurfaceID(放射パネル・部位一体型集熱器の部位)
//   - CityWater("_CW")・OutdoorAir("_OA")
//   - UnresolvedRef(名前)(解決できなかった名前)
type ElementID string

// SurfaceID は部位(Surface)のハンドル。放射パネル・部位一体型集熱器をシステム要素として
// 参照するときに使う(Building.SurfaceElement が振る)。
type SurfaceID string

// SystemPathID はシステム経路(SYSPTH の1行)のハンドル。
type SystemPathID string

// BranchID は末端経路(SYSPTH の `>` … `>`)のハンドル。経路の中で一意な文字列
// (lift は "br1" … を振る。プログラムで作るときは参照する末端経路にだけ付ければよい)。
type BranchID string

// ControlID は制御(CONTL の1行)のハンドル。
type ControlID string

// 組込みのシステム要素。
const (
	// CityWater は給水(`_CW`。温度は気象データの給水温度 Twsup)。
	CityWater ElementID = CITYWATER_NAME
	// OutdoorAir は取り入れ外気(`_OA`。外気温度 Ta・絶対湿度 xa)。
	OutdoorAir ElementID = OUTDRAIR_NAME
)

// secondValveSuffix は三方弁の2つ目の弁のハンドルの接尾辞。
const secondValveSuffix = "/2"

// SecondValve は三方弁(Component.PairName を持つ要素)の2つ目の弁のハンドルを返す。
func SecondValve(id ComponentID) ElementID { return ElementID(string(id) + secondValveSuffix) }

// ---------------------------------------------------------------------------
// 機器カタログ(EQPCAT)
// ---------------------------------------------------------------------------

// Coil は冷温水コイルのカタログ(`HCC`)。
type Coil struct {
	ID CatalogID `json:"id"`
	HccCatDef
}

// Boiler はボイラのカタログ(`BOI`)。
type Boiler struct {
	ID   CatalogID `json:"id"`
	Name string    `json:"name"`
	// UnlimitedCapacity は機器容量の上限を設けない(`-U`)。
	UnlimitedCapacity bool `json:"unlimitedCapacity,omitempty"`
	// Energy は使用燃料 "G"(ガス) "O"(灯油) "E"(電気)。先頭1文字だけが使われる。
	Energy string `json:"energy,omitempty"`
	// PartLoad は部分負荷特性コード(先頭1文字)。
	PartLoad string `json:"partLoad,omitempty"`
	// BelowMin は負荷が最小出力以下のときの扱い "ON" / "OFF"。
	BelowMin string `json:"belowMin,omitempty"`
	// Rating は定格加熱能力 [W](負なら冷水チラー)。数値(Expr)か設定値スケジュール。
	Rating *ValueRef `json:"rating,omitempty"`
	// Qmin は最小出力 [W]。
	Qmin *float64 `json:"qmin,omitempty"`
	// Efficiency はボイラ効率 [-]。nil なら 1.0。
	Efficiency *float64 `json:"eff,omitempty"`
	// PumpPower は温水ポンプ動力 [W]。
	PumpPower *float64 `json:"ph,omitempty"`
}

// Collector は太陽熱集熱器のカタログ(`COL` 水 / `ACOL` 空気。Kind)。
type Collector struct {
	ID CatalogID `json:"id"`
	CollCatDef
}

// PVArray は太陽電池のカタログ(`PV`)。
type PVArray struct {
	ID CatalogID `json:"id"`
	PVCatDef
}

// Compressor は標準圧縮機特性(reflist.efl の1行)。HeatPump.Compressor が参照する。
// テキストではカタログの reflist.efl に置く(Format は書かない)。
type Compressor struct {
	ID CompressorID `json:"id"`
	RefCompressorSpec
}

// HeatPump はヒートポンプ(圧縮式冷凍機)のカタログ(`REFA`)。
type HeatPump struct {
	ID   CatalogID `json:"id"`
	Name string    `json:"name"`
	// HeatSource は熱源 "a"(空冷) / "w"(冷却塔)。
	HeatSource        string `json:"heatSource,omitempty"`
	UnlimitedCapacity bool   `json:"unlimitedCapacity,omitempty"`
	// Compressor は標準圧縮機特性(Building.Compressors の要素)。テキストの `c=<タイプ>` は
	// 圧縮機の Type(cname)で引く。
	Compressor CompressorID `json:"compressor,omitempty"`
	PartLoad   string       `json:"partLoad,omitempty"`
	// Modes は運転モードの並び "C"(冷房) / "H"(暖房)。
	Modes     []string    `json:"modes,omitempty"`
	Cool      *RefaRating `json:"cool,omitempty"`
	Heat      *RefaRating `json:"heat,omitempty"`
	PumpPower *float64    `json:"ph,omitempty"`
}

// Pipe は配管・ダクトのカタログ(`PIPE` / `DUCT`。Kind)。
type Pipe struct {
	ID CatalogID `json:"id"`
	PipeCatDef
}

// Tank は蓄熱槽のカタログ(`STANK`)。
type Tank struct {
	ID     CatalogID `json:"id"`
	Name   string    `json:"name"`
	Vol    *float64  `json:"vol,omitempty"`    // 槽容量 [m3]
	KAside *float64  `json:"kaSide,omitempty"` // 側面の熱損失係数 [W/K]
	KAtop  *float64  `json:"kaTop,omitempty"`  // 上面 [W/K]
	KAbtm  *float64  `json:"kaBtm,omitempty"`  // 底面 [W/K]
	Gxr    *float64  `json:"gxr,omitempty"`    // 温度分布逆転時の混合係数 [-]
	// Layout は槽分割と流入出口(テキストの `-S N=5 C:1-5 D:5-1 *`)。
	Layout *TankLayout `json:"layout,omitempty"`

	// textSpec は lift が読んだテキストの `-S` の語の並び(JSON には出ない)。textLayout は
	// そのときの Layout の書き方(tankLayoutKey)。build は Layout が変わっていなければテキストの
	// 語をそのまま使う(specTokens。TankLayout で表せない語も入力エラー・計算をテキストどおりにする)。
	textSpec   []string
	textLayout string
}

// specTokens は build が使う `-S` の語の並び(無ければ nil)。lift が読んだテキストから Layout が
// 変わっていなければテキストの語、そうでなければ lower と同じ書き方(tankLayoutTokens)。
func (t *Tank) specTokens() []string {
	if t.textSpec != nil && tankLayoutKey(t.Layout) == t.textLayout {
		return t.textSpec
	}
	if t.Layout == nil {
		return nil
	}
	return tankLayoutTokens(t.Layout)
}

// tankLayoutKey は Layout の書き方(nil は "")。
func tankLayoutKey(l *TankLayout) string {
	if l == nil {
		return ""
	}
	return strings.Join(tankLayoutTokens(l), " ")
}

// TankLayout は蓄熱槽の槽分割数と流入出口。
type TankLayout struct {
	// Divisions は槽の分割数(`N=`)。
	Divisions int `json:"divisions"`
	// Ports は流入出口の並び(並び順が要素の入出口の順)。
	Ports []TankPort `json:"ports,omitempty"`
}

// TankPort は蓄熱槽の流入出口1つ。
type TankPort struct {
	// Ident は経路識別子(1文字。SYSPTH の `<槽名>[<Ident>]` で選ぶ)。
	Ident string `json:"ident"`
	// InLayer は流入する層(1 が最上層)。
	InLayer int `json:"inLayer"`
	// OutLayer は流出する層。内蔵熱交換器(HeatExchanger が非 nil)では使わない。
	OutLayer int `json:"outLayer,omitempty"`
	// HeatExchanger は内蔵熱交換器(nil なら直接流入出)。
	HeatExchanger *TankHeatExchanger `json:"heatExchanger,omitempty"`
}

// TankHeatExchanger は蓄熱槽の内蔵熱交換器。Effectiveness・KA・(Diameter と Length)の
// どれか1つを与える(何も与えなければ温度効率 0)。
type TankHeatExchanger struct {
	Effectiveness *float64 `json:"effectiveness,omitempty"` // 温度効率 [-](`_eff=`)
	KA            *float64 `json:"ka,omitempty"`            // 熱通過率×伝熱面積 [W/K](`_KA=`)
	Diameter      *float64 `json:"diameter,omitempty"`      // 管内径 [m](`_d=<内径>_<長さ>`)
	Length        *float64 `json:"length,omitempty"`        // 管長 [m]
}

// HeatExchanger は熱交換器のカタログ(`HEX`)。
type HeatExchanger struct {
	ID CatalogID `json:"id"`
	HexCatDef
}

// Pump はポンプ・ファンのカタログ(`PUMP` / `FAN`。Kind)。部分負荷特性は
// Building.PumpFanCurves から Kind と Type で引かれる。
type Pump struct {
	ID CatalogID `json:"id"`
	PumpCatDef
}

// VAVUnit は変風量・変流量ユニットのカタログ(`VAV` / `VWV`。Kind)。
type VAVUnit struct {
	ID CatalogID `json:"id"`
	VavCatDef
}

// OMVAVUnit は OM ソーラー用の風量制御のカタログ(`OMVAV`)。
type OMVAVUnit struct {
	ID CatalogID `json:"id"`
	OMVavCatDef
}

// StorageHeater は電気蓄熱暖房器のカタログ(`STHEAT`)。
type StorageHeater struct {
	ID   CatalogID `json:"id"`
	Name string    `json:"name"`
	Q    *float64  `json:"q,omitempty"`    // 電気ヒーター容量 [W]
	Hcap *float64  `json:"hcap,omitempty"` // 熱容量 [J/K]
	KA   *float64  `json:"ka,omitempty"`   // 熱損失係数 [W/K]
	Eff  *float64  `json:"eff,omitempty"`  // 温風吹出温度効率 [-]
	// PCM は内蔵する潜熱蓄熱材(Building.PCMs の要素)。空なら無し。
	PCM PCMID `json:"pcm,omitempty"`
}

// TotalHeatExchanger は全熱交換器のカタログ(`THEX`)。
type TotalHeatExchanger struct {
	ID CatalogID `json:"id"`
	ThexCatDef
}

// Desiccant はデシカント槽のカタログ(`DESICCANT`)。単位は SI
// (テキストは直径 cm・質量 g・充填密度 g/cm3)。
type Desiccant struct {
	ID   CatalogID `json:"id"`
	Name string    `json:"name"`
	// ParticleDiameter はシリカゲルの平均直径 [m](テキスト `r=` は cm)。
	ParticleDiameter *float64 `json:"particleDiameter,omitempty"`
	// Mass はシリカゲルの質量 [kg](テキスト `ms=` は g)。
	Mass *float64 `json:"mass,omitempty"`
	// PackingDensity はシリカゲルの充填密度 [kg/m3](テキスト `rows=` は g/cm3)。
	PackingDensity *float64 `json:"packingDensity,omitempty"`
	Uad            *float64 `json:"uad,omitempty"` // 槽壁面の熱貫流率 [W/(m2·K)]
	A              *float64 `json:"a,omitempty"`   // 槽表面積 [m2]

	// textR・textMs・textRows は lift が読んだテキストの値(cm・g・g/cm3。JSON には出ない)。
	// build はテキストの単位の値を使うので、SI の値がそこから変わっていなければテキストの値を
	// そのまま使う(textUnits。Layer.textMM と同じ)。
	textR, textMs, textRows *float64
}

// textUnits は build が使うテキストの単位の値(直径 cm・質量 g・充填密度 g/cm3)。lift が読んだ
// テキストの値から SI の値が変わっていなければその値、そうでなければ lower と同じ逆換算。
func (d *Desiccant) textUnits() (r, ms, rows *float64) {
	pick := func(text, si *float64, conv func(*float64) *float64, scale float64, f func(float64) float64) *float64 {
		if si == nil {
			return nil
		}
		if text != nil && *conv(text) == *si {
			return cloneF(text)
		}
		return inverseUnit(si, scale, f)
	}
	r = pick(d.textR, d.ParticleDiameter, cmToM, 100, func(x float64) float64 { return x / 100.0 })
	ms = pick(d.textMs, d.Mass, gToKg, 1000, func(x float64) float64 { return x / 1000.0 })
	rows = pick(d.textRows, d.PackingDensity, gcm3ToKgm3, 0.001, func(x float64) float64 { return x * 1000.0 })
	return r, ms, rows
}

// EvapCooler は気化冷却器のカタログ(`EVPCOOLING`)。
type EvapCooler struct {
	ID CatalogID `json:"id"`
	EvacCatDef
}

// ---------------------------------------------------------------------------
// システム要素(SYSCMP)
// ---------------------------------------------------------------------------

// カタログを持たない要素の種類(Component.Type)。
const (
	ComponentDiverging       = DIVERG_TYPE  // "B" 分岐(水)
	ComponentDivergingAir    = DIVGAIR_TYPE // "BA" 分岐(空気)
	ComponentConverging      = CONVRG_TYPE  // "C" 合流(水)
	ComponentConvergingAir   = CVRGAIR_TYPE // "CA" 合流(空気)
	ComponentValve           = VALV_TYPE    // "V" 弁・ダンパー
	ComponentTemperatureValv = TVALV_TYPE   // "VT" 温調弁
	ComponentInflow          = FLIN_TYPE    // "FLI" 流入境界条件
	ComponentLoad            = HCLOAD_TYPE  // "HCLD" 仮想空調機(直膨)
	ComponentLoadWater       = HCLOADW_TYPE // "HCLDW" 仮想空調機(冷温水コイル)
	ComponentRoomAC          = RMAC_TYPE    // "RMAC" ルームエアコン
	ComponentRoomACDetail    = RMACD_TYPE   // "RMACD" ルームエアコン(電中研モデル)
	ComponentHeatMeter       = QMEAS_TYPE   // "QMEAS" カロリーメータ
)

// Component はシステム要素(SYSCMP の1行)。機器(Catalog を持つ)か、カタログを持たない
// 要素(Type)のどちらか。並び順が要素の順(計算・出力の順)になる。
type Component struct {
	ID   ComponentID `json:"id"`
	Name string      `json:"name"`
	// Catalog は機器カタログ(Coils・Boilers … のいずれかの要素)。Type と排他。
	Catalog CatalogID `json:"catalog,omitempty"`
	// Type はカタログを持たない要素の種類(ComponentDiverging 等)。
	Type string `json:"type,omitempty"`
	// PairName は三方弁 `(<弁1> <弁2>)` の2つ目の弁の名前(Type が弁のとき)。2つ目の弁は
	// SecondValve(ID) で参照する。Type 以外の設定は2つ目の弁に適用される(C版と同じ)。
	PairName string `json:"pairName,omitempty"`

	// Inlets は入口(合流)の数 `-Nin`。Outlets は出口(分岐)の数 `-Nout`。
	Inlets  *int `json:"inlets,omitempty"`
	Outlets *int `json:"outlets,omitempty"`
	// InPorts / OutPorts は入口・出口の識別記号(1文字ずつ。`-in` / `-out`)。
	InPorts  []string `json:"inPorts,omitempty"`
	OutPorts []string `json:"outPorts,omitempty"`

	// Length は配管・ダクト長 [m](`-L`)。
	Length *float64 `json:"length,omitempty"`
	// Env は機器の周囲温度(`-env`。定数・気象変数・要素の変数)。Room と排他。
	Env *VarRef `json:"env,omitempty"`
	// Room は機器の設置室(`-room` / `-roomheff`)。
	Room RoomID `json:"room,omitempty"`
	// RoomHeatEff は室内置きボイラの室内供給熱量率 [-](`-roomheff <室> <効率>`)。
	RoomHeatEff *float64 `json:"roomHeatEff,omitempty"`
	// Exterior は集熱器・太陽電池・太陽電池駆動ポンプの方位・傾斜面(`-exs`)。
	Exterior ExteriorID `json:"exterior,omitempty"`
	// ControlledCoil は VWV が制御する冷温水コイル(`-hcc`)。
	ControlledCoil ElementID `json:"controlledCoil,omitempty"`
	// ControlledPanel は VWV が制御する放射パネル(`-pfloor`)。
	ControlledPanel ElementID `json:"controlledPanel,omitempty"`
	// ControlledPanels は OMVAV が制御する放射パネル・集熱器の並び(`-control <名前>-<名前>…`)。
	ControlledPanels []ElementID `json:"controlledPanels,omitempty"`
	// Monitor は弁の流量比率制御で観測する末端経路(`-monitor`)。
	Monitor BranchID `json:"monitor,omitempty"`
	// Wet は冷却コイルの出口相対湿度一定の除湿計算(`-wet`)。WetRHout はその相対湿度 [%](nil なら 90)。
	Wet      bool     `json:"wet,omitempty"`
	WetRHout *float64 `json:"wetRHout,omitempty"`
	// PCMWeight は電気蓄熱暖房器の潜熱蓄熱材の重量 [kg](`-PCMweight`)。
	PCMWeight *float64 `json:"pcmWeight,omitempty"`
	// Ac は集熱器面積 [m2]、PVcap は太陽電池の設置容量 [W]、Area はアレイ面積 [m2](カタログ値を上書き)。
	Ac    *float64 `json:"ac,omitempty"`
	PVcap *float64 `json:"pvcap,omitempty"`
	Area  *float64 `json:"area,omitempty"`

	// Inflow は流入境界条件(Type FLI)の温度・湿度(`-V t=<> x=<> *`)。
	Inflow *InflowParams `json:"inflow,omitempty"`
	// RoomAC はルームエアコン(Type RMAC)の仕様(`-V Qh=… *`)。
	RoomAC *RoomACParams `json:"roomAC,omitempty"`
	// RoomACDetail はルームエアコン(Type RMACD)の仕様。
	RoomACDetail *RoomACDetailParams `json:"roomACDetail,omitempty"`
	// InitialTemp は蓄熱槽・電気蓄熱暖房器の初期温度(`-Tinit`)。
	InitialTemp *InitialTemp `json:"initialTemp,omitempty"`

	// text は lift が読んだテキストの要素(JSON には出ない。textDef)。
	text *textDef[CompntDef]
}

// InflowParams は流入境界条件の温度・湿度。Humidity が nil なら水(温度だけ)、
// 非 nil なら空気(温度と絶対湿度)。
type InflowParams struct {
	Temperature VarRef  `json:"temperature"`
	Humidity    *VarRef `json:"humidity,omitempty"`
}

// RoomACParams はルームエアコン(RMAC)の仕様。単位は W・[-]。
type RoomACParams struct {
	Qh    *float64 `json:"qh,omitempty"`
	Qhmax *float64 `json:"qhmax,omitempty"`
	Qc    *float64 `json:"qc,omitempty"`
	Qcmax *float64 `json:"qcmax,omitempty"`
	COPc  *float64 `json:"copc,omitempty"`
	COPh  *float64 `json:"coph,omitempty"`
	// Extra は解釈されない語(計算は警告を出して読み飛ばす)。そのまま書き戻す。
	Extra []string `json:"extra,omitempty"`
}

// RoomACDetailParams はルームエアコン(RMACD。電中研モデル)の仕様。単位は W・kg/s。
type RoomACDetailParams struct {
	Qc    *float64 `json:"qc,omitempty"`
	Qcmax *float64 `json:"qcmax,omitempty"`
	Qcmin *float64 `json:"qcmin,omitempty"`
	Ec    *float64 `json:"ec,omitempty"`
	Ecmax *float64 `json:"ecmax,omitempty"`
	Ecmin *float64 `json:"ecmin,omitempty"`
	Qh    *float64 `json:"qh,omitempty"`
	Qhmax *float64 `json:"qhmax,omitempty"`
	Qhmin *float64 `json:"qhmin,omitempty"`
	Eh    *float64 `json:"eh,omitempty"`
	Ehmax *float64 `json:"ehmax,omitempty"`
	Ehmin *float64 `json:"ehmin,omitempty"`
	Gi    *float64 `json:"gi,omitempty"`
	Go    *float64 `json:"go,omitempty"`
	Extra []string `json:"extra,omitempty"`
}

// InitialTemp は初期温度 [℃]。Value(全体で一様)・Empty(蓄熱槽が空)・Layers(蓄熱槽の層ごと。
// 上の層から)のどれか1つ。
type InitialTemp struct {
	Empty  bool        `json:"empty,omitempty"`
	Value  *float64    `json:"value,omitempty"`
	Layers []LayerTemp `json:"layers,omitempty"`
}

// LayerTemp は蓄熱槽の層の初期状態。Empty なら空の層(テキストの `E`)。
type LayerTemp struct {
	Empty bool    `json:"empty,omitempty"`
	Temp  float64 `json:"temp,omitempty"`
}

// ---------------------------------------------------------------------------
// 変数の参照(CONTL・-env・流入境界条件)
// ---------------------------------------------------------------------------

// VarRef は制御式などに書く「名前」の参照。ハンドル(要素・スケジュール・経路 …)のどれか1つと
// 変数名 Var、またはハンドルを持たない Expr で表す。テキストの名前は
// `<ハンドルの名前>` または `<ハンドルの名前>_<Var>`(例: Boiler_Tout、LD_Tr、HeatPath_control)。
type VarRef struct {
	Element  ElementID    `json:"element,omitempty"`  // システム要素(機器・室・パネル・_CW/_OA)
	Schedule ScheduleID   `json:"schedule,omitempty"` // 設定値スケジュール
	Switch   SwitchID     `json:"switch,omitempty"`   // 切替スケジュール
	Exterior ExteriorID   `json:"exterior,omitempty"` // 外表面(Var は Idre / Idf / Iw)
	Path     SystemPathID `json:"path,omitempty"`     // システム経路(Var は "" / control)
	Branch   BranchID     `json:"branch,omitempty"`   // 名前付きの末端経路(Var は "" / control / G)
	// Var は変数名(要素の内部変数 "Tout" "Tr" "control" 等)。
	Var string `json:"var,omitempty"`
	// Expr はハンドルを持たない値: 数値・ON/OFF/COOL/HEAT・'<文字>'・気象変数(Ta xa RHa ha Twsup Ihol)・
	// VCFILE の変数名。ハンドルのどれかがあるときは使わない。
	Expr string `json:"expr,omitempty"`
}

// ElementVar は要素 e の変数 v を参照する VarRef を返す(v が空なら要素そのもの)。
func ElementVar(e ElementID, v string) VarRef { return VarRef{Element: e, Var: v} }

// ExprVar はハンドルを持たない値(数値・ON/OFF・気象変数名等)の VarRef を返す。
func ExprVar(expr string) VarRef { return VarRef{Expr: expr} }

// handles は VarRef の非空のハンドルの数。
func (v *VarRef) handles() int {
	n := 0
	for _, s := range []string{string(v.Element), string(v.Schedule), string(v.Switch), string(v.Exterior), string(v.Path), string(v.Branch)} {
		if s != "" {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------------------
// 経路(SYSPTH)
// ---------------------------------------------------------------------------

// 経路の流体(SystemPath.Fluid)。
const (
	FluidWater   = "W" // 水
	FluidAir     = "A" // 空気(温度と湿度)
	FluidAirTemp = "a" // 空気(温度のみ)
)

// SystemPath はシステム経路(SYSPTH の1行)。末端経路(Branches)の並び。
// 経路の並び・末端経路の並び・節点の並びはいずれも計算順・流れの向きに効く(追加順で表す)。
type SystemPath struct {
	ID   SystemPathID `json:"id"`
	Name string       `json:"name"`
	// System は "A"(空調・暖房) / "D"(給湯)(`-sys`)。
	System string `json:"system,omitempty"`
	// Fluid は FluidWater / FluidAir / FluidAirTemp(`-f`)。
	Fluid    string        `json:"fluid,omitempty"`
	Branches []*PathBranch `json:"branches,omitempty"`

	// text は lift が読んだテキストの経路(JSON には出ない。textDef)。
	text *textDef[MainPathDef]
}

// PathBranch は末端経路(`>` … `>`)。Nodes を上流から順に流れる。分岐・合流は
// 分岐要素(Type B/BA)・合流要素(C/CA)を末端経路の端に置いて表す
// (分岐要素の出口の数だけ、その要素から始まる末端経路がある)。
type PathBranch struct {
	// ID は末端経路のハンドル(Component.Monitor・VarRef.Branch が参照するときだけ必要)。
	ID BranchID `json:"id,omitempty"`
	// Name は末端経路名(`name=`)。空なら "Path<SYSPTH 全体での通し番号>"(0 始まり)。
	Name string `json:"name,omitempty"`
	// Flow は流量 [kg/s](`(<流量>)`)、Rate は流量比率 [-](`[<比率>]`)。
	Flow  *FlowSpec   `json:"flow,omitempty"`
	Rate  *FlowSpec   `json:"rate,omitempty"`
	Nodes []*PathNode `json:"nodes,omitempty"`
}

// FlowSpec は流量・流量比率。Value(数値)か Ref(設定値スケジュール・要素の変数・気象変数・
// VCFILE の変数)の一方。
//
// テキストの名前は build が設定値スケジュール → 数値 → 気象変数 → VCFILE → システム要素の順に
// 引く(resolvePathFlow: idsch → envptr)。Ref は制御の VarRef と同じくハンドルで持つので、
// 要素・スケジュールを改名しても lower が新しい名前を書く。
type FlowSpec struct {
	Value *float64 `json:"value,omitempty"`
	Ref   *VarRef  `json:"ref,omitempty"`
}

// PathNode は末端経路上の要素1つ。弁・カロリーメータ・OMVAV は経路の属性として働く
// (流れの節点にはならない)。
type PathNode struct {
	Element ElementID `json:"element"`
	// Port は複数の経路にまたがる要素の経路識別子(`<名前>[<Port>]`。1文字)。
	Port string `json:"port,omitempty"`
	// BatchSchedule は蓄熱槽のバッチ運転の切替スケジュール(`<槽名>/<スケジュール>`)。空なら無し。
	BatchSchedule SwitchID `json:"batchSchedule,omitempty"`
	// Label は末端経路の別名(`<名前>:<Label>`)。非 nil なら末端経路が
	// "<要素名>:<Label>" という名前で制御から参照でき(VarRef.Branch)、
	// Port は直前の節点の値を引き継ぐ(C版と同じ)。
	Label *string `json:"label,omitempty"`
}

// ---------------------------------------------------------------------------
// 制御(CONTL)
// ---------------------------------------------------------------------------

// Control は制御(CONTL の1行)。条件(If・And・Or)が成り立つとき設定(Settings)を行う。
// 並び順に評価する。Valve は温調弁の設定(条件・設定を持たない独立の行)。
type Control struct {
	ID ControlID  `json:"id"`
	If *Condition `json:"if,omitempty"`
	// And は AND 条件(2つまで意味を持つ。3つ目以降は2つ目を上書きする: C版と同じ)。
	And []Condition `json:"and,omitempty"`
	Or  *Condition  `json:"or,omitempty"`
	// Settings は設定式(1行に複数書くと後のものが前を上書きする: C版と同じ)。
	Settings []Setting `json:"settings,omitempty"`
	// Valve は温調弁 `TVALV`。これを持つ行は制御を作らない。
	Valve *ValveSetting `json:"valve,omitempty"`

	// text は lift が読んだテキストの制御(JSON には出ない。textDef)。
	text *textDef[ContlDef]
}

// Condition は条件式 `<Left>[-<Left2>] <Op> <Right>`。
type Condition struct {
	Left  VarRef  `json:"left"`
	Left2 *VarRef `json:"left2,omitempty"` // 差 Left - Left2 を比べる
	// Op は ">" ">=" "<" "<=" "==" "!="。
	Op    string `json:"op"`
	Right VarRef `json:"right"`
}

// Setting は設定式 `<Left>=<Right>`。Load が非 nil なら負荷計算の設定値(`LOAD`)。
type Setting struct {
	Load *LoadMode `json:"load,omitempty"`
	// LoadElement は負荷を監視する機器(`-e`。VAV 等)。Load があるときだけ。
	LoadElement ElementID `json:"loadElement,omitempty"`
	Left        VarRef    `json:"left"`
	Right       VarRef    `json:"right"`
}

// LoadMode は負荷計算のモード。Mode が "" なら冷暖房("LOAD")、"H"/"C" は加熱/冷却、
// Switch があれば切替スケジュールで切り替える(`LOAD:<スケジュール>`)。
type LoadMode struct {
	Mode   string   `json:"mode,omitempty"`
	Switch SwitchID `json:"switch,omitempty"`
}

// ValveSetting は温調弁 `TVALV <弁> [-init <初期開度>] [-Tout <出口温度>]`。
// Init・Tout の名前は FlowSpec.Ref と同じ順(設定値スケジュール → envptr)で引かれる。
type ValveSetting struct {
	Valve ElementID `json:"valve"`
	Init  *VarRef   `json:"init,omitempty"`
	Tout  *VarRef   `json:"tout,omitempty"`
}

// ---------------------------------------------------------------------------
// element の実装
// ---------------------------------------------------------------------------

func (e *Coil) elemID() string                   { return string(e.ID) }
func (e *Coil) setElemID(id string)              { e.ID = CatalogID(id) }
func (e *Coil) elemName() string                 { return e.Name }
func (e *Boiler) elemID() string                 { return string(e.ID) }
func (e *Boiler) setElemID(id string)            { e.ID = CatalogID(id) }
func (e *Boiler) elemName() string               { return e.Name }
func (e *Collector) elemID() string              { return string(e.ID) }
func (e *Collector) setElemID(id string)         { e.ID = CatalogID(id) }
func (e *Collector) elemName() string            { return e.Name }
func (e *PVArray) elemID() string                { return string(e.ID) }
func (e *PVArray) setElemID(id string)           { e.ID = CatalogID(id) }
func (e *PVArray) elemName() string              { return e.Name }
func (e *Compressor) elemID() string             { return string(e.ID) }
func (e *Compressor) setElemID(id string)        { e.ID = CompressorID(id) }
func (e *Compressor) elemName() string           { return e.Name }
func (e *HeatPump) elemID() string               { return string(e.ID) }
func (e *HeatPump) setElemID(id string)          { e.ID = CatalogID(id) }
func (e *HeatPump) elemName() string             { return e.Name }
func (e *Pipe) elemID() string                   { return string(e.ID) }
func (e *Pipe) setElemID(id string)              { e.ID = CatalogID(id) }
func (e *Pipe) elemName() string                 { return e.Name }
func (e *Tank) elemID() string                   { return string(e.ID) }
func (e *Tank) setElemID(id string)              { e.ID = CatalogID(id) }
func (e *Tank) elemName() string                 { return e.Name }
func (e *HeatExchanger) elemID() string          { return string(e.ID) }
func (e *HeatExchanger) setElemID(id string)     { e.ID = CatalogID(id) }
func (e *HeatExchanger) elemName() string        { return e.Name }
func (e *Pump) elemID() string                   { return string(e.ID) }
func (e *Pump) setElemID(id string)              { e.ID = CatalogID(id) }
func (e *Pump) elemName() string                 { return e.Name }
func (e *VAVUnit) elemID() string                { return string(e.ID) }
func (e *VAVUnit) setElemID(id string)           { e.ID = CatalogID(id) }
func (e *VAVUnit) elemName() string              { return e.Name }
func (e *OMVAVUnit) elemID() string              { return string(e.ID) }
func (e *OMVAVUnit) setElemID(id string)         { e.ID = CatalogID(id) }
func (e *OMVAVUnit) elemName() string            { return e.Name }
func (e *StorageHeater) elemID() string          { return string(e.ID) }
func (e *StorageHeater) setElemID(id string)     { e.ID = CatalogID(id) }
func (e *StorageHeater) elemName() string        { return e.Name }
func (e *TotalHeatExchanger) elemID() string     { return string(e.ID) }
func (e *TotalHeatExchanger) setElemID(s string) { e.ID = CatalogID(s) }
func (e *TotalHeatExchanger) elemName() string   { return e.Name }
func (e *Desiccant) elemID() string              { return string(e.ID) }
func (e *Desiccant) setElemID(id string)         { e.ID = CatalogID(id) }
func (e *Desiccant) elemName() string            { return e.Name }
func (e *EvapCooler) elemID() string             { return string(e.ID) }
func (e *EvapCooler) setElemID(id string)        { e.ID = CatalogID(id) }
func (e *EvapCooler) elemName() string           { return e.Name }
func (e *Component) elemID() string              { return string(e.ID) }
func (e *Component) setElemID(id string)         { e.ID = ComponentID(id) }
func (e *Component) elemName() string            { return e.Name }
func (e *SystemPath) elemID() string             { return string(e.ID) }
func (e *SystemPath) setElemID(id string)        { e.ID = SystemPathID(id) }
func (e *SystemPath) elemName() string           { return e.Name }
func (e *Control) elemID() string                { return string(e.ID) }
func (e *Control) setElemID(id string)           { e.ID = ControlID(id) }
func (e *Control) elemName() string              { return "" }

// ---------------------------------------------------------------------------
// カタログの横断
// ---------------------------------------------------------------------------

// catalogEntry はカタログ1件の機種と名前。
type catalogEntry struct {
	kind EqpType // HCCOIL_TYPE 等(COL/ACOL・PIPE/DUCT・PUMP/FAN・VAV/VWV は Kind の値)
	id   CatalogID
	name string
}

// catalogs はカタログを C版 eqpcat の探索順(HCC BOI COL PV REFA PIPE STANK HEX PUMP VAV
// OMVAV STHEAT DESICCANT EVPCOOLING THEX)で返す。同じ名前があれば先のものが使われる。
func (b *Building) catalogs() []catalogEntry {
	var out []catalogEntry
	add := func(kind EqpType, id CatalogID, name string) {
		out = append(out, catalogEntry{kind, id, name})
	}
	for _, c := range b.Coils.items {
		add(HCCOIL_TYPE, c.ID, c.Name)
	}
	for _, c := range b.Boilers.items {
		add(BOILER_TYPE, c.ID, c.Name)
	}
	for _, c := range b.Collectors.items {
		k := EqpType(c.Kind)
		if k == "" {
			k = COLLECTOR_TYPE
		}
		add(k, c.ID, c.Name)
	}
	for _, c := range b.PVs.items {
		add(PV_TYPE, c.ID, c.Name)
	}
	for _, c := range b.HeatPumps.items {
		add(REFACOMP_TYPE, c.ID, c.Name)
	}
	for _, c := range b.Pipes.items {
		k := EqpType(c.Kind)
		if k == "" {
			k = PIPEDUCT_TYPE
		}
		add(k, c.ID, c.Name)
	}
	for _, c := range b.Tanks.items {
		add(STANK_TYPE, c.ID, c.Name)
	}
	for _, c := range b.HeatExchangers.items {
		add(HEXCHANGR_TYPE, c.ID, c.Name)
	}
	for _, c := range b.Pumps.items {
		k := EqpType(c.Kind)
		if k == "" {
			k = PUMP_TYPE
		}
		add(k, c.ID, c.Name)
	}
	for _, c := range b.VAVs.items {
		k := EqpType(c.Kind)
		if k == "" {
			k = VAV_TYPE
		}
		add(k, c.ID, c.Name)
	}
	for _, c := range b.OMVAVs.items {
		add(OMVAV_TYPE, c.ID, c.Name)
	}
	for _, c := range b.StorageHeaters.items {
		add(STHEAT_TYPE, c.ID, c.Name)
	}
	for _, c := range b.Desiccants.items {
		add(DESI_TYPE, c.ID, c.Name)
	}
	for _, c := range b.EvapCoolers.items {
		add(EVAC_TYPE, c.ID, c.Name)
	}
	for _, c := range b.TotalHeatExchangers.items {
		add(THEX_TYPE, c.ID, c.Name)
	}
	return out
}

// catalogByID は id のカタログを返す。無ければ ok=false。
func (b *Building) catalogByID(id CatalogID) (catalogEntry, bool) {
	for _, c := range b.catalogs() {
		if c.id == id {
			return c, true
		}
	}
	return catalogEntry{}, false
}

// catalogByName は name のカタログ(探索順で最初のもの)を返す。
func (b *Building) catalogByName(name string) (catalogEntry, bool) {
	for _, c := range b.catalogs() {
		if c.name == name {
			return c, true
		}
	}
	return catalogEntry{}, false
}

// componentKind は要素の種類(カタログの機種または Type)。分からなければ ""。
func (b *Building) componentKind(c *Component) EqpType {
	if c.Catalog != "" {
		if e, ok := b.catalogByID(c.Catalog); ok {
			return e.kind
		}
		return ""
	}
	return EqpType(c.Type)
}

// ---------------------------------------------------------------------------
// システム要素の横断
// ---------------------------------------------------------------------------

// sysElement はシステム要素1つ(C版 COMPNT の並び: _CW, _OA, 室, パネル, SYSCMP の要素)。
type sysElement struct {
	id   ElementID
	name string
	kind EqpType // ROOM_TYPE・RDPANEL_TYPE・FLIN_TYPE・要素の種類
	comp *Component
	room *Room
	surf *Surface
}

// elements はシステム要素を buildCompo が COMPNT を並べる順で返す(名前の解決は先頭一致)。
func (b *Building) elements() []sysElement {
	out := []sysElement{
		{id: CityWater, name: CITYWATER_NAME, kind: FLIN_TYPE},
		{id: OutdoorAir, name: OUTDRAIR_NAME, kind: FLIN_TYPE},
	}
	for _, r := range b.Rooms.items {
		out = append(out, sysElement{id: ElementID(r.ID), name: r.Name, kind: ROOM_TYPE, room: r})
	}
	for _, p := range b.panels() {
		out = append(out, p)
	}
	for _, c := range b.Components.items {
		k := b.componentKind(c)
		out = append(out, sysElement{id: ElementID(c.ID), name: c.Name, kind: k, comp: c})
		if c.PairName != "" {
			out = append(out, sysElement{id: SecondValve(c.ID), name: c.PairName, kind: k, comp: c})
		}
	}
	return out
}

// panels は放射パネル・部位一体型集熱器になる部位を室・部位の順に返す(C版 Rdpnl の並び)。
// ID の無い部位も並ぶ(要素のハンドルは SurfaceElement で振る)。
func (b *Building) panels() []sysElement {
	var out []sysElement
	for _, r := range b.Rooms.items {
		for _, s := range r.Surfaces {
			if !b.isPanelSurface(s) {
				continue
			}
			out = append(out, sysElement{id: ElementID(s.ID), name: s.ElementName, kind: RDPANEL_TYPE, room: r, surf: s})
		}
	}
	return out
}

// isPanelSurface は部位 s が放射パネル(または部位一体型集熱器)の要素になるか
// (窓でなく、壁体に発熱面・集熱面の目印の層がある。C版 Rdpnl の数え方)。
func (b *Building) isPanelSurface(s *Surface) bool {
	if s.Kind == SurfaceWindow {
		return false
	}
	var w *Wall
	if s.Wall != "" {
		w = b.Walls.Get(s.Wall)
	} else {
		w = b.defaultWall(s.Kind)
	}
	if w == nil {
		return false
	}
	for _, l := range w.Layers {
		if l.Panel {
			return true
		}
	}
	return false
}

// elementByID は id のシステム要素を返す。
func (b *Building) elementByID(id ElementID) (sysElement, bool) {
	if id == "" {
		return sysElement{}, false
	}
	for _, e := range b.elements() {
		if e.id == id {
			return e, true
		}
	}
	// ID の無い部位はパネルとして並ばないので探す
	return sysElement{}, false
}

// elementName は要素 id の名前(未解決なら元の名前)。無ければ ok=false。
func (b *Building) elementName(id ElementID) (string, bool) {
	if n, ok := unresolvedName(string(id)); ok {
		return n, true
	}
	if e, ok := b.elementByID(id); ok {
		return e.name, true
	}
	return "", false
}

// elementIDByName は名前 name のシステム要素(並び順で最初)を返す。
func (b *Building) elementIDByName(name string) (ElementID, bool) {
	for _, e := range b.elements() {
		if e.name == name {
			return e.id, true
		}
	}
	return "", false
}

// assignPanelIDs は放射パネルになる部位に ID を振る(lift)。
func (b *Building) assignPanelIDs() {
	for _, r := range b.Rooms.items {
		for _, s := range r.Surfaces {
			if s.ID == "" && b.isPanelSurface(s) {
				s.ID = b.newSurfaceID()
			}
		}
	}
}

// SurfaceElement は室 room の index 番目の部位(放射パネル・部位一体型集熱器)を
// システム要素として参照するハンドルを返す。部位に ID が無ければ新しく振る。
// 部位が無ければ "" を返す。
func (b *Building) SurfaceElement(room RoomID, index int) ElementID {
	r := b.Rooms.Get(room)
	if r == nil || index < 0 || index >= len(r.Surfaces) {
		return ""
	}
	s := r.Surfaces[index]
	if s.ID == "" {
		s.ID = b.newSurfaceID()
	}
	return ElementID(s.ID)
}

// newSurfaceID はまだ使われていない部位の ID を作る。
func (b *Building) newSurfaceID() SurfaceID {
	used := map[SurfaceID]bool{}
	for _, r := range b.Rooms.items {
		for _, s := range r.Surfaces {
			used[s.ID] = true
		}
	}
	for n := 1; ; n++ {
		id := SurfaceID(fmt.Sprintf("sf%d", n))
		if !used[id] {
			return id
		}
	}
}

// branchByID は末端経路 id とその経路を返す。
func (b *Building) branchByID(id BranchID) (*SystemPath, *PathBranch) {
	if id == "" {
		return nil, nil
	}
	for _, p := range b.SystemPaths.items {
		for _, br := range p.Branches {
			if br.ID == id {
				return p, br
			}
		}
	}
	return nil, nil
}

// branchPlistName は末端経路の名前(name= か既定の "Path<通し番号>")。
func (b *Building) branchPlistName(id BranchID) (string, bool) {
	n := 0
	for _, p := range b.SystemPaths.items {
		for _, br := range p.Branches {
			if br.ID == id {
				if br.Name != "" {
					return br.Name, true
				}
				return fmt.Sprintf("Path%d", n), true
			}
			n++
		}
	}
	return "", false
}

// branchLabelName は末端経路の制御での名前("<要素名>:<Label>"。最後に Label を持つ節点)。
func (b *Building) branchLabelName(br *PathBranch) (string, bool) {
	name, ok := "", false
	for _, nd := range br.Nodes {
		if nd.Label != nil {
			en, _ := b.elementName(nd.Element)
			name, ok = en+":"+*nd.Label, true
		}
	}
	return name, ok
}

// isWeatherVar は気象データの変数名か(kynameptr が最初に見る名前)。
func isWeatherVar(s string) bool {
	switch s {
	case "Ta", "xa", "RHa", "ha", "Twsup", "Ihol":
		return true
	}
	return false
}

// splitVarName は名前を C版 strkey と同じ規則で「最初のキー」と残りに分ける
// (区切りは位置 1 以降の最初の '_')。区切りが無ければ rest は "" で ok=false。
func splitVarName(s string) (head, rest string, ok bool) {
	for i := 1; i < len(s); i++ {
		if s[i] == '_' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

// joinVarName は splitVarName の逆。
func joinVarName(head, v string) string {
	if v == "" {
		return head
	}
	return head + "_" + v
}

// hasSep は s が「位置 1 以降に '_'」を含むか。
func hasSep(s string) bool { return strings.IndexByte(s[min(1, len(s)):], '_') >= 0 }
