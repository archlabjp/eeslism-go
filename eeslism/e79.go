// Package eeslism は C言語による Open EESLISM をGo言語に移植したものです。
package eeslism

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"os"
)

/*
Entry (Main Entry Point for Building Energy Simulation)

この関数は、建物のエネルギーシミュレーションのメインエントリポイントであり、
入力データの読み込み、モデルの初期化、時間ステップごとの計算ループ、
および結果の出力といった一連のプロセスを統括します。

建築環境工学的な観点:
- **シミュレーションの全体フロー**: この関数は、
  建物のエネルギーシミュレーションの全体的な流れを定義します。
  - **入力データの処理**: 建物形状、材料特性、設備機器、スケジュール、気象データなど、
    シミュレーションに必要なあらゆる入力データを読み込み、解析します。
  - **モデルの初期化**: 読み込んだデータに基づいて、
    室、壁体、窓、設備機器などの熱的モデルを初期化します。
  - **時間ステップ計算ループ**: シミュレーション期間（年間など）を小さな時間ステップに分割し、
    各時間ステップで以下の計算を繰り返します。
    - 太陽位置と日射量の計算。
    - 外部日射面と壁体内部温度の計算。
    - 室の熱収支計算と熱負荷の算出。
    - 空調システムや熱源設備の運転シミュレーション。
    - 蓄熱槽やPCMの熱的挙動の計算。
    - 室内温湿度環境の評価。
  - **結果の出力**: 各時間ステップや日、月ごとの計算結果をファイルに出力します。
- **日影計算と形態係数**: `LP_COORDNT`, `OP_COORDNT`, `GR_MONTE_CARLO`, `MONTE_CARLO`などの関数を呼び出し、
  建物や周囲の障害物による日影の形状と面積、
  および表面間の形態係数を計算します。
  これは、日射熱取得量や放射熱伝達を正確にモデル化するために不可欠です。
- **収束計算**: `LOOP_MAX`や`VAV_Count_MAX`といったループは、
  非線形な熱的挙動（PCMの相変化、VAVシステムの流量制御など）を持つシステムにおいて、
  計算の収束を確保するために用いられます。
- **デバッグと検証**: `DEBUG`フラグや`Ferr`ファイルへの出力は、
  シミュレーションの途中の計算結果を確認し、
  モデルの妥当性を検証したり、問題の特定を行ったりするために用いられます。

この関数は、建物のエネルギー性能を総合的に評価し、
省エネルギー設計、快適性評価、
および最適な設備システム設計を行うための中心的な役割を果たします。

エラー:
  - C版が exit(code) で終了していた致命的エラー(入力エラー・特異行列・
    ファイルが開けない等)では、メッセージを標準出力(とログ)に出したのち
    計算を打ち切り、終了コードを持つ *ExitError を返す(winerror.go)。
    プロセスは終了しない。errors.As で取り出した Code が C版の終了コードである。
  - それ以外の panic(Go 版のバグや、想定外の入力による範囲外アクセス・nil 参照・
    ゼロ除算等の実行時エラー、パーサの panic)も呼び出し元へは伝えず、計算を打ち切って
    *PanicError を返す(winerror.go)。panic の値・発生箇所・スタックトレースを持ち、
    値が error(runtime.Error 等)なら errors.As / errors.Unwrap で元の値に届く。
    どちらの場合も、それまでに開いたファイルは閉じてから返る。
    CLI のように Go ランタイムの panic 表示のまま終了したい場合は
    EntryWithOptions に EntryOptions.PropagatePanics を指定する。

標準出力・標準エラー:
  - Entry は os.Stdout / os.Stderr に出力する(CLI と同じ)。
    出力先を指定するには EntryWithOptions を使う。
*/
func Entry(InFile string, efl_path string) error {
	return EntryWithOptions(InFile, efl_path, entryOptions())
}

// entryOptions は Entry が使う既定のオプション(呼び出し時の os.Stdout / os.Stderr、panic は回収する)。
func entryOptions() EntryOptions {
	return EntryOptions{Stdout: os.Stdout, Stderr: os.Stderr}
}

/*
EntryOptions は EntryWithOptions に渡す実行環境の指定(Go 独自の型)。

計算条件(GDAT = RunOptions)とは別物で、入力ファイルの内容に依らない
「どこへ出すか」だけを持つ。doc/library_api_design.md「標準出力・標準エラーの出力先」参照。
*/
type EntryOptions struct {
	// Stdout は標準出力相当の出力先。C版が stdout に出していたもの
	// (日別の進捗 "1/1 *"、セクション解析マーカー "=== ..."、Eprint/Errprint の
	// エラーメッセージ "xxx ... xxx ..."、"Press Hit Return Key .......",
	// 収束しない警告、Simc.Debug 時のデバッグ出力など)がすべてここに書かれる。
	// nil なら何も出さない(io.Discard と同じ)。
	Stdout io.Writer

	// Stderr は標準エラー相当の出力先。nil なら何も出さない(io.Discard と同じ)。
	Stderr io.Writer

	// PropagatePanics を true にすると、致命的エラー(eeslismExit)以外の panic を
	// *PanicError に変えず、recover しないままそのまま呼び出し元へ伝える。
	// Go ランタイムの未回収 panic の表示("panic: runtime error: ..." と、panic の
	// 発生箇所を起点とする goroutine のスタックトレース)と終了コード 2 を保ちたい
	// CLI(main.go)や、デバッガで panic の発生箇所に止めたい場合のためのもの。
	// 既定(false)ではすべての panic を *PanicError として返し、呼び出し元の
	// プロセスを落とさない。致命的エラーは true でも *ExitError として返す。
	PropagatePanics bool

	// InputFS は入力ファイルと、入力から名前で参照されるファイル(PCM の物性値テーブル
	// spcheattable= / conducttable=、VCFILE の -f)を読むファイルシステム。
	// CLI のカレントディレクトリに当たり、EntryWithOptions の InFile はこの上の
	// スラッシュ区切りの名前("case.txt"、"sub/case.txt")になる。PCM テーブルは入力ファイルの
	// あるディレクトリ、VCFILE はルートを起点に解決する(CLI と同じ)。
	// nil なら OS のファイルシステム(InFile は OS のパス)。
	// 指定したときは Output も指定すること(しないと EntryWithOptions はエラーを返す)。
	InputFS fs.FS

	// Input は入力ファイルの中身。nil でなければ InFile を開かずにこれを読む
	// (InFile は出力ファイル名・.es ヘッダの元になる名前としてだけ使う)。
	// 入力から参照されるファイルは InputFS から読む(InputFS が nil なら見つからない扱い)。
	// 指定したときは Output も指定すること。
	Input io.Reader

	// CatalogFS はカタログ(efl_path 以下の dayweek.efl・wbmlist.efl・reflist.efl・
	// pumpfanlst.efl・supw.efl と気象データ)を読むファイルシステム。
	// 指定したときの efl_path は CatalogFS 内のディレクトリ名("" または "." ならルート)。
	// nil なら OS のディレクトリ efl_path。
	CatalogFS fs.FS

	// Output は出力ファイル(.es・<出力名>.log・日影計算の .gchi)の作成先。
	// DirOutput(ディレクトリに書く)・MemOutput(メモリに貯める)か、任意の OutputFS を渡す。
	// nil なら OS のファイルシステムに、入力ファイル名(または GDAT の out=)から決まる
	// パスで書く(Entry・CLI と同じ)。
	Output OutputFS

	// WriteWorkFiles を true にすると、前処理の中間ファイル(<入力名>bdata0.ewk・bdata.ewk・
	// schtba.ewk・schnma.ewk・week.ewk)も Output に書く。C版の後段が読み直すための
	// ファイルで、Go 版は内容をメモリで受け渡すため計算には使わない。
	// Output が nil(OS に書く実行。CLI)では、互換のため常に書く。
	WriteWorkFiles bool

	// Name は Run / ParseBuilding の入力名(Building にはファイル名が無いため)。テキスト経路の
	// 入力ファイル名に当たり、出力ファイル名(拡張子を除いた名前 + "_rm.es" 等。GDAT の out= が
	// あればそちら)・.es の見出し・PCM 物性値テーブルを探すディレクトリ(InputFS 上)の元になる。
	// 空なら "building"。EntryContext / EntryWithOptions / Entry は使わない(InFile を使う)。
	Name string

	// OnStep は時間ステップごとのコールバック。nil でなければ、各時間ステップの計算
	// (室・設備の連成計算、時刻別 .es の書き出し、日集計への積算)を終えた直後に1回呼ぶ。
	// 助走計算のステップも呼び(Step.Warmup が true)、本計算の期間は時刻別の .es を
	// 書く日かどうかに関わらず全ステップで呼ぶ(書いたかは Step.Printed)。
	// 値は Step.Value(".es の欄の名前") で読む(室温 "<室名>_Tr" 等。.es に書かれる値と同じ)。
	//
	// Step はコールバックの間だけ有効な読み取り専用の写しで、コールバックから計算結果は
	// 変えられない。nil でない error を返すとそのステップで計算を止め、Run / EntryContext は
	// それを包んだ *StepError を返す(errors.Is / errors.As で元の error に届く)。
	// コールバック内の panic は計算内の panic と同じく *PanicError になる(PropagatePanics 参照)。
	// コールバックは計算と同じ goroutine で呼ばれる(並行実行では実行ごとに別々の goroutine)。
	// nil なら費用はかからない。doc/library_api_design.md「計算結果の取り出し」参照。
	OnStep func(*Step) error

	// testHook はパッケージ内テスト専用の差し込み口(非公開)。nil でなければ
	// 入力読み込みの直後("input")と日ループの先頭("day")で呼ぶ。壊れた入力の
	// panic はファジングでほぼ入力エラーに直したので、*PanicError の回収・FD の後始末・
	// PropagatePanics の検証(entry_panic_test.go)はここで panic を起こして行う。
	testHook func(stage string)

	// docHook はパッケージ内テスト専用の差し込み口(非公開)。nil でなければ
	// parseInputDocument の結果を置き換えてから lift する
	// (Building 経路 lift→lower の検証用。building_roundtrip_test.go)。
	docHook func(*InputDocument) *InputDocument
}

