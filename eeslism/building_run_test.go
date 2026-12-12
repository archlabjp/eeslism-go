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
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Building の計算(Run)・テキストからの読み込み(ParseBuilding)・CLI の Building 経由
// (viaBuilding)のテスト。doc/library_api_design.md「建物モデル Building」参照。

// buildingF64 は *float64 を作る。
func buildingF64(v float64) *float64 { return &v }

// minimalBuilding は Building を一から組んだ外皮だけの最小構成(1室・外壁4面・屋根・窓・気象)。
// 機器・系統(SYSCMP/SYSPTH/CONTL)は無く、自然室温を計算する。材料の値は wbmlist.efl と同じ。
func minimalBuilding() *Building {
	b := NewBuilding()
	b.Title = "Minimal building"
	b.Run = &RunOptions{
		Files: RunFileOptions{Weather: "tokyo_3column_SI.has"},
		Run: &RunSpec{
			WarmupStart: &MonthDay{Month: 1, Day: 1},
			Start:       &MonthDay{Month: 1, Day: 8},
			End:         &MonthDay{Month: 1, Day: 14},
		},
		Print: RunPrintOptions{Days: []PrintDay{{Start: MonthDay{Month: 1, Day: 8}, End: &MonthDay{Month: 1, Day: 14}}}},
	}
	b.Exterior = &ExteriorDefaults{GroundReflectance: 0.2}
	south := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "south", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 0}})
	north := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "north", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 180}})
	east := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "east", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: -90}})
	west := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "west", Azimuth: ExteriorAzimuth{Kind: AzimuthAbsolute, Degrees: 90}})
	hor := b.ExteriorSurfaces.Add(ExteriorSurface{Name: "Hor"})

	b.Materials.Add(Material{Name: "ali", Conductivity: 9.3})
	rc := b.Materials.Add(Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})
	fps := b.Materials.Add(Material{Name: "FPS", Conductivity: 0.037, VolumetricHeatCapacity: 35e3})
	gpb := b.Materials.Add(Material{Name: "GPB", Conductivity: 0.17, VolumetricHeatCapacity: 1030e3})
	// 層は室内側から
	ext := b.Walls.Add(Wall{Kind: SurfaceExternalWall, Name: "ExtWall", Layers: []Layer{
		{Material: gpb, Thickness: buildingF64(0.012)},
		{Material: fps, Thickness: buildingF64(0.05)},
		{Material: rc, Thickness: buildingF64(0.15)},
	}})
	roof := b.Walls.Add(Wall{Kind: SurfaceRoof, Name: "Roof", Layers: []Layer{
		{Material: gpb, Thickness: buildingF64(0.012)},
		{Material: fps, Thickness: buildingF64(0.1)},
	}})
	glass := b.Windows.Add(Window{WindowDef: WindowDef{Name: "Glass",
		SolarTransmittance: buildingF64(0.65), AbsorbedSolarGain: buildingF64(0.15), ThermalResistance: buildingF64(0.5)}})
	b.Rooms.Add(Room{Name: "Room", Volume: buildingF64(5 * 4 * 2.7), Surfaces: []*Surface{
		{Kind: SurfaceExternalWall, Exterior: south, Wall: ext, Area: buildingF64(10.0)},
		{Kind: SurfaceWindow, Exterior: south, Area: buildingF64(3.5), Windows: []WindowUse{{Window: glass}}},
		{Kind: SurfaceExternalWall, Exterior: north, Wall: ext, Area: buildingF64(13.5)},
		{Kind: SurfaceExternalWall, Exterior: east, Wall: ext, Area: buildingF64(10.8)},
		{Kind: SurfaceExternalWall, Exterior: west, Wall: ext, Area: buildingF64(10.8)},
		{Kind: SurfaceRoof, Exterior: hor, Wall: roof, Area: buildingF64(20.0)},
	}})
	return b
}

