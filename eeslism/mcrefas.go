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

/*  refas.c */

package eeslism

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

/*
	圧縮式冷凍機

機器仕様入力
*/
// Refadata は `REFA` カタログのトークン1つを解釈して DTO(RefaCatDef)に入れる。
//
// 字句解釈だけを行い、既定値・番兵値(FNAN)の適用と、
// `c=` による標準圧縮機特性の名前解決は buildEqcat が行う。
//
// cur は「いま読んでいる定格能力ブロック」を指すカーソルで、
// `m=C` / `m=H` を読むたびに切り替わる。C 版は同じ役割を static 変数で持っており、
// **エントリをまたいでも持ち越される**(名前トークンで cool/heat を nil に戻しても
// カーソルは前のエントリのブロックを指したまま)。この字句状態は
// 「どの production に値が入るか」を決めるものなので parse 側の責務であり、
// parseEqcat が REFA セクション全体を通して1つの cur を持ち回る。
func Refadata(s string, d *RefaCatDef, cur **RefaRating) int {
	var dt float64
	var id int

	// '=' の位置を見つける（C版の st = strchr(s, '=') に相当）
	eqpos := strings.Index(s, "=")

	if eqpos < 0 && !strings.Contains(s, "-") {
		// イコールとハイフンが含まれていない場合の処理(カタログ名)
		*d = RefaCatDef{Name: s}
	} else if s == "-U" {
		d.UnlimitedCapacity = true
	} else if eqpos < 0 {
		// `-U` 以外の `-X` など。C版は NULL の st を参照して落ちる
		id = catUnknownKey
	} else {
		// C版はキーの先頭1文字(a・c・p・m・W)や先頭2〜3文字(strncmp)で判定し、
		// 値も先頭1文字しか見ない(`a=air` は `a`、`m=Cool` は `C`)。
		// Go 版はキーを完全一致で見て、値の綴り違い・不明なキーを入力エラーにする。
		key, valstr := s[:eqpos], s[eqpos+1:]
		switch key {
		case "a":
			// 熱源 a:空冷(空気熱源) w:冷却塔。C版は先頭1文字だけを使う
			if valstr != "a" && valstr != "w" {
				return catBadValue
			}
			d.HeatSource = valstr
		case "c":
			// c=R 形式: 標準圧縮機特性の名前(解決は buildEqcat)
			d.Compressor = valstr
		case "p":
			// 部分負荷特性。C版でも使われない
			if len(valstr) > 0 {
				d.PartLoad = valstr
			}
		case "m":
			// m=H または m=C 形式
			if len(valstr) != 1 {
				return catBadValue
			}
			c := ControlSWType(valstr[0])
			if c == COOLING_SW {
				d.Cool = new(RefaRating)
				*cur = d.Cool
			} else if c == HEATING_SW {
				d.Heat = new(RefaRating)
				*cur = d.Heat
			} else {
				// C版はモードの数だけ数えて定格値の領域を確保せず、後の Refaint で NULL を参照する
				return catBadValue
			}
			d.Modes = append(d.Modes, valstr)
		case "Qo", "Go", "Two", "eo", "Qex", "Gex", "Tex", "eex", "W", "Wo", "Ph":
			// パラメータ=値 形式
			var err error
			dt, err = strconv.ParseFloat(valstr, 64)
			if err != nil {
				// C版は atof で黙って 0 にする
				return catBadValue
			}
			if key == "Ph" {
				d.PumpPower = &dt
				break
			}
			if *cur == nil {
				// `m=` より前の定格値。C版は前の REFA の最後のモードの値を書き換える(無ければ NULL 参照)
				return catNoMode
			}
			switch key {
			case "Qo":
				(*cur).Qo = &dt
			case "Go":
				(*cur).Go = &dt
			case "Two":
				(*cur).Two = &dt
			case "eo":
				(*cur).Eo = &dt
			case "Qex":
				(*cur).Qex = &dt
			case "Gex":
				(*cur).Gex = &dt
			case "Tex":
				(*cur).Tex = &dt
			case "eex":
				(*cur).Eex = &dt
			case "W", "Wo":
				(*cur).Wo = &dt
			}
		default:
			id = catUnknownKey
		}
	}
	return id
}

