# EESLISM Go 移植: C版比較テストのカバレッジ監査(ギャップ分析)

## 対応状況(2026-12-14 追記)

この監査を受けて、比較テストの**判定の仕組み**を直した(A)。比較ケースそのもの(入力)は B の 1〜3 位を足した(2026-12-14。L2_equipment に 7 ケース・12 入力)。続いて 4〜5 位を足し(2026-12-14。L1_basic に 3 ケース・4 入力、L2_equipment に 1 ケース・3 入力)、既存の rmac ケースの入力を直した。6〜7 位も済ませ(2026-12-14。既存 9 入力の修正と L2_equipment に 3 ケース・5 入力)、8 位以降が残っている(B)。以下の 0〜6章と付録は監査時点の記録で、4.1 の `TestComparison` の記述は廃止前のものである。

### A: 直したこと(テストの判定。シミュレーションのコードは変えていない)

1. **今の Go 版と C版の直接のバイト比較** — `eeslism/comparison_bytes_test.go` の `TestComparisonBytes`。
   - 全比較ケース(114入力、基準値 128 か所)を `MemOutput` でその場で計算し、c_output の全 .es とバイト比較する。既定は annual_test(約23秒)を除く全入力で約3秒、`EESLISM_COMPARISON_ALL=1` で全入力(約22秒)。c_output が無い環境では理由を出して SKIP する(c_output は git 管理外)。
   - → その後 a769590(2026-12-14)で `c_output/*.es` を git で追跡するようにした(年間計算 `L4_annual/standard_house` の本体と `variants/annual_test` の2件は容量のため管理外のまま。`comparison_baseline_guard_test.go` の `untrackedBaselines`)。新しい clone でも年間計算以外は比較できる。ケースの追加で、2026-12-14 時点(2703ac9)の `TestComparisonBytes` は 138 入力・基準値 152 か所を比べる
   - 一致しないファイルは許可リスト(`comparison_bytes_allow*_test.go`)に「キー・ファイル・区分・説明」で登録する。登録したファイルも差を区分に分けて検査し、登録外の区分の差・どの区分にも当てはまらない差は FAIL、差が消えたエントリも FAIL(登録簿を縮めさせる)。
   - 通常ビルドの許可リストは 50 エントリ(同値ピークの時刻 28、`-0` の符号 12、0 近傍の時間数 9、C版基準値の欠陥 1)。→ その後のケース追加で、2026-12-14 時点(2703ac9)は 110 エントリ(同値ピークの時刻 53、`-0` の符号 25、0 近傍の時間数 27、最終桁 2、相殺の残差 2、C版基準値の欠陥 1。`go test ./eeslism -run TestComparisonBytes -v` のログに内訳が出る)。**`-tags cmath` では C版基準値の欠陥(simple_cooling_test)の1件だけになり、それ以外の全入力が C版とバイト一致する**。つまり 4.2 の差はすべて Go の math と C の libm の最下位ビットの差に由来する。libm 由来のエントリは `!cmath` のファイルに分けた。
2. **solar_wall の再配線** — `TestComparisonBytes` が自動で比べる(main・variant とも 19/19 ファイルがバイト一致)。「温度が最大28℃乖離」という古い NOTE は削除した。
3. **`TestCoverage_AllComparisonCases` の入力一覧** — 手書きをやめ、テストデータのディレクトリから集める(115入力。存在しない5件を指し、実在する22件を漏らしていた問題を解消)。
4. **自明な基準値の検知** — `TestComparisonBaselineNonTrivial`(`comparison_baseline_guard_test.go`)。ケースごとに主対象の機器(`comparisonTargetEquipment`。全ケースの宣言を必須にした)を決め、c_output の _sc/_dc/_mc でその熱量欄がすべて 0 なら自明と判定する。既知の14基準値は `knownTrivialBaselines` に理由付きで登録した(QMEAS 3件、radiant_ceiling と radiant_ceiling_cooling、duct と fan(各 main・variant)、solar_pump、radiant_floor の radiant_floor・radiant_floor_debug、standard_house の HCLD(main・annual_test)。standard_house の2件は 2026-12-14 に入力を直して外した。B の 6 参照)。登録外の自明・自明でなくなった登録・主対象が c_output に無い場合は FAIL する。
5. **`TestComparison` の廃止** — 保存済み go_output(2026-08)と比べる `TestComparison_*`・`TestPhysicsComparison_*` と、6系統だけを今の Go で比べる `TestSimulation_*` は `TestComparisonBytes` に包含されるので削除した(4.1 の緩さ: 失敗は実質 1% 以上、|C| ≤ 1 は不問、行数・字句数・制御記号・3字句以下の行は無視)。`compareFiles` は Building のテストが通常ビルドの許容差比較に使うので残し、緩さを `comparison_test.go` の冒頭に明記した。基準値ガードは go_output を検査しなくなった。

### B: 残っていること(新しい比較ケース。優先順)

どれも C版で c_output を作り、`TestComparisonBytes` で今の Go とバイト一致することを確かめ、`comparisonTargetEquipment` に主対象を宣言して足す。詳細は 6章。

1. ~~HCLD の潜熱・湿度 LOAD 制御、HCLDW の水側、RMAC の冷房過負荷~~ → **済(2026-12-14)**。追加したケース(すべて L2_equipment):
   - `hcld_latent`(main: 湿りコイル冷房・出口温度と湿度の LOAD、変種 `hcld_latent_xonly_test`: 出口湿度だけの LOAD)
   - `hcldw_boiler`(main: BOI→HCLDW の温水閉ループ・暖房、変種 `hcldw_boiler_cooling_test`: BOI Qo<0 の冷水・-wet・冷房)
   - `rmac_overload`(RMAC の冷房能力不足。Qc・Qcmax は負で与える)
2. ~~VAV/VWV の風量が Gmin と Gmax の間で動くケース~~ → **済(2026-12-14)**。`vav_modulating`(VAV、暖房、G が Gmax・中間・Gmin)、`vwv_hcc_modulating`(VWV -hcc、冷房、FNVWVG と dTset の符号反転)、`vwv_panel`(VWV -pfloor、G=Q/(cw·dTset))。vwv_panel で、放射パネルの流量出力の書式の移植ミス(C の `%g` を Go の `%g` で書いていた)が見つかり修正した
3. ~~ボイラ・熱源の容量オプション~~ → **済(2026-12-14)**。`boiler_qmin`(main: `Qmin=`・`blwQmin=OFF`・`eff=`・`p=`・`en=`・`Ph=`、変種 `boiler_qmin_on_test`: `blwQmin=ON`、`boiler_unlim_test`: BOI の `-U`、`refa_unlim_test`: REFA の `-U`・`p=`)
4. ~~CONTL の条件式~~ → **済(2026-12-14)**。`L1_basic/contl_logic`: 2室に HCLD を1台ずつ置き、経路の運転を `if`・`AND`(2条件・3条件)・`OR` と `>=` `>` `<=` `<` `!=` で決める。左辺は気象(`Ta` `xa` `RHa` `Ihol`)、外表面の直達日射 `south_Idre`、室温、差 `RoomN_Tr-Ta`。室自身の `LOAD:C`・`LOAD:H` で、春(4月)に負荷の符号が逆転した時刻が `rmloadreset` で自然室温になる。C版の出力で、各条件が真偽の両方をとり、経路の運転が式の評価と全 168 時刻で一致することを確かめた
5. ~~室の付加機能~~ → **済(2026-12-14)**。
   - `L1_basic/two_room_vent`: `VENT` の `RoomA - RoomB v=Gab ;`(室間換気)と `Hcap=`。RoomB は室自身の `LOAD:H`
   - `L2_equipment/room_humidity_load`: HCLD(-wet)による室の湿度の LOAD。main `Room_xr`、変種 `room_humidity_rh_test`(`Room_RH`)、`room_humidity_tdp_test`(`Room_Tdp`)
   - `L1_basic/exsrf_alo_calc`: EXSRF の全体指定 `alo=Calc ;` と面ごとの alo(Calc・スケジュール・数値)、ROOM の `fsolm`・`OTc`・`MCAP`・`CM`、作用温度の LOAD(`Room_Tot`)。変種 `exsrf_alo_sch_test`: 全体指定を `alo=スケジュール名` にする
   - 作業で見つかった Go 版の不具合(修正済み): EXSRF の全体設定(`alo=`・`r=`)を先頭行でしか読まず、2行目以降の `alo=Calc ;` を外表面にしていた(先頭行が外表面だと読み捨て、外表面の後の全体設定が前の外表面にも効いていた)。Building の Format が CONTL の `!=` を書けないとして拒否していた(4 位の作業で発見。計算には影響しない)
6. ~~自明な14基準値の入力を直す~~ → **11件済、3件は理由付きで残す(2026-12-14)**。入力を直して C版基準値を作り直した:
   - `qmeas_test`: `[C]` が経路の先頭で 2番目の機器の入口温度(=ボイラ出口)を測り Th=Tc だった。`[C]` をパネルの後に移し、戻り配管 ReturnPipe を足した(Qt 3177 = パネルの Q)
   - `qmeas_air_simple`: CONTL が空で停止、FAN に動力なし、室が1面で室温 nan。`AirPath=ON`、`FAN type=C Go Wo qef`、Hor 面と `-Nin`(Qt 200)
   - `qmeas_air_test`: CONTL が空で停止。経路 ON、ボイラ出口の LOAD、FAN に動力(Qt 1403 = HCC の Qs)
   - `duct`(main・variant): 周囲 `-env Ta` が入口の外気と同温で Q=0。`-env 20`
   - `fan`(main・variant): `Qmax` は FAN の項目ではなく動力なし。`type=C Go=0.1 Wo=150 qef=1.0`、ダクトを `-room TestRoom`
   - `radiant_ceiling`(main・variant): 冷熱源 BOI が `Qo=5000`(加熱のみ)。`Qo=-5000`
   - `radiant_floor` の `radiant_floor`: 要素名 `LR_FloorPanel` の `_` で条件 `LivingRoom_LR_FloorPanel_Ts` が解決できず経路が動かなかった。`LRFloorPanel` に改名
   - `radiant_floor` の `radiant_floor_debug`: 経路の運転を `1`(切替の値ではない)で与えていた。`'-'` に
   - 残すもの: `solar_pump_test` は経路を ON にして PIPE は 0 でなくなったが、太陽電池ポンプ(type=P)の Q・E は C版で原理的に 0(Pumpflow が E=0 固定、ポンプの流量は Pflow で経路に反映されない)。`standard_house`・`annual_test` の HCLD は入力の設計で止めてあった(CONTL の `LDAC=OFF` 等。詳細スケジュール `LDAC=ACSSNLD` 等の4行がコメントアウト)
   - → **standard_house・annual_test も済(2026-12-14)**。`annual_test.txt` の CONTL で `LDAC=OFF` 等の4行をコメントにし、`LDAC=ACSSNLD`・`MBAC=ACSSNMB`・`CBCAC=ACSSNCBC`・`CBEAC=ACSSNCBE` を有効にした(スケジュールは定義済み)。C版基準値2組(main と variants/annual_test。各 242MB、git 管理外)を作り直し、`knownTrivialBaselines` から2件を外した。旧基準値は同じ場所の `c_output.pre-hcld-2026-12-14/` に残した(`*.es` の規則で git には出ない)。vav_annual_test は別の入力(HCLD なし)なので基準値は変わらない
     - C版は exit 0(約37秒)。HCLD の運転(30分ステップ 17520 のうち): RMACLD 7834 ステップ(暖房 3454・冷房 2128)、RMACMB 1944(冷房のみ 564。冬は ACOFF)、RMACCBC 4716(暖房 1332・冷房 1238)、RMACCBE 4356(暖房 1104・冷房 1086)。1月の RMACLD は暖房 752 ステップ・Qsh 638.1kWh、8月は冷房 729 ステップ・Qsc -450.1kWh・Qlc -181.7kWh
     - `-tags cmath` では main・annual_test とも 22/22 ファイルが C版とバイト一致。通常ビルドは _dr・_mr・_rm・_sfq が libm の区分(同値ピークの時刻、-0 の符号、0 近傍の時間数、最終桁)に収まり、許可リストに 16 エントリ(main・annual_test 各8)を足した。`catLastDigit` を使うのはこれが初めて
     - → **済(2026-12-14)**: 通常ビルドの _dqr は LD_Qsto(日積算の蓄熱量)が、室温が日の始めと終わりで設定値 20℃/27℃ に張り付く日に相殺の残差(|値| < 1e-13。C `-8.882e-16`、Go `2.398e-14` など 86 日分)になる(下の 4〜5 の two_room_vent と同じ現象。`-tags cmath` では一致するので移植の不一致ではない)。許可リストに区分 `catCancelResidual`(相殺の残差: C・Go とも数値で |値| < 1e-12、字句が違う。他の区分が優先)を足し、main・annual_test の _dqr に各1エントリ(86 字句)を登録した。既存の許可ファイルの区分の内訳は変わらない(新区分は従来「区分に当てはまらない差」だった字句だけを拾う)。`EESLISM_COMPARISON_ALL=1` の通常ビルドの `TestComparisonBytes` は PASS
     - C版も Go 版も「収束しませんでした。 MAX=100」を 74 回出す(同じ回数。標準出力の allowlist に登録済みの通知)。温度と湿度の両方を LOAD している LD・MB は、`hcldschd` の制約(下記)で湿度の LOAD が効かない(入力はそのまま)
   - 許可リストは libm の `catPeakTime` だけを足した(fan、radiant_floor・radiant_floor_debug)
