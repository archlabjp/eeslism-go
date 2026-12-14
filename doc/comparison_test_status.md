# 比較テスト現状と今後の作業メモ

> **注記(2026-12-14 追記)**: この文書は 2025-12-22 時点の比較テストの状況と作業メモの記録である。
> 現在の比較テストの手順・状態は `CLAUDE.md` の「Testing Strategy」節と
> `doc/test_coverage_audit_2026-12.md` を参照すること。本文は当時のまま残している。
>
> その後変わった主な点:
> - **ケース数と結果**: 比較テストデータは 64 ケース(L1_basic 10、L2_equipment 49、L3_system 4、
>   L4_annual 1)、入力 140(比較できるのは 138。`vwv_hcldw_test`(C版が exit 15)と
>   データ表の `pcm_spc_table.txt` は SKIP)、基準値 152 か所。`TestComparisonBytes` は
>   `EESLISM_COMPARISON_ALL=1` で全 138 入力が PASS(2026-12-14 に実行して確認)。
>   本文 1章の「L3 一部 FAIL」「L4 main FAIL」は当時の状態で、いまは pcm_wall も年間計算も通る。
> - **判定方式**: 当時の「保存済みの出力との許容誤差比較」(旧 `TestComparison_*`)は 2026-12 に廃止
>   (db5c852)。いまは `eeslism/comparison_bytes_test.go` の `TestComparisonBytes` が今の Go 版を実行し、
>   C版基準値 `c_output/` の `.es` とバイト比較する。一致しないファイルは区分付きの許可リスト
>   (`comparison_bytes_allow_test.go` と `comparison_bytes_allow_libm_test.go`。2026-12-14 時点で 110 エントリ)
>   に登録したものだけ許す。`-tags cmath` では許可リストの libm 由来の差がすべて消え、C版とバイト一致する。
>   ほかに `TestComparisonBaselineNonTrivial`・`TestComparisonBaselineIntegrity`・`TestCoverage_AllComparisonCases` がある。
> - **c_output の扱い**: `c_output/*.es` は git で追跡している(a769590。年間計算の2件は容量のため除外)。
> - **C版のパス**: `regenerate_c_output.sh` の C版は `$PROJECT_ROOT/open_eeslism/build/eeslism` に固定
>   (環境変数 `C_EESLISM` での上書きは無い)。C版のクラッシュ修正は `tests/comparison/c_version_crash_fixes.patch`
>   にまとめてある。
> - **`--efl` の記述の矛盾**: 本文 2.4 は「C版に `--efl` を実装した」、2.2・3章・7章は「C版は `--efl` 未対応」と
>   食い違っている。いまのパッチ(`c_version_crash_fixes.patch`)に `--efl` の実装は含まれず、
>   `regenerate_c_output.sh` は Base のファイルを入力のディレクトリにコピーして `--efl` なしで C版を実行する。
> - **chqlreset の Q_EPSILON(2.1)**: Go 版に入れた Q_EPSILON の判定は、C版どおりの
>   `Ql > 1.e-6 || Qs >= 0.0` に戻した(7df58b3)。C版側の Q_EPSILON の変更もパッチには含まれていない。
>   いまの Q_EPSILON は C版 mcvav.c と同じく VAV の `chvavswreset` だけで使う。
> - **pcm_wall の差の真因(5章)**: 「C版が気象データの RN を読めていない」という推定は誤りだった。
>   C版は壁体面に `Qrn` を代入しない(窓だけ)のに Go 版が壁体にも代入していたのが原因で、
>   Go 版を C版に合わせた(c86f66a)。
> - 7章のファイル構成の「comparison_test.go」は、いまは `comparison_bytes_test.go` などが担う。

作成日: 2025-12-22(原文は「2024-12-22」。関連コミット bc91660 が 2025-12-22 なので年を直した)
更新日: 2025-12-22 (最終更新: pcm_wall差異調査、regenerate_c_output.shバグ修正)

## 1. 比較テスト概要

### テスト構成
| レベル | 内容 | テスト数 |
|--------|------|----------|
| L1_basic | 基本室熱計算 | 4 |
| L2_equipment | 個別機器テスト | 30 |
| L3_system | システム統合 | 3 |
| L4_annual | 年間シミュレーション | 1 |
| **合計** | | **38** |

