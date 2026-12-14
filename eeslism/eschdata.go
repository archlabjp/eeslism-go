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

/*   schdata.c  */

package eeslism

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

/* 曜日の設定  */

// weekStartFullRe は WEEK の語 `<月>/<日>=<曜日名>` の全体に一致する。
// C版は `fscanf(fw, "%d/%d=%s", ...)` で week.ewk の先頭の語を読み、後ろの語は読み捨てる。
// Go版は WEEK の中身がこの1語だけであることを求める(parseWeek)。
var weekStartFullRe = regexp.MustCompile(`^(\d+)/(\d+)=(\S+)$`)

// dayweekHolidayRe は dayweek.efl の祝日トークン `<月>/<日>` を判定する。
// C版は `strchr(s,'/') != 0` という緩い判定だが、Go版は完全一致にすることで
// 1行目の `1/1=Mon` を祝日として拾わないようにしている
// (C版は `fscanf(fi,"%*s")` で1行目を読み飛ばすことで同じ結果を得る)。
var dayweekHolidayRe = regexp.MustCompile(`^(\d+)/(\d+)$`)

// Dayweek は年間の曜日表 `daywk[1..366]` を作る。
//
// 処理は次の3つに分割されている(doc/library_api_design.md 判断1)。
//
//	parseWeek    : WEEK セクションのテキスト → *WeekInput (DTO)
//	parseDayweek : dayweek.efl のテキスト     → *DayweekTable (カタログ DTO)
//	buildDayweek : DTO → daywk[]
//
// 引数 fi は曜日設定カタログ `dayweek.efl` の内容、week は WEEK セクションの内容、
// key は WEEK セクションが入力に存在したかどうか(0 なら存在しない)。
// key は「WEEK の DTO があるか(`in != nil`)」と1対1に対応する。
func Dayweek(fi string, week string, daywk []int, key int, ferr msgOut) {
	var in *WeekInput
	if key != 0 {
		in = parseWeek(week, ferr)
	}
	buildDayweek(in, parseDayweek(fi), daywk, ferr)
}

// parseWeek は WEEK セクションのテキストを解釈して DTO を返す。
//
// C版 eschdata.c の `fscanf(fw, "%d/%d=%s", &M, &D, s)` に相当する。
func parseWeek(week string, ferr msgOut) *WeekInput {
	// WEEK の中身は `<月>/<日>=<曜日名>` の1語だけ(`;` は除く)。
	var words []string
	for _, w := range strings.Fields(week) {
		if w != ";" {
			words = append(words, w)
		}
	}
	var matches []string
	if len(words) == 1 {
		matches = weekStartFullRe.FindStringSubmatch(words[0])
	}
	if len(matches) != 4 {
		// C版は fscanf("%d/%d=%s") の読み損ねを検査せず未初期化の月日で落ちる。
		// 後ろの余分な語は黙って読み捨てる。Go 版はどちらも入力エラー。
		inputErrorExit(ferr, "<Dayweek>", fmt.Sprintf("WEEK %s: WEEK は 月/日=曜日名 ; と書いてください(曜日名は Mon Tue Wed Thu Fri Sat Sun Hol)", strings.Join(words, " ")), 1)
	}

	M := atoiDigits(matches[1])
	D := atoiDigits(matches[2])
	if msg := checkMonthDay(M, D); msg != "" {
		inputErrorExit(ferr, "<Dayweek>", "WEEK "+msg, 1)
	}
	if weekdayIndex(matches[3]) < 0 {
		inputErrorExit(ferr, "<Dayweek>", fmt.Sprintf("WEEK %s: 曜日名は Mon Tue Wed Thu Fri Sat Sun Hol のいずれかです", words[0]), 1)
	}

	return &WeekInput{Month: M, Day: D, Weekday: matches[3]}
}

// weekdayIndex は曜日名(Mon..Sun, Hol)の番号(0..7。DAYweek の添字)を返す。曜日名でなければ -1。
// 起算日の曜日に `Hol` を書くと C版と同じくその日を祝日とし、翌日を Mon とする。
func weekdayIndex(name string) int {
	for d := 0; d < 8; d++ {
		if name == DAYweek[d] {
			return d
		}
	}
	return -1
}

