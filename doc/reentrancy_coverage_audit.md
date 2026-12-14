# 網羅監査 第2段階レポート: 再入可能化後の「未実行の疑わしい分岐」C版照合

作成日: 2026-07-15
対象: eeslism-go (Go移植) vs open_eeslism (C原典, `open_eeslism/Source/`)
前提: 第1段階で抽出した「比較テスト84ケースで一度も実行されない疑わしい分岐」を、C版の対応コードと行単位で照合し
**(A)確定バグ/仕様差 / (B)C版と論理一致・テスト欠如で未検証 / (C)対応不要** に判定する。

> **注記(2026-12-14 追記)**: この文書は 2026-07-15 時点の監査記録である。本文は当時のまま残している。
> 6章「今後の推奨」のその後の状況(コミット・コードで確認):
> - **済 — 1. カテゴリA(Q_EPSILON)**: 方針(1)「Go 側を C版に戻す」を採った。`chqlreset`(A1/A2)、`eedayslib` の
>   日・月集計(A3)、`Collene`(A4)の Q_EPSILON を C版どおりの判定に戻した(7df58b3)。いまの Q_EPSILON は
>   C版 `mcvav.c` と同じく `chvavswreset` だけで使う。
> - **済 — 3. `sfq.es` の `rn` の系統的な差**: 原因は Go 側で、壁体面にも `Qrn = -Rab` を代入していた
>   (C版は窓のブランチだけ)。c86f66a で C版に合わせた。
> - **済 — 4. 比較テストの強化**: 近傍ゼロの免除や許容誤差のある旧 `TestComparison_*` は廃止し(db5c852)、
>   今の Go 版の出力を C版基準値とバイト比較する `TestComparisonBytes` にした。差を許すのは区分付きの許可リストに
>   登録したものだけ(`H d` の時間数の差も区分 catHourCount として個別に登録する)。C版基準値はパッチ済みの C版から
>   作り直し、`c_output/*.es` を git で追跡している(a769590)。詳細は `doc/test_coverage_audit_2026-12.md`。
>   VWV・ボイラの分岐を通す比較ケース(`vav_modulating`・`vwv_hcc_modulating`・`boiler_qmin` など)も足した。
>   推奨にある `FNVWVG`・`chqlreset`・`Boiene` の直接のユニットテストを足したかは、この注記では確かめていない。
> - **未解決 — 2. Boiene の Qo の番兵値**: Go 版はいまも `FNAN`(-999.0)と比べている(`eeslism/mcboiler.go` の
>   `Boicfv` と `Boiene` の過負荷分岐。2026-12-14 時点で 231 行・362 行付近)。C版は `-999.9` と比べる。
>
> また、ファイル末尾に紛れ込んでいた編集ツールの残骸(`</content>` `</invoke>` の2行)を 2026-12-14 に削除した。

> **RZONE教訓の適用**: Go版だけを見て「バグ」と即断せず、必ずC版の対応行を読んで判定した。
> その結果、当初「バグ候補」に見えた項目の多く（Wallfdc熱容量0分岐、RMwltdのpanic、hcld/roomld分岐等）は
> C版と論理一致（＝テスト欠如または防御コード）であることが確定した。

---

## 0. 結論サマリ

