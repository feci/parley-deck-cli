#!/usr/bin/env python3
"""Mechanical integrity check of the rule maps. It gives no verdict on meaning.

For each rule map it checks:
  1. each base quote (B:L<n>) is in the base file at that line;
  2. each candidate quote (C:L<n>) is in the candidate file at that line;
  3. which candidate quotes are a fragment without a word (for example a list number) when the
     base quote is a sentence: such a quote matches its line but shows no candidate text;
  4. which non-blank base lines and candidate lines no row covers. A line that is byte-identical in
     both versions (difflib matching block) is counted apart: it cannot lose a rule.

Usage: map-check.py <skill-repo> <base-commit> <candidate-commit> <rule-maps-dir> [--list]
"""
import difflib, html, re, subprocess, sys
from pathlib import Path

repo, base, cand, maps_dir = sys.argv[1:5]
show_list = "--list" in sys.argv

def git_show(commit, path):
    return subprocess.run(["git", "-C", repo, "show", f"{commit}:{path}"],
                          capture_output=True, text=True, check=True).stdout.split("\n")

def norm(s):
    return re.sub(r"\s+", " ", s).strip()

CELL = re.compile(r"^([BC]):L(\d+) <code>(.*)</code>$", re.S)

def cell(text):
    m = CELL.match(text.strip())
    if not m:
        return None
    quote = html.unescape(m.group(3).replace("<br>", "\n"))
    return int(m.group(2)), quote

def check(lines, n, quote, covered):
    q = quote.split("\n")
    lo = n - 1
    if lo < 0 or lo >= len(lines):
        return False
    window = norm("\n".join(lines[lo:lo + len(q) + 1]))
    ok = norm(quote) in window
    if ok:
        for i in range(lo, min(len(lines), lo + len(q))):
            covered.add(i)
    return ok

total_bad = 0
for mp in sorted(Path(maps_dir).glob("*.md")):
    if mp.name == "restriction-screen.md":  # the screen dispositions, not a clause map
        continue
    text = mp.read_text(encoding="utf-8")
    m = re.search(r"`[0-9a-f]{7,40}:([^`]+)`", text)
    path = m.group(1)
    b_lines, c_lines = git_show(base, path), git_show(cand, path)
    b_cov, c_cov = set(), set()
    rows = bad_b = bad_c = unparsed = no_b = no_c = short = 0
    problems = []
    for line in text.split("\n"):
        if not line.startswith("| ") or line.startswith("| Rule ID") or line.startswith("| ---"):
            continue
        rows += 1
        parts = [p.strip() for p in re.split(r"(?<!\\) \| ", line.strip().strip("|"))]
        if len(parts) != 5:
            unparsed += 1; problems.append(f"UNPARSED {parts[0][:40]} ({len(parts)} cells)"); continue
        rid, b_cell, _, c_cell, status = parts
        b, c = cell(b_cell), cell(c_cell)
        if b is None:
            no_b += 1
            if not status.startswith("added"):
                problems.append(f"NO-BASE-QUOTE {rid} [{status}] {b_cell[:60]}")
        elif not check(b_lines, b[0], b[1], b_cov):
            bad_b += 1; problems.append(f"BASE-MISMATCH {rid} B:L{b[0]} {b[1][:70]!r}")
        if c is None:
            no_c += 1
            if not status.startswith("fixed"):
                problems.append(f"NO-CAND-QUOTE {rid} [{status}] {c_cell[:60]}")
        elif not check(c_lines, c[0], c[1], c_cov):
            bad_c += 1; problems.append(f"CAND-MISMATCH {rid} C:L{c[0]} {c[1][:70]!r}")
        if b and c and len(re.findall(r"[A-Za-z]{3,}", b[1])) >= 4 and not re.search(r"[A-Za-z]{3,}", c[1]):
            short += 1; problems.append(f"FRAGMENT-CAND-QUOTE {rid} C:L{c[0]} {c[1][:40]!r} for base {b[1][:60]!r}")
    skip = re.compile(r"^\s*(```.*|---|\|[\s:|-]+\|)?\s*$")
    b_un = [i + 1 for i, l in enumerate(b_lines) if not skip.match(l) and i not in b_cov]
    c_un = [i + 1 for i, l in enumerate(c_lines) if not skip.match(l) and i not in c_cov]
    same_b, same_c = set(), set()
    for blk in difflib.SequenceMatcher(None, b_lines, c_lines, autojunk=False).get_matching_blocks():
        same_b.update(range(blk.a, blk.a + blk.size)); same_c.update(range(blk.b, blk.b + blk.size))
    b_un_same = [i for i in b_un if i - 1 in same_b]; b_un = [i for i in b_un if i - 1 not in same_b]
    c_un_same = [i for i in c_un if i - 1 in same_c]; c_un = [i for i in c_un if i - 1 not in same_c]
    total_bad += bad_b + bad_c + unparsed + short + len(b_un) + len(c_un)
    print(f"{mp.name}: path={path} rows={rows} unparsed={unparsed} base-mismatch={bad_b} cand-mismatch={bad_c} "
          f"rows-without-base={no_b} rows-without-cand={no_c} fragment-cand-quotes={short} changed-base-lines-uncovered={len(b_un)} "
          f"changed-cand-lines-uncovered={len(c_un)} identical-lines-uncovered={len(b_un_same)}/{len(c_un_same)}")
    if show_list:
        for p in problems:
            print("   ", p)
        for i in b_un:
            print(f"    BASE-UNCOVERED L{i}: {b_lines[i-1][:110]}")
        for i in c_un:
            print(f"    CAND-UNCOVERED L{i}: {c_lines[i-1][:110]}")
print("TOTAL integrity problems (mismatches + unparsed + fragment quotes + uncovered changed lines):", total_bad)
sys.exit(1 if total_bad else 0)
