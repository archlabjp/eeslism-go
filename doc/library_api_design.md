# ライブラリ API 設計方針

策定日: 2026-07-31

> **この文書の読み方(2026-12-14 追記)**: この文書は方針と、各段階の作業記録を追記で重ねたものである。前の節には、後の段階で
> 変わった・済んだ記述がそのまま残っている。主なものには「(2026-12 注記)」を添えた。いまの入力の経路(テキストもすべて
> `Building` を通る)は「buildModel の Building 直受け(段階②)」「経路の一本化(段階③)」、結果の取り出しは
> 「計算結果の取り出し(OnStep・ReadES)」を参照。比較テストの現状は `CLAUDE.md` の「Testing Strategy」節と
> `doc/test_coverage_audit_2026-12.md`。

## 目的

ファイルやテキスト表現を介さず、**Go の構造体でモデルを渡し、結果も構造体で受け取る**
形で EESLISM を利用できるようにする。

```go
model := eeslism.Model{ /* Go の構造体 */ }
result, err := eeslism.Run(model)   // 結果も Go の構造体
```

現状の唯一の入口は `Entry(inFile string, eflPath string) error` で、入力は `.txt`、
出力は `.es` ファイル、結果を呼び出し側が受け取る手段がない。

> (2026-12 注記)上の `eeslism.Run(model)` が result を返す例と「入口は `Entry` だけ」は、策定時(2026-07-31)の構想と現状である。
> 2026-12-14 時点の入口は次のとおり(シグネチャは `eeslism/e79.go`・`eeslism/building_run.go` で確認):
>
> ```go
> func Entry(InFile string, efl_path string) error                                          // 互換の入口
> func EntryWithOptions(InFile string, efl_path string, opts EntryOptions) error
> func EntryContext(ctx context.Context, InFile string, efl_path string, opts EntryOptions) error // CLI(main.go)が使う
> func Run(ctx context.Context, b *Building, opts EntryOptions) error                         // Go の構造体 Building から計算
> func ParseBuilding(r io.Reader, opts EntryOptions) (*Building, error)                      // テキストを Building に読む
> ```
>
> `Run` は結果を戻り値では返さない。結果は `EntryOptions.Output`(`MemOutput` 等)に書かれた `.es` を `ReadES` で読むか、
> 毎時間ステップのコールバック `EntryOptions.OnStep` で受け取る(下記「計算結果の取り出し(OnStep・ReadES)」)。

## 中核となる設計判断

### 判断1: テキストパーサも同じ DTO を通す【最重要】

```
.txt ──[パーサ]──┐
                 ├→ DTO ──[構築]──→ 内部モデル ──[実行]
ユーザーのGoコード ┘
```

DTO → 内部モデルの構築処理を、**テキスト経路とプログラム経路で共有する**。

**理由**: パーサを現状のまま残して DTO 経路を横に生やすと、比較テストが新経路を
一度も通らない。数値一致が存在意義のプロジェクトで、検証されない第二の構築経路を
持つのは危険で、静かに乖離する。共有すれば 97 ある比較ケースが毎回 DTO→構築を
叩くため、プログラマティック経路の C版パリティが自動的に担保される。

**副次的利点**: DTO がそのまま JSON/YAML にシリアライズできるため、
まともな設定フォーマットが無料で手に入る。

### 判断2: 入力は階層化、出力は並列(非対称でよい)

**入力側は階層化**する(判断1)。構築の結線が壊れやすく、経路共有の利益が大きいため。

**出力側の `.es` ライタは DTO 経由にしない**。あれは C版とバイト単位で比較されている
出力であり、経路を変えると書式が壊れるリスクだけがあって得るものがない。
結果 DTO は `.es` ライタと**並列に**、同じ内部状態を読む第二の射影として置く。

非対称だが理由が異なる。入力側は「構築を共有したい」、出力側は「既存経路が
バイト検証されているから触らない」。

### 判断3: 結果 API は毎ステップのフックを基本形とする

年間計算は30分刻みで 17,520 ステップ × 19室。全ステップ全変数を構造体で保持すると
GB 級になる(`annual_test_rm.es` はテキストで 22MB)。

したがって「全結果を返す」は素朴には成立しない。**毎ステップのフックを基本形**とし、
何を残すかは呼び出し側が決める。全部集める版はその上の便利関数として置く。

日積算・月積算(`SVDAY`/`QDAY`/`EDAY`)は現状 print 経路の副産物として計算されている
ため、射影の対象に含めるか別途持つかを別途判断する。

→ 実装: `EntryOptions.OnStep`(毎ステップのフック)と、計算後の `.es` を表として読む `ReadES`。
下記「計算結果の取り出し」参照。日積算・月積算は射影に含めず、`_dr.es`・`_dc.es` 等を `ReadES` で読む。

## DTO の設計原則

- **内部構造体を公開 API にしない。** `RMSRF` は182フィールド中83が private で、
  名前も C 由来(`Nk`, `ble`, `mrk`, `emrk`)。公開契約にすると C版パリティのための
  内部リファクタ自由度が永久に失われる。
- **DTO はポインタではなく名前と値を持つ。** スケジュール参照は
  `&Schdl.Val[k]` ではなく**スケジュール名の文字列**で保持し、構築時に名前解決する。
  これによりアドレス共有の危険を DTO 利用者から隠蔽する。
- **DTO は同一パッケージに置く**(CLAUDE.md「全コードを `eeslism` パッケージに集約」)。
  将来的に公開 API パッケージを別に切る場合は CLAUDE.md の方針変更を伴う。

## 移行順序

セクション単位で段階導入する。各段階で比較テストが通ることを確認しながら進める。

| 順 | セクション | 規模 | 位置づけ |
|---|---|---|---|
| 1 | EXSRF | 小 | **パターン確立**。全ケースが使うのでカナリアとして最適 |
| 2 | WALL / WINDOW / PCM | 中 | データ寄りで結線が薄い |
| 3 | ROOM (+RAICH/VENT/RESI/APPL) | 大(1100行) | **試金石**。データの素直さと結線の複雑さの両方を含む |
| 4 | EQPCAT / SYSCMP | 大(560行) | 機器カタログとインスタンス対応付け |
| 5 | CONTL | 中 | 制御。名前解決が絡む |
| 6 | **SYSPTH (`Pathdata`)** | 最大(881行) | **最後**。トークン解釈と結線が最も不可分 |

`Pathdata` には自然な切れ目がある。トークン読みと、経路グラフ構築＋流量方程式の
構造解析(`pflowstrct`)は概念的に別物で、後者は既に「パースではなく導出」。ここが割線。

### 確立した規範(以降のセクションはこれに従う)

EXSRF(第1段)で決めたもの:

- **ファイル配置**: DTO の型定義は `eeslism/dto_<section>.go`。`parse<Section>` /
  `build<Section>` は **C 版に対応する既存ファイル**(`Exsfdata` なら `eebslib.go`、
  `Walldata` なら `blinit.go`)の元関数の直下に置き、C 版 `.c` との読み比べを壊さない。
  テストは `dto_<section>_test.go`。
- **関数**: `Xxxdata(...)` は `build<Section>(parse<Section>(section), ...)` の
  1行合成にする。C 版対応の関数名は消さない。
- **役割分担**: `parse` は字句解釈のみ(名前解決・既定値適用・派生量計算をしない)、
  `build` が名前解決・既定値適用・派生量計算を全部持つ。
- **Optional な数値**: 既定値が文脈依存の項目は `*float64`(nil=未指定)。
  参照ポインタではなく Optional の表現なので「DTO はポインタを持たない」原則と両立する。
- **多形の値**: 数値/予約語/スケジュール名/内部変数名が同じ位置に書ける項目は、
  `AloSpec` のように種別タグ付きの小さな struct にする。
- 詳細は `eeslism/dto.go` の冒頭コメントを参照。

WALL(第2段)で追加したもの:

- **単位はテキストのまま**。入力ファイルが mm なら DTO も mm、カタログが kJ/m3K なら
  DTO も kJ/m3K。単位変換は `build` の仕事(`WallLayer.Thickness` は mm、
  内部モデル `WELM.L` は m)。「DTO は入力ファイルの意味論をそのまま写す」の帰結。
- **カタログ(外部ファイル)も DTO にできる形にする**。`wbmlist.efl` は
  `parseWbmlist` で `[]WallMaterial` にし、`buildWall` の引数として渡す。
  加えて `WallInput.Materials` に同じ型のリストを持たせ、**カタログファイル無しでも
  DTO だけで壁体を定義できる**ようにした(`buildWall(in, nil, ...)`)。
  種別タグ付き struct(`AloSpec` 方式)にしなかったのは、テキスト書式に物性値を
  直接書く構文が無く、「名前で引く」しか存在しないため。カタログ自体を値にすれば
  プログラマティック利用の要求は満たせる。
- **セクション間参照は名前で持つ**(PCM 参照の規範)。WALL の層が参照する PCM は
  `WallLayerPCM{Name, Rate}` として**名前**で保持し、`build` が
  `Rmvls.PCM` から引き当てる。スケジュール参照(EXSRF)と同じ扱い。
  そのために、材料コードに埋め込まれた `code(PCMname_rate)` の**字句解釈を
  `Walli` から `parseWallLayer` へ移し**、`WELM` に `PCMName`/`PCMRate` を足した。
  「build に渡す内部構造体へ文字列を再シリアライズして内部関数に再パースさせる」
  のは避ける。
- **順序を持つ入力はリストのまま持つ**。層構成は `[]WallLayer` で、
  発熱面位置 `<P>` も「擬似層」としてリストの要素にする。位置情報を
  添字フィールドに落とすと、屋根/天井の層順反転と二重管理になる。
- **重複キーの検証結果(WALL)**: C 版 `blinit.c` の壁体行は
  「`=` を含むトークン → 逐次代入」「含まないトークン → 層リストに追加」の
  2 系統だけで、代入に副作用が無い(`Rcoloff` の `Kcoloff=1/Rcoloff` も
  同じ値からの導出)。したがって重複キーは C 版も DTO も後勝ちで一致し、
  EXSRF の `alo=` のような「DTO では表せない中間状態」は生じない。
  層(`<P>` の重複を含む)はリストなのでそのまま表現できる。
  検証は `TestParseWall_DuplicateKeyIsLastWins`。
- **派生量は DTO に出さない**(EXSRF の Cwa/Swb と同じ)。`Walli` による
  節点別 `res`/`cap` への展開、集熱器の `Kcu`/`Kcd`/`ku`/`kd`、`PVwallPreCalc` は
  すべて `buildWall` の後段に置き、DTO は層の記述だけを持つ。

WINDOW/SUNBRK/PCM(第2段の残り)で追加したもの:

- **presence が意味を持つ入力は `*float64` が必須**。SUNBRK の `typstr` チェックは
  値ではなく「どのキーが書かれたか」を見る。`float64` にすると `T=0.0` と未指定が
  潰れて袖壁の左右判別(Type 2/3/4, 6/7/8)が壊れる。EXSRF の「既定値が文脈依存
  だから Optional」とは**別種の Optional 動機**。
- **エントリをまたぐ状態(carry-over)は build の責務**。SUNBRK の `type` は C 版で
  ローカル変数がループ外にあるため、省略時に直前エントリのタイプを引き継ぐ。
  `parse` は各行を独立に読み、`build` がループ変数として引き継ぎを再現する。
- **意味検証は build、字句検証は parse**。SUNBRK の `code[7]` による入力チェックは
  DTO のフィールド presence から `build` 側で再構成できた。中間表現を再シリアライズ
  して内部関数に渡し直すのは避ける(WALL の PCM 参照と同じ発想)。
- **外部ファイル依存は2パターンある**。WALL のカタログ(1ファイル・全セクション共通)は
  「内容を parse して DTO の値で渡す」で足りたが、PCM のテーブルは**入力に書かれた
  名前で任意個のファイルを引く**ため `build` に `fs.FS` を注入する形が要る。
  規範: ①`XxxInput` に内蔵カタログを持つ(最優先) ②`build` に `fs.FS` を渡す
  ③`nil` 可。気象・VCFILE も同型に落とせる。
- **`fs.FS` 注入で `os.DirFS` を安易に使わない**。`os.DirFS` は `..`・絶対パスを
  `fs.ValidPath` で弾き `*PathError.Path` を書き換えるため、既存の `filepath.Join`
  挙動とエラーメッセージが変わる。3行のラッパを置く(`pcmTableDir` 参照)。
- **番兵値は build の責務**。C 版は未入力を `-999.0` で表し検出側が警告を出す設計。
  DTO は `nil`、`build` で `FNAN` 代入とする。
- **`dsn` 引数はセクション名リテラルなので build に渡さない**(`Exsfdata`/`Snbkdata`)。
- **`strncmp` 前方一致の全キー突合は必須手順**。WALL の `apmax`/`apamax`、
  PCM の `nWeight`/`nWieght` と、**2セクションで綴り誤りを検出**した。
  WINDOW は `t`/`B`/`R` が先頭1文字比較という強い前方一致だった。
  C 版が `"b="` のように `=` 込みで比較している箇所は「後続キーとの衝突回避」の
  シグナルなので見落とさないこと。
- **`parse`/`build` 分割は診断メッセージの出力順を変える**(従来はエントリごとに
  「警告→チェック」が交互、分割後は「全警告→全チェック」)。stdout は allowlist
  照合のみで順序非依存なので安全。
- **検証は `go_output` の再生成が必須**。`TestCompar*` の大半は保存済み `go_output` と
  `c_output` を突き合わせるだけで `Entry` を再実行しないため、**構築経路の変更は
  この安全網を素通りする**。`regenerate_c_output.sh --both --all-variants` で
  再生成し、変更前の `go_output` とバイト比較すること(第2段では1871ファイルの
  一致を確認した)。
  (2026-12 注記)当時の記述。保存済み `go_output` と突き合わせる旧 `TestComparison_*` は 2026-12 に廃止した(db5c852)。
  いまは `TestComparisonBytes` が今の Go 版を実行して C版基準値とバイト比較するので、構築経路の変更もそのまま検査される。
  Go 版の全出力の回帰チェックは `tests/comparison/snapshot.sh check`。

ROOM(第3段)で追加したもの:

- **入口の形はセクションの構造で決まる**。ROOM は室が行頭 `*` で閉じる2階層構造のため
  `GetSection()` 一本では ROOM セクション全体を取れず、`Roomcount` による2パス走査が
  必然。WINDOW で成立した「pre-count → append 化」は室リストには適用できないので、
  代わりに `Rmsrfcount`(部位数の事前カウント)側を DTO 由来に置き換えた。
- **carry-over には2種類ある**。「値の引き継ぎ」(SUNBRK の `type`、ROOM の
  `dexsname`/`dnxrname`/`sfemark`)は **build** の責務。一方
  **「どの文法 production に入るかを決める字句状態」**(ROOM の `compnameStart`、
  読み取り中の `ble`)は **parse** の責務。後者を build に回すと DTO に生トークンを
  残すことになり、DTO 化の意味が失われる。
- **診断メッセージが生トークンに依存する箇所は置き換えが要る**。ROOM の
  `Room=%s (%s) --- <論理行>` は DTO に生トークンが無いため、部位を特定できる
  情報(`roomSurfaceLabel()`)に置き換えた。
- **DTO 化はテキストで到達不能な機能を救うことがある**。ROOM の `Fij`(形態係数の
  直接入力)は Go 版のテキスト経路では実質機能していない(論理行を読み終えた位置から
  読むため)が、DTO 経路なら `FormFactorN`/`FormFactors` で指定できる。
  parse 側はテキストの挙動をそのまま維持した。
- **比較テストが届かない領域は DTO 単体テストで埋める**。ROOM で実データが使うキーは
  14種のみで、`e=` `r=` `A=` `alr=` `MCAP=` `CM=` `fsolm=` `flrsr=` `Hcap=` `Mxcap=`
  `sw=` `Ndiv=` `PVcap=` `OTc=` `Fij` `rsrnx` `if` `*sfe` `*shd` の19種は
  **比較テストが一度も通らない**。この空白を `dto_room_test.go` で全件埋めた。
  安全網の役割分担として明文化しておく。

EQPCAT/SYSCMP・CONTL・SYSPTH(第4〜6段)で追加したもの:

- **外部ファイル依存の判定基準は「ファイル名が固定か / 入力に書かれた名前で任意個引くか」**。
  EQPCAT は固定名2ファイル(`reflist.efl`/`pumpfanlst.efl`)なので WALL 型(値渡し)で足り、
  `fs.FS` は不要だった。
- **名前解決は「ポインタ / 添字 / nil 許容」の3列で表にする**。SYSCMP は添字(`Ncat`/`Neqp`)と
  ポインタが混在、CONTL は**全部ポインタかつ nil 許容**(フォールバック連鎖の最後で
  失敗しても nil を入れて続行する)、SYSPTH は**全部ポインタで添字ゼロ**。
  添字方式は DTO のエントリ順が内部モデルを変えるので doc に明記が要る。
- **carry-open の第3分類「カーソル」には3つの型がある**: エントリをまたぐサブ構造
  ポインタ(EQPCAT の REFA)、行内の文法状態(ROOM の `compnameStart`)、
  **次の1要素にだけ効く文脈**(CONTL の `LOAD`/`-e`)。3つ目は
  「消費される文脈は、消費される側の要素にコピーして持たせる」。
- **順序のある属性と順序のあるリストが同じ入れ子に混在する場合、属性を先に確定させる**
  (SYSPTH の `-sys`/`-f`)。これで記述順依存が消える。
- **巡回グラフを作るセクションのテストは cmp ではなく決定的テキスト射影で比較する**。
  `MPATH↔PLIST↔PELM↔COMPNT↔ELOUT` は巡回参照するため `cmp.AllowUnexported` が使えない。
  DTO 側は全フィールド比較、構築結果は射影(`pathGraphDump`)で比較する二段構え。
  ROOM/COMPNT までは cmp が使えたが SYSPTH で限界が来た。
- **C版の `sscanf` は前方一致であることを常に疑う**。`%lf` は `"0.05)"` から 0.05 を読む。
  `strconv.ParseFloat`(完全一致)へ素朴に置換すると挙動が変わる。
- **C版のバグを DTO に写すか、DTO を正しくするかの判断基準**: 実データ非到達なら
  C 忠実にしてテストで固定する(SYSPTH の `%[^)]` を `[` の終端に使うコピペバグ)。
  DTO を手で組む利用者だけが正しい書き方をできる、という折衷になる。
- **`Xxxcount` 系(pre-count)は DTO 化で完全に死ぬ**。SYSPTH の
  `Mpathcount`/`Plcount`/`Pelmcount` は移植時点で既に未使用だった。
- **stdout 差分は「全入力総当たり + 変更前バイナリ」で測る**。`git worktree add HEAD` で
  変更前バイナリを作り97ケースの stdout を diff するのに約5分。allowlist は
  「想定外を弾く」だけで「**欠けている出力**」は検出できないので、この総当たりが要る。
- **`parse`/`build` 分割で「診断メッセージが C の破壊的パースの副作用に依存する」問題が出る**。
  C は `key=value` を `*st='\0'` で切り詰めてからキー比較するので、エラー出力が
  `Qmax`(`=` の手前まで)になる。DTO 化すると reader が非破壊になるため、
  完全一致には「reader が消費したトークン」を戻り値に含める設計が要る。

残セクション(第7段: GDAT/VCFILE・スケジュール系・日影幾何)で追加したもの:

- **GDAT は入力モデルではなく `RunOptions`**。洗い出した結果、GDAT がモデル構造体に
  書くのは `Tinit` の1つだけで、残りは全て `SIMCONTL`/`WDAT`/出力フラグだった。
  `Tinit` も「壁体の物性でも室の属性でもなく、`RUN` 行に計算期間と並んで書かれ、
  期間に応じて変えるもの」なので実行条件と判断した。
- **入口が `GetSection()` でなくても分割の形は変わらない**。前処理(`Eespre`)が
  セクション本文を別文字列へ切り出す場合でも `NewEeTokens(<その文字列>)` を渡せばよい。
  判断すべきは「トークン列の出どころ」だけ。
- **所有権のある実体スライスは build の最後で確定サイズ確保 + 静的検査で守る**。
  `SCHDL.Val`/`Isw` のような要素アドレス共有は型で表現できないので、
  ①確保を1メソッドに集約 ②`len==cap` を assert ③**パッケージ全ソースを正規表現で
  走査して `append`/`make` の出現箇所を allowlist する**テスト、の3点セットが有効。
- **`GetLogicalLine()` の戻り値には終端 `;` が含まれる**。要素を数えるときの落とし穴で、
  SCHTB では `DSCH.N`/`DSCW.N` が C版より1大きくなっていた。
- **キー解析の暗黙規則は `strncmp` だけではない**。SCHTB は全て `strcmp` だが、
  前方一致の代わりに**「特定文字の有無による要素分類」**(`strchr(s,'-')`/`strchr(s,'(')`)
  という別種の規則があった。`strncmp` 突合と同じ密度で洗う必要がある。
  一方 `DATAIN.c` は `strcmp` 85件のみで `strncmp`/`strchr`/`strstr` ゼロ
  ——「無かった」ことの確認も成果で、ファイル単位で先に判定すると突合コストが下がる。
- **`fs.FS` 注入では読み込み後に必ずメモリ上の `io.RuneScanner` に載せる**。
  `*os.File` を直接 `fmt.Fscanf` に渡すと、Go の `fmt` が `io.RuneScanner` 非実装の
  Reader に対し呼び出しごとに使い捨てバッファを作って1バイト取りこぼす
  (`-dtm 3600 -Ntime 24` が `3`/`600`/`2`/`4` に割れる)。`bytes.Reader`/`strings.Reader`
  に統一すると C版 `fscanf` と一致し、FD も持たなくなる。
- **「他セクションから値を引くキー」と「同じ値を直接書くキー」の併記は
  build が正規順(間接→直接上書き)で解決する**。GDAT の `RepeatDays=`、
  COORDNT の `-exs` vs `-WA`/`-WB` の2例。
- **セクションを1つの DTO ファイルにまとめる判断基準**: 「同じ C ファイルに同居し」
  「互いに名前で参照し合う」なら1ファイル(日影・幾何6セクション)。
- **比較テストが「既定値と同じ値」を書いているケースは安全網にならない**。
  `divid_test.txt` の `DE 100 MONT 1000` は `e79.go` の初期値と同一で、
  DIVID の回帰を原理的に検出できない。基準値ケースは既定値と異なる値にすべき。
- **DTO 化は「一度も実行されていない機能」を可視化する**。VCFILE は比較テスト0件で、
  `esondat`/`esoint` が4箇所壊れたまま誰も気づいていなかった(下記)。
  **セクションごとに「比較テストが通るか」を表に持つとよい**。

#### VCFILE は現状まったく機能していない(未解決・別タスク)

(2026-12 注記)**済**。VCFILE のデータファイルを C版 `fscanf` と同じ字句・読み位置で読むようにし(0d7cb07)、
VCFILE の時刻別値でボイラの Qo と CONTL の条件式を与える比較ケース `L2_equipment/boiler_heating/vcfile_qo_test` を足した(f2c34a2)。
以下は当時の記録。

DTO 化の過程で判明。比較テストにも samples にも VCFILE を使う入力が1件も無いため
誰も踏んでいなかった。原因は2つ:

