#!/usr/bin/env python3
"""Apply the three replacement blocks of the cycle 5 review consensus to the skill worktree.

The tool copies each block from the consensus file. No text is typed by hand.
It refuses to run when a target line is not the line that the consensus names.

Usage: apply-consensus-cycle5.py <review/consensus.md> <skill-repo>
"""
import sys

cons = open(sys.argv[1], encoding="utf-8").read().split("\n")
repo = sys.argv[2]

def block(marker):
    i = next(n for n, l in enumerate(cons) if marker in l)
    a = next(n for n in range(i, len(cons)) if cons[n].lstrip().startswith("```"))
    fence = cons[a].strip().rstrip("abcdefghijklmnopqrstuvwxyz")
    indent = len(cons[a]) - len(cons[a].lstrip())
    b = next(n for n in range(a + 1, len(cons)) if cons[n].strip() == fence)
    return [l[indent:] for l in cons[a + 1:b]]

span1 = block("**Span 1: replace `skills/parley-worktrees/SKILL.md:248-256`")
span2 = block("**Span 2: replace `skills/parley-worktrees/SKILL.md:418-419`")
changelog = block("Replace `CHANGELOG.md:3-9` with the exact text below")

p = f"{repo}/skills/parley-worktrees/SKILL.md"
skill = open(p, encoding="utf-8").read().split("\n")
assert skill[247].startswith("# Delete the local branch from a worktree"), skill[247]
assert skill[255].startswith("> **Branch deletion.** After the merge"), skill[255]
assert skill[256] == "" and skill[257].startswith("> If you must delete from elsewhere"), skill[257]
assert skill[417].startswith("cleanup     git worktree remove"), skill[417]
assert "branch -d feature/<slug>/<agent-id>" in skill[418] and skill[419].startswith("prune "), skill[418]
assert span2[0] == skill[417], "line 1 of span 2 must be the unchanged line 418"
skill = skill[:247] + span1 + skill[256:417] + span2 + skill[419:]
open(p, "w", encoding="utf-8").write("\n".join(skill))

p = f"{repo}/CHANGELOG.md"
log = open(p, encoding="utf-8").read().split("\n")
assert log[2] == "## 2.22.0 (2026-12-11)" and log[9] == "" and log[10].startswith("## 2.21.0"), log[2:11]
assert changelog[2:7] == log[4:9], "the five earlier lines of the entry must stay byte-identical"
log = log[:2] + changelog + log[9:]
open(p, "w", encoding="utf-8").write("\n".join(log))
print(f"applied: span 1 ({len(span1)} lines), span 2 ({len(span2)} lines), changelog entry ({len(changelog)} lines)")
