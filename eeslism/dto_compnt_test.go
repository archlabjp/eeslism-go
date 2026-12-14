package eeslism

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通ヘルパ
// --------------------------------------------------------------------

// compntSection は SYSCMP セクションのテキストから、parseCompo に渡すのと
// 同じトークン列を作る。
//
// 実運用では Eespre が論理行を1物理行に畳んでから Eeinput が
// GetSection() で切り出すため、**1エントリは必ず1行に収める**こと。
func compntSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "SYSCMP" {
		t.Fatalf("compntSection: 先頭トークンが SYSCMP ではない: %q", tok)
	}
	return tokens.GetSection()
}

// compntFixture は SYSCMP の構築に必要な建物側(室・パネル)と機器カタログを作る。
// 室・パネルは呼び出しごとに作り直す(`-Nin` が ROOM を書き換えるため)。
func compntFixture(t *testing.T) (*RMVLS, *EQCAT) {
	t.Helper()
	rmvls := &RMVLS{
		Room: []*ROOM{
			{roomInput: roomInput{Name: "LivingRoom"}, roomLinks: roomLinks{achr: []*ACHIR{{}}, trnx: make([]*TRNX, 2), rmpnl: make([]*RPANEL, 1)}},
			{roomInput: roomInput{Name: "Bedroom"}, roomLinks: roomLinks{achr: []*ACHIR{{}}}},
		},
		Rdpnl: []*RDPNL{
			{rdpnlInput: rdpnlInput{Name: "Panel1", MC: 1, Ntrm: [2]int{1, 0}, Nrp: [2]int{1, 0}}},
		},
	}
	var eqcat EQCAT
	buildEqcat(liftedEqcat(eqcatSampleInput(), eqcatTestCompressors(), eqcatTestCurves()), nil, nil, &eqcat, msgOut{})
	return rmvls, &eqcat
}

// compntCmpOptions は COMPNT から辿れる private フィールドを比較可能にする。
func compntCmpOptions() cmp.Options {
	return cmp.Options{
		roomCmpOptions(),
		eqcatCmpOptions(),
		cmp.AllowUnexported(AIRSUP{}, ACHIR{}),
	}
}

// 代表的な SYSCMP セクション。カタログ参照・組込み要素への追記・三方弁記法・
// 分岐/合流・パラメータブロックを一通り含む。
// 実データに現れない `-in` / `-out` / `-roomheff` / `-pfloor` / `Ac=` /
// `-wet <値>` も入れてある。
const compntSampleText = `SYSCMP
	Boiler -c boi1 ;
	HotPipe -c pipe1 -L 5 -env Ta ;
	Coll1 -c col1 -exs South Ac=4.5 ;
	PVpanel -c pv1 -exs South PVcap=4200 Area=32 ;
	Tank -c tank1 -room LivingRoom -Tinit 20 ;
	Tank2 -c tank1 -Tinit (25 30 35 ) ;
	StoHeat -c sth1 -room LivingRoom -Tinit 40 -PCMweight 50 ;
	Boiler2 -c boi1 -roomheff LivingRoom 0.85 ;
	VWVctl -c vwv1 -hcc Coil1 ;
	VWVctl2 -c vwv1 -pfloor Panel1 ;
	OMctl -c omvav1 -control Coll1 ;
	Coil1 -c coil1 ;
	(HotValv ColdValv) -type VT -monitor Path2 ;
	MixPoint -type C -Nin 2 ;
	BranchPt -type B -Nout 3 ;
	AirMix -type CA -Nin 2 ;
	AirBranch -type BA -Nout 2 ;
	AC1 -type RMACD -wet -V Qh=2500 Qhmax=5400 * ;
	AC2 -type HCLD -wet 85 ;
	Meter -type QMEAS ;
	CWsup -type FLI -V t=Twsup * ;
	Merge2 -in a b -out c d -env Ta ;
	LivingRoom -Nin 3 ;
*
`

