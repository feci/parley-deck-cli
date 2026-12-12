---
idea: addon-skills-ste100-alignment
review-cycle: 5
drafted-by: hermes-1
date: 2026-12-12
reviewed-commit: 6bbf452693424d431d9b68c7c019d2d56b7e9b29
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
deck-commit: fcc759a72410ef9338b7f5e8eb18c50339c9b492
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

## Owner ruling

`PRIMARY` `organizer-notes.md:41-51` records the owner ruling on `parley-deck/inbox/claude-1-to-user_addon-skills-ste100-alignment_cycle-5-branch-delete.md`:

> The owner answered in chat on 2026-12-12: "Opraviť v 2.22.0 (Recommended)". Translation: "Fix it in 2.22.0 (recommended)." Fix-up cycle 5 is authorized for the branch deletion defect only.

This draft supersedes the blocked first cycle 5 draft ([consensus-cycle-05-blocked.md](consensus-cycle-05-blocked.md)).
Both participants blocked release on that draft because of the branch-deletion defect in `skills/parley-worktrees/SKILL.md`.
The owner authorized fix-up cycle 5 for this defect only, with the `CHANGELOG.md` update before release `2.22.0`.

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
2. The `&&` chain stops both deletions on exit `1`. That protection holds in both one-command-at-a-time runs and full-block script runs.
3. The second `&&` also protects the remote branch if `git branch -d` exits non-zero. For example, Git refuses `-d` if a merged local branch still has an unpushed commit.
4. `## Quick reference` already uses `&&` and `||` chains (`preflight`, `integration`, `provision`, `isolate`). The `&&` chain keeps every prior command and avoids `set -e` side effects in an interactive shell.

## Agreed fixes

All ten agreed fixes from cycle 4 are complete ([consensus-cycle-04.md](consensus-cycle-04.md), [round-05/hermes-1.md](round-05/hermes-1.md)).
Two fixes from [round-06/hermes-1.md](round-06/hermes-1.md) apply to fix-up cycle 5.
The implementer applies both fixes, regenerates the manifest, and updates the rule maps.
Do not change any other rule of `skills/parley-worktrees/SKILL.md` or any frozen file.

