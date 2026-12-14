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
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

/*  PCM(潜熱蓄熱材)デ－タの入力  */

/*
PCMdata (PCM Data Input)

この関数は、PCM(相変化材料/潜熱蓄熱材)セクションを読み取り、
`Rmvls.PCM` と収束計算フラグ `Rmvls.Pcmiterate` を構築します。

# 処理の分割

処理は次の3つに分割されている(doc/library_api_design.md 判断1)。

	parsePCM      : PCM セクションのトークン列 → PCMInput (DTO)
	parsePCMTable : 物性値テーブル(テキスト)の内容 → []PCMTableRow (DTO)
	liftedPCM     : DTO → Building
	buildPCM      : Building → []*PCM (内部モデル)

Building から直接モデルを組み立てたい場合は buildPCM を単独で呼べばよい。
物性値テーブルは `Building.PCMTables`(DTO では `PCMInput.Tables`)に値として置けるので、
`buildPCM(b, nil, ...)` と書けば**ファイルシステムに一切触れずに**
テーブル形式の PCM を定義できる。テキスト経路も必ずこの経路を通るため、
比較テストが DTO→構築 を毎回検証する。

引数 dsn は入力ファイルのパスで、`spcheattable=` / `conducttable=` に
書かれたテーブル名を解決する起点ディレクトリとしてのみ使う。
*/
func PCMdata(fi *EeTokens, dsn string, pcm *[]*PCM, pcmiterate *bool, ferr msgOut) {
	buildPCM(liftedPCM(parsePCM(fi, ferr)), pcmTableDir(filepath.Dir(dsn)), pcm, pcmiterate, ferr)
}

