package eeslism

import (
	"errors"
	"strings"
	"testing"
)

// 機器カタログ(EQPCAT)と機器の初期化(*int)で、入力の誤りを読み捨てたり警告を出して
// 計算を続けたりしていた箇所を入力エラーで止める回帰テスト。
// C版の挙動はケースごとの cNote に記録する(C版が読み捨てる・落ちる場合も Go 版は止める)。

// parseEqcatExit は EQPCAT のテキストを parseEqcat で読み、入力エラーで止まったときの
// 終了コードと標準出力を返す(止まらなければ code=0)。
func parseEqcatExit(t *testing.T, text string) (code int, out string) {
	t.Helper()
	var sb strings.Builder
	f := eqcatSection(t, text)
	ee := catchExitError(t, func() {
		parseEqcat(f, msgOut{Stdout: &sb, Stderr: &sb, Ferr: &sb})
	})
	if ee != nil {
		code = ee.Code
	}
	return code, sb.String()
}

// 機器カタログの字句の誤り(parseEqcat で止まる)
func TestParseEqcat_InputErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		eqcat   string // EQPCAT の中身(1行以上)
		wantOut string
		cNote   string
	}{
		{"unknown_type", "HEATPUMP hp Qo=2500 ;",
			"xxx <Eqcadata> xxx HEATPUMP 不明な機器種別です",
			"C は表示して後続のトークンを1語ずつ機器種別として読み直す"},
		{"unknown_key_fan", "FAN f1 type=C Go=0.1 Wo=100 qef=1 Qmax=100 ;",
			"xxx <Eqcadata> xxx FAN f1: Qmax=100 機器種別 FAN では使えないキー Qmax です",
			"C は `xxxxx Eqcadata xxxxx :  Qmax` と表示して読み捨てる"},
		{"no_catalog_name", "FAN type=C Go=0.1 ;",
			"xxx <Eqcadata> xxx FAN type=C: カタログ名がありません",
			"C は名前の無いカタログとして登録する"},
		{"bad_number_hcc", "HCC c1 et=0.7x ;",
			"xxx <Eqcadata> xxx HCC c1: et=0.7x 値が正しくありません",
			"C は atof で 0.7 として読む(数値でなければ 0)"},
		{"bad_number_pump", "PUMP p1 type=C Go=abc ;",
			"xxx <Eqcadata> xxx PUMP p1: Go=abc 値が正しくありません", "C は atof で 0"},
		{"bad_number_refa", "REFA hp a=a c=R m=C Qo=1e ;",
			"xxx <Eqcadata> xxx REFA hp: Qo=1e 値が正しくありません", "C は atof で 1"},
		{"bad_number_vav", "VAV v1 Gmax=x ;",
			"xxx <Eqcadata> xxx VAV v1: Gmax=x 値が正しくありません", "C は atof で 0"},
		{"bad_number_thex", "THEX t1 et=x ;",
			"xxx <Eqcadata> xxx THEX t1: et=x 値が正しくありません", "C は atof で 0"},
		{"bad_number_desiccant", "DESICCANT d1 ms=x ;",
			"xxx <Eqcadata> xxx DESICCANT d1: ms=x 値が正しくありません", "C は atof で 0"},
		{"bad_number_stank", "STANK s1 Vol=x ;",
			"xxx <Eqcadata> xxx STANK s1: Vol=x 値が正しくありません", "C は atof で 0"},
		{"bad_number_pipe", "PIPE p1 Ko=x ;",
			"xxx <Eqcadata> xxx PIPE p1: Ko=x 値が正しくありません", "旧 Go は panic"},
		{"bad_number_evac", "EVPCOOLING e1 N=1.5 ;",
			"xxx <Eqcadata> xxx EVPCOOLING e1: N=1.5 値が正しくありません", "旧 Go は panic。C は atoi で 1"},
		{"bad_number_col", "COL c1 b0=x ;",
			"xxx <Eqcadata> xxx COL c1: b0=x 値が正しくありません", "C は atof で 0"},
		{"solar_pump_go", "PUMP p1 type=P Go=0.1 ;",
			"xxx <Eqcadata> xxx PUMP p1: Go=0.1 Go・Wo は type=P(太陽電池駆動ポンプ)以外",
			"C は読み捨てる"},
		{"solar_pump_coeff_before_type", "PUMP p1 a0=0.1 type=P ;",
			"xxx <Eqcadata> xxx PUMP p1: a0=0.1 Go・Wo は type=P(太陽電池駆動ポンプ)以外",
			"C は読み捨てる"},
		{"refa_value_before_mode", "REFA hp a=a c=R Qo=1000 m=C ;",
			"xxx <Eqcadata> xxx REFA hp: Qo=1000 定格値は運転モード",
			"C は前の REFA の最後のモード(無ければ NULL)に書き込む"},
		{"refa_mode_unknown", "REFA hp a=a c=R m=X ;",
			"xxx <Eqcadata> xxx REFA hp: m=X 値が正しくありません",
			"C はモード数だけ数え、Refaint で NULL を参照する"},
		{"refa_heat_source", "REFA hp a=air c=R m=C ;",
			"xxx <Eqcadata> xxx REFA hp: a=air 値が正しくありません", "C は先頭1文字 a だけを見る"},
		{"refa_dash_option", "REFA hp -X a=a c=R m=C ;",
			"xxx <Eqcadata> xxx REFA hp: -X 機器種別 REFA では使えない指定です", "C は NULL を参照して落ちる"},
		{"refa_prefix_key", "REFA hp a=a c=R m=C Qoo=1000 ;",
			"xxx <Eqcadata> xxx REFA hp: Qoo=1000 機器種別 REFA では使えないキー Qoo です",
			"C は strncmp で Qo として読む"},
		{"boiler_dash_option", "BOI b1 -X Qo=1000 ;",
			"xxx <Eqcadata> xxx BOI b1: -X 機器種別 BOI では使えない指定です", "C は NULL に書き込んで落ちる"},
		{"stank_dash_option", "STANK s1 -X Vol=1 ;",
			"xxx <Eqcadata> xxx STANK s1: -X 機器種別 STANK では使えない指定です",
			"C はカタログ名として読み直し、それまでの値を捨てる"},
		{"pv_install_type", "PV pv1 PVcap=1000 Area=10 InstallType=D ;",
			"xxx <Eqcadata> xxx PV pv1: InstallType=D 値が正しくありません",
			"C は係数 A・B を -999 のまま計算する"},
		{"pv_prefix_key", "PV pv1 KHDx=1 ;",
			"xxx <Eqcadata> xxx PV pv1: KHDx=1 機器種別 PV では使えないキー KHDx です",
			"C は strncmp で KHD として読む"},
		{"second_name_thex", "THEX t1 t2 et=0.5 ;",
			"xxx <Eqcadata> xxx THEX t1: t2 解釈できない語です", "C は名前を t2 に書き換える"},
		{"empty_key", "BOI b1 Qo=1000 =5 ;",
			"xxx <Eqcadata> xxx BOI b1: =5 `=` の前にキーがありません", "C は読み捨てる"},
		{"empty_value", "BOI b1 Qo= ;",
			"xxx <Eqcadata> xxx BOI b1: Qo= `=` の後に値がありません", "C は atof(\"\") で 0 にする"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out := parseEqcatExit(t, "EQPCAT\n\t"+tc.eqcat+"\n*\n")
			if code != 1 {
				t.Fatalf("ExitError.Code = %d, want 1 (C: %s)\nstdout:\n%s", code, tc.cNote, out)
			}
			if !strings.Contains(out, tc.wantOut) {
				t.Errorf("stdout does not contain %q:\n%s", tc.wantOut, out)
			}
		})
	}
}

