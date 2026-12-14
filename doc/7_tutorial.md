# 7. チュートリアル

## 7.1 はじめに

このチュートリアルでは、EESLISM Go版を使用して建物のエネルギーシミュレーションを行う方法を、段階的に学習します。簡単な1室モデルから始めて、徐々に複雑なシステムまで扱えるようになることを目標とします。

## 7.2 基本的な使い方

### 7.2.1 プログラムの実行

`go build` で実行ファイル `eeslism-go`(Windows 向けにビルドしたときは `-o` で付けた名前)ができます。基本的な実行方法:

```bash
# 基本的な実行(気象データ・カタログはカレントディレクトリの Base から読む)
./eeslism-go input_file.txt

# 気象データ・カタログのディレクトリを指定
./eeslism-go input_file.txt --efl /path/to/Base

# ヘルプの表示
./eeslism-go --help
```

- 入力ファイル名は必須です。省略すると `xxx <eesprera> xxx` と表示して終了コード 18 で終わります。
- `--efl <ディレクトリ>` は、気象データ(GDAT の `FILE w=` に書いたファイル)と、`dayweek.efl`・`wbmlist.efl`・`reflist.efl` などのカタログを読むディレクトリです。省略すると `Base`(カレントディレクトリからの相対パス)になります。
- 出力ファイル(`*.es` など)は入力ファイルと同じディレクトリに、入力ファイル名から `.txt` を除いた名前で作られます。

### 7.2.2 ファイル構成

リポジトリのルートで実行する場合、次のようになります:

```
eeslism-go/
├── eeslism-go                    # 実行ファイル(go build で作る)
├── Base/                         # --efl の既定のディレクトリ
│   ├── tokyo_3column_SI.has      # 気象データ(東京)
│   ├── wbmlist.efl               # 壁材料リスト
│   ├── windowcat.efl             # 窓のカタログ
│   ├── reflist.efl               # 圧縮機特性リスト
│   ├── pumpfanlst.efl            # ポンプ・ファンの部分負荷特性
│   ├── dayweek.efl               # 曜日・祝日設定
│   └── supw.efl                  # 給水温度
└── doc/samples/
    ├── simple_room.txt           # このチュートリアルの入力
    ├── simple_room_rm.es         # 実行すると入力の隣に出力ができる
    └── ...
```

## 7.3 チュートリアル1: 簡単な1室モデル

最初に、最もシンプルな1室モデルを作成してみましょう。床面積 50 m²(間口 10 m × 奥行 5 m)、天井高 2.7 m の1室で、冷暖房は無く、日射・外気・内部発熱・すきま風だけで室温がどう動くかを見ます。

### 7.3.1 入力ファイルの作成

以下の内容で `simple_room.txt` を作成します(同じものが `doc/samples/simple_room.txt` にあります):

```
TITLE
	Simple Room Model Tutorial ;

GDAT
	FILE w=tokyo_3column_SI.has ;
	RUN (1/1) 1/8-1/14 ;
	PRINT 1/8-1/14 *wd ;
*

SCHTB
	%s -v Occupied 700-(1)-2200 ;
*

EXSRF
	r=0.2 ;
	south a=0 ;
	west a=90 ;
	north a=180 ;
	east a=270 ;
	Hor ;
	earth Z=1.5 ;
*

WALL
	-E:ExtWall GPB-12 G16-100 RC-150 ;
	-R:Roof G16-200 GPB-9.5 ;
	-F:Floor GPB-12 G16-100 RC-150 ;
*

WINDOW
	PairGlass t=0.7 B=0.1 R=0.3 ;
*

ROOM
	SimpleRoom Vol=10*5*2.7
		*s
		south: -E ExtWall 22.0 ;
			-W PairGlass 5.0 ;
		west:  -E ExtWall 13.5 ;
		north: -E ExtWall 27.0 ;
		east:  -E ExtWall 13.5 ;
		Hor:   -R Roof 50.0 ;
		earth: -F Floor 50.0 ;
	*
*

APPL
	SimpleRoom As=(150,150,Occupied) ;
*

VENT
	SimpleRoom Inf=(0.0225,1) ;
*
```

