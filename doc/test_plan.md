# EESLISM Go版 vs Cオリジナル 比較テスト計画

> **注記(2026-12-14 追記)**: この文書は 2025-12-11〜2025-12-16 時点の比較テストの計画と実施状況の記録である
> (末尾の作成日・最終更新による。git への追加は 2026-07-30 の ba34fac)。現在の比較テストの手順・状態は
> `CLAUDE.md` の「Testing Strategy」節と `doc/test_coverage_audit_2026-12.md` を参照すること。本文は当時のまま残している。
>
> その後変わった主な点:
> - **判定方式**: 5章の「相対誤差と期待精度(±0.1%〜±2.0%)による PASS/WARN/FAIL」は採っていない。
>   いまは `TestComparisonBytes`(`eeslism/comparison_bytes_test.go`)が今の Go 版を実行し、C版基準値
>   `c_output/` の `.es` とバイト比較する。差を許すのは区分付きの許可リストに登録したファイルだけで、
>   `-tags cmath` ではそれらもすべて C版とバイト一致する。保存済み出力との許容誤差比較(旧 `TestComparison_*`)は
>   2026-12 に廃止した(db5c852)。
> - **ケース数と結果**: 比較テストデータは 64 ケース(L1_basic 10、L2_equipment 49、L3_system 4、L4_annual 1)、
>   入力 140(比較できるのは 138)。2026-12-14 の時点で全 138 入力が `TestComparisonBytes` を通る。
>   11.4 の「L4 未検証」、11.6 の「pcm_wall ブロック」は解消している。
> - **ディレクトリ**: 5.2・8章の `tests/comparison/reference/`・`result/`・`tests/comparison/scripts/` は無い。
>   C版の出力は各ケースの `c_output/`、再生成は `tests/comparison/regenerate_c_output.sh`、
>   C版のクラッシュ修正は `tests/comparison/c_version_crash_fixes.patch`。
> - **C版のパス**: 2.1 の `/home/uda/ws/open_eeslism/build/eeslism` ではなく、`$PROJECT_ROOT/open_eeslism/build/eeslism`
>   (リポジトリ内の `open_eeslism/`)を使う。9.1 の「Press Hit Return Key」は、再生成スクリプトが標準入力に空行を流して避けている。
> - **9.2 の bltcomfrt の panic**: 修正済み(`eeslism/bltcomfrt.go` の `Rmotset` で `Room.cmp == nil` のときは飛ばす。
>   423ba00)。設備システムの無い入力も実行できる。
> - **ユニットテスト**: 10章の「93ファイル」は当時の数で、2026-12-14 時点の `eeslism/*_test.go` は 162 ファイル。

## 1. 目的

Go版EESLISMとCオリジナル版の計算結果を比較し、移植の正確性を検証する。

## 2. テスト環境

### 2.1 実行環境

| 項目 | Go版 | Cオリジナル |
|------|------|-------------|
| 実行ファイル | `go run main.go` or `./eeslism-go` | `/home/uda/ws/open_eeslism/build/eeslism` |
| ベースデータ | `./Base/` | `./Base/` (同一) |
| ビルドコマンド | `go build -o eeslism-go` | `cmake -B build -DCMAKE_C_FLAGS="-fcommon" && cd build && make` |

### 2.2 比較対象出力ファイル

| ファイル | 内容 | 比較優先度 |
|---------|------|----------|
| `*_rm.es` | 室温・湿度 | 高 |
| `*_sf.es` | 壁体表面温度 | 高 |
| `*_sfq.es` | 壁体表面熱流 | 高 |
| `*_wk.es` | 気象データ | 中（入力確認） |
| `*_mc.es` | 機器運転状態 | 高 |
| `*_dr.es` | 日射量 | 中 |
| `*_rq.es` | 室内発熱 | 中 |

## 3. テストケース分類

### 3.1 レベル1：基本機能テスト

最小構成で個別機能の動作を確認。

