package eeslism

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

/* 境界条件・負荷仮想機器の要素機器データ入力ファイル設定 */

func Vcfdata(fi *EeTokens, simcon *SIMCONTL) {
	var (
		s      string
		errFmt = "(vcfileint)"
	)

	N := VCFcount(fi)
	if N > 0 {
		simcon.Vcfile = make([]VCFILE, N)
		for i := range simcon.Vcfile {
			simcon.Vcfile[i] = VCFILE{
				Name:  "",
				Fname: "",
				Ad:    INAN,
				Ic:    0,
				Tlist: nil,
				Fi:    nil,
				Estl: ESTL{
					Flid:     "",
					Title:    "",
					Wdatfile: "",
					Timeid:   "",
					Wdloc:    "",
					Catnm:    nil,
					Ntimeid:  0,
					Ntime:    0,
					dtm:      0,
					Nunit:    0,
					Nrqlist:  0,
					Nvreq:    0,
					Npreq:    0,
					Npprd:    0,
					Ndata:    0,
					Rq:       nil,
					Prq:      nil,
					Vreq:     []rune{},
					Unit:     []string{},
				},
			}
		}
	}

	vcIdx := 0
	for fi.IsEnd() == false {
		s = fi.GetToken()
		if s == "*" {
			break
		}

		vcfile := &simcon.Vcfile[vcIdx]

		vcfile.Name = s
		for fi.IsEnd() == false {
			s = fi.GetToken()
			if s == ";" {
				break
			}
			switch s {
			case "-f":
				vcfile.Fname = fi.GetToken()
			default:
				e := fmt.Sprintf("Vcfile=%s %s %s", vcfile.Name, errFmt, s)
				Eprint("<Vcfdata>", e)
			}
		}
		vcIdx++
	}

	simcon.Nvcfile = vcIdx

	for i := 0; i < simcon.Nvcfile; i++ {
		vcfile := &simcon.Vcfile[i]

		if f, err := os.Open(vcfile.Fname); err != nil {
			Eprint("<Vcfdata>", vcfile.Fname)
			os.Exit(EXIT_VCFILE)
		} else {
			vcfile.Fi = f
		}

		esondat(vcfile.Fi, &vcfile.Estl)
		N := vcfile.Estl.Ndata
		if N > 0 {
			vcfile.Tlist = make([]TLIST, N)
			for j := range vcfile.Tlist {
				vcfile.Tlist[j] = TLIST{
					Cname: "",
					Name:  "",
					Id:    "",
					Unit:  "",
					Fval:  nil,
					Fstat: nil,
					Ival:  nil,
					Istat: nil,
					Cval:  nil,
					Cstat: nil,
					Fmt:   "",
					Pair:  nil,
				}
			}
		}

		esoint(vcfile.Fi, "esoint", 1, &vcfile.Estl, vcfile.Tlist)
		vcfile.Ad, _ = vcfile.Fi.Seek(0, io.SeekCurrent)

		if simcon.Wdtype == 'E' {
			simcon.Wfname = vcfile.Fname
			wdflinit(simcon, &vcfile.Estl, vcfile.Tlist)
		}
	}
}

/***** VCFILEの定義数を数える ******/

