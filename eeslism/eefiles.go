package eeslism

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

/*
eeflopen (Energy Simulation File Open)

この関数は、建物のエネルギーシミュレーションに必要な入力ファイル（気象データなど）と、
出力ファイル（シミュレーション結果）をオープンします。

建築環境工学的な観点:
  - **気象データファイルのオープン**: 建物のエネルギーシミュレーションには、
    外気温度、湿度、日射量などの気象データが不可欠です。
    `Simc.Wfname`で指定された気象データファイル（通常は年間気象データ）をオープンし、
    シミュレーション中に気象データを読み込めるようにします。
    `Simc.Fwdata`と`Simc.Fwdata2`の二つのファイルポインターは、
    気象データを複数回読み込む必要がある場合（例えば、異なる計算モジュールで同時にアクセスする場合）に用いられます。
  - **supw.eflファイルのオープン**: `supw.efl`は、
    おそらく給水温度や地中温度など、
    シミュレーションに必要な補助的な気象データや環境データが格納されているファイルです。
    これらのデータは、給湯負荷計算や地中熱交換器の計算などに用いられます。
  - **出力ファイルの準備**: シミュレーション結果を格納するための出力ファイル（`Flout`）を準備します。
    `fl.Fname = Simc.Ofname + string(fl.Idn) + ".es"` のように、
    出力ファイル名が自動的に生成され、
    結果を効率的に保存できるようにします。
  - **エラーハンドリング**: ファイルのオープンに失敗した場合、
    エラーメッセージを出力し、プログラムを終了します。
    これは、シミュレーションの実行に必要なファイルが正しく読み込まれていることを確認し、
    シミュレーションの信頼性を確保するために重要です。

この関数は、建物のエネルギーシミュレーションのデータ入出力の基盤を形成し、
シミュレーションの正確性、安定性、および再現性を向上させるための重要な役割を果たします。
*/
func (Simc *SIMCONTL) eeflopen(Flout []*FLOUT, efl_path string) {
	// 気象データファイルを開く
	if Simc.Wdtype == 'H' {
		// カタログ(efl_path。EntryOptions.CatalogFS)から開く。OS の efl_path では
		// 従来どおり絶対パスはそのまま、相対パスは efl_path 起点(osDirFS)。
		efl := Simc.files.catalogFS(efl_path)

		var err error
		Simc.Fwdata, err = openReadSeeker(efl, Simc.Wfname)
		if err != nil {
			Eprint(Simc.msg(), "<eeflopen>", Simc.Wfname) // C版はパスを付けない気象データファイル名を出す
			Preexit(Simc.stdout())
			eeslismExit(EXIT_WFILE)
		}
		Simc.Fwdata2, err = openReadSeeker(efl, Simc.Wfname)
		if err != nil {
			Eprint(Simc.msg(), "<eeflopen>", Simc.Wfname)
			Preexit(Simc.stdout())
			eeslismExit(EXIT_WFILE)
		}

		Simc.Ftsupw, err = fs.ReadFile(efl, "supw.efl")
		if err != nil {
			Eprint(Simc.msg(), "<eeflopen>", "supw.efl")
			Preexit(Simc.stdout())
			eeslismExit(EXIT_SUPW)
		}
	}

	// Fname = Simc.ofname + ".log"
	// ferr, err := os.Create(Fname)
	// if err != nil {
	//     fmt.Println(err)
	//     eeslismExit(1)
	// }

	// 出力ファイルを開く
	for _, fl := range Flout {
		fl.Fname = Simc.Ofname + string(fl.Idn) + ".es"
		fl.F = new(strings.Builder)
	}
}

