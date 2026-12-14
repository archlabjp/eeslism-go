// PCM セクションの DTO 層(dto_pcm.go / blpcm.go の parsePCM・buildPCM)のテスト。
//
// 検証したいこと:
//  1. parsePCM: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildPCM: **手で組んだ DTO** から内部モデル []*PCM が構築できること
//     (= プログラマティック経路が動く証拠)
//  3. **物性値テーブルをファイルシステムに一切触れずに与えられること**
//     (`buildPCM(in, nil, ...)` + `PCMInput.Tables`)。PCM セクション固有の
//     最大の論点。任意の fs.FS(fstest.MapFS)からも読めること。
//  4. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の []*PCM が得られること。JSON 往復でも変わらないこと
//  5. C版 blpcm.c とのキー解析の一致(綴り誤りの回帰テスト)
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*、特に
// L3_system/pcm_wall)が担保する。テキスト経路も必ず parsePCM → buildPCM を
// 通るため、比較テストがそのまま DTO→構築 の検証になっている。
package eeslism

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
)

// pcmSection は PCM セクションを含むテキストから、
// PCMdata / parsePCM に渡すのと同じ *EeTokens を作る。
func pcmSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "PCM" {
		t.Fatalf("pcmSection: 先頭トークンが PCM ではない: %q", tok)
	}
	return tokens.GetSection()
}

// pcmCmpOpt は内部モデル []*PCM を比較するためのオプション。
func pcmCmpOpt() cmp.Option {
	return cmp.AllowUnexported(PCM{}, PCMPARAM{}, CHARTABLE{})
}

// 代表的な PCM セクション。
// 既定モデル(Ctype=2)、双曲線関数(Ctype=3)のパラメータ、有理関数(Ctype=7)の
// 全パラメータ、テーブル形式(spcheattable/conducttable/table/minTempChange)、
// フラグ(-iterate / -pcmnode)を一通り含む。
const pcmSampleText = `PCM
	SBPCM	Ql=200000000 Condl=0.1 Conds=0.1 Crol=1000000 Cros=1000000
			Ts=20.0 Tl=25.0 Tp=22.5 Ctype=2
			-pcmnode -iterate DivTemp=1000 nWeight=0.1 IterateJudge=0.01 ;
	Hyper	Ctype=3 Ql=170500000 Condl=0.25 Conds=0.25 Crol=1364000 Cros=1364000
			Ts=22 Tl=25 Tp=23.5 B=2.0 T=1.5 ;
	Rational	Ctype=7 Condl=0.2 Conds=0.2 Crol=1000000 Cros=1000000 Ts=20 Tl=26
			a=1 b=2 c=3 d=4 e=5 f=6 bs=1.5 bl=2.5 skew=0.5 omega=1.5 ;
	Tabled	spcheattable=enthalpy.txt table=e conducttable=cond.txt
			minTempChange=0.25 ;
*
`

// pcmSampleInput は pcmSampleText と等価な DTO を手で組み立てたもの。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func pcmSampleInput() *PCMInput {
	return &PCMInput{
		PCMs: []PCMDef{
			{
				Name:         "SBPCM",
				Ql:           Float64Ptr(200000000),
				Condl:        Float64Ptr(0.1),
				Conds:        Float64Ptr(0.1),
				Crol:         Float64Ptr(1000000),
				Cros:         Float64Ptr(1000000),
				Ts:           Float64Ptr(20.0),
				Tl:           Float64Ptr(25.0),
				Tp:           Float64Ptr(22.5),
				Ctype:        IntPtr(2),
				DivTemp:      IntPtr(1000),
				NWeight:      Float64Ptr(0.1),
				IterateJudge: Float64Ptr(0.01),
				Iterate:      true,
				PCMNode:      true,
			},
			{
				Name:   "Hyper",
				Ctype:  IntPtr(3),
				Ql:     Float64Ptr(170500000),
				Condl:  Float64Ptr(0.25),
				Conds:  Float64Ptr(0.25),
				Crol:   Float64Ptr(1364000),
				Cros:   Float64Ptr(1364000),
				Ts:     Float64Ptr(22),
				Tl:     Float64Ptr(25),
				Tp:     Float64Ptr(23.5),
				Params: &PCMParams{CapB: Float64Ptr(2.0), CapT: Float64Ptr(1.5)},
			},
			{
				Name:  "Rational",
				Ctype: IntPtr(7),
				Condl: Float64Ptr(0.2),
				Conds: Float64Ptr(0.2),
				Crol:  Float64Ptr(1000000),
				Cros:  Float64Ptr(1000000),
				Ts:    Float64Ptr(20),
				Tl:    Float64Ptr(26),
				Params: &PCMParams{
					A: Float64Ptr(1), B: Float64Ptr(2), C: Float64Ptr(3),
					D: Float64Ptr(4), E: Float64Ptr(5), F: Float64Ptr(6),
					Bs: Float64Ptr(1.5), Bl: Float64Ptr(2.5),
					Skew: Float64Ptr(0.5), Omega: Float64Ptr(1.5),
				},
			},
			{
				Name:              "Tabled",
				SpecificHeatTable: "enthalpy.txt",
				TableType:         "e",
				ConductivityTable: "cond.txt",
				MinTempChange:     Float64Ptr(0.25),
			},
		},
	}
}

