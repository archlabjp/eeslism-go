# EESLISM Go プログラムのデータフロー

作成日: 2026-07-31(コミット bb2e451 時点のコード調査に基づく)

入力ファイルの読み込みからシミュレーション結果の出力まで、プログラム全体のデータの流れを
「入力段 → 初期化段 → 時間ステップループ → 出力段」の4区間に分けて整理する。
file:line 参照は調査時点のスナップショットであり、その後のリファクタでずれる可能性がある。

## 全体像

```
入力.txt ──Eesprera──> コメント除去 ──Eespre──> 4分割(bdata/schtba/schnma/week)
                                                   │ ※.ewk中間ファイルはC版互換の書き出し専用。
                                                   │   Go版はメモリ上の文字列渡しで完結
                                                   v
                                              Eeinput(セクション別パース)
   Base/カタログ(dayweek/wbmlist/reflist/pumpfanlst) ──┘
                                                   │
        ┌──────────┬───────────┬──────┴────┬──────────┐
        v          v           v           v          v
     SIMCONTL    SCHDL       RMVLS     EQCAT/EQSYS  Mpath/Plist/Pelm
    (制御中枢) (スケジュール (建物実体:  +COMPNT     (システム経路)
                値の実体)   Room/Sd/Mw)  +ELOUT/ELIN  +CONTL(制御)
                                                   │
                            [初期化: Tinit / Mecsinit / 日影幾何 / eeflopen]
                                                   v
┌── 時間ステップループ(e79.go) ─────────────────────────────────┐
│ Weatherdt→Wd ─ Exsfsol→EXSF ─ (日影)SHADOW/OPIhor→Sd          │
│ Eeschdlr→Schdl.Val ─ Contlschdlr→ON/OFF                       │
│ ┌ VAVループ ──────────────────────────────┐                   │
│ │ Pflow→流量G ─ Mecscf+eeroomcf+Roomvar    │                   │
│ │   → 全機器・全室のELOUTに1次方程式を構築 │                   │
│ │ ┌ 収束ループ: Syseqv(一括連立求解)       │                   │
│ │ │  →Sysv→Roomene/Roomload/Boiene…        │                   │
│ │ │  →reset==0まで反復 ┘                    │                   │
│ │ VAVene→風量変化なしでbreak ┘              │                   │
│ Rmsurft/RMwlt: Trold/Told等へ状態繰越                          │
│ Eeprinth(毎時出力) ─ Roomday/Compoday等(日月積算)              │
└────────────────────────────────────────────────────────────────┘
                                                   v
      Eeprintd(日)/Eeprintm(月)/Eeprintmt(月×時刻) → Eeflclose で .es 一括書き出し
```

---

## 1. 入力段(Eespre → Eeinput)

### 1.1 起動と前処理

- `main.go:42-68` — 位置引数 `filename`(入力.txt)とオプション `--efl`(デフォルト `Base`)を受け取り
  `eeslism.Entry()`(`e79.go:50`)を呼ぶ。Entry 冒頭で `NewSIMCONTL()`/`NewRMVLS()`/`NewEQSYS()`/
  `NewLOCAT()`/`NewEQCAT()` の空の器を生成し、湿り空気物性 `Psyint()` を初期化。
- `Eesprera`(`eespre.go:17`) — `!` 以降のコメント除去(`!=` は演算子として温存)。
- `Eespre`(`eespre.go:118`) — 論理行単位に走査して4系統に分割:
  `%s` 行→schtba(1日スケジュール)、`%sn` 行→schnma(年間割付)、`WEEK`→week、残り→bdata。
  `wbmlist=` 指定は `Simc.Fbmlist` へ。
- 中間 `.ewk` ファイル(bdata0/bdata/schtba/schnma/week)は **C版互換のための書き出し専用**。
  Go版の後段はメモリ上の文字列を使い、再読込しない。

### 1.2 Eeinput の主要セクションと格納先(eeinput_s.go:515-1078)