| 分類 | 項目 | 判定 | 要旨 |
|---|---|---|---|
| — | VAVCountMAX型バグ（常時0グローバル→恒偽分岐） | **絶滅確認** | 監査対象の全分岐に再発なし |
| A1/A2 | `chqlreset` Q_EPSILON（制御ロジック） | **A（非対称乖離）** | C版は`Qs>=0.0`/`Ql>0.`、Go版のみ`Q_EPSILON` |
| A3 | `eedayslib` Q_EPSILON（日次/月次集計） | **A（非対称乖離）** | 同上。ただし影響はHhr/Chr（メタデータ）のみ |
| A4 | `mcsolrcol.Collene` Q_EPSILON | **A（非対称乖離・影響ほぼゼロ）** | Tcb計算のみ、数値差は無視可能 |
| B2/B3 | `Roomload` + `rmloadreset` | **B（論理一致）** | staleリセット値の持ち越しまで忠実移植。バグなし |
| B4/B5 | `Boiene`（逆モード/最小/過負荷） | **B（論理一致）** ＋ **A（付随発見）** | 3分岐一致。ただしQo容量センチネル `-999.0` vs `-999.9` の乖離を新規発見 |
| B7/B8 | `hcldschd` + `roomldschd` | **C（対応不要）** | C版一致・全分岐ユニットテスト済み |
| B11 | `FNVWVG`（VWV二分法） | **B（論理一致）** | C版一致・VAVCountMAX型再発なし・二分法直接テスト欠如 |
| B12 | `Wallfdc`（熱容量0壁） | **C（対応不要）** | 331/397行は「熱容量0分岐」ではなくPCM `Croa<0` 警告print。C版一致 |
| B13 | `RMwltd`（壁体タイプC） | **B（論理一致）** | Go独自`default:panic`は到達不能。`case I→Te`はC版`else`と等価 |
| B16 | `FNPCMState` | **注記のみ** | C版がUB。C基準値自体が信頼できない（MEMORY記録）ため深入りせず |

**真の第2のVAVCountMAX型バグ（制御フローを変える論理乖離）は存在しない。**
Bカテゴリの全分岐はC版と論理等価。発見された乖離は以下2種で、いずれも「恒偽の死分岐」ではなく低数値影響のソースレベル不整合:
1. カテゴリA（Q_EPSILONのGo片側導入）— 制御(A1/A2)・集計(A3)・軽微(A4)
2. Boiene Qo容量センチネル `-999.0`(Go) vs `-999.9`(C)（付随発見）

さらに監査の副産物として、**比較テストのほぼ全ケースに潜む `sfq.es` の `rn`（夜間放射）系統的乖離**（C=0 に対しGo=非0）を発見した（第5章）。これは近傍ゼロ判定(閾値1.0W)で完全にマスクされている。

---

## 1. VAVCountMAX型クラスの絶滅確認

**背景**: 第1段階で、グローバル `VAVCountMAX` が常に0のまま参照され、VWV再熱分岐 `v.Count < VAVCountMAX-1`（= `< -1` = 恒偽）が
一度も真にならない移植バグを発見・修正済み（`ad4d4a2`、再入可能化で `Simc.MaxIterate` 使用に置換）。

本監査で、同種の「グローバル/定数が常にゼロで比較分岐が恒真・恒偽化する」パターンが監査対象分岐に残っていないことを確認した:

- **`VAVene`**（mcvav.go:189,196）: 現在は `v.Count < Simc.MaxIterate-1` を使用。C版 `mcvav.c:212,214` と一致。恒偽化なし。
- **`FNVWVG`**（mcvav.go:355）: 反復上限はリテラル `for i := 0; i < 30; i++`。C版 `mcvav.c:410` `for ( i = 0; i < 30; i++ )` と一致。グローバル・定数参照なし。
- **`Boiene` / `maxcapreset` / `Roomload` / `hcldschd` / `roomldschd` / `Wallfdc` / `RMwltd`**: いずれも恒真・恒偽化する定数比較分岐なし。

→ **VAVCountMAXクラスは監査範囲で絶滅。** 再入可能化（`simRuntimeState`撤去、状態の`SIMCONTL`移設）により、
この種の「グローバル初期化漏れで分岐が死ぬ」構造そのものが解消された。

---

## 2. カテゴリA: Q_EPSILON 乖離

### 2.0 Q_EPSILON導入の経緯と非対称性（最重要事実）

`Q_EPSILON = 1.0e-6`（W）は「浮動小数点誤差で本来0の値が微小正負になるノイズを無視する」ためGo版が導入した定数
（定義: `eeslism/eedayslib.go:10`）。導入元はVAV誤差調査（`doc/L2_VAV_investigation.md`）で、
`chvavswreset` の `Q=-0.00`（負のゼロ）がC版で余分な外側ループを誘発し出力が食い違った問題への対策。

**C版ソースを全走査した結果、C版でQ_EPSILONが定義・使用されているのは `mcvav.c` の1箇所のみ:**

