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

/*  VALV */

package eeslism

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

/* ------------------------------------------ */

func (eqsys *EQSYS) Valvcountreset() {
	for _, v := range eqsys.Valv {
		v.Count = 0
	}
}

/***********************************************/

func (eqsys *EQSYS) Valvcountinc() {
	for _, v := range eqsys.Valv {
		v.Count++
	}
}

// 通常はバルブの上流の流量に比率を乗じるが、基準となるOMvavが指定されている場合には、この流量に対する比率とする
// OMvavが指定されているときだけの対応
func Valvinit(Valv []*VALV, Mpath []*MPATH) {
	for _, v := range Valv {
		if v.Cmp.MonPlistName != "" {
			for _, mpath := range Mpath {
				for _, Plist := range mpath.Plist {
					if v.Cmp.MonPlistName == Plist.Plistname {
						v.MonPlist = Plist
						v.MGo = &Plist.G

						if v.Cmb != nil {
							CValv := v.Cmb.Eqp.(*VALV)
							CValv.MonPlist = Plist
							CValv.MGo = &Plist.G
						}
						break
					}
				}
			}
		} else {
			if v.Plist == nil || len(v.Plist.Pelm) == 0 {
				// 弁が SYSPTH のどの経路にも置かれていない。C版は NULL の経路を参照して
				// セグメンテーション違反。Go 版は入力エラーで止める。
				eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<Valvinit>",
					fmt.Sprintf("Name=%s 弁が SYSPTH のどの経路にも置かれていません", v.Name)))
			}
			Pelm := v.Plist.Pelm[len(v.Plist.Pelm)-1]
			if len(Pelm.Cmp.Elouts) == 0 || Pelm.Cmp.Elouts[0].Lpath == nil {
				// 弁のある末端経路の最後の要素(合流点など)の出口が、どの経路にも続いていない。
				// C版は NULL の lpath を参照してセグメンテーション違反。Go 版は入力エラーで止める。
				eeslismExitMsg(1, fmt.Sprintf(ERRFMTA, "<Valvinit>",
					fmt.Sprintf("Name=%s 経路の最後の要素 %s の下流に経路がありません", v.Name, Pelm.Cmp.Name)))
			}
			v.MGo = Pelm.Cmp.Elouts[0].Lpath.Go
			v.MonPlist = Pelm.Cmp.Elouts[0].Lpath

			if v.Cmb != nil {
				CValv := v.Cmb.Eqp.(*VALV)
				CValv.MonPlist = v.MonPlist
				CValv.MGo = &v.MonPlist.G
			}
		}
	}
}

func Valvene(Simc *SIMCONTL, Valv []*VALV, Valvreset *int) {
	var etype EqpType
	var T1, T2 float64
	var Vcb *VALV
	var r float64

	for _, v := range Valv {
		etype = v.Cmp.Eqptype
		if etype == TVALV_TYPE && v.Org {
			if v.Mon.Elouts[0].Control != OFF_SW {
				T1 = *v.Tin
				Vcb = v.Cmb.Eqp.(*VALV)
				T2 = *Vcb.Tin

				if math.Abs(*v.Tout-*v.Tset) >= 1.0e-3 && math.Abs(T1-T2) >= 1.0e-3 {
					r = (*v.Tset - T2) / (T1 - T2)
					r = dmin(1.0, dmax(r, 0.0))
					v.X = r
					Vcb.X = 1.0 - r

					v.Plist.Gcalc = r * *v.MGo
					Vcb.Plist.Gcalc = (1.0 - r) * *v.MGo
					(*Valvreset)++

					if Simc.Debug {
						fmt.Fprintf(Simc.stdout(), "<Valvene> Valvname=%s G=%f\n", v.Name, v.Plist.G)
						fmt.Fprintf(Simc.stdout(), "    T1=%.1f T2=%.1f Tset=%.1f\n", T1, T2, *v.Tset)
					}
				} else {
					v.Plist.Gcalc = v.X * *v.MGo
					Vcb.Plist.Gcalc = (1.0 - v.X) * *v.MGo
					(*Valvreset)++
				}
			}
		}
	}
}

/************************************************************************/

