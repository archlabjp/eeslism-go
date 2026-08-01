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

/*  solrcol.c  */

package eeslism

/*　太陽光発電システム

機器仕様入力　　　　*/

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// PVcadata は `PV` カタログのトークン1つを解釈して DTO(PVCatDef)に入れる。
//
// 字句解釈だけを行い、既定値・番兵値(FNAN)の適用と、
// `InstallType=` から決まるアレイ温度計算係数 A/B の導出は buildEqcat が行う。
func PVcadata(s string, d *PVCatDef) int {
	dt := 0.0
	id := 0

	var st int
	if st = strings.IndexRune(s, '='); st == -1 {
		*d = PVCatDef{Name: s}
	} else {
		s1 := s[:st]
		s2 := s[st+1:]

		// InstallTypeは文字列なので、数値パースの前に処理
		if s1 == "InstallType" {
			d.InstallType = s2
			return id
		}

		var err error
		dt, err = strconv.ParseFloat(s2, 64)
		if err != nil {
			panic(err)
		}

		switch {
		case strings.HasPrefix(s1, "KHD"):
			// 日射量年変動補正係数
			d.KHD = &dt
		case strings.HasPrefix(s1, "KPD"):
			// 経時変化補正係数
			d.KPD = &dt
		case strings.HasPrefix(s1, "KPM"):
			// アレイ負荷整合補正係数
			d.KPM = &dt
		case strings.HasPrefix(s1, "KPA"):
			// アレイ回路補正係数
			d.KPA = &dt
		case strings.HasPrefix(s1, "EffInv"):
			// インバータ実行効率
			d.EffInv = &dt
		case strings.HasPrefix(s1, "apmax"):
			// 最大出力温度係数
			d.Apmax = &dt
		case strings.HasPrefix(s1, "PVcap"):
			// 太陽電池容量
			d.PVcap = &dt
		case strings.HasPrefix(s1, "Area"):
			// 太陽電池容量
			d.Area = &dt
		default:
			id = 1
		}
	}
	return id
}

// buildPVCat は `PV` の DTO から内部モデル PVCA を組み立てる。
//
// 設置方式別のアレイ温度計算係数 A/B は `InstallType` から決まる派生量なので
// ここで導出する(DTO には持たない)。
func buildPVCat(d *PVCatDef) *PVCA {
	c := new(PVCA)
	c.Name = ""
	if d.Name != "" {
		// C 版はカタログ名トークンを読んだ時点で既定値を入れる
		c.Name = d.Name
		c.PVcap = FNAN
		c.Area = FNAN
		c.KHD = 1.0
		c.KPD = 0.95
		c.KPM = 0.94
		c.KPA = 0.97
		c.effINO = 0.9
		c.A = FNAN
		c.B = FNAN
		c.apmax = -0.41
	}
	if d.InstallType != "" {
		c.InstallType = rune(d.InstallType[0])
		switch c.InstallType {
		case 'A':
			c.A = 46.0
			c.B = 0.41
		case 'B':
			c.A = 50.0
			c.B = 0.38
		case 'C':
			c.A = 57.0
			c.B = 0.33
		}
	}
	if d.KHD != nil {
		c.KHD = *d.KHD
	}
	if d.KPD != nil {
		c.KPD = *d.KPD
	}
	if d.KPM != nil {
		c.KPM = *d.KPM
	}
	if d.KPA != nil {
		c.KPA = *d.KPA
	}
	if d.EffInv != nil {
		c.effINO = *d.EffInv
	}
	if d.Apmax != nil {
		c.apmax = *d.Apmax
	}
	if d.PVcap != nil {
		c.PVcap = *d.PVcap
	}
	if d.Area != nil {
		c.Area = *d.Area
	}
	return c
}

/* ------------------------------------- */

/*  初期設定 */