```
open_eeslism/Source/mc/mcvav.c:35   #define Q_EPSILON 1.0e-6
open_eeslism/Source/mc/mcvav.c:318-320   chvavswreset内で使用
```

つまり **`chvavswreset` だけがC版・Go版の両側に対称的にパッチ適用**されており（`mcvav.go:281-283` ↔ `mcvav.c:318-320`）、これは正当。
一方、下記A1〜A4はGo版のみにQ_EPSILONが入り、**C版は素の `>0.0` / `>=0.0` のまま＝非対称乖離**である。

Git履歴上、Go側は `46538dc`（eedayslib, mcsolrcol）と `bc91660`（chqlreset）でQ_EPSILONを導入したが、
C側の対応関数には適用されていない。なお `mcvav.c:34` のコメントは「Go版 eeslism/eedayslib.go と同じ値」と記すが、
**値を参照しただけで C の eedayslib.c 本体は未修正**という取りこぼしが起きている。

### 2.1 A1/A2 — `chqlreset`（制御ロジック: 湿→乾コイル切替）

- Go: `eeslism/escntlsch_s.go:397, 410`
- C : `open_eeslism/Source/esy/escntlsch_s.c:663, 681`

C版（原文ママ、演算子優先順位のため実質 `(wet&&Ql>1e-6) || (wet&&Qs>=0.0)`）:
```c
// escntlsch_s.c:663
if ( wet == 'y' && Ql > 1.e-6 || wet=='y' && Qs>=0.0)
...
// escntlsch_s.c:681
if(chmode == COOLING_SW && (Ql > 0. || Qs >= 0.))
```
Go版:
```go
// escntlsch_s.go:397
if (wet && Ql > Q_EPSILON) || (wet && Qs >= Q_EPSILON) {
// escntlsch_s.go:410
if chmode == COOLING_SW && (Ql > Q_EPSILON || Qs >= Q_EPSILON) {
```

**差分の精査:**
- 第1条件の `Ql` 枝: C `Ql > 1.e-6` ＝ Go `Ql > Q_EPSILON`（1e-6）→ **一致**（C側も既に1e-6を使っていた）。
- 第1条件の `Qs` 枝: C `Qs >= 0.0` vs Go `Qs >= Q_EPSILON` → **乖離**。
- 第2条件（冷房時）: C `Ql > 0.` / `Qs >= 0.` vs Go 両方 `Q_EPSILON` → **乖離**。

**境界挙動の乖離**: `Qs == 0.0` ちょうどのとき、C版は `Qs>=0.0` が真→Wetmode=false（乾コイルへ切替、`return 1`）。
Go版は `Qs>=1e-6` が偽→切替せず`Wetmode`維持。`0 < Qs < 1e-6` でも同様にC切替/Go非切替。
これは**制御分岐（コイルモード切替）を変える**ため、切替がその後の収束ループ回数・状態に波及しうる。カテゴリ中で最も注意すべき乖離。

**テスト上の顕在化**: vwvケースを含め比較テストの日次データはC/Go一致（第4章）であり、この分岐の乖離は現状の84ケースでは観測されていない。ただしソースレベルでは確定乖離。

### 2.2 A3 — `eedayslib`（日次/月次熱量集計）

- Go: `eeslism/eedayslib.go:172,176 / 217,221 / 261,265 / 306,310`（qdaysum/qmonsum/qdaysumNotOpe/qmonsumNotOpe）
- C : `open_eeslism/Source/ee/eedayslib.c:84,90 / 111,117 / 134,140 / 159,165`

```c
// eedayslib.c:84,90 (qdaysum)
if (Q > 0.0) { Qd->h += Q; ... Qd->hhr++; }
else if (Q < 0.0) { Qd->c += Q; ... Qd->chr++; }
```
```go
// eedayslib.go:172,176 (qdaysum)
if Q > Q_EPSILON { Qd.H += Q; ... Qd.Hhr++ }
else if Q < -Q_EPSILON { Qd.C += Q; ... Qd.Chr++ }
```

