package eeslism

import (
	"fmt"
	"io"
)

type wdtsumStateT struct {
	oldday int
	oldMon int
	hrs    int // 日累計回数
	hrsm   int // 月累計回数
	cffWh  float64
}

/*
Wdtsum (Weather Data Time Series Summation)

この関数は、気象データ（温度、湿度、風速、日射量、夜間放射量など）を、
日単位および月単位で集計します。

建築環境工学的な観点:
  - **気象データの集計**: 建物のエネルギーシミュレーションでは、
    年間を通じて変化する気象データを扱います。
    この関数は、各時間ステップの気象データを日単位（`Wdd`）および月単位（`Wdm`）で集計します。
  - `Wdd.T`, `Wdd.X`, `Wdd.Wv`: 日平均気温、日平均絶対湿度、日平均風速。
  - `Wdd.Idn`, `Wdd.Isky`, `Wdd.RN`: 日積算直達日射量、日積算天空日射量、日積算夜間放射量。
  - `Soldy`, `Solmon`: 外表面ごとの日積算日射量または地中温度。
  - **単位変換**: 日射量や夜間放射量などの積算値は、
    `Simc.Runtime.WdtsumState.cffWh`（kWhへの変換係数）で乗じることで、
    最終的な出力単位をkWhに変換します。
  - **日・月の終わりの処理**: `ttmm == 2400`（一日の終わり）や`IsEndDay`（月末）の条件で、
    平均値の計算や単位変換などの最終処理を行います。
  - **外表面種別の考慮**: `e.Typ != EXSFType_E && e.Typ != EXSFType_e` の条件で、
    一般外表面と地下・地表面を区別し、
    それぞれに応じた集計処理を行います。

この関数は、建物のエネルギーシミュレーションにおいて、
気象データを詳細に分析し、
熱負荷計算、エネルギー消費量予測、
および省エネルギー対策の検討を行うための重要な役割を果たします。
*/
func Wdtsum(Mon int, Day int, Nday int, ttmm int, Wd *WDAT, Exs []*EXSF,
	Wdd *WDAT, Wdm *WDAT, Soldy []float64, Solmon []float64, Simc *SIMCONTL) {

	// 日集計の初期化
	if Nday != Simc.Runtime.WdtsumState.oldday {
		Simc.Runtime.WdtsumState.cffWh = Simc.CffKWh * 1000.0
		Simc.Runtime.WdtsumState.hrs = 0
		Wdd.T = 0.0
		Wdd.X = 0.0
		Wdd.Wv = 0.0
		Wdd.Idn = 0.0
		Wdd.Isky = 0.0
		Wdd.RN = 0.0

		for i := 0; i < len(Soldy); i++ {
			Soldy[i] = 0.0
		}

	}
	Simc.Runtime.WdtsumState.oldday = Nday

	// 月集計の初期化
	if Mon != Simc.Runtime.WdtsumState.oldMon {
		Simc.Runtime.WdtsumState.cffWh = Simc.CffKWh * 1000.0
		Simc.Runtime.WdtsumState.hrsm = 0
		Wdm.T = 0.0
		Wdm.X = 0.0
		Wdm.Wv = 0.0
		Wdm.Idn = 0.0
		Wdm.Isky = 0.0
		Wdm.RN = 0.0

		for i := 0; i < len(Solmon); i++ {
			Solmon[i] = 0.0
		}

		Simc.Runtime.WdtsumState.oldMon = Mon
	}

	// 日集計
	Simc.Runtime.WdtsumState.hrs++
	Wdd.T += Wd.T
	Wdd.X += Wd.X
	Wdd.Wv += Wd.Wv
	Wdd.Idn += Wd.Idn
	Wdd.Isky += Wd.Isky
	Wdd.RN += Wd.RN

	for i, e := range Exs {
		if e.Typ != 'E' && e.Typ != 'e' {
			Soldy[i] += e.Iw
		} else {
			Soldy[i] += e.Tearth
		}
	}

	// 月集計
	Simc.Runtime.WdtsumState.hrsm++
	Wdm.T += Wd.T
	Wdm.X += Wd.X
	Wdm.Wv += Wd.Wv
	Wdm.Idn += Wd.Idn
	Wdm.Isky += Wd.Isky
	Wdm.RN += Wd.RN

	for i, e := range Exs {
		if e.Typ != 'E' && e.Typ != 'e' {
			Solmon[i] += e.Iw
		} else {
			Solmon[i] += e.Tearth
		}
	}

	// 日の終わりの処理
	if ttmm == 2400 {
		// 気温、絶対湿度、風速を平均値に変換
		Wdd.T /= float64(Simc.Runtime.WdtsumState.hrs)
		Wdd.X /= float64(Simc.Runtime.WdtsumState.hrs)
		Wdd.Wv /= float64(Simc.Runtime.WdtsumState.hrs)

		// 日射、ふく射を単位変換
		Wdd.Idn *= Simc.Runtime.WdtsumState.cffWh
		Wdd.Isky *= Simc.Runtime.WdtsumState.cffWh
		Wdd.RN *= Simc.Runtime.WdtsumState.cffWh

		// 外表面ごとの日射量または温度
		for i, e := range Exs {
			if e.Typ != EXSFType_E && e.Typ != EXSFType_e {
				// 日射量の単位変換
				Soldy[i] *= Simc.Runtime.WdtsumState.cffWh
			} else {
				// 温度を平均化
				Soldy[i] /= float64(Simc.Runtime.WdtsumState.hrs)
			}
		}
	}

	// 月の終わりの処理
	if IsEndDay(Mon, Day, Nday, Simc.Dayend) && Simc.Runtime.WdtsumState.hrsm > 0 && ttmm == 2400 {
		// 気温、絶対湿度、風速を平均値に変換
		Wdm.T /= float64(Simc.Runtime.WdtsumState.hrsm)
		Wdm.X /= float64(Simc.Runtime.WdtsumState.hrsm)
		Wdm.Wv /= float64(Simc.Runtime.WdtsumState.hrsm)

		// 日射、ふく射を単位変換
		Wdm.Idn *= Simc.Runtime.WdtsumState.cffWh
		Wdm.Isky *= Simc.Runtime.WdtsumState.cffWh
		Wdm.RN *= Simc.Runtime.WdtsumState.cffWh

		// 外表面ごとの日射量または温度
		for i, e := range Exs {
			if e.Typ != EXSFType_E && e.Typ != EXSFType_e {
				// 日射量の単位変換
				Solmon[i] *= Simc.Runtime.WdtsumState.cffWh
			} else {
				// 温度を平均化
				Solmon[i] /= float64(Simc.Runtime.WdtsumState.hrsm)
			}
		}
	}
}

