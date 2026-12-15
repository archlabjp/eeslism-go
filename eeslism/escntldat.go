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
//
// C版 escntldat.c は `fscanf(fi, " (%[^)])", s)` で「`(` をリテラル消費し
// `)` の手前まで丸ごと取得」しているので、括弧の内側の空白は
// **そのまま文字列に残る**(`( A > B )` なら `" A > B "`)。
// Go版はトークン列から組み立て直すため空白の数は一致しないが、
// 後段の parseContlCond が C版の `sscanf("%s %s %s")` と同じく
// 空白の数・位置に依存しないので等価になる。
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
//	parseContl  : CONTL セクションのトークン列 → ContlInput (DTO)
//	liftedContl : DTO → Building(名前は未解決の "?名前")
//	buildContl  : Building → []*CONTL / []*CTLIF / []*CTLST
//
// buildContl は SYSCMP(`Compnt`)・SYSPTH(`Mpath`)・SCHNM/SCHTB(`Schdl`)・
// EXSRF(`Exsf`)を名前解決に使うため、**これらのセクションを読み終えた後**でしか
// 呼べない。名前解決の一覧は dto_contl.go の表を参照。
func Contrldata(fi *EeTokens, Ct *[]*CONTL, Ci *[]*CTLIF,
	Cs *[]*CTLST,
	Simc *SIMCONTL, Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) {
	buildContl(liftedContl(parseContl(fi, Simc.msg())), Ct, Ci, Cs, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
}

// parseContl は CONTL セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、機器・経路・スケジュール・方位面の名前解決は
// 一切行わない(buildContl の担当)。
//
// `LOAD` と `-e` は「次の設定式(`=`)をどう解釈するか」を決める字句状態なので
// parse の責務とし、設定式ごとに `ContlSet.Load` / `.LoadComp` として貼り付ける
// (doc/library_api_design.md の carry-open 3分類のうち「カーソル」に相当)。
func parseContl(fi *EeTokens, ferr msgOut) *ContlInput {
	in := new(ContlInput)
	var lines []int // 各制御の元の行(先頭の語の行。Building の位置)

	for fi.IsEnd() == false {
		s := fi.GetToken()
		if s == "\n" {
			continue
		}
		if len(s) == 0 || s[0] == '*' {
			break
		}
		line := fi.prevLine()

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
				if pendingLoad == nil {
					// `LOAD` の無い `-e`(C版は負荷計算の機器名として覚えるが使わない)
					inputErrorExit(ferr, "<Contrldata>", "-e: -e <機器名> は LOAD の後ろにだけ書けます", 1)
				}
				pendingLoadComp = fi.GetToken()
				if pendingLoadComp == "" || pendingLoadComp == ";" || strings.ContainsRune(pendingLoadComp, '=') {
					inputErrorExit(ferr, "<Contrldata>", "LOAD -e "+pendingLoadComp+": -e の後ろに負荷計算をする機器の名前を書いてください", 1)
				}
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
				d.Valv = parseValvControl(fi, ferr)
			case s == "\n":
				// 行区切り(C版の fscanf では空白)
			default:
				// C版は警告を出して読み捨てる。Go 版は入力エラー。
				inputErrorExit(ferr, "<Contrldata>", s+": CONTL に書けない語です(if・AND・OR・LOAD・-e・TVALV・<変数>=<値> のどれか)", 1)
			}

			s = fi.GetToken()
			if len(s) == 0 || s[0] == ';' {
				break
			}
		}
		if pendingLoad != nil {
			// `LOAD` の後ろに設定式 `<変数>=<値>` が無い(C版は LOAD を黙って捨てる)
			inputErrorExit(ferr, "<Contrldata>", "LOAD: LOAD の後ろに負荷計算の設定式 <機器名>_<変数>=<値> がありません", 1)
		}

		in.Controls = append(in.Controls, d)
		lines = append(lines, line)
	}

	markLines(fi, in.Controls, lines)
	return in
}

// errContlNotAssignable は CONTL の左辺が名前としては解決できたが、
// 代入先として許されない変数(VPTR.Assignable=false)だったことを表す。
var errContlNotAssignable = errors.New("CONTL: left-hand side is not assignable")

