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

/*  mcomvav.c  */

/*  OM用変風量コントローラ */

package eeslism

import (
	"fmt"
	"strconv"
	"strings"
)

/* ------------------------------------------ */

/* 機器仕様入力　　　　　　*/

/*---- Satoh OMVAV  2010/12/16 ----*/
// OMVAVdata は `OMVAV` / `OAVAV` カタログのトークン1つを解釈して
// DTO(OMVavCatDef)に入れる。
//
// 字句解釈だけを行い、既定値・番兵値(FNAN)の適用は buildEqcat が行う。
func OMVAVdata(s string, d *OMVavCatDef) int {
	if d == nil {
		panic("OMvavca is nil")
	}

	id := 0

	st := strings.Split(s, "=")
	if len(st) == 1 {
		*d = OMVavCatDef{Name: s}
	} else {
		switch st[0] {
		case "Gmax":
			dt, err := strconv.ParseFloat(st[1], 64)
			if err != nil {
				id = catBadValue
				break
			}
			d.Gmax = &dt
		case "Gmin":
			dt, err := strconv.ParseFloat(st[1], 64)
			if err != nil {
				id = catBadValue
				break
			}
			d.Gmin = &dt
		default:
			id = 1
		}
	}

	return id
}

// buildOMVavCat は `OMVAV` / `OAVAV` の DTO から内部モデル OMVAVCA を組み立てる。
func buildOMVavCat(d *OMVavCatDef) *OMVAVCA {
	c := new(OMVAVCA)
	c.Name = ""
	// C 版 Eqcadata がカタログ確保直後に入れる既定値
	c.Gmax = FNAN
	c.Gmin = FNAN
	if d.Name != "" {
		c.Name = d.Name
	}
	if d.Gmax != nil {
		c.Gmax = *d.Gmax
	}
	if d.Gmin != nil {
		c.Gmin = *d.Gmin
	}
	return c
}

func CollTout(Tcin, G float64, Sd *RMSRF) float64 {
	var Kc float64

	Wall := Sd.mw.wall
	if Wall.chrRinput {
		Kc = Sd.dblKc
	} else {
		Kc = Wall.Kc
	}

	return Sd.Tcole - (Sd.Tcole-Tcin)*mathExp(-Kc*Sd.A/(Ca*G))
}

func OMflowcalc(OMvav *OMVAV, Wd *WDAT, ferr msgOut) float64 {
	if OMvav == nil {
		panic("OMvav is nil")
	}
	if Wd == nil {
		panic("Wd is nil")
	}

	var Tcout float64
	// Note: CollTout is defined as a package-level function, not a local variable
	var loop int

	G := 0.0
	//EPS := 0.00001
	dGp := 0.01
	LoopMax := 100

	if OMvav.Plist.Control != OFF_SW {
		omwall := OMvav.Omwall
		if omwall == nil || omwall.rpnl == nil {
			// 制御対象の集熱屋根(建材一体型集熱器)が解決できない(C版は NULL を参照して落ちる)
			inputErrorExit(ferr, "<OMflowcalc>", fmt.Sprintf("Name=%s", OMvav.Cmp.Name), 1)
		}
		for i := range OMvav.Rdpnl {
			if OMvav.Rdpnl[i] == nil || len(OMvav.Rdpnl[i].sd) == 0 {
				inputErrorExit(ferr, "<OMflowcalc>", fmt.Sprintf("Name=%s", OMvav.Cmp.Name), 1)
			}
		}
		//Wall := omwall.mw.wall
		Tcin := Wd.T
		Tcoutset := omwall.rpnl.Toset
		G0 := OMvav.Cat.Gmin
		//dG := OMvav.Cat.Gmin * 0.001
		G2 := OMvav.Cat.Gmax

		/********************************************************/
		// 棟温度の計算（最小風量の場合）
		Tcin = Wd.T
		for i := range OMvav.Rdpnl {
			Sd := OMvav.Rdpnl[i].sd[0]
			Tcout = CollTout(Tcin, G0, Sd)

			// 集熱器の入り口温度は上流集熱器の出口温度
			Tcin = Tcout
		}
		Tcoutmin := Tcout

		// 棟温度の計算（最大風量の場合）
		Tcin = Wd.T
		for i := range OMvav.Rdpnl {
			Sd := OMvav.Rdpnl[i].sd[0]
			Tcout = CollTout(Tcin, G2, Sd)

			// 集熱器の入り口温度は上流集熱器の出口温度
			Tcin = Tcout
		}
		Tcoutmax := Tcout

		//fmt.Printf("Tcoutmin=%.2f Tcoutmax=%.2f\n", Tcoutmin, Tcoutmax)
		if Tcoutmin < Tcoutset {
			G = G0
		} else if Tcoutmax > Tcoutset {
			G = G2
		} else {
			// ニュートンラプソン法のループ
			// C版と同じく Tcout・G・loop は関数の変数に代入する(:= で宣言し直すと、
			// Tcoutmin・Tcoutmax が常に 0 になり風量が常に Gmin になっていた)
			for loop = 0; loop < LoopMax; loop++ {
				Tcin = Wd.T
				G = G0 + float64(loop)*dGp*(G2-G0)
				for i := range OMvav.Rdpnl {
					Sd := OMvav.Rdpnl[i].sd[0]
					Tcout = CollTout(Tcin, G, Sd)

					// 集熱器の入り口温度は上流集熱器の出口温度
					Tcin = Tcout
				}

				FG := Tcoutset - Tcout

				if FG > 0.0 {
					break
				}
			}

			if loop == LoopMax {
				fmt.Fprintf(ferr.stdout(), "%s  風量が収束しませんでした。 G=%f\n", OMvav.Name, G)
			}
		}
		G = dmin(dmax(OMvav.Cat.Gmin, G), OMvav.Cat.Gmax)
	}

	return G
}

func OMvavControl(OMvav *OMVAV, Compnt []*COMPNT) {
	colname := strings.Split(OMvav.Cmp.Omparm, "-")
	OMvav.Rdpnl = make([]*RDPNL, len(colname))

	for j, name := range colname {
		for i := 0; i < len(Compnt); i++ {
			if name == Compnt[i].Name {
				OMvav.Rdpnl[j] = Compnt[i].Eqp.(*RDPNL)
				break
			}
		}
	}
}

func strCompcount(st string, key byte) int {
	count := 0

	for i := 0; i < len(st); i++ {
		if st[i] == key {
			count++
		}
	}

	return count
}