**乖離**: `0 < Q <= 1e-6` を C版は加熱として計上（`hhr++`, `h+=Q`）するが、Go版は不感帯（どちらにも計上しない）。負側も同様。
- **`Hhr`/`Chr`（加熱/冷却運転時間カウント）**: 微小Qが続くとC=n時間 / Go=0時間 という整数カウントの乖離を生む。これが第1段階で「潜熱加熱時間37 vs 0」と表現された現象の理論的正体。
- **`H`/`C`（積算熱量）**: 差分は各ステップ最大1e-6W→kWh換算で無視可能。

**重要な訂正（第4章参照）**: 第1段階の仮説「vwv line-42の確定原因＝eedayslib Q_EPSILON」は**誤診**である。実測ではvwvの日次/月次ファイルはC/Goでデータ完全一致し、この乖離は顕在化していない。かつ `Hhr`/`Chr` は出力型 `H d`＝メタデータ扱いで比較テストの合否に影響しない（第5章）。

### 2.3 A4 — `mcsolrcol.Collene`

- Go: `eeslism/mcsolrcol.go:171`
- C : `open_eeslism/Source/mc/mcsolrcol.c:192`

```c
// mcsolrcol.c:192
if (Coll->Q > 0.)
    Coll->Tcb = Coll->Te - Coll->Q / ( Coll->Ac * Coll->cat->Ko ) ;
else
    Coll->Tcb = Coll->Te ;
```
```go
// mcsolrcol.go:171
if coll.Q > Q_EPSILON {
    coll.Tcb = coll.Te - coll.Q/(coll.Ac*coll.Cat.Ko)
} else {
    coll.Tcb = coll.Te
}
```

**乖離**: `0 < Q <= 1e-6` のとき C は `Tcb = Te - Q/(Ac·Ko)`、Go は `Tcb = Te`。差は `Q/(Ac·Ko) <= 1e-6/(Ac·Ko)` で**数値的に無視可能**。集熱器背面温度Tcbの表示に限られ、熱収支には影響しない。

### 2.4 カテゴリA 方針判断（制御 vs 集計を分離）

Go版の意図（fp誤差ノイズ除去）は理解できるが、C版へ非対称に導入したことで移植方針「差分が出たら出力を一致させる」（CLAUDE.md）に反する乖離を生んでいる。整合させる選択肢は2つ:

- **方針(1) Go側をC版に戻す**: `eedayslib`/`mcsolrcol`/`chqlreset` のQ_EPSILONを削り、C版どおり `>0.0`/`>=0.0` に戻す。C版とビット互換に近づくが、fp誤差ノイズを再び受け入れる。
- **方針(2) C側に対称パッチ＋基準値再生成**: `chvavswreset` と同じ手法でC版 `eedayslib.c`/`mcsolrcol.c`/`escntlsch_s.c` にもQ_EPSILONを適用し、`regenerate_c_output.sh` で基準値を作り直す。最も一貫。

**優先度**:
- **A1/A2（制御ロジック）**: 高。コイルモード切替という制御分岐を変え、収束ループに波及しうる。方針(1)か(2)で早期に整合を。
- **A3（メタデータ集計）**: 中。合否に影響せず現状顕在化もしないが、`Hhr`/`Chr` はC版と確定乖離する。方針決定と明文化を推奨。
- **A4（軽微）**: 低。数値影響ほぼゼロ。整合するなら方針(2)ついでに。

---

## 3. カテゴリB: 物理モード分岐の照合（真のバグ有無）

### 3.1 B2/B3 — `Roomload` + `rmloadreset` — 判定B（論理一致・バグなし）

- Go: `eeslism/blroomene.go:428-500`（Roomload）、`eeslism/escntlsch_s.go:348-361`（rmloadreset）
- C : `open_eeslism/Source/bl/blroomene.c:416-500`、`open_eeslism/Source/esy/escntlsch_s.c:578-595`

顕熱Qs・潜熱Qlの各項（`RMt*Tr-RMC`、隣室透過`ARN`、パネル`RMP`、給気`Arsp`、室間換気`achr`）の式、
`rmloadreset` 呼び出し、`if (reset||resetl)` の再計算促進まで**行単位で一致**。

