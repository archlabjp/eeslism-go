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

/*  pump.c  */

package eeslism

import (
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
)

/*
Pumpdata (Pump/Fan Data Input)

この関数は、ポンプまたはファンの各種仕様（定格流量、定格消費電力、部分負荷特性など）を読み込み、
対応する構造体に格納します。
これらのデータは、熱搬送システムや空調システムにおけるポンプ・ファンの性能評価、
熱負荷への対応、およびエネルギー消費量予測に不可欠です。

建築環境工学的な観点:
  - **熱搬送の動力**: ポンプやファンは、熱媒（水、空気）を搬送し、
    熱を必要な場所へ運ぶための動力源です。
    その性能を正確にモデル化することは、システム全体のエネルギー効率を評価する上で非常に重要です。
  - **定格流量 (Go)**:
    ポンプやファンが搬送できる最大の流量を示します。
    建物の最大熱負荷や換気量に対して十分な能力があるか、
    あるいは複数台の機器を組み合わせる必要があるかを判断する際に用いられます。
  - **定格消費電力 (Wo)**:
    定格流量を搬送する際に消費する電力です。
    これは、機器のエネルギー消費量を評価する上で基本的なパラメータです。
  - **部分負荷特性 (qef, val, pfcmp)**:
    実際の建物では、ポンプやファンが定格能力で運転される時間は限られています。
    部分負荷特性は、流量が定格流量よりも少ない場合に、
    消費電力がどのように変化するかを示すものです。
  - `qef`: 部分負荷時の効率係数。
  - `Type == "P"` の場合: 太陽電池ポンプの特性を示唆し、
    日射量に応じて流量が変化するモデル（`val`配列に係数を格納）が適用されます。
  - `pfcmp`: ポンプ・ファンの部分負荷特性曲線（`pumpfanlst.efl`から読み込まれる）へのポインターです。
    これにより、より詳細な部分負荷特性をモデル化し、
    実際の運用におけるエネルギー消費量を正確に予測できます。
  - **ポンプとファンの区別**: `cattype`によってポンプ（`PUMP_TYPE`）とファン（`FAN_TYPE`）を区別し、
    それぞれの特性に応じたパラメータを設定します。

この関数は、熱搬送システムや空調システムにおけるポンプ・ファンの性能をモデル化し、
熱負荷計算、エネルギー消費量予測、および省エネルギー対策の検討を行うための重要なデータ入力機能を提供します。
*/
// Pumpdata は `PUMP` / `FAN` カタログのトークン1つを解釈して
// DTO(PumpCatDef)に入れる。
//
// 字句解釈だけを行い、既定値・番兵値(FNAN)の適用と、
// `type=` による部分負荷特性カタログの名前解決は buildEqcat が行う。
//
// `type=P`(太陽電池駆動ポンプ)かどうかで後続キーの文法が変わる
// (`Go=`/`Wo=` か `a0=`/`a1=`/`a2=`/`Ic=` か)ので、この判定は parse の責務。
func Pumpdata(cattype EqpType, s string, d *PumpCatDef) int {
	st := strings.IndexByte(s, '=')
	var dt float64
	var id int

	if st == -1 {
		*d = PumpCatDef{Name: s, Kind: string(cattype)}
	} else {
		s1, s2 := s[:st], s[st+1:]

		if s1 == "type" {
			// ポンプ種別
			// C:定流量ポンプ, Vv：変流量ポンプ(吐出弁制御), Vr：変流量ポンプ(可変速制御)
			// P 太陽電池駆動ポンプ
			d.Type = s2
			if d.Type == "P" {
				// 太陽電池駆動ポンプの場合に指定する特性式係数用の初期化
				d.Solar = new(SolarPumpCoeff)
			}
		} else {
			var err error
			dt, err = strconv.ParseFloat(s[st+1:], 64)
			if err != nil {
				// C版は atof で黙って 0 にする。Go 版は入力エラー
				return catBadValue
			}
			if s1 == "qef" {
				// ポンプ発熱比率 [-]
				d.Qef = &dt
			} else {
				if d.Type != "P" {
					switch s1 {
					case "Go":
						// 流量 [kg/s] (定格値)
						d.Go = &dt
					case "Wo":
						// モーター入力電力 [W]
						d.Wo = &dt
					case "a0", "a1", "a2", "Ic":
						// 太陽電池駆動ポンプの係数。C版は読み捨てる
						id = catSolarPumpKey
					default:
						id = 1
					}
				} else {
					switch s1 {
					case "a0":
						// 太陽電池ポンプの特性を表す係数 a0
						d.Solar.A0 = &dt
					case "a1":
						// 太陽電池ポンプの特性を表す係数 a1
						d.Solar.A1 = &dt
					case "a2":
						// 太陽電池ポンプの特性を表す係数 a2
						d.Solar.A2 = &dt
					case "Ic":
						// ポンプ運転が可能となる限界日射量 Ic [W/m2]
						d.Solar.Ic = &dt
					case "Go", "Wo":
						// 太陽電池駆動ポンプの流量・電力は係数と日射量から決まる。C版は読み捨てる
						id = catSolarPumpKey
					default:
						id = 1
					}
				}
			}
		}
	}
	return id
}