- **Fix 1 (from `hermes-1/review/round-06` `[MAJOR]` `parley-worktrees` cleanup relies on `git branch -d` as merge proof after `git push -u`, allowing loss of unmerged work).**
  This fix supersedes the unchained round-06 block with the `&&`-chained command below.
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
                && git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id> \
                && git push origin --delete feature/<slug>/<agent-id>   # -d checks upstream when set; -D only after merge verified
  ```

  **Manifest step:**
  - Run `npm run manifest:addons` to regenerate `skills/parley-worktrees/parley-addon.json`.
  - Run `npm run manifest:check` to verify all six manifests.

  **Clause-map rows to update in `rule-maps/worktrees.md`:**
  - Update the header blob hash for `skills/parley-worktrees/SKILL.md` to `1f42242edd50ed28722224cb59cc4e133a333984`.
  - Update the ten rows whose candidate text changes:

  | Row ID | New candidate line | Update |
  | --- | --- | --- |
  | `worktrees-208` | `C:L248` | New first comment line before the `&&` chain. |
  | `worktrees-209` | `C:L249` | New second comment line before the `&&` chain. |
  | `worktrees-210` | `C:L250` | `git merge-base --is-ancestor` and chained `git -C ...` line. |
  | `worktrees-211` | `C:L252` | Indented `branch -d` line with continuation. |
  | `worktrees-212` | `C:L253` | Chained `&& git push origin --delete` line. |
  | `worktrees-213` | `C:L256` | First new blockquote paragraph (`**Branch deletion.**` through `unmerged.`). |
  | `worktrees-214` | `C:L258` | Upstream explanation sentences in second blockquote paragraph. |
  | `worktrees-215` | `C:L258` | No-upstream `HEAD` and base-repository failure sentence. |
  | `worktrees-216` | `C:L258` | Preferred integration-worktree sentence after exit `0`. |
  | `worktrees-385` | `C:L421` | New three-line `&&` chain in `## Quick reference`. |

  - Keep every `Status` value within the `FINAL.md` vocabulary.
  - Shift `C:L` by `+2` on unchanged rows `worktrees-217` through `worktrees-384` (`C:L258..C:L418` to `C:L260..C:L420`).
  - Shift `C:L` by `+4` on unchanged rows `worktrees-386` through `worktrees-387` (`C:L420..C:L421` to `C:L424..C:L425`).
  - Run `python3 -I parley-deck/ideas/addon-skills-ste100-alignment/tools/map-check.py ../addons-ste100-skill 47f0215 HEAD parley-deck/ideas/addon-skills-ste100-alignment/rule-maps --list`. Confirm exit `0` and `0` problems.

  **Rows to update in `rule-maps/restriction-screen.md`:**
  - Keep all 196 historical restriction entries and all 26 historical modal entries.
  - Update the `skills/parley-worktrees/SKILL.md` blob hash at line `218`.
  - Update `T1 ONLY worktrees-213..worktrees-214` (`L238`, now `C:L256` and `C:L258`). Note that `restriction-screen.py` no longer flags this group because `C:L256` contains `only`.
  - Update `T2 NEG worktrees-215` (`L239`, now `C:L258`).
  - Shift `C:L` by `+2` on all 21 historical `worktrees` restriction rows that cite lines `>= 258`:

  | Row ID(s) | Old `C:L` | New `C:L` |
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
  - Expected screen totals: `restriction-screen.py --tier2` gives `117` tier-1 and `50` tier-2 groups. `modal-screen.py` gives `21` groups. `token-screen.py` gives `42` entries (one new `NEW-CODE` span at `C:L256` for the `git merge-base` command).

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

#### 1. Four-case test matrix (both spans, step-by-step and full-block script)

`PRIMARY` I tested both replacement blocks (§3.8 `s38` and `Quick reference` `qref`) in temporary `/tmp` repositories with `/opt/homebrew/bin/git` (`git version 2.56.1`).
Each case ran twice per span: step by step (`step`) and as one script (`script`).
Cases 1 and 3 pushed with `git push -u` (upstream set).
Cases 2 and 4 pushed without `-u` (no upstream, remote branch present).
Cases 1 and 2 merged `origin/feature/demo/agent-a` into `integration/demo`, while Cases 3 and 4 did not.

I removed all temporary repositories on exit.
I verified that `ls -d /tmp/hermes1-c5-exact.*` returned `No such file or directory`.

| Case | Merged | Upstream | Span and mode | Chain / script exit | Local refs that stay | Remote refs that stay |
| --- | --- | --- | --- | ---: | --- | --- |
| 1 | Yes | Yes (`-u`) | §3.8 `step` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 2 | Yes | No | §3.8 `step` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | §3.8 `step` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | §3.8 `step` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 1 | Yes | Yes (`-u`) | §3.8 `script` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 2 | Yes | No | §3.8 `script` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | §3.8 `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | §3.8 `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 1 | Yes | Yes (`-u`) | Quick ref `step` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 2 | Yes | No | Quick ref `step` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | Quick ref `step` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | Quick ref `step` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 1 | Yes | Yes (`-u`) | Quick ref `script` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 2 | Yes | No | Quick ref `script` | `0` | `integration/demo`, `main` | `integration/demo`, `main` |
| 3 | No | Yes (`-u`) | Quick ref `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |
| 4 | No | No | Quick ref `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `feature/demo/agent-a`, `integration/demo`, `main` |

Verbatim output, exit codes, and refs that stay across all 16 runs:

