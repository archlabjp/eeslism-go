package eeslism

import (
	"fmt"
	"io"
	"math"
	"strings"
)

// cfprintf は C の fprintf と同じ書式で出力するための fmt.Fprintf のラッパー。
//
// Go の fmt は非数・無限大を "NaN" / "+Inf" / "-Inf" と書くが、C（glibc）の printf は
// "nan" / "-nan" / "inf" / "-inf" と書き、非数でも符号ビットを出す。
// 出力ファイル（.es 等）を C 版とバイト一致させるため、float64 の非数・無限大の引数だけを
// C と同じ表記で整形する型に差し替えてから fmt.Fprintf に渡す。有限値はそのまま渡すので
// 通常の数値の出力は fmt.Fprintf と変わらない。
func cfprintf(w io.Writer, format string, a ...any) (int, error) {
	copied := false
	for i, v := range a {
		var f float64
		switch x := v.(type) {
		case float64:
			f = x
		case float32:
			f = float64(x)
		default:
			continue
		}
		if !math.IsNaN(f) && !math.IsInf(f, 0) {
			continue
		}
		if !copied {
			// 呼び出し側のスライス（args... で渡されたもの）を書き換えないよう複製する
			a = append([]any(nil), a...)
			copied = true
		}
		a[i] = cNonFinite(f)
	}
	return fmt.Fprintf(w, format, a...)
}

// cNonFinite は非数・無限大を C の printf（%f, %e, %g 等）と同じ表記で出す。
type cNonFinite float64

func (c cNonFinite) Format(st fmt.State, verb rune) {
	v := float64(c)
	var body string
	if math.IsNaN(v) {
		body = "nan"
	} else {
		body = "inf"
	}
	if verb == 'F' || verb == 'E' || verb == 'G' {
		body = strings.ToUpper(body)
	}

	// 符号: C は非数でも符号ビットが立っていれば '-' を付ける。精度と '0' フラグは無視される。
	sign := ""
	switch {
	case math.Signbit(v):
		sign = "-"
	case st.Flag('+'):
		sign = "+"
	case st.Flag(' '):
		sign = " "
	}
	s := sign + body

	if wid, ok := st.Width(); ok && len(s) < wid {
		pad := strings.Repeat(" ", wid-len(s))
		if st.Flag('-') {
			s += pad
		} else {
			s = pad + s
		}
	}
	io.WriteString(st, s)
}
