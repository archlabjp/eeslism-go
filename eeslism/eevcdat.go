package eeslism

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

/*
Vcfdata (境界条件・負荷仮想機器の要素機器データ入力ファイル設定)

処理は次の2つに分割されている(doc/library_api_design.md 判断1)。

	parseVcfile : VCFILE セクションのトークン列 → VcfileInput (DTO)
	buildVcfile : DTO → SIMCONTL.Vcfile (内部モデル)

DTO から直接モデルを組み立てたい場合は buildVcfile を単独で呼べばよい。
`.es` データは `VcfileInput.Contents` に文字列として置けるので、
`buildVcfile(in, nil, simc)` と書けば**ファイルシステムに一切触れずに**
VCFILE を定義できる。

`-f` に書かれたパスは efl_path ではなく**プロセスのカレントディレクトリ**を
起点に解決される(C版 `eevcdat.c` が素の `fopen` を使っているのに合わせている)。
その3行のラッパが vcfileCwd。
*/
func Vcfdata(fi *EeTokens, simcon *SIMCONTL) {
	buildVcfile(parseVcfile(fi, simcon.Ferr), vcfileCwd{}, simcon)
}

// parseVcfile は VCFILE セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、データファイルのオープン・ヘッダ解析
// (esondat/esoint)は一切行わない(buildVcfile の担当)。
func parseVcfile(fi *EeTokens, ferr *os.File) *VcfileInput {
	const errFmt = "(vcfileint)"

	N := VCFcount(fi)

	in := new(VcfileInput)
	if N > 0 {
		in.Vcfiles = make([]VcfileDef, 0, N)
	}

	for {
		// C版は fscanf("%s") なので空白・改行は読み飛ばす。
		s := vcfNextToken(fi)
		if s == "" || s == "*" {
			break
		}

		d := VcfileDef{Name: s}
		for {
			s = vcfNextToken(fi)
			if s == "" || s == ";" {
				break
			}
			switch s {
			case "-f":
				d.File = vcfNextToken(fi)
			default:
				e := fmt.Sprintf("Vcfile=%s %s %s", d.Name, errFmt, s)
				Eprint(ferr, "<Vcfdata>", e)
			}
		}

		in.Vcfiles = append(in.Vcfiles, d)
	}

	return in
}

// vcfNextToken は C版 `fscanf(fi, "%s", s)` と同じく空白(EeTokens では
// 行末に挟まる "\n" トークン)を読み飛ばして次のトークンを返す。
// 終端に達したら空文字列を返す。
func vcfNextToken(fi *EeTokens) string {
	for !fi.IsEnd() {
		if s := fi.GetToken(); s != "\n" {
			return s
		}
	}
	return ""
}

