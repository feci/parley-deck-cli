#!/usr/bin/env python3
"""Mechanical check of the quotes in rule-maps/restriction-screen.md. It gives no verdict on meaning.

Each section names a skill file and a candidate Git blob. For each `C:L<n> <code>text</code>` in a table row of
that section, the tool checks that the text is in line n of that blob (or starts in line n). It also prints the
blob of the same path at the candidate commit, so a stale blob in a section is visible.

Usage: screen-quotes-check.py <skill-repo> <candidate-commit> <restriction-screen.md> [--list]
"""
import html, re, subprocess, sys

repo, cand, path = sys.argv[1:4]
show = "--list" in sys.argv

def git(*args):
    return subprocess.run(["git", "-C", repo, *args], capture_output=True, text=True, check=True).stdout

def norm(s):
    return re.sub(r"\s+", " ", s).strip()

QUOTE = re.compile(r"C:L(\d+) <code>(.*?)</code>")
section = blob = None
lines_of, stats, bad = {}, {}, 0
for raw in open(path, encoding="utf-8").read().split("\n"):
    m = re.match(r"^#{2,3} (skills/\S+)$", raw)
    if m:
        section, blob = m.group(1), None
        continue
    m = re.match(r"^Candidate blob `([0-9a-f]{40})`", raw)
    if m and section:
        blob = m.group(1)
        if blob not in lines_of:
            lines_of[blob] = git("cat-file", "-p", blob).split("\n")
        stats.setdefault((section, blob), [0, 0])
        continue
    if not (raw.startswith("| ") and section and blob):
        continue
    for n, quote in QUOTE.findall(raw):
        n, text = int(n), norm(html.unescape(quote.replace("<br>", " ")))
        src = lines_of[blob]
        window = norm(" ".join(src[n - 1:n + 2])) if 0 < n <= len(src) else ""
        line = norm(src[n - 1]) if 0 < n <= len(src) else ""
        ok = text in line or (window.startswith(text[:40]) and text in window) or (text[:60] in line and text in window)
        stats[(section, blob)][0] += 1
        if not ok:
            stats[(section, blob)][1] += 1; bad += 1
            if show:
                print(f"    MISMATCH {section} C:L{n} {text[:90]!r}")
stale = 0
for (sec, blob), (total, wrong) in stats.items():
    now = git("rev-parse", f"{cand}:{sec}").strip()
    state = "current" if now == blob else f"STALE (candidate commit has {now[:12]})"
    stale += now != blob
    print(f"{sec}: blob {blob[:12]} {state}; quotes={total} mismatches={wrong}")
print(f"TOTAL quote mismatches: {bad}; sections with a stale blob: {stale}")
sys.exit(1 if bad or stale else 0)
