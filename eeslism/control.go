/*
control.go (Control Logic Data Structures for Building Energy Simulation)

このファイルは、建物のエネルギーシミュレーションにおける制御ロジックを定義するためのデータ構造を提供します。
これらの構造体は、空調システム、熱源設備、換気システムなどの運転制御をモデル化するために用いられます。

建築環境工学的な観点:
- **制御ロジックのモデル化**: 建物のエネルギー消費量や室内環境は、
  空調システムなどの運転制御によって大きく左右されます。
  このファイルで定義される`CONTL`、`CTLIF`、`CTLTYP`、`CTLST`、`VPTR`などの構造体は、
  - **条件分岐**: 特定の条件（例: 室温が設定値を超えた場合）に基づいて運転モードを切り替える。
  - **比較演算**: 温度、湿度、流量などの変数を比較する。
  - **変数へのポインター**: 制御対象となる変数（例: 室温、設定温度）にアクセスする。
  といった制御ロジックを柔軟に記述することを可能にします。
- **省エネルギー運転の実現**: 適切な制御ロジックをモデル化することで、
  - **デマンド制御**: 実際の熱負荷に応じて機器の運転を調整し、無駄なエネルギー消費を削減します。
  - **最適制御**: 快適性を維持しつつ、エネルギー消費を最小化する運転戦略を検討します。
  - **スケジュール運転**: 時間帯や曜日、季節に応じた運転モードの切り替えを可能にします。
- **快適性の維持**: 室内温度や湿度などの環境変数を目標値に維持するための制御をモデル化することで、
  居住者の快適性を確保できます。
- **システム統合**: これらの制御構造は、
  建物の様々な設備システム（空調、換気、熱源など）を統合的に制御し、
  建物全体のエネルギーマネジメント戦略を評価するための基盤となります。

このファイルは、建物のエネルギーシミュレーションにおいて、
複雑な制御ロジックを正確にモデル化し、
省エネルギー、快適性、および運用効率の向上を図るための重要な役割を果たします。
*/
package eeslism

type VPtrType rune

const (
	VAL_CTYPE    VPtrType = 'v' // 設定値 (float64)
	SW_CTYPE     VPtrType = 's' // 切替状態(ControlSWType)
	MAIN_CPTYPE  VPtrType = 'M' // CTLPATH.Mpath (*MPATH)
	LOCAL_CPTYPE VPtrType = 'L' // CTLPATH.Plist (*PLIST)
)

type CONTL struct {
	Type      byte // 条件付き 'c', 無条件 ' '
	Lgv       int  // True:1、False:0
	Cif       *CTLIF
	AndCif    *CTLIF
	AndAndCif *CTLIF
	OrCif     *CTLIF
	Cst       *CTLST
}

// union V or S alternative
type CTLTYP struct {
	V *float64
	S *ControlSWType
}

// ControlIf
type CTLIF struct {
	// 演算対象の変数の型
	Type VPtrType // 'v' or 's'

	// 演算の種類
	Op byte // 比較演算の種類: 'g' for  ">",  'G' for ">=", 'l' for "<",  'L' for "<=", '=' for "==" and 'N' for "!="

	// 演算対象の変数
	Nlft int    // 演算対象の左変数の数 1 or 2. 1の場合はLft1のみ使用し、2の場合はLft1とLft2の使用する。
	Lft1 CTLTYP // 左辺その1
	Lft2 CTLTYP // 左辺その2
	Rgt  CTLTYP // 右辺
}

