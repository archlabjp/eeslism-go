/*
dto_resi.go (RESI セクションの DTO)

RESI セクション(居住者スケジュール)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/RESI.md を参照。

	RESI
	    LD      H=(1,LDResi,3) ;
	    MBroom  H=(1,MBResi,3)  comfrt=(Met,Clo,Wv) ;
	*

対応する内部モデルは ROOM の在室者関係フィールド(Nhm/Hmsch/Hmwksch/
Metsch/Closch/Wvsch/setpri)。変換は buildResi (blrmresid.go) が行う。

# ROOM を後から書き換えるセクション

RAICH/VENT・RESI・APPL はいずれも独立した内部モデルを持たず、
**ROOM セクションで既に生成された `Rmvls.Room` を後から書き換える**。
DTO が持つのは室名とスケジュール名の文字列だけで、添字・ポインタへの解決は
buildResi が行う(dto_vent.go 冒頭のコメントも参照)。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// ResiInput は RESI セクション全体の入力を表す DTO。
//
// 内部モデルは持たず、`Rmvls.Room`(既に構築済み)を書き換える。
type ResiInput struct {
	// Rooms は室ごとの居住者設定。同じ室が2回現れた場合は後勝ち(C版と同じ)。
	Rooms []ResiDef `json:"rooms,omitempty"`
}

// ResiDef は RESI の1論理行、すなわち1室分の居住者設定を表す DTO。
type ResiDef struct {
	// RoomName は室名。ROOM セクションで定義された室名を指す。
	RoomName string `json:"roomName"`

	// Human は `H=(<基準人数>,<在室率設定値名>,<作業強度設定値名>)` 人体発熱。
	// nil ならこの行に `H=` が書かれなかったことを意味する。
	//
	// 内部フィールド: ROOM.Nhm / ROOM.Hmsch / ROOM.Hmwksch
	Human *ResiHuman `json:"human,omitempty"`

	// Comfort は `comfrt=(<代謝率設定値名>,<着衣量設定値名>,<室内風速設定値名>)`
	// 熱環境条件。nil ならこの行に `comfrt=` が書かれなかったことを意味する。
	//
	// **このキーを1つでも書くと PMV の出力が有効になる**
	// (buildResi が `*pmvpri = 1`、`SIMCONTL.SETprint` が真なら
	// さらに ROOM.setpri を立てる)。
	//
	// 内部フィールド: ROOM.Metsch / ROOM.Closch / ROOM.Wvsch / ROOM.setpri
	Comfort *ResiComfort `json:"comfort,omitempty"`
}

// ResiHuman は `H=(<基準人数>,<在室率設定値名>,<作業強度設定値名>)` を表す DTO。
//
// 実際の在室人数は「基準人数 × 在室率設定値」で計算される。
type ResiHuman struct {
	// Count は基準人数 [人]。
	//
	// 内部フィールド: ROOM.Nhm
	Count float64 `json:"count"`

	// OccupancyScheduleName は在室率の設定値スケジュール名。
	// SCHNM で定義された名前でなければ内部変数名として envptr で解決される。
	//
	// 内部フィールド: ROOM.Hmsch
	OccupancyScheduleName string `json:"occupancyScheduleName"`

	// WorkLevelScheduleName は作業強度の設定値スケジュール名。
	//
	// 内部フィールド: ROOM.Hmwksch
	WorkLevelScheduleName string `json:"workLevelScheduleName"`
}

// ResiComfort は `comfrt=(<代謝率>,<着衣量>,<室内風速>)` を表す DTO。
//
// 3項目とも数値ではなく**設定値スケジュール名(または内部変数名)**である。
type ResiComfort struct {
	// MetScheduleName は代謝率(Met値)の設定値スケジュール名。
	//
	// 内部フィールド: ROOM.Metsch
	MetScheduleName string `json:"metScheduleName"`

	// CloScheduleName は着衣量(Clo値)の設定値スケジュール名。
	//
	// 内部フィールド: ROOM.Closch
	CloScheduleName string `json:"cloScheduleName"`

	// WindVelocityScheduleName は室内風速の設定値スケジュール名。
	//
	// 内部フィールド: ROOM.Wvsch
	WindVelocityScheduleName string `json:"windVelocityScheduleName"`
}
