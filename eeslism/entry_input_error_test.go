package eeslism

import (
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// 誤った入力で panic したり計算が終わらなくなったりしていた箇所の回帰テスト。
//
// どれも Entry が *PanicError を返したり止まらなくなったりせず、入力エラーの
// *ExitError を返し、どの指定が悪いかが分かるメッセージを標準出力に出すことを確かめる。
// C版の挙動はケースごとの cNote に記録する(C版が落ちる・読み捨てる場合も Go 版は止める)。

type inputErrorCase struct {
	name     string
	src      string      // 元にする入力ファイル(eeslism/ からの相対パス)
	replace  [][2]string // 先頭から順に1回ずつ置換する {old, new}
	catalog  [][2]string // カタログ(../Base)の書き換え {ファイル名, "old\x00new"}(1回だけ置換)
	wantCode int         // *ExitError.Code
	wantOut  string      // 標準出力に含まれるべき文字列(エラーメッセージ)
	cNote    string      // C版の挙動(記録用)
}

// inputErrorInput はケースの入力テキストを作る。
func inputErrorInput(t *testing.T, tc inputErrorCase) string {
	t.Helper()
	b, err := os.ReadFile(tc.src)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, r := range tc.replace {
		if !strings.Contains(s, r[0]) {
			t.Fatalf("%s does not contain %q", tc.src, r[0])
		}
		s = strings.Replace(s, r[0], r[1], 1)
	}
	return s
}

// inputErrorCatalog はカタログの写しに tc.catalog の書き換えを施したものを返す。
func inputErrorCatalog(t *testing.T, tc inputErrorCase) fstest.MapFS {
	t.Helper()
	base := fuzzCatalog(t).(fstest.MapFS)
	if len(tc.catalog) == 0 {
		return base
	}
	m := fstest.MapFS{}
	for k, v := range base {
		m[k] = v
	}
	for _, c := range tc.catalog {
		name := c[0]
		oldNew := strings.SplitN(c[1], "\x00", 2)
		f, ok := m[name]
		if !ok {
			t.Fatalf("catalog has no %s", name)
		}
		s := string(f.Data)
		if !strings.Contains(s, oldNew[0]) {
			t.Fatalf("catalog %s does not contain %q", name, oldNew[0])
		}
		m[name] = &fstest.MapFile{Data: []byte(strings.Replace(s, oldNew[0], oldNew[1], 1))}
	}
	return m
}

var inputErrorCases = []inputErrorCase{
	{
		// 気象データの地点名が supw.efl に無い: 旧 Go は gtsupw|wdread.go で
		// 給水温度を読めず strconv.ParseFloat のエラーを panic していた。
		// 地点名は気象データファイルの先頭行(長さを変えるとレコード長が変わるので同じ長さで)。
		name:     "gtsupw_location_not_in_supw",
		src:      fuzzSeedDir + "/rmac.txt",
		catalog:  [][2]string{{"tokyo_3column_SI.has", "Tokyo \x00Tokyx "}},
		wantCode: EXIT_GTSUPW,
		wantOut:  "xxx <gtsupw> xxx supw.eflにTokyxが登録されていません。(気象データファイル tokyo_3column_SI.has の先頭行の地点名)\n",
		cNote:    "C は末尾の -999 を地点名として同じメッセージを出したあと、不定の給水温度のまま計算を続ける(終了コード 0)",
	},
	{
		// DIVID の DE 0: 日影計算の分割数 ceil(辺の長さ/0) が無限大になり、SHADOW が終わらなかった。
		name: "dividdata_DE_zero",
		src:  fuzzSeedDir + "/tree_polygon.txt",
		replace: [][2]string{{"COORDNT\n",
			"DIVID\n\tDE 0 MONT 10 ;\n*\n\nCOORDNT\n"}},
		wantCode: 1,
		wantOut:  "xxx <dividdata> xxx DIVID: DE(壁面の分割幅 [mm])の値 0 は正の有限値にしてください\n",
		cNote:    "C も計算が終わらない",
	},
	{
		// DIVID の DE が負: 分割数が負になり、日影を計算しないまま計算を続けていた。
		name: "dividdata_DE_negative",
		src:  fuzzSeedDir + "/tree_polygon.txt",
		replace: [][2]string{{"COORDNT\n",
			"DIVID\n\tDE -100 MONT 10 ;\n*\n\nCOORDNT\n"}},
		wantCode: 1,
		wantOut:  "xxx <dividdata> xxx DIVID: DE(壁面の分割幅 [mm])の値 -100 は正の有限値にしてください\n",
		cNote:    "C も日影を計算しないまま続ける(終了コード 0)",
	},
	{
		// DIVID の DE が数値でない: 旧 Go は 0 として読み、DE 0 と同じく終わらなかった。
		name: "dividdata_DE_not_number",
		src:  fuzzSeedDir + "/tree_polygon.txt",
		replace: [][2]string{{"COORDNT\n",
			"DIVID\n\tDE abc MONT 10 ;\n*\n\nCOORDNT\n"}},
		wantCode: 1,
		wantOut:  "xxx <dividdata> xxx DIVID: DE(壁面の分割幅 [mm])の値 \"abc\" が数値ではありません\n",
		cNote:    "C は abc を次のキーワードとして読み ERROR parameter----DIVID: abc で終了(終了コード 1)",
	},
	{
		// DIVID の DE が NaN: 分割数が不定になる。
		name: "dividdata_DE_NaN",
		src:  fuzzSeedDir + "/tree_polygon.txt",
		replace: [][2]string{{"COORDNT\n",
			"DIVID\n\tDE NaN ;\n*\n\nCOORDNT\n"}},
		wantCode: 1,
		wantOut:  "xxx <dividdata> xxx DIVID: DE(壁面の分割幅 [mm])の値 NaN は正の有限値にしてください\n",
		cNote:    "C は NaN を読み、分割数が不定のまま続ける",
	},
	{
		// DIVID の MONT が整数でない: 旧 Go はメッセージを出して 0(形態係数を計算しない)として続けていた。
		name: "dividdata_MONT_not_integer",
		src:  fuzzSeedDir + "/tree_polygon.txt",
		replace: [][2]string{{"COORDNT\n",
			"DIVID\n\tDE 100 MONT x ;\n*\n\nCOORDNT\n"}},
		wantCode: 1,
		wantOut:  "xxx <dividdata> xxx DIVID: MONT(モンテカルロ法の射出数)の値 \"x\" が整数ではありません\n",
		cNote:    "C は x を次のキーワードとして読み ERROR parameter----DIVID: x で終了(終了コード 1)",
	},
	{
		// TVALV で -Tout を省いた: 旧 Go は buildValvControl|mcvalv.go で対の弁(nil)の Tin を参照して panic。
		name:     "ValvControl_without_Tout",
		src:      "../tests/comparison/testdata/L2_equipment/valv/valv_test.txt",
		replace:  [][2]string{{"TVALV HotValv -init 0.5 -Tout Tdhw ;", "TVALV HotValv -init 0.5 ;"}},
		wantCode: 1,
		wantOut:  "xxx <CONTRL> xxx HotValv (CONTL の TVALV HotValv: 出口温度の設定値 -Tout <スケジュール名 または 値> がありません)\n",
		cNote:    "C は NULL の対の弁を参照してセグメンテーション違反(終了コード 139)",
	},
	{
		// TVALV の弁名が SYSCMP に無い: 旧 Go は Eprint のあと nil の機器を参照して panic。
		name:     "ValvControl_unknown_name",
		src:      "../tests/comparison/testdata/L2_equipment/valv/valv_test.txt",
		replace:  [][2]string{{"TVALV HotValv -init 0.5 -Tout Tdhw ;", "TVALV NoSuchValv -Tout Tdhw ;"}},
		wantCode: 1,
		wantOut:  "xxx <CONTRL> xxx NoSuchValv (CONTL の TVALV NoSuchValv: SYSCMP にその名前の機器がありません)\n",
		cNote:    "C は同じ Eprint のあとセグメンテーション違反(終了コード 139)",
	},
	{
		// TVALV に温調弁でない機器を書いた: 旧 Go は *BOI を *VALV に型変換して panic。
		name:     "ValvControl_not_valve",
		src:      "../tests/comparison/testdata/L2_equipment/valv/valv_test.txt",
		replace:  [][2]string{{"TVALV HotValv -init 0.5 -Tout Tdhw ;", "TVALV Boiler -Tout Tdhw ;"}},
		wantCode: 1,
		wantOut:  "xxx <CONTRL> xxx Boiler (CONTL の TVALV Boiler: 温調弁(SYSCMP の -type VT)ではありません。種類=BOI)\n",
		cNote:    "C はボイラーの構造体を VALV として扱いセグメンテーション違反(終了コード 139)",
	},
	{
		// 温調弁を対にせず1つずつ定義した: 旧 Go は対の弁(nil)を参照して panic。
		name: "ValvControl_unpaired_valve",
		src:  "../tests/comparison/testdata/L2_equipment/valv/valv_test.txt",
		replace: [][2]string{{"(HotValv ColdValv) -type VT ;",
			"HotValv -type VT ;\n\tColdValv -type VT ;"}},
		wantCode: 1,
		wantOut:  "xxx <CONTRL> xxx HotValv (CONTL の TVALV HotValv: 温調弁は SYSCMP で `(HotValv 対の弁) -type VT` と2つ組で定義し、2つとも SYSPTH の経路に置いてください)\n",
		cNote:    "C は NULL の対の弁を参照してセグメンテーション違反",
	},
	{
		// 温調弁の片方を SYSPTH のどの経路にも置かなかった: 旧 Go は Valvinit|mcvalv.go で
		// 弁の経路(nil)を参照して panic。
		name:     "Valvinit_valve_not_on_path",
		src:      "../tests/comparison/testdata/L2_equipment/valv/valv_test.txt",
		replace:  [][2]string{{"> CW_Cold ColdPipe ColdValv MixPoint >", "> CW_Cold ColdPipe MixPoint >"}},
		wantCode: 1,
		wantOut:  "xxx <Valvinit> xxx Name=ColdValv 弁が SYSPTH のどの経路にも置かれていません\n",
		cNote:    "C は NULL の経路を参照してセグメンテーション違反(終了コード 139)",
	},
}

func TestEntry_InputErrors(t *testing.T) {
	for _, tc := range inputErrorCases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			_, err := fuzzEntryMem(inputErrorInput(t, tc), inputErrorCatalog(t, tc), EntryOptions{Stdout: &out})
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

// 正しい値の DIVID・TVALV は従来どおり読める(入力エラーにしない)。
func TestEntry_InputErrors_ValidInputsStillRun(t *testing.T) {
	for _, tc := range []inputErrorCase{
		{
			name: "DIVID_valid",
			src:  fuzzSeedDir + "/tree_polygon.txt",
			// MONT 0 以下は「形態係数を計算しない」の指定で、入力エラーではない
			replace: [][2]string{{"COORDNT\n", "DIVID\n\tDE 150.5 MONT -1 ;\n*\n\nCOORDNT\n"}},
		},
		{
			name: "TVALV_valid",
			src:  "../tests/comparison/testdata/L2_equipment/valv/valv_test.txt",
			replace: [][2]string{{"RUN (1/1) 1/1-1/3 ;", "RUN (1/1) 1/1-1/1 ;"},
				{"PRINT 1/1-1/3 *wd ;", "PRINT 1/1-1/1 *wd ;"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			if _, err := fuzzEntryMem(inputErrorInput(t, tc), inputErrorCatalog(t, tc), EntryOptions{Stdout: &out}); err != nil {
				t.Fatalf("Entry error = %v\nstdout:\n%s", err, out.String())
			}
		})
	}
}
