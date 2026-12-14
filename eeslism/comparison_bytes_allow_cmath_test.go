//go:build cmath

// TestComparisonBytes の許可リスト: C の libm を cgo で呼ぶ場合(-tags cmath)
package eeslism

// comparisonByteAllowLibm は -tags cmath では空。libm の差が無くなると、既定のビルドで
// 許可している差(comparison_bytes_allow_libm_test.go)はすべて消え、比較できる全入力の .es が
// C版とバイト一致する(2026-12 確認)。ここに何かを足す必要が出たら、それは libm 以外の
// 原因による C版との不一致なので、まず原因を調べること。
var comparisonByteAllowLibm []byteAllowEntry
