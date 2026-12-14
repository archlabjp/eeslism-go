# EESLISM Go版 開発分析レポート

> **注記(2026-12-14 追記)**: この文書は 2025-12-11 時点の分析の記録である(末尾の最終更新による。git への追加は
> 2026-07-30 の ba34fac)。ファイル数・行番号・テストの状況は当時のもので、2026-12-14 時点では `eeslism/` の Go ファイルは
> テストを除いて 193、`eeslism/*_test.go` は 162。現在のテストの状況は `CLAUDE.md` の「Testing Strategy」節と
> `doc/test_coverage_audit_2026-12.md` を参照すること。本文は当時のまま残している。
> 4章で参照している `analysis_plan.md`(リポジトリ直下)は 9e7281b(2025-12-15)で削除されていて、いまは無い。

本レポートは、コードベースの分析結果、ドキュメントとの差分、および今後の改善項目をまとめたものである。

## 1. プロジェクト概要

| 項目 | 内容 |
|------|------|
| ベース | EESLISM 7.2 (C言語版) |
| Go版 | 1.23.0 |
| 総ファイル数 | 約147個のGoファイル |
| テストファイル | 約90個 |

## 2. コード品質に関する課題

### 2.1 COMPNT構造体の冗長性

**場所:** `eeslism/eepath.go:172-199`

C言語からの移植の名残として、スライスの長さを別フィールドで管理している。

```go
// 現状（冗長）
Nout       int           // 出口の数
Nin        int           // 入口の数
Elouts     []*ELOUT      // 機器出口（Nout個）
Elins      []*ELIN       // 機器入口（Nin個）
```

**問題点:**
- Go言語では`len(Elouts)`で長さを取得可能なため、`Nout`/`Nin`は冗長
- データの整合性維持が困難（スライス長とフィールド値の不一致リスク）

**改善案:**
- `Nout`/`Nin`フィールドを削除し、`len()`を直接使用

### 2.2 非効率なスライス操作

**場所:** `eeslism/eesyselmalc_s.go` の `Elmalloc` 関数

```go
// 現状
Compnt.Elouts = make([]*ELOUT, 0)
// ... ループ内で繰り返しappend ...
Compnt.Elouts = append(Compnt.Elouts, Elout)

// 改善案
capacity := predictCapacity()
Compnt.Elouts = make([]*ELOUT, 0, capacity)
```

### 2.3 複雑な相互参照

`ELOUT`が`ELIN`のスライスを持ち、`ELIN`が上流の`ELOUT`へのポインタを持つ構造は、コードの可読性を下げている。将来的にはIDベースの接続管理への再設計を検討。

## 3. ドキュメントとコードの差分

### 3.1 緊急度：高

| 問題 | 詳細 |
|------|------|
| PCMの記述誤り | `format/README.md`で「Ver7.2時点では未定義」だが実装済み（587行） |
| リンク切れ | `format/TITLE.md`, `format/VCFILE.md`, `format/SHDSCHTB.md` が存在しない |

### 3.2 未文書化の機能

| 機能 | 実装場所 | 状態 |
|------|----------|------|
| WebAssembly対応 | `go build -o eeslism.wasm` | READMEのみ記載 |
| テスト機能 | `eeslism/*_test.go` | 文書なし |
| 気化冷却器詳細 | `EVACCA`, `EVAC` | 詳細説明なし |
| デシカント空調機詳細 | `DESICA`, `DESI` | 詳細説明なし |

### 3.3 実装済み主要機能

| 機能 | 構造体 | 文書状態 |
|------|--------|----------|
| 太陽光発電 (PV) | `PVCA`, `PV`, `PVWALL` | 一部記述あり |
| PCM（潜熱蓄熱材） | `PCM`, `PCMSTATE` | **要修正**（未定義と誤記） |
| デシカント空調機 | `DESICA`, `DESI` | 詳細なし |
| 太陽熱集熱器 | `COLLCA`, `COLL` | 記述あり |
| 蓄熱槽 | `STANKCA`, `STANK` | 記述あり |
| VAVシステム | `VAVCA`, `VAV` | 記述あり |
| 全熱交換器 | `THEXCA`, `THEX` | 記述あり |
| 気化冷却器 | `EVACCA`, `EVAC` | 詳細なし |