// parsePCM は PCM セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、既定値の適用・未入力を表す番兵値(FNAN)の代入・
// テーブルファイルの解決・入力チェックの警告出力は一切行わない(buildPCM の担当)。
func parsePCM(fi *EeTokens, ferr msgOut) *PCMInput {
	N := PCMcount(fi)

	in := new(PCMInput)
	var lines []int // in.PCMs の元の行
	if N > 0 {
		in.PCMs = make([]PCMDef, 0, N)
	}

	for i := 0; i < N; i++ {
		// PCM名称。C版は fscanf(" %s ") なので空白・改行は読み飛ばす。
		s := fi.GetToken()
		for s == "\n" {
			s = fi.GetToken()
		}
		if s == "" || s[0] == '*' {
			break
		}

		d := PCMDef{Name: s}
		lines = append(lines, fi.prevLine())

		for !fi.IsEnd() {
			s = fi.GetToken()

			// C版 fscanf(" %s ") は空白(改行を含む)を読み飛ばす。
			// EeTokens は行末に "\n" トークンを挟むのでここで読み飛ばす。
			if s == "\n" {
				continue
			}

			// C版のループ条件は `fscanf(fi,"%s",s), *s != ';'`。
			// EeTokens は `;` を必ず独立したトークンにするので、
			// `;` 単独なら値を持たない終端としてそのまま抜ける。
			ce := strings.IndexByte(s, ';')
			if ce >= 0 {
				s = s[:ce]
			}
			if s == "" {
				break
			}

			if st := strings.IndexByte(s, '='); st >= 0 {
				key := s[:st]
				tok := s
				s = s[st+1:]
				var dt float64
				switch key {
				case "spcheattable", "table", "conducttable":
					// 文字列の値
				default:
					var err error
					dt, err = strconv.ParseFloat(s, 64)
					if err != nil {
						// C版は atof で黙って 0(`22,0` なら 22)にする
						inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("name=%s %s 値が数値ではありません", d.Name, tok), 1)
					}
				}
				switch key {
				case "Ql": // 潜熱量[J/m3]
					d.Ql = &dt
				case "spcheattable":
					// テーブルは**名前**で参照する。実体の解決は buildPCM。
					d.SpecificHeatTable = s
				case "table":
					switch s {
					case "e":
						d.TableType = "e"
					case "h":
						d.TableType = "h"
					default:
						// C版は警告して既定値 e のまま続ける
						inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("name=%s %s table= は e(エンタルピー)か h(見かけの比熱)にしてください", d.Name, tok), 1)
					}
				case "conducttable":
					d.ConductivityTable = s
				case "minTempChange":
					d.MinTempChange = &dt
				case "Condl": // 液相熱伝導率[W/mK]
					d.Condl = &dt
				case "Conds": // 固相熱伝導率[W/mK]
					d.Conds = &dt
				case "Crol": // 液相容積比熱[J/m3K]
					d.Crol = &dt
				case "Cros": // 固相容積比熱[J/m3K]
					d.Cros = &dt
				case "Tl": // 液体から凝固が始まる温度[℃]
					d.Tl = &dt
				case "Ts": // 固体から融解が始まる温度[℃]
					d.Ts = &dt
				case "Tp": // 見かけの比熱のピーク温度[℃]
					d.Tp = &dt
				case "DivTemp": // 比熱数値積分時の温度分割数
					d.DivTemp = IntPtr(int(dt))
				case "Ctype": // 見かけの比熱の特性曲線番号
					d.Ctype = IntPtr(int(dt))
				case "a": // これ以降は見かけの比熱計算のためのパラメータ
					d.params().A = &dt
				case "b":
					d.params().B = &dt
				case "c":
					d.params().C = &dt
				case "d":
					d.params().D = &dt
				case "e":
					d.params().E = &dt
				case "f":
					d.params().F = &dt
				case "B":
					d.params().CapB = &dt
				case "T":
					d.params().CapT = &dt
				case "bs":
					d.params().Bs = &dt
				case "bl":
					d.params().Bl = &dt
				case "skew":
					d.params().Skew = &dt
				case "omega":
					d.params().Omega = &dt
				case "nWeight":
					// C版 blpcm.c は strncmp(s,"nWeight",7)。
					// 旧 Go 版は "nWieght" という綴り誤りで、C版が受け付ける
					// `nWeight=` を取りこぼしていた(書式仕様書も誤記)。
					d.NWeight = &dt
				case "IterateJudge":
					d.IterateJudge = &dt
				default:
					// C版は警告して読み捨てる
					inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("name=%s %s 不明なキーです", d.Name, tok), 1)
				}
			} else {
				switch s {
				case "-iterate":
					d.Iterate = true
				case "-pcmnode":
					d.PCMNode = true
				default:
					// C版は警告して読み捨てる
					inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("name=%s %s 不明な指定です", d.Name, s), 1)
				}
			}

			if ce != -1 {
				break
			}
		}

		in.PCMs = append(in.PCMs, d)
	}

	markLines(fi, in.PCMs, lines)
	return in
}

// params は PCMDef.Params を必要になった時点で確保して返す。
func (d *PCMDef) params() *PCMParams {
	if d.Params == nil {
		d.Params = new(PCMParams)
	}
	return d.Params
}

