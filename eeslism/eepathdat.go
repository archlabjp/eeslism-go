package eeslism

import (
	"fmt"
	"strconv"
	"strings"
)

/*
Pathdata (System Path Data Input)

この関数は、建物のエネルギーシミュレーションにおける熱媒（空気、水など）の
流れる経路（パス）に関するデータを入力ファイルから読み込み、
対応する構造体（`MPATH`, `PLIST`, `PELM`）に格納します。
これにより、熱搬送システムや空調システムのシステム構成を詳細にモデル化できます。

建築環境工学的な観点:
- **システム構成のモデル化**: 建物のエネルギーシステムは、
  熱源設備、熱搬送設備、空調設備など、様々な機器が配管やダクトで接続されて構成されます。
  この関数は、これらの複雑なシステム構成を階層的にモデル化します。
  - `MPATH`: システム経路。熱媒の種類（水、空気）、システムの種類（空調、給湯）などを定義します。
  - `PLIST`: 末端経路。MPATHを構成する個々の経路であり、
    経路内の機器（`PELM`）や流量に関する情報（`Go`, `Rate`）を定義します。
  - `PELM`: 経路要素。経路内の個々の機器（コンポーネント）を定義します。
- **熱媒の種類と状態**: `Mpath.Fluid`は、
  経路を流れる熱媒の種類（空気の温度、空気の湿度、水など）を定義します。
  これにより、熱媒の種類に応じた適切な熱計算や、
  顕熱と潜熱の分離処理を正確に行うことができます。
- **流量制御と運転モード**: `Plist.Go`（流量の計算に使用される係数）や`Plist.Rate`（流量分配比）は、
  経路内の流量制御をモデル化します。
  また、`Plist.Batch`（バッチ運転）や`stank.Batchcon`（蓄熱槽のバッチ運転制御）は、
  蓄熱槽などの特殊な運転モードをモデル化します。
- **システム統合とエネルギーフロー**: この関数は、
  個々の機器の性能だけでなく、
  システム全体での熱媒の流れやエネルギーフローを追跡するために用いられます。
  これにより、システム全体のエネルギー効率を評価し、
  エネルギーの無駄を特定し、
  省エネルギー対策の効果を定量的に把握できます。
- **エラーハンドリング**: 入力データの不備や、
  コンポーネントが見つからない場合などにエラーメッセージを出力し、
  プログラムを終了します。

この関数は、建物のエネルギーシミュレーションにおいて、
熱搬送システムや空調システムの複雑な構成と運転を正確にモデル化し、
エネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
// 処理は次の2つに分割されている(doc/library_api_design.md 判断1)。
//
//	parsePath  : SYSPTH セクションのトークン列 → PathInput (DTO)
//	liftedPath : DTO → Building(要素の名前は未解決の "?名前")
//	buildPath  : Building → []*MPATH / []*PLIST / []*PELM (経路グラフ)
//
// buildPath は SYSCMP(`Compnt`)と SCHNM/SCHTB(`Schdl`)を名前解決に使うため、
// **これらのセクションを読み終え `Elmalloc` が端子を確保した後**でしか呼べない。
// 割線の引き方と名前解決の一覧は dto_path.go を参照。
func Pathdata(
	f *EeTokens,
	Simc *SIMCONTL,
	Wd *WDAT,
	Compnt []*COMPNT,
	Schdl *SCHDL,
	M *[]*MPATH,
	Plst *[]*PLIST,
	Plm *[]*PELM,
	Eqsys *EQSYS,
	Elout *[]*ELOUT,
	Elin *[]*ELIN,
) {
	buildPath(liftedPath(parsePath(f, Simc.msg())), Simc, Wd, Compnt, Schdl, M, Plst, Plm, Eqsys, Elout, Elin)
}

// pathErrkey は SYSPTH の入力エラー出力に使うキー(C版 Pathdata の errkey 引数)。
const pathErrkey = "Pathdata"

/* ------------------------------------------------------------------ */
/*  parse: トークン列 → DTO                                            */
/* ------------------------------------------------------------------ */

// parsePath は SYSPTH セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、機器名・スケジュール名の解決、既定の末端経路名の
// 付与、経路グラフの構築は一切行わない(すべて buildPath の担当)。
//
// C版 eepathdat.c との対応:
//   - MPATH の開始判定 `*ss != '*'`
//   - MPATH 属性 `-sys` / `-f`(strcmp による完全一致)
//   - 末端経路の開始・終了 `>`
//   - 末端経路の属性 `(<流量>)` `[<流量比率>]` `name=<末端経路名>`
//   - 経路要素の分解 `/` → `:` → `[` の順
func parsePath(f *EeTokens, ferr msgOut) *PathInput {
	in := new(PathInput)
	var lines []int // 各経路の元の行(経路名の行。Building の位置)

	// 最外ループ: MPATHの読み込み 開始
	for f.IsEnd() == false {
		ss := f.GetToken()
		if len(ss) == 0 {
			break
		}
		if ss[0] == '*' {
			break
		}
		if ss[0] == '\n' {
			continue
		}

		// SYSPTHにおける';'で区切られる経路の基本設定
		// 入力例: `LDAC -sys A -f A`
		mp := MainPathDef{Name: ss} // 経路名称
		lines = append(lines, f.prevLine())
		var plLines []int // 各末端経路の元の行(`>` の行)

		// PLIST読み込み用ループ 開始
		for f.IsEnd() == false {
			s := f.GetToken()
			if len(s) == 0 || s[0] == ';' {
				break
			}
			if s == "\n" {
				// 行区切り(C版の fscanf は空白として読み飛ばす)
				continue
			}

			if s[0] == '-' {
				//
				// MPATH用の属性を読み込む -sys or -f
				//
				v := f.GetToken()

				switch s[1:] {
				case "sys":
					// システムの分類（A：空調・暖房システム、D：給湯システム）
					// C版は先頭の1文字だけを使う(値は出力にしか使わない)。値が無い・2文字以上は入力エラー。
					if len(v) != 1 || v == ";" || v == ">" || v == "*" {
						inputErrorExit(ferr, "<"+pathErrkey+">", fmt.Sprintf("%s -sys %s: システムの分類は1文字で書いてください(A:空調・暖房、D:給湯 など)", mp.Name, v), 1)
					}
					mp.Sys = v
				case "f":
					// 循環、通過流体の種類（水系統、空気系統の別）
					//（W：水系統、A：空気系統で温・湿度とも計算、a：空気系統で温度のみ計算。
					// 値の検査は buildPath(Building 経路と共通)。
					mp.Fluid = v
				default:
					// C版は警告を出して次の語を読み捨てる。Go 版は入力エラー。
					inputErrorExit(ferr, "<"+pathErrkey+">", fmt.Sprintf("%s %s: 不明な指定です(書けるのは -sys と -f だけです)", mp.Name, s), 1)
				}
			} else if s == ">" {
				//
				// PLIST用の読み取り　">"から">"の塊を読みとる
				//
				plLines = append(plLines, f.prevLine())
				mp.Plists = append(mp.Plists, *parsePathList(f))
			} else {
				// `>` … `>` の外にある語(C版は警告を出して読み捨てる)。Go 版は入力エラー。
				inputErrorExit(ferr, "<"+pathErrkey+">", fmt.Sprintf("%s %s: 末端経路(> … >)の外に書かれています", mp.Name, s), 1)
			}
		}
		// PLIST読み込み用ループ 終了

		markLines(f, mp.Plists, plLines) // &mp.Plists[j] は in.Paths[n].Plists[j] と同じ
		in.Paths = append(in.Paths, mp)
	}
	// 最外ループ: MPATHの読み込み 完了

	markLines(f, in.Paths, lines)
	return in
}

