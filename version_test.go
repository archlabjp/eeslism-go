package main

import (
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"
)

func TestBuildVersion(t *testing.T) {
	vcs := func(mainVer string, settings ...debug.BuildSetting) func() (*debug.BuildInfo, bool) {
		return func() (*debug.BuildInfo, bool) {
			info := &debug.BuildInfo{Settings: settings}
			info.Main.Version = mainVer
			return info, true
		}
	}
	none := func() (*debug.BuildInfo, bool) { return nil, false }
	rev := debug.BuildSetting{Key: "vcs.revision", Value: "abc123"}
	tm := debug.BuildSetting{Key: "vcs.time", Value: "2026-12-01T00:00:00Z"}
	dirty := debug.BuildSetting{Key: "vcs.modified", Value: "true"}
	clean := debug.BuildSetting{Key: "vcs.modified", Value: "false"}

	tests := []struct {
		name         string
		ver, cmt, dt string
		read         func() (*debug.BuildInfo, bool)
		want         versionInfo
	}{
		{
			name: "ldflags を優先",
			ver:  "v0.1.0", cmt: "deadbeef", dt: "2026-12-15T00:00:00Z",
			read: vcs("v9.9.9", rev, tm, dirty),
			want: versionInfo{"v0.1.0", "deadbeef", "2026-12-15T00:00:00Z", "built"},
		},
		{
			name: "埋め込みが無ければ vcs 情報",
			read: vcs("(devel)", rev, tm, clean),
			want: versionInfo{"dev", "abc123", "2026-12-01T00:00:00Z", "committed"},
		},
		{
			name: "未コミットの変更は -dirty",
			read: vcs("(devel)", rev, dirty),
			want: versionInfo{"dev", "abc123-dirty", "unknown", "built"},
		},
		{
			name: "go install pkg@版 のモジュール版",
			read: vcs("v0.2.0"),
			want: versionInfo{"v0.2.0", "unknown", "unknown", "built"},
		},
		{
			name: "何も無ければ dev",
			read: none,
			want: versionInfo{"dev", "unknown", "unknown", "built"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildVersion(tt.ver, tt.cmt, tt.dt, tt.read); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestCLI_Version: --version は入力ファイル無しで版の1行を表示し、終了コード 0 で終わる。
func TestCLI_Version(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "--version")
	cmd.Dir = t.TempDir() // Base が無い場所でも動く
	cmd.Env = append(os.Environ(), envRunMain+"=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("err=%v, stdout=%q", err, out)
	}
	s := strings.TrimSpace(string(out))
	if !strings.HasPrefix(s, "eeslism-go ") || !strings.Contains(s, "(commit ") || strings.Contains(s, "\n") {
		t.Errorf("stdout = %q", s)
	}
}