// TestRun_MinimalBuilding: 一から組んだ外皮だけの Building(SYSCMP 等なし)を Run すると、
// 自然室温が計算される(Run が空の SYSCMP/SYSPTH を補う)。b は変更されない。
func TestRun_MinimalBuilding(t *testing.T) {
	b := minimalBuilding()
	before, _ := json.Marshal(b)
	out := NewMemOutput()
	var stdout bytes.Buffer
	err := Run(context.Background(), b, EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: "minimal.txt", Stdout: &stdout})
	if err != nil {
		t.Fatalf("Run: %v\n%s", err, stdout.String())
	}
	after, _ := json.Marshal(b)
	if !bytes.Equal(before, after) {
		t.Error("Run changed the Building")
	}
	rm, ok := out.File("minimal_rm.es")
	if !ok {
		t.Fatalf("no minimal_rm.es: %v", out.Names())
	}
	// 室温(Room_Tr)は時刻ごとに変わり、外気より高い範囲に収まる
	lines := strings.Split(string(rm), "\n")
	var trs []float64
	for i, l := range lines {
		if strings.HasPrefix(l, "01 ") && i+1 < len(lines) {
			var tr float64
			if _, err := fmt.Sscan(lines[i+1], &tr); err == nil {
				trs = append(trs, tr)
			}
		}
	}
	if len(trs) != 7*24 {
		t.Fatalf("hourly room temperatures = %d, want %d", len(trs), 7*24)
	}
	minT, maxT := trs[0], trs[0]
	for _, v := range trs {
		minT, maxT = min(minT, v), max(maxT, v)
	}
	if maxT-minT < 1 || minT < -10 || maxT > 40 {
		t.Errorf("room temperature range %.2f..%.2f looks wrong", minT, maxT)
	}
	for _, name := range out.Names() {
		if strings.HasSuffix(name, ".ewk") {
			t.Errorf("Run wrote work file %s", name)
		}
	}
}

// buildingCaseRun は比較テストのケース rel をテキストのまま EntryContext で計算した結果と、
// ParseBuilding → JSON → Building → Run で計算した結果を返す。
func buildingCaseRun(t *testing.T, rel string) (text, run ctxResult) {
	t.Helper()
	src := filepath.Join(buildingCaseRoot, filepath.FromSlash(rel))
	dir, base := filepath.Dir(src), filepath.Base(src)
	inFS := os.DirFS(dir)
	cat := fuzzCatalog(t)

	var so bytes.Buffer
	a := NewMemOutput()
	err := EntryContext(context.Background(), base, ".", EntryOptions{InputFS: inFS, CatalogFS: cat, Output: a, Stdout: &so})
	text = ctxResult{files: a.Files(), stdout: so.String()}
	if err != nil {
		text.err = err.Error()
	}

	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseBuilding(bytes.NewReader(data), EntryOptions{CatalogFS: cat, Name: base})
	if err != nil {
		t.Fatalf("%s: ParseBuilding: %v", rel, err)
	}
	js, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	b2 := NewBuilding()
	if err := json.Unmarshal(js, b2); err != nil {
		t.Fatal(err)
	}
	so.Reset()
	o := NewMemOutput()
	err = Run(context.Background(), b2, EntryOptions{InputFS: inFS, CatalogFS: cat, Output: o, Name: base, Stdout: &so})
	run = ctxResult{files: o.Files(), stdout: so.String()}
	if err != nil {
		run.err = err.Error()
	}
	return text, run
}

// TestRun_MatchesEntry: テキスト → EntryContext と、テキスト → ParseBuilding → JSON → Building → Run の
// 出力ファイル(.es・.log・日影の .gchi 等。両方とも .ewk は書かない)とエラーがすべて一致する。
// 既定は代表ケース、EESLISM_BUILDING_ALL=1 で比較テストの全入力。
func TestRun_MatchesEntry(t *testing.T) {
	cases := buildingRepresentativeCases
	if os.Getenv("EESLISM_BUILDING_ALL") != "" {
		cases = buildingAllCases(t)
	}
	for _, rel := range cases {
		t.Run(rel, func(t *testing.T) {
			text, run := buildingCaseRun(t, rel)
			if text.err != run.err {
				t.Fatalf("error: text=%q run=%q\n%s", text.err, run.err, run.stdout)
			}
			if len(text.files) != len(run.files) {
				t.Errorf("files: text=%d run=%d", len(text.files), len(run.files))
			}
			for name, d := range text.files {
				if e, ok := run.files[name]; !ok {
					t.Errorf("Run did not write %s", name)
				} else if !bytes.Equal(d, e) {
					t.Errorf("%s differs", name)
				}
			}
		})
	}
}