// buildPumpCat は `PUMP` / `FAN` の DTO から内部モデル PUMPCA を組み立てる。
//
// `type=` に書かれたタイプ名を pfcmp(部分負荷特性カタログ)から
// pftype と合わせて引き当てる。
func buildPumpCat(d *PumpCatDef, pfcmp []*PFCMP) *PUMPCA {
	c := new(PUMPCA)
	c.name = ""
	if d.Name != "" {
		// C 版はカタログ名トークンを読んだ時点で既定値を入れる
		c.name = d.Name
		c.Type = ""
		c.Wo = FNAN
		c.Go = FNAN
		c.qef = FNAN
		c.val = [4]float64{FNAN, FNAN, FNAN, FNAN}

		switch EqpType(d.Kind) {
		case PUMP_TYPE:
			c.pftype = PUMP_PF
		case FAN_TYPE:
			c.pftype = FAN_PF
		default:
			c.pftype = rune(OFF_SW)
		}
	}

	if d.Type != "" {
		c.Type = d.Type
	}
	if d.Solar != nil {
		// `type=P` を読んだ時点で係数は 0 初期化される
		c.val = [4]float64{0.0, 0.0, 0.0, 0.0}
		if d.Solar.A0 != nil {
			c.val[0] = *d.Solar.A0
		}
		if d.Solar.A1 != nil {
			c.val[1] = *d.Solar.A1
		}
		if d.Solar.A2 != nil {
			c.val[2] = *d.Solar.A2
		}
		if d.Solar.Ic != nil {
			c.val[3] = *d.Solar.Ic
		}
	}
	if d.Type != "" {
		for _, pfc := range pfcmp {
			if c.pftype == pfc.pftype && c.Type == pfc.Type {
				c.pfcmp = pfc
				break
			}
		}
	}
	if d.Qef != nil {
		c.qef = *d.Qef
	}
	if d.Go != nil {
		c.Go = *d.Go
	}
	if d.Wo != nil {
		c.Wo = *d.Wo
	}
	return c
}

/* --------------------------- */

/*
Pumpint (Pump Initialization)

この関数は、ポンプの初期設定を行います。
特に、太陽電池ポンプの場合、その運転に影響を与える太陽電池パネルの方位設定（日射量データへのリンク）を行います。

建築環境工学的な観点:
  - **太陽電池ポンプの特性**: 太陽電池ポンプは、太陽光エネルギーを直接利用して運転されるポンプです。
    その流量や消費電力は、太陽電池パネルが受ける日射量に依存します。
    この関数は、`p.Cat.Type == "P"`（太陽電池ポンプ）の場合に、
    対応する太陽電池パネルの日射量データ（`Exs`）へのポインターを設定します。
  - **日射量とポンプ流量の関係**: 太陽電池ポンプの流量は、
    日射量が少ない時間帯や曇天時には低下し、
    日射量が多い時間帯には増加します。
    この特性を正確にモデル化することで、
    太陽光エネルギーの利用効率を評価し、
    システム全体のエネルギー消費量を予測できます。
  - **再生可能エネルギーの利用**: 太陽電池ポンプは、
    再生可能エネルギーである太陽光を直接利用するため、
    環境負荷の低減やエネルギー自立性の向上に貢献します。
    この関数は、そのようなシステムのモデル化の基礎となります。
  - **エラーハンドリング**: `if p.Sol == nil` のように、
    対応する太陽電池パネルが見つからない場合にエラーメッセージを出力することで、
    入力データの不備を早期に発見し、シミュレーションの信頼性を確保します。

この関数は、太陽電池ポンプのような再生可能エネルギーを利用した熱搬送システムのモデル化において、
日射量とポンプ運転の連動を正確に表現するための重要な役割を果たします。
*/
func Pumpint(Pump []*PUMP, Exs []*EXSF, ferr msgOut) {
	for _, p := range Pump {
		if p.Cat.Type != "P" {
			// 定格流量・電力・発熱比率。C版は未入力の -999 のまま計算する
			// (電力 -999 × 発熱比率 -999 の熱が流体に加わる)。Go 版は入力エラー
			kind := string(PUMP_TYPE)
			if p.Cat.pftype == FAN_PF {
				kind = string(FAN_TYPE)
			}
			if p.Cat.Go < 0.0 {
				catParamError(ferr, "<Pumpint>", kind, p.Cat.name, "Go", p.Cat.Go, "定格流量 [kg/s]。0 以上の値")
			}
			if p.Cat.Wo < 0.0 {
				catParamError(ferr, "<Pumpint>", kind, p.Cat.name, "Wo", p.Cat.Wo, "モーター入力電力 [W]。0 以上の値")
			}
			if p.Cat.qef < 0.0 {
				catParamError(ferr, "<Pumpint>", kind, p.Cat.name, "qef", p.Cat.qef, "発熱比率(電力のうち流体を加熱する割合)。0 以上の値")
			}
		}
		if p.Cat.Type == "P" {
			p.Sol = nil
			for j := 0; j < len(Exs); j++ {
				if p.Cmp.Exsname == Exs[j].Name {
					p.Sol = Exs[j]
					break
				}
			}
			if p.Sol == nil {
				// C版は表示して続行し、Pumpflow で NULL を参照して落ちる。Go 版は入力エラー
				inputErrorExit(ferr, "<Pumpint>",
					fmt.Sprintf("%s: -exs %s が EXSRF にありません(太陽電池駆動ポンプ type=P は SYSCMP で受光面 -exs <EXSRF の外表面名> を指定します)",
						p.Cmp.Name, p.Cmp.Exsname), 1)
			}
		}
	}
}

