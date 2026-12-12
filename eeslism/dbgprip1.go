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

package eeslism

import (
	"fmt"
	"io"
)

/*
dprdayweek (Display Day of Week for Debugging)

この関数は、年間を通じた各日の曜日情報をデバッグ目的で出力します。
これは、スケジュール設定や気象データとの関連性を確認し、
シミュレーションの挙動を理解するために用いられます。

建築環境工学的な観点:
- **曜日情報の確認**: 建物のエネルギー消費量や室内環境は、
  曜日によって大きく変動します。
  例えば、平日はオフィスビルが稼働し、週末は住宅のエネルギー消費が増加する傾向があります。
  この関数は、`daywk`配列に格納された各日の曜日情報（0:日曜日, 1:月曜日など）を出力することで、
  スケジュール設定が意図通りに適用されているかを確認できます。
- **デバッグと検証**: シミュレーションが期待通りの結果を出さない場合、
  日付と曜日の対応関係の誤りが原因であることがあります。
  このデバッグ出力は、曜日情報が正しいかを確認し、
  問題の特定に役立ちます。
- **モデルの理解**: 曜日情報は、
  建物の運用パターンやエネルギー消費量を理解する上で重要です。
  この出力は、曜日ごとの挙動を視覚的に確認し、
  モデルの理解を深めるのに役立ちます。

この関数は、建物の熱的挙動を詳細に分析し、
シミュレーションの信頼性を確保するための重要なデバッグ機能を提供します。
*/
func dprdayweek(stdout io.Writer, daywk []int) {
	const dmax = 366

	fmt.Fprint(stdout, "---  Day of week -----\n   ")
	for d := 0; d < 8; d++ {
		fmt.Fprintf(stdout, "  %s=%d  ", DAYweek[d], d)
	}
	fmt.Fprintln(stdout)

	k := 1
	for d := 1; d < dmax; d++ {
		if FNNday(k, 1) == d {
			fmt.Fprintf(stdout, "\n%2d - ", k)
			k++
		}
		fmt.Fprintf(stdout, "%2d", daywk[d])
	}
	fmt.Fprintln(stdout)
}

/* ----------------------------------------------------------------- */

