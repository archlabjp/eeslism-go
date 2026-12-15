package eeslism

import (
	"bufio"
	"fmt"
	"io/fs"
	"strings"
)

/*
EeTokens (Energy Simulation Tokens)

この構造体は、入力ファイルから読み込まれたテキストデータを、
シミュレーションモデルが解析しやすいようにトークン（単語や記号）のリストとして保持します。
また、トークンリスト内での現在の読み込み位置を管理します。

建築環境工学的な観点:
  - **入力データの解析**: 建物のエネルギーシミュレーションでは、
    建物形状、材料特性、設備機器、スケジュール、気象データなど、
    様々な形式の入力データを解析する必要があります。
    この構造体は、入力ファイルを効率的に読み込み、
    意味のある単位（トークン）に分割するための基盤を提供します。
  - **柔軟なデータ処理**: トークンベースの処理により、
    入力ファイルのフォーマットが多少異なっていても、
    柔軟に対応できる可能性があります。
    例えば、空白やコメントの扱いを統一することで、
    入力データの記述の自由度を高めることができます。
  - **エラー検出の補助**: トークン化の過程で、
    不正なフォーマットや予期しない文字が検出された場合、
    エラーを報告し、入力データの修正を促すことができます。

この構造体は、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
type EeTokens struct {
	tokens []string
	pos    int

	// lines は tokens と並行に、各トークンが元の入力テキストの何行目(1始まり)から来たかを持つ
	// (0 は不明。nil なら全部不明)。NewEeTokens は渡された文字列の行番号を入れ、
	// Eespre の行対応(setSrcLines・mapLines)で元の入力の行番号に直す。
	// Building の Validate の位置(ValidationError.Pos)のためだけに使う。
	lines []int
	// rec は parseXxx が DTO の要素の元の行を記録する表(nil なら記録しない)。GetSection で
	// 切り出したトークン列も同じ表を共有する。
	rec posTable
	// lastStart, lastEnd は直前の GetLogicalLine が読んだトークンの範囲 [lastStart, lastEnd)。
	lastStart, lastEnd int

	// badSemicolon は `;` がトークンの途中にある最初のトークン(NewEeTokens が検出)。
	// 空なら問題なし。入力エラーとしての報告は Eespre が行う。
	badSemicolon string
}

/*
Len (Get Length of Tokens)

このメソッドは、`EeTokens`構造体が保持するトークンの総数を返します。

建築環境工学的な観点:
  - **データ処理の制御**: 入力データの処理ループにおいて、
    このメソッドは、処理すべきトークンが残っているかどうかを判断するために用いられます。
    これにより、入力ファイルの最後までデータを読み込むことを保証し、
    データの欠落を防ぎます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための基本的な役割を果たします。
*/
func (t *EeTokens) Len() int {
	return len(t.tokens)
}

/*
GetPos (Get Current Position of Tokens)

このメソッドは、`EeTokens`構造体内の現在の読み込み位置（トークンリストのインデックス）を返します。

建築環境工学的な観点:
  - **データ処理の制御**: 入力データの処理において、
    特定のセクションを繰り返し読み込んだり、
    エラー発生時に読み込み位置を復元したりするために、
    現在の読み込み位置を保存する必要があります。
    このメソッドは、そのための情報を提供します。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための基本的な役割を果たします。
*/
func (t *EeTokens) GetPos() int {
	return t.pos
}

/*
RestorePos (Restore Position of Tokens)

このメソッドは、`EeTokens`構造体内の読み込み位置を、
指定された位置（`pos`）に復元します。

建築環境工学的な観点:
  - **データ処理の柔軟性**: 入力データの処理において、
    特定のセクションを複数回読み込んだり、
    エラー発生時に読み込み位置を復元して再試行したりするために、
    このメソッドが用いられます。
    これにより、入力ファイルの解析ロジックの柔軟性が向上します。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための基本的な役割を果たします。
*/
func (t *EeTokens) RestorePos(pos int) {
	t.pos = pos
}

/*
Reset (Reset Position of Tokens to Start)

このメソッドは、`EeTokens`構造体内の読み込み位置を、
トークンリストの先頭（インデックス0）にリセットします。

建築環境工学的な観点:
  - **データ処理の再開**: 入力ファイルの全体を複数回読み込む必要がある場合や、
    特定の処理が完了した後に最初から読み込みを再開する場合に用いられます。
    例えば、入力ファイルの構文解析とデータ抽出を別々のパスで行う場合などに有用です。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための基本的な役割を果たします。
*/
func (t *EeTokens) Reset() {
	t.pos = 0
}

/*
NewEeTokens (Create EeTokens Object from String)

この関数は、入力ファイルの内容を文字列として受け取り、
それを解析してトークン（単語や記号）のリストに変換し、
`EeTokens`構造体として返します。
この過程で、コメントの除去や空白の整形が行われます。

建築環境工学的な観点:
  - **入力データの前処理**: 建物のエネルギーシミュレーションでは、
    入力ファイルが様々な形式で記述される可能性があります。
    この関数は、入力ファイルからコメント行や不要な空白を除去し、
    シミュレーションモデルが解析しやすい統一されたトークンリストを生成します。
  - **構文解析の準備**: 生成されたトークンリストは、
    その後の構文解析（入力データの意味を解釈する処理）の基礎となります。
    正確なトークン化は、入力データの誤りを早期に検出し、
    シミュレーションの信頼性を確保するために重要です。
  - **柔軟なコメント形式**: `// コメントの除去` の部分で示されているように、
    `!`で始まるコメントを認識し、除去します。
    これにより、入力ファイルの記述者が自由にコメントを記述でき、
    入力ファイルの可読性を高めることができます。

この関数は、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func NewEeTokens(s string) *EeTokens {
	reader := strings.NewReader(s)
	scanner := bufio.NewScanner(reader)
	tokens := make([]string, 0)
	lines := make([]int, 0)
	badSemicolon := ""
	lineNo := 0
	for scanner.Scan() {
		//行単位の処理
		line := scanner.Text()
		lineNo++

		// コメントの除去 (!=は演算子なのでコメントとして扱わない)
		commentIdx := -1
		for i := 0; i < len(line); i++ {
			if line[i] == '!' {
				// `!=`は演算子なのでスキップ
				if i+1 < len(line) && line[i+1] == '=' {
					i++ // `=`もスキップ
					continue
				}
				commentIdx = i
				break
			}
		}
		if commentIdx != -1 {
			line = line[:commentIdx]
		}

		// 空文字の除去
		line = strings.TrimSpace(line)

		for _, s := range strings.Fields(line) {
			if strings.HasSuffix(s, ";") {
				s = s[:len(s)-1]
				if s != "" {
					tokens = append(tokens, s)
					lines = append(lines, lineNo)
				}
				tokens = append(tokens, ";")
				lines = append(lines, lineNo)
			} else if strings.ContainsRune(s, ';') {
				// `a;b` のように `;` がトークンの途中にある。Go 版のトークン分割では
				// 扱えないので記録しておき、Eespre が入力エラーとして報告する。
				if badSemicolon == "" {
					badSemicolon = s
				}
				tokens = append(tokens, s)
				lines = append(lines, lineNo)
			} else {
				tokens = append(tokens, s)
				lines = append(lines, lineNo)
			}
		}

		//改行
		tokens = append(tokens, "\n")
		lines = append(lines, lineNo)
	}
	return &EeTokens{tokens: tokens, lines: lines, pos: 0, badSemicolon: badSemicolon}
}

/*
GetLine (Get Tokens for a Single Line)

このメソッドは、`EeTokens`構造体内の現在の読み込み位置から、
次の改行文字（`
`）までのトークンをリストとして返します。

建築環境工学的な観点:
  - **行単位のデータ処理**: 入力ファイルが論理的な行で構成されている場合、
    このメソッドは行単位でデータを読み取るために用いられます。
    これにより、各行が独立した情報を持つような入力ファイルの解析を容易にします。
  - **構文解析の補助**: 各行のトークンリストは、
    その後の構文解析（入力データの意味を解釈する処理）の基礎となります。
    例えば、特定のキーワードが行の先頭にあるかどうかを判断する際に用いられます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func (t *EeTokens) GetLine() []string {
	var line []string

	// find `\n`
	var found bool = false
	for i := t.pos; i < len(t.tokens); i++ {
		if t.tokens[i] == "\n" {
			line = t.tokens[t.pos:i]
			t.pos = i + 1
			found = true
			break
		}
	}
	// not found
	if found == false {
		t.pos = len(t.tokens)
		line = t.tokens[t.pos:]
	}

	return line
}

/*
GetLogicalLine (Get Tokens for a Logical Line)

このメソッドは、`EeTokens`構造体内の現在の読み込み位置から、
次のセミコロン（`;`）またはアスタリスク（`*`）までのトークンをリストとして返します。
これにより、論理的なデータブロックを読み込むことができます。

建築環境工学的な観点:
  - **論理的なデータブロックの処理**: 入力ファイルがセミコロンやアスタリスクで区切られた
    論理的なデータブロックで構成されている場合、
    このメソッドはデータブロック単位でデータを読み込むために用いられます。
    これにより、各データブロックが独立した情報を持つような入力ファイルの解析を容易にします。
  - **構文解析の補助**: 各論理行のトークンリストは、
    その後の構文解析（入力データの意味を解釈する処理）の基礎となります。
    例えば、特定のキーワードが論理行の先頭にあるかどうかを判断する際に用いられます。
  - **柔軟な区切り文字**: セミコロンとアスタリスクの両方を区切り文字として認識することで、
    入力ファイルの記述の柔軟性を高めます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func (t *EeTokens) GetLogicalLine() []string {
	var logiline []string
	var filtered []string

	t.lastStart = t.pos
	defer func() { t.lastEnd = t.pos }()

	if t.pos >= len(t.tokens) {
		// 入力の終端(壊れた入力で `*` や `;` が足りないとき)。空の論理行を返す。
		return nil
	}
	if t.pos > 0 && t.tokens[t.pos] == "*" && t.tokens[t.pos-1] == "\n" {
		logiline = t.tokens[t.pos : t.pos+1]
		t.pos++
		return logiline
	}

	// find `;`
	var found bool = false
	for i := t.pos; i < len(t.tokens); i++ {
		if t.tokens[i] == ";" {
			logiline = t.tokens[t.pos : i+1] // `;` is included
			t.pos = i + 1
			found = true
			break
		} else if i > 0 && t.tokens[i-1] == "\n" && t.tokens[i] == "*" {
			logiline = t.tokens[t.pos : i+1] // `\n*` is included
			t.pos = i + 1                    // `\n` will be skipped
			found = true
			break
		}
	}

	// not found
	if found == false {
		logiline = t.tokens[t.pos:]
		t.pos = len(t.tokens)
	}

	// filter `\n` token and return it
	for _, s := range logiline {
		if s != "\n" {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

/*
SkipToEndOfLine (Skip to End of Line)

このメソッドは、`EeTokens`構造体内の読み込み位置を、
現在の行の終わり（改行文字またはセミコロン）までスキップします。

建築環境工学的な観点:
  - **不要なデータのスキップ**: 入力ファイルには、
    シミュレーションモデルにとって不要な情報や、
    既に処理済みの情報が含まれている場合があります。
    このメソッドは、そのような不要なデータを効率的にスキップし、
    必要なデータのみを読み込むことで、
    入力処理の効率化を図ります。
  - **構文解析の補助**: 特定のデータブロックの処理が完了した後、
    次のデータブロックの開始位置まで読み込み位置を移動させる際に用いられます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func (t *EeTokens) SkipToEndOfLine() {
	for t.pos < len(t.tokens) && (t.tokens[t.pos] == "\n" || t.tokens[t.pos] == ";") {
		t.pos++
	}
	// もし、`;` が連続している場合は、最後の`;`までスキップする
	if t.pos < len(t.tokens) && t.tokens[t.pos] == ";" {
		t.pos++
	}
	// もし、改行が連続している場合は、最後の改行までスキップする
	if t.pos < len(t.tokens) && t.tokens[t.pos] == "\n" {
		t.pos++
	}
}

/*
GetSection (Get Tokens for a Section)

このメソッドは、`EeTokens`構造体内の現在の読み込み位置から、
次のアスタリスク（`*`）で始まる行までのトークンを新しい`EeTokens`構造体として返します。
これにより、入力ファイル内のセクション（GDAT, EXSRFなど）を読み込むことができます。

建築環境工学的な観点:
  - **セクション単位のデータ処理**: 建物のエネルギーシミュレーションの入力ファイルは、
    通常、GDAT（一般データ）、EXSRF（外部日射面）、WALL（壁体）など、
    論理的なセクションに分かれています。
    このメソッドは、これらのセクションを個別に読み込み、
    それぞれのセクションに対応する処理を行うために用いられます。
  - **モジュール化された入力処理**: 各セクションの処理を独立した関数で行うことで、
    入力処理のコードをモジュール化し、
    可読性や保守性を向上させることができます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func (t *EeTokens) GetSection() *EeTokens {
	t.SkipToEndOfLine()

	// find `*` at start of some line
	for i := t.pos; i < len(t.tokens); i++ {
		if i > 0 && t.tokens[i-1] == "\n" && t.tokens[i] == "*" {
			section := &EeTokens{tokens: t.tokens[t.pos : i+1], lines: t.linesIn(t.pos, i+1), rec: t.rec, pos: 0}
			t.pos = i + 1
			return section
		}
	}
	// not found
	section := &EeTokens{tokens: t.tokens[t.pos:], lines: t.linesIn(t.pos, len(t.tokens)), rec: t.rec, pos: 0}
	t.pos = len(t.tokens)
	return section
}

/*
IsEnd (Check if End of Tokens)

このメソッドは、`EeTokens`構造体内の読み込み位置が、
トークンリストの終端に達しているかどうかを判断します。

建築環境工学的な観点:
  - **データ処理の終了条件**: 入力データの処理ループにおいて、
    このメソッドは、処理すべきトークンが残っていないかどうかを判断するために用いられます。
    これにより、入力ファイルの最後までデータを読み込むことを保証し、
    無限ループを防ぎます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための基本的な役割を果たします。
*/
func (t *EeTokens) IsEnd() bool {
	return t.pos >= len(t.tokens)
}

