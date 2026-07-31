/*
dto_sunbrk.go (SUNBRK セクションの DTO)

SUNBRK セクション(日除けリスト)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/SUNBRK.md を参照。

	SUNBRK
	    SouthShade  type=H  window=H1.8xW2.0  D=0.8 T=0.2 B=0.0 L=0.1 R=0.1 ;
	    EastShade   type=S  window=H1.2xW1.5  D=0.6 T=0.0 B=0.0 L=0.8 R=0.0 ;
	    WestShade   type=K  window=H1.2xW1.5  D=0.5 T=0.2 B=0.2 L=0.3 R=0.3 ;
	*

対応する内部モデルは SNBK (build.go)。変換は buildSunbrk (blinit.go) が行う。
定義した日除けは ROOM の外表面定義の `sb=<日除け名称>` から参照される。

# 寸法の単位

寸法(D/T/B/L/R と window=)は**相対比でしか使われない**ため単位は任意で、
入力ファイル中で統一されていればよい(実データには mm 系と m 系の両方がある)。
DTO も入力ファイルに書かれた値をそのまま持つ。

# 日除けタイプの引き継ぎ【要注意】

C版 blinit.c の `type` はエントリをまたぐローカル変数で、`type=` を書かなかった
エントリは**直前のエントリのタイプをそのまま引き継ぐ**(反転指定 Ksi は
引き継がず、毎回 0 に戻る)。この挙動は buildSunbrk が再現している。
DTO の Type が空文字列であることは「type= を書かなかった」を意味し、
「タイプなし」ではない。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// 日除けタイプ `type=<type>` に書ける値。
//
// 内部モデルの SNBK.Type(数値)への対応づけは buildSunbrk が行う。
// 袖壁 (S / SL) は、どの寸法が与えられたかによって内部の種別が
// 「左右」「左のみ」「右のみ」に分かれる。
const (
	SunbrkTypeH  = "H"  // 一般の庇        → SNBK.Type 1
	SunbrkTypeS  = "S"  // 袖壁            → SNBK.Type 2 / 3 / 4
	SunbrkTypeHL = "HL" // 長い庇          → SNBK.Type 5
	SunbrkTypeSL = "SL" // 長い袖壁        → SNBK.Type 6 / 7 / 8
	SunbrkTypeK  = "K"  // 格子ルーバー    → SNBK.Type 9
)

// SunbrkInput は SUNBRK セクション(日除けリスト)全体の入力を表す DTO。
//
// 内部モデルは `[]*SNBK`。
type SunbrkInput struct {
	// Sunbreaks は日除けの定義。**記述順に意味がある**
	// (`type=` を省略したエントリは直前のエントリのタイプを引き継ぐ。
	// ファイル冒頭のコメント参照)。
	//
	// 内部フィールド: Rmvls.Snbk
	Sunbreaks []SunbrkDef `json:"sunbreaks,omitempty"`
}

// SunbrkDef は SUNBRK の1論理行、すなわち日除け1つの定義を表す DTO。
//
// 内部モデル SNBK に対応する。寸法はすべて `*float64`(nil=未指定)で、
// **どの寸法が与えられたかがタイプごとの入力チェック(C版 blinit.c の `code`
// 配列と `typstr`)に使われる**ため、「0 を指定」と「未指定」の区別が必須。
// チェックと既定値の適用は buildSunbrk が行う。
type SunbrkDef struct {
	// Name は日除け名称 `<snbkname>`。ROOM の `sb=` から参照される。
	//
	// 内部フィールド: SNBK.Name
	Name string `json:"name"`

	// Type は `type=<type>` 日除けのタイプ。SunbrkTypeH などの定数を使う。
	// 空文字列は「type= を書かなかった」を意味し、直前のエントリの
	// タイプが引き継がれる(ファイル冒頭のコメント参照)。
	//
	// 注意: 入力ファイルに `type=`(= の後が空)と書いた場合、C版はタイプ不正の
	// 警告を出すが、DTO では「未指定」と区別できないため警告が出ない。
	// 書式仕様にも実データにも存在しない書き方であり、dto_wall.go の
	// `-E:`(空の壁体名)と同じ理由で許容する。
	//
	// 内部フィールド: SNBK.Type(数値に変換される)
	Type string `json:"type,omitempty"`

	// Reverse は `type=-<type>` の先頭の `-`。true なら日影部分と日照部分を反転する。
	//
	// Type と違い、直前のエントリからの引き継ぎはない(`type=` を書かなければ
	// 常に false)。
	//
	// 内部フィールド: SNBK.Ksi (0/1)
	Reverse bool `json:"reverse,omitempty"`

	// WindowHeight は `window=H<高さ>x...` 開口部の高さ。
	//
	// 内部フィールド: SNBK.H
	WindowHeight *float64 `json:"windowHeight,omitempty"`

	// WindowWidth は `window=...xW<幅>` 開口部の幅。
	//
	// 内部フィールド: SNBK.W
	WindowWidth *float64 `json:"windowWidth,omitempty"`

	// Depth は `D=<D>` 庇・袖壁の付け根から先端までの長さ(出幅)。
	//
	// 内部フィールド: SNBK.D
	Depth *float64 `json:"depth,omitempty"`

	// Top は `T=<T>` 開口部の上端から壁(日除け)の上端までの距離。
	//
	// 内部フィールド: SNBK.H1
	Top *float64 `json:"top,omitempty"`

	// Bottom は `B=<B>` 開口部の下端から壁(日除け)の下端までの距離。
	//
	// 内部フィールド: SNBK.H2
	Bottom *float64 `json:"bottom,omitempty"`

	// Left は `L=<L>` 開口部の左端から壁(日除け)の左端までの距離。
	//
	// 内部フィールド: SNBK.W1
	Left *float64 `json:"left,omitempty"`

	// Right は `R=<R>` 開口部の右端から壁(日除け)の右端までの距離。
	//
	// 内部フィールド: SNBK.W2
	Right *float64 `json:"right,omitempty"`
}
