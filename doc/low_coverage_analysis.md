# カバレッジ30%以下関数の分析

> **注記(2026-12-14 追記)**: この文書は 2025-12-16 時点の分析の記録である(原文の「2024-12-16実施」は、
> リポジトリに 2024-12 のコミットが1件も無く、比較テストデータの整備が 2025-12 であることから、年の誤記として
> 2025-12-16 に直した。git への追加は 2026-07-30 の ba34fac)。
> カバレッジの数値・関数の行番号は当時のもので、いまとは違う。最新の測定は `doc/test_coverage_audit_2026-12.md` の
> 3章(比較ケースだけを実行して 70.2%。2026-12-14)を参照すること。本文は当時のまま残している。

## 概要

比較テスト全体カバレッジ: **68.4%** (改善前: 67.8%)

カバレッジ30%以下（0%除く）の関数: **20関数**

## 改善結果サマリ（2025-12-16実施）

既存テストケースの修正により、以下の関数のカバレッジを改善:

| 関数 | 改善前 | 改善後 | 改善量 | 対応内容 |
|------|--------|--------|--------|----------|
| readRoomVol | 23.1% | 76.9% | +53.8% | Vol=5.0*4.0*5.0形式を使用 |
| PCMfunchk | 15.0% | 80.0% | +65.0% | PCMFurn設定を追加 |
| Rmotset | 26.7% | 56.7% | +30.0% | TestRoom_Tot制御を使用 |
| Pumpint | 22.2% | 88.9% | +66.7% | PVポンプ(Type=P)を追加 |
| rmloadreset | 28.6% | 100.0% | +71.4% | `-e`なしのLOAD:Hで室のEldobjを自己参照化 |

修正したテストファイル:
- `L1_basic/simple_room_full/simple_room_full_test.txt`: Vol形式変更
- `L2_equipment/vav/vav_test.txt`: Tot制御、LOAD:H、APPLセクション追加
- `L3_system/pcm_wall/pcm_wall_test.txt`: PCMFurn設定追加
- `L2_equipment/solar_collector/solar_collector_test.txt`: PVポンプ追加
- `L2_equipment/boiler_heating/boiler_test.txt`: 中間期(4月)、内部発熱、`LOAD:H TestRoom_Tr`追加

### rmloadresetの解決方法

`-e`オプションなしで`LOAD:H TestRoom_Tr=...`を使うことで、室のEldobjが自己参照になる:
```
escntllb_s.go:394-395:
if loadcmp == nil {
    loadcmp = Compnt  // loadcmpが室自身になる
}
Eo.Eldobj = eold      // eold = loadcmp.Elouts[0] = 室自身のElouts[0]
```
これにより、Cntrlschで`Eo.Eldobj.Sysld = 'y'`が`Eo.Sysld = 'y'`と等価になり、
rmloadresetの`if Eo.Sysld == 'y'`条件が満たされる。

## 関数一覧

| # | ファイル | 関数名 | カバレッジ | カテゴリ | 理由 |
|---|---------|--------|-----------|---------|------|
| 1 | blhelm.go:58 | Helminit | 9.8% | テスト不足 | HELM計算のテストケースなし |
| 2 | blrmdata.go:1142 | readRoomVol | 23.1% | 条件分岐 | 室容積の`*`区切り入力パスが未テスト |
| 3 | blroomene.go:342 | PCMfunchk | 15.0% | 条件分岐 | PCMの特定状態遷移条件が未テスト |
| 4 | bltcomfrt.go:26 | Rmotset | 26.7% | 条件分岐 | 作用温度(OT)出力のテストケースが少ない |
| 5 | dbgpri1.go:210 | xprxas | 5.9% | デバッグ | デバッグ出力関数（条件付き） |
| 6 | dbgpri2.go:52 | xprroom | 22.2% | デバッグ | デバッグ出力関数（条件付き） |
| 7 | dbgprip1.go:407 | dprexsf | 27.3% | デバッグ | デバッグ出力関数（条件付き） |
| 8 | dbgprip1.go:460 | dprwwdata | 8.7% | デバッグ | デバッグ出力関数（条件付き） |
| 9 | dbgprip1.go:535 | dprroomdata | 6.7% | デバッグ | デバッグ出力関数（条件付き） |
| 10 | dbgprip1.go:617 | dprballoc | 18.2% | デバッグ | デバッグ出力関数（条件付き） |
| 11 | dbgprip1.go:97 | dprschtable | 10.6% | デバッグ | デバッグ出力関数（条件付き） |
| 12 | eevcdat.go:242 | Vcfinput | 16.1% | テスト不足 | VCFILEのテストケースなし |
| 13 | escntlsch_s.go:426 | rmloadreset | 28.6% | 条件分岐 | 負荷反転時のリセット条件が未テスト |
| 14 | mcpump.go:174 | Pumpint | 22.2% | 条件分岐 | ポンプ初期化の特定分岐が未テスト |
| 15 | mcrefas.go:233 | Refacfv | 5.6% | テスト不足 | REFAテストケースなし |
| 16 | mcrefas.go:303 | Refaene | 12.5% | テスト不足 | REFAテストケースなし |
| 17 | mcrefas.go:469 | refaday | 23.1% | テスト不足 | REFAテストケースなし |
| 18 | mcrefas.go:492 | refadyprt | 22.7% | テスト不足 | REFAテストケースなし |
| 19 | mcrefas.go:536 | refamonprt | 22.7% | テスト不足 | REFAテストケースなし |
| 20 | mcreflib.go:39 | _Refcmpdat | 17.1% | テスト不足 | REFAテストケースなし |