func PVint(PV []*PV, Exs []*EXSF, Wd *WDAT) {
	Err := ""

	for i := range PV {
		PV[i].Ta = &Wd.T
		PV[i].V = &Wd.Wv

		for _, exs := range Exs {
			if PV[i].Cmp.Exsname == exs.Name {
				PV[i].Sol = exs
				PV[i].I = &PV[i].Sol.Iw
				break
			}
		}

		if PV[i].Sol == nil {
			Eprint("PVint", PV[i].Cmp.Exsname)
		}

		if PV[i].Cat.KHD < 0.0 {
			Err = fmt.Sprintf("Name=%s KHD=%.4g", PV[i].Cmp.Name, PV[i].Cat.KHD)
			Eprint("PVint", Err)
		}

		if PV[i].Cat.KPD < 0.0 {
			Err = fmt.Sprintf("Name=%s KHD=%.4g", PV[i].Cmp.Name, PV[i].Cat.KPD)
			Eprint("PVint", Err)
		}

		if PV[i].Cat.KPM < 0.0 {
			Err = fmt.Sprintf("Name=%s KPM=%.4g", PV[i].Cmp.Name, PV[i].Cat.KPM)
			Eprint("PVint", Err)
		}

		if PV[i].Cat.KPA < 0.0 {
			Err = fmt.Sprintf("Name=%s KPA=%.4g", PV[i].Cmp.Name, PV[i].Cat.KPA)
			Eprint("PVint", Err)
		}

		if PV[i].Cat.effINO < 0.0 {
			Err = fmt.Sprintf("Name=%s EffInv=%.4g", PV[i].Cmp.Name, PV[i].Cat.effINO)
			Eprint("PVint", Err)
		}

		if PV[i].Cat.apmax > 0.0 {
			Err = fmt.Sprintf("Name=%s apmax=%.4g", PV[i].Cmp.Name, PV[i].Cat.apmax)
			Eprint("PVint", Err)
		}

		if PV[i].PVcap < 0.0 {
			Err = fmt.Sprintf("Name=%s PVcap=%.4g", PV[i].Cmp.Name, PV[i].PVcap)
			Eprint("PVint", Err)
		}

		if PV[i].Area < 0.0 {
			Err = fmt.Sprintf("Name=%s Area=%.4g", PV[i].Cmp.Name, PV[i].Area)
			Eprint("PVint", Err)
		}

		// 計算途中で変化しない各種補正係数の積
		PV[i].KConst = PV[i].Cat.KHD * PV[i].Cat.KPD * PV[i].Cat.KPM * PV[i].Cat.KPA * PV[i].Cat.effINO
	}
}

// 太陽光発電の発電量計算
/* ------------------------------------- */

/*  集熱量の計算 */

func PVene(PV []*PV) {
	for i := range PV {
		// 太陽電池アレイの計算（JIS C 8907:2005　P21による）
		PV[i].TPV = *PV[i].Ta + (PV[i].Cat.A/(PV[i].Cat.B*mathPow(*PV[i].V, 0.8)+1.0)+2.0)**PV[i].I/1000.0 - 2.0
		PV[i].KPT = FNKPT(PV[i].TPV, PV[i].Cat.apmax)
		PV[i].KTotal = PV[i].KConst * PV[i].KPT

		// 太陽電池入社日射量の計算
		PV[i].Iarea = *PV[i].I * PV[i].Area

		// 発電量の計算
		PV[i].Power = PV[i].KTotal * *PV[i].I / 1000.0 * PV[i].PVcap

		// 発電効率の計算
		PV[i].Eff = 0.0
		if PV[i].Iarea > 0.0 {
			PV[i].Eff = PV[i].Power / PV[i].Iarea
		}

	}
}

/* ------------------------------------------------------------- */

func PVprint(fo io.Writer, id int, PV []*PV) {
	switch id {
	case 0:
		if len(PV) > 0 {
			fmt.Fprintf(fo, "%s %d\n", PV_TYPE, len(PV))
		}
		for i := range PV {
			fmt.Fprintf(fo, " %s 1 4\n", PV[i].Name)
		}

	case 1:
		for i := range PV {
			fmt.Fprintf(fo, " %s_TPV t f %s_I e f %s_P e f %s_Eff r f \n",
				PV[i].Name, PV[i].Name, PV[i].Name, PV[i].Name)
		}

	default:
		for i := range PV {
			fmt.Fprintf(fo, " %4.1f %4.0f %3.0f %.3f\n",
				PV[i].TPV, PV[i].Iarea, PV[i].Power, PV[i].Eff)
		}
	}
}

/* --------------------------- */

/* 日積算値に関する処理 */

func PVdyint(PV []*PV) {
	for i := range PV {
		qdyint(&PV[i].Edy)
		edyint(&PV[i].Soldy)
	}
}

func PVmonint(PV []*PV) {
	for i := range PV {
		qdyint(&PV[i].mEdy)
		edyint(&PV[i].mSoldy)
	}
}