// buildPCM は Building の PCM(PCMs・PCMTables)から内部モデル `pcm` を構築する。
//
// テキスト経路(PCMdata・buildModel。PCM の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。
// ここで行うこと:
//   - 既定値の適用と、未入力を表す番兵値 FNAN の代入
//   - 物性値テーブルの名前解決(b.PCMTables を先に探し、無ければ tableFS から読む)
//   - 見かけの比熱テーブル(`table=h`)のエンタルピーへの積分、上下限外の線形外挿式
//   - C版と同じ入力チェックの警告出力
//
// tableFS はテーブル名をパスとして解決する読み取り専用ファイルシステム。
// テキスト経路では入力ファイルのあるディレクトリが渡される。
// ファイルを使わない場合は nil を渡し、`b.PCMTables` にテーブルの中身を置けばよい。
func buildPCM(b *Building, tableFS fs.FS, pcm *[]*PCM, pcmiterate *bool, ferr msgOut) {
	if b.PCMs.Len() == 0 {
		return
	}

	list := make([]*PCM, 0, b.PCMs.Len())

	for _, p := range b.PCMs.items {
		d := &p.PCMDef

		var PCMa = new(PCM)

		// ---- 既定値・番兵値の適用 ----
		PCMa.Name = ""
		PCMa.Condl = FNAN
		PCMa.Conds = FNAN
		PCMa.Crol = FNAN
		PCMa.Cros = FNAN
		PCMa.Ql = FNAN
		PCMa.Tl = FNAN
		PCMa.Ts = FNAN
		PCMa.Tp = FNAN

		PCMa.Iterate = false // 収束なしがデフォルト
		//PCMa.iterateTemp = false	// デフォルトは見かけの比熱だけで収束
		PCMa.IterateTemp = true
		PCMa.NWeight = 0.5 // 収束計算時の現在ステップ温度の重み係数
		PCMa.AveTemp = true
		PCMa.DivTemp = 1
		PCMa.Ctype = 2 // 二等辺三角形がデフォルト
		// パラメータの初期化
		PCMa.PCMp.a = FNAN
		PCMa.PCMp.B = FNAN
		PCMa.PCMp.b = FNAN
		PCMa.PCMp.bl = FNAN
		PCMa.PCMp.bs = FNAN
		PCMa.PCMp.c = FNAN
		PCMa.PCMp.d = FNAN
		PCMa.PCMp.e = FNAN
		PCMa.PCMp.f = FNAN
		PCMa.PCMp.omega = FNAN
		PCMa.PCMp.skew = FNAN
		PCMa.PCMp.T = FNAN
		PCMa.IterateJudge = 0.05 //	収束判定条件は前ステップ見かけの比熱の5%
		PCMa.Spctype = 'm'       // モデル形式をデフォルトとする
		PCMa.Condtype = 'm'

		ct := &PCMa.Chartable
		ct[0].PCMchar = 'E' // 引数0はエンタルピー
		ct[1].PCMchar = 'C' // 引数1は熱伝導率
		for j := 0; j < 2; j++ {
			ct[j].itablerow = 0
			ct[j].T = nil
			ct[j].Chara = nil
			ct[j].filename = ""
			ct[j].tabletype = 'e'
			ct[j].lowA = 0.0
			ct[j].lowB = 0.0
			ct[j].upA = 0.0
			ct[j].upB = 0.0
			ct[j].minTempChng = 0.5 // 最低温度変動幅
		}

		// ---- DTO の値の反映 ----
		PCMa.Name = d.Name // PCM名称

		if d.Ql != nil {
			PCMa.Ql = *d.Ql
		}
		if d.Condl != nil {
			PCMa.Condl = *d.Condl
		}
		if d.Conds != nil {
			PCMa.Conds = *d.Conds
		}
		if d.Crol != nil {
			PCMa.Crol = *d.Crol
		}
		if d.Cros != nil {
			PCMa.Cros = *d.Cros
		}
		if d.Tl != nil {
			PCMa.Tl = *d.Tl
		}
		if d.Ts != nil {
			PCMa.Ts = *d.Ts
		}
		if d.Tp != nil {
			PCMa.Tp = *d.Tp
		}
		if d.Ctype != nil {
			if *d.Ctype < 0 || *d.Ctype > 7 {
				// 見かけの比熱の特性曲線は 0〜7(0 は潜熱なし。C版は該当なしで物性値 0 のまま計算を続ける)
				inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("name=%s Ctype=%d 特性曲線番号は 0〜7 にしてください", d.Name, *d.Ctype), 1)
			}
			PCMa.Ctype = *d.Ctype
		}
		if d.DivTemp != nil {
			PCMa.DivTemp = *d.DivTemp
		}
		if d.NWeight != nil {
			PCMa.NWeight = *d.NWeight
		}
		if d.IterateJudge != nil {
			PCMa.IterateJudge = *d.IterateJudge
		}
		if d.Iterate {
			PCMa.Iterate = true
			*pcmiterate = true
		}
		if d.PCMNode {
			PCMa.AveTemp = false
		}

		if p := d.Params; p != nil {
			assignPCMParam(&PCMa.PCMp.a, p.A)
			assignPCMParam(&PCMa.PCMp.b, p.B)
			assignPCMParam(&PCMa.PCMp.c, p.C)
			assignPCMParam(&PCMa.PCMp.d, p.D)
			assignPCMParam(&PCMa.PCMp.e, p.E)
			assignPCMParam(&PCMa.PCMp.f, p.F)
			assignPCMParam(&PCMa.PCMp.B, p.CapB)
			assignPCMParam(&PCMa.PCMp.T, p.CapT)
			assignPCMParam(&PCMa.PCMp.bs, p.Bs)
			assignPCMParam(&PCMa.PCMp.bl, p.Bl)
			assignPCMParam(&PCMa.PCMp.skew, p.Skew)
			assignPCMParam(&PCMa.PCMp.omega, p.Omega)
		}

		if d.SpecificHeatTable != "" {
			ct[0].filename = d.SpecificHeatTable
			PCMa.Spctype = 't'
		}
		if d.TableType != "" {
			ct[0].tabletype = rune(d.TableType[0])
		}
		if d.ConductivityTable != "" {
			ct[1].filename = d.ConductivityTable
			PCMa.Condtype = 't'
		}
		if d.MinTempChange != nil {
			// NOTE: C版 blpcm.c は chartable[1] については minTempChng ではなく
			// minTemp を上書きする。意図的とは考えにくいが挙動をそのまま踏襲する。
			ct[0].minTempChng = *d.MinTempChange
			ct[1].minTemp = *d.MinTempChange
		}

		// テーブルの読み込み（見かけの比熱）
		if PCMa.Spctype == 't' {
			TableRead(&PCMa.Chartable[0], b.PCMTables, tableFS, ferr)
		}

		// テーブルの読み込み（熱伝導率）
		if PCMa.Condtype == 't' {
			TableRead(&PCMa.Chartable[1], b.PCMTables, tableFS, ferr)
		}

		// 入力情報のチェック
		if PCMa.Spctype == 'm' {
			var Tin, Bin, bsin, blin, skewin, omegain, ain, bin, cin, din, ein, fin int
			var Qlin, Condlin, Condsin, Crolin, Crosin, Tlin, Tsin, Tpin int

			Tin = dparaminit(PCMa.PCMp.T)
			Bin = dparaminit(PCMa.PCMp.B)
			bsin = dparaminit(PCMa.PCMp.bs)
			blin = dparaminit(PCMa.PCMp.bl)
			skewin = dparaminit(PCMa.PCMp.skew)
			omegain = dparaminit(PCMa.PCMp.omega)
			ain = dparaminit(PCMa.PCMp.a)
			bin = dparaminit(PCMa.PCMp.b)
			cin = dparaminit(PCMa.PCMp.c)
			din = dparaminit(PCMa.PCMp.d)
			ein = dparaminit(PCMa.PCMp.e)
			fin = dparaminit(PCMa.PCMp.f)
			Qlin = dparaminit(PCMa.Ql)
			Condlin = dparaminit(PCMa.Condl)
			Condsin = dparaminit(PCMa.Conds)
			Crolin = dparaminit(PCMa.Crol)
			Crosin = dparaminit(PCMa.Cros)
			Tlin = dparaminit(PCMa.Tl)
			Tsin = dparaminit(PCMa.Ts)
			Tpin = dparaminit(PCMa.Tp)

			// 必須入力項目のチェック(C版は値を表示して、FNAN(-999)のまま計算を続ける)
			if Condlin+Condsin+Crolin+Crosin+Tlin+Tsin != 0 {
				inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("name=%s Condl=%f Conds=%f Crol=%f Cros=%f Tl=%f Ts=%f (Condl Conds Crol Cros Tl Ts は必須です。-999 は未入力)",
					PCMa.Name, PCMa.Condl, PCMa.Conds, PCMa.Crol, PCMa.Cros, PCMa.Tl, PCMa.Ts), 1)
			}

			// モデルごとに入力値をチェックする
			missing := false
			var vals string
			switch PCMa.Ctype {
			case 1, 2:
				missing = Qlin+Tsin+Tlin != 0
				vals = fmt.Sprintf("Ql=%f Ts=%f Tl=%f", PCMa.Ql, PCMa.Ts, PCMa.Tl)
			case 3:
				missing = Qlin+Tpin+Tin+Bin != 0
				vals = fmt.Sprintf("Ql=%f Tp=%f T=%f B=%f", PCMa.Ql, PCMa.Tp, PCMa.PCMp.T, PCMa.PCMp.B)
			case 4:
				missing = Tpin+ain+bin != 0
				vals = fmt.Sprintf("Tp=%f a=%f b=%f", PCMa.Tp, PCMa.PCMp.a, PCMa.PCMp.b)
			case 5:
				missing = Tpin+bsin+blin+ain != 0
				vals = fmt.Sprintf("Tp=%f bs=%f bl=%f a=%f", PCMa.Tp, PCMa.PCMp.bs, PCMa.PCMp.bl, PCMa.PCMp.a)
			case 6:
				missing = Qlin+Tpin+skewin+omegain != 0
				vals = fmt.Sprintf("Ql=%f Tp=%f skew=%f omega=%f", PCMa.Ql, PCMa.Tp, PCMa.PCMp.skew, PCMa.PCMp.omega)
			case 7:
				missing = ain+bin+cin+din+ein+fin != 0
				vals = fmt.Sprintf("a=%f b=%f c=%f d=%f e=%f f=%f", PCMa.PCMp.a, PCMa.PCMp.b, PCMa.PCMp.c, PCMa.PCMp.d, PCMa.PCMp.e, PCMa.PCMp.f)
			}
			if missing {
				inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("name=%s Ctype=%d %s (このモデルで必須の値が未入力です。-999 は未入力)", PCMa.Name, PCMa.Ctype, vals), 1)
			}
		}

		list = append(list, PCMa)
	}

	*pcm = list
}

