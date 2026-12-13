package eeslism

/*
InputDocument は入力ファイルのうち「モデル」を記述するセクションを全て DTO にしたもの。

Eeinput は次の3段で動く(doc/library_api_design.md「建物モデル Building」参照)。

	parseInputDocument : テキスト → InputDocument(カタログの読み込みを含む)
	applyInputDocument : InputDocument → 実行条件(GDAT/TITLE/WEEK・曜日表)を Simc / Wd に適用
	buildModel         : InputDocument → Model

C 版 eeinput_s.c は1つのループの中でセクションごとに「読む→構築する」を交互に行うが、
Go 版はパースを全セクション分先に済ませてから、入力に現れた順に構築する。

実行条件(GDAT = RunOptions、TITLE、曜日設定 WEEK/dayweek.efl)はモデルではなく
SIMCONTL の設定で、applyInputDocument が InputDocument だけから適用する(Building 経路の
Run はパースを通らずにここから始まる)。パース段が Simc に対して行うのは診断出力の準備だけで、
GDAT を読んだ時点でログファイル(Simc.Ferr)を作る(後続セクションのパース時の診断メッセージが
ログに入るため。後回しにすると診断の出力先が変わる)。
*/
type InputDocument struct {
	Schtb *SchtbInput // SCHTB(Eespre が切り出したスケジュール表)
	Schnm *SchnmInput // SCHNM(Eespre が切り出した季節・曜日の組み合わせ)

	// Week は WEEK(曜日の起算日)。nil なら dayweek.efl の既定。
	// 曜日表 Simc.Daywk へは applyInputDocument が適用する。
	Week *WeekInput

	// dayweek はパース段が読んだ曜日設定カタログ dayweek.efl。nil なら
	// applyInputDocument がカタログ(efl_path)から読む(Building 経路)。
	dayweek *DayweekTable

	// srcPos は DTO の要素(セクション・各要素のポインタ)→ 元の入力テキストの行番号
	// (ParseBuilding だけが記録する。CLI の経路・JSON・lower で作った文書では nil)。
	// DTO の型には位置を持たせず、この並行する表に持つ(JSON に出さず、DTO の比較に影響しない)。
	// lift が Building の位置表に写す(building_pos.go)。
	srcPos posTable

	// building はこの文書を lower した元の Building(Run・viaBuilding)。nil でなければ buildModel は
	// 移行済みのセクション(builtFromBuilding)をこの Building から構築し、そのセクションの DTO は
	// 読まない(building_build.go)。nil ならセクションごとに DTO を lift して構築する。
	building *Building

	// Sections は本体のセクション。構築はこの順に行う。
	// 室(ROOM)→換気(VENT)のように後のセクションが前のセクションで構築された
	// モデルを名前で参照するため、C 版と同じく入力に現れた順を保つ。
	Sections []InputSection
}

// InputSection は本体の1セクション分の DTO。Name に応じて対応する1つのフィールドだけが使われる。
type InputSection struct {
	Name string // セクション名(入力ファイルの表記。RAICH と VENT は同じ Vent を使う)

	Title string      // TITLE(applyInputDocument が Simc.Title に適用する)
	Gdat  *RunOptions // GDAT(applyInputDocument が Simc 等に適用する)

	Exsrf  *ExsrfInput
	Sunbrk *SunbrkInput
	PCM    *PCMInput

	Wall        *WallInput
	WallCatalog []WallMaterial // WALL が参照する部材カタログ(wbmlist.efl または Simc.Fbmlist)

	Window *WindowInput
	Room   *RoomInput
	Vent   *VentInput // RAICH / VENT
	Resi   *ResiInput
	Appl   *ApplInput
	Vcfile *VcfileInput

	Eqcat          *EqcatInput
	RefCompressors []RefCompressorSpec // EQPCAT が参照する圧縮機特性カタログ(reflist.efl)
	PumpFanCurves  []PumpFanCurveSpec  // EQPCAT が参照するポンプ・ファン特性カタログ(pumpfanlst.efl)

	Compnt *CompntInput
	Path   *PathInput
	Contl  *ContlInput

	Divid    *DividInput
	Coordnt  []*CoordntInput // COORDNT(BDP ブロックごと)
	Obs      *ObsInput
	Tree     *TreeInput
	Polygon  *PolygonInput
	Shdschtb *ShdschtbInput

	// src はパース段が記録したセクション本体の原文トークン列(セクション名の直後から終端の `*` まで。
	// "\n" は改行)。Building が表さないセクション(Raw)だけに入れ、Building.Format が書き戻す。
	// JSON には出さない。nil なら原文なし(JSON・プログラムから作った Raw)。
	src rawSource

	// gdatApplied は applyInputDocument が GDAT を適用した結果。構築段は室の初期温度と
	// 出力指定(wdpri/pmvpri)を、C 版と同じくこのセクションの位置で反映する。
	gdatApplied GdatResult
}