// pcmSampleTables は pcmSampleText が参照するテーブルの実体(DTO 内蔵カタログ)。
func pcmSampleTables() []PCMTable {
	return []PCMTable{
		NewPCMTable("enthalpy.txt",
			[]float64{20.0, 22.0, 25.0, 27.0},
			[]float64{0.0, 2728000.0, 173228000.0, 175956000.0}),
		NewPCMTable("cond.txt",
			[]float64{20.0, 25.0, 30.0},
			[]float64{0.22, 0.24, 0.26}),
	}
}

// pcmSampleTableText は pcmSampleTables と同じ内容のテーブルファイル本文。
var pcmSampleTableText = map[string]string{
	"enthalpy.txt": "20.0 0.0\n22.0 2728000.0\n25.0 173228000.0\n27.0 175956000.0\n",
	"cond.txt":     "20.0 0.22\n25.0 0.24\n30.0 0.26\n",
}

// --------------------------------------------------------------------
// 1. parsePCM (トークン列 → DTO)
// --------------------------------------------------------------------

func TestParsePCM(t *testing.T) {
	got := parsePCM(pcmSection(t, pcmSampleText), stderrMsg())
	want := pcmSampleInput()

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parsePCM の結果が想定と異なる (-want +got):\n%s", diff)
	}
}

// parsePCM は既定値の適用も番兵値(FNAN)の代入もしない(build の担当)。
func TestParsePCM_LeavesDefaultsToBuild(t *testing.T) {
	in := parsePCM(pcmSection(t, "PCM\n\tBare Condl=0.1 ;\n*\n"), stderrMsg())

	if len(in.PCMs) != 1 {
		t.Fatalf("PCM 数 = %d, want 1", len(in.PCMs))
	}
	d := in.PCMs[0]
	if d.Ctype != nil || d.DivTemp != nil || d.NWeight != nil || d.IterateJudge != nil {
		t.Errorf("未指定の項目に既定値が入っている: %+v", d)
	}
	if d.Ql != nil || d.Ts != nil || d.Params != nil {
		t.Errorf("未指定の項目に番兵値が入っている: %+v", d)
	}
	if d.Iterate || d.PCMNode {
		t.Errorf("未指定のフラグが立っている: %+v", d)
	}
}

// C版 blpcm.c のキーは strncmp(s,"nWeight",7) であり、正しい綴りは "nWeight"。
// 旧 Go 版は "nWieght" という綴り誤りで C版の入力を取りこぼしていた。
func TestParsePCM_NWeightKeyMatchesCVersion(t *testing.T) {
	in := parsePCM(pcmSection(t, "PCM\n\tW nWeight=0.1 ;\n*\n"), stderrMsg())

	if got := in.PCMs[0].NWeight; got == nil || *got != 0.1 {
		t.Errorf("nWeight=0.1 が解釈されていない: %v (C版 blpcm.c は strncmp(s,\"nWeight\",7))", got)
	}

	// 綴り誤り側は未知キーとして入力エラーで止める(C版は警告して読み捨てる)。
	ee := catchExitError(t, func() { parsePCM(pcmSection(t, "PCM\n\tW nWieght=0.1 ;\n*\n"), stderrMsg()) })
	if ee == nil || ee.Code != 1 {
		t.Errorf("nWieght(綴り誤り) = %v, want *ExitError(1)", ee)
	}
}

