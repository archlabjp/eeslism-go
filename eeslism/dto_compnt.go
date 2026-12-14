/*
dto_compnt.go (SYSCMP セクションの DTO)

SYSCMP セクション(システム構成要素)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/SYSCMP.md を参照。

	SYSCMP
	    Boiler  -c testboi ;
	    Tank    -c testtank -env Ta -Tinit 20 ;
	    _OA     -type FLI -V t=Ta x=xa * ;
	    (HotValv ColdValv) -type V ;
	    LivingRoom -Nin 3 ;
	*

1エントリが1つの機器(COMPNT)に対応します。ただし例外が2つあります。

  - `(<弁1> <弁2>)` の三方弁記法は **2 つの COMPNT** を作る(`PairName` 参照)
  - 室・放射パネルなど**組込みシステム要素と同名**のエントリは新しい COMPNT を
    作らず、既存の COMPNT に対する追記になる(`-Nin` による給気口数の指定)

対応する内部モデルは COMPNT (eepath.go)。DTO は lift で Building の要素(Component・室の
Room.SupplyAirInlets)になり、buildCompo (eecmpdat_s.go) が Building から COMPNT を構築する(DTO は読まない)。
下の表の DTO のフィールドは Component の対応するフィールド(参照は名前に戻したもの)と読み替える。

# buildCompo が持つ3方向の名前解決

| 参照 | 解決先 | 解決結果の持ち方 | 見つからないとき |
|---|---|---|---|
| `Catalog`(`-c`) → 機器カタログ | `EQCAT.*ca` の各リスト | **添字**(`COMPNT.Ncat`)+ 機器種別 | フォールバック不可。`Eprint` で入力エラーを出し `Eqptype` は未設定のまま |
| `Name` → 組込みシステム要素(室) | `Rmvls.Room` 由来の既存 `COMPNT` | **ポインタ**(`COMPNT.Eqp`) | フォールバック可。「新しい機器の定義」として扱う |
| `Type`(`-type`) → 機器種別ごとの実体リスト | `EQSYS.Cnvrg` / `Flin` / `Hcload` / `Valv` / `Qmeas` | **添字**(`COMPNT.Neqp` = 追加後の位置) | フォールバック不可。未知の種別は `Eprint` |

添字で持つものは「リストに載せた順番」が意味を持つので、
**DTO のエントリ順序を変えると内部モデルが変わります**。

一方 `-env` `-room` `-exs` `-hcc` `-pfloor` `-control` `-monitor` は
buildCompo では解決せず、名前のまま `COMPNT` に載せて後段
(`Elmalloc` や各機器の `*int` 関数)が解決します。
DTO も同じく名前の文字列で持ちます。

# 同じキーを複数回書いた場合

DTO は各キーを1つの値として持つため**後勝ち**になります。
C 版もほとんどのキーは後勝ちですが、`-c` だけは書いた回数だけ
`EQSYS` に機器実体が確保されるという副作用があります
(そのような入力は不正で、実データにも書式仕様にも現れません)。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// CompntInput は SYSCMP セクション(システム構成要素)全体の入力を表す DTO。
//
// 内部モデルは `[]*COMPNT` と、`EQSYS` の機器種別ごとのリスト。
type CompntInput struct {
	// Components は機器の定義。記述順が `COMPNT` リストの順序になる
	// (組込みシステム要素 `_CW` `_OA`・室・放射パネルの**後ろ**に並ぶ)。
	Components []CompntDef `json:"components,omitempty"`
}

// CompntDef は SYSCMP の1エントリ(`;` まで)を表す DTO。
//
// 数値項目は `*float64` / `*int`(nil=未指定)。
// 既定値・番兵値(FNAN)の適用は buildCompo が行う。
type CompntDef struct {
	// Name は機器名。組込みシステム要素(`_CW` `_OA`)や室と同じ名前を書くと、
	// 新しい機器を作らずそちらへの追記になる。
	//
	// 内部フィールド: COMPNT.Name
	Name string `json:"name"`

	// PairName は三方弁記法 `(<弁1> <弁2>)` の**2つ目**の弁の名前。
	// 空でなければこのエントリは 2 つの COMPNT を作り、
	// 互いを `COMPNT.Valvcmp` で参照し合う二方弁のペアになる
	// (`Name` が開くと `PairName` が閉じる)。
	//
	// このとき **`Type` 以外の設定はすべて2つ目の弁に適用される**
	// (C 版 eecmpdat_s.c と同じ)。`Type` だけは両方に設定される。
	//
	// 内部フィールド: COMPNT.Valvcmp
	PairName string `json:"pairName,omitempty"`

	// Catalog は `-c <カタログ名>` EQPCAT で定義した機器カタログの**名前**。
	// buildCompo が `EQCAT` の全リストを走査して機器種別・カタログ添字
	// (`COMPNT.Ncat`)・入出力ポート数を決め、`EQSYS` に機器実体を追加する。
	//
	// 内部フィールド: COMPNT.Ncat / Neqp / Eqptype / Nin / Nout / Idi / Ido
	Catalog string `json:"catalog,omitempty"`

	// Type は `-type <種類>` カタログを持たない要素の種別。
	// `B`/`BA`:分岐 `C`/`CA`:合流 `V`:弁 `VT`:温調弁 `FLI`:流入境界条件
	// `HCLD`/`HCLDW`/`RMAC`/`RMACD`:仮想空調機 `QMEAS`:カロリーメータ。
	//
	// 内部フィールド: COMPNT.Eqptype
	Type string `json:"type,omitempty"`

	// Nin は `-Nin <合流数>` 入口(合流)の数。
	//
	// **室と同名のエントリに書いた場合は意味が変わり**、室の給気口数
	// (`ROOM.Nasup`)の指定になる(室の COMPNT の Nin は 2*Nasup 加算される)。
	//
	// 内部フィールド: COMPNT.Nin / COMPNT.Idi(または ROOM.Nasup / ROOM.Arsp)
	Nin *int `json:"nin,omitempty"`

	// Nout は `-Nout <分岐数>` 出口(分岐)の数。
	//
	// 内部フィールド: COMPNT.Nout / COMPNT.Ido
	Nout *int `json:"nout,omitempty"`

	// InPorts は `-in <識別記号>…` 入口の並び。
	//
	// 個数が `COMPNT.Nin` に、各トークンの**先頭1文字**が `COMPNT.Idi[i]` に
	// なる(C 版 eecmpdat_s.c の `idi[Ni] = *s` と同じ)。
	//
	// 注意: C 版はこの並びを「次の `-` キーが現れた時点」で確定させるため、
	// `-in` が `;` の直前にあると個数が反映されない。parse はこの挙動を
	// そのまま再現しており、確定しなかった場合は nil のままになる。
	//
	// 内部フィールド: COMPNT.Nin / COMPNT.Idi
	InPorts []string `json:"inPorts,omitempty"`

	// OutPorts は `-out <識別記号>…` 出口の並び。InPorts と同じ扱い。
	// 分岐要素(`Type` が `B`/`BA`)ではこの個数が `COMPNT.Nivar` にもなる。
	//
	// 内部フィールド: COMPNT.Nout / COMPNT.Ido / COMPNT.Nivar
	OutPorts []string `json:"outPorts,omitempty"`

	// Length は `-L <配管長>` 配管・ダクト長 [m]。
	// 指定すると `COMPNT.Nivar` が 1 になる。
	//
	// 内部フィールド: COMPNT.Ivparm / COMPNT.Nivar
	Length *float64 `json:"length,omitempty"`

	// Env は `-env <周囲温度>` 機器周囲の温度条件の**名前**
	// (定数・スケジュール名・内部変数名)。解決は後段の各機器 `*int` 関数。
	//
	// 内部フィールド: COMPNT.Envname
	Env string `json:"env,omitempty"`

	// Room は `-room <室名>` 機器設置室の**名前**。
	// `-roomheff <室名> <効率>` でも同じフィールドに入る。
	//
	// 内部フィールド: COMPNT.Roomname
	Room string `json:"room,omitempty"`

	// RoomHeatEff は `-roomheff <室名> <効率>` の効率 [-]
	// (ボイラ室内置き時の室内供給熱量率)。
	// **室名と対で意味を持つ**ので、これを設定するときは Room も設定する。
	//
	// 内部フィールド: COMPNT.Eqpeff
	RoomHeatEff *float64 `json:"roomHeatEff,omitempty"`

	// Exs は `-exs <方位名>` EXSRF で定義した方位・傾斜面の**名前**
	// (太陽熱集熱器・太陽電池・太陽電池駆動ポンプ用)。
	//
	// 内部フィールド: COMPNT.Exsname
	Exs string `json:"exs,omitempty"`

	// Params は `-V <…> *` / `-S <…> *` の中身のトークン列(末尾の `*` は含まない)。
	//
	// 中身の文法は機器種別ごとに異なり(`FLI` なら `t=` `x=`、
	// `RMAC`/`RMACD` なら `Qh=` `COPc=` …)、`Flinit` や `Rmacdata` などが
	// 後段で別途解釈するため、DTO はトークン列のまま持つ。
	//
	// 内部フィールド: COMPNT.Params(トークン列のまま。読み出しは COMPNT.tparmTokens)
	Params []string `json:"params,omitempty"`

	// TInit は `-Tinit <温度>` または `-Tinit (<温度1> … <温度n>)` の
	// トークン列(蓄熱槽・電気蓄熱暖房器の初期温度)。
	// 括弧形式では `(` `)` を含むトークンがそのまま入る。
	//
	// C 版では `Params` と**同じ tparm 欄を共有する**ので、両方指定した場合は
	// TInit が勝つ(C 版は記述順で後勝ち。両方書く入力は不正)。
	//
	// 内部フィールド: COMPNT.TInit(トークン列のまま。読み出しは COMPNT.tparmTokens)
	TInit []string `json:"tinit,omitempty"`

	// HccName は `-hcc <熱交換器名>` VWV 制御の制御対象熱交換器の**名前**。
	//
	// 内部フィールド: COMPNT.Hccname
	HccName string `json:"hcc,omitempty"`

	// PanelName は `-pfloor <パネル名>` VWV 制御の制御対象床暖房パネルの**名前**。
	//
	// 内部フィールド: COMPNT.Rdpnlname
	PanelName string `json:"pfloor,omitempty"`

	// Wet は `-wet` 冷却コイルで出口相対湿度一定の仮定で除湿計算を行う。
	//
	// 内部フィールド: COMPNT.Wetparm(true)と COMPNT.Ivparm(既定 90.0[%])
	Wet bool `json:"wet,omitempty"`

	// WetRHout は `-wet <相対湿度>` の出口相対湿度 [%]。nil なら 90.0。
	//
	// 内部フィールド: COMPNT.Ivparm
	WetRHout *float64 `json:"wetRHout,omitempty"`

	// Control は `-control <機器名>` 集熱器が直列接続の場合に
	// 流れ方向に並べる要素名。
	//
	// 内部フィールド: COMPNT.Omparm
	Control string `json:"control,omitempty"`

	// Monitor は `-monitor <Plist名>` 弁の流量比率制御で観測対象とする
	// 末端経路の**名前**。三方弁ペアの相方にも同じ値が入る。
	//
	// 内部フィールド: COMPNT.MonPlistName
	Monitor string `json:"monitor,omitempty"`

	// PCMWeight は `-PCMweight <重量>` 電気蓄熱暖房器の潜熱蓄熱材重量 [kg]。
	// nil なら FNAN。
	//
	// 内部フィールド: COMPNT.MPCM
	PCMWeight *float64 `json:"pcmWeight,omitempty"`

	// Ac は `Ac=<面積>` 集熱器面積 [m2]。カタログ値を上書きする。nil なら FNAN。
	// テキストでは `Ac=3.0` と `Ac-3.0` のどちらでも書ける。
	//
	// 内部フィールド: COMPNT.Ac
	Ac *float64 `json:"ac,omitempty"`

	// PVcap は `PVcap=<容量>` 太陽電池の設置容量 [W]。nil なら FNAN。
	//
	// 内部フィールド: COMPNT.PVcap
	PVcap *float64 `json:"pvcap,omitempty"`

	// Area は `Area=<面積>` 太陽電池のアレイ面積 [m2]。nil なら FNAN。
	//
	// 内部フィールド: COMPNT.Area
	Area *float64 `json:"area,omitempty"`
}
