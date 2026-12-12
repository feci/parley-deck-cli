---
agent: hermes-1
idea: addon-skills-ste100-alignment
review-round: 6
date: 2026-12-12
reviewed-commit: 6bbf452693424d431d9b68c7c019d2d56b7e9b29
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
deck-commit: e4613b2cdc4dbe21cbf62645ef48d65b6b7f6cc9
responding-to:
  - parley-deck/ideas/addon-skills-ste100-alignment/review/consensus-cycle-05-blocked.md
  - parley-deck/ideas/addon-skills-ste100-alignment/review/round-05/hermes-1.md
  - parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

`PRIMARY` I ran `parley protocol packet --dir . --phase 6 --track deliberation --idea addon-skills-ste100-alignment --json` in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100`.
I read the packet file at `body_path`.
The command returned `context_mode: full` and `fallback_reason: ""`.
`source_sha256` and `packet_sha256` both equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`body_path` is `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100/.parley-runtime/protocol-packets/full-phase6-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.

## User direction

`PRIMARY` `parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:41-51` records the owner ruling on the escalation `parley-deck/inbox/claude-1-to-user_addon-skills-ste100-alignment_cycle-5-branch-delete.md`.

> The owner answered in chat on 2026-12-12: "Opraviť v 2.22.0 (Recommended)". Translation: "Fix it in 2.22.0 (recommended)." Fix-up cycle 5 is authorized for this defect only.

I concur with this operator ruling.
It authorizes fix-up cycle 5 for the branch-deletion defect in `skills/parley-worktrees/SKILL.md` and the matching `CHANGELOG.md` update before release `2.22.0`.

## Summary

Commit `6bbf452` has one `MAJOR` defect in `skills/parley-worktrees/SKILL.md` (§3.8 and `Quick reference`) and one `MINOR` release-note gap in `CHANGELOG.md`.
Section 3.5 sets the feature branch upstream with `git push -u`.
Then `git branch -d` checks that upstream instead of `HEAD`, deletes the unmerged local branch, and lets `git push origin --delete` delete the remote branch.
A `git merge-base --is-ancestor` check before either deletion stops that data loss in all four tested cases and keeps every `FINAL.md` limit intact.

## Refutation attempts

### 1. Reproducing the defect on `6bbf452` and checking Git documentation

`PRIMARY` I checked `man git-branch` (`lines 91-94`) on this host:

```text
     -d, --delete
	 Delete a branch. The branch must be fully merged in its upstream
	 branch, or in HEAD if no upstream was set with --track or
	 --set-upstream-to.
```

`PRIMARY` I read `skills/parley-worktrees/SKILL.md` at `6bbf452` and at base `47f0215` via `git show`.
Both revisions push the feature branch with `-u` (`6bbf452:L197`, `47f0215:L229`).
Both then run `git -C ... branch -d` and `git push origin --delete` (`6bbf452:L248-256,L419` and `47f0215:L283-299,L528`).

`PRIMARY` I created a temporary repository and bare origin under `/tmp`.
I ran §3.3 and §3.5 (`git push -u`), skipped the §3.6 merge, and ran the §3.8 cleanup commands on both Git binaries.
Each test script deleted its temporary repository on exit.
I verified that `ls -d /tmp/parley-worktrees-r06-*` returned zero paths.

Observed output on `/opt/homebrew/bin/git` (`git version 2.56.1`):

