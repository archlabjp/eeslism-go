package eeslism

import (
	"errors"
	"fmt"
	"io"
	"strconv"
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

// cAtof は C 標準ライブラリの `atof` と同じ意味論で文字列を数値に変換する。
//
// C の `atof` は「先頭の空白を読み飛ばし、数値として解釈できる最長の接頭辞」
// を変換し、**変換できなければ 0.0 を返す**(エラーを報告しない)。
// Go の strconv.ParseFloat は文字列全体が数値でないとエラーになるので、
// C 版と挙動を合わせたい箇所ではこちらを使う。
//
// 例(いずれも C の atof と一致):
//
//	""      → 0.0    "."    → 0.0    "-"     → 0.0
//	"1.2.3" → 1.2    "5-3"  → 5.0    "12abc" → 12.0
func cAtof(s string) float64 {
	i := 0

	// 先頭の空白
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' ||
		s[i] == '\v' || s[i] == '\f' || s[i] == '\r') {
		i++
	}

	start := i

	// 符号
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}

	// 仮数部
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		// 数字が1つも無ければ変換できない
		return 0.0
	}

	// 指数部(`e`/`E` の後に符号付き数字が続くときだけ取り込む)
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		expDigits := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
			expDigits++
		}
		if expDigits > 0 {
			i = j
		}
	}

	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil {
		// 桁あふれなどは ParseFloat が ±Inf を返すので、その値を使う。
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v
		}
		return 0.0
	}
	return v
}

/*
msgOut は Eprint 系のメッセージの出力先(Go 独自の型)。

C版の Eprint/Errprint/preexit はグローバル変数 stdout と ferr に書いていた。
Go版は実行(Entry)ごとの出力先を SIMCONTL に持たせ、その組をこの値で関数に渡す。
SIMCONTL を持たないパース・計算関数は、従来 `ferr msgOut`(= Simc.Ferr)を
受け取っていた引数を、同じ名前 `ferr` のままこの型で受け取る。
呼び出し側は Simc.msg() で作る。

ゼロ値(msgOut{})は何も出力しない(単体テスト用)。
*/
type msgOut struct {
	Stdout io.Writer // 標準出力相当(SIMCONTL.Stdout)。nil なら出さない
	Stderr io.Writer // 標準エラー相当(SIMCONTL.Stderr)。nil なら出さない
	Ferr   io.Writer // ログファイル(SIMCONTL.Ferr、C版 ferr)。nil なら出さない

	// cancel は ctx による中断の確認(SIMCONTL.cancel。cancel.go)。日影計算など
	// SIMCONTL を持たない重い計算関数が内側のループで確認する。nil なら中断しない。
	cancel *cancelPoll
}

// msg は Simc の現在の出力先から msgOut を作る。
// Ferr は Gdata がログファイルを開いた時点で差し替わるため、呼び出しの都度作ること
// (従来 Simc.Ferr をその場で渡していたのと同じ意味になる)。
func (Simc *SIMCONTL) msg() msgOut {
	if Simc == nil {
		return msgOut{}
	}
	return msgOut{Stdout: Simc.Stdout, Stderr: Simc.Stderr, Ferr: Simc.Ferr, cancel: Simc.cancel}
}

// stdout は Simc の標準出力相当の出力先を返す。Simc が nil、または Stdout が nil
// (SIMCONTL を NewSIMCONTL を使わずに作った場合)のときは io.Discard。
func (Simc *SIMCONTL) stdout() io.Writer {
	if Simc == nil || Simc.Stdout == nil {
		return io.Discard
	}
	return Simc.Stdout
}

// stderr は Simc の標準エラー相当の出力先を返す。nil のときは io.Discard。
func (Simc *SIMCONTL) stderr() io.Writer {
	if Simc == nil || Simc.Stderr == nil {
		return io.Discard
	}
	return Simc.Stderr
}

// stdout は標準出力相当の出力先を返す。nil のときは io.Discard。
func (o msgOut) stdout() io.Writer {
	if o.Stdout == nil {
		return io.Discard
	}
	return o.Stdout
}

// stderr は標準エラー相当の出力先を返す。nil のときは io.Discard。
func (o msgOut) stderr() io.Writer {
	if o.Stderr == nil {
		return io.Discard
	}
	return o.Stderr
}

