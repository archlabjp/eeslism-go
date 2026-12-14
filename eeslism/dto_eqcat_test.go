package eeslism

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通ヘルパ
// --------------------------------------------------------------------

// eqcatSection は EQPCAT セクションのテキストから、parseEqcat に渡すのと
// 同じトークン列を作る。
//
// 実運用では Eespre が論理行を1物理行に畳んでから Eeinput が
// GetSection() で切り出すため、**1エントリは必ず1行に収める**こと。
func eqcatSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "EQPCAT" {
		t.Fatalf("eqcatSection: 先頭トークンが EQPCAT ではない: %q", tok)
	}
	return tokens.GetSection()
}

// eqcatCmpOptions は EQCAT 配下の private フィールドを比較可能にする。
func eqcatCmpOptions() cmp.Option {
	return cmp.AllowUnexported(
		EQCAT{}, HCCCA{}, BOICA{}, COLLCA{}, PVCA{}, REFACA{}, HPCH{}, RFCMP{},
		PIPECA{}, STANKCA{}, HEXCA{}, PUMPCA{}, PFCMP{}, VAVCA{}, OMVAVCA{},
		STHEATCA{}, THEXCA{}, DESICA{}, EVACCA{},
	)
}

// 全機器種別・ほぼ全キーを網羅した EQPCAT セクション。
// 実データに現れないキー(`-U` `p=` `en=` `blwQmin=` `Qmin=` `dTset=` `gxr=`
// `OAVAV` `PV の PVcap=/Area=`)も含めてある。
const eqcatSampleText = `EQPCAT
	HCC coil1 et=0.5 eh=0.3 ;
	HCC coil2 KA=1500 ;
	BOI boi1 Qo=5000 eff=0.85 Qmin=500 Ph=30 p=L en=G blwQmin=ON -U ;
	COL col1 b0=0.8 b1=4.0 Fd=0.95 Ac=4.0 Ag=4.5 ;
	ACOL acol1 b0=0.7 b1=3.0 ;
	PV pv1 PVcap=4000 Area=30 KHD=1.05 KPD=0.9 KPM=0.92 KPA=0.95 EffInv=0.92 apmax=-0.4 InstallType=B ;
	REFA refa1 a=a c=R p=L -U m=C Qo=5000 Go=0.2 Two=7 eo=0.6 Qex=6000 Gex=1.5 Tex=35 eex=0.5 W=1500 m=H Qo=6000 Go=0.25 Two=45 eo=0.65 Qex=4500 Gex=1.6 Tex=7 eex=0.55 W=1600 Ph=50 ;
	PIPE pipe1 Ko=0.5 ;
	DUCT duct1 Ko=0.8 ;
	STANK tank1 Vol=0.3 KAside=2.0 KAtop=1.0 KAbtm=1.0 -S N=5 C:1-5 D:5-1 * ;
	STANK tank2 Vol=0.5 gxr=0.1 ;
	HEX hex1 eff=0.6 ;
	HEX hex2 KA=900 ;
	PUMP pump1 type=C Go=0.2 Wo=50 qef=0.8 ;
	PUMP pump2 type=P a0=1.0 a1=2.0 a2=3.0 Ic=200 qef=0.9 ;
	FAN fan1 type=Vd Go=0.5 Wo=100 ;
	VAV vav1 Gmax=0.5 Gmin=0.1 ;
	VWV vwv1 Gmax=0.3 Gmin=0.05 dTset=5.0 ;
	OMVAV omvav1 Gmax=0.4 Gmin=0.1 ;
	OAVAV oavav1 Gmax=0.2 Gmin=0.05 ;
	STHEAT sth1 Q=2000 Hcap=1000000 KA=5.0 eff=0.9 PCM=SBPCM ;
	THEX thex1 et=0.7 eh=0.6 ;
	DESICCANT desi1 Uad=1.0 A=2.0 ms=1000 r=0.2 rows=0.7 ;
	EVPCOOLING evac1 Awet=1.0 Adry=1.0 hwet=20 hdry=20 N=5 Nlayer=3 ;
*
`

