// SCHTB / SCHNM / WEEK セクションの DTO 層のテスト。
// 対象は dto_sched.go / eschdata.go の parseSchtb・buildSchtb・parseSchnm・
// buildSchnm・parseWeek・parseDayweek・buildDayweek。
//
// 検証したいこと:
//  1. parseXxx: トークン列 → DTO が入力ファイルの意味論どおりであること
//     (特に C版の「ブロック内の要素分類」規則と、終端 `;` を要素にしないこと)
//  2. buildXxx: **手で組んだ DTO** から SCHDL / 曜日表が構築できること
//     (= プログラマティック経路が動く証拠)
//  3. **`&Schdl.Val[k]` のアドレス安定性**。SCHDL はスケジュール値の実体を
//     唯一所有し、その要素アドレスが 90 箇所に配られるため、
//     確定サイズで確保した後に append されないことが不変条件になる
//  4. 季節・曜日・時刻別スケジュールの展開が正しいこと(年跨ぎを含む)
//  5. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の SCHDL が得られること。JSON 往復でも変わらないこと
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// ただし比較ケース(および samples/)の入力を全件 grep した結果、
//
//	大文字別名 `SSN` / `WKD` / `VL` / `SW`(SCHTB・SCHNM とも)
//	SCHNM の裸のエントリ `<1日スケジュール名>`(季節も曜日も付けない形)
//	WEEK の `1/1=Sun` 以外の起算日
//	1ブロックに複数の季節/設定値を書く形(`-ssn A ... B ...`)
//	`-wkd` に DAYweek に無い曜日名を書く形
//
// は**比較テストが一度も通らない**。その空白をここで埋める。
package eeslism

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// フィクスチャ
// --------------------------------------------------------------------

// schtbSampleText は SCHTB セクション(前処理 Eespre が `%s` 行を集めた形)。
// 実データの書式(年跨ぎ季節・複数期間・指数表記・空定義・切替コード `-`)を網羅する。
const schtbSampleText = `-ssn Winter 11/4-4/21 ;
-ssn Summer 5/30-9/23 ;
-ssn Inter 4/22-5/29 9/24-11/3 ;
-wkd Weekday Mon Tue Wed Thu Fri ;
-wkd Weekend Sat Sun Hol ;
-v TrsetH 0-(22.0)-2400 ;
-v TrsetC 0-(26.0)-2400 ;
-v Kvent 601-(2.50E-02)-700 701-(1.33E-03)-2400 ;
-v TrsetI ;
-s ACSWwd 601-(H)-900 1601-(C)-2300 ;
-s WSCH 001-(N)-800 801-(D)-1700 1701-(N)-2400 ;
-s ACOFF ;
*
`

// schtbSampleInput は schtbSampleText と等価な、手で組んだ DTO。
func schtbSampleInput() *SchtbInput {
	return &SchtbInput{
		Seasons: []SeasonDef{
			{Name: "Winter", Periods: []SeasonPeriod{{StartMonth: 11, StartDay: 4, EndMonth: 4, EndDay: 21}}},
			{Name: "Summer", Periods: []SeasonPeriod{{StartMonth: 5, StartDay: 30, EndMonth: 9, EndDay: 23}}},
			{Name: "Inter", Periods: []SeasonPeriod{
				{StartMonth: 4, StartDay: 22, EndMonth: 5, EndDay: 29},
				{StartMonth: 9, StartDay: 24, EndMonth: 11, EndDay: 3},
			}},
		},
		Weekdays: []WeekdayDef{
			{Name: "Weekday", Days: []string{"Mon", "Tue", "Wed", "Thu", "Fri"}},
			{Name: "Weekend", Days: []string{"Sat", "Sun", "Hol"}},
		},
		ValueSchedules: []DayValueSchedule{
			{Name: "TrsetH", Periods: []DayValuePeriod{{Start: 0, End: 2400, Value: 22.0}}},
			{Name: "TrsetC", Periods: []DayValuePeriod{{Start: 0, End: 2400, Value: 26.0}}},
			{Name: "Kvent", Periods: []DayValuePeriod{
				{Start: 601, End: 700, Value: 2.50e-02},
				{Start: 701, End: 2400, Value: 1.33e-03},
			}},
			{Name: "TrsetI"},
		},
		SwitchSchedules: []DaySwitchSchedule{
			{Name: "ACSWwd", Periods: []DaySwitchPeriod{
				{Start: 601, End: 900, Mode: "H"},
				{Start: 1601, End: 2300, Mode: "C"},
			}},
			{Name: "WSCH", Periods: []DaySwitchPeriod{
				{Start: 1, End: 800, Mode: "N"},
				{Start: 801, End: 1700, Mode: "D"},
				{Start: 1701, End: 2400, Mode: "N"},
			}},
			{Name: "ACOFF"},
		},
	}
}

// schnmSampleText は SCHNM セクション(前処理 Eespre が `%sn` 行を集めた形)。
const schnmSampleText = `-v Trset TrsetH:Winter TrsetC:Summer TrsetI:Inter ;
-v Kventsch Kvent:-Weekday ;
-v Always TrsetH ;
-s ACSW ACOFF ACSWwd:Summer-Weekday ACOFF:Inter ;
-s WSW WSCH ;
*
`

// schnmSampleInput は schnmSampleText と等価な、手で組んだ DTO。
func schnmSampleInput() *SchnmInput {
	return &SchnmInput{
		Schedules: []AnnualScheduleDef{
			{Kind: SchnmValue, Name: "Trset", Entries: []AnnualScheduleEntry{
				{Day: "TrsetH", Season: "Winter"},
				{Day: "TrsetC", Season: "Summer"},
				{Day: "TrsetI", Season: "Inter"},
			}},
			{Kind: SchnmValue, Name: "Kventsch", Entries: []AnnualScheduleEntry{
				{Day: "Kvent", Weekday: "Weekday"},
			}},
			{Kind: SchnmValue, Name: "Always", Entries: []AnnualScheduleEntry{
				{Day: "TrsetH"},
			}},
			{Kind: SchnmSwitch, Name: "ACSW", Entries: []AnnualScheduleEntry{
				{Day: "ACOFF"},
				{Day: "ACSWwd", Season: "Summer", Weekday: "Weekday"},
				{Day: "ACOFF", Season: "Inter"},
			}},
			{Kind: SchnmSwitch, Name: "WSW", Entries: []AnnualScheduleEntry{
				{Day: "WSCH"},
			}},
		},
	}
}

