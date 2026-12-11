#!/bin/bash
# Go版出力スナップショットの保存・バイト比較スクリプト（リファクタ用の安全網）
#
# tests/comparison/testdata/L*/<case>/ 直下の全 .txt（メイン + バリアント）を
# 現在のコードでビルドした Go 版で実行し、出力ファイル一式を保存/比較する。
# C版は一切実行しない。既存の c_output/ go_output/ や testdata 直下は書き換えない
# （各入力は一時作業ディレクトリへコピーしてから実行する）。
#
# 使用法:
#   tests/comparison/snapshot.sh save  [DIR]   # 出力を DIR に保存（既定: tests/comparison/.snapshot/baseline）
#   tests/comparison/snapshot.sh check [DIR]   # 再実行して DIR と比較（LOOSE_FILES は行の多重集合比較）。差分があれば非0終了
#   tests/comparison/snapshot.sh diff  DIR1 DIR2  # 保存済みスナップショット同士を比較（再実行なし）
#
# 環境変数:
#   JOBS=N          並列数（既定: nproc）
#   RUN_TIMEOUT=S   1ケースのタイムアウト秒（既定: 600）
#   FILTER=REGEX    実行対象を "L2_equipment/vav/vav_test" 形式のIDで絞り込む（grep -E）
#   KEEP_TMP=1      check 時の一時出力を削除しない
#   VERBOSE=1       全ケースの所要時間を表示（既定は非0終了・10秒以上のケースのみ）
#
# 保存形式: DIR/<Level>/<case>/<txt名(拡張子なし)>/
#   - 実行で新たに生成された全ファイル（.es, .ewk, .log, .gchi 等）
#   - _exit_code : 終了コード（124 = タイムアウト）
#   - _stdout    : 標準出力 / _stderr : 標準エラー（正規化後）
#
# 非決定的な内容の除外:
#   比較は全ファイルについて normalize() を通した後のバイト一致で行う。
#   現状、正規化が必要なのは _stdout/_stderr のみ（panic 時のスタックトレース。
#   下記 normalize 参照）。
#   シミュレーション出力（.es 等）はそのままバイト比較する。
#
# 緩い比較（行の多重集合としての比較）:
#   Eprint / Errprint のエラーメッセージ（書式 ERRFMTA "xxx %s xxx %s"、
#   u_ees3lb.go）は出力順・タイミングを C版に合わせない方針のため、それらが
#   出うるファイル（LOOSE_FILES: _stdout, _stderr, *.log）に限り、normalize 後の
#   行を順不同の多重集合として比較する（重複行の数も一致を要求する。文言・数値の
#   差は不一致になる）。バイト一致しなかったが多重集合として一致したファイルは
#   check/diff の出力で "LOOSE" として「完全一致」と区別して表示する。
#   baseline 側は書き換えず、比較時に両側を同じ方法で正規化する。

set -u

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TESTDATA_DIR="$SCRIPT_DIR/testdata"
PROJECT_ROOT="$(dirname "$(dirname "$SCRIPT_DIR")")"
BASE_DIR="$PROJECT_ROOT/Base"
DEFAULT_DIR="$SCRIPT_DIR/.snapshot/baseline"

JOBS="${JOBS:-$(nproc 2>/dev/null || echo 4)}"
RUN_TIMEOUT="${RUN_TIMEOUT:-600}"
VERBOSE="${VERBOSE:-0}"
FILTER="${FILTER:-}"
MAX_DIFF_LINES=5

usage() {
    sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'
    exit 2
}

# 非決定的な内容を取り除く。対象ファイル名を $1、内容を stdin で受ける。
# 新たに非決定的な出力が見つかったらここに追加すること。
normalize() {
    case "$1" in
        _stdout|_stderr)
            # - log.SetFlags(log.Lmicroseconds) による "HH:MM:SS.uuuuuu " 接頭辞を除去
            # - panic 時の goroutine スタックトレース（引数のアドレスが実行毎に変わり、
            #   行番号/オフセットはリファクタで当然変わる）を除去。panic メッセージ自体は残す
            sed -E 's/^[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{6} //' |
                awk '/^goroutine [0-9]+ \[/ { print "<goroutine stack trace omitted>"; exit } { print }'
            ;;
        *)
            cat
            ;;
    esac
}

# 緩い比較（行の多重集合比較）を行うファイルの明示的なリスト（case パターン）。
# Eprint / Errprint の出力先（stdout と SIMCONTL.Ferr = 標準エラー or <出力名>.log）。
# ここに無いファイル（.es, .ewk, .gchi, _exit_code 等）は厳密なバイト比較。
LOOSE_FILES=(_stdout _stderr '*.log')

# is_loose <ファイル名>: LOOSE_FILES に該当すれば真
is_loose() {
    local pat
    for pat in "${LOOSE_FILES[@]}"; do
        # shellcheck disable=SC2254
        case "$1" in
            $pat) return 0 ;;
        esac
    done
    return 1
}