7. ~~蓄熱槽のバッチ運転、内蔵熱交の指定、OMVAV の絞り~~ → **済(2026-12-14)**。追加したケース(すべて L2_equipment。C とバイト一致、許可リスト追加なし):
   - `stank_batch`: `-Tinit (E E E 40 40)`、`Tank[B]/FillSch`(F/D)。1時に空の3層へ給水して 22.8℃、7時・19時に全層排水、8時・20時に再給水
   - `stank_ihex`(main `C:5_eff=0.6`、変種 `stank_ihex_ka_test`: `C:5_KA=100`、`stank_ihex_gxr_test`: `gxr=0.2`)。内蔵熱交の効率は 0.60 と 1-exp(-KA/cG)=0.379 を毎時値で確認
   - `omvav_throttle`: omvav の設定値を 20℃にし、FAN を変風量(type=Vr)にした。7日間で Gmin 21時刻、Gmax 17時刻、中間の風量 約30時刻。反復が Gmax まで収束しない時刻が2回あり、C版と同じ「風量が収束しませんでした。 G=0.297500」が出るので、stdout の allowlist(`stdout_guard_test.go`)にこの通知を加えた
   - 作業で見つかった Go 版の不具合(修正済み): 蓄熱槽の `Batchcon` が切替スケジュールの値のコピーで(C はポインタ)、バッチ給水・排水が一度も起きなかった。`OMflowcalc` が棟温度・風量・反復回数を `:=` で宣言し直していて、風量が常に Gmin だった
8. 機器の細かなオプション(`hex_ka`、`pv_install_bc`、`pump_variable`、`evac_laminar`、`desiccant_env`)
9. GDAT の計算モードと出力オプション(`gdat_periodic`、`gdat_options`)
10. PCM の残りの物性モデル(`Ctype=1`、`conducttable`、`table=h`、`minTempChange`)

1〜3 の作業で分かった C版の問題とモデルの制約(入力で避けた。Go 版の不具合ではない):
- HCLD に出口湿度だけの LOAD を掛けて `chmode=COOL` にすると、温度側の Qs が +0 付近の時刻に `chswreset` が NULL の `emonitr` を参照して C版が SEGV する(Go 版は入力エラーとして止まる)。`hcld_latent_xonly_test` は chmode を指定しない
- C版 `hcldschd` は温度の LOAD(loadt)があると湿度の LOAD(loadx)を見ない(`else if`)。温度と湿度の両方を LOAD すると湿度の指定は効かない
- RMAC の冷房能力 `Qc`・`Qcmax` は負で与えないと `rc`・`Ec` が未設定のまま計算される。既存の `rmac` ケース(main と2変種)は正で与えていて、冷房の全時刻が能力不足・COP が nan の基準値になっていた → **入力を負に直して基準値を作り直した(2026-12-14)**。rmac_test・rmac_xout_test とも全 48 時刻で Qfusoku=0、COP 1.37〜1.44。rmac_heating_test は暖房だけなので基準値は変わらない。rmac_xout_test は上の `hcldschd` の制約で rmac_test と同じ運転になる(入力にコメントした)
- 水の閉ループに温度を決める要素が無くなると(熱源が能力上限に張り付く、止まる)Syseqv が特異行列で止まる(C・Go とも)。`vwv_hcldw_test` が止まるのもこれ。ボイラ単独の閉ループ `> Boiler >` で blwQmin=OFF が働いた時刻も同じ
- 熱源の LOAD と VWV の LOAD を同じ水の閉ループに置くと、条件によっては熱源が能力上限に張り付いて水温が発散する解に落ちる(C・Go とも)。`vwv_hcc_modulating`・`vwv_panel` はその解に入らない条件を選んだ
- ボイラの Qmin 判定(OFF・ON とも)が働く時刻は再設定が反復ごとに起きて収束せず、「収束しませんでした。 MAX=5」が出る(C・Go とも同じ出力)

4〜5 の作業で分かった C版の問題とモデルの制約(入力で避けた。Go 版の不具合ではない):
- EXSRF の `alo=Calc` は、全体・面ごととも C版 Exsfdata が alotype を 'V' にするだけで、Htrcf は alotype を読まない。熱伝達率は既定値(23、または先に書いた全体指定)のまま(外しても出力は同じ)。面ごとの `alo=Calc` は全体指定のスケジュールを引き継ぐ
- EXSRF の全体設定は、外表面名の位置に `alo=`・`r=` を書いた行で、定義した時点の既定値が外表面に入る(順序に意味がある)。1行に `r=0.2 alo=25 ;` のように2つ書くと、C版は2つ目を `Exs[-1]`(外表面配列の前)に書き込む(コードを読んで確認。範囲外の書き込み)。Go 版は両方を全体設定として読む
- 室の LOAD を `-e HCLD` で給気に負わせると、室自身の負荷 `rmld->Qs` は給気を差し引いてほぼ 0 になるので、`rmloadreset` の符号反転は起きない(反転は HCLD の chmode で `chswreset` が受け持つ)。`contl_logic` は室自身の `LOAD:C`/`LOAD:H` で反転を通した
- 室間の壁を `-i Partition 12.0 RoomN ;` のように書くと C版が SEGV する(Go 版は `<Roomdata> ... Undefined in <WALL>` の入力エラーで止まる)。`two_room_vent` は室間の壁を置かない
- 日積算でちょうど 0 になる量(室温が日の始めと終わりで同じ設定値のときの RoomB の Qsto)は、相殺の残差が libm の最下位ビットで変わる(C `-7.105e-15`、Go `0`。`-tags cmath` では一致)。当時は許可リストのどの区分にも当てはまらなかったので、`two_room_vent` は夜を自然室温にして避けた(その後、区分 `catCancelResidual` を足した)

6〜7 の作業で分かった C版の問題とモデルの制約(入力で避けた):
- QMEAS の `[H]`・`[C]` は直前の機器の出口温度を測る。経路の先頭に置くと2番目の機器の入口温度になり、最後の機器の後に置くと C版 `Qmeaselm` が `pelm[N]` を範囲外参照して SEGV する(Go 版は panic)
- 面が1つだけの室は室温が nan になる(C・Go とも)
- マニュアルどおりバッチ運転の経路に流量を与えないと、`pflowstrct` が流量未知の末端経路に数え、Pflow が「流量が未設定の末端経路があります」で止まる(パッチ前の C版は NULL 参照)。`stank_batch` は流量を与えた(出力の G にだけ出る)
- C版 `Stankene` の給水は全流入系統の `*batchcon[j]` を読むが、バッチ経路以外の系統は未初期化のポインタ(UB)。`stank_batch` は流入を1系統にした
- STANK の `gxr=` は、C版 `Stankdata` が項目ごとに 0 に戻すので `-S ... *` の後に書く必要がある(Go 版も同じ)。内蔵熱交の項目名は `_eff=`・`_KA=`(値の位置が固定のため `_e=` と書くと読み違える)
- FLI の `t=Twsup` は組み込みの給水温度を読む(同名の `%s -v Twsup` は効かない)

残っている Go の `%g`(C の `%g` は有効数字6桁、Go は最短表記): `.es` に出るものは無い。`blrmdata.go` の `PVcap=%g`(C も `%g`。標準出力の警告で、どのケースも通らないので未修正)。`blrmdata.go` の `Eo=%g` と `blinit.go` の `%s %s-%g` は Go 独自の入力エラーのメッセージ。

テストの仕組みで残っていること:
- `TestCoverage_Quick` と `coverage_vptr_test.go` も手書きの一覧のまま(Quick は存在しない入力を指して SKIP する)。
- `TestComparisonBaselineIntegrity` は c_output が1件も無い環境(新しい clone)では全ケースが FAIL する(以前からの挙動。全消失を検知するための意図的なもの)。→ 前提が変わった: a769590 で `c_output/*.es` を追跡するようにしたので、新しい clone にも基準値がある。git 管理外の年間計算2件は `untrackedBaselines` に登録し、c_output が無くても FAIL にしない。
- ~~`CLAUDE.md` の「`comparison_test.go` が C 版出力と Go 版出力を数値比較する」という説明は古い(今は `TestComparisonBytes`)。~~ → **済**(74ee887 で `CLAUDE.md` を `TestComparisonBytes` に合わせて更新)。

---

## 監査の記録

- 対象: ブランチ `refactor/data-structures`、HEAD `14bc903`
- 実施日: 2026-12-14。監査は読み取りのみで行い、カバレッジ計測はリポジトリの一時コピーで行った
- 生データ(カバレッジプロファイル、未実行ブロックの一覧、入力機能マトリクスの TSV/JSON、c_output・保存済み go_output・snapshot baseline のバイト比較表、機器出力の自明判定、およびそれらを作った使い捨てのスクリプト `matrix.py`・`strict.py`・`outcov2.py`)は一時ディレクトリに置いただけで、**リポジトリには残していない**。本文中で `matrix.py`・`strict.tsv` などと書いているのはそれらを指す。必要な結論は本文と付録に転記した
  - バイト比較(`strict.tsv` 相当)は `TestComparisonBytes` が、機器出力の自明判定(`outcov2.py` 相当)は `TestComparisonBaselineNonTrivial` が、それぞれテストとして常に再現する(冒頭の「対応状況」参照)

---

## 0. 結論の要約

| 指標 | 値 |
|---|---|
| 比較ケースの入力 `.txt` | 116件。うち `pcm_spc_table.txt` は入力ではなくデータ表なので、実質115件 |
| c_output を比較に使える入力 | 114件。`vwv_hcldw_test`(C版が exit 15)と `pcm_spc_table` を除く |
| **現 HEAD の Go 出力と c_output の .es がバイト一致** | **114件中101件は全ファイルが一致**。ファイル単位では2166件中2119件(97.8%) |
| 一致しない13件の内容 | 最大値・最小値が同値で並んだときの時刻の選び方と、`0`/`-0` の符号だけの差(12件)。もう1件は simple_cooling の 0 バイト基準値 |
| snapshot check(HEAD と baseline@9197421) | 116件・3283ファイルがすべてバイト一致(今回実行した) |
| 比較ケースだけで測った文のカバレッジ | **70.2%**。mc* 89.7% / bl* 82.1% / e* 76.1% / u_* 65.8% |
| 入力機能のうち、どのケースも使っていないもの | 約100項目(1章) |

**要点**: 数値の一致度は、許容誤差 0.1% という表向きの基準よりずっと高い。現状は「C とバイト一致」している。弱点は網羅性にある。機器のオプションや制御の分岐の多くが、1件も入力に現れない。現れていても、出力が定数やゼロのままのケースがある。後者は「C と Go が同じ自明な値を出した」ことしか確かめていない。

Hcldene の不具合と同じ種類の穴(既定値の分岐や、片方のモードでしか通らない分岐)が残っている具体的な場所は、6章に順位を付けて挙げた。

---

## 1. 入力機能マトリクス

方法: `open_eeslism/Source` の各パーサにある文字列リテラルを抜き出し、入力の書式を確かめた。対象は `eeinput_s.c`、`eecmpdat_s.c`、`mceqcadat.c`、各 `mc*.c` の `*dat` と `*int`、`eepathdat.c`、`escntldat.c`、`blrmdata.c`、`blinit.c`、`blpcm.c`、`eegndata.c`、`DATAIN.c`、`COORDNT.c` など。そのうえで、116入力からコメント(`!` 以降)を除いた本文をセクションごとに分け、正規表現で照合した(`matrix.py`。リポジトリには残していない)。
EQPCAT のオプションは、その機器種別の文に限って照合した。照合は正規表現による近似なので、書式の揺れで取りこぼしている可能性がある。ただし0件の項目は、主要なものを目視でも確かめた。

### 1.1 使用ケースが0件の項目(抜粋。全体は 1.3 の表を参照)

| 区分 | どのケースも使っていない項目 |
|---|---|
| セクション | `SCHNM`(%sn は annual_test の1件だけ)、`RAICH` |
| GDAT | `-intgtsupw`、`out=`、`Stime=`、`RepeatDays=`、`-periodic`(周期定常計算)、PRINT の `*rev` `*log` `*debug` |
| BOI | `-U`(容量無制限)、`p=`(補機動力)、`en=`、**`Qmin=` と `blwQmin=ON/OFF`(最小出力の制御)**、`Ph=` |
| REFA | `-U`、`p=` |
| HEX | `KA=`(eff 指定しか使われていない) |
| PV | EQPCAT の `PVcap=` と `Area=`(SYSCMP 側には1件ある)、`InstallType=B`、`InstallType=C` |
| STANK | `gxr=`、内蔵熱交の `_e=`(温度効率)と `_K=`(KA)、**バッチ運転(SYSPTH の `Tank[C]/sw`、`-Tinit` の `E` = 空槽)** |
| PUMP/FAN | PUMP の `type=V`(変流量)とその他の種別、FAN の `type=P`/`V`、FAN の `qef=` |
| VAV/VWV | `dTset=`。VWV の 'h' モードと 'f' モードには、`dTset` を必要とする分岐がある |
| OMVAV/OAVAV | `OAVAV` 種別そのもの |
| SYSCMP | `-type GLD`、`-in`/`-out`、`-roomheff`、`-pfloor`、`-S`(SYSCMP 側) |
| CONTL | `LOAD:C`、**`AND`/`OR`**、比較演算子 **`!=` `<=` `>=`**、キー `_xr` `_Tdp` `_PMV` `_Q` `_Twout`、**気象キー(`Ta` `xa` `RHa` `ha` `Ihol` `Idre` `Idf` `Iw` `Twsup` `Taout`)を条件式に使う例** |
| ROOM | `*sfe` `*shd`、`alr=`、`Hcap`/`MCAP`/`CM`(室の熱容量)、`fsolm`、`flrsr`、`rsrnx`、`Fij`、`OTc`、`Ndiv=`、`PVcap=`(PV 壁)、`IwhN10toA15`、`Mxcap`、`e=`、壁種別 `-r` `-d` |
| WALL/WINDOW | `ali=`/`alo=`/`as=` の個別指定、`-RStrans`、`Cidtype` |
| VENT | **室間換気(`VENT` 内の `室1 - 室2 v=設定値名 ;` 形式)**、`RAICH` |
| APPL | `AE` `AG`(機器の電力・ガス) |
| EXSRF | `alo=Calc`(風速から求める外表面熱伝達率。`alov` は 0%) |
| PCM | `Ctype=1`、`conducttable`、`minTempChange`、エンタルピ表 `table=h` |
| スケジュール | `SSN`/`WKD` 形式の定義(`-ssn`/`-wkd` は annual_test の1件だけ) |

### 1.2 使用ケースが1〜2件しかない重要項目(1件が壊れると穴になる)