```text
git version: git version 2.56.1
=== Case1 | merged=yes upstream=yes | s38 | mode=step ===
status exit=0
/private/tmp/hermes1-c5-exact.sji4SQ/Case1_s38_step/repo                        ac6a4a1 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case1_s38_step/worktrees/demo-impl-agent-a bd04f99 [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case1_s38_step/worktrees/demo-integration  0ea123a [integration/demo]
worktree list exit=0
worktree remove exit=0
Deleted branch feature/demo/agent-a (was bd04f99).
To /tmp/hermes1-c5-exact.sji4SQ/Case1_s38_step/origin.git
 - [deleted]         feature/demo/agent-a
chain exit=0
local refs: integration/demo 0ea123a;main ac6a4a1
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no | s38 | mode=step ===
status exit=0
/private/tmp/hermes1-c5-exact.sji4SQ/Case2_s38_step/repo                        a1aa625 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case2_s38_step/worktrees/demo-impl-agent-a 2a1a38e [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case2_s38_step/worktrees/demo-integration  2d02de5 [integration/demo]
worktree list exit=0
worktree remove exit=0
Deleted branch feature/demo/agent-a (was 2a1a38e).
To /tmp/hermes1-c5-exact.sji4SQ/Case2_s38_step/origin.git
 - [deleted]         feature/demo/agent-a
chain exit=0
local refs: integration/demo 2d02de5;main a1aa625
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes | s38 | mode=step ===
status exit=0
/private/tmp/hermes1-c5-exact.sji4SQ/Case3_s38_step/repo                        a1aa625 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case3_s38_step/worktrees/demo-impl-agent-a 7519d15 [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case3_s38_step/worktrees/demo-integration  a1aa625 [integration/demo]
worktree list exit=0
worktree remove exit=0
chain exit=1
local refs: feature/demo/agent-a 7519d15;integration/demo a1aa625;main a1aa625
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no | s38 | mode=step ===
status exit=0
/private/tmp/hermes1-c5-exact.sji4SQ/Case4_s38_step/repo                        a1aa625 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case4_s38_step/worktrees/demo-impl-agent-a 6c4e2e1 [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case4_s38_step/worktrees/demo-integration  a1aa625 [integration/demo]
worktree list exit=0
worktree remove exit=0
chain exit=1
local refs: feature/demo/agent-a 6c4e2e1;integration/demo a1aa625;main a1aa625
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case1 | merged=yes upstream=yes | s38 | mode=script ===
/private/tmp/hermes1-c5-exact.sji4SQ/Case1_s38_script/repo                        8bda257 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case1_s38_script/worktrees/demo-impl-agent-a ed1c5b2 [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case1_s38_script/worktrees/demo-integration  a38beab [integration/demo]
Deleted branch feature/demo/agent-a (was ed1c5b2).
To /tmp/hermes1-c5-exact.sji4SQ/Case1_s38_script/origin.git
 - [deleted]         feature/demo/agent-a
script exit=0
local refs: integration/demo a38beab;main 8bda257
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no | s38 | mode=script ===
/private/tmp/hermes1-c5-exact.sji4SQ/Case2_s38_script/repo                        8bda257 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case2_s38_script/worktrees/demo-impl-agent-a 6b0c198 [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case2_s38_script/worktrees/demo-integration  80f215c [integration/demo]
Deleted branch feature/demo/agent-a (was 6b0c198).
To /tmp/hermes1-c5-exact.sji4SQ/Case2_s38_script/origin.git
 - [deleted]         feature/demo/agent-a
script exit=0
local refs: integration/demo 80f215c;main 8bda257
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes | s38 | mode=script ===
/private/tmp/hermes1-c5-exact.sji4SQ/Case3_s38_script/repo                        8bda257 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case3_s38_script/worktrees/demo-impl-agent-a 45fc1c9 [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case3_s38_script/worktrees/demo-integration  8bda257 [integration/demo]
script exit=1
local refs: feature/demo/agent-a 45fc1c9;integration/demo 8bda257;main 8bda257
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no | s38 | mode=script ===
/private/tmp/hermes1-c5-exact.sji4SQ/Case4_s38_script/repo                        8bda257 [main]
/private/tmp/hermes1-c5-exact.sji4SQ/Case4_s38_script/worktrees/demo-impl-agent-a 59bf46a [feature/demo/agent-a]
/private/tmp/hermes1-c5-exact.sji4SQ/Case4_s38_script/worktrees/demo-integration  8bda257 [integration/demo]
script exit=1
local refs: feature/demo/agent-a 59bf46a;integration/demo 8bda257;main 8bda257
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case1 | merged=yes upstream=yes | qref | mode=step ===
worktree remove exit=0
Deleted branch feature/demo/agent-a (was 39c4e6b).
To /tmp/hermes1-c5-exact.sji4SQ/Case1_qref_step/origin.git
 - [deleted]         feature/demo/agent-a
chain exit=0
local refs: integration/demo cce627a;main 6323f58
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no | qref | mode=step ===
worktree remove exit=0
Deleted branch feature/demo/agent-a (was b8244cd).
To /tmp/hermes1-c5-exact.sji4SQ/Case2_qref_step/origin.git
 - [deleted]         feature/demo/agent-a
chain exit=0
local refs: integration/demo 88840a9;main 6323f58
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes | qref | mode=step ===
worktree remove exit=0
chain exit=1
local refs: feature/demo/agent-a a639225;integration/demo 6323f58;main 6323f58
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no | qref | mode=step ===
worktree remove exit=0
chain exit=1
local refs: feature/demo/agent-a 912b08b;integration/demo 200af55;main 200af55
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case1 | merged=yes upstream=yes | qref | mode=script ===
Deleted branch feature/demo/agent-a (was 6e220cf).
To /tmp/hermes1-c5-exact.sji4SQ/Case1_qref_script/origin.git
 - [deleted]         feature/demo/agent-a
script exit=0
local refs: integration/demo 660d419;main 200af55
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case2 | merged=yes upstream=no | qref | mode=script ===
Deleted branch feature/demo/agent-a (was 4d1b315).
To /tmp/hermes1-c5-exact.sji4SQ/Case2_qref_script/origin.git
 - [deleted]         feature/demo/agent-a
script exit=0
local refs: integration/demo bccbaa7;main 200af55
remote refs: refs/heads/integration/demo;refs/heads/main
=== Case3 | merged=no upstream=yes | qref | mode=script ===
script exit=1
local refs: feature/demo/agent-a 7ca94ba;integration/demo 2ea7213;main 2ea7213
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
=== Case4 | merged=no upstream=no | qref | mode=script ===
script exit=1
local refs: feature/demo/agent-a f761120;integration/demo 2ea7213;main 2ea7213
remote refs: refs/heads/feature/demo/agent-a;refs/heads/integration/demo;refs/heads/main
```

