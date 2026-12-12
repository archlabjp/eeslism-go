package eeslism_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing/fstest"

	"github.com/archlabjp/eeslism-go/eeslism"
)

// 入力・カタログをディレクトリ(os.DirFS)から読み、出力をメモリ(MemOutput)に貯める。
// ディスクには何も書かない。InFile は InputFS 上の名前、efl_path は CatalogFS 上のディレクトリ。
func ExampleEntryWithOptions_memOutput() {
	out := eeslism.NewMemOutput()
	err := eeslism.EntryWithOptions("simple_room_full_test.txt", ".", eeslism.EntryOptions{
		InputFS:   os.DirFS("../tests/comparison/testdata/L1_basic/simple_room_full"),
		CatalogFS: os.DirFS("../Base"),
		Output:    out,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	rm, _ := out.File("simple_room_full_test_rm.es") // 室の時刻別計算値
	fmt.Println(len(out.Names()), "files")
	fmt.Println(strings.Join(strings.SplitN(string(rm), "\n", 3)[:2], " "))
	// Output:
	// 20 files
	// _rm# -ver ES4.6
}

// 入力をメモリ上のファイルシステム(fstest.MapFS など任意の fs.FS)で渡す。
// 入力から名前で参照されるファイル(PCM の物性値テーブル、VCFILE)も同じ InputFS から読む。
// 入力ファイルの中身だけなら EntryOptions.Input(io.Reader)でも渡せる。
func ExampleEntryWithOptions_mapFS() {
	input, _ := os.ReadFile("../tests/comparison/testdata/L1_basic/simple_room_full/simple_room_full_test.txt")
	var stdout bytes.Buffer // 進捗・メッセージ(C版の標準出力)

	out := eeslism.NewMemOutput()
	err := eeslism.EntryWithOptions("case/room.txt", "Base", eeslism.EntryOptions{
		Stdout:    &stdout,
		InputFS:   fstest.MapFS{"case/room.txt": {Data: input}},
		CatalogFS: os.DirFS(".."), // efl_path "Base" は CatalogFS 内のディレクトリ
		Output:    out,
	})
	fmt.Println(err)
	for _, name := range out.Names()[:3] {
		fmt.Println(name) // 出力名は入力名から決まる(CLI と同じ)
	}
	// Output:
	// <nil>
	// case/room.log
	// case/room_bdh.es
	// case/room_dc.es
}

// 出力をディレクトリに書く。入力は別のディレクトリから読み、入力の隣には何も書かない。
func ExampleDirOutput() {
	outDir, _ := os.MkdirTemp("", "eeslism-out")
	defer os.RemoveAll(outDir)

	err := eeslism.EntryWithOptions("simple_room_full_test.txt", ".", eeslism.EntryOptions{
		Stdout:    io.Discard,
		InputFS:   os.DirFS("../tests/comparison/testdata/L1_basic/simple_room_full"),
		CatalogFS: os.DirFS("../Base"),
		Output:    eeslism.DirOutput(outDir),
	})
	fmt.Println(err)
	_, statErr := os.Stat(filepath.Join(outDir, "simple_room_full_test_rm.es"))
	fmt.Println(statErr == nil)
	// Output:
	// <nil>
	// true
}
