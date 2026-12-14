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

/*  hcload.c  */

/*  空調負荷仮想機器  */

package eeslism

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

/* ------------------------------------------ */

/*  コイル出口空気温湿度に関する変数割当  */

func Hclelm(Hcload []*HCLOAD) {
	for _, hc := range Hcload {
		// 湿りコイルの場合
		if hc.Wet {
			// 空気温度出口の計算式
			eo := hc.Cmp.Elouts[0]
			// elo:空気湿度出口の計算式
			elo := hc.Cmp.Elouts[1]
			// elini:空気湿度出口の要素方程式の2つ目の変数
			elini := elo.Elins[1]
			// 空気絶対湿度の要素方程式の2つ目の変数にupo、upvに空気出口をつなげる
			elini.Upo = eo
			elini.Upv = eo
		}

		if hc.Type == 'W' {
			eo := hc.Cmp.Elouts[0]
			elo := hc.Cmp.Elouts[2]
			elini := elo.Elins[1]
			elin := elo.Elins[3]

			elini.Upo = eo.Elins[0].Upo
			elini.Upv = eo.Elins[0].Upo
			elin.Upo = eo
			elin.Upv = eo

			eo = hc.Cmp.Elouts[1]
			elini = elo.Elins[2]
			elin = elo.Elins[4]

			elini.Upo = eo.Elins[0].Upo
			elini.Upv = eo.Elins[0].Upo
			elin.Upo = eo
			elin.Upv = eo
		}
	}
}

/* -------------------------------------------------- */

/* ルームエアコン（事業主基準モデル）機器仕様の入力処理 */

func rmacdat(Hcld *HCLOAD, ferr msgOut) {
	const (
		ERRFMT = "%s (rmacdat)"
		SCHAR  = 256
	)
	Hcld.Qhmax = FNAN
	Hcld.Qh = FNAN
	Hcld.COPc = FNAN
	Hcld.COPh = FNAN
	Hcld.Qcmax = 999.0
	Hcld.Qc = 999.0

	parseFloat := func(value string) (float64, error) {
		return strconv.ParseFloat(value, 64)
	}

	// `-V <キー>=<値> … *` のトークンを順に読み、"*" を含むトークンで終了する。
	// 改行トークン("\n")は読み飛ばすが、先頭が改行トークンの場合は何も読まない
	// (旧実装は空白連結した文字列を fmt.Sscanf で読んでおり、先頭の改行でのみ失敗していた)。
	for i, s := range Hcld.Cmp.tparmTokens() {
		if s == "\n" {
			if i == 0 {
				break
			}
			continue
		}
		if strings.Contains(s, "*") {
			break
		}

		var err error
		keyValue := strings.SplitN(string(s), "=", 2)
		if len(keyValue) != 2 {
			// C版は表示して読み捨てる。Go 版は入力エラー
			hcldVparmError(ferr, "<rmacdat>", Hcld, s, "`キー=値` の形ではありません")
		}

		key, value := keyValue[0], keyValue[1]
		switch key {
		case "Qc":
			if Hcld.Qc, err = parseFloat(value); err != nil {
				// C版は atof で黙って 0 にする
				hcldVparmError(ferr, "<rmacdat>", Hcld, s, "値が数値ではありません")
			}
		case "Qcmax":
			if Hcld.Qcmax, err = parseFloat(value); err != nil {
				// C版は atof で黙って 0 にする
				hcldVparmError(ferr, "<rmacdat>", Hcld, s, "値が数値ではありません")
			}
		case "Qh":
			if Hcld.Qh, err = parseFloat(value); err != nil {
				// C版は atof で黙って 0 にする
				hcldVparmError(ferr, "<rmacdat>", Hcld, s, "値が数値ではありません")
			}
		case "Qhmax":
			if Hcld.Qhmax, err = parseFloat(value); err != nil {
				// C版は atof で黙って 0 にする
				hcldVparmError(ferr, "<rmacdat>", Hcld, s, "値が数値ではありません")
			}
		case "COPc":
			if Hcld.COPc, err = parseFloat(value); err != nil {
				// C版は atof で黙って 0 にする
				hcldVparmError(ferr, "<rmacdat>", Hcld, s, "値が数値ではありません")
			}
		case "COPh":
			if Hcld.COPh, err = parseFloat(value); err != nil {
				// C版は atof で黙って 0 にする
				hcldVparmError(ferr, "<rmacdat>", Hcld, s, "値が数値ではありません")
			}
		default:
			// C版は表示して読み捨てる。Go 版は入力エラー
			hcldVparmError(ferr, "<rmacdat>", Hcld, s,
				"不明なキーです(RMAC の -V に書けるのは Qc Qcmax Qh Qhmax COPc COPh。`-wet` などのオプションは -V より前に書きます)")
		}
	}

	if Hcld.Qc < 0.0 {
		Hcld.rc = Hcld.Qcmax / Hcld.Qc
		Hcld.Ec = -Hcld.Qc / Hcld.COPc
	}
	if Hcld.Qh > 0.0 {
		Hcld.rh = Hcld.Qhmax / Hcld.Qh
		Hcld.Eh = Hcld.Qh / Hcld.COPh
	}
}

// hcldVparmError は RMAC / RMACD の機器仕様 `-V … *` の誤りを入力エラー(終了コード 1)で止める
// (Go 独自の補助関数)。tok は問題のトークン、why は理由。
func hcldVparmError(ferr msgOut, key string, Hcld *HCLOAD, tok, why string) {
	inputErrorExit(ferr, key, fmt.Sprintf("%s -V の %s: %s", Hcld.Cmp.Name, tok, why), 1)
}

