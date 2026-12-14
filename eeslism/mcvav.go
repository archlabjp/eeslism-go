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

/*  mcvav.c  */

/*  VAVコントローラ */

package eeslism

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

/* ------------------------------------------ */

/* 機器仕様入力　　　　　　*/

/*---- Satoh Debug VAV  2000/10/30 ----*/

// VAVdata は `VAV` / `VWV` カタログのトークン1つを解釈して DTO(VavCatDef)に入れる。
//
// 字句解釈だけを行い、既定値・番兵値(FNAN)の適用は buildEqcat が行う。
func VAVdata(cattype EqpType, s string, d *VavCatDef) int {
	var dt float64
	var id int

	switch cattype {
	case VAV_TYPE:
		d.Kind = string(VAV_TYPE)
	case VWV_TYPE:
		d.Kind = string(VWV_TYPE)
	}

	// C言語版: (st=strchr(s,'=')) == 0 でNULLチェック
	stIdx := strings.Index(s, "=")
	if stIdx == -1 {
		// "="がない場合はカタログ名
		kind := d.Kind
		*d = VavCatDef{Name: s, Kind: kind}
	} else {
		// "key=value"形式をパース
		key := s[:stIdx]
		value := s[stIdx+1:]
		var err error
		dt, err = strconv.ParseFloat(value, 64)
		if err != nil {
			// C版は atof で黙って 0 にする。Go 版は入力エラー
			return catBadValue
		}

		switch key {
		case "Gmax":
			d.Gmax = &dt
		case "Gmin":
			d.Gmin = &dt
		case "dTset":
			d.DTset = &dt
		default:
			id = 1
		}
	}

	return id
}

// buildVavCat は `VAV` / `VWV` の DTO から内部モデル VAVCA を組み立てる。
func buildVavCat(d *VavCatDef) *VAVCA {
	c := new(VAVCA)
	c.Name = ""
	c.dTset = FNAN // C 版 Eqcadata がカタログ確保直後に入れる既定値
	switch EqpType(d.Kind) {
	case VAV_TYPE:
		c.Type = VAV_PDT
	case VWV_TYPE:
		c.Type = VWV_PDT
	}
	if d.Name != "" {
		// C 版はカタログ名トークンを読んだ時点で既定値を入れる
		c.Name = d.Name
		c.Gmax = FNAN
		c.Gmin = FNAN
		c.dTset = FNAN
	}
	if d.Gmax != nil {
		c.Gmax = *d.Gmax
	}
	if d.Gmin != nil {
		c.Gmin = *d.Gmin
	}
	if d.DTset != nil {
		c.dTset = *d.DTset
	}
	return c
}

func VWVint(VAVs []*VAV, Compn []*COMPNT, ferr msgOut) {
	for _, vav := range VAVs {
		vav.Hcc = nil
		vav.Hcld = nil
		vav.Mon = '-'

		if vav.Cat == nil {
			continue
		}

		// 最大・最小風量(VWV は流量)。C版は VAVcfv で毎時刻表示して -999 のまま計算を続ける。
		// Go 版は初期化で入力エラーにする
		kind := string(VAV_TYPE)
		if vav.Cat.Type == VWV_PDT {
			kind = string(VWV_TYPE)
		}
		if vav.Cat.Gmax < 0.0 {
			catParamError(ferr, "<VWVint>", kind, vav.Cat.Name, "Gmax", vav.Cat.Gmax, "最大風量(VWV は最大流量) [kg/s]。0 以上の値")
		}
		if vav.Cat.Gmin < 0.0 {
			catParamError(ferr, "<VWVint>", kind, vav.Cat.Name, "Gmin", vav.Cat.Gmin, "最小風量(VWV は最小流量) [kg/s]。0 以上の値")
		}

		if vav.Cat.Type == VWV_PDT {
			if vav.Cmp.Hccname != "" {
				if h := hccptr('c', vav.Cmp.Hccname, Compn, &vav.Mon); h != nil {
					vav.Hcc = h.(*HCC)
				}
			} else if vav.Cmp.Rdpnlname != "" {
				vav.Rdpnl = rdpnlptr(vav.Cmp.Rdpnlname, Compn)
				if vav.Rdpnl != nil {
					vav.Mon = 'f'
				}
			}

			if vav.Mon == '-' && vav.Cmp.Hccname != "" {
				if h := hccptr('h', vav.Cmp.Hccname, Compn, &vav.Mon); h != nil {
					vav.Hcld = h.(*HCLOAD)
				}
			}

			if vav.Mon == '-' {
				s := fmt.Sprintf("VWV(%s)=%s", vav.Name, get_string_or_null(vav.Cmp.Hccname))
				fmt.Fprintf(ferr.stdout(), "xxxxxxxxx %s xxxxxxxxxxx\n", s)
			}

			if (vav.Mon == 'h' || vav.Mon == 'f') && vav.Cat.dTset <= 0.0 {
				// 仮想空調機・放射パネルにつないだ VWV は設定温度差で流量を決める(G = Q / (c dTset))。
				// C版は VAVene で毎時刻表示して(放射パネルは表示せず)そのまま割り算する。Go 版は入力エラー
				catParamError(ferr, "<VWVint>", string(VWV_TYPE), vav.Cat.Name, "dTset", vav.Cat.dTset,
					"仮想空調機(-hcc に HCLD・HCLDW・RMAC 等)・放射パネル(-pfloor)につなぐ VWV の設定温度差 [℃]。正の値")
			}
		}
	}
}

