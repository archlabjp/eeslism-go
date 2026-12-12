package eeslism

// u_minmax.c に対応

/*
dmin, dmax

C版 u_minmax.c の dmin(a,b), dmax(a,b) と同じ判定で最小値・最大値を返す。

	dmin: a <= b なら a、そうでなければ b
	dmax: a >= b なら a、そうでなければ b

Go の math.Min / math.Max とは符号付きゼロと NaN の扱いが異なる
（例: dmin(0, -0) は -0 を返すが、dmin(0, -0) は 0 を返す。
NaN を含むと math.Min/Max は NaN を返すが、dmin/dmax は比較結果に従って b を返す）。
C版と出力をバイト一致させるため、C版で dmin/dmax を使っている箇所はこちらを使う。
*/
func dmin(a, b float64) float64 {
	if a <= b {
		return a
	}
	return b
}

func dmax(a, b float64) float64 {
	if a >= b {
		return a
	}
	return b
}
