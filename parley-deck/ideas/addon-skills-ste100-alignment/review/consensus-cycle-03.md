---
idea: addon-skills-ste100-alignment
review-cycle: 3
drafted-by: codex-1
date: 2026-12-11
reviewed-commit: 975e6b9ee6b11350c67ffbf907db9d9e187879f8
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
outstanding_agreed_fixes: 5
blocked: false
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Agreed fixes

I compared the skill files with `git show` at base `47f0215` (B) and candidate `975e6b9` (C).
The four finding numbers refer to the [round 03 review by hermes-1](round-03/hermes-1.md#findings).

- **Finding 1 [MINOR]. Describe the worktree field on each subtask ticket.**
  In `skills/parley-worktrees/SKILL.md`, B376–380 describes the field and the equivalent claim.
  At C315, “record” requires an object on every ticket.
  The tracker schema at B133 and C110 permits `worktree: n/a`.
  The subtask template uses that value at line 14 in both commits.

  Replace the first sentence at C315 with this sentence.

  ```markdown
  With `parley-tracker`, each subtask ticket carries a `worktree: { path, branch, base }` field.
  ```

  Update `worktrees-271` and `worktrees-272` in `rule-maps/worktrees.md`.
  Update the quote for `T1 worktrees-271..worktrees-272 (ALL)` in `rule-maps/restriction-screen.md`.

- **Finding 2 [MINOR]. Use the packaged requirements register as the source.**
  In `skills/parley-bidding/SKILL.md`, B76 says “from” the template. C88 directs the author to record requirements “in” the template.
  At C, `skills/parley-bidding/scripts/init_bid_workspace.py:120–129` copies the template to `<workspace>/work/requirements-register.csv` if the destination does not exist.
  The copy runs as `shutil.copyfile(templates / source_name, destination)`.
  At line 118, `scripts/completeness_lint.py` selects the workspace register by default.
  An edit to the packaged template leaves the existing workspace register untouched.

  Replace the first sentence at C88 with the base instruction below. Update `bidding-106` in `rule-maps/bidding.md`.

  ```markdown
  Build an atomic requirements register from `assets/templates/requirements-register.csv`.
  ```

- **Finding 3 [NIT]. Restore the local ban-list rule and its source.**
  In `skills/parley-design-check/SKILL.md`, B275–276 says the ban list “is not configured here” and identifies the derivation in `RULES.md`.
  C181 says “Only the registry defines the ban list.” This drops the local configuration limit and the derivation method.

  Replace the last sentence at C181 with these two sentences.

  ```markdown
  Do not configure the ban list here. The checker derives it from the registry as `RULES.md` does.
  ```

  Update `design-check-260` in `rule-maps/design-check.md`.
  Update the quote for `T1 design-check-260 (NEG)` in `rule-maps/restriction-screen.md`.

- **Finding 4 [NIT]. Restore the wildcard condition for waiver rejection.**
  In `skills/parley-design-check/SKILL.md`, B295–296 requires a rule ID. C189 retains that requirement.
  B301–304 rejects an entry when it “names more than one rule through a wildcard”. C191 adds “Require exactly one rule ID.”

  Replace the first two sentences at C191 with these sentences.

  ```markdown
  Reject an entry that names more than one rule through a wildcard. Reject scopes wider than a path, expired entries, and entries without a grantor.
  ```

  Update `design-check-279` in `rule-maps/design-check.md`.
  Update the quote for `T1 design-check-279..design-check-382 (BOUND)` in `rule-maps/restriction-screen.md`.
  Check `design-check-280` and `design-check-382` against C191 for the countersignature condition and the open ledger finding.

- **AC-8, from finding 2. Check every rewritten row outside the restriction screen.**
  One of the 36 sampled rows changed the target of an action. The other 583 rows in the reported set lack an independent comparison.
  Both the base and candidate use the same CSV path. A token count cannot distinguish its use as a source or destination.

  1. Before the cycle 3 repairs, codex-1 will list all unflagged rewritten row IDs by file in `IMPLEMENTATION.md`.
     Use the 11 clause maps at deck commit `457e3e3` and the [saved screen for C](../tools/restriction-screen-975e6b9.txt).
     Identify screen group members by file and base line. Group endpoints can enclose unrelated row IDs.
     Account for all 619 rows, including the 36 in the sample. Include any additional unflagged rewrites the inventory identifies.
  2. Read the full base and candidate sentences for each row. Include the governing paragraph, list heading, or table header.
     Compare the actor, the target, the condition, and the consequence. Identify source and destination files or fields where applicable.
     Check direction and order words such as `from`, `in`, `into`, `to`, `before`, `after`, `instead of`, and `beside`.
  3. Use the smallest edit that restores the base meaning. Preserve each express change in `FINAL.md`.
     Give each repair its own entry in `IMPLEMENTATION.md` with its row IDs, base clause, and exact replacement.
     Explain which of the four items the edit restores. Check each repair for an added obligation.
  4. Refresh each affected map with the new blob ID, locators, and quotes. Apply advisory note 4 during this refresh.
     Run `map-check.py` on all 11 clause maps. Run `restriction-screen.py` with `--tier2`. Check new restriction flags against the base.
     Keep the original row inventory for the independent review.
  5. In round 04, hermes-1 will independently compare every inventoried row at the base and the fix-up commit.
     Record one result per row ID, grouped by file, in the round 04 review.
     Give both locators and the result of the four-part comparison. Identify each difference with its exact text.
     Check every cycle 3 repair against the base, including repairs to previously flagged rows.
     Reconcile the per-file results with the inventory and the repair list.

## Deferred follow-ups

None.

## Dismissed findings

None.

## Coverage & blind spots

**Open question 1.** Yes. After both signoffs, codex-1 will apply findings 1 through 4 in fix-up cycle 3.
These four fixes affect the `parley-worktrees`, `parley-bidding`, and `parley-design-check` manifests.
The design skill has 24 bytes available under its 6,695-byte limit. The four fixes require no design edit.
After the final skill edit, run `npm run manifest:addons`. Verify all six manifests with `npm run manifest:check`.

**Advisory notes from hermes-1**

1. Retain design-check C91. The opening condition applies to all three CSS delimiters.
2. Retain tracker C147. If a repair touches that sentence, split it into two instructions. Use “Put those details in `[T]`. Reference that section.”
3. Retain design C69. The phase table specifies the complete set. C69 limits each participant to that set and requires identical bytes.
4. Change `rationale` to `kept` for `T1 worktrees-002..worktrees-003 (NEG)` in `rule-maps/restriction-screen.md`.
   B3–11 and C3–11 have identical bytes. Lines 5–6 retain “without collisions” across the line break. Use those lines as the evidence.

**Token screen.** I reproduced all 42 entries in the [saved token screen](../tools/token-screen-975e6b9.txt).
F2 accounts for `0.1.0`. Worktrees C221 and C223 state the PR/MR base and head.
The two tracker template comments spell the count as “at least one”.
The writing sections, §15 blocks, and core add-on list account for the other new code spans.

Worktrees C382 contains the exact diagnostic sentence below. It follows the separate `git worktree prune` instruction.

> Launch-budget configuration can report `historical worktree is unavailable` for a missing directory that Git still lists.

Observation 2 requires that sentence. Row `worktrees-341` records it as `added-observation`. Keep it. [FINAL.md, §4](../FINAL.md#4-fixes-for-findings-f1-to-f7-and-audit-observations)

**Review coverage.** Hermes-1 checked all 193 restriction-screen entries and compared 36 unflagged rows in context.
I checked the four findings at both commits. Findings 1, 3, and 4 arose from cycle 2 repairs.
Finding 2 arose from an earlier rewrite. AC-8 remains open for the full comparison in round 04.
This is cycle 3 of 5.

## Signoffs

### Signoff: codex-1 - 2026-12-11
Status: ✅ ACCEPT

### Signoff: hermes-1 — 2026-12-11
Status: ✅ ACCEPT
Notes: I verified all four fixes, replacement texts, and map targets against base 47f0215, candidate 975e6b9, FINAL.md, and ASD-STE100. Each replacement restores base intent, adds no obligation, parses as valid Markdown, and meets STE100 sentence and paragraph limits. The 5-step procedure supports a complete per-row round-04 review, with three cycle-3 additions. Step 1 must partition all 1,984 rows without a 35-character cutoff and list all 720 unflagged changed-line rows at 975e6b9. Steps 3 and 4 must enforce byte caps (design 6,695 B, core 20,000 B), rebuild manifests, and run token-screen.py. Step 4 must keep all 193 rows in rule-maps/restriction-screen.md, update the four affected entries, and append new screen flags.