// parsePathList は `>` の直後から次の `>` までを読んで末端経路の DTO を返す。
func parsePathList(f *EeTokens) *PathListDef {
	pl := new(PathListDef)
	var lines []int // 各要素の元の行(Building の位置)

	// PELM読み込み用ループ 開始
	for f.IsEnd() == false {
		s := f.GetToken()

		// ">" が来ると終了
		if s == ">" {
			break
		}
		if len(s) == 0 {
			break
		}

		switch {
		case s[0] == '(':
			// 流量の計算に使用される係数 - `(<flwvol>)` のような文字列で定義される
			pl.Flow = parsePathFlowSpec(s)
		case s[0] == '[':
			// 流量比率 - `[<flwrate>]` のような文字列で定義される
			pl.Rate = parsePathFlowSpec(s)
		case strings.HasPrefix(s, "name="):
			// 末端経路名称の指定
			// デフォルトでは "Path<No.>" のような名前が付くので、これを上書きする
			// C版: sscanf(s, "%*[^=]=%s", ss) → 最初の '=' より後ろ全部
			pl.Name = s[len("name="):]
		default:
			// 要素名を読み取る
			pl.Elements = append(pl.Elements, parsePathElement(s))
			lines = append(lines, f.prevSrcLine())
		}
	}
	// PELM読み込み用ループ 終了

	markLines(f, pl.Elements, lines) // 呼び出し側が *pl を写しても Elements の要素は同じ
	return pl
}

// parsePathFlowSpec は `(<値>)` / `[<値>]` の中身を解釈する。
//
// C版はどちらも
//
//	i = sscanf(s + 1, "%lf", &Go);          // 数値として読めるか
//	if (i != 1) sscanf(s + 1, "%[^)])", ss); // 読めなければ ')' の手前まで
//
// という2段構えで、`%lf` は**先頭からの部分一致**である点に注意
// (`(0.05)` の `s+1` は `"0.05)"` だが 0.05 として読める)。
// `[` 側も `%[^)]` と `)` を終端にしているのは C版のコピペ由来のバグだが、
// 出力を一致させるためそのまま再現する(dto_path.go「既知の差異」参照)。
func parsePathFlowSpec(s string) *PathFlowSpec {
	body := s[1:]

	if v, ok := scanFloatPrefix(body); ok {
		return PathFlowConst(v)
	}

	name := body
	if k := strings.IndexByte(name, ')'); k >= 0 {
		name = name[:k]
	}
	return PathFlowRef(name)
}

// scanFloatPrefix は C の `sscanf(s, "%lf", &v)` に相当する。
// s の**先頭から**浮動小数点数として読める最長の部分を数値に変換する。
// 1文字も読めなければ ok=false を返す。
func scanFloatPrefix(s string) (float64, bool) {
	for i := len(s); i > 0; i-- {
		if v, err := strconv.ParseFloat(s[:i], 64); err == nil {
			return v, true
		}
	}
	return 0, false
}

// parsePathElement は経路要素のトークンを分解する。
//
// C版 eepathdat.c の切り出し順をそのまま再現する。
//
//	if ((stv = strchr(s, '/')) != NULL) { *stv = '\0'; stv++; }        // ex: `Tank/Sch`
//	if ((cp  = strchr(s, ':')) != NULL) { Plist->name = s; *cp = '\0'; } // ex: `LD:xxx`
//	else if ((cp = strchr(s, '[')) != NULL) { *cp = '\0'; co = ci = *(cp+1); } // ex: `LD[r]`
//	else { co = ci = '\0'; }                                            // ex: `LD`
//
// `:` 形式では `ci`/`co` が代入されないため直前の要素の値を引き継ぐ。
// この引き継ぎは buildPath 側で再現する。
func parsePathElement(s string) PathElementDef {
	var e PathElementDef

	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		stv := s[idx+1:] // stv=蓄熱槽のスケジュール
		e.BatchSchedule = &stv
		s = s[:idx] // 蓄熱槽の機器名
	}

	if idx := strings.IndexByte(s, ':'); idx >= 0 {
		// ex: `LD:xxx` — 末端経路に名前を付ける書式
		label := s[idx+1:]
		e.Label = &label
		e.Name = s[:idx]
	} else if idx := strings.IndexByte(s, '['); idx >= 0 {
		// ex: `LD[r]` — rは経路識別子
		// 2流体式熱交換器や蓄熱槽のように構成要素が複数の経路にまたがる場合の書式
		// C版は `[` の次の1文字だけを見る(`]` は無視される)
		e.Name = s[:idx]
		if idx+1 < len(s) {
			e.Ident = s[idx+1 : idx+2]
		}
	} else {
		// ex: `LD`
		e.Name = s
	}

	return e
}

/* ------------------------------------------------------------------ */
/*  build: DTO → 経路グラフ                                            */
/* ------------------------------------------------------------------ */

