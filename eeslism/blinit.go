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

/*   binit.c   */
package eeslism

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
)

/*
Walldata (Wall Data Input)

この関数は、建物の壁体（外壁、屋根、床、内壁など）の仕様データを読み込み、
対応する構造体に格納します。
これには、壁体の材料構成、熱的特性、および集熱器や放射パネルなどの特殊な機能に関する情報が含まれます。

建築環境工学的な観点:
  - **壁体の熱的特性の定義**: 建物の外皮は、外部環境と室内環境を隔てる重要な要素であり、
    その熱的特性は建物のエネルギー消費量や室内快適性に大きく影響します。
    この関数は、壁体を構成する各層の材料コード（`Mcode`）、熱伝導率（`Cond`）、
    容積比熱（`Cro`）などを読み込み、壁体全体の熱貫流率や熱容量を計算するための基礎データを提供します。
  - **部位ごとの特性設定**: `Wa.ble`（部位コード）によって、
    外壁、屋根、床、内壁などの部位を識別し、
    それぞれの部位に応じた熱的特性やデフォルト値を設定します。
    これにより、建物の各部位の熱的挙動を正確にモデル化できます。
  - **特殊な壁体のモデル化**:
  - **集熱器一体型壁 (Wa.ColType)**: 太陽熱集熱器や太陽光発電パネルが一体となった壁体の場合、
    その熱的特性（透過率`tra`、熱貫流率`Ksu`, `Ksd`、放射率`dblEsu`, `dblEsd`など）を読み込みます。
    これにより、パッシブソーラーシステムや再生可能エネルギー利用の効果を評価できます。
  - **放射パネル内蔵壁 (Wa.Ip)**: 床暖房などの放射パネルが内蔵された壁体の場合、
    その位置（`Wa.Ip`）や効率（`Wa.effpnl`）を読み込みます。
    これにより、放射冷暖房システムの効果をモデル化できます。
  - **PCM内蔵壁 (Wa.PCM)**: 相変化材料（PCM）が内蔵された壁体の場合、
    その特性を読み込み、蓄熱効果をモデル化します。
  - **層構成の定義**: 壁体を構成する各層の厚さ（`L`）や内部の分割数（`ND`）を読み込みます。
    これにより、壁体内部の温度分布や熱流を詳細にモデル化できます。

この関数は、建物の外皮の熱的挙動を詳細にモデル化し、
熱負荷計算、エネルギー消費量予測、
省エネルギー対策の検討、および快適性評価を行うための重要なデータ入力機能を提供します。

# 処理の分割

処理は次の3つに分割されている(doc/library_api_design.md 判断1)。

	parseWall     : WALL セクションのトークン列 → WallInput (DTO)
	parseWbmlist  : 材料定義リスト(wbmlist.efl)の内容 → []WallMaterial (DTO)
	liftedWall    : DTO・材料カタログ → Building(材料は Materials に入る)
	buildWall     : Building → []*WALL / DFWL (内部モデル)

Building から直接モデルを組み立てたい場合は buildWall を単独で呼べばよい
(材料は Building.Materials に置く)。テキスト経路も必ずこの経路を通るため、比較テストが
DTO→構築 を毎回検証する。
*/
func Walldata(section *EeTokens, fbmlist string, Wall *[]*WALL, dfwl *DFWL, pcm []*PCM, ferr msgOut) {
	buildWall(liftedWall(parseWall(section, ferr), parseWbmlist(fbmlist, ferr)), nil, Wall, dfwl, pcm, ferr)
}

