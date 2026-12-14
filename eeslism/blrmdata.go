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

/*  rmdata.c   */
package eeslism

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

/* -------------------------------------------- */

/*  室構成部材の入力  */

// roomNextRoomLabelRe は部位ラベル `(<隣室名>):` の括弧内を取り出す正規表現。
var roomNextRoomLabelRe = regexp.MustCompile(`\(([^)]*)\)`)

/*
Roomdata (Room Data Input)

ROOM セクションのトークン列を読み、室 `Rmvls.Room` と室構成部材 `Rmvls.Sd` を構築する。
処理は次の2段に分割されている(doc/library_api_design.md 判断1)。

	parseRoom : ROOM セクションのトークン列 → RoomInput (DTO)
	liftedRoom: RoomInput (DTO) → Building(ラベルの引き継ぎ・*sfe を部位・室ごとに解く)
	buildRoom : Building → ROOM / RMSRF (内部モデル)

Building から直接モデルを組み立てたい場合は buildRoom を単独で呼べばよい。
テキスト経路も必ずこの2段を通るため、比較テストが DTO→構築 を毎回検証する。

引数 tokens が(他セクションのように1セクション分の *EeTokens ではなく)
トークン列全体なのは C版と同じで、ROOM セクションが「`*` で終わる室定義の並び」
という2階層構造を持つためである。EeTokens.GetSection は行頭の `*` で切るので
1室分しか取り出せず、ROOM セクション全体を1つの *EeTokens にできない。
そこで parseRoom は C版どおり Roomcount で室数を数えてから GetSection を
室数回呼ぶ2パス走査を行う。
*/
func Roomdata(tokens *EeTokens, Exs []*EXSF, dfwl *DFWL, Rmvls *RMVLS, Schdl *SCHDL, Simc *SIMCONTL) {
	buildRoom(liftedRoom(parseRoom(tokens, Simc.Debug, Simc.msg()), Exs), Exs, dfwl, Rmvls, Schdl, Simc)
}

