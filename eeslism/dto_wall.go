/*
dto_wall.go (WALL セクションの DTO)

WALL セクション(壁体構成リスト)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/WALL.md、材料リストは format/wbmlist.md を参照。

	WALL
	    -E:Exwall  haspeeGPB-12 haspeeGWI16-66 haspeeAS2 haspeePWD-12 ;
	    -i         haspeeGPB-12 haspeeAS1 haspeeGPB-12 ;     ! 名前なし = 内壁の既定壁体
	    -f:Floor   WDB-12 <P> WDB-9 FPS-100 ;                ! <P> = 放射パネル発熱面
	    -c:C1FPCM  haspeePWD(SBPCM_1)-2 haspeeSTL-3 ;        ! (...) = PCM 参照
	    -F:DOMA    haspeeC-120 haspeeSL-1500/3 ;             ! /3 = 分割総数
	*

対応する内部モデルは WALL / WELM (build.go)。変換は buildWall (blinit.go) が行う。

# 材料の与え方(カタログ参照)

壁体の各層は**材料コード**で材料を指定し、熱伝導率・容積比熱はカタログ
(既定 `wbmlist.efl`)から引かれます。テキスト書式には物性値を直接書く構文が
存在しないため、DTO も層には材料コードだけを持たせています(「DTO は名前を持ち、
build 側で名前解決する」という規範どおり)。

カタログそのものは 2 通りの渡し方ができ、どちらも同じ材料リストとして扱われます。

  - `buildWall` の引数 `catalog`(テキスト経路では `wbmlist.efl` の内容)
  - `WallInput.Materials`(DTO 内蔵のカタログ)

`WallInput.Materials` を使えば **カタログファイルなしで壁体を定義できます**
(`buildWall(in, nil, ...)`)。同名の材料は `WallInput.Materials` 側が優先されます。
なお壁体の室内側先頭には必ず材料コード `"ali"`(内表面熱伝達率)の層が
自動的に挿入されるため、カタログには最低でも `"ali"` が必要です。

# 層の順序

**DTO の `Layers` は入力ファイルに書かれた順序をそのまま保持します。**
書式仕様どおり、部位によって意味する向きが異なります。

  - 屋根(`R`) / 天井(`c`)   : 外表面 → 隣室側 → 室内側
  - それ以外(無指定/E/F/i/f) : 室内側 → 外表面 → 隣室側

内部モデル(`WALL.welm`)は常に室内側からの並びなので、`R`/`c` の反転は
buildWall が行います(既定値適用と同じく「意味づけ」は build の担当)。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// WallInput は WALL セクション(壁体構成リスト)全体の入力を表す DTO。
//
// 内部モデルは `[]*WALL` と、部位ごとの既定壁体番号 `DFWL`。
type WallInput struct {
	// Materials は DTO に内蔵する材料カタログ。省略可(通常のテキスト経路では空)。
	//
	// カタログファイル(`wbmlist.efl`)を使わずにプログラムから壁体を定義する場合に、
	// ここへ材料の物性値を直接置く。`buildWall` の引数 `catalog` より**優先**される
	// (同じ材料コードがあれば `Materials` 側が使われる)。
	//
	// 内部フィールド: buildWall が組み立てる []BMLST の前半
	Materials []WallMaterial `json:"materials,omitempty"`

	// Walls は壁体の定義。**記述順に意味がある**。
	// 部位のみを指定した定義(`-E` のように名前がないもの)は、
	// このスライス中の添字がその部位の既定壁体番号(DFWL)になる。
	//
	// 内部フィールド: Rmvls.Wall
	Walls []WallDef `json:"walls,omitempty"`
}

// WallMaterial は材料カタログの1エントリ。
//
// テキスト経路では `wbmlist.efl` の1行(材料コード・熱伝導率・容積比熱)に対応する。
// 内部モデル BMLST に対応するが、BMLST の `Mcode` という C 由来の名前を
// 公開契約にしないため DTO 側で別に定義している。
type WallMaterial struct {
	// Code は材料コード。層の `<code>` と突き合わせるキー。
	//
	// 内部フィールド: BMLST.Mcode
	Code string `json:"code"`

	// Cond は熱伝導率 [W/(m·K)]。
	//
	// 内部フィールド: BMLST.Cond
	Cond float64 `json:"cond"`

	// Cro は容積比熱 [kJ/(m3·K)]。**カタログファイルと同じ kJ 単位**で持つ
	// (内部モデルでは 1000 倍して J/(m3·K) に変換される)。
	//
	// 内部フィールド: BMLST.Cro
	Cro float64 `json:"cro"`
}

// WallDef は WALL の1論理行、すなわち壁体1つの定義を表す DTO。
//
// 内部モデル WALL に対応する。
// 数値項目はすべて `*float64`(nil=未指定)で、既定値の適用は buildWall が行う。
type WallDef struct {
	// Ble は部位コード `-<ble>`。"E"(外壁) / "R"(屋根) / "F"(外気に接する床) /
	// "i"(内壁) / "c"(天井) / "f"(隣室に接する床)。空文字列なら部位指定なし。
	//
	// `R` と `c` では Layers の並びが外表面側からになる(ファイル冒頭のコメント参照)。
	//
	// 内部フィールド: WALL.ble
	Ble string `json:"ble,omitempty"`

	// Name は壁体名 `<wname>`。
	//
	// **Ble が非空で Name が空のときは「その部位の既定壁体」**を意味し、
	// DFWL にこの壁体の添字が登録される(入力ファイルの `-E` に相当)。
	//
	// 注意: 入力ファイルに `-E:` (コロンの後が空)と書いた場合、C版/Go版とも
	// 名前が空でかつ DFWL に登録されない壁体になるが、DTO ではこれを `-E` と
	// 区別できない。名前が無ければ ROOM から参照できず既定壁体にもならない
	// 完全な死にエントリであり、書式仕様にも実データにも存在しないため許容する。
	//
	// 内部フィールド: WALL.name
	Name string `json:"name,omitempty"`

	// ------------------------------------------------------------------
	// 表面特性
	// ------------------------------------------------------------------

	// Ei は `Ei=<ei>` 室内表面放射率。nil なら 0.9。
	//
	// 内部フィールド: WALL.Ei
	Ei *float64 `json:"ei,omitempty"`

	// Eo は `Eo=<eo>` 外表面放射率。nil なら 0.9。
	//
	// 内部フィールド: WALL.Eo
	Eo *float64 `json:"eo,omitempty"`

	// As は `as=<as>` 外表面日射吸収率。nil なら 0.7。
	//
	// 内部フィールド: WALL.as
	As *float64 `json:"as,omitempty"`

	// Tnxt は `tnxt=<tnxt>` 当該部位への入射日射の隣接空間への分配率。
	//
	// 内部フィールド: WALL.tnxt
	Tnxt *float64 `json:"tnxt,omitempty"`

	// ------------------------------------------------------------------
	// 建材一体型空気集熱器 / 通気層
	//
	// これらは層リストに `<C>`(または `<P>`)があり、かつ Tra > 0 のときに
	// 「建材一体型空気集熱器」として使われる。
	// ------------------------------------------------------------------

	// ColType は `type=<type>` 集熱器のタイプ。"A1"/"A2"/"A2P"/"A3"/"W3" など。
	// 先頭1文字("A" か "W")で総合熱貫流率の計算方法が決まる。
	//
	// 内部フィールド: WALL.ColType
	ColType string `json:"colType,omitempty"`

	// Tra は `tra=<tra>` 透過率×吸収率 τα。
	// **正の値を指定すると壁種別が建材一体型空気集熱器(WallType_C)になる**。
	//
	// 内部フィールド: WALL.tra
	Tra *float64 `json:"tra,omitempty"`

	// Ksu は `Ksu=<ksu>` 通気層内上側から屋外までの熱貫流率 [W/(m2·K)]。
	//
	// 内部フィールド: WALL.Ksu
	Ksu *float64 `json:"ksu,omitempty"`

	// Ksd は `Ksd=<ksd>` 通気層内下側から裏面までの熱貫流率 [W/(m2·K)]。
	//
	// 内部フィールド: WALL.Ksd
	Ksd *float64 `json:"ksd,omitempty"`

	// Ru は `Ru=<ru>` 通気層から上面までの熱抵抗 [m2·K/W]。
	//
	// 内部フィールド: WALL.Ru
	Ru *float64 `json:"ru,omitempty"`

	// Rd は `Rd=<rd>` 通気層から裏面までの熱抵抗 [m2·K/W]。
	//
	// 内部フィールド: WALL.Rd
	Rd *float64 `json:"rd,omitempty"`

	// Fcu は `fcu=<fcu>` Kcu / Ksu。
	//
	// 内部フィールド: WALL.fcu
	Fcu *float64 `json:"fcu,omitempty"`

	// Fcd は `fcd=<fcd>` Kcd / Ksd。
	//
	// 内部フィールド: WALL.fcd
	Fcd *float64 `json:"fcd,omitempty"`

	// Kc は `Kc=<kc>` Kcu + Kcd [W/(m2·K)]。
	//
	// 内部フィールド: WALL.Kc
	Kc *float64 `json:"kc,omitempty"`

	// Esu は `Esu=<esu>` 通気層内上側の放射率。nil なら 0.9。
	//
	// 内部フィールド: WALL.dblEsu
	Esu *float64 `json:"esu,omitempty"`

	// Esd は `Esd=<esd>` 通気層内下側の放射率。nil なら 0.9。
	//
	// 内部フィールド: WALL.dblEsd
	Esd *float64 `json:"esd,omitempty"`

	// Eg は `Eg=<eg>` 透過体の中空層側表面の放射率。nil なら 0.9。
	//
	// 内部フィールド: WALL.Eg
	Eg *float64 `json:"eg,omitempty"`

	// Eb は `Eb=<eb>` 集熱板の中空層側表面の放射率。nil なら 0.9。
	//
	// 内部フィールド: WALL.Eb
	Eb *float64 `json:"eb,omitempty"`

	// Ag は `ag=<ag>` 透過体の日射吸収率。
	//
	// 内部フィールド: WALL.ag
	Ag *float64 `json:"ag,omitempty"`

	// Ta は `ta=<ta>` 中空層の厚さ [mm]。**入力ファイルと同じ mm 単位**で持つ
	// (内部モデルでは m に変換される)。
	//
	// 内部フィールド: WALL.ta [m]
	Ta *float64 `json:"ta,omitempty"`

	// AirLayerThickness は `t=<t>` 通気層の厚さ [mm]。
	// **入力ファイルと同じ mm 単位**で持つ(内部モデルでは m に変換される)。
	//
	// 内部フィールド: WALL.air_layer_t [m]
	AirLayerThickness *float64 `json:"airLayerThickness,omitempty"`

	// ------------------------------------------------------------------
	// 太陽電池一体型建材(集熱板が太陽電池のとき)
	// ------------------------------------------------------------------

	// KHD は `KHD=<khd>` 日射量年変動補正係数(安全率)。nil なら 1.0。
	//
	// 内部フィールド: WALL.PVwallcat.KHD
	KHD *float64 `json:"khd,omitempty"`

	// KPD は `KPD=<kpd>` 経時変化補正係数。nil なら 0.95。
	//
	// 内部フィールド: WALL.PVwallcat.KPD
	KPD *float64 `json:"kpd,omitempty"`

	// KPM は `KPM=<kpm>` アレイ負荷整合補正係数。nil なら 0.94。
	//
	// 内部フィールド: WALL.PVwallcat.KPM
	KPM *float64 `json:"kpm,omitempty"`

	// KPA は `KPA=<kpa>` アレイ回路補正係数。nil なら 0.97。
	//
	// 内部フィールド: WALL.PVwallcat.KPA
	KPA *float64 `json:"kpa,omitempty"`

	// EffInv は `EffInv=<effinv>` インバータ実効効率。nil なら 0.9。
	//
	// 内部フィールド: WALL.PVwallcat.EffINO
	EffInv *float64 `json:"effInv,omitempty"`

	// Apmax は最大出力温度係数 [%/℃]。nil なら -0.41。
	//
	// 注意: この項目のキー綴りは Go 版では `apamax=`、C 版では `apmax=` であり
	// **食い違っている**(C 版 blinit.c は strncmp(s,"apmax",5))。
	// WALL セクションで apmax を使う入力は比較テスト・サンプルのいずれにも
	// 存在しない(PV セクションの apmax= とは別物)。ここでは DTO 化にあたり
	// 挙動を変えないため Go 版の綴りをそのまま維持している。
	//
	// 内部フィールド: WALL.PVwallcat.Apmax
	Apmax *float64 `json:"apmax,omitempty"`

	// Ap は `ap=<ap>` 太陽電池裏面の対流熱伝達率 [W/(m2·K)]。nil なら 10.0。
	//
	// 内部フィールド: WALL.PVwallcat.Ap
	Ap *float64 `json:"ap,omitempty"`

	// Rcoloff は `Rcoloff=<rcoloff>` 通気停止時の太陽電池から集熱器裏面までの
	// 熱抵抗 [m2·K/W]。指定すると Kcoloff = 1/Rcoloff も設定される。
	//
	// 内部フィールド: WALL.PVwallcat.Rcoloff / Kcoloff
	Rcoloff *float64 `json:"rcoloff,omitempty"`

	// ------------------------------------------------------------------
	// 層構成
	// ------------------------------------------------------------------

	// Layers は層構成。**入力ファイルに書かれた順序をそのまま保持する**
	// (Ble が "R"/"c" のときは外表面側からの並び。ファイル冒頭のコメント参照)。
	//
	// 内部フィールド: WALL.welm / WALL.Ip / WALL.effpnl
	Layers []WallLayer `json:"layers,omitempty"`
}

// WallLayer は壁体の層リストの1要素。
//
// 通常は材料層(`<code>` / `<code>-<L>` / `<code>-<L>/<ND>`)を表すが、
// Panel が true のときは材料層ではなく「放射パネル/通気層の発熱面位置」を
// 示す擬似層(`<P>` / `<P>:<eff>` / `<C>`)を表す。
type WallLayer struct {
	// Panel が true なら、この要素は材料層ではなく発熱面位置の目印。
	// 入力ファイルの `<P>` / `<P>:<eff>` / `<C>` に対応する
	// (C版・Go版とも `<P>` と `<C>` の扱いは同一なので DTO でも区別しない)。
	//
	// 内部フィールド: WALL.Ip(この目印の直前までに現れた材料層の数)
	Panel bool `json:"panel,omitempty"`

	// PanelEfficiency は `<P>:<eff>` のパネル熱通過有効度。
	// Panel が true のときだけ意味を持ち、nil なら 0.7。
	//
	// 内部フィールド: WALL.effpnl
	PanelEfficiency *float64 `json:"panelEfficiency,omitempty"`

	// Code は材料コード。カタログ(WallInput.Materials または buildWall の
	// 引数 catalog)の WallMaterial.Code と突き合わせて物性値が決まる。
	//
	// 注意: `"ali"` / `"alo"`(表面熱伝達率)を層として書いても、C版と同様に
	// **読み飛ばされる**(層にならない)。室内側先頭の `"ali"` 層は buildWall が
	// 常に自動挿入する。
	//
	// 内部フィールド: WELM.Code
	Code string `json:"code,omitempty"`

	// Thickness は材料厚さ [mm]。**入力ファイルと同じ mm 単位**で持つ
	// (内部モデルでは m に変換される)。
	//
	// nil は入力ファイルで `<code>` とだけ書いた場合、すなわち厚さを持たない層
	// (中空層の熱コンダクタンスなど)で、内部モデルでは L=0 になる。
	// このとき熱抵抗は L/λ ではなく 1/λ として扱われる。
	//
	// 内部フィールド: WELM.L [m]
	Thickness *float64 `json:"thickness,omitempty"`

	// Divisions は `<code>-<L>/<ND>` の **分割総数** <ND>。
	// nil(未指定)なら厚さから自動決定される
	// (50mm 未満は分割なし、50mm 以上は概ね 50mm ごと)。
	//
	// 内部フィールド: WELM.ND(= Divisions-1。内部は「内部分割数」なので1少ない)
	Divisions *int `json:"divisions,omitempty"`

	// PCM はこの層に含浸させた相変化材料への参照。
	// 入力ファイルでは材料コードに続けて `<code>(<pcmname>_<rate>)` と書く。
	//
	// **PCM セクションで定義された名前による参照**であり、DTO はポインタを
	// 持たない。buildWall が PCM のリストから名前で引き当てる。
	// 見つからない場合でも(C版と同様に)エラーにはならず、PCM なしの層として
	// 扱われるが、含有率 WALL.PCMrate だけは設定される。
	//
	// 内部フィールド: WELM.PCMName / WELM.PCMRate → WALL.PCM / WALL.PCMrate
	PCM *WallLayerPCM `json:"pcm,omitempty"`
}

// WallLayerPCM は壁体の層が参照する相変化材料。
//
// PCM セクション(PCMdata)で定義された PCM を**名前で**参照する。
type WallLayerPCM struct {
	// Name は PCM 名称。PCM セクションの `<pcmname>` と一致させる。
	Name string `json:"name"`
	// Rate は体積含有率 [-]。
	Rate float64 `json:"rate"`
}

// ------------------------------------------------------------------
// 手で DTO を組み立てるためのヘルパ
// ------------------------------------------------------------------

// WallMaterialLayer は厚さ thicknessMM [mm] の材料層を返す。
// 入力ファイルの `<code>-<L>` に相当する(分割数は厚さから自動決定)。
func WallMaterialLayer(code string, thicknessMM float64) WallLayer {
	return WallLayer{Code: code, Thickness: &thicknessMM}
}

// WallDividedLayer は厚さ thicknessMM [mm] を divisions 個に分割した材料層を返す。
// 入力ファイルの `<code>-<L>/<ND>` に相当する。
func WallDividedLayer(code string, thicknessMM float64, divisions int) WallLayer {
	return WallLayer{Code: code, Thickness: &thicknessMM, Divisions: &divisions}
}

// WallResistanceLayer は厚さを持たない層(中空層の熱コンダクタンスなど)を返す。
// 入力ファイルで材料コードだけを書いた場合に相当する。
func WallResistanceLayer(code string) WallLayer {
	return WallLayer{Code: code}
}

// WallPanelLayer は放射パネル/通気層の発熱面位置を示す擬似層を返す。
// 入力ファイルの `<P>` / `<C>` に相当する(パネル熱通過有効度は既定の 0.7)。
func WallPanelLayer() WallLayer {
	return WallLayer{Panel: true}
}

// WallPanelLayerEff はパネル熱通過有効度を指定した発熱面位置の擬似層を返す。
// 入力ファイルの `<P>:<eff>` に相当する。
func WallPanelLayerEff(eff float64) WallLayer {
	return WallLayer{Panel: true, PanelEfficiency: &eff}
}

// WithPCM は材料層 l に相変化材料の参照を付けたものを返す。
// 入力ファイルの `<code>(<pcmname>_<rate>)-<L>` に相当する。
func (l WallLayer) WithPCM(name string, rate float64) WallLayer {
	l.PCM = &WallLayerPCM{Name: name, Rate: rate}
	return l
}