`HCLD`(hcld_simple と annual の2件)、`HCLDW`(vwv_hcldw の1件で、C がクラッシュするため実質0件)、`-type V` の1件、`BA`/`CA` の空気分岐(annual の1件)、`HEX` の1件、`ACOL` の1件、`PV` の1件、`OMVAV` の2件(omvav と、比較テストに配線されていない solar_wall)、`DESICCANT` の2件、`EVPCOOLING` の2件、`-control`/`-monitor`/`-PCMweight` の各1〜2件、`_Tot` の1件、`_G` の1件、`==` の2件、`VCFILE` の1件、`DIVID` の1件、`SHDSCHTB`/`TREE`/`POLYGON` の各2件、RESI `comfrt`/`*pmv` の1件、`*helm` の1件、`*q` `*p` の1〜2件、PCM `Ctype=2..7` の各1件。

### 1.3 全項目の表

(後半の付録 A に、`matrix.tsv` を整形した表を載せた)

---

## 2. 出力カバレッジ(機器ごとに、出力が自明でないか)

方法: `eeslism.ReadES` を使い、全 c_output の `_sc`(毎時)、`_dc`(日別)、`_mc`(月別)を読んだ。`-cat` の要素名と前方一致する欄を集め、次のように判定した。
- 熱量・エネルギーの欄(型 q/Q/e/E)に 0 でない値が1つでもあれば **NZ**
- 熱量の欄がすべて 0 なら **ZERO**
- 熱量の欄がなく、値が時間で変わるなら **VAR**、変わらなければ **CONST**

| 種別 | 出現する c_output 数 | 毎時・日別・月別のすべてで NZ | 指摘 |
|---|---|---|---|
| BOI | 69 | 36 | 外皮ケースの約30件はダミーのボイラで、常に 0。実質的な検証は boiler_heating 系、storage_tank、pump_pipe、valv 系など。**最小出力の分岐(Qmin)と過負荷の分岐(maxcapreset)の結果は1件も出ていない** |
| COL/ACOL | 6 | 6 | 良好 |
| HCC | 10 | 9 | qmeas_air_test は全時刻 0(系統が一度も ON にならない) |
| HCLD/RMAC/RMACD | 12 | 10 | annual_test の HCLD 4台は全時刻 0(standard_house main と annual_test 変種の両方)。→ 2026-12-14 に入力を直して運転させた(冒頭 B の 6) |
| HEX | 1 | 1(目視で NZ。欄名 `HeatExchanger:c_` のため自動判定から漏れた) | ケースは1件、eff 指定だけ |
| PIPE/DUCT | 14 | 9 | **duct と fan の各ケースで DUCT の Q は全時刻 0**。solar_pump_test は全要素 0 |
| PUMP/FAN | 44 | 6 | **毎時の E が 0 または -0 のケースが大半**。fan_test は日積算の E が負(-24 Wh)という不自然な値で、C と Go がそのまま一致している。ファンの動力はほぼ検証されていない。有意な値が出るのは pump_pipe 系と solar_wall だけ |
| PV | 1 | 1 | 1件だけ |
| QMEAS | 3 | **0** | **3件とも Qt=0**。qmeas_test は Th と Tc が常に等しく、qmeas_air_test は系統が常に OFF、qmeas_air_simple はファンだけ |
| RPNL | 16 | 12 | **radiant_ceiling と radiant_ceiling_cooling のパネルの Q は全時刻 0**(冷房パネルを一度も検証していない)。radiant_floor/variants の radiant_floor と radiant_floor_debug も 0 |
| STANK | 4 | 4(目視。要素名 `Tank:2CD` と欄名 `Tank:C_` が食い違うため自動判定から漏れた) | Ts と Qls は変化する。バッチ運転は未検証 |
| STHEAT | 5 | 5 | 良好 |
| THEX | 6 | 6 | 良好 |
| DESICCANT/EVPCOOLING | 3+3 | 毎時と月別は NZ | **C版の `_dc` は宣言 68〜80 欄に対して値の数が合わない**ため ReadES では読めない。比較テストは位置で照合するので、値を見ているかどうかが曖昧 |
| VAV/VWV | 11 | 熱量欄なし。**風量 G は vav/ の全変種と vwv/ で 0.01(Gmin)に固定** | 変化するのは vav_cooling と vav_annual_test の2件だけ。**VWV の風量計算(FNVWVG の反復)は実質未検証** |
| OMVAV | (_sc には出ない) | – | `OMflowcalc` の反復ループは未実行(3.3節) |
| VALV/TVALV/FLI/B/C | (_sc には出ない) | – | 経路を通じた間接的な検証だけ |

空の基準値: `vav_cooling/variants/simple_cooling_test` は c_output の .es 19件中18件が 0 バイト(既知・登録済み)。そのほか、`-cat` が空の .es は PCM 系と minimal_collector にある。これは機器や室が無い構成なので妥当である。メモリにある、C版パーサの取りこぼしによる「退化した基準値」は、今回は見つからなかった。

---

## 3. コードカバレッジ(比較ケースだけを実行)

方法: リポジトリを一時ディレクトリにコピーし、既存の `*_test.go` を除いた。116入力すべてを各ケースのディレクトリで `EntryWithOptions` に通すテストを1本だけ置き、`go test -coverprofile` で測った。結果は 70.2%。

- 既存の `TestCoverage_AllComparisonCases` は入力の一覧をハードコードしている。そのため、存在しない5件を指している(`L1_basic/control_variations` など。SKIP になる)。逆に、実在する22件を含んでいない(boiler_heating.txt、*_shared_cat 系、vwv_test2/3、radiant_floor の変種8件、radiant_ceiling_cooling など)。
- 単体テストまで含めた全体のカバレッジは、メモリによると 82〜83%(2026-07時点)。比較ケースだけの 70% との差は、単体テストだけが通している経路にあたる。そうした経路は C 出力との突き合わせを受けていない。
- **C の構造に対応して移植したパーサ群は、本番の経路から外れている**。`Compodata`、`Pathdata`、`Contrldata`、`Eqcadata`、`Roomdata`、`Walldata`、`Gdata`、`Schdata`、`Eeinput`、`Vcfdata`、`Ventdata` などがそれで、比較実行では 0% だった。いまは `dto_*`、`parse*`、`build*` が本番の経路で、旧パーサは `dto_*_test.go` の中で「テキスト経路と DTO 経路が同じ構造体を作るか」の照合に使われているだけである。したがって、各パーサの C との対応は入力ケースを通してしか確かめられない。1章で0件の項目は、パース結果すら一度も検証されていない。

### 3.1 ファイル別(mc*、e*、bl*、u_*。昇順)

付録 B を参照。0% のファイルは `eecpprint`、`eepthene`(C でもコメントアウトされている)、`esread`(Go 独自)、`evcwdfl`、`mcxprmcs`(出力)。主なファイルの値は次のとおり。

- 機器: `mcomvav` 70.4%、`mcvav` 77.5%、`mcboiler` 83.0%、`mcpv` 83.0%、`mcstank` 85.5%、`mchexchgr` 86.2%、`mcqmeas` 86.3%
- 室と換気: `blrmvent` 51.1%、`blroomvptr` 48.6%、`blpvsystem` 48.4%
- 制御・経路: `escntlsch_s` 66.1%、`eepathdat` 64.3%、`eepflow` 71.9%、`eesyseqv` 73.8%

### 3.2 関数別(60% 未満。出力系と旧パーサを除く)

付録 C を参照。機器と制御の主なものは次のとおり。

| 関数 | % | 意味 |
|---|---|---|
| `escntlsch_s.go: lpathschbat` | 0 | 蓄熱槽のバッチ運転(充填・排出)の全体 |
| `escntlsch_s.go: rmloadreset` | 28.6 | 室負荷制御で負荷の符号が反転したときの再計算 |
| `mcvav.go: FNVWVG` | 55 | VWV の風量の二分法。反復の本体は未実行 |
| `mcvav.go: vavswptr` | 50 | `_control` などの制御ポインタ |
| `mchcload.go: hcldschd` | 50 | 絶対湿度による LOAD 制御(Loadx)と、設定値 OFF の分岐 |
| `mchcload.go: chhcldswreset` | 0 | C でもコメントアウトされている(移植は正しい) |
| `blroomvptr.go: roomldschd` | 50 | **室の湿度負荷制御('r' 相対湿度、'd' 露点、'x' 絶対湿度)** |
| `blroomvptr.go: roomldptr` | 52 | `Room_Tdp`、`Room_xr`、表面温度キー |
| `blrmvent.go: buildVent / Aichschdlr` | 47 / 37.5 | **室間換気** |
| `blroomene.go: Roomload` | 51 | 室間換気、隣室、パネルの各項からなる負荷の合計 |
| `blroom.go: FunCoeff` | 43.8 | 室の熱容量(CM、MCAP、家具 PCM) |
| `escntldat.go: buildContlCond / resolveContlLoad` | 53.6 / 46.7 | AND/OR、`>=` `<=` `!=`、LOAD:C |
| `blpvsystem.go: FNTPV / CalcPowerOutput` | 0 / 33 | PV 壁 |
| `blpcm.go: FNPCMstate_table` | 54.5 | PCM 表の分割積分 |
| `bltcomfrt.go: Fotf / Rmotset` | 48 / 57 | 作用温度・PMV 設定の一部 |
| `u_psy.go: FNDbxr`、`FNDbxw`、`FNDbrw`、`FNDbrp`、`FNXth`、`FNWbtx`、`FNPo` | 0 | 湿り空気の補助関数(1件も呼ばれていない) |

### 3.3 機器・制御コードの主な未実行分岐(エラー経路と出力経路を除く。未実行ブロックの一覧から抜粋)

- **mcboiler `Boiene`**: `Qmin > 0 && Qcheck < Qmin` の分岐(belowmin が OFF の場合と ON の場合)。`Boidata` と `buildBoiCat` の `-U`、`p`、`en`、`blwQmin`、`Qmin`、`Ph`。`Boicfv` の一部の else 分岐
- **mcrefas**: `-U`、`p=`、`Refaene` の reset 分岐、`refa.Room != nil`(室内に設置した場合)、`refaldschd` の else 分岐
- **mchcload**: `Hcldcfv` の HCLDW 水側の係数(Type 'W' の分岐すべて)、`Hcldene` の潜熱 LOAD(`elo.Control==ON_SW && Sysld` で x 側を使う分岐)、RMAC 冷房で `Qcmax < Qt` になる過負荷の分岐、`rmacdat` の `Qc < 0` 補正
- **mcvav**: `VAVene` の Mon 'f'(放射パネル連動の VWV)、`Chmode == COOLING_SW` で dTset の符号を反転する分岐、`VWVint` の Rdpnl 連動、`FNVWVG` の反復の本体、`FNFd`(0%)
- **mcomvav `OMflowcalc`**: `Tcoutmax > Tcoutset` から先の反復ループ全体。つまり OMVAV が実際に風量を絞る計算は1回も実行されていない
- **mcqmeas `Qmeaselm`**: `PlistTh.Plistx` と `PlistTc.Plistx` が非 nil の場合、`Pelm.Out` が nil の場合の分岐。`Qmeasene` の `Plistxc`(湿度側)
- **mcstank**: `gxr`、`Stankmemloc` の `_e`/`_K` 内蔵熱交、`Stankint` の空槽 `E`、`Stankcfv`/`Stankene` のバッチ分岐、`stofc` の `Jin > Jcout` の分岐
- **mchexchgr**: KA 指定(`Etype=='k'`)の経路全体
- **mchccoil**: `Hccdwreset` の湿りから乾きへの切替(`Wet=='d' && Twin < Tdp`)、`FNhccet` の境界処理
- **mcpv**: InstallType B/C、PVcap/Area を EQPCAT で指定した場合
- **mcevcooling `EvacNu`**: 層流域(Re ≤ 2000)
- **mcdesiccant**: `-env` 指定(Envname)
- **eepflow `Pflow`**: `Valv.MGo <= 0`、`Valv.Count > 0`、`Plist.Rate`、`Plist.Go` の各分岐
- **escntlsch_s `contrlif`**: 演算子 E/L/G/N の大半、`LOCAL_CPTYPE`、AndCif/AndAndCif/OrCif
- **escntllb_s `kynameptr`**: `RHa`、`ha`、`Ihol`、`Idre`、`Idf`、`RDPANEL_TYPE`
- **blrmvent / blroomene / blhelmlib**: `achr`(室間換気)を含む項すべて。`Roomload` の `trnx`(隣室)、`rmpnl` の和
- **blroomvptr `roomldschd`**: 湿度の LOAD 制御('r'/'d'/'x')
- **blhcflib**: `alov`(`alo=Calc`)、`alirsch`。`Radshfc` の `fsolm`
- **blsolarwall**: `A3` 種別、`FNKc` の else 分岐、`Ru < 0`
- **blpcm**: `Ctype=1`、エンタルピ表 `h`、`conducttable`、`minTempChange`
- **eebslib**: `alo=` をスケジュール名で指定した場合、`AloSpecCalc`

---

## 4. 比較の厳しさ

### 4.1 TestComparison(`eeslism/comparison_test.go`)の実際の判定

コードを読んで分かったこと。

1. **今のコードを検証していない**。`TestComparison_*` は、保存済みの `go_output`(2026-08-13 生成)と `c_output` を静的に比べるだけである。今の Go を実行して C と比べるのは `TestSimulation_*` だけで、対象は simple_room_full、pump_pipe、valv、storage_tank、solar_collector、radiant_floor の6系統。今のコードは、snapshot.sh による Go の過去出力とのバイト比較で守られている。つまり「C → 古い go_output →(許容誤差)… / 今の Go →(バイト)baseline」という二段構えで、**今の Go と C を直接突き合わせる自動テストは6系統以外に無い**。
   - 保存済み go_output は今の出力と表題行などで食い違っている(例: `-t L1-02 Simple Room ...` の空白の詰め方)。今回の測定では、多くのケースで go_output と c_output が一致するのは 19ファイル中2件だけだった。一方、今の Go と c_output は19件すべてがバイト一致した。