// TestRun_Errors: Validate の問題・入力の不備では計算せずに error を返し、何も書かない。
func TestRun_Errors(t *testing.T) {
	cat := fuzzCatalog(t)
	ctx := context.Background()

	bad := minimalBuilding()
	for r := range bad.Rooms.All() {
		r.Surfaces[1].Windows = nil // 窓の部位に窓が無い
	}
	out := NewMemOutput()
	err := Run(ctx, bad, EntryOptions{CatalogFS: cat, Output: out})
	var ves ValidationErrors
	if !errors.As(err, &ves) || len(ves) == 0 {
		t.Fatalf("invalid Building: err = %v, want ValidationErrors", err)
	}
	if len(out.Names()) != 0 {
		t.Errorf("invalid Building wrote %v", out.Names())
	}

	if err := Run(ctx, minimalBuilding(), EntryOptions{CatalogFS: cat}); !errors.Is(err, errRunOutputRequired) {
		t.Errorf("no Output: err = %v", err)
	}
	if err := Run(ctx, nil, EntryOptions{Output: out}); !errors.Is(err, errNilBuilding) {
		t.Errorf("nil Building: err = %v", err)
	}
	//lint:ignore SA1012 nil ctx のエラーを確かめる
	if err := Run(nil, minimalBuilding(), EntryOptions{Output: out}); !errors.Is(err, errNilContext) { //nolint:staticcheck
		t.Errorf("nil ctx: err = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	err = Run(canceled, minimalBuilding(), EntryOptions{CatalogFS: cat, Output: out})
	if ie := assertInterrupted(t, err, context.Canceled); ie.Func != "Run" {
		t.Errorf("Func = %q, want Run", ie.Func)
	}
	if len(out.Names()) != 0 {
		t.Errorf("canceled Run wrote %v", out.Names())
	}

	// 気象データが無い: C版と同じ *ExitError(テキスト経路と同じ)
	nowd := minimalBuilding()
	nowd.Run.Files.Weather = "no_such_weather.has"
	var so bytes.Buffer
	err = Run(ctx, nowd, EntryOptions{CatalogFS: cat, Output: NewMemOutput(), Stdout: &so})
	var ee *ExitError
	if !errors.As(err, &ee) {
		t.Errorf("missing weather: err = %v, want *ExitError", err)
	}

	// カタログが無い(dayweek.efl): EXIT_DAYWEK
	err = Run(ctx, minimalBuilding(), EntryOptions{CatalogFS: mapFSOf(map[string][]byte{}), Output: NewMemOutput()})
	if !errors.As(err, &ee) || ee.Code != EXIT_DAYWEK {
		t.Errorf("missing catalog: err = %v, want *ExitError(EXIT_DAYWEK)", err)
	}
}

// buildingAnnual は年間計算のケースを ParseBuilding した Building。
func buildingAnnual(t *testing.T) *Building {
	t.Helper()
	b, err := ParseBuilding(strings.NewReader(ctxAnnualInput(t)), EntryOptions{CatalogFS: fuzzCatalog(t), Name: "annual.txt"})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestRun_ContextDeadline: Building 経路の Run も ctx の期限で計算を止め、期限からすぐ返る。
// 残る出力は EntryContext と同じ規則(.es は残らない)。
func TestRun_ContextDeadline(t *testing.T) {
	b := buildingAnnual(t)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	out := NewMemOutput()
	start := time.Now()
	err := Run(ctx, b, EntryOptions{CatalogFS: fuzzCatalog(t), Output: out, Name: "annual.txt"})
	elapsed := time.Since(start)
	assertInterrupted(t, err, context.DeadlineExceeded)
	if elapsed > 300*time.Millisecond+100*time.Millisecond {
		t.Errorf("Run returned %v after start (deadline 300ms)", elapsed)
	}
	for _, name := range out.Names() {
		if strings.HasSuffix(name, ".es") && !strings.HasSuffix(name, "_bdh.es") {
			t.Errorf("interrupted Run left %s", name)
		}
	}
}

// TestRun_NoLeak: Building 経路で中断・入力エラー・正常終了を繰り返しても FD とゴルーチンが増えない。
func TestRun_NoLeak(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("open FD の数え上げに /proc/self/fd を使うため linux 限定")
	}
	annual := buildingAnnual(t)
	cat := fuzzCatalog(t)
	diskCat := os.DirFS(fuzzEflPath(t)) // 気象データを OS のファイルとして開く経路
	once := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		assertInterrupted(t, Run(ctx, annual, EntryOptions{CatalogFS: diskCat, Output: NewMemOutput()}), context.DeadlineExceeded)
		nowd := minimalBuilding()
		nowd.Run.Files.Weather = "no_such_weather.has"
		if err := Run(context.Background(), nowd, EntryOptions{CatalogFS: cat, Output: NewMemOutput()}); !errors.As(err, new(*ExitError)) {
			t.Fatalf("missing weather: %v", err)
		}
		if err := Run(context.Background(), minimalBuilding(), EntryOptions{CatalogFS: diskCat, Output: NewMemOutput()}); err != nil {
			t.Fatal(err)
		}
	}
	once()
	runtime.GC()
	baseFD := countOpenFDs(t)
	baseG := runtime.NumGoroutine()
	for i := 0; i < 3; i++ {
		once()
	}
	if after := countOpenFDs(t); after > baseFD {
		t.Errorf("open FD %d → %d", baseFD, after)
	}
	var g int
	for i := 0; i < 50; i++ {
		if g = runtime.NumGoroutine(); g <= baseG {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if g > baseG {
		t.Errorf("goroutines %d → %d", baseG, g)
	}
}

// TestRun_Concurrent: 同じ Building・別の Building の Run を並行に(年間計算の途中取り消しと混ぜて)
// 実行しても、各結果が単独実行と一致する(-race で確かめる)。
func TestRun_Concurrent(t *testing.T) {
	cat := fuzzCatalog(t)
	rels := buildingRepresentativeCases[:4]
	type job struct {
		name string
		b    *Building
		fsys fs.FS
	}
	jobs := []job{{name: "minimal.txt", b: minimalBuilding()}}
	for _, rel := range rels {
		src := filepath.Join(buildingCaseRoot, filepath.FromSlash(rel))
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		b, err := ParseBuilding(bytes.NewReader(data), EntryOptions{CatalogFS: cat, Name: filepath.Base(src)})
		if err != nil {
			t.Fatal(err)
		}
		jobs = append(jobs, job{name: filepath.Base(src), b: b, fsys: os.DirFS(filepath.Dir(src))})
	}
	run := func(j job) map[string][]byte {
		out := NewMemOutput()
		if err := Run(context.Background(), j.b, EntryOptions{CatalogFS: cat, InputFS: j.fsys, Output: out, Name: j.name}); err != nil {
			t.Errorf("%s: %v", j.name, err)
		}
		return out.Files()
	}
	want := make([]map[string][]byte, len(jobs))
	for i, j := range jobs {
		want[i] = run(j)
	}
	annual := buildingAnnual(t)
	var wg sync.WaitGroup
	got := make([]map[string][]byte, 2*len(jobs))
	for i := range got {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i] = run(jobs[i%len(jobs)])
		}(i)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(200*time.Millisecond, cancel)
		err := Run(ctx, annual, EntryOptions{CatalogFS: cat, Output: NewMemOutput()})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("annual: err = %v, want canceled", err)
		}
	}()
	wg.Wait()
	for i, g := range got {
		w := want[i%len(jobs)]
		if len(g) != len(w) {
			t.Errorf("%s: %d files, want %d", jobs[i%len(jobs)].name, len(g), len(w))
		}
		for name, d := range w {
			if !bytes.Equal(d, g[name]) {
				t.Errorf("%s: %s differs from the single run", jobs[i%len(jobs)].name, name)
			}
		}
	}
}

