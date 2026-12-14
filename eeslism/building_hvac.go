/*
building_hvac.go (室の理想空調を Building の要素に展開するヘルパ。Go 独自)

AddIdealHVAC は「この室を何℃〜何℃に保つ」という指定を、C 版の入力でも書ける普通の要素
(仮想空調機 HCLD・経路・設定値スケジュール・制御)に展開する。展開したものは Building の
要素そのもので、Format したテキストは C 版でもそのまま計算できる(専用のセクションは作らない)。

	室 ──(風量)──> 仮想空調機 HCLD ──> 室      (SYSPTH: > (G) 室 機器 >)

暖房だけ・冷房だけ・冷暖房(不感帯つき)の表し方(C 版の書式で表せる範囲):

  - 暖房だけ: LOAD -e 機器 室_Tr=暖房設定 ; 機器_chmode=HEAT ;
    (冷却が要る時刻は機器が止まり自然室温。chswreset)
  - 冷房だけ: LOAD -e 機器 室_Tr=冷房設定 ; 機器_chmode=COOL ;
  - 冷暖房: 上の暖房の 2 行の後に、前時刻の室温が暖房・冷房設定の中点を超えていれば
    冷房に切り替える 2 行を置く。
    if (室_Tr > 中点) LOAD -e 機器 室_Tr=冷房設定 ; if (室_Tr > 中点) 機器_chmode=COOL ;
    CONTL は記述順に評価され後の行が前の行を上書きする。室温の目標(LOAD)は 1 つの室に
    1 つの機器しか結べない(後の LOAD が負荷計算の相手を上書きする)ので、2 台の機器ではなく
    1 台の目標値とモードを時刻ごとに切り替える。室温が暖房設定〜冷房設定の間にあれば、どちらの
    モードでも機器は止まり自然室温になる(不感帯)。モードは前時刻の室温で決まるので、
    急に冷え込んだ時刻などで 1 時刻だけ遅れることがある。

1 行の制御に設定式を 2 つ並べると後の 1 つしか効かない(CTLST は 1 行に 1 つ)ので、
条件付きの 2 行は別の制御にしている。
*/

package eeslism

import (
	"fmt"
	"strings"
)

// IdealHVAC は AddIdealHVAC の指定。
type IdealHVAC struct {
	// Name は仮想空調機(HCLD)の名前。空なら "<室名>AC"。経路は "<Name>Path"、
	// 設定値スケジュールは "<Name>Theat" "<Name>Tcool" になる。
	Name string

	// Heating は暖房の設定室温 [℃]。nil なら暖房しない。
	Heating *float64
	// Cooling は冷房の設定室温 [℃]。nil なら冷房しない。両方あるときは Heating < Cooling。
	Cooling *float64

	// Hours は運転する時間帯(毎日同じ)。空なら終日。
	Hours []HourRange
	// Operation は運転する日・時刻を決める切替スケジュール(DaySwitches・SwitchSchedules の要素。
	// `-` で運転、`x` で停止)。空なら毎日運転(Hours の時間帯)。季節・曜日で運転を変えるときに使う。
	Operation SwitchID

	// Airflow は室と空調機の間を回る風量 [kg/s]。0 なら室容積の 5 回/h(Volume/600。
	// 室容積が無ければ 0.1)。理想空調(能力の上限なし)なので負荷には効かず、吹出温度だけが変わる。
	Airflow float64
}

// HourRange は時刻 From 時〜To 時(0〜24。From < To)。出力の時刻(その時刻までの 1 時間の値)で
// From 時〜To 時の値が設定値になる(設定値スケジュール `<From>00-(値)-<To>00`)。
type HourRange struct {
	From, To int
}

// IdealHVACIDs は AddIdealHVAC が加えた要素。
type IdealHVACIDs struct {
	Unit            ComponentID  // 仮想空調機(HCLD)
	Path            SystemPathID // 室 → 空調機 → 室 の経路
	HeatingSetpoint ScheduleID   // 暖房の設定値スケジュール(暖房しないなら空)
	CoolingSetpoint ScheduleID   // 冷房の設定値スケジュール(冷房しないなら空)
	Controls        []ControlID  // 経路の運転・負荷計算・運転モードの制御(並び順)
}