/*
PeekToken (Peek Next Token)

このメソッドは、`EeTokens`構造体内の次のトークンを、
読み込み位置を進めることなく（消費することなく）返します。

建築環境工学的な観点:
  - **先読みによる構文解析**: 入力データの構文解析において、
    次にどのようなトークンが来るかを事前に知ることで、
    適切な処理分岐を行うことができます。
    例えば、特定のキーワードが続く場合にのみ、
    その後のデータを読み込むといったロジックを実装する際に用いられます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func (t *EeTokens) PeekToken() string {
	if t.pos < len(t.tokens) {
		return t.tokens[t.pos]
	}
	return ""
}

/*
GetToken (Get Next Token)

このメソッドは、`EeTokens`構造体内の次のトークンを返し、
読み込み位置を一つ進めます。

建築環境工学的な観点:
  - **トークン単位のデータ読み込み**: 入力ファイルの解析において、
    このメソッドは最も基本的なデータ読み込み操作を提供します。
    これにより、入力ファイルをトークン単位で順次処理し、
    シミュレーションモデルに必要な情報を抽出できます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func (t *EeTokens) GetToken() string {
	if t.pos < len(t.tokens) {
		t.pos++
		return t.tokens[t.pos-1]
	}
	return ""
}

// getTokenOrExit は GetToken と同じだが、入力の終端に達していたら(区切りの `;` `*` `)` 等を
// 待つループが終端まで読み進んだとき)入力エラーとして打ち切る(Go 独自の補助関数)。
// C版は fscanf が EOF を返しても直前のトークンを読み続けて無限ループ・範囲外アクセスになる。
func (t *EeTokens) getTokenOrExit(ferr msgOut, key, s string) string {
	if t.IsEnd() {
		inputErrorExit(ferr, key, s, 1)
	}
	return t.GetToken()
}

/*
GetFloat (Get Next Token as Float64)

このメソッドは、`EeTokens`構造体内の次のトークンを浮動小数点数（`float64`）として解析し、
読み込み位置を一つ進めます。

建築環境工学的な観点:
  - **数値データの抽出**: 建物のエネルギーシミュレーションでは、
    温度、熱量、寸法など、多くの数値データが入力されます。
    このメソッドは、入力ファイルからこれらの数値データを効率的に抽出するために用いられます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
//
// 数値として読めないトークン(区切りの `;` や行末で値が足りない場合を含む)は入力エラーとして
// 打ち切る。key は C版の関数名(`<HISASHI>` など)、what はどの指定の値か(`SBLK HISASI 名前 -DW` など)。
// C版の sscanf("%lf") は読み損ねを検査せず 0 のまま続行し、トークンも消費していた。
func (t *EeTokens) GetFloat(ferr msgOut, key, what string) float64 {
	s := t.GetToken()
	f, err := readFloat(s)
	if err != nil {
		inputErrorExit(ferr, key, numberTokenError(what, s), 1)
	}
	return f
}

// numberTokenError は GetFloat / GetInt が数値を読めなかったときのメッセージ(Go 独自の補助関数)。
func numberTokenError(what, s string) string {
	if s == "" || s == "\n" || s == ";" || s == "*" {
		return fmt.Sprintf("%s の値が足りません", what)
	}
	return fmt.Sprintf("%s の値 %s が数値として読めません", what, s)
}

/*
GetInt (Get Next Token as Integer)

このメソッドは、`EeTokens`構造体内の次のトークンを整数（`int`）として解析し、
読み込み位置を一つ進めます。

建築環境工学的な観点:
  - **数値データの抽出**: 建物のエネルギーシミュレーションでは、
    層の数、機器の数、日付など、多くの整数データが入力されます。
    このメソッドは、入力ファイルからこれらの整数データを効率的に抽出するために用いられます。

このメソッドは、建物のエネルギーシミュレーションにおいて、
入力データの正確な解析と、シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
//
// 整数として読めないトークンは GetFloat と同じく入力エラーとして打ち切る。
func (t *EeTokens) GetInt(ferr msgOut, key, what string) int {
	s := t.GetToken()
	var i int
	var rest string
	if n, _ := fmt.Sscanf(s, "%d%s", &i, &rest); n != 1 {
		inputErrorExit(ferr, key, numberTokenError(what, s), 1)
	}
	return i
}

// ---------------------------------------------------------------------------
// 元の入力テキストの行番号(Building の Validate の位置。Go 独自)
// ---------------------------------------------------------------------------

// lineAt は i 番目のトークンの元の行番号(不明なら 0)。
func (t *EeTokens) lineAt(i int) int {
	if i < 0 || i >= len(t.lines) || len(t.lines) != len(t.tokens) {
		return 0
	}
	return t.lines[i]
}

// linesIn は [from, to) のトークンの行番号(GetSection が切り出すトークン列用)。
func (t *EeTokens) linesIn(from, to int) []int {
	if len(t.lines) != len(t.tokens) {
		return nil
	}
	return t.lines[from:to]
}

// prevLine は直前に GetToken で読んだトークンの元の行番号。
func (t *EeTokens) prevLine() int {
	return t.lineAt(t.pos - 1)
}

// prevSrcLine は prevLine と同じだが、直前のトークンが改行(行番号を持たない)なら、その前の
// 改行以外のトークンの行(改行はその行の終わり)。
func (t *EeTokens) prevSrcLine() int {
	if len(t.lines) != len(t.tokens) {
		return 0
	}
	for i := t.pos - 1; i >= 0 && i < len(t.tokens); i-- {
		if t.tokens[i] != "\n" {
			return t.lines[i]
		}
	}
	return 0
}

// lastLineTokens は直前の GetLogicalLine が返したトークン(改行を除く)それぞれの元の行番号
// (GetLogicalLine の戻り値と同じ並び)。
func (t *EeTokens) lastLineTokens() []int {
	var out []int
	for i := t.lastStart; i < t.lastEnd && i < len(t.tokens); i++ {
		if t.tokens[i] != "\n" {
			out = append(out, t.lineAt(i))
		}
	}
	return out
}

// lastLine は直前の GetLogicalLine が返した論理行の先頭トークンの元の行番号。
func (t *EeTokens) lastLine() int {
	for i := t.lastStart; i < t.lastEnd && i < len(t.tokens); i++ {
		if t.tokens[i] != "\n" {
			return t.lineAt(i)
		}
	}
	return 0
}

// mapLines は NewEeTokens が入れた「渡された文字列の行番号」を、m(文字列の k 行目 → 元の行、
// m[k-1])で元の入力の行番号に直す。m が nil なら全部不明にする。
func (t *EeTokens) mapLines(m []int) {
	if m == nil {
		t.lines = nil
		return
	}
	for i, l := range t.lines {
		if l >= 1 && l <= len(m) {
			t.lines[i] = m[l-1]
		} else {
			t.lines[i] = 0
		}
	}
}

// setSrcLines は改行以外のトークンに順に src の行番号を割り当てる(改行は 0)。
// Eespre が組み立てたテキストは元のトークンの並びを保つ(改行の位置だけが変わる)ので、
// トークン単位で対応づける。数が合わなければ全部不明にする。
func (t *EeTokens) setSrcLines(src []int) {
	n := 0
	for _, tok := range t.tokens {
		if tok != "\n" {
			n++
		}
	}
	if src == nil || n != len(src) {
		t.lines = nil
		return
	}
	lines := make([]int, len(t.tokens))
	k := 0
	for i, tok := range t.tokens {
		if tok != "\n" {
			lines[i] = src[k]
			k++
		}
	}
	t.lines = lines
}

// markLine は DTO の要素 key(並びが確定した後のポインタ)の元の行を記録する。
func (t *EeTokens) markLine(key any, line int) {
	if t.rec != nil && line > 0 {
		t.rec[key] = line
	}
}

// markLines は s の各要素(&s[i])に lines[i] の行を記録する。parseXxx が要素を append し
// 終えて並びが確定してから呼ぶ(append の途中では要素のアドレスが変わる)。
func markLines[T any](t *EeTokens, s []T, lines []int) {
	if t.rec == nil {
		return
	}
	for i := range s {
		if i < len(lines) {
			t.markLine(&s[i], lines[i])
		}
	}
}

// newEeTokensSrc は NewEeTokens に、改行以外のトークンの元の行番号 src を付けたもの
// (src が nil なら行番号は不明)。
func newEeTokensSrc(s string, src []int) *EeTokens {
	t := NewEeTokens(s)
	t.setSrcLines(src)
	return t
}

/*
Model は Eeinput が入力データから構築する建物・設備モデルの実体をまとめたもの。

C 版では e79.c の main() のローカル変数群(Exsf, Rmvls, Eqsys, Compnt, Mpath, Contl,
Schdl, Wd, BDP, obs ...)がモデルの実体を担い、Eeinput(eeinput_s.c)へ約30個の
ポインタ引数で渡して埋めさせている。Go 版はこれを1つの構造体に束ねる(Go 独自の型で、
C 版に対応する構造体は無い)。

SIMCONTL(Simc)との切り分け:
  - Model : 建物・設備・制御・スケジュール・日影幾何の「モデル」。
  - Simc  : 計算期間・出力指定などの実行条件(GDAT = RunOptions 由来)と、
    実行中に変化する状態(Simc.Runtime, Simc.Daytm)。

例外として気象データ Wd は実行中に毎時刻書き換わる状態だが、モデルの要素
(制御条件・経路・機器)が &Wd.T のように Wd のフィールドのアドレスを保持して
結線されているため、それらと同じ寿命を持つ Model に置く。

Model はフィールドのアドレス(&M.Exsf, &M.Wd)がモデル内部から参照されるので、
必ずポインタ(*Model)で扱い、値としてコピーしてはならない。
*/
type Model struct {
	// --- 建物 ---
	Exsf  EXSFS  // 外表面(EXSRF)
	Rmvls *RMVLS // 室・壁体・窓・日よけ・PCM(WALL/WINDOW/SUNBRK/PCM/ROOM/VENT/RESI/APPL)
	Schdl *SCHDL // スケジュール(SCHTB/SCHNM と各セクションの設定値スケジュール)

	// --- 設備 ---
	Eqcat  *EQCAT    // 機器カタログ(EQPCAT)
	Eqsys  *EQSYS    // 機器インスタンスの種類別リスト(SYSCMP)
	Compnt []*COMPNT // システム要素(SYSCMP)
	Elout  []*ELOUT  // システム要素の出口(Elmalloc)
	Elin   []*ELIN   // システム要素の入口(Elmalloc)
	Mpath  []*MPATH  // システム経路(SYSPTH)
	Plist  []*PLIST  // 末端経路(SYSPTH)
	Pelm   []*PELM   // 経路要素(SYSPTH)

	// --- 制御 ---
	Contl []*CONTL // 制御(CONTL)
	Ctlif []*CTLIF // 制御条件
	Ctlst []*CTLST // 制御対象

	// --- 気象(境界条件) ---
	Wd WDAT // 気象データ。モデルの要素が &Wd.T 等を参照する(上記コメント参照)

	// --- 日影・幾何(higuchi) ---
	BDP    []*BBDP   // 対象建物(COORDNT)
	Obs    []*OBS    // 障害物(OBS)
	Tree   []*TREE   // 樹木(TREE)
	Poly   []*POLYGN // 多角形障害物(POLYGON)
	Shadtb []*SHADTB // LP 面の日射遮蔽率スケジュール(SHDSCHTB)
	Monten int       // モンテカルロ法の際の射出数(DIVID)
	DE     float64   // 壁面の分割による微小四角形の辺の長さ [mm](DIVID)
	Gpn    int       // 地面の代表点の数(入力では変えられない。C版と同じ既定値)
}

