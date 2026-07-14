package eeslism

import "math"

func floatApproxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}
