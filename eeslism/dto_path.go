/*
dto_path.go (SYSPTH セクションの DTO)

SYSPTH セクション(システム経路)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/SYSPTH.md を参照。

	SYSPTH
	    AirPath -sys A -f A
	        > name=Supply (0.05) _OA HeatExchanger[O] SupplyFan TestRoom >
	        > [0.4] TestRoom HeatExchanger[E] ExhaustFan > ;
	*

`;` で区切られた1エントリが1つのシステム経路(MPATH)に、その中の `>` … `>` が
1つの末端経路(PLIST)に、末端経路に並ぶ機器名が経路要素(PELM)に対応します。
対応する内部モデルは MPATH / PLIST / PELM (eepath.go)。
DTO は lift で Building の経路(SystemPath)になり、buildPath (eepathdat.go) が Building から
内部モデルを構築します(DTO は読みません)。下の表の DTO のフィールドは SystemPath・PathBranch・
PathNode の対応するフィールド(参照は名前に戻したもの)と読み替えてください。

# parse と build の割線

SYSPTH は「トークン読み」と「経路グラフの構築」が最も強く癒着したセクションです。
DTO 化にあたって次の位置で切りました。

	parsePath …… トークン列 → 経路の**記述**(どの機器がどの順で並ぶか)
	buildPath  …… 記述 → 経路**グラフ**(端子割当・上流結線・流量方程式の構造解析)

したがって `parsePath` が持つのは「入力ファイルに書いてある通りのこと」だけで、
次のものはすべて `buildPath` の責務です。

  - 機器名 → COMPNT の解決と、機器種別ごとの相互参照(VALV/OMVAV/QMEAS/STANK)
  - 流量・流量比率の名前解決(`idsch` → `envptr`)
  - 末端経路名の既定値 `Path<通し番号>` の付与
  - 空気系統の湿度経路複製(`plistcpy`)
  - システム要素入出力端の割当(`pelmci` / `pelmco`)
  - 貫流/循環/分岐の判定と `ELIN.Upo` による上流結線
  - 温調弁が監視する末端経路の探索(`Valvinit`)
  - 未知流量等の構造解析(`pflowstrct`)

`pflowstrct` は「パースではなく導出」であり、完全に build 側です。

# buildPath が持つ名前解決

| DTO のフィールド | 参照先の名前空間 | 解決結果の持ち方 | 見つからないとき |
|---|---|---|---|
| `PathElementDef.Name` | SYSCMP の機器(`Compnt`) | **ポインタ**(`PELM.Cmp`) | C 版と同じ `Errprint`(`xxx Pathdata xxx <名前>`)を出して入力エラーで打ち切る(C 版は要素を捨てて続行する。下記「既知の差異」) |
| `PathListDef.Flow` / `.Rate` の `Name` | SCHDL 設定値(`Schdl.Sch`) → `envptr` | **ポインタ**(`&Schdl.Val[j]` または `envptr` の戻り値) | `envptr` 側の既定動作(`<envptr>` の入力エラー + nil) |
| `PathElementDef.BatchSchedule` | SCHDL 切替(`Schdl.Scw`) | **ポインタ**(`&Schdl.Isw[i]` を `STANK.Batchcon[i]` に。C 版と同じく毎時の切替を読む) | 何もしない(`Plist.Batch` だけ立つ) |
| `PathElementDef.Ident` | 機器の入出口識別記号 | **バイト値**(`PELM.Ci` / `PELM.Co`) | 該当端子が無ければ `pelmci`/`pelmco` が入力エラーを出す |

**添字で持つものはありません**。SYSPTH は「順序が意味を持つリスト」を
そのままグラフに写すセクションなので、`MPATH.Plist` / `PLIST.Pelm` の
並び順が経路の上下流そのものになります(`DTO のエントリ順序 = 流れの向き`)。

# セクション順の暗黙依存

buildPath は `Compnt`(SYSCMP)と `Schdl`(SCHNM/SCHTB)を名前解決に使うため、
**SYSCMP と SYSPTH の順序を入れ替えることはできません**。加えて
`Elmalloc`(SYSCMP 直後)が `COMPNT.Elouts` / `.Elins` を確保していないと
`pelmci`/`pelmco` が端子を割り当てられません。

# 生トークンを DTO に残さないための正規化

  - `<機器名>:<補助情報>` は `Name` と `Label` に分解して持ち、
    `PLIST.Name` は build 側で `Name + ":" + Label` として再構成する。
  - `<機器名>[<識別子>]` の識別子は C 版が `[` の**次の1文字**しか見ないので、
    DTO も1文字だけ持つ(`X[CD]` と `X[C]` は同じ、`X[` と `X` も同じ)。

# 既知の差異(C 版と DTO 経路)

  - **未定義の機器名**: C 版は `Errprint` を出してその要素を経路から落とすだけだが、
    Go 版は同じ文言を出して入力エラー(終了コード 1)で打ち切る(以前は panic していた)。
    C 版はその後 `Plist->pelm[0]` が空の末端経路を読むので、どのみち破綻する。
  - **`stv`(`/` の後ろの切替スケジュール名)の寿命**: C 版の `stv` は関数スコープの
    未初期化ポインタで、`/` を含むトークンが一度でも現れると以降のトークンでも
    非 NULL のまま(しかも上書きされたバッファを指す)になる。
    DTO は `/` を書いた要素にだけ `BatchSchedule` を持たせる
    (= C 版を `stv = NULL` で初期化し要素ごとにリセットした場合の挙動)。
  - **`ci`/`co` の引き継ぎ**: C 版の `ci`/`co` は関数スコープ変数で、
    `<機器名>:<補助情報>` 形式のときだけ**代入されない**ため直前の要素の値を
    引き継ぐ。この carry-over は build 側でループ変数として再現している
    (doc/library_api_design.md「値の引き継ぎは build の責務」)。
  - **`-sys` / `-f` の位置**: C 版は記述順に処理するので、`-f` を `>` ブロックより
    後ろに書くと、その `>` ブロック中のカロリーメータ(`[G]`)が拾う
    `Mpath.Fluid` が空になる。DTO は属性を先に確定させるためこの差が消える。
    実データ・書式仕様のどちらも `-sys` `-f` を先頭に書く。
  - **`[<流量比率>]` にスケジュール名を書いた場合**: C 版は `sscanf(s+1,"%[^)])",ss)`
    と `)` までを読む(`(` 用のコードのコピペと思われる)ため、
    `[Sched]` は `"Sched]"` という名前で検索され必ず失敗する。
    parse はこの C 版の挙動をそのまま再現する(`PathFlowSpec.Name` に `]` が残る)。
    DTO を手で組む場合は `PathFlowRef("Sched")` と書けば意図通りに動く。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// PathInput は SYSPTH セクション(システム経路)全体の入力を表す DTO。
//
// 内部モデルは `[]*MPATH` と、その部品である `[]*PLIST` / `[]*PELM`。
type PathInput struct {
	// Paths はシステム経路の定義。記述順が `[]*MPATH` の順序になる。
	//
	// 流体種別が `A`(空気・温湿度計算)の経路は、内部モデルでは
	// **温度経路と湿度経路の2本**になる(`plistcpy`)ので、
	// `len(Paths)` と `len(Mpath)` は一致しない。
	Paths []MainPathDef `json:"paths,omitempty"`
}

// MainPathDef は SYSPTH の1エントリ(`;` まで)= 1つのシステム経路を表す DTO。
//
// 内部モデルは MPATH。
type MainPathDef struct {
	// Name は経路名称。CONTL の `<経路名>=ON` や `<経路名>_control` で参照される。
	//
	// 内部フィールド: MPATH.Name
	Name string `json:"name"`

	// Sys は `-sys <システム分類>`。`A`:空調・暖房システム `D`:給湯システム。
	// **先頭1文字だけ**が使われる(C 版 `Mpath->sys = *ss`)。
	//
	// 内部フィールド: MPATH.Sys
	Sys string `json:"sys,omitempty"`

	// Fluid は `-f <流体種別>`。`W`:水系統 `A`:空気系統(温湿度) `a`:空気系統(温度のみ)。
	// **先頭1文字だけ**が使われる(C 版 `Mpath->fluid = *ss`)。
	//
	// `A` を指定すると buildPath が湿度経路(`Fluid` が `x`)を複製し、
	// 温度経路の `Fluid` は `a` に書き換わる。
	//
	// 内部フィールド: MPATH.Fluid / MPATH.Mpair
	Fluid string `json:"fluid,omitempty"`

	// Plists は `>` … `>` で囲まれた末端経路の並び。記述順が
	// `MPATH.Plist` の順序になり、分岐・合流の解き順に影響する。
	//
	// 内部フィールド: MPATH.Plist
	Plists []PathListDef `json:"plists,omitempty"`
}

// PathListDef は `>` から `>` までの末端経路を表す DTO。
//
// 内部モデルは PLIST。
type PathListDef struct {
	// Name は `name=<末端経路名>`。空なら buildPath が
	// `Path<セクション内の通し番号>` を割り当てる(番号は SYSPTH セクション全体で
	// 通し。C 版 `iPlist` と同じ)。SYSCMP の `-monitor <末端経路名>` から
	// 参照されるので、既定名に頼る場合は番号を数える必要がある。
	//
	// 内部フィールド: PLIST.Plistname
	Name string `json:"name,omitempty"`

	// Flow は `(<流量>)` 流量の計算に使用される係数 [kg/s]。
	// nil なら未指定(流量未知として `pflowstrct` が解く)。
	//
	// 内部フィールド: PLIST.Go
	Flow *PathFlowSpec `json:"flow,omitempty"`

	// Rate は `[<流量比率>]` 分岐先への流量分配比 [-]。
	// nil なら未指定。**非 nil であること自体**が
	// 「この経路系統は流量比率で解く」フラグ(`MPATH.Rate`)になる。
	//
	// 内部フィールド: PLIST.Rate / MPATH.Rate
	Rate *PathFlowSpec `json:"rate,omitempty"`

	// Elements は経路を流れる順に並べた機器。記述順が `PLIST.Pelm` の順序になり、
	// 隣り合う要素が `ELIN.Upo`(上流の出口)で結線される。
	//
	// 弁(`V`/`VT`)・カロリーメータ(`QMEAS`)・OM 用変風量制御(`OMVAV`)は
	// **PELM を作らない**(経路上の位置ではなく経路そのものに結び付く)。
	//
	// 内部フィールド: PLIST.Pelm
	Elements []PathElementDef `json:"elements,omitempty"`
}

// ------------------------------------------------------------------
// (<流量>) / [<流量比率>] の指定
// ------------------------------------------------------------------

// PathFlowKind は流量・流量比率の指定種別。
type PathFlowKind int

const (
	// PathFlowUnset は未指定。
	PathFlowUnset PathFlowKind = iota
	// PathFlowValue は数値による指定。
	PathFlowValue
	// PathFlowName は名前による指定(設定値スケジュール名、または `envptr` が
	// 解決する定数・内部変数名)。
	PathFlowName
)

// PathFlowSpec は `(<流量>)` / `[<流量比率>]` の指定内容。
//
// 入力ファイルではこの位置に「数値」「設定値スケジュール名」「内部変数名」の
// いずれもが書けるため、DTO では種別を明示して保持する。
// スケジュール名は**名前のまま**保持し、buildPath が SCHDL を引いて
// `&SCHDL.Val[j]` に解決する(DTO 自身はポインタを持たない)。
type PathFlowSpec struct {
	Kind PathFlowKind `json:"kind,omitempty"`
	// Value は Kind == PathFlowValue のときの固定値。
	Value float64 `json:"value,omitempty"`
	// Name は Kind == PathFlowName のときのスケジュール名または内部変数名。
	Name string `json:"name,omitempty"`
}

// PathFlowConst は固定値 v による流量(比率)指定を返す。
func PathFlowConst(v float64) *PathFlowSpec {
	return &PathFlowSpec{Kind: PathFlowValue, Value: v}
}

// PathFlowRef はスケジュール名(または内部変数名)による流量(比率)指定を返す。
func PathFlowRef(name string) *PathFlowSpec {
	return &PathFlowSpec{Kind: PathFlowName, Name: name}
}

// ------------------------------------------------------------------
// 経路要素
// ------------------------------------------------------------------

// PathElementDef は末端経路に並ぶ1つの経路要素(機器)を表す DTO。
//
// テキストでは次の4通りの書き方がある。
//
//	Boiler1              …… Name のみ
//	HeatExchanger[H]     …… Name + Ident(複数経路にまたがる機器の経路識別)
//	Tank1/TankSchedule   …… Name + BatchSchedule(蓄熱槽のバッチ運転)
//	Pump1:main           …… Name + Label(末端経路に別名を与える)
//
// C 版は `/` → `:` → `[` の順に切り出すので、`:` と `[` は排他
// (`A[C]:x` は `:` 形式として解釈され `[C]` は名前の一部になる)。
//
// 内部モデルは PELM。ただし弁・カロリーメータ・OMVAV は PELM を作らない。
type PathElementDef struct {
	// Name は SYSCMP で定義した機器名。
	//
	// 内部フィールド: PELM.Cmp(FindComponent で解決)
	Name string `json:"name"`

	// Ident は `<機器名>[<識別子>]` の経路識別子(1文字)。空なら未指定。
	// 熱交換器の `H`/`C`、蓄熱槽の `C`/`D`、全熱交換器の `E`/`O`、
	// カロリーメータの `G`/`H`/`C` など。
	//
	// 内部フィールド: PELM.Ci / PELM.Co
	Ident string `json:"ident,omitempty"`

	// BatchSchedule は `<機器名>/<切替スケジュール名>` の切替スケジュール名。
	// 蓄熱槽のバッチ運転制御に使う。
	//
	// **nil(`/` を書いていない)と空文字列を指すポインタ(`Tank/` と書いた)を
	// 区別する**。後者は C 版でも `PLIST.Batch` だけが立ち、
	// スケジュール検索は失敗する。
	//
	// 内部フィールド: PLIST.Batch / STANK.Batchcon[i]
	BatchSchedule *string `json:"batchSchedule,omitempty"`

	// Label は `<機器名>:<補助情報>` の `:` より後ろ。
	// この形式で書くと末端経路に `<機器名>:<補助情報>` という名前が付き、
	// CONTL から `<その名前>` `<その名前>_control` `<その名前>_G` で参照できる
	// (`pathvptr`)。
	//
	// **nil(`:` を書いていない)と空文字列を指すポインタ(`Pump1:` と書いた)を
	// 区別する**。非 nil のときは C 版と同じく `PELM.Ci`/`PELM.Co` が
	// 直前の要素の値を引き継ぐ。
	//
	// 内部フィールド: PLIST.Name
	Label *string `json:"label,omitempty"`
}
