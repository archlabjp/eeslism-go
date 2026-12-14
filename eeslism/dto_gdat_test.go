// GDAT セクションの DTO 層(dto_gdat.go / eegndata.go の parseGdat・buildGdat)のテスト。
//
// 検証したいこと:
//  1. parseGdat: トークン列 → RunOptions が入力ファイルの意味論どおりであること
//  2. buildGdat: **手で組んだ DTO** から SIMCONTL / WDAT / 出力フラグが
//     構築できること(= プログラマティック経路が動く証拠)
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の結果が得られること。JSON 往復でも変わらないこと
//  4. C版 eegndata.c とのキー解析の一致
//  5. 比較テストが一度も通らないキー(`out=` `-intgtsupw` `Stime=` `RepeatDays=`
//     `-periodic` `*rev` `*log` `*debug` `PRINT` の単日指定と年またぎ範囲)の網羅
//
// 5. について: 実データ(samples/ と tests/comparison/testdata/ の全 GDAT)が
// 使うのは `w=` `-skyrd` `dTime=` `MaxIterate=` `Tinit=` `(mm/dd)`
// `mm/dd-mm/dd` `*wd` `*rev` `*pmv` `*helm` `*log` `*debug` だけで、
// 上に挙げたキーは比較テストで一度も実行されない。その空白をここで埋める。
package eeslism

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// gdatSection は GDAT セクションを含むテキストから、
// Gdata / parseGdat に渡すのと同じ *EeTokens を作る。
func gdatSection(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "GDAT" {
		t.Fatalf("gdatSection: 先頭トークンが GDAT ではない: %q", tok)
	}
	return tokens.GetSection()
}

// gdatOutputs は buildGdat が書き込む先をまとめたもの。
// SIMCONTL 全体を比較すると未公開型だらけになるので、
// buildGdat が実際に触るものだけを集めて比較対象にする。
type gdatOutputs struct {
	Wfname     string
	Ofname     string
	Dtm        int
	Sttmm      int
	Dayxs      int
	Days       int
	Daye       int
	Tini       float64
	Pday       []int
	Wdpri      int
	Revpri     int
	Pmvpri     int
	Helmkey    bool
	MaxIterate int
	Perio      bool
	Debug      bool
	RNtype     rune
	Intgtsupw  rune
	DaytmMon   int
	DaytmDay   int
}

// runBuildGdat は DTO から buildGdat を呼び、書き込まれた値を集めて返す。
// 入力ファイル名は t.TempDir() の下に置く(buildGdat が
// `<出力名>.log` を必ず作るため、リポジトリを汚さないようにする)。
func runBuildGdat(t *testing.T, in *RunOptions) *gdatOutputs {
	t.Helper()
	o, _ := runBuildGdatSimc(t, in)
	return o
}

// runBuildGdatSimc は runBuildGdat と同じだが、ログの出力先(SIMCONTL.Ferr)を
// 確認できるよう SIMCONTL も返す。
func runBuildGdatSimc(t *testing.T, in *RunOptions) (*gdatOutputs, *SIMCONTL) {
	t.Helper()

	file := filepath.Join(t.TempDir(), "case.txt")
	return runBuildGdatWithFileSimc(t, in, file)
}

func runBuildGdatWithFile(t *testing.T, in *RunOptions, file string) *gdatOutputs {
	t.Helper()
	o, _ := runBuildGdatWithFileSimc(t, in, file)
	return o
}

func runBuildGdatWithFileSimc(t *testing.T, in *RunOptions, file string) (*gdatOutputs, *SIMCONTL) {
	t.Helper()

	simc := &SIMCONTL{File: file, Dayprn: make([]int, 366), Perio: false}
	t.Cleanup(func() {
		simc.closeLogFile()
	})
	wd := &WDAT{RNtype: 'C', Intgtsupw: 'N'}
	daytm := new(DAYTM)

	g := buildGdat(in, simc, daytm, wd)

	o := &gdatOutputs{
		Wfname:     simc.Wfname,
		Ofname:     simc.Ofname,
		Dtm:        simc.DTm,
		Sttmm:      simc.Sttmm,
		Dayxs:      g.Dayxs,
		Days:       g.Days,
		Daye:       g.Daye,
		Tini:       g.Tini,
		Pday:       simc.Dayprn,
		Wdpri:      g.Wdpri,
		Revpri:     g.Revpri,
		Pmvpri:     g.Pmvpri,
		Helmkey:    simc.Helmkey,
		MaxIterate: simc.MaxIterate,
		Perio:      simc.Perio,
	}
	o.Debug = simc.Debug
	o.RNtype = wd.RNtype
	o.Intgtsupw = wd.Intgtsupw
	o.DaytmMon = daytm.Mon
	o.DaytmDay = daytm.Day
	return o, simc
}

