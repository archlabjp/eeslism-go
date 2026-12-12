package eeslism

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

func TestMatmalv(t *testing.T) {
	tests := []struct {
		name     string
		A        []float64
		V        []float64
		N        int
		n        int
		expected []float64
	}{
		{
			name: "2x2 matrix multiplication",
			A: []float64{
				1, 2,
				3, 4,
			},
			V:        []float64{5, 6},
			N:        2,
			n:        2,
			expected: []float64{17, 39}, // [1*5+2*6, 3*5+4*6] = [17, 39]
		},
		{
			name: "3x3 matrix multiplication",
			A: []float64{
				1, 2, 3,
				4, 5, 6,
				7, 8, 9,
			},
			V:        []float64{1, 2, 3},
			N:        3,
			n:        3,
			expected: []float64{14, 32, 50}, // [1+4+9, 4+10+18, 7+16+27]
		},
		{
			name: "identity matrix",
			A: []float64{
				1, 0,
				0, 1,
			},
			V:        []float64{5, 7},
			N:        2,
			n:        2,
			expected: []float64{5, 7}, // Identity matrix should return original vector
		},
		{
			name: "zero matrix",
			A: []float64{
				0, 0,
				0, 0,
			},
			V:        []float64{5, 7},
			N:        2,
			n:        2,
			expected: []float64{0, 0}, // Zero matrix should return zero vector
		},
		{
			name: "single element",
			A:        []float64{3},
			V:        []float64{4},
			N:        1,
			n:        1,
			expected: []float64{12}, // 3 * 4 = 12
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			T := make([]float64, tt.n)
			Matmalv(tt.A, tt.V, tt.N, tt.n, T)

			for i := 0; i < tt.n; i++ {
				if math.Abs(T[i]-tt.expected[i]) > 1e-10 {
					t.Errorf("Matmalv() result[%d] = %v, want %v", i, T[i], tt.expected[i])
				}
			}
		})
	}
}

func TestMatinit(t *testing.T) {
	t.Run("initialize float array", func(t *testing.T) {
		A := []float64{1.5, 2.7, 3.9, 4.1}
		N := 4

		matinit(A, N)

		for i := 0; i < N; i++ {
			if A[i] != 0.0 {
				t.Errorf("matinit() A[%d] = %v, want 0.0", i, A[i])
			}
		}
	})

	t.Run("empty array", func(t *testing.T) {
		var A []float64
		N := 0

		// Should not panic
		matinit(A, N)
	})
}

func TestImatinit(t *testing.T) {
	t.Run("initialize int array", func(t *testing.T) {
		A := []int{1, 2, 3, 4, 5}
		N := 5

		imatinit(A, N)

		for i := 0; i < N; i++ {
			if A[i] != 0 {
				t.Errorf("imatinit() A[%d] = %v, want 0", i, A[i])
			}
		}
	})

	t.Run("empty array", func(t *testing.T) {
		var A []int
		N := 0

		// Should not panic
		imatinit(A, N)
	})
}

func TestMatinitx(t *testing.T) {
	tests := []struct {
		name  string
		A     []float64
		N     int
		x     float64
		check func([]float64, int, float64) bool
	}{
		{
			name: "initialize with positive value",
			A:    []float64{1, 2, 3, 4},
			N:    4,
			x:    5.5,
			check: func(A []float64, N int, x float64) bool {
				for i := 0; i < N; i++ {
					if A[i] != x {
						return false
					}
				}
				return true
			},
		},
		{
			name: "initialize with negative value",
			A:    []float64{1, 2, 3},
			N:    3,
			x:    -2.7,
			check: func(A []float64, N int, x float64) bool {
				for i := 0; i < N; i++ {
					if A[i] != x {
						return false
					}
				}
				return true
			},
		},
		{
			name: "initialize with zero",
			A:    []float64{1, 2},
			N:    2,
			x:    0.0,
			check: func(A []float64, N int, x float64) bool {
				for i := 0; i < N; i++ {
					if A[i] != x {
						return false
					}
				}
				return true
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matinitx(tt.A, tt.N, tt.x)

			if !tt.check(tt.A, tt.N, tt.x) {
				t.Errorf("matinitx() failed to initialize array with value %v", tt.x)
			}
		})
	}
}

