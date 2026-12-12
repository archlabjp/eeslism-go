package eeslism

import (
	"os"
	"strings"
)

// stderrMsg は、ferr に os.Stderr を渡していた単体テスト向けの msgOut を返す
// (Eprint は os.Stdout と os.Stderr の両方に出る。従来と同じ)。
// captureStdout が os.Stdout を差し替えた後でも捕捉できるよう、呼び出し時に評価する。
func stderrMsg() msgOut {
	return msgOut{Stdout: os.Stdout, Stderr: os.Stderr, Ferr: os.Stderr}
}

// stdoutMsg は、ferr に nil を渡していた単体テスト向けの msgOut を返す
// (Eprint は os.Stdout にだけ出る。従来と同じ)。呼び出し時に評価する。
func stdoutMsg() msgOut {
	return msgOut{Stdout: os.Stdout, Stderr: os.Stderr}
}

// captureMsg は、標準出力相当を文字列に受ける msgOut を f に渡し、書かれた内容を返す
// (os.Stdout を差し替えないので並行テストでも使える)。ログ(Ferr)と標準エラー相当は
// stderrMsg と同じく os.Stderr。
func captureMsg(f func(o msgOut)) string {
	var sb strings.Builder
	f(msgOut{Stdout: &sb, Stderr: os.Stderr, Ferr: os.Stderr})
	return sb.String()
}
