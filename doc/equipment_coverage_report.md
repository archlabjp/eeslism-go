# 設備関連コードのカバレッジ分析レポート

> **注記(2026-12-14 追記)**: この文書は日付の記載が無い当時の分析の記録である(git への追加は 2026-07-30 の ba34fac。
> 作成日は確かめられなかった)。
> カバレッジの数値・関数の行番号は当時のもので、いまとは違う。最新の測定は `doc/test_coverage_audit_2026-12.md` の
> 3章(比較ケースだけを実行して 70.2%。2026-12-14)を参照すること。本文は当時のまま残している。

## サマリー

| ファイル | テスト済み関数 | 全関数数 | 平均カバレッジ |
|---------|--------------|---------|--------------|
| mcmecsys | 3/3 | 100.0% | 完全テスト済み |
| mcsolrcol | 7/13 | 43.4% | 中程度 |
| mchcload | 11/25 | 34.5% | 中程度 |
| mchccoil | 4/12 | 29.9% | 低い |
| mcvav | 5/11 | 29.9% | 低い |
| mcrefas | 5/16 | 27.7% | 低い |
| mcpump | 6/16 | 25.8% | 低い |
| mcpv | 3/10 | 23.1% | 低い |
| mcthex | 3/11 | 16.5% | 低い |
| mcboiler | 3/13 | 15.8% | 低い |
| mcstank | 4/14 | 14.2% | 低い |
| mcdesiccant | 3/10 | 12.4% | 低い |
| mcevcooling | 3/12 | 8.1% | 非常に低い |

## 完全テスト済み関数（100%カバレッジ）

| ファイル | 関数名 | 用途 |
|---------|--------|-----|
| mcmecsys.go | Mecsinit | 設備システム初期化 |
| mcmecsys.go | Mecscf | 設備システム係数計算 |
| mcmecsys.go | Mecsene | 設備システムエネルギー計算 |
| mchccoil.go | Hccene | 冷温水コイルエネルギー計算 |
| mchcload.go | Hclelm | HCL要素設定 |
| mchcload.go | FNeffthc | 冷房効率計算 |
| mchcload.go | FNTcndc | 凝縮温度計算 |
| mchcload.go | fctlb, fhtlb | 負荷計算補助関数 |
| mchcload.go | hcldschd | スケジュール処理 |
| mcpump.go | Pumpcfv | ポンプ係数計算 |
| mcpump.go | PumpFanPLC | ポンプ・ファンPLC制御 |
| mcpump.go | NewPFCMP | PFコンポーネント生成 |
| mcpv.go | PVene | PVエネルギー計算 |
| mcsolrcol.go | CalcCollTe | 集熱器温度計算 |
| mcsolrcol.go | scolte | 集熱器相当温度 |
| mcsolrcol.go | collvptr | 集熱器変数ポインタ |
| mcstank.go | Stankene | 蓄熱槽エネルギー計算 |
| mcvav.go | vavswptr | VAVスイッチポインタ |
| mcvav.go | chvavswreset | VAVスイッチリセット |

## 部分テスト済み関数（改善優先度順）

### 高優先度（計算コア機能、50%以上だが100%未満）

| ファイル | 関数名 | カバレッジ | 改善ポイント |
|---------|--------|----------|-------------|
| mcboiler.go | Boidata | 97.1% | エラー処理分岐のテスト追加 |
| mcsolrcol.go | Colldata | 95.8% | 残り分岐のテスト追加 |
| mchccoil.go | Hccdata | 94.4% | 残り分岐のテスト追加 |
| mcsolrcol.go | Collene | 88.9% | 追加テストで100%達成可能 |
| mcaclib.go | wcoil | 86.7% | 追加テストで100%達成可能 |
| mchccoil.go | Hcccfv | 84.4% | 追加テストで100%達成可能 |
| mcpump.go | Pumpdata | 84.6% | 追加テストで100%達成可能 |
| mcthex.go | Thexint | 83.3% | 追加テストで100%達成可能 |
| mcvav.go | VAVcfv | 82.6% | 追加テストで100%達成可能 |
| mchccoil.go | Hccdwint | 80.0% | 追加テストで100%達成可能 |
| mchcload.go | FNTevpc | 80.0% | 追加テストで100%達成可能 |
| mcpv.go | PVcadata | 78.6% | 追加テストで100%達成可能 |
| mchcload.go | rmacdat | 78.6% | 追加テストで100%達成可能 |
| mcsolrcol.go | Collcfv | 75.0% | 追加テストで100%達成可能 |
| mcrefas.go | Refacfv | 72.2% | 追加テストで100%達成可能 |
| mcevcooling.go | Evacene | 69.1% | 追加テストで100%達成可能 |
| mcboiler.go | Boicfv | 67.7% | 追加テストで100%達成可能 |
| mcdesiccant.go | Desiint | 66.7% | 追加テストで100%達成可能 |
| mcrefas.go | Refaene | 62.5% | 追加テストで100%達成可能 |
| mcthex.go | Thexcfv | 60.4% | 追加テストで100%達成可能 |
| mchcload.go | rmacddat | 59.4% | 追加テストで100%達成可能 |
| mcstanklb.go | stoint | 55.6% | 追加テストで100%達成可能 |
| mcpv.go | PVint | 52.8% | 追加テストで100%達成可能 |
| mcstank.go | Stanktss | 50.0% | 追加テストで100%達成可能 |

