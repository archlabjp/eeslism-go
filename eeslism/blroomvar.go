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

/*  bl_roomvar.c  */

package eeslism

import "fmt"

/*
Roomelm (Room Element Assignment)

この関数は、室間換気、放射パネル、およびシステム入力要素（空調機からの供給空気など）を、
各室の熱収支計算モデルに割り当てます。
これにより、建物全体の熱・空気の流れを統合的にモデル化できます。

建築環境工学的な観点:
- **室間相互換気の割り当て**: `len(room.achr)`は、
  室間相互換気（隣接する室間での空気の移動）の数を表します。
  `elin.Upo, elin.Upv = cmp.Elouts[0], cmp.Elouts[0]` のように、
  隣室の出口空気温度（`cmp.Elouts[0]`）と絶対湿度（`cmp.Elouts[1]`）を、
  現在の室の熱収支計算の入力として割り当てます。
  これにより、隣室の熱的状態が現在の室に与える影響をモデル化できます。
- **透過熱伝達の割り当て**: `len(room.trnx)`は、
  透過熱伝達（壁、床、天井などを介した熱の移動）の数を表します。
  `elin.Upo, elin.Upv = cmp.Elouts[0], cmp.Elouts[0]` のように、
  隣室の出口空気温度を、現在の室の熱収支計算の入力として割り当てます。
  これにより、隣室の熱的状態が現在の室に与える影響をモデル化できます。
- **放射パネルの割り当て**: `len(room.rmpnl)`は、
  放射パネル（床暖房など）の数を表します。
  `elin.Upo = rmpnl.pnl.cmp.Elins[0]` のように、
  放射パネルの入口温度を、現在の室の熱収支計算の入力として割り当てます。
  これにより、放射パネルからの熱供給が室の熱負荷に与える影響をモデル化できます。
- **システム入力要素の割り当て**: `_Rdpnl`は、
  放射パネルや太陽電池パネルなどの熱的挙動をモデル化するためのデータ構造です。
  この関数は、これらのパネルの熱的挙動を、
  各室の熱収支計算モデルに組み込むための接続を行います。

この関数は、建物全体の熱・空気の流れを統合的にモデル化し、
各室の熱負荷、室内空気質、およびエネルギー消費量を評価するための重要な役割を果たします。
*/
func Roomelm(Room []*ROOM, _Rdpnl []*RDPNL) {
	// 壊れた入力(SYSCMP/SYSPTH の欠落・経路に載らない室や放射パネル)では、
	// 室・パネルの要素(cmp)や入口の経路(Lpath)が無いまま計算に進み、
	// C版は NULL を参照して落ちる。Go 版は結線の時点で入力エラーとして停止する
	// (出力先を持たないので eeslismExitMsg でメッセージを Entry の標準出力へ運ぶ)。
	roomelmCheck(Room, _Rdpnl)

	for n := range Room {

		room := Room[n]
		compnt := room.cmp
		var elin_idx = 0

		for i := 0; i < len(room.achr); i++ {
			var elin *ELIN = compnt.Elins[elin_idx]
			var elinx *ELIN = compnt.Elins[elin_idx+len(compnt.Elouts[0].Elins)]
			var achr *ACHIR = room.achr[i]

			cmp := achr.room.cmp

			elin.Upo, elin.Upv = cmp.Elouts[0], cmp.Elouts[0]
			elinx.Upo, elinx.Upv = cmp.Elouts[1], cmp.Elouts[1]

			elin_idx++
		}

		for i := 0; i < len(room.trnx); i++ {

			var elin *ELIN = compnt.Elins[elin_idx]
			trnx := room.trnx[i]

			cmp := trnx.nextroom.cmp
			elin.Upo, elin.Upv = cmp.Elouts[0], cmp.Elouts[0]

			elin_idx++
		}

		for i := 0; i < len(room.rmpnl); i++ {
			var elin *ELIN = compnt.Elins[elin_idx]
			rmpnl := room.rmpnl[i]

			elip := rmpnl.pnl.cmp.Elins[0]

			elin.Upo = elip.Upo

			elin_idx++
		}
	}

	for n := range _Rdpnl {
		Rdpnl := _Rdpnl[n]
		elin_idx := 1

		for m := 0; m < Rdpnl.MC; m++ {
			room := Rdpnl.rm[m]
			elin := Rdpnl.cmp.Elins[elin_idx]
			elin.Upo, elin.Upv = room.cmp.Elouts[0], room.cmp.Elouts[0]
			elin_idx++

			for i := 0; i < Rdpnl.Ntrm[m]; i++ {
				trnx := room.trnx[i]
				elin := Rdpnl.cmp.Elins[elin_idx]

				cmp := trnx.nextroom.cmp
				elin.Upo, elin.Upv = cmp.Elouts[0], cmp.Elouts[0]

				elin_idx++
			}
		}
	}
}

