package eeslism

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// exprBaseInput は値・式の欄の検査の基準入力(正常に計算できる)。室の alc・VENT・RESI・APPL・
// 外表面の alo・BOI の Qo・経路の流量・温調弁・カーテンの条件式に名前を書いている。
const exprBaseInput = `TITLE
	expr names ;

GDAT
	FILE w=tokyo_3column_SI.has ;
	RUN (1/1) 1/1-1/1 ;
	PRINT 1/1-1/1 *wd ;
*

SCHTB
	%s -v VentSchedule 001-(1.0)-2400 ;
	%s -v FlowSch 001-(0.015)-2400 ;
	%s -v QoSch 001-(5000)-2400 ;
	%s -v Tdhw 000-(40.0)-2400 ;
	%s -v Tbo  000-(60.0)-2400 ;
	%s -v Xinit 000-(0.5)-2400 ;
*

EXSRF
	r=0.2 ;
	south a=0.0 ;
	north a=180.0 alo=25 ;
	east  a=90.0 ;
	west  a=270.0 ;
	Hor ;
	earth Z=1.5 ;
*

WALL
	-E:ExtWall  RC-150 FPS-50 GPB-12 ;
	-R:Roof     FPS-100 GPB-12 ;
	-F:Floor    GPB-12 FPS-100 RC-150 ;
*

WINDOW
	SouthWindow  t=0.65 B=0.15 R=0.50 ;
	Blind  t=0.3 B=0.15 R=0.50 ;
*

ROOM
	TestRoom  Vol=100.0
		*s
		alc=4.6

		south: -E 15.5 ;
			-W SouthWindow if (TestRoom_Tr > 27) Blind 4.5 ;
		north: -E fsol=0.1 20.0 ;
		east:  -E 12.5 ;
		west:  -W SouthWindow if (south_Iw > 100) Blind 2.0 ;
			-E 10.5 ;

		Hor:   -R 40.0 ;
		earth: -F 40.0 ;
	*
*

VENT
	TestRoom  Vent=(0.03,VentSchedule) ;
*

RESI
	TestRoom  H=(2,VentSchedule,3) ;
*

APPL
	TestRoom  L=(100,x,VentSchedule) ;
*

EQPCAT
	BOI testboi Qo=QoSch ;
	PIPE pipecat Ko=0.5 ;
*

SYSCMP
	Boiler1 -c testboi ;
	HotPipe -c pipecat -L 5 -env Ta ;
	ColdPipe -c pipecat -L 5 -env Ta ;
	OutPipe -c pipecat -L 5 -env Ta ;
	(HotValv ColdValv) -type VT ;
	MixPoint -type C -Nin 2 ;
	BranchPt -type B -Nout 1 ;
	CW_Hot -type FLI -V t=Twsup * ;
	CW_Cold -type FLI -V t=Twsup * ;
*

SYSPTH
	DHWPath -sys D -f W
		> CW_Hot HotPipe Boiler1 HotValv MixPoint >
		> CW_Cold ColdPipe ColdValv MixPoint >
		> (FlowSch) MixPoint OutPipe BranchPt > ;
*

CONTL
	DHWPath=ON ;
	TVALV HotValv -init 0.5 -Tout Tdhw ;
	LOAD:H Boiler1_Tout=Tbo ;
*

END
`

func parseExprInput(t *testing.T, input string) *Building {
	t.Helper()
	b, err := ParseBuilding(strings.NewReader(input), EntryOptions{CatalogFS: fuzzCatalog(t), Name: "expr.txt"})
	if err != nil {
		t.Fatalf("ParseBuilding: %v", err)
	}
	return b
}

func validationKeys(t *testing.T, b *Building) []string {
	t.Helper()
	err := b.Validate()
	if err == nil {
		return nil
	}
	var ves ValidationErrors
	if !errors.As(err, &ves) {
		t.Fatalf("Validate returned %T", err)
	}
	var keys []string
	for _, ve := range ves {
		keys = append(keys, ve.Path+" "+ve.Code)
	}
	return keys
}

func replaceOnce(t *testing.T, s, old, new string) string {
	t.Helper()
	if !strings.Contains(s, old) {
		t.Fatalf("%q not in input", old)
	}
	return strings.Replace(s, old, new, 1)
}