// AddIdealHVAC は室 room に理想空調(能力の上限が無い仮想空調機 HCLD による室温制御)を加える。
//
// spec を Building の普通の要素(Components・SystemPaths・DaySchedules・Controls)に展開する
// (展開の仕方はファイル先頭の説明)。Format したテキストは C 版でも同じ計算になる。
// 室の給気口(Room.SupplyAirInlets)は、数が書いてあれば 1 つ増やし、nil なら RoomPathInlets
// (加えた経路を含めて、経路が室に入る数)にする。
//
// 暖房・冷房の熱量は出力 _sc.es の `<Name>_Qs`(顕熱。正が加熱、負が冷却)[W]、
// 室温は _rm.es の `<室名>_Tr`。湿度は制御しない(吹出の絶対湿度は室と同じ)。
//
// 指定が不正(室が無い、設定温度が両方とも無い、暖房 >= 冷房、時間帯が不正、名前が他の要素と
// 重なる等)ならエラーで、b は変更しない。
func (b *Building) AddIdealHVAC(room RoomID, spec IdealHVAC) (IdealHVACIDs, error) {
	fail := func(format string, a ...any) (IdealHVACIDs, error) {
		return IdealHVACIDs{}, fmt.Errorf("eeslism: AddIdealHVAC: "+format, a...)
	}
	if b == nil {
		return IdealHVACIDs{}, errNilBuilding
	}
	r := b.Rooms.Get(room)
	if r == nil {
		return fail("室 %q がありません", room)
	}
	if spec.Heating == nil && spec.Cooling == nil {
		return fail("暖房・冷房の設定温度がどちらもありません")
	}
	if spec.Heating != nil && spec.Cooling != nil && !(*spec.Heating < *spec.Cooling) {
		return fail("暖房の設定温度 %g は冷房の設定温度 %g より低くしてください", *spec.Heating, *spec.Cooling)
	}
	for _, h := range spec.Hours {
		if h.From < 0 || h.To > 24 || h.From >= h.To {
			return fail("時間帯 %d〜%d 時が不正です(0 <= From < To <= 24)", h.From, h.To)
		}
	}
	if spec.Operation != "" && b.DaySwitches.Get(spec.Operation) == nil && b.SwitchSchedules.Get(spec.Operation) == nil {
		return fail("切替スケジュール %q がありません", spec.Operation)
	}
	if spec.Airflow < 0 {
		return fail("風量 %g は 0 以上にしてください", spec.Airflow)
	}

	name := spec.Name
	if name == "" {
		name = r.Name + "AC"
	}
	if name == "" || strings.ContainsAny(name, " \t\n;=-_:()[]<>*!/") {
		return fail("名前 %q は使えません", name)
	}
	pathName := name + "Path"
	heatName, coolName := name+"Theat", name+"Tcool"
	if _, ok := b.elementIDByName(name); ok {
		return fail("要素 %q が既にあります", name)
	}
	if _, ok := b.SystemPaths.IDByName(pathName); ok {
		return fail("経路 %q が既にあります", pathName)
	}
	for _, n := range []string{heatName, coolName} {
		_, d := b.DaySchedules.IDByName(n)
		_, s := b.Schedules.IDByName(n)
		if d || s {
			return fail("設定値スケジュール %q が既にあります", n)
		}
	}

	flow := spec.Airflow
	if flow == 0 {
		flow = 0.1
		if r.Volume != nil && *r.Volume > 0 {
			flow = *r.Volume / 600 // 5 回/h × 1.2 kg/m3 / 3600 s
		}
	}
	periods := func(v float64) []DayValuePeriod {
		if len(spec.Hours) == 0 {
			return []DayValuePeriod{{Start: 0, End: 2400, Value: v}}
		}
		var ps []DayValuePeriod
		for _, h := range spec.Hours {
			ps = append(ps, DayValuePeriod{Start: h.From * 100, End: h.To * 100, Value: v})
		}
		return ps
	}

	// ここから b を変更する(上で検査済みなので失敗しない)
	ids := IdealHVACIDs{}
	ids.Unit = b.Components.Add(Component{Name: name, Type: ComponentLoad})
	unit := ElementID(ids.Unit)
	rm := ElementID(room)
	ids.Path = b.SystemPaths.Add(SystemPath{Name: pathName, System: "A", Fluid: FluidAir,
		Branches: []*PathBranch{{
			Flow:  &FlowSpec{Value: Ptr(flow)},
			Nodes: []*PathNode{{Element: rm}, {Element: unit}},
		}}})
	if r.SupplyAirInlets != nil {
		r.SupplyAirInlets = Ptr(*r.SupplyAirInlets + 1)
	} else {
		r.SupplyAirInlets = Ptr(b.RoomPathInlets(room))
	}
	if spec.Heating != nil {
		ids.HeatingSetpoint = b.DaySchedules.Add(DaySchedule{Name: heatName, Periods: periods(*spec.Heating)})
	}
	if spec.Cooling != nil {
		ids.CoolingSetpoint = b.DaySchedules.Add(DaySchedule{Name: coolName, Periods: periods(*spec.Cooling)})
	}

	add := func(c Control) { ids.Controls = append(ids.Controls, b.Controls.Add(c)) }
	one := func(s Setting) Control { return Control{Settings: []Setting{s}} }
	tr := ElementVar(rm, "Tr")
	if spec.Operation != "" {
		add(one(Setting{Left: VarRef{Path: ids.Path}, Right: VarRef{Switch: spec.Operation}}))
	} else {
		add(one(PathSetting(ids.Path, SwitchOn)))
	}
	switch {
	case spec.Cooling == nil: // 暖房だけ
		add(one(LoadSetting(unit, tr, VarRef{Schedule: ids.HeatingSetpoint})))
		add(one(ModeSetting(unit, ModeHeat)))
	case spec.Heating == nil: // 冷房だけ
		add(one(LoadSetting(unit, tr, VarRef{Schedule: ids.CoolingSetpoint})))
		add(one(ModeSetting(unit, ModeCool)))
	default: // 冷暖房(前時刻の室温が中点を超えていれば冷房)
		mid := (*spec.Heating + *spec.Cooling) / 2
		above := &Condition{Left: tr, Op: ">", Right: ExprVar(fmtTok(mid))}
		add(one(LoadSetting(unit, tr, VarRef{Schedule: ids.HeatingSetpoint})))
		add(one(ModeSetting(unit, ModeHeat)))
		add(Control{If: above, Settings: []Setting{LoadSetting(unit, tr, VarRef{Schedule: ids.CoolingSetpoint})}})
		c := *above
		add(Control{If: &c, Settings: []Setting{ModeSetting(unit, ModeCool)}})
	}
	return ids, nil
}

// RoomPathInlets は経路が室 room に入る数(SystemPaths の末端経路の節点に室が現れる回数)を返す。
// 室を経路に置くときは、Room.SupplyAirInlets(SYSCMP の `<室名> -Nin`)をこの数以上にする:
//
//	r.SupplyAirInlets = eeslism.Ptr(b.RoomPathInlets(room))
//
// 給気口は経路の並び順に割り当てられ(pelmci)、足りなければ後の経路の空気は室に入らない
// (C 版も同じでエラーにならない。テキストの入力にもそうしたものがあるので、SupplyAirInlets が
// nil のときにこの数を自動で使うことはしない: 結果が C 版と変わるため)。
func (b *Building) RoomPathInlets(room RoomID) int {
	n := 0
	for _, p := range b.SystemPaths.items {
		for _, br := range p.Branches {
			for _, nd := range br.Nodes {
				if nd != nil && nd.Element == ElementID(room) {
					n++
				}
			}
		}
	}
	return n
}
