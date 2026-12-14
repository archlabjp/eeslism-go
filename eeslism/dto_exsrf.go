/*
dto_exsrf.go (EXSRF セクションの DTO)

EXSRF セクション(外表面リスト)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/EXSRF.md を参照。

	EXSRF
	    r=0.2 ;                     ! 先頭行はセクション既定値
	    south a=0.0   alo=25 ;      ! 以降は外表面1面ごとの定義
	    west  a=south+90.0 ;
	    Hor ;
	    earth Z=1.5 ;
	*

対応する内部モデルは EXSFS / EXSF (exs.go)。変換は buildExsrf (eebslib.go) が行う。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

import (
	"strconv"
)

// ExsrfInput は EXSRF セクション(外表面リスト)全体の入力を表す DTO。
//
// 内部モデル EXSFS に対応する。
type ExsrfInput struct {
	// AloDefault は全体設定の行(外表面名の位置に alo=・r= がある行)の `alo=<alo>`。
	// 外表面総合熱伝達率の既定値で、個々の外表面が `alo=` を持たない場合に使われる。
	// 全体設定を外表面の後に書いた入力では、それより前の外表面に、定義した時点の
	// 既定値が外表面ごとの指定として入る(parseExsrf)。
	// 未指定(AloSpecUnset)なら固定値 ALO(=23.0 W/(m2·K))。
	//
	// 内部フィールド: EXSFS.Alotype / EXSFS.Alosch
	AloDefault AloSpec `json:"aloDefault,omitempty"`

	// GroundReflectance は全体設定の行の `r=<r>`(AloDefault と同じく、それより前の外表面には効かない)。前面地物の日射反射率 [-] の既定値。
	// 未指定なら 0.0。0.0〜1.0 の範囲外はエラー。
	//
	// 注意: C 版の挙動として、この既定値は "Hor" と "EarthSf" には適用されない
	// (それらの EXSF.Rg は 0.0 のままになる)。
	//
	// 内部フィールド: EXSF.Rg の既定値
	GroundReflectance float64 `json:"groundReflectance,omitempty"`

	// Surfaces は外表面の定義。**記述順に意味がある**。
	// `a=<name>±<deg>` による方位角の相対指定は、このスライス中で
	// 自分より前に現れた外表面しか参照できない。
	//
	// 内部フィールド: EXSFS.Exs
	Surfaces []ExsrfSurface `json:"surfaces,omitempty"`
}

// ExsrfSurface は EXSRF の1論理行、すなわち外表面1面の定義を表す DTO。
//
// 内部モデル EXSF に対応する。
type ExsrfSurface struct {
	// Name は外表面名 `<exsname>`。以下の2つは特別扱いになる。
	//   - "Hor"     : 水平面。傾斜角の既定値が 0°(通常は 90°)になり、
	//                 前面地物反射率のセクション既定値が適用されない。
	//   - "EarthSf" : 地表面境界。種別が EXSFType_e になり、
	//                 EXSFS.EarthSrfFlg が true になる。傾斜角の既定値は 0°。
	//
	// 内部フィールド: EXSF.Name
	Name string `json:"name"`

	// Azimuth は `a=<azmexpr>` 方位角。南=0°、西=+90°、北=180°、東=270°(=-90°)。
	// 未指定(AzimuthUnset)なら 0°。
	//
	// 内部フィールド: EXSF.Wa
	Azimuth Azimuth `json:"azimuth,omitempty"`

	// Tilt は `t=<t>` 傾斜角 [°]。水平面=0、鉛直面=90。
	// nil(未指定)のときは Name による既定値
	// ("Hor"/"EarthSf" は 0°、それ以外は 90°)。
	//
	// 内部フィールド: EXSF.Wb
	Tilt *float64 `json:"tilt,omitempty"`

	// GroundReflectance は `r=<r>` 前面地物の日射反射率 [-]。
	// nil(未指定)のときは ExsrfInput.GroundReflectance
	// (ただし "Hor"/"EarthSf" では 0.0)。
	//
	// 内部フィールド: EXSF.Rg
	GroundReflectance *float64 `json:"groundReflectance,omitempty"`

	// Alo は `alo=<alo>` 外表面総合熱伝達率 [W/(m2·K)]。
	// 未指定(AloSpecUnset)のときは ExsrfInput.AloDefault を継承する。
	//
	// 内部フィールド: EXSF.Alotype / EXSF.Alo
	Alo AloSpec `json:"alo,omitempty"`

	// GroundDepth は `Z=<Z>` 地中深さ [m]。
	// 非 nil を指定すると種別が地下(EXSFType_E)になり、日射計算の対象外になる。
	// 「0 m を指定」と「未指定」で種別が変わるため *float64 で表す。
	//
	// 内部フィールド: EXSF.Z / EXSF.Typ
	GroundDepth *float64 `json:"groundDepth,omitempty"`

	// SoilDiffusivity は `d=<d>` 土の熱拡散率 [m2/s]。
	// nil(未指定)のときは 0.36e-6。
	//
	// 内部フィールド: EXSF.Erdff
	SoilDiffusivity *float64 `json:"soilDiffusivity,omitempty"`
}

// ------------------------------------------------------------------
// alo=<alo> の指定
// ------------------------------------------------------------------

// AloSpecKind は外表面総合熱伝達率 `alo=` の指定種別。
type AloSpecKind int

const (
	// AloSpecUnset は未指定。上位の既定値を継承する。
	AloSpecUnset AloSpecKind = iota
	// AloSpecCalc は `alo=Calc`。風速から計算する。
	AloSpecCalc
	// AloSpecValue は `alo=<数値>`。固定値。
	AloSpecValue
	// AloSpecName は `alo=<名前>`。スケジュール名または内部変数名。
	AloSpecName
)

// AloSpec は外表面総合熱伝達率 `alo=<alo>` の指定内容。
//
// 入力ファイルではこの位置に「数値」「Calc」「スケジュール名」「内部変数名」の
// いずれもが書けるため、DTO では種別を明示して保持する。
// スケジュール名は**名前のまま**保持し、buildExsrf が SCHDL を引いて
// `&SCHDL.Val[k]` に解決する(DTO 自身はポインタを持たない)。
type AloSpec struct {
	Kind AloSpecKind `json:"kind,omitempty"`
	// Value は Kind == AloSpecValue のときの固定値 [W/(m2·K)]。
	Value float64 `json:"value,omitempty"`
	// Name は Kind == AloSpecName のときのスケジュール名または内部変数名。
	Name string `json:"name,omitempty"`
}

// AloCalc は `alo=Calc`(風速から計算)を表す AloSpec を返す。
func AloCalc() AloSpec { return AloSpec{Kind: AloSpecCalc} }

// AloValue は固定値 v [W/(m2·K)] を表す AloSpec を返す。
func AloValue(v float64) AloSpec { return AloSpec{Kind: AloSpecValue, Value: v} }

// AloRef はスケジュール名(または内部変数名)による指定を表す AloSpec を返す。
func AloRef(name string) AloSpec { return AloSpec{Kind: AloSpecName, Name: name} }

// ------------------------------------------------------------------
// a=<azmexpr> の指定
// ------------------------------------------------------------------

// AzimuthKind は方位角 `a=` の指定種別。
type AzimuthKind int

const (
	// AzimuthUnset は未指定。0° として扱う。
	AzimuthUnset AzimuthKind = iota
	// AzimuthAbsolute は `a=<数値>`。方位角そのものを [°] で与える。
	AzimuthAbsolute
	// AzimuthRelative は `a=<name>` / `a=<name>+<deg>` / `a=<name>-<deg>`。
	// 既に定義済みの外表面 name の方位角からの偏角で与える。
	AzimuthRelative
)

// Azimuth は方位角 `a=<azmexpr>` の指定内容。
//
// 内部フィールド: EXSF.Wa [°]
type Azimuth struct {
	Kind AzimuthKind `json:"kind,omitempty"`
	// Degrees は Kind == AzimuthAbsolute なら方位角 [°]、
	// Kind == AzimuthRelative なら Ref からの符号付き偏角 [°]。
	Degrees float64 `json:"degrees,omitempty"`
	// Ref は Kind == AzimuthRelative のときの基準となる外表面名。
	// **自分より前に定義された外表面**でなければならない。
	Ref string `json:"ref,omitempty"`
}

// AzimuthDeg は方位角の数値指定(南=0°、西=+90°)を表す Azimuth を返す。
func AzimuthDeg(deg float64) Azimuth {
	return Azimuth{Kind: AzimuthAbsolute, Degrees: deg}
}

// AzimuthFrom は既定義の外表面 ref の方位角から offsetDeg [°] だけずれた
// 方位角の指定を表す Azimuth を返す。offsetDeg=0 なら ref と同一方位。
func AzimuthFrom(ref string, offsetDeg float64) Azimuth {
	return Azimuth{Kind: AzimuthRelative, Ref: ref, Degrees: offsetDeg}
}

// token は AzimuthRelative の指定を、入力ファイル上の記述 `a=...` に
// 復元した文字列を返す。参照先が見つからない場合の診断メッセージ用。
//
// 注意: 数値の表記は正規化されるため、元の .txt の綴りとは一致しないことがある
// (例: `a=south+90.0` → `a=south+90`)。診断出力のみに使うので実害はない。
func (a Azimuth) token() string {
	if a.Degrees == 0.0 {
		return "a=" + a.Ref
	}
	sign := "+"
	deg := a.Degrees
	if deg < 0.0 {
		sign = "-"
		deg = -deg
	}
	return "a=" + a.Ref + sign + strconv.FormatFloat(deg, 'f', -1, 64)
}