/* --------------------------- */

/*
Pumpflow (Pump Flow Rate Calculation)

この関数は、ポンプの流量を計算します。
特に、太陽電池ポンプの場合、太陽電池パネルが受ける日射量に基づいて流量を決定します。
それ以外のポンプについては、運転状態に応じて定格流量を設定します。

建築環境工学的な観点:
  - **太陽電池ポンプの流量制御**: 太陽電池ポンプは、
    日射量（`S`）に応じて流量（`p.G`）が変化する特性を持ちます。
    `S > p.Cat.val[3]` の条件は、
    太陽電池が発電を開始するしきい値日射量を示唆し、
    その後の`p.G = p.Cat.val[0] + (p.Cat.val[1]+p.Cat.val[2]*S)*S` の式は、
    日射量と流量の関係をモデル化したものです。
    これにより、日射量に応じた熱媒の搬送能力を正確にシミュレーションできます。
  - **定格流量運転**: 太陽電池ポンプ以外のポンプについては、
    `p.Cmp.Control != OFF_SW` の条件で運転中であれば、
    定格流量（`p.Cat.Go`）で運転されるとモデル化されます。
    これは、一般的な定流量ポンプの運転特性を反映しています。
  - **エネルギー消費量への影響**: ポンプの流量は、
    熱搬送システム全体の熱供給能力に直接影響します。
    また、流量の変化はポンプの消費電力（`p.E`）にも影響を与え、
    システム全体のエネルギー消費量を左右します。
  - **熱負荷への対応**: ポンプの流量が適切に制御されることで、
    建物の熱負荷変動に対して熱媒の供給量を調整し、
    室内温度の安定化や、熱源設備の効率的な運転に貢献します。

この関数は、ポンプの流量をモデル化し、
熱搬送システム全体の熱供給能力、エネルギー消費量、
および熱負荷への応答をシミュレーションするために不可欠な役割を果たします。
*/
func (eqsys *EQSYS) Pumpflow(Simc *SIMCONTL) {
	for i, p := range eqsys.Pump {
		if p.Cat.Type == "P" {
			S := p.Sol.Iw

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "<Pumpflow> i=%d S=%f Ic=%f a0=%f a1=%e a2=%e\n",
					i, S, p.Cat.val[3], p.Cat.val[0],
					p.Cat.val[1], p.Cat.val[2])
			}

			if S > p.Cat.val[3] {
				p.G = p.Cat.val[0] + (p.Cat.val[1]+p.Cat.val[2]*S)*S
			} else {
				p.G = FNAN
			}

			p.E = 0
		} else {
			if p.Cmp.Control != OFF_SW {
				p.G = p.Cat.Go
				p.E = p.Cat.Wo
			} else {
				p.G = FNAN
				p.E = 0.0
			}

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "<Pumpflow>  control=%c G=%f E=%f\n",
					p.Cmp.Control, p.G, p.E)
			}
		}
	}
}

/* --------------------------- */

/*
Pumpcfv (Pump/Fan Characteristic Function Value Calculation)

この関数は、ポンプまたはファンの運転特性を評価し、
熱媒の熱容量流量、そして部分負荷時の消費電力に関する係数を計算します。
これは、ポンプやファンが熱搬送システムにおいて熱と動力をどのように供給するかをモデル化するために不可欠です。

建築環境工学的な観点:
  - **熱容量流量 (p.CG)**:
    ポンプやファンが搬送する熱媒（空気または水）の熱容量流量は、
    熱搬送システム全体の熱供給能力に直接影響します。
    `Spcheat(Eo1.Fluid) * Eo1.G` のように、熱媒の比熱と質量流量から計算されます。
  - **部分負荷特性 (p.PLC)**:
    `PumpFanPLC`関数を用いて計算される`p.PLC`は、
    ポンプやファンが定格流量よりも少ない流量で運転される場合に、
    消費電力がどのように変化するかを示す部分負荷特性係数です。
    実際の建物では、機器が定格能力で運転される時間は限られているため、
    部分負荷特性の考慮はエネルギー消費量予測の精度向上に不可欠です。
  - **消費電力の計算**: `Eo1.Co = p.Cat.qef * p.E * p.PLC` のように、
    定格消費電力（`p.E`）に部分負荷特性係数（`p.PLC`）と効率係数（`p.Cat.qef`）を乗じることで、
    実際の消費電力を計算します。
    これにより、ポンプやファンのエネルギー消費量を正確に予測できます。
  - **出口温度・湿度の係数設定**: 計算されたポンプやファンの特性に基づいて、
    出口温度（`Eo1`）や出口湿度（`Eo2`、ファンのみ）に関する係数（`Coeffo`, `Co`, `Coeffin`）を設定します。
    これらの係数は、システム全体の熱収支方程式に組み込まれ、
    各流体の出口温度や湿度を予測するために用いられます。

この関数は、ポンプやファンの運転特性を詳細にモデル化し、
熱搬送システム全体の熱供給能力、エネルギー消費量、
および熱負荷への応答をシミュレーションするために不可欠な役割を果たします。
*/
func Pumpcfv(Pump []*PUMP, ferr msgOut) {
	for _, p := range Pump {
		if p.Cmp.Control != OFF_SW {
			Eo1 := p.Cmp.Elouts[0]
			cG := spcheatWarn(ferr, Eo1.Fluid) * Eo1.G
			p.CG = cG
			Eo1.Coeffo = cG
			var plcErr error
			p.PLC, plcErr = PumpFanPLC(Eo1.G/p.G, p)
			EprintErr(ferr, plcErr)
			Eo1.Co = p.Cat.qef * p.E * p.PLC
			Eo1.Coeffin[0] = -cG

			if p.Cat.pftype == FAN_PF {
				Eo2 := p.Cmp.Elouts[1]
				Eo2.Coeffo = Eo2.G
				Eo2.Co = 0.0
				Eo2.Coeffin[0] = -Eo2.G
			}
		} else {
			p.G = 0.0
			p.E = 0.0
		}
	}
}

