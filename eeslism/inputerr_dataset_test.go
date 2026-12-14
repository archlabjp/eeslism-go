package eeslism

import (
	"strings"
	"testing"
)

// データセットの振り分け(Eespre / Eeinput)と GDAT・WEEK・SCHTB・SCHNM の入力の誤りを、
// 入力エラー(終了コード 1)で止めることの回帰テスト。いずれも C版は警告を出して続行するか、
// 黙って読み捨てる・別の値として使う(cNote)。
var inputErrDatasetCases = []fuzzRegressCase{
	// ---------------- データセットの振り分け ----------------
	{
		name:     "dataset_misspelled",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"\nAPPL\n", "\nAAPL\n"}},
		wantCode: 1,
		wantOut:  "xxx <Eeinput> xxx AAPL: 不明なデータセット名です\n",
		cNote:    "C は警告を出し、本体の語を1語ずつデータセット名として読み、本体中の * で入力を終えて以降を捨てる",
	},
	{
		name:     "dataset_extra_star",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"\nAPPL\n", "\n*\nAPPL\n"}},
		wantCode: 1,
		wantOut:  "xxx <Eeinput> xxx APPL: 入力の終わりを示す * の後にデータがあります",
		cNote:    "C は余分な * で入力を終え、以降のデータセットを黙って捨てる",
	},
	{
		name:     "dataset_END",
		seed:     "room_schedule.txt",
		replace:  [][2]string{{"> (0.01) Boiler1 > ;\n*\n", "> (0.01) Boiler1 > ;\n*\n\nEND\n"}},
		wantCode: 1,
		wantOut:  "xxx <Eeinput> xxx END: 入力の最後に END は使えません",
		cNote:    "C は eespre が END を E と * に書き換え、<Eeinput> E の警告を出して続行する",
	},
	{
		name:     "wbmlist_in_WALL_first_line",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"\nWALL\n\t-E:Exwall", "\nWALL\n\twbmlist=wbmlist.efl ;\n\t-E:Exwall"}},
		wantCode: 1,
		wantOut:  "xxx <eespre> xxx wbmlist=wbmlist.efl: wbmlist= は WALL などのデータセットの中や文の途中には書けません",
		cNote:    "C はどこに書いても拾う。旧 Go 版は壁体名 wbmlist=wbmlist.efl として読み、層構成の誤りで止まっていた",
	},
	{
		name:     "wbmlist_in_WALL",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"\t-R\t\thaspeeKWR-12  WDB-12 ;\n", "\t-R\t\thaspeeKWR-12  WDB-12 ;\n\twbmlist=wbmlist.efl ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Eeinput> xxx wbmlist=: wbmlist= は WALL などのデータセットの中や文の途中には書けません",
		cNote:    "C はどこに書いても拾う(旧 Go 版も黙って通っていた)",
	},
	{
		name:     "wbmlist_without_semicolon",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"\nWALL\n\t-E:Exwall", "\nwbmlist=wbmlist.efl\nWALL\n\t-E:Exwall"}},
		wantCode: 1,
		wantOut:  "xxx <eespre> xxx wbmlist=wbmlist.efl: 壁体材料リストは wbmlist=<ファイル名> ; と書いてください",
		cNote:    "C は次の語(WALL)を ; とみなして読み捨てる",
	},
	// ---------------- WEEK ----------------
	{
		name:     "WEEK_extra_word",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"1/1=Sun ;", "1/1=Sun extra ;"}},
		wantCode: 1,
		wantOut:  "xxx <Dayweek> xxx WEEK 1/1=Sun extra: WEEK は 月/日=曜日名 ; と書いてください",
		cNote:    "C は後ろの語を読み捨てる",
	},
	{
		name:     "WEEK_bad_weekday",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"1/1=Sun ;", "1/1=Sunday ;"}},
		wantCode: 1,
		wantOut:  "xxx <Dayweek> xxx WEEK 1/1=Sunday: 曜日名は Mon Tue Wed Thu Fri Sat Sun Hol のいずれかです",
		cNote:    "C は見つからない曜日名を Mon とする",
	},
	{
		name:     "WEEK_bad_date",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"1/1=Sun ;", "2/30=Sun ;"}},
		wantCode: 1,
		wantOut:  "xxx <Dayweek> xxx WEEK 2/30: 2月の日は 1〜29 で指定してください",
		cNote:    "C は月日を検査せず 3/2 として扱う",
	},
	// ---------------- SCHTB / SCHNM ----------------
	{
		name:     "SCHTB_bad_weekday",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"Sat Sun Hol ;", "Sat Sun Holiday ;"}},
		wantCode: 1,
		wantOut:  "xxx <Schtable> xxx -wkd Weekend Holiday: 曜日名は Mon Tue Wed Thu Fri Sat Sun Hol のいずれかです",
		cNote:    "C は曜日名でない語を黙って無視する",
	},
	{
		name:     "SCHTB_bad_period",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"801-(D)-1700", "801-(D)-1700x"}},
		wantCode: 1,
		wantOut:  "xxx <Schtable> xxx -s WSCH 801-(D)-1700x: 時間帯は",
		cNote:    "C は sscanf の後ろの余分な文字を見ない",
	},
	{
		name:     "SCHNM_trailing_garbage",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"LDResiwd:-Weekday", "LDResiwd:-Weekday:x"}},
		wantCode: 1,
		wantOut:  "xxx <Schdata> xxx -v LDResi LDResiwd:-Weekday:x: 1日のスケジュール名[:季節名][-曜日設定名] と書いてください",
		cNote:    "C は曜日設定名 Weekday:x が見つからず範囲外の添字で続行する(旧 Go 版は後ろを読み捨てていた)",
	},
	// ---------------- GDAT ----------------
	{
		name:     "GDAT_PRINT_unknown_word",
		seed:     "annual_house.txt",
		replace:  [][2]string{{"PRINT\t1/1-1/1 *wd ;", "PRINT\t1/1-1/1 *wdd ;"}},
		wantCode: 1,
		wantOut:  "xxx <Gdata> xxx *wdd: PRINT に指定できるのは",
		cNote:    "C は sscanf の失敗を検査せず 0/0 を出力日にする(旧 Go 版は <FNNday> 0/0 で止まっていた)",
	},
}

func TestEntry_InputErrDataset(t *testing.T) {
	runFuzzRegressCases(t, inputErrDatasetCases)
}

// データセットの外(WALL の前)に独立した文として書いた wbmlist= は従来どおり使える。
func TestEntry_WbmlistBeforeWallAccepted(t *testing.T) {
	tc := fuzzRegressCase{seed: "annual_house.txt", replace: [][2]string{{"\nWALL\n\t-E:Exwall", "\nwbmlist=wbmlist.efl ;\nWALL\n\t-E:Exwall"}}}
	var out strings.Builder
	if _, err := fuzzEntryMem(fuzzRegressInput(t, tc), fuzzCatalog(t), EntryOptions{Stdout: &out}); err != nil {
		t.Fatalf("Entry error = %v\nstdout:\n%s", err, out.String())
	}
}
