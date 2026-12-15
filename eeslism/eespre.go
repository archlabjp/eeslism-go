package eeslism

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"golang.org/x/exp/slices"
)

/*        注釈文の除去             */

// Eesprera removes comments from the input file.
// files は入力の読み出し元と .ewk の書き出し先(EntryOptions.InputFS / Input / Output)。
// nil なら OS のファイルシステム(file は OS のパス)。
func Eesprera(file string, files *runFiles, ferr msgOut) string {
	bdata0, _ := eesprera(file, files, ferr)
	return bdata0
}

// eesprera は Eesprera の本体で、出力の行 → 元の入力の行の対応表も返す(Go 独自)。
// 対応表 m は出力(コメント除去済みテキスト)の k 行目が元の入力の m[k-1] 行目から来たことを表す
// (Eesprera はコメント・空行だけの行を落とすので行番号がずれる)。
func eesprera(file string, files *runFiles, ferr msgOut) (string, []int) {
	// 設定ファイルを開く
	fi, err := files.openInput(file)
	if err != nil {
		// C版 eesprera と同じ文言・終了コード(この時点では SIMCONTL.Ferr は未オープン)
		Eprint(ferr, "<eesprera>", file)
		Preexit(ferr.stdout())
		eeslismExit(EXIT_INPUT)
	}
	defer fi.Close()

	// 注釈文の除去語の設定ファイルを作成
	RET := strings.TrimSuffix(file, filepath.Ext(file))
	fb := new(strings.Builder)

	scanner := bufio.NewScanner(fi)
	var lineMap []int // 出力の行 → 元の行
	lineNo := 0

	// 各行を処理
	for scanner.Scan() {
		lineNo++
		processedLine := processLine(scanner.Text())
		if processedLine != "" {
			lineMap = append(lineMap, lineNo)
			_, err := fb.WriteString(processedLine + "\n")
			if err != nil {
				panic(err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
	// var s string
	// var c byte
	// for scanner.Scan() {
	// 	s = scanner.Text()

	// 	if s == "!" {
	// 		//改行するまで読み進める
	// 		for _, err := fmt.Fscanf(fi, "%c", &c); err == nil && c != '\n'; _, err = fmt.Fscanf(fi, "%c", &c) {
	// 		}
	// 	} else {
	// 		if s == "　" {
	// 			//全角スペースは半角に置き換える
	// 			fmt.Fprint(fb, "  \n")
	// 		} else if s != "" {
	// 			cfprintf(fb, " %s ", strings.TrimSpace(s))
	// 		}

	// 		if s == ";" || strings.HasSuffix(s, ";") {
	// 			fmt.Fprintln(fb)
	// 		} else if s == "#" || strings.HasSuffix(s, "#") {
	// 			fmt.Fprintln(fb)
	// 		} else if s == "*" || strings.HasSuffix(s, "*") {
	// 			fmt.Fprintln(fb)
	// 		} else if s == "*debug" {
	// 			DEBUG = true
	// 		} else {
	// 			fmt.Fprintln(fb)
	// 		}
	// 	}
	// }

	// fmt.Fprintln(fb, " ")

	//互換性のために出力
	files.writeWork(strings.Join([]string{RET, "bdata0.ewk"}, ""), fb.String(), ferr.stdout())

	return fb.String(), lineMap
}

func processLine(line string) string {
	// "!"以降を削除 (!=は演算子なのでコメントとして扱わない)
	for i := 0; i < len(line); i++ {
		if line[i] == '!' {
			// `!=`は演算子なのでスキップ
			if i+1 < len(line) && line[i+1] == '=' {
				i++ // `=`もスキップ
				continue
			}
			return line[:i]
		}
	}
	return line
}

/* ---------------------------------------------------------- */

/*              スケジュ－ルデ－タファイルの作成    */

// Eespre creates a schedule data file.
// 入力:
//   bdata0: コメント除去済みの入力テキスト
// 出力:
//   (1) %s または %sn から始まる論理行を除いた入力テキスト -> bdata.ewk
//   (2) %sから始まる論理行のみを収録したテキスト -> schtba.ewk
//   (3) %snから始まる論理行のみを収録したテキスト -> schenma.ewk
//   (4) WEEKデータセット -> week.ewk
func Eespre(Simc *SIMCONTL, bdata0 string, Ipath string, key *int) (string, string, string, string) {
	bdata, schtba, schnma, week, _ := eespre(Simc, bdata0, nil, Ipath, key)
	return bdata, schtba, schnma, week
}

// inputSrc は Eespre が作ったテキストのトークンと元の入力の行の対応(Go 独自)。
// parseInputDocument が DTO の各要素の元の行(Building の Validate の位置)を記録するのに使う。
//
// Eespre は論理行の連結・`%s`/`%sn` 行の切り出し・WEEK の分離・セクション名や `*` の改行を
// 行うが、トークンの並びそのものは変えない(改行の位置だけが変わる)。そこで行単位ではなく
// 「各テキストの改行以外のトークンの元の行」をトークンの並びで持つ。
type inputSrc struct {
	bdata   []int // bdata(Eespre の出力 bdata.ewk 相当)の改行以外のトークンの元の行
	schtba  []int // schtba(`%s` 行)の同上
	schnma  []int // schnma(`%sn` 行)の同上
	week    int   // WEEK の行(無ければ 0)
	wbmlist int   // `wbmlist=` の行(無ければ 0)

	// wbmlistAt は各 `wbmlist=` の位置(その前にある bdata の改行以外のトークンの数)。
	// parseInputDocument が、データセットの外に書かれているかを調べるのに使う。
	wbmlistAt []int
}

// eespre は Eespre の本体で、トークンと元の入力の行の対応(inputSrc)も返す(Go 独自)。
// lineMap は Eesprera の出力の行 → 元の入力の行(eesprera が返すもの)。nil なら行番号は不明
// (inputSrc の行は全部 0)。出力のテキストは lineMap によらず Eespre と同じ。
func eespre(Simc *SIMCONTL, bdata0 string, lineMap []int, Ipath string, key *int) (string, string, string, string, *inputSrc) {
	fi := strings.NewReader(bdata0) //bdata0.ewk 相当
	src := new(inputSrc)

	// 題目(C版 Simc->title)。C版は eespre が "TITLE  %s ;" として bdata.ewk に書き、
	// Eeinput が `%[^;];` で空白込みのまま読む。Go の bdata はトークン化で空白が
	// 失われるので、ここで C版と同じ文字列を作って Simc.Title に設定する。
	// .es 等の題目行(-t)と Eeinput の "=== TITLE" 直後の表示はこれを使う。
	Simc.Title = cTitleText(bdata0)

	syspth := 0
	syscmp := 0

	Syscheck(fi, &syspth, &syscmp)

	fb := new(strings.Builder)  //bdata.ewk 相当
	fs := new(strings.Builder)  //schtba.ewk 相当 => %s を拾う
	fsn := new(strings.Builder) //schenma.ewk 相当 => %sn を拾う
	fw := new(strings.Builder)  //week.ewk 相当

	var st int

	var section_marker = []string{"TITLE", "GDAT", "RUN", "PRINT", "SCHTB", "EXSRF", "PCM",
		"WALL", "WINDOW", "SUNBRK", "ROOM", "RESI", "APPL", "VENT", "SYSCMP", "SYSPTH", "CONTL"}

	// %s, %sn を先に分離しておく。
	// 理由: 微妙な位置にある場合にうまく分離できない。
	tokens := NewEeTokens(bdata0)
	tokens.mapLines(lineMap)
	if tokens.badSemicolon != "" {
		// `;` がトークンの途中にある(`a;b`)。C版は文字単位に読むので区切りが崩れたまま
		// 続行するが、Go 版のトークン分割では扱えないので入力エラーとする。
		inputErrorExit(Simc.msg(), "<eespre>", tokens.badSemicolon, 1)
	}
	sb := new(strings.Builder)
	var sbLines []int // sb の改行以外のトークンの元の行
	for !tokens.IsEnd() {

		line := tokens.GetLogicalLine()
		if len(line) == 0 {
			sb.WriteString("\n")
			continue
		}
		lines := tokens.lastLineTokens() // line の各トークンの元の行

		// セクションマーカーは必ず改行
		if slices.Contains(section_marker, line[0]) {
			sb.WriteString(line[0])
			sb.WriteString("\n")
			sbLines = append(sbLines, lines[0])
			line = line[1:]
			lines = lines[1:]
			if len(line) == 0 {
				continue
			}
		}

		// C版 eespre は入力をトークン単位で読み、`%s` / `%sn` のトークンがどこにあっても
		// そこから `;` までをスケジュールの行として切り出す(eespre.c の
		// `strcmp(s, "%s") == 0` / `strcmp(s, "%sn") == 0`)。セクション名の一覧は持たない。
		// Go 版は論理行(前の `;` / 行頭 `*` の次から)単位に読むので、`SCHNM` `EQPCAT`
		// のように section_marker に無いセクション名の直後の最初の `%s` / `%sn` 行は
		// 論理行の先頭にならない。そこで、論理行の途中に `%s` / `%sn` があれば、その前の
		// トークンを本体(bdata)に回し、`%s` / `%sn` から後をスケジュールの行として扱う。
		if k := slices.IndexFunc(line, func(s string) bool { return s == "%s" || s == "%sn" }); k > 0 {
			for _, item := range line[:k] {
				cfprintf(sb, "%s ", item)
			}
			sb.WriteString("\n")
			sbLines = append(sbLines, lines[:k]...)
			line = line[k:]
			lines = lines[k:]
		}

		if (line[0] == "%s" || line[0] == "%sn") && line[len(line)-1] != ";" {
			// `%s` / `%sn` の行が `;` で終わらない(行頭 `*` や入力の終端で切れた)。
			// C版は `fscanf(" %[^;];")` で次の `;` までセクション終端の `*` ごと読み込み、
			// 後段がハング・セグメンテーション違反になる。Go 版は入力エラー(終了コード 1)。
			inputErrorExit(Simc.msg(), "<eespre>", fmt.Sprintf("%s: %s の行が ; で終わっていません(行の最後に ; を書いてください)", strings.Join(line, " "), line[0]), 1)
		}
		if line[0] == "%s" {
			for _, item := range line[1:] {
				cfprintf(fs, "%s ", item)
			}
			fs.WriteString("\n")
			src.schtba = append(src.schtba, lines[1:]...)
		} else if line[0] == "%sn" {
			for _, item := range line[1:] {
				cfprintf(fsn, "%s ", item)
			}
			fsn.WriteString("\n")
			src.schnma = append(src.schnma, lines[1:]...)
		} else if line[len(line)-1] == "*" {
			for _, item := range line {
				cfprintf(sb, "%s ", item)
			}
			sb.WriteString("\n")
			sbLines = append(sbLines, lines...)
		} else {
			for _, item := range line {
				cfprintf(sb, "%s ", item)
			}
			sb.WriteString("\n")
			sbLines = append(sbLines, lines...)
		}
	}

	// (C版 eespre は前処理済みの入力を標準出力にエコーしない)

	// トークン分割
	tokens = newEeTokensSrc(sb.String(), sbLines)
	for !tokens.IsEnd() {

		pos := tokens.GetPos()
		s := tokens.GetToken()
		if s == "\n" {
			continue
		}

		// 壁体の材料定義リストを指定(論理行の先頭の `wbmlist=<ファイル名> ;`)。
		// C版は `wbmlist=` の次の語を `;` とみなして読み捨てる(`;` が無いと次の語を失う)。
		// Go 版は `wbmlist=<ファイル名>` の次が `;` でなければ入力エラー。データセットの中に
		// 書かれたものは parseInputDocument が入力エラーにする(wbmlistAt)。
		if strings.HasPrefix(s, "wbmlist=") {
			if st = strings.IndexRune(s, ';'); st != -1 {
				s = s[:st+1]
			} else {
				p := tokens.GetPos()
				next := tokens.GetToken()
				for next == "\n" {
					next = tokens.GetToken()
				}
				if next != ";" || len(s) == len("wbmlist=") {
					inputErrorExit(Simc.msg(), "<eespre>", fmt.Sprintf("%s: 壁体材料リストは wbmlist=<ファイル名> ; と書いてください", s), 1)
				}
				tokens.RestorePos(p) // `;` は従来どおり本体に残す
			}

			Simc.Fbmlist = s[8:]
			src.wbmlist = tokens.prevLine()
			src.wbmlistAt = append(src.wbmlistAt, len(src.bdata))
		} else if s == "WEEK" {
			*key = 1
			src.week = tokens.prevLine()
			line := tokens.GetLogicalLine()
			for _, item := range line {
				cfprintf(fw, "%s ", item)
			}
			fw.WriteByte(';')
		} else if s == "*" {
			// 単独のセクション終端記号
			fb.WriteString("*\n")
			src.bdata = append(src.bdata, tokens.prevLine())
		} else {
			//fb.WriteString(s)
			tokens.RestorePos(pos)
			line := tokens.GetLogicalLine()
			src.bdata = append(src.bdata, tokens.lastLineTokens()...)

			// 論理行の途中の `wbmlist=`(`WALL wbmlist=... ;` のように同じ論理行に続けた
			// もの、`;` を忘れて前の文に続いたもの)。C版は語ごとに拾うが、Go 版はここでは
			// 拾えず壁体名などとして読んでしまうので、入力エラーとする。
			for _, item := range line {
				if strings.HasPrefix(item, "wbmlist=") {
					inputErrorExit(Simc.msg(), "<eespre>", fmt.Sprintf("%s: wbmlist= は WALL などのデータセットの中や文の途中には書けません。データセットの外(WALL の前など)に独立した文 wbmlist=<ファイル名> ; として書いてください", item), 1)
				}
			}

			// `*` で終わる場合は空セクションを挿入
			// SYSCMPでは `_OA101	-type FLI	-V t=Ta x=xa * ;`のように*で終端することがある
			if line[len(line)-1] == "*" {
				fb.WriteString(strings.Join(line[:len(line)-1], " "))
				fb.WriteString("\n*\n")
			} else {
				fb.WriteString(strings.Join(line, " "))
				fb.WriteString("\n")
			}
		}
	}

	fmt.Fprintln(fb, "")
	//fb.Seek(0, 1)

	//fmt.Fprintln(fb, " *")
	fmt.Fprintln(fw, "")
	fmt.Fprintln(fs, "*")
	fmt.Fprintln(fsn, "*")
	src.schtba = append(src.schtba, 0) // 末尾の `*`
	src.schnma = append(src.schnma, 0)

	// ファイルに保存する(互換性のため。EntryOptions.Output 指定時は WriteWorkFiles のときだけ)
	Simc.files.writeWork(strings.Join([]string{Ipath, "bdata.ewk"}, ""), fb.String(), Simc.stdout())

	// SCHTBデータセット
	Simc.files.writeWork(strings.Join([]string{Ipath, "schtba.ewk"}, ""), fs.String(), Simc.stdout())

	// SCHNMAデータセット
	Simc.files.writeWork(strings.Join([]string{Ipath, "schnma.ewk"}, ""), fsn.String(), Simc.stdout())

	// WEEKデータセット
	Simc.files.writeWork(strings.Join([]string{Ipath, "week.ewk"}, ""), fw.String(), Simc.stdout())

	return fb.String(), fs.String(), fsn.String(), fw.String(), src
}

// cTitleText は、C版で TITLE データセットの題目が eesprera → eespre → Eeinput を
// 経て Simc->title になったときの文字列(C版 Eeinput が "=== TITLE" の直後に
// `printf("%s\n", Simc->title)` で表示するもの)を、コメント除去済みの入力 bdata0
// から再現する。該当する TITLE が無ければ空文字列を返す。
//
// C版の各段の処理:
//   - eesprera: 空白類で区切ったトークンを " %s " の書式で bdata0.ewk に書く
//     (全角空白1文字だけのトークンは "  ")。`;` `#` `*` で終わるトークンの後は改行。
//   - eespre: "TITLE" の後を `fscanf(fi, " %[^;];", s)`(先頭の空白類を飛ばして
//     `;` の手前まで)で読み、"TITLE  %s ;\n" として bdata.ewk に書く。
//   - Eeinput: "TITLE" を読んだ後 `fscanf(fi, "%[^;];", Simc->title)` で読む。
//
// 結果として題目は "  " + (eespre が読んだ文字列) + " " になる。例えば
// "TITLE Test Case ;" は "  Test  Case   " になる。
func cTitleText(bdata0 string) string {
	// C の isspace に相当する区切り(全角空白はトークンの一部として扱う)
	fields := strings.FieldsFunc(bdata0, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\v' || r == '\f' || r == '\r'
	})

	i := slices.Index(fields, "TITLE")
	if i < 0 {
		return ""
	}

	// eesprera が bdata0.ewk に書く形を `;` を含むトークンまで組み立てる
	var b strings.Builder
	for _, f := range fields[i+1:] {
		if f == "　" {
			b.WriteString("  ")
		} else {
			b.WriteString(" " + f + " ")
		}
		if strings.HasSuffix(f, ";") || strings.HasSuffix(f, "#") || strings.HasSuffix(f, "*") {
			b.WriteString("\n")
		}
		if strings.ContainsRune(f, ';') {
			break
		}
	}

	// eespre の " %[^;];": 先頭の空白類を飛ばし、`;` の手前まで
	s := strings.TrimLeft(b.String(), " \t\n\v\f\r")
	if st := strings.IndexRune(s, ';'); st != -1 {
		s = s[:st]
	}

	return "  " + s + " "
}

/******************************************************************/

func Syscheck(fi io.ReadSeeker, syspth *int, syscmp *int) {
	var s string
	for _, err := fmt.Fscanf(fi, "%s", &s); err == nil; _, err = fmt.Fscanf(fi, "%s", &s) {
		if s == "SYSPTH" {
			*syspth = 1
		} else if s == "SYSCMP" {
			*syscmp = 1
		}
	}
	fi.Seek(0, 0)
}
