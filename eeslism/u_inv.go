package eeslism

import (
	"fmt"
	"io"
	"os"
)

///* ------------------------------------------------
//
// 逆行列の計算
//
//*/

/* ========= ガウスジョルダン法の関数====================== */

func Matinv(a []float64, n, m int, s string) {
	row := make([]int, m)
	mattemp := make([]float64, m*m)

	matcpy(a, mattemp, m*m)

	for ipv := 0; ipv < m; ipv++ {
		/* ---- 最大値探索 ---------------------------- */
		big := 0.0
		pivot_row := ipv
		for i := ipv; i < m; i++ {
			if mathAbs(a[i*n+ipv]) > big {
				big = mathAbs(a[i*n+ipv])
				pivot_row = i
			}
		}
		if big == 0.0 {
			var E string
			if s != "" {
				E = fmt.Sprintf("対角要素に０があります  matrix=%dx%d  i=%d  [%s]", m, m, ipv, s)
			} else {
				E = fmt.Sprintf("対角要素に０があります  matrix=%dx%d  i=%d", m, m, ipv)
			}
			Matprint("%.2g  ", m, mattemp)
			Eprint("<matinv>", E)
			Preexit()
			os.Exit(EXIT_MATINV)
		}
		row[ipv] = pivot_row

		/* ---- 行の入れ替え -------------------------- */
		if ipv != pivot_row {
			for i := 0; i < m; i++ {
				temp := a[ipv*n+i]
				a[ipv*n+i] = a[pivot_row*n+i]
				a[pivot_row*n+i] = temp
			}
		}

		/* ---- 対角成分=1(ピボット行の処理) ---------- */
		inv_pivot := 1.0 / a[ipv*n+ipv]
		a[ipv*n+ipv] = 1.0
		for j := 0; j < m; j++ {
			a[ipv*n+j] *= inv_pivot
		}

		/* ---- ピボット列=0(ピボット行以外の処理) ---- */
		for i := 0; i < m; i++ {
			if i != ipv {
				temp := a[i*n+ipv]
				a[i*n+ipv] = 0.0
				for j := 0; j < m; j++ {
					a[i*n+j] -= temp * a[ipv*n+j]
				}
			}
		}
	}

	/* ---- 列の入れ替え(逆行列) -------------------------- */
	for j := m - 1; j >= 0; j-- {
		if j != row[j] {
			for i := 0; i < m; i++ {
				temp := a[i*n+j]
				a[i*n+j] = a[i*n+row[j]]
				a[i*n+row[j]] = temp
			}
		}
	}
}

// /* -----------------------------------------------------
//
// 正方行列の出力
// */
func Matprint(format string, N int, a []float64) {
	fmt.Println()
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			fmt.Printf(format, a[i*N+j])
		}
		fmt.Println()
	}
}

// /* -----------------------------------------------------
//
// 正方行列のファイル出力
// */
func Matfiprint(f io.Writer, fmtStr string, N int, a []float64) {
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			fmt.Fprintf(f, fmtStr, a[i*N+j])
		}
		fmt.Fprintln(f)
	}
}

// /* -----------------------------------------------------
//
// 正方行列の出力 （単精度）
// */
func Matfprint(fmtStr string, N int, a []float64) {
	fmt.Printf("\n")
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			fmt.Printf(fmtStr, a[i*N+j])
		}
		fmt.Printf("\n")
	}
}

// /* -----------------------------------------------------
//
// 連立一次方程式の係数行列及び右辺の出力
//
// */
func Seqprint(fmt1 string, N int, a []float64, fmt2 string, c []float64) {
	fmt.Println("--- seqprint")
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			fmt.Printf(fmt1, a[i*N+j])
		}
		fmt.Print("  c=")
		fmt.Printf(fmt2, c[i])
		fmt.Println()
	}
}

// /* ---------------------------------------------- */
//
// /*
// 行列の掛け算
//
// (T)=[A](V)
// N:宣言寸法　　n:使用寸法
// */
func Matmalv(A []float64, V []float64, N int, n int, T []float64) {
	for i := 0; i < n; i++ {
		var sum float64 = 0.0
		a := A[i*N : (i+1)*N]
		for j := 0; j < n; j++ {
			sum += a[j] * V[j]
		}
		T[i] = sum
	}
}

/****************************************************************/
//		行列の０初期化
/****************************************************************/
func matinit(A []float64, N int) {
	for i := 0; i < N; i++ {
		A[i] = 0.0
	}
}

func imatinit(A []int, N int) {
	for i := 0; i < N; i++ {
		A[i] = 0
	}
}

/****************************************************************/
//		行列の数値初期化
/****************************************************************/
func matinitx(A []float64, N int, x float64) {
	for i := 0; i < N; i++ {
		A[i] = x
	}
}

/****************************************************************/
//		行列のコピー
/****************************************************************/
func matcpy(A []float64, B []float64, N int) {
	for i := 0; i < N; i++ {
		B[i] = A[i]
	}
}