// parseDayweek は曜日設定カタログ `dayweek.efl` の内容を解釈して DTO を返す。
//
// 1行目の `<月>/<日>=<曜日名>` が Start に、`;` までに現れる `<月>/<日>` 形式の
// トークンが Holidays に入る。`holiday` のような他のトークンは無視される。
func parseDayweek(fi string) *DayweekTable {
	tbl := new(DayweekTable)

	// 既定の曜日起算日(WEEK セクションが無いときに使う)
	var M, D int
	var s string
	if n, err := fmt.Sscanf(fi, "%d/%d=%s", &M, &D, &s); n == 3 && err == nil {
		tbl.Start = &WeekInput{Month: M, Day: D, Weekday: s}
	} else {
		tbl.startErr = err
	}

	// 祝日の読み取り
	tokens := NewEeTokens(fi)
	for {
		tok := tokens.GetToken()
		if tok == "" || tok == ";" {
			break
		}

		if matches := dayweekHolidayRe.FindStringSubmatch(tok); len(matches) == 3 {
			hM, _ := strconv.Atoi(matches[1])
			hD, _ := strconv.Atoi(matches[2])
			tbl.Holidays = append(tbl.Holidays, MonthDay{Month: hM, Day: hD})
		}
	}

	return tbl
}

// buildDayweek は WEEK の DTO と曜日設定カタログから年間の曜日表を作る。
//
// in が nil(= WEEK セクションが無い)のときはカタログの既定起算日を使う。
// 起算日から1日ずつ Mon(0)→…→Sun(6)→Mon(0) と巡回させ、
// 最後に祝日を 7(Hol)で上書きする。
func buildDayweek(in *WeekInput, tbl *DayweekTable, daywk []int, ferr msgOut) {
	start := in
	where := "WEEK"
	if start == nil {
		where = "dayweek.efl の1行目"
		if tbl == nil || tbl.Start == nil {
			// C版は dayweek.efl の1行目を無条件に信頼する(読めなければ未初期化の月日で
			// 落ちる)。Go 版は入力エラーとして打ち切る。
			inputErrorExit(ferr, "<Dayweek>", where+": 月/日=曜日名 と書いてください(曜日名は Mon Tue Wed Thu Fri Sat Sun Hol)", 1)
		}
		start = tbl.Start
	}

	// 起算日の曜日番号。C版は見つからない曜日名を黙って Mon(0)とする。
	// Go 版は入力エラー(WEEK は parseWeek でも調べる。ここは Building 経路とカタログの分)。
	id := weekdayIndex(start.Weekday)
	if id < 0 {
		inputErrorExit(ferr, "<Dayweek>", fmt.Sprintf("%s %d/%d=%s: 曜日名は Mon Tue Wed Thu Fri Sat Sun Hol のいずれかです", where, start.Month, start.Day, start.Weekday), 1)
	}
	if msg := checkMonthDay(start.Month, start.Day); msg != "" {
		inputErrorExit(ferr, "<Dayweek>", where+" "+msg, 1)
	}

	// 開始日と終了日
	ds := FNNday(start.Month, start.Day)
	de := ds + 365

	// 1日ごとのループ
	for dd := ds; dd < de; dd++ {
		d := dd
		if dd > 365 {
			d = dd - 365
		}
		daywk[d] = id // 曜日の記録
		id++

		if id > 6 {
			id = 0
		}
	}

	// 祝日の上書き
	if tbl != nil {
		for _, h := range tbl.Holidays {
			if msg := checkMonthDay(h.Month, h.Day); msg != "" {
				inputErrorExit(ferr, "<Dayweek>", "dayweek.efl の祝日 "+msg, 1)
			}
			daywk[FNNday(h.Month, h.Day)] = 7
		}
	}
}

/* ------------------------------------------------------------ */

/*  スケジュ－ル表の入力          */

// SCHTBデータセットの読み取り
// SCHTBデータセット=一日の設定値、切換スケジュールおよび季節、曜日の指定
// 入力文字列`schtba`を読み取って、 [eeslism.SCHDL]に書き込む
//
// 処理は次の2つに分割されている(doc/library_api_design.md 判断1)。
//
//	parseSchtb : SCHTB のトークン列 → *SchtbInput (DTO)
//	liftedSchedules: DTO → Building(Seasons・WeekdaySets・DaySchedules・DaySwitches)
//	buildSchtb : Building → SCHDL.Seasn / Wkdy / Dsch / Dscw
//
// `schtba` は入力ファイルそのものではなく、前処理 `Eespre` が行頭 `%s` の論理行だけを
// 集めた文字列(schtba.ewk 相当)である。詳細は dto_sched.go の冒頭コメントを参照。
func Schtable(schtba string, Schdl *SCHDL) {
	buildSchtb(liftedSchedules(parseSchtb(NewEeTokens(schtba), msgOut{}), nil), Schdl)
}

