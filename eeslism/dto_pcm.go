/*
dto_pcm.go (PCM セクションの DTO)

PCM セクション(潜熱蓄熱材リスト)の入力を、テキスト形式に依存しない Go の値として
表現します。書式仕様は format/PCM.md を参照。

	PCM
	    SBPCM   Ql=200000000 Condl=0.1 Conds=0.1 Crol=1000000 Cros=1000000
	            Ts=20.0 Tl=25.0 Tp=22.5 Ctype=2
	            -pcmnode -iterate DivTemp=1000 nWeight=0.1 IterateJudge=0.01 ;
	    PCMtest spcheattable=pcm_spc_table.txt table=e Condl=0.25 Conds=0.25 ;
	*

対応する内部モデルは PCM / CHARTABLE / PCMPARAM (build.go)。
変換は buildPCM (blpcm.go) が行う。

# 物性値テーブルの与え方(ファイル依存の切り離し)

`spcheattable=` / `conducttable=` は、テキスト書式では**ファイル名**で
温度-特性値テーブルを参照します。DTO はこれを「テーブル名」として持ち、
実体の解決は buildPCM が行います(「DTO は名前を持ち、build 側で名前解決する」
という規範どおり。WALL の材料カタログと同じ扱い)。

テーブルの実体は 2 通りの渡し方ができ、どちらも同じテーブルとして扱われます。

  - `PCMInput.Tables`(DTO 内蔵のテーブルカタログ) …… 温度と特性値の配列を
    Go の値として直接与える。**ファイルシステムに一切触れない**。
  - `buildPCM` の引数 `tableFS fs.FS` …… 名前をパスとして解決して読む。
    テキスト経路では入力ファイルのあるディレクトリを指す fs.FS が渡される。

同名なら `PCMInput.Tables` が優先されます。`tableFS` に nil を渡せば
ファイルシステムを一切使わずに PCM を構築できます(`buildPCM(in, nil, ...)`)。
テーブルファイルの内容(テキスト)から DTO を作るには parsePCMTable を使います。

# 未指定の表現

数値項目はすべて `*float64` / `*int`(nil=未指定)です。
PCM の内部モデルは「未入力」を番兵値 FNAN(-999) で表し、
`dparaminit` がそれを検出して入力チェックの警告を出すという C 版由来の
作りになっているため、**番兵値の代入は buildPCM の仕事**にしてあります。
DTO 側は nil で「書かれていない」ことを素直に表します。

型は将来の公開 API を見据えて exported だが、まだ流動的である(dto.go の注意書き参照)。
*/
package eeslism

// PCMInput は PCM セクション(潜熱蓄熱材リスト)全体の入力を表す DTO。
//
// 内部モデルは `[]*PCM` と、収束計算フラグ `Rmvls.Pcmiterate`。
type PCMInput struct {
	// Tables は DTO に内蔵する物性値テーブルのカタログ。省略可
	// (通常のテキスト経路では空で、テーブルはファイルから読まれる)。
	//
	// `PCMDef.SpecificHeatTable` / `PCMDef.ConductivityTable` の名前と
	// `PCMTable.Name` を突き合わせて解決される。buildPCM の引数 `tableFS`
	// より**優先**される(同じ名前があれば Tables 側が使われる)。
	//
	// 内部フィールド: PCM.Chartable[0] / PCM.Chartable[1] の T / Chara
	Tables []PCMTable `json:"tables,omitempty"`

	// PCMs は潜熱蓄熱材の定義。記述順がそのまま `Rmvls.PCM` の順序になる。
	//
	// 内部フィールド: Rmvls.PCM
	PCMs []PCMDef `json:"pcms,omitempty"`
}

