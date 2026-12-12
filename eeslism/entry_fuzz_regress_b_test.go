package eeslism

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ファジングで見つかった panic のうち、入力読み取り(GDAT / SCHTB / SCHNM / WEEK /
// COORDNT / POLYGON / TREE / SHDSCHTB / FLI)とスケジュール・制御の実行時に起きていたもの
// (グループ B)の回帰テスト。仕組みは entry_fuzz_regress_test.go を参照。

// fuzzSeedTruncate は seed の marker 以降を tail に置き換える置換 {marker以降, tail} を返す。
// 「セクション終端の '*' が無いまま入力が終わる」ケースを短く書くための補助。
func fuzzSeedTruncate(seed, marker, tail string) [2]string {
	b, err := os.ReadFile(filepath.Join(fuzzSeedDir, seed))
	if err != nil {
		return [2]string{"\x00missing seed " + seed, ""}
	}
	s := string(b)
	i := strings.Index(s, marker)
	if i < 0 {
		return [2]string{"\x00missing marker " + marker, ""}
	}
	return [2]string{s[i:], tail}
}

const fuzzAnnualGdat = "GDAT\n\tFILE\tw=tokyo_3column_SI.has -skyrd ;  ! 気象データファイル（東京、天空放射考慮）\n\t\n\tRUN\t\t(1/1) 1/1-1/1 MaxIterate=100 dTime=1800 ;\n\t\n\t\n\tPRINT\t1/1-1/1 *wd ;        ! 出力期間：1年間、気象データも出力\n*\n"

var fuzzRegressCasesB = []fuzzRegressCase{
	// ---------------- GDAT ----------------
	{
		name:     "GDAT_missing",
		seed:     "annual_house.txt",
		replace:  [][2]string{{fuzzAnnualGdat, ""}},
		wantCode: 1,
		wantOut:  "xxx <Eeinput> xxx GDAT\n",
		cNote:    "C は dTime=0 のまま時間ループでゼロ除算(SIGFPE)。Go 版は旧 dayLoop のゼロ除算 panic",
	},
	{
		name:     "GDAT_no_RUN",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"RUN\t\t(1/1) 1/1-1/1 MaxIterate=100 dTime=1800 ;", ""}},
		wantCode: 1,
		wantOut:  "xxx <Gdata> xxx RUN\n",
		cNote:    "C は計算期間 0 のまま進み、終了コード 16 で終了する",
	},
	{
		name:     "GDAT_dTime_zero",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"dTime=1800", "dTime=0"}},
		wantCode: 1,
		wantOut:  "xxx <Gdata> xxx dTime=0\n",
		cNote:    "C はゼロ除算(SIGFPE)",
	},
	{
		name:     "GDAT_dTime_not_integer",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"dTime=1800", "dTime=1/0"}},
		wantCode: 1,
		wantOut:  "xxx <Gdata> xxx dTime=1/0\n",
		cNote:    "C は atoi で 1 秒とみなし、後でゼロ除算",
	},
	{
		name:     "GDAT_FILE_w_empty",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"w=tokyo_3column_SI.has", "w="}},
		wantCode: 1,
		wantOut:  "xxx <Gdata> xxx w=\n",
		cNote:    "C はセグメンテーション違反(終了コード 139)",
	},
	{
		name:     "GDAT_FILE_w_missing_without_VCFILE",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"\tFILE\tw=tokyo_3column_SI.has -skyrd ;  ! 気象データファイル（東京、天空放射考慮）\n", ""}},
		wantCode: 1,
		wantOut:  "xxx <Gdata> xxx FILE w=\n",
		cNote:    "C は気象データ無しのまま地中温度初期化等で NULL 参照(SIGSEGV)",
	},
	{
		name:     "GDAT_missing_terminator",
		seed:     "annual_house.txt",
		replace:  [][2]string{fuzzSeedTruncate("annual_house.txt", "\t\n\tPRINT\t1/1-1/1 *wd", "")},
		wantCode: 1,
		wantOut:  "xxx <Gdata> xxx *\n",
		cNote:    "C は終端を探して読み続けハングする(20秒で打ち切り)",
	},
	{
		name:     "FNNday_bad_date",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"(1/1) 1/1-1/1", "(1/1) 0/0-1/1"}},
		wantCode: 1,
		wantOut:  "xxx <FNNday> xxx 適切な月日を指定してください。 0/0\n",
		cNote:    "C は月日を検査せず範囲外の通日から1年分を計算して終了(終了コード 0)。Go 版は入力エラー",
	},
	// ---------------- 前処理・WEEK ----------------
	{
		name:     "eespre_semicolon_inside_token",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"Residential House ;", "Residential a;b House ;"}},
		wantCode: 1,
		wantOut:  "xxx <eespre> xxx ",
		cNote:    "C は `;` の後ろを取りこぼして警告なしで続行する(終了コード 0)",
	},
	{
		name:     "WEEK_bad_format",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"1/1=Sun ;", "Sun ;"}},
		wantCode: 1,
		wantOut:  "xxx <Dayweek> xxx Sun ;",
		cNote:    "C は月日の読み損ねを検査せず落ちる(SIGSEGV)",
	},
	// ---------------- SCHNM ----------------
	{
		name:     "SCHNM_unknown_kind",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"%sn -v\tLDResi\t", "%sn -\tLDResi\t"}},
		wantCode: 1,
		wantOut:  "xxx <Schdata> xxx -\n",
		cNote:    "C は `-v`/`VL` 以外を切替として扱い、警告なしで続行する(終了コード 0)",
	},
	{
		name:     "SCHNM_season_not_found",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"ACSWLDwd:Summer-Weekday", "ACSWLDwd:Bogus-Weekday"}},
		wantCode: 1,
		wantOut:  "xxxxx schnm xxxxx : Bogus\n",
		cNote:    "C は同じ文言を出して続行し、終了コード 0 で終わる",
	},
	{
		name:     "SCHNM_weekday_not_found",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"ACSWLDwd:Summer-Weekday", "ACSWLDwd:Summer-Bogus"}},
		wantCode: 1,
		wantOut:  "xxxxx schnm xxxxx : Bogus\n",
		cNote:    "C は同じ文言を出して続行し、終了コード 0 で終わる",
	},
	{
		name:     "SCHNM_value_schedule_not_found",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"LDResiwd:-Weekday", "BogusDsch:-Weekday"}},
		wantCode: 1,
		wantOut:  "xxxxx schnm xxxxx : BogusDsch\n",
		cNote:    "C は同じ文言を出して続行し、終了コード 0 で終わる",
	},
	{
		name:     "SCHNM_switch_schedule_not_found",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"ACSWLDwd:Summer-Weekday", "BogusDscw:Summer-Weekday"}},
		wantCode: 1,
		wantOut:  "xxxxx schnm xxxxx : BogusDscw\n",
		cNote:    "C は同じ文言を出して続行し、終了コード 0 で終わる",
	},
	{
		name:     "scwmode_undefined_day",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"%s -ssn\tWinter\t\t11/4-4/21 ;", "%s -ssn\tWinter\t\t ;"}},
		wantCode: 1,
		wantOut:  "xxx <scwmode> xxx ACSSNLD nday=1\n",
		cNote:    "C は Dscw[-1] を読む未定義動作で続行(終了コード 0)",
	},
	// ---------------- FLI / 制御 ----------------
	{
		name:     "FLI_without_t",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"_OAJ\t-type FLI  -V t=Ta x=xa *", "_OAJ\t-type FLI  -V  x=xa *"}},
		wantCode: EXIT_FLIN,
		wantOut:  "xxx <flindat> xxx _OAJ t=\n",
		cNote:    "C は温度の参照名 NULL のまま Contlschdlr で NULL 参照(SIGSEGV)",
	},
	{
		name:     "FLI_unresolved_variable",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"_OAK\t-type FLI  -V t=Ta x=xa *", "_OAK\t-type FLI  -V t=Ta x=CBEResiwe:-Weekend *"}},
		wantCode: 1,
		wantOut:  "xxxx  CBEResiwe:-Weekend\n",
		cNote:    "C は同じ <*envptr> 表示のあと NULL 参照(SIGSEGV)",
	},
	{
		name:     "chswreset_without_LOAD",
		seed:     "rmac.txt",
		replace:  [][2]string{{"\tLOAD -e RoomAC RoomAC_Tout=Toutset ;\n", ""}},
		wantCode: 1,
		wantOut:  "xxx <chswreset> xxx RoomAC LOAD が指定されていません\n",
		cNote:    "C は監視先 NULL を参照(SIGSEGV)",
	},
	{
		name:     "contrlif_unresolved_variable",
		seed:     "window_switch.txt",
		replace:  [][2]string{{"if (east_Iw > 100)", "if (east_Iw (east_Iw > 100)"}},
		wantCode: 1,
		wantOut:  "xxx <contrlif> xxx 条件式の変数が定義されていません\n",
		cNote:    "C は <ctlvptr>/<ctlrgtptr> を出したあと NULL 参照(SIGSEGV)",
	},
	// ---------------- 幾何・日影 ----------------
	{
		name:     "COORDNT_missing_terminator",
		seed:     "tree_polygon.txt",
		replace:  [][2]string{fuzzSeedTruncate("tree_polygon.txt", "\t*\n*\n\nTREE", "")},
		wantCode: 1,
		wantOut:  "xxx <bdpdata> xxx *\n",
		cNote:    "C は EOF を検査せず読み続け \"ERROR parameter----RMP: *\" で終了(終了コード 1)。Go 版は文言が異なる(未対応)",
	},
	{
		name:     "TREE_missing_terminator",
		seed:     "tree_polygon.txt",
		replace:  [][2]string{fuzzSeedTruncate("tree_polygon.txt", "\n*\n\nSHDSCHTB", "")},
		wantCode: 1,
		wantOut:  "ERROR parameter----TREE: SouthTree *\n",
		cNote:    "C も同じメッセージで終了(終了コード 1)",
	},
	{
		name:     "SHDSCHTB_missing_terminator",
		seed:     "tree_polygon.txt",
		replace:  [][2]string{fuzzSeedTruncate("tree_polygon.txt", "\tSouthTree  1/1-0.9-3/15", "\tSouthTree  3/16-0.5-4/30 ;\n")},
		wantCode: 1,
		wantOut:  "xxx <Eeinput> xxx SHDSCHTB *\n",
		cNote:    "C は終端を探して読み続け、セグメンテーション違反(終了コード 139)",
	},
	{
		name:     "SHDSCHTB_bad_period",
		seed:     "tree_polygon.txt",
		replace:  [][2]string{{"3/16-0.5-4/30", "3/16-*"}},
		wantCode: 1,
		wantOut:  "xxx <Eeinput> xxx SHDSCHTB SouthTree 3/16-*\n",
		cNote:    "C は sscanf 失敗を検査せず未初期化値のまま警告なしで続行する(終了コード 0)",
	},
	{
		name:     "POLYGON_missing_terminator",
		seed:     "polygon_rmp.txt",
		replace:  [][2]string{fuzzSeedTruncate("polygon_rmp.txt", "*\n\nROOM\n", "")},
		wantCode: 1,
		wantOut:  "ERROR parameter----POLYGON: *\n",
		cNote:    "C も同じメッセージで終了(終了コード 1)",
	},
	{
		name:     "POLYGON_bad_vertex_count",
		seed:     "polygon_rmp.txt",
		replace:  [][2]string{{"RMP 4 SouthPoly LivingRoom", "RMP -4 SouthPoly LivingRoom"}},
		wantCode: 1,
		wantOut:  "ERROR parameter----POLYGON: 0.0\n",
		cNote:    "C も同じメッセージで終了(終了コード 1)",
	},
}

