package eeslism

import (
	"fmt"
	"io"
)

// eqsysDayOps は Compoday が機器種別ごとに呼ぶ日・月集計処理の1行分。
// nil の処理は C 版でも呼ばれていない（例: Desi の monint）。
type eqsysDayOps struct {
	name   string                                                              // 種別（読み手のための目印）
	dyint  func(e *EQSYS)                                                      // 日集計値の初期化（xxxdyint）
	monint func(e *EQSYS)                                                      // 月集計値の初期化（xxxmonint）
	day    func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) // 日・月集計（xxxday）
}

// compodayTable は Compoday の種別ごとの処理。
// 表の並び = C 版 eecmpday_s.c の呼び出し順（dyint: 37-50行, monint: 57-69行, day: 75-88行）。
// dyint / monint / day の3つの列挙は C 版でも同じ順序なので1つの表にまとめている。
var compodayTable = []eqsysDayOps{
	{"BOI", func(e *EQSYS) { boidyint(e.Boi) }, func(e *EQSYS) { boimonint(e.Boi) }, // 37/57/75行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			boiday(Simc, Mon, Day, ttmm, e.Boi, Nday, SimDayend)
		}},
	{"REFA", func(e *EQSYS) { refadyint(e.Refa) }, func(e *EQSYS) { refamonint(e.Refa) }, // 38/58/76行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			refaday(Simc, Mon, Day, ttmm, e.Refa, Nday, SimDayend)
		}},
	{"COLL", func(e *EQSYS) { colldyint(e.Coll) }, func(e *EQSYS) { collmonint(e.Coll) }, // 39/59/77行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			collday(Simc, Mon, Day, ttmm, e.Coll, Nday, SimDayend)
		}},
	{"HCC", func(e *EQSYS) { hccdyint(e.Hcc) }, func(e *EQSYS) { hccmonint(e.Hcc) }, // 40/60/78行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			hccday(Simc, Mon, Day, ttmm, e.Hcc, Nday, SimDayend)
		}},
	{"PIPE", func(e *EQSYS) { pipedyint(e.Pipe) }, func(e *EQSYS) { pipemonint(e.Pipe) }, // 41/61/79行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			pipeday(Simc, Mon, Day, ttmm, e.Pipe, Nday, SimDayend)
		}},
	{"HEX", func(e *EQSYS) { hexdyint(e.Hex) }, func(e *EQSYS) { hexmonint(e.Hex) }, // 42/62/80行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			hexday(Simc, Mon, Day, ttmm, e.Hex, Nday, SimDayend)
		}},
	{"STANK", func(e *EQSYS) { stankdyint(e.Stank) }, func(e *EQSYS) { stankmonint(e.Stank) }, // 43/63/81行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			stankday(Simc, Mon, Day, ttmm, e.Stank, Nday, SimDayend)
		}},
	{"PUMP", func(e *EQSYS) { pumpdyint(e.Pump) }, func(e *EQSYS) { pumpmonint(e.Pump) }, // 44/64/82行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			pumpday(Simc, Mon, Day, ttmm, e.Pump, Nday, SimDayend)
		}},
	{"HCLOAD", func(e *EQSYS) { hclddyint(e.Hcload) }, func(e *EQSYS) { hcldmonint(e.Hcload) }, // 45/65/83行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			hcldday(Simc, Mon, Day, ttmm, Nday, SimDayend, e.Hcload)
		}},
	{"STHEAT", func(e *EQSYS) { stheatdyint(e.Stheat) }, func(e *EQSYS) { stheatmonint(e.Stheat) }, // 46/66/84行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			stheatday(Simc, Mon, Day, ttmm, e.Stheat, Nday, SimDayend)
		}},
	{"THEX", func(e *EQSYS) { Thexdyint(e.Thex) }, func(e *EQSYS) { Thexmonint(e.Thex) }, // 47/67/85行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			Thexday(Simc, Mon, Day, ttmm, e.Thex, Nday, SimDayend)
		}},
	{"QMEAS", func(e *EQSYS) { Qmeasdyint(e.Qmeas) }, func(e *EQSYS) { Qmeasmonint(e.Qmeas) }, // 48/68/86行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			Qmeasday(Simc, Mon, Day, ttmm, e.Qmeas, Nday, SimDayend)
		}},
	{"PV", func(e *EQSYS) { PVdyint(e.PVcmp) }, func(e *EQSYS) { PVmonint(e.PVcmp) }, // 49/69/87行
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			PVday(Simc, Mon, Day, ttmm, e.PVcmp, Nday, SimDayend)
		}},
	{"DESI", func(e *EQSYS) { Desidyint(e.Desi) }, nil, // 50/-/88行（C 版に Desimonint の呼び出しは無い）
		func(e *EQSYS, Simc *SIMCONTL, Mon, Day, ttmm, Nday, SimDayend int) {
			Desiday(Simc, Mon, Day, ttmm, e.Desi, Nday, SimDayend)
		}},
}