/* ルームエアコン（電中研モデル）機器仕様の入力処理 */

func rmacddat(Hcld *HCLOAD, ferr msgOut) {
	//Err := fmt.Sprintf(ERRFMT, "(rmacddat)")

	Hcld.Qcmax, Hcld.Qc, Hcld.Qcmin = 999.0, 999.0, 999.0
	Hcld.Ecmax, Hcld.Ec, Hcld.Ecmin, Hcld.Qh, Hcld.Qhmax, Hcld.Qhmin, Hcld.Ehmax, Hcld.Eh, Hcld.Ehmin = FNAN, FNAN, FNAN, FNAN, FNAN, FNAN, FNAN, FNAN, FNAN
	Hcld.Gi, Hcld.Go = FNAN, FNAN

	// `-V <キー>=<値> … *` のトークンを順に読む。
	// C 版 rmacddat と同じく `*` を含むトークンで終了する
	// (`while(sscanf(ss, "%s", s), strchr(s,'*') == NULL)`)。
	// 改行トークン("\n")は読み飛ばすが、先頭が改行トークンの場合は何も読まない
	// (旧実装は空白連結した文字列を fmt.Sscanf で読んでおり、先頭の改行でのみ失敗していた)。
	for i, s := range Hcld.Cmp.tparmTokens() {
		if s == "\n" {
			if i == 0 {
				break
			}
			continue
		}
		if strings.Contains(s, "*") {
			break
		}

		if st := strings.IndexByte(s, '='); st != -1 {
			key := s[:st]
			value := s[st+1:]

			var dst *float64
			switch key {
			case "Qc":
				dst = &Hcld.Qc
			case "Qcmax":
				dst = &Hcld.Qcmax
			case "Qcmin":
				dst = &Hcld.Qcmin
			case "Ec":
				dst = &Hcld.Ec
			case "Ecmax":
				dst = &Hcld.Ecmax
			case "Ecmin":
				dst = &Hcld.Ecmin
			case "Qh":
				dst = &Hcld.Qh
			case "Qhmax":
				dst = &Hcld.Qhmax
			case "Qhmin":
				dst = &Hcld.Qhmin
			case "Eh":
				dst = &Hcld.Eh
			case "Ehmax":
				dst = &Hcld.Ehmax
			case "Ehmin":
				dst = &Hcld.Ehmin
			case "Gi":
				dst = &Hcld.Gi
			case "Go":
				dst = &Hcld.Go
			default:
				// C版は表示して読み捨てる。Go 版は入力エラー
				hcldVparmError(ferr, "<rmacddat>", Hcld, s,
					"不明なキーです(RMACD の -V に書けるのは Qc Qcmax Qcmin Ec Ecmax Ecmin Qh Qhmax Qhmin Eh Ehmax Ehmin Gi Go。`-wet` などのオプションは -V より前に書きます)")
			}
			v, err := strconv.ParseFloat(value, 64)
			if err != nil {
				// C版は atof で黙って 0 にする。Go 版は入力エラー
				hcldVparmError(ferr, "<rmacddat>", Hcld, s, "値が数値ではありません")
			}
			*dst = v
		} else {
			// C版は表示して読み捨てる。Go 版は入力エラー
			hcldVparmError(ferr, "<rmacddat>", Hcld, s, "`キー=値` の形ではありません")
		}
	}

	// 機器固有値の計算
	if Hcld.Qc < 0.0 {
		Hcld.COPc = -Hcld.Qc / Hcld.Ec
		Hcld.COPcmax = -Hcld.Qcmax / Hcld.Ecmax
		Hcld.COPcmin = -Hcld.Qcmin / Hcld.Ecmin

		// JISにおける温湿度条件
		DBco := 35.0
		DBci := 27.0
		WBco := 24.0
		WBci := 19.0
		// 絶対湿度
		xco := FNXtw(DBco, WBco)
		xci := FNXtw(DBci, WBci)
		// 湿り比熱
		cao := Ca + Cv*xco
		cai := Ca + Cv*xci

		// 室内機、室外機熱交換器のバイパスファクタ
		Hcld.BFi = 0.2
		Hcld.BFo = 0.2

		// 理論効率の計算
		// 定格条件
		effthr := FNeffthc(DBco, DBci, xci, Hcld.Qc, Hcld.Ec, (1.0-Hcld.BFo)*Hcld.Go, (1.0-Hcld.BFi)*Hcld.Gi, cai, cao, ferr)
		// 最小能力
		effthmin := FNeffthc(DBco, DBci, xci, Hcld.Qcmin, Hcld.Ecmin, (1.0-Hcld.BFo)*Hcld.Go, (1.0-Hcld.BFi)*Hcld.Gi, cai, cao, ferr)
		// 最大能力
		effthmax := FNeffthc(DBco, DBci, xci, Hcld.Qcmax, Hcld.Ecmax, (1.0-Hcld.BFo)*Hcld.Go, (1.0-Hcld.BFi)*Hcld.Gi, cai, cao, ferr)

		// ファン等動力の計算
		X := Hcld.COPcmin * Hcld.Qcmin / effthmin * effthr / (Hcld.Qc * Hcld.COPc)
		Hcld.Pcc = (-Hcld.Qcmin - X*(-Hcld.Qc)) / (Hcld.COPcmin - X*Hcld.COPc)

		// 定格条件、最小能力時の理論COPと実働COPの比R（両条件のRは等しいと仮定）
		Rr := (-Hcld.Qc * Hcld.COPc) / (effthr * (-Hcld.Qc - Hcld.Pcc*Hcld.COPc))
		// 最大能力時のRを計算
		Rmax := (-Hcld.Qcmax * Hcld.COPcmax) / (effthmax * (-Hcld.Qcmax - Hcld.Pcc*Hcld.COPcmax))

		// Rの回帰式係数の計算
		U := make([]float64, 9)
		Qc := make([]float64, 3)
		R := make([]float64, 3)
		Qc[0] = -Hcld.Qcmin
		Qc[1] = -Hcld.Qc
		Qc[2] = -Hcld.Qcmax
		R[0] = Rr
		R[1] = Rr
		R[2] = Rmax
		// 行列Uの作成
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				U[i*3+j] = mathPow(Qc[i], 2.0-float64(j))
			}
		}

		// Uの逆行列の計算
		matinvExit(ferr, Matinv(U, 3, 3, "<rmacddat> UX"))

		// 回帰係数の計算
		//Hcld.Rc = make([]float64, 3)
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				Hcld.Rc[i] += U[i*3+j] * R[j]
			}
		}
	}

	if Hcld.Qh > 0.0 {
		Hcld.COPh = Hcld.Qh / Hcld.Eh
		Hcld.COPhmax = Hcld.Qhmax / Hcld.Ehmax
		Hcld.COPhmin = Hcld.Qhmin / Hcld.Ehmin

		// JISにおける温湿度条件
		DBco := 7.0
		DBci := 20.0
		WBco := 6.0
		WBci := 15.0
		// 絶対湿度
		xco := FNXtw(DBco, WBco)
		xci := FNXtw(DBci, WBci)
		// 湿り比熱
		cao := Ca + Cv*xco
		cai := Ca + Cv*xci

		// 室内機、室外機熱交換器のバイパスファクタ
		Hcld.BFi = 0.2
		Hcld.BFo = 0.2

		// 理論効率の計算
		// 定格条件
		effthr := FNeffthh(DBco, DBci, xco, Hcld.Qh, Hcld.Eh, (1.0-Hcld.BFo)*Hcld.Go, (1.0-Hcld.BFi)*Hcld.Gi, cai, cao, ferr)
		// 最小能力
		effthmin := FNeffthh(DBco, DBci, xco, Hcld.Qhmin, Hcld.Ehmin, (1.0-Hcld.BFo)*Hcld.Go, (1.0-Hcld.BFi)*Hcld.Gi, cai, cao, ferr)
		// 最大能力
		effthmax := FNeffthh(DBco, DBci, xco, Hcld.Qhmax, Hcld.Ehmax, (1.0-Hcld.BFo)*Hcld.Go, (1.0-Hcld.BFi)*Hcld.Gi, cai, cao, ferr)

		// ファン等動力の計算
		X := Hcld.COPhmin * Hcld.Qhmin / effthmin * effthr / (Hcld.Qh * Hcld.COPh)
		Hcld.Pch = (Hcld.Qhmin - X*Hcld.Qh) / (Hcld.COPhmin - X*Hcld.COPh)

		// 定格条件、最小能力時の理論COPと実働COPの比R（両条件のRは等しいと仮定）
		Rr := (Hcld.Qh * Hcld.COPh) / (effthr * (Hcld.Qh - Hcld.Pch*Hcld.COPh))
		// 最大能力時のRを計算
		Rmax := (Hcld.Qhmax * Hcld.COPhmax) / (effthmax * (Hcld.Qhmax - Hcld.Pch*Hcld.COPhmax))

		// Rの回帰式係数の計算
		U := make([]float64, 9)
		Qc := make([]float64, 3)
		R := make([]float64, 3)
		Qc[0] = Hcld.Qhmin
		Qc[1] = Hcld.Qh
		Qc[2] = Hcld.Qhmax
		R[0] = Rr
		R[1] = Rr
		R[2] = Rmax
		// 行列Uの作成
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				U[i*3+j] = mathPow(Qc[i], 2.0-float64(j))
			}
		}

		// Uの逆行列の計算
		matinvExit(ferr, Matinv(U, 3, 3, "<rmacddat> UX"))

		// 回帰係数の計算
		//Hcld.Rh = make([]float64, 3)
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				Hcld.Rh[i] += U[i*3+j] * R[j]
			}
		}
	}
}

