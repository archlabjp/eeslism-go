//go:build !cmath
// +build !cmath

package eeslism

import "math"

// Go標準ライブラリの数学関数をラップ
// デフォルトで使用される（-tags cmath を指定しない場合）
//
// NaN の符号・ペイロードは glibc (x86-64) の libm に合わせる。
// Go の math パッケージは定義域外で常に math.NaN()（正の NaN, 0x7ff8000000000001）を
// 返し、NaN 入力もそれに置き換える関数がある。一方 glibc は
//   - 定義域外（log(-1), sqrt(-1), pow(-2,0.5), sin(±Inf), fmod(x,0) 等）:
//     x86 の既定 NaN（負の NaN, 0xfff8000000000000）
//   - asin/acos の定義域外のみ: 正の NaN（0x7ff8000000000000）
//   - NaN 入力: 入力の NaN をそのまま（quiet 化して）返す。2 引数では第1引数の NaN を
//     優先し、atan2(y, x) のみ x を優先する
// を返す。C 版はこれを printf で "-nan"/"nan" と出力するため、.es のバイト一致には
// 符号まで合わせる必要がある（実測値は cmath_go_test.go を参照）。
// 結果が NaN でないときは Go の値をそのまま返す。

const (
	glibcDefaultNaNBits = 0xfff8000000000000 // glibc: 定義域外の既定 NaN（-nan）
	glibcInvTrigNaNBits = 0x7ff8000000000000 // glibc: asin/acos 定義域外の NaN（nan）
	quietNaNBit         = 1 << 51
)

// cNaNResult は Go の計算結果 r が NaN のとき、glibc と同じ NaN に置き換える。
// nans は NaN 伝播の優先順に並べた入力、def は入力に NaN がないとき（定義域外）の NaN。
func cNaNResult(r float64, def uint64, nans ...float64) float64 {
	if r == r {
		return r
	}
	for _, v := range nans {
		if v != v {
			return math.Float64frombits(math.Float64bits(v) | quietNaNBit)
		}
	}
	return math.Float64frombits(def)
}

func mathPow(x, y float64) float64 {
	return cNaNResult(math.Pow(x, y), glibcDefaultNaNBits, x, y)
}

func mathExp(x float64) float64 {
	return cNaNResult(math.Exp(x), glibcDefaultNaNBits, x)
}

func mathLog(x float64) float64 {
	return cNaNResult(math.Log(x), glibcDefaultNaNBits, x)
}

func mathSqrt(x float64) float64 {
	return cNaNResult(math.Sqrt(x), glibcDefaultNaNBits, x)
}

func mathAbs(x float64) float64 {
	return math.Abs(x)
}

func mathSin(x float64) float64 {
	return cNaNResult(math.Sin(x), glibcDefaultNaNBits, x)
}

func mathCos(x float64) float64 {
	return cNaNResult(math.Cos(x), glibcDefaultNaNBits, x)
}

func mathTan(x float64) float64 {
	return cNaNResult(math.Tan(x), glibcDefaultNaNBits, x)
}

func mathAtan(x float64) float64 {
	return cNaNResult(math.Atan(x), glibcDefaultNaNBits, x)
}

func mathAtan2(y, x float64) float64 {
	return cNaNResult(math.Atan2(y, x), glibcDefaultNaNBits, x, y)
}

func mathAsin(x float64) float64 {
	return cNaNResult(math.Asin(x), glibcInvTrigNaNBits, x)
}

func mathAcos(x float64) float64 {
	return cNaNResult(math.Acos(x), glibcInvTrigNaNBits, x)
}

func mathFloor(x float64) float64 {
	return cNaNResult(math.Floor(x), glibcDefaultNaNBits, x)
}

func mathCeil(x float64) float64 {
	return cNaNResult(math.Ceil(x), glibcDefaultNaNBits, x)
}

func mathMod(x, y float64) float64 {
	return cNaNResult(math.Mod(x, y), glibcDefaultNaNBits, x, y)
}

func mathCosh(x float64) float64 {
	return cNaNResult(math.Cosh(x), glibcDefaultNaNBits, x)
}

func mathErf(x float64) float64 {
	return cNaNResult(math.Erf(x), glibcDefaultNaNBits, x)
}