2. **失敗とみなす閾値は実質 1% で、0.1% ではない**。相対誤差が 0.1% 未満なら WithinTol、1% 未満なら Warning(失敗にならない)、1% 以上で Failure になる。
3. **|C の値| ≤ 1.0 の値は、どれだけ違っても失敗にならない**(`NearZeroThreshold=1.0` の値は警告止まり)。流量 G(0.01〜0.3 kg/s)、絶対湿度 x(0.005 前後)、効率、端数の熱量がすべてこれにあたる。**流量と湿度の移植誤りは TestComparison では検出できない**。
4. 温度の絶対誤差 0.1℃(`TempAbsTol`)は統計に数えられるだけで、失敗の判定には使われていない。
5. 数値でない字句は比べていない。制御状態を示す `-`/`x`/`F`/`W`/`O` などの記号がこれにあたる。ON/OFF の判定が食い違っても見えない。
6. 行数や字句数が食い違っても、短い方に合わせて黙って比べる。go 側に無いファイルもスキップする。ヘッダ(`-cat` を含む)は比べない。
7. 数字で始まる3字句以下の行は日付行とみなしてスキップする。このため、3層以下の蓄熱槽の温度行のような行も比べられない。
8. **solar_wall は比較テストに配線されていない**。`comparison_test.go:1287` の NOTE には「温度が最大28℃乖離」とある。しかし**今の HEAD では c_output と main・変種の19ファイルすべてがバイト一致**していた。NOTE が古いまま残っていて、OMVAV、FAN、PV 壁の唯一の実質的なケースが安全網から外れている。

### 4.2 実際の一致度(今回の実測)

`tests/comparison/snapshot.sh check` を実行した結果: OK。116件、3283ファイルがすべてバイト一致した(baseline は 9197421。HEAD との間に10コミットあるが出力は不変)。
baseline と c_output の .es をバイト比較した結果(`strict.tsv`。リポジトリには残していない)は次のとおり。

- **比較できる114入力のうち101件は、すべての .es がバイト一致**(2166ファイル中2119ファイル)
- 差がある入力と差の性質(いずれも最大値・最小値の時刻のタイブレークと ±0 の符号だけで、物理量に差はない)
  - air_collector_test(_dc、_mc、_sc で計8行)、evpcooling_test(_dr 1行)
  - **hcld_simple_test(_rm 15行、_dr 3行、_mr 1行。`0.00` と `-0.00`、同値ピークの時刻)**
  - omvav_test(2行)、pipe_room_test(3行)、solar_collector_test(1行)
  - vav_cooling_test(11行)、radiant_floor_month、radiant_floor_simple、radiant_floor_test、radiant_simple(_dc と _mc のピーク時刻)
  - **vav_annual_test(_dc 131行、_dr 233行、_sc 96行など。同値ピークの時刻と -0.00)**
  - simple_cooling_test(C の基準値が 0 バイト)
- 同値ピークの時刻の差は、値の最下位ビットの差を示している。厳密にはバイト一致を壊すが、物理的な誤差ではない。

### 4.3 恒久 SKIP と既知の差(`comparison_baseline_guard_test.go` の knownBaselineAnomalies)

| ケース | 状態 |
|---|---|
| `L2_equipment/vwv/variants/vwv_hcldw_test` | C も Go も Syseqv の特異行列で exit 15 になり、基準値が無い。**HCLDW の唯一のケースが無効** |
| `L2_equipment/vav_cooling/variants/simple_cooling_test` | 流量が未設定のため exit 9。基準値は _bdh 以外が 0 バイト |
| `L3_system/pcm_wall/variants/pcm_spc_table` | 入力ではない(データ表) |
| solar_wall(登録簿にはなく、テスト関数が無い) | 配線されていない(4.1 の 8) |
| obs、polygon、sunbrk などに付いた「C版がクラッシュするため比較不可」のコメント | 古い。現在は c_output があり、比較もしている(`TestComparison_L2_Obs` など) |

付記: c_output はパッチを当てた C 版で生成されている(メモリ「C版パッチ管理」)。PCM の相変化域は C 側に UB がある(メモリ「FNPCMStateのUB」)。c_output と go_output は `.gitignore` の対象で、git の管理外である。

---

## 5. その他のテスト層

| 層 | 規模 | 比較ケースに無い点 |
|---|---|---|
| ファズ回帰(`entry_fuzz_regress*_test.go` 7ファイル) | `name:` 付きのケースが172件(a: 68、b: 26、c: 63、そのほか: 15)。依頼文にある約183件とは数え方が違う可能性がある | 壊れた入力が `*PanicError` にならず、C版どおりの `*ExitError` とエラーメッセージで終わることを確かめる。**数値は比べない**。シードは annual_house が106件と大半を占め、rmac 20件、boiler・collector・omvav・tree_polygon が数件ずつ。入力エラーの経路(C がクラッシュするケースを含む)は比較ケースより厚い |
| ファズのシード(`testdata/fuzzseeds`、20本) | 20 | 計算期間を1日に縮めた代表入力で、変異の起点になる。`FuzzEntry` の不変条件は「落ちない、期限内に返る」で、数値の正しさは見ない |
| `testdata/fuzz/FuzzEntryBuilding` | 2 | Building API のファズで見つかった再現入力 |
| Building テスト(`building_*_test.go`) | 16ファイル | (a) `building_minimal`、`building_hvac/{heat,cool,both}`、`building_geometry_example`、`building_system_example` は、git で管理された C 出力と**バイト比較**している(この6件だけは C との突き合わせが CI で確実に走る)。(b) `TestBuilding_LiftLowerDocumentAllCases` と `RoundTripOutputs` は、比較ケースの全入力について「テキスト → Building → テキスト」の往復と、計算結果の Go 同士での一致を見る(C は介さない)。(c) validate と format の単体テスト |
| 単体テスト(`*_test.go` 約90ファイル) | – | 関数単位。C 出力との突き合わせは無い。カバレッジを 70% から 82〜83% に押し上げている分はここにあたる |

---
## 6. 高リスクのギャップ(順位付け)と、追加する比較ケースの提案

順位は「移植の不具合を隠している見込み × 影響」で付けた。どの提案も、C版で c_output を生成し、**今の Go の出力とバイト一致するかを確かめる**ことを前提にしている。

### 1位: HCLD の潜熱・湿度制御、HCLDW(水側)、RMAC の冷房過負荷
- 根拠: Hcldene で既定の分岐の不具合が見つかったのと同じ関数群に、未実行の分岐が残っている。`Hcldene` の潜熱 LOAD、`hcldschd` の Loadx と設定値 OFF、`Hcldcfv` の Type 'W' 全体、RMAC の `Qcmax < Qt`。HCLDW の唯一のケース vwv_hcldw は、C が特異行列で落ちるため検証がゼロである。annual_test の HCLD 4台も全時刻 0 だった。
- 提案するケース
  - (a) `hcld_latent`: 単室に HCLD を置き、`LOAD -e H H_Tout=Tset H_xout=Xset` で温度と湿度の両方を制御する。冷房期を数日、`H_chmode=COOL`、`-wet` 付き。さらに、x だけを制御する変種(`LOAD -e H H_xout=...`)。
  - (b) `hcldw_boiler`: `BOI → HCLDW(-type HCLDW) → 戻り` の水の閉ループ。VWV は使わない。流量は `(0.05)` で固定し、暖房と冷房の2変種。HCLDW の水側の係数と Twin を検証する。
  - (c) `rmac_overload`: `-type RMAC` で Qcmax を小さくし(例: 1500)、内部発熱の大きい部屋で能力不足を起こす。

### 2位: VAV/VWV の風量制御が実質的に未検証
- 根拠: vav/ の全7変種と vwv/ の G が Gmin=0.01 に張り付いている。`FNVWVG` の反復、VWV の 'f' モード(パネル)と 'h' モード(HCLDW)、冷房時の dTset 符号反転、`dTset=` の指定が、いずれも未実行。流量は |値| ≤ 1 なので、4.1 の 3 によって TestComparison でも検出できない。
- 提案するケース
  - (a) `vav_modulating`: 室の発熱が時間で大きく変わる(APPL のスケジュールで 0〜3 kW)。`VAV Gmin=0.02 Gmax=0.5`、`LOAD:H -e VAV Room_Tr=22`。G が Gmin と Gmax の間で動くことを、c_output で事前に確かめる。
  - (b) `vwv_hcc_modulating`: `VWV ... dTset=5` を `-hcc Coil` に連動させる。冷水コイルで、負荷が変動する冷房期を使う(FNVWVG の反復と、冷房時の符号反転を通す)。
  - (c) `vwv_panel`: VWV を床暖房パネル(`<P>` 壁)に連動させる(Mon 'f')。

### 3位: ボイラ・熱源の容量オプション(最小出力、無制限、補機)
- 根拠: `Boiene` の最小出力の分岐(belowmin OFF/ON)と、`-U`、`p=`、`en=`、`Ph=` が1件も無い。69件のボイラは、どれも `Qo=` と `eff=` しか指定していない。REFA の `-U`、`p=` も同様。
- 提案するケース: `boiler_qmin`。`BOI b Qo=5000 Qmin=1500 blwQmin=OFF eff=0.85 p=60 en=G` で、負荷が Qmin を下回る時間帯を作る(暖房の立ち上がり後の小さい負荷)。変種として `blwQmin=ON`、`-U`(Qo を省略)、REFA の `-U p=`。

### 4位: CONTL の条件式と LOAD の種類
- 根拠: `AND`/`OR`、`>=` `<=` `!=`、`LOAD:C`、気象キー(`Ta` `xa` `RHa` `Ihol` `Idre` …)を使う例が0件。`contrlif` の演算子の大半と `kynameptr` の気象キーが未実行。`rmloadreset` は 28.6%。制御状態の記号は TestComparison では比べない(4.1 の 5)。
- 提案するケース: `contl_logic`。単室と HCLD の構成で、CONTL に次を書く。
  - `if (Ta >= 25 AND Room_Tr > 26) ACPath=ON ;`
  - `if (Idre <= 50 OR xa != 0.0) ...`
  - `LOAD:C -e H Room_Tr=26 ;`
  - スケジュールの切替(`Path=Sch`)を混ぜ、春や秋の負荷符号が反転する期間を選ぶ(rmloadreset の分岐を通す)。

### 5位: 室の付加機能(室間換気、熱容量、湿度の負荷制御)
- 根拠: 室間換気(`VENT` の室間 `v=` 指定)が0件。`buildVent` のループ、`Aichschdlr`、`Roomload` と `helmq` の achr 項が未実行で、熱収支の項そのものが未検証になっている。室の熱容量(`Hcap`/`MCAP`/`CM`、`FunCoeff` 43.8%)、湿度の LOAD 制御(`Room_RH`/`Room_Tdp`/`Room_xr`。roomldschd の 'r'/'d'/'x')、`alo=Calc`、`fsolm`、`Fij`、`OTc` も0件。
- 提案するケース
  - (a) `two_room_vent`: 2室で `VENT` 内に `Room1 - Room2 v=VentSch ;`(区切りは空白で囲んだ `-`)、`Hcap=` 付き。
  - (b) `room_humidity_load`: HCLD に `LOAD -e H Room_xr=0.010`、変種として `Room_RH=50`、`Room_Tdp=12`。
  - (c) `exsrf_alo_calc`: `EXSRF alo=Calc`、`ROOM ... fsolm OTc ...`。

### 6位: 自明なまま通過しているケース(QMEAS、冷房パネル、ダクト、ファン、空気側の QMEAS)
- 根拠: QMEAS の3件は Qt が常に 0。radiant_ceiling(_cooling) のパネルは Q=0。duct、fan、solar_pump の各ケースは熱量が 0 か、負の微小値。いずれも C と Go が同じ「何もしない」出力を出して PASS している。
- 提案: ケースを新しく足すより、**既存入力を直す**のが早い。例えば qmeas_test は、QMEAS の H 端と C 端の温度が異なる配置にする(ボイラの出口とパネルの戻り)。qmeas_air_test は、系統が ON になる時間を作る。radiant_ceiling_cooling は、チラーの出口温度を室温より下げる設定にし、パネルの冷却を発生させる(例: `LOAD -e Chiller Chiller_Tout=16`、7〜8月)。fan_test は、`FAN type=C Wo=150 Go=0.3 qef=...` で動力を出す。
- 併せて、ケースの性質を機械的に点検する仕組みを入れるとよい。`TestComparisonBaselineIntegrity` に、「主対象の機器の熱量欄がすべて 0 の c_output」を Degraded として検知する条項を加える(本監査の `outcov2.py` 相当の処理)。→ `TestComparisonBaselineNonTrivial` として実装済み(冒頭の「対応状況」参照)。

### 7位: 蓄熱槽のバッチ運転、内蔵熱交の指定、OMVAV の絞り
- 根拠: `lpathschbat` が 0%、`TANK_EMPTY` と `BTFILL`/`BTDRAW` も未実行。内蔵熱交は `_d=` 形式しかなく、`_e=` と `_K=` が無い。`gxr=` も無い。`OMflowcalc` の反復ループが未実行で、OMVAV は solar_wall にしか実質的なケースが無く、solar_wall は配線されていない。
- 提案するケース
  - (a) `stank_batch`: `Tank -c t -Tinit (E E E 40 40)` と `SYSPTH > Tank[C]/FillSch ...`、FillSch は `F`/`D` を切り替えるスケジュール。
  - (b) `stank_ihex`: `-S N=5 C:1_e=0.6 D:5-1 *` の変種と `C:1_K=50` の変種。
  - (c) `omvav_throttle`: 屋根一体型集熱器で日射の強い日を選び、`OMVAV Gmax=0.5 Gmin=0.05` と `-control` で出口温度の設定値を下げて(例: 35℃)絞りを起こす。**solar_wall を TestComparison に配線する**(コード変更は1関数。古い NOTE も削除する)。

### 8位: 機器の細かなオプション(HEX の KA、PV の設置形態、PUMP の変流量、DESI と EVAC の補助分岐)
- 提案するケース
  - `hex_ka`(`HEX h KA=500`)
  - `pv_install_bc`(`InstallType=B` と `C`、EQPCAT の `PVcap= Area=`)。PV 壁(`ROOM ... PVcap=`、`FNTPV`)も併せて
  - `pump_variable`(`PUMP p type=V ...`。`-c` 経由の変流量制御)
  - `evac_laminar`(風量を小さくして Re ≤ 2000 にする)
  - `desiccant_env`(`-env` の指定)
- いずれも hex、pv、pump_pipe、evpcooling、desiccant の各ディレクトリに変種として足せる。

