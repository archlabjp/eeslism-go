package eeslism

import (
	"errors"
	"strings"
	"testing"
)

// 外皮(WALL・wbmlist・WINDOW・SUNBRK・EXSRF・PCM)と室・発熱・換気(ROOM・RESI・APPL・VENT)の
// 入力の誤りを、黙って読み捨てたり警告して続けたりせず入力エラーで止めることの回帰テスト。
// ケースの書き方は entry_input_error_test.go の inputErrorCase と同じ。

// captureMsgExit は f を実行して標準出力に出たメッセージと、eeslismExit による *ExitError を返す。
// f が正常に戻れば ExitError は nil。
func captureMsgExit(t *testing.T, f func(o msgOut)) (out string, ee *ExitError) {
	t.Helper()
	var sb strings.Builder
	ee = catchExitError(t, func() { f(msgOut{Stdout: &sb}) })
	return sb.String(), ee
}

const (
	envSunbrk  = "../tests/comparison/testdata/L2_equipment/sunbrk/sunbrk_test.txt"
	envColl    = "../tests/comparison/testdata/L2_equipment/solar_collector/solar_collector_test.txt"
	envPCMWall = "../tests/comparison/testdata/L3_system/pcm_wall/pcm_wall_test.txt"
	envComfort = "../tests/comparison/testdata/L2_equipment/comfort/comfort_test.txt"
	envAppl    = "../tests/comparison/testdata/L1_basic/simple_room_internal_heat/simple_room_internal_heat_test.txt"
	envVent    = fuzzSeedDir + "/room_schedule.txt"
	envHouse   = fuzzSeedDir + "/annual_house.txt"
	envOMVAV   = fuzzSeedDir + "/omvav.txt"
)

// wbmlist.efl の RC の行(カタログの書き換えに使う)
const wbmRC = "\nRC\t1.600E+00\t1.896E+03"

