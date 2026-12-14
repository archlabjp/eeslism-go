# C版初期化子の一括突合監査(「第2の Datintvl」探し)

実施日: 2026-07-31(コミット 0260804 時点)

## 背景

C版 `int Datintvl = 10;` が Go 移植時に `var Datintvl int`(=0)と初期化子が脱落するバグが
3年間潜伏していた(fe319b6 で修正)。同型のバグ(初期化子の脱落・値の相違)が他にないか、
C版の初期化子付き宣言を機械抽出して Go 版と全数突合した。

## 1. 監査した範囲と方法

**対象**: C版 `open_eeslism/Source/`(129 *.c ファイル、50,022行)+ `includes/*.h`
⇔ Go版 `eeslism/`(146ファイル)

**機械抽出**(コメント除去+複数行宣言結合対応のスクリプトで全 *.c を走査): 計 **439宣言**
- ファイルスコープ初期化子: 17件(非ゼロ10)
- 関数内 static: 108宣言子(非ゼロ初期化18、ゼロ初期化44、初期化子なし=状態保持46)
- 関数ローカル初期化子: 314件(非ゼロ99、ゼロ215)

**補完スイープ**: ポインタ宣言子初期化 7件、配列テーブル初期化 7件、数値 `#define` 定数(約38個)、
`lib/valinit.c`(511行)の全代入 vs Go `valinit.go` の New系関数。

**判定方法**: 各候補の C版での使われ方(初回のみ初期化か、ループ間の値引き継ぎの有無)を確認し、
Go版対応(package変数 / SIMCONTL の State構造体 / ローカル化 / append再構造化)の初期値・
セマンティクスと突合。ゼロ初期化(=Go ゼロ値等価)はスキップ。

## 2. バグ判定(挙動差あり): 1件

### 【バグ】`Intgtsup` — static 配列のローカル化漏れで2回目呼び出しが panic

- **C**: `Source/lib/spline.c:26-27` — `static double x[14], y[14]; static int ic = 0, n;`。
  初回(`ic==0`)に `n=13`、`x[]`(通日)、`y[]`(月別給水温度)を構築し、
  **static なので2回目以降も保持**。毎日の給水温度をスプライン補間して返す。
- **Go**: `eeslism/spline.go:34-55` — 配列と n を**すべてローカル化**したのに、
  `Simc.IntgtsupState.ic` の初回ガードだけ残存。**2回目以降は初期化ブロックがスキップされ
  `n=0`・`x,y=全ゼロ`のまま `spline()` を呼ぶ**。
- **帰結**: `spline()` 内 `r[n-1]` = `r[-1]` で **index out of range panic**
  (手前の `g[1]=h[1]/b[1]` も 0/0=NaN)。C版は正しく補間値を返す。
- **発現条件**: GDATA FILE 行の `-intgtsupw` オプション(`Wd.Intgtsupw='Y'`)使用時、
  日次の `Wd.Twsup = Intgtsup(...)`(wdread.go:168)の2回目で必ず落ちる。
- **テストカバレッジ**: 比較テストに `-intgtsupw` 使用ケースなし。
  `spline_test.go` の `TestIntgtsup`/`TestIntgtsup_MultipleCallsWithSameData` は
  **t.Skip 済み**(皮肉にも複数回呼び出しテストがスキップされていた)。
  Datintvl と同じ「未使用オプション経路の潜伏バグ」。

## 3. 要精査: 3件

### 【要精査A】`Dayweek()` 内ローカル `DAYweek` テーブルの第8要素が `""`(C は `"Hol"`)

- C: `e79.c:76` グローバル `DAYweek[][4] = {...,"Hol"}` を `eschdata.c:57` の Dayweek() が参照。
- Go: `eeslism/eschdata.go:34` が関数ローカルで `[8]string{...,""}` と**再定義してシャドウ**
  (package レベル `e79_var_and_consts.go:72` は `"Hol"` で正しい。Schtable 側は package 版参照で無事)。
- 挙動差: WEEK 指定で開始曜日に `"Hol"` を書いた場合のみ、C は id=7、Go は id=0(=Mon扱い)で
  年間曜日割付が変わる。通常入力(実在曜日指定)では発現しない。

### 【要精査B】`COMPNT.Airpathcpy` のデフォルト値が C と逆

- C: `lib/valinit.c:86` `airpathcpy = ' '`(**コピーしない**が既定)。
  Go: `valinit.go:162` `C.Airpathcpy = true`(**コピーする**が既定)。
- 明示設定サイトは両版 1:1 で一致することを全数確認(mceqpcat/eesyselmalc/eecmpdat/flindat)。
- **残差 = 明示設定のない直接定義型 QMEAS / VALV / TVALV**。空気経路にこれらが載る入力では、
  湿度経路(`.x`)へのコピー判定(eepathlib_s.go:351 vs C eepathlib_s.c:469)で経路構成が変わる。
- `tests/comparison/testdata/L2_equipment/qmeas/qmeas_air_testbdata0.ewk` はまさに該当入力だが、
  c_output/go_output とも存在せず比較テスト未参加 — 未検証領域。

