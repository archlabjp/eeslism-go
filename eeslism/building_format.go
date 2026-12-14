/*
building_format.go (Building → 入力テキスト。Go 独自)

	Building ─lower→ InputDocument ─formatInputDocument→ 入力テキスト

Format が書いたテキストを CLI・EntryContext(または C 版)で計算すると、Run と同じ計算になる
(同じ InputDocument にパースされる)。C 版で同じ入力を確かめるためのもの。
doc/library_api_design.md「建物モデル Building」参照。
*/
package eeslism

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// FormatOptions は (*Building).FormatWith の指定。
type FormatOptions struct {
	// MaterialCatalog は WALL の材料カタログのファイル名(カタログのディレクトリ内の名前)。
	// 空でなければ入力に `wbmlist=<MaterialCatalog>;` を書き、計算はカタログの wbmlist.efl では
	// なくこのファイルの材料を使う。ファイルの中身は FormatMaterials で書いてカタログに置くこと。
	// 空なら wbmlist= を書かない(カタログの wbmlist.efl が使われるので、Building.Materials が
	// wbmlist.efl と同じ材料・同じ値のときだけ Run と同じ計算になる。テキストから ParseBuilding した
	// Building はこの場合に当たる)。
	MaterialCatalog string

	// EquipmentCatalogFiles は、Compressors・PumpFanCurves をカタログ側に書く(FormatCompressors・
	// FormatPumpFanCurves の出力を reflist.efl・pumpfanlst.efl としてカタログに置く)ことを表す。
	//
	// 圧縮機・ポンプ/ファンの特性は入力テキストに書く書式が無い(C 版も Go 版も EQPCAT を読むときに
	// カタログの固定名ファイル reflist.efl・pumpfanlst.efl を読むだけで、ファイル名を指定する
	// キーワードも無い)。そのため Format はこれらをテキストに書かない。
	//   - true: 検査しない(呼び出し側がカタログに置く)。
	//   - false: それぞれ、空か、カタログと同じ内容(CatalogFS が nil でなければその reflist.efl・
	//     pumpfanlst.efl、nil なら ParseBuilding がカタログから読んだ内容)のときだけ書ける。違えば
	//     (プログラムで編集した、JSON から読んでカタログの記録が無い等)Format はエラーを返す
	//     (書いたテキストを計算すると Run と違う計算になるため。編集を黙って落とさない)。
	EquipmentCatalogFiles bool

	// CatalogFS は EquipmentCatalogFiles が false のときに Compressors・PumpFanCurves と比べるカタログ
	// (EntryOptions.CatalogFS と同じ。テキストを計算するときのカタログを渡す)。nil なら
	// ParseBuilding が読んだ内容と比べる。
	CatalogFS fs.FS
}

// Format は Building を入力テキスト(CLI・C 版が読める書式)で w に書く(Go 独自)。
// FormatWith(w, FormatOptions{}) と同じ(材料は wbmlist.efl から引く)。
//
// 書き出すのは lower した InputDocument で、そのテキストを EntryContext で計算した結果は Run と一致する
// (lower は室があれば SYSCMP・SYSPTH を書く)。
//
// Building が表すセクション(TITLE、GDAT、SCHTB/SCHNM、WEEK、EXSRF、PCM、WALL、WINDOW、SUNBRK、ROOM、
// RESI、APPL、VENT、EQPCAT、SYSCMP、SYSPTH、CONTL)は Building の内容から書く。Raw のセクション
// (VCFILE・日影の幾何)は ParseBuilding がパース時に記録した原文(注釈・%s 行を除いたトークン列)を
// そのまま書く。原文の無い Raw(JSON から読んだ Raw 等。Clone は原文を引き継ぐ)はエラー。
// Raw の DTO を編集しても原文は変わらないので、Format には反映されない。PCMTables(PCM の物性値
// テーブル)は書かない(テキストでは spcheattable= 等のファイル名で参照するので、同じ名前のファイルを
// 入力の隣に置くこと)。Compressors・PumpFanCurves(標準圧縮機・ポンプの特性)も書かない(テキストに
// 書く書式が C 版にも無く、計算はカタログの reflist.efl・pumpfanlst.efl を読む)。カタログと違う内容なら
// エラー。カタログ側に書くには FormatCompressors・FormatPumpFanCurves と FormatOptions.EquipmentCatalogFiles。
// 未対応の項目(ROOM の Fij)や、テキストに書けない名前(空白・`;` を含む名前、SYSCMP で `-`・`=` を
// 含む名前等。building_system_format.go)を含むとエラー。
func (b *Building) Format(w io.Writer) error {
	return b.FormatWith(w, FormatOptions{})
}

// FormatWith は Format と同じ。opts で材料カタログの扱いを指定する。
func (b *Building) FormatWith(w io.Writer, opts FormatOptions) error {
	if b == nil {
		return errNilBuilding
	}
	if err := b.checkEquipmentCatalog(opts); err != nil {
		return err
	}
	doc, err := b.lowerInputDocument()
	if err != nil {
		return err
	}
	ensureSystemSections(doc)
	bw := bufio.NewWriter(w)
	if err := formatInputDocument(bw, doc, opts); err != nil {
		return err
	}
	return bw.Flush()
}