### 9位: GDAT の計算モードと出力オプション
- 根拠: `-periodic`/`RepeatDays`(周期定常)、`Stime=`、`-intgtsupw`、`*log`、`*debug`、`*rev` が0件。radiant_floor_debug は名前に反して `*debug` を使っていない。
- 提案するケース: `gdat_periodic`(`RUN ... -periodic RepeatDays=5`)と `gdat_options`(`PRINT ... *rev *log *debug`、`FILE w=... -intgtsupw`)。*debug と *log は出力ファイルが増えるので、c_output の対象 .es も増える。

### 10位: PCM の残りの物性モデル
- `Ctype=1`、`conducttable`、エンタルピ表(`table=h`)、`minTempChange`。C 側の FNPCMState の UB があるので、相変化域を避けた温度帯で比べるか、Go の結果を正とする扱いを明記したうえで追加する。

### 横断的な提案(テストの仕組み)

1. **今の Go と c_output を直接バイト比較するテスト**を CI に足す。差の出る .es(本監査で見つかった13入力の約47ファイル)は、許可リストに理由付きで登録する。これで、snapshot の baseline が C から離れても検知できる。TestComparison の静的比較は保存済みの古い go_output に依存しているので、これに置き換えるか、少なくとも `TestSimulation_*` 方式に寄せる。
2. TestComparison を残すなら、次を直す。
   - `NearZeroThreshold` の値を警告止まりにするのをやめる(流量と湿度を検証するため)
   - 失敗の閾値を `Tolerance` にそろえる
   - 字句数と行数の不一致を失敗にする
   - 数値でない字句(制御記号)を比べる
3. `TestCoverage_AllComparisonCases` の入力一覧を glob で作る(今は5件が存在せず、22件が漏れている)。

---

## 付録 A: 入力機能マトリクス(全項目。matrix.py の照合結果)

#### SEC

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `SEC TITLE` | 115 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC GDAT` | 115 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC SCHTB` | 3 | simple_room_window_switch/simple_room_window_switch_test, hcld_simple/hcld_simple_test, standard_house/annual_test |
| `SEC SCHNM` | **0 (未使用)** |  |
| `SEC EXSRF` | 115 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC SUNBRK` | 3 | sunbrk/sunbrk_test, sunbrk_type_hl/sunbrk_type_hl_test, standard_house/annual_test |
| `SEC PCM` | 11 | stheat/stheat_pcm_test, pcm_wall/pcm_ctype3_test, pcm_wall/pcm_ctype4_test, pcm_wall/pcm_ctype5_test, pcm_wall/pcm_ctype6_test … |
| `SEC WALL` | 114 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC WINDOW` | 31 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC ROOM` | 114 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC RAICH` | **0 (未使用)** |  |
| `SEC VENT` | 16 | simple_room_natural_convection/simple_room_natural_convection_test, simple_room_vent/simple_room_vent_test, simple_room_vent_scheduled/simple_room_vent_scheduled_test, comfort/comfort_test, hcld_simple/hcld_simple_test … |
| `SEC RESI` | 2 | comfort/comfort_test, standard_house/annual_test |
| `SEC APPL` | 4 | simple_room_internal_heat/simple_room_internal_heat_test, hcld_simple/hcld_simple_test, vav/vav_test, standard_house/annual_test |
| `SEC VCFILE` | 1 | boiler_heating/vcfile_qo_test |
| `SEC EQPCAT` | 100 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC SYSCMP` | 115 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC SYSPTH` | 115 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SEC CONTL` | 97 | simple_room_schedule/simple_room_schedule_test, air_collector/air_collector_test, boiler_heating/boiler_heating, boiler_heating/boiler_shared_cat_test, boiler_heating/pathvptr_plist_test … |
| `SEC DIVID` | 1 | divid/divid_test |
| `SEC COORDNT` | 13 | coordnt/coordnt_test, coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni, coordnt_sblk/coordnt_sblk_test_hisasi, coordnt_sblk/coordnt_sblk_test_madohiyoke … |
| `SEC OBS` | 4 | obs/obs_test, obs_triangle/obs_triangle_test, polygon/polygon_test, polygon_rmp/polygon_rmp_test |
| `SEC TREE` | 2 | tree_shadow/tree_shadow_test, tree_shadow_seasonal/tree_shadow_seasonal_test |
| `SEC POLYGON` | 2 | polygon/polygon_test, polygon_rmp/polygon_rmp_test |
| `SEC SHDSCHTB` | 2 | tree_shadow/tree_shadow_test, tree_shadow_seasonal/tree_shadow_seasonal_test |
| `SEC WEEK` | 1 | standard_house/annual_test |
| `SEC %s (schedule shorthand)` | 75 | simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test, simple_room_vent_scheduled/simple_room_vent_scheduled_test … |
| `SEC %sn` | 1 | standard_house/annual_test |

#### GDAT

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `GDAT FILE w=` | 115 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `GDAT -skyrd` | 1 | standard_house/annual_test |
| `GDAT -intgtsupw` | **0 (未使用)** |  |
| `GDAT FILE out=` | **0 (未使用)** |  |
| `GDAT RUN dTime=` | 1 | standard_house/annual_test |
| `GDAT RUN Stime=` | **0 (未使用)** |  |
| `GDAT RUN MaxIterate=` | 1 | standard_house/annual_test |
| `GDAT RUN RepeatDays=` | **0 (未使用)** |  |
| `GDAT RUN -periodic` | **0 (未使用)** |  |
| `GDAT RUN (Tinit)` | 108 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `GDAT PRINT *wd` | 115 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `GDAT PRINT *rev` | **0 (未使用)** |  |
| `GDAT PRINT *pmv` | 1 | comfort/comfort_test |
| `GDAT PRINT *helm` | 1 | helm/helm_test |
| `GDAT PRINT *log` | **0 (未使用)** |  |
| `GDAT PRINT *debug` | **0 (未使用)** |  |

#### EQPCAT(種別)

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT HCC` | 9 | boiler_heating/boiler_shared_cat_test, boiler_heating/vcfile_qo_test, cooling_coil/hcc_ka_test, cooling_coil/hcc_test, cooling_coil/hcc_wet_test … |
| `EQPCAT BOI` | 68 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `EQPCAT COL` | 5 | solar_collector/collector_shared_cat_test, solar_collector/collector_with_room, solar_collector/collvptr_test, solar_collector/minimal_collector_test, solar_collector/solar_collector_test |
| `EQPCAT ACOL` | 1 | air_collector/air_collector_test |
| `EQPCAT PV` | 1 | pv/pv_test |
| `EQPCAT REFA` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT PIPE` | 10 | hex/hex_test, pump_pipe/pipe_load_test, pump_pipe/pipe_room_test, pump_pipe/pipevptr_test, pump_pipe/pump_pipe_test … |
| `EQPCAT DUCT` | 2 | duct/duct_test, fan/fan_test |
| `EQPCAT STANK` | 4 | storage_tank/stankvptr_test, storage_tank/storage_tank_coil_test, storage_tank/storage_tank_stratified_test, storage_tank/storage_tank_test |
| `EQPCAT HEX` | 1 | hex/hex_test |
| `EQPCAT PUMP` | 6 | pump_pipe/pipe_load_test, pump_pipe/pipe_room_test, pump_pipe/pipevptr_test, pump_pipe/pump_pipe_test, pump_pipe/solar_pump_test … |
| `EQPCAT FAN` | 31 | boiler_heating/boiler_shared_cat_test, boiler_heating/vcfile_qo_test, cooling_coil/hcc_ka_test, cooling_coil/hcc_test, cooling_coil/hcc_wet_test … |
| `EQPCAT VAV` | 4 | vav/vav_test, vav/vwv_test_vav, vav_cooling/vav_cooling_test, standard_house/vav_annual_test |
| `EQPCAT VWV` | 6 | vav/vwv_simple_test, vav/vwv_test, vav/vwv_test2, vav/vwv_test3, vwv/vwv_hcldw_test … |
| `EQPCAT OMVAV` | 2 | omvav/omvav_test, solar_wall/solar_wall_test |
| `EQPCAT OAVAV` | **0 (未使用)** |  |
| `EQPCAT STHEAT` | 4 | stheat/stheat_env_test, stheat/stheat_pcm_test, stheat/stheat_test, stheat/stheatvptr_test |
| `EQPCAT THEX` | 5 | thex/thex_sched_test, thex/thex_sensible_shared_cat_test, thex/thex_sensible_test, thex/thex_shared_cat_test, thex/thex_test |
| `EQPCAT DESICCANT` | 2 | desiccant/desiccant_test, desiccant/desivptr_test |
| `EQPCAT EVPCOOLING` | 2 | evpcooling/evpcooling_on_test, evpcooling/evpcooling_test |

#### EQPCAT BOI オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT BOI -U` | **0 (未使用)** |  |
| `EQPCAT BOI p=` | **0 (未使用)** |  |
| `EQPCAT BOI en=` | **0 (未使用)** |  |
| `EQPCAT BOI Qo=` | 68 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `EQPCAT BOI Qmin=` | **0 (未使用)** |  |
| `EQPCAT BOI blwQmin=` | **0 (未使用)** |  |
| `EQPCAT BOI eff=` | 9 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `EQPCAT BOI Ph=` | **0 (未使用)** |  |

#### EQPCAT REFA オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT REFA -U` | **0 (未使用)** |  |
| `EQPCAT REFA p=` | **0 (未使用)** |  |
| `EQPCAT REFA Qo=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA Go=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA Two=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA eo=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA Qex=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA Gex=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA Tex=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA eex=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |
| `EQPCAT REFA Ph=` | 4 | cooling_coil/hcc_test, heat_pump/heat_pump_test, heat_pump/refaswptr_test, heat_pump_cooling/heat_pump_cooling_test |

#### EQPCAT HCC オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT HCC et=` | 8 | boiler_heating/boiler_shared_cat_test, boiler_heating/vcfile_qo_test, cooling_coil/hcc_test, cooling_coil/hcc_wet_test, heat_pump/heat_pump_test … |
| `EQPCAT HCC eh=` | 2 | cooling_coil/hcc_test, cooling_coil/hcc_wet_test |
| `EQPCAT HCC KA=` | 2 | cooling_coil/hcc_ka_test, cooling_coil/hcc_test |

#### EQPCAT HEX オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT HEX eff=` | 1 | hex/hex_test |
| `EQPCAT HEX KA=` | **0 (未使用)** |  |

#### EQPCAT COL オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT COL b0=` | 5 | solar_collector/collector_shared_cat_test, solar_collector/collector_with_room, solar_collector/collvptr_test, solar_collector/minimal_collector_test, solar_collector/solar_collector_test |
| `EQPCAT COL b1=` | 5 | solar_collector/collector_shared_cat_test, solar_collector/collector_with_room, solar_collector/collvptr_test, solar_collector/minimal_collector_test, solar_collector/solar_collector_test |
| `EQPCAT COL Fd=` | 5 | solar_collector/collector_shared_cat_test, solar_collector/collector_with_room, solar_collector/collvptr_test, solar_collector/minimal_collector_test, solar_collector/solar_collector_test |
| `EQPCAT COL Ac=` | 5 | solar_collector/collector_shared_cat_test, solar_collector/collector_with_room, solar_collector/collvptr_test, solar_collector/minimal_collector_test, solar_collector/solar_collector_test |
| `EQPCAT COL Ag=` | 5 | solar_collector/collector_shared_cat_test, solar_collector/collector_with_room, solar_collector/collvptr_test, solar_collector/minimal_collector_test, solar_collector/solar_collector_test |

#### EQPCAT ACOL オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT ACOL b0=` | 1 | air_collector/air_collector_test |
| `EQPCAT ACOL Ac=` | 1 | air_collector/air_collector_test |

#### EQPCAT PV オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT PV PVcap=` | **0 (未使用)** |  |
| `EQPCAT PV Area=` | **0 (未使用)** |  |
| `EQPCAT PV InstallType=A` | 1 | pv/pv_test |
| `EQPCAT PV InstallType=B` | **0 (未使用)** |  |
| `EQPCAT PV InstallType=C` | **0 (未使用)** |  |
| `EQPCAT PV KHD` | 1 | pv/pv_test |
| `EQPCAT PV EffInv` | 1 | pv/pv_test |
| `EQPCAT PV apmax` | 1 | pv/pv_test |

#### EQPCAT PIPE オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT PIPE Ko=` | 10 | hex/hex_test, pump_pipe/pipe_load_test, pump_pipe/pipe_room_test, pump_pipe/pipevptr_test, pump_pipe/pump_pipe_test … |

#### EQPCAT DUCT オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT DUCT Ko=` | 2 | duct/duct_test, fan/fan_test |

#### EQPCAT STANK オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT STANK Vol=` | 4 | storage_tank/stankvptr_test, storage_tank/storage_tank_coil_test, storage_tank/storage_tank_stratified_test, storage_tank/storage_tank_test |
| `EQPCAT STANK KAside=` | 4 | storage_tank/stankvptr_test, storage_tank/storage_tank_coil_test, storage_tank/storage_tank_stratified_test, storage_tank/storage_tank_test |
| `EQPCAT STANK KAtop=` | 4 | storage_tank/stankvptr_test, storage_tank/storage_tank_coil_test, storage_tank/storage_tank_stratified_test, storage_tank/storage_tank_test |
| `EQPCAT STANK KAbtm=` | 4 | storage_tank/stankvptr_test, storage_tank/storage_tank_coil_test, storage_tank/storage_tank_stratified_test, storage_tank/storage_tank_test |
| `EQPCAT STANK gxr=` | **0 (未使用)** |  |
| `EQPCAT STANK N=` | 4 | storage_tank/stankvptr_test, storage_tank/storage_tank_coil_test, storage_tank/storage_tank_stratified_test, storage_tank/storage_tank_test |
| `EQPCAT STANK -S spec` | 4 | storage_tank/stankvptr_test, storage_tank/storage_tank_coil_test, storage_tank/storage_tank_stratified_test, storage_tank/storage_tank_test |
| `EQPCAT STANK internal hex _e=` | **0 (未使用)** |  |
| `EQPCAT STANK internal hex _K=` | **0 (未使用)** |  |
| `EQPCAT STANK internal hex _d= (calc)` | 1 | storage_tank/storage_tank_coil_test |