// CTLST は CONTL の代入 `<左辺>=<右辺>`。Contlschdlr が毎時刻
// `*Lft.V = *Rgt.V`(または `*Lft.S = *Rgt.S`)を実行する。
//
// 左辺(代入先)に書けるのは**制御用の設定値・切替状態だけ**(VPTR.Assignable)。
// 【C版との意図的な相違】C版は左辺の名前が解決できればモデルの任意の変数に
// 代入するが、Go版は次の許可リスト以外を構築時エラーにする(buildContl が
// `<Contrldata>` を出して Cst=nil にし、計算は続行する。名前が解決できない
// ときと同じ扱い)。条件式・右辺(読む側)には従来どおり何でも書ける。
//
// 代入できるもの(左辺の名前解決は ctlvptr / loadptr):
//
//   - 経路の切替 MPATH.Control(<経路名> / <経路名>_control、pathvptr)。
//     末端経路の PLIST.Control も制御用だが、pathvptr は末端経路名に一致しても
//     err を返す(C版どおり)ので、左辺では名前の解決に失敗する
//   - 機器の運転切替 ELOUT[0].Control(<機器名> / <機器名>_control、compntvptr。
//     STHEAT は COMPNT.Control、VAV/VWV は vavswptr の _control も同じ先)
//   - 冷暖切替 REFA / HCLOAD / VAV の Chmode(<機器名>_chmode、refaswptr /
//     hcldswptr / vavswptr)
//   - 弁開度 VALV.X(<弁名> / <弁名>_value、compntvptr / valv_vptr)
//   - LOAD 指定時の負荷計算設定値: BOI / REFA の Toset、HCLOAD の Toset / Xoset、
//     PIPE の Toset / Xoset、RDPNL の Toset、ROOM の rmld.Tset / Xset
//     (loadptr → boildptr, refaldptr, hcldptr, pipeldsptr, rdpnlldsptr, roomldptr)。
//     Toset / Xoset はこの LOAD 系だけが返す(*swptr / *vptr は返さない)
//
// 構築時エラーになるもの(名前は解決でき、条件式・右辺では読める):
//
//   - 設定値/切替スケジュールの現在値 Schdl.Val / Schdl.Isw(ctlvptr)。
//     C版で書き換えると次の Eeschdlr まで値が残るが、同じ時刻に Eeschdlr の中で
//     既に読んだモデル(Windowschdlr / Vtschdlr / Aichschdlr)には反映されず、
//     Contlschdlr より後で読むモデル(PLIST.Go、BOICA.Qo、Qischdlr 等)とで
//     同一時刻内に値が食い違う
//   - 気象 Wd.T / X / RH / H / Twsup / Ihor(Ta, xa, RHa, ha, Twsup, Ihol)、
//     外表面 EXSF.Idre / Idf / Iw、VCFILE の読込値 TLIST.Fval[0](vcfptr)、
//     集熱器の相当外気温度 COLL.Te(CalcControlStatus が毎時刻計算する)
//   - 計算状態: ROOM.Tr / xr / RH / PMV / Tsav / Tot / hr、RMSRF.Ts / Tmrt / Tcole
//     (roomvptr)、ELOUT.Sysv(<機器名>_Taout / _xout / _Twout)、
//     PIPE.Tout / Hout / Xout / RHout、STANK.Tssold、STHEAT.Tsold、
//     DESI.Tsold / Xsold / RHold、COLL.Tcb、RDPNL.sd[0].Tcole、PLIST.G、
//     LOAD 指定時の <室>_<面>_Ts(roomldptr が実際の RMSRF.Ts を指す。
//     rmld.Tset が設定されず設定値として機能しない。roomldptr 参照)。
//     前時刻値(Tssold / Tsold / *old)に書くと状態そのものが壊れる
//
// カタログ値(機器特性)を指す左辺は無い。
type CTLST struct {
	Type VPtrType
	Path CTLPATH // 切替状態を設定したとき連動させる経路 (C版 pathtype / path)
	Lft  CTLTYP
	Rgt  CTLTYP
}

// VPTR は制御・スケジュールから参照する変数へのポインタ。
//
// C版の VPTR は `char type; void *ptr;` で、ptr の実体は type に応じて
// double* (VAL_CTYPE) か char* (SW_CTYPE) のどちらか。Go版では void* を
// 型ごとのフィールドに分ける(使うのはどちらか一方)。
//
// Type は残している。名前解決に失敗して Type だけ決まりポインタが nil の
// 場合や、Type が未設定(' ')の場合があり、また CTLIF.Type / CTLST.Type へ
// そのまま伝播して実行時の V/S の選択に使われるため、ポインタの有無からは
// 復元できない。利用側は従来どおり Type を見て V か S を読む。
//
// V / S はモデル内の変数(気象・スケジュール現在値・機器や室の状態等)の
// アドレスで、読む側にとっては毎時刻変わる値になる。CONTL の左辺として
// 書き込み先にできるのは Assignable が真のもの(制御用の設定値・切替状態)
// だけで、それ以外は buildContl が構築時エラーにする(一覧は CTLST 参照)。
type VPTR struct {
	Type VPtrType
	V    *float64       // VAL_CTYPE の参照先
	S    *ControlSWType // SW_CTYPE の参照先

	// Assignable は V / S が CONTL の左辺(代入先)として書いてよい
	// 「制御用の設定値・切替状態」かどうか(CTLST 参照)。C版には無い。
	// ctlvptr / kynameptr / 各 *vptr / loadptr 系が名前を解決するときに
	// キーごとに設定する。条件式・右辺(読む側)では見ない。
	Assignable bool
}

// CTLPATH は制御の左辺が経路の切替状態だったときの経路自身への参照。
//
// C版では VPTR を流用し (type = MAIN_CPTYPE / LOCAL_CPTYPE, ptr = MPATH* / PLIST*)、
// CTLST.pathtype / path に格納していた。Contlschdlr は Type を見て
// Mpath か Plist を使う。
//
// STHEAT の `control` は C版同様 Type = 's' を返すが、Contlschdlr は
// 's' を扱わないため参照先(STHEAT)は保持しない。
type CTLPATH struct {
	Type  VPtrType // MAIN_CPTYPE / LOCAL_CPTYPE (STHEAT は 's'、未設定は ' ')
	Mpath *MPATH   // Type == MAIN_CPTYPE のとき
	Plist *PLIST   // Type == LOCAL_CPTYPE のとき
}