// 冷房時の理論COPを計算する
func FNeffthc(Tco, Tci, xci, Qc, Ec, Go, Gi, cai, cao float64, ferr msgOut) float64 {
	// 凝縮温度の計算
	Tcnd := FNTcndc(Tco, Qc, Ec, cao, Go)
	// 蒸発温度の計算
	Tevp := FNTevpc(Tci, Qc, cai, Gi, xci, ferr)

	// 理論効率の計算
	return (Tevp + 273.15) / (Tcnd - Tevp)
}

// 暖房時の理論COPを計算する
func FNeffthh(Tco, Tci, xco, Qc, Eh, Go, Gi, cai, cao float64, ferr msgOut) float64 {
	// 凝縮温度の計算
	Tcnd := FNTcndh(Tci, Qc, cai, Gi)
	// 蒸発温度の計算
	Tevp := FNTevph(Tco, Qc, Eh, cao, Go, xco, ferr)

	// 理論効率の計算
	return (Tcnd + 273.15) / (Tcnd - Tevp)
}

// 冷房時凝縮温度の計算
func FNTcndc(Tco, Qc, Ec, cao, Go float64) float64 {
	return (Tco + (-Qc+Ec)/(cao*Go))
}

// 暖房時凝縮温度の計算
func FNTcndh(Tci, Qc, cai, Gi float64) float64 {
	return (Tci + Qc/(cai*Gi))
}