// gdatSampleText は書式仕様(format/GDAT.md)のキーをひととおり含む GDAT。
// `out=` は絶対パスにして、buildGdat がログファイルを作る先をテスト用の
// 一時ディレクトリに閉じ込める。
func gdatSampleText(outPath string) string {
	return fmt.Sprintf(`GDAT
	FILE	w=tokyo_3column_SI.has -skyrd -intgtsupw out=%s ;
	RUN	(12/25) 1/1-1/7 Tinit=20.0 dTime=1800 Stime=8 MaxIterate=100 ;
	PRINT	1/1-1/7 12/25 *wd *rev *pmv *helm *log *debug ;
*
`, outPath)
}

// gdatSampleOptions は gdatSampleText と等価な DTO を手で組み立てたもの。
func gdatSampleOptions(outPath string) *RunOptions {
	return &RunOptions{
		Files: RunFileOptions{
			Weather:                "tokyo_3column_SI.has",
			Output:                 outPath,
			NighttimeRadiation:     true,
			InterpolateSupplyWater: true,
		},
		Run: &RunSpec{
			WarmupStart: &MonthDay{Month: 12, Day: 25},
			Start:       &MonthDay{Month: 1, Day: 1},
			End:         &MonthDay{Month: 1, Day: 7},
			TimeStep:    IntPtr(1800),
			StartTime:   IntPtr(8),
			MaxIterate:  IntPtr(100),
			InitialTemp: Float64Ptr(20.0),
		},
		Print: RunPrintOptions{
			Days: []PrintDay{
				{Start: MonthDay{Month: 1, Day: 1}, End: &MonthDay{Month: 1, Day: 7}},
				{Start: MonthDay{Month: 12, Day: 25}},
			},
			Weather:         true,
			RoomEnvironment: true,
			PMV:             true,
			HeatElements:    true,
			Log:             true,
			Debug:           true,
		},
	}
}

// ------------------------------------------------------------------
// parseGdat
// ------------------------------------------------------------------

func TestParseGdat(t *testing.T) {
	out := filepath.Join(t.TempDir(), "result")
	got := parseGdat(gdatSection(t, gdatSampleText(out)), stderrMsg())

	if diff := cmp.Diff(gdatSampleOptions(out), got); diff != "" {
		t.Errorf("parseGdat mismatch (-want +got):\n%s", diff)
	}
}

// parseGdat は既定値を入れない(既定値の適用は buildGdat の責務)。
func TestParseGdat_LeavesDefaultsToBuild(t *testing.T) {
	in := parseGdat(gdatSection(t, `GDAT
	FILE ;
	RUN	1/1-1/7 ;
	PRINT ;
*
`), stderrMsg())

	if in.Run == nil {
		t.Fatal("RUN 行があるのに Run が nil")
	}
	if in.Run.TimeStep != nil {
		t.Errorf("dTime 未指定なのに TimeStep=%v (既定 3600 は build の責務)", *in.Run.TimeStep)
	}
	if in.Run.StartTime != nil {
		t.Errorf("Stime 未指定なのに StartTime=%v (既定 -1 は build の責務)", *in.Run.StartTime)
	}
	if in.Run.InitialTemp != nil {
		t.Errorf("Tinit 未指定なのに InitialTemp=%v (既定 15.0 は build の責務)", *in.Run.InitialTemp)
	}
	if in.Run.MaxIterate != nil {
		t.Errorf("MaxIterate 未指定なのに %v", *in.Run.MaxIterate)
	}
	if in.Files.Weather != "" || in.Files.Output != "" {
		t.Errorf("FILE 未指定なのに %+v", in.Files)
	}
}

