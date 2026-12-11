
package eeslism

import (
	"os"
	"testing"
)

func TestRoomelm(t *testing.T) {
	// Setup
	room1 := &ROOM{
		roomLinks: roomLinks{
			achr:  []*ACHIR{{room: &ROOM{roomLinks: roomLinks{cmp: &COMPNT{Elouts: []*ELOUT{{}, {}}}}}}},
			trnx:  []*TRNX{{nextroom: &ROOM{roomLinks: roomLinks{cmp: &COMPNT{Elouts: []*ELOUT{{}}}}}}},
			rmpnl: []*RPANEL{{
				pnl: &RDPNL{
					rdpnlLinks: rdpnlLinks{
						cmp: &COMPNT{
							Elins: []*ELIN{{Upo: &ELOUT{}}},
						},
					},
				},
			}},
			cmp: &COMPNT{
				Elins:  []*ELIN{{}, {}, {}, {}},
				Elouts: []*ELOUT{{Elins: make([]*ELIN, 2)}},
			},
		},
	}
	Room := []*ROOM{room1}
	_Rdpnl := []*RDPNL{}

	// Execute
	Roomelm(Room, _Rdpnl)

	// Verify (simple check)
	if Room[0].cmp.Elins[0].Upo == nil {
		t.Errorf("Roomelm failed: Upo should be assigned")
	}
}

func TestRoomvar(t *testing.T) {
	// Setup
	room1 := &ROOM{
		roomState: roomState{
			roomAircf: roomAircf{
				RMt:   10.0,
				RMC:   20.0,
				RMx:   30.0,
				RMXC:  40.0,
				ARN:   []float64{0.5},
				RMP:   []float64{0.2},
			},
		},
		roomLinks: roomLinks{
			achr:  []*ACHIR{{Gvr: 1.0}},
			trnx:  make([]*TRNX, 1),
			rmpnl: make([]*RPANEL, 1),
			cmp: &COMPNT{
				Elins: []*ELIN{
					{Lpath: &PLIST{G: 2.0}},
					{Lpath: &PLIST{G: 2.0}},
					{Lpath: &PLIST{G: 2.0}},
					{Lpath: &PLIST{G: 2.0}},
					{Lpath: &PLIST{G: 2.0}},
				},
				Elouts: []*ELOUT{
					{Coeffin: make([]float64, 4)},
					{
						Coeffin: make([]float64, 2),
						Elins: []*ELIN{
							{Lpath: &PLIST{G: 2.0}},
							{Lpath: &PLIST{G: 2.0}},
						},
					},
				},
			},
		},
		roomInput: roomInput{
			Nasup: 1,
		},
	}
	Room := []*ROOM{room1}
	_Rdpnl := []*RDPNL{}

	// Execute
	Roomvar(Room, _Rdpnl, os.Stderr)

	// Verify
	elout0 := Room[0].cmp.Elouts[0]
	if elout0.Coeffo == 0 {
		t.Errorf("Roomvar failed: Coeffo should not be zero")
	}
	elout1 := Room[0].cmp.Elouts[1]
	if elout1.Coeffo == 0 {
		t.Errorf("Roomvar failed: Coeffo should not be zero")
	}
}