// assignPCMParam は DTO の Optional な数値を PCMPARAM のフィールドへ写す。
// nil(未指定)のときは番兵値 FNAN のままにする。
func assignPCMParam(dst *float64, src *float64) {
	if src != nil {
		*dst = *src
	}
}

// pcmTableDir は「ディレクトリ dir を起点に PCM の物性値テーブルを読む fs.FS」。
//
// 旧実装の `filepath.Join(filepath.Dir(dsn), <テーブル名>)` をそのまま
// 再現するため、`fs.ValidPath` で弾かずに os.Open へそのまま渡す
// (絶対パスや ".." を含む名前が書かれた入力の挙動を変えないため)。
// プログラマティック経路では os.DirFS や fstest.MapFS など任意の fs.FS を
// buildPCM に渡せる。
type pcmTableDir string

func (d pcmTableDir) Open(name string) (fs.File, error) {
	return os.Open(filepath.Join(string(d), name))
}

// TableRead はPCMの物性値テーブルを読み込んで CHARTABLE を組み立てる。
//
// テーブルの実体は次の順で解決する。
//
//  1. tables (DTO 内蔵のカタログ) の中で Name が ct.filename と一致するもの
//  2. tableFS 上の ct.filename というパス
//
// tableFS が nil で 1. にも無ければ「見つからない」として警告のみを出す。
//
// C版 blpcm.c の TableRead に対応するが、C版が
// 「1回目=行数を数える / 2回目=値を読む」の2パスのために同じファイルを
// 2回開いていたのに対し、こちらは全文を1回読んで DTO(行のスライス)にしてから
// 組み立てるため、開くのは1回で済む(行数は len(rows) で分かる)。
func TableRead(ct *CHARTABLE, tables []PCMTable, tableFS fs.FS, ferr msgOut) {
	if ct.filename == "" {
		return
	}

	rows, ok := findPCMTable(tables, ct.filename)
	if !ok {
		// テーブルが無い(C版はメッセージを出して、テーブルの無いまま計算を続ける)
		if tableFS == nil {
			inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("xxxx file not found %s xxxx", ct.filename), 1)
		}

		data, err := fs.ReadFile(tableFS, ct.filename)
		if err != nil {
			inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("xxxx file not found %s xxxx", pcmTableErrPath(err, ct.filename)), 1)
		}
		var bad string
		rows, bad = parsePCMTable(string(data))
		if bad != "" {
			// C版・旧 Go 版は数値として読めないところで黙って打ち切る
			inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("%s: %q が数値ではありません(1行に <温度> <特性値> を書きます)", ct.filename, bad), 1)
		}
	}

	buildPCMChartable(ct, rows, ferr)
}