### 現在の状態（2025-12-22時点）
| レベル | 状態 | 備考 |
|--------|------|------|
| L1_basic | ✅ 全PASS | 4テスト |
| L2_equipment | ✅ 全PASS | 30テスト |
| L3_system | ❌ 一部FAIL | pcm_wallのmain/phase_changeがFAIL |
| L4_annual | ⚠️ 一部FAIL | mainテストFAIL、サブテストPASS |

### 重要な問題
**regenerate_c_output.shにバグがあり、C版クラッシュを検出できていなかった。**
そのため、以前「PASS」と報告されていたテストの一部は、実際には正しく比較されていなかった可能性がある。

## 2. 修正履歴

### 2.1 VAVテストの湿度差異問題（解決済み）

#### 問題
- VAVテスト（vav_test.txt）で04/25 20:00以降に湿度差異が発生
- C版: 0.0102、Go版: 0.0053
- 最終日の終盤でのみ発生する不可解な現象

#### 根本原因
`chqlreset`関数（仮想空調機の湿り/乾きコイル切り替え判定）で、浮動小数点誤差に敏感な条件判定があった。

```c
// 修正前（問題のあるコード）
if (wet == 'y' && Ql > 1.e-6 || wet=='y' && Qs >= 0.0)
```

`Qs >= 0.0` の条件で、微小な正の値（浮動小数点誤差）にも反応し、湿りコイルから乾きコイルへの不要な切り替えが発生。

#### 修正内容
Q_EPSILON (1.0e-6) を使用して微小値を無視するように変更。

```c
// 修正後
if (wet == 'y' && Ql > Q_EPSILON || wet=='y' && Qs >= Q_EPSILON)
```

#### 修正ファイル
| ファイル | 内容 |
|----------|------|
| `open_eeslism/Source/esy/escntlsch_s.c` | Q_EPSILON定義追加、chqlreset条件修正 |
| `eeslism/escntlsch_s.go` | chqlreset条件修正（Q_EPSILON使用） |

#### コミット
```
bc91660 fix: chqlreset関数の浮動小数点誤差対策を追加
```

### 2.2 C版セグメンテーションフォルト問題（pcm_wall解決、annual_test解決）

#### テストケース状況
| テスト | 状態 | 備考 |
|--------|------|------|
| `L3_system/pcm_wall/pcm_wall_test.txt` | **解決済み** | 出力ファイル生成、Go版と比較可能 |
| `L4_annual/standard_house/annual_test.txt` | **解決済み** | C版正常動作（--efl実装、クラッシュ修正完了） |

#### 発見された問題と修正内容

##### 問題1: fscanf戻り値チェック漏れ（無限ループの原因）
**ファイル**: `eeinput_s.c`, `eepathdat.c`

```c
// 修正前（無限ループの原因）
while (fscanf(f, "%s", ss), *ss != '*')

// 修正後
while (fscanf(f, "%s", ss) == 1 && *ss != '*')
```

**原因**: コンマ演算子がfscanfの戻り値を無視し、EOF時に無限ループ発生。

##### 問題2: NULLポインタ参照
**ファイル**: `eepathdat.c`, `eenvptr.c`, `u_ees3lb.c`

```c
// eepathdat.c - pelmci/pelmco後のNULLチェック追加
if (Pelm->in != NULL) {
    Pelm->in->lpath = Plist;
}

// eenvptr.c - NULL文字列チェック追加
if (s == NULL) {
    printf("xxxx  envptr: NULL string\n");
    return val;
}

// u_ees3lb.c - isstrdigit関数にNULLチェック追加
if (s == NULL)
    return 0;
```

##### 問題3: メモリ解放漏れ
**ファイル**: `memoryfree.c`

```c
// Wall構造体のメモリ解放追加
free(w->L);
free(w->PCMLyr);
free(w->PCMrateLyr);
```

##### 問題4: バッファオーバーフロー
**ファイル**: `eeinput_s.c`

```c
// 修正前
strcat(strcat(Err, "  "), s);

// 修正後（バッファサイズチェック追加）
size_t current_len = strlen(Err);
size_t s_len = strlen(s);
if (current_len + s_len + 3 < SCHAR) {
    strcat(strcat(Err, "  "), s);
}
```

