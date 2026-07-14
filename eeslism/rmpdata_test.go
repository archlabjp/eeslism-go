package eeslism

import (
	"testing"
)

func rmpApproxEqual(a, b float64) bool {
	const tol = 1e-9
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < tol
}

// RMPの全パラメータと窓(WD)の全パラメータを読み込み、`;`で終端するケース
func TestRmpdata_FullParams(t *testing.T) {
	fi := NewEeTokens(
		"rmp1 wallA -xyb 1.5 2.5 -WH 3.3 2.4 -ref 0.15 -grpx 2.0 -rgb 0.5 0.6 0.7 ;\n" +
			"WD win1 -xyr 1.0 1.1 -WH 1.5 1.2 -ref 0.05 -grpx 1.5 -rgb 0.1 0.2 0.3 ;\n" +
			";\n")

	rp := rmpdata(fi)

	if rp.rmpname != "rmp1" {
		t.Errorf("rmpname: want rmp1, got %s", rp.rmpname)
	}
	if rp.wallname != "wallA" {
		t.Errorf("wallname: want wallA, got %s", rp.wallname)
	}
	if !rmpApproxEqual(rp.xb0, 1.5) || !rmpApproxEqual(rp.yb0, 2.5) {
		t.Errorf("xb0,yb0: want 1.5,2.5, got %f,%f", rp.xb0, rp.yb0)
	}
	if !rmpApproxEqual(rp.Rw, 3.3) || !rmpApproxEqual(rp.Rh, 2.4) {
		t.Errorf("Rw,Rh: want 3.3,2.4, got %f,%f", rp.Rw, rp.Rh)
	}
	if !rmpApproxEqual(rp.ref, 0.15) {
		t.Errorf("ref: want 0.15, got %f", rp.ref)
	}
	if !rmpApproxEqual(rp.grpx, 2.0) {
		t.Errorf("grpx: want 2.0, got %f", rp.grpx)
	}
	if !rmpApproxEqual(rp.rgb[0], 0.5) || !rmpApproxEqual(rp.rgb[1], 0.6) || !rmpApproxEqual(rp.rgb[2], 0.7) {
		t.Errorf("rgb: want 0.5,0.6,0.7, got %v", rp.rgb)
	}

	if len(rp.WD) != 1 {
		t.Fatalf("len(WD): want 1, got %d", len(rp.WD))
	}
	wp := rp.WD[0]
	if wp.winname != "win1" {
		t.Errorf("winname: want win1, got %s", wp.winname)
	}
	if !rmpApproxEqual(wp.xr, 1.0) || !rmpApproxEqual(wp.yr, 1.1) {
		t.Errorf("xr,yr: want 1.0,1.1, got %f,%f", wp.xr, wp.yr)
	}
	if !rmpApproxEqual(wp.Ww, 1.5) || !rmpApproxEqual(wp.Wh, 1.2) {
		t.Errorf("Ww,Wh: want 1.5,1.2, got %f,%f", wp.Ww, wp.Wh)
	}
	if !rmpApproxEqual(wp.ref, 0.05) {
		t.Errorf("WD ref: want 0.05, got %f", wp.ref)
	}
	if !rmpApproxEqual(wp.grpx, 1.5) {
		t.Errorf("WD grpx: want 1.5, got %f", wp.grpx)
	}
	if !rmpApproxEqual(wp.rgb[0], 0.1) || !rmpApproxEqual(wp.rgb[1], 0.2) || !rmpApproxEqual(wp.rgb[2], 0.3) {
		t.Errorf("WD rgb: want 0.1,0.2,0.3, got %v", wp.rgb)
	}
}