// 正しいカタログは止めない(Go 版で厳しくしたキー・値の正しい書き方)
func TestParseEqcat_ValidInputsStillParse(t *testing.T) {
	code, out := parseEqcatExit(t, `EQPCAT
	REFA hp a=a c=R p=L m=C Qo=1000 Go=0.1 Two=7 eo=0.7 Qex=1200 Gex=1 Tex=35 eex=0.8 W=300 m=H Qo=1000 Wo=300 Ph=10 -U ;
	PUMP sp type=P a0=0 a1=0.001 a2=0 Ic=100 qef=0.1 ;
	PUMP cp type=C Go=0.1 Wo=100 qef=0.1 ;
	PV pv1 PVcap=1000 Area=10 InstallType=B KHD=1 KPD=0.95 KPM=0.94 KPA=0.97 EffInv=0.9 apmax=-0.4 ;
	BOI b1 Qo=1000 eff=0.9 Ph=10 p=x en=G blwQmin=ON -U ;
	STANK s1 Vol=1 KAside=1 KAtop=1 KAbtm=1 -S N=2 P:1-2 * gxr=0.1 ;
*
`)
	if code != 0 {
		t.Fatalf("ExitError.Code = %d, want 0\n%s", code, out)
	}
}

// pumpfanlst.efl の誤り
func TestParsePumpfanlst_InputErrors(t *testing.T) {
	for _, tc := range []struct {
		name, text, wantOut string
	}{
		{"unknown_kind", "PUMPX C 1.0 ;\n*\n", "xxx <pumpfanlst.efl> xxx PUMPX 不明な種別です"},
		{"bad_coeff", "FAN C 1.0x ;\n*\n", "xxx <pumpfanlst.efl> xxx FAN C: 係数 1.0x が数値ではありません"},
		{"too_many_coeff", "FAN C 1 2 3 4 5 6 ;\n*\n", "xxx <pumpfanlst.efl> xxx FAN C: 係数が多すぎます(5 個まで)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sb strings.Builder
			ee := catchExitError(t, func() {
				parsePumpfanlst(strings.NewReader(tc.text), msgOut{Stdout: &sb, Stderr: &sb, Ferr: &sb})
			})
			if ee == nil || ee.Code != 1 {
				t.Fatalf("ExitError = %v, want code 1\n%s", ee, sb.String())
			}
			if !strings.Contains(sb.String(), tc.wantOut) {
				t.Errorf("stdout does not contain %q:\n%s", tc.wantOut, sb.String())
			}
		})
	}
}

