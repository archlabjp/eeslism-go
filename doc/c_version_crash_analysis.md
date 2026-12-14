# C版EESLISM クラッシュ解析レポート


> **注記(2026-12-14 追記)**: この文書は 2025-12-22 時点の記録である(git への追加は 2026-07-30 の ba34fac)。
> 末尾「パッチファイル」の `balloc_null_check.patch`・`eeinput_free_fix.patch` はリポジトリに無い。
> 2件の修正(`blrmdata.c` の `Balloc` の NULL 参照、`eeinput_s.c` の不正な `free(File)`)は、
> C版の修正パッチ `tests/comparison/c_version_crash_fixes.patch` に統合されている。
> 「残る数値計算エラー」の対象だった `simple_room_full` は、いまは C版基準値と `.es` がバイト一致する(2026-12-14 確認)。
> 現在の比較テストは `CLAUDE.md` の「Testing Strategy」節を参照すること。

## 実行日時
2025-12-22

## テストケース
simple_room_full_test.txt (重量壁なしのシンプルな部屋モデル)

## 発見されたバグ

### バグ1: blrmdata.c の NULL ポインタアクセス

**ファイル:** `/home/uda/ws/eeslism-go/open_eeslism/Source/bl/blrmdata.c`
**行番号:** 1699

#### 問題
```c
*Nmwall = Mw->end = mw;
```

`mw == 0`（重量壁が無い）の場合、`Mw`が NULL のまま `Mw->end` にアクセスしてセグメンテーションフォルトが発生。

#### 根本原因
- 1569-1585行で `mw > 0` の場合のみ `*Mwall` が malloc される
- `mw == 0` の場合、`Mw` は NULL のまま
- 1699行で無条件に `Mw->end` にアクセスしようとしてクラッシュ

#### バックトレース
```
Program received signal SIGSEGV, Segmentation fault.
0x000055555559ba88 in Balloc (N=7, Sd=0x55555565eb50, Wall=0x555555662490,
    Mwall=0x7fffffff9d08, Nmwall=0x7fffffff9cc8)
    at /home/uda/ws/eeslism-go/open_eeslism/Source/bl/blrmdata.c:1699
1699		*Nmwall = Mw->end = mw;

変数の値:
mw = 0
Mw = 0x0  (NULL pointer)
```

#### 修正内容
```c
*Nmwall = mw;
if (mw > 0 && Mw != NULL) {
    Mw->end = mw;
}
```

#### Go版での対応状況
Go版 (blrmdata.go) には該当するコード（`Nmwall` への代入）が存在しない。
Goのスライスを使用しているため、この問題は発生しない。

---

### バグ2: eeinput_s.c の不正な free()

**ファイル:** `/home/uda/ws/eeslism-go/open_eeslism/Source/ee/eeinput_s.c`
**行番号:** 744

#### 問題
```c
if (Fbmlist == NULL)
    free(File);
```

`File` 変数がスタック上の配列 `efl_filepath` を指している場合、
ヒープメモリではないのに `free()` しようとして double free エラーが発生。

#### 根本原因
- 49行目: `char efl_filepath[SCHAR]` （スタック上の配列）
- 244行目: `File = efl_filepath` （スタック上のアドレスを代入）
- 744行目: `free(File)` （スタック上のアドレスを free しようとする）

#### エラーメッセージ
```
double free or corruption (out)

Program received signal SIGABRT, Aborted.
__GI___libc_free (mem=0x7fffffff8f70) at ./malloc/malloc.c:3398

File = 0x7fffffff8f70 "/home/uda/ws/eeslism-go/Base/wbmlist.efl"
```

`0x7fffffff8f70` はスタック上のアドレス（`0x7fffffff` で始まる）

#### 修正内容
```c
// File は efl_filepath (スタック変数) または Fbmlist (入力パラメータ) を指すため
// どちらも free してはいけない
// if (Fbmlist == NULL)
//     free(File);
```

#### Go版での対応状況
Go版はガベージコレクションを使用しており、明示的な `free()` は不要。
この問題は発生しない。

---

## 修正後の状態

両方のバグを修正後、クラッシュは解消されたが、数値計算エラーが発生：

```
-nan  -0.0034  -inf  -inf  -inf  -inf  -inf
...
xxx <matinv> xxx 対角要素に０があります  matrix=7x7  i=7  [<radex>]
```

これは別の問題（放射計算の行列が特異）であり、メモリ破壊とは無関係。

## 結論

1. **C版には重量壁なしのケースでクラッシュするバグが存在**
2. **Go版は構造的にこれらのバグを回避している**（スライス、GC使用）
3. C版の修正パッチを2つ適用してクラッシュを解消
4. 残る数値計算エラーは別途調査が必要

## パッチファイル

- `balloc_null_check.patch` - NULL ポインタアクセスの修正
- `eeinput_free_fix.patch` - 不正な free() の修正