`rmloadreset` は両版とも閾値なし:
```c
// escntlsch_s.c:582-583
if ((loadsw == HEATING_LOAD && Qload < 0.0) || (loadsw == COOLING_LOAD && Qload > 0.0))
```
```go
// escntlsch_s.go:350-351
if (loadsw == HEATING_LOAD && Qload < 0.0) || (loadsw == COOLING_LOAD && Qload > 0.0)
```
→ Q_EPSILON非対称なし。C版どおり `<0.0`/`>0.0`。

**特筆**: C版は `reset` をループ外で1度だけ0初期化（`blroomene.c:431`）し、各室反復先頭で再初期化しない。
そのため顕熱ブロックが `LOAD_SW` でない室では `reset` が前反復の値を持ち越す微妙な挙動がある。
Go版も `var reset, resetl int` を**ループ外**（`blroomene.go:429`）で宣言し、この持ち越し挙動まで忠実に再現している。→ バグなし、テスト欠如のみ。

### 3.2 B4/B5 — `Boiene` — 判定B（3分岐一致）＋ 付随発見A（Qoセンチネル乖離）

- Go: `eeslism/mcboiler.go`（Boiene 195-)、C: `open_eeslism/Source/mc/mcboiler.c`（Boiene 195-334）

**逆モード停止・最小出力・過負荷の3分岐はC版と論理完全一致**（演算子・フラグ設定まで）:
```c
// mcboiler.c:221 逆モード
if ((Qcheck < 0.0 && Boi->HCmode == 'H') || (Qcheck > 0.0 && Boi->HCmode == 'C'))
// mcboiler.c:235 最小出力
else if (Qmin > 0.0 && Qcheck < Qmin)
// mcboiler.c:259 過負荷
else if (Boi->cat->unlimcap == 'n')
```
過負荷実処理を担う共有ヘルパー `maxcapreset`（Go `escntlsch_s.go:457-458` ↔ C `escntlsch_s.c:717-718`）も一致。

**付随発見（A・新規）**: 過負荷分岐内のQo容量センチネル判定が乖離。
```c
// mcboiler.c:261 （およびBoicfv mcboiler.c:127）
if (fabs(*Boi->cat->Qo - (-999.9)) < 1.e-3)   // -999.9
```
```go
// mcboiler.go:314 （およびBoicfv mcboiler.go:183）
if math.Abs(*boi.Cat.Qo-(FNAN)) < 1.0e-3 {     // FNAN = -999.0
```
C版はセンチネルを **Ph/Qmin=`-999.0` / Qo容量=`-999.9`** と使い分けているが、Go版は両方を `FNAN=-999.0` に統合してしまい、
Qo容量判定の閾値が0.9ずれている。顕在化するのは `*Qo` が -999.0 または -999.9 の±0.001に入る場合のみで、
通常のボイラ定格容量では**数値影響ほぼゼロ**だが、ソースレベルの確定乖離。
**修正方針**: `mcboiler.go:183,314` の2箇所のみ `-999.9` リテラル（または専用定数）に変更。`FNAN` は他所で-999.0として広く使われるためグローバル変更は不可。

（補足: C版 `maxcapreset` は `Eo->cmp->eqp` を無条件 `(BOI*)` キャストするが、Go版はtype switchでBOI/REFAを安全分岐。BOI経路の挙動は同一で、Go側の安全化改善。）

### 3.3 B7/B8 — `hcldschd` + `roomldschd` — 判定C（対応不要）

- Go: `eeslism/mchcload.go:777-809`（hcldschd）、`eeslism/blroomvptr.go:232-279`（roomldschd）
- C : `open_eeslism/Source/mc/mchcload.c:988-1033`、`open_eeslism/Source/bl/blroomvptr.c:173-237`