/*
dprschtable (Display Schedule Table for Debugging)

この関数は、スケジュール設定（季節、曜日、1日の設定値、1日の切替スケジュール）を
デバッグ目的で出力します。
これは、スケジュール設定が正しいかを確認し、
シミュレーションの挙動を理解するために用いられます。

建築環境工学的な観点:
- **スケジュール設定の確認**: 建物の空調システムや換気システムは、
  時間帯や曜日、季節に応じて運転モードや設定値が変化するスケジュールに基づいて制御されます。
  この関数は、`Schdl.Seasn`（季節設定）、`Schdl.Wkdy`（曜日設定）、
  `Schdl.Dsch`（1日の設定値スケジュール）、`Schdl.Dscw`（1日の切替スケジュール）を出力することで、
  スケジュール設定が意図通りに設定されているかを確認できます。
- **デバッグと検証**: シミュレーションが期待通りの結果を出さない場合、
  スケジュール設定の誤りが原因であることがあります。
  このデバッグ出力は、スケジュール設定が正しいかを確認し、
  問題の特定に役立ちます。
- **モデルの理解**: スケジュール設定は、
  建物の運用パターンやエネルギー消費量を理解する上で重要です。
  この出力は、スケジュール設定の挙動を視覚的に確認し、
  モデルの理解を深めるのに役立ちます。

この関数は、建物の熱的挙動を詳細に分析し、
シミュレーションの信頼性を確保するための重要なデバッグ機能を提供します。
*/
func (Schdl *SCHDL) dprschtable(Simc *SIMCONTL) {

	Ssn, Wkd, Dh, Dw := Schdl.Seasn, Schdl.Wkdy, Schdl.Dsch, Schdl.Dscw

	Ns := len(Ssn)
	Nw := len(Wkd)
	Nsc := len(Dh)
	Nsw := len(Dw)

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "\n*** dprschtable  ***\n")
		fmt.Fprintf(Simc.stdout(), "\n=== Schtable end  is=%d  iw=%d  sc=%d  sw=%d\n", Ns, Nw, Nsc, Nsw)

		// 季節設定の出力
		for _, Seasn := range Ssn {
			fmt.Fprintf(Simc.stdout(), "\n- %s", Seasn.name)

			for js := range Seasn.sday {
				sday := Seasn.sday[js]
				eday := Seasn.eday[js]
				fmt.Fprintf(Simc.stdout(), "  %4d-%4d", sday, eday)
			}
		}

		// 曜日設定の出力
		for _, Wkdy := range Wkd {
			fmt.Fprintf(Simc.stdout(), "\n- %s", Wkdy.name)

			for _, wday := range Wkdy.wday {
				if wday {
					fmt.Fprintf(Simc.stdout(), "   1")
				} else {
					fmt.Fprintf(Simc.stdout(), "   0")
				}
			}
		}

		// 1日の設定値スケジュールの出力
		for sc, Dsch := range Dh {
			fmt.Fprintf(Simc.stdout(), "\n-VL   %10s (%2d) ", Dsch.name, sc)

			for jsc := range Dsch.stime {
				stime := Dsch.stime[jsc]
				val := Dsch.val[jsc]
				etime := Dsch.etime[jsc]
				fmt.Fprintf(Simc.stdout(), "  %4d-(%6.2f)-%4d", stime, val, etime)
			}
		}

		// 1日の切替スケジュールの出力
		for sw, Dscw := range Dw {
			fmt.Fprintf(Simc.stdout(), "\n-SW   %10s (%2d) ", Dscw.name, sw)

			for jsw := range Dscw.stime {
				stime := Dscw.stime[jsw]
				mode := Dscw.mode[jsw]
				etime := Dscw.etime[jsw]
				fmt.Fprintf(Simc.stdout(), "  %4d-( %c)-%4d", stime, mode, etime)
			}
		}
	}

	if Simc.Ferr != nil {
		cfprintf(Simc.Ferr, "\n*** dprschtable  ***\n")
		cfprintf(Simc.Ferr, "\n=== Schtable end  is=%d  iw=%d  sc=%d  sw=%d\n", Ns, Nw, Nsc, Nsw)

		// 季節設定の出力
		for _, Seasn := range Ssn {
			cfprintf(Simc.Ferr, "\n\t%s", Seasn.name)

			for js := range Seasn.sday {
				sday := Seasn.sday[js]
				eday := Seasn.eday[js]
				cfprintf(Simc.Ferr, "\t%d-%d", sday, eday)
			}
		}

		// 曜日の出力
		for j := range DAYweek {
			cfprintf(Simc.Ferr, "\t%s", DAYweek[j])
		}

		// 曜日設定の出力
		for _, Wkdy := range Wkd {
			cfprintf(Simc.Ferr, "\n%s", Wkdy.name)

			for _, wday := range Wkdy.wday {
				if wday {
					cfprintf(Simc.Ferr, "\t1")
				} else {
					cfprintf(Simc.Ferr, "\t0")
				}
			}
		}

		// 1日の設定値スケジュールの出力
		for sc, Dsch := range Dh {
			cfprintf(Simc.Ferr, "\nVL\t%s\t[%d]", Dsch.name, sc)

			for jsc := range Dsch.stime {
				stime := Dsch.stime[jsc]
				val := Dsch.val[jsc]
				etime := Dsch.etime[jsc]
				cfprintf(Simc.Ferr, "\t%d-(%.2g)-%d", stime, val, etime)
			}
		}

		// 1日の切替スケジュールの出力
		for sw, Dscw := range Dw {
			cfprintf(Simc.Ferr, "\nSW\t%s\t[%d]", Dscw.name, sw)

			for jsw := range Dscw.stime {
				stime := Dscw.stime[jsw]
				mode := Dscw.mode[jsw]
				etime := Dscw.etime[jsw]
				cfprintf(Simc.Ferr, "\t%d-(%c)-%d", stime, mode, etime)
			}
		}

		cfprintf(Simc.Ferr, "\n\n")
	}
}

