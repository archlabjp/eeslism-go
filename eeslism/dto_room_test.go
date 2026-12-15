// ROOM セクションの DTO 層(dto_room.go / blrmdata.go の parseRoom・buildRoom)のテスト。
//
// 検証したいこと:
//  1. parseRoom: トークン列 → DTO が入力ファイルの意味論どおりであること
//     (特にラベルの引き継ぎが DTO には現れないこと = 引き継ぎは build の責務)
//  2. buildRoom: **手で組んだ DTO** から内部モデル ROOM / RMSRF が構築できること
//     (= プログラマティック経路が動く証拠)。セクション間参照
//     (EXSRF名→添字 / SUNBRK名→添字 / 窓名→ポインタ / 壁体名→添字 /
//     隣室名→添字 / PCM名→ポインタ / スケジュール名→`&Schdl.Val[k]`)が
//     すべて DTO 経由で解決できること
//  3. 往復の同値性: .txt をパースして得た DTO と手で組んだ DTO が一致し、
//     どちらからも同一の ROOM / RMSRF が得られること
//  4. carry-over(ラベルと `*sfe`)の固定
//
// C版との数値一致は tests/comparison の比較ケース(TestCompar*)が担保する。
// テキスト経路も必ず parseRoom → buildRoom を通るため、比較テストが
// そのまま DTO→構築 の検証になっている。
package eeslism

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// --------------------------------------------------------------------
// 共通のテストフィクスチャ
//
// ROOM は EXSRF / WALL / WINDOW / SUNBRK / PCM / スケジュールを参照するので、
// buildRoom を呼ぶには一式そろえる必要がある。参照先も可能な限り
// 各セクションの DTO 経路(parse→build)で作り、結線を実際の入力に近づける。
// --------------------------------------------------------------------

// roomFixture は buildRoom / Roomdata に渡す参照先一式。
type roomFixture struct {
	Exs   []*EXSF
	dfwl  *DFWL
	Wall  []*WALL
	Win   []*WINDOW
	Snbk  []*SNBK
	PCM   []*PCM
	Schdl *SCHDL
	Simc  *SIMCONTL
}

// newRoomFixture は ROOM のテストで共有する参照先を組み立てる。
func newRoomFixture(t *testing.T) *roomFixture {
	t.Helper()

	f := &roomFixture{
		dfwl: new(DFWL),
		Simc: new(SIMCONTL),
		// 設定値スケジュール2件・切替スケジュール1件。
		// Val はスケジュールと同数を確保してから配る(アドレス共有の不変条件)。
		Schdl: &SCHDL{
			Sch: []SCH{{name: "FlrSch"}, {name: "McapSch"}},
			Val: []float64{0.31, 12345.0},
			Scw: []SCH{{name: "WinSw"}},
		},
		PCM: []*PCM{{Name: "OtherPCM"}, {Name: "SBPCM"}},
	}

	// EXSRF
	exsf := new(EXSFS)
	Exsfdata(dtoSection(t, "EXSRF", `EXSRF
	r=0.2 ;
	Hor ;
	SouthSf		a=0	t=90 ;
	EastSf		a=90	t=90 ;
*
`), "EXSRF", exsf, f.Schdl, f.Simc)
	f.Exs = exsf.Exs

	// WALL(材料カタログは DTO 内蔵のものを使う)
	catalog := []WallMaterial{
		{Code: "ali", Cond: 9.3, Cro: 0.0},
		{Code: "alo", Cond: 23.0, Cro: 0.0},
		{Code: "GPB", Cond: 0.221, Cro: 830.0},
		{Code: "PWD", Cond: 0.16, Cro: 720.0},
		{Code: "C", Cond: 1.6, Cro: 1896.0},
	}
	buildWall(liftedWall(parseWall(dtoSection(t, "WALL", `WALL
	-E:Exwall	GPB-12	PWD-12 ;
	-R:Roof		GPB-12	PWD-12 ;
	-i:InnerWall	GPB-12	PWD-12 ;
	-i:InnerWall2	GPB-12 ;
	-c:Ceil		GPB-12	PWD-12 ;
	-f:Floor	C-120 ;
*
`), stderrMsg()), catalog), nil, &f.Wall, f.dfwl, f.PCM, stderrMsg())

	// WINDOW
	Windowdata(dtoSection(t, "WINDOW", `WINDOW
	Window	t=0.79	B=0.04	R=0.215 ;
	Window2	t=0.55	B=0.05	R=0.429 ;
*
`), &f.Win, stderrMsg())

	// SUNBRK
	Snbkdata(dtoSection(t, "SUNBRK", `SUNBRK
	NorthShade	type=H	window=H1.0xW1.0	D=0.5 T=0.1 L=0.1 R=0.1 ;
	SouthShade	type=H	window=H1.8xW2.0	D=0.8 T=0.2 L=0.1 R=0.1 ;
*
`), "SUNBRK", &f.Snbk, stderrMsg())

	return f
}

// newRmvls は roomFixture の参照先を持つ空の RMVLS を返す。
func (f *roomFixture) newRmvls() *RMVLS {
	return &RMVLS{
		Wall:   f.Wall,
		Window: f.Win,
		Snbk:   f.Snbk,
		PCM:    f.PCM,
	}
}

// dtoSection はセクション名 name で始まるテキストから、
// 各 Xxxdata に渡すのと同じ *EeTokens を作る。
func dtoSection(t *testing.T, name string, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != name {
		t.Fatalf("dtoSection: 先頭トークンが %s ではない: %q", name, tok)
	}
	return tokens.GetSection()
}

