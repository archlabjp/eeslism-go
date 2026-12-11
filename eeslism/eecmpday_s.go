package eeslism

import (
	"fmt"
	"io"
)

/* システム要素機器の日集計処理 */
type compodayStateT struct {
	OldDay int
	OldMon int
}

func Compoday(Simc *SIMCONTL, Mon, Day, Nday, ttmm int, Eqsys *EQSYS) {
	SimDayend := Simc.Dayend

	// 日集計
	if Nday != Simc.Runtime.CompodayState.OldDay {
		boidyint(Eqsys.Boi)
		refadyint(Eqsys.Refa)
		colldyint(Eqsys.Coll)
		hccdyint(Eqsys.Hcc)
		pipedyint(Eqsys.Pipe)
		hexdyint(Eqsys.Hex)
		stankdyint(Eqsys.Stank)
		pumpdyint(Eqsys.Pump)
		hclddyint(Eqsys.Hcload)
		stheatdyint(Eqsys.Stheat)
		Thexdyint(Eqsys.Thex)
		Qmeasdyint(Eqsys.Qmeas)
		PVdyint(Eqsys.PVcmp)
		Desidyint(Eqsys.Desi)

		Simc.Runtime.CompodayState.OldDay = Nday
	}

	if Mon != Simc.Runtime.CompodayState.OldMon {
		boimonint(Eqsys.Boi)
		refamonint(Eqsys.Refa)
		collmonint(Eqsys.Coll)
		hccmonint(Eqsys.Hcc)
		pipemonint(Eqsys.Pipe)
		hexmonint(Eqsys.Hex)
		stankmonint(Eqsys.Stank)
		pumpmonint(Eqsys.Pump)
		hcldmonint(Eqsys.Hcload)
		stheatmonint(Eqsys.Stheat)
		Thexmonint(Eqsys.Thex)
		Qmeasmonint(Eqsys.Qmeas)
		PVmonint(Eqsys.PVcmp)

		Simc.Runtime.CompodayState.OldMon = Mon
	}

	// 日集計
	boiday(Simc, Mon, Day, ttmm, Eqsys.Boi, Nday, SimDayend)
	refaday(Simc, Mon, Day, ttmm, Eqsys.Refa, Nday, SimDayend)
	collday(Simc, Mon, Day, ttmm, Eqsys.Coll, Nday, SimDayend)
	hccday(Simc, Mon, Day, ttmm, Eqsys.Hcc, Nday, SimDayend)
	pipeday(Simc, Mon, Day, ttmm, Eqsys.Pipe, Nday, SimDayend)
	hexday(Simc, Mon, Day, ttmm, Eqsys.Hex, Nday, SimDayend)
	stankday(Simc, Mon, Day, ttmm, Eqsys.Stank, Nday, SimDayend)
	pumpday(Simc, Mon, Day, ttmm, Eqsys.Pump, Nday, SimDayend)
	hcldday(Simc, Mon, Day, ttmm, Nday, SimDayend, Eqsys.Hcload)
	stheatday(Simc, Mon, Day, ttmm, Eqsys.Stheat, Nday, SimDayend)
	Thexday(Simc, Mon, Day, ttmm, Eqsys.Thex, Nday, SimDayend)
	Qmeasday(Simc, Mon, Day, ttmm, Eqsys.Qmeas, Nday, SimDayend)
	PVday(Simc, Mon, Day, ttmm, Eqsys.PVcmp, Nday, SimDayend)
	Desiday(Simc, Mon, Day, ttmm, Eqsys.Desi, Nday, SimDayend)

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

/* システム要素機器の日集計結果出力 */

type compodyprtStateT struct {
	id int
}

func Compodyprt(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	if Simc.Runtime.CompodyprtState.id == 0 {
		ttldyprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			boidyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Boi)
			refadyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Refa)
			colldyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Coll)
			hccdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Hcc)
			pipedyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Pipe)
			hexdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Hex)
			stankdyprt(Simc, fo, Simc.Runtime.CompodyprtState.id, Eqsys.Stank)
			pumpdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Pump)
			hclddyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Hcload)
			stheatdyprt(Simc, fo, Simc.Runtime.CompodyprtState.id, Eqsys.Stheat)
			Qmeasdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Qmeas)
			Thexdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Thex)
			PVdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.PVcmp)
			Desidyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Desi)

			paneldyprt(fo, Simc.Runtime.CompodyprtState.id, Rdpnl)

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			Simc.Runtime.CompodyprtState.id++
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	boidyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Boi)
	refadyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Refa)
	colldyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Coll)
	hccdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Hcc)
	pipedyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Pipe)
	hexdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Hex)
	stankdyprt(Simc, fo, Simc.Runtime.CompodyprtState.id, Eqsys.Stank)
	pumpdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Pump)
	hclddyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Hcload)
	stheatdyprt(Simc, fo, Simc.Runtime.CompodyprtState.id, Eqsys.Stheat)
	Qmeasdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Qmeas)
	Thexdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Thex)
	PVdyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.PVcmp)
	Desidyprt(fo, Simc.Runtime.CompodyprtState.id, Eqsys.Desi)

	paneldyprt(fo, Simc.Runtime.CompodyprtState.id, Rdpnl)

}

