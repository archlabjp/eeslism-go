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

/*   rmschd.c      */

package eeslism

import (
	"fmt"
	"math"
)

/* --------------------------------------------- */

/*  窓の熱抵抗の変更 */

// Windowschdlr は毎時刻、各窓面(ble=='W')で使う窓を選び、その WINDOW の
// Eo/Ei/tgtn/Bn/Rwall を RMSRF に書き込み CAPwall を 0 にする。構築時に決まる
// 入力値の置き場(rmsrfInput)を毎時刻書き換える点に注意。
// 選択は切替スケジュール(`-W D:窓1 N:窓2 sw=切替名`)の記号で行い、
// 動的カーテン(`if (条件) 窓名`)の条件が成立すればそちらを優先する。
//
// 既知の不完全さ(いずれも C版と同じ挙動):
//   - 放射熱交換(radex)は Emrk が立たないため初回しか計算されず、Ei の切替は効かない。
//   - 窓の FI/FO は mrk が立つまで再計算されず、Rwall の切替がすぐには反映されない。
//   - RMSRF.window(入射角特性 Cidtype)と RStrans は構築時の最後の候補窓のまま。
//   - 現在の記号が候補窓の記号に無いと、C版は fnd[-1] を読む未定義動作、Go版は入力エラーで終了する。
func Windowschdlr(isw []ControlSWType, windows []*WINDOW, ds []*RMSRF) {
	for i := range ds {
		sd := ds[i]

		// 壁体の種類が窓の場合
		if sd.ble == BLE_Window {
			nsw := len(sd.fnmrk)

			// デフォルトの窓
			j := 0

			// 窓の選択は条件による切り替えが優先される
			// スケジュールによる窓の変更
			if nsw > 1 {
				if sd.fnsw < 0 || sd.fnsw >= len(isw) {
					// 候補窓が複数あるのに窓切替スケジュールが無い(sw= を省略し、
					// SCHTB の %s -s も無い)。C版は isw(NULL)を参照して落ちる。
					// Go 版は入力エラー(終了コード 1)。
					room := ""
					if sd.room != nil {
						room = sd.room.Name
					}
					eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<Windowschdlr>",
						fmt.Sprintf("Room=%s %s sw=", room, sd.Name)))
				}
				var err error
				j, err = iswmode(rune(isw[sd.fnsw]), sd.fnmrk)
				if err != nil {
					// 窓切替スケジュールの現在の記号が候補窓の記号(sw= の指定)に無い。
					// C版は fnd[-1] を読む未定義動作。Go 版は入力エラー(終了コード 1)。
					room := ""
					if sd.room != nil {
						room = sd.room.Name
					}
					eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<Windowschdlr>",
						fmt.Sprintf("Room=%s %s sw=%c", room, sd.Name, rune(isw[sd.fnsw]))))
				}
			}

			w := windows[sd.fnd[j]]

			// 動的な窓の変更
			if sd.ifwin != nil {
				// 条件の確認
				if contrlif(sd.Ctlif) != 0 {
					w = sd.ifwin
				}
			}

			sd.Eo = w.Eo
			sd.Ei = w.Ei
			sd.tgtn = w.tgtn
			sd.Bn = w.Bn
			sd.Rwall = w.Rwall
			sd.CAPwall = 0.0
		}
	}
}

/* --------------------------------------------- */

// 室内発熱の計算
func (Room *ROOM) Qischdlr(Simc *SIMCONTL) {
	Ht := [9]float64{92, 106, 119, 131, 145, 198, 226, 264, 383}
	Hs24 := [9]float64{58, 62, 63, 64, 69, 76, 83, 99, 137}
	d := [9]float64{3.5, 3.6, 4.0, 4.2, 4.4, 6.5, 7.0, 7.3, 6.3}

	Room.Hc = 0.0
	Room.Hr = 0.0
	Room.HL = 0.0
	Room.Lc = 0.0
	Room.Lr = 0.0
	Room.Ac = 0.0
	Room.Ar = 0.0
	Room.AL = 0.0

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "<Qischdlr> Name=%s\n", Room.Name)
	}

	if Room.Hmsch != nil && *Room.Hmsch > 0.0 {
		N := Room.Nhm * *Room.Hmsch

		if N > 0 && Room.Hmwksch != nil {
			// 作業強度は 1〜9 の整数(表の番号)。C版は `(int)値 - 1` を添字にし、値が 0 以下なら
			// 人体発熱を 0 にして黙って続け、0<値<1 と 10 以上は警告のあと配列の範囲外を読み、
			// 小数は切り捨てる。在室しているときの作業強度は、この範囲外をすべて入力エラーにする。
			// 値はスケジュールを通した実行時の値なので、ここ(毎時刻)で検査する。
			v := *Room.Hmwksch
			if !(v >= 1.0 && v <= 9.0 && v == math.Trunc(v)) {
				s := fmt.Sprintf("Room=%s 作業強度=%g 在室時の作業強度(RESI の H= の作業強度設定値)は 1〜9 の整数にしてください", Room.Name, v)
				inputErrorExit(Simc.msg(), "<Qischdlr>", s, 1)
			}
			wk := int(v) - 1

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "wk=%d\n", wk)
			}

			if Room.cmp == nil || len(Room.cmp.Elouts) == 0 {
				// 室の要素(SYSCMP)が作られていない壊れた入力(C版は NULL を参照して落ちる)
				inputErrorExit(Simc.msg(), "<Qischdlr>", fmt.Sprintf("Room=%s 室の要素がありません", Room.Name), 1)
			}
			Eo := Room.cmp.Elouts
			Tr := Room.Tr // 自然室温計算時は前時刻の室温で顕熱・潜熱分離する
			// 室温が高温となるときに、顕熱が負になるのを回避
			if Eo[0].Control == LOAD_SW {
				Tr = Room.rmld.Tset
			}

			Q := dmax((Hs24[wk]-d[wk]*(Tr-24.0)), 0.) * N
			Room.Hc = Q * 0.5
			Room.Hr = Q * 0.5
			Room.HL = Ht[wk]*N - Q

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "Hc=%f Hr=%f HL=%f\n", Room.Hc, Room.Hr, Room.HL)
			}
		}
	}

	if Room.Lightsch != nil && *Room.Lightsch > 0.0 {
		Q := Room.Light * *Room.Lightsch
		Room.Lc = Q * 0.5
		Room.Lr = Q * 0.5
	} else {
		Room.Lc = 0.0
		Room.Lr = 0.0
	}

	if Room.Assch != nil && *Room.Assch > 0.0 {
		Room.Ac = Room.Apsc * *Room.Assch
		Room.Ar = Room.Apsr * *Room.Assch
	} else {
		Room.Ac = 0.0
		Room.Ar = 0.0
	}

	if Room.Alsch != nil && *Room.Alsch > 0.0 {
		Room.AL = Room.Apl * *Room.Alsch
	} else {
		Room.AL = 0.0
	}
}

/* -------------------------------------------------------- */

/*  換気量の設定     */

func Vtschdlr(rooms []*ROOM) {
	for i := range rooms {
		Gvi := 0.0
		Gve := 0.0

		if rooms[i].Visc != nil && *rooms[i].Visc > 0.0 {
			Gvi = rooms[i].Gvi * *rooms[i].Visc
		} else {
			Gvi = 0.0
		}

		if rooms[i].Vesc != nil && *rooms[i].Vesc > 0.0 {
			Gve = rooms[i].Gve * *rooms[i].Vesc
		} else {
			Gve = 0.0
		}

		rooms[i].Gvent = Gvi + Gve
	}
}
