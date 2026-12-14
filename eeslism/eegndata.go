package eeslism

import (
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

/*
Gdata (General Data Input for Simulation Control)

この関数は、建物のエネルギーシミュレーションの実行に関する全般的な設定データ（ファイル名、計算期間、出力設定など）を
入力ファイルから読み込み、対応する構造体に格納します。

建築環境工学的な観点:
  - **シミュレーションの基本設定**: 建物のエネルギーシミュレーションは、
    特定の期間（年間など）にわたる建物の熱的挙動を予測するために行われます。
    この関数は、以下の基本設定を読み込みます。
  - `wfname`: 気象データファイル名。シミュレーションの外部環境条件を定義します。
  - `ofname`: 出力ファイル名。シミュレーション結果の保存先を定義します。
  - `dtm`: 計算時間間隔 [s]。シミュレーションの細かさを決定し、計算精度と計算時間に影響します。
  - `sttmm`: 計算開始時刻。シミュレーションの開始時点を定義します。
  - `dayxs`, `days`, `daye`: 助走期間、計算開始日、計算終了日。シミュレーション期間を定義します。
  - `Tini`: 初期温度。シミュレーション開始時の建物の初期状態を定義します。
  - `MaxIterate`: 最大収束計算回数。非線形な熱的挙動を持つシステムにおいて、
    計算の収束を確保するための反復回数を定義します。
  - **気象データ処理のオプション**: `skyrd`（夜間放射量で定義された気象データ）、
    `intgtsupw`（給水温度の補間）などのオプションは、
    気象データの特性や、特定の熱負荷計算に必要な補助データを処理する方法を定義します。
  - **出力設定の制御**: `PRINT`セクションでは、
  - `*wd`: 気象データの出力。
  - `*rev`: 熱損失係数の出力。
  - `*pmv`: PMV（予測平均申告）の出力。
  - `*helm`: 要素別熱損失・熱取得の出力。
  - `*log`: ログファイルの出力。
  - `*debug`: デバッグモードのON/OFF。
    など、シミュレーション結果の出力内容を詳細に制御できます。
    これにより、必要な情報を効率的に取得し、
    分析や検証を容易にします。
  - **周期定常計算 (periodic)**:
    `periodic`オプションは、周期定常計算を行うかどうかを定義します。
    周期定常計算は、建物の熱的挙動が日単位で繰り返されると仮定し、
    短期間のシミュレーションで年間を通じた熱的挙動を推定する際に用いられます。

この関数は、建物のエネルギーシミュレーションの実行を制御し、
シミュレーションの正確性、効率性、および出力内容を決定するための重要な役割を果たします。

# DTO 層

処理は次の2つに分割されている(doc/library_api_design.md 判断1)。

	parseGdat : GDAT セクションのトークン列 → RunOptions (DTO)
	buildGdat : RunOptions → SIMCONTL / WDAT / 各種出力フラグ

GDAT だけは「モデルの記述」ではなく「どう走らせるか」なので、DTO の型名も
`GdatInput` ではなく `RunOptions` にしてある(理由は dto_gdat.go 冒頭)。
プログラムから条件だけを差し替えて回したい場合は buildGdat を単独で呼べばよい。
*/
func Gdata(Simc *SIMCONTL, section *EeTokens, Daytm *DAYTM, Wd *WDAT) GdatResult {
	return buildGdat(parseGdat(section, Simc.msg()), Simc, Daytm, Wd)
}

// GdatResult は GDAT の解釈結果のうち SIMCONTL に格納されないもの。
//
// 計算期間(通日)は Eeinput が年跨ぎの補正をしてから SIMCONTL.Daystartx /
// Daystart / Dayend に入れ、初期温度は RMVLS.Twallinit へ、出力指定は
// Eeinput 内のローカルな出力判定に使われる。
//
// buildGdat は指定のあった項目だけを書き込むため、指定の無い項目は
// ゼロ値のまま返る(旧版の呼び出し元がゼロで初期化した変数のポインタを
// 渡していたのと同じ結果になる)。
type GdatResult struct {
	Dayxs int     // 助走計算開始日(通日)
	Days  int     // 本計算開始日(通日)
	Daye  int     // 本計算終了日(通日)
	Tini  float64 // 初期温度 [℃](RUN がある場合の既定値 15.0)

	Wdpri  int // 気象データの出力指定 (*wd)
	Revpri int // 室内熱環境データの出力指定 (*rev)
	Pmvpri int // 室内の PMV の出力指定 (*pmv)
}

// parseGdat は GDAT セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、既定値の適用・通日への変換(FNNday)・
// 単位変換(`Stime` の ×100)・ログファイルの作成は一切行わない(buildGdat の担当)。
func parseGdat(section *EeTokens, ferr msgOut) *RunOptions {
	in := new(RunOptions)

sectionLoop:
	for section.IsEnd() == false {
		line := section.GetLogicalLine()
		if len(line) == 0 {
			// セクション終端の '*' が無いまま入力が終わった(C版は読み続けて落ちる)
			inputErrorExit(ferr, "<Gdata>", "*", 1)
		}

		switch line[0] {
		case "FILE":
			parseGdatFile(line, &in.Files, ferr)
		case "RUN":
			section.markLine(in.run(), section.lastLine())
			parseGdatRun(line, in.run(), ferr)
		case "PRINT":
			parseGdatPrint(line, &in.Print, ferr)
		case "*":
			break sectionLoop
		default:
			// C版 (`eegndata.c`) は現在のトークンを Eprint で出して読み進める
			// (行の残りの語も1語ずつ同じ扱いになる)。Go 版は入力エラーとして打ち切る。
			inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: GDAT の行は FILE / RUN / PRINT のいずれかで始めてください", line[0]), 1)
		}
	}

	return in
}

// parseGdatFile は GDAT の `FILE` 行を解釈する。
func parseGdatFile(line []string, f *RunFileOptions, ferr msgOut) {
	for _, s := range line[1:max(len(line)-1, 1)] {
		if s == "-skyrd" { // 気象データは夜間放射量で定義されている
			f.NighttimeRadiation = true
		} else if s == "-intgtsupw" { // 給水温度を補間する
			f.InterpolateSupplyWater = true
		} else {
			if st := strings.IndexRune(s, '='); st != -1 {
				s1, s2 := s[:st], s[st+1:]

				switch s1 {
				case "w":
					var dd string
					if _, err := fmt.Sscanf(s2, "%s", &dd); err != nil {
						// `w=` の値が無い(C版は未初期化の文字列をファイル名にする)
						inputErrorExit(ferr, "<Gdata>", s, 1)
					}
					f.Weather = dd
				case "out":
					var ss string
					if _, err := fmt.Sscanf(s2, "%s", &ss); err != nil {
						inputErrorExit(ferr, "<Gdata>", s, 1)
					}
					f.Output = ss
				default:
					// C版は `=` の手前で切り詰めた `s1` を Eprint で出して続行する。
					// Go 版は入力エラーとして打ち切る。
					inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: FILE に指定できるのは w= / out= / -skyrd / -intgtsupw です", s), 1)
				}
			} else {
				// C版は `=` を含まない語を黙って読み飛ばす。Go 版は入力エラー。
				inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: FILE に指定できるのは w= / out= / -skyrd / -intgtsupw です", s), 1)
			}
		}
	}
}

// parseGdatRun は GDAT の `RUN` 行を解釈する。
//
// C版は RUN 行に入るたびに初期温度を 15.0 に戻すので、
// 「この RUN 行に Tinit が書かれていない」ことを表すために
// 行頭で InitialTemp を nil に戻す(RUN 行が複数あるときの後勝ちを再現する)。
//
// 引数 line には行末の `;` トークンも含まれる。C版は `;` をループ条件で
// 弾く(`while (fscanf(fi, "%s", s), s[0] != ';')`)ので、`;` で始まる
// トークンに達したら終える(C版に無い `<Gdata> ;` の警告を出さない)。
func parseGdatRun(line []string, r *RunSpec, ferr msgOut) {
	r.InitialTemp = nil

	for i := 1; i < len(line); i++ {
		s := line[i]
		if s[0] == ';' {
			break
		}

		if strings.HasPrefix(s, "Tinit") {
			// C版は `s[0] == 'T'` という1文字判定。書式仕様上のキーは
			// `Tinit=` だけなので Go 版は前方一致で受ける。
			kv := strings.SplitN(s, "=", 2)
			if len(kv) < 2 || kv[0] != "Tinit" {
				// `=` が無い: C版は sscanf が失敗して Tinit=15.0(既定値)のまま黙って続行する。
				// Go 版は入力エラーとして打ち切る。
				inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: 初期温度は Tinit=<温度> と書いてください", s), 1)
			}
			v, err := strconv.ParseFloat(kv[1], 64)
			if err != nil {
				inputErrorExit(ferr, "<Gdata>", s, 1)
			}
			r.InitialTemp = &v
		} else if st := strings.IndexRune(s, '='); st != -1 {
			key := s[:st]
			value := s[st+1:]

			switch key {
			case "dTime":
				// For `dTime=3600`
				n, err := strconv.Atoi(value)
				if err != nil {
					// C版は atoi/sscanf で黙って 0 または未設定のまま続行する
					inputErrorExit(ferr, "<Gdata>", s, 1)
				}
				r.TimeStep = &n
			case "Stime":
				// For `Stime=0`。tt*100 への変換は buildGdat。
				n, err := strconv.Atoi(value)
				if err != nil {
					// C版は atoi/sscanf で黙って 0 または未設定のまま続行する
					inputErrorExit(ferr, "<Gdata>", s, 1)
				}
				r.StartTime = &n
			case "MaxIterate":
				// For `MaxIterate=100`
				n, err := strconv.Atoi(value)
				if err != nil {
					// C版は atoi/sscanf で黙って 0 または未設定のまま続行する
					inputErrorExit(ferr, "<Gdata>", s, 1)
				}
				r.MaxIterate = &n
			case "RepeatDays": // 周期定常計算の繰り返し日数の取得
				// For `RepeatDays=365`
				n, err := strconv.Atoi(value)
				if err != nil {
					// C版は atoi/sscanf で黙って 0 または未設定のまま続行する
					inputErrorExit(ferr, "<Gdata>", s, 1)
				}
				r.RepeatDays = &n
			default:
				// 未知のキー: C版は黙って無視する。Go 版は入力エラーとして打ち切る。
				inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: RUN に指定できるキーは Tinit= / dTime= / Stime= / MaxIterate= / RepeatDays= です", s), 1)
			}
		} else if s[0] == '(' {
			// For `(1/1)` 助走計算開始日
			m := gdatWarmupRe.FindStringSubmatch(s)
			if m == nil {
				// C版 sscanf は後ろの余分な文字を見ない。Go 版は書式どおりでなければ入力エラー。
				inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: 助走計算開始日は (月/日) と書いてください", s), 1)
			}
			r.WarmupStart = &MonthDay{Month: atoiDigits(m[1]), Day: atoiDigits(m[2])}
		} else if s == "-periodic" { // 周期定常計算への対応
			// For `-periodic 1/1`
			i++ // 計算する日付の読み込み
			if i >= len(line) {
				inputErrorExit(ferr, "<Gdata>", s, 1)
			}
			m := gdatDayRe.FindStringSubmatch(line[i])
			if m == nil {
				inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s %s: 周期定常計算の日は -periodic 月/日 と書いてください", s, line[i]), 1)
			}
			r.Periodic = &MonthDay{Month: atoiDigits(m[1]), Day: atoiDigits(m[2])}
		} else if strings.ContainsRune(s, '-') {
			// For `1/1-12/31`
			m := gdatPeriodRe.FindStringSubmatch(s)
			if m == nil {
				// C版 sscanf は後ろの余分な文字を見ない。Go 版は書式どおりでなければ入力エラー。
				inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: 計算期間は 月/日-月/日 と書いてください", s), 1)
			}
			r.Start = &MonthDay{Month: atoiDigits(m[1]), Day: atoiDigits(m[2])}
			r.End = &MonthDay{Month: atoiDigits(m[3]), Day: atoiDigits(m[4])}
		} else {
			// C版は Eprint で出して続行する。Go 版は入力エラーとして打ち切る。
			inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: RUN に指定できない語です", s), 1)
		}
	}
}

// GDAT の月日の書式(`月/日`、`月/日-月/日`、`(月/日)`)。
var (
	gdatDayRe    = regexp.MustCompile(`^(\d+)/(\d+)$`)
	gdatPeriodRe = regexp.MustCompile(`^(\d+)/(\d+)-(\d+)/(\d+)$`)
	gdatWarmupRe = regexp.MustCompile(`^\((\d+)/(\d+)\)$`)
)

// atoiDigits は数字だけの文字列(正規表現で確かめたもの)を整数にする。
// 桁が多すぎて int に入らないときは、月日として誤りになる大きな値を返す。
func atoiDigits(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 1 << 30
	}
	return n
}