`roomldschd` の湿度 `switch(hmopt)` は `'r'`（相対湿度→`FNXtr`）/`'d'`（露点→`FNXp(FNPws())`）/`'x'`（絶対湿度）の
3文字分岐・目標値変換式・閾値の非対称性（`'r'/'x'`は`Xset>0.0`、`'d'`のみ`Xset>TEMPLIMIT`）まで**C版と完全一致**（C `blroomvptr.c:210-233`）。default節なしの網羅性も一致。
`hcldschd` の Loadt/Loadx 分岐も一致。両関数とも `eeslism/blroomvptr_test.go` / `eeslism/mchcload_test.go` に全分岐のユニットテストが既存。
Go版の `len(Eo)>1` 等の境界ガードはC版に無いが正常入力で挙動不変の防御コード。→ 乖離なし・テスト充足。

### 3.4 B11 — `FNVWVG`（VWV流量二分法） — 判定B（論理一致）

- Go: `eeslism/mcvav.go:320-373`（二分法 355-367）、C: `open_eeslism/Source/mc/mcvav.c:371-448`（二分法 410-444）

上限/下限初期化（`Gmax`/`Gmin`）、必要効率 `et=-Q/(Wa*(Tain-Twin))`、境界早期リターン（`et>emax→Gmax`, `et<emin→Gmin`）、
**片側枝の符号方向 `F>0.0→B=Gwd` / `F<0.0→A=Gwd`**、収束閾値 `1.0e-5`、mid再計算 `(A+B)/2.0` まで**C版と1対1一致**。符号反転なし。
反復上限はリテラル`30`でVAVCountMAX型再発なし。Q_EPSILON等の非対称導入なし。
二分法枝を直接検証する単体テストは欠如（間接的に `TestVAVene_ReheatBranch` のみ）→ テスト欠如(B)。機能上のバグはなし。

### 3.5 B12 — `Wallfdc`（「熱容量0壁」分岐） — 判定C（対応不要）

- Go: `eeslism/blwall.go:244-538`、C: `open_eeslism/Source/bl/blwall.c:216-475`

第1段階が「熱容量0壁分岐」と目した Go `blwall.go:331,397` の正体は、**PCMの見かけ比熱 `Croa` が負のときの警告print**であり、
C版と完全一致:
```c
// blwall.c:296-297
if (Croa < 0.) printf("Croa=%lf\n", Croa);
```
```go
// blwall.go:331-333
if Croa < 0.0 { fmt.Printf("Croa=%f\n", Croa) }
```
そもそも「熱容量==0→定常計算へ切替」という分岐は**C版・Go版のどちらにも存在しない**（両版とも `C=0.5*(cap[m]+cap[m+1])` を常用）。
左PCM枝のGo独自 `ToldPCMave` 明示代入＋`m>0`ガード（`blwall.go:298-304`）は、C版が直前反復の右PCM枝（`blwall.c:319-321`）で
設定済みの値を持ち越す挙動と等価で、Go側はより安全な移植。壁体タイプ `'P'/'C'/else` 分岐（`blwall.go:450-487` ↔ `blwall.c:393-447`）も1対1一致。→ バグなし。

### 3.6 B13 — `RMwltd`（壁体タイプC分岐） — 判定B（論理一致）

- Go: `eeslism/blroom.go:595-635`、C: `open_eeslism/Source/bl/blroom.c:583-630`

```c
// blroom.c:598-602
if (Sd->mwtype == 'C')
    Tee = (nxsd->alic*nxsd->room->Tr + nxsd->alir*nxsd->Tmrt + nxsd->RS) / nxsd->ali;
else
    Tee = Sd->Te;
```
```go
// blroom.go:605-612
switch Sd.mwtype {
case RMSRFMwType_C:  Tee = (nxsd.alic*nxsd.room.Tr + nxsd.alir*nxsd.Tmrt + nxsd.RS) / nxsd.ali
case RMSRFMwType_I:  Tee = Sd.Te
default:             panic(Sd.mwtype)
}
```
Go独自の `default: panic` は非対称に見えるが、`mwtype` は初期化 `Rmsrfinit`（C `blrmdata.c:2076` `='I'`）＋共用壁のみ `'C'` 上書き（C `blrmdata.c:983`）で
**常に `{'I','C'}` に限定**され、`case RMSRFMwType_I` がC版 `else` と同一挙動、`default:panic` は不変条件下で**到達不能**（バグ検出用アサーション）。→ 実挙動の乖離なし・テスト欠如。