type wdtdprintStateT struct {
	ic int
}

/*
Wdtdprint (Weather Data Daily Print)

この関数は、気象データの日集計値（日平均気温、日平均絶対湿度、日平均風速、
日積算日射量、日積算夜間放射量など）を整形して出力します。

建築環境工学的な観点:
  - **気象データの日単位分析**: 日集計値を出力することで、
    日ごとの気象条件の変動を把握できます。
    これにより、特定の日の熱負荷特性や、
    空調システムの運転状況を評価する際の気象条件を分析できます。
  - **出力形式の制御**: `Simc.Runtime.WdtdprintState.ic`によって出力形式を制御し、
    ヘッダー情報や各気象要素の名称、単位などを出力します。
    これにより、出力データを解析ツールなどで利用しやすくなります。
  - **外表面種別の考慮**: `e.Typ != EXSFType_E && e.Typ != EXSFType_e` の条件で、
    一般外表面と地下・地表面を区別し、
    それぞれに応じた出力形式（日射量または温度）を適用します。

この関数は、建物のエネルギーシミュレーションにおいて、
気象データを詳細に分析し、
熱負荷計算、エネルギー消費量予測、
および省エネルギー対策の検討を行うための重要なデータ出力機能を提供します。
*/
func Wdtdprint(Simc *SIMCONTL, fo io.Writer, title string, Mon int, Day int, Wdd *WDAT, Exs []*EXSF, Soldy []float64) {
	if Simc.Runtime.WdtdprintState.ic == 0 {
		Simc.Runtime.WdtdprintState.ic++
		cfprintf(fo, "%s;\n %d\n", title, len(Exs))

		cfprintf(fo, "Mo\tNd\tWd_T\tWd_x\tWd_Wv\tWd_RN\tWd_Idn\tWd_Isky\t")
		for _, e := range Exs {
			cfprintf(fo, "%s[%c]\t", e.Name, e.Typ)
		}
		cfprintf(fo, "\n")
	}

	cfprintf(fo, "%d\t%d\t", Mon, Day)
	cfprintf(fo, "%.1f\t%.4f\t%.1f\t%.2f\t%.2f\t%4.2f", Wdd.T, Wdd.X, Wdd.Wv, Wdd.RN/1000., Wdd.Idn/1000., Wdd.Isky/1000.)

	for i, e := range Exs {
		if e.Typ != EXSFType_E && e.Typ != EXSFType_e {
			cfprintf(fo, "\t%.2f", Soldy[i]/1000.)
		} else {
			cfprintf(fo, "\t%.1f", Soldy[i])
		}
	}
	cfprintf(fo, "\n")
}

