//This file is part of EESLISM.
//
//Foobar is free software : you can redistribute itand /or modify
//it under the terms of the GNU General Public License as published by
//the Free Software Foundation, either version 3 of the License, or
//(at your option) any later version.
//
//Foobar is distributed in the hope that it will be useful,
//but WITHOUT ANY WARRANTY; without even the implied warranty of
//MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.See the
//GNU General Public License for more details.
//
//You should have received a copy of the GNU General Public License
//along with Foobar.If not, see < https://www.gnu.org/licenses/>.

/* rmvent.c  */
package eeslism

import (
	"fmt"
	"regexp"
	"strings"
)

/* ------------------------------------------------------------------ */

/*
Ventdata (Ventilation Data Input)

この関数は、各室の外気導入量（換気量）とすきま風量を設定するためのデータを読み込み、
対応する室の構造体に格納します。
これらの換気量は、室内の熱負荷計算、空気質評価、およびエネルギー消費量予測において重要な要素です。

建築環境工学的な観点:
  - **換気量の設定 (Vent)**:
    換気は、室内の汚染物質（CO2、VOCなど）を排出し、新鮮な外気を導入することで、
    室内空気質を維持するために不可欠です。
    また、換気によって室内の熱が排出されたり、外気の熱が導入されたりするため、
    建物の熱負荷にも大きく影響します。
    `Rm.Gve`は基準となる換気量（質量流量[kg/s]）を示し、
    `Rm.Vesc`は時間帯によって換気量を変化させるためのスケジュール設定値を示唆します。
    これにより、居住者の在室状況や活動レベルに応じた適切な換気計画をモデル化できます。
  - **すきま風量の設定 (Inf)**:
    すきま風（infiltration）は、建物の隙間から非意図的に侵入する外気のことです。
    これは、建物の気密性能に依存し、特に冬季の暖房負荷や夏季の冷房負荷に大きな影響を与えます。
    `Rm.Gvi`は基準となるすきま風量、`Rm.Visc`はすきま風量のスケジュール設定値を示唆します。
    すきま風は、計画的な換気とは異なり、制御が難しいため、
    建物の設計段階での気密性の確保が重要となります。
  - **室内空気質と熱負荷のバランス**: 換気量を適切に設定することは、
    室内空気質を確保しつつ、過剰な換気による熱損失（または熱取得）を抑え、
    省エネルギーと快適性を両立させる上で重要です。
    この関数で設定される換気データは、これらのバランスを評価するための基礎となります。
  - **スケジュール制御**: 換気量やすきま風量をスケジュールで制御できることは、
    実際の建物の運用状況をより忠実に再現するために重要です。
    例えば、夜間や不在時には換気量を絞ることで、エネルギー消費を削減できます。

この関数は、建物の換気計画をモデル化し、
室内空気質、熱負荷、およびエネルギー消費量を評価するための重要なデータ入力機能を提供します。

# DTO 層について

処理は次の2段に分割されている(doc/library_api_design.md 判断1)。

	parseVent : RAICH/VENT セクションのトークン列 → VentInput (DTO)
	buildVent : VentInput (DTO) → ROOM の換気フィールドと ACHIR

DTO から直接モデルを組み立てたい場合は buildVent を単独で呼べばよい。
テキスト経路も必ずこの2段を通るため、比較テストが DTO→構築 を毎回検証する。
*/
func Ventdata(fi *EeTokens, Schdl *SCHDL, Room []*ROOM, Simc *SIMCONTL) {
	buildVent(liftedVent(parseVent(fi, Simc.msg())), Schdl, Room, Simc)
}

// ventAirFlowRegex は `Vent=` / `Inf=` の値 `(<基準値>,<設定値名>)` を分解する。
//
// C版 blrmvent.c は `sscanf(st+1, "(%lf,%[^)])", &val, ss)` で読む。
// `%[^)]` は `)` 以外を貪欲に読むためスケジュール名にカンマを含められるが、
// 現行 Go 版の `([^,]+)` は含められない。スケジュール名にカンマを書ける
// 書式ではないので、分割にあたって挙動は変えていない。
// 値全体が `(...)` であることを求める(`0.3` や `(0.3,sch)x` は書式に合わないものとして止める)。
var ventAirFlowRegex = regexp.MustCompile(`^\(([^,()]+),([^,()]+)\)$`)