##### 問題5: Stack-use-after-return
**ファイル**: `escntllb_s.c`

```c
// 修正前
char ss[SCHAR];  // ローカル変数

// 修正後
static char ss[SCHAR];  // static変数（関数戻り後もポインタ有効）
```

##### 問題6: PCMパースロジックのメモリリークと不正な文字列処理
**ファイル**: `blwall.c` (Walli関数)

```c
// 修正前: PCMcodeとsがfreeされていない、')'が残る
PCMcode = stralloc(st + 1);
st = strchr(PCMcode, '_');
*st = '\0';
s = stralloc(PCMcode);

// 修正後: ')'を除去、NULLチェック追加、メモリ解放
PCMcode = stralloc(st + 1);
{
    char *end = strchr(PCMcode, ')');
    if (end != NULL) *end = '\0';
}
st = strchr(PCMcode, '_');
if (st != NULL) {
    *st = '\0';
    s = stralloc(PCMcode);
    *PCMrate = atof(st + 1);
} else {
    s = stralloc(PCMcode);
    *PCMrate = 1.0;
}
// ... 処理 ...
free(PCMcode);
free(s);
```

##### 問題7: Nroom=0時のNULLポインタ参照
**ファイル**: `blrmdata.c`

```c
// 修正前: Nroom=0でscallocがNULLを返し、strcpyでクラッシュ
Rmvls->Emrk = scalloc(Rmvls->Nroom, "<Roomdata> Emrk alloc");
strcpy(Rmvls->Emrk, "");

// 修正後: Nroom>0の場合のみ割り当て
if (Rmvls->Nroom > 0) {
    Rmvls->Emrk = scalloc(Rmvls->Nroom, "<Roomdata> Emrk alloc");
    if (Rmvls->Emrk != NULL)
        strcpy(Rmvls->Emrk, "");
} else {
    Rmvls->Emrk = NULL;
}
```

##### 問題8: envptr関数のNULLポインタ受け取り
**ファイル**: `eenvptr.c`

```c
// 修正後: NULL文字列チェック追加
if (s == NULL) {
    printf("xxxx  (null)\n");
    return NULL;
}
```

**原因**: `Flin->namet`がNULLのまま`envptr()`に渡され、`isstrdigit(NULL)`でクラッシュ。

#### C版修正ファイル一覧

| ファイル | 修正内容 |
|----------|----------|
| `Source/ee/eepathdat.c` | fscanf戻り値チェック、NULLチェック、無限ループ防止 |
| `Source/ee/eeinput_s.c` | fscanf戻り値チェック、バッファオーバーフロー防止 |
| `Source/ee/eenvptr.c` | NULLポインタチェック追加（問題8） |
| `Source/ee/eepathlib_s.c` | 関連修正 |
| `Source/esy/escntllb_s.c` | static変数化（Stack-use-after-return修正） |
| `Source/lib/u_ees3lb.c` | isstrdigitにNULLチェック追加 |
| `Source/memoryfree.c` | Wall構造体のメモリ解放追加 |
| `Source/bl/blwall.c` | PCMパースロジック修正、メモリリーク修正（問題6） |
| `Source/bl/blrmdata.c` | Nroom=0時のNULLチェック追加（問題7） |

#### テスト結果

| テスト | 修正前 | 修正後 |
|--------|--------|--------|
| pcm_wall_test | セグフォルト/無限ループ | **正常動作（出力ファイル生成）** |
| annual_test | セグフォルト | `<Eeinput>`エラー（WALL定義パース失敗） |

**pcm_wall_test結果詳細**:
- C版: 20個の.esファイル生成（合計197KB）
- Go版: 19個の.esファイル生成
- 出力比較可能（タイトル行の書式差異あり）

**annual_test調査結果**:

| 項目 | Go版 | C版 |
|------|------|-----|
| Exit code | 0（正常） | 失敗（--efl未対応） |
| 出力ファイル | 22個生成 | 0個 |
| 材料データ読み込み | ✅ 正常（19壁体） | - |
| `--efl`オプション | ✅ 対応 | ❌ 未実装 |