#### EQPCAT PUMP オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT PUMP type=C` | 4 | pump_pipe/pipe_load_test, pump_pipe/pipe_room_test, pump_pipe/pipevptr_test, pump_pipe/pump_pipe_test |
| `EQPCAT PUMP type=P` | 2 | pump_pipe/solar_pump_test, solar_collector/solar_collector_test |
| `EQPCAT PUMP type=V` | **0 (未使用)** |  |
| `EQPCAT PUMP type other` | **0 (未使用)** |  |
| `EQPCAT PUMP Wo=` | 4 | pump_pipe/pipe_load_test, pump_pipe/pipe_room_test, pump_pipe/pipevptr_test, pump_pipe/pump_pipe_test |
| `EQPCAT PUMP Go=` | 4 | pump_pipe/pipe_load_test, pump_pipe/pipe_room_test, pump_pipe/pipevptr_test, pump_pipe/pump_pipe_test |
| `EQPCAT PUMP qef=` | 5 | pump_pipe/pipe_load_test, pump_pipe/pipe_room_test, pump_pipe/pipevptr_test, pump_pipe/pump_pipe_test, pump_pipe/solar_pump_test |

#### EQPCAT FAN オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT FAN type=C` | 1 | solar_wall/solar_wall_test |
| `EQPCAT FAN type=P` | **0 (未使用)** |  |
| `EQPCAT FAN type=V` | **0 (未使用)** |  |
| `EQPCAT FAN type other` | **0 (未使用)** |  |
| `EQPCAT FAN Wo=` | 1 | solar_wall/solar_wall_test |
| `EQPCAT FAN Go=` | 16 | boiler_heating/boiler_shared_cat_test, boiler_heating/vcfile_qo_test, cooling_coil/hcc_ka_test, cooling_coil/hcc_wet_test, qmeas/qmeas_air_simple … |
| `EQPCAT FAN qef=` | **0 (未使用)** |  |

#### EQPCAT VAV オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT VAV Gmax` | 4 | vav/vav_test, vav/vwv_test_vav, vav_cooling/vav_cooling_test, standard_house/vav_annual_test |
| `EQPCAT VAV Gmin` | 4 | vav/vav_test, vav/vwv_test_vav, vav_cooling/vav_cooling_test, standard_house/vav_annual_test |
| `EQPCAT VAV dTset` | **0 (未使用)** |  |

#### EQPCAT VWV オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT VWV Gmax` | 6 | vav/vwv_simple_test, vav/vwv_test, vav/vwv_test2, vav/vwv_test3, vwv/vwv_hcldw_test … |
| `EQPCAT VWV Gmin` | 6 | vav/vwv_simple_test, vav/vwv_test, vav/vwv_test2, vav/vwv_test3, vwv/vwv_hcldw_test … |
| `EQPCAT VWV dTset` | **0 (未使用)** |  |

#### EQPCAT OMVAV オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT OMVAV Gmax` | 2 | omvav/omvav_test, solar_wall/solar_wall_test |
| `EQPCAT OMVAV Gmin` | 2 | omvav/omvav_test, solar_wall/solar_wall_test |

#### EQPCAT OAVAV オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT OAVAV Gmax` | **0 (未使用)** |  |

#### EQPCAT STHEAT オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT STHEAT Q=` | 4 | stheat/stheat_env_test, stheat/stheat_pcm_test, stheat/stheat_test, stheat/stheatvptr_test |
| `EQPCAT STHEAT KA=` | 4 | stheat/stheat_env_test, stheat/stheat_pcm_test, stheat/stheat_test, stheat/stheatvptr_test |
| `EQPCAT STHEAT eff=` | 4 | stheat/stheat_env_test, stheat/stheat_pcm_test, stheat/stheat_test, stheat/stheatvptr_test |
| `EQPCAT STHEAT Hcap=` | 3 | stheat/stheat_env_test, stheat/stheat_test, stheat/stheatvptr_test |
| `EQPCAT STHEAT PCM=` | 1 | stheat/stheat_pcm_test |

#### EQPCAT THEX オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT THEX et=` | 5 | thex/thex_sched_test, thex/thex_sensible_shared_cat_test, thex/thex_sensible_test, thex/thex_shared_cat_test, thex/thex_test |
| `EQPCAT THEX eh=` | 5 | thex/thex_sched_test, thex/thex_sensible_shared_cat_test, thex/thex_sensible_test, thex/thex_shared_cat_test, thex/thex_test |

#### EQPCAT DESICCANT オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT DESICCANT Uad` | 2 | desiccant/desiccant_test, desiccant/desivptr_test |

#### EQPCAT EVPCOOLING オプション

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EQPCAT EVPCOOLING N=` | 2 | evpcooling/evpcooling_on_test, evpcooling/evpcooling_test |
| `EQPCAT EVPCOOLING Nlayer=` | 2 | evpcooling/evpcooling_on_test, evpcooling/evpcooling_test |
| `EQPCAT EVPCOOLING hwet` | 2 | evpcooling/evpcooling_on_test, evpcooling/evpcooling_test |
| `EQPCAT EVPCOOLING hdry` | 2 | evpcooling/evpcooling_on_test, evpcooling/evpcooling_test |

#### SYSCMP

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `SYSCMP -type HCLD` | 2 | hcld_simple/hcld_simple_test, standard_house/annual_test |
| `SYSCMP -type HCLDW` | 1 | vwv/vwv_hcldw_test |
| `SYSCMP -type RMAC` | 3 | rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test |
| `SYSCMP -type RMACD` | 4 | vav/vav_test, vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test, standard_house/vav_annual_test |
| `SYSCMP -type QMEAS` | 3 | qmeas/qmeas_air_simple, qmeas/qmeas_air_test, qmeas/qmeas_test |
| `SYSCMP -type V` | 1 | valv/valv_single_test |
| `SYSCMP -type VT` | 3 | valv/valv_monitor_test, valv/valv_test, valv/valvvptr_test |
| `SYSCMP -type FLI` | 14 | hex/hex_test, valv/valv_monitor_test, valv/valv_test, valv/valvvptr_test, pcm_wall/pcm_ctype3_test … |
| `SYSCMP -type B` | 3 | valv/valv_monitor_test, valv/valv_test, valv/valvvptr_test |
| `SYSCMP -type C` | 3 | valv/valv_monitor_test, valv/valv_test, valv/valvvptr_test |
| `SYSCMP -type BA` | 1 | standard_house/annual_test |
| `SYSCMP -type CA` | 1 | standard_house/annual_test |
| `SYSCMP -type GLD` | **0 (未使用)** |  |
| `SYSCMP -c` | 100 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SYSCMP -Nin` | 36 | desiccant/desiccant_test, desiccant/desivptr_test, duct/duct_test, evpcooling/evpcooling_on_test, evpcooling/evpcooling_test … |
| `SYSCMP -Nout` | 4 | valv/valv_monitor_test, valv/valv_test, valv/valvvptr_test, standard_house/annual_test |
| `SYSCMP -in` | **0 (未使用)** |  |
| `SYSCMP -out` | **0 (未使用)** |  |
| `SYSCMP -L` | 12 | duct/duct_test, fan/fan_test, hex/hex_test, pump_pipe/pipe_load_test, pump_pipe/pipe_room_test … |
| `SYSCMP -env` | 16 | duct/duct_test, fan/fan_test, hex/hex_test, pump_pipe/pipe_load_test, pump_pipe/pipevptr_test … |
| `SYSCMP -room` | 6 | desiccant/desiccant_test, desiccant/desivptr_test, pump_pipe/pipe_room_test, stheat/stheat_pcm_test, stheat/stheat_test … |
| `SYSCMP -roomheff` | **0 (未使用)** |  |
| `SYSCMP -exs` | 8 | air_collector/air_collector_test, pump_pipe/solar_pump_test, pv/pv_test, solar_collector/collector_shared_cat_test, solar_collector/collector_with_room … |
| `SYSCMP -S` | **0 (未使用)** |  |
| `SYSCMP -Tinit` | 8 | stheat/stheat_env_test, stheat/stheat_pcm_test, stheat/stheat_test, stheat/stheatvptr_test, storage_tank/stankvptr_test … |
| `SYSCMP -V` | 21 | hex/hex_test, rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test, valv/valv_monitor_test … |
| `SYSCMP -hcc` | 2 | vwv/vwv_hcldw_test, vwv/vwv_test |
| `SYSCMP -pfloor` | **0 (未使用)** |  |
| `SYSCMP -wet` | 5 | rmac/rmac_xout_test, vav/vav_test, vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test, standard_house/vav_annual_test |
| `SYSCMP -control` | 2 | omvav/omvav_test, solar_wall/solar_wall_test |
| `SYSCMP -monitor` | 1 | valv/valv_monitor_test |
| `SYSCMP -PCMweight` | 1 | stheat/stheat_pcm_test |
| `SYSCMP -Ac` | **0 (未使用)** |  |
| `SYSCMP -PVcap` | **0 (未使用)** |  |
| `SYSCMP -Area` | **0 (未使用)** |  |
| `SYSCMP RMAC/HCLD Qc=` | 5 | rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test, vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test |
| `SYSCMP RMAC/HCLD Qcmax=` | 5 | rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test, vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test |
| `SYSCMP RMAC/HCLD Qcmin=` | 2 | vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test |
| `SYSCMP RMAC/HCLD Ec=` | 2 | vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test |
| `SYSCMP RMAC/HCLD Qh=` | 7 | rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test, vav/vav_test, vav_cooling/simple_cooling_test … |
| `SYSCMP RMAC/HCLD Qhmax=` | 7 | rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test, vav/vav_test, vav_cooling/simple_cooling_test … |
| `SYSCMP RMAC/HCLD COPc=` | 3 | rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test |
| `SYSCMP RMAC/HCLD COPh=` | 3 | rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test |
| `SYSCMP RMAC/HCLD Gi=` | 4 | vav/vav_test, vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test, standard_house/vav_annual_test |
| `SYSCMP RMAC/HCLD Go=` | 4 | vav/vav_test, vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test, standard_house/vav_annual_test |
| `SYSCMP -Tinit with E (empty tank)` | **0 (未使用)** |  |
| `SYSCMP PVcap=` | 1 | pv/pv_test |
| `SYSCMP Area=` | 1 | pv/pv_test |

#### SYSPTH

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `SYSPTH -sys W` | 16 | boiler_heating/boiler_shared_cat_test, boiler_heating/vcfile_qo_test, cooling_coil/hcc_ka_test, cooling_coil/hcc_test, cooling_coil/hcc_wet_test … |
| `SYSPTH -sys A` | 100 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SYSPTH -f W` | 76 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SYSPTH -f A` | 43 | boiler_heating/boiler_shared_cat_test, boiler_heating/vcfile_qo_test, cooling_coil/hcc_ka_test, cooling_coil/hcc_test, cooling_coil/hcc_wet_test … |
| `SYSPTH -f a` | 1 | air_collector/air_collector_test |
| `SYSPTH flow rate (G)` | 99 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `SYSPTH name=` | **0 (未使用)** |  |
| `SYSPTH batch tank (elem/sw)` | **0 (未使用)** |  |

#### CONTL

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `CONTL LOAD` | 49 | simple_room_schedule/simple_room_schedule_test, boiler_heating/boiler_heating, boiler_heating/pathvptr_plist_test, cooling_coil/hcc_test, duct/duct_test … |
| `CONTL LOAD:H` | 6 | hex/hex_test, valv/valv_monitor_test, valv/valv_single_test, valv/valv_test, valv/valvvptr_test … |
| `CONTL LOAD:C` | **0 (未使用)** |  |
| `CONTL LOAD -e` | 44 | simple_room_schedule/simple_room_schedule_test, boiler_heating/boiler_heating, boiler_heating/pathvptr_plist_test, cooling_coil/hcc_test, duct/duct_test … |
| `CONTL if` | 18 | boiler_heating/pathvptr_plist_test, boiler_heating/vcfile_qo_test, desiccant/desivptr_test, heat_pump/refaswptr_test, pump_pipe/pipevptr_test … |
| `CONTL AND` | **0 (未使用)** |  |
| `CONTL OR` | **0 (未使用)** |  |
| `CONTL op ==` | 2 | heat_pump/refaswptr_test, stheat/stheatvptr_test |
| `CONTL op !=` | **0 (未使用)** |  |
| `CONTL op <=` | **0 (未使用)** |  |
| `CONTL op >=` | **0 (未使用)** |  |
| `CONTL op <` | 9 | boiler_heating/vcfile_qo_test, radiant_floor/radiant_floor, radiant_floor/radiant_floor_debug, radiant_floor/radiant_floor_month, radiant_floor/radiant_floor_norunup … |
| `CONTL op >` | 8 | boiler_heating/pathvptr_plist_test, desiccant/desivptr_test, pump_pipe/pipevptr_test, solar_collector/collvptr_test, stheat/stheatvptr_test … |
| `CONTL =ON/OFF` | 42 | boiler_heating/pathvptr_plist_test, boiler_heating/vcfile_qo_test, cooling_coil/hcc_ka_test, cooling_coil/hcc_wet_test, desiccant/desivptr_test … |
| `CONTL path=schedule-switch name` | 57 | simple_room_schedule/simple_room_schedule_test, air_collector/air_collector_test, boiler_heating/boiler_heating, boiler_heating/boiler_shared_cat_test, boiler_heating/vcfile_qo_test … |
| `CONTL _chmode=` | 10 | hcld_simple/hcld_simple_test, heat_pump/refaswptr_test, rmac/rmac_heating_test, rmac/rmac_test, rmac/rmac_xout_test … |
| `CONTL _control=` | 1 | stheat/stheatvptr_test |
| `CONTL TVALV` | 3 | valv/valv_monitor_test, valv/valv_test, valv/valvvptr_test |
| `CONTL HEAT` | 5 | hcld_simple/hcld_simple_test, heat_pump/refaswptr_test, rmac/rmac_heating_test, vav/vav_test, standard_house/vav_annual_test |
| `CONTL COOL` | 4 | rmac/rmac_test, rmac/rmac_xout_test, vav_cooling/simple_cooling_test, vav_cooling/vav_cooling_test |
| `CONTL key _Tr` | 4 | hcld_simple/hcld_simple_test, vav_cooling/vav_cooling_test, standard_house/annual_test, standard_house/vav_annual_test |
| `CONTL key _Tot` | 1 | vav/vav_test |
| `CONTL key _xr` | **0 (未使用)** |  |
| `CONTL key _RH` | 2 | desiccant/desivptr_test, standard_house/annual_test |
| `CONTL key _Tdp` | **0 (未使用)** |  |
| `CONTL key _PMV` | **0 (未使用)** |  |
| `CONTL key _Tout` | 47 | simple_room_schedule/simple_room_schedule_test, boiler_heating/boiler_heating, boiler_heating/pathvptr_plist_test, cooling_coil/hcc_test, duct/duct_test … |
| `CONTL key _Ts` | 11 | desiccant/desivptr_test, stheat/stheatvptr_test, radiant_ceiling/radiant_ceiling_cooling, radiant_floor/radiant_floor, radiant_floor/radiant_floor_debug … |
| `CONTL key _G` | 1 | boiler_heating/pathvptr_plist_test |
| `CONTL key _xout` | 3 | duct/duct_test, pump_pipe/pipevptr_test, rmac/rmac_xout_test |
| `CONTL key _Twout` | **0 (未使用)** |  |
| `CONTL key _Q` | **0 (未使用)** |  |
| `CONTL key _Qmax` | **0 (未使用)** |  |
| `CONTL key _Tmrt` | **0 (未使用)** |  |
| `CONTL weather key Ta` | **0 (未使用)** |  |
| `CONTL weather key xa` | **0 (未使用)** |  |
| `CONTL weather key RHa` | **0 (未使用)** |  |
| `CONTL weather key ha` | **0 (未使用)** |  |
| `CONTL weather key Ihol` | **0 (未使用)** |  |
| `CONTL weather key Idre` | **0 (未使用)** |  |
| `CONTL weather key Idf` | **0 (未使用)** |  |
| `CONTL weather key Iw` | **0 (未使用)** |  |
| `CONTL weather key Twsup` | **0 (未使用)** |  |
| `CONTL weather key Taout` | **0 (未使用)** |  |
| `CONTL weather key Twout` | **0 (未使用)** |  |
| `CONTL weather key xout` | **0 (未使用)** |  |

