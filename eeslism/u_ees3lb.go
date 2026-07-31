package eeslism

import (
	"fmt"
	"unicode"
)

// 文字列s が数値かどうかの判定
func isstrdigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if !unicode.IsDigit(rune(s[i])) {
			if s[i] != '.' && s[i] != '-' && s[i] != '+' {
				return false
			}
		}
	}
	return true
}

/* 入力データエラーの出力 */
func Errprint(err int, key string, s string) {
	if err != 0 {
		fmt.Printf(ERRFMTA, key, s)
		if Ferr != nil {
			fmt.Fprintf(Ferr, ERRFMTA, key, s)
		}
	}
}

func Eprint(key string, s string) {
	fmt.Printf(ERRFMTA, key, s)
	if Ferr != nil {
		fmt.Fprintf(Ferr, ERRFMTA, key, s)
	}
}

/* データの記憶域確保時のエラー出力 */
func Ercalloc(n int, errkey string) {
	s := fmt.Sprintf(" -- calloc   n=%d", n)
	Eprint(errkey, s)
}

/*
Preexit は致命的エラー直前の後始末を行う。C版 `preexit()` (`lib/u_ees3lb.c`) に対応する。

C版の挙動:

	void preexit(void) {
	    extern int NSTOP;
	    printf("Press Hit Return Key .......\n");
	    if (NSTOP == 0) getchar();   // キー入力を待って呼び出し元へ戻る
	    else             exit(1);    // -nstop 指定時は待たずに終了
	}

`NSTOP` は既定 0 で、コマンドライン引数 `-nstop`（および `-` で始まる未知の引数）が
与えられたときだけ 1 になる（`e79.c` の引数解析）。つまり C版の既定は
「メッセージを表示してキー入力を待つ」であり、これはコンソールが即座に閉じる
GUI 起動でエラーメッセージを読めるようにするための配慮である。

Go版の挙動（意図的な差異）:

キー入力待ちは行わない。C版の `-nstop` を常時有効にしたのと同じ状態にあたる。
`os.Stdin.Read` はライブラリ利用時・サーバ利用時にプロセスをハングさせるため
残せない（テスト自動化でも同じ理由で障害になっていた）。

エラー表示と異常終了という本来の役割は変わらない。エラー内容は呼び出し側が
直前に `Eprint` で表示しており、終了は呼び出し側が直後の `os.Exit(EXIT_xxx)` で
行うため、C版より詳細な終了コードが保たれる。

CLI 挙動の変更点: 従来はエラー発生時に "Press Hit Return Key ......." を表示して
入力待ちで停止していたが、今後は即座に終了する。ターミナルから実行していない場合、
エラーメッセージを読む前にウィンドウが閉じる可能性がある。
*/
func Preexit() {
	// キー入力待ちは行わない（上記コメント参照）。
	// 終了処理は呼び出し側の os.Exit(EXIT_xxx) に委ねる。
}

func Lineardiv(A, B, dt float64) float64 {
	return A + (B-A)*dt
}

// ttmmから1時間間隔の時刻へ変換する関数
// 0:01～1:00を1時（ここでは配列番号として0～23にしている）とする
func ConvertHour(ttmm int) int {
	tt := int(mathFloor(float64(ttmm-1) / 100.))
	return tt
}
