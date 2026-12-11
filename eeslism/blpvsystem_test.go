package eeslism

import (
	"testing"
)

// newPVTestSurface は FNTPV / CalcPowerOutput 検証用の RMSRF と EXSFS を組み立てる。
// alo は EXSF.Alo が *float64 のため呼び出し側で確保した値を渡す。
func newPVTestSurface(alo *float64) (*RMSRF, *EXSFS) {
	wall := &WALL{
		tra: 0.8,
	}
	wall.PVwallcat.Ap = 10.0
	wall.PVwallcat.Kcoloff = 20.0
	wall.PVwallcat.Apmax = -0.41
	wall.PVwallcat.KHD = 1.0
	wall.PVwallcat.KPD = 0.95
	wall.PVwallcat.KPM = 0.94
	wall.PVwallcat.KPA = 0.97
	wall.PVwallcat.EffINO = 0.9
	PVwallPreCalc(&wall.PVwallcat)

	sd := &RMSRF{
		rmsrfLinks: rmsrfLinks{
			mw:    &MWALL{wall: wall},
			exs:   0,
		},
		rmsrfState: rmsrfState{
			rmsrfCollector: rmsrfCollector{
				Iwall: 500.0,
				Tf:    28.0,
				oldTx: 30.0,
			},
		},
		rmsrfInput: rmsrfInput{
			A:     10.0,
		},
	}
	sd.PVwall.Eff = 0.1

	exsfs := &EXSFS{
		Exs: []*EXSF{{Alo: alo}},
	}
	return sd, exsfs
}

// TestFNTPV は太陽電池温度計算の 2 分岐（集熱ファン運転時 / 停止時）と
// 日射ゼロなどの境界条件を、C 版 blpvsystem.c の式に基づく手計算値と突き合わせる。
func TestFNTPV(t *testing.T) {
	const tol = 1e-4

	t.Run("fan off (rpnl=nil): Kcoloff/oldTx branch", func(t *testing.T) {
		alo := 23.0
		sd, exsfs := newPVTestSurface(&alo)
		wd := &WDAT{T: 25.0}
		// Ipv = (0.8-0.1)*500 = 350
		// TPV = (20*30 + 23*25 + 350)/(20+23) = 1525/43
		want := 1525.0 / 43.0
		got := FNTPV(sd, wd, exsfs)
		if !floatApproxEqual(got, want, tol) {
			t.Errorf("TPV = %.7f, want %.7f", got, want)
		}
	})

	t.Run("fan on (rpnl.cG>0): Ap/Tf branch", func(t *testing.T) {
		alo := 23.0
		sd, exsfs := newPVTestSurface(&alo)
		sd.rpnl = &RDPNL{rdpnlState: rdpnlState{cG: 100.0}}
		wd := &WDAT{T: 25.0}
		// TPV = (10*28 + 23*25 + 350)/(10+23) = 1205/33
		want := 1205.0 / 33.0
		got := FNTPV(sd, wd, exsfs)
		if !floatApproxEqual(got, want, tol) {
			t.Errorf("TPV = %.7f, want %.7f", got, want)
		}
	})

	t.Run("rpnl!=nil but cG=0 falls back to fan-off branch", func(t *testing.T) {
		alo := 23.0
		sd, exsfs := newPVTestSurface(&alo)
		sd.rpnl = &RDPNL{rdpnlState: rdpnlState{cG: 0.0}}
		wd := &WDAT{T: 25.0}
		// cG が正でないため Kcoloff/oldTx 分岐となり fan-off と同値
		want := 1525.0 / 43.0
		got := FNTPV(sd, wd, exsfs)
		if !floatApproxEqual(got, want, tol) {
			t.Errorf("TPV = %.7f, want %.7f", got, want)
		}
	})

	t.Run("zero irradiance: TPV is weighted mean of oldTx and air temp", func(t *testing.T) {
		alo := 23.0
		sd, exsfs := newPVTestSurface(&alo)
		sd.Iwall = 0.0
		wd := &WDAT{T: 25.0}
		// Ipv=0 -> TPV = (20*30 + 23*25)/43 = 1175/43
		want := 1175.0 / 43.0
		got := FNTPV(sd, wd, exsfs)
		if !floatApproxEqual(got, want, tol) {
			t.Errorf("TPV = %.7f, want %.7f", got, want)
		}
		// 物理的に oldTx(30) と T(25) の間に収まること
		if got < 25.0 || got > 30.0 {
			t.Errorf("TPV = %.4f, want within [25, 30] under zero irradiance", got)
		}
	})
}