// 冷房時蒸発温度の計算
func FNTevpc(Tci, Qc, cai, Gi, xci float64, ferr msgOut) float64 {

	// 蒸発温度の計算
	Tevp := Tci - (-Qc)/(cai*Gi)
	// 室内が結露するかどうかの判定（結露時は等エンタルピー変化による飽和状態とする）
	RHi := FNRhtx(Tevp, xci)
	if RHi > 100.0 {
		Tevp = FNDbrh(100.0, FNH(Tevp, xci), ferr)
	}

	return (Tevp)
}

// 暖房時蒸発温度の計算
func FNTevph(Tco, Qc, Eh, cao, Go, xco float64, ferr msgOut) float64 {
	// 蒸発温度の計算
	Tevp := Tco - (Qc-Eh)/(cao*Go)
	// 室外が結露するかどうかの判定（結露時は等エンタルピー変化による飽和状態とする）
	RHo := FNRhtx(Tevp, xco)
	if RHo > 100.0 {
		Tevp = FNDbrh(100.0, FNH(Tevp, xco), ferr)
	}
	return Tevp
}

/*  特性式の係数  */

// +--------+ ---> [OUT 1]
// | HCLOAD | ---> [OUT 2]
// +--------+ ---> [OUT 3] 冷温水コイル想定時のみ
func Hcldcfv(_Hcload []*HCLOAD, ferr msgOut) {
	var f0, f1 float64

	Tout15 := 15.0
	Tout20 := 20.0

	for _, Hcload := range _Hcload {
		Xout15 := FNXtr(Tout15, Hcload.RHout)
		Xout20 := FNXtr(Tout20, Hcload.RHout)
		f1 = (Xout20 - Xout15) / (Tout20 - Tout15)
		f0 = Xout15 - f1*Tout15

		Eo1 := Hcload.Cmp.Elouts[0]
		Hcload.Ga = Eo1.G

		if Eo1.Control != OFF_SW {
			Hcload.Ga = Eo1.G
			Hcload.CGa = spcheatWarn(ferr, Eo1.Fluid) * Hcload.Ga

			Eo1.Coeffo = Hcload.CGa
			Eo1.Co = 0.0
			Eo1.Coeffin[0] = -Hcload.CGa
		}

		Eo2 := Hcload.Cmp.Elouts[1]
		if Eo2.Control != OFF_SW {
			if Hcload.Wetmode {
				Eo2.Coeffo = 1.0
				Eo2.Co = f0
				Eo2.Coeffin[0] = 0.0
				Eo2.Coeffin[1] = -f1
			} else {
				Eo2.Coeffo = Hcload.Ga
				Eo2.Co = 0.0
				Eo2.Coeffin[0] = -Hcload.Ga
				// 出口温度の係数は湿りコイル指定(Wet, Ni=2)の場合のみ存在する
				if len(Eo2.Coeffin) > 1 {
					Eo2.Coeffin[1] = 0.0
				}
			}
		}

		// 冷温水コイル想定時
		if Hcload.Type == HCLoadType_W {
			Eo3 := Hcload.Cmp.Elouts[2]
			if Eo3.Control != OFF_SW {
				Hcload.Gw = Eo3.G
				Hcload.CGw = spcheatWarn(ferr, Eo3.Fluid) * Hcload.Gw
				rGa := Ro * Hcload.Ga

				Eo3.Coeffo = Hcload.CGw

				Eo3.Coeffin[0] = -Hcload.CGw
				Eo3.Coeffin[1] = -Hcload.CGa
				Eo3.Coeffin[2] = -rGa

				if Hcload.Wetmode && Hcload.Chmode == COOLING_SW {
					Eo3.Coeffin[3] = Hcload.CGa + rGa*f1
					Eo3.Coeffin[4] = 0.0
					Eo3.Co = -rGa * f0
				} else {
					Eo3.Coeffin[3] = Hcload.CGa
					Eo3.Coeffin[4] = rGa
					Eo3.Co = 0.0
				}
			}
		}
	}
}

/* ------------------------------------------ */