// newModel は Model を C 版 e79.c の main() の初期値で確保する。
func newModel() *Model {
	return &Model{
		Rmvls:  NewRMVLS(),
		Schdl:  new(SCHDL),
		Eqcat:  NewEQCAT(),
		Eqsys:  NewEQSYS(),
		Monten: 1000,
		DE:     100.0,
		Gpn:    50,
	}
}

/*
Eeinput (Energy Simulation Input Data Processing)

この関数は、建物のエネルギーシミュレーションに必要な全ての入力データを読み込み、
解析し、シミュレーションモデルを構築します。
これには、気象データ、スケジュール、建物形状、材料特性、設備機器、制御ロジックなどが含まれます。

建築環境工学的な観点:
  - **シミュレーションモデルの構築**: この関数は、
    建物のエネルギーシミュレーションモデルを構築するための中心的な役割を果たします。
    様々な入力ファイルからデータを読み込み、
    それぞれのデータが対応する構造体（`Simc`, `Exsf`, `Rmvls`, `Eqcat`, `Eqsys`など）に格納されます。
  - **データ処理のフロー**:
  - **曜日設定、スケジュール表の読み込み**: `Dayweek`, `Schtable`, `Schname`, `Schdata`関数を呼び出し、
    建物の運用スケジュールに関するデータを読み込みます。
  - **一般データ（GDAT）の読み込み**: `Gdata`関数を呼び出し、
    シミュレーションの基本設定（計算期間、時間間隔、出力設定など）を読み込みます。
  - **外部日射面（EXSRF）の読み込み**: `Exsfdata`関数を呼び出し、
    建物の周囲の外部日射面に関するデータを読み込みます。
  - **日よけ（SUNBRK）の読み込み**: `Snbkdata`関数を呼び出し、
    庇、バルコニー、袖壁などの日よけに関するデータを読み込みます。
  - **PCM（相変化材料）の読み込み**: `PCMdata`関数を呼び出し、
    PCMの特性に関するデータを読み込みます。
  - **壁体（WALL）と窓（WINDOW）の読み込み**: `Walldata`, `Windowdata`関数を呼び出し、
    建物の外皮に関するデータを読み込みます。
  - **室（ROOM）の読み込み**: `Roomdata`関数を呼び出し、
    室の幾何学的情報、内部発熱、換気などに関するデータを読み込みます。
  - **換気（RAICH, VENT）の読み込み**: `Ventdata`関数を呼び出し、
    室の外気導入量や室間相互換気量に関するデータを読み込みます。
  - **内部発熱（APPL）の読み込み**: `Appldata`関数を呼び出し、
    人体、照明、機器などからの内部発熱に関するデータを読み込みます。
  - **設備機器カタログ（EQPCAT）の読み込み**: `Eqcadata`関数を呼び出し、
    冷温水コイル、ボイラー、ポンプなどの設備機器のカタログデータを読み込みます。
  - **システムコンポーネント（SYSCMP）の読み込み**: `Compodata`関数を呼び出し、
    システムを構成する各コンポーネントの接続関係を定義します。
  - **システムパス（SYSPTH）の読み込み**: `Pathdata`関数を呼び出し、
    熱媒の流れる経路を定義します。
  - **制御（CONTL）の読み込み**: `Contrldata`関数を呼び出し、
    空調システムなどの制御ロジックを定義します。
  - **外部障害物（COORDNT, OBS, TREE, POLYGON）の読み込み**: `bdpdata`, `obsdata`, `treedata`, `polydata`関数を呼び出し、
    建物周囲の障害物に関するデータを読み込みます。
  - **エラーハンドリング**: 各データ読み込みステップでエラーチェックを行い、
    入力データの不備を早期に発見し、シミュレーションの信頼性を確保します。

Go 版は C 版と異なり、全セクションのパース(parseInputDocument: テキスト → InputDocument)を
先に済ませ、lift した Building(liftInputDocument)から実行条件(TITLE/GDAT/曜日設定)の適用
(applyBuilding)とモデル構築(buildModel: Building → Model)を行う(InputDocument のコメント参照)。

この関数は、建物のエネルギーシミュレーションのデータ準備とモデル構築の全体を統括し、
シミュレーションの正確性、効率性、および再現性を確保するための重要な役割を果たします。
*/
func Eeinput(Ipath string, efl_path string, bdata, week, schtba, schnma string, Simc *SIMCONTL, key int) (*Model, []*FLOUT) {
	return eeinputText(Ipath, efl_path, bdata, week, schtba, schnma, Simc, key, nil)
}

