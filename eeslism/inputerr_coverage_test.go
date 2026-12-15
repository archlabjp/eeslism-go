package eeslism

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// 入力の誤りを入力エラーで止める分岐のうち、ほかのテストで一度も通っていなかったものを、
// 誤りを1つだけ入れた入力で通す回帰テスト。
//
// ケースの書き方は entry_input_error_test.go の inputErrorCase と同じ。VCFILE のデータファイルや
// PCM の物性値テーブルなど、入力ファイルの隣に置くファイルは files に書く(入力の fs.FS に置く)。
// どのケースも Entry が *PanicError でなく *ExitError を返し、終了コードと標準出力の
// メッセージが期待どおりであることを確かめる。

const (
	covBoiler    = fuzzSeedDir + "/boiler.txt"
	covSblk      = fuzzSeedDir + "/sblk_shadow.txt"
	covPolyRMP   = fuzzSeedDir + "/polygon_rmp.txt"
	covTree      = fuzzSeedDir + "/tree_polygon.txt"
	covOMVAV     = fuzzSeedDir + "/omvav.txt"
	covWindow    = fuzzSeedDir + "/window_switch.txt"
	covPV        = fuzzSeedDir + "/pv.txt"
	covCollector = fuzzSeedDir + "/collector.txt"
	covDesiccant = fuzzSeedDir + "/desiccant.txt"
	covStheat    = fuzzSeedDir + "/stheat.txt"
	covHCC       = fuzzSeedDir + "/hcc.txt"
	covVAV       = fuzzSeedDir + "/vav.txt"
	covHouse     = fuzzSeedDir + "/annual_house.txt"

	covTD        = "../tests/comparison/testdata/"
	covSunbrk    = covTD + "L2_equipment/sunbrk/sunbrk_test.txt"
	covCoordntWd = covTD + "L2_equipment/coordnt_wd/coordnt_wd_test_bdp_exs.txt"
	covPCMTable  = covTD + "L3_system/pcm_wall/pcm_wall_table_test.txt"
	covAppl      = covTD + "L1_basic/simple_room_internal_heat/simple_room_internal_heat_test.txt"
	covTwoRoom   = covTD + "L1_basic/two_room_vent/two_room_vent_test.txt"
	covPipeRoom  = covTD + "L2_equipment/pump_pipe/pipe_room_test.txt"
	covEvac      = covTD + "L2_equipment/evpcooling/evpcooling_test.txt"
	covHex       = covTD + "L2_equipment/hex/hex_test.txt"
	covVWV       = covTD + "L2_equipment/vwv/vwv_test.txt"
	covVWVPanel  = covTD + "L2_equipment/vwv_panel/vwv_panel_test.txt"
	covRMAC      = covTD + "L2_equipment/rmac/rmac_test.txt"
	covStankVptr = covTD + "L2_equipment/storage_tank/stankvptr_test.txt"
	covVcfQo     = covTD + "L2_equipment/boiler_heating/vcfile_qo_test.txt"
	covValv      = covTD + "L2_equipment/valv/valv_test.txt"
)

// covCase は inputErrorCase に、入力の fs.FS に置くファイル(files)を加えたもの。
type covCase struct {
	inputErrorCase
	files map[string]string // 入力ファイルの隣に置くファイル {名前: 中身}
}