// TestCalcPowerOutput は発電量計算の主要経路・境界・スキップ条件を検証する。
func TestCalcPowerOutput(t *testing.T) {
	t.Run("nominal fan-off case matches hand computation", func(t *testing.T) {
		alo := 23.0
		sd, exsfs := newPVTestSurface(&alo)
		sd.PVwallFlg = true
		sd.Iwall = 800.0
		sd.oldTx = 40.0
		sd.mw.wall.tra = 0.85
		sd.PVwall.Eff = 0.1
		sd.PVwall.PVcap = 5000.0
		wd := &WDAT{T: 30.0}

		CalcPowerOutput([]*RMSRF{sd}, wd, exsfs)

		// Ipv = (0.85-0.1)*800 = 600
		// TPV = (20*40 + 23*30 + 600)/43 = 2090/43 = 48.6046512
		// KPT = 1 + (-0.41)*(TPV-25)/100 = 0.9032209
		// KConst = 1.0*0.95*0.94*0.97*0.9 = 0.779589
		// KTotal = 0.779589*KPT = 0.7041411
		// Power = 5000*KTotal*800/1000 = 2816.5644
		// Eff = Power/(800*10) = 0.3520706
		if !floatApproxEqual(sd.PVwall.TPV, 48.6046512, 1e-3) {
			t.Errorf("TPV = %.7f, want ~48.6046512", sd.PVwall.TPV)
		}
		if !floatApproxEqual(sd.PVwall.KPT, 0.9032209, 1e-4) {
			t.Errorf("KPT = %.7f, want ~0.9032209", sd.PVwall.KPT)
		}
		if !floatApproxEqual(sd.PVwall.KTotal, 0.7041411, 1e-4) {
			t.Errorf("KTotal = %.7f, want ~0.7041411", sd.PVwall.KTotal)
		}
		if !floatApproxEqual(sd.PVwall.Power, 2816.5644, 0.5) {
			t.Errorf("Power = %.4f, want ~2816.5644", sd.PVwall.Power)
		}
		if !floatApproxEqual(sd.PVwall.Eff, 0.3520706, 1e-4) {
			t.Errorf("Eff = %.7f, want ~0.3520706", sd.PVwall.Eff)
		}
	})

	t.Run("zero irradiance yields zero power and zero efficiency", func(t *testing.T) {
		alo := 23.0
		sd, exsfs := newPVTestSurface(&alo)
		sd.PVwallFlg = true
		sd.Iwall = 0.0
		sd.PVwall.PVcap = 5000.0
		wd := &WDAT{T: 30.0}

		CalcPowerOutput([]*RMSRF{sd}, wd, exsfs)

		if sd.PVwall.Power != 0.0 {
			t.Errorf("Power = %.4f, want 0 under zero irradiance", sd.PVwall.Power)
		}
		if sd.PVwall.Eff != 0.0 {
			t.Errorf("Eff = %.7f, want 0 under zero irradiance", sd.PVwall.Eff)
		}
	})

	t.Run("power is clamped to zero when temperature correction goes negative", func(t *testing.T) {
		// 極端な日射でモジュール温度を非現実的に高くし KTotal を負に落とす。
		// このとき Power = max(..., 0) のクランプが効いて 0 になることを確認する。
		alo := 23.0
		sd, exsfs := newPVTestSurface(&alo)
		sd.PVwallFlg = true
		sd.Iwall = 100000.0
		sd.oldTx = 40.0
		sd.mw.wall.tra = 0.9
		sd.PVwall.Eff = 0.0
		sd.PVwall.PVcap = 5000.0
		wd := &WDAT{T: 30.0}

		CalcPowerOutput([]*RMSRF{sd}, wd, exsfs)

		if sd.PVwall.KTotal >= 0.0 {
			t.Fatalf("test setup invalid: KTotal = %.4f, expected negative", sd.PVwall.KTotal)
		}
		if sd.PVwall.Power != 0.0 {
			t.Errorf("Power = %.4f, want 0 (clamped)", sd.PVwall.Power)
		}
	})

	t.Run("skips surfaces without PV flag or without wall", func(t *testing.T) {
		alo := 23.0

		pv, exsfs := newPVTestSurface(&alo)
		pv.PVwallFlg = true
		pv.Iwall = 800.0
		pv.PVwall.PVcap = 5000.0

		noPV, _ := newPVTestSurface(&alo)
		noPV.PVwallFlg = false
		noPV.PVwall.Power = -999.0 // センチネル。スキップされれば不変。

		noWall := &RMSRF{rmsrfLinks: rmsrfLinks{mw: nil}, rmsrfInput: rmsrfInput{PVwallFlg: true}}
		noWall.PVwall.Power = -999.0

		wd := &WDAT{T: 30.0}
		CalcPowerOutput([]*RMSRF{pv, noPV, noWall}, wd, exsfs)

		if pv.PVwall.Power <= 0.0 {
			t.Errorf("PV surface Power = %.4f, want > 0", pv.PVwall.Power)
		}
		if noPV.PVwall.Power != -999.0 {
			t.Errorf("non-PV surface Power = %.4f, want unchanged (-999)", noPV.PVwall.Power)
		}
		if noWall.PVwall.Power != -999.0 {
			t.Errorf("wall-less surface Power = %.4f, want unchanged (-999)", noWall.PVwall.Power)
		}
	})
}