/*
EntryWithOptions は Entry と同じ計算を行い、標準出力・標準エラー相当の出力を
opts.Stdout / opts.Stderr に書く(Go 独自の関数。C版に対応する関数は無い)。

	var out bytes.Buffer
	err := eeslism.EntryWithOptions("input.txt", "Base", eeslism.EntryOptions{
		Stdout: &out,       // 進捗・メッセージを受け取る
		Stderr: io.Discard, // 捨てる
	})

出力先は実行ごとの状態(SIMCONTL.Stdout / Stderr)に持たせるので、異なる Writer を
渡した EntryWithOptions を複数の goroutine から並行に呼んでも出力は混ざらない
(同じ Writer を複数の実行で共有する場合の排他は呼び出し側の責任)。
致命的エラー(*ExitError)のときも、メッセージは返る前に opts.Stdout に書き終えている。

エラーの返し方(*ExitError / *PanicError)は Entry と同じ。
計算は中断しない(context.Background() で EntryContext を呼ぶ)。期限・取り消しで
止めたい場合は EntryContext を使う。
opts.PropagatePanics を指定したときの panic の表示(ランタイムが os.Stderr に出すもの)は
opts.Stderr の対象外。

ファイル入出力(fileio.go):
  - opts.InputFS / Input / CatalogFS / Output を指定しなければ Entry と同じく OS の
    ファイルシステムを使う(InFile・efl_path は OS のパス、出力は入力ファイルの隣)。
  - opts.InputFS を指定すると InFile はその上のスラッシュ区切りの名前になり、PCM の
    物性値テーブル・VCFILE のデータファイルもそこから読む。opts.CatalogFS を指定すると
    efl_path はその中のディレクトリ名になる。opts.Output に MemOutput を渡せばディスクに
    一切書かずに計算でき、結果は MemOutput.Files で取り出せる。

	out := eeslism.NewMemOutput()
	err := eeslism.EntryWithOptions("case.txt", ".", eeslism.EntryOptions{
		InputFS:   os.DirFS("cases"), // または fstest.MapFS 等
		CatalogFS: os.DirFS("Base"),
		Output:    out,
	})
	rm, _ := out.File("case_rm.es")

  - 入力を InputFS / Input で渡したときは Output も必須(無ければ計算せずにエラーを返す)。
    CatalogFS 内のディレクトリとして efl_path が不正なときも計算せずにエラー(*fs.PathError)を返す。
  - 出力先を指定した実行では、前処理の中間ファイル(.ewk)は opts.WriteWorkFiles のときだけ書く。
  - 致命的エラー・panic で計算が途中で止まったときも、Output から作った書き込み先はすべて
    閉じてから返る。そのとき残るファイル(.ewk・途中までの .log・日影の .gchi 等。.es は
    書かれない)は CLI がディスクに残すものと同じ。
  - 実行ごとの入出力先は SIMCONTL に持たせるので、同じ InputFS・CatalogFS を共有しても、
    実行ごとに別の MemOutput を渡せば並行に呼んでよい。
*/
func EntryWithOptions(InFile string, efl_path string, opts EntryOptions) error {
	return EntryContext(context.Background(), InFile, efl_path, opts)
}

/*
EntryContext は EntryWithOptions と同じ計算を、ctx による中断付きで行う
(Go 独自の関数。C版に対応する関数は無い)。EntryWithOptions は
context.Background() を渡してこれを呼ぶ(中断しない)。CLI(main.go)は Ctrl-C・SIGTERM で
取り消される ctx を渡してこれを直接呼ぶ。

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := eeslism.EntryContext(ctx, "case.txt", ".", eeslism.EntryOptions{
		InputFS: os.DirFS("cases"), CatalogFS: os.DirFS("Base"), Output: out,
	})
	if errors.Is(err, context.DeadlineExceeded) { ... } // 期限内に終わらなかった

ctx が取り消される・期限が切れると、計算の区切り(時間ステップごと・収束計算の反復ごと・
日影/形態係数/PCM の内側のループの一定回数ごと)で検出して打ち切り、ctx.Err() を包んだ
*InterruptedError を返す(errors.Is(err, context.Canceled) / context.DeadlineExceeded で判定できる。
*ExitError・*PanicError とは別の種類)。開始前に取り消し済みなら、何も読み書きせずに返す。
検出の間隔は最悪でも数 ms で、取り消しから返るまでの時間もほぼそれだけである。

中断のときも、致命的エラーと同じく開いた入力・出力はすべて閉じてから返る。
出力に残るのは中断までに書いたもの(.ewk・<出力名>.log・日影の .gchi・_bdh.es 等。
.es は計算の最後に一括して書くので残らない)で、Output に MemOutput / DirOutput を渡した場合も同じ
(doc/library_api_design.md「context による中断」)。中断は実行ごとの状態に閉じているので、
同じプロセスで続けて実行しても結果は単独実行と変わらない。

ctx が nil ならエラーを返す(計算しない)。
*/
func EntryContext(ctx context.Context, InFile string, efl_path string, opts EntryOptions) (err error) {
	if ctx == nil {
		return errNilContext
	}
	// 開始前に取り消されていれば、出力先を作る前に返す。
	if cerr := ctx.Err(); cerr != nil {
		return &InterruptedError{Err: cerr, Func: "EntryContext"}
	}

	// 入出力先(fileio.go)
	files, err := newRunFiles(efl_path, opts)
	if err != nil {
		return err
	}

	return runEntry(ctx, efl_path, opts, files, func(Simc *SIMCONTL) (*Model, []*FLOUT, string) {
		// 入力読み込み・モデル構築
		return eeReadInput(Simc, InFile, efl_path)
	})
}