### 中優先度（計算コア機能、20-50%）

| ファイル | 関数名 | カバレッジ | 改善ポイント |
|---------|--------|----------|-------------|
| mcboiler.go | Boiene | 40.9% | 複数条件のテスト追加 |
| mcrefas.go | refacoeff | 40.0% | 複数条件のテスト追加 |
| mcqmeas.go | Qmeasene | 38.5% | 複数条件のテスト追加 |
| mcthex.go | Thexene | 37.5% | 複数条件のテスト追加 |
| mcdesiccant.go | Desiene | 37.1% | 複数条件のテスト追加 |
| mchcload.go | Hcldcfv | 36.4% | 複数条件のテスト追加 |
| mcrefas.go | Refaint | 35.4% | 複数条件のテスト追加 |
| mcrefas.go | Refaene2 | 33.3% | 複数条件のテスト追加 |
| mcvav.go | VWVint | 30.0% | 複数条件のテスト追加 |
| mcreflib.go | Refpow | 28.6% | 複数条件のテスト追加 |
| mcstank.go | Stankcfv | 26.7% | 複数条件のテスト追加 |
| mcstank.go | Stankint | 22.6% | 複数条件のテスト追加 |
| mcstheat.go | Stheatene | 21.1% | 複数条件のテスト追加 |
| mcdesiccant.go | Desicfv | 20.3% | 複数条件のテスト追加 |

### 低優先度（計算コア機能、20%未満）

| ファイル | 関数名 | カバレッジ | 改善ポイント |
|---------|--------|----------|-------------|
| mcvav.go | VAVene | 16.0% | 基本テスト追加 |
| mcevcooling.go | Evacint | 16.3% | 基本テスト追加 |
| mcpump.go | Pumpene | 16.7% | 基本テスト追加 |
| mchexchgr.go | Hexene | 12.5% | 基本テスト追加 |
| mcpump.go | Pumpint | 11.1% | 基本テスト追加 |
| mcevcooling.go | Evaccfv | 11.3% | 基本テスト追加 |
| mcqmeas.go | Qmeaselm | 10.6% | 基本テスト追加 |
| mccnvrg.go | Cnvrgcfv | 10.0% | 基本テスト追加 |
| mchcload.go | Hcldene | 9.1% | 基本テスト追加 |
| mcpipe.go | Pipeint | 7.7% | 基本テスト追加 |
| mcpipe.go | Pipeene | 6.7% | 基本テスト追加 |
| mcsolrcol.go | Collint | 4.8% | 基本テスト追加 |
| mcpipe.go | Pipecfv | 4.3% | 基本テスト追加 |
| mchexchgr.go | Hexcfv | 3.3% | 基本テスト追加 |
| mcstheat.go | Stheatint | 3.2% | 基本テスト追加 |
| mcstheat.go | Stheatcfv | 2.9% | 基本テスト追加 |

## 未テスト関数（0%カバレッジ）

### データ読み込み関数（高優先度）
- Hexdata, Thexdata, Stankdata, Stheatdata, VAVdata
- Pipedata, Refadata, OMVAVdata, Evacdata, Desiccantdata

### 出力・集計関数（低優先度 - シミュレーション結果検証後に対応）
- *print, *prt系: 時刻別・日・月出力関数
- *dyint, *monint系: 日集計・月集計初期化
- *day系: 日集計関数

### その他ユーティリティ（必要に応じて）
- カウンタ系: *counreset, *countinc
- ポインタ系: *vptr, *ptr

## 改善提案

### 1. 短期目標：高優先度関数の100%達成
50%以上のカバレッジを持つ関数は、追加テストで100%に近づけやすい。
特に以下の関数は少ないテスト追加で大きな効果が期待できる：
- Boidata (97.1% → 100%)
- Colldata (95.8% → 100%)
- Hccdata (94.4% → 100%)
- Collene (88.9% → 100%)

### 2. 中期目標：データ読み込み関数のテスト追加
*data関数は設備パラメータの読み込みを行う重要な関数。
入力ファイルからの正しいパース確認のためのテストを追加：
- 正常系：典型的なパラメータ
- 異常系：不正なパラメータ、欠損値

### 3. 長期目標：出力関数の検証
出力関数（*print, *prt）は計算結果の出力を行う。
シミュレーション全体の動作確認後、出力フォーマットの検証を追加。

## テスト実行コマンド

```bash
# 全テスト実行
go test ./eeslism/... -v

# カバレッジ付きテスト
go test ./eeslism/... -coverprofile=cover.out

# 関数単位カバレッジ表示
go tool cover -func=cover.out | grep "mc"

# HTML形式でカバレッジ表示
go tool cover -html=cover.out -o cover.html
```