// RUN 行が無ければ Run は nil。初期温度に既定値 15.0 すら適用されない
// (C版は RUN 分岐に入ったときだけ *Tini=15.0 とするため)。
func TestParseGdat_NoRunBlockLeavesRunNil(t *testing.T) {
	in := parseGdat(gdatSection(t, `GDAT
	FILE w=x.has ;
*
`), stderrMsg())
	if in.Run != nil {
		t.Fatalf("RUN 行が無いのに Run=%+v", in.Run)
	}

	o := runBuildGdat(t, in)
	if o.Tini != 0 {
		t.Errorf("RUN 行が無いのに Tini=%v (呼び出し前の値のままであるべき)", o.Tini)
	}
}

// RUN 行が複数あるとき、Tinit だけは行ごとにリセットされる(C版と同じ)。
// 他のキーは後勝ちで持ち越される。
func TestParseGdat_SecondRunLineResetsTinitOnly(t *testing.T) {
	in := parseGdat(gdatSection(t, `GDAT
	RUN	1/1-1/7 Tinit=28.0 dTime=1800 ;
	RUN	2/1-2/7 ;
*
`), stderrMsg())

	if in.Run.InitialTemp != nil {
		t.Errorf("2つ目の RUN 行に Tinit が無いので nil のはずが %v", *in.Run.InitialTemp)
	}
	if in.Run.TimeStep == nil || *in.Run.TimeStep != 1800 {
		t.Errorf("dTime は持ち越されるはずが %v", in.Run.TimeStep)
	}
	if in.Run.Start.Month != 2 {
		t.Errorf("期間は後勝ちのはずが %+v", in.Run.Start)
	}

	o := runBuildGdat(t, in)
	if o.Tini != 15.0 {
		t.Errorf("Tini=%v, want 15.0 (RUN 行があれば既定値)", o.Tini)
	}
}

