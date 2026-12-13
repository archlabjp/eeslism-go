// RAICH/VENT セクションの DTO 層(dto_vent.go / blrmvent.go の parseVent・buildVent)のテスト。
//
// 検証したいこと:
//  1. parseVent: トークン列 → DTO が入力ファイルの意味論どおりであること
//     (2つの入力形式 —— 室ごとの換気設定と室間相互換気 —— が別のリストに落ちること)
//  2. buildVent: **手で組んだ DTO** から ROOM の換気フィールドと ACHIR が
//     構築できること(= プログラマティック経路が動く証拠)。
//     室名 → `Room` の添字、スケジュール名 → `&Schdl.Val[k]` の解決が
//     すべて DTO 経由でできること
//  3. 室間相互換気の結線: 1エントリで両方の室に ACHIR が1つずつ、
//     C版と同じ順序で追加されること
//  4. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の ROOM が得られること。JSON 往復でも変わらないこと
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// ただし比較ケースの入力は `Inf=` と `Vent=` しか使っておらず、
// **室間相互換気は1件も通らない**ので、その空白をここで埋める。
package eeslism

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通のテストフィクスチャ
// --------------------------------------------------------------------

// ventFixture は buildVent / Ventdata に渡す参照先一式。
type ventFixture struct {
	Room  []*ROOM
	Schdl *SCHDL
	Simc  *SIMCONTL
}

// newVentFixture は VENT のテストで共有する参照先を組み立てる。
// buildVent は Room を破壊的に書き換えるのでテストごとに作り直す。
func newVentFixture() *ventFixture {
	return &ventFixture{
		// buildRoom が置くのと同じ「長さ0・容量 Nroom」のスライスを持たせる
		Room: []*ROOM{
			{roomInput: roomInput{Name: "LD", Ltyp: ' '}, roomLinks: roomLinks{achr: make([]*ACHIR, 0, 3)}},
			{roomInput: roomInput{Name: "Hall", Ltyp: ' '}, roomLinks: roomLinks{achr: make([]*ACHIR, 0, 3)}},
			{roomInput: roomInput{Name: "Bed", Ltyp: ' '}, roomLinks: roomLinks{achr: make([]*ACHIR, 0, 3)}},
		},
		// Val はスケジュールと同数を確保してから配る(アドレス共有の不変条件)
		Schdl: &SCHDL{
			Sch: []SCH{{name: "VentSch"}, {name: "InfSch"}, {name: "AchSch"}},
			Val: []float64{0.8, 0.6, 0.4},
		},
		Simc: new(SIMCONTL),
	}
}

// ventTokens は VENT セクションを Eeinput と同じ形(GetSection 済み)で切り出す。
func ventTokens(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "VENT" {
		t.Fatalf("ventTokens: 先頭トークンが VENT ではない: %q", tok)
	}
	return tokens.GetSection()
}

// 代表的な RAICH/VENT セクション。
// Vent と Inf の両方、Inf だけ、スケジュール名の代わりに数値(envptr 経由)、
// 室間相互換気を2件含む。
const ventSampleText = `VENT
	LD		Vent=(0.04,VentSch)		Inf=(1.72E-02,InfSch) ;
	Hall	Inf=(8.61E-03,InfSch) ;
	Bed		Vent=(0.015,0.5) ;
	LD - Hall	v=AchSch ;
	Hall - Bed	v=AchSch ;
*
`

// ventSampleInput は ventSampleText と等価な DTO を手で組み立てたもの。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func ventSampleInput() *VentInput {
	return &VentInput{
		Rooms: []VentDef{
			{
				RoomName: "LD",
				Vent:     &VentAirFlow{Rate: 0.04, ScheduleName: "VentSch"},
				Inf:      &VentAirFlow{Rate: 1.72e-02, ScheduleName: "InfSch"},
			},
			{
				RoomName: "Hall",
				Inf:      &VentAirFlow{Rate: 8.61e-03, ScheduleName: "InfSch"},
			},
			{
				RoomName: "Bed",
				Vent:     &VentAirFlow{Rate: 0.015, ScheduleName: "0.5"},
			},
		},
		InterRooms: []InterRoomVentDef{
			{RoomName1: "LD", RoomName2: "Hall", ScheduleName: "AchSch"},
			{RoomName1: "Hall", RoomName2: "Bed", ScheduleName: "AchSch"},
		},
	}
}

