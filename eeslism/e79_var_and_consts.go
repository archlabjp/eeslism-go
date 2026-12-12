/*
e79_var_and_consts.go (Global Variables and Constants for Building Energy Simulation)

このファイルは、建物のエネルギーシミュレーション全体で共通して使用されるグローバル変数と定数を定義します。
これらの定数や変数は、熱計算の基礎となる物理定数、シミュレーションの制御パラメータ、
およびデバッグフラグなどを統一的に管理するために用いられます。

建築環境工学的な観点:
- **物理定数**: 熱計算や流体計算において、
  - `Sgm`: ステファン・ボルツマン定数 [W/(m2・K4)]。放射熱伝達の計算に用いられます。
  - `Ca`: 空気の定圧比熱 [J/(kg・K)]。顕熱計算に用いられます。
  - `Cv`: 水蒸気の定圧比熱 [J/(kg・K)]。潜熱計算に用いられます。
  - `Roa`: 空気の密度 [kg/m3]。流量から質量流量への変換などに用いられます。
  - `Cw`: 水の比熱 [J/(kg・K)]。水系の熱計算に用いられます。
  - `Row`: 水の密度 [kg/m3]。
  - `Ro`: 水の蒸発潜熱 [J/kg]。潜熱計算に用いられます。
  - `G`: 重力加速度 [m/s2]。
  - `ALO`: 外表面熱伝達率のデフォルト値 [W/(m2・K)]。
  - `UNIT`: 単位系（SI単位系など）。
  - `PI`: 円周率。
    これらの定数は、シミュレーションの正確性と物理的な妥当性を確保するために重要です。

- **シミュレーション制御パラメータ**:
  - `DTM`: 時間ステップの長さ [秒]。シミュレーションの細かさを決定します。
  - `Cff_kWh`: エネルギー単位変換係数（ジュールからkWhへ）。
  - `VAVCountMAX`: VAVシステムの収束計算の最大反復回数。

- **デバッグと出力制御**:
  - `DEBUG`: デバッグモードのON/OFFを切り替えるフラグ。
  - `dayprn`: 日ごとの詳細出力のON/OFFを切り替えるフラグ。
  - `SETprint`: SET（作用温度）の出力のON/OFFを切り替えるフラグ。
    これらのフラグは、シミュレーションの実行中に詳細な情報を取得し、
    モデルの検証や問題の特定を効率的に行うために用いられます。
  - **共通データ**: `Fbmlist`（壁材料リストファイル名）など、
    複数のモジュールで共有されるファイル名やデータが定義されます。

このファイルは、建物のエネルギーシミュレーションの基盤を形成し、
計算の正確性、安定性、および保守性を向上させるための重要な役割を果たします。
*/
package eeslism

const (
	ALO = 23.0

	// Uncomment these lines if you want to use these constants
	// MAXBDP  = 100
	// MAXOBS  = 100
	// MAXTREE = 10 // Maximum number of trees
	// MAXPOLY = 50

	UNIT = "SI"
	FNAN = -999.0
	INAN = -999
)

var (
	// PI は C版 e79.c の `double PI = 3.141592654;` に対応する。
	// C版では double 型のグローバル変数であり、PI/180. 等は実行時に double で
	// 演算される。Go の型なし定数にすると定数式が任意精度で畳み込まれ、
	// また math.Pi とは値そのものが異なるため、C版と同じく float64 変数とする。
	PI = 3.141592654

	// M_pai は C版 MODEL.h の `#define M_pai 3.14159265` に対応する（PI と値が異なる）。
	// 日影・座標系（COORDNT, CINC, ZAHYOU, GRPOINT, EOP, URA, RAND, MONTE_CARLO）と
	// 集熱壁の FNKc で使われる。
	//
	// C版の `#define M_rad M_pai/180.` は括弧なしのマクロなので、`x*M_rad` は
	// `x*M_pai/180.`、つまり `(x*M_pai)/180.` と左から評価される。
	// ビット一致のため Go では M_rad を定義せず、使用箇所で `x*M_pai/180.0` と
	// 展開形で書く（M_pai/180 を先に計算した値を掛けると丸めが変わる）。
	// 型なし定数にすると定数式が任意精度で畳み込まれるため float64 変数とする。
	M_pai = 3.14159265

	Sgm = 5.67e-8
	Ca  = 1005.0
	Cv  = 1846.0
	Roa = 1.29
	Cw  = 4186.0

	Row = 1000.0
	Ro  = 2501000.0

	G = 9.8

	DAYweek = [8]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun", "Hol"}
)

// 月の末日かどうかをチェックする
func IsEndDay(Mon, Day, Dayend, SimDayend int) bool {
	Nde := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	nday := SimDayend
	if nday > 365 {
		nday -= 365
	}
	if Day == Nde[Mon-1] || Dayend == nday {
		return true
	}

	return false
}

// ResetGlobalState はグローバル変数を初期状態にリセットします。
// テスト間での状態分離を確保するためにテストで使用されます。
func ResetGlobalState() {
	// 現在リセットすべきパッケージ変数は無い。
	// ログ・エラーメッセージ(Eprint / Errprint)の出力先は実行ごとの SIMCONTL.Ferr が持ち、
	// ログファイルは Eeflclose(正常終了時)または Entry の defer(エラー返却・panic 時)が
	// 閉じる。ここで閉じると並行実行中の別の Entry のログファイルを閉じてしまうため閉じない。
}