**`<Eeinput>`エラーの真の原因**:
- 材料データ（WALL）は正常に読み込み成功
- エラーはスケジュール名（LDLght, LDAppl等）の未定義が原因
- annual_test.txtで参照されているスケジュールがBase/に存在しない
- シミュレーション自体は正常に完了

**C版の問題**:
- `--efl`オプションが未実装のため、Baseファイルへのパス指定ができない
- カレントディレクトリにBaseファイルをコピーしても動作しない（バッファオーバーフロー問題）
- 比較テストとして成立させるにはC版の修正が必要

### 2.3 材料データ未発見時の停止処理追加

#### 問題
`Walli()`関数（blwall.go/blwall.c）で、材料コードがwbmlist.eflに存在しない場合、エラーメッセージを出力するだけで処理を継続していた。無効なポインタへのアクセスが発生し、クラッシュまたは不正な計算結果の原因となる。

#### 修正内容
Go版で材料が見つからない場合に`os.Exit(EXIT_WBMLST)`で処理を停止するよう修正。

```go
// 修正前
if k == Nbm {
    E := fmt.Sprintf("%s", Welm.Code)
    Eprint("<Walli>", E)
}
// ← 無効なBMポインタでアクセス継続（危険）

// 修正後
if k == Nbm {
    E := fmt.Sprintf("Material not found: %s", Welm.Code)
    Eprint("<Walli>", E)
    os.Exit(EXIT_WBMLST)
}
```

#### 修正ファイル
| ファイル | 内容 |
|----------|------|
| `eeslism/blwall.go` | 材料未発見時にos.Exit追加 |

#### コミット
```
301bc34 fix: 材料データが見つからない場合に処理を停止するよう修正
```

### 2.4 C版annual_testクラッシュ問題（解決済み）

#### 問題の概要
C版annual_testが年間シミュレーション完了後の終了処理でクラッシュ（`munmap_chunk(): invalid pointer`）していた。

#### 発見された問題と修正内容

##### 問題1: eespre.c コメント処理バグ（WALLキーワード消失の原因）
**ファイル**: `eespre.c`

```c
// 修正前（問題のあるコード）
while (fscanf(fi," %s ", s) >= 0)  // 末尾スペースが改行を消費

// 修正後
while (fscanf(fi," %s", s) >= 0)   // 末尾スペース削除
```

**原因**: `fscanf`の末尾スペースが改行を消費し、空コメント行（`!`のみ）の後に次の行（`WALL`キーワード等）がスキップされていた。

**影響箇所**: `eesprera`関数（Line 52）および`eespre`関数（Line 111）の両方を修正。

##### 問題2: DAINYUU.c 構造体ディープコピーバグ（ヒープ破損の原因）
**ファイル**: `DAINYUU.c` (DAINYUU_MP関数)

```c
// 修正前（問題のあるコード）
mp[k].P = (XYZ *)malloc(sizeof(XYZ)*op[i].polyd);  // メモリ確保
mp[k] = op[i];  // 構造体コピーで上記ポインタを上書き！
mp[k].wd = 0;

// 修正後
int polyd_save = op[i].polyd;  // polydを保存
mp[k] = op[i];  // 構造体を先にコピー
mp[k].wd = 0;
mp[k].P = (XYZ *)malloc(sizeof(XYZ)*polyd_save);  // Pを新たに確保
for (l = 0; l < polyd_save; l++){
    mp[k].P[l] = op[i].P[l];  // ディープコピー
}
```

**原因**: `mp[k].P = malloc()`の後に`mp[k] = op[i]`で構造体全体をコピーしていたため：
1. 確保したメモリへのポインタが失われる（メモリリーク）
2. `mp[k].P`と`op[i].P`が同じアドレスを指す（ポインタ共有）
3. `op[i].P`がfreeされると`mp[k].P`はダングリングポインタになる
4. 終了時のメモリ解放でヒープ破損が発生

##### 問題3: C版--eflオプション未実装
**修正ファイル**:
- `e79.c` - グローバル変数`efl_path`追加、引数パース追加
- `eeinput_s.c` - `Eeinput`関数にefl_path引数追加、dayweek.efl/wbmlist.eflパス修正
- `eefiles.c` - 気象データ/supw.eflパス修正
- `mceqcadat.c` - reflist.efl/pumpfanlst.eflパス修正
- `INPUT.h` - 関数シグネチャ更新