func TestEntry_FuzzRegressB(t *testing.T) {
	runFuzzRegressCases(t, fuzzRegressCasesB)
}

// TestEntry_FuzzGdatRunIgnored は、RUN 行の未知のキー・`=` の無い Tinit を C版と同じく
// 黙って読み飛ばして計算を最後まで行うことを確かめる(旧 Go は panic、一時は入力エラーにしていた。
// C版と Go 版の .es 22 ファイルがバイト一致することを確認済み)。
func TestEntry_FuzzGdatRunIgnored(t *testing.T) {
	eflPath := fuzzEflPath(t)
	for _, tc := range []fuzzRegressCase{
		{name: "unknown_key", seed: "annual_house.txt", replace: [][2]string{{"MaxIterate=100", "Bogus=100"}}},
		{name: "Tinit_without_equal", seed: "annual_house.txt", replace: [][2]string{{"MaxIterate=100", "Tinit"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "fuzz.txt")
			if err := os.WriteFile(p, []byte(fuzzRegressInput(t, tc)), 0644); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			if err := EntryWithOptions(p, eflPath, EntryOptions{Stdout: &out}); err != nil {
				t.Fatalf("Entry error = %v\nstdout:\n%s", err, out.String())
			}
			if strings.Contains(out.String(), "xxx <Gdata>") {
				t.Errorf("unexpected xxx <Gdata> message:\n%s", out.String())
			}
		})
	}
}