// 空調負荷の計算
func Hcldene(_Hcload []*HCLOAD, LDrest *int, Wd *WDAT, ferr msgOut) {
	var rest int
	var elo *ELOUT
	ro := Ro // 水の蒸発潜熱 (グローバル定数)
	ca := Ca // 空気の比熱 (グローバル定数)
	cv := Cv // 水蒸気の比熱 (グローバル定数)

	rest = 0

	for _, Hcload := range _Hcload {
		elo = Hcload.Cmp.Elouts[0]
		Hcload.Tain = elo.Elins[0].Sysvin
		elo = Hcload.Cmp.Elouts[1]
		Hcload.Xain = elo.Elins[0].Sysvin
		Hcload.Qfusoku = 0.0

		if Hcload.Type == 'W' {
			elo = Hcload.Cmp.Elouts[2]
			if elo.Elins[0].Upv != nil {
				Hcload.Twin = elo.Elins[0].Upv.Sysv
			} else {
				Hcload.Twin = FNAN
			}
		}

		if Hcload.Cmp.Control != OFF_SW {
			elo = Hcload.Cmp.Elouts[0]
			if elo.Control == ON_SW && elo.Sysld {
				Hcload.Qs = elo.Load
			} else {
				Hcload.Qs = Hcload.CGa * (elo.Sysv - Hcload.Tain)
			}

			rest = chswreset(Hcload.Qs, Hcload.Chmode, elo)

			if rest != 0 {
				(*LDrest)++
				Hcload.Cmp.Control = OFF_SW
			}

			elo = Hcload.Cmp.Elouts[1]
			if elo.Control == ON_SW && elo.Sysld {
				Hcload.Ql = ro * elo.Load
			} else {
				Hcload.Ql = ro * Hcload.Ga * (elo.Sysv - Hcload.Xain)
			}

			if chqlreset(Hcload) != 0 {
				(*LDrest)++
			}

			Hcload.Qt = Hcload.Qs + Hcload.Ql

			switch Hcload.RMACFlg {
			case RMACFlg_RMAC:
				if Hcload.Qt > 0.0 {
					var qrhmax, qrhd, Temp float64
					var To_7 float64
					var Cafh, Cdf float64
					var Qhmax, Qhd float64
					var fht1, fht2, fht3 float64

					To_7 = Wd.T - 7.0
					Temp = (Hcload.rh - 1.0) / 1.8
					Cafh = 0.8

					qrhmax = -1.0e-6*(1.0+Temp)*mathPow(To_7, 3.0) +
						2.0e-4*(1.0+Temp)*To_7*To_7 +
						(0.0134+(0.0457-0.0134)*Temp)*To_7 + Hcload.rh

					Cdf = 1.0
					if Wd.T < 5.0 && Wd.RH >= 80.0 {
						Cdf = 0.9
					}

					Qhmax = qrhmax * Hcload.Qh * Cafh * Cdf

					if Qhmax > Hcload.Qt {
						Qhd = Hcload.Qt
					} else {
						Qhd = Qhmax
						Hcload.Qfusoku = Hcload.Qt - Qhmax
					}
					qrhd = Qhd / Hcload.Qh / Cafh / Cdf

					fht1 = fhtlb(Wd.T, 1.0)
					fht2 = fhtlb(Wd.T, qrhd*1.9/Hcload.rh)
					fht3 = fhtlb(Wd.T, 1.9/Hcload.rh)

					Eff := 1.0 / Cafh / Cdf * fht1 * fht2 / qrhd / fht3
					Hcload.Ele = Eff / Hcload.COPh * Qhd
					Hcload.COP = Qhd / Hcload.Ele

					Hcload.Ele = Hcload.Qt / Hcload.COP
				} else {
					var qrcmax, qrcd float64
					var To_35 float64
					var Cafc, Chm float64
					var Qcmax, Qcd float64
					var fct1, fct2, fct3 float64

					To_35 = Wd.T - 35.0
					Cafc = 0.85
					Chm = 1.0

					qrcmax = -1.0e-5*Hcload.rc*mathPow(To_35, 3.0) +
						2.0e-4*0.5*(1.0+Hcload.rc)*mathPow(To_35, 2.0) -
						(0.0147+0.014*(Hcload.rc-1.0))*To_35 + Hcload.rc

					Qcmax = qrcmax * Hcload.Qc * (Cafc + Chm) / 2.0

					if Qcmax < Hcload.Qt {
						Qcd = Hcload.Qt
					} else {
						Qcd = Qcmax
						Hcload.Qfusoku = Hcload.Qt - Qcmax
					}
					qrcd = Qcd / Hcload.Qc / ((Cafc + Chm) / 2.0)

					fct1 = fctlb(Wd.T, 1.0)
					fct2 = fctlb(Wd.T, qrcd*1.5/Hcload.rc)
					fct3 = fctlb(Wd.T, 1.5/Hcload.rc)

					Hcload.Ele = 1.0 / ((Cafc + Chm) / 2.0) * fct1 * fct2 / qrcd / fct3 / Hcload.COPc * Qcd
					Hcload.COP = Qcd / Hcload.Ele

					Hcload.Ele = -Hcload.Qt / Hcload.COP
				}
			case RMACFlg_RMACD:
				if Hcload.Qt < 0.0 {
					var effth, Tevp, Tcnd, cai, cao, COP, COPd, R float64
					Qc := make([]float64, 3)

					cao = ca + cv*Wd.X
					cai = ca + cv*Hcload.Xain
					Tevp = FNTevpc(Hcload.Tain, Hcload.Qt, cai, (1.0-Hcload.BFi)*Hcload.Ga, Hcload.Xain, ferr)

					COPd = Hcload.COPc

					Qc[0] = Hcload.Qt * Hcload.Qt
					Qc[1] = -Hcload.Qt
					Qc[2] = 1.0

					R = 0.0
					for j := 0; j < 3; j++ {
						R += Hcload.Rc[j] * Qc[j]
					}

					for i := 0; i < 100; i++ {
						var E float64

						E = -Hcload.Qt / COPd

						Tcnd = FNTcndc(Wd.T, Hcload.Qt, E, cao, (1.0-Hcload.BFo)*Hcload.Go)

						effth = (Tevp + 273.15) / (Tcnd - Tevp)

						COP = 1.0 / (1.0/(R*effth) + Hcload.Pcc/-Hcload.Qt)

						if mathAbs(COP-COPd) < 1.0e-4 {
							Hcload.Ele = E
							Hcload.COP = COP
							break
						} else {
							COPd = COP
						}
					}
				} else {
					var effth, Tevp, Tcnd, cai, cao, COP, COPd, R float64
					Qc := make([]float64, 3)

					cao = ca + cv*Wd.X
					cai = ca + cv*Hcload.Xain
					Tcnd = FNTcndh(Hcload.Tain, Hcload.Qt, cai, (1.0-Hcload.BFi)*Hcload.Ga)

					COPd = Hcload.COPh

					Qc[0] = Hcload.Qt * Hcload.Qt
					Qc[1] = Hcload.Qt
					Qc[2] = 1.0

					R = 0.0
					for j := 0; j < 3; j++ {
						R += Hcload.Rh[j] * Qc[j]
					}

					for i := 0; i < 100; i++ {
						var E float64

						E = Hcload.Qt / COPd

						Tevp = FNTevph(Wd.T, Hcload.Qt, E, cao, (1.0-Hcload.BFo)*Hcload.Go, Wd.X, ferr)

						effth = (Tcnd + 273.15) / (Tcnd - Tevp)

						COP = 1.0 / (1.0/(R*effth) + Hcload.Pch/Hcload.Qt)

						if mathAbs(COP-COPd) < 1.0e-4 {
							Hcload.Ele = E
							Hcload.COP = COP
							break
						} else {
							COPd = COP
						}
					}
				}
				// C版は if (RMACFlg=='Y') … else if (=='y') … で else 節が無い。
				// ルームエアコンでない HCLD は Qs/Ql/Qt をそのまま残す(ゼロにしない)。
			}
		} else {
			Hcload.Qs = 0.0
			Hcload.Ql = 0.0
			Hcload.Qt = 0.0
			Hcload.Ele = 0.0
			Hcload.COP = 0.0
			Hcload.Qfusoku = 0.0
		}
	}
}

