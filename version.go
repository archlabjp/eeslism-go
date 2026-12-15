package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// 版の情報。配布用のビルド(scripts/release.sh)が -ldflags で埋め込む:
//
//	go build -ldflags "-X main.version=v0.1.0 -X main.commit=<SHA> -X main.date=<RFC3339>"
//
// 埋め込まれていなければ buildVersion が runtime/debug.ReadBuildInfo から補い、
// それも無ければ "dev" などの既定の表示になる。
var (
	version = ""
	commit  = ""
	date    = ""
)

// versionInfo は表示する版・コミット・ビルド日時。
type versionInfo struct {
	Version  string // 版(例 v0.1.0)。分からなければ "dev"
	Commit   string // コミット(SHA)。分からなければ "unknown"。作業ツリーに未コミットの変更があれば末尾に "-dirty"
	Date     string // ビルド日時(-ldflags のとき)またはコミット日時(vcs.time のとき)。分からなければ "unknown"
	DateKind string // Date の種類: "built"(ビルド日時)か "committed"(コミット日時)
}

// buildVersion は -ldflags で埋め込んだ値(ver, cmt, dt)を優先し、空の項目は
// ビルド情報 read(通常 debug.ReadBuildInfo)の vcs.revision・vcs.time・vcs.modified と
// モジュールの版(go install pkg@vX.Y.Z のとき)で補う。
func buildVersion(ver, cmt, dt string, read func() (*debug.BuildInfo, bool)) versionInfo {
	v := versionInfo{Version: ver, Commit: cmt, Date: dt, DateKind: "built"}
	if read != nil {
		if info, ok := read(); ok && info != nil {
			if v.Version == "" && info.Main.Version != "" && info.Main.Version != "(devel)" {
				v.Version = info.Main.Version
			}
			var rev, tm string
			modified := false
			for _, s := range info.Settings {
				switch s.Key {
				case "vcs.revision":
					rev = s.Value
				case "vcs.time":
					tm = s.Value
				case "vcs.modified":
					modified = s.Value == "true"
				}
			}
			if v.Commit == "" && rev != "" {
				v.Commit = rev
				if modified {
					v.Commit += "-dirty"
				}
			}
			if v.Date == "" && tm != "" {
				v.Date = tm
				v.DateKind = "committed"
			}
		}
	}
	if v.Version == "" {
		v.Version = "dev"
	}
	if v.Commit == "" {
		v.Commit = "unknown"
	}
	if v.Date == "" {
		v.Date = "unknown"
	}
	return v
}

// String は --version で表示する1行。
func (v versionInfo) String() string {
	return fmt.Sprintf("eeslism-go %s (commit %s, %s %s, %s %s/%s)",
		v.Version, v.Commit, v.DateKind, v.Date, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

// currentVersion はこの実行ファイルの版。
func currentVersion() versionInfo {
	return buildVersion(version, commit, date, debug.ReadBuildInfo)
}