// SCHTB の要素の書式(C版 eschdata.c の sscanf の書式を、後ろの余分な文字を許さない形にしたもの)。
var (
	schtbSeasonRe = regexp.MustCompile(`^(\d+)/(\d+)-(\d+)/(\d+)$`) // `-ssn` の期間  月/日-月/日
	schtbValueRe  = regexp.MustCompile(`^(\d+)-\((.+)\)-(\d+)$`)    // `-v` の時間帯  開始時分-(設定値)-終了時分
	schtbSwitchRe = regexp.MustCompile(`^(\d+)-\((.)\)-(\d+)$`)     // `-s` の時間帯  開始時分-(切替コード1文字)-終了時分
)

// schtbTime は SCHTB の時分 hhmm(0〜2400、分は 0〜59)を読む。誤りなら ok=false。
func schtbTime(s string) (int, bool) {
	t := atoiDigits(s)
	if t < 0 || t > 2400 || t%100 >= 60 {
		return 0, false
	}
	return t, true
}

// schtbErr は SCHTB の入力エラーで打ち切る。
func schtbErr(ferr msgOut, block, name, tok, msg string) {
	inputErrorExit(ferr, "<Schtable>", fmt.Sprintf("%s %s %s: %s", block, name, tok, msg), 1)
}

// schtbEntryTokens は `;`(または行頭 `*`)までのトークンを返す。
// **終端記号そのものは含めない**。
//
// C版 eschdata.c の内側ループは `while (fscanf(fi,"%s", s), s[0] != ';')` で
// `;` を読んだ時点で抜けるため、`;` はデータ要素にならない。
// 旧 Go 実装は `GetLogicalLine()` の戻り値(`;` を含む)をそのまま数えており、
// `-v` / `-s` / `-wkd` で時間帯が1つ余分に作られていた(下記 buildSchtb の注記参照)。
func schtbEntryTokens(section *EeTokens) []string {
	fields := section.GetLogicalLine()
	for len(fields) > 0 {
		if last := fields[len(fields)-1]; last == ";" || last == "*" {
			fields = fields[:len(fields)-1]
			continue
		}
		break
	}
	return fields
}

// lineOfField は schtbEntryTokens が返した k 番目のトークンの元の行(lines は
// lastLineTokens。不明なら 0)。
func lineOfField(lines []int, k int) int {
	if k < len(lines) {
		return lines[k]
	}
	return 0
}