// buildVcfile は VCFILE の DTO から内部モデル `simcon.Vcfile` を構築する。
//
// テキスト経路(Vcfdata)とプログラマティック経路が共有する唯一の構築処理。
// ここで行うこと:
//
//   - データファイルの解決(in.Contents を先に探し、無ければ vcfFS から開く)
//   - `.es` ヘッダと項目リストの解析(esondat / esoint)
//   - データ行の先頭アドレス `Ad` の記録
//   - 気象データを VCFILE から入力する場合(`Wdtype == 'E'`)の結線(wdflinit)
//
// vcfFS はデータソース名をパスとして解決する読み取り専用ファイルシステム。
// テキスト経路ではカレントディレクトリ起点の vcfileCwd が渡される。
// ファイルを使わない場合は nil を渡し、`in.Contents` に中身を置けばよい。
func buildVcfile(in *VcfileInput, vcfFS fs.FS, simcon *SIMCONTL) {
	N := len(in.Vcfiles)

	simcon.Vcfile = nil
	if N > 0 {
		simcon.Vcfile = make([]VCFILE, N)
		for i := range simcon.Vcfile {
			simcon.Vcfile[i] = VCFILE{
				Name:  in.Vcfiles[i].Name,
				Fname: in.Vcfiles[i].File,
				Ad:    INAN,
				Ic:    0,
				Tlist: nil,
				Fi:    nil,
				Estl: ESTL{
					Flid:     "",
					Title:    "",
					Wdatfile: "",
					Timeid:   "",
					Wdloc:    "",
					Catnm:    nil,
					Ntimeid:  0,
					Ntime:    0,
					dtm:      0,
					Nunit:    0,
					Nrqlist:  0,
					Nvreq:    0,
					Npreq:    0,
					Npprd:    0,
					Ndata:    0,
					Rq:       nil,
					Prq:      nil,
					Vreq:     []rune{},
					Unit:     make([]string, VTYPEMAX),
				},
			}
		}
	}

	for i := 0; i < N; i++ {
		vcfile := &simcon.Vcfile[i]

		if f, err := openVcfileData(in.Contents, vcfile.Fname, vcfFS); err != nil {
			Eprint(simcon.Ferr, "<Vcfdata>", vcfile.Fname)
			os.Exit(EXIT_VCFILE)
		} else {
			vcfile.Fi = f
		}

		esondat(vcfile.Fi, &vcfile.Estl, simcon.Ferr)
		Nd := vcfile.Estl.Ndata
		if Nd > 0 {
			vcfile.Tlist = make([]TLIST, Nd)
			for j := range vcfile.Tlist {
				vcfile.Tlist[j] = TLIST{
					Cname: "",
					Name:  "",
					Id:    "",
					Unit:  "",
					Fval:  nil,
					Fstat: nil,
					Ival:  nil,
					Istat: nil,
					Cval:  nil,
					Cstat: nil,
					Fmt:   "",
					Pair:  nil,
				}
			}
		}

		esoint(vcfile.Fi, "esoint", 1, &vcfile.Estl, vcfile.Tlist, simcon.Ferr)
		vcfile.Ad, _ = vcfile.Fi.Seek(0, io.SeekCurrent)

		if simcon.Wdtype == 'E' {
			simcon.Wfname = vcfile.Fname
			wdflinit(simcon, &vcfile.Estl, vcfile.Tlist)
		}
	}
}

// vcfileCwd は「カレントディレクトリを起点に VCFILE のデータファイルを開く fs.FS」。
//
// 旧実装の `os.Open(vcfile.Fname)` をそのまま再現するため、`os.DirFS` は
// 使わない(`os.DirFS` は `fs.ValidPath` で絶対パスや `..` を弾き、
// `*PathError.Path` も書き換えてしまう)。
// プログラマティック経路では fstest.MapFS など任意の fs.FS を
// buildVcfile に渡せる。
type vcfileCwd struct{}

func (vcfileCwd) Open(name string) (fs.File, error) { return os.Open(name) }

// openVcfileData は VCFILE のデータソースを開いて io.ReadSeeker を返す。
//
// 解決順は次のとおり。
//
//  1. contents (DTO 内蔵のカタログ) の中で Name が name と一致するもの
//  2. vcfFS 上の name というパス
//
// vcfFS が nil で 1. にも無ければ「見つからない」エラーを返す。
//
// # なぜファイルを直接持たず全量をメモリに読むのか
//
// `.es` の解析(esondat / esoint)は `fmt.Fscanf` で行うが、Go の fmt は
// `io.RuneScanner` を実装しない Reader に対しては呼び出しごとに使い捨ての
// 1バイトバッファを作るため、**トークン直後の1バイトが呼び出しをまたいで
// 失われる**。`*os.File` を直接渡すとこれに当たり、`-dtm 3600 -Ntime 24` が
// `3` / `600` / `2` / `4` のように割れて C 版の `fscanf`(ungetc が効く)と
// 字句解析結果が変わってしまう。
//
// `strings.Reader` / `bytes.Reader` は `io.RuneScanner` を実装するので
// C 版と同じ切り出しになる。したがってテキスト経路でも一度メモリに
// 読み込んでから渡す。副次的に、シミュレーション中ファイルディスクリプタを
// 保持しなくなる(`tmdata` の巻き戻しも Seek で足りる)。
func openVcfileData(contents []VcfileContent, name string, vcfFS fs.FS) (io.ReadSeeker, error) {
	for i := range contents {
		if contents[i].Name == name {
			return strings.NewReader(contents[i].Text), nil
		}
	}

	if vcfFS == nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}

	data, err := fs.ReadFile(vcfFS, name)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
}

