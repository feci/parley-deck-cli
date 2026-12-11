#!/usr/bin/env python3
"""Mechanical screen for identifiers and numbers that the rewrite did not keep, and for new ones.

For each rewritten file it compares the base commit with the candidate commit:
  LOST-CODE  a code span (`...`) of the base that the candidate file does not have
  NEW-CODE   a code span of the candidate that the base file does not have
  LOST-NUM   a number of the base prose that the candidate file does not have
  NEW-NUM    a number of the candidate prose that the base file does not have
It gives no verdict on meaning. Agreed additions of FINAL.md (writing section, section 15 block,
fixes F1 to F7) are in the NEW lists.

Usage: token-screen.py <skill-repo> <base-commit> <candidate-commit> <rule-maps-dir>
"""
import re, subprocess, sys
from pathlib import Path

repo, base, cand, maps_dir = sys.argv[1:5]
SPAN = re.compile(r"`([^`\n]+)`")
NUM = re.compile(r"(?<![\w.#§-])\d+(?:[.,]\d+)*(?![\w-])")

def show(commit, path):
    return subprocess.run(["git", "-C", repo, "show", f"{commit}:{path}"],
                          capture_output=True, text=True, check=True).stdout

def tokens(text):
    code, nums = {}, {}
    for n, line in enumerate(text.split("\n"), 1):
        for s in SPAN.findall(line):
            code.setdefault(" ".join(s.split()), n)
        for s in NUM.findall(SPAN.sub(" ", line)):
            nums.setdefault(s, n)
    return code, nums

total = 0
for mp in sorted(Path(maps_dir).glob("*.md")):
    if mp.name == "restriction-screen.md":
        continue
    path = re.search(r"`[0-9a-f]{7,40}:([^`]+)`", mp.read_text(encoding="utf-8")).group(1)
    b_text, c_text = show(base, path), show(cand, path)
    (bc, bn), (cc, cn) = tokens(b_text), tokens(c_text)
    flat_c, flat_b = " ".join(c_text.split()), " ".join(b_text.split())
    rows = [("LOST-CODE", "B", t, n) for t, n in bc.items() if t not in cc and t not in flat_c]
    rows += [("LOST-NUM", "B", t, n) for t, n in bn.items() if t not in cn]
    rows += [("NEW-CODE", "C", t, n) for t, n in cc.items() if t not in bc and t not in flat_b]
    rows += [("NEW-NUM", "C", t, n) for t, n in cn.items() if t not in bn]
    print(f"## {path}: " + ", ".join(f"{k}={sum(r[0] == k for r in rows)}" for k in ("LOST-CODE", "LOST-NUM", "NEW-CODE", "NEW-NUM")))
    for kind, side, tok, n in sorted(rows, key=lambda r: (r[0], r[3])):
        print(f"  {kind} {side}:L{n} `{tok}`")
    total += len(rows)
print("TOTAL entries:", total)