func fctlb(T, x float64) float64 {
	// C版と同じく a[3] から a[0] の順に代入する（係数は x の 0 次から 3 次）
	var a [4]float64
	a[3] = 0.0148*T + 0.0089
	a[2] = -0.0153*T + 0.1429
	a[1] = 0.034*T - 0.4963
	a[0] = -0.0012*T + 0.288 + 0.0322

	var Temp float64
	for i := 0; i < 4; i++ {
		Temp += a[i] * mathPow(x, float64(i))
	}

	return Temp
}

func fhtlb(T, x float64) float64 {
	// C版と同じく T2 = T*T を先に求め、a[4] から a[0] の順に代入する（係数は x の 0 次から 4 次）
	var a [5]float64
	T2 := T * T

	a[4] = 0.0018*T2 - 0.0424*T + 0.4554
	a[3] = -0.006*T2 + 0.1347*T - 1.5600
	a[2] = 0.0063*T2 - 0.1406*T + 2.2902
	a[1] = -0.002*T2 + 0.0176*T - 0.3789
	a[0] = 0.0002*T2 - 0.0007*T + 0.4202

	var Temp float64
	for i := 0; i < 5; i++ {
		Temp += a[i] * mathPow(x, float64(i))
	}

	return Temp
}

/* --------------------------- */

/* 負荷計算指定時の設定値のポインター */

func hcldptr(load *ControlSWType, key []string, Hcload *HCLOAD, idmrk *byte) (VPTR, error) {
	var err error
	var vptr VPTR
	switch key[1] {
	case "Tout", "Tr", "Tot":
		vptr.V = &Hcload.Toset
		vptr.Type = VAL_CTYPE
		vptr.Assignable = true
		Hcload.Loadt = load
		*idmrk = 't'
	case "xout":
		vptr.V = &Hcload.Xoset
		vptr.Type = VAL_CTYPE
		vptr.Assignable = true
		Hcload.Loadx = load
		*idmrk = 'x'
	default:
		err = errors.New("Tout, Tr, Tot or xout are expected")
	}
	return vptr, err
}

/* ------------------------------------------ */

/* 負荷計算指定時のスケジュール設定 */

func hcldschd(Hcload *HCLOAD) {
	Eo := Hcload.Cmp.Elouts

	if Hcload.Loadt != nil {
		if Eo[0].Control != OFF_SW {
			if Hcload.Toset > TEMPLIMIT {
				Eo[0].Control = LOAD_SW
				Eo[0].Sysv = Hcload.Toset
			} else {
				Eo[0].Control = OFF_SW

				if Hcload.Wetmode {
					Eo[1].Control = OFF_SW
				}
			}
		}
	} else if Hcload.Loadx != nil {
		if len(Eo) > 1 && Eo[1].Control != OFF_SW {
			if Hcload.Xoset > 0.0 {
				Eo[1].Control = LOAD_SW
				Eo[1].Sysv = Hcload.Xoset
			} else {
				Eo[1].Control = OFF_SW
			}
		}
	}

	if Hcload.Type == 'W' {
		if len(Eo) > 2 && Eo[0].Control == OFF_SW && Eo[1].Control == OFF_SW {
			Eo[2].Control = OFF_SW
		}
	}
}

/* ------------------------------------------ */

