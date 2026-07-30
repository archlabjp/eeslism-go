package eeslism

import (
	"math"
	"testing"
)

func TestQcoils(t *testing.T) {
	const tol = 1e-9

	tests := []struct {
		name string
		Et   ACS
		Tai  float64
		xai  float64
		Twi  float64
		want float64
	}{
		{
			name: "all_terms",
			Et:   ACS{W: 2.0, T: 1.5, X: 0.5, C: 3.0},
			Tai:  25.0,
			xai:  0.01,
			Twi:  7.0,
			// 2.0*7.0 - 1.5*25.0 - 0.5*0.01 - 3.0 = 14 - 37.5 - 0.005 - 3 = -26.505
			want: -26.505,
		},
		{
			name: "zero_coeffs",
			Et:   ACS{W: 0.0, T: 0.0, X: 0.0, C: 0.0},
			Tai:  25.0,
			xai:  0.01,
			Twi:  7.0,
			want: 0.0,
		},
		{
			name: "only_W",
			Et:   ACS{W: 10.0, T: 0.0, X: 0.0, C: 0.0},
			Tai:  25.0,
			xai:  0.01,
			Twi:  7.0,
			// 10.0*7.0 = 70.0
			want: 70.0,
		},
		{
			name: "negative_inputs",
			Et:   ACS{W: 1.2, T: 0.8, X: 0.3, C: -2.0},
			Tai:  -5.0,
			xai:  0.005,
			Twi:  -1.0,
			// 1.2*-1 - 0.8*-5 - 0.3*0.005 - (-2.0) = -1.2 + 4.0 - 0.0015 + 2.0 = 4.7985
			want: 4.7985,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Qcoils(tt.Et, tt.Tai, tt.xai, tt.Twi)
			if math.Abs(got-tt.want) > tol {
				t.Errorf("Qcoils(%+v, %g, %g, %g) = %g, want %g",
					tt.Et, tt.Tai, tt.xai, tt.Twi, got, tt.want)
			}
		})
	}
}

func TestQcoill(t *testing.T) {
	// 相対許容誤差: Ro が大きいため絶対誤差ではなく相対で判定
	const relTol = 1e-12

	tests := []struct {
		name string
		Ex   ACS
		Tai  float64
		xai  float64
		Twi  float64
		want float64
	}{
		{
			name: "all_terms",
			Ex:   ACS{W: 2.0, T: 1.5, X: 0.5, C: 3.0},
			Tai:  25.0,
			xai:  0.01,
			Twi:  7.0,
			// inner = 2.0*7.0 - 1.5*25.0 - 0.5*0.01 - 3.0 = -26.505
			// Ro * inner = 2501000.0 * -26.505
			want: Ro * -26.505,
		},
		{
			name: "zero_coeffs",
			Ex:   ACS{W: 0.0, T: 0.0, X: 0.0, C: 0.0},
			Tai:  25.0,
			xai:  0.01,
			Twi:  7.0,
			want: 0.0,
		},
		{
			name: "only_X",
			Ex:   ACS{W: 0.0, T: 0.0, X: 4.0, C: 0.0},
			Tai:  25.0,
			xai:  0.012,
			Twi:  7.0,
			// inner = -4.0*0.012 = -0.048
			// Ro * -0.048
			want: Ro * -0.048,
		},
		{
			name: "negative_inputs",
			Ex:   ACS{W: 1.2, T: 0.8, X: 0.3, C: -2.0},
			Tai:  -5.0,
			xai:  0.005,
			Twi:  -1.0,
			// inner = 1.2*-1 - 0.8*-5 - 0.3*0.005 - (-2.0) = 4.7985
			want: Ro * 4.7985,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Qcoill(tt.Ex, tt.Tai, tt.xai, tt.Twi)
			if tt.want == 0.0 {
				if math.Abs(got) > 1e-6 {
					t.Errorf("Qcoill(%+v, %g, %g, %g) = %g, want 0",
						tt.Ex, tt.Tai, tt.xai, tt.Twi, got)
				}
				return
			}
			if math.Abs((got-tt.want)/tt.want) > relTol {
				t.Errorf("Qcoill(%+v, %g, %g, %g) = %g, want %g",
					tt.Ex, tt.Tai, tt.xai, tt.Twi, got, tt.want)
			}
		})
	}
}
