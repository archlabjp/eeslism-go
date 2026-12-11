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
// VCFILE は**比較テストで一度も実行されない**(tests/comparison/testdata と
// samples/ の全入力に VCFILE セクションが存在しない)。したがってこの
// セクションの安全網はこのファイルだけである。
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

// vcfEsText は `.es` 形式のデータ(3.3節)のヘッダ部と1行分のデータ。
//
// 現状の esondat が読める範囲に合わせて**ヘッダを1行に収めてある**。
// 移植上の既知の欠落が2つあり、実在の `.es` はまだ読めない。
//
//   - Go の `fmt.Fscanf` は改行を空白として扱わない(「newlines in the input
//     must match newlines in the format」)。C版の `fscanf` は改行も空白なので、
//     複数行にわたるヘッダは現状の esondat では1行目で止まる。
//   - Go の `fmt` はスキャンセット `%[^;]` / `%[^_]` を実装していない。
//     このため `-t`(標題)・`-wdloc`(地名)と esoint の項目リスト
//     (`<name>_<id> <vtype> <ptype>`)が読めない。
//
// どちらも epsinform 側(`epsinput.go`)の課題で、VCFILE の DTO 化とは独立。
// ここではその手前まで、すなわち「データの出どころがファイルでなくても
// 同じように解析される」ことを確かめる。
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
	got := parseVcfile(vcfileSection(t, vcfileSampleText), os.Stderr)

	if diff := cmp.Diff(vcfileSampleInput(), got); diff != "" {
		t.Errorf("parseVcfile mismatch (-want +got):\n%s", diff)
	}
}

// C版 eevcdat.c のキーは `-f` ただ1つ(strcmp の完全一致)。
// それ以外のトークンは警告を出して読み飛ばす。
func TestParseVcfile_UnknownKeyIsSkipped(t *testing.T) {
	got := parseVcfile(vcfileSection(t, `VCFILE
	wd -x foo -f weather.es ;
*
`), os.Stderr)

	want := &VcfileInput{Vcfiles: []VcfileDef{{Name: "wd", File: "weather.es"}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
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
`), os.Stderr)

	if diff := cmp.Diff(vcfileSampleInput(), got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// `-f` を書かないエントリも C版は受け付ける(fname が NULL のまま進む)。
func TestParseVcfile_EntryWithoutFile(t *testing.T) {
	got := parseVcfile(vcfileSection(t, "VCFILE\n\twd ;\n*\n"), os.Stderr)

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
	if got := parseVcfile(section, os.Stderr); len(got.Vcfiles) != 2 {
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

// openVcfileData の解決順と、どこにも無いときのエラー。
// (buildVcfile 側は見つからないと os.Exit するので、ここで単体検証する。)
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

	fromText := parseVcfile(vcfileSection(t, vcfileSampleText), os.Stderr)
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

	esondat(r, &estl, os.Stderr)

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

	esondat(strings.NewReader("_X# -u t_C x_kg/kg q_W ; #\n"), &estl, os.Stderr)

	if estl.Nunit != 3 {
		t.Fatalf("Nunit=%d, want 3", estl.Nunit)
	}
	want := []string{"t_C", "x_kg/kg", "q_W"}
	if diff := cmp.Diff(want, estl.Unit[:estl.Nunit]); diff != "" {
		t.Errorf("Unit mismatch:\n%s", diff)
	}
}
