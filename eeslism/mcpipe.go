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

/*  pipe.c  */

package eeslism

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

/*  配管・ダクト 仕様入力 */

// Pipedata は `PIPE` / `DUCT` カタログのトークン1つを解釈して
// DTO(PipeCatDef)に入れる。
//
// 字句解釈だけを行い、既定値・番兵値(FNAN)の適用は buildEqcat が行う。
func Pipedata(cattype EqpType, s string, d *PipeCatDef) int {
	var id int

	switch cattype {
	case DUCT_TYPE:
		d.Kind = string(DUCT_TYPE)
	case PIPEDUCT_TYPE:
		d.Kind = string(PIPEDUCT_TYPE)
	default:
		panic(cattype)
	}

	// "="の位置を確認
	eqpos := strings.IndexByte(s, '=')
	if eqpos == -1 {
		// パラメータなし：カタログ名
		kind := d.Kind
		*d = PipeCatDef{Name: s, Kind: kind}
		return 0
	}

	// パラメータあり：キー=値 形式
	key := s[:eqpos]
	value := s[eqpos+1:]

	dt, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return catBadValue
	}

	if key == "Ko" {
		d.Ko = &dt
	} else {
		id = 1
	}

	return id
}

// buildPipeCat は `PIPE` / `DUCT` の DTO から内部モデル PIPECA を組み立てる。
func buildPipeCat(d *PipeCatDef) *PIPECA {
	c := new(PIPECA)
	c.name = ""
	if d.Kind == string(DUCT_TYPE) {
		c.Type = DUCT_PDT
	} else {
		c.Type = PIPE_PDT
	}
	if d.Name != "" {
		// C 版はカタログ名トークンを読んだ時点で既定値を入れる
		c.name = d.Name
		c.Ko = FNAN
	}
	if d.Ko != nil {
		c.Ko = *d.Ko
	}
	return c
}

/* --------------------------- */

/*  管長・ダクト長、周囲温度設定 */

func Pipeint(Pipe []*PIPE, Simc *SIMCONTL, Compnt []*COMPNT, Wd *WDAT) {
	for _, pipe := range Pipe {
		if pipe.Cmp.Ivparm != nil {
			pipe.L = *pipe.Cmp.Ivparm
		} else {
			pipe.L = FNAN
		}

		// C版は表示して計算を続ける(未入力は -999 のまま使われ、周囲が無いと毎時刻
		// `Undefined Pipe Environment` を表示する。-env が解決できないと NULL を参照して落ちる)。
		// Go 版は入力エラー
		if pipe.Cmp.Envname != "" {
			pipe.Tenv = envptr(pipe.Cmp.Envname, Simc, Compnt, Wd, nil)
			if pipe.Tenv == nil {
				inputErrorExit(Simc.msg(), "<Pipeint>",
					fmt.Sprintf("%s: -env %s が解決できません(周囲温度はスケジュール名・室名・Ta などのシステム変数で指定します)",
						pipe.Cmp.Name, pipe.Cmp.Envname), 1)
			}
		} else {
			pipe.Room = roomptr(pipe.Cmp.Roomname, Compnt)
			if pipe.Room == nil {
				if pipe.Cmp.Roomname == "" {
					inputErrorExit(Simc.msg(), "<Pipeint>",
						fmt.Sprintf("%s: 周囲がありません(SYSCMP で -env <周囲温度> か -room <室名> を指定します)", pipe.Cmp.Name), 1)
				}
				inputErrorExit(Simc.msg(), "<Pipeint>",
					fmt.Sprintf("%s: -room %s が ROOM にありません", pipe.Cmp.Name, pipe.Cmp.Roomname), 1)
			}
		}

		if pipe.Cat.Ko < 0.0 {
			catParamError(Simc.msg(), "<Pipeint>", string(pipe.Cmp.Eqptype), pipe.Cat.name, "Ko", pipe.Cat.Ko, "線熱通過率 [W/(mK)]。0 以上の値")
		}

		if pipe.L < 0.0 {
			if pipe.L == FNAN {
				inputErrorExit(Simc.msg(), "<Pipeint>",
					fmt.Sprintf("%s: 長さがありません(SYSCMP で -L <管長・ダクト長 [m]> を指定します)", pipe.Cmp.Name), 1)
			}
			inputErrorExit(Simc.msg(), "<Pipeint>", fmt.Sprintf("%s: -L %.4g は使えません(0 以上の値)", pipe.Cmp.Name, pipe.L), 1)
		}
	}
}

/* --------------------------- */

/*  特性式の係数  */