// roomTokens は ROOM セクションを含むテキストから、
// Roomdata / parseRoom に渡すのと同じ *EeTokens を作る。
//
// ROOM だけは(2階層構造のため)セクションではなくトークン列全体を渡す。
func roomTokens(t *testing.T, text string) *EeTokens {
	t.Helper()
	tokens := NewEeTokens(text)
	if tok := tokens.GetToken(); tok != "ROOM" {
		t.Fatalf("roomTokens: 先頭トークンが ROOM ではない: %q", tok)
	}
	return tokens
}

// 代表的な ROOM セクション。
// 室への設定を一通り、部位側は外壁/窓(複数・窓コード付き)/内壁/天井/床、
// 部位ラベルの引き継ぎ(2行目の `-W` と 最後の `-f`)、共用内壁(`i=`)、
// 面積の3つの書き方(数値・`<W>*<H>`・`A=`)を含む。
const roomSampleText = `ROOM
	Living	Vol=4.0*5.0*2.5	Hcap=50000	Mxcap=2.0	alc=4.6
		flrsr=FlrSch	fsolm=0.124	MCAP=McapSch	CM=238.45	OTc=0.5	*s *q
		SouthSf:	-E	Exwall		fsol=0.057			7.27 ;
					-W	sb=SouthShade	A:Window	B:Window2	sw=WinSw	6.93 ;
		EastSf:		-E	Exwall		e=EastSf	A=6.59 ;
		(Bed):		-i	InnerWall	i=Liv2Bed			8.74 ;
					-i	InnerWall2	c=0.5				5.0 ;
		(Bed):		-c	Ceil	alc=6.6	alr=2.5	tnxt=1.0	rmp=RMP1	*p	*shd	3.0*4.0 ;
	*
	Bed		Vol=30.0	PCMFurn=(SBPCM,0.158)	rsrnx
		Hor:		-R	Roof	Wsu=1.5	Wsd=1.2	Ndiv=5	PVcap=3000	12.0 ;
		(Living):	-i	InnerWall	i=Liv2Bed ;
					-f	Floor						16.56 ;
	*
*
`

// roomSampleInput は roomSampleText と等価な DTO を手で組み立てたもの。
// テキスト経路とプログラマティック経路が同じ DTO に落ちることの基準値。
func roomSampleInput() *RoomInput {
	return &RoomInput{
		Rooms: []RoomDef{
			{
				Name:                "Living",
				Volume:              Float64Ptr(4.0 * 5.0 * 2.5),
				HeatCapacity:        Float64Ptr(50000),
				MoistCapacity:       Float64Ptr(2.0),
				Alc:                 "4.6",
				FloorSolarRatio:     "FlrSch",
				FurnitureSolarRatio: "0.124",
				MCAP:                "McapSch",
				CM:                  "238.45",
				OTcWeight:           "0.5",
				PrintSurface:        true,
				PrintHeatGain:       true,
				Surfaces: []RoomSurfaceDef{
					{
						ExsLabel: "SouthSf",
						Ble:      RoomBleExternalWall,
						WallName: "Exwall",
						Fsol:     "0.057",
						Area:     Float64Ptr(7.27),
					},
					{
						Ble:        RoomBleWindow,
						SunbrkName: "SouthShade",
						Windows: []RoomWindowRef{
							{Mark: "A", Name: "Window"},
							{Mark: "B", Name: "Window2"},
						},
						WindowSwitchName: "WinSw",
						Area:             Float64Ptr(6.93),
					},
					{
						ExsLabel: "EastSf",
						Ble:      RoomBleExternalWall,
						WallName: "Exwall",
						ExsName:  "EastSf",
						Area:     Float64Ptr(6.59),
					},
					{
						NextRoomLabel: "Bed",
						Ble:           RoomBleInnerWall,
						WallName:      "InnerWall",
						PanelName:     "Liv2Bed",
						Area:          Float64Ptr(8.74),
					},
					{
						Ble:          RoomBleInnerWall,
						WallName:     "InnerWall2",
						NextRoomCoef: Float64Ptr(0.5),
						Area:         Float64Ptr(5.0),
					},
					{
						NextRoomLabel: "Bed",
						Ble:           RoomBleCeil,
						WallName:      "Ceil",
						Alc:           "6.6",
						Alr:           "2.5",
						Tnxt:          Float64Ptr(1.0),
						RmpName:       "RMP1",
						PrintWallTemp: true,
						PrintShadow:   true,
						Area:          Float64Ptr(3.0 * 4.0),
					},
				},
			},
			{
				Name:    "Bed",
				Volume:  Float64Ptr(30.0),
				PCMFurn: &RoomPCMFurn{Name: "SBPCM", Mass: 0.158},
				Rsrnx:   true,
				Surfaces: []RoomSurfaceDef{
					{
						ExsLabel: "Hor",
						Ble:      RoomBleRoof,
						WallName: "Roof",
						Wsu:      Float64Ptr(1.5),
						Wsd:      Float64Ptr(1.2),
						Ndiv:     IntPtr(5),
						PVCap:    Float64Ptr(3000),
						Area:     Float64Ptr(12.0),
					},
					{
						NextRoomLabel: "Living",
						Ble:           RoomBleInnerWall,
						WallName:      "InnerWall",
						PanelName:     "Liv2Bed",
					},
					{
						Ble:      RoomBleInnerFloor,
						WallName: "Floor",
						Area:     Float64Ptr(16.56),
					},
				},
			},
		},
	}
}