// buildPath は Building の経路(SystemPaths)から内部モデル(`M`/`Plst`/`Plm`)を構築する。
//
// テキスト経路(Pathdata・buildModel。SYSPTH の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。経路(SystemPath)の型付きの値を直接読み、参照(節点の要素・
// 切替スケジュール・流量の変数)だけを名前に戻して(b.refs()。lower と同じ規則)C版と同じ規則で要素を名前で引く。
// ここで行うこと:
//   - MPATH / PLIST / PELM の生成と親子・逆参照の結線
//   - 機器名の解決と機器種別ごとの相互参照(VALV/OMVAV/VAV/QMEAS/STANK)
//   - 流量・流量比率の名前解決
//   - 空気系統(`-f A`)の湿度経路複製(plistcpy)
//   - システム要素入出力端の割当(pelmci/pelmco)
//   - 貫流/循環/分岐の判定と ELIN.Upo による上流結線
//   - 温調弁が監視する末端経路の探索(Valvinit)
//   - 未知流量等の構造解析(pflowstrct)
func buildPath(
	b *Building,
	Simc *SIMCONTL,
	Wd *WDAT,
	Compnt []*COMPNT,
	Schdl *SCHDL,
	M *[]*MPATH,
	Plst *[]*PLIST,
	Plm *[]*PELM,
	Eqsys *EQSYS,
	Elout *[]*ELOUT,
	Elin *[]*ELIN,
) {
	var C *COMPNT
	var i, m, ncv int

	errkey := pathErrkey
	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "\n")
		for i := range Compnt {
			C = Compnt[i]
			fmt.Fprintf(Simc.stdout(), "name=%s Nin=%d  Nout=%d\n", C.Name, C.Nin, C.Nout)
		}
	}

	refs := b.refs()

	// C版の関数スコープ変数に対応する引き継ぎ状態。
	//   iPlist … 末端経路の既定名 `Path<N>` の通し番号。SYSPTHセクション全体で通し
	//   id     … 末端経路内の要素番号(カロリーメータの参照位置)。末端経路ごとに0に戻る
	//   ci/co  … 経路要素の入口・出口識別記号。`<名前>:<補助情報>` 形式では代入されず
	//            直前の要素の値を引き継ぐ(dto_path.go「既知の差異」参照)
	iPlist := 0
	id := 0
	ci, co := ELIO_SPACE, ELIO_SPACE

	for _, sp := range b.SystemPaths.items {
		Mpath := NewMPATH()

		Mpath.Name = sp.Name            // 経路名称
		Mpath.NGv = 0                   // ガス導管数
		Mpath.Ncv = 0                   // 制御弁数
		Mpath.Plist = make([]*PLIST, 0) // 末端経路

		// システムの分類（A：空調・暖房システム、D：給湯システム）
		if len(sp.System) > 0 {
			Mpath.Sys = sp.System[0]
		}
		// 循環、通過流体の種類（W：水系統、A：空気系統で温・湿度とも計算、a：空気系統で温度のみ計算）
		// C版は先頭の1文字を使い、W・A・a 以外(-f の書き忘れを含む)でもそのまま続けて
		// 比熱が -9999 の流体として計算する(spcheat)。Go 版は入力エラー。
		if sp.Fluid != FluidWater && sp.Fluid != FluidAir && sp.Fluid != FluidAirTemp {
			if sp.Fluid == "" {
				inputErrorExit(Simc.msg(), "<"+errkey+">", fmt.Sprintf("%s: 流体の種類 -f がありません(W・A・a のどれか)", sp.Name), 1)
			}
			inputErrorExit(Simc.msg(), "<"+errkey+">", fmt.Sprintf("%s -f %s: 流体の種類は W・A・a のどれかにしてください", sp.Name, sp.Fluid), 1)
		}
		Mpath.Fluid = FliudType(sp.Fluid[0])

		for _, br := range sp.Branches {

			Plist := NewPLIST()
			Plist.Plistname = fmt.Sprintf("Path%d", iPlist) // 末端経路名(既定)
			Plist.Pelm = make([]*PELM, 0, 10)               // 機器のリスト
			iPlist++

			if br.Name != "" {
				// 末端経路名称の指定で既定名を上書きする
				Plist.Plistname = br.Name
			}

			// 流量の計算に使用される係数
			if br.Flow != nil {
				Plist.Go = resolvePathFlow(br.Flow, refs, Simc, Compnt, Wd, Schdl)
				if Simc.Debug && Plist.Go != nil {
					fmt.Fprintf(Simc.stdout(), "Go=%f\n", *Plist.Go)
				}
			}

			// 流量比率
			if br.Rate != nil {
				// 流量比率設定フラグのセット
				Mpath.Rate = true
				Plist.Rate = resolvePathFlow(br.Rate, refs, Simc, Compnt, Wd, Schdl)
				if Simc.Debug && Plist.Rate != nil {
					fmt.Fprintf(Simc.stdout(), "rate=%f\n", *Plist.Rate)
				}
			}

			for _, nd := range br.Nodes {
				elName := refs.elementName(nd.Element) // SYSCMP の要素名

				//
				// 経路要素の入口・出口識別記号を決める(C版の carry-over を再現)
				//
				if nd.Label != nil {
					// `LD:xxx` 形式。ci/co は代入されず直前の値を引き継ぐ。
					Plist.Name = elName + ":" + *nd.Label
				} else if nd.Port != "" {
					// `LD[r]` 形式
					co, ci = ELIOType(nd.Port[0]), ELIOType(nd.Port[0])
				} else {
					// `LD` 形式
					co, ci = ELIOType(0), ELIOType(0)
				}

				// SYSCMPで定義したシステム要素名から機器を探す
				//
				// NOTE: C版は見つからないと Errprint を出してこの要素を捨てるが、
				// Go版は FindComponent が error を返し panic する
				// (DTO化前からの挙動を維持。dto_path.go「既知の差異」参照)。
				err := 1
				_, cmp, er := FindComponent(elName, Compnt)
				if er != nil {
					// C版は Errprint(1, errkey, elm) を出してこの要素を捨てて続行する(後で落ちることがある)。
					// Go 版は同じ文言を出して入力エラーとして打ち切る。
					inputErrorExit(Simc.msg(), errkey, elName, 1)
				}
				err = 0

				// 機器の種類に応じた処理分け
				//
				if cmp.Eqptype == FLIN_TYPE && len(Plist.Pelm) == 0 {
					// 経路の先頭が流入境界条件である場合、経路の種類は流入境界条件である。
					Plist.Type = IN_LPTP
				} else if cmp.Eqptype == VALV_TYPE || cmp.Eqptype == TVALV_TYPE {
					// バルブが見つかったので、後の処理のために経路と機器に相互参照を付与する
					Plist.Nvalv++
					Plist.Valv = cmp.Eqp.(*VALV)
					Plist.Valv.Plist = Plist // 逆参照
				} else if cmp.Eqptype == OMVAV_TYPE {
					// OMバルブが見つかったので、後の処理のために経路と機器に相互参照を付与する
					// Satoh OMVAV 2010/12/16
					Plist.NOMVAV++
					Plist.OMvav = cmp.Eqp.(*OMVAV)
					Plist.OMvav.Plist = Plist // 逆参照
				} else if cmp.Eqptype == VAV_TYPE || cmp.Eqptype == VWV_TYPE {
					/*---- Satoh Debug VAV  2000/12/6 ----*/
					// VAVユニットが見つかったが、見つかった数だけ記録する。
					Plist.Nvav++
				} else if cmp.Eqptype == QMEAS_TYPE {
					/*---- Satoh Debug QMEAS  2003/6/2 ----*/
					// カロリーメータが見つかったので、後の処理のために経路と機器に相互参照を付与する
					// ただし、単一のカロリーメータは、3種類の値を同時に参照できるため注意する。
					Qmeas := cmp.Eqp.(*QMEAS)
					switch co {
					case ELIO_G:
						Qmeas.G = &Plist.G
						Qmeas.PlistG = Plist
					case ELIO_H:
						Qmeas.PlistTh = Plist
						Qmeas.Nelmh = id
					case ELIO_C:
						Qmeas.PlistTc = Plist
						Qmeas.Nelmc = id
					default:
						// NOTE: オリジナルコードではこのelseはない(C版は未設定のまま続行して落ちる)。
						inputErrorExit(Simc.msg(), errkey, elName, 1)
					}
				} else if cmp.Eqptype == STANK_TYPE {
					// 蓄熱槽が見つかった
					if nd.BatchSchedule != "" {
						Plist.Batch = true
						stank := cmp.Eqp.(*STANK)
						swName := refs.switchName(nd.BatchSchedule)
						iswc, err := idscw(swName, Schdl.Scw, "", Simc.msg())
						if err != nil {
							// C版は切替スケジュールが無くても黙って続け、バッチ運転の時刻に NULL を読んで落ちる
							// (Go 版の旧実装は Contlschdlr で panic)。
							inputErrorExit(Simc.msg(), "<"+errkey+">", fmt.Sprintf("%s %s/%s: バッチ運転の切替スケジュール %s がありません", Mpath.Name, elName, swName, swName), 1)
						}
						set := false
						for i := 0; i < stank.Nin; i++ {
							if stank.Pthcon[i] == co {
								// C版: stank->batchcon[i] = Schdl->isw + iswc; (値ではなくポインタ。毎時の切替を読む)
								stank.Batchcon[i] = &Schdl.Isw[iswc]
								set = true
							}
						}
						if !set {
							// 槽の流入出口の識別記号([r] など)が合わない。バッチ運転の切替が結び付かない
							inputErrorExit(Simc.msg(), "<"+errkey+">", fmt.Sprintf("%s %s/%s: 蓄熱槽のバッチ運転を指定する流入出口[記号]が槽の -S の指定と合いません", Mpath.Name, elName, swName), 1)
						}
					}
				}

				// バルブ、カロリーメータは末端経路ごとに1つまでのようだ
				// その他の要素は複数存在しても良い。
				if cmp.Eqptype != VALV_TYPE && cmp.Eqptype != TVALV_TYPE &&
					cmp.Eqptype != QMEAS_TYPE && cmp.Eqptype != OMVAV_TYPE {

					Pelm := NewPELM()
					Pelm.Out = nil
					Pelm.Cmp = cmp
					Pelm.Ci = ci
					Pelm.Co = co

					Plist.Pelm = append(Plist.Pelm, Pelm)
					*Plm = append(*Plm, Pelm)
				}

				if cmp.Eqptype != VALV_TYPE && cmp.Eqptype != TVALV_TYPE &&
					cmp.Eqptype != QMEAS_TYPE && cmp.Eqptype != DIVERG_TYPE &&
					cmp.Eqptype != CONVRG_TYPE && cmp.Eqptype != DIVGAIR_TYPE &&
					cmp.Eqptype != CVRGAIR_TYPE && cmp.Eqptype != OMVAV_TYPE {
					id++
				}

				Errprint(Simc.msg(), err, errkey, elName)

				if Simc.Debug {
					fmt.Fprintf(Simc.stdout(), "<<Pathdata>> Mp=%s  elm=%s Npelm=%d\n", Mpath.Name, elName, len(*Plm))
				}
			}

			if len(Plist.Pelm) == 0 {
				// 要素を1つも持たない末端経路(C版は未初期化の先頭要素を読む)
				inputErrorExit(Simc.msg(), errkey, Mpath.Name, 1)
			}
			*Plst = append(*Plst, Plist)
			Mpath.Plist = append(Mpath.Plist, Plist)

			Plist.Mpath = Mpath // 子→親の逆参照
			id = 0
		}
		if len(Mpath.Plist) == 0 {
			// 末端経路を1つも持たない経路(C版は未初期化の末端経路を読む)
			inputErrorExit(Simc.msg(), errkey, Mpath.Name, 1)
		}

		if Simc.Debug {
			// 読み取ったMPATHの順番と流体種別を表示
			fmt.Fprintf(Simc.stdout(), "<<Pathdata>>  Mpath=%d fliud=%c\n", len(*M), Mpath.Fluid)
		}

		// 流体種別が空気の場合: 空気系統用の絶対湿度経路へのコピーを行う必要がある
		if Mpath.Fluid == AIR_FLD {
			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "<<Pathdata  a>> Mp=%s  Npelm=%d\n", Mpath.Name, len(*Plm))
			}

			// 空気温度用の経路を追加
			*M = append(*M, Mpath)

			// 空気系統用の絶対湿度経路へのコピー
			Mpath_x := plistcpy(Mpath, Plm, Plst, Compnt)
			*M = append(*M, Mpath_x)
		} else {
			*M = append(*M, Mpath)
		}
	}

	if Simc.Debug {
		if len(*M) > 0 {
			plistprint(Simc.stdout(), *M, *Plm, *Elout, *Elin)
		}

		fmt.Fprintf(Simc.stdout(), "SYSPTH  Data Read end\n")
		fmt.Fprintf(Simc.stdout(), "Nmpath=%d\n", len(*M))
	}

	/* ============================================================================ */

	// すべてのMPATHについてのループ
	for i, Mpath := range *M {
		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "1----- MAX=%d  i=%d\n", len(*M), i)
		}

		ncv = 0

		// 利用者が書いた経路の流体 -f(流入境界 FLI の置き場所の検査と案内に使う。Go 独自)
		decl := mpathDeclaredFluid(Mpath)

		//
		// --- pelmci or pelmco を呼び出す----
		//
		for j, Plist := range Mpath.Plist {

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "eepath.c  Mpath->Nlpath=%d\n", len(Mpath.Plist))
				fmt.Fprintf(Simc.stdout(), "<<Pathdata>>  i=%d Mpath=%d  j=%d Plist=%d\n", i, i, j, j)
			}

			for m, Pelm := range Plist.Pelm {

				if Simc.Debug {
					fmt.Fprintf(Simc.stdout(), "<<Pathdata>>  m=%d  pelm=%d  %s\n", m, m, Pelm.Cmp.Name)
					fmt.Fprintf(Simc.stdout(), "MAX=%d  m=%d\n", len(Plist.Pelm), m)
				}

				//
				// --- システム要素入出力端割当 ---
				//

				idci := true // システム要素入力端割当を行うか？
				idco := true // システム要素出力端割当を行うか？
				etyp := Pelm.Cmp.Eqptype

				if m == 0 && etyp == FLIN_TYPE {
					// 末端経路の先頭要素が*流入境界条件*である場合
					idci = false // 流入境界条件
				}

				if m == 0 && (etyp == CONVRG_TYPE || etyp == DIVERG_TYPE) {
					// 末端経路の先頭要素が*水*の合流または分岐である場合
					idci = false
				} else if m == 0 && (etyp == CVRGAIR_TYPE || etyp == DIVGAIR_TYPE) {
					// 末端経路の先頭要素が*空気*の合流または分岐である場合
					idci = false
				}

				if m == len(Plist.Pelm)-1 && (etyp == CONVRG_TYPE || etyp == DIVERG_TYPE) {
					// 末端経路の最後尾要素が*水*の合流または分岐である場合
					idco = false
				} else if m == len(Plist.Pelm)-1 && (etyp == CVRGAIR_TYPE || etyp == DIVGAIR_TYPE) {
					// 末端経路の最後尾要素が*空気*の合流または分岐である場合
					idco = false
				}

				if idci {
					// システム要素入力端割当
					pelmci(Mpath.Fluid, decl, Pelm, errkey, Simc.msg())
					if Pelm.In != nil {
						Pelm.In.Lpath = Plist
					}
				}

				if idco {
					// システム要素出力端割当
					pelmco(Mpath.Fluid, decl, Pelm, errkey, Simc.msg())

					if Pelm.Out != nil {
						Pelm.Out.Lpath = Plist
						Pelm.Out.Fluid = Mpath.Fluid
					}
				}
			}
		}

		if Simc.Debug {
			plistprint(Simc.stdout(), (*M)[i:i+1], *Plm, *Elout, *Elin)
			fmt.Fprintf(Simc.stdout(), "i=%d\n", i)
		}

		//
		// --- 貫流経路か循環経路かの判定 + 要素間の接続 ---
		//
		if len(Mpath.Plist) == 1 {
			//
			// 末端経路の数が1の場合
			//

			Plist := Mpath.Plist[0]

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "<<Pathdata>>   Plist->type=%c\n", Plist.Type)
			}

			if Plist.Type == IN_LPTP {
				Mpath.Type = THR_PTYP

				if Simc.Debug {
					fmt.Fprintf(Simc.stdout(), "<<Pathdata>>   Mpath->type=%c\n", Mpath.Type)
				}
			} else {
				Mpath.Type = CIR_PTYP
				Plist.Type = CIR_PTYP
				if len(Plist.Pelm) > 0 && Plist.Pelm[0].In != nil && Plist.Pelm[len(Plist.Pelm)-1].Out != nil {
					Plist.Pelm[0].In.Upo = Plist.Pelm[len(Plist.Pelm)-1].Out
				}
			}

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "<<Pathdata>> test end\n")
			}

			// 2番目以降の要素について
			for m = 1; m < len(Plist.Pelm); m++ {
				Pelm := Plist.Pelm[m]
				PelmPrev := Plist.Pelm[m-1]

				// 要素間の接続: 1つ前の要素の出力への参照を設定
				if Pelm.In != nil && PelmPrev.Out != nil {
					Pelm.In.Upo = PelmPrev.Out
				}
			}
		} else {
			//
			// 末端経路の数が2以上の場合
			//

			Mpath.Type = BRC_PTYP

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "<<Pathdata>> Mpath i=%d  type=%c\n", i, Mpath.Type)
			}

			for j, Plist := range Mpath.Plist {
				if len(Plist.Pelm) == 0 {
					// 要素を1つも持たない末端経路(C版は先頭要素の NULL を参照して落ちる)
					inputErrorExit(Simc.msg(), errkey, Mpath.Name, 1)
				}
				// 1. 先頭要素による判定
				//
				Pelm_0 := Plist.Pelm[0]
				etyp_0 := Pelm_0.Cmp.Eqptype

				if Simc.Debug {
					fmt.Fprintf(Simc.stdout(), "<<Pathdata>> Plist j=%d name=%s eqptype=%s\n", j, Pelm_0.Cmp.Name, etyp_0)
				}

				if etyp_0 == DIVERG_TYPE || etyp_0 == DIVGAIR_TYPE {
					// 先頭要素が水または空気の*分岐*である場合
					Plist.Type = DIVERG_LPTP
				}

				if etyp_0 == CONVRG_TYPE || etyp_0 == CVRGAIR_TYPE {
					// 先頭要素が水または空気の*合流*である場合
					Plist.Type = CONVRG_LPTP
					ncv++
				}

				// 2. 最後尾要素による判定
				//
				etyp_fin := Plist.Pelm[len(Plist.Pelm)-1].Cmp.Eqptype
				if etyp_fin != DIVERG_TYPE && etyp_fin != CONVRG_TYPE &&
					etyp_fin != DIVGAIR_TYPE && etyp_fin != CVRGAIR_TYPE {
					// 最後尾要素が水または空気の分岐または合流である場合
					Plist.Type = OUT_LPTP
				}

				// 2番目以降の要素について
				for m := 1; m < len(Plist.Pelm); m++ {
					Pelm := Plist.Pelm[m]
					PelmPrev := Plist.Pelm[m-1]

					// 要素間の接続: 1つ前の要素の出力への参照を設定
					// (pelmci/pelmco が入出力端を割り当てられなかった要素は、末端経路が
					// 1本の場合と同じく接続しない。C版は警告して続行する)
					if Pelm.In != nil && PelmPrev.Out != nil {
						Pelm.In.Upo = PelmPrev.Out
					}
				}

				if Simc.Debug {
					fmt.Fprintf(Simc.stdout(), "<<Pathdata>> Plist MAX=%d  j=%d  type=%c\n", len(Mpath.Plist), j, Plist.Type)
				}
			}
		}
		Mpath.Ncv = ncv

		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "2----- MAX=%d  i=%d\n", len(*M), i)
		}
	}

	if Simc.Debug {
		if len(*M) > 0 {
			mpi := *M
			plistprint(Simc.stdout(), mpi, *Plm, *Elout, *Elin)
		}
	}

	// バルブがモニターするPlistの検索
	Valvinit(Eqsys.Valv, *M)

	// 未知流量等の構造解析
	pflowstrct(*M, Simc.msg())

	if Simc.Debug {
		if len(*M) > 0 {
			plistprint(Simc.stdout(), *M, *Plm, *Elout, *Elin)
		}
	}

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "\n")
		for i = range Compnt {
			C := Compnt[i]
			fmt.Fprintf(Simc.stdout(), "name=%s Nin=%d  Nout=%d\n", C.Name, C.Nin, C.Nout)
		}
	}
}

