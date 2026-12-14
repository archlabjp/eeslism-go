# POLYGON（多角形の直接入力）

## 概要
POLYGON は、[COORDNT](COORDNT.md) の長方形の外表面や [OBS](OBS.md) の決まった形では表せない面を、頂点の 3 次元座標で直接入力するデータセットです。建物の受照面（種類 `RMP`。妻壁の三角形部分など）と、外部障害物（種類 `OBS`）のどちらにも使えます。

一次資料は C 版マニュアル 2.10.4 節（[doc/2_10.md](../doc/2_10.md)）です。本書は Go 版のパーサ（`eeslism/DATAIN.go` の `parsePolygon`）が受け付ける形に合わせて説明します。

## データ形式
```
POLYGON
    polyknd polyd polyname wallname -xyz x1 y1 z1 x2 y2 z2 ... [-ref ref] [-refg refg] [-grpx grpx] [-rgb R G B] ;
    ... 繰り返し
*
```

- 1 つの多角形は `;` で終わります。`;` までを複数行に分けて書けます。
- 先頭の 4 語（`polyknd`、`polyd`、`polyname`、`wallname`）はこの順に書きます。
- `polyknd` が `RMP`・`OBS` 以外だと `ERROR parameter----POLYGON: 語  <RMP> or <OBS>` を表示して終了します。知らないキーワードを書くと `ERROR parameter----POLYGON: 語` を表示して終了します。

## パラメータ説明

座標系は [COORDNT](COORDNT.md#座標系) と同じです（東が +X、北が +Y、天頂が +Z。単位 m）。

| パラメータ | 単位 | 説明 | 省略時 |
|:---|:---|:---|:---|
| `polyknd` | - | `RMP`（建物の受照面）または `OBS`（外部障害物） | 必須 |
| `polyd` | - | 頂点の数（5 角形なら 5） | 必須 |
| `polyname` | - | 多角形の名前。種類 `RMP` の多角形は、ROOM の部位から `rmp=polyname` で参照します。種類 `OBS` の多角形は SHDSCHTB で遮蔽率を指定するときに使います | 必須 |
| `wallname` | - | 壁の名前（説明用。計算には使われません） | 必須 |
| `-xyz x y z ...` | m | 頂点の座標を `polyd` 個続けて書きます | - |
| `-ref ref` | - | 日射反射率 | 0 |
| `-refg refg` | - | 前面地面の日射反射率。読み込まれますが計算には使われません（C 版も同じ。地面の反射率は EXSRF の値が使われます） | - |
| `-grpx grpx` | m | 前面地面の代表点までの距離（種類 RMP の面で使う） | 1.0 |
| `-rgb R G B` | - | 形状確認用の出力の色 | 0.9 0.9 0.9 |

頂点は左回りの順に入力します（C 版マニュアルの記載）。面の向き（法線）は最初の 3 頂点から求められます。凸多角形だけが扱えます（凹多角形は扱えません）。

## 使用例

種類 RMP と OBS の多角形（`tests/comparison/testdata/L2_equipment/polygon_rmp/polygon_rmp_test.txt`）:

```
POLYGON
	RMP 4 SouthPoly LivingRoom
		-xyz 0.0 10.0 0.0  6.0 10.0 0.0  6.0 10.0 3.0  0.0 10.0 3.0
		-ref 0.1 -refg 0.2 -grpx 2.0 -rgb 0.85 0.85 0.9 ;
	OBS 4 ShadeWall shade1
		-xyz 0.0 16.0 0.0  8.0 16.0 0.0  8.0 16.0 5.0  0.0 16.0 5.0
		-ref 0.3 -refg 0.2 -grpx 1.5 -rgb 0.7 0.7 0.7 ;
*
```

ROOM 側では `rmp=` に `polyname` を書きます（`wallname` ではありません）。

```
		south: -E ExtWall 18.0 rmp=SouthPoly ;
```

C 版マニュアル 2.10.7 の標準モデル住宅の例では、切妻屋根の妻壁（5 角形）を種類 RMP で入力しています。

```
POLYGON
	RMP 5 Attic-e Attic -xyz 8.645 0.0 4.8 8.645 0.0 5.1 8.645 3.64 7.22 8.645 7.28 5.1 8.645 7.28 4.8 ;
	RMP 5 Attic-w Attic -xyz 0.0 7.28 4.8 0.0 7.28 5.1 0.0 3.64 7.22 0.0 0.0 5.1 0.0 0.0 4.8 ;
*
```

## 関連データセット

- [COORDNT](COORDNT.md): 日影計算の対象建物外表面
- [OBS](OBS.md): 外部障害物（長方形・直方体・三角形）
- [TREE](TREE.md): 樹木
- [DIVID](DIVID.md): 日影・形態係数計算の細かさ
- [ROOM](ROOM.md): 部位の `rmp=`
