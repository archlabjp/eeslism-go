package eeslism

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// (*Building).Format(Building → 入力テキスト)のテスト。
//
//	go test ./eeslism -run TestBuildingFormat                          # 不動点は全件、計算は代表ケース
//	EESLISM_BUILDING_ALL=1 go test ./eeslism -run TestBuildingFormat   # 計算も全件

// formatCaseCases は計算まで比べるケース(既定は代表、EESLISM_BUILDING_ALL=1 で全件)。
func formatCaseCases(t *testing.T) []string {
	if os.Getenv("EESLISM_BUILDING_ALL") != "" {
		return buildingAllCases(t)
	}
	return buildingRepresentativeCases
}

// parseCaseBuilding はケースの入力を ParseBuilding で読む(入力テキストも返す)。
func parseCaseBuilding(t *testing.T, rel string) (*Building, string) {
	t.Helper()
	src := filepath.Join(buildingCaseRoot, filepath.FromSlash(rel))
	text, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseBuilding(bytes.NewReader(text), EntryOptions{CatalogFS: fuzzCatalog(t), Name: filepath.Base(src)})
	if err != nil {
		t.Fatalf("ParseBuilding %s: %v", rel, err)
	}
	return b, string(text)
}

func formatString(t *testing.T, b *Building, opts FormatOptions) string {
	t.Helper()
	var buf bytes.Buffer
	if err := b.FormatWith(&buf, opts); err != nil {
		t.Fatalf("Format: %v", err)
	}
	return buf.String()
}

// formatRunResult は1回の計算の出力(全ファイル・エラー)。
type formatRunResult struct {
	files map[string][]byte
	err   string
}

// runTextIn は input を dir のファイル name として(入力の隣のファイルは dir から)計算する。
func runTextIn(t *testing.T, dir fs.FS, name, input string, catalog fs.FS) formatRunResult {
	t.Helper()
	in := fstest.MapFS{name: {Data: []byte(input)}}
	if dir != nil {
		ents, _ := fs.ReadDir(dir, ".")
		for _, e := range ents {
			if e.Type().IsRegular() && e.Name() != name {
				data, _ := fs.ReadFile(dir, e.Name())
				in[e.Name()] = &fstest.MapFile{Data: data}
			}
		}
	}
	out := NewMemOutput()
	err := EntryContext(context.Background(), name, ".", EntryOptions{InputFS: in, CatalogFS: catalog, Output: out})
	return formatRunResult{files: out.Files(), err: fmt.Sprint(err)}
}

func compareRunResults(t *testing.T, label string, want, got formatRunResult) {
	t.Helper()
	if want.err != got.err {
		t.Errorf("%s: error %s, want %s", label, got.err, want.err)
	}
	for n, w := range want.files {
		g, ok := got.files[n]
		if !ok {
			t.Errorf("%s: missing %s", label, n)
			continue
		}
		if !bytes.Equal(w, g) {
			t.Errorf("%s: %s differs", label, n)
		}
	}
	for n := range got.files {
		if _, ok := want.files[n]; !ok {
			t.Errorf("%s: extra %s", label, n)
		}
	}
}

// TestBuildingFormat_FixedPoint: テキスト → ParseBuilding → Format → ParseBuilding が元の Building と
// JSON で一致し、Format が不動点になる(比較テストの全入力)。
func TestBuildingFormat_FixedPoint(t *testing.T) {
	catalog := fuzzCatalog(t)
	for _, rel := range buildingAllCases(t) {
		t.Run(rel, func(t *testing.T) {
			b1, _ := parseCaseBuilding(t, rel)
			text1 := formatString(t, b1, FormatOptions{})
			b2, err := ParseBuilding(strings.NewReader(text1), EntryOptions{CatalogFS: catalog, Name: filepath.Base(rel)})
			if err != nil {
				t.Fatalf("ParseBuilding(Format): %v\n%s", err, text1)
			}
			j1, _ := json.Marshal(b1)
			j2, _ := json.Marshal(b2)
			if !bytes.Equal(j1, j2) {
				t.Errorf("Building differs after Format → ParseBuilding\n--- text ---\n%s", text1)
			}
			if text2 := formatString(t, b2, FormatOptions{}); text2 != text1 {
				t.Errorf("Format is not a fixed point")
			}
		})
	}
}