/*
PumpFanPLC (Pump/Fan Partial Load Characteristic Curve)

この関数は、ポンプまたはファンの部分負荷特性曲線に基づいて、
部分負荷時の消費電力係数を計算します。
これは、機器が定格流量よりも少ない流量で運転される場合に、
消費電力がどのように変化するかをモデル化するために不可欠です。

建築環境工学的な観点:
  - **部分負荷運転の重要性**: 実際の建物では、ポンプやファンが定格能力で運転される時間は限られており、
    多くの場合、部分負荷で運転されます。
    部分負荷時の消費電力を正確に評価することは、
    システム全体のエネルギー消費量予測の精度向上に不可欠です。
  - **部分負荷特性曲線**: ポンプやファンの消費電力は、
    流量（または回転数）に対して非線形な特性を示します。
    この関数は、`cat.pfcmp.dblcoeff`に格納された多項式係数を用いて、
    流量比（`XQ`）に対する消費電力係数（`Buff`）を計算します。
    これにより、様々な機器の部分負荷特性を柔軟にモデル化できます。
  - **省エネルギー運転の評価**: 部分負荷特性を考慮することで、
  - **変流量制御の効果**: 変流量制御（VAVシステムなど）を導入した場合の省エネルギー効果を定量的に評価できます。
    流量を絞ることで消費電力が大幅に削減される機器は、変流量制御に適しています。
  - **機器選定の最適化**: 部分負荷時の効率が良い機器を選定することで、
    実際の運用におけるエネルギー消費量を削減できます。
  - **エラーハンドリング**: `if cat.pfcmp == nil` のように、
    部分負荷特性データが設定されていない場合にエラーメッセージを出力することで、
    入力データの不備を早期に発見し、シミュレーションの信頼性を確保します。

この関数は、ポンプやファンの部分負荷運転時のエネルギー消費量を正確にモデル化し、
熱搬送システムや空調システムの省エネルギー設計、
および運用改善のための意思決定に不可欠な役割を果たします。
*/
//
// 部分負荷特性(pfcmp)が未設定のとき、C版は Eprint("PUMP oir FAN", ...) を出して
// 0.0 を返す。Go版の PumpFanPLC は出力先を持たない計算関数なので、0.0 とともに
// そのメッセージを *EprintError として返し、出力は呼び出し側(Pumpcfv)が行う。
func PumpFanPLC(XQ float64, Pump *PUMP) (float64, error) {
	var Buff, dQ float64
	var i int
	var err error
	cat := Pump.Cat

	dQ = dmin(1.0, dmax(XQ, 0.25))

	if cat.pfcmp == nil && cat.Type == "P" {
		// 太陽電池駆動ポンプは電力 0 で部分負荷特性を使わない(C版は毎時刻
		// pumpfanlst.efl に P が無いと表示するが、計算には影響しない)
		Buff = 0.0
	} else if cat.pfcmp == nil {
		// 構築時(checkPumpCatType)に止めるので、テキスト入力からは来ない
		Err := fmt.Sprintf("<PumpFanPLC>  PFtype=%c  type=%s", cat.pftype, get_string_or_null(cat.Type))
		err = &EprintError{Key: "PUMP oir FAN", Msg: string(Err[:])}
		Buff = 0.0
	} else {
		Buff = 0.0

		for i = 0; i < 5; i++ {
			Buff += cat.pfcmp.dblcoeff[i] * mathPow(dQ, float64(i))
		}
	}
	return Buff, err
}

/* --------------------------- */