// parseWall は WALL セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、材料カタログの参照・PCM の名前解決・既定値の適用・
// 屋根/天井の層順反転・派生量計算(Walli など)は一切行わない(buildWall の担当)。
func parseWall(section *EeTokens, ferr msgOut) *WallInput {
	in := new(WallInput)
	var lines []int // in.Walls の元の行

	for section.IsEnd() == false {
		line := section.GetLogicalLine()
		if len(line) == 0 {
			// セクション終端の '*' が無いまま入力が終わった(C版は読み続けて落ちる)
			inputErrorExit(ferr, "<Walldata>", "*", 1)
		}
		if line[0] == "*" {
			break
		}

		var wd WallDef
		lines = append(lines, section.lastLine())

		// (1) 部位・壁体名の読み取り
		s := line[0]
		if strings.HasPrefix(s, "-") {
			// For `-E` or `-R:ROOF` or ...

			if len(s) < 2 {
				inputErrorExit(ferr, "<Walldata>", s, 1)
			}

			// 部位コードの指定
			// (C版は部位コードを検査せず、不正なコードの壁体は ROOM から参照できないまま読み進める)
			switch s[1] {
			case 'E', 'R', 'F', 'i', 'c', 'f':
			default:
				inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("%s 部位コード %c は E R F i c f のいずれかにしてください", s, s[1]), 1)
			}
			wd.Ble = string(s[1])

			if len(s) > 2 {
				if s[2] != ':' || len(s) == 3 {
					// `-Ex` や `-E:` のような書き方(C版は `-Ex` を部位のみの指定として読む)
					inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("%s 部位・壁体名は -<部位コード> または -<部位コード>:<壁体名> と書いてください", s), 1)
				}
				// 壁体名の指定(最初の1文字を必ず英字とする)
				wd.Name = s[3:]
			}
			// 壁体名がなければ「部位のみ指定(その部位の既定壁体)」。
			// DFWL への登録は buildWall が行う。
		} else {
			// 部位コードの指定なし
			wd.Name = s
		}

		// (2) 部位・壁体のパラメータを読み取り
		// 例) `Eo=0.9 Ei=0.9 as=0.7 type=1 APR-100 APR-100/20 <P>:80.3 ;`
		//
		// 注意: 同一行に同じキーが複数回書かれた場合、C版は逐次代入なので
		// 後勝ちになる。DTO もキーごとに1フィールドなので後勝ちで一致し、
		// EXSRF の alo= のような「DTO では表せない中間状態」は生じない
		// (キーの代入に副作用がなく、層は順序付きリストとして保持するため)。
		var layer []string
		for _, s := range line[1:max(len(line)-1, 1)] {
			st := strings.IndexRune(s, '=')
			if st == -1 {
				// 層構成のトークン(解釈は下の (3))
				layer = append(layer, s)
				continue
			}

			key := strings.TrimSpace(s[:st])

			// "type"は文字列パラメータなので先に処理
			if key == "type" {
				wd.ColType = s[st+1:] // 集熱器のタイプ
				continue
			}

			dt, err := strconv.ParseFloat(s[st+1:], 64)
			if err != nil {
				// C版は atof で黙って 0 にする
				inputErrorExit(ferr, "<Walldata>", s, 1)
			}

			switch key {
			case "Ei":
				if !(dt > 0.0) {
					// 室内表面放射率が 0 以下だと放射熱交換の行列が特異になる
					// (C版は <matinv> 対角要素に０があります [<radex>] で終了コード 15)
					inputErrorExit(ferr, "<Walldata>", s, 1)
				}
				wd.Ei = &dt // 室内表面放射率
			case "Eo":
				wd.Eo = &dt // 外表面放射率
			case "as":
				wd.As = &dt // 外表面日射吸収率
			case "tra":
				wd.Tra = &dt // τα
			case "Ksu":
				wd.Ksu = &dt // 通気層内上側から屋外までの熱貫流率 [W/m2K]
			case "Ksd":
				wd.Ksd = &dt // 通気層内下側から裏面までの熱貫流率 [W/m2K]
			case "Ru":
				wd.Ru = &dt // 通気層から上面までの熱抵抗 [m2K/W]
			case "Rd":
				wd.Rd = &dt // 通気層から裏面までの熱抵抗 [m2K/W]
			case "fcu":
				wd.Fcu = &dt // Kcu / Ksu （太陽光発電設置時のアレイ温度計算のみに使用）
			case "fcd":
				wd.Fcd = &dt // Kcd / Ksd （太陽光発電設置時のアレイ温度計算のみに使用）
			case "Kc":
				wd.Kc = &dt
			case "Esu":
				wd.Esu = &dt // 通気層内上側の放射率
			case "Esd":
				wd.Esd = &dt // 通気層内下側の放射率
			case "Eg":
				wd.Eg = &dt // 透過体の中空層側表面の放射率
			case "Eb":
				wd.Eb = &dt // 集熱板の中空層側表面の放射率
			case "ag":
				wd.Ag = &dt // 透過体の日射吸収率
			case "ta":
				wd.Ta = &dt // 中空層の厚さ [mm]
			case "tnxt":
				wd.Tnxt = &dt
			case "t":
				wd.AirLayerThickness = &dt // 通気層の厚さ [mm]
			case "KHD":
				wd.KHD = &dt // 日射量年変動補正係数 (集熱板が太陽電池一体型のとき)
			case "KPD":
				wd.KPD = &dt // 経時変化補正係数 (集熱板が太陽電池一体型のとき)
			case "KPM":
				wd.KPM = &dt // アレイ負荷整合補正係数 (集熱板が太陽電池一体型のとき)
			case "KPA":
				wd.KPA = &dt // アレイ回路補正係数 (集熱板が太陽電池一体型のとき)
			case "EffInv":
				wd.EffInv = &dt // インバータ効率 (集熱板が太陽電池一体型のとき)
			case "apmax":
				// 最大出力温度係数 (集熱板が太陽電池一体型のとき)
				//
				// C版 blinit.c は strncmp(s,"apmax",5) で、しかも "ap" より先に
				// 判定するので `apmax=` は必ずこちらに入る。Go 版はキーの完全一致
				// (この switch)だが、書式仕様上のキーはすべて C版の前方一致連鎖と
				// 同じ分岐に落ちることを確認済みなので、有効な入力では等価。
				// 差が出るのは `apmaxXXX=` のような不正キーだけで、C版は黙って
				// apmax に代入し、Go 版は default で入力エラーにする。
				wd.Apmax = &dt
			case "ap":
				wd.Ap = &dt // 太陽電池裏面の対流熱伝達率
			case "Rcoloff":
				wd.Rcoloff = &dt // 太陽電池から集熱器裏面までの熱抵抗 (集熱板が太陽電池一体型のとき)
			default:
				// C版は警告して読み捨てる
				inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("%s %s 不明なキーです", wallDefLabel(wd), s), 1)
			}
		}

		// (3) 層の読み取り
		// `APR-100 APR-100/20 <P>:80.3`
		for _, tok := range layer {
			wd.Layers = append(wd.Layers, parseWallLayer(tok, ferr))
		}

		in.Walls = append(in.Walls, wd)
	}

	markLines(section, in.Walls, lines)
	return in
}

// parseWallLayer は層構成のトークン1つを解釈する。
//
// `APR-100`(材料コードと厚さ[mm])、`APR-100/20`(分割総数つき)、
// `AS1`(厚さを持たない層)、`<P>`/`<C>`/`<P>:80.3`(放射パネル発熱面位置)、
// `GPB(PCMtest_0.5)-12`(PCM 内蔵建材)を扱う。
//
// 判定の順序(まず '-' の有無、次に `<P`)は C版 blinit.c と揃えてある。
func parseWallLayer(tok string, ferr msgOut) WallLayer {
	if st := strings.IndexRune(tok, '-'); st != -1 {
		// 一般材料のとき または 一般材料で分割層数を指定するとき
		// For `APR-100` or `APR-100/20`
		var l WallLayer

		// 1) 材料コード(PCM 内蔵建材なら PCM 参照を分離する)
		l.Code, l.PCM = splitWallLayerPCM(tok[:st], ferr)

		// 2) 同一層内の分割総数と部材の厚さ
		ss := tok[st+1:]
		if strings.IndexRune(ss, '/') != -1 {
			// "20.0/2"のように分割数が指定されている場合
			sss := strings.SplitN(ss, "/", 2)
			L, err := strconv.ParseFloat(sss[0], 64)
			if err != nil {
				inputErrorExit(ferr, "<Walldata>", tok, 1)
			}
			ndiv, err := strconv.Atoi(sss[1])
			if err != nil || ndiv < 0 || math.IsNaN(L) || math.IsInf(L, 0) || L < 0 {
				// 厚さ・分割数が負・非有限(C版は分割数の配列を負・巨大な大きさで確保して落ちる)
				inputErrorExit(ferr, "<Walldata>", tok, 1)
			}
			l.Thickness = &L
			l.Divisions = &ndiv
		} else {
			// "20.0"のように分割数が指定されていない場合(分割数の既定値は buildWall が決める)
			L, err := strconv.ParseFloat(ss, 64)
			if err != nil || math.IsNaN(L) || math.IsInf(L, 0) || L < 0 {
				// 厚さが負・非有限(C版は分割数が負・巨大になり配列外を参照して落ちる)
				inputErrorExit(ferr, "<Walldata>", tok, 1)
			}
			l.Thickness = &L
		}

		return l
	}

	if strings.HasPrefix(tok, "<P") || tok == "<C>" {
		// 放射暖冷房パネル発熱面位置の指定の場合 For `<P>:80.3` or `<P>` or `<C>`
		// ※ `<C>`はマニュアルに記述が見当たらないが、`<P>`と同じ扱いにする
		l := WallLayer{Panel: true}

		// パネル熱通過有効度は `<P>` の**後ろ**に `:` を付けて書く。
		// C版 blinit.c は
		//
		//	st = &layer[jj][0] + 3;
		//	if (*st == ':') Wa->effpnl = atof(st + 1); else Wa->effpnl = 0.7;
		//
		// と4文字目(添字3)を見るので、
		//   `<P>:80.3` → 80.3、`<P:80.3>` → 添字3が '8' なので既定値 0.7、
		//   `<P>` / `<C>` → 添字3が '\0' なので既定値 0.7
		// となる。`len(tok) > 3` の条件は C版の '\0' 判定に相当する。
		if len(tok) > 3 && tok[3] == ':' {
			// パネル効率が指定されている場合
			eff, err := strconv.ParseFloat(tok[4:], 64)
			if err != nil {
				inputErrorExit(ferr, "<Walldata>", tok, 1)
			}
			l.PanelEfficiency = &eff
		}
		// パネル効率が指定されない場合の既定値(0.7)は buildWall が与える
		return l
	}

	// 表面熱伝達率、中空層熱コンダクタンスのとき、材料コードのみを指定する
	// (材料コード "alo"/"ali" は層にならないが、その判断は buildWall が行う)
	var l WallLayer
	l.Code, l.PCM = splitWallLayerPCM(tok, ferr)
	return l
}

