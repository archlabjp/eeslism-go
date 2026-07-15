// reset_state.go - グローバル状態変数のリセット
// テスト間の独立性を確保するために使用されます。

package eeslism

// resetPrintStates は印刷・日集計に関するグローバル状態変数をリセットします。
func resetPrintStates() {
	// wdprint.go
	wdtsumState.oldday = 0
	wdtsumState.oldMon = 0
	wdtsumState.hrs = 0
	wdtsumState.hrsm = 0
	wdtsumState.cffWh = 0.0

	// blrmprint.go
	qrmsumState.oldday = 0

	// wdprint.go
	wdtprintState.ic = 0

	// wdread.go
	weatherdtState.ptt = 25
	weatherdtState.nc = 0
	weatherdtState.decl = 0.0
	weatherdtState.E = 0.0
	weatherdtState.tas = 0.0
	weatherdtState.timedg = 0.0
	// weatherdtState.dt, weatherdtState.dtL は配列なのでゼロクリアが必要
	for i := range weatherdtState.dt {
		for j := range weatherdtState.dt[i] {
			weatherdtState.dt[i][j] = 0.0
			weatherdtState.dtL[i][j] = 0.0
		}
	}
	hspwdreadState.ic = 0
	hspwdreadState.recl = 0
}