/*
eeflcloseInput (Energy Simulation Input File Close)

この関数は、`eeflopen`および`Vcfdata`が開いた**入力**ファイル
（気象データファイル、VCFILE）のディスクリプタを閉じます。

C版の`eeflclose`(`ee/eefiles.c`)には`fclose(Simc->fwdata)`が
コメントアウトされた状態で残っており、C版は入力ファイルを閉じないまま
プロセス終了に任せています。単発実行の CLI ではそれで問題になりませんが、
Go版をライブラリとして使う場合は`Entry`を繰り返し呼ぶことになるため、
1回の`Entry`で開いたものは1回の`Entry`で閉じる必要があります
（閉じないとファイルディスクリプタが枯渇します）。

`Fwdata`/`Fwdata2`/`VCFILE.Fi`は`io.ReadSeeker`型で宣言されており、
テストが`bytes.Reader`などを注入できます。そのため`io.Closer`を実装している
場合（実体が`*os.File`の場合）のみ閉じ、閉じたフィールドは nil にして
二重クローズを防ぎます。

なお`VCFILE.Fi`は現在`buildVcfile`が全量をメモリに読み込んで
`strings.Reader`/`bytes.Reader`を入れるため（`openVcfileData`参照）、
実際に閉じるものはありません。呼び出し側が`*os.File`を差し込んだ場合に
備えて処理は残してあります。

出力ファイルの後始末は`Eeflclose`が担当します（役割を分けてあります）。
*/
func (Simc *SIMCONTL) eeflcloseInput() {
	closeIfCloser := func(r io.ReadSeeker) {
		if c, ok := r.(io.Closer); ok && c != nil {
			c.Close()
		}
	}

	closeIfCloser(Simc.Fwdata)
	Simc.Fwdata = nil
	closeIfCloser(Simc.Fwdata2)
	Simc.Fwdata2 = nil

	for i := range Simc.Vcfile {
		closeIfCloser(Simc.Vcfile[i].Fi)
		Simc.Vcfile[i].Fi = nil
	}
}

// SIMCONTL.Ferr はログ(デバッグ出力)の出力先(旧パッケージ変数 Ferr、C 版の ferr)。
// NewSIMCONTL で nil(C版 e79.c の `ferr = NULL`)、Gdata が `<出力名>.log` を開いて
// 差し替え(`*log` 無しなら nil)、Eeflclose(またはエラー時の Entry の defer)が
// この closeLogFile で閉じて nil に戻す。nil のとき Eprint は標準出力にだけ出す(C版と同じ)。
// Fwdata と同じく入力処理中に開いて終了時に閉じるファイルハンドルであり、
// 計算中に変化する状態ではないので、Runtime ではなく SIMCONTL 直下に置いている。
//
// closeLogFile は Gdata が開いたログファイル(Simc.Ferr)を閉じて nil に戻す。
// nil(`*log` 無し)のときは何もしない。呼び出し側が os.Stderr 等を差し込んだ場合
// (テスト等)はそれを閉じない。io.Closer でない Writer(bytes.Buffer 等)は閉じずに nil に戻す。
func (Simc *SIMCONTL) closeLogFile() {
	f := Simc.Ferr
	if f != nil && f != io.Writer(os.Stderr) && f != io.Writer(os.Stdout) {
		if c, ok := f.(io.Closer); ok {
			c.Close()
		}
		Simc.Ferr = nil
	}
}

/*
Eeflclose (Energy Simulation File Close)

この関数は、建物のエネルギーシミュレーションで使用された出力ファイルを閉じ、
バッファリングされたデータをファイルに書き込みます。

建築環境工学的な観点:
  - **出力ファイルのクローズ**: シミュレーションが完了した後、
    出力ファイルを適切に閉じることが重要です。
    これにより、全てのシミュレーション結果がファイルに確実に書き込まれ、
    データの破損や欠落を防ぎます。
  - **バッファリングされたデータの書き込み**: `fmt.Fprint(fo, fl.F)` は、
    メモリ上にバッファリングされていたシミュレーション結果をファイルに書き込みます。
    これにより、シミュレーション中に発生した全てのデータが保存されます。
  - **エラーハンドリング**: ファイルのクローズに失敗した場合、
    エラーメッセージを出力し、プログラムを終了します。
    これは、シミュレーション結果が正しく保存されていることを確認し、
    シミュレーションの信頼性を確保するために重要です。

この関数は、建物のエネルギーシミュレーションのデータ入出力の最終ステップであり、
シミュレーション結果の完全性と信頼性を確保するための重要な役割を果たします。
*/
func Eeflclose(Simc *SIMCONTL, Flout []*FLOUT) {
	var fl *FLOUT

	// C版は `if (ferr) fclose(ferr)`。ログファイル(Gdata が開く <ofname>.log)の
	// ときだけ閉じる(テスト等で os.Stderr を差し込んだ場合に stderr を閉じないため)。
	Simc.closeLogFile()

	for _, fl = range Flout {
		fo, err := Simc.files.Create(fl.Fname)
		if err != nil {
			Eprint(Simc.msg(), "<eeflopen>", fl.Fname)
			eeslismExit(EXIT_WFILE)
		}
		defer fo.Close()

		fmt.Fprint(fo, fl.F)
		fmt.Fprintln(fo, "-999")
	}
}
