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

package eeslism

import (
	"fmt"
	"math"
	"strconv"
)

/*

  入力データの読み込み
  FILE=DATAIN.c
  Create Date=1999.6.7
*/

/*
DTO 層(日影・幾何グループ)

DATAIN.c 系の読み込みは、次の2段に分割されている(doc/library_api_design.md 判断1)。

	parseDivid    / buildDivid    : DIVID    → DividInput    → e79.go の DE / monten
	parseCoordnt  / buildCoordnt  : COORDNT  → CoordntInput  → []*BBDP
	parseObs      / buildObs      : OBS      → ObsInput      → []*OBS
	parseTree     / buildTree     : TREE     → TreeInput     → []*TREE
	parsePolygon  / buildPolygon  : POLYGON  → PolygonInput  → []*POLYGN

C 版に対応する `HISASHI` / `BARUKO` / `SODEK` / `SCREEN` / `rmpdata` /
`rectdata` / `cubdata` / `tridata` は、いずれも**トークンを読むだけ**の関数なので
parse 側に属する。関数名は C 版との読み比べのために維持したまま、
書き込み先を内部構造体(sunblk / RRMP / OBS)から DTO へ移してある。

`SBLKInit` / `RRMPInit` / `MADOInit` / `bdpinit` / `treeinit` / `polyinit` /
`obsinit` は既定値を持つ内部構造体を作る関数なので build 側に属する。

型定義は dto_shadow.go を参照。
*/

// getPoint2D は `<x> <y>` の2トークンを読んで Point2D を返す。
//
// 複合リテラルの中で GetFloat() を並べても Go の評価順は左から右で定まるが、
// 「トークンを読む順序」がロジックの本体なので、明示的に読んでから組み立てる。
func getPoint2D(fi *EeTokens, ferr msgOut, key, what string) *Point2D {
	x := fi.GetFloat(ferr, key, what)
	y := fi.GetFloat(ferr, key, what)
	return &Point2D{X: x, Y: y}
}

// getPoint3D は `<x> <y> <z>` の3トークンを読んで Point3D を返す。
func getPoint3D(fi *EeTokens, ferr msgOut, key, what string) *Point3D {
	x := fi.GetFloat(ferr, key, what)
	y := fi.GetFloat(ferr, key, what)
	z := fi.GetFloat(ferr, key, what)
	return &Point3D{X: x, Y: y, Z: z}
}

// getSizeWH は `<W> <H>` の2トークンを読んで SizeWH を返す。
func getSizeWH(fi *EeTokens, ferr msgOut, key, what string) *SizeWH {
	w := fi.GetFloat(ferr, key, what)
	h := fi.GetFloat(ferr, key, what)
	return &SizeWH{W: w, H: h}
}

// getColorRGB は `<r> <g> <b>` の3トークンを読んで ColorRGB を返す。
func getColorRGB(fi *EeTokens, ferr msgOut, key, what string) *ColorRGB {
	r := fi.GetFloat(ferr, key, what)
	g := fi.GetFloat(ferr, key, what)
	b := fi.GetFloat(ferr, key, what)
	return &ColorRGB{R: r, G: g, B: b}
}

// applyColorRGB は DTO の色指定を内部構造体の rgb 配列へ写す。
// nil(`-rgb` 未指定)なら既定値 (dr, dg, db) を入れる。
func applyColorRGB(rgb []float64, c *ColorRGB, dr, dg, db float64) {
	if c != nil {
		rgb[0], rgb[1], rgb[2] = c.R, c.G, c.B
	} else {
		rgb[0], rgb[1], rgb[2] = dr, dg, db
	}
}