1. **Go の `fmt.Fscanf` は改行を空白として扱わない**("newlines in the input must
   match newlines in the format")。C の `fscanf` は改行も空白なので、
   **複数行にわたる `.es` ヘッダは1行目で読み取りが止まる**。
2. **Go の `fmt` はスキャンセット `%[...]` を未実装**。`esondat` の `-t`(`%[^;]`)・
   `-wdloc`、`esoint` の項目リスト(`%[^_]_%s %c %c`)が全く動かない
   (`esoint` は `Ndata>0` だと空 id を添字参照して panic)。

対処は `esondat`/`esoint`/`esdatgt` を `EeTokens` 相当の自前トークナイザに
置き換えるのが筋。比較テストへの影響はゼロ。

#### WALL の DTO 化で見つかった C 版との差異(修正済み)

DTO 化そのものでは挙動を変えず、差異を洗い出したうえで別途修正した。
どちらも実データに該当入力が無いため、比較テストの数値は修正前後で完全一致
(サマリ96行が一致することを確認)。

| 箇所 | C 版 (`blinit.c`) | 旧 Go 版 | 対応 |
|---|---|---|---|
| パネル熱通過有効度 | `st = &layer[jj][0] + 3; if (*st == ':') atof(st+1)` = **4文字目**を見る。`<P>:80.3` → 80.3、`<P:80.3>` → 既定 0.7 | 3文字目を見ていた。`<P>:80.3` → 既定 0.7、`<P:80.3>` → `ParseFloat("80.3>")` で panic | `parseWallLayer` を4文字目判定に修正。`len(tok) > 3` が C 版の `'\0'` 判定に相当。回帰テスト `TestParseWallLayer_PanelEfficiencyMatchesCVersion` |
| 最大出力温度係数のキー | `strncmp(s,"apmax",5)`(`"ap"` より先に判定) | `case "apamax"` という綴り誤り | `case "apmax"` に修正。回帰テスト `TestParseWall_ApmaxKeyMatchesCVersion` |

`strncmp` の前方一致 vs Go の完全一致という違いは `apmax` 固有ではなく
`Walldata` のキー解析**全体**の設計差である。書式仕様上の全キー(27件)について
C 版の前方一致連鎖がどの分岐に落ちるかを確認し、すべて Go の完全一致と
同じ分岐になることを検証したうえで、完全一致を維持した
(差が出るのは `apmaxXXX=` のような不正キーのみで、C 版は黙って誤代入し
Go 版は警告を出す。Go 版の方が安全なので追随しない)。

## 手を付けなくてよいもの(既にトークン非依存)

以下は既に純粋な struct→struct 関数であり、DTO 化の対象外:

`Balloc`(壁体生成)、`Elmalloc`(端子確保と相互参照、800行)、`Roomelm`(室結線)、
`Hclelm`/`Thexelm`/`Desielm`/`Evacelm`/`Qmeaselm`、`Valvinit`、`Helminit`、
`Tinit`、`Boicaint`、`Mecsinit`、および `valinit.go` の `New*` 系。

つまり ROOM/WALL/COMPNT を埋めれば、壁体生成・端子確保・室結線という
一番厄介な部分は既存関数が全部やってくれる。

## 既知の障害と対処方針

| 障害 | 対処 |
|---|---|
| `&Schdl.Val[k]` のアドレス共有(90箇所) | DTO は名前を持ち、構築時に解決。`Val` は確定サイズで確保してから配る不変条件を構築側が保証 |
| `RMSRF` 等の private フィールド(182中83) | DTO を挟むことで外部から触る必要をなくす |
| `Pathdata`/`Roomdata`/`Compodata` の癒着(計2500行超) | セクション単位で段階的に分割 |
| ~~`ResetGlobalState` が `Entry` から呼ばれていない~~ | **解決済**(`719a2e5`)。`Entry` 冒頭で呼ぶ。回帰テスト `TestEntry_TwiceProducesIdenticalOutput` |
| ~~FD の Close 漏れ(`Fwdata`/`Fwdata2`/`VCFILE.Fi`)~~ | **解決済**(`719a2e5`)。`Simc` 生成直後に `defer eeflcloseInput()`。回帰テスト `TestEntry_DoesNotLeakFileDescriptors` |
| ~~`Preexit()` の `os.Stdin.Read`~~ | **解決済**(`719a2e5`)。キー入力待ちを除去(C版 `-nstop` 常時有効と等価) |
| ~~`os.Exit` 67件~~・~~`panic` 189件~~ | **解決済**。`os.Exit` は全67箇所を `eeslismExit(code)`(`*ExitError` を値とする panic)に置換し、`Entry` の入口の defer で recover して `*ExitError{Code}` を返す(`winerror.go`)。それ以外の panic(明示的な `panic(` と実行時エラー)は同じ defer で recover して `*PanicError{Value, Stack, Func, File, Line}` を返す(下記「panic のエラー化」)。CLI は `EntryOptions.PropagatePanics` で従来どおり Go ランタイムの panic 表示・終了コード 2(snapshot 差分ゼロ)。壊れた入力の panic はファジングで洗い出して入力エラー(`*ExitError`)に直した(下記「壊れた入力のファジング」) |
| ~~気象/カタログ/VCFILE のファイル依存~~ | **解決済**。入力は `EntryOptions.InputFS`/`Input`、カタログ・気象は `CatalogFS`、出力は `Output`(`OutputFS`。`DirOutput`/`MemOutput`)で差し替えられる(下記「ファイル I/O 抽象化」) |
| ~~標準出力・標準エラーへの直接出力(`fmt.Print*` 約470件)~~ | **解決済**。実行ごとの出力先 `SIMCONTL.Stdout`/`Stderr` 経由にし、`EntryWithOptions(..., EntryOptions{Stdout, Stderr})` で呼び出し側の `io.Writer` を渡せる(下記「標準出力・標準エラーの出力先」)。例外は `FNPws`/`FNXp` の2件 |
| `Entry` が結果を返さない | 出力は既に `strings.Builder` に全量あり `Eeflclose` も破棄しない。`Entry` のシグネチャは保ち、結果を返す入口を別に設ける |

## リスク

触る対象は C版パリティに最も敏感なコードで、頼れる安全網は比較テストのみ。
2026-07-31 に L4_annual の基準値が退化して空虚に PASS していた例が見つかっており
([[doc/data_flow.md]] §5-6、`6c6cf4f`)、安全網を過信しないこと。
(2026-12 注記: この件の記録は `doc/c_initializer_audit.md` の「派生して発見・修正した問題」にある。`doc/data_flow.md` の §5-6 は
Datintvl とデバッグ print の件で、L4_annual の基準値の退化は扱っていない。)

一方、同日の修正で L4_annual の比較値が Physics 1,498万値規模に実質化したため、
安全網の精度は以前より一桁上がっている。さらに `34dc336` で
`knownBaselineAnomalies` レジストリと `TestComparisonBaselineIntegrity` を導入し、
**基準値が黙って消える/退化することを構造的に検知できる**ようにした
(基準値は `.gitignore` の `*.es` により1件も git 管理されておらず、
消えても `git status` に現れないため、この検知が唯一の防御になる)。
(2026-12 注記: その後 a769590 で `c_output/*.es` を git で追跡するようにした。年間計算の2件だけは容量のため管理外。)

## 進捗

| 段階 | 状態 |
|---|---|
| 方針策定 | 完了(本ドキュメント) |
| 1. EXSRF | 完了(`dto_exsrf.go` + `eebslib.go` の `parseExsrf`/`buildExsrf`) |
| 2-1. WALL | 完了(`dto_wall.go` + `blinit.go` の `parseWall`/`parseWbmlist`/`buildWall`) |
| 2-2. WINDOW/SUNBRK | 完了(`dto_window.go`/`dto_sunbrk.go` + `blinit.go`) |
| 2-3. PCM | 完了(`dto_pcm.go` + `blpcm.go`。`fs.FS` 注入でテーブル依存を解消) |
| 3. ROOM | 完了(`dto_room.go` + `blrmdata.go` の `parseRoom`/`buildRoom`) |
| 3-2. VENT/RESI/APPL | 完了(`dto_vent.go`/`dto_resi.go`/`dto_appl.go`) |
| 4. EQPCAT/SYSCMP | 完了(`dto_eqcat.go`/`dto_compnt.go`) |
| 5. CONTL | 完了(`dto_contl.go` + `escntldat.go`/`mcvalv.go`) |
| 6. SYSPTH | 完了(`dto_path.go` + `eepathdat.go`) |
| 7-1. GDAT → `RunOptions` / VCFILE | 完了(`dto_gdat.go`/`dto_vcfile.go`) |
| 7-2. SCHTB/SCHNM/WEEK | 完了(`dto_sched.go` + `eschdata.go`/`sched.go`) |
| 7-3. 日影・幾何(DIVID/COORDNT/OBS/TREE/POLYGON/SHDSCHTB) | 完了(`dto_shadow.go` + `DATAIN.go`) |
| `Model` 型・`Eeinput` の2段化 | 完了(`Model` = `eeinput_s.go`、`InputDocument` = `dto_document.go`。`parseInputDocument` → `applyInputDocument` → `buildModel`。GDAT/TITLE/WEEK の適用は段階2で parse から切り離した)。(2026-12 注記: `applyInputDocument` は段階③で廃止。いまの経路は `liftInputDocument` → `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)`) |
| `Run(ctx, b, opts)` 入口 | 完了(`Run(ctx, *Building, EntryOptions)`・`ParseBuilding`・`(*Building).Format`。下記「Building の計算・読み込み・書き出し(段階2)」) |
| `os.Exit`/`panic` のエラー化 | 完了(`*ExitError` / `*PanicError`。下記「`os.Exit` のエラー化」「panic のエラー化」) |
| 結果 DTO / フック | 未(2026-12 注記: **済**。`EntryOptions.OnStep` と `ReadES`(7b31520)。下記「計算結果の取り出し(OnStep・ReadES)」) |
| 標準出力・標準エラーの出力先 | 完了(`EntryOptions`/`EntryWithOptions`。下記「標準出力・標準エラーの出力先」) |
| 壊れた入力のファジング | 完了(`FuzzEntry`/`FuzzEntryRaw`、見つかった panic を入力エラーに。下記「壊れた入力のファジング」) |
| ファイル I/O 抽象化 | 完了(`EntryOptions.InputFS`/`Input`/`CatalogFS`/`Output`/`WriteWorkFiles`。下記「ファイル I/O 抽象化」) |
| context による中断 | 完了(`EntryContext(ctx, ...)` / `*InterruptedError`。下記「context による中断」) |

**全セクションの DTO 化が完了**(2026-08-01)。テキスト経路はすべて DTO を通る。
以降の残作業は「§残作業の見通し」参照。

### `Model` に束ねる入力 DTO(全23個)

`ExsrfInput` `WallInput` `WindowInput` `SunbrkInput` `PCMInput` `RoomInput`
`VentInput` `ResiInput` `ApplInput` `EqcatInput` `CompntInput` `ContlInput`
`PathInput` `SchtbInput` `SchnmInput` `WeekInput` `DayweekTable` `VcfileInput`
`DividInput` `CoordntInput` `ObsInput` `TreeInput` `PolygonInput` `ShdschtbInput`

**GDAT だけは `RunOptions`**(実行条件)として別。`DividInput`(計算精度の指定)を
`Model` に残すか `RunOptions` へ移すかは設計判断が1つ残っている
(`Nlp`/`Nop` と一体で扱われるため要検討)。

## 残作業の見通し(SYSPTH 完了時点の所見)

推奨順: **①残セクション → ②`Run` 入口 → ③エラー処理 → ④結果 API → ⑤I/O 抽象化**。
③を④より先に置くのは、結果 API を設計してから panic 方針を変えると
API のエラー契約を作り直すことになるため。

1. **残セクション**: `TITLE`/`GDAT`(+`RUN`/`PRINT`)、`SCHTB`/`SCHNM`/`WEEK`、`VCFILE`、
   `DIVID`/`COORDNT`/`OBS`/`TREE`/`POLYGON`/`SHDSCHTB`(日影・幾何、`DATAIN.go` 系)。
   日影グループは大きいが結線は薄く機械的。**`GDAT` は計算期間・出力指定という
   実行時パラメータなので、入力 DTO ではなく `RunOptions` に分けるべき**(設計判断が1つ必要)。
2. **`Run(model)` 入口**(2026-12 注記: **済**。`Run(ctx, *Building, EntryOptions)`。下記「Building の計算・読み込み・書き出し(段階2)」): 最大の障害は「入力が13個の DTO に分かれたままで束ねる型が無い」こと。
   `Model` は13個の `XxxInput` を持つ入れ物で足りるが、`Eeinput` は各 `buildXxx` を
   特定順序で呼び、間に `Balloc`/`Elmalloc`/`Roomelm`/`Hclelm` 等の非セクション処理を挟む。
   **`Eeinput` の switch を「テキスト→DTO を集める第1パス」と「DTO→内部モデルを
   固定順で構築する第2パス」に割る**のが自然で、第1パスは既に全部揃っている。
3. **~~`os.Exit` 72件~~ / `panic` 181件**: 実質的なブロッカーはこちら(DTO 化より数が多い)。
   `os.Exit` と `panic` の入口での error 化は完了(下記「`os.Exit` のエラー化」「panic のエラー化」)。
   残りはエラーに「どのセクションのどのエントリか」を載せること。
   `os.Exit`→`panic`+入口 `recover` の2段構えでよいが、**`recover` 後に返すエラー型**
   (どのセクションのどのエントリか)を決めないと利用者体験は panic と大差ない。
   DTO 化で「どのエントリか」が構造として分かるようになったので索引付きの
   エラー収集を足す下地はできている。
4. **結果 DTO / フック**(2026-12 注記: **済**。`OnStep`・`ReadES`。下記「計算結果の取り出し(OnStep・ReadES)」): 判断3のとおり毎ステップフックが基本形。実装位置は
   `e79.go` のステップループ末尾1箇所で足りる。難所は「何を射影するか」の API 設計と、
   `SVDAY`/`QDAY`/`EDAY` が print 経路の副産物である問題。
5. ~~**ファイル I/O 抽象化**~~: 完了(下記「ファイル I/O 抽象化」)。
   `Eespre` の `.ewk` 5ファイルも出力先経由にし、ライブラリ利用では既定で書かない。

## `os.Exit` のエラー化(完了)

C版が `exit(code)` していた致命的エラー(入力エラー・特異行列・ファイルが開けない等)で、
ライブラリとして呼んだ `Entry` が呼び出し元のプロセスごと終了しないようにした。

- **型**: `ExitError{Code int}`(公開。`winerror.go`)。`Code` は C版と同じ `EXIT_*`
  または 1。メッセージ(Eprint / `Preexit` の "Press Hit Return Key .......")は従来どおり
  打ち切り前に標準出力(`EntryOptions.Stdout`)・ログへ出し終えているので、`ExitError` は終了コードだけを運ぶ。
- **打ち切り**: 旧 `os.Exit(code)` の全67箇所を `eeslismExit(code)` に置換。
  `panic(&ExitError{Code: code})` で即座に処理を打ち切る(C の関数名・ファイル構成は不変)。
- **回収**: `Entry` が最初に登録する defer で recover し、名前付き戻り値 `err` に入れる。
  最後に走るので、入力ファイル(`eeflcloseInput`)・ログ(`closeLogFile`)・日影計算の
  出力ファイル(`sh.fp1`〜`fp4`。defer 位置を `newShadowCalc` 直後に移した)は先に閉じられ、
  途中終了でも FD は漏れない(`TestEntry_ExitErrorDoesNotLeakFileDescriptors`)。
  出力ファイルはすべて非バッファの `*os.File` への直接書き込みか、`Eeflclose` での一括書き出し
  なので、defer が走るようになっても途中終了時のファイルの有無・中身は変わらない。
- **判別**: 進行中の panic が `eeslismExit` から起きたかを recover せずに
  `runtime.Callers` で判定する(`panicFromEeslismExit`。`runtime.gopanic` の直下のフレームを見る)。
  それ以外の panic は当初 recover しなかったが、現在は `*PanicError` として返す
  (下記「panic のエラー化」。CLI は `PropagatePanics` で recover しない)。
- **CLI**: `main.go` は `*ExitError` なら何も表示せず `os.Exit(Code)`。それ以外の error は
  従来どおり stderr に出して終了コード 1。
- **並行実行**: グローバル状態は増やしていない(panic 値と Entry のローカル変数のみ)。
  `TestEntry_ExitErrorConcurrentWithNormalRuns` を `-race` で確認。
- **プロセス内テスト化**: `TestEntry_ExitErrorCodes`(EXIT_PFLOW / EXIT_MATINV / 1 / EXIT_INPUT)、
  `TestMatinvExit_ExitCode`(子プロセス → プロセス内)、`TestBuildVcfile_MissingFileStopsWithExitError`、
  `Test_Sample`(skip 解除)、`TestCoverage_AllComparisonCases` に `simple_cooling_test` と
  `vwv_hcldw_test` を戻した。

## panic のエラー化(完了)

致命的エラー(`eeslismExit`)以外の panic — Go 版のバグや想定外の入力による実行時エラー
(範囲外アクセス・nil 参照・ゼロ除算等)、パーサの明示的な `panic(err)` / `panic("...")`
(非テストコードに約154箇所) — でも、ライブラリとして呼んだ `Entry` / `EntryWithOptions` が
呼び出し元のプロセスを落とさないようにした。

- **型**: `PanicError{Value any; Stack []byte; Func, File string; Line int}`(公開。`winerror.go`)。
  `Value` は `recover()` の値、`Stack` は `runtime/debug.Stack()`(panic を起こしたスタックの上で採る)。
  `Func`/`File`/`Line` は発生箇所で、`runtime.gopanic` より下のフレームから runtime パッケージの
  フレーム(`panicdivide`・`sigpanic` 等)を飛ばし、eeslism パッケージ内で最も内側のものを採る
  (strconv 等の標準ライブラリ内の panic なら、それを呼んだ eeslism の関数。インライン展開された
  関数も `runtime.CallersFrames` で展開されるので元の関数名になる)。
- **`Error()`**: どの関数で何が起きたかを1行で返す。例:
  - `eeslism: Rmexct (blrmaceqcf.go:211) で panic: runtime error: invalid memory address or nil pointer dereference`
  - `eeslism: parseRoom (blrmdata.go:293) で panic: strconv.ParseFloat: parsing "abc": invalid syntax`
  - `eeslism: parseRoom (blrmdata.go:255) で panic: Invalid ble 'Q' at "north: -Q 20.0 ;"`
  - `eeslism: (*simRun).dayLoop (e79.go:624) で panic: runtime error: integer divide by zero`
- **`Unwrap()`**: `Value` が error(`runtime.Error`・`*strconv.NumError` 等)ならそれを返すので、
  `errors.As(err, &runtimeErr)` / `errors.Is` で元の値に届く。error でなければ nil。
  `*ExitError` とは別の型で、`errors.As(err, &exitErr)` には掛からない。
- **回収**: `*ExitError` と同じ `EntryWithOptions` 冒頭の defer。`panicFromEeslismExit` が偽なら、
  recover する前に `newPanicError()` で発生箇所とスタックを採り、`recover()` の値を入れて返す。
  最後に走る defer なので、入力ファイル(気象データ・VCFILE)・ログ・日影計算の出力ファイルは
  先に閉じられる。`newShadowCalc` は `_shadow.gchi` 等を開いてから `sh` に渡すまでの間に
  error を返す・panic する経路で開いたファイルを閉じるようにした(以前は Entry の defer 登録前なので漏れた)。
  その他の `os.Create`/`os.Open` はすべて開いた関数内で defer Close 済みであることを確認した。
- **Entry も recover する**: `Entry` は互換の入口だがライブラリ利用者も呼ぶので、既定で
  `*PanicError` を返す(プロセスを落とさない)側に揃えた。
- **CLI との切り分け**: `EntryOptions.PropagatePanics bool`(既定 false)。true なら
  `eeslismExit` 以外の panic を recover しない(`*ExitError` は true でも error で返る)。
  `main.go` は `Entry` の代わりに `EntryWithOptions(..., EntryOptions{Stdout: os.Stdout, Stderr: os.Stderr,
  PropagatePanics: true})` を呼ぶ。(2026-12 注記: いまの `main.go` は同じ `EntryOptions` で
  `EntryContext(ctx, ...)` を呼ぶ。下記「CLI(Ctrl-C による中断)」)recover しないので Go ランタイムの表示
  (`panic: runtime error: ...`、発生箇所を起点とする goroutine スタック、終了コード 2)は従来と同じ。
  recover して main で再 panic / 同等表示する案は、表示が `[recovered, repanicked]` になったり
  スタックの起点が変わったりするので採らなかった。スタック上の差は、`main.main` と
  `EntryWithOptions` の間にあったインライン展開の `eeslism.Entry(...)` フレームが無くなったことと
  行番号のみ(snapshot は `goroutine N [` 以降を比較しない)。デバッガで発生箇所に止めたい
  ライブラリ利用者も同じオプションを使える。
- **goroutine**: 非テストコードに `go` 文は無い(計算はすべて呼び出し元の goroutine で走る)ので、
  入口の recover で全 panic を拾える。将来内部で goroutine を起動する場合は、その goroutine 内で
  recover して呼び出し元へ渡す必要がある(入口の recover は別 goroutine の panic を拾えない)。
- **状態汚染**: 実行ごとの状態は `SIMCONTL`/`Model`/`simRun` のローカルに閉じており、パッケージ変数は
  読み取り専用のテーブル・正規表現のみ(`ResetGlobalState` はリセット対象なし)。panic 後に同じ
  プロセスで正常実行しても結果は単独実行と一致する。グローバル状態は増やしていない。
- **テスト**(`entry_panic_test.go`): `pcm_spc_table`(ゼロ除算)と手で壊した入力3つ
  (`Vol=abc` → `*strconv.NumError`、未定義の窓名 → nil 参照、壁種別 `-Q` → 文字列 panic)で
  `*PanicError`(値の型・Func・File:Line・Stack・Unwrap)を返す、`Entry` も同じ、`PropagatePanics` では
  元の値のまま panic し `*ExitError` は error で返る、panic 後の正常実行が単独実行と一致、
  panic 1本+正常2本の並行実行(`-race`)、panic 経路で FD が漏れない(ログ・気象データを開いた後)、
  CLI をビルドしてサブプロセスで実行し終了コード 2・stderr 先頭が
  `panic: runtime error: integer divide by zero` で発生箇所のフレームから始まる。
  旧 `TestEntry_NonExitPanicIsNotRecovered` は `TestEntry_PropagatePanics` に置き換えた。

### ファジングへの申し送り(実施済み。下記「壊れた入力のファジング」)

- 入口は `EntryWithOptions(path, eflPath, EntryOptions{})`(出力は捨てる)。終了は
  nil / `*ExitError`(C版どおりの入力エラー。想定内)/ `*PanicError`(Go 版が落ちた。要調査)の3種。
  `*PanicError` の `Func`+`File:Line`(と `Value` の型)を重複除去の鍵に使える。
- 入力はファイルパスでしか渡せないので、各試行で一時ディレクトリにファイルを書く必要がある。
  出力ファイル(`.es`・`.ewk`・`.log`・`.gchi`)も入力の隣に書かれる(④ファイル I/O 抽象化で解消済み。
  ハーネスは `fstest.MapFS` 入力 + `MemOutput` になった)。
- 手で見つけた panic(数分で4種): 室の数値欄が数値でない(`parseRoom` の `panic(err)`)、未定義の窓名
  (`Rmexct` の nil 参照)、壁種別記号の誤り(`parseRoom`)、未定義の機器名を経路に書く
  (`buildPath` の `Component [...] not found`)、`RUN` の日付欠け(`parseGdatRun` の `panic(EOF)`)。
  パーサの `panic(err)` は C版では入力エラー(`Eprint` + exit)に当たるものが多いと思われ、
  C版の文言・終了コードに揃えて `*ExitError` にするかは個別に C版の挙動を確認して決める。
- 無限ループ・巨大確保(壊れた期間指定等)は panic にならないので、⑤ context 中断・
  試行ごとのタイムアウトが無いと止められない(⑤ で `EntryContext` を足した。下記「context による中断」)。

## 壊れた入力のファジング(完了)

ライブラリとして `EntryWithOptions` を呼んだとき、どんな入力でも呼び出し元のプロセスを落とさず、
Go 版のバグ(`*PanicError`)ではなく C版どおりの入力エラー(`*ExitError`)で返ることを、
Go ネイティブの fuzz で確かめる。

- **不変条件**: `EntryWithOptions` が返る(試行ごとのタイムアウト内)かつ `*PanicError` を返さない
  (nil か `*ExitError`)。探索時は `os.Stdout` への直接出力(`EntryOptions.Stdout` を素通りする出力)も記録する。
- **シード**(`eeslism/testdata/fuzzseeds/*.txt`、20本): `tests/comparison/testdata` から機器・制御・日影・PCM・
  スケジュール・年間住宅を網羅するよう選び、`RUN`/`PRINT` を1日に縮め、コメント行を落としたもの。各 0.3 秒未満で返る。
- **`FuzzEntry`(構造化変異、既定)**: 入力は `(seed uint8, ops []byte)`。`ops` の3バイトで1操作
  (`mutateFuzzInput`、最大8操作)。空白区切りのトークン・行を単位に、数値の差し替え(文字・負数・0・巨大値・NaN 等)、
  トークンの削除・複製・別トークンの差し込み、名前の差し替え(入力中の別の名前・未定義の名前)、`;`/`*` の削除・重複、
  行の削除・複製・移動、記号の差し込み、トークン途中・入力途中での打ち切り、数値の小変化(桁・符号)を決定的に施す。
  バイト変異だと構文がすぐ壊れてパーサの入口で止まるため、こちらを主に回す。
- **`FuzzEntryRaw`(バイト変異)**: 入力全体を `[]byte` として変異させる(字句解析・前処理の異常系)。64KiB 超は skip。
- **通常の `go test`**: `go test ./eeslism/...` ではシード(と `testdata/fuzz/` にあれば再現入力)だけが走る
  (`FuzzEntry` 23件・`FuzzEntryRaw` 20件で計 1 秒程度)。`TestFuzzMutatorDeterministic` が変異の決定性を確かめる。
- **試行ごとのタイムアウト**: 各試行は `EESLISM_FUZZ_TIMEOUT`(既定 7s)の期限付き ctx で `EntryContext` を呼ぶ
  (⑤ context 中断。以前は goroutine とタイマーで見切り、Entry は止まらず goroutine が残っていた)。期限で中断された
  試行は「遅い入力」(`*InterruptedError`)、期限 + 2 秒を過ぎても返らない試行は「中断できないハング」(中断の確認が
  抜けたループ。goroutine が残る)とする。`go test -fuzz` のワーカーは1入力に 10 秒を
  超えると自ら `panic("deadlocked!")` で落ち(終了コード 2、メッセージは出ない)、どの入力で止まったかしか残らないので、
  期限 + 2 秒はそれより短くしてある。
- **探索モード**(`EESLISM_FUZZ_FINDINGS=<dir>`): 違反をテスト失敗にせず `<dir>` に記録して探索を続ける。
  `panic-<hash>.txt` は `関数|ファイル:行|値の型` を鍵に重複除去し、最小の入力(`.input`)とスタックを残す。
  遅い入力は中断した関数(`InterruptedError.Func`)ごとに最小の入力を `slow-<hash>.txt` に残す。
  中断できないハングは入力ごとに `hang-<hash>.txt`(全 goroutine のスタック付き)。走り続ける goroutine が3つ溜まるとワーカーを
  終了(終了コード 3)させる。`os.Stdout` をファイルに差し替えて直接出力を `stdout-*.log` に検出する。

### 回し方

```bash
# 30 分(既定)。FINDINGS_DIR 既定は $TMPDIR/eeslism-fuzz/<TARGET>、ワーカー数既定 4
tests/fuzz/run_fuzz.sh FuzzEntry 30m /tmp/fuzz/FuzzEntry 4
tests/fuzz/run_fuzz.sh FuzzEntryRaw 10m /tmp/fuzz/FuzzEntryRaw 3

# 見つかった入力の確認(fuzz コーパス形式 → 入力テキスト、タイムアウト付きで1回実行)
EESLISM_FUZZ_DUMP=/tmp/fuzz/FuzzEntry/crashers/<id> EESLISM_FUZZ_DUMP_OUT=/tmp/in.txt \
  go test ./eeslism -run TestFuzzDumpInput
EESLISM_FUZZ_RUN=/tmp/in.txt EESLISM_FUZZ_TIMEOUT=60s go test ./eeslism -run TestFuzzRunInput -v

# panic 入力を最も近いシードとの行差分(回帰テストの replace)に縮める
go build -o /tmp/eeslism-cli . && tests/fuzz/minimize.py /tmp/eeslism-cli eeslism/testdata/fuzzseeds /tmp/min /tmp/fuzz/FuzzEntry/panic-*.input
```

`run_fuzz.sh` は `go test -fuzz` がワーカーの異常終了(ハング・`deadlocked!`)で止まるたびに残り時間で再起動し、
`go test` が `eeslism/testdata/fuzz/<TARGET>/` に書いた失敗入力を `FINDINGS_DIR/crashers/` へ移す
(リポジトリに未追跡ファイルを残さない)。`crashers/` の入力は多くが「遅いだけ」の入力なので、
C版でも同じ時間がかかるかを確かめて仕分ける。

### 修正の方針と結果

見つかった panic ごとに C版(`open_eeslism/build/eeslism`、`< /dev/null` とタイムアウト付き、
クラッシュ前の出力を残すため `stdbuf -oL`)に同じ入力を与えて挙動を確かめ、次のように直した。

| C版の挙動 | Go 版 |
|---|---|
| エラーを出して exit | 同じ文言・終了コードで `eeslismExit`(順序不問) |
| 警告を出して続行 | 同じ文言を出して停止(終了コード 1。ユーザー決定「Go は停止でよい」) |
| クラッシュ(SIGSEGV/abort/SIGFPE)・未定義動作・ハング | 入力エラーとして停止(`Eprint` 体裁の Go 独自の文言、終了コード 1) |

- 補助関数 `inputErrorExit(ferr, key, s, code)`(`u_ees3lb.go`)= C版の `Eprint; preexit(); exit(code)` の並び。
  パーサの `panic(err)`(atof/atoi で C版が黙って 0 にする所)はほぼこれに置き換えた。
- 出力先を持たない関数(`FNPws`/`FNXp`/`FNNday`/`Windowschdlr`)は `eeslismExitMsg(code, 文言)`(`winerror.go`)で
  文言を `*ExitError` に載せて打ち切り、`EntryWithOptions` の recover で `EntryOptions.Stdout` に書く(パッケージ変数は使わない)。
- 巨大な確保の歯止め(Go 独自の上限): `maxPolygonVertices`・`maxWallNodes`・`maxCompntPorts`・`maxStankNdiv`。
- セクション終端の `*`・`;` が無いまま入力が終わる経路(C版は EOF を検出せず読み続けハング・クラッシュ)は
  `EeTokens.getTokenOrExit` 等で入力エラーにした。`%s`/`%sn` の行が `;` で終わらない場合は `<eespre>` で止める
  (C版 `fscanf(" %[^;];")` は次の `;` までセクション終端ごと読み込む)。
- 正常入力の結果は不変(比較テスト・snapshot)。CLI で panic していた比較テスト入力 `L3_system/pcm_wall/pcm_spc_table`
  (PCM の比熱テーブルを入力として渡したもの。C版は SIGSEGV)は、終了コード 2 の panic から
  `xxx <Eeinput> xxx GDAT`(GDAT が無い)・終了コード 1 に変わった。snapshot check(baseline 03495ac)の差分は
  この1ケースの `_exit_code`(2→1)・`_stdout`・`_stderr` と、入力段で止まるようになったため `_bdh.es` が作られなくなったことのみ
  (他の 114 ケースは一致)。
- `entry_panic_test.go` は壊れた入力で `*PanicError` を起こしていたが、それらは入力エラーに直ったので、
  `EntryOptions.testHook`(パッケージ内テスト専用の非公開フィールド。入力読み込み直後と日ループ先頭で呼ぶ)で
  正常入力の途中に panic を差し込んで検証する形に変えた。

**回帰テスト**(`entry_fuzz_regress*_test.go`、計 163 ケース): 各ケースはシードに最小限の置換を施した入力で、
`*PanicError` ではなく期待の `*ExitError.Code` と標準出力のメッセージを確かめる。`cNote` に C版の挙動を記録している
(全ケースを C版で再実行して照合済み)。グループ A(室・壁体・窓・日射・内部発熱)、B(GDAT/SCHTB/SCHNM/WEEK/
COORDNT/POLYGON/TREE/SHDSCHTB と前処理)、C(機器カタログ・SYSCMP・SYSPTH・CONTL・機器の計算)、Core(FNPws と
以降の探索分)。重複除去後の panic 発生箇所は約 130 か所。

**探索の実績**(2026-12): 前半の探索(グループ A〜C の 160 ケース分)は中断により記録が無い。
再開後に `FuzzEntry` 計 32 分(4 並列 20 分 + 3 並列 12 分、約 24 万試行)と `FuzzEntryRaw` 12 分(3 並列、約 16 万試行)を回し、
新しい panic 4 種(`Windowschdlr` 切替スケジュール無し、`RMcf` 集熱面の後ろに層が無い、`Elmalloc` の `-type ROOM`、
`pflowstrct` 要素の無い末端経路)と、`;` の無い `%s` 行を黙って受け付けていた件を直した(Core グループ)。
最後の 12 分(修正後)は `FuzzEntry`・`FuzzEntryRaw` とも panic・直接出力ゼロ、ハングは下記「遅い入力」だけだった。
また RUN 行の未知のキー・`=` の無い `Tinit` は、入力エラーにする代わりに C版と同じく読み飛ばすようにした
(.es がバイト一致。`TestEntry_FuzzGdatRunIgnored`)。

### 残り(未対応・判断待ち)

重要度順。

1. ~~**遅い入力(ハングに見える)**~~(⑤ context 中断で対処済み。下記「context による中断」): 窓(RMP)の幅・高さが負・巨大
   (日影計算 `SHADOW` の格子が巨大になる)、PCM の `DivTemp=1e9`(`FNPCMStatefun` の温度分割)、DIVID の `MONT` 巨大
   (形態係数のモンテカルロ法)など。C版も同じく数十秒〜数分かかる(負の高さで C 108 秒・Go 58 秒)か終わらないので、
   Go 版の不具合ではない。入力値の上限を設けると C版との一致が崩れるので入れず、`EntryContext` の ctx で止める。
2. **C版が終了コード 0 で計算を終える入力を Go 版は入力エラーにしている**(約 19 件。回帰テストの `cNote` に
   「終了コード 0」とあるもの): 同じ警告を出して続行するもの(`SCHNM` の未定義名・`Qischdlr`・`FNPws` 等)は
   ユーザー決定「Go は停止でよい」に該当する。一方、警告なし・別の文言で続行するもの
   (`parseAppl`・`parseSunbrkWindow`・`Pathprint`・`Sysvar`・`parseCompo`・`rmacdat`・`stofc`・`scwmode`・
   `SCHNM` の未知の種別・`SHDSCHTB` の期間・`;` を含むトークン・`FNNday` の範囲外の月日)は、C版が範囲外・未初期化の
   値のまま計算している(結果は無意味)ため停止にしたが、C版と同じく続行させるかは判断待ち。
3. **C版が別の終了コード・文言で止まる入力**: (a) C版は範囲外参照などの未定義動作の後に特異行列で
   終了コード 15(`EXIT_MATINV`)になるもの 5 件(`Rmexct`・`Wallfdc`・`Windowschdlr`・`radex`・`Elmalloc`)を、
   Go 版は未定義動作の時点で終了コード 1 にしている。(b) GDAT に RUN が無い入力は、C版が気象データの読み込みで
   `xxx <Weatherdt> xxx loop Mon/Day=0/0 - data Mon/Day=12/31`・終了コード 16(`EXIT_MOND`)で止まるのに対し、
   Go 版は `xxx <Gdata> xxx RUN`・終了コード 1。(c) COORDNT の終端 `*` が無い入力は、C版が
   `ERROR parameter----RMP: *`(終了コード 1)、Go 版は `xxx <bdpdata> xxx *`(終了コード 1)。
4. **C パッチ**: C版の修正は行っていない(`tests/comparison/c_version_crash_fixes.patch` は不変)。

## 標準出力・標準エラーの出力先(完了)

C版が `stdout`/`stderr` に直接出していたもの(日別進捗 `1/1 *`、セクション解析マーカー
`=== ...`、`Eprint`/`Errprint` のエラーメッセージ、`Preexit` の "Press Hit Return Key"、
収束しない警告、`Simc.Debug` 時のデバッグ出力など。`fmt.Print*` 約470件)を、
呼び出し側が渡す `io.Writer` に書けるようにした。

- **API**: `EntryWithOptions(inFile, eflPath string, opts EntryOptions) error`(`e79.go`)。
  `EntryOptions{Stdout, Stderr io.Writer}`。nil は出力しない(`io.Discard` と同じ)。
  `Entry(inFile, eflPath)` は互換のため残し、`EntryOptions{Stdout: os.Stdout, Stderr: os.Stderr}` を
  渡すのと同じ(CLI の `main.go` はこの時点では変更なし。panic のエラー化で `PropagatePanics` 付きの
  `EntryWithOptions` を呼ぶよう変えた)。

  ```go
  var out bytes.Buffer
  err := eeslism.EntryWithOptions("input.txt", "Base", eeslism.EntryOptions{Stdout: &out, Stderr: io.Discard})
  ```

- **命名**: `RunOptions` は GDAT(入力ファイルに書かれた計算条件)の DTO なので、
  入力に依らない「実行環境」(出力先。将来は `fs.FS` 等の I/O 注入点も)は別の型 `EntryOptions` にした。
  `Run(model, opts)` 入口を作るときも同じ `EntryOptions` を併せて受ける想定。
  Entry に可変長オプションを足す形は、`Entry` を関数値として使うコードを壊すので採らなかった。
- **状態の置き場所**: `SIMCONTL.Stdout`/`Stderr`(実行ごと)。パッケージ変数は増やしていない。
  `NewSIMCONTL` の既定は `os.Stdout`/`os.Stderr`(SIMCONTL を直接作る単体テスト向け)で、
  `EntryWithOptions` が上書きする。`Simc.stdout()`/`stderr()` は nil を `io.Discard` として返す。
- **Simc を持たない関数**: 従来 `ferr *os.File`(= `Simc.Ferr`)を受けていた引数を、同じ名前 `ferr` の
  **`msgOut`**(`{Stdout, Stderr io.Writer; Ferr *os.File}`、C版のグローバル `stdout` と `ferr` の組)に
  変えた。呼び出し側は `Simc.msg()` で作る(`Simc.Ferr` は Gdata がログを開くと差し替わるので
  呼び出しの都度作る。従来 `Simc.Ferr` をその場で渡していたのと同じ意味)。
  `Eprint`/`Errprint`/`Ercalloc`/`EprintErr` は `msgOut` を受け、`Preexit(stdout io.Writer)` は出力先を受ける。
  出力先を持たなかったパース・計算関数(`DATAIN.go` の日影系パーサ、`INOROUT`/`SHADOW`/`KAUNT`、
  `FNDbrh`、`Panelcf` 等)には `ferr msgOut` を、デバッグ表示関数(`xpr*`/`dpr*`/`Matprint` 等)には
  先頭に `stdout io.Writer` を足した(C の関数名・ファイル構成は不変)。
- **error 返却に寄せたもの**: `Matinv` は特異行列のとき C版が `Eprint` の前に行列を `printf` していた。
  `Matinv` は出力先を持たない純粋関数なので、行列の表示を `EprintError.Pre` に入れて返し、
  `EprintErr`(`matinvExit`)が Eprint の直前に出す(出力順は従来と同じ)。
- **届かない箇所(例外 2件、ファジングで解消)**: 湿り空気の `FNPws`(`Tabs` ≒ 0 のゼロ割警告)と `FNXp`(`P-Pw` ≒ 0 のゼロ割警告)は
  呼び出し元が数十か所の物性関数(`FNXtr`/`FNRhtx` 等)に広がり出力先を通せないため、当初 `fmt.Printf`(os.Stdout)の
  まま残していた。ファジングで入力(吹出し温度の設定値 -273.15 等)から到達すると分かったので、
  `eeslismExitMsg(1, 文言)` で C版と同じ文言を `*ExitError` に載せて打ち切り、`Entry` の recover で
  `EntryOptions.Stdout` に書くようにした(C版は警告を出して続行する経路なので「Go は停止」の方針。下記「壊れた入力のファジング」)。
  残る `os.Stdout`/`os.Stderr` の参照は `Entry`(互換の既定)・`NewSIMCONTL`(既定値)・
  `closeLogFile`(差し込まれた標準出力/標準エラーを閉じないための比較)のみ。
- **CLI 不変**: `Entry` は呼び出し時の `os.Stdout`/`os.Stderr` を渡すだけなので、標準出力・標準エラーの
  内容と順序・終了コード・出力ファイルは不変。snapshot check は全115ケース 3260 ファイルが完全一致
  (LOOSE 0)。加えて変更前後のバイナリで全ケースの `_stdout`/`_stderr` をバイト比較して一致、
  `*debug` を付けた L1〜L3 の113ケース(標準出力計約 319MB)でも一致を確認した。
- **テスト**: `entry_writer_test.go`(Writer に全出力が入り os.Stdout/os.Stderr には何も出ない、
  io.Discard/nil で何も出ない、`*ExitError` 時もメッセージが Writer に入る、3種×2本の並行実行で
  各 Writer が単独実行と一致)。既存の Entry 系テストは `captureStdout`(os.Stdout 差し替え)から
  `entryStdout`/`entryQuiet`(Writer 渡し)へ、パーサ系の単体テストは `captureMsg` へ置き換えた。
  `captureStdout` は「os.Stdout に何も出ないこと」と CLI 経路の確認にだけ使う。
  stdout_guard の allowlist(`assertStdoutClean`)は Writer の内容にそのまま適用している。

## ファイル I/O 抽象化(完了)

入力・カタログ(気象データを含む)・出力を実行ごとに差し替えられるようにし、ライブラリとして呼んだとき
ディスクに一切触れずに計算できるようにした(`fileio.go`)。何も指定しなければ従来どおり OS のファイル
システムをパスで直接使うので、CLI の出力ファイルの集合・中身・標準出力・終了コードは不変
(snapshot check 全115ケース 3259 ファイル一致)。

### API

`EntryOptions`(「標準出力・標準エラーの出力先」で「将来は `fs.FS` 等の I/O 注入点も」とした実行環境の型)に
フィールドを足した。新しい入口は作っていない(`Run` は `Run(model)` の DTO 入口のために取っておく。
`Entry`/`EntryWithOptions` の引数 `InFile`/`efl_path` は、FS を指定したときその FS 上の名前として読み替える)。

```go
type OutputFS interface{ Create(name string) (io.WriteCloser, error) }
type DirOutput string                 // filepath.Join(dir, name) に os.Create(サブディレクトリは作らない)
type MemOutput struct{ ... }          // ゼロ値で使える。並行安全
func NewMemOutput() *MemOutput
func (m *MemOutput) Files() map[string][]byte   // 名前は path.Clean(filepath.ToSlash(name))
func (m *MemOutput) File(name string) ([]byte, bool)
func (m *MemOutput) Names() []string

type EntryOptions struct {
	Stdout, Stderr  io.Writer
	PropagatePanics bool
	InputFS         fs.FS     // 入力・PCM テーブル・VCFILE(CLI のカレントディレクトリに当たる)。nil = OS
	Input           io.Reader // 入力ファイルの中身(InFile は名前だけに使う)。nil = InFile を開く
	CatalogFS       fs.FS     // efl_path の代わり(efl_path はその中のディレクトリ名)。nil = OS の efl_path
	Output          OutputFS  // nil = OS(入力の隣。CLI と同じ)
	WriteWorkFiles  bool      // .ewk も Output に書く(Output が nil なら常に書く)
}
```

```go
// ディレクトリから読み、メモリに出す
out := eeslism.NewMemOutput()
err := eeslism.EntryWithOptions("case.txt", ".", eeslism.EntryOptions{
	InputFS:   os.DirFS("cases"),
	CatalogFS: os.DirFS("Base"),
	Output:    out,
})
rm, _ := out.File("case_rm.es")

// 入力をメモリで(fstest.MapFS でも io.Reader でも)
err = eeslism.EntryWithOptions("case.txt", "Base", eeslism.EntryOptions{
	Input:     strings.NewReader(text),
	InputFS:   fstest.MapFS{"pcm_table.txt": {Data: table}}, // 入力から参照されるファイル
	CatalogFS: os.DirFS("."),
	Output:    out,
})

// ディレクトリに出す(入力の隣は汚さない)
err = eeslism.EntryWithOptions("case.txt", ".", eeslism.EntryOptions{
	InputFS: os.DirFS("cases"), CatalogFS: os.DirFS("Base"), Output: eeslism.DirOutput("out"),
})
```

godoc の Example: `ExampleEntryWithOptions_memOutput`・`ExampleEntryWithOptions_mapFS`・`ExampleDirOutput`
(`example_fileio_test.go`)。

### 判断

- **名前空間**: `InputFS` は「CLI のカレントディレクトリ」に当たる。`InFile` はその上のスラッシュ区切りの名前で、
  出力名(`Simc.Ofname` = 入力名から拡張子を除いたもの、または GDAT の `out=`)もそのまま `Output.Create` に渡る
  (`sub/case.txt` → `sub/case_rm.es`)。CLI を `cd root && eeslism sub/case.txt` と呼んだときと同じ名前・
  `.es` ヘッダ(`-dtf`)になる。PCM テーブルは入力ファイルのディレクトリ起点、VCFILE は InputFS のルート起点
  (OS 経路のカレントディレクトリ起点と同じ)。
- **パス指定の互換**: OS 経路の実装 `osDirFS`(カタログ: 絶対パスはそのまま、相対は `filepath.Join(efl_path, name)`)・
  `pcmTableDir`・`vcfileCwd`・`osOutput`(`os.Create(name)` そのまま)は、従来のパス解決を1文字も変えない
  (`os.DirFS` は `..`・絶対パスを弾くので使わない)。FS 経路では `fs.ValidPath` に従う(絶対パスの気象データ・
  `..` を含む名前は見つからない扱い = C版と同じ「開けない」エラー)。
- **入力を FS で渡したら出力先も必須**: `InputFS`/`Input` を指定して `Output` が nil なら、計算せずに
  エラー(`errOutputRequired`)を返す。nil を OS とすると、メモリ入力のつもりで作業ディレクトリに書いてしまうため。
  `CatalogFS` だけの指定は OS 出力のまま可。`CatalogFS` 内のディレクトリとして `efl_path` が不正なら `*fs.PathError`。
- **中間ファイル `.ewk`**: C版の後段が読み直すためのもので、Go 版は文字列で受け渡しており計算には使わない
  (snapshot は比較している)。出力先未指定(CLI・`Entry`)では従来どおり書く。`Output` を指定した実行では
  **既定で書かない**(ライブラリ利用者に不要な成果物を出さない)。`WriteWorkFiles` で `Output` に書ける
  (ディスク実行との完全一致の検証に使う)。
- **途中終了時の出力**: `MemOutput` は `Create` の時点で空のファイルを登録し、書くたびに中身が増える。
  CLI は `.log`・`.gchi`・`_bdh.es`・`_place*.gchi` を非バッファで書き、`.es` は `Eeflclose` で一括して書くので、
  途中終了時に残るのは `.ewk`・途中までの `.log`/`.gchi` 等で `.es` は無い。`MemOutput` に残るものもこれと同じ
  (`TestEntry_MemOutputMatchesDisk` の `exit_*`/`panic_day`)。
- **後始末**: `runFiles.Create` が開いた書き込み先を覚え、`EntryWithOptions` の defer(recover より先に走る)
  `closeAll` が閉じ残しを閉じる。`outFile` が二重クローズを防ぐ(関数内の `defer Close` と重なるため)。
- **状態の置き場所**: `SIMCONTL.files`(`*runFiles`)。nil は OS(`NewSIMCONTL` の既定。単体テスト向け)。
  パッケージ変数は増やしていない。`SIMCONTL.Ferr` は `*os.File` から `io.Writer` にした(ログを `MemOutput` 等に書くため。
  `closeLogFile` は `io.Closer` なら閉じる)。
- **C の関数名・ファイル構成は不変**。出力先を持たなかった関数には引数を足した: `Eesprera(file, files, ferr)`、
  `HOUSING_PLACE(out, ...)`・`bdhpri(out, ...)`・`ZPRINT(out, ...)`・`ERRPRINT.go` のデバッグ出力群(`out OutputFS`)、
  `Refcmpdat(efl fs.FS, ...)`・`PFcmpdata(efl fs.FS, ...)`。

### 外部ファイルの洗い出し

| 種類 | 名前の出どころ | 読み書き | 経路 |
|---|---|---|---|
| 入力ファイル | 引数 `InFile` | 読 | `InputFS`/`Input`(`Eesprera`) |
| PCM 物性値テーブル | PCM の `spcheattable=`/`conducttable=` | 読 | `InputFS`(入力のディレクトリ起点)。`PCMInput.Tables` でも渡せる |
| VCFILE データ | VCFILE の `-f` | 読 | `InputFS`(ルート起点)。`VcfileInput.Contents` でも渡せる |
| 気象データ | GDAT `FILE w=` | 読(2本: `Fwdata`/`Fwdata2`) | `CatalogFS`(Seek できなければ全量をメモリに) |
| 給水温度 `supw.efl` | 固定 | 読 | `CatalogFS` |
| 曜日 `dayweek.efl` | 固定 | 読 | `CatalogFS` |
| 壁材料 `wbmlist.efl` | 固定(入力の `wbmlist=` で差し替え) | 読 | `CatalogFS` |
| 圧縮機 `reflist.efl` / ポンプ・ファン `pumpfanlst.efl` | 固定(EQPCAT) | 読 | `CatalogFS` |
| `.es`(`_rm`・`_wd` 等) | `Ofname` + 種別 | 書(`Eeflclose` で一括) | `Output` |
| `_bdh.es` | `Ofname` | 書 | `Output`(`bdhpri`) |
| `<出力名>.log` | `Ofname` | 書(`*log` 無しでも空で作る。C版と同じ) | `Output`(`Gdata`) |
| 日影 `_shadow`/`_I`/`_lwr`/`_ffactor.gchi` | 入力名 | 書(計算中に逐次) | `Output`(`newShadowCalc`) |
| 日影 `_placeLP`/`_placeOP`/`_placeALL.gchi` | 入力名 | 書 | `Output`(`HOUSING_PLACE`) |
| 前処理 `bdata0`/`bdata`/`schtba`/`schnma`/`week.ewk` | 入力名 | 書 | `Output`(`WriteWorkFiles`。出力先未指定なら常に) |
| デバッグ出力 `ZPRINT`/`ERRPRINT.go` の `.gchi` | 引数 | 書 | `OutputFS` 引数(Entry からは呼ばれない死コード) |

入力中の `%s`/`%sn` はスケジュールの行で、ファイル参照ではない。

### 残した直接 I/O

非テストコードの `os.Open`/`os.Create`/`os.ReadFile` 等は、抽象の OS 実装の中だけに残る:
`fileio.go`(`DirOutput.Create`・`osOutput.Create`・`osDirFS.Open`・`runFiles.openInput` の OS 経路)、
`blpcm.go` の `pcmTableDir.Open`、`eevcdat.go` の `vcfileCwd.Open`。`main.go` は CLI で、ファイルを直接開かない
(`os.Args`・`os.Exit` のみ)。`os.Getenv("DEBUG_PCM")`(`blwall.go`)はファイル I/O ではない。

### 並行実行

実行ごとの入出力先は `SIMCONTL` に持たせているので、同じ `InputFS`・`CatalogFS`(読み取りのみ)を共有しても、
実行ごとに別の `MemOutput`/`DirOutput` を渡せば互いに干渉しない(`.ewk` も入力の隣に書かれない)。
同じ入力ディレクトリを OS 経路(出力先未指定)で並行に実行すると、従来どおり同じ名前の出力ファイルを奪い合う。

### テスト(`entry_fileio_test.go`)

- `TestEntry_MemOutputMatchesDisk`: 代表 13 ケース(単室 + `*log`、スケジュール、日影 `coordnt` + `*log`、樹木の日影、
  日よけ、VAV、蓄熱槽、VCFILE、PCM テーブル、放射床、入力段の `*ExitError`、気象データが無い `*ExitError`(`.log`・`.gchi`
  の後)、日ループ先頭の `*PanicError`)で、CLI 相当のディスク実行(入力を置いた作業ディレクトリで `EntryWithOptions`)と
  `MemOutput`+`WriteWorkFiles` のファイル集合・中身・標準出力・エラーが完全一致。`WriteWorkFiles` なしでは `.ewk` だけが
  無いこと、入力ディレクトリに何も書かれないことも確かめる。
- `TestEntry_MapFSWritesNothingToDisk`: 入力・カタログとも `fstest.MapFS`、出力 `MemOutput` で、作業ディレクトリ・
  入力の元ディレクトリ・カタログに新しいファイルができない。`Input`(`io.Reader`)でも同じ結果。`os.DirFS` と同じ結果。
- `TestEntry_MemOutputConcurrent`: 同じ InputFS/CatalogFS で `MemOutput` を並行3本(日影・PCM テーブル・VCFILE)、
  単独実行と一致(`-race`)。
- `TestEntry_OutputClosedOnAbnormalExit`: 正常・`*ExitError` 2種・`*PanicError` で、`Output` から作った書き込み先が
  すべて1回ずつ閉じられてから返る。
- `TestEntry_FileIOOptionErrors`(出力先なし・不正な efl_path・入力が無い)、`TestDirOutput_MatchesMemOutput`、`TestMemOutput`。

### ファジングハーネス

`FuzzEntry`/`FuzzEntryRaw` と回帰ケース(`entry_fuzz_regress*_test.go`)は、入力を `fstest.MapFS{"fuzz.txt"}`、
カタログを `../Base` を1回だけ読み込んだ `MapFS`(`fuzzCatalog`)、出力を `MemOutput` にした(`fuzzEntryMem`)。
試行ごとの `t.TempDir` は不要になった。探索モードでは試行前後で作業ディレクトリに増えたファイルを
「直接のファイル作成」(`file-*.txt`)として記録する。

速度(同じマシン、シードのみ `-count=10`(430 試行)を3回): ディスク 5.2〜5.7 秒 → メモリ 3.4 秒(1試行 約 12ms → 8ms)。
回帰 165 ケース: 1.0〜1.6 秒 → 0.5 秒。
探索(`tests/fuzz/run_fuzz.sh`、2026-12、メモリ入出力化の後): `FuzzEntry` 3 分(4 並列、33,396 試行、終盤 254 試行/秒)、
`FuzzEntryRaw` 2 分(3 並列、66,584 試行)。panic・`os.Stdout` への直接出力・作業ディレクトリへの直接のファイル作成はゼロ。
ハング3件はいずれも既知の「遅い入力」(窓の高さ `-WH -273.15`・PCM の `DivTemp=1e9`。「壊れた入力のファジング」の残り 1.)。
変更前のハーネス(ディスク入出力)で同じ条件の `FuzzEntry` を 60 秒回したときは 5,037 試行(遅い入力に当たる割合で
上下するので目安)。

## 建物モデル Building(段階1: 外皮)

`InputDocument` はテキストに忠実な DTO(C版との対応を保つための層)で、ラベルの引き継ぎ・
セクションの繰り返し・暗黙の並び順といったテキストの書き方の約束事をそのまま持っている。
ライブラリの利用者がプログラムで建物を組み立て・編集するための公開モデルとして `Building` を足した。

### 3層と段階的移行

```
テキスト ─parseInputDocument→ InputDocument ─lift→ Building(公開 DOM。Validate はここだけ)
                                    ↑ lower ─────────┘
InputDocument ─buildModel→ Model(内部) → 計算
```

- **段階1(完了)**: lift(`liftInputDocument`、InputDocument→Building)と lower
  (`(*Building).lowerInputDocument`、Building→InputDocument)を書いた。lift/lower は非公開で、
  公開しているのは `Building` の型と操作だけ。
- **段階2(完了。下記「Building の計算・読み込み・書き出し(段階2)」)**: 実行条件の適用を parse から
  切り離し(`applyInputDocument`)、`Run(ctx, b, opts)`・`ParseBuilding`・`(*Building).Format` を足した。
  CLI もテキスト → InputDocument → (条件付きで)Building → InputDocument → 既存の `buildModel` を通す。
  (2026-12 注記: `applyInputDocument` と条件付きの Building 経由は段階③で廃止。いまの経路は `liftInputDocument` → `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)`。)
- **段階3(機器・系統・制御。下記「Building の機器・系統・制御(段階3)」)**: EQPCAT・SYSCMP・SYSPTH・CONTL を型で表した。
- **段階②(完了)**: `buildModel` を Building 直受けに書き換えた(下記「buildModel の Building 直受け(段階②)」)。
- **段階③**: CLI も含めて経路を「テキスト → InputDocument → Building → Model」の1本にした(下記「経路の一本化(段階③)」)。
- **範囲**: GDAT、SCHTB/SCHNM、WEEK、EXSRF、WALL(wbmlist の材料カタログを含む)、WINDOW、SUNBRK、
  PCM、ROOM(室・部位・窓・隣室・カーテン)、RAICH/VENT、RESI、APPL、(段階3で)EQPCAT/SYSCMP/SYSPTH/CONTL。
  VCFILE・日影の幾何(VCFILE/COORDNT/OBS/POLYGON/TREE/SHDSCHTB 等)は `Raw` で素通し。
  (2026-12 注記: 段階3で機器・系統・制御、段階4で日影の幾何も型にした。いま `Raw` に残るのは VCFILE だけ。)

### 型

| 型 | 内容 |
|---|---|
| `Building` | 全体。`Title`、`Run *RunOptions`(GDAT)、`WeekStart *WeekInput`、`Exterior *ExteriorDefaults`、各コレクション、`PCMTables`、`Raw` |
| `Collection[T, ID]` | 要素の列。`Add(v) ID`、`Get`/`Has`/`IndexOf`/`At`/`Len`、`ByName`/`IDByName`、`All() iter.Seq[*T]`、`IDs() iter.Seq2[ID,*T]`、`Remove(id) error`。JSON では配列 |
| `ExteriorSurface` `Material` `Wall`(`Layer`) `Window` `Sunbreak` `PhaseChangeMaterial` | 外表面・材料・壁体(層は室内側から)・窓・日除け・PCM |
| `Room`(`Surface`、`WindowUse`、`Curtain`、`Ventilation`、`Occupants`、`Appliances`) | 室。部位は室の中に入れ子(室 → 部位 → 窓)。VENT/RESI/APPL も室の属性 |
| `InterRoomVent` | 室間相互換気 |
| `Season` `WeekdaySet` `DaySchedule` `DaySwitch` `Schedule` `SwitchSchedule` | SCHTB/SCHNM |
| `ValueRef` | 「スケジュール名または内部変数名・数値」の位置。`Schedule` か `Expr` の一方 |
| `RawSection` | 素通しのセクション(`After` = 直前の表現済みセクション名) |
| `ValidationError` / `ValidationErrors` | Validate の結果 |

### 参照・ID

- 参照は Add が返す ID(型付き文字列 `ExteriorID`、`WallID`、`RoomID` …)で張る。名前は表示用の属性で、
  名前を変えても参照は切れない。JSON にも ID を書く。
- ID はコレクションごとの接頭辞+連番(`exs1`、`mat3`、`wall2`、`win1`、`sb1`、`pcm1`、`room4`、`irv1`、
  `ssn1`、`wkd1`、`dsch1`、`sch1`、`dscw1`、`scw1`)。JSON から読んだ ID はそのまま使い、以後の Add は
  使われていない番号を振る。
- lift で名前が解決できなかった参照は `UnresolvedRef(name)`(`"?name"`)で保持する(Validate が
  `dangling-ref` にする。lower は名前に戻すので、テキスト経路と同じ入力エラーになる)。
- 既定壁体: `Surface.Wall` が空なら、部位の種類が同じで名前の無い最後の壁体、それも無ければ最初の
  壁体を使う(C版の既定壁体番号の初期値が 0 のため)。`Remove` はこの暗黙の参照も数える。
- `Remove` は参照されている要素を削除せずエラーを返す(参照元のパスを含める)。
- `Clone` は深いコピー(ID は同じ)。実装は JSON の往復。

### 単位・既定値・順序

- **単位は SI**: 層の厚さ・通気層厚さは m(テキストは mm)、材料の容積比熱は J/(m3·K)(wbmlist は kJ/(m3·K))。
  換算は lower(と lift)だけで行う。
- **浮動小数点の往復**: lift の換算は build と同じ式(`mm/1000.0`、`Cro*1000.`)。lower の逆換算は
  `unitInverse` が近似値の前後 4 ULP から「build の式で元の SI 値に戻る値」のうち10進表記が最短のものを選ぶ。
  これで lift → lower → build が元の build とビット単位で同じ値を得る(`TestUnitInverseRoundTrip`)。
  利用者が SI で書いた 0.05 m は 50 mm に戻る。
- **未設定は nil**: ポインタ項目の nil は「テキストに書かれていない」(build の既定値が使われる)。
  `EffectiveDefaults()` は既定値(build が使う値: 放射率 0.9、日射吸収率 0.7、地中の温度拡散率 0.36e-6、
  時間間隔 3600 等)を埋めた複製を返す。lower して計算した結果は元と一致する。
- **順序**: 並び順が結果に効くものはすべてコレクションの追加順(安定)で表す。部位の並び = 室内表面番号、
  室の並び = 室番号、壁体の並び = 壁体番号、`InterRoomVent` の並び = 室間換気の要素順、窓の候補の並び。
  テキストの約束事(ラベルの引き継ぎ、`*sfe` の後続室への引き継ぎ、SUNBRK のタイプの引き継ぎ、
  同名室の VENT 行の後勝ち)は lift で解いて各要素に明示する。`Room.PrintSurfaceElements` は C版互換の
  制約で、一度 true にした後の室は true でなければならない(Validate が `unsupported` にする)。
- **lower の正規形**: セクション順は TITLE GDAT EXSRF PCM WALL WINDOW SUNBRK ROOM RESI APPL VENT
  (空のセクションは出さない)、Raw は `After` の表現済みセクションの直後。lift は表現済みセクションの
  重複(VENT/RESI/APPL は結合)、依存順の違反(ROOM が WALL より前等)、未定義の室への VENT/RESI/APPL を
  `*LiftError` で拒む(テキスト経路ではこれらは入力エラーになる)。

### Validate

`(*Building).Validate() error` は問題をまとめて `ValidationErrors`(`[]ValidationError`)で返す。

```go
type ValidationError struct {
	Path string // 例: "rooms[居間].surfaces[2].windows[0].window"(名前のある要素は名前、無ければ添字)
	Code string // "required" "range" "dangling-ref" "kind-mismatch" "duplicate" "ambiguous-ref" "order" "unsupported" "invalid"
	Msg  string
	Pos  int    // 元の入力テキストの行番号(1始まり。0 は不明。下記「Pos(行番号)」)
}
```

- 検査: 計算条件(GDAT/RUN、気象データか VCFILE、月日、時間間隔)、名前の空・重複、参照切れ
  (`"?name"` を含む)、参照先の種類(部位と壁体の部位、年間スケジュールの日)、相対方位は前の外表面のみ、
  反射率・放射率・日射吸収率の範囲、壁体の層(材料層が1つ以上、発熱面の目印は材料層に
  挟まれる、厚さ・分割数、節点数の上限)、日除けのタイプと必要な寸法、PCM の特性曲線ごとの必須項目、
  室(部位がある、面積か共用内壁の相手、壁体か既定壁体、窓の部位に窓、窓の候補が複数なら切替スケジュール、
  外部に面する部位の外表面)、`ValueRef` の曖昧さ(内部変数名と同名のスケジュール)、値・式の欄の名前
  (`ValueRef.Expr`・`VarRef.Expr`・カーテンの条件式が build の探索順で解決できるか。下記「値・式の欄の名前の検査」)。
- **検出できるファジングの入力エラー**(`TestBuilding_ValidateFuzzRegress`): 回帰ケース163件のうち
  34件を Building の段階で検出する(Validate 29件、`*LiftError` 5件)。窓の切替スケジュール無し、
  発熱面の目印が端、部位の無い室、材料層の無い壁体、未定義の壁体・隣室・切替スケジュール、部位の種類、
  GDAT/RUN/気象データ無し、SCHNM の未定義の季節・曜日・スケジュール、未定義の室への APPL/RESI/VENT、
  セクションの重複など。
- **検出できないもの**: パースで止まる入力エラー(71件。字句・書式・WEEK・数値の形式等。Building を
  作る前に止まる)、機器・系統・制御・実行時のエラー(58件)、Raw の中身。内部変数名の解決(`Expr` の存在。
  例: 001/020/029)は「値・式の欄の名前の検査」で検出するようになった。
- 比較テストの全入力(114件)で Validate は nil を返す(`TestBuilding_LiftLowerDocumentAllCases`)。

### Raw

- Building で表さないセクションは `RawSection{After, Section}` に InputSection のまま入る。`After` は
  元の入力でそのセクションより前にあった最後の表現済みセクション名(無ければ "")で、lower はその
  直後に戻す。これで機器・系統が参照する室・要素名の定義順(ROOM より後の SYSCMP 等)が保たれる。
- Raw の中の名前(SYSPTH の室名・`i=` の要素名等)は文字列のままで、Building の改名に追従しない
  (段階2以降で機器・系統をモデル化するときの課題)。
- JSON では Raw のセクションは表現していないフィールドだけを持つ。表現済みのセクションを Raw に入れると
  MarshalJSON がエラーにする。

### 使い方

```go
b := eeslism.NewBuilding()
b.Run = &eeslism.RunOptions{Files: eeslism.RunFileOptions{Weather: "tokyo_3column_SI.has"},
	Run: &eeslism.RunSpec{Start: &eeslism.MonthDay{Month: 1, Day: 1}, End: &eeslism.MonthDay{Month: 1, Day: 31}}}
south := b.ExteriorSurfaces.Add(eeslism.ExteriorSurface{Name: "south", Azimuth: eeslism.ExteriorAzimuth{Kind: eeslism.AzimuthAbsolute}})
b.Materials.Add(eeslism.Material{Name: "ali", Conductivity: 9.3})
rc := b.Materials.Add(eeslism.Material{Name: "RC", Conductivity: 1.6, VolumetricHeatCapacity: 1896e3})
wall := b.Walls.Add(eeslism.Wall{Kind: eeslism.SurfaceExternalWall, Name: "ExtWall",
	Layers: []eeslism.Layer{{Material: rc, Thickness: eeslism.Ptr(0.15)}}})
living := b.Rooms.Add(eeslism.Room{Name: "Living", Volume: eeslism.Ptr(50.0), Surfaces: []*eeslism.Surface{
	{Kind: eeslism.SurfaceExternalWall, Exterior: south, Wall: wall, Area: eeslism.Ptr(10.0)},
}})
if err := b.Validate(); err != nil {
	var ves eeslism.ValidationErrors
	errors.As(err, &ves) // ves[i].Path, ves[i].Code
}
c := b.Clone()                          // 編集用の複製
for r := range c.Rooms.All() { _ = r }  // 走査
data, _ := json.Marshal(b)              // 参照は ID 文字列
```

(2026-12 注記: 例の `f64` は未定義だったので、`eeslism.Ptr`(`building_helpers.go`)に直した。2026-12-14 に、この例と下の段階3の例を
リポジトリを replace で参照する別モジュールに写して `go build`・`go vet` が通ることを確かめた。`living` は使わないと
コンパイルエラーになるので、写すときは `_ = living` 等が要る。)

godoc の `ExampleBuilding`(`building_example_test.go`)も参照。

### 検証

- `TestBuilding_LiftLowerDocumentAllCases`: 比較テストの全入力114件で lift が成功し、
  lower(lift(doc)) が lift→lower の不動点、JSON を経由しても同じ InputDocument、Validate が nil。
  元の InputDocument と完全に同じになるのは103件。違う11件はすべて build で同じ Model になる書き換え
  (ROOM: 外表面・隣室のラベルの明示/省略位置の正規化、SCHNM: 設定値と切替の年間スケジュールの並びの
  再グループ化、RESI/APPL: 室の並び順への整列)。
- `TestBuilding_RoundTripOutputs`: テキスト → parse → lift → lower → buildModel → 計算 の出力
  (全 .es・中間ファイル・標準出力・エラー)が今の経路とバイト一致。lift → JSON → lower、
  `EffectiveDefaults()` を lower した場合も同じ。既定は代表12ケース、`EESLISM_BUILDING_ALL=1` で全114ケース
  (全件一致を確認済み)。
- `TestBuilding_EditMatchesTextEdit`: Building で室容積と層の厚さを編集した結果が、同じ編集をテキストに
  施した結果とバイト一致。
- `FuzzEntryBuilding`(`building_fuzz_test.go`): FuzzEntry と同じ変異入力を Building 経路でも計算し、
  正常終了なら .es と標準出力が一致、入力エラーなら両方とも `*ExitError`(メッセージは比べない)、
  Building 経路で panic しないことを確かめる。回帰ケースは `TestBuilding_FuzzRegressInputs`。
- テキスト経路への影響: 既存ファイルへの変更は `InputDocument.Week`(parse 時の WEEK を保持。
  buildModel は使わない)と、テスト専用の `EntryOptions.docHook`(非公開。parse 直後の InputDocument を
  差し替える)だけ。

## Building の計算・読み込み・書き出し(段階2)

```
テキスト ─ParseBuilding→ Building ─Run→ 計算(.es は EntryOptions.Output へ)
                            └─Format→ テキスト(C版でも同じ入力を確かめられる)
CLI: テキスト → parse → InputDocument → lift → Building → apply → build → 計算(段階③。Validate は Run だけ)
```

### 公開 API(`building_run.go`・`building_format.go`)

```go
func Run(ctx context.Context, b *Building, opts EntryOptions) error
func ParseBuilding(r io.Reader, opts EntryOptions) (*Building, error)
type ParseError struct{ Msg string; Err error }   // Msg = C版と同じ文言("xxx <key> xxx ..." の行)、Err = *ExitError
func (b *Building) Format(w io.Writer) error       // = FormatWith(w, FormatOptions{})
func (b *Building) FormatWith(w io.Writer, opts FormatOptions) error
func (b *Building) FormatMaterials(w io.Writer) error     // Materials を wbmlist 形式で
func (b *Building) FormatCompressors(w io.Writer) error   // Compressors を reflist.efl 形式で
func (b *Building) FormatPumpFanCurves(w io.Writer) error // PumpFanCurves を pumpfanlst.efl 形式で
type FormatOptions struct {
	MaterialCatalog       string // 空でなければ wbmlist=<名前>; を書く
	EquipmentCatalogFiles bool   // Compressors・PumpFanCurves はカタログ側に置く(検査しない)
	CatalogFS             fs.FS  // Compressors・PumpFanCurves と比べるカタログ(nil なら ParseBuilding の記録)
}
type EntryOptions struct{ ...; Name string }      // Run / ParseBuilding の入力名(既定 "building")
```

```go
// 一から組んで計算(godoc: ExampleRun)
out := eeslism.NewMemOutput()
err := eeslism.Run(ctx, b, eeslism.EntryOptions{CatalogFS: os.DirFS("Base"), Output: out, Name: "room"})
rm, _ := out.File("room_rm.es")

// テキストを読み、編集して計算(godoc: ExampleParseBuilding)
b, err := eeslism.ParseBuilding(strings.NewReader(text), eeslism.EntryOptions{CatalogFS: os.DirFS("Base")})
c := b.Clone()
c.Rooms.ByName("TestRoom").Volume = &vol
err = eeslism.Run(ctx, c, eeslism.EntryOptions{CatalogFS: os.DirFS("Base"), Output: out, Name: "case"})
```

- **Run**: 最初に `b.Validate()` を呼び、問題があれば計算せずに `ValidationErrors` を返す。lower した
  InputDocument から、テキスト経路と同じ `applyInputDocument` → `buildModel` → 計算(`runEntry` を
  `EntryContext` と共有)を行う。b は変更しない。(2026-12 注記: 段階③以降は lower せず、Building から
  `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)` を通る。テキスト経路と共有するのは同じ)
  - **Output は必須**(nil なら `errRunOutputRequired`)。Building には「入力ファイルの隣」が無いため
    (メモリ入力の `errOutputRequired` と同じ考え)。
  - **出力名は `opts.Name`**(テキスト経路の InFile に当たる。出力ファイル名・`.es` の見出し・PCM テーブルを
    探すディレクトリの元)。空なら "building"。ctx を第1引数に取る形は `EntryContext` と同じ。
  - **カタログ・気象データは `opts.CatalogFS` のルート**(nil なら OS の "Base"。CLI の `--efl` の既定)。
    Building に無い参照ファイル(`PCMTables` に無い PCM テーブル、VCFILE のデータ)は `opts.InputFS`。`opts.Input` は使わない。
  - テキストを読む段の通常メッセージ("=== GDAT"、`<<Gdata>>` 等)は出さず、`.ewk` も作らない。それ以外
    (`.es`・`.log`・日影の `.gchi`・エラー時の標準出力)は同じ内容のテキストを `EntryContext` で計算したものと一致する。
  - エラー・中断・後始末・並行実行は `EntryContext` と同じ(`*ExitError`/`*PanicError`/`*InterruptedError`。
    開始前に取り消し済みなら `Func: "Run"`)。
  - **外皮だけの Building(SYSCMP/SYSPTH が無い)も計算できる**: 室の要素(SYSCMP)と室の結線(SYSPTH の
    `Roomelm`)は機器が無くても必要で、無いと Go は入力エラー「室の要素がありません」、C版はクラッシュ。
    C版 eespre にはかつて空の `SYSCMP *`/`SYSPTH *` を末尾に足す処理があった(現在はコメントアウト)ので、
    Run(と Format)は室があってこの2つが無い文書の末尾に空のセクションを足す(`ensureSystemSections`)。
    テキスト経路は C版と同じく足さない。
- **ParseBuilding**: CLI と同じパーサ(Eesprera → Eespre → parseInputDocument)で読み、lift する。
  カタログは `opts.CatalogFS`(nil なら OS の "Base")から読み、壁体の材料は `Building.Materials`、EQPCAT の
  特性は Raw に入る。解析で C版が exit する入力は `*ParseError`(`Msg` は Eprint 形式の行を出た順に。最後の
  行が打ち切りの原因。`Err` は `*ExitError`)、Building で表せない書き方は `*LiftError`、Go 版の panic は
  `*PanicError`。プロセスを終了せず panic もしない。`opts.Stdout` に CLI と同じ解析中の標準出力を書く。
  ファイルは一切書かない(ログ・中間ファイルは捨てる)。Validate は呼ばない。

### 適用処理の切り離し(`applyInputDocument`)

(2026-12 注記: 段階③で廃止。いまの経路は `liftInputDocument` → `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)`。`applyInputDocument` の役割は Building を読む `applyBuilding`
(`eeslism/eeinput_s.go`)が、`eeinputDocument` の役割は `eeinputBuilding` が引き継いだ。下記「経路の一本化(段階③)」。以下は当時の記録)

`parseInputDocument` は Simc の実行条件にも `Wd` にも触らず、InputDocument(とカタログ)だけを作る。
`applyInputDocument(doc, efl_path, Simc, Wd, parsed)` が InputDocument だけから適用する:
曜日表 `Simc.Daywk`(WEEK + dayweek.efl)、題目 `Simc.Title`(TITLE)、GDAT(`applyGdat`: 計算期間・
時間間隔・気象データ名・出力名・出力指定、`Wd.RNtype/Intgtsupw`、`Simc.Wdtype`、単位。結果は各 GDAT の
`gdatApplied` に入れ、`buildModel` が C版と同じ位置で反映)。Building 経路(`parsed=false`)では
ログファイルもここで作り、InputDocument に無いカタログ(dayweek.efl、材料の無い WALL の wbmlist.efl、
EQPCAT の reflist/pumpfanlst)を読む。

テキスト経路の出力(標準出力の順序・ログの中身・エラーの時点)を変えないため、パース段に残したもの:

| パース段に残したもの | 理由 |
|---|---|
| GDAT を読んだ時点の入力エラーの検査(`checkGdat`: dTime<60・月日の範囲 FNNday) | 後続セクションのパースエラーより先に出る(どのエラーで止まるかが変わらない) |
| GDAT を読んだ時点の通常メッセージ(`printGdat`: 周期定常の警告・`<<Gdata>> dtm=`、`== File  Output=`) | 標準出力の順序 |
| GDAT を読んだ時点のログファイル作成(`openGdatLog`) | 後続セクションのパース時の診断メッセージがログに入る(C版と同じ) |
| `*debug` の parseRoom への反映(ローカル変数) | 同上(`Simc.Debug` への適用は apply) |
| カタログの読み込み(dayweek.efl・wbmlist.efl・reflist.efl・pumpfanlst.efl)→ InputDocument | 読めないときのエラーの時点。dayweek は `InputDocument.dayweek`(非公開)に入れる |
| WEEK の曜日表の入力エラーの検査(作った表は捨てる) | 同上 |

`buildGdat` は check/print/apply/openLog を C版 Gdata の順に呼ぶ関数として残した(単体テスト・`Gdata` 用)。
`Eeinput` の後半は `eeinputDocument(doc, Ipath, efl_path, Simc, parsed)` に切り出し、Run と共有する。
`EntryContext` の本体は `runEntry(ctx, efl_path, opts, files, read)` に切り出した(read がテキスト/Building)。

### CLI の Building 経由(`viaBuilding`)

(段階③で廃止。テキストはすべて Building を通る。下記「経路の一本化(段階③)」)

`Eeinput` は parse の後に `viaBuilding(doc)` を呼び、lift → Validate → lower した文書で build する。
ただし lower は表現を正規化する(ROOM のラベルの明示/省略位置、SCHNM の再グループ化、RESI/APPL の室順への
整列、同じ室の VENT 行の後勝ちの解消、セクション順の固定)ので、壊れた入力では build の最初のエラー(= CLI の
メッセージ)が変わりうる。実例: ファジング回帰 `001_Qischdlr` は RESI の2行に未定義のスケジュール名があり、
Validate はそれを内部変数名(Expr)と区別できずに通すが、RESI を室順に整列すると先に評価される行が入れ替わり、
`CBEResi` ではなく `MBResi` のエラーになった。そこで **lower した文書を使うのは次をすべて満たすときだけ** にし、
それ以外は元の InputDocument で build する(= Building を通さない。C版と同じメッセージ):

1. lift が成功する(`*LiftError` の入力 — 表すセクションの重複・依存順の違反・未定義の室への VENT 等 — は通さない)
2. Validate が問題を報告しない(入力エラーのある Building は通さない)
3. lower した文書のセクションの並びが元と同じで、**ROOM 以外のセクション(SCHTB/SCHNM/WEEK を含む)の内容が
   元と JSON で一致する**。違ってよいのは ROOM の表現の正規化だけ(室・部位の並びは変わらず、参照先は
   Validate がすべて解決済みなので build の評価順もエラーも変わらない)
4. lift/lower/Validate が panic しない(Go 版のバグで CLI を落とさない)

実績: 比較テストの全114入力 + ファジングのシード20件 + 回帰163件の 297 入力のうち 175 入力で lower した
文書が使われ(残りは入力エラー・RESI/APPL の整列等で元の文書。既定の代表12ケースでは 195 入力中 74)、全入力で出力・標準出力・エラーが Building を
通さない経路と完全一致(`TestEntry_ViaBuildingMatchesDirect`。テスト専用の `EntryOptions.directDoc` で比較)。
`FuzzEntryBuilding` の不変条件にも「CLI の経路は Building を通さない経路と完全一致」を足した。

### Format(`building_format.go`)

`Format` は lower した InputDocument(Run と同じく `ensureSystemSections` を当てたもの)を、CLI・C版が読める
テキストにする(`formatInputDocument`)。そのテキストを計算すると Run と同じ計算になる。

- Building が表すセクション(TITLE、GDAT、SCHTB/SCHNM の `%s`/`%sn` 行、WEEK、EXSRF、PCM、WALL、WINDOW、
  SUNBRK、ROOM、RESI、APPL、VENT)は Building の内容から書く(parse すると同じ DTO に戻る形)。
- **Raw は原文を書く**: parse が Building の表さないセクションの原文トークン列(注釈・`%s` 行を除いた Eespre 後の
  トークン)を `InputSection.src`(非公開。JSON には出ない。`Clone` は引き継ぐ)に残し、Format はそれを書く。
  原文の無い Raw(JSON から読んだ Raw・プログラムで作った Raw)は Format がエラーを返す(空の SYSCMP/SYSPTH は除く)。
  Raw の DTO を編集しても Format には反映されない(段階3で機器・系統を表すまでの制限)。
- **材料**: テキストの WALL は材料をカタログから名前で引く。`FormatMaterials` が `Building.Materials` を wbmlist 形式
  (容積比熱は kJ、build で元の値に戻る最短表記)で書き、`FormatWith(w, FormatOptions{MaterialCatalog: "my.wbm"})`
  が WALL の前に `wbmlist=my.wbm;` を書く(そのファイルをカタログに置く)。空なら書かない(カタログの wbmlist.efl。
  テキストから ParseBuilding した Building はこれで同じ計算になる)。
- **題目**: `Building.Title` は「題目の語を空白1つで連結した素の文字列」にした(lift が C版の形
  `"  語  語   "` から語を取り出し、lower が `cTitleText` で C版の形に戻す。全角空白だけの語も保つ。
  読んだ題目から Title が変わっていなければ、lower は読んだ C版の形(非公開フィールド。Clone は引き継ぎ、JSON を通すと
  消える)をそのまま使うので、`TITLE foo =;` のような題目も lift → lower で変わらない)。
  これで一から組んだ Building でも Run と Format → テキストの .es の題目行が一致する。
- 制限: PCMTables は書かない(テキストではファイル名で参照するので、同じ名前のファイルを入力の隣に置く)。
- Compressors・PumpFanCurves は段階3の「Format」の「圧縮機・ポンプ/ファンの特性」を参照。
  ROOM の形態係数の直接入力(Fij)は未対応でエラー。`TITLE foo;` のように `;` が語に付いた題目は Format したテキストでは末尾の空白が変わり(lift → lower だけなら変わらない)、
  空の題目 `TITLE ;` は TITLE セクションごと落ちる(Simc.Title が "" になる。比較テストの入力には無い)。

### Pos(行番号)

ParseBuilding で読んだ Building の Validate のエラー(`ValidationError.Pos`)と `*LiftError.Pos` に、問題の要素を
書いた元の入力テキストの行番号を付けた(`building_pos.go`)。

**位置の型**: 行番号だけ(`int`、1始まり、0 は不明)。列は持たない(Validate のエラーは要素単位で、要素は行単位に
書くので行で足りる)。ファイル名も持たない(入力は1ファイルで、名前は呼び出し側が `EntryOptions.Name` で知っている。
材料のカタログ等、入力以外のファイルの位置は表さない)。`ValidationError.Pos` の型・JSON(`pos,omitempty`)は
既存のまま。

**DTO の原則との整合**: 位置は DTO・Building の公開型に入れない(フィールドを足さない)。「生トークンを残さない」
「JSON で往復」を保つため、どちらも**並行する位置表**に持つ。

| 層 | 置き場所 | キー → 値 |
|---|---|---|
| トークン | `EeTokens.lines`(tokens と並行) | トークン → 元の行 |
| DTO | `InputDocument.srcPos`(非公開 `posTable`) | DTO 要素のポインタ(`&in.Rooms[i]`、`&rd.Surfaces[j]`、`*RunSpec` 等)→ 行 |
| Building | `Building.pos`(非公開 `posTable`) | Building 要素のポインタ(`*Room`、`*Surface`、`*AirFlow` 等)→ 行 |

DTO 構造体に非公開フィールドを足す案は、DTO の単体テスト(`cmp.Diff`)が非公開フィールドで panic し、また DTO の
比較(lower の不動点等)に位置が混ざるので採らなかった。JSON には出ない。JSON から作った Building・
プログラムで追加した要素は表に無く Pos は 0。`Clone`(と `EffectiveDefaults`)は表を引き継ぐ(元と複製を同じ順で
走査して要素を突き合わせる `clonePos`)。CLI の経路(Eeinput)は位置を記録しない(`parseInputDocument` の src が nil)。
(2026-12 注記: 段階③で変わった。いまは CLI も元の入力の行番号を記録する(`eesprera`/`eespre` の行の表を `eeinputText` に渡す)。
下記「経路の一本化(段階③)」の「方式」)

**前処理での対応づけ**:

- `eesprera`(Eesprera の本体。Eesprera は文字列だけを返すラッパー)が「出力の行 → 元の行」の表を返す
  (注釈・空行だけの行を落とすので行がずれる)。
- `NewEeTokens` は各トークンに渡された文字列での行番号を付ける。`eespre`(Eespre の本体)は Eesprera の出力の
  トークンを表で元の行に直し(`mapLines`)、論理行を組み立て直す。Eespre は論理行の連結・`%s`/`%sn` 行の切り出し・
  WEEK の分離・セクション名や `*` の改行を行うが、**トークンの並びは変えない**(改行の位置だけが変わる)。そこで
  行単位ではなく、bdata・schtba・schnma それぞれの「改行以外のトークンの元の行」を並びで持つ(`inputSrc`。WEEK と
  `wbmlist=` は行1つ)。`parseInputDocument` は再トークン化したトークン列に順に割り当てる(`setSrcLines`。数が
  合わなければ全部不明)。出力のテキスト(.ewk を含む)は変えない。
- parseXxx は要素を作るときに先頭トークンの行(`lastLine`・`prevLine`)を控え、要素の並びが確定してから
  (append の途中では要素のアドレスが変わる)`markLines` で表に記録する。ROOM の部位は論理行の中の部位の記述が
  始まるトークン(`-X`・ラベル `xxx:`、部位の読み取り中なら行頭)の行(室の最初の論理行は室の設定値から始まるため)。

**対象にした要素**: GDAT(`run` = セクション名の行、`run.run` = RUN の行)、WEEK、EXSRF(既定値の行・外表面)、
材料(`wbmlist=` を書いた場合はその行、既定のカタログなら 0)、PCM、壁体、窓、日除け、室、部位、VENT(換気・すきま風)、
室間換気、RESI(在室者・快適性)、APPL(照明・機器顕熱・潜熱・電力・ガス)、SCHTB/SCHNM(季節・曜日・1日/年間の設定値・
切替スケジュール)。同じ室の VENT/RESI/APPL が複数行あれば、入れ物(`Ventilation` 等)は最初の行、中身(`Outdoor` 等)は
それを書いた行。lift がテキストの約束事を解いて作った値(ラベルの引き継ぎで明示した部位の外表面・隣室、
`*sfe` の引き継ぎ、日除けのタイプの引き継ぎ)は、その値を持つ要素(部位・室・日除け)を書いた行を指す。
`*LiftError` は重複・順序違反のセクション名の行、未定義の室を書いた VENT/RESI/APPL の行。

**機器・系統・制御の要素**(段階3の後に追加。下記「機器・系統・制御への適用」の方法で付けた):

| 要素 | パス(Validate と同じ書き方) | 行 |
|---|---|---|
| EQPCAT のカタログ(`coils`〜`evapCoolers` の15種) | `boilers[名前]`・`boilers[i]` 等 | 機器種別キーワード(`BOI` 等)の行 |
| SYSCMP の要素 | `components[名前]`・`components[i]` | 要素名の行(`(V1 V2)` の組は `(` の行) |
| SYSPTH の経路・末端経路・節点 | `systemPaths[名前]`・`systemPaths[i]`、その下の `.branches[j]`・`.branches[j].nodes[k]` | 経路名の行、末端経路の始まりの `>` の行、要素名の行 |
| CONTL の制御 | `controls[i]`(名前が無いので添字の形だけ) | 先頭の語(`if`・`LOAD`・`x=y`・`TVALV`)の行 |

- 名前の無い要素・名前が重複する要素は添字の形で引く(`posElements` は名前の形と添字の形の両方を登録する。
  `components[-]` のように名前が記号だけの要素も名前の形でそのまま引ける)。
- 前処理が補った改行のトークン(行を持たない)が節点になる壊れた入力では、その前の語の行(改行はその行の終わり。
  `prevSrcLine`)。
- 圧縮機(`Compressors`)・ポンプ・ファンの特性はカタログファイルの内容なので位置を持たない(材料の既定カタログと同じ)。
  室の `-Nin`(`Room.SupplyAirInlets`)は室の行を指す(SYSCMP の行ではない)。
- 機器の `*LiftError` の Pos は表せない値を書いた行: STANK の `-S`、SYSCMP の `-V`/`-S`・`-Tinit` は語ごとに行を
  控え(parse が `&toks[i]` に `markLines`)、表せない語の行(`tokError` が語の添字を運び `tokenPos` が引く)。
  語の分からないエラー(`t= がありません`、種類が `-V` を持たない等)は最初の語の行、`-c` と `-type` の両方・
  組込み要素への指定・`-e` に LOAD が無い等は要素・制御の行。

**Validate が Pos を埋める**: Validate の各検査には手を入れず、最後に `fillPos` がエラーのパスから要素を引く。
`posElements` が位置を持ちうる要素を Validate と同じパスの書き方(`elemPath`。名前の形と添字の形の両方)で列挙し、
エラーのパスに最も長く前置一致する要素(`.` か `[` の手前まで)の行を入れる。その要素が位置を持たなければ
(追加した要素)親の行ではなく 0。対応する要素の無いエラー(`run required` = GDAT が無い、`materials required` 等)
は 0。名前が重複する要素は名前の形のパスでは最初の要素の行になる(重複そのものは添字の形で報告される)。

**Error()**: Pos があれば `"行 N: パス: 説明 (種類)"`、無ければ従来どおり `"パス: 説明 (種類)"`。
`*LiftError` も同様に `"eeslism: 行 N: セクション を Building で表せません: 説明"`。CLI は Validate・lift の
エラーを表示しない(viaBuilding は捨てる)ので、CLI の C 互換メッセージ・終了コードは変わらない。
(2026-12 注記: 段階③で変わった。いまの CLI は Validate を呼ばないが、lift が拒む入力は `buildingInputErrorExit` で
`xxx <Building> xxx 行 N: <セクション> を Building で表せません: ...` を出して止まる(終了コード 1、または `LiftError` が持つ
C 版の終了コード)。下記「経路の一本化(段階③)」の「方式」)
解析段の `*ParseError`・`*ExitError` には位置を付けていない。

**機器・系統・制御への適用**(実装済み): 同じ方法で付ける。(1) parseXxx(parseEqcat・parseCompo・parsePath・
parseContl。STANK の `-S` は Stankdata)で要素の行を控えて `markLines`/`markLine` で記録、(2) lift
(`liftSystem` に `src` を渡す)で `addAt`/`b.setPos(要素, src[&DTO要素])`、(3) `posElements` にその要素とパス
(Validate のパスと同じ書き方)を足す。Validate・lift の検査そのものは変えていない(位置を足しただけ)。
CLI の経路は位置を記録しない(`rec` が nil で `markLines` は何もしない)ので出力・メッセージは変わらない。
(2026-12 注記: 段階③以降は CLI も位置を記録する。上の注記を参照)

### 検証(段階2)

| テスト | 内容 | 結果 |
|---|---|---|
| snapshot check | CLI の全出力(.es・.ewk・.log・標準出力・終了コード) | 115 ケース 3259 ファイル完全一致(適用の切り離し後・CLI 切り替え後とも) |
| ファジング回帰・シード | 変更前後で全183入力の標準出力・エラー・全出力ファイルをダンプして比較 | 完全一致 |
| `TestEntry_ViaBuildingMatchesDirect` | CLI 経路と Building を通さない経路の出力・標準出力・エラー | 全件(114 + シード20 + 回帰163 = 297 入力、うち 175 で lower した文書を使用)一致 |
| `TestRun_MatchesEntry` | テキスト → EntryContext と、テキスト → ParseBuilding → JSON → Building → Run の全出力・エラー | 全114件一致(`EESLISM_BUILDING_ALL=1`。既定は代表12件)。終了コード 9/15 で止まる2件もエラーと途中の出力まで一致 |
| `TestRun_MinimalBuilding` | 一から組んだ外皮だけの1室(外壁4面・屋根・窓。SYSCMP 無し)を Run | 自然室温が計算される |
| `TestBuildingFormat_MinimalMatchesC` | 上の Building の Run の .es と、Format したテキストを C 版で計算した .es(`testdata/building_minimal`) | 全12ファイル バイト一致 |
| C版での Format の確認(手動) | 代表12ケースで、元のテキストと Format したテキストをそれぞれ C 版で計算 | 全ケース全 .es がバイト一致 |
| `TestBuildingFormat_*` | Format の不動点(全114件)、テキスト → Building → テキスト → 計算が元とバイト一致(代表・全件)、一から組んだ Building(独自材料 + FormatMaterials)、原文の無い Raw のエラー、題目の往復 | 全件一致 |
| `TestRun_Errors` | Validate の問題 → `ValidationErrors`(何も書かない)、Output なし・nil・取り消し済み、気象データ・カタログが無い → `*ExitError` | — |
| `TestRun_ContextDeadline` / `TestRun_NoLeak` / `TestRun_Concurrent` | Building 経路の年間計算を 300 ms で中断(期限から 100 ms 以内に返る)、中断・入力エラー・正常を繰り返して FD・ゴルーチンが増えない、並行実行(年間計算の取り消しと混在)が単独実行と一致(`-race`) | — |
| `TestParseBuilding_Errors` | 回帰163件: 71件が `*ParseError`(終了コード・文言が CLI と一致、標準出力も CLI と同じ)、5件 `*LiftError`、87件は解析成功 | — |
| `TestBuildingPos_FuzzRegress` | 回帰ケースのうち Building の段階で検出する34件(Validate 26、`*LiftError` 8)で、Pos が問題の要素の行(入力から正規表現で求めた行。`run required` は 0、それ以外のエラーはすべて Pos > 0)を指す。機器・系統の Validate(016 の `components[-]`、064/065/150 の `systemPaths[A]` の末端経路・節点)と機器の `*LiftError`(038/041/168 の STANK `-S` の表せない語の行。038 はキーワードの次の行)を含む | 全件一致 |
| `TestBuildingPos_SystemLiftErrors` | 機器・系統の `*LiftError` で、Pos が表せない値を書いた行(`-V`・`-Tinit`・STANK `-S` は要素の次の行に書いた表せない語の行、`-c` と `-type` の両方は要素の行)を指す | 一致 |
| `TestBuildingPos_CommentsAndSchedules` | 注釈・空行・`%s`/`%sn` 行(ROOM の途中を含む)・WEEK・複数行の論理行を含む入力で、Validate の Pos と28要素の位置が目印の行と一致 | 一致 |
| `TestBuildingPos_JSONCloneEdit` | JSON から作った Building は Pos 0(JSON に位置が出ない)、Clone・EffectiveDefaults は同じ Pos、追加した壁体・部位は 0、元の要素は元の行、Error() の形 | — |
| `TestBuildingPos_AllCases` | 比較テストの入力(既定は代表、`EESLISM_BUILDING_ALL=1` で全114件)で材料・圧縮機以外の全要素が位置を持ち、その行に要素の名前(部位は `-X`)がある。機器カタログ(15種)・SYSCMP の要素・SYSPTH の経路(名前)・末端経路(`>`)・節点(要素名)・CONTL の制御(先頭の語)を含む(全114件で約1,500要素)。CLI の経路は位置を記録しない | 全件一致 |
| `FuzzEntryBuilding` | 不変条件に「CLI 経路は Building を通さない経路と完全一致」を追加 | 5分(24,856 実行)で違反なし。途中で見つかった1件(`;` が語に付いた題目が lift → lower で空白1つ変わる)は題目の原形の保持で直し、`testdata/fuzz/FuzzEntryBuilding` に回帰入力として残した |

(2026-12 注記: `TestEntry_ViaBuildingMatchesDirect` と `EntryOptions.directDoc` は段階③で削除した。Building を通さない経路が無くなったため。
`FuzzEntryBuilding` の不変条件もそれに合わせて変えた(下記「経路の一本化(段階③)」))

### 段階3への申し送り

- **buildModel の Building 直受け**(2026-12 注記: **済**。段階②・段階③): 今は Building → lower → InputDocument → buildModel。直受けにすると lower の正規化
  (RESI/APPL の整列・VENT の後勝ち等)が build の評価順に直接効くので、壊れた入力のエラーメッセージを C と
  一致させる方針(`viaBuilding` の条件)をどう保つかを先に決める必要がある(テキスト経路は InputDocument の
  buildModel を残すのが安全)。
- **Validate で拾えない入力エラー**: `ValueRef.Expr`(内部変数名・未定義のスケジュール名)の存在確認。
  `001_Qischdlr` のように「名前の解決が build まで遅れる」ものは、Building 経路では最初に見つかるエラーが
  テキストと違いうる。内部変数名の一覧(室名_Tr 等)を Validate が作れるようにするのが本筋。
  → 対応済み(「値・式の欄の名前の検査」)。
- **Raw の名前・原文**: Raw(機器・系統・制御・日影)の中の室名等は文字列のまま改名に追従せず、Format は原文を
  書くので Raw の DTO 編集は反映されない。機器・系統を Building に表すときに解消する。
- **Pos(行番号)**: 外皮・機器・系統・制御とも実装済み(上記「Pos(行番号)」)。
- **Run の標準出力**: テキスト経路の解析段の通常メッセージ("=== ..."、`<<Gdata>>` 等)は出さない。
  必要なら applyInputDocument の Building 経路で `printGdat` 等を出す。(2026-12 注記: `applyInputDocument` は段階③で廃止し、
  役割は `applyBuilding` に移った)
- **ensureSystemSections**: 外皮だけの Building のために Run/Format が空の SYSCMP/SYSPTH を足す。機器・系統を
  Building に表すときは、その表現の既定値として扱うのがよい。

## Building の機器・系統・制御(段階3)

EQPCAT(reflist・pumpfanlst を含む)・SYSCMP・SYSPTH・CONTL を Building の型で表し、`Raw` から外した。
`Raw` に残るのは VCFILE と日影の幾何(DIVID/COORDNT/OBS/TREE/POLYGON/SHDSCHTB)だけ。
(2026-12 注記: 日影の幾何は段階4で型にしたので、いまは VCFILE だけ)
コードは `building_system.go`(型)・`building_system_lift.go`・`building_system_lower.go`・
`building_system_validate.go`・`building_system_format.go`。

### 型

| フィールド | 型 | テキスト |
|---|---|---|
| `Coils`・`Boilers`・`Collectors`・`PVs`・`HeatPumps`・`Pipes`・`Tanks`・`HeatExchangers`・`Pumps`・`VAVs`・`OMVAVs`・`StorageHeaters`・`TotalHeatExchangers`・`Desiccants`・`EvapCoolers` | 機種ごとの `Collection`(ID は `CatalogID`) | EQPCAT の HCC・BOI・COL・PV・REFA・PIPE・STANK・HEX・PUMP・VAV・OMVAV・STHEAT・THEX・DESI・EVAC |
| `Compressors` | `Collection[Compressor, CompressorID]` | reflist.efl(+ EQPCAT に書いた圧縮機) |
| `PumpFanCurves` | `[]PumpFanCurveSpec`(`Collection` ではない。2026-12 注記で訂正) | pumpfanlst.efl |
| `Components` | `Collection[Component, ComponentID]` | SYSCMP の行 |
| `SystemPaths` | `Collection[SystemPath, SystemPathID]`(分岐は `[]*PathBranch`、ID は `BranchID`) | SYSPTH |
| `Controls` | `Collection[Control, ControlID]` | CONTL |

- **カタログと要素**: `Component.Catalog` はカタログのハンドル(`CatalogID`。機種はハンドルの接頭辞で決まる)。
  カタログを持たない要素(弁 V/VT、流入 FLI、HCLD/HCLDW、RMAC/RMACD、QMEAS、ボイラ BA 等)は `Component.Type`。
  ヒートポンプのカタログは圧縮機を `Compressor CompressorID` で、蓄熱暖房器は PCM を `PCMID` で参照する。
- **機種固有のパラメータ**: `-V` は FLI → `Inflow`(t=・x= を `VarRef` で)、RMAC → `RoomAC`、RMACD → `RoomACDetail`
  (未知のキーは `Extra` に順序付きで残す)。`-Tinit` は `InitialTemp`(単一値・`E`・層ごとのリスト)。
  STANK の `-S` は `Tank.Layout`(`TankLayout{Divisions, Ports}`。ポートの熱交換器も型付き)。
  これ以外の機種の `-V` 等、型にできない書き方は `*LiftError`(テキスト経路は元の文書で build するので CLI は不変)。
  (2026-12 注記: 段階③以降は CLI でも `*LiftError` の入力は入力エラーで止まる。`buildingInputErrorExit`)
- **単位**: SI。DESI の粒径(cm → m)・質量(g → kg)・充填密度(g/cm³ → kg/m³)を lift が換算し、lower が
  `unitInverse`(元の値に戻る最短表記)で戻す。
- **組み込み要素**: 市水 `_CW`・外気 `_OA` は定数 `CityWater`・`OutdoorAir`(`ElementID`)、室は `ElementID(RoomID)`、
  放射パネル(パネル層を持つ部位)は `SurfaceID`("sf<n>"。`Surface.ID`)。弁の対(`(A B)`)の2つ目は
  `SecondValve(id)`(= id + "/2")。どれも `ElementID` として経路・制御から同じ形で参照する。
  SYSCMP に組み込み要素と同名の行を書くと、build は室の `-Nin` しか使わないので、Building では
  `Room.SupplyAirInlets *int` にした(`_CW`/`_OA` の FLI の空行は捨てる。他は `*LiftError`)。
- **SYSPTH**: `SystemPath{Name, System, Fluid, Branches}`、`PathBranch{Name, Flow, Rate *FlowSpec, Nodes}`、
  `PathNode{Element ElementID, Port string, BatchSchedule SwitchID, Label *string}`。ノードは要素のハンドルで繋ぐ。
  分岐 ID は Building 全体で一意("br1"…)。分岐名を省略したときの Plist 名(`Path<N>`)とラベル付きノードの名前
  (`要素:ラベル`)は lower が計算する(`branchPlistName`・`branchLabelName`)。
- **CONTL の参照 `VarRef`**: `{Element, Schedule, Switch, Exterior, Path, Branch, Var, Expr}` のどれか1つ。
  `ElementVar(id, "Tout")` 等。名前は lower が書くので改名に追随する。build の解決順(`ctlvptr`: スケジュール →
  切替 → 気象 → 外表面 → 経路・ラベル → VCFILE → 要素)で lift が解決し、解決できない名前は `"?name"`
  (`UnresolvedRef`、Validate の dangling-ref)。数字・気象データ・VCFILE は `Expr`。右辺の ON/OFF/COOL/HEAT/数値も `Expr`。
  `Control{If, And, Or, Settings, Valve}`、`Setting{Load *LoadMode, LoadElement, Left, Right}`。

### 使い方

```go
b := eeslism.NewBuilding()
// ... 室・壁(床パネル FloorPanel を含む)を組む。living は床パネルを持つ室の RoomID
cat := b.Boilers.Add(eeslism.Boiler{Name: "floorboiler", Rating: eeslism.ExprValue("3200")})
pumpCat := b.Pumps.Add(eeslism.Pump{PumpCatDef: eeslism.PumpCatDef{Name: "circpump", Kind: "PUMP", Type: "C",
	Go: eeslism.Ptr(0.128), Wo: eeslism.Ptr(60.0), Qef: eeslism.Ptr(0.1)}})
boi := b.Components.Add(eeslism.Component{Name: "Boiler", Catalog: cat})
pmp := b.Components.Add(eeslism.Component{Name: "CircPump", Catalog: pumpCat})
panel := b.SurfaceElement(living, 5) // 室 living の 5 番目の部位(パネル)
path := b.SystemPaths.Add(eeslism.SystemPath{Name: "FloorHeatingPath", System: "A", Fluid: eeslism.FluidWater,
	Branches: []*eeslism.PathBranch{{Flow: &eeslism.FlowSpec{Value: eeslism.Ptr(0.128)}, Nodes: []*eeslism.PathNode{
		{Element: eeslism.ElementID(pmp)}, {Element: eeslism.ElementID(boi)}, {Element: panel}}}}})
b.Controls.Add(eeslism.Control{Settings: []eeslism.Setting{{Left: eeslism.VarRef{Path: path}, Right: eeslism.ExprVar("ON")}}})
b.Controls.Add(eeslism.Control{Settings: []eeslism.Setting{{Load: &eeslism.LoadMode{}, LoadElement: eeslism.ElementID(boi),
	Left: eeslism.ElementVar(eeslism.ElementID(boi), "Tout"), Right: eeslism.ExprVar("45")}}})
b.Components.ByName("Boiler").Name = "MainBoiler" // 経路・制御の参照は追随する
err := b.Boilers.Remove(cat)                       // 要素が参照しているのでエラー(参照元のパス)
```

(2026-12 注記: 元の例はコンパイルできなかった(`Boiler` に `BoilerCatDef` の埋め込みは無く `Name` を直接持つ、`ValueRef` に
`Value` は無い、流量は比率の `Rate` ではなく `Flow`、`pumpCat`・`path` が未定義・未使用)。`building_system_example_test.go` を手本に
直し、2026-12-14 に別モジュールで `go build`・`go vet` が通ることを確かめた。)

完全な例は `building_system_example_test.go`(`radiantFloorSystem`)。

### 削除と参照

`forEachRef` に機器・系統・制御の参照(`forEachSystemRef`)を足したので、`Remove` は経路・制御・カタログ・圧縮機・PCM
からの参照を数える。室の `Remove` は室そのもの(`ElementID(room)`)と室の部位(パネル `SurfaceID`)への参照も数え、
弁の要素は対の2つ目(`SecondValve`)への参照も数える。

### 並び順の正規化と `sameBuildOrder`

(2026-12 注記: `sameBuildOrder`・`canonCompnt` は段階③で削除した。いまの経路は `liftInputDocument` → `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)`。以下は当時の記録)

lower の SYSCMP は「要素の並び順 → 室の `-Nin` 行」。元のテキストで室の行が要素の間にあっても、build は室の行を
`-Nin` にしか使わないので計算は変わらない。`sameBuildOrder` は SYSCMP を `canonCompnt`(室の行を名前で集める、
`_CW`/`_OA` の空の FLI 行を捨てる、数値トークンを正規化)で比べ、空の CONTL セクションの有無は無視する。
lower は室があれば SYSCMP・SYSPTH を必ず書く(元に無ければ `sameBuildOrder` が外れて元の文書を使う)。

### Validate の追加

カタログ名の必須・重複、ボイラの定格必須、ヒートポンプの圧縮機必須、蓄熱槽の層・ポート(1文字・一意・層の範囲)、
要素名の必須・重複(組み込み要素・パネル名と衝突も)、カタログか型のどちらか1つ、既知の型、ポート文字、
`-env` と `-room` の排他、`-roomHeatEff` の範囲、`-monitor` は弁の対だけ、機種と合わないパラメータ、FLI の `Inflow` 必須、
`-Tinit` の層数、制御対象(`-control`)の機種、OMVAV の `ControlledPanels` 必須、経路の流体(W/A/a)・
分岐 ID の一意・空の分岐・`Flow` と `Rate` の排他・`BatchSchedule` は STANK だけ・流体と要素の不一致、
制御の演算子・左辺右辺の必須・弁の行の排他・弁は VT・LOAD のモード(H/C)と左辺が要素、
名前で書いたときに別のものに解決されてしまう参照(ambiguous-ref。例: 経路と同名のスケジュール)。
すべての参照の dangling-ref は従来の `refs()`(`systemRefExists`)で検査する。

C 版が許す書き方(`-sys` の値、分岐の出口の数の不一致)は正常入力で使われているので検査しない。

**ファジング回帰**: 163件のうち、従来 Building の段階で検出できなかった58件(パースで止まる71件を除く)のうち
**38件を機器・系統・制御の lift(22件)・Validate(16件)で検出**するようになった(`TestBuilding_ValidateFuzzRegress` の
`wantSystem` で固定)。残り20件は内部変数名・実行時のエラー。従来 "run required"・"walls[2].layers required" で
検出していた 038/041/168 は、機器の lift が先に止める(`*LiftError`)。

### CLI の Building 経由(段階3後)

(2026-12 注記: `viaBuilding`・`TestEntry_ViaBuildingMatchesDirect` は段階③で廃止。いまの経路は `liftInputDocument` → `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)`。以下は当時の記録)

`viaBuilding` の条件は同じ(lift 成功・Validate nil・lower 成功・`sameBuildOrder`)。機器の入力も同じ条件で通す。

`TestEntry_ViaBuildingMatchesDirect`(`EESLISM_BUILDING_ALL=1`、比較テスト114 + シード20 + 回帰163 = 297 入力)で
lower した文書を使った入力は **段階2の 175 → 段階3の 140**。内訳の目安(parse 済み文書に `viaBuilding` を直接当てた調査。
テストの計数と数件ずれる): 比較テスト 113/114 → 113/114、シード 19/20 → 19/20、回帰 43/163 → 17/163。
比較テストとシードはほぼ変わらない(外れる1件ずつは標準住宅の RESI/APPL の整列。段階2から)。減ったのは回帰で、
機器・系統・制御の壊れた入力を lift・Validate で検出するようになり、元の文書(C 版と同じメッセージ)で build する
ようになったため(意図どおり)。回帰で外れる内訳: パース失敗 71、lift 30、Validate 26、`sameBuildOrder` 19。
全297入力で CLI の出力・標準出力・エラーは Building を通さない経路と完全一致(`TestEntry_ViaBuildingMatchesDirect`)。

### Format

EQPCAT・SYSCMP・SYSPTH・CONTL を Building の内容から書く(`formatEqcat`・`formatCompnt`・`formatPath`・`formatContl`)。
Compressors・PumpFanCurves はテキストに書かない(下記)。
SYSCMP に `-`・`=` を含む名前(parse が `Ac=` 等と読む)等、テキストに書けない名前はエラー。
全114入力でテキスト → Building → テキストが不動点、代表ケースで計算結果がバイト一致。

#### 圧縮機・ポンプ/ファンの特性(Compressors・PumpFanCurves)

**入力テキストには書けない**。C 版は EQPCAT を読むと `mceqcadat.c` が実行ディレクトリの固定名ファイル
`reflist.efl`(`Refcmpdat`)・`pumpfanlst.efl`(`PFcmpdata`)を `fopen` するだけで、入力テキストに特性を書く
セクション・キーワードも、別のファイル名を指定するキーワード(WALL の `wbmlist=` に当たるもの)も無い。
Go 版も同じ(`EntryOptions.CatalogFS` の同名ファイル)。C 版で読めるテキストを保つため、Format はこれらを
テキストに書かず、カタログ側のファイルとして書く手段を用意した(`FormatMaterials` と同じ考え方)。

- `FormatCompressors`・`FormatPumpFanCurves` が reflist.efl・pumpfanlst.efl の書式で書く(値は読むと同じ値に戻る
  最短の10進表記。C 版の `Refcmpdat` は注釈行を読めないので注釈は書かない。ポンプ・ファンの係数は末尾の 0 を省く)。
  これをカタログ(Go は `CatalogFS`、C 版は実行ディレクトリ)に同じ名前で置く。
- **黙って落とさない**: lift はカタログから読んだ内容を非公開フィールド `Building.eqcatOrigin` に記録する
  (JSON には出ない。`Clone` は引き継ぐ。Raw の原文・題目の C 版の形と同じ扱い)。Format(`EquipmentCatalogFiles`
  が false のとき)は、それぞれのリストが空か記録と同じときだけ書き、違えば(プログラムで編集した、圧縮機を足した、
  JSON から読んで記録が無い、DTO に内蔵した `EqcatInput.Compressors` 等)エラーを返す。`FormatOptions.CatalogFS` を
  渡すと記録の代わりにそのカタログの reflist.efl・pumpfanlst.efl と比べる(JSON から読んだ Building 向け)。
  `EquipmentCatalogFiles: true` なら検査しない(呼び出し側が上記のファイルをカタログに置く)。
- 空のリストは lower が nil にしてカタログを読ませる(Run とテキストで同じ)ので検査しない。
- Validate は変えていない(テキストに書けるかは Format の問題で、Run は Building の値をそのまま使う)。
- 互換性への影響: JSON から読んだ Building(カタログの記録が無い)の `Format` は、Compressors・PumpFanCurves が
  空でなければエラーになった(以前は黙ってカタログの値で計算されるテキストを書いていた)。`CatalogFS` を渡せば従来どおり書ける。

テスト(`building_format_eqcat_test.go`): 冷却コイル + ヒートポンプ(`L2_equipment/cooling_coil/hcc_test.txt`)の圧縮機の
モーター効率・軸動力係数と、ポンプ(`L2_equipment/pump_pipe/pump_pipe_test.txt`)の `PUMP C` の係数を編集し、
既定の Format がエラー、`EquipmentCatalogFiles` で書いたテキスト + 書いたカタログで ParseBuilding が同じ Building
(JSON 一致)・不動点、計算が Run(編集した Building)とバイト一致、編集前とは出力が違うことを確かめる。
Base の reflist.efl・pumpfanlst.efl を書き直して読むと同じ内容に戻る。C 版(`open_eeslism/build/eeslism`)でも、
同じ2ケースの書いたテキスト + 書いた reflist.efl・pumpfanlst.efl を実行し、Go 版 CLI の .es と全19ファイルがバイト一致、
元のカタログで実行した C 版とは4・5ファイルが違う(編集が C 版でも効く)ことを手で確かめた。

### 一から組んだ系統(`TestBuildingSystem_FromScratchMatchesC`)

ボイラ + 循環ポンプ + 床放射パネルの2室(居間・床下)を Go で組み、Validate → Format(`testdata/building_system_example/radiant_floor.txt`)
→ Run。Format したテキストを C 版で計算した .es を `testdata/building_system_example/c_output` に置いた。

- Run と Format → EntryContext は全 .es がバイト一致。Format → ParseBuilding → Format は不動点。
- Run と C 版: 12ファイル中10ファイルがバイト一致。`_dc.es`・`_mc.es`(日・月の機器集計)は値はすべて一致し、
  最大・最小の発生時刻だけが8か所違う(同じ値が続くときにどの時刻を採るか。Go 版の計算本体の差で、Building とは無関係。
  比較テストの `compareFiles` はこれをメタデータとして数えるだけ)。テストは `compareFiles` の許容差で比べる。

### 検証(段階3)

| テスト | 結果 |
|---|---|
| `TestBuilding_LiftLowerDocumentAllCases` | 全114件 lift 成功・Validate nil・lift→lower 不動点・JSON 経由も一致 |
| `TestBuilding_RoundTripOutputs`(`EESLISM_BUILDING_ALL=1`) | 全114件 バイト一致 |
| `TestBuildingSystem_DOM`・`_ValidateCodes`・`_LiftParams` | 参照のある Remove のエラー、改名の追随、Clone・JSON、各検査 |
| `TestBuilding_ValidateFuzzRegress` | 回帰163件: Building 段階で72件検出(うち機器・系統・制御38件) |
| `TestEntry_ViaBuildingMatchesDirect`(全297入力) | CLI 経路と Building を通さない経路が全件一致(lower した文書を使ったのは 140) |
| snapshot check | 115 ケース 3259 ファイル完全一致 |
| `FuzzEntryBuilding` 5分 | 15,587 実行で違反なし。途中で見つかった1件(室があるのに SYSCMP・SYSPTH の無い文書を強制 lift→lower 経路では lower が補って計算できてしまう。CLI は `sameBuildOrder` で元の文書)はテストの強制経路を元の文書のままにし、回帰入力として残した |

(2026-12 注記: 表の `TestEntry_ViaBuildingMatchesDirect` は段階③で削除した。)

### 申し送り

- **未接続のポート・分岐の出口の数**: C 版は許すので検査していない。検出するには pflowstrct の意味論(どの出口が
  どの経路に繋がるか)を Validate に持ち込む必要がある。
- **最大・最小の発生時刻**: 上記 `_dc.es`・`_mc.es` の差は Go 版の計算本体の問題として別途調べる。
- **Compressors・PumpFanCurves の Format**: 対応した(上記「圧縮機・ポンプ/ファンの特性」。テキストには書けないので
  `FormatCompressors`・`FormatPumpFanCurves` でカタログ側に書き、編集を Format が検出してエラーにする)。
- **buildModel の Building 直受け**: 段階2の申し送りのまま。(2026-12 注記: **済**。段階②・段階③)
- **式の中の名前**: 下記「値・式の欄の名前の検査」で対応した。

## Building をコードで組み立てるヘルパ(理想空調・カタログ材料)

`Example_buildingSimpleRoom` のように 1 室に暖冷房を付けるだけでも、HCLD・経路・設定値スケジュール・
LOAD・chmode・`-Nin` を手で組む必要があり、材料の値も手で書き写していた(しかも `GW` のように
カタログに無い名前だと Format したテキストが C 版で計算できない)。次のヘルパを足した。どれも Building の
既存の要素を作るだけで、専用のセクション・JSON の欄は増やしていない(Format のテキストは C 版で計算できる)。

### API

| API | ファイル | 内容 |
|:---|:---|:---|
| `(*Building).AddIdealHVAC(room RoomID, spec IdealHVAC) (IdealHVACIDs, error)` | `building_hvac.go` | 理想空調(能力上限の無い HCLD)を普通の要素に展開 |
| `IdealHVAC{Name, Heating, Cooling *float64, Hours []HourRange, Operation SwitchID, Airflow}` | | 指定。Heating・Cooling の有無で暖房だけ/冷房だけ/冷暖房 |
| `IdealHVACIDs{Unit, Path, HeatingSetpoint, CoolingSetpoint, Controls}` | | 加えた要素のハンドル |
| `(*Building).RoomPathInlets(room) int` | | 経路が室に入る数(`SupplyAirInlets` に設定する値) |
| `LoadMaterials(fsys, name) ([]Material, error)` | `building_catalog.go` | wbmlist.efl 書式のカタログを読む(Building には加えない) |
| `(*Building).AddCatalogMaterials(fsys, names...) ([]MaterialID, error)` | | wbmlist.efl の材料を名前で加える(空なら全部。既存の同名は再利用) |
| `Ptr[T](v) *T` | `building_helpers.go` | Optional 項目用(`Float64Ptr`・`IntPtr` はそのまま) |
| `Const(v) ValueRef`、`ScheduleRef(id) ValueRef` | | `ConstValue`・`ScheduleValue` の値版(`AirFlow.Schedule` 等に直接書ける) |
| `SwitchState`(`SwitchOn`/`SwitchOff`)、`OperatingMode`(`ModeHeat`/`ModeCool`)、`.Var() VarRef` | | 制御の右辺 ON/OFF/HEAT/COOL の型付きの値 |
| `LoadHeatingOnly`/`LoadCoolingOnly` | | `LoadMode.Mode` の "H"/"C" |
| `PathSetting(path, s)`、`ModeSetting(e, m)`、`LoadSetting(unit, target, value)` | | `<経路>=ON`、`<機器>_chmode=HEAT`、`LOAD -e <機器> <target>=<value>` の Setting |

```go
cat := os.DirFS("Base")
m, _ := b.AddCatalogMaterials(cat, "GPB", "GWL", "RC")   // "ali" は不要(下記)
living := b.Rooms.Add(eeslism.Room{Name: "Living", Volume: eeslism.Ptr(72.0), /* 部位 */
	Ventilation: &eeslism.Ventilation{Infiltration: &eeslism.AirFlow{Rate: 0.01, Schedule: eeslism.Const(1)}}})
ids, err := b.AddIdealHVAC(living, eeslism.IdealHVAC{
	Heating: eeslism.Ptr(20.0), Cooling: eeslism.Ptr(26.0), Hours: []eeslism.HourRange{{From: 7, To: 22}}})
```

完全な例は `ExampleBuilding_AddIdealHVAC`(`example_hvac_test.go`)。

### AddIdealHVAC の展開

名前は `Name`(既定 `<室名>AC`)から作る。冷暖房(20〜26℃、7〜22 時)の Format:

```
SCHTB
	%s -v LivingACTheat 700-(20)-2200 ;
	%s -v LivingACTcool 700-(26)-2200 ;
SYSCMP
	LivingAC -type HCLD ;
	Living -Nin 1 ;
SYSPTH
	LivingACPath -sys A -f A
	> (0.12) Living LivingAC >
	;
CONTL
	LivingACPath=ON ;
	LOAD -e LivingAC Living_Tr=LivingACTheat ;
	LivingAC_chmode=HEAT ;
	if (Living_Tr > 23) LOAD -e LivingAC Living_Tr=LivingACTcool ;
	if (Living_Tr > 23) LivingAC_chmode=COOL ;
```

- **暖房だけ**: `LOAD -e 機器 室_Tr=暖房設定` と `機器_chmode=HEAT`。冷却が要る時刻は chswreset が機器を止めて
  自然室温(サンプルの `RMACLD_chmode=ACMode`、比較テストの `RoomAC_chmode=HEAT` と同じ表し方)。
  `LOAD:H` でも暖房だけにできるが、こちらは室の負荷計算を外すだけで機器は止まらない。既存の入力に合わせて chmode にした。
- **冷房だけ**: 同じく `=COOL`。
- **冷暖房(不感帯)**: C 版の書式で表せる方法を選んだ。室温の目標(LOAD)は 1 つの室に負荷計算の相手を 1 つしか
  結べない(`roomldptr`・`Eldobj`。2 台の HCLD にそれぞれ LOAD を書くと後のものだけが効く)ので、1 台の目標値と
  モードを条件付きの制御で切り替える。条件は前時刻の室温が暖房・冷房設定の中点を超えるか。中点は定数なので
  室温が設定値ちょうどで止まっていても判定が揺れない。設定の間では、どちらのモードでも機器が止まり自然室温になる。
  モードが前時刻の室温で決まるので、急な変化では 1 時刻だけ遅れることがある(ドキュメントに記載)。
  CTLST は 1 行に 1 つなので、条件付きの 2 つの設定は別の行にする(1 行に並べると後の 1 つだけが効く)。
- **運転時刻**: `Hours` は設定値スケジュールの時間帯(値の無い時刻は負荷計算をしない)。`Operation`(切替スケジュール)
  を指定すると経路の運転をそれにする(`<経路>=<スケジュール>`。季節・曜日で変えるとき)。
- **風量**: 既定は室容積の 5 回/h(`Volume/600` kg/s、容積が無ければ 0.1)。能力の上限が無いので負荷には効かない。
- **給気口**: `SupplyAirInlets` が書いてあれば 1 増やし、nil なら `RoomPathInlets`(加えた経路を含む)にする。
- 湿度は制御しない(HCLD は乾きコイル。`LOAD -e 機器 室_RH=…` を自分で足せば制御できる)。
- 不正な指定(室が無い、設定温度が無い、暖房 >= 冷房、時間帯、名前の重なり・`_` 等を含む名前)はエラーで b を変えない。

C 版との一致(`TestAddIdealHVAC_MatchesC`): 暖房だけ(1 月)・冷房だけ(7 月)・冷暖房(1 月)の Format を
`testdata/building_hvac/<case>/<case>.txt` に保存し、C 版の出力(`c_output`)と Run の出力を比べる。`-tags cmath` で
バイト一致(既定のビルドは表示桁の幅で比べ、日・月の集計は比べない)。HCLD の熱量の列を含む `_sc`・`_mc`・`_dc` は
mchcload.go の Hcldene の `default:` 分岐(RMAC でない HCLD の熱量を 0 にしている)を直すまで Go 版が 0 になるので
比べていない。その修正を手元で当てて確かめた結果は、3 ケースと運転スケジュール付きの冷暖房(`Operation`・終日の
設定値)で、全 12 ファイルが `-tags cmath` でバイト一致した。修正が入ったら `hcldQFiles` を空にすること。
(2026-12 注記: **済**。Hcldene を直し(1bb66a1)、`hcldQFiles` を撤去して HCLD の熱量の列も比べるようにした(7cc8d93))

### 材料のカタログと "ali"

- `AddCatalogMaterials` の値は lift と同じ換算(容積比熱 kJ → J の `croToSI`)なので、lower がカタログと同じ値を
  書き戻し、Format したテキスト(wbmlist= を書かない)を C 版がカタログで計算しても同じ値になる
  (`TestAddCatalogMaterials` はテキストを lift した材料と比べる)。
- **"ali" の既定**: Validate の「壁体があるなら "ali" が必要」を外した。Building に "ali" が無ければ、Run は lowerForBuild で
  `WallCatalog` を nil にして、applyInputDocument にカタログの wbmlist.efl を読ませる(buildWall は Building の材料を先に、
  カタログを後に引くので、Building にある名前は Building の値。"ali" だけがカタログから来る。他の名前は Validate が
  参照切れにするのでカタログから来ることは無い)。Format のテキストを C 版が計算するときと同じ値になる。
  - テキスト経路: lift した Building に "ali" が無い(wbmlist= のカタログに無い)ときは viaBuilding が Building を通さない
    (C 版と同じく buildWall の「Material not found」で止める)。
  - `FormatMaterials` は "ali" が無ければ標準カタログと同じ `ali 9.3 0` を書き足す。
  - (2026-12 注記: `lowerForBuild`・`applyInputDocument`・`viaBuilding` は段階③で廃止。いまの経路は `liftInputDocument` → `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)`。
    材料の無いときのカタログは `applyBuilding` が読む)

### SupplyAirInlets を自動で数えない理由

`Room.SupplyAirInlets` が nil のとき経路から自動で数えることを試したが、採らなかった。C 版は給気口の足りない室を経路に
置いても止まらず(pelmci が入口を割り当てないだけ)、その空気は室に入らない。比較テストの入力にもこの形がある
(`L3_system/pcm_wall`: `> (0.01) PCMroom _OA >` で `-Nin` 無し)。自動で数えると、lift した Building を Run した結果が
変わる(`TestBuilding_RoundTripOutputs` の pcm_wall が `PCMroom 5 4 4 0 0 0` → `5 9 4 0 5 0` 等)。代わりに
`RoomPathInlets` で数を求められるようにし、`AddIdealHVAC` は自分の経路の分を設定する。

## 値・式の欄の名前の検査(完了)

段階1〜3の Validate は、値・式の欄に名前のまま残る文字列(`ValueRef.Expr`・`VarRef.Expr`・カーテンの条件式)を
検査していなかった(段階2の申し送り「Validate で拾えない入力エラー」)。build と同じ探索順で解決できるかを
Validate が確かめるようにし、名前のまま残っていて改名に追随しなかった欄は参照(`VarRef`)に変えた。
コードは `building_validate_expr.go`(検査)・`building_validate_expr_test.go`(テスト)。

### 対象の欄と C 版の解決

C 版の欄ごとの探索順と、見つからないときの動作(C 版バイナリ `open_eeslism/build/eeslism` で実測)。
「名前の解決エラー」は `xxx <kynameptr> xxx <名前>` `xxx <*envptr> xxx <名前>` `xxxx  <名前>` の出力。

| 欄(Building) | C 版の解決(Go 版の関数) | 見つからないとき C 版 / Go 版 | Validate |
|---|---|---|---|
| 室の `flrsr=` `alc=` `fsolm=` `MCAP=` `CM=` `OTc=`(`Room.FloorSolarRatio` 等) | `idsch` → `envptr(Compnt・Wd・Exsf なし)` = 数値・VCFILE の変数(`roomValPtr`) | 名前の解決エラー。C は NULL のまま続行(`flrsr` は床の日射吸収比率の計算で SIGSEGV、他は未指定扱いで終了コード 0)/ Go は入力エラー(終了コード 1) | `<path>.expr` dangling-ref |
| 部位の `alc=` `alr=` `fsol=`(`Surface.Alc` 等) | 同上 | C は `fsol` で SIGSEGV、`alc`・`alr` は終了コード 0 / Go は入力エラー | 同上 |
| VENT・RESI(`H=` `comfrt=`)・APPL(`L=` `As=` `Al=` `AE=` `AG=`)の設定値名(`AirFlow.Schedule` 等) | 同上(`roomValPtr`) | C は NULL を未指定扱いで終了コード 0(回帰 001 の RESI は SIGSEGV)/ Go は入力エラー | 同上 |
| EXSRF の `alo=`(`Exterior.Alo.Ref`・`ExteriorSurface.Alo.Ref`) | `idsch` → `envptr(なし)`(`buildExsrf`) | 外表面の `alo=`: C は部位が使うと SIGSEGV / Go は入力エラー。先頭行の既定値: C は終了コード 0 か 3 / Go は panic | 同上 |
| BOI の `Qo=`(`Boiler.Rating`) | `idsch` → `envptr(なし)`(`Boicaint`) | C は SIGSEGV(ボイラが運転しなければ終了コード 0)/ Go は入力エラー | 同上 |
| SYSPTH の流量 `(<名前>)`・流量比率 `[<名前>]`(`FlowSpec.Ref`) | `idsch` → `envptr(Compnt・Wd あり)` = 数値・気象変数・VCFILE・要素の変数(`resolvePathFlow`) | 名前の解決エラーを出して続行(経路による。終了コード 0 / 9)。C・Go 同じ | `.element` dangling-ref(参照に変更) |
| CONTL の温調弁 `TVALV -init` `-Tout`(`ValveSetting.Init/Tout`) | 同上(`Valvinit`) | `-init`: エラーを出して続行(0)。`-Tout`: C は SIGSEGV / Go は panic | 同上 |
| 部位のカーテン `if (<条件式>) <窓>`(`Curtain.Condition`) | `ctlvptr`(スケジュール → 切替 → 気象 → 外表面 → 経路・ラベル → VCFILE → 要素)・`ctlrgtptr` | 左辺: エラーを出して続行(条件は成り立たない)。右辺: C は SIGSEGV / Go は入力エラー | `.left/.right.element` dangling-ref、演算子は range(参照に変更) |
| `-env`・流入境界条件 `t=` `x=`・CONTL の条件・設定(`VarRef`) | `envptr` / `ctlvptr` / `loadptr`(段階3で参照に済み) | — | `Expr` の検査を追加(下記) |

- **数値と名前の両方を書ける欄**(`ValueRef` の欄と `FlowSpec.Ref`・`ValveSetting`): build は名前が設定値スケジュールに
  無ければ数値として読む(`isStrDigit`。Go の `strconv.ParseFloat` で読めるもの)。Validate も同じく、数値として読めず、
  表(スケジュール・VCFILE・欄によっては気象変数と要素)にも無いときだけエラーにする。C 版の `isstrdigit` は `+4.6e0` を
  数値と見なさず名前として引く(解決エラーを出して未指定扱い)が、Go 版の build は数値として計算するので Go 版に合わせた。
- **VCFILE の変数**: `<VCFILE 名>_<変数>_<識別子>` の先頭のキーが Raw の VCFILE の名前なら通す(中身はデータファイルに
  あるので変数名までは見ない。比較テストの `vcfile_qo_test.txt` の `Qo=vf_QoSrc_Qo` 等)。
- **気象変数**(`Ta` 等): 室・外表面・BOI の欄は気象データの無い文脈で引かれ(`kynameptr` の `Wd == nil`)解決できないので
  エラー。経路の流量・温調弁・カーテン・CONTL では通す。
- **`VarRef.Expr`**: lift がハンドルに解決しなかった値(数値・ON/OFF・気象変数・VCFILE の変数)を入れる欄。プログラムで
  組んだ Building で要素名などを Expr に書くと改名に追随しないので、名前に戻して読み直したときに Expr のまま
  (`resolveVar` が同じ VarRef を返す)であることを確かめる。未定義の名前なら `.expr` dangling-ref、要素・スケジュール等に
  解決されるなら `.expr` ambiguous-ref(ハンドルで書く)。CONTL の右辺の値(`isRgtLiteral`)は通す。
- **対象外**: 要素の変数名(`Boiler_Twout` の `Twout`。機種ごとの表で、build が経路を読む時点では引けず警告で続行する)、
  日影の受照面名 `rmp=`(C 版は見つからなくても黙って計算する)、PCM のテーブル名(Building の `PCMTables` か
  入力ファイルと同じディレクトリのファイル)。

C 版が名前の解決エラーを出しながら終了コード 0 で続行する欄(室の `alc=`、RESI・APPL 等)も、CONTL の未定義の名前
(段階3)と同じく入力エラーとして報告する(値を黙って未指定扱いにされた計算は意図した計算ではない。Go 版の build は
そこで止まる)。比較テストの全入力とシードは計算できる入力で、いずれも報告しない(下記の検証)。

### 改名への追随

- **`ValueRef`**(室・外表面・BOI の欄): 名前で書けるのは設定値スケジュール(`Schedule` はハンドルなので追随する)と
  数値・VCFILE の変数(Raw なので改名の対象が無い)だけなので、型はそのまま。
- **`FlowSpec.Ref`・`ValveSetting.Init/Tout`**: 要素の変数(`Boiler_Twout`)も書けるのに `ValueRef` の `Expr` に名前のまま
  入っていて、要素を改名しても追随しなかった。**型を `*VarRef` に変えた**(lift は新しい文脈 `varCtxSchEnv` =
  スケジュール → envptr で解決、lower は `varName`)。lower で書き直す方式は、Expr の文字列が「どの要素の名前だったか」を
  持たないので取れない。CONTL の `VarRef` と同じ考え方で、`Remove` の被参照の判定にも入る。JSON は `schedule`・`expr` の
  キーがそのまま `VarRef` にあるので、従来の JSON も読める。
- **`Curtain.Condition`**: 条件式を文字列で持っていて、室・要素・外表面を改名しても追随しなかった。**型を `Condition`
  (CONTL の条件式と同じ `VarRef` の組)に変えた**。名前は要素も引く(`ctlvptr`)ので、lift は機器・系統を読んだ後に解決する。
  lower は `contlCondString` で書く(空白は1つに正規化される。build は `strings.Fields` で分けるので計算もメッセージも変わらない)。
  JSON の `condition` は文字列からオブジェクトになった。

`TestBuilding_ExprRenameFollows` で、スケジュール・ボイラ・室・外表面を改名すると Format の `(FlowRate)`・`-init ValveInit`・
`-Tout MainBoiler_Twout`・`if (Living_Tr > 27)`・`if (South_Iw > 100)` が追随し、読み直しても問題が無く Format が不動点、
流量が参照するスケジュールは `Remove` できないことを確かめた。

### 検証

| テスト | 結果 |
|---|---|
| `TestBuilding_ValidateExprNames` | 欄ごとの未定義の名前(dangling-ref)、数値・スケジュール・気象変数・要素・経路の名前を通すこと、プログラムで組んだ Expr の ambiguous-ref/dangling-ref、Pos > 0(44ケース) |
| `TestBuilding_ValidateExprNoFalsePositive` | 比較テストの全114入力とファジングのシード20件で Validate が nil |
| `TestBuilding_LiftLowerDocumentAllCases` | 全114件 lift 成功・Validate nil・lift→lower 不動点・JSON 経由も一致 |
| `TestBuilding_ValidateFuzzRegress` | 回帰163件: Building 段階で76件検出(+4件: 001 の RESI、020 の外表面 alo、029 の部位 fsol、contrlif_unresolved_variable のカーテン)。残り16件は実行時のエラー |
| `TestBuildingPos_FuzzRegress` | 追加の4件も Pos が問題の行(RESI の行・外表面の行・部位の行・カーテンを書いた部位の行) |
| `TestEntry_ViaBuildingMatchesDirect`(全297入力) | 全件一致。lower した文書を使ったのは 139(段階3の 140 から、新しく検出する回帰の1件が元の文書の経路に移った) |
| snapshot check | 115 ケース 3259 ファイル完全一致 |
| `FuzzEntryBuilding` 5分 | 8,063 実行で違反なし |

(2026-12 注記: 表の `TestEntry_ViaBuildingMatchesDirect` は段階③で削除した。)

### 申し送り

- **要素の変数名**: `VarRef.Var`(`Twout`・`Tr`・`control` 等)が機種に合うかは検査していない(`compntvptr`・`roomvptr` 等の
  機種ごとの表を Validate に持ち込む必要がある)。経路の流量に書いた要素の変数は、build が経路を読む時点では要素の出口が
  まだ無いので C・Go とも解決エラーで続行する。
- **Go 版の panic(既存)**: EXSRF の先頭行の `alo=` に未定義の名前(C は終了コード 3)と、`TVALV -Tout` に未定義の名前
  (C は SIGSEGV)で Go 版の CLI が panic する。どちらも Validate が検出して元の文書で build するので Building 経路の挙動は
  変わらないが、テキスト経路の panic は別途直す。
- **C 版と Go 版の差(既存)**: 室・RESI・APPL・VENT 等の未定義の名前で、C 版は未指定扱いで計算を続け、Go 版は入力エラーで
  止まる(`roomValPtr`)。Validate はどちらでも入力エラーとして報告する。

## Building の日影計算の幾何(段階4)

DIVID・COORDNT(BDP/SBLK/RMP/WD)・OBS・TREE・POLYGON・SHDSCHTB を Building の型で表し、`Raw` から外した。
`Raw` に残るのは VCFILE だけ。コードは `building_geometry.go`(型・ハンドル)・`building_geometry_lift.go`・
`building_geometry_lower.go`・`building_geometry_validate.go`・`building_geometry_format.go`・`building_geometry_pos.go`。

### 型

| フィールド | 型 | テキスト |
|---|---|---|
| `ShadowOptions` | `*ShadowOptions{CellSize *float64 [m], MonteCarloRays *int}` | DIVID(`DE` は mm → m) |
| `Facades` | `Collection[Facade, FacadeID]` | COORDNT の BDP 1つ(`Sunblocks []*Sunblock`=SBLK、`Faces []*ReceivingFace`=RMP、`ReceivingFace.Windows []*FaceWindow`=WD) |
| `Obstacles` | `Collection[Obstacle, ObstacleID]` | OBS の1行 |
| `Trees` | `Collection[Tree, TreeID]` | TREE の1行 |
| `Polygons` | `Collection[Polygon, PolygonID]` | POLYGON の1行(種類 RMP は受照面、OBS は被受照面) |
| `ShadingSchedules` | `Collection[ShadingSchedule, ShadingScheduleID]` | SHDSCHTB の1行 |

- **ハンドル**: SBLK・RMP・WD は入れ子なので `Collection` ではないが、ID は Building 全体で一意("sblk1"・"rmp1"・"wd1"…。
  lift が振る。プログラムで組むときは `FacadeFace(facade, i)`・`FacadeWindow(facade, face, i)`・`FacadeSunblock(facade, i)`
  が未設定なら振って返す)。
- **名前の参照 → ハンドル**:
  - 室の部位の `rmp=` → `Surface.ShadingFace FaceID`(RMP・WD・種類 RMP の多角形 `FaceID(PolygonID)`)。
    **段階1〜3の `Surface.RmpName string` を置き換えた(JSON のキーも `rmpName` → `shadingFace`)**。
  - BDP の `-exs` → `Facade.Exterior ExteriorID`。
  - SHDSCHTB の被受照面名 → `ShadingSchedule{Target CasterID, Part string}`。`CasterID` は日よけ・障害物・樹木・
    種類 OBS の多角形。C 版は1つの要素から複数の被受照面を作り名前を変えるので(BARUKONI は name と "2"〜"5"+name、
    cube は "2"〜"4"+name、樹木は幹 name+"-m1"〜"-m4" と葉 name)、どの面かを `Part`("" / "2"… / "m1"…)で持つ。
  - 解決は C 版の対応と同じ先勝ち(受照面は MP の並び: BDP ごとに RMP → その WD、最後に RMP 多角形。被受照面は LP の並び:
    SBLK → OBS → TREE → OBS 多角形)。改名すると lower が新しい名前を書く。
  - 見つからない名前は `"?名前"` のまま持つ。C 版は `rmp=`・SHDSCHTB の名前が無くても何にも結び付けずに計算し、`-exs` は
    メッセージを出して方位角 0 のまま計算するので、Validate も `"?"` をエラーにしない(lower が同じ名前を書き、計算は同じ)。
- **単位**: SI(長さ m、角度 deg)。DIVID の `DE`(mm)だけ lift が m に換算し、lower が `unitInverse` で戻す。
  RMP・POLYGON の壁名(`WallName`)は C 版でも計算に使われない名前なので文字列のまま。
- **使われない幾何**: 日影計算は BDP が1つ以上あるときだけ行われる(`newShadowCalc`)。Facades が無ければ他の幾何は
  計算に効かないが、Building は保持して書き戻す。

### 使い方

```go
facade := b.Facades.Add(eeslism.Facade{Name: "SouthFacade", Origin: &eeslism.Point3D{X: 0, Y: 10, Z: 0}, Exterior: south,
	Faces: []*eeslism.ReceivingFace{{Name: "SouthWallFace", WallName: "Living", Size: &eeslism.SizeWH{W: 6, H: 3},
		Windows: []*eeslism.FaceWindow{{RmpWindowDef: eeslism.RmpWindowDef{Name: "SouthWinFace",
			Origin: &eeslism.Point2D{X: 1.5, Y: 0.8}, Size: &eeslism.SizeWH{W: 3, H: 1.5}}}}}}})
wallFace := b.FacadeFace(facade, 0)      // RMP のハンドル
winFace := b.FacadeWindow(facade, 0, 0)  // WD のハンドル
b.Obstacles.Add(eeslism.Obstacle{ObsDef: eeslism.ObsDef{Shape: eeslism.ObsShapeRect, Name: "NeighborHouse", ...}})
// 部位: {Kind: SurfaceExternalWall, Exterior: south, ..., ShadingFace: wallFace}
err := b.Facades.Remove(facade) // 部位が受照面を参照しているのでエラー(参照元のパス)
```

完全な例は `building_geometry_example_test.go`(`shadedBuilding`)。

### 削除と参照

`forEachRef` に幾何の参照(`forEachGeometryRef`: 外形面の外表面、部位の受照面、遮蔽率スケジュールの対象)を足した。
外形面の `Remove` はその中の受照面・日よけへの参照も数える(`geometryChildren`)。種類 RMP の多角形は `FaceID`、
OBS の多角形は `CasterID` として数える。

### lift・lower・Format

- 正規の並びは `TITLE GDAT EXSRF PCM WALL WINDOW SUNBRK COORDNT DIVID OBS TREE POLYGON SHDSCHTB ROOM …`(幾何は ROOM の前)。
  build は幾何を ROOM の後で使うので、セクションの位置は計算に効かない。lift は EXSRF を先に読んでいないと `-exs` を解決できないので、
  「COORDNT は EXSRF の後」を `liftDeps` に加えた(EXSRF より前の COORDNT は `*LiftError`、CLI は元の文書)。
  同じ幾何のセクションを2回書くと `*LiftError`(段階1と同じ扱い)。
- lower は外形面ごとに COORDNT を1つ書く(C 版の BDP ブロックの並び)。DIVID は `ShadowOptions` があるときだけ。
- Format は SBLK を種類ごとのキー(`-DW`/`-DHWh`/`-DH`/`-DHW`、`-a` は HISASI・SODEKABE、`-ref` は BARUKONI)、OBS を
  形状ごとのキー(cube は `-WDH -Wa -ref0..3`、他は `-WH -WaWb -ref`)で書く。窓のある RMP の後に `;` の行を書く
  (C 版 rmpdata は WD の後に `;` か `*` を要る)。数値は指数を使わない。

### Validate の追加(`v.geometry()`)

- **必須**: 外形面・受照面・窓・日よけ・障害物・樹木・多角形の名前、RMP・多角形の壁名、遮蔽率スケジュールの対象。
- **範囲**: `CellSize` > 0、大きさ ≥ 0、反射率 [0, 1]、地面との距離 ≥ 0、遮蔽率 [0, 1]、日付、期間は12個まで、
  多角形の頂点は `maxPolygonVertices` まで(3未満は外形面があるときだけ。下記)。
- **種類**: 日よけの種類(HISASI/BARUKONI/SODEKABE/MADOHIYOKE)、障害物の形状、樹木は treeA、多角形は RMP/OBS(invalid)。
  種類・形状で書けない値(HISASI の高さ、cube の単一反射率等)は unsupported(Format が書けない)。
- **参照**: 入れ子 ID の重複(duplicate)、受照面・対象の dangling-ref、遮蔽率スケジュールの対象が RMP 多角形なら kind-mismatch、
  `Part` がその要素の面に無ければ kind-mismatch、名前で書くと別の要素・面に解決されてしまう参照は ambiguous-ref
  (先勝ちの対応で別の受照面・被受照面を指す)。
- **日影計算の前提**(外形面があるとき): 受照面を最初に参照する部位が外表面を持つこと、どの部位も参照しない受照面が
  あるなら外表面(EXSRF)が1つ以上あること。C 版はこれらで落ちる(Go 版は入力エラー)。

C 版が受け付けて計算する入力(見つからない名前、外形面が無いときの頂点の少ない多角形)はエラーにしない。
比較テストの114件・シード20件は Validate nil のまま。ファジング回帰163件の検出数は幾何を足す前から変わらない
(回帰入力に幾何の壊れたものが無いため)。

### Pos

parse の `markLines`(COORDNT は BDP・SBLK・RMP・WD の行、OBS・TREE・POLYGON・SHDSCHTB は各行、DIVID はセクション
最初の語の行)、lift の `addAt`・`setPos`、`posElements` の `geometryPosElements` で、幾何の要素のエラーも行番号付きになる。

### CLI の Building 経由(段階4後)

`viaBuilding` の条件は同じ。幾何を含む比較テスト17件も lower した文書を使う。全297入力の per-input の状態
(lower した文書を使ったか・どこで外れたか)は幾何を足す前と完全に同じ(段階3では 140、式の名前の検査を取り込んだ後は 139)。全297入力で CLI の出力は Building を
通さない経路と一致(`TestEntry_ViaBuildingMatchesDirect`)。
(2026-12 注記: `viaBuilding`・`TestEntry_ViaBuildingMatchesDirect` は段階③で廃止。いまの経路は `liftInputDocument` → `eeinputBuilding` → `applyBuilding` → `buildModel(b, env, ...)`。)

### 一から組んだ日影(`TestBuildingGeometry_FromScratchMatchesC`)

1室(6 m × 5 m × 3 m)の南面に外形面(BDP)・外壁の受照面(RMP)・窓の受照面(WD)を置き、南 6 m に高さ 6 m の
隣家の壁(OBS rect)を立てた Building を Go で組み、Validate → Format(`testdata/building_geometry_example/shaded.txt`)→ Run。
Format したテキストを C 版で計算した .es を `testdata/building_geometry_example/c_output` に置いた。

- Run・Format → EntryContext・C 版の **全12 .es がバイト一致**(通常ビルド・`-tags cmath` とも)。CLI では日影の
  中間出力 `.gchi` 7ファイルも C 版とバイト一致。冬の日中は受照面の最大 100% が隣家の影になる(`_shadow.gchi`)。
- 障害物を外すと室の結果が変わる。Format → ParseBuilding → Format は不動点。

### 検証(段階4)

| テスト | 結果 |
|---|---|
| `TestBuilding_LiftLowerDocumentAllCases` | 全114件 lift 成功・Validate nil・lift→lower 不動点・JSON 経由も一致(幾何を含む17件の幾何のセクションも元と一致) |
| `TestBuildingFormat_FixedPoint` | 全114件 Format → ParseBuilding → Format が不動点 |
| `TestBuildingGeometry_LiftCases` | 幾何の17件: Raw が空、受照面・遮蔽率スケジュールの対象がすべて解決、要素の Pos が BDP/SBLK/RMP/WD 等の行 |
| `TestBuildingGeometry_Parts`・`_DOM`・`_ValidateCodes`・`_Pos`・`_Format`・`_WithExprRefs` | 部分の面の解決と改名の追随、参照のある Remove のエラー(幾何と制御の式の参照を両方数える)、Clone・JSON、各検査、エラーの行番号、種類ごとのキー、式に幾何の名前を書くと dangling-ref |
| `TestBuildingGeometry_FromScratchMatchesC` | 全12 .es が C 版とバイト一致(通常ビルド・`-tags cmath`) |
| `TestEntry_ViaBuildingMatchesDirect`(全297入力) | 全件一致、lower した文書を使ったのは 139(幾何を足す前の式の名前の検査の版と同じ) |
| `TestCompar`・`EESLISM_BUILDING_ALL=1` の `TestBuilding`/`TestRun` | PASS(2026-12 注記: 当時の `TestCompar*` は保存済み `go_output` との許容誤差比較で、2026-12 に廃止した。いまは `TestComparisonBytes`) |
| snapshot check | 115 ケース 3259 ファイル完全一致 |
| `FuzzEntryBuilding` 5分 | 9,353 実行で違反なし(panic・hang・crasher なし) |

(2026-12 注記: 表の `TestEntry_ViaBuildingMatchesDirect` は段階③で削除した。)

### 申し送り

- **頂点の少ない多角形**: 外形面があるときに頂点が3未満の OBS 多角形を書くと Go 版が `LP_COORDNT` で範囲外参照の panic
  (C 版は未定義動作)。Validate で止めるので Building 経由では起きないが、CLI の直接経路では残っている。
- **EffectiveDefaults**: 幾何の既定値(反射率・`DE`・`MONT` 等)は埋めない。必要なら段階1の既定値と同様に足す。
- **`"?名前"` の許容**: 見つからない受照面・被受照面名は C 版に合わせてエラーにしない。利用者に知らせるなら Validate の
  警告(エラーでない)の仕組みが要る。
- **`Surface.RmpName` → `ShadingFace`**: JSON のキーが変わった(段階1〜3の JSON は `rmpName` を読み落とす)。
- **VCFILE**: `Raw` に残る唯一のセクション。

## buildModel の Building 直受け(段階②)

(段階③で、以下の「構築元の Building は2通り」・viaBuilding・`buildingFor`・`lowerForBuild` は無くなった。テキスト経路も
Building 全体から構築する。下記「経路の一本化(段階③)」。)

段階①(上記「Building の計算・読み込み・書き出し(段階2)」)では Run も CLI も Building → lower → InputDocument →
buildModel で、build が読むのは InputDocument の DTO だった。段階②では **構築処理 buildXxx が Building の型を読む** ように
セクションごとに書き換える。

### 方式: 構築は1つ、構築元の Building は2通り

```
Run・CLI(viaBuilding が通したとき): Building 全体 ──────────────────────────┐
CLI(それ以外の入力):                InputSection ─lift(そのセクションだけ)→ Building ┴─buildXxx(b)→ Model
```

- **構築処理はセクションごとに1つ**(`buildExsrf(b *Building, ...)` 等)。DTO を読む構築処理は残さない(恒久的な二重化をしない)。
  DTO から構築したいとき(`Exsfdata` 等の C 版名の関数・単体テスト)は、DTO をそのセクションだけ lift した Building を渡す
  (`liftedExsrf(in)`)。
- **テキスト経路はすべて Building を通る**。文書全体を lift・Validate できる入力(viaBuilding の条件を満たす入力)は Building 全体から、
  できない入力(壊れた入力: 表すセクションの重複・依存順の違反・未定義の室への VENT 等の `*LiftError`、Validate のエラー、
  lower の正規化で build の評価順が変わるもの)は、**そのセクションだけを lift した Building から** 構築する(`buildingFor`)。
  セクションの lift はセクション内の書き方(ラベル・タイプの引き継ぎ、単位)を解くだけで失敗しない。他のセクションへの参照は
  未解決の `"?名前"` になる。構築は C 版と同じく入力に現れた順に、セクションの数だけ行う(重複したセクションもそのまま)。
- **構築は参照を名前に戻してから内部モデルを C 版の規則で名前で引く**(`b.refs()`。lower と同じ名前の戻し方)。ID で直接引かないので、
  セクションだけの Building(参照が `"?名前"`)と Building 全体(参照が ID)で同じ内部モデル・同じ入力エラー(文言・数値・終了コード)
  になる。Validate を通った Building は名前が重複しないので、名前で引いても ID と同じ要素になる。
- **Run は移行したセクションを lower しない**(`lowerForBuild`: 構築の位置を示す中身の無いセクションだけを置き、文書の `building` に
  Building を持たせる)。未移行のセクションは従来どおり lower した DTO から構築する。

C 版との一致: テキスト経路の出力は変わらない(正常な入力は Building 全体を経由しても同じ Model になることを段階①で
`TestBuilding_RoundTripOutputs`・snapshot で確かめ済み。壊れた入力は C 版と同じ順に同じ DTO の内容から構築する)。
各コミットで `go test ./eeslism/...`・`EESLISM_BUILDING_ALL=1` の `TestBuilding|TestEntry_ViaBuilding|TestRun`・
snapshot check(115 ケース / 3259 ファイル)を通す。

### 移行の順序

| 順 | セクション | Building の構築元 | 備考 |
|---|---|---|---|
| 1 | EXSRF | `Exterior`・`ExteriorSurfaces` | パターン確立。相対方位の参照は名前に戻して前の外表面から探す |
| 2 | PCM・WINDOW | `PCMs`(`PCMDef`)・`PCMTables`・`Windows`(`WindowDef`) | Building が DTO の型を埋め込んでいるので読み替えだけ |
| 3 | SUNBRK | `Sunbreaks` | タイプの引き継ぎは lift が解いている |
| 4 | WALL | `Walls`・`Materials` | 層は室内側から・厚さは m・容積比熱は J。材料の無い Building はカタログ(wbmlist)を apply が読む |
| 5 | VENT・RESI・APPL | `Rooms` の `Ventilation`・`Occupants`・`Appliances`、`InterRoomVents` | セクションだけの lift では行ごとに仮の室を作る(未定義の室の入力エラーは構築が出す) |
| 6 | ROOM | `Rooms`(部位・窓・カーテン) | 最大(約900行)。ラベルの引き継ぎ・`*sfe` は lift が解いている |
| 7 | SCHTB・SCHNM | `Seasons` 〜 `SwitchSchedules` | SCHNM は設定値と切替が1つの並びなので、評価順の扱いを決めてから |
| 8 | EQPCAT・SYSCMP・SYSPTH・CONTL | 段階3の型 | 機器・系統・制御。当初は要素ごとに名前の形に戻して構築(下記)。段階③で型から直接構築(下記「SYSCMP・SYSPTH・CONTL の型からの直接構築」) |
| 9 | 日影の幾何(DIVID・COORDNT・OBS・TREE・POLYGON・SHDSCHTB)・VCFILE | 段階4の型・Raw | VCFILE は Raw のまま |

TITLE・GDAT・WEEK は applyInputDocument が適用する(Building の `Title`・`Run`(`RunOptions`)・`WeekStart` は InputDocument と
同じ型)。すべて移行したら buildModel は Building と構築順だけを受け取り、viaBuilding(lower した文書との比較)は
「文書全体を lift・Validate できたか」の判定だけになる。
(2026-12 注記: 段階③で済んだ。TITLE・GDAT・WEEK はいま `applyBuilding` が Building から適用し、viaBuilding は削除した)

### 進捗(2026-12)

(2026-12-14 注記: この小節の「残り」は段階③で済んだ。buildModel は InputDocument を受け取らず `buildModel(b, env, Ipath, Simc, M)`、
`applyInputDocument` は `applyBuilding` に、`viaBuilding`・`sameBuildOrder`・`canonCompnt` は削除した。下記「経路の一本化(段階③)」)

1〜9 を移行した(9 の VCFILE は Raw のまま。移行しない)。buildModel で DTO から構築するセクションは VCFILE だけになった
(TITLE・GDAT・WEEK は applyInputDocument)。残りは整理だけ: buildModel はまだ InputDocument を受け取る(構築順・
GDAT の適用値・VCFILE・WALL/EQPCAT の apply が読んだカタログのため)。viaBuilding は lower した文書との比較
(sameBuildOrder・canonCompnt)で「Building 全体から構築してよいか」を決めたままで、比較を「lift・Validate できたか」
だけにするのは、Building 全体とセクションだけの lift で構築が変わらないこと(テキストの DTO の扱い)をファジングで
確かめてからにする。各コミットで上記のゲート(go build・go vet・`go test ./eeslism/...`・`EESLISM_BUILDING_ALL=1`・
snapshot check 115 ケース / 3259 ファイル一致)を通した。

テキストの書き方のうち入力エラーの文言・build の数値に効くものは、lift した Building に **非公開のフィールド**(JSON に出ない)で
残し、Building のその値が変わっていないときだけ使う(変わっていれば lower と同じ戻し方)。
(段階③(B)で撤去を進めている。下記「テキストを残す非公開フィールドの撤去」。)

| フィールド | 中身 | 使う所 |
|---|---|---|
| `Layer.textMM` | WALL の層の厚さ [mm](テキストの値) | 分割数・入力エラーの文言(m → mm の逆換算が元の値に戻らないことがある) |
| `ShadowOptions.textCellMM` | DIVID の DE [mm] | 日影計算の DE |
| `Surface.exteriorByE` | 外壁等の外表面を `e=` で書いたか | 外表面が1つも無いときの `e=` の入力エラー(ラベルで引き継いだときは出ない) |
| `Curtain.text`・`textCode` | カーテンの条件式のテキスト | 条件式を変えていなければテキストのまま使う |
| `Schedule.seq`・`SwitchSchedule.seq` | SCHNM での並び | 設定値と切替をテキストの順に構築する(名前が見つからない入力エラーの順) |
| `Tank.textSpec`・`textLayout` | STANK の `-S` の語 | TankLayout で表せない語も入力エラー・計算をテキストどおりにする(EQPCAT だけの lift が失敗しない) |
| `Desiccant.textR`・`textMs`・`textRows` | DESICCANT の cm・g・g/cm3 の値 | SI からの逆換算が元の値に戻らないことがある |
| `Component.text`・`SystemPath.text`・`Control.text` | SYSCMP・SYSPTH・CONTL の要素のテキストの DTO と、lift したときの名前の形(`textDef`) | 要素が変わっていなければテキストの DTO で構築する(下記) |

その他の判断:

- **SUNBRK の lift はテキストのタイプを残す**(不正なタイプも含む)。以前は引き継いだ有効なタイプに置き換えていたので、
  セクションだけの lift で構築すると入力エラーが変わっていた。
- **ROOM だけの lift は構築済みの外表面の名前を仮に置く**(`buildingForRoom`)。`e=` の外表面が無ければラベルの外表面を使う
  という C 版の規則を lift が解くため。
- **WALL の材料**: Building に材料(`Materials`)があれば Run の文書には空のカタログを置き、apply が wbmlist を読まないようにする。
  材料の無い Building は従来どおり apply が読んだカタログ(`WallCatalog`)を構築に渡す。
- **SCHNM**: Run(lift していない Building)は設定値 → 切替の順に構築する(lower が書く順と同じ)。
- **EQPCAT**: Building に標準圧縮機特性・ポンプの特性(`Compressors`・`PumpFanCurves`)があれば Run の文書には空のカタログを
  置き、apply が reflist.efl・pumpfanlst.efl を読まないようにする。無ければ apply が読んだカタログを構築に渡す(WALL の材料と同じ)。
  テキスト経路ではカタログファイルの内容は lift が `Compressors`・`PumpFanCurves` に入れている。
- **SYSCMP・SYSPTH・CONTL は要素ごとに名前の形に戻して構築する**(段階③で廃止。下記「SYSCMP・SYSPTH・CONTL の
  型からの直接構築」): C版の構築(buildCompo・buildPath・buildContl と後段の
  `*int`・Elmalloc・ctlvptr 等)は名前とトークン(`-V` の語、制御式の名前)を読むので、構築は要素1つずつを lower と同じ
  関数(`componentDef`・`pathDef`・`controlDef`)で名前の形にしてから、従来の処理に渡す(lower と構築で変換は1つ)。
  名前の形への戻し方はテキストの書き方を残さない(数値の書き方、`<名前>_` の末尾の `_`、Building で表せない `-V` の語、
  組込み要素への指定等)ので、lift した要素にはテキストの DTO と、そのときの名前の形を非公開で残し(`textDef`)、
  名前の形が変わっていなければテキストの DTO で構築する(カーテンの条件式と同じ考え方)。Building 全体(viaBuilding)は
  sameBuildOrder で lower した文書が元と同じと確かめてあるので、どちらでも同じになる。
- **SYSCMP だけの lift**(`sysLifter.section`)は組込み要素(`_CW`・`_OA`・室)と同じ名前の行も要素にし(室の `-Nin` を
  `Room.SupplyAirInlets` にまとめない。重複の入力エラー・`_CW` への `-type FLI` の副作用を C版どおりにするため)、
  表せない書き方(`-c` と `-type` の両方、解釈できない `-V`・`-Tinit` 等)も失敗にせず表せる所まで読む。
  EQPCAT だけの lift も STANK の `-S` で失敗しない。Building 全体の lift は従来どおりこれらを `*LiftError` にする。

### 経路の一本化(段階③。2026-12-14)

**方針(利用者の判断)**: (A) CLI もライブラリも「テキスト → InputDocument → Building(lift)→ Model」の1本にする。
viaBuilding の条件付きの選択・`sameBuildOrder`/`canonCompnt` の比較・`sectionBuilding`(セクションだけの lift からの構築)・
lowerForBuild の目印のセクションをなくし、buildModel は Building だけを受け取る。(B) その後、テキストの書き方を残す
非公開フィールドをなくし、Building の型付きの値から構築する。壊れた入力のエラーメッセージの C との一致は緩める
(文言・数値の書式は変わってよい。正常な入力の結果は一切変えない・壊れた入力は同じ終了コードで拒む・
メッセージは問題の要素/セクションを示す・panic しない・C と Go が受け付けていた入力は受け付け続ける)。

#### 調査: viaBuilding を通らなかった入力

比較テスト114 + シード20 + 回帰(Core・A・B・C・Dup・Expr・Calc)173 = 307 入力で、変更前の viaBuilding の各段を当てた
(`liftInputDocument` → `Validate` → `lowerInputDocument` → `sameBuildOrder`)。

| 段 | 入力数 | 変更前の結果 | 内訳 |
|---|---|---|---|
| 通った(lower した文書で構築) | 141 | 正常 131・実行時エラー 10 | — |
| パースで停止 | 71 | 全部入力エラー | パース段は変えないので影響なし |
| lift の `*LiftError` | 30 | 全部入力エラー | STANK の `-S` の表せない語 14、SYSCMP の `-V` の表せない語・`t=` 無し・`x=` 2回 等 8、同じセクションの2回目 3、未定義の室への VENT/APPL 2、室の `-Nin` 2回 1、`-Tinit` の表せない語 1、依存先より前の ROOM 1 |
| Validate の問題 | 54 | 全部入力エラー | 参照切れ・必須項目・範囲(外皮 30・機器系統 16・値/式の名前 4 等) |
| `sameBuildOrder` が不一致 | 11 | 正常 2・入力エラー 9 | 正常の2件は標準住宅(比較テストとシード)の RESI/APPL の行の順(lower は室の順に並べる)。入力エラーの9件は RESI/APPL の整列・VENT の後勝ち等で最初のエラーが変わりうるもの |

正常な入力で Building 全体を通らなかったのは標準住宅の2件だけで、どちらも lower の行の並べ替えは結果を変えない
(snapshot で確認)。ほかに、回帰ケースには無いが C 版と変更前の Go 版が計算する書き方として次を探した
(シードを加工した 80 入力。C 版でも実行して確かめた): **同じセクションの2回目**(TITLE・GDAT・EXSRF・PCM・WALL・WINDOW・
SUNBRK・ROOM・EQPCAT・CONTL・COORDNT・TREE・POLYGON・SHDSCHTB。lift は `*LiftError`)、**依存先より前のセクション**
(PCM が WALL・ROOM の後、CONTL が SYSCMP/SYSPTH の前、COORDNT が EXSRF の前、GDAT が RESI の後。lift は `*LiftError`)、
**SYSCMP の `-c` と `-type` の両方・室の行の `-Nin` 以外の指定・FLI の `t`/`x` 以外の名前・`-Tinit` と `-V` の両方**
(lift は `*LiftError`)。いずれも C 版は計算し(終了コード 0)、変更前の Go 版も 25 入力で計算していた。

#### 方式

- **CLI(`Eeinput`)**: parse → `liftInputDocument` → `eeinputBuilding`(`applyBuilding` → `buildModel(b, env, ...)`)。
  lift が拒む入力は入力エラー(`buildingInputErrorExit`: `xxx <Building> xxx 行 N: <セクション> を Building で表せません: ...`、
  終了コード 1。構築が C 版の終了コードで止めていたもの(FLI の `t=` 無し・`=` の無い語 = `EXIT_FLIN`)はその終了コード
  (`LiftError.code`))。**CLI は Validate を呼ばない**(Validate は C 版より厳しい検査 — 負の窓の高さ等 — を含み、C 版が
  計算する入力を拒んでしまう。入力エラーは従来どおり構築が C 版の規則で見つける)。Run は従来どおり Validate を呼ぶ。
  CLI も元の入力の行番号を記録する(`eesprera`/`eespre` の行の表。`.ewk` 等の出力は変わらない)。
- **buildModel(b, env, Ipath, Simc, M)**: InputDocument を受け取らない。構築の順は `b.sectionOrder()`(既定は
  `liftSectionOrder`。Building に無いセクションは `hasSection` で飛ばす)、VCFILE は `Raw` の `After` の位置。
  `env`(`buildEnv`)は `applyBuilding` が作る GDAT の適用結果と、Run で Building に材料・圧縮機特性・ポンプ特性が
  無いときにカタログから読んだもの。題目・GDAT・WEEK は Building(`Title`・`Run`・`WeekStart`)から `applyBuilding` が適用する。
- **セクションの順と2回目のセクション**: lift はセクションの重複・順序で拒まない。テキストの順が既定と違うか、同じセクションが
  2回以上あるときだけ、構築の順を非公開の `Building.buildOrder`(`[]buildStep`。JSON に出ない、Clone は引き継ぐ)に記録する。
  Building が表すのは最後のセクションで、前のセクションは DTO のまま構築の順に残し、その位置でそのセクションだけを lift して
  構築する(`liftedSection`)。構築はどれも参照を名前に戻して C 版の規則でその時点の内部モデルを引くので、テキストどおりに
  「前のセクションを構築してから後のセクションで置き換える(WALL は Go 版の従来どおり追加)」「依存先より前のセクションは
  その時点で構築済みのものだけを引く」になる。lower(Format)は最後のセクションだけを書く。
- **SYSCMP**: 室の行に `-Nin` 以外も書いた行は(テキストと同じく)組込み要素と同じ名前の要素として残す。`-c` と `-type` の
  両方・`-Tinit` と `-V` の両方は両方を残す(構築はカタログ → `-type`、`-Tinit` を優先)。FLI の `t`・`x` 以外の名前は捨てる
  (`flindat` も読み捨てる)。
- 削除: `viaBuilding`・`sameBuildOrder`・`canonCompnt`・`lowerForBuild`・`builtFromBuilding`・`InputDocument.building`・
  `buildingFor`/`buildingForRoom`・`scheduleBuilding`・`applyInputDocument`・`eeinputDocument`・テスト専用の
  `EntryOptions.directDoc` と `TestEntry_ViaBuildingMatchesDirect`。`sectionBuilding` は `liftedSection` に改名し、C 版の
  関数名の読み込み関数(Exsfdata 等。テスト用)と2回目のセクションの前のものだけが使う。
- `FuzzEntryBuilding` の不変条件は「CLI と、lift → lower で正規化した文書を CLI と同じく計算した結果が、正常な入力では
  .es・標準出力まで一致し、入力エラーではどちらも `*ExitError`、panic しない」にした(Building を通らない経路が無くなったため)。

#### 検証

変更前(03e0c24)と変更後で、307 入力と上の 80 入力 + SYSCMP の書き方 9 入力の全部について終了コード・`.es` の
ハッシュ・`xxx` のメッセージを比べた。**新たに受け付けた入力・新たに拒んだ入力は無い**。正常に終わる入力の `.es` はすべて一致
(2回目のセクション・依存先より前のセクションの入力も)。終了コードは全入力で同じ。メッセージが変わったのは入力エラーの
回帰ケース 32 件と加工した入力 6 件(下表)。snapshot check は 116 ケース 3283 ファイル完全一致。

回帰ケース(`entry_fuzz_regress*_test.go` の `wantOut`。終了コードはすべて同じ):

| ケース | 変更前 | 変更後 |
|---|---|---|
| 001_Qischdlr | `xxxx  CBEResi` | `xxxx  MBResi` |
| 035_Roomvar | `xxx <Roomvar> xxx Room=TestRoom 給気の入口 1 が経路(SYSPTH)に接続されていません` | `xxx <Roomelm> xxx Room=TestRoom 給気の入口 1 が経路(SYSPTH)に接続されていません` |
| 036_Roomvar | `xxx <Roomvar> xxx SolarPanel 放射パネルが経路(SYSPTH)に接続されていません` | `xxx <Roomelm> xxx SolarPanel 放射パネルが経路(SYSPTH)に接続されていません` |
| 063_buildAppl | `xxx <idroom> xxx Room== xxxxx APPL xxxxx : =` | `xxx <Building> xxx 行 1: APPL を Building で表せません: 室 \"=\" が ROOM にありません` |
| 067_buildResi | `xxx <idroom> xxx Room=EXSRF xxxxx RESI xxxxx : EXSRF` | `xxx <Building> xxx 行 29: RESI を Building で表せません: 室 \"EXSRF\" が ROOM にありません` |
| 076_buildVent | `xxx <idroom> xxx Room=m xxxxx RAICH or VENT xxxxx : m` | `xxx <Building> xxx 行 1: VENT を Building で表せません: 室 \"m\" が ROOM にありません` |
| FLI_without_t | `xxx <flindat> xxx _OAJ t=\n` | `xxx <Building> xxx 行 517: SYSCMP を Building で表せません: _OAJ -V: t= がありません` |
| 015_Elmalloc | `xxx Elmalloc xxx _OAK -V t=Ta x=xa x=xa\n` | `xxx <Building> xxx 行 515: SYSCMP を Building で表せません: _OAK -V: x= が2回あります` |
| 037_Stankcfv | `<*envptr> \n` | `xxx <Building> xxx 行 100: EQPCAT を Building で表せません: STANK testtank: 内蔵熱交換器 \"C:1_d=\\x80\" を表せません` |
| 038_Stankint | `xxx <Stankint> xxx Name=Tank Tinit=\xdd\xaa\x16\xba\x88g1\xe4\xee\n` | `xxx <Building> xxx 行 29: EQPCAT を Building で表せません: STANK testtank: 流入出口 \"DSc-1\" を表せません` |
| 039_Stankmemloc | `xxx <Stankmemloc> xxx Name=Tank :1����_D:5-oo1\n` | `xxx <Building> xxx 行 28: EQPCAT を Building で表せません: STANK testtank: 流入出口 \":1\\xfc\\xfc\\xfc\\xfc_D:5-oo1\" を表せません` |
| 040_Stankmemloc | `xxx <Stankmemloc> xxx Name=Tank :1����_\n` | `xxx <Building> xxx 行 28: EQPCAT を Building で表せません: STANK testtank: 流入出口 \":1\\xfc\\xfc\\xfc\\xfc_\" を表せません` |
| 041_Stankmemloc | `xxx <Stankmemloc> xxx Name=r N=.\n` | `xxx <Building> xxx 行 1: EQPCAT を Building で表せません: STANK testtank: 槽分割 \"N=.\" を表せません` |
| 042_Stankmemloc | `xxx <Stankmemloc> xxx Name=Tank :-oo1\n` | `xxx <Building> xxx 行 28: EQPCAT を Building で表せません: STANK testtank: 流入出口 \":-oo1\" を表せません` |
| 043_Stankmemloc | `xxx <Stankmemloc> xxx Name=Tank :5-o\n` | `xxx <Building> xxx 行 28: EQPCAT を Building で表せません: STANK testtank: 流入出口 \":5-o\" を表せません` |
| 044_Stankmemloc | `xxx <Stankmemloc> xxx Name=Tank :1����_\n` | `xxx <Building> xxx 行 28: EQPCAT を Building で表せません: STANK testtank: 流入出口 \":1\\xfc\\xfc\\xfc\\xfc_\" を表せません` |
| 045_Stankmemloc | `xxx <Stankmemloc> xxx Name=Tank :1_d=��_\n` | `xxx <Building> xxx 行 28: EQPCAT を Building で表せません: STANK testtank: 流入出口 \":1_d=\\xfb\\xf0_\" を表せません` |
| 046_Stankmemloc | `xxx <Stankmemloc> xxx Name=Tank C:1_d=0.025_\x10.5\n` | `xxx <Building> xxx 行 504: EQPCAT を Building で表せません: STANK testtank: 内蔵熱交換器 \"C:1_d=0.025_\\x10.5\" を表せません` |
| 049_Stheatint | `xxx Stheatinit xxx Name=StorageHeater  Tinit=TestRoom\n` | `xxx <Building> xxx 行 13: SYSCMP を Building で表せません: StorageHeater: -Tinit \"TestRoom\" を表せません` |
| 050_Sysupv | `xxx <Sysupv> xxx Room=6 放射パネル(0)が未定義です\n` | `xxx <Roomelm> xxx Room=6 放射パネル(0)が経路(SYSPTH)に接続されていません(要素名 i= が未指定)` |
| 051_Sysvar | `xxx Compodata xxx TestRoom -Nin 1\n` | `xxx <Building> xxx 行 43: SYSCMP を Building で表せません: 室 TestRoom の -Nin が2回あります` |
| 066_buildPath | `xxx <Stankmemloc> xxx Name=Tank N=0\n` | `xxx <Building> xxx 行 100: EQPCAT を Building で表せません: STANK testtank: 流入出口 \"5\" を表せません` |
| 147_pelmci | `xxx Pathdata <pelmci> xxx TestRoom\n` | `xxx <Building> xxx 行 9: APPL を Building で表せません: 室 \"TestRoom\" が ROOM にありません` |
| 148_pelmco | `xxx <Stankmemloc> xxx Name=Tank -S\n` | `xxx <Building> xxx 行 29: EQPCAT を Building で表せません: STANK testtank: 流入出口 \"1_d=0.025_3.5\" を表せません` |
| 155_rmacdat | `xxx <rmacdat> xxx Qc=1/0\n` | `xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: \"Qc=1/0\" を表せません` |
| 156_rmacdat | `xxx <rmacdat> xxx Qcmax=50\x7f\xff\n` | `xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: \"Qcmax=50\\x7f\\xff\" を表せません` |
| 157_rmacdat | `xxx <rmacdat> xxx Qh=2500T\n` | `xxx <Building> xxx 行 9: APPL を Building で表せません: 室 \"TestRoom\" が ROOM にありません` |
| 158_rmacdat | `xxx <rmacdat> xxx Qhmax=abc\n` | `xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: \"Qhmax=abc\" を表せません` |
| 159_rmacdat | `xxx <rmacdat> xxx COPc=1/0\n` | `xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: \"COPc=1/0\" を表せません` |
| 160_rmacdat | `xxx <rmacdat> xxx COPh=FPS-50\n` | `xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: \"COPh=FPS-50\" を表せません` |
| 165_stofc | `xxx <Boicaint> xxx BOI testboi Qo=\n` | `xxx <Building> xxx 行 39: EQPCAT を Building で表せません: STANK testtank: 流入出口 \";\" を表せません` |
| 168_stoint | `xxx <Stankmemloc> xxx Name=Tank N=0\n` | `xxx <Building> xxx 行 1: EQPCAT を Building で表せません: STANK testtank: 流入出口 \"5\" を表せません` |
| Compodata_type_ROOM | `xxx Compodata xxx ROOM\n` | `xxx <Building> xxx 行 41: SYSCMP を Building で表せません: RoomAC -V: 種類 \"ROOM\" の -V/-S は表せません` |

- 001_Qischdlr: RESI の行を室の順に構築するので、最初に見つかる名前の誤りが別の行になった。
- 035/036_Roomvar・050_Sysupv: 2回目の SYSPTH/ROOM の前のものをテキストの位置で構築するようになり、C 版より前の
  検査(`Roomelm`)で止まる。
- 加工した入力: 06_vent_undefined_room・dupalt_APPL/VENT(`<idroom>` → `<Building> 行 N: APPL/VENT を Building で表せません: 室 ... が ROOM にありません`)、
  dup_SYSCMP_annual_house(`-Nin` 重複で見つかる室が変わった)、cw_vspec(`<flindat> _CW` → `<Building> ... _OAJ -V: "_CW" を表せません`。終了コード 11 のまま)、
  fli_t_twice(`Elmalloc` → `... t= が2回あります`)、room_nin_twice(`Compodata` → `... -Nin が2回あります`)。

#### テキストを残す非公開フィールドの撤去(B)

構築は Building の型付きの値だけを読む。lift が残していたテキストの書き方を順に撤去する。

| フィールド | 撤去後の構築 | 影響 |
|---|---|---|
| `Layer.textMM`・`ShadowOptions.textCellMM`・`Desiccant.textR`/`textMs`/`textRows` | SI の値から lower と同じ逆換算(`unitInverse`) | 有効数字15桁以下のテキストの値は元の値に戻るので結果は不変。16桁以上の値は最も短い表記に丸まり、分割数・数値が変わりうる |
| `Surface.exteriorByE` | 外壁・屋根・外気床・窓の外表面は常にラベルとして引く | 正常な入力は同じ外表面。`e=` の外表面が無いときの入力エラーが `<exsrf> e=名前` から `(名前)` の文言になる |
| `Curtain.text`・`textCode` | Condition を lower と同じ書き方にした条件式(`DynamicCode` から前後の空白が消える) | 計算は不変 |
| `Schedule.seq`・`SwitchSchedule.seq` | 設定値 → 切替の順に構築(lower の順) | 名前が見つからない入力エラーが複数あるとき、どれが先に出るかだけが変わる |

検証: 変更前後で 423 入力 + SYSCMP の書き方 319 入力の終了コード・`.es`・メッセージが全部同じ。snapshot 一致。

続いて機器・系統・制御のテキストを撤去した:

| フィールド | 撤去後の構築 | 影響 |
|---|---|---|
| `Tank.textSpec`・`textLayout` | `-S` は Layout を lower と同じ書き方にした語(`N=05` → `N=5`) | 正常な入力は不変。表せない語は lift の `*LiftError`(段階③(A)と同じ) |
| `Component.text`・`SystemPath.text`・`Control.text`(`textDef`) | 要素・経路・制御を lower と同じ名前の形(`componentDef`・`pathDef`・`controlDef`)に戻して構築 | 正常な入力は不変。`<名前>_` の末尾の `_` 等のテキストの書き方は残らない |

構築は名前の形の DTO(CompntDef・MainPathDef・ContlDef)を経由したままだった(下記「SYSCMP・SYSPTH・CONTL の
型からの直接構築」で撤去)。セクションだけの lift(`liftSection`。同じセクションが2回以上ある
テキストの前の SYSCMP・CONTL)は、表せない書き方を捨てずに `*LiftError` を返し、buildModel は入力エラーにする
(以前はテキストの DTO で構築して C 版の構築処理のエラーになっていた。終了コードは同じ 1)。前の EQPCAT の STANK の
`-S` の表せない語は捨てる(後の EQPCAT がカタログを置き換えて使われないため。変更前も計算する)。

検証: 742 入力で(B)前と全部同じ。2回目のセクションの前のものに表せない書き方を入れた 9 入力を 03e0c24 と比べ、
新たに受け付けた・拒んだ入力は無し(メッセージが `<rmacdat>`・`<Stankint>`・`Compodata`・`<spcheat>` 等から
`<Building> SYSCMP を Building で表せません: ...` に変わったもの 4 件)。snapshot 一致。
`eqcatOrigin`(Format がカタログファイル由来の特性を書き戻さないための記録)は Format 用なので残す。

#### SYSCMP・SYSPTH・CONTL の型からの直接構築

buildCompo・buildPath・buildContl は Building の型(`Component`・`SystemPath`・`Control`)を直接読む。
以前は要素1つずつを lower と同じ `componentDef`・`pathDef`・`controlDef` で名前の形の DTO
(`CompntDef`・`MainPathDef`・`ContlDef`)に戻してから、DTO を読む構築処理に渡していた。いまは buildModel から
これらの DTO を経由しない(DTO の型は parse・lift・lower/Format が使うので残す。`componentDef` 等は lower だけが使う)。

- **参照だけを名前に戻す**: C版の構築と後段(Elmalloc・各機器の `*int`・ctlvptr・envptr・idsch 等)は名前で
  内部モデルを引くので、参照(カタログ・室・外表面・要素・末端経路・切替スケジュール・`VarRef`)は従来どおり
  `b.refs()`(lower と同じ規則。未解決の `"?名前"` はその名前)で名前に戻す。値(ポート数・長さ・効率・`-wet`・
  面積等)は Component のフィールドをそのまま使う。
- **lower と構築で共有する変換**: 名前・トークンの作り方が1つになるよう、lower の `componentDef`・`controlDef` から
  次を切り出して両方が使う。`controlledPanelsName`(`-control` の `<名前>-<名前>`)・`monitorName`(`-monitor`)・
  `componentParams`(`-V` の語。`COMPNT.Params` は C版と同じトークン列で後段の rmacdat 等が読む)・
  `initialTempTokens`(`-Tinit`)・`loadSwitchName`(`LOAD:` の後ろの名前)・`cond`(条件式)。
- **SYSCMP**: 要素は `b.Components` の順、続けて室の給気口(`Room.SupplyAirInlets`)を `<室名> -Nin n` の行と同じく
  (`Component{Name, Inlets}` として)処理する(lower が書く順と同じ)。`compoDupCheck` は名前と対の名前を受け取る。
- **SYSPTH**: 経路・末端経路・節点を `SystemPath`・`PathBranch`・`PathNode` から直接読む。流量・流量比率は
  `resolvePathFlow(*FlowSpec, refs, ...)`(値ならその値、参照なら名前に戻して idsch → envptr。値も参照も無ければ
  空の名前。lower が書く `()` と同じ)。
- **CONTL**: 設定式・LOAD・`-e`・TVALV は Control から直接読む。`buildValvControl` は弁名・初期開度・目標温度の
  名前を受け取る(C版名の `ValvControl` は parseValvControl の結果を渡す)。`resolveContlLoad` は `LOAD:` の後ろの
  名前(nil は `LOAD` 単独)を受け取る。条件式だけは名前の形の `ContlCond` にして `buildContlCond` に渡す
  (`ContlCond` は実行時に動的カーテンの条件式の文字列を解釈する `ctifdecode` と共有する名前の形)。
- 同じセクションが2回以上あるテキストの前のセクション(`buildOrder` の `sec`)は従来どおりその位置で
  セクションだけを lift して(`liftSection`)、その Building から同じ buildXxx で構築する。

参照の名前への戻し方は純粋(Building を読むだけ)なので、要素をまとめて先に戻していた以前と1つずつ戻す今とで
結果・メッセージの順は変わらない。

検証: 14bc903 と変更後で、比較テストの入力・シード・回帰ケース・`entry_section_order_test.go` の入力・
2回目/順序を変えたセクションと SYSCMP の書き方の入力(125)と、シードの SYSCMP・SYSPTH・CONTL の各行を
削除・複製・語を置き換えた入力・セクションを複製/削除/末尾へ移動した入力(1878)の計 2315 入力で、
結果(終了コード)・全出力ファイル(.es と中間ファイル)のハッシュ・標準出力のハッシュ・`xxx` のメッセージが全部同じ。
メッセージの変更は無い。snapshot check は 116 ケース 3283 ファイル完全一致。

## context による中断(完了)

ライブラリとして呼んだ計算を、呼び出し側の `context.Context` で途中で止められるようにした(`cancel.go`)。
既知の「遅い入力」(上記「壊れた入力のファジング」の残り 1.)も、入力値に上限を設けずに(C版との一致を崩さずに)
呼び出し側の期限で止められる。`Entry`・`EntryWithOptions` の挙動(出力ファイル・標準出力・終了コード)は不変。
CLI はその後 Ctrl-C(SIGINT)・SIGTERM で中断するようにした(下記「CLI」。シグナルが来なければ挙動は不変)。

### API

Go の慣習どおり ctx を第1引数で受ける入口 `EntryContext` を足した。`EntryWithOptions` は
`EntryContext(context.Background(), ...)` を呼ぶだけになった(互換)。ctx を `EntryOptions` のフィールドに
入れる形は、構造体に ctx を持たせない Go の慣習(`context` パッケージの文書)に反するので採らなかった。
将来の `Run(model, opts)` 入口も同じく `Run(ctx, model, opts)` と ctx を第1引数で受けるのがよい。
(2026-12 注記: **済**。`Run(ctx context.Context, b *Building, opts EntryOptions) error`)

```go
func EntryContext(ctx context.Context, InFile, efl_path string, opts EntryOptions) error

type InterruptedError struct {
	Err  error  // ctx.Err()(context.Canceled / context.DeadlineExceeded)
	Func string // 中断を検出した関数("SHADOW"・"FNPCMStatefun"・"(*simRun).dayLoop" 等)
}
func (e *InterruptedError) Unwrap() error // = Err
```

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
out := eeslism.NewMemOutput()
err := eeslism.EntryContext(ctx, "case.txt", ".", eeslism.EntryOptions{
	InputFS: os.DirFS("cases"), CatalogFS: os.DirFS("Base"), Output: out,
})
switch {
case errors.Is(err, context.DeadlineExceeded): // 期限内に終わらなかった(遅い入力など)
case errors.Is(err, context.Canceled):         // 呼び出し側が取り消した
}
var ie *eeslism.InterruptedError
if errors.As(err, &ie) {
	log.Printf("%s で中断", ie.Func) // どの計算で時間が掛かっていたか
}
```

- **エラーの種類**: 中断は `*InterruptedError`(`Error()` 例: `eeslism: 計算を中断しました (SHADOW): context deadline exceeded`)。
  入力・計算の異常を表す `*ExitError`(C版の exit)・`*PanicError`(Go 版の panic)とは別の種類で、
  `errors.As(err, &exitErr)` / `errors.As(err, &panicErr)` には掛からない。`Unwrap` が `ctx.Err()` を返すので
  `errors.Is(err, context.Canceled)` / `context.DeadlineExceeded` で判定できる。`context.Cause` が要る場合は呼び出し側の ctx から取る。
  `PropagatePanics` でも中断は recover して error で返す(バグではないため)。
- **開始前に取り消し済み**: 出力先を作る前に `&InterruptedError{Func: "EntryContext"}` を返す(何も読み書きしない)。
- **nil の ctx**: エラー(`eeslism: nil Context`)を返し、計算しない。

### 仕組みと状態の置き場所

- 打ち切りは `eeslismExit` と同じ2段構え: 確認箇所で中断を検出したら `eeslismInterrupt(ctx.Err())` が
  `*InterruptedError` を値とする panic を起こし、`EntryContext` 冒頭の defer が `panicFromEeslismExit`
  (`runtime.gopanic` 直下のフレームが `eeslismInterrupt` か)で判別して recover する。深い計算関数から
  呼び出し元まで error を返す経路を作らずに済み、C の関数名・構成は変わらない。
- 確認器 `*cancelPoll` は実行ごとの状態 `SIMCONTL.cancel` に持たせる(グローバル状態は増やしていない)。
  SIMCONTL を持たない計算関数へは、既に受けている `ferr msgOut`(`Simc.msg()` が `cancel` を詰める)で届ける
  (`SHADOW`/`SHADOWlp`)。`msgOut` も持たない PCM の物性関数(`FNPCMStatefun`/`FNPCMstate_table`)は
  末尾に引数 `cancel *cancelPoll` を足した(呼び出し元はすべて `Simc` を持つ)。単体テストは nil を渡す。
- **取り消しのできない ctx(`context.Background()`。`Entry`・`EntryWithOptions`)では `cancelPoll` は nil** で、
  確認はすべて nil 判定1回で終わる。CLI はシグナル用の取り消し可能な ctx を渡すので確認が走るが、
  下記「性能」の取り消し可能な ctx の計測のとおり差は揺れの範囲内。
- `check()` は `ctx.Done()` の非ブロッキング受信1回(チャネルが空かの atomic 読み出しで済み、ロックを取らない)。
  `tick()` は呼び出し回数を数え 1024 回に1回だけ `check()` する(内側のループ用)。PCM のループはループ変数で
  1024 回に1回 `check()` する。

### 確認箇所(遅い入力が実際に回っていたループ)

既知の遅い入力をそれぞれ CLI で走らせ、SIGQUIT で数秒おきに goroutine のスタックを採って、どのループに
居続けるかを調べてから入れた(`InterruptedError.Func` は中断を検出した関数で、回帰テストで固定している)。

| 箇所 | 頻度 | 理由(遅い入力) |
|---|---|---|
| `EntryContext` 冒頭 | 1回 | 開始前に取り消し済みならすぐ返す |
| `eeReadInput` 後・`initModel` 前 | 各1回 | 入力読み込み・前処理の区切り |
| `(*simRun).dayLoop` の時間ステップの先頭 | 毎ステップ | 年間計算(30分刻み 17,520 ステップ)。1ステップは数 ms 以下 |
| `(*simRun).vavLoop` の VAV ループ・収束計算(`LOOP_MAX`)ループ | 2回目以降の反復ごと | 収束しない系で `MaxIterate=2000000000`(evpcooling)→ `vavLoop` に居続ける |
| `SHADOW`・`SHADOWlp` の格子ループ(loopA・loopB) | 1024 格子点に1回 | 窓の高さ `-WH 2.0 -273.15`・DIVID `DE 0.01` → `shadowStep` の `SHADOW`(`INOROUT`/`YOGEN`/`CAT`)に居続ける |
| `FFACTOR_LP`・`MONTE_CARLO`・`GR_MONTE_CARLO` の光線ループ | 1024 本に1回 | DIVID `MONT 2000000000` → 前処理 `newShadowCalc` の `FFACTOR_LP` に居続ける(日影の事前計算)。日ループ初日の `MONTE_CARLO` 等も同じ |
| `FNPCMStatefun`・`FNPCMstate_table` の温度分割ループ | 1024 分割に1回 | PCM `DivTemp=1e9` → 収束計算の中の `PCMwlchk` → `FNPCMStatefun`(1回の呼び出しが数秒)に居続ける |

中断を検出してから返るまでは、どのケースも 1〜2 ms(期限 300 ms で 300.1〜301.9 ms で返る)。

### 性能

確認の追加で計算は遅くならない。年間計算 `L4_annual/standard_house/annual_test.txt` で測った
(同じマシンで前後を交互に実行。他の作業と並行していたので壁時計は揺れるが、差は揺れの範囲内)。

| 計測 | 変更前 | 変更後 |
|---|---|---|
| CLI(`context.Background()`、確認は nil 判定のみ)壁時計 4 回 | 17.02 / 14.97 / 13.58 / 12.73 秒 | 12.34 / 10.33 / 10.83 / 12.86 秒 |
| 同 user CPU の最小 | 10.50 秒 | 10.62 秒 |
| ライブラリ(`MemOutput`)`context.Background()` 4 回 | — | 13.09 / 15.16 / 12.10 / 13.14 秒(最小 12.10) |
| ライブラリ 取り消し可能な ctx(`WithTimeout(1h)`。全確認箇所が `check`/`tick` を通る)4 回 | — | 16.37 / 12.17 / 13.66 / 13.59 秒(最小 12.17) |

このケースは PCM(`DivTemp=1000`)を含むので、最も回数の多い `FNPCMStatefun` の温度分割ループの確認も通っている。
差は計測の揺れ(同条件で ±20% 以上)より十分小さい。確認の1回は、時間ステップ・収束計算の反復では
チャネルの空判定1回(数 ns)、内側のループでは整数のマスク判定(1024 回に1回だけ `check`)である。

### 中断時の後始末と出力

- **FD**: 致命的エラー・panic と同じ defer(入力ファイル・ログ・日影の `.gchi`・`Output` から作った書き込み先の `closeAll`)が
  走ってから返るので漏れない。
- **goroutine**: 計算は呼び出し元の goroutine だけで走り、中断の確認も同じ goroutine で行う(監視用の goroutine を作らない)ので残らない。
- **途中まで書いた出力**: 中断までに書いたものがそのまま残る(致命的エラーで止まったときと同じ規則)。
  `.es` は計算の最後(`Eeflclose`)で一括して書くので残らない。残るのは `.ewk`(前処理。`Output` 指定時は `WriteWorkFiles` のときだけ)・
  `<出力名>.log`(途中まで)・`_bdh.es`(時刻ループ前に書く)・日影の `_shadow`/`_I`/`_lwr`/`_ffactor.gchi` と `_place*.gchi`(途中まで)。
  `MemOutput` では `Create` 済みのファイルが途中までの中身で残り、`DirOutput`・OS 経路(出力先未指定)ではディスクに同じものが残る。
  結果として使えるものは無いので、呼び出し側は中断の error を受けたら出力を捨てること(`MemOutput` なら破棄するだけ、
  `DirOutput` ならディレクトリごと)。
- **同じプロセスでの再実行**: 中断は実行ごとの状態(`SIMCONTL`/`simRun`/`Model`)の中で起き、パッケージ変数を持たないので、
  中断のあと正常に実行した結果は単独実行と一致する(`TestEntry_ContextNotCanceledMatches`)。

### CLI(Ctrl-C による中断)

`main.go` は `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)` で作った ctx を
`EntryContext` に渡す(`os.Interrupt`・`syscall.SIGTERM` は linux・windows・js/wasm のいずれにもあるので
ビルドタグで分けていない)。テキスト入力の経路はすべて `EntryContext` の中(Building 経由の `viaBuilding` も
`eeReadInput` の中)なので、どの経路でも同じ確認箇所で止まる。
(2026-12 注記: `viaBuilding` は段階③で廃止。いまはテキストがすべて `eeReadInput` → `eeinputText` の中で Building を通る)

- **1回目の Ctrl-C / SIGTERM**: ctx が取り消され、計算の区切りで止まって開いたファイルを閉じ(ログ等はフラッシュ済み)、
  標準エラーに1行出して**終了コード 130**(128 + SIGINT。SIGTERM でも同じ値)で終わる。
  例: `eeslism: シグナルを受けて計算を中断しました(中断箇所: SHADOW): interrupt signal received`
  (中断箇所は `InterruptedError.Func`、末尾は `context.Cause(ctx)`)。
- **2回目の Ctrl-C**: ctx が取り消された時点で `stop()` を呼んでシグナルの横取りをやめるので、Go の既定動作で即終了する
  (止まるまでの数 ms の間に後始末を待てない場合の逃げ道)。
- **シグナルが来なければ**出力ファイル・標準出力・標準エラー・終了コードはすべて従来どおり
  (`tests/comparison/snapshot.sh check` で 115 ケース・3259 ファイルがバイト一致)。
- **C版・従来の CLI との違い**: 従来は SIGINT でプロセスが即座に終了していた(C版も同じ)。中断後にディスクに残るもの
  (`.ewk`・途中までの `.log`/`.gchi`・`_bdh.es`。`.es` は残らない)は同じだが、閉じてから終わる点、
  標準エラーの1行、終了コードがシグナルによる終了から 130 になる点が変わる。
- テスト: `main_test.go` の `TestCLI_InterruptBySIGINT`(テストバイナリ自身を CLI として起動し、日影計算が極端に遅い入力
  (`ctxSlowCases` の `window_negative_height`)で標準出力に最初の行が出た後に SIGINT を送り、終了コード 130 と
  メッセージを確かめる。時刻に依存しないので高負荷でも落ちない。windows・js では skip)。

### テスト(`entry_context_test.go`)

- `TestEntry_ContextCanceledBeforeStart`: 取り消し済み・期限切れの ctx で即座に返り(50 ms 未満)、ファイルも標準出力も作らない。
  `errors.Is(err, context.Canceled)`、`*ExitError`/`*PanicError` に掛からない、`Error()` の文言。
- `TestEntry_ContextNil`: nil の ctx はエラー。
- `TestEntry_ContextAnnualDeadline`: 年間計算(通常十数秒)を 300 ms の期限で `DeadlineExceeded` にし、期限から 100 ms 以内に返る
  (実測 1〜2 ms)。残った出力に `_bdh.es` 以外の `.es` が無く、`.log`・`.ewk` がある。
- `TestEntry_ContextSlowInputs`: 遅い入力5種(窓の高さ -273.15、DIVID の DE 0.01、MONT 2e9、PCM DivTemp=1e9、収束しない系で
  MaxIterate=2e9)が 300 ms の期限で止まり、中断した関数がそれぞれ `SHADOW`・`SHADOW`・`FFACTOR_LP`・`FNPCMStatefun`・
  `(*simRun).vavLoop` で、期限から 100 ms 以内に返る。
- `TestEntry_ContextPropagatePanics`: `PropagatePanics` でも中断は error。
- `TestEntry_ContextNoLeak`: OS 経路(ディスク)とメモリ経路で遅い入力の中断を繰り返しても、open FD(`/proc/self/fd`)と
  `runtime.NumGoroutine` が増えない。
- `TestEntry_ContextNotCanceledMatches`: 取り消し可能だが取り消さない ctx(確認の経路を通る)の結果(全出力ファイル・標準出力)が
  `context.Background()` と完全一致。中断のあと同じプロセスで正常実行しても一致。
- `TestEntry_ContextConcurrent`: 遅い入力1本を期限で、年間計算1本を途中で cancel しながら、正常4本を並行実行して
  各結果が単独実行と一致(`-race`)。
- `TestFuzzSlowInputsInterrupted`: ファジングのハーネス(`runFuzzEntry`)で遅い入力5種が「遅い入力」として返り、goroutine が残らない。

### ファジング

ハーネスの試行ごとのタイムアウトを ctx に切り替えた(上記「壊れた入力のファジング」の「試行ごとのタイムアウト」)。
遅い入力は goroutine を残さずに止まるので、ワーカーの再起動(走り続ける goroutine が3つ溜まると終了)は
「中断できないハング」(確認が抜けたループ)のときだけになった。

探索(2026-12、`tests/fuzz/run_fuzz.sh FuzzEntry 5m <dir> 4`): 64,523 試行(306 試行/秒)。遅い入力は2種
(`slow-*`: `SHADOW`・`FNPCMStatefun` で中断)で、いずれも期限で止まりゴルーチンは残らなかった。中断できないハング(`hang-*`)は
ゼロ、ワーカーの異常終了による再起動もゼロ。別に `*PanicError` が1種見つかった(`Boiene` (mcboiler.go:338) の nil 参照。
SYSCMP に同じ名前のボイラを2つ書いた入力。変更前のバイナリでも CLI で同じ panic になるので中断とは無関係。未対応)。

## 計算結果の取り出し(OnStep・ReadES)(完了)

計算結果を `.es` の手書きの解析なしに取り出す。利用者の判断で、監視は**毎ステップのコールバック**とした(判断3)。

### API

```go
type EntryOptions struct {
	// ...
	OnStep func(*Step) error // nil なら費用なし
}

