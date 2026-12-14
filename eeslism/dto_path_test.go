// SYSPTH セクションの DTO 層(dto_path.go / eepathdat.go の parsePath・buildPath)のテスト。
//
// 検証したいこと:
//  1. parsePath: トークン列 → DTO が入力ファイルの意味論どおりであること
//     (`/` `:` `[` の切り出し順、`(…)` `[…]` の C版 sscanf 相当の解釈)
//  2. buildPath: **手で組んだ DTO** から経路グラフが構築できること
//     (= プログラマティック経路が動く証拠)。機器名・スケジュール名の解決、
//     `ELIN.Upo` による上流結線、循環経路の末尾→先頭結線、
//     空気系統の湿度経路複製、`pflowstrct` の未知流量構造まで含む
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の経路グラフが得られること。JSON 往復でも変わらないこと
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// ただし比較ケースの SYSPTH が使うのは
//
//	`-sys` `-f` `>` `(<数値>)` `(<スケジュール名>)` `<機器名>` `<機器名>[<識別子>]`
//
// の7種だけで、
//
//	`name=<末端経路名>` / `[<流量比率>]` / `<機器名>/<切替スケジュール名>` /
//	`<機器名>:<補助情報>` / `-f a`(空気・温度のみ) / 未知の `-<キー>`
//
// は**比較テストが一度も通らない**(入力データ全件 grep で確認)。
// その空白をここで埋める。
package eeslism

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通ヘルパ
// --------------------------------------------------------------------

// pathSection は SYSPTH セクションのテキストから、parsePath に渡すのと
// 同じトークン列を作る。
//
// 実運用では Eespre が論理行(`;` まで)を1物理行に畳んでから Eeinput が
// GetSection() で切り出すため、**1つのシステム経路は必ず1行に収める**こと。
func pathSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "SYSPTH" {
		t.Fatalf("pathSection: 先頭トークンが SYSPTH ではない: %q", tok)
	}
	return tokens.GetSection()
}

// pathFixture は buildPath に渡す参照先一式。
type pathFixture struct {
	Simc   *SIMCONTL
	Wd     *WDAT
	Compnt []*COMPNT
	Schdl  *SCHDL
	Eqsys  *EQSYS
	Elout  []*ELOUT
	Elin   []*ELIN
}

// pathFixtureSyscmp は経路テストで使う機器一式(SYSCMP 相当)。
// 水系・空気系・熱交換器・蓄熱槽・分岐合流・弁・カロリーメータを一通り含む。
const pathFixtureSyscmp = `SYSCMP
	Boiler -c boi1 ;
	HotPipe -c pipe1 -L 5 -env Ta ;
	HotPipe2 -c pipe1 -L 5 -env Ta ;
	Coil1 -c coil1 ;
	Fan1 -c fan1 ;
	Fan2 -c fan1 ;
	Pump1 -c pump1 ;
	Thex1 -c thex1 ;
	Tank1 -c tank1 ;
	Meter -type QMEAS ;
	CWsup -type FLI -V t=Twsup * ;
	MixPoint -type C -Nin 2 ;
	BranchPt -type B -Nout 2 ;
	AirMix -type CA -Nin 2 ;
	AirBranch -type BA -Nout 2 ;
	(HotValv ColdValv) -type VT -monitor Path5 ;
	LivingRoom -Nin 2 ;
	Bedroom -Nin 1 ;
*
`

// newPathFixture は SYSPTH の構築に必要な参照先を組み立てる。
// buildPath は COMPNT の端子(ELOUT/ELIN)を破壊的に書き換えるので、
// テストごとに作り直す。
func newPathFixture(t *testing.T) *pathFixture {
	t.Helper()

	rmvls, eqcat := compntFixture(t)

	eqsys := new(EQSYS)
	var compnt []*COMPNT
	buildCompo(liftedCompnt(parseCompo(compntSection(t, pathFixtureSyscmp), stderrMsg())), rmvls, eqcat, &compnt, eqsys, stderrMsg())

	var elout []*ELOUT
	var elin []*ELIN
	Elmalloc(compnt, eqcat, eqsys, &elout, &elin, stderrMsg())

	return &pathFixture{
		Simc:   &SIMCONTL{},
		Wd:     &WDAT{T: 15.0, X: 0.008, Twsup: 12.0},
		Compnt: compnt,
		// Val / Isw はスケジュールと同数を確保してから配る(アドレス共有の不変条件)
		Schdl: &SCHDL{
			Sch: []SCH{{name: "FlowSched"}, {name: "RateSched"}},
			Val: []float64{0.07, 0.6},
			Scw: []SCH{{name: "BatchSched"}},
			Isw: []ControlSWType{ON_SW},
		},
		Eqsys: eqsys,
		Elout: elout,
		Elin:  elin,
	}
}

// buildPathFrom は DTO から経路グラフを組み立てて返すヘルパ。
func buildPathFrom(in *PathInput, f *pathFixture) ([]*MPATH, []*PLIST, []*PELM) {
	var mpath []*MPATH
	var plist []*PLIST
	var pelm []*PELM
	buildPath(liftedPath(in), f.Simc, f.Wd, f.Compnt, f.Schdl, &mpath, &plist, &pelm,
		f.Eqsys, &f.Elout, &f.Elin)
	return mpath, plist, pelm
}

// pathdataFrom は テキスト経路(Pathdata)で経路グラフを組み立てて返すヘルパ。
func pathdataFrom(t *testing.T, text string, f *pathFixture) ([]*MPATH, []*PLIST, []*PELM) {
	t.Helper()
	var mpath []*MPATH
	var plist []*PLIST
	var pelm []*PELM
	Pathdata(pathSection(t, text), f.Simc, f.Wd, f.Compnt, f.Schdl, &mpath, &plist, &pelm,
		f.Eqsys, &f.Elout, &f.Elin)
	return mpath, plist, pelm
}