// parseGdatPrint は GDAT の `PRINT` 行を解釈する。
func parseGdatPrint(line []string, p *RunPrintOptions, ferr msgOut) {
	for _, s := range line[1:max(len(line)-1, 1)] {
		switch s {
		case "*wd":
			p.Weather = true
		case "*rev":
			p.RoomEnvironment = true
		case "*pmv":
			p.PMV = true
		case "*helm":
			p.HeatElements = true
		case "*log":
			p.Log = true
		case "*debug":
			p.Debug = true
		default:
			// C版は sscanf の失敗を検査せず、読めなかった月日を 0 のまま(または前の値で)
			// 使う。Go 版は書式どおりでなければ入力エラーとして打ち切る。
			if m := gdatDayRe.FindStringSubmatch(s); m != nil {
				// 単日指定 `mm/dd`
				p.Days = append(p.Days, PrintDay{Start: MonthDay{Month: atoiDigits(m[1]), Day: atoiDigits(m[2])}})
			} else if m := gdatPeriodRe.FindStringSubmatch(s); m != nil {
				// 範囲指定 `mm/dd-mm/dd`
				p.Days = append(p.Days, PrintDay{
					Start: MonthDay{Month: atoiDigits(m[1]), Day: atoiDigits(m[2])},
					End:   &MonthDay{Month: atoiDigits(m[3]), Day: atoiDigits(m[4])},
				})
			} else {
				inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("%s: PRINT に指定できるのは 月/日、月/日-月/日、*wd / *rev / *pmv / *helm / *log / *debug です", s), 1)
			}
		}
	}
}