type Step struct {
	Month, Day, DayOfYear int
	Hour, Minute          int
	Time                  float64 // .es の時刻の欄と同じ(時 + 分/100。日の最後は 24.00)
	Warmup                bool    // 助走計算のステップ(.es に書かれない)
	Printed               bool    // このステップの値が時刻別 .es に書かれたか
}
func (s *Step) Names() []string
func (s *Step) Value(name string) (float64, bool) // 数値でない欄("F"・"-")は NaN, true
func (s *Step) Text(name string) (string, bool)   // .es に書かれる文字列そのもの

type StepError struct { Err error; Month, Day int; Time float64 } // Unwrap で Err

func ReadES(r io.Reader) (*ESTable, error)            // 読めない書式は ErrESFormat を包む
func (m *MemOutput) Table(name string) (*ESTable, error) // 無ければ fs.ErrNotExist を包む
type ESTable struct{ Kind, Title, TimeMode string }
func (t *ESTable) Names() []string
func (t *ESTable) Len() int
func (t *ESTable) Times() []ESTime // ESTime{Month, Day int; Time float64}
func (t *ESTable) Series(name string) ([]float64, bool)
func (t *ESTable) Strings(name string) ([]string, bool)
func (t *ESTable) SeriesAt(i int) []float64 // 同じ名前の欄が複数あるとき
func (t *ESTable) StringsAt(i int) []string
func (t *ESTable) Unit(name string) string  // -u の単位("C"・"W"・"kWh" 等)
```

```go
out := eeslism.NewMemOutput()
err := eeslism.Run(ctx, b, eeslism.EntryOptions{
	Output: out, Name: "case",
	OnStep: func(s *eeslism.Step) error {
		if s.Warmup {
			return nil
		}
		if tr, _ := s.Value("Living_Tr"); tr > 35 {
			return errTooHot // 計算を止める。err は *StepError、errors.Is(err, errTooHot)
		}
		return nil
	},
})
rm, _ := out.Table("case_rm.es")
tr, _ := rm.Series("Living_Tr")
```

### OnStep の呼ぶ位置と範囲

- `dayLoop` の時刻ループで `timeStep`(室・設備の連成計算、時刻別 `.es` の書き出し `Eeprinth`、日集計・月集計への積算)の
  直後、時刻を進める前。`ctx` の中断確認(ステップの先頭)とは別。
- 助走計算(RUN の開始日より前、周期定常計算の最終日以外。`Daytm.Ddpri == 0`)のステップも呼ぶ(`Warmup`)。
  本計算の期間は、時刻別出力の日(`Dayprn`)かどうかに関わらず全ステップで呼ぶ(`Printed` で区別)。
- 名前は時刻別の `_rm.es`(室・`rmqaprint`)・`_sc.es`(機器 `hcmpprintTable` と放射パネル `panelprint`)・`_wd.es`(気象。
  `Wd_T` 等と外表面の `<名前>[S]`)の欄。気象 → 室 → 機器の順で、同じ名前は先のものだけ。その他の時刻別出力
  (`_re`・`_sf`・`_rq`・`_sp`・`_tk` 等)は含まない(計算後に `ReadES` で読む)。
- error を返すとそのステップで止め、`*StepError` を返す。後始末と出力は context による中断と同じ
  (`.es` は `Eeflclose` で一括して書くので残らない)。コールバック内の panic は `*PanicError`(`PropagatePanics` を除く)。

### 値の作り方(判断)

依頼は「名前 → アクセサ(モデルへのクロージャ・ポインタ)の表を1回作る」だったが、値の式をクロージャとして
書き起こすことはしなかった。機器ごとに印字の中で単位換算・クリップ(相対湿度の 999/-99 等)・制御の文字があり、
30 余りの印字関数を二重に持つと `.es` と食い違っても気づけない。代わりに:

- 名前の表は最初の呼び出しで1回、各印字関数の**見出しの出力**(`id=1`。`.es` の「名前 種別 書式」の宣言)から作る。
  欄の組(気象・室ごと・機器の種別ごと)の「印字する関数(モデルを指すクロージャ)」と組の中の位置を名前に対応させる。
- 値は `Value`/`Text` で**その組に初めて触れたとき**だけ、同じ印字関数の値の出力(`id=2`)を組ごとのバッファに
  印字して空白で切り分ける(ステップごとに1回。遅延評価)。名前に触れないコールバックは印字の費用を払わない。
- 結果、値は `.es` と**文字列として一致**する(丸めも同じ)。精度は `.es` の書式どおり(`%.2f` 等)。
- `Wdtprint` は見出しと値の部分を `wdtprintNames`・`wdtprintValues` に切り出した(出力はバイト単位で不変)。
- 印字関数は状態を書き換えない(値の分岐に代入が無いことを確認。`TestOnStep_DoesNotChangeOutputs` で、全名前を
  毎ステップ読んでも全出力がバイト一致)。コールバックへ渡すのは写しだけで、返った後の `Step` からは値を読めない。

### 性能

`BenchmarkOnStep`(`go test ./eeslism -run '^$' -bench BenchmarkOnStep -benchtime 1x`)。コールバックの中で使った時間
(値の印字・切り分けを含む)をステップ数で割った `cb-ns/step` を報告する。計測は他の作業と並行したマシン
(load average 9〜13)で、全体の壁時計は同条件で ±30% 揺れるため、負荷は `cb-ns/step` で見る。

| 年間計算 `annual_test.txt`(17,520 ステップ、19 室) | 全体の壁時計 | コールバック内 |
|---|---|---|
| `OnStep` nil | 20.6〜26.0 秒 | — (ステップごとに nil 判定1回) |
| 何もしないコールバック | 15.1〜24.2 秒 | 0.4〜0.6 µs/ステップ(名前の表の作成を含む。計 0.01 秒) |
| 室温を1つ読む(その室の組だけ印字) | 14.4〜15.4 秒 | 7.8〜8.7 µs/ステップ(計 0.15 秒 ≒ 1%) |
| 全名前を毎ステップ読む | 20.1〜21.1 秒 | 114〜123 µs/ステップ(計 2.1 秒 ≒ 10%) |

nil のときの追加は時刻ループの nil 判定だけで、`TestOnStep_*` 以外の出力・計算経路は変わらない。
室は室ごとに組にしたので(当初は全室で1組だった。室温1つで 50〜89 µs/ステップ)、室温を見る程度の監視の負荷は小さい。
機器は種別ごと(`hcmpprintTable` の1行)の組。

### ReadES の対応書式

- ES 形式(1行目が `_rm#` 等): `_rm`・`_sc`(宣言・値とも複数行)・`_dr`/`_dc`(日別、時刻は `MD`)・`_mr`/`_mc`・
  `_mt`(月-時刻別、`MT`)・`_dqe`/`_rqe`。レコードは「時刻の行 + 値(複数行可)」で、値の数が宣言と合わなければ
  `ErrESFormat`。C版の宣言の書式と次の名前が空白なしでつながる出力(HCLD 水系統 `X_Ql q fX_cw c c`)は分けて読む。