```text
$ git push -u origin feature/demo/agent-a
To /tmp/parley-worktrees-r06-defect2.9yfAXA/origin.git
 * [new branch]      feature/demo/agent-a -> feature/demo/agent-a
branch 'feature/demo/agent-a' set up to track 'origin/feature/demo/agent-a'.

=== REVS BEFORE CLEANUP ===
integration/demo 3e6eac0
feature/demo/agent-a de7f9f1
origin/feature/demo/agent-a de7f9f1

$ git -C "$TMPBASE/worktrees/demo-integration" merge-base --is-ancestor feature/demo/agent-a integration/demo
merge-base exit=1

$ git worktree remove "$TMPBASE/worktrees/demo-impl-agent-a"
worktree remove exit=0

$ git -C "$TMPBASE/worktrees/demo-integration" branch -d feature/demo/agent-a
warning: deleting branch 'feature/demo/agent-a' that has been merged to
         'refs/remotes/origin/feature/demo/agent-a', but not yet merged to HEAD
Deleted branch feature/demo/agent-a (was de7f9f1).
branch -d exit=0

$ git push origin --delete feature/demo/agent-a
To /tmp/parley-worktrees-r06-defect2.9yfAXA/origin.git
 - [deleted]         feature/demo/agent-a
push --delete exit=0

$ git ls-remote --heads origin
3e6eac047c9db342c320a858a62a3b3d78fb2a26	refs/heads/integration/demo
3e6eac047c9db342c320a858a62a3b3d78fb2a26	refs/heads/main
```

`PRIMARY` The default `/usr/bin/git` (`git version 2.54.0 (Apple Git-157)`) reproduced the exact same defect:

```text
$ git -C "$TMPBASE/worktrees/demo-integration" merge-base --is-ancestor feature/demo/agent-a integration/demo
exit=1
$ git worktree remove "$TMPBASE/worktrees/demo-impl-agent-a"
worktree remove exit=0
$ git -C "$TMPBASE/worktrees/demo-integration" branch -d feature/demo/agent-a
warning: deleting branch 'feature/demo/agent-a' that has been merged to
         'refs/remotes/origin/feature/demo/agent-a', but not yet merged to HEAD
Deleted branch feature/demo/agent-a (was f27c4a1).
branch -d exit=0
$ git push origin --delete feature/demo/agent-a
To /tmp/parley-worktrees-r06-defect.0vRlXi/origin.git
 - [deleted]         feature/demo/agent-a
push --delete exit=0
```

Both tests confirm that `git branch -d` exits `0` and deletes the unmerged local branch when its upstream is `origin/feature/<slug>/<agent-id>`.
The next command deletes the remote branch, so neither local nor remote refs keep the unmerged commit.

### 2. Full search across all six skills under `skills/`

`PRIMARY` I searched every file under `skills/` at `6bbf452` with both `git grep` and `/usr/bin/grep -rn`.
I inspected every hit in context.

Search across all six skills (`git grep`):

```text
$ git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill grep -nE '(branch[[:space:]]+-[dD]|--delete|-d[[:space:]]|`-d`|not fully merged|merge-base|is-ancestor|delete.*branch|branch.*delet|remote branch|push[[:space:]]+-u)' -- skills/
skills/parley-deck/references/COOPERATION.md:1100:7. Deletes the `idea/<slug>` branch (GitHub's auto-delete-branch on merge is fine).
skills/parley-worktrees/SKILL.md:125:git push -u origin idea/<slug>/round-01-<agent-id>
skills/parley-worktrees/SKILL.md:154:  push -u origin integration/<slug>
skills/parley-worktrees/SKILL.md:197:git push -u origin feature/<slug>/<agent-id>
skills/parley-worktrees/SKILL.md:249:# so `-d` can confirm the feature branch is merged into integration:
skills/parley-worktrees/SKILL.md:251:  branch -d feature/<slug>/<agent-id>
skills/parley-worktrees/SKILL.md:253:git push origin --delete feature/<slug>/<agent-id>   # delete the merged remote branch
skills/parley-worktrees/SKILL.md:256:> **Branch deletion.** After the merge, prefer `git branch -d` from the integration worktree. Here, `-d` requires a merge into the currently checked-out branch. The merge target is `integration/<slug>`. The base repository's HEAD can differ, so `-d` there usually fails with "not fully merged". Use `git -C <integration-worktree>` or enter that directory with `cd`.
skills/parley-worktrees/SKILL.md:258:> If you must delete from elsewhere, verify that the feature branch was pushed and merged into `integration/<slug>`. Confirm that integration reached the default branch or that its PR/MR merged. Only then use `git branch -D feature/<slug>/<agent-id>`. Forced deletion skips the merge check and can drop unmerged commits.
skills/parley-worktrees/SKILL.md:384:- `refs/stash`, branch deletion, and force-push affect other worktrees. Avoid `git stash` and force-push between agents. Use WIP commits on the agent's branch. Coordinate any force-push.
skills/parley-worktrees/SKILL.md:419:            git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id>   # -d from integration; -D only after merge verified
[exit 0]
```

