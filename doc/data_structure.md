# EESLISM Go のデータ構造

`eeslism/` パッケージの主な構造体と、その間の参照関係を Mermaid 図で示す。
ルートの `eeslism_data_structure.png` は 2023-08 時点の C 版構造体の図で、今の Go コードとは
食い違う点がある（[7. 旧 PNG からの変更点](#7-旧-png-からの変更点)）。この文書は 2026-12 時点の Go コード
（ブランチ `refactor/data-structures`）に合わせて描き直したもの。

## 図の読み方

- 矢印は「フィールドを持つ側 → 参照される側」。矢印のラベルは Go のフィールド名。
  （旧 PNG は逆向き「部品 → 持ち主」で描いていた）
- 線の種類は、Go での持ち方を表す。

| 線 | 意味 |
|---|---|
| `A -->\|F\| B` 実線 | `A.F` が `*B` または `[]*B`（ポインタ） |
| `A ==>\|F\| B` 太線 | `A.F` が `B`・`[]B`・`[2]B` など値として持つ（埋め込み型を含む） |
| `A -.->\|F\| B` 点線 | `A.F` は `int` の添字で、`B` のスライスの位置を指す（ポインタではない）。または名前解決・コピーなどの間接的な関係（ラベルに書く） |

- 全フィールドは描かない。全体像に必要な関係だけに絞っている。
- 行番号は 2026-12-15 時点のもの。ずれたら `grep -n '^type NAME ' eeslism/*.go` で探す。
- `ROOM`・`RMSRF`・`RDPNL` は、フィールドを役割ごとの埋め込み型（`roomLinks`・`rmsrfLinks`・`rdpnlLinks` など）に
  分けてある。埋め込みなので `rm.rsrf`・`sd.nextroom` のように C 版と同じ形で書ける。図では埋め込み型を省き、
  外側の型のフィールドとして描く。

---

## 1. 全体の流れ

```mermaid
flowchart TD
    TXT["入力テキスト .txt"]
    DOC["InputDocument<br/>セクションごとの DTO"]
    BLD["Building<br/>公開モデル"]
    SIMC["SIMCONTL<br/>実行条件と実行中の状態"]
    MDL["Model<br/>建物・設備・制御・スケジュール・日影"]
    RUN["simRun<br/>初期化と日・時刻ループ"]
    OUT["出力 .es など<br/>FLOUT"]

    TXT -->|"eesprera / eespre → parseInputDocument"| DOC
    DOC -->|"liftInputDocument"| BLD
    BLD -.->|"lower → Format でテキストに戻す"| TXT
    BLD -->|"applyBuilding"| SIMC
    BLD -->|"buildModel"| MDL
    SIMC --> RUN
    MDL --> RUN
    RUN --> OUT

    subgraph api ["公開 API"]
        A1["EntryContext / EntryWithOptions / Entry<br/>テキストのファイルから計算まで"]
        A2["ParseBuilding<br/>テキストから Building まで"]
        A3["NewBuilding<br/>空の Building を作る"]
        A4["Run<br/>Building から計算まで（Validate を呼ぶ）"]
    end
    A1 -.-> TXT
    A2 -.-> BLD
    A3 -.-> BLD
    A4 -.-> BLD
```

テキスト入力も公開モデル `Building` を通る。テキストは `parseInputDocument` で DTO の `InputDocument` にし、
`liftInputDocument` で `Building` にする。`eeinputBuilding` がその `Building` から `applyBuilding`（曜日表・題目・GDAT を
`SIMCONTL` と気象 `Wd` に適用）と `buildModel`（`Model` の構築）を呼ぶ。テキスト経路（`EntryContext` → `eeReadInput` → `Eeinput`）と
`Building` 経路（`Run` → `readBuilding`）は、どちらも `eeinputBuilding` に合流し、その後は `runEntry` が `simRun` を作って
日影の準備・初期化・日時ループ・出力を行う。

`Model` と `simRun` は Go 独自の型で、C 版に対応する構造体は無い。C 版では `e79.c` の `main()` のローカル変数群
（`Exsf`, `Rmvls`, `Eqsys`, `Compnt`, `Mpath`, `Contl`, `Schdl`, `Wd`, `BDP`, `obs` …）がモデルの実体で、
`Eeinput`（`eeinput_s.c`）へ約 30 個のポインタ引数で渡して埋めさせていた。

| 定義 | 場所 |
|---|---|
| `InputDocument` | `eeslism/dto_document.go:22` |
| `Building` / `NewBuilding` | `eeslism/building.go:282` / `:381` |
| `Model` / `newModel` | `eeslism/eeinput_s.go:682` / `:718` |
| `eeinputText` / `eeinputBuilding` | `eeslism/eeinput_s.go:791` / `:823` |
| `parseInputDocument` / `applyBuilding` / `buildModel` | `eeslism/eeinput_s.go:1036` / `:1363` / `:1626` |
| `liftInputDocument` | `eeslism/building_lift.go:91` |
| `lower`（`Format` が使う） | `eeslism/building_lower.go:34`、`eeslism/building_format.go:69` |
| `Entry` / `EntryWithOptions` / `EntryContext` | `eeslism/e79.go:70` / `:216` / `:247` |
| `runEntry` / `eeReadInput` | `eeslism/e79.go:272` / `:404` |
| `simRun` | `eeslism/e79.go:732` |
| `Run` / `readBuilding` / `ParseBuilding` | `eeslism/building_run.go:65` / `:114` / `:218` |

---

## 2. Model と simRun の直下

```mermaid
flowchart LR
    SR["simRun"]
    M["Model"]
    SIMC["SIMCONTL"]
    FLOUT["FLOUT<br/>出力ファイル"]
    SYSEQ["SYSEQ<br/>空の構造体"]
    WDS["WDAT<br/>日集計・月集計"]
    SHC["shadowCalc<br/>日影計算の作業領域"]
    PM["P_MENN<br/>OP・LP・MP 面"]
    SDS["SHADSTR<br/>影面積のストア"]

    SR -->|Simc| SIMC
    SR -->|M| M
    SR -->|Flout| FLOUT
    SR ==>|Syseq| SYSEQ
    SR ==>|"Wdd, Wdm"| WDS
    SR -->|sh| SHC
    SR -->|Sdstr| SDS
    SHC -->|"op, lp, mp"| PM

    subgraph bld ["建物"]
        EXSFS["EXSFS<br/>外表面"]
        RMVLS["RMVLS<br/>室・壁体・窓など"]
        SCHDL["SCHDL<br/>スケジュール"]
    end
    subgraph eqp ["設備"]
        EQCAT["EQCAT<br/>機器カタログ"]
        EQSYS["EQSYS<br/>機器インスタンス"]
        COMPNT["COMPNT<br/>システム要素"]
        ELOUT["ELOUT<br/>要素の出口"]
        ELIN["ELIN<br/>要素の入口"]
        MPATH["MPATH<br/>システム経路"]
        PLIST["PLIST<br/>末端経路"]
        PELM["PELM<br/>経路要素"]
    end
    subgraph ctl ["制御"]
        CONTL["CONTL<br/>制御"]
        CTLIF["CTLIF<br/>制御条件"]
        CTLST["CTLST<br/>制御対象（代入）"]
    end
    subgraph geo ["気象・日影"]
        WDAT["WDAT<br/>現在の気象"]
        BBDP["BBDP<br/>対象建物"]
        OBS["OBS<br/>障害物"]
        TREE["TREE<br/>樹木"]
        POLYGN["POLYGN<br/>多角形障害物"]
        SHADTB["SHADTB<br/>日射遮蔽率スケジュール"]
    end

    M ==>|Exsf| EXSFS
    M -->|Rmvls| RMVLS
    M -->|Schdl| SCHDL
    M -->|Eqcat| EQCAT
    M -->|Eqsys| EQSYS
    M -->|Compnt| COMPNT
    M -->|Elout| ELOUT
    M -->|Elin| ELIN
    M -->|Mpath| MPATH
    M -->|Plist| PLIST
    M -->|Pelm| PELM
    M -->|Contl| CONTL
    M -->|Ctlif| CTLIF
    M -->|Ctlst| CTLST
    M ==>|Wd| WDAT
    M -->|BDP| BBDP
    M -->|Obs| OBS
    M -->|Tree| TREE
    M -->|Poly| POLYGN
    M -->|Shadtb| SHADTB
```

`Model` は入力から作る「モデル」（建物・設備・制御・スケジュール・日影の幾何）をまとめる。`Compnt`・`Elout`・`Elin`・
`Mpath`・`Plist`・`Pelm`・`Ctlif`・`Ctlst` は全要素の一覧で、同じ要素を `COMPNT.Elouts` や `CONTL.Cif` などからも指す。
気象 `Wd` は毎時刻書き換わる状態だが、制御条件・経路・機器が `Wd.T` などのアドレスを持つため `Model` に置いてある。
このため `Model` は必ず `*Model` で扱い、値としてコピーしない。

`simRun` は時刻ループの状態をまとめる（C 版 `main()` のローカル変数に相当）。`SIMCONTL` は計算期間・出力指定などの実行条件と、
実行中に変わる状態（`Simc.Daytm`、`Simc.Runtime`）を持つ。`SYSEQ` はフィールドの無い構造体で、`Syseqv` の引数として残っているだけ。

| 定義 | 場所 |
|---|---|
| `Model` | `eeslism/eeinput_s.go:682` |
| `simRun` / `shadowCalc` | `eeslism/e79.go:732` / `:457` |
| `SIMCONTL` / `FLOUT` | `eeslism/simcon.go:93` / `:207` |
| `SYSEQ` | `eeslism/eepath.go:422` |
| `P_MENN` / `SHADSTR` | `eeslism/MODEL.go:211` / `:284` |

---

## 3. 建物（RMVLS・ROOM・RMSRF）

```mermaid
flowchart LR
    RMVLS["RMVLS<br/>室計算用データ"]

    WALL["WALL<br/>壁体の定義"]
    WELM["WELM<br/>層構成"]
    PCM["PCM<br/>潜熱蓄熱材"]
    PCMPARAM["PCMPARAM<br/>見かけの比熱のパラメータ"]
    CHARTABLE["CHARTABLE<br/>物性値テーブル"]
    PVWALLCAT["PVWALLCAT<br/>太陽電池一体型壁体の仕様"]
    WINDOW["WINDOW<br/>窓"]
    SNBK["SNBK<br/>日よけ"]
    MWALL["MWALL<br/>重量壁体"]
    ROOM["ROOM<br/>室"]
    RDPNL["RDPNL<br/>放射パネル"]
    QRM["QRM<br/>日射・室内発熱の熱取得"]
    QETOTAL["QETOTAL<br/>合計空調負荷"]
    QHELM["QHELM<br/>空調負荷の要素"]
    BHELM["BHELM<br/>負荷の要因別内訳"]

    RMSRF["RMSRF<br/>室の表面（計算用壁体）"]
    ACHIR["ACHIR<br/>室間相互換気"]
    TRNX["TRNX<br/>隣室"]
    RPANEL["RPANEL<br/>室から見た放射パネル"]
    AIRSUP["AIRSUP<br/>冷温風の供給熱量"]
    RMLOAD["RMLOAD<br/>室負荷"]
    RMQELM["RMQELM<br/>室の空調負荷の要素"]
    RMSB["RMSB<br/>表面ごとの要素"]

    PVWALL["PVWALL<br/>太陽電池一体型壁体の状態"]
    PCMSTATE["PCMSTATE<br/>PCM の状態"]
    QDAY["QDAY<br/>熱量の日・月集計"]
    SVDAY["SVDAY<br/>温度などの日・月集計"]
    EDAY["EDAY<br/>月・時刻別集計"]

    EXSF["EXSF<br/>外表面（図 5）"]
    CTLIF["CTLIF<br/>制御条件（図 4）"]
    COMPNT["COMPNT<br/>システム要素（図 4）"]
    OMVAV["OMVAV<br/>（図 6）"]
    VAV["VAV<br/>（図 6）"]

    RMVLS -->|Wall| WALL
    RMVLS -->|Window| WINDOW
    RMVLS -->|Snbk| SNBK
    RMVLS -->|PCM| PCM
    RMVLS -->|Sd| RMSRF
    RMVLS -->|Mw| MWALL
    RMVLS -->|Room| ROOM
    RMVLS -->|Rdpnl| RDPNL
    RMVLS -->|"Qrm, Qrmd"| QRM
    RMVLS ==>|Qetotal| QETOTAL
    QETOTAL ==>|"Qelm, Qelmdy"| QHELM
    QHELM ==>|qe| BHELM

    WALL ==>|welm| WELM
    WALL -->|"PCM, PCMLyr"| PCM
    WALL ==>|PVwallcat| PVWALLCAT
    PCM ==>|PCMp| PCMPARAM
    PCM ==>|"Chartable 2 個"| CHARTABLE

    ROOM -->|rsrf| RMSRF
    ROOM -->|achr| ACHIR
    ROOM -->|trnx| TRNX
    ROOM -->|rmpnl| RPANEL
    ROOM -->|Arsp| AIRSUP
    ROOM -->|rmld| RMLOAD
    ROOM -->|rmqe| RMQELM
    ROOM -->|"PCM（PCM 内蔵家具）"| PCM
    ROOM -->|"cmp（逆参照）"| COMPNT
    ROOM -->|VAVcontrl| VAV
    ACHIR -->|room| ROOM
    TRNX -->|nextroom| ROOM
    TRNX -->|sd| RMSRF
    RPANEL -->|pnl| RDPNL
    RPANEL -->|sd| RMSRF
    RMQELM -->|rmsb| RMSB
    RMQELM ==>|"qelm, qelmdy"| QHELM
    RMQELM -->|WSCwk| BHELM
    RMSB ==>|"Ts / Tw, Told はポインタ"| BHELM

    RMSRF -->|"room, nextroom"| ROOM
    RMSRF -->|nxsd| RMSRF
    RMSRF -->|mw| MWALL
    RMSRF -->|rpnl| RDPNL
    RMSRF -->|"window, ifwin"| WINDOW
    RMSRF -->|"Ctlif（動的窓）"| CTLIF
    RMSRF ==>|PVwall| PVWALL
    RMSRF -->|pcmstate| PCMSTATE
    RMSRF ==>|"SQi（QDAYDM）"| QDAY
    RMSRF ==>|"Tsdy（SVDAYDM）"| SVDAY
    RMSRF -.->|"wd 添字"| WALL
    RMSRF -.->|"fnd 添字の列"| WINDOW
    RMSRF -.->|"sb 添字"| SNBK
    RMSRF -.->|"exs 添字"| EXSF

    MWALL -->|sd| RMSRF
    MWALL -->|wall| WALL

    RDPNL -->|"rm 2 個"| ROOM
    RDPNL -->|"sd 2 個"| RMSRF
    RDPNL -->|"cmp（逆参照）"| COMPNT
    RDPNL -->|OMvav| OMVAV
    RDPNL ==>|"Qdy, Scoldy, PVdy"| QDAY
    RDPNL ==>|"Tpody, Tpidy, TPVdy"| SVDAY
    RDPNL ==>|"mtPVdy（EDAYMT）"| EDAY
```

`RMVLS` が建物側の全要素の一覧を持つ。`WALL`（壁体の定義）は層構成・PCM で、`RMSRF`（室の各表面）から添字 `wd` で
参照される。窓 `WINDOW` は `RMSRF.window`・`ifwin` のポインタと、窓の切替用の添字 `fnd` の両方で参照される。
日よけ `SNBK` と外表面 `EXSF` は添字（`sb`・`exs`）だけで参照する。`RMSRF.room`・`nextroom`・`nxsd` で室と隣室の表面をたどる。
放射パネル `RDPNL` は両側の室・表面（`rm[2]`・`sd[2]`）と、システム要素 `cmp` を持つ。

日・月集計は `QDAYDM`（`Day`/`Mon` の 2 つの `QDAY`）・`SVDAYDM`（2 つの `SVDAY`）、月・時刻別集計は `EDAYMT`（`[12][24]EDAY`）
として値で持つ。`RMSRF` が持つのは `QDAYDM`・`SVDAYDM` だけで、`EDAY` は `RDPNL`（`mtPVdy`）と機器（図 6、`Edy` など）にある。

| 定義 | 場所 |
|---|---|
| `RMVLS` | `eeslism/build.go:1060` |
| `WALL` / `WELM` / `DFWL` / `MWALL` | `eeslism/build.go:415` / `:322` / `:534` / `:544` |
| `PCM` / `PCMPARAM` / `CHARTABLE` | `eeslism/build.go:352` / `:376` / `:336` |
| `PVWALLCAT` / `PVWALL` / `PCMSTATE` | `eeslism/build.go:11` / `:25` / `:34` |
| `WINDOW` / `SNBK` / `QRM` | `eeslism/build.go:566` / `:591` / `:605` |
| `RMSRF`（参照は `rmsrfLinks`、集計は `rmsrfSum`） | `eeslism/build.go:84`（`:165`、`:316`） |
| `ACHIR` / `TRNX` / `RPANEL` | `eeslism/build.go:641` / `:649` / `:655` |
| `RDPNL`（参照は `rdpnlLinks`、集計は `rdpnlSum`） | `eeslism/build.go:666`（`:685`、`:717`） |
| `AIRSUP` / `RMLOAD` | `eeslism/build.go:731` / `:744` |
| `BHELM` / `QHELM` / `RMQELM` / `RMSB` / `QETOTAL` | `eeslism/build.go:768` / `:777` / `:805` / `:821` / `:829` |
| `ROOM`（参照は `roomLinks`） | `eeslism/build.go:844`（`:926`） |
| `SVDAY` / `QDAY` / `EDAY` | `eeslism/daysum.go:32` / `:41` / `:52` |
| `SVDAYDM` / `QDAYDM` / `EDAYDM` / `EDAYMT` | `eeslism/daysum.go:68` / `:74` / `:80` / `:86` |

---

## 4. システム経路と制御

```mermaid
flowchart LR
    COMPNT["COMPNT<br/>システム要素"]
    EQP["Equipment<br/>interface"]
    IMPL["*ROOM, *RDPNL, *HCC, *BOI, *REFA,<br/>*PUMP, *VALV, *OMVAV など 21 型"]
    ELOUT["ELOUT<br/>要素の出口"]
    ELIN["ELIN<br/>要素の入口"]
    MPATH["MPATH<br/>システム経路"]
    PLIST["PLIST<br/>末端経路"]
    PELM["PELM<br/>経路上の要素"]
    VALV["VALV<br/>弁・ダンパー"]
    OMVAV["OMVAV<br/>（図 6）"]

    COMPNT -->|Elouts| ELOUT
    COMPNT -->|Elins| ELIN
    COMPNT -->|Eqp| EQP
    EQP -.->|"動的型"| IMPL
    COMPNT -->|"Valvcmp（三方弁の対）"| COMPNT
    ELOUT -->|"Cmp（逆参照）"| COMPNT
    ELOUT -->|Elins| ELIN
    ELOUT -->|Lpath| PLIST
    ELIN -->|"Upo, Upv（上流の出口）"| ELOUT
    ELIN -->|Lpath| PLIST
    MPATH -->|"Plist, Pl"| PLIST
    MPATH -->|Cbcmp| COMPNT
    PLIST -->|"Mpath（逆参照）"| MPATH
    PLIST -->|"Pelm, Plmvb"| PELM
    PLIST -->|"Lpair, Plistx（湿度系統）"| PLIST
    PLIST -->|Valv| VALV
    PLIST -->|OMvav| OMVAV
    PELM -->|Cmp| COMPNT
    PELM -->|Out| ELOUT
    PELM -->|In| ELIN
    VALV -->|"Cmp, Cmb, Mon"| COMPNT
    VALV -->|Plist| PLIST

    CONTL["CONTL<br/>制御（条件付き・無条件）"]
    CTLIF["CTLIF<br/>制御条件（比較式）"]
    CTLST["CTLST<br/>代入（左辺 = 右辺）"]
    CTLTYP["CTLTYP<br/>V *float64 または S *ControlSWType"]
    CTLPATH["CTLPATH<br/>連動させる経路"]
    VPTR["VPTR<br/>名前解決の結果"]
    VARS["モデル内の変数<br/>Wd.T, Schdl.Val, ELOUT.Control,<br/>MPATH.Control, VALV.X など"]

    CONTL -->|"Cif, AndCif, AndAndCif, OrCif"| CTLIF
    CONTL -->|Cst| CTLST
    CTLIF ==>|"Lft1, Lft2, Rgt"| CTLTYP
    CTLST ==>|"Lft, Rgt"| CTLTYP
    CTLST ==>|Path| CTLPATH
    CTLPATH -->|Mpath| MPATH
    CTLPATH -->|Plist| PLIST
    CTLTYP -->|"V / S"| VARS
    VPTR -.->|"V, S を写す"| CTLTYP
```

`SYSCMP` の各要素が `COMPNT` で、出口 `ELOUT`・入口 `ELIN` を持つ。機器ごとの構造体は `COMPNT.Eqp`（`Equipment` interface、
C 版の `void *eqp`）に入り、種類は `Eqptype` で判定する。`ELIN.Upo` が上流の要素の出口を指すことで要素どうしがつながる。
`SYSPTH` の経路は `MPATH`（`;` で区切られる経路）→ `PLIST`（末端経路）→ `PELM`（経路上の要素）の順に持つ。
`PLIST.Mpath` は Go で足した逆参照で、主の向きは `MPATH.Plist` である。

制御 `CONTL` は条件 `CTLIF`（`and`・`or` の組み合わせ）と代入 `CTLST` を持つ。左辺・右辺の `CTLTYP` は
モデル内の変数（気象、スケジュールの現在値、要素の運転切替、経路の切替、弁開度など）のアドレスを持つ。名前から
アドレスへの解決（`ctlvptr` など）は `VPTR` を返し、その `V`/`S` を `CTLTYP` に写す。`VPTR` 自体はモデルに残らない。
`CTLTYP` は独立した要素ではなく、`CTLIF`・`CTLST` の中に値として入る。経路の切替を代入したときに連動させる経路は `CTLPATH`
（`Mpath` か `Plist` のどちらか）。

| 定義 | 場所 |
|---|---|
| `COMPNT` / `Equipment` | `eeslism/eepath.go:182` / `:239` |
| `ELOUT` / `ELIN` / `PELM` / `PLIST` / `MPATH` | `eeslism/eepath.go:307` / `:356` / `:365` / `:375` / `:406` |
| `VALV` | `eeslism/eepath.go:425` |
| `CONTL` / `CTLTYP` / `CTLIF` / `CTLST` | `eeslism/control.go:40` / `:51` / `:57` / `:114` |
| `VPTR` / `CTLPATH` | `eeslism/control.go:136` / `:156` |

---

## 5. スケジュール・気象・外表面・日影

### 5.1 スケジュール・気象・実行条件・出力

```mermaid
flowchart LR
    SCHDL["SCHDL<br/>スケジュール"]
    SEASN["SEASN<br/>季節設定"]
    WKDY["WKDY<br/>曜日設定"]
    DSCH["DSCH<br/>1 日の設定値スケジュール"]
    DSCW["DSCW<br/>1 日の切替スケジュール"]
    SCH["SCH<br/>年間のスケジュール"]
    VAL["Val, Isw<br/>現在値の実体"]
    USERS["EXSF.Alo, ROOM, RMSRF.fsol,<br/>PLIST.Go, CTLTYP など"]

    SCHDL ==>|Seasn| SEASN
    SCHDL ==>|Wkdy| WKDY
    SCHDL ==>|Dsch| DSCH
    SCHDL ==>|Dscw| DSCW
    SCHDL ==>|"Sch, Scw"| SCH
    SCHDL ==>|"Val, Isw"| VAL
    USERS -->|"要素のアドレスを持つ"| VAL

    SIMC["SIMCONTL<br/>実行条件"]
    DAYTM["DAYTM<br/>計算中の日時"]
    LOCAT["LOCAT<br/>地域データ"]
    WDPT["WDPT<br/>VCFILE 気象の参照表"]
    VCFILE["VCFILE<br/>境界条件・負荷の入力ファイル"]
    ESTL["ESTL<br/>ファイルの注釈"]
    CATNM["CATNM<br/>要素カタログ名"]
    RQLIST["RQLIST<br/>選択項目"]
    TLIST["TLIST<br/>データ項目と値"]
    WDAT["WDAT<br/>現在の気象（Model.Wd）"]
    FLOUT["FLOUT<br/>出力ファイル（simRun.Flout）"]

    SIMC ==>|Daytm| DAYTM
    SIMC -->|Loc| LOCAT
    SIMC ==>|Vcfile| VCFILE
    SIMC ==>|Wdpt| WDPT
    VCFILE ==>|Estl| ESTL
    VCFILE ==>|Tlist| TLIST
    ESTL ==>|Catnm| CATNM
    ESTL ==>|Rq| RQLIST
    WDPT -.->|"Ta, Idn などは Fval を共有"| TLIST
    WDPT -.->|"Wdflinput が毎時刻写す"| WDAT
```

`SCHDL` は `SCHTB`（季節・曜日・1 日のスケジュール）と `SCHNM`（年間のスケジュール）を持つ。毎時刻 `Eeschdlr` が書き換える
現在値 `Val`/`Isw` の要素のアドレスがモデル全体に配られているので、`Val`/`Isw` は確保後に `append` しない（`sched.go` のコメント参照）。

気象の現在値は `Model.Wd`（`WDAT`）。HASP 形式の気象ファイルは `Weatherdt` が日ごとに読んだ値から `Wd` に入れる。`WDPT` は気象を `VCFILE` から読むとき
（`Simc.Wdtype == 'E'`）だけ使う参照表で、`TLIST.Fval` を指し、`Wdflinput` が毎時刻 `Wd` に写す。
出力ファイル `FLOUT` は `Eeinput` が作り、`simRun.Flout` が持つ。

| 定義 | 場所 |
|---|---|
| `SEASN` / `WKDY` / `DSCH` / `DSCW` / `SCH` / `SCHDL` | `eeslism/sched.go:37` / `:44` / `:50` / `:58` / `:66` / `:74` |
| `SIMCONTL` / `FLOUT` / `VCFILE` / `DAYTM` | `eeslism/simcon.go:93` / `:207` / `:213` / `:223` |
| `LOCAT` / `WDAT` / `WDPT` | `eeslism/wthrd.go:37` / `:53` / `:77` |
| `NewWDPT` / `Wdflinput` | `eeslism/evcwdfl.go:118` / `:198` |
| `ESTL` / `CATNM` / `TMDT` / `TLIST` / `RQLIST` | `eeslism/eps.go:50` / `:70` / `:77` / `:92` / `:118` |

### 5.2 外表面と日影の幾何

```mermaid
flowchart LR
    EXSFS["EXSFS<br/>外表面（Model.Exsf）"]
    EXSF["EXSF<br/>外表面の方位"]
    BBDP["BBDP<br/>対象建物（COORDNT）"]
    RRMP["RRMP<br/>受照面"]
    MADO["MADO<br/>窓"]
    SBLK["sunblk<br/>日よけ"]
    OBS["OBS<br/>障害物"]
    TREE["TREE<br/>樹木"]
    POLYGN["POLYGN<br/>多角形障害物"]
    SHADTB["SHADTB<br/>LP 面の日射遮蔽率"]

    EXSFS -->|Exs| EXSF
    BBDP -->|RMP| RRMP
    BBDP -->|SBLK| SBLK
    RRMP -->|WD| MADO
```

`EXSFS` は外表面（`EXSRF`）の方位ごとの `EXSF` を持ち、`RMSRF.exs` が添字で参照する。日影計算（`DIVID`・`COORDNT`・`OBS`・`TREE`・
`POLYGON`・`SHDSCHTB`）の入力は `Model.BDP`・`Obs`・`Tree`・`Poly`・`Shadtb` に入る（`OBS`・`TREE`・`POLYGN`・`SHADTB` は
ほかの構造体へのポインタを持たない）。計算用の面 `P_MENN` は、時刻ループの前に `simRun.sh`（`shadowCalc`）が作る（図 2）。

| 定義 | 場所 |
|---|---|
| `EXSF` / `EXSFS` | `eeslism/exs.go:58` / `:97` |
| `sunblk` / `MADO` / `RRMP` / `BBDP` / `OBS` | `eeslism/MODEL.go:92` / `:103` / `:113` / `:125` / `:138` |
| `TREE` / `SHADTB` / `P_MENN` / `POLYGN` / `SHADSTR` | `eeslism/MODEL.go:174` / `:188` / `:211` / `:274` / `:284` |

---

## 6. 機器（EQSYS・EQCAT）

```mermaid
flowchart LR
    EQSYS["EQSYS<br/>システム使用機器"]
    COMPNT["COMPNT<br/>（図 4）"]

    HCC["HCC<br/>冷温水コイル"]
    BOI["BOI<br/>ボイラー"]
    REFA["REFA<br/>ヒートポンプ"]
    COLL["COLL<br/>太陽熱集熱器"]
    PIPE["PIPE<br/>配管・ダクト"]
    STANK["STANK<br/>蓄熱槽"]
    HEX["HEX<br/>熱交換器"]
    PUMP["PUMP<br/>ポンプ・ファン"]
    VAV["VAV<br/>VAV ユニット"]
    STHEAT["STHEAT<br/>電気蓄熱式暖房器"]
    THEX["THEX<br/>全熱交換器"]
    PV["PV<br/>太陽電池"]
    OMVAV["OMVAV<br/>OM 用変風量ユニット"]
    DESI["DESI<br/>デシカント"]
    EVAC["EVAC<br/>気化冷却器"]
    FLIN["FLIN<br/>境界条件の仮想機器"]
    HCLOAD["HCLOAD<br/>空調負荷の仮想機器"]
    VALV["VALV<br/>弁・ダンパー"]
    QMEAS["QMEAS<br/>カロリーメータ"]

    HCCCA["HCCCA"]
    BOICA["BOICA"]
    REFACA["REFACA"]
    COLLCA["COLLCA"]
    PIPECA["PIPECA"]
    STANKCA["STANKCA"]
    HEXCA["HEXCA"]
    PUMPCA["PUMPCA"]
    VAVCA["VAVCA"]
    STHEATCA["STHEATCA"]
    THEXCA["THEXCA"]
    PVCA["PVCA"]
    OMVAVCA["OMVAVCA"]
    DESICA["DESICA"]
    EVACCA["EVACCA"]
    RFCMP["RFCMP<br/>標準圧縮機特性"]
    HPCH["HPCH<br/>定格能力"]
    PFCMP["PFCMP<br/>部分負荷特性の係数"]
    ACS["ACS<br/>処理熱量の係数"]

    EQCAT["EQCAT<br/>機器カタログ"]

    EQSYS -->|Cnvrg| COMPNT
    EQSYS -->|Hcc| HCC
    EQSYS -->|Boi| BOI
    EQSYS -->|Refa| REFA
    EQSYS -->|Coll| COLL
    EQSYS -->|Pipe| PIPE
    EQSYS -->|Stank| STANK
    EQSYS -->|Hex| HEX
    EQSYS -->|Pump| PUMP
    EQSYS -->|Vav| VAV
    EQSYS -->|Stheat| STHEAT
    EQSYS -->|Thex| THEX
    EQSYS -->|PVcmp| PV
    EQSYS -->|OMvav| OMVAV
    EQSYS -->|Desi| DESI
    EQSYS -->|Evac| EVAC
    EQSYS -->|Flin| FLIN
    EQSYS -->|Hcload| HCLOAD
    EQSYS -->|Valv| VALV
    EQSYS -->|Qmeas| QMEAS

    HCC -->|Cat| HCCCA
    HCC ==>|"Et, Ex, Ew"| ACS
    BOI -->|Cat| BOICA
    REFA -->|Cat| REFACA
    COLL -->|Cat| COLLCA
    PIPE -->|Cat| PIPECA
    STANK -->|Cat| STANKCA
    HEX -->|Cat| HEXCA
    PUMP -->|Cat| PUMPCA
    VAV -->|Cat| VAVCA
    STHEAT -->|Cat| STHEATCA
    THEX -->|Cat| THEXCA
    PV -->|Cat| PVCA
    OMVAV -->|Cat| OMVAVCA
    DESI -->|Cat| DESICA
    EVAC -->|Cat| EVACCA
    REFACA -->|rfc| RFCMP
    REFACA -->|"cool, heat"| HPCH
    PUMPCA -->|pfcmp| PFCMP

    EQCAT -->|Hccca| HCCCA
    EQCAT -->|Boica| BOICA
    EQCAT -->|Refaca| REFACA
    EQCAT -->|Collca| COLLCA
    EQCAT -->|Pipeca| PIPECA
    EQCAT -->|Stankca| STANKCA
    EQCAT -->|Hexca| HEXCA
    EQCAT -->|Pumpca| PUMPCA
    EQCAT -->|Vavca| VAVCA
    EQCAT -->|Stheatca| STHEATCA
    EQCAT -->|Thexca| THEXCA
    EQCAT -->|PVca| PVCA
    EQCAT -->|OMvavca| OMVAVCA
    EQCAT -->|Desica| DESICA
    EQCAT -->|Evacca| EVACCA
    EQCAT -->|Rfcmp| RFCMP
    EQCAT -->|Pfcmp| PFCMP
```

`EQCAT` は `EQPCAT` の機器仕様（カタログ）の一覧、`EQSYS` は `SYSCMP` で実際にシステムに置いた機器の種類別の一覧。
各機器の `Cat` はカタログ（`○○CA`）を直接ポインタで指す。標準圧縮機特性 `RFCMP`（`reflist.efl`）とポンプ・ファンの部分負荷特性
`PFCMP`（`pumpfanlst.efl`）は `EQCAT.Rfcmp`・`Pfcmp` に読み、`REFACA.rfc`・`PUMPCA.pfcmp` がその要素を指す。
`HPCH`（冷房・暖房の定格能力）は `REFACA` だけが持つ。`ACS` は冷温水コイル `HCC` の処理熱量の係数で、`Et`・`Ex`・`Ew` として値で持つ。

`FLIN`・`HCLOAD`・`VALV`・`QMEAS` はカタログを持たない。各機器は `Cmp`（`*COMPNT`）で自分のシステム要素を逆参照し、
`COMPNT.Eqp` から機器へ戻れる（図 4）。`EQSYS.Cnvrg` は合流要素の一覧。
入力負荷仮想機器 `GLOAD` は C 版でも初期化と解放だけで計算に使われておらず、Go では `EQSYS.Gload` と型定義をコメントアウトしてある
（`eeslism/eqptyp.go:836`、`:936`）。図には載せていない。

| 定義 | 場所 |
|---|---|
| `EQCAT` / `EQSYS` | `eeslism/eqptyp.go:890` / `:911` |
| `QMEAS` / `ACS` / `EVACCA` / `EVAC` | `eeslism/eqptyp.go:5` / `:64` / `:68` / `:79` |
| `DESICA` / `DESI` / `THEXCA` / `THEX` | `eeslism/eqptyp.go:101` / `:113` / `:145` / `:160` |
| `VAVCA` / `OMVAVCA` / `STHEATCA` / `STHEAT` | `eeslism/eqptyp.go:229` / `:237` / `:243` / `:252` |
| `VAV` / `OMVAV` / `HCCCA` / `HCC` | `eeslism/eqptyp.go:286` / `:309` / `:319` / `:327` |
| `BOICA` / `BOI` / `RFCMP` / `HPCH` / `REFACA` / `REFA` | `eeslism/eqptyp.go:362` / `:382` / `:408` / `:419` / `:434` / `:450` |
| `COLLCA` / `COLL` / `PIPECA` / `PIPE` | `eeslism/eqptyp.go:490` / `:503` / `:530` / `:538` |
| `STANKCA` / `STANK` / `HEXCA` / `HEX` | `eeslism/eqptyp.go:569` / `:590` / `:654` / `:662` |
| `PFCMP` / `PUMPCA` / `PUMP` / `FLIN` / `HCLOAD` | `eeslism/eqptyp.go:684` / `:691` / `:705` / `:727` / `:763` |
| `PVCA` / `PV` | `eeslism/eqptyp.go:849` / `:864` |
| `VALV` | `eeslism/eepath.go:425` |

---

## 7. 旧 PNG からの変更点

`eeslism_data_structure.png`（2023-08、C 版の構造体）と今の Go コードの違い。

| 項目 | 旧 PNG | 今の Go |
|---|---|---|
| 矢印の向き | 部品 → 持ち主 | この文書は持ち主 → 部品（フィールドの向き） |
| モデル全体の入れ物 | 無い（C 版 `main()` の局所変数） | `Model`（`eeinput_s.go:682`）と `simRun`（`e79.go:732`）。入力は `InputDocument` → `Building` を通る（図 1） |
| `RZONE` | 独立した箱 | Go に無い（C 版 `build.h:630` の型と `blrzone.c` の `Rzonedata`・`Rzonetotal` はあるが、C 版でもどこからも呼ばれていない） |
| `GLOAD` | `EQSYS` の下 | C 版でも計算に使われていない。Go では型ごとコメントアウト（`eqptyp.go:836`） |
| `SYSEQ` | 独立した箱 | フィールドの無い空の構造体。`simRun.Syseq` として `Syseqv` に渡るだけ |
| `CLTIF` | `CONTL` の下 | 誤記。正しくは `CTLIF` |
| `CONTL` / `CTLIF` の説明 | 「動的窓の制御」 | 誤り。`CONTL` は経路・機器・弁・設定値などを切り替える汎用の制御。動的窓に使うのは `RMSRF.Ctlif` だけ |
| `CTLTYP` | `CTLIF`・`CTLST` と並ぶ箱 | `CTLIF`・`CTLST` の中に値で入る左辺・右辺の型 |
| `EDAY` | `RMSRF` の下 | `RMSRF` は `QDAY`・`SVDAY`（`SQi`・`Tsdy`）だけ。`EDAY` は `RDPNL.mtPVdy` と機器（`Edy`・`MtEdy` など） |
| `PELM` → `COMPNT` | 点線 | 実線（`PELM.Cmp` は `*COMPNT`） |
| `PELM` と `PLIST` | `PELM` → `PLIST` | `PLIST.Pelm` が `PELM` を持つ（`PELM` に `PLIST` への参照は無い） |
| `PLIST` と `MPATH` | `PLIST` → `MPATH` | 主は `MPATH.Plist`。`PLIST.Mpath` は逆参照 |
| `ELIN` → `COMPNT` | `ELIN` から `COMPNT` へ | `ELIN` に `COMPNT` への参照は無い（`COMPNT.Elins` が持つ。`ELIN.Upo` は上流の `ELOUT`） |
| `ACS` | 独立した箱 | `HCC.Et`・`Ex`・`Ew`（値） |
| `WALL`・`SNBK`・`EXSF` の参照 | 区別なし | `RMSRF` からは添字（`wd`・`sb`・`exs`）で参照する。ポインタではない |
| `PRQLIST` | `ESTL` の下 | Go に無い（C 版 `eps.h` にだけある）。`ESTL` の下は `CATNM` と `RQLIST` |
| `DFWL` | 独立した箱 | 部位ごとの既定壁体の番号。`buildModel` の局所変数（`eeinput_s.go:1633`） |
| `TMDT` | 独立した箱 | `VCFILE` の時刻データを読むときの作業用（`eevcdat.go:374` の局所変数、`tmdata`） |
| `BMLST` | 独立した箱 | 壁体の材料リスト（`wbmlist.efl` と入力の材料）。`buildWall` が作り `Walli` に渡す（`blinit.go:424`） |
| `VPTR` | 独立した箱 | 制御・スケジュールの名前解決の結果。値は `CTLTYP` に写り、モデルには残らない |
| `SIMCONTL` の下 | `VCFILE`・`LOCAT`・`WDPT` | ほかに `DAYTM`（`Simc.Daytm`）と実行中の状態 `Simc.Runtime` |

C 版の構造体の対応は、C 版のヘッダ（`open_eeslism/includes/*.h`）と同名の Go の型で確かめられる。