// schedTestDaywk は 1/1 = Sun 起算・祝日なしの曜日表を返す。
//
//	daywk[1]=6(Sun) daywk[2]=0(Mon) … daywk[6]=4(Fri) daywk[7]=5(Sat) daywk[8]=6(Sun)
func schedTestDaywk() []int {
	daywk := make([]int, 366)
	buildDayweek(&WeekInput{Month: 1, Day: 1, Weekday: "Sun"}, &DayweekTable{}, daywk, stderrMsg())
	return daywk
}

// schedTextSchdl はテキスト経路で組み立てた SCHDL を返す(Eeinput と同じ呼び出し順)。
func schedTextSchdl() (*SCHDL, []int) {
	daywk := schedTestDaywk()
	schdl := new(SCHDL)
	Schtable(schtbSampleText, schdl)
	Schname(schdl)
	Schdata(schnmSampleText, "schnm", daywk, schdl, stderrMsg())
	return schdl, daywk
}

// schedDTOSchdl は手で組んだ DTO から SCHDL を組み立てる(プログラマティック経路)。
func schedDTOSchdl() (*SCHDL, []int) {
	daywk := schedTestDaywk()
	schdl := new(SCHDL)
	buildSchtb(liftedSchedules(schtbSampleInput(), nil), schdl)
	Schname(schdl)
	buildSchnm(liftedSchedules(nil, schnmSampleInput()), daywk, schdl, stderrMsg())
	return schdl, daywk
}

func schedCmpOptions() cmp.Options {
	return cmp.Options{cmp.AllowUnexported(SCHDL{}, SEASN{}, WKDY{}, DSCH{}, DSCW{}, SCH{})}
}

// --------------------------------------------------------------------
// 1. parseSchtb
// --------------------------------------------------------------------

func TestParseSchtb(t *testing.T) {
	got := parseSchtb(NewEeTokens(schtbSampleText), stderrMsg())

	if diff := cmp.Diff(schtbSampleInput(), got); diff != "" {
		t.Errorf("parseSchtb (-want +got):\n%s", diff)
	}
}

// 大文字別名 SSN / WKD / VL / SW は小文字版と同じ DTO になる。
// **実データには1件も無い**のでここでしか検証されない。
func TestParseSchtb_UppercaseAliases(t *testing.T) {
	upper := strings.NewReplacer(
		"-ssn ", "SSN ",
		"-wkd ", "WKD ",
		"-v ", "VL ",
		"-s ", "SW ",
	).Replace(schtbSampleText)

	if diff := cmp.Diff(schtbSampleInput(), parseSchtb(NewEeTokens(upper), stderrMsg())); diff != "" {
		t.Errorf("大文字別名で DTO が変わった (-want +got):\n%s", diff)
	}
}

// 終端の `;` は時間帯・曜日名の要素にならない(C版 eschdata.c の
// `while (fscanf(fi,"%s", s), s[0] != ';')` と同じ)。
//
// 旧 Go 実装は GetLogicalLine() の戻り値をそのまま数えていたため、
// `-v` / `-s` / `-wkd` の末尾に stime=etime=0 のダミー要素ができていた。
func TestParseSchtb_TerminatorIsNotAnElement(t *testing.T) {
	in := parseSchtb(NewEeTokens("-v A 0-(1.0)-2400 ;\n-s B 0-(H)-2400 ;\n-wkd C Mon ;\n*\n"), stderrMsg())

	if n := len(in.ValueSchedules[0].Periods); n != 1 {
		t.Errorf("-v の時間帯数 = %d, want 1 (`;` が要素に混ざっている)", n)
	}
	if n := len(in.SwitchSchedules[0].Periods); n != 1 {
		t.Errorf("-s の時間帯数 = %d, want 1 (`;` が要素に混ざっている)", n)
	}
	if n := len(in.Weekdays[0].Days); n != 1 {
		t.Errorf("-wkd の曜日数 = %d, want 1 (`;` が要素に混ざっている)", n)
	}

	// build まで通したときの N も C版と一致する
	var schdl SCHDL
	buildSchtb(liftedSchedules(in, nil), &schdl)
	if schdl.Dsch[0].N != 1 || len(schdl.Dsch[0].stime) != 1 {
		t.Errorf("DSCH.N = %d (stime=%v), want 1", schdl.Dsch[0].N, schdl.Dsch[0].stime)
	}
	if schdl.Dscw[0].N != 1 || len(schdl.Dscw[0].stime) != 1 {
		t.Errorf("DSCW.N = %d (stime=%v), want 1", schdl.Dscw[0].N, schdl.Dscw[0].stime)
	}
}

// 時間帯を1つも持たない定義(`%s -s ACOFF ;` は実データにある)。
func TestParseSchtb_EmptyDefinition(t *testing.T) {
	in := parseSchtb(NewEeTokens("-v TrsetI ;\n-s ACOFF ;\n*\n"), stderrMsg())

	if len(in.ValueSchedules) != 1 || in.ValueSchedules[0].Name != "TrsetI" ||
		len(in.ValueSchedules[0].Periods) != 0 {
		t.Errorf("空の -v = %+v", in.ValueSchedules)
	}
	if len(in.SwitchSchedules) != 1 || in.SwitchSchedules[0].Name != "ACOFF" ||
		len(in.SwitchSchedules[0].Periods) != 0 {
		t.Errorf("空の -s = %+v", in.SwitchSchedules)
	}

	var schdl SCHDL
	buildSchtb(liftedSchedules(in, nil), &schdl)
	if schdl.Dscw[0].N != 0 || len(schdl.Dscw[0].dcode) != 0 {
		t.Errorf("空の DSCW: N=%d len(dcode)=%d, want 0 0", schdl.Dscw[0].N, len(schdl.Dscw[0].dcode))
	}
	// 該当時間帯が無いので常に 'x'(未設定)
	scw := newSCH("", 0)
	if m := scwmode(1, 1200, &scw, schdl.Dscw); m != 'x' {
		t.Errorf("scwmode = %q, want 'x'", m)
	}
}

