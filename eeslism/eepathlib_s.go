package eeslism

import (
	"errors"
	"fmt"
	"strings"
)

/* 経路の定義用関数 */

/* ----------------------------------------------- */

// システム要素出力端割当
//
// decl は利用者が書いた経路の流体 -f(W・A・a。湿度経路 x は A)。流入境界 FLI の置き場所の
// 検査と案内だけに使う(Go 独自の引数。mpathDeclaredFluid 参照)。
func pelmco(pflow FliudType, decl FliudType, Pelm *PELM, errkey string, ferr msgOut) {
	var Nout int
	err := 0
	var cmp *COMPNT
	var elmo *ELOUT

	cmp = Pelm.Cmp
	Nout = cmp.Nout

	if len(cmp.Elouts) == 0 {
		// 出口を持たない機器(蓄熱槽の -S に流出口が無い等)を経路に置いた。
		// C版は未確保の出口を参照して落ちる。Errprint と同じ文言で打ち切る
		inputErrorExit(ferr, errkey+" <pelmco>", cmp.Name, 1)
	}
	elmo_idx := 0
	elmo = cmp.Elouts[elmo_idx]

	if cmp.Eqptype == DIVERG_TYPE || cmp.Eqptype == DIVGAIR_TYPE {
		for i := 0; i < Nout; i++ {
			elmo = cmp.Elouts[elmo_idx]
			if elmo.Id != '*' {
				Pelm.Co = '*'
				elmo.Id = '*'
				Pelm.Out = elmo
				err = 0
				break
			}
			elmo_idx++
		}
	} else if cmp.Eqptype == STANK_TYPE {
		stank := cmp.Eqp.(*STANK)
		var i, ii int
		for i = 0; i < stank.Nin; i++ {
			if stank.Pthcon[i] == Pelm.Co {
				break
			}
		}
		ii = i
		for i = 0; i < Nout; i++ {
			elmo = cmp.Elouts[elmo_idx]
			if elmo.Id == stank.Pthcon[ii] {
				Pelm.Out = elmo
				err = 0
				break
			}
			elmo_idx++
		}
	} else if cmp.Eqptype == FLIN_TYPE && Nout == 1 && !flinAccepts(cmp, pflow, decl) {
		// `-V t=...` だけの流入境界(出口が W の1つ)を、置けない空気の経路に置いた
		// (利用者の FLI を -f A の経路に、給水温度 _CW を -f A・-f a の経路に)。
		// C版は出口が1つの要素を流体によらずつなぐので、黙って t の温度の空気として計算する。
		// Go 版は入力エラー(下で pelmHint を添えて止める。_OA を水の経路に置いた場合と同じ案内)。
		// 利用者の FLI を -f a の経路に置くのは正しい入力で、C版と同じく次の Nout == 1 でつなぐ。
		err = 1
	} else if Nout == 1 {
		Pelm.Out = elmo
		Pelm.Co = elmo.Id
	} else if cmp.Eqptype == RDPANEL_TYPE {
		if pflow == WATER_FLD || pflow == AIRa_FLD {
			Pelm.Out = elmo
			Pelm.Co = elmo.Id
		} else if pflow == AIRx_FLD {
			elmo_idx++
			elmo = cmp.Elouts[elmo_idx] // Update elmo to point to humidity output
			Pelm.Out = elmo
			Pelm.Co = elmo.Id
		}
	} else {
		err = 1
		for i := 0; i < Nout; i++ {
			elmo = cmp.Elouts[i]
			if Pelm.Co == elmo.Id {
				Pelm.Out = elmo
				err = 0
				break
			}
		}
	}

	if err != 0 {
		for i := 0; i < Nout; i++ {
			elmo = cmp.Elouts[i]

			if (pflow == AIRa_FLD && elmo.Id == 't') ||
				(pflow == AIRx_FLD && elmo.Id == 'x') ||
				(pflow == WATER_FLD && elmo.Id == 'W') {
				Pelm.Out = elmo
				Pelm.Co = elmo.Id
				err = 0
				break
			}
		}
	}

	// Satoh追加　気化冷却器　2013/10/31
	if err != 0 {
		if cmp.Eqptype == EVAC_TYPE {
			Nout = 4
		}

		for i := 0; i < Nout; i++ {
			elmo = cmp.Elouts[i]
			if Pelm.Co == elmo.Id ||
				(Pelm.Co == 'W' && elmo.Id == 'V') ||
				(Pelm.Co == 'w' && elmo.Id == 'v') {
				Pelm.Out = elmo
				err = 0
				break
			}
		}
	}

	if err != 0 {
		// 経路の流体・識別記号に合う出口が無い(C版は警告を出して出口の無いまま続行する)
		inputErrorExit(ferr, errkey+" <pelmco>", fmt.Sprintf("%s: 経路の流体に合う %s の出口がありません%s",
			cmp.Name, cmp.Name, pelmHint(cmp, Pelm.Co, pflow, decl, false)), 1)
	}
}

