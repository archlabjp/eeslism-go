package eeslism

import (
	"fmt"
	"io"
	"strings"
)

///* ------------------------------------------------
//
// 逆行列の計算
//
//*/

/* ========= ガウスジョルダン法の関数====================== */

// Matinv は a の左上 m×m(行の間隔 n)を逆行列で置き換える。
//
// ピボットが 0 で逆行列が求まらないとき、C版はその場で行列を表示(Matprint)し、
// Eprint("<matinv>", ...) を出して exit(EXIT_MATINV) する。Go版の Matinv は
// 出力先(SIMCONTL.Ferr)を持たない計算関数なので、行列の表示(標準出力)までを行い、
// Eprint するメッセージを *EprintError として返す。呼び出し側は matinvExit で
// C版と同じ文言を出して EXIT_MATINV で終了する。
func Matinv(a []float64, n, m int, s string) error {
	row := make([]int, m)
	mattemp := make([]float64, m*m)

	matcpy(a, mattemp, m*m)

	for ipv := 0; ipv < m; ipv++ {
		/* ---- 最大値探索 ---------------------------- */
		// C版と同じく i を探索ループの外で宣言する。特異時のエラーメッセージは
		// ループ脱出後の i(= m)を出す(ipv ではない)。
		var i int
		big := 0.0
		pivot_row := ipv
		for i = ipv; i < m; i++ {
			if mathAbs(a[i*n+ipv]) > big {
				big = mathAbs(a[i*n+ipv])
				pivot_row = i
			}
		}
		if big == 0.0 {
			var E string
			if s != "" {
				E = fmt.Sprintf("対角要素に０があります  matrix=%dx%d  i=%d  [%s]", m, m, i, s)
			} else {
				E = fmt.Sprintf("対角要素に０があります  matrix=%dx%d  i=%d", m, m, i)
			}
			// C版はここで行列を標準出力に出してから Eprint する。Matinv は出力先を
			// 持たないので、行列の表示を EprintError.Pre に入れて返し、
			// 呼び出し側の EprintErr(matinvExit)が Eprint の直前に出す。
			var pre strings.Builder
			Matprint(&pre, "%.2g  ", m, mattemp)
			return &EprintError{Key: "<matinv>", Msg: E, Pre: pre.String()}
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
	return nil
}

// matinvExit は Matinv が返したエラーを C版 matinv と同じ文言
// (`xxx <matinv> xxx 対角要素に０があります ...`)で標準出力と ferr に出し、
// EXIT_MATINV で終了する(C版 matinv の Eprint → preexit → exit に対応)。
// err が nil なら何もしない。
func matinvExit(ferr msgOut, err error) {
	if err == nil {
		return
	}
	EprintErr(ferr, err)
	Preexit(ferr.stdout())
	eeslismExit(EXIT_MATINV)
}

// /* -----------------------------------------------------
//
// 正方行列の出力
// */
func Matprint(stdout io.Writer, format string, N int, a []float64) {
	fmt.Fprintln(stdout)
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			fmt.Fprintf(stdout, format, a[i*N+j])
		}
		fmt.Fprintln(stdout)
	}
}

// /* -----------------------------------------------------
//
// 正方行列のファイル出力
// */
func Matfiprint(f io.Writer, fmtStr string, N int, a []float64) {
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			cfprintf(f, fmtStr, a[i*N+j])
		}
		fmt.Fprintln(f)
	}
}

// /* -----------------------------------------------------
//
// 正方行列の出力 （単精度）
// */
func Matfprint(stdout io.Writer, fmtStr string, N int, a []float64) {
	fmt.Fprintf(stdout, "\n")
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			fmt.Fprintf(stdout, fmtStr, a[i*N+j])
		}
		fmt.Fprintf(stdout, "\n")
	}
}

// /* -----------------------------------------------------
//
// 連立一次方程式の係数行列及び右辺の出力
//
// */
func Seqprint(stdout io.Writer, fmt1 string, N int, a []float64, fmt2 string, c []float64) {
	fmt.Fprintln(stdout, "--- seqprint")
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			fmt.Fprintf(stdout, fmt1, a[i*N+j])
		}
		fmt.Fprint(stdout, "  c=")
		fmt.Fprintf(stdout, fmt2, c[i])
		fmt.Fprintln(stdout)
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