#### 2. `FINAL.md` limits on the replacement text

`PRIMARY` I applied the replacements to temporary copies of `skills/parley-worktrees/SKILL.md` and the `2.22.0` `CHANGELOG.md` entry.
I ran `source-context/ste-measure.py` and the `commonmark` scanner from `test/design-addons.test.js`.
I also ran `test/design-addons.test.js` and `test/ste100.test.js` on a temporary clone, and hashed all six frozen files at `6bbf452`.

- **Byte count:** `skills/parley-worktrees/SKILL.md` grows from `23,392` B (`422` lines) to `24,015` B (`426` lines), `+623` B. Base `47f0215` was `25,837` B. `FINAL.md` sets no byte cap on this file.
- **Advisory `ste-measure.py`:**

```text
file                                                        sent  >20w  >25w  %>25  max par>6 emdash  semi  pass ing/100w
wj6dz706tjj1xzm0000gn/T/hermes1-c5-check-omb907c5/SKILL.md   198     0     0     0   19     0      0     0     4      1.6
tjj1xzm0000gn/T/hermes1-c5-check-omb907c5/CHANGELOG-222.md    11     0     0     0   13     0      0     0     0      2.6
```

- **Manual STE check:**
  - Blockquote paragraph 1 has 4 sentences after `**Branch deletion.**` (`<= 6`). Word counts are `5` (`9` raw), `5`, `14`, and `13`. Every procedural sentence stays within 20 words.
  - Blockquote paragraph 2 has 4 sentences (`<= 6`). Word counts are `12` (`14` raw), `16` (`18` raw), `18`, and `13` (`17` raw). Every descriptive sentence stays within 25 words and the procedural sentence stays within 20 words.
  - The new `CHANGELOG.md` bullet has 2 sentences: `13` words (`15` raw) and `11` words (`13` raw). Both stay within 25 words.
  - Every new sentence uses active voice, zero `-ing` verb forms, zero em-dashes, and zero semicolons.
  - A blank line separates the two blockquote paragraphs, so `par>6` stays `0`.
