package eeslism_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/archlabjp/eeslism-go/eeslism"
)

// Building をコードで組み立てて、冬の数日間を計算する例。
//
// 1 室(外壁・窓・屋根・土間床)に内部発熱と、7〜22 時だけ 20℃ を保つ
// 仮想の暖房機(HCLD)を付ける。単位は SI(層の厚さは m、容積比熱は J/(m3·K))。
func Example_buildingSimpleRoom() {
	b := eeslism.NewBuilding()
	b.Title = "simple room"

	// 1. 計算条件: 1/1 から助走し、1/8〜1/10 を本計算。毎時の出力は 1/10 だけ。
	//    気象データはカタログ(Base)の中のファイル名で指定する。
	b.Run = &eeslism.RunOptions{
		Files: eeslism.RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run: &eeslism.RunSpec{
			WarmupStart: &eeslism.MonthDay{Month: 1, Day: 1},
			Start:       &eeslism.MonthDay{Month: 1, Day: 8},
			End:         &eeslism.MonthDay{Month: 1, Day: 10},
		},
		Print: eeslism.RunPrintOptions{Days: []eeslism.PrintDay{{Start: eeslism.MonthDay{Month: 1, Day: 10}}}},
	}

	// 2. 外表面(方位): 南面・北面・水平面と、深さ 1.5 m の地中。
	b.Exterior = &eeslism.ExteriorDefaults{GroundReflectance: 0.2}
	south := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "south", Azimuth: eeslism.ExteriorAzimuth{Kind: eeslism.AzimuthAbsolute, Degrees: 0}})
	north := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "north", Azimuth: eeslism.ExteriorAzimuth{Kind: eeslism.AzimuthAbsolute, Degrees: 180}})
	hor := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "Hor"})
	earth := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "earth", GroundDepth: f64(1.5)})

	// 3. 材料。"ali"(室内側の表面熱伝達)は壁体があれば必須。
	b.Materials.Add(eeslism.Material{Name: "ali", Conductivity: 9.3})
	gpb := b.Materials.Add(eeslism.Material{Name: "GPB", Conductivity: 0.17, VolumetricHeatCapacity: 1030e3}) // せっこうボード
	gw := b.Materials.Add(eeslism.Material{Name: "GW", Conductivity: 0.045, VolumetricHeatCapacity: 13e3})    // グラスウール
	rc := b.Materials.Add(eeslism.Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})    // コンクリート

	// 4. 壁体。層は室内側から並べる。
	layer := func(m eeslism.MaterialID, t float64) eeslism.Layer {
		return eeslism.Layer{Material: m, Thickness: f64(t)}
	}
	extWall := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceExternalWall, Name: "ExtWall",
		Layers: []eeslism.Layer{layer(gpb, 0.0125), layer(gw, 0.1), layer(rc, 0.15)}})
	roof := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceRoof, Name: "Roof",
		Layers: []eeslism.Layer{layer(gpb, 0.0095), layer(gw, 0.2)}})
	floor := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceFloor, Name: "Floor",
		Layers: []eeslism.Layer{layer(gpb, 0.012), layer(gw, 0.1), layer(rc, 0.15)}})
	glass := b.Windows.Add(eeslism.Window{WindowDef: eeslism.WindowDef{Name: "PairGlass",
		SolarTransmittance: f64(0.7), ThermalResistance: f64(0.3)}})

	// 5. 室(床 6 m × 5 m、天井高 2.4 m)と部位。
	room := b.Rooms.Add(eeslism.Room{Name: "Living", Volume: f64(72),
		Surfaces: []*eeslism.Surface{
			{Kind: eeslism.SurfaceExternalWall, Exterior: south, Wall: extWall, Area: f64(14.4 - 4)},
			{Kind: eeslism.SurfaceWindow, Exterior: south, Area: f64(4), Windows: []eeslism.WindowUse{{Window: glass}}},
			{Kind: eeslism.SurfaceExternalWall, Exterior: north, Wall: extWall, Area: f64(14.4)},
			{Kind: eeslism.SurfaceRoof, Exterior: hor, Wall: roof, Area: f64(30)},
			{Kind: eeslism.SurfaceFloor, Exterior: earth, Wall: floor, Area: f64(30)},
		},
		// すきま風 0.01 kg/s と、機器の顕熱 200 W(対流 100 W + 放射 100 W)を常時。
		Ventilation: &eeslism.Ventilation{Infiltration: &eeslism.AirFlow{Rate: 0.01, Schedule: *eeslism.ConstValue(1)}},
		Appliances:  &eeslism.Appliances{Sensible: &eeslism.SensibleHeat{Convective: 100, Radiative: 100, Schedule: *eeslism.ConstValue(1)}},
		// 暖房機からの給気を受ける口を 1 つ。
		SupplyAirInlets: func() *int { n := 1; return &n }(),
	})

	// 6. 暖房: 室 → 仮想空調機(HCLD) → 室 と空気が回る経路を作る。
	//    7〜22 時は室温 20℃ を保つ負荷計算(LOAD)。時間外はスケジュールの値が無いので暖房しない。
	//    chmode=HEAT で加熱だけにする(日射で 20℃ を超えても冷やさない)。
	heater := b.Components.Add(eeslism.Component{Name: "Heater", Type: eeslism.ComponentLoad})
	path := b.SystemPaths.Add(eeslism.SystemPath{Name: "AirPath", System: "A", Fluid: eeslism.FluidAir,
		Branches: []*eeslism.PathBranch{{
			Flow:  &eeslism.FlowSpec{Value: f64(0.1)}, // 風量 [kg/s]
			Nodes: []*eeslism.PathNode{{Element: eeslism.ElementID(room)}, {Element: eeslism.ElementID(heater)}},
		}}})
	tset := b.DaySchedules.Add(eeslism.DaySchedule{Name: "Tset",
		Periods: []eeslism.DayValuePeriod{{Start: 700, End: 2200, Value: 20}}})
	b.Controls.Add(eeslism.Control{Settings: []eeslism.Setting{
		{Left: eeslism.VarRef{Path: path}, Right: eeslism.ExprVar("ON")}}}) // AirPath=ON
	b.Controls.Add(eeslism.Control{Settings: []eeslism.Setting{
		{Load: &eeslism.LoadMode{}, LoadElement: eeslism.ElementID(heater),
			Left: eeslism.ElementVar(eeslism.ElementID(room), "Tr"), Right: eeslism.VarRef{Schedule: tset}}}}) // LOAD -e Heater Living_Tr=Tset
	b.Controls.Add(eeslism.Control{Settings: []eeslism.Setting{
		{Left: eeslism.ElementVar(eeslism.ElementID(heater), "chmode"), Right: eeslism.ExprVar("HEAT")}}}) // Heater_chmode=HEAT

	// 7. 計算前に検査する(問題はまとめて ValidationErrors で返る)。
	if err := b.Validate(); err != nil {
		fmt.Println(err)
		return
	}

	// 8. 計算。カタログ(気象データ・dayweek.efl 等)は Base ディレクトリから読み、出力はメモリに置く。
	out := eeslism.NewMemOutput()
	err := eeslism.Run(context.Background(), b, eeslism.EntryOptions{
		CatalogFS: os.DirFS("../Base"),
		Output:    out,
		Name:      "simple", // 出力ファイル名の頭(simple_rm.es など)
	})
	if err != nil {
		fmt.Println(err) // *ExitError(入力エラー)など
		return
	}

	// 9. 結果を読む。室温は _rm.es の列 Living_Tr [℃]、暖房機の吹出温度と顕熱の暖房量は
	//    _sc.es の列 Heater_To [℃] と Heater_Qs [W]。どれも出力日 1/10 の 1 時〜24 時の 24 個。
	rm, _ := out.File("simple_rm.es")
	sc, _ := out.File("simple_sc.es")
	tr, to, qs := esColumn(rm, "Living_Tr"), esColumn(sc, "Heater_To"), esColumn(sc, "Heater_Qs")
	for _, h := range []int{6, 7, 9, 12, 15, 22, 24} {
		fmt.Printf("1/10 %2d時  室温 %4.1f℃  吹出 %4.1f℃  暖房 %5.1fW\n", h, tr[h-1], to[h-1], qs[h-1])
	}
	// 日積算は _dc.es(本計算の 1/8〜1/10 の 3 日分。最後が 1/10)。
	// 列 Heater_Qsh が顕熱の加熱量の日合計 [kWh]。
	dc, _ := out.File("simple_dc.es")
	qsh := esColumn(dc, "Heater_Qsh")
	fmt.Printf("1/10 の暖房量  %.1f kWh\n", qsh[len(qsh)-1])

	// 10. 同じモデルは入力テキストにも書き出せる(C 版で同じ計算を確かめるときなど)。
	var text bytes.Buffer
	if err := b.Format(&text); err != nil {
		fmt.Println(err)
		return
	}
	for _, l := range strings.Split(text.String(), "\n") {
		if strings.Contains(l, "Heater") {
			fmt.Println(strings.TrimSpace(l))
		}
	}
	// Output:
	// 1/10  6時  室温 15.6℃  吹出 15.6℃  暖房   0.0W
	// 1/10  7時  室温 20.0℃  吹出 26.7℃  暖房 673.8W
	// 1/10  9時  室温 20.0℃  吹出 20.2℃  暖房  21.0W
	// 1/10 12時  室温 25.9℃  吹出 25.9℃  暖房   0.0W
	// 1/10 15時  室温 28.7℃  吹出 28.7℃  暖房   0.0W
	// 1/10 22時  室温 20.9℃  吹出 20.9℃  暖房   0.0W
	// 1/10 24時  室温 19.6℃  吹出 19.6℃  暖房   0.0W
	// 1/10 の暖房量  1.0 kWh
	// Heater -type HCLD ;
	// > (0.1) Living Heater >
	// LOAD -e Heater Living_Tr=Tset ;
	// Heater_chmode=HEAT ;
}