| セクション | 解析関数 | 格納先 |
|---|---|---|
| TITLE / GDAT | `Gdata`(eegndata.go:50) | `Simc.{Wfname,Ofname,DTm,期間,MaxIterate,Dayprn,Perio,Debug}`、`Rmvls.Twallinit`、`Wd.RNtype` |
| EXSRF | `Exsfdata`(eebslib.go:11) | `EXSFS.Exs []*EXSF`(方位・傾斜の三角関数を事前計算) |
| SUNBRK / PCM / WALL / WINDOW | `Snbkdata`/`PCMdata`/`Walldata`/`Windowdata` | `Rmvls.{Snbk,PCM,Wall,Window}`(WALL 時に wbmlist.efl の材料物性を併読) |
| ROOM | `Roomdata`(blrmdata.go:33)→`Balloc`(blrmdata.go:1179) | `Rmvls.{Room,Sd(RMSRF),Rdpnl}`、Balloc が Sd×Wall から重量壁体 `Rmvls.Mw []*MWALL` を構築 |
| RAICH/VENT / RESI / APPL | `Ventdata`/`Residata`/`Appldata` | ROOM 内の換気・発熱(スケジュールへのポインタ) |
| VCFILE | `Vcfdata`(eevcdat.go:13) | `Simc.Vcfile []VCFILE`(.es を即オープンしヘッダ解析。気象VCFILEなら `Simc.Wdpt` に列割付) |
| EQPCAT | `Eqcadata`(mceqcadat.go:59) | `EQCAT.*ca`(カタログ)。冒頭で reflist.efl→`Rfcmp`、pumpfanlst.efl→`Pfcmp` |
| SYSCMP | `Compodata`(eecmpdat_s.go:48)→`Elmalloc`(eesyselmalc_s.go:10) | `Compnt []*COMPNT`(+組込み `_CW`/`_OA`/室/パネル自動生成)。機器実体を `Eqsys.*` に追加し、ELOUT/ELIN(入出力端子)を確保 |
| SYSPTH | `Pathdata`(eepathdat.go:48) | `Mpath→Plist→Pelm` の3階層(空気系は温度+湿度に複製)。`ELIN.Upo` で上流接続 |
| CONTL | `Contrldata`(escntldat.go:56) | `Contl/Ctlif/Ctlst`(監視・操作対象へのポインタ) |
| DIVID/COORDNT/OBS/TREE/POLYGON/SHDSCHTB | `bdpdata` 等 | `BDP/obs/tree/poly/shadtb`(日影幾何入力) |

### 1.3 所有関係の要点

- **SCHDL がスケジュール値の実体 `Val[]`/`Isw[]` を唯一所有**する。EXSF.Alo、ROOM.MCAP/CM/fsolm、
  RMSRF.fsol、換気 Vesc/Visc、CONTL の監視対象などは全て `&Schdl.Val[k]` を指すポインタ。
  ループ内で `Eeschdlr` が Val/Isw を書き換えると全参照先に即反映される(ポインタ共有が設計の要)。
- カタログの読み込みタイミングは遅延型: dayweek.efl は Eeinput 冒頭(常に)、wbmlist.efl は
  WALLセクション到達時、reflist/pumpfanlst.efl は EQPCAT 到達時、supw.efl のパース(`gtsupw`)は
  時間ループ初回の `Weatherdt` 内。
- 気象データ(.has)は2経路: HASP形式(`Wdtype=='H'`)は**ループ内で日単位キャッシュ読み**
  (`hspwdread`、wdread.go:327)、VCFILE形式(`Wdtype=='E'`)は初期化時に列割付・ループ内で逐次読み。
  いずれも **WDAT(Wd)への格納は毎ステップ**。初期化段で行うのはファイルオープン
  (`eeflopen`、eefiles.go:40。Fwdata/Fwdata2 の2重オープン)のみ。

---

## 2. 初期化段(Entry: e79.go:207-501)

**係数行列は初期化段では作らない**(PCM で物性が温度依存になるため毎時計算)。
初期化段の役割は「領域確保・初期値・時不変量の事前計算」。

処理順:

1. `LOOP_MAX`/`VAV_Count_MAX` ← `Simc.MaxIterate`(e79.go:207-208)
2. 動的カーテン `ctifdecode`(e79.go:211-216)
3. **[BDP あり時] 日影・形態係数の幾何準備**(e79.go:218-388):
   `LP_COORDNT`/`OP_COORDNT`(多面体→lp/op 座標変換)→ 落葉スケジュール展開 →
   `DAINYUU_MP`(計算対象面 mp に統合)→ `bekt`(面間の表裏関係)→ `GRGPOINT`/`GDATA`(重心)→
   `FFACTOR_LP`(天空形態係数 faia)→ mp へ壁体情報転写。`*.gchi` 4ファイルを出力
4. `eeflopen`(e79.go:433) — 気象ファイル・supw.efl オープン、FLOUT にメモリバッファ割当
5. `Rmvls.Tinit`(blrmdata.go:1343) — 全温度状態(`Tr/Ts/Tw/xr` 等)を `Twallinit` で初期化、
   `mrk='*'` で初回の係数再計算を強制
6. `Eqcat.Boicaint` / `Eqsys.Mecsinit`(mcmecsys.go:21) — 機器の時不変係数・参照解決
   (例: `Refaint` は圧縮機特性係数を補正計算、`Pipeint` は周囲温度ポインタ、`Stankint` は初期水温分布)
7. `bdhpri`(e79.go:474) — 熱損失係数 `_bdh.es` を計算開始前に即時出力

### 系統方程式の構造(初期化段で確立される「器」)

- **ELOUT 1個 = 線形方程式1本**: `Coeffo·Sysv(自出口) + Σj Coeffin[j]·Sysv(上流j) = Co`
- SYSCMP/SYSPTH の解析で COMPNT–ELOUT/ELIN–PLIST の接続トポロジ(`ELIN.Upo`)、経路種別、
  未知流量構造(`pflowstrct`)が確定する。係数(Coeffo/Coeffin/Co)は毎時 `Mecscf`/`Roomvar` が書き込む。
- 形態係数(`MONTE_CARLO`/`GR_MONTE_CARLO`)と日影率(`SHADOW`)は初期化段ではなく
  **日ループ初日(および落葉率変化日)に計算**され、`Sdstr[](SHADSTR.sdsum)` にストアされる。

---

## 3. 時間ステップループ(e79.go:503-1094)

### 3.1 1タイムステップの処理順序

| # | 処理 | 場所 |
|---|------|------|
| 0 | 日付更新・`Ddpri`(本計算期間フラグ)設定 | e79.go:514-534 |
| 1 | 時刻更新(`Daytm.Tt/Ttmm/Time`) | e79.go:542-553 |
| 2 | VCFILE 境界値読込 `Vcfinput` | e79.go:562 |
| 3 | 気象読込+太陽位置 `Weatherdt` → `Wd` 更新 | e79.go:563 |
| 4 | (毎日先頭のみ)形態係数再計算(初日または遮蔽率変化日のみ) | e79.go:595-619 |
| 5 | 傾斜面日射 `Exsfsol` → `EXSF{Cinc,Idre,Idf,Iw,Rn}` | e79.go:629 |
| 6 | (BDPあり時) `SHADOW`→`DAINYUU_SMO2`→`OPIhor`→ 面名照合で `Sd{Fsdw,Idre,...}` へ転写 | e79.go:632-721 |
| 7 | スケジュール `Eeschdlr` → `Schdl.Val/Isw` | e79.go:734 |
| 8-9 | 制御参照値 `CalcControlStatus` → 制御判定 `Contlschdlr`(経路/機器/ELOUT の ON/OFF/LOAD) | e79.go:741-744 |
| 10 | 人体発熱 `Qischdlr` | e79.go:747-749 |
| 11 | **VAVループ**(下記) | e79.go:766-970 |
| 12-14 | PV発電 `CalcPowerOutput` → 室熱取得 `Qrmsim` → `rm.Qeqp=0` → 機器集計 `Mecsene`(Qeqp再蓄積) | e79.go:975-998 |
| 15-16 | 状態繰越: `Rmsurft`(`Trold←Tr` 等、表面温度確定) → `RMwlt`(壁体内部温度を解き `Told←Tw`) | e79.go:1014-1024 |
| 17-18 | 快適性 `Rmcomfrt` → 毎時出力 `Eeprinth` | e79.go:1031-1040 |
| 19 | (Ddpri時) 日月積算 `Roomday`/`Helmdy`/`Compoday`/`Qrmsum`/`Wdtsum` | e79.go:1046-1063 |
| 日末 | `Eeprintd`、月末なら `Eeprintm`、全期末に `Eeprintmt` | e79.go:1080-1094 |