// [IN 1] ---> +------+ ---> [OUT 1] 空気 or 温水温度
//
//	| PIPE |
//
// [IN 2] ---> +------+ ---> [OUT 2] 湿度 (DUCT_PDTのみ)
func Pipecfv(Pipe []*PIPE, ferr msgOut) {
	for _, pipe := range Pipe {
		Te := 0.0
		if pipe.Cmp.Control != OFF_SW {
			if pipe.Cmp.Envname != "" {
				Te = *pipe.Tenv
			} else if pipe.Room != nil {
				Te = pipe.Room.Tot
			} else {
				Err := fmt.Sprintf("Undefined Pipe Environment  name=%s", pipe.Name)
				Eprint(ferr, "<Pipecfv>", Err)
			}
			pipe.Ko = pipe.Cat.Ko

			Eo1 := pipe.Cmp.Elouts[0]
			cG := spcheatWarn(ferr, Eo1.Fluid) * Eo1.G
			pipe.Ep = 1.0 - mathExp(-(pipe.Ko*pipe.L)/cG)
			pipe.D1 = cG * pipe.Ep
			pipe.Do = pipe.D1 * Te
			Eo1.Coeffo = cG
			Eo1.Co = pipe.Do
			Eo1.Coeffin[0] = pipe.D1 - cG

			if pipe.Cat.Type == DUCT_PDT {
				Eo2 := pipe.Cmp.Elouts[1]
				Eo2.Coeffo = 1.0
				Eo2.Co = 0.0
				Eo2.Coeffin[0] = -1.0
			}
		}
	}
}

/* --------------------------- */

/* 取得熱量の計算 */

func Pipeene(Pipe []*PIPE) {
	for _, pipe := range Pipe {
		pipe.Tin = pipe.Cmp.Elins[0].Sysvin

		if pipe.Cmp.Control != OFF_SW {
			Eo := pipe.Cmp.Elouts[0]
			pipe.Tout = pipe.Do
			pipe.Q = pipe.Do - pipe.D1*pipe.Tin

			if pipe.Room != nil {
				pipe.Room.Qeqp += (-pipe.Q)
			}

			if pipe.Cat.Type == DUCT_PDT {
				Eo = pipe.Cmp.Elouts[1]
				pipe.Xout = Eo.Sysv
				pipe.RHout = FNRhtx(pipe.Tout, pipe.Xout)
				pipe.Hout = FNH(pipe.Tout, Eo.Sysv)
			} else {
				pipe.Hout = FNAN
			}
		} else {
			pipe.Q = 0.0
		}
	}
}

/* --------------------------- */

/* 負荷計算用設定値のポインター */

func pipeldsptr(load *ControlSWType, key []string, Pipe *PIPE, idmrk *byte) (VPTR, error) {
	var err error
	var vptr VPTR

	if key[1] == "Tout" {
		vptr.V = &Pipe.Toset
		vptr.Type = VAL_CTYPE
		vptr.Assignable = true
		Pipe.Loadt = load
		*idmrk = 't'
	} else if Pipe.Cat.Type == DUCT_PDT && key[1] == "xout" {
		vptr.V = &Pipe.Xoset
		vptr.Type = VAL_CTYPE
		vptr.Assignable = true
		Pipe.Loadx = load
		*idmrk = 'x'
	} else {
		err = errors.New("Tout or xout expected")
	}

	return vptr, err
}

/* ------------------------------------------ */

/* 負荷計算用設定値のスケジュール設定 */

func pipeldsschd(Pipe *PIPE) {
	Eo := Pipe.Cmp.Elouts[0]

	if Pipe.Loadt != nil {
		if Eo.Control != OFF_SW {
			if Pipe.Toset > TEMPLIMIT {
				Eo.Control = LOAD_SW
				Eo.Sysv = Pipe.Toset
			} else {
				Eo.Control = OFF_SW
			}
		}
	}

	if Pipe.Cat.Type == DUCT_PDT && Pipe.Loadx != nil {
		if len(Pipe.Cmp.Elouts) > 1 {
			Eo = Pipe.Cmp.Elouts[1]
			if Eo.Control != OFF_SW {
				if Pipe.Xoset > 0.0 {
					Eo.Control = LOAD_SW
					Eo.Sysv = Pipe.Xoset
				} else {
					Eo.Control = OFF_SW
				}
			}
		}
	}
}

/* --------------------------- */

func pipeprint(fo io.Writer, id int, Pipe []*PIPE) {
	switch id {
	case 0:
		if len(Pipe) > 0 {
			cfprintf(fo, "%s %d\n", PIPEDUCT_TYPE, len(Pipe))
		}
		for _, pipe := range Pipe {
			cfprintf(fo, " %s 1 5\n", pipe.Name)
		}
	case 1:
		for _, pipe := range Pipe {
			cfprintf(fo, "%s_c c c %s_G m f %s_Ti t f %s_To t f %s_Q q f\n",
				pipe.Name, pipe.Name, pipe.Name, pipe.Name, pipe.Name)
		}
	default:
		for _, pipe := range Pipe {
			cfprintf(fo, "%c %6.4g %4.1f %4.1f %.2f\n",
				pipe.Cmp.Elouts[0].Control, pipe.Cmp.Elouts[0].G,
				pipe.Tin, pipe.Cmp.Elouts[0].Sysv, pipe.Q)
		}
	}
}