// PCMTable は物性値テーブル1つ分(温度と特性値の対の列)を表す DTO。
//
// テキスト経路では `spcheattable=<filename>` / `conducttable=<filename>` が
// 指すファイルの内容(1行が `<温度> <特性値>`)に対応する。
// 内部モデル CHARTABLE の T / Chara に対応するが、CHARTABLE は上下限温度や
// 外挿用の回帰係数といった**派生量**も持つため、DTO には入力そのものだけを置く。
type PCMTable struct {
	// Name はテーブル名。`spcheattable=` / `conducttable=` に書かれた
	// 文字列(テキスト経路ではファイル名)と突き合わせるキー。
	//
	// 内部フィールド: CHARTABLE.filename
	Name string `json:"name"`

	// Rows は温度の昇順に並べた行。2 行以上必要(上下限外の線形外挿式を
	// 作るため)。
	Rows []PCMTableRow `json:"rows,omitempty"`
}

// PCMTableRow は物性値テーブルの1行。
type PCMTableRow struct {
	// Temp は PCM 温度 [℃]。
	//
	// 内部フィールド: CHARTABLE.T[i]
	Temp float64 `json:"temp"`

	// Value は特性値。テーブルの種別によって意味が変わる。
	//
	//   - エンタルピーテーブル(`table=e`) …… エンタルピー [J/m3]
	//   - 見かけの比熱テーブル(`table=h`) …… 見かけの比熱 [J/m3K]
	//     (buildPCM が温度で累積積分してエンタルピーに変換する)
	//   - 熱伝導率テーブル(`conducttable=`) …… 熱伝導率 [W/mK]
	//
	// 内部フィールド: CHARTABLE.Chara[i](`table=h` のときは積分後の値)
	Value float64 `json:"value"`
}