/*
parseVent は RAICH/VENT セクションのトークン列を解釈して DTO を返す。

ここでは字句解釈だけを行い、室名・スケジュール名の解決と ACHIR の結線は
一切行わない(すべて buildVent の担当)。

# 1論理行 = 1エントリ、2つの形式

`;` で区切られた論理行ごとにエントリを1つ作る。室名の次のトークンが
`=` を含むかどうかで2つの形式に分かれる(C版 blrmvent.c の
`if ((st = strchr(s,'=')) != 0)` に対応)。

	<室名> Vent=(...) Inf=(...) ;    → VentInput.Rooms
	<室名1> - <室名2> v=<設定値名> ; → VentInput.InterRooms(室間相互換気)

# キーの解析について

C版はいずれも `strcmp` の完全一致(`"Vent"` / `"Inf"`)なので、
WALL や PCM で問題になった `strncmp` 前方一致との差は存在しない。

# 室間相互換気の構文について【C版パリティの回復】

分割前の Go 版は論理行のトークンをすべて `key=value` とみなしており、
`-` のような `=` を含まないトークンで index out of range の panic を
起こしていた(= C版にある室間相互換気の入力構文が使えなかった)。
DTO 化にあたって C版 blrmvent.c の `else` 節に相当する解析を実装している。
実データに該当構文を使うものは無いため、比較テストの数値には影響しない。
*/
func parseVent(fi *EeTokens, ferr msgOut) *VentInput {
	in := new(VentInput)
	var lines, interLines []int // in.Rooms・in.InterRooms の元の行

	for fi.IsEnd() == false {
		line := fi.GetLogicalLine()
		if len(line) == 0 {
			continue
		}
		if line[0] == "*" {
			break
		}

		// 室名
		name1 := line[0]

		// 室名の次のトークンが `=` を含まなければ室間相互換気の行。
		// C版の `c = *s` は連結記号(`-`)の1文字目だけを見る。
		if len(line) >= 2 && line[1] != ";" && !strings.Contains(line[1], "=") {
			d := parseInterRoomVent(line, ferr)
			in.InterRooms = append(in.InterRooms, d)
			interLines = append(interLines, fi.lastLine())
			continue
		}

		vd := VentDef{RoomName: name1}
		lines = append(lines, fi.lastLine())

		if len(line) >= 2 {
			for _, s := range line[1 : len(line)-1] {
				_ss := strings.SplitN(s, "=", 2)
				if len(_ss) < 2 {
					// C版は strchr(s,'=') の NULL を参照して落ちる
					inputErrorExit(ferr, "<Ventedata>", fmt.Sprintf("Room=%s  %s", name1, s), 1)
				}
				key := _ss[0]
				valstr := _ss[1]

				switch key {
				case "Vent":
					// 換気量
					// Vent=(基準値[kg/s],換気量設定値名)
					vd.Vent = parseVentAirFlow(name1, s, valstr, ferr)

				case "Inf":
					// すきま風
					// Inf=(基準値[kg/s],隙間風量設定値名)
					vd.Inf = parseVentAirFlow(name1, s, valstr, ferr)

				default:
					// C版は警告して読み捨てる
					err := fmt.Sprintf("Room=%s  %s 不明なキーです(Vent= か Inf=)", name1, s)
					inputErrorExit(ferr, "<Ventedata>", err, 1)
				}
			}
		}

		in.Rooms = append(in.Rooms, vd)
	}

	markLines(fi, in.Rooms, lines)
	markLines(fi, in.InterRooms, interLines)
	return in
}

// parseVentAirFlow は `(<基準値>,<設定値名>)` を読む。room は室名、tok は `Vent=...` のトークン。
// 書式に合わない場合は入力エラーで止める(旧 Go 版は "No match found." と出して読み捨てていた)。
func parseVentAirFlow(room, tok, valstr string, ferr msgOut) *VentAirFlow {
	match := ventAirFlowRegex.FindStringSubmatch(valstr)
	if len(match) != 3 {
		key := tok[:strings.Index(tok, "=")]
		inputErrorExit(ferr, "<Ventedata>", fmt.Sprintf("Room=%s  %s 書式は %s=(<基準値[kg/s]>,<設定値名>)", room, tok, key), 1)
	}

	// 基準値[kg/s]
	rate, err := readFloat(match[1])
	if err != nil {
		// C版は sscanf の読み損ねを検査せず続行する
		inputErrorExit(ferr, "<Ventedata>", fmt.Sprintf("Room=%s  %s 基準値が数値ではありません", room, tok), 1)
	}

	// 設定値名
	return &VentAirFlow{Rate: rate, ScheduleName: match[2]}
}