func VCFcount(fi *EeTokens) int {
	var N int
	ad := fi.GetPos()

	for fi.IsEnd() == false {
		s := fi.GetToken()
		if s[0] != '*' {
			words := strings.Fields(s)
			if len(words) > 0 && words[0] == "-f" {
				N++
			}
		}
	}

	fi.RestorePos(ad)

	return N
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器の要素機器データとしての入力処理 */

func flindat(Flin *FLIN) {
	var s string
	n := 0
	//Err := fmt.Sprintf(ERRFMT, "(flindat)")
	ss := Flin.Cmp.Tparm

	for _, err := fmt.Sscanf(ss, "%s", &s); err == nil && !strings.ContainsRune(s, '*'); _, err = fmt.Sscanf(ss, "%s", &s) {
		ss = ss[len(s):]
		for len(ss) > 0 && ss[0] == ' ' {
			ss = ss[1:]
		}

		if st := strings.IndexRune(s, '='); st != -1 {
			name, value := string(s[:st]), string(s[st+1:])
			if name == "t" {
				Flin.Namet = value
				n++
			} else if name == "x" {
				Flin.Namex = value
				n++
			}
		} else {
			Eprint("<flindat>", string(s))
			os.Exit(EXIT_FLIN)
		}
	}

	if n == 1 {
		Flin.Awtype = 'W'
		Flin.Cmp.Idi = []ELIOType{ELIO_W}
		Flin.Cmp.Ido = []ELIOType{ELIO_W}
		Flin.Cmp.Airpathcpy = false
	} else {
		Flin.Awtype = 'A'
		Flin.Cmp.Idi = []ELIOType{ELIO_t, ELIO_x}
		Flin.Cmp.Ido = []ELIOType{ELIO_t, ELIO_x}
		Flin.Cmp.Airpathcpy = true
	}

	Flin.Cmp.Nin = n
	Flin.Cmp.Nout = n
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器の要素機器データのポインター設定 */

func Flinint(Flin []*FLIN, Simc *SIMCONTL, Compnt []*COMPNT, Wd *WDAT) {
	for _, flin := range Flin {
		// fmt.Printf("<<Flinint>>  i=%d  namet=%s\n", i, Flin[i].namet)

		flin.Vart = envptr(flin.Namet, Simc, Compnt, Wd, nil)
		if flin.Awtype == 'A' {
			flin.Varx = envptr(flin.Namex, Simc, Compnt, Wd, nil)
		}
	}
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器のファイル入力データのポインター */

func vcfptr(key []string, Simc *SIMCONTL) (VPTR, error) {
	var Ndata int = 1
	var Tlist *TLIST

	for j := 0; j < Simc.Nvcfile; j++ {
		Vcfile := &Simc.Vcfile[j]

		if key[0] == Vcfile.Name {
			Ndata = Vcfile.Estl.Ndata
			for k := 0; k < Ndata; k++ {
				Tlist = &Vcfile.Tlist[k]
				if key[1] == Tlist.Name && key[2] == Tlist.Id {
					return VPTR{
						Ptr:  Tlist.Fval,
						Type: VAL_CTYPE,
					}, nil
				}
			}
		}
	}

	return VPTR{}, errors.New("vcfptr error")
}

/* -------------------------------------------------- */

/* 境界条件・負荷仮想機器のデータファイル入力 */

type vcfinputStateT struct {
	Mon  int
	Day  int
	Time int
}

var vcfinputState = vcfinputStateT{Mon: 0, Day: 0, Time: 0}

func Vcfinput(Daytm *DAYTM, Nvcfile int, Vcfile []VCFILE, perio rune) {
	var Tmdt TMDT
	TMDTinit(&Tmdt)

	var idend int
	for i := 0; i < Nvcfile; i++ {
		iderr := 0
		vcfile := &Vcfile[i]

		if vcfile.Estl.Tid == 'M' && vcfinputState.Mon != Daytm.Mon {
			idend = tmdata(vcfile, &Tmdt, Daytm, perio)
			if idend != 0 {
				if Daytm.Mon == Tmdt.Mon {
					esdatgt(vcfile.Fi, 0, vcfile.Estl.Ndata, vcfile.Tlist)
				} else {
					iderr = 1
				}
			}
		} else if vcfile.Estl.Tid == 'd' && vcfinputState.Day != Daytm.Day {
			idend = tmdata(vcfile, &Tmdt, Daytm, perio)
			if idend != 0 {
				if Daytm.Day == Tmdt.Day {
					esdatgt(vcfile.Fi, 0, vcfile.Estl.Ndata, vcfile.Tlist)
				} else {
					iderr = 1
				}
			}
		} else if vcfile.Estl.Tid == 'h' && vcfinputState.Time != Daytm.Ttmm {
			idend = tmdata(vcfile, &Tmdt, Daytm, perio)
			if idend != 0 {
				if Daytm.Mon == Tmdt.Mon && Daytm.Day == Tmdt.Day && Daytm.Ttmm == Tmdt.Time {
					esdatgt(vcfile.Fi, 0, vcfile.Estl.Ndata, vcfile.Tlist)
				} else {
					iderr = 1
				}
			}
		}
		if idend == 0 {
			E := fmt.Sprintf("Vcfinput file-end: %s\n", vcfile.Fname)
			Eprint("<Vcfinput>", E)
		}

		if iderr != 0 {
			E := fmt.Sprintf("Vcfinput xxx file=%s prog_MM/DD/TM=%d/%d/%d file_MM/DD/TM=%d/%d/%d\n",
				vcfile.Fname, Daytm.Mon, Daytm.Day, Daytm.Ttmm, Tmdt.Mon, Tmdt.Day, Tmdt.Time)
			Eprint("<Vcfinput>", E)
		}
	}

	vcfinputState.Mon, vcfinputState.Day, vcfinputState.Time = Daytm.Mon, Daytm.Day, Daytm.Ttmm
}

/********************************************************************/

func Flinprt(Fl []*FLIN) {
	if simRuntimeState.Debug {
		for i, f := range Fl {
			fmt.Printf("<< Flinprt >> Flin i=%d  %s %s = %.2g\n", i, f.Name, f.Namet, *f.Vart)
		}
	}
	for i, f := range Fl {
		if Ferr != nil {
			fmt.Fprintf(Ferr, "<< Flinprt >> Flin i=%d  %s %s = %.2g\n", i, f.Name, f.Namet, *f.Vart)
		}
	}
	if Ferr != nil {
		fmt.Fprintf(Ferr, "\n\n")
	}
}
