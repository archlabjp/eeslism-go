// CONTL セクションの DTO 層(dto_contl.go / escntldat.go の parseContl・buildContl)のテスト。
//
// 検証したいこと:
//  1. parseContl: トークン列 → DTO が入力ファイルの意味論どおりであること
//     (`LOAD` と `-e` が「次の設定式に係る文脈」として設定式に貼り付くこと)
//  2. buildContl: **手で組んだ DTO** から CONTL / CTLIF / CTLST が構築できること
//     (= プログラマティック経路が動く証拠)。SCHDL / EXSF / MPATH・PLIST /
//     COMPNT / WDAT の名前解決がすべて DTO 経由でできること
//  3. 名前解決に失敗しても panic せず、C 版と同じく nil ポインタが入ること
//     (コミット 4285af7 の回帰防止)
//  4. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の CONTL が得られること。JSON 往復でも変わらないこと
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// ただし比較ケースの CONTL は
//
//	`<変数>=<値>` / `if (...)` / `LOAD` / `LOAD:H` / `-e` / `TVALV` /
//	比較演算子 `>` `<` `==` / 右辺 `ON` `OFF` `COOL` `HEAT` `<スケジュール名>` `<数値>`
//
// しか使っておらず、
//
//	`AND` / `OR` / `LOAD:C` / `LOAD:<切替スケジュール名>` /
//	2変数条件 `A-B` / 比較演算子 `>=` `<=` `!=` / 右辺のクォート付き1文字 `'X'` /
//	`Ta` `xa` `RHa` `ha` `Twsup` `Ihol` / `<方位名>_Idre` `_Idf` `_Iw` /
//	`<末端経路名>_G` / `<機器名>_Taout`
//
// は**比較テストが一度も通らない**。その空白をここで埋める。
package eeslism

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通のテストフィクスチャ
// --------------------------------------------------------------------

// contlFixture は buildContl / Contrldata に渡す参照先一式。
type contlFixture struct {
	Simc   *SIMCONTL
	Compnt []*COMPNT
	Mpath  []*MPATH
	Wd     *WDAT
	Exsf   *EXSFS
	Schdl  *SCHDL
}

// newContlFixture は CONTL のテストで共有する参照先を組み立てる。
// buildContl は参照先(VALV.Org、BOI.Load、ELOUT.Eldobj など)を破壊的に
// 書き換えるのでテストごとに作り直す。
func newContlFixture() *contlFixture {
	boiler := &COMPNT{
		Name:    "Boiler",
		Eqptype: BOILER_TYPE,
		Eqp:     &BOI{Name: "Boiler"},
		Nout:    1,
		Elouts:  []*ELOUT{{Fluid: WATER_FLD}},
	}
	boiler.Elouts[0].Cmp = boiler

	coil := &COMPNT{
		Name:    "Coil",
		Eqptype: HCCOIL_TYPE,
		Nout:    1,
		Elouts:  []*ELOUT{{Fluid: AIRa_FLD}},
	}
	coil.Elouts[0].Cmp = coil

	// 弁は Nout=0 にしておく。compntvptr は `<名前>_value` を解決できずに
	// valv_vptr へフォールバックする(C版と同じ経路)。
	hotValv := &COMPNT{
		Name:    "HotValv",
		Eqptype: VALV_TYPE,
		Eqp:     &VALV{Name: "HotValv"},
	}

	plist := &PLIST{Name: "HeatBranch", Control: OFF_SW, G: 1.5}
	mpath := &MPATH{Name: "HeatPath", Control: OFF_SW, Plist: []*PLIST{plist}}

	return &contlFixture{
		Simc:   &SIMCONTL{},
		Compnt: []*COMPNT{boiler, coil, hotValv},
		Mpath:  []*MPATH{mpath},
		Wd:     &WDAT{T: 15.0, X: 0.008, RH: 60.0, H: 35000.0, Twsup: 12.0, Ihor: 400.0},
		Exsf:   &EXSFS{Exs: []*EXSF{{Name: "South", Idre: 100.0, Idf: 50.0, Iw: 150.0}}},
		// Val / Isw はスケジュールと同数を確保してから配る(アドレス共有の不変条件)
		Schdl: &SCHDL{
			Sch: []SCH{{name: "Tset"}, {name: "Tbo"}},
			Val: []float64{22.0, 60.0},
			Scw: []SCH{{name: "ACMode"}, {name: "HeatSched"}},
			Isw: []ControlSWType{HEATING_SW, ON_SW},
		},
	}
}