// parseInterRoomVent は室間相互換気の行 `<室名1> - <室名2> v=<設定値名> ;` を読む。
//
// C版 blrmvent.c は `fscanf(fi, " %s v= %s ;", name2, s)` で読み、
// 連結記号については `switch (c)` の `case '-'` だけを処理する
// (`'>'` `'<'` はコメントアウトされており、その他の記号は黙って無視される)。
// Go 版は不正な連結記号・書式に合わない行を入力エラーで止める。
func parseInterRoomVent(line []string, ferr msgOut) InterRoomVentDef {
	E := fmt.Sprintf(ERRFMT, "RAICH or VENT")

	// 書式は `<室名1> - <室名2> v=<設定値名> ;`(line は終端の `;` を含む)
	// C版は fscanf で読み、合わない行は読み違えたまま続ける・不正な連結記号は黙って無視する。
	const form = " (室間相互換気の書式は <室名1> - <室名2> v=<設定値名> ;)"
	if len(line) != 5 || line[4] != ";" {
		inputErrorExit(ferr, "<Ventedata>", E+strings.Join(line, " ")+form, 1)
	}

	// 連結記号
	if line[1] != "-" {
		inputErrorExit(ferr, "<Ventedata>", E+line[1]+form, 1)
	}

	// 室間相互換気量の設定値名 `v=<設定値名>`
	if !strings.HasPrefix(line[3], "v=") || len(line[3]) == len("v=") {
		inputErrorExit(ferr, "<Ventedata>", E+line[3]+form, 1)
	}

	return InterRoomVentDef{
		RoomName1:    line[0],
		RoomName2:    line[2],
		ScheduleName: line[3][len("v="):],
	}
}

/*
buildVent は RAICH/VENT を Building の室の Ventilation・InterRoomVents から内部モデルに反映する。

テキスト経路(Ventdata・buildModel。VENT の DTO を lift した Building。行ごとに仮の室を作るので、
行の順に室を引く)と Building 経路(Run。室の並びの順)が共有する唯一の構築処理(building_build.go)。
このセクションは独自の内部モデルを持たず、**ROOM セクションで構築済みの
`Room` を書き換える**。ここで行うこと:

  - 室名 → `Room` の添字の解決
  - 設定値スケジュール名 → `&Schdl.Val[k]`(外れたら envptr)の解決
  - 室間相互換気 ACHIR の結線(両方の室に1つずつ追加する)

# ACHIR の追加順

C版 blrmvent.c の `case '-'` は **室2側 → 室1側の順**に ACHIR を1つずつ
追加する。ACHIR の並び順(ROOM.achr の添字)が COMPNT.Elins の並び順を
決める(eecmpdat_s.go の `Nin = 2*len(achr) + len(trnx) + len(rmpnl)`)ため、順序に意味がある。
buildRoom は `Rm.achr` を長さ0・容量 Nroom のスライスで用意するだけなので、
ここで append する。
*/
func buildVent(b *Building, Schdl *SCHDL, Room []*ROOM, Simc *SIMCONTL) {
	E := fmt.Sprintf(ERRFMT, "RAICH or VENT")
	refs := b.refs()

	for _, r := range b.Rooms.items {
		vd := r.Ventilation
		if vd == nil {
			continue
		}

		// 室検索
		ri, err := idroom(r.Name, Room, E+r.Name, Simc.msg())
		if err != nil {
			// idroom が C版と同じ "<idroom>" のメッセージを出し済み(C版は -1 のまま続行して未定義動作)
			Preexit(Simc.stdout())
			eeslismExit(1)
		}
		Rm := Room[ri] //室の参照

		if vd.Outdoor != nil {
			Rm.Gve = vd.Outdoor.Rate
			Rm.Vesc = roomValPtr(refs.value(vd.Outdoor.Schedule), Schdl, Simc)
		}

		if vd.Infiltration != nil {
			Rm.Gvi = vd.Infiltration.Rate
			Rm.Visc = roomValPtr(refs.value(vd.Infiltration.Schedule), Schdl, Simc)
		}
	}

	for _, irv := range b.InterRoomVents.items {
		name1 := lowerName(refs, &b.Rooms, irv.Room1, "室")
		name2 := lowerName(refs, &b.Rooms, irv.Room2, "室")
		schName := refs.scheduleName(irv.Schedule)

		i1, err := idroom(name1, Room, E+name1, Simc.msg())
		if err != nil {
			// idroom が "<idroom>" のメッセージを出し済み(C版は -1 のまま続行して未定義動作)
			Preexit(Simc.stdout())
			eeslismExit(1)
		}
		i2, err := idroom(name2, Room, E+name2, Simc.msg())
		if err != nil {
			// idroom が "<idroom>" のメッセージを出し済み(C版は -1 のまま続行して未定義動作)
			Preexit(Simc.stdout())
			eeslismExit(1)
		}

		// 室間相互換気量は毎ステップ Aichschdlr が `val[sch]` を引くため、
		// ポインタではなくスケジュール表の添字で持つ。
		// したがって envptr のフォールバックは無い。
		v, err := idsch(schName, Schdl.Sch, E+schName, Simc.msg())
		if err != nil {
			// C版は -1 のまま結線して実行時に範囲外参照する。
			// idsch がメッセージを出し済み。入力エラーで止める。
			inputErrorExit(Simc.msg(), "<Ventedata>", fmt.Sprintf("%s - %s v=%s 設定値スケジュール %s が SCHTB/SCHNM にありません", name1, name2, schName, schName), 1)
		}

		// C版 blrmvent.c `case '-'` と同じ順序(室2 → 室1)で追加する
		Room[i2].achr = append(Room[i2].achr, &ACHIR{rm: i1, room: Room[i1], sch: v})

		Room[i1].achr = append(Room[i1].achr, &ACHIR{rm: i2, room: Room[i2], sch: v})
	}
}

