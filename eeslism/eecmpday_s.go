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

var compodayState = compodayStateT{OldDay: 0, OldMon: 0}

func Compoday(Mon, Day, Nday, ttmm int, Eqsys *EQSYS, SimDayend int) {

	// 日集計
	if Nday != compodayState.OldDay {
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

		compodayState.OldDay = Nday
	}

	if Mon != compodayState.OldMon {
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

		compodayState.OldMon = Mon
	}

	// 日集計
	boiday(Mon, Day, ttmm, Eqsys.Boi, Nday, SimDayend)
	refaday(Mon, Day, ttmm, Eqsys.Refa, Nday, SimDayend)
	collday(Mon, Day, ttmm, Eqsys.Coll, Nday, SimDayend)
	hccday(Mon, Day, ttmm, Eqsys.Hcc, Nday, SimDayend)
	pipeday(Mon, Day, ttmm, Eqsys.Pipe, Nday, SimDayend)
	hexday(Mon, Day, ttmm, Eqsys.Hex, Nday, SimDayend)
	stankday(Mon, Day, ttmm, Eqsys.Stank, Nday, SimDayend)
	pumpday(Mon, Day, ttmm, Eqsys.Pump, Nday, SimDayend)
	hcldday(Mon, Day, ttmm, Nday, SimDayend, Eqsys.Hcload)
	stheatday(Mon, Day, ttmm, Eqsys.Stheat, Nday, SimDayend)
	Thexday(Mon, Day, ttmm, Eqsys.Thex, Nday, SimDayend)
	Qmeasday(Mon, Day, ttmm, Eqsys.Qmeas, Nday, SimDayend)
	PVday(Mon, Day, ttmm, Eqsys.PVcmp, Nday, SimDayend)
	Desiday(Mon, Day, ttmm, Eqsys.Desi, Nday, SimDayend)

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

var compodyprtState = compodyprtStateT{}

func Compodyprt(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	if compodyprtState.id == 0 {
		ttldyprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			boidyprt(fo, compodyprtState.id, Eqsys.Boi)
			refadyprt(fo, compodyprtState.id, Eqsys.Refa)
			colldyprt(fo, compodyprtState.id, Eqsys.Coll)
			hccdyprt(fo, compodyprtState.id, Eqsys.Hcc)
			pipedyprt(fo, compodyprtState.id, Eqsys.Pipe)
			hexdyprt(fo, compodyprtState.id, Eqsys.Hex)
			stankdyprt(fo, compodyprtState.id, Eqsys.Stank)
			pumpdyprt(fo, compodyprtState.id, Eqsys.Pump)
			hclddyprt(fo, compodyprtState.id, Eqsys.Hcload)
			stheatdyprt(fo, compodyprtState.id, Eqsys.Stheat)
			Qmeasdyprt(fo, compodyprtState.id, Eqsys.Qmeas)
			Thexdyprt(fo, compodyprtState.id, Eqsys.Thex)
			PVdyprt(fo, compodyprtState.id, Eqsys.PVcmp)
			Desidyprt(fo, compodyprtState.id, Eqsys.Desi)

			paneldyprt(fo, compodyprtState.id, Rdpnl)

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			compodyprtState.id++
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	boidyprt(fo, compodyprtState.id, Eqsys.Boi)
	refadyprt(fo, compodyprtState.id, Eqsys.Refa)
	colldyprt(fo, compodyprtState.id, Eqsys.Coll)
	hccdyprt(fo, compodyprtState.id, Eqsys.Hcc)
	pipedyprt(fo, compodyprtState.id, Eqsys.Pipe)
	hexdyprt(fo, compodyprtState.id, Eqsys.Hex)
	stankdyprt(fo, compodyprtState.id, Eqsys.Stank)
	pumpdyprt(fo, compodyprtState.id, Eqsys.Pump)
	hclddyprt(fo, compodyprtState.id, Eqsys.Hcload)
	stheatdyprt(fo, compodyprtState.id, Eqsys.Stheat)
	Qmeasdyprt(fo, compodyprtState.id, Eqsys.Qmeas)
	Thexdyprt(fo, compodyprtState.id, Eqsys.Thex)
	PVdyprt(fo, compodyprtState.id, Eqsys.PVcmp)
	Desidyprt(fo, compodyprtState.id, Eqsys.Desi)

	paneldyprt(fo, compodyprtState.id, Rdpnl)

}

/* システム要素機器の月集計結果出力 */

type compomonprtStateT struct {
	id int
}

var compomonprtState = compomonprtStateT{}

func Compomonprt(fo io.Writer, mrk string, Simc *SIMCONTL, mon, day int, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	if compomonprtState.id == 0 {
		ttldyprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			boimonprt(fo, compomonprtState.id, Eqsys.Boi)
			refamonprt(fo, compomonprtState.id, Eqsys.Refa)
			collmonprt(fo, compomonprtState.id, Eqsys.Coll)
			hccmonprt(fo, compomonprtState.id, Eqsys.Hcc)
			pipemonprt(fo, compomonprtState.id, Eqsys.Pipe)
			hexmonprt(fo, compomonprtState.id, Eqsys.Hex)
			stankmonprt(fo, compomonprtState.id, Eqsys.Stank)
			pumpmonprt(fo, compomonprtState.id, Eqsys.Pump)
			hcldmonprt(fo, compomonprtState.id, Eqsys.Hcload)
			stheatmonprt(fo, compomonprtState.id, Eqsys.Stheat)
			Qmeasmonprt(fo, compomonprtState.id, Eqsys.Qmeas)
			Thexmonprt(fo, compomonprtState.id, Eqsys.Thex)
			PVmonprt(fo, compomonprtState.id, Eqsys.PVcmp)

			panelmonprt(fo, compomonprtState.id, Rdpnl)

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			compomonprtState.id++
		}
	}

	fmt.Fprintf(fo, "%02d %02d\n", mon, day)

	boimonprt(fo, compomonprtState.id, Eqsys.Boi)
	refamonprt(fo, compomonprtState.id, Eqsys.Refa)
	collmonprt(fo, compomonprtState.id, Eqsys.Coll)
	hccmonprt(fo, compomonprtState.id, Eqsys.Hcc)
	pipemonprt(fo, compomonprtState.id, Eqsys.Pipe)
	hexmonprt(fo, compomonprtState.id, Eqsys.Hex)
	stankmonprt(fo, compomonprtState.id, Eqsys.Stank)
	pumpmonprt(fo, compomonprtState.id, Eqsys.Pump)
	hcldmonprt(fo, compomonprtState.id, Eqsys.Hcload)
	stheatmonprt(fo, compomonprtState.id, Eqsys.Stheat)
	Qmeasmonprt(fo, compomonprtState.id, Eqsys.Qmeas)
	Thexmonprt(fo, compomonprtState.id, Eqsys.Thex)
	PVmonprt(fo, compomonprtState.id, Eqsys.PVcmp)

	panelmonprt(fo, compomonprtState.id, Rdpnl)
}

/* システム要素機器の年集計結果出力 */

type compomtprtStateT struct {
	id int
}

var compomtprtState = compomtprtStateT{id: 0}

func Compomtprt(fo io.Writer, mrk string, Simc *SIMCONTL, Eqsys *EQSYS, Rdpnl []*RDPNL) {
	if compomtprtState.id == 0 {
		ttlmtprint(fo, mrk, Simc)

		for j := 0; j < 2; j++ {
			if j == 0 {
				fmt.Fprintf(fo, "-cat\n")
			}

			stheatmtprt(fo, compomtprtState.id, Eqsys.Stheat, 0, 0)
			boimtprt(fo, compomtprtState.id, Eqsys.Boi, 0, 0)
			refamtprt(fo, compomtprtState.id, Eqsys.Refa, 0, 0)
			pumpmtprt(fo, compomtprtState.id, Eqsys.Pump, 0, 0)
			PVmtprt(fo, compomtprtState.id, Eqsys.PVcmp, 0, 0)
			hcldmtprt(fo, compomtprtState.id, 0, 0, Eqsys.Hcload)
			panelmtprt(fo, compomtprtState.id, Rdpnl, 0, 0)

			if j == 0 {
				fmt.Fprintf(fo, "*\n#\n")
			}

			compomtprtState.id++
		}
	}

	for mo := 1; mo <= 12; mo++ {
		for tt := 1; tt <= 24; tt++ {
			fmt.Fprintf(fo, "%02d %02d\n", mo, tt)
			stheatmtprt(fo, compomtprtState.id, Eqsys.Stheat, mo, tt)
			boimtprt(fo, compomtprtState.id, Eqsys.Boi, mo, tt)
			refamtprt(fo, compomtprtState.id, Eqsys.Refa, mo, tt)
			pumpmtprt(fo, compomtprtState.id, Eqsys.Pump, mo, tt)
			PVmtprt(fo, compomtprtState.id, Eqsys.PVcmp, mo, tt)
			hcldmtprt(fo, compomtprtState.id, mo, tt, Eqsys.Hcload)
			panelmtprt(fo, compomtprtState.id, Rdpnl, mo, tt)
		}
	}
}