// GDAT の各キーが C版 eegndata.c と同じ分岐に落ちること。
//
// C版のキー比較はすべて strcmp(完全一致)で、前方一致は
// `if (s[0] == 'T')`(= Tinit)の1箇所だけ。Go 版はそこを
// strings.HasPrefix(s,"Tinit") にしてある(下の別テスト参照)。
func TestParseGdat_KeysMatchCVersion(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		check func(t *testing.T, in *RunOptions)
	}{
		{"FILE w", "FILE w=weather.has ;", func(t *testing.T, in *RunOptions) {
			if in.Files.Weather != "weather.has" {
				t.Errorf("Weather=%q", in.Files.Weather)
			}
		}},
		{"FILE out", "FILE out=sub/res ;", func(t *testing.T, in *RunOptions) {
			if in.Files.Output != "sub/res" {
				t.Errorf("Output=%q", in.Files.Output)
			}
		}},
		{"FILE -skyrd", "FILE -skyrd ;", func(t *testing.T, in *RunOptions) {
			if !in.Files.NighttimeRadiation {
				t.Error("NighttimeRadiation=false")
			}
		}},
		{"FILE -intgtsupw", "FILE -intgtsupw ;", func(t *testing.T, in *RunOptions) {
			if !in.Files.InterpolateSupplyWater {
				t.Error("InterpolateSupplyWater=false")
			}
		}},
		{"RUN dTime", "RUN dTime=900 ;", func(t *testing.T, in *RunOptions) {
			if in.Run.TimeStep == nil || *in.Run.TimeStep != 900 {
				t.Errorf("TimeStep=%v", in.Run.TimeStep)
			}
		}},
		{"RUN Stime", "RUN Stime=9 ;", func(t *testing.T, in *RunOptions) {
			if in.Run.StartTime == nil || *in.Run.StartTime != 9 {
				t.Errorf("StartTime=%v", in.Run.StartTime)
			}
		}},
		{"RUN MaxIterate", "RUN MaxIterate=50 ;", func(t *testing.T, in *RunOptions) {
			if in.Run.MaxIterate == nil || *in.Run.MaxIterate != 50 {
				t.Errorf("MaxIterate=%v", in.Run.MaxIterate)
			}
		}},
		{"RUN RepeatDays", "RUN RepeatDays=365 ;", func(t *testing.T, in *RunOptions) {
			if in.Run.RepeatDays == nil || *in.Run.RepeatDays != 365 {
				t.Errorf("RepeatDays=%v", in.Run.RepeatDays)
			}
		}},
		{"RUN Tinit", "RUN Tinit=22.5 ;", func(t *testing.T, in *RunOptions) {
			if in.Run.InitialTemp == nil || *in.Run.InitialTemp != 22.5 {
				t.Errorf("InitialTemp=%v", in.Run.InitialTemp)
			}
		}},
		{"RUN warmup", "RUN (3/1) ;", func(t *testing.T, in *RunOptions) {
			if in.Run.WarmupStart == nil || *in.Run.WarmupStart != (MonthDay{3, 1}) {
				t.Errorf("WarmupStart=%v", in.Run.WarmupStart)
			}
		}},
		{"RUN period", "RUN 4/1-5/31 ;", func(t *testing.T, in *RunOptions) {
			if *in.Run.Start != (MonthDay{4, 1}) || *in.Run.End != (MonthDay{5, 31}) {
				t.Errorf("Start=%v End=%v", in.Run.Start, in.Run.End)
			}
		}},
		{"RUN -periodic", "RUN -periodic 8/1 ;", func(t *testing.T, in *RunOptions) {
			if in.Run.Periodic == nil || *in.Run.Periodic != (MonthDay{8, 1}) {
				t.Errorf("Periodic=%v", in.Run.Periodic)
			}
		}},
		{"PRINT *wd", "PRINT *wd ;", func(t *testing.T, in *RunOptions) {
			if !in.Print.Weather {
				t.Error("Weather=false")
			}
		}},
		{"PRINT *rev", "PRINT *rev ;", func(t *testing.T, in *RunOptions) {
			if !in.Print.RoomEnvironment {
				t.Error("RoomEnvironment=false")
			}
		}},
		{"PRINT *pmv", "PRINT *pmv ;", func(t *testing.T, in *RunOptions) {
			if !in.Print.PMV {
				t.Error("PMV=false")
			}
		}},
		{"PRINT *helm", "PRINT *helm ;", func(t *testing.T, in *RunOptions) {
			if !in.Print.HeatElements {
				t.Error("HeatElements=false")
			}
		}},
		{"PRINT *log", "PRINT *log ;", func(t *testing.T, in *RunOptions) {
			if !in.Print.Log {
				t.Error("Log=false")
			}
		}},
		{"PRINT *debug", "PRINT *debug ;", func(t *testing.T, in *RunOptions) {
			if !in.Print.Debug {
				t.Error("Debug=false")
			}
		}},
		{"PRINT single day", "PRINT 7/20 ;", func(t *testing.T, in *RunOptions) {
			want := []PrintDay{{Start: MonthDay{7, 20}}}
			if diff := cmp.Diff(want, in.Print.Days); diff != "" {
				t.Error(diff)
			}
		}},
		{"PRINT range", "PRINT 7/20-7/26 ;", func(t *testing.T, in *RunOptions) {
			want := []PrintDay{{Start: MonthDay{7, 20}, End: &MonthDay{7, 26}}}
			if diff := cmp.Diff(want, in.Print.Days); diff != "" {
				t.Error(diff)
			}
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := parseGdat(gdatSection(t, "GDAT\n\t"+c.text+"\n*\n"), stderrMsg())
			c.check(t, in)
		})
	}
}

// C版は `if (s[0] == 'T')` という1文字判定で Tinit を拾う。
// Go 版は綴りを固定して strings.HasPrefix(s, "Tinit") にしている。
// 書式仕様上 RUN ブロックで `T` から始まるキーは Tinit だけなので、
// 実在するキーについては C版と同じ分岐になる。
func TestParseGdat_TinitPrefixMatchesCVersion(t *testing.T) {
	in := parseGdat(gdatSection(t, "GDAT\n\tRUN Tinit=30 ;\n*\n"), stderrMsg())
	if in.Run.InitialTemp == nil || *in.Run.InitialTemp != 30 {
		t.Fatalf("InitialTemp=%v, want 30", in.Run.InitialTemp)
	}
}

