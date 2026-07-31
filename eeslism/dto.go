/*
dto.go (Data Transfer Object 層の共通定義)

このファイルは、EESLISM の入力データを「テキスト形式に依存しない Go の値」として
表現する DTO 層の共通部分を定義します。詳細な設計方針は doc/library_api_design.md
を参照してください。

# DTO 層の位置づけ

	.txt ──[parseXxx]──┐
	                   ├→ DTO ──[buildXxx]──→ 内部モデル ──[実行]
	利用者の Go コード ─┘

入力セクションごとに次の3つを用意します。

  - `XxxInput` 型 …… 入力ファイルの意味論をそのまま写した DTO
  - `parseXxx(section *EeTokens) *XxxInput` …… トークン列 → DTO(純粋な字句解析)
  - `buildXxx(in *XxxInput, ...)` …… DTO → 内部モデル(名前解決・既定値適用・派生量計算)

既存の C 版対応関数(`Exsfdata` など)は、この2つを順に呼ぶだけの合成関数になります。
テキスト経路とプログラム経路で `buildXxx` を共有することが最重要の設計判断であり、
横に別経路を生やしてはいけません(比較テストが新経路を検証できなくなるため)。

# ファイル配置と命名の規範

  - DTO の型定義は `dto_<section>.go`(小文字セクション名)に置く。
    C 版に対応するファイルが存在しない新規コードであることを、接頭辞 `dto_` で示す。
  - `parseXxx` / `buildXxx` は **C 版に対応する既存ファイル**(`Exsfdata` なら
    `eebslib.go`)の、元の関数の直下に置く。C 版 `.c` ファイルとの読み比べで
    ロジックを見失わないようにするため。
  - テストは `dto_<section>_test.go`。

# 安定性についての注意

DTO 型は将来の公開 API を見据えて exported にしていますが、**まだ流動的**です。
全セクションの DTO 化が完了し `Run(model)` 入口が用意されるまで、
フィールドの追加・改名・型変更が予告なく起こり得ます。

# 設計原則

  - 内部構造体(`EXSF` など)のフィールドをそのまま写さない。
    入力ファイルの意味論に対応する素直な Go の型にし、doc コメントに
    対応する .txt の記述と内部フィールド名を併記する。
  - DTO は参照ポインタを持たない。スケジュール参照は `&SCHDL.Val[k]` ではなく
    **スケジュール名の文字列**で保持し、`buildXxx` 側で名前解決する。
  - 「未指定」と「0 を指定」を区別する必要がある数値項目は `*float64` にする
    (既定値が文脈依存のため build 側でしか決められない)。
    これは参照ポインタではなく Optional の表現であり、上の原則と矛盾しない。
    JSON では `omitempty` により素直に省略される。
*/
package eeslism

// Float64Ptr は DTO の Optional な数値項目(`*float64`)を手で組み立てるための
// ヘルパ。`Tilt: Float64Ptr(24.2)` のように使う。
func Float64Ptr(v float64) *float64 {
	return &v
}

// IntPtr は DTO の Optional な整数項目(`*int`)を手で組み立てるためのヘルパ。
// `Ctype: IntPtr(3)` のように使う。
func IntPtr(v int) *int {
	return &v
}