/* ----------------------------------------------- */

// システム要素入力端割当(decl は pelmco と同じ)
func pelmci(pflow FliudType, decl FliudType, Pelm *PELM, errkey string, ferr msgOut) {
	err := 0
	cmp := Pelm.Cmp
	Nin := cmp.Nin

	if cmp.Eqptype == FLIN_TYPE {
		// 流入境界 FLI を経路の先頭以外(途中・末尾)に置いた(先頭では Pathdata が入口を割り当てない)。
		// 空気の FLI(_OA 等)は入口の識別記号が合わずに下のエラーになるが、水の FLI(_CW 等。
		// 出入口が1つ)は入口が見つかってしまい、C版も Go 版の旧実装も黙って計算していた。
		// 流体によらず入力エラーとする。
		inputErrorExit(ferr, errkey+" <pelmci>", fmt.Sprintf("%s: 経路の流体に合う %s の入口がありません%s",
			cmp.Name, cmp.Name, pelmHint(cmp, Pelm.Ci, pflow, decl, true)), 1)
	}

	// 入口の数が0の場合は処理を行わない
	if Nin <= 0 || len(cmp.Elins) == 0 {
		return
	}

	elmi := cmp.Elins[0]

	if cmp.Eqptype == CONVRG_TYPE || cmp.Eqptype == CVRGAIR_TYPE {
		// 合流要素の場合
		//
		for i := 0; i < Nin; i++ {
			elmi := cmp.Elins[i]
			if elmi.Id != ELIO_ASTER {
				elmi.Id = ELIO_ASTER
				Pelm.Ci = ELIO_ASTER
				Pelm.In = elmi
				break
			}
		}
	} else if SIMUL_BUILDG && cmp.Eqptype == ROOM_TYPE {
		// 室要素の場合
		//
		room := cmp.Eqp.(*ROOM)

		var elins *[]*ELIN
		if pflow == AIRa_FLD {
			// 流体が空気(温度)の場合:
			elins = &room.elinasup
		} else if pflow == AIRx_FLD {
			// 流体が空気(湿度)の場合:
			elins = &room.elinasupx
		} else {
			// 室を空気以外(流体種別未指定を含む)の経路に置いた(C版は未定義の入口を参照する)
			inputErrorExit(ferr, errkey+" <pelmci>", cmp.Name, 1)
		}

		for i := 0; i < room.Nasup; i++ {
			elmi := (*elins)[i]
			if elmi.Id != ELIO_ASTER {
				Pelm.Ci = ELIO_ASTER
				elmi.Id = ELIO_ASTER
				Pelm.In = elmi
				break
			}
		}
	} else if SIMUL_BUILDG && cmp.Eqptype == RDPANEL_TYPE {
		// 放射パネル要素の場合
		//
		if pflow == WATER_FLD || pflow == AIRa_FLD {
			// 修正: Elouts境界チェック追加
			if len(cmp.Elouts) > 0 {
				Elout_a := cmp.Elouts[0] // 温水または空気温度
				for i := 0; i < len(Elout_a.Elins) && i < len(cmp.Elins); i++ {
					elmi := cmp.Elins[i]
					if elmi.Id == ELIO_f {
						Pelm.Ci = elmi.Id
						Pelm.In = elmi
						break
					}
				}
			}
		} else if pflow == AIRx_FLD {
			// 修正: Elouts境界チェック追加
			if len(cmp.Elouts) > 1 && len(cmp.Elouts[1].Elins) > 0 {
				Elout_x := cmp.Elouts[1] // 空気湿度
				elmi := Elout_x.Elins[0]
				Pelm.Ci = elmi.Id
				Pelm.In = elmi
			}
		}
	} else if Nin == 1 {
		// 入口の数が1の場合
		//
		Pelm.In = elmi
		Pelm.Ci = elmi.Id
	} else {
		err = 1

		for i := 0; i < Nin; i++ {
			elmi := cmp.Elins[i]

			// ACの絶対湿度はここに入った
			if Pelm.Ci == elmi.Id {
				Pelm.In = elmi
				err = 0
				break
			}
		}
	}

	if err != 0 {

		switch cmp.Eqptype {
		case HCLOADW_TYPE:
			Hcload := cmp.Eqp.(*HCLOAD)
			if Hcload.Wet {
				Nin = 4
			}
		case DESI_TYPE:
			Nin = 4
		}

		for i := 0; i < Nin; i++ {
			elmi := cmp.Elins[i]
			if (pflow == AIRa_FLD && elmi.Id == ELIO_t) ||
				(pflow == AIRx_FLD && elmi.Id == ELIO_x) ||
				(pflow == WATER_FLD && elmi.Id == ELIO_W) {
				Pelm.In = elmi
				Pelm.Ci = elmi.Id
				err = 0
				break
			}
		}

		//printf("\n") ;
	}

	if err != 0 {

		if cmp.Eqptype == THEX_TYPE {
			N := 0
			for i := 0; i < cmp.Nout; i++ {
				Eo := cmp.Elouts[i]
				N += len(Eo.Elins)
			}

			Nin = N
		}

		for i := 0; i < Nin; i++ {
			elmi := cmp.Elins[i]
			if Pelm.Ci == elmi.Id {
				Pelm.In = elmi
				err = 0
				break
			}
		}
	}

	if err != 0 {
		if cmp.Eqptype == EVAC_TYPE {
			N := 0
			for i := 0; i < cmp.Nout; i++ {
				Eo := cmp.Elouts[i]
				N += len(Eo.Elins)
			}

			Nin = N
		}

		for i := 0; i < Nin; i++ {
			elmi := cmp.Elins[i]
			if Pelm.Ci == elmi.Id ||
				(Pelm.Ci == 'W' && elmi.Id == 'V') ||
				(Pelm.Ci == 'w' && elmi.Id == 'v') {
				Pelm.In = elmi
				err = 0
				break
			}
		}
	}

	if err != 0 {
		// 経路の流体・識別記号に合う入口が無い(C版は警告を出して入口の無いまま続行する)。
		// 例: 流入境界 `_OA` を経路の途中・末尾に置いた(`> 室 _OA >`)、空気の機器を水の経路に置いた
		inputErrorExit(ferr, errkey+" <pelmci>", fmt.Sprintf("%s: 経路の流体に合う %s の入口がありません%s",
			cmp.Name, cmp.Name, pelmHint(cmp, Pelm.Ci, pflow, decl, true)), 1)
	}
}