// buildRefaCat は Building のヒートポンプのカタログから内部モデル REFACA を組み立てる。
//
// compressor(`c=` の圧縮機タイプ名。名前に戻したもの)を Rfcmp(標準圧縮機特性カタログ)から引き当てる。
// 見つからなければ nil のままで、not found を戻り値 false で返す
// (C 版は Refadata の戻り値 1 として同じ位置に入力エラーを出す)。
func buildRefaCat(d *HeatPump, compressor string, Rfcmp []*RFCMP) (*REFACA, bool) {
	c := new(REFACA)
	c.name = ""
	if d.Name != "" {
		// C 版はカタログ名トークンを読んだ時点で既定値を入れる
		c.name = d.Name
		c.mode = nil
		c.unlimcap = 'n'
		c.cool = nil
		c.heat = nil
		c.awtyp = ' '
		c.rfc = nil
		c.Ph = FNAN
	}
	if d.HeatSource != "" {
		c.awtyp = rune(d.HeatSource[0])
	}
	if d.UnlimitedCapacity {
		c.unlimcap = 'y'
	}
	// d.PartLoad(部分負荷特性)は C版でも使われない

	resolved := true
	if compressor != "" {
		resolved = false
		for _, rfc := range Rfcmp {
			if compressor == rfc.cname {
				c.rfc = rfc
				resolved = true
				break
			}
		}
	}

	for _, m := range d.Modes {
		c.mode = append(c.mode, ControlSWType(m[0]))
	}
	c.cool = buildRefaRating(d.Cool)
	c.heat = buildRefaRating(d.Heat)

	if d.PumpPower != nil {
		c.Ph = *d.PumpPower
	}
	return c, resolved
}

// buildRefaRating は定格能力ブロックの DTO から内部モデル HPCH を組み立てる。
// 未指定の項目は C 版と同じくゼロのままにする(番兵値は入らない)。
func buildRefaRating(r *RefaRating) *HPCH {
	if r == nil {
		return nil
	}
	h := new(HPCH)
	if r.Qo != nil {
		h.Qo = *r.Qo
	}
	if r.Go != nil {
		h.Go = *r.Go
	}
	if r.Two != nil {
		h.Two = *r.Two
	}
	if r.Eo != nil {
		h.eo = *r.Eo
	}
	if r.Qex != nil {
		h.Qex = *r.Qex
	}
	if r.Gex != nil {
		h.Gex = *r.Gex
	}
	if r.Tex != nil {
		h.Tex = *r.Tex
	}
	if r.Eex != nil {
		h.eex = *r.Eex
	}
	if r.Wo != nil {
		h.Wo = *r.Wo
	}
	return h
}

/* -------------------------------------------- */

/*  冷凍機／ヒ－トポンプの圧縮機特性設定   */