| ID | テストケース | 検証内容 | 期待精度 |
|----|-------------|---------|---------|
| L1-01 | 単室・外壁のみ | 外皮熱負荷計算 | ±0.1% |
| L1-02 | 単室・窓付き | 日射取得計算 | ±0.1% |
| L1-03 | 単室・換気あり | 換気負荷計算 | ±0.1% |
| L1-04 | 単室・内部発熱 | 発熱スケジュール | ±0.1% |
| L1-05 | 2室・隣接壁 | 室間熱移動 | ±0.1% |

### 3.2 レベル2：設備機器テスト

個別の設備機器の計算精度を確認。

| ID | テストケース | 検証内容 | 期待精度 |
|----|-------------|---------|---------|
| L2-01 | ボイラー単体 | 熱出力・効率 | ±0.1% |
| L2-02 | 太陽熱集熱器 | 集熱量計算 | ±0.5% |
| L2-03 | 蓄熱槽 | 蓄放熱・温度成層 | ±0.5% |
| L2-04 | 全熱交換器 | 熱回収量 | ±0.1% |
| L2-05 | VAV | 風量制御 | ±0.1% |
| L2-06 | 太陽光発電 | 発電量計算 | ±0.5% |
| L2-07 | 放射パネル | 放射熱量 | ±0.5% |

### 3.3 レベル3：統合システムテスト

複数の要素が組み合わさったシステム。

| ID | テストケース | 検証内容 | 期待精度 |
|----|-------------|---------|---------|
| L3-01 | 床暖房システム | radiant_floor_heating.txt | ±1.0% |
| L3-02 | 天井冷房システム | radiant_ceiling_cooling.txt | ±1.0% |
| L3-03 | 壁暖房システム | radiant_wall_heating.txt | ±1.0% |
| L3-04 | PCM付き住宅 | standard-plan-no-hcap-PCM-CM-fsolm.txt | ±1.0% |

### 3.4 レベル4：年間シミュレーション

長期計算での累積誤差と安定性を確認。

| ID | テストケース | 検証内容 | 期待精度 |
|----|-------------|---------|---------|
| L4-01 | 標準住宅・年間 | 年間エネルギー消費 | ±2.0% |
| L4-02 | オフィス・年間 | ピーク負荷・年間負荷 | ±2.0% |

## 4. テストデータ準備計画

### 4.1 新規作成が必要なテストデータ

| 優先度 | テストデータ | 用途 |
|--------|------------|------|
| 高 | simple_room.txt | L1-01〜L1-05 基本テスト用 |
| 高 | equipment_boiler.txt | L2-01 ボイラーテスト |
| 高 | equipment_collector.txt | L2-02 集熱器テスト |
| 中 | equipment_stank.txt | L2-03 蓄熱槽テスト |
| 中 | equipment_thex.txt | L2-04 全熱交換器テスト |
| 中 | equipment_vav.txt | L2-05 VAVテスト |
| 中 | equipment_pv.txt | L2-06 太陽光発電テスト |

### 4.2 既存テストデータの活用

| ファイル | 使用テスト |
|---------|----------|
| samples/radiant_floor_heating.txt | L3-01 |
| samples/radiant_ceiling_cooling.txt | L3-02 |
| samples/radiant_wall_heating.txt | L3-03 |
| samples/standard-plan-no-hcap-PCM-CM-fsolm.txt | L3-04, L4-01 |

## 5. 比較手法

### 5.1 数値比較基準

```
相対誤差 = |Go値 - C値| / |C値| × 100%
```

許容誤差の判定基準：
- **PASS**: 相対誤差 < 期待精度
- **WARN**: 期待精度 ≤ 相対誤差 < 期待精度×2
- **FAIL**: 相対誤差 ≥ 期待精度×2

### 5.2 自動比較スクリプト設計

```bash
# 比較スクリプトの処理フロー
1. Cオリジナルで実行 → 結果を reference/ に保存
2. Go版で実行 → 結果を result/ に保存
3. 対応する出力ファイルを列ごとに比較
4. 差分サマリーを生成
```

### 5.3 出力形式