func PVday(Simc *SIMCONTL, Mon int, Day int, ttmm int, PV []*PV, Nday int, SimDayend int) {
	Mo := Mon - 1
	tt := ConvertHour(ttmm)

	for i := range PV {
		var sw ControlSWType
		if PV[i].Power > 0.0 {
			sw = ON_SW
		} else {
			sw = OFF_SW
		}

		// 日間集計
		qdaysum(Simc, int64(ttmm), sw, PV[i].Power, &PV[i].Edy)

		if *PV[i].I > 0.0 {
			sw = ON_SW
		} else {
			sw = OFF_SW
		}
		// 時間集計
		edaysum(Simc, ttmm, sw, *PV[i].I, &PV[i].Soldy)

		// 月間集計
		sw = OFF_SW
		if PV[i].Power > 0.0 {
			sw = ON_SW
		}
		qmonsum(Simc, Mon, Day, ttmm, sw, PV[i].Power, &PV[i].mEdy, Nday, SimDayend)

		if *PV[i].I > 0.0 {
			sw = ON_SW
		} else {
			sw = OFF_SW
		}
		// 時間集計
		emonsum(Simc, Mon, Day, ttmm, sw, *PV[i].I, &PV[i].mSoldy, Nday, SimDayend)

		// 月・時刻のクロス集計
		emtsum(Mon, Day, ttmm, sw, PV[i].Power, &PV[i].mtEdy[Mo][tt])
	}
}

func PVdyprt(fo io.Writer, id int, PV []*PV) {
	switch id {
	case 0:
		if len(PV) > 0 {
			fmt.Fprintf(fo, "%s %d\n", PV_TYPE, len(PV))
		}
		for i := range PV {
			fmt.Fprintf(fo, " %s 1 8\n", PV[i].Name)
		}
	case 1:
		for i := range PV {
			fmt.Fprintf(fo, "%s_Hh H d %s_E E f\n", PV[i].Name, PV[i].Name)
			fmt.Fprintf(fo, "%s_th h d %s_Em e f\n", PV[i].Name, PV[i].Name)
			fmt.Fprintf(fo, "%s_He H d %s_S E f %s_te h d %s_Sm e f\n\n", PV[i].Name, PV[i].Name, PV[i].Name, PV[i].Name)
		}
	default:
		for i := range PV {
			fmt.Fprintf(fo, "%1d %3.1f ", PV[i].Edy.Hhr, PV[i].Edy.H)
			fmt.Fprintf(fo, "%1d %2.0f\n", PV[i].Edy.Hmxtime, PV[i].Edy.Hmx)

			fmt.Fprintf(fo, "%1d %3.1f ", PV[i].Soldy.Hrs, PV[i].Soldy.D)
			fmt.Fprintf(fo, "%1d %2.0f\n", PV[i].Soldy.Mxtime, PV[i].Soldy.Mx)
		}
	}
}

func PVmonprt(fo io.Writer, id int, PV []*PV) {
	switch id {
	case 0:
		if len(PV) > 0 {
			fmt.Fprintf(fo, "%s %d\n", PV_TYPE, len(PV))
		}
		for i := range PV {
			fmt.Fprintf(fo, " %s 1 8\n", PV[i].Name)
		}
	case 1:
		for i := range PV {
			fmt.Fprintf(fo, "%s_Hh H d %s_E E f\n", PV[i].Name, PV[i].Name)
			fmt.Fprintf(fo, "%s_th h d %s_Em e f\n", PV[i].Name, PV[i].Name)
			fmt.Fprintf(fo, "%s_He H d %s_S E f %s_te h d %s_Sm e f\n\n", PV[i].Name, PV[i].Name, PV[i].Name, PV[i].Name)
		}
	default:
		for i := range PV {
			fmt.Fprintf(fo, "%1d %3.1f ", PV[i].mEdy.Hhr, PV[i].mEdy.H)
			fmt.Fprintf(fo, "%1d %2.0f\n", PV[i].mEdy.Hmxtime, PV[i].mEdy.Hmx)

			fmt.Fprintf(fo, "%1d %3.1f ", PV[i].mSoldy.Hrs, PV[i].mSoldy.D)
			fmt.Fprintf(fo, "%1d %2.0f\n", PV[i].mSoldy.Mxtime, PV[i].mSoldy.Mx)
		}
	}
}

func PVmtprt(Simc *SIMCONTL, fo io.Writer, id int, PV []*PV, Mo int, tt int) {
	switch id {
	case 0:
		if len(PV) > 0 {
			fmt.Fprintf(fo, "%s %d\n", PV_TYPE, len(PV))
		}
		for i := range PV {
			fmt.Fprintf(fo, " %s 1 1\n", PV[i].Name)
		}
	case 1:
		for i := range PV {
			fmt.Fprintf(fo, "%s_E E f\n", PV[i].Name)
		}
	default:
		for i := range PV {
			fmt.Fprintf(fo, " %.2f\n", PV[i].mtEdy[Mo-1][tt-1].D*Simc.CffKWh)
		}
	}
}