// C版は「`-` を含まない → 季節名」「`(` を含まない → 設定値名」で要素を分類するので、
// 1つのブロックに複数の定義を書ける。**実データには無い形**。
func TestParseSchtb_MultipleDefinitionsInOneBlock(t *testing.T) {
	in := parseSchtb(NewEeTokens("-ssn A 1/1-3/31 B 4/1-6/30 ;\n-v X 0-(1.0)-1200 Y 1201-(2.0)-2400 ;\n*\n"), stderrMsg())

	want := &SchtbInput{
		Seasons: []SeasonDef{
			{Name: "A", Periods: []SeasonPeriod{{StartMonth: 1, StartDay: 1, EndMonth: 3, EndDay: 31}}},
			{Name: "B", Periods: []SeasonPeriod{{StartMonth: 4, StartDay: 1, EndMonth: 6, EndDay: 30}}},
		},
		ValueSchedules: []DayValueSchedule{
			{Name: "X", Periods: []DayValuePeriod{{Start: 0, End: 1200, Value: 1.0}}},
			{Name: "Y", Periods: []DayValuePeriod{{Start: 1201, End: 2400, Value: 2.0}}},
		},
	}
	if diff := cmp.Diff(want, in); diff != "" {
		t.Errorf("1ブロック複数定義 (-want +got):\n%s", diff)
	}

	// C版は `Sn->N = js+1` / `Dh->N = ++jsc` をループ外で1回しか実行しないため
	// 最後以外の定義の N が 0 のまま残るが、DTO 経路は各定義に正しい N を入れる。
	var schdl SCHDL
	buildSchtb(liftedSchedules(in, nil), &schdl)
	if schdl.Seasn[0].N != 1 || schdl.Seasn[1].N != 1 {
		t.Errorf("SEASN.N = %d, %d, want 1, 1", schdl.Seasn[0].N, schdl.Seasn[1].N)
	}
}

// 書式に合わない SCHTB の要素は入力エラー(C版は sscanf の読み損ねを検査せず、切替コードに
// 直前の値を使う・時分を読み残すなどして黙って続行する)。
func TestParseSchtb_BadElementsStop(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"切替コードが読めない", "-s A 0-(H)-1200 (bogus 1201-(C)-2400 ;\n*\n", "-s A (bogus: 時間帯は"},
		{"最初の時間帯から読めない", "-s A (bogus ;\n*\n", "-s A (bogus: 時間帯は"},
		{"切替コードが2文字", "-s A 0-(ON)-2400 ;\n*\n", "-s A 0-(ON)-2400: 時間帯は"},
		{"設定値の小数点がカンマ", "-v Z 000-(21,5)-2400 ;\n*\n", "-v Z 000-(21,5)-2400: 時間帯は"},
		{"設定値の後ろのゴミ", "-v Z 000-(21)-2400x ;\n*\n", "-v Z 000-(21)-2400x: 時間帯は"},
		{"時刻 2500", "-v Z 000-(21)-2500 ;\n*\n", "-v Z 000-(21)-2500: 時分は"},
		{"分が 60", "-s A 0860-(H)-2400 ;\n*\n", "-s A 0860-(H)-2400: 時分は"},
		{"曜日名の誤り", "-wkd Weekday Mon Tues ;\n*\n", "-wkd Weekday Tues: 曜日名は"},
		{"季節の期間の書式", "-ssn Summer 6/1-9/30x ;\n*\n", "-ssn Summer 6/1-9/30x: 季節の期間は"},
		{"季節の存在しない日", "-ssn Summer 6/1-9/31 ;\n*\n", "-ssn Summer 6/1-9/31: 9/31: 9月の日は 1〜30"},
		{"季節名の無い期間", "-ssn 6/1-9/30 ;\n*\n", "-ssn  6/1-9/30: 期間の前に季節名"},
		{"設定値名の無い時間帯", "-v 0-(1)-2400 ;\n*\n", "-v  0-(1)-2400: 時間帯の前に設定値名"},
		{"不明なブロック種別", "-x Y ;\n*\n", "-x: SCHTB の定義は"},
		{"空の -wkd", "-wkd ;\n*\n", "-wkd  ;: 曜日設定名がありません"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ee *ExitError
			out := captureMsg(func(o msgOut) {
				ee = catchExitError(t, func() { parseSchtb(NewEeTokens(c.in), o) })
			})
			if ee == nil || ee.Code != 1 {
				t.Fatalf("入力エラーで止まらない: %v (out=%q)", ee, out)
			}
			if !strings.Contains(out, "<Schtable>") || !strings.Contains(out, c.want) {
				t.Errorf("メッセージ = %q, want %q を含む", out, c.want)
			}
		})
	}
}

// 時間帯の抜け(どの時間帯にも当たらない時刻)は「指定なし」として使う正しい入力がありうるので
// 止めない(scwmode は 'x'、schval は -999 を返す)。
func TestParseSchtb_GapIsAccepted(t *testing.T) {
	in := parseSchtb(NewEeTokens("-v A 800-(1.0)-1200 1300-(2.0)-1800 ;\n-s B 800-(H)-1200 ;\n*\n"), stderrMsg())
	if n := len(in.ValueSchedules[0].Periods); n != 2 {
		t.Errorf("-v の時間帯数 = %d, want 2", n)
	}
}

// 指数表記の設定値(`2.50E-02`)が読めること。実データ(標準住宅の換気量)にある。
func TestParseSchtb_ExponentialValue(t *testing.T) {
	in := parseSchtb(NewEeTokens("-v Kvent 601-(2.50E-02)-700 ;\n*\n"), stderrMsg())

	if got := in.ValueSchedules[0].Periods[0].Value; got != 2.50e-02 {
		t.Errorf("Value = %v, want 0.025", got)
	}
}

