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

/*  rmresid.c   */
package eeslism

import (
	"fmt"
	"regexp"
	"strings"
)

// rmresidTuple3Regex は `(<a>,<b>,<c>)` を、rmresidTuple2Regex は `(<a>,<b>)` を分解する。
//
// C版 blrmresid.c は `sscanf` の `%[^,]` / `%[^)]` で読む。`%[^)]` は `)` 以外を
// 貪欲に読むため最後の要素にカンマを含められるが、Go 版の `([^,]+)` は含められない。
// スケジュール名にカンマを書ける書式ではないので、分割にあたって挙動は変えていない。
// 値全体が `(...)` であることを求める(`(1,a,b)x` や `(1,a,b))` は書式に合わないものとして止める)。
var (
	rmresidTuple3Regex = regexp.MustCompile(`^\(([^,()]+),([^,()]+),([^,()]+)\)$`)
	rmresidTuple2Regex = regexp.MustCompile(`^\(([^,()]+),([^,()]+)\)$`)
)

/* --------------------------------------------------------- */
/*
居住者スケジュ－ルの入力

# DTO 層について

処理は次の2段に分割されている(doc/library_api_design.md 判断1)。

	parseResi : RESI セクションのトークン列 → ResiInput (DTO)
	buildResi : ResiInput (DTO) → ROOM の在室者フィールド

DTO から直接モデルを組み立てたい場合は buildResi を単独で呼べばよい。
テキスト経路も必ずこの2段を通るため、比較テストが DTO→構築 を毎回検証する。
*/
func Residata(fi *EeTokens, schdl *SCHDL, rooms []*ROOM, pmvpri *int, simc *SIMCONTL) {
	buildResi(liftedResi(parseResi(fi, simc.msg())), schdl, rooms, pmvpri, simc)
}

/*
parseResi は RESI セクションのトークン列を解釈して DTO を返す。

ここでは字句解釈だけを行い、室名・スケジュール名の解決と
`pmvpri` / `setpri` の設定は一切行わない(すべて buildResi の担当)。

# キーの解析について

C版 blrmresid.c は `strcmp(s,"H")` / `strcmp(s,"comfrt")` の完全一致なので、
WALL や PCM で問題になった `strncmp` 前方一致との差は存在しない。

# `%s` / `%sn` の読み飛ばし

Eespre が `%s` / `%sn` で始まる論理行を bdata から除去済みなので、
実際にはここへ到達しない。分割前から存在する防御的な分岐なので残している。
*/
func parseResi(fi *EeTokens, ferr msgOut) *ResiInput {
	errFmt := fmt.Sprintf(ERRFMT, "RESI")

	in := new(ResiInput)
	var lines []int // in.Rooms の元の行

	for fi.IsEnd() == false {
		var s string
		s = fi.GetToken()
		if s == "*" {
			break
		}
		if s == "\n" {
			continue
		}
		if s == "%s" || s == "%sn" {
			fi.GetLogicalLine()
			continue
		}

		rd := ResiDef{RoomName: s}
		lines = append(lines, fi.prevLine())

		for {
			s = fi.GetToken()
			if s == ";" {
				break
			}

			errMsg := errFmt + s
			st := strings.Index(s, "=")
			if st == -1 {
				// 入力の終端・'=' の無いトークン(C版は strchr の NULL を参照して落ちる)
				inputErrorExit(ferr, "<Residata>", errMsg, 1)
			}
			stVal := s[st+1:]

			switch s[:st] {
			case "H":
				// 人体発熱
				// H=(基準人数(人),在室率設定値名,作業強度設定値名)
				match := rmresidTuple3Regex.FindStringSubmatch(stVal)
				if len(match) == 4 {
					// 基準人数(人)
					Nhm, err := readFloat(match[1])
					if err != nil {
						// C版は sscanf/atof の読み損ねを検査せず続行する
						inputErrorExit(ferr, "<Residata>", errMsg, 1)
					}

					rd.Human = &ResiHuman{
						Count:                 Nhm,
						OccupancyScheduleName: match[2], // 在室率設定値名
						WorkLevelScheduleName: match[3], // 作業強度設定値名
					}
				} else {
					// 旧 Go 版は "No match found." と出して読み捨てていた
					inputErrorExit(ferr, "<Residata>", errMsg+" 書式は H=(<基準人数>,<在室率設定値名>,<作業強度設定値名>)", 1)
				}
			case "comfrt":
				// 熱環境条件
				// comfrt=(代謝率設定値名,着衣量設定値名,室内風速設定値名)
				match := rmresidTuple3Regex.FindStringSubmatch(stVal)
				if len(match) == 4 {
					rd.Comfort = &ResiComfort{
						MetScheduleName:          match[1], // 代謝率(Met値)設定値名
						CloScheduleName:          match[2], // 着衣量(Clo値)設定値名
						WindVelocityScheduleName: match[3], // 室内風速設定値名
					}
				} else {
					// 旧 Go 版は "No match found." と出して読み捨てていた
					inputErrorExit(ferr, "<Residata>", errMsg+" 書式は comfrt=(<代謝率設定値名>,<着衣量設定値名>,<室内風速設定値名>)", 1)
				}

			default:
				// C版は警告して読み捨てる
				inputErrorExit(ferr, "<Residata>", errMsg+" 不明なキーです(H= か comfrt=)", 1)
			}
		}

		in.Rooms = append(in.Rooms, rd)
	}

	markLines(fi, in.Rooms, lines)
	return in
}