- **Markdown and published-command rule (`test/design-addons.test.js`):**
  - `commonmark` parsed `16` code blocks, `7` blockquotes, and `24` headings with `hits: []`, `hasAddons: false`, and `hasVersion: false`.
  - On a temporary copy of the skill repository, `npm run manifest:addons` and `npm run manifest:check` exited `0`.
  - On that same copy, `node --test --test-concurrency=1 test/design-addons.test.js test/ste100.test.js` exited `0` (`21/21` passed).
- **Frozen files:** All six frozen files match `FINAL.md:401-406` byte for byte. `PDS.md` is `20745260...`, `RULES.md` is `b49ff596...`, and `WEB-ANNEX.md` is `e09db667...`. Both live `COOPERATION.md` copies are `92aa8448...` and CLI defaults are `a89e3c55...`. Fix-up cycle 5 edits none of them.

## Deferred follow-ups

- **Execute and verify every shell and script example across all six skills.**
  No review round ran the other shell examples in `skills/parley-worktrees/SKILL.md` (§3.1–§3.6, §3.9, §6.1).
  No review round ran the shell examples in the other five skills (`parley-deck`, `parley-design`, `parley-design-check`, `parley-tracker`, `parley-bidding`).
  The cycle 5 escalation (`parley-deck/inbox/claude-1-to-user_addon-skills-ste100-alignment_cycle-5-branch-delete.md:59-62`) and review round 06 both treat this audit as a separate follow-up idea.
  Proposed follow-up idea slug: `addon-skills-shell-examples-audit` (`TBD`, not yet opened).

## Dismissed findings

None.

## Coverage & blind spots

Hermes-1 was the only independent reviewer in all six rounds.
Codex-1 implemented cycles 1 through 4 and checked the evidence for the blocked first cycle 5 draft.
After the provider safety stop of codex-1 (`organizer-notes.md:85-95`), hermes-1 drafted this second cycle 5 consensus.