## カテゴリ別まとめ

| カテゴリ | 関数数 | 対応方針 |
|---------|--------|----------|
| テスト不足 | 8 | REFA(6), HELM(1), VCFILE(1) - 新規テスト作成 |
| デバッグ関数 | 7 | 許容（対応不要） |
| 条件分岐 | 5 | 既存テストケース修正で対応 |

## 対応優先度

### 1. 新規テストケース作成が必要

| 機能 | 関数数 | 優先度 |
|------|--------|--------|
| REFA（冷凍機） | 6 | 高 |
| HELM（壁体熱損失詳細計算） | 1 | 中 |
| VCFILE（外部変動条件ファイル） | 1 | 低（複雑） |

### 2. 既存テストケース修正で対応可能

| 関数 | 現在 | 対応案 |
|------|------|--------|
| readRoomVol | 23.1% | 室容積を`間口*奥行*高さ`形式で指定 |
| PCMfunchk | 15.0% | PCMの状態遷移が起きる条件を追加 |
| Rmotset | 26.7% | `*ot`オプション付きの室を追加 |
| rmloadreset | 28.6% | 暖房時冷房負荷/冷房時暖房負荷の状況を作成 |
| Pumpint | 22.2% | ポンプの特定初期化条件を追加 |

### 3. 対応不要（デバッグ関数）

- xprxas, xprroom, dprexsf, dprwwdata, dprroomdata, dprballoc, dprschtable
- これらはデバッグフラグが有効な時のみ呼ばれる出力関数

## 詳細調査メモ

### readRoomVol (23.1%)
```go
// 室容積の入力形式
// Vol=100.0      -> 直接指定（テスト済み）
// Vol=5.0*4.0*2.5 -> 間口*奥行*高さ（未テスト）
```

### PCMfunchk (15.0%)
```go
// PCM家具の収束チェック
// PCMの温度が相変化温度を跨ぐときにリセットが必要
// 現在のテストでは相変化が起きていない可能性
```

### Rmotset (26.7%)
```go
// 作用温度(OT)の設定
// ROOMセクションで*otオプションを付けると有効
// 現在のテストでは*otを使っていない
```

### rmloadreset (28.6%)
```go
// 負荷計算モードの再設定
// 暖房時に冷房負荷、または冷房時に暖房負荷が発生した場合
// 自然室温計算にリセットする
```

### Pumpint (22.2%)
```go
// ポンプ初期化
// 特定の分岐（PFタイプなど）が未テスト
```

---

## 詳細調査結果（既存テストケース修正用）

### 1. readRoomVol (23.1%) - blrmdata.go:1142

**コード分析:**
```go
func readRoomVol(value string) (float64, error) {
    ast := strings.Split(value, "*")
    if len(ast) == 1 {
        return readFloat(ast[0])  // ← 現在テスト済み
    } else {
        // Vol=5.0*4.0*2.5 形式 ← 未テスト
        Wi, _ := readFloat(ast[0])  // 間口
        H, _ := readFloat(ast[1])   // 高さ
        D, _ := readFloat(ast[2])   // 奥行
        return Wi * H * D, nil
    }
}
```

