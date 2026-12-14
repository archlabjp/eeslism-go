package eeslism_test

import (
	"context"
	"fmt"
	"os"

	"github.com/archlabjp/eeslism-go/eeslism"
)

// 1 室のモデルに、7〜22 時は 20〜26℃ を保つ理想空調(AddIdealHVAC)を付けて冬の数日間を計算する例。
//
// 材料は標準カタログ(Base/wbmlist.efl)から取り込む(値を手で書き写さない)。室内側の表面熱伝達
// "ali" も書かない(カタログの値が使われる)。
func ExampleBuilding_AddIdealHVAC() {
	catalog := os.DirFS("../Base") // 気象データ・wbmlist.efl・dayweek.efl 等

	b := eeslism.NewBuilding()
	b.Title = "ideal hvac"
	b.Run = &eeslism.RunOptions{
		Files: eeslism.RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run: &eeslism.RunSpec{
			WarmupStart: &eeslism.MonthDay{Month: 1, Day: 1},
			Start:       &eeslism.MonthDay{Month: 1, Day: 8},
			End:         &eeslism.MonthDay{Month: 1, Day: 10},
		},
		Print: eeslism.RunPrintOptions{Days: []eeslism.PrintDay{{Start: eeslism.MonthDay{Month: 1, Day: 10}}}},
	}

	// 外表面: 南面・北面・水平面と深さ 1.5 m の地中
	b.Exterior = &eeslism.ExteriorDefaults{GroundReflectance: 0.2}
	south := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "south", Azimuth: eeslism.ExteriorAzimuth{Kind: eeslism.AzimuthAbsolute, Degrees: 0}})
	north := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "north", Azimuth: eeslism.ExteriorAzimuth{Kind: eeslism.AzimuthAbsolute, Degrees: 180}})
	hor := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "Hor"})
	earth := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "earth", GroundDepth: eeslism.Ptr(1.5)})

	// 材料: せっこうボード・グラスウール 24K・コンクリート(カタログの値)
	m, err := b.AddCatalogMaterials(catalog, "GPB", "GWL", "RC")
	if err != nil {
		fmt.Println(err)
		return
	}
	gpb, gwl, rc := m[0], m[1], m[2]
	layer := func(id eeslism.MaterialID, t float64) eeslism.Layer {
		return eeslism.Layer{Material: id, Thickness: eeslism.Ptr(t)} // 厚さ [m]、室内側から
	}
	extWall := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceExternalWall, Name: "ExtWall",
		Layers: []eeslism.Layer{layer(gpb, 0.0125), layer(gwl, 0.1), layer(rc, 0.15)}})
	roof := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceRoof, Name: "Roof",
		Layers: []eeslism.Layer{layer(gpb, 0.0095), layer(gwl, 0.2)}})
	floor := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceFloor, Name: "Floor",
		Layers: []eeslism.Layer{layer(gpb, 0.012), layer(gwl, 0.1), layer(rc, 0.15)}})
	glass := b.Windows.Add(eeslism.Window{WindowDef: eeslism.WindowDef{Name: "PairGlass",
		SolarTransmittance: eeslism.Ptr(0.7), ThermalResistance: eeslism.Ptr(0.3)}})

	// 室(床 6 m × 5 m、天井高 2.4 m)。すきま風 0.01 kg/s と機器発熱 200 W を常時。
	living := b.Rooms.Add(eeslism.Room{Name: "Living", Volume: eeslism.Ptr(72.0),
		Surfaces: []*eeslism.Surface{
			{Kind: eeslism.SurfaceExternalWall, Exterior: south, Wall: extWall, Area: eeslism.Ptr(10.4)},
			{Kind: eeslism.SurfaceWindow, Exterior: south, Area: eeslism.Ptr(4.0), Windows: []eeslism.WindowUse{{Window: glass}}},
			{Kind: eeslism.SurfaceExternalWall, Exterior: north, Wall: extWall, Area: eeslism.Ptr(14.4)},
			{Kind: eeslism.SurfaceRoof, Exterior: hor, Wall: roof, Area: eeslism.Ptr(30.0)},
			{Kind: eeslism.SurfaceFloor, Exterior: earth, Wall: floor, Area: eeslism.Ptr(30.0)},
		},
		Ventilation: &eeslism.Ventilation{Infiltration: &eeslism.AirFlow{Rate: 0.01, Schedule: eeslism.Const(1)}},
		Appliances:  &eeslism.Appliances{Sensible: &eeslism.SensibleHeat{Convective: 100, Radiative: 100, Schedule: eeslism.Const(1)}},
	})

	// 理想空調: 7〜22 時に 20℃ を下回れば暖房、26℃ を上回れば冷房(その間は自然室温)。
	// 仮想空調機 LivingAC(HCLD)・経路・設定値スケジュール・制御に展開される。
	if _, err := b.AddIdealHVAC(living, eeslism.IdealHVAC{
		Heating: eeslism.Ptr(20.0),
		Cooling: eeslism.Ptr(26.0),
		Hours:   []eeslism.HourRange{{From: 7, To: 22}},
	}); err != nil {
		fmt.Println(err)
		return
	}

	// 計算中のモニター: OnStep は毎時刻(助走期間も含む)に呼ばれる。値は .es の列と同じ名前で引ける。
	// ここでは 1/10 のいくつかの時刻だけ、室温と空調機の顕熱(正: 暖房、負: 冷房)を表示する。
	show := map[int]bool{6: true, 7: true, 10: true, 12: true, 14: true, 18: true, 22: true, 24: true}
	onStep := func(s *eeslism.Step) error {
		if s.Warmup || s.Month != 1 || s.Day != 10 || !show[s.Hour] {
			return nil
		}
		tr, _ := s.Value("Living_Tr")
		qs, _ := s.Value("LivingAC_Qs")
		fmt.Printf("1/10 %2d時 室温 %4.1f℃ 空調 %6.1fW\n", s.Hour, tr, qs)
		return nil // error を返すと計算はそこで止まる
	}

	out := eeslism.NewMemOutput()
	if err := eeslism.Run(context.Background(), b, eeslism.EntryOptions{
		CatalogFS: catalog, Output: out, Name: "hvac", OnStep: onStep,
	}); err != nil {
		fmt.Println(err)
		return
	}

	// 計算後は .es を表で読むこともできる(日積算 _dc.es の最後の日が 1/10)。
	dc, err := out.Table("hvac_dc.es")
	if err != nil {
		fmt.Println(err)
		return
	}
	qsh, _ := dc.Series("LivingAC_Qsh")
	qsc, _ := dc.Series("LivingAC_Qsc")
	fmt.Printf("1/10 暖房 %.1f kWh 冷房 %.1f kWh\n", qsh[len(qsh)-1], qsc[len(qsc)-1])
	// Output:
	// 1/10  6時 室温 15.8℃ 空調    0.0W
	// 1/10  7時 室温 20.0℃ 空調  646.4W
	// 1/10 10時 室温 21.8℃ 空調    0.0W
	// 1/10 12時 室温 25.4℃ 空調    0.0W
	// 1/10 14時 室温 26.0℃ 空調 -254.5W
	// 1/10 18時 室温 23.3℃ 空調    0.0W
	// 1/10 22時 室温 20.7℃ 空調    0.0W
	// 1/10 24時 室温 19.6℃ 空調    0.0W
	// 1/10 暖房 0.9 kWh 冷房 -0.7 kWh
}
