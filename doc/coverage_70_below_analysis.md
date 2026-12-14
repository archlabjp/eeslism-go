# 70%未満カバレッジ関数の分析と対応計画

> **注記(2026-12-14 追記)**: この文書は 2025-12-17 時点の分析の記録である(末尾の更新履歴による。git への追加は
> 2026-07-30 の ba34fac)。
> カバレッジの数値・関数の行番号は当時のもので、いまとは違う。最新の測定は `doc/test_coverage_audit_2026-12.md` の
> 3章(比較ケースだけを実行して 70.2%。2026-12-14)を参照すること。本文は当時のまま残している。
>
> その後変わった点:
> - 「THEX `eh` 未指定時の不整合」は、カタログの `eh` の既定値を C版どおり `-999`(FNAN)にして直した(040f722)。
>   `eh=-1` を書く回避策は要らない。
> - 「テスト間状態汚染」の対策だった `ResetGlobalState()` は、いまは空の関数である。実行ごとの状態は `SIMCONTL` などに
>   移し(再入可能化)、リセットすべきパッケージ変数が無くなった(`eeslism/e79_var_and_consts.go` の `ResetGlobalState`)。
> - 「残存する問題」の3件: `stheat_pcm_test` の `FNPCMState` は移植した(7e90827)。`minimal_collector_test` は
>   比較テストを通る。`simple_cooling_test` は C版・Go版とも exit 9 で止まる入力として、C版基準値の欠陥の区分で
>   許可リストに登録している(`eeslism/comparison_bytes_allow_test.go`)。

## 概要

全テスト実行時のカバレッジ: **83.0%** (当初: 75.6%)
比較テストケース実行時のカバレッジ: **77.8%**
70%未満の関数数: **72個** (当初)

## カテゴリ別分析

### 1. 設備係数計算関数（高優先）

| 関数 | ファイル | カバレッジ | 原因 | 対応 |
|------|----------|-----------|------|------|
| Evaccfv | mcevcooling.go | 3.1% | 気化冷却がOFF状態 | ON状態テスト追加 |
| Thexcfv | mcthex.go | 7.5% | 全熱交換器がOFF状態 | ON状態テスト追加 |
| Hcccfv | mchccoil.go | 15.6% | Air/Water ON/OFF組み合わせ未テスト | 組み合わせテスト追加 |

### 2. スケジュール制御関数（中優先）

| 関数 | ファイル | カバレッジ | 原因 | 対応 |
|------|----------|-----------|------|------|
| rdpnlldsschd | blpanel.go | 33.3% | パネル負荷スケジュール未使用 | スケジュールパターン追加 |
| hcldschd | mchcload.go | 50.0% | 暖冷房負荷スケジュール分岐 | 同上 |
| roomldschd | blroomvptr.go | 50.0% | 室負荷スケジュール分岐 | 同上 |
| Aichschdlr | blrmvent.go | 37.5% | 換気スケジュール分岐 | 同上 |

### 3. 日次/月次集計・Print関数（低優先）

| 関数 | ファイル | カバレッジ | 原因 | 対応 |
|------|----------|-----------|------|------|
| Thexday | mcthex.go | 3.4% | 短期テストのため日積算未実行 | 長期テスト検討 |
| Thexdyint | mcthex.go | 6.7% | 日開始時初期化未呼出 | 同上 |
| Thexmonint | mcthex.go | 6.7% | 月開始時初期化未呼出 | 同上 |
| Thexdyprt | mcthex.go | 13.5% | *dayオプション未使用 | オプション追加検討 |
| Thexmonprt | mcthex.go | 13.5% | *monオプション未使用 | 同上 |
| Evacprint | mcevcooling.go | 18.5% | Print条件未達 | 同上 |
| Thexprint | mcthex.go | 33.3% | Print条件未達 | 同上 |

### 4. デバッグ印刷関数（対応不要）

デバッグ用関数のため、通常テストでのカバレッジは不要。

| 関数 | ファイル | カバレッジ |
|------|----------|-----------|
| xprsolrd | dbgpri1.go | 55.6% |
| xprxas | dbgpri1.go | 50.0% |
| xprroom | dbgpri2.go | 58.3% |
| xprvent | dbgpri2.go | 52.4% |
| dprschtable | dbgprip1.go | 53.0% |
| dprexsf | dbgprip1.go | 54.5% |
| dprwwdata | dbgprip1.go | 52.2% |
| dprroomdata | dbgprip1.go | 50.0% |
| dprballoc | dbgprip1.go | 54.5% |

### 5. 無視する関数

| 関数 | ファイル | カバレッジ | 理由 |
|------|----------|-----------|------|
| Vcfinput | eevcdat.go | 16.1% | VCFILEは使用頻度低 |

### 6. その他の低カバレッジ関数

| 関数 | ファイル | カバレッジ | 原因 |
|------|----------|-----------|------|
| PRA | PRA.go | 30.0% | 特定の影計算パス |
| CalcPowerOutput | blpvsystem.go | 33.3% | PV出力計算の特定条件 |
| FunCoeff | blroom.go | 40.0% | 室係数計算の特定条件 |
| rmpdata | DATAIN.go | 44.3% | RMP入力形式の一部 |
| OP_COORDNT | COORDNT.go | 47.1% | 座標変換の特定パス |
| FNPCMState | blpcm.go | 47.4% | PCM状態判定の特定条件 |
| Appldata | blrmresid.go | 47.6% | 家電データ入力の特定形式 |
| Fotf | bltcomfrt.go | 48.0% | OTF計算の特定条件 |
| roomldptr | blroomvptr.go | 48.9% | 室負荷ポインタの特定条件 |