/*
buildResi は RESI を Building の室の Occupants から内部モデルに反映する。

テキスト経路(Residata・buildModel。RESI の DTO を lift した Building。行ごとに仮の室を作るので、
行の順に室を引く)と Building 経路(Run。室の並びの順)が共有する唯一の構築処理(building_build.go)。
このセクションは独自の内部モデルを持たず、**ROOM セクションで構築済みの
`rooms` を書き換える**。ここで行うこと:

  - 室名 → `rooms` の添字の解決
  - 設定値スケジュール名 → `&schdl.Val[k]`(外れたら envptr)の解決
  - `comfrt=` が1つでもあれば PMV 出力フラグ `*pmvpri` を立て、
    `SIMCONTL.SETprint` が真なら該当室の `setpri` も立てる
*/
func buildResi(b *Building, schdl *SCHDL, rooms []*ROOM, pmvpri *int, simc *SIMCONTL) {
	errFmt := fmt.Sprintf(ERRFMT, "RESI")
	refs := b.refs()

	for _, r := range b.Rooms.items {
		rd := r.Occupants
		if rd == nil {
			continue
		}

		i, err := idroom(r.Name, rooms, errFmt+r.Name, simc.msg())
		if err != nil {
			// idroom が C版と同じ "<idroom>" のメッセージを出し済み。
			// C版は -1 のまま Room-1 を参照して続行する(未定義動作)ので Go 版は停止する。
			Preexit(simc.stdout())
			eeslismExit(1)
		}
		rm := rooms[i]

		if rd.Human != nil {
			rm.Nhm = rd.Human.Count
			rm.Hmsch = roomValPtr(refs.value(rd.Human.Occupancy), schdl, simc)
			rm.Hmwksch = roomValPtr(refs.value(rd.Human.WorkLevel), schdl, simc)
		}

		if rd.Comfort != nil {
			rm.Metsch = roomValPtr(refs.value(rd.Comfort.Met), schdl, simc)
			rm.Closch = roomValPtr(refs.value(rd.Comfort.Clo), schdl, simc)
			rm.Wvsch = roomValPtr(refs.value(rd.Comfort.WindVelocity), schdl, simc)

			*pmvpri = 1
			if simc.SETprint {
				rm.setpri = true
			}
		}
	}
}

/* --------------------------------------------------------- */
/*
照明・機器利用スケジュ－ルの入力

# DTO 層について

処理は次の2段に分割されている(doc/library_api_design.md 判断1)。

	parseAppl : APPL セクションのトークン列 → ApplInput (DTO)
	buildAppl : ApplInput (DTO) → ROOM の内部発熱フィールド

DTO から直接モデルを組み立てたい場合は buildAppl を単独で呼べばよい。
テキスト経路も必ずこの2段を通るため、比較テストが DTO→構築 を毎回検証する。
*/
func Appldata(fi *EeTokens, schdl *SCHDL, rooms []*ROOM, simc *SIMCONTL) {
	buildAppl(liftedAppl(parseAppl(fi, simc.msg())), schdl, rooms, simc)
}

