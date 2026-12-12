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

/*  mcqmeas.c  */

/*  QMEAS */

package eeslism

import (
	"fmt"
	"io"
	"os"
)

// 出入り口温湿度の割り当て

func Qmeaselm(Qmeas []*QMEAS) {
	for _, qmeas := range Qmeas {
		PlistTh := qmeas.PlistTh
		N := qmeas.Nelmh
		Pelm := PlistTh.Pelm[N]
		if N > 0 && (Pelm.Cmp.Eqptype != DIVERG_TYPE) && (Pelm.Cmp.Eqptype != DIVGAIR_TYPE) {
			Pelm = PlistTh.Pelm[N-1]
			qmeas.Th = &Pelm.Out.Sysv

			if PlistTh.Plistx != nil {
				qmeas.Plistxh = PlistTh.Plistx
				Plist := qmeas.Plistxh
				Pelm = Plist.Pelm[N-1]
				qmeas.Xh = &Pelm.Out.Sysv
			}
		} else {
			Pelm = PlistTh.Pelm[1]
			var sysvin *float64

			if Pelm.Out != nil {
				sysvin = &Pelm.Out.Elins[0].Sysvin
			} else {
				sysvin = &Pelm.In.Sysvin
			}

			qmeas.Th = sysvin

			if PlistTh.Plistx != nil {
				qmeas.Plistxh = PlistTh.Plistx
				Pelm = qmeas.Plistxh.Pelm[1]

				if Pelm.Out != nil {
					qmeas.Xh = &Pelm.Out.Elins[0].Sysvin
				} else {
					qmeas.Xh = &Pelm.In.Sysvin
				}
			}
		}

		PlistTc := qmeas.PlistTc
		N = qmeas.Nelmc
		Pelm = PlistTc.Pelm[N]
		if N > 0 && (Pelm.Cmp.Eqptype != DIVERG_TYPE) && (Pelm.Cmp.Eqptype != DIVGAIR_TYPE) {
			Pelm = PlistTc.Pelm[N-1]
			qmeas.Tc = &Pelm.Out.Sysv

			if PlistTc.Plistx != nil {
				qmeas.Plistxc = PlistTc.Plistx
				Plist := qmeas.Plistxc
				Pelm = Plist.Pelm[N-1]
				qmeas.Xc = &Pelm.Out.Sysv
			}
		} else {
			Pelm = PlistTc.Pelm[1]
			var sysvin *float64

			if Pelm.Out != nil {
				sysvin = &Pelm.Out.Elins[0].Sysvin
			} else {
				sysvin = &Pelm.In.Sysvin
			}

			qmeas.Tc = sysvin

			if PlistTc.Plistx != nil {
				qmeas.Plistxc = PlistTc.Plistx
				Pelm = qmeas.Plistxc.Pelm[1]

				if Pelm.Out != nil {
					qmeas.Xc = &Pelm.Out.Elins[0].Sysvin
				} else {
					qmeas.Xc = &Pelm.In.Sysvin
				}
			}
		}
	}
}

func Qmeasene(Qmeas []*QMEAS, ferr *os.File) {
	for _, qmeas := range Qmeas {
		PG := qmeas.PlistG
		Ph := qmeas.PlistTh
		Pc := qmeas.PlistTc

		if PG.Control != OFF_SW && Ph.Control != OFF_SW && Pc.Control != OFF_SW {
			qmeas.Qs = spcheatWarn(ferr, PG.Mpath.Fluid) * *qmeas.G * (*qmeas.Th - *qmeas.Tc)

			if qmeas.Plistxc != nil {
				qmeas.Ql = Ro * *qmeas.G * (*qmeas.Xh - *qmeas.Xc)
			} else {
				qmeas.Ql = 0.0
			}

			qmeas.Qt = qmeas.Qs + qmeas.Ql
		} else {
			qmeas.Qs = 0.0
			qmeas.Ql = 0.0
			qmeas.Qt = 0.0
		}
	}
}

