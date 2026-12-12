package eeslism

/*
InputDocument は入力ファイルのうち「モデル」を記述するセクションを全て DTO にしたもの。

Eeinput は次の2段で動く(doc/library_api_design.md「Run(model) 入口」参照)。

	parseInputDocument : テキスト → InputDocument(+ 実行条件 GDAT/TITLE/WEEK の Simc への適用)
	buildModel         : InputDocument → Model

C 版 eeinput_s.c は1つのループの中でセクションごとに「読む→構築する」を交互に行うが、
Go 版はパースを全セクション分先に済ませてから、入力に現れた順に構築する。

実行条件(GDAT = RunOptions、TITLE、曜日設定 WEEK/dayweek.efl)はモデルではなく
SIMCONTL の設定なので、パース段で読んだ時点で Simc に適用する。とくに GDAT は
ログファイル(Simc.Ferr)と Simc.Debug を決め、後続セクションのパース時の診断出力に
効くため、読んだ時点で適用する必要がある(後回しにすると診断の出力先が変わる)。
*/
type InputDocument struct {
	Schtb *SchtbInput // SCHTB(Eespre が切り出したスケジュール表)
	Schnm *SchnmInput // SCHNM(Eespre が切り出した季節・曜日の組み合わせ)

	// Week は WEEK(曜日の起算日)。nil なら dayweek.efl の既定。
	// 曜日表 Simc.Daywk へはパース段で適用済みで、buildModel は使わない
	// (Building が WEEK を保持し lower で戻すために持つ)。
	Week *WeekInput

	// Sections は本体のセクション。構築はこの順に行う。
	// 室(ROOM)→換気(VENT)のように後のセクションが前のセクションで構築された
	// モデルを名前で参照するため、C 版と同じく入力に現れた順を保つ。
	Sections []InputSection
}

// InputSection は本体の1セクション分の DTO。Name に応じて対応する1つのフィールドだけが使われる。
type InputSection struct {
	Name string // セクション名(入力ファイルの表記。RAICH と VENT は同じ Vent を使う)

	Title string      // TITLE(パース段で Simc.Title に適用済み)
	Gdat  *RunOptions // GDAT(パース段で Simc 等に適用済み)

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

	// gdatApplied はパース段で GDAT を適用した結果。構築段は室の初期温度と
	// 出力指定(wdpri/pmvpri)を、C 版と同じくこのセクションの位置で反映する。
	gdatApplied GdatResult
}
