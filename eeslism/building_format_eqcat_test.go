package eeslism

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// Building の Compressors(reflist.efl)・PumpFanCurves(pumpfanlst.efl)の Format のテスト。
// これらは入力テキストに書く書式が無い(C 版もカタログの固定名ファイルを読むだけ)ので、
// Format はカタログと同じときだけ省いて書き、違えばエラー。カタログ側には FormatCompressors・
// FormatPumpFanCurves で書く(FormatOptions.EquipmentCatalogFiles)。

// catalogWith は fuzzCatalog の写しに files を上書きしたカタログを返す。
func catalogWith(t *testing.T, files map[string]string) fstest.MapFS {
	t.Helper()
	base, ok := fuzzCatalog(t).(fstest.MapFS)
	if !ok {
		t.Fatalf("fuzzCatalog is %T, want fstest.MapFS", fuzzCatalog(t))
	}
	cat := fstest.MapFS{}
	for k, v := range base {
		cat[k] = v
	}
	for k, v := range files {
		cat[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return cat
}

// runBuildingIn は Building を Run で計算する(入力の隣のファイルは dir から)。
func runBuildingIn(t *testing.T, b *Building, dir fs.FS, name string, catalog fs.FS) formatRunResult {
	t.Helper()
	out := NewMemOutput()
	err := Run(context.Background(), b, EntryOptions{InputFS: dir, CatalogFS: catalog, Output: out, Name: name})
	return formatRunResult{files: out.Files(), err: fmt.Sprint(err)}
}

func sameRunResults(a, b formatRunResult) bool {
	if a.err != b.err || len(a.files) != len(b.files) {
		return false
	}
	for n, d := range a.files {
		if !bytes.Equal(d, b.files[n]) {
			return false
		}
	}
	return true
}

// TestBuildingFormat_EquipmentCatalogEdited: Compressors・PumpFanCurves をプログラムで編集した Building は
// Format(既定)がエラーを返す。EquipmentCatalogFiles で書いたテキストと FormatCompressors・
// FormatPumpFanCurves で書いたカタログで、ParseBuilding が同じ Building に戻り、計算は Run と
// バイト一致し、編集前とは違う(編集が計算に効いている)。
func TestBuildingFormat_EquipmentCatalogEdited(t *testing.T) {
	cases := []struct {
		rel  string
		what string
		edit func(t *testing.T, b *Building)
	}{
		{"L2_equipment/cooling_coil/hcc_test.txt", "Compressors", func(t *testing.T, b *Building) {
			hp := b.HeatPumps.items[0]
			c := b.Compressors.Get(hp.Compressor)
			if c == nil {
				t.Fatalf("heat pump %s has no compressor (%q)", hp.Name, hp.Compressor)
			}
			c.MotorEff *= 0.8
			c.W[0] *= 1.25
		}},
		{"L2_equipment/pump_pipe/pump_pipe_test.txt", "PumpFanCurves", func(t *testing.T, b *Building) {
			n := 0
			for i := range b.PumpFanCurves {
				if c := &b.PumpFanCurves[i]; c.Kind == string(PUMP_TYPE) && c.Type == "C" {
					c.Coeff[0] = 0.8
					c.Coeff[1] = 0.125
					n++
				}
			}
			if n != 1 {
				t.Fatalf("PUMP C curves = %d, want 1", n)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.what, func(t *testing.T) {
			orig, text := parseCaseBuilding(t, tc.rel)
			src := filepath.Join(buildingCaseRoot, filepath.FromSlash(tc.rel))
			dir := os.DirFS(filepath.Dir(src))
			name := filepath.Base(src)

			b := orig.Clone()
			tc.edit(t, b)

			// 既定の Format は編集を黙って落とさずエラー(Clone もカタログの記録を引き継ぐ)
			var buf bytes.Buffer
			err := b.Format(&buf)
			if err == nil || !strings.Contains(err.Error(), tc.what) || !strings.Contains(err.Error(), "EquipmentCatalogFiles") {
				t.Fatalf("Format(edited) err = %v, want error naming %s", err, tc.what)
			}
			if err := b.Clone().Format(&buf); err == nil {
				t.Fatal("Clone().Format(edited) = nil, want error")
			}
			// 編集していない Clone は書ける
			if err := orig.Clone().Format(&buf); err != nil {
				t.Fatalf("Clone().Format(unedited): %v", err)
			}

			// テキスト + カタログ側のファイル
			etext := formatString(t, b, FormatOptions{EquipmentCatalogFiles: true})
			var reflist, pumpfan bytes.Buffer
			if err := b.FormatCompressors(&reflist); err != nil {
				t.Fatal(err)
			}
			if err := b.FormatPumpFanCurves(&pumpfan); err != nil {
				t.Fatal(err)
			}
			cat := catalogWith(t, map[string]string{"reflist.efl": reflist.String(), "pumpfanlst.efl": pumpfan.String()})

			b2, err := ParseBuilding(strings.NewReader(etext), EntryOptions{CatalogFS: cat, Name: name})
			if err != nil {
				t.Fatalf("ParseBuilding(Format): %v", err)
			}
			j1, _ := json.Marshal(b)
			j2, _ := json.Marshal(b2)
			if !bytes.Equal(j1, j2) {
				t.Errorf("Building differs after Format → ParseBuilding with the written catalog")
			}
			// 書いたカタログで読んだ Building は既定の Format で同じテキストになる(不動点)
			if text2 := formatString(t, b2, FormatOptions{}); text2 != etext {
				t.Errorf("Format is not a fixed point with the written catalog")
			}
			// 比べるカタログを渡せば記録の無い(JSON から読んだ)Building も書ける
			j := NewBuilding()
			if err := json.Unmarshal(j1, j); err != nil {
				t.Fatal(err)
			}
			if got := formatString(t, j, FormatOptions{CatalogFS: cat}); got != etext {
				t.Errorf("Format(JSON, CatalogFS=written) differs")
			}
			if err := j.FormatWith(&buf, FormatOptions{CatalogFS: fuzzCatalog(t)}); err == nil {
				t.Error("Format(JSON edited, CatalogFS=original) = nil, want error")
			}

			// 計算: テキスト + 書いたカタログ == Run(編集した Building。カタログは元のまま)
			got := runTextIn(t, dir, name, etext, cat)
			want := runBuildingIn(t, b, dir, name, fuzzCatalog(t))
			if want.err != "<nil>" {
				t.Fatalf("Run(edited): %s", want.err)
			}
			compareRunResults(t, tc.rel, want, got)
			// 編集が計算に効いている
			if before := runTextIn(t, dir, name, text, fuzzCatalog(t)); sameRunResults(before, want) {
				t.Errorf("edit of %s does not change the output", tc.what)
			}
		})
	}
}

// TestBuildingFormat_EquipmentCatalogFiles: FormatCompressors・FormatPumpFanCurves の出力を読むと
// 元の内容に戻る(カタログ Base の全件)。
func TestBuildingFormat_EquipmentCatalogFiles(t *testing.T) {
	b, _ := parseCaseBuilding(t, "L2_equipment/heat_pump/heat_pump_test.txt")
	origin := readEqcatOrigin(fuzzCatalog(t))
	if len(origin.compressors) == 0 || len(origin.curves) == 0 {
		t.Fatal("catalog has no compressors or curves")
	}
	var reflist, pumpfan bytes.Buffer
	if err := b.FormatCompressors(&reflist); err != nil {
		t.Fatal(err)
	}
	if err := b.FormatPumpFanCurves(&pumpfan); err != nil {
		t.Fatal(err)
	}
	got := readEqcatOrigin(fstest.MapFS{
		"reflist.efl":    {Data: reflist.Bytes()},
		"pumpfanlst.efl": {Data: pumpfan.Bytes()},
	})
	gj, _ := json.Marshal([]any{got.compressors, got.curves})
	wj, _ := json.Marshal([]any{origin.compressors, origin.curves})
	if !bytes.Equal(gj, wj) {
		t.Errorf("written catalog reads back differently\nreflist:\n%s\npumpfanlst:\n%s", reflist.String(), pumpfan.String())
	}
	// 空の Building は終端だけ(読むと空)
	var empty bytes.Buffer
	if err := NewBuilding().FormatCompressors(&empty); err != nil || empty.String() != "*\n" {
		t.Errorf("empty FormatCompressors = %q, %v", empty.String(), err)
	}
}

// TestBuildingFormat_EquipmentCatalogErrors: カタログに書けない名前・種類はエラー。
// 一から組んだ Building(カタログの記録が無い)に圧縮機を足すと、既定の Format はエラー。
func TestBuildingFormat_EquipmentCatalogErrors(t *testing.T) {
	b := formatTestBuilding()
	var buf bytes.Buffer
	if err := b.Format(&buf); err != nil {
		t.Fatalf("Format(no compressors): %v", err)
	}
	b.Compressors.Add(Compressor{RefCompressorSpec: RefCompressorSpec{Name: "My Comp", Type: "R", MotorEff: 0.9}})
	if err := b.Format(&buf); err == nil || !strings.Contains(err.Error(), "Compressors") {
		t.Errorf("Format(added compressor) err = %v", err)
	}
	if err := b.FormatCompressors(&buf); err == nil || !strings.Contains(err.Error(), "My Comp") {
		t.Errorf("FormatCompressors(name with space) err = %v", err)
	}
	b.PumpFanCurves = []PumpFanCurveSpec{{Kind: "BLOWER", Type: "C", Coeff: [5]float64{1}}}
	if err := b.FormatPumpFanCurves(&buf); err == nil || !strings.Contains(err.Error(), "BLOWER") {
		t.Errorf("FormatPumpFanCurves(bad kind) err = %v", err)
	}
	b.PumpFanCurves = []PumpFanCurveSpec{{Kind: "PUMP", Type: ";", Coeff: [5]float64{1}}}
	if err := b.FormatPumpFanCurves(&buf); err == nil {
		t.Error("FormatPumpFanCurves(type ;) = nil, want error")
	}
}