// --------------------------------------------------------------------
// 2. buildSchtb(手で組んだ DTO から)
// --------------------------------------------------------------------

func TestBuildSchtb_FromHandBuiltDTO(t *testing.T) {
	var schdl SCHDL
	buildSchtb(liftedSchedules(schtbSampleInput(), nil), &schdl)

	// 季節: 月日 → 通日
	if diff := cmp.Diff([]int{308}, schdl.Seasn[0].sday); diff != "" {
		t.Errorf("Winter sday (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]int{111}, schdl.Seasn[0].eday); diff != "" {
		t.Errorf("Winter eday (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]int{112, 267}, schdl.Seasn[2].sday); diff != "" {
		t.Errorf("Inter sday (-want +got):\n%s", diff)
	}
	if schdl.Seasn[2].N != 2 {
		t.Errorf("Inter N = %d, want 2", schdl.Seasn[2].N)
	}

	// 曜日: 名前 → フラグ
	if diff := cmp.Diff([8]bool{true, true, true, true, true, false, false, false}, schdl.Wkdy[0].wday); diff != "" {
		t.Errorf("Weekday wday (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([8]bool{false, false, false, false, false, true, true, true}, schdl.Wkdy[1].wday); diff != "" {
		t.Errorf("Weekend wday (-want +got):\n%s", diff)
	}

	// 設定値スケジュール
	if diff := cmp.Diff([]float64{2.50e-02, 1.33e-03}, schdl.Dsch[2].val); diff != "" {
		t.Errorf("Kvent val (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]int{601, 701}, schdl.Dsch[2].stime); diff != "" {
		t.Errorf("Kvent stime (-want +got):\n%s", diff)
	}

	// 切替スケジュール
	if diff := cmp.Diff([]ControlSWType{'H', 'C'}, schdl.Dscw[0].mode); diff != "" {
		t.Errorf("ACSWwd mode (-want +got):\n%s", diff)
	}
}

// DSCW.dcode(C版の Nmod は len(dcode))は「重複を除いた出現順」(C版 eschdata.c と同じ)。
//
// 内部モデル・C版のどちらでも一度も読まれないデッドフィールドだが、
// 旧 Go 実装は集計ループが時間帯ループの外にあり常に Nmod=1 だった。
func TestBuildSchtb_NmodCountsDistinctCodes(t *testing.T) {
	var schdl SCHDL
	buildSchtb(liftedSchedules(schtbSampleInput(), nil), &schdl)

	tests := []struct {
		name  string
		idx   int
		nmod  int
		codes []ControlSWType
	}{
		{"ACSWwd", 0, 2, []ControlSWType{'H', 'C'}},
		{"WSCH", 1, 2, []ControlSWType{'N', 'D'}}, // N が2回出るが種類は2
		{"ACOFF", 2, 0, nil},
	}
	for _, tt := range tests {
		dw := schdl.Dscw[tt.idx]
		if dw.name != tt.name {
			t.Fatalf("Dscw[%d].name = %q, want %q", tt.idx, dw.name, tt.name)
		}
		if len(dw.dcode) != tt.nmod {
			t.Errorf("%s: len(dcode) = %d, want %d", tt.name, len(dw.dcode), tt.nmod)
		}
		for i, c := range tt.codes {
			if dw.dcode[i] != c {
				t.Errorf("%s: dcode[%d] = %q, want %q", tt.name, i, dw.dcode[i], c)
			}
		}
	}
}

// DAYweek に無い曜日名は黙って無視される(C版と同じ)。**実データには無い形**。
func TestBuildSchtb_UnknownWeekdayNameIsIgnored(t *testing.T) {
	var schdl SCHDL
	buildSchtb(liftedSchedules(&SchtbInput{
		Weekdays: []WeekdayDef{{Name: "W", Days: []string{"Mon", "Nichiyobi", "Sun"}}},
	}, nil), &schdl)

	want := [8]bool{true, false, false, false, false, false, true, false}
	if diff := cmp.Diff(want, schdl.Wkdy[0].wday); diff != "" {
		t.Errorf("未知の曜日名 (-want +got):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 3. parseSchnm
// --------------------------------------------------------------------

func TestParseSchnm(t *testing.T) {
	got := parseSchnm(NewEeTokens(schnmSampleText), stderrMsg())

	if diff := cmp.Diff(schnmSampleInput(), got); diff != "" {
		t.Errorf("parseSchnm (-want +got):\n%s", diff)
	}
}

// エントリ4形式。裸の `<名前>` は**実データには1件も無い**。
func TestParseSchnm_EntryForms(t *testing.T) {
	in := parseSchnm(NewEeTokens("-v S TrsetC TrsetH:Winter ACSWLDwd:Summer-Weekday ACSWLDwe:-Weekend ;\n*\n"), stderrMsg())

	want := []AnnualScheduleEntry{
		{Day: "TrsetC"},
		{Day: "TrsetH", Season: "Winter"},
		{Day: "ACSWLDwd", Season: "Summer", Weekday: "Weekday"},
		{Day: "ACSWLDwe", Weekday: "Weekend"},
	}
	if diff := cmp.Diff(want, in.Schedules[0].Entries); diff != "" {
		t.Errorf("エントリ書式 (-want +got):\n%s", diff)
	}
}

// 大文字別名 VL / SW。**実データには1件も無い**。
func TestParseSchnm_UppercaseAliases(t *testing.T) {
	upper := strings.NewReplacer("-v ", "VL ", "-s ", "SW ").Replace(schnmSampleText)

	if diff := cmp.Diff(schnmSampleInput(), parseSchnm(NewEeTokens(upper), stderrMsg())); diff != "" {
		t.Errorf("大文字別名で DTO が変わった (-want +got):\n%s", diff)
	}
}

// C版は `-v`/`VL` 以外を全て切替として扱うが、Go版は打ち切る(旧実装の挙動を維持)。
func TestParseSchnm_UnknownKeywordPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("未知のキーワードで panic しなかった")
		}
	}()
	parseSchnm(NewEeTokens("-x S TrsetC ;\n*\n"), stderrMsg())
}

// --------------------------------------------------------------------
// 4. buildSchnm(季節・曜日・年跨ぎの展開)
// --------------------------------------------------------------------

func TestBuildSchnm_SeasonExpansion(t *testing.T) {
	schdl, _ := schedDTOSchdl()

	// Sch の並びは「Dsch 由来(Schname) → SCHNM 由来」
	// Dsch = TrsetH(0) TrsetC(1) Kvent(2) TrsetI(3)
	sch := findSch(t, schdl.Sch, "Trset")

	tests := []struct {
		day  int
		want int // Dsch の添字
		why  string
	}{
		{1, 0, "1/1 は Winter(11/4-4/21 の年跨ぎ) → TrsetH"},
		{111, 0, "4/21 は Winter の最終日"},
		{112, 3, "4/22 は Inter → TrsetI"},
		{149, 3, "5/29 は Inter の最終日"},
		{150, 1, "5/30 は Summer → TrsetC"},
		{266, 1, "9/23 は Summer の最終日"},
		{267, 3, "9/24 は Inter の第2期間"},
		{307, 3, "11/3 は Inter の最終日"},
		{308, 0, "11/4 は Winter の開始日"},
		{365, 0, "12/31 は Winter"},
	}
	for _, tt := range tests {
		if got := sch.day[tt.day]; got != tt.want {
			t.Errorf("Trset.day[%d] = %d, want %d (%s)", tt.day, got, tt.want, tt.why)
		}
	}
}

func TestBuildSchnm_WeekdayExpansion(t *testing.T) {
	schdl, daywk := schedDTOSchdl()
	sch := findSch(t, schdl.Sch, "Kventsch")

	// 1/1=Sun 起算なので day2..day6 が Mon..Fri
	for _, d := range []int{2, 3, 4, 5, 6} {
		if sch.day[d] != 2 { // Kvent は Dsch[2]
			t.Errorf("Kventsch.day[%d] = %d, want 2 (daywk=%d)", d, sch.day[d], daywk[d])
		}
	}
	for _, d := range []int{1, 7, 8} {
		if sch.day[d] != -1 {
			t.Errorf("Kventsch.day[%d] = %d, want -1 (daywk=%d)", d, sch.day[d], daywk[d])
		}
	}
}

// 季節指定が無いエントリは `day = 1..dmax(366)` を回るが、day=366 は d=1 に
// 折り返すので実際に塗られるのは添字 1〜365。添字 0 は未使用のまま -1 に残る
// (C版 eschdata.c の `d = (day > 365 ? day-365 : day)` と同じ)。
func TestBuildSchnm_NoSeasonCoversDay1To365(t *testing.T) {
	schdl, _ := schedDTOSchdl()
	sch := findSch(t, schdl.Sch, "Always")

	for d := 1; d <= 365; d++ {
		if sch.day[d] != 0 { // TrsetH は Dsch[0]
			t.Fatalf("Always.day[%d] = %d, want 0", d, sch.day[d])
		}
	}
	if sch.day[0] != -1 {
		t.Errorf("Always.day[0] = %d, want -1 (インデックス0は未使用)", sch.day[0])
	}
}

// 切替スケジュールも季節・曜日で展開される。
// **後に書いたエントリが先のエントリを上書きする**(365日分の配列を順に塗るため)。
func TestBuildSchnm_SwitchExpansion(t *testing.T) {
	schdl, _ := schedDTOSchdl()
	scw := findSch(t, schdl.Scw, "ACSW")

	// Dscw = ACSWwd(0) WSCH(1) ACOFF(2)
	// `-s ACSW ACOFF ACSWwd:Summer-Weekday ACOFF:Inter ;`
	// 1/1=Sun 起算なので通日 d の曜日番号は (d+5)%7。
	tests := []struct {
		day  int
		want int
		why  string
	}{
		{1, 2, "1/1(Sun) は裸の ACOFF が塗った分"},
		{112, 2, "4/22 は Inter → ACOFF"},
		{149, 2, "5/29 は Inter の最終日"},
		{150, 0, "5/30(Tue) は Summer の平日 → ACSWwd"},
		{154, 2, "6/3(Sat) は Summer だが平日でないので裸の ACOFF のまま"},
		{155, 2, "6/4(Sun) も同様"},
		{365, 2, "12/31 は Winter だが指定が無いので裸の ACOFF のまま"},
	}
	for _, tt := range tests {
		if got := scw.day[tt.day]; got != tt.want {
			t.Errorf("ACSW.day[%d] = %d, want %d (%s)", tt.day, got, tt.want, tt.why)
		}
	}
}

// 割り当てが無い日は -1 のまま残る(設定値側は schval が FNOP を返す)。
func TestBuildSchnm_UnassignedDayStaysMinusOne(t *testing.T) {
	daywk := schedTestDaywk()
	schdl := new(SCHDL)
	buildSchtb(liftedSchedules(schtbSampleInput(), nil), schdl)
	Schname(schdl)
	buildSchnm(liftedSchedules(nil, &SchnmInput{Schedules: []AnnualScheduleDef{
		{Kind: SchnmValue, Name: "OnlySummer", Entries: []AnnualScheduleEntry{
			{Day: "TrsetC", Season: "Summer"},
		}},
	}}), daywk, schdl, stderrMsg())

	sch := findSch(t, schdl.Sch, "OnlySummer")
	if sch.day[150] != 1 {
		t.Errorf("OnlySummer.day[150] = %d, want 1 (TrsetC)", sch.day[150])
	}
	if sch.day[1] != -1 {
		t.Errorf("OnlySummer.day[1] = %d, want -1", sch.day[1])
	}
	if got := schval(1, 1200, sch, schdl.Dsch); got != FNOP {
		t.Errorf("schval(未割当日) = %v, want FNOP", got)
	}
}

// 実行時の値取り出し(schval / scwmode)まで通す。
func TestBuildSchnm_SchvalAtTimeOfDay(t *testing.T) {
	schdl, _ := schedDTOSchdl()

	kvent := findSch(t, schdl.Sch, "Kventsch")
	if got := schval(2, 630, kvent, schdl.Dsch); got != 2.50e-02 {
		t.Errorf("schval(day=2, 06:30) = %v, want 0.025", got)
	}
	if got := schval(2, 1200, kvent, schdl.Dsch); got != 1.33e-03 {
		t.Errorf("schval(day=2, 12:00) = %v, want 0.00133", got)
	}
	// 時間帯に該当しない(0:00〜6:00)は未設定
	if got := schval(2, 130, kvent, schdl.Dsch); got != FNOP {
		t.Errorf("schval(day=2, 01:30) = %v, want FNOP", got)
	}
	// 曜日が該当しない日は day[]=-1 なので未設定
	if got := schval(1, 630, kvent, schdl.Dsch); got != FNOP {
		t.Errorf("schval(day=1[Sun], 06:30) = %v, want FNOP", got)
	}
}

func findSch(t *testing.T, list []SCH, name string) *SCH {
	t.Helper()
	for i := range list {
		if list[i].name == name {
			return &list[i]
		}
	}
	t.Fatalf("スケジュール %q が見つからない", name)
	return nil
}

// --------------------------------------------------------------------
// 5. WEEK / dayweek.efl
// --------------------------------------------------------------------

func TestParseWeek(t *testing.T) {
	// Eespre が作る week.ewk 相当の文字列
	got := parseWeek("1/1=Sun ; \n", stderrMsg())
	if diff := cmp.Diff(&WeekInput{Month: 1, Day: 1, Weekday: "Sun"}, got); diff != "" {
		t.Errorf("parseWeek (-want +got):\n%s", diff)
	}

	// 実データには `1/1=Sun` しか無いので他の起算日はここでしか通らない
	got2 := parseWeek("\t7/15=Wed ; \n", stderrMsg())
	if diff := cmp.Diff(&WeekInput{Month: 7, Day: 15, Weekday: "Wed"}, got2); diff != "" {
		t.Errorf("parseWeek(7/15=Wed) (-want +got):\n%s", diff)
	}
}

func TestParseWeek_InvalidPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("不正な WEEK で panic しなかった")
		}
	}()
	parseWeek("Sunday ;\n", stderrMsg())
}

func TestParseDayweek(t *testing.T) {
	const efl = "1/1=Mon\nholiday  1/1  1/15\n         2/11\n\t ;\n"
	got := parseDayweek(efl)

	want := &DayweekTable{
		Start: &WeekInput{Month: 1, Day: 1, Weekday: "Mon"},
		Holidays: []MonthDay{
			{Month: 1, Day: 1},
			{Month: 1, Day: 15},
			{Month: 2, Day: 11},
		},
	}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(DayweekTable{})); diff != "" {
		t.Errorf("parseDayweek (-want +got):\n%s", diff)
	}
}

