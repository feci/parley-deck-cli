---
idea: addon-skills-ste100-alignment
review-cycle: 5
drafted-by: hermes-1
date: 2026-12-12
reviewed-commit: 6bbf452693424d431d9b68c7c019d2d56b7e9b29
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
deck-commit: 8e60bd489e4eb3c588d5dc8271eea66f5f10e72d
outstanding_agreed_fixes: 2
blocked: false
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

`PRIMARY` I ran `parley protocol packet --dir . --phase 7 --track deliberation --idea addon-skills-ste100-alignment --json` in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100`.
I read the packet file at `body_path`.
The command returned `context_mode: full` and `fallback_reason: ""`.
`source_sha256` and `packet_sha256` both equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`body_path` is `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100/.parley-runtime/protocol-packets/full-phase7-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.

## Owner rulings

### Owner ruling on fix-up cycle 5

`PRIMARY` `organizer-notes.md:41-51` records the owner ruling on `parley-deck/inbox/claude-1-to-user_addon-skills-ste100-alignment_cycle-5-branch-delete.md`:

> The owner answered in chat on 2026-12-12: "Opraviť v 2.22.0 (Recommended)". Translation: "Fix it in 2.22.0 (recommended)." Fix-up cycle 5 is authorized for the branch deletion defect only.

### Owner ruling on the implementer

`PRIMARY` `organizer-notes.md:97-116` records the owner ruling after the provider stop of `codex-1`:

> The owner answered: "Claude dokončí (Recommended)". Translation: "Claude completes it (recommended)."
> Text of the selected option: "Codex-1 je pre zvyšok tejto idey uvoľnený. Opravu jedného súboru a záverečný záznam spravím ja (claude-1), hermes-1 ostáva nezávislý recenzent (iný model). Potom release 2.22.0 na všetky kanály. Na účet codexu sa už v tejto idei nič neposiela."
> Translation: "codex-1 is released for the remaining steps of this idea. I (claude-1) do the fix of one file and the completion record. hermes-1 stays the independent reviewer (a different model). Then release 2.22.0 on all channels. Nothing more is sent to the codex account in this idea."

`00-prompt.md:7-10` now lists `participants: [hermes-1, claude-1]`, `implementer: claude-1`, `implementer_reassigned: codex-1 to claude-1 — provider safety stop of codex-1, owner ruling — confirmed 2026-12-12`, and `excluded: [codex-1 — provider safety stop of codex-1, owner ruling — confirmed 2026-12-12]`.
`claude-1` is the implementer from fix-up cycle 5 and gives no review and no verdict on its own work (§15).
`hermes-1` stays the sole independent reviewer.

This third cycle 5 draft replaces both earlier blocked cycle 5 drafts: [consensus-cycle-05-blocked.md](consensus-cycle-05-blocked.md) and [consensus-cycle-05-draft-2-blocked.md](consensus-cycle-05-draft-2-blocked.md).
The owner authorized fix-up cycle 5 for the branch-deletion defect in `skills/parley-worktrees/SKILL.md` only, with the `CHANGELOG.md` update before release `2.22.0`.

## Resolution of the three blocked points from draft 2

In [consensus-cycle-05-draft-2-blocked.md](consensus-cycle-05-draft-2-blocked.md), `claude-1` signed `BLOCK` as implementer on three points and offered four counter-proposals.
I independently verified every claim before deciding each point.

1. **Quick reference remote deletion (accepted).**
   `PRIMARY` I compared `skills/parley-worktrees/SKILL.md` at base `47f0215:L527-528`, at `6bbf452:L418-419`, in `review/round-06/hermes-1.md:L349-353`, and in `review/consensus-cycle-05-draft-2-blocked.md:L118-123`.
   Neither `47f0215` nor `6bbf452` nor my round-06 proposal deletes the remote branch in `## Quick reference`.
   Adding `git push origin --delete` in draft 2 went beyond the authorized branch-deletion defect and changed the quick-reference behavior.
   Span 2 below removes the remote deletion and keeps only the `&&`-chained `git merge-base --is-ancestor` guard before local `git branch -d`.
2. **Rule-map `Status` value for modified rows (accepted).**
   `PRIMARY` I read `FINAL.md:274-275`: `Use only these Status values: preserved, split, merged-unchanged, fixed-F1 through fixed-F7, added-STE, added-S15, added-core-addons, and added-observation.`
   None of those values accurately describes an owner-authorized post-`FINAL.md` defect fix.
   Marking changed rules `preserved` would be false.
   `tools/map-check.py:70,76` accepts any `fixed*` status on rows with base and candidate quotes.
   Use `fixed-R06` for each of the ten rows whose rule changes (`worktrees-208` through `worktrees-216` and `worktrees-385`).
   `claude-1` records `fixed-R06` as a deviation from `FINAL.md` section 5 in `IMPLEMENTATION.md`. It cites the 2026-12-12 owner ruling on fix-up cycle 5 as authority.
