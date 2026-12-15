// C版出力と「今の Go 版」の出力のバイト比較テスト
//
// tests/comparison/testdata 配下の全比較ケースについて、今のコードで Go 版を実行し、
// 生成した .es を c_output(C版の基準値)とバイト単位で突き合わせる。
//
//	go test ./eeslism -run TestComparisonBytes                         # 代表ケース(annual_test を除く全ケース)
//	EESLISM_COMPARISON_ALL=1 go test ./eeslism -run TestComparisonBytes # 年間計算も含む全ケース
//	go test -tags cmath ./eeslism -run TestComparisonBytes             # C の libm で計算した場合
//
// 位置づけ:
//   - TestComparison_* は保存済みの go_output(過去の Go 出力)と c_output を許容誤差付きで
//     比べるだけで、今のコードを実行しない。TestSimulation_* は今の Go を実行するが6系統のみ。
//     本テストが「今の Go = C」を全ケースで直接確かめる唯一の自動テストになる。
//   - 一致しないファイルは comparisonByteAllowlist(comparison_bytes_allow*_test.go)に
//     理由の区分付きで登録する。登録したファイルも「差が登録した区分の範囲に収まっていること」を
//     検査するので、許可リストは「そのファイルの比較を外す」ものではない。
//   - 登録したのに差が消えた(または区分の一部が不要になった)エントリは FAIL にする
//     (登録簿の陳腐化を放置しないため。knownBaselineAnomalies と同じ方針)。
//
// c_output の .es は git で追跡しているので、新しい clone・CI でも比べられる。ただし年間計算
// annual_test.txt の基準値(約490MB)は容量のため追跡しておらず、c_output が無ければ
// untrackedBaselines の理由を表示して SKIP する。c_output が1件も無い環境でも理由を表示して SKIP する。
// 基準値の作り方は tests/comparison/regenerate_c_output.sh を参照。
package eeslism

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// comparisonAllEnv を空でない値にすると、代表ケースだけでなく全ケースを比べる。
const comparisonAllEnv = "EESLISM_COMPARISON_ALL"

// comparisonSlowCases は既定(代表ケース)の実行から外す入力(testdata からの相対パス)。
// 年間計算(出力 240MB)で、1本で全入力の Entry 時間の半分以上(約23秒)を占めるため。
// EESLISM_COMPARISON_ALL=1 で比べる。同じ年間計算でも vav_annual_test(約3秒)は、許可リストの
// エントリが最も多いので既定でも比べる。
var comparisonSlowCases = map[string]bool{
	"L4_annual/standard_house/annual_test.txt": true,
}

// comparisonBaseline は入力1つに対応する C版基準値の置き場所1つ。
type comparisonBaseline struct {
	Key     string // 登録簿キー(knownBaselineAnomalies と同じ形式。例 "L2_equipment/pump_pipe/variants/pipe_room_test")
	COutDir string // c_output ディレクトリ
}

// comparisonInput は比較ケースの入力 .txt 1つ。
type comparisonInput struct {
	Rel       string // testdata からの相対パス(例 "L2_equipment/pump_pipe/pipe_room_test.txt")
	CaseDir   string // 入力のあるディレクトリ(入力から参照されるファイルもここから読む)
	Name      string // 入力のファイル名(例 "pipe_room_test.txt")
	Key       string // 基準値が無いときに登録簿を引くキー(メインなら "<L>/<case>"、それ以外は ".../variants/<名前>")
	Baselines []comparisonBaseline
}

// comparisonMainInput はケースディレクトリのメイン入力(拡張子なし)を返す。
// tests/comparison/regenerate_c_output.sh と同じ規則: {ケース名}_test.txt > {ケース名}.txt >
// 名前順で最初の .txt。メインの基準値は <case>/c_output、それ以外は variants/<名前>/c_output。
func comparisonMainInput(caseDir string, txts []string) string {
	name := filepath.Base(caseDir)
	for _, cand := range []string{name + "_test", name} {
		for _, t := range txts {
			if t == cand {
				return cand
			}
		}
	}
	if len(txts) > 0 {
		return txts[0]
	}
	return ""
}