/***** VCFILEの定義数を数える ******/

func VCFcount(fi *EeTokens) int {
	var N int
	ad := fi.GetPos()

	for fi.IsEnd() == false {
		s := fi.GetToken()
		if s[0] != '*' {
			words := strings.Fields(s)
			if len(words) > 0 && words[0] == "-f" {
				N++
			}
		}
	}

	fi.RestorePos(ad)

	return N
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器の要素機器データとしての入力処理 */

func flindat(Flin *FLIN, ferr *os.File) {
	n := 0
	//Err := fmt.Sprintf(ERRFMT, "(flindat)")

	// `-V t=<温度> x=<湿度> *` のトークンを順に読む。
	// "*" を含むトークンで終了する。改行トークン("\n")に当たった場合もそこで読み取りを打ち切る
	// (旧実装は空白連結した文字列を fmt.Sscanf で読んでおり、改行で失敗して終了していた)。
	for _, s := range Flin.Cmp.tparmTokens() {
		if s == "\n" || strings.ContainsRune(s, '*') {
			break
		}

		if st := strings.IndexRune(s, '='); st != -1 {
			name, value := string(s[:st]), string(s[st+1:])
			if name == "t" {
				Flin.Namet = value
				n++
			} else if name == "x" {
				Flin.Namex = value
				n++
			}
		} else {
			Eprint(ferr, "<flindat>", string(s))
			os.Exit(EXIT_FLIN)
		}
	}

	if n == 1 {
		Flin.Awtype = 'W'
		Flin.Cmp.Idi = []ELIOType{ELIO_W}
		Flin.Cmp.Ido = []ELIOType{ELIO_W}
		Flin.Cmp.Airpathcpy = false
	} else {
		Flin.Awtype = 'A'
		Flin.Cmp.Idi = []ELIOType{ELIO_t, ELIO_x}
		Flin.Cmp.Ido = []ELIOType{ELIO_t, ELIO_x}
		Flin.Cmp.Airpathcpy = true
	}

	Flin.Cmp.Nin = n
	Flin.Cmp.Nout = n
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器の要素機器データのポインター設定 */

func Flinint(Flin []*FLIN, Simc *SIMCONTL, Compnt []*COMPNT, Wd *WDAT) {
	for _, flin := range Flin {
		// fmt.Printf("<<Flinint>>  i=%d  namet=%s\n", i, Flin[i].namet)

		// どの要素にも割り当てられない FLIN（Flinprt のコメント参照）は Namet が空。
		// C 版（パッチ適用済み）の `if (Flin->namet == NULL) continue;` に合わせて
		// envptr を呼ばない（呼ぶと "<*envptr> " 等のエラー表示が出る）。
		if flin.Namet == "" {
			continue
		}
		flin.Vart = envptr(flin.Namet, Simc, Compnt, Wd, nil)
		if flin.Awtype == 'A' {
			flin.Varx = envptr(flin.Namex, Simc, Compnt, Wd, nil)
		}
	}
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器のファイル入力データのポインター */

func vcfptr(key []string, Simc *SIMCONTL) (VPTR, error) {
	var Ndata int = 1
	var Tlist *TLIST

	for j := 0; j < len(Simc.Vcfile); j++ {
		Vcfile := &Simc.Vcfile[j]

		if key[0] == Vcfile.Name {
			Ndata = Vcfile.Estl.Ndata
			for k := 0; k < Ndata; k++ {
				Tlist = &Vcfile.Tlist[k]
				if key[1] == Tlist.Name && key[2] == Tlist.Id {
					return VPTR{
						Ptr:  Tlist.Fval,
						Type: VAL_CTYPE,
					}, nil
				}
			}
		}
	}

	return VPTR{}, errors.New("vcfptr error")
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器のデータファイル入力 */

type vcfinputStateT struct {
	Mon  int
	Day  int
	Time int
}

func Vcfinput(Simc *SIMCONTL, Daytm *DAYTM, Vcfile []VCFILE, perio rune) {
	var Tmdt TMDT
	TMDTinit(&Tmdt)

	var idend int
	for i := 0; i < len(Vcfile); i++ {
		iderr := 0
		vcfile := &Vcfile[i]

		if vcfile.Estl.Tid == 'M' && Simc.Runtime.VcfinputState.Mon != Daytm.Mon {
			idend = tmdata(vcfile, &Tmdt, Daytm, perio)
			if idend != 0 {
				if Daytm.Mon == Tmdt.Mon {
					esdatgt(vcfile.Fi, 0, vcfile.Estl.Ndata, vcfile.Tlist)
				} else {
					iderr = 1
				}
			}
		} else if vcfile.Estl.Tid == 'd' && Simc.Runtime.VcfinputState.Day != Daytm.Day {
			idend = tmdata(vcfile, &Tmdt, Daytm, perio)
			if idend != 0 {
				if Daytm.Day == Tmdt.Day {
					esdatgt(vcfile.Fi, 0, vcfile.Estl.Ndata, vcfile.Tlist)
				} else {
					iderr = 1
				}
			}
		} else if vcfile.Estl.Tid == 'h' && Simc.Runtime.VcfinputState.Time != Daytm.Ttmm {
			idend = tmdata(vcfile, &Tmdt, Daytm, perio)
			if idend != 0 {
				if Daytm.Mon == Tmdt.Mon && Daytm.Day == Tmdt.Day && Daytm.Ttmm == Tmdt.Time {
					esdatgt(vcfile.Fi, 0, vcfile.Estl.Ndata, vcfile.Tlist)
				} else {
					iderr = 1
				}
			}
		}
		if idend == 0 {
			E := fmt.Sprintf("Vcfinput file-end: %s\n", vcfile.Fname)
			Eprint(Simc.Ferr, "<Vcfinput>", E)
		}

		if iderr != 0 {
			E := fmt.Sprintf("Vcfinput xxx file=%s prog_MM/DD/TM=%d/%d/%d file_MM/DD/TM=%d/%d/%d\n",
				vcfile.Fname, Daytm.Mon, Daytm.Day, Daytm.Ttmm, Tmdt.Mon, Tmdt.Day, Tmdt.Time)
			Eprint(Simc.Ferr, "<Vcfinput>", E)
		}
	}

	Simc.Runtime.VcfinputState.Mon, Simc.Runtime.VcfinputState.Day, Simc.Runtime.VcfinputState.Time = Daytm.Mon, Daytm.Day, Daytm.Ttmm
}

/********************************************************************/

// Vart が nil の FLIN は出力しない。SYSCMP で組み込み要素と同名の FLI
// （例: `_OA -type FLI ...`）を定義すると、Compdata が FLIN を確保したあとで
// その要素を組み込み要素に吸収するため、どの要素にも割り当てられない FLIN
// （Name/Namet が空、Vart が nil）が残る。C 版 Flinprt はこれを
// `*F->vart` で NULL 参照して落ちる（C 版の未定義動作。*log 指定時のみ到達）ので、
// C 版の正しい出力というものは無い。Go 版ではその行だけを出さずに続行する。
func Flinprt(Simc *SIMCONTL, Fl []*FLIN) {
	if Simc.Debug {
		for i, f := range Fl {
			if f.Vart == nil {
				continue
			}
			fmt.Printf("<< Flinprt >> Flin i=%d  %s %s = %.2g\n", i, f.Name, f.Namet, *f.Vart)
		}
	}
	for i, f := range Fl {
		if f.Vart == nil {
			continue
		}
		if Simc.Ferr != nil {
			fmt.Fprintf(Simc.Ferr, "<< Flinprt >> Flin i=%d  %s %s = %.2g\n", i, f.Name, f.Namet, *f.Vart)
		}
	}
	if Simc.Ferr != nil {
		fmt.Fprintf(Simc.Ferr, "\n\n")
	}
}