/*
parseRoom は ROOM セクションのトークン列を解釈して DTO を返す。

ここでは字句解釈だけを行い、次のことは一切しない(すべて buildRoom の担当)。

  - 外表面名 / 日よけ名 / 窓名 / 壁体名 / 隣室名 / PCM 名 / スケジュール名の解決
  - 部位ラベル(`<name>:` / `(<name>):`)と `*sfe` の引き継ぎ
  - 既定値の適用(既定壁体 DFWL、隣室温度係数 1.0 など)
  - 派生量の計算(GRM/MRM、形態係数、共用内壁の対応づけ、放射パネルの割り当て)

引数 debug は SIMCONTL.Debug。トークンの読み取り経過を標準出力に出すためだけに
使い、解釈は変えない。

# 1論理行 = 1部位

`;` で区切られた論理行ごとに部位を1つ作る。室への設定(`Vol=` など)は
入力ファイル上で独立した行に書かれていても直後の部位行と同じ論理行になるため、
C版と同じく「その論理行で部位の種類 `-X` を読んだか」(inSurface)で室への設定と
部位への設定を振り分ける(`-X` より前の `key=value` は、部位ラベル `<name>:` の後でも
室への設定)。この振り分けは字句解釈なので parse の担当である。
*/
func parseRoom(tokens *EeTokens, debug bool, ferr msgOut) *RoomInput {
	in := new(RoomInput)
	var roomLines []int // in.Rooms の元の行

	// 部屋数(C版 Roomcount と同じ2パス走査)
	N := Roomcount(tokens)

	for ri := 0; ri < N; ri++ {
		section := tokens.GetSection()

		// 部屋についての一行目の情報を処理
		s := section.GetToken()
		if s == "*" {
			break
		}

		if debug {
			fmt.Fprintf(ferr.stdout(), "%s\n", s)
		}

		rd := RoomDef{Name: s}
		roomLines = append(roomLines, section.prevLine())
		var surfLines []int // rd.Surfaces の元の行

		// 部位の設定を読み取り中かどうかを示すフラグ。
		// 一度 true になるとその室の終わりまで false に戻らない。
		compnameStart := false

		// 室のデータの読み取り
		for section.IsEnd() == false {
			s := section.PeekToken()
			if s == "\n" {
				section.GetToken()
				continue
			}
			if s == "*" {
				break
			}

			line := section.GetLogicalLine()
			lines := section.lastLineTokens() // line の各トークンの元の行
			sdLine := 0                       // この部位の元の行

			var sd RoomSurfaceDef

			// 読み取り中の部位コード。窓名と壁体名の振り分けに使うので、
			// 論理行の中で `-<ble>` を読んだ時点から有効になる
			// (内部モデル側の RMSRF.ble を論理行ごとに作り直すのと同じ)。
			var ble BLEType

			// この論理行で部位の種類 `-X` を読んだか。C版 blrmdata.c は `-X` から `;` までを
			// 部位の記述として読み、それより前の語は(部位ラベル `<name>:` の後でも)室への設定
			// として読む。`Vol=` などの室のキーを部位の行の後や `north: Vol=3 -E ...` のように
			// 書いても室への設定になるのはこのため。
			inSurface := false

			for i := 0; i < len(line)-1; i++ {
				s := line[i]
				if debug {
					fmt.Fprintf(ferr.stdout(), "Roomdata1  s=%s\n", s)
				}
				// 部位の位置: 部位の記述が始まるトークン(部位の種類 `-X`・ラベル `xxx:`、
				// または部位の読み取り中の行頭)の行。室の最初の論理行は室の設定値から始まる。
				if sdLine == 0 && (compnameStart || strings.HasPrefix(s, "-") || strings.HasSuffix(s, ":")) && i < len(lines) {
					sdLine = lines[i]
				}

				var st int
				st = strings.IndexRune(s, '=')
				if st == -1 {
					if debug {
						fmt.Fprintf(ferr.stdout(), "Roomdata2  s=%s\n", s)
					}
					/*******************/

					if s == "*s" {
						// outfile_sf.es への室内表面温度、
						// outfile_sfq.esへの部位別表面熱流、
						// outfile_sfa.esへの部位別表面熱伝達率の出力指定
						rd.PrintSurface = true
					} else if s == "*q" {
						// outfile_rq.es、outfile_dqr.es への日射熱取得、
						// 室内発熱、隙間風熱取得要素の出力指定
						rd.PrintHeatGain = true
					} else if s == "*sfe" {
						// 要素別壁体表面温度出力指定
						if !compnameStart {
							// 部屋の内表面に全体に反映させる
							rd.PrintSurfaceElements = true
						} else {
							// 個別内表面にのみ反映させる
							sd.PrintSurfaceElements = true
						}
					} else if s == "*p" {
						// 壁体内部温度出力指定
						sd.PrintWallTemp = true
					} else if s == "*shd" {
						// 日よけの影面積出力
						sd.PrintShadow = true
					} else if st = strings.Index(s, "*"); st != -1 {
						// 面積の指定 (幅・高さ指定)
						// (C版は sscanf("%lf*%lf") の読み損ねを検査せず、`2*3x` は 6、`*abc` は不定値になる)
						X, errX := readFloat(s[:st])
						Y, errY := readFloat(s[st+1:])
						if errX != nil || errY != nil {
							inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s 面積は <幅>*<高さ> の数値で書いてください(* で始まる出力指定は *s *q *sfe *p *shd のいずれか)", rd.Name, s), 1)
						}
						A := X * Y
						sd.Area = &A
					} else if unicode.IsDigit(rune(s[0])) {
						// 面積の指定 (直接指定)
						// (C版は sscanf("%lf") で数値の後ろを読み捨てる。`6,5` は 6、`6.0.5` は 6)
						A, err := readFloat(s)
						if err != nil {
							inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s 面積が数値ではありません", rd.Name, s), 1)
						}
						sd.Area = &A
					} else if s == "if" {
						// 動的にカーテンを開閉するロジックを追加  2012/2/25 Satoh
						//
						// Read until the end of the if statement
						// ex `if (LD_Tr > 27)`
						// line[i]を読み進めて `)` まで読み進める
						ii := i + 1
						for {
							if ii+1 >= len(line) {
								// `)` で閉じない、または窓名が無いまま論理行が終わった
								// (C版は fscanf で読み続けて落ちる)
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							ss := line[ii]
							//ssが`)`が終わるか
							if ss[len(ss)-1] == ')' {
								break
							}
							ii = ii + 1
						}

						sd.Curtain = &RoomSurfaceCurtain{
							Condition: strings.Trim(strings.Join(line[i+1:ii+1], " "), "()"),
							// Read the True case window (窓の解決は buildRoom)
							WindowName: line[ii+1],
							// Rwall の上書き順の再現用(buildRoom)
							WindowsBefore: len(sd.Windows),
						}

						// 読み進めの記録
						i = ii + 1
					} else if strings.HasSuffix(s, ":") {
						// ex: `west: -E	7.50 ;`
						// ex: `(roomA):	-i	Room	i=roomA ;``
						//
						// ここで読んだ名前は「以降の部位に引き継がれる既定値」で、
						// 引き継ぎの再現は buildRoom が行う。

						ss := strings.Split(s, ":")

						// 部位の種類を判定するために、括弧を確認する
						match := roomNextRoomLabelRe.FindStringSubmatch(ss[0])

						// マッチした内容が存在し、サブマッチ（ここではカッコ内）が存在する場合
						if len(match) > 1 {
							// 内壁の名前
							sd.NextRoomLabel = match[1]
						} else {
							// 外壁の名前
							sd.ExsLabel = ss[0]
						}
						compnameStart = true // 部位の設定を読み取り開始
					} else if s == "Fij" {
						// 形態係数の入力 （予め計算済みの形態係数を使用する場合）
						//
						// 注意: 個数と値は論理行(line)ではなく section から直接読む。
						// GetLogicalLine が最初の `;` までを取り込んでしまっているため、
						// 実際には**次の論理行以降**のトークンを読むことになるが、
						// 分割前と同じ挙動を維持している。
						N2, err := strconv.Atoi(section.GetToken())
						if err != nil {
							// C版は atof/atoi で黙って 0 にする
							inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
						}
						rd.FormFactorN = &N2

						var F []float64
						for {
							ss := section.GetToken()
							if ss == ";" {
								break
							}
							f, err := readFloat(ss)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							F = append(F, f)
						}
						rd.FormFactors = F
					} else if s == "rsrnx" {
						rd.Rsrnx = true
					} else if s[0] == '-' {
						// `-E` の様に記述することで、部位の種類を指定する
						if len(s) < 2 {
							inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
						}
						c := s[1]

						// 不正なBLEの場合はエラーを出力
						// (C版は部位種別を検査せず、不正な種別のまま続行して落ちる・誤った計算になる)
						if c != 'E' && c != 'R' && c != 'F' && c != 'i' && c != 'c' && c != 'f' && c != 'W' {
							inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s ble=%c s=%s", rd.Name, c, s), 1)
						}

						// 部位の種類を設定
						ble = BLEType(c)
						sd.Ble = string(c)
						inSurface = true
					} else if !inSurface {
						// 部位の種類 `-X` より前の、どの書き方にも当たらない語
						// (C版は `=` の無い語を室のキーとして読もうとして落ちる。旧 Go 版は読み捨てていた)
						inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s 不明な語です(壁体名・窓名は部位の種類 -E などの後に書きます)", rd.Name, s), 1)
					} else {
						// 部位の種類 `-X` の後の語は窓名・壁体名
						if debug {
							fmt.Fprintf(ferr.stdout(), "Roomdata3  s=%s  c=%c\n", s, ble)
						}

						// 読み取り中の部位が窓の場合
						if ble == BLE_Window {
							// 窓名(`<mark>:<winname>` の形もある)。実体の解決は buildRoom。
							var w RoomWindowRef
							if sttIndex := strings.IndexByte(s, ':'); sttIndex != -1 {
								w.Mark = string(s[0])
								w.Name = s[sttIndex+1:]
							} else {
								w.Name = s
							}
							sd.Windows = append(sd.Windows, w)
						} else {
							// 読み取り中の部位が窓以外の場合は壁体名(解決は buildRoom)
							sd.WallName = s
						}
					}
				} else {
					key, value := s[:st], s[st+1:]

					if !inSurface {
						// -- 室への設定 --

						switch key {
						case "Vol":
							// 室容積
							VRM, err := readRoomVol(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							rd.Volume = &VRM
						case "flrsr":
							// 床の日射吸収比率
							rd.FloorSolarRatio = value
						case "alc":
							// alc 室内表面熱伝達率[W/m2K]。
							rd.Alc = value
						case "Hcap":
							// 室内空気に付加する熱容量 [J/K]
							Hcap, err := readFloat(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							rd.HeatCapacity = &Hcap
						case "Mxcap":
							// 室内空気に付加する湿気容量 [kg/(kg/Kg)]
							Mxcap, err := readFloat(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							rd.MoistCapacity = &Mxcap
						case "MCAP":
							// 室内に置かれた物体の熱容量 [J/K]
							rd.MCAP = value
						case "CM":
							// 室内に置かれた物体と室内空気との間の熱コンダクタンス [W/K]
							rd.CM = value
						case "fsolm": // 家具への日射吸収割合
							rd.FurnitureSolarRatio = value
						case "PCMFurn":
							// PCM内臓家具の場合　(PCMname,mPCM)
							// s = `PCMFurn=(<pcmname>,<mass>)`
							if len(s) < st+2 {
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							stbuf := s[st+2:] // 先頭の '(' を読み飛ばす

							st1 := strings.IndexRune(stbuf, ')')
							st2 := strings.IndexRune(stbuf, ',')
							if st2 == -1 || st1 < st2 {
								// C版は sscanf で名前と重量を読み損ねたまま続行する
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							mPCM, err := readFloat(stbuf[st2+1 : st1])
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							rd.PCMFurn = &RoomPCMFurn{
								Name: stbuf[:st2],
								Mass: mPCM,
							}
						case "OTc":
							// 作用温度設定時の対流成分重み係数の設定
							rd.OTcWeight = value
						default:
							// C版は警告して読み捨てる
							Err := fmt.Sprintf("Room=%s s=%s 室の不明なキーです(部位のキーは部位の種類 -E などの後に書きます)", rd.Name, s)
							inputErrorExit(ferr, "<Roomdata>", Err, 1)
						}
					} else {
						// -- 部位設定 --

						if strings.HasPrefix(s, "A=") {
							A, err := readFloat(s[2:])
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							sd.Area = &A
						} else if strings.HasPrefix(s, "e=") {
							// 外表面名(解決は buildRoom)
							sd.ExsName = value
						} else if strings.HasPrefix(s, "sb=") {
							// 日よけ名(解決は buildRoom)
							sd.SunbrkName = value
						} else if strings.HasPrefix(s, "r=") {
							// 隣室名
							sd.NextRoomName = value
						} else if strings.HasPrefix(s, "c=") {
							// 隣室温度係数
							c, err := strconv.ParseFloat(value, 64)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							sd.NextRoomCoef = &c
						} else if strings.HasPrefix(s, "sw=") {
							// 窓変更設定名(添字への解決は buildRoom)
							sd.WindowSwitchName = value
						} else if strings.HasPrefix(s, "i=") {
							// 壁体名
							// 放射暖冷房パネル、部位一体型集熱器のときにSYSPTHでの要素名で使用する。
							sd.PanelName = value
						} else if strings.HasPrefix(s, "alc=") {
							sd.Alc = value
						} else if strings.HasPrefix(s, "alr=") {
							sd.Alr = value
						} else if strings.HasPrefix(s, "fsol=") {
							sd.Fsol = value
						} else if strings.HasPrefix(s, "rmp=") {
							// RMP名
							sd.RmpName = s[4:]
						} else if strings.HasPrefix(s, "PVcap=") {
							// 空気式集熱器で太陽電池(PV)付のときのアレイの定格発電量[W]
							PVcap, err := readFloat(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							sd.PVCap = &PVcap
						} else if strings.HasPrefix(s, "Wsu=") {
							// 集熱屋根の通気層上側の幅 [m]
							Wsu, err := readFloat(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							sd.Wsu = &Wsu
						} else if strings.HasPrefix(s, "Wsd=") {
							// 集熱屋根の通気層下側の幅 [m]
							Wsd, err := readFloat(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							sd.Wsd = &Wsd
						} else if strings.HasPrefix(s, "Ndiv=") {
							// 空気式集熱器のときの流れ方向（入口から出口）の分割数
							Ndiv, err := strconv.Atoi(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							sd.Ndiv = &Ndiv
						} else if strings.HasPrefix(s, "tnxt=") {
							// 当該部位への入射日射の隣接空間への日射分配（連続空間の隣室への日射分配）
							// 0〜1 の小数(C版は atoi で読むので小数が 0 になる。C版の修正パッチで atof にしてある)
							tnxt, err := readFloat(value)
							if err != nil {
								// C版は atof/atoi で黙って 0 にする
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s", rd.Name, s), 1)
							}
							if !(tnxt >= 0.0 && tnxt <= 1.0) {
								inputErrorExit(ferr, "<Roomdata>", fmt.Sprintf("Room=%s s=%s 隣接空間への日射の分配率は 0 以上 1 以下にしてください", rd.Name, s), 1)
							}
							sd.Tnxt = &tnxt
						} else {
							err := fmt.Sprintf("Room=%s ble=%c s=%s 部位の不明なキーです", rd.Name, ble, s)
							inputErrorExit(ferr, "<Roomdata>", err, 1)
						}
					}
				}
			}

			if sdLine == 0 && len(lines) > 0 {
				sdLine = lines[0]
			}
			rd.Surfaces = append(rd.Surfaces, sd)
			surfLines = append(surfLines, sdLine)
		}

		markLines(section, rd.Surfaces, surfLines) // in.Rooms[ri].Surfaces と同じ要素
		in.Rooms = append(in.Rooms, rd)
	}

	markLines(tokens, in.Rooms, roomLines)
	return in
}

// roomValPtr は ROOM の設定値(`flrsr=` `alc=` `MCAP=` `CM=` `fsolm=` `OTc=`、
// 部位の `alc=` `alr=` `fsol=`)の名前を値へのポインタに解決する。
//
// 設定値スケジュール名なら `&Schdl.Val[k]`、そうでなければ内部変数名として
// envptr で解決する。DTO が持つのは名前だけなので、アドレス共有はここに閉じる。
func roomValPtr(name string, Schdl *SCHDL, Simc *SIMCONTL) *float64 {
	if p := schdlValPtr(Schdl, name, Simc.msg()); p != nil {
		return p
	}
	p := envptr(name, Simc, nil, nil, nil)
	if p == nil {
		// 設定値スケジュールでも内部変数でもない名前。envptr が C版と同じ
		// "xxxx  <名前>" を出し済み。C版は NULL のまま続行して計算中に落ちる。
		Preexit(Simc.stdout())
		eeslismExit(1)
	}
	return p
}

// roomSurfaceLabel は診断メッセージ用に部位を一言で表す。
//
// 分割前は入力の論理行そのものを表示していたが、DTO には生トークンを持たせない
// 方針なので、部位を特定できる情報で置き換えている。
func roomSurfaceLabel(refs *lowerer, sd *Surface, nr int) string {
	name := lowerName(refs, &refs.b.Walls, sd.Wall, "壁体")
	if name == "" && len(sd.Windows) > 0 {
		name = lowerName(refs, &refs.b.Windows, sd.Windows[0].Window, "窓")
	}
	return fmt.Sprintf("surface[%d] -%s %s", nr, sd.Kind, name)
}

// roomSurfaceExterior は部位の外表面を、テキストの `e=<外表面名>`(exsName)と
// `<外表面名>:` ラベル(exsLabel)のどちらで書いたものとして構築するかを返す(buildRoom が
// C版と同じ順に外表面を探し、同じ入力エラーを出すため)。
//
// 外壁・屋根・外気床・窓はラベル、それ以外の部位は e=(lower の書き方と同じ。テキストで外壁等に
// e= を書いた部位もラベルとして構築する。見つからないときの入力エラーの文言だけが変わる)。
// どちらも書かれていなければ ""。
func roomSurfaceExterior(refs *lowerer, sd *Surface) (exsName, exsLabel string) {
	name := lowerName(refs, &refs.b.ExteriorSurfaces, sd.Exterior, "外表面")
	if !surfaceUsesExsLabel(sd.Kind) {
		return name, ""
	}
	return "", name
}

/*
buildRoom は Building の室(Rooms)から内部モデル(`Rmvls.Room` / `Rmvls.Sd` および
それらを結ぶ TRNX / RPANEL / RDPNL)を構築する。

テキスト経路(Roomdata・buildModel。ROOM の DTO を lift した Building)と Building 経路(Run)が
共有する唯一の構築処理(building_build.go)。参照(外表面・壁体・窓・日除け・隣室・PCM・
スケジュール)は名前に戻して、C版と同じ規則で内部モデルを名前で引く。
ここで行うこと:

  - 名前解決: 外表面名→Exs の添字、日よけ名→Rmvls.Snbk の添字、
    窓名→*WINDOW、壁体名→Rmvls.Wall の添字、隣室名→Rmvls.Room の添字、
    PCM 名→*PCM、スケジュール名→`&Schdl.Val[k]`
  - 引き継ぎ(carry-over)の再現: `*sfe`(部位ラベル `<name>:` / `(<name>):` は lift が解いている)
  - 既定値の適用: 既定壁体(DFWL)、隣室温度係数 1.0、`tnxt` の壁体既定値
  - 派生量の計算: GRM/MRM、形態係数の面積割近似、共用内壁の対応づけ、
    放射パネル(RDPNL)と室間相互放射(TRNX)の割り当て

# 致命的エラー

名前解決に失敗したときや面積が未入力のとき、C版と同じくメッセージを出して
終了コード 1 で計算を打ち切る(C版の exit(1))。Go 版では eeslismExit(1) が
プロセスを終了させずに panic し、Entry が *ExitError として返す(winerror.go)。
*/
func buildRoom(b *Building, Exs []*EXSF, dfwl *DFWL, Rmvls *RMVLS, Schdl *SCHDL, Simc *SIMCONTL) {
	errkey := "Roomdata"
	Er := fmt.Sprintf(ERRFMT, errkey)
	refs := b.refs()

	// 部屋数
	N := b.Rooms.Len()

	if N > 0 {
		Rmvls.Room = make([]*ROOM, N)

		Roominit(Rmvls.Room)
	}

	// 部屋を構成する壁、床、天井等の数。
	// 分割前は Rmsrfcount がトークン列を数えていたが、DTO からは直接分かる。
	// ここで確保した容量を超える append が起きないことが、
	// ROOM.rsrf(Rmvls.Sd の部分スライス)が最終的な配列を指す保証になる。
	Nnxrm := 0
	for _, r := range b.Rooms.items {
		Nnxrm += len(r.Surfaces)
	}
	if Nnxrm > 0 {
		Rmvls.Sd = make([]*RMSRF, 0, Nnxrm)
	}

	// --- エントリをまたぐ変数(carry-over) ---
	//
	// C版 blrmdata.c で室ループの外側に宣言されているローカル変数に対応する。
	// parse は各行を独立に読むので、引き継ぎの再現はここで行う。
	// 部位ラベル `<外表面名>:` `(<隣室名>):` の引き継ぎは lift が部位ごとの Exterior・NextRoom に解いている。
	n := -1  // 全室通しの部位番号
	brs := 0 // 室の先頭部位の通し番号
	// sfemark は室レベルの `*sfe`。C版は室ごとに ' ' へ戻すが、
	// 現行 Go 版は関数スコープのローカル変数で一度立つと戻らない。
	// 挙動を変えないため、ここでも室をまたいで引き継ぐ。
	var sfemark bool

	var i int = -1
	for _, rd := range b.Rooms.items {

		i++
		Rm := Rmvls.Room[i]

		Rm.Name = rd.Name

		// Check duplication of room names
		// (C版は直前の室を見ない `l < i - 1` で、見つけても警告して続ける。
		// 室名で室を引くと先に定義した室が使われるので、Go 版は入力エラーで止める)
		for l := 0; l < i; l++ {
			Rmchk := Rmvls.Room[l]
			if Rm.Name == Rmchk.Name {
				RmnameEr := fmt.Sprintf("Room=%s is already defined name", Rm.Name)
				inputErrorExit(Simc.msg(), "<Roomdata>", RmnameEr, 1)
			}
		}

		// -- 室への設定 --

		if rd.Volume != nil {
			// 室容積
			Rm.VRM = *rd.Volume
		}
		if rd.FloorSolarRatio != nil {
			// 床の日射吸収比率
			Rm.flrsr = roomValPtr(refs.value(*rd.FloorSolarRatio), Schdl, Simc)
		}
		if rd.Alc != nil {
			// alc 室内表面熱伝達率[W/m2K]。
			Rm.alc = roomValPtr(refs.value(*rd.Alc), Schdl, Simc)
		}
		if rd.HeatCapacity != nil {
			// 室内空気に付加する熱容量 [J/K]
			Rm.Hcap = *rd.HeatCapacity
		}
		if rd.MoistCapacity != nil {
			// 室内空気に付加する湿気容量 [kg/(kg/Kg)]
			Rm.Mxcap = *rd.MoistCapacity
		}
		if rd.MCAP != nil {
			// 室内に置かれた物体の熱容量 [J/K]
			Rm.MCAP = roomValPtr(refs.value(*rd.MCAP), Schdl, Simc)
		}
		if rd.CM != nil {
			// 室内に置かれた物体と室内空気との間の熱コンダクタンス [W/K]
			Rm.CM = roomValPtr(refs.value(*rd.CM), Schdl, Simc)
		}
		if rd.FurnitureSolarRatio != nil {
			// 家具への日射吸収割合
			Rm.fsolm = roomValPtr(refs.value(*rd.FurnitureSolarRatio), Schdl, Simc)
		}
		if rd.OTcWeight != nil {
			// 作用温度設定時の対流成分重み係数の設定
			Rm.OTsetCwgt = roomValPtr(refs.value(*rd.OTcWeight), Schdl, Simc)
		}
		if rd.PCMFurniture != nil {
			// PCM内臓家具の場合
			Rm.PCMfurnname = lowerName(refs, &b.PCMs, rd.PCMFurniture.PCM, "PCM")
			Rm.mPCM = rd.PCMFurniture.Volume

			for _, PCM := range Rmvls.PCM {
				if Rm.PCMfurnname == PCM.Name {
					Rm.PCM = PCM
				}
			}
			if Rm.PCM == nil {
				Er = fmt.Sprintf("Roomname=%s %sが見つかりません", Rm.Name, Rm.PCMfurnname)
				Eprint(Simc.msg(), Er, "<Roomdata>")
				Preexit(Simc.stdout())
				eeslismExit(1)
			}
		}
		if rd.FormFactors != nil {
			// 形態係数の入力 （予め計算済みの形態係数を使用する場合）
			Rm.fij = 'F'
			N2 := rd.FormFactors.N
			Rm.F = make([]float64, N2*N2)
			for ij, f := range rd.FormFactors.Values {
				Rm.F[ij] = f
			}
		}
		if rd.Rsrnx {
			Rm.rsrnx = true
		}
		if rd.PrintSurface {
			Rm.sfpri = true
		}
		if rd.PrintHeatGain {
			Rm.eqpri = true
		}
		if rd.PrintSurfaceElements {
			// 部屋の内表面全体に反映させる(以降の室にも引き継がれる)
			sfemark = true
		}

		// -- 部位 --

		if len(rd.Surfaces) == 0 {
			// 部位が1つも無い室(C版は部位 0 個のまま日射吸収係数等の計算で配列外を参照して落ちる)
			inputErrorExit(Simc.msg(), "<Roomdata>", fmt.Sprintf("Room=%s 部位がありません", Rm.Name), 1)
		}

		nr := -1
		for _, sd := range rd.Surfaces {
			n++
			nr++

			// 壁体データの初期化
			Sd := Rmsrfinit()

			// 参照は名前に戻して内部モデルを C版と同じ規則で引く
			wallName := lowerName(refs, &b.Walls, sd.Wall, "壁体")
			exsName, exsLabel := roomSurfaceExterior(refs, sd)

			// 部位の種類
			if sd.Kind != "" {
				Sd.ble = BLEType(sd.Kind[0])
			}

			// 出力指定
			Sd.wlpri = sd.PrintWallTemp
			Sd.shdpri = sd.PrintShadow

			// 面積
			if sd.Area != nil {
				Sd.A = *sd.Area
			}

			// 動的にカーテンを開閉するロジック
			if sd.Curtain != nil {
				Sd.Ctlif = new(CTLIF)
				Sd.DynamicCode = sd.Curtain.conditionText(refs)

				curtainWindow := lowerName(refs, &b.Windows, sd.Curtain.Window, "窓")
				found := false
				for j := range Rmvls.Window {
					W := Rmvls.Window[j]
					if W.Name == curtainWindow {
						Sd.ifwin = W
						Sd.Rwall = W.Rwall
						Sd.CAPwall = 0.0
						found = true
						break
					}
				}

				if found == false {
					// 分割前と同じく、トークン `if` をそのままメッセージに出す
					err := fmt.Sprintf("Room=%s <window> %s", Rm.Name, "if")
					Eprint(Simc.msg(), "<Roomdata>", err)
					Preexit(Simc.stdout())
					eeslismExit(1)
				}
			}

			// 窓
			for _, wr := range sd.Windows {
				windowName := lowerName(refs, &b.Windows, wr.Window, "窓")
				nf := len(Sd.fnmrk)
				Sd.fnmrk = append(Sd.fnmrk, ' ')
				Sd.fnd = append(Sd.fnd, 0)

				if wr.Mark != "" {
					Sd.fnmrk[nf] = rune(wr.Mark[0])
				}

				wfound := false
				for j := range Rmvls.Window {
					W := Rmvls.Window[j]
					if W.Name == windowName {
						wfound = true
						Sd.window = W
						Sd.fnd[nf] = j
						Sd.Rwall = W.Rwall
						Sd.CAPwall = 0.0
						Sd.RStrans = W.RStrans
						break
					}
				}

				// 「見つからなかった」の判定(C版は検索ループ終了後の添字 j == Nwindow)。
				// C版は Eprint と preexit(キー入力待ち)のあと続行し、未定義の窓を
				// NULL のまま参照して落ちる・誤った計算になる。Go 版は同じ文言で停止する。
				// (以前の Go 版は窓が1つも定義されていないときしか検出していなかった。)
				if !wfound {
					err := fmt.Sprintf("Room=%s <window> %s", Rm.Name, windowName)
					Eprint(Simc.msg(), "<Roomdata>", err)
					Preexit(Simc.stdout())
					eeslismExit(1)
				}
			}

			if Sd.ble == BLE_Window && len(sd.Windows) == 0 {
				// 部位種別 -W に窓名が無い(C版は窓を NULL のまま参照して落ちる)
				err := fmt.Sprintf("Room=%s <window> %s", Rm.Name, "")
				Eprint(Simc.msg(), "<Roomdata>", err)
				Preexit(Simc.stdout())
				eeslismExit(1)
			}

			// C版は記述順に Rwall を上書きする。`if` が全ての窓名の後ろに
			// 書かれていれば、動的カーテンの窓の Rwall が残る。
			if sd.Curtain != nil && sd.Curtain.InitialResistance {
				Sd.Rwall = Sd.ifwin.Rwall
			}

			// 壁体
			if wallName != "" {
				found := false
				for j := range Rmvls.Wall {
					w := Rmvls.Wall[j]

					if Simc.Debug {
						fmt.Fprintf(Simc.stdout(), "!!!!Wall.name=%s  s=%s!!!!\n", get_string_or_null(w.name), wallName)
					}

					// 床と天井は物理的に同じ構造なので相互に参照可能
					bleMatch := w.ble == Sd.ble ||
						(w.ble == BLE_InnerFloor && Sd.ble == BLE_Ceil) ||
						(w.ble == BLE_Ceil && Sd.ble == BLE_InnerFloor)

					if w.name == wallName && bleMatch {
						if Simc.Debug {
							fmt.Fprintf(Simc.stdout(), "---- j=%d Wallname=%s n=%d\n", j, get_string_or_null(w.name), n)
						}

						Sd.wd = j
						Sd.Rwall = w.Rwall
						Sd.CAPwall = w.CAPwall
						Sd.PCMflg = w.PCMflg
						found = true
						break
					}
				}

				if !found {
					err := fmt.Sprintf("Room=%s <wall> ble=%c %s Undefined in <WALL>", Rm.Name, Sd.ble, wallName)
					Eprint(Simc.msg(), "<Roomdata>", err)
					Preexit(Simc.stdout())
					eeslismExit(1)
				}
			}

			// 外表面の検索
			if exsName != "" {
				for j, e := range Exs {
					if e.Name == exsName {
						Sd.exs = j
						break
					}
				}
				// 見つからない場合(上の窓と同じく、外表面が1つも
				// 定義されていないときにしか成立しない)
				if len(Exs) == 0 {
					err := fmt.Sprintf("Room=%s <exsrf> e=%s\n", Rm.Name, exsName)
					Eprint(Simc.msg(), "<Roomdata>", err)
					Preexit(Simc.stdout())
					eeslismExit(1)
				}
			}

			// 日よけの検索
			if sunbrkName := lowerName(refs, &b.Sunbreaks, sd.Sunbreak, "日除け"); sunbrkName != "" {
				for j := range Rmvls.Snbk {
					S := Rmvls.Snbk[j]
					if S.Name == sunbrkName {
						Sd.sb = j
						break
					}
				}
				// 見つからない場合(同上)
				if len(Rmvls.Snbk) == 0 {
					err := fmt.Sprintf("Room=%s <Snbrk> sb=%s\n", Rm.Name, sunbrkName)
					Eprint(Simc.msg(), "<Roomdata>", err)
					Preexit(Simc.stdout())
					eeslismExit(1)
				}
			}

			// 隣室名(内壁・天井・内部床の `(<隣室名>):` ラベルは lift が NextRoom に解いている)
			Sd.nxrmname = lowerName(refs, &b.Rooms, sd.NextRoom, "室")
			// 隣室温度係数
			if sd.NextRoomCoef != nil {
				Sd.c = *sd.NextRoomCoef
			}
			// 窓変更設定番号
			if sw := refs.switchName(sd.WindowSwitch); sw != "" {
				var err error
				Sd.fnsw, err = idscw(sw, Schdl.Scw, Er+"sw="+sw, Simc.msg())
				if err != nil {
					// C版は同じ "<idscw>" の警告を出して -1 のまま続行し、窓変更で範囲外を参照する
					Preexit(Simc.stdout())
					eeslismExit(1)
				}
			}
			// 放射暖冷房パネル、部位一体型集熱器のときにSYSPTHでの要素名で使用する
			if sd.ElementName != "" {
				Sd.Name = sd.ElementName
			}
			if sd.Alc != nil {
				Sd.alicsch = roomValPtr(refs.value(*sd.Alc), Schdl, Simc)
			}
			if sd.Alr != nil {
				Sd.alirsch = roomValPtr(refs.value(*sd.Alr), Schdl, Simc)
			}
			if sd.Fsol != nil {
				Rm.Nfsolfix++
				Sd.ffix_flg = '*'
				Sd.fsol = roomValPtr(refs.value(*sd.Fsol), Schdl, Simc)
			}
			// RMP名
			if rmp := refs.faceName(sd.ShadingFace); rmp != "" {
				Sd.Sname = rmp
			}
			// 空気式集熱器で太陽電池(PV)付のときのアレイの定格発電量[W]
			if sd.PVCap != nil {
				Sd.PVwall.PVcap = *sd.PVCap
				Sd.PVwallFlg = true
			}
			// 集熱屋根の通気層上側/下側の幅 [m]
			if sd.Wsu != nil {
				Sd.dblWsu = *sd.Wsu
			}
			if sd.Wsd != nil {
				Sd.dblWsd = *sd.Wsd
			}
			// 空気式集熱器のときの流れ方向（入口から出口）の分割数
			if sd.Ndiv != nil {
				Sd.Ndiv = *sd.Ndiv
				Sd.Tc = make([]float64, Sd.Ndiv)
			}
			// 当該部位への入射日射の隣接空間への日射分配
			if sd.Tnxt != nil {
				Sd.tnxt = *sd.Tnxt
			}

			Sd.sfepri = sfemark
			// NOTE: Sd.Snameはrmp=から設定される。
			// C版では表面定義開始時にNULL初期化するが、Goでは
			// 構造体のゼロ値が""なので不要。ここでリセットするとバグになる。

			Sd.rm = i
			Sd.room = Rm
			Sd.n = nr

			switch Sd.ble {
			case 'E', 'R', 'F', 'W':
				// 外壁, 屋根, 外気に接する床 or 窓の場合
				if Sd.exs == -1 {
					// 外壁の名前から外壁の情報を取得
					for j, e := range Exs {
						if e.Name == exsLabel {
							Sd.exs = j
							break
						}
					}

					// 外壁の名前が見つからない場合
					if Sd.exs == -1 {
						err := fmt.Sprintf("Room=%s  (%s)\n --- %s", Rm.Name, exsLabel, roomSurfaceLabel(refs, sd, nr))
						Eprint(Simc.msg(), "<Roomdata>", err)
						Preexit(Simc.stdout())
						eeslismExit(1)
					}
				}
			case 'i', 'c', 'f':
				// 内壁, 天井(内部) or 床(内部)の場合
				// (隣温度係数が無いときの隣室名 = `(<隣室名>):` ラベルは lift が NextRoom に解いている)
				if Sd.c < 0.0 {
					// 隣室温度係数 1.0
					Sd.c = 1.0
				}
			}

			// 窓を除く面積0より大きい壁体で、固有の壁体定義がない場合：
			// 既定の壁体定義番号を割り当てる
			if Sd.ble != BLE_Window && Sd.wd == -1 && Sd.A > 0.0 {
				switch Sd.ble {
				case BLE_ExternalWall:
					Sd.wd = dfwl.E // 外壁(壁体定義番号既定値)
				case BLE_Roof:
					Sd.wd = dfwl.R // 屋根(壁体定義番号既定値)
				case BLE_Floor:
					Sd.wd = dfwl.F // 外部に接する床(壁体定義番号既定値)
				case BLE_InnerWall:
					Sd.wd = dfwl.i // 内壁(壁体定義番号既定値)
				case BLE_Ceil:
					Sd.wd = dfwl.c // 天井(内部)(壁体定義番号既定値)
				case BLE_InnerFloor:
					Sd.wd = dfwl.f // 床(内部)(壁体定義番号既定値)
				}
			}
			if Sd.ble != BLE_Window && Sd.A > 0.0 && (Sd.wd < 0 || Sd.wd >= len(Rmvls.Wall)) {
				// 壁体名も部位の既定壁体も無い(部位種別の書き忘れ・WALL の不足)。
				// C版は壁体定義の範囲外を参照して落ちる・ハングする。
				err := fmt.Sprintf("Room=%s <wall> ble=%c %s Undefined in <WALL>", Rm.Name, Sd.ble, wallName)
				Eprint(Simc.msg(), "<Roomdata>", err)
				Preexit(Simc.stdout())
				eeslismExit(1)
			}

			if Sd.ble == BLE_Window {
				// 窓の場合
				Sd.typ = RMSRFType_W
				Sd.wd = -1
				Sd.tnxt = 0.0
			} else {
				// 窓以外の場合
				j := Sd.wd
				var jj int
				if jj = Sd.exs; jj >= 0 && Exs[jj].Typ == 'E' {
					Sd.typ = RMSRFType_E // 地下
				} else if jj = Sd.exs; jj >= 0 && Exs[jj].Typ == 'e' {
					Sd.typ = RMSRFType_e // 地表面
				} else {
					Sd.typ = RMSRFType_H // 壁
				}

				if j >= 0 {
					w := Rmvls.Wall[j]
					Sd.Eo = w.Eo
					Sd.Ei = w.Ei
					Sd.as = w.as
					Sd.Rwall = w.Rwall
					Sd.CAPwall = w.CAPwall
					Sd.PCMflg = w.PCMflg
					if Sd.tnxt < 0.0 {
						Sd.tnxt = w.tnxt
					}
					Sd.tnxt = dmax(Sd.tnxt, 0.0)
				}
			}

			// 壁体情報を追加
			Rmvls.Sd = append(Rmvls.Sd, Sd)
		}

		nr++
		Rm.N = nr

		N2 := nr * nr
		if Rm.fij != 'F' {
			Rm.F = make([]float64, N2)
		}
		Rm.alr = make([]float64, N2)
		Rm.XA = make([]float64, N2)
		Rm.Wradx = make([]float64, N2)

		Rm.Brs = brs
		Rm.rsrf = Rmvls.Sd[brs:]
		brs += nr

		Rm.GRM = Roa*Rm.VRM + Rm.Mxcap
		Rm.MRM = Ca*Roa*Rm.VRM + Rm.Hcap
	}
	i++
	Nroom := i

	n++
	Nsrf := n

	//printf ( "Nsrf=%d\n", Nsrf ) ;
	//Room = Rmvls.Room

	// 全ての壁体のループ
	for _, Sd := range Rmvls.Sd {
		// 隣室名を解決しておく
		if Sd.nxrmname != "" {
			err := fmt.Sprintf("%s%s", Er, Sd.nxrmname)
			var err2 error
			Sd.nxrm, err2 = idroom(Sd.nxrmname, Rmvls.Room, err, Simc.msg())
			if err2 != nil {
				// idroom が C版と同じ "<idroom>" のメッセージを出し済み(C版は -1 のまま Room-1 を参照する)
				Preexit(Simc.stdout())
				eeslismExit(1)
			}
			Sd.nextroom = Rmvls.Room[Sd.nxrm]
		}
	}

	/******* 個別内壁 *****/

	// 隣室が設定されているの壁体のループ
	for i, Sd := range Rmvls.Sd {
		if Sd.nxrm < 0 {
			continue
		}

		Room := Rmvls.Room[Sd.nxrm]
		brs := Room.Brs
		bre := brs + Room.N

		switch Sd.ble {
		case BLE_InnerWall:
			// 内壁 [i]
			for j := brs; j < bre; j++ {
				Sdj := Rmvls.Sd[j]
				if Sdj.nxrm == Sd.rm && Sdj.ble == BLE_InnerWall {
					Sd.nxn = j
					if i == j {
						panic("")
					}
				}
			}
		case BLE_Ceil:
			// 天井(内部) [f]
			for j := brs; j < bre; j++ {
				Sdj := Rmvls.Sd[j]
				if Sdj.nxrm == Sd.rm && Sdj.ble == BLE_InnerFloor {
					Sd.nxn = j
					if i == j {
						panic("")
					}
				}
			}
		case BLE_InnerFloor:
			// 床(内部) [c]
			for j := brs; j < bre; j++ {
				Sdj := Rmvls.Sd[j]
				if Sdj.nxrm == Sd.rm && Sdj.ble == BLE_Ceil {
					Sd.nxn = j
					if i == j {
						panic("")
					}
				}
			}
		}
	}

	/***** 共用内壁 ******/

	// 室ごとの共用内壁数(隣室への透過熱伝達の数)を数える。確保後は len(room.trnx)
	ntr := make(map[*ROOM]int, len(Rmvls.Room))

	// 共用内壁のループ
	for j, rsd := range Rmvls.Sd {
		if !((rsd.ble == BLE_InnerWall || rsd.ble == BLE_Ceil || rsd.ble == BLE_InnerFloor) && rsd.mwtype != RMSRFMwType_C) {
			continue
		}

		if !(rsd.Name != "" && rsd.wd >= 0 && rsd.A > 0.0) {
			continue
		}

		// 相手を探す
		flag := false
		for i, nxsd := range Rmvls.Sd {
			if !(nxsd.Name != "" && nxsd.A < 0.0) {
				continue
			}

			// 同じ名前で別の壁体
			if rsd.Name == nxsd.Name && rsd != nxsd {
				ntr[rsd.room]++
				ntr[nxsd.room]++

				nxsd.nextroom = rsd.room
				nxsd.nxsd = rsd
				nxsd.A = rsd.A

				if !(rsd.Eo > 0.0) {
					// 共用内壁の裏面(相手室側)の室内表面放射率は壁体の Eo になる。
					// 0 以下だと放射熱交換の行列が特異になる(C版は <matinv> 対角要素に０が
					// あります [<radex>] で終了コード 15)。Go 版は入力エラー(終了コード 1)。
					inputErrorExit(Simc.msg(), "<Roomdata>", fmt.Sprintf("Room=%s %s Eo=%g", nxsd.room.Name, rsd.Name, rsd.Eo), 1)
				}
				nxsd.Ei = rsd.Eo
				nxsd.Eo = rsd.Ei
				nxsd.as = rsd.as
				nxsd.Rwall = rsd.Rwall
				nxsd.CAPwall = rsd.CAPwall

				nxsd.wd = rsd.wd
				nxsd.mwside = RMSRFMwSideType_M
				rsd.mwtype = RMSRFMwType_C
				nxsd.mwtype = RMSRFMwType_C
				nxsd.pcmpri = rsd.pcmpri
				nxsd.PCMflg = rsd.PCMflg

				nxsd.tnxt = rsd.tnxt

				rsd.nextroom = nxsd.room
				rsd.nxsd = nxsd

				switch rsd.ble {
				case BLE_InnerWall:
					nxsd.ble = BLE_InnerWall
				case BLE_InnerFloor:
					nxsd.ble = BLE_Ceil
				case BLE_Ceil:
					nxsd.ble = BLE_InnerFloor
				}

				var err error
				rsd.nxrm, err = idroom(rsd.nextroom.Name, Rmvls.Room, "", Simc.msg())
				if err != nil {
					panic(err)
				}
				rsd.nxn = i
				nxsd.nxrm, err = idroom(nxsd.nextroom.Name, Rmvls.Room, "", Simc.msg())
				if err != nil {
					panic(err)
				}
				nxsd.nxn = j

				flag = true
				break
			}
		}

		if !flag {
			if Rmvls.Wall[rsd.wd].Ip < 0 {
				// 放射パネル・集熱器でない内壁の i= は、共用内壁の相手を探すためだけに使う。
				// 相手が無いのは書き漏れ(C版は表示して、片側だけの内壁として計算を続ける)。
				inputErrorExit(Simc.msg(), "<Roomdata>", fmt.Sprintf("Room=%s name=%s 共用内壁が片側しか定義されていません(隣室側に同じ i=%s の部位を面積なしで書いてください)", rsd.room.Name, rsd.Name, rsd.Name), 1)
			}
			// 放射パネル・集熱器の i= は SYSPTH の要素名でもあるので、片側だけでもよい
			fmt.Fprintf(Simc.stdout(), "name=%s 共用内壁が片側しか定義されていません。\n", rsd.Name)
		}

		if rsd.nxn < 0 && rsd.mwtype == RMSRFMwType_C {
			err := fmt.Sprintf("%s    room=%s  xxx  (%s):  -%c\n", Er, Rmvls.Room[rsd.rm].Name, Rmvls.Room[rsd.nxrm].Name, rsd.ble)
			Eprint(Simc.msg(), "<Roomdata>", err)
			Preexit(Simc.stdout())
			eeslismExit(1)
		}
	}

	// 隣接空間への日射の分配(tnxt)の検査
	for _, rsd := range Rmvls.Sd {
		if rsd.tnxt > 1.0 {
			// 分配率は 0〜1(壁体の tnxt= は Walldata、部位の tnxt= は parse で検査済み。ここは Building 経路の保険)
			inputErrorExit(Simc.msg(), "<Roomdata>", fmt.Sprintf("Room=%s ble=%c tnxt=%g 隣接空間への日射の分配率は 0 以上 1 以下にしてください", rsd.room.Name, rsd.ble, rsd.tnxt), 1)
		}
		if rsd.tnxt > 0.0 && rsd.nxrm < 0 {
			// 隣室の無い部位(外壁など)に分配率を与えた。C版は隣室を参照せずに
			// 当該室の透過日射熱取得から差し引くだけだが、Go 版は分配先が無い入力の誤りとして止める。
			inputErrorExit(Simc.msg(), "<Roomdata>", fmt.Sprintf("Room=%s ble=%c tnxt=%g 隣室の無い部位に隣接空間への日射の分配率を指定しています(r= の隣室か共用内壁にしてください。壁体の tnxt= はその壁体を使うすべての部位に効きます)", rsd.room.Name, rsd.ble, rsd.tnxt), 1)
		}
	}

	// 面積入力のチェック
	for _, rsd := range Rmvls.Sd {
		if rsd.A <= 0.0 {
			fmt.Fprintf(Simc.stdout(), "Room=%s  ble=%c  A=%f\n", rsd.room.Name, rsd.ble, rsd.A)
			Preexit(Simc.stdout())
			eeslismExit(1)
		}
	}

	/***** 放射パネル総数、室ごとのパネル数 *****/

	var Nairflow, Nrdpnl int
	nrp := make(map[*ROOM]int, len(Rmvls.Room)) // 室ごとのパネル数。確保後は len(room.rmpnl)
	for _, rsd := range Rmvls.Sd {
		if rsd.ble != BLE_Window {
			w := Rmvls.Wall[rsd.wd]
			if w.Ip >= 0 {
				nrp[rsd.room]++

				if rsd.mwside == RMSRFMwSideType_i {
					Nrdpnl++
				}
			}
		} else {
			// エアフローウィンドウの総数を数える
			Nairflow++
		}
	}

	for _, room := range Rmvls.Room {
		N := ntr[room]
		if N > 0 {
			room.trnx = make([]*TRNX, N)
		}

		if room.trnx != nil {
			for sk := 0; sk < N; sk++ {
				Tn := new(TRNX)
				Tn.nextroom = nil
				Tn.sd = nil

				room.trnx[sk] = Tn
			}
		}

		room.ARN = make([]float64, ntr[room])

		N = nrp[room]
		if N > 0 {
			room.rmpnl = make([]*RPANEL, N)
		}

		if room.rmpnl != nil {
			for sk := 0; sk < N; sk++ {
				Rp := new(RPANEL)
				Rp.pnl = nil
				Rp.sd = nil

				room.rmpnl[sk] = Rp
			}
		}

		room.RMP = make([]float64, nrp[room])
	}

	if Nrdpnl > 0 {
		Rmvls.Rdpnl = make([]*RDPNL, Nrdpnl)
	}

	if Rmvls.Rdpnl != nil {

		for sk := 0; sk < Nrdpnl; sk++ {
			// new(RDPNL) 直後のゼロ値に対して、C版が非ゼロで初期化している
			// Toset(-999) だけを与える。C版がゼロ/NULLで明示的に初期化している
			// Name, MC, Ntrm[], Nrp[](rdpnlInput)、Loadt, rm[], sd[], cmp,
			// elinpnl[], eprmnx, epwtw, OMvav(rdpnlLinks)、cG, Ec(rdpnlState)
			// は Go のゼロ値がそのまま該当する。mtPVdy は他機器とそろえて C版どおり MtEdayinit で初期化する。
			Rd := new(RDPNL)
			Rd.rdpnlState = rdpnlState{Toset: FNAN}
			MtEdayinit(&Rd.mtPVdy)

			Rmvls.Rdpnl[sk] = Rd
		}
	}

	for i := 0; i < Nsrf; i++ {
		rsd := Rmvls.Sd[i]
		rsd.WSRN = make([]float64, len(rsd.room.trnx))
		rsd.WSPL = make([]float64, len(rsd.room.rmpnl))
	}

	rdpnlIdx := 0
	for i := 0; i < Nroom; i++ {
		room := Rmvls.Room[i]
		room.Nisidermpnl = 0

		trnxIdx := 0
		rmpnlIdx := 0
		for n := 0; n < room.N; n++ {
			rsd := room.rsrf[n]

			// 共用壁の場合
			if rsd.mwtype == RMSRFMwType_C {
				trnx := room.trnx[trnxIdx]
				trnx.nextroom = rsd.nextroom
				trnx.sd = rsd
				trnxIdx++
			}

			if rsd.ble != BLE_Window {
				w := Rmvls.Wall[rsd.wd]
				if w.Ip >= 0 {
					if rsd.mwside == 'i' {
						rdpnl := Rmvls.Rdpnl[rdpnlIdx]

						if w.tra > 0. {
							rdpnl.Type = 'C'
						} else {
							rdpnl.Type = 'P'
						}

						rdpnl.Name = rsd.Name
						rdpnl.effpnl = w.effpnl
						rdpnl.MC = 1

						rdpnl.rm[0] = rsd.room
						rdpnl.sd[0] = rsd
						rdpnl.Ntrm[0] = len(rsd.room.trnx)
						rdpnl.Nrp[0] = len(rsd.room.rmpnl)

						rmpnl := room.rmpnl[rmpnlIdx]
						rmpnl.pnl = rdpnl
						rmpnl.sd = rsd
						rsd.rpnl = rdpnl // 表面から放射パネルへの参照を設定

						rdpnl.elinpnl[0] = 1 + 1 + rdpnl.Ntrm[0]
						rmpnlIdx++
						room.Nisidermpnl++

						// 共用壁の場合
						if rsd.mwtype == RMSRFMwType_C {
							rdpnl.MC = 2
							nxsd := rsd.nxsd

							rdpnl.rm[1] = nxsd.room
							rdpnl.sd[1] = nxsd
							rdpnl.Ntrm[1] = len(nxsd.room.trnx)
							rdpnl.Nrp[1] = len(nxsd.room.rmpnl)
							rdpnl.elinpnl[1] = 1 + 1 + rdpnl.Ntrm[0] + rdpnl.Nrp[0] + 1 + rdpnl.Ntrm[1]
						}

						for j := 0; j < rdpnl.MC; j++ {
							rdpnl.EPR[j] = make([]float64, rdpnl.Ntrm[j])
							rdpnl.EPW[j] = make([]float64, rdpnl.Nrp[j])
						}

						rdpnlIdx++
					}
				}
			}
		}
	}

	for i := 0; i < Nroom; i++ {
		room := Rmvls.Room[i]
		rmpnlIdx := room.Nisidermpnl
		for n := 0; n < room.N; n++ {
			rsd := room.rsrf[n]

			if rsd.ble != BLE_Window {
				w := Rmvls.Wall[rsd.wd]
				if w.Ip > 0 && rsd.mwside == 'M' {
					// 隣接面の放射パネル参照をコピー
					if rsd.nxsd != nil && rsd.nxsd.rpnl != nil {
						rsd.rpnl = rsd.nxsd.rpnl

						// 境界チェック: rmpnlスライスが存在し、インデックスが範囲内であることを確認
						if room.rmpnl != nil && rmpnlIdx < len(room.rmpnl) {
							rmpnl := room.rmpnl[rmpnlIdx]
							rmpnl.pnl = rsd.rpnl
							rmpnl.sd = rsd
							rmpnlIdx++
						}
					}
				}
			}
		}
	}

	for i := 0; i < Nroom; i++ {
		Rm := Rmvls.Room[i]

		// 室間相互換気
		Rm.achr = make([]*ACHIR, 0, Nroom)
		for sk := range Rm.achr {
			Ac := Rm.achr[sk]
			Ac.rm = 0
			Ac.sch = 0
			Ac.room = nil
		}

		Rm.Arsp = nil
		Rm.rmld = nil
		Area := 0.0
		Rm.FArea = 0.0

		for j := 0; j < Rm.N; j++ {
			rsd := Rm.rsrf[j]
			Area += rsd.A
			if rsd.ble == BLE_Floor || rsd.ble == BLE_InnerFloor {
				Rm.Nflr++
				Rm.FArea += rsd.A
			}
		}
		Rm.Area = Area
		if Rm.fij != 'F' {
			Rm.fij = 'A'
			// 形態係数の近似計算（面積割）
			formfaprx(Area, Rmvls.Sd[Rm.Brs:Rm.Brs+Rm.N], Rm.F)
		}
	}

	Rmvls.Trdav = make([]float64, len(Rmvls.Room))

	if len(Rmvls.Room) > 0 {
		N := len(Rmvls.Room)
		Rmvls.Qrm = make([]*QRM, N)
		Rmvls.Qrmd = make([]*QRM, N)
		Rmvls.Emrk = make([]bool, N)

		for i := 0; i < N; i++ {
			Rmvls.Qrm[i] = new(QRM)
			Rmvls.Qrmd[i] = new(QRM)
		}
	}

}

func readFloat(value string) (float64, error) {
	return strconv.ParseFloat(strings.Trim(value, "\""), 64)
}

func readRoomVol(value string) (float64, error) {
	// 室容積 [m3]入力室が直方体の場合には間口、奥行き、高さを'*'でつなげると、
	ast := strings.Split(value, "*")
	if len(ast) == 1 {
		return readFloat(ast[0])
	} else {
		// EESLISM内部で室容積を計算する。
		if len(ast) < 3 {
			// `W*D` のように3つ揃っていない(C版は sscanf の読み損ねを検査せず続行する)
			return 0.0, fmt.Errorf("Vol=%s", value)
		}
		// Read Wi
		Wi, err := readFloat(ast[0])
		if err != nil {
			return 0.0, err
		}

		// Read H
		H, err := readFloat(ast[1])
		if err != nil {
			return 0.0, err
		}

		// Read D
		D, err := readFloat(ast[2])
		if err != nil {
			return 0.0, err
		}

		return Wi * H * D, nil
	}
}

/* ------------------------------------------------------------- */

/*  重量壁体の計算準備      */

func Balloc(Sd []*RMSRF, Wall []*WALL, Mwall *[]*MWALL, ferr msgOut) {
	var mw int
	for _, ssd := range Sd {
		if id := ssd.wd; id >= 0 && ssd.mwside == 'i' {
			mw++
		}
	}

	if mw > 0 {
		*Mwall = make([]*MWALL, mw)

		for n := 0; n < mw; n++ {
			(*Mwall)[n] = &MWALL{
				sd:   nil,
				wall: nil,
				ns:   0,
				rm:   0,
				nxrm: 0,
				M:    0,
				mp:   0,
				UX:   nil,
				res:  nil,
				cap:  nil,
				Tw:   nil,
				Told: nil,
				uo:   0.0,
				um:   0.0,
				Pc:   0.0,
			}
		}
	}

	mw = 0
	for n, ssd := range Sd {

		if id := ssd.wd; id >= 0 && ssd.mwside == 'i' {
			ssd.rmw = mw
			mwl := (*Mwall)[mw]
			W := Wall[id]
			ssd.mw = mwl // 壁体構造体のポインタ

			mwl.wall = W

			// 太陽光発電付のチェック
			sn := 0
			if ssd.mw.wall.ColType != "" {
				sn = len(ssd.mw.wall.ColType)
			}
			if sn == 2 || sn == 3 && (len(ssd.mw.wall.ColType) <= 2 || ssd.mw.wall.ColType[2] != 'P') { // C版は短い文字列で終端の NUL を読む
				ssd.PVwallFlg = false

				// 太陽電池の容量が入力されているときにはエラーを表示する
				if ssd.PVwall.PVcap > 0.0 {
					fmt.Fprintf(ferr.stdout(), "<%s> name=%s PVcap=%g ですが、WALLで太陽電池付が指定されていません\n",
						ssd.room.Name, ssd.Name, ssd.PVwall.PVcap)
					ssd.PVwall.PVcap = FNAN
					Preexit(ferr.stdout())
					eeslismExit(1)
				}
			}

			mwl.sd = ssd
			mwl.ns = n
			mwl.rm = ssd.rm
			mwl.nxrm = ssd.nxrm
			mwl.M = W.M
			mwl.mp = W.mp

			M := mwl.M

			// C 版と同じく M+2 要素で確保する。ssd.typ == 'H' では後で M がインクリメントされ
			// 添字 0..M（新しい M）を使う。Wallfdc は cap[M+1] を読まない
			if mwl.res == nil {
				mwl.res = make([]float64, M+2)
			}

			if mwl.cap == nil {
				mwl.cap = make([]float64, M+2)
			}

			wres := W.res
			wcap := W.cap
			res := mwl.res
			cap := mwl.cap
			for m := 0; m <= M; m++ {
				res[m] = wres[m]
				cap[m] = wcap[m]
			}

			if ssd.typ == 'H' {
				M++
				mwl.M = M
				mwl.res[M] = 0.0
				mwl.cap[M] = 0.0
			}

			mwl.UX = make([]float64, M*M)

			// PCM状態値を保持する構造体
			ssd.pcmstate = make([]*PCMSTATE, M+1)
			pcmstate := ssd.pcmstate
			for m := 0; m <= M; m++ {
				PCM := mwl.wall.PCMLyr[m]
				pcmstate[m] = &PCMSTATE{
					Name:         nil,
					CapmL:        0.0,
					CapmR:        0.0,
					LamdaL:       0.0,
					LamdaR:       0.0,
					TempPCMave:   0.0,
					OldCapmL:     0.0,
					OldCapmR:     0.0,
					TempPCMNodeL: 0.0,
					TempPCMNodeR: 0.0,
				}
				if PCM != nil {
					pcmstate[m].Name = &PCM.Name
					ssd.Npcm++
					if ssd.wlpri {
						ssd.pcmpri = true
					}
				}
			}

			// prevLayer, startLayer := INAN, INAN
			// k := 0
			mw++
		} else {
			ssd.mw = nil
		}
	}

	for _, ssd := range Sd {
		if ssd.mwside == 'M' {
			ssd.mw = ssd.nxsd.mw
			M := ssd.mw.M
			ssd.rmw = ssd.nxsd.rmw

			ssd.PCMflg = ssd.nxsd.PCMflg
			ssd.pcmpri = ssd.nxsd.pcmpri
			ssd.Npcm = ssd.nxsd.Npcm

			// PCM状態値を保持する構造体
			// pcmstate := ssd.pcmstate
			// nxpcm2 := ssd.nxsd.pcmstate
			for m := 0; m <= M; m++ {
				// TODO: ここおかしい？
				//pcmstate[m] = nxpcm2[M-m]
			}
		}
	}

}

/* ------------------------------------------ */

// 壁体内部温度の初期値設定
func (Rmvls *RMVLS) Tinit() {
	Tini := Rmvls.Twallinit

	for _, rm := range Rmvls.Room {
		rm.Tr = Tini
		rm.Trold = Tini
		rm.Tsav = Tini
		rm.Tot = Tini
		rm.xrold = FNXtr(rm.Tr, 50.0)
		rm.xr = rm.xrold
		rm.hr = FNH(rm.Tr, rm.xr)
		rm.alrbold = FNAN
		rm.mrk = true
		rm.oldTM = Tini
		rm.TM = rm.oldTM
	}

	for _, Sd := range Rmvls.Sd {
		Sd.Ts = Tini
		Sd.mrk = true
	}

	for _, mw := range Rmvls.Mw {
		mw.Tw = make([]float64, mw.M)
		mw.Told = make([]float64, mw.M)
		mw.Toldd = make([]float64, mw.M)
		mw.Twd = make([]float64, mw.M)

		for m := 0; m < mw.M; m++ {
			mw.Tw[m] = Tini
			mw.Told[m] = Tini
			mw.Toldd[m] = Tini
			mw.Twd[m] = Tini
		}
	}

	for _, Room := range Rmvls.Room {
		if Room.rmqe == nil {
			continue
		}
		for j := 0; j < Room.N; j++ {
			rmsb := Room.rmqe.rmsb[j]
			Sd := Room.rsrf[j]
			if mw := Sd.mw; mw != nil {
				for m := 0; m < mw.M; m++ {
					Told := rmsb.Told[m]
					Tw := rmsb.Tw[m]

					helmclear(Told)
					Told.trs = Tini
					helmcpy(Told, Tw)
				}
			}
		}
	}
}

/********************************************************************/

func Roomcount(tokens *EeTokens) int {
	N := 0
	pos := tokens.GetPos()

	// Find empty section
	for tokens.IsEnd() == false {
		section := tokens.GetSection()
		s := section.GetToken()
		if s != "*" {
			N++
		} else {
			break
		}
	}

	// restore position
	tokens.RestorePos(pos)

	return N
}

/********************************************************************/

// Roominit は室を確保し既定値を入れる(C版 blrmdata.c の同名関数)。
//
// new(ROOM) 直後のゼロ値に対して、C版が非ゼロで初期化している値だけを
// 埋め込み型ごとのリテラルで与える。C版がゼロ/NULL/' '(bool の偽)で
// 明示的に初期化しているのは次のフィールドで、Go ではゼロ値がそのまま該当する。
//
//	roomInput: Name, N, PCMfurnname, Nflr, Nfsolfix, Nisidermpnl, Nasup, F,
//	           rsrnx, sfpri, eqpri, VRM, GRM, MRM, Area, FArea, Hcap, Mxcap,
//	           Nhm, Light, Apsc, Apsr, Apl, Gve, Gvi, AE, AG, setpri
//	roomSchd:  alc, Vesc, Visc, AEsch, AGsch, Assch, Alsch, Lightsch, Hmsch,
//	           Metsch, Closch, Wvsch, Hmwksch, OTsetCwgt, MCAP, CM, fsolm
//	roomLinks: Brs, PCM, rsrf, achr, trnx, rmpnl, Arsp, cmp, elinasup,
//	           elinasupx, rmld, rmqe, VAVcontrl
//	roomState: alr, XA, Wradx, tfsol, alrbold, Hc, Hr, HL, Lc, Lr, Ac, Ar, AL,
//	           Qeqp, Gvent, RMt, ARN, RMP, RMC, RMx, RMXC, Tr, Trold, xr, xrold,
//	           RH, Tsav, Tot, PMV, QM, HM, Srgm2
//	roomSum:   (C版では初期化しない。Roomday の dyint/monint で初期化される)
//
// Roominit は buildRoom から部屋配列の確保直後に一度だけ呼ばれる。
func Roominit(Room []*ROOM) {
	for i := range Room {
		B := new(ROOM)

		B.roomInput = roomInput{
			mPCM: FNAN,
			fij:  ' ',
			Ltyp: ' ',
			eqcv: 0.5,
		}
		B.roomSchd = roomSchd{
			flrsr: CreateConstantValuePointer(0.3),
		}
		B.roomState = roomState{
			roomFurn: roomFurn{
				FunHcap: FNAN,
				PCMQl:   FNAN,
				TM:      15.0,
				oldTM:   15.0,
			},
			roomSrfcf: roomSrfcf{
				mrk: false,
			},
			roomComfort: roomComfort{
				SET: FNAN,
			},
		}

		Room[i] = B
	}
}

/************************************************************************/

// Rmsrfcount は `-<ble>` で始まるトークンを数える(C版 blrmdata.c の同名関数)。
//
// C版では RMSRF 配列を確保するための事前カウントに使われるが、Go版の構築経路
// (parseRoom → buildRoom)では DTO の部位数から容量が分かるため使っていない。
// C版との対応を保つために残してある。
func Rmsrfcount(tokens *EeTokens) int {
	N := 0

	//save current position
	pos := tokens.GetPos()

	for tokens.IsEnd() == false {
		s := tokens.GetToken()
		if strings.HasPrefix(s, "-") {
			N++
		}
	}

	// restore postion
	tokens.RestorePos(pos)

	return N
}

/************************************************************************/

// Rmsrfinit は壁体を1つ確保し既定値を入れる(C版 blrmdata.c の同名関数)。
//
// new(RMSRF) 直後のゼロ値に対して、C版が非ゼロで初期化している値だけを
// 埋め込み型ごとのリテラルで与える。C版がゼロ/NULL/' '(bool の偽)で
// 明示的に初期化しているのは次のフィールドで、Go ではゼロ値がそのまま該当する。
//
//	rmsrfInput: Name, DynamicCode, Npcm, pcmpri, Eo, as, tgtn, Bn, Ei,
//	            PVwallFlg, Ndiv, RStrans, wlpri, shdpri
//	rmsrfSchd:  alicsch, alirsch, fsol
//	rmsrfLinks: Ctlif, ifwin, room, nextroom, nxsd, mw, rpnl, fnsw,
//	            direct_heat_gain[], fnd[]
//	rmsrfState: pcmstate, srg, srh, srl, sra, alo, ali, alic, alir, K, FI, FO,
//	            FP, CF, WSR, WSC, RS, RSsol, RSin, RSli, Qi, Qga, Qgt, Qrn,
//	            TeEsol, TeErn, Te, Tmrt, Ts, eqrd, WSRN, WSPL, Iw, PVwall.Eff,
//	            Tc, Iwall
//	rmsrfSum:   (C版では初期化しない。Roomday の dyint/monint で初期化される)
//
// C版で 0.0 を入れた後に上書きしている A(-999)・c(-1) は最終値で書く。
// fnmrk / fnd は窓種類を読むたびに伸ばす(fnmrk の未指定分は従来どおり ' ')。
//
// rmsrfState の ColCoeff・ali などは係数行列の再作成時(mrk が true)にだけ
// 更新されるため、ここで与えた初期値が意味を持つ。初期化は構築時の一度だけで、
// 実行中にこれらをまとめてゼロ化してはならない。
func Rmsrfinit() *RMSRF {
	S := new(RMSRF)

	S.rmsrfInput = rmsrfInput{
		mwtype:   RMSRFMwType_I,
		mwside:   RMSRFMwSideType_i,
		ffix_flg: '!',
		A:        FNAN,
		c:        -1.0,
		Rwall:    FNAN,
		CAPwall:  FNAN,
		dblWsu:   FNAN,
		dblWsd:   FNAN,
		tnxt:     FNAN,
	}
	S.rmsrfLinks = rmsrfLinks{
		exs:  -1,
		nxrm: -1,
		nxn:  -1,
		wd:   -1,
		sb:   -1,
	}
	S.rmsrfState = rmsrfState{
		rmsrfCollector: rmsrfCollector{
			PVwall:   PVWALL{PVcap: FNAN},
			ColCoeff: FNAN,
			oldTx:    20.0,
		},
		rmsrfDblSkin: rmsrfDblSkin{
			dblTsu: 20.0,
			dblTsd: 20.0,
			dblTf:  20.0,
			ras:    FNAN,
			Tg:     20.0,
		},
	}

	return S
}
