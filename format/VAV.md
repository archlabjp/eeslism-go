# VAV（Variable Air Volume：変風量ユニット）

## 概要
VAV（Variable Air Volume：変風量ユニット）は、空調システムにおいて室内の熱負荷変動に応じて給気風量を制御することで、快適性と省エネルギー性を両立させる機器です。EESLISM Go版では、空気系統の VAV、水系統の変水量ユニット VWV、屋根一体型空気集熱器用の OMVAV（`OAVAV` とも書ける）をサポートしています。

## データ形式

### 機器仕様（EQPCAT）

#### VAV（空気）・VWV（温水・冷水）
```
EQPCAT
    VAV <カタログ名> Gmin=<最小風量> Gmax=<最大風量> ;
    VWV <カタログ名> Gmin=<最小流量> Gmax=<最大流量> [ dTset=<設定温度差> ] ;
*
```

VAV と VWV の区別は、タイプ文字ではなく先頭のキーワード（`VAV` / `VWV`）で行います。

#### 屋根一体型空気集熱器用 OMVAV
```
EQPCAT
    OMVAV <カタログ名> Gmin=<最小風量> Gmax=<最大風量> ;
*
```

### システム構成要素（SYSCMP）

#### VAV
```
SYSCMP
    <機器名> -c <カタログ名> ;
*
```

#### VWV
```
SYSCMP
    <機器名> -c <カタログ名> -hcc <冷温水コイル名> ;
    <機器名> -c <カタログ名> -pfloor <放射パネル名> ;
*
```

#### OMVAV
```
SYSCMP
    <機器名> -c <カタログ名> -control <集熱器名1>[-<集熱器名2>-...] ;
*
```

## パラメータ説明

### VAV / VWV

| パラメータ | 単位 | 説明 |
|------------|------|------|
| カタログ名 | - | VAV / VWV ユニットの識別名 |
| Gmin | kg/s | 最小風量（VWV は最小流量） |
| Gmax | kg/s | 最大風量（VWV は最大流量） |
| dTset | ℃ | VWV の設定温度差。`-pfloor` のときと、`-hcc` に HCLDW を指定したときに使う |
| -hcc | - | VWV の制御対象。冷温水コイル（HCC）または仮想空調機（HCLDW）の機器名 |
| -pfloor | - | VWV の制御対象。放射パネル（床暖房等）の名前 |

### OMVAV

| パラメータ | 単位 | 説明 |
|------------|------|------|
| カタログ名 | - | OMVAVユニットの識別名 |
| Gmin | kg/s | 最小風量 |
| Gmax | kg/s | 最大風量 |
| -control | - | 制御対象の集熱器（建材一体型空気集熱器）の名前。直列接続のときは外気入口側から順に `-` でつなぐ |

## 使用例

### VAV（変風量制御）
```
EQPCAT
    VAV vavcat Gmin=0.01 Gmax=0.3 ;
*

SYSCMP
    VAVUnit -c vavcat ;
*

SYSPTH
    ACPath -sys A -f A
        > RoomAC VAVUnit TestRoom > ;
*

CONTL
    LOAD:H -e VAVUnit TestRoom_Tot=22 ;
    VAVUnit_chmode=HEAT ;
*
```

### VWV（変水量制御）
```
EQPCAT
    VWV vwvcat Gmin=0.01 Gmax=0.3 dTset=5 ;
*

SYSCMP
    VWVUnit -c vwvcat -hcc Coil ;
*
```

### OMVAV（集熱屋根用）
```
EQPCAT
    OMVAV omvavcat Gmin=0.05 Gmax=0.3 ;
*

SYSCMP
    OMController -c omvavcat -control SolarPanel ;
*

SYSPTH
    SolarPath -sys A -f A
        > _OA SolarPanel OMController SupplyFan TestRoom > ;
*

CONTL
    LOAD -e OMController SolarPanel_Tout=55 ;
*
```

## 制御方法

### VAVの制御モード
- **冷房モード**: 室温が設定温度より高い場合に風量を増加
- **暖房モード**: 室温が設定温度より低い場合に風量を増加
- **最小風量制御**: 負荷が小さい場合でも最小風量を維持
- **最大風量制御**: 負荷が大きい場合でも最大風量を超えない

冷暖房の別は CONTL の `<機器名>_chmode=HEAT|COOL` で指定します。

### OMVAVの制御
- 集熱器出口温度（棟温度）が CONTL の `LOAD -e <OMVAV名> <集熱器名>_Tout=<設定温度>` で与えた設定温度になるよう風量を決める
- 最小風量でも設定温度に届かなければ最小風量、最大風量でも設定温度を超えるなら最大風量とする

## 計算方法

### 風量計算（VAV）
吹出し温度 Tout、室温 Tr、入口温度 Tin、前回の風量 Go から次式で風量を更新し、収束するまで繰り返す：
```
G = (Tout - Tr) / (Tin - Tr) × Go
```
ただし、最小風量 ≤ G ≤ 最大風量 の範囲に制限

### 流量計算（VWV）
- `-pfloor` または `-hcc` に HCLDW を指定したとき: `G = Q / (c × dTset)`（冷房時は dTset の符号を反転）
- `-hcc` に HCC を指定したとき: コイルの交換熱量に見合う流量を反復計算で求める

ただし、最小流量 ≤ G ≤ 最大流量 の範囲に制限

### 風量計算（OMVAV）
外気温度を入口温度として、直列につないだ集熱器の出口温度を順に計算し、最終出口温度が設定温度になる風量を求める：
```
G = f(Tout_set, Tout, 集熱器の状態)
```
ただし、最小風量 ≤ G ≤ 最大風量 の範囲に制限

## 出力データ

VAV/VWV の運転状態として以下が出力されます：
- 運転状態 `_c`
- 風量（流量） `_G` [kg/s]

OMVAV には出力項目はありません。

## EESLISM 7.0での改良点

EESLISM 7.0では、以下のVAV関連の改良が行われました：
- 変風量制御時のダンパー入力方法の改善
- 風量制御の安定性向上
- 集熱効率を考慮した最適風量制御の追加
- 収束計算の精度向上

## 適用範囲

### 適用建物
- オフィスビル
- 商業施設
- 教育施設
- 集合住宅の共用部

### 適用システム
- 中央空調システム
- 個別分散空調システム
- 太陽熱集熱システム
- 放射冷暖房システム

## 設計上の注意点

### VAV選定
- **サイズ**: 最大風量と最小風量の比率
- **制御方式**: 比例制御、PI制御等
- **センサー位置**: 室内温度センサーの適切な配置

### システム設計
- **静圧制御**: 風量変動に対応した送風機制御
- **最小風量**: 必要換気量を確保
- **騒音**: 風量変動時の騒音対策

### 省エネルギー効果
- **部分負荷運転**: 負荷に応じた風量制御による省エネ
- **送風機動力**: 風量減少時の送風機動力削減
- **熱源負荷**: 過剰な冷暖房の防止