// ValvControl は CONTL セクションの `TVALV` 記述を読んで温調弁を設定する。
//
// 処理は次の2つに分割されている(doc/library_api_design.md 判断1)。
//
//	parseValvControl : `TVALV` の後ろのトークン列 → ContlValv (DTO)
//	buildValvControl : 弁名・初期開度・目標温度の名前 → VALV への設定と結線
//
// CONTL の DTO 化に伴い、通常の入力経路は parseContl / buildContl から
// それぞれを直接呼ぶ。この合成関数は C版 mcvalv.c との対応を残すためのもの。
func ValvControl(fi *EeTokens, Compnt []*COMPNT, Schdl *SCHDL, Simc *SIMCONTL, Wd *WDAT, vptr *VPTR) {
	in := parseValvControl(fi, Simc.msg())
	buildValvControl(in.Name, in.Init, in.Tout, Compnt, Schdl, Simc, Wd, vptr)
}

// parseValvControl は `TVALV <弁名> [-init <値>] [-Tout <値>]` を読んで DTO を返す。
//
// C版と同じく `;` は消費せず、読み取り位置を「最後に読んだ値の直後」へ戻して
// 呼び出し元(Contrldata の設定式ループ)に `;` を読ませる。
//
// `-init` / `-Tout` 以外の語は入力エラー(C版は黙って読み捨てる)。
func parseValvControl(fi *EeTokens, ferr msgOut) *ContlValv {
	in := new(ContlValv)

	in.Name = fi.GetToken()
	ad := fi.GetPos()

	for fi.IsEnd() == false {
		s := fi.GetToken()

		if strings.HasPrefix(s, ";") {
			fi.RestorePos(ad)
			break
		}

		switch s {
		case "-init":
			in.Init = fi.GetToken()
			ad = fi.GetPos()
		case "-Tout":
			in.Tout = fi.GetToken()
			ad = fi.GetPos()
		case "\n", "*":
			// 前処理(eespre)は文を `;` まで1行にまとめるので、文の途中に改行や `*` は来ない。
			// 来るのは `;` が無いまま CONTL の `*` に達したとき(C版は `;` を探して
			// `*` の後まで読み進め、落ちる)と、`;` も CONTL の `*` も無いまま入力が終わったとき。
			// 後者は CONTL を読んだ後に parseInputDocument が「閉じられていない」入力エラーにする。
			if s == "\n" && restIsBlank(fi) {
				return in
			}
			inputErrorExit(ferr, "<Contrldata>", fmt.Sprintf("TVALV %s: 文の終わりの ; がありません(CONTL の文は ; で終えてください)", in.Name), 1)
		default:
			inputErrorExit(ferr, "<Contrldata>", fmt.Sprintf("TVALV %s %s: 不明な指定です(書けるのは -init と -Tout だけです)", in.Name, s), 1)
		}
	}

	return in
}

// restIsBlank は fi の残りが改行だけか(入力の終わりまで改行しか無いか)。
func restIsBlank(fi *EeTokens) bool {
	for _, t := range fi.tokens[fi.GetPos():] {
		if t != "\n" {
			return false
		}
	}
	return true
}