Independent filesystem check with `/usr/bin/grep -rnE` on the other five skills and `git grep` on all `references/` directories:

```text
$ /usr/bin/grep -rnE 'git[[:space:]]+branch|branch[[:space:]]+-[dD]|--delete' /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill/skills/parley-deck/ /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill/skills/parley-design/ /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill/skills/parley-design-check/ /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill/skills/parley-tracker/ /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill/skills/parley-bidding/; echo "exit=$?"
exit=1

$ git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill grep -nE 'git[[:space:]]+branch|branch[[:space:]]+-[dD]|--delete|`-d`|not fully merged' -- 'skills/*/references/'; echo "exit=$?"
exit=1
```

Results of the six-skill audit:

- `skills/parley-worktrees/SKILL.md`: **affected in two spans.**
- Span 1 (`§3.8 Cleanup`, `6bbf452:L248-256`): covers the comment (`L248-249`), deletion commands (`L250-253`), and explanation (`L256`). Line `258` covers `-D` after explicit merge verification and stays accurate. Line `384` warns only that branch deletion affects other worktrees. Lines `125` and `154` push round and integration branches with `-u` and give no `branch -d` cleanup command.
- Span 2 (`## Quick reference`, `6bbf452:L418-419`): runs `git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id>` with comment `# -d from integration; -D only after merge verified` and omits an ancestry check.
- `skills/parley-deck/` (including all `references/*.md`): **no defect.** `COOPERATION.md:1100` and `:1138` describe PR-merge deletion on GitHub and do not use `git branch -d` as merge proof. `COOPERATION.md` is also frozen (`FINAL.md:259`).
- `skills/parley-design/` (including `references/`): **no defect** (`exit=1`).
- `skills/parley-design-check/`: **no defect** (`exit=1`).
- `skills/parley-tracker/` (including `templates/`): **no defect** (`exit=1`).
- `skills/parley-bidding/` (including all 11 `references/*.md` files): **no defect** (`exit=1`).

### 3. Testing the proposed command sequence across all four cases

`PRIMARY` I tested the proposed §3.8 sequence in a temporary repository under `/tmp` with `/opt/homebrew/bin/git` (`git version 2.56.1`).
I ran all four required cases.
In Cases 2 and 4 (without upstream), I ran `git push origin feature/demo/<agent>` without `-u`.
That gave a remote branch while no local upstream existed.

`PRIMARY` I also ran a separate temporary repository for local-only branches that were never pushed.
When merged, both `merge-base` and `branch -d` exited `0`.
When unmerged, both `merge-base` and `branch -d` exited `1`.
Each script deleted its temporary repository on exit.

Verbatim output and exit codes for all four cases:

```text
=== GIT VERSION ===
git version 2.56.1

=== Case 1: Merged branch, with upstream (git push -u) ===
+ feature/demo/m-up 69cc120 (.../worktrees/demo-impl-m-up) [origin/feature/demo/m-up] [m-up] demo: implement
+ integration/demo  98445f5 (.../worktrees/demo-integration) [origin/integration/demo: ahead 2] [m-up] demo: integrate
status exit=0
worktree remove exit=0
merge-base --is-ancestor exit=0
Deleted branch feature/demo/m-up (was 69cc120).
branch -d exit=0
To /tmp/parley-worktrees-r06-test4final.5Bp40f/origin.git
 - [deleted]         feature/demo/m-up
push --delete exit=0

=== Case 2: Merged branch, without upstream (git push without -u) ===
+ feature/demo/m-no b37e6c1 (.../worktrees/demo-impl-m-no) [m-no] demo: implement
+ integration/demo  93fd8a6 (.../worktrees/demo-integration) [origin/integration/demo: ahead 4] [m-no] demo: integrate
status exit=0
worktree remove exit=0
merge-base --is-ancestor exit=0
Deleted branch feature/demo/m-no (was b37e6c1).
branch -d exit=0
To /tmp/parley-worktrees-r06-test4final.5Bp40f/origin.git
 - [deleted]         feature/demo/m-no
push --delete exit=0

=== Case 3: Unmerged branch, with upstream (git push -u) ===
+ feature/demo/u-up e28c98f (.../worktrees/demo-impl-u-up) [origin/feature/demo/u-up] [u-up] demo: implement
+ integration/demo  93fd8a6 (.../worktrees/demo-integration) [origin/integration/demo: ahead 4] [m-no] demo: integrate
status exit=0
worktree remove exit=0
merge-base --is-ancestor exit=1
stopped after merge-base exit=1; local ref kept: e28c98f; remote ref kept: e28c98f122b4e4514304e9621047682deee7be2b	refs/heads/feature/demo/u-up

=== Case 4: Unmerged branch, without upstream (git push without -u) ===
+ feature/demo/u-no 6cc0ad9 (.../worktrees/demo-impl-u-no) [u-no] demo: implement
+ integration/demo  93fd8a6 (.../worktrees/demo-integration) [origin/integration/demo: ahead 4] [m-no] demo: integrate
status exit=0
worktree remove exit=0
merge-base --is-ancestor exit=1
stopped after merge-base exit=1; local ref kept: 6cc0ad9; remote ref kept: 6cc0ad950d052e318b6de27eff04906d963c80df	refs/heads/feature/demo/u-no

=== Control check on Case 3 and Case 4 (what bare branch -d does without merge-base) ===
warning: deleting branch 'feature/demo/u-up' that has been merged to
         'refs/remotes/origin/feature/demo/u-up', but not yet merged to HEAD
Deleted branch feature/demo/u-up (was e28c98f).
Case 3 unguarded branch -d exit=0
error: the branch 'feature/demo/u-no' is not fully merged
hint: If you are sure you want to delete it, run 'git branch -D feature/demo/u-no'
hint: Disable this message with "git config set advice.forceDeleteBranch false"
Case 4 unguarded branch -d exit=1
```

Summary of the four cases:

| Case | Upstream set | Merged into `integration/demo` | `merge-base --is-ancestor` exit | Outcome under proposed sequence |
| --- | --- | --- | ---: | --- |
| 1 | Yes (`git push -u`) | Yes | `0` | `branch -d` exits `0`. `push --delete` exits `0`. Both branches delete cleanly. |
| 2 | No (`git push` without `-u`) | Yes | `0` | `branch -d` exits `0`. `push --delete` exits `0`. Both branches delete cleanly. |
| 3 | Yes (`git push -u`) | No | `1` | Sequence stops. Both local (`e28c98f`) and remote refs stay intact. Bare `branch -d` exited `0` and deleted the branch. |
| 4 | No (`git push` without `-u`) | No | `1` | Sequence stops. Both local (`6cc0ad9`) and remote refs stay intact. Bare `branch -d` exited `1` with "not fully merged". |

`PRIMARY` I also tested one extra edge case on Git `2.56.1`.
A local branch merged into `integration/demo` had one extra commit not pushed to `origin/feature/demo/agent-x`.
In that case, `git merge-base --is-ancestor` exited `0`, and `git -C <integration> branch -d` exited `1` with a warning that the branch was not merged to its upstream.
That fails safe and keeps the branch.
The existing `-D` fallback at line `258` already covers intentional deletion after verified merge.

### 4. Checking the proposed text against `FINAL.md` limits

`PRIMARY` I applied the two proposed replacements to an in-memory copy of `skills/parley-worktrees/SKILL.md` in Python.
I wrote a temporary copy under `/tmp`, ran `ste-measure.py`, and ran the `commonmark` scanner logic from `test/design-addons.test.js`.
I removed the temporary copy right after the checks.

