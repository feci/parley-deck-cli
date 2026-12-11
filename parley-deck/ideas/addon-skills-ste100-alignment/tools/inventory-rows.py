#!/usr/bin/env python3
"""Print the clause-map rows of the cycle 3 inventory, one block for each row ID.

It reads the row IDs from the section `### AC-8 inventory before repair` of IMPLEMENTATION.md
(`## Fix-up cycle 3`) and prints the base cell and the candidate cell of each row from the
current clause maps. It is a mechanical extract. It gives no verdict on meaning.

Usage: inventory-rows.py <IMPLEMENTATION.md> <rule-maps-dir>
"""
import html, re, sys
from pathlib import Path

impl, maps_dir = sys.argv[1:3]
text = Path(impl).read_text(encoding="utf-8")
sec = text[text.index("## Fix-up cycle 3"):]
sec = sec[sec.index("### AC-8 inventory before repair"):sec.index("### Quote spans on identical source lines")]
rows = {}
for mp in sorted(Path(maps_dir).glob("*.md")):
    if mp.name == "restriction-screen.md":
        continue
    for line in mp.read_text(encoding="utf-8").split("\n"):
        if not line.startswith("| ") or line.startswith("| Rule ID") or line.startswith("| ---"):
            continue
        parts = [p.strip() for p in re.split(r"(?<!\\) \| ", line.strip().strip("|"))]
        if len(parts) == 5:
            rows[parts[0]] = parts
clean = lambda c: " ".join(html.unescape(c.replace("<code>", "").replace("</code>", "").replace("<br>", " ")).split())
total = missing = 0
for block in re.split(r"^#### ", sec, flags=re.M)[1:]:
    path, body = block.split("\n", 1)
    ids = re.findall(r"`([a-z-]+-\d+)`", body)
    print(f"\n## {path.strip()} ({len(ids)} rows)\n")
    for rid in ids:
        total += 1
        r = rows.get(rid)
        if r is None:
            missing += 1; print(f"{rid}\n  MISSING in the clause maps\n"); continue
        print(f"{rid} [{r[4]}]\n  {clean(r[1])}\n  {clean(r[3])}\n")
print(f"TOTAL rows: {total}; missing: {missing}")