// eeinputText は Eeinput の本体(Go 独自)。src は Eespre の出力と元の入力の行の対応
// (eespre が返すもの。nil なら行番号は不明)で、lift・Validate のエラーの行番号に使う。
//
// テキストはすべて公開モデル Building を通して計算する: parse(テキスト → InputDocument)→
// lift(InputDocument → Building)→ 構築(Building → Model)。lift が拒む入力(Building で
// 表せない書き方)は入力エラー(buildingInputErrorExit)。
func eeinputText(Ipath string, efl_path string, bdata, week, schtba, schnma string, Simc *SIMCONTL, key int, src *inputSrc) (*Model, []*FLOUT) {

	if Simc == nil {
		panic("Simc is nil")
	}

	// 全セクションのパース(テキスト → InputDocument。Simc の実行条件には触らない)
	doc := parseInputDocument(efl_path, bdata, week, schtba, schnma, Simc, key, src)
	if Simc.docHook != nil {
		doc = Simc.docHook(doc) // テスト専用(EntryOptions.docHook)
	}

	// Validate は呼ばない: テキストの入力エラーは C版と同じく構築が見つける(Validate は C版より
	// 厳しい検査を含むので、C版が計算する入力を拒まないように。Run は Validate を呼ぶ)。
	b, err := liftInputDocument(doc)
	if err != nil {
		buildingInputErrorExit(Simc.msg(), err)
	}
	// パース段で読んだ曜日設定カタログ(読み直さない)
	return eeinputBuilding(b, Ipath, efl_path, Simc, true, doc.dayweek)
}

/*
eeinputBuilding は Eeinput の後半で、Building から実行条件の適用・モデル構築・
計算期間と出力ファイルの設定を行う(Go 独自の関数。テキスト経路の Eeinput と
Building 経路の Run が共有する)。

parsed はテキストをパースした Building か(parseInputDocument が GDAT を読んだ
時点でログファイルを作り、カタログを読み込み済み)。false(Run)なら
applyBuilding がログファイルを作り、足りないカタログを efl_path から読む。
dayweek はパース段が読んだ曜日設定カタログ(nil なら applyBuilding が読む)。
*/
func eeinputBuilding(b *Building, Ipath string, efl_path string, Simc *SIMCONTL, parsed bool, dayweek *DayweekTable) (*Model, []*FLOUT) {
	M := newModel()
	Rmvls := M.Rmvls

	var j int
	var nday int
	var Nday int

	Nrmspri := 0 // 表面温度出力指定(室の数)
	Nqrmpri := 0 // 日射、室内発熱取得出力指定(室の数)
	Nwalpri := 0 // 壁体内部温度出力指定(壁体の数)
	Npcmpri := 0 // PCMの状態値出力フラグ(壁体の数)
	Nshdpri := 0 // 日よけの影面積出力 (壁体の数)

	// 実行条件(曜日表・題目・GDAT)の Simc / Wd への適用
	env := applyBuilding(b, efl_path, Simc, &M.Wd, parsed, dayweek)

	// Building からのモデル構築
	r := buildModel(b, env, Ipath, Simc, M)
	if Simc.DTm == 0 {
		// GDAT が無い(計算期間・時間間隔・気象データが未指定)。buildGdat が
		// 既定値 dTime=3600 を入れるので 0 は GDAT 欠落を意味する。C版は気象データ名が
		// NULL のまま・時間間隔 0 で落ちる。Go 版は入力エラーとする。
		inputErrorExit(Simc.msg(), "<Eeinput>", "GDAT", 1)
	}
	if r.daystart == 0 || r.dayend == 0 {
		// GDAT に計算期間(RUN の mm/dd-mm/dd)が無い。C版は月 0 のまま
		// 気象データの配列を範囲外参照して落ちる。Go 版は入力エラーとする。
		inputErrorExit(Simc.msg(), "<Gdata>", "RUN", 1)
	}
	if Simc.Wdtype == 'E' && (len(Simc.Wdpt.Ta) == 0 || len(Simc.Wdpt.Idn) == 0 || len(Simc.Wdpt.Isky) == 0) {
		// FILE w= が無いのに VCFILE にも気象データ(Wd の T/Idn/Isky)が無い。
		// C版は空の気象データを参照して落ちる。Go 版は入力エラーとする。
		inputErrorExit(Simc.msg(), "<Gdata>", "FILE w=", 1)
	}
	dtm := r.dtm
	daystartx, daystart, dayend := r.daystartx, r.daystart, r.dayend
	wdpri, pmvpri := r.wdpri, r.pmvpri

	/*--------------higuchi 070918-------------------start-*/
	if len(M.BDP) != 0 {
		fmt.Fprintf(Simc.stdout(), "deviding of wall mm: %f\n", M.DE)
		fmt.Fprintf(Simc.stdout(), "number of point in montekalro: %d\n", M.Monten)
	}
	/*----------------higuchi 7.11,061123------------------end*/

	// C版はここで OPcount/LPcount により外部障害物の面数(Nop/Nlp/Nmp)を数え、
	// e79.c で mp 等の malloc サイズに使う。Go版は op/lp/mp を可変長スライスで
	// 作るので面数の事前計算は不要(NOPLPMP・OPcount・LPcount は移植しない)。

	//////////////////////////////////////

	//----------------------------------------------------
	// シミュレーション設定
	//----------------------------------------------------

	if daystart > dayend {
		dayend = dayend + 365
	}
	Nday = dayend - daystart + 1

	if daystartx > daystart {
		daystart = daystart + 365
	}

	Nday += daystart - daystartx
	Simc.Dayend = daystartx + Nday - 1
	Simc.Daystartx = daystartx
	Simc.Daystart = daystart

	Simc.Timeid = []rune{'M', 'D', 'T'}

	Simc.Ntimedyprt = Simc.Dayend - Simc.Daystart + 1
	Simc.Dayntime = 24 * 3600 / dtm
	Simc.Ntimehrprt = 0

	for nday = Simc.Daystart; nday <= Simc.Dayend; nday++ {
		// NOTE: オリジナルコードはバッファーオーバーランしているので、`%366`を追加
		if Simc.Dayprn[nday%366] != 0 {
			Simc.Ntimehrprt += Simc.Dayntime
		}
	}

	//----------------------------------------------------
	// 出力ファイルの追加
	//----------------------------------------------------

	for i := range Rmvls.Room {
		Rm := Rmvls.Room[i]
		if Rm.sfpri {
			Nrmspri++
		}
		if Rm.eqpri {
			Nqrmpri++
		}
	}

	for _, Sd := range Rmvls.Sd {
		if Sd.wlpri {
			Nwalpri++
		}

		if Sd.pcmpri {
			Npcmpri++
		}

		// 日よけの影面積出力
		if Sd.shdpri {
			Nshdpri++
		}
	}

	// 出力ファイルの追加手続き
	var Flout []*FLOUT = make([]*FLOUT, 0, 30) // ファイル出力設定
	addFlout := func(idn PrintType) {
		Flout = append(Flout, &FLOUT{Idn: idn})
	}

	// 必須出力ファイル
	addFlout(PRTPATH)    // 時間別計算値(システム経路の温湿度出力)
	addFlout(PRTCOMP)    // 時間別計算値(機器の出力)
	addFlout(PRTDYCOMP)  // 日別計算値(システム要素機器の日集計結果出力)
	addFlout(PRTMNCOMP)  // 月別計算値(システム要素機器の月集計結果出力)
	addFlout(PRTMTCOMP)  // 月-時刻計算値(部屋ごとの熱集計結果出力)
	addFlout(PRTHRSTANK) // 時間別計算値(蓄熱槽内温度分布の出力)
	addFlout(PRTWK)      // 計算年月日出力
	addFlout(PRTREV)     // 時間別計算値(毎時室温、MRTの出力)
	addFlout(PRTHROOM)   // 時間別計算値(放射パネルの出力)
	addFlout(PRTDYRM)    // 日別計算値(部屋ごとの熱集計結果出力)
	addFlout(PRTMNRM)    // 月別計算値(部屋ごとの熱集計結果出力)

	// 要素別熱損失・熱取得（記憶域確保）
	Helminit("Helminit", Simc.Helmkey, Rmvls.Room, &Rmvls.Qetotal)

	if Simc.Helmkey {
		addFlout(PRTHELM)   // 時間別計算値(要素別熱損失・熱取得)
		addFlout(PRTDYHELM) // 日別計算値(要素別熱損失・熱取得)

		Simc.Nhelmsfpri = 0
		for i := range Rmvls.Room {
			Rm := Rmvls.Room[i]
			for j = 0; j < Rm.N; j++ {
				Sdd := Rm.rsrf[j]
				if Sdd.sfepri {
					Simc.Nhelmsfpri++
				}
			}
		}
		if Simc.Nhelmsfpri > 0 {
			addFlout(PRTHELMSF) // 時間別計算値(要素別熱損失・熱取得) 表面?
		}
	}

	if pmvpri > 0 {
		addFlout(PRTPMV) // 時間別計算値(PMV計算)
	}

	if Nqrmpri > 0 {
		addFlout(PRTQRM) // 時間別計算値(日射、室内熱取得の出力)
		addFlout(PRTDQR) // 日別計算値(日射、室内熱取得の出力)
	}

	if Nrmspri > 0 {
		addFlout(PRTRSF)  // 時間別計算値(室内表面温度の出力)
		addFlout(PRTSFQ)  // 時間別計算値(室内表面熱流の出力)
		addFlout(PRTSFA)  // 時間別計算値(室内表面熱伝達率の出力)
		addFlout(PRTDYSF) // 日別計算値(日積算壁体貫流熱取得の出力)
	}

	if Nwalpri > 0 {
		addFlout(PRTWAL) // // 時間別計算値(壁体内部温度の出力)
	}

	// 日よけの影面積出力
	if Nshdpri > 0 {
		addFlout(PRTSHD) // 時間別計算値(日よけの影面積の出力)
	}

	// 潜熱蓄熱材がある場合
	if Npcmpri > 0 {
		addFlout(PRTPCM) // 時間別計算値(潜熱蓄熱材の状態値の出力)
	}

	// 気象データの出力を追加
	if wdpri > 0 {
		addFlout(PRTHWD) // 時間別計算値(気象データ出力)
		addFlout(PRTDWD) // 日別計算値(気象データ日集計値出力)
		addFlout(PRTMWD) // 月別計算値(気象データ月集計値出力)
	}

	return M, Flout
}

