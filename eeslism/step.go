package eeslism

/*
毎時間ステップのコールバック EntryOptions.OnStep(Go 独自。C版に対応するものは無い)。
doc/library_api_design.md「計算結果の取り出し」参照。

値の作り方(判断):
  - 値は .es の時刻別出力と同じ印字関数(室: rmqaprint、機器: hcmpprintTable の各関数と
    panelprint、気象: wdtprintValues)で作る。名前の表は最初の呼び出しで1回だけ、同じ関数の
    見出しの出力(.es の "名前 種別 書式" の宣言)から作り、名前 → (欄の組, 位置) の表にする。
    値の式を別に書き起こすと、.es と食い違ったまま気づかれない経路が増える(機器ごとに
    単位換算・丸め・クリップ(相対湿度の 999 等)がある)ため、印字関数そのものを使う。
    結果は .es に書かれる値と文字列として一致する(丸めも同じ)。
  - 欄の組(気象・室ごと・機器の種別ごと)は Value / Text で最初に触れたときだけ、そのステップで
    1回印字して切り分ける(遅延評価)。名前に触れないコールバックは印字の費用を払わない。
    OnStep が nil なら何もしない(dayLoop の nil 判定1回だけ)。
  - 印字関数は計算の状態を読むだけで書き換えない(TestOnStep_DoesNotChangeOutputs で確認)。
    コールバックに渡すのは値の写し(Step)だけなので、コールバックから計算結果は変えられない。
*/

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

/*
Step は EntryOptions.OnStep に渡す、1時間ステップ分の計算結果(読み取り専用)。

Step とその値はコールバックの呼び出しの間だけ有効。コールバックが返った後に保持した Step の
Value / Text は値を返さない(false)。時刻の欄(Month 等)は返った後も読める。

値の名前は時刻別の .es と同じ:
  - 室(_rm.es): "<室名>_Tr"(室温)・"<室名>_xr"・"<室名>_RH"・"<室名>_Ts"・"<室名>_Ls" 等
  - 機器・放射パネル(_sc.es): "<機器名>_Ti"・"<機器名>_Qs"・"<機器名>_E" 等。制御の欄
    ("<機器名>_ca" 等の "F"・"-")は Text で読む(Value は NaN)
  - 気象(_wd.es): "Wd_T"(外気温)・"Wd_x"・"Wd_RH"・"Wd_Wv"・"Wd_Idn"・"solh"・"<外表面名>[S]" 等

その他の時刻別出力(_re.es・_sf.es・_rq.es 等)の値は含まない(計算後に ReadES で読む)。
*/
type Step struct {
	Month     int     // 月
	Day       int     // 日
	DayOfYear int     // 通日(1〜365)
	Hour      int     // 時(0〜24。.es と同じく日の最後のステップは 24 時)
	Minute    int     // 分
	Time      float64 // .es の時刻の欄と同じ値(時 + 分/100。1.00 は 1:00、0.30 は 0:30)

	// Warmup は助走計算(RUN の開始日より前、周期定常計算の最終日以外)のステップか。
	// 助走計算のステップも呼ぶ。助走計算の値は .es に書かれない。
	Warmup bool

	// Printed はこのステップの値が時刻別の .es(_rm.es・_sc.es・_wd.es 等)に書かれたか
	// (助走計算でなく、時刻別出力の日(DAYPRN 等)であるとき true)。
	// Printed でないステップでも値は読める(書かれていれば .es と同じになる値)。
	Printed bool

	m     *stepMonitor // 呼び出しの間だけ非 nil
	stamp int
}

// Names は Value / Text で読める名前の一覧を返す(新しいスライス。気象・室・機器の順で、
// 各組の中は .es の欄の並び)。一覧は計算を通して変わらない。
func (s *Step) Names() []string {
	if s.m == nil {
		return nil
	}
	return append([]string(nil), s.m.names...)
}

// Value は名前 name の値を返す(.es に書かれる数値と同じ。単位も .es と同じ)。
// name が無い・コールバックが返った後は 0, false。値が数値でない(制御の欄の "F"・"-" 等)
// ときは NaN, true。
func (s *Step) Value(name string) (float64, bool) {
	t, ok := s.text(name)
	if !ok {
		return 0, false
	}
	return esParseFloat(t), true
}

// Text は名前 name の値を .es に書かれる文字列のまま返す(例: "26.00"・"F")。
// name が無い・コールバックが返った後は "", false。
func (s *Step) Text(name string) (string, bool) {
	return s.text(name)
}

func (s *Step) text(name string) (string, bool) {
	if s.m == nil {
		return "", false
	}
	c, ok := s.m.cols[name]
	if !ok {
		return "", false
	}
	return c.g.token(s.stamp, c.i)
}

/*
StepError は EntryOptions.OnStep が error を返して計算を止めたことを表す(Go 独自の型)。
Run / EntryContext / EntryWithOptions はこれを返す。Err はコールバックが返した error で、
errors.Is / errors.As はそれに届く。

計算はそのステップの計算を終えたところで止まり、以降のステップは計算しない(コールバックも
呼ばない)。出力ファイルの扱いは context による中断と同じで、開いたものを閉じてから返る。
.es は計算の最後に一括して書くので残らない(要る値はコールバックで読んでおく)。
*/
type StepError struct {
	Err   error   // コールバックが返した error
	Month int     // 止めたステップの月
	Day   int     // 日
	Time  float64 // 時刻(Step.Time)
}

