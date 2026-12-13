//This file is part of EESLISM.
//
//Foobar is free software : you can redistribute itand /or modify
//it under the terms of the GNU General Public License as published by
//the Free Software Foundation, either version 3 of the License, or
//(at your option) any later version.
//
//Foobar is distributed in the hope that it will be useful,
//but WITHOUT ANY WARRANTY; without even the implied warranty of
//MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.See the
//GNU General Public License for more details.
//
//You should have received a copy of the GNU General Public License
//along with Foobar.If not, see < https://www.gnu.org/licenses/>.

/*  eqcadat.c  */

package eeslism

import (
	"fmt"
	"strings"
)

/*
Eqcadata (Equipment Catalog Data Input)

この関数は、様々な種類の設備機器（冷温水コイル、ボイラー、太陽熱集熱器、ポンプ、ファンなど）の
カタログデータを読み込み、それぞれの機器タイプに応じた構造体に格納します。
これは、建物のエネルギーシミュレーションにおいて、
多様な設備機器の性能をモデル化し、システム全体のエネルギー消費量を評価するために不可欠です。

建築環境工学的な観点:
  - **多様な設備機器のモデル化**: 建物には、空調、給湯、換気、照明、再生可能エネルギーなど、
    様々な目的の設備機器が導入されます。
    この関数は、これらの多様な機器の性能特性を統一的に管理し、
    シミュレーションモデルに組み込むための基盤を提供します。
    各機器タイプ（`HCCOIL_TYPE`, `BOILER_TYPE`, `COLLECTOR_TYPE`など）ごとに、
    対応するデータ読み込み関数（`Hccdata`, `Boidata`, `Colldata`など）を呼び出しています。
  - **機器性能のデータベース**: この関数は、実質的に建物の設備機器に関するデータベースを構築します。
    各機器の定格能力、効率、部分負荷特性、制御方法などの情報が格納され、
    シミュレーションの際に参照されます。
    これにより、特定の機器を選定した場合のエネルギー消費量や、
    システム全体の性能を評価できます。
  - **システム設計の柔軟性**: 様々な機器タイプに対応できることで、
    建物の用途や規模、地域の気候条件に応じた最適な設備システムを設計する際の柔軟性が高まります。
    例えば、高効率な機器の導入効果を検証したり、
    異なる熱源や熱搬送方式を比較検討したりすることが可能になります。
  - **部分負荷特性の考慮**: `Eqcat.Rfcmp`（圧縮機特性）や`Eqcat.Pfcmp`（ポンプ・ファンの部分負荷特性）を読み込むことで、
    機器が定格運転時だけでなく、部分負荷時にもどのように性能が変化するかをモデル化できます。
    実際の建物では、機器が定格能力で運転される時間は限られているため、
    部分負荷特性の考慮はエネルギー消費量予測の精度向上に不可欠です。

この関数は、建物のエネルギーシミュレーションにおいて、
多様な設備機器の性能を正確にモデル化し、
システム全体のエネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
// 処理は次の2つに分割されている(doc/library_api_design.md 判断1)。
//
//	parseEqcat : EQPCAT セクションのトークン列 → EqcatInput (DTO)
//	buildEqcat : DTO → EQCAT (内部モデル)
//
// 参照カタログ(reflist.efl / pumpfanlst.efl)は内容を parse して
// **値のまま** buildEqcat に渡す(WALL の材料カタログと同じ形)。
// `EqcatInput.Compressors` / `.PumpFanCurves` に同じものを置けるので、
// `buildEqcat(in, nil, nil, Eqcat)` と書けばファイルシステムに一切触れずに
// 機器カタログを構築できる。
//
// 引数 Simc は入力エラーメッセージ(Eprint)の出力先 Simc.Ferr にだけ使う
// (REFA の定格能力ブロックの持ち越しに使っていた static 相当の状態は
// parseEqcat のローカル変数になった)。
func Eqcadata(Simc *SIMCONTL, f *EeTokens, Eqcat *EQCAT, efl_path string) {
	// 圧縮機特性リストを reflist.efl から、
	// ポンプ・ファンの部分負荷特性の近似式係数を pumpfanlst.efl から読み取る。
	efl := Simc.files.catalogFS(efl_path)
	buildEqcat(parseEqcat(f, Simc.msg()), Refcmpdat(efl, Simc.msg()), PFcmpdata(efl, Simc.msg()), Eqcat, Simc.msg())
}

// parseEqcat は EQPCAT セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、既定値の適用・未入力を表す番兵値(FNAN/INAN)の代入・
// 参照カタログの名前解決・派生量の計算は一切行わない(buildEqcat の担当)。
//
// 行頭の機器種別キーワードで分岐し、`;` までを1エントリとして読む。
func parseEqcat(f *EeTokens, ferr msgOut) *EqcatInput {
	var (
		s  string
		ce int
		E  string
	)

	in := new(EqcatInput)

	dsn := "Eqcadata"
	E = fmt.Sprintf(ERRFMT, dsn)

	// REFA の「いま読んでいる定格能力ブロック」を指すカーソル。
	// C 版は static 変数で持っており、エントリをまたいで持ち越される。
	var refaCur *RefaRating

	// 入力エラー時の診断出力。C 版 mceqcadat.c は機器種別ごとに
	//   ・`printf(ERRFMT形式, 問題のトークン)`   … PV / PIPE / DUCT / STANK /
	//                                              HEX / PUMP / FAN / REFA /
	//                                              HCC / BOILER
	//   ・`printf(ERRFMT形式, 機器種別キーワード)` … COL / ACOL のみ
	//   ・`Eprint("<Eqcadata> XXX", 問題のトークン)` … VAV / VWV / OMVAV / OAVAV /
	//                                                 STHEAT / THEX / DESICCANT /
	//                                                 EVPCOOLING
	// と3通りに分かれている(C 版が読み取りループの変数に `s` を使うか `ss` を
	// 使うかの差がそのまま出力対象の差になっている)。
	//
	// COL だけが機器種別キーワードを出すのは C 版が `ss` でトークンを読みつつ
	// `printf(..., s)` と書いているためで、意図的とは考えにくいが、
	// 出力を一致させることを優先してそのまま再現する。
	//
	// C 版の各 `*data()` は `key=value` 形式のトークンを `*st = '\0'` で
	// **破壊的に切り詰めて**からキー比較を行うため、入力エラー時に呼び出し元が
	// 出力するのは `key` だけになる(`Qmax=100.0` に対して C 版は `Qmax` と出す)。
	// Refadata だけは切り詰めない。Go 版の reader はトークンを書き換えないので、
	// 出力時に cDataKey で同じ切り詰めを再現する。
	// 各カタログの元の行(機器種別キーワードの行。Building の Validate の位置。並びが確定してから記録する)
	var ln struct {
		coil, boi, col, pv, refa, pipe, stank, hex, pump, vav, omvav, stheat, thex, desi, evac []int
	}

	reportToken := func(tok string) { fmt.Fprintf(ferr.stdout(), "%s %s\n", E, cDataKey(tok)) }
	reportRefaToken := func(tok string) { fmt.Fprintf(ferr.stdout(), "%s %s\n", E, tok) }
	reportKeyword := func(string) { fmt.Fprintf(ferr.stdout(), "%s %s\n", E, s) }
	eqcatEprint := func(kind string) func(string) {
		return func(tok string) { Eprint(ferr, "<Eqcadata> "+kind, cDataKey(tok)) }
	}

	for f.IsEnd() == false {
		s = f.GetToken()
		if s == "\n" {
			// 改行トークンは C 版の fscanf("%s") には現れない
			continue
		}
		if s[0] == '*' {
			break
		}
		line := f.prevLine() // 機器種別キーワードの元の行(Building の位置)

		eqpType := EqpType(s)

		switch eqpType {
		case HCCOIL_TYPE:
			var d HccCatDef
			for f.IsEnd() == false {
				s = f.GetToken()
				if s[0] == ';' {
					break
				}
				if ce = strings.IndexRune(s, ';'); ce != -1 {
					s = s[:ce]
				}
				if Hccdata(s, &d) != 0 {
					fmt.Fprintf(ferr.stdout(), "%s %s\n", E, cDataKey(s))
				}
				if ce != -1 {
					break
				}
			}

			in.Coils = append(in.Coils, d)
			ln.coil = append(ln.coil, line)
		case BOILER_TYPE:
			var d BoiCatDef
			for f.IsEnd() == false {
				s = f.GetToken()
				if s[0] == ';' {
					break
				}
				if ce = strings.IndexRune(s, ';'); ce != -1 {
					s = s[:ce]
				}
				if Boidata(s, &d) != 0 {
					fmt.Fprintf(ferr.stdout(), "%s %s\n", E, cDataKey(s))
				}
				if ce != -1 {
					break
				}
			}
			in.Boilers = append(in.Boilers, d)
			ln.boi = append(ln.boi, line)
		case COLLECTOR_TYPE, ACOLLECTOR_TYPE:
			var d CollCatDef
			d.Kind = string(eqpType)
			ReadCatalogData(f, func(ss string) int { return Colldata(eqpType, ss, &d) }, reportKeyword)
			in.Collectors = append(in.Collectors, d)
			ln.col = append(ln.col, line)
		case PV_TYPE:
			var d PVCatDef
			ReadCatalogData(f, func(ss string) int { return PVcadata(ss, &d) }, reportToken)
			in.PVs = append(in.PVs, d)
			ln.pv = append(ln.pv, line)
		case REFACOMP_TYPE:
			var d RefaCatDef
			ReadCatalogData(f, func(ss string) int { return Refadata(ss, &d, &refaCur) }, reportRefaToken)
			in.Refrigerators = append(in.Refrigerators, d)
			ln.refa = append(ln.refa, line)
		case PIPEDUCT_TYPE, DUCT_TYPE:
			var d PipeCatDef
			d.Kind = string(eqpType)
			ReadCatalogData(f, func(ss string) int { return Pipedata(eqpType, ss, &d) }, reportToken)
			in.Pipes = append(in.Pipes, d)
			ln.pipe = append(ln.pipe, line)
		case STANK_TYPE:
			var d StankCatDef
			ReadCatalogData(f, func(ss string) int { return Stankdata(f, ss, &d, ferr) }, reportToken)
			in.Tanks = append(in.Tanks, d)
			ln.stank = append(ln.stank, line)
		case HEXCHANGR_TYPE:
			var d HexCatDef
			ReadCatalogData(f, func(ss string) int { return Hexdata(ss, &d) }, reportToken)
			in.HeatExchangers = append(in.HeatExchangers, d)
			ln.hex = append(ln.hex, line)
		case PUMP_TYPE, FAN_TYPE:
			var d PumpCatDef
			d.Kind = string(eqpType)
			ReadCatalogData(f, func(ss string) int { return Pumpdata(eqpType, ss, &d) }, reportToken)
			in.Pumps = append(in.Pumps, d)
			ln.pump = append(ln.pump, line)
		case VAV_TYPE, VWV_TYPE:
			var d VavCatDef
			d.Kind = string(eqpType)
			ReadCatalogData(f, func(ss string) int { return VAVdata(eqpType, ss, &d) }, eqcatEprint("VAV"))
			in.Vavs = append(in.Vavs, d)
			ln.vav = append(ln.vav, line)
		case OMVAV_TYPE, OAVAV_TYPE:
			var d OMVavCatDef
			ReadCatalogData(f, func(ss string) int { return OMVAVdata(ss, &d) }, eqcatEprint("OMVAV"))
			in.OMVavs = append(in.OMVavs, d)
			ln.omvav = append(ln.omvav, line)
		case STHEAT_TYPE:
			var d StheatCatDef
			ReadCatalogData(f, func(ss string) int { return Stheatdata(ss, &d) }, eqcatEprint("STHEAT"))
			in.StorageHeaters = append(in.StorageHeaters, d)
			ln.stheat = append(ln.stheat, line)
		case THEX_TYPE:
			var d ThexCatDef
			ReadCatalogData(f, func(ss string) int { return Thexdata(ss, &d) }, eqcatEprint("THEX"))
			in.TotalHeatExchangers = append(in.TotalHeatExchangers, d)
			ln.thex = append(ln.thex, line)
		case DESI_TYPE:
			var d DesiCatDef
			ReadCatalogData(f, func(ss string) int { return Desiccantdata(ss, &d) }, eqcatEprint("DESICCANT"))
			in.Desiccants = append(in.Desiccants, d)
			ln.desi = append(ln.desi, line)
		case EVAC_TYPE:
			var d EvacCatDef
			ReadCatalogData(f, func(ss string) int { return Evacdata(ss, &d) }, eqcatEprint("EVAC"))
			in.EvapCoolers = append(in.EvapCoolers, d)
			ln.evac = append(ln.evac, line)
		default:
			fmt.Fprintf(ferr.stdout(), "%s %s\n", E, s)
		}
	}

	markLines(f, in.Coils, ln.coil)
	markLines(f, in.Boilers, ln.boi)
	markLines(f, in.Collectors, ln.col)
	markLines(f, in.PVs, ln.pv)
	markLines(f, in.Refrigerators, ln.refa)
	markLines(f, in.Pipes, ln.pipe)
	markLines(f, in.Tanks, ln.stank)
	markLines(f, in.HeatExchangers, ln.hex)
	markLines(f, in.Pumps, ln.pump)
	markLines(f, in.Vavs, ln.vav)
	markLines(f, in.OMVavs, ln.omvav)
	markLines(f, in.StorageHeaters, ln.stheat)
	markLines(f, in.TotalHeatExchangers, ln.thex)
	markLines(f, in.Desiccants, ln.desi)
	markLines(f, in.EvapCoolers, ln.evac)

	return in
}

// buildEqcat は EQPCAT の DTO から内部モデル `Eqcat` を構築する。
//
// テキスト経路(Eqcadata)とプログラマティック経路が共有する唯一の構築処理。
// ここで行うこと:
//   - 既定値の適用と、未入力を表す番兵値 FNAN / INAN の代入
//   - 参照カタログの名前解決
//     (REFA の `c=` → 標準圧縮機特性、PUMP/FAN の `type=` → 部分負荷特性)
//   - 派生量の計算(PV の設置方式別アレイ温度計算係数 A/B)
//
// compressors / curves は外部カタログファイル(reflist.efl / pumpfanlst.efl)の
// 内容。使わない場合は nil を渡し、`in.Compressors` / `in.PumpFanCurves` に
// 中身を置けばよい。
func buildEqcat(in *EqcatInput, compressors []RefCompressorSpec, curves []PumpFanCurveSpec, Eqcat *EQCAT, ferr msgOut) {
	if Eqcat == nil {
		panic("Eqcat is nil")
	}

	E := fmt.Sprintf(ERRFMT, "Eqcadata")

	// 参照カタログ。DTO 内蔵のものを先に置くことで同名なら DTO 側が優先される。
	Eqcat.Rfcmp = buildRefCompressors(in.Compressors, compressors)
	Eqcat.Pfcmp = buildPumpFanCurves(in.PumpFanCurves, curves)

	// 各種別のカタログの領域を初期化
	Eqcat.Hccca = make([]*HCCCA, 0, len(in.Coils))
	Eqcat.Boica = make([]*BOICA, 0, len(in.Boilers))
	Eqcat.Refaca = make([]*REFACA, 0, len(in.Refrigerators))
	Eqcat.Collca = make([]*COLLCA, 0, len(in.Collectors))
	Eqcat.PVca = make([]*PVCA, 0, len(in.PVs))
	Eqcat.Pipeca = make([]*PIPECA, 0, len(in.Pipes))
	Eqcat.Stankca = make([]*STANKCA, 0, len(in.Tanks))
	Eqcat.Hexca = make([]*HEXCA, 0, len(in.HeatExchangers))
	Eqcat.Pumpca = make([]*PUMPCA, 0, len(in.Pumps))
	Eqcat.Vavca = make([]*VAVCA, 0, len(in.Vavs))
	Eqcat.Stheatca = make([]*STHEATCA, 0, len(in.StorageHeaters))
	Eqcat.Thexca = make([]*THEXCA, 0, len(in.TotalHeatExchangers))
	Eqcat.OMvavca = make([]*OMVAVCA, 0, len(in.OMVavs))
	Eqcat.Desica = make([]*DESICA, 0, len(in.Desiccants))
	Eqcat.Evacca = make([]*EVACCA, 0, len(in.EvapCoolers))

	for i := range in.Coils {
		Eqcat.Hccca = append(Eqcat.Hccca, buildHccCat(&in.Coils[i]))
	}
	for i := range in.Boilers {
		Eqcat.Boica = append(Eqcat.Boica, buildBoiCat(&in.Boilers[i]))
	}
	for i := range in.Collectors {
		Eqcat.Collca = append(Eqcat.Collca, buildCollCat(&in.Collectors[i]))
	}
	for i := range in.PVs {
		Eqcat.PVca = append(Eqcat.PVca, buildPVCat(&in.PVs[i]))
	}
	for i := range in.Refrigerators {
		refaca, resolved := buildRefaCat(&in.Refrigerators[i], Eqcat.Rfcmp)
		if !resolved {
			// C 版は Refadata が 1 を返し、mceqcadat.c の REFA 分岐が
			// **問題のトークン**(`c=<圧縮機名>`)を添えて入力エラーを出す。
			// DTO には生トークンが無いので `c=` + 圧縮機名で再構成する。
			fmt.Fprintf(ferr.stdout(), "%s %s\n", E, "c="+in.Refrigerators[i].Compressor)
		}
		Eqcat.Refaca = append(Eqcat.Refaca, refaca)
	}
	for i := range in.Pipes {
		Eqcat.Pipeca = append(Eqcat.Pipeca, buildPipeCat(&in.Pipes[i]))
	}
	for i := range in.Tanks {
		Eqcat.Stankca = append(Eqcat.Stankca, buildStankCat(&in.Tanks[i]))
	}
	for i := range in.HeatExchangers {
		Eqcat.Hexca = append(Eqcat.Hexca, buildHexCat(&in.HeatExchangers[i]))
	}
	for i := range in.Pumps {
		Eqcat.Pumpca = append(Eqcat.Pumpca, buildPumpCat(&in.Pumps[i], Eqcat.Pfcmp))
	}
	for i := range in.Vavs {
		Eqcat.Vavca = append(Eqcat.Vavca, buildVavCat(&in.Vavs[i]))
	}
	for i := range in.OMVavs {
		Eqcat.OMvavca = append(Eqcat.OMvavca, buildOMVavCat(&in.OMVavs[i]))
	}
	for i := range in.StorageHeaters {
		Eqcat.Stheatca = append(Eqcat.Stheatca, buildStheatCat(&in.StorageHeaters[i]))
	}
	for i := range in.TotalHeatExchangers {
		Eqcat.Thexca = append(Eqcat.Thexca, buildThexCat(&in.TotalHeatExchangers[i]))
	}
	for i := range in.Desiccants {
		Eqcat.Desica = append(Eqcat.Desica, buildDesiCat(&in.Desiccants[i]))
	}
	for i := range in.EvapCoolers {
		Eqcat.Evacca = append(Eqcat.Evacca, buildEvacCat(&in.EvapCoolers[i]))
	}
}

/*
ReadCatalogData (Read Equipment Catalog Data)

この関数は、汎用的なカタログデータ読み込み処理を提供します。
特定の機器タイプに依存しない共通のロジックで、
入力ファイルから機器の仕様データを解析し、対応するデータ構造に格納します。

建築環境工学的な観点:
  - **データ入力の標準化**: 建物のエネルギーシミュレーションでは、
    様々な種類の設備機器のデータを取り扱う必要があります。
    この関数は、各機器のデータ形式が類似している場合に、
    共通の読み込みロジックを適用することで、
    データ入力処理の効率化とコードの再利用性を高めます。
  - **柔軟なデータ形式への対応**: `reader func(string) int` という引数により、
    具体的なデータの解析処理を外部から注入できる（コールバック関数）ため、
    機器タイプごとに異なるデータフォーマットや解析ロジックに柔軟に対応できます。
    これにより、新しい機器タイプが追加された場合でも、
    この共通関数を変更することなく対応が可能となります。
  - **エラーハンドリング**: データの読み込み中にエラーが発生した場合（`reader(ss) != 0`）、
    エラーメッセージを出力する機能が含まれています。
    これは、入力データの不備を早期に発見し、
    シミュレーションの信頼性を確保するために重要です。
  - **入力ファイルの構造化**: この関数は、
    入力ファイルが特定の区切り文字（`;`）で機器のデータブロックを区切る構造になっていることを前提としています。
    このような構造化された入力ファイルは、
    大量の機器データを効率的に管理し、シミュレーションモデルに組み込むために有用です。

この関数は、建物のエネルギーシミュレーションにおいて、
多様な設備機器のデータを効率的かつ柔軟に読み込み、
シミュレーションモデルを構築するための重要な基盤機能を提供します。
*/
// 引数 report は、reader が 0 以外(=入力エラー)を返したときに呼ばれる診断出力。
// C版 mceqcadat.c は機器種別ごとに出力形式と出力対象が異なる
// (問題のトークンを出すものと、機器種別キーワードを出すものがある)ため、
// 呼び出し側から注入する。
// cDataKey は C 版の機器カタログ読み取り関数(Hccdata, Boidata, Pumpdata 等)が
// `key=value` 形式のトークンを `*st = '\0'` で切り詰めた後の文字列、つまり
// `=` より前の部分を返す。`=` を含まないトークンはそのまま返す。
// 入力エラー時の診断メッセージを C 版と同じ文言にするために使う。
func cDataKey(tok string) string {
	if st := strings.IndexRune(tok, '='); st != -1 {
		return tok[:st]
	}
	return tok
}

func ReadCatalogData(f *EeTokens, reader func(string) int, report func(string)) {
	var ce int
	for f.IsEnd() == false {
		ss := f.GetToken()
		if ss[0] == ';' {
			break
		}
		// C版 `if ((ce = strchr(ss,';')) != 0) *ce = '\0';` に対応し、
		// **いま読んだトークン**を切り詰める。
		// 現行のトークナイザ(NewEeTokens)は `;` を独立したトークンに切り出し、
		// トークン内部の `;` を panic で弾くため、この分岐には到達しない。
		if ce = strings.IndexRune(ss, ';'); ce != -1 {
			ss = ss[:ce]
		}
		if reader(ss) != 0 {
			report(ss)
		}
		if ce != -1 {
			break
		}
	}
}