// parseSchtb は SCHTB のトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、名前解決(季節名→添字など)・通日への変換・
// 切替モード種別数(Nmod)の集計は一切行わない(buildSchtb の担当)。
//
// ブロック内の要素分類は C版と同じく「特定文字の有無」で行う。
//
//	-ssn : `-` を含まない → 季節名(新しい定義の開始) / 含む → 期間
//	-v   : `(` を含まない → 設定値名(新しい定義の開始) / 含む → 時間帯
//	-wkd : 先頭トークンが曜日設定名、以降が曜日名
//	-s   : 先頭トークンが切替設定名、以降が時間帯
//
// `-ssn` / `-v` は1ブロックに複数の定義を書ける(C版どおり)。定義より先に
// 期間・時間帯が現れた場合、C版は直前の定義(前のブロックのものを含む)に追記するので
// それに合わせている。
func parseSchtb(section *EeTokens, ferr msgOut) *SchtbInput {
	in := new(SchtbInput)
	var ssnLines, wkdLines, vlLines, swLines []int // 各定義の元の行

	for section.IsEnd() == false {
		s := section.GetToken()
		if s == "*" {
			break
		}
		if s == "\n" || s == ";" {
			continue
		}

		switch s {
		case "-ssn", "SSN":
			// 季節設定
			fields := schtbEntryTokens(section)
			lines := section.lastLineTokens() // fields の各トークンの元の行(fields は論理行の先頭部分)
			if len(fields) == 0 {
				schtbErr(ferr, s, "", ";", "季節名がありません")
			}
			for k, tok := range fields {
				if !strings.ContainsRune(tok, '-') {
					// 季節名
					in.Seasons = append(in.Seasons, SeasonDef{Name: tok})
					ssnLines = append(ssnLines, lineOfField(lines, k))
					continue
				}
				// 開始日・終了日
				n := len(in.Seasons)
				if n == 0 {
					// C版は定義の無い期間を範囲外の要素に書き込む。Go 版は入力エラー。
					schtbErr(ferr, s, "", tok, "期間の前に季節名を書いてください")
				}
				name := in.Seasons[n-1].Name
				m := schtbSeasonRe.FindStringSubmatch(tok)
				if m == nil {
					// C版 sscanf は読み損ねを検査しない。Go 版は入力エラー。
					schtbErr(ferr, s, name, tok, "季節の期間は 月/日-月/日 と書いてください")
				}
				p := SeasonPeriod{StartMonth: atoiDigits(m[1]), StartDay: atoiDigits(m[2]), EndMonth: atoiDigits(m[3]), EndDay: atoiDigits(m[4])}
				if msg := checkMonthDay(p.StartMonth, p.StartDay); msg != "" {
					schtbErr(ferr, s, name, tok, msg)
				}
				if msg := checkMonthDay(p.EndMonth, p.EndDay); msg != "" {
					schtbErr(ferr, s, name, tok, msg)
				}
				in.Seasons[n-1].Periods = append(in.Seasons[n-1].Periods, p)
			}

		case "-wkd", "WKD":
			// 曜日設定
			fields := schtbEntryTokens(section)
			if len(fields) == 0 {
				// C版は `;` を曜日設定名として読み、次の行を曜日名として読み進める。Go 版は入力エラー。
				schtbErr(ferr, s, "", ";", "曜日設定名がありません")
			}
			for _, d := range fields[1:] {
				// C版は曜日名でない語を黙って無視する。Go 版は入力エラー。
				if !slices.Contains(DAYweek[:], d) {
					schtbErr(ferr, s, fields[0], d, "曜日名は Mon Tue Wed Thu Fri Sat Sun Hol のいずれかです")
				}
			}
			wkdLines = append(wkdLines, section.lastLine())
			in.Weekdays = append(in.Weekdays, WeekdayDef{
				Name: fields[0], // 曜日名
				Days: append([]string(nil), fields[1:]...),
			})

		case "-v", "VL":
			// 設定値スケジュール定義
			fields := schtbEntryTokens(section)
			lines := section.lastLineTokens()
			if len(fields) == 0 {
				schtbErr(ferr, s, "", ";", "設定値名がありません")
			}
			for k, tok := range fields {
				if !strings.ContainsRune(tok, '(') {
					// 設定値名
					in.ValueSchedules = append(in.ValueSchedules, DayValueSchedule{Name: tok})
					vlLines = append(vlLines, lineOfField(lines, k))
					continue
				}
				// 開始時分, 設定値, 終了時分
				n := len(in.ValueSchedules)
				if n == 0 {
					// C版は定義の無い時間帯を範囲外の要素に書き込む。Go 版は入力エラー。
					schtbErr(ferr, s, "", tok, "時間帯の前に設定値名を書いてください")
				}
				name := in.ValueSchedules[n-1].Name
				m := schtbValueRe.FindStringSubmatch(tok)
				var p DayValuePeriod
				var err error
				if m != nil {
					p.Value, err = strconv.ParseFloat(m[2], 64)
				}
				if m == nil || err != nil {
					// C版 sscanf は読み損ねを検査しない(`000-(21,5)-2400` は終了時分が読めない)。
					schtbErr(ferr, s, name, tok, "時間帯は 開始時分-(設定値)-終了時分 と書いてください(例: 800-(26.0)-1800)")
				}
				var ok1, ok2 bool
				p.Start, ok1 = schtbTime(m[1])
				p.End, ok2 = schtbTime(m[3])
				if !ok1 || !ok2 {
					schtbErr(ferr, s, name, tok, "時分は 0〜2400 の hhmm で書いてください(分は 0〜59)")
				}
				in.ValueSchedules[n-1].Periods = append(in.ValueSchedules[n-1].Periods, p)
			}

		case "-s", "SW":
			// 切替設定スケジュール定義
			fields := schtbEntryTokens(section)
			if len(fields) == 0 {
				// C版は `;` を切替設定名として読む。Go 版は入力エラー。
				schtbErr(ferr, s, "", ";", "切替設定名がありません")
			}
			sw := DaySwitchSchedule{Name: fields[0]} // 切り替え設定名
			for _, tok := range fields[1:] {
				// 開始時分, 切替コード, 終了時分
				m := schtbSwitchRe.FindStringSubmatch(tok)
				if m == nil {
					// C版 sscanf は読み損ねを検査せず、読めなかった切替コード・時分に直前の値を使う。
					// Go 版は入力エラー。
					schtbErr(ferr, s, sw.Name, tok, "時間帯は 開始時分-(切替コード1文字)-終了時分 と書いてください(例: 800-(H)-1800)")
				}
				var p DaySwitchPeriod
				var ok1, ok2 bool
				p.Start, ok1 = schtbTime(m[1])
				p.End, ok2 = schtbTime(m[3])
				if !ok1 || !ok2 {
					schtbErr(ferr, s, sw.Name, tok, "時分は 0〜2400 の hhmm で書いてください(分は 0〜59)")
				}
				p.Mode = m[2]
				sw.Periods = append(sw.Periods, p)
			}
			in.SwitchSchedules = append(in.SwitchSchedules, sw)
			swLines = append(swLines, section.lastLine())

		default:
			// C版は不明なブロック種別の語を黙って読み飛ばす(続く語も1語ずつ同じ扱いになる)。
			// Go 版は入力エラー。
			inputErrorExit(ferr, "<Schtable>", fmt.Sprintf("%s: SCHTB の定義は -ssn / -wkd / -v / -s のいずれかで始めてください", s), 1)
		}
	}

	markLines(section, in.Seasons, ssnLines)
	markLines(section, in.Weekdays, wkdLines)
	markLines(section, in.ValueSchedules, vlLines)
	markLines(section, in.SwitchSchedules, swLines)
	return in
}