/*  特性式の係数  */
/*---- Satoh Debug VAV  2000/11/8 ----*/
/*********************/

//	+-----+ ---> [OUT 1] 空気 or 温水温度
//
// /  | VAV |
//
//	+-----+ ---> [OUT 2] 湿度 (VAV_PDTのみ)
func VAVcfv(vav []*VAV, ferr msgOut) {
	for _, v := range vav {
		Eo1 := v.Cmp.Elouts[0]

		if v.Cmp.Control != OFF_SW && Eo1.Control != OFF_SW {
			// Gmax・Gmin の未入力は VWVint で入力エラーにしている(C版はここで毎時刻表示する)

			if v.Count == 0 {
				v.G = Eo1.G
				v.CG = spcheatWarn(ferr, Eo1.Fluid) * v.G

				Eo1.Coeffo = v.CG
				Eo1.Co = 0.0
				Eo1.Coeffin[0] = -v.CG
			} else {
				Eo1.Coeffo = 1.0
				Eo1.Co = 0.0
				Eo1.Coeffin[0] = -1.0
			}

			if v.Cat.Type == VAV_PDT {
				Eo2 := v.Cmp.Elouts[1]
				Eo2.Coeffo = 1.0
				Eo2.Co = 0.0
				Eo2.Coeffin[0] = -1.0
			}
		}
	}
}

/************************:/
/* ------------------------------------------ */

/* VAVコントローラ再熱部分の計算 */
/*---- Satoh Debug VAV  2000/11/27 ----*/
/*******************/
func VAVene(Simc *SIMCONTL, vav []*VAV, VAVrest *int) {
	var rest int
	var elo *ELOUT
	var Tr, Go, dTset float64

	for _, v := range vav {
		rest = 0

		elo = v.Cmp.Elouts[0]
		v.Tin = elo.Elins[0].Sysvin

		if v.Cmp.Control != OFF_SW && elo.Control != OFF_SW {
			Go = v.G
			v.Tout = elo.Sysv

			if v.Cat.Type == VAV_PDT {
				if v.Cmp.Elouts[0].Emonitr == nil {
					// 制御対象(室)が解決できない(C版は NULL を参照して落ちる・ハングする)
					eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<VAVene>", fmt.Sprintf("Name=%s", v.Cmp.Name)))
				}
				Tr = v.Cmp.Elouts[0].Emonitr.Sysv

				v.Q = spcheatWarn(Simc.msg(), elo.Fluid) * Go * (v.Tout - Tr)

				if mathAbs(v.Tin-Tr) > 1.0e-3 {
					v.G = (v.Tout - Tr) / (v.Tin - Tr) * Go
				} else {
					v.G = v.Cat.Gmin
				}
			} else {
				if v.Mon == 'c' && v.Count < Simc.MaxIterate-1 {
					if v.Hcc == nil {
						fmt.Fprintf(Simc.stdout(), "VAVene: v.Hcc is nil for VWV %s (Mon=%c, Hccname=%s)\n",
							v.Name, v.Mon, v.Cmp.Hccname)
						continue
					}
					v.Qrld = -v.Hcc.Qt
				} else if v.Mon == 'f' && v.Count < Simc.MaxIterate-1 {
					if v.Rdpnl == nil {
						continue
					}
					v.Qrld = -v.Rdpnl.Q
				} else if v.Mon == 'h' {
					if v.Hcld == nil {
						continue
					}
					v.Qrld = v.Hcld.Qt
				}

				v.Q = v.Qrld

				dTset = v.Cat.dTset

				if v.Mon == 'h' && dTset <= 0.0 {
					fmt.Fprintf(Simc.stdout(), "<VAVene> VWV SetDifferencialTemp.=%.1f\n", v.Cat.dTset)
				}

				if v.Chmode == COOLING_SW {
					dTset = -dTset
				}

				switch v.Mon {
				case 'h', 'f':
					v.G = v.Q / (spcheatWarn(Simc.msg(), elo.Fluid) * dTset)
				case 'c':
					v.G = FNVWVG(v, Simc.msg())
				}
			}

			elo.Control = ON_SW
			elo.Sysld = false

			if v.Mon != 'h' && elo.Emonitr != nil {
				elo.Emonitr.Control = ON_SW
			}

			rest = chvavswreset(v.Q, v.Chmode, v)

			if rest == 1 || mathAbs(v.G-Go) > 1.0e-5 {
				(*VAVrest)++
			}
		} else {
			v.Q = 0.0
			v.G = v.Cat.Gmin

			if v.Count == 0 {
				(*VAVrest)++
			}
		}
	}
}