// resolvePathFlow は末端経路の `(<流量>)` / `[<流量比率>]` を値へのポインタに解決する。
//
// 数値ならその値を指す新しいポインタを作り、参照なら名前に戻して(refs)
// 設定値スケジュール(`&Schdl.Val[j]`)→ `envptr` の順に引き当てる(C版と同じ)。
// 値も参照も無い FlowSpec は空の名前として引く(lower が書く `()` と同じ)。
func resolvePathFlow(f *FlowSpec, refs *lowerer, Simc *SIMCONTL, Compnt []*COMPNT, Wd *WDAT, Schdl *SCHDL) *float64 {
	if f == nil {
		return nil
	}

	if f.Value != nil {
		return CreateConstantValuePointer(*f.Value)
	}

	var name string
	if f.Ref != nil {
		name = refs.varName(*f.Ref)
	}

	// 設定値スケジュールの検索
	if j, err := idsch(name, Schdl.Sch, "", Simc.msg()); err == nil {
		// 設定値スケジュールが見つかったので、スケジュール設定値へのポインタを指定
		return &Schdl.Val[j]
	}

	if strings.HasSuffix(name, "]") {
		// `[<名前>]` の流量比率。C版は `)` までを名前として読む(`]` が名前に残る)ので
		// スケジュールが見つからず、警告のあと流量比率なしで続ける。Go 版は入力エラー。
		inputErrorExit(Simc.msg(), "<"+pathErrkey+">", fmt.Sprintf("流量比率 [%s: 流量比率にはスケジュール名を書けません(C版は ] まで名前として読むので見つかりません)。数値で書いてください", name), 1)
	}
	v := envptrValue(name, Simc, Compnt, Wd, nil)
	if v == nil {
		// 名前が解決できない(C版は envptr のメッセージのあと NULL のまま続行する)。
		// Go 版は envptr の表示を出さず、このメッセージだけで止める
		inputErrorExit(Simc.msg(), "<"+pathErrkey+">", fmt.Sprintf("流量 (%s) / [%s]: 数値でも、設定値スケジュール・変数の名前でもありません", name, name), 1)
	}
	return v
}