// buildSchtb は Building の季節・曜日・1日のスケジュール(Seasons・WeekdaySets・DaySchedules・
// DaySwitches)から内部モデル(SCHDL.Seasn / Wkdy / Dsch / Dscw)を構築する。
// テキスト経路(Schtable・buildModel。SCHTB の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。
//
// テキスト経路(Schtable)とプログラマティック経路が共有する唯一の構築処理。
// ここで行うこと:
//   - 月日 → 通日の変換(FNNday)
//   - 曜日名 → WKDY.wday[8] のフラグ化
//   - 切替コード文字列 → ControlSWType、および dcode の集計
//
// **Val / Isw には触らない**(dto_sched.go の不変条件を参照)。
//
// C版との差異(いずれも実データ非到達・出力非依存):
//
//   - 旧 Go 実装は `-v` / `-s` / `-wkd` の要素数を `GetLogicalLine()` の長さから
//     数えており、終端の `;` が1要素として混ざっていた。その結果
//     `DSCH.N` / `DSCW.N` が C版より1大きく、末尾に `stime=etime=0` の
//     ダミー時間帯ができていた。実行時 `schval` / `scwmode` は
//     `stime <= ttmm && ttmm <= etime` で判定するため ttmm==0 でしか該当せず、
//     ttmm は 30 以上(`Simc.Sttmm` 既定 = 計算時間間隔[分])しか取らないので
//     出力には影響していなかった。C版に合わせて解消した。
//   - 旧 Go 実装は `DSCW.Nmod` / `DSCW.dcode` を時間帯ループの**外**で1回しか
//     更新しておらず、常に Nmod=1(dcode[0]=最後のコード)になっていた。
//     C版どおり「重複を除いた出現順」に直した(Nmod は len(dcode) に統合)。ただし dcode は
//     **C版・Go版のどちらでも一度も読まれないデッドフィールド**である。
func buildSchtb(b *Building, Schdl *SCHDL) {
	// 季節設定
	for _, s := range b.Seasons.items {
		n := len(s.Periods)
		Sn := SEASN{
			name: s.Name, // 季節名
			N:    n,
			sday: make([]int, n),
			eday: make([]int, n),
		}
		for i, p := range s.Periods {
			Sn.sday[i] = FNNday(p.StartMonth, p.StartDay)
			Sn.eday[i] = FNNday(p.EndMonth, p.EndDay)
		}
		Schdl.Seasn = append(Schdl.Seasn, Sn)
	}

	// 曜日設定
	for _, w := range b.WeekdaySets.items {
		Wk := WKDY{
			name: w.Name, // 曜日名
		}
		// 対応する曜日のフラグを埋める
		for _, d := range w.Days {
			for j := 0; j < 8; j++ {
				if d == DAYweek[j] {
					Wk.wday[j] = true
					break
				}
			}
		}
		Schdl.Wkdy = append(Schdl.Wkdy, Wk)
	}

	// 設定値スケジュール定義
	for _, v := range b.DaySchedules.items {
		n := len(v.Periods)
		Dh := DSCH{
			name:  v.Name, // 設定値名
			N:     n,
			stime: make([]int, n),
			etime: make([]int, n),
			val:   make([]float64, n),
		}
		for i, p := range v.Periods {
			Dh.stime[i] = p.Start
			Dh.etime[i] = p.End
			Dh.val[i] = p.Value
		}
		Schdl.Dsch = append(Schdl.Dsch, Dh)
	}

	// 切替設定スケジュール定義
	for _, w := range b.DaySwitches.items {
		n := len(w.Periods)
		Dw := DSCW{
			name:  w.Name, // 切り替え設定名
			N:     n,
			stime: make([]int, n),
			etime: make([]int, n),
			mode:  make([]ControlSWType, n),
		}
		for i, p := range w.Periods {
			Dw.stime[i] = p.Start
			Dw.etime[i] = p.End

			var code ControlSWType
			for _, r := range p.Mode {
				code = ControlSWType(r)
				break
			}
			Dw.mode[i] = code

			// モード数を調べる(重複を除いた出現順)
			var j int
			for j = 0; j < len(Dw.dcode); j++ {
				if Dw.dcode[j] == code {
					break
				}
			}
			if j == len(Dw.dcode) {
				Dw.dcode = append(Dw.dcode, code)
			}
		}
		Schdl.Dscw = append(Schdl.Dscw, Dw)
	}
}