/*
parseAppl は APPL セクションのトークン列を解釈して DTO を返す。

ここでは字句解釈だけを行い、室名・スケジュール名の解決は一切行わない
(すべて buildAppl の担当)。

# キーの解析について

C版 blrmresid.c は `strcmp` の完全一致(`"L"` / `"As"` / `"Al"` / `"AE"` / `"AG"`)
なので、WALL や PCM で問題になった `strncmp` 前方一致との差は存在しない。

# 器具タイプ

C版は `sscanf(st+1, "(%lf,%c,%[^)])", ...)` で1文字だけ読む。
DTO は入力に書かれた文字列をそのまま持ち、先頭1文字を採るのは buildAppl の担当。
*/
func parseAppl(fi *EeTokens, ferr msgOut) *ApplInput {
	errFmt := fmt.Sprintf(ERRFMT, "APPL")

	in := new(ApplInput)
	var lines []int // in.Rooms の元の行

	for fi.IsEnd() == false {
		var s string
		s = fi.GetToken()
		if s == "*" {
			break
		}
		if s == "\n" {
			continue
		}
		if s == "%s" || s == "%sn" {
			fi.GetLogicalLine()
			continue
		}

		ad := ApplDef{RoomName: s}
		lines = append(lines, fi.prevLine())

		for fi.IsEnd() == false {
			s = fi.GetToken()
			if s == ";" {
				break
			}

			errMsg := errFmt + s
			st := strings.Index(s, "=")
			if st == -1 {
				// 入力の終端・'=' の無いトークン(C版は strchr の NULL を参照して落ちる)
				inputErrorExit(ferr, "<Appldata>", errMsg, 1)
			}
			stVal := s[st+1:]

			switch s[:st] {
			case "L":
				// 照明
				// L=(基準値[W],器具タイプ,照明入力設定値名)
				match := rmresidTuple3Regex.FindStringSubmatch(stVal)
				if len(match) == 4 {
					// 基準値[W]
					Light, err := readFloat(match[1])
					if err != nil {
						// C版は sscanf/atof の読み損ねを検査せず続行する
						inputErrorExit(ferr, "<Appldata>", errMsg, 1)
					}

					ad.Light = &ApplLight{
						Value:        Light,
						Type:         match[2], // 器具タイプ
						ScheduleName: match[3], // 照明入力設定値名
					}
				} else {
					// 旧 Go 版は "No match found." と出して読み捨てていた
					inputErrorExit(ferr, "<Appldata>", errMsg+" 書式は L=(<基準値>,<器具タイプ>,<照明入力設定値名>)", 1)
				}

			case "As":
				// 機器顕熱
				// As=(対流成分基準値[W],放射成分基準値[W],設定値名)
				match := rmresidTuple3Regex.FindStringSubmatch(stVal)
				if len(match) == 4 {
					// 対流成分基準値[W]
					Apsc, err := readFloat(match[1])
					if err != nil {
						// C版は sscanf/atof の読み損ねを検査せず続行する
						inputErrorExit(ferr, "<Appldata>", errMsg, 1)
					}

					// 放射成分基準値[W]
					Apsr, err := readFloat(match[2])
					if err != nil {
						// C版は sscanf/atof の読み損ねを検査せず続行する
						inputErrorExit(ferr, "<Appldata>", errMsg, 1)
					}

					ad.SensibleHeat = &ApplSensibleHeat{
						Convective:   Apsc,
						Radiative:    Apsr,
						ScheduleName: match[3], // 設定値名
					}
				} else {
					// 旧 Go 版は "No match found." と出して読み捨てていた
					inputErrorExit(ferr, "<Appldata>", errMsg+" 書式は As=(<対流成分基準値>,<放射成分基準値>,<設定値名>)", 1)
				}

			case "Al":
				// 機器潜熱
				// Al=(基準値[W],設定値名)
				ad.LatentHeat = parseApplLoad(stVal, errMsg, ferr)

			case "AE":
				// 電力に関する集計を行う
				// AE=(基準値[W],電力設定値名)
				ad.Electricity = parseApplLoad(stVal, errMsg, ferr)

			case "AG":
				// ガスに関する集計を行う
				// AG=(基準値[W],ガス設定値名)
				ad.Gas = parseApplLoad(stVal, errMsg, ferr)

			default:
				// C版は警告して読み捨てる
				inputErrorExit(ferr, "<Appldata>", errMsg+" 不明なキーです(L= As= Al= AE= AG= のいずれか)", 1)
			}
		}

		in.Rooms = append(in.Rooms, ad)
	}

	markLines(fi, in.Rooms, lines)
	return in
}

