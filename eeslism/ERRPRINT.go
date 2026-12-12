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

/*

   出力ファイル作成
                FILE=ERRPRINT.c
                Create Date 1999.10.26

*/

package eeslism

import (
	"fmt"
	"io"
	"os"
)

/*------計算中の面から見える面と見えない面を判別する際に必要となる
  ベクトルの値を出力する-------------------------*/

func errbekt_print(stdout io.Writer, m int, a []bekt, name string) {
	var i, j int
	var fp *os.File

	name += ".gchi"

	fp, err := os.Create(name)
	if err != nil {
		fmt.Fprintln(stdout, "File not open errbekt_printf")
		eeslismExit(1)
	}
	defer fp.Close()

	cfprintf(fp, "%s ", name)

	for i = 0; i < len(a); i++ {
		for j = 0; j < m; j++ {
			cfprintf(fp, "%f %f %f %f\n", a[i].ps[j][0], a[i].ps[j][1], a[i].ps[j][2], a[i].ps[j][3])
		}
	}
	cfprintf(fp, "\n")
}

/*--形態係数の出力--*/
func ffactor_printf(fp4 io.Writer, mp, lp []*P_MENN, Mon, Day int) {
	var i, j, k int
	mpn, lpn := len(mp), len(lp)

	k = mpn + lpn

	cfprintf(fp4, "%d/%d\n", Mon, Day)
	for i = 0; i < mpn; i++ {
		cfprintf(fp4, "%s\nFAIA %f\nFAIG %f\n", mp[i].opname, mp[i].faia, mp[i].faig)
		for j = 0; j < k; j++ {
			if j < mpn && mp[i].faiwall[j] != 0.0 {
				cfprintf(fp4, "%s %f\n", mp[j].opname, mp[i].faiwall[j])
			} else if j >= mpn && mp[i].faiwall[j] != 0.0 {
				cfprintf(fp4, "%s %f\n", lp[j-mpn].opname, mp[i].faiwall[j])
			}
		}
	}
}

/*-----------法線ベクトルの出力-----------*/
func e_printf(stdout io.Writer, p []*P_MENN, name string) {
	var i int
	var fp *os.File

	name += ".gchi"

	fp, err := os.Create(name)
	if err != nil {
		fmt.Fprintln(stdout, "File not open e_printf")
		eeslismExit(1)
	}
	defer fp.Close()

	for i = 0; i < len(p); i++ {
		cfprintf(fp, "%d x=%f y=%f z=%f\n", i, p[i].e.X, p[i].e.Y, p[i].e.Z)
	}
}

/*---------------影面積の出力--------------------*/
// <input>_shadow.gchi への出力
func shadow_printf(fp io.Writer, M, D int, mt float64, mp []*P_MENN) {
	var i int

	cfprintf(fp, "%d %d %5.2f", M, D, mt)

	for i = 0; i < len(mp); i++ {
		cfprintf(fp, " %1.2f", mp[i].sum)
	}

	cfprintf(fp, "\n")
}

/*------MP面の情報出力----------------------*/
func mp_printf(stdout io.Writer, mp []*P_MENN, name string) {
	var i int
	var fp *os.File

	name += ".gchi"

	fp, err := os.Create(name)
	if err != nil {
		fmt.Fprintln(stdout, "File not open mp_printf")
		eeslismExit(1)
	}
	defer fp.Close()

	for i = 0; i < len(mp); i++ {
		cfprintf(fp, "name=%s wlflg=%d\n", mp[i].opname, mp[i].wlflg)
		cfprintf(fp, "mp[%d]    wb=%f    wa=%f   ref=%f\n", i, mp[i].wb, mp[i].wa, mp[i].ref)
		cfprintf(fp, "         e.X=%f   e.Y=%f   e.Z=%f\n", mp[i].e.X, mp[i].e.Y, mp[i].e.Z)
		cfprintf(fp, "       grp.X=%f grp.Y=%f grp.Z=%f\n", mp[i].grp.X, mp[i].grp.Y, mp[i].grp.Z)
		cfprintf(fp, "         G.X=%f   G.Y=%f   G.Z=%f\n", mp[i].G.X, mp[i].G.Y, mp[i].G.Z)
		cfprintf(fp, "\n")
	}
}

/*------MP面の前面地面のポイント座標出力---------------------*/
func gp_printf(stdout io.Writer, gp [][]XYZ, mp []*P_MENN, name string) {
	var i, k int
	var fp *os.File

	name += ".gchi"

	fp, err := os.Create(name)
	if err != nil {
		fmt.Fprintln(stdout, "File not open gp_printf")
		eeslismExit(1)
	}
	defer fp.Close()

	for i = 0; i < len(mp); i++ {
		cfprintf(fp, "mp[%d] %s\n", i, mp[i].opname)
		k = 0
		for gp[i][k].X != INAN {
			cfprintf(fp, "%d %f %f %f\n", k, gp[i][k].X, gp[i][k].Y, gp[i][k].Z)
			k++
		}
	}
}

/*------LP面の情報出力---------------------------*/
func lp_printf(stdout io.Writer, lp []*P_MENN, name string) {
	var i int
	var fp *os.File

	name += ".gchi"

	fp, err := os.Create(name)
	if err != nil {
		fmt.Fprintln(stdout, "File not open")
		eeslismExit(1)
	}
	defer fp.Close()

	for i = 0; i < len(lp); i++ {
		cfprintf(fp, "mp[%d]    wb=%f    wa=%f   ref=%f\n", i, lp[i].wb, lp[i].wa, lp[i].ref)
		cfprintf(fp, "         e.X=%f   e.Y=%f   e.Z=%f\n", lp[i].e.X, lp[i].e.Y, lp[i].e.Z)
		cfprintf(fp, "         G.X=%f   G.Y=%f   G.Z=%f\n", lp[i].G.X, lp[i].G.Y, lp[i].G.Z)
		cfprintf(fp, "\n")
	}
}

/*--------------LP面毎の日射遮蔽率出力--------------*/
func lp_shad_printf(stdout io.Writer, lp []*P_MENN, name string) {
	var fp *os.File
	var i, j int
	lpn := len(lp)

	name += ".gchi"

	fp, err := os.Create(name)
	if err != nil {
		fmt.Fprintln(stdout, "File not open lp_shad_printf")
		eeslismExit(1)
	}
	defer fp.Close()

	for i = 0; i < lpn; i++ {
		cfprintf(fp, "%s ", lp[i].opname)
	}
	cfprintf(fp, "\n")

	for i = 1; i <= 365; i++ {
		for j = 0; j < lpn; j++ {
			cfprintf(fp, "%f ", lp[j].shad[i])
		}
		cfprintf(fp, "\n")
	}
}