// eqcatSampleInput は eqcatSampleText と同じ内容を手で組んだ DTO。
func eqcatSampleInput() *EqcatInput {
	fp := Float64Ptr
	ip := IntPtr
	return &EqcatInput{
		Coils: []HccCatDef{
			{Name: "coil1", Et: fp(0.5), Eh: fp(0.3)},
			{Name: "coil2", KA: fp(1500)},
		},
		Boilers: []BoiCatDef{{
			Name:              "boi1",
			Rating:            "5000",
			Efficiency:        fp(0.85),
			Qmin:              fp(500),
			PumpPower:         fp(30),
			PartLoad:          "L",
			Energy:            "G",
			BelowMin:          "ON",
			UnlimitedCapacity: true,
		}},
		Collectors: []CollCatDef{
			{Name: "col1", Kind: "COL", B0: fp(0.8), B1: fp(4.0), Fd: fp(0.95), Ac: fp(4.0), Ag: fp(4.5)},
			{Name: "acol1", Kind: "ACOL", B0: fp(0.7), B1: fp(3.0)},
		},
		PVs: []PVCatDef{{
			Name: "pv1", PVcap: fp(4000), Area: fp(30),
			KHD: fp(1.05), KPD: fp(0.9), KPM: fp(0.92), KPA: fp(0.95),
			EffInv: fp(0.92), Apmax: fp(-0.4), InstallType: "B",
		}},
		Refrigerators: []RefaCatDef{{
			Name:              "refa1",
			HeatSource:        "a",
			Compressor:        "R",
			PartLoad:          "L",
			UnlimitedCapacity: true,
			Modes:             []string{"C", "H"},
			Cool: &RefaRating{
				Qo: fp(5000), Go: fp(0.2), Two: fp(7), Eo: fp(0.6),
				Qex: fp(6000), Gex: fp(1.5), Tex: fp(35), Eex: fp(0.5), Wo: fp(1500),
			},
			Heat: &RefaRating{
				Qo: fp(6000), Go: fp(0.25), Two: fp(45), Eo: fp(0.65),
				Qex: fp(4500), Gex: fp(1.6), Tex: fp(7), Eex: fp(0.55), Wo: fp(1600),
			},
			PumpPower: fp(50),
		}},
		Pipes: []PipeCatDef{
			{Name: "pipe1", Kind: "PIPE", Ko: fp(0.5)},
			{Name: "duct1", Kind: "DUCT", Ko: fp(0.8)},
		},
		Tanks: []StankCatDef{
			{
				Name: "tank1", Vol: fp(0.3), KAside: fp(2.0), KAtop: fp(1.0), KAbtm: fp(1.0),
				Spec: []string{"N=5", "C:1-5", "D:5-1"},
			},
			{Name: "tank2", Vol: fp(0.5), Gxr: fp(0.1)},
		},
		HeatExchangers: []HexCatDef{
			{Name: "hex1", Eff: fp(0.6)},
			{Name: "hex2", KA: fp(900)},
		},
		Pumps: []PumpCatDef{
			{Name: "pump1", Kind: "PUMP", Type: "C", Go: fp(0.2), Wo: fp(50), Qef: fp(0.8)},
			{
				Name: "pump2", Kind: "PUMP", Type: "P", Qef: fp(0.9),
				Solar: &SolarPumpCoeff{A0: fp(1.0), A1: fp(2.0), A2: fp(3.0), Ic: fp(200)},
			},
			{Name: "fan1", Kind: "FAN", Type: "Vd", Go: fp(0.5), Wo: fp(100)},
		},
		Vavs: []VavCatDef{
			{Name: "vav1", Kind: "VAV", Gmax: fp(0.5), Gmin: fp(0.1)},
			{Name: "vwv1", Kind: "VWV", Gmax: fp(0.3), Gmin: fp(0.05), DTset: fp(5.0)},
		},
		OMVavs: []OMVavCatDef{
			{Name: "omvav1", Gmax: fp(0.4), Gmin: fp(0.1)},
			{Name: "oavav1", Gmax: fp(0.2), Gmin: fp(0.05)},
		},
		StorageHeaters: []StheatCatDef{{
			Name: "sth1", Q: fp(2000), Hcap: fp(1000000), KA: fp(5.0), Eff: fp(0.9), PCMName: "SBPCM",
		}},
		TotalHeatExchangers: []ThexCatDef{{Name: "thex1", Et: fp(0.7), Eh: fp(0.6)}},
		Desiccants: []DesiCatDef{{
			Name: "desi1", Uad: fp(1.0), A: fp(2.0), Ms: fp(1000), R: fp(0.2), Rows: fp(0.7),
		}},
		EvapCoolers: []EvacCatDef{{
			Name: "evac1", Awet: fp(1.0), Adry: fp(1.0), Hwet: fp(20), Hdry: fp(20),
			N: ip(5), Nlayer: ip(3),
		}},
	}
}

// テスト用の参照カタログ(reflist.efl / pumpfanlst.efl の一部と同じ内容)。
func eqcatTestCompressors() []RefCompressorSpec {
	return []RefCompressorSpec{{
		Name: "Recipro", Type: "R",
		E:        [4]float64{-1.4545, -0.06052, 0.01143, 0.0004502},
		D:        [4]float64{1.376, 0.05493, -0.009456, -0.0003129},
		W:        [4]float64{0.5, -0.01121, 0.01253, 0.000606},
		TeoRange: [2]float64{0.0, 10.0},
		TcoRange: [2]float64{30.0, 50.0},
		MotorEff: 0.9,
	}}
}

func eqcatTestCurves() []PumpFanCurveSpec {
	return []PumpFanCurveSpec{
		{Kind: "FAN", Type: "C", Coeff: [5]float64{1.0}},
		{Kind: "FAN", Type: "Vd", Coeff: [5]float64{3.08576e-01, 1.15571e+00, -4.64286e-01}},
		{Kind: "PUMP", Type: "C", Coeff: [5]float64{1.0}},
	}
}

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

// テキストから読んだ DTO と、手で組んだ DTO が完全に一致する。
func TestParseEqcat_MatchesHandBuiltDTO(t *testing.T) {
	got := parseEqcat(eqcatSection(t, eqcatSampleText), stderrMsg())
	want := eqcatSampleInput()

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parseEqcat の結果が手組み DTO と異なる (-want +got):\n%s", diff)
	}
}

// `m=C` / `m=H` は「以降の Qo= などがどちらの定格能力ブロックに入るか」を
// 決める字句状態であり、C 版では static 変数なので**エントリをまたいでも
// 持ち越される**。parse 側でこれを再現している。
func TestParseEqcat_RefaModeCarriesOverAcrossEntries(t *testing.T) {
	// 2件目の REFA は m= を書かないので、1件目の暖房ブロックに値が入る。
	in := parseEqcat(eqcatSection(t, `EQPCAT
	REFA hp1 m=H Qo=5000 ;
	REFA hp2 Qo=9999 ;
*
`), stderrMsg())

	if len(in.Refrigerators) != 2 {
		t.Fatalf("REFA エントリ数 = %d, want 2", len(in.Refrigerators))
	}
	hp1, hp2 := in.Refrigerators[0], in.Refrigerators[1]
	if hp1.Heat == nil || hp1.Heat.Qo == nil {
		t.Fatalf("hp1.Heat.Qo が未設定")
	}
	if *hp1.Heat.Qo != 9999 {
		t.Errorf("hp1.Heat.Qo = %v, want 9999 (2件目の Qo= が1件目に流れ込む)", *hp1.Heat.Qo)
	}
	if hp2.Heat != nil || hp2.Cool != nil {
		t.Errorf("hp2 には定格能力ブロックが作られないはず: cool=%v heat=%v", hp2.Cool, hp2.Heat)
	}
}