// pelmHint は pelmci / pelmco のエラーに添える説明(Go 独自の補助関数)。
// pflow は経路の流体、decl は利用者が書いた経路の流体 -f、in は pelmci(入口の割当)から呼ばれたとき true。
// 流入境界 FLI は、経路の先頭では入口を割り当てない(Pathdata の idci)ので pelmci に来るのは
// 先頭以外に置いたとき。pelmco に来るのは FLI を置けない流体の経路に置いたとき(flinAccepts)。
func pelmHint(cmp *COMPNT, id ELIOType, pflow FliudType, decl FliudType, in bool) string {
	if cmp.Eqptype == FLIN_TYPE {
		flinFluid := flinFluidName(cmp)
		if !flinAccepts(cmp, pflow, decl) && flinFluid != "" {
			s := fmt.Sprintf("(流入境界 %s は%sの流入境界なので、%sの経路には置けません", cmp.Name, flinFluid, pathFluidName(decl))
			if in {
				s += "。また、流入境界は経路の先頭にしか置けません"
			}
			return s + ")"
		}
		return "(流入境界 FLI は経路の先頭にしか置けません)"
	}
	if id != 0 && id != ELIO_SPACE {
		return fmt.Sprintf("(識別記号 [%c] を確かめてください)", rune(id))
	}
	return "(経路の流体 -f と機器の種類が合っているか確かめてください)"
}

