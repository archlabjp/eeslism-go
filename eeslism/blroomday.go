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

/* roomday.c */

package eeslism

import (
	"fmt"
	"io"
)

type roomdayStateT struct {
	oldday int
	oldMon int
}

type rmdyprintStateT struct {
	id int
}

type rmmonprintStateT struct {
	id int
}

/*
Roomday (Room Daily and Monthly Data Aggregation)

この関数は、各室の熱的データ（室温、絶対湿度、相対湿度、平均表面温度、熱負荷など）を、
日単位および月単位で集計します。
これにより、室の熱的挙動、快適性、およびエネルギー消費量の詳細な分析が可能になります。

建築環境工学的な観点:
  - **日次集計**: 日次集計は、室の熱的挙動を日単位で詳細に把握するために重要です。
    例えば、日中のピーク負荷時の室温や湿度、
    あるいは暖房・冷房負荷の変動などを分析できます。
    これにより、日ごとの運用改善点を見つけ出すことが可能になります。
  - `Trdy`, `xrdy`, `RHdy`, `Tsavdy`: 室温、絶対湿度、相対湿度、平均表面温度の日平均値や最大・最小値。
  - `Qdys`, `Qdyl`, `Qdyt`: 顕熱、潜熱、全熱の日積算値。
  - `SQi`, `Tsdy`: 各表面からの熱量、表面温度の日積算値。
  - **月次集計**: 月次集計は、季節ごとの熱負荷変動や、
    室の年間を通じたエネルギー消費量の傾向を把握するために重要です。
    これにより、年間を通じた省エネルギー対策の効果を評価したり、
    熱負荷の予測精度を向上させたりすることが可能になります。
  - `mTrdy`, `mxrdy`, `mRHdy`, `mTsavdy`: 月平均値。
  - `mQdys`, `mQdyl`, `mQdyt`: 月積算値。
  - **太陽光発電の集計**: `Rdpnl`（放射パネル）に関連するデータとして、
    太陽電池パネルの温度（`TPVdy`, `mTPVdy`）や発電量（`PVdy`, `mPVdy`）も集計されます。
    これにより、太陽光発電システムの性能評価や、
    建物全体のエネルギー収支への貢献度を評価できます。
  - **データ分析の基礎**: この関数で集計されるデータは、
    室の熱的性能評価、熱負荷のベンチマーキング、
    省エネルギー対策の効果検証、そして運用改善のための意思決定の基礎となります。

この関数は、室の熱的挙動とエネルギー消費量を多角的に分析し、
快適性向上や省エネルギー対策の効果評価を行うための重要なデータ集計機能を提供します。
*/
func Roomday(Simc *SIMCONTL, Mon int, Day int, Nday int, ttmm int, Rm []*ROOM, Rdp []*RDPNL, Simdayend int) {
	// 日集計
	if Nday != Simc.Runtime.RoomdayState.oldday {
		for i := range Rm {
			Room := Rm[i]

			Room.Trdy.dyint()
			Room.xrdy.dyint()
			Room.RHdy.dyint()
			Room.Tsavdy.dyint()

			R := Room.rmld
			if R != nil {
				R.Qdys.dyint()
				R.Qdyl.dyint()
				R.Qdyt.dyint()
			}

			for j := 0; j < Room.Nasup; j++ {
				A := Room.Arsp[j]
				A.Qdys.dyint()
				A.Qdyl.dyint()
				A.Qdyt.dyint()
			}

			for j := 0; j < Room.N; j++ {
				Sd := Room.rsrf[j]
				Sd.SQi.dyint()
				Sd.Tsdy.dyint()
			}
		}

		for i := range Rdp {
			Rdpnl := Rdp[i]
			Rdpnl.Tpody.dyint()
			Rdpnl.Tpidy.dyint()
			Rdpnl.Qdy.dyint()
			Rdpnl.Scoldy.dyint()
			Rdpnl.TPVdy.dyint()
			Rdpnl.PVdy.dyint()
		}

		Simc.Runtime.RoomdayState.oldday = Nday
	}

	// 月集計
	if Mon != Simc.Runtime.RoomdayState.oldMon {
		//printf("リセット\n") ;
		for i := range Rm {
			Room := Rm[i]

			Room.Trdy.monint()
			Room.xrdy.monint()
			Room.RHdy.monint()
			Room.Tsavdy.monint()

			R := Room.rmld
			if R != nil {
				R.Qdys.monint()
				R.Qdyl.monint()
				R.Qdyt.monint()
			}

			for j := 0; j < Room.Nasup; j++ {
				A := Room.Arsp[j]
				A.Qdys.monint()
				A.Qdyl.monint()
				A.Qdyt.monint()
			}

			for j := 0; j < Room.N; j++ {
				Sd := Room.rsrf[j]
				Sd.SQi.monint()
				Sd.Tsdy.monint()
			}
		}

		for i := range Rdp {
			Rdpnl := Rdp[i]
			Rdpnl.Tpody.monint()
			Rdpnl.Tpidy.monint()
			Rdpnl.Qdy.monint()
			Rdpnl.Scoldy.monint()
			Rdpnl.TPVdy.monint()
			Rdpnl.PVdy.monint()
		}

		Simc.Runtime.RoomdayState.oldMon = Mon
	}

	// 日集計・月集計
	for i := range Rm {
		Room := Rm[i]
		Room.Trdy.sum(Mon, Day, ttmm, ON_SW, Room.Tr, Nday, Simdayend)
		Room.xrdy.sum(Mon, Day, ttmm, ON_SW, Room.xr, Nday, Simdayend)
		Room.RHdy.sum(Mon, Day, ttmm, ON_SW, Room.RH, Nday, Simdayend)
		Room.Tsavdy.sum(Mon, Day, ttmm, ON_SW, Room.Tsav, Nday, Simdayend)

		R := Room.rmld
		if R != nil {
			R.Qdys.sum(Simc, Mon, Day, ttmm, ON_SW, R.Qs, Nday, Simdayend)
			R.Qdyl.sum(Simc, Mon, Day, ttmm, ON_SW, R.Ql, Nday, Simdayend)
			R.Qdyt.sum(Simc, Mon, Day, ttmm, ON_SW, R.Qt, Nday, Simdayend)
		}
		for j := 0; j < Room.Nasup; j++ {
			A := Room.Arsp[j]
			A.Qdys.sum(Simc, Mon, Day, ttmm, ON_SW, A.Qs, Nday, Simdayend)
			A.Qdyl.sum(Simc, Mon, Day, ttmm, ON_SW, A.Ql, Nday, Simdayend)
			A.Qdyt.sum(Simc, Mon, Day, ttmm, ON_SW, A.Qt, Nday, Simdayend)
		}

		for j := 0; j < Room.N; j++ {
			Sd := Room.rsrf[j]
			Sd.Tsdy.sum(Mon, Day, ttmm, ON_SW, Sd.Ts, Nday, Simdayend)
			Sd.SQi.sum(Simc, Mon, Day, ttmm, ON_SW, Sd.Qi, Nday, Simdayend)
		}
	}

	for i := range Rdp {
		Rdpnl := Rdp[i]

		Rdpnl.Tpody.sum(Mon, Day, ttmm, Rdpnl.cmp.Control, Rdpnl.Tpo, Nday, Simdayend)
		Rdpnl.Tpidy.sum(Mon, Day, ttmm, Rdpnl.cmp.Control, Rdpnl.Tpi, Nday, Simdayend)
		Rdpnl.Qdy.sum(Simc, Mon, Day, ttmm, Rdpnl.cmp.Control, Rdpnl.Q, Nday, Simdayend)
		Rdpnl.Scoldy.sumNotOpe(Simc, Mon, Day, ttmm, Rdpnl.sd[0].Iwall*Rdpnl.sd[0].A, Nday, Simdayend)

		control := OFF_SW
		if Rdpnl.sd[0].PVwall.Power > 0. {
			control = ON_SW
		}

		Rdpnl.TPVdy.sum(Mon, Day, ttmm, control, Rdpnl.sd[0].PVwall.TPV, Nday, Simdayend)
		Rdpnl.PVdy.sumNotOpe(Simc, Mon, Day, ttmm, Rdpnl.sd[0].PVwall.Power, Nday, Simdayend)

		// 月・時刻のクロス集計
		Rdpnl.mtPVdy.sum(Mon, Day, ttmm, control, Rdpnl.sd[0].PVwall.Power)
	}
}

