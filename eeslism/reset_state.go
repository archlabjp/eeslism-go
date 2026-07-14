// reset_state.go - グローバル状態変数のリセット
// テスト間の独立性を確保するために使用されます。

package eeslism

// resetPrintStates は印刷・日集計に関するグローバル状態変数をリセットします。
func resetPrintStates() {
	// spline.go
	intgtsupState.ic = 0

	// blroomday.go
	roomdayState.oldday = INAN
	roomdayState.oldMon = INAN
	rmdyprintState.id = 0
	rmmonprintState.id = 0

	// wdprint.go
	wdtsumState.oldday = 0
	wdtsumState.oldMon = 0
	wdtsumState.hrs = 0
	wdtsumState.hrsm = 0
	wdtsumState.cffWh = 0.0

	// blrmprint.go
	rmsfprintState.ic = 0
	rmsfqprintState.ic = 0
	rmsfaprintState.ic = 0
	dysfprintState.ic = 0
	shdprintState.ic = 0
	wallprintState.ic = 0
	pcmprintState.ic = 0
	qrmprintState.ic = 0
	dyqrmprintState.ic = 0
	qrmsumState.oldday = 0

	// eeprint_s.go
	eeprintdState.ic = 0

	// wdprint.go
	wdtdprintState.ic = 0
	wdtprintState.ic = 0
	wdtmprintState.ic = 0

	// blrmaceqcf.go
	rmhtrcfState.count = 0

	// eecmpday_s.go
	compodayState.OldDay = 0
	compodayState.OldMon = 0
	compodyprtState.id = 0
	compomonprtState.id = 0
	compomtprtState.id = 0

	// blrmqprt.go
	rmpnlprintState.id = 0

	// eevcdat.go
	vcfinputState.Mon = 0
	vcfinputState.Day = 0
	vcfinputState.Time = 0

	// eepthprt.go
	pathprintState.id = 0

	// mcrefas.go
	refadataState.hpch = nil

	// eecmpprt_s.go
	hcmpprintState.id = 0
	hstkprintState.id = 0

	// u_sun.go
	solposState.Sdecl = 0.0
	solposState.Sld = 0.0
	solposState.Cld = 0.0
	solposState.Ttprev = 25.0

	// bltcomfrt.go
	rmotsetState.Pint = 0
	fotinitState.init = 'i'

	// blhelm.go
	helmprintState.id = 0
	helmsurfprintState.id = 0
	helmdyState.oldday = -1
	helmdyprintState.id = 0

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
	gtsupwState.ic = 0
	hspwdreadState.ic = 0
	hspwdreadState.recl = 0

	// blsrprint.go
	pmvprintState.count = 0
	rmevprintState.count = 0
}