// runCovCases は各ケースを Entry に与えて、期待する *ExitError と標準出力のメッセージを確かめる。
func runCovCases(t *testing.T, cases []covCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := fstest.MapFS{"fuzz.txt": {Data: []byte(inputErrorInput(t, tc.inputErrorCase))}}
			for name, data := range tc.files {
				in[name] = &fstest.MapFile{Data: []byte(data)}
			}
			var out strings.Builder
			err := EntryContext(context.Background(), "fuzz.txt", ".", EntryOptions{
				Stdout:    &out,
				InputFS:   in,
				CatalogFS: inputErrorCatalog(t, tc.inputErrorCase),
				Output:    NewMemOutput(),
			})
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

// covFile は eeslism/ からの相対パスのファイルを読み、replace を先頭から1回ずつ施す。
func covFile(t *testing.T, path string, replace ...[2]string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, r := range replace {
		if !strings.Contains(s, r[0]) {
			t.Fatalf("%s does not contain %q", path, r[0])
		}
		s = strings.Replace(s, r[0], r[1], 1)
	}
	return s
}

const evacCat = "EVPCOOLING evaccat N=5 Nlayer=3 Awet=0.5 Adry=0.5 hwet=30.0 hdry=25.0 ;"

// covEC は終了コード 1 の入力エラーのケース。
func covEC(name, src string, replace [][2]string, wantOut string, cNote string) covCase {
	return covCase{inputErrorCase: inputErrorCase{name: name, src: src, replace: replace, wantCode: 1, wantOut: wantOut, cNote: cNote}}
}

// covR1 は置換1つ。
func covR1(old, new string) [][2]string { return [][2]string{{old, new}} }

// ---------------- 外皮・日影(COORDNT・POLYGON・SBLK・WALL・WINDOW・PCM) ----------------
var covEnvelopeCases = []covCase{
	covEC("POLYGON_RMP_two_vertices", covPolyRMP,
		covR1("RMP 4 SouthPoly LivingRoom\n\t\t-xyz 0.0 10.0 0.0  6.0 10.0 0.0  6.0 10.0 3.0  0.0 10.0 3.0",
			"RMP 2 SouthPoly LivingRoom\n\t\t-xyz 0.0 10.0 0.0  6.0 10.0 0.0"),
		"error--**COORDNT-lp RMP SouthPoly 多角形の頂点が3つ未満です N=2",
		"C は頂点配列の外を読む(未定義動作)"),
	covEC("POLYGON_vertex_count_not_integer", covPolyRMP,
		covR1("RMP 4 SouthPoly", "RMP x SouthPoly"),
		"POLYGON RMP の頂点数 の値 x が数値として読めません", ""),
	covEC("BDP_xyz_two_values", covPolyRMP,
		covR1("-xyz 6.0 0.0 0.0 -WA", "-xyz 6.0 0.0 -WA"),
		"xxx <bdpdata> xxx BDP NorthWall -xyz の値 -WA が数値として読めません",
		"C は読めなかった値を 0 のまま続行する"),
	covEC("BDP_WH_one_value", covPolyRMP,
		covR1("-WH 6.0 3.0 ;\n\n\tRMP", "-WH 6.0 ;\n\n\tRMP"),
		"xxx <bdpdata> xxx BDP NorthWall -WH の値が足りません",
		"C は読めなかった値を 0 のまま続行する"),
	covEC("BDP_exs_unknown", covCoordntWd,
		covR1("-exs south", "-exs nosuch"),
		"BDP SouthWall -exs nosuch: EXSRF にその名前の外表面がありません",
		"C はメッセージを出して方位角・傾斜角 0 のまま続行する"),
	covEC("SBLK_value_not_number", covSblk,
		covR1("-DW 0.8 2.8", "-DW 0.8 x"),
		"SBLK HISASI Hisashi1 -DW の値 x が数値として読めません", ""),
	covEC("SBLK_value_missing", covSblk,
		covR1("-rgb 0.9 0.9 0.9 ;\n\tSBLK SODEKABE", "-rgb 0.9 0.9 ;\n\tSBLK SODEKABE"),
		"の値が足りません", ""),
	covEC("SHDSCHTB_bad_date", covTree,
		covR1("1/1-0.9-3/15", "1/1-0.9-2/30"),
		"SHDSCHTB SouthTree 1/1-0.9-2/30 月日が正しくありません",
		"C は通日に直せないまま黙って使う"),
	covEC("SHDSCHTB_ratio_out_of_range", covTree,
		covR1("1/1-0.9-3/15", "1/1-1.5-3/15"),
		"SHDSCHTB SouthTree 1/1-1.5-3/15 日射遮蔽率は 0 以上 1 以下にしてください", ""),
	covEC("SHDSCHTB_unknown_lp", covTree,
		covR1("SouthTree  1/1-0.9", "NoTree  1/1-0.9"),
		"xxx <SHDSCHTB> xxx NoTree: その名前の被受照面(日よけ・障害物・樹木・多角形)がありません",
		"C は一致しない行を黙って捨てる"),
	covEC("ROOM_rmp_unknown", covPolyRMP,
		covR1("rmp=NorthRMP", "rmp=NoRMP"),
		"Room=LivingRoom rmp=NoRMP: その名前の受照面(COORDNT・POLYGON の RMP)がありません",
		"C は一致しない名前を黙って無視し、日影面積率 0 のまま計算する"),
	covEC("ROOM_rmp_without_COORDNT", covBoiler,
		covR1("south: -E ExtWall 20.0 ;", "south: -E ExtWall 20.0 rmp=SouthRMP ;"),
		"Room=TestRoom rmp=SouthRMP: COORDNT の BDP が無いので受照面がありません", ""),
	covEC("WALL_aircollector_Kc_missing", covOMVAV,
		covR1("fcu=0.5 fcd=0.5 ", ""),
		"-R:SolarRoof 建築一体型空気集熱の熱貫流率Kc、Kdd、Kudが未定義です", ""),
	covEC("WALL_label_without_name", covSunbrk,
		covR1("-R:Roof     FPS-100", "-R     tnxt=2 FPS-100"),
		"-R tnxt=2 隣接空間への日射の分配率は 0 以上 1 以下にしてください", ""),
	covEC("WINDOW_Cidtype_not_N", covWindow,
		covR1("Glass    t=0.79", "Glass    Cidtype=X t=0.79"),
		"<WINDOW> Glass Cidtype=X 入射角特性の種類は N だけです",
		"C は計算の毎時刻に xxxxx <eebslib.c  CidType=X を出して入射角特性 0 のまま続ける"),
	covEC("PCM_ctype7_a_missing", covTD+"L3_system/pcm_wall/pcm_ctype7_test.txt",
		covR1("a=100000.0", ""),
		"name=PCMtest Ctype=7 a=-999.000000", "C は値を表示して -999 のまま計算を続ける"),
	pcmTableCase("PCM_table_value_not_number", "20.0 0.0\n22.0 abc\n",
		"xxx <PCMdata> xxx pcm_spc_table.txt: \"abc\" が数値ではありません", "C・旧 Go 版は数値として読めないところで黙って打ち切る"),
	pcmTableCase("PCM_table_not_ascending", "20.0 0.0\n22.0 1.0\n21.0 2.0\n",
		"xxx <PCMdata> xxx pcm_spc_table.txt i=2 温度データが昇順に並んでいません", "C は表示して計算を続ける"),
	pcmTableCase("PCM_table_one_row", "20.0 0.0\n",
		"xxx <PCMdata> xxx pcm_spc_table.txt テーブルの行が 1 行しかありません(2行以上必要です)", "C は配列の範囲外を読む"),
	covEC("WALL_air_collector_W3_no_Ksu", covOMVAV,
		covR1("type=A1 tra=0.8 Ksu=8.0 Ksd=4.0", "type=W3 tra=0.8 Rd=0.25 Ru=0.125"),
		"-R:SolarRoof 建築一体型空気集熱の熱貫流率Kc、Kdd、Kudが未定義です", ""),
	// ---- RESI・APPL・VENT ----
	covEC("RESI_H_bad_form", covHouse,
		covR1("H=(1,LDResi,3)", "H=(1,LDResi)"),
		"H=(1,LDResi) 書式は H=(<基準人数>,<在室率設定値名>,<作業強度設定値名>)", "旧 Go 版は No match found. と出して読み捨てていた"),
	covEC("APPL_L_bad_form", covAppl,
		covR1("L=(100,x,LightSchedule)", "L=(100,LightSchedule)"),
		"L=(100,LightSchedule) 書式は L=(<基準値>,<器具タイプ>,<照明入力設定値名>)", "旧 Go 版は No match found. と出して読み捨てていた"),
	covEC("APPL_Al_bad_form", covAppl,
		covR1("As=(50,30,ApplianceSchedule)", "As=(50,30,ApplianceSchedule) Al=(50)"),
		"Al=(50) 書式は Al=(<基準値>,<設定値名>)", "旧 Go 版は No match found. と出して読み捨てていた"),
	covEC("VENT_interroom_not_v", covTwoRoom,
		covR1("RoomA - RoomB v=Gab", "RoomA - RoomB w=Gab"),
		"w=Gab (室間相互換気の書式は <室名1> - <室名2> v=<設定値名> ;)", "C は fscanf で読み違えたまま続ける"),
}

// pcmTableCase は pcm_wall_table_test.txt を、PCM の物性値テーブル pcm_spc_table.txt を data に替えて計算する。
func pcmTableCase(name, data, wantOut, cNote string) covCase {
	c := covEC(name, covPCMTable, nil, wantOut, cNote)
	c.files = map[string]string{"pcm_spc_table.txt": data}
	return c
}

// ---------------- VCFILE ----------------
// vcfile_qo_test.txt の VCFILE データ(vcfile_qo.dat)の見出しと、12/25 1時の値
const (
	vcfQoHdr = "-qo#\n-tid h -tmid MDT -dtm 3600\n-Ndata 2\n#\nQoSrc_Qo q f  QoSrc_lim q f\n"
	vcfQoRec = "12 25  1.00\n2000.0 2750.0\n"
)

// vcfCase は vcfile_qo_test.txt を、VCFILE のデータファイル vcfile_qo.dat を data に替えて計算する。
func vcfCase(name, data, wantOut, cNote string) covCase {
	c := covEC(name, covVcfQo, nil, wantOut, cNote)
	c.files = map[string]string{"vcfile_qo.dat": data}
	return c
}

// 気象データを VCFILE で与える(GDAT に FILE w= を書かない)。wd.dat の見出しの -wdloc と項目を確かめる。
const wdItems = "Wd_T t f Wd_x x f Wd_Idn q f Wd_Isky q f\n"

func wdCase(name, wdloc, items, wantOut, cNote string) covCase {
	c := covEC(name, covVcfQo, [][2]string{
		{"vf -f vcfile_qo.dat ;", "vf -f vcfile_qo.dat ;\n\twd -f wd.dat ;"},
		{"FILE w=tokyo_3column_SI.has ;", ""},
	}, wantOut, cNote)
	c.files = map[string]string{
		"vcfile_qo.dat": vcfQoHdr + vcfQoRec,
		"wd.dat": "-wd#\n-tid h -tmid MDT -dtm 3600\n-Ndata 4\n-wdloc " + wdloc + " ;\n#\n" + items +
			"12 25  1.00\n5.0 0.004 0.0 0.0\n",
	}
	return c
}

const wdlocOK = "Tokyo Lat=35.7 Lon=139.8 Ls=135 Tgrav=15.6 DTgr=8.0 daymx=220 -Twsup 6 6 7 10 14 18 22 24 23 19 14 9"

var covVcfileCases = []covCase{
	covEC("VCFILE_f_without_file", covVcfQo, covR1("vf -f vcfile_qo.dat ;", "vf -f ;"),
		"xxx <Vcfdata> xxx Vcfile=vf (vcfileint) -f: ファイル名がありません", ""),
	vcfCase("data_not_number", vcfQoHdr+"12 25  1.00\nabc 2750.0\n",
		"xxx <Vcfinput> xxx VCFILE vf -f vcfile_qo.dat: 12/25 100 の QoSrc_Qo の値 abc が数値として読めません", "C は atof で 0 にする"),
	vcfCase("data_not_integer", strings.Replace(vcfQoHdr, "QoSrc_lim q f", "QoSrc_lim q d", 1)+"12 25  1.00\n2000.0 x\n",
		"QoSrc_lim の値 x が整数として読めません", "C は atoi で 0 にする"),
	vcfCase("data_eof_in_record", vcfQoHdr+"12 25  1.00\n2000.0\n",
		"QoSrc_lim: データがありません(ファイルの終わり)", "C は前の値のまま続ける"),
	vcfCase("data_missing_time", vcfQoHdr+vcfQoRec,
		"計算の日時 12/25 200 のデータがありません", "C は警告を出して前の時刻の値のまま続行する"),
	vcfCase("data_ends_before_period", vcfQoHdr+vcfQoRec+"end\n",
		"データが 12/25 200 の前で終わっています", "C は警告を出して前の時刻の値のまま続行する"),
	vcfCase("monthly_data_not_number", strings.Replace(vcfQoHdr, "-tid h -tmid MDT", "-tid M -tmid M", 1)+"12\nabc 2750.0\n",
		"QoSrc_Qo の値 abc が数値として読めません", ""),
	vcfCase("daily_data_not_number", strings.Replace(vcfQoHdr, "-tid h -tmid MDT", "-tid d -tmid MD", 1)+"12 25\nabc 2750.0\n",
		"QoSrc_Qo の値 abc が数値として読めません", ""),
	vcfCase("header_cat_N_not_integer", strings.Replace(vcfQoHdr, "\n#\n", "\n-cat A x\n#\n", 1)+vcfQoRec,
		"xxx <esondat> xxx -cat A: VCFILE のデータファイルの見出しの値が整数として読めません", "C は fscanf の読み損ねを検査しない"),
	vcfCase("header_cat_Nparm_not_integer", strings.Replace(vcfQoHdr, "\n#\n", "\n-cat A 1 s x\n#\n", 1)+vcfQoRec,
		"xxx <esondat> xxx -cat A: VCFILE のデータファイルの見出しの値が整数として読めません", "C は fscanf の読み損ねを検査しない"),
	vcfCase("header_cat_Ndat_not_integer", strings.Replace(vcfQoHdr, "\n#\n", "\n-cat A 1 s 1 x\n#\n", 1)+vcfQoRec,
		"xxx <esondat> xxx -cat A: VCFILE のデータファイルの見出しの値が整数として読めません", "C は fscanf の読み損ねを検査しない"),
	vcfCase("header_unknown", strings.Replace(vcfQoHdr, "\n#\n", "\n-zz\n#\n", 1)+vcfQoRec,
		"xxx <esondat> xxx -zz: VCFILE のデータファイルの見出しに不明な指定があります", "C は警告を出して読み捨てる"),
	vcfCase("item_kind_unknown", strings.Replace(vcfQoHdr, "QoSrc_Qo q f", "QoSrc_Qo z f", 1)+vcfQoRec,
		"xxx <esoint> xxx QoSrc_Qo z f: VCFILE のデータファイルの項目の種類が分かりません", "C は警告を出して続行する"),
	// ---- 気象データの VCFILE(-wdloc) ----
	wdCase("wdloc_value_not_number", "Tokyo Lat=x", wdItems,
		"xxx <wdflinit> xxx VCFILE wd.dat -wdloc Lat=x: 値が数値として読めません", "C は 0 にする"),
	wdCase("wdloc_unknown_key", "Tokyo Foo=1", wdItems,
		"xxx <wdflinit> xxx VCFILE wd.dat -wdloc Foo=1: 不明な指定です", "C は (wdflinit) と表示して続ける"),
	wdCase("wdloc_Twsup_not_number", "Tokyo -Twsup 6 x", wdItems,
		"-Twsup の 2 月の値 x が数値として読めません", "C は 0 にする"),
	wdCase("wdloc_unknown_option", "Tokyo -zz", wdItems,
		"xxx <wdflinit> xxx VCFILE wd.dat -wdloc -zz: 不明な指定です", "C は (wdflinit) と表示して続ける"),
	wdCase("wdloc_Twsup_too_few", "Tokyo -Twsup 6 6", wdItems,
		"-Twsup の月別給水温度が 2 個しかありません(12 個必要です)", ""),
	wdCase("wdloc_after_Twsup_unknown", wdlocOK+" -zz", wdItems,
		"xxx <wdflinit> xxx VCFILE wd.dat -wdloc -zz: 不明な指定です", ""),
	wdCase("wd_item_unknown", wdlocOK, strings.Replace(wdItems, "Wd_Isky", "Wd_Iskyy", 1),
		"気象データの VCFILE の項目 Wd_Iskyy は使えません", ""),
	wdCase("wd_item_name_not_Wd", wdlocOK, strings.Replace(wdItems, "Wd_Isky", "Wx_Isky", 1),
		"気象データの VCFILE の項目 Wx_Isky は使えません(名前は Wd だけです)", ""),
}

// ---------------- データセット・スケジュール・GDAT ----------------
var covScheduleCases = []covCase{
	covEC("GDAT_periodic_bad_day", covBoiler,
		covR1("RUN (1/1) 1/1-1/1 ;", "RUN (1/1) 1/1-1/1 -periodic 1-1 ;"),
		"-periodic 1-1: 周期定常計算の日は -periodic 月/日 と書いてください", ""),
	covEC("GDAT_month_too_many_digits", covBoiler,
		covR1("RUN (1/1) 1/1-1/1 ;", "RUN (1/1) 1/1-99999999999999999999/1 ;"),
		"xxx <Gdata> xxx RUN 1073741824/1: 月は 1〜12 で指定してください", "C は sscanf で桁あふれした値を使う"),
	covEC("SCHTB_ssn_empty", covHouse,
		covR1("%s -ssn\tWinter\t\t11/4-4/21 ;", "%s -ssn ;"),
		"xxx <Schtable> xxx -ssn  ;: 季節名がありません", ""),
	covEC("SCHTB_ssn_bad_start", covHouse,
		covR1("11/4-4/21", "13/4-4/21"),
		"xxx <Schtable> xxx -ssn Winter 13/4-4/21: 13/4: 月は 1〜12 で指定してください", ""),
	covEC("SCHTB_v_empty", covHouse,
		covR1("%s -wkd  Weekday", "%s -v ;\n\t%s -wkd  Weekday"),
		"xxx <Schtable> xxx -v  ;: 設定値名がありません", ""),
	covEC("SCHTB_s_empty", covHouse,
		covR1("%s -s    WSCH     001-(N)-800 801-(D)-1700 1701-(N)-2400 ;", "%s -s ;"),
		"xxx <Schtable> xxx -s  ;: 切替設定名がありません", "C は ; を切替設定名として読む"),
	covEC("SCHNM_empty", covHouse,
		covR1("%sn -v\tLDResi", "%sn -v ;\n%sn -v\tLDResi"),
		"xxx <Schdata> xxx -v ;: 設定値名・切替設定名がありません", "C は ; を名前として読み進める"),
	{inputErrorCase: inputErrorCase{name: "dayweek_bad_weekday", src: covBoiler,
		catalog:  [][2]string{{"dayweek.efl", "1/1=Mon\x001/1=Monday"}},
		wantCode: 1, wantOut: "xxx <Dayweek> xxx dayweek.efl の1行目 1/1=Monday: 曜日名は Mon Tue Wed Thu Fri Sat Sun Hol のいずれかです",
		cNote: "C は見つからない曜日名を黙って Mon とする"}},
	{inputErrorCase: inputErrorCase{name: "dayweek_bad_start_date", src: covBoiler,
		catalog:  [][2]string{{"dayweek.efl", "1/1=Mon\x002/30=Mon"}},
		wantCode: 1, wantOut: "xxx <Dayweek> xxx dayweek.efl の1行目 2/30"}},
	{inputErrorCase: inputErrorCase{name: "dayweek_no_start", src: covBoiler,
		catalog:  [][2]string{{"dayweek.efl", "1/1=Mon\x00start"}},
		wantCode: 1, wantOut: "xxx <Dayweek> xxx dayweek.efl の1行目: 月/日=曜日名 と書いてください",
		cNote: "C は1行目を無条件に信頼し、読めなければ未初期化の月日で落ちる"}},
	{inputErrorCase: inputErrorCase{name: "dayweek_bad_holiday", src: covBoiler,
		catalog:  [][2]string{{"dayweek.efl", "2/11\x002/30"}},
		wantCode: 1, wantOut: "xxx <Dayweek> xxx dayweek.efl の祝日 2/30"}},
	covEC("wbmlist_without_file_name", covHouse,
		covR1("\nWALL\n\t-E:Exwall", "\nwbmlist=\n\n;\nWALL\n\t-E:Exwall"),
		"xxx <eespre> xxx wbmlist=: 壁体材料リストは wbmlist=<ファイル名> ; と書いてください", "C は wbmlist= の次の語を ; とみなして読み捨てる"),
	// 前処理は論理行(`;`・`*` まで)ごとに改行を入れるので、wbmlist= の後ろに改行が来るのは入力の最後だけ
	covEC("wbmlist_at_end_of_input", covBoiler,
		covR1("2200 ;\n*\n*\n", "2200 ;\n*\n*\nwbmlist=wbmlist.efl\n"),
		"xxx <eespre> xxx wbmlist=wbmlist.efl: 壁体材料リストは wbmlist=<ファイル名> ; と書いてください", "C は次の語(EOF)を ; とみなす"),
	{inputErrorCase: inputErrorCase{name: "HASP_first_line_bad", src: covBoiler,
		catalog:  [][2]string{{"tokyo_3column_SI.has", "35.652832\x00abcdefghi"}},
		wantCode: 1, wantOut: "xxx <hspwdread> xxx tokyo_3column_SI.has: 気象データの1行目(地名 緯度 経度 標準子午線 と数値3つ)が読めません",
		cNote: "C は fscanf の結果を見ず、緯度・経度 0 のまま太陽位置を計算する"}},
}

// ---------------- SYSCMP・SYSPTH・CONTL ----------------
var covSystemCases = []covCase{
	covEC("SYSCMP_type_unknown", covBoiler,
		covR1("\tBoiler -c testboi ;\n", "\tBoiler -c testboi ;\n\tFoo -type ZZ ;\n"),
		"Name=Foo -type ZZ: SYSCMP の -type に書けない種類です", "C は警告を出して続行する"),
	covEC("SYSCMP_CW_redefined", covHex,
		covR1("CW_Hot -type FLI -V t=Twsup * ;", "CW_Hot -type FLI -V t=Twsup * ;\n\t_CW -type FLI -V t=20 * ;"),
		"Name=_CW: 組込みの要素 _CW と同じ名前です", "C はその行の指定を捨てて黙って続ける"),
	covEC("SYSCMP_room_with_catalog", covBoiler,
		covR1("\tBoiler -c testboi ;\n", "\tBoiler -c testboi ;\n\tTestRoom -c testboi ;\n"),
		"Name=TestRoom: 室(ROOM)と同じ名前の要素です", "C はその行の指定を捨てて黙って続ける"),
	covEC("SYSCMP_PV_unknown_key", covPV,
		covR1("PVcap=4000", "PVcap=4000 Foo=3"),
		"Name=PVmodule1 Foo=3: 不明な指定です(書けるのは Ac= PVcap= Area= だけです)", "C は黙って読み捨てる"),
	covEC("SYSPTH_sys_two_chars", covBoiler,
		covR1("-sys A -f W", "-sys AB -f W"),
		"HeatingPath -sys AB: システムの分類は1文字で書いてください", ""),
	covEC("SYSPTH_fluid_unknown", covBoiler,
		covR1("-sys A -f W", "-sys A -f X"),
		"HeatingPath -f X: 流体の種類は W・A・a のどれかにしてください", "C は比熱 -9999 の流体として計算する"),
	covEC("SYSPTH_flow_unknown_name", covBoiler,
		covR1("> (0.05) Boiler >", "> (NoSuchFlow) Boiler >"),
		"流量 (NoSuchFlow) / [NoSuchFlow]: 数値でも、設定値スケジュール・変数の名前でもありません", "C は envptr のメッセージのあと NULL のまま続行する"),
	covEC("SYSPTH_stank_batch_port", covStankVptr,
		covR1("> (0.05) Boiler Tank[C] >", "> (0.05) Boiler Tank[Z]/ChargeSchedule >"),
		"xxx <Pathdata> xxx ChargePath Tank/ChargeSchedule: 蓄熱槽のバッチ運転を指定する流入出口[記号]が槽の -S の指定と合いません",
		"C はバッチ運転の切替が結び付かないまま続ける"),
	covEC("SYSPTH_FLI_midpath", covDesiccant,
		covR1("> (0.05) _OA Desiccant SupplyFan TestRoom >", "> (0.05) Desiccant _OA SupplyFan TestRoom >"),
		"(流入境界 FLI は経路の先頭にしか置けません)", "C は警告を出して入口の無いまま続行する"),
	covEC("SYSPTH_port_id_unknown", covHex,
		covR1("HeatExchanger[H]", "HeatExchanger[Z]"),
		"(識別記号 [Z] を確かめてください)", "C は警告を出して出口の無いまま続行する"),
	covEC("SYSPTH_air_equipment_on_water_path", covVWV,
		[][2]string{{"\tVWVUnit -c vwvcat", "\tFan2 -c testfan ;\n\tVWVUnit -c vwvcat"},
			{"> (0.01) Boiler VWVUnit HeatingCoil >", "> (0.01) Boiler Fan2 VWVUnit HeatingCoil >"}},
		"(経路の流体 -f と機器の種類が合っているか確かめてください)", ""),
	covEC("SYSPTH_OA_at_head_of_water_path", covVWV,
		covR1("> (0.01) Boiler VWVUnit HeatingCoil >", "> (0.01) _OA Boiler VWVUnit HeatingCoil >"),
		"xxx Pathdata <pelmco> xxx _OA: 経路の流体に合う _OA の出口がありません",
		"C は警告を出して出口の無いまま続行する"),
	covEC("CONTL_LOAD_e_without_name", covBoiler,
		covR1("LOAD -e Boiler Boiler_Tout=45 ;", "LOAD -e Boiler_Tout=45 ;"),
		"LOAD -e Boiler_Tout=45: -e の後ろに負荷計算をする機器の名前を書いてください", ""),
	covEC("CONTL_LOAD_without_setting", covBoiler,
		covR1("LOAD -e Boiler Boiler_Tout=45 ;", "LOAD -e Boiler ;"),
		"LOAD: LOAD の後ろに負荷計算の設定式 <機器名>_<変数>=<値> がありません", "C は LOAD を黙って捨てる"),
	covEC("CONTL_if_right_unresolved", covBoiler,
		covR1("LOAD -e Boiler Boiler_Tout=45 ;", "LOAD -e Boiler Boiler_Tout=45 ;\n\tif (Ta > NoSuchVar) HeatingPath=OFF ;"),
		"条件式の右辺 NoSuchVar が解決できません", "C は NULL を入れたまま続行する"),
	covEC("CONTL_boiler_has_no_var", covBoiler,
		covR1("LOAD -e Boiler Boiler_Tout=45 ;", "LOAD -e Boiler Boiler_Tout=45 ;\n\tif (Boiler_zz > 0) HeatingPath=OFF ;"),
		"機器 Boiler (BOI) には変数 zz がありません", "C は CONTL と機器名を出して続行する"),
	covEC("CONTL_plist_assigned", covTD+"L2_equipment/boiler_heating/pathvptr_plist_test.txt",
		covR1("P3=ON ;", "P3=ON ;\n\tBoi1:L1=OFF ;"),
		"xxx <Contrldata> xxx  Boi1:L1 は制御で代入できない変数です", "C は左辺で失敗し、未初期化の Ctlst を残して実行時に落ちる"),
	covEC("CONTL_stank_layer_out_of_range", covStankVptr,
		covR1("Tank_Ts_2 > 90", "Tank_Ts_9 > 90"),
		"xxx <ctifdecode> xxx Tank_Ts_9 > 90: 条件式の左辺 Tank_Ts_9 の名前が解決できません", "C は atoi で読めた層番号のまま範囲外を読む"),
	covEC("CONTL_TVALV_unknown_option", covValv,
		covR1("TVALV HotValv -init 0.5 -Tout Tdhw ;", "TVALV HotValv -init 0.5\n\t\t-zz Tdhw ;"),
		"TVALV HotValv -zz: 不明な指定です(書けるのは -init と -Tout だけです)", "C は黙って読み捨てる"),
}

// ---------------- 機器 ----------------
var covEquipCases = []covCase{
	covEC("PUMP_type_not_in_list", covPipeRoom,
		covR1("PUMP circpump type=C", "PUMP circpump type=ZZ"),
		"PUMP circpump: type=ZZ は pumpfanlst.efl にありません(書ける型: ", ""),
	covEC("FAN_type_P", covCollector,
		covR1("FAN testfan type=C Go=100.0 Wo=100", "FAN testfan type=P"),
		"FAN testfan: type=P(太陽電池駆動)は PUMP だけで使えます", ""),
}

var covEquipCases2 = []covCase{
	covEC("PUMP_Go_missing", covPipeRoom, covR1("type=C Go=0.01 ", "type=C "),
		"PUMP circpump: Go がありません", "C は -999 のまま計算する"),
	covEC("PUMP_Wo_missing", covPipeRoom, covR1("Wo=100 qef=0.1", "qef=0.1"),
		"PUMP circpump: Wo がありません", "C は -999 のまま計算する"),
	covEC("PIPE_room_unknown", covPipeRoom, covR1("SupplyPipe -c pipecat -L 10 -room TestRoom", "SupplyPipe -c pipecat -L 10 -room NoRoom"),
		"SupplyPipe: -room NoRoom が ROOM にありません", ""),
	covEC("PIPE_Ko_missing", covPipeRoom, covR1("PIPE pipecat Ko=0.5 ;", "PIPE pipecat ;"),
		"PIPE pipecat: Ko がありません", ""),
	covEC("PIPE_L_missing", covPipeRoom, covR1("SupplyPipe -c pipecat -L 10 ", "SupplyPipe -c pipecat "),
		"SupplyPipe: 長さがありません", ""),
	covEC("EVAC_Awet_bad", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Nlayer=3 Awet=x Adry=0.5 hwet=30.0 hdry=25.0 ;"), "Awet=x", "C は atof で 0 にする"),
	covEC("EVAC_Adry_bad", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Nlayer=3 Awet=0.5 Adry=x hwet=30.0 hdry=25.0 ;"), "Adry=x", "C は atof で 0 にする"),
	covEC("EVAC_hwet_bad", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Nlayer=3 Awet=0.5 Adry=0.5 hwet=x hdry=25.0 ;"), "hwet=x", "C は atof で 0 にする"),
	covEC("EVAC_hdry_bad", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Nlayer=3 Awet=0.5 Adry=0.5 hwet=30.0 hdry=x ;"), "hdry=x", "C は atof で 0 にする"),
	covEC("EVAC_Nlayer_bad", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Nlayer=x Awet=0.5 Adry=0.5 hwet=30.0 hdry=25.0 ;"), "Nlayer=x", "C は atoi で 0 にする"),
	covEC("EVAC_N_missing", covEvac, covR1(evacCat, "EVPCOOLING evaccat Nlayer=3 Awet=0.5 Adry=0.5 hwet=30.0 hdry=25.0 ;"), "EVPCOOLING evaccat: N がありません", "C は -999 のまま計算する"),
	covEC("EVAC_Adry_missing", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Nlayer=3 Awet=0.5 hwet=30.0 hdry=25.0 ;"), "EVPCOOLING evaccat: Adry がありません", "C は -999 のまま計算する"),
	covEC("EVAC_Awet_missing", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Nlayer=3 Adry=0.5 hwet=30.0 hdry=25.0 ;"), "EVPCOOLING evaccat: Awet がありません", "C は -999 のまま計算する"),
	covEC("EVAC_hdry_missing", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Awet=0.5 Adry=0.5 hwet=30.0 ;"), "EVPCOOLING evaccat: hdry がありません", "C は -999 のまま計算する"),
	covEC("EVAC_hwet_missing", covEvac, covR1(evacCat, "EVPCOOLING evaccat N=5 Awet=0.5 Adry=0.5 hdry=25.0 ;"), "EVPCOOLING evaccat: hwet がありません", "C は -999 のまま計算する"),
	covEC("RMAC_unknown_key", covRMAC, covR1("COPh=4.0", "COPh=4.0 Foo=1"), "Foo=1", "C は表示して読み捨てる"),
	covEC("RMACD_unknown_key", covVAV, covR1("Gi=0.262", "Zz=0.262"), "Zz=0.262", "C は表示して読み捨てる"),
	covEC("RMACD_not_key_value", covVAV, covR1("Qh=2500", "Qh2500"), "Qh2500", "C は表示して読み捨てる"),
	covEC("HEX_eff_negative", covHex, covR1("eff=0.7", "eff=-0.5"), "HEX hexcat: eff=-0.5 は使えません", ""),
	covEC("OMVAV_Gmax_bad", covOMVAV, covR1("Gmax=0.3", "Gmax=x"), "Gmax=x", ""),
	covEC("OMVAV_Gmin_bad", covOMVAV, covR1("Gmin=0.05", "Gmin=x"), "Gmin=x", ""),
	covEC("REFA_m_two_chars", covHCC, covR1("m=C Qo=10000", "m=CH Qo=10000"), "m=CH", ""),
	covEC("STHEAT_value_bad", covStheat, covR1("Q=2000", "Q=x"), "Q=x", "C は atof で 0 にする"),
	covEC("DESICCANT_Uad_missing", covDesiccant, covR1("Uad=2.0 ", ""), "DESICCANT desicat: Uad がありません", ""),
	covEC("STANK_Vol_missing", covStankVptr, covR1("Vol=0.3 ", ""), "STANK testtank: Vol がありません", ""),
	covEC("VAV_Gmin_missing", covVAV, covR1("Gmin=0.01 ", ""), "VAV vavcat: Gmin がありません", ""),
	covEC("VWV_panel_dTset_missing", covVWVPanel, covR1(" dTset=10", ""), "VWV vwvcat: dTset", ""),
	covEC("PV_KHD_negative", covPV, covR1("KHD=0.97", "KHD=-0.5"), "PV PV1: KHD=-0.5 は使えません", ""),
	covEC("PV_apmax_positive", covPV, covR1("apmax=-0.01", "apmax=0.01"), "PV PV1: apmax=0.01 は使えません", ""),
	covEC("PV_InstallType_missing", covPV, covR1(" InstallType=A", ""), "PV PV1: InstallType がありません", ""),
	covEC("PV_PVcap_missing", covPV, covR1("PVcap=4000 ", ""), "PVmodule1: PVcap がありません", ""),
	covEC("PV_Area_negative", covPV, covR1("Area=20", "Area=-5"), "PVmodule1: Area=-5 は使えません(0 以上の値)", ""),
	covEC("COL_exs_unknown", covCollector, covR1("CollectorA -c SolarCollector -exs CollSurf", "CollectorA -c SolarCollector -exs NoSurf"),
		"CollectorA: -exs NoSurf が EXSRF にありません", "C は NULL を参照して落ちる"),
	covEC("COL_b0_missing", covCollector, covR1("b0=0.78 ", ""), "COL SolarCollector: b0 がありません", ""),
	covEC("COL_b1_missing", covCollector, covR1("b1=5.0 ", ""), "COL SolarCollector: b1 がありません", ""),
	covEC("COL_Ac_missing", covCollector, covR1("Ac=5.0 ", ""), "CollectorA: 集熱面積 Ac がありません", ""),
	covEC("COL_Ac_negative", covCollector, covR1("Ac=5.0 ", "Ac=-5.0 "), "COL SolarCollector: Ac=-5 は使えません", ""),
}

func TestEntry_InputErrCoverage(t *testing.T) {
	t.Run("envelope", func(t *testing.T) { runCovCases(t, covEnvelopeCases) })
	t.Run("vcfile", func(t *testing.T) { runCovCases(t, covVcfileCases) })
	t.Run("schedule", func(t *testing.T) { runCovCases(t, covScheduleCases) })
	t.Run("system", func(t *testing.T) { runCovCases(t, covSystemCases) })
	t.Run("equipment", func(t *testing.T) { runCovCases(t, covEquipCases) })
	t.Run("equipment2", func(t *testing.T) { runCovCases(t, covEquipCases2) })
}

// Building(Run)経路でだけ届く入力エラー。テキストから ParseBuilding で作った Building を
// JSON にして誤りを1つだけ入れ(jsonReplace)、Run で計算する。InputFS は渡さない
// (Building に無い参照ファイルは見つからない扱い)。
func TestRun_InputErrCoverage(t *testing.T) {
	for _, tc := range []struct {
		name        string
		src         string
		jsonReplace [][2]string
		wantOut     string
		cNote       string
	}{
		{
			// PCMTables に無い物性値テーブルを、ファイルの読み先(InputFS)が無いまま参照した
			name:    "PCM_table_without_inputFS",
			src:     covPCMTable,
			wantOut: "xxx <PCMdata> xxx xxxx file not found pcm_spc_table.txt xxxx",
			cNote:   "C はメッセージを出して、テーブルの無いまま計算を続ける",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b0, err := ParseBuilding(strings.NewReader(covFile(t, tc.src)), EntryOptions{CatalogFS: fuzzCatalog(t)})
			if err != nil {
				t.Fatalf("ParseBuilding: %v", err)
			}
			j, err := json.Marshal(b0)
			if err != nil {
				t.Fatal(err)
			}
			js := string(j)
			for _, r := range tc.jsonReplace {
				if !strings.Contains(js, r[0]) {
					t.Fatalf("Building JSON does not contain %q", r[0])
				}
				js = strings.Replace(js, r[0], r[1], 1)
			}
			var b Building
			if err := json.Unmarshal([]byte(js), &b); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			err = Run(context.Background(), &b, EntryOptions{Stdout: &out, CatalogFS: fuzzCatalog(t), Output: NewMemOutput()})
			var pe *PanicError
			if errors.As(err, &pe) {
				t.Fatalf("Run returned *PanicError: %v", pe)
			}
			var ee *ExitError
			if !errors.As(err, &ee) {
				t.Fatalf("Run error = %v, want *ExitError(1)\nstdout:\n%s", err, out.String())
			}
			if ee.Code != 1 {
				t.Errorf("ExitError.Code = %d, want 1", ee.Code)
			}
			if !strings.Contains(out.String(), tc.wantOut) {
				t.Errorf("stdout does not contain %q:\n%s", tc.wantOut, out.String())
			}
		})
	}
}