type wdtprintStateT struct {
	ic int
}

/*
Wdtprint (Weather Data Time Series Print)

この関数は、気象データ（温度、湿度、風速、日射量、夜間放射量など）を、
時刻ごとの時系列データとして整形して出力します。

建築環境工学的な観点:
- **気象データの時系列分析**: 時系列データとして出力することで、
  - **日中の変動の把握**: 一日のうちで気象条件がどのように変化するかを詳細に把握できます。
  - **ピーク負荷の分析**: ピーク負荷が発生する時間帯の気象条件を特定し、
    その原因を分析できます。
  - **運用改善の検討**: 実際の運用におけるエネルギー消費量と、
    シミュレーション結果を比較することで、
    運用改善のためのヒントを得ることができます。
  - **出力形式の制御**: `Simc.Runtime.WdtprintState.ic`によって出力形式を制御し、
    ヘッダー情報や各気象要素の名称、単位などを出力します。
    これにより、出力データを解析ツールなどで利用しやすくなります。
  - **外表面の全日射・地中温度の出力**: 各外表面が受ける全日射量や、
    地下・地表面の地中温度も出力されます。
    これにより、建物の熱負荷に影響を与える外部環境条件を詳細に分析できます。

この関数は、建物のエネルギーシミュレーションにおいて、
気象データを詳細に分析し、
熱負荷計算、エネルギー消費量予測、
および省エネルギー対策の検討を行うための重要なデータ出力機能を提供します。
*/
func Wdtprint(Simc *SIMCONTL, fo io.Writer, title string, Mon, Day int, time float64, Wd *WDAT, Exsfst *EXSFS) {
	Nexs := len(Exsfst.Exs)

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "N=%d\t%d/%d\t%.2f\n", Nexs, Mon, Day, time)
		fmt.Fprintf(Simc.stdout(), "%s;\n %d\n", title, Nexs)
	}

	// ヘッダー部の出力
	if Simc.Runtime.WdtprintState.ic == 0 {
		Simc.Runtime.WdtprintState.ic++
		cfprintf(fo, "%s;\n %d\n", title, Nexs)
		cfprintf(fo, "Mon\tDay\tTime\t")
		wdtprintNames(fo, Exsfst, Simc)
	}

	// 月・日・時刻の出力
	cfprintf(fo, "%d\t%d\t%.2f\t", Mon, Day, time)

	wdtprintValues(fo, Wd, Exsfst)
}

// wdtprintNames は Wdtprint の見出し行のうち、月・日・時刻の欄より後(気象データと
// 外表面の欄の名前)を出力する。Wdtprint から切り出した Go 独自の補助関数で、
// EntryOptions.OnStep(step.go)の名前表もこれで作る。Simc は C版と同じデバッグ出力用。
func wdtprintNames(fo io.Writer, Exsfst *EXSFS, Simc *SIMCONTL) {
	cfprintf(fo, "Wd_T\tWd_x\tWd_RH\tWd_Wv\t")
	cfprintf(fo, "Wd_Wdre\tWd_RN\tWd_Idn\tWd_Isky\tsolh\tsolA\t")

	for i := range Exsfst.Exs {
		e := Exsfst.Exs[i]
		if Simc != nil && Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "%s[%c]\t", e.Name, e.Typ)
		}

		cfprintf(fo, "%s[%c]\t", e.Name, e.Typ)
	}
	cfprintf(fo, "\n")
}