// buildContl は Building の制御(Controls)から内部モデル(`Ct`/`Ci`/`Cs`)を構築する。
//
// テキスト経路(Contrldata・buildModel。CONTL の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。制御(Control)の型付きの値を直接読み、参照(変数・要素・
// 切替スケジュール)だけを名前に戻して(b.refs()。lower と同じ規則)C版と同じ規則で名前を内部モデルに引く。
// 条件式は名前の形の ContlCond(ctifdecode が条件式の文字列から作るものと同じ)にして buildContlCond に渡す。
// ここで行うこと:
//   - 条件式・設定式の左右辺の名前解決(dto_contl.go の表を参照)
//   - `LOAD` の負荷モード決定と、負荷計算を行う機器への結線(loadptr)
//   - 左辺が代入できる変数(VPTR.Assignable)かの検査(C版には無い)
//   - `TVALV` の温調弁設定(buildValvControl)
//
// C 版は1エントリを記述順に処理するが、Control は節の種類ごとにフィールドを持つため
// 「条件節 → TVALV → 設定式」の固定順で処理する。名前解決に副作用の依存は無く、
// 変わるのは診断メッセージの出力順だけ(WINDOW/SUNBRK 段で確認済みの規範)。
func buildContl(b *Building, Ct *[]*CONTL, Ci *[]*CTLIF,
	Cs *[]*CTLST,
	Simc *SIMCONTL, Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) {

	// C版はグローバル変数 HCload のアドレスを全エントリで共有する。
	// 値は書き換えられないので共有しても実害は無いが、挙動を合わせておく。
	HCload := HEATCOOL_LOAD

	*Ct = make([]*CONTL, 0)
	*Cs = make([]*CTLST, 0)
	*Ci = make([]*CTLIF, 0)

	refs := b.refs()
	for _, c := range b.Controls.items {

		vptr, vpath := VPTR{}, CTLPATH{}
		VPTRinit(&vptr)
		vpath.Type = ' ' // C版 VPTRinit(&vpath)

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

		if c.If != nil {
			Contl.Cif = newCtlif()
			cond := refs.cond(c.If)
			buildContlCond(&cond, Contl.Cif, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
		}
		for j := range c.And {
			ctlif := newCtlif()
			if Contl.AndCif == nil {
				Contl.AndCif = ctlif
			} else {
				Contl.AndAndCif = ctlif
			}
			cond := refs.cond(&c.And[j])
			buildContlCond(&cond, ctlif, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
		}
		if c.Or != nil {
			Contl.OrCif = newCtlif()
			cond := refs.cond(c.Or)
			buildContlCond(&cond, Contl.OrCif, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
		}

		if v := c.Valve; v != nil {
			buildValvControl(refs.elementName(v.Valve), refs.varNamePtr(v.Init), refs.varNamePtr(v.Tout),
				Compnt, Schdl, Simc, Wd, &vptr)
		}

		for _, set := range c.Settings {
			lft, rgt := refs.varName(set.Left), refs.varName(set.Right)
			var err error

			// `LOAD` が書かれていれば負荷計算機器の設定値、
			// 書かれていなければ通常のシステム変数への代入。
			var load *ControlSWType
			if set.Load != nil {
				load = resolveContlLoad(refs.loadSwitchName(set.Load), Schdl, &HCload, Simc.msg())
			}

			if load != nil {
				vptr, err = loadptr(contlLoadComp(refs.elementName(set.LoadElement), Compnt), load, lft, Compnt, Simc.msg())
			} else {
				vptr, vpath, err = ctlvptr(lft, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
			}

			// 【C版との意図的な相違】左辺(代入先)は制御用の設定値・切替状態
			// (VPTR.Assignable、一覧は control.go の CTLST)に限る。
			// C版は名前が解決できれば何にでも代入するが、
			//   - スケジュール現在値・気象値・室温や出口温度などの計算状態に書くと、
			//     入力値や物理計算の結果を黙って上書きして計算を壊す
			//   - スケジュール現在値は同じ時刻に既に読んだモデル(窓・換気等)と
			//     後で読むモデルとで値が食い違う
			//   - 蓄熱槽 Tssold・デシカント *old 等の前時刻値に書くと状態そのものが壊れる
			// ため、名前は解決できても代入先として不適切なものは構築時エラーにする。
			// 扱いは名前が解決できないときと同じ(`<Contrldata>` を出して
			// Contl.Cst=nil、計算は続行)。条件式・右辺(読む側)は従来どおり何でも可。
			if err == nil && !vptr.Assignable {
				inputErrorExit(Simc.msg(), "<Contrldata>", fmt.Sprintf(" %s は制御で代入できない変数です"+
					"(代入できるのは 経路の切替 <経路名>[_control]、機器の運転切替 <機器名>[_control]、"+
					"冷暖切替 <機器名>_chmode、弁開度 <弁名>[_value]、"+
					"LOAD 指定時の負荷計算設定値 <機器名>_Tout 等 だけ)", lft), 1)
			}

			// 名前が解決できない側(メッセージ用)
			badSide := "左辺 " + lft
			if err == nil {
				badSide = "右辺 " + rgt
				cst.Type = vptr.Type
				cst.Path = vpath
				// ctlvptr が名前解決に失敗した場合は C版同様 nil を代入する
				// (buildContlCond 参照)。
				if cst.Type == VAL_CTYPE {
					cst.Lft.V = vptr.V
				} else {
					cst.Lft.S = vptr.S
				}
				err = ctlrgtptr(rgt, &cst.Rgt, Simc, Compnt, Mpath, Wd, Exsf, Schdl, cst.Type)
			}

			if err != nil {
				// 左辺・右辺の名前が解決できない。C版は `<Contrldata>  左辺 = 右辺` を出して
				// その設定式を未初期化のまま続行する(実行時に NULL 参照で落ちることがある)。
				// Go 版は入力エラー(C版と同じく先頭に空白を入れる)。
				inputErrorExit(Simc.msg(), "<Contrldata>", fmt.Sprintf(" %s = %s: 設定式の名前が解決できません(%s)", lft, rgt, badSide), 1)
			}
		}

		// TVALV のエントリは CONTL を作らない
		// (C版は `Contl--; Ctlst--;` でエントリを捨てる)。
		if c.Valve == nil {
			*Ct = append(*Ct, Contl)
			*Cs = append(*Cs, Contl.Cst)
		}
	}
}

// resolveContlLoad は `LOAD` の負荷モード(`LOAD:` の後ろの切替スケジュール名・モード文字。
// nil は `LOAD` 単独)から負荷モードのポインタを作る。
// 名前解決に失敗したときは C版と同じく入力エラーを出して nil を返す
// (その設定式は通常のシステム変数への代入として扱われる)。
func resolveContlLoad(swName *string, Schdl *SCHDL, hcload *ControlSWType, ferr msgOut) *ControlSWType {
	if swName == nil {
		// `LOAD` 単独 → 冷暖房負荷
		return hcload
	}

	sw := *swName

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

	if i, iderr := idscw(sw, Schdl.Scw, "", ferr); iderr == nil {
		return &Schdl.Isw[i]
	}

	// C版は入力トークンそのもの(`LOAD:H` など)を出し、通常の代入として続行する。
	// Building には生トークンが無いので `LOAD:` + 切替名で再構成する(dto_contl.go の注意書き参照)。
	// Go 版は入力エラー。
	inputErrorExit(ferr, "<Contrldata>", "LOAD:"+sw+": H・C でも切替スケジュールの名前でもありません", 1)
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
// C版は `sscanf(s, "%s %s %s", lft, op, rgt)` で分解する。`%s` は空白を
// 読み飛ばすので**空白の数・位置に依存しない**。`strings.Fields` がこれと
// 等価(旧実装の `strings.Split(_s, " ")` は `( A > B )` のように括弧の内側に
// 空白があると空要素が入って1つずつずれ、条件式がサイレントに死んでいた)。
//
// C版は `sscanf` の戻り値を検査しないので、3要素に分解できない入力
// (`if (A>B)` のように空白が無い場合)では op/rgt が未初期化のまま残る。
// C版バイナリ(open_eeslism/build/eeslism)で実測すると未初期化バッファは
// 0 埋めで、空文字列として扱われた挙動と完全に一致した:
//
//	if (Bogus_Zz>50)  →  xxx <kynameptr> xxx Bogus_Zz>50
//	                     xxx <ctlvptr>   xxx Bogus_Zz>50
//	                     xxx <ctifdecode> xxx Bogus_Zz>50
//	                     xxx <kynameptr> xxx     ← rgt = ""
//	                     xxx <ctlvptr>   xxx
//	                     xxx <ctlrgtptr> xxx
//
// そこで足りない要素は空文字列にして、C版と同じ関数を同じ引数で呼ばせる。
// 演算子が空文字列だと CTLIF.Op は ' ' のままになり、条件は常に不成立
// (C版と同じ)。
//
// 完全に空(空白のみ)の条件式だけはゼロ値の ContlCond を返し、
// buildContlCond が何もしない(`isEmpty` 参照)。
func parseContlCond(_s string) *ContlCond {
	s := strings.Fields(_s)
	if len(s) == 0 {
		return &ContlCond{}
	}

	c := &ContlCond{Lft1: s[0]}
	if len(s) > 1 {
		c.Op = s[1]
	}
	if len(s) > 2 {
		c.Rgt = s[2]
	}

	// C版: st = strchr(lft, '-'); *st = '\0'; st++;
	// → 左辺1は `-` の手前まで、左辺2は `-` の**直後**から。
	if st := strings.IndexRune(c.Lft1, '-'); st != -1 {
		lft2 := c.Lft1[st+1:]
		c.Lft1 = c.Lft1[:st]
		c.Lft2 = &lft2
	}

	return c
}

// isEmpty は「条件式が空だった(トークンが1つも無い)」ことを表す
// ゼロ値かどうかを返す。
func (c *ContlCond) isEmpty() bool {
	return c.Lft1 == "" && c.Lft2 == nil && c.Op == "" && c.Rgt == ""
}

// contlCondString は条件式 DTO をテキスト表現に戻す。
// C版が診断メッセージ `Errprint(err, "<ctifdecode>", s)` に使う
// 「括弧の中身」に対応する。
//
// 空の要素(3要素に分解できなかったときの op/rgt)は連結しない。
// C版が出すのは分解前の生文字列なので、`if (A>B)` なら `A>B`、
// `if (A >B)` なら `A >B` となり、これと一致する。
// (括弧の内側に空白がある場合の空白の数までは一致しない。C版の前処理
// Eespre はトークンを2個の空白で連結するので、そもそも入力どおりでもない。)
func contlCondString(c *ContlCond) string {
	lft := c.Lft1
	if c.Lft2 != nil {
		lft += "-" + *c.Lft2
	}
	parts := []string{lft}
	if c.Op != "" {
		parts = append(parts, c.Op)
	}
	if c.Rgt != "" {
		parts = append(parts, c.Rgt)
	}
	return strings.Join(parts, " ")
}

// buildContlCond は条件式 DTO から CTLIF を組み立てる(名前解決を行う)。
func buildContlCond(c *ContlCond, ctlif *CTLIF, Simc *SIMCONTL, Compnt []*COMPNT,
	Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL) {
	if c == nil || c.isEmpty() {
		// 分解できなかった条件式。CTLIF は既定値のまま(Type=' ' Op=' ' Nlft=0)。
		return
	}

	// 演算対象の変数 その1を設定
	vptr, _, err1 := ctlvptr(c.Lft1, Simc, Compnt, Mpath, Wd, Exsf, Schdl)
	if err1 != nil {
		// C版は NULL を入れたまま続行し、条件は常に不成立になる。Go 版は入力エラー。
		inputErrorExit(Simc.msg(), "<ctifdecode>", fmt.Sprintf("%s: 条件式の左辺 %s の名前が解決できません", contlCondString(c), c.Lft1), 1)
	}

	ctlif.Type = vptr.Type // 演算の種類を設定
	ctlif.Nlft = 1
	// C版は単なるポインタ代入で、ctlvptr が名前解決に失敗すると NULL が入る
	// （実行時 contrlif() は比較演算子 'E'/'N' 以外なら default: id=0 となり
	// NULL 参照しない）。失敗時は VPTR.V / VPTR.S が nil のままなので
	// そのまま代入すれば同じ nil 代入になる。
	if vptr.Type == VAL_CTYPE {
		ctlif.Lft1.V = vptr.V
	} else {
		ctlif.Lft1.S = vptr.S
	}

	// 演算対象の変数 その2を設定
	if c.Lft2 != nil {
		var err2 error
		vptr, _, err2 = ctlvptr(*c.Lft2, Simc, Compnt, Mpath, Wd, Exsf, Schdl)

		if err2 == nil && vptr.Type == VAL_CTYPE && ctlif.Type == vptr.Type {
			ctlif.Nlft = 2
			ctlif.Lft2.V = vptr.V
		} else {
			// C版は `Eprint("<ctifdecode>", st + 1)` と1文字ずれた位置を出して続行する
			// (左辺は1項だけの比較になる)。Go 版は入力エラー。
			inputErrorExit(Simc.msg(), "<ctifdecode>", fmt.Sprintf("%s: 条件式の左辺2 %s の名前が解決できないか、数値の変数ではありません", contlCondString(c), *c.Lft2), 1)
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

	if err != 0 {
		// C版は警告を出して比較演算子 ' ' のまま続行し、条件は常に不成立になる。Go 版は入力エラー。
		inputErrorExit(Simc.msg(), "<ctifdecode>", fmt.Sprintf("%s: 比較演算子 %q は使えません(> >= < <= == != のどれか。前後に空白が要ります)", contlCondString(c), c.Op), 1)
	}

	if ctlrgtptr(c.Rgt, &ctlif.Rgt, Simc, Compnt, Mpath, Wd, Exsf, Schdl, ctlif.Type) != nil {
		// C版は NULL を入れたまま続行する。Go 版は入力エラー。
		inputErrorExit(Simc.msg(), "<ctifdecode>", fmt.Sprintf("%s: 条件式の右辺 %s が解決できません", contlCondString(c), c.Rgt), 1)
	}
}

/* ------------------------------------------------------ */

/*  条件式、設定式の右辺（定数、またはスケジュール設定値のポインター） */

func ctlrgtptr(s string, rgt *CTLTYP, Simc *SIMCONTL, Compnt []*COMPNT, Mpath []*MPATH, Wd *WDAT, Exsf *EXSFS, Schdl *SCHDL, _type VPtrType) error {
	var vptr VPTR
	var err error

	if _type == VAL_CTYPE && isstrdigit(s) {
		// C版: `*rgt->v = atof(s); err = 0;`
		//
		// isstrdigit は `0-9 . + -` だけで構成された文字列に真を返すので
		// `""` `"."` `"1.2.3"` `"5-3"` も通る。C の atof はそれらを
		// 「先頭から数値として読める範囲」で解釈し(読めなければ 0.0)、
		// **エラーにはしない**。strconv.ParseFloat は空文字列や `1.2.3` で
		// エラーになるので、C の atof と同じ意味論の cAtof を使う。
		//
		// 実測: C版で `LOAD -e Boiler Boiler_Tout= ;` は診断を出さず
		// `Boiler_Tout=0` と 1 バイトも違わない出力になる。
		// C版は atof で読める先頭部分だけを使う(`1.2.3` は 1.2、`` は 0)。Go 版は数として
		// 正しくない書き方を入力エラーにする(呼び出し側がメッセージを出す)。
		if _, perr := strconv.ParseFloat(s, 64); perr != nil {
			return perr
		}
		rgt.V = CreateConstantValuePointer(cAtof(s))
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
					// 失敗時は V / S が nil のまま代入される（ctifdecode 同様）。
					if _type == VAL_CTYPE {
						rgt.V = vptr.V
					} else {
						rgt.S = vptr.S
					}
				} else {
					err = errors.New("Generated pointer type is not expected")
				}
			}
		}
	}

	// C版 escntllb_s.c の末尾は `Errprint(err, "<ctlrgtptr>", s)`。Go 版は右辺が解決できないと
	// 呼び出し側(buildContl・buildContlCond)が必ず入力エラーで止めて、どの設定式・条件式の
	// 右辺かを示すメッセージを出すので、ここでは出さない。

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
	ctlst.Path = CTLPATH{Type: ' '}
	return ctlst
}

func NewCTLIF() *CTLIF {
	ctlif := new(CTLIF)
	ctlif.Type = ' '
	ctlif.Op = ' '
	ctlif.Nlft = 0
	return ctlif
}