## 4. パーサー関数マッピング

`analysis_plan.md`の記載と実際のコードに差異があったため、正確な対応表を示す。

| 仕様書 | 実際のパーサー関数 | ファイル |
|--------|-------------------|----------|
| GDAT.md | `Gdata()` | `eegndata.go:50` |
| WALL.md | `Walldata()` | `blinit.go:58` |
| ROOM.md | `Roomdata()` | `blrmdata.go:33` |
| PCM.md | `PCMdata()` | `blpcm.go:29` |
| SUNBRK | `HISASHI()`, `BARUKO()` | `DATAIN.go` |

**注意:** `GDATA.go`は幾何計算（重心計算）のみ。`DATAIN.go`は日射遮蔽部材専用。

## 5. テスト整備状況

### 5.1 高優先度（テスト強化が必要）

| 対象 | テストファイル | 状況 |
|------|---------------|------|
| 入力セクションディスパッチ | - | テストなし |
| GDAT パース | - | テストなし |
| CONTL パース | - | テストなし |
| SYSCMP/SYSPTH パース | - | テストなし |

### 5.2 中優先度

| 対象 | テストファイル | 状況 |
|------|---------------|------|
| WALL パース | `blwall_test.go` | 存在 |
| ROOM パース | `blroom_test.go` | 存在 |
| PCM パース | `blpcm_test.go` | 存在 |
| 各種機器 | `equipment_*.go` | 存在 |

## 6. 推奨アクション

### 即時対応

1. `format/README.md`のPCM記述を修正（「未定義」→「実装済み」）
2. 欠落している`format/*.md`ファイルを作成または参照を削除

### 短期対応

1. 高優先度テストの追加（GDAT, CONTL, SYSCMP/SYSPTHパーサー）
2. `doc/6_go_features.md`にWebAssembly対応とテスト機能を追記

### 中長期検討

1. `COMPNT`構造体の`Nout`/`Nin`フィールド削除
2. スライス初期化の最適化（容量事前確保）
3. 相互参照構造の再設計

## 7. Format定義と実装の比較分析

