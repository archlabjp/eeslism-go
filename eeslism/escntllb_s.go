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

/* escntllb_s.c */

package eeslism

import (
	"errors"
	"fmt"
	"strings"
)

/*  システム変数名、内部変数名、スケジュール名のポインター  */

func ctlvptr(s string, Simc *SIMCONTL, Compnt []*COMPNT, Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) (VPTR, CTLPATH, error) {
	var err error
	var vptr VPTR
	var vpath CTLPATH

	if i, err2 := idsch(s, Schdl.Sch, "", Simc.msg()); err2 == nil {
		// 年間の設定値スケジュールへのポインターを作成する
		vptr = VPTR{
			V:    &Schdl.Val[i],
			Type: VAL_CTYPE,
		}
	} else if i, iderr := idscw(s, Schdl.Scw, "", Simc.msg()); iderr == nil {
		// 年間の切替スケジュールへのポインターを作成する
		vptr = VPTR{
			S:    &Schdl.Isw[i],
			Type: SW_CTYPE,
		}
	} else {
		// 経路名、システム変数名、内部変数名のポインターを作成する
		vptr, vpath, err = kynameptr(s, Simc, Compnt, Mpath, Wd, Exsf)
	}

	// C版 escntllb_s.c の末尾は `Errprint(err, "<ctlvptr>", s)`。Go 版は名前が解決できないと
	// 呼び出し側(buildContl・buildContlCond・ctlrgtptr)が必ず入力エラーで止めて、
	// どの設定式・条件式のどの名前かを示すメッセージを出すので、ここでは出さない。

	return vptr, vpath, err
}

/* ----------------------------------------------------------------- */

// システム経路名、要素名、システム変数名、内部変数名の分離
//
// C版 escntllb_s.c の strkey は次のように**2文字目から**走査する。
//
//	key[0] = ss; nk = 1;
//	for (st = ss + 1; st < ss + i; st++)
//	    if (*st == '_') { *st = '\0'; st++; key[nk] = st; nk++; }
//
// このため素朴な strings.Split(s, "_") とは2点で挙動が異なる。
//
//  1. **先頭の `_` は区切りにならない**。組込みシステム要素 `_CW` / `_OA` や
//     `_OAKl` のような機器名を変数参照に書いたとき、Split では key[0] が
//     空文字列になって機器名の照合に必ず失敗する(`_OA_xout` が解決できない)。
//  2. 区切りを見つけた直後の1文字は判定をスキップする(`st++` が2回効く)ため、
//     `a__b` は `a` と `_b` の2つになる(Split は3つ)。
//
// どちらも C版に合わせる。
func strkey(s string) []string {
	if len(s) == 0 {
		return nil
	}

	key := make([]string, 0, 4)
	start := 0
	for i := 1; i < len(s); i++ {
		if s[i] == '_' {
			key = append(key, s[start:i])
			start = i + 1
			i++ // C版は区切りの次の文字を判定しない
		}
	}
	key = append(key, s[start:])

	return key
}

/* ----------------------------------------------------------------- */

