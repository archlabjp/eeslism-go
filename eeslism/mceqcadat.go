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
//	parseEqcat  : EQPCAT セクションのトークン列 → EqcatInput (DTO)
//	liftedEqcat : DTO と参照カタログ → Building
//	buildEqcat  : Building → EQCAT (内部モデル)
//
// 参照カタログ(reflist.efl / pumpfanlst.efl)は内容を parse して
// **値のまま** Building の Compressors・PumpFanCurves に入れる(WALL の材料カタログと同じ形)。
// Building に置けば `buildEqcat(b, nil, nil, Eqcat, ferr)` でファイルシステムに一切触れずに
// 機器カタログを構築できる。
//
// 引数 Simc は入力エラーメッセージ(Eprint)の出力先 Simc.Ferr にだけ使う
// (REFA の定格能力ブロックの持ち越しに使っていた static 相当の状態は
// parseEqcat のローカル変数になった)。
func Eqcadata(Simc *SIMCONTL, f *EeTokens, Eqcat *EQCAT, efl_path string) {
	// 圧縮機特性リストを reflist.efl から、
	// ポンプ・ファンの部分負荷特性の近似式係数を pumpfanlst.efl から読み取る。
	efl := Simc.files.catalogFS(efl_path)
	b := liftedEqcat(parseEqcat(f, Simc.msg()), Refcmpdat(efl, Simc.msg()), PFcmpdata(efl, Simc.msg()))
	buildEqcat(b, nil, nil, Eqcat, Simc.msg())
}

