# CONTL（制御データ）

## 概要
CONTL（Control）は、システム経路・機器の運転と停止、弁の開度、冷暖房モードの切替、負荷計算（設定値を維持するための熱量の計算）を指定するデータセットです。指定は無条件、または室温・水温・気象値などの検出値による条件付きで行えます。

一次資料は C 版マニュアル 2.7 節（[doc/2_7.md](../doc/2_7.md)）です。本書は C 版マニュアルの書式を、Go 版のパーサ（`eeslism/escntldat.go`、`eeslism/escntllb_s.go`）が実際に受け付ける形に合わせて説明します。

**重要**: 経路は CONTL で `ON` が指定されたときだけ運転されます。毎時刻、全ての経路・機器はいったん停止（OFF）に戻されてから CONTL が評価されるため、`ON` の指定が一つもない経路は計算期間を通して停止したままです。

## データ形式
```
CONTL
    ! 無条件設定
    swkyname=ON | OFF | 切替スケジュール名 ;            経路・機器の運転/停止
    valvname=定数 | 設定値スケジュール名 ;              弁の開度
    elmname_chmode=HEAT | COOL | 切替スケジュール名 ;   運転モードの切替

    ! 条件付き設定
    if (条件式) [AND (条件式) [AND (条件式)]] [OR (条件式)] 設定式 ;

    ! 負荷計算の指定
    LOAD[:hctype] [-e elmname] ldsname=定数 | 設定値スケジュール名 ;

    ! 温調弁
    TVALV vtname [-init 定数|スケジュール名] -Tout 定数|スケジュール名 ;

    ! スケジュール定義（%s, %sn）を CONTL の中に書くこともできる
    %s -v スケジュール名 ... ;
    ... 繰り返し
*
```

`;` までが 1 つの制御指定（エントリ）です。`*` で CONTL を終了します。

## パラメータ説明

| パラメータ | 説明 | 設定値 | 参照 |
|:---|:---|:---|:---|
| swkyname | 運転/停止を指定する対象 | `経路名`、`経路名_control`、`要素名`、`要素名_control` | [SYSPTH](SYSPTH.md), [SYSCMP](SYSCMP.md) |
| valvname | 弁（`-type V` / `-type VT` の要素）の名前。値は流量比率 Vr（0〜1.0） | `弁名` または `弁名_value` | [SYSCMP](SYSCMP.md) |
| elmname_chmode | 冷暖房モードを切り替える機器。ヒートポンプ（REFA）、仮想空調機（HCLOAD）、ルームエアコン（RMAC）、VAV ユニットが対象 | `要素名_chmode` | |
| 条件式 | `if`・`AND`・`OR` の後の括弧内に書く比較式 | `(x1[-x2] 比較演算子 右辺)` | 本書「条件式の書式」 |
| LOAD[:hctype] | 直後の設定式 1 つを負荷計算の指定にする | `LOAD`、`LOAD:H`、`LOAD:C`、`LOAD:切替スケジュール名` | 本書「負荷計算の指定」 |
| -e elmname | 負荷計算を行う機器（制御対象要素）。省略時は ldsname の要素自身 | 要素名 | |
| ldsname | 制御目標値 | 表「ldsname（LOAD の目標値）」 | |
| TVALV | 温調弁（2 つの弁を組にした混合弁）の出口温度制御 | 弁名・初期開度・混合後温度 | 本書「温調弁」 |

スケジュール名は [SCHTB](SCHTB.md) / [SCHNM](SCHNM.md)、または CONTL 内の `%s`・`%sn` で定義したものを使います。切替スケジュール（`-s`）は `-` が ON、`x` が OFF、冷暖房モード用は `H`・`C` を値に持ちます。設定値スケジュール（`-v`）は数値です。

## 字句上の規則

パーサは空白区切りのトークン単位で読み込みます。次の規則を守らないと、その指定は解釈されず `xxx <Contrldata> xxx ...` などのエラーが標準出力に表示されます（計算自体は続行されます）。

