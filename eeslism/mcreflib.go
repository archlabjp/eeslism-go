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

/*   mc_reflib.c                     */

package eeslism

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// 圧縮式冷凍機定格特性入力
// reflist.efl ファイルから読み取ります。
//
// 戻り値は DTO(RefCompressorSpec のリスト)で、buildEqcat に値として渡される
// (doc/library_api_design.md「カタログ(外部ファイル)も DTO にできる形にする」)。
// ファイルが無い場合は空リストを返すので、`EqcatInput.Compressors` に
// 圧縮機特性を直接書けばファイル無しでも REFA を定義できる。
func Refcmpdat(efl_path string, ferr *os.File) []RefCompressorSpec {
	reflistPath := filepath.Join(efl_path, "reflist.efl")
	frf, err := os.Open(reflistPath)
	if err != nil {
		Eprint(ferr, " file ", "reflist.efl")
		// ファイルが見つからない場合は空のスライスを返す
		return make([]RefCompressorSpec, 0)
	}
	defer frf.Close()

	return parseReflist(frf)
}

// parseReflist は reflist.efl の内容を解釈して圧縮機特性カタログの DTO を返す。
//
// 1件は 19 個のトークン
// `<name> <cname> e0..e3 d0..d3 w0..w3 Teo0 Teo1 Tco0 Tco1 Meff` からなり、
// `*` で終わる。`!` で始まる行はコメント。
func parseReflist(frf io.Reader) []RefCompressorSpec {
	Rfcmp := make([]RefCompressorSpec, 0)

	// ファイル全体を読み込んでトークンに分割（C版のfscanfと同様の動作）
	scanner := bufio.NewScanner(frf)
	var allTokens []string
	for scanner.Scan() {
		line := scanner.Text()
		// コメント行をスキップ
		if strings.HasPrefix(strings.TrimSpace(line), "!") {
			continue
		}
		fields := strings.Fields(line)
		allTokens = append(allTokens, fields...)
	}

	// トークンを順番に処理
	idx := 0
	for idx < len(allTokens) {
		// '*' で終了
		if allTokens[idx] == "*" {
			break
		}

		// 19トークン必要: name, cname, e[0-3], d[0-3], w[0-3], Teo[0-1], Tco[0-1], Meff
		if idx+19 > len(allTokens) {
			break
		}

		var rfcmp RefCompressorSpec
		rfcmp.Name = allTokens[idx]
		idx++
		rfcmp.Type = allTokens[idx]
		idx++
		for i := 0; i < 4; i++ {
			rfcmp.E[i], _ = readFloat(allTokens[idx])
			idx++
		}
		for i := 0; i < 4; i++ {
			rfcmp.D[i], _ = readFloat(allTokens[idx])
			idx++
		}
		for i := 0; i < 4; i++ {
			rfcmp.W[i], _ = readFloat(allTokens[idx])
			idx++
		}
		rfcmp.TeoRange[0], _ = readFloat(allTokens[idx])
		idx++
		rfcmp.TeoRange[1], _ = readFloat(allTokens[idx])
		idx++
		rfcmp.TcoRange[0], _ = readFloat(allTokens[idx])
		idx++
		rfcmp.TcoRange[1], _ = readFloat(allTokens[idx])
		idx++
		rfcmp.MotorEff, _ = readFloat(allTokens[idx])
		idx++

		Rfcmp = append(Rfcmp, rfcmp)
	}

	return Rfcmp
}

// buildRefCompressors は圧縮機特性カタログの DTO から内部モデル RFCMP を作る。
//
// DTO 内蔵のカタログ(embedded)を先に置くので、同じ cname があれば
// そちらが先に見つかる(WALL の材料カタログと同じ優先順位)。
func buildRefCompressors(embedded, catalog []RefCompressorSpec) []*RFCMP {
	list := make([]*RFCMP, 0, len(embedded)+len(catalog))
	for _, specs := range [][]RefCompressorSpec{embedded, catalog} {
		for i := range specs {
			s := &specs[i]
			rf := NewRFCMP()
			rf.name = s.Name
			rf.cname = s.Type
			rf.e = s.E
			rf.d = s.D
			rf.w = s.W
			rf.Teo = s.TeoRange
			rf.Tco = s.TcoRange
			rf.Meff = s.MotorEff
			list = append(list, rf)
		}
	}
	return list
}

func NewRFCMP() *RFCMP {
	Rf := new(RFCMP)
	Rf.cname = ""
	for j := 0; j < 4; j++ {
		Rf.d[j] = 0.0
		Rf.e[j] = 0.0
		Rf.w[j] = 0.0
	}
	Rf.Meff = 0.0
	Rf.name = ""
	for j := 0; j < 2; j++ {
		Rf.Tco[j] = 0.0
		Rf.Teo[j] = 0.0
	}
	return Rf
}

/* ----------------------------------- */

/*  冷凍機の蒸発温度と冷凍能力の一次式の係数  */

func Compca(e, d *[4]float64, EGex float64, Teo [2]float64, Ta float64, Ho, He *float64) {
	var Tc, Te float64
	var Qo [2]float64

	for i := 0; i < 2; i++ {
		Te = Teo[i]
		Tc = (d[0] + d[1]*Te + EGex*Ta) / (EGex - d[2] - d[3]*Te)
		Qo[i] = e[0] + e[1]*Te + (e[2]+e[3]*Te)*Tc
	}
	*He = (Qo[0] - Qo[1]) / (Teo[1] - Teo[0])
	*Ho = Qo[0] + *He*Teo[0]
}

/* ------------------------------------------------------------ */

/*  ヒ－トポンプの凝縮温度と冷凍能力の一次式の係数  */

func Compha(e, d *[4]float64, EGex float64, Tco [2]float64, Ta float64, Ho, He *float64) {
	var Tc, Te float64
	var Qo [2]float64

	for i := 0; i < 2; i++ {
		Tc = Tco[i]
		Te = (e[0] + e[2]*Tc + EGex*Ta) / (EGex - e[1] - e[3]*Tc)
		Qo[i] = d[0] + d[2]*Tc + (d[1]+d[3]*Tc)*Te
	}
	*He = (Qo[0] - Qo[1]) / (Tco[1] - Tco[0])
	*Ho = Qo[0] + *He*Tco[0]
}

/* --------------------------------------- */

/*  冷凍機／ヒ－トポンプの軸動力の計算　　 */

func Refpow(Rf *REFA, QP float64) float64 {
	var W, Te, Tc float64
	if mathAbs(QP) > 1.0 {
		switch Rf.Chmode {
		case COOLING_SW:
			Te = QP/(Rf.Cat.cool.eo*Rf.cG) + Rf.Tin
			Tc = (QP - Rf.c_e[0] - Rf.c_e[1]*Te) / (Rf.c_e[2] + Rf.c_e[3]*Te)
			W = Rf.c_w[0] + Rf.c_w[1]*Te + Rf.c_w[2]*Tc + Rf.c_w[3]*Te*Tc
		case HEATING_SW:
			Tc = QP/(Rf.Cat.heat.eo*Rf.cG) + Rf.Tin
			Te = (QP - Rf.h_d[0] - Rf.h_d[2]*Tc) / (Rf.h_d[1] + Rf.h_d[3]*Tc)
			W = Rf.h_w[0] + Rf.h_w[1]*Te + Rf.h_w[2]*Tc + Rf.h_w[3]*Te*Tc
		}

		Rf.Te = Te
		Rf.Tc = Tc
	} else {
		W = 0.0
	}

	return W
}