/* ----------------------------------------------------------------- */

/*
dprexsf (Display External Surface Data for Debugging)

この関数は、外部日射面（`EXSF`）に関するデータ（名称、タイプ、方位角、傾斜角、
地盤反射率、標高、拡散日射補正係数など）をデバッグ目的で出力します。
これは、外部日射面モデルの入力が正しいかを確認し、
シミュレーションの挙動を理解するために用いられます。

建築環境工学的な観点:
- **外部日射面モデルの確認**: 建物の日射熱取得量や太陽光発電システムの発電量予測は、
  正確な外部日射面データに大きく依存します。
  この関数は、各外部日射面が受ける日射量や、
  その方位角、傾斜角などを出力することで、
  外部日射面モデルの入力が意図通りに設定されているかを確認できます。
- **デバッグと検証**: シミュレーションが期待通りの結果を出さない場合、
  外部日射面モデルの誤りが原因であることがあります。
  このデバッグ出力は、外部日射面モデルの入力が正しいかを確認し、
  問題の特定に役立ちます。
- **モデルの理解**: 外部日射面は、
  建物の熱負荷やエネルギー消費量を理解する上で重要です。
  この出力は、外部日射面モデルの挙動を視覚的に確認し、
  モデルの理解を深めるのに役立ちます。

この関数は、建物の熱的挙動を詳細に分析し、
シミュレーションの信頼性を確保するための重要なデバッグ機能を提供します。
*/
func (exsfs *EXSFS) dprexsf(Simc *SIMCONTL) {
	if exsfs.Exs == nil {
		return
	}

	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "\n*** dprexsf ***")
		for i, Exs := range exsfs.Exs {
			fmt.Fprintf(Simc.stdout(), "%2d  %-11s  typ=%c Wa=%6.2f Wb=%5.2f Rg=%4.2f  z=%5.2f edf=%6.2e\n",
				i, Exs.Name, Exs.Typ, Exs.Wa, Exs.Wb, Exs.Rg, Exs.Z, Exs.Erdff)
		}
	}

	if Simc.Ferr != nil {
		fmt.Fprintln(Simc.Ferr, "\n*** dprexsf ***")
		fmt.Fprintln(Simc.Ferr, "\tNo.\tName\ttyp\tWa\tWb\tRg\tz\tedf")

		for i, Exs := range exsfs.Exs {
			cfprintf(Simc.Ferr, "\t%d\t%s\t%c\t%.4g\t%.4g\t%.2g\t%.2g\t%.2g\n",
				i, Exs.Name, Exs.Typ, Exs.Wa, Exs.Wb, Exs.Rg, Exs.Z, Exs.Erdff)
		}
	}
}

/* ----------------------------------------------------------------- */

