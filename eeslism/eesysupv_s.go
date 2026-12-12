package eeslism

import (
	"fmt"
)

// Upo, Upv の書き換え
// NOTE: おそらく、 Upoは経路要素における上流の要素を指す。
//       Upvは計算時に参照すべき上流要素を指す。多くの場合は Upo == Upv だと考えらえる。
func Sysupv(Simc *SIMCONTL, Mpath []*MPATH, Rmvls *RMVLS) {
	var Rdpnl *RDPNL
	var Nrdpnl int
	var up *ELOUT

	for m, mpath := range Mpath {
		/* 停止要素のシステム方程式からの除外 */

		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "\n\n<< Sysupv >> m=%d  MAX=%d\n", m, len(Mpath))
		}

		for i, plist := range mpath.Plist {

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "\n<<Sysupv>  i=%d  iMAX=%d\n", i, len(mpath.Plist))
				fmt.Fprintf(Simc.stdout(), "OFF_SW=%c  Plist->control=%c\n", OFF_SW, plist.Control)
			}
			if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
				cfprintf(Simc.Ferr, "\n<<Sysupv>  i=%d  iMAX=%d\n", i, len(mpath.Plist))
				cfprintf(Simc.Ferr, "OFF_SW=%c  Plist->control=%c\n", OFF_SW, plist.Control)
			}

			if plist.Control != OFF_SW {
				// 末端経路が停止してなければ:
				//

				// 末端経路が分岐・合流の場合は、最初の要素を無視する
				var pelmStartIdx int
				if plist.Type == DIVERG_LPTP || plist.Type == CONVRG_LPTP {
					pelmStartIdx = 1
				} else {
					pelmStartIdx = 0
				}

				// Testcode
				pelm := plist.Pelm[pelmStartIdx]
				if pelm.Out != nil && pelm.Out.Control != FLWIN_SW && pelm.In != nil {
					up = pelm.In.Upo
				}
				plist.Plmvb = nil

				// 末端経路内の要素のループ
				for j := pelmStartIdx; j < len(plist.Pelm); j++ {
					pelm = plist.Pelm[j]
					if Simc.Debug {
						fmt.Fprintf(Simc.stdout(), "\n<< sysupv >> pelm=%d %s  MAX=%d\n", j, pelm.Cmp.Name, len(plist.Pelm))
						if pelm.Out != nil {
							fmt.Fprintf(Simc.stdout(), "<< Sysupv >> Pelm->out->control=%c\n", pelm.Out.Control)
						}
					}
					if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
						cfprintf(Simc.Ferr, "\n<< sysupv >> pelm=%d %s  MAX=%d\n", j, pelm.Cmp.Name, len(plist.Pelm))
						if pelm.Out != nil {
							cfprintf(Simc.Ferr, "<< Sysupv >> Pelm->out->control=%c\n", pelm.Out.Control)
						}
					}
					if pelm.Out == nil {
						// pelm.In が nil でないことを確認してからアクセス
						if pelm.In != nil {
							pelm.In.Upv = up
							if plist.Plmvb == nil {
								// 末端経路内で出口がない要素のうち経路内で最上流のもの
								plist.Plmvb = pelm
							}
						}
					} else if pelm.Out.Control != OFF_SW {
						if Simc.Debug {
							fmt.Fprintf(Simc.stdout(), "<<<<<< Pelm->out->control=%c FLWIN_SW=%c\n", pelm.Out.Control, FLWIN_SW)
						}
						if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
							cfprintf(Simc.Ferr, "<<<<<< Pelm->out->control=%c FLWIN_SW=%c\n", pelm.Out.Control, FLWIN_SW)
						}
						if pelm.Out.Control == FLWIN_SW {
							up = pelm.Out
						} else {
							// 経路の最上流要素など、up が nil のまま到達することがある（直後の
							// pelm.In.Upv = up では nil がそのまま入る。C 版も同じ）。
							// C 版はここで up->cmp->name を NULL 参照して落ちる（C 版の未定義動作。
							// *log 指定時のみ到達）ため、C 版の正しい出力は無い。Go 版では up が
							// nil のときこの行を出力しない。
							if Simc.Debug && up != nil {
								fmt.Fprintf(Simc.stdout(), "up->cmp->name=%s\n", up.Cmp.Name)
							}

							if Simc.Runtime.DayprnNow && Simc.Ferr != nil && up != nil {
								cfprintf(Simc.Ferr, "up->cmp->name=%s\n", up.Cmp.Name)
							}

							// Testcode
							if pelm.In != nil {
								pelm.In.Upv = up
							}

							if Simc.Debug && pelm.In != nil && pelm.In.Upv != nil {
								fmt.Fprintf(Simc.stdout(), "<< Sysupv >> pelm=%s up=%s\n", pelm.Cmp.Name, pelm.In.Upv.Cmp.Name)
							}

							up = pelm.Out
							if plist.Plmvb == nil {
								plist.Plmvb = pelm
							}
						}
					} else if plist.Batch && j == 0 {
						up = pelm.Out
					} else {
						if Simc.Debug {
							fmt.Fprintf(Simc.stdout(), "<Sysupv> 1\n")
						}
						if pelm.In != nil {
							pelm.In.Upv = nil
						}
						if Simc.Debug {
							fmt.Fprintf(Simc.stdout(), "<Sysupv> 2\n")
						}
					}
				}

				if mpath.Type == CIR_PTYP {
					// 合流経路の場合:
					// ex) `> G4 G5 >` の場合、G5が停止していれば、

					ptermel := plist.Pelm[len(plist.Pelm)-1] // 末端要素
					if ptermel.Out != nil && ptermel.Out.Control == OFF_SW {
						ptermel = plist.Plmvb
						if ptermel != nil && ptermel.In != nil {
							ptermel.In.Upv = up
						}
					}
				}
			} else {
				// 末端経路が停止している場合: 入力無し
				//
				for _, Pelm := range plist.Pelm {
					if Pelm.In != nil {
						Pelm.In.Upv = nil
					}
				}
			}
		}

		/* 分岐要素のシステム方程式からの除外 */

		for i, Plist := range mpath.Plist {
			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "  Sysupv  BRC  i=%d\n", i)
			}
			if Plist.Type == DIVERG_LPTP {
				Pelm := Plist.Pelm[0]
				if Pelm.Out != nil {
					Pelm.Out.Control = OFF_SW
				}
				var up *ELOUT
				if len(Plist.Pelm[0].Cmp.Elins) > 0 {
					up = Plist.Pelm[0].Cmp.Elins[0].Upv
				}
				if Pelm = Plist.Plmvb; Pelm != nil && Pelm.In != nil {
					Pelm.In.Upv = up
				}
			}
		}

	}
	if SIMUL_BUILDG {
		/*********************************/
		/* 放射パネル設置室についてのパネル上流要素 */

		for i := range Rmvls.Room {
			room := Rmvls.Room[i]
			for j := 0; j < len(room.rmpnl); j++ {
				rmpnl := room.rmpnl[j]
				if rmpnl.pnl == nil || rmpnl.pnl.cmp == nil || len(rmpnl.pnl.cmp.Elins) == 0 {
					// 室の放射パネルが機器として組み立てられていない(壁体定義の不備で
					// パネルが作られない等。C版は NULL を参照して落ちる)
					inputErrorExit(Simc.msg(), "<Sysupv>", fmt.Sprintf("Room=%s 放射パネル(%d)が未定義です", room.Name, j), 1)
				}
				elin := room.cmp.Elins[len(room.achr)+len(room.trnx)+j]
				elp := rmpnl.pnl.cmp.Elins[0]
				elin.Upv = elp.Upv
			}
		}

		// C版: Nrdpnl = Rmvls->Nrdpnl;
		Nrdpnl = len(Rmvls.Rdpnl)

		for i := 0; i < Nrdpnl; i++ {
			Rdpnl = Rmvls.Rdpnl[i]

			// DEBUG: elinpnlの値を出力
			if DEBUG_RDPNL_COEFF {
				fmt.Fprintf(Simc.stdout(), "DEBUG Go Sysupv RDPNL[%d] %s: MC=%d elinpnl=[%d,%d] Nrp=[%d,%d] Ntrm=[%d,%d]\n",
					i, Rdpnl.Name, Rdpnl.MC, Rdpnl.elinpnl[0], Rdpnl.elinpnl[1],
					Rdpnl.Nrp[0], Rdpnl.Nrp[1], Rdpnl.Ntrm[0], Rdpnl.Ntrm[1])
			}

			for j := 0; j < Rdpnl.MC; j++ {
				rm := Rdpnl.rm[j]
				// C版: rmpnl = rm->rmpnl; (各室でインデックス0から開始)
				rmpnlIdx := 0
				elinIdx := Rdpnl.elinpnl[j]

				for jj := 0; jj < Rdpnl.Nrp[j]; jj++ {
					rmpnl := rm.rmpnl[rmpnlIdx]
					elin := Rdpnl.cmp.Elins[elinIdx]
					// DEBUG: 接続設定を出力
					if DEBUG_RDPNL_COEFF {
						upvName := "nil"
						if rmpnl.pnl.cmp.Elins[0].Upv != nil {
							upvName = rmpnl.pnl.cmp.Elins[0].Upv.Cmp.Name
						}
						fmt.Fprintf(Simc.stdout(), "DEBUG Go Sysupv j=%d jj=%d elinIdx=%d: setting Upv to %s\n", j, jj, elinIdx, upvName)
					}
					elin.Upv = rmpnl.pnl.cmp.Elins[0].Upv
					rmpnlIdx++
					elinIdx++
				}
			}
		}

		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "  Sysupv end  ========\n")
		}
	}
}