/* ------------------------------------------------------------ */

/*  季節、曜日によるスケジュ－ル表の組み合わせ    */

// schnmEntryRe は SCHNM のエントリ `<1日スケジュール名>[:<季節名>][-<曜日設定名>]` を分解する。
//
//	TrsetC                  → dname=TrsetC
//	TrsetH:Winter           → dname=TrsetH  sname=Winter
//	ACSWLDwd:Summer-Weekday → dname=ACSWLDwd sname=Summer wname=Weekday
//	ACSWLDwd:-Weekday       → dname=ACSWLDwd sname=""     wname=Weekday
//
// 名前は `:` と `-` を含まない語。エントリ全体に一致しなければ入力エラー(旧版は英数字と `_` の
// 名前を先頭だけ一致させて後ろを読み捨て、一致しなければ空のエントリにしていた)。
// `:` の後には季節名か `-曜日設定名` の少なくとも一方が要る。
var schnmEntryRe = regexp.MustCompile(`^([^:\-]+)(?::([^:\-]*))?(?:-([^:\-]+))?$`)

// SCHNMデータセットの読み取り
// SCHNMデータセット = 季節、曜日によるスケジュ－ル表の組み合わせ
// 入力文字列`schnma`を読み取って、[eeslism.SCHDL]に書き込む
//
// 処理は次の2つに分割されている(doc/library_api_design.md 判断1)。
//
//	parseSchnm : SCHNM のトークン列 → *SchnmInput (DTO)
//	liftedSchedules: DTO → Building(Schedules・SwitchSchedules)
//	buildSchnm : Building → SCHDL.Sch / Scw(および Val / Isw の確保)
//
// `schnma` は入力ファイルそのものではなく、前処理 `Eespre` が行頭 `%sn` の論理行だけを
// 集めた文字列(schnma.ewk 相当)である。
//
// buildSchnm は SCHTB(`Schdl.Seasn` / `Wkdy` / `Dsch` / `Dscw`)と
// 曜日表(`daywk`)を名前解決・展開に使うため、**Schtable / Dayweek の後**でしか呼べない。
// 引数 dsn はセクション名リテラルなので build には渡さない(規範)。
func Schdata(schnma string, dsn string, daywk []int, Schdl *SCHDL, ferr msgOut) {
	buildSchnm(liftedSchedules(nil, parseSchnm(NewEeTokens(schnma), ferr)), daywk, Schdl, ferr)
}