// parseEqcat は EQPCAT セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、既定値の適用・未入力を表す番兵値(FNAN/INAN)の代入・
// 参照カタログの名前解決・派生量の計算は一切行わない(buildEqcat の担当)。
//
// 行頭の機器種別キーワードで分岐し、`;` までを1エントリとして読む。
func parseEqcat(f *EeTokens, ferr msgOut) *EqcatInput {
	var s string

	in := new(EqcatInput)

	// REFA の「いま読んでいる定格能力ブロック」を指すカーソル。
	// C 版は static 変数で持っており、エントリをまたいで持ち越される。
	var refaCur *RefaRating

	// 入力の誤りはすべて入力エラー(終了コード 1)で止める。
	// C 版 mceqcadat.c は不明なキーや数値でない値を `xxxxx Eqcadata xxxxx : <キー>` と
	// 表示して読み捨て(値は atof で 0 になる)、不明な機器種別は後続のトークンを
	// 1語ずつ機器種別として読み直して続行する。Go 版はどの機器のどの指定が悪いかを示して止める。
	// 各カタログの元の行(機器種別キーワードの行。Building の Validate の位置。並びが確定してから記録する)
	var ln struct {
		coil, boi, col, pv, refa, pipe, stank, hex, pump, vav, omvav, stheat, thex, desi, evac []int
	}

	// read はカタログ1件(機器種別キーワードの後ろから `;` まで)を読む。
	// name は読み取り中のカタログ名(エラーメッセージ用)。
	read := func(kind string, name *string, reader func(string) int) {
		first := true
		ReadCatalogData(f, func(ss string) int {
			if first {
				first = false
				if !isCatalogName(ss) {
					inputErrorExit(ferr, "<Eqcadata>",
						fmt.Sprintf("%s %s: カタログ名がありません(機器種別 %s の直後にカタログ名を書いてください)", kind, ss, kind), 1)
				}
			} else if isCatalogName(ss) && *name != "" {
				inputErrorExit(ferr, "<Eqcadata>",
					fmt.Sprintf("%s %s: %s 解釈できない語です(カタログ名が2つあるか、`キー=値` の `=` がありません)", kind, *name, ss), 1)
			}
			if st := strings.IndexByte(ss, '='); st == 0 {
				inputErrorExit(ferr, "<Eqcadata>", fmt.Sprintf("%s %s: %s `=` の前にキーがありません", kind, *name, ss), 1)
			} else if st == len(ss)-1 {
				inputErrorExit(ferr, "<Eqcadata>", fmt.Sprintf("%s %s: %s `=` の後に値がありません", kind, *name, ss), 1)
			}
			return reader(ss)
		}, func(ss string, code int) {
			eqcatReadError(ferr, kind, *name, ss, code)
		})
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
			read(s, &d.Name, func(ss string) int { return Hccdata(ss, &d) })
			in.Coils = append(in.Coils, d)
			ln.coil = append(ln.coil, line)
		case BOILER_TYPE:
			var d BoiCatDef
			read(s, &d.Name, func(ss string) int { return Boidata(ss, &d) })
			in.Boilers = append(in.Boilers, d)
			ln.boi = append(ln.boi, line)
		case COLLECTOR_TYPE, ACOLLECTOR_TYPE:
			var d CollCatDef
			d.Kind = string(eqpType)
			read(s, &d.Name, func(ss string) int { return Colldata(eqpType, ss, &d) })
			in.Collectors = append(in.Collectors, d)
			ln.col = append(ln.col, line)
		case PV_TYPE:
			var d PVCatDef
			read(s, &d.Name, func(ss string) int { return PVcadata(ss, &d) })
			in.PVs = append(in.PVs, d)
			ln.pv = append(ln.pv, line)
		case REFACOMP_TYPE:
			var d RefaCatDef
			// C 版は static 変数なので前の REFA の最後のモードが残る(`m=` より前の定格値で
			// それを書き換える)。Go 版は `m=` より前の定格値を入力エラーにするのでカタログごとに戻す。
			refaCur = nil
			read(s, &d.Name, func(ss string) int { return Refadata(ss, &d, &refaCur) })
			in.Refrigerators = append(in.Refrigerators, d)
			ln.refa = append(ln.refa, line)
		case PIPEDUCT_TYPE, DUCT_TYPE:
			var d PipeCatDef
			d.Kind = string(eqpType)
			read(s, &d.Name, func(ss string) int { return Pipedata(eqpType, ss, &d) })
			in.Pipes = append(in.Pipes, d)
			ln.pipe = append(ln.pipe, line)
		case STANK_TYPE:
			var d StankCatDef
			read(s, &d.Name, func(ss string) int { return Stankdata(f, ss, &d, ferr) })
			in.Tanks = append(in.Tanks, d)
			ln.stank = append(ln.stank, line)
		case HEXCHANGR_TYPE:
			var d HexCatDef
			read(s, &d.Name, func(ss string) int { return Hexdata(ss, &d) })
			in.HeatExchangers = append(in.HeatExchangers, d)
			ln.hex = append(ln.hex, line)
		case PUMP_TYPE, FAN_TYPE:
			var d PumpCatDef
			d.Kind = string(eqpType)
			read(s, &d.Name, func(ss string) int { return Pumpdata(eqpType, ss, &d) })
			in.Pumps = append(in.Pumps, d)
			ln.pump = append(ln.pump, line)
		case VAV_TYPE, VWV_TYPE:
			var d VavCatDef
			d.Kind = string(eqpType)
			read(s, &d.Name, func(ss string) int { return VAVdata(eqpType, ss, &d) })
			in.Vavs = append(in.Vavs, d)
			ln.vav = append(ln.vav, line)
		case OMVAV_TYPE, OAVAV_TYPE:
			var d OMVavCatDef
			read(s, &d.Name, func(ss string) int { return OMVAVdata(ss, &d) })
			in.OMVavs = append(in.OMVavs, d)
			ln.omvav = append(ln.omvav, line)
		case STHEAT_TYPE:
			var d StheatCatDef
			read(s, &d.Name, func(ss string) int { return Stheatdata(ss, &d) })
			in.StorageHeaters = append(in.StorageHeaters, d)
			ln.stheat = append(ln.stheat, line)
		case THEX_TYPE:
			var d ThexCatDef
			read(s, &d.Name, func(ss string) int { return Thexdata(ss, &d) })
			in.TotalHeatExchangers = append(in.TotalHeatExchangers, d)
			ln.thex = append(ln.thex, line)
		case DESI_TYPE:
			var d DesiCatDef
			read(s, &d.Name, func(ss string) int { return Desiccantdata(ss, &d) })
			in.Desiccants = append(in.Desiccants, d)
			ln.desi = append(ln.desi, line)
		case EVAC_TYPE:
			var d EvacCatDef
			read(s, &d.Name, func(ss string) int { return Evacdata(ss, &d) })
			in.EvapCoolers = append(in.EvapCoolers, d)
			ln.evac = append(ln.evac, line)
		default:
			// C 版は表示して、後続のトークンを1語ずつ機器種別として読み直す
			inputErrorExit(ferr, "<Eqcadata>",
				fmt.Sprintf("%s 不明な機器種別です(EQPCAT の各カタログは機器種別 HCC・BOI・REFA・COL・ACOL・PV・PIPE・DUCT・STANK・HEX・PUMP・FAN・VAV・VWV・OMVAV・OAVAV・STHEAT・THEX・DESICCANT・EVPCOOLING で始め、`;` で終えます)", s), 1)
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

// buildEqcat は Building の機器カタログ(Coils 〜 EvapCoolers・Compressors・PumpFanCurves)から
// 内部モデル `Eqcat` を構築する。
//
// テキスト経路(Eqcadata・buildModel。EQPCAT の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。参照(REFA の圧縮機・STHEAT の PCM・BOI の
// 定格能力のスケジュール)は名前に戻す。ここで行うこと:
//   - 既定値の適用と、未入力を表す番兵値 FNAN / INAN の代入
//   - 参照カタログの名前解決
//     (REFA の `c=` → 標準圧縮機特性、PUMP/FAN の `type=` → 部分負荷特性)
//   - 派生量の計算(PV の設置方式別アレイ温度計算係数 A/B)
//
// compressors / curves はカタログファイル(reflist.efl / pumpfanlst.efl)の内容で、Building の
// Compressors・PumpFanCurves の後に置く(同じ名前なら Building のものが先に見つかる)。
// Building が持っていれば nil でよい。
func buildEqcat(b *Building, compressors []RefCompressorSpec, curves []PumpFanCurveSpec, Eqcat *EQCAT, ferr msgOut) {
	if Eqcat == nil {
		panic("Eqcat is nil")
	}

	E := fmt.Sprintf(ERRFMT, "Eqcadata")
	refs := b.refs()

	// 参照カタログ。Building のものを先に置くことで同名なら Building 側が優先される。
	var own []RefCompressorSpec
	for _, c := range b.Compressors.items {
		own = append(own, c.RefCompressorSpec)
	}
	Eqcat.Rfcmp = buildRefCompressors(own, compressors)
	Eqcat.Pfcmp = buildPumpFanCurves(b.PumpFanCurves, curves)

	// 各種別のカタログの領域を初期化
	Eqcat.Hccca = make([]*HCCCA, 0, b.Coils.Len())
	Eqcat.Boica = make([]*BOICA, 0, b.Boilers.Len())
	Eqcat.Refaca = make([]*REFACA, 0, b.HeatPumps.Len())
	Eqcat.Collca = make([]*COLLCA, 0, b.Collectors.Len())
	Eqcat.PVca = make([]*PVCA, 0, b.PVs.Len())
	Eqcat.Pipeca = make([]*PIPECA, 0, b.Pipes.Len())
	Eqcat.Stankca = make([]*STANKCA, 0, b.Tanks.Len())
	Eqcat.Hexca = make([]*HEXCA, 0, b.HeatExchangers.Len())
	Eqcat.Pumpca = make([]*PUMPCA, 0, b.Pumps.Len())
	Eqcat.Vavca = make([]*VAVCA, 0, b.VAVs.Len())
	Eqcat.Stheatca = make([]*STHEATCA, 0, b.StorageHeaters.Len())
	Eqcat.Thexca = make([]*THEXCA, 0, b.TotalHeatExchangers.Len())
	Eqcat.OMvavca = make([]*OMVAVCA, 0, b.OMVAVs.Len())
	Eqcat.Desica = make([]*DESICA, 0, b.Desiccants.Len())
	Eqcat.Evacca = make([]*EVACCA, 0, b.EvapCoolers.Len())

	for _, c := range b.Coils.items {
		Eqcat.Hccca = append(Eqcat.Hccca, buildHccCat(&c.HccCatDef))
	}
	for _, c := range b.Boilers.items {
		Eqcat.Boica = append(Eqcat.Boica, buildBoiCat(c, refs.valuePtr(c.Rating)))
	}
	for _, c := range b.Collectors.items {
		Eqcat.Collca = append(Eqcat.Collca, buildCollCat(&c.CollCatDef))
	}
	for _, c := range b.PVs.items {
		Eqcat.PVca = append(Eqcat.PVca, buildPVCat(&c.PVCatDef))
	}
	for _, c := range b.HeatPumps.items {
		compressor := refs.compressorName(c.Compressor)
		refaca, resolved := buildRefaCat(c, compressor, Eqcat.Rfcmp)
		if !resolved {
			// C 版は Refadata が 1 を返し、mceqcadat.c の REFA 分岐が
			// **問題のトークン**(`c=<圧縮機名>`)を添えて入力エラーを出す。
			// 生トークンは無いので `c=` + 圧縮機名で再構成する。
			fmt.Fprintf(ferr.stdout(), "%s %s\n", E, "c="+compressor)
		}
		Eqcat.Refaca = append(Eqcat.Refaca, refaca)
	}
	for _, c := range b.Pipes.items {
		Eqcat.Pipeca = append(Eqcat.Pipeca, buildPipeCat(&c.PipeCatDef))
	}
	for _, c := range b.Tanks.items {
		Eqcat.Stankca = append(Eqcat.Stankca, buildStankCat(c))
	}
	for _, c := range b.HeatExchangers.items {
		Eqcat.Hexca = append(Eqcat.Hexca, buildHexCat(&c.HexCatDef))
	}
	for _, c := range b.Pumps.items {
		pc := buildPumpCat(&c.PumpCatDef, Eqcat.Pfcmp)
		checkPumpCatType(pc, c.Kind, Eqcat.Pfcmp, ferr)
		Eqcat.Pumpca = append(Eqcat.Pumpca, pc)
	}
	for _, c := range b.VAVs.items {
		Eqcat.Vavca = append(Eqcat.Vavca, buildVavCat(&c.VavCatDef))
	}
	for _, c := range b.OMVAVs.items {
		Eqcat.OMvavca = append(Eqcat.OMvavca, buildOMVavCat(&c.OMVavCatDef))
	}
	for _, c := range b.StorageHeaters.items {
		Eqcat.Stheatca = append(Eqcat.Stheatca, buildStheatCat(c, lowerName(refs, &b.PCMs, c.PCM, "PCM")))
	}
	for _, c := range b.TotalHeatExchangers.items {
		Eqcat.Thexca = append(Eqcat.Thexca, buildThexCat(&c.ThexCatDef))
	}
	for _, c := range b.Desiccants.items {
		Eqcat.Desica = append(Eqcat.Desica, buildDesiCat(c))
	}
	for _, c := range b.EvapCoolers.items {
		Eqcat.Evacca = append(Eqcat.Evacca, buildEvacCat(&c.EvacCatDef))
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
// 引数 report は、reader が 0 以外(=入力エラー)を返したときに、問題のトークンと
// reader の戻り値を渡して呼ばれる(入力エラーで止める)。
func ReadCatalogData(f *EeTokens, reader func(string) int, report func(string, int)) {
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
		if code := reader(ss); code != catOK {
			report(ss, code)
		}
		if ce != -1 {
			break
		}
	}
}

// 機器カタログの読み取り関数(Hccdata・Pumpdata 等)の戻り値。
const (
	catOK         = 0 // 正しく読めた
	catUnknownKey = 1 // 不明なキー(その機器種別では使えない指定)
	catBadValue   = 2 // 値が数値でない・選べる値でない
	catNoMode     = 3 // REFA の定格値が `m=C` / `m=H` より前に書かれている
	// PUMP の `type=P`(太陽電池駆動ポンプ)で Go・Wo、それ以外で a0・a1・a2・Ic が書かれている
	catSolarPumpKey = 4
)

// isCatalogName は、カタログのトークン ss がカタログ名(`=` を含まず `-` で始まらない語)かどうか。
func isCatalogName(ss string) bool {
	return !strings.ContainsRune(ss, '=') && !strings.HasPrefix(ss, "-")
}

// eqcatReadError は機器カタログの読み取りの誤りを入力エラー(終了コード 1)で止める。
// kind は機器種別、name はカタログ名、tok は問題のトークン、code は読み取り関数の戻り値。
func eqcatReadError(ferr msgOut, kind, name, tok string, code int) {
	var why string
	switch code {
	case catBadValue:
		why = "値が正しくありません(数値を書くところに数値以外が書かれているか、選べない値です)"
	case catNoMode:
		why = "定格値は運転モード `m=C` または `m=H` の後に書いてください"
	case catSolarPumpKey:
		why = "Go・Wo は type=P(太陽電池駆動ポンプ)以外、a0・a1・a2・Ic は type=P のときだけ使えます(type= はこれらより前に書きます)"
	default:
		if strings.ContainsRune(tok, '=') {
			why = fmt.Sprintf("機器種別 %s では使えないキー %s です", kind, cDataKey(tok))
		} else {
			why = fmt.Sprintf("機器種別 %s では使えない指定です", kind)
		}
	}
	inputErrorExit(ferr, "<Eqcadata>", fmt.Sprintf("%s %s: %s %s", kind, name, tok, why), 1)
}

// cDataKey は `key=value` 形式のトークンの `=` より前の部分(キー)を返す。
// `=` を含まないトークンはそのまま返す。
func cDataKey(tok string) string {
	if st := strings.IndexRune(tok, '='); st != -1 {
		return tok[:st]
	}
	return tok
}

// catParamError は機器カタログの値が未入力・範囲外のときに入力エラー(終了コード 1)で止める
// (Go 独自の補助関数。機器の初期化 *int から呼ぶ)。
//
// key は C 版の関数名を `<...>` で囲んだもの、kind は機器種別、cat はカタログ名、
// param はキー、v はその値(未入力なら FNAN)、cond は正しい値の条件(例 "0 以上")。
func catParamError(ferr msgOut, key, kind, cat, param string, v float64, cond string) {
	var why string
	if v == FNAN {
		why = fmt.Sprintf("%s がありません(EQPCAT の %s %s に %s=<値> を書いてください。%s)", param, kind, cat, param, cond)
	} else {
		why = fmt.Sprintf("%s=%.4g は使えません(%s)", param, v, cond)
	}
	inputErrorExit(ferr, key, fmt.Sprintf("%s %s: %s", kind, cat, why), 1)
}