// discoverComparisonInputs は testdata 配下の全入力と、それぞれの基準値の置き場所を列挙する。
// 1つの入力にメインと variants の両方の基準値がある場合(過去にメイン入力の名前が変わった
// ケース)は両方を返す。入力の無い variants ディレクトリは orphans に返す。
func discoverComparisonInputs(root string) (inputs []comparisonInput, orphans []string, err error) {
	levels, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, err
	}
	for _, lv := range levels {
		if !lv.IsDir() || !strings.HasPrefix(lv.Name(), "L") {
			continue
		}
		caseEntries, err := os.ReadDir(filepath.Join(root, lv.Name()))
		if err != nil {
			return nil, nil, err
		}
		for _, ce := range caseEntries {
			if !ce.IsDir() {
				continue
			}
			caseKey := lv.Name() + "/" + ce.Name()
			caseDir := filepath.Join(root, lv.Name(), ce.Name())
			files, err := os.ReadDir(caseDir)
			if err != nil {
				return nil, nil, err
			}
			var txts []string
			for _, f := range files {
				if !f.IsDir() && strings.HasSuffix(f.Name(), ".txt") {
					txts = append(txts, strings.TrimSuffix(f.Name(), ".txt"))
				}
			}
			sort.Strings(txts)
			main := comparisonMainInput(caseDir, txts)
			has := map[string]bool{}
			for _, b := range txts {
				has[b] = true
				in := comparisonInput{
					Rel:     caseKey + "/" + b + ".txt",
					CaseDir: caseDir,
					Name:    b + ".txt",
					Key:     caseKey + "/variants/" + b,
				}
				if b == main {
					in.Key = caseKey
					if isDir(filepath.Join(caseDir, "c_output")) {
						in.Baselines = append(in.Baselines, comparisonBaseline{Key: caseKey, COutDir: filepath.Join(caseDir, "c_output")})
					}
				}
				vdir := filepath.Join(caseDir, "variants", b, "c_output")
				if isDir(vdir) {
					in.Baselines = append(in.Baselines, comparisonBaseline{Key: caseKey + "/variants/" + b, COutDir: vdir})
				}
				inputs = append(inputs, in)
			}
			vents, _ := os.ReadDir(filepath.Join(caseDir, "variants"))
			for _, ve := range vents {
				if ve.IsDir() && !has[ve.Name()] {
					orphans = append(orphans, caseKey+"/variants/"+ve.Name())
				}
			}
		}
	}
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].Rel < inputs[j].Rel })
	return inputs, orphans, nil
}