`!` から行末まではコメントです。各データセットは名前(`GDAT` など)で始まり、`*` だけの行で終わります。データセット内の1項目は `;` で終わります。

### 7.3.2 入力ファイルの解説

#### TITLE(タイトル)
```
TITLE
	Simple Room Model Tutorial ;
```
- 計算のタイトル。出力ファイルの見出しに入ります。

#### GDAT(気象データと計算期間)
```
GDAT
	FILE w=tokyo_3column_SI.has ;
	RUN (1/1) 1/8-1/14 ;
	PRINT 1/8-1/14 *wd ;
*
```
- `FILE w=`: 気象データファイル。相対パスは `--efl` のディレクトリから探します。
- `RUN (1/1) 1/8-1/14`: 1月1日から助走計算を始め、1月8日〜14日を本計算します。計算時間間隔は既定の 3600 秒(1時間)です。
- `PRINT 1/8-1/14 *wd`: 1月8日〜14日の時刻別の結果を出力し、気象データも出力します(`*wd`)。

#### SCHTB(スケジュール)
```
SCHTB
	%s -v Occupied 700-(1)-2200 ;
*
```
- `%s -v` は1日の設定値スケジュールです。`Occupied` は 7:00〜22:00 に 1、それ以外は 0 になります。内部発熱(APPL)の稼働率に使います。
- この版では各行の先頭に `%s`(または `%sn`)が必要です。

#### EXSRF(外表面)
```
EXSRF
	r=0.2 ;
	south a=0 ;
	west a=90 ;
	north a=180 ;
	east a=270 ;
	Hor ;
	earth Z=1.5 ;
*
```
- `r=0.2`: 前面地物の日射反射率(以降に定義する外表面の既定値)。
- `a=`: 方位角 [°]。南が 0、西が 90、北が 180、東が 270 です。
- `Hor`: 水平面。`earth Z=1.5`: 深さ 1.5 m の地中(土間床の外側に使う)。

#### WALL(壁体構成)
```
WALL
	-E:ExtWall GPB-12 G16-100 RC-150 ;
	-R:Roof G16-200 GPB-9.5 ;
	-F:Floor GPB-12 G16-100 RC-150 ;
*
```
- `-E:ExtWall` は外壁(`E`)で名前が `ExtWall`、`-R` は屋根、`-F` は床です。
- 層は `材料コード-厚さ[mm]` で、材料コードは `Base/wbmlist.efl` で定義されています(`GPB` せっこうボード、`G16` グラスウール 16K 相当、`RC` コンクリート)。
- 層の並びは、外壁・床では室内側から、屋根では外側からです。外壁は せっこうボード 12 mm + グラスウール 100 mm + コンクリート 150 mm になります。

#### WINDOW(窓)
```
WINDOW
	PairGlass t=0.7 B=0.1 R=0.3 ;
*
```
- `t`: 日射透過率、`B`: 吸収日射取得率、`R`: 熱抵抗 [m²K/W]。

#### ROOM(室)
```
ROOM
	SimpleRoom Vol=10*5*2.7
		*s
		south: -E ExtWall 22.0 ;
			-W PairGlass 5.0 ;
		...
		earth: -F Floor 50.0 ;
	*
*
```
- 室名 `SimpleRoom`、室容積 135 m³(`Vol=` は `間口*奥行*高さ` と書けます)。
- `*s`: 室内表面温度などを出力します(`_sf.es` ほか)。
- `south: -E ExtWall 22.0 ;` は「外表面 `south` に面した外壁 `ExtWall` 22 m²」です。続く `-W PairGlass 5.0 ;` は同じ `south` 面の窓 5 m² です(南面は壁 22 m² + 窓 5 m² で 10 m × 2.7 m)。
- 室の定義は `*` で終わり、ROOM データセット全体も `*` で終わります。