format/*.md と Go実装コードの対応関係を詳細に分析した結果を示す。

### 7.1 建物系（WALL/ROOM/PCM）

| 定義ファイル | 構造体 | 実装ファイル | 整合性 |
|-------------|--------|-------------|--------|
| format/WALL.md | `WALL` | `build.go:338-396` | ◎ 良好 |
| format/ROOM.md | `ROOM` | `build.go:785-923` | ◎ 良好 |
| format/PCM.md | `PCM`, `PCMSTATE` | `build.go:275-296` | ◎ 良好 |

**WALL構造体の主要フィールド対応:**
- `Ei`/`Eo` (放射率) → 実装済み
- 集熱器パラメータ (`tra`, `Ksu`, `Ksd`等) → 実装済み
- 太陽電池パラメータ (`KHD`, `KPD`, `KPM`等) → 実装済み
- PCM組み込み → 実装済み（`PCM *PCM`フィールド）

**ROOM構造体の主要フィールド対応:**
- 基本パラメータ (`Vol`, `Hcap`, `Mxcap`) → 実装済み
- スケジュール参照 (`Fsolm`, `Alc`等) → 実装済み
- PCM家具 (`Pcmfurn *RMSB`) → 実装済み
- 出力オプション (`sfpri`, `esfpri`) → 実装済み

### 7.2 設備機器系

| 定義ファイル | カタログ構造体 | システム構造体 | 実装ファイル | 整合性 |
|-------------|--------------|---------------|-------------|--------|
| format/COLL.md | `COLLCA` | `COLL` | `eqptyp.go:484-520` | ◎ 良好 |
| format/STANK.md | `STANKCA` | `STANK` | `eqptyp.go:558-596` | ◎ 良好 |
| format/PV.md | `PVCA` | `PV` | `eqptyp.go:789-826` | ◎ 良好 |
| format/VAV.md | `VAVCA` | `VAV` | `eqptyp.go:224-306` | ◎ 良好 |
| format/THEX.md | `THEXCA` | `THEX` | `eqptyp.go:147-183` | ◎ 良好 |

**VAV構造体の特記事項:**
- OMVAV（集熱屋根用VAV）も実装済み（`OMVAVCA`, `OMVAV`）
- ドキュメントのパラメータ（タイプA/W、最大/最小風量、設定温度差）は全て対応

**THEX構造体の特記事項:**
- 顕熱交換型(t)と全熱交換型(h)の両方をサポート
- 還気側・外気側の温湿度・エンタルピ計算フィールドが充実

### 7.3 制御・スケジュール系

| 定義ファイル | 構造体 | 実装ファイル | 整合性 |
|-------------|--------|-------------|--------|
| format/CONTL.md | `CONTL`, `CTLIF`, `CTLST` | `control.go:40-70` | ◎ 良好 |
| format/SCHNM.md | `SCH` (内包) | `sched.go:82-83` | ◎ 良好 |
| format/SCHTB.md | `SEASN`, `WKDY`, `DSCH`, `DSCW` | `sched.go:76-87` | ◎ 良好 |

**SCHDL構造体の構成:**
```go
type SCHDL struct {
    Seasn []SEASN  // 季節設定 (-ssn)
    Wkdy  []WKDY   // 曜日設定 (-wkd)
    Dsch  []DSCH   // 設定値スケジュール (-v)
    Dscw  []DSCW   // 切替スケジュール (-s)
    Sch   []SCH    // SCHNM年間設定値スケジュール
    Scw   []SCH    // SCHNM年間切替スケジュール
    Val   []float64       // 計算用設定値
    Isw   []ControlSWType // 計算用切替状態
}
```

**CONTL構造体の論理構成:**
- 条件付き制御(`Type='c'`)と無条件制御をサポート
- AND/OR論理演算（`AndCif`, `OrCif`）
- 比較演算子（`>`, `>=`, `<`, `<=`, `==`, `!=`）

### 7.4 外部環境系

| 定義ファイル | 構造体 | 実装ファイル | 整合性 |
|-------------|--------|-------------|--------|
| format/OBS.md | `OBS` | `MODEL.go:58-67` | ◎ 良好 |
| format/TREE.md | `TREE` | `MODEL.go:70-81` | ◎ 良好 |
| format/POLYGON.md | `P_MENN` | `MODEL.go:107-137` | ◎ 良好 |
| format/COORDNT.md | (計算エンジン) | `COORDNT.go` | ◎ 良好 |

**OBS構造体:**
- 形状タイプ (`fname`: rect, cube, r_tri, i_tri)
- 座標・寸法 (`x`, `y`, `z`, `H`, `D`, `W`)
- 方位・傾斜 (`Wa`, `Wb`)
- 反射率（4面分）、表示色

**TREE構造体:**
- 樹木タイプ (`treetype`: treeA, treeB, treeC) ※コメントによればtreeAのみ使用
- 幹部・葉部の詳細寸法 (`W1`-`W4`, `H1`-`H3`)

**P_MENN構造体（POLYGON対応）:**
- 多角形頂点座標 (`P []XYZ`, `polyd int`)
- 形態係数 (`faia`, `faig`, `faiwall`)
- 日射計算結果 (`Ihor`, `Idre`, `Idf`, `Iw`)

### 7.5 整合性の総合評価

| カテゴリ | 定義数 | 実装済み | 整合率 |
|---------|-------|---------|--------|
| 建物系 | 3 | 3 | 100% |
| 設備機器系 | 5 | 5 | 100% |
| 制御・スケジュール系 | 3 | 3 | 100% |
| 外部環境系 | 4 | 4 | 100% |
| **合計** | **15** | **15** | **100%** |

### 7.6 発見された課題

1. **軽微な不整合:**
   - TREE構造体: ドキュメントではtreeA/B/Cの3タイプを記述するが、実装コメントによると`treeA`のみ使用

2. **ドキュメント改善推奨:**
   - COORDNTは計算エンジンの説明であり、入力形式の定義ではない点を明確化すべき
   - SCHNMとSCHTBの関係性（SCHNMがSCHTBを参照）をより明示的に記述

3. **実装の拡張:**
   - OMVAVがformat/VAV.mdで詳細に説明されているが、独立したセクションにしても良い

---

*最終更新: 2025-12-11*