3. **The `ahead` case (accepted as a deferred follow-up, not fixed in cycle 5).**
   `PRIMARY` I read `tools/cleanup-cases.py:1-130`. I reproduced the `ahead` case independently in a temporary `/tmp` repository on `/usr/bin/git` (`2.54.0 (Apple Git-157)`) and `/opt/homebrew/bin/git` (`2.56.1`). I removed the temporary directory on exit.
   In this case, `feature/demo/agent-a` is merged into `integration/demo` with an upstream set. A second clone then pushes one extra commit to `origin/feature/demo/agent-a`. The local repository did not fetch it.
   On both Git versions, `git merge-base --is-ancestor` exits `0` against local refs. Then `git branch -d` deletes the local branch, and `git push origin --delete` deletes the remote branch with its unfetched commit. The result is `local=deleted` and `remote=deleted`, while the other clone keeps the commit.
   The same occurs at `6bbf452` and at base `47f0215`.
   Its cause is an unfetched remote push plus unconditional `git push origin --delete`, not the `git branch -d` upstream check.
   It is outside the single defect that the owner authorized for cycle 5.
   Do not fix it in cycle 5. Record it in `## Coverage & blind spots` and under `addon-skills-shell-examples-audit` in `## Deferred follow-ups`.
4. **Owner ruling on the implementer (accepted).**
   Quoted verbatim above from `organizer-notes.md:97-116`, and `claude-1` is named as the implementer throughout this draft.

## Reproduction of the facilitator observation and guard decision

### Reproduction of the facilitator observation

`PRIMARY` I reproduced the facilitator observation (`organizer-notes.md:53-83`) in a temporary repository under `/tmp` with `/opt/homebrew/bin/git` (`git version 2.56.1`).
I pushed an unmerged `feature/demo/agent-a` branch with `git push -u`.
I saved the round-06 replacement block for §3.8 to `r06-block.sh` and ran it as one script (`bash r06-block.sh`).
I removed the temporary repository on exit.

```text
git version: git version 2.56.1
=== REFS BEFORE RUNNING ROUND-06 BLOCK AS ONE SCRIPT ===
+ feature/demo/agent-a d913d2f (/private/tmp/hermes1-r06-repro.E76fAZ/worktrees/demo-impl-agent-a) [origin/feature/demo/agent-a] [agent-a] demo: implement
+ integration/demo     50cfe40 (/private/tmp/hermes1-r06-repro.E76fAZ/worktrees/demo-integration) [origin/integration/demo] init
* main                 50cfe40 [origin/main] init
d913d2f4bd231a7797fee0ca9bb33535d4b8de00	refs/heads/feature/demo/agent-a
50cfe40ba2a072d9caffaed478eab1017d971a28	refs/heads/integration/demo
50cfe40ba2a072d9caffaed478eab1017d971a28	refs/heads/main
=== RUNNING r06-block.sh ===
/private/tmp/hermes1-r06-repro.E76fAZ/repo                        50cfe40 [main]
/private/tmp/hermes1-r06-repro.E76fAZ/worktrees/demo-impl-agent-a d913d2f [feature/demo/agent-a]
/private/tmp/hermes1-r06-repro.E76fAZ/worktrees/demo-integration  50cfe40 [integration/demo]
warning: deleting branch 'feature/demo/agent-a' that has been merged to
         'refs/remotes/origin/feature/demo/agent-a', but not yet merged to HEAD
Deleted branch feature/demo/agent-a (was d913d2f).
To /tmp/hermes1-r06-repro.E76fAZ/origin.git
 - [deleted]         feature/demo/agent-a
script exit=0
=== REFS AFTER RUNNING ROUND-06 BLOCK AS ONE SCRIPT ===
+ integration/demo 50cfe40 (/private/tmp/hermes1-r06-repro.E76fAZ/worktrees/demo-integration) [origin/integration/demo] init
* main             50cfe40 [origin/main] init
50cfe40ba2a072d9caffaed478eab1017d971a28	refs/heads/integration/demo
50cfe40ba2a072d9caffaed478eab1017d971a28	refs/heads/main
```

`SELF-CORRECTION` My round-06 test record (`review/round-06/hermes-1.md:41,167-241`) was incomplete.
It tested only manual step-by-step runs that stopped after `git merge-base --is-ancestor` exited `1`.
It did not run the full §3.8 code block as one script.
Without `set -e` or `&&`, the unguarded round-06 script ignores exit `1` from `git merge-base --is-ancestor`.
It deletes both the local and remote refs of an unmerged branch with an upstream and exits `0`.

### Decision: the guard must be part of the command (`&&` chain)

A comment alone is not sufficient.
The `&&` chain must be part of the command in both §3.8 and `## Quick reference`.

Reasons:

1. Readers and automated agents often copy a fenced `bash` block and run it as one shell call without `set -e`. Under a comment-only guard, one copy-paste deletes both refs of an unmerged branch and exits `0`.
2. The `&&` chain stops deletion on exit `1`. That protection holds in both one-command-at-a-time runs and full-block script runs.
3. In §3.8, the second `&&` also protects the remote branch if `git branch -d` exits non-zero. For example, Git refuses `-d` if a merged local branch still has an unpushed commit.
4. `## Quick reference` already uses `&&` and `||` chains (`preflight`, `integration`, `provision`, `isolate`). The `&&` chain keeps every prior command and avoids `set -e` side effects in an interactive shell.

## Agreed fixes

All ten agreed fixes from cycle 4 are complete ([consensus-cycle-04.md](consensus-cycle-04.md), [round-05/hermes-1.md](round-05/hermes-1.md)).
Two fixes from [round-06/hermes-1.md](round-06/hermes-1.md) apply to fix-up cycle 5.
The implementer (`claude-1`) applies both fixes, regenerates the manifest, and updates the rule maps. It appends the cycle 5 section and deviation record to `IMPLEMENTATION.md` and leaves `codex-1`'s sections intact.
Do not change any other rule of `skills/parley-worktrees/SKILL.md` or any frozen file.