// roomelmCheck は Roomelm の結線に必要な要素と経路がそろっているかを確かめる(Go 独自)。
func roomelmCheck(Room []*ROOM, _Rdpnl []*RDPNL) {
	bad := func(s string) {
		eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<Roomelm>", s))
	}
	for _, room := range Room {
		if room.cmp == nil || len(room.cmp.Elouts) == 0 {
			bad(fmt.Sprintf("Room=%s 室の要素がありません", room.Name))
		}
	}
	for _, room := range Room {
		for _, achr := range room.achr {
			if achr.room == nil || achr.room.cmp == nil || len(achr.room.cmp.Elouts) < 2 {
				bad(fmt.Sprintf("Room=%s 室間相互換気の相手の室がありません", room.Name))
			}
		}
		for _, trnx := range room.trnx {
			if trnx.nextroom == nil || trnx.nextroom.cmp == nil || len(trnx.nextroom.cmp.Elouts) == 0 {
				bad(fmt.Sprintf("Room=%s 隣室がありません", room.Name))
			}
		}
		for _, rmpnl := range room.rmpnl {
			if rmpnl.pnl == nil || rmpnl.pnl.cmp == nil || len(rmpnl.pnl.cmp.Elins) == 0 {
				bad(fmt.Sprintf("Room=%s 放射パネルの要素がありません", room.Name))
			}
		}
		// 室への給気(-Nin)の入口が経路に接続されているか
		n := len(room.achr) + len(room.trnx) + len(room.rmpnl)
		for j := 0; j < room.Nasup; j++ {
			if n+j >= len(room.cmp.Elins) || room.cmp.Elins[n+j].Lpath == nil {
				bad(fmt.Sprintf("Room=%s 給気の入口 %d が経路(SYSPTH)に接続されていません", room.Name, j+1))
			}
		}
	}
	for _, Rdpnl := range _Rdpnl {
		if Rdpnl.cmp == nil || len(Rdpnl.cmp.Elouts) == 0 || Rdpnl.cmp.Elouts[0].Lpath == nil {
			bad(rdpnlUnconnectedMsg(Rdpnl))
		}
	}
}

// rdpnlUnconnectedMsg は放射パネルが経路に載っていないときのメッセージ(Go 独自)。
// 要素名(`i=`)のないパネルは SYSPTH から参照できず名前も空になるため、
// 設置室と室内での番号(Sysupv の「放射パネル(%d)」と同じ数え方)で示す。
func rdpnlUnconnectedMsg(Rdpnl *RDPNL) string {
	if Rdpnl.Name == "" && Rdpnl.rm[0] != nil {
		for j, rmpnl := range Rdpnl.rm[0].rmpnl {
			if rmpnl.pnl == Rdpnl {
				return fmt.Sprintf("Room=%s 放射パネル(%d)が経路(SYSPTH)に接続されていません(要素名 i= が未指定)",
					Rdpnl.rm[0].Name, j)
			}
		}
	}
	return fmt.Sprintf("%s 放射パネルが経路(SYSPTH)に接続されていません", Rdpnl.Name)
}

