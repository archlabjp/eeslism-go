package eeslism

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ファジング(entry_fuzz_test.go)で見つかった panic の回帰テスト。
//
// 各ケースは短期間化したシード(testdata/fuzzseeds)に最小限の置換を施した壊れた入力で、
// Entry が *PanicError ではなく C版どおり(または C版がクラッシュ・未定義動作・ハングの
// 場合は Go 版の入力エラー)の *ExitError を返し、標準出力にエラーメッセージを出すことを確かめる。
// 置換は探索で見つかった入力をシードとの行差分に縮めたもの(doc/library_api_design.md「ファジング」)。

type fuzzRegressCase struct {
	name     string
	seed     string      // testdata/fuzzseeds/<seed>
	replace  [][2]string // 先頭から順に1回ずつ置換する {old, new}
	wantCode int         // *ExitError.Code
	wantOut  string      // 標準出力に含まれるべき文字列(エラーメッセージ)
	cNote    string      // C版の挙動(記録用)
}

// fuzzRegressInput はケースの入力テキストを作る。
func fuzzRegressInput(t *testing.T, tc fuzzRegressCase) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fuzzSeedDir, tc.seed))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, r := range tc.replace {
		if !strings.Contains(s, r[0]) {
			t.Fatalf("seed %s does not contain %q", tc.seed, r[0])
		}
		s = strings.Replace(s, r[0], r[1], 1)
	}
	return s
}

// runFuzzRegressCases は各ケースを Entry に与えて、期待する *ExitError と
// 標準出力のメッセージを確かめる。
func runFuzzRegressCases(t *testing.T, cases []fuzzRegressCase) {
	t.Helper()
	catalog := fuzzCatalog(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			_, err := fuzzEntryMem(fuzzRegressInput(t, tc), catalog, EntryOptions{Stdout: &out})
			var pe *PanicError
			if errors.As(err, &pe) {
				t.Fatalf("Entry returned *PanicError: %v", pe)
			}
			var ee *ExitError
			if !errors.As(err, &ee) {
				t.Fatalf("Entry error = %v, want *ExitError(%d)\nstdout:\n%s", err, tc.wantCode, out.String())
			}
			if ee.Code != tc.wantCode {
				t.Errorf("ExitError.Code = %d, want %d", ee.Code, tc.wantCode)
			}
			if !strings.Contains(out.String(), tc.wantOut) {
				t.Errorf("stdout does not contain %q:\n%s", tc.wantOut, out.String())
			}
		})
	}
}

// fuzzRegressCasesCore は出力先を持たない関数(FNPws 等)の打ち切り(eeslismExitMsg)と、
// グループ A〜C の後の探索(tests/fuzz/run_fuzz.sh)で見つかったものの回帰ケース。
var fuzzRegressCasesCore = []fuzzRegressCase{
	{
		// 吹出し温度の設定値が絶対零度: FNPws の Tabs=0 のゼロ割警告。
		// 以前は fmt.Printf で os.Stdout に直接出ていた(EntryOptions.Stdout を素通り)。
		name:     "FNPws_absolute_zero",
		seed:     "rmac.txt",
		replace:  [][2]string{{"000-(15.0)-2400", "000-(-273.15)-2400"}},
		wantCode: 1,
		wantOut:  "xxxx ゼロ割が発生しています Tabs=0.000000\n",
		cNote:    "C は同じ警告を printf で繰り返し出して続行(終了コード 0)",
	},
	{
		// 候補窓が2つ(切替)なのに窓切替スケジュールが無い: 旧 Go は
		// Windowschdlr|blrmschd.go:54 で isw[0] の範囲外参照。
		name:     "Windowschdlr_no_switch_schedule",
		seed:     "room_schedule.txt",
		replace:  [][2]string{{"-W SouthWindow 4.5 ;", "-W SouthWindow SouthWindow 4.5 ;"}},
		wantCode: 1,
		wantOut:  "xxx <Windowschdlr> xxx Room=TestRoom",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		// 集熱面 <C> の後ろに層が無い壁(`;` で層の並びが切れる): 旧 Go は
		// RMcf|blroom.go:79 で UX[mp] (mp=-1) の範囲外参照。
		name: "RMcf_collector_layer_at_end",
		seed: "omvav.txt",
		replace: [][2]string{{"-R:SolarRoof FPS-100 <C> GPB-12",
			"-R:SolarRoof FPS-100 <C> ; GPB-12"}},
		wantCode: 1,
		// `;` の後ろの `GPB-12 type=A1 tra=...` が部位コードの無い壁体 GPB-12 になり、
		// tra= があるのに <P> が無いので、その壁体で入力エラーになる(SolarRoof の層構成の誤りは
		// Building の検査 walls[SolarRoof].layers[0] invalid が見つける)。
		wantOut: "xxx <Walldata> xxx GPB-12 建築一体型空気集熱の空気流通層<P>が未定義です",
		cNote:   "C は double free で abort(終了コード 134)",
	},
	{
		// SYSCMP で `-type` を2つ書き、室の種別 ROOM になった: 旧 Go は
		// Elmalloc|eesyselmalc_s.go:85 で室の実体(nil)を *ROOM に型変換して panic。
		name:     "Compodata_type_ROOM",
		seed:     "rmac.txt",
		replace:  [][2]string{{"RoomAC -type RMAC -V", "RoomAC -type RMAC ROOM -V"}},
		wantCode: 1,
		wantOut:  "xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: 種類 \"ROOM\" の -V/-S は表せません\n",
		cNote:    "C は同じ Eprint のあとセグメンテーション違反(終了コード 139)",
	},
	{
		// CONTL の `%s` 行が `;` 無しで入力の終端に達した: 旧 Go は `%s` 行を黙って
		// 切り出して計算を最後まで行っていた(panic ではないが C との挙動差。
		// 窓高さ 2147483648 と組み合わさると Monte Carlo の形態係数計算が長くハングに見えた)。
		name:     "eespre_schedule_line_without_semicolon",
		seed:     "tree_polygon.txt",
		replace:  [][2]string{{"%s -s StopSchedule 0-(-)-0 ;\n*\n*\n", "%s -s "}},
		wantCode: 1,
		wantOut:  "xxx <eespre> xxx %s -s\n",
		cNote:    "C は `;` を探して EOF まで読み、セグメンテーション違反(終了コード 139)",
	},
	{
		// 蓄熱槽の水側の出入口だけの経路を空気系(-f A)にした: 旧 Go は
		// pflowstrct|eepathlib_s.go:471 で要素の無い末端経路の Pelm[0] を参照。
		name:     "pflowstrct_empty_branch",
		seed:     "stank_coil.txt",
		replace:  [][2]string{{"DischargePath -sys B -f W", "DischargePath -sys B -f A"}},
		wantCode: 1,
		wantOut:  "xxx <pflowstrct> xxx Path=DischargePath.x 経路に要素がありません\n",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
}

func TestEntry_FuzzRegressCore(t *testing.T) {
	runFuzzRegressCases(t, fuzzRegressCasesCore)
}