// splitWallLayerPCM は材料コードから PCM 内蔵建材の記法
// `<code>(<pcmname>_<VolRate>)` を分離し、基材コードと PCM 参照を返す。
//
// この字句解釈は元々 Walli (blwall.go) が WELM.Code の文字列から行っていたが、
// 「parse は字句解釈のみ、build が名前解決」という DTO 層の規範に合わせて
// こちらへ移した。Walli は分離済みの WELM.PCMName / WELM.PCMRate を受け取る。
func splitWallLayerPCM(code string, ferr msgOut) (string, *WallLayerPCM) {
	st := strings.IndexRune(code, '(')
	if st == -1 {
		return code, nil
	}

	// フォーマット　　code(PCMcode_VolRate)
	base := code[:st]
	pcmcode := code[st+1:]
	sep := strings.IndexRune(pcmcode, '_')
	if sep == -1 {
		// C版 Walli は '_' が無いと NULL を参照して落ちる
		inputErrorExit(ferr, "<Walli>", "PCMの含有率が指定されていません。 "+code, 1)
	}

	// PCM含有率（Vol）
	if sep+1 > len(pcmcode)-1 {
		inputErrorExit(ferr, "<Walli>", code, 1)
	}
	rate, err := strconv.ParseFloat(pcmcode[sep+1:len(pcmcode)-1], 64)
	if err != nil {
		inputErrorExit(ferr, "<Walli>", code, 1)
	}

	return base, &WallLayerPCM{Name: pcmcode[:sep], Rate: rate}
}

// parseWbmlist は材料定義リスト(既定 `wbmlist.efl`)の内容を解釈して
// 材料カタログの DTO を返す。
//
// 1行が `<材料コード> <熱伝導率[W/mK]> <容積比熱[kJ/m3K]>` で、
// `!` 以降のコメントと空行、`*` 以降は wbmlistcount が取り除く。
func parseWbmlist(fbmlist string, ferr msgOut) []WallMaterial {
	var materials []WallMaterial

	for _, line := range wbmlistcount(fbmlist) {
		s := strings.Fields(line)
		if len(s) < 3 {
			// 欄が足りない(C版は sscanf の読み損ねを検査せず不定値のまま続ける)
			inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("wbmlist.efl `%s` は <材料コード> <熱伝導率> <容積比熱> の3欄を書いてください", line), 1)
		}

		m := WallMaterial{Code: s[0]}

		// 材料コードの重複。壁体の層は先に定義した材料を引くので、後の行は使われない。
		// (C版は警告を出して続ける。C版・旧 Go 版の検査は直前の行を見ていなかった)
		for j := range materials {
			if m.Code == materials[j].Code {
				message := fmt.Sprintf("wbmlist.efl duplicate code=<%s> (同じ材料コードが2回定義されています。後の定義は使われません)", m.Code)
				inputErrorExit(ferr, "<Walldata>", message, 1)
			}
		}

		// Cond：熱伝導率［W/mK］、Cro：容積比熱［kJ/m3K］
		var err error
		m.Cond, err = strconv.ParseFloat(s[1], 64)
		if err != nil {
			inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("wbmlist.efl Cond error: code=<%s> 熱伝導率 %q が数値ではありません", m.Code, s[1]), 1)
		}

		m.Cro, err = strconv.ParseFloat(s[2], 64)
		if err != nil {
			inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("wbmlist.efl Cro error: code=<%s> 容積比熱 %q が数値ではありません", m.Code, s[2]), 1)
		}

		materials = append(materials, m)
	}

	return materials
}

// maxWallNodes は1つの壁体の節点数(層の分割数の総和)の上限(Go 独自。壊れた入力で
// 節点数の2乗の大きさの行列を確保しないため)。
const maxWallNodes = 1000