/*
Roomvar (Room System Equation Creation)

この関数は、各室の熱収支方程式を構築します。
これは、室温や絶対湿度を計算するための連立方程式の係数を設定するもので、
室内の熱的挙動を詳細にモデル化するために不可欠です。

建築環境工学的な観点:
- **熱収支方程式の構築**: 室内の熱収支は、
  壁体からの熱伝達、内部発熱、換気、日射熱取得、
  そして空調システムからの熱供給など、様々な要素によって決まります。
  この関数は、これらの要素を線形方程式の係数として表現し、
  室温（`elout = compnt.Elouts[0]`）と絶対湿度（`elout = compnt.Elouts[1]`）に関する方程式を構築します。
- **係数の設定**: 
  - `elout.Coeffo`: 室の熱容量や、室内空気と表面間の熱伝達など、
    室温や絶対湿度の変化に影響を与える主要な係数です。
  - `elout.Co`: 内部発熱、日射熱取得、外気からの熱供給など、
    室温や絶対湿度を上昇させる定数項です。
  - `elout.Coeffin`: 隣室からの熱伝達、放射パネルからの熱供給、
    空調機からの供給空気など、他の要素からの影響を表す係数です。
- **室間相互換気**: `len(Room.achr)`は、室間相互換気の数を表し、
  隣室の温度や湿度変化が現在の室に与える影響をモデル化します。
- **透過熱伝達**: `len(Room.trnx)`は、透過熱伝達の数を表し、
  隣室の温度変化が現在の室に与える影響をモデル化します。
- **放射パネル**: `len(Room.rmpnl)`は、放射パネルの数を表し、
  放射パネルからの熱供給が室温に与える影響をモデル化します。
- **空調機からの供給空気**: `Room.Nasup`は、空調機からの供給空気の数を表し、
  供給空気の温度や流量が室温に与える影響をモデル化します。
- **放射パネルのシステム方程式**: `_Rdpnl`は、
  放射パネルや太陽電池パネルなどの熱的挙動をモデル化するためのデータ構造です。
  この関数は、これらのパネルの熱収支方程式も構築し、
  建物全体の熱・空気の流れを統合的にモデル化します。

この関数は、室の熱的挙動を詳細にモデル化し、
熱負荷計算、エネルギー消費量予測、
および省エネルギー対策の検討を行うための重要な役割を果たします。
*/
func Roomvar(_Room []*ROOM, _Rdpnl []*RDPNL, ferr msgOut) {
	for i := range _Room {
		Room := _Room[i]

		compnt := Room.cmp
		if compnt == nil || len(compnt.Elouts) == 0 {
			// SYSCMPが定義されていない場合はスキップ
			continue
		}
		elout := compnt.Elouts[0]

		elout.Coeffo = Room.RMt
		elout.Co = Room.RMC

		// 室間相互換気量
		for j := 0; j < len(Room.achr); j++ {
			Gvr := Ca * Room.achr[j].Gvr
			elout.Coeffin[j] = -Gvr
			elout.Coeffo += Gvr
		}

		// ARN
		for j := 0; j < len(Room.trnx); j++ {
			elout.Coeffin[j+len(Room.achr)] = -Room.ARN[j]
		}

		// RMP
		for j := 0; j < len(Room.rmpnl); j++ {
			elout.Coeffin[j+len(Room.achr)+len(Room.trnx)] = -Room.RMP[j]
		}

		// 流量
		for j := 0; j < Room.Nasup; j++ {
			if lp := compnt.Elins[j+len(Room.achr)+len(Room.trnx)+len(Room.rmpnl)].Lpath; lp == nil {
				// 給気の入口(-Nin)が経路に載っていない(SYSPTH の欠落等。C版は NULL を参照して落ちる)
				inputErrorExit(ferr, "<Roomvar>", fmt.Sprintf("Room=%s 給気の入口 %d が経路(SYSPTH)に接続されていません", Room.Name, j+1), 1)
			}
			G := Ca * compnt.Elins[j+len(Room.achr)+len(Room.trnx)+len(Room.rmpnl)].Lpath.G
			elout.Coeffin[j+len(Room.achr)+len(Room.trnx)+len(Room.rmpnl)] = -G
			elout.Coeffo += G
		}

		elout = compnt.Elouts[1]
		elout.Coeffo = Room.RMx
		elout.Co = Room.RMXC

		// 室間相互換気量
		for j := 0; j < len(Room.achr); j++ {
			Gvr := Room.achr[j].Gvr
			elout.Coeffin[j] = -Gvr
			elout.Coeffo += Gvr
		}

		// 流量
		// 湿度用の入力配列はcompnt.Elouts[1].Elinsを使用（C版と同等）
		elinsX := compnt.Elouts[1].Elins
		for j := 0; j < Room.Nasup; j++ {
			elin := elinsX[j+len(Room.achr)]
			var G float64 = 0.0
			if elin.Lpath != nil {
				G = elin.Lpath.G
			}
			elout.Coeffin[j+len(Room.achr)] = -G
			elout.Coeffo += G
		}
	}

	for i := range _Rdpnl {
		Rdpnl := _Rdpnl[i]

		compnt := Rdpnl.cmp
		if compnt == nil || len(compnt.Elouts) == 0 || compnt.Elouts[0].Lpath == nil {
			// 放射パネル・部位一体型集熱器が経路に載っていない(C版は NULL を参照して落ちる)
			inputErrorExit(ferr, "<Roomvar>", rdpnlUnconnectedMsg(Rdpnl), 1)
		}
		G := compnt.Elouts[0].Lpath.G
		cG := spcheatWarn(ferr, compnt.Elouts[0].Fluid) * G
		compnt.Elouts[0].Coeffo = cG
		compnt.Elouts[0].Co = Rdpnl.EPC

		// DEBUG: パネル係数出力
		if DEBUG_RDPNL_COEFF {
			fmt.Fprintf(ferr.stdout(), "DEBUG Go Roomvar RDPNL[%d] %s: G=%.15f cG=%.15f\n", i, Rdpnl.Name, G, cG)
			fmt.Fprintf(ferr.stdout(), "  EPC=%.15f Epw=%.15f EPt[0]=%.15f\n", Rdpnl.EPC, Rdpnl.Epw, Rdpnl.EPt[0])
			fmt.Fprintf(ferr.stdout(), "  Coeffo=%.15f Co=%.15f\n", compnt.Elouts[0].Coeffo, compnt.Elouts[0].Co)
			// 室温と壁温の出力
			if Rdpnl.MC > 0 {
				rm := Rdpnl.rm[0]
				fmt.Fprintf(ferr.stdout(), "  Room[0]=%s Tr=%.15f\n", rm.Name, rm.Tr)
			}
			if len(Rdpnl.sd) > 0 {
				sd := Rdpnl.sd[0]
				fmt.Fprintf(ferr.stdout(), "  Sd[0] Ts=%.15f Te=%.15f\n", sd.Ts, sd.Te)
				if sd.mw != nil && len(sd.mw.Told) > 0 {
					fmt.Fprintf(ferr.stdout(), "  Mw.Told[0]=%.15f\n", sd.mw.Told[0])
				}
			}
		}

		cfin := &compnt.Elouts[0].Coeffin[0]
		if Rdpnl.sd[0].mw.wall.WallType == WallType_P {
			// 通常の床暖房パネル
			*cfin = Rdpnl.Epw - cG
		} else {
			// 屋根一体型空気集熱器
			*cfin = -Rdpnl.Epw
		}

		off := 1
		for m := 0; m < Rdpnl.MC; m++ {
			cfin := &compnt.Elouts[0].Coeffin[off]
			off++

			*cfin = -Rdpnl.EPt[m]
			for j := 0; j < Rdpnl.Ntrm[m]; j++ {
				compnt.Elouts[0].Coeffin[off] = -Rdpnl.EPR[m][j]
				off++
			}

			for j := 0; j < Rdpnl.Nrp[m]; j++ {
				compnt.Elouts[0].Coeffin[off] = -Rdpnl.EPW[m][j]
				off++
			}
		}

		/* 空気系統湿度計算用ダミー */
		elout := compnt.Elouts[1]
		elout.Coeffo = G
		elout.Co = 0.0
		elout.Coeffin[0] = -G
	}
}