// GDAT の誤った指定は入力エラー(C版は警告を出して続行する・黙って読み捨てる・
// 読めなかった月日を 0 として使う)。
func TestParseGdat_BadInputStops(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"不明な行キーワード", "GDAT\n\tXXXX abc ;\n\tRUN 1/1-1/2 ;\n*\n", "XXXX: GDAT の行は FILE / RUN / PRINT"},
		{"FILE の不明キー", "GDAT\n\tFILE w=a.has wx=b ;\n*\n", "wx=b: FILE に指定できるのは"},
		{"FILE の = の無い語", "GDAT\n\tFILE w=a.has bogus ;\n*\n", "bogus: FILE に指定できるのは"},
		{"Tinit に = が無い", "GDAT\n\tRUN Tinit 1/1-1/2 ;\n*\n", "Tinit: 初期温度は Tinit=<温度>"},
		{"RUN の未知の key=", "GDAT\n\tRUN 1/1-1/2 dtime=600 ;\n*\n", "dtime=600: RUN に指定できるキーは"},
		{"RUN のその他の語", "GDAT\n\tRUN 1/1-1/2 fast ;\n*\n", "fast: RUN に指定できない語です"},
		{"RUN の期間の後ろのゴミ", "GDAT\n\tRUN 1/1-1/2x ;\n*\n", "1/1-1/2x: 計算期間は"},
		{"RUN の存在しない日付", "GDAT\n\tRUN 1/1-2/30 ;\n*\n", "RUN 2/30: 2月の日は 1〜29"},
		{"RUN の月 13", "GDAT\n\tRUN (13/1) 1/1-1/2 ;\n*\n", "RUN 13/1: 月は 1〜12"},
		{"PRINT の未知の語", "GDAT\n\tRUN 1/1-1/2 ;\n\tPRINT *wdd ;\n*\n", "*wdd: PRINT に指定できるのは"},
		{"PRINT の存在しない日付", "GDAT\n\tRUN 1/1-1/2 ;\n\tPRINT 4/31 ;\n*\n", "PRINT 4/31: 4月の日は 1〜30"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ee *ExitError
			out := captureMsg(func(o msgOut) {
				ee = catchExitError(t, func() { checkGdat(parseGdat(gdatSection(t, c.in), o), o) })
			})
			if ee == nil || ee.Code != 1 {
				t.Fatalf("入力エラーで止まらない: %v (out=%q)", ee, out)
			}
			if !strings.Contains(out, "<Gdata>") || !strings.Contains(out, c.want) {
				t.Errorf("メッセージ = %q, want %q を含む", out, c.want)
			}
		})
	}
}

// ------------------------------------------------------------------
// buildGdat
// ------------------------------------------------------------------

func TestBuildGdat_FromHandWrittenDTO(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "result")
	o, simc := runBuildGdatSimc(t, gdatSampleOptions(out))

	if o.Wfname != "tokyo_3column_SI.has" {
		t.Errorf("Wfname=%q", o.Wfname)
	}
	if o.Ofname != out {
		t.Errorf("Ofname=%q, want %q", o.Ofname, out)
	}
	if o.RNtype != 'R' {
		t.Errorf("RNtype=%c, want R", o.RNtype)
	}
	if o.Intgtsupw != 'Y' {
		t.Errorf("Intgtsupw=%c, want Y", o.Intgtsupw)
	}
	if o.Dtm != 1800 {
		t.Errorf("dtm=%d, want 1800", o.Dtm)
	}
	if o.Sttmm != 800 {
		t.Errorf("sttmm=%d, want 800 (Stime=8 の 100 倍)", o.Sttmm)
	}
	if o.MaxIterate != 100 {
		t.Errorf("MaxIterate=%d", o.MaxIterate)
	}
	if o.Tini != 20.0 {
		t.Errorf("Tini=%v", o.Tini)
	}
	if o.Dayxs != FNNday(12, 25) {
		t.Errorf("dayxs=%d, want %d", o.Dayxs, FNNday(12, 25))
	}
	if o.Days != FNNday(1, 1) || o.Daye != FNNday(1, 7) {
		t.Errorf("days=%d daye=%d", o.Days, o.Daye)
	}
	// 助走開始日が指定されているので Daytm はそちらになる
	if o.DaytmMon != 12 || o.DaytmDay != 25 {
		t.Errorf("Daytm=%d/%d, want 12/25", o.DaytmMon, o.DaytmDay)
	}
	if o.Wdpri != 1 || o.Revpri != 1 || o.Pmvpri != 1 || !o.Helmkey || !o.Debug {
		t.Errorf("PRINT フラグ: wd=%d rev=%d pmv=%d helm=%v debug=%v",
			o.Wdpri, o.Revpri, o.Pmvpri, o.Helmkey, o.Debug)
	}

	// 出力日: 1/1-1/7 と 12/25
	for d := 1; d <= 7; d++ {
		if o.Pday[d] != 1 {
			t.Errorf("Dayprn[%d]=%d, want 1", d, o.Pday[d])
		}
	}
	if o.Pday[FNNday(12, 25)] != 1 {
		t.Error("12/25 が出力日になっていない")
	}
	if o.Pday[FNNday(6, 1)] != 0 {
		t.Error("指定していない 6/1 が出力日になっている")
	}

	// *log 指定があるのでログファイルが開かれたまま残る
	if simc.Ferr == nil {
		t.Error("*log 指定なのに Ferr が nil")
	}
	if _, err := os.Stat(out + ".log"); err != nil {
		t.Errorf("ログファイルが作られていない: %v", err)
	}
}