func (e *StepError) Error() string {
	return fmt.Sprintf("eeslism: OnStep が計算を止めました (%02d/%02d %5.2f): %v", e.Month, e.Day, e.Time, e.Err)
}

// Unwrap はコールバックが返した error を返す。
func (e *StepError) Unwrap() error { return e.Err }

// stepGroup は名前の表の欄の組(気象・室ごと・機器の種別ごと)。print は値を .es と同じ書式で印字する。
type stepGroup struct {
	print func(w io.Writer)
	n     int // 欄の数

	stamp int // toks を作ったステップ(0 は未作成)
	buf   bytes.Buffer
	toks  [][]byte // buf の中を指す(次のステップで作り直す)
}

// token はステップ stamp の i 番目の値。そのステップで初めて触れたときに印字する。
func (g *stepGroup) token(stamp, i int) (string, bool) {
	if g.stamp != stamp {
		g.stamp = stamp
		g.buf.Reset()
		g.print(&g.buf)
		g.toks = bytes.Fields(g.buf.Bytes())
	}
	if len(g.toks) != g.n {
		// 見出しと値の数が合わない(印字関数の不整合)。対応が付かないので値を返さない
		return "", false
	}
	return string(g.toks[i]), true
}

type stepCol struct {
	g *stepGroup
	i int
}

// stepMonitor は1回の実行の OnStep(simRun.onStep)。1つの goroutine からだけ使う。
type stepMonitor struct {
	fn     func(*Step) error
	names  []string
	cols   map[string]stepCol
	groups []*stepGroup
	stamp  int
}

func newStepMonitor(fn func(*Step) error) *stepMonitor {
	if fn == nil {
		return nil
	}
	return &stepMonitor{fn: fn}
}

// addGroup は欄の組を加える。names は見出しの出力から切り出した名前。同じ名前が先にあれば
// 先のものを残す(Names にも1回だけ出す)。
func (m *stepMonitor) addGroup(names []string, pr func(w io.Writer)) {
	if len(names) == 0 {
		return
	}
	g := &stepGroup{print: pr, n: len(names)}
	m.groups = append(m.groups, g)
	for i, n := range names {
		if _, dup := m.cols[n]; dup {
			continue
		}
		m.cols[n] = stepCol{g: g, i: i}
		m.names = append(m.names, n)
	}
}

// stepDeclNames は .es の欄の宣言("名前 種別 書式" の並び)を出力する関数の出力から名前を取り出す。
func stepDeclNames(header func(w io.Writer)) []string {
	var b bytes.Buffer
	header(&b)
	var toks []esToken
	for _, f := range strings.Fields(b.String()) {
		toks = append(toks, esToken{s: f})
	}
	names, _, err := esParseDecls(toks)
	if err != nil {
		panic(err) // 印字関数の見出しが壊れている(Go 版のバグ)
	}
	return names
}

// build は名前の表を作る(最初の呼び出しで1回。モデルの構築・初期化の後)。
func (m *stepMonitor) build(r *simRun) {
	m.cols = map[string]stepCol{}
	M := r.M
	Exsf := &M.Exsf
	Wd := &M.Wd
	Rooms := M.Rmvls.Room
	Rdpnl := M.Rmvls.Rdpnl
	Eqsys := M.Eqsys

	// 気象(_wd.es。タブ区切りの見出し)
	var b bytes.Buffer
	wdtprintNames(&b, Exsf, nil)
	m.addGroup(strings.Fields(b.String()), func(w io.Writer) { wdtprintValues(w, Wd, Exsf) })

	// 室(_rm.es)。室ごとに組にする(よく読まれる室温を読むときに、全室を印字しないように)
	for i := range Rooms {
		rm := Rooms[i : i+1]
		m.addGroup(stepDeclNames(func(w io.Writer) { rmqaprint(w, 1, rm) }),
			func(w io.Writer) { rmqaprint(w, 2, rm) })
	}

	// 機器(_sc.es。Hcmpprint と同じ並び)
	for _, op := range hcmpprintTable {
		pr := op.print
		m.addGroup(stepDeclNames(func(w io.Writer) { pr(w, 1, Eqsys) }),
			func(w io.Writer) { pr(w, 2, Eqsys) })
	}
	m.addGroup(stepDeclNames(func(w io.Writer) { panelprint(w, 1, Rdpnl) }),
		func(w io.Writer) { panelprint(w, 2, Rdpnl) })
}

// call は時間ステップ1回分の計算の後にコールバックを呼ぶ(dayLoop から)。day は通日。
// コールバックが error を返せば *StepError を返す。
func (m *stepMonitor) call(r *simRun, day int) error {
	if m.cols == nil {
		m.build(r)
	}
	m.stamp++
	d := &r.Simc.Daytm
	s := &Step{
		Month: d.Mon, Day: d.Day, DayOfYear: day,
		Hour: d.Ttmm / 100, Minute: d.Ttmm % 100, Time: d.Time,
		Warmup:  d.Ddpri == 0,
		Printed: d.Ddpri != 0 && r.Simc.Dayprn[d.DayOfYear] != 0,
		m:       m, stamp: m.stamp,
	}
	err := m.fn(s)
	s.m = nil // 返った後に保持された Step からは値を読ませない
	if err != nil {
		return &StepError{Err: err, Month: s.Month, Day: s.Day, Time: s.Time}
	}
	return nil
}
