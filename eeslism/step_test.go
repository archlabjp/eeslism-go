package eeslism

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// EntryOptions.OnStep(step.go)のテスト。doc/library_api_design.md「計算結果の取り出し」参照。

// stepRun は比較テストのケース(tests/comparison/testdata 以下の dir/file)を MemOutput で計算する。
func stepRun(t testing.TB, dir, file string, onStep func(*Step) error) (*MemOutput, error) {
	t.Helper()
	in := mapFSOf(stepInputs(t, dir, file))
	out := NewMemOutput()
	eflAbs, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatal(err)
	}
	err = EntryWithOptions(file, ".", EntryOptions{
		InputFS: in, CatalogFS: os.DirFS(eflAbs), Output: out, OnStep: onStep,
	})
	return out, err
}

// stepInputs はケースディレクトリ直下の入力(.txt・.dat)を読む。
func stepInputs(t testing.TB, dir, file string) map[string][]byte {
	t.Helper()
	d := filepath.Join(fileioTestdata, dir)
	ents, err := os.ReadDir(d)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, e := range ents {
		if ext := filepath.Ext(e.Name()); !e.Type().IsRegular() || (ext != ".txt" && ext != ".dat") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(d, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = b
	}
	if _, ok := files[file]; !ok {
		t.Fatalf("%s/%s がありません", dir, file)
	}
	return files
}

// stepRecord は1ステップ分の記録(全名前の Text)。
type stepRecord struct {
	mon, day      int
	time          float64
	warmup, print bool
	text          []string // 名前(stepRecorder の names)の順
}

// stepRecorder は全ステップの全名前を記録するコールバックを返す。
func stepRecorder(recs *[]stepRecord, names *[]string) func(*Step) error {
	return func(s *Step) error {
		if *names == nil {
			*names = s.Names()
		}
		r := stepRecord{mon: s.Month, day: s.Day, time: s.Time, warmup: s.Warmup, print: s.Printed,
			text: make([]string, len(*names))}
		for i, n := range *names {
			v, ok := s.Text(n)
			if !ok {
				return fmt.Errorf("Text(%q) が値を返さない", n)
			}
			r.text[i] = v
		}
		*recs = append(*recs, r)
		return nil
	}
}

// stepCaseFiles は比較テストのケースの入力(*_test.txt)。年間計算は -short では除く。
func stepCaseFiles(t *testing.T) [][2]string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(fileioTestdata, "*", "*", "*_test.txt"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("ケースが見つかりません: %v", err)
	}
	var cases [][2]string
	for _, p := range paths {
		dir, _ := filepath.Rel(fileioTestdata, filepath.Dir(p))
		if testing.Short() && strings.HasPrefix(dir, "L4_annual") {
			continue
		}
		cases = append(cases, [2]string{filepath.ToSlash(dir), filepath.Base(p)})
	}
	return cases
}