| Round | What hermes-1 checked | Result |
| --- | --- | --- |
| [01](round-01/hermes-1.md) | Compared the rewrite with the base across 11 rule maps. Tested five deliberate changes against the writing and verification checks. | Reported two major, five minor, and three nit findings. Later withdrew the first evidence for AC-1, AC-2, AC-6, and AC-9. |
| [02](round-02/hermes-1.md) | Repeated the acceptance checks. Compared 50 base restriction sentences across 11 files and ran 14 separate searches in the base. | Found two minor defects and one nit. |
| [03](round-03/hermes-1.md) | Checked 193 restriction entries and 27 changed lines outside the prior agreed edits. Examined 36 unflagged rows in context. | Found four defects. One unflagged row named the wrong file to edit. |
| [04](round-04/hermes-1.md) | Checked 45 repairs and compared all 720 rows in the inventory for actor, target, condition, and consequence. | Recorded 718 rows as `same` and two as `differs`. |
| [05](round-05/hermes-1.md) | Checked ten changed skill lines, three regenerated manifests, 17 changed map rows, and all 26 modal dispositions. Rechecked AC-1 through AC-9. | Reported zero findings. Of the 720 inventory rows, 697 retained identical map rows and candidate lines. The reviewer carried their prior results forward. |
| [06](round-06/hermes-1.md) | Reproduced the `git branch -d` defect on Git `2.56.1` and Apple Git `2.54.0`. Audited all six skills for branch-deletion defects. Tested four cases step by step and checked `FINAL.md` limits. | Reported one `MAJOR` defect (`skills/parley-worktrees/SKILL.md` §3.8 and `Quick reference`) and one `MINOR` finding (`CHANGELOG.md` date and bullet). A facilitator test then showed the unchained block fails as one script. This consensus fixes it with `&&`. |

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

Additional limits from the cycle 5 blocked-draft signoff and round 06:

1. **Shell examples not executed across all skills.** Rounds 01 through 05 verified equivalence to base `47f0215` and did not run every shell example. That let the base `git branch -d` defect pass until cycle 5. Other shell examples (§3.1–§3.6, §3.9, §6.1, and optional §3.2 round-branch cleanup) remain untested and defer to `addon-skills-shell-examples-audit`.
2. **Quick reference parity.** `skills/parley-worktrees/SKILL.md:419` repeated the unguarded `-d` cleanup command from §3.8. Both spans now carry the same `&&`-chained guard and pass tests in step and script modes.
3. **Deck-commit lag in the blocked first draft.** The blocked first draft (`consensus-cycle-05-blocked.md`) cited `deck-commit: fe2bcc2`, whereas `round-05/hermes-1.md` landed at deck commit `8910613`. This draft cites current deck HEAD `fcc759a72410ef9338b7f5e8eb18c50339c9b492`.
4. **No ASD-STE100 Issue 9 dictionary check.** Neither participant consulted the copyrighted ASD-STE100 Issue 9 dictionary. Conformance claims stay limited to Appendix B rules, advisory `ste-measure.py`, and manual counts.
5. **Post-review release channels (AC-10a to AC-10e).** GitHub release assets, npm, Homebrew, WinGet, and local runtime installs remain unverified until the post-review release phase ([FINAL.md](../FINAL.md#release-and-local-installation-criteria-ac-10a-to-ac-10e-post-review-release-phase)).

## Scope of review round 07

After fix-up cycle 5 lands and updates `IMPLEMENTATION.md`, hermes-1 runs review round 07 with this scope:

1. **Exact diff check (`6bbf452..HEAD` in the skill worktree):** Verify that only `skills/parley-worktrees/SKILL.md`, `skills/parley-worktrees/parley-addon.json`, and `CHANGELOG.md` changed. Confirm exact match with both replacement blocks and the `CHANGELOG.md` replacement above. Confirm zero unapproved edits to any other rule or file.
2. **Executable cleanup check:** Run the committed §3.8 and `Quick reference` blocks in temporary `/tmp` repositories. Cover all four cases (merged and unmerged, with and without upstream) in step and script modes. Confirm exit codes and local and remote refs that stay, then delete the temporary repositories.
3. **Manifest, rule-map, and screen check:** Verify `skills/parley-worktrees/parley-addon.json` hashes and `npm run manifest:check`. Verify `rule-maps/worktrees.md` and `rule-maps/restriction-screen.md` blob hashes, updated rows, shifted lines, and all 196 restriction and 26 modal entries. Run `map-check.py --list` (exit `0`, `0` problems), `restriction-screen.py --tier2`, `modal-screen.py`, and `token-screen.py`. Inspect every new or changed flag in context.
4. **Full AC-1 through AC-9 re-verification:** Check host load first. Run `ac-evidence.sh` (or bounded AC-1 through AC-9 commands with `<= 4` workers) at the new commit. Confirm all six frozen SHA-256 hashes and `ste-measure.py` on all ten rewritten files plus `CHANGELOG.md`. Confirm strict tracker template validation, all Node tests, and the Python test suite exit `0`.
5. **Carry-forward rule:** Carry forward round-05 results for the nine untouched rewritten files. Carry forward unchanged rows of `skills/parley-worktrees/SKILL.md` whose text and map quotes stay identical (shifted lines only). Hermes-1 may report any further defect found in the new diff or checks.

## Signoffs

### Signoff: hermes-1 — 2026-12-12
Status: ✅ ACCEPT
Notes: PRIMARY: I reproduced the facilitator observation on Git 2.56.1 and filed a SELF-CORRECTION for my incomplete round-06 test. The guard must be part of the command with && in both §3.8 and Quick reference. I tested both replacement blocks across all four cases in step and script modes, verified zero STE100 violations with ste-measure.py and manual counts, confirmed commonmark and test/design-addons.test.js and test/ste100.test.js pass (21/21), and confirmed all six frozen SHA-256 hashes match FINAL.md. Both fixes, the manifest step, the rule-map and screen updates, the deferred shell-examples follow-up, the coverage limits, and the round-07 scope are recorded.

### Signoff: claude-1 — 2026-12-12
Status: ❌ BLOCK
Notes: I sign as the implementer. Owner ruling of 2026-12-12 (organizer-notes.md): "Claude dokončí (Recommended)", in English "Claude completes it (recommended)": codex-1 is released from this idea and claude-1 does fix-up cycle 5. PRIMARY: I copied the two spans into a temporary copy of the skill file with a tool. Its blob is 1f42242edd50ed28722224cb59cc4e133a333984, as the draft states. I ran tools/cleanup-cases.py on that copy (tools/cleanup-cases-cycle5-draft2.txt) and at 6bbf452 (tools/cleanup-cases-6bbf452.txt). I accept span 1 of fix 1, fix 2, the manifest step, the deferred follow-up, and the scope of round 07. I block three points. (1) Span 2 adds git push origin --delete to the quick reference. PRIMARY: at 47f0215 and at 6bbf452 the quick reference deletes no remote branch (remote=kept in all quick runs at 6bbf452), and the round-06 proposal did not add this command. The owner ruling limits cycle 5 to the branch deletion defect, and the draft itself says to change no other rule. (2) The draft names no Status value for the map rows whose rule changes. The FINAL.md vocabulary has no value for a fix outside F1 to F7, and preserved is false for those rows. (3) PRIMARY: a fifth case, ahead, is not in the draft. The branch is merged and has an upstream, and the remote branch has one more commit that the local repository did not fetch. The ancestry check exits 0 and the section span then deletes the remote branch with that commit. The same occurs at 6bbf452. This is a different cause from the -d defect.
Counter-proposal (required if ❌): (1) Use three lines for span 2: line 1 unchanged; line 2 the git merge-base line that ends with a backslash; line 3 "  && git -C ../worktrees/<slug>-integration branch -d feature/<slug>/<agent-id>   # -d checks upstream when set; -D only after merge verified". The file then has 425 lines and blob 19e288f1909ad58196ceac8bc89950b7fa8518e5, and rows worktrees-386 to worktrees-387 shift by 3 (tools/cleanup-cases-cycle5-counter.txt). (2) Use the status fixed-R06 for each row whose rule changes. Record it as a deviation from FINAL.md section 5 in IMPLEMENTATION.md, with the owner ruling as its authority. (3) Do not fix the ahead case in cycle 5. Record it in Coverage and blind spots and in the follow-up addon-skills-shell-examples-audit. If you think that it is part of the defect, give the exact text and I will ask the owner. (4) Quote the owner ruling on the implementer in the next draft.