// runEntry は EntryContext と Run が共有する計算の本体(Go 独自の関数)。
// read が入力を読んでモデルを作り(テキスト: eeReadInput、Building: Run)、
// その後の日影計算の準備・初期化・日時ループ・出力を行う。致命的エラー・中断・panic を
// error に変え、開いたファイルをすべて閉じてから返す。
func runEntry(ctx context.Context, efl_path string, opts EntryOptions, files *runFiles,
	read func(Simc *SIMCONTL) (M *Model, Flout []*FLOUT, s string)) (err error) {
	// 致命的エラー(eeslismExit による panic)を *ExitError として、ctx による中断
	// (eeslismInterrupt による panic)を *InterruptedError として、それ以外の
	// panic を *PanicError として返す。
	// 最初に登録するので最後に実行され、以下の defer(入力ファイル・ログファイル・
	// 日影計算の出力ファイルのクローズ)はすべてこの前に走る。
	// PropagatePanics のときは eeslismExit・eeslismInterrupt 以外の panic を recover しない
	// (recover → 再 panic だと表示とスタックトレースが変わるため。panicFromEeslismExit 参照)。
	defer func() {
		if panicFromEeslismExit() {
			switch v := recover().(type) {
			case *ExitError:
				if v.pending != "" && opts.Stdout != nil {
					io.WriteString(opts.Stdout, v.pending)
				}
				err = v
			case *InterruptedError:
				err = v
			}
			return
		}
		if opts.PropagatePanics {
			return
		}
		// 発生箇所とスタックは recover する前(panic を起こしたスタックの上)で採る。
		if pe := newPanicError(); pe != nil {
			pe.Value = recover()
			err = pe
		}
	}()

	// C版の static 変数を移植したパッケージ変数を初期化する。
	// 同一プロセスで Entry() を複数回呼ぶ(ライブラリ利用・サーバ利用)場合、
	// 前回の呼び出しが残した日集計の除数や気象データの日次キャッシュを
	// 引き継ぐと2回目以降の結果が壊れるため、リセットは呼び出し側ではなく
	// Entry() 自身の責務とする。
	// 回帰テスト: TestEntry_TwiceProducesIdenticalOutput
	ResetGlobalState()

	// 出力ファイルは正常終了・致命的エラー・panic のいずれでも
	// closeAll が閉じ残しを閉じる(recover の defer より後に登録するので先に走る)。
	defer files.closeAll()

	Simc := NewSIMCONTL()
	Simc.files = files
	// ctx による中断の確認(cancel.go)。取り消しのできない ctx では nil(確認しない)。
	Simc.cancel = newCancelPoll(ctx)
	// 標準出力・標準エラー相当の出力先(nil は出力しない)。
	Simc.Stdout, Simc.Stderr = opts.Stdout, opts.Stderr
	Simc.docHook = opts.docHook
	if Simc.Stdout == nil {
		Simc.Stdout = io.Discard
	}
	if Simc.Stderr == nil {
		Simc.Stderr = io.Discard
	}

	// 入力ファイル(気象データ・VCFILE)のディスクリプタを、正常終了・エラー返却・
	// panic のいずれの経路でも確実に閉じる。Eeflclose() は成功経路の最後でしか
	// 呼ばれない上に出力ファイル専用のため、入力側はここで defer して分離する。
	defer Simc.eeflcloseInput()
	// Gdata が開いたログファイル(Simc.Ferr)も、エラー返却・panic の経路で閉じる。
	// 正常終了時は Eeflclose が閉じて nil に戻しているので何もしない。
	defer Simc.closeLogFile()

	// 入力読み込み・モデル構築
	M, Flout, s := read(Simc)
	if opts.testHook != nil {
		opts.testHook("input")
	}
	Simc.cancel.check()

	// 外部障害物による日影・形態係数計算の準備(higuchi 追加分)
	sh, err := newShadowCalc(Simc, M, s)
	if err != nil {
		return err
	}
	// 日影計算の出力ファイルは、正常終了・致命的エラー(eeslismExit)のどちらの経路でも
	// Entry を抜けるときに閉じる。
	if len(M.BDP) != 0 {
		defer sh.fp1.Close()
		defer sh.fp2.Close()
		defer sh.fp3.Close()
		defer sh.fp4.Close()
	}

	r := &simRun{
		Simc:  Simc,
		M:     M,
		Flout: Flout,
		sh:    sh,

		// 最大収束回数のセット
		LOOP_MAX:      Simc.MaxIterate,
		VAV_Count_MAX: Simc.MaxIterate,

		Datintvl: 10,

		testHook: opts.testHook,
		onStep:   newStepMonitor(opts.OnStep),
	}

	// 初期化(出力ファイルのオープン、壁体温度・機器の初期設定)
	Simc.cancel.check()
	r.initModel(efl_path)

	// 日・時刻ループ(OnStep が止めたときは *StepError)
	if err := r.dayLoop(); err != nil {
		return err
	}

	// 月－時刻別集計値の出力
	Eeprintmt(Simc, Flout, M.Eqsys, M.Rmvls.Rdpnl)

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "メモリ領域の解放\n")
	}

	Eeflclose(Simc, Flout)

	/*------------------higuchi add---------------------start*/
	// 日影計算の出力ファイル(sh.fp1〜fp4)のクローズは newShadowCalc の直後で defer 済み
	/*---------------------higuchi 1999.7.21-----------end*/

	return nil
}

// eeReadInput は入力ファイルを前処理して読み込み、モデルを構築する。
// C版 e79.c の main() のうち、入力ファイル名の解釈から Eeinput の呼び出し、
// 動的カーテンの展開までに相当する(Go 独自の補助関数で、C版に対応する関数は無い)。
// s は前処理前の入力ファイル名(日影計算の出力ファイル名の元になる)。
func eeReadInput(Simc *SIMCONTL, InFile string, efl_path string) (M *Model, Flout []*FLOUT, s string) {
	var key int

	Loc := NewLOCAT()

	/* ------------------------------------------------------ */

	Psyint()

	Ifile := InFile
	s = Ifile

	// 入力されたパスが"で始まる場合に除去する
	if strings.HasPrefix(Ifile, "\"") {
		fmt.Sscanf(Ifile, "\"%~[\"]\"", s)
	}

	// ディレクトリ名のみ
	Ifile = filepath.Dir(Ifile)

	// 注釈文の除去
	// (lineMap・src は元の入力の行番号。lift・Validate の入力エラーの行番号に使う)
	bdata0, lineMap := eesprera(s, Simc.files, Simc.msg())

	// スケジュ－ルデ－タの作成
	EWKFile := strings.TrimSuffix(s, filepath.Ext(s))
	bdata, schtba, schnma, week, src := eespre(Simc, bdata0, lineMap, EWKFile, &key) //key=`WEEK`が含まれているかどうか

	Simc.File = InFile
	Simc.Loc = Loc

	// 建築・設備システムデータ入力
	M, Flout = eeinputText(EWKFile, efl_path, bdata, week, schtba, schnma, Simc, key, src)

	// 動的カーテンの展開
	expandDynamicCurtains(Simc, M)

	return M, Flout, s
}

// expandDynamicCurtains は動的カーテンの制御式を展開する(C版 e79.c main() の Eeinput 直後)。
func expandDynamicCurtains(Simc *SIMCONTL, M *Model) {
	for i := range M.Rmvls.Sd {
		Sd := M.Rmvls.Sd[i]
		if Sd.DynamicCode != "" {
			ctifdecode(Sd.DynamicCode, Sd.Ctlif, Simc, M.Compnt, M.Mpath, &M.Wd, &M.Exsf, M.Schdl)
		}
	}
}

// shadowCalc は外部障害物による日影・形態係数計算(higuchi 追加分)の作業領域。
// C版 e79.c の main() のローカル変数群を束ねたもの(Go 独自の型)。
// 外部障害物(COORDNT)が無い入力では全フィールドがゼロ値のまま使われない。
type shadowCalc struct {
	op []*P_MENN // OP面(受光面)
	lp []*P_MENN // LP面(被受光面)
	mp []*P_MENN // MP面(OP+OPW)

	uop  []*bekt // uop: opから見たopの位置
	ulp  []*bekt // ulp: opから見たlpの位置
	ullp []*bekt // ullp: lpから見たlpの位置
	ulmp []*bekt // ulmp: lpから見たmpの位置

	wap []float64
	wip [][]float64
	gp  [][]XYZ // 地面の座標(X,Y,Z)
	co  float64 // 壁面への太陽光線の入射角

	fp1 io.WriteCloser // _shadow.gchi : MPの影面積の出力
	fp2 io.WriteCloser // _I.gchi : MPの日射量の出力
	fp3 io.WriteCloser // _lwr.gchi : MPの長波長放射量の出力
	fp4 io.WriteCloser // _ffactor.gchi : MPの形態係数の出力
}