// compntSampleInput は compntSampleText と同じ内容を手で組んだ DTO。
func compntSampleInput() *CompntInput {
	fp := Float64Ptr
	ip := IntPtr
	return &CompntInput{Components: []CompntDef{
		{Name: "Boiler", Catalog: "boi1"},
		{Name: "HotPipe", Catalog: "pipe1", Length: fp(5), Env: "Ta"},
		{Name: "Coll1", Catalog: "col1", Exs: "South", Ac: fp(4.5)},
		{Name: "PVpanel", Catalog: "pv1", Exs: "South", PVcap: fp(4200), Area: fp(32)},
		{Name: "Tank", Catalog: "tank1", Room: "LivingRoom", TInit: []string{"20"}},
		{Name: "Tank2", Catalog: "tank1", TInit: []string{"(25", "30", "35", ")"}},
		{
			Name: "StoHeat", Catalog: "sth1", Room: "LivingRoom",
			TInit: []string{"40"}, PCMWeight: fp(50),
		},
		{Name: "Boiler2", Catalog: "boi1", Room: "LivingRoom", RoomHeatEff: fp(0.85)},
		{Name: "VWVctl", Catalog: "vwv1", HccName: "Coil1"},
		{Name: "VWVctl2", Catalog: "vwv1", PanelName: "Panel1"},
		{Name: "OMctl", Catalog: "omvav1", Control: "Coll1"},
		{Name: "Coil1", Catalog: "coil1"},
		{Name: "HotValv", PairName: "ColdValv", Type: "VT", Monitor: "Path2"},
		{Name: "MixPoint", Type: "C", Nin: ip(2)},
		{Name: "BranchPt", Type: "B", Nout: ip(3)},
		{Name: "AirMix", Type: "CA", Nin: ip(2)},
		{Name: "AirBranch", Type: "BA", Nout: ip(2)},
		{Name: "AC1", Type: "RMACD", Wet: true, Params: []string{"Qh=2500", "Qhmax=5400"}},
		{Name: "AC2", Type: "HCLD", Wet: true, WetRHout: fp(85)},
		{Name: "Meter", Type: "QMEAS"},
		{Name: "CWsup", Type: "FLI", Params: []string{"t=Twsup"}},
		{
			Name:     "Merge2",
			InPorts:  []string{"a", "b"},
			OutPorts: []string{"c", "d"},
			Env:      "Ta",
		},
		{Name: "LivingRoom", Nin: ip(3)},
	}}
}

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

// テキストから読んだ DTO と、手で組んだ DTO が完全に一致する。
func TestParseCompo_MatchesHandBuiltDTO(t *testing.T) {
	got := parseCompo(compntSection(t, compntSampleText), stderrMsg())
	want := compntSampleInput()

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parseCompo の結果が手組み DTO と異なる (-want +got):\n%s", diff)
	}
}

// `-V` / `-S` のパラメータブロックは `*` までを丸ごと読むので、
// その中の `-wet` はキーではなくパラメータの一部になる。
func TestParseCompo_ParamBlockSwallowsDashTokens(t *testing.T) {
	in := parseCompo(compntSection(t, `SYSCMP
	AC -type RMAC -V Qh=2500 COPh=4.0 -wet * ;
*
`), stderrMsg())
	d := in.Components[0]
	want := []string{"Qh=2500", "COPh=4.0", "-wet"}
	if diff := cmp.Diff(want, d.Params); diff != "" {
		t.Errorf("Params (-want +got):\n%s", diff)
	}
	if d.Wet {
		t.Errorf("`-V` ブロック内の -wet はキーとして解釈されないはず")
	}
}

