package eeslism_test

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/archlabjp/eeslism-go/eeslism"
)

// roomTempAt は _rm.es から月日時の室温(先頭列)を取り出す(例の表示用)。
func roomTempAt(rm []byte, mmddhh string) string {
	lines := strings.Split(string(rm), "\n")
	for i, l := range lines {
		if strings.TrimSpace(l) == mmddhh && i+1 < len(lines) {
			return strings.Fields(lines[i+1])[0]
		}
	}
	return "?"
}

// Building を一から組み立てて計算する例(外皮だけの1室。機器が無いので自然室温)。
// 単位は SI(層の厚さは m、容積比熱は J/(m3·K))で、層は室内側から並べる。
func ExampleRun() {
	b := eeslism.NewBuilding()
	b.Run = &eeslism.RunOptions{
		Files: eeslism.RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run: &eeslism.RunSpec{
			WarmupStart: &eeslism.MonthDay{Month: 1, Day: 1},
			Start:       &eeslism.MonthDay{Month: 1, Day: 8},
			End:         &eeslism.MonthDay{Month: 1, Day: 8},
		},
		Print: eeslism.RunPrintOptions{Days: []eeslism.PrintDay{{Start: eeslism.MonthDay{Month: 1, Day: 8}}}}, // 時刻別出力の日
	}
	south := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "south", Azimuth: eeslism.ExteriorAzimuth{Kind: eeslism.AzimuthAbsolute}})
	hor := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "Hor"})
	b.Materials.Add(eeslism.Material{Name: "ali", Conductivity: 9.3})
	rc := b.Materials.Add(eeslism.Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})
	fps := b.Materials.Add(eeslism.Material{Name: "FPS", Conductivity: 0.037, VolumetricHeatCapacity: 35e3})
	wall := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceExternalWall, Name: "ExtWall",
		Layers: []eeslism.Layer{{Material: fps, Thickness: f64(0.05)}, {Material: rc, Thickness: f64(0.15)}}})
	roof := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceRoof, Name: "Roof",
		Layers: []eeslism.Layer{{Material: fps, Thickness: f64(0.1)}}})
	glass := b.Windows.Add(eeslism.Window{WindowDef: eeslism.WindowDef{Name: "Glass",
		SolarTransmittance: f64(0.65), ThermalResistance: f64(0.5)}})
	b.Rooms.Add(eeslism.Room{Name: "Room", Volume: f64(54), Surfaces: []*eeslism.Surface{
		{Kind: eeslism.SurfaceExternalWall, Exterior: south, Wall: wall, Area: f64(10)},
		{Kind: eeslism.SurfaceWindow, Exterior: south, Area: f64(3.5), Windows: []eeslism.WindowUse{{Window: glass}}},
		{Kind: eeslism.SurfaceRoof, Exterior: hor, Wall: roof, Area: f64(20)},
	}})

	out := eeslism.NewMemOutput() // 出力先は必須(ディスクに書くなら eeslism.DirOutput)
	err := eeslism.Run(context.Background(), b, eeslism.EntryOptions{
		CatalogFS: os.DirFS("../Base"), // 気象データ・dayweek.efl 等
		Output:    out,
		Name:      "room", // 出力名 room_rm.es 等
	})
	if err != nil {
		fmt.Println(err) // ValidationErrors / *ExitError / *InterruptedError 等
		return
	}
	rm, _ := out.File("room_rm.es")
	fmt.Println("1/8 12:00 室温:", roomTempAt(rm, "01 08 12.00"))
	// Output:
	// 1/8 12:00 室温: 8.81
}

// テキストの入力を Building に読み込み、編集して計算する例。
func ExampleParseBuilding() {
	text, _ := os.ReadFile("../tests/comparison/testdata/L1_basic/simple_room_full/simple_room_full_test.txt")
	catalog := os.DirFS("../Base")
	b, err := eeslism.ParseBuilding(strings.NewReader(string(text)), eeslism.EntryOptions{CatalogFS: catalog})
	if err != nil {
		fmt.Println(err) // *ParseError(C版と同じ文言)・*LiftError
		return
	}

	for _, vol := range []float64{100, 200} {
		c := b.Clone() // 元は変えずに編集
		room := c.Rooms.ByName("TestRoom")
		room.Volume = &vol
		out := eeslism.NewMemOutput()
		if err := eeslism.Run(context.Background(), c, eeslism.EntryOptions{CatalogFS: catalog, Output: out, Name: "case"}); err != nil {
			fmt.Println(err)
			return
		}
		rm, _ := out.File("case_rm.es")
		fmt.Printf("Vol=%g: 1/7 12:00 室温 %s\n", vol, roomTempAt(rm, "01 07 12.00"))
	}
	// Output:
	// Vol=100: 1/7 12:00 室温 15.96
	// Vol=200: 1/7 12:00 室温 15.95
}