func Refaint(Refa []*REFA, Wd *WDAT, Compnt []*COMPNT, ferr msgOut) {
	var Cmp *RFCMP
	var Teo, Tco, cGex, Qeo, Qco float64
	var Qes, Qcs, Ws, ke, kc, kw, E float64
	var i int

	for _, refa := range Refa {
		refa.Ta = &Wd.T

		if refa.Cat.awtyp != 'a' {
			fmt.Fprintf(ferr.stdout(), "Refcfi   awtyp=%c\n", refa.Cat.awtyp)
		}
		if refa.Cmp.Roomname != "" {
			refa.Room = roomptr(refa.Cmp.Roomname, Compnt)
			fmt.Fprintf(ferr.stdout(), "RefaRoom=%s\n", refa.Cmp.Roomname)
		}

		for m := range refa.Cat.mode {
			if refa.Cat.mode[m] == COOLING_SW {
				cGex = Ca * refa.Cat.cool.Gex
				E = (1.0 - refa.Cat.cool.eo) / refa.Cat.cool.eo
				Qeo = refa.Cat.cool.Qo
				Qco = refa.Cat.cool.Qex
				Teo = Qeo*E/(Cw*refa.Cat.cool.Go) + refa.Cat.cool.Two
				Tco = Qco/(refa.Cat.cool.eex*cGex) + refa.Cat.cool.Tex
			} else if refa.Cat.mode[m] == HEATING_SW {
				cGex = Ca * refa.Cat.heat.Gex
				E = (1.0 - refa.Cat.heat.eo) / refa.Cat.heat.eo
				Qeo = refa.Cat.heat.Qex
				Qco = refa.Cat.heat.Qo
				Tco = Qco*E/(Cw*refa.Cat.heat.Go) + refa.Cat.heat.Two
				Teo = Qeo/(refa.Cat.heat.eex*cGex) + refa.Cat.heat.Tex
			}

			Cmp = refa.Cat.rfc
			if Cmp == nil {
				// 圧縮機特性(reflist.efl)が解決できない(C版は NULL を参照して落ちる)
				inputErrorExit(ferr, "<Refaint>", fmt.Sprintf("Name=%s", refa.Cmp.Name), 1)
			}
			Qes = Cmp.e[0] + Cmp.e[1]*Teo + Cmp.e[2]*Tco + Cmp.e[3]*Teo*Tco
			Qcs = Cmp.d[0] + Cmp.d[1]*Teo + Cmp.d[2]*Tco + Cmp.d[3]*Teo*Tco
			Ws = Cmp.w[0] + Cmp.w[1]*Teo + Cmp.w[2]*Tco + Cmp.w[3]*Teo*Tco
			ke = Qeo / Qes
			kc = Qco / Qcs
			if refa.Cat.mode[m] == COOLING_SW {
				kw = refa.Cat.cool.Wo / Ws
			} else if refa.Cat.mode[m] == HEATING_SW {
				kw = refa.Cat.heat.Wo / Ws
			}

			if refa.Cat.mode[m] == COOLING_SW {
				for i = 0; i < 4; i++ {
					refa.c_e[i] = ke * Cmp.e[i]
					refa.c_d[i] = kc * Cmp.d[i]
					refa.c_w[i] = kw * Cmp.w[i]
				}
			} else if refa.Cat.mode[m] == HEATING_SW {
				for i = 0; i < 4; i++ {
					refa.h_e[i] = ke * Cmp.e[i]
					refa.h_d[i] = kc * Cmp.d[i]
					refa.h_w[i] = kw * Cmp.w[i]
				}
			}
		}
		if len(refa.Cat.mode) == 1 {
			refa.Chmode = refa.Cat.mode[0]
		}
	}
}

/* -------------------------------------------- */

/*  冷凍機／ヒ－トポンプのシステム方程式の係数  */

//	+------+
//
// [IN 1] ---> | REFA | --> [OUT 1]
//
//	+------+
func Refacfv(Refa []*REFA, ferr msgOut) {
	for _, refa := range Refa {
		if refa.Cmp.Control != OFF_SW {
			Eo1 := refa.Cmp.Elouts[0]

			cG := spcheatWarn(ferr, Eo1.Fluid) * Eo1.G
			refa.cG = cG
			Eo1.Coeffo = cG

			if Eo1.Control != OFF_SW {
				if Eo1.Sysld {
					Eo1.Co = 0.0
					Eo1.Coeffin[0] = -cG
				} else {
					var err int
					refacoeff(refa, &err)
					if err == 0 {
						Eo1.Co = refa.Do
						Eo1.Coeffin[0] = refa.D1 - cG
					} else {
						s := fmt.Sprintf("xxxxx refacoeff xxx stop xx  %s chmode=%c  monitor=%s",
							refa.Name, refa.Chmode, refa.Cmp.Elouts[0].Emonitr.Cmp.Name)
						Eprint(ferr, "<Refacfv>", s)
						Preexit(ferr.stdout())
						eeslismExit(EXIT_REFA)
					}
				}
			}
		}
	}
}