/*
入力データエラーの出力。C版 `Errprint` に対応する。

err が 0 以外のとき、ERRFMTA 形式のメッセージを標準出力(ferr.Stdout)と
ログ(ferr.Ferr)に書き出す。ferr には実行ごとの出力先 Simc.msg() を渡す。
ログは `<出力名>.log`、または `*log` 無しのときの nil で、nil のときは
標準出力だけに出す。
*/
func Errprint(ferr msgOut, err int, key string, s string) {
	if err != 0 {
		Eprint(ferr, key, s)
	}
}

// Eprint はエラーメッセージを ERRFMTA 形式で標準出力(ferr.Stdout)とログ(ferr.Ferr)に
// 書き出す(C版 `Eprint`)。ferr は Simc.msg() を渡す。ログが nil のときは標準出力だけに出す。
func Eprint(ferr msgOut, key string, s string) {
	fmt.Fprintf(ferr.stdout(), ERRFMTA, key, s)
	if ferr.Ferr != nil {
		cfprintf(ferr.Ferr, ERRFMTA, key, s)
	}
}

/*
inputErrorExit は不正な入力で計算を打ち切る(Go 独自の補助関数)。
C版の `Eprint(key, s); preexit(); exit(code);` の並びを1つにしたもの。

ファジングで見つかった「C版では atof が黙って 0 を返す・範囲外を読む・
NULL 参照で落ちる」等の壊れた入力に使う(C版がエラーを出して exit する箇所は
C版の文言・終了コードをそのまま書く)。key は C版の関数名を `<...>` で囲んだもの、
s は問題のトークンや名前(既存の Eprint の体裁に揃える)。
*/
func inputErrorExit(ferr msgOut, key string, s string, code int) {
	Eprint(ferr, key, s)
	Preexit(ferr.stdout())
	eeslismExit(code)
}

/* データの記憶域確保時のエラー出力 */
func Ercalloc(ferr msgOut, n int, errkey string) {
	s := fmt.Sprintf(" -- calloc   n=%d", n)
	Eprint(ferr, errkey, s)
}

// EprintError は、出力先(SIMCONTL.Ferr)を持たない計算関数(Matinv, Spcheat など)が
// C版では Eprint で出していたメッセージを、呼び出し側へ返すための error。
// 呼び出し側は EprintErr で同じ文言(Key, Msg)を自分の SIMCONTL.Ferr に書き出す。
type EprintError struct {
	Key string // Eprint の key(例: "<matinv>")
	Msg string // Eprint の s
	Pre string // Eprint の直前に標準出力へ出すテキスト(C版が先に printf していたもの。Matinv の行列表示)
}

func (e *EprintError) Error() string {
	return fmt.Sprintf("%s %s", e.Key, e.Msg)
}

// EprintErr は err を Eprint 形式で標準出力とログ(ferr)に書き出す。
// err が *EprintError ならその Key, Msg をそのまま使う。nil なら何もしない。
func EprintErr(ferr msgOut, err error) {
	if err == nil {
		return
	}
	var e *EprintError
	if errors.As(err, &e) {
		if e.Pre != "" {
			io.WriteString(ferr.stdout(), e.Pre)
		}
		Eprint(ferr, e.Key, e.Msg)
		return
	}
	Eprint(ferr, "", err.Error())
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
直前に `Eprint` で表示しており、終了は呼び出し側が直後の `eeslismExit(EXIT_xxx)` で
行うため、C版より詳細な終了コードが保たれる(eeslismExit はプロセスを終了せず、
Entry が *ExitError を返す。CLI はその終了コードで終了する。winerror.go 参照)。

メッセージ "Press Hit Return Key ......." は C版と同じく表示する(標準出力の文言を
C版と一致させるため)。CLI 挙動の変更点: C版はここで入力待ちで停止するが、Go版は
即座に終了する。ターミナルから実行していない場合、
エラーメッセージを読む前にウィンドウが閉じる可能性がある。
*/
//
// stdout には標準出力相当の出力先(Simc.Stdout または msgOut.Stdout)を渡す。nil なら出さない。
func Preexit(stdout io.Writer) {
	if stdout == nil {
		return
	}
	fmt.Fprintf(stdout, "Press Hit Return Key .......\n")
	// キー入力待ちは行わない（上記コメント参照）。
	// 終了処理は呼び出し側の eeslismExit(EXIT_xxx) に委ねる。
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

// ynChar は C版で 'y'/'n' の文字だった真偽フラグ（Go 版では bool）を、
// ログ等へ C版と同じ表記で出力するために 'y'/'n' に戻す。
func ynChar(b bool) rune {
	if b {
		return 'y'
	}
	return 'n'
}
