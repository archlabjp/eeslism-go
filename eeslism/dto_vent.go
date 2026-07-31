/*
dto_vent.go (RAICH/VENT セクションの DTO)

RAICH/VENT セクション(外気導入量・すきま風量・室間相互換気量)の入力を、
テキスト形式に依存しない Go の値として表現します。書式仕様は format/VENT.md を参照。

	VENT
	    Attic   Inf=(1.07E-02,Infschdl) ;
	    LD      Vent=(0.04,LDVent)  Inf=(1.72E-02,Infschdl) ;
	    LD - Hall1F  v=AchSchdl ;
	*

対応する内部モデルは ROOM の換気関係フィールド(Gve/Vesc/Gvi/Visc)と ACHIR
(build.go)。変換は buildVent (blrmvent.go) が行う。

# ROOM を後から書き換えるセクション

RAICH/VENT・RESI・APPL はいずれも独立した内部モデルを持たず、
**ROOM セクションで既に生成された `Rmvls.Room` を後から書き換える**。
したがって buildVent は `[]*ROOM` を受け取り、室名でその中を引く。
規範どおり DTO が持つのは室名とスケジュール名の**文字列だけ**で、
添字・ポインタへの解決は buildVent が行う。

# 2つの入力形式

RAICH/VENT セクションの1論理行には2つの形式がある(C版 blrmvent.c の
`strchr(s,'=')` による分岐に対応)。

	<室名> Vent=(<基準値>,<設定値名>) Inf=(<基準値>,<設定値名>) ;   … VentDef
	<室名1> - <室名2> v=<設定値名> ;                                … InterRoomVentDef

前者は室名の次のトークンに `=` を含み、後者は含まない。
DTO では意味が異なるので別のリストに分ける。同じリスト内では記述順を保つ
(室間相互換気は ACHIR の並び順が ROOM.cmp.Elins の並び順を決めるため、
順序に意味がある)。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// VentInput は RAICH/VENT セクション全体の入力を表す DTO。
//
// 内部モデルは持たず、`Rmvls.Room`(既に構築済み)を書き換える。
type VentInput struct {
	// Rooms は室ごとの外気導入量・すきま風量の設定。
	// 同じ室が2回現れた場合は後勝ち(C版と同じ)。
	//
	// 内部フィールド: ROOM.Gve / ROOM.Vesc / ROOM.Gvi / ROOM.Visc
	Rooms []VentDef `json:"rooms,omitempty"`

	// InterRooms は室間相互換気の結線。**記述順に意味がある**
	// (ROOM.achr への追加順が ROOM.Nachr の添字、ひいては
	// COMPNT.Elins の並び順になるため)。
	//
	// 内部フィールド: ROOM.achr / ROOM.Nachr
	InterRooms []InterRoomVentDef `json:"interRooms,omitempty"`
}

// VentDef は RAICH/VENT の1論理行、すなわち1室分の換気設定を表す DTO。
type VentDef struct {
	// RoomName は室名。ROOM セクションで定義された室名を指す。
	//
	// 内部フィールド: (buildVent が `Rmvls.Room` の添字に解決する)
	RoomName string `json:"roomName"`

	// Vent は `Vent=(<基準値>,<設定値名>)` 外気導入量(機械換気)。
	// nil ならこの行に `Vent=` が書かれなかったことを意味し、
	// buildVent は ROOM の既定値(Gve=0.0 / Vesc=nil)に触れない。
	//
	// 内部フィールド: ROOM.Gve / ROOM.Vesc
	Vent *VentAirFlow `json:"vent,omitempty"`

	// Inf は `Inf=(<基準値>,<設定値名>)` すきま風量。
	// nil ならこの行に `Inf=` が書かれなかったことを意味する。
	//
	// 内部フィールド: ROOM.Gvi / ROOM.Visc
	Inf *VentAirFlow `json:"inf,omitempty"`
}

// VentAirFlow は `(<基準値>,<設定値名>)` の組を表す DTO。
//
// 実際の換気量は「基準値 × 設定値」で計算される。
type VentAirFlow struct {
	// Rate は基準風量 [kg/s]。単位は入力ファイルのまま。
	//
	// 内部フィールド: ROOM.Gve(Vent) / ROOM.Gvi(Inf)
	Rate float64 `json:"rate"`

	// ScheduleName は設定値スケジュール名。SCHNM で定義された名前でなければ
	// 内部変数名として envptr で解決される(EXSRF/ROOM と同じ規約)。
	//
	// 内部フィールド: ROOM.Vesc(Vent) / ROOM.Visc(Inf)
	ScheduleName string `json:"scheduleName"`
}

// InterRoomVentDef は室間相互換気 `<室名1> - <室名2> v=<設定値名> ;` を表す DTO。
//
// 2室の間で双方向に空気が入れ替わることを表し、buildVent は
// **両方の室に1つずつ ACHIR を追加する**(C版 blrmvent.c の `case '-'` と同じ)。
type InterRoomVentDef struct {
	// RoomName1 は行頭に書いた側の室名。
	RoomName1 string `json:"roomName1"`

	// RoomName2 は `-` の後に書いた側の室名。
	RoomName2 string `json:"roomName2"`

	// ScheduleName は `v=` に書く室間相互換気量の設定値スケジュール名 [kg/s]。
	//
	// ここだけは envptr フォールバックが無く、**SCHNM で定義された
	// スケジュール名でなければならない**。内部モデル ACHIR が持つのは
	// ポインタではなくスケジュール表の添字(`ACHIR.sch`)で、
	// 毎ステップ Aichschdlr が `val[sch]` を引くためである。
	//
	// 内部フィールド: ACHIR.sch
	ScheduleName string `json:"scheduleName"`
}