// buildWall は Building の壁体(Walls・Materials)から内部モデル `Wall`(および部位ごとの
// 既定壁体番号 `dfwl`)を構築する。
//
// テキスト経路(Walldata・buildModel。WALL の DTO をカタログごと lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。ここで行うこと:
//   - 材料コード → 物性値の解決(b.Materials・catalog の順に名前で突き合わせる)
//   - PCM 名 → `pcm` からの引き当て(Walli 内で実施)
//   - 既定値の適用(NewWall の初期値、分割数、パネル効率)
//   - 建材一体型空気集熱器の総合熱貫流率など派生量の計算
//   - 節点別の熱抵抗・熱容量への展開(Walli)
//
// catalog は b.Materials に無い材料カタログ(Run で Building に材料が無いときの `wbmlist.efl` の内容)。
// テキスト経路はカタログを lift で b.Materials に入れているので nil。
//
// 層の並びは室内側から(Building の規約)、厚さは m・容積比熱は J/(m3·K)。分割数と入力エラーの
// 文言はテキストと同じ mm の値から作る(Layer.thicknessMM)。容積比熱は kJ/(m3·K) に戻して Walli に
// 渡す(Walli は ×1000 した値だけを使うので、lift した値はテキストと同じ結果になる)。
func buildWall(b *Building, catalog []WallMaterial, Wall *[]*WALL, dfwl *DFWL, pcm []*PCM, ferr msgOut) {
	refs := b.refs()

	// 材料リスト。Building の材料を先に置くことで、同名の材料は Building 側が優先される。
	W := make([]BMLST, 0, b.Materials.Len()+len(catalog))
	for _, m := range b.Materials.items {
		W = append(W, BMLST{Mcode: m.Name, Cond: m.Conductivity, Cro: croFromSI(m.VolumetricHeatCapacity)})
	}
	for _, m := range catalog {
		W = append(W, BMLST{Mcode: m.Code, Cond: m.Cond, Cro: m.Cro})
	}

	for i, wd := range b.Walls.items {
		Wa := NewWall()

		// 部位・壁体名の重複。ROOM は部位コードと壁体名で壁体を引き、先に定義したものが
		// 使われるので、後の定義は黙って使われない(C版は検査しない)。
		for _, prev := range b.Walls.items[:i] {
			if prev.Kind == wd.Kind && prev.Name == wd.Name {
				inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("%s 同じ部位・壁体名が2回定義されています", wallLabel(wd.Kind, wd.Name)), 1)
			}
		}
		if wd.Tnxt != nil && !(*wd.Tnxt >= 0.0 && *wd.Tnxt <= 1.0) {
			// 隣接空間への日射の分配率は 0〜1(C版は範囲を検査しない)
			inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("%s tnxt=%g 隣接空間への日射の分配率は 0 以上 1 以下にしてください", wallLabel(wd.Kind, wd.Name), *wd.Tnxt), 1)
		}

		// (1) 部位・壁体名
		Wa.name = wd.Name
		if wd.Kind != "" {
			Wa.ble = BLEType(wd.Kind[0])

			if wd.Name == "" {
				// 部位のみ指定（既定値の定義）
				switch wd.Kind[0] {
				case 'E': // 外壁
					dfwl.E = i
				case 'R': // 屋根
					dfwl.R = i
				case 'F': // 床(外部)
					dfwl.F = i
				case 'i': // 内壁
					dfwl.i = i
				case 'c': // 天井(内部)
					dfwl.c = i
				case 'f': // 床(内部)
					dfwl.f = i
				}
			}
		}

		// (2) 部位・壁体のパラメータ
		Wa.ColType = wd.CollectorType
		if wd.Ei != nil {
			Wa.Ei = *wd.Ei
		}
		if wd.Eo != nil {
			Wa.Eo = *wd.Eo
		}
		if wd.As != nil {
			Wa.as = *wd.As
		}
		if wd.Tra != nil {
			Wa.tra = *wd.Tra
		}
		if wd.Ksu != nil {
			Wa.Ksu = *wd.Ksu
		}
		if wd.Ksd != nil {
			Wa.Ksd = *wd.Ksd
		}
		if wd.Ru != nil {
			Wa.Ru = *wd.Ru
		}
		if wd.Rd != nil {
			Wa.Rd = *wd.Rd
		}
		if wd.Fcu != nil {
			Wa.fcu = *wd.Fcu
		}
		if wd.Fcd != nil {
			Wa.fcd = *wd.Fcd
		}
		if wd.Kc != nil {
			Wa.Kc = *wd.Kc
		}
		if wd.Esu != nil {
			Wa.dblEsu = *wd.Esu
		}
		if wd.Esd != nil {
			Wa.dblEsd = *wd.Esd
		}
		if wd.Eg != nil {
			Wa.Eg = *wd.Eg
		}
		if wd.Eb != nil {
			Wa.Eb = *wd.Eb
		}
		if wd.Ag != nil {
			Wa.ag = *wd.Ag
		}
		if wd.GapThickness != nil {
			Wa.ta = *wd.GapThickness // [m](テキストの mm / 1000.0)
		}
		if wd.Tnxt != nil {
			Wa.tnxt = *wd.Tnxt
		}
		if wd.AirLayerThickness != nil {
			Wa.air_layer_t = *wd.AirLayerThickness // [m](テキストの mm / 1000.0)
		}
		if wd.KHD != nil {
			Wa.PVwallcat.KHD = *wd.KHD
		}
		if wd.KPD != nil {
			Wa.PVwallcat.KPD = *wd.KPD
		}
		if wd.KPM != nil {
			Wa.PVwallcat.KPM = *wd.KPM
		}
		if wd.KPA != nil {
			Wa.PVwallcat.KPA = *wd.KPA
		}
		if wd.EffInv != nil {
			Wa.PVwallcat.EffINO = *wd.EffInv
		}
		if wd.Apmax != nil {
			Wa.PVwallcat.Apmax = *wd.Apmax
		}
		if wd.Ap != nil {
			Wa.PVwallcat.Ap = *wd.Ap
		}
		if wd.Rcoloff != nil {
			Wa.PVwallcat.Rcoloff = *wd.Rcoloff
			Wa.PVwallcat.Kcoloff = 1. / Wa.PVwallcat.Rcoloff
		}

		// (3) 層構成(室内側から。屋根・天井のテキストの層順の反転は lift が済ませている)

		Wa.welm = []WELM{
			{
				Code: "ali", //内表面熱伝達率
				L:    FNAN,
				ND:   0,
				Cond: FNAN,
				Cro:  FNAN,
			},
		}

		nodes := 0 // 壁体内の節点数(分割数の総和)
		for li := range wd.Layers {
			l := &wd.Layers[li]
			code := ""
			if !l.Panel {
				code = lowerName(refs, &b.Materials, l.Material, "材料")
			}
			switch {
			case l.Panel:
				// 放射暖冷房パネル発熱面位置
				Wa.Ip = len(Wa.welm) - 1
				if l.PanelEfficiency != nil {
					Wa.effpnl = *l.PanelEfficiency
				} else {
					Wa.effpnl = 0.7
				}

			case l.Thickness != nil:
				// 厚さのある一般材料
				L := l.thicknessMM() // 部材厚さ [mm]
				var ND int           // 内部分割数
				if l.Divisions != nil {
					ND = *l.Divisions - 1
				} else if L >= 50. {
					ND = int((L - 50.) / 50.)
				} else {
					// 50mm未満の場合は分割しない
					ND = 0
				}
				nodes += ND + 1
				if nodes > maxWallNodes {
					// 壁体の節点数が過大(厚さ・分割数が桁外れ)。C版は巨大な配列を確保しようとして
					// ハングする・落ちる。Go 版は入力エラー(終了コード 1)。
					inputErrorExit(ferr, "<Walldata>", fmt.Sprintf("%s %s-%g", Wa.name, code, L), 1)
				}
				Wa.welm = append(Wa.welm, newWELM(refs, code, l.PCM, ND, *l.Thickness))

			case code != "alo" && code != "ali":
				// 表面熱伝達率、中空層熱コンダクタンスのとき、材料コードのみを指定する
				Wa.welm = append(Wa.welm, newWELM(refs, code, l.PCM, 0, 0.0))
			}
		}
		jw := len(Wa.welm) - 1

		if Wa.Ip < 0 && Wa.tra > 0. {
			// τα を書いた建材一体型空気集熱器に空気流通層 <P> が無い。C版は検査が <P> のある
			// 場合の分岐の中にあって働かず、集熱器ではない普通の壁体として計算を続ける。
			s := fmt.Sprintf("%s 建築一体型空気集熱の空気流通層<P>が未定義です(tra= を書いた壁体には <P> を書いてください)", wallLabel(wd.Kind, wd.Name))
			inputErrorExit(ferr, "<Walldata>", s, 1)
		}

		// (4) 建材一体型空気集熱器の総合熱貫流率の計算、データ入力状況のチェック
		if Wa.Ip >= 0 {
			if Wa.tra > 0. {
				// 壁種類 -> 建材一体型空気集熱器
				Wa.WallType = 'C'

				if (Wa.Ksu > 0. && Wa.Ksd > 0.) || (Wa.Rd > 0. && (Wa.Ru >= 0. || Wa.ta > 0.)) {

					if strings.HasPrefix(Wa.ColType, "A") {
						// 集熱器のタイプ = A1,A2,A2P or A3
						if Wa.Ksu > 0. {
							// 熱抵抗が入力されていない
							Wa.Kcu = Wa.fcu * Wa.Ksu
							Wa.Kcd = Wa.fcd * Wa.Ksd
							Wa.Kc = Wa.Kcu + Wa.Kcd
							Wa.ku = Wa.Kcu / Wa.Kc
							Wa.kd = Wa.Kcd / Wa.Kc
						} else {
							// 熱抵抗が入力されている
							Wa.chrRinput = true
						}
					} else if strings.HasPrefix(Wa.ColType, "W") {
						// 集熱器のタイプ = W3
						Wa.Ko = Wa.Ksu + Wa.Ksd
						Wa.ku = Wa.Ksu / Wa.Ko
						Wa.kd = Wa.Ksd / Wa.Ko
					}

					// PVがある場合は事前計算をする
					if Wa.PVwallcat.KHD > 0. {
						PVwallPreCalc(&Wa.PVwallcat)
					}
				} else {
					// C版は警告を出して、熱貫流率 0 のまま計算を続ける
					s := fmt.Sprintf("%s 建築一体型空気集熱の熱貫流率Ku、Kdが未定義です(Ksu= と Ksd=、または Rd= と Ru= か ta= を書いてください)", wallLabel(wd.Kind, wd.Name))
					inputErrorExit(ferr, "<Walldata>", s, 1)
				}

				if Wa.chrRinput == false && (Wa.Kc < 0. || Wa.Ksu < 0. || Wa.Ksd < 0.) {
					s := fmt.Sprintf("%s 建築一体型空気集熱の熱貫流率Kc、Kdd、Kudが未定義です", wallLabel(wd.Kind, wd.Name))
					inputErrorExit(ferr, "<Walldata>", s, 1)
				}
			} else {
				// 壁種類 -> 床暖房等放射パネル
				Wa.WallType = WallType_P
			}
		}

		// (5) 材料物性の引き当てと節点別の熱抵抗・熱容量への展開
		Wa.N = jw + 1
		Walli(W, Wa, pcm, ferr)

		*Wall = append(*Wall, Wa)
	}
}

