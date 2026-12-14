package eeslism

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEntry_DuplicateAndReorderedSections: 同じセクションが2回以上ある入力・依存先より前にセクションを
// 書いた入力も(C版と同じく)計算する。Building は最後のセクションを表し、前のセクションはテキストの
// 位置で構築してから置き換える(Building.buildOrder)。依存先より前のセクションはその時点で構築済みの
// ものだけを引く。
func TestEntry_DuplicateAndReorderedSections(t *testing.T) {
	seed, err := os.ReadFile(filepath.Join(fuzzSeedDir, "rmac.txt"))
	if err != nil {
		t.Fatal(err)
	}
	orig := string(seed)
	catalog := fuzzCatalog(t)
	run := func(input string) (*MemOutput, string, error) {
		var so strings.Builder
		out, err := fuzzEntryMem(input, catalog, EntryOptions{Stdout: &so})
		return out, so.String(), err
	}
	base, _, err := run(orig)
	if err != nil {
		t.Fatal(err)
	}
	exsrf := orig[strings.Index(orig, "EXSRF\n"):]
	exsrf = exsrf[:strings.Index(exsrf, "*\n")+2]
	cases := []struct {
		name, old, new string
		same           bool   // .es が元の入力と同じ
		wantOut        string // 標準出力に含まれる
	}{
		{"duplicate EXSRF", exsrf, exsrf + "\n" + exsrf, true, ""},
		{"duplicate TITLE", "GDAT\n", "TITLE\n\tsecond ;\n\nGDAT\n", false, ""},
		{"duplicate WALL", "ROOM\n", "WALL\n\t-E:ExtWall2 RC-150 ;\n*\n\nROOM\n", true, ""},
		{"unused WALL after ROOM", "SYSCMP\n", "WALL\n\t-E:Other RC-150 ;\n*\n\nSYSCMP\n", true, ""},
		{"CONTL before SYSPTH", "SYSPTH\n", "CONTL\n\tACPath=ON ;\n*\n\nSYSPTH\n", true, "xxx <kynameptr> xxx ACPath"},
	}
	for _, tc := range cases {
		if !strings.Contains(orig, tc.old) {
			t.Fatalf("%s: seed does not contain %q", tc.name, tc.old)
		}
		out, stdout, err := run(strings.Replace(orig, tc.old, tc.new, 1))
		if err != nil {
			t.Errorf("%s: %v\n%s", tc.name, err, stdout)
			continue
		}
		if tc.wantOut != "" && !strings.Contains(stdout, tc.wantOut) {
			t.Errorf("%s: stdout does not contain %q", tc.name, tc.wantOut)
		}
		if !tc.same {
			continue
		}
		for name, want := range base.Files() {
			if strings.HasSuffix(name, ".es") && !bytes.Equal(want, out.Files()[name]) {
				t.Errorf("%s: %s differs from the input without the extra section", tc.name, name)
			}
		}
	}
}
