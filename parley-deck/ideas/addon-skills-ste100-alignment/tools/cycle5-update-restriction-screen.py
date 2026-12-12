"""Fix-up cycle 5: update rule-maps/restriction-screen.md. Candidate quotes are copied from the committed skill file."""
import re, subprocess, sys
path, repo, commit, tools = sys.argv[1:5]
src = subprocess.run(["git", "-C", repo, "show", f"{commit}:skills/parley-worktrees/SKILL.md"],
                     capture_output=True, text=True, check=True).stdout.split("\n")
blob = subprocess.run(["git", "-C", repo, "rev-parse", f"{commit}:skills/parley-worktrees/SKILL.md"],
                      capture_output=True, text=True, check=True).stdout.strip()
OLD = "29d82ef8b3baa5505714896c06c2ebe9578aa5f8"

def esc(t):
    for a, b in (("&", "&amp;"), ("<", "&lt;"), (">", "&gt;"), ("`", "&#96;"), ("_", "&#95;"), ("*", "&#42;"), ("|", "&#124;")):
        t = t.replace(a, b)
    return t

def part(n, start, end):
    line = src[n - 1]
    a = line.index(start); b = line.index(end, a) + len(end)
    return line[a:b]

def q(n, start, end):
    return f"C:L{n} <code>{esc(part(n, start, end))}</code>"

lines = open(path, encoding="utf-8").read().split("\n")
assert lines[0] == "# Restriction screen for fix-up cycles 2 to 4"
lines[0] = "# Restriction screen for fix-up cycles 2 to 5"
a = lines.index("## skills/parley-worktrees/SKILL.md")
b = lines.index("## New entries after repair")
shifted = 0
def shift(m):
    global shifted
    n = int(m.group(1))
    assert not 248 <= n <= 255, n
    if n >= 257:
        shifted += 1
        return f"C:L{n + 2} "
    return m.group(0)
done = set()
for i in range(a, b):
    l = lines[i]
    if l.startswith("Candidate blob `"):
        assert OLD in l; lines[i] = l.replace(OLD, blob); continue
    if not l.startswith("| T"):
        continue
    if l.startswith("| T1 | worktrees-213..worktrees-214 | ONLY | B:L291–292 | repaired | "):
        lines[i] = ("| T1 | worktrees-213..worktrees-214 | ONLY | B:L291–292 | fixed-R06 | "
                    + q(256, "Proceed only after exit 0.", "Proceed only after exit 0.") + "<br>"
                    + q(258, "With an upstream,", "not `HEAD`.") + "<br>"
                    + q(258, "Without an upstream,", "\"not fully merged\".")
                    + " | The base sentence was false for a branch with an upstream (review round 06). The owner authorized the fix. "
                      "The candidate names the ref that &#96;-d&#96; checks in each case. It makes exit 0 of the ancestry check the condition for each deletion. "
                      "The current screen does not flag this group, because line 256 contains &#96;only&#96;. |")
        done.add(213); continue
    if l.startswith("| T2 | worktrees-215 | NEG | B:L292–294 | kept | "):
        lines[i] = ("| T2 | worktrees-215 | NEG | B:L292–294 | fixed-R06 | "
                    + q(258, "Section 3.5 sets that upstream", "a merge into `integration/<slug>`.") + "<br>"
                    + q(258, "Without an upstream,", "\"not fully merged\".")
                    + " | The candidate keeps the failure from the base repository and limits it to a branch without an upstream. "
                      "That limit is the correction of review round 06. The current screen does not flag this group. |")
        done.add(215); continue
    lines[i] = re.sub(r"C:L(\d+) ", shift, l)
assert done == {213, 215}, done

m = lines.index("### Modal screen")
modal = {
 "| `worktrees-208` | PERMIT | 283–286 / 248–251 | kept |":
   "| `worktrees-208` | PERMIT | 283–286 / 248–253 | fixed-R06 | The base comment said that `-d` can confirm the merge. That is false for a branch with an upstream (review round 06). C248 says “Confirm that integration/<slug> contains the feature branch tip before either deletion.” The command at C250 does that check. |",
 "| `worktrees-215` | RECOMMEND | 292–299 / 256–258 | repaired |":
   "| `worktrees-215` | RECOMMEND | 292–299 / 256–260 | fixed-R06 | C256 requires the ancestry check before either deletion. C258 says “After exit 0, prefer `git branch -d` from the integration worktree”. The preference stays a preference. C258 limits the base repository failure to a branch without an upstream. C260 keeps the rule for `-D`. |",
 "| `worktrees-278` | PERMIT | 386–387 / 321 | kept |": None,
 "| `worktrees-361` | RECOMMEND | 493–496 / 393–395 | rationale |": None,
}
seen = 0
for i in range(m, len(lines)):
    for key, repl in modal.items():
        if lines[i].startswith(key):
            seen += 1
            if repl is None:
                lines[i] = lines[i].replace("/ 321 |", "/ 323 |").replace("/ 393–395 |", "/ 395–397 |")
            else:
                lines[i] = repl
            if "worktrees-208" in key:
                lines.insert(i + 1, "| `worktrees-209` | PERMIT | 284 / 249 | fixed-R06 | New group in cycle 5. The base line is the second line of the same false comment. C249 says “Proceed only after exit 0. On a non-zero exit, stop and keep both branches.” The `&&` chain at C250 to C253 stops both deletions. |")
            break
assert seen == 4, seen

def total(name):
    t = open(f"{tools}/{name}-screen-{commit}.txt", encoding="utf-8").read().rstrip("\n").split("\n")[-1]
    assert t.startswith("TOTAL"), t
    return t

text = "\n".join(lines).rstrip("\n") + f"""

## Cycle 5 results

Fix-up cycle 5 changed one skill file: `skills/parley-worktrees/SKILL.md`, now at blob `{blob}` (skill commit `{commit}`).
The change is the fix of review round 06 for the branch deletion defect. The owner authorized it on 2026-12-12.
The record keeps all 196 restriction entries. Two of them changed in place in the worktrees section:
`T1 ONLY worktrees-213..worktrees-214` and `T2 NEG worktrees-215` now have the disposition `fixed-R06`.
In that section, each candidate line after line 256 moved by 2. The text of those lines did not change.
The modal record now has 27 entries. `worktrees-209` is new. `worktrees-208` and `worktrees-215` changed. Two entries moved by 2 lines.
The status `fixed-R06` is not in `FINAL.md` section 5. `IMPLEMENTATION.md` records the deviation and its authority.

```text
restriction screen: {total("restriction")}
modal screen:       {total("modal")}
token screen:       {total("token")}
```

The restriction screen has one group less than at `6bbf452`: it does not flag `T1 ONLY worktrees-213..worktrees-214`.
The modal screen has one group more: `PERMIT worktrees-209`.
The token screen has one entry more: `NEW-CODE C:L256` for the `git merge-base --is-ancestor` command in the explanation.
The command is also in the code block at line 250. Two earlier entries moved to `C:L305` and `C:L384`.

[Restriction screen at {commit}](../tools/restriction-screen-{commit}.txt) · [Modal screen at {commit}](../tools/modal-screen-{commit}.txt) · [Token screen at {commit}](../tools/token-screen-{commit}.txt) · [Signed fixes](../review/consensus.md#agreed-fixes)
"""
open(path, "w", encoding="utf-8").write(text)
print(f"candidate line references moved: {shifted}")