// PCMDef は PCM の1論理行、すなわち潜熱蓄熱材1つの定義を表す DTO。
//
// 内部モデル PCM に対応する。
// 数値項目はすべて `*float64` / `*int`(nil=未指定)で、既定値および
// 未入力を表す番兵値 FNAN の適用は buildPCM が行う。
type PCMDef struct {
	// Name は PCM 名称。WALL の層が `<code>(<pcmname>_<rate>)` で参照する名前。
	//
	// 内部フィールド: PCM.Name
	Name string `json:"name"`

	// ------------------------------------------------------------------
	// 物性値
	// ------------------------------------------------------------------

	// Ql は `Ql=<ql>` 潜熱量 [J/m3]。
	//
	// 内部フィールド: PCM.Ql
	Ql *float64 `json:"ql,omitempty"`

	// Condl は `Condl=<condl>` 液相の熱伝導率 [W/(m·K)]。
	//
	// 内部フィールド: PCM.Condl
	Condl *float64 `json:"condl,omitempty"`

	// Conds は `Conds=<conds>` 固相の熱伝導率 [W/(m·K)]。
	//
	// 内部フィールド: PCM.Conds
	Conds *float64 `json:"conds,omitempty"`

	// Crol は `Crol=<crol>` 液相の容積比熱 [J/(m3·K)]。
	//
	// 内部フィールド: PCM.Crol
	Crol *float64 `json:"crol,omitempty"`

	// Cros は `Cros=<cros>` 固相の容積比熱 [J/(m3·K)]。
	//
	// 内部フィールド: PCM.Cros
	Cros *float64 `json:"cros,omitempty"`

	// Ts は `Ts=<ts>` 固体から融解が始まる温度 [℃]。
	//
	// 内部フィールド: PCM.Ts
	Ts *float64 `json:"ts,omitempty"`

	// Tl は `Tl=<tl>` 液体から凝固が始まる温度 [℃]。
	//
	// 内部フィールド: PCM.Tl
	Tl *float64 `json:"tl,omitempty"`

	// Tp は `Tp=<tp>` 見かけの比熱のピーク温度 [℃]。
	//
	// 内部フィールド: PCM.Tp
	Tp *float64 `json:"tp,omitempty"`

	// ------------------------------------------------------------------
	// 見かけの比熱モデル
	// ------------------------------------------------------------------

	// Ctype は `Ctype=<ctype>` 見かけの比熱の特性曲線番号。nil なら 2(二等辺三角形)。
	// 1..7 の意味は format/PCM.md および FNPCMState を参照。
	//
	// 内部フィールド: PCM.Ctype
	Ctype *int `json:"ctype,omitempty"`

	// DivTemp は `DivTemp=<divtemp>` 比熱数値積分時の温度分割数。nil なら 1。
	//
	// 内部フィールド: PCM.DivTemp
	DivTemp *int `json:"divTemp,omitempty"`

	// Params は見かけの比熱の数学モデル用パラメータ。使わないなら nil。
	//
	// 内部フィールド: PCM.PCMp
	Params *PCMParams `json:"params,omitempty"`

	// ------------------------------------------------------------------
	// 物性値テーブル(名前で参照する。実体は PCMInput.Tables か tableFS)
	// ------------------------------------------------------------------

	// SpecificHeatTable は `spcheattable=<name>` 見かけの比熱(またはエンタルピー)
	// テーブルの名前。空でなければ PCM.Spctype が 't'(テーブル形式)になる。
	//
	// 内部フィールド: PCM.Chartable[0].filename / PCM.Spctype
	SpecificHeatTable string `json:"specificHeatTable,omitempty"`

	// TableType は `table=<e|h>` SpecificHeatTable の種別。
	// "e"(エンタルピー、既定) / "h"(見かけの比熱)。空なら "e"。
	//
	// "h" のときは buildPCM が温度で累積積分してエンタルピーに変換する。
	//
	// 内部フィールド: PCM.Chartable[0].tabletype
	TableType string `json:"tableType,omitempty"`

	// ConductivityTable は `conducttable=<name>` 熱伝導率テーブルの名前。
	// 空でなければ PCM.Condtype が 't'(テーブル形式)になる。
	//
	// 内部フィールド: PCM.Chartable[1].filename / PCM.Condtype
	ConductivityTable string `json:"conductivityTable,omitempty"`

	// MinTempChange は `minTempChange=<v>` 最低温度変動幅 [℃]。nil なら 0.5。
	// 前時刻からの温度変化がこれ以下の場合はこの幅で特性値を計算する。
	//
	// 内部フィールド: PCM.Chartable[0].minTempChng
	// (C 版はここで Chartable[1] については minTempChng ではなく minTemp を
	// 上書きする。buildPCM はその挙動をそのまま再現している)
	MinTempChange *float64 `json:"minTempChange,omitempty"`

	// ------------------------------------------------------------------
	// 収束計算
	// ------------------------------------------------------------------

	// Iterate は `-iterate` PCM 状態値を収束計算させるかどうか。
	// 1 つでも true の PCM があれば `Rmvls.Pcmiterate` が 'y' になる。
	//
	// 内部フィールド: PCM.Iterate
	Iterate bool `json:"iterate,omitempty"`

	// PCMNode は `-pcmnode` PCM 温度を節点温度で代表するかどうか。
	// false(既定)なら両側の節点温度の平均で計算する。
	//
	// 内部フィールド: PCM.AveTemp('y'=平均、'n'=節点)
	PCMNode bool `json:"pcmnode,omitempty"`

	// NWeight は `nWeight=<v>` 収束計算時の現在ステップ温度の重み係数。nil なら 0.5。
	//
	// 注意: 書式仕様書(format/PCM.md)には長らく `nWieght` と綴り誤りが
	// あったが、C 版 blpcm.c は `strncmp(s,"nWeight",7)` であり正しくは `nWeight`。
	//
	// 内部フィールド: PCM.NWeight
	NWeight *float64 `json:"nWeight,omitempty"`

	// IterateJudge は `IterateJudge=<v>` 収束判定条件(前ステップの見かけの比熱に
	// 対する比)。nil なら 0.05。
	//
	// 内部フィールド: PCM.IterateJudge
	IterateJudge *float64 `json:"iterateJudge,omitempty"`
}