// newShadowCalc は外部障害物がある場合に、座標変換・形態係数(天空)・裏表判定ベクトルを
// 計算し、日影計算の出力ファイルを開く。C版 e79.c の main() の `if (bdpn != 0)` ブロック
// に相当する(Go 独自の補助関数)。
func newShadowCalc(Simc *SIMCONTL, M *Model, s string) (*shadowCalc, error) {
	sh := new(shadowCalc)
	if len(M.BDP) == 0 {
		// 日影計算をしないのに部位に rmp= がある(C版は受照面の影を計算しないまま続行する)
		checkRmpRefs(Simc, M.Rmvls, nil)
		return sh, nil
	}

	Rmvls := M.Rmvls
	Exsf := &M.Exsf

	var op, lp, mp []*P_MENN
	var uop, ulp, ullp, ulmp []*bekt
	var wap []float64
	var wip [][]float64
	var gp [][]XYZ
	var fp1, fp2, fp3, fp4 io.WriteCloser

	RET := STRCUT(s, ".")
	RET1 := RET
	RET3 := RET
	RET14 := RET
	RET15 := RET

	RET += "_shadow.gchi"
	RET1 += "_I.gchi"
	RET3 += "_ffactor.gchi"
	RET14 += "_lwr.gchi"

	// 開いた出力ファイルは、成功して sh に渡したあとは Entry の defer が閉じる。
	// それまでに error を返す・panic する経路(Entry が *PanicError に変える)では
	// ここで閉じる(ライブラリとして繰り返し呼んだときにディスクリプタを漏らさないため)。
	handedOver := false
	defer func() {
		if handedOver {
			return
		}
		for _, fp := range []io.WriteCloser{fp1, fp2, fp3, fp4} {
			if fp != nil {
				fp.Close()
			}
		}
	}()

	var err error
	if fp1, err = Simc.files.Create(RET); err != nil {
		return nil, fmt.Errorf("File not open _shadow.gchi")
	}

	if fp2, err = Simc.files.Create(RET1); err != nil {
		return nil, fmt.Errorf("File not open _I.gchi")
	}

	if fp3, err = Simc.files.Create(RET14); err != nil {
		return nil, fmt.Errorf("File not open _lwr.gchi")
	}

	if fp4, err = Simc.files.Create(RET3); err != nil {
		return nil, fmt.Errorf("File not open _ffactor.gchi")
	}

	// 座標の変換
	// 多面体、樹木、障害物、BDPの座標変換し、LP, OPに集約する
	lp = LP_COORDNT(M.Poly, M.Tree, M.Obs, M.BDP, Simc.msg())
	op = OP_COORDNT(M.BDP, M.Poly)

	// SHDSCHTB の被受照面名が被受照面(LP)を指しているか
	// (C版は一致しない行を黙って捨てる。Go 版は入力エラー)
	for _, _shadtb := range M.Shadtb {
		found := false
		for _, _lp := range lp {
			if _lp.opname == _shadtb.lpname {
				found = true
				break
			}
		}
		if !found {
			inputErrorExit(Simc.msg(), "<SHDSCHTB>", fmt.Sprintf("%s: その名前の被受照面(日よけ・障害物・樹木・多角形)がありません", _shadtb.lpname), 1)
		}
	}

	// LPの構造体に日毎の日射遮蔽率を代入
	for _, _lp := range lp {
		for _, _shadtb := range M.Shadtb {
			if _lp.opname == _shadtb.lpname {
				for k := 1; k < 366; k++ {
					for l := 0; l < _shadtb.indatn; l++ {
						if k >= _shadtb.ndays[l] && k <= _shadtb.ndaye[l] {
							_lp.shad[k] = _shadtb.shad[l]
							break
						}
					}
				}
			}
		}
	}

	//---窓壁のカウンター変数の初期化---
	wap = make([]float64, len(op))
	wip = make([][]float64, len(op))
	for i := range op {
		if op[i].wd != 0 {
			wip[i] = make([]float64, op[i].wd)
		}
	}

	//----OP,OPWの構造体をMPへ代入する----
	// mp は OP面+OPW面(OP面 = 授照面、OPW面 = 受照窓面)
	mp = DAINYUU_MP(op)

	// 部位の rmp= が受照面(RMP)を指しているか
	checkRmpRefs(Simc, Rmvls, mp)

	// MP面の外部障害物に対する形態係数(MP面+LP面の数だけ)の領域確保
	for _, _mp := range mp {
		_mp.faiwall = make([]float64, len(mp)+len(lp))
	}

	//---領域の確保   gp 地面の座標(X,Y,Z)---
	gp = make([][]XYZ, len(mp))
	for i := range mp {
		gp[i] = make([]XYZ, M.Gpn+1)
	}

	for i := range mp {
		cfprintf(fp1, "%s\n", mp[i].opname)
	}

	//---ベクトルの向きを判別する変数の初期化---
	//---opから見たopの位置---
	uop = make([]*bekt, len(op))
	for i := range op {
		uop[i] = Newbekt(op)
	}

	//---opから見たlpの位置---
	ulp = make([]*bekt, len(op))
	for i := range op {
		ulp[i] = Newbekt(lp)
	}

	//---lpから見たlpの位置---
	ullp = make([]*bekt, len(lp))
	for i := range lp {
		ullp[i] = Newbekt(lp)
	}

	//---lpから見たmpの位置---
	ulmp = make([]*bekt, len(lp))
	for i := range lp {
		ulmp[i] = Newbekt(mp)
	}

	//------CG確認用データ作成-------
	HOUSING_PLACE(Simc.files, lp, mp, RET15, Simc.msg())

	//----前面地面代表点および壁面の中心点Gを求める--------
	GRGPOINT(mp)
	for _, _lp := range lp {
		_lp.G = GDATA(_lp)
	}

	// 20170426 higuchi add 条件追加　形態係数を計算しないパターンを組み込んだ
	if M.Monten > 0 {
		//---LPから見た天空に対する形態係数faia算出------
		FFACTOR_LP(Simc, M.Monten, lp, mp)
	}

	// 各MP面に方位、放射率を壁体情報から取得
	for _, _mp := range mp {
		for j := range Rmvls.Sd {
			if Rmvls.Sd[j].Sname == _mp.opname {
				_mp.exs = Rmvls.Sd[j].exs
				_mp.Eo = Rmvls.Sd[j].Eo
				break
			}
		}
	}

	// 前面地面の反射率を取得
	for i := range mp {
		if mp[i].exs < 0 || mp[i].exs >= len(Exsf.Exs) {
			// 受照面の外表面が無い(EXSRF が空で、受照面名が室の壁体に一致しない等)。
			// C版は範囲外の外表面を読んで落ちる。Go 版は入力エラー(終了コード 1)。
			inputErrorExit(Simc.msg(), "<newShadowCalc>", mp[i].opname, 1)
		}
		mp[i].refg = Exsf.Exs[mp[i].exs].Rg
		//fmt.Printf("mp[%d].refg=%f\n", i, mp[i].refg)
	}

	//---面の裏か表かの判断をするためのベクトル値の算出--
	URA(op, uop, op)  //--opから見たopの位置--
	URA(lp, ullp, lp) //--lpから見たlpの位置--
	URA(mp, ulmp, lp) //--lpから見たmpの位置--
	URA(lp, ulp, op)  //--opから見たlpの位置--

	// if test {
	// 	/*---op,lp座標の確認-------*/
	// 	ZPRINT(lp, op, RET13)
	// 	ZPRINT(mp, op, RET6)
	// 	mp_printf(mp, RET7)
	// 	lp_printf(lp, RET8)
	// 	e_printf(lp, RET9)
	// 	e_printf(mp, RET10)
	// 	errbekt_printf(len(lp), ullp, RET11)
	// 	errbekt_printf(len(mp), ulmp, RET12)
	// }

	cfprintf(fp2, "M\nD\nmt\nname\ngl_shadow\nIsky\nIg\nIb\nIdf\nIdre\n")
	cfprintf(fp3, "M\nD\nmt\nname\nRsky\nreff\nreffg\nReff\n")

	sh.op, sh.lp, sh.mp = op, lp, mp
	sh.uop, sh.ulp, sh.ullp, sh.ulmp = uop, ulp, ullp, ulmp
	sh.wap, sh.wip, sh.gp = wap, wip, gp
	sh.fp1, sh.fp2, sh.fp3, sh.fp4 = fp1, fp2, fp3, fp4
	handedOver = true
	return sh, nil
}

// checkRmpRefs は部位(ROOM の外壁・窓)の rmp= が受照面(COORDNT の RMP・POLYGON の RMP)を
// 指しているかを調べ、無ければ入力エラーで止める(Go 独自の補助関数)。
// C版は一致しない名前を黙って無視し、その部位の日影面積率を 0 のまま計算を続ける
// (時刻ループの Fsdw の代入が見つからずに終わる)。mp は受照面(nil は日影計算をしない)。
func checkRmpRefs(Simc *SIMCONTL, Rmvls *RMVLS, mp []*P_MENN) {
	for _, sd := range Rmvls.Sd {
		if sd.Sname == "" {
			continue
		}
		found := false
		for _, m := range mp {
			if m.opname == sd.Sname {
				found = true
				break
			}
		}
		if found {
			continue
		}
		roomName := ""
		if sd.room != nil {
			roomName = sd.room.Name
		}
		if mp == nil {
			inputErrorExit(Simc.msg(), "<Roomdata>", fmt.Sprintf("Room=%s rmp=%s: COORDNT の BDP が無いので受照面がありません", roomName, sd.Sname), 1)
		}
		inputErrorExit(Simc.msg(), "<Roomdata>", fmt.Sprintf("Room=%s rmp=%s: その名前の受照面(COORDNT・POLYGON の RMP)がありません", roomName, sd.Sname), 1)
	}
}