/*
Pumpene (Pump Energy Calculation)

この関数は、ポンプが熱媒に供給する熱量（動力）を計算します。
これは、ポンプのエネルギー消費量と、熱搬送システムにおける熱負荷の処理能力を評価する上で不可欠です。

建築環境工学的な観点:
  - **熱媒への動力供給**: ポンプは、熱媒を搬送する際に、その熱媒に動力を供給します。
    この動力は、熱媒の温度上昇として現れ、熱負荷の一部となります。
    `p.Q = p.CG * (Eo.Sysv - p.Tin)` のように、
    熱媒の熱容量流量と入口・出口温度差から計算されます。
    これは、ポンプが熱媒に与えるエネルギー量を示します。
  - **エネルギー消費量への影響**: ポンプの消費電力は、
    熱媒に供給される動力とポンプの効率によって決まります。
    この関数で計算される熱量`p.Q`は、
    ポンプの消費電力と密接に関連しており、
    システム全体のエネルギー消費量を評価する上で重要な要素となります。
  - **熱負荷への影響**: ポンプが熱媒に供給する動力は、
    熱搬送システムにおける熱負荷の一部として計上されます。
    特に、大規模なシステムや長距離の搬送では、
    ポンプの動力による熱負荷が無視できない場合があります。

この関数は、ポンプのエネルギー消費量と、
熱搬送システムにおける熱負荷の処理能力を定量的に評価し、
システム全体のエネルギー効率を向上させるための設計検討に役立ちます。
*/
func Pumpene(Pump []*PUMP) {
	for _, p := range Pump {
		p.Tin = p.Cmp.Elins[0].Sysvin
		Eo := p.Cmp.Elouts[0]

		if Eo.Control != OFF_SW {
			p.Q = p.CG * (Eo.Sysv - p.Tin)
		} else {
			p.Q = 0.0
		}
	}
}

/* --------------------------- */

func pumpprint(fo io.Writer, id int, Pump []*PUMP) {
	var G float64

	switch id {
	case 0:
		if len(Pump) > 0 {
			cfprintf(fo, "%s  %d\n", PUMP_TYPE, len(Pump))
		}
		for _, p := range Pump {
			cfprintf(fo, " %s 1 6\n", p.Name)
		}
	case 1:
		for _, p := range Pump {
			cfprintf(fo, "%s_c c c %s_Ti t f %s_To t f ", p.Name, p.Name, p.Name)
			cfprintf(fo, "%s_Q q f  %s_E e f %s_G m f\n", p.Name, p.Name, p.Name)
		}
	default:
		for _, p := range Pump {
			if p.Cmp.Elouts[0].G > 0.0 && p.Cmp.Elouts[0].Control != OFF_SW {
				G = p.Cmp.Elouts[0].G
			} else {
				G = 0.0
			}
			cfprintf(fo, "%c %4.1f %4.1f %4.0f %4.0f %.5g\n", p.Cmp.Elouts[0].Control,
				p.Tin, p.Cmp.Elouts[0].Sysv, p.Q, p.E*p.PLC, G)
		}
	}
}

/* --------------------------- */

// dyint は PUMP の日集計をリセットする（月・時刻別集計 MtEdy は対象外）。
func (s *pumpSum) dyint() {
	s.Qdy.dyint()
	s.Edy.dyint()
	s.Gdy.dyint()
}

// monint は PUMP の月集計をリセットする（月・時刻別集計 MtEdy は対象外）。
func (s *pumpSum) monint() {
	s.Qdy.monint()
	s.Edy.monint()
	s.Gdy.monint()
}

/*
pumpdyint (Pump/Fan Daily Integration Initialization)

この関数は、ポンプまたはファンの日積算値（日ごとの熱量、エネルギー消費量、流量など）をリセットします。
これは、日単位でのポンプ・ファンの運転状況やエネルギー消費量を集計し、
熱搬送システムの性能評価やエネルギー消費量の分析に用いられます。

建築環境工学的な観点:
  - **日単位の性能評価**: ポンプやファンの運転状況は、日中の熱負荷変動に応じて大きく変化します。
    日積算値を集計することで、日ごとの熱搬送量、
    ポンプ・ファンの稼働時間、部分負荷運転の割合などを把握できます。
    これにより、特定の日の熱搬送特性を分析したり、
    ポンプ・ファンの運転効率を日単位で評価したりすることが可能になります。
  - **運用改善の指標**: 日積算データは、熱搬送システムの運用改善のための重要な指標となります。
    例えば、外気温度や熱負荷などの気象条件とポンプ・ファンのエネルギー消費量の関係を分析したり、
    設定温度や流量などの運用条件がポンプ・ファンの性能に与える影響を評価したりすることで、
    より効率的な運転方法を見つけることができます。
  - **データ集計の準備**: この関数は、新しい日の集計を開始する前に、
    前日のデータをクリアする役割を担います。
    `edyint`といった関数は、
    それぞれ熱量、エネルギー、流量などの日積算値をリセットするためのものです。

この関数は、ポンプやファンの運転状況とエネルギー消費量を日単位で詳細に分析し、
熱搬送システムの運用改善や省エネルギー対策の効果評価を行うための基礎的な役割を果たします。
*/
func pumpdyint(Pump []*PUMP) {
	for _, p := range Pump {
		p.dyint()
	}
}