// TestBuilding_ValidateExprNames は値・式の欄に書いた名前の検査(building_validate_expr.go)を確かめる。
// 未定義の名前は dangling-ref、数値・設定値スケジュール・欄ごとに C 版が引く表(気象変数・要素の
// 変数・VCFILE の変数)の名前は通す。
func TestBuilding_ValidateExprNames(t *testing.T) {
	if keys := validationKeys(t, parseExprInput(t, exprBaseInput)); keys != nil {
		t.Fatalf("base input: %v", keys)
	}
	cases := []struct {
		name     string
		old, new string
		want     string // 空なら問題なし
	}{
		// ValueRef: 設定値スケジュール → 数値 → VCFILE の変数(envptr。気象変数・要素は引けない)
		{"room alc undefined", "alc=4.6", "alc=Undef", "rooms[TestRoom].alc.expr dangling-ref"},
		{"room alc weather", "alc=4.6", "alc=Ta", "rooms[TestRoom].alc.expr dangling-ref"},
		{"room alc element", "alc=4.6", "alc=Boiler1_Twout", "rooms[TestRoom].alc.expr dangling-ref"},
		{"room alc schedule", "alc=4.6", "alc=VentSchedule", ""},
		{"room alc number", "alc=4.6", "alc=+4.6e0", ""},
		{"room flrsr", "alc=4.6", "flrsr=Undef", "rooms[TestRoom].floorSolarRatio.expr dangling-ref"},
		{"room fsolm", "alc=4.6", "fsolm=Undef", "rooms[TestRoom].furnitureSolarRatio.expr dangling-ref"},
		{"room MCAP", "alc=4.6", "MCAP=Undef CM=3", "rooms[TestRoom].mcap.expr dangling-ref"},
		{"room CM", "alc=4.6", "CM=Undef", "rooms[TestRoom].cm.expr dangling-ref"},
		{"room OTc", "alc=4.6", "OTc=Undef", "rooms[TestRoom].otcWeight.expr dangling-ref"},
		{"surface fsol", "fsol=0.1", "fsol=Undef", "rooms[TestRoom].surfaces[2].fsol.expr dangling-ref"},
		{"surface alc", "fsol=0.1", "alc=Undef", "rooms[TestRoom].surfaces[2].alc.expr dangling-ref"},
		{"surface alr", "fsol=0.1", "alr=Undef", "rooms[TestRoom].surfaces[2].alr.expr dangling-ref"},
		{"vent", "Vent=(0.03,VentSchedule)", "Vent=(0.03,Undef)", "rooms[TestRoom].ventilation.outdoor.schedule.expr dangling-ref"},
		{"vent number", "Vent=(0.03,VentSchedule)", "Vent=(0.03,0.5)", ""},
		{"resi occupancy", "H=(2,VentSchedule,3)", "H=(2,Undef,3)", "rooms[TestRoom].occupants.human.occupancy.expr dangling-ref"},
		{"resi work level", "H=(2,VentSchedule,3)", "H=(2,VentSchedule,Work)", "rooms[TestRoom].occupants.human.workLevel.expr dangling-ref"},
		{"appl light", "L=(100,x,VentSchedule)", "L=(100,x,Undef)", "rooms[TestRoom].appliances.light.schedule.expr dangling-ref"},
		{"exterior alo", "alo=25", "alo=Undef", "exteriorSurfaces[north].alo.ref.expr dangling-ref"},
		{"exterior alo schedule", "alo=25", "alo=QoSch", ""},
		{"boiler Qo", "Qo=QoSch", "Qo=Undef", "boilers[testboi].rating.expr dangling-ref"},
		{"boiler Qo number", "Qo=QoSch", "Qo=5000", ""},
		// 経路の流量・温調弁: 設定値スケジュール → envptr(数値・気象変数・要素の変数)
		{"flow undefined", "(FlowSch)", "(Undef)", "systemPaths[DHWPath].branches[2].flow.ref.element dangling-ref"},
		{"flow weather", "(FlowSch)", "(Ta)", ""},
		// 要素の変数名(Twout)そのものは検査しない(機種ごとの表。build が経路を読む時点では引けず警告だけで続行する)
		{"flow element", "(FlowSch)", "(Boiler1_Twout)", ""},
		{"env undefined", "-env Ta", "-env Undef", "components[HotPipe].env.element dangling-ref"},
		{"flow number", "(FlowSch)", "(0.02)", ""},
		{"valve tout undefined", "-Tout Tdhw", "-Tout Nobody_Tout", "controls[1].valve.tout.element dangling-ref"},
		{"valve tout element", "-Tout Tdhw", "-Tout Boiler1_Twout", ""},
		{"valve tout number", "-Tout Tdhw", "-Tout 45", ""},
		{"valve init undefined", "-init 0.5", "-init Undef", "controls[1].valve.init.element dangling-ref"},
		// カーテンの条件式: ctlvptr(スケジュール・切替・気象・外表面・経路・要素)
		{"curtain undefined", "if (TestRoom_Tr > 27)", "if (Nobody_Tr > 27)", "rooms[TestRoom].surfaces[1].curtain.condition.left.element dangling-ref"},
		{"curtain right undefined", "if (TestRoom_Tr > 27)", "if (TestRoom_Tr > Undef)", "rooms[TestRoom].surfaces[1].curtain.condition.right.element dangling-ref"},
		{"curtain right schedule", "if (TestRoom_Tr > 27)", "if (TestRoom_Tr > VentSchedule)", ""},
		{"curtain weather", "if (TestRoom_Tr > 27)", "if (Ta > 27)", ""},
		{"curtain path", "if (TestRoom_Tr > 27)", "if (DHWPath_control == ON)", ""},
		{"curtain op", "if (TestRoom_Tr > 27)", "if (TestRoom_Tr => 27)", "rooms[TestRoom].surfaces[1].curtain.condition.op range"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := parseExprInput(t, replaceOnce(t, exprBaseInput, tc.old, tc.new))
			keys := validationKeys(t, b)
			if tc.want == "" {
				if keys != nil {
					t.Errorf("unexpected problems: %v", keys)
				}
				return
			}
			found := false
			for _, k := range keys {
				found = found || k == tc.want
			}
			if !found {
				t.Errorf("want %q in %v", tc.want, keys)
			}
			// 位置は問題の要素を書いた行(Pos > 0)
			var ves ValidationErrors
			errors.As(b.Validate(), &ves)
			for _, ve := range ves {
				if ve.Path+" "+ve.Code == tc.want && ve.Pos == 0 {
					t.Errorf("%s: Pos = 0", tc.want)
				}
			}
		})
	}

	// プログラムで組んだ Building: Expr に要素・スケジュールの名前を書くと改名に追随しないので ambiguous-ref、
	// 未定義の名前は dangling-ref。
	prog := []struct {
		name string
		edit func(b *Building)
		want string
	}{
		{"flow expr element", func(b *Building) {
			b.SystemPaths.At(0).Branches[2].Flow.Ref = &VarRef{Expr: "Boiler1_Twout"}
		}, "systemPaths[DHWPath].branches[2].flow.ref.expr ambiguous-ref"},
		{"flow expr undefined", func(b *Building) {
			b.SystemPaths.At(0).Branches[2].Flow.Ref = &VarRef{Expr: "Nobody_G"}
		}, "systemPaths[DHWPath].branches[2].flow.ref.expr dangling-ref"},
		{"flow empty", func(b *Building) {
			b.SystemPaths.At(0).Branches[2].Flow.Ref = &VarRef{}
		}, "systemPaths[DHWPath].branches[2].flow.ref required"},
		{"curtain expr room", func(b *Building) {
			b.Rooms.At(0).Surfaces[1].Curtain.Condition.Left = VarRef{Expr: "TestRoom_Tr"}
		}, "rooms[TestRoom].surfaces[1].curtain.condition.left.expr ambiguous-ref"},
		{"curtain expr schedule on right", func(b *Building) {
			b.Rooms.At(0).Surfaces[1].Curtain.Condition.Right = VarRef{Expr: "VentSchedule"}
		}, "rooms[TestRoom].surfaces[1].curtain.condition.right.expr ambiguous-ref"},
		{"curtain empty", func(b *Building) {
			b.Rooms.At(0).Surfaces[1].Curtain.Condition = Condition{}
		}, "rooms[TestRoom].surfaces[1].curtain.condition required"},
		{"room expr undefined", func(b *Building) {
			b.Rooms.At(0).Alc = ExprValue("Undef")
		}, "rooms[TestRoom].alc.expr dangling-ref"},
	}
	for _, tc := range prog {
		t.Run(tc.name, func(t *testing.T) {
			b := parseExprInput(t, exprBaseInput)
			tc.edit(b)
			keys := validationKeys(t, b)
			found := false
			for _, k := range keys {
				found = found || k == tc.want
			}
			if !found {
				t.Errorf("want %q in %v", tc.want, keys)
			}
		})
	}
}

