package eeslism

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// buildingFuzzOutcome は1回の計算の結果(エラー・標準出力・計算結果ファイル)。
type buildingFuzzOutcome struct {
	err    error
	stdout string
	es     map[string][]byte
	hung   bool
}

// buildingFuzzMode は runBuildingFuzz の経路。
type buildingFuzzMode int

const (
	fuzzCLI    buildingFuzzMode = iota // CLI と同じ(parse → lift → build)
	fuzzForced                         // parse 直後に lift→lower した文書を CLI と同じく計算(lift が拒む並び・系統の無い文書は元のまま)
)

// lacksSystemSections は、室があるのに SYSCMP か SYSPTH の無い文書なら true。
func lacksSystemSections(d *InputDocument) bool {
	has := map[string]bool{}
	for _, sec := range d.Sections {
		has[sec.Name] = true
	}
	return has["ROOM"] && !(has["SYSCMP"] && has["SYSPTH"])
}

// runBuildingFuzz は input を mode の経路で計算する。
func runBuildingFuzz(t *testing.T, input, eflPath string, mode buildingFuzzMode) buildingFuzzOutcome {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "fuzz.txt")
	if err := os.WriteFile(p, []byte(input), 0644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	opts := EntryOptions{Stdout: &out, Stderr: &out}
	if mode == fuzzForced {
		opts.docHook = func(d *InputDocument) *InputDocument {
			// 室があるのに SYSCMP・SYSPTH の無い文書は、テキスト経路では「室の要素がありません」の
			// 入力エラーになるが、lower は室があれば SYSCMP・SYSPTH を書く(Run の ensureSystemSections と
			// 同じ補完)ので計算できてしまう。CLI は lower しない(lift した Building から構築する)。ここでも元のまま。
			if lacksSystemSections(d) {
				return d
			}
			b, err := liftInputDocument(d)
			if err != nil {
				return d
			}
			nd, err := b.lowerInputDocument()
			if err != nil {
				panic(err) // lift できたものは lower できなければならない
			}
			return nd
		}
	}
	done := make(chan error, 1)
	go func() { done <- EntryWithOptions(p, eflPath, opts) }()
	var res buildingFuzzOutcome
	select {
	case res.err = <-done:
	case <-time.After(fuzzTimeout()):
		return buildingFuzzOutcome{hung: true}
	}
	norm := strings.NewReplacer(dir, "<DIR>", strings.ReplaceAll(dir, "/", "\\"), "<DIR>")
	res.stdout = norm.Replace(out.String())
	res.es = map[string][]byte{}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if e.Name() != "fuzz.txt" {
			data, _ := os.ReadFile(filepath.Join(dir, e.Name()))
			res.es[e.Name()] = []byte(norm.Replace(string(data)))
		}
	}
	return res
}

// fuzzBuildingOne は CLI の経路と、lift → lower で正規化した文書を計算する経路で同じ結果になることを
// 確かめる。
//
// 不変条件: lift → lower を挟む経路で *PanicError にならない。正常終了した入力では計算結果
// (.es)と標準出力が一致し、入力エラーの入力では両経路とも *ExitError になる(メッセージは
// lower がラベルを明示する等で変わりうるので比べない)。
func fuzzBuildingOne(t *testing.T, input, eflPath string) {
	want := runBuildingFuzz(t, input, eflPath, fuzzCLI)
	if want.hung {
		t.Skip("original path hung")
	}

	got := runBuildingFuzz(t, input, eflPath, fuzzForced)
	if got.hung {
		t.Fatalf("Building path hung\n--- input ---\n%s", input)
	}
	var pe *PanicError
	if errors.As(got.err, &pe) && !errors.As(want.err, new(*PanicError)) {
		t.Fatalf("Building path returned *PanicError: %v\n--- input ---\n%s", pe, input)
	}
	var we, ge *ExitError
	switch {
	case want.err == nil && got.err == nil:
		if want.stdout != got.stdout {
			t.Fatalf("stdout differs\n--- want ---\n%s\n--- got ---\n%s\n--- input ---\n%s", want.stdout, got.stdout, input)
		}
		for name, w := range want.es {
			if !strings.HasSuffix(name, ".es") {
				continue
			}
			if !bytes.Equal(w, got.es[name]) {
				t.Fatalf("%s differs\n--- input ---\n%s", name, input)
			}
		}
	case errors.As(want.err, &we) && errors.As(got.err, &ge):
		// 両方とも入力エラー
	case errors.As(want.err, new(*PanicError)):
		// 今の経路の panic はファジング(FuzzEntry)の対象
	default:
		t.Fatalf("outcome differs: original=%v building=%v\n--- input ---\n%s", want.err, got.err, input)
	}
}

// FuzzEntryBuilding は FuzzEntry と同じ構造化変異の入力を、CLI の経路と lift → lower を挟む経路で
// 計算し、fuzzBuildingOne の不変条件を確かめる。
//
//	go test ./eeslism -run '^$' -fuzz FuzzEntryBuilding -fuzztime 60s
func FuzzEntryBuilding(f *testing.F) {
	seeds := cachedFuzzSeeds(f)
	for i := range seeds {
		f.Add(uint8(i), []byte{})
	}
	f.Add(uint8(0), []byte{0x00, 0x00, 0x10})
	f.Add(uint8(1), []byte{0x04, 0x00, 0x20})
	f.Add(uint8(2), []byte{0x05, 0x00, 0x03, 0x07, 0x00, 0x09})
	eflPath := fuzzEflPath(f)
	f.Fuzz(func(t *testing.T, seed uint8, ops []byte) {
		fuzzBuildingOne(t, mutateFuzzInput(seeds[int(seed)%len(seeds)], ops), eflPath)
	})
}

// TestBuilding_FuzzRegressInputs はファジングの回帰ケース(壊れた入力)で fuzzBuildingOne の
// 不変条件(lift→lower を挟む経路は panic せず CLI の経路と同じ種類の結果)を確かめる。
func TestBuilding_FuzzRegressInputs(t *testing.T) {
	eflPath := fuzzEflPath(t)
	for _, cs := range [][]fuzzRegressCase{fuzzRegressCasesCore, fuzzRegressCasesA, fuzzRegressCasesB, fuzzRegressCasesC} {
		for _, tc := range cs {
			t.Run(tc.name, func(t *testing.T) {
				fuzzBuildingOne(t, fuzzRegressInput(t, tc), eflPath)
			})
		}
	}
}