- 表形式(タブ区切りの見出し行 `Mon Day Time ...` / `Mo Nd ...`): `_wd`・`_dwd`・`_mwd`・`_sf`・`_dsf`・`_sfa`・`_sfq`・
  `_rq`・`_dqr` 等。見出しの区切りの欄(`_sf` の室名)は値が空の欄として残す。
- 読まない(欄の名前が無い): `_re`・`_sp`・`_tk`・`_pm`・`_wl`・`_wk`・`_bdh`。
- 欄の名前は一意とは限らない(C版の出力のまま。`_sf` の室ごとの `0-E_Ts`、DESI の日集計の `_Ht`)。`Series` は最初の欄、
  2つ目以降は `SeriesAt`。
- 既知の C版の不整合: DESI の日集計 `_dc.es` は宣言 68 欄・値 70 個で、`ErrESFormat` になる(C版と一致させる出力なので
  直さない)。室が無いケースの `_dr`・`_mr` は見出しが無く日付の行だけで、これも `ErrESFormat`。

### テスト(`step_test.go`・`esread_test.go`)

- `TestOnStep_MatchesHourlyES`: 比較テストの全ケース(`*_test.txt` 90 本。入力エラーの2本を除く。年間計算は `-short` で除く)で、
  `Printed` のステップの全名前の `Text` が同じ実行の `_rm.es`・`_sc.es`・`_wd.es`(`ReadES`)の値と文字列として一致し、
  時刻も一致し、名前の一覧と欄が一致する(約 574 万値)。
- `TestOnStep_Steps`(助走 5 日・本計算 3 日の回数と時刻)・`TestOnStep_StepFields`・`TestOnStep_StopError`(`errors.Is`/`As`、
  止めた後は呼ばない)・`TestOnStep_Panic`・`TestOnStep_ViaRun`(Building 経路)。
- `TestOnStep_DoesNotChangeOutputs`(5 ケース。全名前を読んでも全出力がバイト一致)、`TestOnStep_Concurrent`(`-race`)。
- `TestReadES_VAV`(既知の値・時刻・単位・制御の欄・各書式)・`TestReadES_AllGenerated`(全ケースの全 `.es`)・
  `TestReadES_ComparisonOutputs`(`c_output`・`go_output` があれば全部。無ければ skip)・`TestReadES_Synthetic`。
- OnStep が nil の実行は従来とバイト一致(`snapshot.sh check`、115 ケース)。