```
=== Test Case: L3-01 (radiant_floor_heating) ===
File: _rm.es
  Column 1 (Time): PASS (exact match)
  Column 2 (Tr): PASS (max diff: 0.0001°C, 0.0005%)
  Column 3 (RH): PASS (max diff: 0.01%, 0.02%)

File: _sf.es
  Column 2 (Ts_wall1): WARN (max diff: 0.05°C, 0.15%)
  ...

Summary: 45/48 PASS, 3 WARN, 0 FAIL
```

## 6. 実行計画

### Phase 1: インフラ整備

1. 比較スクリプト作成（Go or Python）
2. テストデータ格納ディレクトリ構造整備
3. CI/CD統合（GitHub Actions）

### Phase 2: レベル1テスト

1. 基本テストデータ作成
2. テスト実行・結果分析
3. 発見された差異の調査・修正

### Phase 3: レベル2テスト

1. 設備機器テストデータ作成
2. テスト実行・結果分析
3. 差異調査・修正

### Phase 4: レベル3-4テスト

1. 既存データでの統合テスト
2. 年間シミュレーションテスト
3. 最終レポート作成

## 7. 既知の潜在的差異要因

### 7.1 浮動小数点演算

- C言語とGo言語で浮動小数点の丸め方が異なる可能性
- 対策：相対誤差での比較、許容誤差の設定

### 7.2 乱数・初期値

- 乱数使用箇所（モンテカルロ法など）での差異
- 対策：乱数シードの固定、または該当テストの除外

### 7.3 収束判定

- 反復計算の収束条件の微妙な差異
- 対策：収束条件の明示的な一致確認

### 7.4 文字列処理

- 入力パース時の挙動差異
- 対策：パーサーの単体テスト強化

## 8. 成果物

| 成果物 | 説明 |
|--------|------|
| `tests/comparison/` | 比較テスト用ディレクトリ |
| `tests/comparison/testdata/` | テストデータ格納 |
| `tests/comparison/reference/` | Cオリジナルの出力（正解データ） |
| `tests/comparison/scripts/` | 比較スクリプト |
| `doc/test_results.md` | テスト結果レポート |

## 9. 発見された課題

### 9.1 Cオリジナルの実行に関する課題

**問題:** Cオリジナルは対話的なプロンプトを多く含み、バッチ実行が困難

```
xxx <Eeinput> xxx dayweek.efl
Press Hit Return Key .......
```

**対策案:**
1. Cオリジナルのソースコードを修正し、バッチモードオプションを追加
2. expectコマンドを使用した対話的実行の自動化
3. Cオリジナルの出力を事前に生成・保存し、参照データとして使用

### 9.2 Go版の制約

**問題:** 設備システム（SYSCMP/SYSPTH）がない単純なケースで実行時エラーが発生

```
panic: runtime error: invalid memory address or nil pointer dereference
```

**場所:** `bltcomfrt.go:32` の `Room.cmp.Elouts[0]`

**対策案:**
1. Go版のコードを修正し、設備なしケースでも動作するようにする
2. テストデータには必ず最小限の設備システムを含める

### 9.3 テストデータの要件

基本的なテストデータでも以下の要素が必須:
- SYSCMP: システム構成要素（最低1つ）
- SYSPTH: システム経路（最低1つ）
- CONTL: 制御設定（必要に応じて）

## 10. 補足：現状のテスト資産

### 9.1 既存ユニットテスト（93ファイル）

主要なテスト対象：
- 物性計算（u_psy_test.go, waterandair_test.go）
- 機器計算（mc*_test.go）
- 建物計算（bl*_test.go）
- パーサー（各種*_test.go）

### 9.2 既存統合テスト

- `main_test.go`: standard-plan-no-hcap-PCM-CM-fsolm.txt の実行テスト

### 9.3 既存テストデータ

- `eeslism/testdata/`: PCM関連のテストデータ
- `samples/`: 放射パネル、PCM住宅のサンプルデータ

## 11. テスト実施状況

### 11.1 L1-01 Simple Room Envelope Test - 完了

**実施日**: 2025-12-11

**結果**: **優秀** - 主要出力（室温・表面温度）が完全一致