// --------------------------------------------------------------------
// 1. parseRoom: トークン列 → DTO
// --------------------------------------------------------------------

func TestParseRoom(t *testing.T) {
	got := parseRoom(roomTokens(t, roomSampleText), false, stderrMsg())

	if diff := cmp.Diff(roomSampleInput(), got); diff != "" {
		t.Errorf("parseRoom() の DTO が期待と異なる (-want +got):\n%s", diff)
	}
}

// 部位ラベル(`<name>:` / `(<name>):`)は書かれた行にだけ現れ、
// DTO の段階では引き継がれない(引き継ぎは buildRoom の担当)。
func TestParseRoom_LabelIsNotCarriedOverInDTO(t *testing.T) {
	in := parseRoom(roomTokens(t, roomSampleText), false, stderrMsg())

	liv := in.Rooms[0].Surfaces
	if liv[0].ExsLabel != "SouthSf" {
		t.Errorf("Living 部位0 の ExsLabel = %q, want \"SouthSf\"", liv[0].ExsLabel)
	}
	if liv[1].ExsLabel != "" {
		t.Errorf("Living 部位1 の ExsLabel = %q, want \"\"(ラベルを書いていない)", liv[1].ExsLabel)
	}
	if liv[4].NextRoomLabel != "" {
		t.Errorf("Living 部位4 の NextRoomLabel = %q, want \"\"", liv[4].NextRoomLabel)
	}

	bed := in.Rooms[1].Surfaces
	if bed[2].NextRoomLabel != "" {
		t.Errorf("Bed 部位2 の NextRoomLabel = %q, want \"\"", bed[2].NextRoomLabel)
	}
}

// 面積は「数値」「`<W>*<H>`」「`A=`」の3通りで書け、DTO ではすべて Area に落ちる。
func TestParseRoom_AreaForms(t *testing.T) {
	in := parseRoom(roomTokens(t, `ROOM
	R	Vol=30
		Hor:	-E	Exwall	15.0 ;
				-E	Exwall	3.0*5.0 ;
				-E	Exwall	A=7.5 ;
	*
*
`), false, stderrMsg())

	want := []float64{15.0, 15.0, 7.5}
	for i, w := range want {
		got := in.Rooms[0].Surfaces[i].Area
		if got == nil || *got != w {
			t.Errorf("部位%d の Area = %v, want %v", i, got, w)
		}
	}
}

// 論理行と部位は 1 対 1。室への設定が独立行に書かれていても、
// 直後の部位行と同じ論理行として扱われる(部位が増えない)。
func TestParseRoom_OneLogicalLinePerSurface(t *testing.T) {
	in := parseRoom(roomTokens(t, roomSampleText), false, stderrMsg())

	if got := len(in.Rooms); got != 2 {
		t.Fatalf("室数 = %d, want 2", got)
	}
	if got := len(in.Rooms[0].Surfaces); got != 6 {
		t.Errorf("Living の部位数 = %d, want 6", got)
	}
	if got := len(in.Rooms[1].Surfaces); got != 3 {
		t.Errorf("Bed の部位数 = %d, want 3", got)
	}
}

// --------------------------------------------------------------------
// 2. buildRoom: 手で組んだ DTO → 内部モデル
// --------------------------------------------------------------------