// FormatMaterials は Building.Materials を壁体の材料カタログ(wbmlist.efl の書式:
// 「名前 熱伝導率[W/(m·K)] 容積比熱[kJ/(m3·K)]」の行)で w に書く(Go 独自)。
// FormatOptions.MaterialCatalog の名前でカタログに置けば、Format のテキストがこの材料で計算される。
// 値は lower と同じ換算(容積比熱 J → kJ。build で元の値に戻る最短の10進表記)で書く。
// 壁体があって材料 "ali" が無ければ、標準カタログ(Base/wbmlist.efl)と同じ "ali 9.3 0" を最後に書き足す。
func (b *Building) FormatMaterials(w io.Writer) error {
	if b == nil {
		return errNilBuilding
	}
	var catalog []WallMaterial
	for _, m := range b.Materials.items {
		catalog = append(catalog, WallMaterial{Code: m.Name, Cond: m.Conductivity, Cro: croFromSI(m.VolumetricHeatCapacity)})
	}
	if b.needsCatalogAli() {
		catalog = append(catalog, defaultAli)
	}
	bw := bufio.NewWriter(w)
	fmt.Fprintf(bw, "!\t材料名\t熱伝導率[W/mK]\t容積比熱[kJ/m3K]\n")
	for _, m := range catalog {
		if m.Code == "" || strings.ContainsAny(m.Code, " \t\n!") || strings.HasPrefix(m.Code, "*") {
			return fmt.Errorf("eeslism: FormatMaterials: 材料名 %q はカタログに書けません", m.Code)
		}
		fmt.Fprintf(bw, "%s\t%s\t%s\n", m.Code, fmtF(m.Cond), fmtF(m.Cro))
	}
	fmt.Fprintf(bw, "*\n")
	return bw.Flush()
}

// eqcatOrigin は lift がカタログファイルから読んだ Compressors・PumpFanCurves(Building.eqcatOrigin)。
type eqcatOrigin struct {
	compressors []RefCompressorSpec
	curves      []PumpFanCurveSpec
}

func (o *eqcatOrigin) clone() *eqcatOrigin {
	if o == nil {
		return nil
	}
	return &eqcatOrigin{
		compressors: append([]RefCompressorSpec(nil), o.compressors...),
		curves:      append([]PumpFanCurveSpec(nil), o.curves...),
	}
}

// checkEquipmentCatalog は Compressors・PumpFanCurves を書かずに済むか(テキストを計算したときに
// カタログから同じものが読まれるか)を確かめる(FormatOptions.EquipmentCatalogFiles 参照)。
func (b *Building) checkEquipmentCatalog(opts FormatOptions) error {
	if opts.EquipmentCatalogFiles {
		return nil
	}
	comps := make([]RefCompressorSpec, 0, b.Compressors.Len())
	for _, c := range b.Compressors.items {
		comps = append(comps, c.RefCompressorSpec)
	}
	var origin *eqcatOrigin
	where := "ParseBuilding が読んだカタログ"
	if opts.CatalogFS != nil {
		origin, where = readEqcatOrigin(opts.CatalogFS), "FormatOptions.CatalogFS"
	} else {
		origin = b.eqcatOrigin
	}
	var bad []string
	if len(comps) > 0 && (origin == nil || !slices.Equal(comps, origin.compressors)) {
		bad = append(bad, "Compressors(reflist.efl)")
	}
	if len(b.PumpFanCurves) > 0 && (origin == nil || !slices.Equal(b.PumpFanCurves, origin.curves)) {
		bad = append(bad, "PumpFanCurves(pumpfanlst.efl)")
	}
	if len(bad) == 0 {
		return nil
	}
	if origin == nil {
		where = "カタログの記録が無い(JSON から読んだ・一から組んだ Building)ので比べられません。" +
			"FormatOptions.CatalogFS を渡すか、"
	} else {
		where += "と違います。"
	}
	return fmt.Errorf("eeslism: Format: %s は入力テキストに書けず、%s"+
		"FormatCompressors・FormatPumpFanCurves で書いたファイルをカタログに置いて FormatOptions.EquipmentCatalogFiles を true にしてください",
		strings.Join(bad, "・"), where)
}

// readEqcatOrigin はカタログの reflist.efl・pumpfanlst.efl を読む(無ければ空。ParseBuilding と同じ)。
func readEqcatOrigin(catalog fs.FS) *eqcatOrigin {
	return &eqcatOrigin{compressors: Refcmpdat(catalog, msgOut{}), curves: PFcmpdata(catalog, msgOut{})}
}

// FormatCompressors は Building.Compressors を標準圧縮機特性のカタログ(reflist.efl の書式:
// 「名称 タイプ e0..e3 d0..d3 w0..w3 Teo0 Teo1 Tco0 Tco1 Meff」の並びと終端の `*`)で w に書く(Go 独自)。
// カタログのディレクトリ(EntryOptions.CatalogFS。C 版は実行ディレクトリ)に reflist.efl として置けば、
// Format のテキストがこの圧縮機で計算される(FormatOptions.EquipmentCatalogFiles)。C 版の読み手は
// 注釈行を読めないので注釈は書かない。値はパースすると同じ値に戻る最短の10進表記で書く。
func (b *Building) FormatCompressors(w io.Writer) error {
	if b == nil {
		return errNilBuilding
	}
	bw := bufio.NewWriter(w)
	for _, c := range b.Compressors.items {
		for _, s := range []string{c.Name, c.Type} {
			if !eflWord(s) {
				return fmt.Errorf("eeslism: FormatCompressors: 名前 %q はカタログに書けません", s)
			}
		}
		toks := []string{c.Name, c.Type}
		for _, v := range [][]float64{c.E[:], c.D[:], c.W[:], c.TeoRange[:], c.TcoRange[:], {c.MotorEff}} {
			for _, x := range v {
				toks = append(toks, fmtF(x))
			}
		}
		fmt.Fprintf(bw, "%s\n", strings.Join(toks, "\t"))
	}
	fmt.Fprintf(bw, "*\n")
	return bw.Flush()
}