// wallLabel は入力エラーのメッセージ用に壁体を WALL の書き方(`-E:name` / `-E` / `name`)で表す。
func wallLabel(kind, name string) string {
	switch {
	case kind == "":
		return name
	case name == "":
		return "-" + kind
	default:
		return "-" + kind + ":" + name
	}
}

// wallDefLabel は parseWall で読み取り中の壁体を wallLabel の形で表す。
func wallDefLabel(wd WallDef) string {
	return wallLabel(wd.Ble, wd.Name)
}

// newWELM は材料コード code・含浸させた PCM p の層から内部モデルの層 WELM を作る。
// ND は内部分割数、L は部材厚さ [m]。物性値(Cond/Cro)は Walli が埋める。
func newWELM(refs *lowerer, code string, p *LayerPCM, ND int, L float64) WELM {
	w := WELM{
		Code: code,
		ND:   ND,
		L:    L,
	}
	if p != nil {
		w.PCMName = lowerName(refs, &refs.b.PCMs, p.PCM, "PCM")
		w.PCMRate = p.Rate
	}
	return w
}

/* ------------------------------------------------ */

/*
Windowdata (Window Data Input)

この関数は、建物の窓の仕様データを読み込み、
対応する構造体に格納します。
これには、窓の熱的特性、光学特性、および日射制御に関する情報が含まれます。

建築環境工学的な観点:
  - **窓の熱的・光学的特性の定義**: 窓は、建物の熱負荷や昼光利用に大きな影響を与える要素です。
    この関数は、窓の熱的・光学的特性を定義する以下のパラメータを読み込みます。
  - `tgtn`: 日射透過率。窓を透過する日射の割合を示し、日射熱取得量に影響します。
  - `Bn`: 吸収日射取得率。窓が日射を吸収する割合を示し、窓の表面温度上昇に影響します。
  - `Rwall`: 窓部材熱抵抗 [m2K/W]。窓の断熱性能を示し、熱損失・熱取得に影響します。
  - `Ei`, `Eo`: 室内・外表面放射率。窓表面からの放射熱伝達に影響します。
  - `Cidtype`: 入射角特性の種類。日射の入射角によって透過率や吸収率が変化する特性をモデル化します。
  - **日射制御の考慮**: `W.RStrans`は、
    室内透過日射が窓室内側への入射日射を屋外に透過するかどうかを示します。
    これは、窓からの日射熱取得を制御するための重要なパラメータです。
  - **熱負荷と昼光利用のバランス**: 窓は、日射熱取得による冷房負荷の増加や、
    熱損失による暖房負荷の増加といった負の側面を持つ一方で、
    昼光利用による照明エネルギーの削減や、
    視覚的な快適性の向上といった正の側面も持ちます。
    これらのパラメータを適切に設定することで、
    熱負荷と昼光利用のバランスを考慮した窓の設計を検討できます。

この関数は、建物の窓の熱的・光学的挙動を詳細にモデル化し、
熱負荷計算、エネルギー消費量予測、
省エネルギー対策の検討、および快適性評価を行うための重要なデータ入力機能を提供します。

# 処理の分割

処理は次の2つに分割されている(doc/library_api_design.md 判断1)。

	parseWindow : WINDOW セクションのトークン列 → WindowInput (DTO)
	liftedWindow: DTO → Building
	buildWindow : Building → []*WINDOW (内部モデル)

Building から直接モデルを組み立てたい場合は buildWindow を単独で呼べばよい。
テキスト経路も必ずこの経路を通るため、比較テストが DTO→構築 を毎回検証する。
*/
func Windowdata(section *EeTokens, Window *[]*WINDOW, ferr msgOut) {
	buildWindow(liftedWindow(parseWindow(section, ferr)), Window, ferr)
}