// buildRoom が手組み DTO からセクション間参照をすべて解決できること。
func TestBuildRoom_ResolvesCrossSectionReferences(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()

	var stdout strings.Builder
	f.Simc.Stdout = &stdout
	buildRoom(liftedRoom(roomSampleInput(), f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)
	out := stdout.String()
	if strings.Contains(out, "<Roomdata>") {
		t.Fatalf("警告が出ている: %q", out)
	}

	if len(Rmvls.Room) != 2 || len(Rmvls.Sd) != 9 {
		t.Fatalf("室数=%d 部位数=%d, want 2 / 9", len(Rmvls.Room), len(Rmvls.Sd))
	}
	liv, bed := Rmvls.Room[0], Rmvls.Room[1]

	// --- EXSRF 名 → Exs の添字 ---
	// ラベル `SouthSf:` は EXSRF 名。`e=` を書かない部位はこれで解決される。
	if got := liv.rsrf[0].exs; got != idxOfExs(f.Exs, "SouthSf") {
		t.Errorf("ラベル `SouthSf:` の exs = %d, want %d", got, idxOfExs(f.Exs, "SouthSf"))
	}
	// 窓(部位1)はラベルを書いていないので `SouthSf:` を引き継ぐ
	if got := liv.rsrf[1].exs; got != idxOfExs(f.Exs, "SouthSf") {
		t.Errorf("引き継ぎラベルの exs = %d, want %d", got, idxOfExs(f.Exs, "SouthSf"))
	}
	if got := liv.rsrf[2].exs; got != idxOfExs(f.Exs, "EastSf") {
		t.Errorf("`e=EastSf` の exs = %d, want %d", got, idxOfExs(f.Exs, "EastSf"))
	}
	if got := bed.rsrf[0].exs; got != idxOfExs(f.Exs, "Hor") {
		t.Errorf("ラベル `Hor:` の exs = %d, want %d", got, idxOfExs(f.Exs, "Hor"))
	}

	// --- SUNBRK 名 → Rmvls.Snbk の添字 ---
	wantSb := -1
	for i, s := range f.Snbk {
		if s.Name == "SouthShade" {
			wantSb = i
		}
	}
	if got := liv.rsrf[1].sb; got != wantSb {
		t.Errorf("`sb=SouthShade` の sb = %d, want %d", got, wantSb)
	}
	if got := liv.rsrf[0].sb; got != -1 {
		t.Errorf("`sb=` を書いていない部位の sb = %d, want -1", got)
	}

	// --- 窓名 → *WINDOW ポインタ ---
	win := liv.rsrf[1]
	if len(win.fnmrk) != 2 || len(win.fnd) != 2 {
		t.Errorf("窓の数 len(fnmrk)=%d len(fnd)=%d, want 2", len(win.fnmrk), len(win.fnd))
	}
	if win.fnd[0] != 0 || win.fnd[1] != 1 {
		t.Errorf("fnd = %v, want [0 1]", win.fnd[:2])
	}
	if win.fnmrk[0] != 'A' || win.fnmrk[1] != 'B' {
		t.Errorf("fnmrk = %q %q, want 'A' 'B'", win.fnmrk[0], win.fnmrk[1])
	}
	if win.window != f.Win[1] {
		t.Errorf("window ポインタが Rmvls.Window[1] を指していない")
	}
	if win.Rwall != f.Win[1].Rwall {
		t.Errorf("Rwall = %v, want %v(最後に一致した窓の値)", win.Rwall, f.Win[1].Rwall)
	}

	// --- 壁体名 → Rmvls.Wall の添字 ---
	if got, want := liv.rsrf[0].wd, idxOfWall(f.Wall, "Exwall"); got != want {
		t.Errorf("壁体 Exwall の wd = %d, want %d", got, want)
	}
	if got, want := liv.rsrf[5].wd, idxOfWall(f.Wall, "Ceil"); got != want {
		t.Errorf("壁体 Ceil の wd = %d, want %d", got, want)
	}
	// 窓は壁体定義を持たない
	if got := win.wd; got != -1 {
		t.Errorf("窓の wd = %d, want -1", got)
	}

	// --- 隣室名 → Rmvls.Room の添字 / *ROOM ---
	if got := liv.rsrf[3].nxrm; got != 1 {
		t.Errorf("`(Bed):` の nxrm = %d, want 1", got)
	}
	if liv.rsrf[3].nextroom != bed {
		t.Errorf("nextroom が Bed を指していない")
	}
	// ラベル引き継ぎで解決される Bed の床
	if got := bed.rsrf[2].nxrm; got != 0 {
		t.Errorf("引き継ぎラベル `(Living):` の nxrm = %d, want 0", got)
	}

	// --- PCM 名 → *PCM ポインタ ---
	if bed.PCM != f.PCM[1] {
		t.Errorf("PCMFurn の PCM ポインタが Rmvls.PCM[1](SBPCM)を指していない")
	}
	if bed.PCMfurnname != "SBPCM" || bed.mPCM != 0.158 {
		t.Errorf("PCMFurn = {%q %v}, want {\"SBPCM\" 0.158}", bed.PCMfurnname, bed.mPCM)
	}

	// --- 窓変更設定名 → Schdl.Scw の添字 ---
	if got := win.fnsw; got != 0 {
		t.Errorf("`sw=WinSw` の fnsw = %d, want 0", got)
	}
}

// スケジュール名は `&Schdl.Val[k]` に解決され、
// **同じスケジュールを参照する項目は同じアドレスを共有する**。
// 数値を直接書いた項目は定数ポインタになる。
func TestBuildRoom_ResolvesScheduleNamesToSharedPointers(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()

	in := roomSampleInput()
	// Bed 側でも同じスケジュールを参照させ、アドレス共有を確認する
	in.Rooms[1].FloorSolarRatio = "FlrSch"
	in.Rooms[1].MCAP = "McapSch"

	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	liv, bed := Rmvls.Room[0], Rmvls.Room[1]

	if liv.flrsr != &f.Schdl.Val[0] {
		t.Errorf("flrsr が &Schdl.Val[0] を指していない")
	}
	if liv.MCAP != &f.Schdl.Val[1] {
		t.Errorf("MCAP が &Schdl.Val[1] を指していない")
	}
	if liv.flrsr != bed.flrsr {
		t.Errorf("同じスケジュール名を参照する 2 室が同じアドレスを共有していない")
	}
	if liv.MCAP != bed.MCAP {
		t.Errorf("同じスケジュール名を参照する MCAP が同じアドレスを共有していない")
	}

	// 数値指定は定数ポインタ(スケジュールとは別アドレス)
	if liv.alc == nil || *liv.alc != 4.6 {
		t.Errorf("alc = %v, want 4.6", liv.alc)
	}
	if liv.CM == nil || *liv.CM != 238.45 {
		t.Errorf("CM = %v, want 238.45", liv.CM)
	}
	if liv.OTsetCwgt == nil || *liv.OTsetCwgt != 0.5 {
		t.Errorf("OTsetCwgt = %v, want 0.5", liv.OTsetCwgt)
	}
	if liv.fsolm == nil || *liv.fsolm != 0.124 {
		t.Errorf("fsolm = %v, want 0.124", liv.fsolm)
	}

	// 部位側の alc= / alr= / fsol=
	ceil := liv.rsrf[5]
	if ceil.alicsch == nil || *ceil.alicsch != 6.6 {
		t.Errorf("部位 alc = %v, want 6.6", ceil.alicsch)
	}
	if ceil.alirsch == nil || *ceil.alirsch != 2.5 {
		t.Errorf("部位 alr = %v, want 2.5", ceil.alirsch)
	}
	south := liv.rsrf[0]
	if south.fsol == nil || *south.fsol != 0.057 {
		t.Errorf("部位 fsol = %v, want 0.057", south.fsol)
	}
	if south.ffix_flg != '*' {
		t.Errorf("fsol= を書いた部位の ffix_flg = %q, want '*'", south.ffix_flg)
	}
	if liv.Nfsolfix != 1 {
		t.Errorf("Nfsolfix = %d, want 1", liv.Nfsolfix)
	}
}

// 既定値・派生量の適用(DTO には出てこないもの)。
func TestBuildRoom_AppliesDefaultsAndDerivedValues(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()
	buildRoom(liftedRoom(roomSampleInput(), f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	liv := Rmvls.Room[0]

	// GRM / MRM は派生量
	if want := Roa*liv.VRM + liv.Mxcap; liv.GRM != want {
		t.Errorf("GRM = %v, want %v", liv.GRM, want)
	}
	if want := Ca*Roa*liv.VRM + liv.Hcap; liv.MRM != want {
		t.Errorf("MRM = %v, want %v", liv.MRM, want)
	}
	// Vol=4.0*5.0*2.5
	if liv.VRM != 50.0 {
		t.Errorf("VRM = %v, want 50.0", liv.VRM)
	}

	// 隣室温度係数の既定値は 1.0、`c=` を書いた部位はその値
	if got := liv.rsrf[3].c; got != 1.0 {
		t.Errorf("`c=` を書かない内壁の c = %v, want 1.0", got)
	}
	if got := liv.rsrf[4].c; got != 0.5 {
		t.Errorf("`c=0.5` の c = %v, want 0.5", got)
	}

	// 形態係数は面積割の近似計算(fij='A')
	if liv.fij != 'A' {
		t.Errorf("fij = %q, want 'A'", liv.fij)
	}
	if len(liv.F) != liv.N*liv.N {
		t.Errorf("len(F) = %d, want %d", len(liv.F), liv.N*liv.N)
	}

	// Ndiv= を書いた部位は Tc が確保される
	roof := Rmvls.Room[1].rsrf[0]
	if roof.Ndiv != 5 || len(roof.Tc) != 5 {
		t.Errorf("Ndiv = %d len(Tc) = %d, want 5 / 5", roof.Ndiv, len(roof.Tc))
	}
	if !roof.PVwallFlg || roof.PVwall.PVcap != 3000 {
		t.Errorf("PVcap= から PVwallFlg/PVcap が設定されていない: %v %v", roof.PVwallFlg, roof.PVwall.PVcap)
	}
	if roof.dblWsu != 1.5 || roof.dblWsd != 1.2 {
		t.Errorf("Wsu/Wsd = %v/%v, want 1.5/1.2", roof.dblWsu, roof.dblWsd)
	}
}

// 共用内壁(`i=` の名前が一致する2部位)が DTO 経由でも対応づけられること。
// 面積を書かなかった側に相手の面積が配られ、両側が mwtype='C' になる。
func TestBuildRoom_SharedInnerWallIsPaired(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()
	buildRoom(liftedRoom(roomSampleInput(), f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	liv := Rmvls.Room[0].rsrf[3] // Living の -i i=Liv2Bed(A=8.74)
	bed := Rmvls.Room[1].rsrf[1] // Bed    の -i i=Liv2Bed(面積なし)

	if liv.mwtype != RMSRFMwType_C || bed.mwtype != RMSRFMwType_C {
		t.Errorf("mwtype = %q / %q, want 'C' / 'C'", liv.mwtype, bed.mwtype)
	}
	if liv.mwside != RMSRFMwSideType_i || bed.mwside != RMSRFMwSideType_M {
		t.Errorf("mwside = %q / %q, want 'i' / 'M'", liv.mwside, bed.mwside)
	}
	if bed.A != liv.A {
		t.Errorf("共用内壁の面積が配られていない: %v != %v", bed.A, liv.A)
	}
	if liv.nxsd != bed || bed.nxsd != liv {
		t.Errorf("共用内壁の相互参照 nxsd が張られていない")
	}
}

// 壁体名を書かない部位には、WALL で部位だけを書いた(壁体名の無い)既定の壁体が
// 部位の種類ごとに割り当てられる(C版 Roomdata の dfwl)。
func TestRoomdata_DefaultWallByKind(t *testing.T) {
	f := newRoomFixture(t)
	catalog := []WallMaterial{
		{Code: "ali", Cond: 9.3, Cro: 0.0},
		{Code: "alo", Cond: 23.0, Cro: 0.0},
		{Code: "GPB", Cond: 0.221, Cro: 830.0},
		{Code: "PWD", Cond: 0.16, Cro: 720.0},
	}
	var walls []*WALL
	dfwl := new(DFWL)
	buildWall(liftedWall(parseWall(dtoSection(t, "WALL", `WALL
	-E:Exwall	GPB-12	PWD-12 ;
	-E	GPB-12 ;
	-R	PWD-12 ;
	-i	GPB-12	GPB-12 ;
	-c	PWD-12	GPB-12 ;
	-f	PWD-24 ;
*
`), stderrMsg()), catalog), nil, &walls, dfwl, f.PCM, stderrMsg())
	if *dfwl != (DFWL{E: 1, R: 2, i: 3, c: 4, f: 5}) {
		t.Fatalf("dfwl = %+v", *dfwl)
	}

	Rmvls := &RMVLS{Wall: walls, Window: f.Win, Snbk: f.Snbk, PCM: f.PCM}
	Roomdata(roomTokens(t, `ROOM
	Living	Vol=50.0
		SouthSf:	-E	10.0 ;
		Hor:		-R	20.0 ;
		(Bed):		-i	5.0 ;
		(Bed):		-c	6.0 ;
		(Bed):		-f	7.0 ;
		SouthSf:	-E	Exwall	3.0 ;
	*
	Bed	Vol=30.0
		(Living):	-i	5.0 ;
	*
*
`), f.Exs, dfwl, Rmvls, f.Schdl, f.Simc)

	liv := Rmvls.Room[0]
	for i, want := range []int{1, 2, 3, 4, 5, 0} {
		if got := liv.rsrf[i].wd; got != want {
			t.Errorf("Living の部位 %d (%c) の壁体番号 = %d, want %d", i, liv.rsrf[i].ble, got, want)
		}
	}
}

// テキスト経路では現状到達できない `Fij`(形態係数の直接入力)も、
// DTO からなら指定できる。
//
// 注意: テキストの `Fij` は、論理行を読み終えた後の位置からトークンを
// 読み進めるため実質的に機能していない(parseRoom はその挙動を維持している)。
// DTO 経路はその制約を受けない。
func TestBuildRoom_FormFactorsFromDTO(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()

	in := &RoomInput{Rooms: []RoomDef{{
		Name:        "R",
		Volume:      Float64Ptr(30),
		FormFactorN: IntPtr(2),
		FormFactors: []float64{0.1, 0.2, 0.3, 0.4},
		Surfaces: []RoomSurfaceDef{
			{ExsLabel: "Hor", Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
			{Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(20)},
		},
	}}}

	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	rm := Rmvls.Room[0]
	if rm.fij != 'F' {
		t.Errorf("fij = %q, want 'F'(形態係数を直接指定)", rm.fij)
	}
	if diff := cmp.Diff([]float64{0.1, 0.2, 0.3, 0.4}, rm.F); diff != "" {
		t.Errorf("F が期待と異なる (-want +got):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 3. 往復の同値性
// --------------------------------------------------------------------

// roomCmpOptions は ROOM / RMSRF まわりの private フィールドを比較可能にする。
func roomCmpOptions() cmp.Option {
	return cmp.AllowUnexported(
		ROOM{}, roomInput{}, roomSchd{}, roomLinks{}, roomState{}, roomSum{},
		roomFurn{}, roomSrfcf{}, roomSolar{}, roomGains{}, roomAircf{}, roomAir{}, roomComfort{},
		RMSRF{}, rmsrfInput{}, rmsrfSchd{}, rmsrfLinks{}, rmsrfState{}, rmsrfSum{},
		rmsrfRadShare{}, rmsrfHtcoef{}, rmsrfExterior{}, rmsrfAbsorbed{},
		rmsrfCoeff{}, rmsrfSurface{}, rmsrfCollector{}, rmsrfDblSkin{},
		WALL{}, WELM{}, WINDOW{}, SNBK{}, PCM{}, PCMPARAM{}, CHARTABLE{},
		MWALL{}, RDPNL{}, rdpnlInput{}, rdpnlLinks{}, rdpnlState{}, rdpnlSum{},
		TRNX{}, RPANEL{}, QDAY{}, SVDAY{}, PVWALL{}, PVWALLCAT{},
		QRM{}, ESTL{}, EDAY{},
	)
}

// .txt をパースして得た DTO と、手で組んだ DTO から、
// 同一の ROOM / RMSRF が得られる。
func TestRoom_TextAndProgrammaticPathsAgree(t *testing.T) {
	// (a) テキスト経路: Roomdata(= parseRoom → buildRoom)
	fText := newRoomFixture(t)
	rmText := fText.newRmvls()
	Roomdata(roomTokens(t, roomSampleText), fText.Exs, fText.dfwl, rmText, fText.Schdl, fText.Simc)

	// (b) プログラマティック経路: 手で組んだ DTO → buildRoom
	fDTO := newRoomFixture(t)
	rmDTO := fDTO.newRmvls()
	buildRoom(liftedRoom(roomSampleInput(), fDTO.Exs), fDTO.Exs, fDTO.dfwl, rmDTO, fDTO.Schdl, fDTO.Simc)

	if diff := cmp.Diff(rmText.Room, rmDTO.Room, roomCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で ROOM が一致しない (-text +dto):\n%s", diff)
	}
	if diff := cmp.Diff(rmText.Sd, rmDTO.Sd, roomCmpOptions()); diff != "" {
		t.Errorf("テキスト経路と DTO 経路で RMSRF が一致しない (-text +dto):\n%s", diff)
	}

	// 念のため中身が空でないことを確認(空同士の一致で通っていないこと)
	if len(rmText.Room) != 2 || len(rmText.Sd) != 9 {
		t.Fatalf("室数=%d 部位数=%d, want 2 / 9", len(rmText.Room), len(rmText.Sd))
	}
}

// DTO は JSON にそのままシリアライズでき、往復しても構築結果が変わらない。
func TestRoomInput_JSONRoundTrip(t *testing.T) {
	orig := parseRoom(roomTokens(t, roomSampleText), false, stderrMsg())

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var back RoomInput
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if diff := cmp.Diff(orig, &back); diff != "" {
		t.Errorf("JSON 往復で DTO が変化した (-before +after):\n%s\nJSON: %s", diff, b)
	}

	// 往復後の DTO からも同じ室が組める
	fA := newRoomFixture(t)
	rmA := fA.newRmvls()
	buildRoom(liftedRoom(orig, fA.Exs), fA.Exs, fA.dfwl, rmA, fA.Schdl, fA.Simc)

	fB := newRoomFixture(t)
	rmB := fB.newRmvls()
	buildRoom(liftedRoom(&back, fB.Exs), fB.Exs, fB.dfwl, rmB, fB.Schdl, fB.Simc)

	if diff := cmp.Diff(rmA.Room, rmB.Room, roomCmpOptions()); diff != "" {
		t.Errorf("JSON 往復前後で ROOM が一致しない (-before +after):\n%s", diff)
	}
}

// --------------------------------------------------------------------
// 4. carry-over の固定
// --------------------------------------------------------------------

// 部位ラベル `<name>:` / `(<name>):` は、書かれた行以降のすべての部位に
// (室をまたいでも)引き継がれる。C版 blrmdata.c の dexsname / dnxrname が
// 室ループの外側のローカル変数であることに対応する。
func TestBuildRoom_LabelCarriesOverAcrossRooms(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()

	// R1 で `EastSf:` を書き、R2 ではラベルを一切書かない。
	// R2 の外壁は R1 のラベルを引き継いで EastSf に解決されるはず。
	in := &RoomInput{Rooms: []RoomDef{
		{
			Name:   "R1",
			Volume: Float64Ptr(30),
			Surfaces: []RoomSurfaceDef{
				{ExsLabel: "EastSf", Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
			},
		},
		{
			Name:   "R2",
			Volume: Float64Ptr(20),
			Surfaces: []RoomSurfaceDef{
				{Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(8)},
			},
		},
	}}

	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	want := idxOfExs(f.Exs, "EastSf")
	if got := Rmvls.Room[1].rsrf[0].exs; got != want {
		t.Errorf("R2 の exs = %d, want %d(R1 のラベルを引き継ぐ)", got, want)
	}
}

// 内壁系(i/c/f)の `r=<隣室名>` は、隣室温度係数 `c=` を書かない限り
// 部位ラベル `(<隣室名>):` の引き継ぎ値で**上書きされる**。
//
// C版 blrmdata.c は `r=` を読んだ時点で Sd->nxrm に採番するので上書きされないが、
// 現行 Go 版は nxrm を -1 のままにするため、後段の
// `if Sd.nxrm == -1 && Sd.c < 0.0 { Sd.nxrmname = dnxrname }` が効いてしまう。
// DTO 化でも挙動を変えていないことを固定する(C版との差異)。
func TestBuildRoom_NextRoomNameIsOverwrittenByLabel(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()

	in := &RoomInput{Rooms: []RoomDef{
		{
			Name: "A", Volume: Float64Ptr(30),
			Surfaces: []RoomSurfaceDef{
				{ExsLabel: "Hor", Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
				// `(C):` ラベル + `r=B` → C版は B、現行 Go 版は C になる
				{NextRoomLabel: "C", Ble: RoomBleInnerWall, WallName: "InnerWall",
					NextRoomName: "B", Area: Float64Ptr(5)},
				// `c=` を与えると上書きされないので `r=B` が生きる
				{Ble: RoomBleInnerWall, WallName: "InnerWall",
					NextRoomName: "B", NextRoomCoef: Float64Ptr(0.5), Area: Float64Ptr(5)},
			},
		},
		{Name: "B", Volume: Float64Ptr(30), Surfaces: []RoomSurfaceDef{
			{Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
		}},
		{Name: "C", Volume: Float64Ptr(30), Surfaces: []RoomSurfaceDef{
			{Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
		}},
	}}

	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	a := Rmvls.Room[0]
	if got := a.rsrf[1].nxrmname; got != "C" {
		t.Errorf("`(C): -i r=B` の nxrmname = %q, want \"C\"(ラベルが r= を上書きする)", got)
	}
	if got := a.rsrf[2].nxrmname; got != "B" {
		t.Errorf("`c=` 付きの `r=B` の nxrmname = %q, want \"B\"", got)
	}
	if got := a.rsrf[2].nxrm; got != 1 {
		t.Errorf("`r=B` の nxrm = %d, want 1", got)
	}
}

// 動的カーテン `if (<条件式>) <窓名>` がテキスト経路・DTO 経路の両方で扱えること。
func TestRoom_DynamicCurtain(t *testing.T) {
	const text = `ROOM
	R	Vol=30
		Hor:	-W	if ( R_Tr > 27 ) Window2	Window	6.0 ;
	*
*
`
	// (1) parse: 条件式と窓名に分解される
	in := parseRoom(roomTokens(t, text), false, stderrMsg())
	sd := in.Rooms[0].Surfaces[0]
	if sd.Curtain == nil {
		t.Fatalf("Curtain が nil")
	}
	// 外側の括弧だけを取り除くので、括弧の内側の空白は残る
	if sd.Curtain.Condition != " R_Tr > 27 " {
		t.Errorf("Condition = %q, want %q", sd.Curtain.Condition, " R_Tr > 27 ")
	}
	if sd.Curtain.WindowName != "Window2" {
		t.Errorf("WindowName = %q, want \"Window2\"", sd.Curtain.WindowName)
	}
	// `if` より前に窓名は無い(構築直後の Rwall は後ろの `Window` のもの)
	if sd.Curtain.WindowsBefore != 0 {
		t.Errorf("WindowsBefore = %d, want 0", sd.Curtain.WindowsBefore)
	}
	// `if` の後ろは読み飛ばされ、続く `Window` が通常の窓として読まれる
	if len(sd.Windows) != 1 || sd.Windows[0].Name != "Window" {
		t.Errorf("Windows = %+v, want [{Name:Window}]", sd.Windows)
	}

	// (2) build: 窓名がポインタに解決される
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()
	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	got := Rmvls.Room[0].rsrf[0]
	if got.Ctlif == nil {
		t.Errorf("Ctlif が確保されていない")
	}
	// 条件式は Building の Condition から lower と同じ書き方で作る(テキストの空白は残らない)
	if got.DynamicCode != "R_Tr > 27" {
		t.Errorf("DynamicCode = %q", got.DynamicCode)
	}
	if got.ifwin != f.Win[1] {
		t.Errorf("ifwin が Window2 を指していない")
	}
	if got.window != f.Win[0] {
		t.Errorf("window が Window を指していない")
	}
	// `if` の後ろに窓名があるので、構築直後の Rwall はその窓のもの(C版と同じ)
	if got.Rwall != f.Win[0].Rwall {
		t.Errorf("Rwall = %v, want %v(後ろに書いた Window の値)", got.Rwall, f.Win[0].Rwall)
	}
}

// `if` を全ての窓名の後ろに書くと、構築直後の Rwall は動的カーテンの窓のものになる。
// C版は窓名・`if` の窓を記述順に読みながら Rwall を上書きするため
// (bdh.es の窓の熱抵抗欄に表れる)。
func TestRoom_DynamicCurtainAfterWindows(t *testing.T) {
	const text = `ROOM
	R	Vol=30
		Hor:	-W	A:Window	B:Window	sw=WinSw	if ( R_Tr > 27 ) Window2	6.0 ;
	*
*
`
	in := parseRoom(roomTokens(t, text), false, stderrMsg())
	sd := in.Rooms[0].Surfaces[0]
	if sd.Curtain == nil || sd.Curtain.WindowsBefore != 2 {
		t.Fatalf("Curtain = %+v, want WindowsBefore=2", sd.Curtain)
	}

	f := newRoomFixture(t)
	Rmvls := f.newRmvls()
	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	got := Rmvls.Room[0].rsrf[0]
	if got.Rwall != f.Win[1].Rwall {
		t.Errorf("Rwall = %v, want %v(最後に書いた if の Window2 の値)", got.Rwall, f.Win[1].Rwall)
	}
	// Sd.window は候補窓の最後のまま(if の窓にはならない)
	if got.window != f.Win[0] {
		t.Errorf("window が Window を指していない")
	}
}

// 室レベルの `*sfe` も室をまたいで引き継がれる。
//
// C版 blrmdata.c は室ごとに sfemark を ' ' に戻すが、現行 Go 版のローカル変数は
// 関数スコープで一度立つと戻らない。DTO 化でも挙動を変えていないことを固定する
// (C版との差異なので、直すときはこのテストも一緒に直すこと)。
func TestBuildRoom_SfeMarkCarriesOverAcrossRooms(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()

	in := &RoomInput{Rooms: []RoomDef{
		{
			Name: "R0", Volume: Float64Ptr(30),
			Surfaces: []RoomSurfaceDef{
				{ExsLabel: "Hor", Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
			},
		},
		{
			Name: "R1", Volume: Float64Ptr(30), PrintSurfaceElements: true,
			Surfaces: []RoomSurfaceDef{
				{Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
			},
		},
		{
			Name: "R2", Volume: Float64Ptr(30),
			Surfaces: []RoomSurfaceDef{
				{Ble: RoomBleExternalWall, WallName: "Exwall", Area: Float64Ptr(10)},
			},
		},
	}}

	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	want := []bool{false, true, true}
	for i, w := range want {
		if got := Rmvls.Room[i].rsrf[0].sfepri; got != w {
			t.Errorf("Room[%d] の sfepri = %v, want %v", i, got, w)
		}
	}
}

// 部位側の `*sfe` は室側の引き継ぎ値で上書きされるため、単独では効かない。
// (C版は部位側が勝つ。挙動を変えていないことの固定であり、C版との差異でもある)
func TestBuildRoom_SurfaceSfeIsOverwrittenByRoomMark(t *testing.T) {
	f := newRoomFixture(t)
	Rmvls := f.newRmvls()

	in := &RoomInput{Rooms: []RoomDef{{
		Name: "R", Volume: Float64Ptr(30),
		Surfaces: []RoomSurfaceDef{
			{ExsLabel: "Hor", Ble: RoomBleExternalWall, WallName: "Exwall",
				Area: Float64Ptr(10), PrintSurfaceElements: true},
		},
	}}}

	buildRoom(liftedRoom(in, f.Exs), f.Exs, f.dfwl, Rmvls, f.Schdl, f.Simc)

	if Rmvls.Room[0].rsrf[0].sfepri {
		t.Errorf("部位側 `*sfe` が単独で効いてしまっている(室側 `*sfe` で上書きされるはず)")
	}
}

// --------------------------------------------------------------------
// ヘルパ
// --------------------------------------------------------------------

func idxOfExs(exs []*EXSF, name string) int {
	for i, e := range exs {
		if e.Name == name {
			return i
		}
	}
	return -1
}

func idxOfWall(wall []*WALL, name string) int {
	for i, w := range wall {
		if w.name == name {
			return i
		}
	}
	return -1
}