/*
parseInputDocument は Eeinput の前段で、入力ファイルの全セクションを DTO にする
(Go 独自の関数。C 版 eeinput_s.c は Eeinput の1つのループでパースと構築を交互に行う)。

モデルにも実行条件(Simc の TITLE/GDAT/曜日表、Wd)にも触らない。適用は
applyBuilding が InputDocument から行う。パースが Simc に対して行うのは診断出力の
準備だけで、GDAT を読んだ時点でログファイル(Simc.Ferr)を作る(後続セクションのパース時の
診断メッセージがログに入るため。C版と同じ)。`*debug` もパース中の診断出力(parseRoom)に
読んだ時点から効かせる(Simc.Debug には applyBuilding が適用する)。
カタログ(dayweek.efl・wbmlist.efl・reflist.efl・pumpfanlst.efl)はパース段で読み込んで
InputDocument に入れる(読めないときの入力エラーを従来と同じ時点で出すため)。

標準出力の通常メッセージ(`=== <セクション名>`、題目、`<<Gdata>>`、`== File  Output=`)は
すべてこの段で出すので、C 版(旧 Go 版)と出力順は変わらない。構築段の警告メッセージは
全セクションの `=== ...` の後にまとめて出る(エラー・警告メッセージの順序は C 版に
合わせない方針)。
*/
//
// src は Eespre が作ったテキストのトークンと元の入力の行の対応(eespre が返すもの)。nil なら
// DTO の各要素の元の行(Building の Validate の位置)は記録しない(0 のまま)。
func parseInputDocument(efl_path string, bdata, week, schtba, schnma string, Simc *SIMCONTL, key int, src *inputSrc) *InputDocument {
	doc := new(InputDocument)
	var rec posTable // DTO の要素 → 元の行(doc.srcPos)
	if src == nil {
		src = new(inputSrc)
	} else {
		rec = posTable{}
		doc.srcPos = rec
	}

	// パース中の診断出力(parseRoom)の `*debug`。GDAT を読んだ時点から効く。
	debug := Simc.Debug

	// -------------------------------------------------------
	// 曜日設定ファイルの読み取り(曜日表 Simc.Daywk への適用は applyBuilding)
	// -------------------------------------------------------
	// カタログ(efl_path。EntryOptions.CatalogFS)。OS の efl_path では従来どおり
	// 絶対パスはそのまま、相対パスは efl_path 起点(osDirFS)。
	efl := Simc.files.catalogFS(efl_path)
	doc.dayweek = readDayweekCatalog(efl, Simc)
	if key != 0 {
		doc.Week = parseWeek(week, Simc.msg())
		rec.set(doc.Week, src.week)
	}
	// 曜日表の入力エラー(WEEK の月日の範囲等)は C版と同じくここで出す
	// (作った表は捨てる。Simc.Daywk への適用は applyBuilding)。
	buildDayweek(doc.Week, doc.dayweek, make([]int, len(Simc.Daywk)), Simc.msg())

	// -------------------------------------------------------
	// スケジュ－ル表、季節・曜日によるスケジュ－ル表の組み合わせの読み取り
	// -------------------------------------------------------
	schtbTokens := newEeTokensSrc(schtba, src.schtba)
	schtbTokens.rec = rec
	doc.Schtb = parseSchtb(schtbTokens, Simc.msg())
	schnmTokens := newEeTokensSrc(schnma, src.schnma)
	schnmTokens.rec = rec
	doc.Schnm = parseSchnm(schnmTokens, Simc.msg())

	// 入力を正規化することで後処理を簡単にする
	tokens := newEeTokensSrc(bdata, src.bdata)
	tokens.rec = rec
	var secLines []int // doc.Sections のセクション名の行

	// C版 eespre が bdata.ewk の末尾に施す書き換え(cEespreTail)を受けたかどうか。
	// 書き換えを受けるのは最後の語がデータセット名の位置にあるときで、その語はどのデータセットにも
	// 属さない余分な語なので、Go 版はそこで入力エラーにする(extraTailError。C版はその後に
	// eespre が補った `*` を読んで終わる)。
	tailRewritten := false

	// データセットの外(データセット名を読む位置)にある、改行以外のトークンの数の集合。
	// `wbmlist=` はここにしか書けない(checkWbmlistPos)。
	outside := map[int]bool{}
	nOut, posOut := 0, 0 // tokens の位置 posOut までの改行以外のトークンの数 nOut
	markOutside := func() {
		for ; posOut < tokens.GetPos() && posOut < len(tokens.tokens); posOut++ {
			if tokens.tokens[posOut] != "\n" {
				nOut++
			}
		}
		outside[nOut] = true
	}

	for !tokens.IsEnd() {
		markOutside()
		s := tokens.GetToken()
		if s == "\n" || s == ";" {
			continue
		}
		if !tailRewritten && isLastToken(tokens) {
			orig := s
			var ok bool
			if s, ok = cEespreTail(s); ok {
				tailRewritten = true
				// C版 eespre は入力の最後の語の末尾2文字を ` *` に書き換える(`END` は `E` と `*`)。
				// データセット名の位置にある最後の語は、どのデータセットにも属さない余分な語なので、
				// Go 版は書き換え前の語を示して入力エラーとする。
				fmt.Fprintf(Simc.stdout(), "=== %s\n", s)
				if orig == "TITLE" || sectionNeedsEnd[orig] {
					// データセット名だけを書いて入力が終わった
					sectionUnclosedError(Simc.msg(), orig)
				}
				extraTailError(Simc.msg(), orig)
			}
		}

		// C版 `while (fscanf(fi, "%s", s) != EOF && (printf("=== %s\n", s), s[0] != '*'))`:
		// 各セクションの終端 `*` はセクションの読み取り側が消費するので、ここで `*` に
		// 出会うのは全セクションの後(入力末尾の `*`)であり、そこで読み取りを終える。
		fmt.Fprintf(Simc.stdout(), "=== %s\n", s)
		if s[0] == '*' {
			// C版はここで読み取りを終え、後ろに書かれたデータセットを黙って捨てる(データセットの
			// 間に余分な `*` があると、以降が全部読まれない)。Go 版は後ろに語があれば入力エラー。
			for _, rest := range tokens.tokens[tokens.GetPos():] {
				if rest == "\n" || rest == ";" {
					continue
				}
				if rest == "END" && isLastTokenText(tokens.tokens, rest) {
					extraTailError(Simc.msg(), rest)
				}
				inputErrorExit(Simc.msg(), "<Eeinput>", fmt.Sprintf("%s: 入力の終わりを示す * の後にデータがあります。データセットの間に余分な * が無いか確かめてください(この語以降は読まれません)", rest), 1)
			}
			break
		}

		// データセットの終端 `*` が無いまま入力が終わるか(最後の文の `;` も無いことがある)。
		// C版は eespre が入力の最後の語の末尾2文字を ` *` に書き換えたものを読むので、
		// 最後の語が切り詰められて読まれたり(CONTL の TVALV は落ちる)、そのまま計算したりする。
		// Go 版は入力エラー。データセットの中身の誤りは読んだ順に先に出すので、検査はデータセットを
		// 読んだ後(switch の後)に行う。
		unclosed := sectionNeedsEnd[s] && !sectionHasEnd(tokens)

		sec := InputSection{Name: s}
		secLine := tokens.prevLine() // セクション名の元の行
		srcStart := tokens.GetPos() // Raw セクションの原文(Building.Format 用)の開始位置

		switch s {
		case "TITLE":
			// C版は `fscanf(fi, "%[^;];", Simc->title)` で題目を空白込みで読む。
			// トークン化した bdata では空白が失われるため、Eespre が
			// コメント除去済み入力から C版と同じ文字列(cTitleText)を
			// Simc.Title に設定済み。ここでは `;` までを読み飛ばすだけ。
			if !hasTokenAhead(tokens, ";") {
				// 題目の `;` が無いまま入力が終わった(C版は入力の最後までを題目として読む)
				sectionUnclosedError(Simc.msg(), s)
			}
			tokens.GetLogicalLine()
			fmt.Fprintf(Simc.stdout(), "%s\n", Simc.Title)
			sec.Title = Simc.Title // 適用(Simc.Title)は applyBuilding
		case "GDAT":
			section := tokens.GetSection()
			sec.Gdat = parseGdat(section, Simc.msg())
			// C版 Gdata が読んだ時点で行う入力エラーの検査・通常メッセージ・ログファイルの作成。
			// Simc / Wd への適用(applyGdat)は applyBuilding。
			checkGdat(sec.Gdat, Simc.msg())
			printGdat(Simc.stdout(), sec.Gdat)
			ofname := gdatOfname(Simc.File, sec.Gdat)
			openGdatLog(Simc, ofname, sec.Gdat.Print.Log)
			if sec.Gdat.Print.Debug {
				debug = true
			}

			fmt.Fprintf(Simc.stdout(), "== File  Output=%s\n", ofname)
		case "EXSRF":
			sec.Exsrf = parseExsrf(tokens.GetSection(), Simc.msg())

		case "SUNBRK":
			sec.Sunbrk = parseSunbrk(tokens.GetSection(), Simc.msg())

		case "PCM":
			sec.PCM = parsePCM(tokens.GetSection(), Simc.msg())

		case "WALL":
			// 材料カタログはセクションより先に読む(読めないときは C版と同じくここで打ち切る)
			fbm := readWallCatalogText(efl, Simc)

			section := tokens.GetSection()
			sec.Wall = parseWall(section, Simc.msg())
			sec.WallCatalog = parseWbmlist(fbm, Simc.msg())
			for i := range sec.WallCatalog {
				// 材料は入力テキストではなくカタログにある。`wbmlist=` で指定したなら
				// その行を材料の位置とする(既定の wbmlist.efl なら 0)。
				rec.set(&sec.WallCatalog[i], src.wbmlist)
			}

		case "WINDOW":
			sec.Window = parseWindow(tokens.GetSection(), Simc.msg())

		case "ROOM":
			// ROOM は室が行頭 `*` で閉じる2階層構造なので、セクションを切り出さず
			// 本体のトークン列から直接読む
			if !roomSectionClosed(tokens) {
				// 室は `*` で閉じたが、ROOM を閉じる `*` が無いまま入力が終わった
				// (C版は空の室を読もうとする。Go 版の旧実装は「Room= 部位がありません」で止まっていた)
				unclosed = true
			}
			sec.Room = parseRoom(tokens, debug, Simc.msg())
			// C版 Roomdata は室の並びの終端 `*` まで読む
			skipSectionTerminator(tokens)

		case "RAICH", "VENT":
			sec.Vent = parseVent(tokens.GetSection(), Simc.msg())

		case "RESI":
			sec.Resi = parseResi(tokens.GetSection(), Simc.msg())

		case "APPL":
			sec.Appl = parseAppl(tokens.GetSection(), Simc.msg())

		case "VCFILE":
			sec.Vcfile = parseVcfile(tokens.GetSection(), Simc.msg())

		case "EQPCAT":
			// 圧縮機特性リストを reflist.efl から、
			// ポンプ・ファンの部分負荷特性の近似式係数を pumpfanlst.efl から読み取る。
			sec.Eqcat = parseEqcat(tokens.GetSection(), Simc.msg())
			sec.RefCompressors = Refcmpdat(efl, Simc.msg())
			sec.PumpFanCurves = PFcmpdata(efl, Simc.msg())

		case "SYSCMP":
			sec.Compnt = parseCompo(tokens.GetSection(), Simc.msg())

		case "SYSPTH":
			sec.Path = parsePath(tokens.GetSection(), Simc.msg())

		case "CONTL":
			sec.Contl = parseContl(tokens.GetSection(), Simc.msg())

		/*--------------higuchi add-------------------start*/

		// 20170503 higuchi add
		case "DIVID":
			sec.Divid = parseDivid(tokens.GetSection(), Simc.msg())

		/*--対象建物データ読み込み--*/
		case "COORDNT":
			for {
				if tokens.IsEnd() {
					// COORDNT の終端 `*` が無いまま入力が終わった
					// (C版は fscanf の EOF を検出せず読み続けて落ちる・ハングする)
					sectionUnclosedError(Simc.msg(), s)
				}
				section := tokens.GetSection()
				if section.PeekToken() == "*" {
					break
				}
				sec.Coordnt = append(sec.Coordnt, parseCoordnt(section, Simc.msg()))
				tokens.SkipToEndOfLine()
			}

		/*--障害物データ読み込み--*/
		case "OBS":
			sec.Obs = parseObs(tokens.GetSection(), Simc.msg())

		/*--樹木データ読み込み--*/
		case "TREE":
			section := tokens.GetSection()
			fmt.Fprintf(Simc.stdout(), "<treedata> Ntree=%d\n", InputCount(section, ";")) // C版 treedata
			sec.Tree = parseTree(section, Simc.msg())

		/*--多角形障害物直接入力分の読み込み--*/
		case "POLYGON":
			section := tokens.GetSection()
			fmt.Fprintf(Simc.stdout(), "<polydata> Npoly=%d\n", InputCount(section, ";")) // C版 polydata
			sec.Polygon = parsePolygon(section, Simc.msg())

		/*--落葉スケジュール読み込み--*/
		case "SHDSCHTB":
			sec.Shdschtb = parseShdschtb(tokens.GetSection(), Simc.msg())

		/*----------higuchi add-----------------end-*/

		case "SCHTB", "SCHNM":
			// C版 Eeinput は本体の SCHTB / SCHNM データセットを Schtable / Schdata で
			// 読む。`%s` / `%sn` で始まる行は eespre が schtba.ewk / schnma.ewk に
			// 振り分け済みで(Go版も同じ)、通常この位置のデータセットは空(`*` だけ)。
			// 空でない場合(`%s` 等を付けずに書いた旧書式の定義)は Go版では扱わないので
			// 入力エラーとする(C版は読み方が崩れて、定義の一部を黙って捨てる)。
			section := tokens.GetSection()
			if !isEmptySection(section) {
				mark := "%s"
				if s == "SCHNM" {
					mark = "%sn"
				}
				first := ""
				for _, t := range section.tokens {
					if t != "*" && t != "\n" && t != ";" {
						first = t
						break
					}
				}
				inputErrorExit(Simc.msg(), "<Eeinput>", fmt.Sprintf("%s: %s の中に %s で始まらない語 %s があります。定義は各行の先頭に %s を付けて書いてください(%s を付けない旧書式は使えません。データセット名 %s と * は省略できます)", s, s, mark, first, mark, mark, s), 1)
			}
			if unclosed {
				sectionUnclosedError(Simc.msg(), s)
			}
			continue

		default:
			// C版は不明なデータセット名を Eprint で出し、続く語を1語ずつデータセット名として
			// 読み進める(本体中の `*` で入力が終わったとみなし、以降のデータセットを黙って
			// 捨てる)。Go 版は入力エラーとして打ち切る。
			inputErrorExit(Simc.msg(), "<Eeinput>", fmt.Sprintf("%s: 不明なデータセット名です", s), 1)
		}

		if unclosed {
			sectionUnclosedError(Simc.msg(), s)
		}

		if !buildingRepresents(s) {
			// Building が表さないセクションは原文のトークン列を残す(Raw として Format が書き戻す)
			sec.src = append(rawSource(nil), tokens.tokens[srcStart:tokens.GetPos()]...)
		}
		doc.Sections = append(doc.Sections, sec)
		secLines = append(secLines, secLine)
	}
	markOutside()
	markLines(tokens, doc.Sections, secLines)

	// `wbmlist=` はデータセットの外に独立した文として書く(C版 eespre はどこに書いても
	// 拾うが、書式はデータセットの外)。Go 版の eespre は論理行の先頭の `wbmlist=` を拾うので、
	// WALL などのデータセットの中に書かれたものをここで入力エラーにする。
	for _, at := range src.wbmlistAt {
		if !outside[at] {
			inputErrorExit(Simc.msg(), "<Eeinput>", "wbmlist=: wbmlist= は WALL などのデータセットの中や文の途中には書けません。データセットの外(WALL の前など)に独立した文 wbmlist=<ファイル名> ; として書いてください", 1)
		}
	}

	return doc
}