// findPCMTable は DTO 内蔵のテーブルカタログから name のテーブルを探す。
func findPCMTable(tables []PCMTable, name string) ([]PCMTableRow, bool) {
	for i := range tables {
		if tables[i].Name == name {
			return tables[i].Rows, true
		}
	}
	return nil, false
}

// pcmTableErrPath は「ファイルが見つからない」メッセージに出すパスを返す。
// fs.FS が *fs.PathError を返した場合はその Path(pcmTableDir なら
// 起点ディレクトリを結合した完全なパス)を使う。
func pcmTableErrPath(err error, name string) string {
	var pe *fs.PathError
	if errors.As(err, &pe) && pe.Path != "" {
		return pe.Path
	}
	return name
}

// parsePCMTable は物性値テーブル(テキスト)の内容を解釈して DTO を返す。
//
// 1行が `<温度> <特性値>` で、空白区切りの数値の対を順に読む。
// 数値として読めない語があれば、その語を bad に返す(C版・旧 Go 版の fscanf ループは
// そこで黙って打ち切っていた)。語の数が奇数(最後の対が欠けている)ときも最後の語を返す。
func parsePCMTable(content string) (rows []PCMTableRow, bad string) {
	fields := strings.Fields(content)

	rows = make([]PCMTableRow, 0, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		T, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return rows, fields[i]
		}
		if i+1 >= len(fields) {
			return rows, fields[i]
		}
		v, err := strconv.ParseFloat(fields[i+1], 64)
		if err != nil {
			return rows, fields[i+1]
		}
		rows = append(rows, PCMTableRow{Temp: T, Value: v})
	}

	return rows, ""
}

