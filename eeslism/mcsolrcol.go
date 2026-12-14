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

import (
	"errors"
	"fmt"
	"io"

	"strconv"
	"strings"
)

/*　太陽熱集熱器

機器仕様入力　　　　*/

// Colldata は `COL` / `ACOL` カタログのトークン1つを解釈して
// DTO(CollCatDef)に入れる。
//
// 字句解釈だけを行い、既定値・番兵値(FNAN)の適用は buildEqcat が行う。
// typeStr は行頭の機器種別キーワードで、水熱源(`COL`)か空気熱源(`ACOL`)かを決める。
func Colldata(typeStr EqpType, s string, d *CollCatDef) int {
	var st string
	id := 0

	if typeStr == COLLECTOR_TYPE {
		d.Kind = string(COLLECTOR_TYPE)
	} else {
		d.Kind = string(ACOLLECTOR_TYPE)
	}

	if idx := strings.Index(s, "="); idx == -1 {
		kind := d.Kind
		*d = CollCatDef{Name: s, Kind: kind}
	} else {
		st = s[idx+1:]
		s = s[:idx]

		dt, err := strconv.ParseFloat(st, 64)
		if err != nil {
			// C版は atof で黙って 0 にする。Go 版は入力エラー
			return catBadValue
		}

		switch s {
		case "b0":
			d.B0 = &dt
		case "b1":
			d.B1 = &dt
		case "Fd":
			d.Fd = &dt
		case "Ac":
			d.Ac = &dt
		case "Ag":
			d.Ag = &dt
		default:
			id = 1
		}
	}

	return id
}

// buildCollCat は `COL` / `ACOL` の DTO から内部モデル COLLCA を組み立てる。
//
// 総合熱損失係数 Ko(= b1/Fd)は派生量なので、ここではなく Collint が計算する。
func buildCollCat(d *CollCatDef) *COLLCA {
	c := new(COLLCA)
	c.name = ""
	c.Fd = 0.9 // C 版 Eqcadata がカタログ確保直後に入れる既定値
	if d.Kind == string(ACOLLECTOR_TYPE) {
		c.Type = ACOLLECTOR_PDT
	} else {
		c.Type = COLLECTOR_PDT
	}
	if d.Name != "" {
		// C 版はカタログ名トークンを読んだ時点で既定値を入れる
		c.name = d.Name
		c.b0 = FNAN
		c.b1 = FNAN
		c.Ac = FNAN
		c.Ag = FNAN
	}
	if d.B0 != nil {
		c.b0 = *d.B0
	}
	if d.B1 != nil {
		c.b1 = *d.B1
	}
	if d.Fd != nil {
		c.Fd = *d.Fd
	}
	if d.Ac != nil {
		c.Ac = *d.Ac
	}
	if d.Ag != nil {
		c.Ag = *d.Ag
	}
	return c
}

/* ------------------------------------- */

/*  初期設定 */

func Collint(Coll []*COLL, Exs []*EXSF, Wd *WDAT, ferr msgOut) {
	for _, coll := range Coll {
		coll.Ta = &Wd.T
		coll.sol = nil
		for _, exs := range Exs {
			if coll.Cmp.Exsname == exs.Name {
				coll.sol = exs
			}
		}
		// C版は表示して計算を続ける(未入力は -999 のまま使われ、-exs が無いと NULL を参照して落ちる)。
		// Go 版は入力エラー
		if coll.sol == nil {
			inputErrorExit(ferr, "<Collint>",
				fmt.Sprintf("%s: -exs %s が EXSRF にありません(集熱器は SYSCMP で集熱面 -exs <EXSRF の外表面名> を指定します)",
					coll.Cmp.Name, coll.Cmp.Exsname), 1)
		}

		kind := string(coll.Cmp.Eqptype)
		if coll.Cat.b0 < 0.0 {
			catParamError(ferr, "<Collint>", kind, coll.Cat.name, "b0", coll.Cat.b0, "0 以上の値")
		}
		if coll.Cat.b1 < 0.0 {
			catParamError(ferr, "<Collint>", kind, coll.Cat.name, "b1", coll.Cat.b1, "0 以上の値")
		}
		if coll.Cmp.Ac < 0.0 {
			// 計算に使う集熱面積は SYSCMP の Ac=(無ければカタログの Ac=)。
			// C版はカタログの Ac だけを見るので、SYSCMP の Ac= があっても表示する
			if coll.Cmp.Ac == FNAN {
				inputErrorExit(ferr, "<Collint>",
					fmt.Sprintf("%s: 集熱面積 Ac がありません(EQPCAT の %s %s か SYSCMP に Ac=<値> を書いてください)",
						coll.Cmp.Name, kind, coll.Cat.name), 1)
			}
			catParamError(ferr, "<Collint>", kind, coll.Cat.name, "Ac", coll.Cmp.Ac, "0 以上の値")
		}
		// Ag(集熱器総面積)は C版の計算で使われないので確かめない(C版は未入力を表示する)

		// 総合熱損失係数[W/(m2･K)]の計算
		// 【注意】機器ごとのループだがカタログ(共有されうる)に書き込む。入力 b1/Fd
		// だけから決まる値なので、同じカタログを複数台が使っても結果は変わらない
		// (C版と同じ。比較ケース solar_collector/collector_shared_cat_test.txt)。
		coll.Cat.Ko = coll.Cat.b1 / coll.Cat.Fd
	}
}