// 何も指定しない DTO でも既定値が入ること。
func TestBuildGdat_Defaults(t *testing.T) {
	o, simc := runBuildGdatSimc(t, &RunOptions{})

	if o.Dtm != 3600 {
		t.Errorf("dtm=%d, want 3600", o.Dtm)
	}
	if o.Sttmm != -1 {
		t.Errorf("sttmm=%d, want -1", o.Sttmm)
	}
	if o.Wfname != "" {
		t.Errorf("Wfname=%q, want 空", o.Wfname)
	}
	if o.RNtype != 'C' || o.Intgtsupw != 'N' {
		t.Errorf("WDAT が書き換わっている: RNtype=%c Intgtsupw=%c", o.RNtype, o.Intgtsupw)
	}
	if o.Tini != 0 {
		t.Errorf("RUN が無いので Tini は触られないはずが %v", o.Tini)
	}
	// `*log` 無しなので Ferr は閉じられて nil
	if simc.Ferr != nil {
		t.Error("*log 無しなのに Ferr が残っている")
	}
}

// 出力ファイル名は入力ファイル名から拡張子を落としたもの。
func TestBuildGdat_OfnameDefaultsToInputFileWithoutExtension(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "case.txt")
	o := runBuildGdatWithFile(t, &RunOptions{}, file)

	want := filepath.Join(dir, "case")
	if o.Ofname != want {
		t.Errorf("Ofname=%q, want %q", o.Ofname, want)
	}
}

// `out=` に `/` を含まない名前を書いたときの挙動。
//
// C版は入力ファイル名のディレクトリ部を残して basename だけを置き換えるが、
// 旧 Go 版は置き換え結果を捨てており、結果として
// **拡張子付きの入力ファイル名がそのまま出力名になる**。
// DTO 化でもこの挙動を変えていないことを固定する。
func TestBuildGdat_OutWithoutDelimiterKeepsLegacyBehaviour(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "case.txt")
	o := runBuildGdatWithFile(t, &RunOptions{
		Files: RunFileOptions{Output: "result"},
	}, file)

	if o.Ofname != file {
		t.Errorf("Ofname=%q, want %q (旧 Go 版の挙動)", o.Ofname, file)
	}
}

// 助走開始日を書かなければ本計算開始日が助走開始日になり、Daytm もそちら。
func TestBuildGdat_WarmupDefaultsToStart(t *testing.T) {
	o := runBuildGdat(t, &RunOptions{
		Run: &RunSpec{
			Start: &MonthDay{Month: 7, Day: 20},
			End:   &MonthDay{Month: 7, Day: 26},
		},
	})

	if o.Dayxs != FNNday(7, 20) {
		t.Errorf("dayxs=%d, want %d", o.Dayxs, FNNday(7, 20))
	}
	if o.DaytmMon != 7 || o.DaytmDay != 20 {
		t.Errorf("Daytm=%d/%d, want 7/20", o.DaytmMon, o.DaytmDay)
	}
}