// buildGdat は実行時オプションの DTO を内部モデル(SIMCONTL / WDAT / 出力フラグ)へ反映する。
//
// テキスト経路(Gdata)とプログラマティック経路が共有する唯一の構築処理。
// ここで行うこと:
//   - 既定値の適用(dtm=3600, sttmm=-1, Tinit=15.0, ofname=入力ファイル名から拡張子除去)
//   - `mm/dd` → 通日への変換(FNNday)と、出力日 `pday` への展開
//   - `Stime` の tt → ttmm 変換
//   - ログファイル `<出力名>.log` の作成
//
// # 計算期間の解決順序
//
// C 版はトークンを読んだ順に代入するので、たとえば `RepeatDays=` を
// 日付指定より前に書くと「まだ 0 の開始日」から終了日を求めてしまう。
// DTO は順序を持たないため、buildGdat は意味的に自然な順序
//
//	助走開始日 (mm/dd) → 本計算期間 mm/dd-mm/dd → -periodic → RepeatDays=
//
// で解決する。実データはすべて `(mm/dd)` が期間指定の前に来ており、
// また `-periodic` / `RepeatDays=` を使う入力は存在しないため、
// この正規化で C 版と結果が変わる入力は現実には無い。
func buildGdat(in *RunOptions, Simc *SIMCONTL, Daytm *DAYTM, Wd *WDAT) GdatResult {
	checkGdat(in, Simc.msg())
	printGdat(Simc.stdout(), in)
	out := applyGdat(in, Simc, Daytm, Wd)
	openGdatLog(Simc, Simc.Ofname, in.Print.Log)
	return out
}

