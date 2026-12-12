package eeslism_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/archlabjp/eeslism-go/eeslism"
)

func f64(v float64) *float64 { return &v }

// Building を一から組み立て、検査し、JSON にする例。
// 参照は Add が返す ID で張る。単位は SI(厚さは m、容積比熱は J/(m3·K))。
func ExampleBuilding() {
	b := eeslism.NewBuilding()
	b.Run = &eeslism.RunOptions{
		Files: eeslism.RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run: &eeslism.RunSpec{
			Start: &eeslism.MonthDay{Month: 1, Day: 1},
			End:   &eeslism.MonthDay{Month: 1, Day: 31},
		},
	}
	south := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "south", Azimuth: eeslism.ExteriorAzimuth{Kind: eeslism.AzimuthAbsolute}})
	b.Materials.Add(eeslism.Material{Name: "ali", Conductivity: 9.3})
	rc := b.Materials.Add(eeslism.Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})
	wall := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceExternalWall, Name: "ExtWall",
		Layers: []eeslism.Layer{{Material: rc, Thickness: f64(0.15)}}}) // 室内側から
	glass := b.Windows.Add(eeslism.Window{WindowDef: eeslism.WindowDef{Name: "Glass", SolarTransmittance: f64(0.79)}})
	living := b.Rooms.Add(eeslism.Room{Name: "Living", Volume: f64(50), Surfaces: []*eeslism.Surface{
		{Kind: eeslism.SurfaceExternalWall, Exterior: south, Wall: wall, Area: f64(10)},
		{Kind: eeslism.SurfaceWindow, Exterior: south, Area: f64(2), Windows: []eeslism.WindowUse{{Window: glass}}},
	}})
	fmt.Println("valid:", b.Validate() == nil)

	// 参照されている要素は削除できない
	fmt.Println("remove glass:", b.Windows.Remove(glass) != nil)

	// 編集はクローンで(元は変わらない)
	c := b.Clone()
	c.Rooms.Get(living).Surfaces[1].Windows = nil
	err := c.Validate()
	var ves eeslism.ValidationErrors
	if errors.As(err, &ves) {
		for _, e := range ves {
			fmt.Printf("%s [%s]\n", e.Path, e.Code)
		}
	}
	fmt.Println("original still valid:", b.Validate() == nil)

	// JSON では参照は ID 文字列
	data, _ := json.Marshal(b.Rooms.Get(living).Surfaces[0])
	fmt.Println(string(data))

	// 既定値を埋めた複製(build が使う値)
	fmt.Println("Ei:", *b.EffectiveDefaults().Walls.Get(wall).Ei)
	// Output:
	// valid: true
	// remove glass: true
	// rooms[Living].surfaces[1].windows [required]
	// original still valid: true
	// {"kind":"E","area":10,"wall":"wall1","exterior":"exs1"}
	// Ei: 0.9
}