| カテゴリ | 結果 |
|---------|------|
| 室温 (_rm.es) | 100%一致 |
| 表面温度 (_sf.es) | 100%一致 |
| 気象データ (_wd.es) | 100%一致 |
| その他主要出力 | 100%一致 |

**差異が検出された出力**:
- 制御系出力（_dc.es, _mc.es）: フォーマットの違い（計算に影響なし）
- 表面熱流（_sfq.es）: 微小値での出力差（熱収支に影響なし）

### 11.2 L2-01 Boiler Heating Test - 完了

**実施日**: 2025-12-11

**結果**: **優秀** - 主要出力（室温・表面温度）が完全一致

### 11.3 L3-01 Radiant Floor Test - 完了

**実施日**: 2025-12-13

**結果**: **優秀** - 主要出力が完全一致

Go版とC版で同一入力（radiant_floor_simple.txt）を使用した結果：
- Panelcf計算（UX, uo, um, Pc, Wp, FIp, FOp, FPp）: 100%一致
- Panelce計算（CFp, CC, EPC）: 100%一致（最終桁丸め誤差のみ）
- 室温出力（_rm.es）: 100%一致

※以前の差異（0.07-0.10°C）は異なるテストファイルの比較による誤検出

### 11.4 全レベル比較テスト - 一部完了

**実施日**: 2025-12-14
**検証日**: 2025-12-16（実態確認）

**全体結果サマリー**:

| レベル | referenceファイル数 | 比較状況 | 備考 |
|--------|-------------------|----------|------|
| L1_basic | 57 | 比較済み | PASS |
| L2_equipment | 304 | 比較済み | PASS |
| L3_system | 34 | 一部比較済み | radiant_floorのみ |
| L4_annual | **0** | **未検証** | referenceデータ未作成 |
| **合計** | **395** | - | - |

**注意**:
- 当初「1,486ファイル全PASS」と記載していたが、実際のreferenceファイルは395のみ
- L4_annualのreferenceデータは存在せず、比較検証は行われていない
- L3_systemのradiant_ceiling, pcm_wallはreferenceディレクトリに未移動

### 11.5 L3-02 Radiant Ceiling Test - 完了

**実施日**: 2025-12-13

**結果**: **優秀** - 19ファイル全て100%一致

### 11.6 L3-03 PCM Wall Test - ブロック

**理由**: テストデータにSYSCMP/SYSPTHがなく、Go/C両方でクラッシュ

### 11.7 バグ修正

**BUG-004**: blinit.go Nbm値の誤り
- 問題: wbmlist.efl読み込み後、Nbmが実際の材料数+1になっていた
- 原因: C版のk=-1開始の挙動をGo版のk=0開始に合わせていなかった
- 修正: 不要なk++を削除

**BUG-005**: eecmpprt_s.go RPNL出力欠落
- 問題: 放射パネル（RPNL）のヘッダー情報がsc.esファイルに出力されていなかった
- 原因: C版ではpanelprintがヘッダーループ内で呼び出されているが、Go版では外側でのみ呼び出されていた
- 修正: `Hcmpprint`関数内のヘッダーループ（j=0,1）で`panelprint`を呼び出すよう修正
- 影響: 床暖房パネルなどの放射パネル設備がある場合のsc.esヘッダー出力が正しく生成されるようになった

### 11.8 テストデータ要件（追記）

**重要**: Go版でテストを実行するには、以下が必要:

1. 最小限の SYSCMP/SYSPTH/CONTL が必須
2. ローカルディレクトリに efl ファイルをコピーしない（Go版のパーサー問題を回避）
3. `--efl` オプションで Base ディレクトリを指定

**テストデータ例**:
```
EQPCAT
    BOI minboi Qo=100 ;
*

SYSCMP
    MinBoiler -c minboi ;
*

SYSPTH
    MinHeatingPath -sys A -f W
        > (0.01) MinBoiler > ;
*

CONTL
    MinHeatingPath=StopSchedule ;
    %s -s StopSchedule 0-(-)-0 ;
*
*
```

---

*作成日: 2025-12-11*
*最終更新: 2025-12-16 - 実態確認により数値修正（実際のreferenceは395ファイル、L4未検証）*