// parseApplLoad は `(<基準値[W]>,<設定値名>)` を読む(Al / AE / AG 共通)。
// 書式に合わない場合は入力エラーで止める(旧 Go 版は "No match found." と出して読み捨てていた)。
// errMsg はエラー表示用の `xxxxx APPL xxxxx : <トークン>`。
func parseApplLoad(stVal string, errMsg string, ferr msgOut) *ApplLoad {
	match := rmresidTuple2Regex.FindStringSubmatch(stVal)
	if len(match) != 3 {
		key := errMsg[strings.LastIndex(errMsg, " ")+1:]
		if st := strings.Index(key, "="); st >= 0 {
			key = key[:st]
		}
		inputErrorExit(ferr, "<Appldata>", errMsg+" 書式は "+key+"=(<基準値>,<設定値名>)", 1)
	}

	// 基準値[W]
	value, err := readFloat(match[1])
	if err != nil {
		// C版は sscanf の読み損ねを検査せず続行する
		inputErrorExit(ferr, "<Appldata>", fmt.Sprintf(ERRFMT, "APPL")+stVal, 1)
	}

	// 設定値名
	return &ApplLoad{Value: value, ScheduleName: match[2]}
}

/*
buildAppl は APPL を Building の室の Appliances から内部モデルに反映する。

テキスト経路(Appldata・buildModel。APPL の DTO を lift した Building。行ごとに仮の室を作るので、
行の順に室を引く)と Building 経路(Run。室の並びの順)が共有する唯一の構築処理(building_build.go)。
このセクションは独自の内部モデルを持たず、**ROOM セクションで構築済みの
`rooms` を書き換える**。ここで行うこと:

  - 室名 → `rooms` の添字の解決
  - 設定値スケジュール名 → `&schdl.Val[k]`(外れたら envptr)の解決
  - 器具タイプ文字列の先頭1文字を ROOM.Ltyp に採る
*/
func buildAppl(b *Building, schdl *SCHDL, rooms []*ROOM, simc *SIMCONTL) {
	errFmt := fmt.Sprintf(ERRFMT, "APPL")
	refs := b.refs()

	for _, r := range b.Rooms.items {
		ad := r.Appliances
		if ad == nil {
			continue
		}

		i, err := idroom(r.Name, rooms, errFmt+r.Name, simc.msg())
		if err != nil {
			// idroom が C版と同じ "<idroom>" のメッセージを出し済み(C版は -1 のまま続行して未定義動作)
			Preexit(simc.stdout())
			eeslismExit(1)
		}
		rm := rooms[i]

		if ad.Light != nil {
			rm.Light = ad.Light.Power
			// 器具タイプ。C版は1文字しか読まない。
			// 空文字列なら Roominit の既定値 ' ' のままにする。
			if ad.Light.Type != "" {
				rm.Ltyp = rune(ad.Light.Type[0])
			}
			rm.Lightsch = roomValPtr(refs.value(ad.Light.Schedule), schdl, simc)
		}

		if ad.Sensible != nil {
			rm.Apsc = ad.Sensible.Convective
			rm.Apsr = ad.Sensible.Radiative
			rm.Assch = roomValPtr(refs.value(ad.Sensible.Schedule), schdl, simc)
		}

		if ad.Latent != nil {
			rm.Apl = ad.Latent.Value
			rm.Alsch = roomValPtr(refs.value(ad.Latent.Schedule), schdl, simc)
		}

		if ad.Electricity != nil {
			rm.AE = ad.Electricity.Value
			rm.AEsch = roomValPtr(refs.value(ad.Electricity.Schedule), schdl, simc)
		}

		if ad.Gas != nil {
			rm.AG = ad.Gas.Value
			rm.AGsch = roomValPtr(refs.value(ad.Gas.Schedule), schdl, simc)
		}
	}
}
