package eeslism

import (
	"fmt"
)

var mapCx = map[FliudType]float64{
	WATER_FLD: Cw, // 水の比熱
	AIRa_FLD:  Ca, // 空気の比熱
}

// 水、空気の比熱
//
// 未知の流体のとき、C版は Eprint("<spcheat>", ...) を出して -9999.0 を返す。
// Go版の Spcheat は出力先を持たない計算関数なので、-9999.0 とともに
// そのメッセージを *EprintError として返す。出力は呼び出し側(spcheatWarn)が行う。
func Spcheat(fluid FliudType) (float64, error) {
	C, ok := mapCx[fluid]
	if !ok {
		s := fmt.Sprintf("xxx fluid='%c'", fluid)
		return -9999.0, &EprintError{Key: "<spcheat>", Msg: s}
	}
	return C, nil
}

// spcheatWarn は Spcheat の値を返す。
//
// C版 spcheat は未知の流体のとき `xxx <spcheat> xxx xxx fluid='?'` を表示して比熱 -9999 で
// 計算を続ける。未知の流体が来るのは、SYSPTH の `-f` に W・A・a 以外を書いたときと、
// 機器の出入口がどの経路にもつながっていない(出口の流体が未設定 ' ' のまま)ときだが、
// Go 版はどちらも経路の構築(buildPath の -f の検査と pathConnectCheck)で入力エラーにして止める。
// ここに未知の流体が来るのは内部の不整合なので、計算を続けずに止める(入力の検査はしない)。
func spcheatWarn(ferr msgOut, fluid FliudType) float64 {
	C, err := Spcheat(fluid)
	if err != nil {
		inputErrorExit(ferr, "<spcheat>",
			fmt.Sprintf("fluid='%c' 流体の種類が不明です(内部エラー: 経路の流体 -f と機器の出入口のつながりは SYSPTH を読んだときに検査済みのはずです)", fluid), 1)
	}
	return C
}
