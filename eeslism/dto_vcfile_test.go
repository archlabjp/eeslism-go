// VCFILE セクションの DTO 層(dto_vcfile.go / eevcdat.go の parseVcfile・buildVcfile)のテスト。
//
// 検証したいこと:
//  1. parseVcfile: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildVcfile: **手で組んだ DTO** から SIMCONTL.Vcfile が構築できること
//  3. **`.es` データをファイルシステムに一切触れずに与えられること**
//     (`buildVcfile(in, nil, simc)` + `VcfileInput.Contents`)。
//     VCFILE セクション固有の最大の論点。任意の fs.FS からも読めること
//  4. 往復の同値性(テキスト経路 = 手組み DTO)と JSON 往復
//  5. C版 eevcdat.c とのキー解析の一致
//
// VCFILE を通しで動かす比較ケースは
// tests/comparison/testdata/L2_equipment/boiler_heating/vcfile_qo_test.txt
// (ボイラ Qo と CONTL 条件式を VCFILE の時刻別値で与える)。
package eeslism

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
)

// vcfileSection は VCFILE セクションを含むテキストから、
// Vcfdata / parseVcfile に渡すのと同じ *EeTokens を作る。
func vcfileSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "VCFILE" {
		t.Fatalf("vcfileSection: 先頭トークンが VCFILE ではない: %q", tok)
	}
	return tokens.GetSection()
}

// vcfEsText は `.es` 形式のデータ(3.3節)のヘッダ部と1行分のデータを
// 1行に収めたもの。複数行の形は vcfEsMultiLine を参照。
const vcfEsText = `_Wdata# -tid h -tmid MDT -u t_C x_kg/kg ; -dtm 3600 -Ntime 24 # 1 1 1.00 5.10 0.0037
`

// vcfileSampleText は VCFILE セクションの代表例。
const vcfileSampleText = `VCFILE
	wd	-f weather.es ;
	sch	-f schedule.es ;
*
`

// vcfileSampleInput は vcfileSampleText と等価な DTO を手で組み立てたもの。
func vcfileSampleInput() *VcfileInput {
	return &VcfileInput{
		Vcfiles: []VcfileDef{
			{Name: "wd", File: "weather.es"},
			{Name: "sch", File: "schedule.es"},
		},
	}
}

