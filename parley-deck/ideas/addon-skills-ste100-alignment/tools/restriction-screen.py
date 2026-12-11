#!/usr/bin/env python3
"""Mechanical screen of the rule maps for a restriction word that the rewrite did not keep.

It gives no verdict on meaning. A flagged row is a candidate for a human or agent decision.
The rows that start at one base line are one group. The base text of the group is its distinct
B quotes (a quote inside a longer quote counts one time). The candidate text is all its C quotes.

  tier 1: the base quote has a word of a class, and the candidate text of the group has no
          word of that class (and no accepted equivalent).
  tier 2: the candidate text has fewer words of the class than the base quote.

Classes: NEG (never, not, no, cannot, without ...), ONLY (only, exactly ...),
BOUND (at least, at most ...), ALL (always, every, each, all).

Usage: restriction-screen.py <rule-maps-dir> [--tier2]
"""
import html, re, sys
from collections import OrderedDict
from pathlib import Path

maps_dir = sys.argv[1]
tier2 = "--tier2" in sys.argv
CELL = re.compile(r"^([BC]):L(\d+) <code>(.*)</code>$", re.S)
W = lambda p: re.compile(p, re.I)
BASE = {
    "NEG": W(r"\b(never|not|no|none|nothing|cannot|without|nor|neither|refus\w*|reject\w*|forbid\w*|forbidden|prohibit\w*)\b|n't\b"),
    "ONLY": W(r"\b(only|solely|exactly|alone|sole)\b"),
    "BOUND": W(r"\b(at least|at most|minimum|maximum|no more than|no fewer than|more than|fewer than|less than)\b"),
    "ALL": W(r"\b(always|every|each|all)\b"),
}
# Words that can carry the same restriction in the candidate.
CAND = {
    "NEG": W(BASE["NEG"].pattern + r"|\b(only|fail\w*|block\w*|stop\w*|exclud\w*|avoid\w*|invalid\w*|outside|leave|except|unless)\b"),
    "ONLY": W(BASE["ONLY"].pattern + r"|" + BASE["NEG"].pattern + r"|\b(one|single)\b"),
    "BOUND": W(BASE["BOUND"].pattern),
    "ALL": W(BASE["ALL"].pattern + r"|\b(any|both|complete|whole|full)\b"),
}

def cell(text):
    m = CELL.match(text.strip())
    return (int(m.group(2)), html.unescape(m.group(3).replace("<br>", "\n"))) if m else None

t1 = t2 = 0
for mp in sorted(Path(maps_dir).glob("*.md")):
    if mp.name == "restriction-screen.md":  # the screen dispositions, not a clause map
        continue
    groups = OrderedDict()
    for line in mp.read_text(encoding="utf-8").split("\n"):
        if not line.startswith("| ") or line.startswith("| Rule ID") or line.startswith("| ---"):
            continue
        parts = [p.strip() for p in re.split(r"(?<!\\) \| ", line.strip().strip("|"))]
        if len(parts) != 5:
            continue
        b, c = cell(parts[1]), cell(parts[3])
        if b is None:
            continue
        g = groups.setdefault(b[0], {"ids": [], "base": [], "cand": []})
        g["ids"].append(parts[0])
        if b[1] not in g["base"]:
            g["base"].append(b[1])
        if c is not None and f"C:L{c[0]} {c[1]}" not in g["cand"]:
            g["cand"].append(f"C:L{c[0]} {c[1]}")
    for bl, g in groups.items():
        norm = [" ".join(q.split()) for q in g["base"]]
        bq = " / ".join(q for q in norm if not any(q != o and q in o for o in norm))
        cand = " ".join(g["cand"])
        for cls in BASE:
            nb = len(BASE[cls].findall(bq))
            if nb == 0:
                continue
            nc = len(CAND[cls].findall(re.sub(r"C:L\d+ ", "", cand)))
            tier = 1 if nc == 0 else (2 if nc < nb else 0)
            if tier == 1 or (tier == 2 and tier2):
                t1 += tier == 1; t2 += tier == 2
                print(f"T{tier} {cls} {mp.stem} {g['ids'][0]}{'..' + g['ids'][-1] if len(g['ids']) > 1 else ''}")
                print(f"    B:L{bl} {bq[:420]}")
                print(f"    {' '.join(cand.split())[:420] or '(no candidate quote)'}")
print(f"TOTAL tier-1 groups: {t1}" + (f"; tier-2 groups: {t2}" if tier2 else ""))