// TestBuilding_ExprRenameFollows は、経路の流量・温調弁の -init/-Tout・カーテンの条件式に書いた名前が
// 参照(VarRef)になっていて、参照先(スケジュール・要素・室・外表面)を改名すると Format の名前が
// 追随することを確かめる。
func TestBuilding_ExprRenameFollows(t *testing.T) {
	input := replaceOnce(t, exprBaseInput, "-init 0.5 -Tout Tdhw", "-init Xinit -Tout Boiler1_Twout")
	b := parseExprInput(t, input)

	// lift が参照に解決していること
	br := b.SystemPaths.At(0).Branches[2]
	if br.Flow.Ref.Schedule == "" {
		t.Fatalf("flow ref = %+v, want schedule", *br.Flow.Ref)
	}
	v := b.Controls.At(1).Valve
	if v.Init.Schedule == "" || v.Tout.Element == "" || v.Tout.Var != "Twout" {
		t.Fatalf("valve = init %+v tout %+v", *v.Init, *v.Tout)
	}
	c1 := b.Rooms.At(0).Surfaces[1].Curtain.Condition
	if c1.Left.Element != ElementID(b.Rooms.At(0).ID) || c1.Left.Var != "Tr" || c1.Op != ">" || c1.Right.Expr != "27" {
		t.Fatalf("curtain condition = %+v", c1)
	}
	c2 := b.Rooms.At(0).Surfaces[4].Curtain.Condition
	if c2.Left.Exterior == "" || c2.Left.Var != "Iw" {
		t.Fatalf("curtain condition = %+v", c2)
	}

	b.DaySchedules.ByName("FlowSch").Name = "FlowRate"
	b.DaySchedules.ByName("Xinit").Name = "ValveInit"
	b.Components.ByName("Boiler1").Name = "MainBoiler"
	b.Rooms.ByName("TestRoom").Name = "Living"
	b.ExteriorSurfaces.ByName("south").Name = "South"
	if err := b.Validate(); err != nil {
		t.Fatalf("Validate after rename: %v", err)
	}
	var buf bytes.Buffer
	if err := b.Format(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"(FlowRate)", "-init ValveInit", "-Tout MainBoiler_Twout", "if (Living_Tr > 27)", "if (South_Iw > 100)"} {
		if !strings.Contains(out, want) {
			t.Errorf("Format output lacks %q:\n%s", want, out)
		}
	}
	for _, old := range []string{"FlowSch", "Xinit", "Boiler1", "TestRoom", "south_Iw"} {
		if strings.Contains(out, old) {
			t.Errorf("Format output still has %q", old)
		}
	}
	// 書いたテキストを読み直しても問題が無く、同じ形
	b2 := parseExprInput(t, out)
	if keys := validationKeys(t, b2); keys != nil {
		t.Errorf("reparsed: %v", keys)
	}
	var buf2 bytes.Buffer
	if err := b2.Format(&buf2); err != nil {
		t.Fatal(err)
	}
	if buf2.String() != out {
		t.Errorf("Format → ParseBuilding → Format is not a fixpoint")
	}

	// 参照されている要素は削除できない(経路の流量・温調弁・カーテンからの参照も数える)
	if err := b.DaySchedules.Remove(b.DaySchedules.ByName("FlowRate").ID); err == nil {
		t.Error("Remove of a schedule referenced by a flow succeeded")
	}
}

// TestBuilding_ValidateExprNoFalsePositive は、C 版が計算する入力(比較テストの全入力と
// ファジングのシード)で値・式の欄の検査が問題を報告しないことを確かめる。
func TestBuilding_ValidateExprNoFalsePositive(t *testing.T) {
	n := 0
	for _, rel := range buildingAllCases(t) {
		b, err := liftInputDocument(parseCaseDocument(t, rel))
		if err != nil {
			t.Errorf("%s: lift: %v", rel, err)
			continue
		}
		if err := b.Validate(); err != nil {
			t.Errorf("%s: Validate:\n%v", rel, err)
		}
		n++
	}
	ents, err := os.ReadDir(fuzzSeedDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		data, err := os.ReadFile(filepath.Join(fuzzSeedDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		b, err := ParseBuilding(bytes.NewReader(data), EntryOptions{CatalogFS: fuzzCatalog(t), Name: e.Name()})
		if err != nil {
			t.Errorf("seed %s: %v", e.Name(), err)
			continue
		}
		if err := b.Validate(); err != nil {
			t.Errorf("seed %s: Validate:\n%v", e.Name(), err)
		}
		n++
	}
	t.Logf("%d inputs: no problems", n)
}
