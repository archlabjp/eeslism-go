// APPL セクションの DTO 層(dto_appl.go / blrmresid.go の parseAppl・buildAppl)のテスト。
//
// 検証したいこと:
//  1. parseAppl: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildAppl: **手で組んだ DTO** から ROOM の内部発熱フィールドが構築できること
//     (= プログラマティック経路が動く証拠)。室名 → `rooms` の添字、
//     スケジュール名 → `&schdl.Val[k]` の解決が DTO 経由でできること
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の ROOM が得られること。JSON 往復でも変わらないこと
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// ただし比較ケースの入力が使うのは `L=` `As=` `Al=` の3キーだけで、
// **`AE=` と `AG=` は1件も通らない**ので、その空白をここで埋める。
package eeslism

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通のテストフィクスチャ
// --------------------------------------------------------------------

// applFixture は buildAppl / Appldata に渡す参照先一式。
type applFixture struct {
	Room  []*ROOM
	Schdl *SCHDL
	Simc  *SIMCONTL
}

// newApplFixture は APPL のテストで共有する参照先を組み立てる。
// buildAppl は Room を破壊的に書き換えるのでテストごとに作り直す。
func newApplFixture() *applFixture {
	return &applFixture{
		Room: []*ROOM{
			{roomInput: roomInput{Name: "LD", Ltyp: ' '}},
			{roomInput: roomInput{Name: "K", Ltyp: ' '}},
		},
		// Val はスケジュールと同数を確保してから配る(アドレス共有の不変条件)
		Schdl: &SCHDL{
			Sch: []SCH{
				{name: "LightSch"}, {name: "AppSch"}, {name: "LatSch"},
				{name: "ElecSch"}, {name: "GasSch"},
			},
			Val: []float64{0.8, 0.6, 0.4, 0.2, 0.1},
		},
		Simc: new(SIMCONTL),
	}
}