- **設定式の `=` の前後に空白を入れない**。`HeatingPath=ON` は正しく、`HeatingPath = ON` は解釈できません。パーサは `=` を含むトークンを `=` の位置で左辺と右辺に分けます。
- **`if` と `(` の間に空白を入れる**。`if (Ta > 5.0)` は正しく、`if(Ta > 5.0)` は解釈できません（`AND`、`OR` も同様）。
- **条件式の比較演算子の前後に空白を入れる**。`(Ta > 5.0)` は正しく、`(Ta>5.0)` は比較演算子を認識できず、条件は常に不成立になります。括弧の内側の空白（`( Ta > 5.0 )`）は有っても無くても構いません。
- **1 エントリ（`;` まで）に書ける設定式は 1 つ**。複数書くと最後の設定式だけが有効になります（C 版と同じ）。複数の対象を制御するときは同じ条件のエントリを複数書きます。
- **`LOAD` は直後の設定式 1 つにだけ効く**。`LOAD` で始まるトークンは前方一致で認識されます。`-e` は `LOAD` の後に書きます（`LOAD` を読んだ時点で `-e` の指定は解除されます）。
- エントリは複数行にまたがって書けます。`!` 以降はコメントです（`!=` は比較演算子として扱われます）。

## 条件式の書式

```
if (x1[-x2] 比較演算子 右辺)
```

- `x1`、`x2` は検出値の名前（表「検出値（valkyname）」）、またはスケジュール名です。定数は書けません。
- `x1-x2` は x1 と x2 の差を意味します。左辺のトークンは最初の `-` の位置で分割されるため、名前に `-` を含む要素は使えません。また `x1-x2` は数値（温度・湿度など）どうしでのみ有効です。
- 右辺は定数、数値の検出値、スケジュール名のいずれかです。左辺が ON/OFF などの切替値の場合は、右辺に `ON`・`OFF`・`HEAT`・`COOL`・切替スケジュール名・`'X'`（引用符で囲んだ 1 文字）を書けます。
- 室・機器の検出値は 1 時間ステップ前の値、気象値は現在の値です。

### 比較演算子
| 演算子 | 意味 | 例 |
|:---|:---|:---|
| `>` | より大きい | `if (Office_Tr > 26.0)` |
| `>=` | 以上 | `if (Ta >= 15.0)` |
| `<` | より小さい | `if (Bedroom_Tr < 20.0)` |
| `<=` | 以下 | `if (Tank_Ts_t <= 60.0)` |
| `==` | 等しい | `if (HeatPump_chmode == HEAT)` |
| `!=` | 等しくない | `if (StorageHeater_control != ON)` |

ON/OFF・HEAT/COOL などの切替値の比較は `==` と `!=` だけが有効です。

### 複合条件
`if` の後に `AND` を 2 つまで、`OR` を 1 つまで続けられます。評価は次のとおりです。

```
if (A) AND (B) AND (C) OR (D)   →   (A かつ B かつ C) または D
```

`AND` を 3 つ以上書くと 3 つ目以降が 2 つ目を上書きし、`OR` を 2 つ以上書くと最後の 1 つだけが残ります。

## 設定式の右辺

| 左辺の種類 | 書ける右辺 |
|:---|:---|
| 運転/停止（swkyname）、運転モード（_chmode） | `ON`、`OFF`、`HEAT`、`COOL`、切替スケジュール名、`'X'`（1 文字） |
| 弁の開度（valvname）、LOAD の目標値（ldsname） | 定数、設定値スケジュール名、数値の検出値 |

左辺と右辺の型（数値／切替値）が一致しない場合は入力エラーになり、計算は始まりません。右辺の定数は数として正しく書いてください（`1.2.3` や空の右辺は入力エラーです）。

## 左辺（代入先）の制限 — C 版との相違