func hcldprint(fo io.Writer, id int, _Hcload []*HCLOAD) {
	switch id {
	case 0:
		if len(_Hcload) > 0 {
			cfprintf(fo, "%s %d\n", HCLOAD_TYPE, len(_Hcload))
		}
		for _, Hcload := range _Hcload {
			if Hcload.Type == HCLoadType_W {
				cfprintf(fo, " %s 1 15\n", Hcload.Name)
			} else {
				if Hcload.RMACFlg == RMACFlg_RMAC || Hcload.RMACFlg == RMACFlg_RMACD {
					cfprintf(fo, " %s 1 14\n", Hcload.Name)
				} else {
					cfprintf(fo, " %s 1 11\n", Hcload.Name)
				}
			}
		}
	case 1:
		for _, Hcload := range _Hcload {
			cfprintf(fo, "%s_ca c c %s_Ga m f %s_Ti t f %s_To t f %s_Qs q f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_cx c c %s_xi x f %s_xo x f %s_RHo r f %s_Ql q f",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			if Hcload.Type == 'W' {
				cfprintf(fo, "%s_cw c c %s_G m f %s_Twi t f %s_Two t f",
					Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			}
			cfprintf(fo, " %s_Qt q f\n", Hcload.Name)

			if Hcload.RMACFlg == RMACFlg_RMAC || Hcload.RMACFlg == RMACFlg_RMACD {
				cfprintf(fo, " %s_Qfusoku q f %s_Ele E f %s_COP C f\n",
					Hcload.Name, Hcload.Name, Hcload.Name)
			}
		}
	default:
		for _, Hcload := range _Hcload {
			el := Hcload.Cmp.Elouts[0]
			Taout := el.Sysv
			cfprintf(fo, "%c %6.4g %4.2f %4.2f %.2f ",
				el.Control, Hcload.Ga, Hcload.Tain, el.Sysv, Hcload.Qs)

			el = Hcload.Cmp.Elouts[1]
			RHout := FNRhtx(Taout, float64(el.Sysv))
			if RHout > 100.0 {
				RHout = 999
			} else if RHout < 0.0 {
				RHout = -99.0
			}

			cfprintf(fo, "%c %.4f %.4f %3.0f %.2f ",
				el.Control, Hcload.Xain, el.Sysv, RHout, Hcload.Ql)

			if Hcload.Type == 'W' {
				el = Hcload.Cmp.Elouts[2]
				cfprintf(fo, "%c %6.4g %4.1f %4.1f",
					el.Control, Hcload.Gw, Hcload.Twin, el.Sysv)
			}
			cfprintf(fo, " %.2f\n", Hcload.Qt)

			if Hcload.RMACFlg == RMACFlg_RMAC || Hcload.RMACFlg == RMACFlg_RMACD {
				cfprintf(fo, " %.0f %.0f %.2f\n", Hcload.Qfusoku, Hcload.Ele, Hcload.COP)
			}
		}
	}
}

/* ------------------------------ */

/* 日積算値に関する処理 */

// dyint は HCLOAD の日集計をリセットする（月・時刻別集計 mtEdy は対象外）。
func (s *hcloadSum) dyint() {
	s.Taidy.dyint()
	s.xaidy.dyint()

	s.Qdys.dyint()
	s.Qdyl.dyint()
	s.Qdyt.dyint()
	s.Qdyfusoku.dyint()
	s.Edy.dyint()
}

// monint は HCLOAD の月集計をリセットする（月・時刻別集計 mtEdy は対象外）。
func (s *hcloadSum) monint() {
	s.Taidy.monint()
	s.xaidy.monint()

	s.Qdys.monint()
	s.Qdyl.monint()
	s.Qdyt.monint()
	s.Qdyfusoku.monint()
	s.Edy.monint()
}

func hclddyint(_Hcload []*HCLOAD) {
	for _, Hcload := range _Hcload {
		Hcload.dyint()
	}
}

func hcldmonint(_Hcload []*HCLOAD) {
	for _, Hcload := range _Hcload {
		Hcload.monint()
	}
}

func hcldday(Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int, _Hcload []*HCLOAD) {
	for _, Hcload := range _Hcload {

		// 日集計・月集計
		Hcload.Taidy.sum(Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Tain, Nday, SimDayend)
		Hcload.xaidy.sum(Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Xain, Nday, SimDayend)

		Hcload.Qdys.sum(Simc, Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Qs, Nday, SimDayend)
		Hcload.Qdyl.sum(Simc, Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Ql, Nday, SimDayend)
		Hcload.Qdyt.sum(Simc, Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Qt, Nday, SimDayend)

		Hcload.Qdyfusoku.sum(Simc, Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Qfusoku, Nday, SimDayend)
		Hcload.Edy.sum(Simc, Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Ele, Nday, SimDayend)

		// 月・時刻のクロス集計
		Hcload.mtEdy.sum(Mon, Day, ttmm, Hcload.Cmp.Control, Hcload.Ele)
	}
}

func hclddyprt(fo io.Writer, id int, _Hcload []*HCLOAD) {
	hclddmprt(fo, id, _Hcload, dmDay)
}

func hcldmonprt(fo io.Writer, id int, _Hcload []*HCLOAD) {
	hclddmprt(fo, id, _Hcload, dmMon)
}

// hclddmprt は hclddyprt（k=dmDay）と hcldmonprt（k=dmMon）の共通本体。
func hclddmprt(fo io.Writer, id int, _Hcload []*HCLOAD, k dmKind) {
	switch id {
	case 0:
		if len(_Hcload) > 0 {
			cfprintf(fo, "%s %d\n", HCLOAD_TYPE, len(_Hcload))
		}
		for _, Hcload := range _Hcload {
			cfprintf(fo, "%s 4 36 14 14 8\n", Hcload.Name)
		}

	case 1:
		for _, Hcload := range _Hcload {
			cfprintf(fo, "%s_Ht H d %s_T T f ", Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_ttn h d %s_Tn t f %s_ttm h d %s_Tm t f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_Hsh H d %s_Qsh Q f %s_Hsc H d %s_Qsc Q f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_tsh h d %s_qsh q f %s_tsc h d %s_qsc q f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_Hx H d %s_x X f ", Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_txn h d %s_xn x f %s_txm h d %s_xm c f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_Hlh H d %s_Qlh Q f %s_Hlc H d %s_Qlc Q f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_tlh h d %s_qlh q f %s_tlc h d %s_qlc q f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_Hth H d %s_Qth Q f %s_Htc H d %s_Qtc Q f\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
			cfprintf(fo, "%s_tth h d %s_qth q f %s_ttc h d %s_qtc q f\n\n",
				Hcload.Name, Hcload.Name, Hcload.Name, Hcload.Name)
		}

	default:
		for _, Hcload := range _Hcload {
			cfprintf(fo, "%1d %3.1f %1d %3.1f %1d %3.1f ",
				Hcload.Taidy.at(k).Hrs, Hcload.Taidy.at(k).M,
				Hcload.Taidy.at(k).Mntime, Hcload.Taidy.at(k).Mn,
				Hcload.Taidy.at(k).Mxtime, Hcload.Taidy.at(k).Mx)
			cfprintf(fo, "%1d %3.1f ", Hcload.Qdys.at(k).Hhr, Hcload.Qdys.at(k).H)
			cfprintf(fo, "%1d %3.1f ", Hcload.Qdys.at(k).Chr, Hcload.Qdys.at(k).C)
			cfprintf(fo, "%1d %2.0f ", Hcload.Qdys.at(k).Hmxtime, Hcload.Qdys.at(k).Hmx)
			cfprintf(fo, "%1d %2.0f ", Hcload.Qdys.at(k).Cmxtime, Hcload.Qdys.at(k).Cmx)

			cfprintf(fo, "%1d %5.4f %1d %5.4f %1d %5.4f ",
				Hcload.xaidy.at(k).Hrs, Hcload.xaidy.at(k).M,
				Hcload.xaidy.at(k).Mntime, Hcload.xaidy.at(k).Mn,
				Hcload.xaidy.at(k).Mxtime, Hcload.xaidy.at(k).Mx)
			cfprintf(fo, "%1d %3.1f ", Hcload.Qdyl.at(k).Hhr, Hcload.Qdyl.at(k).H)
			cfprintf(fo, "%1d %3.1f ", Hcload.Qdyl.at(k).Chr, Hcload.Qdyl.at(k).C)
			cfprintf(fo, "%1d %2.0f ", Hcload.Qdyl.at(k).Hmxtime, Hcload.Qdyl.at(k).Hmx)
			cfprintf(fo, "%1d %2.0f ", Hcload.Qdyl.at(k).Cmxtime, Hcload.Qdyl.at(k).Cmx)

			cfprintf(fo, "%1d %3.1f ", Hcload.Qdyt.at(k).Hhr, Hcload.Qdyt.at(k).H)
			cfprintf(fo, "%1d %3.1f ", Hcload.Qdyt.at(k).Chr, Hcload.Qdyt.at(k).C)
			cfprintf(fo, "%1d %2.0f ", Hcload.Qdyt.at(k).Hmxtime, Hcload.Qdyt.at(k).Hmx)
			cfprintf(fo, "%1d %2.0f\n", Hcload.Qdyt.at(k).Cmxtime, Hcload.Qdyt.at(k).Cmx)
		}
	}
}

func hcldmtprt(Simc *SIMCONTL, fo io.Writer, id, Mo, tt int, _Hcload []*HCLOAD) {
	switch id {
	case 0:
		if len(_Hcload) > 0 {
			cfprintf(fo, "%s %d\n", HCLOAD_TYPE, len(_Hcload))
		}
		for _, Hcload := range _Hcload {
			cfprintf(fo, " %s 1 1\n", Hcload.Name)
		}

	case 1:
		for _, Hcload := range _Hcload {
			cfprintf(fo, "%s_E E f \n", Hcload.Name)
		}

	default:
		for _, Hcload := range _Hcload {
			cfprintf(fo, " %.2f \n", Hcload.mtEdy[Mo-1][tt-1].D*Simc.CffKWh)
		}
	}
}

func hcldswptr(key []string, Hcload *HCLOAD) (VPTR, error) {
	if key[1] == "chmode" {
		return VPTR{
			S:          &Hcload.Chmode,
			Type:       SW_CTYPE,
			Assignable: true,
		}, nil
	}

	return VPTR{}, errors.New("hcldswptr error")
}

func chhcldswreset(Qload, Ql float64, chmode ControlSWType, Eo *ELOUT) int {
	if (chmode == HEATING_SW && Qload < 0.0) ||
		(chmode == COOLING_SW && Ql > 0.0) ||
		(chmode == COOLING_SW && Qload > 0.0) {
		Eo.Control = ON_SW
		Eo.Sysld = false
		Eo.Emonitr.Control = ON_SW

		return 1
	} else {
		return 0
	}
}

func hcldwetmdreset(Eqsys *EQSYS) {
	Hcload := Eqsys.Hcload

	for i := range Hcload {
		Hcload[i].Wetmode = Hcload[i].Wet
	}
}
