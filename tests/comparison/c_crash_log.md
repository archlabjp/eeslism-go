# C版クラッシュ記録

このファイルはC版eeslismがクラッシュするシナリオを記録する。
これらのシナリオはGo版の比較テストに追加できないが、Go版のカバレッジ向上には使用可能。

## sunbrk_test.txt — type=K（格子ルーバー）

- 入力: SUNBRK の type=K（WestShade, 格子ルーバー）を含む入力
- 症状: segfault (exit code 139)
- 推定原因: C版 blinit.c の blinit_snbk で type=K のパース処理のバグ
- Go版の挙動: 正常実行可能（`sb=WestShade` を ROOM 内に設定すれば FNAsdw3 が呼ばれる）

## sunbrk_type_hl_test.txt — type=HL/SL（無限幅庇・袖壁）

- 入力: SUNBRK の type=HL（南面）と type=SL（東面）を含む入力
- 症状: segfault (exit code 139)
- 推定原因: C版 blinit.c の Windowdata 関数内で sprintf の引数ミス（バッファ非渡し）
- Go版の挙動: 正常実行可能（`sb=SouthShadeHL` を ROOM 内に設定すれば FNAsdw2 が呼ばれる）