// parseSchnm は SCHNM のトークン列を解釈して DTO を返す。
//
// 季節名・曜日設定名・1日スケジュール名はすべて**名前のまま**保持し、
// 添字への解決は buildSchnm が行う(規範「セクション間参照は名前で持つ」)。
func parseSchnm(section *EeTokens, ferr msgOut) *SchnmInput {
	in := new(SchnmInput)
	var lines []int // in.Schedules の元の行

	for section.IsEnd() == false {
		s := section.GetToken()
		if s == "*" {
			break
		}
		if s == "\n" || s == ";" {
			continue
		}

		// 定義の種類
		var kind SchnmKind
		switch s {
		case "-v", "VL":
			// 設定値名
			kind = SchnmValue
		case "-s", "SW":
			// 切換設定名
			kind = SchnmSwitch
		default:
			// C版 eschdata.c は `-v`/`VL` 以外を全て切替として扱うが、
			// 旧 Go 実装と同じく打ち切る(誤記を黙って通さない)。入力エラー(終了コード 1)。
			inputErrorExit(ferr, "<Schdata>", s, 1)
		}

		fields := schtbEntryTokens(section)
		if len(fields) == 0 {
			// C版は `;` を名前として読み進める。Go 版は入力エラー。
			inputErrorExit(ferr, "<Schdata>", fmt.Sprintf("%s ;: 設定値名・切替設定名がありません", s), 1)
		}

		def := AnnualScheduleDef{
			Kind: kind,
			Name: fields[0], // 設定値名 or 切替設定名
		}
		for _, tok := range fields[1:] {
			var e AnnualScheduleEntry
			match := schnmEntryRe.FindStringSubmatch(tok)
			if len(match) != 4 || strings.HasSuffix(tok, ":") {
				// C版は書式に合わないエントリを sscanf で読めた所まで(前のエントリの値が残ることもある)
				// 使って続行する。Go 版は入力エラー。
				inputErrorExit(ferr, "<Schdata>", fmt.Sprintf("%s %s %s: 1日のスケジュール名[:季節名][-曜日設定名] と書いてください(例: TrsetC:Summer-Weekday、TrsetH:Winter、ACSW:-Weekend)", s, def.Name, tok), 1)
			}
			e.Day = match[1]     // 参照する1日の設定名     ex) TrsetC
			e.Season = match[2]  // 季節設定名               ex) Summer
			e.Weekday = match[3] // 曜日設定名               ex) Weekday
			def.Entries = append(def.Entries, e)
		}

		in.Schedules = append(in.Schedules, def)
		lines = append(lines, section.lastLine())
	}

	markLines(section, in.Schedules, lines)
	return in
}