// TestOnStep_MatchesHourlyES は、OnStep の値が同じ実行の時刻別 .es(_rm.es・_sc.es・_wd.es)に
// 書かれた値と文字列として一致し、名前の一覧が .es の欄と一致することを、比較テストの全ケースで確かめる。
func TestOnStep_MatchesHourlyES(t *testing.T) {
	checked, cells, noHourly := 0, 0, 0
	for _, c := range stepCaseFiles(t) {
		dir, file := c[0], c[1]
		t.Run(dir+"/"+file, func(t *testing.T) {
			var recs []stepRecord
			var names []string
			out, err := stepRun(t, dir, file, stepRecorder(&recs, &names))
			if err != nil {
				var ee *ExitError
				if errors.As(err, &ee) {
					t.Skipf("入力エラーのケース: %v", err)
				}
				t.Fatal(err)
			}
			stem := strings.TrimSuffix(file, ".txt")
			// 出力名(GDAT の out=)が入力名と違うケースは .es の名前から探す
			var printed []stepRecord
			for _, r := range recs {
				if r.print {
					printed = append(printed, r)
				}
				if r.print && r.warmup {
					t.Fatalf("%02d/%02d %5.2f: Warmup かつ Printed", r.mon, r.day, r.time)
				}
			}
			nameIdx := make(map[string]int, len(names))
			for i, n := range names {
				nameIdx[n] = i
			}
			seen := map[string]bool{}
			caseCells := 0
			for _, kind := range []string{"_rm.es", "_sc.es", "_wd.es"} {
				name := stem + kind
				if _, ok := out.File(name); !ok {
					name = stepFindOutput(out, kind)
				}
				if name == "" {
					continue
				}
				tb, err := out.Table(name)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if tb.Len() != len(printed) {
					t.Fatalf("%s: レコード %d、Printed のステップ %d", name, tb.Len(), len(printed))
				}
				for k, tm := range tb.Times() {
					r := printed[k]
					if tm.Month != r.mon || tm.Day != r.day || tm.Time != r.time {
						t.Fatalf("%s: %d 番目の時刻 %+v、ステップ %02d/%02d %5.2f", name, k, tm, r.mon, r.day, r.time)
					}
				}
				for i, n := range tb.Names() {
					if seen[n] {
						continue // 同じ名前の2つ目以降(Step は最初のものだけ)
					}
					seen[n] = true
					col := tb.StringsAt(i)
					ni, ok := nameIdx[n]
					if !ok {
						t.Fatalf("%s の欄 %q が Step.Names にない", name, n)
					}
					for k, r := range printed {
						if got := r.text[ni]; got != col[k] {
							t.Fatalf("%s %q %02d/%02d %5.2f: Step %q、.es %q", name, n, r.mon, r.day, r.time, got, col[k])
						}
						caseCells++
					}
				}
			}
			for _, n := range names {
				if !seen[n] {
					t.Errorf("Step の名前 %q が .es にない", n)
				}
			}
			if caseCells == 0 {
				noHourly++
				t.Logf("時刻別の値なし(Printed %d ステップ、名前 %d)", len(printed), len(names))
			}
			cells += caseCells
			checked++
		})
	}
	t.Logf("%d ケース・%d 値を確認(時刻別の値が無いケース %d)", checked, cells, noHourly)
	if cells == 0 {
		t.Fatal("値を1つも比べていない")
	}
}

// stepFindOutput は種類 kind(例: "_rm.es")の出力ファイルの名前を返す(無ければ "")。
func stepFindOutput(out *MemOutput, kind string) string {
	var found []string
	for _, n := range out.Names() {
		if strings.HasSuffix(n, kind) {
			found = append(found, n)
		}
	}
	sort.Strings(found)
	if len(found) == 1 {
		return found[0]
	}
	return ""
}

// TestOnStep_Steps は呼び出しの回数・助走計算・時刻の欄を確かめる。
func TestOnStep_Steps(t *testing.T) {
	// RUN (7/15) 7/20-7/22: 7/15〜7/19 が助走計算、本計算 3 日(1時間刻み)
	var recs []stepRecord
	var names []string
	_, err := stepRun(t, "L2_equipment/evpcooling", "evpcooling_test.txt", stepRecorder(&recs, &names))
	if err != nil {
		t.Fatal(err)
	}
	var warm, main int
	for _, r := range recs {
		if r.warmup {
			warm++
		} else {
			main++
		}
	}
	if warm != 5*24 || main != 3*24 {
		t.Fatalf("助走 %d・本計算 %d ステップ、want %d・%d", warm, main, 5*24, 3*24)
	}
	first, last := recs[0], recs[len(recs)-1]
	if first.mon != 7 || first.day != 15 || first.time != 1 || last.mon != 7 || last.day != 22 || last.time != 24 {
		t.Fatalf("最初 %+v 最後 %+v", first, last)
	}
	for _, want := range []string{"Wd_T", "Wd_RH"} {
		found := false
		for _, n := range names {
			found = found || n == want
		}
		if !found {
			t.Errorf("名前 %q がない(%v)", want, names)
		}
	}
}