/* システム要素機器の日集計処理 */
type compodayStateT struct {
	OldDay int
	OldMon int
}

func Compoday(Simc *SIMCONTL, Mon, Day, Nday, ttmm int, Eqsys *EQSYS) {
	SimDayend := Simc.Dayend

	// 日集計
	if Nday != Simc.Runtime.CompodayState.OldDay {
		for _, op := range compodayTable {
			op.dyint(Eqsys)
		}

		Simc.Runtime.CompodayState.OldDay = Nday
	}

	if Mon != Simc.Runtime.CompodayState.OldMon {
		for _, op := range compodayTable {
			if op.monint != nil {
				op.monint(Eqsys)
			}
		}

		Simc.Runtime.CompodayState.OldMon = Mon
	}

	// 日集計
	for _, op := range compodayTable {
		op.day(Eqsys, Simc, Mon, Day, ttmm, Nday, SimDayend)
	}

	// 月集計
	//boimon(Mon, Day, ttmm, Eqsys.Nboi, Eqsys.Boi);
	//refamon(Mon, Day, ttmm, Eqsys.Nrefa, Eqsys.Refa);
	//collmon(Mon, Day, ttmm, Eqsys.Ncoll, Eqsys.Coll);
	//hccmon(Mon, Day, ttmm, Eqsys.Nhcc, Eqsys.Hcc);
	//pipemon(Mon, Day, ttmm, Eqsys.Npipe, Eqsys.Pipe);
	//hexmon(Mon, Day, ttmm, Eqsys.Nhex, Eqsys.Hex);
	//stankmon(Mon, Day, ttmm, Eqsys.Nstank, Eqsys.Stank);
	//pumpmon(Mon, Day, ttmm, Eqsys.Npump, Eqsys.Pump);
	//hcldmon(Mon, Day, ttmm, Eqsys.Nhcload, Eqsys.Hcload);
	//stheatmon(Mon, Day, ttmm, Eqsys.Nstheat, Eqsys.stheat) ;
	//Thexmon(Mon, Day, ttmm, Eqsys.Nthex, Eqsys.Thex) ;
	//Qmeasmon(Mon, Day, ttmm, Eqsys.Nqmeas, Eqsys.Qmeas) ;
	//PVmon(Mon, Day, ttmm, Eqsys.Npv, Eqsys.PVcmp ) ;
}

// eqsysPeriodPrtOps は Compodyprt / Compomonprt が機器種別ごとに呼ぶ印字処理の1行分。
// nil の処理は C 版でも呼ばれていない（例: Desi の monprt）。
type eqsysPeriodPrtOps struct {
	name   string
	dyprt  func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) // 日集計の印字（xxxdyprt）
	monprt func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) // 月集計の印字（xxxmonprt）
}

