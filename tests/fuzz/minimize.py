#!/usr/bin/env python3
"""ファジングで見つかった入力を、最も近いシード(eeslism/testdata/fuzzseeds)との
行差分(hunk)に縮める(doc/library_api_design.md「ファジング」)。

  go build -o /tmp/eeslism-cli .   # panic 時に Go ランタイムの表示(終了コード 2)を出す CLI
  tests/fuzz/minimize.py /tmp/eeslism-cli eeslism/testdata/fuzzseeds OUTDIR FINDINGS/panic-*.txt.input

panic の発生箇所(関数|ファイル:行。CLI の goroutine トレースの最初の eeslism フレーム)が
変わらない範囲で hunk を1つずつ外し、OUTDIR/<入力名>.txt(縮めた入力)と
OUTDIR/<入力名>.json(seed と hunk = 回帰テストの replace)を書く。"""
import sys, os, re, subprocess, difflib, json, tempfile, hashlib
GOBIN, SEEDDIR, OUT = sys.argv[1:4]
BASE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "Base")
seeds = {f: open(os.path.join(SEEDDIR, f), encoding="utf-8", errors="surrogateescape").read() for f in sorted(os.listdir(SEEDDIR)) if f.endswith(".txt")}
os.makedirs(OUT, exist_ok=True)
work = tempfile.mkdtemp(dir=OUT)

def key_of(text):
    p = os.path.join(work, "in.txt")
    with open(p, "w", encoding="utf-8", errors="surrogateescape") as f: f.write(text)
    try:
        r = subprocess.run([GOBIN, "in.txt", "--efl", BASE], cwd=work, stdin=subprocess.DEVNULL, capture_output=True, timeout=20)
    except subprocess.TimeoutExpired:
        return "HANG"
    if r.returncode != 2: return None
    err = r.stderr.decode("utf-8", "replace")
    m = re.search(r"^panic: (.*)$", err, re.M)
    lines = err.splitlines()
    for i, l in enumerate(lines):
        if l.startswith("github.com/archlabjp/eeslism-go/eeslism.") and i + 1 < len(lines):
            fn = l[len("github.com/archlabjp/eeslism-go/eeslism."):]
            fn = re.sub(r"\([^()]*\)$", "", fn)
            loc = re.search(r"/(\w+\.go):(\d+)", lines[i + 1])
            return "%s|%s:%s" % (fn, loc.group(1), loc.group(2))
    return "?" + (m.group(1) if m else "")

def hunks(a, b):
    sm = difflib.SequenceMatcher(None, a, b, autojunk=False)
    return [(i1, i2, b[j1:j2]) for tag, i1, i2, j1, j2 in sm.get_opcodes() if tag != "equal"]

def apply(a, hs):
    out, pos = [], 0
    for i1, i2, new in sorted(hs):
        out += a[pos:i1] + new; pos = i2
    return out + a[pos:]

for inp in sys.argv[4:]:
    text = open(inp, encoding="utf-8", errors="surrogateescape").read()
    k0 = key_of(text)
    if k0 is None:
        print("NOPANIC", inp); continue
    b = text.splitlines(True)
    best = min(seeds, key=lambda s: len(hunks(seeds[s].splitlines(True), b)))
    a = seeds[best].splitlines(True)
    hs = hunks(a, b)
    # ddmin (simple: try removing each hunk, repeat until fixed point)
    changed = True
    while changed and len(hs) > 1:
        changed = False
        for i in range(len(hs)):
            t = hs[:i] + hs[i+1:]
            if key_of("".join(apply(a, t))) == k0:
                hs = t; changed = True; break
    final = "".join(apply(a, hs))
    name = os.path.basename(inp).split(".")[0]
    with open(os.path.join(OUT, name + ".txt"), "w", encoding="utf-8", errors="surrogateescape") as f: f.write(final)
    with open(os.path.join(OUT, name + ".json"), "w") as f:
        json.dump({"key": k0, "seed": best, "hunks": [{"old": "".join(a[i1:i2]), "new": "".join(n)} for i1, i2, n in hs], "from": inp}, f, ensure_ascii=True, indent=1)
    print(k0, best, len(hs), "hunks")