// 同じキーが複数回書かれた場合、C版は逐次代入なので後勝ち。DTO も後勝ちで一致する。
func TestParsePCM_DuplicateKeyIsLastWins(t *testing.T) {
	in := parsePCM(pcmSection(t, "PCM\n\tW Ql=1 Ql=2 Ctype=3 Ctype=4 -iterate ;\n*\n"), stderrMsg())

	if got := *in.PCMs[0].Ql; got != 2 {
		t.Errorf("Ql = %v, want 2 (後勝ち)", got)
	}
	if got := *in.PCMs[0].Ctype; got != 4 {
		t.Errorf("Ctype = %v, want 4 (後勝ち)", got)
	}
}

// C版 fscanf(" %s ") は空白・改行を読み飛ばす。1つの PCM 定義が複数行に
// またがっていても、行の切れ目は解釈に影響しない。
func TestParsePCM_LineBreaksAreIgnored(t *testing.T) {
	oneLine := parsePCM(pcmSection(t, "PCM\n\tW Ql=1 Condl=2 Conds=3 -iterate ;\n*\n"), stderrMsg())
	multiLine := parsePCM(pcmSection(t, "PCM\n\tW\n\t\tQl=1\n\t\tCondl=2\n\n\t\tConds=3\n\t\t-iterate\n\t\t;\n*\n"), stderrMsg())

	if diff := cmp.Diff(oneLine, multiLine); diff != "" {
		t.Errorf("行の切れ目で解釈が変わった (-oneline +multiline):\n%s", diff)
	}
}

func TestParsePCMTable(t *testing.T) {
	got, bad := parsePCMTable(pcmSampleTableText["enthalpy.txt"])
	want := pcmSampleTables()[0].Rows

	if bad != "" {
		t.Errorf("parsePCMTable bad = %q, want \"\"", bad)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parsePCMTable の結果が想定と異なる (-want +got):\n%s", diff)
	}

	// 末尾に改行が無くても最後の行が読める(既存のテストデータがそう)。
	if rows, bad := parsePCMTable("1 10\n2 20"); len(rows) != 2 || bad != "" {
		t.Errorf("末尾改行なしで行数 = %d, bad = %q, want 2, \"\"", len(rows), bad)
	}
	// 数値として読めない語は bad に返す(C版・旧実装の fscanf ループは黙って打ち切っていた)。
	if _, bad := parsePCMTable("1 10\n2 20\nEND\n"); bad != "END" {
		t.Errorf("不正な語 bad = %q, want END", bad)
	}
	// 最後の対が欠けている。
	if _, bad := parsePCMTable("1 10\n2"); bad != "2" {
		t.Errorf("欠けた対 bad = %q, want 2", bad)
	}
}

// --------------------------------------------------------------------
// 2. buildPCM (手で組んだ DTO → 内部モデル)
// --------------------------------------------------------------------

func TestBuildPCM_FromHandWrittenDTO(t *testing.T) {
	in := &PCMInput{
		PCMs: []PCMDef{{
			Name:    "Hand",
			Ql:      Float64Ptr(1.7e8),
			Condl:   Float64Ptr(0.25),
			Conds:   Float64Ptr(0.25),
			Crol:    Float64Ptr(1364000),
			Cros:    Float64Ptr(1364000),
			Ts:      Float64Ptr(22),
			Tl:      Float64Ptr(25),
			Tp:      Float64Ptr(23.5),
			Ctype:   IntPtr(3),
			DivTemp: IntPtr(10),
			Iterate: true,
			Params:  &PCMParams{CapB: Float64Ptr(2.0), CapT: Float64Ptr(1.5)},
		}},
	}

	var pcm []*PCM
	pcmiterate := false
	buildPCM(liftedPCM(in), nil, &pcm, &pcmiterate, msgOut{})

	if len(pcm) != 1 {
		t.Fatalf("PCM 数 = %d, want 1", len(pcm))
	}
	p := pcm[0]
	if p.Name != "Hand" || p.Ql != 1.7e8 || p.Ts != 22 || p.Tl != 25 || p.Tp != 23.5 {
		t.Errorf("物性値が反映されていない: %+v", p)
	}
	if p.Ctype != 3 || p.DivTemp != 10 {
		t.Errorf("Ctype/DivTemp = %d/%d, want 3/10", p.Ctype, p.DivTemp)
	}
	if p.PCMp.B != 2.0 || p.PCMp.T != 1.5 {
		t.Errorf("大文字パラメータ B/T = %v/%v, want 2.0/1.5", p.PCMp.B, p.PCMp.T)
	}
	if !p.Iterate || !pcmiterate {
		t.Errorf("-iterate が反映されていない: Iterate=%v pcmiterate=%v", p.Iterate, pcmiterate)
	}
	// 既定値
	if !p.AveTemp || p.NWeight != 0.5 || p.IterateJudge != 0.05 ||
		p.Spctype != 'm' || p.Condtype != 'm' || !p.IterateTemp {
		t.Errorf("既定値が適用されていない: %+v", p)
	}
	// 未指定のパラメータは番兵値 FNAN
	if p.PCMp.a != FNAN || p.PCMp.skew != FNAN {
		t.Errorf("未指定パラメータが FNAN でない: a=%v skew=%v", p.PCMp.a, p.PCMp.skew)
	}
}