// TestOnStep_StepFields は Step の時刻の欄・Value・保持した Step を確かめる。
func TestOnStep_StepFields(t *testing.T) {
	var kept *Step
	n := 0
	_, err := stepRun(t, "L2_equipment/vav", "vav_test.txt", func(s *Step) error {
		n++
		if n == 30 {
			kept = s
			if s.Hour*100+s.Minute != int(math.Round(s.Time*100)) {
				t.Errorf("Hour %d Minute %d Time %v", s.Hour, s.Minute, s.Time)
			}
			if s.DayOfYear < 1 || s.DayOfYear > 365 {
				t.Errorf("DayOfYear %d", s.DayOfYear)
			}
			v, ok := s.Value("TestRoom_Tr")
			txt, _ := s.Text("TestRoom_Tr")
			if !ok || fmt.Sprintf("%.2f", v) != txt {
				t.Errorf("Value %v %v Text %q", v, ok, txt)
			}
			if _, ok := s.Value("NoSuchName"); ok {
				t.Error("無い名前で ok")
			}
			// 制御の欄は Text で読み、Value は NaN
			c, ok := s.Text("RoomAC_ca")
			v, ok2 := s.Value("RoomAC_ca")
			if !ok || !ok2 || (c != "F" && c != "-" && c != "O") || !math.IsNaN(v) {
				t.Errorf("RoomAC_ca: Text %q %v Value %v %v", c, ok, v, ok2)
			}
			// 名前の一覧は写し
			names := s.Names()
			names[0] = "changed"
			if s.Names()[0] == "changed" {
				t.Error("Names が内部のスライスを返している")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if kept == nil {
		t.Fatal("呼ばれていない")
	}
	if _, ok := kept.Value("TestRoom_Tr"); ok {
		t.Error("返った後に保持した Step から値が読める")
	}
	if kept.Names() != nil {
		t.Error("返った後に保持した Step から名前が読める")
	}
}

// TestOnStep_StopError はコールバックの error で計算が止まり、*StepError に包まれて返ることを確かめる。
func TestOnStep_StopError(t *testing.T) {
	stop := errors.New("室温が高すぎる")
	calls, after := 0, 0
	stopped := false
	var at [3]float64
	_, err := stepRun(t, "L2_equipment/vav", "vav_test.txt", func(s *Step) error {
		calls++
		if stopped {
			after++
		}
		if s.Printed {
			if tr, _ := s.Value("TestRoom_Tr"); tr > 33 {
				stopped = true
				at = [3]float64{float64(s.Month), float64(s.Day), s.Time}
				return stop
			}
		}
		return nil
	})
	if !errors.Is(err, stop) {
		t.Fatalf("err = %v, want errors.Is(err, stop)", err)
	}
	var se *StepError
	if !errors.As(err, &se) || float64(se.Month) != at[0] || float64(se.Day) != at[1] || se.Time != at[2] {
		t.Fatalf("StepError = %+v, 止めた時刻 %v", se, at)
	}
	if after != 0 {
		t.Fatalf("error を返した後に %d 回呼ばれた", after)
	}
	t.Logf("%v(%d 回呼ばれた)", err, calls)
}

// TestOnStep_Panic はコールバック内の panic が *PanicError になることを確かめる。
func TestOnStep_Panic(t *testing.T) {
	var m map[string]int
	_, err := stepRun(t, "L1_basic/simple_room_full", "simple_room_full_test.txt", func(s *Step) error {
		m["x"] = 1 // nil map への代入
		return nil
	})
	var pe *PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want *PanicError", err)
	}
}

// TestOnStep_DoesNotChangeOutputs は、全名前を毎ステップ読むコールバックを付けても出力が
// バイト単位で変わらないことを確かめる(OnStep は計算結果を変えない)。
func TestOnStep_DoesNotChangeOutputs(t *testing.T) {
	cases := [][2]string{
		{"L2_equipment/vav", "vav_test.txt"},
		{"L2_equipment/storage_tank", "storage_tank_test.txt"},
		{"L3_system/radiant_floor", "radiant_floor_test.txt"},
		{"L2_equipment/desiccant", "desiccant_test.txt"},
		{"L1_basic/simple_room_full", "simple_room_full_test.txt"},
	}
	for _, c := range cases {
		t.Run(c[0], func(t *testing.T) {
			base, err := stepRun(t, c[0], c[1], nil)
			if err != nil {
				t.Fatal(err)
			}
			readAll := func(s *Step) error {
				for _, n := range s.Names() {
					s.Value(n)
				}
				return nil
			}
			got, err := stepRun(t, c[0], c[1], readAll)
			if err != nil {
				t.Fatal(err)
			}
			bf, gf := base.Files(), got.Files()
			if len(bf) != len(gf) {
				t.Fatalf("ファイル数 %d → %d", len(bf), len(gf))
			}
			for n, b := range bf {
				if !bytes.Equal(b, gf[n]) {
					t.Errorf("%s が変わった", n)
				}
			}
		})
	}
}

// TestOnStep_Concurrent は OnStep 付きの実行を並行に走らせる(-race で共有状態がないことを確かめる)。
func TestOnStep_Concurrent(t *testing.T) {
	cases := [][2]string{
		{"L2_equipment/vav", "vav_test.txt"},
		{"L2_equipment/storage_tank", "storage_tank_test.txt"},
		{"L2_equipment/vav", "vav_test.txt"},
	}
	want := make([]map[string][]byte, len(cases))
	for i, c := range cases {
		out, err := stepRun(t, c[0], c[1], nil)
		if err != nil {
			t.Fatal(err)
		}
		want[i] = out.Files()
	}
	var wg sync.WaitGroup
	errs := make([]error, len(cases))
	outs := make([]*MemOutput, len(cases))
	sums := make([]float64, len(cases))
	for i, c := range cases {
		wg.Add(1)
		go func(i int, dir, file string) {
			defer wg.Done()
			outs[i], errs[i] = stepRun(t, dir, file, func(s *Step) error {
				for _, n := range s.Names() {
					if v, ok := s.Value(n); ok && !math.IsNaN(v) {
						sums[i] += v
					}
				}
				return nil
			})
		}(i, c[0], c[1])
	}
	wg.Wait()
	for i := range cases {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		for n, b := range want[i] {
			got, _ := outs[i].File(n)
			if !bytes.Equal(b, got) {
				t.Errorf("%s: %s が単独実行と違う", cases[i][0], n)
			}
		}
	}
	if sums[0] != sums[2] {
		t.Errorf("同じケースの値の合計が違う: %v %v", sums[0], sums[2])
	}
}

// TestOnStep_ViaRun は Building 経路(Run)でも OnStep が呼ばれ、error が返ることを確かめる。
func TestOnStep_ViaRun(t *testing.T) {
	files := stepInputs(t, "L2_equipment/vav", "vav_test.txt")
	eflAbs, _ := filepath.Abs("../Base")
	opts := EntryOptions{InputFS: mapFSOf(files), CatalogFS: os.DirFS(eflAbs), Name: "vav_test"}
	b, err := ParseBuilding(bytes.NewReader(files["vav_test.txt"]), opts)
	if err != nil {
		t.Fatal(err)
	}
	stop := errors.New("stop")
	n := 0
	opts.Output = NewMemOutput()
	opts.Stdout = io.Discard
	opts.OnStep = func(s *Step) error {
		n++
		if n == 10 {
			return stop
		}
		return nil
	}
	err = Run(context.Background(), b, opts)
	if !errors.Is(err, stop) || n != 10 {
		t.Fatalf("err = %v, n = %d", err, n)
	}
}

// 計算時間に対する OnStep の負荷(doc/library_api_design.md「計算結果の取り出し」に結果を記録)。
//
//	go test ./eeslism -run '^$' -bench BenchmarkOnStep -benchtime 5x
func benchmarkOnStep(b *testing.B, dir, file string, fn func(*Step) error) {
	in := mapFSOf(stepInputs(b, dir, file))
	eflAbs, _ := filepath.Abs("../Base")
	cat := os.DirFS(eflAbs)
	// コールバックの中で使った時間(値の印字・切り分けを含む)と呼び出し回数
	var inCb time.Duration
	steps := 0
	wrapped := fn
	if fn != nil {
		wrapped = func(s *Step) error {
			t0 := time.Now()
			err := fn(s)
			inCb += time.Since(t0)
			steps++
			return err
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := EntryWithOptions(file, ".", EntryOptions{
			InputFS: in, CatalogFS: cat, Output: NewMemOutput(), OnStep: wrapped,
		}); err != nil {
			b.Fatal(err)
		}
	}
	if steps > 0 {
		b.ReportMetric(float64(inCb.Nanoseconds())/float64(steps), "cb-ns/step")
		b.ReportMetric(float64(steps)/float64(b.N), "steps/op")
	}
}

var benchOnStepSink float64

func BenchmarkOnStep(b *testing.B) {
	fns := map[string]func(*Step) error{
		"nil":  nil,
		"noop": func(*Step) error { return nil },
		// 室温を1つ読む(室の組だけ印字)
		"one": func(s *Step) error {
			v, _ := s.Value("TestRoom_Tr")
			w, _ := s.Value("LD_Tr")
			benchOnStepSink += v + w
			return nil
		},
		// 全名前を読む(全組を印字)
		"all": func(s *Step) error {
			for _, n := range s.Names() {
				v, _ := s.Value(n)
				benchOnStepSink += v
			}
			return nil
		},
	}
	for _, c := range [][2]string{
		{"L2_equipment/vav", "vav_test.txt"},
		{"L4_annual/standard_house", "annual_test.txt"},
	} {
		for _, mode := range []string{"nil", "noop", "one", "all"} {
			b.Run(filepath.Base(c[0])+"/"+mode, func(b *testing.B) {
				benchmarkOnStep(b, c[0], c[1], fns[mode])
			})
		}
	}
}