// --------------------------------------------------------------------
// 1. parse 単体
// --------------------------------------------------------------------

func TestParseVent(t *testing.T) {
	got := parseVent(ventTokens(t, ventSampleText), stderrMsg())

	if diff := cmp.Diff(ventSampleInput(), got); diff != "" {
		t.Errorf("parseVent の結果が期待と異なる (-want +got):\n%s", diff)
	}
}

// 室名の次のトークンが `=` を含むかどうかだけで2つの形式を振り分ける。
func TestParseVent_SplitsTwoLineForms(t *testing.T) {
	in := parseVent(ventTokens(t, ventSampleText), stderrMsg())

	if len(in.Rooms) != 3 {
		t.Errorf("Rooms=%d, want 3", len(in.Rooms))
	}
	if len(in.InterRooms) != 2 {
		t.Errorf("InterRooms=%d, want 2", len(in.InterRooms))
	}
}

// 書かれなかったキーは nil のまま(既定値の適用は build の責務)。
func TestParseVent_AbsentKeyIsNil(t *testing.T) {
	in := parseVent(ventTokens(t, "VENT\n\tHall\tInf=(0.01,InfSch) ;\n*\n"), stderrMsg())

	if len(in.Rooms) != 1 {
		t.Fatalf("Rooms=%d, want 1", len(in.Rooms))
	}
	if in.Rooms[0].Vent != nil {
		t.Errorf("Vent=%v, want nil(書かれていないので未指定)", in.Rooms[0].Vent)
	}
	if in.Rooms[0].Inf == nil {
		t.Fatal("Inf が nil")
	}
}

// 同じキーを2回書いたら後勝ち(C版も逐次代入なので後勝ち)。
func TestParseVent_DuplicateKeyIsLastWins(t *testing.T) {
	in := parseVent(ventTokens(t, "VENT\n\tLD\tInf=(0.01,InfSch)\tInf=(0.02,VentSch) ;\n*\n"), stderrMsg())

	want := &VentAirFlow{Rate: 0.02, ScheduleName: "VentSch"}
	if diff := cmp.Diff(want, in.Rooms[0].Inf); diff != "" {
		t.Errorf("後勝ちになっていない (-want +got):\n%s", diff)
	}
}

// 未知のキーは DTO に現れない(警告だけ出して読み飛ばす)。
func TestParseVent_UnknownKeyIsIgnored(t *testing.T) {
	in := parseVent(ventTokens(t, "VENT\n\tLD\tVentX=(0.01,InfSch) ;\n*\n"), stderrMsg())

	if len(in.Rooms) != 1 {
		t.Fatalf("Rooms=%d, want 1", len(in.Rooms))
	}
	if in.Rooms[0].Vent != nil || in.Rooms[0].Inf != nil {
		t.Errorf("未知キーが取り込まれている: %+v", in.Rooms[0])
	}
}

// --------------------------------------------------------------------
// 2. build 単体(手組み DTO から)
// --------------------------------------------------------------------

// 室名の解決と、スケジュール名 → `&Schdl.Val[k]` のポインタ共有。
func TestBuildVent_ResolvesRoomAndScheduleNames(t *testing.T) {
	f := newVentFixture()

	buildVent(liftedVent(&VentInput{Rooms: []VentDef{
		{
			RoomName: "Bed",
			Vent:     &VentAirFlow{Rate: 0.04, ScheduleName: "VentSch"},
			Inf:      &VentAirFlow{Rate: 0.017, ScheduleName: "InfSch"},
		},
	}}), f.Schdl, f.Room, f.Simc)

	// 室名 "Bed" は3番目の室に解決される
	bed := f.Room[2]
	if bed.Gve != 0.04 {
		t.Errorf("Gve=%v, want 0.04", bed.Gve)
	}
	if bed.Gvi != 0.017 {
		t.Errorf("Gvi=%v, want 0.017", bed.Gvi)
	}

	// スケジュールは値のコピーではなく `&Schdl.Val[k]` そのものを指す
	if bed.Vesc != &f.Schdl.Val[0] {
		t.Errorf("Vesc が &Schdl.Val[0] を指していない")
	}
	if bed.Visc != &f.Schdl.Val[1] {
		t.Errorf("Visc が &Schdl.Val[1] を指していない")
	}

	// スケジュール表を書き換えると室からも見える(アドレス共有の確認)
	f.Schdl.Val[0] = 0.25
	if *bed.Vesc != 0.25 {
		t.Errorf("*Vesc=%v, want 0.25 (スケジュール値が共有されていない)", *bed.Vesc)
	}

	// 他の室は触られていない
	if f.Room[0].Gve != 0 || f.Room[0].Vesc != nil {
		t.Errorf("LD が書き換わっている: Gve=%v Vesc=%v", f.Room[0].Gve, f.Room[0].Vesc)
	}
}

