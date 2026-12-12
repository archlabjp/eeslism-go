package eeslism

/*
fileio.go: ファイル入出力の差し替え口(Go 独自。C版に対応するファイルは無い)。

C版はすべての入出力を fopen で直接行う。Go 版はライブラリとして呼べるよう、
入力・カタログ(気象データを含む)・出力の3系統を実行ごとに差し替えられるようにしている
(doc/library_api_design.md「ファイル I/O 抽象化」)。

  - 入力(InFile と、入力から名前で参照されるファイル): EntryOptions.InputFS / Input
  - カタログ(efl_path 以下: 気象データ・supw.efl・dayweek.efl・wbmlist.efl・
    reflist.efl・pumpfanlst.efl): EntryOptions.CatalogFS
  - 出力(.es・.log・.gchi・前処理の中間ファイル .ewk): EntryOptions.Output

どれも指定しなければ従来どおり OS のファイルシステムをパスで直接使う(CLI と同じ)。
実行ごとの状態は SIMCONTL.files(*runFiles)に置き、パッケージ変数は使わない。
*/

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"sync"
)

/*
OutputFS は出力ファイルの作成先(Go 独自の型)。

Create は name の出力ファイルを新しく作り(既にあれば空にし)、書き込み先を返す。
name は入力ファイル名(または GDAT の out=)から決まる名前で、
EntryOptions.InputFS / Input を使う実行ではスラッシュ区切りの相対名
(例 "case_rm.es"、"sub/case.log")、パス指定の実行では OS のパスになる。

計算は返された書き込み先を必ず Close する(正常終了・*ExitError・*PanicError の
いずれでも、EntryWithOptions が返る前に閉じる)。Create がエラーを返したときの扱いは
C版で fopen が失敗したときと同じ(多くは致命的エラー)。
*/
type OutputFS interface {
	Create(name string) (io.WriteCloser, error)
}

// DirOutput はディレクトリに出力ファイルを書く OutputFS(Go 独自の型)。
// 名前 name のファイルを filepath.Join(dir, name) に作る。
// サブディレクトリは作らない(C版・CLI と同じく、無ければ Create が失敗する)。
//
//	err := eeslism.EntryWithOptions("case.txt", ".", eeslism.EntryOptions{
//		InputFS:   os.DirFS("cases"),
//		CatalogFS: os.DirFS("Base"),
//		Output:    eeslism.DirOutput("out"),
//	})
type DirOutput string

// Create は dir の下に name のファイルを作る。
func (d DirOutput) Create(name string) (io.WriteCloser, error) {
	return os.Create(filepath.Join(string(d), filepath.FromSlash(name)))
}

/*
MemOutput は出力ファイルをメモリに貯める OutputFS(Go 独自の型)。

ディスクに一切書かずに計算したいとき(サーバ・テスト・ファジング)に使う。
結果は Files / File / Names で取り出す。ゼロ値(または NewMemOutput の値)をそのまま使え、
複数の goroutine から同時に使ってよい(1回の実行に1つずつ渡すのが基本)。

ファイルは Create の時点で(空で)登録され、書き込むたびに中身が増える。
そのため計算が途中で止まった(*ExitError / *PanicError)ときに残るファイルの集合と
中身は、CLI がディスクに残すもの(.ewk・途中までの .log・.gchi 等。.es は書かれない)と同じになる。
同じ名前を2回 Create すると、ディスクと同じく後のもので置き換わる。

名前は path.Clean(filepath.ToSlash(name)) で正規化して持つ(例 "./a_rm.es" → "a_rm.es")。
*/
type MemOutput struct {
	mu    sync.Mutex
	files map[string]*memFile
}

// NewMemOutput は空の MemOutput を返す。
func NewMemOutput() *MemOutput { return &MemOutput{} }

// memOutputKey は MemOutput が名前を持つときの正規化。
func memOutputKey(name string) string {
	return path.Clean(filepath.ToSlash(name))
}

// Create は name のファイルを空で登録し、その書き込み先を返す。
func (m *MemOutput) Create(name string) (io.WriteCloser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.files == nil {
		m.files = make(map[string]*memFile)
	}
	f := &memFile{m: m}
	m.files[memOutputKey(name)] = f
	return f, nil
}

// Files は全出力ファイルの名前と中身の写しを返す。
func (m *MemOutput) Files() map[string][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string][]byte, len(m.files))
	for k, f := range m.files {
		out[k] = bytes.Clone(f.buf.Bytes())
		if out[k] == nil {
			out[k] = []byte{}
		}
	}
	return out
}