#### APPL(内部発熱)・VENT(すきま風)
```
APPL
	SimpleRoom As=(150,150,Occupied) ;
*

VENT
	SimpleRoom Inf=(0.0225,1) ;
*
```
- `As=(対流 [W],放射 [W],スケジュール)`: 機器の顕熱。`Occupied` の時間帯(7〜22時)に対流 150 W + 放射 150 W を出します。
- `Inf=(風量 [kg/s],スケジュール)`: すきま風。0.0225 kg/s(約 0.5 回/h)を常時(スケジュールの代わりに定数 1)入れます。

### 7.3.3 実行と結果確認

```bash
# リポジトリのルートで実行(Base はカレントディレクトリにある)
./eeslism-go doc/samples/simple_room.txt

# 出力ファイルの確認(入力ファイルの隣にできる)
ls doc/samples/simple_room_*.es
```

正常に終わると、標準出力に読み込んだデータセット(`=== GDAT` など)と計算した日(`1/8 *` など。助走計算の日は `1/1)`)が表示され、終了コードは 0 です。主な出力ファイル:
- `simple_room_rm.es`: 室温・湿度・負荷(時刻別)
- `simple_room_sf.es`: 室内表面温度(時刻別。`*s` を指定したとき)
- `simple_room_wd.es`: 気象データ(時刻別。`*wd` を指定したとき)
- `simple_room_dr.es` / `simple_room_mr.es`: 室の日集計・月集計

この入力では、外気温 -0.3〜12.2 ℃ の1週間に、室温 `SimpleRoom_Tr` は 7.6〜22.3 ℃ で推移します。日射の多い 1/10〜1/12 は昼に 21〜22 ℃ まで上がり、日射の少ない 1/8・1/14 は 8〜13 ℃ 程度にとどまります。

## 7.4 チュートリアル2: 空調付きモデル

次に、チュートリアル1の室に空調を付けます。ここでは仮想空調機 HCLD(能力に上限の無い理想的な冷暖房機)を使い、7〜22 時に室温を 20 ℃ に保つための暖房熱量を求めます。完成した入力は `doc/samples/simple_room_with_ac.txt` です。

### 7.4.1 入力ファイルの拡張

`simple_room.txt` の SCHTB に2行を足し、末尾に SYSCMP・SYSPTH・CONTL を追加します:

```
SCHTB
	%s -v Occupied 700-(1)-2200 ;
	%s -v Tset 700-(20)-2200 ;
	%s -s ACSch 700-(-)-2200 ;
*

...(EXSRF〜VENT はチュートリアル1と同じ)...

SYSCMP
	AC -type HCLD ;
	SimpleRoom -Nin 1 ;
*

SYSPTH
	ACPath -sys A -f A
	> (0.1) SimpleRoom AC >
	;
*

CONTL
	ACPath=ACSch ;
	LOAD -e AC SimpleRoom_Tr=Tset ;
	AC_chmode=HEAT ;
*
```

### 7.4.2 追加部分の解説

#### SCHTB(スケジュール)
- `Tset`: 7〜22 時の設定室温 20 ℃。
- `%s -s ACSch 700-(-)-2200`: 切替スケジュール。7〜22 時が `-`(運転)、それ以外は停止です。

#### SYSCMP(システム構成要素)
```
SYSCMP
	AC -type HCLD ;
	SimpleRoom -Nin 1 ;
*
```
- `AC -type HCLD`: 仮想空調機 `AC`。HCLD はカタログ(EQPCAT)が要りません。
- `SimpleRoom -Nin 1`: 室 `SimpleRoom` をシステムの要素として使い、空気の入口を1つ持たせます。

#### SYSPTH(システム経路)
```
SYSPTH
	ACPath -sys A -f A
	> (0.1) SimpleRoom AC >
	;
*
```
- 空調系(`-sys A`)・空気(`-f A`)の経路 `ACPath`。風量 0.1 kg/s の空気が 室 `SimpleRoom` → 空調機 `AC` の順に流れ、空調機を出た空気が室の入口(`-Nin 1`)から室に戻ります。

