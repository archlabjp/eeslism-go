/*
dto_gdat.go (GDAT セクションの DTO = 実行時オプション)

GDAT セクション(ファイル指定・計算期間・出力指定)の入力を、テキスト形式に
依存しない Go の値として表現します。書式仕様は format/GDAT.md を参照。

	GDAT
	    FILE  w=tokyo_3column_SI.has -skyrd -intgtsupw out=result ;
	    RUN   (12/25) 1/1-1/7 Tinit=20.0 dTime=1800 Stime=0 MaxIterate=100 ;
	    PRINT 1/1-1/7 12/25 *wd *rev *pmv *helm *log *debug ;
	*

# なぜ `GdatInput` ではなく `RunOptions` なのか【設計判断】

他のセクション(WALL/ROOM/PCM…)の DTO は「建物と設備がどうできているか」という
**モデルの記述**です。それに対して GDAT が決めるのは

  - どの気象データで
  - いつからいつまで
  - どれだけの時間刻みで
  - 何を出力しながら

走らせるか、という**実行のしかた**であり、モデルではありません。同じ建物を
1月で回すか8月で回すかは建物の性質ではないので、GDAT を `Model` の一部に
入れると「同じ建物を条件を変えて2回走らせる」が表現できなくなります。

そこで GDAT だけは入力 DTO ではなく実行時パラメータ `RunOptions` とし、
将来の入口を

	result, err := Run(model Model, opts RunOptions)

の形にできるようにしてあります(doc/library_api_design.md「残作業の見通し」)。

# 「実行時パラメータ」と「モデルの初期条件」の切り分け

GDAT が書き込む先を洗い出すと、モデル側の構造体に触るのは
`Tinit=`(→ `Rmvls.Twallinit`)ただ1つで、残りはすべて `SIMCONTL` / `WDAT` /
出力フラグです。

	Tinit=          → Rmvls.Twallinit   ★モデル構造体に書く唯一の項目
	w= -skyrd -intgtsupw → Simc.Wfname, Wd.RNtype, Wd.Intgtsupw
	out=            → Simc.Ofname
	(mm/dd) mm/dd-mm/dd -periodic RepeatDays= → Simc.Daystartx/Daystart/Dayend, Simc.Perio, Daytm
	dTime= Stime= MaxIterate= → Simc.DTm, Simc.Sttmm, Simc.MaxIterate
	PRINT の各指定  → Simc.Dayprn, Simc.Helmkey, Simc.Debug, wdpri/revpri/pmvpri, ログファイル

`Tinit` は「壁体・室の初期温度」で、行き先こそモデル構造体(`Rmvls`)ですが、
中身は**助走計算の初期値**です。壁体の物性でも室の属性でもなく、
計算期間と一緒に `RUN` 行へ書かれ、期間に応じて冬なら 20℃・夏なら 28℃ と
変える性質のものなので、**実行条件**と判断して `RunSpec.InitialTemp` に
置きました。`Rmvls.Twallinit` へ書くのは `Eeinput` の結線の都合であり、
`Run(model, opts)` を作るときは `opts` 側から初期状態を与える形になります。

# 未指定の表現

`RunSpec` の数値項目はすべて `*T`(nil=未指定)です。`Tinit` は
「RUN 行があれば既定 15.0、RUN 行が無ければ触らない」という C 版の作りなので、
RUN ブロックの有無そのものが意味を持ちます。これを `RunOptions.Run *RunSpec`
(nil = RUN 行なし)で表しています。

PRINT の日付は「単日 `mm/dd`」と「範囲 `mm/dd-mm/dd`」で C 版の処理が違う
(範囲は年をまたぐ回り込みがあり、`1/1-1/1` は単日 `1/1` と等価にならず
全日指定になる)ため、`PrintDay.End` の nil/非 nil で区別します。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// MonthDay は年を持たない「月/日」。GDAT の `mm/dd` に対応する。
//
// 内部モデルでは FNNday() で通日(1〜365)に変換される。
type MonthDay struct {
	// Month は月 (1〜12)。
	Month int `json:"month"`

	// Day は日 (1〜31)。
	Day int `json:"day"`
}

// PrintDay は毎時計算結果を出力する日の指定(GDAT PRINT の日付トークン)。
//
// End が nil なら単日指定 `mm/dd`、非 nil なら範囲指定 `mm/dd-mm/dd`。
// 範囲指定は開始日 > 終了日のとき年をまたいで回り込む。
//
// 内部フィールド: Simc.Dayprn[通日] = 1
type PrintDay struct {
	// Start は単日指定の日、または範囲指定の開始日。
	Start MonthDay `json:"start"`

	// End は範囲指定の終了日。単日指定なら nil。
	End *MonthDay `json:"end,omitempty"`
}

// RunOptions は GDAT セクション全体、すなわち「どう走らせるか」を表す。
//
// 3 つのサブブロック FILE / RUN / PRINT にそのまま対応する。
type RunOptions struct {
	// Files は `FILE` ブロック(気象データ・出力ファイルの指定)。
	Files RunFileOptions `json:"files"`

	// Run は `RUN` ブロック(計算期間・時間刻み・初期温度)。
	// nil は「RUN 行が書かれていない」ことを表し、このとき初期温度
	// (`Rmvls.Twallinit`)には既定値 15.0 すら適用されない(C 版と同じ)。
	Run *RunSpec `json:"run,omitempty"`

	// Print は `PRINT` ブロック(出力指定)。
	Print RunPrintOptions `json:"print"`
}

// RunFileOptions は GDAT の `FILE` ブロック。
//
// ここに現れるのは**ファイル名**であり、ライブラリとして使う場合は
// I/O 抽象化の対象になる(doc/library_api_design.md「既知の障害」)。
type RunFileOptions struct {
	// Weather は `w=<wdataname>` 気象データファイル名。
	// 空なら気象データを VCFILE から入力する(`Simc.Wdtype = 'E'`)。
	// パスは efl_path (既定 `./Base`)からの相対で解決される。
	//
	// 内部フィールド: Simc.Wfname
	Weather string `json:"weather,omitempty"`

	// Output は `out=<outfile>` 計算結果出力ファイルセット名。
	// 空なら入力ファイル名から拡張子を除いたものが使われる。
	//
	// 内部フィールド: Simc.Ofname
	//
	// 注意: 旧 Go 版は `/` を含まない `out=` を実質無視する(C 版は
	// 入力ファイルのディレクトリ部を残して basename だけを置き換える)。
	// buildGdat はこの旧 Go 版の挙動をそのまま維持している。
	Output string `json:"output,omitempty"`

	// NighttimeRadiation は `-skyrd`。気象データの雲量の代わりに
	// 夜間放射が用意されていることを示す。
	//
	// 内部フィールド: Wd.RNtype ('R' / 既定 'C')
	NighttimeRadiation bool `json:"nighttimeRadiation,omitempty"`

	// InterpolateSupplyWater は `-intgtsupw`。月平均給水温度を
	// スプライン補間して連続にする。
	//
	// 内部フィールド: Wd.Intgtsupw ('Y' / 既定 'N')
	InterpolateSupplyWater bool `json:"interpolateSupplyWater,omitempty"`
}

// RunSpec は GDAT の `RUN` ブロック(計算期間と計算条件)。
//
// C 版はトークンを読んだ順に代入していくため一部に順序依存があるが、
// DTO は順序を持たず、buildGdat が
// 「助走開始日 → 計算期間 → 周期定常 → 繰り返し日数」の順で解決する
// (buildGdat の doc コメント参照)。
type RunSpec struct {
	// WarmupStart は `(mm/dd)` 助走計算開始日。nil なら計算開始日と同じ。
	//
	// 内部フィールド: Simc.Daystartx (の元になる dayxs)
	WarmupStart *MonthDay `json:"warmupStart,omitempty"`

	// Start / End は `mm/dd-mm/dd` 本計算の開始日・終了日。
	//
	// 内部フィールド: Simc.Daystart / Simc.Dayend (の元になる days / daye)
	Start *MonthDay `json:"start,omitempty"`
	End   *MonthDay `json:"end,omitempty"`

	// Periodic は `-periodic mm/dd` 周期定常計算とその計算日。
	// nil なら通常計算。非 nil なら `Simc.Perio = true` となり、
	// 計算開始日・助走開始日ともにこの日になる。
	//
	// 内部フィールド: Simc.Perio
	Periodic *MonthDay `json:"periodic,omitempty"`

	// RepeatDays は `RepeatDays=<n>` 周期定常計算の繰り返し日数。
	// 終了日を「開始日 + n - 1」に上書きする。
	// 周期定常計算が指定されていないときは警告が出る。
	//
	// 内部フィールド: Simc.Dayend (の元になる daye)
	RepeatDays *int `json:"repeatDays,omitempty"`

	// TimeStep は `dTime=<xxxx>` 計算時間間隔 [s]。nil なら 3600。
	//
	// 内部フィールド: Simc.DTm
	TimeStep *int `json:"timeStep,omitempty"`

	// StartTime は `Stime=<tt>` 計算開始時刻[時]。nil なら -1(=指定なし)。
	// 内部モデルは tt*100 の `ttmm` 形式で保持するが、**DTO は
	// テキストどおりの値**を持ち、変換は buildGdat が行う。
	//
	// 内部フィールド: Simc.Sttmm (= StartTime * 100)
	StartTime *int `json:"startTime,omitempty"`

	// MaxIterate は `MaxIterate=<n>` 最大収束計算回数。
	// nil なら呼び出し前の値のまま(C 版も未初期化のため触らない)。
	//
	// 内部フィールド: Simc.MaxIterate
	MaxIterate *int `json:"maxIterate,omitempty"`

	// InitialTemp は `Tinit=<xxx>` 壁体・室の初期温度 [℃]。
	// nil なら 15.0。
	//
	// 「モデルの初期条件ではなく実行条件」と判断してここに置いている
	// (このファイル冒頭の設計判断を参照)。
	//
	// 内部フィールド: Rmvls.Twallinit
	InitialTemp *float64 `json:"initialTemp,omitempty"`
}

// RunPrintOptions は GDAT の `PRINT` ブロック(出力指定)。
type RunPrintOptions struct {
	// Days は毎時計算結果を出力する日。単日と範囲が混在してよい。
	//
	// 内部フィールド: Simc.Dayprn
	Days []PrintDay `json:"days,omitempty"`

	// Weather は `*wd` 気象データの出力指定。
	//
	// 内部フィールド: Eeinput のローカル wdpri
	Weather bool `json:"weather,omitempty"`

	// RoomEnvironment は `*rev` 室内熱環境データ(毎時室温・MRT)の出力指定。
	//
	// 内部フィールド: Eeinput のローカル revpri
	RoomEnvironment bool `json:"roomEnvironment,omitempty"`

	// PMV は `*pmv` 室内 PMV の出力指定。
	//
	// 内部フィールド: Eeinput のローカル pmvpri
	PMV bool `json:"pmv,omitempty"`

	// HeatElements は `*helm` 要素別熱損失・熱取得の出力指定。
	//
	// 内部フィールド: Simc.Helmkey (true)
	HeatElements bool `json:"heatElements,omitempty"`

	// Log は `*log` 処理経過をログファイル `<出力名>.log` に出力する。
	//
	// 内部フィールド: Simc.Ferr
	//
	// 注意: この指定の有無にかかわらず buildGdat はログファイルを
	// **必ず一度作成する**(C 版と同じ)。false のときは直後に閉じるだけで、
	// 空のファイルがディスクに残る。ライブラリ利用時のファイル副作用。
	Log bool `json:"log,omitempty"`

	// Debug は `*debug` 計算経過の出力(デバッグモード)。
	//
	// 内部フィールド: Simc.Debug
	Debug bool `json:"debug,omitempty"`
}

// run は RunOptions.Run を必要になった時点で確保して返す。
func (o *RunOptions) run() *RunSpec {
	if o.Run == nil {
		o.Run = new(RunSpec)
	}
	return o.Run
}