// buildSchnm は Building の年間スケジュール(Schedules・SwitchSchedules)から内部モデル
// (SCHDL.Sch / Scw)を構築する。
//
// テキスト経路(Schdata・buildModel。SCHNM の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。参照(季節・曜日・1日のスケジュール)は名前に戻して
// C版と同じ規則で引く。設定値と切替はテキストでは1つの並びなので、lift した Building はその順に
// 構築する(annualScheduleDefs。名前が見つからない入力エラーの順を C版と同じにするため)。
// ここで行うこと:
//   - 季節名 → Schdl.Seasn の添字、曜日設定名 → Schdl.Wkdy の要素、
//     1日スケジュール名 → Schdl.Dsch / Dscw の添字 の名前解決
//   - 季節の期間(年末跨ぎを含む)と曜日設定による365日分の展開
//   - **Val / Isw の確定サイズでの確保**(dto_sched.go の不変条件を参照)
func buildSchnm(b *Building, daywk []int, Schdl *SCHDL, ferr msgOut) {
	const dmax = 366

	// 名前が見つからないとき C版(idssn/idwkd/iddsc/iddsw)は
	// printf("%s\n", err)(err = "xxxxx schnm xxxxx : <名前>")で警告して範囲外の添字を返し、
	// 続行して落ちる・ハングする。Go 版は同じ文言を出して打ち切る(終了コード 1)。
	notFound := func(name string) {
		fmt.Fprintf(ferr.stdout(), "%s%s\n", fmt.Sprintf(ERRFMT, "schnm"), name)
		Preexit(ferr.stdout())
		eeslismExit(1)
	}

	Seasn := Schdl.Seasn
	Wkdy := Schdl.Wkdy
	Dsch := Schdl.Dsch
	Dscw := Schdl.Dscw

	for _, def := range b.annualScheduleDefs() {
		// 年間スケジュールの初期化
		S := newSCH(def.Name, -1)

		for _, entry := range def.Entries {
			is := -1
			var wkday *WKDY = nil
			sc := -1
			sw := -1

			if entry.Season != "" {
				// 季節設定の検索
				i, err := idssn(entry.Season, Seasn)
				if err != nil {
					notFound(entry.Season)
				}
				is = i
			}
			if entry.Weekday != "" {
				// 曜日設定の検索
				iw, err := idwkd(entry.Weekday, Wkdy)
				if err != nil {
					notFound(entry.Weekday)
				}
				wkday = &Wkdy[iw]
			}
			if entry.Day != "" {
				switch def.Kind {
				case SchnmValue:
					// 一日の設定値スケジュ－ルの検索
					i, err := iddsc(entry.Day, Dsch)
					if err != nil {
						notFound(entry.Day)
					}
					sc = i
				case SchnmSwitch:
					// 一日の切り替えスケジュ－ルの検索
					i, err := iddsw(entry.Day, Dscw)
					if err != nil {
						notFound(entry.Day)
					}
					sw = i
				default:
					panic(def.Kind)
				}
			}

			// ループ回数
			var N int
			if is >= 0 {
				// ** 季節設定がある場合 **
				N = Seasn[is].N
			} else {
				// ** 季節設定がない場合 **
				N = 1
			}

			// 年間スケジュールの作成ループ
			for k := 0; k < N; k++ {
				var ds, de int
				if is >= 0 {
					// ** 季節設定がある場合 **
					// ex) `TrsetC:Winter`
					// ex) `ACSWLDwd:Winter-Weekday`
					Sn := Seasn[is]
					ds = Sn.sday[k] //開始日
					de = Sn.eday[k] //終了日

					if ds > de {
						de += 365 // 年末跨ぎ
					}
				} else {
					// ** 季節設定がない場合場合 **
					// ex) `TrsetC`
					// ex) `ACSWLDwd:-Weekday`
					ds = 1    // 開始日 NOTE: 配列インデックス1-366を想定 (Fortran譲りか)
					de = dmax // 終了日
				}

				for day := ds; day <= de; day++ {
					d := day
					if day > 365 {
						d = day - 365 // NOTE: d=1に戻る条件になっている
					}

					// 曜日指定が無い or 指定曜日であることを確認
					if wkday == nil || wkday.wday[daywk[d]] {
						switch def.Kind {
						case SchnmValue:
							S.day[d] = sc
						case SchnmSwitch:
							S.day[d] = sw
						default:
							panic(def.Kind)
						}
					}
				}
			}
		}

		// 年間スケジュールに追加
		switch def.Kind {
		case SchnmValue:
			Schdl.Sch = append(Schdl.Sch, S)
		case SchnmSwitch:
			Schdl.Scw = append(Schdl.Scw, S)
		default:
			panic(def.Kind)
		}
	}

	// Val, Isw の領域確保(ここが**最後の**確保。以後 Sch/Scw に append してはならない)
	Schdl.allocValIsw()
}

/* ------------------------------------------------------------ */

// newSCH は名前 name の年間スケジュールを作り、全通日(インデックス0を含む
// 366 要素)の添字を d で埋める。
func newSCH(name string, d int) SCH {
	S := SCH{
		name: name,
		day:  make([]int, 366),
	}
	for i := range S.day {
		S.day[i] = d
	}
	return S
}

/*  季節、曜日によるスケジュ－ル表の組み合わせ名へのスケジュ－ル名の追加  */

// Schname は SCHTB で定義された1日スケジュール(Dsch / Dscw)を、
// 同名の「年間一定スケジュール」として Sch / Scw の**先頭に**追加する。
//
// トークンを一切読まないので DTO は要らない(doc/library_api_design.md
// 「手を付けなくてよいもの(既にトークン非依存)」と同じ扱い)。
// C版 Schname が schnma.ewk を開くのは配列サイズを数えるためだけで、
// 内容は読んでいない。
//
// **呼び出し順序が意味を持つ**: Sch / Scw の添字は
// 「Dsch 由来 → Dscw 由来 → SCHNM 由来」の順に決まるので、
// Schtable の後・Schdata の前に1回だけ呼ぶこと(C版 eeinput_s.c と同じ)。
func Schname(schdl *SCHDL) {
	// 年間一定のスケジュールを追加
	for i, sc := range schdl.Dsch {
		sch := newSCH(sc.name, i)

		schdl.Sch = append(schdl.Sch, sch)
	}

	// 年間一定のスケジュールを追加
	for j, sw := range schdl.Dscw {
		scw := newSCH(sw.name, j)

		schdl.Scw = append(schdl.Scw, scw)
	}

	// Val, Isw の領域確保
	// (この時点のサイズは暫定。Schdata が SCHNM 由来のスケジュールを追加した後に
	//  確定サイズで確保し直される。C版 eeinput_s.c は Schdata の後で1回だけ
	//  確保しており、この暫定確保は無害な冗長処理)
	schdl.allocValIsw()
}