/*
dprwwdata (Display Wall and Window Data for Debugging)

この関数は、壁体と窓の仕様データ（熱抵抗、放射率、日射吸収率、層構成など）を
デバッグ目的で出力します。
これは、壁体と窓の熱的モデルの入力が正しいかを確認し、
シミュレーションの挙動を理解するために用いられます。

建築環境工学的な観点:
- **壁体と窓の熱的モデルの確認**: 建物の熱負荷は、
  壁体と窓の熱的特性に大きく依存します。
  この関数は、各壁体の熱抵抗（`Wall.Rwall`）、
  放射率（`Wall.Ei`, `Wall.Eo`）、日射吸収率（`Wall.as`）、
  および層構成（`Wall.welm`）を出力することで、
  壁体と窓の熱的モデルの入力が意図通りに設定されているかを確認できます。
- **デバッグと検証**: シミュレーションが期待通りの結果を出さない場合、
  壁体と窓の熱的モデルの誤りが原因であることがあります。
  このデバッグ出力は、壁体と窓の熱的モデルの入力が正しいかを確認し、
  問題の特定に役立ちます。
- **モデルの理解**: 壁体と窓は、
  建物の熱負荷やエネルギー消費量を理解する上で重要です。
  この出力は、壁体と窓の熱的モデルの挙動を視覚的に確認し、
  モデルの理解を深めるのに役立ちます。

この関数は、建物の熱的挙動を詳細に分析し、
シミュレーションの信頼性を確保するための重要なデバッグ機能を提供します。
*/
func (Rmvls *RMVLS) dprwwdata(Simc *SIMCONTL) {
	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "\n*** dprwwdata ***\nWALLdata\n")

		for i, Wall := range Rmvls.Wall {
			fmt.Fprintf(Simc.stdout(), "\nWall i=%d %s R=%5.3f IP=%d Ei=%4.2f Eo=%4.2f as=%4.2f\n", i, get_string_or_null(Wall.name), Wall.Rwall, Wall.Ip, Wall.Ei, Wall.Eo, Wall.as)

			for j := 0; j < Wall.N; j++ {
				w := &Wall.welm[j]
				fmt.Fprintf(Simc.stdout(), "   %2d  %-10s %5.3f %2d\n", j, w.Code, w.L, w.ND)
			}
		}

		fmt.Fprintf(Simc.stdout(), "\nWINDOWdata\n")

		for _, Window := range Rmvls.Window {
			fmt.Fprintf(Simc.stdout(), "windows  %s\n", Window.Name)
			fmt.Fprintf(Simc.stdout(), " R=%f t=%f B=%f  Ei=%f Eo=%f\n", Window.Rwall, Window.tgtn, Window.Bn, Window.Ei, Window.Eo)
		}
	}

	if Simc.Ferr != nil {
		cfprintf(Simc.Ferr, "\n*** dprwwdata ***\nWALLdata\n")

		for i, Wall := range Rmvls.Wall {
			cfprintf(Simc.Ferr, "\nWall[%d]\t%s\tR=%.3g\tIP=%d\tEi=%.2g\tEo=%.2g\tas=%.2g\n", i, Wall.name, Wall.Rwall, Wall.Ip, Wall.Ei, Wall.Eo, Wall.as)

			cfprintf(Simc.Ferr, "\tNo.\tcode\tL\tND\n")

			for j := 0; j < Wall.N; j++ {
				w := &Wall.welm[j]
				cfprintf(Simc.Ferr, "\t%d\t%s\t%.3g\t%d\n", j, w.Code, w.L, w.ND)
			}
		}

		cfprintf(Simc.Ferr, "\nWINDOWdata\n")

		for i, Window := range Rmvls.Window {
			cfprintf(Simc.Ferr, "windows[%d]\t%s\n", i, Window.Name)
			cfprintf(Simc.Ferr, "\tR=%.3g\tt=%.2g\tB=%.2g\tEi=%.2g\tEo=%.2g\n", Window.Rwall,
				Window.tgtn, Window.Bn, Window.Ei, Window.Eo)
		}
	}
}

/* ----------------------------------------------------------------- */