var envelopeInputErrorCases = []inputErrorCase{
	// ---- WALL ----
	{name: "wall_unknown_key", src: envSunbrk,
		replace:  [][2]string{{"-E:ExtWall  RC-150", "-E:ExtWall  Kpm=0.05 RC-150"}},
		wantCode: 1, wantOut: "xxx <Walldata> xxx -E:ExtWall Kpm=0.05 不明なキーです",
		cNote: "C は黙って読み捨てる"},
	{name: "wall_bad_part_code", src: envSunbrk,
		replace:  [][2]string{{"-E:ExtWall  RC-150", "-X:ExtWall  RC-150"}},
		wantCode: 1, wantOut: "-X:ExtWall 部位コード X は E R F i c f のいずれかにしてください",
		cNote: "C は部位コードを確かめない"},
	{name: "wall_part_without_colon", src: envSunbrk,
		replace:  [][2]string{{"-E:ExtWall  RC-150", "-EExtWall  RC-150"}},
		wantCode: 1, wantOut: "-EExtWall 部位・壁体名は -<部位コード> または -<部位コード>:<壁体名> と書いてください"},
	{name: "wall_duplicate_name", src: envSunbrk,
		replace:  [][2]string{{"-R:Roof     FPS-100 GPB-12 ;", "-R:Roof     FPS-100 GPB-12 ;\n\t-R:Roof FPS-100 ;"}},
		wantCode: 1, wantOut: "-R:Roof 同じ部位・壁体名が2回定義されています",
		cNote: "C は先の定義を使い、後の定義は使われない"},
	{name: "wall_tnxt_out_of_range", src: envSunbrk,
		replace:  [][2]string{{"-R:Roof     FPS-100", "-R:Roof     tnxt=2 FPS-100"}},
		wantCode: 1, wantOut: "-R:Roof tnxt=2 隣接空間への日射の分配率は 0 以上 1 以下にしてください"},
	{name: "wbmlist_duplicate_code", src: envSunbrk,
		catalog:  [][2]string{{"wbmlist.efl", wbmRC + "\x00" + wbmRC + "\t!\n" + wbmRC[1:]}},
		wantCode: 1, wantOut: "wbmlist.efl duplicate code=<RC>",
		cNote: "C は先の定義を使い、後の定義は使われない"},
	{name: "wbmlist_cond_not_number", src: envSunbrk,
		catalog:  [][2]string{{"wbmlist.efl", wbmRC + "\x00\nRC\t1,600E+00\t1.896E+03"}},
		wantCode: 1, wantOut: "wbmlist.efl Cond error: code=<RC> 熱伝導率 \"1,600E+00\" が数値ではありません",
		cNote: "C は atof で 1 と読む"},
	{name: "wbmlist_cro_not_number", src: envSunbrk,
		catalog:  [][2]string{{"wbmlist.efl", wbmRC + "\x00\nRC\t1.600E+00\tx1.896E+03"}},
		wantCode: 1, wantOut: "wbmlist.efl Cro error: code=<RC> 容積比熱 \"x1.896E+03\" が数値ではありません"},
	{name: "wbmlist_short_line", src: envSunbrk,
		catalog:  [][2]string{{"wbmlist.efl", wbmRC + "\x00\nRC\t1.600E+00"}},
		wantCode: 1, wantOut: "は <材料コード> <熱伝導率> <容積比熱> の3欄を書いてください",
		cNote: "旧 Go は範囲外参照で panic"},
	{name: "collector_wall_without_Ku_Kd", src: envOMVAV,
		replace:  [][2]string{{"Ksu=8.0 Ksd=4.0 ", ""}},
		wantCode: 1, wantOut: "-R:SolarRoof 建築一体型空気集熱の熱貫流率Ku、Kdが未定義です",
		cNote: "C は警告して続ける"},
	{name: "collector_wall_without_P", src: envOMVAV,
		replace:  [][2]string{{"FPS-100 <C> GPB-12 type=A1", "FPS-100 GPB-12 type=A1"}},
		wantCode: 1, wantOut: "-R:SolarRoof 建築一体型空気集熱の空気流通層<P>が未定義です"},

	// ---- WINDOW ----
	{name: "window_unknown_key", src: envSunbrk,
		replace:  [][2]string{{"t=0.65 B=0.15 R=0.50 ;", "t=0.65 B=0.15 R=0.50 sunbrk=SouthShade ;"}},
		wantCode: 1, wantOut: "SouthWindow sunbrk=SouthShade 不明なキーです",
		cNote: "C は黙って読み捨てる"},
	{name: "window_duplicate_name", src: envSunbrk,
		replace:  [][2]string{{"\tEastWindow\n", "\tSouthWindow\n"}},
		wantCode: 1, wantOut: "WindowName Already Defined  (SouthWindow)"},

	// ---- SUNBRK ----
	{name: "sunbrk_invalid_type", src: envSunbrk,
		replace:  [][2]string{{"type=H\n", "type=Q\n"}},
		wantCode: 1, wantOut: "SouthShade `Q` is invalid",
		cNote: "C は警告して直前のタイプのまま続ける"},
	{name: "sunbrk_dims_mismatch", src: envSunbrk,
		replace:  [][2]string{{"D=0.8 T=0.2 L=0.1 R=0.1 ;", "D=0.8 T=0.2 L=0.1 R=0.1 B=0.0 ;"}},
		wantCode: 1, wantOut: "SouthShade  type=1 HWDTLRB",
		cNote: "C は警告して続ける"},
	{name: "sunbrk_type_missing", src: envSunbrk,
		replace:  [][2]string{{"\t\ttype=H\n", ""}},
		wantCode: 1, wantOut: "SouthShade type= がありません",
		cNote: "C はタイプ 0 のまま続ける"},

	// ---- EXSRF ----
	{name: "exsrf_unknown_key", src: envColl,
		replace:  [][2]string{{"CollSurf a=0.0 ;", "CollSurf a=0.0 w=30.0 ;"}},
		wantCode: 1, wantOut: "CollSurf w=30.0 不明なキーです(a= t= r= Z= d= alo= のいずれか)",
		cNote: "C は黙って読み捨てる"},
	{name: "exsrf_relative_azimuth_unknown", src: envSunbrk,
		replace:  [][2]string{{"north a=180.0 ;", "north a=southX+180 ;"}},
		wantCode: 1, wantOut: "方位角は数値か、先に定義した外表面名",
		cNote: "C は見つからない名前を読み飛ばす"},
	{name: "exsrf_azimuth_comma", src: envSunbrk,
		replace:  [][2]string{{"north a=180.0 ;", "north a=180,0 ;"}},
		wantCode: 1, wantOut: "方位角は数値か、先に定義した外表面名"},
	{name: "exsrf_ground_reflectance_comma", src: envSunbrk,
		replace:  [][2]string{{"\tr=0.2 ;", "\tr=0,2 ;"}},
		wantCode: 1, wantOut: "地面の日射反射率は 0 以上 1 以下の数値にしてください",
		cNote: "C は標準エラー出力に出して続ける"},
	{name: "exsrf_global_line_unknown_token", src: envSunbrk,
		replace:  [][2]string{{"\tr=0.2 ;", "\tr=0.2 south ;"}},
		wantCode: 1, wantOut: "全体の設定の行には alo= と r= だけを書いてください"},

	// ---- PCM ----
	{name: "pcm_value_comma", src: envPCMWall,
		replace:  [][2]string{{"Ts=22", "Ts=22,0"}},
		wantCode: 1, wantOut: "name=PCMtest Ts=22,0 値が数値ではありません",
		cNote: "C は atof で 22 と読む"},
	{name: "pcm_unknown_key", src: envPCMWall,
		replace:  [][2]string{{"DivTemp=10", "DivTemp=10 nWieght=0.1"}},
		wantCode: 1, wantOut: "name=PCMtest nWieght=0.1 不明なキーです"},
	{name: "pcm_unknown_flag", src: envPCMWall,
		replace:  [][2]string{{"-iterate", "-iterat"}},
		wantCode: 1, wantOut: "name=PCMtest -iterat 不明な指定です"},
	{name: "pcm_bad_table_kind", src: envPCMWall,
		replace:  [][2]string{{"DivTemp=10", "DivTemp=10 table=x"}},
		wantCode: 1, wantOut: "name=PCMtest table=x table= は e(エンタルピー"},
	{name: "pcm_ctype_out_of_range", src: envPCMWall,
		replace:  [][2]string{{"DivTemp=10", "DivTemp=10 Ctype=8"}},
		wantCode: 1, wantOut: "name=PCMtest Ctype=8 特性曲線番号は 0〜7 にしてください"},
	{name: "pcm_required_missing", src: envPCMWall,
		replace:  [][2]string{{"Crol=1364000", ""}},
		wantCode: 1, wantOut: "Condl Conds Crol Cros Tl Ts は必須です",
		cNote: "C は警告して -999 のまま続ける"},
	{name: "pcm_table_file_missing", src: envPCMWall,
		replace:  [][2]string{{"DivTemp=10", "DivTemp=10 Ctype=0 spcheattable=nosuch_table.txt table=e"}},
		wantCode: 1, wantOut: "xxxx file not found"},

	// ---- ROOM ----
	{name: "room_unknown_key", src: envSunbrk,
		replace:  [][2]string{{"LivingRoom  Vol=80.0", "LivingRoom  Vol=80.0 Vl=3"}},
		wantCode: 1, wantOut: "Room=LivingRoom s=Vl=3 室の不明なキーです",
		cNote: "C は黙って読み捨てる"},
	{name: "room_unknown_word", src: envSunbrk,
		replace:  [][2]string{{"\t\talc=4.6\n", "\t\talc=4.6 ExtWall\n"}},
		wantCode: 1, wantOut: "Room=LivingRoom s=ExtWall 不明な語です"},
	{name: "room_area_comma", src: envSunbrk,
		replace:  [][2]string{{"north: -E ExtWall 16.0 ;", "north: -E ExtWall 16,0 ;"}},
		wantCode: 1, wantOut: "Room=LivingRoom s=16,0 面積が数値ではありません",
		cNote: "C は atof で 16 と読む"},
	{name: "room_area_product_bad", src: envSunbrk,
		replace:  [][2]string{{"north: -E ExtWall 16.0 ;", "north: -E ExtWall 4*4x ;"}},
		wantCode: 1, wantOut: "Room=LivingRoom s=4*4x 面積は <幅>*<高さ> の数値で書いてください"},
	{name: "room_duplicate_name", src: envSunbrk,
		replace:  [][2]string{{"\t! 南向きリビング\n", "\tLivingRoom  Vol=10.0\n\t\tsouth: -E ExtWall 1.0 ;\n\t*\n"}},
		wantCode: 1, wantOut: "LivingRoom"},
	{name: "room_part_unknown_key", src: envSunbrk,
		replace:  [][2]string{{"north: -E ExtWall 16.0 ;", "north: -E ExtWall xx=1 16.0 ;"}},
		wantCode: 1, wantOut: "Room=LivingRoom ble=E s=xx=1 部位の不明なキーです"},
	{name: "room_tnxt_out_of_range", src: envSunbrk,
		replace:  [][2]string{{"north: -E ExtWall 16.0 ;", "north: -E ExtWall tnxt=1.5 16.0 ;"}},
		wantCode: 1, wantOut: "Room=LivingRoom s=tnxt=1.5 隣接空間への日射の分配率は 0 以上 1 以下にしてください"},
	{name: "room_tnxt_without_neighbor", src: envSunbrk,
		replace:  [][2]string{{"north: -E ExtWall 16.0 ;", "north: -E ExtWall tnxt=0.5 16.0 ;"}},
		wantCode: 1, wantOut: "Room=LivingRoom ble=E tnxt=0.5 隣室の無い部位に隣接空間への日射の分配率を指定しています",
		cNote: "旧 Go は Rmrdshfc で範囲外参照の panic"},
	{name: "room_shared_wall_one_side", src: envHouse,
		replace:  [][2]string{{"i=LD2Kmcl\ttnxt=1.0", "i=LD2KmclZ\ttnxt=1.0"}},
		wantCode: 1, wantOut: "共用内壁が片側しか定義されていません",
		cNote: "C は表示して続ける"},

	// ---- RESI / APPL ----
	{name: "resi_comfrt_format", src: envComfort,
		replace:  [][2]string{{"comfrt=(MetSchedule,CloSchedule,VelSchedule)", "comfrt=(MetSchedule,CloSchedule)"}},
		wantCode: 1, wantOut: "書式は comfrt=(<代謝率設定値名>,<着衣量設定値名>,<室内風速設定値名>",
		cNote: "C は No match found. と出して続ける"},
	{name: "resi_unknown_key", src: envComfort,
		replace:  [][2]string{{"TestRoom  comfrt=(", "TestRoom  N=2 comfrt=("}},
		wantCode: 1, wantOut: "N=2 不明なキーです(H= か comfrt=)"},
	{name: "resi_work_level_not_integer", src: envHouse,
		replace:  [][2]string{{"H=(1,LDResi,3)", "H=(1,LDResi,0.5)"}},
		wantCode: 1, wantOut: "Room=LD 作業強度=0.5 在室時の作業強度",
		cNote: "C は (int)0.5-1 = -1 で配列の範囲外を読む"},
	{name: "appl_unknown_key", src: envAppl,
		replace:  [][2]string{{"L=(100,x,LightSchedule)", "Lx=(100,x,LightSchedule)"}},
		wantCode: 1, wantOut: "Lx=(100,x,LightSchedule) 不明なキーです(L= As= Al= AE= AG= のいずれか)"},
	{name: "appl_as_format", src: envAppl,
		replace:  [][2]string{{"As=(50,30,ApplianceSchedule)", "As=(50,ApplianceSchedule)"}},
		wantCode: 1, wantOut: "書式は As=(<対流成分基準値>,<放射成分基準値>,<設定値名>"},

	// ---- VENT ----
	{name: "vent_unknown_key", src: envVent,
		replace:  [][2]string{{"Vent=(0.03,VentSchedule)", "Vnt=(0.03,VentSchedule)"}},
		wantCode: 1, wantOut: "Room=TestRoom  Vnt=(0.03,VentSchedule) 不明なキーです(Vent= か Inf=)",
		cNote: "C は黙って読み捨てる"},
	{name: "vent_inf_without_schedule", src: envVent,
		replace:  [][2]string{{"Vent=(0.03,VentSchedule)", "Inf=0.3"}},
		wantCode: 1, wantOut: "Room=TestRoom  Inf=0.3 書式は Inf=(<基準値[kg/s]>,<設定値名>"},
	{name: "vent_value_not_number", src: envVent,
		replace:  [][2]string{{"Vent=(0.03,VentSchedule)", "Vent=(0.03x,VentSchedule)"}},
		wantCode: 1, wantOut: "Room=TestRoom  Vent=(0.03x,VentSchedule) 基準値が数値ではありません"},
	{name: "vent_interroom_without_v", src: envHouse,
		replace:  [][2]string{{" Attic  Inf=(1.07E-02,Infschdl) ;", " Attic  Inf=(1.07E-02,Infschdl) ;\n LD - Attic ;"}},
		wantCode: 1, wantOut: "xxx <Ventedata> xxx"},
	{name: "vent_interroom_bad_connector", src: envHouse,
		replace:  [][2]string{{" Attic  Inf=(1.07E-02,Infschdl) ;", " Attic  Inf=(1.07E-02,Infschdl) ;\n LD + Attic v=Infschdl ;"}},
		wantCode: 1, wantOut: "xxx <Ventedata> xxx"},
	{name: "vent_interroom_unknown_schedule", src: envHouse,
		replace:  [][2]string{{" Attic  Inf=(1.07E-02,Infschdl) ;", " Attic  Inf=(1.07E-02,Infschdl) ;\n LD - Attic v=NoSuchSch ;"}},
		wantCode: 1, wantOut: "LD - Attic v=NoSuchSch 設定値スケジュール NoSuchSch が SCHTB/SCHNM にありません"},
}

