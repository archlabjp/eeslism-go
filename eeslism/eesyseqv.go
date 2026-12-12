package eeslism

import (
	"fmt"
)

// システム方程式の作成およびシステム変数の計算
func Syseqv(Simc *SIMCONTL, _Elout []*ELOUT, Syseq *SYSEQ) {
	var eleq, elosv []*ELOUT
	var sysmcf, syscv, Y []float64
	var i, m, n, Nsv int
	var mrk []rune

	eleq = nil
	elosv = nil
	sysmcf = nil
	syscv = nil
	Y = nil

	Nelout := len(_Elout)

	if Nelout > 0 {
		eleq = make([]*ELOUT, Nelout)

		for i = 0; i < Nelout; i++ {
			eleq[i] = nil
		}
	}

	if Nelout > 0 {
		elosv = make([]*ELOUT, Nelout)

		for i = 0; i < Nelout; i++ {
			elosv[i] = nil
		}
	}

	mrk = make([]rune, Nelout)

	for i, Elout := range _Elout {

		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "xxx syseqv  Eo name=%s control=%c sysld=%c i=%d MAX=%d\n",
				Elout.Cmp.Name, Elout.Control, ynChar(Elout.Sysld), i, Nelout)
		}

		if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
			cfprintf(Simc.Ferr, "xxx syseqv  Eo name=%s control=%c sysld=%c i=%d MAX=%d\n",
				Elout.Cmp.Name, Elout.Control, ynChar(Elout.Sysld), i, Nelout)
		}

		if Elout.Control != LOAD_SW &&
			Elout.Control != FLWIN_SW &&
			Elout.Control != BATCH_SW {
			Elout.Sv = -1
			Elout.Sysv = 0.0
		}

		if Elout.Control == ON_SW {
			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "ON_SW = [i=%d m=%d n=%d] %s  G=%f\n", i, m, n, Elout.Cmp.Name, Elout.G)
			}

			eleq[m] = Elout
			elosv[n] = Elout
			mrk[n] = SYSV_EQV
			Elout.Sv = n
			Elout.Sld = -1
			n++

			if Elout.Sysld {
				elosv[n] = Elout
				mrk[n] = LOAD_EQV
				Elout.Sld = n
				n++
			}
			m++
		} else if Elout.Control == LOAD_SW && !Elout.Sysld {
			eleq[m] = Elout
			Elout.Sv = -1
			Elout.Sld = -1
			m++
		}
	}
	Nsv = n

	sysmcf = make([]float64, Nsv*Nsv)
	syscv = make([]float64, Nsv)
	Y = make([]float64, Nsv)

	for i = 0; i < Nsv; i++ {
		elout := eleq[i]
		a := sysmcf[Nsv*i : Nsv*i+Nsv]
		b := syscv[i : i+1]

		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "xxx syseqv Elout=%d %s Ni=%d cfo=%f\n",
				i, elout.Cmp.Name, len(elout.Elins), elout.Coeffo)
		}

		if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
			cfprintf(Simc.Ferr, "xxx syseqv Elout=%d %s Ni=%d cfo=%f\n",
				i, elout.Cmp.Name, len(elout.Elins), elout.Coeffo)
		}

		c := a
		matinit(c, Nsv)

		b[0] = elout.Co

		if n = elout.Sv; n >= 0 {
			a[n] = elout.Coeffo
			if nn := elout.Sld; nn >= 0 {
				a[nn] = -1.0
			}
		} else {
			b[0] -= elout.Coeffo * elout.Sysv
		}

		for j := 0; j < len(elout.Elins); j++ {
			elin := elout.Elins[j]
			cfin := elout.Coeffin[j]
			elov := elin.Upv

			// DEBUG: RDPNLの全入力要素の状態を出力
			if DEBUG_RDPNL_COEFF && elout.Cmp != nil && elout.Cmp.Eqptype == RDPANEL_TYPE {
				elovName := "nil"
				elovCtrl := "-"
				if elov != nil {
					elovName = elov.Cmp.Name
					elovCtrl = string(elov.Control)
				}
				fmt.Fprintf(Simc.stdout(), "DEBUG Go RDPNL elin[%d]: elov=%s control=%s cfin=%.6f\n", j, elovName, elovCtrl, cfin)
			}

			if elov != nil {
				if Simc.Debug {
					fmt.Fprintf(Simc.stdout(), "xxx syseqv Elout=%d %s  in=%d elov=%s  control=%c sys=%f\n",
						i, elout.Cmp.Name, j,
						elov.Cmp.Name, elov.Control, elov.Sysv)
				}

				if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
					cfprintf(Simc.Ferr, "xxx syseqv Elout=%d %s  in=%d elov=%s  control=%c sys=%f\n",
						i, elout.Cmp.Name, j,
						elov.Cmp.Name, elov.Control, elov.Sysv)
				}

				switch elov.Control {
				case ON_SW:
					n = elin.Upv.Sv
					// DEBUG: RDPNLの係数加算を詳細出力
					if DEBUG_RDPNL_COEFF && elout.Cmp != nil && elout.Cmp.Eqptype == RDPANEL_TYPE {
						fmt.Fprintf(Simc.stdout(), "DEBUG Go Syseqv RDPNL input j=%d: n=%d cfin=%.10f elov=%s\n", j, n, cfin, elov.Cmp.Name)
					}
					a[n] += cfin
				case LOAD_SW, FLWIN_SW, BATCH_SW:
					if Simc.Debug {
						fmt.Fprintf(Simc.stdout(), "xxx syseqv elov=%s  control=%c sys=%f\n",
							elov.Cmp.Name, elov.Control, elov.Sysv)
					}

					if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
						cfprintf(Simc.Ferr, "xxx syseqv elov=%s  control=%c sys=%f\n",
							elov.Cmp.Name, elov.Control, elov.Sysv)
					}

					b[0] -= cfin * elov.Sysv
				}
			}
		}
		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "xx syseqv  i=%d  b=%f\n", i, b[0])
		}
	}

	/********* 連立方程式 ***********/

	if Simc.Debug {
		Seqprint(Simc.stdout(), "%.6g\t", Nsv, sysmcf, "%.6g", syscv)

		//for ( i = 0; i < Nsv; i++ )
		//	fmt.Printf ( "%g\n", sysmcf[i+Nsv*7] ) ;
	}

	// DEBUG: パネル行のマトリクス値を出力
	if DEBUG_RDPNL_COEFF && Nsv > 0 {
		for i := 0; i < m; i++ {
			if eleq[i] != nil && eleq[i].Cmp != nil {
				if eleq[i].Cmp.Eqptype == RDPANEL_TYPE {
					fmt.Fprintf(Simc.stdout(), "DEBUG Go Syseqv RDPNL row %d: ", i)
					for j := 0; j < Nsv && j < 5; j++ {
						fmt.Fprintf(Simc.stdout(), "a[%d]=%.10f ", j, sysmcf[Nsv*i+j])
					}
					fmt.Fprintf(Simc.stdout(), "b=%.10f\n", syscv[i])
				}
			}
		}
	}

	if Nsv > 0 {
		matinvExit(Simc.msg(), Matinv(sysmcf, Nsv, Nsv, "<Syseqv>"))
		Matmalv(sysmcf, syscv, Nsv, Nsv, Y)
	}

	for i = 0; i < Nsv; i++ {
		switch mrk[i] {
		case SYSV_EQV:
			elosv[i].Sysv = Y[i]
		case LOAD_EQV:
			elosv[i].Load = Y[i]
		}
		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "%d: %s = %f\n", i, elosv[i].Cmp.Name, Y[i])
		}
	}

	if Simc.Debug {
		for i = 0; i < Nsv; i++ {
			fmt.Fprintf(Simc.stdout(), "Y[%d]=%.5f  mrk=%c  Elo=%s\n",
				i, Y[i], mrk[i], elosv[i].Cmp.Name)
		}
		fmt.Fprintf(Simc.stdout(), "\n")
	}

	if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
		for i = 0; i < Nsv; i++ {
			cfprintf(Simc.Ferr, "Y[%d]=%6.3f  mrk=%c  Elo=%s\n",
				i, Y[i], mrk[i], elosv[i].Cmp.Name)
		}
		cfprintf(Simc.Ferr, "\n")
	}
}