// mpathDeclaredFluid は利用者が書いた経路の流体 -f(W・A・a)を返す(Go 独自の補助関数)。
// -f A の経路は plistcpy で温度の経路(流体 a)と湿度の経路(流体 x)に分かれるので、
// 湿度の経路と対になった温度の経路(Plistx がある)と湿度の経路は A とする。
func mpathDeclaredFluid(m *MPATH) FliudType {
	switch m.Fluid {
	case AIRx_FLD:
		return AIR_FLD
	case AIRa_FLD:
		if len(m.Plist) > 0 && m.Plist[0].Plistx != nil {
			return AIR_FLD
		}
	}
	return m.Fluid
}

// flinMatchesFluid は流入境界 FLI が流体 pflow の出口を持つか(Go 独自の補助関数)。
func flinMatchesFluid(cmp *COMPNT, pflow FliudType) bool {
	for _, eo := range cmp.Elouts {
		if (pflow == AIRa_FLD && eo.Id == ELIO_t) ||
			(pflow == AIRx_FLD && eo.Id == ELIO_x) ||
			(pflow == WATER_FLD && eo.Id == ELIO_W) {
			return true
		}
	}
	return false
}

// flinTempOnly は流入境界 FLI が `-V t=...` だけ(出口が W の1つ)か(Go 独自の補助関数)。
func flinTempOnly(cmp *COMPNT) bool {
	return len(cmp.Elouts) == 1 && cmp.Elouts[0].Id == ELIO_W
}

// flinAccepts は流入境界 FLI を流体 pflow(利用者が書いた -f は decl)の経路の先頭に置けるか
// (Go 独自の補助関数)。出口の流体が合えば置ける。加えて、利用者の `-V t=...` だけの FLI は
// 温度だけの空気の経路(-f a)にも置ける(C版と同じく t の温度の空気として計算する)。
// 給水温度 _CW は水の流入境界なので、-f a の経路にも置けない(C版は給水温度の空気として計算する)。
func flinAccepts(cmp *COMPNT, pflow FliudType, decl FliudType) bool {
	if flinMatchesFluid(cmp, pflow) {
		return true
	}
	return decl == AIRa_FLD && pflow == AIRa_FLD && flinTempOnly(cmp) && cmp.Name != CITYWATER_NAME
}

// flinFluidName は流入境界 FLI の出口の識別子から、どの流体の流入境界かを表す名前を返す
// (Go 独自の補助関数)。t・x は空気、W は水(利用者の FLI は温度だけの空気にもなる)。
// どちらでもなければ空文字列。
func flinFluidName(cmp *COMPNT) string {
	for _, eo := range cmp.Elouts {
		switch eo.Id {
		case ELIO_t, ELIO_x:
			return "空気(-f A)"
		case ELIO_W:
			if cmp.Name == CITYWATER_NAME {
				return "水(-f W)"
			}
			return "水(-f W)か温度だけの空気(-f a)"
		}
	}
	return ""
}

// pathFluidName は利用者が書いた経路の流体 -f の名前(Go 独自の補助関数)。
// -f A の湿度の経路(x)も空気(-f A)とする。
func pathFluidName(decl FliudType) string {
	switch decl {
	case AIR_FLD, AIRx_FLD:
		return "空気(-f A)"
	case AIRa_FLD:
		return "温度だけの空気(-f a)"
	case WATER_FLD:
		return "水(-f W)"
	}
	return fmt.Sprintf("流体 %c ", rune(decl))
}

/* ----------------------------------------------- */