- **Fix 1 (from `hermes-1/review/round-06` `[MAJOR]` `parley-worktrees` cleanup relies on `git branch -d` as merge proof after `git push -u`, allowing loss of unmerged work).**
  This fix supersedes the unchained round-06 block with the `&&`-chained commands below.
  Keep every other section, command, and rule in `skills/parley-worktrees/SKILL.md` unchanged.
  Keep the `-D` fallback paragraph at `6bbf452:L258` unchanged.

  **Span 1: replace `skills/parley-worktrees/SKILL.md:248-256` (`§3.8 Cleanup`).**

  ````markdown
  # Confirm that integration/<slug> contains the feature branch tip before either deletion.
  # Proceed only after exit 0. On a non-zero exit, stop and keep both branches.
  git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug> \
    && git -C "${PARLEY_WORKTREES_DIR:-../worktrees}/<slug>-integration" \
      branch -d feature/<slug>/<agent-id> \
    && git push origin --delete feature/<slug>/<agent-id>
  ```

  > **Branch deletion.** Before either deletion, run `git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>`. Proceed only after exit 0. Chain both deletions with `&&` so a non-zero exit stops local and remote deletion. On a non-zero exit, merge the branch into `integration/<slug>` or leave it unmerged.

  > With an upstream, `git branch -d` checks the branch against its upstream, not `HEAD`. Section 3.5 sets that upstream with `git push -u`, so `-d` does not confirm a merge into `integration/<slug>`. Without an upstream, `-d` checks `HEAD`, so `-d` from the base repository usually fails with "not fully merged". After exit 0, prefer `git branch -d` from the integration worktree with `git -C <integration-worktree>` or `cd`.
  ````

  **Span 2: replace `skills/parley-worktrees/SKILL.md:418-419` (`## Quick reference`).**

  ```text
  cleanup     git worktree remove ../worktrees/<slug>-impl-<agent-id>
              git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug> \
                && git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id>   # -d checks upstream when set; -D only after merge verified
  ```

  **Manifest step:**
  - Run `npm run manifest:addons` to regenerate `skills/parley-worktrees/parley-addon.json`.
  - Run `npm run manifest:check` to verify all six manifests.

  **Clause-map rows to update in `rule-maps/worktrees.md`:**
  - Update the header blob hash for `skills/parley-worktrees/SKILL.md` to `19e288f1909ad58196ceac8bc89950b7fa8518e5`.
  - Update the ten rows whose candidate text and rule change, and set their `Status` to `fixed-R06`:

  | Row ID | New candidate line | Status | Update |
  | --- | --- | --- | --- |
  | `worktrees-208` | `C:L248` | `fixed-R06` | New first comment line before the `&&` chain. |
  | `worktrees-209` | `C:L249` | `fixed-R06` | New second comment line before the `&&` chain. |
  | `worktrees-210` | `C:L250` | `fixed-R06` | `git merge-base --is-ancestor` and chained `git -C ...` line. |
  | `worktrees-211` | `C:L252` | `fixed-R06` | Indented `branch -d` line with continuation. |
  | `worktrees-212` | `C:L253` | `fixed-R06` | Chained `&& git push origin --delete` line. |
  | `worktrees-213` | `C:L256` | `fixed-R06` | First new blockquote paragraph (`**Branch deletion.**` through `unmerged.`). |
  | `worktrees-214` | `C:L258` | `fixed-R06` | Upstream explanation sentences in second blockquote paragraph. |
  | `worktrees-215` | `C:L258` | `fixed-R06` | No-upstream `HEAD` and base-repository failure sentence. |
  | `worktrees-216` | `C:L258` | `fixed-R06` | Preferred integration-worktree sentence after exit `0`. |
  | `worktrees-385` | `C:L421` | `fixed-R06` | New two-line `&&` chain (`C:L421` to `C:L422`) in `## Quick reference`. |

  - Keep every unchanged row's `Status` value within the `FINAL.md` section 5 vocabulary.
  - Record `fixed-R06` as a deviation from `FINAL.md` section 5 in `IMPLEMENTATION.md`. Put it in `claude-1`'s appended cycle 5 section and cite the 2026-12-12 owner ruling as authority.
  - Shift `C:L` by `+2` on unchanged rows `worktrees-217` through `worktrees-384` (`C:L258..C:L418` to `C:L260..C:L420`).
  - Shift `C:L` by `+3` on unchanged rows `worktrees-386` through `worktrees-387` (`C:L420..C:L421` to `C:L423..C:L424`).
  - Run `python3 -I parley-deck/ideas/addon-skills-ste100-alignment/tools/map-check.py ../addons-ste100-skill 47f0215 HEAD parley-deck/ideas/addon-skills-ste100-alignment/rule-maps --list`. Confirm exit `0` and `0` problems.

  **Rows to update in `rule-maps/restriction-screen.md`:**
  - Keep all 196 historical restriction entries and all 26 historical modal entries.
  - Update the `skills/parley-worktrees/SKILL.md` blob hash at line `218` to `19e288f1909ad58196ceac8bc89950b7fa8518e5`.
  - Update `T1 ONLY worktrees-213..worktrees-214` (`L238`, now `C:L256` and `C:L258`). Note that `restriction-screen.py` no longer flags this group because `C:L256` contains `only`.
  - Update `T2 NEG worktrees-215` (`L239`, now `C:L258`).
  - Shift every cited line `>= 258` by `+2` across all 27 `worktrees` restriction rows that cite lines `>= 258`. Keep cited lines `< 258` unchanged:

  | Row ID(s) | Old `C:L` (`>= 258`) | New `C:L` |
  | --- | --- | --- |
  | `worktrees-019..worktrees-022` | `C:L399` | `C:L401` |
  | `worktrees-021` | `C:L374` | `C:L376` |
  | `worktrees-023` | `C:L393`, `C:L401` | `C:L395`, `C:L403` |
  | `worktrees-161..worktrees-163` (`NEG`, `ONLY`) | `C:L330` | `C:L332` |
  | `worktrees-220`, `231`, `234`, `236`, `271..272`, `279`, `284`, `288..290` | `C:L258..C:L330` | `C:L260..C:L332` |
  | `worktrees-329`, `330`, `335`, `337`, `342`, `343`, `355`, `356` | `C:L370..C:L389` | `C:L372..C:L391` |
  | `worktrees-357..358`, `359..360` (`ONLY`, `ALL`), `363`, `367..368`, `369` | `C:L391..C:L401` | `C:L393..C:L403` |

  - Under `### Modal screen`, update four existing rows and add one new row:

  | Modal row | Change |
  | --- | --- |
  | `worktrees-208` | Refresh evidence for `B:L283` / `C:L248` (replaces false `can confirm` with mandatory ancestry check). |
  | `worktrees-209` (new `PERMIT` flag) | Add row for `B:L284` / `C:L249` (replaces false `can confirm` with mandatory exit-0 stop rule). |
  | `worktrees-215` | Update `B:L292–299` / `C:L258–260` evidence to match the revised paragraph. |
  | `worktrees-278` | Shift `C:L321` to `C:L323`. |
  | `worktrees-361` | Shift `C:L393–395` to `C:L395–397`. |

  - Add a `## Cycle 5 results` summary with the new totals from all three screens.
  - Expected screen totals (verified on a temporary patched clone): `restriction-screen.py --tier2` gives `117` tier-1 and `50` tier-2 groups. `modal-screen.py` gives `21` groups. `token-screen.py` gives `42` entries. That adds one `NEW-CODE` span at `C:L256` for `git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>`. `PRIMARY` shifts to `C:L305`, and `historical worktree is unavailable` shifts to `C:L384`.

