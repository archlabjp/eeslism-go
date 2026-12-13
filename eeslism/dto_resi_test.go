// RESI セクションの DTO 層(dto_resi.go / blrmresid.go の parseResi・buildResi)のテスト。
//
// 検証したいこと:
//  1. parseResi: トークン列 → DTO が入力ファイルの意味論どおりであること
//  2. buildResi: **手で組んだ DTO** から ROOM の在室者フィールドが構築できること
//     (= プログラマティック経路が動く証拠)。室名 → `rooms` の添字、
//     スケジュール名 → `&schdl.Val[k]` の解決が DTO 経由でできること
//  3. `comfrt=` の副作用(pmvpri / setpri)が build 側にあること
//  4. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の ROOM が得られること。JSON 往復でも変わらないこと
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// ただし比較ケースで `comfrt=` を使うのは comfort ケースだけ、`H=` は
// L4_annual だけなので、キーの組み合わせはここで埋める。
package eeslism

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通のテストフィクスチャ
// --------------------------------------------------------------------

// resiFixture は buildResi / Residata に渡す参照先一式。
type resiFixture struct {
	Room   []*ROOM
	Schdl  *SCHDL
	Simc   *SIMCONTL
	pmvpri int
}

// newResiFixture は RESI のテストで共有する参照先を組み立てる。
// buildResi は Room を破壊的に書き換えるのでテストごとに作り直す。
func newResiFixture() *resiFixture {
	return &resiFixture{
		Room: []*ROOM{
			{roomInput: roomInput{Name: "LD", Ltyp: ' '}},
			{roomInput: roomInput{Name: "MBroom", Ltyp: ' '}},
		},
		// Val はスケジュールと同数を確保してから配る(アドレス共有の不変条件)
		Schdl: &SCHDL{
			Sch: []SCH{
				{name: "HmSch"}, {name: "WkSch"},
				{name: "MetSch"}, {name: "CloSch"}, {name: "WvSch"},
			},
			Val: []float64{0.8, 1.2, 1.0, 0.6, 0.1},
		},
		Simc: new(SIMCONTL),
	}
}