// 入力全体を Entry で実行して、機器の構築・初期化(*int)で止まることを確かめる。
// 書き換えは inputErrorCase の仕組み(entry_input_error_test.go)を使う。
var mcInputErrorCases = []inputErrorCase{
	{
		name:     "pump_type_missing",
		src:      "../tests/comparison/testdata/L2_equipment/thex/thex_test.txt",
		replace:  [][2]string{{"FAN testfan type=C ", "FAN testfan "}},
		wantCode: 1,
		wantOut:  "xxx <Eqcadata> xxx FAN testfan: type= がありません(書ける型: C Vd Vs Vp Vr)\n",
		cNote:    "C は毎時刻 `PUMP oir FAN <PumpFanPLC> PFtype=F type=(null)` を表示し、部分負荷特性 0 で計算する",
	},
	{
		name:     "pump_type_not_in_pumpfanlst",
		src:      "../tests/comparison/testdata/L2_equipment/thex/thex_test.txt",
		replace:  [][2]string{{"FAN testfan type=C ", "FAN testfan type=X "}},
		wantCode: 1,
		wantOut:  "xxx <Eqcadata> xxx FAN testfan: type=X は pumpfanlst.efl にありません(書ける型: C Vd Vs Vp Vr)\n",
		cNote:    "C は毎時刻表示して部分負荷特性 0 で計算する",
	},
	{
		name:     "pump_qef_missing",
		src:      "../tests/comparison/testdata/L2_equipment/thex/thex_test.txt",
		replace:  [][2]string{{" qef=0.0 ;", " ;"}},
		wantCode: 1,
		wantOut:  "xxx <Pumpint> xxx FAN testfan: qef がありません",
		cNote:    "C は -999 のまま計算する(電力 × 発熱比率の熱が流体に加わる)",
	},
	{
		name:     "solar_pump_exs_unknown",
		src:      "../tests/comparison/testdata/L2_equipment/pump_pipe/solar_pump_test.txt",
		replace:  [][2]string{{"-exs PVSurf", "-exs nowhere"}},
		wantCode: 1,
		wantOut:  "xxx <Pumpint> xxx SolarPump: -exs nowhere が EXSRF にありません",
		cNote:    "C は表示して続行し、Pumpflow で NULL を参照して落ちる",
	},
	{
		name:     "rmac_unknown_key",
		src:      "../tests/comparison/testdata/L2_equipment/rmac/rmac_xout_test.txt",
		replace:  [][2]string{{"COPh=4.0 * ;", "COPh=4.0 -wet * ;"}},
		wantCode: 1,
		wantOut:  "xxx <rmacdat> xxx RoomAC -V の -wet: `キー=値` の形ではありません\n",
		cNote:    "C は表示して読み捨てる",
	},
	{
		name:     "thex_et_missing",
		src:      "../tests/comparison/testdata/L2_equipment/thex/thex_test.txt",
		replace:  [][2]string{{"et=0.7 ", ""}},
		wantCode: 1,
		wantOut:  "xxx <Thexint> xxx THEX testhex: et がありません",
		cNote:    "C は表示して -999 のまま計算する",
	},
	{
		name:     "hex_eff_ka_missing",
		src:      "../tests/comparison/testdata/L2_equipment/hex/hex_test.txt",
		replace:  [][2]string{{"eff=0.7", ""}},
		wantCode: 1,
		wantOut:  "熱交換効率 eff と熱通過率×伝熱面積 KA のどちらかに正の値を書いてください",
		cNote:    "C は毎時刻 `Hex <名前>  Undefined Character eff or KA` を表示して計算を続ける",
	},
	{
		name:     "vav_gmax_missing",
		src:      "../tests/comparison/testdata/L2_equipment/vav/vav_test.txt",
		replace:  [][2]string{{"Gmax=0.3 ;", ";"}},
		wantCode: 1,
		wantOut:  "xxx <VWVint> xxx VAV vavcat: Gmax がありません",
		cNote:    "C は毎時刻 `VAVcfv Name=... Gmax=-999` を表示して計算を続ける",
	},
	{
		name:     "pipe_env_unresolved",
		src:      "../tests/comparison/testdata/L2_equipment/pump_pipe/pump_pipe_test.txt",
		replace:  [][2]string{{"-env Ta ;", "-env NoSuchSchedule ;"}},
		wantCode: 1,
		wantOut:  "xxx <Pipeint> xxx SupplyPipe: -env NoSuchSchedule が解決できません",
		cNote:    "C は NULL の周囲温度を参照して落ちる",
	},
}

func TestEntry_MCInputErrors(t *testing.T) {
	for _, tc := range mcInputErrorCases {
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