/*
Mpathcount (Main Path Count)

この関数は、入力ファイルから読み込まれるシステム経路（`MPATH`）の総数をカウントします。

建築環境工学的な観点:
  - **システム経路の総数把握**: 建物のエネルギーシミュレーションでは、
    熱媒が流れる複数のシステム経路（空調系統、給湯系統など）をモデル化します。
    この関数は、入力ファイル内の区切り文字（`;`）を数えることで、
    システム経路の総数を把握します。
  - **シミュレーションの準備**: システム経路の総数を事前に把握することで、
    シミュレーションに必要なメモリ領域を確保したり、
    計算ループの回数を決定したりすることができます。

この関数は、建物のエネルギーシミュレーションにおいて、
システム構成を正確にモデル化し、
エネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
func Mpathcount(fi *EeTokens, Pl *int) int {
	var N int
	var ad int
	var s string

	ad = fi.GetPos()
	*Pl = 0

	for fi.IsEnd() == false {
		s = fi.GetToken()

		if s == "*" {
			break
		}

		if s == ";" {
			N++
		}

		if s == ">" {
			*Pl++
		}
	}

	*Pl /= 2

	fi.RestorePos(ad)

	return N
}

/*
Plcount (Path List Count)

この関数は、入力ファイルから読み込まれる末端経路（`PLIST`）の総数をカウントします。

建築環境工学的な観点:
  - **末端経路の総数把握**: 建物のエネルギーシミュレーションでは、
    システム経路を構成する複数の末端経路をモデル化します。
    この関数は、入力ファイル内の区切り文字（`;`）と（`>`）を数えることで、
    末端経路の総数を把握します。
  - **シミュレーションの準備**: 末端経路の総数を事前に把握することで、
    シミュレーションに必要なメモリ領域を確保したり、
    計算ループの回数を決定したりすることができます。

この関数は、建物のエネルギーシミュレーションにおいて、
システム構成を正確にモデル化し、
エネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
func Plcount(fi *EeTokens, N []int) {
	i := 0
	M := 0
	ad := fi.GetPos()

	for fi.IsEnd() == false {
		s := fi.GetToken()

		if s == "*" {
			break
		}

		if s == ";" {
			N[M] = i
			M++
			i = 0
		}

		if s == ">" {
			i++
			fi.GetToken() // skip next token
		}
	}

	// Print the contents of the N slice for debugging purposes
	// for i := 0; i < len(*N); i++ {
	// 	fmt.Printf("i=%d pl=%d\n", i, (*N)[i])
	// }

	fi.RestorePos(ad)
}

/*
Pelmcount (Path Element Count)

この関数は、入力ファイルから読み込まれる経路要素（`PELM`）の総数をカウントします。
特に、流体が空気であって温・湿度の両方を計算する場合には、
経路を複製して1経路を2経路分としてカウントします。

建築環境工学的な観点:
  - **経路要素の総数把握**: 建物のエネルギーシミュレーションでは、
    末端経路を構成する複数の経路要素（機器）をモデル化します。
    この関数は、入力ファイル内の経路要素の総数を把握します。
  - **熱湿気同時交換の考慮**: 流体が空気であって温・湿度の両方を計算する場合には、
    温度経路と湿度経路を別々にモデル化する必要があるため、
    経路要素の数を2倍としてカウントします。
    これにより、熱湿気同時交換を正確にモデル化できます。
  - **シミュレーションの準備**: 経路要素の総数を事前に把握することで、
    シミュレーションに必要なメモリ領域を確保したり、
    計算ループの回数を決定したりすることができます。

この関数は、建物のエネルギーシミュレーションにおいて、
システム構成を正確にモデル化し、
エネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
func Pelmcount(fi *EeTokens) int {
	ad := fi.GetPos()
	i := 1
	N := 0

	for fi.IsEnd() == false {
		s := fi.GetToken()
		i = 1

		if s == "*" {
			break
		}

		for fi.IsEnd() == false {
			s = fi.GetToken()

			if s == ";" {
				break
			}

			if s == "-f" {
				// 循環、通過流体の種類（水系統、空気系統の別）
				t := fi.GetToken()

				if t == "W" || t == "a" {
					// W：水系統、a：空気系統で温度のみ計算
					i = 1
				} else {
					// A：空気系統で温・湿度とも計算
					i = 2 // 温・湿度に分けるので2経路としてカウントする
				}
			}

			if s == "-sys" {
				// `A` or `D`. システムの分類（A：空調・暖房システム、D：給湯システム）
				fi.GetToken()
			}

			if s != ">" && s[:1] != "(" && s[:1] != "-" && s[:1] != ";" {
				N += i
			}
		}
	}

	fi.RestorePos(ad)
	return N
}

/***********************************************************************/

