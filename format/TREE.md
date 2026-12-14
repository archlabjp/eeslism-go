# TREE（樹木）

## 概要
TREE は、建物周辺の樹木を外部障害物として入力するデータセットです。樹木は幹と 2 層の葉部からなる形でモデル化され、[COORDNT](COORDNT.md) で入力した建物外表面（RMP・WD）に影を落とします。

葉部の日射の透過（落葉など季節による遮蔽率の変化）は、SHDSCHTB で樹木名を指定して設定します。SHDSCHTB で指定しない樹木の遮蔽率は 1（日射を通さない）です。

一次資料は C 版マニュアル 2.10.3 節（[doc/2_10.md](../doc/2_10.md)）です。本書は Go 版のパーサ（`eeslism/DATAIN.go` の `parseTree`）が受け付ける形に合わせて説明します。

## データ形式
```
TREE
    treetype treename [-xyz x y z] [-WH1 W1 H1] [-WH2 W2 H2] [-WH3 W3 H3] [-W4 W4] ;
    ... 繰り返し
*
```

- 1 本の樹木は `;` で終わります。`;` までを複数行に分けて書けます。
- `treetype` は `treeA` だけが使えます（C 版マニュアルには treeB・treeC の名前がありますが、C 版・Go 版とも treeA しか受け付けません）。ほかの種類を書くと `ERROR parameter----TREE: 種類` を表示して終了します。
- 知らないキーワードを書くと `ERROR parameter----TREE: 樹木名 語` を表示して終了します。

## パラメータ説明

座標系は [COORDNT](COORDNT.md#座標系) と同じです（東が +X、北が +Y、天頂が +Z。単位 m）。

| パラメータ | 単位 | 説明 | 省略時 |
|:---|:---|:---|:---|
| `treetype` | - | 樹木の種類。`treeA` | 必須 |
| `treename` | - | 樹木の名前。SHDSCHTB で遮蔽率を指定するときに使います | 必須 |
| `-xyz x y z` | m | 幹の根元の中心の座標 | 0 0 0 |
| `-WH1 W1 H1` | m | 幹の太さ W1 と高さ H1 | 0 0 |
| `-WH2 W2 H2` | m | 葉部の下層の下端の幅 W2 と、下層の高さ H2 | 0 0 |
| `-WH3 W3 H3` | m | 葉部の上層の下端の幅 W3 と、上層の高さ H3 | 0 0 |
| `-W4 W4` | m | 葉部の上層の上端の幅 W4（Go 版は `-WH4` も同じ意味で受け付けます。C 版は `-W4` だけ） | 0 |

幹は幅 W1・高さ H1 の角柱、葉部は根元から H1 の高さに置かれ、下層は幅 W2 から W3 へ、上層は幅 W3 から W4 へ変わる八角錐台として扱われます。

## 使用例

`tests/comparison/testdata/L2_equipment/tree_shadow/tree_shadow_test.txt` の TREE と SHDSCHTB の部分です。

```
TREE
	treeA  SouthTree  -xyz 2.0 15.0 0.0  -WH1 0.3 2.0  -WH2 3.0 1.5  -WH3 4.0 2.0  -W4 2.0 ;
*
SHDSCHTB
	SouthTree  1/1-0.9-3/15  3/16-0.5-4/30  5/1-0.0-9/30  10/1-0.3-11/15  11/16-0.8-12/31 ;
*
```

## 関連データセット

- [COORDNT](COORDNT.md): 日影計算の対象建物外表面
- [OBS](OBS.md): 外部障害物
- [POLYGON](POLYGON.md): 多角形の障害物
- [DIVID](DIVID.md): 日影・形態係数計算の細かさ
