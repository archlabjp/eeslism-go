//go:build cmath
// +build cmath

package eeslism

// cmathBuild は数学関数が C の libm(cmath_cgo.go)かどうか。
// C 版と最終桁まで一致するかを確かめるテストが、比較の厳しさを切り替えるのに使う。
const cmathBuild = true