// 小文字 b と大文字 B、小文字 t 由来の Tp と大文字 T は別のパラメータである。
func TestBuildPCM_LowerAndUpperCaseParamsAreDistinct(t *testing.T) {
	in := &PCMInput{PCMs: []PCMDef{{
		Name:   "Case",
		Tp:     Float64Ptr(23.5),
		Params: &PCMParams{B: Float64Ptr(1), CapB: Float64Ptr(2), CapT: Float64Ptr(3)},
		// 必須の値(無いと入力エラーで止まる)
		Condl: Float64Ptr(0.2), Conds: Float64Ptr(0.2), Crol: Float64Ptr(3e6), Cros: Float64Ptr(2e6),
		Ql: Float64Ptr(2e8), Ts: Float64Ptr(22), Tl: Float64Ptr(25),
	}}}

	var pcm []*PCM
	pcmiterate := false
	buildPCM(liftedPCM(in), nil, &pcm, &pcmiterate, msgOut{})

	p := pcm[0]
	if p.PCMp.b != 1 || p.PCMp.B != 2 || p.PCMp.T != 3 || p.Tp != 23.5 {
		t.Errorf("b=%v B=%v T=%v Tp=%v, want 1 2 3 23.5", p.PCMp.b, p.PCMp.B, p.PCMp.T, p.Tp)
	}
}

// PCM が 1 つも無いときは出力先を書き換えない(C版の N==0 と同じ)。
func TestBuildPCM_EmptyInputLeavesTargetUntouched(t *testing.T) {
	pcm := []*PCM{{Name: "keepme"}}
	pcmiterate := false
	buildPCM(liftedPCM(&PCMInput{}), nil, &pcm, &pcmiterate, msgOut{})

	if len(pcm) != 1 || pcm[0].Name != "keepme" {
		t.Errorf("空入力で出力先が書き換えられた: %v", pcm)
	}
}

// --------------------------------------------------------------------
// 3. 物性値テーブルのファイル依存の切り離し【PCM 固有の最重要論点】
// --------------------------------------------------------------------

// テーブルの中身を DTO に直接置けば、ファイルシステムに一切触れずに
// テーブル形式の PCM を構築できる(buildPCM の第2引数が nil でよい)。
func TestBuildPCM_TableFromDTOWithoutFilesystem(t *testing.T) {
	in := &PCMInput{
		Tables: pcmSampleTables(),
		PCMs: []PCMDef{{
			Name:              "Tabled",
			SpecificHeatTable: "enthalpy.txt",
			TableType:         "e",
			ConductivityTable: "cond.txt",
		}},
	}

	var pcm []*PCM
	pcmiterate := false
	buildPCM(liftedPCM(in), nil, &pcm, &pcmiterate, msgOut{}) // ← fs.FS を渡さない

	p := pcm[0]
	if p.Spctype != 't' || p.Condtype != 't' {
		t.Fatalf("テーブル形式になっていない: Spctype=%c Condtype=%c", p.Spctype, p.Condtype)
	}

	ct := &p.Chartable[0]
	if ct.itablerow != 4 {
		t.Fatalf("itablerow = %d, want 4", ct.itablerow)
	}
	wantT := []float64{20.0, 22.0, 25.0, 27.0}
	wantC := []float64{0.0, 2728000.0, 173228000.0, 175956000.0}
	if diff := cmp.Diff(wantT, ct.T); diff != "" {
		t.Errorf("T が一致しない:\n%s", diff)
	}
	if diff := cmp.Diff(wantC, ct.Chara); diff != "" {
		t.Errorf("Chara が一致しない:\n%s", diff)
	}
	if ct.minTemp != 20.0 || ct.maxTemp != 27.0 {
		t.Errorf("minTemp/maxTemp = %v/%v, want 20/27", ct.minTemp, ct.maxTemp)
	}
	// 上下限外の線形外挿式(派生量)も組まれていること
	wantLowA := (wantC[1] - wantC[0]) / (wantT[1] - wantT[0])
	if ct.lowA != wantLowA || ct.lowB != wantC[0]-wantLowA*wantT[0] {
		t.Errorf("下限側の外挿式 lowA/lowB = %v/%v, want %v/%v",
			ct.lowA, ct.lowB, wantLowA, wantC[0]-wantLowA*wantT[0])
	}

	// 熱伝導率テーブルも読めていること
	if got := p.Chartable[1].itablerow; got != 3 {
		t.Errorf("熱伝導率テーブルの行数 = %d, want 3", got)
	}
	if p.Chartable[1].PCMchar != 'C' {
		t.Errorf("Chartable[1].PCMchar = %c, want C", p.Chartable[1].PCMchar)
	}

	// 実際に補間関数が使えること(テーブルが機能している証拠)
	if got := FNPCMenthalpy_table_lib(ct, 23.0); got <= wantC[1] || got >= wantC[2] {
		t.Errorf("22℃と25℃の間の補間値 = %v, want (%v, %v) の範囲", got, wantC[1], wantC[2])
	}
}