// simRun は Entry の初期化と日・時刻ループが使う状態を束ねたもの。
// C版 e79.c の main() のローカル変数に相当する(Go 独自の型)。
type simRun struct {
	testHook func(stage string) // EntryOptions.testHook(テスト専用)
	onStep   *stepMonitor       // EntryOptions.OnStep(nil なら呼ばない。step.go)

	Simc  *SIMCONTL
	M     *Model
	Flout []*FLOUT
	sh    *shadowCalc

	LOOP_MAX      int // 収束計算の最大回数
	VAV_Count_MAX int // VAV 計算繰り返しの最大回数

	Syseq    SYSEQ
	Wdd, Wdm WDAT      // 気象データの日集計・月集計
	Soldy    []float64 // 日集計データ
	Solmon   []float64 // 月集計データ
	dminute  int       // 計算時間間隔 [min]

	Sdstr    []*SHADSTR // 110413 higuchi add 影面積のストア
	Datintvl int        /*--110413 higuchi add 影計算の間隔（日）--*/
	dcnt     int        /*--110413 higuchi add カウンター--*/
}

// initModel は時刻ループ前の初期化を行う。C版 e79.c の main() のうち、
// Eeinput・日影準備の後から bdhpri までに相当する(Go 独自の補助関数)。
func (r *simRun) initModel(efl_path string) {
	Simc, M := r.Simc, r.M
	Exsf := &M.Exsf
	Rmvls := M.Rmvls
	Schdl := M.Schdl
	Eqcat := M.Eqcat
	Eqsys := M.Eqsys
	Wd := &M.Wd

	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "eeinput end")

		for i, Pe := range M.Pelm {
			fmt.Fprintf(Simc.stdout(), "[%3d] Pelm=%s\n", i, Pe.Cmp.Name)
		}

		for i, Eo := range M.Elout {
			fmt.Fprintf(Simc.stdout(), "[%3d] Eo_cmp=%s\n", i, Eo.Cmp.Name)
		}

		fmt.Fprintf(Simc.stdout(), "Npelm=%d Ncmalloc=%d Ncompnt=%d Nelout=%d Nelin=%d\n",
			len(M.Pelm), len(M.Compnt), len(M.Compnt), len(M.Elout), len(M.Elin))
	}

	r.Soldy = make([]float64, len(Exsf.Exs))
	r.Solmon = make([]float64, len(Exsf.Exs))

	r.dminute = int(float64(Simc.DTm) / 60.0)
	Simc.CffKWh = float64(Simc.DTm) / 3600.0 / 1000.0

	for rm := range Rmvls.Room {
		Rm := Rmvls.Room[rm]
		Rm.Qeqp = 0.0
	}

	// スケジュール設定のデバッグ出力
	Schdl.dprschtable(Simc)

	// 外表面方位データのデバッグ出力
	Exsf.dprexsf(Simc)

	// 壁・窓のデバッグ出力
	Rmvls.dprwwdata(Simc)

	// 室のデバッグ出力
	Rmvls.dprroomdata(Simc)

	// 重量壁体のデバッグ出力
	Rmvls.dprballoc(Simc)

	Simc.eeflopen(r.Flout, efl_path)

	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "<<main>> eeflopen ")
	}

	if Simc.Ferr != nil {
		fmt.Fprintln(Simc.Ferr, "\n<<main>> eeflopen end")
	}

	// 壁体内部温度の初期値設定
	Rmvls.Tinit()

	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "<<main>> Tinit")
	}

	if Simc.Ferr != nil {
		fmt.Fprintln(Simc.Ferr, "\n<<main>> Tinit")
	}

	// ボイラ機器仕様の初期化
	Eqcat.Boicaint(Simc, M.Compnt, Wd, Exsf, Schdl)

	// システム使用機器の初期設定
	Eqsys.Mecsinit(Simc, M.Compnt, Exsf.Exs, Wd, Rmvls)

	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "<<main>> Mecsinit")
	}

	if Simc.Ferr != nil {
		fmt.Fprintln(Simc.Ferr, "\n<<main>> Mecsinit")
	}

	/*******************

	1997.11.18	熱損失係数計算用改訂

	*******************/

	bdhpri(Simc.files, Simc.Ofname, Rmvls, Exsf, Simc.msg())
}

// dayLoop は日ループと時刻ループを回す。C版 e79.c の main() の
// `for (nday = Simc.daystartx; ...)` に相当する(Go 独自の補助関数)。
// 時刻ステップ1回分の計算は timeStep。EntryOptions.OnStep が error を返せば
// そのステップで止めて *StepError を返す。
func (r *simRun) dayLoop() error {
	if r.testHook != nil {
		r.testHook("day")
	}
	Simc, M := r.Simc, r.M
	Exsf := &M.Exsf
	Rmvls := M.Rmvls
	Eqsys := M.Eqsys
	Daytm := &Simc.Daytm
	mp := r.sh.mp

	Daytm.Ddpri = 0

	if Simc.Sttmm < 0 {
		Simc.Sttmm = r.dminute
	}

	tt := Simc.Sttmm / 100
	mm := Simc.Sttmm % 100
	mta := (tt*60 + mm) / r.dminute
	mtb := (24 * 60) / r.dminute
	//mtb = 12;
	// 110413 higuchi add  影面積をストアして、影計算を10日おきにする
	r.Sdstr = make([]*SHADSTR, len(mp))
	for i := range r.Sdstr {
		r.Sdstr[i] = new(SHADSTR)
		r.Sdstr[i].sdsum = make([]float64, mtb)
		for jj := 0; jj < mtb; jj++ {
			r.Sdstr[i].sdsum[jj] = 0.0
		}
	}

	r.dcnt = 0

	for nday := Simc.Daystartx; nday <= Simc.Dayend; nday++ {
		if r.dcnt == r.Datintvl {
			r.dcnt = 0
			MATINIT_sdstr(r.Sdstr)
		}
		r.dcnt++

		if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
			cfprintf(Simc.Ferr, "\n\n\t===== Dayly Loop =====\n\n")
		}

		day := ((nday - 1) % 365) + 1
		if Simc.Perio {
			day = Simc.Daystart
		}
		Daytm.DayOfYear = day

		Simc.Runtime.DayprnNow = Simc.Dayprn[day] != 0

		if !Simc.Perio && nday > Simc.Daystartx {
			Daytm.Mon, Daytm.Day = monthday(Daytm.Mon, Daytm.Day)
		}

		if nday >= Simc.Daystart {
			Daytm.Ddpri = 1
		}
		if Simc.Perio && nday != Simc.Dayend {
			Daytm.Ddpri = 0
		}

		if nday > Simc.Daystartx {
			mta = 1
		}

		for mt := mta; mt <= mtb; mt++ {
			if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
				cfprintf(Simc.Ferr, "\n\n\t===== Timely Loop =====\n\n")
			}

			if mm >= 60 {
				mm -= 60
				tt++
			}

			if tt > 24 || (tt == 24 && mm > 0) {
				tt -= 24
			}

			Daytm.Tt = tt
			Daytm.Ttmm = tt*100 + mm
			Daytm.Time = float64(Daytm.Ttmm) / 100.0

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "<< main >> nday=%d mm=%d mt=%d  tt=%d mm=%d\n", nday, mm, mt, tt, mm)
			}

			//if (day == 16 && Daytm.ttmm == 800)
			//  fmt.Printf("xxxxxx\n")

			// ctx による中断の確認(時間ステップごと。Go 独自)
			Simc.cancel.check()

			r.timeStep(nday, day, mt, mta)

			// 時間ステップごとのコールバック(Go 独自。step.go)
			if r.onStep != nil {
				if err := r.onStep.call(r, day); err != nil {
					return err
				}
			}

			mm += r.dminute

			// 時刻ループの最後
		}

		// 日集計の出力
		Eeprintd(Daytm, Simc, r.Flout, Rmvls, Exsf.Exs, r.Soldy, Eqsys, &r.Wdd)
		/*****fmt.Printf("xxxmain 9\n")*****/

		//if (Daytm.Mon == 4 && Daytm.Day == 25)
		//	printf("debug\n");

		// 月集計の出力
		if IsEndDay(Daytm.Mon, Daytm.Day, Daytm.DayOfYear, Simc.Dayend) && Daytm.Ddpri != 0 {
			//fmt.Printf("月集計出力\n")
			Eeprintm(Daytm, Simc, r.Flout, Rmvls, Exsf.Exs, r.Solmon, Eqsys, &r.Wdm)
		}

	}
	return nil
}