/* ------------------------------------------------------------- */

/*    冷凍機／ヒ－トポンプの能力特性一次式の係数  */

func refacoeff(Refa *REFA, err *int) {
	var E, EGex, Px float64
	*err = 0

	if Refa.Chmode == COOLING_SW {
		if Refa.Cat.cool != nil {
			EGex = Refa.Cat.cool.eex * Ca * Refa.Cat.cool.Gex
			Compca(&Refa.c_e, &Refa.c_d, EGex, Refa.Cat.rfc.Teo, *Refa.Ta, &Refa.Ho, &Refa.He)
			E = Refa.cG * Refa.Cat.cool.eo
		} else {
			*err = 1
		}
	} else if Refa.Chmode == HEATING_SW {
		if Refa.Cat.heat != nil {
			EGex = Refa.Cat.heat.eex * Ca * Refa.Cat.heat.Gex
			Compha(&Refa.h_e, &Refa.h_d, EGex, Refa.Cat.rfc.Tco, *Refa.Ta, &Refa.Ho, &Refa.He)
			E = Refa.cG * Refa.Cat.heat.eo
		} else {
			*err = 1
		}
	}

	if *err == 0 {
		Px = E / (E + Refa.He)
		Refa.Do = Refa.Ho * Px
		Refa.D1 = Refa.He * Px
	} else {
		Refa.Do = 0.0
		Refa.D1 = 0.0
	}
}

/* ------------------------------------------------------------- */

// 冷却熱量/加熱量、エネルギーの計算
func Refaene(Refa []*REFA, LDreset *int, ferr msgOut) {
	var err, reset int
	var Emax float64
	var Eo *ELOUT

	for i, refa := range Refa {
		refa.Tin = refa.Cmp.Elins[0].Sysvin
		Eo = refa.Cmp.Elouts[0]
		refa.E = 0.0

		if Eo.Control != OFF_SW {
			refa.Ph = refa.Cat.Ph
			refa.Q = refa.cG * (Eo.Sysv - refa.Tin)

			if !Eo.Sysld {
				refa.Qmax = refa.Q

				if len(refa.Cat.mode) > 0 {
					refa.E = Refpow(refa, refa.Q) / refa.Cat.rfc.Meff
				}

			} else {
				reset = chswreset(refa.Q, refa.Chmode, Eo)

				if reset != 0 {
					(*LDreset)++
					refa.Cmp.Control = OFF_SW
				} else {
					if len(refa.Cat.mode) > 0 {
						refacoeff(refa, &err)

						if err == 0 {
							refa.Qmax = refa.Do - refa.D1*refa.Tin
							Emax = Refpow(refa, refa.Qmax) / refa.Cat.rfc.Meff
							refa.E = (refa.Q / refa.Qmax) * Emax

							if refa.Cat.unlimcap == 'n' {
								reset = maxcapreset(refa.Q, refa.Qmax, refa.Chmode, Eo)
							}
							if reset != 0 {
								Refacfv(Refa[i:i+1], ferr)
								(*LDreset)++
							}
						}
					} else {
						refa.Qmax = refa.Q
					}

				}
			}
		} else {
			refa.Q = 0.0
			refa.Ph = 0.0
		}
	}
}

func Refaene2(Refa []*REFA) {
	for _, refa := range Refa {
		if refa.Room != nil {
			refa.Room.Qeqp += (refa.Q * refa.Cmp.Eqpeff)
		}
	}
}

/* ------------------------------------------------------------- */

/* 負荷計算指定時の設定値のポインター */

func refaldptr(load *ControlSWType, key []string, Refa *REFA) (VPTR, error) {
	var err error
	var vptr VPTR

	if key[1] == "Tout" {
		vptr.V = &Refa.Toset
		vptr.Type = VAL_CTYPE
		vptr.Assignable = true
		Refa.Load = load
	} else {
		err = errors.New("Tout expected")
	}
	return vptr, err
}