// カタログ名トークンはエントリ全体をリセットする(C 版が名前を読んだ時点で
// 全項目を初期化するのと等価)。
func TestParseEqcat_NameTokenResetsEntry(t *testing.T) {
	in := parseEqcat(eqcatSection(t, `EQPCAT
	BOI boi1 eff=0.9 boi2 Ph=3 ;
*
`), stderrMsg())
	if len(in.Boilers) != 1 {
		t.Fatalf("BOI エントリ数 = %d, want 1", len(in.Boilers))
	}
	d := in.Boilers[0]
	if d.Name != "boi2" {
		t.Errorf("Name = %q, want boi2", d.Name)
	}
	if d.Efficiency != nil {
		t.Errorf("Efficiency = %v, want nil (2つ目の名前トークンでリセットされる)", *d.Efficiency)
	}
	if d.PumpPower == nil || *d.PumpPower != 3 {
		t.Errorf("PumpPower = %v, want 3", d.PumpPower)
	}
}

// STANK の `gxr=` は C 版が Stankdata の呼び出しごとに 0 に戻すため、
// 後ろに別のトークンがあると値が消える。
func TestParseEqcat_StankGxrIsClearedByLaterToken(t *testing.T) {
	in := parseEqcat(eqcatSection(t, `EQPCAT
	STANK t1 gxr=0.3 Vol=0.5 ;
	STANK t2 Vol=0.5 gxr=0.3 ;
*
`), stderrMsg())
	if in.Tanks[0].Gxr != nil {
		t.Errorf("t1.Gxr = %v, want nil (後続トークンで消える)", *in.Tanks[0].Gxr)
	}
	if in.Tanks[1].Gxr == nil || *in.Tanks[1].Gxr != 0.3 {
		t.Errorf("t2.Gxr = %v, want 0.3", in.Tanks[1].Gxr)
	}
}

// STANK のキーは前方一致ではなく**完全一致**。
// C 版 Stankdata は `*st='\0'` で '=' の位置を切ってから strcmp するので、
// `Volume=` のような綴り違いは黙って `Vol` に入らず入力エラーになる。
func TestStankdata_KeyMatchIsExact(t *testing.T) {
	// 正しい綴りは受理される
	for _, tt := range []struct {
		token string
		get   func(*StankCatDef) *float64
	}{
		{"Vol=0.5", func(d *StankCatDef) *float64 { return d.Vol }},
		{"KAside=2", func(d *StankCatDef) *float64 { return d.KAside }},
		{"KAtop=1", func(d *StankCatDef) *float64 { return d.KAtop }},
		{"KAbtm=1", func(d *StankCatDef) *float64 { return d.KAbtm }},
		{"gxr=0.1", func(d *StankCatDef) *float64 { return d.Gxr }},
	} {
		var d StankCatDef
		if id := Stankdata(NewEeTokens(""), tt.token, &d, msgOut{}); id != 0 {
			t.Errorf("Stankdata(%q) = %d, want 0", tt.token, id)
		}
		if tt.get(&d) == nil {
			t.Errorf("Stankdata(%q) が値を入れていない", tt.token)
		}
	}

	// 綴り違い(前方一致してしまう名前)は入力エラーで、値も入らない
	for _, token := range []string{"Volume=1", "KAsideX=2", "KAtopmost=1", "KAbtmX=1", "gxrate=0.1"} {
		var d StankCatDef
		if id := Stankdata(NewEeTokens(""), token, &d, msgOut{}); id != 1 {
			t.Errorf("Stankdata(%q) = %d, want 1 (未知キー)", token, id)
		}
		if d.Vol != nil || d.KAside != nil || d.KAtop != nil || d.KAbtm != nil || d.Gxr != nil {
			t.Errorf("Stankdata(%q) が誤って値を代入した: %+v", token, d)
		}
	}
}

// EVPCOOLING の '=' を含まないトークンは常に機器名で、
// C 版 Evacdata は読むたびにエントリを既定値に戻す(エラーにはしない)。
func TestEvacdata_BareTokenAlwaysResetsEntry(t *testing.T) {
	var d EvacCatDef
	if id := Evacdata("evac1", &d); id != 0 {
		t.Fatalf("Evacdata(\"evac1\") = %d, want 0", id)
	}
	if id := Evacdata("Awet=2.5", &d); id != 0 {
		t.Fatalf("Evacdata(\"Awet=2.5\") = %d, want 0", id)
	}

	// 2つ目の裸トークンはエラーにならず、名前を差し替えて他の値を捨てる
	if id := Evacdata("evac2", &d); id != 0 {
		t.Errorf("Evacdata(\"evac2\") = %d, want 0 (C 版は無条件に初期化する)", id)
	}
	if diff := cmp.Diff(EvacCatDef{Name: "evac2"}, d); diff != "" {
		t.Errorf("2つ目の名前トークンでエントリが初期化されていない (-want +got):\n%s", diff)
	}
}

