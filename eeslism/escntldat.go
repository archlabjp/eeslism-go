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

/* esccntldat.c */

package eeslism

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

/*  制御、スケジュール設定式の入力  */

// char Hload,  /* Hload = HEATING_LOAD */
// 	 Cload,  /* Cload = COOLING_LOAD */
// 	 HCload;  /* HCload = HEATCOOL_LOAD */

// getConditionString は括弧で囲まれた条件式の全トークンを収集して結合します。
// 例: "(LivingRoom_LR_FloorPanel_Ts < 25)" のように複数トークンに分割された
// 条件式を "LivingRoom_LR_FloorPanel_Ts < 25" として返します。
func getConditionString(fi *EeTokens) string {
	var parts []string
	for fi.IsEnd() == false {
		tok := fi.GetToken()
		if tok == "" || tok == "\n" {
			break
		}
		parts = append(parts, tok)
		// 閉じ括弧を含むトークンで終了
		if strings.HasSuffix(tok, ")") {
			break
		}
	}
	// 全パーツを結合して括弧を除去
	result := strings.Join(parts, " ")
	result = strings.TrimPrefix(result, "(")
	result = strings.TrimSuffix(result, ")")
	return result
}

// 処理は次の2つに分割されている(doc/library_api_design.md 判断1)。
//
//	parseContl : CONTL セクションのトークン列 → ContlInput (DTO)
//	buildContl : DTO → []*CONTL / []*CTLIF / []*CTLST
//
// buildContl は SYSCMP(`Compnt`)・SYSPTH(`Mpath`)・SCHNM/SCHTB(`Schdl`)・
// EXSRF(`Exsf`)を名前解決に使うため、**これらのセクションを読み終えた後**でしか
// 呼べない。名前解決の一覧は dto_contl.go の表を参照。
func Contrldata(fi *EeTokens, Ct *[]*CONTL, Ci *[]*CTLIF,
	Cs *[]*CTLST,
	Simc *SIMCONTL, Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) {
	buildContl(parseContl(fi), Ct, Ci, Cs, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
}

// parseContl は CONTL セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、機器・経路・スケジュール・方位面の名前解決は
// 一切行わない(buildContl の担当)。
//
// `LOAD` と `-e` は「次の設定式(`=`)をどう解釈するか」を決める字句状態なので
// parse の責務とし、設定式ごとに `ContlSet.Load` / `.LoadComp` として貼り付ける
// (doc/library_api_design.md の carry-open 3分類のうち「カーソル」に相当)。
func parseContl(fi *EeTokens) *ContlInput {
	in := new(ContlInput)

	for fi.IsEnd() == false {
		s := fi.GetToken()
		if s == "\n" {
			continue
		}
		if len(s) == 0 || s[0] == '*' {
			break
		}

		var d ContlDef

		// 直前に読んだ `LOAD` / `-e`。`LOAD` は設定式1つで消費され、
		// `-e` は `LOAD` を読んだ時点で解除される(C版 escntldat.c と同じ)。
		var pendingLoad *ContlLoad
		var pendingLoadComp string

		for fi.IsEnd() == false {
			switch {
			case s == "if":
				d.If = parseContlCond(getConditionString(fi))
			case s == "AND":
				d.And = append(d.And, *parseContlCond(getConditionString(fi)))
			case s == "OR":
				d.Or = parseContlCond(getConditionString(fi))
			case strings.HasPrefix(s, "LOAD"):
				// C版: strncmp(s, "LOAD", 4) == 0 (前方一致)
				pendingLoadComp = ""
				pendingLoad = new(ContlLoad)
				if strings.ContainsRune(s, ':') {
					// `LOAD` で始まり `:` を含むので `:` の位置は必ず 4 以上、
					// すなわち len(s) >= 5 が保証される(C版の `s + 5` に対応)。
					sw := s[5:]
					pendingLoad.Switch = &sw
				}
			case s == "-e":
				pendingLoadComp = fi.GetToken()
			case strings.ContainsRune(s, '='):
				st := strings.IndexRune(s, '=')
				set := ContlSet{Lft: s[:st], Rgt: s[st+1:]}
				if pendingLoad != nil {
					set.Load = pendingLoad
					set.LoadComp = pendingLoadComp
					pendingLoad = nil
				}
				d.Sets = append(d.Sets, set)
			case s == "TVALV":
				d.Valv = parseValvControl(fi)
			default:
				Eprint("<Contrldata>", s)
			}

			s = fi.GetToken()
			if len(s) == 0 || s[0] == ';' {
				break
			}
		}

		in.Controls = append(in.Controls, d)
	}

	return in
}

// buildContl は CONTL の DTO から内部モデル(`Ct`/`Ci`/`Cs`)を構築する。
//
// テキスト経路(Contrldata)とプログラマティック経路が共有する唯一の構築処理。
// ここで行うこと:
//   - 条件式・設定式の左右辺の名前解決(dto_contl.go の表を参照)
//   - `LOAD` の負荷モード決定と、負荷計算を行う機器への結線(loadptr)
//   - `TVALV` の温調弁設定(buildValvControl)
//
// C 版は1エントリを記述順に処理するが、DTO は節の種類ごとにフィールドを持つため
// 「条件節 → TVALV → 設定式」の固定順で処理する。名前解決に副作用の依存は無く、
// 変わるのは診断メッセージの出力順だけ(WINDOW/SUNBRK 段で確認済みの規範)。
func buildContl(in *ContlInput, Ct *[]*CONTL, Ci *[]*CTLIF,
	Cs *[]*CTLST,
	Simc *SIMCONTL, Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) {

	// C版はグローバル変数 HCload のアドレスを全エントリで共有する。
	// 値は書き換えられないので共有しても実害は無いが、挙動を合わせておく。
	HCload := HEATCOOL_LOAD

	*Ct = make([]*CONTL, 0)
	*Cs = make([]*CTLST, 0)
	*Ci = make([]*CTLIF, 0)

	if in == nil {
		return
	}

	for i := range in.Controls {
		d := &in.Controls[i]

		vptr, vpath := VPTR{}, VPTR{}
		VPTRinit(&vptr)
		VPTRinit(&vpath)

		Contl := NewCONTL()
		Contl.Type = ' '
		// C版は CTLST の配列を先に確保して1エントリ1個ずつ配る。
		// 設定式でエラーが出たときだけ Contl.Cst を nil にして
		// Contlschdlr に評価させないようにするのが Go版の防御的な差異
		// (C版は未初期化の CTLST をそのまま残す)。cst 自体は保持して
		// 2つ目以降の設定式が nil 参照しないようにする。
		cst := NewCTLST()
		Contl.Cst = cst

		newCtlif := func() *CTLIF {
			ctlif := NewCTLIF()
			Contl.Type = 'c'
			*Ci = append(*Ci, ctlif)
			return ctlif
		}

		if d.If != nil {
			Contl.Cif = newCtlif()
			buildContlCond(d.If, Contl.Cif, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
		}
		for j := range d.And {
			ctlif := newCtlif()
			if Contl.AndCif == nil {
				Contl.AndCif = ctlif
			} else {
				Contl.AndAndCif = ctlif
			}
			buildContlCond(&d.And[j], ctlif, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
		}
		if d.Or != nil {
			Contl.OrCif = newCtlif()
			buildContlCond(d.Or, Contl.OrCif, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
		}

		if d.Valv != nil {
			buildValvControl(d.Valv, Compnt, Schdl, Simc, Wd, &vptr)
		}

		for j := range d.Sets {
			set := &d.Sets[j]
			var err error

			// `LOAD` が書かれていれば負荷計算機器の設定値、
			// 書かれていなければ通常のシステム変数への代入。
			var load *ControlSWType
			if set.Load != nil {
				load = resolveContlLoad(set.Load, Schdl, &HCload)
			}

			if load != nil {
				vptr, err = loadptr(contlLoadComp(set.LoadComp, Compnt), load, set.Lft, Compnt)
			} else {
				vptr, vpath, err = ctlvptr(set.Lft, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
			}

			if err == nil {
				cst.Type = vptr.Type
				cst.PathType = vpath.Type
				cst.Path = vpath.Ptr
				// ctlvptr が名前解決に失敗した場合は C版同様 nil を代入する
				// (buildContlCond 参照)。
				if cst.Type == VAL_CTYPE {
					cst.Lft.V, _ = vptr.Ptr.(*float64)
				} else {
					cst.Lft.S, _ = vptr.Ptr.(*ControlSWType)
				}
				err = ctlrgtptr(set.Rgt, &cst.Rgt, Simc, Compnt, Mpath, Wd, Exsf, Schdl, cst.Type)
			}

			if err != nil {
				Eprint("<Contrldata>", fmt.Sprintf("%s = %s", set.Lft, set.Rgt))
				// エラーがあった場合、Cstをnilにする
				// これにより、Contlschdlrでif Contl.Cst != nilチェックを通過しない
				Contl.Cst = nil
			}
		}

		// TVALV のエントリは CONTL を作らない
		// (C版は `Contl--; Ctlst--;` でエントリを捨てる)。
		if d.Valv == nil {
			*Ct = append(*Ct, Contl)
			*Cs = append(*Cs, Contl.Cst)
		}
	}
}

// resolveContlLoad は `LOAD` 系トークンの DTO から負荷モードのポインタを作る。
// 名前解決に失敗したときは C版と同じく入力エラーを出して nil を返す
// (その設定式は通常のシステム変数への代入として扱われる)。
func resolveContlLoad(ld *ContlLoad, Schdl *SCHDL, hcload *ControlSWType) *ControlSWType {
	if ld.Switch == nil {
		// `LOAD` 単独 → 冷暖房負荷
		return hcload
	}

	sw := *ld.Switch

	// C版: strlen(s + 5) == 1 && *(s + 5) == HEATING_LOAD
	if len(sw) == 1 && ControlSWType(sw[0]) == HEATING_LOAD {
		load := new(ControlSWType)
		*load = HEATING_LOAD
		return load
	}
	if len(sw) == 1 && ControlSWType(sw[0]) == COOLING_LOAD {
		load := new(ControlSWType)
		*load = COOLING_LOAD
		return load
	}

	if i, iderr := idscw(sw, Schdl.Scw, ""); iderr == nil {
		return &Schdl.Isw[i]
	}

	// C版は入力トークンそのもの(`LOAD:H` など)を出す。DTO には生トークンが
	// 無いので `LOAD:` + 切替名で再構成する(dto_contl.go の注意書き参照)。
	Eprint("<Contrldata>", "LOAD:"+sw)
	return nil
}

// contlLoadComp は `-e <機器名>` の名前を COMPNT に解決する。
// C版は break せずに走査するので**最後に一致したもの**が残る。
func contlLoadComp(name string, Compnt []*COMPNT) *COMPNT {
	if name == "" {
		return nil
	}
	var loadcmp *COMPNT
	for _, cmp := range Compnt {
		if name == cmp.Name {
			loadcmp = cmp
		}
	}
	return loadcmp
}

/* ------------------------------------------------------ */

/*  制御条件式 (lft1 - lft2 ? rgt ) に関するポインター */

// ctifdecode は条件式の文字列を解釈して CTLIF を組み立てる。
//
// CONTL セクションからだけでなく、動的窓(動的カーテン)の判定式
// (`RMSRF.DynamicCode`, e79.go)からも呼ばれるため、文字列を受け取る
// 合成関数として残してある。
func ctifdecode(_s string, ctlif *CTLIF, Simc *SIMCONTL, Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) {
	buildContlCond(parseContlCond(_s), ctlif, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
}

// parseContlCond は条件式 `<左辺1>[-<左辺2>] <比較演算子> <右辺>` を
// 字句解釈して DTO を返す。名前解決は行わない(buildContlCond の担当)。
//
// C版は `sscanf(s, "%s %s %s", lft, op, rgt)` で分解するが、Go版は移植時から
// `strings.Split(_s, " ")` を使っており、3要素に満たないときは診断を出して
// 空の ContlCond を返す(C版は未初期化の op/rgt を読む)。
func parseContlCond(_s string) *ContlCond {
	s := strings.Split(_s, " ")
	if len(s) < 3 {
		fmt.Printf("CONTL if条件のパースエラー: '%s' (要素数=%d, 期待=3)\n", _s, len(s))
		return &ContlCond{}
	}

	c := &ContlCond{Lft1: s[0], Op: s[1], Rgt: s[2]}

	// C版: st = strchr(lft, '-'); *st = '\0'; st++;
	// → 左辺1は `-` の手前まで、左辺2は `-` の**直後**から。
	if st := strings.IndexRune(c.Lft1, '-'); st != -1 {
		lft2 := c.Lft1[st+1:]
		c.Lft1 = c.Lft1[:st]
		c.Lft2 = &lft2
	}

	return c
}

// isEmpty は「条件式を3要素に分解できなかった」ことを表すゼロ値かどうかを返す。
func (c *ContlCond) isEmpty() bool {
	return c.Lft1 == "" && c.Lft2 == nil && c.Op == "" && c.Rgt == ""
}

// contlCondString は条件式 DTO をテキスト表現に戻す。
// C版が診断メッセージに使う「括弧の中身」に対応する。
func contlCondString(c *ContlCond) string {
	lft := c.Lft1
	if c.Lft2 != nil {
		lft += "-" + *c.Lft2
	}
	return lft + " " + c.Op + " " + c.Rgt
}

// buildContlCond は条件式 DTO から CTLIF を組み立てる(名前解決を行う)。
func buildContlCond(c *ContlCond, ctlif *CTLIF, Simc *SIMCONTL, Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) {
	if c == nil || c.isEmpty() {
		// 分解できなかった条件式。CTLIF は既定値のまま(Type=' ' Op=' ' Nlft=0)。
		return
	}

	// 演算対象の変数 その1を設定
	vptr, _, _ := ctlvptr(c.Lft1, Simc, Compnt, Mpath, Wd, Exsf, Schdl)

	ctlif.Type = vptr.Type // 演算の種類を設定
	ctlif.Nlft = 1
	// C版は単なるポインタ代入で、ctlvptr が名前解決に失敗すると NULL が入る
	// （実行時 contrlif() は比較演算子 'E'/'N' 以外なら default: id=0 となり
	// NULL 参照しない）。型アサーションは Ptr==nil で panic するため
	// カンマOK形式で nil 代入を再現する。
	if vptr.Type == VAL_CTYPE {
		ctlif.Lft1.V, _ = vptr.Ptr.(*float64)
	} else {
		ctlif.Lft1.S, _ = vptr.Ptr.(*ControlSWType)
	}

	// 演算対象の変数 その2を設定
	if c.Lft2 != nil {
		vptr, _, _ = ctlvptr(*c.Lft2, Simc, Compnt, Mpath, Wd, Exsf, Schdl)

		if vptr.Type == VAL_CTYPE && ctlif.Type == vptr.Type {
			ctlif.Nlft = 2
			ctlif.Lft2.V, _ = vptr.Ptr.(*float64)
		} else {
			// C版は `Eprint("<ctifdecode>", st + 1)` と、`-` の直後(st)から
			// さらに1文字進めた位置を出力している(C版側の off-by-one)。
			// 出力を一致させるためそのまま再現する。
			name := *c.Lft2
			if len(name) > 0 {
				name = name[1:]
			}
			Eprint("<ctifdecode>", name)
		}
	}

	// 比較演算子 Op の設定
	err := 0
	switch c.Op {
	case ">":
		ctlif.Op = 'g'
	case ">=":
		ctlif.Op = 'G'
	case "<":
		ctlif.Op = 'l'
	case "<=":
		ctlif.Op = 'L'
	case "==":
		ctlif.Op = 'E'
	case "!=":
		ctlif.Op = 'N'
	default:
		err = 1
	}

	Errprint(err, "<ctifdecode>", contlCondString(c))

	ctlrgtptr(c.Rgt, &ctlif.Rgt, Simc, Compnt, Mpath, Wd, Exsf, Schdl, ctlif.Type)
}

/* ------------------------------------------------------ */

/*  条件式、設定式の右辺（定数、またはスケジュール設定値のポインター） */

func ctlrgtptr(s string, rgt *CTLTYP, Simc *SIMCONTL, Compnt []*COMPNT, Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL, _type VPtrType) error {
	var vptr VPTR
	var err error

	if _type == VAL_CTYPE && isstrdigit(s) {
		var v float64
		v, err = strconv.ParseFloat(s, 64)
		if err == nil {
			rgt.V = CreateConstantValuePointer(v)
		}
	} else {
		switch s {
		case "OFF":
			rgt.S = new(ControlSWType)
			*rgt.S = OFF_SW
		case "ON":
			rgt.S = new(ControlSWType)
			*rgt.S = ON_SW
		case "COOL":
			rgt.S = new(ControlSWType)
			*rgt.S = COOLING_SW
		case "HEAT":
			rgt.S = new(ControlSWType)
			*rgt.S = HEATING_SW
		default:
			if _type == SW_CTYPE && strings.HasPrefix(s, "'") && len(s) > 2 {
				rgt.S = new(ControlSWType)
				*rgt.S = ControlSWType(s[1])
			} else {
				vptr, _, err = ctlvptr(s, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
				if _type == vptr.Type {
					// C版:
					//   if (type == VAL_CTYPE) rgt->v = (double *)vptr.ptr;
					//   else                   rgt->s = (char *)vptr.ptr;
					// も単なるポインタ代入で、ctlvptr が失敗していれば NULL が入る。
					// カンマOK形式で nil 代入を再現する（ctifdecode 同様）。
					if _type == VAL_CTYPE {
						rgt.V, _ = vptr.Ptr.(*float64)
					} else {
						rgt.S, _ = vptr.Ptr.(*ControlSWType)
					}
				} else {
					err = errors.New("Generated pointer type is not expected")
				}
			}
		}
	}

	// C版 escntllb_s.c の末尾は `Errprint(err, "<ctlrgtptr>", s)`。
	// ctlvptr と同じく移植時にコメントアウトされていたので C版に合わせる。
	if err != nil {
		Errprint(1, "<ctlrgtptr>", s)
	}

	return err
}

func NewCONTL() *CONTL {
	contl := new(CONTL)
	contl.Lgv = 0
	contl.Type = ' '
	contl.Cif = nil
	contl.AndCif = nil
	contl.AndAndCif = nil
	contl.OrCif = nil
	contl.Cst = nil
	return contl
}

func NewCTLST() *CTLST {
	ctlst := new(CTLST)
	ctlst.Type = ' '
	ctlst.PathType = ' '
	ctlst.Path = nil
	return ctlst
}

func NewCTLIF() *CTLIF {
	ctlif := new(CTLIF)
	ctlif.Type = ' '
	ctlif.Op = ' '
	ctlif.Nlft = 0
	return ctlif
}