**使用方法**:
```bash
./eeslism annual_test.txt --efl /path/to/Base
```

##### 問題4: 入力ファイルのキーワードtypo
**ファイル**: `annual_test.txt`

```
# 修正前
AAPL

# 修正後
APPL
```

**原因**: C版は`APPL`キーワードを期待するが、入力ファイルでは`AAPL`（Aが2つ）が使用されていた。

#### 修正ファイル一覧

| ファイル | 修正内容 |
|----------|----------|
| `Source/ee/eespre.c` | fscanfフォーマット修正（eesprera/eespre両関数） |
| `Source/func/DAINYUU.c` | 構造体ディープコピー修正 |
| `Source/e79.c` | --eflオプション実装 |
| `Source/ee/eeinput_s.c` | efl_path引数追加、EFLファイルパス修正 |
| `Source/ee/eefiles.c` | 気象データ/supw.eflパス修正 |
| `Source/mc/mceqcadat.c` | reflist.efl/pumpfanlst.eflパス修正 |
| `includes/ee/INPUT.h` | Eeinput関数シグネチャ更新 |
| `testdata/.../annual_test.txt` | AAPL→APPL修正 |

#### テスト結果

| 項目 | 修正前 | 修正後 |
|------|--------|--------|
| シミュレーション | 12/31まで完了 | 12/31まで完了 |
| 終了処理 | クラッシュ | **正常終了** |
| 出力ファイル | 22個（一部不完全） | **22個（正常）** |

## 3. regenerate_c_output.sh について

### パス設定の修正
スクリプトが参照するC版のパスを修正：

```bash
# 修正前
C_EESLISM="${C_EESLISM:-/home/uda/ws/open_eeslism/build/eeslism}"

# 修正後
C_EESLISM="${C_EESLISM:-$PROJECT_ROOT/open_eeslism/build/eeslism}"
```

これにより、プロジェクト内のC版ビルド（`eeslism-go/open_eeslism/build/eeslism`）が使用される。

### 使用方法
```bash
# 全テストのc_output再生成
./regenerate_c_output.sh

# C版 + Go版両方を再生成
./regenerate_c_output.sh --both

# 特定テストのみ
./regenerate_c_output.sh --both L2_equipment/vav

# バリアント含む全て
./regenerate_c_output.sh --both --all-variants
```

### 注意事項
- pcm_wallは修正後C版で動作可能
- annual_test:
  - Go版: 正常動作（`--efl`オプションでBaseパス指定）
  - C版: `--efl`未実装のため実行困難

## 4. regenerate_c_output.shのバグ修正（2025-12-22）

### 発見されたバグ

#### バグ1: exit_codeが常に0になる
```bash
# 修正前（問題）
echo "" | timeout 120 "$C_EESLISM" ... > /dev/null 2>&1 || true
local exit_code=$?  # ← 常に0になる
```
`|| true`があるため、`$?`は常に0。セグフォルトを検出できなかった。

#### バグ2: エラーを検出しても処理を続行
```bash
if [ $exit_code -eq 139 ]; then
    echo "  WARNING: C version crashed"
    # ← returnやexitがない、c_outputへの移動が続行される
fi
```

### 修正内容
1. `|| true`を削除してexit_codeを正しく取得
2. クラッシュ検出を強化（SIGSEGV, SIGABRT, SIGFPE対応）
3. 出力ファイル数0の場合もエラー判定
4. エラー時はc_output更新をスキップ（既存の正しいc_outputを保護）

## 5. pcm_wall差異問題（2025-12-22 調査中）

### 問題の概要
C版とGo版のpcm_wall出力に大きな差異が発生。

### FAILしているファイル
| ファイル | 最大誤差 | 深刻度 |
|----------|----------|--------|
| pcm_wall_test_sfq.es | 170526% | 重大 |
| pcm_wall_test_dsf.es | 15997% | 重大 |
| pcm_wall_test_re.es | 4.76% | 中程度 |
| pcm_wall_test_rm.es | 4.76% | 中程度 |
| pcm_wall_test_sf.es | 1.85% | 軽微 |

