package eeslism

import (
	"fmt"
	"os"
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

// spcheatWarn は Spcheat の値を返す。未知の流体なら C版 spcheat と同じ文言
// (`xxx <spcheat> xxx xxx fluid='?'`)を標準出力と ferr(SIMCONTL.Ferr)に出し、
// C版と同じく -9999.0 を返す。
func spcheatWarn(ferr *os.File, fluid FliudType) float64 {
	C, err := Spcheat(fluid)
	EprintErr(ferr, err)
	return C
}