// TestBuildingFormat_RoundTripOutputs: テキスト → ParseBuilding → Format → 計算 の全出力ファイル・
// エラーが、元のテキストを計算した結果とバイト一致する。
func TestBuildingFormat_RoundTripOutputs(t *testing.T) {
	catalog := fuzzCatalog(t)
	for _, rel := range formatCaseCases(t) {
		t.Run(rel, func(t *testing.T) {
			b, text := parseCaseBuilding(t, rel)
			src := filepath.Join(buildingCaseRoot, filepath.FromSlash(rel))
			dir := os.DirFS(filepath.Dir(src))
			name := filepath.Base(src)
			want := runTextIn(t, dir, name, text, catalog)
			got := runTextIn(t, dir, name, formatString(t, b, FormatOptions{}), catalog)
			compareRunResults(t, rel, want, got)
		})
	}
}

// formatTestBuilding は一から組んだ外皮だけの小さな Building(独自の材料を含む)。
func formatTestBuilding() *Building {
	f := func(v float64) *float64 { return &v }
	b := NewBuilding()
	b.Title = "Format test"
	b.Run = &RunOptions{
		Files: RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run:   &RunSpec{WarmupStart: &MonthDay{Month: 1, Day: 1}, Start: &MonthDay{Month: 1, Day: 5}, End: &MonthDay{Month: 1, Day: 7}},
	}
	south := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "south", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute}})
	north := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "north", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 180}})
	hor := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "Hor"})
	b.Materials.Add(Material{Name: "ali", Conductivity: 9.3})
	conc := b.Materials.Add(Material{Name: "MyConc", Conductivity: 1.55, VolumetricHeatCapacity: 1.9e6})
	ins := b.Materials.Add(Material{Name: "MyIns", Conductivity: 0.04, VolumetricHeatCapacity: 33.3e3})
	ext := b.Walls.Add(Wall{Kind: SurfaceExternalWall, Name: "Ext", Layers: []Layer{
		{Material: ins, Thickness: f(0.05)}, {Material: conc, Thickness: f(0.12)}}})
	roof := b.Walls.Add(Wall{Kind: SurfaceRoof, Name: "Roof", Layers: []Layer{
		{Material: ins, Thickness: f(0.1)}, {Material: conc, Thickness: f(0.15)}}})
	glass := b.Windows.Add(Window{WindowDef: WindowDef{Name: "Glass", SolarTransmittance: f(0.7), ThermalResistance: f(0.3)}})
	b.Rooms.Add(Room{Name: "R1", Volume: f(60), Surfaces: []*Surface{
		{Kind: SurfaceExternalWall, Exterior: south, Wall: ext, Area: f(8)},
		{Kind: SurfaceWindow, Exterior: south, Area: f(4), Windows: []WindowUse{{Window: glass}}},
		{Kind: SurfaceExternalWall, Exterior: north, Wall: ext, Area: f(12)},
		{Kind: SurfaceRoof, Exterior: hor, Wall: roof, Area: f(25)},
	}})
	return b
}