// pathGraphDump は経路グラフを決定的なテキストに射影する。
//
// MPATH/PLIST/PELM は親子で相互参照する巡回グラフなので構造体同士の比較には
// 向かない。代わりに「経路の形」(種別・流量・要素の並び・端子の結線先)を
// 文字列に落として比較する。`ELIN.Upo` は上流要素の出口なので、
// 同じ末端経路内での位置(添字)と機器名で表す。
func pathGraphDump(mpath []*MPATH) string {
	// ELOUT → "<機器名>#<出口の識別記号>" の索引を作る
	name := func(eo *ELOUT) string {
		if eo == nil {
			return "-"
		}
		return fmt.Sprintf("%s#%c", eo.Cmp.Name, rune(eo.Id))
	}

	var sb strings.Builder
	for i, mp := range mpath {
		fmt.Fprintf(&sb, "MPATH[%d] name=%s sys=%c fluid=%c type=%c rate=%v ncv=%d nplist=%d",
			i, mp.Name, rune(mp.Sys), rune(mp.Fluid), rune(mp.Type), mp.Rate, mp.Ncv, len(mp.Plist))
		sb.WriteString("\n")

		for j, pl := range mp.Plist {
			fmt.Fprintf(&sb, "  PLIST[%d] plistname=%s name=%q type=%c org=%v batch=%v"+
				" nvalv=%d nvav=%d nomvav=%d unknown=%d go=%s rate=%s\n",
				j, pl.Plistname, pl.Name, rune(pl.Type), pl.Org, pl.Batch,
				pl.Nvalv, pl.Nvav, pl.NOMVAV, pl.UnknownFlow,
				fmtOptFloat(pl.Go), fmtOptFloat(pl.Rate))

			for k, pe := range pl.Pelm {
				fmt.Fprintf(&sb, "    PELM[%d] cmp=%s ci=%c co=%c out=%s",
					k, pe.Cmp.Name, rune(pe.Ci), rune(pe.Co), name(pe.Out))
				if pe.In == nil {
					sb.WriteString(" in=-")
				} else {
					fmt.Fprintf(&sb, " in.upo=%s", name(pe.In.Upo))
				}
				sb.WriteString("\n")
			}
		}
	}
	return sb.String()
}

func fmtOptFloat(p *float64) string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprintf("%g", *p)
}

// --------------------------------------------------------------------
// 代表的な SYSPTH セクションとその DTO
// --------------------------------------------------------------------

// 実データに現れない `name=` / `[<流量比率>]` / `/` / `:` / `-f a` も含める。
const pathSampleText = `SYSPTH
	AirPath -sys A -f A > name=Supply (0.05) _OA Coil1 Fan1 LivingRoom > ;
	WaterPath -sys A -f W > (FlowSched) Boiler HotPipe Coil1 > ;
	DryAirPath -sys A -f a > (0.03) _OA Fan2 Bedroom > ;
	DHW -sys D -f W > name=Charge (0.01) CWsup HotPipe2 Tank1[C] > > Tank1[D]/BatchSched Meter[G] Pump1 > ;
	Branched -sys A -f W > (0.02) Boiler BranchPt > > [0.4] BranchPt HotValv MixPoint > > [0.6] BranchPt ColdValv MixPoint > > MixPoint:main Pump1 > ;
*
`

// pathSampleInput は pathSampleText と同じ内容を手で組んだ DTO。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func pathSampleInput() *PathInput {
	return &PathInput{Paths: []MainPathDef{
		{
			Name: "AirPath", Sys: "A", Fluid: "A",
			Plists: []PathListDef{{
				Name: "Supply",
				Flow: PathFlowConst(0.05),
				Elements: []PathElementDef{
					{Name: "_OA"}, {Name: "Coil1"}, {Name: "Fan1"}, {Name: "LivingRoom"},
				},
			}},
		},
		{
			Name: "WaterPath", Sys: "A", Fluid: "W",
			Plists: []PathListDef{{
				Flow: PathFlowRef("FlowSched"),
				Elements: []PathElementDef{
					{Name: "Boiler"}, {Name: "HotPipe"}, {Name: "Coil1"},
				},
			}},
		},
		{
			Name: "DryAirPath", Sys: "A", Fluid: "a",
			Plists: []PathListDef{{
				Flow: PathFlowConst(0.03),
				Elements: []PathElementDef{
					{Name: "_OA"}, {Name: "Fan2"}, {Name: "Bedroom"},
				},
			}},
		},
		{
			Name: "DHW", Sys: "D", Fluid: "W",
			Plists: []PathListDef{
				{
					Name: "Charge",
					Flow: PathFlowConst(0.01),
					Elements: []PathElementDef{
						{Name: "CWsup"}, {Name: "HotPipe2"}, {Name: "Tank1", Ident: "C"},
					},
				},
				{
					Elements: []PathElementDef{
						{Name: "Tank1", Ident: "D", BatchSchedule: pathStrptr("BatchSched")},
						{Name: "Meter", Ident: "G"},
						{Name: "Pump1"},
					},
				},
			},
		},
		{
			Name: "Branched", Sys: "A", Fluid: "W",
			Plists: []PathListDef{
				{
					Flow:     PathFlowConst(0.02),
					Elements: []PathElementDef{{Name: "Boiler"}, {Name: "BranchPt"}},
				},
				{
					Rate:     PathFlowConst(0.4),
					Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotValv"}, {Name: "MixPoint"}},
				},
				{
					// `[<名前>]` は C版が `]` まで名前として読むので使えない(入力エラー。
					// TestBuildPath_RateNameInBracketsStops)。テキストの例は数値にする。
					Rate:     PathFlowConst(0.6),
					Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "ColdValv"}, {Name: "MixPoint"}},
				},
				{
					Elements: []PathElementDef{
						{Name: "MixPoint", Label: pathStrptr("main")}, {Name: "Pump1"},
					},
				},
			},
		},
	}}
}