### 【要精査C】円周率定数の系統差(影響は極微)

- C は日影・座標・乱数系で `M_pai = 3.14159265`、Go は `math.Pi`
  (COORDNT.go/EOP.go/GRPOINT.go/RAND.go)。相対差 ~1.1e-9。
  実害はほぼゼロだが「C と一致させる」方針とのずれとして記録。
  なお C 内部でも `PI=3.141592654` と `M_pai` が不一致(C側コメントにも記載)。

## 4. 等価と確認した主要なもの

- **主要フローの非ゼロ初期化子(全一致)**: e79.go の monten=1000・DE=100.0・gpn=50・
  Datintvl=10(修正済み再確認)、dtm=3600、物理定数群、UNIT="SI"、package版 DAYweek
- **関数内 static(108宣言子)**: State構造体移設は概ね忠実 —
  RoomdayState{INAN,INAN}、HelmdyState{-1}、SolposState{25.0}、FotinitState{'i'}、
  weatherdtState{ptt:25}、recl=82(両版とも初回に必ず上書き=死初期値)等すべて一致。
  print系カウンタ約30個は NewSIMCONTL で明示初期化済み
- **関数ローカル非ゼロ(99件)**: bltcomfrt の PMV/SET 定数群約60件を含め全等価
- **valinit.c 全代入**: Airpathcpy(要精査B)を除き一致(FNAN/-999 系、flrsr=0.3 等)
- **#define 定数**: TANK_EMPTMP/-777、NOP/-1、TEMPLIMIT/-273.16、pmax/200 一致。
  FNOP は C=-999.9 vs Go=FNAN=-999.0 の既知乖離(reentrancy_coverage_audit の
  Boiene センチネル所見と同根)を再確認 — 消費側は同分岐となり実害なし

## 5. 監査の限界

1. ゼロ初期化ローカル215件はスキップ(スコープ変化までは全数検証していない)
2. 機器カタログ既定値(mcxxx の代入)はスポットチェックのみ
3. パーサの append 再構造化箇所は「比較テスト通過」を傍証としている
4. 数値 `#define` のみ突合(文字列マクロ・条件コンパイルは対象外)

## 結論

「第2の Datintvl」は **1件実在**(`Intgtsup`)。値相違クラスとして DAYweek `"Hol"` 欠落と
Airpathcpy デフォルト逆転の2件が要精査。それ以外の439宣言+補完スイープは C版と等価。

## 対応結果(2026-07-31)

監査で挙げた3件はすべて対応済み。

| 項目 | 対応 | コミット |
|---|---|---|
| Intgtsup の static ローカル化漏れ | `intgtsupStateT` に n/x/y を追加。C版spline.cを直接リンクした参照値と全点ビット単位一致。Skipされていた2テストを有効化(修正前はpanic FAILする回帰テスト) | `cbba2cd` |
| Dayweek() の `"Hol"` 欠落 | ローカル再定義を削除し package 版参照に統一。回帰テスト eschdata_test.go を新設 | `9a461e2` |
| Airpathcpy デフォルト逆転 | C版に合わせ false に変更。QMEAS/VALV/TVALV/OMVAV は PELM を生成しないためデフォルト値は両版とも参照されない(デッドデフォルト)ことを机上・実測の両方で確認済み。将来のタイプ追加時の地雷除去が目的 | `28455a5` |

### 派生して発見・修正した問題

監査の対象外だったが、上記対応の検証過程で判明したもの:

- **制御条件式の名前解決失敗で panic**(`4285af7`) — `ctlvptr` 失敗時に `vptr.Ptr` が nil になるが、
  Go版は型アサーションで panic していた。C版は素のポインタ代入で NULL が入るだけで落ちない。
  カンマOK形式で C版の挙動を再現(5箇所)。
- **C版 `eesprera` の「裸の `!` 行が次行を食う」バグ**(`6c6cf4f`) — `fscanf(fi," %s ", s)` の
  書式末尾の空白が改行まで読み飛ばすため、`!` だけの行の次行が丸ごと消えていた。
  この結果 **L4_annual と radiant_floor の C版基準値が退化**しており、
  比較テストが気象データしか見ずに空虚に PASS していた。修正後、L4_annual の比較値は
  Physics 14,981,674値(最大相対誤差 0.0096%)、radiant_floor は 0→128,397値(差異0件)になった。

## 追記(2026-12-14)

- **要精査C(円周率)は解消した**: 日影・座標計算(`EOP.go`・`CINC.go`・`GRPOINT.go` など)の円周率を C版の
  `M_pai = 3.14159265` とマクロ展開どおりの演算順にした(767784f)。太陽位置・外表面の方位傾斜・地中温度などで
  C版が使う `double PI = 3.141592654` も同じ値の変数で計算するようにした(a139242)。
- **要精査Bで「比較テスト未参加」とした `qmeas_air_test` は、いまは比較に参加している**
  (`tests/comparison/testdata/L2_equipment/qmeas/variants/qmeas_air_test` に C版基準値があり、`TestComparisonBytes` が比べる)。