// 正しい入力は従来どおり読める(C版と同じ解釈)。
func TestEntry_EnvelopeValidInputsStillRun(t *testing.T) {
	for _, tc := range []inputErrorCase{
		{
			// 部位の後の行でも、部位の種類 -E より前の = 付きの語は室のキー(C版と同じ)
			name: "room_keys_after_parts",
			src:  envSunbrk,
			replace: [][2]string{{"LivingRoom  Vol=80.0", "LivingRoom"},
				{"\t\talc=4.6\n", ""},
				{"north: -E ExtWall 16.0 ;", "north: Vol=80.0 alc=4.6 -E ExtWall 16.0 ;"},
				{"RUN (7/15) 7/20-7/26 ;", "RUN (7/20) 7/20-7/20 ;"},
				{"PRINT 7/20-7/26 *wd ;", "PRINT 7/20-7/20 *wd ;"}},
		},
		{
			// 室の部位の tnxt= は 0〜1 の小数(C版の atoi は誤りでパッチで atof に直した)
			name:    "room_tnxt_fraction",
			src:     envHouse,
			replace: [][2]string{{"tnxt=1.0\t21.53", "tnxt=0.5\t21.53"}},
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

func TestEntry_EnvelopeInputErrors(t *testing.T) {
	for _, tc := range envelopeInputErrorCases {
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
