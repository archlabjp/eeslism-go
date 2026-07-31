/*
dto_appl.go (APPL セクションの DTO)

APPL セクション(照明・機器利用スケジュール)の入力を、テキスト形式に依存しない
Go の値として表現します。書式仕様は format/APPL.md を参照。

	APPL
	    LD  L=(300,F,LightSch)  As=(150,50,AppSch)  Al=(30,AppSch) ;
	    K   AE=(600,CookSch)    AG=(1200,CookSch) ;
	*

対応する内部モデルは ROOM の内部発熱関係フィールド(Light/Ltyp/Lightsch/
Apsc/Apsr/Assch/Apl/Alsch/AE/AEsch/AG/AGsch)。
変換は buildAppl (blrmresid.go) が行う。

# ROOM を後から書き換えるセクション

RAICH/VENT・RESI・APPL はいずれも独立した内部モデルを持たず、
**ROOM セクションで既に生成された `Rmvls.Room` を後から書き換える**。
DTO が持つのは室名とスケジュール名の文字列だけで、添字・ポインタへの解決は
buildAppl が行う(dto_vent.go 冒頭のコメントも参照)。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// ApplInput は APPL セクション全体の入力を表す DTO。
//
// 内部モデルは持たず、`Rmvls.Room`(既に構築済み)を書き換える。
type ApplInput struct {
	// Rooms は室ごとの照明・機器設定。同じ室が2回現れた場合は後勝ち(C版と同じ)。
	Rooms []ApplDef `json:"rooms,omitempty"`
}

// ApplDef は APPL の1論理行、すなわち1室分の照明・機器設定を表す DTO。
//
// 各項目は nil = その行にキーが書かれなかったことを意味し、
// buildAppl は ROOM の既定値(0.0 / nil)に触れない。
type ApplDef struct {
	// RoomName は室名。ROOM セクションで定義された室名を指す。
	RoomName string `json:"roomName"`

	// Light は `L=(<基準値>,<器具タイプ>,<設定値名>)` 照明。
	//
	// 内部フィールド: ROOM.Light / ROOM.Ltyp / ROOM.Lightsch
	Light *ApplLight `json:"light,omitempty"`

	// SensibleHeat は `As=(<対流成分基準値>,<放射成分基準値>,<設定値名>)` 機器顕熱。
	//
	// 内部フィールド: ROOM.Apsc / ROOM.Apsr / ROOM.Assch
	SensibleHeat *ApplSensibleHeat `json:"sensibleHeat,omitempty"`

	// LatentHeat は `Al=(<基準値>,<設定値名>)` 機器潜熱 [W]。
	//
	// 内部フィールド: ROOM.Apl / ROOM.Alsch
	LatentHeat *ApplLoad `json:"latentHeat,omitempty"`

	// Electricity は `AE=(<基準値>,<電力設定値名>)` 電力集計 [W]。
	// 室の熱収支には入らず、電力消費量の集計だけに使われる。
	//
	// 内部フィールド: ROOM.AE / ROOM.AEsch
	Electricity *ApplLoad `json:"electricity,omitempty"`

	// Gas は `AG=(<基準値>,<ガス設定値名>)` ガス集計 [W]。
	//
	// 内部フィールド: ROOM.AG / ROOM.AGsch
	Gas *ApplLoad `json:"gas,omitempty"`
}

// ApplLoad は `(<基準値>,<設定値名>)` の組を表す DTO(Al / AE / AG 共通)。
//
// 実際の発熱量・消費量は「基準値 × 設定値」で計算される。
type ApplLoad struct {
	// Value は基準値 [W]。単位は入力ファイルのまま。
	Value float64 `json:"value"`

	// ScheduleName は設定値スケジュール名。SCHNM で定義された名前でなければ
	// 内部変数名として envptr で解決される(EXSRF/ROOM と同じ規約)。
	ScheduleName string `json:"scheduleName"`
}

// ApplLight は `L=(<基準値>,<器具タイプ>,<設定値名>)` を表す DTO。
type ApplLight struct {
	// Value は照明の基準消費電力 [W]。
	//
	// 内部フィールド: ROOM.Light
	Value float64 `json:"value"`

	// Type は器具タイプ。入力ファイルに書かれた文字列をそのまま持つが、
	// **buildAppl が使うのは先頭1文字だけ**である
	// (C版は `sscanf(..., "%c", ...)` で1文字しか読まない)。
	// 空文字列なら ROOM.Ltyp は Roominit の既定値 ' ' のままになる。
	//
	// 内部フィールド: ROOM.Ltyp
	Type string `json:"type,omitempty"`

	// ScheduleName は照明入力の設定値スケジュール名。
	//
	// 内部フィールド: ROOM.Lightsch
	ScheduleName string `json:"scheduleName"`
}

// ApplSensibleHeat は `As=(<対流成分基準値>,<放射成分基準値>,<設定値名>)` を表す DTO。
type ApplSensibleHeat struct {
	// Convective は機器顕熱の対流成分基準値 [W]。
	//
	// 内部フィールド: ROOM.Apsc
	Convective float64 `json:"convective"`

	// Radiative は機器顕熱の放射成分基準値 [W]。
	//
	// 内部フィールド: ROOM.Apsr
	Radiative float64 `json:"radiative"`

	// ScheduleName は設定値スケジュール名。
	//
	// 内部フィールド: ROOM.Assch
	ScheduleName string `json:"scheduleName"`
}