/*
Elcount (Element Count for Inputs and Outputs)

この関数は、全てのコンポーネント（機器）の入出力要素（`ELIN`, `ELOUT`）の総数をカウントします。

建築環境工学的な観点:
  - **入出力要素の総数把握**: 建物のエネルギーシミュレーションでは、
    各機器の入出力要素をモデル化し、
    機器間の接続や熱媒の流れを追跡します。
    この関数は、全ての機器の入出力要素の総数を把握します。
  - **特殊な機器の考慮**: `HCLOADW_TYPE`（冷・温水コイル）や`THEX_TYPE`（全熱交換器）のように、
    入出力要素の数が特殊な機器の場合、
    その特性を考慮してカウントを行います。
  - **シミュレーションの準備**: 入出力要素の総数を事前に把握することで、
    シミュレーションに必要なメモリ領域を確保したり、
    計算ループの回数を決定したりすることができます。

この関数は、建物のエネルギーシミュレーションにおいて、
システム構成を正確にモデル化し、
エネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
func Elcount(C []*COMPNT) (int, int) {
	var Nelout, Nelin int = 0, 0

	for i := range C {
		e := C[i].Eqptype
		Nelout += C[i].Nout
		Nelin += C[i].Nin

		if e == HCLOADW_TYPE {
			Nelin += 8
		} else if e == THEX_TYPE {
			Nelout += 4
			Nelin += 14
		}
	}

	Nelout *= 4
	Nelin *= 4

	return Nelout, Nelin
}

/*
FindComponent (Find Component by Name)

この関数は、与えられた名称（`name`）に基づいて、
コンポーネントのリスト（`Compnt`）から該当するコンポーネントを検索します。

建築環境工学的な観点:
  - **コンポーネントの参照**: 建物のエネルギーシミュレーションでは、
    様々なコンポーネントが相互に接続され、熱や空気、水などをやり取りします。
    この関数は、あるコンポーネントが別のコンポーネントを参照する際に、
    その名称に基づいて対象のコンポーネントを効率的に見つけ出すために用いられます。
  - **システム構成の動的な構築**: シミュレーションモデルを構築する際、
    コンポーネント間の接続関係は、入力ファイルから読み込まれる名称に基づいて動的に設定されます。
    この関数は、その動的な接続を可能にするための基本的な検索機能を提供します。

この関数は、建物のエネルギーシミュレーションにおいて、
コンポーネント間の接続関係を確立し、
システム全体の熱・空気・水の流れをモデル化するための重要な役割を果たします。
*/
func FindComponent(name string, Compnt []*COMPNT) (int, *COMPNT, error) {
	for i := range Compnt {
		cmp := Compnt[i]
		if cmp.Name == name {
			return i, cmp, nil
		}
	}
	return -1, nil, fmt.Errorf("Component [%s] not found", name)
}