// FormatPumpFanCurves は Building.PumpFanCurves をポンプ・ファンの部分負荷特性のカタログ(pumpfanlst.efl の
// 書式:「PUMP|FAN タイプ 係数… ;」の行と終端の `*`)で w に書く(Go 独自)。カタログに pumpfanlst.efl として
// 置けば、Format のテキストがこの特性で計算される(FormatOptions.EquipmentCatalogFiles)。
// 係数は末尾の 0 を省いて(読むと 0 になる)書く。
func (b *Building) FormatPumpFanCurves(w io.Writer) error {
	if b == nil {
		return errNilBuilding
	}
	bw := bufio.NewWriter(w)
	for _, c := range b.PumpFanCurves {
		if c.Kind != string(PUMP_TYPE) && c.Kind != string(FAN_TYPE) {
			return fmt.Errorf("eeslism: FormatPumpFanCurves: 種類 %q は PUMP・FAN のどちらでもありません", c.Kind)
		}
		if !eflWord(c.Type) || c.Type[0] == ';' {
			return fmt.Errorf("eeslism: FormatPumpFanCurves: タイプ %q はカタログに書けません", c.Type)
		}
		n := len(c.Coeff)
		for n > 1 && c.Coeff[n-1] == 0 {
			n--
		}
		toks := []string{c.Kind, c.Type}
		for _, x := range c.Coeff[:n] {
			toks = append(toks, fmtF(x))
		}
		fmt.Fprintf(bw, "%s ;\n", strings.Join(toks, "\t"))
	}
	fmt.Fprintf(bw, "*\n")
	return bw.Flush()
}

// eflWord はカタログファイルの1語として書けるか(空白を含まず、終端 `*`・注釈 `!` で始まらない)。
func eflWord(s string) bool {
	return s != "" && !strings.ContainsAny(s, " \t\n\r") && s[0] != '*' && s[0] != '!'
}