// parseWindow は WINDOW セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、既定値の適用・名前の重複検査は
// 一切行わない(buildWindow の担当)。
//
// キーの解析について: C版 blinit.c は `*s == 't'` / `*s == 'B'` / `*s == 'R'`
// (先頭1文字)と `strncmp(s,"Ei",2)` / `strncmp(s,"Eo",2)` /
// `strncmp(s,"Cidtype",7)`(前方一致)で分岐するが、書式仕様上のキーは
// すべて下の完全一致 switch と同じ分岐に落ちる(検証済み)。差が出るのは
// `tXXX=` のような不正キーだけで、C版は黙って tgtn に代入し、Go版は警告を出す。
func parseWindow(section *EeTokens, ferr msgOut) *WindowInput {
	E := fmt.Sprintf(ERRFMT, "WINDOW")

	in := new(WindowInput)
	var lines []int // in.Windows の元の行

	for section.IsEnd() == false {
		line := section.GetLogicalLine()
		if len(line) == 0 {
			// セクション終端の '*' が無いまま入力が終わった(C版は読み続けて落ちる)
			inputErrorExit(ferr, "<Windowdata>", "*", 1)
		}

		if line[0] == "*" {
			break
		}

		var wd WindowDef
		lines = append(lines, section.lastLine())

		// 名称
		wd.Name = line[0]

		// プロパティの設定
		for _, s := range line[1:max(len(line)-1, 1)] {
			// 室内透過日射が窓室内側への入射日射を屋外に透過する場合'y'
			if s == "-RStrans" {
				wd.RStrans = true
				continue
			}

			//キー・バリューの分離
			st := strings.IndexRune(s, '=')
			if st == -1 {
				// C版は strchr(s,'=') の NULL+1 を読んで落ちる
				inputErrorExit(ferr, "<Windowdata>", fmt.Sprintf("%s %s\n", E, s), 1)
			}
			key := s[:st]
			value := s[st+1:]

			// 入射角特性の種類だけは文字列パラメータなので先に処理
			if key == "Cidtype" {
				wd.Cidtype = strings.Trim(value, "'")
				continue
			}

			switch key {
			case "t", "B", "R", "Ei", "Eo":
				// 下で小数として読む
			default:
				// C版は警告して読み捨てる(日除けは WINDOW ではなく ROOM の窓の `sb=` で指定する)
				inputErrorExit(ferr, "<Windowdata>", fmt.Sprintf("%s %s %s 不明なキーです", E, wd.Name, s), 1)
			}

			// 小数読み取り
			realValue, err := strconv.ParseFloat(value, 64)
			if err != nil {
				// C版は atof で黙って 0 にする
				inputErrorExit(ferr, "<Windowdata>", fmt.Sprintf("%s %s\n", E, s), 1)
			}

			// 値の設定
			switch key {
			case "t":
				wd.SolarTransmittance = &realValue // 日射透過率
			case "B":
				wd.AbsorbedSolarGain = &realValue // 吸収日射取得率
			case "R":
				wd.ThermalResistance = &realValue // 窓部材熱抵抗 [m2K/W]
			case "Ei":
				if !(realValue > 0.0) {
					// 室内表面放射率が 0 以下だと放射熱交換の行列が特異になる
					// (C版は <matinv> 対角要素に０があります [<radex>] で終了コード 15)
					inputErrorExit(ferr, "<Windowdata>", fmt.Sprintf("%s %s\n", E, s), 1)
				}
				wd.Ei = &realValue // 室内表面放射率(0.9)
			case "Eo":
				wd.Eo = &realValue // 外表面放射率(0.9)
			}

			//NOTE: 以下の項目を入力する箇所が不明
			// 窓ガラス面積 Ag, 開口面積 Ao, 幅 W, 高さ H, ??? K
		}

		in.Windows = append(in.Windows, wd)
	}

	markLines(section, in.Windows, lines)
	return in
}

// buildWindow は Building の窓(Windows)から内部モデル `Window` を構築する。
//
// テキスト経路(Windowdata・buildModel。WINDOW の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。
// ここで行うこと:
//   - 既定値の適用(NewWINDOW の初期値: Ei=Eo=0.9, Cidtype="N", ほかは 0)
//   - 窓名称の重複検査
func buildWindow(b *Building, Window *[]*WINDOW, ferr msgOut) {
	*Window = make([]*WINDOW, 0, b.Windows.Len())

	for _, w := range b.Windows.items {
		wd := &w.WindowDef

		W := NewWINDOW()
		W.Name = wd.Name

		// 名前の重複確認。ROOM は窓名で先に定義した窓を引くので、後の定義は使われない。
		//
		// 注意: C版 blinit.c は `for (k = 0; k < i - 1; k++)` と1つ手前までしか
		// 見ないため、直前の窓と同名の場合を検出できず、検出しても警告して続ける。
		// Go版は全件を見て、入力エラーで止める。
		for _, Wc := range *Window {
			if W.Name == Wc.Name {
				ss := fmt.Sprintf("<WINDOW>  WindowName Already Defined  (%s)", W.Name)
				inputErrorExit(ferr, "<Windowdata>", ss, 1)
			}
		}
		if wd.Cidtype != "" && wd.Cidtype != "N" {
			// 入射角特性は N(普通透明ガラス)だけ。C版は計算の毎時刻に
			// "xxxxx <eebslib.c  CidType=..." を出して、入射角特性 0 のまま続ける。
			inputErrorExit(ferr, "<Windowdata>", fmt.Sprintf("<WINDOW> %s Cidtype=%s 入射角特性の種類は N だけです", W.Name, wd.Cidtype), 1)
		}

		if wd.SolarTransmittance != nil {
			W.tgtn = *wd.SolarTransmittance
		}
		if wd.AbsorbedSolarGain != nil {
			W.Bn = *wd.AbsorbedSolarGain
		}
		if wd.ThermalResistance != nil {
			W.Rwall = *wd.ThermalResistance
		}
		if wd.Ei != nil {
			W.Ei = *wd.Ei
		}
		if wd.Eo != nil {
			W.Eo = *wd.Eo
		}
		if wd.Cidtype != "" {
			W.Cidtype = wd.Cidtype
		}
		W.RStrans = wd.RStrans

		*Window = append(*Window, W)
	}
}

/* --------------------------------------------------- */

/*
Snbkdata (Sunbreak Data Input)

この関数は、日よけ（庇、袖壁、ルーバーなど）の仕様データを読み込み、
対応する構造体に格納します。
これらのデータは、日射遮蔽による日射熱取得の抑制や、
日影の形成による室内環境への影響を評価するために不可欠です。

建築環境工学的な観点:
  - **日射遮蔽の重要性**: 夏季の過度な日射熱取得は、
    冷房負荷の増加や室内温度の上昇を引き起こし、
    エネルギー消費量や快適性に悪影響を与えます。
    日よけは、窓からの日射侵入を効果的に遮蔽し、
    冷房負荷を軽減するパッシブな手法として重要です。
  - **日よけの形状と寸法**: 日よけの種類（庇、袖壁、ルーバーなど）や、
    その寸法（奥行き`D`、高さ`H`、幅`W`、窓からの距離`H1`, `W1`, `W2`など）は、
    日射遮蔽効果に直接影響します。
    この関数は、これらの幾何学的パラメータを読み込み、
    日影計算の基礎データを提供します。
  - **日影計算の基礎**: 日よけによって形成される日影の範囲は、
    太陽の高度角や方位角、そして日よけの形状と寸法によって決まります。
    正確な日影計算は、
  - **日射熱取得の予測**: 窓面への日射入射量を正確に予測し、
    冷房負荷を評価します。
  - **昼光利用の検討**: 日影によって昼光が遮られすぎないか、
    あるいは適切な昼光が確保されるかを検討します。
  - **日影規制の遵守**: 都市部における日影規制を遵守した建物設計を行う上で不可欠です。
  - **入力チェック**: `typstr`や`code`を用いた入力チェックは、
    入力データの整合性を確保し、シミュレーションの信頼性を高めます。

この関数は、建物の日射遮蔽計画をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。

# 処理の分割

処理は次の2つに分割されている(doc/library_api_design.md 判断1)。

	parseSunbrk : SUNBRK セクションのトークン列 → SunbrkInput (DTO)
	buildSunbrk : DTO → []*SNBK (内部モデル)

`typstr` によるタイプ別の入力チェックは「どの寸法が与えられたか」の意味検証なので
buildSunbrk 側に置いてある。DTO は寸法を `*float64`(nil=未指定)で持つため、
チェックに必要な情報が DTO を通っても失われない。

引数 dsn(セクション名)は分割後は使用しない。呼び出し元(eeinput_s.go)が渡す値は
常に "SUNBRK" で、buildSunbrk はそれを直接埋め込む。Exsfdata が DTO 分割後に
dsn を使わなくなったのと同じ扱い。
*/
func Snbkdata(section *EeTokens, dsn string, Snbk *[]*SNBK, ferr msgOut) {
	buildSunbrk(liftedSunbrk(parseSunbrk(section, ferr)), Snbk, ferr)
}