// `-in` / `-out` の並びは「次の `-` キーが現れた時点」で確定するので、
// `;` の直前にあると反映されない(C 版 eecmpdat_s.c の挙動)。
func TestParseCompo_PortListNeedsFollowingKey(t *testing.T) {
	in := parseCompo(compntSection(t, `SYSCMP
	A -in x y ;
	B -in x y -type C ;
*
`), stderrMsg())
	if in.Components[0].InPorts != nil {
		t.Errorf("A.InPorts = %v, want nil (次の `-` キーが無いので確定しない)", in.Components[0].InPorts)
	}
	if diff := cmp.Diff([]string{"x", "y"}, in.Components[1].InPorts); diff != "" {
		t.Errorf("B.InPorts (-want +got):\n%s", diff)
	}
}

// `Ac=` は `Ac-` とも書ける(C 版が '=' でも '-' でも区切る)。
func TestParseCompo_ValueTokenAcceptsHyphen(t *testing.T) {
	in := parseCompo(compntSection(t, `SYSCMP
	P1 -c pv1 PVcap-4000 Area-30 Ac-2.5 ;
*
`), stderrMsg())
	d := in.Components[0]
	if d.PVcap == nil || *d.PVcap != 4000 || d.Area == nil || *d.Area != 30 ||
		d.Ac == nil || *d.Ac != 2.5 {
		t.Errorf("PVcap=%v Area=%v Ac=%v", d.PVcap, d.Area, d.Ac)
	}
}

// --------------------------------------------------------------------
// 2. build 単体(手組み DTO から)
// --------------------------------------------------------------------