func pathStrptr(s string) *string { return &s }

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

func TestParsePath(t *testing.T) {
	got := parsePath(pathSection(t, pathSampleText), stderrMsg())

	if diff := cmp.Diff(pathSampleInput(), got, cmp.AllowUnexported(PathInput{})); diff != "" {
		t.Errorf("parsePath の結果が期待と異なる (-want +got):\n%s", diff)
	}
}

// 経路要素の4形態が正しく分解されること。C版の切り出し順は `/` → `:` → `[`。
func TestParsePathElement_Forms(t *testing.T) {
	cases := []struct {
		token string
		want  PathElementDef
	}{
		// 素の機器名
		{"Boiler", PathElementDef{Name: "Boiler"}},
		// 経路識別子つき。`]` は C版が見ないので Ident は1文字だけ
		{"Thex1[E]", PathElementDef{Name: "Thex1", Ident: "E"}},
		// `[` が末尾。C版 `*(cp+1)` は '\0' なので識別子なしと同じ
		{"Thex1[", PathElementDef{Name: "Thex1"}},
		// `[` の中身が2文字でも先頭1文字しか見ない
		{"Thex1[EO]", PathElementDef{Name: "Thex1", Ident: "E"}},
		// 蓄熱槽のバッチ運転。`/` が最初に切られるので `[D]` は機器名側に残る
		{"Tank1[D]/BatchSched", PathElementDef{
			Name: "Tank1", Ident: "D", BatchSchedule: pathStrptr("BatchSched")}},
		// `/` だけ書くと空文字列を指す非 nil(PLIST.Batch は立つ)
		{"Tank1/", PathElementDef{Name: "Tank1", BatchSchedule: pathStrptr("")}},
		// 末端経路名を付ける書式。`:` は `[` より先に判定されるので排他
		{"MixPoint:main", PathElementDef{Name: "MixPoint", Label: pathStrptr("main")}},
		{"MixPoint:", PathElementDef{Name: "MixPoint", Label: pathStrptr("")}},
		{"Tank1[C]:x", PathElementDef{Name: "Tank1[C]", Label: pathStrptr("x")}},
		// `:` は最初の1つで切り、残りはすべて Label
		{"A:b:c", PathElementDef{Name: "A", Label: pathStrptr("b:c")}},
	}

	for _, c := range cases {
		got := parsePathElement(c.token)
		if diff := cmp.Diff(c.want, got); diff != "" {
			t.Errorf("parsePathElement(%q) (-want +got):\n%s", c.token, diff)
		}
	}
}

// `(<流量>)` / `[<流量比率>]` の解釈が C版 sscanf と一致すること。
//
// C版は `sscanf(s+1,"%lf",&Go)` の**前方一致**で数値を判定し、失敗したら
// `sscanf(s+1,"%[^)])",ss)` で `)` の手前までを名前として取る。
// `[` 側も終端が `)` なので `]` が名前に残る(C版のコピペ由来のバグ)。
func TestParsePathFlowSpec_MatchesCVersionSscanf(t *testing.T) {
	cases := []struct {
		token string
		want  *PathFlowSpec
	}{
		{"(0.05)", PathFlowConst(0.05)},
		{"(6.67e-3)", PathFlowConst(6.67e-3)},
		{"(1.33E-03)", PathFlowConst(1.33e-3)},
		{"(KVent)", PathFlowRef("KVent")},
		// 閉じ括弧が無くても C版は数値/名前を読める(旧 Go版の正規表現は読めなかった)
		{"(0.05", PathFlowConst(0.05)},
		{"(KVent", PathFlowRef("KVent")},
		// 数値の前方一致。C版は "2" として読む
		{"(2FSched)", PathFlowConst(2)},
		// `[` は `]` ではなく `)` を終端にする(C版の既知バグ)
		{"[0.4]", PathFlowConst(0.4)},
		{"[RateSched]", PathFlowRef("RateSched]")},
	}

	for _, c := range cases {
		got := parsePathFlowSpec(c.token)
		if diff := cmp.Diff(c.want, got); diff != "" {
			t.Errorf("parsePathFlowSpec(%q) (-want +got):\n%s", c.token, diff)
		}
	}
}

// `name=` は最初の `=` より後ろ全部(C版 `sscanf(s,"%*[^=]=%s",ss)` と同じ)。
func TestParsePath_PathListName(t *testing.T) {
	in := parsePath(pathSection(t, "SYSPTH\n\tP -f W > name=a=b Boiler > ;\n*\n"), stderrMsg())
	if got := in.Paths[0].Plists[0].Name; got != "a=b" {
		t.Errorf("末端経路名 = %q, want %q", got, "a=b")
	}
}

// 未知の `-<キー>` は入力エラーで止まる(C版はエラーを出して値トークンごと読み飛ばし、続ける)。
func TestParsePath_UnknownAttributeStops(t *testing.T) {
	var ee *ExitError
	out := captureMsg(func(o msgOut) {
		ee = catchExitError(t, func() {
			parsePath(pathSection(t, "SYSPTH\n\tP -zzz W -f W > Boiler > ;\n*\n"), o)
		})
	})
	if ee == nil || !strings.Contains(out, "xxx <Pathdata> xxx P -zzz: 不明な指定です") {
		t.Errorf("未知の -zzz で止まらない(%v):\n%s", ee, out)
	}
}

// `[<名前>]` の流量比率は入力エラーで止まる。C版は `)` までを名前として読むので
// `RateSched]` のスケジュールが見つからず、警告のあと流量比率なしで続ける。
func TestBuildPath_RateNameInBracketsStops(t *testing.T) {
	f := newPathFixture(t)
	var sb strings.Builder
	f.Simc.Stdout = &sb
	ee := catchExitError(t, func() {
		pathdataFrom(t, "SYSPTH\n\tP -sys A -f W > (0.02) Boiler BranchPt > > [RateSched] BranchPt HotValv MixPoint > ;\n*\n", f)
	})
	if ee == nil || !strings.Contains(sb.String(), "流量比率 [RateSched]: 流量比率にはスケジュール名を書けません") {
		t.Errorf("[RateSched] で止まらない(%v):\n%s", ee, sb.String())
	}
}