// timeStep は時刻ステップ1回分の計算(気象データ・日射・日影・スケジュール・制御・
// 室と設備の連成計算・集計・出力)を行う。C版 e79.c の main() の時刻ループ本体のうち、
// 時刻の更新より後の部分に相当する(Go 独自の補助関数)。
func (r *simRun) timeStep(nday, day, mt, mta int) {
	Simc, M := r.Simc, r.M
	Exsf := &M.Exsf
	Rmvls := M.Rmvls
	Schdl := M.Schdl
	Eqsys := M.Eqsys
	Wd := &M.Wd
	Daytm := &Simc.Daytm
	Loc := Simc.Loc
	sh := r.sh
	lp, mp, gp, fp4 := sh.lp, sh.mp, sh.gp, sh.fp4

	Vcfinput(Simc, Daytm)
	Weatherdt(Simc, Daytm, Loc, Wd, Exsf.Exs, Exsf.EarthSrfFlg)

	if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
		cfprintf(Simc.Ferr, "\n\n\n---- date=%2d/%2d nday=%d day=%d time=%5.2f ----\n",
			Daytm.Mon, Daytm.Day, nday, day, Daytm.Time)
	}

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "---- date=%2d %2d nday=%d day=%d time=%5.2f ----\n",
			Daytm.Mon, Daytm.Day, nday, day, Daytm.Time)
	}

	if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
		Flinprt(Simc, Eqsys.Flin)
	}

	/***   if (Daytm.ttmm == 100 )****/
	if mt == mta {
		fmt.Fprintf(Simc.stdout(), "%d/%d", Daytm.Mon, Daytm.Day)
		if nday < Simc.Daystart {
			fmt.Fprintf(Simc.stdout(), ")")
		}
		if Daytm.Ddpri != 0 && Simc.Dayprn[day] != 0 {
			fmt.Fprintf(Simc.stdout(), " *")
		}
		fmt.Fprintf(Simc.stdout(), "\n")

		/*------------------------higuchi add---形態係数の算出---------start*/
		//fmt.Printf("nday=%d,day=%d\n",nday,day) ;
		//fmt.Printf("bdpn=%d\n",bdpn) ;

		// 20170426 higuchi add 形態係数を計算しない処理の追加
		if len(M.BDP) != 0 && M.Monten > 0 {
			if nday == Simc.Daystartx {
				fmt.Fprintf(Simc.stdout(), "form_factor calcuration start\n")
				GR_MONTE_CARLO(Simc, mp, lp, M.Monten, day)
				MONTE_CARLO(Simc, M.Monten, mp, lp, gp, M.Gpn, day)
				ffactor_printf(fp4, mp, lp, Daytm.Mon, Daytm.Day)
				fmt.Fprintf(Simc.stdout(), "form_factor calcuration end\n")
			} else {
				for i := range lp {
					k := day - 1
					if k == 0 {
						k = 365
					}
					if lp[i].shad[day] != lp[i].shad[k] {
						fmt.Fprintf(Simc.stdout(), "form_factor calcuration start:shad[%d]=%f,shad[%d]=%f\n", nday, lp[i].shad[day], k, lp[i].shad[k])
						GR_MONTE_CARLO(Simc, mp, lp, M.Monten, day)
						MONTE_CARLO(Simc, M.Monten, mp, lp, gp, M.Gpn, day)
						ffactor_printf(fp4, mp, lp, Daytm.Mon, Daytm.Day)
						fmt.Fprintf(Simc.stdout(), "form_factor calcuration end\n")
						break
					}
				}
			}

		}
		/*------------------------higuchi add-----------------------end*/

		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), " ** daymx=%d  Tgrav=%f  DT=%f  Tsupw=%f\n",
				Loc.Daymxert, Loc.Tgrav, Loc.DTgr, Wd.Twsup)
		}
	}

	// 傾斜面日射量の計算
	Exsf.Exsfsol(Wd)

	/*==transplantation to eeslism from KAGExSUN by higuchi 070918==start*/
	if len(M.BDP) != 0 {
		r.shadowStep(day, mt)
	}

	/*===============higuchi 070918============================end*/
	if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
		xprsolrd(Simc, Exsf.Exs)
	}

	if Simc.Debug {
		xprsolrd(Simc, Exsf.Exs)
		fmt.Fprintln(Simc.stdout(), "<<main>> Exsfsol")
	}

	// 現時刻ステップのスケジュール作成
	Eeschdlr(Simc, day, Daytm.Ttmm, Schdl, Rmvls)

	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "<<main>>  Eeschdlr")
	}

	// 制御で使用する状態値を計算する（集熱器の相当外気温度）
	CalcControlStatus(Eqsys, Rmvls, Wd, Exsf, Simc.msg())

	// 制御情報の更新
	Contlschdlr(Simc, M.Contl, M.Mpath, M.Compnt)

	// 空調発停スケジュール設定が完了したら人体発熱を再計算
	for _, rm := range Rmvls.Room {
		rm.Qischdlr(Simc)
	}

	if Simc.Debug {
		fmt.Fprintln(Simc.stdout(), "<<main>> Contlschdlr")
	}

	/***
	eloutprint(0, Nelout, Elout, Compnt);
	*****/

	// カウンターリセット
	Eqsys.VAVcountreset()
	Eqsys.Valvcountreset()
	Eqsys.Evaccountreset()

	r.vavLoop(nday, day, mt)

	// 太陽電池内蔵壁体の発電量計算
	CalcPowerOutput(Rmvls.Sd, Wd, Exsf)

	if Simc.Helmkey {
		Helmroom(Simc, Rmvls.Room, Rmvls.Qrm, &Rmvls.Qetotal, Wd.T, Wd.X)
	}

	/*************
	fmt.Printf("xxxmain Pathheat\n")
	Pathheat(Nmpath, Mpath)
	************************/

	// 室の熱取得要素の計算
	Qrmsim(Simc, Rmvls.Room, Wd, Rmvls.Qrm)

	for rm := range Rmvls.Room {
		Rmvls.Room[rm].Qeqp = 0.0
	}

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "Mecsene st\n")
	}

	/*  システム使用機器の供給熱量、エネルギーの計算  */
	Eqsys.Mecsene(Simc)

	/***********************
	fmt.Printf("Mecsene en\n")
	/***********************/

	if Simc.Debug {
		mecsxprint(Simc.stdout(), Eqsys)
	}

	/* ------------------------------------------------ */
	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "xxxmain 2\n")
	}

	// 前時刻の室温の入れ替え、OT、MRTの計算
	Rmsurft(Rmvls.Room, Rmvls.Sd)

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "xxxmain 3\n")
	}

	//if (Daytm.Mon == 1 && Daytm.Day == 5 && fabs(Daytm.Time - 23.15) < 1.e-5)
	//	printf("debug\n");

	// 壁体内部温度の計算（ヒステリシス考慮PCMの状態値もここで設定）
	RMwlt(Simc, Rmvls.Mw)

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "xxxmain 4\n")
	}

	// PMV、SET*の計算
	Rmcomfrt(Rmvls.Room)

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "xxxmain 5\n")
	}

	//xprsolrd (Exsf.Nexs, Exsf.Exs);

	// 代表日の毎時計算結果のファイル出力
	Eeprinth(Daytm, Simc, r.Flout, Rmvls, Exsf, M.Mpath, Eqsys, Wd)

	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "xxxmain 6\n")
	}

	if Daytm.Ddpri != 0 {
		// 室の日集計、月集計
		Roomday(Simc, Daytm.Mon, Daytm.Day, day, Daytm.Ttmm, Rmvls.Room, Rmvls.Rdpnl)
		if Simc.Helmkey {
			Helmdy(Simc, day, Rmvls.Room, &Rmvls.Qetotal)
		}

		Compoday(Simc, Daytm.Mon, Daytm.Day, day, Daytm.Ttmm, Eqsys)
		/**   if (Nqrmpri > 0)  **/
		Qrmsum(Simc, Daytm.Day, Rmvls.Room, Rmvls.Qrm, Rmvls.Trdav, Rmvls.Qrmd)

		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "xxxmain 7\n")
		}

		// 気象データの日集計、月集計
		Wdtsum(Daytm.Mon, Daytm.Day, day, Daytm.Ttmm, Wd, Exsf.Exs, &r.Wdd, &r.Wdm, r.Soldy, r.Solmon, Simc)
	}
	if Simc.Debug {
		fmt.Fprintf(Simc.stdout(), "xxxmain 8\n")
	}

	if Simc.Debug {
		Rmvls.xprtwsrf(Simc.stdout())
		Rmvls.xprrmsrf(Simc.stdout())
		Rmvls.xprtwall(Simc.stdout())
	}
}