## 対応計画

### Phase 1: 設備ON状態テスト追加 ✅
- [x] 気化冷却器ON状態テスト（evpcooling_on_test.txt追加）
  - 個別実行時: Evaccfv 99.0%
- [x] 全熱交換器ON状態テスト（thex_sensible_test.txt追加）
  - 顕熱交換型（eh=-1）のテスト
- [x] 冷却コイルAir/Water組み合わせテスト
  - 既存テストで91.1%達成、残りは状態汚染問題で困難

### Phase 2: スケジュールパターン追加（ユニットテスト完了）✅

ユニットテストでは100%のカバレッジを達成。ただし統合テスト（比較テスト）でのカバレッジは部分的。

| 関数 | ユニットテスト | 統合テスト | 備考 |
|------|--------------|-----------|------|
| rdpnlldsschd | 100% | 33.3% | パネルLOAD制御にはOMVAV等の特殊コントローラが必要 |
| hcldschd | 100% | 50.0% | HCLOAD制御の全分岐にはモード切替等が必要 |
| roomldschd | 100% | 50.0% | 湿度制御モード(RH/Tdp/xr)の全パターン未テスト |
| Aichschdlr | 100% | 37.5% | ACHIRデータ入力パスが不明確 |

**統合テストでの追加カバレッジ向上には以下が必要：**
- roomldschd: 露点温度(Tdp)モード、絶対湿度(xr)モードの室負荷制御テストケース
- rdpnlldsschd: LOAD -e <controller> Panel_Tout=<value> 形式の制御テストケース
- Aichschdlr: 室間換気(ACHIR)の入力形式を調査し、テストケース作成が必要
- hcldschd: 湿度負荷制御の全モードをカバーするテストケース

### Phase 3: その他（必要に応じて）
- [ ] PCM状態判定テスト
- [ ] 快適性計算テスト
- [ ] 長期シミュレーションテスト（日次/月次集計）

## 発見したバグ

### THEX `eh`未指定時の不整合

**問題**: `THEX`の`eh`パラメータを指定しない場合、以下の不整合が発生する:
1. `Cat.eh`はGoのデフォルト値`0.0`になる
2. `Thexint`関数は`eh < 0.0`をチェック → falseなので`Type = 'h'`（全熱交換型）に設定
3. `eesyselmalc_s.go`は`eh > 0.0`をチェック → falseなので`Ni`が少ない値に
4. `Thexcfv`は`Type == 'h'`で5つの係数にアクセスしようとするが、配列サイズが不足

**回避策**: 顕熱交換型を使用する場合は`eh=-1`を明示的に指定する

**根本修正案**: `Thexint`の条件を`eh <= 0.0`に変更するか、`eesyselmalc_s.go`の条件を`eh >= 0.0`に変更する

## テスト間状態汚染問題 ✅ 解決済み

### 問題

連続でテストを実行すると、一部のテストがパニックを起こしていた。

**原因**: `runSingleTest()`で`resetPrintStates()`を呼んでいたが、
シミュレーション制御パラメータ（DTM, Cff_kWh等）がリセットされていなかった。

### 解決方法

`coverage_all_test.go`の`runSingleTest()`で`ResetGlobalState()`を呼ぶように変更。
`ResetGlobalState()`は`e79_var_and_consts.go`で定義されており、
シミュレーション制御パラメータと印刷状態変数の両方をリセットする。

### 結果

| 関数 | 修正前 | 修正後 |
|------|--------|--------|
| Evaccfv | 3.1% | 99.0% |
| Thexcfv | 7.5% | 98.1% |
| Hcccfv | 15.6% | 91.1% |
| wcoil | 0.0% | 86.7% |
| 全体 | 75.7% | 77.8% |

### 残存する問題

1. `simple_cooling_test.txt` - マトリックス特異性エラー（テストファイル自体の問題、除外済み）
2. `minimal_collector_test.txt` - 空スライスへのアクセス（dbgpri2.go）
3. `stheat_pcm_test.txt` - FNPCMState未実装（意図的なpanic）

## 更新履歴

- 2025-12-17: 初版作成
- 2025-12-17: THEX eh未指定バグを追記、顕熱交換型テスト追加
- 2025-12-17: Phase1完了（evpcooling_on, thex_sensible追加）、状態汚染問題を追記
- 2025-12-17: 状態汚染問題を解決（ResetGlobalState使用）、カバレッジ77.8%達成
- 2025-12-17: Phase2完了 - スケジュール関数ユニットテスト追加、全体カバレッジ83.0%達成
  - Aichschdlr: 37.5% → 100%（ユニットテストのみ）
  - roomldschd: 50.0% → 100%（ユニットテストのみ）
  - hcldschd: 50.0% → 100%（ユニットテストのみ）
  - rdpnlldsschd: 33.3% → 100%（ユニットテストのみ）
- 2025-12-17: 統合テストでのスケジュール関数カバレッジを調査
  - 比較テスト実行時: rdpnlldsschd 33.3%, Aichschdlr 37.5%, roomldschd 50.0%, hcldschd 50.0%
  - 統合テストでの完全カバレッジには追加設定が必要と判明
  - ACHIRデータの入力経路が不明確（室間換気機能が未使用/未実装の可能性）