Go 版では、設定式の左辺（代入先）に書けるのは制御用の設定値・状態だけです。

| 書ける左辺 | 例 |
|:---|:---|
| 経路・区間経路の運転/停止 | `HeatingPath=ON`、`HeatingPath_control=OFF` |
| 機器の運転/停止 | `Boiler=OFF`、`Boiler_control=OFF` |
| 運転モードの切替 | `RoomAC_chmode=COOL` |
| 弁の開度 | `Damper=0.8`、`Damper_value=0.8` |
| 負荷計算の目標値（`LOAD` の直後） | `LOAD -e RoomAC TestRoom_Tr=26.0` |

スケジュール名、気象値（`Ta`、`xa` など）、傾斜面日射（`south_Iw` など）、室温・槽内水温・機器出口状態などの計算状態量を左辺に書くと、モデル構築時にエラーになります。たとえば `Ta=20.0` や `Trset=26.0`（Trset はスケジュール名）、`LOAD` を付けない `TestRoom_Tr=26.0` はエラーです。室温などを設定値にしたいときは `LOAD` を使います。

C 版はこれらの名前も左辺として受け付け、毎時刻その変数を上書きしていました。気象値や計算中の状態量を書き換えると計算結果が意図せず変わるため、Go 版では意図的に禁止しています。条件式と右辺で参照できる名前は C 版と同じです。

## 負荷計算の指定（LOAD）

```
LOAD[:hctype] [-e elmname] ldsname=定数 | 設定値スケジュール名 ;
```

ldsname で指定した制御目標値を、定数またはスケジュールの設定値に維持するための熱量を求めます。

- `hctype` は冷房負荷のみ・暖房負荷のみを計算するときに指定します。`H`：暖房のみ（冷房負荷が発生したときは機器停止）、`C`：冷房のみ、`切替スケジュール名`：H または C を値に持つスケジュール。省略すると冷暖房の両方を計算します。
- `-e elmname` は負荷を処理する機器です。室温をルームエアコンで制御する場合のように、目標値の要素（室）と負荷を処理する機器が異なるときに指定します。省略すると、ldsname の要素自身が負荷計算を行います（例: `LOAD Boiler_Tout=80` はボイラー自身が出口温度 80℃ を維持）。
- 負荷計算の指定とは別に、その機器を含む経路を `ON` にする指定が必要です。

### ldsname（LOAD の目標値）

| 要素 | 名前 | 内容 |
|:---|:---|:---|
| 室 | `室名_Tr` | 室温 [℃] |
| | `室名_Tot` | 作用温度（室温と平均表面温度の平均）[℃] |
| | `室名_RH` | 相対湿度 [%] |
| | `室名_xr` | 絶対湿度 [kg/kg] |
| | `室名_Tdp` | 露点温度 [℃] |
| | `室名_部位名_Ts` | 部位の表面温度 [℃] |
| ボイラー（BOI） | `要素名_Tout` | 出口水温 [℃] |
| ヒートポンプ（REFA） | `要素名_Tout` | 出口温度 [℃] |
| 仮想空調機（HCLOAD）、ルームエアコン（RMAC/RMACD） | `要素名_Tout` | 出口空気温度 [℃] |
| | `要素名_xout` | 出口絶対湿度 [kg/kg] |
| 配管・ダクト（PIPE/DUCT） | `要素名_Tout` | 出口温度 [℃] |
| | `要素名_xout` | 出口絶対湿度 [kg/kg]（ダクトのみ） |
| 放射パネル（RDPANEL） | `要素名_Tout` | 出口温度 [℃] |

C 版マニュアル表 2.7.1 の「一般機器」の `_Twout`・`_Taout`・`_xaout` は LOAD の目標値としては解釈されません。気象値・傾斜面日射も目標値にはできません（検出値専用）。

## 温調弁（TVALV）

```
TVALV vtname [-init 定数|スケジュール名] -Tout 定数|スケジュール名 ;
```