func TestPVWALLCAT(t *testing.T) {
	// Test PVWALLCAT structure
	pvcat := &PVWALLCAT{
		KHD:     0.97,
		KPD:     0.99,
		KPM:     0.94,
		KPA:     0.97,
		EffINO:  0.95,
		Apmax:   -0.004,
		Ap:      20.0,
		Rcoloff: 0.04,
		Kcoloff: 25.0,
	}

	// Verify initialization
	if pvcat.KHD != 0.97 {
		t.Errorf("KHD = %f, want 0.97", pvcat.KHD)
	}
	if pvcat.EffINO != 0.95 {
		t.Errorf("EffINO = %f, want 0.95", pvcat.EffINO)
	}
	if pvcat.Apmax != -0.004 {
		t.Errorf("Apmax = %f, want -0.004", pvcat.Apmax)
	}
}

func TestPVWALL(t *testing.T) {
	// Test PVWALL structure
	pvwall := &PVWALL{
		KTotal: 0.85,
		KPT:    0.95,
		TPV:    45.0,
		Power:  4500.0,
		Eff:    0.15,
		PVcap:  5000.0,
	}

	// Verify initialization
	if pvwall.KTotal != 0.85 {
		t.Errorf("KTotal = %f, want 0.85", pvwall.KTotal)
	}
	if pvwall.Power != 4500.0 {
		t.Errorf("Power = %f, want 4500.0", pvwall.Power)
	}
	if pvwall.PVcap != 5000.0 {
		t.Errorf("PVcap = %f, want 5000.0", pvwall.PVcap)
	}
	if pvwall.Eff != 0.15 {
		t.Errorf("Eff = %f, want 0.15", pvwall.Eff)
	}
}

func TestPVSystemEfficiency(t *testing.T) {
	tests := []struct {
		name     string
		eff      float64
		expected bool
	}{
		{"High efficiency", 0.20, true},
		{"Medium efficiency", 0.15, true},
		{"Low efficiency", 0.10, true},
		{"Very low efficiency", 0.05, true},
		{"Invalid efficiency", 0.0, false},
		{"Negative efficiency", -0.1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pvwall := &PVWALL{
				Eff: tt.eff,
			}

			// Check if efficiency is in valid range
			isValid := pvwall.Eff > 0.0 && pvwall.Eff <= 1.0
			if isValid != tt.expected {
				t.Errorf("Efficiency validity = %t, want %t for efficiency %f", isValid, tt.expected, tt.eff)
			}
		})
	}
}

func TestPVTemperatureCoefficient(t *testing.T) {
	// Test temperature coefficient (typically negative for PV)
	pvcat := &PVWALLCAT{
		Apmax: -0.004, // Typical value for silicon PV
	}

	// Temperature coefficient should be negative
	if pvcat.Apmax >= 0.0 {
		t.Errorf("Apmax should be negative for typical PV, got %f", pvcat.Apmax)
	}

	// Test range of typical values
	if pvcat.Apmax < -0.01 || pvcat.Apmax > -0.002 {
		t.Logf("Warning: Apmax (%f) is outside typical range (-0.01 to -0.002)", pvcat.Apmax)
	}
}

func TestPVSystemCorrectionFactors(t *testing.T) {
	// Test correction factors (should be between 0 and 1)
	pvcat := &PVWALLCAT{
		KHD: 0.97, // Solar irradiation annual variation correction
		KPD: 0.99, // Aging correction
		KPM: 0.94, // Array load matching correction
		KPA: 0.97, // Array circuit correction
	}

	factors := []struct {
		name  string
		value float64
	}{
		{"KHD", pvcat.KHD},
		{"KPD", pvcat.KPD},
		{"KPM", pvcat.KPM},
		{"KPA", pvcat.KPA},
	}

	for _, factor := range factors {
		t.Run(factor.name, func(t *testing.T) {
			if factor.value <= 0.0 || factor.value > 1.0 {
				t.Errorf("%s = %f, should be between 0 and 1", factor.name, factor.value)
			}
		})
	}
}

func TestPVInverterEfficiency(t *testing.T) {
	tests := []struct {
		name    string
		effINO  float64
		isValid bool
	}{
		{"High efficiency inverter", 0.98, true},
		{"Standard efficiency inverter", 0.95, true},
		{"Low efficiency inverter", 0.90, true},
		{"Invalid efficiency", 1.1, false},
		{"Zero efficiency", 0.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pvcat := &PVWALLCAT{
				EffINO: tt.effINO,
			}

			isValid := pvcat.EffINO > 0.0 && pvcat.EffINO <= 1.0
			if isValid != tt.isValid {
				t.Errorf("Inverter efficiency validity = %t, want %t for efficiency %f", 
					isValid, tt.isValid, tt.effINO)
			}
		})
	}
}