// THEX の `eh=` を省略すると、C 版と同じく番兵値 -999 が残り、
// Thexint が顕熱交換型('t')と判定する(Thexint はカタログの eh を書き換えない)。
func TestBuildThexCat_EhDefaultMakesSensibleOnlyType(t *testing.T) {
	var e EQCAT
	buildEqcat(liftedEqcat(&EqcatInput{
		TotalHeatExchangers: []ThexCatDef{
			{Name: "sensible", Et: Float64Ptr(0.7)},                   // eh 省略
			{Name: "total", Et: Float64Ptr(0.7), Eh: Float64Ptr(0.6)}, // eh 明示
		},
	}, nil, nil), nil, nil, &e, msgOut{})

	if e.Thexca[0].eh != FNAN {
		t.Errorf("eh 省略時の Thexca[0].eh = %v, want %v", e.Thexca[0].eh, FNAN)
	}

	thex := []*THEX{
		{thexInput: thexInput{Name: "t1"}, thexLinks: thexLinks{Cat: e.Thexca[0]}},
		{thexInput: thexInput{Name: "t2"}, thexLinks: thexLinks{Cat: e.Thexca[1]}},
	}
	Thexint(thex, stderrMsg())

	if thex[0].Type != 't' {
		t.Errorf("eh 省略時の Thex.Type = %q, want 't' (顕熱交換型)", thex[0].Type)
	}
	// カタログは複数の THEX で共有されうるので Thexint は書き換えない
	if e.Thexca[0].eh != FNAN {
		t.Errorf("Thexint 後の eh = %v, want %v (カタログを書き換えない)", e.Thexca[0].eh, FNAN)
	}
	if thex[1].Type != 'h' {
		t.Errorf("eh 明示時の Thex.Type = %q, want 'h' (全熱交換型)", thex[1].Type)
	}
}

// --------------------------------------------------------------------
// 2. build 単体(手組み DTO から)
// --------------------------------------------------------------------

// 手組み DTO からカタログを構築でき、既定値・番兵値・名前解決・派生量が
// 期待どおりに入る。
func TestBuildEqcat_FromHandBuiltDTO(t *testing.T) {
	var e EQCAT
	buildEqcat(liftedEqcat(eqcatSampleInput(), eqcatTestCompressors(), eqcatTestCurves()), nil, nil, &e, msgOut{})

	// --- HCC: 未指定は FNAN、eh の既定は 0 ---
	if e.Hccca[0].et != 0.5 || e.Hccca[0].eh != 0.3 || e.Hccca[0].KA != FNAN {
		t.Errorf("Hccca[0] = %+v", *e.Hccca[0])
	}
	if e.Hccca[1].KA != 1500 || e.Hccca[1].et != FNAN || e.Hccca[1].eh != 0.0 {
		t.Errorf("Hccca[1] = %+v", *e.Hccca[1])
	}

	// --- BOI: 実データに無いキー ---
	b := e.Boica[0]
	if b.unlimcap != 'y' || b.belowmin != ON_SW ||
		b.Qostr != "5000" || b.eff != 0.85 || b.Qmin != 500 || b.Ph != 30 {
		t.Errorf("Boica[0] = %+v", *b)
	}

	// --- COL: Fd の既定 0.9 は上書きされ、ACOL は既定のまま ---
	if e.Collca[0].Type != COLLECTOR_PDT || e.Collca[0].Fd != 0.95 {
		t.Errorf("Collca[0] = %+v", *e.Collca[0])
	}
	if e.Collca[1].Type != ACOLLECTOR_PDT || e.Collca[1].Fd != 0.9 ||
		e.Collca[1].Ac != FNAN || e.Collca[1].Ag != FNAN {
		t.Errorf("Collca[1] = %+v", *e.Collca[1])
	}

	// --- PV: InstallType から A/B が導出される(派生量) ---
	pv := e.PVca[0]
	if pv.InstallType != 'B' || pv.A != 50.0 || pv.B != 0.38 {
		t.Errorf("PVca[0] InstallType=%q A=%v B=%v, want 'B'/50/0.38", pv.InstallType, pv.A, pv.B)
	}
	if pv.PVcap != 4000 || pv.Area != 30 || pv.apmax != -0.4 {
		t.Errorf("PVca[0] = %+v", *pv)
	}

	// --- REFA: c= が標準圧縮機特性に解決される(名前 → ポインタ) ---
	rf := e.Refaca[0]
	if rf.rfc == nil {
		t.Fatalf("Refaca[0].rfc が解決されていない")
	}
	if rf.rfc.cname != "R" || rf.rfc.Meff != 0.9 {
		t.Errorf("Refaca[0].rfc = %+v", *rf.rfc)
	}
	if len(rf.mode) != 2 || rf.mode[0] != COOLING_SW || rf.mode[1] != HEATING_SW {
		t.Errorf("Refaca[0] mode=%v", rf.mode)
	}
	if rf.cool == nil || rf.cool.Qo != 5000 || rf.cool.Wo != 1500 {
		t.Errorf("Refaca[0].cool = %+v", rf.cool)
	}
	if rf.heat == nil || rf.heat.Qo != 6000 || rf.heat.Tex != 7 {
		t.Errorf("Refaca[0].heat = %+v", rf.heat)
	}
	if rf.awtyp != 'a' || rf.unlimcap != 'y' || rf.Ph != 50 {
		t.Errorf("Refaca[0] = %+v", *rf)
	}

	// --- STANK: -S はトークン列から tparm に戻る。gxr の既定は 0 ---
	if e.Stankca[0].tparm != "N=5 C:1-5 D:5-1 *" {
		t.Errorf("Stankca[0].tparm = %q", e.Stankca[0].tparm)
	}
	if e.Stankca[1].tparm != "" || e.Stankca[1].gxr != 0.1 {
		t.Errorf("Stankca[1] tparm=%q gxr=%v", e.Stankca[1].tparm, e.Stankca[1].gxr)
	}

	// --- PUMP/FAN: type= が部分負荷特性に解決される(名前 → ポインタ) ---
	if e.Pumpca[0].pftype != PUMP_PF || e.Pumpca[0].pfcmp == nil ||
		e.Pumpca[0].pfcmp.Type != "C" || e.Pumpca[0].pfcmp.pftype != PUMP_PF {
		t.Errorf("Pumpca[0] pfcmp が PUMP/C に解決されていない: %+v", e.Pumpca[0].pfcmp)
	}
	if e.Pumpca[2].pftype != FAN_PF || e.Pumpca[2].pfcmp == nil || e.Pumpca[2].pfcmp.Type != "Vd" {
		t.Errorf("Pumpca[2] pfcmp が FAN/Vd に解決されていない: %+v", e.Pumpca[2].pfcmp)
	}
	// type=P: 係数は 0 初期化され、Go/Wo は FNAN のまま
	sp := e.Pumpca[1]
	if sp.val != [4]float64{1.0, 2.0, 3.0, 200} {
		t.Errorf("Pumpca[1].val = %v", sp.val)
	}
	if sp.Go != FNAN || sp.Wo != FNAN {
		t.Errorf("Pumpca[1] Go=%v Wo=%v, want FNAN (type=P では読み捨て)", sp.Go, sp.Wo)
	}

	// --- VAV/VWV ---
	if e.Vavca[0].Type != VAV_PDT || e.Vavca[0].dTset != FNAN {
		t.Errorf("Vavca[0] = %+v", *e.Vavca[0])
	}
	if e.Vavca[1].Type != VWV_PDT || e.Vavca[1].dTset != 5.0 {
		t.Errorf("Vavca[1] = %+v", *e.Vavca[1])
	}

	// --- STHEAT: PCM はセクション間参照なので名前のまま持つ ---
	if e.Stheatca[0].PCMName != "SBPCM" {
		t.Errorf("Stheatca[0].PCMName = %q", e.Stheatca[0].PCMName)
	}

	// --- DESICCANT: テキストに構文の無い物性値は build が既定値を入れる ---
	de := e.Desica[0]
	if de.eps != 0.4764 || de.P0 != 0.4 || de.cps != 710.0 {
		t.Errorf("Desica[0] のシリカゲル物性既定値が異なる: %+v", *de)
	}

	// --- EVPCOOLING ---
	if e.Evacca[0].N != 5 || e.Evacca[0].Nlayer != 3 {
		t.Errorf("Evacca[0] = %+v", *e.Evacca[0])
	}
}