- **Byte count:** `skills/parley-worktrees/SKILL.md` grows from `23,392` B (`422` lines) at `6bbf452` to `24,008` B (`428` lines). The net growth is `+616` B. Base `47f0215` was `25,837` B. `FINAL.md` sets no byte cap on `skills/parley-worktrees/SKILL.md`. Binding caps apply only to `skills/parley-deck/SKILL.md` and `skills/parley-design/*`.
- **Advisory `ste-measure.py` on the patched file:**

```text
file                                                        sent  >20w  >25w  %>25  max par>6 emdash  semi  pass ing/100w
/tmp/tmp5xz4swt7.md                                          198     0     0     0   19     0      0     0     4      1.6
```

  Zero sentences exceed 20 words, zero sentences exceed 25 words, and zero paragraphs exceed 6 sentences.
- **Manual STE check on the two new blockquote paragraphs:**
  - Paragraph 1 has 4 sentences after the `**Branch deletion.**` lead-in (`5` with lead-in, `<= 6`):
    1. Sentence 1 (`Before either deletion, run ...`): 5 words (`9` raw with inline code words; procedural, `<= 20` words).
    2. Sentence 2 (`Proceed only after exit 0.`): 5 words (procedural, `<= 20` words).
    3. Sentence 3 (`On a non-zero exit, stop and keep both branches.`): 9 words (procedural, `<= 20` words).
    4. Sentence 4 (`Merge the branch into ..., or leave it unmerged.`): 9 words (procedural, `<= 20` words).
  - Paragraph 2 has 4 sentences (`<= 6`):
    1. Sentence 1 (`With an upstream, ... checks the branch against its upstream, not ...`): 12 words (`14` raw; descriptive, `<= 25` words).
    2. Sentence 2 (`Section 3.5 sets that upstream with ..., so ... does not confirm a merge into ...`): 16 words (`18` raw; descriptive, `<= 25` words).
    3. Sentence 3 (`Without an upstream, ... checks ..., so ... from the base repository usually fails with "not fully merged".`): 18 words (descriptive, `<= 25` words).
    4. Sentence 4 (`After exit 0, prefer ... from the integration worktree with ... or ...`): 13 words (`17` raw; procedural, `<= 20` words).
  - Every sentence uses active voice, simple present or imperative forms, zero `-ing` verb forms, zero em-dashes, and zero semicolons.
  - A blank line separates the two `>` paragraphs, matching existing `SKILL.md:256-258`. That keeps `ste-measure.py` at `par>6 = 0`. A bare `>` line merges both paragraphs into one 7-sentence paragraph in `ste-measure.py`.
- **Published-command scanner (`test/design-addons.test.js`):** Every new command (`git merge-base --is-ancestor ...`) sits inside a fenced code block or an inline code span. The `commonmark` scanner check returned `scanner hits: []`, `has addons/: false`, and `frontmatter version: false`.
- **Frozen files:** The fix edits only `skills/parley-worktrees/SKILL.md`, `CHANGELOG.md`, `skills/parley-worktrees/parley-addon.json`, and the idea's rule-map and screen files. I ran `shasum -a 256` on all six frozen files at `6bbf452`. All six match `FINAL.md:401-406`: `PDS.md` (`20745260...`), `RULES.md` (`b49ff596...`), `WEB-ANNEX.md` (`e09db667...`), both live `COOPERATION.md` copies (`92aa8448...`), and the CLI default (`a89e3c55...`).

## Findings

### [CRITICAL] None

No critical findings.

### [MAJOR] `parley-worktrees` cleanup relies on `git branch -d` as merge proof after `git push -u`, allowing loss of unmerged work

