# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

# サブエージェント使用ルール【必須】

## 絶対に守ること
デバッグ・調査タスクは **必ず** サブエージェント（Taskツール）で実行すること。
自分で直接ファイルを読んだり、エラーを調査したりしてはいけない。

## 禁止事項
- 「自分で確認してみます」→ ❌ 禁止
- 「直接見てみましょう」→ ❌ 禁止
- 「簡単なので自分で」→ ❌ 禁止

## 自己チェック
作業を始める前に必ず確認：
「これはサブエージェントに委譲すべきタスクか？」
→ 調査/デバッグ/試行錯誤が含まれるなら YES

## 違反時の対応
もし自分で調査を始めそうになったら、
即座に中断してサブエージェントに切り替えること。

---

## Project Overview

EESLISM Go は、建物熱環境制御システムの汎用シミュレーションプログラム EESLISM の Go 移植版。
原典 C 版は `open_eeslism/` フォルダにある（https://github.com/satoh-er/open_eeslism）。
C 版との対応関係を維持してポーティングミスの検証を容易にするという設計思想が全体を貫いている。

**重要な制約**: C 版の実行時エラーはキーボード入力待ちになるため、テスト自動化では注意が必要。

## Build and Run Commands

```bash
# Build
go build

# Run with sample file
go run main.go samples/standard-plan-no-hcap-PCM-CM-fsolm.txt

# Run tests (all)
go test ./eeslism/...

# Run a specific test
go test ./eeslism -run TestFunctionName

# Run tests with verbose output
go test -v ./eeslism/...

# Run tests with coverage
go test -cover ./eeslism/...
```

## Architecture

### Entry Point & Main Loop

- `main.go` → `eeslism.EntryContext()` (`eeslism/e79.go`)。`Entry()` / `EntryWithOptions()` も同じ処理の入口で、`EntryContext` は Ctrl-C(SIGINT)・SIGTERM による中断(終了コード 130)に対応する
- `EntryContext()` は入力データ読み込み → モデル初期化 → 時間ステップループ（太陽位置・日射量計算 → 外皮計算 → 室熱収支 → 設備運転シミュレーション → 結果出力）を担う

### Code Organization

全シミュレーションコードは `eeslism/` パッケージに集約（単一パッケージ）。
Go の可視性ルール上は private だが、C 版との関数名対応を保つため小文字関数名を維持している。

ファイル命名プレフィックスが役割を示す:

| プレフィックス | 役割 |
|---|---|
| `bl*` | 建物熱モデル（room, wall, PCM, panel, solarwall） |
| `mc*` | 設備機器（boiler, refas, hccoil, stank, vav, pump, pv, solrcol, thex, hex, desiccant） |
| `e*` | システムパス・制御・スケジュール（`e79.go` がメインループ） |
| 大文字 (`SHADOW`, `COORDNT`, `HOUSEN`…) | 日影・座標・幾何計算 |
| `u_*` | ユーティリティ（psychrometrics, 行列, 太陽位置, 日付） |

### Key Data Structures

- `eeslism/simcon.go`: `SIMCONTL`（シミュレーション制御）、`DAYTM`（日時）
- `eeslism/build.go`: 室 `ROOM` ほか建物の構造体
- `eeslism/MODEL.go`: 窓・障害物・樹木などの構造体（`MADO`, `OBS`, `TREE` 等）
- `eeslism/eqptyp.go`: 機器カタログ `EQCAT`・機器システム `EQSYS`

データ構造の全体像は `doc/data_structure.md`（Mermaid 図）を参照。`eeslism_data_structure.png` は 2023 年時点の C 版構造体の図（古い）。

### Input/Output

- 入力ファイル: `.txt` 形式（フォーマット仕様は `format/README.md`）
- `--efl <dir>` オプション（既定 `Base`。実行時のカレントディレクトリからの相対パス）で、気象データ・材料リスト `wbmlist.efl`・曜日 `dayweek.efl` などの基礎データのディレクトリを指定する（コード上の名前は `efl_path`）
- 出力ファイル: `.es` 形式（CSV ライク、フィールドタイプ文字 H/T/Q/E 等で種別を区別）

## Testing Strategy

### Unit Tests（`eeslism/` 内）

各コンポーネントに対応する `*_test.go` が存在（150ファイル超）。
`eeslism/testdata/` に PCM 等の特殊条件入力ファイルがある。