SYSCMP で `-type VT` として組にした 2 つの弁のうち一方の名前を `vtname` に書きます。`-init` は初回計算で使う vtname の開度（0〜1.0）、`-Tout` は混合後の目標温度です。混合前の温度と混合後の温度を検出して、混合後の温度が目標値になるように開度を決めます。

- 書けるのは `-init` と `-Tout` だけです。C 版マニュアルの概要にある `-in`（各弁入口の検出温度）や `-out` などのほかの語は入力エラーになります（C 版は無視します）。混合前の温度は SYSPTH の経路から決まります。
- `-init` を省略すると初期開度は 1.0 です。
- `-Tout` は省略できません。省略すると計算開始時に異常終了します（C 版も同じ）。
- 文の終わりの `;` を省略すると入力エラーです（CONTL の `*` の直前でも同じ。C 版は落ちます）。

## 使用例

以下の例はいずれも `tests/comparison/testdata/` の入力をもとにしており、CONTL 部分がエラーなく解釈されることを確認しています。

### 例1: 温水ボイラーの運転時間と出口温度
**構成**: ボイラー 1 台の温水経路（`tests/comparison/testdata/L2_equipment/boiler_heating/boiler_heating.txt`）

```
SYSCMP
    Boiler -c testboi ;
*
SYSPTH
    HeatingPath -sys A -f W
        > (0.05) Boiler > ;
*
CONTL
    ! 6:00〜22:00 に経路を運転
    HeatingPath=HeatingSchedule ;

    ! ボイラー出口温度を 45℃ に維持
    LOAD -e Boiler Boiler_Tout=45 ;

    ! 外気温が 15℃ 以上なら停止（後に書いた指定が優先）
    if (Ta >= 15.0) HeatingPath=OFF ;

    %s -s HeatingSchedule 600-(-)-2200 ;
*
```

**説明**:
- `HeatingSchedule` は切替スケジュールで、`-` の時間帯だけ経路が ON になります。
- `LOAD -e Boiler Boiler_Tout=45` は `LOAD Boiler_Tout=45` と同じ意味です（目標値の要素と負荷を処理する機器が同じため）。
- CONTL は記述順に評価され、後のエントリが前のエントリの設定を上書きします。外気温による停止を運転スケジュールより後に書いています。

### 例2: ルームエアコンによる室温・湿度制御と冷暖房切替
**構成**: 標準住宅の年間計算（`tests/comparison/testdata/L4_annual/standard_house/annual_test.txt` の抜粋）

```
CONTL
    ! 換気経路は常時運転
    LD2KVent=ON ;
    WholeVentSys1F=ON ;

    ! 空調経路の運転/停止
    LDAC=OFF ;

    ! ルームエアコン RMACLD で居間 LD の室温・湿度を制御
    LOAD -e RMACLD LD_Tr=Trset ;
    LOAD -e RMACLD LD_RH=RHset ;

    ! 季節で冷暖房モードを切り替え
    RMACLD_chmode=ACMode ;

    %s -v TrsetI ;                          ! 中間期：設定なし（自然室温）
    %s -v TrsetH 001-(20)-2400 ;            ! 暖房期：20℃
    %s -v TrsetC 001-(27)-2400 ;            ! 冷房期：27℃
    %sn -v Trset TrsetH:Winter TrsetC:Summer TrsetI:Inter ;
    %s -v RHsetH ;
    %s -v RHsetC 001-(60)-2400 ;
    %sn -v RHset RHsetH:Winter RHsetC:Summer RHsetH:Inter ;
    %s -s ACOFF ;
    %s -s Cool 001-(C)-2400 ;
    %s -s Heat 001-(H)-2400 ;
    %sn -s ACMode Cool:Summer Heat:Winter ACOFF:Inter ;
*
```

