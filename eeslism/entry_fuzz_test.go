package eeslism

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

// 壊れた入力のファジング(doc/library_api_design.md「ファジング」)。
//
// 不変条件: どんな入力でも EntryContext が返る(プロセスが落ちない・期限内に終わる)、
// かつ *PanicError を返さない(nil か *ExitError = C版どおりの入力エラー)。
//
//	go test ./eeslism -run FuzzEntry            # シードコーパスと testdata/fuzz の再現入力だけ(数秒)
//	go test ./eeslism -run '^$' -fuzz '^FuzzEntry$' -fuzztime 10m
//	go test ./eeslism -run '^$' -fuzz '^FuzzEntryRaw$' -fuzztime 10m
//
// 探索時は EESLISM_FUZZ_FINDINGS=<dir> を付けると、*PanicError・遅い入力(期限で中断)・
// 中断できないハング・os.Stdout への
// 直接出力をテスト失敗にせず <dir> に重複除去して記録し、探索を続ける(見つかるたびに
// fuzz が止まらないように)。tests/fuzz/run_fuzz.sh を参照。

const (
	fuzzSeedDir = "testdata/fuzzseeds"
	// fuzzMaxOps は1入力に施す構造化変異の最大数(多すぎると構文がすぐ壊れて浅い所にしか届かない)
	fuzzMaxOps = 8
	// fuzzMaxInput は FuzzEntryRaw で受け付ける入力の最大長
	fuzzMaxInput = 64 << 10
)

// fuzzTimeout は1試行のタイムアウト(EntryContext に渡す ctx の期限)。シードは計算期間1日なので
// 通常 0.3 秒未満で返る。期限が来ると EntryContext は数 ms 以内に *InterruptedError で返るので、
// 試行のゴルーチンは残らない。go test -fuzz のワーカーは1入力に 10 秒を超えると "deadlocked!" で
// 自ら panic して落ち(終了コード 2、メッセージは出ない。internal/fuzz の RunFuzzWorker)、
// どの入力で止まっていたかしか分からなくなるので、期限 + fuzzStuckGrace がそれより短くなるよう
// 既定は 7 秒にしてある。
func fuzzTimeout() time.Duration {
	if s := os.Getenv("EESLISM_FUZZ_TIMEOUT"); s != "" {
		if d, err := time.ParseDuration(s); err == nil {
			return d
		}
	}
	return 7 * time.Second
}

// fuzzStuckGrace は期限を過ぎても EntryContext が返らないとき「中断できないループ」と
// みなすまでの猶予(中断の確認が抜けている箇所の検出用)。
const fuzzStuckGrace = 2 * time.Second

// loadFuzzSeeds は testdata/fuzzseeds の短期間化した入力を名前順に読む
// (tests/comparison/testdata から多様な機器・制御・日影を含むものを選び、
// RUN/PRINT を1日に縮め、コメント行を落としたもの)。
func loadFuzzSeeds(tb testing.TB) []string {
	tb.Helper()
	ents, err := os.ReadDir(fuzzSeedDir)
	if err != nil {
		tb.Fatal(err)
	}
	var names []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".txt") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	seeds := make([]string, len(names))
	for i, n := range names {
		b, err := os.ReadFile(filepath.Join(fuzzSeedDir, n))
		if err != nil {
			tb.Fatal(err)
		}
		seeds[i] = string(b)
	}
	if len(seeds) == 0 {
		tb.Fatal("no fuzz seeds")
	}
	return seeds
}

var (
	fuzzSeedsOnce sync.Once
	fuzzSeeds     []string
)

func cachedFuzzSeeds(tb testing.TB) []string {
	fuzzSeedsOnce.Do(func() { fuzzSeeds = loadFuzzSeeds(tb) })
	return fuzzSeeds
}

// --- 構造化ミューテータ ---------------------------------------------------
//
// 入力全体のバイト変異では構文がすぐ壊れてパーサの入口で止まるので、
// 空白区切りのトークン・行を単位にした変異を ops のバイト列から決定的に選ぶ。
// ops は 3 バイトで1操作: [操作種別と変種, 位置(上位), 位置(下位)]。