// 集熱器の相当外気温度を計算する（制御用）
func CalcCollTe(Coll []*COLL) {
	for _, coll := range Coll {
		if coll.sol == nil || coll.Ta == nil {
			// 設置面(-exs)・外気温度が解決できない(C版は NULL を参照して落ちる・ハングする)
			eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<CalcCollTe>", fmt.Sprintf("Name=%s -exs が不正です", coll.Cmp.Name)))
		}
		tgaKo := coll.Cat.b0 / coll.Cat.b1
		coll.Te = scolte(tgaKo, coll.sol.Cinc, coll.sol.Idre, coll.sol.Idf, *coll.Ta)
	}
}

/* ------------------------------------- */

/*  特性式の係数   */

// +------+ ---> [OUT 1]
// | COLL |
// +------+ ---> [OUT 2] ACOLLECTOR_PDTのみ
func Collcfv(Coll []*COLL, ferr msgOut) {
	for _, coll := range Coll {
		// 制御用の相当外気温度（現在時刻）は計算済みなのでここでは計算しない
		if coll.Cmp.Control != OFF_SW {
			Eo1 := coll.Cmp.Elouts[0]
			Kcw := coll.Cat.b1
			cG := spcheatWarn(ferr, Eo1.Fluid) * Eo1.G
			coll.ec = 1.0 - mathExp(-Kcw*coll.Cmp.Ac/cG)
			coll.D1 = cG * coll.ec
			coll.Do = coll.D1 * coll.Te

			Eo1.Coeffo = cG
			Eo1.Co = coll.Do
			Eo1.Coeffin[0] = coll.D1 - cG

			if coll.Cat.Type == ACOLLECTOR_PDT {
				Eo2 := coll.Cmp.Elouts[1]
				Eo2.Coeffo = 1.0
				Eo2.Co = 0.0
				Eo2.Coeffin[0] = -1.0
			}
		}
	}
}

/* ------------------------------------- */

/*  集熱量の計算 */

func Collene(Coll []*COLL) {
	for _, coll := range Coll {
		coll.Tin = coll.Cmp.Elins[0].Sysvin

		if coll.Cmp.Control != OFF_SW {
			coll.Q = coll.Do - coll.D1*coll.Tin
		} else {
			coll.Q = 0.0
		}

		// 集熱板温度の計算
		if coll.Q > 0. {
			coll.Tcb = coll.Te - coll.Q/(coll.Ac*coll.Cat.Ko)
		} else {
			// 集熱ポンプ停止時は相当外気温度に等しいとする
			coll.Tcb = coll.Te
		}

		coll.Sol = coll.sol.Iw * coll.Cmp.Ac
	}
}

/* ------------------------------------- */

/*  集熱器到達温度　Te　　　　　　　*/

func scolte(rtgko, cinc, Idre, Idf, Ta float64) float64 {
	Cidf := 0.91
	return rtgko*(Glscid(cinc)*Idre+Cidf*Idf) + Ta
}

/* ------------------------------------- */

// 集熱器内部変数のポインターの作成
func collvptr(key []string, Coll *COLL) (VPTR, error) {
	switch key[1] {
	case "Te":
		return VPTR{V: &Coll.Te, Type: VAL_CTYPE}, nil
	case "Tcb":
		return VPTR{V: &Coll.Tcb, Type: VAL_CTYPE}, nil
	}

	return VPTR{}, errors.New("collvptr error")
}

/* ------------------------------------------------------------- */

func collprint(fo io.Writer, id int, Coll []*COLL) {
	switch id {
	case 0:
		if len(Coll) > 0 {
			cfprintf(fo, "%s %d\n", COLLECTOR_TYPE, len(Coll))
		}
		for _, coll := range Coll {
			cfprintf(fo, " %s 1 7\n", coll.Name)
		}
	case 1:
		for _, coll := range Coll {
			cfprintf(fo, "%s_c c c %s_Ti t f %s_To t f %s_Te t f %s_Tcb t f %s_Q q f %s_S e f\n",
				coll.Name, coll.Name, coll.Name, coll.Name, coll.Name, coll.Name, coll.Name)
		}
	default:
		for _, coll := range Coll {
			cfprintf(fo, "%c %4.1f %4.1f %4.1f %4.1f %3.0f %3.0f\n",
				coll.Cmp.Elouts[0].Control,
				coll.Tin, coll.Cmp.Elouts[0].Sysv, coll.Te, coll.Tcb, coll.Q, coll.Sol)
		}
	}
}

