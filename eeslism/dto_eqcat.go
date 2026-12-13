/*
dto_eqcat.go (EQPCAT セクションの DTO)

EQPCAT セクション(設備機器カタログ)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/EQPCAT.md を参照。

	EQPCAT
	    HCC   coil1  et=0.5 eh=0.3 ;
	    BOI   boi1   Qo=5000 eff=0.85 ;
	    STANK tank1  Vol=0.3 KAside=2.0 KAtop=1.0 KAbtm=1.0
	                 -S N=5 C:1-5 D:5-1 * ;
	*

行頭の機器種別キーワード(`HCC` `BOI` `COL` …)が「どの機器のカタログか」を決め、
続くトークンが `;` までその1件の内容になります。DTO はこの構造を写して
**機器種別ごとのスライス**を持ちます。スライス内の順序がそのまま内部モデル
`EQCAT.Hccca` などの順序(= `COMPNT.Ncat` が指す添字)になります。

対応する内部モデルは EQCAT (eqptyp.go)。変換は buildEqcat (mceqcadat.go) が行う。

# 参照カタログ(外部 .efl ファイル)の与え方

EQPCAT の読み込みは、入力ファイルとは別に **固定名の .efl ファイルを 2 つ**
参照します。

  - `reflist.efl` …… 標準圧縮機特性。REFA の `c=<圧縮機タイプ>` が名前で引く
  - `pumpfanlst.efl` …… ポンプ・ファンの部分負荷特性。PUMP/FAN の `type=<種別>` が引く

いずれも**ファイル名が固定で内容が全セクション共通**なので、PCM の物性値テーブルの
ような `fs.FS` 注入ではなく、WALL の材料カタログ(`parseWbmlist`)と同じ
**「内容を parse して DTO の値で build に渡す」**形にしてあります
(doc/library_api_design.md「外部ファイル依存は2パターンある」の①②の使い分け)。

	buildEqcat(liftedEqcat(in, compressors, curves), nil, nil, Eqcat, ferr)

さらに `EqcatInput.Compressors` / `EqcatInput.PumpFanCurves` に同じ型のリストを
持たせてあるので、**カタログファイルが1つも無くても DTO だけで機器カタログを
定義できます**。

	buildEqcat(liftedEqcat(in, nil, nil), nil, nil, Eqcat, ferr)   // ファイルシステムに一切触れない

同名なら DTO 内蔵のカタログが優先されます(WALL の `WallInput.Materials` と同じ)。

# 未指定の表現

数値項目はすべて `*float64` / `*int`(nil=未指定)です。
C 版は未入力を番兵値 FNAN(-999) / INAN で表し、後段の `*int` 系関数
(`Collint` `Stheatint` `Desiint` など)がそれを検出して入力チェックの警告を
出すという作りなので、**番兵値の代入は buildEqcat の仕事**にしてあります。

なお C 版は「カタログ名トークンを読んだ時点」で既定値を流し込むため、
名前トークンの無いエントリ(`HCC ;` のような不正入力)では既定値が適用されません。
buildEqcat は `Name != ""` を「名前トークンがあった」の判定に使ってこれを再現します。

# 派生量は DTO に出さない

次のものは DTO に持たず build 以降で計算します。

  - `PVCA.A` / `PVCA.B`(`InstallType=` から決まる設置方式別のアレイ温度計算係数)
  - `COLLCA.Ko`(= b1/Fd。`Collint` が計算)
  - `REFACA.rfc` / `PUMPCA.pfcmp`(名前解決の結果)

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// EqcatInput は EQPCAT セクション(設備機器カタログ)全体の入力を表す DTO。
//
// 内部モデルは `EQCAT`。機器種別ごとのスライスの順序が
// `EQCAT.Hccca` などの順序(= `COMPNT.Ncat`)に一致する。
type EqcatInput struct {
	// ------------------------------------------------------------------
	// 参照カタログ(DTO 内蔵。テキスト経路では空で、.efl から読まれる)
	// ------------------------------------------------------------------

	// Compressors は標準圧縮機特性のカタログ。省略可。
	// テキスト経路では `reflist.efl` の内容が buildEqcat の引数として渡される。
	// ここに置いたものは引数のカタログより**前**に並ぶ(= 同名なら優先される)。
	//
	// 内部フィールド: EQCAT.Rfcmp
	Compressors []RefCompressorSpec `json:"compressors,omitempty"`

	// PumpFanCurves はポンプ・ファンの部分負荷特性のカタログ。省略可。
	// テキスト経路では `pumpfanlst.efl` の内容が buildEqcat の引数として渡される。
	//
	// 内部フィールド: EQCAT.Pfcmp
	PumpFanCurves []PumpFanCurveSpec `json:"pumpFanCurves,omitempty"`

	// ------------------------------------------------------------------
	// 機器種別ごとのカタログ定義(記述順がそのまま内部モデルの順序)
	// ------------------------------------------------------------------

	// Coils は `HCC` 冷温水コイル。内部フィールド: EQCAT.Hccca
	Coils []HccCatDef `json:"hcc,omitempty"`

	// Boilers は `BOI` ボイラ。内部フィールド: EQCAT.Boica
	Boilers []BoiCatDef `json:"boi,omitempty"`

	// Collectors は `COL` / `ACOL` 太陽熱集熱器。内部フィールド: EQCAT.Collca
	Collectors []CollCatDef `json:"col,omitempty"`

	// PVs は `PV` 太陽電池。内部フィールド: EQCAT.PVca
	PVs []PVCatDef `json:"pv,omitempty"`

	// Refrigerators は `REFA` ヒートポンプ(圧縮式冷凍機)。内部フィールド: EQCAT.Refaca
	Refrigerators []RefaCatDef `json:"refa,omitempty"`

	// Pipes は `PIPE` / `DUCT` 配管・ダクト。内部フィールド: EQCAT.Pipeca
	Pipes []PipeCatDef `json:"pipe,omitempty"`

	// Tanks は `STANK` 蓄熱槽。内部フィールド: EQCAT.Stankca
	Tanks []StankCatDef `json:"stank,omitempty"`

	// HeatExchangers は `HEX` 熱交換器。内部フィールド: EQCAT.Hexca
	HeatExchangers []HexCatDef `json:"hex,omitempty"`

	// Pumps は `PUMP` / `FAN` ポンプ・ファン。内部フィールド: EQCAT.Pumpca
	Pumps []PumpCatDef `json:"pump,omitempty"`

	// Vavs は `VAV` / `VWV` 変風量・変流量ユニット。内部フィールド: EQCAT.Vavca
	Vavs []VavCatDef `json:"vav,omitempty"`

	// OMVavs は `OMVAV` / `OAVAV` OM ソーラー用風量制御。内部フィールド: EQCAT.OMvavca
	OMVavs []OMVavCatDef `json:"omvav,omitempty"`

	// StorageHeaters は `STHEAT` 電気蓄熱暖房器。内部フィールド: EQCAT.Stheatca
	StorageHeaters []StheatCatDef `json:"stheat,omitempty"`

	// TotalHeatExchangers は `THEX` 全熱交換器。内部フィールド: EQCAT.Thexca
	TotalHeatExchangers []ThexCatDef `json:"thex,omitempty"`

	// Desiccants は `DESICCANT` デシカント槽。内部フィールド: EQCAT.Desica
	Desiccants []DesiCatDef `json:"desiccant,omitempty"`

	// EvapCoolers は `EVPCOOLING` 気化冷却器。内部フィールド: EQCAT.Evacca
	EvapCoolers []EvacCatDef `json:"evpcooling,omitempty"`
}

// ----------------------------------------------------------------------
// 参照カタログ(.efl)
// ----------------------------------------------------------------------

// RefCompressorSpec は標準圧縮機特性1件(`reflist.efl` の1行)を表す DTO。
//
// 内部モデル RFCMP に対応する。書式仕様は format/reflist.md を参照。
// 1件は 19 個のトークン
// `<name> <cname> e0..e3 d0..d3 w0..w3 Teo0 Teo1 Tco0 Tco1 Meff` からなる。
type RefCompressorSpec struct {
	// Name は圧縮機の名称。内部フィールド: RFCMP.name
	Name string `json:"name"`

	// Type は圧縮機タイプ説明。**REFA の `c=<Type>` が引くキーはこちら**であって
	// Name ではない。内部フィールド: RFCMP.cname
	Type string `json:"type"`

	// E は蒸発器係数。内部フィールド: RFCMP.e
	E [4]float64 `json:"e"`

	// D は凝縮器係数。内部フィールド: RFCMP.d
	D [4]float64 `json:"d"`

	// W は軸動力係数。内部フィールド: RFCMP.w
	W [4]float64 `json:"w"`

	// TeoRange は蒸発温度範囲 [℃]。内部フィールド: RFCMP.Teo
	TeoRange [2]float64 `json:"teoRange"`

	// TcoRange は凝縮温度範囲 [℃]。内部フィールド: RFCMP.Tco
	TcoRange [2]float64 `json:"tcoRange"`

	// MotorEff はモーター効率 [-]。内部フィールド: RFCMP.Meff
	MotorEff float64 `json:"motorEff"`
}

// PumpFanCurveSpec はポンプ・ファンの部分負荷特性1件
// (`pumpfanlst.efl` の1エントリ)を表す DTO。
//
// 内部モデル PFCMP に対応する。
// `<PUMP|FAN> <タイプ> <係数…> ;` という書式。
type PumpFanCurveSpec struct {
	// Kind は `PUMP` か `FAN`。内部フィールド: PFCMP.pftype('P'/'F')
	Kind string `json:"kind"`

	// Type はポンプ・ファンのタイプ(`C` `Vv` `Vr` `Vd` `Vs` `Vp` など)。
	// PUMP/FAN カタログの `type=` と突き合わせるキー。
	//
	// 内部フィールド: PFCMP.Type
	Type string `json:"type"`

	// Coeff は部分負荷特性の近似式係数。内部フィールド: PFCMP.dblcoeff
	Coeff [5]float64 `json:"coeff"`
}

// ----------------------------------------------------------------------
// 機器種別ごとのカタログ定義
// ----------------------------------------------------------------------

// HccCatDef は `HCC` 冷温水コイル1件のカタログ定義。内部モデル HCCCA。
//
// 温度効率は `et=`(定格固定)か `KA=`(変動)のどちらかを与える。
type HccCatDef struct {
	// Name はカタログ名。内部フィールド: HCCCA.name
	Name string `json:"name"`

	// Et は `et=<et>` 定格温度効率 [-]。nil なら FNAN。内部フィールド: HCCCA.et
	Et *float64 `json:"et,omitempty"`

	// Eh は `eh=<eh>` 定格エンタルピ効率 [-]。nil なら 0。内部フィールド: HCCCA.eh
	Eh *float64 `json:"eh,omitempty"`

	// KA は `KA=<KA>` 熱通過率と伝熱面積の積 [W/K]。nil なら FNAN。
	// 内部フィールド: HCCCA.KA
	KA *float64 `json:"ka,omitempty"`
}

// BoiCatDef は `BOI` ボイラ1件のカタログ定義。内部モデル BOICA。
type BoiCatDef struct {
	// Name はカタログ名。内部フィールド: BOICA.name
	Name string `json:"name"`

	// UnlimitedCapacity は `-U` エネルギー計算で機器容量の上限を設けない。
	// 内部フィールド: BOICA.unlimcap('y'/'n')
	UnlimitedCapacity bool `json:"unlimitedCapacity,omitempty"`

	// Energy は `en=<c>` 使用燃料。`G`:ガス `O`:灯油 `E`:電気。
	// **先頭1文字だけ**が使われる。nil(空文字)なら ' '。
	// 内部フィールド: BOICA.ene
	Energy string `json:"energy,omitempty"`

	// PartLoad は `p=<c>` 部分負荷特性コード。**先頭1文字だけ**が使われる。
	// 内部フィールド: BOICA.plf
	PartLoad string `json:"partLoad,omitempty"`

	// BelowMin は `blwQmin=<ON|OFF>` 負荷が最小出力以下のときの扱い。
	// `Qmin > 0` のときのみ有効。内部フィールド: BOICA.belowmin
	BelowMin string `json:"belowMin,omitempty"`

	// Rating は `Qo=<定格加熱能力条件>` 定格加熱能力 [W]。
	// **数値だけでなくスケジュール名や内部変数名も書ける**ため文字列で持つ。
	// 実体への解決は `Boicaint` が行う(負値なら冷水チラー)。
	//
	// 内部フィールド: BOICA.Qostr(解決後は BOICA.Qo)
	Rating string `json:"rating,omitempty"`

	// Qmin は `Qmin=<Qmin>` 最小出力 [W]。nil なら FNAN。内部フィールド: BOICA.Qmin
	Qmin *float64 `json:"qmin,omitempty"`

	// Efficiency は `eff=<eff>` ボイラ効率 [-]。nil なら 1.0。内部フィールド: BOICA.eff
	Efficiency *float64 `json:"eff,omitempty"`

	// PumpPower は `Ph=<Ph>` 温水ポンプ動力 [W]。nil なら FNAN。内部フィールド: BOICA.Ph
	PumpPower *float64 `json:"ph,omitempty"`
}

// CollCatDef は `COL` / `ACOL` 太陽熱集熱器1件のカタログ定義。内部モデル COLLCA。
type CollCatDef struct {
	// Name はカタログ名。内部フィールド: COLLCA.name
	Name string `json:"name"`

	// Kind は熱源の種別。`COL`(水熱源)か `ACOL`(空気熱源)。
	// **行頭の機器種別キーワードそのもの**であり、キー=値では書けない。
	//
	// 内部フィールド: COLLCA.Type('w'/'a')
	Kind string `json:"kind,omitempty"`

	// B0 は `b0=<b0>` 集熱効率式の切片 [-]。nil なら FNAN。内部フィールド: COLLCA.b0
	B0 *float64 `json:"b0,omitempty"`

	// B1 は `b1=<b1>` 集熱効率式の勾配 [W/(m2･K)]。nil なら FNAN。内部フィールド: COLLCA.b1
	B1 *float64 `json:"b1,omitempty"`

	// Fd は `Fd=<Fd>` 集熱器効率係数 [-]。nil なら 0.9。内部フィールド: COLLCA.Fd
	Fd *float64 `json:"fd,omitempty"`

	// Ac は `Ac=<Ac>` 集熱器面積 [m2]。nil なら FNAN。内部フィールド: COLLCA.Ac
	Ac *float64 `json:"ac,omitempty"`

	// Ag は `Ag=<Ag>` 集熱器設置面積 [m2]。nil なら FNAN。内部フィールド: COLLCA.Ag
	Ag *float64 `json:"ag,omitempty"`
}

// PVCatDef は `PV` 太陽電池1件のカタログ定義。内部モデル PVCA。
type PVCatDef struct {
	// Name はカタログ名。内部フィールド: PVCA.Name
	Name string `json:"name"`

	// PVcap は `PVcap=<W>` 太陽電池容量 [W]。nil なら FNAN。内部フィールド: PVCA.PVcap
	PVcap *float64 `json:"pvcap,omitempty"`

	// Area は `Area=<m2>` アレイ面積 [m2]。nil なら FNAN。内部フィールド: PVCA.Area
	Area *float64 `json:"area,omitempty"`

	// KHD は `KHD=<KHD>` 日射量年変動補正係数 [-]。nil なら 1.0。内部フィールド: PVCA.KHD
	KHD *float64 `json:"khd,omitempty"`

	// KPD は `KPD=<KPD>` 経時変化補正係数 [-]。nil なら 0.95。内部フィールド: PVCA.KPD
	KPD *float64 `json:"kpd,omitempty"`

	// KPM は `KPM=<KPM>` アレイ負荷整合補正係数 [-]。nil なら 0.94。内部フィールド: PVCA.KPM
	KPM *float64 `json:"kpm,omitempty"`

	// KPA は `KPA=<KPA>` アレイ回路補正係数 [-]。nil なら 0.97。内部フィールド: PVCA.KPA
	KPA *float64 `json:"kpa,omitempty"`

	// EffInv は `EffInv=<eff>` インバータ実行効率 [-]。nil なら 0.9。
	// 内部フィールド: PVCA.effINO
	EffInv *float64 `json:"effInv,omitempty"`

	// Apmax は `apmax=<apmax>` 最大出力温度係数 [-]。nil なら -0.41。
	// 内部フィールド: PVCA.apmax
	Apmax *float64 `json:"apmax,omitempty"`

	// InstallType は `InstallType=<A|B|C>` パネル設置方法。
	// `A`:架台設置形 `B`:屋根置き形 `C`:屋根材形(裏面通風構造あり)。
	// **先頭1文字だけ**が使われる。
	//
	// アレイ温度計算係数 `PVCA.A` / `PVCA.B` はここから決まる**派生量**なので
	// DTO には持たない(buildEqcat が設定する)。
	//
	// 内部フィールド: PVCA.InstallType
	InstallType string `json:"installType,omitempty"`
}

// RefaCatDef は `REFA` ヒートポンプ(圧縮式冷凍機)1件のカタログ定義。
// 内部モデル REFACA。
//
// `m=C` / `m=H` が現れるたびに冷房用・暖房用の定格能力ブロックが始まり、
// 以降の `Qo=` `Go=` などはそのブロックに入る。
type RefaCatDef struct {
	// Name はカタログ名。内部フィールド: REFACA.name
	Name string `json:"name"`

	// HeatSource は `a=<a|w>` 熱源種別。`a`:空冷(空気熱源) `w`:冷却塔使用。
	// **先頭1文字だけ**が使われる。内部フィールド: REFACA.awtyp
	HeatSource string `json:"heatSource,omitempty"`

	// UnlimitedCapacity は `-U` 機器容量の上限を設けない。
	// 内部フィールド: REFACA.unlimcap('y'/'n')
	UnlimitedCapacity bool `json:"unlimitedCapacity,omitempty"`

	// Compressor は `c=<圧縮機タイプ>` 参照する標準圧縮機特性の**名前**。
	// `RefCompressorSpec.Type`(RFCMP.cname)と突き合わせて buildEqcat が解決する。
	// 見つからなければ入力エラー(`Eqcadata` の警告)になり、解決結果は nil のまま。
	//
	// 内部フィールド: REFACA.rfc(解決後のポインタ)
	Compressor string `json:"compressor,omitempty"`

	// PartLoad は `p=<c>` 部分負荷特性コード。**先頭1文字だけ**が使われる。
	// 内部フィールド: REFACA.plf
	PartLoad string `json:"partLoad,omitempty"`

	// Modes は `m=<C|H>` の記述順。`C`:冷房運転 `H`:暖房運転。
	// C 版の配列はサイズ 2 で 3 個以上書くと配列外書き込みになる
	// (内部モデルはスライスなので上限は無い)。
	//
	// 内部フィールド: REFACA.mode(C版の Nmode は len(mode))
	Modes []string `json:"modes,omitempty"`

	// Cool は冷房運転時の定格能力。`m=C` が書かれたときだけ存在する。
	// **タプル全体を `*T` にしてある**(要素ごとの Optional ではなく
	// 「冷房運転の定格が与えられたか」が意味を持つため)。
	//
	// 内部フィールド: REFACA.cool
	Cool *RefaRating `json:"cool,omitempty"`

	// Heat は暖房運転時の定格能力。`m=H` が書かれたときだけ存在する。
	//
	// 内部フィールド: REFACA.heat
	Heat *RefaRating `json:"heat,omitempty"`

	// PumpPower は `Ph=<Ph>` 定格冷温水ポンプ動力 [W]。nil なら FNAN。
	// 内部フィールド: REFACA.Ph
	PumpPower *float64 `json:"ph,omitempty"`
}

// RefaRating はヒートポンプの片方の運転モード(冷房 or 暖房)の定格能力。
// 内部モデル HPCH に対応する。
//
// 未指定は 0(C 版も `new(HPCH)` のゼロ初期化のままなので番兵値は入らない)。
type RefaRating struct {
	// Qo は `Qo=<Qo>` 定格冷却(加熱)能力 [W]。内部フィールド: HPCH.Qo
	Qo *float64 `json:"qo,omitempty"`

	// Go は `Go=<Go>` 定格冷(温)水量・風量 [kg/s]。内部フィールド: HPCH.Go
	Go *float64 `json:"go,omitempty"`

	// Two は `Two=<Two>` 定格冷(温)水出口温度 [℃]。内部フィールド: HPCH.Two
	Two *float64 `json:"two,omitempty"`

	// Eo は `eo=<eo>` 定格水冷却(加熱)器・空調機コイル温度効率 [-]。
	// 内部フィールド: HPCH.eo
	Eo *float64 `json:"eo,omitempty"`

	// Qex は `Qex=<Qex>` 定格排出(採取)熱量 [W]。内部フィールド: HPCH.Qex
	Qex *float64 `json:"qex,omitempty"`

	// Gex は `Gex=<Gex>` 定格冷却風量・水量 [kg/s]。内部フィールド: HPCH.Gex
	Gex *float64 `json:"gex,omitempty"`

	// Tex は `Tex=<Tex>` 定格外気温(冷却水入口水温) [℃]。内部フィールド: HPCH.Tex
	Tex *float64 `json:"tex,omitempty"`

	// Eex は `eex=<eex>` 定格凝縮器(蒸発器)温度効率 [-]。内部フィールド: HPCH.eex
	Eex *float64 `json:"eex,omitempty"`

	// Wo は `W=<W>` 定格軸動力 [W]。**キーは `W` で始まる任意の文字列**
	// (C 版は `*s == 'W'` の1文字判定)。内部フィールド: HPCH.Wo
	Wo *float64 `json:"wo,omitempty"`
}

// PipeCatDef は `PIPE` / `DUCT` 配管・ダクト1件のカタログ定義。内部モデル PIPECA。
type PipeCatDef struct {
	// Name はカタログ名。内部フィールド: PIPECA.name
	Name string `json:"name"`

	// Kind は `PIPE`(配管)か `DUCT`(ダクト)。
	// **行頭の機器種別キーワードそのもの**であり、キー=値では書けない。
	//
	// 内部フィールド: PIPECA.Type('P'/'D')
	Kind string `json:"kind,omitempty"`

	// Ko は `Ko=<Ko>` 熱損失係数 [W/(m･K)]。nil なら FNAN。内部フィールド: PIPECA.Ko
	Ko *float64 `json:"ko,omitempty"`
}

// StankCatDef は `STANK` 蓄熱槽1件のカタログ定義。内部モデル STANKCA。
type StankCatDef struct {
	// Name はカタログ名。内部フィールド: STANKCA.name
	Name string `json:"name"`

	// Vol は `Vol=<Vol>` 槽容量 [m3]。nil なら FNAN。内部フィールド: STANKCA.Vol
	Vol *float64 `json:"vol,omitempty"`

	// KAside は `KAside=<KA>` 側面の熱損失係数 [W/K]。nil なら FNAN。
	// 内部フィールド: STANKCA.KAside
	KAside *float64 `json:"kaSide,omitempty"`

	// KAtop は `KAtop=<KA>` 上面の熱損失係数 [W/K]。nil なら FNAN。
	// 内部フィールド: STANKCA.KAtop
	KAtop *float64 `json:"kaTop,omitempty"`

	// KAbtm は `KAbtm=<KA>` 底面の熱損失係数 [W/K]。nil なら FNAN。
	// 内部フィールド: STANKCA.KAbtm
	KAbtm *float64 `json:"kaBtm,omitempty"`

	// Gxr は `gxr=<gxr>` 温度分布逆転時の混合係数 [-]。nil なら 0。
	//
	// 注意: C 版は `Stankdata` の**呼び出しごとに** `gxr` を 0 に戻すため、
	// `gxr=` の後ろに別のトークンが1つでもあると値が消える。
	// parse はこの挙動をそのまま再現している(トークンを読むたび Gxr=nil)。
	//
	// 内部フィールド: STANKCA.gxr
	Gxr *float64 `json:"gxr,omitempty"`

	// Spec は `-S <…> *` 槽分割・流入口・流出口の指定トークン列
	// (末尾の `*` は含まない)。例: `["N=5", "C:1-5", "D:5-1"]`。
	//
	// この文法は `Stankmemloc` が別途解釈するため、DTO はトークン列のまま持つ。
	// buildEqcat は空白で連結して末尾に ` *` を付け、STANKCA.tparm に入れる。
	//
	// 内部フィールド: STANKCA.tparm
	Spec []string `json:"spec,omitempty"`
}

// HexCatDef は `HEX` 熱交換器1件のカタログ定義。内部モデル HEXCA。
//
// 効率は `eff=`(固定)か `KA=`(変動)のどちらかを与える。
type HexCatDef struct {
	// Name はカタログ名。内部フィールド: HEXCA.Name
	Name string `json:"name"`

	// Eff は `eff=<eff>` 熱交換器有効率 [-]。nil なら FNAN。内部フィールド: HEXCA.eff
	Eff *float64 `json:"eff,omitempty"`

	// KA は `KA=<KA>` 熱通過率と伝熱面積の積 [W/K]。nil なら FNAN。
	// 内部フィールド: HEXCA.KA
	KA *float64 `json:"ka,omitempty"`
}

// PumpCatDef は `PUMP` / `FAN` 1件のカタログ定義。内部モデル PUMPCA。
type PumpCatDef struct {
	// Name はカタログ名。内部フィールド: PUMPCA.name
	Name string `json:"name"`

	// Kind は `PUMP` か `FAN`。**行頭の機器種別キーワードそのもの**。
	// `PumpFanCurveSpec.Kind` と合わせて部分負荷特性を引くキーになる。
	//
	// 内部フィールド: PUMPCA.pftype('P'/'F')
	Kind string `json:"kind,omitempty"`

	// Type は `type=<種別>` ポンプ・ファンのタイプ。
	// ポンプ: `C`:定流量 `Vv`:吐出弁制御 `Vr`:可変速 `P`:太陽電池駆動。
	// ファン: `C` `Vd` `Vs` `Vp` `Vr`。
	// `Kind` と併せて部分負荷特性カタログを引く**名前**であり、
	// 解決結果(PUMPCA.pfcmp)は buildEqcat が設定する。
	//
	// 内部フィールド: PUMPCA.Type
	Type string `json:"type,omitempty"`

	// Go は `Go=<Go>` 定格流量 [kg/s]。nil なら FNAN。
	// **`Type` が `P` のときは読み捨てられる**(C 版と同じ)。
	// 内部フィールド: PUMPCA.Go
	Go *float64 `json:"go,omitempty"`

	// Wo は `Wo=<Wo>` モーター入力電力 [W]。nil なら FNAN。
	// **`Type` が `P` のときは読み捨てられる**。内部フィールド: PUMPCA.Wo
	Wo *float64 `json:"wo,omitempty"`

	// Qef は `qef=<qef>` 発熱比率 [-](流体加熱量 = qef * Wo)。nil なら FNAN。
	// 内部フィールド: PUMPCA.qef
	Qef *float64 `json:"qef,omitempty"`

	// Solar は太陽電池駆動ポンプの特性係数。`type=P` が書かれたときだけ存在する。
	// **タプル全体を `*T` にしてある**: C 版は `type=P` を読んだ時点で
	// 係数配列を 0 で初期化し、そうでなければ FNAN のままにするため、
	// 「太陽電池駆動として宣言されたか」自体が意味を持つ。
	//
	// 内部フィールド: PUMPCA.val
	Solar *SolarPumpCoeff `json:"solar,omitempty"`
}

// SolarPumpCoeff は太陽電池駆動ポンプ(`type=P`)の特性係数。
// 内部モデル PUMPCA.val[0..3] に対応する。未指定は 0。
type SolarPumpCoeff struct {
	// A0 は `a0=<a0>` 特性式係数 a0。内部フィールド: PUMPCA.val[0]
	A0 *float64 `json:"a0,omitempty"`

	// A1 は `a1=<a1>` 特性式係数 a1。内部フィールド: PUMPCA.val[1]
	A1 *float64 `json:"a1,omitempty"`

	// A2 は `a2=<a2>` 特性式係数 a2。内部フィールド: PUMPCA.val[2]
	A2 *float64 `json:"a2,omitempty"`

	// Ic は `Ic=<Ic>` ポンプ運転が可能となる限界日射量 [W/m2]。
	// 内部フィールド: PUMPCA.val[3]
	Ic *float64 `json:"ic,omitempty"`
}

// VavCatDef は `VAV` / `VWV` 1件のカタログ定義。内部モデル VAVCA。
type VavCatDef struct {
	// Name はカタログ名。内部フィールド: VAVCA.Name
	Name string `json:"name"`

	// Kind は `VAV`(変風量)か `VWV`(変流量)。**行頭の機器種別キーワードそのもの**。
	// 内部フィールド: VAVCA.Type('A'/'W')
	Kind string `json:"kind,omitempty"`

	// Gmax は `Gmax=<Gmax>` 最大風量・流量 [kg/s]。nil なら FNAN。
	// 内部フィールド: VAVCA.Gmax
	Gmax *float64 `json:"gmax,omitempty"`

	// Gmin は `Gmin=<Gmin>` 最小風量・流量 [kg/s]。nil なら FNAN。
	// 内部フィールド: VAVCA.Gmin
	Gmin *float64 `json:"gmin,omitempty"`

	// DTset は `dTset=<dTset>` VWV 用設定温度差 [℃]。nil なら FNAN。
	// 内部フィールド: VAVCA.dTset
	DTset *float64 `json:"dTset,omitempty"`
}

// OMVavCatDef は `OMVAV` / `OAVAV` 1件のカタログ定義。内部モデル OMVAVCA。
type OMVavCatDef struct {
	// Name はカタログ名。内部フィールド: OMVAVCA.Name
	Name string `json:"name"`

	// Gmax は `Gmax=<Gmax>` 最大風量 [kg/s]。nil なら FNAN。内部フィールド: OMVAVCA.Gmax
	Gmax *float64 `json:"gmax,omitempty"`

	// Gmin は `Gmin=<Gmin>` 最小風量 [kg/s]。nil なら FNAN。内部フィールド: OMVAVCA.Gmin
	Gmin *float64 `json:"gmin,omitempty"`
}

// StheatCatDef は `STHEAT` 電気蓄熱暖房器1件のカタログ定義。内部モデル STHEATCA。
type StheatCatDef struct {
	// Name はカタログ名。内部フィールド: STHEATCA.Name
	Name string `json:"name"`

	// Q は `Q=<Q>` 電気ヒーター容量 [W]。nil なら FNAN。内部フィールド: STHEATCA.Q
	Q *float64 `json:"q,omitempty"`

	// Hcap は `Hcap=<Hcap>` 熱容量 [J/K]。nil なら FNAN。内部フィールド: STHEATCA.Hcap
	Hcap *float64 `json:"hcap,omitempty"`

	// KA は `KA=<KA>` 熱損失係数 [W/K]。nil なら FNAN。内部フィールド: STHEATCA.KA
	KA *float64 `json:"ka,omitempty"`

	// Eff は `eff=<eff>` 温風吹出温度効率 [-]。nil なら FNAN。内部フィールド: STHEATCA.Eff
	Eff *float64 `json:"eff,omitempty"`

	// PCMName は `PCM=<PCM名>` 内蔵する潜熱蓄熱材の**名前**。
	// PCM セクションで定義した名前を書く。実体への解決は `Stheatint` が行う
	// (セクション間参照は名前で持つ、という規範どおり)。
	//
	// 内部フィールド: STHEATCA.PCMName
	PCMName string `json:"pcm,omitempty"`
}

// ThexCatDef は `THEX` 全熱交換器1件のカタログ定義。内部モデル THEXCA。
type ThexCatDef struct {
	// Name はカタログ名。内部フィールド: THEXCA.Name
	Name string `json:"name"`

	// Et は `et=<et>` 温度効率 [-]。nil なら FNAN。内部フィールド: THEXCA.et
	Et *float64 `json:"et,omitempty"`

	// Eh は `eh=<eh>` エンタルピ効率 [-]。nil なら 0(顕熱交換型扱い)。
	// 内部フィールド: THEXCA.eh
	Eh *float64 `json:"eh,omitempty"`
}

// DesiCatDef は `DESICCANT` デシカント槽1件のカタログ定義。内部モデル DESICA。
//
// シリカゲルの物性値(モル容量 Vm、空隙率 eps、飽和吸湿量 P0、
// Polanyi DR 定数 kp、比熱 cps)はテキスト書式に指定構文が無く、
// buildEqcat が既定値を入れる。
type DesiCatDef struct {
	// Name はカタログ名。内部フィールド: DESICA.name
	Name string `json:"name"`

	// R は `r=<r>` シリカゲル平均直径 [cm]。nil なら FNAN。内部フィールド: DESICA.r
	R *float64 `json:"r,omitempty"`

	// Ms は `ms=<ms>` シリカゲル質量 [g]。nil なら FNAN。内部フィールド: DESICA.ms
	Ms *float64 `json:"ms,omitempty"`

	// Rows は `rows=<rows>` シリカゲル充填密度 [g/cm3]。nil なら FNAN。
	// 内部フィールド: DESICA.rows
	Rows *float64 `json:"rows,omitempty"`

	// Uad は `Uad=<Uad>` シリカゲル槽壁面の熱貫流率 [W/m2K]。nil なら FNAN。
	// 内部フィールド: DESICA.Uad
	Uad *float64 `json:"uad,omitempty"`

	// A は `A=<A>` シリカゲル槽表面積 [m2]。nil なら FNAN。内部フィールド: DESICA.A
	A *float64 `json:"a,omitempty"`
}

// EvacCatDef は `EVPCOOLING` 気化冷却器1件のカタログ定義。内部モデル EVACCA。
type EvacCatDef struct {
	// Name はカタログ名。内部フィールド: EVACCA.Name
	Name string `json:"name"`

	// N は `N=<N>` 気化冷却器の分割数。nil なら INAN。内部フィールド: EVACCA.N
	N *int `json:"n,omitempty"`

	// Nlayer は `Nlayer=<Nlayer>` 積層数。nil なら INAN。内部フィールド: EVACCA.Nlayer
	Nlayer *int `json:"nlayer,omitempty"`

	// Awet は `Awet=<Awet>` Wet 側の境界壁接触面積 [m2]。nil なら FNAN。
	// 内部フィールド: EVACCA.Awet
	Awet *float64 `json:"awet,omitempty"`

	// Adry は `Adry=<Adry>` Dry 側の境界壁接触面積 [m2]。nil なら FNAN。
	// 内部フィールド: EVACCA.Adry
	Adry *float64 `json:"adry,omitempty"`

	// Hwet は `hwet=<hwet>` Wet 側の境界壁の対流熱伝達率 [W/m2K]。nil なら FNAN。
	// 内部フィールド: EVACCA.hwet
	Hwet *float64 `json:"hwet,omitempty"`

	// Hdry は `hdry=<hdry>` Dry 側の境界壁の対流熱伝達率 [W/m2K]。nil なら FNAN。
	// 内部フィールド: EVACCA.hdry
	Hdry *float64 `json:"hdry,omitempty"`
}