/*
pumpmonint (Pump/Fan Monthly Integration Initialization)

この関数は、ポンプまたはファンの月積算値（月ごとの熱量、エネルギー消費量、流量など）をリセットします。
これは、月単位でのポンプ・ファンの運転状況やエネルギー消費量を集計し、
熱搬送システムの性能評価やエネルギー消費量の分析に用いられます。

建築環境工学的な観点:
  - **月単位の性能評価**: ポンプやファンの運転状況は、月単位で変動します。
    月積算値を集計することで、月ごとの熱搬送量、
    ポンプ・ファンの稼働時間、部分負荷運転の割合などを把握できます。
    これにより、特定の月の熱搬送特性を分析したり、
    ポンプ・ファンの運転効率を月単位で評価したりすることが可能になります。
  - **運用改善の指標**: 月積算データは、熱搬送システムの運用改善のための重要な指標となります。
    例えば、季節ごとの熱搬送量の傾向を把握したり、
    月ごとの気象条件とポンプ・ファンのエネルギー消費量の関係を分析したりすることで、
    より効率的な運転方法を見つけることができます。
  - **データ集計の準備**: この関数は、新しい月の集計を開始する前に、
    前月のデータをクリアする役割を担います。
    `edyint`といった関数は、
    それぞれ熱量、エネルギー、流量などの月積算値をリセットするためのものです。

この関数は、ポンプやファンの運転状況とエネルギー消費量を月単位で詳細に分析し、
熱搬送システムの運用改善や省エネルギー対策の効果評価を行うための基礎的な役割を果たします。
*/
func pumpmonint(Pump []*PUMP) {
	for _, p := range Pump {
		p.monint()
	}
}

/*
pumpday (Pump/Fan Daily and Monthly Data Aggregation)

この関数は、ポンプまたはファンの運転データ（熱量、エネルギー消費量、流量など）を、
日単位および月単位で集計します。
これにより、ポンプ・ファンの性能評価やエネルギー消費量の分析が可能になります。

建築環境工学的な観点:
  - **日次集計 (edaysum)**:
    日次集計は、ポンプやファンの運転状況を日単位で詳細に把握するために重要です。
    例えば、特定の日の熱負荷変動に対するポンプ・ファンの応答、
    あるいは日中のピーク負荷時の熱搬送量などを分析できます。
    これにより、日ごとの運用改善点を見つけ出すことが可能になります。
  - **月次集計 (emonsum)**:
    月次集計は、季節ごとの熱負荷変動や、
    ポンプ・ファンの年間を通じた熱搬送量の傾向を把握するために重要です。
    これにより、年間を通じた省エネルギー対策の効果を評価したり、
    熱搬送量の予測精度を向上させたりすることが可能になります。
  - **月・時刻のクロス集計 (emtsum)**:
    `MtEdy`のようなクロス集計は、
    特定の月における時間帯ごとのエネルギー消費量を分析するために用いられます。
    これにより、例えば、冬季の朝の時間帯に暖房負荷が集中する傾向があるか、
    あるいは夏季の夜間に給湯負荷が高いかなどを詳細に把握できます。
    これは、デマンドサイドマネジメントや、
    エネルギー供給計画を最適化する上で非常に有用な情報となります。
  - **データ分析の基礎**: この関数で集計されるデータは、
    ポンプやファンの性能評価、エネルギー消費量のベンチマーキング、
    省エネルギー対策の効果検証、そして運用改善のための意思決定の基礎となります。

この関数は、ポンプやファンの運転状況とエネルギー消費量を多角的に分析し、
熱搬送システムの運用改善や省エネルギー対策の効果評価を行うための重要なデータ集計機能を提供します。
*/
func pumpday(Simc *SIMCONTL, Mon, Day, ttmm int, Pump []*PUMP, Nday, SimDayend int) {
	for _, p := range Pump {
		// 日集計・月集計。運転判定は C 版と同じく機器の cmp->control
		// (出口の Elouts[0].Control は分岐経路の先頭などで機器と別に OFF になりうる)
		p.Qdy.sum(Simc, Mon, Day, ttmm, p.Cmp.Control, p.Q, Nday, SimDayend)
		p.Edy.sum(Simc, Mon, Day, ttmm, p.Cmp.Control, p.E, Nday, SimDayend)
		p.Gdy.sum(Simc, Mon, Day, ttmm, p.Cmp.Control, p.G, Nday, SimDayend)

		// 月・時刻のクロス集計
		p.MtEdy.sum(Mon, Day, ttmm, p.Cmp.Control, p.E)
	}
}

func pumpdyprt(fo io.Writer, id int, Pump []*PUMP) {
	pumpdmprt(fo, id, Pump, dmDay)
}

func pumpmonprt(fo io.Writer, id int, Pump []*PUMP) {
	pumpdmprt(fo, id, Pump, dmMon)
}