// システム要素接続データのコピー（空気系統湿度経路用
// 空気経路の場合は湿度経路用にpathをコピーする
//
// - 空気温度用のシステム経路 mpath_t の設定を 空湿度用のシステム経路 にコピーする。
// - コピーに際して要素(PELM)を追加する。
// - 要素(PELM)は _Pelm 配列に追加するものとし、 Npelm 番目から詰め込むとする。 Npelmは上書きする。
// ##- _Plist は システム経路 mpath_t に属するすべての 末端経路の配列である。
// - Compntには SYSCMPデータセットで読み込んだすべての機器情報が保持されている。
func plistcpy(mpath_t *MPATH, _Pelm *[]*PELM, _Plist *[]*PLIST, Compnt []*COMPNT) *MPATH {
	// 空気湿度用経路
	var mpath_x *MPATH = NewMPATH()
	mpath_x.Name = mpath_t.Name + ".x" // 湿度用経路の名前 = 温度経路用の名前 + ".x"
	//mpath_x.Plist = _Plist             // 末端経路 (要確認)
	mpath_x.Fluid = AIRx_FLD    // 流体種別 = 空気湿度
	mpath_x.G0 = mpath_t.G0     // 流量比率
	mpath_x.Rate = mpath_t.Rate // 流量比率フラグ

	// 空気温度用経路
	mpath_t.Fluid = AIRa_FLD // 流体種別を念のため上書き?

	// 末端経路についてループ
	for i := range mpath_t.Plist {
		pli := mpath_t.Plist[i]
		Plist := NewPLIST()

		// ターゲットの末端経路
		//pli := &mpath_t.Plist[i]

		// 相互参照設定
		pli.Lpair = Plist
		pli.Plistx = Plist

		// コピー
		Plist.Pelm = nil
		Plist.Org = false
		Plist.Type = pli.Type
		Plist.Go = pli.Go
		Plist.Nvav = pli.Nvav
		Plist.Nvalv = pli.Nvalv
		Plist.NOMVAV = pli.NOMVAV
		Plist.OMvav = pli.OMvav
		Plist.Valv = pli.Valv
		Plist.Rate = pli.Rate
		Plist.UnknownFlow = pli.UnknownFlow

		// 名前のコピー: ".x"を付与しながらコピー
		if pli.Name != "" {
			Plist.Name = pli.Name + ".x"
		} else {
			Plist.Name = ".x"
		}

		// 要素のコピー
		nelm := 0
		Plist.Pelm = make([]*PELM, 0, len(pli.Pelm))
		for _, peli := range pli.Pelm {

			// コピー対象は空気経路のみ
			if !peli.Cmp.Airpathcpy {
				continue
			}

			var Pelm *PELM = NewPELM()

			*_Pelm = append(*_Pelm, Pelm)
			Plist.Pelm = append(Plist.Pelm, Pelm)

			switch peli.Cmp.Eqptype {
			case CVRGAIR_TYPE, DIVGAIR_TYPE:
				// ** 合流要素の場合 **

				// Find index
				k, err := FindComponentRef(peli.Cmp, Compnt)
				if err != nil {
					panic(err)
				}

				// k+1番目位以降のコンポーネントのみ検索している: 理由？？
				var cmp *COMPNT
				for k++; k < len(Compnt); k++ {
					cmp = Compnt[k]
					s := cmp.Name

					// "name.xxx" のうち name だけで一致する機器を探す。
					if idx := strings.IndexRune(s, '.'); idx >= 0 {
						s = s[:idx]

						if peli.Cmp.Name == s {
							break
						}
					}
				}
				Pelm.Cmp = cmp // 検索で見つけた機器参照
			case THEX_TYPE:
				// ** 全熱交換器の場合 **
				Pelm.Cmp = peli.Cmp
				if peli.Ci == ELIO_E {
					Pelm.Ci = ELIO_e
					Pelm.Co = ELIO_e
				} else {
					Pelm.Ci = ELIO_o
					Pelm.Co = ELIO_o
				}
			case EVAC_TYPE:
				// Satoh追加　気化冷却器　2013/10/31
				Pelm.Cmp = peli.Cmp
				if peli.Ci == ELIO_D {
					Pelm.Ci = ELIO_d
					Pelm.Co = ELIO_d
				} else if peli.Ci == ELIO_W {
					Pelm.Ci = ELIO_w
					Pelm.Co = ELIO_w
				}
			default:
				Pelm.Cmp = peli.Cmp
				Pelm.Ci = peli.Ci
				Pelm.Co = peli.Co
			}

			Pelm.Out = peli.Out
			nelm++
		}

		mpath_x.Plist = append(mpath_x.Plist, Plist)
	}

	return mpath_x
}

/* ----------------------------------------------- */