/*
HISASHI (Awning Data Input)

この関数は、庇（ひさし）の仕様データを入力ファイルから読み込み、
対応する構造体（`sunblk`）に格納します。
庇は、窓からの日射侵入を抑制し、冷房負荷を軽減する重要な日射遮蔽部材です。

建築環境工学的な観点:
  - **日射遮蔽の幾何学的モデル化**: 庇の形状と位置は、
    日射遮蔽効果に直接影響します。
    この関数は、庇の幾何学的パラメータを読み込みます。
  - `snbname`: 庇の名称。
  - `x`, `y`: 庇の基準点（通常は窓の左下隅など）の相対座標。
  - `D`: 庇の奥行き。窓からの突出寸法。
  - `W`: 庇の幅。窓の幅方向の寸法。
  - `WA`: 庇の傾斜角（方位角）。
    これらのパラメータは、太陽位置と組み合わせて、
    窓面への影の形状と面積を計算するために用いられます。
  - **日射熱取得の抑制**: 庇は、特に夏季の太陽高度が高い時間帯に、
    窓からの直達日射を遮蔽することで、
    室内の日射熱取得量を削減し、冷房負荷を軽減します。
    この関数で入力されるデータは、
    この日射遮蔽効果を定量的に評価するための基礎となります。
  - **色彩の考慮**: `rgb`は、庇の表面色をRGB値で指定します。
    表面色は、日射吸収率や反射率に影響を与え、
    庇自体の温度上昇や、周囲への放射熱伝達に影響する可能性があります。

この関数は、建物の日射遮蔽計画をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。

# DTO 層

字句解釈のみを行い、DTO(SunbreakDef)を埋める。色の初期値などの既定値適用は
buildCoordnt の担当(doc/library_api_design.md 判断1)。
*/
func HISASHI(fi *EeTokens, sb *SunbreakDef, ferr msgOut) {
	// 付設障害物名
	sb.Name = fi.GetToken()

	for !fi.IsEnd() {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "-xy":
			sb.Origin = getPoint2D(fi, ferr, "<HISASHI>", "SBLK HISASI "+sb.Name+" -xy")
		case "-DW":
			D := fi.GetFloat(ferr, "<HISASHI>", "SBLK HISASI "+sb.Name+" -DW")
			W := fi.GetFloat(ferr, "<HISASHI>", "SBLK HISASI "+sb.Name+" -DW")
			sb.Size = &SunbreakSize{Depth: D, Width: W}
		case "-a":
			sb.Angle = Float64Ptr(fi.GetFloat(ferr, "<HISASHI>", "SBLK HISASI "+sb.Name+" -a"))
		case "-rgb":
			// 色
			sb.Color = getColorRGB(fi, ferr, "<HISASHI>", "SBLK HISASI "+sb.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----HISASI: %s\n", NAME)

			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}
}

/*--------------------------------------------------------------*/

/*
BARUKO (Balcony Data Input)

この関数は、バルコニーの仕様データを入力ファイルから読み込み、
対応する構造体（`sunblk`）に格納します。
バルコニーは、庇と同様に窓からの日射侵入を抑制し、
冷房負荷を軽減する日射遮蔽部材として機能します。

建築環境工学的な観点:
  - **日射遮蔽の幾何学的モデル化**: バルコニーの形状と位置は、
    日射遮蔽効果に直接影響します。
    この関数は、バルコニーの幾何学的パラメータを読み込みます。
  - `snbname`: バルコニーの名称。
  - `x`, `y`: バルコニーの基準点（通常は窓の左下隅など）の相対座標。
  - `D`: バルコニーの奥行き。窓からの突出寸法。
  - `H`: バルコニーの高さ。手すりなどの高さ。
  - `W`: バルコニーの幅。窓の幅方向の寸法。
  - `h`: バルコニーの床の厚さ。
    これらのパラメータは、太陽位置と組み合わせて、
    窓面への影の形状と面積を計算するために用いられます。
  - **日射熱取得の抑制**: バルコニーは、特に夏季の太陽高度が高い時間帯に、
    窓からの直達日射を遮蔽することで、
    室内の日射熱取得量を削減し、冷房負荷を軽減します。
    この関数で入力されるデータは、
    この日射遮蔽効果を定量的に評価するための基礎となります。
  - **反射率の考慮**: `ref`は、バルコニー表面の反射率を指定します。
    反射率が高いバルコニーは、日射を反射することで、
    窓面への反射日射を増加させ、日射熱取得を促進する可能性があります。
    そのため、反射率の適切な設定は、日射遮蔽効果を正確に評価する上で重要です。
  - **色彩の考慮**: `rgb`は、バルコニーの表面色をRGB値で指定します。
    表面色は、日射吸収率や反射率に影響を与え、
    バルコニー自体の温度上昇や、周囲への放射熱伝達に影響する可能性があります。

この関数は、建物の日射遮蔽計画をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func BARUKO(fi *EeTokens, sb *SunbreakDef, ferr msgOut) {
	// 付設障害物名
	sb.Name = fi.GetToken()

	for fi.IsEnd() == false {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "-xy":
			sb.Origin = getPoint2D(fi, ferr, "<BARUKO>", "SBLK BARUKONI "+sb.Name+" -xy")
		case "-DHWh":
			D := fi.GetFloat(ferr, "<BARUKO>", "SBLK BARUKONI "+sb.Name+" -DHWh")
			H := fi.GetFloat(ferr, "<BARUKO>", "SBLK BARUKONI "+sb.Name+" -DHWh")
			W := fi.GetFloat(ferr, "<BARUKO>", "SBLK BARUKONI "+sb.Name+" -DHWh")
			h := fi.GetFloat(ferr, "<BARUKO>", "SBLK BARUKONI "+sb.Name+" -DHWh")
			sb.Size = &SunbreakSize{Depth: D, Height: H, Width: W, FloorThickness: h}
		case "-ref":
			// 反射率
			sb.Reflectance = Float64Ptr(fi.GetFloat(ferr, "<BARUKO>", "SBLK BARUKONI "+sb.Name+" -ref"))
		case "-rgb":
			// 色
			sb.Color = getColorRGB(fi, ferr, "<BARUKO>", "SBLK BARUKONI "+sb.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----WBARUKONI: %s\n", NAME)

			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}
}

/*------------------------------------------------------------------*/

/*
SODEK (Side Wall Data Input)

この関数は、袖壁（そでかべ）の仕様データを入力ファイルから読み込み、
対応する構造体（`sunblk`）に格納します。
袖壁は、窓からの日射侵入を抑制し、冷房負荷を軽減する日射遮蔽部材として機能します。

建築環境工学的な観点:
  - **日射遮蔽の幾何学的モデル化**: 袖壁の形状と位置は、
    日射遮蔽効果に直接影響します。
    この関数は、袖壁の幾何学的パラメータを読み込みます。
  - `snbname`: 袖壁の名称。
  - `x`, `y`: 袖壁の基準点（通常は窓の左下隅など）の相対座標。
  - `D`: 袖壁の奥行き。窓からの突出寸法。
  - `H`: 袖壁の高さ。窓の高さ方向の寸法。
  - `WA`: 袖壁の傾斜角（方位角）。
    これらのパラメータは、太陽位置と組み合わせて、
    窓面への影の形状と面積を計算するために用いられます。
  - **日射熱取得の抑制**: 袖壁は、特に夏季の太陽高度が低い時間帯（朝夕）に、
    窓からの直達日射を遮蔽することで、
    室内の日射熱取得量を削減し、冷房負荷を軽減します。
    この関数で入力されるデータは、
    この日射遮蔽効果を定量的に評価するための基礎となります。
  - **色彩の考慮**: `rgb`は、袖壁の表面色をRGB値で指定します。
    表面色は、日射吸収率や反射率に影響を与え、
    袖壁自体の温度上昇や、周囲への放射熱伝達に影響する可能性があります。

この関数は、建物の日射遮蔽計画をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func SODEK(fi *EeTokens, sb *SunbreakDef, ferr msgOut) {
	// 付設障害物名
	sb.Name = fi.GetToken()

	for !fi.IsEnd() {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "-xy":
			sb.Origin = getPoint2D(fi, ferr, "<SODEK>", "SBLK SODEKABE "+sb.Name+" -xy")
		case "-DH":
			D := fi.GetFloat(ferr, "<SODEK>", "SBLK SODEKABE "+sb.Name+" -DH")
			H := fi.GetFloat(ferr, "<SODEK>", "SBLK SODEKABE "+sb.Name+" -DH")
			sb.Size = &SunbreakSize{Depth: D, Height: H}
		case "-a":
			sb.Angle = Float64Ptr(fi.GetFloat(ferr, "<SODEK>", "SBLK SODEKABE "+sb.Name+" -a"))
		case "-rgb":
			// 色
			sb.Color = getColorRGB(fi, ferr, "<SODEK>", "SBLK SODEKABE "+sb.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----SODEKABE: %s\n", NAME)

			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}
}

/*-----------------------------------------------------------------------*/

/*
SCREEN (Window Shade Data Input)

この関数は、窓日よけ（ブラインド、ルーバーなど）の仕様データを入力ファイルから読み込み、
対応する構造体（`sunblk`）に格納します。
窓日よけは、窓からの日射侵入を抑制し、冷房負荷を軽減する日射遮蔽部材として機能します。

建築環境工学的な観点:
  - **日射遮蔽の幾何学的モデル化**: 窓日よけの形状と位置は、
    日射遮蔽効果に直接影響します。
    この関数は、窓日よけの幾何学的パラメータを読み込みます。
  - `snbname`: 窓日よけの名称。
  - `x`, `y`: 窓日よけの基準点（通常は窓の左下隅など）の相対座標。
  - `D`: 窓日よけの奥行き。窓からの突出寸法。
  - `H`: 窓日よけの高さ。窓の高さ方向の寸法。
  - `W`: 窓日よけの幅。窓の幅方向の寸法。
    これらのパラメータは、太陽位置と組み合わせて、
    窓面への影の形状と面積を計算するために用いられます。
  - **日射熱取得の抑制**: 窓日よけは、特に夏季の太陽高度が高い時間帯に、
    窓からの直達日射を遮蔽することで、
    室内の日射熱取得量を削減し、冷房負荷を軽減します。
    この関数で入力されるデータは、
    この日射遮蔽効果を定量的に評価するための基礎となります。
  - **色彩の考慮**: `rgb`は、窓日よけの表面色をRGB値で指定します。
    表面色は、日射吸収率や反射率に影響を与え、
    窓日よけ自体の温度上昇や、周囲への放射熱伝達に影響する可能性があります。

この関数は、建物の日射遮蔽計画をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func SCREEN(fi *EeTokens, sb *SunbreakDef, ferr msgOut) {
	sb.Name = fi.GetToken()

	for !fi.IsEnd() {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "-xy":
			sb.Origin = getPoint2D(fi, ferr, "<SCREEN>", "SBLK MADOHIYOKE "+sb.Name+" -xy")
		case "-DHW":
			D := fi.GetFloat(ferr, "<SCREEN>", "SBLK MADOHIYOKE "+sb.Name+" -DHW")
			H := fi.GetFloat(ferr, "<SCREEN>", "SBLK MADOHIYOKE "+sb.Name+" -DHW")
			W := fi.GetFloat(ferr, "<SCREEN>", "SBLK MADOHIYOKE "+sb.Name+" -DHW")
			sb.Size = &SunbreakSize{Depth: D, Height: H, Width: W}
		case "-rgb":
			sb.Color = getColorRGB(fi, ferr, "<SCREEN>", "SBLK MADOHIYOKE "+sb.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR paramater---MADOHIYOKE: %s\n", NAME)

			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}
}

/*----------------------------------------------------------------*/
/*
rmpdata (Room Main Plane Data Input)

この関数は、室の主面（壁、床、天井など）の仕様データを入力ファイルから読み込み、
対応する構造体（`RRMP`）に格納します。
これには、主面の位置、寸法、反射率、および窓に関する情報が含まれます。

建築環境工学的な観点:
- **室の幾何学的モデル化**: 室の熱負荷計算や昼光利用計算では、
  室を構成する各面（壁、床、天井など）の幾何学的情報が不可欠です。
  この関数は、主面の位置（`xb0`, `yb0`）、寸法（`Rw`, `Rh`）、
  そして窓の位置や寸法を読み込み、室の形状を正確にモデル化します。
- **反射率の考慮**: `ref`は、主面の反射率を指定します。
  表面の反射率は、日射熱取得や昼光利用に影響を与えます。
  例えば、反射率の高い壁面は、日射を室内に反射することで、
  日射熱取得を促進したり、昼光利用を向上させたりする可能性があります。
- **窓のモデル化**: `WD`は、主面内に含まれる窓の情報を格納しており、
  窓の名称（`winname`）、相対位置（`xr`, `yr`）、寸法（`Ww`, `Wh`）、
  反射率（`ref`）、色（`rgb`）などを読み込みます。
  これにより、窓からの日射熱取得や昼光利用を詳細にモデル化できます。
- **前面地面の代表点までの距離 (grpx)**:
  `grpx`は、主面から前面地面の代表点までの距離を示します。
  これは、地面からの反射日射や、地盤からの熱伝達を考慮する際に用いられる可能性があります。

この関数は、室の幾何学的モデル化と熱的特性の定義を行い、
熱負荷計算、エネルギー消費量予測、
昼光利用の最適化、および快適性評価を行うための重要なデータ入力機能を提供します。
*/
func rmpdata(fi *EeTokens, ferr msgOut) *RmpDef {
	rp := new(RmpDef)

	// RMP名
	rp.Name = fi.GetToken()

	// 壁名称
	rp.WallName = fi.GetToken()

	for !fi.IsEnd() {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			fi.SkipToEndOfLine()
			break
		}

		switch NAME {
		case "-xyb":
			// 左下頂点座標
			rp.Origin = getPoint2D(fi, ferr, "<rmpdata>", "RMP "+rp.Name+" -xyb")
		case "-WH":
			// 巾、高さ
			rp.Size = getSizeWH(fi, ferr, "<rmpdata>", "RMP "+rp.Name+" -WH")
		case "-ref":
			// 反射率
			rp.Reflectance = Float64Ptr(fi.GetFloat(ferr, "<rmpdata>", "RMP "+rp.Name+" -ref"))
		case "-grpx":
			// 前面地面の代表点までの距離
			rp.GroundDistance = Float64Ptr(fi.GetFloat(ferr, "<rmpdata>", "RMP "+rp.Name+" -grpx"))
		case "-rgb":
			// 色
			rp.Color = getColorRGB(fi, ferr, "<rmpdata>", "RMP "+rp.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----RMP: %s\n", NAME)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}

	// ex: `WD  window  -xyr 1.325 1.05 -WH 3.3 1.05`
	//
	// WD セクションは RMP の終端 `;`(単独行)で閉じる。それ以外のトークン
	// (次の RMP / SBLK / BDP 終端 `*`)が現れたら、読み取り位置を行頭に
	// 戻して呼び出し元 bdpdata に処理を委ねる。
	//
	// C 版(tests/comparison/c_version_crash_fixes.patch で修正済み)も
	// WD セクションのトークンを読む直前に毎回 `ftell` し、WD 以外なら
	// `fseek` で戻して呼び出し元へ返す。位置の記録はループの**内側**で
	// 行う必要がある(外側で1回だけ取ると、WD 行を読んだ後に巻き戻した
	// ときに最初の WD 行まで戻ってしまう)。
	var wdLines []int // WD の行(Building の Pos 用。&rp.Windows[i] は呼び出し側が *rp を写しても同じ)
	for !fi.IsEnd() {
		pos := fi.GetPos()

		line := new(EeTokens)
		line.tokens = fi.GetLogicalLine()
		line.pos = 0

		if len(line.tokens) == 0 {
			break
		}

		// RMP の終端 `;`(単独行)で終了
		if len(line.tokens) == 1 && line.tokens[0] == ";" {
			break
		}

		NAME := line.GetToken()

		if NAME != "WD" {
			// WD 以外(次の RMP / SBLK / BDP 終端 `*`)は呼び出し元の担当。
			// 位置を戻さずに break すると行頭トークンを食ってしまい、
			// 1つの BDP に複数の RMP を書いた入力や、RMP の後ろに SBLK を
			// 書いた入力が壊れる(SBLK 行が黙って捨てられる)。
			fi.RestorePos(pos)
			break
		}

		{
			wp := new(RmpWindowDef)
			wdLines = append(wdLines, fi.lastLine())

			wp.Name = line.GetToken()

			for !line.IsEnd() {
				NAME := line.GetToken()
				if NAME[0] == ';' {
					break
				}

				switch NAME {
				case "-xyr":
					// 左下頂点座標
					wp.Origin = getPoint2D(line, ferr, "<rmpdata>", "RMP WD "+wp.Name+" -xyr")
				case "-WH":
					// 巾、高さ
					wp.Size = getSizeWH(line, ferr, "<rmpdata>", "RMP WD "+wp.Name+" -WH")
				case "-ref":
					// 反射率
					wp.Reflectance = Float64Ptr(line.GetFloat(ferr, "<rmpdata>", "RMP WD "+wp.Name+" -ref"))
				case "-grpx":
					// 前面地面の代表点までの距離
					wp.GroundDistance = Float64Ptr(line.GetFloat(ferr, "<rmpdata>", "RMP WD "+wp.Name+" -grpx"))
				case "-rgb":
					// 色
					wp.Color = getColorRGB(line, ferr, "<rmpdata>", "RMP WD "+wp.Name+" -rgb")
				default:
					fmt.Fprintf(ferr.stdout(), "ERROR parameter----WD: %s\n", NAME)
					Preexit(ferr.stdout())
					eeslismExit(1)
				}
			}

			rp.Windows = append(rp.Windows, *wp)
		}
	}
	markLines(fi, rp.Windows, wdLines)
	return rp
}

/*
MADOInit (Window Initialization)

この関数は、新しい窓のデータ構造を初期化します。

建築環境工学的な観点:
  - **窓の初期化**: 窓のシミュレーションを行う前に、
    その幾何学的パラメータ（幅`Ww`、高さ`Wh`、相対位置`xr`, `yr`など）や、
    熱的・光学的特性（反射率`ref`、色`rgb`など）をデフォルト値で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **日射熱取得と昼光利用の基礎**: これらのパラメータは、
    窓からの日射熱取得量や昼光の取り込み量を計算するための基礎となります。
    正確な初期化は、窓の設計が建物のエネルギー消費量や室内快適性に与える影響を
    シミュレーションする上で重要です。

この関数は、建物の窓の熱的・光学的挙動をモデル化し、
熱負荷計算、エネルギー消費量予測、
昼光利用の最適化、および快適性評価を行うための重要な役割を果たします。
*/
func MADOInit() *MADO {
	wp := new(MADO)
	wp.winname = ""
	matinit(wp.rgb[:], 3)
	wp.grpx = 1.0 // 前面地面の代表点までの距離 = 1
	wp.ref = 0.0
	wp.Wh = 0.0
	wp.xr = 0.0
	wp.yr = 0.0

	wp.ref = 0.0 // 反射率 = 0

	wp.rgb[0] = 0.0
	wp.rgb[1] = 0.3
	wp.rgb[2] = 0.8

	return wp
}

/*------------------------------------------------------------------*/

/*
rectdata (Rectangular Obstacle Data Input)

この関数は、長方形（平面）の外部障害物の仕様データを入力ファイルから読み込み、
対応する構造体（`OBS`）に格納します。
これらのデータは、日影計算や日射量計算において、
周囲の建物や地形による日影の影響を評価するために不可欠です。

建築環境工学的な観点:
  - **外部障害物のモデル化**: 建物の周囲に存在する他の建物や構造物、
    あるいは地形などは、日影を形成し、
    対象建物への日射入射量に影響を与えます。
    この関数は、長方形の障害物の幾何学的パラメータを読み込みます。
  - `obsname`: 障害物の名称。
  - `x`, `y`, `z`: 障害物の基準点（通常は左下隅）の座標。
  - `W`, `H`: 障害物の幅と高さ。
  - `Wa`, `Wb`: 障害物の方位角と傾斜角。
    これらのパラメータは、太陽位置と組み合わせて、
    対象建物への影の形状と面積を計算するために用いられます。
  - **日影計算の基礎**: この関数で入力されるデータは、
    対象建物への日影の影響を定量的に評価するための基礎となります。
    これにより、日射熱取得の予測精度を向上させ、
    冷房負荷を正確に評価できます。
  - **反射率と色彩の考慮**: `ref`は、障害物表面の反射率を指定します。
    反射率の高い障害物は、日射を反射することで、
    対象建物への反射日射を増加させる可能性があります。
    `rgb`は、障害物の表面色をRGB値で指定します。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func rectdata(fi *EeTokens, obs *ObsDef, ferr msgOut) {
	// 名前
	obs.Name = fi.GetToken()

	for !fi.IsEnd() {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "-xyz":
			// 左下頂点座標
			obs.Origin = getPoint3D(fi, ferr, "<rectdata>", "OBS "+obs.Shape+" "+obs.Name+" -xyz")
		case "-WH":
			// 巾、高さ
			W := fi.GetFloat(ferr, "<rectdata>", "OBS "+obs.Shape+" "+obs.Name+" -WH")
			H := fi.GetFloat(ferr, "<rectdata>", "OBS "+obs.Shape+" "+obs.Name+" -WH")
			obs.Size = &ObsSize{Width: W, Height: H}
		case "-WaWb":
			// 方位角、傾斜角
			Wa := fi.GetFloat(ferr, "<rectdata>", "OBS "+obs.Shape+" "+obs.Name+" -WaWb")
			Wb := fi.GetFloat(ferr, "<rectdata>", "OBS "+obs.Shape+" "+obs.Name+" -WaWb")
			obs.Orientation = &ObsOrientation{Azimuth: Wa, Tilt: Wb}
		case "-ref":
			// 反射率
			obs.Reflectance = Float64Ptr(fi.GetFloat(ferr, "<rectdata>", "OBS "+obs.Shape+" "+obs.Name+" -ref"))
		case "-rgb":
			// 色
			obs.Color = getColorRGB(fi, ferr, "<rectdata>", "OBS "+obs.Shape+" "+obs.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----OBS->rect: %s\n", NAME)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}
}

/*------------------------------------------------------------------*/

/*
cubdata (Cubic Obstacle Data Input)

この関数は、直方体（立方体）の外部障害物の仕様データを入力ファイルから読み込み、
対応する構造体（`OBS`）に格納します。
これらのデータは、日影計算や日射量計算において、
周囲の建物や地形による日影の影響を評価するために不可欠です。

建築環境工学的な観点:
  - **外部障害物のモデル化**: 建物の周囲に存在する他の建物や構造物、
    あるいは地形などは、日影を形成し、
    対象建物への日射入射量に影響を与えます。
    この関数は、直方体の障害物の幾何学的パラメータを読み込みます。
  - `obsname`: 障害物の名称。
  - `x`, `y`, `z`: 障害物の基準点（通常は左下隅）の座標。
  - `W`, `D`, `H`: 障害物の幅、奥行き、高さ。
  - `Wa`: 障害物の方位角。
    これらのパラメータは、太陽位置と組み合わせて、
    対象建物への影の形状と面積を計算するために用いられます。
  - **日影計算の基礎**: この関数で入力されるデータは、
    対象建物への日影の影響を定量的に評価するための基礎となります。
    これにより、日射熱取得の予測精度を向上させ、
    冷房負荷を正確に評価できます。
  - **反射率と色彩の考慮**: `ref0`, `ref1`, `ref2`, `ref3`は、
    障害物の各面（通常は東西南北の4面）の反射率を指定します。
    反射率の高い障害物は、日射を反射することで、
    対象建物への反射日射を増加させる可能性があります。
    `rgb`は、障害物の表面色をRGB値で指定します。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func cubdata(fi *EeTokens, obs *ObsDef, ferr msgOut) {
	// 名前
	obs.Name = fi.GetToken()

	for fi.IsEnd() == false {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "-xyz":
			// 左下頂点座標
			obs.Origin = getPoint3D(fi, ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -xyz")
		case "-WDH":
			// 巾、奥行き、高さ
			W := fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -WDH")
			D := fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -WDH")
			H := fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -WDH")
			obs.Size = &ObsSize{Width: W, Depth: D, Height: H}
		case "-Wa":
			// 方位角
			obs.Orientation = &ObsOrientation{Azimuth: fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -Wa")}
		case "-ref0":
			// 反射率
			obs.FaceReflectance0 = Float64Ptr(fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -ref0"))
		case "-ref1":
			// 反射率
			obs.FaceReflectance1 = Float64Ptr(fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -ref1"))
		case "-ref2":
			// 反射率
			obs.FaceReflectance2 = Float64Ptr(fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -ref2"))
		case "-ref3":
			// 反射率
			obs.FaceReflectance3 = Float64Ptr(fi.GetFloat(ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -ref3"))
		case "-rgb":
			// 色
			obs.Color = getColorRGB(fi, ferr, "<cubdata>", "OBS "+obs.Shape+" "+obs.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----OBS->cube: %s\n", NAME)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}
}

/*-------------------------------------------------------------------*/

/*
tridata (Triangular Obstacle Data Input)

この関数は、三角形の外部障害物の仕様データを入力ファイルから読み込み、
対応する構造体（`OBS`）に格納します。
これらのデータは、日影計算や日射量計算において、
周囲の建物や地形による日影の影響を評価するために不可欠です。

建築環境工学的な観点:
  - **外部障害物のモデル化**: 建物の周囲に存在する他の建物や構造物、
    あるいは地形などは、日影を形成し、
    対象建物への日射入射量に影響を与えます。
    この関数は、三角形の障害物の幾何学的パラメータを読み込みます。
  - `obsname`: 障害物の名称。
  - `x`, `y`, `z`: 障害物の基準点（通常は左下隅）の座標。
  - `W`, `H`: 障害物の幅と高さ。
  - `Wa`, `Wb`: 障害物の方位角と傾斜角。
    これらのパラメータは、太陽位置と組み合わせて、
    対象建物への影の形状と面積を計算するために用いられます。
  - **日影計算の基礎**: この関数で入力されるデータは、
    対象建物への日影の影響を定量的に評価するための基礎となります。
    これにより、日射熱取得の予測精度を向上させ、
    冷房負荷を正確に評価できます。
  - **反射率と色彩の考慮**: `ref`は、障害物表面の反射率を指定します。
    反射率の高い障害物は、日射を反射することで、
    対象建物への反射日射を増加させる可能性があります。
    `rgb`は、障害物の表面色をRGB値で指定します。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func tridata(fi *EeTokens, obs *ObsDef, ferr msgOut) {
	// 名前
	obs.Name = fi.GetToken()

	for !fi.IsEnd() {
		NAME := fi.GetToken()
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "-xyz":
			// 左下頂点座標
			obs.Origin = getPoint3D(fi, ferr, "<tridata>", "OBS "+obs.Shape+" "+obs.Name+" -xyz")
		case "-WH":
			// 巾、高さ
			W := fi.GetFloat(ferr, "<tridata>", "OBS "+obs.Shape+" "+obs.Name+" -WH")
			H := fi.GetFloat(ferr, "<tridata>", "OBS "+obs.Shape+" "+obs.Name+" -WH")
			obs.Size = &ObsSize{Width: W, Height: H}
		case "-WaWb":
			// 方位角、傾斜角
			Wa := fi.GetFloat(ferr, "<tridata>", "OBS "+obs.Shape+" "+obs.Name+" -WaWb")
			Wb := fi.GetFloat(ferr, "<tridata>", "OBS "+obs.Shape+" "+obs.Name+" -WaWb")
			obs.Orientation = &ObsOrientation{Azimuth: Wa, Tilt: Wb}
		case "-ref":
			// 反射率
			obs.Reflectance = Float64Ptr(fi.GetFloat(ferr, "<tridata>", "OBS "+obs.Shape+" "+obs.Name+" -ref"))
		case "-rgb":
			// 色
			obs.Color = getColorRGB(fi, ferr, "<tridata>", "OBS "+obs.Shape+" "+obs.Name+" -rgb")
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----OBS->triangle: %s\n", NAME)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}
}

/*-------------------------------------------------------------------*/
/*
dividdata (Division Data Input)

この関数は、壁の分割数やモンテカルロ法の計算回数など、
シミュレーションの精度や計算方法に関するデータを入力ファイルから読み込みます。

建築環境工学的な観点:
- **壁の分割数 (DE)**:
  壁体内部の熱伝導計算において、壁を仮想的に分割する細かさを示します。
  分割数を増やすことで、壁体内部の温度分布や熱流をより正確にモデル化できますが、
  計算時間も増加します。
  適切な分割数の設定は、シミュレーションの精度と計算効率のバランスを考慮する必要があります。
- **モンテカルロ法の計算回数 (monten)**:
  モンテカルロ法は、乱数を用いてシミュレーションを行う手法であり、
  特に複雑な日影計算や放射熱伝達計算に用いられます。
  計算回数を増やすことで、計算結果の精度が向上しますが、
  計算時間も増加します。
  適切な計算回数の設定は、シミュレーションの精度と計算効率のバランスを考慮する必要があります。
- **シミュレーションの精度と計算効率**: この関数で入力されるデータは、
  シミュレーションの精度と計算効率に直接影響します。
  適切な設定を行うことで、
  限られた計算資源の中で、より信頼性の高いシミュレーション結果を得ることができます。

この関数は、建物のエネルギーシミュレーションの精度と計算効率を制御し、
より信頼性の高いシミュレーション結果を得るための重要なデータ入力機能を提供します。

# DTO 層

	parseDivid : DIVID セクションのトークン列 → DividInput
	buildDivid : Building(ShadowOptions)→ e79.go の DE / monten
*/
func dividdata(fi *EeTokens, monten *int, DE *float64, ferr msgOut) {
	buildDivid(liftedDivid(parseDivid(fi, ferr)), monten, DE)
}

// parseDivid は DIVID セクションのトークン列を解釈して DTO を返す。
//
// 値が数値でない・DE が正の有限値でない場合は入力エラーで止める(Go 独自)。
// C 版は数値でない値を次のキーワードとして読み直して "ERROR parameter----DIVID" で
// 終了し、DE 0 では日影計算の分割数が無限大になって計算が終わらず、DE が負では
// 分割が 0 個になって日影を計算しないまま続ける。MONT は 0 以下が「形態係数を
// 計算しない」の指定なので範囲は検査しない。
func parseDivid(section *EeTokens, ferr msgOut) *DividInput {
	in := new(DividInput)

	var NAME string

	for first := true; !section.IsEnd(); first = false {
		NAME = section.GetToken()
		if first {
			section.markLine(in, section.prevLine()) // DIVID の行(Building の Pos 用。最初の語の行)
		}
		if NAME[0] == ';' {
			break
		}

		switch NAME {
		case "DE":
			// DE: 壁の分割[mm]
			s := section.GetToken()
			de, err := strconv.ParseFloat(s, 64)
			if err != nil {
				dividInputError(ferr, fmt.Sprintf("DE(壁面の分割幅 [mm])の値 %q が数値ではありません", s))
			}
			if !(de > 0) || math.IsInf(de, 0) {
				dividInputError(ferr, fmt.Sprintf("DE(壁面の分割幅 [mm])の値 %s は正の有限値にしてください", s))
			}
			in.WallDivision = &de
		case "MONT":
			// monte: モンテカルロ法の計算回数
			s := section.GetToken()
			mont, err := strconv.Atoi(s)
			if err != nil {
				dividInputError(ferr, fmt.Sprintf("MONT(モンテカルロ法の射出数)の値 %q が整数ではありません", s))
			}
			in.MonteCarloRays = &mont
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----DIVID: %s\n", NAME)

			Preexit(ferr.stdout())
			eeslismExit(1)
		}
	}

	return in
}

// dividInputError は DIVID の不正な値による入力エラー(Go 独自の補助関数)。
func dividInputError(ferr msgOut, msg string) {
	inputErrorExit(ferr, "<dividdata>", "DIVID: "+msg, 1)
}

// buildDivid は Building の日影計算の設定(ShadowOptions)を Entry() のローカル変数へ反映する。
// DE は mm(Layer の厚さと同じく、lift が読んだテキストの値から変わっていなければその値。cellSizeMM)。
//
// 書かれていない項目には触らない(Entry() 側の初期値 DE=100.0 / monten=1000 が
// そのまま残る)。
func buildDivid(b *Building, monten *int, DE *float64) {
	o := b.ShadowOptions
	if o == nil {
		return
	}
	if o.CellSize != nil {
		*DE = o.cellSizeMM()
	}
	if o.MonteCarloRays != nil {
		*monten = *o.MonteCarloRays
	}
}

/*
treedata (Tree Data Input)

この関数は、樹木の仕様データを入力ファイルから読み込み、
対応する構造体（`TREE`）に格納します。
樹木は、日影を形成し、日射熱取得に影響を与える外部障害物としてモデル化されます。

建築環境工学的な観点:
  - **樹木による日影のモデル化**: 樹木は、その形状や葉の密度によって、
    日影を形成し、対象建物への日射入射量に影響を与えます。
    この関数は、樹木の幾何学的パラメータを読み込みます。
  - `treetype`: 樹木の形状タイプ（例: `treeA`）。
  - `treename`: 樹木の名称。
  - `x`, `y`, `z`: 樹木の基準点（通常は幹の根元）の座標。
  - `W1`, `H1`: 幹の太さと高さ。
  - `W2`, `H2`: 葉部下面の幅と高さ。
  - `W3`, `H3`: 葉部中央の幅と高さ。
  - `W4`: 葉部上面の幅。
    これらのパラメータは、太陽位置と組み合わせて、
    対象建物への影の形状と面積を計算するために用いられます。
  - **日影計算の基礎**: この関数で入力されるデータは、
    対象建物への日影の影響を定量的に評価するための基礎となります。
    これにより、日射熱取得の予測精度を向上させ、
    冷房負荷を正確に評価できます。
  - **色彩の考慮**: `rgb`は、樹木の表面色をRGB値で指定します。
    表面色は、日射吸収率や反射率に影響を与え、
    樹木自体の温度上昇や、周囲への放射熱伝達に影響する可能性があります。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func treedata(fi *EeTokens, tree *[]*TREE, ferr msgOut) {
	buildTree(liftedTree(parseTree(fi, ferr)), tree)
}

// InputCount は C版 DATAIN.c の同名関数に対応し、セクションの先頭から `*` までにある
// 定義の数を数える(各定義の先頭トークンを1と数え、key のトークンまで読み飛ばす)。
// 読み取り位置は変えない。改行トークンは C版の fscanf("%s") に現れないので無視する。
func InputCount(section *EeTokens, key string) int {
	N := 0
	toks := section.tokens
	i := section.pos
	next := func() (string, bool) {
		for i < len(toks) {
			t := toks[i]
			i++
			if t != "\n" {
				return t, true
			}
		}
		return "", false
	}

	for {
		s, ok := next()
		if !ok || s[0] == '*' {
			break
		}
		N++
		for {
			s, ok = next()
			if !ok || s == key {
				break
			}
		}
	}
	return N
}

// parseTree は TREE セクションのトークン列を解釈して DTO を返す。
//
// 樹木の形状タイプ(`treeA`)は「どのキー集合を読むか」を決める字句状態なので、
// 検証は parse の責務(規範「carry-open の第2分類」と同じ理由)。
//
// なお `-WH4` は C 版(`DATAIN.c`)には無く Go 版だけが受け付ける別名。
// 書式仕様も実データも `-W4` しか使っていないが、受理する入力を狭めても
// 得るものが無いため移植時のまま残している。
func parseTree(section *EeTokens, ferr msgOut) *TreeInput {
	in := new(TreeInput)
	var lines []int // 樹木の行(Building の Pos 用)

	for !section.IsEnd() {
		var tred TreeDef

		line := new(EeTokens)
		line.tokens = section.GetLogicalLine()
		line.pos = 0

		var NAME string
		NAME = line.GetToken()
		if NAME == "" {
			// 終端の `*` が無いまま入力が終わった。C版は EOF 後も直前の樹木の
			// パラメータとして読み続け、"ERROR parameter----TREE: <名前> *" で終了する。
			lastName := ""
			if len(in.Trees) > 0 {
				lastName = in.Trees[len(in.Trees)-1].Name
			}
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----TREE: %s %s\n", lastName, "*")
			Preexit(ferr.stdout())
			eeslismExit(1)
		}
		if NAME[0] == '*' {
			break
		}

		// 樹木の形
		tred.Type = NAME
		lines = append(lines, section.lastLine())

		// 名前
		tred.Name = line.GetToken()

		if tred.Type == TreeTypeA {
			for !line.IsEnd() {
				NAME = line.GetToken()
				if NAME[0] == ';' {
					break
				}

				switch NAME {
				case "-xyz":
					// 幹部下面の中心座標
					tred.Origin = getPoint3D(line, ferr, "<treedata>", "TREE "+tred.Name+" -xyz")
				case "-WH1":
					// 幹太さ、幹高さ
					tred.Trunk = getSizeWH(line, ferr, "<treedata>", "TREE "+tred.Name+" -WH1")
				case "-WH2":
					// 葉部下面巾、葉部下側高さ
					tred.CanopyLower = getSizeWH(line, ferr, "<treedata>", "TREE "+tred.Name+" -WH2")
				case "-WH3":
					// 葉部中央巾、葉部上側高さ
					tred.CanopyUpper = getSizeWH(line, ferr, "<treedata>", "TREE "+tred.Name+" -WH3")
				case "-WH4", "-W4":
					// 葉部上面巾
					tred.CanopyTopWidth = Float64Ptr(line.GetFloat(ferr, "<treedata>", "TREE "+tred.Name+" -WH4"))
				default:
					fmt.Fprintf(ferr.stdout(), "ERROR parameter----TREE: %s %s\n", tred.Name, NAME)
					Preexit(ferr.stdout())
					eeslismExit(1)
				}
			}
		} else {
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----TREE: %s\n", tred.Type)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}

		in.Trees = append(in.Trees, tred)
	}
	markLines(section, in.Trees, lines)

	return in
}

// buildTree は Building の樹木(Trees)から内部モデル `[]*TREE` を構築する。
func buildTree(b *Building, tree *[]*TREE) {
	*tree = make([]*TREE, 0)

	for _, t := range b.Trees.items {
		d := &t.TreeDef

		tred := treeinit()
		tred.treetype = treeTypeOf(d.Type)
		tred.treename = d.Name

		if d.Origin != nil {
			tred.x = d.Origin.X
			tred.y = d.Origin.Y
			tred.z = d.Origin.Z
		}
		if d.Trunk != nil {
			tred.W1 = d.Trunk.W
			tred.H1 = d.Trunk.H
		}
		if d.CanopyLower != nil {
			tred.W2 = d.CanopyLower.W
			tred.H2 = d.CanopyLower.H
		}
		if d.CanopyUpper != nil {
			tred.W3 = d.CanopyUpper.W
			tred.H3 = d.CanopyUpper.H
		}
		if d.CanopyTopWidth != nil {
			tred.W4 = *d.CanopyTopWidth
		}

		*tree = append(*tree, tred)
	}
}

/*
treeinit (Tree Initialization)

この関数は、新しい樹木のデータ構造を初期化します。

建築環境工学的な観点:
  - **樹木の初期化**: 樹木のシミュレーションを行う前に、
    その幾何学的パラメータ（幹の太さ`W1`、高さ`H1`、葉部の幅`W2`, `W3`, `W4`、高さ`H2`, `H3`など）を
    デフォルト値（通常はゼロ）で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **日影計算の基礎**: これらのパラメータは、
    樹木によって形成される日影の形状や範囲を計算するための基礎となります。
    正確な初期化は、日射遮蔽効果の評価や、
    日影規制の遵守をシミュレーションする上で重要です。

この関数は、建物の日射環境をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func treeinit() *TREE {
	tred := new(TREE)

	tred.treename = ""
	tred.treetype = treeType_NONE
	tred.x = 0.0
	tred.y = 0.0
	tred.z = 0.0
	tred.W1 = 0.0
	tred.W2 = 0.0
	tred.W3 = 0.0
	tred.W4 = 0.0
	tred.H1 = 0.0
	tred.H2 = 0.0
	tred.H3 = 0.0

	return tred
}

/*-------------------------*/

// `POLYGON
//   <polyknd> <polyd> <polyname> <wallname> -xyz [<x> <y> <z>]+ -rgb <r> <g> <b> -ref <ref> -refg <refg> -grpx <grpx> ;`
//   <polyknd> <polyd> <polyname> <wallname> -xyz [<x> <y> <z>]+ -rgb <r> <g> <b> -ref <ref> -refg <refg> -grpx <grpx> ;`
//  *`
/*
polydata (Polygon Data Input)

この関数は、多角形データで定義された障害物や受光面の仕様を入力ファイルから読み込み、
対応する構造体（`POLYGN`）に格納します。
これにより、複雑な形状の建物や周囲の環境を柔軟にモデル化できます。

建築環境工学的な観点:
- **複雑な形状のモデル化**: 建物や周囲の環境は、
  単純な直方体や長方形では表現できない複雑な形状を持つことがあります。
  この関数は、多角形の頂点座標（`P`）を読み込むことで、
  これらの複雑な形状を正確にモデル化し、
  日影計算や日射量計算の精度を向上させます。
- **障害物と受光面の区別**: `polyknd`によって、
  多角形が障害物（`OBS`）として機能するか、
  受光面（`RMP`）として機能するかを区別します。
  これにより、それぞれの役割に応じた計算ロジックが適用されます。
- **反射率と色彩の考慮**: `ref`は、多角形表面の反射率を指定します。
  `refg`は、前面地面の反射率を指定します。
  反射率の高い表面は、日射を反射することで、
  周囲の環境や対象建物への日射熱取得に影響を与えます。
  `rgb`は、多角形の表面色をRGB値で指定します。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func polydata(fi *EeTokens, poly *[]*POLYGN, ferr msgOut) {
	buildPolygon(liftedPolygon(parsePolygon(fi, ferr)), poly)
}

// parsePolygon は POLYGON セクションのトークン列を解釈して DTO を返す。
//
// 頂点数 `<polyd>` は「`-xyz` で座標を何組読むか」を決める字句状態なので
// parse が消費する。DTO 側では頂点数を別フィールドに持たず
// `PolygonDef.Vertices` の長さで表すため、`-xyz` が書かれていない場合でも
// 宣言された数だけゼロ座標を並べておく(C 版が polyd 個の領域を確保し
// 未初期化のまま使うのと、Go 版が `make([]XYZ, polyd)` するのに対応)。
// maxPolygonVertices は POLYGON の頂点数の上限(Go 独自)。C版に上限は無いが、
// 壊れた入力(巨大値)で巨大な配列を確保しないための歯止め。
const maxPolygonVertices = 10000

func parsePolygon(section *EeTokens, ferr msgOut) *PolygonInput {
	in := new(PolygonInput)
	var lines []int // 多角形の行(Building の Pos 用)

	var i int

	for !section.IsEnd() {
		var polyp PolygonDef

		line := new(EeTokens)
		line.tokens = section.GetLogicalLine()
		line.pos = 0

		var NAME string
		NAME = line.GetToken()
		if NAME == "" {
			// 終端の `*` が無いまま入力が終わった(C版は次のセクションの `*` を
			// パラメータとして読み "ERROR parameter----POLYGON: *" で終了する)
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----POLYGON: %s\n", "*")
			Preexit(ferr.stdout())
			eeslismExit(1)
		}
		if NAME[0] == '*' {
			break
		}

		// ポリゴン種類
		polyp.Kind = NAME
		lines = append(lines, section.lastLine())

		if polyp.Kind != PolygonKindRmp && polyp.Kind != PolygonKindObs {
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----POLYGON: %s  <RMP> or <OBS> \n", polyp.Kind)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}

		// 頂点数
		polyd := line.GetInt(ferr, "<polydata>", "POLYGON "+polyp.Kind+" の頂点数")

		// 名前
		polyp.Name = line.GetToken()

		// 壁名
		polyp.WallName = line.GetToken()

		if polyd > maxPolygonVertices {
			// 頂点数が巨大(Go 独自の歯止め maxPolygonVertices。C版は巨大な malloc をする)
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----POLYGON: %s\n", polyp.WallName)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}
		// 頂点数が負なら C版は -xyz で座標を1つも読まず、最初の座標値を不正なパラメータとして
		// "ERROR parameter----POLYGON: <座標値>" で終了する。同じ経路になるよう0個として読み進める。
		polyp.Vertices = make([]Point3D, max(polyd, 0))

		for !line.IsEnd() {
			NAME = line.GetToken()
			if NAME[0] == ';' {
				break
			}

			switch NAME {
			case "-xyz":
				// 頂点座標
				for i = 0; i < polyd; i++ {
					polyp.Vertices[i] = *getPoint3D(line, ferr, "<polydata>", "POLYGON "+polyp.Name+" -xyz")
				}

			case "-rgb":
				// 色
				polyp.Color = getColorRGB(line, ferr, "<polydata>", "POLYGON "+polyp.Name+" -rgb")
			case "-ref":
				// 反射率
				polyp.Reflectance = Float64Ptr(line.GetFloat(ferr, "<polydata>", "POLYGON "+polyp.Name+" -ref"))
			case "-refg":
				// 前面地面の反射率
				polyp.GroundReflectance = Float64Ptr(line.GetFloat(ferr, "<polydata>", "POLYGON "+polyp.Name+" -refg"))
			case "-grpx":
				// 前面地面の代表点までの距離
				polyp.GroundDistance = Float64Ptr(line.GetFloat(ferr, "<polydata>", "POLYGON "+polyp.Name+" -grpx"))
			default:
				fmt.Fprintf(ferr.stdout(), "ERROR parameter----POLYGON: %s\n", NAME)
				Preexit(ferr.stdout())
				eeslismExit(1)
			}
		}

		if polyd < 0 {
			// -xyz が無く頂点数が負のまま読み終えた(C版は負の個数の malloc のまま続行して落ちる)。
			// Go 版は入力エラー(終了コード 1)。
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----POLYGON: %s\n", polyp.WallName)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}

		in.Polygons = append(in.Polygons, polyp)
	}
	markLines(section, in.Polygons, lines)

	return in
}

// buildPolygon は Building の多角形(Polygons)から内部モデル `[]*POLYGN` を構築する。
func buildPolygon(b *Building, poly *[]*POLYGN) {
	*poly = make([]*POLYGN, 0)

	for _, p := range b.Polygons.items {
		d := &p.PolygonDef

		polyp := polyinit()

		// ポリゴン種類・名前(壁名 d.WallName は C版でも使われない)
		polyp.polyknd = polyKindOf(d.Kind)
		polyp.polyname = d.Name

		// 頂点
		polyp.P = make([]XYZ, len(d.Vertices))
		for j, p := range d.Vertices {
			polyp.P[j] = XYZ{X: p.X, Y: p.Y, Z: p.Z}
		}

		// 反射率(既定値 0.0 は polyinit が入れている)。
		// 前面地面の反射率 d.GroundReflectance は C版でも使われない。
		if d.Reflectance != nil {
			polyp.ref = *d.Reflectance
		}

		// 前面地面の代表点までの距離の初期値
		polyp.grpx = 1.0
		if d.GroundDistance != nil {
			polyp.grpx = *d.GroundDistance
		}

		// 色の初期値
		applyColorRGB(polyp.rgb[:], d.Color, 0.9, 0.9, 0.9)

		*poly = append(*poly, polyp)
	}
}

/*
polyinit (Polygon Initialization)

この関数は、新しい多角形データ構造を初期化します。

建築環境工学的な観点:
  - **多角形の初期化**: 多角形のシミュレーションを行う前に、
    その幾何学的パラメータ（頂点座標`P`など）や、
    熱的・光学的特性（反射率`ref`、色`rgb`など）をデフォルト値で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **日影計算と日射量計算の基礎**: これらのパラメータは、
    多角形によって形成される日影の形状や範囲、
    および多角形表面への日射入射量を計算するための基礎となります。
    正確な初期化は、建物のエネルギー消費量や室内快適性に与える影響を
    シミュレーションする上で重要です。

この関数は、建物の日射環境をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func polyinit() *POLYGN {
	polyp := new(POLYGN)

	// ポリゴン種類
	polyp.polyknd = polyKind_NONE

	// 名前
	polyp.polyname = ""

	// 反射率
	polyp.ref = 0.0

	// 前面地面の代表点までの距離 = 1
	polyp.grpx = 1.0

	// 頂点
	polyp.P = nil

	// 色
	matinit(polyp.rgb[:], 3)

	return polyp
}

/*---------------------------------------------------------------------------*/
/*
bdpdata (Building Data Point Data Input)

この関数は、建物の基準点（Building Data Point, BDP）のデータと、
それに付随する日よけ（SBLK）や室の主面（RMP）のデータを入力ファイルから読み込み、
対応する構造体に格納します。
これは、建物全体の幾何学的モデルを構築し、
日影計算や日射量計算を行うための基礎となります。

建築環境工学的な観点:
- **建物全体の幾何学的モデル化**: BDPは、
  建物の基準となる位置（`x0`, `y0`, `z0`）と、
  建物の向き（方位角`Wa`、傾斜角`Wb`）を定義します。
  これにより、建物全体を3次元空間に配置し、
  太陽位置との相対関係を正確にモデル化できます。
- **日よけと室の主面の関連付け**: BDPに付随するSBLK（日よけ）やRMP（室の主面）は、
  そのBDPの座標系に基づいて定義されます。
  これにより、建物全体の日射遮蔽や日射熱取得を統合的に評価できます。
- **外部日射面との連携**: `exsfname`は、
  外部日射面（`EXSF`）の名称を指定し、
  その方位角と傾斜角をBDPに設定します。
  これにより、建物が受ける外部日射の影響を正確にモデル化できます。
- **データ入力の階層構造**: この関数は、
  BDP、SBLK、RMPという階層的なデータ構造を読み込みます。
  これにより、建物の複雑な幾何学的情報を効率的に管理し、
  シミュレーションモデルに組み込むことができます。

この関数は、建物の幾何学的モデルを構築し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func bdpdata(fi *EeTokens, bp *[]*BBDP, Exsf *EXSFS, ferr msgOut) {
	buildCoordnt(liftedCoordnt(parseCoordnt(fi, ferr)), bp, Exsf, ferr)
}

// bdpFloat は C版の fscanf(fi, "%lf", ...) 相当。次のトークンが数値なら読み進めて
// その値を返し、数値でなければ読み進めずに false を返す。
func bdpFloat(section *EeTokens) (float64, bool) {
	var f float64
	if n, _ := fmt.Sscanf(section.PeekToken(), "%f", &f); n != 1 {
		return 0, false
	}
	section.GetToken()
	return f, true
}

// bdpValueError は BDP の `-xyz` / `-WH` の値が足りない・数値でないときに入力エラーで止める
// (Go 独自の補助関数)。
func bdpValueError(section *EeTokens, bdpName, key string, ferr msgOut) {
	inputErrorExit(ferr, "<bdpdata>", numberTokenError("BDP "+bdpName+" "+key, section.PeekToken()), 1)
}

// parseCoordnt は COORDNT セクション(の BDP ブロック)のトークン列を解釈して
// DTO を返す。
//
// テキスト経路では BDP ブロックが行頭 `*` で閉じる2階層構造のため、
// `Eeinput` が BDP ブロック単位で `GetSection()` してこの関数を呼ぶ。
// したがって戻り値の `Bdps` は通常1件だが、DTO の形としては
// COORDNT セクション全体(複数 BDP)を表せるようにしてある。
func parseCoordnt(section *EeTokens, ferr msgOut) *CoordntInput {
	in := new(CoordntInput)
	var bdpLines []int // BDP・SBLK・RMP の行(Building の Pos 用)

	// BDPデータの読み込み
	for !section.IsEnd() {
		var bbdp BdpDef
		var sbLines, rmpLines []int

		var NAME string
		NAME = section.GetToken()
		if NAME[0] == '*' {
			break
		}
		bdpLines = append(bdpLines, section.prevLine())

		if NAME != "BDP" {
			fmt.Fprintf(ferr.stdout(), "error BDP\n")
			eeslismExit(1)
		}

		bbdp.Name = section.GetToken()

		for !section.IsEnd() {
			NAME = section.GetToken()
			if NAME[0] == ';' {
				section.SkipToEndOfLine()
				break
			}

			switch NAME {
			// C版の fscanf("%lf") は数値でないトークンを読まずに残し、次の周回で
			// それを NAME として読んで "ERROR parameter----BDP <トークン>" で終了する
			// (`;` なら BDP の終わりになる)。bdpFloat で同じ読み方をする。
			case "-xyz":
				var p Point3D
				for _, v := range []*float64{&p.X, &p.Y, &p.Z} {
					var ok bool
					if *v, ok = bdpFloat(section); !ok {
						// 値が3つ揃っていない(C版は読めなかった値を 0 のまま続行する)
						bdpValueError(section, bbdp.Name, NAME, ferr)
					}
				}
				bbdp.Origin = &p
			case "-WA":
				if v, ok := bdpFloat(section); ok {
					bbdp.Azimuth = Float64Ptr(v)
				}
			case "-WB":
				if v, ok := bdpFloat(section); ok {
					bbdp.Tilt = Float64Ptr(v)
				}
			case "-WH":
				var sz SizeWH
				for _, v := range []*float64{&sz.W, &sz.H} {
					var ok bool
					if *v, ok = bdpFloat(section); !ok {
						// 値が2つ揃っていない(C版は読めなかった値を 0 のまま続行する)
						bdpValueError(section, bbdp.Name, NAME, ferr)
					}
				}
				bbdp.Size = &sz
			case "-exs":
				// Satoh修正（2018/1/23）
				// 外表面の検索(Wa,Wbの設定)は名前解決なので buildCoordnt の担当。
				bbdp.ExsfName = section.GetToken()
			default:
				fmt.Fprintf(ferr.stdout(), "ERROR parameter----BDP %s\n", NAME)
				Preexit(ferr.stdout())
				eeslismExit(1)
			}
		}

		// SBLK, RMPの読み込み
		for !section.IsEnd() {
			NAME = section.GetToken()
			if NAME[0] == '*' {
				break
			}

			switch NAME {
			case "SBLK":
				// 日よけ
				// `SBLK <sbfname> <snbname> -xy <x> <y> -DW <D> <W> -a <WA> -rgb <r> <g> <b> ;`
				var sb SunbreakDef
				sbLines = append(sbLines, section.prevLine())
				sb.Type = section.GetToken()

				// 日よけの種類に応じた読み取り処理
				switch sb.Type {
				case SunbreakHisasi:
					HISASHI(section, &sb, ferr)
				case SunbreakBarukoni:
					BARUKO(section, &sb, ferr)
				case SunbreakSodekabe:
					SODEK(section, &sb, ferr)
				case SunbreakMadohiyoke:
					SCREEN(section, &sb, ferr)
				default:
					fmt.Fprintf(ferr.stdout(), "ERROR----\nhiyoke no syurui <HISASI> or <BARUKONI> or <SODEKABE> or <MADOHIYOKE> : %s \n", sb.Type)
					Preexit(ferr.stdout())
					eeslismExit(1)
				}

				section.SkipToEndOfLine()

				bbdp.Sunbreaks = append(bbdp.Sunbreaks, sb)
			case "RMP":

				// RMP 読み取り処理
				rmpLines = append(rmpLines, section.prevLine())
				rp := rmpdata(section, ferr)

				section.SkipToEndOfLine()

				bbdp.Rmps = append(bbdp.Rmps, *rp)
			default:
				fmt.Fprintf(ferr.stdout(), "ERROR----<SBLK> or <RMP> : %s \n", NAME)
				Preexit(ferr.stdout())
				eeslismExit(1)
			}
		}

		in.Bdps = append(in.Bdps, bbdp)
		// 日よけ・RMP の要素は bbdp と in.Bdps の末尾で同じ(スライスの中身を共有する)
		markLines(section, bbdp.Sunbreaks, sbLines)
		markLines(section, bbdp.Rmps, rmpLines)
	}
	markLines(section, in.Bdps, bdpLines)

	return in
}

// buildCoordnt は COORDNT の DTO から内部モデル `[]*BBDP` を構築し、
// `*bp` へ**追記**する(テキスト経路が BDP ブロック単位で呼ぶため)。
//
// # `-exs` と `-WA` / `-WB` の解決順【要注意】
//
// C 版はトークンを読んだ順に代入するので、`-WA 30 -exs S` と書くと
// `-exs` が後から Wa を上書きし、`-exs S -WA 30` と書くと `-WA` が勝つ。
// DTO は順序を持たないため、buildCoordnt は
//
//	-exs で外表面から Wa/Wb を取る → -WA / -WB があればそれで上書き
//
// という意味的に自然な順序で解決する(GDAT の RepeatDays= と同じ扱い)。
// 実データに `-exs` と `-WA`/`-WB` を併記した BDP は存在しないため、
// この正規化で C 版と結果が変わる入力は現実には無い。
func buildCoordnt(b *Building, bp *[]*BBDP, Exsf *EXSFS, ferr msgOut) {
	refs := b.refs()
	for _, d := range b.Facades.items {

		bbdp := bdpinit()
		bbdp.bdpname = d.Name

		if d.Origin != nil {
			bbdp.x0 = d.Origin.X
			bbdp.y0 = d.Origin.Y
			bbdp.z0 = d.Origin.Z
		}
		// d.Size(-WH 巾・高さ)は C版でも使われないので読み捨てる

		// 外表面を検索して、Wa,Wbを設定
		if d.Exterior != "" {
			bbdp.exsfname = lowerName(refs, &b.ExteriorSurfaces, d.Exterior, "外表面")

			id := false
			for _, Exs := range Exsf.Exs {
				if bbdp.exsfname == Exs.Name {
					bbdp.Wa = Exs.Wa
					bbdp.Wb = Exs.Wb
					id = true
					break
				}
			}
			if id == false {
				// C版はメッセージを出して方位角・傾斜角 0 のまま続行する。Go 版は入力エラーで止める。
				inputErrorExit(ferr, "<bdpdata>", fmt.Sprintf("BDP %s -exs %s: EXSRF にその名前の外表面がありません", bbdp.bdpname, bbdp.exsfname), 1)
			}
		}

		if d.Azimuth != nil {
			bbdp.Wa = *d.Azimuth
		}
		if d.Tilt != nil {
			bbdp.Wb = *d.Tilt
		}

		// SBLKの領域を確保
		bbdp.SBLK = make([]*sunblk, 0)

		// RMPの領域を確保
		bbdp.RMP = make([]*RRMP, 0)

		for _, s := range d.Sunblocks {
			bbdp.SBLK = append(bbdp.SBLK, buildSunbreak(&s.SunbreakDef))
		}
		for _, f := range d.Faces {
			bbdp.RMP = append(bbdp.RMP, buildRmp(f))
		}

		(*bp) = append(*bp, bbdp)
	}
}

// buildSunbreak は日よけの DTO から内部モデル sunblk を構築する。
//
// 既定値は C 版で `bdpdata`(ref=0.0)と各読み取り関数(rgb=(0, 0.2, 0))に
// 分かれて書かれているが、4種類すべてで同じなのでここにまとめる。
func buildSunbreak(d *SunbreakDef) *sunblk {
	sb := SBLKInit()

	sb.sbfname = sunbrkTypeOf(d.Type)
	sb.snbname = d.Name

	// 反射率の初期値
	sb.ref = 0.0
	if d.Reflectance != nil {
		sb.ref = *d.Reflectance
	}

	if d.Origin != nil {
		sb.x = d.Origin.X
		sb.y = d.Origin.Y
	}
	if d.Size != nil {
		sb.D = d.Size.Depth
		sb.H = d.Size.Height
		sb.W = d.Size.Width
		sb.h = d.Size.FloorThickness
	}
	if d.Angle != nil {
		sb.WA = *d.Angle
	}

	// 色の初期値
	applyColorRGB(sb.rgb[:], d.Color, 0.0, 0.2, 0.0)

	return sb
}

// buildRmp は受照面から内部モデル RRMP を構築する。
func buildRmp(d *ReceivingFace) *RRMP {
	rp := RRMPInit()

	rp.rmpname = d.Name

	if d.Origin != nil {
		rp.xb0 = d.Origin.X
		rp.yb0 = d.Origin.Y
	}
	if d.Size != nil {
		rp.Rw = d.Size.W
		rp.Rh = d.Size.H
	}
	if d.Reflectance != nil {
		rp.ref = *d.Reflectance
	}
	if d.GroundDistance != nil {
		rp.grpx = *d.GroundDistance
	}

	// 色の初期値(RRMPInit が入れているが、DTO 経路でも明示する)
	applyColorRGB(rp.rgb[:], d.Color, 0.9, 0.9, 0.9)

	rp.WD = make([]*MADO, 0)
	for _, w := range d.Windows {
		rp.WD = append(rp.WD, buildRmpWindow(&w.RmpWindowDef))
	}

	return rp
}

// buildRmpWindow は窓の DTO から内部モデル MADO を構築する。
func buildRmpWindow(d *RmpWindowDef) *MADO {
	wp := MADOInit()

	wp.winname = d.Name

	if d.Origin != nil {
		wp.xr = d.Origin.X
		wp.yr = d.Origin.Y
	}
	if d.Size != nil {
		wp.Ww = d.Size.W
		wp.Wh = d.Size.H
	}
	if d.Reflectance != nil {
		wp.ref = *d.Reflectance
	}
	if d.GroundDistance != nil {
		wp.grpx = *d.GroundDistance
	}

	// 色の初期値(MADOInit が入れているが、DTO 経路でも明示する)
	applyColorRGB(wp.rgb[:], d.Color, 0.0, 0.3, 0.8)

	return wp
}

/*
bdpinit (Building Data Point Initialization)

この関数は、新しい建物の基準点（BDP）のデータ構造を初期化します。

建築環境工学的な観点:
  - **BDPの初期化**: 建物のシミュレーションを行う前に、
    その幾何学的パラメータ（基準点座標`x0`, `y0`, `z0`、方位角`Wa`、傾斜角`Wb`など）を
    デフォルト値（通常はゼロ）で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **建物全体の幾何学的モデル化の基礎**: これらのパラメータは、
    建物全体を3次元空間に配置し、
    太陽位置との相対関係を正確にモデル化するための基礎となります。
    正確な初期化は、日射熱取得、日影、昼光利用、
    そして太陽光発電システムの発電量予測をシミュレーションする上で重要です。

この関数は、建物の幾何学的モデルを構築し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func bdpinit() *BBDP {
	bbdp := new(BBDP)
	bbdp.bdpname = ""
	bbdp.x0 = 0
	bbdp.y0 = 0
	bbdp.z0 = 0.
	bbdp.Wa = 0
	bbdp.Wb = 0.
	bbdp.SBLK = nil
	bbdp.RMP = nil
	bbdp.exsfname = ""
	return bbdp
}

/*
RRMPInit (Room Main Plane Initialization)

この関数は、室の主面（壁、床、天井など）の新しいデータ構造を初期化します。

建築環境工学的な観点:
  - **室の幾何学的モデル化の準備**: 室の熱負荷計算や昼光利用計算では、
    室を構成する各面（壁、床、天井など）の幾何学的情報が不可欠です。
    この関数は、主面の位置（`xb0`, `yb0`）、寸法（`Rw`, `Rh`）、
    反射率（`ref`）、色（`rgb`）などをデフォルト値で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **熱的・光学的特性の定義**: これらのパラメータは、
    主面からの熱伝達や、日射の反射、昼光の取り込みなどを計算するための基礎となります。
    正確な初期化は、室の熱的・光学的挙動をシミュレーションする上で重要です。

この関数は、室の幾何学的モデル化と熱的特性の定義を行い、
熱負荷計算、エネルギー消費量予測、
昼光利用の最適化、および快適性評価を行うための重要な役割を果たします。
*/
func RRMPInit() *RRMP {
	rp := new(RRMP)

	// RMP名
	rp.rmpname = ""

	// 反射率
	rp.ref = 0.0

	// 左下頂点座標
	rp.xb0 = 0.0
	rp.yb0 = 0.0

	// 巾、高さ
	rp.Rw = 0.0
	rp.Rh = 0.0

	// 色
	matinit(rp.rgb[:], 3)
	rp.rgb[0] = 0.9
	rp.rgb[1] = 0.9
	rp.rgb[2] = 0.9

	// 窓
	rp.WD = nil

	// 前面地面の代表点までの距離
	rp.grpx = 1.0

	return rp
}

/*
SBLKInit (Sunbreak Initialization)

この関数は、新しい日よけ（庇、バルコニー、袖壁、窓日よけなど）のデータ構造を初期化します。

建築環境工学的な観点:
  - **日よけの初期化**: 日よけのシミュレーションを行う前に、
    その幾何学的パラメータ（奥行き`D`、高さ`H`、幅`W`、窓からの距離`h`など）や、
    熱的・光学的特性（反射率`ref`、色`rgb`など）をデフォルト値で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **日射遮蔽の基礎**: これらのパラメータは、
    日よけによって形成される日影の形状や範囲を計算するための基礎となります。
    正確な初期化は、日射遮蔽効果の評価や、
    日影規制の遵守をシミュレーションする上で重要です。

この関数は、建物の日射遮蔽計画をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func SBLKInit() *sunblk {
	sb := new(sunblk)

	sb.D = 0.0
	sb.H = 0.0
	sb.h = 0.0
	sb.ref = 0.0
	sb.W = 0.0
	sb.WA = 0.0
	sb.x = 0.0
	sb.y = 0.0
	sb.sbfname = sunbrkType_NONE
	sb.snbname = ""
	matinit(sb.rgb[:], 3)

	return sb
}

/*--------------------------------------------------------------------------*/
/*
obsdata (Obstacle Data Input)

この関数は、外部障害物（長方形、直方体、三角形など）の仕様データを入力ファイルから読み込み、
対応する構造体（`OBS`）に格納します。
これらのデータは、日影計算や日射量計算において、
周囲の建物や地形による日影の影響を評価するために不可欠です。

建築環境工学的な観点:
- **外部障害物のモデル化**: 建物の周囲に存在する他の建物や構造物、
  あるいは地形などは、日影を形成し、
  対象建物への日射入射量に影響を与えます。
  この関数は、障害物の種類（`fname`）に応じて、
  それぞれの幾何学的パラメータを読み込みます。
  - `rect`: 長方形（平面）の障害物。
  - `cube`: 直方体の障害物。
  - `r_tri`, `i_tri`: 三角形の障害物。
- **日影計算の基礎**: この関数で入力されるデータは、
  対象建物への日影の影響を定量的に評価するための基礎となります。
  これにより、日射熱取得の予測精度を向上させ、
  冷房負荷を正確に評価できます。
- **反射率と色彩の考慮**: `ref`は、障害物表面の反射率を指定します。
  反射率の高い障害物は、日射を反射することで、
  対象建物への反射日射を増加させる可能性があります。
  `rgb`は、障害物の表面色をRGB値で指定します。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要なデータ入力機能を提供します。
*/
func obsdata(fi *EeTokens, obs *[]*OBS, ferr msgOut) {
	buildObs(liftedObs(parseObs(fi, ferr)), obs)
}

// parseObs は OBS セクションのトークン列を解釈して DTO を返す。
//
// 形状(`rect` / `cube` / `r_tri` / `i_tri`)は「どのキー集合を読むか」を
// 決める字句状態なので、検証は parse の責務。手組みの DTO に未知の形状を
// 入れた場合は build では弾かれず、日影計算側(`LP_COORDNT`)で
// `error--**COORDNT-lp` になる。
func parseObs(section *EeTokens, ferr msgOut) *ObsInput {
	in := new(ObsInput)
	var lines []int // 障害物の行(Building の Pos 用)

	for !section.IsEnd() {
		var obsp ObsDef

		line := new(EeTokens)
		line.tokens = section.GetLogicalLine()
		line.pos = 0

		NAME := line.GetToken()
		if NAME[0] == '*' {
			break
		}
		lines = append(lines, section.lastLine())

		// 外部障害物の種類
		obsp.Shape = NAME

		// 外部障害物の種類に応じた読み取り処理
		switch obsp.Shape {
		case ObsShapeRect:
			// 長方形（平面）
			rectdata(line, &obsp, ferr)
		case ObsShapeCube:
			// 直方体
			cubdata(line, &obsp, ferr)
		case ObsShapeRTri, ObsShapeITri:
			// 三角形
			tridata(line, &obsp, ferr)
		default:
			fmt.Fprintf(ferr.stdout(), "ERROR parameter----OBS : %s\n", obsp.Shape)
			Preexit(ferr.stdout())
			eeslismExit(1)
		}

		in.Obstacles = append(in.Obstacles, obsp)
	}
	markLines(section, in.Obstacles, lines)

	return in
}

// buildObs は OBS の DTO から内部モデル `[]*OBS` を構築する。
//
// C 版は反射率の初期化を `obsdata`(ref[0..3])と各形状の読み取り関数
// (rect/r_tri/i_tri は ref[0]、cube は ref[0..2])で二重に行っているが、
// 結果はいずれも「4面とも 0.0」で同じなのでここにまとめる。
// 色の既定値 (0.7, 0.7, 0.7) も3形状で共通。
func buildObs(b *Building, obs *[]*OBS) {
	*obs = make([]*OBS, 0)

	for _, o := range b.Obstacles.items {
		d := &o.ObsDef

		obsp := obsinit()
		obsp.fname = obsShapeOf(d.Shape)
		obsp.obsname = d.Name

		// 反射率の初期化
		for j := 0; j < 4; j++ {
			obsp.ref[j] = 0.0
		}

		if d.Origin != nil {
			obsp.x = d.Origin.X
			obsp.y = d.Origin.Y
			obsp.z = d.Origin.Z
		}
		if d.Size != nil {
			obsp.W = d.Size.Width
			obsp.D = d.Size.Depth
			obsp.H = d.Size.Height
		}
		if d.Orientation != nil {
			obsp.Wa = d.Orientation.Azimuth
			obsp.Wb = d.Orientation.Tilt
		}

		// 反射率(`-ref` は rect/r_tri/i_tri、`-ref0`〜`-ref3` は cube)
		if d.Reflectance != nil {
			obsp.ref[0] = *d.Reflectance
		}
		if d.FaceReflectance0 != nil {
			obsp.ref[0] = *d.FaceReflectance0
		}
		if d.FaceReflectance1 != nil {
			obsp.ref[1] = *d.FaceReflectance1
		}
		if d.FaceReflectance2 != nil {
			obsp.ref[2] = *d.FaceReflectance2
		}
		if d.FaceReflectance3 != nil {
			obsp.ref[3] = *d.FaceReflectance3
		}

		// 色の初期値
		applyColorRGB(obsp.rgb[:], d.Color, 0.7, 0.7, 0.7)

		*obs = append(*obs, obsp)
	}
}

/*
obsinit (Obstacle Initialization)

この関数は、新しい外部障害物のデータ構造を初期化します。

建築環境工学的な観点:
  - **外部障害物の初期化**: 外部障害物のシミュレーションを行う前に、
    その幾何学的パラメータ（座標`x`, `y`, `z`、幅`W`、奥行き`D`、高さ`H`、
    方位角`Wa`、傾斜角`Wb`など）や、
    熱的・光学的特性（反射率`ref`、色`rgb`など）をデフォルト値で初期化します。
    これにより、後続のデータ入力や計算が正しく行われるための準備が整います。
  - **日影計算の基礎**: これらのパラメータは、
    外部障害物によって形成される日影の形状や範囲を計算するための基礎となります。
    正確な初期化は、日射遮蔽効果の評価や、
    日影規制の遵守をシミュレーションする上で重要です。

この関数は、建物の日射環境をモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func obsinit() *OBS {
	obsp := new(OBS)

	// 外部障害物の種類
	obsp.fname = obsShape_NONE

	// 名前
	obsp.obsname = ""

	// 左下頂点座標
	obsp.x = 0.0
	obsp.y = 0.0
	obsp.z = 0.0

	// 巾、奥行き、高さ
	obsp.H = 0.0
	obsp.D = 0.0
	obsp.W = 0.0

	// 方位角、傾斜角
	obsp.Wa = 0.0
	obsp.Wb = 0.0

	// 反射率
	matinit(obsp.ref[:], 4)

	// 色
	matinit(obsp.rgb[:], 3)

	return obsp
}
