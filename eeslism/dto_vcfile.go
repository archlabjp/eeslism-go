/*
dto_vcfile.go (VCFILE セクションの DTO)

VCFILE セクション(境界条件・負荷仮想機器のデータファイル指定)の入力を、
テキスト形式に依存しない Go の値として表現します。

	VCFILE
	    wd  -f weather.es ;
	    sch -f schedule.es ;
	*

対応する内部モデルは `SIMCONTL.Vcfile []VCFILE`(+`Nvcfile`)。
変換は buildVcfile (eevcdat.go) が行う。

# データファイルの与え方(ファイル依存の切り離し)

`-f` に書くのは**ファイル名**で、その中身は `.es` 形式(3.3節のヘッダ +
項目リスト + 時刻ごとのデータ行)です。DTO はこれを「データソース名」として
持ち、実体の解決は buildVcfile が行います(PCM の物性値テーブルと同じ規範)。

実体は 2 通りの渡し方ができます。

  - `VcfileInput.Contents`(DTO 内蔵のカタログ) …… `.es` の中身を Go の
    文字列として直接与える。**ファイルシステムに一切触れない**。
  - `buildVcfile` の引数 `vcfFS fs.FS` …… 名前をパスとして解決して開く。
    テキスト経路ではカレントディレクトリを指す fs.FS が渡される。

同名なら `VcfileInput.Contents` が優先されます。`vcfFS` に nil を渡せば
ファイルシステムを一切使わずに VCFILE を構築できます
(`buildVcfile(in, nil, simc)`)。

`VCFILE.Fi` は `io.ReadSeeker` で、内蔵カタログなら `strings.Reader`、
`vcfFS` 経由なら `bytes.Reader` が入ります。どちらもメモリ上のリーダなので
シミュレーション中の巻き戻し(`tmdata` の `Seek`)もそのまま動き、
ファイルディスクリプタを保持しません。

ファイル経由でも `*os.File` を直接持たないのは、Go の `fmt` が
`io.RuneScanner` を実装しない Reader に対して呼び出しごとに1バイトを
取りこぼし、C 版の `fscanf` と字句解析結果が変わってしまうためです
(詳細は openVcfileData の doc コメント)。

# パス解決の起点はカレントディレクトリ(既知の差異)

気象データやカタログ(`wbmlist.efl` など)は `efl_path`(既定 `./Base`)を
起点に解決されますが、**VCFILE のパスだけはプロセスのカレントディレクトリ
相対**です。C 版 `eevcdat.c` が `fopen(Vcfile->fname, "r")` と素で開いて
いるためで、Go 版もそれに合わせてあります(バグではなく仕様の再現)。
`vcfileCwd` がその 3 行のラッパです。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// VcfileInput は VCFILE セクション全体の入力を表す DTO。
//
// 内部モデルは `SIMCONTL.Vcfile` と `SIMCONTL.Nvcfile`。
type VcfileInput struct {
	// Contents は DTO に内蔵するデータファイルのカタログ。省略可
	// (通常のテキスト経路では空で、中身はファイルから読まれる)。
	//
	// `VcfileDef.File` と `VcfileContent.Name` を突き合わせて解決される。
	// buildVcfile の引数 `vcfFS` より**優先**される。
	Contents []VcfileContent `json:"contents,omitempty"`

	// Vcfiles はデータファイルの定義。記述順がそのまま
	// `Simc.Vcfile` の順序になる。
	//
	// 内部フィールド: Simc.Vcfile / Simc.Nvcfile
	Vcfiles []VcfileDef `json:"vcfiles,omitempty"`
}

// VcfileContent は `.es` データファイル1つ分の中身を表す DTO。
//
// テキスト経路では `-f <filename>` が指すファイルの内容に対応する。
type VcfileContent struct {
	// Name はデータソース名。`VcfileDef.File` と突き合わせるキー
	// (テキスト経路ではファイル名)。
	//
	// 内部フィールド: VCFILE.Fname
	Name string `json:"name"`

	// Text は `.es` 形式のデータ全体(ヘッダ + 項目リスト + データ行)。
	//
	// 内部フィールド: VCFILE.Fi (strings.Reader として与えられる)
	Text string `json:"text"`
}

// VcfileDef は VCFILE の1論理行、すなわちデータファイル1つの定義を表す DTO。
//
// 内部モデル VCFILE に対応する。ESTL / TLIST(ヘッダと項目リストの解析結果)や
// 読み出し位置 `Ad` は**派生量**なので DTO には持たない。
type VcfileDef struct {
	// Name は参照名。SYSPTH / CONTL などが
	// `<Name>_<項目名>_<id>` の形で参照するときのキーになる。
	//
	// 内部フィールド: VCFILE.Name
	Name string `json:"name"`

	// File は `-f <filename>` データソース名。
	// `VcfileInput.Contents` に同名があればそちらが使われ、
	// 無ければ `vcfFS` 上のパスとして開かれる(カレントディレクトリ起点)。
	//
	// 内部フィールド: VCFILE.Fname
	File string `json:"file,omitempty"`
}

// ------------------------------------------------------------------
// 手で DTO を組み立てるためのヘルパ
// ------------------------------------------------------------------

// NewVcfileContent は `.es` 形式のテキストからデータファイルの DTO を作る。
//
// ファイルを介さずに VCFILE を定義するために使う。
//
//	in := &VcfileInput{
//	    Contents: []VcfileContent{NewVcfileContent("wd.es", esText)},
//	    Vcfiles:  []VcfileDef{{Name: "wd", File: "wd.es"}},
//	}
//	buildVcfile(in, nil, simc)   // ファイルシステムに触れない
func NewVcfileContent(name, text string) VcfileContent {
	return VcfileContent{Name: name, Text: text}
}