**説明**:
- 室温の目標値は室 `LD`、負荷を処理するのはルームエアコン `RMACLD` なので `-e RMACLD` を指定します。
- 設定値スケジュールに値の無い時間帯（中間期の `TrsetI`）は負荷計算を行わず、自然室温になります。
- `RMACLD_chmode` の右辺 `ACMode` は `H`・`C` を値に持つ切替スケジュールです。季節（Winter、Summer、Inter）は SCHTB の `%s -ssn` で定義します。

### 例3: VAV ユニットによる室温制御
**構成**: 仮想空調機 RoomAC と VAV ユニット（`tests/comparison/testdata/L2_equipment/vav/vav_test.txt`）

```
CONTL
    ACPath=ON ;

    ! 空調機の吹出し温度を 35℃ に設定
    LOAD -e RoomAC RoomAC_Tout=Toutset ;

    ! VAV ユニットの風量で作用温度を 22℃ に維持（暖房のみ）
    LOAD:H -e VAVUnit TestRoom_Tot=Trset ;

    VAVUnit_chmode=HEAT ;
    RoomAC_chmode=HEAT ;

    %s -v Toutset 000-(35.0)-2400 ;
    %s -v Trset 000-(22.0)-2400 ;
*
```

### 例4: 太陽熱集熱の差温制御と蓄熱槽の過熱防止
**構成**: 集熱器 Collector と 5 分割の蓄熱槽 Tank（`tests/comparison/testdata/L2_equipment/storage_tank/stankvptr_test.txt` と `solar_collector/collvptr_test.txt` を組み合わせたもの）

```
SYSCMP
    Collector -c SolarCollector -exs CollSurf ;
    Tank -c testtank -env Ta -Tinit 20 ;
*
SYSPTH
    SolarLoop -sys A -f W
        > (0.05) Collector Tank[C] > ;
    DischargePath -sys B -f W
        > (0.05) Tank[D] > ;
*
CONTL
    ! 差温サーモ：集熱器相当外気温度と槽最下部水温の差が 15℃ を超えたら集熱
    if (Collector_Te-Tank_Ts_b > 15.0) SolarLoop=ON ;

    ! 槽最上部が 90℃ を超えたら集熱停止
    if (Tank_Ts_t > 90.0) SolarLoop=OFF ;

    DischargePath=DischargeSchedule ;
    %s -s DischargeSchedule 700-(-)-2200 ;
*
```

### 例5: 複合条件による運転判定
**構成**: 例1 と同じボイラーの温水経路と室 TestRoom

```
CONTL
    ! 室温 20℃ 未満かつ外気温 10℃ 未満、または室温 15℃ 未満のときに運転
    if (TestRoom_Tr < 20.0) AND (Ta < 10.0)
        OR (TestRoom_Tr < 15.0)
        HeatingPath=ON ;
    LOAD -e Boiler Boiler_Tout=45 ;
*
```

### 例6: 弁による流量調整と温調弁
**構成**: 2 方弁 Damper を含む空気経路（`tests/comparison/testdata/L2_equipment/valv/valv_single_test.txt`）

```
CONTL
    HeatPath=HeatSched ;
    LOAD:H Boiler_Tout=60 ;

    ! 弁の流量比率をスケジュールで指定
    Damper=Damper_X ;

    ! 室温が 24℃ を超えたら流量比率を 0.3 に絞る
    if (TestRoom_Tr > 24.0) Damper=0.3 ;

    %s -s HeatSched 800-(-)-2000 ;
    %s -v Damper_X 000-(0.8)-2400 ;
*
```

給湯の温調弁（`tests/comparison/testdata/L2_equipment/valv/valv_test.txt`）:

```
CONTL
    DHWPath=ON ;
    ! HotValv の初期開度 0.5、混合後の温度を Tdhw（40℃）に制御
    TVALV HotValv -init 0.5 -Tout Tdhw ;
    LOAD:H Boiler_Tout=Tbo ;
    %s -v Tdhw 000-(40.0)-2400 ;
    %s -v Tbo  000-(60.0)-2400 ;
*
```