// 実物の Base/dayweek.efl が読めること。
func TestParseDayweek_RealCatalog(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "Base", "dayweek.efl"))
	if err != nil {
		t.Skipf("Base/dayweek.efl が読めない: %v", err)
	}
	tbl := parseDayweek(string(b))

	if tbl.Start == nil || tbl.Start.Weekday != "Mon" || tbl.Start.Month != 1 || tbl.Start.Day != 1 {
		t.Errorf("Start = %+v, want 1/1=Mon", tbl.Start)
	}
	if len(tbl.Holidays) != 15 {
		t.Errorf("祝日数 = %d, want 15 (%+v)", len(tbl.Holidays), tbl.Holidays)
	}
	// 1行目の `1/1=Mon` を祝日として拾っていないこと(C版は %*s で読み飛ばす)
	n := 0
	for _, h := range tbl.Holidays {
		if h.Month == 1 && h.Day == 1 {
			n++
		}
	}
	if n != 1 {
		t.Errorf("1/1 の祝日エントリ数 = %d, want 1", n)
	}
}

// WEEK があればカタログの起算日より優先される。
func TestBuildDayweek_WeekOverridesCatalog(t *testing.T) {
	tbl := &DayweekTable{Start: &WeekInput{Month: 1, Day: 1, Weekday: "Mon"}}

	daywk := make([]int, 366)
	buildDayweek(&WeekInput{Month: 1, Day: 1, Weekday: "Sun"}, tbl, daywk, stderrMsg())

	if daywk[1] != 6 { // Sun
		t.Errorf("daywk[1] = %d, want 6 (Sun)", daywk[1])
	}
	if daywk[2] != 0 { // Mon
		t.Errorf("daywk[2] = %d, want 0 (Mon)", daywk[2])
	}
}