// スケジュール名でない文字列(数値)は envptr にフォールバックする。
func TestBuildVent_FallsBackToEnvptr(t *testing.T) {
	f := newVentFixture()

	buildVent(liftedVent(&VentInput{Rooms: []VentDef{
		{RoomName: "LD", Vent: &VentAirFlow{Rate: 0.04, ScheduleName: "0.5"}},
	}}), f.Schdl, f.Room, f.Simc)

	if f.Room[0].Vesc == nil {
		t.Fatal("Vesc が nil")
	}
	if *f.Room[0].Vesc != 0.5 {
		t.Errorf("*Vesc=%v, want 0.5", *f.Room[0].Vesc)
	}
	// スケジュール表とは別のアドレスであること
	for k := range f.Schdl.Val {
		if f.Room[0].Vesc == &f.Schdl.Val[k] {
			t.Errorf("envptr の定数がスケジュール表を指している (k=%d)", k)
		}
	}
}

// nil の項目は ROOM に触れない(既定値を上書きしない)。
func TestBuildVent_NilOptionalLeavesRoomUntouched(t *testing.T) {
	f := newVentFixture()
	f.Room[0].Gve = 9.99
	f.Room[0].Vesc = &f.Schdl.Val[2]

	buildVent(liftedVent(&VentInput{Rooms: []VentDef{
		{RoomName: "LD", Inf: &VentAirFlow{Rate: 0.01, ScheduleName: "InfSch"}},
	}}), f.Schdl, f.Room, f.Simc)

	if f.Room[0].Gve != 9.99 {
		t.Errorf("Gve=%v, want 9.99 (Vent が nil なので触らない)", f.Room[0].Gve)
	}
	if f.Room[0].Vesc != &f.Schdl.Val[2] {
		t.Errorf("Vesc が書き換えられている")
	}
}

// --------------------------------------------------------------------
// 3. 室間相互換気の結線
// --------------------------------------------------------------------

// 1エントリで両方の室に ACHIR が1つずつ、C版と同じ順序(室2 → 室1)で追加される。
func TestBuildVent_WiresInterRoomVentilation(t *testing.T) {
	f := newVentFixture()

	buildVent(liftedVent(&VentInput{InterRooms: []InterRoomVentDef{
		{RoomName1: "LD", RoomName2: "Hall", ScheduleName: "AchSch"},
		{RoomName1: "Hall", RoomName2: "Bed", ScheduleName: "AchSch"},
	}}), f.Schdl, f.Room, f.Simc)

	LD, Hall, Bed := f.Room[0], f.Room[1], f.Room[2]

	// 各室の室間相互換気の数(achr の長さ)
	for _, tc := range []struct {
		rm   *ROOM
		want int
	}{{LD, 1}, {Hall, 2}, {Bed, 1}} {
		if len(tc.rm.achr) != tc.want {
			t.Errorf("%s: len(achr)=%d, want %d",
				tc.rm.Name, len(tc.rm.achr), tc.want)
		}
	}

	// LD ←→ Hall
	if LD.achr[0].rm != 1 || LD.achr[0].room != Hall {
		t.Errorf("LD.achr[0] が Hall を指していない: rm=%d room=%v", LD.achr[0].rm, LD.achr[0].room)
	}
	if Hall.achr[0].rm != 0 || Hall.achr[0].room != LD {
		t.Errorf("Hall.achr[0] が LD を指していない: rm=%d", Hall.achr[0].rm)
	}
	// Hall ←→ Bed。Hall 側は LD の後ろに積まれる(記述順)
	if Hall.achr[1].rm != 2 || Hall.achr[1].room != Bed {
		t.Errorf("Hall.achr[1] が Bed を指していない: rm=%d", Hall.achr[1].rm)
	}
	if Bed.achr[0].rm != 1 || Bed.achr[0].room != Hall {
		t.Errorf("Bed.achr[0] が Hall を指していない: rm=%d", Bed.achr[0].rm)
	}

	// スケジュールはポインタではなくスケジュール表の添字で持つ
	for _, a := range []*ACHIR{LD.achr[0], Hall.achr[0], Hall.achr[1], Bed.achr[0]} {
		if a.sch != 2 {
			t.Errorf("ACHIR.sch=%d, want 2 (AchSch の添字)", a.sch)
		}
	}

	// 結線した ACHIR が毎ステップの Aichschdlr で正しく引かれる
	Aichschdlr(f.Schdl.Val, f.Room)
	if LD.achr[0].Gvr != 0.4 || Bed.achr[0].Gvr != 0.4 {
		t.Errorf("Aichschdlr 後の Gvr が 0.4 でない: LD=%v Bed=%v",
			LD.achr[0].Gvr, Bed.achr[0].Gvr)
	}
}