// esColumn は毎時・日積算の .es ファイルから列 name の値を時刻順に返す(無ければ nil)。
// .es は "#" の行の後に列名の行(「名前 単位種別 型」の 3 語ずつ。1 行に収まらなければ複数行)が続き、
// その後は日時の行(毎時は「月 日 時」、日積算は「月 日」)と、全列の値を並べた行が交互に並ぶ。
func esColumn(data []byte, name string) []float64 {
	lines := strings.Split(string(data), "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) != "#" {
		i++
	}
	col, n := -1, 0 // name の列番号、列の数
	for i++; i < len(lines); i++ {
		f := strings.Fields(lines[i])
		if len(f) > 0 && len(f) <= 3 && f[0][0] >= '0' && f[0][0] <= '9' {
			break // 最初の日時の行(毎時は「月 日 時」、日積算は「月 日」)
		}
		for j := 0; j+2 < len(f); j += 3 {
			if f[j] == name {
				col = n
			}
			n++
		}
	}
	if col < 0 {
		return nil
	}
	var vals []float64
	for ; i+1 < len(lines); i += 2 {
		v := strings.Fields(lines[i+1])
		if len(v) != n {
			break
		}
		x, _ := strconv.ParseFloat(v[col], 64)
		vals = append(vals, x)
	}
	return vals
}