/*
buildGdat の分割(Go 独自。doc/library_api_design.md「建物モデル Building」段階2)

テキスト経路はパース段(parseInputDocument)で GDAT を読んだ時点に、
入力エラーの検査(checkGdat)・標準出力の通常メッセージ(printGdat)・ログファイルの
作成(openGdatLog。後続セクションのパース時の診断出力の行き先)だけを行い、
実行条件の Simc / Wd への適用(applyGdat)は applyBuilding が Building.Run から行う。
Run はパースを通らないので、applyBuilding がログファイルも作る。
buildGdat はこの4つを C版 Gdata と同じ順に行う(単体テスト・Gdata 用)。
*/

// gdatOfname は GDAT の指定から出力ファイル名(拡張子なし。Simc.Ofname)を求める。
// File は入力ファイル名(Simc.File)。
func gdatOfname(File string, in *RunOptions) string {
	Ofname := File
	if st := strings.LastIndex(Ofname, "."); st != -1 {
		Ofname = Ofname[:st]
	}
	if in.Files.Output != "" {
		//NOTE: 何をやりたいのか不明(UDA)
		const FLDELIM = "/"
		ss := in.Files.Output
		if strings.LastIndex(ss, FLDELIM) == -1 {
			Ofname = File
			// C版はここで入力ファイル名のディレクトリ部を残し basename を
			// ss で置き換えるが、旧 Go 版は置き換え結果を捨てていた。
			// 出力を変えないためこちらもそのまま(拡張子付きの File になる)。
		} else {
			Ofname = ss
		}
	}
	return Ofname
}

