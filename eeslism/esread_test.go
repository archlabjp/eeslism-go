package eeslism

import (
	"bytes"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ReadES(esread.go)のテスト。doc/library_api_design.md「計算結果の取り出し」参照。

// esUnsupportedKinds は ReadES が読まない(欄の名前を持たない)出力の種類。
var esUnsupportedKinds = []string{"_re.es", "_sp.es", "_tk.es", "_wk.es", "_bdh.es", "_pm.es", "_wl.es"}

// esUnsupported は ReadES が ErrESFormat を返すべき出力か(name はファイル名、data は中身)。
func esUnsupported(name string, data []byte) bool {
	for _, k := range esUnsupportedKinds {
		if strings.HasSuffix(name, k) {
			return true
		}
	}
	// C版の出力そのものが宣言(68欄)と値(70個)で食い違っている(DESI の日集計)
	if strings.HasSuffix(name, "_dc.es") && strings.Contains(string(data), "\nDESICCANT ") {
		return true
	}
	// 室が無いときの _dr.es・_mr.es は見出しが無く、日付の行だけ(C版と同じ)
	first, _, _ := strings.Cut(string(data), "\n")
	return esAllNumeric(strings.Fields(first))
}

// TestReadES_VAV は VAV のケースの出力を読み、既知の値・時刻・名前を確かめる
// (値は tests/comparison/testdata/L2_equipment/vav/go_output と同じもの)。
func TestReadES_VAV(t *testing.T) {
	out, err := stepRun(t, "L2_equipment/vav", "vav_test.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	table := func(name string) *ESTable {
		t.Helper()
		tb, err := out.Table(name)
		if err != nil {
			t.Fatal(err)
		}
		return tb
	}
	at := func(tb *ESTable, name string, i int) string {
		t.Helper()
		s, ok := tb.Strings(name)
		if !ok {
			t.Fatalf("%s: 欄 %q がない(%v)", tb.Kind, name, tb.Names())
		}
		return s[i]
	}

	// 時刻別の室(1行の宣言・1行の値)
	rm := table("vav_test_rm.es")
	if rm.Kind != "_rm" || rm.TimeMode != "MDT" || rm.Len() != 144 || !strings.Contains(rm.Title, "VAV") {
		t.Fatalf("_rm: Kind %q TimeMode %q Len %d Title %q", rm.Kind, rm.TimeMode, rm.Len(), rm.Title)
	}
	if tm := rm.Times()[0]; tm != (ESTime{Month: 4, Day: 20, Time: 1}) {
		t.Fatalf("_rm: Times[0] = %+v", tm)
	}
	if tm := rm.Times()[143]; tm != (ESTime{Month: 4, Day: 25, Time: 24}) {
		t.Fatalf("_rm: Times[143] = %+v", tm)
	}
	if got := at(rm, "TestRoom_Tr", 0); got != "32.93" {
		t.Errorf("TestRoom_Tr[0] = %q", got)
	}
	if got := at(rm, "TestRoom:_Qat", 0); got != "20.78" {
		t.Errorf("TestRoom:_Qat[0] = %q", got)
	}
	if tr, _ := rm.Series("TestRoom_Tr"); tr[0] != 32.93 {
		t.Errorf("Series TestRoom_Tr[0] = %v", tr[0])
	}
	if u := rm.Unit("TestRoom_Tr"); u != "C" {
		t.Errorf("Unit(TestRoom_Tr) = %q", u)
	}
	if u := rm.Unit("TestRoom_xr"); u != "kg/kg" {
		t.Errorf("Unit(TestRoom_xr) = %q", u)
	}
	if _, ok := rm.Series("NoSuch"); ok {
		t.Error("無い名前で ok")
	}

	// 時刻別の機器(宣言・値とも複数行。制御の欄)
	sc := table("vav_test_sc.es")
	if n := len(sc.Names()); n != 16 {
		t.Fatalf("_sc: 欄 %d 個(%v)", n, sc.Names())
	}
	for name, want := range map[string]string{
		"RoomAC_ca": "F", "RoomAC_Ga": "0.01", "RoomAC_To": "35.00", "RoomAC_cx": "-",
		"RoomAC_RHo": "15", "RoomAC_Qfusoku": "0", "RoomAC_COP": "0.64", "VAVUnit_c": "-", "VAVUnit_G": "0.01",
	} {
		if got := at(sc, name, 0); got != want {
			t.Errorf("_sc %s[0] = %q, want %q", name, got, want)
		}
	}
	if ca, _ := sc.Series("RoomAC_ca"); !math.IsNaN(ca[0]) {
		t.Errorf("制御の欄の Series = %v, want NaN", ca[0])
	}

	// 日別(時刻の欄は月・日)
	dc := table("vav_test_dc.es")
	if dc.TimeMode != "MD" || dc.Len() != 6 || dc.Times()[5] != (ESTime{Month: 4, Day: 25}) {
		t.Fatalf("_dc: TimeMode %q Len %d Times %v", dc.TimeMode, dc.Len(), dc.Times())
	}
	if got := at(dc, "RoomAC_T", 0); got != "33.3" {
		t.Errorf("_dc RoomAC_T[0] = %q", got)
	}
	if u := dc.Unit("RoomAC_Qsh"); u != "kWh" {
		t.Errorf("_dc Unit(RoomAC_Qsh) = %q", u)
	}
	// 月別
	if mc := table("vav_test_mc.es"); mc.Len() != 1 || mc.Times()[0] != (ESTime{Month: 4, Day: 25}) {
		t.Fatalf("_mc: Len %d Times %v", mc.Len(), mc.Times())
	}
	// 室の日別(宣言と値の行の数が違う)
	if dr := table("vav_test_dr.es"); at(dr, "TestRoom_Tr", 0) == "" {
		t.Fatal("_dr")
	}
	// 月-時刻別(時刻の欄は月・時)
	mt := table("vav_test_mt.es")
	if mt.TimeMode != "MT" || mt.Len() != 288 || mt.Times()[1] != (ESTime{Month: 1, Time: 2}) {
		t.Fatalf("_mt: TimeMode %q Len %d Times[1] %+v", mt.TimeMode, mt.Len(), mt.Times()[1])
	}

	// 表形式(気象)
	wd := table("vav_test_wd.es")
	if wd.Kind != "" || wd.TimeMode != "MDT" || wd.Len() != 144 || wd.Times()[0] != (ESTime{Month: 4, Day: 20, Time: 1}) {
		t.Fatalf("_wd: Kind %q TimeMode %q Len %d Times[0] %+v", wd.Kind, wd.TimeMode, wd.Len(), wd.Times()[0])
	}
	if got := at(wd, "Wd_T", 0); got != "12.40" {
		t.Errorf("_wd Wd_T[0] = %q", got)
	}
	if got := at(wd, "south[S]", 6); got != "41" {
		t.Errorf("_wd south[S][6] = %q", got)
	}
	// 表形式(日別の気象。見出しは Mo Nd)
	if dwd := table("vav_test_dwd.es"); dwd.TimeMode != "MD" || at(dwd, "Wd_T", 0) != "15.7" {
		t.Fatalf("_dwd: TimeMode %q", dwd.TimeMode)
	}
	// 表形式(室内表面。室名の欄は値が空)
	sf := table("vav_test_sf.es")
	if got := at(sf, "0-E_Ts", 0); got != "31.6" {
		t.Errorf("_sf 0-E_Ts[0] = %q", got)
	}
	if got := at(sf, "TestRoom", 0); got != "" {
		t.Errorf("_sf TestRoom[0] = %q, want 空", got)
	}

	// 読まない書式
	for _, name := range []string{"vav_test_re.es", "vav_test_sp.es", "vav_test_tk.es", "vav_test_wk.es", "vav_test_bdh.es"} {
		if _, err := out.Table(name); !errors.Is(err, ErrESFormat) {
			t.Errorf("%s: err = %v, want ErrESFormat", name, err)
		}
	}
	if _, err := out.Table("no_such.es"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("無いファイル: err = %v", err)
	}
}

// TestReadES_AllGenerated は比較テストの全ケースを計算し、出力の .es をすべて読めることを確かめる
// (読まない書式は ErrESFormat)。
func TestReadES_AllGenerated(t *testing.T) {
	n := 0
	for _, c := range stepCaseFiles(t) {
		out, err := stepRun(t, c[0], c[1], nil)
		if err != nil {
			continue // 入力エラーのケース(TestOnStep_MatchesHourlyES 参照)
		}
		for _, name := range out.Names() {
			if !strings.HasSuffix(name, ".es") {
				continue
			}
			tb, err := out.Table(name)
			data, _ := out.File(name)
			if esUnsupported(name, data) {
				if !errors.Is(err, ErrESFormat) {
					t.Errorf("%s/%s: err = %v, want ErrESFormat", c[0], name, err)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s/%s: %v", c[0], name, err)
				continue
			}
			for i := range tb.Names() {
				if len(tb.StringsAt(i)) != tb.Len() {
					t.Fatalf("%s/%s: 欄 %d の長さ", c[0], name, i)
				}
			}
			n++
		}
	}
	t.Logf("%d ファイルを読んだ", n)
}

// TestReadES_ComparisonOutputs は比較テストの基準値(c_output・go_output。リポジトリ外の
// 生成物なので無ければ skip)をすべて読めることを確かめる。
func TestReadES_ComparisonOutputs(t *testing.T) {
	var paths []string
	for _, d := range []string{"c_output", "go_output"} {
		p, _ := filepath.Glob(filepath.Join(fileioTestdata, "*", "*", d, "*.es"))
		paths = append(paths, p...)
	}
	if len(paths) == 0 {
		t.Skip("c_output・go_output がありません(tests/comparison/regenerate_c_output.sh で作る)")
	}
	n := 0
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		tb, err := ReadES(bytes.NewReader(data))
		if esUnsupported(p, data) {
			if !errors.Is(err, ErrESFormat) {
				t.Errorf("%s: err = %v, want ErrESFormat", p, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		for i := range tb.Names() {
			if len(tb.StringsAt(i)) != tb.Len() {
				t.Fatalf("%s: 欄 %d の長さ", p, i)
			}
		}
		n++
	}
	t.Logf("%d ファイルを読んだ", n)
}

// TestReadES_Synthetic は書式の細部(書式と次の名前がつながった宣言、nan、壊れた内容)を確かめる。
func TestReadES_Synthetic(t *testing.T) {
	head := "_sc#\n-ver ES4.6\n-t test ;\n-tid h\n-tmid MDT\n-u t_C q_W ;\n-cat\nHCLD 1\n X 1 4\n*\n#\n"
	// HCLD の水系統の宣言は "X_Ql q f" の直後に空白なしで "X_cw c c" が続く(C版の出力のまま)
	ok := head + "X_Ti t f X_Ql q fX_cw c c X_Qt q f\n01 02  3.00\n1.5 -nan\nF 2\n01 02  4.00\n2.5 inf O 3\n-999\n"
	tb, err := ReadES(strings.NewReader(ok))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(tb.Names(), ","); got != "X_Ti,X_Ql,X_cw,X_Qt" {
		t.Fatalf("Names = %s", got)
	}
	ql, _ := tb.Series("X_Ql")
	if !math.IsNaN(ql[0]) || !math.IsInf(ql[1], 1) {
		t.Errorf("X_Ql = %v", ql)
	}
	if cw, _ := tb.Strings("X_cw"); cw[0] != "F" || cw[1] != "O" {
		t.Errorf("X_cw = %v", cw)
	}
	if tb.Unit("X_Qt") != "W" || tb.Unit("X_cw") != "" {
		t.Errorf("Unit")
	}

	for name, bad := range map[string]string{
		"空":         "",
		"値が足りない":    head + "X_Ti t f X_Ql q f X_cw c c X_Qt q f\n01 02  3.00\n1.5 2 F\n01 02  4.00\n2.5 3 O 3\n",
		"値が多い":      head + "X_Ti t f X_Ql q f X_cw c c X_Qt q f\n01 02  3.00\n1.5 2 F 3 9\n-999\n",
		"宣言が3つ組でない": head + "X_Ti t f X_Ql q\n01 02  3.00\n1.5\n",
		"-tmid がない": "_rm#\n-t x ;\n#\nA t f\n01 01\n1\n",
		"# がない":     "_rm#\n-tmid MDT\n",
		"見出しがない":    "title ;\n 1\nfoo\tbar\n1\t2\n",
		"表の値が足りない":  "t ;\n 1\nMo\tNd\tA\tB\t\n1\t1\t2\t\n",
	} {
		if _, err := ReadES(strings.NewReader(bad)); !errors.Is(err, ErrESFormat) {
			t.Errorf("%s: err = %v, want ErrESFormat", name, err)
		}
	}
}
