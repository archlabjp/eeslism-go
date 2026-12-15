# EESLISM Go

EESLISM は、建物と設備（空調機・ボイラー・ヒートポンプ・蓄熱槽・太陽熱集熱器・PV など）を一体として扱う、建物熱環境・エネルギーの汎用シミュレーションプログラムです。テキストの入力ファイルに建物の外皮・室・内部発熱・設備機器・システム経路・制御・スケジュールを書き、気象データを使って時刻ごとの室温・熱負荷・機器の熱量やエネルギー消費量を計算し、時刻別・日別・月別の結果をファイルに出力します。

このリポジトリは、C 言語で書かれた原典 [open_eeslism](https://github.com/satoh-er/open_eeslism) を Go 言語に移植したものです。入力ファイルの書式は C 版と同じで、正しい入力に対する出力は C 版と一致することを比較テストで確かめています（[開発者向け](#開発者向け)）。原典を開発・公開された EESLISM 研究会の皆様に感謝します。

## 入手する

[Releases](https://github.com/archlabjp/eeslism-go/releases/latest) から、使う OS に合ったファイルをダウンロードして展開します。Go などのインストールは要りません。

| OS | ファイル |
|---|---|
| Windows（64bit） | `eeslism-go_<版>_windows_amd64.zip` |
| macOS（Apple シリコン、M1 以降） | `eeslism-go_<版>_darwin_arm64.tar.gz` |
| macOS（Intel） | `eeslism-go_<版>_darwin_amd64.tar.gz` |
| Linux（x86_64） | `eeslism-go_<版>_linux_amd64.tar.gz` |

展開したフォルダには、実行ファイル `eeslism-go`（Windows は `eeslism-go.exe`）、基礎データと東京の気象データの入った `Base/`、入力のサンプル `samples/`、`LICENSE`、使い方の `README.txt` が入っています。

```bash
# Linux・macOS
tar xzf eeslism-go_<版>_<OS>_<CPU>.tar.gz
cd eeslism-go_<版>_<OS>_<CPU>
./eeslism-go --version
```

```powershell
# Windows(PowerShell。zip はエクスプローラーで展開してもよい)
Expand-Archive eeslism-go_<版>_windows_amd64.zip -DestinationPath .
cd eeslism-go_<版>_windows_amd64
.\eeslism-go.exe --version
```

実行ファイルにはコード署名をしていないため、初めて実行するときに OS が警告を出すことがあります。

- Windows（「Windows によって PC が保護されました」）: 「詳細情報」→「実行」を押します。展開する前に zip のプロパティで「許可する」にチェックを入れておくか、展開したフォルダで PowerShell の `Get-ChildItem -Recurse | Unblock-File` を実行しても警告は出なくなります。
- macOS（「開発元を検証できないため開けません」など）: 展開したフォルダで `xattr -dr com.apple.quarantine .` を実行します。

ダウンロードしたファイルは、Release に添付の `checksums.txt`（SHA-256）で確かめられます（Linux は `sha256sum -c checksums.txt --ignore-missing`）。

### ソースからビルドする

最新の開発版を使うときや、Go ライブラリとして使うときは、ソースからビルドします。Go 1.27 以上（`go.mod` の `go 1.27.0`。リリースのビルドと CI は `toolchain go1.27.4`）と git が要ります。Go のインストール方法は https://go.dev/doc/install を参照してください。OS のパッケージで入る Go は古いことがあるので、`go version` で版を確かめてください。

```bash
git clone https://github.com/archlabjp/eeslism-go
cd eeslism-go
go build
```

`go build` で、リポジトリの直下に実行ファイル `eeslism-go` ができます。基礎データはリポジトリの `Base/` に、サンプルは `samples/` と `doc/samples/` にあります。

## 計算してみる

展開したフォルダで、1室モデルのサンプルを計算します。

```bash
./eeslism-go samples/simple_room.txt          # Linux・macOS
.\eeslism-go.exe samples\simple_room.txt      # Windows
```

ソースからビルドした場合は、リポジトリの直下で `./eeslism-go doc/samples/simple_room.txt` です（配布物の `samples/simple_room.txt` と同じものです）。

- 入力ファイル名を1つ渡します。
- 気象データ（入力の GDAT の `FILE w=` に書いたファイル）と、材料リスト `wbmlist.efl`・曜日 `dayweek.efl` などの基礎データは、`--efl` で指定したディレクトリから読みます。省略するとカレントディレクトリの `Base` です。ほかのディレクトリで実行するときは `--efl /path/to/Base` のように指定してください。`Base/` に入っている気象データは東京（`tokyo_3column_SI.has`）だけです。
- 出力ファイルは入力ファイルと同じディレクトリに、入力ファイル名から `.txt` を除いた名前で作られます（この例では `samples/simple_room_rm.es` など）。計算結果の `*.es` のほか、中間ファイル `*.ewk` とログ `*.log` もできます。
- 標準出力には、読み込んだデータセット名（`=== ROOM` など）と計算の進み具合が出ます。

標準住宅（19室の戸建住宅、1/1〜12/31 の年間計算、30分間隔、助走計算なし）のサンプルもあります。出力は約 240MB です。

```bash
./eeslism-go samples/standard-plan-no-hcap-PCM-CM-fsolm.txt
```

計算時間は、2026-12 に Intel Core Ultra 7 258V（WSL2 上の Linux）で測って約6秒（`time` の real で 5.7〜6.1 秒）でした。

配布物の `samples/` には、ほかに冷暖房付き・PCM・PV の1室モデルが入っています。リポジトリの `samples/` には、放射冷暖房（`radiant_floor_heating.txt`・`radiant_ceiling_cooling.txt`・`radiant_wall_heating.txt`）の例もあります。

## オプション

```
./eeslism-go <入力ファイル> [--efl <ディレクトリ>]
```

| オプション | 内容 | 既定値 |
|---|---|---|
| `<入力ファイル>` | 入力データファイル（必須） | なし |
| `--efl <ディレクトリ>` | 気象データ・基礎データ（`wbmlist.efl`・`dayweek.efl`・`reflist.efl` など）を読むディレクトリ。カレントディレクトリからの相対パスか絶対パス | `Base` |
| `-h`, `--help` | 使い方を表示する | |
| `--version` | 版・コミット・ビルド日時を表示する | |

## 終了コードとエラー

| 終了コード | 意味 |
|---|---|
| 0 | 計算が最後まで終わった |
| 0 以外 | 入力の誤りなどで止まった。C 版と同じ値（例: 入力ファイルが開けない 18、気象データが開けない 3、`Base` の `dayweek.efl` が開けない 5、壁体の材料が見つからない 8、入力の誤り 1）。不明なオプションや `--efl` の値が無いなど、コマンドラインの誤りでは使い方を標準エラーに出して、計算を始めずに 1 で終わる |
| 130 | Ctrl-C（SIGINT）または SIGTERM で中断した |

エラーメッセージは標準出力に次の形で出ます。`<関数名>` はエラーを見つけた処理、その後ろが問題の箇所と内容です。

```
xxx <Roomdata> xxx Room=SimpleRoom s=Vl=10*5*2.7 室の不明なキーです(部位のキーは部位の種類 -E などの後に書きます)
Press Hit Return Key .......
```

`.es` は計算の最後にまとめて書くので、途中で止まったときは作られません。よくある問題と対処は [doc/8_troubleshooting.md](doc/8_troubleshooting.md) にあります。

## 入力ファイルの書き方

- [format/README.md](format/README.md): データセット（GDAT・WALL・ROOM・SYSCMP・SYSPTH・CONTL など）ごとの書式
- [doc/7_tutorial.md](doc/7_tutorial.md): 1室モデルから設備を付けたモデルまで、順を追って作るチュートリアル
- [doc/2_inputdata.md](doc/2_inputdata.md): 入力データの解説（マニュアル第2章）

## 出力の読み方

主な出力ファイルは次のとおりです。詳しくは [doc/3_outputdata.md](doc/3_outputdata.md) を参照してください。

| ファイル | 内容 |
|---|---|
| `*_rm.es` | 室の時刻別の室内熱環境（室温・湿度など）・熱負荷・供給熱量 |
| `*_sc.es` | 機器の時刻別の出入口温度・熱量・エネルギー消費量など |
| `*_wd.es` | 時刻別の気象データ（外気温・方位別日射量など） |
| `*_dr.es`・`*_dc.es`・`*_dwd.es` | 室・機器・気象の日集計（積算・平均・最高・最低） |
| `*_mr.es`・`*_mc.es`・`*_mwd.es`・`*_mt.es` | 月集計（`_mt` は機器の月・時刻別のエネルギー消費量） |

`.es` はテキストファイルで、先頭のヘッダーと項目リストのあとに時刻ごとの値が並びます（書式は [doc/3_3.md](doc/3_3.md)）。

## C 版との違い

入力ファイルの書式と、正しい入力に対する出力は C 版と同じです。違うのは主に次の点です。

- **入力の誤りはエラーで止まる**: 不明なデータセット名やキー、置けない位置の指定など、C 版が黙って読み捨てたりクラッシュしたりする入力の誤りでも、Go 版はメッセージを出して止まります（終了コードは 0 以外）。誤った入力から黙って違う結果が出るのを防ぐためです。
- **キー入力を待たない**: C 版は致命的エラーで `Press Hit Return Key` を表示してキー入力を待ちますが、Go 版は待たずに終了します。
- **Ctrl-C で中断できる**: 計算中に Ctrl-C（SIGINT）または SIGTERM を受けると、計算の区切りで止めて開いたファイルを閉じ、次のように表示して終了コード 130 で終わります。2回目の Ctrl-C ではすぐに終了します。
  ```
  eeslism: シグナルを受けて計算を中断しました(中断箇所: (*simRun).dayLoop): interrupt signal received
  ```
- **Go のライブラリとして使える**: 下の [Go ライブラリとして使う](#go-ライブラリとして使う) を参照してください。

ほかの Go 版独自の機能は [doc/6_go_features.md](doc/6_go_features.md) にあります。

## 文書

- [doc/index.md](doc/index.md): 入力データ作成および出力書式解説書（マニュアルの目次）
  - [1. 概要および適用範囲](doc/1_abstract.md)
  - [2. 入力データファイル](doc/2_inputdata.md)
  - [3. 出力データファイル](doc/3_outputdata.md)
  - [4. 基礎データファイル](doc/4_basicdata.md)（`wbmlist.efl`・`reflist.efl`・`dayweek.efl`・`supw.efl`）
  - [5. 気象データファイル](doc/5_weatherdata.md)
  - [6. Go 言語版特有の機能](doc/6_go_features.md)
  - [7. チュートリアル](doc/7_tutorial.md)
  - [8. トラブルシューティング](doc/8_troubleshooting.md)
- [format/README.md](format/README.md): データセットごとの入力書式

`doc/` には、ここに挙げたもののほかに開発中の調査メモも置いてあります。

## Go ライブラリとして使う

パッケージ `github.com/archlabjp/eeslism-go/eeslism` を Go のプログラムから呼び出して計算できます（C 版には無い機能）。

| 関数・型 | 内容 |
|---|---|
| `Entry(InFile, efl_path string) error` | CLI と同じ計算 |
| `EntryWithOptions(InFile, efl_path string, opts EntryOptions) error` | 入力・基礎データを読むファイルシステムや出力先を `EntryOptions` で指定して計算する |
| `EntryContext(ctx, InFile, efl_path string, opts EntryOptions) error` | `ctx` の取り消し・期限で計算を途中で止められる（CLI はこれを呼ぶ） |
| `ParseBuilding(r io.Reader, opts EntryOptions) (*Building, error)` | 入力テキストを読んで `Building`（入力データ全体）にする |
| `NewBuilding() *Building` | 空の `Building` を作る。`Rooms`・`Walls`・`Windows` などに要素を `Add` して組み立てる |
| `Run(ctx, b *Building, opts EntryOptions) error` | `Building` を計算する（`opts.Output` は必須） |
| `(*Building).AddIdealHVAC` / `AddCatalogMaterials` / `Format` / `Clone` | 理想空調を付ける・`wbmlist.efl` から材料を取り込む・入力テキストに書き出す・複製する |
| `ReadES(r io.Reader) (*ESTable, error)` | `.es` を表として読む |

次の例は、チュートリアルの入力を読み込み、室容積を変えて2回計算し、時刻ごとのコールバック `OnStep` で室温を受け取ります。リポジトリの直下で実行する前提です。

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/archlabjp/eeslism-go/eeslism"
)

func main() {
	catalog := os.DirFS("Base") // 気象データ・wbmlist.efl・dayweek.efl など

	// 入力ファイルを読んで Building にする
	f, err := os.Open("doc/samples/simple_room.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	b, err := eeslism.ParseBuilding(f, eeslism.EntryOptions{CatalogFS: catalog})
	if err != nil {
		log.Fatal(err)
	}

	// 室容積を変えて計算する(元の b は変えない)
	for _, vol := range []float64{135, 270} {
		c := b.Clone()
		c.Rooms.ByName("SimpleRoom").Volume = eeslism.Ptr(vol)

		// 時間ステップごとに値を受け取る(名前は .es の欄と同じ)
		onStep := func(s *eeslism.Step) error {
			if !s.Warmup && s.Month == 1 && s.Day == 8 && s.Hour == 12 {
				tr, _ := s.Value("SimpleRoom_Tr")
				fmt.Printf("Vol=%g: 1/8 12時の室温 %.2f℃\n", vol, tr)
			}
			return nil
		}
		err := eeslism.Run(context.Background(), c, eeslism.EntryOptions{
			CatalogFS: catalog,
			Output:    eeslism.NewMemOutput(), // ディスクに書かない(書くなら eeslism.DirOutput("dir"))
			Name:      "simple_room",
			OnStep:    onStep,
		})
		if err != nil {
			log.Fatal(err)
		}
	}
}
```

実行結果:

```
Vol=135: 1/8 12時の室温 11.00℃
Vol=270: 1/8 12時の室温 11.01℃
```

- 入力の誤りや C 版が `exit` していた致命的エラーは error として返り、呼び出し元のプロセスは終了しません（`*ExitError` の `Code` が CLI の終了コード）。`ctx` で止めたときは `*InterruptedError` が返ります。
- 計算の状態は実行ごとに持つので、`Run` や `EntryWithOptions` を複数のゴルーチンから同時に呼べます（出力先は実行ごとに分けてください）。
- ほかの例は `eeslism/*example*_test.go`（`ExampleRun`、`ExampleParseBuilding`、`ExampleBuilding_AddIdealHVAC`、`ExampleEntryWithOptions_memOutput` など）、説明は [doc/6_go_features.md](doc/6_go_features.md) の 6.6 と `go doc ./eeslism <名前>`、設計は [doc/library_api_design.md](doc/library_api_design.md) にあります。

## 開発者向け

### ほかの環境向けのビルド

```bash
# Windows 64bit
GOOS=windows GOARCH=amd64 go build -o eeslism.exe

# WebAssembly
GOOS=js GOARCH=wasm go build -o eeslism.wasm
```

ほかのビルド対象は https://go.dev/doc/install/source#environment を参照してください。

### テスト

```bash
# すべてのテスト
go test ./...

# C 版との比較テスト(年間計算の annual_test を除く)
go test ./eeslism -run 'TestComparisonBytes|TestComparisonBaseline'

# 年間計算も含めた比較
EESLISM_COMPARISON_ALL=1 go test ./eeslism -run TestComparisonBytes

# C と同じ数学ライブラリ(libm)を使うビルドでの比較
go test -tags cmath ./eeslism -run TestComparisonBytes
```

### C 版との比較

`TestComparisonBytes`（`eeslism/comparison_bytes_test.go`）は、今の Go 版で `tests/comparison/testdata/` の全比較ケースを計算し、`.es` を C 版の出力（各ケースの `c_output/`、153 組）とバイト単位で比べます。ケースは `L1_basic/`（単純な室）、`L2_equipment/`（機器単体）、`L3_system/`（システム複合）、`L4_annual/`（年間計算）に分けてあります。

- 通常のビルドで差が出てよいのは、理由付きの許可リストに載せたものだけです（同値ピークの時刻、`-0` の符号、数学ライブラリの違いによる最終桁の 1 違いなど）。
- `-tags cmath` でビルドすると、0 バイトの基準値1件を除いてすべて C 版とバイト一致します。
- 年間計算の基準値2件（各約240MB）は git で追跡していないので、新しい clone では理由を表示して SKIP します。

EESLISM は機能の多いプログラムなので、比較ケースで確かめていない機能もあります。テストの方針・基準値の作り直し方は [CLAUDE.md](CLAUDE.md) の「Testing Strategy」を参照してください。

### ポーティング方針

- C 版の名前と1対1に対応させる。ファイル名は `name.c` → `name.go`、関数名も C 版のまま（Go では小文字で始まる名前はパッケージ外から見えないので、シミュレーションのコードはすべて1つのパッケージ `eeslism/` に置く）。
- C 版との出力の差は「計算上等価」で済ませず、出力を一致させる。
- Go を選んだのは、C 版に多い文字列のメモリ処理の誤りを根本から無くすため、ガベージコレクションのある言語に移すのが適当と考えたからです（Carbon・Zig も検討し、普及度で Go にしました）。

### データ構造

主な構造体と参照関係は [doc/data_structure.md](doc/data_structure.md)（Mermaid 図）にあります。

## 作者

宇田 渉（Wataru Uda）

## ライセンス

GPL-2.0 です。[LICENSE](LICENSE) を参照してください。