- **Location at `6bbf452`:** `skills/parley-worktrees/SKILL.md:197` (§3.5), `skills/parley-worktrees/SKILL.md:248-256` (§3.8 Cleanup), and `skills/parley-worktrees/SKILL.md:418-419` (`Quick reference`).
- **Base lines at `47f0215`:** `skills/parley-worktrees/SKILL.md:229`, `skills/parley-worktrees/SKILL.md:283-299`, and `skills/parley-worktrees/SKILL.md:527-528`. The defect existed in base `2.21.0`. The rewrite carried it forward verbatim.
- **What is wrong and why it blocks (`PRIMARY`):**
  1. §3.5 (`6bbf452:L197`, `47f0215:L229`) runs `git push -u origin feature/<slug>/<agent-id>`. That sets the local branch upstream to `origin/feature/<slug>/<agent-id>`.
  2. §3.8 (`6bbf452:L248-249`, `47f0215:L283-284`) states that `-d` from the integration worktree confirms the merge into `integration/<slug>`. Line `256` (`47f0215:L291-292`) states: `Here, \`-d\` requires a merge into the currently checked-out branch.`
  3. `man git-branch` (`L91-94`) states that `-d` checks the upstream branch when an upstream exists. It checks `HEAD` only when no upstream exists.
  4. On both Git `2.56.1` and Apple Git `2.54.0` (Refutation attempt 1), `git -C <integration> branch -d` prints a warning, exits `0`, and deletes an unmerged branch pushed with `-u`. Line `253` (`git push origin --delete`) then deletes the remote branch. Unmerged commits lose both local and remote branch refs.
  5. `Quick reference` (`6bbf452:L419`, `47f0215:L528`) runs `git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id>` with `# -d from integration; -D only after merge verified` and no ancestry check before it.
  6. Severity is `MAJOR`. The skill states a false Git safety claim and can drop unmerged work in the normal §3.5 to §3.8 path. The owner ruling authorizes this fix before `2.22.0`.
- **Concrete fix (exact replacement text for both spans):**

  Keep every existing command in §3.8, line `258` (`-D` fallback), and every other rule of the file unchanged.
  Place `git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>` directly after `git worktree remove` and before both branch deletions.
  A non-zero exit stops both local and remote deletion.

  **Span 1: replace `skills/parley-worktrees/SKILL.md:248-256`.**

  Existing (`6bbf452:L248-256`):

  ````markdown
  # Delete the local branch from a worktree where integration/<slug> is checked out,
  # so `-d` can confirm the feature branch is merged into integration:
  git -C "${PARLEY_WORKTREES_DIR:-../worktrees}/<slug>-integration" \
    branch -d feature/<slug>/<agent-id>

  git push origin --delete feature/<slug>/<agent-id>   # delete the merged remote branch
  ```

  > **Branch deletion.** After the merge, prefer `git branch -d` from the integration worktree. Here, `-d` requires a merge into the currently checked-out branch. The merge target is `integration/<slug>`. The base repository's HEAD can differ, so `-d` there usually fails with "not fully merged". Use `git -C <integration-worktree>` or enter that directory with `cd`.
  ````

  Replacement:

  ````markdown
  # Confirm that integration/<slug> contains the feature branch tip before either deletion.
  # Proceed only after exit 0. On a non-zero exit, stop and keep both branches.
  git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>

  # After exit 0, delete the local branch from the integration worktree:
  git -C "${PARLEY_WORKTREES_DIR:-../worktrees}/<slug>-integration" \
    branch -d feature/<slug>/<agent-id>

  git push origin --delete feature/<slug>/<agent-id>   # delete the merged remote branch
  ```

  > **Branch deletion.** Before either deletion, run `git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>`. Proceed only after exit 0. On a non-zero exit, stop and keep both branches. Merge the branch into `integration/<slug>`, or leave it unmerged.

  > With an upstream, `git branch -d` checks the branch against its upstream, not `HEAD`. Section 3.5 sets that upstream with `git push -u`, so `-d` does not confirm a merge into `integration/<slug>`. Without an upstream, `-d` checks `HEAD`, so `-d` from the base repository usually fails with "not fully merged". After exit 0, prefer `git branch -d` from the integration worktree with `git -C <integration-worktree>` or `cd`.
  ````

  **Span 2: replace `skills/parley-worktrees/SKILL.md:418-419` (in `## Quick reference`).**

  Existing (`6bbf452:L418-419`):

  ```text
  cleanup     git worktree remove ../worktrees/<slug>-impl-<agent-id>
              git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id>   # -d from integration; -D only after merge verified
  ```

  Replacement:

  ```text
  cleanup     git worktree remove ../worktrees/<slug>-impl-<agent-id>
              git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>   # proceed only after exit 0
              git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id>   # -d checks upstream when set; -D only after merge verified
  ```

  **Accompanying mechanical updates required in fix-up cycle 5:**
  - Regenerate `skills/parley-worktrees/parley-addon.json` with `npm run manifest:addons` and verify with `npm run manifest:check`.
  - Update `rule-maps/worktrees.md` (`worktrees-208`, `worktrees-209`, `worktrees-213..216`, `worktrees-385`, new rows, and blob hash). Verify `map-check.py --list` exits `0` with `0` problems.
  - Update `rule-maps/restriction-screen.md` (blob hash, affected restriction rows, and modal rows `worktrees-208` and `worktrees-215`) and re-run all three screens.