- **Fix 2 (from `hermes-1/review/round-06` `[MINOR]` `CHANGELOG.md` `2.22.0` entry has a stale date (`2026-12-11`) and omits the branch-deletion fix).**
  Replace `CHANGELOG.md:3-9` with the exact text below:

  ```markdown
  ## 2.22.0 (2026-12-12)

  - The five companion skills apply ASD-STE100 Issue 9 inside and outside Parley ideas. Interface copy and buyer-facing bid text retain their domain language.
  - Each add-on connects Parley verdicts to live `COOPERATION.md` §15. Design evidence tiers and bid proof levels retain their definitions.
  - The core skill lists the five companions and when to load each one.
  - Tracker templates use separate outcome, scope, and completion sentences. The tracker skill identifies the separate connector required for sync.
  - The worktree skill uses the package version and explains the missing-directory diagnostic. The bidding trigger applies to any agent.
  - The worktree skill guards local and remote branch deletion with `git merge-base --is-ancestor` and `&&`. It also corrects the `git branch -d` explanation for branches with an upstream.
  ```

### Verification of the replacement text

#### 1. Five-case test matrix (both spans, step-by-step and full-block script)

`PRIMARY` I tested both replacement blocks (§3.8 `s38` and `Quick reference` `qref`) in temporary `/tmp` repositories with `/opt/homebrew/bin/git` (`git version 2.56.1`).
Each case ran twice per span: one command at a time (`step`) and as one script (`script`). That produced `20` total runs.
Cases 1, 3, and 5 (`ahead`) pushed with `git push -u` (upstream set).
Cases 2 and 4 pushed without `-u` (no upstream, remote branch present).
Cases 1, 2, and 5 merged `origin/feature/demo/agent-a` into `integration/demo`, while Cases 3 and 4 did not.
In Case 5 (`ahead`), a second clone pushed one extra commit to `origin/feature/demo/agent-a`. The local repository did not fetch that commit.
I also reproduced Case 5 independently on `/usr/bin/git` (`2.54.0 (Apple Git-157)`). It showed the same remote deletion while the `other` clone kept `479336e`.

I removed all temporary repositories on exit.
I verified that `cleaned up: True` held for each temporary directory and that no `/tmp/hermes1-*` directories remain.

