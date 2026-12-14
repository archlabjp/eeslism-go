/*
dto_sched.go (SCHTB / SCHNM / WEEK セクションの DTO)

スケジュール系3セクションの入力を、テキスト形式に依存しない Go の値として表現します。

	WEEK  1/1=Sun ;

	SCHTB
	    %s  -ssn  Summer  6/1-9/30 ;
	    %s  -wkd  Weekday  Mon Tue Wed Thu Fri ;
	    %s  -v    TrsetH   0-(20)-2400 ;
	    %s  -s    ACSW     0-(H)-1200  1230-(C)-2400 ;
	*

	SCHNM
	    %sn -v  Trset   TrsetH:Winter  TrsetC:Summer ;
	    %sn -s  ACSWLD  ACSWLDwd:-Weekday  ACSWLDwe:-Weekend ;
	*

対応する内部モデルは SEASN / WKDY / DSCH / DSCW / SCH / SCHDL (sched.go) と、
曜日テーブル `SIMCONTL.Daywk`。変換は eschdata.go の build 群が行います。

# 入口の形が他セクションと異なる理由

他セクションは `Eeinput` のセクションループ内で `GetSection()` から読まれますが、
スケジュール系は**ループの外**(eeinput_s.go)で読まれます。前処理 `Eespre` が

  - 行頭 `%s`  の論理行 → `schtba`(schtba.ewk 相当)
  - 行頭 `%sn` の論理行 → `schnma`(schnma.ewk 相当)
  - `WEEK` の論理行     → `week`(week.ewk 相当)

の3本の文字列に**先に切り出してしまう**ため、`bdata` 側に残る `SCHTB` / `SCHNM`
セクションは中身が空だからです(C版 eeinput_s.c も `schtba.ewk` / `schnma.ewk` を
別ファイルとして開き直しており、bdata.ewk 内の `SCHTB` / `SCHNM` 分岐は空読みになる)。

したがって `parseXxx` の引数は「セクションのトークン列」であることに変わりはなく、
分割の形は他セクションと同じ `Xxxdata(...) = buildXxx(parseXxx(...), ...)` にできます。
違うのは**トークン列の出どころ**(`GetSection()` ではなく `Eespre` の戻り値)だけです。
`Dayweek` だけは入力(WEEK)とカタログ(dayweek.efl)の2入力なので、
WALL のカタログと同じ「内容を parse して DTO の値で渡す」形にしています
(固定名1ファイルなので `fs.FS` 注入は不要 / doc/library_api_design.md の EQPCAT 判定基準)。

# 【最重要】SCHDL.Val / SCHDL.Isw のアドレス安定性

`SCHDL` は**スケジュール値の実体を唯一所有する**構造体です。
`Val[]` / `Isw[]` の**要素アドレス**が `&Schdl.Val[k]` として全モデルに配られ
(EXSF.Alo、ROOM.MCAP/CM/fsolm、RMSRF.fsol、換気 Vesc/Visc、CONTL の監視対象など)、
毎ステップ `Eeschdlr` が `Val[j] = ...` と書き換えると全参照先に自動反映されます。

**この設計はスライスが再確保されると即座に壊れます。** そのため次の不変条件を置きます。

	不変条件: Schdl.Val / Schdl.Isw は Schdl.Sch / Schdl.Scw が確定した後に
	          確定サイズで1回だけ確保され、以後 append されない。
	          Schdl.Sch / Schdl.Scw もこれ以降 append されない。

構築順序(eeinput_s.go)と、その各段での確保は次のとおりです。

	Schtable(schtba, Schdl)          … Seasn/Wkdy/Dsch/Dscw を append。Val/Isw は触らない
	Schname(Schdl)                   … Dsch/Dscw 由来の年間一定 SCH を Sch/Scw へ append
	                                   → allocValIsw()(この時点のサイズ。まだ配らない)
	Schdata(schnma, ..., Schdl)      … SCHNM 由来の SCH を Sch/Scw へ append
	                                   → allocValIsw()(**確定サイズ**。以後 append 無し)
	--- ここから先が buildExsrf / buildRoom / buildContl / buildPath など ---
	                                   schdlValPtr() 等が &Schdl.Val[k] を配る

C版 eeinput_s.c は `Schdl->val` / `Schdl->isw` を **Schdata の直後に1回だけ** dcalloc/scalloc
しており、Go版が `Schname` でも確保しているのは冗長なだけで意味は同じです
(`Schname` と `Schdata` の間で Val/Isw を読む者はいない)。
`allocValIsw` に切り出したのは、この「最後の確保が確定サイズである」ことを
1箇所で読めるようにするためです。

不変条件の検証は dto_sched_test.go の

	TestSchdl_ValIswAllocatedAtFinalSize      … len==cap==len(Sch)/len(Scw)
	TestSchdl_ValPointerStableAcrossEeschdlr  … 配ったポインタが毎ステップ反映される
	TestSchdl_NoAppendToSchOutsideEschdata    … パッケージ全体の静的検査

で行っています。3つ目は「将来 build に append を足したら落ちる」ための番犬です。

# C版 static との対応

C版 `Schtable` は `static int is=-1, js, iw=-1, j, sc=-1, jsc, sw=-1, jsw, Nmod=0; static int ic=0;`
を持ちますが、Go版は append への再構造化で全て不要になっています。

	ic                 … malloc を1回だけ行うガード。Go は append なので不要
	is / iw / sc / sw  … 各配列の末尾位置 → len(スライス)と等価
	js / jsc / jsw     … 定義ごとの期間数。名前トークンで -1 に戻される
	                     → 定義ごとの Periods スライス長と等価
	j                  … -wkd の「名前かどうか」判定(9)と Nmod 探索のスクラッチ。
	                     どちらも各分岐の先頭で初期化されるので呼び出しをまたがない
	Nmod               … `-s` 分岐の先頭で 0 に戻される。呼び出しをまたがない

`Schtable` が2回呼ばれうる(schtba.ewk と bdata.ewk 内の SCHTB)ため static に意味が
ありますが、その場合 C版は「1回目の SchCount で決めた配列サイズに追記し続ける」ため
2回目のデータ量次第でバッファ溢れを起こします。Go版の append は同じ追記を安全に行います。
`Schdata` の `static int ic` は宣言だけで**一度も使われていません**(デッドコード)。
`Schname` の `static int ind, sco, swo` は「前回までに昇格済みの Dsch/Dscw」を覚えるための
カーソルですが、Go版は `Schname` を1回しか呼ばないため同値です。

# C版キー解析との突合

`Schtable` / `Schdata` のキー判定は C版も**全て `strcmp`(完全一致)**であり、
WALL(`apmax`)・PCM(`nWeight`)で問題になった `strncmp` 前方一致は1件もありません。

	Schtable: "-ssn" "SSN" / "-wkd" "WKD" / "-v" "VL" / "-s" "SW"  … 全て strcmp
	Schdata : "-v" "VL"                                            … strcmp

ただし**ブロック内の要素分類**は前方一致ではなく「特定文字の有無」で行われます。

	-ssn : strchr(s,'-')==0 なら季節名、そうでなければ期間 `M/D-M/D`
	-wkd : 最初のトークンが曜日設定名、以降が曜日名(j==9 の判定)
	-v   : strchr(s,'(')==0 なら設定値名、そうでなければ時間帯 `hhmm-(値)-hhmm`
	-s   : 最初のトークンが切替設定名(ブロック外で読む)、以降が時間帯

`parseSchtb` はこの分類規則をそのまま写しています(1ブロックに複数の季節/設定値を
書けるのも C版どおり)。ただし C版は複数書いた場合に `Sn->N = js+1` /
`Dh->N = ++jsc` をループ**外**で1回しか実行しないため、最後の定義以外の N が 0 のまま
残ります。DTO は定義ごとに期間リストを持つので `build` が各定義に正しい N を入れます
(C版の明白な取りこぼしで、実データ・書式仕様のどちらにも1ブロック複数定義の例は無い)。

`Schdata` は C版が「`-v`/`VL` 以外は全て切替スケジュール」と解釈するのに対し、
Go版は `-s`/`SW` 以外を panic にします(旧 Go 実装のまま維持)。
WALL の `apmaxXXX=` と同じく「C版は黙って誤解釈、Go版は落とす」で Go 版の方が安全なため
追随しません。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// ---------------------------------------------------------------------------
// WEEK / dayweek.efl
// ---------------------------------------------------------------------------

// WeekInput は WEEK セクション `WEEK <月>/<日>=<曜日名> ;` を表す DTO。
//
// 計算開始日ではなく「曜日の起算日」を与える。指定日から1日ずつ
// Mon→Tue→…→Sun→Mon と巡回させて年間の曜日表 `SIMCONTL.Daywk` を作る。
//
// WEEK を省略した場合は dayweek.efl の1行目(DayweekTable.Start)が使われる
// (C版 eschdata.c の `key` 引数に対応)。
type WeekInput struct {
	// Month / Day は曜日の起算日(`1/1=Sun` の `1/1`)。
	Month int `json:"month"`
	Day   int `json:"day"`

	// Weekday は起算日の曜日名。`DAYweek`(Mon Tue Wed Thu Fri Sat Sun Hol)の
	// いずれか。一致しなければ 0(=Mon)として扱われる(C版と同じ)。
	Weekday string `json:"weekday"`
}

// 祝日リストは「通日に直す前の月日」を [MonthDay](dto_gdat.go で定義。GDAT と共有)で
// 持つ(「単位はテキストのまま」の規範。通日への変換は build の FNNday が行う)。

// DayweekTable は曜日設定カタログ `dayweek.efl` の内容を表す DTO。
//
//	1/1=Mon
//	holiday  1/1  1/15
//	         2/11
//	         ...
//	         ;
//
// 固定名1ファイルなので WALL のカタログ(`wbmlist.efl`)と同じく
// 「parse して値で渡す」形にしている(`fs.FS` 注入は不要)。
type DayweekTable struct {
	// Start は既定の曜日起算日(1行目)。WEEK セクションが無いときに使われる。
	// **nil は1行目が `<月>/<日>=<曜日名>` 形式でなかったこと**を表す。
	Start *WeekInput `json:"start,omitempty"`

	// Holidays は祝日の月日。`M/D` 形式のトークンだけを拾う
	// (`holiday` や `1/1=Mon` のような他のトークンは無視される)。
	// 該当日の曜日は 7(`Hol`)で上書きされる。
	Holidays []MonthDay `json:"holidays,omitempty"`

	// startErr は Start が nil になった理由(fscanf の失敗)。buildDayweek は Start が nil なら
	// 入力エラーで止める(旧実装はこの値で panic していた)。
	startErr error
}

// ---------------------------------------------------------------------------
// SCHTB
// ---------------------------------------------------------------------------

// SchtbInput は SCHTB セクション(前処理で切り出された `%s` 行の集まり)を表す DTO。
//
// 4種の定義はそれぞれ独立した名前空間で、**リスト内の順序が内部モデルの添字**に
// なる(SCHNM から名前で引かれるので通常は順序に依存しないが、
// `Schdl.Seasn[is]` のような添字参照が build 内部に出る)。
type SchtbInput struct {
	// Seasons は `-ssn` / `SSN` の季節設定。内部モデルは SCHDL.Seasn。
	Seasons []SeasonDef `json:"seasons,omitempty"`

	// Weekdays は `-wkd` / `WKD` の曜日設定。内部モデルは SCHDL.Wkdy。
	Weekdays []WeekdayDef `json:"weekdays,omitempty"`

	// ValueSchedules は `-v` / `VL` の1日の設定値スケジュール。内部モデルは SCHDL.Dsch。
	ValueSchedules []DayValueSchedule `json:"valueSchedules,omitempty"`

	// SwitchSchedules は `-s` / `SW` の1日の切替スケジュール。内部モデルは SCHDL.Dscw。
	SwitchSchedules []DaySwitchSchedule `json:"switchSchedules,omitempty"`
}

// SeasonDef は季節設定 `-ssn <季節名> <M/D-M/D> ... ;` を表す DTO。
//
// 内部モデルは SEASN。
type SeasonDef struct {
	// Name は季節名。SCHNM から `<設定値名>:<季節名>` の形で参照される。
	//
	// 内部フィールド: SEASN.name
	Name string `json:"name"`

	// Periods は季節に属する期間のリスト。順序は入力の記述順。
	//
	// 内部フィールド: SEASN.N / SEASN.sday / SEASN.eday(通日に変換される)
	Periods []SeasonPeriod `json:"periods,omitempty"`
}

// SeasonPeriod は季節の1期間 `<開始月>/<開始日>-<終了月>/<終了日>` を表す DTO。
//
// 月日のまま持ち、通日への変換(FNNday)と年末跨ぎ(`sday > eday`)の処理は build が行う。
type SeasonPeriod struct {
	StartMonth int `json:"startMonth"`
	StartDay   int `json:"startDay"`
	EndMonth   int `json:"endMonth"`
	EndDay     int `json:"endDay"`
}

// WeekdayDef は曜日設定 `-wkd <曜日設定名> <曜日名> ... ;` を表す DTO。
//
// 内部モデルは WKDY。
type WeekdayDef struct {
	// Name は曜日設定名。SCHNM から `<設定値名>:<季節名>-<曜日設定名>` の形で参照される。
	//
	// 内部フィールド: WKDY.name
	Name string `json:"name"`

	// Days は所属する曜日名のリスト。`DAYweek`(Mon Tue Wed Thu Fri Sat Sun Hol)の
	// いずれかに一致したものだけがフラグに落ちる(一致しない名前は**黙って無視**される。
	// C版 eschdata.c も同じ)。
	//
	// 内部フィールド: WKDY.wday[8]
	Days []string `json:"days,omitempty"`
}

// DayValueSchedule は1日の設定値スケジュール
// `-v <設定値名> <hhmm>-(<値>)-<hhmm> ... ;` を表す DTO。
//
// 内部モデルは DSCH。
type DayValueSchedule struct {
	// Name は設定値名。SCHNM の `-v` エントリから名前で参照される。
	//
	// 内部フィールド: DSCH.name
	Name string `json:"name"`

	// Periods は時間帯のリスト。実行時 `schval` は先頭から走査して
	// **最初に該当した時間帯**の値を返すので順序に意味がある。
	// どの時間帯にも該当しなければ FNOP(未設定)になる。
	//
	// 内部フィールド: DSCH.N / DSCH.stime / DSCH.etime / DSCH.val
	Periods []DayValuePeriod `json:"periods,omitempty"`
}

// DayValuePeriod は設定値スケジュールの1時間帯 `<hhmm>-(<値>)-<hhmm>` を表す DTO。
type DayValuePeriod struct {
	// Start / End は時分を4桁で並べた整数(`0` `830` `2400` など)。
	// 実行時は `Start <= ttmm && ttmm <= End` で判定される。
	Start int `json:"start"`
	End   int `json:"end"`

	// Value は設定値。単位は参照先(温度・湿度・発熱量・在室率など)による。
	Value float64 `json:"value"`
}

// DaySwitchSchedule は1日の切替スケジュール
// `-s <切替設定名> <hhmm>-(<切替コード>)-<hhmm> ... ;` を表す DTO。
//
// 内部モデルは DSCW。
type DaySwitchSchedule struct {
	// Name は切替設定名。SCHNM の `-s` エントリから名前で参照される。
	//
	// 内部フィールド: DSCW.name
	Name string `json:"name"`

	// Periods は時間帯のリスト。どの時間帯にも該当しなければ `'x'` になる。
	//
	// 内部フィールド: DSCW.N / DSCW.stime / DSCW.etime / DSCW.mode
	//
	// DSCW.dcode(重複を除いた切替コードの一覧。C版の Nmod は len(dcode))も build が
	// このリストから導出するが、**内部モデル・C版のどちらでも一度も読まれない
	// デッドフィールド**である。
	Periods []DaySwitchPeriod `json:"periods,omitempty"`
}

// DaySwitchPeriod は切替スケジュールの1時間帯 `<hhmm>-(<切替コード>)-<hhmm>` を表す DTO。
type DaySwitchPeriod struct {
	Start int `json:"start"`
	End   int `json:"end"`

	// Mode は切替コード。テキストでは括弧内の**1文字**(`H` `C` `N` など)。
	// 内部モデルでは `ControlSWType`(rune)だが、JSON で数値になるのを避けるため
	// DTO では文字列にしている。2文字以上を書いた場合は先頭1文字だけが使われる。
	//
	// 空文字列は「その時間帯の切替コードを読み取れなかった」ことを表し、
	// build は `ControlSWType(0)` を入れる。
	Mode string `json:"mode"`
}

// ---------------------------------------------------------------------------
// SCHNM
// ---------------------------------------------------------------------------

// SchnmKind は SCHNM の年間スケジュールが設定値系か切替系かを表す。
type SchnmKind string

const (
	// SchnmValue は `-v` / `VL`。SCHDL.Sch(と Val)に入る。
	SchnmValue SchnmKind = "value"
	// SchnmSwitch は `-s` / `SW`。SCHDL.Scw(と Isw)に入る。
	SchnmSwitch SchnmKind = "switch"
)

// SchnmInput は SCHNM セクション(前処理で切り出された `%sn` 行の集まり)を表す DTO。
type SchnmInput struct {
	// Schedules は年間スケジュールの定義。**記述順が SCHDL.Sch / SCHDL.Scw の
	// 順序になり、その添字が `&Schdl.Val[k]` / `&Schdl.Isw[k]` の添字になる**。
	//
	// ただし Sch / Scw の先頭には `Schname` が作る「年間一定スケジュール」
	// (Dsch / Dscw と同名・同数)が並ぶので、SCHNM 由来の添字はその後ろから始まる。
	Schedules []AnnualScheduleDef `json:"schedules,omitempty"`
}

// AnnualScheduleDef は SCHNM の1エントリ
// `-v <年間スケジュール名> <1日スケジュール名>[:<季節名>][-<曜日設定名>] ... ;` を表す DTO。
//
// 内部モデルは SCH。
type AnnualScheduleDef struct {
	// Kind は `-v`(設定値)か `-s`(切替)か。参照する1日スケジュールの
	// 名前空間(Dsch / Dscw)と、追加先(Sch / Scw)を決める。
	Kind SchnmKind `json:"kind"`

	// Name は年間スケジュール名。ROOM / EXSRF / CONTL などから
	// この名前で参照され `&Schdl.Val[k]` / `&Schdl.Isw[k]` に解決される。
	//
	// 内部フィールド: SCH.name
	Name string `json:"name"`

	// Entries は「どの期間・どの曜日にどの1日スケジュールを割り当てるか」のリスト。
	// **後に書いたものが先に書いたものを上書きする**(365日分の配列を順に塗るため)
	// ので順序に意味がある。
	//
	// 内部フィールド: SCH.day[366](未割当は -1)
	Entries []AnnualScheduleEntry `json:"entries,omitempty"`
}

// AnnualScheduleEntry は SCHNM エントリの1要素
// `<1日スケジュール名>[:<季節名>][-<曜日設定名>]` を表す DTO。
//
//	TrsetC              … 年間すべての日
//	TrsetH:Winter       … Winter 季節の全日
//	ACSWLDwd:-Weekday   … 年間のうち Weekday 曜日設定に該当する日
//	ACSWLDwd:Summer-Weekday … Summer 季節かつ Weekday の日
//
// セクション間参照は**名前で持ち build で解決する**(規範)。
type AnnualScheduleEntry struct {
	// Day は1日スケジュール名。Kind が SchnmValue なら SCHTB の `-v`、
	// SchnmSwitch なら `-s` の名前を引く。
	Day string `json:"day"`

	// Season は季節設定名(`:` の後ろ)。空なら年間(1〜366日)。
	Season string `json:"season,omitempty"`

	// Weekday は曜日設定名(`-` の後ろ)。空なら曜日を問わない。
	Weekday string `json:"weekday,omitempty"`
}