// pumpdmprt は pumpdyprt（k=dmDay）と pumpmonprt（k=dmMon）の共通本体。
func pumpdmprt(fo io.Writer, id int, Pump []*PUMP, k dmKind) {
	switch id {
	case 0:
		if len(Pump) > 0 {
			cfprintf(fo, "%s  %d\n", PUMP_TYPE, len(Pump))
		}
		for _, p := range Pump {
			cfprintf(fo, " %s 1 12\n", p.Name)
		}
	case 1:
		for _, p := range Pump {
			cfprintf(fo, "%s_Hq H d %s_Q Q f %s_tq h d %s_Qm q f\n",
				p.Name, p.Name, p.Name, p.Name)
			cfprintf(fo, "%s_He H d %s_E E f %s_te h d %s_Em e f\n",
				p.Name, p.Name, p.Name, p.Name)
			cfprintf(fo, "%s_Hg H d %s_G M f %s_tg h d %s_Gm m f\n\n",
				p.Name, p.Name, p.Name, p.Name)
		}
	default:
		for _, p := range Pump {
			cfprintf(fo, "%1d %3.1f ", p.Qdy.at(k).Hrs, p.Qdy.at(k).D)
			cfprintf(fo, "%1d %2.0f ", p.Qdy.at(k).Mxtime, p.Qdy.at(k).Mx)
			cfprintf(fo, "%1d %3.1f ", p.Edy.at(k).Hrs, p.Edy.at(k).D)
			cfprintf(fo, "%1d %2.0f ", p.Edy.at(k).Mxtime, p.Edy.at(k).Mx)
			cfprintf(fo, "%1d %3.1f ", p.Gdy.at(k).Hrs, p.Gdy.at(k).D)
			cfprintf(fo, "%1d %2.0f\n", p.Gdy.at(k).Mxtime, p.Gdy.at(k).Mx)
		}
	}
}
func pumpmtprt(Simc *SIMCONTL, fo io.Writer, id int, Pump []*PUMP, Mo, tt int) {
	switch id {
	case 0:
		if len(Pump) > 0 {
			cfprintf(fo, "%s %d\n", PUMP_TYPE, len(Pump))
		}
		for _, p := range Pump {
			cfprintf(fo, " %s 1 1\n", p.Name)
		}
	case 1:
		for _, p := range Pump {
			cfprintf(fo, "%s_E E f \n", p.Name)
		}
	default:
		for _, p := range Pump {
			cfprintf(fo, " %.2f \n", p.MtEdy[Mo-1][tt-1].D*Simc.CffKWh)
		}
	}
}

func NewPFCMP() *PFCMP {
	Pfcmp := new(PFCMP)
	Pfcmp.pftype = ' '
	Pfcmp.Type = ""
	matinit(Pfcmp.dblcoeff[:], 5)
	return Pfcmp
}

/*
PFcmpdata (Pump/Fan Characteristic Data)

この関数は、ポンプおよびファンの部分負荷特性曲線に関するデータを、
外部ファイル（`pumpfanlst.efl`）から読み込みます。
これらのデータは、機器が定格流量よりも少ない流量で運転される場合に、
消費電力がどのように変化するかをモデル化するために不可欠です。

建築環境工学的な観点:
  - **部分負荷特性の重要性**: 実際の建物では、ポンプやファンが定格能力で運転される時間は限られており、
    多くの場合、部分負荷で運転されます。
    部分負荷時の消費電力を正確に評価することは、
    システム全体のエネルギー消費量予測の精度向上に不可欠です。
  - **経験式または近似式**: `pumpfanlst.efl`ファイルには、
    ポンプやファンの部分負荷特性を近似するための多項式係数（`dblcoeff`）が格納されています。
    これらの係数は、機器メーカーのデータや実測データに基づいて作成された経験式や近似式を表します。
  - **機器選定と省エネルギー**: 部分負荷特性を考慮することで、
  - **変流量制御の効果**: 変流量制御（VAVシステムなど）を導入した場合の省エネルギー効果を定量的に評価できます。
    流量を絞ることで消費電力が大幅に削減される機器は、変流量制御に適しています。
  - **機器選定の最適化**: 部分負荷時の効率が良い機器を選定することで、
    実際の運用におけるエネルギー消費量を削減できます。
  - **データ管理の外部化**: 部分負荷特性データを外部ファイルから読み込むことで、
    プログラムの柔軟性が高まります。
    新しい機器の特性を追加したり、既存の機器の特性を変更したりする際に、
    プログラムコードを修正することなく対応できます。

この関数は、ポンプやファンの部分負荷運転時のエネルギー消費量を正確にモデル化し、
熱搬送システムや空調システムの省エネルギー設計、
および運用改善のための意思決定に不可欠な役割を果たします。
*/
// PFcmpdata はポンプ・ファンの部分負荷特性を pumpfanlst.efl から読み取る。
//
// 戻り値は DTO(PumpFanCurveSpec のリスト)で、buildEqcat に値として渡される。
// ファイルが無い場合は空リストを返すので、`EqcatInput.PumpFanCurves` に
// 特性式係数を直接書けばファイル無しでも PUMP/FAN を定義できる。
//
// efl はカタログの置き場(efl_path。EntryOptions.CatalogFS)。
func PFcmpdata(efl fs.FS, ferr msgOut) []PumpFanCurveSpec {
	fl, err := efl.Open("pumpfanlst.efl")
	if err != nil {
		// ファイルが見つからない場合は空のリストを返す
		return make([]PumpFanCurveSpec, 0)
	}
	defer fl.Close()

	return parsePumpfanlst(fl, ferr)
}