// contlSection は CONTL セクションを Eeinput と同じ形(GetSection 済み)で切り出す。
func contlSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "CONTL" {
		t.Fatalf("contlSection: 先頭トークンが CONTL ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な CONTL セクション。実データに現れない構文を意図的に含む。
//
// 注意: 実際の入力は eespre.go の前処理で1エントリ1行に整形されてから
// Contrldata に渡るので、ここでも1エントリを1行に書く。
const contlSampleText = `CONTL
	HeatPath=HeatSched ;
	if (Ta > 10) AND (xa < 0.02) AND (South_Idre >= 100) OR (HeatBranch_G != 0) HeatPath=OFF ;
	if (Coil_Taout-Ta <= 5) HeatPath=ON ;
	if (HeatPath == 'X') HeatPath=COOL ;
	LOAD -e Boiler Boiler_Tout=Tbo ;
	LOAD:H Boiler_Tout=60 ;
	LOAD:C Boiler_Tout=7 ;
	LOAD:ACMode Boiler_Tout=Tset ;
	HotValv=0.8 ;
	if (HotValv_value == 0.5) HeatPath=OFF ;
*
`

func strptr(s string) *string { return &s }

// contlSampleInput は contlSampleText と等価な DTO を手で組み立てたもの。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func contlSampleInput() *ContlInput {
	return &ContlInput{
		Controls: []ContlDef{
			{Sets: []ContlSet{{Lft: "HeatPath", Rgt: "HeatSched"}}},
			{
				If: &ContlCond{Lft1: "Ta", Op: ">", Rgt: "10"},
				And: []ContlCond{
					{Lft1: "xa", Op: "<", Rgt: "0.02"},
					{Lft1: "South_Idre", Op: ">=", Rgt: "100"},
				},
				Or:   &ContlCond{Lft1: "HeatBranch_G", Op: "!=", Rgt: "0"},
				Sets: []ContlSet{{Lft: "HeatPath", Rgt: "OFF"}},
			},
			{
				If:   &ContlCond{Lft1: "Coil_Taout", Lft2: strptr("Ta"), Op: "<=", Rgt: "5"},
				Sets: []ContlSet{{Lft: "HeatPath", Rgt: "ON"}},
			},
			{
				If:   &ContlCond{Lft1: "HeatPath", Op: "==", Rgt: "'X'"},
				Sets: []ContlSet{{Lft: "HeatPath", Rgt: "COOL"}},
			},
			{Sets: []ContlSet{{
				Load: &ContlLoad{}, LoadComp: "Boiler", Lft: "Boiler_Tout", Rgt: "Tbo",
			}}},
			{Sets: []ContlSet{{
				Load: &ContlLoad{Switch: strptr("H")}, Lft: "Boiler_Tout", Rgt: "60",
			}}},
			{Sets: []ContlSet{{
				Load: &ContlLoad{Switch: strptr("C")}, Lft: "Boiler_Tout", Rgt: "7",
			}}},
			{Sets: []ContlSet{{
				Load: &ContlLoad{Switch: strptr("ACMode")}, Lft: "Boiler_Tout", Rgt: "Tset",
			}}},
			{Sets: []ContlSet{{Lft: "HotValv", Rgt: "0.8"}}},
			{
				If:   &ContlCond{Lft1: "HotValv_value", Op: "==", Rgt: "0.5"},
				Sets: []ContlSet{{Lft: "HeatPath", Rgt: "OFF"}},
			},
		},
	}
}

// buildContlFrom は DTO から内部モデルを組み立てて返すヘルパ。
func buildContlFrom(in *ContlInput, f *contlFixture) ([]*CONTL, []*CTLIF, []*CTLST) {
	var ct []*CONTL
	var ci []*CTLIF
	var cs []*CTLST
	buildContl(in, &ct, &ci, &cs, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
	return ct, ci, cs
}

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

func TestParseContl(t *testing.T) {
	got := parseContl(contlSection(t, contlSampleText))

	if diff := cmp.Diff(contlSampleInput(), got); diff != "" {
		t.Errorf("parseContl の結果が期待と異なる (-want +got):\n%s", diff)
	}
}

// `LOAD` の4形態が Switch の presence で区別できること。
// `LOAD`(`:` 無し) は nil、`LOAD:` は空文字列を指す非 nil ポインタになる。
func TestParseContl_LoadForms(t *testing.T) {
	in := parseContl(contlSection(t, `CONTL
	LOAD a=1 ;
	LOAD: b=1 ;
	LOAD:H c=1 ;
	LOAD:C d=1 ;
	LOAD:MySched e=1 ;
*
`))

	want := []*string{nil, strptr(""), strptr("H"), strptr("C"), strptr("MySched")}
	if len(in.Controls) != len(want) {
		t.Fatalf("エントリ数 = %d, want %d", len(in.Controls), len(want))
	}
	for i, w := range want {
		got := in.Controls[i].Sets[0].Load
		if got == nil {
			t.Fatalf("エントリ%d: Load が nil", i)
		}
		if diff := cmp.Diff(w, got.Switch); diff != "" {
			t.Errorf("エントリ%d: Switch が期待と異なる (-want +got):\n%s", i, diff)
		}
	}
}

// `LOAD` は設定式1つで消費される(C版が `load = NULL` するのと同じ)。
func TestParseContl_LoadIsConsumedByFirstSet(t *testing.T) {
	in := parseContl(contlSection(t, "CONTL\n\tLOAD -e Boiler a=1 b=2 ;\n*\n"))

	sets := in.Controls[0].Sets
	if len(sets) != 2 {
		t.Fatalf("設定式の数 = %d, want 2", len(sets))
	}
	if sets[0].Load == nil || sets[0].LoadComp != "Boiler" {
		t.Errorf("1つ目の設定式に LOAD 文脈が付いていない: %+v", sets[0])
	}
	if sets[1].Load != nil || sets[1].LoadComp != "" {
		t.Errorf("2つ目の設定式に LOAD 文脈が残っている: %+v", sets[1])
	}
}

// `LOAD` は `-e` を解除する(C版 `loadcmp = NULL`)。
// したがって `-e` を `LOAD` より前に書いても効かない。
func TestParseContl_LoadResetsLoadComp(t *testing.T) {
	in := parseContl(contlSection(t, "CONTL\n\t-e Boiler LOAD a=1 ;\n*\n"))

	if got := in.Controls[0].Sets[0].LoadComp; got != "" {
		t.Errorf("LOAD より前の -e が残っている: %q", got)
	}
}

// 3つ目以降の AND も DTO には並ぶ(内部モデルでは AndAndCif が上書きされる)。
func TestParseContl_MultipleAnd(t *testing.T) {
	in := parseContl(contlSection(t,
		"CONTL\n\tif (Ta > 1) AND (Ta > 2) AND (Ta > 3) a=1 ;\n*\n"))

	if got := len(in.Controls[0].And); got != 2 {
		t.Fatalf("AND の数 = %d, want 2", got)
	}
	if in.Controls[0].And[1].Rgt != "3" {
		t.Errorf("2つ目の AND = %+v", in.Controls[0].And[1])
	}
}

// TVALV は `;` を消費せず、エントリ末尾の `;` を呼び出し元に読ませる。
func TestParseContl_Tvalv(t *testing.T) {
	in := parseContl(contlSection(t, `CONTL
	TVALV HotValv -init 0.5 -Tout Tdhw ;
	Path=ON ;
*
`))

	if len(in.Controls) != 2 {
		t.Fatalf("エントリ数 = %d, want 2 (TVALV が `;` を食い過ぎている可能性)", len(in.Controls))
	}
	want := &ContlValv{Name: "HotValv", Init: "0.5", Tout: "Tdhw"}
	if diff := cmp.Diff(want, in.Controls[0].Valv); diff != "" {
		t.Errorf("TVALV の DTO が期待と異なる (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]ContlSet{{Lft: "Path", Rgt: "ON"}}, in.Controls[1].Sets); diff != "" {
		t.Errorf("TVALV の次のエントリが読めていない (-want +got):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 2. 条件式の parse
// --------------------------------------------------------------------

// 2変数条件 `A-B op C` は `-` の**直後**から2つ目の変数になる。
//
// C版 escntldat.c は `st = strchr(lft,'-'); *st = '\0'; st++;` としており、
// 旧 Go 版は切り詰め後の `lft[st:]`(常に空文字列)を渡していたうえ、
// 診断側の `lft[st+1:]` が範囲外で panic していた。DTO 化で C 版に揃えた。
func TestParseContlCond_TwoVariableForm(t *testing.T) {
	got := parseContlCond("Room1_Tr-Room2_Tr >= 3")

	want := &ContlCond{Lft1: "Room1_Tr", Lft2: strptr("Room2_Tr"), Op: ">=", Rgt: "3"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("2変数条件の parse が期待と異なる (-want +got):\n%s", diff)
	}
}

// `-` が無ければ Lft2 は nil(presence が意味を持つので `*string`)。
func TestParseContlCond_SingleVariableFormHasNilLft2(t *testing.T) {
	if got := parseContlCond("Ta > 10"); got.Lft2 != nil {
		t.Errorf("Lft2 = %q, want nil", *got.Lft2)
	}
	// `A-` は「`-` は書かれたが2つ目の変数が空」。nil と区別できる必要がある。
	if got := parseContlCond("Ta- > 10"); got.Lft2 == nil || *got.Lft2 != "" {
		t.Errorf("`Ta-` の Lft2 = %v, want 空文字列を指す非 nil", got.Lft2)
	}
}

// 3要素に分解できない条件式はゼロ値の ContlCond になり、build は何もしない。
func TestParseContlCond_MalformedIsEmpty(t *testing.T) {
	got := parseContlCond("Ta>10")
	if !got.isEmpty() {
		t.Fatalf("分解できない条件式が空になっていない: %+v", got)
	}

	f := newContlFixture()
	ctlif := NewCTLIF()
	buildContlCond(got, ctlif, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
	if ctlif.Type != ' ' || ctlif.Op != ' ' || ctlif.Nlft != 0 {
		t.Errorf("空の条件式で CTLIF が書き換わった: %+v", ctlif)
	}
}

// 比較演算子6種がすべて内部コードに落ちること(実データは3種しか使わない)。
func TestBuildContlCond_AllOperators(t *testing.T) {
	f := newContlFixture()
	cases := map[string]byte{">": 'g', ">=": 'G', "<": 'l', "<=": 'L', "==": 'E', "!=": 'N'}
	for op, want := range cases {
		ctlif := NewCTLIF()
		buildContlCond(&ContlCond{Lft1: "Ta", Op: op, Rgt: "10"}, ctlif,
			f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
		if ctlif.Op != want {
			t.Errorf("演算子 %q → %q, want %q", op, ctlif.Op, want)
		}
	}
}

// --------------------------------------------------------------------
// 3. build 単体(手で組んだ DTO から)
// --------------------------------------------------------------------

// 設定値スケジュール・切替スケジュール・気象・方位面・経路・末端経路・機器の
// 7つの名前空間がすべて DTO 経由で解決できること。
func TestBuildContl_ResolvesAllNamespaces(t *testing.T) {
	f := newContlFixture()
	ct, ci, cs := buildContlFrom(contlSampleInput(), f)

	if len(ct) != 10 || len(cs) != 10 {
		t.Fatalf("CONTL/CTLST の数 = %d/%d, want 10/10", len(ct), len(cs))
	}
	// if 1 + AND 2 + OR 1 + if 1 + if 1 + if 1 = 7
	if len(ci) != 7 {
		t.Fatalf("CTLIF の数 = %d, want 7", len(ci))
	}

	// (a) MPATH: 経路名 → &MPATH.Control、経路そのものが CTLST.Path に入る
	if got := ct[0].Cst; got.Lft.S != &f.Mpath[0].Control {
		t.Errorf("経路名が &MPATH.Control に解決されていない")
	} else if got.PathType != MAIN_CPTYPE || got.Path != f.Mpath[0] {
		t.Errorf("CTLST.Path = %v/%q, want *MPATH/%q", got.Path, got.PathType, MAIN_CPTYPE)
	}
	// (b) SCHDL 切替: 右辺のスケジュール名 → &Schdl.Isw[i]
	if ct[0].Cst.Rgt.S != &f.Schdl.Isw[1] {
		t.Errorf("右辺の切替スケジュール名が &Schdl.Isw[1] に解決されていない")
	}

	// (c) WDAT: Ta / xa
	cond := ct[1]
	if cond.Type != 'c' {
		t.Errorf("条件付き制御の Type = %q, want 'c'", cond.Type)
	}
	if cond.Cif.Lft1.V != &f.Wd.T {
		t.Errorf("`Ta` が &Wd.T に解決されていない")
	}
	if cond.AndCif.Lft1.V != &f.Wd.X {
		t.Errorf("`xa` が &Wd.X に解決されていない")
	}
	// (d) EXSF: <方位名>_Idre
	if cond.AndAndCif.Lft1.V != &f.Exsf.Exs[0].Idre {
		t.Errorf("`South_Idre` が &EXSF.Idre に解決されていない")
	}
	// (e) PLIST: <末端経路名>_G
	if cond.OrCif.Lft1.V != &f.Mpath[0].Plist[0].G {
		t.Errorf("`HeatBranch_G` が &PLIST.G に解決されていない")
	}
	if cond.Cif.Op != 'g' || cond.AndCif.Op != 'l' ||
		cond.AndAndCif.Op != 'G' || cond.OrCif.Op != 'N' {
		t.Errorf("比較演算子が期待と異なる: %q %q %q %q",
			cond.Cif.Op, cond.AndCif.Op, cond.AndAndCif.Op, cond.OrCif.Op)
	}

	// (f) COMPNT: <機器名>_Taout(2変数条件の1つ目)
	two := ct[2].Cif
	if two.Nlft != 2 {
		t.Fatalf("2変数条件の Nlft = %d, want 2", two.Nlft)
	}
	if two.Lft1.V != &f.Compnt[1].Elouts[0].Sysv {
		t.Errorf("`Coil_Taout` が &ELOUT.Sysv に解決されていない")
	}
	if two.Lft2.V != &f.Wd.T {
		t.Errorf("2変数条件の2つ目が &Wd.T に解決されていない")
	}

	// (g) 右辺のクォート付き1文字(切替型のときだけ有効)
	if q := ct[3].Cif.Rgt.S; q == nil || *q != ControlSWType('X') {
		t.Errorf("`'X'` が切替値に解決されていない: %v", q)
	}
	if s := ct[3].Cst.Rgt.S; s == nil || *s != COOLING_SW {
		t.Errorf("`COOL` が切替値に解決されていない: %v", s)
	}

	// (h) VALV: 機器名だけなら開度、`_value` でも開度
	valv := f.Compnt[2].Eqp.(*VALV)
	if ct[8].Cst.Lft.V != &valv.X {
		t.Errorf("弁名が &VALV.X に解決されていない")
	}
	if valv.Org != 'y' {
		t.Errorf("VALV.Org = %q, want 'y'", valv.Org)
	}
	if ct[9].Cif.Lft1.V != &valv.X {
		t.Errorf("`HotValv_value` が &VALV.X に解決されていない")
	}
}

// LOAD の4形態が負荷モードのポインタに落ち、ボイラに結線されること。
func TestBuildContl_LoadModes(t *testing.T) {
	f := newContlFixture()
	ct, _, _ := buildContlFrom(contlSampleInput(), f)

	boi := f.Compnt[0].Eqp.(*BOI)
	// 4つの LOAD エントリはすべて &BOI.Toset を左辺にする
	for _, i := range []int{4, 5, 6, 7} {
		if ct[i].Cst.Lft.V != &boi.Toset {
			t.Errorf("エントリ%d: 左辺が &BOI.Toset に解決されていない", i)
		}
	}
	// 最後に処理された LOAD:ACMode が BOI.Load に残る(切替スケジュール参照)
	if boi.Load != &f.Schdl.Isw[0] {
		t.Errorf("`LOAD:ACMode` が &Schdl.Isw[0] に解決されていない")
	}
	// ELOUT の負荷監視結線が張られていること(loadptr の副作用)
	eo := f.Compnt[0].Elouts[0]
	if eo.Eldobj != eo || eo.Emonitr != eo {
		t.Errorf("負荷監視の結線が張られていない: Eldobj=%v Emonitr=%v", eo.Eldobj, eo.Emonitr)
	}
}

// `LOAD` 単独 / `LOAD:H` / `LOAD:C` がそれぞれの負荷モードになること。
func TestBuildContl_LoadModeValues(t *testing.T) {
	cases := []struct {
		name string
		sw   *string
		want ControlSWType
	}{
		{"LOAD", nil, HEATCOOL_LOAD},
		{"LOAD:H", strptr("H"), HEATING_LOAD},
		{"LOAD:C", strptr("C"), COOLING_LOAD},
	}
	for _, c := range cases {
		f := newContlFixture()
		buildContlFrom(&ContlInput{Controls: []ContlDef{{Sets: []ContlSet{{
			Load: &ContlLoad{Switch: c.sw}, Lft: "Boiler_Tout", Rgt: "50",
		}}}}}, f)

		boi := f.Compnt[0].Eqp.(*BOI)
		if boi.Load == nil || *boi.Load != c.want {
			t.Errorf("%s: BOI.Load = %v, want %q", c.name, boi.Load, c.want)
		}
	}
}

// `LOAD:<未定義の切替スケジュール名>` は入力エラーになり、
// その設定式は通常のシステム変数への代入として扱われる(C版と同じ)。
func TestBuildContl_UnknownLoadScheduleFallsBackToPlainSet(t *testing.T) {
	f := newContlFixture()
	ct, _, _ := buildContlFrom(&ContlInput{Controls: []ContlDef{{Sets: []ContlSet{{
		Load: &ContlLoad{Switch: strptr("NoSuchSched")}, Lft: "HeatPath", Rgt: "ON",
	}}}}}, f)

	if ct[0].Cst == nil {
		t.Fatalf("設定式が破棄されている")
	}
	if ct[0].Cst.Lft.S != &f.Mpath[0].Control {
		t.Errorf("LOAD が無効化されず通常の代入になっていない")
	}
	if boi := f.Compnt[0].Eqp.(*BOI); boi.Load != nil {
		t.Errorf("負荷モードが設定されてしまっている: %v", boi.Load)
	}
}

// 名前解決に失敗しても panic せず、C版と同じく nil ポインタが入る。
// (コミット 4285af7「ctlvptr 失敗時に型アサーションで panic」の回帰防止)
func TestBuildContl_UnresolvedNameLeavesNilWithoutPanic(t *testing.T) {
	f := newContlFixture()

	in := &ContlInput{Controls: []ContlDef{
		{
			If:   &ContlCond{Lft1: "NoSuchThing_Ts", Op: ">", Rgt: "25"},
			Sets: []ContlSet{{Lft: "NoSuchPath", Rgt: "1"}},
		},
		{
			// 2変数条件の2つ目が解決できない場合
			If: &ContlCond{Lft1: "Ta", Lft2: strptr("NoSuchThing"), Op: ">", Rgt: "1"},
		},
		{
			// 右辺が解決できない場合
			Sets: []ContlSet{{Lft: "HeatPath", Rgt: "NoSuchValue"}},
		},
	}}

	ct, ci, _ := buildContlFrom(in, f)

	if len(ct) != 3 || len(ci) != 2 {
		t.Fatalf("CONTL/CTLIF の数 = %d/%d, want 3/2", len(ct), len(ci))
	}
	if ci[0].Lft1.V != nil || ci[0].Lft1.S != nil {
		t.Errorf("解決できなかった左辺に nil 以外が入っている: %+v", ci[0].Lft1)
	}
	if ct[0].Cst != nil {
		t.Errorf("設定式の名前解決に失敗したのに Cst が nil でない")
	}
	// 2変数条件の2つ目が解決できないときは1変数条件のまま
	if ci[1].Nlft != 1 {
		t.Errorf("Nlft = %d, want 1", ci[1].Nlft)
	}
	if ct[2].Cst != nil {
		t.Errorf("右辺の名前解決に失敗したのに Cst が nil でない")
	}
}

// TVALV のエントリは CONTL を作らない(C版が `Contl--; Ctlst--;` するのと同じ)。
func TestBuildContl_TvalvEntryIsDropped(t *testing.T) {
	f := newContlFixture()
	valv := f.Compnt[2].Eqp.(*VALV)
	// buildValvControl は末端経路の最終要素を辿るので最小限の結線を用意する。
	valv.Plist = &PLIST{Pelm: []*PELM{{Cmp: &COMPNT{Name: "Pump", Nin: 0}}}}

	ct, _, cs := buildContlFrom(&ContlInput{Controls: []ContlDef{
		{Valv: &ContlValv{Name: "HotValv", Init: "0.5"}},
		{Sets: []ContlSet{{Lft: "HeatPath", Rgt: "ON"}}},
	}}, f)

	if len(ct) != 1 || len(cs) != 1 {
		t.Fatalf("CONTL/CTLST の数 = %d/%d, want 1/1 (TVALV のエントリが残っている)",
			len(ct), len(cs))
	}
	if valv.Xinit == nil || *valv.Xinit != 0.5 {
		t.Errorf("VALV.Xinit = %v, want 0.5", valv.Xinit)
	}
	if valv.Org != 'y' {
		t.Errorf("VALV.Org = %q, want 'y'", valv.Org)
	}
}

// --------------------------------------------------------------------
// 4. 往復の同値性
// --------------------------------------------------------------------

// contlCmpOptions は CONTL から辿れる構造体を比較可能にする。
// CTLST.Path は *MPATH / *PLIST を保持するので、そこから辿れる範囲も対象になる。
func contlCmpOptions() cmp.Options {
	return cmp.Options{cmp.AllowUnexported(SCH{})}
}

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の CONTL が得られる。
func TestContl_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Contrldata(= parseContl → buildContl)
	fText := newContlFixture()
	var ctText []*CONTL
	var ciText []*CTLIF
	var csText []*CTLST
	Contrldata(contlSection(t, contlSampleText), &ctText, &ciText, &csText,
		fText.Simc, fText.Compnt, fText.Mpath, fText.Wd, fText.Exsf, fText.Schdl)

	// (b) プログラマティック経路: 手で組んだ DTO → buildContl
	fDTO := newContlFixture()
	ctDTO, ciDTO, csDTO := buildContlFrom(contlSampleInput(), fDTO)

	if diff := cmp.Diff(ctText, ctDTO, contlCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で CONTL が一致しない (-text +dto):\n%s", diff)
	}
	if diff := cmp.Diff(ciText, ciDTO, contlCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で CTLIF が一致しない (-text +dto):\n%s", diff)
	}
	if diff := cmp.Diff(csText, csDTO, contlCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で CTLST が一致しない (-text +dto):\n%s", diff)
	}

	// 参照先(フィクスチャ側)も同じ状態になっている
	if diff := cmp.Diff(fText.Compnt[0].Eqp.(*BOI).Toset, fDTO.Compnt[0].Eqp.(*BOI).Toset); diff != "" {
		t.Errorf("BOI が一致しない: %s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(ctText) != 10 || len(ciText) != 7 {
		t.Fatalf("テキスト経路が期待どおり構築できていない: CONTL=%d CTLIF=%d",
			len(ctText), len(ciText))
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestContlInput_JSONRoundTrip(t *testing.T) {
	orig := parseContl(contlSection(t, contlSampleText))

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back ContlInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ CONTL が組める
	fA := newContlFixture()
	ctA, ciA, csA := buildContlFrom(orig, fA)

	fB := newContlFixture()
	ctB, ciB, csB := buildContlFrom(&back, fB)

	if diff := cmp.Diff(ctA, ctB, contlCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で CONTL が一致しない (-before +after):\n%s", diff)
	}
	if diff := cmp.Diff(ciA, ciB, contlCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で CTLIF が一致しない (-before +after):\n%s", diff)
	}
	if diff := cmp.Diff(csA, csB, contlCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で CTLST が一致しない (-before +after):\n%s", diff)
	}
}
