# COORDNT（日影計算の建物外表面）

## 概要
COORDNT（Coordinate）は、外部障害物による日影・日射の計算（日影計算）の対象となる建物の外表面を、3 次元座標で入力するデータセットです。建物の外表面（BDP）ごとに、その上の室外壁面（RMP）、窓（WD）、付設の日よけ（SBLK：庇・袖壁・バルコニー・スクリーン）を指定します。

周囲の障害物は [OBS](OBS.md)・[TREE](TREE.md)・[POLYGON](POLYGON.md)、計算の細かさは [DIVID](DIVID.md)、障害物の遮蔽率の季節変化は SHDSCHTB で指定します。

ROOM の部位は `rmp=名前` で、ここで定義した RMP・WD（または POLYGON の種類 RMP の多角形）に結び付けます。`rmp=` を指定した部位だけに日影計算の結果が使われます。

一次資料は C 版マニュアル 2.10.1 節（[doc/2_10.md](../doc/2_10.md)）です。本書は Go 版のパーサ（`eeslism/DATAIN.go` の `parseCoordnt`・`rmpdata`・`HISASHI`・`SODEK`・`BARUKO`・`SCREEN`）が受け付ける形に合わせて説明します。

## データ形式
```
COORDNT
    BDP bdpname [-xyz x0 y0 z0] [-WA Wa] [-WB Wb] [-WH exw exh] [-exs exsname] ;
        RMP wlname rname [-xyb xb0 yb0] [-WH RW RH] [-ref ref] [-grpx grpx] [-rgb R G B] ;
            WD winname [-xyr xr yr] [-WH Ww Wh] [-ref ref] [-grpx grpx] [-rgb R G B] ;
            ... WD の繰り返し
        ;
        ... RMP の繰り返し
        SBLK HISASI     sbname [-xy x y] [-DW D W] [-a α] [-rgb R G B] ;
        SBLK SODEKABE   sbname [-xy x y] [-DH D H] [-a α] [-rgb R G B] ;
        SBLK BARUKONI   sbname [-xy x y] [-DHWh D H W h] [-ref ref] [-rgb R G B] ;
        SBLK MADOHIYOKE sbname [-xy x y] [-DHW D H W] [-rgb R G B] ;
    *
    ... BDP の繰り返し
*
```

- `BDP ... ;` の行のあとに、その外表面の RMP と SBLK を書きます。RMP と SBLK の順序は自由です。
- RMP の窓（WD）は RMP の直後に書き、`;` だけの行で RMP を閉じます（窓が無い RMP でも `;` の行を書きます。Go 版は次に RMP・SBLK・`*` が来れば省略しても読めます）。
- 各 BDP は行頭の `*` で終わり、COORDNT 全体も `*` で終わります。最後の BDP の `*` と COORDNT の `*` の 2 つが続きます。
- BDP、RMP、WD、SBLK の指定は、それぞれ `;` で終わります。`;` までを複数行に分けて書けます。
- 知らないキーワードを書くと `ERROR parameter----BDP`、`ERROR parameter----RMP`、`ERROR parameter----WD`、`ERROR parameter----HISASI` などを表示して終了します。

## 座標系

対象建物の正面左下隅を原点とする 3 次元座標系で、東が +X、北が +Y、天頂が +Z です（C 版マニュアル 2.10.6）。単位は m です。

方位角は真南を 0°、東向きを負、西向きを正とし、真北は 180° または -180° です。傾斜角は水平面が 0°、鉛直面が 90° です。

## BDP（建物外表面）

| パラメータ | 単位 | 説明 | 省略時 |
|:---|:---|:---|:---|
| `bdpname` | - | 外表面の名前 | 必須 |
| `-xyz x0 y0 z0` | m | 外表面の左下隅の座標 | 0 0 0 |
| `-WA Wa` | ° | 方位角 | 0（`-exs` があればその方位角） |
| `-WB Wb` | ° | 傾斜角 | 0（`-exs` があればその傾斜角） |
| `-WH exw exh` | m | 外表面の幅と高さ。読み込まれますが計算には使われません（C 版も同じ） | - |
| `-exs exsname` | - | [EXSRF](EXSRF.md) の外表面名。その方位角・傾斜角を使います。`-WA`・`-WB` も書いたときはそちらが優先されます。見つからないときは `BDP<bdpname> exsname is not found in EXSRF` を表示し、方位角・傾斜角は 0 のまま計算します | - |

## RMP（室外壁面）

| パラメータ | 単位 | 説明 | 省略時 |
|:---|:---|:---|:---|
| `wlname` | - | 室外壁面の名前。ROOM の部位から `rmp=wlname` で参照します | 必須 |
| `rname` | - | 室外壁面が属する室の名前（説明用。計算には使われません） | 必須 |
| `-xyb xb0 yb0` | m | BDP の左下隅を原点、幅方向を x、高さ方向を y とする 2 次元座標での、この壁面の左下隅 | 0 0 |
| `-WH RW RH` | m | 壁面の幅と高さ | 0 0 |
| `-ref ref` | - | 日射反射率 | 0 |
| `-grpx grpx` | m | 前面地面の代表点までの距離（前面地面から見た天空の形態係数の計算に使う） | 1.0 |
| `-rgb R G B` | - | 形状確認用の出力の色 | 0.9 0.9 0.9 |

## WD（窓）

