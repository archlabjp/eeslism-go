#!/usr/bin/env bash
# 壊れた入力のファジング探索(doc/library_api_design.md「ファジング」)。
#
#   tests/fuzz/run_fuzz.sh [TARGET] [DURATION] [FINDINGS_DIR] [PARALLEL]
#     TARGET       FuzzEntry(構造化変異, 既定) / FuzzEntryRaw(バイト変異)
#     DURATION     合計探索時間(既定 30m)
#     FINDINGS_DIR 記録先(既定 $TMPDIR/eeslism-fuzz/TARGET)
#     PARALLEL     fuzz ワーカー数(既定 4)
#
# EESLISM_FUZZ_FINDINGS を付けて回すので、*PanicError・os.Stdout への直接出力は
# テスト失敗にせず FINDINGS_DIR に重複除去して記録し、探索を続ける
# (panic-*.txt に「関数|ファイル:行|値の型」・Error()・スタック、*.input に最小の再現入力)。
# 各試行は EESLISM_FUZZ_TIMEOUT(既定 7s)の期限付き ctx で EntryContext を呼ぶ。期限で中断された
# 遅い入力は slow-*.txt(中断した関数ごとに最小の入力)に記録する(ゴルーチンは残らない)。
# 期限 + 2s を過ぎても返らない試行(中断の確認が無いループ)は hang-*.txt に全ゴルーチンのスタック付きで
# 記録し、走り続けるゴルーチンが溜まるとワーカーを落とすので、ここで go test を再起動する
# (go test -fuzz のワーカーは1入力10秒で落ちるので、期限 + 2s はそれ未満にしてある)。その際 go test が
# eeslism/testdata/fuzz/TARGET/ に書いた新しい入力は FINDINGS_DIR/crashers/ へ移す。
set -u
cd "$(dirname "$0")/../.."
TARGET=${1:-FuzzEntry}
DURATION=${2:-30m}
FINDINGS=${3:-${TMPDIR:-/tmp}/eeslism-fuzz/$TARGET}
PARALLEL=${4:-4}
mkdir -p "$FINDINGS/crashers"
FINDINGS=$(cd "$FINDINGS" && pwd)

to_sec() { case "$1" in *h) echo $(( ${1%h} * 3600 ));; *m) echo $(( ${1%m} * 60 ));; *s) echo "${1%s}";; *) echo "$1";; esac; }
deadline=$(( $(date +%s) + $(to_sec "$DURATION") ))
corpus=eeslism/testdata/fuzz/$TARGET
mkdir -p "$corpus"
known=$(ls "$corpus")
round=0
while :; do
	left=$(( deadline - $(date +%s) ))
	[ "$left" -le 5 ] && break
	round=$((round + 1))
	EESLISM_FUZZ_FINDINGS="$FINDINGS" go test ./eeslism -run '^$' -fuzz "^${TARGET}\$" \
		-fuzztime "${left}s" -fuzzminimizetime 5s -parallel "$PARALLEL" \
		>>"$FINDINGS/fuzz-round$round.log" 2>&1
	rc=$?
	# go test が書いた失敗入力(未追跡)を退避する
	for f in "$corpus"/*; do
		[ -e "$f" ] || continue
		grep -qxF "$(basename "$f")" <<<"$known" || mv "$f" "$FINDINGS/crashers/"
	done
	echo "round $round exit $rc ($(grep -o 'execs: [0-9]*' "$FINDINGS/fuzz-round$round.log" | tail -1))"
done
find "$FINDINGS" -maxdepth 1 -name 'stdout-*.log' -size 0 -delete
echo "findings: $FINDINGS"
ls "$FINDINGS" | grep -E '^(panic|slow|hang|stdout|file)-[0-9a-f]+\.txt$' | sed 's/^/  /'