/* ------------------------------------------------------------- */

/* 冷暖運転切換のポインター */

func refaswptr(key []string, Refa *REFA) (VPTR, error) {
	if key[1] == "chmode" {
		return VPTR{
			S:          &Refa.Chmode,
			Type:       SW_CTYPE,
			Assignable: true,
		}, nil
	}

	return VPTR{}, errors.New("refaswptr error")
}

/* --------------------------- */

/* 負荷計算指定時のスケジュール設定 */

func refaldschd(Refa *REFA) {
	Eo := Refa.Cmp.Elouts[0]

	if Refa.Load != nil {
		if Eo.Control != OFF_SW {
			if Refa.Toset > TEMPLIMIT {
				Eo.Control = LOAD_SW
				Eo.Sysv = Refa.Toset
			} else {
				Eo.Control = OFF_SW
			}
		}
	}
}

/* --------------------------- */

func refaprint(fo io.Writer, id int, Refa []*REFA) {
	switch id {
	case 0:
		if len(Refa) > 0 {
			cfprintf(fo, "%s %d\n", REFACOMP_TYPE, len(Refa))
		}
		for _, refa := range Refa {
			cfprintf(fo, " %s 1 7\n", refa.Name)
		}
	case 1:
		for _, refa := range Refa {
			cfprintf(fo, "%s_c c c %s_G m f %s_Ti t f %s_To t f ",
				refa.Name, refa.Name, refa.Name, refa.Name)
			cfprintf(fo, "%s_Q q f  %s_E e f %s_P e f\n",
				refa.Name, refa.Name, refa.Name)
		}
	default:
		for _, refa := range Refa {
			cfprintf(fo, "%c %6.4g %4.1f %4.1f %3.0f %3.0f %2.0f\n",
				refa.Cmp.Elouts[0].Control, refa.Cmp.Elouts[0].G, refa.Tin,
				refa.Cmp.Elouts[0].Sysv, refa.Q, refa.E, refa.Ph)
		}
	}
}

/* --------------------------- */

/* 日積算値に関する処理 */

// dyint は REFA の日集計をリセットする（月・時刻別集計 mtEdy/mtPhdy は対象外）。
func (s *refaSum) dyint() {
	s.Tidy.dyint()
	s.Qdy.dyint()
	s.Edy.dyint()
	s.Phdy.dyint()
}

// monint は REFA の月集計をリセットする（月・時刻別集計 mtEdy/mtPhdy は対象外）。
func (s *refaSum) monint() {
	s.Tidy.monint()
	s.Qdy.monint()
	s.Edy.monint()
	s.Phdy.monint()
}

func refadyint(Refa []*REFA) {
	for _, refa := range Refa {
		refa.dyint()
	}
}

func refamonint(Refa []*REFA) {
	for _, refa := range Refa {
		refa.monint()
	}
}

func refaday(Simc *SIMCONTL, Mon int, Day int, ttmm int, Refa []*REFA, Nday int, SimDayend int) {
	for _, refa := range Refa {

		// 日集計・月集計
		refa.Tidy.sum(Mon, Day, ttmm, refa.Cmp.Control, refa.Tin, Nday, SimDayend)
		refa.Qdy.sum(Simc, Mon, Day, ttmm, refa.Cmp.Control, refa.Q, Nday, SimDayend)
		refa.Edy.sum(Simc, Mon, Day, ttmm, refa.Cmp.Control, refa.E, Nday, SimDayend)
		refa.Phdy.sum(Simc, Mon, Day, ttmm, refa.Cmp.Control, refa.Ph, Nday, SimDayend)

		// 月・時刻のクロス集計
		refa.mtEdy.sum(Mon, Day, ttmm, refa.Cmp.Control, refa.E)
		refa.mtPhdy.sum(Mon, Day, ttmm, refa.Cmp.Control, refa.E)
	}
}

func refadyprt(fo io.Writer, id int, Refa []*REFA) {
	refadmprt(fo, id, Refa, dmDay)
}