/* --------------------------- */

/* 日積算値に関する処理 */

// dyint は COLL の日集計をリセットする。
func (s *collSum) dyint() {
	s.Tidy.dyint()  // 温度の日次積分
	s.Qdy.dyint()   // 熱量の日次積分
	s.Soldy.dyint() // 経済性指標の日次積分
}

// monint は COLL の月集計をリセットする。
func (s *collSum) monint() {
	s.Tidy.monint()  // 温度の月次積分
	s.Qdy.monint()   // 熱量の月次積分
	s.Soldy.monint() // 経済性指標の月次積分
}

func colldyint(Coll []*COLL) {
	for _, coll := range Coll {
		coll.dyint()
	}
}

func collmonint(Coll []*COLL) {
	for _, coll := range Coll {
		coll.monint()
	}
}

func collday(Simc *SIMCONTL, Mon, Day, ttmm int, Coll []*COLL, Nday, SimDayend int) {
	var sw ControlSWType

	for _, coll := range Coll {
		// 日次・月次集計
		coll.Tidy.sum(Mon, Day, ttmm, coll.Cmp.Control, coll.Tin, Nday, SimDayend)    // 温度の日次・月次集計
		coll.Qdy.sum(Simc, Mon, Day, ttmm, coll.Cmp.Control, coll.Q, Nday, SimDayend) // 熱量の日次・月次集計

		if coll.Sol > 0.0 {
			sw = ON_SW
		} else {
			sw = OFF_SW
		}
		coll.Soldy.sum(Simc, Mon, Day, ttmm, sw, coll.Sol, Nday, SimDayend)
	}
}

func colldyprt(fo io.Writer, id int, Coll []*COLL) {
	colldmprt(fo, id, Coll, dmDay)
}

func collmonprt(fo io.Writer, id int, Coll []*COLL) {
	colldmprt(fo, id, Coll, dmMon)
}

// colldmprt は colldyprt（k=dmDay）と collmonprt（k=dmMon）の共通本体。
func colldmprt(fo io.Writer, id int, Coll []*COLL, k dmKind) {
	switch id {
	case 0:
		if len(Coll) > 0 {
			cfprintf(fo, "%s %d\n", COLLECTOR_TYPE, len(Coll))
		}
		for _, coll := range Coll {
			cfprintf(fo, " %s 1 18\n", coll.Name)
		}
	case 1:
		for _, coll := range Coll {
			cfprintf(fo, "%s_Ht H d %s_T T f ", coll.Name, coll.Name)
			cfprintf(fo, "%s_ttn h d %s_Tn t f %s_ttm h d %s_Tm t f\n", coll.Name, coll.Name, coll.Name, coll.Name)
			cfprintf(fo, "%s_Hh H d %s_Qh Q f %s_Hc H d %s_Qc Q f\n", coll.Name, coll.Name, coll.Name, coll.Name)
			cfprintf(fo, "%s_th h d %s_qh q f %s_tc h d %s_qc q f\n", coll.Name, coll.Name, coll.Name, coll.Name)
			cfprintf(fo, "%s_He H d %s_S E f %s_te h d %s_Sm e f\n\n", coll.Name, coll.Name, coll.Name, coll.Name)
		}
	default:
		for _, coll := range Coll {
			cfprintf(fo, "%1d %3.1f %1d %3.1f %1d %3.1f ",
				coll.Tidy.at(k).Hrs, coll.Tidy.at(k).M, coll.Tidy.at(k).Mntime, coll.Tidy.at(k).Mn,
				coll.Tidy.at(k).Mxtime, coll.Tidy.at(k).Mx)
			cfprintf(fo, "%1d %3.1f ", coll.Qdy.at(k).Hhr, coll.Qdy.at(k).H)
			cfprintf(fo, "%1d %3.1f ", coll.Qdy.at(k).Chr, coll.Qdy.at(k).C)
			cfprintf(fo, "%1d %2.0f ", coll.Qdy.at(k).Hmxtime, coll.Qdy.at(k).Hmx)
			cfprintf(fo, "%1d %2.0f ", coll.Qdy.at(k).Cmxtime, coll.Qdy.at(k).Cmx)
			cfprintf(fo, "%1d %3.1f ", coll.Soldy.at(k).Hrs, coll.Soldy.at(k).D)
			cfprintf(fo, "%1d %2.0f\n", coll.Soldy.at(k).Mxtime, coll.Soldy.at(k).Mx)
		}
	}
}