### Integration Tests（C 版との比較テスト）

**最重要**: `eeslism/comparison_bytes_test.go` の `TestComparisonBytes` が、今の Go 版を全比較ケースで
実行し、`.es` を C 版基準値（`c_output/`）とバイト比較する。

- 差が出てよいファイルは区分付きの許可リストで管理する（同値ピークの時刻、`-0` の符号、0 近傍の時間数、
  最終桁の 1 違い、相殺の残差（C・Go とも |値| < 1e-12）、C 基準値の破損）。通常ビルドの許可は `comparison_bytes_allow_libm_test.go`（libm 由来）にある。
  `-tags cmath` ではすべて C 版とバイト一致する（例外は 0 バイトの基準値 1 件だけ）。
- 許可した差が消えた場合も FAIL になる（リストを古いまま残さない）。
- `TestComparisonBaselineNonTrivial` は、主対象機器の熱量が全時刻 0 の自明な基準値を検知する。
  新しいケースには、`comparisonTargetEquipment` に主対象機器を宣言する必要がある。
- `c_output/` の `.es` は git で追跡している（新しい clone でも比較できる）。例外は年間計算の2件
  （`tests/comparison/testdata/L4_annual/standard_house/c_output/` と `.../standard_house/variants/annual_test/c_output/`、
  各約240MB）で、`.gitignore` で除外し、`comparison_baseline_guard_test.go` の `untrackedBaselines` に登録している。
  この2件は `c_output/` が無ければ理由を表示して SKIP する。

```bash
# 所要時間は `go test -count=1` のコマンド全体の wall 時間(テストバイナリのビルドキャッシュがある状態。
# 2026-12 に Intel Core Ultra 7 258V / WSL2 で実測)
# C 版との比較(既定は年間計算 annual_test を除く。約2秒)
go test ./eeslism -run 'TestComparisonBytes|TestComparisonBaseline'

# 全ケース(約15〜20秒)
EESLISM_COMPARISON_ALL=1 go test ./eeslism -run TestComparisonBytes

# libm を C と同じにして比較(差はすべて消えるはず)
go test -tags cmath ./eeslism -run TestComparisonBytes

# カバレッジ用統合テスト（全比較ケースをテストデータから自動で集めて通過させる）
go test ./eeslism -run TestCoverage_AllComparisonCases

# Go 版の全出力(.es・中間ファイル・標準出力・終了コード)を前回の保存と比べる回帰チェック
./tests/comparison/snapshot.sh check
```

旧 `TestComparison_*`（保存済み `go_output/` との許容誤差比較）は今の Go を実行せず判定も緩かったため、
2026-12 に廃止した。`comparison_test.go` の `compareFiles` は許容差比較の補助として残っているだけで、
C 版との一致の判定に新しく使わないこと。網羅性の監査結果は `doc/test_coverage_audit_2026-12.md`。

テストデータは `tests/comparison/testdata/` に階層構造で格納:
- `L1_basic/`: 単純室モデル（制御・換気・スケジュール等）
- `L2_equipment/`: 機器単体（VAV/VWV/boiler/pump/solar 等 30+ ケース）
- `L3_system/`: システム複合（PCM 壁、ふく射床暖房等）
- `L4_annual/`: 年間計算（標準住宅）

各ケースの `c_output/` が C 版基準値。`go_output/` は過去の Go 版実行結果で、テストの判定には使っていない。
新しいケースを追加するときは、主対象の出力が 0 や定数でなく実際に変動することを確かめてから基準値にする。

**C/Go 版出力を再生成する場合:**

```bash
# C版出力のみ再生成
./tests/comparison/regenerate_c_output.sh

# C版・Go版両方再生成
./tests/comparison/regenerate_c_output.sh --both

# 特定テストのみ
./tests/comparison/regenerate_c_output.sh --both L2_equipment/vav
```

## Porting Guidelines

- ファイル名は C 版に対応（`name.c` → `name.go`）
- 関数名は C 版のまま維持（Go での小文字 = module-private は意図的）
- 全コードを `eeslism` パッケージに集約（分割禁止）
- 差分が出たら「計算上等価」で逃げず、出力を一致させる

## Cross-compilation Targets

```bash
# Windows 64bit
GOOS=windows GOARCH=amd64 go build -o eeslism.exe

# WebAssembly
GOOS=js GOARCH=wasm go build -o eeslism.wasm
```
