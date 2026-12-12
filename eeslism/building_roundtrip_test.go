package eeslism

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// Building 経路(テキスト → InputDocument → lift → Building → lower → InputDocument →
// buildModel → 計算)が今の経路(テキスト → InputDocument → buildModel → 計算)と
// 同じ結果になることを、比較テストの全入力(tests/comparison/testdata 配下の .txt)で確かめる。
//
//	go test ./eeslism -run TestBuilding_                      # 文書の往復は全件、計算は代表ケース
//	EESLISM_BUILDING_ALL=1 go test ./eeslism -run TestBuilding_RoundTripOutputs  # 計算も全件

const buildingCaseRoot = "../tests/comparison/testdata"

// buildingRepresentativeCases は計算まで比べる代表ケース(外皮の全セクション・Raw の
// 機器/系統/制御/日影/VCFILE・ラベルの引き継ぎ・PCM・スケジュールを網羅するように選ぶ)。
var buildingRepresentativeCases = []string{
	"L1_basic/simple_room_full/simple_room_full_test.txt",
	"L1_basic/simple_room_window_switch/simple_room_window_switch_test.txt",
	"L1_basic/simple_room_vent_scheduled/simple_room_vent_scheduled_test.txt",
	"L2_equipment/sunbrk/sunbrk_test.txt",
	"L2_equipment/comfort/comfort_test.txt",
	"L2_equipment/boiler_heating/vcfile_qo_test.txt",
	"L2_equipment/coordnt_sblk/coordnt_sblk_test.txt",
	"L2_equipment/tree_shadow_seasonal/tree_shadow_seasonal_test.txt",
	"L2_equipment/polygon/polygon_test.txt",
	"L2_equipment/air_collector/air_collector_test.txt",
	"L2_equipment/stheat/stheat_pcm_test.txt",
	"L3_system/pcm_wall/pcm_wall_test.txt",
}