// comparisonHaveCOutput は testdata 配下に c_output が1つでもあるかを返す。
func comparisonHaveCOutput(inputs []comparisonInput) bool {
	for _, in := range inputs {
		if len(in.Baselines) > 0 {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 差の分類
// ---------------------------------------------------------------------------

// byteDiffCategory は C版と Go版の .es の差の区分。
type byteDiffCategory string

const (
	// 最大値・最小値(またはしきい値を超えた時間数)が同じ値で複数の時刻に現れたとき、
	// どの時刻を書くかの違い。.es の種別 h(時刻)・H(時間数)の整数欄だけが異なり、
	// 値の欄はすべて一致する。値の最下位ビットの差で「同値」の判定が分かれたもの。
	catPeakTime byteDiffCategory = "equal-value max/min time choice"
	// しきい値を超えた時間数(種別 H)の違い。0 に丸められる程度の値が 0 より大きいか
	// 小さいかで時間数に数えるかが分かれたもの(同じファイルに catNegZero の差を伴う)。
	catHourCount byteDiffCategory = "near-zero hour count"
	// 書式で 0 に丸められた値の符号("-0.00" と "0.00")だけの違い。
	catNegZero byteDiffCategory = "-0 sign"
	// 値の最終桁が 1 だけ違う(libm の実装差による最下位ビットの差が丸めに現れたもの)。
	catLastDigit byteDiffCategory = "libm last digit"
	// ほぼ打ち消し合う和の残差(C・Go とも |値| < cancelResidualMax で、字句が違うもの)。
	// 例: 室の蓄熱量 Qsto = MRM*(Trold-Tr)/dTM の日積算。日の始めと終わりの室温が設定値に
	// 張り付くと和は 0 に近づき、残るのは丸め誤差だけ(C -8.882e-16 と Go 2.398e-14 等)。
	// その残差に libm の最下位ビットの差が現れる。物理量としては 0 で、-tags cmath では一致する。
	// 他の区分(-0 の符号・時間数・時刻・最終桁)に当たる差はそちらが優先する。
	catCancelResidual byteDiffCategory = "cancellation residual"
	// C版の基準値が 0 バイトの残骸(C版が異常終了した)。そのファイルは比べない。
	catCBroken byteDiffCategory = "C baseline broken"
)

// byteAllowEntry は許可リストの1エントリ。
type byteAllowEntry struct {
	Key      string           // 基準値のキー(comparisonBaseline.Key)
	File     string           // c_output 内のファイル名(path.Match のパターン可)
	Category byteDiffCategory // 許す差の区分
	Note     string           // 短い説明
}

// classifyESDiff は C版と Go版の .es の差を区分に分ける。
// 説明できない差があれば unexplained にその内容を返す。
func classifyESDiff(cData, goData []byte) (cats map[byteDiffCategory]int, unexplained []string) {
	cats = map[byteDiffCategory]int{}
	add := func(c byteDiffCategory) { cats[c]++ }
	bad := func(format string, a ...any) {
		if len(unexplained) < 5 {
			unexplained = append(unexplained, fmt.Sprintf(format, a...))
		}
	}

	cl := strings.Split(string(cData), "\n")
	gl := strings.Split(string(goData), "\n")
	if len(cl) != len(gl) {
		bad("行数が違う(C %d 行, Go %d 行)", len(cl), len(gl))
		return
	}

	// 欄の種別(h/H の判定用)。ES 形式で読めれば値の欄の位置から種別を引く。
	// 読めない(表形式や C版の欄数の食い違い)ときは字句の形(小数点の有無)で判定する。
	colType := esColumnTypes(cData)

	for i := range cl {
		if cl[i] == gl[i] {
			continue
		}
		ct := strings.Fields(cl[i])
		gt := strings.Fields(gl[i])
		if len(ct) != len(gt) {
			bad("%d 行目: 字句数が違う(C %d, Go %d)", i+1, len(ct), len(gt))
			continue
		}
		same := true
		for k := range ct {
			if ct[k] == gt[k] {
				continue
			}
			same = false
			typ, typed := colType(i, k)
			switch {
			case isSignedZeroPair(ct[k], gt[k]):
				add(catNegZero)
			case typed && typ == "h" && isIntToken(ct[k]) && isIntToken(gt[k]):
				add(catPeakTime)
			case typed && typ == "H" && isIntToken(ct[k]) && isIntToken(gt[k]):
				add(catHourCount)
			case !typed && isIntToken(ct[k]) && isIntToken(gt[k]):
				add(catPeakTime)
			case isLastDigitPair(ct[k], gt[k]):
				add(catLastDigit)
			case isCancelResidualPair(ct[k], gt[k]):
				add(catCancelResidual)
			default:
				bad("%d 行目 %d 字句目: C %q, Go %q", i+1, k+1, ct[k], gt[k])
			}
		}
		if same {
			bad("%d 行目: 空白だけが違う", i+1)
		}
	}
	return
}

// esColumnTypes は .es の「行番号・行内の字句位置 → 欄の種別」を引く関数を返す。
// ES 形式として読めない場合は常に typed=false を返す。
func esColumnTypes(data []byte) func(line, tok int) (string, bool) {
	none := func(int, int) (string, bool) { return "", false }
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || !strings.HasPrefix(strings.TrimSpace(lines[0]), "_") {
		return none
	}
	t, err := ReadES(bytes.NewReader(data))
	if err != nil || len(t.types) == 0 {
		return none
	}
	ntime := len(t.TimeMode)
	nv := len(t.types)
	// ReadES と同じ規則でレコードを辿り、各行の各字句が何番目の欄かを記録する。
	pos := map[int][]int{} // 行 → 字句ごとの欄番号(-1 は時刻)
	i := 0
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "#" {
			break
		}
	}
	for i++; i < len(lines); i++ {
		f := strings.Fields(lines[i])
		if len(f) > 0 && esAllNumeric(f) {
			break
		}
	}
	got := nv
	for ; i < len(lines); i++ {
		f := strings.Fields(lines[i])
		if len(f) == 0 {
			continue
		}
		if got < nv {
			idx := make([]int, len(f))
			for k := range f {
				idx[k] = got
				got++
			}
			pos[i] = idx
			continue
		}
		if f[0] == "-999" || len(f) != ntime {
			break
		}
		idx := make([]int, len(f))
		for k := range idx {
			idx[k] = -1
		}
		pos[i] = idx
		got = 0
	}
	return func(line, tok int) (string, bool) {
		idx, ok := pos[line]
		if !ok || tok >= len(idx) {
			return "", false
		}
		if idx[tok] < 0 {
			return "time", true
		}
		return t.types[idx[tok]], true
	}
}

func isIntToken(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

// isSignedZeroPair は a と b が「符号だけが違う 0」("-0.00" と "0.00" 等)かを返す。
func isSignedZeroPair(a, b string) bool {
	sa, sb := strings.TrimPrefix(a, "-"), strings.TrimPrefix(b, "-")
	if sa != sb {
		return false
	}
	v, err := strconv.ParseFloat(sa, 64)
	return err == nil && v == 0
}

// isLastDigitPair は a と b が同じ書式(小数の桁数)で、最終桁が 1 だけ違うかを返す。
func isLastDigitPair(a, b string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	da, db := decimals(a), decimals(b)
	if da != db {
		return false
	}
	va, err1 := strconv.ParseFloat(a, 64)
	vb, err2 := strconv.ParseFloat(b, 64)
	if err1 != nil || err2 != nil {
		return false
	}
	unit := 1.0
	for k := 0; k < da; k++ {
		unit /= 10
	}
	d := va - vb
	if d < 0 {
		d = -d
	}
	return d > unit*0.5 && d < unit*1.5
}

// cancelResidualMax は catCancelResidual とみなす値の大きさの上限(C・Go の両方がこれ未満)。
const cancelResidualMax = 1e-12

// isCancelResidualPair は a と b がともに数値で、|a| < cancelResidualMax かつ
// |b| < cancelResidualMax で、字句が違うかを返す(打ち消し合った和の丸め残差)。
func isCancelResidualPair(a, b string) bool {
	if a == b {
		return false
	}
	va, err1 := strconv.ParseFloat(a, 64)
	vb, err2 := strconv.ParseFloat(b, 64)
	if err1 != nil || err2 != nil {
		return false
	}
	return math.Abs(va) < cancelResidualMax && math.Abs(vb) < cancelResidualMax
}

func decimals(s string) int {
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}

// ---------------------------------------------------------------------------
// テスト本体
// ---------------------------------------------------------------------------

// byteAllowIndex は許可リストを「キー → ファイル → 区分 → エントリ」に引けるようにする。
type byteAllowIndex struct {
	entries []byteAllowEntry
	used    map[int]bool // 実際に必要だったエントリ
	checked map[int]bool // そのファイルを比べたエントリ(比べていないものは陳腐化を判定しない)
	mu      sync.Mutex
}

func newByteAllowIndex(entries []byteAllowEntry) *byteAllowIndex {
	return &byteAllowIndex{entries: entries, used: map[int]bool{}, checked: map[int]bool{}}
}

// lookup はキー・ファイルに当たるエントリの番号を返す。
func (x *byteAllowIndex) lookup(key, file string) []int {
	var out []int
	for i, e := range x.entries {
		if e.Key != key {
			continue
		}
		if ok, _ := path.Match(e.File, file); ok {
			out = append(out, i)
		}
	}
	return out
}

func (x *byteAllowIndex) mark(ids []int, used bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, i := range ids {
		x.checked[i] = true
		if used {
			x.used[i] = true
		}
	}
}

func (x *byteAllowIndex) markUsedCategory(ids []int, cat byteDiffCategory) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, i := range ids {
		x.checked[i] = true
		if x.entries[i].Category == cat {
			x.used[i] = true
		}
	}
}

// compareOneBaseline は1つの基準値ディレクトリと Go 版の出力を比べる。
func compareOneBaseline(t *testing.T, b comparisonBaseline, files map[string][]byte, allow *byteAllowIndex) {
	t.Helper()
	cAll, _ := esFilesIn(b.COutDir)
	if len(cAll) == 0 {
		t.Errorf("[%s] c_output に .es がありません: %s", b.Key, b.COutDir)
		return
	}
	identical := 0
	for _, f := range cAll {
		cData, err := os.ReadFile(filepath.Join(b.COutDir, f))
		if err != nil {
			t.Errorf("[%s] %s: %v", b.Key, f, err)
			continue
		}
		gData, ok := files[f]
		ids := allow.lookup(b.Key, f)
		if ok && bytes.Equal(cData, gData) {
			identical++
			allow.mark(ids, false)
			continue
		}

		// ここから先は一致しない。
		allowed := map[byteDiffCategory]bool{}
		for _, i := range ids {
			allowed[allow.entries[i].Category] = true
		}
		if allowed[catCBroken] && len(cData) == 0 {
			// C版の基準値が 0 バイトの残骸。Go 版の出力の有無・中身は問わない。
			allow.markUsedCategory(ids, catCBroken)
			continue
		}
		if !ok {
			t.Errorf("[%s] %s: Go 版がこのファイルを出力していません", b.Key, f)
			allow.mark(ids, false)
			continue
		}
		cats, unexplained := classifyESDiff(cData, gData)
		for c := range cats {
			allow.markUsedCategory(ids, c)
		}
		allow.mark(ids, false)
		var notAllowed []string
		for c, n := range cats {
			if !allowed[c] {
				notAllowed = append(notAllowed, fmt.Sprintf("%s ×%d", c, n))
			}
		}
		sort.Strings(notAllowed)
		if len(unexplained) > 0 || len(notAllowed) > 0 {
			msg := fmt.Sprintf("[%s] %s: C版とバイト一致しません", b.Key, f)
			if len(notAllowed) > 0 {
				msg += "\n  許可リストに無い区分の差: " + strings.Join(notAllowed, ", ")
			}
			if len(unexplained) > 0 {
				msg += "\n  区分に当てはまらない差(移植の不一致の可能性):\n    " + strings.Join(unexplained, "\n    ")
			}
			t.Error(msg)
		}
	}

	// Go 版だけが出力した .es(c_output にないもの)。
	var extra []string
	for name := range files {
		if strings.HasSuffix(name, ".es") && !contains(cAll, name) {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("[%s] Go 版だけが出力した .es があります(c_output に無い): %s", b.Key, strings.Join(extra, " "))
	}
	t.Logf("[%s] %d/%d files byte-identical", b.Key, identical, len(cAll))
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

// TestComparisonBytes は今の Go 版を各比較ケースで実行し、.es を c_output とバイト比較する。
func TestComparisonBytes(t *testing.T) {
	inputs, orphans, err := discoverComparisonInputs(comparisonTestdataRel)
	if err != nil {
		t.Fatalf("比較テストデータを列挙できません(%s): %v", comparisonTestdataRel, err)
	}
	if len(inputs) == 0 {
		t.Fatalf("比較テストの入力が1件も見つかりません: %s", comparisonTestdataRel)
	}
	if !comparisonHaveCOutput(inputs) {
		t.Skipf("C版の基準値(tests/comparison/testdata/**/c_output)がありません。" +
			"作り方: ./tests/comparison/regenerate_c_output.sh(open_eeslism の C版が必要)")
	}
	for _, o := range orphans {
		t.Errorf("入力 .txt の無い variants ディレクトリがあります: %s(入力を消したのなら variants も消す)", o)
	}

	all := os.Getenv(comparisonAllEnv) != ""
	allow := newByteAllowIndex(comparisonByteAllowlist())
	eflAbs, err := filepath.Abs("../Base")
	if err != nil {
		t.Fatal(err)
	}
	catalog := os.DirFS(eflAbs)

	var timesMu sync.Mutex
	times := map[string]time.Duration{}
	ran := map[string]bool{} // 比較まで終えた基準値キー(-run で絞ったときに陳腐化を誤判定しないため)

	t.Run("cases", func(t *testing.T) {
		for _, in := range inputs {
			in := in
			if len(in.Baselines) == 0 {
				// 基準値の無い入力: 既知(C版が異常終了・入力ではない)なら SKIP、未知なら FAIL。
				t.Run(in.Rel, func(t *testing.T) {
					if reason, absent := untrackedBaselineAbsent(filepath.Join(comparisonTestdataRel, in.Key), in.Key); absent {
						t.Skipf("[UNTRACKED] %s: c_output が無いので比較しない(想定どおり) — %s", in.Key, reason)
					}
					if reason, ok := knownBaselineAnomalies[in.Key]; ok {
						t.Skipf("known baseline gap [%s]: %s", in.Key, reason)
					}
					t.Errorf("入力 %s に C版の基準値がありません(%s/c_output)。"+
						"./tests/comparison/regenerate_c_output.sh で作るか、C版が異常終了するなら "+
						"knownBaselineAnomalies に理由付きで登録してください", in.Rel, in.Key)
				})
				continue
			}
			if !all && comparisonSlowCases[in.Rel] {
				continue
			}
			t.Run(in.Rel, func(t *testing.T) {
				for _, b := range in.Baselines {
					// 0 バイトだけ等の比較不能な基準値: 既知なら SKIP、未知なら FAIL。
					requireComparisonBaseline(t, filepath.Dir(b.COutDir))
				}
				t.Parallel()
				start := time.Now()
				out := NewMemOutput()
				var stdout strings.Builder
				err := EntryWithOptions(in.Name, ".", EntryOptions{
					InputFS:   os.DirFS(in.CaseDir),
					CatalogFS: catalog,
					Output:    out,
					Stdout:    &stdout,
					Stderr:    io.Discard,
				})
				timesMu.Lock()
				times[in.Rel] = time.Since(start)
				timesMu.Unlock()
				if err != nil {
					// C版も異常終了した既知の入力だけ許す(基準値は C版の残骸)。
					registered := false
					for _, b := range in.Baselines {
						if _, ok := knownBaselineAnomalies[b.Key]; ok {
							registered = true
						}
					}
					if !registered {
						t.Fatalf("Go 版がエラーで終了しました: %v\n%s", err, lastLines(stdout.String(), 10))
					}
					t.Logf("known: Go 版はエラーで終了(C版も異常終了した入力): %v", err)
				}
				files := out.Files()
				for _, b := range in.Baselines {
					compareOneBaseline(t, b, files, allow)
				}
				timesMu.Lock()
				for _, b := range in.Baselines {
					ran[b.Key] = true
				}
				timesMu.Unlock()
			})
		}
	})

	// 許可リストの点検(全サブテストの終了後)。
	known := map[string]bool{}
	for _, in := range inputs {
		for _, b := range in.Baselines {
			known[b.Key] = true
		}
	}
	countByCat := map[byteDiffCategory]int{}
	for i, e := range allow.entries {
		countByCat[e.Category]++
		_, untrackedAbsent := untrackedBaselineAbsent(filepath.Join(comparisonTestdataRel, e.Key), e.Key)
		switch {
		case !known[e.Key] && untrackedAbsent:
			// git 管理外の基準値(untrackedBaselines)が無い環境(新しい clone 等)。
			// ケースは SKIP しているので、許可リストのこの項目も照合しない。
		case !known[e.Key]:
			t.Errorf("許可リストのキーに当たる基準値がありません [%s] %s(%s)。ケースを消したのなら許可リストからも消してください",
				e.Key, e.File, e.Category)
		case !ran[e.Key]:
			// 今回は実行していない(代表ケース外)。陳腐化は判定できない。
		case !allow.checked[i]:
			t.Errorf("許可リストのファイルが c_output にありません [%s] %s(%s)", e.Key, e.File, e.Category)
		case !allow.used[i]:
			t.Errorf("許可リストのエントリが不要になりました [%s] %s(%s: %s)。"+
				"差が消えたので comparison_bytes_allow*_test.go から削除してください",
				e.Key, e.File, e.Category, e.Note)
		}
	}
	var cs []string
	for c, n := range countByCat {
		cs = append(cs, fmt.Sprintf("%s=%d", c, n))
	}
	sort.Strings(cs)
	t.Logf("allowlist: %d entries (%s), mode=%s", len(allow.entries), strings.Join(cs, ", "), map[bool]string{true: "all", false: "representative"}[all])

	// 所要時間(遅い順に上位10件)。
	type rt struct {
		rel string
		d   time.Duration
	}
	var rts []rt
	var sum time.Duration
	for r, d := range times {
		rts = append(rts, rt{r, d})
		sum += d
	}
	sort.Slice(rts, func(i, j int) bool { return rts[i].d > rts[j].d })
	if len(rts) > 10 {
		rts = rts[:10]
	}
	t.Logf("ran %d inputs, cumulative Entry time %v", len(times), sum.Round(time.Millisecond))
	for _, r := range rts {
		t.Logf("  %8v  %s", r.d.Round(time.Millisecond), r.rel)
	}
}

func lastLines(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

// TestIsCancelResidualPair は catCancelResidual の判定が狭い条件に留まることを確かめる。
func TestIsCancelResidualPair(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"-8.882e-16", "2.398e-14", true}, // annual_test_dqr.es の実例
		{"0", "3.5e-13", true},
		{"-9.9e-13", "9.9e-13", true},
		{"1e-11", "2e-14", false},         // 片方が 1e-12 以上
		{"2e-14", "-1e-11", false},        // 同上(Go 側)
		{"1e-12", "1e-13", false},         // 境界(1e-12 ちょうど)は含めない
		{"-1234.5", "1234.5", false},      // 大きな値の符号反転
		{"2.398e-14", "2.398e-14", false}, // 同じ字句
		{"abc", "1e-15", false},           // 数値でない
	}
	for _, c := range cases {
		if got := isCancelResidualPair(c.a, c.b); got != c.want {
			t.Errorf("isCancelResidualPair(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
	// 他の区分が優先する: "-0.00" と "0.00" は catNegZero、最終桁違いは catLastDigit。
	cats, unexplained := classifyESDiff([]byte("x -0.00 1.23 1e-15\n"), []byte("x 0.00 1.24 -3e-14\n"))
	if len(unexplained) != 0 || cats[catNegZero] != 1 || cats[catLastDigit] != 1 || cats[catCancelResidual] != 1 {
		t.Errorf("classifyESDiff: cats=%v unexplained=%v", cats, unexplained)
	}
	// 1e-11 を含む差は区分に当てはまらない。
	if _, unexplained := classifyESDiff([]byte("x 1e-11\n"), []byte("x 2e-14\n")); len(unexplained) != 1 {
		t.Errorf("1e-11 の差が説明できない差になっていません: %v", unexplained)
	}
}