// WEEK が無ければカタログの起算日(dayweek.efl の1行目)を使う。
func TestBuildDayweek_UsesCatalogWhenWeekAbsent(t *testing.T) {
	tbl := &DayweekTable{Start: &WeekInput{Month: 1, Day: 1, Weekday: "Mon"}}

	daywk := make([]int, 366)
	buildDayweek(nil, tbl, daywk, stderrMsg())

	if daywk[1] != 0 {
		t.Errorf("daywk[1] = %d, want 0 (Mon)", daywk[1])
	}
	if daywk[7] != 6 {
		t.Errorf("daywk[7] = %d, want 6 (Sun)", daywk[7])
	}
}

// 祝日は曜日の巡回を「上書き」する(巡回自体はずらさない)。
func TestBuildDayweek_HolidaysOverwrite(t *testing.T) {
	tbl := &DayweekTable{Holidays: []MonthDay{{Month: 1, Day: 3}, {Month: 12, Day: 31}}}

	daywk := make([]int, 366)
	buildDayweek(&WeekInput{Month: 1, Day: 1, Weekday: "Mon"}, tbl, daywk, stderrMsg())

	if daywk[3] != 7 {
		t.Errorf("daywk[3] = %d, want 7 (Hol)", daywk[3])
	}
	if daywk[365] != 7 {
		t.Errorf("daywk[365] = %d, want 7 (Hol)", daywk[365])
	}
	// 祝日の翌日は巡回どおり(1/1=Mon なので 1/4 = Thu = 3)
	if daywk[4] != 3 {
		t.Errorf("daywk[4] = %d, want 3 (Thu)", daywk[4])
	}
}