// buildingAllCases は比較テストの全入力(c_output/go_output 以外の .txt)を返す。
func buildingAllCases(t *testing.T) []string {
	t.Helper()
	var cases []string
	err := filepath.WalkDir(buildingCaseRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "c_output" || d.Name() == "go_output") {
			return filepath.SkipDir
		}
		// pcm_spc_table.txt は入力ではなく PCM の物性値テーブル(comparison_baseline_guard_test.go 参照)
		if !d.IsDir() && strings.HasSuffix(p, ".txt") && d.Name() != "pcm_spc_table.txt" {
			rel, _ := filepath.Rel(buildingCaseRoot, p)
			cases = append(cases, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(cases)
	if len(cases) == 0 {
		t.Fatal("no comparison inputs")
	}
	return cases
}

// copyCaseDir は入力ファイルのディレクトリ直下の通常ファイル(入力・PCM テーブル等)を
// 一時ディレクトリにコピーし、コピーした入力ファイルのパスを返す。
func copyCaseDir(t *testing.T, rel string) string {
	t.Helper()
	src := filepath.Join(buildingCaseRoot, filepath.FromSlash(rel))
	dir := t.TempDir()
	ents, err := os.ReadDir(filepath.Dir(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if !e.Type().IsRegular() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(filepath.Dir(src), e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, filepath.Base(src))
}

var errStopAfterParse = errors.New("stop after parse")

// parseCaseDocument はケースの入力をパースした InputDocument を返す
// (Entry を docHook で parseInputDocument の直後に止める)。
func parseCaseDocument(t *testing.T, rel string) *InputDocument {
	t.Helper()
	in := copyCaseDir(t, rel)
	var doc *InputDocument
	err := EntryWithOptions(in, fuzzEflPath(t), EntryOptions{docHook: func(d *InputDocument) *InputDocument {
		doc = d
		panic(errStopAfterParse)
	}})
	var pe *PanicError
	if !errors.As(err, &pe) || pe.Value != errStopAfterParse {
		t.Fatalf("parse %s: %v", rel, err)
	}
	return doc
}

// docCmpOpts は InputDocument の比較オプション(非公開フィールドも比べ、nil と空を同一視する)。
var docCmpOpts = cmp.Options{
	cmp.Exporter(func(reflect.Type) bool { return true }),
	cmpopts.EquateEmpty(),
}

// liftLower は lift → lower。
func liftLower(t testing.TB, doc *InputDocument) *InputDocument {
	t.Helper()
	b, err := liftInputDocument(doc)
	if err != nil {
		t.Fatalf("lift: %v", err)
	}
	out, err := b.lowerInputDocument()
	if err != nil {
		t.Fatalf("lower: %v", err)
	}
	return out
}

// liftJSONLower は lift → JSON → Building → lower。
func liftJSONLower(t testing.TB, doc *InputDocument) *InputDocument {
	t.Helper()
	b, err := liftInputDocument(doc)
	if err != nil {
		t.Fatalf("lift: %v", err)
	}
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	b2 := new(Building)
	if err := json.Unmarshal(data, b2); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	out, err := b2.lowerInputDocument()
	if err != nil {
		t.Fatalf("lower: %v", err)
	}
	return out
}

// sectionDiffs は2つの InputDocument で内容の違うセクションの名前を返す(報告用)。
func sectionDiffs(a, b *InputDocument) []string {
	var out []string
	if !cmp.Equal(a.Schtb, b.Schtb, docCmpOpts) {
		out = append(out, "SCHTB")
	}
	if !cmp.Equal(a.Schnm, b.Schnm, docCmpOpts) {
		out = append(out, "SCHNM")
	}
	if !cmp.Equal(a.Week, b.Week, docCmpOpts) {
		out = append(out, "WEEK")
	}
	names := func(d *InputDocument) []string {
		var n []string
		for _, s := range d.Sections {
			n = append(n, s.Name)
		}
		return n
	}
	if !cmp.Equal(names(a), names(b)) {
		out = append(out, fmt.Sprintf("order %v -> %v", names(a), names(b)))
		return out
	}
	for i := range a.Sections {
		if !cmp.Equal(a.Sections[i], b.Sections[i], docCmpOpts) {
			out = append(out, a.Sections[i].Name)
		}
	}
	return out
}

// TestBuilding_LiftLowerDocumentAllCases は全入力について
//   - lift が成功する
//   - lower(lift(doc)) が lift→lower の不動点(もう一度 lift→lower しても変わらない)
//   - JSON を経由しても同じ InputDocument になる
//   - Validate が問題を報告しない(比較テストの入力はすべて正しい入力)
//
// を確かめ、元の doc と違うセクションを記録する(等価であることは計算の比較で確かめる)。
func TestBuilding_LiftLowerDocumentAllCases(t *testing.T) {
	cases := buildingAllCases(t)
	identical := 0
	diffCount := map[string]int{}
	for _, rel := range cases {
		doc := parseCaseDocument(t, rel)
		b, err := liftInputDocument(doc)
		if err != nil {
			t.Errorf("%s: lift: %v", rel, err)
			continue
		}
		if err := b.Validate(); err != nil {
			t.Errorf("%s: Validate:\n%v", rel, err)
		}
		d1 := liftLower(t, doc)
		d2 := liftLower(t, d1)
		if diff := cmp.Diff(d1, d2, docCmpOpts); diff != "" {
			t.Errorf("%s: lift→lower is not a fixpoint (-1 +2):\n%s", rel, diff)
		}
		if diff := cmp.Diff(d1, liftJSONLower(t, doc), docCmpOpts); diff != "" {
			t.Errorf("%s: JSON round trip differs (-direct +json):\n%s", rel, diff)
		}
		ds := sectionDiffs(doc, d1)
		if len(ds) == 0 {
			identical++
		}
		for _, d := range ds {
			diffCount[d]++
		}
		if testing.Verbose() && len(ds) > 0 {
			t.Logf("%s: lower(lift(doc)) differs from doc in %v", rel, ds)
		}
	}
	t.Logf("%d cases: %d identical InputDocument after lift→lower, differing sections: %v", len(cases), identical, diffCount)
}

// runCaseOutputs は入力を新しい一時ディレクトリで計算し、出力ファイル・標準出力・エラーを返す。
type caseOutputs struct {
	files  map[string][]byte
	stdout string
	err    string
}

func runCaseOutputs(t *testing.T, rel string, hook func(*InputDocument) *InputDocument) caseOutputs {
	t.Helper()
	return runCaseFile(t, copyCaseDir(t, rel), hook)
}

// runCaseFile は入力ファイル in を計算する(出力は in と同じディレクトリに書かれる)。
func runCaseFile(t *testing.T, in string, hook func(*InputDocument) *InputDocument) caseOutputs {
	t.Helper()
	dir := filepath.Dir(in)
	var out bytes.Buffer
	err := EntryWithOptions(in, fuzzEflPath(t), EntryOptions{Stdout: &out, Stderr: io.Discard, docHook: hook})
	// 出力には入力ファイルのパスが(.es のヘッダでは `/` を `\` にして)書かれるので置き換える
	norm := strings.NewReplacer(dir, "<DIR>", strings.ReplaceAll(dir, "/", "\\"), "<DIR>")
	res := caseOutputs{files: map[string][]byte{}, stdout: norm.Replace(out.String())}
	if err != nil {
		res.err = norm.Replace(err.Error())
	}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		data, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		res.files[e.Name()] = []byte(norm.Replace(string(data)))
	}
	return res
}

func compareCaseOutputs(t *testing.T, label string, want, got caseOutputs) {
	t.Helper()
	if want.err != got.err {
		t.Errorf("%s: error = %q, want %q", label, got.err, want.err)
	}
	if want.stdout != got.stdout {
		t.Errorf("%s: stdout differs:\n%s", label, cmp.Diff(want.stdout, got.stdout))
	}
	for name, w := range want.files {
		g, ok := got.files[name]
		if !ok {
			t.Errorf("%s: missing output file %s", label, name)
			continue
		}
		if !bytes.Equal(w, g) {
			wl, gl := strings.Split(string(w), "\n"), strings.Split(string(g), "\n")
			line := ""
			for i := 0; i < len(wl) && i < len(gl); i++ {
				if wl[i] != gl[i] {
					line = fmt.Sprintf("line %d:\n  want %q\n  got  %q", i+1, wl[i], gl[i])
					break
				}
			}
			t.Errorf("%s: output file %s differs %s", label, name, line)
		}
	}
	for name := range got.files {
		if _, ok := want.files[name]; !ok {
			t.Errorf("%s: extra output file %s", label, name)
		}
	}
}

// TestBuilding_RoundTripOutputs は Building 経路(lift→lower、lift→JSON→lower)で計算した
// 出力(.es 等の全ファイル・標準出力・エラー)が今の経路とバイト一致することを確かめる。
func TestBuilding_RoundTripOutputs(t *testing.T) {
	cases := buildingRepresentativeCases
	if os.Getenv("EESLISM_BUILDING_ALL") != "" {
		cases = buildingAllCases(t)
	} else if testing.Short() {
		cases = cases[:2]
	}
	for _, rel := range cases {
		t.Run(rel, func(t *testing.T) {
			t.Parallel()
			want := runCaseOutputs(t, rel, nil)
			got := runCaseOutputs(t, rel, func(d *InputDocument) *InputDocument { return liftLower(t, d) })
			compareCaseOutputs(t, "lift→lower", want, got)
			gotJSON := runCaseOutputs(t, rel, func(d *InputDocument) *InputDocument { return liftJSONLower(t, d) })
			compareCaseOutputs(t, "lift→JSON→lower", want, gotJSON)
			gotDef := runCaseOutputs(t, rel, func(d *InputDocument) *InputDocument {
				b, err := liftInputDocument(d)
				if err != nil {
					t.Fatalf("lift: %v", err)
				}
				out, err := b.EffectiveDefaults().lowerInputDocument()
				if err != nil {
					t.Fatalf("lower: %v", err)
				}
				return out
			})
			compareCaseOutputs(t, "EffectiveDefaults", want, gotDef)
		})
	}
}