### 3.2 VAVループと収束ループ(建物と設備の結合求解)

```
┌ VAVループ (j < VAV_Count_MAX) ─────────────────────────────────┐
│ Pumpflow/Pflow → Plist.G(流量)    Sysupv → ELIN.Upv(上流再配線) │
│ Mecscf → 各機器の ELOUT{Coeffo,Coeffin,Co}                      │
│ eeroomcf: Rmhtrcf(alr/ali)→Rmhtrsmcf(K)→Rmexct(Te,RS,Qgt)       │
│           →Roomcf: RMwlc(壁体行列UX)→RMcf(XA逆行列→WSR→RMt)     │
│                    →RMrc(CF=UX·Told → RMC) [前時刻状態が混入]   │
│ Rmotset → Roomvar: 室ELOUT{Coeffo=RMt, Co=RMC, Coeffin=-ARN…}   │
│ ┌ 収束ループ (i < LOOP_MAX) ────────────────────────┐           │
│ │ Stankcfv/Hcldcfv → Syseqv: ON_SW の ELOUT を       │           │
│ │   一括連立求解(建物と設備を同一行列で同時に解く)   │           │
│ │   → ELOUT.Sysv/Load → Sysvar → ELIN.Sysvin         │           │
│ │ Roomene(Tr,xr回収)/Roomload → LDreset               │           │
│ │ PCMwlchk/Boiene/Refaene/Hcldene/Stanktss/Evacene    │           │
│ │   → Σreset==0 で break(容量超過・モード切替の反復) │           │
│ └────────────────────────────────────────────────────┘           │
│ Hccene → VAVene/Valvene → 風量不変なら break、変化なら再ループ  │
└──────────────────────────────────────────────────────────────────┘
```

- `Syseqv`(eesyseqv.go:8): ON_SW の ELOUT に未知数番号を振り(`Sysld=='y'` なら Load 未知数を追加)、
  停止/境界の上流は右辺へ移項。`Matinv`+`Matmalv` で一括求解。
- `Roomload`(blroomene.go:428)や `Boiene` 等が容量超過・モード不整合を検出すると reset を立て、
  LOOP_MAX 回まで内側ループを再実行。外側では `VAVene` が風量を負荷から再計算し、
  変化があれば流量決定からやり直す。

### 3.3 「係数」vs「状態」の区別

| 区分 | 内容 |
|---|---|
| **静的(前処理1回)** | 幾何座標 lp/op/mp、接続トポロジ(ELOUT/ELIN/Upo)、材料構成 res/cap、機器カタログ、分配率 srh/srl/sra |
| **準静的(イベント時のみ)** | 形態係数 faia/faig(初日+遮蔽率変化日)、影面積 Sdstr.sdsum(Datintvl 日毎 → §5)、放射交換係数 Wradx・alr(変化>ALITOLE 時、`mrk='*'` 起点) |
| **毎ステップ更新の係数** | EXSF の日射量、Sd.K/Te/RS、Mw.UX(PCM時は温度依存)、XA/WSR/RMt/RMC、全機器の Coeffo/Coeffin/Co、Plist.G |
| **状態(時刻間繰越)** | `Trold/xrold`(室)、`Mw.Told`(壁体内部温度)、`oldTM`(家具)、PCM状態、`Stank.Tssold`、`VAV.G/Count`、`rm.Qeqp`(**1ステップ遅れ**で反映)、日月積算値 |

時間前進の入口は `Mw.Told`/`Trold`/`xrold`/`oldTM` の4つで、これらが毎時の定数項
(`CF = Σ UX×Told`、`RMC = MRM/DTM×Trold + …`)に混入する。

---

## 4. 出力段

### 4.1 出力ファイルと担当 print 関数

ファイル名は `Ofname + PrintType + ".es"`(eefiles.go:78)。