// resiTokens は RESI セクションを Eeinput と同じ形(GetSection 済み)で切り出す。
func resiTokens(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "RESI" {
		t.Fatalf("resiTokens: 先頭トークンが RESI ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な RESI セクション。`H=` だけの室、`H=` と `comfrt=` の両方を書く室。
const resiSampleText = `RESI
	LD		H=(1,HmSch,WkSch) ;
	MBroom	H=(2,HmSch,1.2)	comfrt=(MetSch,CloSch,WvSch) ;
*
`

// resiSampleInput は resiSampleText と等価な DTO を手で組み立てたもの。
func resiSampleInput() *ResiInput {
	return &ResiInput{
		Rooms: []ResiDef{
			{
				RoomName: "LD",
				Human: &ResiHuman{
					Count:                 1,
					OccupancyScheduleName: "HmSch",
					WorkLevelScheduleName: "WkSch",
				},
			},
			{
				RoomName: "MBroom",
				Human: &ResiHuman{
					Count:                 2,
					OccupancyScheduleName: "HmSch",
					WorkLevelScheduleName: "1.2",
				},
				Comfort: &ResiComfort{
					MetScheduleName:          "MetSch",
					CloScheduleName:          "CloSch",
					WindVelocityScheduleName: "WvSch",
				},
			},
		},
	}
}

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

func TestParseResi(t *testing.T) {
	got := parseResi(resiTokens(t, resiSampleText), stderrMsg())

	if diff := cmp.Diff(resiSampleInput(), got); diff != "" {
		t.Errorf("parseResi の結果が期待と異なる (-want +got):\n%s", diff)
	}
}

// 書かれなかったキーは nil のまま。`comfrt=` の副作用(pmvpri)は parse では起きない。
func TestParseResi_AbsentKeyIsNilAndHasNoSideEffect(t *testing.T) {
	in := parseResi(resiTokens(t, "RESI\n\tLD\tH=(1,HmSch,WkSch) ;\n*\n"), stderrMsg())

	if len(in.Rooms) != 1 {
		t.Fatalf("Rooms=%d, want 1", len(in.Rooms))
	}
	if in.Rooms[0].Comfort != nil {
		t.Errorf("Comfort=%v, want nil", in.Rooms[0].Comfort)
	}
}

// 同じキーを2回書いたら後勝ち。
func TestParseResi_DuplicateKeyIsLastWins(t *testing.T) {
	in := parseResi(resiTokens(t, "RESI\n\tLD\tH=(1,HmSch,WkSch)\tH=(3,WkSch,HmSch) ;\n*\n"), stderrMsg())

	want := &ResiHuman{Count: 3, OccupancyScheduleName: "WkSch", WorkLevelScheduleName: "HmSch"}
	if diff := cmp.Diff(want, in.Rooms[0].Human); diff != "" {
		t.Errorf("後勝ちになっていない (-want +got):\n%s", diff)
	}
}

// 未知のキーは DTO に現れない(警告だけ出して読み飛ばす)。
// 実際 samples/radiant_wall_heating.txt が `N=2` という未定義キーを使っている。
func TestParseResi_UnknownKeyIsIgnored(t *testing.T) {
	in := parseResi(resiTokens(t, "RESI\n\tLD\tN=2 ;\n*\n"), stderrMsg())

	if len(in.Rooms) != 1 {
		t.Fatalf("Rooms=%d, want 1", len(in.Rooms))
	}
	if in.Rooms[0].Human != nil || in.Rooms[0].Comfort != nil {
		t.Errorf("未知キーが取り込まれている: %+v", in.Rooms[0])
	}
}

// --------------------------------------------------------------------
// 2. build 単体(手組み DTO から)
// --------------------------------------------------------------------

// 室名の解決と、スケジュール名 → `&schdl.Val[k]` のポインタ共有。
func TestBuildResi_ResolvesRoomAndScheduleNames(t *testing.T) {
	f := newResiFixture()

	buildResi(liftedResi(&ResiInput{Rooms: []ResiDef{
		{
			RoomName: "MBroom",
			Human: &ResiHuman{
				Count:                 2,
				OccupancyScheduleName: "HmSch",
				WorkLevelScheduleName: "WkSch",
			},
		},
	}}), f.Schdl, f.Room, &f.pmvpri, f.Simc)

	mb := f.Room[1]
	if mb.Nhm != 2 {
		t.Errorf("Nhm=%v, want 2", mb.Nhm)
	}
	if mb.Hmsch != &f.Schdl.Val[0] {
		t.Errorf("Hmsch が &Schdl.Val[0] を指していない")
	}
	if mb.Hmwksch != &f.Schdl.Val[1] {
		t.Errorf("Hmwksch が &Schdl.Val[1] を指していない")
	}

	// スケジュール表を書き換えると室からも見える(アドレス共有の確認)
	f.Schdl.Val[0] = 0.25
	if *mb.Hmsch != 0.25 {
		t.Errorf("*Hmsch=%v, want 0.25 (スケジュール値が共有されていない)", *mb.Hmsch)
	}

	// 他の室は触られていない
	if f.Room[0].Nhm != 0 || f.Room[0].Hmsch != nil {
		t.Errorf("LD が書き換わっている")
	}
	// H= だけなので comfrt の副作用は起きない
	if f.pmvpri != 0 {
		t.Errorf("pmvpri=%d, want 0", f.pmvpri)
	}
}

// スケジュール名でない文字列(数値)は envptr にフォールバックする。
func TestBuildResi_FallsBackToEnvptr(t *testing.T) {
	f := newResiFixture()

	buildResi(liftedResi(&ResiInput{Rooms: []ResiDef{
		{RoomName: "LD", Human: &ResiHuman{
			Count:                 1,
			OccupancyScheduleName: "HmSch",
			WorkLevelScheduleName: "3",
		}},
	}}), f.Schdl, f.Room, &f.pmvpri, f.Simc)

	if f.Room[0].Hmwksch == nil {
		t.Fatal("Hmwksch が nil")
	}
	if *f.Room[0].Hmwksch != 3 {
		t.Errorf("*Hmwksch=%v, want 3", *f.Room[0].Hmwksch)
	}
}

// --------------------------------------------------------------------
// 3. comfrt= の副作用
// --------------------------------------------------------------------

// `comfrt=` を書くと PMV の出力フラグが立つ。SETprint が真なら室の setpri も立つ。
func TestBuildResi_ComfortSetsPrintFlags(t *testing.T) {
	for _, tc := range []struct {
		name       string
		SETprint   bool
		wantSetpri bool
	}{
		{"SETprint=false", false, false},
		{"SETprint=true", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newResiFixture()
			f.Simc.SETprint = tc.SETprint

			buildResi(liftedResi(&ResiInput{Rooms: []ResiDef{
				{RoomName: "LD", Comfort: &ResiComfort{
					MetScheduleName:          "MetSch",
					CloScheduleName:          "CloSch",
					WindVelocityScheduleName: "WvSch",
				}},
			}}), f.Schdl, f.Room, &f.pmvpri, f.Simc)

			if f.pmvpri != 1 {
				t.Errorf("pmvpri=%d, want 1", f.pmvpri)
			}
			if f.Room[0].setpri != tc.wantSetpri {
				t.Errorf("setpri=%v, want %v", f.Room[0].setpri, tc.wantSetpri)
			}
			// setpri は comfrt を書いた室だけ
			if f.Room[1].setpri {
				t.Error("comfrt を書いていない室の setpri が立っている")
			}
			if f.Room[0].Metsch != &f.Schdl.Val[2] ||
				f.Room[0].Closch != &f.Schdl.Val[3] ||
				f.Room[0].Wvsch != &f.Schdl.Val[4] {
				t.Error("Metsch / Closch / Wvsch がスケジュール表を指していない")
			}
		})
	}
}

// --------------------------------------------------------------------
// 4. 往復の同値性
// --------------------------------------------------------------------

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の ROOM が得られる。
func TestResi_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Residata(= parseResi → buildResi)
	fText := newResiFixture()
	fText.Simc.SETprint = true
	Residata(resiTokens(t, resiSampleText), fText.Schdl, fText.Room, &fText.pmvpri, fText.Simc)

	// (b) プログラマティック経路: 手で組んだ DTO → buildResi
	fDTO := newResiFixture()
	fDTO.Simc.SETprint = true
	buildResi(liftedResi(resiSampleInput()), fDTO.Schdl, fDTO.Room, &fDTO.pmvpri, fDTO.Simc)

	if diff := cmp.Diff(fText.Room, fDTO.Room, roomCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で ROOM が一致しない (-text +dto):\n%s", diff)
	}
	if fText.pmvpri != fDTO.pmvpri {
		t.Errorf("pmvpri が一致しない: text=%d dto=%d", fText.pmvpri, fDTO.pmvpri)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if fText.Room[1].Nhm != 2 || !fText.Room[1].setpri || fText.pmvpri != 1 {
		t.Fatalf("テキスト経路が期待どおり構築できていない: Nhm=%v setpri=%v pmvpri=%d",
			fText.Room[1].Nhm, fText.Room[1].setpri, fText.pmvpri)
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestResiInput_JSONRoundTrip(t *testing.T) {
	orig := parseResi(resiTokens(t, resiSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back ResiInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ室が組める
	fA := newResiFixture()
	buildResi(liftedResi(orig), fA.Schdl, fA.Room, &fA.pmvpri, fA.Simc)

	fB := newResiFixture()
	buildResi(liftedResi(&back), fB.Schdl, fB.Room, &fB.pmvpri, fB.Simc)

	if diff := cmp.Diff(fA.Room, fB.Room, roomCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で ROOM が一致しない (-before +after):\n%s", diff)
	}
}