// buildValvControl は温調弁 name の初期開度 initName・目標温度 toutName(名前。"" は指定なし)から
// VALV の初期開度・目標温度を設定し、
// 監視対象(出口温度・流量)と入口温度への参照を結線する。
func buildValvControl(name, initName, toutName string, Compnt []*COMPNT, Schdl *SCHDL, Simc *SIMCONTL, Wd *WDAT, vptr *VPTR) {
	var Valv, Vb *VALV
	var Vc *COMPNT
	var k, i int
	var elins *ELIN
	var Pelm *PELM
	var err error

	Vb = nil

	Vc = Compntptr(name, Compnt)
	if Vc == nil {
		// C版は Eprint のあと NULL の Vc を参照して落ちる。Go 版は入力エラー(終了コード 1)。
		inputErrorExit(Simc.msg(), "<CONTRL>",
			fmt.Sprintf("%s (CONTL の TVALV %s: SYSCMP にその名前の機器がありません)", name, name), 1)
	}

	vptr.S = &Vc.Control
	vptr.Type = SW_CTYPE

	Valv, ok := Vc.Eqp.(*VALV)
	if !ok || Vc.Eqptype != TVALV_TYPE {
		// C版は他の機器の構造体を VALV として読み書きして落ちる。Go 版は入力エラー(終了コード 1)。
		inputErrorExit(Simc.msg(), "<CONTRL>",
			fmt.Sprintf("%s (CONTL の TVALV %s: 温調弁(SYSCMP の -type %s)ではありません。種類=%s)",
				name, name, TVALV_TYPE, Vc.Eqptype), 1)
	}
	if _, ok = valvPair(Valv); !ok {
		// 対になる弁・経路が無い(SYSCMP の `(弁1 弁2) -type VT`・SYSPTH の経路上にない)。
		// C版は NULL の対の弁・経路を参照してセグメンテーション違反。Go 版は入力エラー(終了コード 1)。
		inputErrorExit(Simc.msg(), "<CONTRL>",
			fmt.Sprintf("%s (CONTL の TVALV %s: 温調弁は SYSCMP で `(%s 対の弁) -type %s` と2つ組で定義し、2つとも SYSPTH の経路に置いてください)",
				name, name, name, TVALV_TYPE), 1)
	}
	if toutName == "" {
		// 出口温度の設定値が無いと、合流後の出口温度・対の弁を結線できない。
		// C版は NULL の対の弁(Vb)を参照してセグメンテーション違反。Go 版は入力エラー(終了コード 1)。
		inputErrorExit(Simc.msg(), "<CONTRL>",
			fmt.Sprintf("%s (CONTL の TVALV %s: 出口温度の設定値 -Tout <スケジュール名 または 値> がありません)", name, name), 1)
	}
	Valv.Org = true

	if initName != "" {
		if k, err = idsch(initName, Schdl.Sch, "", Simc.msg()); err == nil {
			Valv.Xinit = &Schdl.Val[k]
		} else {
			Valv.Xinit = envptr(initName, Simc, Compnt, Wd, nil)
		}
	}

	if toutName != "" {
		if k, err = idsch(toutName, Schdl.Sch, "", Simc.msg()); err == nil {
			Valv.Tset = &Schdl.Val[k]
		} else {
			Valv.Tset = envptr(toutName, Simc, Compnt, Wd, nil)
			if Valv.Tset == nil {
				// 出口温度の設定値が解決できない。envptr が C版と同じ "xxxx  <名前>" を出し済み。
				// C版は NULL の Tset を Valvene で参照して落ちる。Go 版は入力エラー(終了コード 1)。
				Preexit(Simc.stdout())
				eeslismExit(1)
			}
		}

		Pelm = Valv.Plist.Pelm[len(Valv.Plist.Pelm)-1]
		Valv.Mon = Pelm.Cmp
		Valv.Tout = &Valv.Mon.Elouts[0].Sysv
		Valv.MGo = &Pelm.Cmp.Elouts[0].Lpath.G
		Vb = Valv.Cmb.Eqp.(*VALV)
		Vb.MGo = &Pelm.Cmp.Elouts[0].Lpath.G

		if Valv.Plist.Go == nil {
			Vb = Valv.Cmb.Eqp.(*VALV)
			Valv.Plist.Go = Valv.Mon.Elouts[0].Lpath.Go
			Vb.Plist.Go = Valv.Mon.Elouts[0].Lpath.Go
		}
	}

	Pelm = Valv.Plist.Pelm[len(Valv.Plist.Pelm)-1]

	// C言語版ではelins++でインクリメント、Go版ではインデックスアクセス
	for i = 0; i < Pelm.Cmp.Nin; i++ {
		elins = Pelm.Cmp.Elins[i]
		if elins.Lpath.Valv.Name == Valv.Name {
			Valv.Tin = &elins.Sysvin
		} else {
			Vb.Tin = &elins.Sysvin
		}
	}
}

// valvPair は温調弁 Valv の対の弁を返す(Go 独自の補助関数)。対の弁が無い・どちらかが
// 経路(SYSPTH)に載っていないときは ok=false。
func valvPair(Valv *VALV) (Vb *VALV, ok bool) {
	if Valv.Cmb == nil || Valv.Plist == nil || len(Valv.Plist.Pelm) == 0 {
		return nil, false
	}
	Vb, ok = Valv.Cmb.Eqp.(*VALV)
	if !ok || Vb.Plist == nil {
		return nil, false
	}
	return Vb, true
}

// バルブの内部変数へのポインタ
func valv_vptr(key []string, Valv *VALV) (VPTR, error) {
	var err error
	var vptr VPTR

	if strings.Compare(key[1], "value") == 0 {
		vptr.V = &Valv.X
		vptr.Type = VAL_CTYPE
		vptr.Assignable = true
	} else {
		err = errors.New("'value' is expected")
	}

	return vptr, err
}