// vcfileDump は構築結果 SIMCONTL.Vcfile の決定的なテキスト射影。
// VCFILE は io.ReadSeeker を持つため cmp で直接比較できない。
func vcfileDump(simc *SIMCONTL) string {
	var b strings.Builder
	for i := 0; i < len(simc.Vcfile); i++ {
		v := &simc.Vcfile[i]
		b.WriteString(v.Name + " fname=" + v.Fname)
		b.WriteString(" flid=" + v.Estl.Flid)
		b.WriteString(" tid=" + string(v.Estl.Tid))
		b.WriteString(" timeid=" + v.Estl.Timeid)
		b.WriteString(" units=" + strings.Join(v.Estl.Unit[:v.Estl.Nunit], ","))
		b.WriteString(" hasReader=")
		if v.Fi != nil {
			b.WriteString("y")
		} else {
			b.WriteString("n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ------------------------------------------------------------------
// parseVcfile
// ------------------------------------------------------------------

func TestParseVcfile(t *testing.T) {
	got := parseVcfile(vcfileSection(t, vcfileSampleText), stderrMsg())

	if diff := cmp.Diff(vcfileSampleInput(), got); diff != "" {
		t.Errorf("parseVcfile mismatch (-want +got):\n%s", diff)
	}
}

// C版 eevcdat.c のキーは `-f` ただ1つ(strcmp の完全一致)。
// それ以外のトークンは、C版は警告を出して読み飛ばすが、Go 版は入力エラーで止める。
func TestParseVcfile_UnknownKeyStops(t *testing.T) {
	var ee *ExitError
	out := captureMsg(func(o msgOut) {
		ee = catchExitError(t, func() {
			parseVcfile(vcfileSection(t, `VCFILE
	wd -x foo -f weather.es ;
*
`), o)
		})
	})
	if ee == nil || !strings.Contains(out, "xxx <Vcfdata> xxx Vcfile=wd (vcfileint) -x: 不明な指定です") {
		t.Errorf("未知の -x で止まらない(%v):\n%s", ee, out)
	}
}

// C版は fscanf("%s") なので改行はただの空白。エントリが複数行に
// またがっていても、`-f` とファイル名が別の行にあっても読めること。
//
// (旧 Go 版は EeTokens が行末に挟む "\n" トークンをキーとして扱ってしまい、
// 2番目以降のエントリ名が "\n" になるうえ改行のたびに `<Vcfdata>` の
// 警告を出していた。)
func TestParseVcfile_LineBreaksAreIgnored(t *testing.T) {
	got := parseVcfile(vcfileSection(t, `VCFILE
	wd
		-f
		weather.es
	;
	sch -f schedule.es ;
*
`), stderrMsg())

	if diff := cmp.Diff(vcfileSampleInput(), got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// `-f` を書かないエントリも C版は受け付ける(fname が NULL のまま進む)。
func TestParseVcfile_EntryWithoutFile(t *testing.T) {
	got := parseVcfile(vcfileSection(t, "VCFILE\n\twd ;\n*\n"), stderrMsg())

	want := &VcfileInput{Vcfiles: []VcfileDef{{Name: "wd"}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestVCFcount(t *testing.T) {
	section := vcfileSection(t, vcfileSampleText)
	if n := VCFcount(section); n != 2 {
		t.Errorf("VCFcount=%d, want 2", n)
	}
	// 位置が復元されていること
	if got := parseVcfile(section, stderrMsg()); len(got.Vcfiles) != 2 {
		t.Errorf("VCFcount 後に読み直せない: %+v", got)
	}
}

// ------------------------------------------------------------------
// buildVcfile: ファイルシステムに触れない構築
// ------------------------------------------------------------------

// VCFILE セクション固有の最大の論点。
// `VcfileInput.Contents` に `.es` の中身を置き、`vcfFS` に nil を渡せば
// ファイルシステムを一切使わずに VCFILE を構築できる。
func TestBuildVcfile_FromDTOWithoutFilesystem(t *testing.T) {
	in := &VcfileInput{
		Contents: []VcfileContent{NewVcfileContent("weather.es", vcfEsText)},
		Vcfiles:  []VcfileDef{{Name: "wd", File: "weather.es"}},
	}

	simc := new(SIMCONTL)
	buildVcfile(in, nil, simc) // ★ fs.FS は nil

	if len(simc.Vcfile) != 1 {
		t.Fatalf("len(Vcfile)=%d, want 1", len(simc.Vcfile))
	}
	v := &simc.Vcfile[0]

	if v.Name != "wd" || v.Fname != "weather.es" {
		t.Errorf("Name=%q Fname=%q", v.Name, v.Fname)
	}
	if v.Fi == nil {
		t.Fatal("Fi が nil (メモリ上のリーダが入っていない)")
	}
	if _, ok := v.Fi.(*os.File); ok {
		t.Error("Fi が *os.File になっている(ファイルを開いてしまっている)")
	}

	// ヘッダが DTO のテキストから解析されていること
	if v.Estl.Flid != "_Wdata#" {
		t.Errorf("Flid=%q", v.Estl.Flid)
	}
	if v.Estl.Tid != 'h' {
		t.Errorf("Tid=%c", v.Estl.Tid)
	}
	if v.Estl.Timeid != "MDT" || len(v.Estl.Timeid) != 3 {
		t.Errorf("Timeid=%q len(Timeid)=%d", v.Estl.Timeid, len(v.Estl.Timeid))
	}
	if v.Estl.Nunit != 2 || v.Estl.Unit[0] != "t_C" || v.Estl.Unit[1] != "x_kg/kg" {
		t.Errorf("Nunit=%d Unit=%v", v.Estl.Nunit, v.Estl.Unit[:v.Estl.Nunit])
	}
	if v.Estl.Ntime != 24 {
		t.Errorf("Ntime=%d", v.Estl.Ntime)
	}
	if v.Estl.dtm != 3600 {
		t.Errorf("dtm=%d", v.Estl.dtm)
	}

	// データ行の先頭アドレスが記録され、そこから読み直せること
	if v.Ad <= 0 {
		t.Fatalf("Ad=%d (データ行の先頭が記録されていない)", v.Ad)
	}
	if _, err := v.Fi.Seek(v.Ad, io.SeekStart); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	rest, err := io.ReadAll(v.Fi)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if want := "1 1 1.00 5.10 0.0037"; !strings.HasPrefix(strings.TrimSpace(string(rest)), want) {
		t.Errorf("Ad 以降が %q, want prefix %q", strings.TrimSpace(string(rest)), want)
	}
}

// テキスト経路と同じ形(名前で参照 → build が解決)で、
// 実体を任意の fs.FS から取れること。
func TestBuildVcfile_FromArbitraryFS(t *testing.T) {
	fsys := fstest.MapFS{
		"weather.es": &fstest.MapFile{Data: []byte(vcfEsText)},
	}

	simc := new(SIMCONTL)
	buildVcfile(&VcfileInput{
		Vcfiles: []VcfileDef{{Name: "wd", File: "weather.es"}},
	}, fsys, simc)

	if len(simc.Vcfile) != 1 || simc.Vcfile[0].Estl.Tid != 'h' {
		t.Fatalf("fs.FS からヘッダが読めていない: %+v", simc.Vcfile)
	}
	if simc.Vcfile[0].Ad <= 0 {
		t.Errorf("Ad=%d", simc.Vcfile[0].Ad)
	}
}

// 同名なら DTO 内蔵のカタログが fs.FS より優先される。
func TestBuildVcfile_DTOContentTakesPrecedenceOverFS(t *testing.T) {
	fsys := fstest.MapFS{
		"weather.es": &fstest.MapFile{Data: []byte("_FromFS# -tid d\n#\n")},
	}

	simc := new(SIMCONTL)
	buildVcfile(&VcfileInput{
		Contents: []VcfileContent{NewVcfileContent("weather.es", vcfEsText)},
		Vcfiles:  []VcfileDef{{Name: "wd", File: "weather.es"}},
	}, fsys, simc)

	if got := simc.Vcfile[0].Estl.Flid; got != "_Wdata#" {
		t.Errorf("Flid=%q, want _Wdata# (DTO 内蔵カタログが優先されるべき)", got)
	}
}

// TestBuildVcfile_MissingFileStopsWithExitError は、VCFILE のデータがどこにも
// 見つからないとき buildVcfile が C版 Vcfdata と同じ文言を出し、EXIT_VCFILE の
// *ExitError で処理を打ち切ることを検証する(以前は os.Exit していたため
// プロセス内では検証できなかった)。
func TestBuildVcfile_MissingFileStopsWithExitError(t *testing.T) {
	var stdout strings.Builder
	simc := new(SIMCONTL)
	simc.Stdout = &stdout
	var ee *ExitError
	ee = catchExitError(t, func() {
		buildVcfile(&VcfileInput{
			Vcfiles: []VcfileDef{{Name: "wd", File: "no_such_weather.es"}},
		}, fstest.MapFS{}, simc)
	})
	out := stdout.String()
	if ee == nil || ee.Code != EXIT_VCFILE {
		t.Fatalf("got %v, want ExitError code %d", ee, EXIT_VCFILE)
	}
	want := "xxx <Vcfdata> xxx no_such_weather.es\nPress Hit Return Key .......\n"
	if out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

// openVcfileData の解決順と、どこにも無いときのエラー。
func TestOpenVcfileData(t *testing.T) {
	contents := []VcfileContent{NewVcfileContent("a.es", "AAA")}
	fsys := fstest.MapFS{"b.es": &fstest.MapFile{Data: []byte("BBB")}}

	read := func(t *testing.T, rs io.ReadSeeker) string {
		t.Helper()
		b, err := io.ReadAll(rs)
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		return string(b)
	}

	t.Run("DTO 内蔵カタログから", func(t *testing.T) {
		rs, err := openVcfileData(contents, "a.es", nil)
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if got := read(t, rs); got != "AAA" {
			t.Errorf("got %q", got)
		}
	})

	t.Run("fs.FS から", func(t *testing.T) {
		rs, err := openVcfileData(contents, "b.es", fsys)
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if got := read(t, rs); got != "BBB" {
			t.Errorf("got %q", got)
		}
	})

	t.Run("どこにも無い(fs.FS あり)", func(t *testing.T) {
		if _, err := openVcfileData(contents, "c.es", fsys); err == nil {
			t.Error("エラーになるべき")
		}
	})

	t.Run("どこにも無い(fs.FS が nil)", func(t *testing.T) {
		if _, err := openVcfileData(contents, "c.es", nil); err == nil {
			t.Error("エラーになるべき")
		}
	})
}

// 気象データを VCFILE から入力する場合(Wdtype=='E')の結線。
func TestBuildVcfile_WeatherFromVcfileSetsWfname(t *testing.T) {
	simc := &SIMCONTL{Wdtype: 'E'}
	buildVcfile(&VcfileInput{
		Contents: []VcfileContent{NewVcfileContent("weather.es", vcfEsText)},
		Vcfiles:  []VcfileDef{{Name: "wd", File: "weather.es"}},
	}, nil, simc)

	if simc.Wfname != "weather.es" {
		t.Errorf("Wfname=%q, want weather.es", simc.Wfname)
	}
}

// 空の DTO では何も作られない。
func TestBuildVcfile_EmptyInput(t *testing.T) {
	simc := new(SIMCONTL)
	buildVcfile(&VcfileInput{}, nil, simc)

	if simc.Vcfile != nil {
		t.Errorf("Vcfile=%v", simc.Vcfile)
	}
}

// ------------------------------------------------------------------
// 往復の同値性
// ------------------------------------------------------------------

func TestVcfile_TextAndProgrammaticPathsAgree(t *testing.T) {
	contents := []VcfileContent{
		NewVcfileContent("weather.es", vcfEsText),
		NewVcfileContent("schedule.es", vcfEsText),
	}

	fromText := parseVcfile(vcfileSection(t, vcfileSampleText), stderrMsg())
	byHand := vcfileSampleInput()

	if diff := cmp.Diff(byHand, fromText); diff != "" {
		t.Fatalf("DTO が一致しない (-手組み +テキスト):\n%s", diff)
	}

	fromText.Contents = contents
	byHand.Contents = contents

	simcText := new(SIMCONTL)
	buildVcfile(fromText, nil, simcText)
	simcHand := new(SIMCONTL)
	buildVcfile(byHand, nil, simcHand)

	if diff := cmp.Diff(vcfileDump(simcHand), vcfileDump(simcText)); diff != "" {
		t.Errorf("構築結果が一致しない (-手組み +テキスト):\n%s", diff)
	}
}

// Vcfdata(テキスト経路)が parseVcfile → buildVcfile を通ること、
// および `-f` のパスが efl_path ではなくカレントディレクトリ起点で
// 解決されること(絶対パスならどこから実行しても同じなので、それで検証する)。
func TestVcfdata_TextPathOpensFileThroughCwdFS(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weather.es")
	if err := os.WriteFile(path, []byte(vcfEsText), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	simc := new(SIMCONTL)
	Vcfdata(vcfileSection(t, "VCFILE\n\twd -f "+path+" ;\n*\n"), simc)
	t.Cleanup(simc.eeflcloseInput)

	if len(simc.Vcfile) != 1 {
		t.Fatalf("len(Vcfile)=%d", len(simc.Vcfile))
	}
	v := &simc.Vcfile[0]
	if _, ok := v.Fi.(*os.File); ok {
		// *os.File は io.RuneScanner を実装しないため fmt.Fscanf が
		// 呼び出しごとに1バイト取りこぼす。テキスト経路でも一度
		// メモリに読み込んでから渡している(openVcfileData 参照)。
		t.Error("Fi が *os.File になっている(FD を保持し、字句解析も C版とずれる)")
	}
	if v.Estl.Tid != 'h' || v.Estl.Timeid != "MDT" || v.Estl.Ntime != 24 || v.Estl.dtm != 3600 {
		t.Errorf("ヘッダが読めていない: %+v", v.Estl)
	}
}

// テキスト経路(*os.File 由来)と DTO 内蔵カタログ(strings.Reader 由来)で
// ヘッダの解析結果が一致すること。
//
// openVcfileData がファイルを一度メモリに読むようになる前は、
// `*os.File` が io.RuneScanner を実装しないせいで fmt.Fscanf が
// 呼び出しごとに1バイトを取りこぼし、`-dtm 3600 -Ntime 24` が
// `3`/`600`/`2`/`4` に割れて2つの経路の結果が食い違っていた。
func TestVcfile_FileAndInMemorySourcesAgree(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weather.es")
	if err := os.WriteFile(path, []byte(vcfEsText), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fromFile := new(SIMCONTL)
	Vcfdata(vcfileSection(t, "VCFILE\n\twd -f "+path+" ;\n*\n"), fromFile)
	t.Cleanup(fromFile.eeflcloseInput)

	inMemory := new(SIMCONTL)
	buildVcfile(&VcfileInput{
		Contents: []VcfileContent{NewVcfileContent(path, vcfEsText)},
		Vcfiles:  []VcfileDef{{Name: "wd", File: path}},
	}, nil, inMemory)

	if diff := cmp.Diff(vcfileDump(inMemory), vcfileDump(fromFile)); diff != "" {
		t.Errorf("経路で結果が違う (-メモリ +ファイル):\n%s", diff)
	}
	if fromFile.Vcfile[0].Ad != inMemory.Vcfile[0].Ad {
		t.Errorf("Ad が違う: file=%d memory=%d",
			fromFile.Vcfile[0].Ad, inMemory.Vcfile[0].Ad)
	}
}

func TestVcfileInput_JSONRoundTrip(t *testing.T) {
	want := vcfileSampleInput()
	want.Contents = []VcfileContent{NewVcfileContent("weather.es", vcfEsText)}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var got VcfileInput
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if diff := cmp.Diff(want, &got); diff != "" {
		t.Errorf("JSON 往復で変化した (-want +got):\n%s", diff)
	}
}

// ------------------------------------------------------------------
// esondat (VCFILE の `.es` ヘッダ解析) の C版との一致
// ------------------------------------------------------------------

// C版 `ee/epsinput.c` の esondat は
// `while (fscanf(fi, "%s", s), *s != '#')` で、**先頭が `#`** の
// トークンでヘッダ部の読み取りを終える。移植時にこの終了条件が
// 落ちていたため、ヘッダを越えて項目リストやデータ行まで読み進み、
// `<esondat>` の警告を撒き散らしたうえで後続の esoint が何も読めなく
// なっていた。末尾が `#` のトークン(`_Wdata#`)は種別記号であって
// 終端ではない、という区別も同時に確認する。
func TestEsondat_StopsAtHashToken(t *testing.T) {
	var estl ESTL
	estl.Unit = make([]string, VTYPEMAX)
	r := strings.NewReader(vcfEsText)

	esondat(r, &estl, stderrMsg())

	if estl.Flid != "_Wdata#" {
		t.Errorf("Flid=%q, want _Wdata# (末尾が # のトークンは種別記号)", estl.Flid)
	}
	rest, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if got := strings.TrimSpace(string(rest)); got != "1 1 1.00 5.10 0.0037" {
		t.Errorf("`#` の直後で止まっていない。残り=%q", got)
	}
}

// `-u` は単位を Estl.Unit へ VTYPEMAX 個の枠に順に積む。
// 枠を用意せずに呼ぶと添字外参照になるため、buildVcfile は
// C版の `char *unit[VTYPEMAX]` と同じ長さで確保している。
func TestEsondat_UnitList(t *testing.T) {
	var estl ESTL
	estl.Unit = make([]string, VTYPEMAX)

	esondat(strings.NewReader("_X# -u t_C x_kg/kg q_W ; #\n"), &estl, stderrMsg())

	if estl.Nunit != 3 {
		t.Fatalf("Nunit=%d, want 3", estl.Nunit)
	}
	want := []string{"t_C", "x_kg/kg", "q_W"}
	if diff := cmp.Diff(want, estl.Unit[:estl.Nunit]); diff != "" {
		t.Errorf("Unit mismatch:\n%s", diff)
	}
}

// ------------------------------------------------------------------
// esondat / esoint / tmdata / esdatgt: C の fscanf 相当の字句読み取り
// ------------------------------------------------------------------

// vcfEsMultiLine は実在の `.es` と同じく複数行にわたるヘッダ・項目リスト・
// 時刻別データを持つ VCFILE データ(doc/2_9.md の書式)。
// 時刻とデータは行を分けても同じ行に書いてもよい(C版は空白区切りで読む)。
const vcfEsMultiLine = `-qo#
-t  Test   data ;
-tid h
-tmid MDT
-u q_W ;
-dtm 3600
-Ndata 2
#
QoSrc_Qo q f  QoSrc_lim q f
1 1  1.00
1100.0 2100.0
1 1  2.00
1200.0 2200.0
1 1  3.00 1300.0 2300.0
-999
`

// 複数行のヘッダを最後まで読み、`-t` の `%[^;]`・項目リストの
// `%[^_]_%s` を C版 fscanf と同じに解釈すること。
// (旧実装は fmt.Fscanf を使っており、改行で "unexpected newline" になって
// ヘッダの1行目で止まり、スキャンセットも未実装で項目名が読めなかった。
// その結果 vcfptr が項目を見つけられず、引用したボイラ Qo が nil になった。)
func TestEsondatEsoint_MultiLine(t *testing.T) {
	simc := new(SIMCONTL)
	buildVcfile(&VcfileInput{
		Contents: []VcfileContent{NewVcfileContent("qo.dat", vcfEsMultiLine)},
		Vcfiles:  []VcfileDef{{Name: "vf", File: "qo.dat"}},
	}, nil, simc)
	v := &simc.Vcfile[0]

	if v.Estl.Flid != "-qo#" || v.Estl.Tid != 'h' || v.Estl.Timeid != "MDT" ||
		v.Estl.dtm != 3600 || v.Estl.Ndata != 2 || v.Estl.Nunit != 1 {
		t.Fatalf("header: %+v", v.Estl)
	}
	// C: fscanf(fi, " %[^;];", s) は先頭の空白を飛ばし、`;` の手前(末尾の空白を含む)まで
	if v.Estl.Title != "Test   data " {
		t.Errorf("Title=%q", v.Estl.Title)
	}

	want := [][3]string{{"QoSrc", "Qo", "qf"}, {"QoSrc", "lim", "qf"}}
	for i, w := range want {
		tl := &v.Tlist[i]
		if tl.Name != w[0] || tl.Id != w[1] || string([]rune{tl.Vtype, tl.Ptype}) != w[2] {
			t.Errorf("Tlist[%d]: name=%q id=%q vtype=%c ptype=%c", i, tl.Name, tl.Id, tl.Vtype, tl.Ptype)
		}
	}

	if vp, err := vcfptr([]string{"vf", "QoSrc", "lim"}, simc); err != nil || vp.V != &v.Tlist[1].Fval[0] {
		t.Errorf("vcfptr: %+v %v", vp, err)
	}
}

// tmdata と esdatgt は C版の FILE* と同じく読み位置を呼び出しをまたいで
// 保つこと。旧実装は呼び出しのたびに bufio.Scanner を作り直していたため、
// Scanner が先読みした分(既定で最大 4096 バイト)が次の呼び出しから失われ、
// しかも行単位で読むので `1 1  1.00` の行を月の数値として解釈できなかった。
// データの終わり `-999` で Ad まで巻き戻すことも確かめる
// (旧実装は "-999" ではなく文字列 "INAN" と比較していた)。
func TestTmdataEsdatgt_ConsecutiveRecords(t *testing.T) {
	simc := new(SIMCONTL)
	buildVcfile(&VcfileInput{
		Contents: []VcfileContent{NewVcfileContent("qo.dat", vcfEsMultiLine)},
		Vcfiles:  []VcfileDef{{Name: "vf", File: "qo.dat"}},
	}, nil, simc)
	v := &simc.Vcfile[0]

	read := func(hour int) (int, [2]float64) {
		var tm TMDT
		TMDTinit(&tm)
		d := &DAYTM{Mon: 1, Day: 1, Time: float64(hour), Ttmm: hour * 100}
		r := tmdata(v, &tm, d, false)
		if r != 0 {
			esdatgt(v.Fi, 0, v.Estl.Ndata, v.Tlist)
		}
		return r, [2]float64{v.Tlist[0].Fval[0], v.Tlist[1].Fval[0]}
	}

	cases := []struct {
		hour int
		want [2]float64
	}{
		{1, [2]float64{1100, 2100}},
		{2, [2]float64{1200, 2200}},
		{3, [2]float64{1300, 2300}},
		// 1時はもう読み過ぎているので -999 で先頭(Ad)に戻って見つける
		{1, [2]float64{1100, 2100}},
	}
	for _, c := range cases {
		r, got := read(c.hour)
		if r != 1 || got != c.want {
			t.Errorf("hour=%d: r=%d got=%v want=%v", c.hour, r, got, c.want)
		}
	}
	if v.Ic != 1 {
		t.Errorf("Ic=%d, want 1 (巻き戻し1回)", v.Ic)
	}
}
