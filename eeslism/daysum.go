/*
daysum.go (Daily Summary Data Structures for Building Energy Simulation)

このファイルは、建物のエネルギーシミュレーションにおいて、
日単位で集計される各種データ（温度、熱量、エネルギー消費量など）の構造体を定義します。
これらの構造体は、建物の運用状況や省エネルギー対策の効果を評価するために用いられます。

建築環境工学的な観点:
- **日単位のエネルギー評価**: 建物のエネルギー消費量や室内環境は、日単位で変動します。
  日積算値を集計することで、日ごとの熱負荷変動や、
  各設備の運転状況（稼働時間、部分負荷運転の割合など）を把握できます。
  これにより、特定の日のエネルギー消費が多かった原因を分析したり、
  省エネルギー対策の効果を日単位で評価したりすることが可能になります。
- **データ構造の定義**: 
  - `SVDAY`: 温度や湿度などの平均値、最高値、最低値、およびそれらの発生時刻を記録します。
    これにより、日中の温湿度変動や、快適性の状況を詳細に把握できます。
  - `QDAY`: 加熱・冷却熱量の積算値、最大値、およびそれらの発生時刻を記録します。
    これにより、日ごとの熱負荷の特性や、空調設備の運転状況を評価できます。
  - `EDAY`: エネルギー消費量の積算値、最大値、および運転時間を記録します。
    これにより、日ごとのエネルギー消費量や、設備の稼働状況を評価できます。
- **運用改善の指標**: これらの日積算データは、建物の運用改善のための重要な指標となります。
  例えば、休日や夜間のエネルギー消費量が過剰でないかを確認したり、
  外気温度や日射量などの気象条件とエネルギー消費量の関係を分析したりすることで、
  より効率的な運転方法を見つけることができます。

このファイルは、建物のエネルギーシミュレーションにおいて、
日単位で詳細なデータ分析を行い、
運用改善や省エネルギー対策の効果評価を行うための重要な役割を果たします。
*/
package eeslism

type SVDAY struct {
	M      float64 // 平均
	Mn     float64 // 最高
	Mx     float64 // 最低
	Hrs    int64   // 平均値の母数
	Mntime int64   // 最高値発生時刻
	Mxtime int64   // 最低値発生時刻
}

type QDAY struct {
	H       float64 // 加熱積算値
	C       float64 // 冷却積算値
	Hmx     float64 // 加熱最大値
	Cmx     float64 // 冷却最大値
	Hhr     int64   // 加熱時間回数
	Chr     int64   // 冷却時間回数
	Hmxtime int64
	Cmxtime int64
}

type EDAY struct {
	D      float64 // 積算値
	Mx     float64 // 最大値
	Hrs    int64   // 運転時間回数
	Mxtime int64
}

// 日集計と月集計の組
//
// C版では各機器が「日集計 Xdy」「月集計 mXdy」を別々のフィールドとして持ち、
// 初期化・集計・印字で同じ呼び出しを2回ずつ並べている。Go版ではこれを
// Day（C版 Xdy）と Mon（C版 mXdy）の組にまとめる。
// 集計処理そのものは C版対応の関数（svdyint/svdaysum/svmonsum 等）が担い、
// メソッドはそれらを呼ぶだけの薄いラッパである。

// SVDAYDM は SVDAY の日集計(Day)と月集計(Mon)の組。
type SVDAYDM struct {
	Day SVDAY // 日集計（C版 Xdy）
	Mon SVDAY // 月集計（C版 mXdy）
}

// QDAYDM は QDAY の日集計(Day)と月集計(Mon)の組。
type QDAYDM struct {
	Day QDAY // 日集計（C版 Xdy）
	Mon QDAY // 月集計（C版 mXdy）
}

// EDAYDM は EDAY の日集計(Day)と月集計(Mon)の組。
type EDAYDM struct {
	Day EDAY // 日集計（C版 Xdy）
	Mon EDAY // 月集計（C版 mXdy）
}

// EDAYMT は月別・時刻別の集計（C版 mtXdy[12][24]）。
type EDAYMT [12][24]EDAY

// FDAYDM は単純な積算値（float64）の日集計(Day)と月集計(Mon)の組。
// C版 Qlossdy / MQlossdy のように最大値・時刻を持たない積算値に用いる。
type FDAYDM struct {
	Day float64 // 日積算（C版 Xdy）
	Mon float64 // 月積算（C版 MXdy）
}

// dmKind は日集計・月集計のどちらを参照するかを表す（印字関数の共通化用）。
type dmKind int

const (
	dmDay dmKind = iota // 日集計
	dmMon               // 月集計
)
