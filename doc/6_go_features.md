# 6. Go言語版特有の機能

## 6.1 ビルドと実行

### 6.1.1 基本的なビルド
```bash
go build
```

実行ファイル `eeslism-go` ができます(モジュール名 `github.com/archlabjp/eeslism-go` の末尾)。実行は `./eeslism-go <入力ファイル> [--efl <ディレクトリ>]` です。`--efl` は気象データ・カタログを読むディレクトリで、既定はカレントディレクトリの `Base` です。

### 6.1.2 クロスプラットフォームビルド

#### Windows 64bit版
```bash
GOOS=windows GOARCH=amd64 go build -o eeslism.exe
```

#### WebAssembly版
```bash
GOOS=js GOARCH=wasm go build -o eeslism.wasm
```

#### その他のプラットフォーム
Go言語がサポートする全てのプラットフォームでビルド可能です。詳細は[Go公式ドキュメント](https://go.dev/doc/install/source#environment)を参照してください。

## 6.2 WebAssembly対応

Go言語版EESLISMは、WebAssembly（WASM）形式でビルドすることで、ブラウザ上で実行することが可能です。

### 6.2.1 WebAssembly版の特徴
- **ブラウザ実行**: インストール不要でブラウザ上で動作
- **セキュリティ**: サンドボックス環境での安全な実行
- **ポータビリティ**: OS依存なしでの実行

### 6.2.2 制限事項
- ファイルI/Oの制限
- パフォーマンスの若干の低下
- ブラウザのメモリ制限

## 6.3 テスト機能

Go言語版では、自動テストによる品質保証が行われています。

### 6.3.1 テストの実行
```bash
# すべてのテスト
go test ./...

# C 版との比較テスト(C 版の出力 c_output/ とバイト比較する)
go test ./eeslism -run 'TestComparisonBytes|TestComparisonBaseline'
```

### 6.3.2 実装されているテストの例
- **C 版との比較テスト** (`eeslism/comparison_bytes_test.go` の `TestComparisonBytes`): `tests/comparison/testdata/` の全比較ケースをいまの Go 版で計算し、`.es` を C 版の出力とバイト単位で比べる。差が出てよいものは理由付きの許可リストで管理し、`-tags cmath`(C と同じ数学ライブラリを使うビルド)では、0 バイトの基準値1件を除いてすべて一致する
- **標準プランテスト** (`eeslism/main_test.go` の `Test_StandardPlan` など): 標準的な建物モデルの計算テスト
- **CLI のテスト** (リポジトリ直下の `main_test.go`): Ctrl-C(SIGINT)で計算を中断したときの動作のテスト
- **日付計算テスト** (`eeslism/u_day_test.go`): 日付・時刻計算の正確性テスト
- **太陽位置計算テスト** (`eeslism/u_sun_new_test.go`): 太陽位置計算の精度テスト
- **並行実行のテスト** (`TestRun_Concurrent`、`TestEntry_ConcurrentRunsProduceIdenticalOutput` など): 複数のゴルーチンから同時に計算しても、結果が単独で計算したときと同じになることのテスト

### 6.3.3 テスト結果の確認
CI の設定はリポジトリに含まれていません。変更したときは手元で上のテストを実行して確認してください。テストの方針の詳細は `CLAUDE.md` の「Testing Strategy」にあります。

## 6.4 依存関係管理

Go言語版では、Go Modulesによる依存関係管理が行われています。

### 6.4.1 使用している外部ライブラリ
- **argparse** (`github.com/akamensky/argparse`): コマンドライン引数の解析
- **golang.org/x/exp**: Go言語の実験的機能
- **go-cmp** (`github.com/google/go-cmp`): テストでの値の比較
- **gotest.tools**: テスト支援ライブラリ

必要な Go のバージョンは 1.27.0 以上です(`go.mod` の `go 1.27.0`。リリースのビルドと CI は `toolchain go1.27.4`)。

### 6.4.2 依存関係の更新
```bash
go mod tidy
go mod download
```

## 6.5 パフォーマンス特性

### 6.5.1 実行速度
- **標準住宅**(`samples/standard-plan-no-hcap-PCM-CM-fsolm.txt`。19室の戸建住宅、1/1〜12/31 の年間計算、30分間隔、助走計算なし): 約6秒。2026-12 に Intel Core Ultra 7 258V(WSL2 上の Linux)で測った値です。
- C 言語版との速度の比較は、測り直していないので載せていません。

### 6.5.2 メモリ使用量
- **ガベージコレクション**: 自動的なメモリ管理
- **メモリリーク**: Go言語の特性により大幅に削減

### 6.5.3 ベンチマーク例
上の環境で、入力ファイルを作業用のディレクトリにコピーして3回測ったうちの1回です(real は 6.3〜6.7 秒)。
```
$ time ./eeslism-go standard-plan-no-hcap-PCM-CM-fsolm.txt --efl /path/to/eeslism-go/Base
real    0m6.588s
user    0m5.814s
sys     0m0.916s
```

## 6.6 ライブラリとしての利用(Go API)

Go 版はコマンドとして使うほか、パッケージ `github.com/archlabjp/eeslism-go/eeslism` を Go のプログラムから呼び出して計算できます(C 版には無い機能)。設計の詳細は [library_api_design.md](./library_api_design.md) を参照してください。各関数の説明は `go doc ./eeslism <名前>` で読めます。

### 6.6.1 入力ファイルを計算する

| 関数 | 内容 |
|---|---|
| `Entry(InFile, efl_path string) error` | CLI と同じ計算。入力ファイル名と、気象データ・カタログのディレクトリを渡す |
| `EntryWithOptions(InFile, efl_path string, opts EntryOptions) error` | 出力先などを `EntryOptions` で指定して計算する |
| `EntryContext(ctx context.Context, InFile, efl_path string, opts EntryOptions) error` | `ctx` の取り消し・期限で計算を途中で止められる。CLI(`main.go`)はこれを呼ぶ |

`EntryOptions` の主な項目:
- `Stdout` / `Stderr`: 標準出力・標準エラー相当の出力先(nil なら捨てる)
- `InputFS` / `Input` / `CatalogFS`: 入力ファイル・カタログ(`Base`)を読むファイルシステム(`os.DirFS` や `fstest.MapFS` など)
- `Output`: 出力先。`NewMemOutput()` を渡すとディスクに書かずにメモリに出力し、`DirOutput` はディレクトリに書く
- `OnStep func(*Step) error`: 時間ステップごとに呼ばれるコールバック。`Step.Value("SimpleRoom_Tr")` のように .es の欄と同じ名前で値を読める。error を返すとそこで計算を止める

### 6.6.2 建物を Go で組み立てて計算する

| 関数・型 | 内容 |
|---|---|
| `Building` | 入力データ全体を表す型。`NewBuilding()` で作り、`Rooms`・`Walls`・`Windows` などに要素を `Add` する |
| `ParseBuilding(r io.Reader, opts EntryOptions) (*Building, error)` | 入力テキストを読んで `Building` にする(CLI と同じパーサ) |
| `Run(ctx context.Context, b *Building, opts EntryOptions) error` | `Building` を計算する。`opts.Output` は必須、`opts.Name` が出力名になる |
| `(*Building).AddIdealHVAC(room RoomID, spec IdealHVAC)` | 室に理想空調(仮想空調機 HCLD・経路・スケジュール・制御)を付ける |
| `(*Building).AddCatalogMaterials(fsys fs.FS, names ...string)` | `wbmlist.efl` から材料を取り込む |
| `(*Building).Format(w io.Writer)` | `Building` を入力テキストに書き出す |
| `ReadES(r io.Reader) (*ESTable, error)` | `.es` ファイルを表として読む。`Series("欄名")` で時系列を取り出す |

次の例は、チュートリアルの `doc/samples/simple_room.txt` を読み込み、理想空調を付けて計算し、計算中の室温と日積算の暖房熱量を表示します(リポジトリのルートで実行する前提)。

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/archlabjp/eeslism-go/eeslism"
)