// buildPCMChartable はテーブルの行(DTO)から内部モデル CHARTABLE を組み立てる。
//
// 見かけの比熱テーブル(tabletype=='h')の場合は温度で累積積分して
// エンタルピーに変換し、あわせて上下限温度と、その外側で使う線形外挿式を作る。
func buildPCMChartable(ct *CHARTABLE, rows []PCMTableRow, ferr msgOut) {
	ct.T = make([]float64, len(rows))
	ct.Chara = make([]float64, len(rows))

	var st, tt int
	var spheat, prevheat, prevTemp float64
	prevheat = 0.0
	prevTemp = FNAN
	spheat = 0.0

	for i, row := range rows {
		ct.T[i] = row.Temp

		// テーブルの下限温度
		if st == 0 {
			ct.minTemp = row.Temp
			prevTemp = row.Temp
			st = 1
		}
		// 昇順に並んでいないときのエラー(C版は表示して計算を続ける)
		if row.Temp <= prevTemp && tt == 1 {
			inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("%s i=%d 温度データが昇順に並んでいません T=%f preT=%f", ct.filename, i, row.Temp, prevTemp), 1)
		}

		ct.Chara[i] = row.Value
		// 見かけの比熱の場合
		if ct.tabletype == 'h' {
			// spheat は **前の行** の見かけの比熱(C版 blpcm.c は
			// `spheat = dblTemp;` をループ本体の最後に置いており、
			// 区間 [T[i-1], T[i]] を左端の比熱で積分する)。
			ct.Chara[i] = prevheat + spheat*(row.Temp-prevTemp)
		}
		prevheat = ct.Chara[i]
		prevTemp = row.Temp
		spheat = row.Value
		// テーブルの上限温度
		ct.maxTemp = row.Temp
		ct.itablerow++
		tt = 1
	}

	// 上下限温度範囲以外の線形回帰式を作成
	if ct.itablerow < 2 {
		// 外挿式を作れない(C版は配列の範囲外を読む)
		inputErrorExit(ferr, "<PCMdata>", fmt.Sprintf("%s テーブルの行が %d 行しかありません(2行以上必要です)", ct.filename, ct.itablerow), 1)
	}

	// 下限以下
	ct.lowA = (ct.Chara[1] - ct.Chara[0]) / (ct.T[1] - ct.T[0])
	ct.lowB = ct.Chara[0] - ct.lowA*ct.T[0]
	// 上限以上
	ct.upA = (ct.Chara[ct.itablerow-1] - ct.Chara[ct.itablerow-2]) / (ct.T[ct.itablerow-1] - ct.T[ct.itablerow-2])
	ct.upB = ct.Chara[ct.itablerow-1] - ct.upA*ct.T[ct.itablerow-1]
}