// checkGdat は GDAT の入力エラー(計算を続けられない値)を、applyGdat が出すのと同じ
// 順序・文言で検査する(計算時間間隔、月日の範囲 FNNday)。
func checkGdat(in *RunOptions, ferr msgOut) {
	if r := in.Run; r != nil {
		if r.TimeStep != nil && *r.TimeStep < 60 {
			// 計算時間間隔が1分未満(0・負数を含む)だと分単位の時間間隔が 0 になり、
			// C版は整数のゼロ除算(SIGFPE)・範囲外アクセスで落ちる。Go 版は入力エラー。
			inputErrorExit(ferr, "<Gdata>", fmt.Sprintf("dTime=%d", *r.TimeStep), 1)
		}
		days := []*MonthDay{r.WarmupStart}
		if r.Start != nil && r.End != nil {
			days = append(days, r.Start, r.End)
		}
		for _, d := range append(days, r.Periodic) {
			if d != nil {
				checkGdatDay(ferr, "RUN", *d)
			}
		}
	}
	for _, d := range in.Print.Days {
		checkGdatDay(ferr, "PRINT", d.Start)
		if d.End != nil {
			checkGdatDay(ferr, "PRINT", *d.End)
		}
	}
}

// checkGdatDay は GDAT の RUN / PRINT に書かれた月日が実在するかを調べる
// (C版 FNNday は検査せず、存在しない日付も別の通日として計算を続ける)。
func checkGdatDay(ferr msgOut, kw string, d MonthDay) {
	if msg := checkMonthDay(d.Month, d.Day); msg != "" {
		inputErrorExit(ferr, "<Gdata>", kw+" "+msg, 1)
	}
}

// printGdat は C版 Gdata が標準出力に出す通常メッセージ(周期定常計算の指定漏れの警告と
// `<<Gdata>> dtm=`)を書く。
func printGdat(w io.Writer, in *RunOptions) {
	r := in.Run
	if r == nil {
		return
	}
	if r.RepeatDays != nil && r.Periodic == nil {
		fmt.Fprintln(w, "周期定常計算の指定がされていません")
	}
	dtm := 3600
	if r.TimeStep != nil {
		dtm = *r.TimeStep
	}
	fmt.Fprintf(w, "<<Gdata>> dtm=%d\n", dtm)
}