// 何も書かれていない DTO からでも、C 版と同じ番兵値入りのカタログができる。
func TestBuildEqcat_DefaultsAreSentinels(t *testing.T) {
	var e EQCAT
	buildEqcat(liftedEqcat(&EqcatInput{
		Coils:               []HccCatDef{{Name: "c"}},
		Boilers:             []BoiCatDef{{Name: "b"}},
		Collectors:          []CollCatDef{{Name: "col", Kind: "COL"}},
		PVs:                 []PVCatDef{{Name: "pv"}},
		Pipes:               []PipeCatDef{{Name: "p", Kind: "PIPE"}},
		Tanks:               []StankCatDef{{Name: "tk"}},
		HeatExchangers:      []HexCatDef{{Name: "hx"}},
		Pumps:               []PumpCatDef{{Name: "pp", Kind: "PUMP"}},
		Vavs:                []VavCatDef{{Name: "vv", Kind: "VAV"}},
		OMVavs:              []OMVavCatDef{{Name: "om"}},
		StorageHeaters:      []StheatCatDef{{Name: "sh"}},
		TotalHeatExchangers: []ThexCatDef{{Name: "th"}},
		Desiccants:          []DesiCatDef{{Name: "ds"}},
		EvapCoolers:         []EvacCatDef{{Name: "ev"}},
	}, nil, nil), nil, nil, &e, msgOut{})

	checks := []struct {
		name string
		got  float64
		want float64
	}{
		{"Hccca.et", e.Hccca[0].et, FNAN},
		{"Hccca.KA", e.Hccca[0].KA, FNAN},
		{"Hccca.eh", e.Hccca[0].eh, 0.0},
		{"Boica.eff", e.Boica[0].eff, 1.0},
		{"Boica.Ph", e.Boica[0].Ph, FNAN},
		{"Boica.Qmin", e.Boica[0].Qmin, FNAN},
		{"Collca.Fd", e.Collca[0].Fd, 0.9},
		{"Collca.b0", e.Collca[0].b0, FNAN},
		{"PVca.KHD", e.PVca[0].KHD, 1.0},
		{"PVca.KPD", e.PVca[0].KPD, 0.95},
		{"PVca.KPM", e.PVca[0].KPM, 0.94},
		{"PVca.KPA", e.PVca[0].KPA, 0.97},
		{"PVca.effINO", e.PVca[0].effINO, 0.9},
		{"PVca.apmax", e.PVca[0].apmax, -0.41},
		{"PVca.A", e.PVca[0].A, FNAN},
		{"Pipeca.Ko", e.Pipeca[0].Ko, FNAN},
		{"Stankca.Vol", e.Stankca[0].Vol, FNAN},
		{"Stankca.gxr", e.Stankca[0].gxr, 0.0},
		{"Hexca.eff", e.Hexca[0].eff, FNAN},
		{"Pumpca.Wo", e.Pumpca[0].Wo, FNAN},
		{"Pumpca.qef", e.Pumpca[0].qef, FNAN},
		{"Vavca.dTset", e.Vavca[0].dTset, FNAN},
		{"OMvavca.Gmax", e.OMvavca[0].Gmax, FNAN},
		{"Stheatca.Q", e.Stheatca[0].Q, FNAN},
		{"Thexca.et", e.Thexca[0].et, FNAN},
		// THEX は HCC と違い eh の既定も番兵値
		// (mceqcadat.c: `Thexca->et = -999.0 ; Thexca->eh = -999.0 ;`)
		{"Thexca.eh", e.Thexca[0].eh, FNAN},
		{"Desica.ms", e.Desica[0].ms, FNAN},
		{"Evacca.Awet", e.Evacca[0].Awet, FNAN},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if e.Evacca[0].N != INAN || e.Evacca[0].Nlayer != INAN {
		t.Errorf("Evacca[0] N=%d Nlayer=%d, want INAN", e.Evacca[0].N, e.Evacca[0].Nlayer)
	}
	if e.Pumpca[0].val != [4]float64{FNAN, FNAN, FNAN, FNAN} {
		t.Errorf("Pumpca[0].val = %v, want FNAN x4", e.Pumpca[0].val)
	}
	if e.Stankca[0].tparm != "" {
		t.Errorf("Stankca[0].tparm = %q, want 空", e.Stankca[0].tparm)
	}
}

// --------------------------------------------------------------------
// 3. カタログファイル無し(nil)で機器カタログを定義できる
// --------------------------------------------------------------------

// reflist.efl / pumpfanlst.efl を一切読まずに、DTO 内蔵のカタログだけで
// REFA の圧縮機特性と PUMP/FAN の部分負荷特性を解決できる。
func TestBuildEqcat_WithoutCatalogFiles(t *testing.T) {
	in := &EqcatInput{
		Compressors: []RefCompressorSpec{{
			Name: "MyComp", Type: "MC",
			E:        [4]float64{1, 2, 3, 4},
			D:        [4]float64{5, 6, 7, 8},
			W:        [4]float64{9, 10, 11, 12},
			TeoRange: [2]float64{-5, 15},
			TcoRange: [2]float64{25, 55},
			MotorEff: 0.85,
		}},
		PumpFanCurves: []PumpFanCurveSpec{
			{Kind: "PUMP", Type: "MyCurve", Coeff: [5]float64{0.1, 0.2, 0.3, 0, 0}},
		},
		Refrigerators: []RefaCatDef{{
			Name: "hp", HeatSource: "a", Compressor: "MC",
			Modes: []string{"H"},
			Heat:  &RefaRating{Qo: Float64Ptr(5000), Go: Float64Ptr(0.05)},
		}},
		Pumps: []PumpCatDef{{Name: "pp", Kind: "PUMP", Type: "MyCurve", Go: Float64Ptr(0.1)}},
	}

	var e EQCAT
	// 第2・第3引数が nil = カタログファイルを一切読まない
	buildEqcat(liftedEqcat(in, nil, nil), nil, nil, &e, msgOut{})

	if len(e.Rfcmp) != 1 || e.Rfcmp[0].cname != "MC" || e.Rfcmp[0].Meff != 0.85 {
		t.Fatalf("Rfcmp = %+v", e.Rfcmp)
	}
	if e.Refaca[0].rfc == nil || e.Refaca[0].rfc.cname != "MC" {
		t.Errorf("REFA の圧縮機特性が DTO 内蔵カタログから解決されていない")
	}
	if e.Refaca[0].heat == nil || e.Refaca[0].heat.Qo != 5000 {
		t.Errorf("Refaca[0].heat = %+v", e.Refaca[0].heat)
	}
	if e.Pumpca[0].pfcmp == nil || e.Pumpca[0].pfcmp.Type != "MyCurve" ||
		e.Pumpca[0].pfcmp.dblcoeff[1] != 0.2 {
		t.Errorf("PUMP の部分負荷特性が DTO 内蔵カタログから解決されていない: %+v", e.Pumpca[0].pfcmp)
	}
}

// DTO 内蔵のカタログはファイル由来のカタログより優先される。
func TestBuildEqcat_EmbeddedCatalogTakesPrecedence(t *testing.T) {
	in := &EqcatInput{
		Compressors:   []RefCompressorSpec{{Name: "Override", Type: "R", MotorEff: 0.5}},
		Refrigerators: []RefaCatDef{{Name: "hp", Compressor: "R"}},
	}
	var e EQCAT
	buildEqcat(liftedEqcat(in, eqcatTestCompressors(), nil), nil, nil, &e, msgOut{})

	if e.Refaca[0].rfc == nil || e.Refaca[0].rfc.Meff != 0.5 {
		t.Errorf("DTO 内蔵カタログが優先されていない: %+v", e.Refaca[0].rfc)
	}
	if len(e.Rfcmp) != 2 {
		t.Errorf("Rfcmp の件数 = %d, want 2 (内蔵 + ファイル)", len(e.Rfcmp))
	}
}

// 圧縮機特性が見つからない場合は解決されない(フォールバックしない)。
func TestBuildEqcat_UnknownCompressorIsNotResolved(t *testing.T) {
	var e EQCAT
	buildEqcat(liftedEqcat(&EqcatInput{
		Refrigerators: []RefaCatDef{{Name: "hp", Compressor: "NoSuch"}},
	}, eqcatTestCompressors(), nil), nil, nil, &e, msgOut{})

	if e.Refaca[0].rfc != nil {
		t.Errorf("存在しない圧縮機タイプが解決されている: %+v", e.Refaca[0].rfc)
	}
}

// --------------------------------------------------------------------
// 4. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の EQCAT が得られる。
func TestEqcat_TextAndProgrammaticPathsAgree(t *testing.T) {
	compressors := eqcatTestCompressors()
	curves := eqcatTestCurves()

	var eText EQCAT
	buildEqcat(liftedEqcat(parseEqcat(eqcatSection(t, eqcatSampleText), stderrMsg()), compressors, curves), nil, nil, &eText, msgOut{})

	var eDTO EQCAT
	buildEqcat(liftedEqcat(eqcatSampleInput(), compressors, curves), nil, nil, &eDTO, msgOut{})

	if diff := cmp.Diff(eText, eDTO, eqcatCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で EQCAT が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(eText.Hccca) != 2 || len(eText.Pumpca) != 3 || len(eText.Refaca) != 1 {
		t.Fatalf("EQCAT の中身が想定と異なる")
	}
}

// Eqcadata(テキスト経路の入口)は parseEqcat → buildEqcat の合成であり、
// 同じ結果になる。
func TestEqcadata_IsCompositionOfParseAndBuild(t *testing.T) {
	var e1 EQCAT
	Eqcadata(NewSIMCONTL(), eqcatSection(t, eqcatSampleText), &e1, "../Base")

	var e2 EQCAT
	buildEqcat(liftedEqcat(eqcatSampleInput(), Refcmpdat(osDirFS("../Base"), stderrMsg()), PFcmpdata(osDirFS("../Base"), stderrMsg())), nil, nil, &e2, msgOut{})

	if diff := cmp.Diff(e1, e2, eqcatCmpOptions()); diff != "" {
		t.Errorf("Eqcadata と build(手組み DTO) が一致しない (-Eqcadata +dto):\n%s", diff)
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestEqcatInput_JSONRoundTrip(t *testing.T) {
	orig := parseEqcat(eqcatSection(t, eqcatSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back EqcatInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	var eA, eB EQCAT
	buildEqcat(liftedEqcat(orig, eqcatTestCompressors(), eqcatTestCurves()), nil, nil, &eA, msgOut{})
	buildEqcat(liftedEqcat(&back, eqcatTestCompressors(), eqcatTestCurves()), nil, nil, &eB, msgOut{})
	if diff := cmp.Diff(eA, eB, eqcatCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で EQCAT が一致しない (-before +after):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 5. 参照カタログ(.efl)のパース
// --------------------------------------------------------------------

func TestParseReflist(t *testing.T) {
	got := parseReflist(strings.NewReader(`! comment
Recipro     R
	   -1.4545  -0.06052   0.01143    0.0004502
	    1.376    0.05493  -0.009456  -0.0003129
	    0.5     -0.01121   0.01253    0.000606
            0.0     10.0
	    30.0    50.0
	    0.9
*
`))
	want := eqcatTestCompressors()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parseReflist (-want +got):\n%s", diff)
	}
}

func TestParsePumpfanlst(t *testing.T) {
	got := parsePumpfanlst(strings.NewReader(`! comment
FAN  C      1.000000E+00 ;
PUMP Vr     9.142860E-02    -9.142860E-02    1.000000E+00 ;
*
`), stderrMsg())
	want := []PumpFanCurveSpec{
		{Kind: "FAN", Type: "C", Coeff: [5]float64{1.0}},
		{Kind: "PUMP", Type: "Vr", Coeff: [5]float64{9.14286e-02, -9.14286e-02, 1.0}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parsePumpfanlst (-want +got):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 6. C 版の挙動の固定(実データが通らないところ)
// --------------------------------------------------------------------

// `W` で始まるキーはすべて定格軸動力になる(C 版は `*s == 'W'` の1文字判定)。
func TestParseEqcat_RefaWoIsSingleCharKey(t *testing.T) {
	in := parseEqcat(eqcatSection(t, `EQPCAT
	REFA hp m=C Wo=1234 ;
*
`), stderrMsg())
	if in.Refrigerators[0].Cool == nil || in.Refrigerators[0].Cool.Wo == nil {
		t.Fatalf("Wo が読めていない")
	}
	if *in.Refrigerators[0].Cool.Wo != 1234 {
		t.Errorf("Wo = %v, want 1234", *in.Refrigerators[0].Cool.Wo)
	}
}

// `type=P` を書かずに a0= などを書くと入力エラーになる。
func TestPumpdata_SolarCoeffRequiresTypeP(t *testing.T) {
	var d PumpCatDef
	if got := Pumpdata(PUMP_TYPE, "pp", &d); got != 0 {
		t.Fatalf("名前トークンで %d", got)
	}
	if got := Pumpdata(PUMP_TYPE, "a0=1.0", &d); got != 1 {
		t.Errorf("type=P 無しの a0= は入力エラーのはず (got %d)", got)
	}
	if got := Pumpdata(PUMP_TYPE, "type=P", &d); got != 0 {
		t.Fatalf("type=P で %d", got)
	}
	if got := Pumpdata(PUMP_TYPE, "Go=0.2", &d); got != 1 {
		t.Errorf("type=P のときの Go= は入力エラーのはず (got %d)", got)
	}
}

// 数値の解釈は NaN を作らない(番兵値 FNAN は -999 の実数)。
func TestBuildEqcat_SentinelIsNotNaN(t *testing.T) {
	var e EQCAT
	buildEqcat(liftedEqcat(&EqcatInput{Coils: []HccCatDef{{Name: "c"}}}, nil, nil), nil, nil, &e, msgOut{})
	if math.IsNaN(e.Hccca[0].et) {
		t.Errorf("et が NaN になっている")
	}
}

// --------------------------------------------------------------------
// 入力エラー時の診断メッセージ(C 版 mceqcadat.c との対応)
// --------------------------------------------------------------------

// C 版 mceqcadat.c は機器種別ごとに診断の出力形式・出力対象が3通りに分かれる。
//
//	printf(ERRFMT形式, 問題のトークン)     … PV / PIPE / DUCT / STANK / HEX /
//	                                          PUMP / FAN / REFA / HCC / BOILER
//	printf(ERRFMT形式, 機器種別キーワード) … COL / ACOL のみ
//	Eprint("<Eqcadata> XXX", 問題のトークン) … VAV / VWV / OMVAV / OAVAV /
//	                                            STHEAT / THEX / DESICCANT /
//	                                            EVPCOOLING
//
// 「問題のトークン」は、C 版の各 `*data()` が `key=value` を `*st = '\0'` で
// 切り詰めた後のもの、つまり `key` だけになる(Refadata を除く)。
// 例: C 版は `FAN f1 Qmax=100.0 ;` に対して `xxxxx Eqcadata xxxxx :  Qmax` を出す
// (比較テスト L2_equipment/fan で C 版の出力と照合済み)。
//
// 旧実装は ReadCatalogData を通る全機器種別で「機器種別キーワード」を出しており、
// どのキーが不正なのか分からなかった(既存テストデータで FAN が17回発火)。
func TestParseEqcat_InvalidKeyDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		// トークン(`=` の手前まで)を出すもの
		{"FAN", "FAN f1 Qmax=100.0 ;", "xxxxx Eqcadata xxxxx :  Qmax\n"},
		{"PUMP", "PUMP p1 nosuch=1 ;", "xxxxx Eqcadata xxxxx :  nosuch\n"},
		{"PV", "PV pv1 nosuch=1 ;", "xxxxx Eqcadata xxxxx :  nosuch\n"},
		{"PIPE", "PIPE pi1 nosuch=1 ;", "xxxxx Eqcadata xxxxx :  nosuch\n"},
		{"HEX", "HEX h1 nosuch=1 ;", "xxxxx Eqcadata xxxxx :  nosuch\n"},
		{"HCC", "HCC c1 Qmax=100.0 ;", "xxxxx Eqcadata xxxxx :  Qmax\n"},
		{"BOI", "BOI b1 nosuch=1 ;", "xxxxx Eqcadata xxxxx :  nosuch\n"},
		// 機器種別キーワードを出すもの(C 版が COL だけ `s` を出す)
		{"COL", "COL c1 nosuch=1 ;", "xxxxx Eqcadata xxxxx :  COL\n"},
		// Eprint 形式(stdout + Ferr)
		{"VAV", "VAV v1 nosuch=1 ;", "xxx <Eqcadata> VAV xxx nosuch\n"},
		{"OMVAV", "OMVAV o1 nosuch=1 ;", "xxx <Eqcadata> OMVAV xxx nosuch\n"},
		{"STHEAT", "STHEAT s1 nosuch=1 ;", "xxx <Eqcadata> STHEAT xxx nosuch\n"},
		{"THEX", "THEX t1 nosuch=1 ;", "xxx <Eqcadata> THEX xxx nosuch\n"},
		{"DESICCANT", "DESICCANT d1 nosuch=1 ;", "xxx <Eqcadata> DESICCANT xxx nosuch\n"},
		{"EVPCOOLING", "EVPCOOLING e1 nosuch=1 ;", "xxx <Eqcadata> EVAC xxx nosuch\n"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := captureMsg(func(o msgOut) {
				parseEqcat(eqcatSection(t, "EQPCAT\n\t"+c.text+"\n*\n"), o)
			})
			if !strings.Contains(out, c.want) {
				t.Errorf("診断メッセージが期待と異なる\n want に含む: %q\n got:\n%s", c.want, out)
			}
		})
	}
}

// EQPCAT 内の空行(改行トークン)は C 版の fscanf("%s") には現れないので、
// 不明な機器種別として診断を出してはいけない(旧実装は
// "xxxxx Eqcadata xxxxx :  " + 空行 を出していた)。
func TestParseEqcat_NewlineIsNotDiagnosed(t *testing.T) {
	out := captureMsg(func(o msgOut) {
		parseEqcat(eqcatSection(t, "EQPCAT\n\tBOI b1 Qo=5000 ;\n\n\tBOI b2 Qo=3000 ;\n*\n"), o)
	})
	if out != "" {
		t.Errorf("空行で診断が出ている:\n%q", out)
	}
}

// STANK の `-S` の構築は Layout を lower と同じ書き方にした語を使う。TankLayout で表せない語は
// lift の *LiftError。
func TestBuildEqcat_TankSpecFromLayout(t *testing.T) {
	spec := []string{"N=05", "C:1-5"}
	b := liftedEqcat(&EqcatInput{Tanks: []StankCatDef{{Name: "T", Spec: spec}}}, nil, nil)
	var e EQCAT
	buildEqcat(b, nil, nil, &e, msgOut{})
	if got, want := e.Stankca[0].tparm, "N=5 C:1-5 *"; got != want {
		t.Fatalf("tparm = %q, want %q", got, want)
	}
	bad := &Building{}
	bad.init()
	if err := liftEqcat(bad, &InputSection{Name: "EQPCAT", Eqcat: &EqcatInput{Tanks: []StankCatDef{{Name: "T", Spec: []string{"N=5", "X?"}}}}}, nil); err == nil {
		t.Fatalf("表せない語: err = nil, want *LiftError")
	}
	b.Tanks.items[0].Layout = &TankLayout{Divisions: 2, Ports: []TankPort{{Ident: "C", InLayer: 1, OutLayer: 2}}}
	buildEqcat(b, nil, nil, &e, msgOut{})
	if got, want := e.Stankca[0].tparm, "N=2 C:1-2 *"; got != want {
		t.Fatalf("Layout を変えた後の tparm = %q, want %q", got, want)
	}
}

// DESICCANT の直径・質量・充填密度は、SI の値をテキストの単位に逆換算して使う(元の値に戻る)。
func TestBuildEqcat_DesiccantKeepsTextUnits(t *testing.T) {
	r, ms, rows := 0.29, 3.3, 0.7
	b := liftedEqcat(&EqcatInput{Desiccants: []DesiCatDef{{Name: "D", R: &r, Ms: &ms, Rows: &rows}}}, nil, nil)
	var e EQCAT
	buildEqcat(b, nil, nil, &e, msgOut{})
	if d := e.Desica[0]; d.r != r || d.ms != ms || d.rows != rows {
		t.Fatalf("r, ms, rows = %v, %v, %v, want %v, %v, %v", d.r, d.ms, d.rows, r, ms, rows)
	}
}
