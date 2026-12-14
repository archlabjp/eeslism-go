# OBS（外部障害物）

## 概要
OBS（Obstacle）は、隣棟・塀・構築物などの外部障害物を、長方形・直方体・三角形として入力するデータセットです。障害物は [COORDNT](COORDNT.md) で入力した建物外表面（RMP・WD）に影を落とします。反射率を指定すると、障害物からの反射日射も考慮されます。

これより複雑な形の障害物は [POLYGON](POLYGON.md)（種類 OBS）で頂点を直接入力します。

一次資料は C 版マニュアル 2.10.2 節（[doc/2_10.md](../doc/2_10.md)）です。本書は Go 版のパーサ（`eeslism/DATAIN.go` の `parseObs`・`rectdata`・`cubdata`・`tridata`）が受け付ける形に合わせて説明します。

## データ形式
```
OBS
    rect  obsname [-xyz x y z] [-WH W H] [-WaWb Wa Wb] [-ref ref] [-rgb R G B] ;
    cube  obsname [-xyz x y z] [-WDH W D H] [-Wa Wa] [-ref0 ref] [-ref1 ref] [-ref2 ref] [-ref3 ref] [-rgb R G B] ;
    r_tri obsname [-xyz x y z] [-WH W H] [-WaWb Wa Wb] [-ref ref] [-rgb R G B] ;
    i_tri obsname [-xyz x y z] [-WH W H] [-WaWb Wa Wb] [-ref ref] [-rgb R G B] ;
    ... 繰り返し
*
```

- 1 つの障害物は `;` で終わります。複数行に分けても、1 行に複数の障害物を書いても構いません。
- 先頭の語が形状（`rect`・`cube`・`r_tri`・`i_tri`）です。ほかの語を書くと `ERROR parameter----OBS : 語` を表示して終了します。
- 形状ごとに受け付けないキーワードを書くと、`ERROR parameter----OBS->rect: 語`（cube は `OBS->cube`、三角形は `OBS->triangle`）を表示して終了します。

## 形状

| 形状 | 説明 |
|:---|:---|
| `rect` | 長方形の板 |
| `cube` | 直方体（側面の 4 面。鉛直に立つ） |
| `r_tri` | 直角三角形（左下隅の真上に頂点がある） |
| `i_tri` | 二等辺三角形（底辺の中央の上に頂点がある） |

C 版マニュアルは `r_tri` を二等辺三角形、`i_tri` を直角三角形と書いていますが、実装（C 版・Go 版とも）は上の表のとおりです。

## パラメータ説明

座標系と方位角・傾斜角の定め方は [COORDNT](COORDNT.md#座標系) と同じです（東が +X、北が +Y、方位角は真南 0°・東向き負・西向き正、傾斜角は水平 0°・鉛直 90°）。

| パラメータ | 単位 | 説明 | 省略時 |
|:---|:---|:---|:---|
| `obsname` | - | 障害物の名前。SHDSCHTB で遮蔽率を指定するときに使います | 必須 |
| `-xyz x y z` | m | 障害物の左下隅の座標 | 0 0 0 |
| `-WH W H` | m | 幅と高さ（rect・r_tri・i_tri） | 0 0 |
| `-WaWb Wa Wb` | ° | 方位角と傾斜角（rect・r_tri・i_tri） | 0 0 |
| `-WDH W D H` | m | 幅・奥行き・高さ（cube） | 0 0 0 |
| `-Wa Wa` | ° | 方位角（cube） | 0 |
| `-ref ref` | - | 日射反射率（rect・r_tri・i_tri） | 0 |
| `-ref0`〜`-ref3 ref` | - | cube の面ごとの日射反射率。`-ref0` が正面（方位角 Wa の面）、`-ref1` が右側面（Wa−90°）、`-ref2` が背面（Wa−180°）、`-ref3` が左側面（Wa−270°） | 0 |
| `-rgb R G B` | - | 形状確認用の出力の色 | 0.7 0.7 0.7 |

cube は `-ref` を受け付けません（C 版マニュアルには `-ref` と書かれていますが、C 版・Go 版とも `-ref0`〜`-ref3` だけを読みます）。

## 使用例

`tests/comparison/testdata/L2_equipment/obs/obs_test.txt` の OBS 部分です。

```
OBS
	rect AdjacentBuilding1 -xyz 0.0 20.0 0.0 -WH 4.0 10.0 -WaWb 0.0 90.0
		-ref 0.3 -rgb 0.8 0.8 0.8 ;
	cube AdjacentBuilding2 -xyz 10.0 25.0 0.0 -WDH 6.0 5.0 8.0 -Wa 45.0
		-ref0 0.4 -ref1 0.3 -ref2 0.3 -ref3 0.3 -rgb 0.7 0.7 0.7 ;
*
```

三角形（`tests/comparison/testdata/L2_equipment/obs_triangle/obs_triangle_test.txt`）:

```
OBS
	r_tri GableRoofSouth -xyz 0.0 18.0 3.0 -WH 8.0 2.5 -WaWb 0.0 90.0
		-ref 0.3 -rgb 0.8 0.8 0.8 ;
	i_tri LeanToShed -xyz 12.0 20.0 0.0 -WH 5.0 4.0 -WaWb -30.0 90.0
		-ref 0.2 -rgb 0.6 0.6 0.6 ;
*
```

## 関連データセット

- [COORDNT](COORDNT.md): 日影計算の対象建物外表面
- [TREE](TREE.md): 樹木
- [POLYGON](POLYGON.md): 多角形の障害物
- [DIVID](DIVID.md): 日影・形態係数計算の細かさ