// fmtF は浮動小数点数を、パースすると同じ値に戻る最短の10進表記(指数表記なし)にする。
func fmtF(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// textWriter はトークンを空白区切りで書く補助。
type textWriter struct {
	w   *bufio.Writer
	err error
}

func (t *textWriter) line(toks ...string) {
	var b strings.Builder
	b.WriteByte('\t')
	for i, s := range toks {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(s)
	}
	b.WriteByte('\n')
	t.w.WriteString(b.String())
}

func (t *textWriter) raw(s string) { t.w.WriteString(s) }

// formatInputDocument は InputDocument を入力テキストにする(parseInputDocument の逆)。
func formatInputDocument(bw *bufio.Writer, doc *InputDocument, opts FormatOptions) error {
	t := &textWriter{w: bw}

	schedDone := false
	writeSched := func() {
		if schedDone {
			return
		}
		schedDone = true
		formatSchedules(t, doc)
		if doc.Week != nil {
			t.raw("WEEK\n")
			t.line(fmt.Sprintf("%d/%d=%s", doc.Week.Month, doc.Week.Day, doc.Week.Weekday), ";")
		}
	}
	// スケジュール(%s/%sn 行は Eespre が位置に依らず抜き出す)は GDAT の後(無ければ先頭)に書く
	hasHead := false
	for _, sec := range doc.Sections {
		if sec.Name == "TITLE" || sec.Name == "GDAT" {
			hasHead = true
		}
	}
	if !hasHead {
		writeSched()
	}

	for i := range doc.Sections {
		sec := &doc.Sections[i]
		if schedDone == false && sec.Name != "TITLE" && sec.Name != "GDAT" {
			writeSched()
		}
		var err error
		switch sec.Name {
		case "TITLE":
			t.raw("TITLE\n")
			t.line(titleFromC(sec.Title), ";")
		case "GDAT":
			formatGdat(t, sec.Gdat)
		case "EXSRF":
			formatExsrf(t, sec.Exsrf)
		case "PCM":
			formatPCM(t, sec.PCM)
		case "WALL":
			if opts.MaterialCatalog != "" {
				// C版 eespre は `wbmlist=<name>;` を1語として読む(`;` を付けないと次の語を読み飛ばす)。
				// Go 版は `;` を別の語に分けるので、セクションの外(残った `;` を読み飛ばす位置)に書く。
				if strings.ContainsAny(opts.MaterialCatalog, " \t\n;!") {
					return fmt.Errorf("eeslism: Format: MaterialCatalog %q は入力に書けません", opts.MaterialCatalog)
				}
				t.raw("wbmlist=" + opts.MaterialCatalog + ";\n")
			}
			formatWall(t, sec.Wall)
		case "WINDOW":
			formatWindow(t, sec.Window)
		case "SUNBRK":
			formatSunbrk(t, sec.Sunbrk)
		case "ROOM":
			err = formatRoom(t, sec.Room)
		case "RESI":
			formatResi(t, sec.Resi)
		case "APPL":
			formatAppl(t, sec.Appl)
		case "RAICH", "VENT":
			formatVent(t, sec.Name, sec.Vent)
		case "EQPCAT":
			err = formatEqcat(t, sec.Eqcat)
		case "SYSCMP":
			err = formatCompnt(t, sec.Compnt)
		case "SYSPTH":
			err = formatPath(t, sec.Path)
		case "CONTL":
			err = formatContl(t, sec.Contl)
		case "COORDNT", "DIVID", "OBS", "TREE", "POLYGON", "SHDSCHTB":
			err = formatGeometry(t, sec)
		default:
			err = formatRawSection(t, sec)
		}
		if err != nil {
			return err
		}
	}
	writeSched()
	t.raw("*\n")
	return t.err
}

// formatRawSection は Raw のセクションを原文のトークン列で書く。
func formatRawSection(t *textWriter, sec *InputSection) error {
	if sec.src == nil {
		switch {
		case sec.Name == "SYSCMP" && (sec.Compnt == nil || len(sec.Compnt.Components) == 0):
			t.raw("SYSCMP\n*\n")
			return nil
		case sec.Name == "SYSPTH" && (sec.Path == nil || len(sec.Path.Paths) == 0):
			t.raw("SYSPTH\n*\n")
			return nil
		}
		return fmt.Errorf("eeslism: Format: セクション %s の原文がありません(Building で表さないセクションは、テキストから ParseBuilding したものだけを書けます)", sec.Name)
	}
	var b strings.Builder
	b.WriteString(sec.Name)
	atLineStart := false
	for _, tok := range sec.src {
		if tok == "\n" {
			b.WriteByte('\n')
			atLineStart = true
			continue
		}
		if !atLineStart {
			b.WriteByte(' ')
		}
		b.WriteString(tok)
		atLineStart = false
	}
	if !atLineStart {
		b.WriteByte('\n')
	}
	t.raw(b.String())
	return nil
}

// formatSchedules は SCHTB(%s 行)と SCHNM(%sn 行)を1つの SCHTB セクションに書く。
func formatSchedules(t *textWriter, doc *InputDocument) {
	tb, nm := doc.Schtb, doc.Schnm
	empty := (tb == nil || (len(tb.Seasons) == 0 && len(tb.Weekdays) == 0 && len(tb.ValueSchedules) == 0 && len(tb.SwitchSchedules) == 0)) &&
		(nm == nil || len(nm.Schedules) == 0)
	if empty {
		return
	}
	t.raw("SCHTB\n")
	if tb != nil {
		for _, s := range tb.Seasons {
			toks := []string{"%s", "-ssn", s.Name}
			for _, p := range s.Periods {
				toks = append(toks, fmt.Sprintf("%d/%d-%d/%d", p.StartMonth, p.StartDay, p.EndMonth, p.EndDay))
			}
			t.line(append(toks, ";")...)
		}
		for _, w := range tb.Weekdays {
			toks := append([]string{"%s", "-wkd", w.Name}, w.Days...)
			t.line(append(toks, ";")...)
		}
		for _, v := range tb.ValueSchedules {
			toks := []string{"%s", "-v", v.Name}
			for _, p := range v.Periods {
				toks = append(toks, fmt.Sprintf("%d-(%s)-%d", p.Start, fmtF(p.Value), p.End))
			}
			t.line(append(toks, ";")...)
		}
		for _, sw := range tb.SwitchSchedules {
			toks := []string{"%s", "-s", sw.Name}
			for _, p := range sw.Periods {
				mode := p.Mode
				if mode == "" {
					mode = "-"
				}
				toks = append(toks, fmt.Sprintf("%d-(%s)-%d", p.Start, mode, p.End))
			}
			t.line(append(toks, ";")...)
		}
	}
	if nm != nil {
		for _, d := range nm.Schedules {
			kind := "-v"
			if d.Kind == SchnmSwitch {
				kind = "-s"
			}
			toks := []string{"%sn", kind, d.Name}
			for _, e := range d.Entries {
				s := e.Day
				if e.Season != "" {
					s += ":" + e.Season
				}
				if e.Weekday != "" {
					if e.Season == "" {
						s += ":"
					}
					s += "-" + e.Weekday
				}
				toks = append(toks, s)
			}
			t.line(append(toks, ";")...)
		}
	}
	t.raw("*\n")
}

func formatGdat(t *textWriter, in *RunOptions) {
	t.raw("GDAT\n")
	if in == nil {
		in = new(RunOptions)
	}
	f := in.Files
	var file []string
	if f.Weather != "" {
		file = append(file, "w="+f.Weather)
	}
	if f.Output != "" {
		file = append(file, "out="+f.Output)
	}
	if f.NighttimeRadiation {
		file = append(file, "-skyrd")
	}
	if f.InterpolateSupplyWater {
		file = append(file, "-intgtsupw")
	}
	if len(file) > 0 {
		t.line(append(append([]string{"FILE"}, file...), ";")...)
	}
	if r := in.Run; r != nil {
		toks := []string{"RUN"}
		if r.WarmupStart != nil {
			toks = append(toks, fmt.Sprintf("(%d/%d)", r.WarmupStart.Month, r.WarmupStart.Day))
		}
		if r.Start != nil && r.End != nil {
			toks = append(toks, fmt.Sprintf("%d/%d-%d/%d", r.Start.Month, r.Start.Day, r.End.Month, r.End.Day))
		}
		if r.Periodic != nil {
			toks = append(toks, "-periodic", fmt.Sprintf("%d/%d", r.Periodic.Month, r.Periodic.Day))
		}
		if r.RepeatDays != nil {
			toks = append(toks, "RepeatDays="+strconv.Itoa(*r.RepeatDays))
		}
		if r.InitialTemp != nil {
			toks = append(toks, "Tinit="+fmtF(*r.InitialTemp))
		}
		if r.TimeStep != nil {
			toks = append(toks, "dTime="+strconv.Itoa(*r.TimeStep))
		}
		if r.StartTime != nil {
			toks = append(toks, "Stime="+strconv.Itoa(*r.StartTime))
		}
		if r.MaxIterate != nil {
			toks = append(toks, "MaxIterate="+strconv.Itoa(*r.MaxIterate))
		}
		t.line(append(toks, ";")...)
	}
	p := in.Print
	var pr []string
	for _, d := range p.Days {
		if d.End == nil {
			pr = append(pr, fmt.Sprintf("%d/%d", d.Start.Month, d.Start.Day))
		} else {
			pr = append(pr, fmt.Sprintf("%d/%d-%d/%d", d.Start.Month, d.Start.Day, d.End.Month, d.End.Day))
		}
	}
	for _, x := range []struct {
		on  bool
		tok string
	}{{p.Weather, "*wd"}, {p.RoomEnvironment, "*rev"}, {p.PMV, "*pmv"}, {p.HeatElements, "*helm"}, {p.Log, "*log"}, {p.Debug, "*debug"}} {
		if x.on {
			pr = append(pr, x.tok)
		}
	}
	if len(pr) > 0 {
		t.line(append(append([]string{"PRINT"}, pr...), ";")...)
	}
	t.raw("*\n")
}

func aloToken(a AloSpec) string {
	switch a.Kind {
	case AloSpecCalc:
		return "alo=Calc"
	case AloSpecValue:
		return "alo=" + fmtF(a.Value)
	case AloSpecName:
		return "alo=" + a.Name
	}
	return ""
}

func formatExsrf(t *textWriter, in *ExsrfInput) {
	t.raw("EXSRF\n")
	if in == nil {
		in = new(ExsrfInput)
	}
	var head []string
	if s := aloToken(in.AloDefault); s != "" {
		head = append(head, s)
	}
	// r= は 0 でも書く(GetLogicalLine は ";" だけの行を論理行にしないので、見出し行を空にできない)
	head = append(head, "r="+fmtF(in.GroundReflectance))
	t.line(append(head, ";")...)
	for _, sf := range in.Surfaces {
		toks := []string{sf.Name}
		switch sf.Azimuth.Kind {
		case AzimuthAbsolute:
			toks = append(toks, "a="+fmtF(sf.Azimuth.Degrees))
		case AzimuthRelative:
			toks = append(toks, sf.Azimuth.token())
		}
		if sf.Tilt != nil {
			toks = append(toks, "t="+fmtF(*sf.Tilt))
		}
		if sf.GroundReflectance != nil {
			toks = append(toks, "r="+fmtF(*sf.GroundReflectance))
		}
		if s := aloToken(sf.Alo); s != "" {
			toks = append(toks, s)
		}
		if sf.GroundDepth != nil {
			toks = append(toks, "Z="+fmtF(*sf.GroundDepth))
		}
		if sf.SoilDiffusivity != nil {
			toks = append(toks, "d="+fmtF(*sf.SoilDiffusivity))
		}
		t.line(append(toks, ";")...)
	}
	t.raw("*\n")
}

func formatPCM(t *textWriter, in *PCMInput) {
	t.raw("PCM\n")
	if in != nil {
		for _, d := range in.PCMs {
			toks := []string{d.Name}
			kv := func(k string, v *float64) {
				if v != nil {
					toks = append(toks, k+"="+fmtF(*v))
				}
			}
			kvi := func(k string, v *int) {
				if v != nil {
					toks = append(toks, k+"="+strconv.Itoa(*v))
				}
			}
			kv("Ql", d.Ql)
			kv("Condl", d.Condl)
			kv("Conds", d.Conds)
			kv("Crol", d.Crol)
			kv("Cros", d.Cros)
			kv("Ts", d.Ts)
			kv("Tl", d.Tl)
			kv("Tp", d.Tp)
			kvi("Ctype", d.Ctype)
			kvi("DivTemp", d.DivTemp)
			if p := d.Params; p != nil {
				kv("a", p.A)
				kv("b", p.B)
				kv("c", p.C)
				kv("d", p.D)
				kv("e", p.E)
				kv("f", p.F)
				kv("B", p.CapB)
				kv("T", p.CapT)
				kv("bs", p.Bs)
				kv("bl", p.Bl)
				kv("skew", p.Skew)
				kv("omega", p.Omega)
			}
			if d.SpecificHeatTable != "" {
				toks = append(toks, "spcheattable="+d.SpecificHeatTable)
			}
			if d.TableType != "" {
				toks = append(toks, "table="+d.TableType)
			}
			if d.ConductivityTable != "" {
				toks = append(toks, "conducttable="+d.ConductivityTable)
			}
			kv("minTempChange", d.MinTempChange)
			if d.Iterate {
				toks = append(toks, "-iterate")
			}
			if d.PCMNode {
				toks = append(toks, "-pcmnode")
			}
			kv("nWeight", d.NWeight)
			kv("IterateJudge", d.IterateJudge)
			t.line(append(toks, ";")...)
		}
	}
	t.raw("*\n")
}

func formatWall(t *textWriter, in *WallInput) {
	t.raw("WALL\n")
	if in != nil {
		for _, wd := range in.Walls {
			head := wd.Name
			if wd.Ble != "" {
				head = "-" + wd.Ble
				if wd.Name != "" {
					head += ":" + wd.Name
				}
			}
			toks := []string{head}
			kv := func(k string, v *float64) {
				if v != nil {
					toks = append(toks, k+"="+fmtF(*v))
				}
			}
			kv("Ei", wd.Ei)
			kv("Eo", wd.Eo)
			kv("as", wd.As)
			if wd.ColType != "" {
				toks = append(toks, "type="+wd.ColType)
			}
			kv("tra", wd.Tra)
			kv("Ksu", wd.Ksu)
			kv("Ksd", wd.Ksd)
			kv("Ru", wd.Ru)
			kv("Rd", wd.Rd)
			kv("fcu", wd.Fcu)
			kv("fcd", wd.Fcd)
			kv("Kc", wd.Kc)
			kv("Esu", wd.Esu)
			kv("Esd", wd.Esd)
			kv("Eg", wd.Eg)
			kv("Eb", wd.Eb)
			kv("ag", wd.Ag)
			kv("ta", wd.Ta)
			kv("tnxt", wd.Tnxt)
			kv("t", wd.AirLayerThickness)
			kv("KHD", wd.KHD)
			kv("KPD", wd.KPD)
			kv("KPM", wd.KPM)
			kv("KPA", wd.KPA)
			kv("EffInv", wd.EffInv)
			kv("apmax", wd.Apmax)
			kv("ap", wd.Ap)
			kv("Rcoloff", wd.Rcoloff)
			for _, l := range wd.Layers {
				toks = append(toks, wallLayerToken(l))
			}
			t.line(append(toks, ";")...)
		}
	}
	t.raw("*\n")
}

// wallLayerToken は parseWallLayer の逆。
func wallLayerToken(l WallLayer) string {
	if l.Panel {
		if l.PanelEfficiency != nil {
			return "<P>:" + fmtF(*l.PanelEfficiency)
		}
		return "<P>"
	}
	s := l.Code
	if l.PCM != nil {
		s += "(" + l.PCM.Name + "_" + fmtF(l.PCM.Rate) + ")"
	}
	if l.Thickness != nil {
		s += "-" + fmtF(*l.Thickness)
		if l.Divisions != nil {
			s += "/" + strconv.Itoa(*l.Divisions)
		}
	}
	return s
}

func formatWindow(t *textWriter, in *WindowInput) {
	t.raw("WINDOW\n")
	if in != nil {
		for _, wd := range in.Windows {
			toks := []string{wd.Name}
			kv := func(k string, v *float64) {
				if v != nil {
					toks = append(toks, k+"="+fmtF(*v))
				}
			}
			kv("t", wd.SolarTransmittance)
			kv("B", wd.AbsorbedSolarGain)
			kv("R", wd.ThermalResistance)
			kv("Ei", wd.Ei)
			kv("Eo", wd.Eo)
			if wd.Cidtype != "" {
				toks = append(toks, "Cidtype="+wd.Cidtype)
			}
			if wd.RStrans {
				toks = append(toks, "-RStrans")
			}
			t.line(append(toks, ";")...)
		}
	}
	t.raw("*\n")
}

func formatSunbrk(t *textWriter, in *SunbrkInput) {
	t.raw("SUNBRK\n")
	if in != nil {
		for _, sd := range in.Sunbreaks {
			toks := []string{sd.Name}
			if sd.Type != "" || sd.Reverse {
				typ := sd.Type
				if sd.Reverse {
					typ = "-" + typ
				}
				toks = append(toks, "type="+typ)
			}
			if sd.WindowHeight != nil && sd.WindowWidth != nil {
				toks = append(toks, "window=H"+fmtF(*sd.WindowHeight)+"xW"+fmtF(*sd.WindowWidth))
			}
			kv := func(k string, v *float64) {
				if v != nil {
					toks = append(toks, k+"="+fmtF(*v))
				}
			}
			kv("D", sd.Depth)
			kv("T", sd.Top)
			kv("B", sd.Bottom)
			kv("L", sd.Left)
			kv("R", sd.Right)
			t.line(append(toks, ";")...)
		}
	}
	t.raw("*\n")
}

// formatRoom は parseRoom の逆。室は「室名 室の属性 1つ目の部位 ;」「部位 ;」…「*」。
// 室の属性(Vol= 等・*s・*q・室の *sfe)は最初の部位ラベルより前に書く(parseRoom はラベルを
// 読んだ後の key= を部位の属性として読む)。
func formatRoom(t *textWriter, in *RoomInput) error {
	t.raw("ROOM\n")
	lastExs, lastNxr := "", "" // 室をまたいで引き継がれる部位ラベル(buildRoom の dexsname / dnxrname)
	if in != nil {
		for _, rd := range in.Rooms {
			if rd.FormFactorN != nil || len(rd.FormFactors) > 0 {
				return errors.New("eeslism: Format: ROOM の Fij(形態係数の直接入力)は未対応です (室 " + rd.Name + ")")
			}
			head := []string{}
			kvs := func(k, v string) {
				if v != "" {
					head = append(head, k+"="+v)
				}
			}
			if rd.Volume != nil {
				head = append(head, "Vol="+fmtF(*rd.Volume))
			}
			if rd.HeatCapacity != nil {
				head = append(head, "Hcap="+fmtF(*rd.HeatCapacity))
			}
			if rd.MoistCapacity != nil {
				head = append(head, "Mxcap="+fmtF(*rd.MoistCapacity))
			}
			kvs("flrsr", rd.FloorSolarRatio)
			kvs("fsolm", rd.FurnitureSolarRatio)
			kvs("alc", rd.Alc)
			kvs("MCAP", rd.MCAP)
			kvs("CM", rd.CM)
			kvs("OTc", rd.OTcWeight)
			if rd.PCMFurn != nil {
				head = append(head, "PCMFurn=("+rd.PCMFurn.Name+","+fmtF(rd.PCMFurn.Mass)+")")
			}
			if rd.Rsrnx {
				head = append(head, "rsrnx")
			}
			if rd.PrintSurface {
				head = append(head, "*s")
			}
			if rd.PrintHeatGain {
				head = append(head, "*q")
			}
			if rd.PrintSurfaceElements {
				head = append(head, "*sfe")
			}
			t.raw(rd.Name + "\n")
			if len(rd.Surfaces) == 0 {
				if len(head) > 0 {
					return errors.New("eeslism: Format: 部位の無い室に属性は書けません (室 " + rd.Name + ")")
				}
			}
			for i, sd := range rd.Surfaces {
				if i == 0 && sd.ExsLabel == "" && sd.NextRoomLabel == "" {
					// parseRoom は室の中でラベルを読むまで壁体名・部位の key= を読まない。
					// ラベルは build で室をまたいで引き継がれるので、引き継がれている外表面(無ければ
					// 隣室)のラベルを明示する(build の結果は変わらない)。
					if lastExs != "" {
						sd.ExsLabel = lastExs
					} else {
						sd.NextRoomLabel = lastNxr
					}
				}
				if sd.ExsLabel != "" {
					lastExs = sd.ExsLabel
				}
				if sd.NextRoomLabel != "" {
					lastNxr = sd.NextRoomLabel
				}
				toks := roomSurfaceTokens(sd)
				if i == 0 {
					toks = append(head, toks...)
				}
				t.line(append(toks, ";")...)
			}
			t.raw("*\n")
		}
	}
	t.raw("*\n")
	return nil
}

func roomSurfaceTokens(sd RoomSurfaceDef) []string {
	var toks []string
	switch {
	case sd.NextRoomLabel != "":
		toks = append(toks, "("+sd.NextRoomLabel+"):")
	case sd.ExsLabel != "":
		toks = append(toks, sd.ExsLabel+":")
	}
	if sd.Ble != "" {
		toks = append(toks, "-"+sd.Ble)
	}
	if sd.WallName != "" {
		toks = append(toks, sd.WallName)
	}
	curtain := func() {
		if c := sd.Curtain; c != nil {
			toks = append(toks, "if", "("+c.Condition+")", c.WindowName)
		}
	}
	for i, w := range sd.Windows {
		if sd.Curtain != nil && sd.Curtain.WindowsBefore == i {
			curtain()
		}
		if w.Mark != "" {
			toks = append(toks, w.Mark+":"+w.Name)
		} else {
			toks = append(toks, w.Name)
		}
	}
	if sd.Curtain != nil && sd.Curtain.WindowsBefore >= len(sd.Windows) {
		curtain()
	}
	if sd.Area != nil {
		s := fmtF(*sd.Area)
		if s[0] >= '0' && s[0] <= '9' {
			toks = append(toks, s)
		} else {
			toks = append(toks, "A="+s)
		}
	}
	kvs := func(k, v string) {
		if v != "" {
			toks = append(toks, k+"="+v)
		}
	}
	kv := func(k string, v *float64) {
		if v != nil {
			toks = append(toks, k+"="+fmtF(*v))
		}
	}
	kvs("e", sd.ExsName)
	kvs("sb", sd.SunbrkName)
	kvs("r", sd.NextRoomName)
	kv("c", sd.NextRoomCoef)
	kvs("sw", sd.WindowSwitchName)
	kvs("i", sd.PanelName)
	kvs("alc", sd.Alc)
	kvs("alr", sd.Alr)
	kvs("fsol", sd.Fsol)
	kvs("rmp", sd.RmpName)
	kv("PVcap", sd.PVCap)
	kv("Wsu", sd.Wsu)
	kv("Wsd", sd.Wsd)
	if sd.Ndiv != nil {
		toks = append(toks, "Ndiv="+strconv.Itoa(*sd.Ndiv))
	}
	kv("tnxt", sd.Tnxt)
	if sd.PrintWallTemp {
		toks = append(toks, "*p")
	}
	if sd.PrintShadow {
		toks = append(toks, "*shd")
	}
	if sd.PrintSurfaceElements {
		toks = append(toks, "*sfe")
	}
	return toks
}

func formatResi(t *textWriter, in *ResiInput) {
	t.raw("RESI\n")
	if in != nil {
		for _, rd := range in.Rooms {
			toks := []string{rd.RoomName}
			if h := rd.Human; h != nil {
				toks = append(toks, "H=("+fmtF(h.Count)+","+h.OccupancyScheduleName+","+h.WorkLevelScheduleName+")")
			}
			if c := rd.Comfort; c != nil {
				toks = append(toks, "comfrt=("+c.MetScheduleName+","+c.CloScheduleName+","+c.WindVelocityScheduleName+")")
			}
			t.line(append(toks, ";")...)
		}
	}
	t.raw("*\n")
}

func formatAppl(t *textWriter, in *ApplInput) {
	t.raw("APPL\n")
	if in != nil {
		for _, ad := range in.Rooms {
			toks := []string{ad.RoomName}
			if l := ad.Light; l != nil {
				toks = append(toks, "L=("+fmtF(l.Value)+","+l.Type+","+l.ScheduleName+")")
			}
			if s := ad.SensibleHeat; s != nil {
				toks = append(toks, "As=("+fmtF(s.Convective)+","+fmtF(s.Radiative)+","+s.ScheduleName+")")
			}
			load := func(k string, l *ApplLoad) {
				if l != nil {
					toks = append(toks, k+"=("+fmtF(l.Value)+","+l.ScheduleName+")")
				}
			}
			load("Al", ad.LatentHeat)
			load("AE", ad.Electricity)
			load("AG", ad.Gas)
			t.line(append(toks, ";")...)
		}
	}
	t.raw("*\n")
}

func formatVent(t *textWriter, name string, in *VentInput) {
	t.raw(name + "\n")
	if in != nil {
		for _, vd := range in.Rooms {
			toks := []string{vd.RoomName}
			flow := func(k string, f *VentAirFlow) {
				if f != nil {
					toks = append(toks, k+"=("+fmtF(f.Rate)+","+f.ScheduleName+")")
				}
			}
			flow("Vent", vd.Vent)
			flow("Inf", vd.Inf)
			t.line(append(toks, ";")...)
		}
		for _, ir := range in.InterRooms {
			t.line(ir.RoomName1, "-", ir.RoomName2, "v="+ir.ScheduleName, ";")
		}
	}
	t.raw("*\n")
}

// buildingRepresents は Building が表すセクション名か(それ以外は Raw。パース段が原文を残す)。
func buildingRepresents(name string) bool {
	switch name {
	case "TITLE", "GDAT", "EXSRF", "PCM", "WALL", "WINDOW", "SUNBRK", "ROOM", "RESI", "APPL", "VENT", "RAICH",
		"EQPCAT", "SYSCMP", "SYSPTH", "CONTL",
		"COORDNT", "DIVID", "OBS", "TREE", "POLYGON", "SHDSCHTB":
		return true
	}
	return false
}

// rawSource は Raw セクションの原文トークン列(InputSection.src)。DTO の意味には含めないので、
// go-cmp の比較(Equal メソッドを使う)では常に等しいとみなす(JSON を通した InputDocument との比較で
// 原文の有無を差にしない)。
type rawSource []string

// Equal は常に true(上記)。
func (rawSource) Equal(rawSource) bool { return true }

// titleToC は Building.Title(語を空白1つで連結)を、テキストの題目と同じ C 版の形
// (Simc.Title。cTitleText の結果)にする。
func titleToC(title string) string {
	return cTitleText("TITLE\n" + title + " ;\n")
}

// titleFromC は C 版の形の題目(cTitleText の結果 "  " + 語(前後に空白) + " ")から語を取り出し、
// 空白1つで連結する(titleToC の逆)。cTitleText は全角空白 "　" だけの語を空白2つにするので、
// 語の間の空白の数から "　" の語を戻す。この形でなければ ASCII の空白類で区切って連結する
// (`foo;` のように `;` が語に付いた題目は、語は同じで題目の後ろの空白だけが変わる)。
func titleFromC(s string) string {
	isSp := func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\v' || r == '\f' || r == '\r' }
	fallback := func() string { return strings.Join(strings.FieldsFunc(s, isSp), " ") }
	if len(s) < 3 || !strings.HasPrefix(s, "  ") || !strings.HasSuffix(s, " ") {
		return fallback()
	}
	inner := s[2 : len(s)-1]
	var toks []string
	i := 0
	for i < len(inner) {
		j := i
		for j < len(inner) && inner[j] == ' ' {
			j++
		}
		run := j - i
		if run > 0 {
			// 語の間は空白2つ(最後は `;` の前の空白2つ)。2つ増えるごとに "　" の語が1つ
			if run%2 != 0 || (i > 0 && run < 2) {
				return fallback()
			}
			n := run/2 - 1
			if i == 0 {
				n = run / 2 // 先頭の空白は TrimLeft で消えるので、ここには来ない
			}
			for k := 0; k < n; k++ {
				toks = append(toks, "　")
			}
		}
		if j >= len(inner) {
			break
		}
		k := j
		for k < len(inner) && !isSp(rune(inner[k])) {
			k++
		}
		if k < len(inner) && inner[k] != ' ' {
			return fallback()
		}
		toks = append(toks, inner[j:k])
		i = k
	}
	return strings.Join(toks, " ")
}