/* --------------------------- */

/* 日積算値に関する処理 */

// dyint は PIPE の日集計をリセットする。
func (s *pipeSum) dyint() {
	s.Tidy.dyint()
	s.Qdy.dyint()
}

// monint は PIPE の月集計をリセットする。
func (s *pipeSum) monint() {
	s.Tidy.monint()
	s.Qdy.monint()
}

func pipedyint(Pipe []*PIPE) {
	for _, pipe := range Pipe {
		pipe.dyint()
	}
}

func pipemonint(Pipe []*PIPE) {
	for _, pipe := range Pipe {
		pipe.monint()
	}
}

func pipeday(Simc *SIMCONTL, Mon int, Day int, ttmm int, Pipe []*PIPE, Nday int, SimDayend int) {
	for _, pipe := range Pipe {
		// 日集計・月集計。運転判定は C 版と同じく機器の cmp->control
		// (出口の Elouts[0].Control は負荷計算の設定値が無効なとき機器と別に OFF になる: pipeldsschd)
		pipe.Tidy.sum(Mon, Day, ttmm, pipe.Cmp.Control, pipe.Tin, Nday, SimDayend)
		pipe.Qdy.sum(Simc, Mon, Day, ttmm, pipe.Cmp.Control, pipe.Q, Nday, SimDayend)
	}
}

func pipedyprt(fo io.Writer, id int, Pipe []*PIPE) {
	pipedmprt(fo, id, Pipe, dmDay)
}

func pipemonprt(fo io.Writer, id int, Pipe []*PIPE) {
	pipedmprt(fo, id, Pipe, dmMon)
}

// pipedmprt は pipedyprt（k=dmDay）と pipemonprt（k=dmMon）の共通本体。
func pipedmprt(fo io.Writer, id int, Pipe []*PIPE, k dmKind) {
	switch id {
	case 0:
		if len(Pipe) > 0 {
			cfprintf(fo, "%s %d\n", PIPEDUCT_TYPE, len(Pipe))
		}
		for _, pipe := range Pipe {
			cfprintf(fo, " %s 1 14\n", pipe.Name)
		}

	case 1:
		for _, pipe := range Pipe {
			cfprintf(fo, "%s_Ht H d %s_T T f ", pipe.Name, pipe.Name)
			cfprintf(fo, "%s_ttn h d %s_Tn t f %s_ttm h d %s_Tm t f\n", pipe.Name, pipe.Name, pipe.Name, pipe.Name)
			cfprintf(fo, "%s_Hh H d %s_Qh Q f %s_Hc H d %s_Qc Q f\n", pipe.Name, pipe.Name, pipe.Name, pipe.Name)
			cfprintf(fo, "%s_th h d %s_qh q f %s_tc h d %s_qc q f\n\n", pipe.Name, pipe.Name, pipe.Name, pipe.Name)
		}

	default:
		for _, pipe := range Pipe {
			cfprintf(fo, "%1d %3.1f %1d %3.1f %1d %3.1f ",
				pipe.Tidy.at(k).Hrs, pipe.Tidy.at(k).M, pipe.Tidy.at(k).Mntime,
				pipe.Tidy.at(k).Mn, pipe.Tidy.at(k).Mxtime, pipe.Tidy.at(k).Mx)
			cfprintf(fo, "%1d %3.1f ", pipe.Qdy.at(k).Hhr, pipe.Qdy.at(k).H)
			cfprintf(fo, "%1d %3.1f ", pipe.Qdy.at(k).Chr, pipe.Qdy.at(k).C)
			cfprintf(fo, "%1d %2.0f ", pipe.Qdy.at(k).Hmxtime, pipe.Qdy.at(k).Hmx)
			cfprintf(fo, "%1d %2.0f\n", pipe.Qdy.at(k).Cmxtime, pipe.Qdy.at(k).Cmx)
		}
	}
}

// 配管、ダクト内部変数のポインターを作成します
func pipevptr(key []string, Pipe *PIPE) (VPTR, error) {
	var err error
	var vptr VPTR
	switch key[1] {
	case "Tout":
		vptr.V = &Pipe.Tout
		vptr.Type = VAL_CTYPE
	case "hout":
		vptr.V = &Pipe.Hout
		vptr.Type = VAL_CTYPE
	case "xout":
		vptr.V = &Pipe.Xout
		vptr.Type = VAL_CTYPE
	case "RHout":
		vptr.V = &Pipe.RHout
		vptr.Type = VAL_CTYPE
	default:
		err = errors.New("Tout, hout, xout or RHout is expected")
	}

	return vptr, err
}