### 3.7 B16 — `FNPCMState`（注記のみ）

MEMORYの記録どおり、C版 `FNPCMState` は相変化時に未定義動作(UB)を含み、**C基準値自体が信頼できない**。
「C版＝常に正」とは限らない領域であり、本監査ではC照合の信頼性が担保できないため深入りしない。既存の注記を維持。

---

## 4. vwv line-42 の正体（第1段階仮説の訂正）

第1段階は A3(eedayslib Q_EPSILON) を「vwv line-42（潜熱加熱時間37 vs 0）の確定原因」としたが、実測により**誤診**と判明した。

`tests/comparison/testdata/L2_equipment/vav/variants/vwv_test` を全ファイル走査（タイトル行・空白差を無視）した結果、
**実数値が食い違うのは2ファイルのみ**:
- `vwv_test_rm.es`: 差分はヘッダ名 `TestRoom:(null)_G`(C) vs `TestRoom:_G`(Go) のみ（`(null)`表記の違い、**数値差ゼロ**）。
- `vwv_test_sfq.es`: 144行、**`rn`（夜間放射）カラム** が唯一の実数値差。line 42（1/2 15:00）で `0-E_rn` 〜 `4-R_rn` が
  **C=`0.0000e+00` / Go=`3.3377e+00`〜`6.6753e+00`**。

日次/月次ファイル（`_dr`,`_dc`,`_mr`,`_mc`,`_dwd`,`_mwd`,`_mt` …）は**C/Goでデータ完全一致**（タイトル空白のみ差）であり、
eedayslib Q_EPSILONの乖離（Hhr/Chr）は**このケースでは一切顕在化していない**。

→ **vwv line-42 の真の正体は eedayslib Q_EPSILON ではなく、`sfq.es` の `rn`（夜間放射）カラムの系統的乖離**（Go非0 / C=0）。
eedayslib Q_EPSILON は理論上の確定乖離だが、(a) vwvでは発火せず、(b) `Hhr`/`Chr` はメタデータ型で合否に影響しない（第5章）。

---

## 5. 比較テストの構造的弱点

### 5.1 静的基準値
`c_output/` はコミット済みの静的ファイル。Go側は `runSimulationAndCompare` で再実行され得るが、C側は凍結。
C版が素の `>0.0` を使い続ける一方Go版がQ_EPSILONを使う「非対称乖離」は、基準値を再生成しない限り表面化しにくい。

### 5.2 合否ゲートが緩い（近傍ゼロ・メタデータ免除）
`compareFiles`（comparison_test.go:357-371）の失敗判定は、値が下記**すべて**を満たすときのみ `Failures`:
- `absErr >= AbsTol(1e-10)` かつ `relErr >= WarnTol(1%)` かつ **非near-zero**（`|refVal| > NearZeroThreshold=1.0`）かつ **非metadata**。

`runComparisonTest`（L1/L2/L3）はこの `Failures>0` で `t.Errorf`。
`runComparisonTestWithPhysicsThreshold`（L4物理版）は `maxPhysicsRelErr`（物理・非near-zero）と `maxTempAbsErr(0.1℃)` のみをゲート。
どちらも **near-zero と metadata を免除**する。

**帰結（マスキング）:**
1. **近傍ゼロ免除（閾値1.0W）**: C基準が `|refVal| <= 1.0`（**厳密に0.0を含む**）のフィールドは、Go側がどれだけずれても**警告止まりで失敗しない**。
   → 第4章の `rn` 乖離（C=0, Go≈2.7〜6.7W）が全ケースで免除される。
2. **メタデータ免除**: `H d`/`h d`（運転時間・時刻カウント）は**常に失敗しない**。
   → A3(eedayslib)の `Hhr` 乖離（仮説の「37 vs 0」）は仮に発火しても合否に影響しない。
3. **物理は相対誤差のみ**: 大きな値上の小さな絶対差は通過。