// 空の SYSPTH セクション(`*` だけ)でも panic せず空の DTO になる。
func TestParsePath_EmptySection(t *testing.T) {
	in := parsePath(pathSection(t, "SYSPTH\n*\n"), stderrMsg())
	if len(in.Paths) != 0 {
		t.Errorf("経路数 = %d, want 0", len(in.Paths))
	}
}

// --------------------------------------------------------------------
// 2. build 単体(手組み DTO から)
// --------------------------------------------------------------------

// 手で組んだ DTO だけから経路グラフが構築できること。
func TestBuildPath_FromHandWrittenDTO(t *testing.T) {
	f := newPathFixture(t)
	mpath, plist, pelm := buildPathFrom(pathSampleInput(), f)

	// `-f A` の AirPath は温度経路と湿度経路の2本になるので 5+1 = 6 本
	if len(mpath) != 6 {
		t.Fatalf("MPATH 数 = %d, want 6\n%s", len(mpath), pathGraphDump(mpath))
	}
	if len(plist) == 0 || len(pelm) == 0 {
		t.Fatalf("PLIST=%d PELM=%d — 経路要素が作られていない", len(plist), len(pelm))
	}

	// 親子の逆参照。ただし湿度経路の複製(Org=false)は C版 plistcpy と同じく
	// Mpath を設定しない。
	for _, mp := range mpath {
		for _, pl := range mp.Plist {
			if pl.Org && pl.Mpath != mp {
				t.Errorf("PLIST %s の Mpath 逆参照が違う", pl.Plistname)
			}
		}
	}
}

// 末端経路内の要素が `ELIN.Upo` で上流の出口に結線されること。
func TestBuildPath_WiresUpstreamOutlets(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "WaterPath", Sys: "A", Fluid: "W",
		Plists: []PathListDef{{
			Flow: PathFlowConst(0.01),
			Elements: []PathElementDef{
				{Name: "CWsup"}, {Name: "Boiler"}, {Name: "HotPipe"},
			},
		}},
	}}}, f)

	pl := mpath[0].Plist[0]
	if len(pl.Pelm) != 3 {
		t.Fatalf("要素数 = %d, want 3", len(pl.Pelm))
	}
	// 先頭が流入境界条件なので貫流経路
	if mpath[0].Type != THR_PTYP || pl.Type != IN_LPTP {
		t.Errorf("経路種別 = mpath:%c plist:%c, want T/i", rune(mpath[0].Type), rune(pl.Type))
	}
	// 先頭要素(FLIN)には入口が割り当てられない
	if pl.Pelm[0].In != nil {
		t.Errorf("流入境界条件に入口が割り当てられている")
	}
	for m := 1; m < len(pl.Pelm); m++ {
		if pl.Pelm[m].In == nil {
			t.Fatalf("要素%d に入口が無い", m)
		}
		if pl.Pelm[m].In.Upo != pl.Pelm[m-1].Out {
			t.Errorf("要素%d の上流結線が違う: got %v, want %v",
				m, pl.Pelm[m].In.Upo, pl.Pelm[m-1].Out)
		}
	}
	// 出口には末端経路への逆参照と流体種別が入る
	for m, pe := range pl.Pelm {
		if pe.Out == nil {
			t.Fatalf("要素%d に出口が無い", m)
		}
		if pe.Out.Lpath != pl {
			t.Errorf("要素%d の出口が末端経路を指していない", m)
		}
		if pe.Out.Fluid != WATER_FLD {
			t.Errorf("要素%d の出口の流体種別 = %c, want W", m, rune(pe.Out.Fluid))
		}
	}
}

// 流入境界条件で始まらない単一末端経路は循環経路になり、末尾の出口が
// 先頭の入口に結線されること。
func TestBuildPath_CircularPathWiresTailToHead(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "Loop", Sys: "A", Fluid: "W",
		Plists: []PathListDef{{
			Flow: PathFlowConst(0.01),
			Elements: []PathElementDef{
				{Name: "Boiler"}, {Name: "HotPipe"}, {Name: "Pump1"},
			},
		}},
	}}}, f)

	pl := mpath[0].Plist[0]
	if mpath[0].Type != CIR_PTYP || pl.Type != CIR_PTYP {
		t.Fatalf("経路種別 = mpath:%c plist:%c, want C/C", rune(mpath[0].Type), rune(pl.Type))
	}
	last := pl.Pelm[len(pl.Pelm)-1]
	if pl.Pelm[0].In == nil || pl.Pelm[0].In.Upo != last.Out {
		t.Errorf("循環経路の末尾→先頭の結線がされていない")
	}
}