func pflowstrct(_Mpath []*MPATH, ferr msgOut) {
	var j, n, M, MM, k int
	var etype EqpType
	var Elout *ELOUT
	var Elin *ELIN

	var nplist int = 0
	for _, Mpath := range _Mpath {
		nplist += len(Mpath.Plist)
	}

	for _, Mpath := range _Mpath {
		Mpath.Pl = make([]*PLIST, nplist)
		Mpath.Cbcmp = make([]*COMPNT, nplist)
	}

	for _, Mpath := range _Mpath {
		n = 0

		for _, Plist := range Mpath.Plist {
			// 流量未設定の末端経路を検索
			if Plist.Go == nil && Plist.Nvav == 0 &&
				Plist.Rate == nil && Plist.NOMVAV == 0 &&
				(Plist.Nvalv == 0 || (Plist.Nvalv > 0 && Plist.Valv.MonPlist == nil && Plist.Valv.MGo == nil)) {
				Mpath.Pl[n] = Plist
				Plist.N = n
				// 末端経路未知フラグの変更
				Plist.UnknownFlow = 0
				n++
			}

			if Mpath.Rate && (Plist.Go != nil || Plist.Nvav > 0 || Plist.Nvalv > 0 || Plist.NOMVAV > 0) {
				Mpath.G0 = &Plist.G // 流量比率設定時の既知流量へのポインタをセット
			}
		}

		Mpath.NGv = n

		n = 0

		for _, Plist := range Mpath.Plist {

			if len(Plist.Pelm) == 0 {
				// 末端経路に要素が1つも無い(流体種別の合わない機器の出入口だけを並べた等)。
				// C版は Pelm[0] の範囲外を読んで落ちる。Go 版は入力エラー(終了コード 1)。
				inputErrorExit(ferr, "<pflowstrct>", fmt.Sprintf("Path=%s 経路に要素がありません", Mpath.Name), 1)
			}

			// 末端経路の先頭機器
			etype = Plist.Pelm[0].Cmp.Eqptype

			// 末端経路の先頭が分岐・合流の場合
			if etype == CONVRG_TYPE ||
				etype == CVRGAIR_TYPE ||
				etype == DIVERG_TYPE ||
				etype == DIVGAIR_TYPE {
				MM = 0

				for k = 0; k < n; k++ {
					if Plist.Pelm[0].Cmp == Mpath.Cbcmp[k] {
						MM++
						break
					}
				}

				if MM == 0 {
					// 末端経路の先頭機器（分岐・合流）の入口、出口経路の未知流量の数(M)を数える
					M = 0

					// 末端経路の先頭機器の入口
					for j = 0; j < Plist.Pelm[0].Cmp.Nin; j++ {
						Elin = Plist.Pelm[0].Cmp.Elins[j]
						if Elin.Lpath == nil {
							// 分岐・合流の入口が経路に接続されていない(C版は NULL を参照して落ちる)
							inputErrorExit(ferr, "<pflowstrct>", fmt.Sprintf("%s 経路に接続されていません", Plist.Pelm[0].Cmp.Name), 1)
						}

						// 末端経路の先頭機器の上流の流量が未定義
						if Elin.Lpath.UnknownFlow == 0 {
							M++
							break
						}
					}

					if M == 0 {
						// 末端経路の先頭機器の出口
						Elout = Plist.Pelm[0].Cmp.Elouts[0]

						for j = 0; j < Plist.Pelm[0].Cmp.Nout; j++ {
							Elout = Plist.Pelm[0].Cmp.Elouts[j]
							if Elout.Lpath == nil {
								// 分岐・合流の出口が経路に接続されていない(C版は NULL を参照して落ちる)
								inputErrorExit(ferr, "<pflowstrct>", fmt.Sprintf("%s 経路に接続されていません", Plist.Pelm[0].Cmp.Name), 1)
							}

							// 末端経路の先頭機器の出口経路の流量が未知なら
							if Elout.Lpath.UnknownFlow == 0 {
								M++
								break
							}
						}
					}

					// 末端経路先頭にある分岐・合流の入口もしくは出口経路の未知流量の数(M)
					if M > 0 {
						// 流量連立方程式を解くときに使用する分岐・合流機器と数(n)
						Mpath.Cbcmp[n] = Plist.Pelm[0].Cmp
						n++
					}
				}
			}
		}

		// 既知末端流量数のチェック
		if n > 0 && (n-1 != Mpath.NGv) {
			fmt.Fprintf(ferr.stdout(), "<%s> 末端流量の与えすぎ、もしくは少なすぎです n=%d NGv=%d\n", Mpath.Name, n, Mpath.NGv)
		}
	}
}

func FindComponentRef(target *COMPNT, Compnt []*COMPNT) (int, error) {
	for k := range Compnt {
		cmp := Compnt[k]
		if cmp == target {
			return k, nil
		}
	}
	return -1, errors.New("Not Found")
}
