# C版EESLISM pcm_wallテスト セグメンテーションフォルト分析


> **注記(2026-12-14 追記)**: この文書は 2025-12-22 頃の C版のクラッシュ解析の記録である(本文に日付は無い。
> `doc/comparison_test_status.md` 2.2(2025-12-22 更新)の問題1・2と同じ件。git への追加は 2026-07-30 の ba34fac)。
> ここで扱った `eepathdat.c` の `Pelm->in`/`Pelm->out` の NULL 参照の修正は、C版の修正パッチ
> `tests/comparison/c_version_crash_fixes.patch` に統合されている。いまの C版の再生成手順は `CLAUDE.md` の
> 「Testing Strategy」節を参照すること。

## クラッシュ箇所

**ファイル:** `/home/uda/ws/eeslism-go/open_eeslism/Source/ee/eepathdat.c`
**行番号:** 570
**関数:** `Pathdata()`

### クラッシュ行のコード
```c
570:    Pelm->in->lpath = Plist;
```

## バックトレース

```
#0  0x00005555555c6ca8 in Pathdata() at eepathdat.c:570
#1  0x00005555555c3867 in Eeinput() at eeinput_s.c:315
#2  0x00005555555b50f0 in main() at e79.c:354
```

## 原因分析

### 問題の流れ

1. **eepathdat.c:567-570**で、`idci == 1`の場合:
   ```c
   if (idci == 1)
   {
       pelmci(Mpath->fluid, Pelm, errkey);  // line 569
       Pelm->in->lpath = Plist;             // line 570 - CRASH
   }
   ```

2. **pelmci関数** (`eepathlib_s.c:169-390`)が呼び出されるが、この関数は`Pelm->in`を設定できない場合がある

3. **pelmci内の問題パス:**
   - 様々な条件分岐で`Pelm->in`を設定しようとする
   - すべての条件に一致しない場合、`err=1`のまま
   - line 389で`Errprint(err, ...)`を呼び出すが、**処理は継続する**
   - `Pelm->in`が**NULL**のまま関数が返る

4. **eepathdat.c:570**に戻ると:
   - `Pelm->in`がNULLのまま
   - `Pelm->in->lpath`にアクセスしようとして**セグメンテーションフォルト**

## 根本原因

**`pelmci()`関数が`Pelm->in`の設定に失敗してもNULLのまま返り、呼び出し側でNULLチェックをしていない**

### pelmci関数がPelm->inを設定できない条件

以下のすべてに該当しない場合、`Pelm->in`は未設定(NULL)のまま:

1. `Nin <= 0` (line 188-189) - early return
2. CONVRG/CVRGAIR系 (line 191-203)
3. ROOM_TYPE (line 206-236) - SIMUL_BUILDG有効時
4. RDPANEL_TYPE (line 237-259) - SIMUL_BUILDG有効時
5. `Nin == 1` (line 262-266)
6. `Pelm->ci == elmi->id`マッチ (line 272-290, 303-318, 347-360, 374-387)

## 修正案

### 案1: eepathdat.cでNULLチェック追加（最小限の修正）
```c
if (idci == 1)
{
    pelmci(Mpath->fluid, Pelm, errkey);
    if (Pelm->in != NULL)  // NULL チェック追加
        Pelm->in->lpath = Plist;
}
```

### 案2: pelmci関数で確実に初期化（根本的修正）
- `Pelm->in = NULL;`を関数の先頭で初期化
- エラー時に明示的にNULLを設定
- 戻り値で成否を返すよう変更

## 影響範囲

- 同様の問題が`pelmco()`関数でも発生する可能性（line 574-576）
  ```c
  if (idco == 1)
  {
      pelmco(Mpath->fluid, Pelm, errkey);
      Pelm->out->lpath = Plist;  // Pelm->outもNULLの可能性
      Pelm->out->fluid = Mpath->fluid;
  }
  ```

## ローカル変数の状態（クラッシュ時）

```
Pelm = 0x555555670b20
Pelm->in = 0xa8 (無効なポインタ - 初期化されていない)
Plist = 0x5555556709a0
m = 0 (ループカウンタ)
idci = 1
```