// wdtprintValues は Wdtprint の1時刻分の行のうち、月・日・時刻より後(気象データと
// 外表面の全日射・地中温度)を出力する。Wdtprint から切り出した Go 独自の補助関数で、
// EntryOptions.OnStep の値もこれで作る(.es と同じ値になるように)。
func wdtprintValues(fo io.Writer, Wd *WDAT, Exsfst *EXSFS) {
	// 気象データの出力
	cfprintf(fo, "%.2f\t%.4f\t%.0f\t%.1f\t%.0f\t%.0f\t%.0f\t%.0f\t%.1f\t%.1f\t",
		Wd.T, Wd.X, Wd.RH, Wd.Wv, Wd.Wdre, Wd.RN, Wd.Idn, Wd.Isky, Wd.Solh, Wd.SolA)

	// 外表面の全日射・地中温度の出力
	for i := range Exsfst.Exs {
		e := Exsfst.Exs[i]
		if e.Typ != EXSFType_E && e.Typ != EXSFType_e {
			// 一般外表面
			cfprintf(fo, "%.0f\t", e.Iw) // 全日射
		} else {
			// 地下・地表面
			cfprintf(fo, "%.1f\t", e.Tearth) // 地中温度
		}
	}
	cfprintf(fo, "\n")
}

type wdtmprintStateT struct {
	ic int
}

/*
Wdtmprint (Weather Data Monthly Print)

この関数は、気象データの月集計値（月平均気温、月平均絶対湿度、月平均風速、
月積算日射量、月積算夜間放射量など）を整形して出力します。

建築環境工学的な観点:
  - **気象データの月単位分析**: 月集計値を出力することで、
    月ごとの気象条件の変動を把握できます。
    これにより、季節ごとの熱負荷特性や、
    空調システムの運転状況を評価する際の気象条件を分析できます。
  - **出力形式の制御**: `Simc.Runtime.WdtmprintState.ic`によって出力形式を制御し、
    ヘッダー情報や各気象要素の名称、単位などを出力します。
    これにより、出力データを解析ツールなどで利用しやすくなります。
  - **外表面種別の考慮**: `e.Typ != 'E' && e.Typ != 'e'` の条件で、
    一般外表面と地下・地表面を区別し、
    それぞれに応じた出力形式（日射量または温度）を適用します。

この関数は、建物のエネルギーシミュレーションにおいて、
気象データを詳細に分析し、
熱負荷計算、エネルギー消費量予測、
および省エネルギー対策の検討を行うための重要なデータ出力機能を提供します。
*/
func Wdtmprint(Simc *SIMCONTL, fo io.Writer, title string, Mon, Day int, Wdm *WDAT, Exs []*EXSF, Solmon []float64) {
	if Simc.Runtime.WdtmprintState.ic == 0 {
		Simc.Runtime.WdtmprintState.ic++
		cfprintf(fo, "%s;\n %d\n", title, len(Exs))

		cfprintf(fo, "Mo\tNd\tWd_T\tWd_x\tWd_Wv\tWd_RN\tWd_Idn\tWd_Isky\t")
		for _, e := range Exs {
			cfprintf(fo, "%s[%c]\t", e.Name, e.Typ)
		}
		fmt.Fprintln(fo)
	}

	cfprintf(fo, "%d\t%d\t", Mon, Day)
	cfprintf(fo, "%.1f\t%.4f\t%.1f\t%.2f\t%.2f\t%4.2f",
		Wdm.T, Wdm.X, Wdm.Wv, Wdm.RN/1000., Wdm.Idn/1000., Wdm.Isky/1000.)

	for i, e := range Exs {
		if e.Typ != 'E' && e.Typ != 'e' {
			cfprintf(fo, "\t%.2f", Solmon[i]/1000.)
		} else {
			cfprintf(fo, "\t%.1f", Solmon[i])
		}
	}
	fmt.Fprintln(fo)
}
