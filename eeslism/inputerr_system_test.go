package eeslism

import "testing"

// SYSCMP・CONTL の入力の誤りを入力エラー(終了コード 1)で止めることの回帰テスト。
//
// これらの検査は、もともとファジングの回帰ケース(entry_fuzz_regress_*_test.go)の期待値で
// 確かめていた。機器カタログ(EQPCAT)の誤りも入力エラーで止めるようになり、それらの壊れた入力は
// 先に読む EQPCAT で止まるようになったので、誤りが1つだけの入力でここに確かめる。
var inputErrSystemCases = []fuzzRegressCase{
	{
		name:     "SYSCMP_unknown_option",
		seed:     "boiler.txt",
		replace:  [][2]string{{"\tBoiler -c testboi ;\n", "\tBoiler -c testboi -zz ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Compodata> xxx Name=Boiler -zz: 不明な指定です\n",
		cNote:    "C は警告を出して読み捨て、直前のキーの値として次の語を読み続ける",
	},
	{
		name:     "SYSCMP_word_after_name",
		seed:     "boiler.txt",
		replace:  [][2]string{{"\tBoiler -c testboi ;\n", "\tBoiler testboi -c testboi ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Compodata> xxx Name=Boiler testboi: 要素名の後ろには -c や -type などの指定を書いてください\n",
		cNote:    "C は黙って読み捨てる",
	},
	{
		name:     "CONTL_unknown_word",
		seed:     "boiler.txt",
		replace:  [][2]string{{"\tHeatingPath=HeatingSchedule ;\n", "\tHeatingPath=HeatingSchedule ;\n\tFOO ;\n"}},
		wantCode: 1,
		wantOut:  "xxx <Contrldata> xxx FOO: CONTL に書けない語です",
		cNote:    "C は警告を出して読み捨てる",
	},
}

func TestEntry_InputErrSystem(t *testing.T) {
	runFuzzRegressCases(t, inputErrSystemCases)
}