/* システム要素機器の月集計結果出力 */

type compomonprtStateT struct {
	id int
}

func Compomonprt(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	if Simc.Runtime.CompomonprtState.id == 0 {
		ttldyprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			boimonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Boi)
			refamonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Refa)
			collmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Coll)
			hccmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Hcc)
			pipemonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Pipe)
			hexmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Hex)
			stankmonprt(Simc, fo, Simc.Runtime.CompomonprtState.id, Eqsys.Stank)
			pumpmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Pump)
			hcldmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Hcload)
			stheatmonprt(Simc, fo, Simc.Runtime.CompomonprtState.id, Eqsys.Stheat)
			Qmeasmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Qmeas)
			Thexmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Thex)
			PVmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.PVcmp)

			panelmonprt(fo, Simc.Runtime.CompomonprtState.id, Rdpnl)

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			Simc.Runtime.CompomonprtState.id++
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	boimonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Boi)
	refamonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Refa)
	collmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Coll)
	hccmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Hcc)
	pipemonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Pipe)
	hexmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Hex)
	stankmonprt(Simc, fo, Simc.Runtime.CompomonprtState.id, Eqsys.Stank)
	pumpmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Pump)
	hcldmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Hcload)
	stheatmonprt(Simc, fo, Simc.Runtime.CompomonprtState.id, Eqsys.Stheat)
	Qmeasmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Qmeas)
	Thexmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.Thex)
	PVmonprt(fo, Simc.Runtime.CompomonprtState.id, Eqsys.PVcmp)

	panelmonprt(fo, Simc.Runtime.CompomonprtState.id, Rdpnl)
}

/* システム要素機器の年集計結果出力 */

type compomtprtStateT struct {
	id int
}

func Compomtprt(fo io.Writer, mrk string, Simc *SIMCONTL, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	if Simc.Runtime.CompomtprtState.id == 0 {
		ttlmtprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			stheatmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Stheat, 0, 0)
			boimtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Boi, 0, 0)
			refamtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Refa, 0, 0)
			pumpmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Pump, 0, 0)
			PVmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.PVcmp, 0, 0)
			hcldmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, 0, 0, Eqsys.Hcload)
			panelmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Rdpnl, 0, 0)

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			Simc.Runtime.CompomtprtState.id++
		}
	}

	for mo := 1; mo <= 12; mo++ {
		for tt := 1; tt <= 24; tt++ {
			fmt.Fprintf(fo, "%02d %02d\n", mo, tt)
			stheatmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Stheat, mo, tt)
			boimtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Boi, mo, tt)
			refamtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Refa, mo, tt)
			pumpmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.Pump, mo, tt)
			PVmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Eqsys.PVcmp, mo, tt)
			hcldmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, mo, tt, Eqsys.Hcload)
			panelmtprt(Simc, fo, Simc.Runtime.CompomtprtState.id, Rdpnl, mo, tt)
		}
	}
}
