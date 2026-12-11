package eeslism

import (
	"os"
	"testing"
)

// TestDayweek_HolStart は、WEEK 指定の開始曜日に "Hol" を使った場合に
// id=7(祝日)として扱われることの回帰テスト。
// 修正前は Dayweek() 内のローカル DAYweek テーブルの第8要素が ""
// (C版 e79.c:76 のグローバル DAYweek は "Hol")だったため、
// "Hol" が見つからず id=0(Mon扱い)になり年間の曜日割付が変わっていた。
func TestDayweek_HolStart(t *testing.T) {
	daywk := make([]int, 366)

	// key=1: WEEK データセットの文字列から開始曜日を読み取る
	Dayweek(";", "1/1=Hol", daywk, 1, os.Stderr)

	// 1/1(通日1)は Hol(id=7)
	if daywk[FNNday(1, 1)] != 7 {
		t.Errorf("daywk[1/1] = %d, want 7 (Hol)", daywk[FNNday(1, 1)])
	}
	// 翌日以降は Mon(0) から通常の曜日サイクル(id は 7→8>6→0 と巻き戻る)
	if daywk[FNNday(1, 2)] != 0 {
		t.Errorf("daywk[1/2] = %d, want 0 (Mon)", daywk[FNNday(1, 2)])
	}
	if daywk[FNNday(1, 3)] != 1 {
		t.Errorf("daywk[1/3] = %d, want 1 (Tue)", daywk[FNNday(1, 3)])
	}
	if daywk[FNNday(1, 8)] != 6 {
		t.Errorf("daywk[1/8] = %d, want 6 (Sun)", daywk[FNNday(1, 8)])
	}
}

// TestDayweek_NormalWeekday は、通常の曜日指定("Sun")での割付を確認する。
func TestDayweek_NormalWeekday(t *testing.T) {
	daywk := make([]int, 366)

	Dayweek(";", "1/1=Sun", daywk, 1, os.Stderr)

	if daywk[FNNday(1, 1)] != 6 {
		t.Errorf("daywk[1/1] = %d, want 6 (Sun)", daywk[FNNday(1, 1)])
	}
	if daywk[FNNday(1, 2)] != 0 {
		t.Errorf("daywk[1/2] = %d, want 0 (Mon)", daywk[FNNday(1, 2)])
	}
}

// TestDayweek_Holiday は、dayweek.efl 相当の入力(key=0)から
// 開始曜日と祝日リストを読み取り、祝日に id=7 が設定されることを確認する。
func TestDayweek_Holiday(t *testing.T) {
	daywk := make([]int, 366)

	fi := "1/1=Sun\n2/11\n;\n"
	Dayweek(fi, "", daywk, 0, os.Stderr)

	if daywk[FNNday(1, 1)] != 6 {
		t.Errorf("daywk[1/1] = %d, want 6 (Sun)", daywk[FNNday(1, 1)])
	}
	// 祝日 2/11 は id=7
	if daywk[FNNday(2, 11)] != 7 {
		t.Errorf("daywk[2/11] = %d, want 7 (Hol)", daywk[FNNday(2, 11)])
	}
}