- **毎時系**(`Eeprinth` がディスパッチ): `_wd`(気象)/`_sc`(機器)/`_sp`(経路温湿度)/`_tk`(蓄熱槽)/
  `_re`(室温MRT)/`_rm`(室+パネル熱量)/`_rq`(熱取得)/`_sf`/`_sfq`/`_sfa`(表面温度/熱流/熱伝達率)/
  `_wl`(壁体内部温度)/`_pcm`/`_shd`/`_pm`(PMV)/`_rqe`/`_sfe`(要素別熱損失)
- **日別系**(`Eeprintd`): `_dwd`/`_wk`/`_dc`/`_dr`/`_dqe`/`_dqr`/`_dsf`
- **月別系**(`Eeprintm`): `_mwd`/`_mc`/`_mr`、**月×時刻**(`Eeprintmt`): `_mt`
- FLOUT 経由でない直接出力: `_bdh.es`(熱損失係数、初期化段)、`<ofname>.log`(Ferr)、`*.gchi`(日影幾何)

### 4.2 タイミング制御と積算

- 毎時出力ゲート: `Ddpri(本計算期間) != 0 && Dayprn[day](PRINT指定日) != 0` の二重ゲート
- 日積算は SVDAY(平均/最高最低+発生時刻)/QDAY(積算、`ttmm==2400` で kWh 換算 `×Simc.CffKWh`)/
  EDAY に蓄積(eedayslib.go)。リセットは**翌日最初の蓄積呼び出し時**に `oldday/oldMon` 比較で行われ、
  その前(前日の日ループ末尾)に Eeprintd が前日値を出力済み、という順序で成立している。

### 4.3 Go版特有の出力バッファリング

- C版が FILE* に逐次書き込むのに対し、Go版は `eeflopen` が各 FLOUT に **strings.Builder** を割り当て、
  **全出力を実行中メモリに蓄積**。`Eeflclose`(eefiles.go:105)で初めて `os.Create` → 書き出し
  (末尾に `-999` を付加)。
- .es フォーマットは2系統: カタログ付き形式(ヘッダに `-u` 単位定義、フィールド定義は
  「名前・タイプ文字(T/t=温度, q=熱量W, Q=kWh, H=運転時間数, h=発生時刻…)・書式文字(f/d/c)」の3つ組)と、
  TSV簡易形式(`_wd`/`_sf` 系)。
- 比較テスト(comparison_test.go)はこの .es を `c_output/` の同名ファイルとトークン単位で数値比較
  (相対誤差 0.1%、温度は絶対誤差 0.1°C。`H d`/`h d` は統計メタデータとして物理量と区別)。

---

## 5. 調査で発見された問題(2026-07-31、C版照合により確定)

1. **`Datintvl` 初期化子の移植漏れ【バグと確定】** — C版 `e79.c:188` は `int Datintvl = 10;`
   (コメント「110413 higuchi add 影計算の間隔(日)」)だが、Go版(e79.go:119)は `var Datintvl int`
   と初期化子 `= 10` が脱落し 0 のまま。dcnt のロジック自体は両版同一のため、
   - C版: 初日に SHADOW 実行 → 11日目に dcnt==10 でリセット → 以後**10日周期で影を再計算**
   - Go版: 初日に dcnt==0==Datintvl が成立して SHADOW 実行 → 以後 dcnt は増え続け二度と戻らず、
     **影計算は全期間で初日の1回のみ**(影パターンが助走開始日のまま凍結)
   影響条件: BDP系入力(COORDNT/OBS/TREE/POLYGON)があり総計算日数が11日以上のケース。
   初期コミット `a82e498`(2023-05-28)から約3年間潜伏。
2. **無条件のデバッグ print 残存(5箇所以上)** — コミット `46538dc`(2025-12-20、
   「全30テスト0%誤差一致」達成コミット)で混入: e79.go:700-704(`DEBUG after OPIhor`)、
   e79.go:894-904(`DEBUG e79: Hcload`、4/15限定)、DATAIN.go:448(rmpdata)、
   DATAIN.go:1158,1201(bdpdata)、OPIhor.go:115(nday==201限定)。
   ※`DEBUG_PANEL`(blpanel.go:28)等 const false でガード済みのものは別系統で問題ない。