| パラメータ | 単位 | 説明 | 省略時 |
|:---|:---|:---|:---|
| `winname` | - | 窓の名前。ROOM の窓（`-W`）から `rmp=winname` で参照します | 必須 |
| `-xyr xr yr` | m | RMP の左下隅を原点とする 2 次元座標での、窓の左下隅 | 0 0 |
| `-WH Ww Wh` | m | 窓の幅と高さ | 0 0 |
| `-ref ref` | - | 日射反射率 | 0 |
| `-grpx grpx` | m | 前面地面の代表点までの距離 | 1.0 |
| `-rgb R G B` | - | 形状確認用の出力の色 | 0.0 0.3 0.8 |

## SBLK（付設の日よけ）

`SBLK` の後に日よけの種類（`HISASI`・`SODEKABE`・`BARUKONI`・`MADOHIYOKE`）と名前を書きます。座標 `-xy` は BDP の左下隅を原点、幅方向を x、高さ方向を y とする 2 次元座標です。色 `-rgb` の省略時は 0.0 0.2 0.0 です。

| 種類 | キーワード | 説明 |
|:---|:---|:---|
| `HISASI`（庇） | `-xy x y` | 庇の左隅の座標 [m] |
| | `-DW D W` | 突き出し長さ D と幅 W [m] |
| | `-a α` | 壁面に対する取付角度 [°]。垂直に出すときは 90 |
| `SODEKABE`（袖壁） | `-xy x y` | 袖壁の左隅の座標 [m] |
| | `-DH D H` | 突き出し長さ D と高さ H [m] |
| | `-a α` | 壁面に対する取付角度 [°]。垂直に出すときは 90 |
| `BARUKONI`（バルコニー） | `-xy x y` | バルコニーの左上隅の座標 [m] |
| | `-DHWh D H W h` | 突き出し長さ D、高さ H、幅 W、h（C 版マニュアルではフェンス高さ）[m] |
| | `-ref ref` | バルコニー床面の日射反射率（省略時 0） |
| `MADOHIYOKE`（窓に平行なスクリーン） | `-xy x y` | スクリーンの左上隅の座標 [m] |
| | `-DHW D H W` | 窓との間隔 D、高さ H、幅 W [m] |

`HISASI`・`SODEKABE`・`MADOHIYOKE` は `-ref` を受け付けません（書くとエラーで終了します。C 版マニュアルには `-ref` があると書かれていますが、C 版の実装も受け付けません）。`MADOHIYOKE` は `-a` も受け付けません。

日よけの遮蔽率の季節変化は SHDSCHTB で、日よけの名前（`sbname`）を指定して設定します。

## 使用例

`tests/comparison/testdata/L2_equipment/coordnt_wd/coordnt_wd_test.txt` の COORDNT 部分です。

```
COORDNT
	BDP SouthWall -xyz 0.0 10.0 0.0 -WA 0.0 -WB 90.0 -WH 6.0 3.0 ;

	RMP SouthWallSf LivingRoom -xyb 0.0 0.0 -WH 6.0 3.0 -ref 0.1 -grpx 2.0 -rgb 0.85 0.85 0.9 ;
		WD SouthWin  -xyr 1.0 0.8 -WH 2.0 1.5 -ref 0.30 -grpx 1.5 -rgb 0.0 0.3 0.8 ;
		WD SouthWinB -xyr 4.0 0.8 -WH 1.0 1.5 -ref 0.25 -grpx 1.2 ;
	;
	*
*
```

ROOM 側では、不透明の壁を RMP に、窓を WD に結び付けます。

```
		south: -E ExtWall 18.0 rmp=SouthWallSf ;
			-W SouthWindow 3.0 rmp=SouthWin ;
			-W SouthWindow 1.5 rmp=SouthWinB ;
```

日よけと複数の外表面を持つ例（Go 版で入力エラーにならないことを確認済み）:

```
COORDNT
	BDP south -xyz 0.0 0.0 0.0 -WA 0.0 -WB 90.0 -WH 6.0 3.0 ;
	SBLK HISASI Hisashi1 -xy 0.0 2.6 -DW 0.6 6.0 -a 90.0 ;
	SBLK SODEKABE Sode1 -xy 0.5 0.0 -DH 0.5 2.6 -a 90.0 ;
	SBLK BARUKONI Balc1 -xy 3.5 2.4 -DHWh 1.0 0.3 2.5 1.0 -ref 0.2 ;
	SBLK MADOHIYOKE Screen1 -xy 0.9 2.4 -DHW 0.2 1.0 2.2 ;
	RMP SouthWallSf LivingRoom -xyb 0.0 0.0 -WH 6.0 3.0 -ref 0.1 ;
		WD SouthWin -xyr 1.0 0.8 -WH 2.0 1.5 ;
	;
	*
	BDP roof -xyz 0.0 0.0 3.0 -exs Hor ;
	RMP RoofSf Attic -xyb 0.0 0.0 -WH 6.0 5.0 ;
	;
	*
*
```

C 版マニュアル 2.10.7 には、建築学会の標準モデル住宅の入力例があります。

## 関連データセット

- [OBS](OBS.md): 外部障害物
- [TREE](TREE.md): 樹木
- [POLYGON](POLYGON.md): 多角形の受照面・障害物
- [DIVID](DIVID.md): 日影・形態係数計算の細かさ
- [EXSRF](EXSRF.md): 外表面の方位・傾斜（`-exs`）
- [ROOM](ROOM.md): 部位の `rmp=`