func refamonprt(fo io.Writer, id int, Refa []*REFA) {
	refadmprt(fo, id, Refa, dmMon)
}

// refadmprt は refadyprt（k=dmDay）と refamonprt（k=dmMon）の共通本体。
func refadmprt(fo io.Writer, id int, Refa []*REFA, k dmKind) {
	switch id {
	case 0:
		if len(Refa) > 0 {
			cfprintf(fo, "%s %d\n", REFACOMP_TYPE, len(Refa))
		}
		for _, refa := range Refa {
			cfprintf(fo, " %s 1 22\n", refa.Name)
		}
	case 1:
		for _, refa := range Refa {
			cfprintf(fo, "%s_Ht H d %s_T T f ", refa.Name, refa.Name)
			cfprintf(fo, "%s_ttn h d %s_Tn t f %s_ttm h d %s_Tm t f\n",
				refa.Name, refa.Name, refa.Name, refa.Name)
			cfprintf(fo, "%s_Hh H d %s_Qh Q f %s_Hc H d %s_Qc Q f\n",
				refa.Name, refa.Name, refa.Name, refa.Name)
			cfprintf(fo, "%s_th h d %s_qh q f %s_tc h d %s_qc q f\n",
				refa.Name, refa.Name, refa.Name, refa.Name)
			cfprintf(fo, "%s_He H d %s_E E f %s_te h d %s_Em e f\n",
				refa.Name, refa.Name, refa.Name, refa.Name)
			cfprintf(fo, "%s_Hp H d %s_P E f %s_tp h d %s_Pm e f\n\n",
				refa.Name, refa.Name, refa.Name, refa.Name)
		}
	default:
		for _, refa := range Refa {
			cfprintf(fo, "%1d %3.1f %1d %3.1f %1d %3.1f ",
				refa.Tidy.at(k).Hrs, refa.Tidy.at(k).M,
				refa.Tidy.at(k).Mntime, refa.Tidy.at(k).Mn,
				refa.Tidy.at(k).Mxtime, refa.Tidy.at(k).Mx)

			cfprintf(fo, "%1d %3.1f ", refa.Qdy.at(k).Hhr, refa.Qdy.at(k).H)
			cfprintf(fo, "%1d %3.1f ", refa.Qdy.at(k).Chr, refa.Qdy.at(k).C)
			cfprintf(fo, "%1d %2.0f ", refa.Qdy.at(k).Hmxtime, refa.Qdy.at(k).Hmx)
			cfprintf(fo, "%1d %2.0f ", refa.Qdy.at(k).Cmxtime, refa.Qdy.at(k).Cmx)

			cfprintf(fo, "%1d %3.1f ", refa.Edy.at(k).Hrs, refa.Edy.at(k).D)
			cfprintf(fo, "%1d %2.0f ", refa.Edy.at(k).Mxtime, refa.Edy.at(k).Mx)

			cfprintf(fo, "%1d %3.1f ", refa.Phdy.at(k).Hrs, refa.Phdy.at(k).D)
			cfprintf(fo, "%1d %2.0f\n", refa.Phdy.at(k).Mxtime, refa.Phdy.at(k).Mx)
		}
	}
}

func refamtprt(Simc *SIMCONTL, fo io.Writer, id int, Refa []*REFA, Mo int, tt int) {
	switch id {
	case 0:
		if len(Refa) > 0 {
			cfprintf(fo, "%s %d\n", REFACOMP_TYPE, len(Refa))
		}
		for _, refa := range Refa {
			cfprintf(fo, " %s 1 2\n", refa.Name)
		}
	case 1:
		for _, refa := range Refa {
			cfprintf(fo, "%s_E E f %s_Ph E f \n", refa.Name, refa.Name)
		}
	default:
		for _, refa := range Refa {
			cfprintf(fo, " %.2f %.2f\n", refa.mtEdy[Mo-1][tt-1].D*Simc.CffKWh, refa.mtPhdy[Mo-1][tt-1].D*Simc.CffKWh)
		}
	}
}