// 分岐・合流を含む経路系統で、末端経路の種別と制御弁数が決まること。
func TestBuildPath_BranchedPathTypes(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "Branched", Sys: "A", Fluid: "W",
		Plists: []PathListDef{
			{
				Flow:     PathFlowConst(0.02),
				Elements: []PathElementDef{{Name: "Boiler"}, {Name: "BranchPt"}},
			},
			{
				Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotPipe"}, {Name: "MixPoint"}},
			},
			{
				Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotPipe2"}, {Name: "MixPoint"}},
			},
			{
				Elements: []PathElementDef{{Name: "MixPoint"}, {Name: "Pump1"}},
			},
		},
	}}}, f)

	mp := mpath[0]
	if mp.Type != BRC_PTYP {
		t.Fatalf("経路種別 = %c, want B", rune(mp.Type))
	}
	// 末端経路の種別は「先頭要素 → 最後尾要素」の順に判定される。
	//   [0] Boiler→BranchPt   : 先頭が分岐でも合流でもなく、最後尾が分岐なので未設定のまま
	//   [1] BranchPt→…        : 先頭が分岐なので DIVERG_LPTP('b')
	//   [2] BranchPt→…        : 同上
	//   [3] MixPoint→Pump1    : 先頭が合流(ncv++)だが最後尾が合流でないので OUT_LPTP('o') で上書き
	wantTypes := []PathType{' ', DIVERG_LPTP, DIVERG_LPTP, OUT_LPTP}
	for j, want := range wantTypes {
		if got := mp.Plist[j].Type; got != want {
			t.Errorf("PLIST[%d] の種別 = %c, want %c", j, rune(got), rune(want))
		}
	}
	// 先頭が合流の末端経路は1本(4本目は MixPoint 始まりだが OUT_LPTP で上書きされる)
	if mp.Ncv != 1 {
		t.Errorf("Ncv = %d, want 1", mp.Ncv)
	}
	// 分岐・合流要素は末端経路の先頭/末尾では端子を割り当てない
	if mp.Plist[0].Pelm[1].Out != nil {
		t.Errorf("末尾の分岐要素に出口が割り当てられている")
	}
	if mp.Plist[1].Pelm[0].In != nil {
		t.Errorf("先頭の分岐要素に入口が割り当てられている")
	}
}

// 空気系統(`-f A`)では湿度経路が複製され、温度経路と相互参照が張られること。
func TestBuildPath_AirPathCopiesHumidityPath(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "AirPath", Sys: "A", Fluid: "A",
		Plists: []PathListDef{{
			Flow: PathFlowConst(0.05),
			Elements: []PathElementDef{
				{Name: "_OA"}, {Name: "Coil1"}, {Name: "Fan1"}, {Name: "LivingRoom"},
			},
		}},
	}}}, f)

	if len(mpath) != 2 {
		t.Fatalf("MPATH 数 = %d, want 2 (温度経路 + 湿度経路)", len(mpath))
	}
	mt, mx := mpath[0], mpath[1]
	if mt.Fluid != AIRa_FLD || mx.Fluid != AIRx_FLD {
		t.Errorf("流体種別 = %c/%c, want a/x", rune(mt.Fluid), rune(mx.Fluid))
	}
	if mx.Name != mt.Name+".x" {
		t.Errorf("湿度経路名 = %q, want %q", mx.Name, mt.Name+".x")
	}
	plt, plx := mt.Plist[0], mx.Plist[0]
	if plt.Plistx != plx || plt.Lpair != plx {
		t.Errorf("末端経路の温度⇔湿度の相互参照が張られていない")
	}
	if plt.Org != true || plx.Org != false {
		t.Errorf("Org フラグ = %v/%v, want true/false", plt.Org, plx.Org)
	}
	if plt.Go != plx.Go {
		t.Errorf("流量が湿度経路にコピーされていない")
	}
	// 湿度経路にコピーされるのは Airpathcpy が立つ機器だけ
	if len(plx.Pelm) > len(plt.Pelm) {
		t.Errorf("湿度経路の要素数 = %d, 温度経路 = %d", len(plx.Pelm), len(plt.Pelm))
	}
	for _, pe := range plx.Pelm {
		if !pe.Cmp.Airpathcpy {
			t.Errorf("Airpathcpy でない機器 %s が湿度経路に入っている", pe.Cmp.Name)
		}
		if pe.Out == nil || pe.Out.Fluid != AIRx_FLD {
			t.Errorf("湿度経路の要素 %s の出口が湿度用になっていない", pe.Cmp.Name)
		}
	}
}

// `-f a`(温度のみ)では湿度経路を作らない。
func TestBuildPath_DryAirPathHasNoHumidityCopy(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "DryAir", Sys: "A", Fluid: "a",
		Plists: []PathListDef{{
			Flow:     PathFlowConst(0.03),
			Elements: []PathElementDef{{Name: "_OA"}, {Name: "Fan2"}, {Name: "Bedroom"}},
		}},
	}}}, f)

	if len(mpath) != 1 {
		t.Fatalf("MPATH 数 = %d, want 1", len(mpath))
	}
	if mpath[0].Fluid != AIRa_FLD {
		t.Errorf("流体種別 = %c, want a", rune(mpath[0].Fluid))
	}
}

// 流量・流量比率の名前解決(設定値スケジュール → envptr)。
func TestBuildPath_ResolvesFlowNames(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "P", Sys: "A", Fluid: "W",
		Plists: []PathListDef{
			{
				Flow:     PathFlowRef("FlowSched"),
				Elements: []PathElementDef{{Name: "Boiler"}, {Name: "BranchPt"}},
			},
			{
				Rate:     PathFlowRef("RateSched"),
				Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotPipe"}, {Name: "MixPoint"}},
			},
			{
				Rate:     PathFlowConst(0.4),
				Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotPipe2"}, {Name: "MixPoint"}},
			},
			{
				Elements: []PathElementDef{{Name: "MixPoint"}, {Name: "Pump1"}},
			},
		},
	}}}, f)

	mp := mpath[0]
	if mp.Plist[0].Go != &f.Schdl.Val[0] {
		t.Errorf("流量が設定値スケジュールに解決されていない")
	}
	if mp.Plist[1].Rate != &f.Schdl.Val[1] {
		t.Errorf("流量比率が設定値スケジュールに解決されていない")
	}
	if mp.Plist[2].Rate == nil || *mp.Plist[2].Rate != 0.4 {
		t.Errorf("固定値の流量比率が入っていない")
	}
	if !mp.Rate {
		t.Errorf("流量比率フラグ(MPATH.Rate)が立っていない")
	}
}