/*
CreateConstantValuePointer (Create Pointer to Constant Value)

この関数は、与えられた定数値（`constValue`）へのポインターを作成します。

建築環境工学的な観点:
  - **定数値の参照**: シミュレーションモデルでは、
    定数として扱われる値（例: 固定流量、固定温度）が多数存在します。
    この関数は、これらの定数値をポインターとして扱うことで、
    他の変数と同じように参照できるようにします。
  - **柔軟なデータ管理**: 定数値をポインターとして扱うことで、
    後からその値を変更する必要が生じた場合でも、
    ポインターが指す先の値を変更するだけで済み、
    コードの修正を最小限に抑えることができます。

この関数は、建物のエネルギーシミュレーションにおいて、
データの管理を柔軟に行い、
シミュレーションモデルの構築を支援するための重要な役割を果たします。
*/
func CreateConstantValuePointer(constValue float64) *float64 {
	val := new(float64)
	*val = constValue
	return val
}

// pathConnectSide は機器の出入口(1組)の表示名と、その出入口に属する出口(ELOUT)の識別子。
type pathConnectSide struct {
	label string
	ids   []ELIOType
}

// pathConnectSides は出入口のつながりを確かめる機器の種別ごとの出入口の組(Go 独自)。
// STANK は出入口がカタログで決まるので、出口の識別子ごとに1組とする(pathConnectCheck)。
var pathConnectSides = map[EqpType][]pathConnectSide{
	HCCOIL_TYPE:    {{"空気側", []ELIOType{ELIO_t, ELIO_x}}, {"水側", []ELIOType{ELIO_W}}},
	HEXCHANGR_TYPE: {{"低温側 [C]", []ELIOType{ELIO_C}}, {"高温側 [H]", []ELIOType{ELIO_H}}},
	THEX_TYPE:      {{"排気側 [E]", []ELIOType{ELIO_E, ELIO_e}}, {"給気側 [O]", []ELIOType{ELIO_O, ELIO_o}}},
	EVAC_TYPE:      {{"Dry 側 [D]", []ELIOType{ELIO_D, ELIO_d}}, {"Wet 側 [W]", []ELIOType{ELIO_V, ELIO_v}}},
	STHEAT_TYPE:    {{"", []ELIOType{ELIO_t, ELIO_x}}},
	DESI_TYPE:      {{"", []ELIOType{ELIO_t, ELIO_x}}},
}