### [MINOR] `CHANGELOG.md` `2.22.0` entry has a stale date (`2026-12-11`) and omits the branch-deletion fix

- **Location at `6bbf452`:** `CHANGELOG.md:3-9`.
- **What is wrong (`PRIMARY`):** Line 3 reads `## 2.22.0 (2026-12-11)`, whereas the release date is now `2026-12-12`. Lines 5–9 summarize `2.22.0` but omit the `parley-worktrees` merge-check fix authorized for `2.22.0`.
- **Concrete fix (exact replacement text for `CHANGELOG.md:3-9`):**

  Update the heading date to `2026-12-12` and add one ASD-STE100 bullet (`ste-measure.py`: max `13` words per sentence, `>20w = 0`, `par>6 = 0`):

  ```markdown
  ## 2.22.0 (2026-12-12)

  - The five companion skills apply ASD-STE100 Issue 9 inside and outside Parley ideas. Interface copy and buyer-facing bid text retain their domain language.
  - Each add-on connects Parley verdicts to live `COOPERATION.md` §15. Design evidence tiers and bid proof levels retain their definitions.
  - The core skill lists the five companions and when to load each one.
  - Tracker templates use separate outcome, scope, and completion sentences. The tracker skill identifies the separate connector required for sync.
  - The worktree skill uses the package version and explains the missing-directory diagnostic. The bidding trigger applies to any agent.
  - The worktree skill requires a `git merge-base --is-ancestor` check before local or remote branch deletion. It also corrects the `git branch -d` explanation for branches with an upstream.
  ```

### [NIT] None

No nit findings.

## What this round did not check

- **Full test suite and acceptance re-run:** Skill commit `6bbf452` did not change after round 05. I did not re-run `ac-evidence.sh`, `node --test`, `npm run test:python`, `validate.js --strict`, or `map-check.py`. Round 07 must run the full suite after fix-up cycle 5 lands.
- **Other shell examples in the six skills:** I searched all six skills for branch-deletion and merge-check defects. I did not execute the other shell examples in `parley-worktrees` (§3.1–§3.6, §3.9, §6.1) or in the other five skills.
- **Optional round-branch cleanup (§3.2):** Section 3.2 (`L125`) uses `git push -u` for `idea/<slug>/round-01-<agent-id>`. Section 3.2 gives no cleanup sequence, so I did not test round-branch deletion.
- **Full ASD-STE100 Issue 9 dictionary check:** I did not consult the copyrighted ASD-STE100 Issue 9 dictionary. Prose checks stay limited to Appendix B working rules, `ste-measure.py`, and manual word and sentence counts.
- **Release channels (AC-10a to AC-10e):** GitHub release, npm, Homebrew, WinGet, and local runtime installation remain post-review release checks.

## Open questions

None.

## Verdict

**Changes requested (1 `MAJOR`, 1 `MINOR`).**
Fix-up cycle 5 is authorized by the owner ruling for `2.22.0`.
Apply the two exact replacements in `skills/parley-worktrees/SKILL.md` (`§3.8` and `Quick reference`) and update `CHANGELOG.md` for `2026-12-12` and this fix.
Regenerate `skills/parley-worktrees/parley-addon.json`, update `rule-maps/worktrees.md` and `rule-maps/restriction-screen.md`, and re-verify in review round 07 before releasing `2.22.0`.