/*
applyBuilding は Building の実行条件を Simc と Wd に適用する(Go 独自の関数)。
テキスト経路(Eeinput)と Building 経路(Run)が共有し、Building だけから
計算に必要な実行条件の状態を作る。

  - 曜日表 Simc.Daywk: WEEK(b.WeekStart)と曜日設定カタログ dayweek.efl
  - 題目 Simc.Title: TITLE(b.Title)
  - GDAT(b.Run): 計算期間・時間間隔・気象データ名・出力名・出力指定(applyGdat)、気象データの種別
    (Wd.RNtype/Intgtsupw、Simc.Wdtype)、単位。結果(室の初期温度・出力指定)は buildEnv.gdat に入れ、
    buildModel が C版と同じ位置で反映する。

parsed はテキストをパースした Building か。パース段は GDAT を読んだ時点でログファイルを
作り(診断出力の行き先)、カタログを読み込んで lift が Building に入れているので、ここでは
作り直さない。false(Run)ならログファイルをここで作り、Building に無いカタログ
(dayweek.efl、材料の無い WALL の wbmlist.efl、EQPCAT の reflist.efl・pumpfanlst.efl)を
efl_path から読んで buildEnv に入れる。標準出力にはパース段の通常メッセージ(`<<Gdata>>` 等)を出さない。
*/
func applyBuilding(b *Building, efl_path string, Simc *SIMCONTL, Wd *WDAT, parsed bool, dayweek *DayweekTable) buildEnv {
	efl := Simc.files.catalogFS(efl_path)
	var env buildEnv

	// 曜日表(C版 Eeinput の先頭。GDAT より前なので Simc.Debug はまだ立たない)
	tbl := dayweek
	if tbl == nil {
		tbl = readDayweekCatalog(efl, Simc)
	}
	buildDayweek(b.WeekStart, tbl, Simc.Daywk, Simc.msg())
	if Simc.Debug {
		dprdayweek(Simc.stdout(), Simc.Daywk)
	}

	if b.hasSection("TITLE") {
		Simc.Title = b.titleText()
	}

	if b.Run != nil {
		Wd.RNtype = 'C'
		Wd.Intgtsupw = 'N'
		Simc.Perio = false // 周期定常計算フラグを false に初期化
		gdat := cloneRunOptions(b.Run)
		env.gdat = applyGdat(gdat, Simc, &Simc.Daytm, Wd)
		env.hasGdat = true
		if !parsed {
			openGdatLog(Simc, Simc.Ofname, gdat.Print.Log)
		}

		// 気象データファイル名からファイル種別を判定
		if Simc.Wfname == "" {
			Simc.Wdtype = 'E'
		} else {
			Simc.Wdtype = 'H'
		}

		Simc.Unit = "t_C x_kg/kg r_% q_W e_W"
		Simc.Unitdy = "Q_kWh E_kWh"
	}

	if !parsed && b.hasSection("WALL") && (b.Materials.Len() == 0 || b.needsCatalogAli()) {
		// 材料が Building に無い("ali" が無いときもカタログから引く: Format のテキストを
		// C 版が計算するときと同じ)
		env.wallCatalog = readWallCatalog(efl, Simc)
	}
	if !parsed && b.hasSection("EQPCAT") {
		// 標準圧縮機特性・ポンプの特性が Building に無ければカタログから読む
		if b.Compressors.Len() == 0 {
			env.compressors = Refcmpdat(efl, Simc.msg())
		}
		if len(b.PumpFanCurves) == 0 {
			env.curves = PFcmpdata(efl, Simc.msg())
		}
	}
	return env
}

// readDayweekCatalog は曜日設定カタログ dayweek.efl を読む。読めなければ C版と同じく
// 終了コード EXIT_DAYWEK で打ち切る。
func readDayweekCatalog(efl fs.FS, Simc *SIMCONTL) *DayweekTable {
	fi_dayweek, err := fs.ReadFile(efl, "dayweek.efl")
	if err != nil {
		Eprint(Simc.msg(), "<Eeinput>", "dayweek.efl")
		Preexit(Simc.stdout())
		eeslismExit(EXIT_DAYWEK)
	}
	return parseDayweek(string(fi_dayweek))
}