#### ROOM

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `ROOM *s` | 113 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `ROOM *q` | 2 | simple_room_internal_heat/simple_room_internal_heat_test, standard_house/annual_test |
| `ROOM *p` | 1 | standard_house/annual_test |
| `ROOM *sfe` | **0 (未使用)** |  |
| `ROOM *shd` | **0 (未使用)** |  |
| `ROOM alc=` | 112 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test, simple_room_vent_scheduled/simple_room_vent_scheduled_test … |
| `ROOM alr=` | **0 (未使用)** |  |
| `ROOM Hcap` | **0 (未使用)** |  |
| `ROOM MCAP` | **0 (未使用)** |  |
| `ROOM CM` | **0 (未使用)** |  |
| `ROOM fsol=` | 1 | standard_house/annual_test |
| `ROOM fsolm` | **0 (未使用)** |  |
| `ROOM flrsr` | **0 (未使用)** |  |
| `ROOM rsrnx` | **0 (未使用)** |  |
| `ROOM Fij` | **0 (未使用)** |  |
| `ROOM PCMFurn` | 7 | pcm_wall/pcm_ctype3_test, pcm_wall/pcm_ctype4_test, pcm_wall/pcm_ctype5_test, pcm_wall/pcm_ctype6_test, pcm_wall/pcm_ctype7_test … |
| `ROOM OTc` | **0 (未使用)** |  |
| `ROOM Wsu=/Wsd=` | 1 | solar_wall/solar_wall_test |
| `ROOM sb=` | 3 | sunbrk/sunbrk_test, sunbrk_type_hl/sunbrk_type_hl_test, standard_house/annual_test |
| `ROOM sw=` | 1 | simple_room_window_switch/simple_room_window_switch_test |
| `ROOM tnxt=` | 1 | standard_house/annual_test |
| `ROOM rmp=` | 14 | coordnt/coordnt_test, coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni, coordnt_sblk/coordnt_sblk_test_hisasi, coordnt_sblk/coordnt_sblk_test_madohiyoke … |
| `ROOM Ndiv=` | **0 (未使用)** |  |
| `ROOM PVcap=` | **0 (未使用)** |  |
| `ROOM IwhN10toA15` | **0 (未使用)** |  |
| `ROOM Mxcap` | **0 (未使用)** |  |
| `ROOM e=` | **0 (未使用)** |  |
| `ROOM c= (adjacent temp coeff)` | 9 | pcm_wall/pcm_ctype3_test, pcm_wall/pcm_ctype4_test, pcm_wall/pcm_ctype5_test, pcm_wall/pcm_ctype6_test, pcm_wall/pcm_ctype7_test … |
| `ROOM wall -E` | 114 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `ROOM wall -R` | 113 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `ROOM wall -F` | 113 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `ROOM wall -i` | 11 | pcm_wall/pcm_ctype3_test, pcm_wall/pcm_ctype4_test, pcm_wall/pcm_ctype5_test, pcm_wall/pcm_ctype6_test, pcm_wall/pcm_ctype7_test … |
| `ROOM wall -c` | 10 | radiant_floor/radiant_floor, radiant_floor/radiant_floor_debug, radiant_floor/radiant_floor_month, radiant_floor/radiant_floor_norunup, radiant_floor/radiant_floor_simple … |
| `ROOM wall -f` | 10 | radiant_floor/radiant_floor, radiant_floor/radiant_floor_debug, radiant_floor/radiant_floor_month, radiant_floor/radiant_floor_norunup, radiant_floor/radiant_floor_simple … |
| `ROOM wall -r` | **0 (未使用)** |  |
| `ROOM wall -W (window)` | 31 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `ROOM wall -d` | **0 (未使用)** |  |

#### WALL

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `WALL <P> panel` | 11 | qmeas/qmeas_test, radiant_ceiling/radiant_ceiling_cooling, radiant_floor/radiant_floor, radiant_floor/radiant_floor_debug, radiant_floor/radiant_floor_month … |
| `WALL <C> solar wall` | 2 | omvav/omvav_test, solar_wall/solar_wall_test |
| `WALL PVcap` | **0 (未使用)** |  |
| `WALL type=` | 2 | omvav/omvav_test, solar_wall/solar_wall_test |
| `WALL ali=` | **0 (未使用)** |  |
| `WALL alo=` | **0 (未使用)** |  |
| `WALL Ei=/Eo=` | 1 | standard_house/annual_test |
| `WALL as=` | **0 (未使用)** |  |
| `WALL -RStrans` | **0 (未使用)** |  |

#### WINDOW

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `WINDOW any` | 31 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `WINDOW t=` | 31 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `WINDOW B=` | 30 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `WINDOW R=` | 31 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `WINDOW Ei=` | 2 | simple_room_window_switch/simple_room_window_switch_test, radiant_floor/radiant_floor |
| `WINDOW Eo=` | 2 | simple_room_window_switch/simple_room_window_switch_test, radiant_floor/radiant_floor |
| `WINDOW -RStrans` | **0 (未使用)** |  |
| `WINDOW Cidtype` | **0 (未使用)** |  |

#### SUNBRK

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `SUNBRK type=H` | 2 | sunbrk/sunbrk_test, standard_house/annual_test |
| `SUNBRK type=HL` | 1 | sunbrk_type_hl/sunbrk_type_hl_test |
| `SUNBRK type=S` | 1 | sunbrk/sunbrk_test |
| `SUNBRK type=SL` | 1 | sunbrk_type_hl/sunbrk_type_hl_test |
| `SUNBRK type=K` | 1 | sunbrk/sunbrk_test |

#### VENT

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `VENT Vent` | 1 | simple_room_vent_scheduled/simple_room_vent_scheduled_test |
| `VENT Inf` | 6 | simple_room_natural_convection/simple_room_natural_convection_test, simple_room_vent/simple_room_vent_test, comfort/comfort_test, hcld_simple/hcld_simple_test, radiant_floor/radiant_floor … |

#### RAICH

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `RAICH any` | **0 (未使用)** |  |

#### VENT/RAICH

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `VENT/RAICH inter-room (v=)` | **0 (未使用)** |  |

#### RESI

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `RESI H=` | 1 | standard_house/annual_test |
| `RESI comfrt` | 1 | comfort/comfort_test |

#### APPL

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `APPL AE` | **0 (未使用)** |  |
| `APPL AG` | **0 (未使用)** |  |
| `APPL As=` | 4 | simple_room_internal_heat/simple_room_internal_heat_test, hcld_simple/hcld_simple_test, vav/vav_test, standard_house/annual_test |
| `APPL Al=` | 1 | standard_house/annual_test |
| `APPL L=` | 3 | simple_room_internal_heat/simple_room_internal_heat_test, vav/vav_test, standard_house/annual_test |

#### EXSRF

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `EXSRF alo=` | 1 | standard_house/annual_test |
| `EXSRF alo=Calc` | **0 (未使用)** |  |
| `EXSRF earth Z=` | 113 | simple_room_full/simple_room_full_test, simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_schedule/simple_room_schedule_test, simple_room_vent/simple_room_vent_test … |
| `EXSRF EarthSf` | 1 | standard_house/annual_test |

#### PCM

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `PCM Ctype=1` | **0 (未使用)** |  |
| `PCM Ctype=2` | 1 | standard_house/annual_test |
| `PCM Ctype=3` | 1 | pcm_wall/pcm_ctype3_test |
| `PCM Ctype=4` | 1 | pcm_wall/pcm_ctype4_test |
| `PCM Ctype=5` | 1 | pcm_wall/pcm_ctype5_test |
| `PCM Ctype=6` | 1 | pcm_wall/pcm_ctype6_test |
| `PCM Ctype=7` | 1 | pcm_wall/pcm_ctype7_test |
| `PCM spcheattable` | 1 | pcm_wall/pcm_wall_table_test |
| `PCM conducttable` | **0 (未使用)** |  |
| `PCM table=` | 1 | pcm_wall/pcm_wall_table_test |
| `PCM -iterate` | 11 | stheat/stheat_pcm_test, pcm_wall/pcm_ctype3_test, pcm_wall/pcm_ctype4_test, pcm_wall/pcm_ctype5_test, pcm_wall/pcm_ctype6_test … |
| `PCM -pcmnode` | 1 | standard_house/annual_test |
| `PCM nWeight` | 1 | standard_house/annual_test |
| `PCM minTempChange` | **0 (未使用)** |  |
| `PCM DivTemp` | 11 | stheat/stheat_pcm_test, pcm_wall/pcm_ctype3_test, pcm_wall/pcm_ctype4_test, pcm_wall/pcm_ctype5_test, pcm_wall/pcm_ctype6_test … |
| `PCM IterateJudge` | 1 | standard_house/annual_test |

#### COORDNT/OBS

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `COORDNT/OBS BDP` | 13 | coordnt/coordnt_test, coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni, coordnt_sblk/coordnt_sblk_test_hisasi, coordnt_sblk/coordnt_sblk_test_madohiyoke … |
| `COORDNT/OBS SBLK` | 5 | coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni, coordnt_sblk/coordnt_sblk_test_hisasi, coordnt_sblk/coordnt_sblk_test_madohiyoke, coordnt_sblk/coordnt_sblk_test_sodekabe |
| `COORDNT/OBS HISASI` | 2 | coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_hisasi |
| `COORDNT/OBS BARUKONI` | 2 | coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni |
| `COORDNT/OBS SODEKABE` | 2 | coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_sodekabe |
| `COORDNT/OBS MADOHIYOKE` | 2 | coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_madohiyoke |
| `COORDNT/OBS RMP` | 14 | coordnt/coordnt_test, coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni, coordnt_sblk/coordnt_sblk_test_hisasi, coordnt_sblk/coordnt_sblk_test_madohiyoke … |
| `COORDNT/OBS WD` | 3 | coordnt_wd/coordnt_wd_test, coordnt_wd/coordnt_wd_test_bdp_exs, coordnt_wd/coordnt_wd_test_multi_rmp |
| `COORDNT/OBS rect` | 1 | obs/obs_test |
| `COORDNT/OBS cube` | 1 | obs/obs_test |
| `COORDNT/OBS r_tri` | 1 | obs_triangle/obs_triangle_test |
| `COORDNT/OBS i_tri` | 1 | obs_triangle/obs_triangle_test |
| `COORDNT/OBS treeA` | 2 | tree_shadow/tree_shadow_test, tree_shadow_seasonal/tree_shadow_seasonal_test |
| `COORDNT/OBS MONT` | 1 | divid/divid_test |
| `COORDNT/OBS -ref` | 17 | coordnt/coordnt_test, coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni, coordnt_sblk/coordnt_sblk_test_hisasi, coordnt_sblk/coordnt_sblk_test_madohiyoke … |
| `COORDNT/OBS -rgb` | 12 | coordnt_sblk/coordnt_sblk_test, coordnt_sblk/coordnt_sblk_test_barukoni, coordnt_sblk/coordnt_sblk_test_hisasi, coordnt_sblk/coordnt_sblk_test_madohiyoke, coordnt_sblk/coordnt_sblk_test_sodekabe … |
| `COORDNT/OBS -grpx` | 5 | coordnt_wd/coordnt_wd_test, coordnt_wd/coordnt_wd_test_bdp_exs, coordnt_wd/coordnt_wd_test_multi_rmp, polygon/polygon_test, polygon_rmp/polygon_rmp_test |
| `COORDNT/OBS -exs` | 9 | air_collector/air_collector_test, coordnt_wd/coordnt_wd_test_bdp_exs, pump_pipe/solar_pump_test, pv/pv_test, solar_collector/collector_shared_cat_test … |

#### VCFILE

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `VCFILE -f` | 1 | boiler_heating/vcfile_qo_test |

#### SCH

