// CONTL セクションの DTO 層(dto_contl.go / escntldat.go の parseContl・buildContl)のテスト。
//
// 検証したいこと:
//  1. parseContl: トークン列 → DTO が入力ファイルの意味論どおりであること
//     (`LOAD` と `-e` が「次の設定式に係る文脈」として設定式に貼り付くこと)
//  2. buildContl: **手で組んだ DTO** から CONTL / CTLIF / CTLST が構築できること
//     (= プログラマティック経路が動く証拠)。SCHDL / EXSF / MPATH・PLIST /
//     COMPNT / WDAT の名前解決がすべて DTO 経由でできること
//  3. 名前解決に失敗したら素の panic ではなく入力エラー(*ExitError)で止まること
//     (コミット 4285af7 の回帰防止。C 版は nil ポインタのまま続ける)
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
	"strings"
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
	buildContl(liftedContl(in), &ct, &ci, &cs, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
	return ct, ci, cs
}

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

func TestParseContl(t *testing.T) {
	got := parseContl(contlSection(t, contlSampleText), stderrMsg())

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
`), stderrMsg())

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
	in := parseContl(contlSection(t, "CONTL\n\tLOAD -e Boiler a=1 b=2 ;\n*\n"), stderrMsg())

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
// したがって `-e` を `LOAD` より前に書いても効かない。C版は黙って捨てるが、
// Go 版は LOAD の無い `-e` を入力エラーにする。
func TestParseContl_LoadResetsLoadComp(t *testing.T) {
	var ee *ExitError
	out := captureMsg(func(o msgOut) {
		ee = catchExitError(t, func() {
			parseContl(contlSection(t, "CONTL\n\t-e Boiler LOAD a=1 ;\n*\n"), o)
		})
	})
	if ee == nil || !strings.Contains(out, "<Contrldata>") || !strings.Contains(out, "LOAD の後ろにだけ書けます") {
		t.Errorf("LOAD より前の -e で止まらない(%v):\n%s", ee, out)
	}

	// LOAD の後ろの -e は使われる
	in := parseContl(contlSection(t, "CONTL\n\tLOAD -e Boiler a=1 ;\n*\n"), stderrMsg())
	if got := in.Controls[0].Sets[0].LoadComp; got != "Boiler" {
		t.Errorf("LOAD の後ろの -e = %q, want Boiler", got)
	}
}

// 3つ目以降の AND も DTO には並ぶ(内部モデルでは AndAndCif が上書きされる)。
func TestParseContl_MultipleAnd(t *testing.T) {
	in := parseContl(contlSection(t,
		"CONTL\n\tif (Ta > 1) AND (Ta > 2) AND (Ta > 3) a=1 ;\n*\n"), stderrMsg())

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
`), stderrMsg())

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

// 条件式は括弧の内側の空白の数・位置に**依存しない**。
//
// C版 escntldat.c:134 は `fscanf(fi, " (%[^)])", s)` で `)` の手前まで丸ごと
// 取得し、`sscanf(s, "%s %s %s", lft, op, rgt)` で分解する。`%s` は空白を
// 読み飛ばすので `( A > B )` も `(A>B` 以外はすべて同じに読める。
//
// 旧 Go 版は `strings.Split(_s, " ")` だったため `( A > B )` が
// `["", "A", ">", "B", ""]` になり、Lft1="" Op="A" Rgt=">" と1つずつずれて
// **終了コード0のまま条件式がサイレントに死んでいた**。
//
// C版バイナリ(open_eeslism/build/eeslism)で
// `if (Tank_Ts_t > 50)` / `if ( Tank_Ts_t > 50 )` / `if (  Tank_Ts_t   >   50  )`
// の3通りを実行し、出力 .es が1バイトも違わないことを実測して確認済み。
func TestParseContlCond_WhitespaceInsideParenthesesIsIgnored(t *testing.T) {
	want := &ContlCond{Lft1: "Tank_Ts_t", Op: ">", Rgt: "50"}

	// getConditionString が返しうる形をすべて並べる。
	// 先頭・末尾の空白は `( A > B )` の括弧を剥がした残り。
	for _, s := range []string{
		"Tank_Ts_t > 50",       // if (A > B)
		" Tank_Ts_t > 50 ",     // if ( A > B )
		"  Tank_Ts_t   >  50 ", // if (  A   >  B )
		"Tank_Ts_t\t>\t50",     // タブ区切り(C の %s はタブも空白として扱う)
	} {
		if diff := cmp.Diff(want, parseContlCond(s)); diff != "" {
			t.Errorf("parseContlCond(%q) が期待と異なる (-want +got):\n%s", s, diff)
		}
	}

	// 2変数条件でも同じ。
	want2 := &ContlCond{Lft1: "Tank_Ts_t", Lft2: strptr("Tank_Ts_b"), Op: ">", Rgt: "3"}
	for _, s := range []string{
		"Tank_Ts_t-Tank_Ts_b > 3",
		" Tank_Ts_t-Tank_Ts_b > 3 ",
		"  Tank_Ts_t-Tank_Ts_b   >   3  ",
	} {
		if diff := cmp.Diff(want2, parseContlCond(s)); diff != "" {
			t.Errorf("parseContlCond(%q) が期待と異なる (-want +got):\n%s", s, diff)
		}
	}
}

