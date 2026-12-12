"""Fix-up cycle 5: update rule-maps/worktrees.md. Candidate quotes are copied from the committed skill file."""
import re, subprocess, sys
mp, repo, commit = sys.argv[1:4]
src = subprocess.run(["git", "-C", repo, "show", f"{commit}:skills/parley-worktrees/SKILL.md"],
                     capture_output=True, text=True, check=True).stdout.split("\n")
blob = subprocess.run(["git", "-C", repo, "rev-parse", f"{commit}:skills/parley-worktrees/SKILL.md"],
                      capture_output=True, text=True, check=True).stdout.strip()

def esc(t):
    for a, b in (("&", "&amp;"), ("<", "&lt;"), (">", "&gt;"), ("`", "&#96;"), ("_", "&#95;"), ("*", "&#42;"), ("|", "&#124;")):
        t = t.replace(a, b)
    return t.replace("\n", "<br>")

def L(n):                       # the full text of candidate line n
    return src[n - 1]

def part(n, start, end):        # a part of candidate line n, from the text `start` through the text `end`
    line = src[n - 1]
    a = line.index(start); b = line.index(end, a) + len(end)
    return line[a:b]

T = "`"
new = {  # row: (actor/action text or None to keep, candidate line, candidate quote)
 "worktrees-208": (f"S107. Before either deletion, confirm that {T}integration/<slug>{T} contains the tip of the feature branch.", 248, L(248)),
 "worktrees-209": ("S107. Proceed only after exit 0. On a non-zero exit, stop and keep both branches.", 249, L(249)),
 "worktrees-210": (f"Run the ancestry check first. Chain the local deletion in the integration worktree to it with {T}&&{T}.", 250, L(250) + "\n" + L(251)),
 "worktrees-211": (f"Delete the local branch with {T}-d{T} as one part of the chain.", 252, L(252)),
 "worktrees-212": ("S108. Delete the remote branch only after the ancestry check and the local deletion exit 0.", 253, L(253)),
 "worktrees-213": (f"S109. Branch deletion. Run the ancestry check before either deletion. Proceed only after exit 0. Chain both deletions with {T}&&{T}. On a non-zero exit, merge the branch or leave it unmerged.", 256, L(256)),
 "worktrees-214": (f"S109. With an upstream, {T}git branch -d{T} checks the branch against its upstream, not {T}HEAD{T}. Section 3.5 sets that upstream, so {T}-d{T} does not confirm a merge into {T}integration/<slug>{T}. The base sentence was false for a branch with an upstream.", 258, part(258, "With an upstream,", "a merge into `integration/<slug>`.")),
 "worktrees-215": (f"S110. Without an upstream, {T}-d{T} checks {T}HEAD{T}, so {T}-d{T} from the base repository usually fails with \"not fully merged\".", 258, part(258, "Without an upstream,", "\"not fully merged\".")),
 "worktrees-216": (f"S111, S112, S113. For the preferred method, after exit 0, use {T}git branch -d{T} from the integration worktree with {T}git -C <integration-worktree>{T} or {T}cd{T}.", 258, part(258, "After exit 0, prefer", "or `cd`.")),
 "worktrees-385": (f"S196. Run the ancestry check before the local deletion, in one {T}&&{T} chain. Use {T}-D{T} only after the merge is verified.", 421, L(421) + "\n" + L(422)),
}
assert L(248).startswith("# Confirm that") and L(253).lstrip().startswith("&& git push origin --delete") and L(260).startswith("> If you must")
assert L(420).startswith("cleanup ") and L(423).startswith("prune ") and L(424).startswith("repair ")

out, changed, shifted = [], 0, 0
for line in open(mp, encoding="utf-8").read().split("\n"):
    if line.startswith("B identifies `47f0215:skills/parley-worktrees/SKILL.md`."):
        line = f"B identifies `47f0215:skills/parley-worktrees/SKILL.md`. C identifies the cycle 5 file at Git blob `{blob}`."
    elif line.startswith("| worktrees-"):
        parts = re.split(r"(?<!\\) \| ", line.strip().strip("|").strip())
        assert len(parts) == 5, line[:60]
        rid = parts[0].strip()
        if rid in new:
            text, n, quote = new[rid]
            parts[2] = esc(text)
            parts[3] = f"C:L{n} <code>{esc(quote)}</code>"
            parts[4] = "fixed-R06"
            changed += 1
        else:
            def shift(m):
                global shifted
                n = int(m.group(1))
                if n >= 420:
                    shifted += 1; return f"C:L{n + 3} "
                if n >= 257:
                    shifted += 1; return f"C:L{n + 2} "
                assert not 248 <= n <= 256, (rid, n)
                return m.group(0)
            parts[3] = re.sub(r"C:L(\d+) ", shift, parts[3])
        line = "| " + " | ".join(parts) + " |"
    out.append(line)
text = "\n".join(out)
marker = "\nCycle 2 decisions appear in the [restriction screen](restriction-screen.md).\n"
assert text.count(marker) == 1
note = f"""
### Cycle 5 fix (review round 06)

The owner authorized one fix after `FINAL.md`: the branch deletion defect of section 3.8 and of the quick reference.
The base text said that `git branch -d` confirms a merge into the checked-out branch. That is false for a branch with an upstream.
Ten rows have the status `fixed-R06`: `worktrees-208` to `worktrees-216` and `worktrees-385`.
`FINAL.md` section 5 does not list this status. `IMPLEMENTATION.md` records the deviation and its authority.
The text of the other rows did not change. Their candidate lines moved by 2 after line 256 and by 3 after line 419.
"""
text = text.replace(marker, note + marker)
open(mp, "w", encoding="utf-8").write(text)
print(f"rows changed: {changed}; candidate line references moved: {shifted}; blob {blob}")
