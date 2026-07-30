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

- `main.go` → `eeslism.Entry()` (`eeslism/e79.go`)
- `Entry()` は入力データ読み込み → モデル初期化 → 時間ステップループ（太陽位置・日射量計算 → 外皮計算 → 室熱収支 → 設備運転シミュレーション → 結果出力）を担う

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
- `eeslism/MODEL.go`: 建物・設備モデルの構造体群（`ROOM`, `MADO`, `OBS`, `TREE` 等）
- `eeslism/eqlst.go` 系: 設備リスト定義

データ構造の全体像は `eeslism_data_structure.png` を参照。

### Input/Output

- 入力ファイル: `.txt` 形式（フォーマット仕様は `format/README.md`）
- 第2引数 `efl_path`（通常 `./Base`）にカタログデータ（材料・設備特性）が格納される
- 出力ファイル: `.es` 形式（CSV ライク、フィールドタイプ文字 H/T/Q/E 等で種別を区別）

## Testing Strategy

### Unit Tests（`eeslism/` 内）

各コンポーネントに対応する `*_test.go` が存在（94ファイル超）。
`eeslism/testdata/` に PCM 等の特殊条件入力ファイルがある。

### Integration Tests（C 版との比較テスト）

**最重要**: `eeslism/comparison_test.go` が C 版出力と Go 版出力を数値比較する。

```bash
# 比較テストのみ実行
go test ./eeslism -run TestCompar

# カバレッジ用統合テスト（全比較ケースを通過させる）
go test ./eeslism -run TestCoverage_AllComparisonCases
```

テストデータは `tests/comparison/testdata/` に階層構造で格納:
- `L1_basic/`: 単純室モデル（制御・換気・スケジュール等）
- `L2_equipment/`: 機器単体（VAV/VWV/boiler/pump/solar 等 30+ ケース）
- `L3_system/`: システム複合（PCM 壁、ふく射床暖房等）
- `L4_annual/`: 年間計算（標準住宅）

各ケースに `c_output/`（C 版基準値）と `go_output/`（Go 版実行結果）が入っており、
数値比較は許容相対誤差 0.1%、温度は絶対誤差 0.1°C を基準とする（`DefaultCompareConfig()`）。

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