## 制御の優先順位

CONTL は毎時刻、記述順に評価されます。同じ対象に複数のエントリが設定を書き込むと、**後に書いたエントリが優先**されます。

1. 通常運転（スケジュールによる運転/停止）を先に書く
2. 条件による上書き（外気条件による停止など）を後に書く
3. 安全のための停止（過熱防止など）を最後に書く

## 検出値（valkyname）

条件式の `x1`・`x2`・右辺、および設定式の右辺で参照できる名前です。名前は `_` で区切って解釈されます（`要素名_項目名`）。

#### 気象データ

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `Ta` | 外気温度 | ℃ |
| `xa` | 外気絶対湿度 | kg/kg |
| `RHa` | 外気相対湿度 | % |
| `ha` | 外気エンタルピ | J/kg |
| `Twsup` | 給水温度 | ℃ |
| `Ihol` | 水平面全天日射量 | W/m² |

#### 傾斜面日射

EXSRF で定義した外表面の名前（例: `south`）を使います。

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `外表面名_Idre` | 傾斜面入射直達日射量 | W/m² |
| `外表面名_Idf` | 傾斜面入射拡散日射量 | W/m² |
| `外表面名_Iw` | 傾斜面入射全日射量 | W/m² |

傾斜面の相当外気温度（`_Te`）は参照できません。集熱器の相当外気温度は `集熱器名_Te`、室の部位の相当外気温度は `室名_部位名_Te` を使います。

#### 室 (ROOM)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `室名_Tr` | 室温 | ℃ |
| `室名_xr` | 室内絶対湿度 | kg/kg |
| `室名_RH` | 室内相対湿度 | % |
| `室名_Tot` | 作用温度 | ℃ |
| `室名_Tsav` | 平均表面温度 | ℃ |
| `室名_PMV` | PMV | - |
| `室名_hr` | 室空気のエンタルピ | J/kg |
| `室名_部位名_Ts` | 部位の表面温度 | ℃ |
| `室名_部位名_Tmrt` | 部位の平均放射温度 | ℃ |
| `室名_部位名_Te` | 部位の相当外気温度 | ℃ |

露点温度 `室名_Tdp` は LOAD の目標値専用で、検出値としては参照できません。放射パネルの表面温度は、パネルを設置した部位の `室名_部位名_Ts` で参照します（例: `LivingRoom_FloorPanel_Ts`）。

#### 配管・ダクト (PIPE/DUCT)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `要素名_Tout` | 出口温度 | ℃ |
| `要素名_hout` | 出口エンタルピ | J/kg |
| `要素名_xout` | 出口絶対湿度 | kg/kg |
| `要素名_RHout` | 出口相対湿度 | % |

#### 蓄熱槽 (STANK)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `要素名_Ts_t` | 最上部の槽内水温 | ℃ |
| `要素名_Ts_b` | 最下部の槽内水温 | ℃ |
| `要素名_Ts_n` | 上から n 番目（0 始まり）の槽内水温 | ℃ |

C 版マニュアルは n を 1〜N と記載していますが、実装（C 版・Go 版とも）は 0〜N-1 です。

#### 太陽熱集熱器 (COLL)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `要素名_Te` | 集熱器相当外気温度 | ℃ |
| `要素名_Tcb` | 集熱板温度 | ℃ |

#### 電気蓄熱暖房器 (STHEAT)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `要素名_Ts` | 蓄熱材温度 | ℃ |
| `要素名_control` | 運転状態 | ON/OFF |

#### デシカント空調機 (DESICCANT)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `要素名_Ts` | デシカント材温度 | ℃ |
| `要素名_xs` | デシカント材絶対湿度 | kg/kg |
| `要素名_RH` | デシカント材相対湿度 | % |

#### 放射パネル (RDPANEL)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `要素名_Te` | 集熱型パネルの相当外気温度（集熱型壁体のみ） | ℃ |