// TestBuildingFormat_FromScratch: 一から組んだ Building を Format(材料は FormatMaterials の
// カタログ)したテキストの計算結果が Run と一致する。
func TestBuildingFormat_FromScratch(t *testing.T) {
	b := formatTestBuilding()
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	var mat bytes.Buffer
	if err := b.FormatMaterials(&mat); err != nil {
		t.Fatal(err)
	}
	catalog := fstest.MapFS{}
	for n, f := range fuzzCatalog(t).(fstest.MapFS) {
		catalog[n] = f
	}
	catalog["building.wbm"] = &fstest.MapFile{Data: mat.Bytes()}
	text := formatString(t, b, FormatOptions{MaterialCatalog: "building.wbm"})
	if !strings.Contains(text, "wbmlist=building.wbm;") || !strings.Contains(text, "SYSCMP\n*\n") {
		t.Fatalf("unexpected text:\n%s", text)
	}

	out := NewMemOutput()
	if err := Run(context.Background(), b, EntryOptions{CatalogFS: catalog, Output: out, Name: "scratch.txt"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := runTextIn(t, nil, "scratch.txt", text, catalog)
	if got.err != "<nil>" {
		t.Fatalf("text run: %s\n%s", got.err, text)
	}
	if _, ok := out.File("scratch_rm.es"); !ok {
		t.Fatalf("Run wrote no scratch_rm.es: %v", out.Names())
	}
	// Run はテキストを読む段の出力(.log の解析メッセージ等)を持たないので .es で比べる
	for n, w := range out.Files() {
		if !strings.HasSuffix(n, ".es") {
			continue
		}
		if !bytes.Equal(w, got.files[n]) {
			t.Errorf("%s differs between Run and Format → EntryContext\n%.300s\n---\n%.300s", n, w, got.files[n])
		}
	}

	// FormatMaterials → カタログとして読み直した材料は元と一致する(ParseBuilding で確かめる)
	b2, err := ParseBuilding(strings.NewReader(text), EntryOptions{CatalogFS: catalog, Name: "scratch.txt"})
	if err != nil {
		t.Fatal(err)
	}
	j1, _ := json.Marshal(b.Materials)
	j2, _ := json.Marshal(b2.Materials)
	if !bytes.Equal(j1, j2) {
		t.Errorf("materials differ\n%s\n%s", j1, j2)
	}
}

// TestBuildingFormat_RawWithoutSource: 原文の無い Raw(JSON から読んだもの)は Format がエラーにする。
// Clone は原文を引き継ぐ。
func TestBuildingFormat_RawWithoutSource(t *testing.T) {
	b, _ := parseCaseBuilding(t, "L2_equipment/boiler_heating/vcfile_qo_test.txt")
	if len(b.Raw) == 0 {
		t.Fatal("no raw sections")
	}
	var buf bytes.Buffer
	if err := b.Clone().Format(&buf); err != nil {
		t.Fatalf("Clone().Format: %v", err)
	}
	data, _ := json.Marshal(b)
	j := NewBuilding()
	if err := json.Unmarshal(data, j); err != nil {
		t.Fatal(err)
	}
	// JSON には Compressors・PumpFanCurves のカタログの記録が無いので、比べるカタログを渡す
	err := j.FormatWith(&buf, FormatOptions{CatalogFS: fuzzCatalog(t)})
	if err == nil || !strings.Contains(err.Error(), b.Raw[0].Section.Name) {
		t.Errorf("Format of JSON Raw: err = %v, want error naming %s", err, b.Raw[0].Section.Name)
	}
	if errors.Is(err, errNilBuilding) {
		t.Error("unexpected nil building error")
	}
}

// TestBuildingFormat_Title: Building.Title(語を空白1つで連結)と C 版の形の題目の相互変換。
func TestBuildingFormat_Title(t *testing.T) {
	for _, tc := range []struct{ text, title string }{
		{"TITLE\n\tResidential House ;\n", "Residential House"},
		{"TITLE\n\tA\t B   C ;\n", "A B C"},
		{"TITLE\n\t全角　題目 ;\n", "全角　題目"},
		{"TITLE\n\tA 　 B ;\n", "A 　 B"},
		{"TITLE\n\tA 　 　 B 　 ;\n", "A 　 　 B 　"},
		{"TITLE\n\tone ;\n", "one"},
	} {
		c := cTitleText(tc.text)
		if got := titleFromC(c); got != tc.title {
			t.Errorf("titleFromC(%q) = %q, want %q", c, got, tc.title)
		}
		if got := titleToC(tc.title); got != c {
			t.Errorf("titleToC(%q) = %q, want %q", tc.title, got, c)
		}
	}
}

// TestBuildingFormat_MinimalMatchesC: 一から組んだ最小構成を Format したテキスト
// (testdata/building_minimal/minimal.txt)を C 版で計算した .es(c_output。
// open_eeslism/build/eeslism minimal.txt < /dev/null、カタログは Base を作業ディレクトリに複写)と、
// 同じ Building を Run した .es がバイト一致する。Format の出力も保存したテキストと一致する。
func TestBuildingFormat_MinimalMatchesC(t *testing.T) {
	const dir = "testdata/building_minimal"
	var text bytes.Buffer
	if err := minimalBuilding().Format(&text); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(dir, "minimal.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if text.String() != string(want) {
		t.Errorf("Format differs from %s/minimal.txt\n%s", dir, text.String())
	}
	out := NewMemOutput()
	if err := Run(context.Background(), minimalBuilding(), EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: "minimal.txt"}); err != nil {
		t.Fatal(err)
	}
	cfiles, err := filepath.Glob(filepath.Join(dir, "c_output", "*.es"))
	if err != nil || len(cfiles) == 0 {
		t.Fatalf("no C output: %v", err)
	}
	for _, cf := range cfiles {
		c, _ := os.ReadFile(cf)
		g, ok := out.File(filepath.Base(cf))
		if !ok {
			t.Errorf("Run did not write %s", filepath.Base(cf))
		} else if !bytes.Equal(c, g) {
			t.Errorf("%s differs from C", filepath.Base(cf))
		}
	}
}