// applTokens は APPL セクションを Eeinput と同じ形(GetSection 済み)で切り出す。
func applTokens(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "APPL" {
		t.Fatalf("applTokens: 先頭トークンが APPL ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な APPL セクション。5つのキーを全部使う。
// AE= / AG= は比較ケースの入力データに1件も無いのでここが唯一の検証になる。
const applSampleText = `APPL
	LD	L=(300,F,LightSch)	As=(150,50,AppSch)	Al=(30,LatSch) ;
	K	L=(120,I,0.5)	AE=(600,ElecSch)	AG=(1200,GasSch) ;
*
`

// applSampleInput は applSampleText と等価な DTO を手で組み立てたもの。
func applSampleInput() *ApplInput {
	return &ApplInput{
		Rooms: []ApplDef{
			{
				RoomName:     "LD",
				Light:        &ApplLight{Value: 300, Type: "F", ScheduleName: "LightSch"},
				SensibleHeat: &ApplSensibleHeat{Convective: 150, Radiative: 50, ScheduleName: "AppSch"},
				LatentHeat:   &ApplLoad{Value: 30, ScheduleName: "LatSch"},
			},
			{
				RoomName:    "K",
				Light:       &ApplLight{Value: 120, Type: "I", ScheduleName: "0.5"},
				Electricity: &ApplLoad{Value: 600, ScheduleName: "ElecSch"},
				Gas:         &ApplLoad{Value: 1200, ScheduleName: "GasSch"},
			},
		},
	}
}

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

func TestParseAppl(t *testing.T) {
	got := parseAppl(applTokens(t, applSampleText), stderrMsg())

	if diff := cmp.Diff(applSampleInput(), got); diff != "" {
		t.Errorf("parseAppl の結果が期待と異なる (-want +got):\n%s", diff)
	}
}

// 書かれなかったキーは nil のまま(既定値の適用は build の責務)。
func TestParseAppl_AbsentKeyIsNil(t *testing.T) {
	in := parseAppl(applTokens(t, "APPL\n\tLD\tL=(300,F,LightSch) ;\n*\n"), stderrMsg())

	if len(in.Rooms) != 1 {
		t.Fatalf("Rooms=%d, want 1", len(in.Rooms))
	}
	ad := in.Rooms[0]
	if ad.SensibleHeat != nil || ad.LatentHeat != nil || ad.Electricity != nil || ad.Gas != nil {
		t.Errorf("書かれていないキーが nil でない: %+v", ad)
	}
}

// 同じキーを2回書いたら後勝ち。
func TestParseAppl_DuplicateKeyIsLastWins(t *testing.T) {
	in := parseAppl(applTokens(t, "APPL\n\tLD\tAl=(30,LatSch)\tAl=(40,AppSch) ;\n*\n"), stderrMsg())

	want := &ApplLoad{Value: 40, ScheduleName: "AppSch"}
	if diff := cmp.Diff(want, in.Rooms[0].LatentHeat); diff != "" {
		t.Errorf("後勝ちになっていない (-want +got):\n%s", diff)
	}
}

// 未知のキーは DTO に現れない(警告だけ出して読み飛ばす)。
func TestParseAppl_UnknownKeyIsIgnored(t *testing.T) {
	in := parseAppl(applTokens(t, "APPL\n\tLD\tAx=(30,LatSch) ;\n*\n"), stderrMsg())

	if len(in.Rooms) != 1 {
		t.Fatalf("Rooms=%d, want 1", len(in.Rooms))
	}
	if in.Rooms[0].LatentHeat != nil || in.Rooms[0].Light != nil {
		t.Errorf("未知キーが取り込まれている: %+v", in.Rooms[0])
	}
}

// --------------------------------------------------------------------
// 2. build 単体(手組み DTO から)
// --------------------------------------------------------------------

// 室名の解決と、スケジュール名 → `&schdl.Val[k]` のポインタ共有。
// AE= / AG= は比較テストが一度も通らないので、ここで全キーを網羅する。
func TestBuildAppl_ResolvesRoomAndScheduleNames(t *testing.T) {
	f := newApplFixture()

	buildAppl(liftedAppl(&ApplInput{Rooms: []ApplDef{
		{
			RoomName:     "K",
			Light:        &ApplLight{Value: 300, Type: "F", ScheduleName: "LightSch"},
			SensibleHeat: &ApplSensibleHeat{Convective: 150, Radiative: 50, ScheduleName: "AppSch"},
			LatentHeat:   &ApplLoad{Value: 30, ScheduleName: "LatSch"},
			Electricity:  &ApplLoad{Value: 600, ScheduleName: "ElecSch"},
			Gas:          &ApplLoad{Value: 1200, ScheduleName: "GasSch"},
		},
	}}), f.Schdl, f.Room, f.Simc)

	k := f.Room[1]
	for _, tc := range []struct {
		name string
		got  float64
		want float64
	}{
		{"Light", k.Light, 300},
		{"Apsc", k.Apsc, 150},
		{"Apsr", k.Apsr, 50},
		{"Apl", k.Apl, 30},
		{"AE", k.AE, 600},
		{"AG", k.AG, 1200},
	} {
		if tc.got != tc.want {
			t.Errorf("%s=%v, want %v", tc.name, tc.got, tc.want)
		}
	}
	if k.Ltyp != 'F' {
		t.Errorf("Ltyp=%q, want 'F'", k.Ltyp)
	}

	// スケジュールは値のコピーではなく `&Schdl.Val[k]` そのものを指す
	for _, tc := range []struct {
		name string
		got  *float64
		want *float64
	}{
		{"Lightsch", k.Lightsch, &f.Schdl.Val[0]},
		{"Assch", k.Assch, &f.Schdl.Val[1]},
		{"Alsch", k.Alsch, &f.Schdl.Val[2]},
		{"AEsch", k.AEsch, &f.Schdl.Val[3]},
		{"AGsch", k.AGsch, &f.Schdl.Val[4]},
	} {
		if tc.got != tc.want {
			t.Errorf("%s がスケジュール表を指していない", tc.name)
		}
	}

	// スケジュール表を書き換えると室からも見える(アドレス共有の確認)
	f.Schdl.Val[3] = 0.75
	if *k.AEsch != 0.75 {
		t.Errorf("*AEsch=%v, want 0.75 (スケジュール値が共有されていない)", *k.AEsch)
	}

	// 他の室は触られていない
	if f.Room[0].Light != 0 || f.Room[0].Lightsch != nil {
		t.Errorf("LD が書き換わっている")
	}
}

// nil の項目は ROOM に触れない(既定値を上書きしない)。
func TestBuildAppl_NilOptionalLeavesRoomUntouched(t *testing.T) {
	f := newApplFixture()
	f.Room[0].AE = 9.99
	f.Room[0].AEsch = &f.Schdl.Val[0]

	buildAppl(liftedAppl(&ApplInput{Rooms: []ApplDef{
		{RoomName: "LD", Gas: &ApplLoad{Value: 100, ScheduleName: "GasSch"}},
	}}), f.Schdl, f.Room, f.Simc)

	if f.Room[0].AE != 9.99 || f.Room[0].AEsch != &f.Schdl.Val[0] {
		t.Errorf("AE が書き換えられている: AE=%v", f.Room[0].AE)
	}
	if f.Room[0].AG != 100 {
		t.Errorf("AG=%v, want 100", f.Room[0].AG)
	}
}

// 器具タイプは先頭1文字だけを採る(C版 `%c` と同じ)。空文字列なら既定値のまま。
func TestBuildAppl_LightTypeUsesFirstCharacter(t *testing.T) {
	for _, tc := range []struct {
		typ  string
		want rune
	}{
		{"F", 'F'},
		{"FL", 'F'}, // C版は `%c` で1文字しか読まない
		{"", ' '},   // Roominit の既定値のまま
	} {
		f := newApplFixture()
		buildAppl(liftedAppl(&ApplInput{Rooms: []ApplDef{
			{RoomName: "LD", Light: &ApplLight{Value: 1, Type: tc.typ, ScheduleName: "LightSch"}},
		}}), f.Schdl, f.Room, f.Simc)

		if f.Room[0].Ltyp != tc.want {
			t.Errorf("Type=%q → Ltyp=%q, want %q", tc.typ, f.Room[0].Ltyp, tc.want)
		}
	}
}

// スケジュール名でない文字列(数値)は envptr にフォールバックする。
func TestBuildAppl_FallsBackToEnvptr(t *testing.T) {
	f := newApplFixture()

	buildAppl(liftedAppl(&ApplInput{Rooms: []ApplDef{
		{RoomName: "LD", Electricity: &ApplLoad{Value: 600, ScheduleName: "0.5"}},
	}}), f.Schdl, f.Room, f.Simc)

	if f.Room[0].AEsch == nil {
		t.Fatal("AEsch が nil")
	}
	if *f.Room[0].AEsch != 0.5 {
		t.Errorf("*AEsch=%v, want 0.5", *f.Room[0].AEsch)
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の ROOM が得られる。
func TestAppl_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Appldata(= parseAppl → buildAppl)
	fText := newApplFixture()
	Appldata(applTokens(t, applSampleText), fText.Schdl, fText.Room, fText.Simc)

	// (b) プログラマティック経路: 手で組んだ DTO → buildAppl
	fDTO := newApplFixture()
	buildAppl(liftedAppl(applSampleInput()), fDTO.Schdl, fDTO.Room, fDTO.Simc)

	if diff := cmp.Diff(fText.Room, fDTO.Room, roomCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で ROOM が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if fText.Room[0].Light != 300 || fText.Room[1].AG != 1200 {
		t.Fatalf("テキスト経路が期待どおり構築できていない: Light=%v AG=%v",
			fText.Room[0].Light, fText.Room[1].AG)
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestApplInput_JSONRoundTrip(t *testing.T) {
	orig := parseAppl(applTokens(t, applSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back ApplInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ室が組める
	fA := newApplFixture()
	buildAppl(liftedAppl(orig), fA.Schdl, fA.Room, fA.Simc)

	fB := newApplFixture()
	buildAppl(liftedAppl(&back), fB.Schdl, fB.Room, fB.Simc)

	if diff := cmp.Diff(fA.Room, fB.Room, roomCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で ROOM が一致しない (-before +after):\n%s", diff)
	}
}