// 複数のWD窓を読み込むケース。RMP/WDの初期値が保持されることも確認する
func TestRmpdata_MultipleWindows(t *testing.T) {
	fi := NewEeTokens(
		"rmp2 wallB -WH 4.0 3.0 ;\n" +
			"WD w1 -xyr 0.5 0.5 -WH 1.0 1.0 ;\n" +
			"WD w2 -xyr 2.0 0.5 -WH 1.2 1.1 ;\n" +
			";\n")

	rp := rmpdata(fi)

	if len(rp.WD) != 2 {
		t.Fatalf("len(WD): want 2, got %d", len(rp.WD))
	}
	if rp.WD[0].winname != "w1" || rp.WD[1].winname != "w2" {
		t.Errorf("winnames: want w1,w2, got %s,%s", rp.WD[0].winname, rp.WD[1].winname)
	}
	// RMPの初期値（RRMPInit）が未指定パラメータで保持される
	if !rmpApproxEqual(rp.xb0, 0.0) || !rmpApproxEqual(rp.yb0, 0.0) {
		t.Errorf("default xb0,yb0: want 0,0, got %f,%f", rp.xb0, rp.yb0)
	}
	if !rmpApproxEqual(rp.ref, 0.0) || !rmpApproxEqual(rp.grpx, 1.0) {
		t.Errorf("default ref,grpx: want 0,1.0, got %f,%f", rp.ref, rp.grpx)
	}
	if !rmpApproxEqual(rp.rgb[0], 0.9) || !rmpApproxEqual(rp.rgb[1], 0.9) || !rmpApproxEqual(rp.rgb[2], 0.9) {
		t.Errorf("default rgb: want 0.9,0.9,0.9, got %v", rp.rgb)
	}
	// WDの初期値（MADOInit）が未指定パラメータで保持される
	if !rmpApproxEqual(rp.WD[0].grpx, 1.0) || !rmpApproxEqual(rp.WD[0].ref, 0.0) {
		t.Errorf("WD default grpx,ref: want 1.0,0.0, got %f,%f", rp.WD[0].grpx, rp.WD[0].ref)
	}
	if !rmpApproxEqual(rp.WD[0].rgb[0], 0.0) || !rmpApproxEqual(rp.WD[0].rgb[1], 0.3) || !rmpApproxEqual(rp.WD[0].rgb[2], 0.8) {
		t.Errorf("WD default rgb: want 0.0,0.3,0.8, got %v", rp.WD[0].rgb)
	}
}

// 次のRMPブロックで終端するケース。読み込み位置が復元されることを確認する
func TestRmpdata_TerminatedByRMP(t *testing.T) {
	fi := NewEeTokens(
		"rmp3 wallC -WH 2.0 2.0 ;\n" +
			"RMP rmp4 wallD -WH 1.0 1.0 ;\n")

	rp := rmpdata(fi)

	if rp.rmpname != "rmp3" || rp.wallname != "wallC" {
		t.Errorf("first RMP: want rmp3,wallC, got %s,%s", rp.rmpname, rp.wallname)
	}
	if len(rp.WD) != 0 {
		t.Errorf("len(WD): want 0, got %d", len(rp.WD))
	}
	// RestorePosにより、次の "RMP" トークンから再読み込みできる
	if next := fi.GetToken(); next != "RMP" {
		t.Errorf("position after RMP terminator: want RMP, got %s", next)
	}
}

// 名称と壁名のみを与え、残りは初期値のまま `;` で終端する最小ケース
func TestRmpdata_MinimalDefaults(t *testing.T) {
	fi := NewEeTokens(
		"rmp5 wallE ;\n" +
			";\n")

	rp := rmpdata(fi)

	if rp.rmpname != "rmp5" || rp.wallname != "wallE" {
		t.Errorf("name: want rmp5,wallE, got %s,%s", rp.rmpname, rp.wallname)
	}
	if len(rp.WD) != 0 {
		t.Errorf("len(WD): want 0, got %d", len(rp.WD))
	}
	if !rmpApproxEqual(rp.Rw, 0.0) || !rmpApproxEqual(rp.Rh, 0.0) {
		t.Errorf("default Rw,Rh: want 0,0, got %f,%f", rp.Rw, rp.Rh)
	}
	if !rmpApproxEqual(rp.grpx, 1.0) {
		t.Errorf("default grpx: want 1.0, got %f", rp.grpx)
	}
}