// `(<内部変数名>)` は envptr で解決される(スケジュールに無い名前のフォールバック)。
func TestBuildPath_ResolvesFlowByEnvptr(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "P", Sys: "A", Fluid: "W",
		Plists: []PathListDef{{
			Flow:     PathFlowRef("Twsup"),
			Elements: []PathElementDef{{Name: "Boiler"}, {Name: "HotPipe"}},
		}},
	}}}, f)

	if got := mpath[0].Plist[0].Go; got != &f.Wd.Twsup {
		t.Errorf("流量が WDAT.Twsup に解決されていない: %v", got)
	}
}

// 蓄熱槽のバッチ運転指定(`<機器名>[<識別子>]/<切替スケジュール名>`)。
func TestBuildPath_StankBatchSchedule(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "DHW", Sys: "D", Fluid: "W",
		Plists: []PathListDef{{
			Flow: PathFlowConst(0.01),
			Elements: []PathElementDef{
				{Name: "CWsup"},
				{Name: "Tank1", Ident: "C", BatchSchedule: pathStrptr("BatchSched")},
			},
		}},
	}}}, f)

	pl := mpath[0].Plist[0]
	if !pl.Batch {
		t.Fatalf("PLIST.Batch が立っていない")
	}
	_, tank, err := FindComponent("Tank1", f.Compnt)
	if err != nil {
		t.Fatal(err)
	}
	stank := tank.Eqp.(*STANK)
	hit := false
	for i := 0; i < stank.Nin; i++ {
		if stank.Pthcon[i] == ELIOType('C') && stank.Batchcon[i] != nil && *stank.Batchcon[i] == ON_SW {
			hit = true
		}
	}
	if !hit {
		t.Errorf("蓄熱槽のバッチ運転切替スケジュールが結線されていない: %v", stank.Batchcon)
	}
}

// `/` だけ書いた場合(切替スケジュール名が空)は入力エラーで止まる
// (C版はスケジュールの検索に失敗したまま PLIST.Batch を立てて続ける)。
func TestBuildPath_StankBatchWithEmptyScheduleStops(t *testing.T) {
	f := newPathFixture(t)
	var sb strings.Builder
	f.Simc.Stdout = &sb
	ee := catchExitError(t, func() {
		buildPathFrom(&PathInput{Paths: []MainPathDef{{
			Name: "DHW", Sys: "D", Fluid: "W",
			Plists: []PathListDef{{
				Flow: PathFlowConst(0.01),
				Elements: []PathElementDef{
					{Name: "CWsup"},
					{Name: "Tank1", Ident: "C", BatchSchedule: pathStrptr("")},
				},
			}},
		}}}, f)
	})
	if ee == nil || !strings.Contains(sb.String(), "バッチ運転の切替スケジュール") {
		t.Errorf("`Tank1[C]/` で止まらない(%v):\n%s", ee, sb.String())
	}
}

// カロリーメータは PELM を作らず、識別子ごとに別々の参照を持つ。
func TestBuildPath_QmeasIdentifiers(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "P", Sys: "A", Fluid: "W",
		Plists: []PathListDef{{
			Flow: PathFlowConst(0.01),
			Elements: []PathElementDef{
				{Name: "CWsup"},
				{Name: "Meter", Ident: "C"},
				{Name: "Boiler"},
				{Name: "Meter", Ident: "H"},
				{Name: "Meter", Ident: "G"},
				{Name: "HotPipe"},
			},
		}},
	}}}, f)

	pl := mpath[0].Plist[0]
	// カロリーメータは PELM にならないので 6 - 3 = 3 要素
	if len(pl.Pelm) != 3 {
		t.Fatalf("要素数 = %d, want 3", len(pl.Pelm))
	}
	_, meter, err := FindComponent("Meter", f.Compnt)
	if err != nil {
		t.Fatal(err)
	}
	q := meter.Eqp.(*QMEAS)
	if q.PlistG != pl || q.PlistTh != pl || q.PlistTc != pl {
		t.Errorf("カロリーメータの末端経路参照が張られていない")
	}
	if q.G != &pl.G {
		t.Errorf("カロリーメータの流量参照が張られていない")
	}
	// `[C]` は先頭から数えて1要素目の手前、`[H]` は2要素目の手前
	if q.Nelmc != 1 || q.Nelmh != 2 {
		t.Errorf("要素番号 Nelmc=%d Nelmh=%d, want 1/2", q.Nelmc, q.Nelmh)
	}
}

// 弁は PELM を作らず、末端経路と相互参照する。
func TestBuildPath_ValveIsNotAnElement(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "P", Sys: "A", Fluid: "W",
		Plists: []PathListDef{
			{
				Flow:     PathFlowConst(0.02),
				Elements: []PathElementDef{{Name: "Boiler"}, {Name: "BranchPt"}},
			},
			{
				Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotValv"}, {Name: "HotPipe"}, {Name: "MixPoint"}},
			},
			{
				Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "ColdValv"}, {Name: "HotPipe2"}, {Name: "MixPoint"}},
			},
			{
				Elements: []PathElementDef{{Name: "MixPoint"}, {Name: "Pump1"}},
			},
		},
	}}}, f)

	pl := mpath[0].Plist[1]
	if len(pl.Pelm) != 3 {
		t.Fatalf("弁が要素として数えられている: 要素数 = %d, want 3", len(pl.Pelm))
	}
	if pl.Nvalv != 1 || pl.Valv == nil {
		t.Fatalf("弁の相互参照が張られていない: Nvalv=%d Valv=%v", pl.Nvalv, pl.Valv)
	}
	if pl.Valv.Plist != pl {
		t.Errorf("弁から末端経路への逆参照が違う")
	}
}