// CONTL セクションのテキストから通しても同じ DTO になること。
// (getConditionString がトークンを結合する際に括弧の内側の空白が
// どう残っても parseContlCond が吸収する、という経路まで含めた回帰テスト)
func TestParseContl_SpacesInsideParenthesesAreIgnored(t *testing.T) {
	// 1エントリ目が基準。2エントリ目以降は空白の入れ方だけが違う。
	in := parseContl(contlSection(t, `CONTL
	if (Ta > 10) HeatPath=OFF ;
	if ( Ta > 10 ) HeatPath=OFF ;
	if (  Ta   >   10  ) HeatPath=OFF ;
	if (Ta > 10 ) HeatPath=OFF ;
	if ( Ta > 10) HeatPath=OFF ;
*
`), stderrMsg())

	if len(in.Controls) != 5 {
		t.Fatalf("エントリ数 = %d, want 5", len(in.Controls))
	}
	want := &ContlCond{Lft1: "Ta", Op: ">", Rgt: "10"}
	for i, d := range in.Controls {
		if diff := cmp.Diff(want, d.If); diff != "" {
			t.Errorf("エントリ%d の if が期待と異なる (-want +got):\n%s", i, diff)
		}
		if diff := cmp.Diff([]ContlSet{{Lft: "HeatPath", Rgt: "OFF"}}, d.Sets); diff != "" {
			t.Errorf("エントリ%d の設定式が期待と異なる (-want +got):\n%s", i, diff)
		}
	}
}