func main() {
	// Ctrl-C で計算を止められるようにする(止めると *eeslism.InterruptedError が返る)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	catalog := os.DirFS("Base") // 気象データ・wbmlist.efl・dayweek.efl 等

	// テキストの入力を読み込んで Building にする
	f, err := os.Open("doc/samples/simple_room.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	b, err := eeslism.ParseBuilding(f, eeslism.EntryOptions{CatalogFS: catalog})
	if err != nil {
		log.Fatal(err) // *ParseError(C版と同じ文言)など
	}

	// 室 SimpleRoom に、7〜22 時は 20〜26 ℃ を保つ理想空調を付ける
	room, _ := b.Rooms.IDByName("SimpleRoom")
	if _, err := b.AddIdealHVAC(room, eeslism.IdealHVAC{
		Heating: eeslism.Ptr(20.0),
		Cooling: eeslism.Ptr(26.0),
		Hours:   []eeslism.HourRange{{From: 7, To: 22}},
	}); err != nil {
		log.Fatal(err)
	}

	// 計算中の値を時刻ごとに受け取る(名前は .es の欄と同じ)
	onStep := func(s *eeslism.Step) error {
		if !s.Warmup && s.Month == 1 && s.Day == 8 && s.Hour == 12 {
			tr, _ := s.Value("SimpleRoom_Tr")
			fmt.Printf("1/8 12時 室温 %.1f℃\n", tr)
		}
		return nil // error を返すと計算はそこで止まる
	}

	out := eeslism.NewMemOutput() // ディスクに書かずメモリに出力する
	if err := eeslism.Run(ctx, b, eeslism.EntryOptions{
		CatalogFS: catalog, Output: out, Name: "simple_room", OnStep: onStep,
	}); err != nil {
		log.Fatal(err) // ValidationErrors / *ExitError / *InterruptedError など
	}

	// 計算後は .es を表として読める
	dc, _ := out.File("simple_room_dc.es")
	t, err := eeslism.ReadES(bytes.NewReader(dc))
	if err != nil {
		log.Fatal(err)
	}
	qsh, _ := t.Series("SimpleRoomAC_Qsh")
	fmt.Printf("日積算の暖房熱量(1日目): %.1f\n", qsh[0])
}
```

実行結果:
```
1/8 12時 室温 20.0℃
日積算の暖房熱量(1日目): 16.6
```

`AddIdealHVAC` が作る仮想空調機の名前は `<室名>AC`(この例では `SimpleRoomAC`)です。日積算ファイル `_dc.es` の熱量の単位は kWh です。ほかの例はリポジトリの `eeslism/*example*_test.go`(`ExampleRun`、`ExampleParseBuilding`、`ExampleBuilding_AddIdealHVAC` など)にあります。

### 6.6.3 エラーと中断

- C 版が `exit` していた入力エラーなどの致命的エラーは `*ExitError` として返ります(`Code` が C 版と同じ終了コード)。呼び出し元のプロセスは終了しません。
- `ctx` の取り消し・期限切れで止めたときは `*InterruptedError` が返ります(`errors.Is(err, context.Canceled)` などで判定できる)。
- CLI では、計算中に Ctrl-C(SIGINT)または SIGTERM を受けると、計算の区切りで止めて開いたファイルを閉じ、次のように表示して終了コード 130 で終わります。2回目の Ctrl-C は即座に終了します。
  ```
  eeslism: シグナルを受けて計算を中断しました(中断箇所: (*simRun).dayLoop): interrupt signal received
  ```
- 計算の状態は実行ごとに持つので(再入可能)、`Run` や `EntryWithOptions` を複数のゴルーチンから同時に呼べます(出力先は実行ごとに別にする)。

## 6.7 デバッグとトラブルシューティング

### 6.7.1 ログ出力
計算の経過(`=== <データセット名>`、日付など)とエラーメッセージは、C 版と同じく標準出力に出ます(タイムスタンプは付きません)。GDAT の PRINT に `*log` を書くと、入力ファイルの隣にできる `<入力名>.log` にもエラーメッセージが書かれます。`*debug` を書くと計算の経過も出力します。

### 6.7.2 よくある問題と解決方法

#### ビルドエラー
- Go言語のバージョンを確認（1.27.0以上が必要）
- `go mod tidy`で依存関係を整理

#### 実行時エラー
- 入力ファイルのパスを確認
- EFLファイルのディレクトリ指定を確認
- 入力の誤り(不明なデータセット名・キーなど)は、C 版が読み捨てるものでもメッセージを出して止まります(終了コード 0 以外)。メッセージの読み方と終了コードは [8. トラブルシューティング](./8_troubleshooting.md) の 8.3 を参照してください

#### WebAssembly実行時の問題
- ブラウザのメモリ制限を確認
- ファイルアクセス方法の見直し

## 6.8 今後の開発予定

### 6.8.1 計画中の機能
- より詳細なテストカバレッジ
- WebAssembly版の機能拡張
- パフォーマンスの更なる最適化

### 6.8.2 コミュニティ貢献
Go言語版EESLISMはオープンソースプロジェクトです。バグレポート、機能要求、コード貢献を歓迎します。