// 任意の fs.FS(ここでは fstest.MapFS)からテーブルを読める。
// os のファイルシステムに依存しないことの追加の実証。
func TestBuildPCM_TableFromArbitraryFS(t *testing.T) {
	fsys := fstest.MapFS{
		"enthalpy.txt": {Data: []byte(pcmSampleTableText["enthalpy.txt"])},
		"cond.txt":     {Data: []byte(pcmSampleTableText["cond.txt"])},
	}

	def := PCMDef{
		Name:              "Tabled",
		SpecificHeatTable: "enthalpy.txt",
		TableType:         "e",
		ConductivityTable: "cond.txt",
	}

	var fromFS []*PCM
	it1 := false
	buildPCM(liftedPCM(&PCMInput{PCMs: []PCMDef{def}}), fsys, &fromFS, &it1, msgOut{})

	var fromDTO []*PCM
	it2 := false
	buildPCM(liftedPCM(&PCMInput{Tables: pcmSampleTables(), PCMs: []PCMDef{def}}), nil, &fromDTO, &it2, msgOut{})

	if diff := cmp.Diff(fromFS, fromDTO, pcmCmpOpt()); diff != "" {
		t.Errorf("fs.FS 経由と DTO 内蔵カタログ経由で PCM が一致しない (-fs +dto):\n%s", diff)
	}
	if fromFS[0].Chartable[0].itablerow != 4 {
		t.Fatalf("テーブルが読めていない(空同士の一致で通っていないか確認)")
	}
}

// DTO 内蔵カタログは fs.FS より優先される(WALL の WallInput.Materials と同じ規範)。
func TestBuildPCM_DTOTableTakesPrecedenceOverFS(t *testing.T) {
	fsys := fstest.MapFS{
		"t.txt": {Data: []byte("0 0\n10 1000\n")},
	}
	in := &PCMInput{
		Tables: []PCMTable{NewPCMTable("t.txt", []float64{0, 10}, []float64{0, 9999})},
		PCMs:   []PCMDef{{Name: "P", SpecificHeatTable: "t.txt"}},
	}

	var pcm []*PCM
	it := false
	buildPCM(liftedPCM(in), fsys, &pcm, &it, msgOut{})

	if got := pcm[0].Chartable[0].Chara[1]; got != 9999 {
		t.Errorf("Chara[1] = %v, want 9999 (DTO 内蔵カタログが優先されるべき)", got)
	}
}