// 経路名、システム変数名、内部変数名のポインターを作成する
//
// 返すポインタはモデル内の変数のアドレス(気象 Wd.*、外表面 EXSF.Idre 等、
// 経路 MPATH/PLIST、VCFILE の TLIST.Fval、機器・室の状態変数)。envptr 経由で
// 機器の周囲温度等として読まれる場合は毎時刻変わる値になる。CONTL の左辺として
// 書き込み先にできるのは、キーごとに VPTR.Assignable を真にした制御用の
// 設定値・切替状態(経路・機器の _control、_chmode、弁開度)だけで、気象・外表面・
// VCFILE・計算状態は Assignable=false のまま返し、buildContl が構築時エラーにする
// (一覧は control.go の CTLST 参照)。
// 設定値スケジュール名は扱わない(ctlvptr / 各 *int が idsch で先に引く)。
func kynameptr(s string, Simc *SIMCONTL, _Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS) (VPTR, CTLPATH, error) {
	var err error
	var vptr VPTR
	var vpath CTLPATH

	key := strkey(s)

	if len(key) > 0 && Wd == nil {
		switch key[0] {
		case "Ta", "xa", "RHa", "ha", "Twsup", "Ihol":
			// 気象データを持たない文脈(室の alc= 等の構築時)で気象変数名を引いた。
			// C版は NULL の Wd からアドレスを作り、envptr が "xxxx  Ta" と出す(値は NULL)。
			// Go 版は見つからなかったものとして返す(envptr の呼び出し側が入力エラーにする)。
			return vptr, vpath, errors.New("weather data is not available: " + s)
		}
	}

	if len(key) > 0 {
		switch key[0] {
		case "Ta":
			vptr = VPTR{
				Type: VAL_CTYPE,
				V:    &Wd.T,
			}
		case "xa":
			vptr = VPTR{
				Type: VAL_CTYPE,
				V:    &Wd.X,
			}
		case "RHa":
			vptr = VPTR{
				Type: VAL_CTYPE,
				V:    &Wd.RH,
			}
		case "ha":
			vptr = VPTR{
				Type: VAL_CTYPE,
				V:    &Wd.H,
			}
		case "Twsup":
			vptr = VPTR{
				Type: VAL_CTYPE,
				V:    &Wd.Twsup,
			}
		case "Ihol":
			vptr = VPTR{
				Type: VAL_CTYPE,
				V:    &Wd.Ihor,
			}
		default:
			// // 傾斜面名称の検索
			if Exsf != nil {
				for _, Exs := range Exsf.Exs {
					// 外表面名だけ(`_Idre` 等が無い)のとき C版は未初期化の key[1] を
					// strcmp する(未定義動作)。Go 版は一致しなかったものとして扱う。
					if key[0] == Exs.Name && len(key) > 1 {
						switch key[1] {
						case "Idre":
							// 傾斜面への入射直達日射量
							vptr = VPTR{
								Type: VAL_CTYPE,
								V:    &Exs.Idre,
							}
							return vptr, vpath, nil
						case "Idf":
							// 傾斜面への入射拡散日射量
							vptr = VPTR{
								Type: VAL_CTYPE,
								V:    &Exs.Idf,
							}
							return vptr, vpath, nil
						case "Iw":
							// 傾斜面への入射全日射量
							vptr = VPTR{
								Type: VAL_CTYPE,
								V:    &Exs.Iw,
							}
							return vptr, vpath, nil
						}
					}
				}
			}

			if len(Mpath) > 0 {
				vptr, vpath, err = pathvptr(key, Mpath)
			} else {
				err = errors.New("Nmpath == 0")
			}

			if err != nil {
				if len(Simc.Vcfile) > 0 {
					vptr, err = vcfptr(key, Simc)
				} else {
					err = errors.New("len(Simc.Vcfile) == 0")
				}
			}

			if err != nil {
				for i := range _Compnt {
					Compnt := _Compnt[i]
					if key[0] == Compnt.Name {
						vptr, err = compntvptr(key, Compnt)
						if err != nil {
							e := Compnt.Eqptype
							switch e {
							case ROOM_TYPE:
								if SIMUL_BUILDG {
									vptr, err = roomvptr(key, Compnt.Eqp.(*ROOM))
								}
							case REFACOMP_TYPE:
								vptr, err = refaswptr(key, Compnt.Eqp.(*REFA))
							case HCLOAD_TYPE, HCLOADW_TYPE, RMAC_TYPE, RMACD_TYPE:
								vptr, err = hcldswptr(key, Compnt.Eqp.(*HCLOAD))
							case VAV_TYPE, VWV_TYPE:
								/* VAV Satoh Debug 2001/1/19 */
								vptr, err = vavswptr(key, Compnt.Eqp.(*VAV))
							case COLLECTOR_TYPE:
								vptr, err = collvptr(key, Compnt.Eqp.(*COLL))
							case STANK_TYPE:
								vptr, err = stankvptr(key, Compnt.Eqp.(*STANK))
							case STHEAT_TYPE:
								vptr, vpath, err = stheatvptr(key, Compnt.Eqp.(*STHEAT))
							case DESI_TYPE:
								// Satoh追加　デシカント槽　2013/10/23
								vptr, err = Desivptr(key, Compnt.Eqp.(*DESI))
							case PIPEDUCT_TYPE:
								vptr, err = pipevptr(key, Compnt.Eqp.(*PIPE))
							case RDPANEL_TYPE:
								vptr, err = rdpnlvptr(key, Compnt.Eqp.(*RDPNL))
							case VALV_TYPE, TVALV_TYPE:
								vptr, err = valv_vptr(key, Compnt.Eqp.(*VALV))
							default:
								// 内部変数を持たない機種(C版は "CONTL" と機器名を出して続行する)。
								// Go 版は入力エラー。
								inputErrorExit(Simc.msg(), "<kynameptr>", fmt.Sprintf("%s: 機器 %s (%s) には変数 %s がありません", s, Compnt.Name, Compnt.Eqptype, strings.Join(key[1:], "_")), 1)
							}
						}
						break
					}
				}
			}
		}
	} else {
		err = errors.New("Some error")
	}

	// C版はここで `Eprint("<kynameptr>", s)` を出す。Go 版は名前が解決できないと
	// 呼び出し側(ctlvptr・envptr の呼び出し元)が必ず入力エラーで止めて、どの指定が
	// 悪いかを示すメッセージを出すので、ここでは出さない(同じ名前の行が先に重ねて出ないように)。

	return vptr, vpath, err
}

