package eeslism

import (
	"testing"
)

// HISASHI（庇）: 全パラメータ -xy/-DW/-a/-rgb を読み込むケース
func TestHISASHI_FullParams(t *testing.T) {
	fi := NewEeTokens("hs1 -xy 0.5 1.2 -DW 0.9 2.0 -a 15.0 -rgb 0.3 0.4 0.5 ;\n")
	def := &SunbreakDef{Type: SunbreakHisasi}

	HISASHI(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "hs1" {
		t.Errorf("snbname: want hs1, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.x, 0.5, 1e-9) || !floatApproxEqual(sb.y, 1.2, 1e-9) {
		t.Errorf("x,y: want 0.5,1.2, got %f,%f", sb.x, sb.y)
	}
	if !floatApproxEqual(sb.D, 0.9, 1e-9) || !floatApproxEqual(sb.W, 2.0, 1e-9) {
		t.Errorf("D,W: want 0.9,2.0, got %f,%f", sb.D, sb.W)
	}
	if !floatApproxEqual(sb.WA, 15.0, 1e-9) {
		t.Errorf("WA: want 15.0, got %f", sb.WA)
	}
	if !floatApproxEqual(sb.rgb[0], 0.3, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.4, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.5, 1e-9) {
		t.Errorf("rgb: want 0.3,0.4,0.5, got %v", sb.rgb)
	}
}

// HISASHI（庇）: 名称のみで即終端する最小ケース。rgb初期値 [0,0.2,0] が保持される
func TestHISASHI_MinimalDefaults(t *testing.T) {
	fi := NewEeTokens("hs2 ;\n")
	def := &SunbreakDef{Type: SunbreakHisasi}

	HISASHI(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "hs2" {
		t.Errorf("snbname: want hs2, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.D, 0.0, 1e-9) || !floatApproxEqual(sb.W, 0.0, 1e-9) || !floatApproxEqual(sb.WA, 0.0, 1e-9) {
		t.Errorf("default D,W,WA: want 0,0,0, got %f,%f,%f", sb.D, sb.W, sb.WA)
	}
	if !floatApproxEqual(sb.rgb[0], 0.0, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.2, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.0, 1e-9) {
		t.Errorf("default rgb: want 0,0.2,0, got %v", sb.rgb)
	}
}

// BARUKO（バルコニー）: 全パラメータ -xy/-DHWh/-ref/-rgb を読み込むケース
func TestBARUKO_FullParams(t *testing.T) {
	fi := NewEeTokens("bl1 -xy 0.1 0.2 -DHWh 1.0 1.1 2.2 0.15 -ref 0.35 -rgb 0.6 0.7 0.8 ;\n")
	def := &SunbreakDef{Type: SunbreakBarukoni}

	BARUKO(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "bl1" {
		t.Errorf("snbname: want bl1, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.x, 0.1, 1e-9) || !floatApproxEqual(sb.y, 0.2, 1e-9) {
		t.Errorf("x,y: want 0.1,0.2, got %f,%f", sb.x, sb.y)
	}
	if !floatApproxEqual(sb.D, 1.0, 1e-9) || !floatApproxEqual(sb.H, 1.1, 1e-9) || !floatApproxEqual(sb.W, 2.2, 1e-9) || !floatApproxEqual(sb.h, 0.15, 1e-9) {
		t.Errorf("D,H,W,h: want 1.0,1.1,2.2,0.15, got %f,%f,%f,%f", sb.D, sb.H, sb.W, sb.h)
	}
	if !floatApproxEqual(sb.ref, 0.35, 1e-9) {
		t.Errorf("ref: want 0.35, got %f", sb.ref)
	}
	if !floatApproxEqual(sb.rgb[0], 0.6, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.7, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.8, 1e-9) {
		t.Errorf("rgb: want 0.6,0.7,0.8, got %v", sb.rgb)
	}
}

// BARUKO（バルコニー）: 名称のみで即終端する最小ケース。ref=0, rgb=[0,0.2,0] が保持される
func TestBARUKO_MinimalDefaults(t *testing.T) {
	fi := NewEeTokens("bl2 ;\n")
	def := &SunbreakDef{Type: SunbreakBarukoni}

	BARUKO(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "bl2" {
		t.Errorf("snbname: want bl2, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.ref, 0.0, 1e-9) {
		t.Errorf("default ref: want 0.0, got %f", sb.ref)
	}
	if !floatApproxEqual(sb.rgb[0], 0.0, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.2, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.0, 1e-9) {
		t.Errorf("default rgb: want 0,0.2,0, got %v", sb.rgb)
	}
}

// SODEK（袖壁）: 全パラメータ -xy/-DH/-a/-rgb を読み込むケース
func TestSODEK_FullParams(t *testing.T) {
	fi := NewEeTokens("sd1 -xy 0.3 0.4 -DH 0.7 2.5 -a 90.0 -rgb 0.1 0.2 0.9 ;\n")
	def := &SunbreakDef{Type: SunbreakSodekabe}

	SODEK(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "sd1" {
		t.Errorf("snbname: want sd1, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.x, 0.3, 1e-9) || !floatApproxEqual(sb.y, 0.4, 1e-9) {
		t.Errorf("x,y: want 0.3,0.4, got %f,%f", sb.x, sb.y)
	}
	if !floatApproxEqual(sb.D, 0.7, 1e-9) || !floatApproxEqual(sb.H, 2.5, 1e-9) {
		t.Errorf("D,H: want 0.7,2.5, got %f,%f", sb.D, sb.H)
	}
	if !floatApproxEqual(sb.WA, 90.0, 1e-9) {
		t.Errorf("WA: want 90.0, got %f", sb.WA)
	}
	if !floatApproxEqual(sb.rgb[0], 0.1, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.2, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.9, 1e-9) {
		t.Errorf("rgb: want 0.1,0.2,0.9, got %v", sb.rgb)
	}
}

// SODEK（袖壁）: 名称のみで即終端する最小ケース。rgb初期値 [0,0.2,0] が保持される
func TestSODEK_MinimalDefaults(t *testing.T) {
	fi := NewEeTokens("sd2 ;\n")
	def := &SunbreakDef{Type: SunbreakSodekabe}

	SODEK(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "sd2" {
		t.Errorf("snbname: want sd2, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.D, 0.0, 1e-9) || !floatApproxEqual(sb.H, 0.0, 1e-9) || !floatApproxEqual(sb.WA, 0.0, 1e-9) {
		t.Errorf("default D,H,WA: want 0,0,0, got %f,%f,%f", sb.D, sb.H, sb.WA)
	}
	if !floatApproxEqual(sb.rgb[0], 0.0, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.2, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.0, 1e-9) {
		t.Errorf("default rgb: want 0,0.2,0, got %v", sb.rgb)
	}
}

// SCREEN（窓日よけ）: 全パラメータ -xy/-DHW/-rgb を読み込むケース
func TestSCREEN_FullParams(t *testing.T) {
	fi := NewEeTokens("sc1 -xy 0.05 0.06 -DHW 0.4 1.8 1.6 -rgb 0.9 0.8 0.7 ;\n")
	def := &SunbreakDef{Type: SunbreakMadohiyoke}

	SCREEN(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "sc1" {
		t.Errorf("snbname: want sc1, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.x, 0.05, 1e-9) || !floatApproxEqual(sb.y, 0.06, 1e-9) {
		t.Errorf("x,y: want 0.05,0.06, got %f,%f", sb.x, sb.y)
	}
	if !floatApproxEqual(sb.D, 0.4, 1e-9) || !floatApproxEqual(sb.H, 1.8, 1e-9) || !floatApproxEqual(sb.W, 1.6, 1e-9) {
		t.Errorf("D,H,W: want 0.4,1.8,1.6, got %f,%f,%f", sb.D, sb.H, sb.W)
	}
	if !floatApproxEqual(sb.rgb[0], 0.9, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.8, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.7, 1e-9) {
		t.Errorf("rgb: want 0.9,0.8,0.7, got %v", sb.rgb)
	}
}

// SCREEN（窓日よけ）: 名称のみで即終端する最小ケース。rgb初期値 [0,0.2,0] が保持される
func TestSCREEN_MinimalDefaults(t *testing.T) {
	fi := NewEeTokens("sc2 ;\n")
	def := &SunbreakDef{Type: SunbreakMadohiyoke}

	SCREEN(fi, def, msgOut{})
	sb := buildSunbreak(def)

	if sb.snbname != "sc2" {
		t.Errorf("snbname: want sc2, got %s", sb.snbname)
	}
	if !floatApproxEqual(sb.D, 0.0, 1e-9) || !floatApproxEqual(sb.H, 0.0, 1e-9) || !floatApproxEqual(sb.W, 0.0, 1e-9) {
		t.Errorf("default D,H,W: want 0,0,0, got %f,%f,%f", sb.D, sb.H, sb.W)
	}
	if !floatApproxEqual(sb.rgb[0], 0.0, 1e-9) || !floatApproxEqual(sb.rgb[1], 0.2, 1e-9) || !floatApproxEqual(sb.rgb[2], 0.0, 1e-9) {
		t.Errorf("default rgb: want 0,0.2,0, got %v", sb.rgb)
	}
}
