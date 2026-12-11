#!/usr/bin/env python3
"""Mechanical screen of the rule maps for a changed modal class. It gives no verdict on meaning.

The rows that start at one base line are one group (as in restriction-screen.py).
  PERMIT     may, can, could, optional, allowed, permitted
  RECOMMEND  should, prefer, recommended, normally, typically, usually, by default
A group is flagged when the base text has a word of a class and the candidate text of the
group has no word of that class. A lost PERMIT word can turn a permission into an obligation.
A lost RECOMMEND word can turn a default into a rule.

Usage: modal-screen.py <rule-maps-dir>
"""
import html, re, sys
from collections import OrderedDict
from pathlib import Path

CELL = re.compile(r"^([BC]):L(\d+) <code>(.*)</code>$", re.S)
W = lambda p: re.compile(p, re.I)
CLS = {
    "PERMIT": W(r"\b(may|can|could|optional\w*|allowed|permit\w*)\b"),
    "RECOMMEND": W(r"\b(should|prefer\w*|recommend\w*|normally|typically|usually|by default|default)\b"),
}
def cell(text):
    m = CELL.match(text.strip())
    return (int(m.group(2)), html.unescape(m.group(3).replace("<br>", "\n"))) if m else None

total = 0
for mp in sorted(Path(sys.argv[1]).glob("*.md")):
    if mp.name == "restriction-screen.md":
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
        cand = " ".join(" ".join(g["cand"]).split())
        if bq == re.sub(r"C:L\d+ ", "", cand):
            continue
        for cls, rx in CLS.items():
            if rx.search(bq) and not rx.search(re.sub(r"C:L\d+ ", "", cand)):
                total += 1
                print(f"{cls} {mp.stem} {g['ids'][0]}{'..' + g['ids'][-1] if len(g['ids']) > 1 else ''}")
                print(f"    B:L{bl} {bq[:420]}")
                print(f"    {cand[:420] or '(no candidate quote)'}")
print(f"TOTAL groups: {total}")