/*
dprroomdata (Display Room Data for Debugging)

この関数は、各室の仕様データ（名称、熱容量、床面積、表面積、換気量、内部発熱など）を
デバッグ目的で出力します。
これは、室の熱的モデルの入力が正しいかを確認し、
シミュレーションの挙動を理解するために用いられます。

建築環境工学的な観点:
- **室の熱的モデルの確認**: 室の熱負荷は、
  室の熱容量、換気量、内部発熱、および各表面からの熱伝達に大きく依存します。
  この関数は、各室の熱容量（`Room.MRM`）、床面積（`Room.FArea`）、
  表面積（`Room.Area`）、換気量（`Room.Gve`, `Room.Gvi`）、
  内部発熱（`Room.Light`, `Room.Nhm`）、
  および各表面の熱的特性（`Sdd.ble`, `Sdd.typ`, `Sdd.A`など）を出力することで、
  室の熱的モデルの入力が意図通りに設定されているかを確認できます。
- **デバッグと検証**: シミュレーションが期待通りの結果を出さない場合、
  室の熱的モデルの誤りが原因であることがあります。
  このデバッグ出力は、室の熱的モデルの入力が正しいかを確認し、
  問題の特定に役立ちます。
- **モデルの理解**: 室の熱的特性は、
  建物の熱負荷やエネルギー消費量を理解する上で重要です。
  この出力は、室の熱的モデルの挙動を視覚的に確認し、
  モデルの理解を深めるのに役立ちます。

この関数は、建物の熱的挙動を詳細に分析し、
シミュレーションの信頼性を確保するための重要なデバッグ機能を提供します。
*/
func (Rmvls *RMVLS) dprroomdata(Simc *SIMCONTL) {
	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "\n*** dprroomdata ***\n")

		for i, Room := range Rmvls.Room {
			fmt.Fprintf(Simc.stdout(), "\n==room=(%d)    %s   N=%d  Ntr=%d Nrp=%d  V=%8.1f   MRM=%10.4e\n",
				i, Room.Name, Room.N, len(Room.trnx), len(Room.rmpnl), Room.VRM, Room.MRM)
			fmt.Fprintf(Simc.stdout(), "   Floor area=%6.2f   Total surface area=%6.2f\n", Room.FArea, Room.Area)

			fmt.Fprintf(Simc.stdout(), "   Gve=%f    Gvi=%f\n",
				Room.Gve, Room.Gvi)
			fmt.Fprintf(Simc.stdout(), "   Light=%f  Ltyp=%c  ", Room.Light, Room.Ltyp)
			fmt.Fprintf(Simc.stdout(), "  Nhm=%f\n",
				Room.Nhm)
			fmt.Fprintf(Simc.stdout(), "  Apsc=%f  Apsr=%f   ",
				Room.Apsc, Room.Apsr)
			fmt.Fprintf(Simc.stdout(), "  Apl=%f \n", Room.Apl)

			for j := 0; j < Room.N; j++ {
				Sdd := Rmvls.Sd[Room.Brs+j]
				fmt.Fprintf(Simc.stdout(), " %2d  ble=%c typ=%c name=%8s exs=%2d nxrm=%2d nxn=%2d ",
					Room.Brs+j, Sdd.ble, Sdd.typ, get_string_or_null(Sdd.Name), Sdd.exs, Sdd.nxrm, Sdd.nxn)
				fmt.Fprintf(Simc.stdout(), "wd=%2d Nfn=%2d A=%5.1f mwside=%c mwtype=%c Ei=%.2f Eo=%.2f\n",
					Sdd.wd, len(Sdd.fnmrk), Sdd.A, Sdd.mwside, Sdd.mwtype, Sdd.Ei, Sdd.Eo)
			}
		}
	}

	if Simc.Ferr != nil {
		cfprintf(Simc.Ferr, "\n*** dprroomdata ***\n")

		for i, Room := range Rmvls.Room {
			cfprintf(Simc.Ferr, "\n==room=(%d)\t%s\tN=%d\tNtr=%d\tNrp=%d\tV=%.3g\tMRM=%.2g\n",
				i, Room.Name, Room.N, len(Room.trnx), len(Room.rmpnl), Room.VRM, Room.MRM)
			cfprintf(Simc.Ferr, "\tFloor_area=%.3g\tTotal_surface_area=%.2g\n", Room.FArea, Room.Area)

			cfprintf(Simc.Ferr, "\tGve=%.2g\tGvi=%.2g\n", Room.Gve, Room.Gvi)
			cfprintf(Simc.Ferr, "\tLight=%.2g\tLtyp=%c", Room.Light, Room.Ltyp)
			cfprintf(Simc.Ferr, "\tNhm=%.2g\n", Room.Nhm)
			cfprintf(Simc.Ferr, "\tApsc=%.2g\tApsr=%.2g", Room.Apsc, Room.Apsr)
			cfprintf(Simc.Ferr, "\tApl=%.2g\n", Room.Apl)

			cfprintf(Simc.Ferr, "\tNo.\tble\ttyp\tname\texs\tnxrmd\tnxn\t")
			cfprintf(Simc.Ferr, "wd\tNfn\tA\tmwside\tmwtype\tEi\tEo\n")

			for j := 0; j < Room.N; j++ {
				Sdd := Rmvls.Sd[Room.Brs+j]
				cfprintf(Simc.Ferr, "\t%d\t%c\t%c\t%s\t%d\t%d\t%d\t", Room.Brs+j, Sdd.ble, Sdd.typ, Sdd.Name, Sdd.exs, Sdd.nxrm, Sdd.nxn)
				cfprintf(Simc.Ferr, "%d\t%d\t%.3g\t%c\t%c\t%.2f\t%.2f\n", Sdd.wd, len(Sdd.fnmrk), Sdd.A, Sdd.mwside, Sdd.mwtype, Sdd.Ei, Sdd.Eo)
			}
		}
	}
}