// openGdatLog はログファイル <Ofname>.log を作る(`*log` が無くても C版と同じく空のログ
// ファイルを作る。出力先は EntryOptions.Output)。`*log` があれば Simc.Ferr にする。
func openGdatLog(Simc *SIMCONTL, Ofname string, log bool) {
	s := filepath.Join(Ofname + ".log")

	Simc.Ferr = nil
	fl, err := Simc.files.Create(s)
	if err != nil {
		fl = nil
	}

	if !log {
		// Close the file and set ferr to nil if `*log` is not specified
		if fl != nil {
			fl.Close()
		}
	} else if fl != nil {
		Simc.Ferr = fl
	}
}

// applyGdat は GDAT の DTO を SIMCONTL / WDAT / DAYTM に適用し、Simc に入らない値を返す。
// 標準出力・ログファイルには何も書かない(入力エラーの検査 checkGdat は行う)。
func applyGdat(in *RunOptions, Simc *SIMCONTL, Daytm *DAYTM, Wd *WDAT) GdatResult {
	checkGdat(in, Simc.msg())

	var out GdatResult
	pday := Simc.Dayprn

	Simc.DTm = 3600
	Simc.Sttmm = -1
	Simc.Wfname = ""
	Simc.Ofname = gdatOfname(Simc.File, in)

	for i := 1; i < 366; i++ {
		pday[i] = 0
	}

	// ---- FILE ----
	if in.Files.NighttimeRadiation {
		Wd.RNtype = 'R'
	}
	if in.Files.InterpolateSupplyWater {
		Wd.Intgtsupw = 'Y'
	}
	if in.Files.Weather != "" {
		Simc.Wfname = in.Files.Weather
	}

	// ---- RUN ----
	if r := in.Run; r != nil {
		out.Tini = 15.0
		if r.InitialTemp != nil {
			out.Tini = *r.InitialTemp
		}
		if r.TimeStep != nil {
			Simc.DTm = *r.TimeStep
		}
		if r.StartTime != nil {
			Simc.Sttmm = *r.StartTime * 100
		}
		if r.MaxIterate != nil {
			Simc.MaxIterate = *r.MaxIterate
		}

		if r.WarmupStart != nil {
			out.Dayxs = FNNday(r.WarmupStart.Month, r.WarmupStart.Day) // 助走計算開始日
		}
		if r.Start != nil && r.End != nil {
			out.Days = FNNday(r.Start.Month, r.Start.Day)
			out.Daye = FNNday(r.End.Month, r.End.Day)

			if r.WarmupStart == nil {
				out.Dayxs = out.Days // 助走計算開始日
				Daytm.Mon = r.Start.Month
				Daytm.Day = r.Start.Day
			} else {
				Daytm.Mon = r.WarmupStart.Month
				Daytm.Day = r.WarmupStart.Day
			}
		}
		if r.Periodic != nil {
			Simc.Perio = true // 周期定常計算フラグの変更
			out.Days = FNNday(r.Periodic.Month, r.Periodic.Day)
			out.Dayxs = out.Days // 助走計算開始日
			Daytm.Mon = r.Periodic.Month
			Daytm.Day = r.Periodic.Day
		}
		if r.RepeatDays != nil {
			out.Daye = out.Days + *r.RepeatDays - 1
		}
	}

	// ---- PRINT ----
	if in.Print.Weather {
		out.Wdpri = 1
	}
	if in.Print.RoomEnvironment {
		out.Revpri = 1
	}
	if in.Print.PMV {
		out.Pmvpri = 1
	}
	if in.Print.HeatElements {
		Simc.Helmkey = true
	}
	if in.Print.Debug {
		Simc.Debug = true
	}
	for _, d := range in.Print.Days {
		if d.End == nil {
			pday[FNNday(d.Start.Month, d.Start.Day)] = 1
			continue
		}
		ns := FNNday(d.Start.Month, d.Start.Day)
		n := FNNday(d.End.Month, d.End.Day)
		ne := n
		if ns >= n {
			ne = n + 365
		}
		for n = ns; n <= ne; n++ {
			if n > 365 {
				pday[n-365] = 1
			} else {
				pday[n] = 1
			}
		}
	}

	return out
}
