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

/****************

 熱損失係数出力ルーチン
 1997.11.18
	FILE=bdhpri.c

****************/

package eeslism

import (
	"fmt"
)

// out は出力ファイルの作成先(SIMCONTL.files。EntryOptions.Output)。
func bdhpri(out OutputFS, ofile string, rmvls *RMVLS, exs *EXSFS, ferr msgOut) {
	Nroom := len(rmvls.Room)
	e := exs.Exs

	file := ofile + "_bdh.es"
	fp, err := out.Create(file)
	if err != nil {
		fmt.Fprintln(ferr.stdout(), "Error opening file:", err)
		return
	}
	defer fp.Close()

	cfprintf(fp, "%d\n", Nroom)

	for i := 0; i < Nroom; i++ {
		room := rmvls.Room[i]
		cfprintf(fp, "%s\t", room.Name)
		cfprintf(fp, "%d\t", room.N)
		cfprintf(fp, "%.3f\t", room.FArea)
		cfprintf(fp, "%.3f\t#\n", room.VRM)

		for j := 0; j < room.N; j++ {
			r := room.rsrf[j]
			if r.ble == BLE_ExternalWall || r.ble == BLE_Window || r.ble == BLE_Roof || r.ble == BLE_Floor {
				// 外壁、窓、屋根、床の場合
				if r.exs < 0 {
					panic("bdhpri: exs < 0")
				}
				er := e[r.exs]
				cfprintf(fp, "\t%s", er.Name)
			} else if r.nextroom != nil && r.nextroom.Name != "" {
				cfprintf(fp, "\t%s", r.nextroom.Name)
			} else {
				cfprintf(fp, "\t-")
			}

			if r.Name != "" && len(r.Name) > 0 {
				cfprintf(fp, "\t%s\t", r.Name)
			} else {
				cfprintf(fp, "\t-\t")
			}

			cfprintf(fp, "%c\t", r.ble)
			cfprintf(fp, "%.3f\t", r.A)

			if r.A < 0.0 {
				E := fmt.Sprintf("RmName=%s Ble=%c A=%.3f\n", room.Name, r.ble, r.A)
				Errprint(ferr, 1, "<bdhpri>", E)
			}

			if r.Rwall >= 0.0 {
				cfprintf(fp, "%.3f\t%.2f\t;\n", r.Rwall, r.CAPwall)
			} else {
				//E := fmt.Sprintf("Rmname=%s Ble=%c  Not Defined", room.Name, r.ble)
				//Errprint(1, "<bdhpri>", E)
				cfprintf(fp, "\t\t;\n")
			}
		}
		cfprintf(fp, "*\n")
	}
}