func (eqsys *EQSYS) VAVcountreset() {
	for _, v := range eqsys.Vav {
		v.Count = 0
	}
}

func (eqsys *EQSYS) VAVcountinc() {
	for _, v := range eqsys.Vav {
		v.Count++
	}
}

// VAVスイッチのポインターを作成します
func vavswptr(key []string, VAV *VAV) (VPTR, error) {
	switch key[1] {
	case "chmode":
		return VPTR{
			S:          &VAV.Chmode,
			Type:       SW_CTYPE,
			Assignable: true,
		}, nil
	case "control":
		return VPTR{
			S:          &VAV.Cmp.Elouts[0].Control,
			Type:       SW_CTYPE,
			Assignable: true,
		}, nil
	}
	return VPTR{}, errors.New("vavswptr error")
}

func chvavswreset(Qload float64, chmode ControlSWType, vav *VAV) int {
	// Q_EPSILON を使用して微小な負/正の値を無視（浮動小数点誤差対策）
	if (chmode == HEATING_SW && Qload < -Q_EPSILON) ||
		(chmode == COOLING_SW && Qload > Q_EPSILON) {
		vav.G = vav.Cat.Gmin
		return 1
	} else {
		if vav.G < vav.Cat.Gmin {
			vav.G = vav.Cat.Gmin
			return 1
		} else if vav.G > vav.Cat.Gmax {
			vav.G = vav.Cat.Gmax
			return 1
		} else {
			return 0
		}
	}
}

func vavprint(fo io.Writer, id int, VAVs []*VAV) {
	switch id {
	case 0:
		if len(VAVs) > 0 {
			cfprintf(fo, "%s %d\n", VAV_TYPE, len(VAVs))
		}
		for _, vav := range VAVs {
			cfprintf(fo, " %s 1 2\n", vav.Name)
		}
	case 1:
		for _, vav := range VAVs {
			cfprintf(fo, "%s_c c c %s_G m f\n", vav.Name, vav.Name)
		}
	default:
		for _, vav := range VAVs {
			cfprintf(fo, "%c %6.4g\n", vav.Cmp.Elouts[0].Control, vav.Cmp.Elouts[0].G)
		}
	}
}

/* VWVシステムの流量計算 */
func FNVWVG(VWV *VAV, ferr msgOut) float64 {
	var Wa, Wwd, Tain, Twin, Q, KA, et, F, emax, emin, Gwd float64
	var A, B float64
	var h *HCC
	var i int

	h = VWV.Hcc
	if h == nil {
		fmt.Fprintf(ferr.stdout(), "FNVWVG: VWV.Hcc is nil for %s\n", VWV.Name)
		return VWV.Cat.Gmin
	}
	if h.Cat == nil {
		fmt.Fprintf(ferr.stdout(), "FNVWVG: VWV.Hcc.Cat is nil for %s\n", VWV.Name)
		return VWV.Cat.Gmin
	}
	Wa = h.cGa
	Q = VWV.Q
	KA = h.Cat.KA
	Tain = h.Tain
	Twin = VWV.Tin
	A = VWV.Cat.Gmin
	B = VWV.Cat.Gmax
	Gwd = (A + B) / 2.0
	Wwd = Gwd * Cw

	et = -Q / (Wa * (Tain - Twin))
	emin = FNhccet(Wa, Cw*A, KA)
	emax = FNhccet(Wa, Cw*B, KA)

	if et > emax {
		return VWV.Cat.Gmax
	} else if et < emin {
		return VWV.Cat.Gmin
	}

	for i = 0; i < 30; i++ {
		Wwd = Gwd * Cw
		F = FNhccet(Wa, Wwd, KA) - et
		if mathAbs(F) < 1.0e-5 {
			return Gwd
		} else if F > 0.0 {
			B = Gwd
		} else if F < 0.0 {
			A = Gwd
		}

		Gwd = (A + B) / 2.0
	}

	fmt.Fprintln(ferr.stdout(), "xxxxxx FNVWVG  収束せず")
	fmt.Fprintln(ferr.stdout(), Gwd)

	return Gwd
}

func FNFd(Wa, Ww, KA float64) float64 {
	B := (1.0 - Wa/Ww) * KA / Wa
	exB := mathExp(-B)
	ex2B := mathExp(-2.0 * B)
	Ww2 := mathPow(Ww, 2.0)

	d := Ww * mathPow(Ww-Wa*exB, 2.0)
	n := (Ww2+Ww+KA)*ex2B - (Ww*(Ww2+Wa)-Wa*KA)*exB

	return n / d
}