/* ----------------------------------------------------------------- */

/*
dprballoc (Display Wall Allocation Data for Debugging)

この関数は、壁体（`MWALL`）と室表面（`RMSRF`）の関連付けに関するデータを
デバッグ目的で出力します。
これは、壁体と室表面のモデルの入力が正しいかを確認し、
シミュレーションの挙動を理解するために用いられます。

建築環境工学的な観点:
- **壁体と室表面の関連付けの確認**: 建物の熱負荷計算では、
  壁体と室表面の関連付けが正確に行われていることが重要です。
  この関数は、各壁体（`Mw`）がどの室表面（`Sd`）に割り当てられているか、
  およびその熱的特性（`Mw.M`：壁体層数、`Mw.sd.A`：表面積など）を出力することで、
  壁体と室表面のモデルの入力が意図通りに設定されているかを確認できます。
- **デバッグと検証**: シミュレーションが期待通りの結果を出さない場合、
  壁体と室表面の関連付けの誤りが原因であることがあります。
  このデバッグ出力は、壁体と室表面のモデルの入力が正しいかを確認し、
  問題の特定に役立ちます。
- **モデルの理解**: 壁体と室表面の関連付けは、
  建物の熱負荷やエネルギー消費量を理解する上で重要です。
  この出力は、壁体と室表面のモデルの挙動を視覚的に確認し、
  モデルの理解を深めるのに役立ちます。

この関数は、建物の熱的挙動を詳細に分析し、
シミュレーションの信頼性を確保するための重要なデバッグ機能を提供します。
*/
func (Rmvls *RMVLS) dprballoc(Simc *SIMCONTL) {
	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "\n*** dprballoc ***")

		for mw, Mw := range Rmvls.Mw {
			id := Rmvls.Sd[Mw.ns].wd
			fmt.Fprintf(Simc.stdout(), " %2d n=%2d  rm=%2d  nxrm=%2d wd=%2d wall=%s M=%2d A=%.2f\n",
				mw, Mw.ns, Mw.rm, Mw.nxrm, id, get_string_or_null(Mw.wall.name), Mw.M, Mw.sd.A)
		}
	}
	if Simc.Ferr != nil {
		fmt.Fprintln(Simc.Ferr, "\n*** dprballoc ***")
		fmt.Fprintln(Simc.Ferr, "\tNo.\tn\trm\tnxrm\twd\twall\tM\tA")

		for mw, Mw := range Rmvls.Mw {
			id := Rmvls.Sd[Mw.ns].wd
			cfprintf(Simc.Ferr, "\t%d\t%d\t%d\t%d\t%d\t%s\t%d\t%.2g\n",
				mw, Mw.ns, Mw.rm, Mw.nxrm, id, Mw.wall.name, Mw.M, Mw.sd.A)
		}
	}
}
