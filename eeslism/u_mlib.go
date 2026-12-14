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

// spcheatWarn は Spcheat の値を返す。未知の流体なら入力エラー(終了コード 1)で止める。
//
// C版 spcheat は `xxx <spcheat> xxx xxx fluid='?'` を表示して比熱 -9999 で計算を続ける。
// 未知の流体は SYSPTH の `-f` に W・A・a 以外を書いたときに起きる
// (経路の要素の流体は SYSPTH の -f から決まる)。
func spcheatWarn(ferr msgOut, fluid FliudType) float64 {
	C, err := Spcheat(fluid)
	if err != nil {
		inputErrorExit(ferr, "<spcheat>",
			fmt.Sprintf("fluid='%c' 流体の種類が不明です(SYSPTH の -f には W(水)・A(空気。温度と湿度)・a(空気。温度のみ)のどれかを書きます)", fluid), 1)
	}
	return C
}