func Qmeasprint(fo io.Writer, id int, Qmeas []*QMEAS) {
	switch id {
	case 0:
		if len(Qmeas) > 0 {
			fmt.Fprintf(fo, "%s %d\n", QMEAS_TYPE, len(Qmeas))
		}
		for _, qmeas := range Qmeas {
			if qmeas.Plistxc != nil && qmeas.Plistxh != nil {
				fmt.Fprintf(fo, " %s 1 9\n", qmeas.Name)
			} else {
				fmt.Fprintf(fo, " %s 1 5\n", qmeas.Name)
			}
		}
	case 1:
		for _, qmeas := range Qmeas {
			if qmeas.Plistxc != nil && qmeas.Plistxh != nil {
				fmt.Fprintf(fo, "%s_ce c c %s_G m f %s_Th t f %s_Tc t f %s_xh t f %s_xc t f\n",
					qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
				fmt.Fprintf(fo, "%s_Qs q f %s_Ql q f %s_Qt q f\n",
					qmeas.Name, qmeas.Name, qmeas.Name)
			} else {
				fmt.Fprintf(fo, "%s_ce c c %s_G m f %s_Th t f %s_Tc t f\n",
					qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
				fmt.Fprintf(fo, "%s_Qt q f\n", qmeas.Name)
			}
		}
	default:
		for _, qmeas := range Qmeas {
			el := qmeas.el
			if qmeas.Plistxc != nil && qmeas.Plistxh != nil {
				fmt.Fprintf(fo, "%c %6.4g %4.1f %4.1f %.3f %.3f ",
					el.Control, *qmeas.G, *qmeas.Th, *qmeas.Tc, *qmeas.Xh, *qmeas.Xc)
				fmt.Fprintf(fo, "%.0f %.0f %.0f\n",
					qmeas.Qs, qmeas.Ql, qmeas.Qt)
			} else {
				fmt.Fprintf(fo, "%c %6.4g %4.1f %4.1f ",
					el.Control, *qmeas.G, *qmeas.Th, *qmeas.Tc)
				fmt.Fprintf(fo, "%.0f\n", qmeas.Qt)
			}
		}
	}
}

// dyint は QMEAS の日集計をリセットする。
func (s *qmeasSum) dyint() {
	s.Tcdy.dyint()
	s.Thdy.dyint()
	s.xcdy.dyint()
	s.xhdy.dyint()

	s.Qdys.dyint()
	s.Qdyl.dyint()
	s.Qdyt.dyint()
}

// monint は QMEAS の月集計をリセットする。
func (s *qmeasSum) monint() {
	s.Tcdy.monint()
	s.Thdy.monint()
	s.xcdy.monint()
	s.xhdy.monint()

	s.Qdys.monint()
	s.Qdyl.monint()
	s.Qdyt.monint()
}

func Qmeasdyint(Qmeas []*QMEAS) {
	for _, qmeas := range Qmeas {
		qmeas.dyint()
	}
}

func Qmeasmonint(Qmeas []*QMEAS) {
	for _, qmeas := range Qmeas {
		qmeas.monint()
	}
}

func Qmeasday(Simc *SIMCONTL, Mon, Day, ttmm int, Qmeas []*QMEAS, Nday, SimDayend int) {
	for _, qmeas := range Qmeas {
		// 日次・月次集計
		qmeas.Thdy.sum(Mon, Day, ttmm, qmeas.PlistG.Control, *qmeas.Th, Nday, SimDayend) // 温度
		qmeas.Tcdy.sum(Mon, Day, ttmm, qmeas.PlistG.Control, *qmeas.Tc, Nday, SimDayend) // 温度

		if qmeas.Xh != nil {
			qmeas.xhdy.sum(Mon, Day, ttmm, qmeas.PlistG.Control, *qmeas.Xh, Nday, SimDayend) // 出口湿度
		}

		if qmeas.Xc != nil {
			qmeas.xcdy.sum(Mon, Day, ttmm, qmeas.PlistG.Control, *qmeas.Xc, Nday, SimDayend) // 入口湿度
		}

		qmeas.Qdys.sum(Simc, Mon, Day, ttmm, qmeas.PlistG.Control, qmeas.Qs, Nday, SimDayend) // 流量
		qmeas.Qdyl.sum(Simc, Mon, Day, ttmm, qmeas.PlistG.Control, qmeas.Ql, Nday, SimDayend) // 湿度流量
		qmeas.Qdyt.sum(Simc, Mon, Day, ttmm, qmeas.PlistG.Control, qmeas.Qt, Nday, SimDayend) // 総熱量
	}
}

func Qmeasdyprt(fo io.Writer, id int, Qmeas []*QMEAS) {
	Qmeasdmprt(fo, id, Qmeas, dmDay)
}

func Qmeasmonprt(fo io.Writer, id int, Qmeas []*QMEAS) {
	Qmeasdmprt(fo, id, Qmeas, dmMon)
}

// Qmeasdmprt は Qmeasdyprt（k=dmDay）と Qmeasmonprt（k=dmMon）の共通本体。
func Qmeasdmprt(fo io.Writer, id int, Qmeas []*QMEAS, k dmKind) {
	switch id {
	case 0:
		if len(Qmeas) > 0 {
			fmt.Fprintf(fo, "%s %d\n", QMEAS_TYPE, len(Qmeas))
		}
		for _, qmeas := range Qmeas {
			if qmeas.Plistxc != nil && qmeas.Plistxh != nil {
				fmt.Fprintf(fo, " %s 1 24\n", qmeas.Name)
			} else {
				fmt.Fprintf(fo, " %s 1 8\n", qmeas.Name)
			}
		}
	case 1:
		for _, qmeas := range Qmeas {
			if qmeas.Plistxc != nil && qmeas.Plistxh != nil {
				fmt.Fprintf(fo, "%s_Hhs H d %s_Qsh Q f %s_Hcs H d %s_Qsc Q f\n",
					qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
				fmt.Fprintf(fo, "%s_ths h d %s_qsh q f %s_tcs h d %s_qsc q f\n",
					qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
				fmt.Fprintf(fo, "%s_Hhl H d %s_Qlh Q f %s_Hcl H d %s_Qlc Q f\n",
					qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
				fmt.Fprintf(fo, "%s_thl h d %s_qlh q f %s_tcl h d %s_qlc q f\n",
					qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
			}
			fmt.Fprintf(fo, "%s_Hht H d %s_Qth Q f %s_Hct H d %s_Qtc Q f\n",
				qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
			fmt.Fprintf(fo, "%s_tht h d %s_qth q f %s_tct h d %s_qtc q f\n\n",
				qmeas.Name, qmeas.Name, qmeas.Name, qmeas.Name)
		}
	default:
		for _, qmeas := range Qmeas {
			if qmeas.Plistxc != nil && qmeas.Plistxh != nil {
				fmt.Fprintf(fo, "%1d %3.1f ", qmeas.Qdys.at(k).Hhr, qmeas.Qdys.at(k).H)
				fmt.Fprintf(fo, "%1d %3.1f ", qmeas.Qdys.at(k).Chr, qmeas.Qdys.at(k).C)
				fmt.Fprintf(fo, "%1d %2.0f ", qmeas.Qdys.at(k).Hmxtime, qmeas.Qdys.at(k).Hmx)
				fmt.Fprintf(fo, "%1d %2.0f\n", qmeas.Qdys.at(k).Cmxtime, qmeas.Qdys.at(k).Cmx)

				fmt.Fprintf(fo, "%1d %3.1f ", qmeas.Qdyl.at(k).Hhr, qmeas.Qdyl.at(k).H)
				fmt.Fprintf(fo, "%1d %3.1f ", qmeas.Qdyl.at(k).Chr, qmeas.Qdyl.at(k).C)
				fmt.Fprintf(fo, "%1d %2.0f ", qmeas.Qdyl.at(k).Hmxtime, qmeas.Qdyl.at(k).Hmx)
				fmt.Fprintf(fo, "%1d %2.0f\n", qmeas.Qdyl.at(k).Cmxtime, qmeas.Qdyl.at(k).Cmx)
			}

			fmt.Fprintf(fo, "%1d %3.1f ", qmeas.Qdyt.at(k).Hhr, qmeas.Qdyt.at(k).H)
			fmt.Fprintf(fo, "%1d %3.1f ", qmeas.Qdyt.at(k).Chr, qmeas.Qdyt.at(k).C)
			fmt.Fprintf(fo, "%1d %2.0f ", qmeas.Qdyt.at(k).Hmxtime, qmeas.Qdyt.at(k).Hmx)
			fmt.Fprintf(fo, "%1d %2.0f\n", qmeas.Qdyt.at(k).Cmxtime, qmeas.Qdyt.at(k).Cmx)
		}
	}
}