func TestMatcpy(t *testing.T) {
	tests := []struct {
		name string
		A    []float64
		N    int
	}{
		{
			name: "copy positive values",
			A:    []float64{1.1, 2.2, 3.3, 4.4},
			N:    4,
		},
		{
			name: "copy negative values",
			A:    []float64{-1.5, -2.7, -3.9},
			N:    3,
		},
		{
			name: "copy mixed values",
			A:    []float64{-1.0, 0.0, 1.0, 2.5, -3.7},
			N:    5,
		},
		{
			name: "single element",
			A:    []float64{42.0},
			N:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			B := make([]float64, tt.N)
			
			matcpy(tt.A, B, tt.N)

			for i := 0; i < tt.N; i++ {
				if B[i] != tt.A[i] {
					t.Errorf("matcpy() B[%d] = %v, want %v", i, B[i], tt.A[i])
				}
			}

			// Verify that modifying B doesn't affect A
			if tt.N > 0 {
				originalA0 := tt.A[0]
				B[0] = 999.0
				if tt.A[0] != originalA0 {
					t.Errorf("matcpy() should create independent copy, but A was modified")
				}
			}
		})
	}

	t.Run("empty array", func(t *testing.T) {
		var A, B []float64
		N := 0

		// Should not panic
		matcpy(A, B, N)
	})
}

func TestMatrixOperationsConsistency(t *testing.T) {
	t.Run("matinit and matinitx consistency", func(t *testing.T) {
		A1 := []float64{1, 2, 3, 4}
		A2 := []float64{1, 2, 3, 4}
		N := 4

		matinit(A1, N)
		matinitx(A2, N, 0.0)

		for i := 0; i < N; i++ {
			if A1[i] != A2[i] {
				t.Errorf("matinit and matinitx(0.0) should produce same result, but A1[%d]=%v, A2[%d]=%v", 
					i, A1[i], i, A2[i])
			}
		}
	})

	t.Run("matcpy preserves values", func(t *testing.T) {
		A := []float64{1.1, 2.2, 3.3}
		B := make([]float64, 3)
		C := make([]float64, 3)
		N := 3

		// Copy A to B
		matcpy(A, B, N)
		// Copy B to C
		matcpy(B, C, N)

		for i := 0; i < N; i++ {
			if A[i] != C[i] {
				t.Errorf("Double copy should preserve values, but A[%d]=%v, C[%d]=%v",
					i, A[i], i, C[i])
			}
		}
	})
}

func TestMatfiprint(t *testing.T) {
	tests := []struct {
		name     string
		N        int
		a        []float64
		expected string
	}{
		{
			name:     "2x2 matrix",
			N:        2,
			a:        []float64{1, 2, 3, 4},
			expected: "1 2 \n3 4 \n",
		},
		{
			name:     "1x1 matrix",
			N:        1,
			a:        []float64{5},
			expected: "5 \n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			Matfiprint(&buf, "%g ", tt.N, tt.a)
			if buf.String() != tt.expected {
				t.Errorf("Matfiprint() = %q, want %q", buf.String(), tt.expected)
			}
		})
	}
}

func TestMatprint(t *testing.T) {
	// stdoutへの出力のみのため、パニックしないことを確認する
	t.Run("2x2 matrix", func(t *testing.T) {
		Matprint(io.Discard, "%.2g  ", 2, []float64{1, 2, 3, 4})
	})
	t.Run("3x3 matrix", func(t *testing.T) {
		Matprint(io.Discard, "%g ", 3, []float64{1, 2, 3, 4, 5, 6, 7, 8, 9})
	})
}

func TestMatfprint(t *testing.T) {
	// stdoutへの出力のみのため、パニックしないことを確認する
	t.Run("2x2 matrix", func(t *testing.T) {
		Matfprint(io.Discard, "%g ", 2, []float64{1, 2, 3, 4})
	})
}

func TestSeqprint(t *testing.T) {
	// stdoutへの出力のみのため、パニックしないことを確認する
	t.Run("2x2 system", func(t *testing.T) {
		Seqprint(io.Discard, "%g ", 2, []float64{2, 1, 1, 3}, "%g", []float64{5, 10})
	})
}