/* ----------------------------------------------------------------- */

// 経路名のポインター
func pathvptr(key []string, Mpath []*MPATH) (VPTR, CTLPATH, error) {
	var err error
	var vptr VPTR
	var vpath CTLPATH

	found := false
	for _, Mp := range Mpath {
		if string(key[0]) == Mp.Name {
			vpath = CTLPATH{
				Type:  MAIN_CPTYPE,
				Mpath: Mp,
			}

			if len(key) == 1 || string(key[1]) == "control" {
				vptr = VPTR{
					Type:       SW_CTYPE,
					S:          &Mp.Control,
					Assignable: true,
				}
			} else {
				// 経路名の後ろが control 以外(C版は err=0 のまま空のポインタを返す)
				err = errors.New("unknown path variable")
			}
			found = true
			break
		}
	}

	if found == false {
		// C版はここで err=1 になり、末端経路名に一致しても err を 0 に戻さない
		// (`if (Plist == Plie) err = 1;` は「見つからなかった」ときの再代入にすぎない)。
		// そのため末端経路名は vptr/vpath こそ正しく設定されるのに、`<kynameptr>`/`<ctlvptr>`
		// の診断が出ていた(`if (Boi1:L1_G > 0)` のような正しい読み出しでも出る偽の診断)。
		// Go 版は名前が解決できたら err を戻す。
		//   - 末端経路の切替 `<末端経路名>[_control]` は代入できない(C版は左辺で失敗し、
		//     未初期化の Ctlst を残して実行時に NULL 参照で落ちる)ので Assignable=false とし、
		//     左辺に書くと buildContl が入力エラーにする。読み出し(条件式・右辺)は C版と同じ。
		err = errors.New("i == Nmpath")

		// C版は末端経路を
		//
		//	Mpe = Mp + Nmpath - 1;
		//	Plie = Mpe->plist + Mpe->Nlpath;
		//	for (Plist = Mp->plist; Plist < Plie; Plist++)
		//
		// と**先頭の経路の plist から最後の経路の plist の末尾まで**走査する。
		// Pathdata は全経路の PLIST を1本の配列に経路順(空気経路の直後に
		// その湿度経路 `.x`)で詰めているので、これは「全経路の全末端経路を
		// 経路順に」探すことと同じ。Go版は各 MPATH が自分の Plist を持つので、
		// 経路順に各 Plist を走査して最初の一致を採る。
		// (以前は最後の経路の Plist しか探しておらず、最後以外の経路の
		// 末端経路名を条件式で読めなかった。)
		foundInPlist := false
	plistSearch:
		for _, Mpe := range Mpath {
			for _, Plist := range Mpe.Plist {
				if Plist.Name == "" || key[0] != Plist.Name {
					continue
				}
				vpath = CTLPATH{
					Type:  LOCAL_CPTYPE,
					Plist: Plist,
				}

				if len(key) == 1 || key[1] == "control" {
					vptr = VPTR{
						Type: SW_CTYPE,
						S:    &Plist.Control,
					}
					err = nil
				} else if key[1] == "G" {
					vptr = VPTR{
						Type: VAL_CTYPE,
						V:    &Plist.G,
					}
					err = nil
				}
				foundInPlist = true
				break plistSearch
			}
		}
		if !foundInPlist {
			err = errors.New("Plist == Plie")
		}
	}
	return vptr, vpath, err
}

func Compntptr(name string, Compnt []*COMPNT) *COMPNT {
	for i := range Compnt {
		if name == Compnt[i].Name {
			return Compnt[i]
		}
	}

	return nil
}

/* ----------------------------------------------------------------- */

// システム要素出口温度、湿度のポインター
func compntvptr(key []string, Compnt *COMPNT) (VPTR, error) {
	var i int
	var err error
	var vptr VPTR

	if len(key) == 1 || key[1] == "control" {
		etype := Compnt.Eqptype
		if etype != VALV_TYPE && etype != TVALV_TYPE {
			// ボイラなど機器自体の停止ではなく、燃焼の停止とする
			Eo := Compnt.Elouts[0]
			if etype == STHEAT_TYPE {
				vptr.S = &Compnt.Control
			} else {
				vptr.S = &Eo.Control
			}
			vptr.Type = SW_CTYPE
			vptr.Assignable = true
		} else {
			v := Compnt.Eqp.(*VALV)
			vptr = VPTR{
				V:          &v.X,
				Type:       VAL_CTYPE,
				Assignable: true,
			}
			v.Org = true
		}
	} else {
		for i = 0; i < Compnt.Nout; i++ {
			Eo := Compnt.Elouts[i]
			if (Eo.Fluid == AIRa_FLD && string(key[1]) == "Taout") ||
				(Eo.Fluid == AIRx_FLD && string(key[1]) == "xout") ||
				(Eo.Fluid == WATER_FLD && string(key[1]) == "Twout") {
				vptr = VPTR{
					V:    &Eo.Sysv,
					Type: VAL_CTYPE,
				}
				break
			}
		}
		if i == Compnt.Nout {
			err = errors.New("i == Compnt.Nout")
		}
	}
	return vptr, err
}