3. **バグではないと確認されたもの**:
   - `windowcat.efl` 未参照 — C版ソースにも参照ゼロ。**両版共通の死データ**であり移植ミスではない
   - VCFILE の cwd 相対解決(eevcdat.go:86) — C版 `eevcdat.c:97` と同一挙動。**C版仕様の忠実な移植**
     (ただし .efl 類だけは Go版が efl_path 基準に改良されており、一貫性はない)
   - `wdtsumState/wdtprintState` のパッケージ変数残存(wdprint.go:16) — `ResetGlobalState()` で
     リセットされ、逐次実行では無害。再入可能化の認知済み残件

---

## 6. なぜ見過ごされてきたか(原因分析)

### 6.1 Datintvl(問題1)の場合

検出のチャンス自体はあった: 比較テストには BDP系5ケース(coordnt/obs/tree_shadow/polygon/divid)が
存在し、いずれも `RUN (7/15) 7/20-7/26` の12日間なので **C版は7/25に影を再計算し、Go版はしない**。
それでも c_output と go_output のデータ行は事実上バイト一致だった。理由:

- これらの最小ケースでは影面積がほぼ二値(0.00/1.00)で、7月の10日間では太陽位置変化が小さく、
  1時間刻みの離散化で影の遷移がステップ境界を跨がず、C版の再計算結果が出力桁に現れなかった。
  つまり**「たまたま判別不能な入力」だけでテストしていた**。
- 季節をまたぐ長期ケース(L3/L4)には BDP セクションが1つもなく、差が拡大する条件を網が持っていない。
- ユニットテスト(SHADOW_test.go 等)は関数単体呼び出しで、e79.go の Datintvl 配線を通らない。
- `dcnt==Datintvl` 分岐は初日に必ず実行されるため、**行カバレッジ上は常に「カバー済み」**になる。

### 6.2 DEBUG print(問題2)の場合

- 比較テストの比較対象は `.es` ファイルのみ(comparison_test.go の拡張子フィルタ)で、
  **stdout をアサートするテストがリポジトリに1つも存在しない**。実測でも BDP ケースの
  テスト実行時に DEBUG 行が stdout に出るが PASS する。
- 発火条件が稀(BDP入力のみ / 4月15日通過の年間ケースのみ)で、L1/L2 の大半では何も出ない。
  `go test` が PASS 時に stdout を隠すことも目視発見を妨げた。
- 皮肉なことに、混入コミット自体が「比較テスト全一致」という品質達成コミットであり、
  その達成に使ったデバッグ手段の除去が完了確認の手順に含まれていなかった。

### 6.3 根本原因の要約

1. **判別不能なテスト入力**: 機能を「実行する」ケースはあっても、C/Go の挙動差が
   「出力数値に現れる」よう設計されたケースではなかった(BDP=夏の12日間・最小ジオメトリ)
2. **stdout が品質ゲートの完全な死角**: .es 比較のみで、標準出力は誰も検証していない
3. **カバレッジ指標の構造的限界**: 「実行された=正しい」ではない。カバレッジ専用テスト
   (coverage_all_test.go)は結果検証も panic 検知も放棄した設計
4. **「宣言だけコピー」型の移植バグ**: `int x = 10;` → `var x int` と初期化子が脱落するパターン。
   関数名・行対応のレビュー慣行はあっても、初期化子レベルの突合は仕組み化されていない
5. **デバッグ残骸の混入経路**: 達成コミットにデバッグ手段が同梱される。コミット前の
   「一時コードの除去確認」が手順化されていない

### 6.4 再発防止の候補(未実施)

- BDP比較ケースに**季節をまたぐ期間**(例: 3月〜5月の45日間)の変種を追加し、影の再計算差を
  出力数値で判別可能にする
- 比較テストに「stdout は空(または想定パターンのみ)」のアサートを追加
- 初期コミット由来の移植を対象に、C版のファイルスコープ変数の**初期化子付き宣言**を
  機械的に抽出して Go 版と突合する一括監査
- Datintvl 修正時は挙動変化を伴うため、C版基準値との数値検証(BDP 5ケース+新設の長期ケース)を必須とする
