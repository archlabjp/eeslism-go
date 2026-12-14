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
			// 設置方式 A:架台 B:屋根置き C:屋根材。
			// C版は先頭1文字だけを見て、A・B・C 以外は係数 A・B を -999 のまま計算する
			if s2 != "A" && s2 != "B" && s2 != "C" {
				return catBadValue
			}
			d.InstallType = s2
			return id
		}

		var err error
		dt, err = strconv.ParseFloat(s2, 64)
		if err != nil {
			// C版は atof で黙って 0 にする。Go 版は入力エラー
			return catBadValue
		}

		// C版は strncmp でキーの先頭だけを見る(`KHDx=` も KHD になる)。Go 版は完全一致
		switch s1 {
		case "KHD":
			// 日射量年変動補正係数
			d.KHD = &dt
		case "KPD":
			// 経時変化補正係数
			d.KPD = &dt
		case "KPM":
			// アレイ負荷整合補正係数
			d.KPM = &dt
		case "KPA":
			// アレイ回路補正係数
			d.KPA = &dt
		case "EffInv":
			// インバータ実行効率
			d.EffInv = &dt
		case "apmax":
			// 最大出力温度係数
			d.Apmax = &dt
		case "PVcap":
			// 太陽電池容量
			d.PVcap = &dt
		case "Area":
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

func PVint(PV []*PV, Exs []*EXSF, Wd *WDAT, ferr msgOut) {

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

		// C版は表示して計算を続ける(未入力は -999 のまま使われ、-exs が無いと NULL を参照して落ちる)。
		// Go 版は入力エラー
		if PV[i].Sol == nil {
			inputErrorExit(ferr, "<PVint>",
				fmt.Sprintf("%s: -exs %s が EXSRF にありません(太陽電池は SYSCMP で設置面 -exs <EXSRF の外表面名> を指定します)",
					PV[i].Cmp.Name, PV[i].Cmp.Exsname), 1)
		}

		cat := PV[i].Cat
		kind := string(PV_TYPE)
		for _, p := range []struct {
			key string
			v   float64
		}{{"KHD", cat.KHD}, {"KPD", cat.KPD}, {"KPM", cat.KPM}, {"KPA", cat.KPA}, {"EffInv", cat.effINO}} {
			if p.v < 0.0 {
				catParamError(ferr, "<PVint>", kind, cat.Name, p.key, p.v, "0 以上の値")
			}
		}
		if cat.apmax > 0.0 {
			// 最大出力温度係数は負(温度が上がると出力が下がる)。C版も入力の誤りとして表示する
			catParamError(ferr, "<PVint>", kind, cat.Name, "apmax", cat.apmax, "最大出力温度係数 [%/℃]。0 以下の値")
		}
		if cat.A == FNAN || cat.B == FNAN {
			// 設置方式が無いとアレイ温度の計算係数が -999 のまま使われる
			inputErrorExit(ferr, "<PVint>",
				fmt.Sprintf("%s %s: InstallType がありません(EQPCAT の %s %s に InstallType=A(架台)・B(屋根置き)・C(屋根材)のどれかを書いてください)",
					kind, cat.Name, kind, cat.Name), 1)
		}
		// 太陽電池容量・アレイ面積は SYSCMP の PVcap=・Area=(無ければカタログの値)
		if PV[i].PVcap < 0.0 {
			pvAreaError(ferr, PV[i], "PVcap", PV[i].PVcap)
		}
		if PV[i].Area < 0.0 {
			pvAreaError(ferr, PV[i], "Area", PV[i].Area)
		}

		// 計算途中で変化しない各種補正係数の積
		PV[i].KConst = PV[i].Cat.KHD * PV[i].Cat.KPD * PV[i].Cat.KPM * PV[i].Cat.KPA * PV[i].Cat.effINO
	}
}

// pvAreaError は太陽電池容量 PVcap・アレイ面積 Area が未入力・負のときに入力エラーで止める
// (Go 独自の補助関数)。
func pvAreaError(ferr msgOut, pv *PV, key string, v float64) {
	if v == FNAN {
		inputErrorExit(ferr, "<PVint>",
			fmt.Sprintf("%s: %s がありません(EQPCAT の PV %s か SYSCMP に %s=<値> を書いてください)",
				pv.Cmp.Name, key, pv.Cat.Name, key), 1)
	}
	inputErrorExit(ferr, "<PVint>", fmt.Sprintf("%s: %s=%.4g は使えません(0 以上の値)", pv.Cmp.Name, key, v), 1)
}

// 太陽光発電の発電量計算
/* ------------------------------------- */

/*  集熱量の計算 */