// parseSunbrk は SUNBRK セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、タイプ名の解釈・タイプの引き継ぎ・
// 寸法の組み合わせの検査(typstr)は一切行わない(buildSunbrk の担当)。
//
// キーの解析について: C版 blinit.c は `sscanf(s, "%[^=]=%s", key, v)` で
// キーを切り出して `strcmp` で完全一致比較するので、下の switch と同じ分岐になる。
// (WALL/WINDOW と違い前方一致は使われていない。)
func parseSunbrk(section *EeTokens, ferr msgOut) *SunbrkInput {
	in := new(SunbrkInput)
	var lines []int // in.Sunbreaks の元の行
	Er := fmt.Sprintf(ERRFMT, "SUNBRK")

	for section.IsEnd() == false {

		fields := section.GetLogicalLine()
		if len(fields) == 0 {
			// セクション終端の '*' が無いまま入力が終わった(C版は読み続けてハングする)
			inputErrorExit(ferr, "<Snbkdata>", "*", 1)
		}
		if fields[0] == "*" {
			break
		}
		if last := fields[len(fields)-1]; last != ";" && last != "*" {
			// `;` も `*` も無いまま入力が終わった(C版は読み続けてハングする)
			inputErrorExit(ferr, "<Snbkdata>", fmt.Sprintf("%s %s *\n", Er, fields[0]), 1)
		}

		var sd SunbrkDef
		lines = append(lines, section.lastLine())

		// 名前
		sd.Name = fields[0]

		for _, s := range fields[1:max(len(fields)-1, 1)] {
			// キー・バリューの分離
			st := strings.IndexRune(s, '=')
			if st == -1 {
				// C版は sscanf("%[^=]=%s") で key に読んだまま未知のキーとして警告して続行する
				inputErrorExit(ferr, "<Snbkdata>", fmt.Sprintf("%s %s %s\n", Er, sd.Name, s), 1)
			}
			key := s[:st]
			v := s[st+1:]

			switch key {
			case "type":
				// 日除けのタイプ。先頭の `-` は日影と日照の反転指定。
				// タイプ名の妥当性検査は buildSunbrk が行う。
				if strings.HasPrefix(v, "-") {
					sd.Reverse = true
					sd.Type = v[1:]
				} else {
					sd.Reverse = false
					sd.Type = v
				}

			case "window":
				// For `window=HhhhxWwww`
				sd.WindowHeight, sd.WindowWidth = parseSunbrkWindow(v, sd.Name, Er, ferr)

			case "D":
				// 庇の付け根から先端までの長さ
				sd.Depth = parseSunbrkFloat(v, sd.Name, s, Er, ferr)

			case "T":
				// 開口部の上端から壁の上端までの距離
				sd.Top = parseSunbrkFloat(v, sd.Name, s, Er, ferr)

			case "L":
				// 開口部の左端から壁の左端までの距離
				sd.Left = parseSunbrkFloat(v, sd.Name, s, Er, ferr)

			case "R":
				// 開口部の右端から壁の右端までの距離
				sd.Right = parseSunbrkFloat(v, sd.Name, s, Er, ferr)

			case "B":
				// 地面から開口部の下端までの高さ
				sd.Bottom = parseSunbrkFloat(v, sd.Name, s, Er, ferr)

			default:
				// C版は警告して続行する(Go 版は停止。文言は C版と同じ)
				inputErrorExit(ferr, "<Snbkdata>", fmt.Sprintf("%s %s %s\n", Er, sd.Name, s), 1)
			}
		}

		in.Sunbreaks = append(in.Sunbreaks, sd)
	}

	markLines(section, in.Sunbreaks, lines)
	return in
}

// parseSunbrkFloat は SUNBRK の寸法1つを読む。
func parseSunbrkFloat(v, name, s, Er string, ferr msgOut) *float64 {
	d, err := strconv.ParseFloat(v, 64)
	if err != nil {
		// C版は atof で黙って 0 にする
		inputErrorExit(ferr, "<Snbkdata>", fmt.Sprintf("%s %s %s\n", Er, name, s), 1)
	}
	return &d
}

// parseSunbrkWindow は `window=HhhhxWwww` の値部分を読んで
// 開口部の高さ・幅を返す(書かれなかった方は nil)。
//
// C版 blinit.c は `sscanf(v, "%c%lfx%c%lf", &k[0], &val[0], &k[1], &val[1])` と
// 読んでから k[0]/k[1] が 'H' か 'W' かで振り分けるので、**H と W はどちらが先でも
// よく、同じ記号が2回現れれば後勝ち**になる。ここでも同じ規則で読む
// (旧 Go 版は `H...xW...` の順序を強制していた)。
func parseSunbrkWindow(v, name, Er string, ferr msgOut) (height, width *float64) {
	bad := func() {
		// C版は sscanf の読み損ねを検査せず不定値のまま続行する
		inputErrorExit(ferr, "<Snbkdata>", fmt.Sprintf("%s %s window=%s\n", Er, name, v), 1)
	}
	hw := strings.Split(v, "x")
	if len(hw) < 2 {
		bad()
	}

	// C版の sscanf は2つ目までしか読まないので、3つ目以降は無視する
	for _, s := range hw[:2] {
		if len(s) < 2 {
			bad()
		}

		val, err := strconv.ParseFloat(s[1:], 64)
		if err != nil {
			bad()
		}

		switch s[0] {
		case 'H':
			// 開口部の高さ
			height = &val
		case 'W':
			// 開口部の幅
			width = &val
		default:
			bad()
		}
	}

	return height, width
}