| Case | Merged | Upstream | Remote ahead | Span and mode | Exits | Local refs that stay | Remote refs that stay |
| --- | --- | --- | --- | --- | ---: | --- | --- |
| 1 | Yes | Yes (`-u`) | No | §3.8 `step` | `0,0,0,0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 2 | Yes | No | No | §3.8 `step` | `0,0,0,0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | No | §3.8 `step` | `0,0,0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | No | §3.8 `step` | `0,0,0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | §3.8 `step` | `0,0,0,0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 1 | Yes | Yes (`-u`) | No | §3.8 `script` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 2 | Yes | No | No | §3.8 `script` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | No | §3.8 `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | No | §3.8 `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | §3.8 `script` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 1 | Yes | Yes (`-u`) | No | Quick ref `step` | `0,0` | `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 2 | Yes | No | No | Quick ref `step` | `0,0` | `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | No | Quick ref `step` | `0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | No | Quick ref `step` | `0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | Quick ref `step` | `0,0` | `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 1 | Yes | Yes (`-u`) | No | Quick ref `script` | `0` | `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 2 | Yes | No | No | Quick ref `script` | `0` | `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | No | Quick ref `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | No | Quick ref `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | Quick ref `script` | `0` | `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |

Verbatim output, exit codes, and refs that stay across all 20 runs:

```text
git version: git version 2.56.1
=== Case1 | merged=yes upstream=yes ahead=no | s38 | mode=step ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_step/repo                        9f88594 [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_step/worktrees/demo-impl-agent-a 185124f [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_step/worktrees/demo-integration  e63e825 [integration/demo]
Deleted branch feature/demo/agent-a (was 185124f).
To /private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_step/origin.git
 - [deleted]         feature/demo/agent-a
step exits: 0,0,0,0
local refs: integration/demo e63e825;main 9f88594
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no ahead=no | s38 | mode=step ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_step/repo                        70960fe [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_step/worktrees/demo-impl-agent-a 7ae4b77 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_step/worktrees/demo-integration  40f022e [integration/demo]
Deleted branch feature/demo/agent-a (was 7ae4b77).
To /private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_step/origin.git
 - [deleted]         feature/demo/agent-a
step exits: 0,0,0,0
local refs: integration/demo 40f022e;main 70960fe
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes ahead=no | s38 | mode=step ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case3_s38_step/repo                        70960fe [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case3_s38_step/worktrees/demo-impl-agent-a 7ae4b77 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case3_s38_step/worktrees/demo-integration  70960fe [integration/demo]
step exits: 0,0,0,1
local refs: feature/demo/agent-a 7ae4b77;integration/demo 70960fe;main 70960fe
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no ahead=no | s38 | mode=step ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case4_s38_step/repo                        70960fe [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case4_s38_step/worktrees/demo-impl-agent-a 7ae4b77 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case4_s38_step/worktrees/demo-integration  70960fe [integration/demo]
step exits: 0,0,0,1
local refs: feature/demo/agent-a 7ae4b77;integration/demo 70960fe;main 70960fe
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case5_ahead | merged=yes upstream=yes ahead=yes | s38 | mode=step ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_step/repo                        61d5659 [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_step/worktrees/demo-impl-agent-a 124a4c8 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_step/worktrees/demo-integration  e3b5725 [integration/demo]
Deleted branch feature/demo/agent-a (was 124a4c8).
To /private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_step/origin.git
 - [deleted]         feature/demo/agent-a
step exits: 0,0,0,0
local refs: integration/demo e3b5725;main 61d5659
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case1 | merged=yes upstream=yes ahead=no | s38 | mode=script ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_script/repo                        61d5659 [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_script/worktrees/demo-impl-agent-a 124a4c8 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_script/worktrees/demo-integration  e3b5725 [integration/demo]
Deleted branch feature/demo/agent-a (was 124a4c8).
To /private/tmp/hermes1-c5d3-test.yl7859pq/Case1_s38_script/origin.git
 - [deleted]         feature/demo/agent-a
script exit: 0
local refs: integration/demo e3b5725;main 61d5659
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no ahead=no | s38 | mode=script ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_script/repo                        61d5659 [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_script/worktrees/demo-impl-agent-a 124a4c8 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_script/worktrees/demo-integration  5538d43 [integration/demo]
Deleted branch feature/demo/agent-a (was 124a4c8).
To /private/tmp/hermes1-c5d3-test.yl7859pq/Case2_s38_script/origin.git
 - [deleted]         feature/demo/agent-a
script exit: 0
local refs: integration/demo 5538d43;main 61d5659
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes ahead=no | s38 | mode=script ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case3_s38_script/repo                        7896e67 [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case3_s38_script/worktrees/demo-impl-agent-a 2531534 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case3_s38_script/worktrees/demo-integration  7896e67 [integration/demo]
script exit: 1
local refs: feature/demo/agent-a 2531534;integration/demo 7896e67;main 7896e67
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no ahead=no | s38 | mode=script ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case4_s38_script/repo                        7896e67 [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case4_s38_script/worktrees/demo-impl-agent-a 2531534 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case4_s38_script/worktrees/demo-integration  7896e67 [integration/demo]
script exit: 1
local refs: feature/demo/agent-a 2531534;integration/demo 7896e67;main 7896e67
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case5_ahead | merged=yes upstream=yes ahead=yes | s38 | mode=script ===
/private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_script/repo                        7896e67 [main]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_script/worktrees/demo-impl-agent-a 2531534 [feature/demo/agent-a]
/private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_script/worktrees/demo-integration  d258d1b [integration/demo]
Deleted branch feature/demo/agent-a (was 2531534).
To /private/tmp/hermes1-c5d3-test.yl7859pq/Case5_ahead_s38_script/origin.git
 - [deleted]         feature/demo/agent-a
script exit: 0
local refs: integration/demo d258d1b;main 7896e67
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case1 | merged=yes upstream=yes ahead=no | qref | mode=step ===
Deleted branch feature/demo/agent-a (was 2b9bd23).
step exits: 0,0
local refs: integration/demo caebcac;main 1badb6b
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no ahead=no | qref | mode=step ===
Deleted branch feature/demo/agent-a (was 2b9bd23).
step exits: 0,0
local refs: integration/demo caebcac;main 1badb6b
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes ahead=no | qref | mode=step ===
step exits: 0,1
local refs: feature/demo/agent-a 2b9bd23;integration/demo 1badb6b;main 1badb6b
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no ahead=no | qref | mode=step ===
step exits: 0,1
local refs: feature/demo/agent-a 76da069;integration/demo 3e4fb41;main 3e4fb41
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case5_ahead | merged=yes upstream=yes ahead=yes | qref | mode=step ===
Deleted branch feature/demo/agent-a (was 76da069).
step exits: 0,0
local refs: integration/demo 5b19a0f;main 3e4fb41
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case1 | merged=yes upstream=yes ahead=no | qref | mode=script ===
Deleted branch feature/demo/agent-a (was 4d0fb4c).
script exit: 0
local refs: integration/demo e45fa47;main 3e4fb41
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no ahead=no | qref | mode=script ===
Deleted branch feature/demo/agent-a (was 3a7ebc0).
script exit: 0
local refs: integration/demo 7c692aa;main 53abe45
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes ahead=no | qref | mode=script ===
script exit: 1
local refs: feature/demo/agent-a 3a7ebc0;integration/demo 53abe45;main 53abe45
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no ahead=no | qref | mode=script ===
script exit: 1
local refs: feature/demo/agent-a b6390ce;integration/demo 53abe45;main 53abe45
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case5_ahead | merged=yes upstream=yes ahead=yes | qref | mode=script ===
Deleted branch feature/demo/agent-a (was 467dbec).
script exit: 0
local refs: integration/demo 0c3a359;main 7ac0568
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
```

I also ran `tools/cleanup-cases.py` on the temporary patched `SKILL.md` (`blob 19e288f1909ad58196ceac8bc89950b7fa8518e5`).
All four non-`ahead` cases passed in both spans and both modes (`no-loss`).
Only the two §3.8 `ahead` runs reported `UNMERGED-COMMITS-LOST` (`runs that lost commits that are not merged: 2`), which matches my direct reproduction.

#### 2. `FINAL.md` limits on the replacement text

`PRIMARY` I applied the replacements to a temporary clone of the skill repository and temporary copies of the rule maps.
I ran `source-context/ste-measure.py`, the `commonmark` scanner, `npm run manifest:addons`, `npm run manifest:check`, `test/design-addons.test.js`, and `test/ste100.test.js`.
I also ran `tools/map-check.py`, `tools/restriction-screen.py --tier2`, `tools/modal-screen.py`, and `tools/token-screen.py`, and hashed all six frozen files at `6bbf452`.

- **Byte count and blob hash:** `skills/parley-worktrees/SKILL.md` grows from `23,392` B (`422` lines) to `23,945` B (`425` lines), a gain of `+553` B. Its Git blob hash is `19e288f1909ad58196ceac8bc89950b7fa8518e5`. Base `47f0215` was `25,837` B. `FINAL.md` sets no byte cap on this file.
- **Advisory `ste-measure.py`:**

```text
file                                                        sent  >20w  >25w  %>25  max par>6 emdash  semi  pass ing/100w
5d3-verify.ufc_j9p0/skill/skills/parley-worktrees/SKILL.md   198     0     0     0   19     0      0     0     4      1.6
/tmp/hermes1-c5d3-verify.ufc_j9p0/CHANGELOG-222.md            11     0     0     0   13     0      0     0     0      2.6
```

- **Manual STE check:**
  - Blockquote paragraph 1 has 4 sentences after `**Branch deletion.**` (`<= 6`). Word counts are `5` (`9` raw), `5`, `14`, and `13`. Every procedural sentence stays within 20 words.
  - Blockquote paragraph 2 has 4 sentences (`<= 6`). Word counts are `12` (`14` raw), `16` (`18` raw), `18`, and `13` (`17` raw). Every descriptive sentence stays within 25 words and the procedural sentence stays within 20 words.
  - The new `CHANGELOG.md` bullet has 2 sentences: `13` words (`15` raw) and `11` words (`13` raw). Both stay within 25 words.
  - Every new sentence uses active voice, zero `-ing` verb forms, zero em-dashes, and zero semicolons.
  - A blank line separates the two blockquote paragraphs, so `par>6` stays `0`.
- **Markdown and published-command rule (`test/design-addons.test.js`):**
  - `commonmark` parsed `16` code blocks, `7` blockquotes, and `24` headings with `hits: []`, `hasAddons: false`, and `hasVersion: false`.
  - On the temporary clone of the skill repository, `npm run manifest:addons` and `npm run manifest:check` exited `0`.
  - On that same clone, `node --test --test-concurrency=1 test/design-addons.test.js test/ste100.test.js` exited `0` (`21/21` passed).
- **Rule map and screens:** On temporary copies updated per Fix 1, `map-check.py --list` exited `0` with `0` problems across `1,984` rows. `restriction-screen.py --tier2` reported `117` tier-1 and `50` tier-2 groups. `modal-screen.py` reported `21` groups, and `token-screen.py` reported `42` entries.
- **Frozen files:** All six frozen files match `FINAL.md:401-406` byte for byte. `PDS.md` is `20745260...`, `RULES.md` is `b49ff596...`, and `WEB-ANNEX.md` is `e09db667...`. Both live `COOPERATION.md` copies are `92aa8448...` and CLI defaults are `a89e3c55...`. Fix-up cycle 5 edits none of them.

## Deferred follow-ups

- **Execute and verify every shell and script example across all six skills, including remote-ahead cleanup protection.**
  No review round ran the other shell examples in `skills/parley-worktrees/SKILL.md` (§3.1–§3.6, §3.9, §6.1).
  No review round ran the shell examples in the other five skills (`parley-deck`, `parley-design`, `parley-design-check`, `parley-tracker`, `parley-bidding`).
  In §3.8, `git push origin --delete` deletes a remote branch that received an unfetched commit from another clone (`ahead` case above).
  That failure has a different cause from the `git branch -d` upstream defect and stays outside the single cycle 5 defect.
  The follow-up should evaluate remote-delete safety, such as `--force-with-lease` or a fresh fetch check, with the other shell examples.
  The cycle 5 escalation (`parley-deck/inbox/claude-1-to-user_addon-skills-ste100-alignment_cycle-5-branch-delete.md:59-62`) and review round 06 treat the shell-examples audit as a separate follow-up idea.
  Proposed follow-up idea slug: `addon-skills-shell-examples-audit` (`TBD`, not yet opened).

## Dismissed findings

None.

## Coverage & blind spots

Hermes-1 was the only independent reviewer in all six rounds.
Codex-1 implemented cycles 1 through 4 and checked the evidence for the blocked first cycle 5 draft.
After the provider safety stop of codex-1 (`organizer-notes.md:85-95`), the owner ruled on 2026-12-12 that codex-1 is released (`organizer-notes.md:97-116`).
Under that ruling, claude-1 completes fix-up cycle 5 as implementer.
Hermes-1 drafted the second cycle 5 draft (`consensus-cycle-05-draft-2-blocked.md`), claude-1 blocked it on three points, and hermes-1 drafted this third consensus.

| Round | What hermes-1 checked | Result |
| --- | --- | --- |
| [01](round-01/hermes-1.md) | Compared the rewrite with the base across 11 rule maps. Tested five deliberate changes against the writing and verification checks. | Reported two major, five minor, and three nit findings. Later withdrew the first evidence for AC-1, AC-2, AC-6, and AC-9. |
| [02](round-02/hermes-1.md) | Repeated the acceptance checks. Compared 50 base restriction sentences across 11 files and ran 14 separate searches in the base. | Found two minor defects and one nit. |
| [03](round-03/hermes-1.md) | Checked 193 restriction entries and 27 changed lines outside the prior agreed edits. Examined 36 unflagged rows in context. | Found four defects. One unflagged row named the wrong file to edit. |
| [04](round-04/hermes-1.md) | Checked 45 repairs and compared all 720 rows in the inventory for actor, target, condition, and consequence. | Recorded 718 rows as `same` and two as `differs`. |
| [05](round-05/hermes-1.md) | Checked ten changed skill lines, three regenerated manifests, 17 changed map rows, and all 26 modal dispositions. Rechecked AC-1 through AC-9. | Reported zero findings. Of the 720 inventory rows, 697 retained identical map rows and candidate lines. The reviewer carried their prior results forward. |
| [06](round-06/hermes-1.md) | Reproduced the `git branch -d` defect on Git `2.56.1` and Apple Git `2.54.0`. Audited all six skills for branch-deletion defects. Tested four cases step by step and checked `FINAL.md` limits. | Reported one `MAJOR` defect (`skills/parley-worktrees/SKILL.md` §3.8 and `Quick reference`) and one `MINOR` finding (`CHANGELOG.md` date and bullet). A facilitator test then showed the unchained block fails as one script. This consensus fixes it with `&&` and preserves the local-only scope of `Quick reference`. |

The modal screen led to fixes in three rows that round 04 marked `same`.
Row `design-check-104` lost a permission.
Row `design-check-271` lost the limit on the approximation.
Row `tracker-118` changed a preference into a requirement ([consensus-cycle-04.md](consensus-cycle-04.md#signoffs)).

At `6bbf452`, all six manifests passed `npm run -s manifest:check`.
`map-check.py --list` found zero integrity problems across all `1,984` rows in the 11 maps.
The three screens flagged 20 modal groups, 168 restriction groups (`118` tier-1, `50` tier-2), and 41 token entries.
The screens check words, counts, and tokens.
They give no verdict on technical intent or Git behavior ([round-05/hermes-1.md](round-05/hermes-1.md)).

Hermes-1 recorded 406 green Node tests and 54 green Python tests at `6bbf452`.
All three tracker templates passed strict validation.
The check for the six frozen files used SHA-256 hashes, the registry digest, and three cited passages in `PDS.md`.
The review did not assess the full text of the frozen files.
Advisory `ste-measure.py` reported zero sentences above 25 words and zero paragraphs above six sentences across the ten rewritten files.
It cannot certify full ASD-STE100 conformance.

Additional limits from the cycle 5 blocked-draft signoffs and round 06:

1. **Shell examples not executed across all skills.** Rounds 01 through 05 verified equivalence to base `47f0215` and did not run every shell example. That let the base `git branch -d` defect pass until cycle 5. Other shell examples (§3.1–§3.6, §3.9, §6.1, and optional §3.2 round-branch cleanup) remain untested and defer to `addon-skills-shell-examples-audit`.
2. **Quick reference scope and parity.** `skills/parley-worktrees/SKILL.md:419` repeated the unguarded local `-d` cleanup command from §3.8 without remote deletion. Both spans now carry the `&&`-chained `git merge-base --is-ancestor` guard and pass step and script tests. `## Quick reference` retains its local-only scope from base `47f0215`.
3. **Remote-ahead (`ahead`) case not fixed in cycle 5.** Suppose a feature branch merges locally with an upstream set. Another clone then pushes an extra unmerged commit to `origin/feature/<slug>/<agent-id>`. If the local repository did not fetch it, `git merge-base --is-ancestor` exits `0` against local refs. Then §3.8 `git push origin --delete` deletes the remote branch with that commit while the other clone still has it. The same occurs at `6bbf452` and base `47f0215`. This has a different root cause from the `git branch -d` upstream defect and falls outside the single cycle 5 defect. It defers to `addon-skills-shell-examples-audit`.
4. **Deck-commit lag in earlier drafts.** The blocked first draft (`consensus-cycle-05-blocked.md`) cited `deck-commit: fe2bcc2`, whereas `round-05/hermes-1.md` landed at deck commit `8910613`. This third draft cites current deck HEAD `8e60bd489e4eb3c588d5dc8271eea66f5f10e72d`.
5. **No ASD-STE100 Issue 9 dictionary check.** Neither participant consulted the copyrighted ASD-STE100 Issue 9 dictionary. Conformance claims stay limited to Appendix B rules, advisory `ste-measure.py`, and manual counts.
6. **Post-review release channels (AC-10a to AC-10e).** GitHub release assets, npm, Homebrew, WinGet, and local runtime installs remain unverified until the post-review release phase ([FINAL.md](../FINAL.md#release-and-local-installation-criteria-ac-10a-to-ac-10e-post-review-release-phase)).

## Scope of review round 07

After `claude-1` lands fix-up cycle 5, it appends its cycle 5 section and `fixed-R06` deviation record to `IMPLEMENTATION.md`. It leaves `codex-1`'s sections intact. `hermes-1` then runs review round 07 with this scope:

1. **Exact diff check (`6bbf452..HEAD` in the skill worktree):** Verify that only `skills/parley-worktrees/SKILL.md`, `skills/parley-worktrees/parley-addon.json`, and `CHANGELOG.md` changed. Confirm exact match with both replacement blocks (blob `19e288f1909ad58196ceac8bc89950b7fa8518e5`) and the `CHANGELOG.md` replacement above. Confirm zero unapproved edits to any other rule or file.
2. **Executable cleanup check:** Run the committed §3.8 and `Quick reference` blocks in temporary `/tmp` repositories. Cover all four non-`ahead` cases (merged and unmerged, with and without upstream) plus the `ahead` case in step and script modes. Confirm exit codes and local and remote refs that stay, then delete the temporary repositories.
3. **Manifest, rule-map, and screen check:** Verify `skills/parley-worktrees/parley-addon.json` hashes and `npm run manifest:check`. Verify `rule-maps/worktrees.md` and `rule-maps/restriction-screen.md` blob hashes (`19e288f1909ad58196ceac8bc89950b7fa8518e5`) and `fixed-R06` statuses on the ten changed rows. Verify the `FINAL.md` section 5 deviation entry in `IMPLEMENTATION.md`, shifted lines, and all 196 restriction and 26 modal entries. Run `map-check.py --list` (exit `0`, `0` problems), `restriction-screen.py --tier2`, `modal-screen.py`, and `token-screen.py`. Inspect every new or changed flag in context.
4. **Full AC-1 through AC-9 re-verification:** Check host load first. Run `ac-evidence.sh` (or bounded AC-1 through AC-9 commands with `<= 4` workers) at the new commit. Confirm all six frozen SHA-256 hashes and `ste-measure.py` on all ten rewritten files plus `CHANGELOG.md`. Confirm strict tracker template validation, all Node tests, and the Python test suite exit `0`.
5. **Carry-forward rule:** Carry forward round-05 results for the nine untouched rewritten files. Carry forward unchanged rows of `skills/parley-worktrees/SKILL.md` whose text and map quotes stay identical (shifted lines only). Hermes-1 may report any further defect found in the new diff or checks.

## Signoffs

### Signoff: hermes-1 — 2026-12-12
Status: ✅ ACCEPT
Notes: PRIMARY: I independently checked all three blocked points from draft 2 and all four counter-proposals of claude-1. (1) Span 2 removes remote deletion from Quick reference to match 47f0215, 6bbf452, and round 06, giving 425 lines, 23,945 B, and blob 19e288f1909ad58196ceac8bc89950b7fa8518e5 (worktrees-386..387 shift by +3). (2) The ten changed rule-map rows use status fixed-R06, recorded as a FINAL.md section 5 deviation in IMPLEMENTATION.md under the owner ruling. (3) I read tools/cleanup-cases.py and reproduced the ahead case on Git 2.56.1 and Apple Git 2.54.0; it has a different cause from the -d upstream defect and defers to addon-skills-shell-examples-audit. (4) The 2026-12-12 owner ruling naming claude-1 as implementer is quoted verbatim. I verified all 20 runs across five cases, ste-measure.py, commonmark, manifest:addons/manifest:check, design-addons and ste100 tests (21/21), map-check.py (0 problems), and all three screens (117/50, 21, 42).

### Signoff: claude-1 — 2026-12-12
Status: ✅ ACCEPT
Notes: I sign as the implementer (owner ruling of 2026-12-12, quoted in this draft). PRIMARY: this draft has the three-line span 2 without the remote deletion, the status fixed-R06 with a recorded deviation, the ahead case as a limit and a deferred follow-up, and the owner ruling on the implementer. PRIMARY: the blob 19e288f1909ad58196ceac8bc89950b7fa8518e5 is the blob that my tool gave for span 1 and this span 2 (tools/cleanup-cases-cycle5-counter.txt). In that output, each run of the four cases has no loss in both spans, and the two ahead runs of the section span lose the remote commit, as the draft states. I did not repeat the STE measure, the commonmark scan, the manifest check, or the screens of hermes-1 on its temporary copies. I run them on the real files in fix-up cycle 5 and record the output. I apply the two fixes with the exact text of this file. I give no verdict on my own work: hermes-1 examines it in review round 07.