### 5.3 全84ケース走査で判明した系統的乖離
テストデータ全体（238ファイルに実数値差）を走査した要点:
- **ほぼ全ケースの `sfq.es`** に `rn`（夜間放射）カラムの系統差（C=0 / Go=非0）。例: `simple_room_full_test_sfq.es` で `0-E_rn` C=`0.0000e+00` / Go=`2.6952e+00`。近傍ゼロ免除で全て警告止まり。
- **L4_annual/standard_house** は巨大な生差分（`annual_test_rm.es` 実数値差 332,914行、`annual_test_sp.es` 911,156行等）。
  物理ゲート(0.01%)を通っているとすれば、差分の大半が near-zero / 温度±0.1℃内 / metadata に落ちて免除されていることを示唆。

これらは「84ケース全PASS」の実態が **緩い合否判定＋近傍ゼロ/メタデータ免除に支えられている**ことを示す。
`rn` 系統差は本監査の A/B スコープ外だが、**最も広範に潜在する隠れ乖離**として別途調査を推奨する（Go版が内部表面へ夜間放射を計上、あるいはC版が未出力、のいずれか）。

---

## 6. 今後の推奨

1. **カテゴリA（Q_EPSILON）の方針決定と明文化**（優先度 A1/A2 > A3 > A4）
   - 制御ロジック A1/A2 は早期に整合（方針(1)Go復帰 または 方針(2)C対称パッチ＋基準値再生成）。
   - A3/A4 は合否非影響だがソース乖離。方針を決めコメント/ドキュメントに残す。
2. **Boiene Qoセンチネル修正**: `mcboiler.go:183,314` を `-999.9`（Qo専用値）に。`FNAN`(-999.0)はPh/Qmin用に温存。
3. **`sfq.es` `rn`（夜間放射）系統乖離の根本調査**: 本監査で新規発見。近傍ゼロ免除で全ケース隠蔽されている最大の潜在乖離。
4. **比較テストの堅牢化**:
   - 近傍ゼロ物理フィールドにも**絶対誤差ゲート**を設ける（C基準=0に対しGo=数Wの差を無言通過させない）。
   - `H d`/`h d` 運転時間カウントは可能な範囲で**厳密一致**を要求（eedayslib乖離を検出可能に）。
   - C基準値を**パッチ済みC版から再生成してピン留め**（静的凍結による乖離見逃しを防止）。
   - **直接ユニットテストの追加**: `FNVWVG` 二分法枝（`et>emax→Gmax`/`et<emin→Gmin`/中間収束）、`chqlreset` 湿→乾切替、`Boiene` 逆モード/過負荷。
5. **B16 `FNPCMState`**: C版UBのためC基準を絶対視しない既存方針を維持。

---

## 付録: 参照した主要C版ファイル:行

| 項目 | C版ファイル:行 |
|---|---|
| chvavswreset Q_EPSILON（対称・正当） | `open_eeslism/Source/mc/mcvav.c:35, 318-320` |
| chqlreset（A1/A2） | `open_eeslism/Source/esy/escntlsch_s.c:663, 681` |
| qdaysum/qmonsum 等（A3） | `open_eeslism/Source/ee/eedayslib.c:84,90,111,117,134,140,159,165` |
| Collene（A4） | `open_eeslism/Source/mc/mcsolrcol.c:192` |
| Roomload / rmloadreset（B2/B3） | `open_eeslism/Source/bl/blroomene.c:416-500` / `esy/escntlsch_s.c:578-595` |
| Boiene / maxcapreset（B4/B5） | `open_eeslism/Source/mc/mcboiler.c:195-334`（Qo:127,261）/ `esy/escntlsch_s.c:717-718` |
| hcldschd / roomldschd（B7/B8） | `open_eeslism/Source/mc/mchcload.c:988-1033` / `bl/blroomvptr.c:173-237` |
| FNVWVG（B11） | `open_eeslism/Source/mc/mcvav.c:371-448` |
| Wallfdc（B12） | `open_eeslism/Source/bl/blwall.c:216-475`（Croa警告:296-297） |
| RMwltd（B13） | `open_eeslism/Source/bl/blroom.c:583-630`（mwtype:598-602） |