**対応方法:**
任意のテストケースのROOMセクションで:
```
ROOM
    TestRoom  Vol=5.0*4.0*2.5  ! 間口5m*高さ4m*奥行2.5m = 50m3
```

**対象テストケース:** simple_room_full など

---

### 2. PCMfunchk (15.0%) - blroomene.go:342

**コード分析:**
```go
func PCMfunchk(Room []*ROOM, Wd *WDAT, LDreset *int) {
    for intI := range Room {
        if Room[intI].PCM != nil {                           // (1) PCM設定あり
            tempTM = Room[intI].TM
            Room[intI].TM = Room[intI].FMT*Room[intI].Tr + Room[intI].FMC
            if mathAbs(tempTM-Room[intI].TM) > 1e-2 &&       // (2) TM変化が0.01以上
               Room[intI].PCM.Iterate {                      // (3) Iterateフラグtrue
                // ← この分岐が未テスト
            }
        }
    }
}
```

**対応方法:**
PCMの相変化が発生する温度条件を作成する必要あり。
L3_system/pcm_wall テストで相変化温度付近の条件を設定。

**対象テストケース:** pcm_wall_test.txt

---

### 3. Rmotset (26.7%) - bltcomfrt.go:26

**コード分析:**
```go
func Rmotset(_Room []*ROOM) {
    for i := range _Room {
        Room := _Room[i]
        if Room.cmp == nil { continue }
        Eo := Room.cmp.Elouts[0]
        if Eo.Control == LOAD_SW {
            rmld := Room.rmld
            if rmld.tropt == 'o' {  // ← *ot オプションが必要
                Fotf(Room)
                // 作用温度から設定温度を計算
            }
        }
    }
}
```

**対応方法:**
ROOMセクションで `*ot` オプションを追加:
```
ROOM
    TestRoom  Vol=100.0
        *s
        *ot        ! 作用温度オプション追加
        alc=4.6
```

**対象テストケース:** simple_room_full, boiler_heating など

---

### 4. rmloadreset (28.6%) - escntlsch_s.go:426

**コード分析:**
```go
func rmloadreset(Qload float64, loadsw ControlSWType, Eo *ELOUT, SWITCH ControlSWType) int {
    if Eo.Sysld == 'y' {
        if (loadsw == HEATING_LOAD && Qload < 0.0) ||  // 暖房設定で冷房負荷
           (loadsw == COOLING_LOAD && Qload > 0.0) {   // 冷房設定で暖房負荷
            Eo.Control = SWITCH
            Eo.Sysld = 'n'
            return 1  // ← この分岐が未テスト
        }
    }
    return 0
}
```

**対応方法:**
中間期（春/秋）の条件で、暖房モード設定なのに外気温が高く冷房負荷が発生する状況を作成。
例: 4月や10月の暖かい日に暖房スケジュールを設定

**対象テストケース:** boiler_heating（計算期間を中間期に変更）

---

### 5. Pumpint (22.2%) - mcpump.go:174

**コード分析:**
```go
func Pumpint(Pump []*PUMP, Exs []*EXSF) {
    for _, p := range Pump {
        if p.Cat.Type == "P" {  // ← 太陽電池ポンプ(PV pump)
            // EXSFとの関連付け ← 未テスト
            for j := 0; j < len(Exs); j++ {
                if p.Cmp.Exsname == Exs[j].Name {
                    p.Sol = Exs[j]
                    break
                }
            }
        }
    }
}
```

**対応方法:**
太陽電池ポンプ（Type="P"）をEQPCATに追加:
```
EQPCAT
    PUMP pvpump Type=P Go=0.01 Wo=50
         a0=0.0 a1=0.001 a2=0.0001 Ic=100 ;
```

**対象テストケース:** solar_collector（太陽熱集熱器と組み合わせ）

---

## 対応優先度（既存テスト修正）

| 優先度 | 関数 | 難易度 | 対象テスト |
|--------|------|--------|-----------|
| 1 | readRoomVol | 低 | simple_room_full |
| 2 | Rmotset | 低 | simple_room_full |
| 3 | rmloadreset | 中 | boiler_heating（期間変更） |
| 4 | PCMfunchk | 中 | pcm_wall |
| 5 | Pumpint | 高 | solar_collector（新機器追加） |