/* ------------------------------------------------------- */

/*
Rmdyprint (Room Daily Output)

この関数は、各室の熱的データ（室温、絶対湿度、相対湿度、平均表面温度、熱負荷など）の
日積算値を整形して出力します。
これにより、日単位での室の熱的挙動を詳細に分析できます。

建築環境工学的な観点:
  - **日単位の熱的挙動の把握**: 日積算値を出力することで、
    日ごとの室温や湿度の変動、暖房・冷房負荷の推移などを把握できます。
    これにより、特定の日の熱負荷特性を分析したり、
    空調システムの運転状況を評価したりすることが可能になります。
  - **出力形式の制御**: `Simc.Runtime.RmdyprintState.id`によって出力形式を制御し、
    ヘッダー情報（`tttldyprint`）やカテゴリ情報（`-cat`）を出力します。
    これにより、出力データを解析ツールなどで利用しやすくなります。
  - **熱負荷の分類**: 出力されるデータには、
    室温、絶対湿度、相対湿度、平均表面温度の日平均値や最大・最小値、
    顕熱、潜熱、全熱の日積算値、
    各表面からの熱量、表面温度の日積算値などが含まれます。
    これにより、熱負荷の発生源を詳細に分析できます。
  - **放射パネルと太陽光発電のデータ**: 放射パネルからの熱量や、
    太陽電池パネルの温度・発電量の日積算値も出力されます。
    これにより、これらのシステムの性能評価や、
    室の熱負荷への貢献度を評価できます。

この関数は、室の熱的挙動とエネルギー消費量を日単位で詳細に分析し、
快適性向上や省エネルギー対策の効果評価を行うための重要なデータ出力機能を提供します。
*/
func Rmdyprint(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Rm []*ROOM) {
	if Simc.Runtime.RmdyprintState.id == 0 && len(Rm) > 0 {
		Simc.Runtime.RmdyprintState.id++

		ttldyprint(fo, mrk, Simc)
		fmt.Fprintf(fo, "-cat\n")
		fmt.Fprintf(fo, "%s %d\n", ROOM_TYPE, len(Rm))

		for i := range Rm {
			Room := Rm[i]

			var Nload int
			if Room.rmld != nil {
				Nload = 24
			} else {
				Nload = 0
			}

			fmt.Fprintf(fo, " %s 5 %d 24 %d %d %d\n", Room.Name,
				24+Nload+6*Room.Nasup+2*len(Room.rmpnl),
				Nload, 6*Room.Nasup, 2*len(Room.rmpnl))
		}
		fmt.Fprintf(fo, "*\n#\n")
	}

	if Simc.Runtime.RmdyprintState.id == 1 && len(Rm) > 0 {
		Simc.Runtime.RmdyprintState.id++

		for i := range Rm {
			Room := Rm[i]

			fmt.Fprintf(fo, "%s_Ht H d %s_Tr T f %s_ttn h d %s_Trn t f %s_ttm h d %s_Trm t f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)
			fmt.Fprintf(fo, "%s_Hx H d %s_xr X f %s_txn h d %s_xrn x f %s_txm h d %s_xrm x f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)
			fmt.Fprintf(fo, "%s_Hr H d %s_RH R f %s_trn h d %s_RHn r f %s_trm h d %s_RHm r f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)
			fmt.Fprintf(fo, "%s_Hs H d %s_Ts T f %s_tsn h d %s_Tsn t f %s_tsm h d %s_Tsm t f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)

			if Room.rmld != nil {
				fmt.Fprintf(fo, "%s_Hsh H d %s_Lsh Q f %s_Hsc H d %s_Lsc Q f ",
					Room.Name, Room.Name, Room.Name, Room.Name)
				fmt.Fprintf(fo, "%s_tsh h d %s_Lqsh q f %s_tsc h d %s_Lqsc q f\n",
					Room.Name, Room.Name, Room.Name, Room.Name)

				fmt.Fprintf(fo, "%s_Hlh H d %s_Llh Q f %s_Hlc H d %s_Llc Q f ",
					Room.Name, Room.Name, Room.Name, Room.Name)
				fmt.Fprintf(fo, "%s_tlh h d %s_Lqlh q f %s_tlc h d %s_Lqlc q f\n",
					Room.Name, Room.Name, Room.Name, Room.Name)

				fmt.Fprintf(fo, "%s_Hth H d %s_Lth Q f %s_Htc H d %s_Ltc Q f ",
					Room.Name, Room.Name, Room.Name, Room.Name)
				fmt.Fprintf(fo, "%s_tth h d %s_Lqth q f %s_ttc h d %s_Lqtc q f\n",
					Room.Name, Room.Name, Room.Name, Room.Name)
			}

			if Room.Nasup > 0 {
				for j := 0; j < Room.Nasup; j++ {
					Ei := Room.cmp.Elins[len(Room.achr)+len(Room.rmpnl)+j]

					if Ei.Lpath == nil {
						fmt.Fprintf(fo, "%s:%d_Qash Q f %s:%d_Qasc Q f ",
							Room.Name, j, Room.Name, j)
						fmt.Fprintf(fo, "%s:%d_Qalh Q f %s:%d_Qalc Q f ",
							Room.Name, j, Room.Name, j)
						fmt.Fprintf(fo, "%s:%d_Qath Q f %s:%d_Qatc Q f\n",
							Room.Name, j, Room.Name, j)
					} else {
						lpathName := get_string_or_null(Ei.Lpath.Name)
						fmt.Fprintf(fo, "%s:%s_Qash Q f %s:%s_Qasc Q f ",
							Room.Name, lpathName, Room.Name, lpathName)
						fmt.Fprintf(fo, "%s:%s_Qalh Q f %s:%s_Qalc Q f ",
							Room.Name, lpathName, Room.Name, lpathName)
						fmt.Fprintf(fo, "%s:%s_Qath Q f %s:%s_Qatc Q f\n",
							Room.Name, lpathName, Room.Name, lpathName)
					}
				}
			}
			for j := 0; j < len(Room.rmpnl); j++ {
				rpnl := Room.rmpnl[j]
				fmt.Fprintf(fo, "%s:%s_Qh Q f %s:%s_Qc Q f ", Room.Name, rpnl.pnl.Name,
					Room.Name, rpnl.pnl.Name)
			}
			fmt.Fprintf(fo, "\n")
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	for i := range Rm {
		Room := Rm[i]

		fmt.Fprintf(fo, "%1d %4.2f %1d %4.2f %1d %4.2f ",
			Room.Trdy.Day.Hrs, Room.Trdy.Day.M, Room.Trdy.Day.Mntime,
			Room.Trdy.Day.Mn, Room.Trdy.Day.Mxtime, Room.Trdy.Day.Mx)
		fmt.Fprintf(fo, "%1d %5.4f %1d %5.4f %1d %5.4f\n",
			Room.xrdy.Day.Hrs, Room.xrdy.Day.M, Room.xrdy.Day.Mntime,
			Room.xrdy.Day.Mn, Room.xrdy.Day.Mxtime, Room.xrdy.Day.Mx)
		fmt.Fprintf(fo, "%1d %2.0f %1d %2.0f %1d %2.0f ",
			Room.RHdy.Day.Hrs, Room.RHdy.Day.M, Room.RHdy.Day.Mntime,
			Room.RHdy.Day.Mn, Room.RHdy.Day.Mxtime, Room.RHdy.Day.Mx)
		fmt.Fprintf(fo, "%1d %4.2f %1d %4.2f %1d %4.2f\n",
			Room.Tsavdy.Day.Hrs, Room.Tsavdy.Day.M, Room.Tsavdy.Day.Mntime,
			Room.Tsavdy.Day.Mn, Room.Tsavdy.Day.Mxtime, Room.Tsavdy.Day.Mx)

		R := Room.rmld
		if R != nil {
			fmt.Fprintf(fo, "%1d %.2f ", R.Qdys.Day.Hhr, R.Qdys.Day.H)
			fmt.Fprintf(fo, "%1d %.2f ", R.Qdys.Day.Chr, R.Qdys.Day.C)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdys.Day.Hmxtime, R.Qdys.Day.Hmx)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdys.Day.Cmxtime, R.Qdys.Day.Cmx)

			fmt.Fprintf(fo, "%1d %.2f ", R.Qdyl.Day.Hhr, R.Qdyl.Day.H)
			fmt.Fprintf(fo, "%1d %.2f ", R.Qdyl.Day.Chr, R.Qdyl.Day.C)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdyl.Day.Hmxtime, R.Qdyl.Day.Hmx)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdyl.Day.Cmxtime, R.Qdyl.Day.Cmx)

			fmt.Fprintf(fo, "%1d %.2f ", R.Qdyt.Day.Hhr, R.Qdyt.Day.H)
			fmt.Fprintf(fo, "%1d %.2f ", R.Qdyt.Day.Chr, R.Qdyt.Day.C)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdyt.Day.Hmxtime, R.Qdyt.Day.Hmx)
			fmt.Fprintf(fo, "%4d %2.0f\n", R.Qdyt.Day.Cmxtime, R.Qdyt.Day.Cmx)
		}
		if Room.Nasup > 0 {
			for j := 0; j < Room.Nasup; j++ {
				A := Room.Arsp[j]
				fmt.Fprintf(fo, "%3.1f %.2f ", A.Qdys.Day.H, A.Qdys.Day.C)
				fmt.Fprintf(fo, "%3.1f %.2f ", A.Qdyl.Day.H, A.Qdyl.Day.C)
				fmt.Fprintf(fo, "%3.1f %.2f ", A.Qdyt.Day.H, A.Qdyt.Day.C)
			}
			fmt.Fprintf(fo, "\n")
		}
		if len(Room.rmpnl) > 0 {
			for j := 0; j < len(Room.rmpnl); j++ {
				rpnl := Room.rmpnl[j]
				fmt.Fprintf(fo, "%.2f %.2f\n", -rpnl.pnl.Qdy.Day.C, -rpnl.pnl.Qdy.Day.H)
			}
		}
		fmt.Fprintf(fo, "\n")
	}
}

/*
Rmmonprint (Room Monthly Output)

この関数は、各室の熱的データ（室温、絶対湿度、相対湿度、平均表面温度、熱負荷など）の
月積算値を整形して出力します。
これにより、月単位での室の熱的挙動を詳細に分析できます。

建築環境工学的な観点:
  - **月単位の熱的挙動の把握**: 月積算値を出力することで、
    月ごとの室温や湿度の変動、暖房・冷房負荷の推移などを把握できます。
    これにより、特定の月の熱負荷特性を分析したり、
    空調システムの運転状況を評価したりすることが可能になります。
  - **出力形式の制御**: `Simc.Runtime.RmmonprintState.id`によって出力形式を制御し、
    ヘッダー情報（`tttldyprint`）やカテゴリ情報（`-cat`）を出力します。
    これにより、出力データを解析ツールなどで利用しやすくなります。
  - **熱負荷の分類**: 出力されるデータには、
    室温、絶対湿度、相対湿度、平均表面温度の月平均値や最大・最小値、
    顕熱、潜熱、全熱の月積算値、
    各表面からの熱量、表面温度の月積算値などが含まれます。
    これにより、熱負荷の発生源を詳細に分析できます。
  - **放射パネルと太陽光発電のデータ**: 放射パネルからの熱量や、
    太陽電池パネルの温度・発電量の月積算値も出力されます。
    これにより、これらのシステムの性能評価や、
    室の熱負荷への貢献度を評価できます。

この関数は、室の熱的挙動とエネルギー消費量を月単位で詳細に分析し、
快適性向上や省エネルギー対策の効果評価を行うための重要なデータ出力機能を提供します。
*/
func Rmmonprint(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Rm []*ROOM) {

	Nroom := len(Rm)

	if Simc.Runtime.RmmonprintState.id == 0 && Nroom > 0 {
		Simc.Runtime.RmmonprintState.id++

		ttldyprint(fo, mrk, Simc)
		fmt.Fprintf(fo, "-cat\n")
		fmt.Fprintf(fo, "%s %d\n", ROOM_TYPE, Nroom)

		for i := 0; i < Nroom; i++ {
			Room := Rm[i]

			var Nload int
			if Room.rmld != nil {
				Nload = 24
			} else {
				Nload = 0
			}
			fmt.Fprintf(fo, " %s 5 %d 24 %d %d %d\n", Room.Name,
				24+Nload+6*Room.Nasup+2*len(Room.rmpnl),
				Nload, 6*Room.Nasup, 2*len(Room.rmpnl))
		}
		fmt.Fprintf(fo, "*\n#\n")
	}

	if Simc.Runtime.RmmonprintState.id == 1 && Nroom > 0 {
		Simc.Runtime.RmmonprintState.id++

		for i := 0; i < Nroom; i++ {
			Room := Rm[i]

			fmt.Fprintf(fo, "%s_Ht H d %s_Tr T f %s_ttn h d %s_Trn t f %s_ttm h d %s_Trm t f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)
			fmt.Fprintf(fo, "%s_Hx H d %s_xr X f %s_txn h d %s_xrn x f %s_txm h d %s_xrm x f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)
			fmt.Fprintf(fo, "%s_Hr H d %s_RH R f %s_trn h d %s_RHn r f %s_trm h d %s_RHm r f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)
			fmt.Fprintf(fo, "%s_Hs H d %s_Ts T f %s_tsn h d %s_Tsn t f %s_tsm h d %s_Tsm t f\n",
				Room.Name, Room.Name, Room.Name, Room.Name, Room.Name, Room.Name)

			if Room.rmld != nil {
				fmt.Fprintf(fo, "%s_Hsh H d %s_Lsh Q f %s_Hsc H d %s_Lsc Q f ",
					Room.Name, Room.Name, Room.Name, Room.Name)
				fmt.Fprintf(fo, "%s_tsh h d %s_Lqsh q f %s_tsc h d %s_Lqsc q f\n",
					Room.Name, Room.Name, Room.Name, Room.Name)

				fmt.Fprintf(fo, "%s_Hlh H d %s_Llh Q f %s_Hlc H d %s_Llc Q f ",
					Room.Name, Room.Name, Room.Name, Room.Name)
				fmt.Fprintf(fo, "%s_tlh h d %s_Lqlh q f %s_tlc h d %s_Lqlc q f\n",
					Room.Name, Room.Name, Room.Name, Room.Name)

				fmt.Fprintf(fo, "%s_Hth H d %s_Lth Q f %s_Htc H d %s_Ltc Q f ",
					Room.Name, Room.Name, Room.Name, Room.Name)
				fmt.Fprintf(fo, "%s_tth h d %s_Lqth q f %s_ttc h d %s_Lqtc q f\n",
					Room.Name, Room.Name, Room.Name, Room.Name)
			}

			if Room.Nasup > 0 {
				for j := 0; j < Room.Nasup; j++ {
					Ei := Room.cmp.Elins[len(Room.achr)+len(Room.rmpnl)+j]

					if Ei.Lpath == nil {
						fmt.Fprintf(fo, "%s:%d_Qash Q f %s:%d_Qasc Q f ",
							Room.Name, j, Room.Name, j)
						fmt.Fprintf(fo, "%s:%d_Qalh Q f %s:%d_Qalc Q f ",
							Room.Name, j, Room.Name, j)
						fmt.Fprintf(fo, "%s:%d_Qath Q f %s:%d_Qatc Q f\n",
							Room.Name, j, Room.Name, j)
					} else {
						lpathName := get_string_or_null(Ei.Lpath.Name)
						fmt.Fprintf(fo, "%s:%s_Qash Q f %s:%s_Qasc Q f ",
							Room.Name, lpathName, Room.Name, lpathName)
						fmt.Fprintf(fo, "%s:%s_Qalh Q f %s:%s_Qalc Q f ",
							Room.Name, lpathName, Room.Name, lpathName)
						fmt.Fprintf(fo, "%s:%s_Qath Q f %s:%s_Qatc Q f\n",
							Room.Name, lpathName, Room.Name, lpathName)
					}
				}
			}
			for j := 0; j < len(Room.rmpnl); j++ {
				rpnl := Room.rmpnl[j]
				fmt.Fprintf(fo, "%s:%s_Qh Q f %s:%s_Qc Q f ", Room.Name, rpnl.pnl.Name,
					Room.Name, rpnl.pnl.Name)
			}
			fmt.Fprintf(fo, "\n")
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	for i := 0; i < Nroom; i++ {
		Room := Rm[i]

		fmt.Fprintf(fo, "%1d %4.2f %1d %4.2f %1d %4.2f ",
			Room.Trdy.Mon.Hrs, Room.Trdy.Mon.M, Room.Trdy.Mon.Mntime,
			Room.Trdy.Mon.Mn, Room.Trdy.Mon.Mxtime, Room.Trdy.Mon.Mx)
		fmt.Fprintf(fo, "%1d %5.4f %1d %5.4f %1d %5.4f\n",
			Room.xrdy.Mon.Hrs, Room.xrdy.Mon.M, Room.xrdy.Mon.Mntime,
			Room.xrdy.Mon.Mn, Room.xrdy.Mon.Mxtime, Room.xrdy.Mon.Mx)
		fmt.Fprintf(fo, "%1d %2.0f %1d %2.0f %1d %2.0f ",
			Room.RHdy.Mon.Hrs, Room.RHdy.Mon.M, Room.RHdy.Mon.Mntime,
			Room.RHdy.Mon.Mn, Room.RHdy.Mon.Mxtime, Room.RHdy.Mon.Mx)
		fmt.Fprintf(fo, "%1d %4.2f %1d %4.2f %1d %4.2f\n",
			Room.Tsavdy.Mon.Hrs, Room.Tsavdy.Mon.M, Room.Tsavdy.Mon.Mntime,
			Room.Tsavdy.Mon.Mn, Room.Tsavdy.Mon.Mxtime, Room.Tsavdy.Mon.Mx)

		R := Room.rmld
		if R != nil {
			fmt.Fprintf(fo, "%1d %3.1f ", R.Qdys.Mon.Hhr, R.Qdys.Mon.H)
			fmt.Fprintf(fo, "%1d %3.1f ", R.Qdys.Mon.Chr, R.Qdys.Mon.C)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdys.Mon.Hmxtime, R.Qdys.Mon.Hmx)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdys.Mon.Cmxtime, R.Qdys.Mon.Cmx)

			fmt.Fprintf(fo, "%1d %3.1f ", R.Qdyl.Mon.Hhr, R.Qdyl.Mon.H)
			fmt.Fprintf(fo, "%1d %3.1f ", R.Qdyl.Mon.Chr, R.Qdyl.Mon.C)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdyl.Mon.Hmxtime, R.Qdyl.Mon.Hmx)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdyl.Mon.Cmxtime, R.Qdyl.Mon.Cmx)

			fmt.Fprintf(fo, "%1d %3.1f ", R.Qdyt.Mon.Hhr, R.Qdyt.Mon.H)
			fmt.Fprintf(fo, "%1d %3.1f ", R.Qdyt.Mon.Chr, R.Qdyt.Mon.C)
			fmt.Fprintf(fo, "%4d %2.0f ", R.Qdyt.Mon.Hmxtime, R.Qdyt.Mon.Hmx)
			fmt.Fprintf(fo, "%4d %2.0f\n", R.Qdyt.Mon.Cmxtime, R.Qdyt.Mon.Cmx)
		}
		if Room.Nasup > 0 {
			for j := 0; j < Room.Nasup; j++ {
				A := Room.Arsp[j]
				fmt.Fprintf(fo, "%3.1f %3.1f ", A.Qdys.Mon.H, A.Qdys.Mon.C)
				fmt.Fprintf(fo, "%3.1f %3.1f ", A.Qdyl.Mon.H, A.Qdyl.Mon.C)
				fmt.Fprintf(fo, "%3.1f %3.1f ", A.Qdyt.Mon.H, A.Qdyt.Mon.C)
			}
			fmt.Fprintf(fo, "\n")
		}
		if len(Room.rmpnl) > 0 {
			for j := 0; j < len(Room.rmpnl); j++ {
				rpnl := Room.rmpnl[j]
				fmt.Fprintf(fo, "%3.1f %3.1f\n", -rpnl.pnl.Qdy.Mon.C, -rpnl.pnl.Qdy.Mon.H)
			}
		}
		fmt.Fprintf(fo, "\n")
	}
}

/*
paneldyprt (Panel Daily Output)

この関数は、放射パネル（床暖房など）および太陽電池パネルの
日積算値を整形して出力します。
これにより、日単位でのパネルの熱的挙動や発電性能を詳細に分析できます。

建築環境工学的な観点:
  - **放射パネルの性能評価**: 放射パネルは、
    輻射熱によって室内を暖めたり冷やしたりするシステムです。
    日積算値を出力することで、日ごとの熱供給量や熱除去量、
    パネル表面温度の推移などを把握できます。
    これにより、放射パネルの快適性や省エネルギー効果を評価できます。
  - **太陽電池パネルの性能評価**: 太陽電池パネルは、
    太陽光エネルギーを電力に変換するシステムです。
    日積算値を出力することで、日ごとの発電量、
    パネル表面温度の推移などを把握できます。
    これにより、太陽光発電システムの性能や、
    建物全体のエネルギー収支への貢献度を評価できます。
  - **出力形式の制御**: `id`によって出力形式を制御し、
    パネルの種類（床暖房パネル、太陽電池一体型など）に応じた適切な項目を出力します。
    これにより、出力データを解析ツールなどで利用しやすくなります。

この関数は、放射パネルおよび太陽電池パネルの熱的挙動や発電性能を日単位で詳細に分析し、
快適性向上や省エネルギー対策の効果評価を行うための重要なデータ出力機能を提供します。
*/
func paneldyprt(fo io.Writer, id int, _Rdpnl []*RDPNL) {
	paneldmprt(fo, id, _Rdpnl, dmDay)
}

/*
panelmonprt (Panel Monthly Output)

この関数は、放射パネル（床暖房など）および太陽電池パネルの
月積算値を整形して出力します。
これにより、月単位でのパネルの熱的挙動や発電性能を詳細に分析できます。

建築環境工学的な観点:
  - **放射パネルの性能評価**: 放射パネルは、
    輻射熱によって室内を暖めたり冷やしたりするシステムです。
    月積算値を出力することで、月ごとの熱供給量や熱除去量、
    パネル表面温度の推移などを把握できます。
    これにより、放射パネルの快適性や省エネルギー効果を評価できます。
  - **太陽電池パネルの性能評価**: 太陽電池パネルは、
    太陽光エネルギーを電力に変換するシステムです。
    月積算値を出力することで、月ごとの発電量、
    パネル表面温度の推移などを把握できます。
    これにより、太陽光発電システムの性能や、
    建物全体のエネルギー収支への貢献度を評価できます。
  - **出力形式の制御**: `id`によって出力形式を制御し、
    パネルの種類（床暖房パネル、太陽電池一体型など）に応じた適切な項目を出力します。
    これにより、出力データを解析ツールなどで利用しやすくなります。

この関数は、放射パネルおよび太陽電池パネルの熱的挙動や発電性能を月単位で詳細に分析し、
快適性向上や省エネルギー対策の効果評価を行うための重要なデータ出力機能を提供します。
*/
func panelmonprt(fo io.Writer, id int, _Rdpnl []*RDPNL) {
	paneldmprt(fo, id, _Rdpnl, dmMon)
}

// paneldmprt は paneldyprt（k=dmDay）と panelmonprt（k=dmMon）の共通本体。
func paneldmprt(fo io.Writer, id int, _Rdpnl []*RDPNL, k dmKind) {
	switch id {
	case 0:
		if len(_Rdpnl) > 0 {
			fmt.Fprintf(fo, "%s %d\n", RDPANEL_TYPE, len(_Rdpnl))
		}

		for i := range _Rdpnl {
			Rdpnl := _Rdpnl[i]
			Wall := Rdpnl.sd[0].mw.wall

			if Wall.WallType == WallType_P {
				// 床暖房パネルの場合
				fmt.Fprintf(fo, " %s 1 20\n", Rdpnl.Name)
			} else if Rdpnl.sd[0].PVwallFlg {
				//太陽電池一体型の場合
				fmt.Fprintf(fo, " %s 1 36\n", Rdpnl.Name)
			} else {
				// その他
				fmt.Fprintf(fo, " %s 1 28\n", Rdpnl.Name)
			}
		}

	case 1:
		for i := range _Rdpnl {
			Rdpnl := _Rdpnl[i]
			Wall := Rdpnl.sd[0].mw.wall

			fmt.Fprintf(fo, "%s_Hto H d %s_To T f ", Rdpnl.Name, Rdpnl.Name)
			fmt.Fprintf(fo, "%s_ttno h d %s_Ton t f %s_ttm h d %s_Tom t f ",
				Rdpnl.Name, Rdpnl.Name, Rdpnl.Name, Rdpnl.Name)
			fmt.Fprintf(fo, "%s_Ht H d %s_T T f ", Rdpnl.Name, Rdpnl.Name)
			fmt.Fprintf(fo, "%s_ttn h d %s_Tn t f %s_ttm h d %s_Tm t f ",
				Rdpnl.Name, Rdpnl.Name, Rdpnl.Name, Rdpnl.Name)
			fmt.Fprintf(fo, "%s_Hh H d %s_Qh Q f %s_Hc H d %s_Qc Q f",
				Rdpnl.Name, Rdpnl.Name, Rdpnl.Name, Rdpnl.Name)
			fmt.Fprintf(fo, "%s_th h d %s_qh q f %s_tc h d %s_qc q f\n",
				Rdpnl.Name, Rdpnl.Name, Rdpnl.Name, Rdpnl.Name)

			if Wall.WallType == WallType_C {
				fmt.Fprintf(fo, "%s_ScolHh H d %s_ScolQh Q f %s_ScolHc H d %s_ScolQc Q f",
					Rdpnl.Name, Rdpnl.Name, Rdpnl.Name, Rdpnl.Name)
				fmt.Fprintf(fo, "%s_Scolth h d %s_Scolqh q f %s_Scoltc h d %s_Scolqc q f\n",
					Rdpnl.Name, Rdpnl.Name, Rdpnl.Name, Rdpnl.Name)

				if Rdpnl.sd[0].PVwallFlg {
					fmt.Fprintf(fo, "%s_PVHt H d %s_TPV T f ", Rdpnl.Name, Rdpnl.Name)
					fmt.Fprintf(fo, "%s_PVttn h d %s_TPVn t f %s_PVttm h d %s_TPVm t f ",
						Rdpnl.Name, Rdpnl.Name, Rdpnl.Name, Rdpnl.Name)
					fmt.Fprintf(fo, "%s_PVH h d %s_E E f\n", Rdpnl.Name, Rdpnl.Name)
				}
			}
		}

	default:
		for i := range _Rdpnl {
			Rdpnl := _Rdpnl[i]
			Wall := Rdpnl.sd[0].mw.wall

			fmt.Fprintf(fo, "%1d %3.1f %1d %3.1f %1d %3.1f ",
				Rdpnl.Tpody.at(k).Hrs, Rdpnl.Tpody.at(k).M, Rdpnl.Tpody.at(k).Mntime,
				Rdpnl.Tpody.at(k).Mn, Rdpnl.Tpody.at(k).Mxtime, Rdpnl.Tpody.at(k).Mx)
			fmt.Fprintf(fo, "%1d %3.1f %1d %3.1f %1d %3.1f ",
				Rdpnl.Tpidy.at(k).Hrs, Rdpnl.Tpidy.at(k).M, Rdpnl.Tpidy.at(k).Mntime,
				Rdpnl.Tpidy.at(k).Mn, Rdpnl.Tpidy.at(k).Mxtime, Rdpnl.Tpidy.at(k).Mx)
			fmt.Fprintf(fo, "%1d %3.1f ", Rdpnl.Qdy.at(k).Hhr, Rdpnl.Qdy.at(k).H)
			fmt.Fprintf(fo, "%1d %3.1f ", Rdpnl.Qdy.at(k).Chr, Rdpnl.Qdy.at(k).C)
			fmt.Fprintf(fo, "%1d %2.0f ", Rdpnl.Qdy.at(k).Hmxtime, Rdpnl.Qdy.at(k).Hmx)
			fmt.Fprintf(fo, "%1d %2.0f\n", Rdpnl.Qdy.at(k).Cmxtime, Rdpnl.Qdy.at(k).Cmx)

			if Wall.WallType == WallType_C {
				fmt.Fprintf(fo, "%1d %3.1f ", Rdpnl.Scoldy.at(k).Hhr, Rdpnl.Scoldy.at(k).H)
				fmt.Fprintf(fo, "%1d %3.1f ", Rdpnl.Scoldy.at(k).Chr, Rdpnl.Scoldy.at(k).C)
				fmt.Fprintf(fo, "%1d %2.0f ", Rdpnl.Scoldy.at(k).Hmxtime, Rdpnl.Scoldy.at(k).Hmx)
				fmt.Fprintf(fo, "%1d %2.0f\n", Rdpnl.Scoldy.at(k).Cmxtime, Rdpnl.Scoldy.at(k).Cmx)

				if Rdpnl.sd[0].PVwallFlg {
					fmt.Fprintf(fo, "%1d %3.1f %1d %3.1f %1d %3.1f ",
						Rdpnl.TPVdy.at(k).Hrs, Rdpnl.TPVdy.at(k).M, Rdpnl.TPVdy.at(k).Mntime,
						Rdpnl.TPVdy.at(k).Mn, Rdpnl.TPVdy.at(k).Mxtime, Rdpnl.TPVdy.at(k).Mx)
					fmt.Fprintf(fo, "%1d %.1f\n", Rdpnl.PVdy.at(k).Hhr, Rdpnl.PVdy.at(k).H)
				}
			}
		}
	}
}

func panelmtprt(Simc *SIMCONTL, fo io.Writer, id int, Rdpnl []*RDPNL, Mo int, tt int) {
	switch id {
	case 0:
		if len(Rdpnl) > 0 {
			fmt.Fprintf(fo, "%s %d\n", RDPANEL_TYPE, len(Rdpnl))
		}
		for i := range Rdpnl {
			Rdpnl := Rdpnl[i]
			fmt.Fprintf(fo, " %s 1 1\n", Rdpnl.Name)
		}
	case 1:
		for i := range Rdpnl {
			Rdpnl := Rdpnl[i]
			fmt.Fprintf(fo, "%s_E E f \n", Rdpnl.Name)
		}
	default:
		for i := range Rdpnl {
			Rdpnl := Rdpnl[i]
			fmt.Fprintf(fo, " %.2f \n", Rdpnl.mtPVdy[Mo-1][tt-1].D*Simc.CffKWh)
		}
	}
}