// readWallCatalog は壁体の材料カタログ(wbmlist.efl または入力の `wbmlist=`)を読んで解釈する。
func readWallCatalog(efl fs.FS, Simc *SIMCONTL) []WallMaterial {
	return parseWbmlist(readWallCatalogText(efl, Simc), Simc.msg())
}

// readWallCatalogText は壁体の材料カタログ(wbmlist.efl または入力の `wbmlist=`)の中身を返す。
// 読めなければ C版と同じく終了コード EXIT_WBMLST で打ち切る。
func readWallCatalogText(efl fs.FS, Simc *SIMCONTL) string {
	File := "wbmlist.efl"
	if Simc.Fbmlist != "" {
		File = Simc.Fbmlist
	}
	fbmContent, err := fs.ReadFile(efl, File)
	if err != nil {
		Eprint(Simc.msg(), "<Eeinput>", "wbmlist.efl")
		Preexit(Simc.stdout())
		eeslismExit(EXIT_WBMLST)
	}
	return string(fbmContent)
}

// isLastToken は、直前に読んだトークンが入力の最後のトークン(後ろに改行しか無い)か
// どうかを返す。
func isLastToken(tokens *EeTokens) bool {
	for i := tokens.pos; i < len(tokens.tokens); i++ {
		if tokens.tokens[i] != "\n" {
			return false
		}
	}
	return true
}

// isEmptySection は GetSection で切り出したセクションが終端の `*` と改行・`;` だけ
// から成るかどうかを返す。
func isEmptySection(section *EeTokens) bool {
	for _, t := range section.tokens {
		if t != "*" && t != "\n" && t != ";" {
			return false
		}
	}
	return true
}

// sectionNeedsEnd は終端 `*` で閉じるデータセット(TITLE は `;` で閉じる。sectionHasEnd)。
var sectionNeedsEnd = map[string]bool{
	"GDAT": true, "EXSRF": true, "SUNBRK": true, "PCM": true, "WALL": true, "WINDOW": true,
	"ROOM": true, "RAICH": true, "VENT": true, "RESI": true, "APPL": true, "VCFILE": true,
	"EQPCAT": true, "SYSCMP": true, "SYSPTH": true, "CONTL": true, "DIVID": true, "COORDNT": true,
	"OBS": true, "TREE": true, "POLYGON": true, "SHDSCHTB": true, "SCHTB": true, "SCHNM": true,
}

// sectionHasEnd は、データセット名を読んだ位置 tokens から後に、データセットを閉じる行頭の `*` が
// あるか(GetSection が探すもの)。無ければデータセットが閉じられないまま入力が終わっている。
func sectionHasEnd(tokens *EeTokens) bool {
	for i := tokens.GetPos(); i < len(tokens.tokens); i++ {
		if i > 0 && tokens.tokens[i-1] == "\n" && tokens.tokens[i] == "*" {
			return true
		}
	}
	return false
}

// roomSectionClosed は、ROOM の室の並び(各室は `*` で閉じる)の後に ROOM を閉じる `*` があるか
// (Roomcount と同じ走査。tokens の位置は変えない)。
func roomSectionClosed(tokens *EeTokens) bool {
	pos := tokens.GetPos()
	defer tokens.RestorePos(pos)
	for !tokens.IsEnd() {
		if tokens.GetSection().GetToken() == "*" {
			return true
		}
	}
	return false
}

// hasTokenAhead は tokens の読み取り位置から後に t があるか。
func hasTokenAhead(tokens *EeTokens, t string) bool {
	for _, x := range tokens.tokens[tokens.GetPos():] {
		if x == t {
			return true
		}
	}
	return false
}

// sectionUnclosedError は、データセット name が閉じられないまま入力が終わったことを入力エラーにする。
// TITLE は `;` で閉じる。
func sectionUnclosedError(ferr msgOut, name string) {
	if name == "TITLE" {
		inputErrorExit(ferr, "<Eeinput>", "TITLE: データセット TITLE が ; で閉じられないまま入力が終わっています。題目の後に ; を書いてください", 1)
	}
	inputErrorExit(ferr, "<Eeinput>", fmt.Sprintf("%s: データセット %s が * で閉じられないまま入力が終わっています。データセットの最後の文を ; で終え、次の行に * を書いてください", name, name), 1)
}

// skipSectionTerminator は、改行を読み飛ばした次のトークンが `*` ならそれを消費する。
func skipSectionTerminator(tokens *EeTokens) {
	pos := tokens.GetPos()
	for !tokens.IsEnd() {
		t := tokens.GetToken()
		if t == "\n" {
			continue
		}
		if t == "*" {
			return
		}
		break
	}
	tokens.RestorePos(pos)
}

/*
cEespreTail は、C版 eespre が bdata.ewk の末尾に施す書き換えを入力の最後の
トークン last に適用した結果を返す(Linux 版の挙動)。書き換えが起きない場合は
ok=false を返す。

C版 eespre は入力を書き終えた後、

	fprintf(fb, "\n");
	ad = ftell(fb);
	fseek(fb, ad - 4, SEEK_SET);   // Windows 版は ad - 6
	fprintf(fb, " *\n");

として末尾の4バイトを " *\n" で上書きする。入力が `*` で終わる場合(最後の
トークンが " * \n" と書かれる)は `*` が `*` で上書きされるだけで内容は変わらない。
`END` のように `;` `#` `*` で終わらない語で入力が終わる場合は " END \n" の
"ND \n" 以降が上書きされ、語の末尾2文字が失われてその後に `*` が続く
(`END` は `E` と `*` になる)。語が2文字以下なら語は消えて `*` だけが残る。
このとき ok=true とし、切り詰めた語(空なら "")を返す。呼び出し側はその後に
`*` を補う。`;` または `#` で終わる語の場合も末尾が書き換わるが(`;` が `*` に
なる)、入力として意味のある形にならないので再現しない(ok=false)。
*/
func cEespreTail(last string) (string, bool) {
	if last == "" {
		return last, false
	}
	switch last[len(last)-1] {
	case '*', ';', '#':
		return last, false
	}
	if len(last) <= 2 {
		return "", true
	}
	return last[:len(last)-2], true
}

// extraTailError は、データセットの外(入力の最後)に書かれた余分な語 orig を入力エラーにする。
// `END` は C版 eespre が `E` と `*` に書き換えて警告だけで済むが、Go 版は入力エラーとする。
func extraTailError(ferr msgOut, orig string) {
	if orig == "END" {
		inputErrorExit(ferr, "<Eeinput>", "END: 入力の最後に END は使えません。END を削除してください(入力は最後のデータセットの * で終わります)", 1)
	}
	inputErrorExit(ferr, "<Eeinput>", fmt.Sprintf("%s: 入力の最後に余分な語があります(データセット名ではありません)", orig), 1)
}

// isLastTokenText は tokens の改行以外の最後のトークンが s かどうか。
// tokens は改行以外のトークンを1つ以上含むこと(呼び出し側は tokens の中の改行以外の語を s に渡す)。
func isLastTokenText(tokens []string, s string) bool {
	i := len(tokens) - 1
	for tokens[i] == "\n" {
		i--
	}
	return tokens[i] == s
}

// buildModelResult は buildModel が Eeinput の後段(計算期間・出力ファイルの設定)に返す値。
type buildModelResult struct {
	dtm                         int // 計算時間間隔 [s]
	daystartx, daystart, dayend int // 助走計算開始日・本計算開始日・終了日(通日)
	wdpri                       int // 気象データの出力指定
	pmvpri                      int // 室内のPMVの出力指定
}

// buildEnv は Building の外から buildModel に渡すもの(applyBuilding が作る)。
type buildEnv struct {
	// gdat は GDAT(b.Run)を適用した結果(hasGdat のときだけ)。
	gdat    GdatResult
	hasGdat bool

	// Run で Building に材料・標準圧縮機特性・ポンプの特性が無いときにカタログから読んだもの
	// (テキスト経路では lift が Building に入れているので nil)。
	wallCatalog []WallMaterial
	compressors []RefCompressorSpec
	curves      []PumpFanCurveSpec
}

/*
buildModel は Eeinput の後段で、Building から Model を構築する
(Go 独自の関数。各セクションの buildXxx と、セクションをまたぐ結線
Balloc/Elmalloc/Roomelm/Hclelm 等を、C 版 eeinput_s.c と同じ順に呼ぶ)。

構築の順は lower がテキストに書く順(sectionOrder。既定は liftSectionOrder、テキストから lift した
Building でテキストの順が違えばテキストの順。Building に無いセクションは飛ばす。hasSection)で、
Raw(VCFILE)は lift が記録した位置(RawSection.After の直後)で構築する。
*/
func buildModel(b *Building, env buildEnv, Ipath string, Simc *SIMCONTL, M *Model) buildModelResult {
	Schdl := M.Schdl

	// 出力フラグ (GDAT.PRINT)
	// 中) 熱負荷要素の出力指定だけ変則的なことに注意
	r := buildModelResult{dtm: 3600}

	var dfwl DFWL

	// -------------------------------------------------------
	// スケジュ－ル表の構築
	// -------------------------------------------------------
	buildSchtb(b, Schdl)
	Schname(Schdl)

	// -------------------------------------------------------
	//  季節、曜日によるスケジュ－ル表の組み合わせの構築
	// -------------------------------------------------------
	buildSchnm(b, Simc.Daywk, Schdl, Simc.msg())

	raw := func(after string) {
		for i := range b.Raw {
			if sec := &b.Raw[i].Section; b.Raw[i].After == after && sec.Name == "VCFILE" {
				buildVcfile(sec.Vcfile, Simc.files.vcfileFS(), Simc)
			}
		}
	}
	raw("")
	for _, st := range b.sectionOrder() {
		switch {
		case st.sec != nil:
			// 同じセクションが2回以上あるテキストの前のセクション(後のもので置き換わる)
			sb, err := liftSection(st.sec, M.Exsf.Exs)
			if err != nil {
				buildingInputErrorExit(Simc.msg(), err)
			}
			sb.buildSection(st.kind, env, &r, &dfwl, Ipath, Simc, M)
			continue
		case b.hasSection(st.kind):
			b.buildSection(st.kind, env, &r, &dfwl, Ipath, Simc, M)
		}
		raw(st.kind)
	}
	known := map[string]bool{"": true}
	for _, k := range liftSectionOrder {
		known[k] = true
	}
	for i := range b.Raw {
		if sec := &b.Raw[i].Section; !known[b.Raw[i].After] && sec.Name == "VCFILE" {
			buildVcfile(sec.Vcfile, Simc.files.vcfileFS(), Simc)
		}
	}

	return r
}