#### CONTL(制御)
```
CONTL
	ACPath=ACSch ;
	LOAD -e AC SimpleRoom_Tr=Tset ;
	AC_chmode=HEAT ;
*
```
- `ACPath=ACSch`: 経路を `ACSch` の時間帯だけ運転します。
- `LOAD -e AC SimpleRoom_Tr=Tset`: 空調機 `AC` の能力を、室温 `SimpleRoom_Tr` が `Tset` になるように計算します(負荷計算)。
- `AC_chmode=HEAT`: 暖房だけを行います(冷房だけなら `COOL`)。

### 7.4.3 実行結果

```bash
./eeslism-go doc/samples/simple_room_with_ac.txt
```

空調機の値は `simple_room_with_ac_sc.es`(時刻別)と `simple_room_with_ac_dc.es`(日積算)に出ます。顕熱 `AC_Qs` [W] は正が暖房です。この入力では 1/8〜1/14 の運転時間 112 時間のうち 80 時間で暖房し、最大 3293 W(1/9 7時の運転開始時)、1週間の合計は約 65 kWh です。日ごとには 1/8 が 16.6 kWh、日射の多い 1/10〜1/11 は 4.3〜4.4 kWh です。運転中の室温 `SimpleRoom_Tr` は 20.00 ℃ に保たれ、日射で 20 ℃ を超える時間は暖房が止まります(最高 24.5 ℃)。

夏の冷房を見るには、GDAT の期間を夏に変え(例 `RUN (7/25) 8/1-8/7 ;`・`PRINT 8/1-8/7 *wd ;`)、`Tset` を 26 ℃、`AC_chmode=COOL` にします。このとき `AC_Qs` は負(冷房)になります。

## 7.5 チュートリアル3: 太陽光発電システム

チュートリアル1の室とは別に、南向き・傾斜 30° の太陽電池(4 kW、20 m²)の発電量を計算します。完成した入力は `doc/samples/simple_room_with_pv.txt` です(計算期間は 6/1〜6/7)。

### 7.5.1 PVシステムの追加

EXSRF に太陽電池を置く面を足し、EQPCAT・SYSCMP・SYSPTH を追加します:

```
EXSRF
	...(チュートリアル1と同じ)...
	PVSurf a=0 t=30 ;
*

...

EQPCAT
	PV CrystalSi KHD=0.97 KPD=0.95 KPM=0.94 KPA=0.97 EffInv=0.95 apmax=-0.41 InstallType=A ;
*

SYSCMP
	PVSouth -c CrystalSi -exs PVSurf PVcap=4000 Area=20 ;
*

SYSPTH
*
```

### 7.5.2 解説

- `PVSurf a=0 t=30`: 南向き(方位角 0°)、傾斜角 30° の面。
- EQPCAT の `PV CrystalSi ...`: 太陽電池のカタログ `CrystalSi`。`KHD` 日射量年変動補正係数、`KPD` 経時変化補正係数、`KPM` アレイ負荷整合補正係数、`KPA` アレイ回路補正係数、`EffInv` インバータ効率、`apmax` 最大出力温度係数 [%/℃](小文字で書く)、`InstallType=A` 架台設置型です。
- SYSCMP の `PVSouth -c CrystalSi -exs PVSurf PVcap=4000 Area=20`: カタログ `CrystalSi` の太陽電池 `PVSouth` を面 `PVSurf` に置き、容量 4000 W、面積 20 m² とします。
- 太陽電池は室や配管とつながないので、SYSPTH は空です(データセット名と `*` だけ)。

### 7.5.3 実行結果

結果は `simple_room_with_pv_sc.es` に `PVSouth_TPV`(太陽電池温度 [℃])・`PVSouth_I`(アレイ面の日射量 [W])・`PVSouth_P`(発電量 [W])・`PVSouth_Eff`(変換効率)として出ます。この入力では発電量の最大は 1234 W(6/3 12時)、1日の発電量は 5.3〜9.4 kWh、7日間で約 54 kWh です。