var (
	fuzzTokenRe  = regexp.MustCompile(`\S+`)
	fuzzNumberRe = regexp.MustCompile(`[-+]?[0-9]+(\.[0-9]*)?([eE][-+]?[0-9]+)?`)
	fuzzNameRe   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.:\-]*$`)
)

// fuzzNumberValues は数値の差し替え先(文字・負数・0・巨大値・NaN 等)
var fuzzNumberValues = []string{
	"abc", "-1", "0", "-0", "1e308", "-1e308", "1e-308", "NaN", "Inf", "-Inf",
	"99999999999", "-99999999", "2147483648", "", ".", "-", "1/0", "0.0", "13", "32",
	"-273.15", "100", "1e9", "x1",
}

// fuzzPunct は1文字の差し込み・差し替えに使う記号
var fuzzPunct = []string{";", "*", "=", "(", ")", "/", ":", "-", ">", "<", "!", "%", ",", "_", "\n", "{", "}"}

type fuzzSpan struct{ start, end int }

func fuzzTokens(s string) []fuzzSpan {
	idx := fuzzTokenRe.FindAllStringIndex(s, -1)
	spans := make([]fuzzSpan, len(idx))
	for i, p := range idx {
		spans[i] = fuzzSpan{p[0], p[1]}
	}
	return spans
}

func fuzzLines(s string) []string { return strings.SplitAfter(s, "\n") }

// fuzzNames は入力中の名前らしいトークン(識別子。key=value の値も含む)を集める
func fuzzNames(s string) []string {
	seen := map[string]bool{}
	var names []string
	for _, tok := range fuzzTokenRe.FindAllString(s, -1) {
		for _, part := range strings.FieldsFunc(tok, func(r rune) bool { return r == '=' || r == ';' || r == '(' || r == ')' }) {
			if fuzzNameRe.MatchString(part) && !seen[part] {
				seen[part] = true
				names = append(names, part)
			}
		}
	}
	return names
}

// mutateFuzzInput は seed に ops で決まる変異を施した入力を返す(決定的)。
func mutateFuzzInput(seed string, ops []byte) string {
	s := seed
	for n := 0; n+2 < len(ops) && n/3 < fuzzMaxOps; n += 3 {
		kind := int(ops[n] % 16)
		variant := int(ops[n] / 16)
		pos := int(ops[n+1])<<8 | int(ops[n+2])
		s = applyFuzzOp(s, kind, variant, pos)
	}
	return s
}

func applyFuzzOp(s string, kind, variant, pos int) string {
	toks := fuzzTokens(s)
	if len(toks) == 0 {
		return s
	}
	tk := toks[pos%len(toks)]
	tok := s[tk.start:tk.end]
	replaceTok := func(r string) string { return s[:tk.start] + r + s[tk.end:] }

	switch kind {
	case 0, 1: // トークン中の数値を差し替える(数値を含むトークンを pos から探す)
		for i := 0; i < len(toks); i++ {
			t := toks[(pos+i)%len(toks)]
			loc := fuzzNumberRe.FindAllStringIndex(s[t.start:t.end], -1)
			if len(loc) == 0 {
				continue
			}
			l := loc[variant%len(loc)]
			v := fuzzNumberValues[(variant+kind*16)%len(fuzzNumberValues)]
			a, b := t.start+l[0], t.start+l[1]
			return s[:a] + v + s[b:]
		}
		return s
	case 2: // トークン削除
		return replaceTok("")
	case 3: // トークン複製
		return replaceTok(tok + " " + tok)
	case 4: // 名前の差し替え(入力中の別の名前、または未定義の名前)
		names := fuzzNames(s)
		r := "NoSuchName"
		if variant > 0 && len(names) > 0 {
			r = names[(variant*7919+pos)%len(names)]
		}
		// key=value なら値だけ差し替える
		if i := strings.LastIndexByte(tok, '='); i >= 0 && variant%2 == 0 {
			return replaceTok(tok[:i+1] + r)
		}
		return replaceTok(r)
	case 5: // ';' の削除・重複(pos 番目の出現)
		return fuzzEditNth(s, ";", pos, variant%2 == 0)
	case 6: // '*' の削除・重複
		return fuzzEditNth(s, "*", pos, variant%2 == 0)
	case 7: // 行の削除
		lines := fuzzLines(s)
		i := pos % len(lines)
		return strings.Join(append(lines[:i:i], lines[i+1:]...), "")
	case 8: // 行の複製
		lines := fuzzLines(s)
		i := pos % len(lines)
		out := append(append(lines[:i+1:i+1], lines[i]), lines[i+1:]...)
		return strings.Join(out, "")
	case 9: // 行の移動(別の位置へ)
		lines := fuzzLines(s)
		if len(lines) < 2 {
			return s
		}
		i := pos % len(lines)
		l := lines[i]
		rest := append(lines[:i:i], lines[i+1:]...)
		j := (pos/len(lines) + variant) % len(rest)
		out := append(append(rest[:j:j], l), rest[j:]...)
		return strings.Join(out, "")
	case 10: // 入力中の別のトークンを差し込む
		other := toks[(pos*31+variant)%len(toks)]
		return s[:tk.start] + s[other.start:other.end] + " " + s[tk.start:]
	case 11: // 記号の差し込み
		return s[:tk.start] + fuzzPunct[variant%len(fuzzPunct)] + s[tk.start:]
	case 12: // トークン内の1文字を記号に差し替え
		i := (pos / len(toks)) % len(tok)
		return replaceTok(tok[:i] + fuzzPunct[variant%len(fuzzPunct)] + tok[i+1:])
	case 13: // トークンの途中で切る
		i := (pos/len(toks))%len(tok) + 0
		return replaceTok(tok[:i])
	case 14: // 入力をトークン境界で打ち切る
		return s[:tk.start]
	case 15: // トークンの数値を ±1 / ×10 する系の小変化(数値欄が日付・個数のとき範囲外を作る)
		loc := fuzzNumberRe.FindAllStringIndex(tok, -1)
		if len(loc) == 0 {
			return s
		}
		l := loc[variant%len(loc)]
		num := tok[l[0]:l[1]]
		var r string
		switch variant % 4 {
		case 0:
			r = num + "0"
		case 1:
			r = "-" + strings.TrimLeft(num, "+-")
		case 2:
			r = num + "1"
		default:
			r = "0" + num
		}
		return replaceTok(tok[:l[0]] + r + tok[l[1]:])
	}
	return s
}

// fuzzEditNth は s 中の sep の (pos mod 出現数) 番目を削除(del)または重複させる
func fuzzEditNth(s, sep string, pos int, del bool) string {
	c := strings.Count(s, sep)
	if c == 0 {
		return s
	}
	k := pos % c
	i := -1
	for j := 0; j <= k; j++ {
		i += 1 + strings.Index(s[i+1:], sep)
	}
	if del {
		return s[:i] + s[i+len(sep):]
	}
	return s[:i] + sep + s[i:]
}

// --- 実行と不変条件 ----------------------------------------------------

// fuzzOutcome は1試行の結果
type fuzzOutcome struct {
	err     error
	slow    bool // 期限で中断された(*InterruptedError。遅い入力)
	hung    bool // 期限 + fuzzStuckGrace を過ぎても返らない(中断の確認が無いループ。ゴルーチンが残る)
	elapsed time.Duration
	stack   string // hung のときの全ゴルーチンのスタック
}

// runFuzzEntry は input をメモリ上の入力ファイル(fuzzEntryMem)として、期限 timeout 付きの
// ctx で EntryContext を実行する。入力・カタログ・出力ともメモリなので、試行ごとの一時ディレクトリは
// 要らない。期限が来れば EntryContext が *InterruptedError で返る(slow)のでゴルーチンは残らない。
// 万一それでも返らなければ(中断の確認が抜けたループ)、ゴルーチンを残したまま hung を返す。
func runFuzzEntry(t *testing.T, input string, catalog fs.FS, timeout time.Duration) fuzzOutcome {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	done := make(chan error, 1)
	start := time.Now()
	go func() {
		_, err := fuzzEntryMemContext(ctx, input, catalog, EntryOptions{Stdout: io.Discard, Stderr: io.Discard})
		done <- err
	}()
	select {
	case err := <-done:
		out := fuzzOutcome{err: err, elapsed: time.Since(start)}
		var ie *InterruptedError
		if errors.As(err, &ie) {
			out.slow = true
		}
		return out
	case <-time.After(timeout + fuzzStuckGrace):
		// 走り続けているゴルーチンのスタックも採る(どこで止まっているかの手がかり)
		buf := make([]byte, 1<<20)
		buf = buf[:runtime.Stack(buf, true)]
		return fuzzOutcome{hung: true, elapsed: time.Since(start), stack: string(buf)}
	}
}

// fuzzLeakedHangs はタイムアウトして走り続けているゴルーチンの数(探索モードのみ増える)
var fuzzLeakedHangs atomic.Int32

// checkFuzzOutcome は不変条件を確認する。探索モード(EESLISM_FUZZ_FINDINGS)では
// 違反を記録して続行し、通常は t.Fatalf にする。
func checkFuzzOutcome(t *testing.T, input string, out fuzzOutcome, stdoutLeak bool) {
	t.Helper()
	findings := os.Getenv("EESLISM_FUZZ_FINDINGS")
	var pe *PanicError
	switch {
	case out.hung:
		if findings != "" {
			recordFuzzFinding(t, findings, "hang", fmt.Sprintf("not interrupted within %v + %v", fuzzTimeout(), fuzzStuckGrace), input, out.stack)
			// 走り続けるゴルーチンが CPU を食い潰すので、溜まったらワーカーを落として再起動させる
			if fuzzLeakedHangs.Add(1) >= 3 {
				os.Exit(3)
			}
			return
		}
		t.Fatalf("EntryContext did not return within %v after the deadline (uninterruptible loop)\n--- input ---\n%s\n--- goroutines ---\n%s", fuzzStuckGrace, input, out.stack)
	case out.slow:
		if findings != "" {
			// 遅い入力(期限で中断した)。中断した関数ごとに最小の入力を1件残す
			var ie *InterruptedError
			errors.As(out.err, &ie)
			recordFuzzFinding(t, findings, "slow", "interrupted in "+ie.Func+"\n"+out.err.Error(), input, "")
			return
		}
		t.Fatalf("EntryContext did not finish within %v: %v\n--- input ---\n%s", fuzzTimeout(), out.err, input)
	case errors.As(out.err, &pe):
		if findings != "" {
			key := fmt.Sprintf("%s|%s:%d|%T", shortFuncName(pe.Func), filepath.Base(pe.File), pe.Line, pe.Value)
			recordFuzzFinding(t, findings, "panic", key+"\n"+pe.Error(), input, string(pe.Stack))
			return
		}
		t.Fatalf("EntryWithOptions returned *PanicError: %v\n--- input ---\n%s", pe, input)
	case out.err != nil:
		var ee *ExitError
		if !errors.As(out.err, &ee) {
			t.Fatalf("EntryWithOptions returned unexpected error %T: %v", out.err, out.err)
		}
	}
	if stdoutLeak && findings != "" {
		recordFuzzFinding(t, findings, "stdout", "direct write to os.Stdout", input, "")
	}
}

// recordFuzzFinding は探索で見つかった違反を key ごとに1件(最小の入力)だけ残す。
func recordFuzzFinding(t *testing.T, dir, kind, key, input, stack string) {
	h := sha256.Sum256([]byte(kind + "\n" + strings.SplitN(key, "\n", 2)[0]))
	name := kind + "-" + hex.EncodeToString(h[:6])
	if kind == "hang" {
		// ハングは発生箇所が分からないので入力ごとに残す
		h2 := sha256.Sum256([]byte(input))
		name = kind + "-" + hex.EncodeToString(h2[:6])
	}
	p := filepath.Join(dir, name+".txt")
	if old, err := os.ReadFile(p + ".input"); err == nil && len(old) <= len(input) {
		return
	}
	_ = os.MkdirAll(dir, 0755)
	_ = os.WriteFile(p+".input", []byte(input), 0644)
	_ = os.WriteFile(p, []byte(key+"\n\n"+stack), 0644)
}

// fuzzStdout は探索モードで os.Stdout をファイルに差し替え、試行中に直接書かれたかを調べる
// (u_psy.go の FNPws/FNXp のゼロ割警告は出力先を持たず fmt.Printf で出す)。
var fuzzStdout struct {
	once sync.Once
	f    *os.File
}

func fuzzStdoutSize() int64 {
	if os.Getenv("EESLISM_FUZZ_FINDINGS") == "" {
		return -1
	}
	fuzzStdout.once.Do(func() {
		f, err := os.CreateTemp(os.Getenv("EESLISM_FUZZ_FINDINGS"), "stdout-*.log")
		if err == nil {
			fuzzStdout.f = f
			os.Stdout = f
		}
	})
	if fuzzStdout.f == nil {
		return -1
	}
	st, err := fuzzStdout.f.Stat()
	if err != nil {
		return -1
	}
	return st.Size()
}

// fuzzEntryMem は input を入力ファイル "fuzz.txt" として、カタログ catalog・出力 MemOutput の
// メモリ上の入出力で EntryWithOptions を実行する(ディスクに何も書かない)。
func fuzzEntryMem(input string, catalog fs.FS, opts EntryOptions) (*MemOutput, error) {
	return fuzzEntryMemContext(context.Background(), input, catalog, opts)
}

// fuzzEntryMemContext は fuzzEntryMem の ctx 付き(EntryContext)。
func fuzzEntryMemContext(ctx context.Context, input string, catalog fs.FS, opts EntryOptions) (*MemOutput, error) {
	out := NewMemOutput()
	opts.InputFS = fstest.MapFS{"fuzz.txt": {Data: []byte(input)}}
	opts.CatalogFS = catalog
	opts.Output = out
	return out, EntryContext(ctx, "fuzz.txt", ".", opts)
}

var (
	fuzzCatalogOnce sync.Once
	fuzzCatalogMap  fstest.MapFS
	fuzzCatalogErr  error
)

// fuzzCatalog はカタログ(../Base の全ファイル)をメモリに読み込んだ fs.FS を返す(プロセスで1回だけ読む)。
func fuzzCatalog(tb testing.TB) fs.FS {
	fuzzCatalogOnce.Do(func() {
		fuzzCatalogMap, fuzzCatalogErr = loadMapFS(fuzzEflPath(tb))
	})
	if fuzzCatalogErr != nil {
		tb.Fatal(fuzzCatalogErr)
	}
	return fuzzCatalogMap
}

// loadMapFS はディレクトリ dir 直下の通常ファイルを fstest.MapFS に読み込む。
func loadMapFS(dir string) (fstest.MapFS, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	m := fstest.MapFS{}
	for _, e := range ents {
		if !e.Type().IsRegular() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		m[e.Name()] = &fstest.MapFile{Data: b}
	}
	return m, nil
}

func fuzzEflPath(tb testing.TB) string {
	p, err := filepath.Abs("../Base")
	if err != nil {
		tb.Fatal(err)
	}
	return p
}

func fuzzOne(t *testing.T, input string, catalog fs.FS) {
	before := fuzzStdoutSize()
	cwdBefore := fuzzCwdNames()
	out := runFuzzEntry(t, input, catalog, fuzzTimeout())
	leak := before >= 0 && fuzzStdoutSize() > before
	checkFuzzOutcome(t, input, out, leak)
	// 入出力はすべてメモリなので、作業ディレクトリにファイルが増えたら
	// OutputFS を素通りした直接のファイル作成(探索モードのみ調べる)
	if cwdBefore != nil {
		for n := range fuzzCwdNames() {
			if !cwdBefore[n] {
				recordFuzzFinding(t, os.Getenv("EESLISM_FUZZ_FINDINGS"), "file", "direct file creation: "+n, input, "")
				_ = os.Remove(n)
			}
		}
	}
}

// fuzzCwdNames は探索モードのとき作業ディレクトリ直下の名前の集合を返す(それ以外は nil)。
func fuzzCwdNames() map[string]bool {
	if os.Getenv("EESLISM_FUZZ_FINDINGS") == "" {
		return nil
	}
	ents, err := os.ReadDir(".")
	if err != nil {
		return nil
	}
	m := make(map[string]bool, len(ents))
	for _, e := range ents {
		m[e.Name()] = true
	}
	return m
}

// FuzzEntry は短期間化したシード入力(testdata/fuzzseeds)にトークン・行単位の
// 構造化変異(mutateFuzzInput)を施して Entry に与える。
// seed はシードの番号(シード数で剰余)、ops は変異の列(3バイトで1操作)。
func FuzzEntry(f *testing.F) {
	seeds := cachedFuzzSeeds(f)
	for i := range seeds {
		f.Add(uint8(i), []byte{})
	}
	// 変異の例(数値→文字、名前を未定義に、';' 削除、行削除)
	f.Add(uint8(0), []byte{0x00, 0x00, 0x10})
	f.Add(uint8(1), []byte{0x04, 0x00, 0x20})
	f.Add(uint8(2), []byte{0x05, 0x00, 0x03, 0x07, 0x00, 0x09})
	catalog := fuzzCatalog(f)
	f.Fuzz(func(t *testing.T, seed uint8, ops []byte) {
		input := mutateFuzzInput(seeds[int(seed)%len(seeds)], ops)
		fuzzOne(t, input, catalog)
	})
}

// FuzzEntryRaw は入力全体をバイト列として変異させる(構文の外側・字句解析の異常系)。
func FuzzEntryRaw(f *testing.F) {
	for _, s := range cachedFuzzSeeds(f) {
		f.Add([]byte(s))
	}
	catalog := fuzzCatalog(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > fuzzMaxInput {
			t.Skip()
		}
		fuzzOne(t, string(data), catalog)
	})
}

// TestFuzzMutatorDeterministic は、ミューテータが同じ (seed, ops) で同じ入力を返し、
// 空の ops ではシードを変えないことを確認する(再現入力の安定性)。
func TestFuzzMutatorDeterministic(t *testing.T) {
	seeds := loadFuzzSeeds(t)
	ops := []byte{0x00, 0x01, 0x02, 0x14, 0x30, 0x05, 0x27, 0x00, 0x11, 0x0c, 0x07, 0x77}
	for i, s := range seeds {
		if got := mutateFuzzInput(s, nil); got != s {
			t.Errorf("seed %d changed by empty ops", i)
		}
		a, b := mutateFuzzInput(s, ops), mutateFuzzInput(s, ops)
		if a != b {
			t.Errorf("seed %d: mutation is not deterministic", i)
		}
		if a == s {
			t.Errorf("seed %d: ops did not mutate the input", i)
		}
	}
	// すべての操作種別がどの位置でも panic しない
	for kind := 0; kind < 16; kind++ {
		for v := 0; v < 16; v++ {
			for _, pos := range []int{0, 1, 7, 255, 65535} {
				_ = applyFuzzOp(seeds[0], kind, v, pos)
				_ = applyFuzzOp("x", kind, v, pos)
				_ = applyFuzzOp("", kind, v, pos)
			}
		}
	}
}

// TestFuzzDumpInput は fuzz のコーパスファイル(go test fuzz v1 形式)から Entry に渡す
// 入力テキストを再構成して書き出す(探索で見つかった入力の調査用。通常は skip)。
//
//	EESLISM_FUZZ_DUMP=testdata/fuzz/FuzzEntry/xxxx EESLISM_FUZZ_DUMP_OUT=/tmp/in.txt \
//	  go test ./eeslism -run TestFuzzDumpInput
func TestFuzzDumpInput(t *testing.T) {
	src, out := os.Getenv("EESLISM_FUZZ_DUMP"), os.Getenv("EESLISM_FUZZ_DUMP_OUT")
	if src == "" || out == "" {
		t.Skip("EESLISM_FUZZ_DUMP / EESLISM_FUZZ_DUMP_OUT not set")
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var vals []string
	for _, l := range lines[1:] {
		i, j := strings.IndexByte(l, '('), strings.LastIndexByte(l, ')')
		v, err := strconv.Unquote(l[i+1 : j])
		if err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		vals = append(vals, v)
	}
	var input string
	switch len(vals) {
	case 1: // FuzzEntryRaw
		input = vals[0]
	case 2: // FuzzEntry: byte(seed), []byte(ops)。rune リテラルは1文字の文字列になる
		seeds := loadFuzzSeeds(t)
		seed := []rune(vals[0])[0]
		input = mutateFuzzInput(seeds[int(seed)%len(seeds)], []byte(vals[1]))
	default:
		t.Fatalf("unexpected corpus entry: %q", lines)
	}
	if err := os.WriteFile(out, []byte(input), 0644); err != nil {
		t.Fatal(err)
	}
}

// TestFuzzRunInput は1つの入力ファイルを fuzz と同じ条件(タイムアウト付き)で実行し、
// 結果(ハングならスタック)を表示する(調査用。通常は skip)。
//
//	EESLISM_FUZZ_RUN=/tmp/in.txt EESLISM_FUZZ_TIMEOUT=5s go test ./eeslism -run TestFuzzRunInput -v
func TestFuzzRunInput(t *testing.T) {
	src := os.Getenv("EESLISM_FUZZ_RUN")
	if src == "" {
		t.Skip("EESLISM_FUZZ_RUN not set")
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	out := runFuzzEntry(t, string(b), fuzzCatalog(t), fuzzTimeout())
	if out.hung {
		t.Fatalf("hang (%v)\n%s", out.elapsed, out.stack)
	}
	t.Logf("err = %v (%v)", out.err, out.elapsed)
	var pe *PanicError
	if errors.As(out.err, &pe) {
		t.Logf("%s", pe.Stack)
	}
}