// File は name の出力ファイルの中身の写しを返す。無ければ ok が false。
func (m *MemOutput) File(name string) (data []byte, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[memOutputKey(name)]
	if !ok {
		return nil, false
	}
	data = bytes.Clone(f.buf.Bytes())
	if data == nil {
		data = []byte{}
	}
	return data, true
}

// Names は出力ファイルの名前を昇順で返す。
func (m *MemOutput) Names() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	names := make([]string, 0, len(m.files))
	for k := range m.files {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// memFile は MemOutput の1ファイル分の書き込み先。
type memFile struct {
	m      *MemOutput
	buf    bytes.Buffer
	closed bool
}

func (f *memFile) Write(p []byte) (int, error) {
	f.m.mu.Lock()
	defer f.m.mu.Unlock()
	if f.closed {
		return 0, os.ErrClosed
	}
	return f.buf.Write(p)
}

func (f *memFile) Close() error {
	f.m.mu.Lock()
	defer f.m.mu.Unlock()
	if f.closed {
		return os.ErrClosed
	}
	f.closed = true
	return nil
}

// osOutput は名前を OS のパスとしてそのまま os.Create する OutputFS
// (パス指定の Entry / CLI の出力先。従来の直接の os.Create と同じ)。
type osOutput struct{}

func (osOutput) Create(name string) (io.WriteCloser, error) { return os.Create(name) }

// osDirFS は「ディレクトリ dir を起点に名前を OS のパスとして開く fs.FS」
// (パス指定の Entry のカタログ = efl_path)。
//
// 従来の `if filepath.IsAbs(name) { name } else { filepath.Join(dir, name) }` を
// そのまま再現するため、os.DirFS と違い fs.ValidPath で弾かない
// (気象データ・wbmlist に絶対パスや ".." を書いた入力の挙動を変えないため)。
type osDirFS string

func (d osDirFS) Open(name string) (fs.File, error) {
	if filepath.IsAbs(name) {
		return os.Open(name)
	}
	return os.Open(filepath.Join(string(d), name))
}

// subdirFS は fsys のディレクトリ dir を起点に名前を解決する fs.FS
// (InputFS 指定時の PCM 物性値テーブル。pcmTableDir のスラッシュ区切り版)。
// path.Join で連結するので、pcmTableDir(filepath.Join)と同じく名前の先頭の "/" は
// dir の下を指し、".." は fsys のルートを越えられない(fsys が fs.ValidPath で弾く)。
type subdirFS struct {
	fsys fs.FS
	dir  string
}

func (s subdirFS) Open(name string) (fs.File, error) {
	return s.fsys.Open(path.Join(s.dir, name))
}

/*
runFiles は1回の実行(Entry)の入出力先(Go 独自の型)。SIMCONTL.files に置く。

nil は「すべて OS のファイルシステムをパスで直接使う」(従来・CLI と同じ)を表し、
メソッドはすべて nil レシーバで呼べる(NewSIMCONTL で作った SIMCONTL を使う単体テスト向け)。

runFiles 自体も OutputFS で、Create で開いた書き込み先を覚えておき、closeAll で
閉じ残しをすべて閉じる(致命的エラー・panic で計算が途中で止まっても FD を漏らさない)。
*/
type runFiles struct {
	// slash は入力側の名前をスラッシュ区切りの fs.FS の名前として扱うとき true
	// (EntryOptions.InputFS / Input 指定時)。false なら OS のパス。
	slash   bool
	input   fs.FS     // slash 時の入力 FS(CLI のカレントディレクトリに当たる)。nil 可
	inputR  io.Reader // EntryOptions.Input(入力ファイルの中身)。nil なら input / OS から開く
	catalog fs.FS     // EntryOptions.CatalogFS(efl_path で Sub 済み)。nil なら OS の efl_path
	out     OutputFS  // EntryOptions.Output。nil なら OS(osOutput)
	work    bool      // 前処理の中間ファイル(.ewk)を out に書くか(out が nil なら常に OS に書く)

	opened []*outFile // Create で開いた書き込み先(closeAll が閉じる)
}

// errOutputRequired は入力を fs.FS / io.Reader で渡したのに出力先が無いときのエラー。
var errOutputRequired = errors.New("eeslism: EntryOptions.InputFS または Input を指定したときは Output も指定してください(ディスクの作業ディレクトリに書かないため)")

// newRunFiles は EntryOptions から実行の入出力先を作る。
// すべて未指定なら OS をパスで直接使う runFiles(従来・CLI と同じ)を返す
// (nil ではなく値を返し、Create で開いたものを closeAll で閉じられるようにする)。
func newRunFiles(efl_path string, opts EntryOptions) (*runFiles, error) {
	f := &runFiles{
		input:  opts.InputFS,
		inputR: opts.Input,
		out:    opts.Output,
		work:   opts.WriteWorkFiles,
	}
	if opts.InputFS != nil || opts.Input != nil {
		f.slash = true
		if opts.Output == nil {
			return nil, errOutputRequired
		}
	}
	if opts.CatalogFS != nil {
		f.catalog = opts.CatalogFS
		if efl_path != "" && efl_path != "." {
			sub, err := fs.Sub(opts.CatalogFS, efl_path)
			if err != nil {
				return nil, err
			}
			f.catalog = sub
		}
	}
	return f, nil
}

// openInput は入力ファイル name を開く(Eesprera)。
func (f *runFiles) openInput(name string) (io.ReadCloser, error) {
	switch {
	case f == nil || !f.slash:
		return os.Open(name)
	case f.inputR != nil:
		return io.NopCloser(f.inputR), nil
	case f.input != nil:
		return f.input.Open(name)
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// catalogFS は efl_path(カタログ・気象データの置き場)を指す fs.FS を返す。
func (f *runFiles) catalogFS(efl_path string) fs.FS {
	if f != nil && f.catalog != nil {
		return f.catalog
	}
	return osDirFS(efl_path)
}

// pcmTableFS は PCM の物性値テーブルを読む fs.FS を返す(入力ファイルのあるディレクトリが起点)。
// Ipath は入力ファイル名から拡張子を除いたもの。
func (f *runFiles) pcmTableFS(Ipath string) fs.FS {
	if f == nil || !f.slash {
		return pcmTableDir(filepath.Dir(Ipath))
	}
	if f.input == nil {
		return nil
	}
	return subdirFS{fsys: f.input, dir: path.Dir(Ipath)}
}

// vcfileFS は VCFILE のデータファイルを読む fs.FS を返す(カレントディレクトリが起点)。
func (f *runFiles) vcfileFS() fs.FS {
	if f == nil || !f.slash {
		return vcfileCwd{}
	}
	if f.input == nil {
		return nil
	}
	return f.input
}

// openReadSeeker は fsys の name を io.ReadSeeker として開く(気象データ)。
// 実体が io.Seeker を実装しない場合は全量をメモリに読み込む。
func openReadSeeker(fsys fs.FS, name string) (io.ReadSeeker, error) {
	fp, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	if rs, ok := fp.(io.ReadSeeker); ok {
		return rs, nil
	}
	defer fp.Close()
	data, err := io.ReadAll(fp)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
}

// Create は出力ファイル name を作る(runFiles は OutputFS)。開いた書き込み先は
// closeAll が閉じ残しを閉じる。
func (f *runFiles) Create(name string) (io.WriteCloser, error) {
	var out OutputFS = osOutput{}
	if f != nil && f.out != nil {
		out = f.out
	}
	w, err := out.Create(name)
	if err != nil {
		return nil, err
	}
	of := &outFile{w: w}
	if f != nil {
		f.opened = append(f.opened, of)
	}
	return of, nil
}

// writeWork は前処理の中間ファイル(.ewk)を書く。C版の後段は .ewk を読み直すが、
// Go 版は内容を文字列で受け渡すので互換のために書くだけのもの。
// 出力先を指定した実行(EntryOptions.Output)では WriteWorkFiles のときだけ書く。
// 作れなかったときは従来どおりメッセージを出して続行する。
func (f *runFiles) writeWork(name string, content string, stdout io.Writer) {
	if f != nil && f.out != nil && !f.work {
		return
	}
	w, err := f.Create(name)
	if err != nil {
		fmt.Fprintln(stdout, "Error creating file: ", err)
		return
	}
	io.WriteString(w, content)
	w.Close()
}

// closeAll は Create で開いた書き込み先の閉じ残しをすべて閉じる(EntryWithOptions の defer)。
func (f *runFiles) closeAll() {
	if f == nil {
		return
	}
	for _, of := range f.opened {
		of.Close()
	}
	f.opened = nil
}

// outFile は runFiles.Create が返す書き込み先。Close を1回だけ下に伝える
// (関数内の defer Close と closeAll の二重クローズを避ける)。
type outFile struct {
	w      io.WriteCloser
	closed bool
}

func (o *outFile) Write(p []byte) (int, error) { return o.w.Write(p) }

func (o *outFile) Close() error {
	if o.closed {
		return nil
	}
	o.closed = true
	return o.w.Close()
}