// 起算日が年の途中でも 365 日分が埋まる。
func TestBuildDayweek_StartMidYearWraps(t *testing.T) {
	daywk := make([]int, 366)
	buildDayweek(&WeekInput{Month: 7, Day: 1, Weekday: "Mon"}, &DayweekTable{}, daywk, stderrMsg())

	if daywk[182] != 0 { // 7/1 = Mon
		t.Errorf("daywk[182] = %d, want 0", daywk[182])
	}
	// 年末で折り返して 1/1 まで埋まる
	if daywk[1] == 0 && daywk[2] == 0 && daywk[3] == 0 {
		t.Error("年始が埋まっていない")
	}
	for d := 1; d <= 365; d++ {
		if daywk[d] < 0 || daywk[d] > 6 {
			t.Fatalf("daywk[%d] = %d, want 0..6", d, daywk[d])
		}
	}
}

// Dayweek(テキスト経路)は key の有無で WEEK / カタログを切り替える。
func TestDayweek_KeySelectsSource(t *testing.T) {
	const efl = "1/1=Mon\nholiday 1/3 ;\n"

	withWeek := make([]int, 366)
	Dayweek(efl, "1/1=Sun ; \n", withWeek, 1, stderrMsg())

	withoutWeek := make([]int, 366)
	Dayweek(efl, "1/1=Sun ; \n", withoutWeek, 0, stderrMsg())

	if withWeek[1] != 6 {
		t.Errorf("key=1: daywk[1] = %d, want 6 (WEEK の Sun)", withWeek[1])
	}
	if withoutWeek[1] != 0 {
		t.Errorf("key=0: daywk[1] = %d, want 0 (カタログの Mon)", withoutWeek[1])
	}
	// 祝日はどちらもカタログから
	if withWeek[3] != 7 || withoutWeek[3] != 7 {
		t.Errorf("祝日 1/3: key=1 %d, key=0 %d, want 7 7", withWeek[3], withoutWeek[3])
	}
}

// --------------------------------------------------------------------
// 6. SCHDL.Val / Isw のアドレス安定性【最重要】
// --------------------------------------------------------------------

// Val / Isw は Sch / Scw の**確定サイズ**で確保されている(cap に余裕が無いので
// 以後 append すれば必ず再確保 = 共有断裂が起きる。それを起こさないことが不変条件)。
func TestSchdl_ValIswAllocatedAtFinalSize(t *testing.T) {
	schdl, _ := schedTextSchdl()

	// Dsch 4個 + SCHNM の -v 3個
	if len(schdl.Sch) != 7 {
		t.Fatalf("len(Sch) = %d, want 7", len(schdl.Sch))
	}
	// Dscw 3個 + SCHNM の -s 2個
	if len(schdl.Scw) != 5 {
		t.Fatalf("len(Scw) = %d, want 5", len(schdl.Scw))
	}

	if len(schdl.Val) != len(schdl.Sch) || cap(schdl.Val) != len(schdl.Sch) {
		t.Errorf("Val: len=%d cap=%d, want %d %d",
			len(schdl.Val), cap(schdl.Val), len(schdl.Sch), len(schdl.Sch))
	}
	if len(schdl.Isw) != len(schdl.Scw) || cap(schdl.Isw) != len(schdl.Scw) {
		t.Errorf("Isw: len=%d cap=%d, want %d %d",
			len(schdl.Isw), cap(schdl.Isw), len(schdl.Scw), len(schdl.Scw))
	}
}

// 構築直後に配ったポインタが、毎ステップの Eeschdlr の書き込みを見続ける。
//
// これが SCHDL 設計の要(`&Schdl.Val[k]` が 90 箇所に配られている)。
func TestSchdl_ValPointerStableAcrossEeschdlr(t *testing.T) {
	schdl, _ := schedTextSchdl()

	// buildExsrf 等がやるのと同じ経路でポインタを取る
	valPtr := make([]*float64, len(schdl.Sch))
	for i := range schdl.Sch {
		p := schdlValPtr(schdl, schdl.Sch[i].name, stderrMsg())
		if p == nil {
			t.Fatalf("schdlValPtr(%q) = nil", schdl.Sch[i].name)
		}
		valPtr[i] = p
	}
	iswPtr := make([]*ControlSWType, len(schdl.Scw))
	for i := range schdl.Scw {
		iswPtr[i] = &schdl.Isw[i]
	}

	simc := &SIMCONTL{}
	rmvls := &RMVLS{}

	// 曜日・時刻を変えながら複数ステップ回す
	for _, step := range []struct{ day, ttmm int }{{2, 630}, {2, 1200}, {1, 1200}, {308, 900}} {
		Eeschdlr(simc, step.day, step.ttmm, schdl, rmvls)

		for i := range schdl.Sch {
			if *valPtr[i] != schdl.Val[i] {
				t.Fatalf("day=%d ttmm=%d: Val[%d] のポインタが実体を指していない (%v != %v)",
					step.day, step.ttmm, i, *valPtr[i], schdl.Val[i])
			}
			want := schval(step.day, step.ttmm, &schdl.Sch[i], schdl.Dsch)
			if *valPtr[i] != want {
				t.Fatalf("day=%d ttmm=%d: *valPtr[%d] = %v, want %v",
					step.day, step.ttmm, i, *valPtr[i], want)
			}
		}
		for i := range schdl.Scw {
			if *iswPtr[i] != schdl.Isw[i] {
				t.Fatalf("day=%d ttmm=%d: Isw[%d] のポインタが実体を指していない",
					step.day, step.ttmm, i)
			}
		}
	}

	// 値が実際に変化していること(全部 FNOP で通っていないこと)
	Eeschdlr(simc, 2, 630, schdl, rmvls)
	found := false
	for i := range valPtr {
		if *valPtr[i] == 2.50e-02 {
			found = true
		}
	}
	if !found {
		t.Error("Kventsch の値がポインタ越しに見えない(テストが空回りしている)")
	}
}