// `-monitor <末端経路名>` の解決(Valvinit)が既定名 `Path<N>` で効くこと。
// 既定名の番号は **SYSPTH セクション全体の通し番号**(C版 iPlist と同じ)。
func TestBuildPath_ValvinitResolvesDefaultPlistName(t *testing.T) {
	f := newPathFixture(t)
	// pathFixtureSyscmp は `-monitor Path5` を指定している。
	// 1本目の経路系統で Path0、2本目で Path1..Path4 が出るので Path5 は
	// 2本目の経路系統の5番目の末端経路。
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{
		{
			Name: "First", Sys: "A", Fluid: "W",
			Plists: []PathListDef{{
				Flow:     PathFlowConst(0.01),
				Elements: []PathElementDef{{Name: "Boiler"}, {Name: "HotPipe"}},
			}},
		},
		{
			Name: "Second", Sys: "A", Fluid: "W",
			Plists: []PathListDef{
				{
					Flow:     PathFlowConst(0.02),
					Elements: []PathElementDef{{Name: "Boiler"}, {Name: "BranchPt"}},
				},
				{Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotValv"}, {Name: "MixPoint"}}},
				{Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "ColdValv"}, {Name: "MixPoint"}}},
				{Elements: []PathElementDef{{Name: "MixPoint"}, {Name: "Pump1"}}},
				{Elements: []PathElementDef{{Name: "CWsup"}, {Name: "HotPipe2"}}},
			},
		},
	}}, f)

	if got := mpath[0].Plist[0].Plistname; got != "Path0" {
		t.Errorf("1本目の末端経路名 = %q, want Path0", got)
	}
	if got := mpath[1].Plist[0].Plistname; got != "Path1" {
		t.Errorf("2本目の先頭末端経路名 = %q, want Path1 (通し番号が経路系統ごとに"+
			"リセットされている)", got)
	}
	want := mpath[1].Plist[4]
	if want.Plistname != "Path5" {
		t.Fatalf("監視対象の末端経路名 = %q, want Path5", want.Plistname)
	}
	for _, v := range f.Eqsys.Valv {
		if v.MonPlist != want {
			t.Errorf("弁 %s の監視対象が解決されていない: %v", v.Name, v.MonPlist)
		}
		if v.MGo != &want.G {
			t.Errorf("弁 %s の監視流量が解決されていない", v.Name)
		}
	}
}

// `<機器名>:<補助情報>` は末端経路に名前を付ける(CONTL の pathvptr から引ける)。
func TestBuildPath_ElementLabelNamesThePathList(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "P", Sys: "A", Fluid: "W",
		Plists: []PathListDef{{
			Flow: PathFlowConst(0.01),
			Elements: []PathElementDef{
				{Name: "Boiler", Label: pathStrptr("main")}, {Name: "HotPipe"},
			},
		}},
	}}}, f)

	if got := mpath[0].Plist[0].Name; got != "Boiler:main" {
		t.Errorf("末端経路名 = %q, want %q", got, "Boiler:main")
	}
}

// `:` 形式の要素は入出口識別記号を代入しないので**直前の要素の値を引き継ぐ**
// (C版 Pathdata の ci/co が関数スコープ変数であることの再現)。
//
// 蓄熱槽は pelmco が Pelm.Co を書き換えないので、引き継いだ識別記号が
// そのまま残ることを直接確認できる。引き継ぎが無ければ Co は ' ' のままになり、
// pelmco の蓄熱槽分岐が接続口を見つけられない。
func TestBuildPath_LabelFormCarriesOverIdent(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{{
		Name: "DHW", Sys: "D", Fluid: "W",
		Plists: []PathListDef{{
			Flow: PathFlowConst(0.01),
			Elements: []PathElementDef{
				{Name: "CWsup"},
				// カロリーメータは PELM を作らないが ci/co は更新する
				{Name: "Meter", Ident: "C"},
				// `[` も `/` も無く `:` があるので ci/co は直前の 'C' のまま
				{Name: "Tank1", Label: pathStrptr("x")},
			},
		}},
	}}}, f)

	pl := mpath[0].Plist[0]
	if got := pl.Name; got != "Tank1:x" {
		t.Errorf("末端経路名 = %q, want %q", got, "Tank1:x")
	}
	tank := pl.Pelm[len(pl.Pelm)-1]
	if tank.Cmp.Name != "Tank1" {
		t.Fatalf("最後の要素 = %s, want Tank1", tank.Cmp.Name)
	}
	if tank.Co != ELIOType('C') || tank.Ci != ELIOType('C') {
		t.Errorf("`:` 形式の要素の Ci/Co = %q/%q, want 'C'/'C'(直前の要素からの引き継ぎ)",
			rune(tank.Ci), rune(tank.Co))
	}
}