// テキスト経路からも室間相互換気が結線される(旧実装は `-` トークンで panic していた)。
func TestVentdata_WiresInterRoomVentilationFromText(t *testing.T) {
	f := newVentFixture()

	Ventdata(ventTokens(t, "VENT\n\tLD - Hall\tv=AchSch ;\n*\n"), f.Schdl, f.Room, f.Simc)

	if len(f.Room[0].achr) != 1 || len(f.Room[1].achr) != 1 {
		t.Fatalf("achr が結線されていない: LD=%d Hall=%d", len(f.Room[0].achr), len(f.Room[1].achr))
	}
	if f.Room[0].achr[0].room != f.Room[1] || f.Room[1].achr[0].room != f.Room[0] {
		t.Error("双方向の参照になっていない")
	}
}

// スケジュール表に無い名前は結線しない(ACHIR.sch は添字なので envptr で代替できない)。
func TestBuildVent_UnknownInterRoomScheduleIsNotWired(t *testing.T) {
	f := newVentFixture()

	buildVent(liftedVent(&VentInput{InterRooms: []InterRoomVentDef{
		{RoomName1: "LD", RoomName2: "Hall", ScheduleName: "NoSuchSchedule"},
	}}), f.Schdl, f.Room, f.Simc)

	if len(f.Room[0].achr) != 0 || len(f.Room[1].achr) != 0 {
		t.Errorf("不正なスケジュール名で結線されている: LD=%d Hall=%d",
			len(f.Room[0].achr), len(f.Room[1].achr))
	}
}

// --------------------------------------------------------------------
// 4. 往復の同値性
// --------------------------------------------------------------------

// ventCmpOptions は ROOM / ACHIR まわりの private フィールドを比較可能にする。
func ventCmpOptions() cmp.Option {
	return cmp.Options{roomCmpOptions(), cmp.AllowUnexported(ACHIR{})}
}

// .txt をパースして得た DTO と、手で組んだ DTO から、同一の ROOM が得られる。
func TestVent_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Ventdata(= parseVent → buildVent)
	fText := newVentFixture()
	Ventdata(ventTokens(t, ventSampleText), fText.Schdl, fText.Room, fText.Simc)

	// (b) プログラマティック経路: 手で組んだ DTO → buildVent
	fDTO := newVentFixture()
	buildVent(liftedVent(ventSampleInput()), fDTO.Schdl, fDTO.Room, fDTO.Simc)

	if diff := cmp.Diff(fText.Room, fDTO.Room, ventCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で ROOM が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(fText.Room[1].achr) != 2 || fText.Room[0].Gve != 0.04 {
		t.Fatalf("テキスト経路が期待どおり構築できていない: len(achr)=%d Gve=%v",
			len(fText.Room[1].achr), fText.Room[0].Gve)
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestVentInput_JSONRoundTrip(t *testing.T) {
	orig := parseVent(ventTokens(t, ventSampleText), stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back VentInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ室が組める
	fA := newVentFixture()
	buildVent(liftedVent(orig), fA.Schdl, fA.Room, fA.Simc)

	fB := newVentFixture()
	buildVent(liftedVent(&back), fB.Schdl, fB.Room, fB.Simc)

	if diff := cmp.Diff(fA.Room, fB.Room, ventCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で ROOM が一致しない (-before +after):\n%s", diff)
	}
}