func PVene(PV []*PV) {
	for i := range PV {
		if PV[i].Ta == nil || PV[i].V == nil || PV[i].I == nil {
			// 設置面(-exs)が解決できない(PVint の警告のあと C版は NULL を参照して落ちる)
			eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<PVene>", fmt.Sprintf("Name=%s -exs が不正です", PV[i].Cmp.Name)))
		}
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
			cfprintf(fo, "%s %d\n", PV_TYPE, len(PV))
		}
		for i := range PV {
			cfprintf(fo, " %s 1 4\n", PV[i].Name)
		}

	case 1:
		for i := range PV {
			cfprintf(fo, " %s_TPV t f %s_I e f %s_P e f %s_Eff r f \n",
				PV[i].Name, PV[i].Name, PV[i].Name, PV[i].Name)
		}

	default:
		for i := range PV {
			cfprintf(fo, " %4.1f %4.0f %3.0f %.3f\n",
				PV[i].TPV, PV[i].Iarea, PV[i].Power, PV[i].Eff)
		}
	}
}

/* --------------------------- */

/* 日積算値に関する処理 */

// dyint は PV の日集計をリセットする（月・時刻別集計 mtEdy は対象外）。
func (s *pvSum) dyint() {
	s.Edy.dyint()
	s.Soldy.dyint()
}

// monint は PV の月集計をリセットする（月・時刻別集計 mtEdy は対象外）。
func (s *pvSum) monint() {
	s.Edy.monint()
	s.Soldy.monint()
}

func PVdyint(PV []*PV) {
	for i := range PV {
		PV[i].dyint()
	}
}

func PVmonint(PV []*PV) {
	for i := range PV {
		PV[i].monint()
	}
}

func PVday(Simc *SIMCONTL, Mon int, Day int, ttmm int, PV []*PV, Nday int, SimDayend int) {
	for i := range PV {
		var sw ControlSWType
		if PV[i].Power > 0.0 {
			sw = ON_SW
		} else {
			sw = OFF_SW
		}

		// 日間・月間集計
		PV[i].Edy.sum(Simc, Mon, Day, ttmm, sw, PV[i].Power, Nday, SimDayend)

		if *PV[i].I > 0.0 {
			sw = ON_SW
		} else {
			sw = OFF_SW
		}
		// 日射量の日間・月間集計
		PV[i].Soldy.sum(Simc, Mon, Day, ttmm, sw, *PV[i].I, Nday, SimDayend)

		// 月・時刻のクロス集計（C版同様、sw は日射量による判定のまま）
		PV[i].mtEdy.sum(Mon, Day, ttmm, sw, PV[i].Power)
	}
}

func PVdyprt(fo io.Writer, id int, PV []*PV) {
	PVdmprt(fo, id, PV, dmDay)
}

func PVmonprt(fo io.Writer, id int, PV []*PV) {
	PVdmprt(fo, id, PV, dmMon)
}

// PVdmprt は PVdyprt（k=dmDay）と PVmonprt（k=dmMon）の共通本体。
func PVdmprt(fo io.Writer, id int, PV []*PV, k dmKind) {
	switch id {
	case 0:
		if len(PV) > 0 {
			cfprintf(fo, "%s %d\n", PV_TYPE, len(PV))
		}
		for i := range PV {
			cfprintf(fo, " %s 1 8\n", PV[i].Name)
		}
	case 1:
		for i := range PV {
			cfprintf(fo, "%s_Hh H d %s_E E f \n", PV[i].Name, PV[i].Name)
			cfprintf(fo, "%s_th h d %s_Em e f \n", PV[i].Name, PV[i].Name)
			cfprintf(fo, "%s_He H d %s_S E f %s_te h d %s_Sm e f\n\n", PV[i].Name, PV[i].Name, PV[i].Name, PV[i].Name)
		}
	default:
		for i := range PV {
			cfprintf(fo, "%1d %3.1f ", PV[i].Edy.at(k).Hhr, PV[i].Edy.at(k).H)
			cfprintf(fo, "%1d %2.0f\n", PV[i].Edy.at(k).Hmxtime, PV[i].Edy.at(k).Hmx)

			cfprintf(fo, "%1d %3.1f ", PV[i].Soldy.at(k).Hrs, PV[i].Soldy.at(k).D)
			cfprintf(fo, "%1d %2.0f\n", PV[i].Soldy.at(k).Mxtime, PV[i].Soldy.at(k).Mx)
		}
	}
}

func PVmtprt(Simc *SIMCONTL, fo io.Writer, id int, PV []*PV, Mo int, tt int) {
	switch id {
	case 0:
		if len(PV) > 0 {
			cfprintf(fo, "%s %d\n", PV_TYPE, len(PV))
		}
		for i := range PV {
			cfprintf(fo, " %s 1 1\n", PV[i].Name)
		}
	case 1:
		for i := range PV {
			cfprintf(fo, "%s_E E f \n", PV[i].Name)
		}
	default:
		for i := range PV {
			cfprintf(fo, " %.2f \n", PV[i].mtEdy[Mo-1][tt-1].D*Simc.CffKWh)
		}
	}
}