// 初期化されているかをチェックする
func dparaminit(A float64) int {
	if mathAbs(A-(FNAN)) < 1e-5 {
		return 1
	} else {
		return 0
	}
}

func PCMcount(fi *EeTokens) int {
	N := 0
	add := fi.GetPos()

	for fi.IsEnd() == false {
		s := fi.GetToken()
		if strings.HasPrefix(s, "*") {
			break
		}
		if strings.HasPrefix(s, ";") {
			N++
		}
	}

	fi.RestorePos(add)
	return N
}

// 固相、液相物性値と潜熱量からPCM温度の物性値を計算する（比熱、熱伝導率共通）
// 熱伝導率の計算時はQl=0とする
func FNPCMState(Ctype int, Ss, Sl, Ql, Ts, Tl, Tp, T float64, PCMp *PCMPARAM) float64 {
	var Qse, Qla, Tls float64

	Tls = Tl - Ts
	// 顕熱分の補間
	if T > Ts && T < Tl {
		Qse = Ss + (Sl-Ss)/Tls*(T-Ts)
	} else if T <= Ts {
		Qse = Ss
	} else {
		Qse = Sl
	}

	// 潜熱分の補間
	Qla = 0.0

	// NOTE: C版にはここにQl = 0.0がないので削除
	// Qlを0にすると潜熱計算が無効化されてしまうバグだった

	// 熱伝導率計算の場合は潜熱ゼロ
	switch Ctype {
	case 0:
		Qla = 0.0
	case 1: // 潜熱変化域潜熱比熱一定
		if T > Ts && T < Tl {
			Qla = Ql / (Tl - Ts)
		}
	case 2: // 二等辺三角形
		if T > Ts && T < Tl {
			if T < (Tl+Ts)/2.0 {
				Qla = 4.0 * Ql / (Tls * Tls) * (T - Ts)
			} else {
				Qla = 4.0 * Ql / (Tls * Tls) * (Tl - T)
			}
		}
	case 3: // 双曲線関数
		Temp := mathCosh((2.0 * PCMp.B / PCMp.T) * (T - Tp))
		Qla = 0.5 * Ql * (2.0 * PCMp.B / PCMp.T) / (Temp * Temp)
	case 4: // ガウス関数（対象）
		Temp := (T - Tp) / PCMp.b
		Qla = PCMp.a * mathExp(-0.5*Temp*Temp)
	case 5: // ガウス関数（非対称）
		Temp := (T - Tp) / PCMp.B
		if T <= Tp {
			Temp = PCMp.bs
		} else {
			Temp = PCMp.bl
		}
		Qla = PCMp.a * mathExp(-((T-Tp)/Temp)*((T-Tp)/Temp))
	case 6: // 誤差関数歪度
		//Temp := mathExp(-(T - Tp) * (T - Tp) / ((2.0 * PCMp.omega) * PCMp.omega))
		Qla = Ql / mathSqrt(2.0*PI) * mathExp(-(T-Tp)*(T-Tp)/((2.0*PCMp.omega)*PCMp.omega)) * (1.0 + mathErf(PCMp.skew*(T-Tp)/(mathSqrt(2.0)*PCMp.omega)))
	case 7: // 有理関数
		if T < 0 {
			Qla = 0.0
		} else {
			Qla = mathPow(T, PCMp.f) * (PCMp.a*T*T + PCMp.b*T + PCMp.c) / (PCMp.d*T*T + PCMp.e*T + 1.0)
		}
	}

	return (Qse + Qla)
}

/* ------------------------------------------------------ */

// PCMの状態値計算（家具用）

