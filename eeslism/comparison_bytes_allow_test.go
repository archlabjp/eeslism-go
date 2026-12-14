// TestComparisonBytes(comparison_bytes_test.go)の許可リスト: ビルドタグに依らない部分
package eeslism

// comparisonByteAllowlist は C版とバイト一致しないことを許す .es の一覧を返す。
//
// 各エントリは「基準値のキー・ファイル・差の区分・短い説明」。1つのファイルに複数の区分の差が
// あれば区分ごとに1エントリ置く。テストは差を区分に分け、登録の無い区分の差・区分に当てはまらない
// 差があれば FAIL、登録した区分の差が無くなれば(陳腐化)FAIL する。
//
// 構成:
//   - comparisonByteAllowCommon(このファイル): ビルドタグに依らないもの(C版基準値の欠陥)
//   - comparisonByteAllowLibm(comparison_bytes_allow_libm_test.go, !cmath): Go の math と
//     C の libm の最下位ビットの差に由来するもの。-tags cmath(C の libm を cgo で呼ぶ)では
//     全入力で .es が C版とバイト一致するので、cmath 版(comparison_bytes_allow_cmath_test.go)は空。
func comparisonByteAllowlist() []byteAllowEntry {
	out := append([]byteAllowEntry(nil), comparisonByteAllowCommon...)
	return append(out, comparisonByteAllowLibm...)
}

var comparisonByteAllowCommon = []byteAllowEntry{
	// 流量が未設定の病的な入力で、C版・Go版とも Pflow で exit 9。C版の基準値は _bdh.es 以外が
	// 0 バイトの残骸で、Go 版はそれらを出力しない(knownBaselineAnomalies 参照)。
	{"L2_equipment/vav_cooling/variants/simple_cooling_test", "simple_cooling_test_*.es", catCBroken,
		"exit 9 の残骸(0 バイト)。_bdh.es だけは一致する"},
}