#### 弁 (VALV/TVALV)

| 変数名 | 説明 | 単位 |
|:-------|:-----|:-----|
| `要素名` または `要素名_value` | 流量比率（開度） | 0.0〜1.0 |

#### 機器の出口状態（汎用）

上記以外の機器でも、出口の流体種別に応じて次の名前を使えます。

| 変数名 | 説明 | 適用流体 |
|:-------|:-----|:---------|
| `要素名_Taout` | 出口空気温度 | 空気 |
| `要素名_xout` | 出口空気絶対湿度 | 空気 |
| `要素名_Twout` | 出口水温 | 水 |

C 版マニュアル表 2.7.1 の `_xaout` は、実装（C 版・Go 版とも）では `_xout` です。

#### 運転状態・運転モード

| 変数名 | 説明 | 値 |
|:-------|:-----|:---|
| `経路名`、`経路名_control` | 経路の運転状態 | ON/OFF |
| `要素名`、`要素名_control` | 機器の運転状態 | ON/OFF |
| `要素名_chmode` | 運転モード（REFA、HCLOAD、RMAC、VAV） | HEAT/COOL |

**使用例**（`tests/comparison/testdata/L2_equipment/heat_pump/refaswptr_test.txt`）:
```
CONTL
    HeatingPath=HeatingSchedule ;
    LOAD -e HeatPump HeatPump_Tout=45 ;
    %s -s HeatingSchedule 100-(-)-600 ;
    ! ヒートポンプが暖房モードなら経路を運転
    if (HeatPump_chmode == HEAT) HeatingPath=ON ;
*
```

#### スケジュール
スケジュール名（設定値・切替とも）は、その時刻のスケジュール値として参照できます。

## デバッグとテスト

### 入力エラーの確認
CONTL の解釈に失敗すると入力エラーになり、計算は始まりません（C 版はその指定を無視して計算を続けます）。標準出力の最後に次のような行が出ます。

```
xxx <Contrldata> xxx HeatingPath: CONTL に書けない語です(…)      ← `HeatingPath = ON`（= の前後に空白）

xxx <kynameptr> xxx SetTemp_Cooling                                ← 存在しない名前
xxx <ctlvptr> xxx SetTemp_Cooling
xxx <Contrldata> xxx  SetTemp_Cooling = 26.0: 設定式の名前が解決できません

xxx <kynameptr> xxx Ta>5.0                                         ← `if (Ta>5.0)`（比較演算子の前後に空白なし）
xxx <ctlvptr> xxx Ta>5.0
xxx <ctifdecode> xxx Ta>5.0: 条件式の左辺 Ta>5.0 の名前が解決できません
```

`<Contrldata>` は設定式・語を解釈できなかったこと、`<kynameptr>`・`<ctlvptr>` は名前の解決に失敗したこと（要素名・経路名・項目名の誤り）、`<ctifdecode>` は条件式（左辺・比較演算子・右辺）を解釈できなかったこと、`<ctlrgtptr>` は右辺を解釈できなかったことを示します。

### 制御ロジックの検証
1. **条件の網羅性**: すべての運転状況をカバー
2. **論理の整合性**: 同じ対象への指定は後に書いたものが優先されることを踏まえ、矛盾する制御を排除
3. **境界条件**: 設定値近傍での動作確認

## 出力データ

制御の結果は、各機器・経路の出力（運転状態、負荷、出口温度など）に反映されます。CONTL 自体に専用の出力はありません。

## 関連データセット

- [SYSPTH](SYSPTH.md): システム経路の定義
- [SYSCMP](SYSCMP.md): システム機器の定義
- [SCHNM](SCHNM.md): スケジュール名の定義
- [SCHTB](SCHTB.md): スケジュール表の定義
- [ROOM](ROOM.md): 室の定義
- [EXSRF](EXSRF.md): 外表面の定義