// TestParseBuilding_Errors: 解析で止まる壊れた入力(ファジングの回帰ケース)では、ParseBuilding が
// *ParseError(C版と同じ文言・終了コード)を返し、panic も os.Exit もしない。CLI(EntryContext)が
// 同じ入力で出すメッセージと一致する。
func TestParseBuilding_Errors(t *testing.T) {
	cat := fuzzCatalog(t)
	nParse, nLift, nOK := 0, 0, 0
	for _, cs := range [][]fuzzRegressCase{fuzzRegressCasesCore, fuzzRegressCasesA, fuzzRegressCasesB, fuzzRegressCasesC} {
		for _, tc := range cs {
			input := fuzzRegressInput(t, tc)
			var stdout bytes.Buffer
			b, err := ParseBuilding(strings.NewReader(input), EntryOptions{CatalogFS: cat, Name: "fuzz.txt", Stdout: &stdout})
			var pe *ParseError
			var le *LiftError
			switch {
			case errors.As(err, &pe):
				nParse++
				var ee *ExitError
				if !errors.As(err, &ee) || ee.Code != tc.wantCode {
					t.Errorf("%s: ParseError.Err = %v, want *ExitError(%d)", tc.name, pe.Err, tc.wantCode)
				}
				if !strings.Contains(pe.Msg, tc.wantOut) && !strings.Contains(stdout.String(), tc.wantOut) {
					t.Errorf("%s: ParseError %q does not contain %q", tc.name, pe.Msg, tc.wantOut)
				}
				// CLI と同じ標準出力
				var cli strings.Builder
				fuzzEntryMem(input, cat, EntryOptions{Stdout: &cli})
				if cli.String() != stdout.String() {
					t.Errorf("%s: stdout differs from CLI\n--- ParseBuilding ---\n%s\n--- CLI ---\n%s", tc.name, stdout.String(), cli.String())
				}
				last := pe.Msg[strings.LastIndex(strings.TrimSuffix(pe.Msg, "\n"), "\n")+1:]
				if !strings.Contains(cli.String(), last) {
					t.Errorf("%s: CLI output does not contain %q", tc.name, last)
				}
				if b != nil {
					t.Errorf("%s: Building returned with error", tc.name)
				}
			case errors.As(err, &le):
				nLift++
			case err == nil:
				nOK++
			default:
				t.Errorf("%s: unexpected error %T %v", tc.name, err, err)
			}
		}
	}
	t.Logf("ParseError %d, LiftError %d, parsed %d", nParse, nLift, nOK)
	if nParse == 0 {
		t.Error("no ParseError")
	}
}