// TestMatinv_SingularMessage は特異行列のときのエラーメッセージが C版 matinv と
// 一致することを確認する。
//
// C版はピボット探索ループ `for (i = ipv; i < m; i++)` を抜けた後の i を出すため、
// どの ipv で特異が見つかっても i は常に m になる(ipv ではない)。
// 期待値は open_eeslism/Source/lib/u_inv.c をそのままコンパイルし、Eprint/preexit
// 等だけをスタブにしたハーネスで実行して得た出力(exit code 15)である。
func TestMatinv_SingularMessage(t *testing.T) {
	tests := []struct {
		name    string
		a       []float64
		n, m    int
		s       string
		wantOut string // Matprint による標準出力(C版 matprint と同じ)
		wantMsg string
	}{
		{
			name: "zero first column (singular at ipv=0)",
			a:    []float64{0, 1, 2, 0, 3, 4, 0, 5, 6},
			n:    3, m: 3, s: "<case1>",
			wantOut: "\n0  1  2  \n0  3  4  \n0  5  6  \n",
			wantMsg: "対角要素に０があります  matrix=3x3  i=3  [<case1>]",
		},
		{
			name: "zero last column (singular at ipv=2)",
			a:    []float64{1, 2, 0, 3, 4, 0, 5, 6, 0},
			n:    3, m: 3, s: "<case2>",
			wantOut: "\n1  2  0  \n3  4  0  \n5  6  0  \n",
			wantMsg: "対角要素に０があります  matrix=3x3  i=3  [<case2>]",
		},
		{
			// n > m(行の間隔が使用寸法より大きい)。C版は mattemp に a の先頭
			// m*m 要素を詰めてコピーするため、表示される行列は a の先頭 9 要素。
			name: "stride n=4, m=3 (singular at ipv=1)",
			a:    []float64{1, 2, 0, 99, 3, 6, 1, 99, 0, 0, 0, 99},
			n:    4, m: 3, s: "<case3>",
			wantOut: "\n1  2  0  \n99  3  6  \n1  99  0  \n",
			wantMsg: "対角要素に０があります  matrix=3x3  i=3  [<case3>]",
		},
		{
			name: "1x1 zero without label",
			a:    []float64{0},
			n:    1, m: 1, s: "",
			wantOut: "\n0  \n",
			wantMsg: "対角要素に０があります  matrix=1x1  i=1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Matinv 自身は何も出力せず、C版が標準出力に出していた行列表示を
			// EprintError.Pre に入れて返す(EprintErr が Eprint の直前に出す)。
			var err error
			out := captureStdout(t, func() {
				err = Matinv(tt.a, tt.n, tt.m, tt.s)
			})
			if out != "" {
				t.Errorf("Matinv() stdout = %q, want empty", out)
			}
			var e *EprintError
			if !errors.As(err, &e) {
				t.Fatalf("Matinv() error = %v, want *EprintError", err)
			}
			if e.Pre != tt.wantOut {
				t.Errorf("Matinv() Pre = %q, want %q", e.Pre, tt.wantOut)
			}
			if e.Key != "<matinv>" {
				t.Errorf("Key = %q, want %q", e.Key, "<matinv>")
			}
			if e.Msg != tt.wantMsg {
				t.Errorf("Msg = %q, want %q", e.Msg, tt.wantMsg)
			}
		})
	}
}

// TestMatinvExit_ExitCode は特異行列で matinvExit が C版と同じ文言を標準出力に出し、
// C版と同じ終了コード(EXIT_MATINV = 15)の *ExitError で処理を打ち切ることを確認する。
// 以前は os.Exit していたため子プロセスで検証していたが、eeslismExit が panic に
// なったのでプロセス内で検証できる。
func TestMatinvExit_ExitCode(t *testing.T) {
	var ee *ExitError
	var stdout strings.Builder
	ee = catchExitError(t, func() {
		err := Matinv([]float64{1, 2, 0, 3, 4, 0, 5, 6, 0}, 3, 3, "<Syseqv>")
		matinvExit(msgOut{Stdout: &stdout}, err)
	})
	out := stdout.String()
	if ee == nil {
		t.Fatal("matinvExit did not stop with *ExitError")
	}
	if ee.Code != EXIT_MATINV {
		t.Errorf("exit code = %d, want %d", ee.Code, EXIT_MATINV)
	}
	want := "\n1  2  0  \n3  4  0  \n5  6  0  \n" +
		"xxx <matinv> xxx 対角要素に０があります  matrix=3x3  i=3  [<Syseqv>]\n" +
		"Press Hit Return Key .......\n"
	if out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}
