/*
building_helpers.go (Building をコードで組み立てるための小さなヘルパ。Go 独自)

  - Ptr: 任意の型の Optional 項目(`*T`)を作る
  - Const / ScheduleRef: ValueRef を値のまま作る(AirFlow.Schedule 等、ポインタでない位置用)
  - SwitchState / OperatingMode: 制御の右辺 ON・OFF・HEAT・COOL の型付きの値
  - PathSetting / ModeSetting / LoadSetting: よく使う設定式(経路の運転、冷暖モード、LOAD)

どれも Building の既存の型(ValueRef・VarRef・Setting)を作るだけで、JSON・Format の
表現は変わらない。doc/library_api_design.md「Building をコードで組み立てるヘルパ」参照。
*/

package eeslism

// Ptr は v を指すポインタを返す(Optional な項目 `*float64` `*int` 等を手で書くためのヘルパ)。
//
//	Volume: eeslism.Ptr(72.0), SupplyAirInlets: eeslism.Ptr(1)
//
// Float64Ptr・IntPtr と同じ(それらは型を固定した版)。
func Ptr[T any](v T) *T { return &v }

// Const は定数 v の ValueRef を値で返す(ConstValue のポインタでない版)。
// AirFlow.Schedule・SensibleHeat.Schedule など、ValueRef を値で持つ項目に使う。
//
//	Infiltration: &eeslism.AirFlow{Rate: 0.01, Schedule: eeslism.Const(1)}
func Const(v float64) ValueRef { return *ConstValue(v) }

// ScheduleRef は設定値スケジュール id の ValueRef を値で返す(ScheduleValue のポインタでない版)。
func ScheduleRef(id ScheduleID) ValueRef { return ValueRef{Schedule: id} }

// SwitchState は経路・機器の運転状態(制御の右辺 ON / OFF)。
type SwitchState string

const (
	SwitchOn  SwitchState = "ON"
	SwitchOff SwitchState = "OFF"
)

// Var は s を制御の右辺に書く VarRef(Expr "ON" / "OFF")を返す。
func (s SwitchState) Var() VarRef { return ExprVar(string(s)) }

// OperatingMode は冷暖房の運転モード(`<機器>_chmode` の右辺 HEAT / COOL)。
//
// 対象は仮想空調機(HCLD・HCLDW)・ルームエアコン(RMAC・RMACD)・ヒートポンプ(REFA)・VAV。
// HEAT なら加熱だけ(冷却が要る時刻は停止し自然室温)、COOL なら冷却だけ。
// 指定しなければ加熱・冷却の両方を行う。
type OperatingMode string

const (
	ModeHeat OperatingMode = "HEAT"
	ModeCool OperatingMode = "COOL"
)

// Var は m を制御の右辺に書く VarRef(Expr "HEAT" / "COOL")を返す。
func (m OperatingMode) Var() VarRef { return ExprVar(string(m)) }

// 負荷計算のモード(LoadMode.Mode。`LOAD:H` / `LOAD:C`)。空なら冷暖房の両方。
const (
	LoadHeatingOnly = "H" // 暖房負荷だけ計算する(冷房負荷になる時刻は自然室温)
	LoadCoolingOnly = "C" // 冷房負荷だけ計算する
)

// PathSetting は経路 path の運転を s にする設定式(`<経路名>=ON` / `=OFF`)を返す。
func PathSetting(path SystemPathID, s SwitchState) Setting {
	return Setting{Left: VarRef{Path: path}, Right: s.Var()}
}

// ModeSetting は機器 e の運転モードを m にする設定式(`<機器名>_chmode=HEAT` / `=COOL`)を返す。
func ModeSetting(e ElementID, m OperatingMode) Setting {
	return Setting{Left: ElementVar(e, "chmode"), Right: m.Var()}
}

// LoadSetting は負荷計算の設定式(`LOAD -e <unit> <target>=<value>`)を返す。
// 機器 unit が、target(例: ElementVar(ElementID(room), "Tr") の室温)を value(設定値スケジュール・
// 定数)に保つ熱量を求める。冷暖房の両方を計算する(加熱・冷却だけにするには Load.Mode を
// LoadHeatingOnly / LoadCoolingOnly にするか、機器の運転モードを ModeSetting で指定する)。
func LoadSetting(unit ElementID, target, value VarRef) Setting {
	return Setting{Load: &LoadMode{}, LoadElement: unit, Left: target, Right: value}
}
