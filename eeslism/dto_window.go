/*
dto_window.go (WINDOW セクションの DTO)

WINDOW セクション(窓リスト)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/WINDOW.md を参照。

	WINDOW
	    SouthWindow  t=0.65 B=0.15 R=0.50 ;
	    Door         t=0    B=0.1581 R=0.065 Ei=0.9 Eo=0.9 ;
	    AirFlowWin   t=0.79 B=0.04 R=0.0 -RStrans ;
	*

対応する内部モデルは WINDOW (build.go)。変換は buildWindow (blinit.go) が行う。

# 窓と他セクションの関係

書式仕様(format/WINDOW.md)には `sunbrk=<日除け名称>` の記載があるが、
**C版・Go版とも WINDOW セクションではこのキーを解釈しない**(どちらも
「未知のキー」として警告を出して読み飛ばす)。日除けと窓の対応付けは
ROOM セクションの外表面定義側で行われるため、DTO にも対応するフィールドは置かない。
比較ケース sunbrk_type_hl の入力ファイルに `sunbrk=` が書かれているが、
C版基準値もこの警告付きで生成されている。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// WindowInput は WINDOW セクション(窓リスト)全体の入力を表す DTO。
//
// 内部モデルは `[]*WINDOW`。
type WindowInput struct {
	// Windows は窓の定義。記述順がそのまま内部モデルの並び順になる。
	// 同じ名前の窓が2つ以上あると buildWindow が警告を出す。
	//
	// 内部フィールド: Rmvls.Window
	Windows []WindowDef `json:"windows,omitempty"`
}

// WindowDef は WINDOW の1論理行、すなわち窓1つの定義を表す DTO。
//
// 内部モデル WINDOW に対応する。
// 数値項目はすべて `*float64`(nil=未指定)で、既定値の適用は buildWindow が行う。
type WindowDef struct {
	// Name は窓名称 `<winname>`。ROOM の外表面定義から参照される。
	//
	// 内部フィールド: WINDOW.Name
	Name string `json:"name"`

	// SolarTransmittance は `t=<t>` 日射透過率 [-]。nil なら 0.0。
	//
	// 内部フィールド: WINDOW.tgtn
	SolarTransmittance *float64 `json:"solarTransmittance,omitempty"`

	// AbsorbedSolarGain は `B=<B>` 吸収日射取得率 [-]。nil なら 0.0。
	//
	// 内部フィールド: WINDOW.Bn
	AbsorbedSolarGain *float64 `json:"absorbedSolarGain,omitempty"`

	// ThermalResistance は `R=<R>` 窓部材熱抵抗 [m2·K/W]。nil なら 0.0。
	//
	// 内部フィールド: WINDOW.Rwall
	ThermalResistance *float64 `json:"thermalResistance,omitempty"`

	// Ei は `Ei=<Ei>` 室内表面放射率 [-]。nil なら 0.9。
	//
	// 内部フィールド: WINDOW.Ei
	Ei *float64 `json:"ei,omitempty"`

	// Eo は `Eo=<Eo>` 外表面放射率 [-]。nil なら 0.9。
	//
	// 内部フィールド: WINDOW.Eo
	Eo *float64 `json:"eo,omitempty"`

	// Cidtype は `Cidtype=<Cidtype>` 入射角特性の種類。
	// "N" が一般ガラス(Glasstga が入射角特性の近似式を使う)。
	// 空文字列は未指定を意味し、buildWindow が既定値 "N" を与える。
	//
	// テキストでは `Cidtype='N'` のように引用符で囲んでもよい(引用符は
	// parseWindow が取り除く)。
	//
	// 注意: 入力ファイルに `Cidtype=`(= の後が空)と書いた場合、C版は
	// Cidtype を空文字列にするが、DTO ではこれを「未指定」と区別できず
	// 既定値 "N" になる。書式仕様にも実データにも存在しない書き方であり、
	// dto_wall.go の `-E:`(空の壁体名)と同じ理由で許容する。
	//
	// 内部フィールド: WINDOW.Cidtype
	Cidtype string `json:"cidtype,omitempty"`

	// RStrans は `-RStrans` の有無。true なら室内透過日射が
	// 窓室内側への入射日射を屋外に透過する。
	//
	// 値を取らないフラグなので、他の項目と違い bool(既定 false)で表す。
	//
	// 内部フィールド: WINDOW.RStrans
	RStrans bool `json:"rstrans,omitempty"`
}