// shadowStep は外部障害物による日影・日射量を計算し、壁体に反映する。
// C版 e79.c の時刻ループ内の `if (bdpn != 0)` ブロック(KAGExSUN からの移植部分)に
// 相当する(Go 独自の補助関数)。
func (r *simRun) shadowStep(day, mt int) {
	Simc, M := r.Simc, r.M
	Rmvls := M.Rmvls
	Wd := &M.Wd
	Daytm := &Simc.Daytm
	sh := r.sh
	op, lp, mp := sh.op, sh.lp, sh.mp
	uop, ulp, ullp, ulmp := sh.uop, sh.ulp, sh.ullp, sh.ulmp
	wap, wip, gp := sh.wap, sh.wip, sh.gp
	fp1, fp2, fp3 := sh.fp1, sh.fp2, sh.fp3

	MATINIT_sum(op)
	MATINIT_sum(mp)
	MATINIT_sum(lp)

	ls := -Wd.Sw
	ms := -Wd.Ss
	ns := Wd.Sh

	if Wd.Sh > 0.0 {

		// 110413 higuchi add 下の条件
		if r.dcnt == 1 {

			for j := range op {

				wap[j] = 0.0
				for i := 0; i < op[j].wd; i++ {
					wip[j][i] = 0.0
				}
				CINC(op[j], ls, ms, ns, &sh.co)
				if sh.co > 0.0 {
					SHADOW(j, M.DE, ls, ms, ns, uop[j], ulp[j], op[j], op, lp, &wap[j], wip[j], day, Simc.msg())
				} else {
					op[j].sum = 1.0
					for i := 0; i < op[j].wd; i++ {
						op[j].opw[i].sumw = 1.0
					}
				}
			}
			//fmt.Printf("dcnt1=%d\n",dcnt) ;
			DAINYUU_SMO2(op, mp, r.Sdstr, r.dcnt, mt)

			// 20170426 higuchi add 条件追加
			if Simc.Runtime.DayprnNow {
				// 陰面積の出力
				shadow_printf(fp1, Daytm.Mon, Daytm.Day, Daytm.Time, mp)
			}

		} else {
			//fmt.Printf("dcnt2=%d\n",dcnt) ;
			DAINYUU_SMO2(op, mp, r.Sdstr, r.dcnt, mt)
			// 20170426 higuchi add 条件追加
			if Simc.Runtime.DayprnNow {
				// 陰面積の出力
				shadow_printf(fp1, Daytm.Mon, Daytm.Day, Daytm.Time, mp)
			}
		}

		//SHADSTR *Sdstrd;
		//Sdstrd = Sdstr;
		//for (i = 0; i < mpn; i++, Sdstrd++)
		//{
		//  int m;
		//  for (m = 0; m < mtb; m++)
		//      printf("Sdstr[%d].sdsum[%d]=%f\n", i, m, Sdstrd->sdsum[m]);
		//}
	}

	// 20170426 higuchi add 条件追加
	if Simc.Runtime.DayprnNow {
		cfprintf(fp2, "%d %d %5.2f\n", Daytm.Mon, Daytm.Day, Daytm.Time)
		cfprintf(fp3, "%d %d %5.2f\n", Daytm.Mon, Daytm.Day, Daytm.Time)
	}

	// 20170426 higuchi add 引数追加 dayprn,monten
	OPIhor(Simc, fp2, fp3, mp, lp, Wd, ullp, ulmp, gp, day, M.Monten)
	for i := range Rmvls.Sd {
		if Rmvls.Sd[i].Sname != "" {
			for j := range mp {
				if Rmvls.Sd[i].Sname == mp[j].opname {
					Rmvls.Sd[i].Fsdw = mp[j].sum
					//fmt.Printf("Sd->Fswd=%f\n", Rmvls.Sd[i].Fsdw)
					Rmvls.Sd[i].Idf = mp[j].Idf
					Rmvls.Sd[i].rn = mp[j].Reff
					//fmt.Printf("Sd->ali=%f\n", Rmvls.Sd[i].ali)
					break
				}
			}
		}
	}
}

// vavLoop は VAV・弁の風量/流量が収束するまで、流量計算・室と設備の係数計算・
// システム方程式の収束計算を繰り返す。C版 e79.c の時刻ループ内の
// `for (j = 0; j < VAV_Count_MAX; j++)` に相当する(Go 独自の補助関数)。
func (r *simRun) vavLoop(nday, day, mt int) {
	Simc, M := r.Simc, r.M
	Exsf := &M.Exsf
	Rmvls := M.Rmvls
	Eqsys := M.Eqsys
	Wd := &M.Wd

	/*---- Satoh Debug VAV  2000/12/6 ----*/
	// ここから: VAV 計算繰り返しループ
	for j := 0; j < r.VAV_Count_MAX; j++ {
		// ctx による中断の確認(VAV の繰り返しごと。Go 独自。反復1回は系の方程式を
		// 解くほど重いので毎回確認しても計算時間に影響しない)
		if j > 0 {
			Simc.cancel.check()
		}
		if Simc.Debug {
			fmt.Fprintf(Simc.stdout(), "\n\n====== VAV LOOP Count=%d ======\n\n\n", j)
		}
		if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
			cfprintf(Simc.Ferr, "\n\n====== VAV LOOP Count=%d ======\n\n\n", j)
		}

		VAVreset := 0
		Valvreset := 0

		// ポンプ流量設定（太陽電池ポンプのみ
		Eqsys.Pumpflow(Simc)

		if Simc.Debug {
			fmt.Fprintln(Simc.stdout(), "<<main>> Pumpflow")
		}

		if Simc.Dayprn[day] != 0 && Simc.Ferr != nil {
			fmt.Fprintln(Simc.Ferr, "<<main>> Pumpflow")
		}

		Pflow(Simc, M.Mpath, Wd)

		if Simc.Debug {
			fmt.Fprintln(Simc.stdout(), "<<main>> Pflow")
		}

		if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
			fmt.Fprintln(Simc.Ferr, "<<main>> Pflow")
		}

		/************
		eloutprint(0, Nelout, Elout, Compnt);
		***********/

		Sysupv(Simc, M.Mpath, Rmvls)

		if Simc.Debug {
			fmt.Fprintln(Simc.stdout(), "<<main>> Sysupv")
		}

		if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
			fmt.Fprintln(Simc.Ferr, "<<main>> Sysupv")
		}

		/*****
		elinprint(0, Compnt, Elout, Elin);
		***********/

		for i := range Rmvls.Room {
			Rmvls.Emrk[i] = false // C版 '!'
		}

		for n := range Rmvls.Sd {
			Rmvls.Sd[n].mrk = false // C版 '!'
		}

		// システム使用機器特性式係数の計算
		Eqsys.Mecscf(Simc)

		if Simc.Debug {
			fmt.Fprintln(Simc.stdout(), "<<main>> Mecscf")
		}

		/*======higuchi update 070918==========*/
		eeroomcf(Simc, Wd, Exsf, Rmvls, nday, mt)
		/*=====================================*/

		if Simc.Debug {
			fmt.Fprintln(Simc.stdout(), "<<main>> eeroomcf")
		}

		/*   作用温度制御時の設定室内空気温度  */
		Rmotset(Simc, Rmvls.Room)
		if Simc.Debug {
			fmt.Fprintln(Simc.stdout(), "<<main>> Rmotset End")
		}

		/* 室、放射パネルのシステム方程式作成 */
		Roomvar(Rmvls.Room, Rmvls.Rdpnl, Simc.msg())

		if Simc.Debug {
			fmt.Fprintln(Simc.stdout(), "<<main>> Roomvar")
			eloutprint(Simc.stdout(), 1, M.Elout, M.Compnt)
			elinprint(Simc.stdout(), 1, M.Compnt, M.Elout, M.Elin)
		}

		if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
			cfprintf(Simc.Ferr, "<<main>> Roomvar\n")
			eloutfprint(Simc.Ferr, 1, M.Elout, M.Compnt)
			elinfprint(Simc.Ferr, 1, M.Compnt, M.Elout, M.Elin)
		}
		//eloutprint(1, Nelout, Elout, Compnt);

		//hcldmodeinit(&Eqsys);

		// 収束計算
		// C版 e79.c と同じくループカウンタ i をループ外で保持し、ループ後の
		// 未収束判定(i == LOOP_MAX)に使う。break で抜けた場合は i < LOOP_MAX、
		// 回り切った場合は i == LOOP_MAX となる。
		var i int
		for i = 0; i < r.LOOP_MAX; i++ {
			// ctx による中断の確認(収束計算の反復ごと。Go 独自)
			if i > 0 {
				Simc.cancel.check()
			}
			if i == 0 {
				hcldwetmdreset(Eqsys)
			}

			if Simc.Debug {
				fmt.Fprintf(Simc.stdout(), "再計算が必要な機器のループ %d\n", i)
			}

			if Simc.Runtime.DayprnNow && Simc.Ferr != nil {
				cfprintf(Simc.Ferr, "再計算が必要な機器のループ %d\n\n\n", i)
			}

			LDreset := 0
			DWreset := 0
			TKreset := 0
			BOIreset := 0
			Evacreset := 0
			PCMfunreset := 0

			/********************************
			if ( TKreset > 0 )
			fmt.Printf("<< main >> nday=%d mt=%d  tt=%d mm=%d TKreset=%d\n",
			nday, mt, tt, mm, TKreset );
			****************************/

			// 蓄熱槽特性式係数
			Stankcfv(Eqsys.Stank, Simc.msg())

			// 特性式の係数
			Hcldcfv(Eqsys.Hcload, Simc.msg())

			// システム方程式の作成およびシステム変数の計算
			Syseqv(Simc, M.Elout, &r.Syseq)

			Sysvar(M.Compnt)

			// 室温・湿度計算結果代入、室供給熱量計算
			// およびパネル入口温度代入、パネル供給熱量計算
			Roomene(Rmvls, Rmvls.Room, Rmvls.Rdpnl, Exsf, Wd, Simc.msg())

			// 室負荷の計算
			Roomload(Rmvls.Room, &LDreset)

			// PCM家具の収束判定
			PCMfunchk(Simc, Rmvls.Room, Wd, &PCMfunreset)

			// 壁体内部温度の計算と収束計算のチェック
			if Rmvls.Pcmiterate {
				PCMwlchk(Simc, i, Rmvls, Exsf, Wd, &LDreset)
			}

			// 供給熱量、エネルギーの計算
			Boiene(Eqsys.Boi, &BOIreset, Simc.msg())

			// 冷却熱量/加熱量、エネルギーの計算
			Refaene(Eqsys.Refa, &LDreset, Simc.msg())

			// 空調負荷の計算
			Hcldene(Eqsys.Hcload, &LDreset, Wd, Simc.msg())

			// 供給熱量の計算
			Hccdwreset(Eqsys.Hcc, &DWreset, Simc.msg())

			// 槽内水温、水温分布逆転の検討
			Stanktss(Eqsys.Stank, &TKreset)

			// 内部温度、熱量の計算
			Evacene(Eqsys.Evac, &Evacreset)

			if BOIreset+LDreset+DWreset+TKreset+Evacreset+PCMfunreset == 0 {
				break
			}
		}

		if i == r.LOOP_MAX {
			fmt.Fprintf(Simc.stdout(), "収束しませんでした。 MAX=%d\n", r.LOOP_MAX)
		}

		// 供給熱量の計算
		Hccene(Eqsys.Hcc)

		// 風量の計算
		VAVene(Simc, Eqsys.Vav, &VAVreset)
		Valvene(Simc, Eqsys.Valv, &Valvreset)

		if VAVreset == 0 && Valvreset == 0 {
			break
		}

		// カウントアップ
		Eqsys.VAVcountinc()
		Eqsys.Valvcountinc()

		// 風量が変わったら電気蓄熱暖房器の係数を再計算
		Stheatcfv(Simc, Eqsys.Stheat)
	}
	// ここまで: VAV 計算繰り返しループ
}