// PCMParams は見かけの比熱の数学モデル用パラメータ(`Ctype` 3〜7 で使う)。
//
// 内部モデル PCMPARAM に対応する。テキストのキーは 1〜5 文字の記号で、
// 大文字 `B` `T` と小文字 `b` は別のパラメータである。Go の識別子では
// 大文字小文字だけの差にできないため、大文字キーは `Cap` 接頭辞で表し、
// JSON タグにテキストどおりのキーを置いている。
type PCMParams struct {
	// A は `a=<a>`。ガウス関数の振幅(Ctype=4,5)、有理関数の係数(Ctype=7)。
	//
	// 内部フィールド: PCMPARAM.a
	A *float64 `json:"a,omitempty"`

	// B は **小文字の** `b=<b>`。ガウス関数の標準偏差(Ctype=4)、
	// 有理関数の係数(Ctype=7)。
	//
	// 内部フィールド: PCMPARAM.b
	B *float64 `json:"b,omitempty"`

	// C は `c=<c>` 有理関数の係数(Ctype=7)。
	//
	// 内部フィールド: PCMPARAM.c
	C *float64 `json:"c,omitempty"`

	// D は `d=<d>` 有理関数の係数(Ctype=7)。
	//
	// 内部フィールド: PCMPARAM.d
	D *float64 `json:"d,omitempty"`

	// E は `e=<e>` 有理関数の係数(Ctype=7)。
	//
	// 内部フィールド: PCMPARAM.e
	E *float64 `json:"e,omitempty"`

	// F は `f=<f>` 有理関数の指数(Ctype=7)。
	//
	// 内部フィールド: PCMPARAM.f
	F *float64 `json:"f,omitempty"`

	// CapB は **大文字の** `B=<B>`。双曲線関数の形状係数(Ctype=3)。
	//
	// 内部フィールド: PCMPARAM.B
	CapB *float64 `json:"B,omitempty"`

	// CapT は **大文字の** `T=<T>`。双曲線関数の温度パラメータ(Ctype=3)。
	//
	// 内部フィールド: PCMPARAM.T
	CapT *float64 `json:"T,omitempty"`

	// Bs は `bs=<bs>` 非対称ガウス関数の固相側パラメータ(Ctype=5)。
	//
	// 内部フィールド: PCMPARAM.bs
	Bs *float64 `json:"bs,omitempty"`

	// Bl は `bl=<bl>` 非対称ガウス関数の液相側パラメータ(Ctype=5)。
	//
	// 内部フィールド: PCMPARAM.bl
	Bl *float64 `json:"bl,omitempty"`

	// Skew は `skew=<skew>` 誤差関数の歪度(Ctype=6)。
	//
	// 内部フィールド: PCMPARAM.skew
	Skew *float64 `json:"skew,omitempty"`

	// Omega は `omega=<omega>` 誤差関数の分散パラメータ(Ctype=6)。
	//
	// 内部フィールド: PCMPARAM.omega
	Omega *float64 `json:"omega,omitempty"`
}

// ------------------------------------------------------------------
// 手で DTO を組み立てるためのヘルパ
// ------------------------------------------------------------------

// NewPCMTable は温度と特性値の対から物性値テーブルの DTO を作る。
// temps と values の長さは一致していなければならない。
//
// ファイルを介さずにテーブル形式の PCM を定義するために使う。
//
//	in := &PCMInput{
//	    Tables: []PCMTable{NewPCMTable("enthalpy", temps, enthalpies)},
//	    PCMs:   []PCMDef{{Name: "PCMtest", SpecificHeatTable: "enthalpy"}},
//	}
//	buildPCM(in, nil, &pcm, &pcmiterate)   // ファイルシステムに触れない
func NewPCMTable(name string, temps, values []float64) PCMTable {
	if len(temps) != len(values) {
		panic("NewPCMTable: len(temps) != len(values)")
	}
	rows := make([]PCMTableRow, len(temps))
	for i := range temps {
		rows[i] = PCMTableRow{Temp: temps[i], Value: values[i]}
	}
	return PCMTable{Name: name, Rows: rows}
}

// IntPtr は DTO の Optional な整数項目(`*int`)を手で組み立てるためのヘルパ。
// `Ctype: IntPtr(3)` のように使う。
func IntPtr(v int) *int {
	return &v
}