// compoPrtTable は Compodyprt / Compomonprt の種別ごとの印字処理。
// 表の並び = C 版 eecmpday_s.c の呼び出し順（dyprt: 124-137行・150-163行, monprt: 184-196行・209-221行）。
// Compoday と違い Qmeas が Thex より前に来る点に注意。
var compoPrtTable = []eqsysPeriodPrtOps{
	{"BOI", // 124/184行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { boidyprt(fo, id, e.Boi) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { boimonprt(fo, id, e.Boi) }},
	{"REFA", // 125/185行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { refadyprt(fo, id, e.Refa) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { refamonprt(fo, id, e.Refa) }},
	{"COLL", // 126/186行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { colldyprt(fo, id, e.Coll) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { collmonprt(fo, id, e.Coll) }},
	{"HCC", // 127/187行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { hccdyprt(fo, id, e.Hcc) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { hccmonprt(fo, id, e.Hcc) }},
	{"PIPE", // 128/188行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { pipedyprt(fo, id, e.Pipe) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { pipemonprt(fo, id, e.Pipe) }},
	{"HEX", // 129/189行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { hexdyprt(fo, id, e.Hex) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { hexmonprt(fo, id, e.Hex) }},
	{"STANK", // 130/190行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { stankdyprt(Simc, fo, id, e.Stank) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { stankmonprt(Simc, fo, id, e.Stank) }},
	{"PUMP", // 131/191行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { pumpdyprt(fo, id, e.Pump) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { pumpmonprt(fo, id, e.Pump) }},
	{"HCLOAD", // 132/192行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { hclddyprt(fo, id, e.Hcload) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { hcldmonprt(fo, id, e.Hcload) }},
	{"STHEAT", // 133/193行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { stheatdyprt(Simc, fo, id, e.Stheat) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { stheatmonprt(Simc, fo, id, e.Stheat) }},
	{"QMEAS", // 134/194行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { Qmeasdyprt(fo, id, e.Qmeas) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { Qmeasmonprt(fo, id, e.Qmeas) }},
	{"THEX", // 135/195行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { Thexdyprt(fo, id, e.Thex) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { Thexmonprt(fo, id, e.Thex) }},
	{"PV", // 136/196行
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { PVdyprt(fo, id, e.PVcmp) },
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { PVmonprt(fo, id, e.PVcmp) }},
	{"DESI", // 137/-行（C 版に Desimonprt の呼び出しは無い）
		func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS) { Desidyprt(fo, id, e.Desi) },
		nil},
}

/* システム要素機器の日集計結果出力 */

type compodyprtStateT struct {
	id int
}

func Compodyprt(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	st := &Simc.Runtime.CompodyprtState

	// C 版で2箇所（見出し部・データ部）に同じ並びで書かれている印字列
	prt := func() {
		for _, op := range compoPrtTable {
			op.dyprt(fo, Simc, st.id, Eqsys)
		}

		paneldyprt(fo, st.id, Rdpnl)
	}

	if st.id == 0 {
		ttldyprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			prt()

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			st.id++
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	prt()
}

/* システム要素機器の月集計結果出力 */

type compomonprtStateT struct {
	id int
}

func Compomonprt(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	st := &Simc.Runtime.CompomonprtState

	// C 版で2箇所（見出し部・データ部）に同じ並びで書かれている印字列
	prt := func() {
		for _, op := range compoPrtTable {
			if op.monprt != nil {
				op.monprt(fo, Simc, st.id, Eqsys)
			}
		}

		panelmonprt(fo, st.id, Rdpnl)
	}

	if st.id == 0 {
		ttldyprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			prt()

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			st.id++
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	prt()
}

// compomtprtTable は Compomtprt の種別ごとの印字処理（月・時刻別集計）。
// 表の並び = C 版 eecmpday_s.c の呼び出し順（242-247行・262-267行）。
// 他の集計と並びも対象機器も異なるので独立した表にしている。
var compomtprtTable = []struct {
	name  string
	mtprt func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS, mo, tt int)
}{
	{"STHEAT", func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS, mo, tt int) {
		stheatmtprt(Simc, fo, id, e.Stheat, mo, tt)
	}}, // 242/262行
	{"BOI", func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS, mo, tt int) {
		boimtprt(Simc, fo, id, e.Boi, mo, tt)
	}}, // 243/263行
	{"REFA", func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS, mo, tt int) {
		refamtprt(Simc, fo, id, e.Refa, mo, tt)
	}}, // 244/264行
	{"PUMP", func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS, mo, tt int) {
		pumpmtprt(Simc, fo, id, e.Pump, mo, tt)
	}}, // 245/265行
	{"PV", func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS, mo, tt int) {
		PVmtprt(Simc, fo, id, e.PVcmp, mo, tt)
	}}, // 246/266行
	{"HCLOAD", func(fo io.Writer, Simc *SIMCONTL, id int, e *EQSYS, mo, tt int) {
		hcldmtprt(Simc, fo, id, mo, tt, e.Hcload)
	}}, // 247/267行
}

/* システム要素機器の年集計結果出力 */

type compomtprtStateT struct {
	id int
}

func Compomtprt(fo io.Writer, mrk string, Simc *SIMCONTL, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	st := &Simc.Runtime.CompomtprtState

	// C 版で2箇所（見出し部・データ部）に同じ並びで書かれている印字列
	prt := func(mo, tt int) {
		for _, op := range compomtprtTable {
			op.mtprt(fo, Simc, st.id, Eqsys, mo, tt)
		}

		panelmtprt(Simc, fo, st.id, Rdpnl, mo, tt)
	}

	if st.id == 0 {
		ttlmtprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			prt(0, 0)

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			st.id++
		}
	}

	for mo := 1; mo <= 12; mo++ {
		for tt := 1; tt <= 24; tt++ {
			fmt.Fprintf(fo, "%02d %02d\n", mo, tt)
			prt(mo, tt)
		}
	}
}
