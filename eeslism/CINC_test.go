
package eeslism

import (
	"math"
	"testing"
)

func TestCINC(t *testing.T) {
	// Test case 1: Sun is directly in front of the surface
	op1 := &P_MENN{wa: 0, wb: 90}
	ls1, ms1, ns1 := 0.0, 1.0, 0.0
	var co1 float64
	CINC(op1, ls1, ms1, ns1, &co1)
	if math.Abs(co1 - (-1.0)) > 1e-9 {
		t.Errorf("Test Case 1 Failed: Expected co to be -1.0, but got %f", co1)
	}

	// Test case 2: Sun is parallel to the surface
	// C版の M_pai (3.14159265) は円周率より僅かに小さいため cos(90°) は厳密な 0 にならず
	// 約 1.8e-9 残る。期待値は C版と同じ角度変換で求める。
	op2 := &P_MENN{wa: 90, wb: 90}
	ls2, ms2, ns2 := 0.0, 1.0, 0.0
	var co2 float64
	CINC(op2, ls2, ms2, ns2, &co2)
	want2 := -math.Sin(90*M_pai/180.0) * math.Cos(90*M_pai/180.0)
	if math.Abs(co2-want2) > 1e-15 || math.Abs(co2) > 1e-8 {
		t.Errorf("Test Case 2 Failed: Expected co to be %g, but got %g", want2, co2)
	}

	// Test case 3: Sun is at a 45-degree angle
	op3 := &P_MENN{wa: 45, wb: 90}
	ls3, ms3, ns3 := 0.0, 1.0, 0.0
	var co3 float64
	CINC(op3, ls3, ms3, ns3, &co3)
	// M_pai では sin(45°) と cos(45°) が一致しないので、CINC の式どおり Ws 成分で求める
	want3 := -math.Sin(90*M_pai/180.0) * math.Cos(45*M_pai/180.0)
	if math.Abs(co3-want3) > 1e-15 {
		t.Errorf("Test Case 3 Failed: Expected co to be %.17g, but got %.17g", want3, co3)
	}
}