func TestBuildCompo_FromHandBuiltDTO(t *testing.T) {
	rmvls, eqcat := compntFixture(t)
	var cmpnt []*COMPNT
	var eqsys EQSYS

	buildCompo(liftedCompnt(compntSampleInput()), rmvls, eqcat, &cmpnt, &eqsys, stderrMsg())

	byName := func(n string) *COMPNT {
		t.Helper()
		c := FindCOMPNTByName(n, cmpnt)
		if c == nil {
			t.Fatalf("COMPNT %q が見つからない", n)
		}
		return c
	}

	// --- 組込みシステム要素が先頭に並ぶ ---
	if cmpnt[0].Name != CITYWATER_NAME || cmpnt[1].Name != OUTDRAIR_NAME {
		t.Fatalf("組込み要素が先頭にない: %q %q", cmpnt[0].Name, cmpnt[1].Name)
	}
	// --- 室・パネルが自動登録される。室の Nin は VENT の結線結果に依存する ---
	lr := byName("LivingRoom")
	if lr.Eqptype != ROOM_TYPE || lr.Eqp.(*ROOM) != rmvls.Room[0] {
		t.Fatalf("LivingRoom の COMPNT が ROOM に結び付いていない")
	}
	// 2*len(achr) + len(trnx) + len(rmpnl) = 2*1+2+1 = 5、さらに -Nin 3 で 2*3 加算されて 11
	if lr.Nin != 11 {
		t.Errorf("LivingRoom.Nin = %d, want 11 (5 + 2*Nasup)", lr.Nin)
	}
	if rmvls.Room[0].Nasup != 3 || len(rmvls.Room[0].Arsp) != 3 {
		t.Errorf("Nasup=%d len(Arsp)=%d, want 3/3", rmvls.Room[0].Nasup, len(rmvls.Room[0].Arsp))
	}
	pn := byName("Panel1")
	if pn.Eqptype != RDPANEL_TYPE || pn.Nin != 2+1+1+1 {
		t.Errorf("Panel1 Eqptype=%q Nin=%d", pn.Eqptype, pn.Nin)
	}

	// --- 機器名 → カタログ実体(添字で持つ) ---
	boi := byName("Boiler")
	if boi.Eqptype != BOILER_TYPE || boi.Ncat != 0 || boi.Nin != 1 || boi.Nout != 1 {
		t.Errorf("Boiler = %+v", *boi)
	}
	if eqcat.Boica[boi.Ncat].name != "boi1" {
		t.Errorf("Boiler.Ncat がカタログ boi1 を指していない")
	}
	coil := byName("Coil1")
	if coil.Eqptype != HCCOIL_TYPE || !coil.Airpathcpy || coil.Nin != 3 {
		t.Errorf("Coil1 = %+v", *coil)
	}
	// 集熱器はカタログの Ac を引き継ぎ、`Ac=` で上書きされる
	coll := byName("Coll1")
	if coll.Eqptype != COLLECTOR_TYPE || coll.Ac != 4.5 || coll.Exsname != "South" {
		t.Errorf("Coll1 Eqptype=%q Ac=%v Exsname=%q", coll.Eqptype, coll.Ac, coll.Exsname)
	}
	pv := byName("PVpanel")
	if pv.Eqptype != PV_TYPE || pv.PVcap != 4200 || pv.Area != 32 {
		t.Errorf("PVpanel PVcap=%v Area=%v", pv.PVcap, pv.Area)
	}

	// --- 名前のまま持つもの ---
	pipe := byName("HotPipe")
	if pipe.Envname != "Ta" || pipe.Nivar != 1 || pipe.Ivparm == nil || *pipe.Ivparm != 5 {
		t.Errorf("HotPipe Envname=%q Nivar=%d Ivparm=%v", pipe.Envname, pipe.Nivar, pipe.Ivparm)
	}
	if byName("VWVctl").Hccname != "Coil1" {
		t.Errorf("-hcc が Hccname に入っていない")
	}
	if byName("VWVctl2").Rdpnlname != "Panel1" {
		t.Errorf("-pfloor が Rdpnlname に入っていない")
	}
	if byName("OMctl").Omparm != "Coll1" {
		t.Errorf("-control が Omparm に入っていない")
	}
	b2 := byName("Boiler2")
	if b2.Roomname != "LivingRoom" || b2.Eqpeff != 0.85 {
		t.Errorf("-roomheff Roomname=%q Eqpeff=%v", b2.Roomname, b2.Eqpeff)
	}
	tp := func(c *COMPNT) string { return fmt.Sprintf("%q", c.tparmTokens()) }
	sh := byName("StoHeat")
	if tp(sh) != `["40"]` || sh.MPCM != 50 || sh.Roomname != "LivingRoom" {
		t.Errorf("StoHeat tparm=%s MPCM=%v", tp(sh), sh.MPCM)
	}

	// --- -Tinit / -V は C 版の同じ tparm 欄に対応する(-V は終端 "*" 付き) ---
	if got := tp(byName("Tank")); got != `["20"]` {
		t.Errorf("Tank tparm = %s", got)
	}
	if got := tp(byName("Tank2")); got != `["(25" "30" "35" ")"]` {
		t.Errorf("Tank2 tparm = %s", got)
	}
	if got := tp(byName("CWsup")); got != `["t=Twsup" "*"]` {
		t.Errorf("CWsup tparm = %s", got)
	}
	ac1 := byName("AC1")
	if tp(ac1) != `["Qh=2500" "Qhmax=5400" "*"]` || !ac1.Wetparm ||
		ac1.Ivparm == nil || *ac1.Ivparm != 90.0 {
		t.Errorf("AC1 tparm=%s Wetparm=%v Ivparm=%v", tp(ac1), ac1.Wetparm, ac1.Ivparm)
	}
	ac2 := byName("AC2")
	if ac2.Ivparm == nil || *ac2.Ivparm != 85 {
		t.Errorf("AC2.Ivparm = %v, want 85", ac2.Ivparm)
	}

	// --- 三方弁記法: 2つの COMPNT ができて相互参照する ---
	hv, cv := byName("HotValv"), byName("ColdValv")
	if hv.Valvcmp != cv || cv.Valvcmp != hv {
		t.Errorf("三方弁の相互参照ができていない")
	}
	if hv.Eqptype != TVALV_TYPE || cv.Eqptype != TVALV_TYPE {
		t.Errorf("三方弁の Eqptype = %q / %q", hv.Eqptype, cv.Eqptype)
	}
	if hv.MonPlistName != "Path2" || cv.MonPlistName != "Path2" {
		t.Errorf("-monitor が両方に入っていない")
	}

	// --- 分岐・合流 ---
	if byName("MixPoint").Nin != 2 || byName("MixPoint").Nout != 1 {
		t.Errorf("MixPoint Nin=%d Nout=%d", byName("MixPoint").Nin, byName("MixPoint").Nout)
	}
	if byName("BranchPt").Nout != 3 || byName("BranchPt").Nin != 1 {
		t.Errorf("BranchPt Nout=%d Nin=%d", byName("BranchPt").Nout, byName("BranchPt").Nin)
	}
	// 空気系の分岐・合流は湿度用のコピーが末尾に作られる
	if byName("AirMix.x") == nil || byName("AirBranch.x") == nil {
		t.Errorf("空気系の湿度用コピーが作られていない")
	}

	// --- -in / -out は個数と、各トークンの先頭1文字(識別記号) ---
	m2 := byName("Merge2")
	if m2.Nin != 2 || m2.Nout != 2 {
		t.Errorf("Merge2 Nin=%d Nout=%d", m2.Nin, m2.Nout)
	}
	if diff := cmp.Diff([]ELIOType{'a', 'b'}, m2.Idi); diff != "" {
		t.Errorf("Merge2.Idi (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]ELIOType{'c', 'd'}, m2.Ido); diff != "" {
		t.Errorf("Merge2.Ido (-want +got):\n%s", diff)
	}

	// --- 機器種別リスト(EQSYS)への登録 ---
	// _CW, _OA, CWsup の3つ
	if len(eqsys.Flin) != 3 {
		t.Errorf("Eqsys.Flin = %d, want 3", len(eqsys.Flin))
	}
	// AC1(RMACD) と AC2(HCLD)
	if len(eqsys.Hcload) != 2 {
		t.Errorf("Eqsys.Hcload = %d, want 2", len(eqsys.Hcload))
	}
	// 三方弁ペアで 2 個
	if len(eqsys.Valv) != 2 {
		t.Errorf("Eqsys.Valv = %d, want 2", len(eqsys.Valv))
	}
	if len(eqsys.Qmeas) != 1 {
		t.Errorf("Eqsys.Qmeas = %d, want 1", len(eqsys.Qmeas))
	}
	// MixPoint, AirMix と AirMix.x の 3 個
	if len(eqsys.Cnvrg) != 3 {
		t.Errorf("Eqsys.Cnvrg = %d, want 3", len(eqsys.Cnvrg))
	}
	if len(eqsys.Boi) != 2 || len(eqsys.Stank) != 2 || len(eqsys.Vav) != 2 {
		t.Errorf("Eqsys Boi=%d Stank=%d Vav=%d", len(eqsys.Boi), len(eqsys.Stank), len(eqsys.Vav))
	}
}

// 室と同名のエントリは新しい COMPNT を作らない(名前 → 組込み要素の解決)。
func TestBuildCompo_RoomEntryDoesNotCreateComponent(t *testing.T) {
	rmvls, eqcat := compntFixture(t)
	var cmpnt []*COMPNT
	var eqsys EQSYS

	buildCompo(liftedCompnt(&CompntInput{Components: []CompntDef{
		{Name: "LivingRoom", Nin: IntPtr(2)},
	}}), rmvls, eqcat, &cmpnt, &eqsys, stderrMsg())

	// _CW, _OA, LivingRoom, Bedroom, Panel1 の 5 個だけ
	if len(cmpnt) != 5 {
		names := make([]string, len(cmpnt))
		for i, c := range cmpnt {
			names[i] = c.Name
		}
		t.Fatalf("COMPNT 数 = %d, want 5: %v", len(cmpnt), names)
	}
	if rmvls.Room[0].Nasup != 2 {
		t.Errorf("Nasup = %d, want 2", rmvls.Room[0].Nasup)
	}
}

// 未知の機器名は組込み要素として解決されず、新しい機器として扱われる
// (ポインタ解決なのでフォールバックできる)。
func TestBuildCompo_UnknownNameFallsBackToNewComponent(t *testing.T) {
	rmvls, eqcat := compntFixture(t)
	var cmpnt []*COMPNT
	var eqsys EQSYS

	buildCompo(liftedCompnt(&CompntInput{Components: []CompntDef{
		{Name: "NotARoom", Nin: IntPtr(2)},
	}}), rmvls, eqcat, &cmpnt, &eqsys, stderrMsg())

	c := FindCOMPNTByName("NotARoom", cmpnt)
	if c == nil {
		t.Fatalf("新しい機器として追加されていない")
	}
	if c.Nin != 2 || len(c.Idi) != 2 {
		t.Errorf("Nin = %d, want 2", c.Nin)
	}
}

// `-in` / `-out` のトークンは先頭1文字が入出力の識別記号になる
// (C 版 eecmpdat_s.c の `idi[Ni] = *s` / `ido[No] = *s`)。
func TestBuildCompo_PortTokensBecomeIOMarks(t *testing.T) {
	rmvls, eqcat := compntFixture(t)
	var cmpnt []*COMPNT
	var eqsys EQSYS

	buildCompo(liftedCompnt(&CompntInput{Components: []CompntDef{{
		Name:     "Node",
		InPorts:  []string{"t", "x", "Wtr"},
		OutPorts: []string{"C", "H"},
		Env:      "Ta",
	}}}), rmvls, eqcat, &cmpnt, &eqsys, stderrMsg())

	c := FindCOMPNTByName("Node", cmpnt)
	if c == nil {
		t.Fatalf("Node が見つからない")
	}
	// 3文字以上のトークンでも使われるのは先頭1文字だけ
	if diff := cmp.Diff([]ELIOType{'t', 'x', 'W'}, c.Idi); diff != "" {
		t.Errorf("Idi (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]ELIOType{'C', 'H'}, c.Ido); diff != "" {
		t.Errorf("Ido (-want +got):\n%s", diff)
	}
}

// `-c` のカタログ名は、**見つからなかったとき**だけ入力エラーになる
// (C 版 `if (eqpcat(...)) Eprint(errkey, s);` … eqpcat は一致で 0 を返す)。
// C 版は警告して続けるが、Go 版は入力エラーで止める。
func TestBuildCompo_CatalogErrorOnlyWhenNotFound(t *testing.T) {
	run := func(t *testing.T, catalog string) (string, *ExitError) {
		t.Helper()
		rmvls, eqcat := compntFixture(t)
		var cmpnt []*COMPNT
		var eqsys EQSYS
		var ee *ExitError
		out := captureMsg(func(o msgOut) {
			ee = catchExitError(t, func() {
				buildCompo(liftedCompnt(&CompntInput{Components: []CompntDef{
					{Name: "X", Catalog: catalog},
				}}), rmvls, eqcat, &cmpnt, &eqsys, o)
			})
		})
		return out, ee
	}

	// カタログにある名前 → 何も言わない
	if out, ee := run(t, "boi1"); strings.Contains(out, "Compodata") || ee != nil {
		t.Errorf("既知のカタログ名でエラーが出た(%v):\n%s", ee, out)
	}
	// カタログに無い名前 → 入力エラーで止まる
	out, ee := run(t, "nosuchcat")
	if ee == nil || !strings.Contains(out, "Compodata") || !strings.Contains(out, "nosuchcat") {
		t.Errorf("未知のカタログ名で止まらない(%v):\n%s", ee, out)
	}
}

// eqpcat は「カタログが見つかったら true」。
// C 版は一致で 0 / 未発見で 1 を返す逆向きの規約なので、移植時に取り違えやすい。
func TestEqpcat_ReturnsTrueOnlyWhenFound(t *testing.T) {
	_, eqcat := compntFixture(t)

	var eqsys EQSYS
	c := NewCOMPNT()
	if !eqpcat("boi1", c, eqcat, &eqsys) {
		t.Errorf("eqpcat(\"boi1\") = false, want true")
	}
	if c.Eqptype != BOILER_TYPE {
		t.Errorf("Eqptype = %q, want %q", c.Eqptype, BOILER_TYPE)
	}

	c2 := NewCOMPNT()
	if eqpcat("nosuchcat", c2, eqcat, &eqsys) {
		t.Errorf("eqpcat(\"nosuchcat\") = true, want false")
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の COMPNT が得られる。
func TestCompo_TextAndProgrammaticPathsAgree(t *testing.T) {
	rmText, eqcatText := compntFixture(t)
	var cmpText []*COMPNT
	var eqsysText EQSYS
	Compodata(compntSection(t, compntSampleText), rmText, eqcatText, &cmpText, &eqsysText, stderrMsg())

	rmDTO, eqcatDTO := compntFixture(t)
	var cmpDTO []*COMPNT
	var eqsysDTO EQSYS
	buildCompo(liftedCompnt(compntSampleInput()), rmDTO, eqcatDTO, &cmpDTO, &eqsysDTO, stderrMsg())

	if diff := cmp.Diff(cmpText, cmpDTO, compntCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で COMPNT が一致しない (-text +dto):\n%s", diff)
	}
	if diff := cmp.Diff(rmText.Room, rmDTO.Room, compntCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で ROOM が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(cmpText) < 25 {
		t.Fatalf("COMPNT 数 = %d, 想定より少ない", len(cmpText))
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestCompntInput_JSONRoundTrip(t *testing.T) {
	orig := parseCompo(compntSection(t, compntSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back CompntInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	rmA, eqcatA := compntFixture(t)
	var cmpA []*COMPNT
	var eqsysA EQSYS
	buildCompo(liftedCompnt(orig), rmA, eqcatA, &cmpA, &eqsysA, stderrMsg())

	rmB, eqcatB := compntFixture(t)
	var cmpB []*COMPNT
	var eqsysB EQSYS
	buildCompo(liftedCompnt(&back), rmB, eqcatB, &cmpB, &eqsysB, stderrMsg())

	if diff := cmp.Diff(cmpA, cmpB, compntCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で COMPNT が一致しない (-before +after):\n%s", diff)
	}
}

// SYSCMP だけの lift は組込み要素(_CW・_OA・室)と同じ名前の行も要素にし、Building で表せない
// 書き方は最初のものを *LiftError にして読み続ける(liftSection)。
func TestLiftedCompnt_KeepsBuiltinRows(t *testing.T) {
	nin := 2
	in := &CompntInput{Components: []CompntDef{
		{Name: CITYWATER_NAME, Type: FLIN_TYPE, Params: []string{"t=Twsup"}},
		{Name: "Room1", Nin: &nin},
		{Name: "B", Catalog: "boi", Type: VALV_TYPE, Params: []string{"??"}},
	}}
	b, err := liftSection(&InputSection{Name: "SYSCMP", Compnt: in}, nil)
	var le *LiftError
	if !errors.As(err, &le) || !strings.Contains(le.Msg, "B -V") {
		t.Fatalf("err = %v, want *LiftError for B -V", err)
	}
	var names []string
	for _, d := range b.refs().components().Components {
		names = append(names, d.Name)
	}
	if got, want := strings.Join(names, " "), CITYWATER_NAME+" Room1 B"; got != want {
		t.Fatalf("要素 = %q, want %q", got, want)
	}
}