// --------------------------------------------------------------------
// 4. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の []*PCM が得られる。
// テキスト経路はテーブルをファイルから、DTO 経路は値から解決するが結果は同じ。
func TestPCM_TextAndProgrammaticPathsAgree(t *testing.T) {
	// テキスト経路用にテーブルファイルを一時ディレクトリへ用意する
	dir := t.TempDir()
	for name, body := range pcmSampleTableText {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("テーブルファイルの作成に失敗: %v", err)
		}
	}

	// (a) テキスト経路: PCMdata(= parsePCM → buildPCM)
	var fromText []*PCM
	iterText := false
	PCMdata(pcmSection(t, pcmSampleText), filepath.Join(dir, "case"), &fromText, &iterText, stderrMsg())

	// (b) プログラマティック経路: 手で組んだ DTO(テーブルも値で持つ) → buildPCM
	in := pcmSampleInput()
	in.Tables = pcmSampleTables()
	var fromDTO []*PCM
	iterDTO := false
	buildPCM(liftedPCM(in), nil, &fromDTO, &iterDTO, msgOut{})

	if diff := cmp.Diff(fromText, fromDTO, pcmCmpOpt()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で PCM が一致しない (-text +dto):\n%s", diff)
	}
	if iterText != iterDTO {
		t.Errorf("pcmiterate が一致しない: text=%v dto=%v", iterText, iterDTO)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(fromText) != 4 {
		t.Fatalf("PCM 数 = %d, want 4", len(fromText))
	}
	if !iterText {
		t.Errorf("pcmiterate = %v, want true", iterText)
	}
	if fromText[3].Chartable[0].itablerow != 4 || fromText[3].Chartable[1].itablerow != 3 {
		t.Errorf("テキスト経路でテーブルが読めていない: %d, %d",
			fromText[3].Chartable[0].itablerow, fromText[3].Chartable[1].itablerow)
	}
	if fromText[3].Chartable[0].minTempChng != 0.25 {
		t.Errorf("minTempChange が反映されていない: %v", fromText[3].Chartable[0].minTempChng)
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestPCMInput_JSONRoundTrip(t *testing.T) {
	orig := parsePCM(pcmSection(t, pcmSampleText), stderrMsg())
	orig.Tables = pcmSampleTables() // テーブル内蔵の DTO も往復できること

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back PCMInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 大文字キー B / T と小文字キー b が JSON でも混ざらないこと
	if orig.PCMs[1].Params.CapB == nil || back.PCMs[1].Params.CapB == nil ||
		*orig.PCMs[1].Params.CapB != *back.PCMs[1].Params.CapB {
		t.Errorf("大文字 B が JSON 往復で失われた")
	}
	if back.PCMs[2].Params.B == nil || *back.PCMs[2].Params.B != 2 {
		t.Errorf("小文字 b が JSON 往復で失われた: %v", back.PCMs[2].Params.B)
	}

	// 往復後の DTO からも同じ PCM が組める
	var fromOrig, fromBack []*PCM
	i1, i2 := false, false
	buildPCM(liftedPCM(orig), nil, &fromOrig, &i1, msgOut{})
	buildPCM(liftedPCM(&back), nil, &fromBack, &i2, msgOut{})
	if diff := cmp.Diff(fromOrig, fromBack, pcmCmpOpt()); diff != "" {
		t.Errorf("JSON 往復前後で PCM が一致しない (-before +after):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 5. WALL からの参照(セクション間参照は名前で持つ)
// --------------------------------------------------------------------

// buildPCM が作った []*PCM を buildWall がそのまま名前解決に使える。
// WALL 側は WallLayerPCM.Name で参照しているので変更不要であることの確認。
func TestBuildPCM_ResolvedByWallLayerName(t *testing.T) {
	var pcm []*PCM
	it := false
	buildPCM(liftedPCM(&PCMInput{PCMs: []PCMDef{{
		Name:  "PCMtest",
		Ql:    Float64Ptr(1.7e8),
		Condl: Float64Ptr(0.25), Conds: Float64Ptr(0.25),
		Crol: Float64Ptr(1364000), Cros: Float64Ptr(1364000),
		Ts: Float64Ptr(22), Tl: Float64Ptr(25),
	}}}), nil, &pcm, &it, msgOut{})

	wallIn := &WallInput{
		Materials: []WallMaterial{{Code: "ali", Cond: 9.3}, {Code: "GPB", Cond: 0.221, Cro: 830.0}},
		Walls: []WallDef{{Ble: "i", Name: "PCMwall", Layers: []WallLayer{
			WallMaterialLayer("GPB", 12).WithPCM("PCMtest", 0.5),
		}}},
	}
	var walls []*WALL
	dfwl := DFWL{}
	buildWall(liftedWall(wallIn, nil), nil, &walls, &dfwl, pcm, stderrMsg())

	if !walls[0].PCMflg {
		t.Fatalf("WALL が PCM を名前解決できていない")
	}
	if walls[0].PCM[1] != pcm[0] {
		t.Errorf("解決された PCM が違う: %v", walls[0].PCM[1])
	}
}