// buildSunbrk は Building の日除け(Sunbreaks)から内部モデル `Snbk` を構築する。
//
// テキスト経路(Snbkdata・buildModel。SUNBRK の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。
// ここで行うこと:
//   - 日除けタイプ名 → SNBK.Type(数値)の変換と、`type=` 省略時の引き継ぎ
//   - 与えられた寸法の組み合わせ(C版の `code` 配列)とタイプの整合検査
//   - 袖壁 (S / SL) の左右・左のみ・右のみの判別
func buildSunbrk(b *Building, Snbk *[]*SNBK, ferr msgOut) {
	// 入力チェック用パターン文字列
	typstr := []string{
		"HWDTLR.", // 庇
		"HWDTLRB", // 袖壁(その1)　(左右)
		"HWDTL.B", // 袖壁(その2)　(左のみ)
		"HWDT.RB", // 袖壁(その3)　(右のみ)
		"HWDT...", // 長い庇
		"HWD.LR.", // 長い袖壁(その1) (左右)
		"HWD.L..", // 長い袖壁(その2) (左のみ)
		"HWD..R.", // 長い袖壁(その3) (右のみ)
		"HWDTLRB", // ルーバー
	}

	// C版 blinit.c の dsn は呼び出し元(eeinput_s.c)が渡すセクション名で、常に "SUNBRK"。
	Er := fmt.Sprintf(ERRFMT, "SUNBRK")

	// C版の type は while ループの外側のローカル変数なので、`type=` を書かなかった
	// エントリは直前のエントリのタイプを引き継ぐ。Ksi は SNBK ごとに 0 に戻る。
	Type := 0

	*Snbk = make([]*SNBK, 0, b.Sunbreaks.Len())

	for _, sd := range b.Sunbreaks.items {

		S := NewSNBK()

		// 名前
		S.Name = sd.Name

		// 入力チェック用
		code := [7]rune{'.', '.', '.', '.', '.', '.', '.'}

		// 日除けの種類。`type=` を書かなかった場合は Type を更新しない(引き継ぎ)。
		// Reverse だけが真になるのは `type=-` と書いた場合で、C版もタイプ不正の
		// 警告を出しつつ Ksi=1 にするので、そこも合わせてある。
		if sd.Type != "" || sd.Reverse {
			if sd.Reverse {
				S.Ksi = 1
			} else {
				S.Ksi = 0
			}

			switch sd.Type {
			case SunbrkTypeH:
				Type = 1 // 一般の庇
			case SunbrkTypeHL:
				Type = 5 // 長い庇
			case SunbrkTypeS:
				Type = 2 // 袖壁
			case SunbrkTypeSL:
				Type = 6 // 長い袖壁
			case SunbrkTypeK:
				Type = 9 // 格子ルーバー
			default:
				// C版は警告して、直前の日除けのタイプのまま続ける
				E := fmt.Sprintf("%s %s `%s` is invalid (日除けタイプ type= は H HL S SL K のいずれか。先頭の - は反転)", Er, sd.Name, sd.Type)
				inputErrorExit(ferr, "<Snbkdata>", E, 1)
			}
		}
		if Type == 0 {
			// 先頭の日除けに type= が無い(C版はタイプ 0 として影を計算しない)
			E := fmt.Sprintf("%s %s type= がありません(type= を省略できるのは、直前の日除けのタイプを引き継ぐ2つ目以降だけです)", Er, sd.Name)
			inputErrorExit(ferr, "<Snbkdata>", E, 1)
		}

		// 寸法。どれが与えられたかを code に記録する(C版と同じ順序)。
		if sd.WindowHeight != nil {
			S.H = *sd.WindowHeight
			code[0] = 'H'
		}
		if sd.WindowWidth != nil {
			S.W = *sd.WindowWidth
			code[1] = 'W'
		}
		if sd.Depth != nil {
			S.D = *sd.Depth
			code[2] = 'D'
		}
		if sd.Top != nil {
			S.H1 = *sd.Top
			code[3] = 'T'
		}
		if sd.Left != nil {
			S.W1 = *sd.Left
			code[4] = 'L'
		}
		if sd.Right != nil {
			S.W2 = *sd.Right
			code[5] = 'R'
		}
		if sd.Bottom != nil {
			S.H2 = *sd.Bottom
			code[6] = 'B'
		}

		// 日除けの種類
		S.Type = Type

		// 日除けの種類ごとに入力チェック(C版は警告を出して続ける。袖壁で合わない
		// ときの警告は C版でも働かず、黙って両側の袖壁として計算する)
		codeStr := string(code[:])
		bad := false
		switch Type {
		case 1, 5, 9:
			// 庇 or ルーバー
			bad = codeStr != typstr[Type-1]
		case 2, 6:
			// 袖壁
			if codeStr != typstr[Type-1] {
				bad = true
				for j := 1; j < 3; j++ {
					if codeStr == typstr[Type+j-1] {
						S.Type = Type + j
						bad = false
						break
					}
				}
			}
		}
		if bad {
			E := fmt.Sprintf("%s %s  type=%d %s (このタイプで書く寸法と合いません。format/SUNBRK.md の「タイプごとに書く寸法」を参照)", Er, sd.Name, Type, codeStr)
			inputErrorExit(ferr, "<Snbkdata>", E, 1)
		}

		*Snbk = append(*Snbk, S)
	}
}

/*
NewSNBK (New Sunbreak Object)

この関数は、新しい日よけ（庇、袖壁、ルーバーなど）のデータ構造を初期化します。

建築環境工学的な観点:
  - **日よけの初期化**: 日よけのシミュレーションを行う前に、
    その幾何学的パラメータ（幅`W`、高さ`H`、奥行き`D`、窓からの距離`W1`, `W2`, `H1`, `H2`など）を
    デフォルト値（通常はゼロ）で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **日影計算の基礎**: これらのパラメータは、
    日よけによって形成される日影の形状や範囲を計算するための基礎となります。
    正確な初期化は、日射遮蔽効果の評価や、
    日影規制の遵守をシミュレーションする上で重要です。

この関数は、建物の日射遮蔽計画をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための基礎的な役割を果たします。
*/
func NewSNBK() *SNBK {
	S := new(SNBK)
	S.Name = ""
	S.W = 0.0
	S.H = 0.0
	S.D = 0.0
	S.W1 = 0.0
	S.W2 = 0.0
	S.H1 = 0.0
	S.H2 = 0.0
	S.Type = 0
	S.Ksi = 0
	return S
}

/************************************************************/

/*
wbmlistcount (Wall Building Material List Count)

この関数は、壁体構成材料のリストファイル（`wbmlist.efl`）を読み込み、
コメント行や空行を除外した有効なデータ行を抽出します。
これは、壁体の熱的特性を定義するための材料データを準備する際に用いられます。

建築環境工学的な観点:
  - **材料データの準備**: 建物の壁体は、様々な材料（コンクリート、断熱材、石膏ボードなど）で構成されます。
    これらの材料の熱伝導率や比熱などの物性値は、
    壁体全体の熱貫流率や熱容量を計算する上で不可欠です。
    この関数は、これらの材料データを効率的に読み込むための前処理を行います。
  - **入力ファイルの解析**: `wbmlist.efl`のような外部ファイルからデータを読み込む際、
    コメント行（`*`で始まる行）や、
    データ以外の情報（`!`で始まるコメント）を除外することで、
    正確なデータのみを抽出します。
    `strings.TrimSpace(s)`は、行頭・行末の空白を除去し、
    データの整形を行います。

この関数は、建物の壁体の熱的挙動を詳細にモデル化し、
熱負荷計算、エネルギー消費量予測、
省エネルギー対策の検討、および快適性評価を行うための重要なデータ準備機能を提供します。
*/
func wbmlistcount(fi string) []string {
	N := make([]string, 0)

	reader := strings.NewReader(fi)
	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		s := scanner.Text()

		if strings.HasPrefix(s, "*") {
			break
		}

		//コメントを読み飛ばす
		st := strings.IndexRune(s, '!')
		if st != -1 {
			s = s[:st]
		}

		//ゴミ除去
		s = strings.TrimSpace(s)

		if s != "" {
			N = append(N, s)
		}
	}

	return N
}
