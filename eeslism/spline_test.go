package eeslism

import (
	"math"
	"testing"
)

func TestSpline(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		x        []float64
		y        []float64
		x1       float64
		expected float64
		tolerance float64
	}{
		{
			name: "linear interpolation",
			n:    2,
			x:    []float64{0, 1, 2},
			y:    []float64{0, 1, 2},
			x1:   0.5,
			expected: 0.5,
			tolerance: 1e-10,
		},
		{
			name: "quadratic function",
			n:    3,
			x:    []float64{0, 1, 2, 3},
			y:    []float64{0, 1, 4, 9}, // y = x^2
			x1:   1.5,
			expected: 2.2, // spline interpolation result (not exact quadratic)
			tolerance: 0.1,
		},
		{
			name: "sine-like data",
			n:    5,
			x:    []float64{0, 1, 2, 3, 4, 5},
			y:    []float64{0, 0.841, 0.909, 0.141, -0.757, -0.959}, // approximate sin(x)
			x1:   2.5,
			expected: 0.5, // approximate sin(2.5) ≈ 0.5985, but spline will be different
			tolerance: 1.0, // loose tolerance for this approximation
		},
		{
			name: "boundary value start",
			n:    3,
			x:    []float64{0, 1, 2, 3},
			y:    []float64{1, 2, 3, 4},
			x1:   0,
			expected: 1,
			tolerance: 1e-10,
		},
		{
			name: "boundary value end",
			n:    3,
			x:    []float64{0, 1, 2, 3},
			y:    []float64{1, 2, 3, 4},
			x1:   3,
			expected: 4,
			tolerance: 1e-10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Prepare working arrays
			h := make([]float64, tt.n+1)
			b := make([]float64, tt.n+1)
			d := make([]float64, tt.n+1)
			g := make([]float64, tt.n+1)
			u := make([]float64, tt.n+1)
			r := make([]float64, tt.n+1)

			result := spline(tt.n, tt.x, tt.y, tt.x1, h, b, d, g, u, r)

			if math.Abs(result-tt.expected) > tt.tolerance {
				t.Errorf("spline() = %v, want %v (tolerance: %v)", result, tt.expected, tt.tolerance)
			}
		})
	}
}

// intgtsupTestTsupw は Intgtsup テスト用の月別給水温度 [°C](1〜12月)
var intgtsupTestTsupw = []float64{
	8.2, 8.0, 9.5, 13.0, 17.0, 20.5, 24.0, 25.5, 23.0, 18.5, 14.0, 10.0,
}

// intgtsupCReference は C版 open_eeslism/Source/lib/spline.c の Intgtsup() を
// intgtsupTestTsupw で実行して得た参照値(%.17g 出力)。
// 1回目・2回目の呼び出しで同一値になることも C版で確認済み。
var intgtsupCReference = []struct {
	nday     int
	expected float64
}{
	{1, 8.9173160898772181},
	{15, 8.1999999999999993},
	{46, 8},
	{100, 12.345480066768307},
	{166, 20.5},
	{200, 24.37566893823648},
	{300, 16.730634421891313},
	{349, 10},
	{365, 8.8422980775074702},
}

func TestIntgtsup(t *testing.T) {
	Simc := NewSIMCONTL()

	// C版と同じ補間値を返すこと(初回呼び出し)
	for _, ref := range intgtsupCReference {
		got := Intgtsup(Simc, ref.nday, intgtsupTestTsupw)
		if math.Abs(got-ref.expected) > 1e-12 {
			t.Errorf("Intgtsup(Nday=%d) = %.17g, want %.17g (C reference)", ref.nday, got, ref.expected)
		}
	}

	// スプライン曲線は節点(各月15日)で月別給水温度を厳密に通ること
	for Mo := 1; Mo <= 12; Mo++ {
		nday := FNNday(Mo, 15)
		got := Intgtsup(Simc, nday, intgtsupTestTsupw)
		if math.Abs(got-intgtsupTestTsupw[Mo-1]) > 1e-12 {
			t.Errorf("Intgtsup(Nday=%d [Mo=%d Day=15]) = %v, want %v", nday, Mo, got, intgtsupTestTsupw[Mo-1])
		}
	}
}

// TestIntgtsup_MultipleCallsWithSameData は、C版の static 変数
// (x, y, n)による「初回構築・以後保持」のセマンティクスの回帰テスト。
// 修正前の Go 版は初回ガード(ic)だけ残して配列をローカル化していたため、
// 2回目の呼び出しで n=0・全ゼロ配列のまま spline() が呼ばれ
// r[n-1] = r[-1] で index out of range panic していた。
func TestIntgtsup_MultipleCallsWithSameData(t *testing.T) {
	Simc := NewSIMCONTL()

	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("Intgtsup panicked on repeated call: %v", rec)
		}
	}()

	// 実際の使用形態(wdread.go: 日次ループで毎日呼ばれる)を模して
	// 全通日で連続呼び出しし、panic しないことを確認する
	for nday := 1; nday <= 365; nday++ {
		got := Intgtsup(Simc, nday, intgtsupTestTsupw)
		if math.IsNaN(got) || math.IsInf(got, 0) {
			t.Fatalf("Intgtsup(Nday=%d) returned non-finite value %v", nday, got)
		}
	}

	// 2回目以降の呼び出しでも C版と同じ補間値を返すこと
	// (C版でも2回目の呼び出しが1回目と同一値になることを確認済み)
	for _, ref := range intgtsupCReference {
		got := Intgtsup(Simc, ref.nday, intgtsupTestTsupw)
		if math.Abs(got-ref.expected) > 1e-12 {
			t.Errorf("Intgtsup(Nday=%d) [repeated call] = %.17g, want %.17g (C reference)", ref.nday, got, ref.expected)
		}
	}
}

func TestSpline_EdgeCases(t *testing.T) {
	t.Run("extrapolation beyond range", func(t *testing.T) {
		n := 3
		x := []float64{0, 1, 2, 3}
		y := []float64{0, 1, 4, 9}
		x1 := 5.0 // beyond the range

		h := make([]float64, n+1)
		b := make([]float64, n+1)
		d := make([]float64, n+1)
		g := make([]float64, n+1)
		u := make([]float64, n+1)
		r := make([]float64, n+1)

		// Should not panic and return some value
		result := spline(n, x, y, x1, h, b, d, g, u, r)

		// Just check that it returns a finite number
		if math.IsNaN(result) || math.IsInf(result, 0) {
			t.Errorf("spline() should return finite value for extrapolation, got %v", result)
		}
	})

	t.Run("minimum valid input", func(t *testing.T) {
		n := 2
		x := []float64{0, 1, 2}
		y := []float64{0, 1, 2}
		x1 := 0.5

		h := make([]float64, n+1)
		b := make([]float64, n+1)
		d := make([]float64, n+1)
		g := make([]float64, n+1)
		u := make([]float64, n+1)
		r := make([]float64, n+1)

		result := spline(n, x, y, x1, h, b, d, g, u, r)

		// For linear data, should be exact
		expected := 0.5
		if math.Abs(result-expected) > 1e-10 {
			t.Errorf("spline() = %v, want %v", result, expected)
		}
	})
}