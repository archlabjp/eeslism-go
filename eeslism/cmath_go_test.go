//go:build !cmath
// +build !cmath

package eeslism

import (
	"math"
	"testing"
)

// cmathBuild は数学関数が C の libm(cmath_cgo.go)かどうか。通常ビルドは Go の math。
const cmathBuild = false

// TestMathWrappers_GlibcNaNBits は数学関数ラッパの NaN（符号・ペイロード）が
// glibc (x86-64) の libm と一致することを確認する。
// 期待値は C で実測したビット列（gcc -O0, volatile 引数, glibc libm）。
// -tags cmath ビルドは cgo（-O2）経由で libm/組込み命令を呼ぶため、両 NaN の fmod や
// signaling NaN の floor などで C 版本体（最適化なしビルド）と結果が異なりうるので対象外。
func TestMathWrappers_GlibcNaNBits(t *testing.T) {
	f := math.Float64frombits
	pn := f(0x7ff8000000000001) // +nan
	nn := f(0xfff8000000000001) // -nan
	a := f(0x7ff8000000000002)
	b := f(0xfff8000000000003)
	sn := f(0x7ff0000000000005) // signaling NaN
	inf, ninf := math.Inf(1), math.Inf(-1)

	tests := []struct {
		name string
		got  float64
		want uint64
	}{
		{"log(-1)", mathLog(-1), 0xfff8000000000000},
		{"log(-inf)", mathLog(ninf), 0xfff8000000000000},
		{"log(+nan)", mathLog(pn), 0x7ff8000000000001},
		{"log(-nan)", mathLog(nn), 0xfff8000000000001},
		{"log(0)", mathLog(0), 0xfff0000000000000},
		{"log(snan)", mathLog(sn), 0x7ff8000000000005},
		{"sqrt(-1)", mathSqrt(-1), 0xfff8000000000000},
		{"sqrt(-inf)", mathSqrt(ninf), 0xfff8000000000000},
		{"sqrt(-nan)", mathSqrt(nn), 0xfff8000000000001},
		{"sqrt(snan)", mathSqrt(sn), 0x7ff8000000000005},
		{"pow(-2,0.5)", mathPow(-2, 0.5), 0xfff8000000000000},
		{"pow(-inf,0.5)", mathPow(ninf, 0.5), 0x7ff0000000000000},
		{"pow(-nan,2)", mathPow(nn, 2), 0xfff8000000000001},
		{"pow(2,-nan)", mathPow(2, nn), 0xfff8000000000001},
		{"pow(-nan,0)", mathPow(nn, 0), 0x3ff0000000000000},
		{"pow(1,-nan)", mathPow(1, nn), 0x3ff0000000000000},
		{"pow(A,B)", mathPow(a, b), 0x7ff8000000000002},
		{"pow(B,A)", mathPow(b, a), 0xfff8000000000003},
		{"pow(snan,2)", mathPow(sn, 2), 0x7ff8000000000005},
		{"asin(2)", mathAsin(2), 0x7ff8000000000000},
		{"asin(-2)", mathAsin(-2), 0x7ff8000000000000},
		{"asin(inf)", mathAsin(inf), 0x7ff8000000000000},
		{"asin(-nan)", mathAsin(nn), 0xfff8000000000001},
		{"asin(snan)", mathAsin(sn), 0x7ff8000000000005},
		{"acos(2)", mathAcos(2), 0x7ff8000000000000},
		{"acos(-2)", mathAcos(-2), 0x7ff8000000000000},
		{"acos(-inf)", mathAcos(ninf), 0x7ff8000000000000},
		{"acos(-nan)", mathAcos(nn), 0xfff8000000000001},
		{"sin(inf)", mathSin(inf), 0xfff8000000000000},
		{"sin(-inf)", mathSin(ninf), 0xfff8000000000000},
		{"sin(-nan)", mathSin(nn), 0xfff8000000000001},
		{"cos(inf)", mathCos(inf), 0xfff8000000000000},
		{"cos(-nan)", mathCos(nn), 0xfff8000000000001},
		{"cos(snan)", mathCos(sn), 0x7ff8000000000005},
		{"tan(-inf)", mathTan(ninf), 0xfff8000000000000},
		{"tan(-nan)", mathTan(nn), 0xfff8000000000001},
		{"exp(-nan)", mathExp(nn), 0xfff8000000000001},
		{"exp(snan)", mathExp(sn), 0x7ff8000000000005},
		{"atan(-nan)", mathAtan(nn), 0xfff8000000000001},
		{"atan2(-nan,1)", mathAtan2(nn, 1), 0xfff8000000000001},
		{"atan2(1,-nan)", mathAtan2(1, nn), 0xfff8000000000001},
		{"atan2(A,B)", mathAtan2(a, b), 0xfff8000000000003},
		{"atan2(B,A)", mathAtan2(b, a), 0x7ff8000000000002},
		{"fmod(1,0)", mathMod(1, 0), 0xfff8000000000000},
		{"fmod(-1,0)", mathMod(-1, 0), 0xfff8000000000000},
		{"fmod(inf,2)", mathMod(inf, 2), 0xfff8000000000000},
		{"fmod(-nan,2)", mathMod(nn, 2), 0xfff8000000000001},
		{"fmod(2,-nan)", mathMod(2, nn), 0xfff8000000000001},
		{"fmod(A,B)", mathMod(a, b), 0x7ff8000000000002},
		{"fmod(B,A)", mathMod(b, a), 0xfff8000000000003},
		{"cosh(-nan)", mathCosh(nn), 0xfff8000000000001},
		{"erf(-nan)", mathErf(nn), 0xfff8000000000001},
		{"floor(-nan)", mathFloor(nn), 0xfff8000000000001},
		{"floor(snan)", mathFloor(sn), 0x7ff8000000000005},
		{"ceil(-nan)", mathCeil(nn), 0xfff8000000000001},
		{"fabs(-nan)", mathAbs(nn), 0x7ff8000000000001},
		{"fabs(B)", mathAbs(b), 0x7ff8000000000003},
	}
	for _, tt := range tests {
		if got := math.Float64bits(tt.got); got != tt.want {
			t.Errorf("%s = %016x, want %016x (glibc)", tt.name, got, tt.want)
		}
	}
}

// TestMathWrappers_NonNaNUnchanged は NaN 以外の結果が math パッケージ（または libm）と
// 変わらないことを確認する。
func TestMathWrappers_NonNaNUnchanged(t *testing.T) {
	if got := mathLog(math.E); got != 1 {
		t.Errorf("mathLog(e) = %v", got)
	}
	if got := mathSqrt(2); got != math.Sqrt2 {
		t.Errorf("mathSqrt(2) = %v", got)
	}
	if got := mathPow(2, 10); got != 1024 {
		t.Errorf("mathPow(2,10) = %v", got)
	}
	if got := mathAtan2(1, 1); got != math.Pi/4 {
		t.Errorf("mathAtan2(1,1) = %v", got)
	}
	if got := mathAcos(-1); got != math.Pi {
		t.Errorf("mathAcos(-1) = %v", got)
	}
}