// 周期定常計算(比較テストが一度も通らない経路)。
func TestBuildGdat_Periodic(t *testing.T) {
	o := runBuildGdat(t, &RunOptions{
		Run: &RunSpec{
			Periodic:   &MonthDay{Month: 1, Day: 1},
			RepeatDays: IntPtr(365),
		},
	})

	if !o.Perio {
		t.Errorf("Perio=%v, want true", o.Perio)
	}
	if o.Days != FNNday(1, 1) || o.Dayxs != FNNday(1, 1) {
		t.Errorf("days=%d dayxs=%d", o.Days, o.Dayxs)
	}
	if o.Daye != FNNday(1, 1)+365-1 {
		t.Errorf("daye=%d, want %d", o.Daye, FNNday(1, 1)+364)
	}
	if o.DaytmMon != 1 || o.DaytmDay != 1 {
		t.Errorf("Daytm=%d/%d", o.DaytmMon, o.DaytmDay)
	}
}

// PRINT の範囲指定は開始日 >= 終了日のとき年をまたいで回り込む。
// 単日 `1/1` と範囲 `1/1-1/1` が等価にならないのが C版の仕様。
func TestBuildGdat_PrintRangeWrapsAroundNewYear(t *testing.T) {
	o := runBuildGdat(t, &RunOptions{
		Print: RunPrintOptions{
			Days: []PrintDay{{
				Start: MonthDay{Month: 12, Day: 30},
				End:   &MonthDay{Month: 1, Day: 2},
			}},
		},
	})

	for _, d := range []int{FNNday(12, 30), FNNday(12, 31), FNNday(1, 1), FNNday(1, 2)} {
		if o.Pday[d] != 1 {
			t.Errorf("Dayprn[%d]=%d, want 1", d, o.Pday[d])
		}
	}
	if o.Pday[FNNday(6, 1)] != 0 {
		t.Error("回り込みが行き過ぎている")
	}
}

// 同じ日を範囲で書くと 1 年分すべてが出力日になる(C版の
// `ne = (ns < n ? n : n+365)` の帰結)。単日指定と区別する理由。
func TestBuildGdat_PrintRangeWithSameEndpointsSelectsWholeYear(t *testing.T) {
	same := runBuildGdat(t, &RunOptions{
		Print: RunPrintOptions{Days: []PrintDay{{
			Start: MonthDay{Month: 1, Day: 1},
			End:   &MonthDay{Month: 1, Day: 1},
		}}},
	})
	for d := 1; d <= 365; d++ {
		if same.Pday[d] != 1 {
			t.Fatalf("範囲 1/1-1/1 で Dayprn[%d]=%d, want 1", d, same.Pday[d])
		}
	}

	single := runBuildGdat(t, &RunOptions{
		Print: RunPrintOptions{Days: []PrintDay{{Start: MonthDay{Month: 1, Day: 1}}}},
	})
	if single.Pday[2] != 0 {
		t.Error("単日 1/1 なのに 1/2 まで出力日になっている")
	}
}

// ------------------------------------------------------------------
// 往復の同値性
// ------------------------------------------------------------------

func TestGdat_TextAndProgrammaticPathsAgree(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "result")

	fromText := parseGdat(gdatSection(t, gdatSampleText(out)), stderrMsg())
	byHand := gdatSampleOptions(out)

	if diff := cmp.Diff(byHand, fromText); diff != "" {
		t.Fatalf("DTO が一致しない (-手組み +テキスト):\n%s", diff)
	}

	gotText := runBuildGdat(t, fromText)
	gotHand := runBuildGdat(t, byHand)

	if diff := cmp.Diff(gotHand, gotText, cmp.AllowUnexported(gdatOutputs{})); diff != "" {
		t.Errorf("構築結果が一致しない (-手組み +テキスト):\n%s", diff)
	}
}

func TestRunOptions_JSONRoundTrip(t *testing.T) {
	out := filepath.Join(t.TempDir(), "result")
	want := gdatSampleOptions(out)

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var got RunOptions
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if diff := cmp.Diff(want, &got); diff != "" {
		t.Errorf("JSON 往復で変化した (-want +got):\n%s\nJSON: %s", diff, data)
	}
}

// 未指定の Optional が JSON に出ないこと(omitempty が効いていること)。
func TestRunOptions_JSONOmitsUnspecified(t *testing.T) {
	data, err := json.Marshal(&RunOptions{})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	const want = `{"files":{},"print":{}}`
	if string(data) != want {
		t.Errorf("JSON=%s, want %s", data, want)
	}
}
