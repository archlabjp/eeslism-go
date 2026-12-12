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

/*    srprint.c            */

package eeslism

/*  時間別PMVの出力  */

import (
	"io"
)

type pmvprintStateT struct {
	count int
}

func Pmvprint(Simc *SIMCONTL, fpout io.Writer, title string, Room []*ROOM, Mon, Day int, time float64) {
	var Nr int
	if Simc.Runtime.PmvprintState.count == 0 && Room != nil {
		for i := range Room {
			Rm := Room[i]
			if Rm.Metsch != nil {
				Nr++
			}
		}

		cfprintf(fpout, "%s ;\n", title)
		cfprintf(fpout, "%d ", Nr)

		for i := range Room {
			Rm := Room[i]
			if Rm.Metsch != nil {
				cfprintf(fpout, "  %s ", Rm.Name)
			}
		}

		cfprintf(fpout, "\n")

		Simc.Runtime.PmvprintState.count = 1
	}

	cfprintf(fpout, "%02d %02d %5.2f ", Mon, Day, time)

	for i := range Room {
		Rm := Room[i]
		if Rm.Metsch != nil {
			cfprintf(fpout, " %4.3f ", Rm.PMV)
		}
	}
	cfprintf(fpout, "\n")
}

/* ----------------------------------------------------- */

/*   室内温・湿度、室内表面平均温度の出力
 */

type rmevprintStateT struct {
	count int
}

func Rmevprint(Simc *SIMCONTL, fpout io.Writer, title string, Room []*ROOM, Mon, Day int, time float64) {
	// C 版は Room != NULL のときだけ出力する。C の Room は室が1つ以上あるときだけ
	// 確保される（Roomdata）ので、室が無いときは何も書かない。
	if len(Room) == 0 {
		return
	}

	if Simc.Runtime.RmevprintState.count == 0 {
		cfprintf(fpout, "%s ;\n", title)
		cfprintf(fpout, "%d室\t\t\t", len(Room))

		for i := range Room {
			Rm := Room[i]
			cfprintf(fpout, "%s\t\t\t\t", Rm.Name)
		}
		cfprintf(fpout, "\n")

		Simc.Runtime.RmevprintState.count = 1
	}
	/*======================================= */
	cfprintf(fpout, "%d\t%d\t%.2f\t", Mon, Day, time)

	for i := range Room {
		Rm := Room[i]
		cfprintf(fpout, "%.1f\t%.4f\t%.1f\t%.0f\t", Rm.Tr, Rm.xr, Rm.Tsav, Rm.RH)
	}

	cfprintf(fpout, "\n")
}

/* ----------------------------------------------------- */
