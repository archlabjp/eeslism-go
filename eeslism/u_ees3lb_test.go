package eeslism

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestIsstrdigit(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "positive integer",
			input:    "123",
			expected: true,
		},
		{
			name:     "negative integer",
			input:    "-123",
			expected: true,
		},
		{
			name:     "positive float",
			input:    "123.45",
			expected: true,
		},
		{
			name:     "negative float",
			input:    "-123.45",
			expected: true,
		},
		{
			name:     "float with plus sign",
			input:    "+123.45",
			expected: true,
		},
		{
			name:     "zero",
			input:    "0",
			expected: true,
		},
		{
			name:     "zero float",
			input:    "0.0",
			expected: true,
		},
		{
			name:     "scientific notation (invalid)",
			input:    "1.23e5",
			expected: false,
		},
		{
			name:     "alphabetic string",
			input:    "abc",
			expected: false,
		},
		{
			name:     "mixed alphanumeric",
			input:    "123abc",
			expected: false,
		},
		{
			name:     "empty string",
			input:    "",
			expected: true, // Empty string should return true (no invalid characters)
		},
		{
			name:     "multiple decimal points",
			input:    "12.34.56",
			expected: true, // Function only checks individual characters
		},
		{
			name:     "multiple signs",
			input:    "+-123",
			expected: true, // Function only checks individual characters
		},
		{
			name:     "space in number",
			input:    "12 34",
			expected: false,
		},
		{
			name:     "comma in number",
			input:    "1,234",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isstrdigit(tt.input)
			if result != tt.expected {
				t.Errorf("isstrdigit(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// cAtof は C 標準ライブラリの atof と同じ値を返す。
// 期待値は gcc でリンクした `atof()` の実測値。
func TestCAtof(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{"", 0},        // isstrdigit("") は true。`X= ;` がここに来る
		{".", 0},       //
		{"-", 0},       //
		{"+", 0},       //
		{"0", 0},       //
		{"12", 12},     //
		{"-3.5", -3.5}, //
		{"+2.25", 2.25},
		{"1.2.3", 1.2},    // 2つ目の `.` 以降は読まない
		{"5-3", 5},        // 途中の符号以降は読まない
		{"12-", 12},       //
		{"--5", 0},        // 符号が2つ → 数字が無いので 0
		{"+-1", 0},        //
		{"0.0", 0},        //
		{"100.", 100},     //
		{".5", 0.5},       //
		{"-.5", -0.5},     //
		{"1e5", 100000},   // isstrdigit は通さないが atof としては正
		{"12abc", 12},     //
		{"abc", 0},        //
		{"  7 ", 7},       // 先頭の空白は読み飛ばす
		{"1e", 1},         // 指数部が不完全なら仮数部まで
		{"1e+", 1},        //
		{"1.5e-2", 0.015}, //
	}

	for _, tt := range tests {
		if got := cAtof(tt.input); got != tt.want {
			t.Errorf("cAtof(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// readFerr は ferr として渡した一時ファイルの内容を返す。
func readFerr(t *testing.T, ferr *os.File) string {
	t.Helper()
	b, err := os.ReadFile(ferr.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func newTempFerr(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "ferr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestErrprint(t *testing.T) {
	// ログ(Ferr)が nil なら標準出力(Stdout)だけに出す
	var stdout strings.Builder
	Errprint(msgOut{Stdout: &stdout}, 1, "TEST_KEY", "test error message")
	expectedStdout := "xxx TEST_KEY xxx test error message\n"
	if stdout.String() != expectedStdout {
		t.Errorf("Errprint stdout = %q, want %q", stdout.String(), expectedStdout)
	}

	// ログを渡せば標準出力とログの両方に同じ文言を出す
	ferr := newTempFerr(t)
	stdout.Reset()
	Errprint(msgOut{Stdout: &stdout, Ferr: ferr}, 1, "TEST_KEY", "test error message")
	if stdout.String() != expectedStdout {
		t.Errorf("Errprint stdout = %q, want %q", stdout.String(), expectedStdout)
	}
	if got := readFerr(t, ferr); got != expectedStdout {
		t.Errorf("Errprint ferr = %q, want %q", got, expectedStdout)
	}
}

func TestErrprint_NoError(t *testing.T) {
	ferr := newTempFerr(t)
	var stdout strings.Builder
	Errprint(msgOut{Stdout: &stdout, Ferr: ferr}, 0, "TEST_KEY", "test error message")

	// Should be no output when err == 0
	if stdout.String() != "" {
		t.Errorf("Errprint with err=0 should produce no output, got %q", stdout.String())
	}
	if got := readFerr(t, ferr); got != "" {
		t.Errorf("Errprint with err=0 should not write to ferr, got %q", got)
	}
}

func TestEprint(t *testing.T) {
	expectedOutput := "xxx TEST_KEY xxx test error message\n"

	var stdout strings.Builder
	Eprint(msgOut{Stdout: &stdout}, "TEST_KEY", "test error message")
	if stdout.String() != expectedOutput {
		t.Errorf("Eprint stdout = %q, want %q", stdout.String(), expectedOutput)
	}

	ferr := newTempFerr(t)
	stdout.Reset()
	Eprint(msgOut{Stdout: &stdout, Ferr: ferr}, "TEST_KEY", "test error message")
	if stdout.String() != expectedOutput {
		t.Errorf("Eprint stdout = %q, want %q", stdout.String(), expectedOutput)
	}
	if got := readFerr(t, ferr); got != expectedOutput {
		t.Errorf("Eprint ferr = %q, want %q", got, expectedOutput)
	}
}

// ゼロ値の msgOut(出力先なし)では何も出さず、panic もしない。
func TestEprint_ZeroMsgOut(t *testing.T) {
	Eprint(msgOut{}, "TEST_KEY", "test error message")
	Preexit(nil)
}

// Simc.msg() は Simc の Stdout/Stderr/Ferr をそのまま運ぶ。
func TestSIMCONTL_msg(t *testing.T) {
	var stdout, stderr strings.Builder
	Simc := NewSIMCONTL()
	Simc.Stdout, Simc.Stderr = &stdout, &stderr
	Eprint(Simc.msg(), "K", "S")
	if stdout.String() != "xxx K xxx S\n" {
		t.Errorf("stdout = %q", stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
	var nilSimc *SIMCONTL
	if got := nilSimc.msg(); got != (msgOut{}) {
		t.Errorf("nil Simc.msg() = %+v, want zero", got)
	}
}

func TestErcalloc(t *testing.T) {
	ferr := newTempFerr(t)
	var stdout strings.Builder
	Ercalloc(msgOut{Stdout: &stdout, Ferr: ferr}, 100, "MEMORY_ERROR")

	expectedOutput := "xxx MEMORY_ERROR xxx  -- calloc   n=100\n"
	if stdout.String() != expectedOutput {
		t.Errorf("Ercalloc stdout = %q, want %q", stdout.String(), expectedOutput)
	}
	if got := readFerr(t, ferr); got != expectedOutput {
		t.Errorf("Ercalloc ferr = %q, want %q", got, expectedOutput)
	}
}

// EprintErr は計算関数が返した *EprintError を Eprint と同じ文言で出す。
// Pre(C版が Eprint の前に printf していたもの)は標準出力にだけ、Eprint の直前に出す。
func TestEprintErr(t *testing.T) {
	ferr := newTempFerr(t)
	var stdout strings.Builder
	o := msgOut{Stdout: &stdout, Ferr: ferr}
	EprintErr(o, nil) // nil なら何も出さない
	EprintErr(o, &EprintError{Key: "<matinv>", Msg: "対角要素に０があります  matrix=2x2  i=0", Pre: "\nPRE\n"})
	EprintErr(o, fmt.Errorf("wrapped: %w", &EprintError{Key: "<spcheat>", Msg: "xxx fluid='Z'"}))
	want := "xxx <matinv> xxx 対角要素に０があります  matrix=2x2  i=0\n" +
		"xxx <spcheat> xxx xxx fluid='Z'\n"
	if got, w := stdout.String(), "\nPRE\n"+want; got != w {
		t.Errorf("EprintErr stdout = %q, want %q", got, w)
	}
	if got := readFerr(t, ferr); got != want {
		t.Errorf("EprintErr ferr = %q, want %q", got, want)
	}
}

func TestLineardiv(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		b        float64
		dt       float64
		expected float64
	}{
		{
			name:     "interpolation at start",
			a:        10.0,
			b:        20.0,
			dt:       0.0,
			expected: 10.0,
		},
		{
			name:     "interpolation at end",
			a:        10.0,
			b:        20.0,
			dt:       1.0,
			expected: 20.0,
		},
		{
			name:     "interpolation at middle",
			a:        10.0,
			b:        20.0,
			dt:       0.5,
			expected: 15.0,
		},
		{
			name:     "interpolation at quarter",
			a:        0.0,
			b:        100.0,
			dt:       0.25,
			expected: 25.0,
		},
		{
			name:     "negative values",
			a:        -10.0,
			b:        -5.0,
			dt:       0.5,
			expected: -7.5,
		},
		{
			name:     "extrapolation beyond range",
			a:        10.0,
			b:        20.0,
			dt:       1.5,
			expected: 25.0, // 10 + (20-10)*1.5 = 25
		},
		{
			name:     "extrapolation before range",
			a:        10.0,
			b:        20.0,
			dt:       -0.5,
			expected: 5.0, // 10 + (20-10)*(-0.5) = 5
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Lineardiv(tt.a, tt.b, tt.dt)
			if result != tt.expected {
				t.Errorf("Lineardiv(%v, %v, %v) = %v, want %v", tt.a, tt.b, tt.dt, result, tt.expected)
			}
		})
	}
}

func TestConvertHour(t *testing.T) {
	tests := []struct {
		name     string
		ttmm     int
		expected int
	}{
		{
			name:     "1:00 AM (0100)",
			ttmm:     100,
			expected: 0,
		},
		{
			name:     "1:30 AM (0130)",
			ttmm:     130,
			expected: 1, // floor((130-1)/100) = floor(129/100) = 1
		},
		{
			name:     "2:00 AM (0200)",
			ttmm:     200,
			expected: 1,
		},
		{
			name:     "12:00 PM (1200)",
			ttmm:     1200,
			expected: 11,
		},
		{
			name:     "1:00 PM (1300)",
			ttmm:     1300,
			expected: 12,
		},
		{
			name:     "11:59 PM (2359)",
			ttmm:     2359,
			expected: 23, // floor((2359-1)/100) = floor(2358/100) = 23
		},
		{
			name:     "12:00 AM (2400)",
			ttmm:     2400,
			expected: 23,
		},
		{
			name:     "edge case: 1 minute (0001)",
			ttmm:     1,
			expected: 0,
		},
		{
			name:     "edge case: 59 minutes (0059)",
			ttmm:     59,
			expected: 0,
		},
		{
			name:     "6:30 AM (0630)",
			ttmm:     630,
			expected: 6, // floor((630-1)/100) = floor(629/100) = 6
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertHour(tt.ttmm)
			if result != tt.expected {
				t.Errorf("ConvertHour(%d) = %d, want %d", tt.ttmm, result, tt.expected)
			}
		})
	}
}

func TestConvertHour_EdgeCases(t *testing.T) {
	// Test some specific boundary conditions
	t.Run("hour boundaries", func(t *testing.T) {
		testCases := []struct {
			ttmm     int
			expected int
		}{
			{101, 1},   // 1:01 AM -> hour 1
			{159, 1},   // 1:59 AM -> hour 1
			{200, 1},   // 2:00 AM -> hour 1
			{259, 2},   // 2:59 AM -> hour 2
			{1200, 11}, // 12:00 PM -> hour 11
			{1259, 12}, // 12:59 PM -> hour 12
		}

		for _, tc := range testCases {
			result := ConvertHour(tc.ttmm)
			if result != tc.expected {
				t.Errorf("ConvertHour(%d) = %d, want %d", tc.ttmm, result, tc.expected)
			}
		}
	})
}