## 7.6 チュートリアル4: PCM(潜熱蓄熱材)

チュートリアル1の室の外壁の室内側に、PCM を含浸させたせっこうボードを張ります。完成した入力は `doc/samples/simple_room_with_pcm.txt` です(計算期間は 5/8〜5/14、冷暖房なし)。

### 7.6.1 PCMの定義

```
PCM
	PCM24	Ql=170500000
		Condl=0.25
		Conds=0.25
		Crol=1364000
		Cros=1364000
		Ts=22
		Tl=25
		-iterate
		DivTemp=10
		;
*
```

- `Ql`: 潜熱量 [J/m³]、`Condl`・`Conds`: 液相・固相の熱伝導率 [W/(m·K)]、`Crol`・`Cros`: 液相・固相の容積比熱 [J/(m³·K)]。
- `Ts`・`Tl`: 融解が始まる温度・凝固が始まる温度 [℃]。この PCM は 22〜25 ℃ で相変化します。
- `-iterate`: 収束計算をします。`DivTemp`: 比熱の数値積分の温度分割数。

### 7.6.2 PCM入り壁体

```
WALL
	-E:ExtWall GPB(PCM24_0.5)-12 GPB-12 G16-100 RC-150 ;
	...
*
```

- `GPB(PCM24_0.5)-12` は「せっこうボード 12 mm に PCM `PCM24` を体積含有率 0.5 で含浸させた層」です。外壁の層は室内側から並べるので、これが室内側の表面になります。

### 7.6.3 実行結果

PCM 層を普通のせっこうボード(`GPB-12`)に替えた入力と比べると、PCM の効果が分かります。この期間(外気温 14.4〜27.3 ℃)の室温 `SimpleRoom_Tr` は次のとおりです:

| | 室温の範囲 | 1日の振れ幅 |
|---|---|---|
| PCM なし | 18.2〜29.0 ℃ | 4.2〜7.5 ℃ |
| PCM あり | 21.9〜25.5 ℃ | 1.9〜2.8 ℃ |

昼に PCM が融けて熱をため、夜に凝固して熱を出すので、室温が相変化温度(22〜25 ℃)の付近に保たれます。

## 7.7 標準プランの解析

付属の標準プランサンプルを使用してみましょう。

### 7.7.1 標準プランの実行

```bash
# 標準プランの実行
./eeslism-go samples/standard-plan-no-hcap-PCM-CM-fsolm.txt

# 実行時間の測定
time ./eeslism-go samples/standard-plan-no-hcap-PCM-CM-fsolm.txt
```

### 7.7.2 標準プランの特徴

- **建物**: 19室の戸建住宅
- **計算期間**: 1ヶ月助走期間 + 12ヶ月本計算
- **時間間隔**: 30分間隔
- **機能**: PCM、空調システム、太陽熱利用

### 7.7.3 出力ファイルの解析

主要な出力ファイル:
- `*_rm.es`: 室温・湿度・負荷
- `*_sf.es`: 表面温度
- `*_mr.es`: 月集計(室)
- `*_mt.es`: 月・時刻別のエネルギー消費量

## 7.8 結果の可視化

### 7.8.1 データの抽出

出力ファイルはテキスト形式です。`_rm.es` などの時刻別ファイルは、見出しの後の `#` の行の次に欄名の並びがあり、その後に「時刻の行(月 日 時)」と「値の行」が交互に続き、`-999` の行で終わります。室温(1列目の値)を時刻と並べて取り出す例:

```bash
awk '/^#$/{getline; f=1; next} f && /^-999/{exit} f {d=$0; getline; split($0,v," "); print d, v[1]}' doc/samples/simple_room_rm.es | head -24
```

Go から使う場合は `eeslism.ReadES` で .es を表として読めます([6. Go言語版特有の機能](./6_go_features.md) 参照)。

### 7.8.2 グラフ化の例

Python を使用した例:

```python
import matplotlib.pyplot as plt

def read_es(path, column):
    lines = open(path, encoding='utf-8').read().split('\n')
    i = lines.index('#')                     # この次の行が欄名の並び
    names = lines[i + 1].split()[0::3]       # 欄名・種別・書式の3つ組から欄名だけ
    col = names.index(column)
    values = []
    j = i + 2
    while not lines[j].startswith('-999'):   # 時刻の行と値の行が交互に続き、-999 で終わる
        values.append(float(lines[j + 1].split()[col]))
        j += 2
    return values

tr = read_es('doc/samples/simple_room_rm.es', 'SimpleRoom_Tr')

plt.figure(figsize=(12, 6))
plt.plot(range(1, len(tr) + 1), tr)
plt.title('Room Temperature (SimpleRoom)')
plt.xlabel('Time (hours from 1/8 0:00)')
plt.ylabel('Temperature (°C)')
plt.grid(True)
plt.show()
```

この読み方は、欄名が1行に収まる `_rm.es` 向けです(機器の `_sc.es` は欄名が複数行に分かれることがあります)。

## 7.9 よくある問題と解決方法

エラーのときは、標準出力に `xxx <関数名> xxx 内容` の形のメッセージが出て、0 以外の終了コードで終わります。詳しくは [8. トラブルシューティング](./8_troubleshooting.md) を参照してください。

### 7.9.1 実行エラー

#### 基礎データ・気象データが見つからない
```
xxx <Eeinput> xxx dayweek.efl
Press Hit Return Key .......
```
または
```
xxx <eeflopen> xxx tokyo_3column_SI.has
Press Hit Return Key .......
```
**解決方法**: `--efl` で `Base` のディレクトリを正しく指定します(既定はカレントディレクトリの `Base`)。
```bash
./eeslism-go input.txt --efl /path/to/eeslism-go/Base
```

#### 材料・窓などの名前の誤り
```
xxx <Walli> xxx Material not found: XYZ
```
```
xxx <Roomdata> xxx Room=SimpleRoom <window> PairGlas
```
**解決方法**: `xxx <...> xxx` の後ろに出ている名前を、`Base/wbmlist.efl` の材料コードや WINDOW で定義した名前と見比べます。

### 7.9.2 計算が収束しない

#### 収束しない場合
```
収束しませんでした。 MAX=5
```
**解決方法**:
- 最大収束計算回数を増やす(GDAT の RUN に `MaxIterate=20` などを書く。既定は 5)
- 時間間隔を小さくする(RUN に `dTime=1800` など)

### 7.9.3 メモリ不足

#### 大規模モデルでのメモリ不足
**解決方法**:
- 計算期間を短くする
- 出力項目を減らす
- 時間間隔を大きくする

## 7.10 次のステップ

### 7.10.1 応用例

1. **複数室モデル**: 住宅全体のモデル化
2. **設備システム**: 太陽熱集熱、蓄熱槽の組み合わせ
3. **制御システム**: 複雑な制御ロジックの実装
4. **パラメータスタディ**: 断熱性能の影響分析

### 7.10.2 参考資料

- [入力データ形式詳細](../format/README.md)
- [機器仕様一覧](../format/EQPCAT.md)
- [Go言語版特有機能](./6_go_features.md)

### 7.10.3 コミュニティ

- GitHub リポジトリ: https://github.com/archlabjp/eeslism-go
- 問題報告: GitHub Issues
- 機能要求: GitHub Discussions

## 7.11 練習問題

### 問題1: 基本モデルの作成
2室（リビング・寝室）の住宅モデルを作成し、各室の温度変化を比較してください。

### 問題2: 断熱性能の比較
断熱材厚さを50mm、100mm、150mmで変更し、暖房負荷の違いを分析してください。

### 問題3: 太陽光発電の効果
太陽光発電システムありとなしで、年間の電力収支を比較してください。

### 問題4: PCMの効果
PCM入り壁体と通常壁体で、夏季の室温変動を比較してください。

これらの練習問題を通じて、EESLISM Go版の様々な機能を習得できます。