| 項目 | 件数 | 使用ケース(最大5) |
|---|---|---|
| `SCH -s` | 58 | simple_room_schedule/simple_room_schedule_test, simple_room_window_switch/simple_room_window_switch_test, air_collector/air_collector_test, boiler_heating/boiler_heating, boiler_heating/boiler_shared_cat_test … |
| `SCH -ssn` | 1 | standard_house/annual_test |
| `SCH -wkd` | 1 | standard_house/annual_test |
| `SCH -v` | 21 | simple_room_internal_heat/simple_room_internal_heat_test, simple_room_natural_convection/simple_room_natural_convection_test, simple_room_vent/simple_room_vent_test, simple_room_vent_scheduled/simple_room_vent_scheduled_test, boiler_heating/boiler_shared_cat_test … |
| `SCH SSN` | **0 (未使用)** |  |
| `SCH WKD` | **0 (未使用)** |  |

## 付録 B: ファイル別カバレッジ(比較ケース116入力だけを実行。mc*、e*、bl*、u_*)

| ファイル | 文 | 実行済 | % |
|---|---|---|---|
| eecpprint.go | 126 | 0 | 0.0 |
| eepthene.go | 10 | 0 | 0.0 |
| esread.go | 192 | 0 | 0.0 |
| evcwdfl.go | 100 | 0 | 0.0 |
| mcxprmcs.go | 43 | 0 | 0.0 |
| blpvsystem.go | 31 | 15 | 48.4 |
| blroomvptr.go | 109 | 53 | 48.6 |
| blrmvent.go | 94 | 48 | 51.1 |
| u_psy.go | 83 | 44 | 53.0 |
| epsinput.go | 295 | 166 | 56.3 |
| u_ees3lb.go | 82 | 49 | 59.8 |
| u_sun.go | 60 | 36 | 60.0 |
| eepathdat.go | 370 | 238 | 64.3 |
| escntlsch_s.go | 245 | 162 | 66.1 |
| blroomcf.go | 9 | 6 | 66.7 |
| eegndata.go | 214 | 148 | 69.2 |
| eefiles.go | 46 | 32 | 69.6 |
| eevcdat.go | 166 | 116 | 69.9 |
| mcomvav.go | 98 | 69 | 70.4 |
| eepflow.go | 160 | 115 | 71.9 |
| blroomvar.go | 143 | 103 | 72.0 |
| blhcflib.go | 175 | 129 | 73.7 |
| eesyseqv.go | 122 | 90 | 73.8 |
| eenvptr.go | 47 | 35 | 74.5 |
| u_mlib.go | 8 | 6 | 75.0 |
| eesysupv_s.go | 116 | 88 | 75.9 |
| u_inv.go | 82 | 63 | 76.8 |
| eschdlr_s.go | 13 | 10 | 76.9 |
| mcvav.go | 204 | 158 | 77.5 |
| esidcode_s.go | 50 | 39 | 78.0 |
| blrmresid.go | 150 | 118 | 78.7 |
| blinit.go | 468 | 369 | 78.8 |
| blrmdata.go | 889 | 701 | 78.9 |
| eepath.go | 10 | 8 | 80.0 |
| blrmschd.go | 88 | 71 | 80.7 |
| eebslib.go | 183 | 148 | 80.9 |
| blwall.go | 285 | 231 | 81.1 |
| blhelm.go | 242 | 197 | 81.4 |
| blrmprint.go | 273 | 223 | 81.7 |
| mcaclib.go | 22 | 18 | 81.8 |
| u_cprintf.go | 33 | 27 | 81.8 |
| bltcomfrt.go | 254 | 208 | 81.9 |
| escntldat.go | 227 | 186 | 81.9 |
| eecmpdat_s.go | 395 | 326 | 82.5 |
| blroomene.go | 306 | 253 | 82.7 |
| mcboiler.go | 206 | 171 | 83.0 |
| mcpv.go | 165 | 137 | 83.0 |
| mccnvrg.go | 12 | 10 | 83.3 |
| eeinput_s.go | 571 | 476 | 83.4 |
| e79.go | 555 | 465 | 83.8 |
| mcstank.go | 433 | 370 | 85.5 |
| eespre.go | 153 | 131 | 85.6 |
| blpcm.go | 380 | 326 | 85.8 |
| mchexchgr.go | 123 | 106 | 86.2 |
| mcqmeas.go | 139 | 120 | 86.3 |
| eschval.go | 31 | 27 | 87.1 |
| blsnbklib.go | 51 | 45 | 88.2 |
| blhelmlib.go | 230 | 203 | 88.3 |
| blpanel.go | 226 | 200 | 88.5 |
| u_day.go | 9 | 8 | 88.9 |
| eschdata.go | 266 | 237 | 89.1 |
| eepthprt.go | 39 | 35 | 89.7 |
| escntllb_s.go | 193 | 174 | 90.2 |
| mcvalv.go | 114 | 103 | 90.4 |
| mcstheat.go | 215 | 195 | 90.7 |
| mchcload.go | 534 | 486 | 91.0 |
| blroom.go | 215 | 196 | 91.2 |
| mcsolrcol.go | 150 | 137 | 91.3 |
| mcpipe.go | 163 | 149 | 91.4 |
| eeprint_s.go | 59 | 54 | 91.5 |
| mceqcadat.go | 211 | 193 | 91.5 |
| blrmaceqcf.go | 241 | 221 | 91.7 |
| mcrefas.go | 310 | 285 | 91.9 |
| blsolarwall.go | 148 | 137 | 92.6 |
| mcdesiccant.go | 279 | 260 | 93.2 |
| mchccoil.go | 200 | 189 | 94.5 |
| eedayslib.go | 133 | 127 | 95.5 |
| mcpump.go | 239 | 229 | 95.8 |
| mcevcooling.go | 353 | 339 | 96.0 |
| eepathlib_s.go | 292 | 281 | 96.2 |
| mcreflib.go | 101 | 98 | 97.0 |
| mcstanklb.go | 76 | 74 | 97.4 |
| blroomday.go | 309 | 302 | 97.7 |
| mcthex.go | 285 | 280 | 98.2 |
| eesyselmalc_s.go | 539 | 532 | 98.7 |
| mceqpcat.go | 136 | 135 | 99.3 |
| blrmqprt.go | 11 | 11 | 100.0 |
| blsrprint.go | 35 | 35 | 100.0 |
| e79_var_and_consts.go | 7 | 7 | 100.0 |
| eecmpday_s.go | 137 | 137 | 100.0 |
| eecmpprt_s.go | 43 | 43 | 100.0 |
| eerthlib.go | 9 | 9 | 100.0 |
| eesysvar.go | 6 | 6 | 100.0 |
| eettlprt.go | 38 | 38 | 100.0 |
| eqptyp.go | 1 | 1 | 100.0 |
| escntrlfactor.go | 2 | 2 | 100.0 |
| mcmecsys.go | 38 | 38 | 100.0 |
| u_minmax.go | 6 | 6 | 100.0 |

## 付録 C: 60% 未満の関数(出力系を除く。旧パーサや Go 独自の関数を含む)

```
blhcflib.go:31:             mrkChar              0.0%
blhcflib.go:165:            alov                 0.0%
blinit.go:72:               Walldata             0.0%
blinit.go:706:              Windowdata           0.0%
blinit.go:915:              Snbkdata             0.0%
blpanel.go:430:             rdpnlvptr            0.0%
blpcm.go:55:                PCMdata              0.0%
blpcm.go:508:               findPCMTable         50.0%
blpcm.go:520:               pcmTableErrPath      0.0%
blpcm.go:736:               FNPCMstate_table     54.5%
blpvsystem.go:147:          FNTPV                0.0%
blpvsystem.go:192:          CalcPowerOutput      33.3%
blrmdata.go:54:             Roomdata             0.0%
blrmdata.go:511:            roomSurfaceLabel     0.0%
blrmdata.go:1793:           Rmsrfcount           0.0%
blrmresid.go:49:            Residata             0.0%
blrmresid.go:218:           Appldata             0.0%
blrmvent.go:70:             Ventdata             0.0%
blrmvent.go:201:            parseInterRoomVent   0.0%
blrmvent.go:248:            buildVent            47.1%
blrmvent.go:342:            Aichschdlr           37.5%
blroom.go:227:              FunCoeff             43.8%
blroomene.go:439:           Roomload             51.1%
blroomvar.go:170:           rdpnlUnconnectedMsg  0.0%
blroomvptr.go:49:           roomvptr             40.6%
blroomvptr.go:135:          roomldptr            52.2%
blroomvptr.go:261:          roomldschd           50.0%
blsolarwall.go:52:          FNScol               0.0%
blsolarwall.go:264:         FNTf                 0.0%
bltcomfrt.go:27:            Rmotset              56.7%
bltcomfrt.go:105:           Fotf                 48.0%
e79.go:70:                  Entry                0.0%
e79.go:75:                  entryOptions         0.0%
e79.go:1528:                matiniti             0.0%
e79.go:1555:                P_MENNinit           0.0%
e79_var_and_consts.go:104:  ResetGlobalState     0.0%
eebslib.go:19:              Exsfdata             0.0%
eecmpdat_s.go:60:           Compodata            0.0%
eefiles.go:40:              eeflopen             57.1%
eefiles.go:136:             closeLogFile         40.0%
eegndata.go:61:             Gdata                0.0%
eegndata.go:123:            parseGdatFile        58.8%
eegndata.go:166:            parseGdatRun         58.5%
eegndata.go:316:            buildGdat            0.0%
eegndata.go:337:            gdatOfname           50.0%
eeinput_s.go:69:            Len                  0.0%
eeinput_s.go:126:           Reset                0.0%
eeinput_s.go:235:           GetLine              0.0%
eeinput_s.go:574:           mapLines             57.1%
eeinput_s.go:760:           Eeinput              0.0%
eeinput_s.go:1332:          readDayweekCatalog   50.0%
eeinput_s.go:1343:          readWallCatalog      0.0%
eeinput_s.go:1349:          readWallCatalogText  55.6%
eenvptr.go:193:             rdpnlptr             0.0%
eepath.go:243:              isEquipment          0.0%
eepath.go:244:              isEquipment          0.0%
eepath.go:245:              isEquipment          0.0%
eepath.go:246:              isEquipment          0.0%
eepath.go:247:              isEquipment          0.0%
eepath.go:248:              isEquipment          0.0%
eepath.go:249:              isEquipment          0.0%
eepath.go:250:              isEquipment          0.0%
eepath.go:251:              isEquipment          0.0%
eepath.go:252:              isEquipment          0.0%
eepath.go:253:              isEquipment          0.0%
eepath.go:254:              isEquipment          0.0%
eepath.go:255:              isEquipment          0.0%
eepath.go:256:              isEquipment          0.0%
eepath.go:257:              isEquipment          0.0%
eepath.go:258:              isEquipment          0.0%
eepath.go:259:              isEquipment          0.0%
eepath.go:260:              isEquipment          0.0%
eepath.go:261:              isEquipment          0.0%
eepath.go:262:              isEquipment          0.0%
eepath.go:263:              isEquipment          0.0%
eepathdat.go:57:            Pathdata             0.0%
eepathdat.go:801:           Mpathcount           0.0%
eepathdat.go:851:           Plcount              0.0%
eepathdat.go:907:           Pelmcount            0.0%
eepathdat.go:979:           Elcount              0.0%
eepthene.go:5:              Pathheat             0.0%
eespre.go:18:               Eesprera             0.0%
eespre.go:127:              Eespre               0.0%
eevcdat.go:30:              Vcfdata              0.0%
eevcdat.go:206:             openVcfileData       55.6%
eevcdat.go:368:             Vcfinput             53.1%
epsinput.go:44:             esondat              33.3%
epsinput.go:207:            esoint               53.5%
epsinput.go:358:            fofmt                27.8%
epsinput.go:667:            esScanLiteral        57.1%
eschdata.go:52:             Dayweek              0.0%
eschdata.go:185:            Schtable             0.0%
eschdata.go:473:            Schdata              0.0%
escntldat.go:71:            Contrldata           0.0%
escntldat.go:304:           resolveContlLoad     46.7%
escntldat.go:445:           buildContlCond       53.6%
escntlsch_s.go:290:         lpathschbat          0.0%
escntlsch_s.go:379:         rmloadreset          28.6%
esidcode_s.go:143:          idroom               57.1%
evcwdfl.go:41:              wdflinit             0.0%
evcwdfl.go:106:             NewWDPT              0.0%
evcwdfl.go:186:             Wdflinput            0.0%
mcaclib.go:79:              Qcoils               0.0%
mcaclib.go:83:              Qcoill               0.0%
mcboiler.go:70:             Boidata              56.0%
mceqcadat.go:73:            Eqcadata             0.0%
mchcload.go:782:            hcldschd             50.0%
mchcload.go:1046:           chhcldswreset        0.0%
mchexchgr.go:68:            Hexdata              58.8%
mcomvav.go:210:             strCompcount         0.0%
mcpv.go:157:                PVint                52.8%
mcsolrcol.go:123:           Collint              57.1%
mcstheat.go:168:            Stheatint            59.4%
mcvalv.go:134:              ValvControl          0.0%
mcvav.go:299:               vavswptr             50.0%
mcvav.go:357:               FNVWVG               55.0%
mcvav.go:412:               FNFd                 0.0%
u_ees3lb.go:34:             cAtof                54.5%
u_ees3lb.go:136:            stderr               0.0%
u_ees3lb.go:152:            stderr               0.0%
u_ees3lb.go:198:            Ercalloc             0.0%
u_ees3lb.go:212:            Error                0.0%
u_ees3lb.go:290:            ynChar               0.0%
u_inv.go:199:               imatinit             0.0%
u_psy.go:42:                Psyint               0.0%
u_psy.go:61:                FNPo                 0.0%
u_psy.go:197:               FNDbxr               0.0%
u_psy.go:242:               FNDbxw               0.0%
u_psy.go:311:               FNDbrw               0.0%
u_psy.go:522:               FNDbrp               0.0%
u_psy.go:611:               FNXth                0.0%
u_psy.go:644:               FNWbtx               0.0%
u_sun.go:143:               FNSro                0.0%
u_sun.go:199:               FNTt                 0.0%
u_sun.go:230:               FNTtd                0.0%
u_sun.go:350:               Srdclr               0.0%
u_sun.go:390:               Dnsky                0.0%
```