/* ------------------------------------------------------------------ */

/*
Aichschdlr (Air Change Schedule for Room-to-Room Ventilation)

この関数は、室間相互換気量（隣接する室間での空気の移動量）をスケジュールに基づいて設定します。
これは、複数の室からなる建物において、各室の熱負荷や空気質を評価する上で重要な要素です。

建築環境工学的な観点:
  - **室間相互換気**: 建物内では、ドアの開閉、内部の圧力差、あるいは意図的な開口部を通じて、
    室間で空気が移動します。
    この室間相互換気は、ある室の熱や汚染物質が隣の室へ移動する経路となり、
    各室の熱負荷や室内空気質に影響を与えます。
  - **スケジュール制御**: `val`パラメータは、時間帯や季節に応じて室間相互換気量を変化させるためのスケジュール値を示唆します。
    例えば、昼間はドアを開放して換気を促進し、夜間は閉鎖して熱の移動を抑えるといった運用をモデル化できます。
    `achr.Gvr`は、実際に適用される室間相互換気量（質量流量）を表します。
  - **熱負荷と空気質の相互作用**: 室間相互換気は、
  - **熱負荷**: 温度差のある室間で空気が移動することで、熱が輸送されます。
    これにより、ある室の暖房負荷が隣室に影響を与えたり、冷房負荷が軽減されたりする可能性があります。
  - **室内空気質**: 汚染物質（例: CO2、臭気）が排出される室から隣室へ移動することで、
    建物全体の空気質分布に影響を与えます。
    特に、汚染源のある室とそうでない室が隣接する場合に重要です。
  - **ゾーン間の熱・物質移動**: 複数のゾーン（室）からなる建物のエネルギーシミュレーションにおいて、
    ゾーン間の熱・物質移動を正確にモデル化することは、
    建物全体のエネルギー消費量や室内環境の評価精度を向上させる上で不可欠です。

この関数は、建物内の空気の流れと熱・物質移動をモデル化し、
各室の熱負荷、室内空気質、および建物全体のエネルギー性能を評価するための重要な機能を提供します。
*/
func Aichschdlr(val []float64, rooms []*ROOM) {
	for i := range rooms {
		room := rooms[i]

		for j := 0; j < len(room.achr); j++ {
			achr := room.achr[j]
			v := val[achr.sch]
			if v > 0.0 {
				achr.Gvr = v
			} else {
				achr.Gvr = 0.0
			}
		}
	}
}