list_cases() {
    # 出力: "Level/case/txtname" （拡張子なし）
    local f rel
    for f in "$TESTDATA_DIR"/L*/*/*.txt; do
        [ -f "$f" ] || continue
        rel="${f#"$TESTDATA_DIR"/}"
        rel="${rel%.txt}"
        if [ -n "$FILTER" ] && ! echo "$rel" | grep -qE "$FILTER"; then
            continue
        fi
        echo "$rel"
    done
}

build() {
    BIN="$WORK_ROOT/eeslism-go"
    echo "Building Go executable..." >&2
    (cd "$PROJECT_ROOT" && go build -o "$BIN" .) || { echo "ERROR: go build failed" >&2; exit 1; }
}

# 1ケース実行: run_one <id> <outroot>
run_one() {
    local id="$1" outroot="$2"
    local case_dir="$TESTDATA_DIR/$(dirname "$id")"
    local txt="$(basename "$id").txt"
    local work="$WORK_ROOT/work/$id"
    local out="$outroot/$id"

    rm -rf "$work" "$out"
    mkdir -p "$work" "$out"

    # 入力ファイルのみコピー（サブディレクトリと過去の出力残骸は除外）
    local f bn
    for f in "$case_dir"/*; do
        [ -f "$f" ] || continue
        bn="$(basename "$f")"
        case "$bn" in
            *.es|*.ewk|*.log|*.gchi) continue ;;
        esac
        cp -p "$f" "$work/"
    done
    (cd "$work" && ls -A) > "$work/.inputs"

    local t0=$SECONDS
    (cd "$work" && timeout "$RUN_TIMEOUT" "$BIN" "$txt" --efl "$BASE_DIR" \
        > "$work/.stdout" 2> "$work/.stderr" < /dev/null)
    local rc=$?
    local dt=$((SECONDS - t0))

    # 新規生成ファイルを保存
    for f in "$work"/*; do
        [ -f "$f" ] || continue
        bn="$(basename "$f")"
        grep -qxF "$bn" "$work/.inputs" && continue
        mv "$f" "$out/"
    done
    echo "$rc" > "$out/_exit_code"
    normalize _stdout < "$work/.stdout" > "$out/_stdout"
    normalize _stderr < "$work/.stderr" > "$out/_stderr"
    rm -rf "$work"

    local nfiles
    nfiles=$(ls "$out" | wc -l)
    local mark=""
    [ "$rc" -eq 124 ] && mark=" TIMEOUT"
    [ "$rc" -ne 0 ] && [ "$rc" -ne 124 ] && mark=" (exit $rc)"
    if [ "${VERBOSE:-0}" = 1 ] || [ -n "$mark" ] || [ "$dt" -ge 10 ]; then
        printf '  %-70s %4ds %3d files%s\n' "$id" "$dt" "$nfiles" "$mark" >&2
    fi
}

run_all() {
    local outroot="$1"
    mkdir -p "$outroot"
    local ids
    ids="$(list_cases)"
    if [ -z "$ids" ]; then
        echo "ERROR: no cases found" >&2
        exit 1
    fi
    local n
    n=$(echo "$ids" | wc -l)
    echo "Running $n cases (JOBS=$JOBS, timeout=${RUN_TIMEOUT}s)..." >&2
    export -f run_one normalize
    export TESTDATA_DIR BASE_DIR WORK_ROOT BIN RUN_TIMEOUT VERBOSE
    local t0=$SECONDS
    echo "$ids" | xargs -P "$JOBS" -I{} bash -c 'run_one "$1" "$2"' _ {} "$outroot"
    echo "Ran $n cases in $((SECONDS - t0))s" >&2
}

# スナップショット同士の比較: compare <expected> <actual>
compare() {
    local exp="$1" act="$2"
    local fail=0 ncases=0 nfiles=0 nloose=0
    local tmpa tmpb loose_list
    tmpa="$(mktemp)"; tmpb="$(mktemp)"; loose_list="$(mktemp)"

    # 比較対象の id 集合（FILTER 指定時は該当分のみ）
    local ids_exp ids_act
    ids_exp="$(cd "$exp" && find . -name _exit_code | sed 's|^\./||; s|/_exit_code$||' | sort)"
    ids_act="$(cd "$act" && find . -name _exit_code | sed 's|^\./||; s|/_exit_code$||' | sort)"
    if [ -n "$FILTER" ]; then
        ids_exp="$(echo "$ids_exp" | grep -E "$FILTER" || true)"
        ids_act="$(echo "$ids_act" | grep -E "$FILTER" || true)"
    fi

    local missing extra
    missing="$(comm -23 <(echo "$ids_exp") <(echo "$ids_act") | sed '/^$/d')"
    extra="$(comm -13 <(echo "$ids_exp") <(echo "$ids_act") | sed '/^$/d')"
    if [ -n "$missing" ]; then
        echo "DIFF: cases missing in current run:"; echo "$missing" | sed 's/^/    /'; fail=1
    fi
    if [ -n "$extra" ]; then
        echo "DIFF: cases not in baseline:"; echo "$extra" | sed 's/^/    /'; fail=1
    fi

    local id fe fa fn case_bad
    for id in $(comm -12 <(echo "$ids_exp") <(echo "$ids_act")); do
        ncases=$((ncases + 1))
        case_bad=0
        fe="$(cd "$exp/$id" && ls -A | sort)"
        fa="$(cd "$act/$id" && ls -A | sort)"
        if [ "$fe" != "$fa" ]; then
            echo "DIFF: $id: file set differs"
            comm -23 <(echo "$fe") <(echo "$fa") | sed 's/^/    only in baseline: /'
            comm -13 <(echo "$fe") <(echo "$fa") | sed 's/^/    only in current:  /'
            case_bad=1
        fi
        for fn in $(comm -12 <(echo "$fe") <(echo "$fa")); do
            nfiles=$((nfiles + 1))
            cmp -s "$exp/$id/$fn" "$act/$id/$fn" && continue
            normalize "$fn" < "$exp/$id/$fn" > "$tmpa"
            normalize "$fn" < "$act/$id/$fn" > "$tmpb"
            cmp -s "$tmpa" "$tmpb" && continue
            if is_loose "$fn"; then
                # 行の多重集合として比較（sort で順序を消し、重複行は数ごと残す）
                if cmp -s <(LC_ALL=C sort "$tmpa") <(LC_ALL=C sort "$tmpb"); then
                    nloose=$((nloose + 1))
                    echo "$id/$fn" >> "$loose_list"
                    continue
                fi
                echo "DIFF: $id/$fn (loose: line multiset differs)"
                diff <(LC_ALL=C sort "$tmpa") <(LC_ALL=C sort "$tmpb") | grep -E '^[<>]' |
                    head -n "$MAX_DIFF_LINES" | cut -c1-200 | sed 's/^/    /'
                case_bad=1
                continue
            fi
            echo "DIFF: $id/$fn"
            diff "$tmpa" "$tmpb" | grep -E '^[<>]' | head -n "$MAX_DIFF_LINES" | cut -c1-200 | sed 's/^/    /'
            case_bad=1
        done
        [ "$case_bad" -eq 1 ] && fail=1
    done
    rm -f "$tmpa" "$tmpb"

    if [ "$nloose" -gt 0 ]; then
        echo "LOOSE: $nloose files matched only as line multisets (order differs; ${LOOSE_FILES[*]}):"
        sed 's/^/    /' "$loose_list"
    fi
    rm -f "$loose_list"

    if [ "$fail" -eq 0 ]; then
        echo "OK: $ncases cases, $nfiles files ($((nfiles - nloose)) identical, $nloose loose-matched with order differences)"
        return 0
    fi
    echo "NG: differences found ($ncases cases compared)"
    return 1
}

cmd="${1:-}"
[ -n "$cmd" ] || usage
shift

case "$cmd" in
    save)
        DIR="${1:-$DEFAULT_DIR}"
        WORK_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/eeslism-snapshot.XXXXXX")"
        trap 'rm -rf "$WORK_ROOT"' EXIT
        build
        if [ -z "$FILTER" ]; then
            rm -rf "$DIR"
        fi
        run_all "$DIR"
        {
            echo "commit: $(cd "$PROJECT_ROOT" && git rev-parse HEAD 2>/dev/null)"
            echo "dirty:  $(cd "$PROJECT_ROOT" && git status --porcelain -- eeslism main.go go.mod go.sum 2>/dev/null | wc -l) files"
            echo "saved:  $(date -Iseconds)"
        } > "$DIR/_meta"
        echo "Saved snapshot to $DIR"
        ;;
    check)
        DIR="${1:-$DEFAULT_DIR}"
        if [ ! -d "$DIR" ]; then
            echo "ERROR: baseline not found: $DIR (run 'save' first)" >&2
            exit 2
        fi
        WORK_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/eeslism-snapshot.XXXXXX")"
        if [ "${KEEP_TMP:-0}" = 1 ]; then
            echo "Keeping temporary output in $WORK_ROOT/current" >&2
        else
            trap 'rm -rf "$WORK_ROOT"' EXIT
        fi
        build
        run_all "$WORK_ROOT/current"
        [ -f "$DIR/_meta" ] && sed 's/^/baseline /' "$DIR/_meta"
        compare "$DIR" "$WORK_ROOT/current"
        exit $?
        ;;
    diff)
        [ $# -eq 2 ] || usage
        compare "$1" "$2"
        exit $?
        ;;
    *)
        usage
        ;;
esac