/* ----------------------------------------------------------------- */

// 負荷計算を行うシステム要素の設定システム変数のポインターを作成します。
// 負荷計算を行うシステム要素の設定システム変数のポインターを作成し、 vtr に保存します。
// 内部では、 boildptr, refaldptr, hcldptr, pipeldsptr, rdpnlldsptr,roomldptr に処理を委譲します。
func loadptr(loadcmp *COMPNT, load *ControlSWType, s string, _Compnt []*COMPNT, ferr msgOut) (VPTR, error) {
	var Room *ROOM
	var key []string
	var idmrk byte = ' '
	var err error
	var vptr VPTR

	key = strkey(s)

	if len(key) != 0 {
		for i := range _Compnt {
			Compnt := _Compnt[i]
			if key[0] == Compnt.Name {
				switch Compnt.Eqptype {
				case BOILER_TYPE:
					vptr, err = boildptr(load, key, Compnt.Eqp.(*BOI))
					idmrk = 't'
				case REFACOMP_TYPE:
					vptr, err = refaldptr(load, key, Compnt.Eqp.(*REFA))
					idmrk = 't'
				case HCLOAD_TYPE, RMAC_TYPE, RMACD_TYPE:
					if SIMUL_BUILDG {
						vptr, err = hcldptr(load, key, Compnt.Eqp.(*HCLOAD), &idmrk)
					}
				case PIPEDUCT_TYPE:
					if SIMUL_BUILDG {
						vptr, err = pipeldsptr(load, key, Compnt.Eqp.(*PIPE), &idmrk)
					}
				case RDPANEL_TYPE:
					if SIMUL_BUILDG {
						Rdpnl := Compnt.Eqp.(*RDPNL)
						vptr, err = rdpnlldsptr(load, key, Rdpnl, &idmrk)
						if loadcmp != nil && loadcmp.Eqptype == OMVAV_TYPE {
							Rdpnl.OMvav = loadcmp.Eqp.(*OMVAV)
							Rdpnl.OMvav.Omwall = Rdpnl.sd[0]
						}
					}
				case ROOM_TYPE:
					if SIMUL_BUILDG {
						Room = Compnt.Eqp.(*ROOM)
						// `<室>_<面>_Ts` は代入できない(roomldptr 参照)ので RMLOAD を
						// 確保しない(確保すると負荷出力が増えるなど計算に影響する)。
						if Room.rmld == nil && !roomldSurfaceTs(key) {
							Room.rmld = new(RMLOAD)
							if Room.rmld == nil {
								Ercalloc(ferr, 1, "roomldptr")
							}

							key = strkey(s)

							R := Room.rmld
							R.loadt = nil
							R.loadx = nil
							R.FOTN = nil
							R.FOPL = nil

							if loadcmp != nil && loadcmp.Eqptype == VAV_TYPE {
								Room.VAVcontrl = loadcmp.Eqp.(*VAV)
							}
						}
						vptr, err = roomldptr(load, key, Room, &idmrk)
					}
				}

				if err == nil && !vptr.Assignable {
					// 代入できない左辺(LOAD 指定の <室>_<面>_Ts、または負荷計算に
					// 対応しない機器)。buildContl が構築時エラーにするので、
					// 負荷監視の結線(Eldobj/Emonitr)は張らない。
					break
				}
				if err == nil {
					if loadcmp == nil {
						loadcmp = Compnt
					}

					// OMVAVなど一部のコンポーネントはEloutsを持たないのでチェックが必要
					// C版ではポインタ演算で問題が顕在化しにくいが、Go版では空スライスアクセスでpanic
					if len(Compnt.Elouts) > 0 && len(loadcmp.Elouts) > 0 {
						Eo := Compnt.Elouts[0]
						eold := loadcmp.Elouts[0]

						if idmrk == 'x' {
							if len(Compnt.Elouts) > 1 && len(loadcmp.Elouts) > 1 {
								Eo = Compnt.Elouts[1]
								eold = loadcmp.Elouts[1]
							}
						}

						Eo.Eldobj = eold
						eold.Emonitr = Eo
					}

					break
				}
			} else {
				err = errors.New("")
			}
		}
		return vptr, err
	} else {
		return vptr, errors.New("s is empty")
	}
}