// AND / OR / 2変数条件も括弧の内側の空白に依存しない。
func TestParseContl_SpacesInsideParentheses_AndOrTwoVariable(t *testing.T) {
	in := parseContl(contlSection(t, `CONTL
	if ( Coil_Taout-Ta > 5 ) AND ( xa < 0.02 ) OR ( Ta >= 30 ) HeatPath=OFF ;
*
`), stderrMsg())

	d := in.Controls[0]
	if diff := cmp.Diff(&ContlCond{Lft1: "Coil_Taout", Lft2: strptr("Ta"), Op: ">", Rgt: "5"}, d.If); diff != "" {
		t.Errorf("if が期待と異なる (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]ContlCond{{Lft1: "xa", Op: "<", Rgt: "0.02"}}, d.And); diff != "" {
		t.Errorf("AND が期待と異なる (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(&ContlCond{Lft1: "Ta", Op: ">=", Rgt: "30"}, d.Or); diff != "" {
		t.Errorf("OR が期待と異なる (-want +got):\n%s", diff)
	}
}

// 括弧の内側に空白を入れても名前解決の結果(CTLIF)まで同じであること。
func TestBuildContlCond_SpacesInsideParenthesesResolveSame(t *testing.T) {
	f := newContlFixture()

	base := NewCTLIF()
	buildContlCond(parseContlCond("Ta > 10"), base, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
	if base.Op != 'g' || base.Lft1.V != &f.Wd.T || base.Rgt.V == nil || *base.Rgt.V != 10 {
		t.Fatalf("基準の条件式が解決できていない: %+v", base)
	}

	for _, s := range []string{" Ta > 10 ", "  Ta   >   10  "} {
		got := NewCTLIF()
		buildContlCond(parseContlCond(s), got, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
		if got.Op != base.Op || got.Nlft != base.Nlft || got.Type != base.Type ||
			got.Lft1.V != base.Lft1.V || got.Rgt.V == nil || *got.Rgt.V != *base.Rgt.V {
			t.Errorf("%q の CTLIF が基準と異なる: got %+v, want %+v", s, got, base)
		}
	}
}

// 空白の無い `if (A>B)` は **C版でも壊れる**。C版に合わせて再現する。
//
// C版 escntldat.c:351 は `sscanf(s, "%s %s %s", lft, op, rgt)` の戻り値を
// 検査しないので、`A>B` では lft だけが埋まり op/rgt は未初期化のまま残る。
// C版バイナリで実測すると未初期化バッファは 0 埋めで、空文字列として
// 扱われた場合と完全に同じ出力になった:
//
//	入力 `if (Bogus_Zz>50)` に対する C版の標準出力
//	  xxx <kynameptr> xxx Bogus_Zz>50   ← ctlvptr(lft) が丸ごと呼ばれる
//	  xxx <ctlvptr> xxx Bogus_Zz>50
//	  xxx <ctifdecode> xxx Bogus_Zz>50  ← 演算子が解釈できない
//	  xxx <kynameptr> xxx               ← rgt は空文字列
//	  xxx <ctlvptr> xxx
//	  xxx <ctlrgtptr> xxx
//
// よって Go 版も「足りない要素は空文字列」とし、CTLIF.Op は ' ' のまま
// (= 条件が常に不成立)にする。数値出力が C版と一致することは実測済み。
func TestParseContlCond_NoSpaceKeepsWholeStringAsLeftSide(t *testing.T) {
	want := &ContlCond{Lft1: "Bogus_Zz>50", Op: "", Rgt: ""}
	if diff := cmp.Diff(want, parseContlCond("Bogus_Zz>50")); diff != "" {
		t.Errorf("空白なし条件式の parse が期待と異なる (-want +got):\n%s", diff)
	}

	// 2要素しか無い場合も、埋まったところまでは C版と同じに読む。
	want2 := &ContlCond{Lft1: "Ta", Op: ">10", Rgt: ""}
	if diff := cmp.Diff(want2, parseContlCond("Ta >10")); diff != "" {
		t.Errorf("2要素の条件式の parse が期待と異なる (-want +got):\n%s", diff)
	}

	// 診断メッセージ(`Errprint(err, "<ctifdecode>", s)`)に使う文字列は
	// 空の要素を連結しない。C版は分解前の生文字列を出すので `Bogus_Zz>50`。
	if got := contlCondString(want); got != "Bogus_Zz>50" {
		t.Errorf("contlCondString = %q, want %q", got, "Bogus_Zz>50")
	}
	if got := contlCondString(want2); got != "Ta >10" {
		t.Errorf("contlCondString = %q, want %q", got, "Ta >10")
	}
}

// 空白なしの条件式 `Ta>10` は、左辺が丸ごと名前として ctlvptr に渡されて解決できない
// (C版は CTLIF.Op が ' ' のまま条件が成立しなくなるだけで続ける)。Go 版は入力エラーで止める。
func TestBuildContlCond_NoSpaceStops(t *testing.T) {
	f := newContlFixture()
	out, ee := contlStop(t, f, func() {
		buildContlCond(parseContlCond("Ta>10"), NewCTLIF(), f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
	})
	if ee == nil || !strings.Contains(out, "xxx <ctifdecode> xxx Ta>10") {
		t.Errorf("空白なしの条件式で止まらない(%v):\n%s", ee, out)
	}
}

// contlStop は f を実行し、入力エラー(*ExitError)と f.Simc への標準出力を返す。
func contlStop(t *testing.T, f *contlFixture, fn func()) (string, *ExitError) {
	t.Helper()
	var sb strings.Builder
	f.Simc.Stdout = &sb
	ee := catchExitError(t, fn)
	return sb.String(), ee
}

// 完全に空(空白のみ)の条件式だけはゼロ値になり、build は何もしない。
func TestParseContlCond_EmptyIsEmpty(t *testing.T) {
	for _, s := range []string{"", "   ", "\t"} {
		got := parseContlCond(s)
		if !got.isEmpty() {
			t.Fatalf("parseContlCond(%q) が空になっていない: %+v", s, got)
		}
	}

	f := newContlFixture()
	ctlif := NewCTLIF()
	buildContlCond(parseContlCond(""), ctlif, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl)
	if ctlif.Type != ' ' || ctlif.Op != ' ' || ctlif.Nlft != 0 {
		t.Errorf("空の条件式で CTLIF が書き換わった: %+v", ctlif)
	}
}

// 右辺が空文字列(`X= ;`)や数として読めない語(`1.2.3`)はエラーを返す。
//
// C版 escntllb_s.c:418 は `if ((type == VAL_CTYPE) && isstrdigit(s))` で、
// isstrdigit("") はループが1度も回らず 1 を返し、続く `atof("")` は 0.0 になる
// (`LOAD -e Boiler Boiler_Tout= ;` は診断なしで `=0` と同じ)。`1.2.3` も atof で 1.2 になる。
// Go 版は書き誤りとして扱い、呼び出し元(buildContl)が入力エラーで止める。
func TestCtlrgtptr_BadNumberIsError(t *testing.T) {
	f := newContlFixture()

	for _, v := range []string{"", "1.2.3"} {
		var rgt CTLTYP
		var sb strings.Builder
		f.Simc.Stdout = &sb
		if err := ctlrgtptr(v, &rgt, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl, VAL_CTYPE); err == nil {
			t.Errorf("右辺 %q でエラーにならない(V=%v)", v, rgt.V)
		}
	}
	var rgt CTLTYP
	if err := ctlrgtptr("0", &rgt, f.Simc, f.Compnt, f.Mpath, f.Wd, f.Exsf, f.Schdl, VAL_CTYPE); err != nil || rgt.V == nil || *rgt.V != 0.0 {
		t.Errorf("右辺 0 = %v (err %v), want 0.0", rgt.V, err)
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
	} else if got.Path.Type != MAIN_CPTYPE || got.Path.Mpath != f.Mpath[0] {
		t.Errorf("CTLST.Path = %v/%q, want *MPATH/%q", got.Path.Mpath, got.Path.Type, MAIN_CPTYPE)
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
	if !valv.Org {
		t.Errorf("VALV.Org = %v, want true", valv.Org)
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

// `LOAD:<未定義の切替スケジュール名>` は入力エラーで止まる
// (C版はエラーを出したうえ、その設定式を通常のシステム変数への代入として続ける)。
func TestBuildContl_UnknownLoadScheduleStops(t *testing.T) {
	f := newContlFixture()
	out, ee := contlStop(t, f, func() {
		buildContlFrom(&ContlInput{Controls: []ContlDef{{Sets: []ContlSet{{
			Load: &ContlLoad{Switch: strptr("NoSuchSched")}, Lft: "HeatPath", Rgt: "ON",
		}}}}}, f)
	})
	if ee == nil || !strings.Contains(out, "NoSuchSched") {
		t.Errorf("未定義の切替スケジュールで止まらない(%v):\n%s", ee, out)
	}
	if boi := f.Compnt[0].Eqp.(*BOI); boi.Load != nil {
		t.Errorf("負荷モードが設定されてしまっている: %v", boi.Load)
	}
}

// 名前解決に失敗したら入力エラーで止まる(素の panic にはならない)。
// C版は nil ポインタのまま続け、その指定は効かない(条件は常に偽など)。
// (コミット 4285af7「ctlvptr 失敗時に型アサーションで panic」の回帰防止)
func TestBuildContl_UnresolvedNameStops(t *testing.T) {
	cases := []struct {
		name string
		def  ContlDef
		want string
	}{
		{"条件式の左辺", ContlDef{
			If:   &ContlCond{Lft1: "NoSuchThing_Ts", Op: ">", Rgt: "25"},
			Sets: []ContlSet{{Lft: "HeatPath", Rgt: "ON"}},
		}, "xxx <ctifdecode> xxx"},
		{"2変数条件の2つ目", ContlDef{
			If:   &ContlCond{Lft1: "Ta", Lft2: strptr("NoSuchThing"), Op: ">", Rgt: "1"},
			Sets: []ContlSet{{Lft: "HeatPath", Rgt: "ON"}},
		}, "xxx <ctifdecode> xxx"},
		{"設定式の左辺", ContlDef{
			Sets: []ContlSet{{Lft: "NoSuchPath", Rgt: "1"}},
		}, "xxx <Contrldata> xxx"},
		{"設定式の右辺", ContlDef{
			Sets: []ContlSet{{Lft: "HeatPath", Rgt: "NoSuchValue"}},
		}, "xxx <Contrldata> xxx"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newContlFixture()
			var sb strings.Builder
			f.Simc.Stdout = &sb
			ee := catchExitError(t, func() {
				buildContlFrom(&ContlInput{Controls: []ContlDef{c.def}}, f)
			})
			if ee == nil {
				t.Fatalf("名前が解決できないのに止まらない")
			}
			if !strings.Contains(sb.String(), c.want) || !strings.Contains(sb.String(), "NoSuch") {
				t.Errorf("出力に %q と名前が無い:\n%s", c.want, sb.String())
			}
		})
	}
}

// TVALV のエントリは CONTL を作らない(C版が `Contl--; Ctlst--;` するのと同じ)。
func TestBuildContl_TvalvEntryIsDropped(t *testing.T) {
	f := newContlFixture()
	// TVALV は温調弁(-type VT)の対と -Tout が要る(無ければ入力エラー)。
	// buildValvControl は末端経路の最終要素(合流点)と、その下流の経路を辿るので最小限の結線を用意する。
	hot := f.Compnt[2]
	hot.Eqptype = TVALV_TYPE
	valv := hot.Eqp.(*VALV)
	cold := &COMPNT{Name: "ColdValv", Eqptype: TVALV_TYPE, Eqp: &VALV{Name: "ColdValv"}}
	valv.Cmb = cold
	down := &PLIST{Name: "Down", Go: Float64Ptr(0.1)}
	mix := &COMPNT{Name: "Mix", Nin: 0, Elouts: []*ELOUT{{Lpath: down}}}
	valv.Plist = &PLIST{Pelm: []*PELM{{Cmp: mix}}}
	cold.Eqp.(*VALV).Plist = &PLIST{Pelm: []*PELM{{Cmp: mix}}}

	ct, _, cs := buildContlFrom(&ContlInput{Controls: []ContlDef{
		{Valv: &ContlValv{Name: "HotValv", Init: "0.5", Tout: "Tset"}},
		{Sets: []ContlSet{{Lft: "HeatPath", Rgt: "ON"}}},
	}}, f)

	if len(ct) != 1 || len(cs) != 1 {
		t.Fatalf("CONTL/CTLST の数 = %d/%d, want 1/1 (TVALV のエントリが残っている)",
			len(ct), len(cs))
	}
	if valv.Xinit == nil || *valv.Xinit != 0.5 {
		t.Errorf("VALV.Xinit = %v, want 0.5", valv.Xinit)
	}
	if !valv.Org {
		t.Errorf("VALV.Org = %v, want true", valv.Org)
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
	orig := parseContl(contlSection(t, contlSampleText), stderrMsg())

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

// --------------------------------------------------------------------
// 5. 左辺(代入先)の制限(C版との意図的な相違、escntldat.go buildContl 参照)
// --------------------------------------------------------------------

// contlAssignFixture は newContlFixture に、代入先の判定を確かめるための
// 室・ヒートポンプ・空調負荷・蓄熱槽・配管を足したもの。
func contlAssignFixture() (*contlFixture, *ROOM, *RMSRF) {
	f := newContlFixture()

	room := new(ROOM)
	room.Name = "Room"
	sd := new(RMSRF)
	sd.Name = "Panel"
	room.N = 1
	room.rsrf = []*RMSRF{sd}
	roomCmp := &COMPNT{Name: "Room", Eqptype: ROOM_TYPE, Eqp: room, Nout: 2,
		Elouts: []*ELOUT{{Fluid: AIRa_FLD}, {Fluid: AIRx_FLD}}}
	for _, eo := range roomCmp.Elouts {
		eo.Cmp = roomCmp
	}

	refaCmp := &COMPNT{Name: "HP", Eqptype: REFACOMP_TYPE, Eqp: &REFA{Name: "HP"}, Nout: 1,
		Elouts: []*ELOUT{{Fluid: WATER_FLD}}}
	hcldCmp := &COMPNT{Name: "AC", Eqptype: HCLOAD_TYPE, Eqp: &HCLOAD{}, Nout: 1,
		Elouts: []*ELOUT{{Fluid: AIRa_FLD}}}
	stank := &STANK{Name: "Tank", Ndiv: 2, Tssold: []float64{50, 40}}
	stankCmp := &COMPNT{Name: "Tank", Eqptype: STANK_TYPE, Eqp: stank}
	pipeCmp := &COMPNT{Name: "Pipe", Eqptype: PIPEDUCT_TYPE, Eqp: &PIPE{Name: "Pipe"}, Nout: 1,
		Elouts: []*ELOUT{{Fluid: WATER_FLD}}}
	for _, c := range []*COMPNT{refaCmp, hcldCmp, pipeCmp} {
		c.Elouts[0].Cmp = c
	}

	f.Compnt = append(f.Compnt, roomCmp, refaCmp, hcldCmp, stankCmp, pipeCmp)
	return f, room, sd
}

// 制御用の設定値・切替状態は左辺に書ける。
func TestBuildContl_AssignableLeftSides(t *testing.T) {
	f, room, _ := contlAssignFixture()
	boi := f.Compnt[0].Eqp.(*BOI)
	valv := f.Compnt[2].Eqp.(*VALV)
	refa := f.Compnt[4].Eqp.(*REFA)
	hcld := f.Compnt[5].Eqp.(*HCLOAD)
	pipe := f.Compnt[7].Eqp.(*PIPE)

	set := func(lft, rgt string) ContlDef { return ContlDef{Sets: []ContlSet{{Lft: lft, Rgt: rgt}}} }
	load := func(lft, rgt string) ContlDef {
		return ContlDef{Sets: []ContlSet{{Load: &ContlLoad{}, Lft: lft, Rgt: rgt}}}
	}
	in := &ContlInput{Controls: []ContlDef{
		set("HeatPath", "ON"),         // 0 経路
		set("HeatPath_control", "ON"), // 1 経路 _control
		set("Boiler", "OFF"),          // 2 機器
		set("Boiler_control", "OFF"),  // 3 機器 _control
		set("HP_chmode", "HEAT"),      // 4 冷暖切替(REFA)
		set("AC_chmode", "COOL"),      // 5 冷暖切替(HCLOAD)
		set("HotValv", "0.5"),         // 6 弁
		set("HotValv_value", "0.3"),   // 7 弁 _value
		load("Boiler_Tout", "60"),     // 8 LOAD ボイラ
		load("HP_Tout", "45"),         // 9 LOAD ヒートポンプ
		load("AC_Tout", "26"),         // 10 LOAD 空調負荷
		load("AC_xout", "0.01"),       // 11 LOAD 空調負荷 湿度
		load("Pipe_Tout", "40"),       // 12 LOAD 配管
		load("Room_Tr", "20"),         // 13 LOAD 室温
		load("Room_Tot", "20"),        // 14 LOAD 作用温度
		load("Room_RH", "50"),         // 15 LOAD 相対湿度
		load("Room_xr", "0.008"),      // 16 LOAD 絶対湿度
		load("Room_Tdp", "10"),        // 17 LOAD 露点温度
	}}
	ct, _, _ := buildContlFrom(in, f)

	if len(ct) != len(in.Controls) {
		t.Fatalf("CONTL の数 = %d, want %d", len(ct), len(in.Controls))
	}
	wantS := map[int]*ControlSWType{
		0: &f.Mpath[0].Control, 1: &f.Mpath[0].Control,
		2: &f.Compnt[0].Elouts[0].Control, 3: &f.Compnt[0].Elouts[0].Control,
		4: &refa.Chmode, 5: &hcld.Chmode,
	}
	wantV := map[int]*float64{
		6: &valv.X, 7: &valv.X,
		8: &boi.Toset, 9: &refa.Toset, 10: &hcld.Toset, 11: &hcld.Xoset, 12: &pipe.Toset,
	}
	for i, c := range ct {
		lft := in.Controls[i].Sets[0].Lft
		if c.Cst == nil {
			t.Errorf("%d `%s`: 代入できるはずの左辺がエラーになった", i, lft)
			continue
		}
		if p, ok := wantS[i]; ok && c.Cst.Lft.S != p {
			t.Errorf("%d `%s`: 左辺の参照先が違う", i, lft)
		}
		if p, ok := wantV[i]; ok && c.Cst.Lft.V != p {
			t.Errorf("%d `%s`: 左辺の参照先が違う", i, lft)
		}
	}
	if room.rmld == nil {
		t.Fatalf("LOAD Room_Tr で RMLOAD が確保されていない")
	}
	for i := 13; i <= 14; i++ {
		if ct[i].Cst != nil && ct[i].Cst.Lft.V != &room.rmld.Tset {
			t.Errorf("%d: 左辺が &rmld.Tset に解決されていない", i)
		}
	}
	for i := 15; i <= 17; i++ {
		if ct[i].Cst != nil && ct[i].Cst.Lft.V != &room.rmld.Xset {
			t.Errorf("%d: 左辺が &rmld.Xset に解決されていない", i)
		}
	}
}

// スケジュール現在値・気象値・計算状態は、名前が解決できても左辺に書くと
// 入力エラーで止まる(C版は構築時エラーを出して Cst=nil のまま続ける)。
func TestBuildContl_NonAssignableLeftSidesAreRejected(t *testing.T) {
	cases := []struct {
		name string
		lft  string
		load bool
		sw   bool // 切替型の左辺(右辺に ON を使う)
	}{
		{"設定値スケジュール", "Tset", false, false},
		{"切替スケジュール", "ACMode", false, true},
		{"気象 外気温", "Ta", false, false},
		{"気象 外気絶対湿度", "xa", false, false},
		{"外表面 直達日射", "South_Idre", false, false},
		{"機器の出口温度", "Coil_Taout", false, false},
		{"室温", "Room_Tr", false, false},
		{"室の表面温度", "Room_Panel_Ts", false, false},
		{"蓄熱槽の槽内温度", "Tank_Ts_t", false, false},
		{"配管の出口温度", "Pipe_Tout", false, false},
		{"経路名_制御以外", "HeatPath_G", false, false}, // 以前から型が決まらず右辺の解決で失敗していた
		{"LOAD 室の表面温度", "Room_Panel_Ts", true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, room, _ := contlAssignFixture()

			rgt := "1"
			if c.sw {
				rgt = "ON"
			}
			s := ContlSet{Lft: c.lft, Rgt: rgt}
			if c.load {
				s.Load = &ContlLoad{}
			}
			out, ee := contlStop(t, f, func() {
				buildContlFrom(&ContlInput{Controls: []ContlDef{{Sets: []ContlSet{s}}}}, f)
			})
			if ee == nil {
				t.Fatalf("`%s` が左辺として受理された", c.lft)
			}
			if !strings.Contains(out, "<Contrldata>") || !strings.Contains(out, c.lft) {
				t.Errorf("メッセージに <Contrldata> と `%s` が無い:\n%s", c.lft, out)
			}

			if c.load {
				// 代入できない LOAD 指定は負荷計算の副作用を残さない
				if room.rmld != nil {
					t.Errorf("RMLOAD が確保された(室温が設定値 0 に固定されてしまう)")
				}
				for _, eo := range f.Compnt[3].Elouts {
					if eo.Eldobj != nil || eo.Emonitr != nil {
						t.Errorf("負荷監視の結線が張られた")
					}
				}
			}
		})
	}
}

// 条件式・右辺(読む側)は従来どおり何でも書ける。
func TestBuildContl_NonAssignableNamesCanStillBeRead(t *testing.T) {
	f, _, _ := contlAssignFixture()
	stank := f.Compnt[6].Eqp.(*STANK)
	ct, _, _ := buildContlFrom(&ContlInput{Controls: []ContlDef{
		{
			If:   &ContlCond{Lft1: "Tank_Ts_t", Op: ">", Rgt: "Tset"},
			Sets: []ContlSet{{Load: &ContlLoad{}, Lft: "Boiler_Tout", Rgt: "Ta"}},
		},
	}}, f)
	if ct[0].Cif.Lft1.V != &stank.Tssold[0] {
		t.Errorf("条件式で `Tank_Ts_t` が読めない")
	}
	if ct[0].Cif.Rgt.V != &f.Schdl.Val[0] {
		t.Errorf("条件式の右辺で `Tset` が読めない")
	}
	if ct[0].Cst == nil || ct[0].Cst.Rgt.V != &f.Wd.T {
		t.Errorf("設定式の右辺で `Ta` が読めない")
	}
}

// CONTL の構築は Building の制御を名前の形(lower と同じ)に戻して使う。テキストの書き方
// (`Foo_` の末尾の `_`)は残らない。
func TestBuildContl_UsesLoweredForm(t *testing.T) {
	in := &ContlInput{Controls: []ContlDef{{Sets: []ContlSet{{Lft: "Foo_", Rgt: "1.50"}}}}}
	b := liftedContl(in)
	if got := b.refs().controls().Controls[0].Sets[0].Lft; got != "Foo" {
		t.Fatalf("Lft = %q, want Foo", got)
	}
	b.Controls.items[0].Settings[0].Right = ExprVar("2")
	if got := b.refs().controls().Controls[0].Sets[0]; got.Lft != "Foo" || got.Rgt != "2" {
		t.Fatalf("変えた制御 = %+v, want Foo = 2", got)
	}
}