// buildSection は Building のセクション k を構築する(buildModel)。
func (b *Building) buildSection(k string, env buildEnv, r *buildModelResult, dfwl *DFWL, Ipath string, Simc *SIMCONTL, M *Model) {
	Exsf := &M.Exsf
	Rmvls := M.Rmvls
	Eqcat := M.Eqcat
	Eqsys := M.Eqsys
	Schdl := M.Schdl
	Wd := &M.Wd

	switch k {
	case "TITLE":
		// applyBuilding で Simc.Title に適用済み

	case "GDAT":
		// Simc への適用は applyBuilding で済んでいる。ここでは C 版と同じ位置で
		// 室の初期温度と出力指定を反映する(RESI が pmvpri を書き換えるため順序が要る)。
		g := env.gdat
		r.daystartx, r.daystart, r.dayend = g.Dayxs, g.Days, g.Daye
		r.wdpri, r.pmvpri = g.Wdpri, g.Pmvpri // g.Revpri (*rev) は C版同様どこからも参照されない

		// 初期温度 (15[deg])
		Rmvls.Twallinit = g.Tini

		// 計算時間間隔 [s](Gdata が Simc.DTm に設定済み)
		r.dtm = Simc.DTm

	case "EXSRF":
		if len(Rmvls.Sd) > 0 {
			// ROOM の後に(2つ目の) EXSRF がある。室の壁体は前の外表面の番号を指したまま
			// 外表面が作り直され、C版は範囲外の外表面を参照して落ちる。Go 版は入力エラー。
			inputErrorExit(Simc.msg(), "<Eeinput>", "EXSRF", 1)
		}
		buildExsrf(b, Exsf, Schdl, Simc)

	case "SUNBRK":
		buildSunbrk(b, &Rmvls.Snbk, Simc.msg())

	case "PCM":
		buildPCM(b, Simc.files.pcmTableFS(Ipath), &Rmvls.PCM, &Rmvls.Pcmiterate, Simc.msg())

	case "WALL":
		buildWall(b, env.wallCatalog, &Rmvls.Wall, dfwl, Rmvls.PCM, Simc.msg())

	case "WINDOW":
		buildWindow(b, &Rmvls.Window, Simc.msg())

	case "ROOM":
		buildRoom(b, Exsf.Exs, dfwl, Rmvls, Schdl, Simc)
		Balloc(Rmvls.Sd, Rmvls.Wall, &Rmvls.Mw, Simc.msg())

	case "VENT":
		buildVent(b, Schdl, Rmvls.Room, Simc)

	case "RESI":
		buildResi(b, Schdl, Rmvls.Room, &r.pmvpri, Simc)

	case "APPL":
		buildAppl(b, Schdl, Rmvls.Room, Simc)

	case "EQPCAT":
		buildEqcat(b, env.compressors, env.curves, Eqcat, Simc.msg())

	case "SYSCMP": // 接続用のノードを設定している
		buildCompo(b, Rmvls, Eqcat, &M.Compnt, Eqsys, Simc.msg())
		Elmalloc(M.Compnt, Eqcat, Eqsys, &M.Elout, &M.Elin, Simc.msg())

	case "SYSPTH": // 接続パスの設定をしている
		buildPath(b, Simc, Wd, M.Compnt, Schdl, &M.Mpath, &M.Plist, &M.Pelm, Eqsys, &M.Elout, &M.Elin)
		pathConnectCheck(M.Compnt, Simc.msg())  // 機器の出入口が経路につながっているか(Go 独自)
		pathUnusedWarn(b, M.Compnt, Simc.msg()) // どの経路にも置いていない要素の警告(Go 独自)
		Roomelm(Rmvls.Room, Rmvls.Rdpnl)

		// 変数の割り当て
		Hclelm(Eqsys.Hcload)
		Thexelm(Eqsys.Thex)
		Desielm(Eqsys.Desi)
		Evacelm(Eqsys.Evac)

		Qmeaselm(Eqsys.Qmeas)

	case "CONTL":
		buildContl(b, &M.Contl, &M.Ctlif, &M.Ctlst, Simc, M.Compnt, M.Mpath, Wd, Exsf, Schdl)

	/*--------------higuchi add-------------------start*/

	// 20170503 higuchi add
	case "DIVID":
		buildDivid(b, &M.Monten, &M.DE)

	/*--対象建物データ--*/
	case "COORDNT":
		M.BDP = make([]*BBDP, 0)
		buildCoordnt(b, &M.BDP, Exsf, Simc.msg())

	/*--障害物データ--*/
	case "OBS":
		buildObs(b, &M.Obs)

	/*--樹木データ--*/
	case "TREE":
		buildTree(b, &M.Tree)

	/*--多角形障害物直接入力分--*/
	case "POLYGON":
		buildPolygon(b, &M.Poly)

	/*--落葉スケジュール--*/
	case "SHDSCHTB":
		buildShdschtb(b, &M.Shadtb)

		/*----------higuchi add-----------------end-*/
	}
}

/*
SHDSCHTB (落葉スケジュール) の読み込み

	SHDSCHTB
	    SouthTree  1/1-0.9-3/15  3/16-0.5-4/30  5/1-0.0-9/30 ;
	*

被受照面(LP)ごとに、日付範囲と日射遮蔽率の組を並べる。C 版は
`eeinput_s.c` の switch の中に直接書かれているため、Go 版も同じ位置
(このファイル)に parse/build を置く。型定義は dto_shadow.go。

	parseShdschtb : SHDSCHTB セクションのトークン列 → ShdschtbInput
	buildShdschtb : ShdschtbInput → []*SHADTB

日付から通日への変換(`nennkann`)は buildShdschtb の担当。
DTO は入力ファイルどおり月日のまま持つ(規範「単位はテキストのまま」)。
*/
func parseShdschtb(section *EeTokens, ferr msgOut) *ShdschtbInput {
	in := new(ShdschtbInput)
	var lines []int // スケジュールの行(Building の Pos 用)

	for !section.IsEnd() {
		line := new(EeTokens)
		line.tokens = section.GetLogicalLine()
		line.pos = 0

		s := line.GetToken()
		if s == "" {
			// 終端の `*` が無いまま入力が終わった(C版は EOF を検出せず読み続けて落ちる)
			inputErrorExit(ferr, "<Eeinput>", "SHDSCHTB *", 1)
		}
		if s[0] == '*' {
			break
		}

		shdp := ShadScheduleDef{LpName: s}
		lines = append(lines, section.lastLine())

		for !line.IsEnd() {
			s = line.GetToken()
			if s == ";" {
				break
			}

			// `<mm>/<dd>-<遮蔽率>-<mm>/<dd>`
			var smonth, sday, emonth, eday int
			var shad float64
			if _, err := fmt.Sscanf(s, "%d/%d-%f-%d/%d", &smonth, &sday, &shad, &emonth, &eday); err != nil {
				// C版は sscanf の読み損ねを検査せず未初期化・前回の値のまま続行して落ちる
				inputErrorExit(ferr, "<Eeinput>", "SHDSCHTB "+shdp.LpName+" "+s, 1)
			}
			if !validMonthDay(smonth, sday) || !validMonthDay(emonth, eday) {
				// 存在しない月日(C版は通日に直せないまま黙って使う)
				inputErrorExit(ferr, "<Eeinput>", "SHDSCHTB "+shdp.LpName+" "+s+" 月日が正しくありません", 1)
			}
			if shad < 0 || shad > 1 {
				inputErrorExit(ferr, "<Eeinput>", "SHDSCHTB "+shdp.LpName+" "+s+" 日射遮蔽率は 0 以上 1 以下にしてください", 1)
			}
			if len(shdp.Periods) >= len(SHADTB{}.ndays) {
				// 期間は1つの被受照面につき12個まで(C版は固定長配列を越えて書き込む)
				inputErrorExit(ferr, "<Eeinput>", "SHDSCHTB "+shdp.LpName+" "+s, 1)
			}

			shdp.Periods = append(shdp.Periods, ShadPeriod{
				Start:       MonthDay{Month: smonth, Day: sday},
				End:         MonthDay{Month: emonth, Day: eday},
				ShadingRate: shad,
			})
		}

		in.Schedules = append(in.Schedules, shdp)
	}
	markLines(section, in.Schedules, lines)

	return in
}

// buildShdschtb は Building の日射遮蔽率スケジュール(ShadingSchedules)から内部モデル
// `[]*SHADTB` を構築する。被受照面は名前に戻す(未解決の参照はその名前。名前で引くのは日影計算)。
//
// SHADTB の配列長は 12 なので、1つの被受照面に 13 個以上の期間を与えると
// 配列外アクセスで panic する(C 版は同じ長さの配列に書き続けるため、
// 検出されずにメモリを壊す)。
func buildShdschtb(b *Building, shadtb *[]*SHADTB) {
	*shadtb = make([]*SHADTB, 0)
	refs := b.refs()

	for _, sc := range b.ShadingSchedules.items {
		shdp := new(SHADTB)
		shdp.lpname = refs.casterName(sc.Target, sc.Part)
		shdp.indatn = 0

		for _, p := range sc.Periods {
			shdp.shad[shdp.indatn] = p.ShadingRate
			shdp.ndays[shdp.indatn] = nennkann(p.Start.Month, p.Start.Day)
			shdp.ndaye[shdp.indatn] = nennkann(p.End.Month, p.End.Day)
			shdp.indatn = shdp.indatn + 1
		}

		*shadtb = append(*shadtb, shdp)
	}
}