### 差異の特徴

#### 1. 壁面正味熱流（X-E_rn）の実装差異
- **C版**: 常に`0.0000e+00`
- **Go版**: 非ゼロ値（例: `-8.4305e-03`, `5.6326e-02`）
- 外壁4面（0-E, 1-E, 2-E, 3-E）と屋根（5-R）で発生

#### 2. 熱流量の差異パターン
- 初期時刻（7/25 1.00）から40-50%の差異
- 例: 0-E_Qc: C版 4.04 → Go版 5.99（48.14%差）
- 時刻経過で符号が逆転するケースあり

#### 3. 温度の差異
- 比較的小さい（0.1-0.3度程度）

### 調査結果（2025-12-22）

#### `rn`計算の差異特定

**根本原因**: 気象データ`RN`（夜間放射）の読み込み差異

> (2026-12 追記)この推定は誤り。真因は Go 版が壁体面にも `Qrn = -Rab` を代入していたことで、
> C版 `blrmaceqcf.c` は窓のブランチでしか代入しない。c86f66a で Go 版を C版に合わせた。

| 項目 | Go版 | C版 |
|------|------|-----|
| `Wd.RN`の値 | 非ゼロ（気象データから読込） | 0のまま？ |
| `ex.Rn = Wd.RN * ex.Fs` | 計算される | 0 |
| 最終的な`rn`出力 | 非ゼロ | 常に0 |

**計算フロー**:
1. `eebslib.go:252`: `ex.Rn = Wd.RN * ex.Fs`
2. `blrmaceqcf.go:194`: `RN = e.Rn`
3. `blrmaceqcf.go:210,233`: `Rab = Sdn.Eo * RN / Sdn.alo`
4. `blhelmlib.go:81`: `WSC.rn += Sd.FO * Sd.TeErn`

**推定**: C版の気象データ読み込み（`eefiles.c`等）で`RN`が正しく読み込まれていない

### 次の調査
- [ ] C版の気象データ読み込み（`Wd->RN`）を確認
- [ ] tokyo_3column_SI.hasの形式とC版パーサーの対応を確認

## 6. 今後の作業

### 最優先（現在対応中）
1. [ ] **pcm_wall差異の原因特定と修正**
   - `rn`計算の差異調査
   - C版とGo版のコード比較

### 完了した作業
1. [x] C版eepathdat.cのセグフォルト修正
2. [x] blwall.c PCMパースロジック修正、メモリリーク修正
3. [x] blrmdata.c Nroom=0時のNULLチェック追加
4. [x] eenvptr.c NULLポインタチェック追加
5. [x] annual_testの`<Eeinput>`エラー調査
6. [x] blwall.go 材料未発見時の停止処理追加（コミット301bc34）
7. [x] C版に--eflオプション実装
8. [x] eespre.c fscanfフォーマット修正（WALLキーワード消失問題）
9. [x] DAINYUU.c 構造体ディープコピー修正（ヒープ破損問題）
10. [x] annual_test.txt AAPL→APPL修正
11. [x] annual_testクラッシュ解決
12. [x] **regenerate_c_output.shバグ修正**（2025-12-22）

### 優先度中
- [ ] L4 mainテストの差異調査
- [ ] C版修正のコミット（--efl実装、eespre修正、DAINYUU修正など）

### 優先度低
- [ ] デバッグ出力の完全削除確認
- [ ] ドキュメント整理

## 7. ファイル構成

```
tests/comparison/
├── regenerate_c_output.sh     # 出力再生成スクリプト
├── testdata/
│   ├── L1_basic/              # 4テスト
│   ├── L2_equipment/          # 30テスト
│   │   └── vav/               # VAV湿度問題修正済み
│   ├── L3_system/             # 3テスト
│   │   └── pcm_wall/          # C版動作可能（修正後）
│   └── L4_annual/             # 1テスト
│       └── standard_house/    # Go版正常、C版--efl未対応
└── (comparison_test.go は eeslism/ にある)
```

## 8. 関連ドキュメント

- `doc/L2_VAV_investigation.md` - VAV問題の詳細調査記録
- `doc/L3-03_pcm_wall_investigation.md` - PCM壁体問題の調査記録