// 未知流量の構造解析(pflowstrct)が走っていること。
func TestBuildPath_FlowStructureIsAnalysed(t *testing.T) {
	f := newPathFixture(t)
	mpath, _, _ := buildPathFrom(&PathInput{Paths: []MainPathDef{
		{
			// 流量既知の貫流経路
			Name: "Known", Sys: "A", Fluid: "W",
			Plists: []PathListDef{{
				Flow:     PathFlowConst(0.01),
				Elements: []PathElementDef{{Name: "CWsup"}, {Name: "HotPipe"}},
			}},
		},
		{
			// 流量未指定の分岐経路
			Name: "Unknown", Sys: "A", Fluid: "W",
			Plists: []PathListDef{
				{Elements: []PathElementDef{{Name: "Boiler"}, {Name: "BranchPt"}}},
				{Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "HotPipe2"}, {Name: "MixPoint"}}},
				{Elements: []PathElementDef{{Name: "BranchPt"}, {Name: "Coil1"}, {Name: "MixPoint"}}},
				{Elements: []PathElementDef{{Name: "MixPoint"}, {Name: "Pump1"}}},
			},
		},
	}}, f)

	// PLIST.UnknownFlow は「流量が未知なら 0、既知なら 1」という反転した意味を持つ
	// (pflowstrct が未知の末端経路だけ 0 に落とす)。流量を与えた経路は 1 のまま。
	if got := mpath[0].Plist[0].UnknownFlow; got != 1 {
		t.Errorf("流量既知の末端経路の UnknownFlow = %d, want 1", got)
	}
	// 分岐・合流の解の並び(Mpath.Pl)と分岐合流機器(Cbcmp)が確保される
	mp := mpath[1]
	if len(mp.Pl) == 0 || len(mp.Cbcmp) == 0 {
		t.Fatalf("pflowstrct の作業領域が確保されていない: Pl=%d Cbcmp=%d",
			len(mp.Pl), len(mp.Cbcmp))
	}
	nUnknown := 0
	for _, pl := range mp.Plist {
		if pl.UnknownFlow == 0 {
			nUnknown++
			if pl.N == INAN {
				t.Errorf("流量未知の末端経路 %s に連立方程式の番号が振られていない",
					pl.Plistname)
			}
		}
	}
	if nUnknown != len(mp.Plist) {
		t.Errorf("流量未知の末端経路の数 = %d, want %d", nUnknown, len(mp.Plist))
	}
	if mp.NGv != nUnknown {
		t.Errorf("未知流量の数 NGv=%d, want %d", mp.NGv, nUnknown)
	}
	// 分岐機器が Cbcmp に登録される
	found := false
	for _, c := range mp.Cbcmp {
		if c != nil && c.Name == "BranchPt" {
			found = true
		}
	}
	if !found {
		t.Errorf("分岐機器が Cbcmp に登録されていない")
	}
}

// nil の DTO を渡しても panic しない(空セクション相当)。
func TestBuildPath_NilInput(t *testing.T) {
	f := newPathFixture(t)
	mpath, plist, pelm := buildPathFrom(nil, f)
	if len(mpath) != 0 || len(plist) != 0 || len(pelm) != 0 {
		t.Errorf("nil DTO から経路が作られた: %d/%d/%d", len(mpath), len(plist), len(pelm))
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// .txt 経由と手組み DTO から同一の経路グラフが得られること。
func TestPathdata_TextAndDTOProduceSameGraph(t *testing.T) {
	fromText := newPathFixture(t)
	textMpath, textPlist, textPelm := pathdataFrom(t, pathSampleText, fromText)

	fromDTO := newPathFixture(t)
	dtoMpath, dtoPlist, dtoPelm := buildPathFrom(pathSampleInput(), fromDTO)

	if len(textPlist) != len(dtoPlist) || len(textPelm) != len(dtoPelm) {
		t.Errorf("PLIST/PELM の数が違う: text=%d/%d dto=%d/%d",
			len(textPlist), len(textPelm), len(dtoPlist), len(dtoPelm))
	}
	if diff := cmp.Diff(pathGraphDump(textMpath), pathGraphDump(dtoMpath)); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で経路グラフが違う (-text +dto):\n%s", diff)
	}
}

// DTO が JSON 往復で変わらないこと(まともな設定フォーマットとして使える証拠)。
func TestPathInput_JSONRoundTrip(t *testing.T) {
	want := pathSampleInput()

	b, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var got PathInput
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if diff := cmp.Diff(want, &got, cmp.AllowUnexported(PathInput{})); diff != "" {
		t.Errorf("JSON 往復で DTO が変わった (-want +got):\n%s", diff)
	}

	// JSON からも同じ経路グラフが作れること
	f1 := newPathFixture(t)
	f2 := newPathFixture(t)
	if diff := cmp.Diff(
		pathGraphDump(mustBuildPath(want, f1)),
		pathGraphDump(mustBuildPath(&got, f2)),
	); diff != "" {
		t.Errorf("JSON 往復後の経路グラフが違う (-want +got):\n%s", diff)
	}
}

func mustBuildPath(in *PathInput, f *pathFixture) []*MPATH {
	mpath, _, _ := buildPathFrom(in, f)
	return mpath
}

// --------------------------------------------------------------------
// 4. strkey(組込みシステム要素の変数参照)
// --------------------------------------------------------------------

// strkey は C版と同じく**先頭の `_` を区切りにしない**こと。
//
// SYSPTH では `_CW` / `_OA` / `_OAKl` のような組込み・外気導入用の機器を
// 経路要素として書く。それらの出口温湿度を CONTL や `(<内部変数名>)` から
// 参照するとき、旧 Go版(`strings.Split(s,"_")`)では key[0] が空文字列になり
// 機器名の照合に必ず失敗していた。
func TestStrkey_MatchesCVersion(t *testing.T) {
	cases := []struct {
		s    string
		want []string
	}{
		{"Boiler_Tout", []string{"Boiler", "Tout"}},
		{"LivingRoom_LR_FloorPanel_Ts", []string{"LivingRoom", "LR", "FloorPanel", "Ts"}},
		// 先頭の `_` は区切りにならない(C版は ss+1 から走査する)
		{"_OA_xout", []string{"_OA", "xout"}},
		{"_CW_Twout", []string{"_CW", "Twout"}},
		{"_OA", []string{"_OA"}},
		{"_", []string{"_"}},
		// 区切りの直後の1文字は判定をスキップする(C版の `st++` が2回効く)
		{"a__b", []string{"a", "_b"}},
		// 末尾の `_` は空のキーを作る
		{"a_", []string{"a", ""}},
		{"Ta", []string{"Ta"}},
	}

	for _, c := range cases {
		got := strkey(c.s)
		if len(got) != len(c.want) {
			t.Errorf("strkey(%q) の要素数 = %d, want %d (got=%q)", c.s, len(got), len(c.want), got)
			continue
		}
		if diff := cmp.Diff(c.want, got); diff != "" {
			t.Errorf("strkey(%q) (-want +got):\n%s", c.s, diff)
		}
	}

	if key := strkey(""); key != nil {
		t.Errorf("strkey(\"\") = %q, want nil", key)
	}
}