// TestParseBuilding_NilReader と PanicError: nil の Reader はエラー。
func TestParseBuilding_NilReader(t *testing.T) {
	if _, err := ParseBuilding(nil, EntryOptions{}); err == nil {
		t.Error("nil reader: no error")
	}
}

// TestEntry_ViaBuildingMatchesDirect: CLI の経路(parse → viaBuilding → build)の出力・標準出力・
// エラーが、Building を経由しない経路(directDoc)と一致する。比較テストの入力(既定は代表ケース、
// EESLISM_BUILDING_ALL=1 で全件)と、ファジングのシード・回帰ケースの全件で確かめる。
// あわせて、lower した文書が実際に使われた件数を記録する。
func TestEntry_ViaBuildingMatchesDirect(t *testing.T) {
	cat := fuzzCatalog(t)
	type input struct {
		name string
		fsys fs.FS
		file string
	}
	var inputs []input
	cases := buildingRepresentativeCases
	if os.Getenv("EESLISM_BUILDING_ALL") != "" {
		cases = buildingAllCases(t)
	}
	for _, rel := range cases {
		src := filepath.Join(buildingCaseRoot, filepath.FromSlash(rel))
		inputs = append(inputs, input{rel, os.DirFS(filepath.Dir(src)), filepath.Base(src)})
	}
	ents, _ := os.ReadDir(fuzzSeedDir)
	for _, e := range ents {
		data, _ := os.ReadFile(filepath.Join(fuzzSeedDir, e.Name()))
		inputs = append(inputs, input{"seed/" + e.Name(), mapFSOf(map[string][]byte{"fuzz.txt": data}), "fuzz.txt"})
	}
	for _, cs := range [][]fuzzRegressCase{fuzzRegressCasesCore, fuzzRegressCasesA, fuzzRegressCasesB, fuzzRegressCasesC} {
		for _, tc := range cs {
			inputs = append(inputs, input{"regress/" + tc.name, mapFSOf(map[string][]byte{"fuzz.txt": []byte(fuzzRegressInput(t, tc))}), "fuzz.txt"})
		}
	}
	run := func(in input, direct bool) ctxResult {
		var so bytes.Buffer
		out := NewMemOutput()
		err := EntryContext(context.Background(), in.file, ".", EntryOptions{InputFS: in.fsys, CatalogFS: cat, Output: out,
			Stdout: &so, Stderr: &so, WriteWorkFiles: true, directDoc: direct})
		r := ctxResult{files: out.Files(), stdout: so.String()}
		if err != nil {
			r.err = fmt.Sprint(err)
			if pe, ok := err.(*PanicError); ok {
				r.err = fmt.Sprint("panic: ", pe.Value)
			}
		}
		return r
	}
	lowered := 0
	for _, in := range inputs {
		want, got := run(in, true), run(in, false)
		if want.err != got.err {
			t.Errorf("%s: err direct=%q via=%q", in.name, want.err, got.err)
		}
		if want.stdout != got.stdout {
			t.Errorf("%s: stdout differs", in.name)
		}
		if len(want.files) != len(got.files) {
			t.Errorf("%s: %d files, want %d", in.name, len(got.files), len(want.files))
		}
		for name, d := range want.files {
			if !bytes.Equal(d, got.files[name]) {
				t.Errorf("%s: %s differs", in.name, name)
			}
		}
		// lower した文書が使われたか(入力エラーで parse が止まるものは数えない)
		var doc *InputDocument
		EntryContext(context.Background(), in.file, ".", EntryOptions{InputFS: in.fsys, CatalogFS: cat, Output: NewMemOutput(),
			docHook: func(d *InputDocument) *InputDocument { doc = d; panic(errStopAfterParse) }})
		if doc != nil && viaBuilding(doc) != doc {
			lowered++
		}
	}
	t.Logf("%d inputs, lowered document used for %d", len(inputs), lowered)
}