// parsePumpfanlst は pumpfanlst.efl の内容を解釈して
// ポンプ・ファンの部分負荷特性カタログの DTO を返す。
//
// 1件は `<PUMP|FAN> <タイプ> <係数…> ;`。`!` で始まる行はコメント、`*` で終わる。
func parsePumpfanlst(fl io.Reader, ferr msgOut) []PumpFanCurveSpec {
	var s string
	var c rune
	var i int

	Pfcmp := make([]PumpFanCurveSpec, 0)

	for {
		_, err := fmt.Fscanf(fl, "%s", &s)
		if err == io.EOF {
			break
		}
		if err != nil {
			// 空行などによる "unexpected newline" エラーは無視して継続
			continue
		}
		if s[0] == '*' {
			break
		}

		if s == "!" || (len(s) > 0 && s[0] == '!') {
			// コメント行をスキップ（行末まで読み飛ばす）
			for {
				_, err = fmt.Fscanf(fl, "%c", &c)
				if err != nil || c == '\n' {
					break
				}
			}
		} else {
			var pfcmp PumpFanCurveSpec

			switch s {
			case string(PUMP_TYPE), string(FAN_TYPE):
				pfcmp.Kind = s
			default:
				// C版は表示して続行する(種別の無い特性として登録される)。Go 版は入力エラー
				inputErrorExit(ferr, "<pumpfanlst.efl>",
					fmt.Sprintf("%s 不明な種別です(各行は PUMP または FAN で始め、型名・係数を書いて ; で終えます)", s), 1)
			}

			_, err = fmt.Fscanf(fl, "%s", &s)
			if err != nil {
				break
			}

			pfcmp.Type = s

			i = 0
			for {
				_, err = fmt.Fscanf(fl, "%s", &s)
				if err != nil || s[0] == ';' {
					break
				}

				if i >= len(pfcmp.Coeff) {
					inputErrorExit(ferr, "<pumpfanlst.efl>",
						fmt.Sprintf("%s %s: 係数が多すぎます(%d 個まで)", pfcmp.Kind, pfcmp.Type, len(pfcmp.Coeff)), 1)
				}
				var err error
				pfcmp.Coeff[i], err = strconv.ParseFloat(s, 64)
				if err != nil {
					inputErrorExit(ferr, "<pumpfanlst.efl>",
						fmt.Sprintf("%s %s: 係数 %s が数値ではありません", pfcmp.Kind, pfcmp.Type, s), 1)
				}
				i++
			}

			Pfcmp = append(Pfcmp, pfcmp)
		}
	}

	return Pfcmp
}

// buildPumpFanCurves はポンプ・ファン部分負荷特性の DTO から
// 内部モデル PFCMP を作る。
//
// DTO 内蔵のカタログ(embedded)を先に置くので、同じ Kind/Type があれば
// そちらが先に見つかる。
func buildPumpFanCurves(embedded, catalog []PumpFanCurveSpec) []*PFCMP {
	list := make([]*PFCMP, 0, len(embedded)+len(catalog))
	for _, specs := range [][]PumpFanCurveSpec{embedded, catalog} {
		for i := range specs {
			s := &specs[i]
			pf := NewPFCMP()
			switch EqpType(s.Kind) {
			case PUMP_TYPE:
				pf.pftype = PUMP_PF
			case FAN_TYPE:
				pf.pftype = FAN_PF
			}
			pf.Type = s.Type
			pf.dblcoeff = s.Coeff
			list = append(list, pf)
		}
	}
	return list
}

// checkPumpCatType は PUMP / FAN カタログの `type=` を確かめる(Go 独自の検査)。
//
// `type=` が無い、または pumpfanlst.efl(部分負荷特性カタログ)に無い型名のとき、
// C版は計算の各時刻に `PUMP oir FAN <PumpFanPLC> PFtype=F type=(null)` と表示して
// 部分負荷特性を 0(=ポンプ・ファンの発熱 0)として計算を続ける。Go 版は構築時に入力エラーで止める。
// `type=P`(太陽電池駆動ポンプ)は電力を 0 として扱い部分負荷特性を使わないので、カタログに無くてよい。
func checkPumpCatType(c *PUMPCA, kind string, pfcmp []*PFCMP, ferr msgOut) {
	if c.Type == "" {
		inputErrorExit(ferr, "<Eqcadata>",
			fmt.Sprintf("%s %s: type= がありません(%s)", kind, c.name, pumpTypeChoices(kind, pfcmp)), 1)
	}
	if c.Type != "P" && c.pfcmp == nil {
		inputErrorExit(ferr, "<Eqcadata>",
			fmt.Sprintf("%s %s: type=%s は pumpfanlst.efl にありません(%s)", kind, c.name, c.Type, pumpTypeChoices(kind, pfcmp)), 1)
	}
	if c.Type == "P" && c.pftype != PUMP_PF {
		inputErrorExit(ferr, "<Eqcadata>",
			fmt.Sprintf("%s %s: type=P(太陽電池駆動)は PUMP だけで使えます(%s)", kind, c.name, pumpTypeChoices(kind, pfcmp)), 1)
	}
}

// pumpTypeChoices は PUMP / FAN の `type=` に書ける型名の案内を返す。
func pumpTypeChoices(kind string, pfcmp []*PFCMP) string {
	var pftype rune = FAN_PF
	if EqpType(kind) == PUMP_TYPE {
		pftype = PUMP_PF
	}
	var names []string
	for _, pf := range pfcmp {
		if pf.pftype == pftype {
			names = append(names, pf.Type)
		}
	}
	if pftype == PUMP_PF {
		names = append(names, "P(太陽電池駆動)")
	}
	return "書ける型: " + strings.Join(names, " ")
}
