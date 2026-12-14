/*
dto_contl.go (CONTL セクションの DTO)

CONTL セクション(制御・スケジュール設定式)の入力を、テキスト形式に依存しない
Go の値として表現します。

	CONTL
	    HeatPath=HeatingSchedule ;
	    if (LivingRoom_FloorPanel_Ts < 25) FloorHeatingPath=ON ;
	    LOAD -e Boiler Boiler_Tout=45 ;
	    LOAD:H Boiler_Tout=Tbo ;
	    TVALV HotValv -init 0.5 -Tout Tdhw ;
	*

`;` で区切られた1エントリが1つの CONTL(制御ロジック)に対応します。
対応する内部モデルは CONTL / CTLIF / CTLST (control.go)。
DTO は lift で Building の制御(Control)になり、buildContl (escntldat.go) が Building から
内部モデルを構築します(DTO は読みません。条件式だけは名前の形の ContlCond にして buildContlCond に渡します)。
下の表の DTO のフィールドは Control の対応するフィールド(参照は名前に戻したもの)と読み替えてください。

# buildContl が持つ名前解決

制御式の左辺・右辺に書ける名前は `ctlvptr` (escntllb_s.go) が解決します。
解決先は次の6つの名前空間で、**すべて内部構造体フィールドへのポインタ**を作ります
(SYSCMP の機器カタログのように「添字」で持つものはありません)。

| DTO のフィールド | 参照先の名前空間 | 解決結果の持ち方 | 見つからないとき |
|---|---|---|---|
| `ContlSet.Lft` / `.Rgt`, `ContlCond.Lft1` / `.Lft2` / `.Rgt` | SCHDL 設定値(`Schdl.Sch`) | `&Schdl.Val[i]` へのポインタ | 次の名前空間へ |
| 同上 | SCHDL 切替(`Schdl.Scw`) | `&Schdl.Isw[i]` へのポインタ | 次の名前空間へ |
| 同上 | WDAT(`Ta` `xa` `RHa` `ha` `Twsup` `Ihol`) | `&Wd.T` などへのポインタ | 次の名前空間へ |
| 同上 | EXSF 方位・傾斜面(`<方位名>_Idre` など) | `&EXSF.Idre` などへのポインタ | 次の名前空間へ |
| 同上 | MPATH / PLIST 経路(`<経路名>` `<経路名>_control` `<末端経路名>_G`) | `&MPATH.Control` などへのポインタ + 経路自身のポインタ(`CTLST.Path`) | 次の名前空間へ |
| 同上 | VCFILE / COMPNT(機器の出口温湿度・内部変数) | `&ELOUT.Sysv` などへのポインタ | **フォールバック不可**。`Eprint("<kynameptr>")` を出し **nil ポインタが入る** |
| `ContlSet.LoadComp`(`-e`) | COMPNT | **ポインタ**(`loadptr` の `loadcmp` 引数) | フォールバック可。C 版は直前の値を保持する(下記「既知の差異」) |
| `ContlLoad.Switch`(`LOAD:<名>`) | SCHDL 切替(`Schdl.Scw`) | `&Schdl.Isw[i]` へのポインタ | フォールバック不可。`Eprint("<Contrldata>")` を出し `LOAD` 指定そのものが無効になる |
| `ContlValv.Name`(`TVALV`) | COMPNT | **ポインタ**(`COMPNT.Eqp.(*VALV)`) | フォールバック不可。`Eprint("<CONTRL>")` の後 nil 参照で panic する(C 版は NULL 参照の未定義動作) |
| `ContlValv.Init` / `.Tout` | SCHDL 設定値 → `envptr`(定数・内部変数名) | `&Schdl.Val[k]` または `envptr` の戻り値 | `envptr` 側の既定動作に従う |

**設定式の左辺(代入先)は制御用の設定値・切替状態に限ります**(C 版との意図的な相違)。
経路・機器の運転切替(`<名前>` / `_control`)、冷暖切替(`_chmode`)、弁開度
(`<弁名>` / `_value`)、`LOAD` 指定時の負荷計算設定値(`<機器名>_Tout` 等、
`<室名>_Tr` / `_Tot` / `_RH` / `_xr` / `_Tdp`)以外は、名前が解決できても
`buildContl` が `<Contrldata>` を出して設定式を捨てます(一覧と理由は control.go の CTLST)。
条件式・右辺には上表のどの名前空間の名前も書けます。

**名前解決に失敗したときポインタが nil のまま内部モデルに入る**のが CONTL の特徴です。
C 版が素のポインタ代入で NULL を入れるのと同じ挙動で、実行時 `contrlif()` は
比較演算子が `==`/`!=` 以外なら NULL を参照しないため、そのまま動きます。
Go 版は型アサーションをカンマ OK 形式で書いてこれを再現しています(escntldat.go 参照)。

# セクション順の暗黙依存

CONTL は `Compnt`(SYSCMP) と `Mpath`(SYSPTH) を名前解決に使うため、
**SYSCMP・SYSPTH の後に読まれる必要があります**。加えて `TVALV` は
`VALV.Plist`(SYSPTH で結線される末端経路)を辿るので、SYSPTH が
`Roomelm` まで終わっていることが前提です。

# 生トークンを DTO に残さないための正規化

`LOAD:<切替スケジュール名>` の名前解決に失敗したときの診断メッセージは、
C 版が入力トークンそのもの(`s`)を出すのに対し、DTO 経路では
`"LOAD:" + Switch` を再構成して出します。`LOADX:H` のような
「`LOAD` で始まるが 5 文字目が `:` ではない」不正トークンでのみ文字列が食い違います
(ROOM で確立した「診断メッセージが生トークンに依存する箇所は置き換える」の適用)。

# 既知の差異(C 版・旧 Go 版と DTO 経路)

  - `-e <機器名>` を1つのエントリに複数書き、かつ**後ろの名前が解決できない**場合、
    C 版は直前に解決できた機器を保持するが DTO 経路は nil になる。
    DTO は最後の `-e` の名前だけを持つため。実データ・書式仕様のどちらにも
    複数 `-e` の例は無い。
  - `LOAD` を書いたが同じエントリに `=` が無い場合、DTO はその `LOAD` を捨てる。
    C 版でも設定式に反映されないが、`LOAD:<未定義名>` の入力エラー診断だけは出る。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// ContlInput は CONTL セクション全体の入力を表す DTO。
//
// 内部モデルは `[]*CONTL` と、その部品である `[]*CTLIF` / `[]*CTLST`。
type ContlInput struct {
	// Controls は制御ロジックの定義。記述順が `[]*CONTL` の順序になる。
	// 実行時は Contlschdlr が先頭から順に評価するため**順序に意味がある**。
	Controls []ContlDef `json:"controls,omitempty"`
}

// ContlDef は CONTL の1エントリ(`;` まで)を表す DTO。
//
// テキストでは `if (...) AND (...) OR (...) LOAD -e <機器> <左辺>=<右辺> ;`
// のように条件節と設定式が1行に並ぶ。DTO では節の種類ごとにフィールドを分ける。
type ContlDef struct {
	// If は `if (<条件式>)`。1エントリに1つ。
	//
	// 内部フィールド: CONTL.Cif (と CONTL.Type='c')
	If *ContlCond `json:"if,omitempty"`

	// And は `AND (<条件式>)`。**最大2つ**まで意味を持ち、
	// 1つ目が CONTL.AndCif、2つ目が CONTL.AndAndCif になる
	// (3つ目以降は C 版と同じく AndAndCif を上書きする)。
	//
	// 内部フィールド: CONTL.AndCif / CONTL.AndAndCif
	And []ContlCond `json:"and,omitempty"`

	// Or は `OR (<条件式>)`。1エントリに1つ。
	//
	// 内部フィールド: CONTL.OrCif
	Or *ContlCond `json:"or,omitempty"`

	// Sets は `<左辺>=<右辺>` の設定式。
	//
	// 内部モデル(CTLST)は**1エントリに1つしか無い**ので、
	// 2つ以上書くと後の設定式が前を上書きする(C 版と同じ)。
	// 実データ・書式仕様のどちらにも複数の設定式を書く例は無いが、
	// `LOAD` の消費規則を正しく表すためリストで持つ。
	//
	// 内部フィールド: CONTL.Cst
	Sets []ContlSet `json:"sets,omitempty"`

	// Valv は `TVALV <弁名> [-init <初期開度>] [-Tout <出口温度>]`。
	//
	// **これを持つエントリは CONTL を作らない**(C 版が `Contl--; Ctlst--;` で
	// エントリを捨てるのと同じ)。温調弁 VALV の設定だけを行う。
	Valv *ContlValv `json:"valv,omitempty"`
}

// ContlCond は `if` / `AND` / `OR` の括弧内に書く条件式
// `<左辺1>[-<左辺2>] <比較演算子> <右辺>` を表す DTO。
//
// 内部モデルは CTLIF。
//
// 字句解釈は C 版の `sscanf(s, "%s %s %s", lft, op, rgt)` と等価で、
// **括弧の内側の空白の数・位置には依存しない**(`if ( A > B )` も
// `if (A > B)` と同じに読む)。3要素に分解できない `if (A>B)` のような入力は
// C 版が未初期化バッファを読むのに合わせ、足りない要素を空文字列にする
// (実測で C 版のバッファは 0 埋めだった。escntldat.go の parseContlCond 参照)。
//
// **全フィールドが空(ゼロ値)の ContlCond は「条件式が空だった」ことを表す**
// 特別な値で、buildContlCond は CTLIF を既定値のまま
// (Type=' ' Op=' ' Nlft=0)にして何も解決しない(`isEmpty` 参照)。
type ContlCond struct {
	// Lft1 は左辺の1つ目の変数名。
	//
	// 内部フィールド: CTLIF.Lft1 / CTLIF.Type / CTLIF.Nlft
	Lft1 string `json:"lft1"`

	// Lft2 は左辺の2つ目の変数名。`A-B` と書いたときの `B`。
	// **nil は「`-` が書かれていない」ことを表す**(1変数の条件式)。
	// 空文字列を指す非 nil ポインタは `A-` のような不正入力に対応し、
	// C 版と同じく名前解決に失敗して `Eprint("<ctifdecode>")` を出す。
	//
	// 内部フィールド: CTLIF.Lft2 / CTLIF.Nlft(2 になる)
	Lft2 *string `json:"lft2,omitempty"`

	// Op は比較演算子。`>` `>=` `<` `<=` `==` `!=` のいずれか。
	// それ以外は `Errprint("<ctifdecode>")` を出し CTLIF.Op が ' ' のままになる。
	//
	// 内部フィールド: CTLIF.Op
	Op string `json:"op"`

	// Rgt は右辺。数値定数・`ON`/`OFF`/`COOL`/`HEAT`・`'<1文字>'`・
	// スケジュール名・システム変数名のいずれか(解決は ctlrgtptr)。
	//
	// 内部フィールド: CTLIF.Rgt
	Rgt string `json:"rgt"`
}

// ContlSet は `<左辺>=<右辺>` の設定式を表す DTO。
//
// 内部モデルは CTLST。
type ContlSet struct {
	// Load は**この設定式の直前に書かれた** `LOAD` 系トークン。
	// nil なら通常のシステム変数への代入(`ctlvptr` で左辺を解決)、
	// 非 nil なら負荷計算を行う機器の設定値への代入(`loadptr` で左辺を解決)になる。
	//
	// C 版の `load` はエントリの先頭で NULL に戻り、設定式1つで消費される。
	// DTO ではその「消費」を、設定式ごとに Load を持たせることで表す。
	Load *ContlLoad `json:"load,omitempty"`

	// LoadComp は**この設定式の直前に書かれた** `-e <機器名>`。
	// 負荷計算の対象機器(VAV/OMVAV など、負荷を監視する側の機器)の名前。
	// `Load` が nil のときは意味を持たない。
	//
	// C 版の `loadcmp` は `LOAD` トークンで NULL に戻るので、
	// `-e` は必ず `LOAD` より後ろに書く。
	//
	// 内部フィールド: loadptr の loadcmp 引数
	// (ELOUT.Eldobj / ELOUT.Emonitr の結線、ROOM.VAVcontrl、RDPNL.OMvav)
	LoadComp string `json:"loadComp,omitempty"`

	// Lft は左辺の変数名(`=` の前)。
	//
	// 内部フィールド: CTLST.Lft / CTLST.Type / CTLST.Path (CTLPATH)
	Lft string `json:"lft"`

	// Rgt は右辺(`=` の後)。ContlCond.Rgt と同じ書式。
	//
	// 内部フィールド: CTLST.Rgt
	Rgt string `json:"rgt"`
}

// ContlLoad は `LOAD` / `LOAD:H` / `LOAD:C` / `LOAD:<切替スケジュール名>` を表す DTO。
//
// 負荷計算を行う機器(ボイラ・冷凍機・仮想空調機・配管・放射パネル・室)に対して
// 「設定値」を与えるモードの指定。
type ContlLoad struct {
	// Switch は `LOAD:` の後ろに書かれた文字列。
	//
	//	nil    … `LOAD` 単独(`:` 無し)。冷暖房負荷 HEATCOOL_LOAD ('L')。
	//	"H"    … 加熱負荷 HEATING_LOAD ('H')
	//	"C"    … 冷却負荷 COOLING_LOAD ('C')
	//	その他 … 切替スケジュール名。`Schdl.Isw[i]` を毎時参照する
	//
	// **presence(`:` が書かれたかどうか)が意味を持つ**ので `*string` にしている
	// (`LOAD` と `LOAD:` は C 版でも挙動が違う。前者は HEATCOOL_LOAD、
	// 後者は空名のスケジュール検索に失敗して LOAD 指定が無効になる)。
	Switch *string `json:"switch,omitempty"`
}

// ContlValv は `TVALV <弁名> [-init <初期開度>] [-Tout <出口温度設定>]` を表す DTO。
//
// 温調弁(三方弁として動作する2つの2方弁のペア)の初期開度と目標温度を設定する。
// 内部モデルは VALV (mcvalv.go)。CONTL のエントリとしては何も生成しない。
type ContlValv struct {
	// Name は温調弁の機器名(SYSCMP で `-type VT` として定義したもの)。
	//
	// 内部フィールド: COMPNT.Eqp.(*VALV)(と VALV.Org=true)
	Name string `json:"name"`

	// Init は `-init <初期開度>` の値。設定値スケジュール名または
	// 定数・内部変数名(`envptr` が解決する)。空なら未指定。
	//
	// 内部フィールド: VALV.Xinit
	Init string `json:"init,omitempty"`

	// Tout は `-Tout <出口温度設定>` の値。Init と同じ書式。空なら未指定。
	// 指定すると監視対象(VALV.Mon/Tout/MGo)の結線も行われる。
	//
	// 内部フィールド: VALV.Tset / VALV.Mon / VALV.Tout / VALV.MGo / PLIST.Go
	Tout string `json:"tout,omitempty"`
}