/*
Newbekt (New Bekt Object)

この関数は、日影計算や日射量計算で用いられる「bekt」構造体を初期化します。
「bekt」構造体は、ある面から見た他の面の相対的な位置関係を格納するために用いられます。

建築環境工学的な観点:
- **幾何学的関係のモデル化**: 建物の日影や日射は、
  建物や周囲の障害物の幾何学的関係によって決まります。
  この関数は、`ps`（位置関係を示す行列）を初期化することで、
  ある面から見た他の面の相対的な位置関係をモデル化します。
- **日影計算の基礎**: `uop`（opから見たopの位置）、`ulp`（opから見たlpの位置）、
  `ullp`（lpから見たlpの位置）、`ulmp`（lpから見たmpの位置）といった`bekt`構造体は、
  日影計算において、太陽光線が障害物によって遮られるかどうかを判定するために用いられます。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func Newbekt(op []*P_MENN) *bekt {
	uop := new(bekt)
	uop.ps = make([][]float64, len(op))
	for j := range op {
		uop.ps[j] = make([]float64, len(op[j].P))
	}
	return uop
}

/*
matiniti (Matrix Initialization for Integer Array)

この関数は、整数型の配列`A`の全ての要素をゼロに初期化します。

建築環境工学的な観点:
- **データ初期化の重要性**: シミュレーションでは、
  計算の開始前に全ての変数を既知の状態に初期化することが重要です。
  これにより、過去の計算結果が現在の計算に影響を与えたり、
  未定義の値によるエラーが発生したりするのを防ぎます。
- **カウンタやフラグのリセット**: この関数は、
  例えば、日影計算における日影の有無を示すフラグや、
  特定のイベントの発生回数をカウントするカウンタなどをリセットする際に用いられます。

この関数は、シミュレーションの正確性と安定性を確保するための基本的な役割を果たします。
*/
func matiniti(A []int, N int) {
	for i := 0; i < N; i++ {
		A[i] = 0
	}
}

/*
P_MENNinit (P_MENN Initialization)

この関数は、`P_MENN`構造体の配列を初期化します。
`P_MENN`構造体は、日影計算や日射量計算で用いられる「受光面（Opening Plane, OP）」や
「被受照面（Light-Receiving Plane, LP）」の幾何学的情報を格納するために用いられます。

建築環境工学的な観点:
- **幾何学的モデルの準備**: 建物の日射環境をシミュレーションする前に、
  窓、壁、日よけ、障害物などの幾何学的情報を格納するデータ構造を準備します。
  この関数は、`NewP_MENN`関数を呼び出すことで、
  各`P_MENN`構造体をデフォルト値で初期化します。
- **日影計算と日射量計算の基礎**: これらの構造体は、
  太陽位置と組み合わせて、
  窓面への影の形状と面積、
  および各表面への日射入射量を計算するために用いられます。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func P_MENNinit(_pm []*P_MENN) {
	for i := range _pm {
		_pm[i] = NewP_MENN()
	}
}

/*
NewP_MENN (New P_MENN Object)

この関数は、新しい`P_MENN`構造体を初期化します。
`P_MENN`構造体は、日影計算や日射量計算で用いられる「受光面（Opening Plane, OP）」や
「被受照面（Light-Receiving Plane, LP）」の幾何学的情報を格納するために用いられます。

建築環境工学的な観点:
- **幾何学的パラメータの初期化**: `P_MENN`構造体は、
  - `opname`: 面の名称。
  - `rgb`: 面の色（RGB値）。
  - `faiwall`: 壁面への日射入射角特性。
  - `wd`: 窓の数。
  - `exs`: 外部日射面の種類。
  - `grpx`: 前面地面の代表点までの距離。
  - `faia`, `faig`: 天空に対する形態係数、地面に対する形態係数。
  - `sum`: 影面積。
  - `ref`, `refg`: 面の反射率、前面地面の反射率。
  - `wa`, `wb`: 面の方位角、傾斜角。
  - `Ihor`, `Idre`, `Idf`, `Iw`: 水平、直達、拡散、全天日射量。
  - `Reff`, `rn`, `Te`, `Teg`: 有効放射率、夜間放射、相当外気温度、相当地面温度。
  - `shad`: 年間を通じた日影の有無。
  - `alo`, `as`, `Eo`: 外表面熱伝達率、日射吸収率、放射率。
  - `sbflg`: 日よけフラグ。
  - `P`: 頂点座標(頂点数は len(P))。
  - `opw`: 窓のデータ。
  といった、日影計算や日射量計算に必要な様々な幾何学的・熱的・光学的パラメータを格納します。
  これらのパラメータをデフォルト値で初期化することで、
  後続のデータ入力や計算が正しく行われるための準備が整います。

この関数は、建物の日射環境を正確にモデル化し、
日射熱取得の抑制、冷房負荷の軽減、
昼光利用の最適化、および日影計算を行うための重要な役割を果たします。
*/
func NewP_MENN() *P_MENN {
	pm := new(P_MENN)
	pm.opname = ""
	matinit(pm.rgb[:], 3)
	pm.faiwall = nil // MP面だけが使う。面数が確定してから Entry で確保する
	pm.wd = 0
	pm.exs = 0
	pm.grpx, pm.faia, pm.faig, pm.grpfaia, pm.sum, pm.ref, pm.refg, pm.wa, pm.wb = 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0
	pm.Ihor, pm.Idre, pm.Idf, pm.Iw, pm.Reff, pm.rn, pm.Te, pm.Teg = 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0
	pm.shad = newPMENNShad()
	pm.Eo = 0.0
	pm.sbflg = 0
	pm.P, pm.opw = nil, nil
	return pm
}

// newPMENNShad は P_MENN.shad(通日 1〜365 を添字とする日射遮蔽率)の領域を
// 0 で初期化して確保する。
func newPMENNShad() []float64 {
	return make([]float64, 366)
}