// Schname と Schdata の2段階確保のうち、**効くのは Schdata の側**であること。
// (C版 eeinput_s.c は Schdata の後で1回だけ確保する)
func TestSchdl_SchnameAllocationIsSupersededBySchdata(t *testing.T) {
	daywk := schedTestDaywk()
	schdl := new(SCHDL)
	Schtable(schtbSampleText, schdl)
	Schname(schdl)

	// Schname の時点では Dsch/Dscw 由来の分しか無い
	if len(schdl.Val) != 4 || len(schdl.Isw) != 3 {
		t.Fatalf("Schname 直後: len(Val)=%d len(Isw)=%d, want 4 3", len(schdl.Val), len(schdl.Isw))
	}

	Schdata(schnmSampleText, "schnm", daywk, schdl, stderrMsg())

	if len(schdl.Val) != len(schdl.Sch) || len(schdl.Isw) != len(schdl.Scw) {
		t.Errorf("Schdata 後: len(Val)=%d len(Sch)=%d / len(Isw)=%d len(Scw)=%d",
			len(schdl.Val), len(schdl.Sch), len(schdl.Isw), len(schdl.Scw))
	}
}

// 不変条件の番犬: SCHDL.Sch / Scw / Val / Isw への append・make が
// スケジュール構築(eschdata.go / sched.go)の外に現れないこと。
//
// 「確定サイズで確保してから配り、以後 append しない」は型で表現できないので、
// パッケージのソースを静的に見張る。ここが落ちたら
// `&Schdl.Val[k]` の共有が黙って壊れている可能性がある。
func TestSchdl_NoAppendToSchOutsideScheduleBuild(t *testing.T) {
	allowed := map[string]bool{
		"eschdata.go": true, // Schname / buildSchnm の append
		"sched.go":    true, // allocValIsw の make
	}
	re := regexp.MustCompile(`\.(Sch|Scw|Val|Isw)\s*=\s*(append|make)\(`)

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("os.ReadDir: %v", err)
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if allowed[name] {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("os.ReadFile(%s): %v", name, err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if re.MatchString(line) {
				t.Errorf("%s:%d に SCHDL.Sch/Scw/Val/Isw への append/make がある。"+
					"&Schdl.Val[k] のアドレス共有が壊れる恐れがある:\n\t%s",
					name, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// --------------------------------------------------------------------
// 7. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の SCHDL が得られる。
func TestSched_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Schtable / Schdata(= parse → build)
	schdlText, _ := schedTextSchdl()

	// (b) プログラマティック経路: 手で組んだ DTO → build
	schdlDTO, _ := schedDTOSchdl()

	if diff := cmp.Diff(schdlText, schdlDTO, schedCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で SCHDL が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(schdlText.Seasn) != 3 || len(schdlText.Wkdy) != 2 ||
		len(schdlText.Dsch) != 4 || len(schdlText.Dscw) != 3 ||
		len(schdlText.Sch) != 7 || len(schdlText.Scw) != 5 {
		t.Fatalf("テキスト経路が期待どおり構築できていない: %d %d %d %d %d %d",
			len(schdlText.Seasn), len(schdlText.Wkdy), len(schdlText.Dsch),
			len(schdlText.Dscw), len(schdlText.Sch), len(schdlText.Scw))
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestSchtbInput_JSONRoundTrip(t *testing.T) {
	orig := parseSchtb(NewEeTokens(schtbSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back SchtbInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	var a, c SCHDL
	buildSchtb(liftedSchedules(orig, nil), &a)
	buildSchtb(liftedSchedules(&back, nil), &c)
	if diff := cmp.Diff(&a, &c, schedCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で SCHDL が一致しない (-before +after):\n%s", diff)
	}
}

func TestSchnmInput_JSONRoundTrip(t *testing.T) {
	orig := parseSchnm(NewEeTokens(schnmSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back SchnmInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	daywk := schedTestDaywk()
	a := new(SCHDL)
	buildSchtb(liftedSchedules(schtbSampleInput(), nil), a)
	Schname(a)
	buildSchnm(liftedSchedules(nil, orig), daywk, a, stderrMsg())

	c := new(SCHDL)
	buildSchtb(liftedSchedules(schtbSampleInput(), nil), c)
	Schname(c)
	buildSchnm(liftedSchedules(nil, &back), daywk, c, stderrMsg())

	if diff := cmp.Diff(a, c, schedCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で SCHDL が一致しない (-before +after):\n%s", diff)
	}
}

func TestWeekAndDayweek_JSONRoundTrip(t *testing.T) {
	week := parseWeek("1/1=Sun ; \n", stderrMsg())
	tbl := parseDayweek("1/1=Mon\nholiday 1/1 1/15 ;\n")

	bw, err := json.Marshal(week)
	if err != nil {
		t.Fatalf("json.Marshal(WeekInput): %v", err)
	}
	var backWeek WeekInput
	if err := json.Unmarshal(bw, &backWeek); err != nil {
		t.Fatalf("json.Unmarshal(WeekInput): %v", err)
	}
	if diff := cmp.Diff(week, &backWeek); diff != "" {
		t.Errorf("WeekInput の JSON 往復 (-before +after):\n%s", diff)
	}

	bt, err := json.Marshal(tbl)
	if err != nil {
		t.Fatalf("json.Marshal(DayweekTable): %v", err)
	}
	var backTbl DayweekTable
	if err := json.Unmarshal(bt, &backTbl); err != nil {
		t.Fatalf("json.Unmarshal(DayweekTable): %v", err)
	}
	if diff := cmp.Diff(tbl, &backTbl, cmp.AllowUnexported(DayweekTable{})); diff != "" {
		t.Errorf("DayweekTable の JSON 往復 (-before +after):\n%s", diff)
	}

	a := make([]int, 366)
	buildDayweek(week, tbl, a, stderrMsg())
	c := make([]int, 366)
	buildDayweek(&backWeek, &backTbl, c, stderrMsg())
	if diff := cmp.Diff(a, c); diff != "" {
		t.Errorf("JSON 往復前後で曜日表が一致しない (-before +after):\n%s", diff)
	}
}