/*
pathConnectCheck は SYSPTH を読み終えた段階で、機器の出入口が経路につながっているかを確かめる
(Go 独自。buildModel の SYSPTH で buildPath(C版 Pathdata)の直後、Thexelm 等の変数割当や
Mecsinit の前に呼ぶ)。

出入口がどの経路にもつながっていない機器は、C版では出口の流体が未設定(' ')のまま計算に入り、
比熱 -9999 で計算を続けたり(spcheat の警告)、NULL を参照して落ちたりする。Go 版はここで止める。
止めるのは C版で正しく計算できない形だけで、C版で正しく動く形は受け付ける:

  - THEX・STANK・STHEAT・DESICCANT: すべての出入口が経路につながっていること
    (使わない機器として SYSCMP に置いただけの場合も、C版は落ちるか spcheat の警告を出す)。

  - HCC・HEX: 片側だけつながっているのは誤り。どの経路にも置いていない機器は C版でも
    計算に入らない(運転されない)ので受け付ける。

  - EVPCOOLING: Dry 側 [D] だけをつなぎ Wet 側 [W] をつながないのは誤り(C版は Evaccfv の
    連立方程式が解けずに止まる)。Wet 側だけ、またはどちらもつながない形は C版で正しく動く。

  - QMEAS: 流量 [G]・高温側 [H]・低温側 [C] のすべてを経路に置くこと(pathConnectQmeas。
    どれかが欠けると C版は Qmeaselm で NULL を参照して落ちる)。

これ以外の機器(BOI・PUMP・PIPE・HCLD 等)は出入口が1組か、片側だけでも C版で正しく動く。
どの経路にも置いていない機器は pathUnusedWarn が警告する。
*/
func pathConnectCheck(Compnt []*COMPNT, ferr msgOut) {
	for _, c := range Compnt {
		if c.Eqptype == QMEAS_TYPE {
			pathConnectQmeas(c, ferr)
			continue
		}
		sides, ok := pathConnectSides[c.Eqptype]
		if c.Eqptype == STANK_TYPE {
			ok = true
			sides = nil
			for _, eo := range c.Elouts {
				sides = append(sides, pathConnectSide{fmt.Sprintf("[%c]", eo.Id), []ELIOType{eo.Id}})
			}
		}
		if !ok {
			continue
		}

		var missing []string
		connected := 0
		wetMissing := false
		for _, side := range sides {
			on := true
			for _, eo := range c.Elouts {
				for _, id := range side.ids {
					if eo.Id == id && eo.Lpath == nil {
						on = false
					}
				}
			}
			if on {
				connected++
			} else {
				missing = append(missing, side.label)
				if c.Eqptype == EVAC_TYPE && side.ids[0] == ELIO_V {
					wetMissing = true
				}
			}
		}
		if len(missing) == 0 {
			continue
		}

		hint := ""
		switch c.Eqptype {
		case HCCOIL_TYPE, HEXCHANGR_TYPE:
			if connected == 0 {
				continue
			}
			hint = "(片側だけでは計算できません。両側をそれぞれの経路に置いてください)"
		case EVAC_TYPE:
			if !wetMissing || connected == 0 {
				continue
			}
			hint = "(Dry 側 [D] だけでは計算できません)"
		}

		where := strings.Join(missing, "・")
		if where != "" {
			where = " " + where + " の"
		}
		inputErrorExit(ferr, "<"+pathErrkey+">",
			fmt.Sprintf("%s %s の%s出入口が SYSPTH のどの経路にもつながっていません%s", c.Eqptype, c.Name, where, hint), 1)
	}
}

// pathConnectQmeas はカロリーメータ QMEAS の流量 [G]・高温側 [H]・低温側 [C] がすべて経路に
// 置かれているかを確かめる(pathConnectCheck から呼ぶ Go 独自の補助関数)。
// どれかが欠けると C版は Qmeaselm で NULL の経路を参照して落ちる(どの経路にも置かない場合を含む)。
func pathConnectQmeas(c *COMPNT, ferr msgOut) {
	q, ok := c.Eqp.(*QMEAS)
	if !ok {
		return
	}
	var missing []string
	if q.PlistG == nil {
		missing = append(missing, "流量 [G]")
	}
	if q.PlistTh == nil {
		missing = append(missing, "高温側 [H]")
	}
	if q.PlistTc == nil {
		missing = append(missing, "低温側 [C]")
	}
	if len(missing) == 0 {
		return
	}
	inputErrorExit(ferr, "<"+pathErrkey+">",
		fmt.Sprintf("%s %s の %s が SYSPTH のどの経路にも置かれていません(カロリーメータは %s[G]・%s[H]・%s[C] をそれぞれ経路に置いてください)",
			c.Eqptype, c.Name, strings.Join(missing, "・"), c.Name, c.Name, c.Name), 1)
}

/*
pathUnusedWarn は SYSCMP で定義したのに SYSPTH のどの経路にも置いていない要素を、1要素につき1行の
警告(Eprint。標準出力とログ)で知らせる(Go 独自。buildModel の SYSPTH で pathConnectCheck の
直後に1回だけ呼ぶ。計算は続ける)。

C版はこのような要素を黙って計算から外す(出口が経路に属さないので連立方程式に入らない)。
入力の書き忘れに気づけるように、Go 版は警告だけ出す(出力 .es は変わらない)。
次の形は、ここに来る前に入力エラーになる(警告は出ない):
  - 弁 V・VT をどの経路にも置かない(buildPath の Valvinit。C版は NULL を参照して落ちる)。
  - 出入口の一部だけがつながっていない機器、どの経路にも置かない THEX・STANK・STHEAT・
    DESICCANT・QMEAS(pathConnectCheck)。

対象は SYSCMP に書いた要素(Building.Components。三方弁 `(<弁1> <弁2>)` は2つとも)で、
次は対象にしない:
  - 室 ROOM・放射パネル RPNL: 建物側(ROOM)から作られる要素で、経路に置かないのが普通
    (SYSCMP の `<室名> -Nin n` の行は室の給気口の数を与えるだけで、要素を作らない)。
  - 組み込みの流入境界 _OA(外気)・_CW(給水): SYSCMP に書かなくても必ず存在する。
  - 空気の分岐・合流 BA・CA の湿度用の写し `<名前>.x`: Compodata が自動で作る要素。
  - 太陽電池 PV: 熱媒の出入口を持たず、経路に置かずに計算する機器。
*/
func pathUnusedWarn(b *Building, Compnt []*COMPNT, ferr msgOut) {
	refs := b.refs()
	placed := make(map[string]bool)
	for _, sp := range b.SystemPaths.items {
		for _, br := range sp.Branches {
			for _, nd := range br.Nodes {
				placed[refs.elementName(nd.Element)] = true
			}
		}
	}

	for _, c := range b.Components.items {
		for _, name := range []string{c.Name, c.PairName} {
			if name == "" || placed[name] {
				continue
			}
			_, cmp, err := FindComponent(name, Compnt)
			if err != nil || cmp.Eqptype == ROOM_TYPE || cmp.Eqptype == RDPANEL_TYPE || cmp.Eqptype == PV_TYPE {
				continue
			}
			Eprint(ferr, "<"+pathErrkey+">",
				fmt.Sprintf("%s %s は SYSCMP で定義されていますが、SYSPTH のどの経路にも置かれていないので計算に使われません", cmp.Eqptype, name))
		}
	}
}
