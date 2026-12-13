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
	"strconv"
	"strings"
)

/* 曜日の設定  */

// weekStartRe は WEEK セクションの `<月>/<日>=<曜日名>` を取り出す。
// 非アンカーなのは、C版が `fscanf(fw, "%d/%d=%s", ...)` で week.ewk の
// **先頭トークン**を読むのに対し、Go版は行頭の空白やタブを気にせず
// 最初の該当箇所を拾うため。
var weekStartRe = regexp.MustCompile(`(\d+)/(\d+)=(\S+)`)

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
	matches := weekStartRe.FindStringSubmatch(week)
	if len(matches) != 4 {
		// C版は fscanf("%d/%d=%s") の読み損ねを検査せず未初期化の月日で落ちる
		inputErrorExit(ferr, "<Dayweek>", strings.TrimSpace(week), 1)
	}

	M, _ := strconv.Atoi(matches[1])
	D, _ := strconv.Atoi(matches[2])

	return &WeekInput{Month: M, Day: D, Weekday: matches[3]}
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
	if start == nil {
		if tbl == nil || tbl.Start == nil {
			// C版は dayweek.efl の1行目を無条件に信頼する。
			// 旧 Go 実装の `panic(err)` と同じ値で落とす。
			var err error
			if tbl != nil {
				err = tbl.startErr
			}
			panic(err)
		}
		start = tbl.Start
	}

	// 起算日の曜日番号
	id := 0
	for d := 0; d < 8; d++ {
		if start.Weekday == DAYweek[d] {
			id = d
		}
	}
	if id == 8 {
		// C版 eschdata.c と同じく到達しない(id は 0..7)。
		// 「曜日名が見つからない」を検出したいなら別の書き方が要る。
		Eprint(ferr, "<Dayweek>", start.Weekday)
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
	buildSchtb(liftedSchedules(parseSchtb(NewEeTokens(schtba)), nil), Schdl)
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
func parseSchtb(section *EeTokens) *SchtbInput {
	in := new(SchtbInput)
	var ssnLines, wkdLines, vlLines, swLines []int // 各定義の元の行

	// C版 eschdata.c の `char code`(関数スコープのローカル)に相当。
	// sscanf が切替コードの読み取りに失敗したときに直前の値が残るのを再現する。
	var code rune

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
			for k, tok := range fields {
				if !strings.ContainsRune(tok, '-') {
					// 季節名
					in.Seasons = append(in.Seasons, SeasonDef{Name: tok})
					ssnLines = append(ssnLines, lineOfField(lines, k))
					continue
				}
				// 開始日・終了日
				var p SeasonPeriod
				fmt.Sscanf(tok, "%d/%d-%d/%d", &p.StartMonth, &p.StartDay, &p.EndMonth, &p.EndDay)
				if n := len(in.Seasons); n > 0 {
					in.Seasons[n-1].Periods = append(in.Seasons[n-1].Periods, p)
				}
			}

		case "-wkd", "WKD":
			// 曜日設定
			fields := schtbEntryTokens(section)
			if len(fields) == 0 {
				continue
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
			for k, tok := range fields {
				if !strings.ContainsRune(tok, '(') {
					// 設定値名
					in.ValueSchedules = append(in.ValueSchedules, DayValueSchedule{Name: tok})
					vlLines = append(vlLines, lineOfField(lines, k))
					continue
				}
				// 開始時分, 設定値, 終了時分
				var p DayValuePeriod
				fmt.Sscanf(tok, "%d-(%f)-%d", &p.Start, &p.Value, &p.End)
				if n := len(in.ValueSchedules); n > 0 {
					in.ValueSchedules[n-1].Periods = append(in.ValueSchedules[n-1].Periods, p)
				}
			}

		case "-s", "SW":
			// 切替設定スケジュール定義
			fields := schtbEntryTokens(section)
			if len(fields) == 0 {
				continue
			}
			sw := DaySwitchSchedule{Name: fields[0]} // 切り替え設定名
			for _, tok := range fields[1:] {
				// 開始時分, 切替コード, 終了時分
				var p DaySwitchPeriod
				var c rune
				if n, _ := fmt.Sscanf(tok, "%d-(%c)-%d", &p.Start, &c, &p.End); n >= 2 {
					code = c
				}
				if code != 0 {
					p.Mode = string(code)
				}
				sw.Periods = append(sw.Periods, p)
			}
			in.SwitchSchedules = append(in.SwitchSchedules, sw)
			swLines = append(swLines, section.lastLine())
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
var schnmEntryRe = regexp.MustCompile(`^(\w+)(?::(\w*))?(?:-(\w+))?`)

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
			continue
		}

		def := AnnualScheduleDef{
			Kind: kind,
			Name: fields[0], // 設定値名 or 切替設定名
		}
		for _, tok := range fields[1:] {
			var e AnnualScheduleEntry
			if match := schnmEntryRe.FindStringSubmatch(tok); len(match) == 4 {
				e.Day = match[1]     // 参照する1日の設定名     ex) TrsetC
				e.Season = match[2]  // 季節設定名               ex) Summer
				e.Weekday = match[3] // 曜日設定名               ex) Weekday
			}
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