//
// cancel は ctx による中断の確認(cancel.go。Go 独自の引数)。DivTemp が巨大な入力では
// 1回の呼び出しが長いので、温度分割のループの一定回数ごとに確認する。nil なら確認しない。
func FNPCMStatefun(Ctype int, Ss, Sl, Ql, Ts, Tl, Tp, oldT, T float64, DivTemp int, PCMp *PCMPARAM, cancel *cancelPoll) float64 {
	var dblTemp, dTemp, TPCM, Qld, Qllst float64
	dTemp = (T - oldT) / float64(DivTemp)

	Qllst = 0.0
	// 前時刻からの温度変化が小さい場合は時間積分はしない
	if mathAbs(T-oldT) < 1e-4 {
		Qllst = FNPCMState(Ctype, Ss, Sl, Ql, Ts, Tl, Tp, (T+oldT)*0.5, PCMp)
	} else {
		// 見かけの比熱の時間積分
		for i := 0; i < DivTemp+1; i++ {
			if cancel != nil && i&cancelTickMask == 0 {
				cancel.check()
			}
			TPCM = oldT + dTemp*float64(i)
			Qld = FNPCMState(Ctype, Ss, Sl, Ql, Ts, Tl, Tp, TPCM, PCMp)
			dblTemp += Qld
		}

		Qllst = dblTemp / float64(DivTemp+1)
	}

	return Qllst
}

// PCMの温度から見かけの比熱を求める（テーブル形式）
// Told:前時刻のPCM温度、T:暫定現在時刻PCM温度
// cancel は ctx による中断の確認(FNPCMStatefun と同じ。Go 独自の引数)。
func FNPCMstate_table(ct *CHARTABLE, Told, T float64, Ndiv int, cancel *cancelPoll) float64 {
	var oldEn, En, Chara float64

	// 前時刻と暫定現在時刻のPCM温度が同温の場合
	if mathAbs(T-Told) < ct.minTempChng {
		Tave := 0.5 * (T + Told)
		// 見かけの比熱の計算
		if ct.PCMchar == 'E' {
			oldEn = FNPCMenthalpy_table_lib(ct, Tave-0.5*ct.minTempChng)
			En = FNPCMenthalpy_table_lib(ct, Tave+0.5*ct.minTempChng)
			// 見かけの比熱の計算
			Chara = (En - oldEn) / ct.minTempChng
		} else {
			// 熱伝導率の計算
			Chara = FNPCMenthalpy_table_lib(ct, Tave)
		}
	} else {
		if ct.PCMchar == 'E' {
			oldEn = FNPCMenthalpy_table_lib(ct, Told)
			En = FNPCMenthalpy_table_lib(ct, T)
			// 見かけの比熱の計算
			Chara = (En - oldEn) / (T - Told)
		} else {
			// 熱伝導率の計算
			var dblTemp, Tpcm, dTemp float64
			dblTemp = 0.0
			dTemp = (T - Told) / float64(Ndiv)
			// ToldからTまでを積分する
			for i := 0; i < Ndiv; i++ {
				if cancel != nil && i&cancelTickMask == 0 {
					cancel.check()
				}
				Tpcm = Told + dTemp*float64(i)
				dblTemp += FNPCMenthalpy_table_lib(ct, Tpcm)
			}
			Chara = dblTemp / float64(Ndiv+1)
		}
	}

	return Chara
}

func FNPCMenthalpy_table_lib(ct *CHARTABLE, T float64) float64 {
	var retVal float64

	if T < ct.minTemp {
		// テーブルの最低温度よりPCM温度が低い場合は端部の特性値を線形で外挿
		retVal = ct.lowA*T + ct.lowB
	} else if T > ct.maxTemp {
		//テーブルの最高温度よりPCM温度が高い場合は端部の特性値を線形で外挿
		retVal = ct.upA*T + ct.upB
	} else {
		// C言語版と同じロジック: 最後に見つかった点を使用
		var prevTpcm, Tpcm, enthalpy, preventhalpy *float64

		for i := 0; i < ct.itablerow; i++ {
			Tpcm = &ct.T[i]
			enthalpy = &ct.Chara[i]

			if *Tpcm > T {
				break
			}
			prevTpcm = Tpcm
			preventhalpy = enthalpy
		}

		// 線形補間
		if prevTpcm != nil && preventhalpy != nil && Tpcm != nil && enthalpy != nil {
			retVal = *preventhalpy + (*enthalpy-*preventhalpy)*(T-*prevTpcm)/(*Tpcm-*prevTpcm)
		} else {
			// エラーケース: 最初のデータポイントを返す
			retVal = ct.Chara[0]
		}
	}

	return retVal
}
