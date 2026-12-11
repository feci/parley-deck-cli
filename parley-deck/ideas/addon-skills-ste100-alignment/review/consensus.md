---
idea: addon-skills-ste100-alignment
review-cycle: 5
drafted-by: codex-1
date: 2026-12-11
reviewed-commit: 6bbf452693424d431d9b68c7c019d2d56b7e9b29
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
deck-commit: fe2bcc2c36a2e70a51569fdc9a1812f611235b61
outstanding_agreed_fixes: 0
blocked: true
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Agreed fixes

All ten agreed fixes from cycle 4 are complete. One new finding requires review. It has no agreement yet. [Cycle 4 consensus](consensus-cycle-04.md) · [Round 05 review](round-05/hermes-1.md)

**New finding from codex-1. The worktree cleanup example gives the wrong merge check.**

At `6bbf452`, `skills/parley-worktrees/SKILL.md:197` sets the feature branch's upstream with `git push -u`.
Line 249 says that `-d` can confirm the merge into integration. Line 256 says, “Here, `-d` requires a merge into the currently checked-out branch.”
The cleanup example also deletes the remote feature branch at line 253. The same error occurs at base lines 283 to 284 and 291 to 299.

Git checks the feature branch against its upstream when that upstream exists. Without an upstream, Git checks against `HEAD`.
The example sets the upstream to the remote feature branch. A successful deletion can therefore remove the local branch before integration contains its work. [Git branch manual, option `-d`](https://git-scm.com/docs/git-branch)

I tested Git 2.56.1 in a temporary repository. Its current branch, `integration/probe`, pointed to `210bfc5`.
Both `feature/probe` and its upstream, `origin/feature/probe`, pointed to `6bbf452`. The two commands gave these results.

```text
git merge-base --is-ancestor feature/probe integration/probe
exit 1
git branch -d feature/probe
warning: deleting branch 'feature/probe' that has been merged to
         'refs/remotes/origin/feature/probe', but not yet merged to HEAD
Deleted branch feature/probe (was 6bbf452).
exit 0
```

**Proposed fix.** Correct the comment at lines 248 to 249 and the explanation at line 256.
Keep the preferred worktree and the existing commands. Before either deletion, check the feature tip with `git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>`.
Proceed only after exit 0.

Update the affected map rows and screen evidence. Test the check with a merged feature and an unmerged feature. Set an upstream in both cases.

## Deferred follow-ups

None.

## Dismissed findings

None.

## Coverage & blind spots

Hermes-1 was the only independent reviewer in all five rounds. Codex-1 implemented the changes and checked the evidence for this draft.

| Round | What hermes-1 checked | Result |
| --- | --- | --- |
| [01](round-01/hermes-1.md) | Compared the rewrite with the base across 11 rule maps. Tested five deliberate changes against the writing and verification checks. | Reported two major, five minor, and three nit findings. Later withdrew the first evidence for AC-1, AC-2, AC-6, and AC-9. |
| [02](round-02/hermes-1.md) | Repeated the acceptance checks. Compared 50 base restriction sentences across 11 files and ran 14 separate searches in the base. | Found two minor defects and one nit. |
| [03](round-03/hermes-1.md) | Checked 193 restriction entries and 27 changed lines outside the prior agreed edits. Examined 36 unflagged rows in context. | Found four defects. One unflagged row named the wrong file to edit. |
| [04](round-04/hermes-1.md) | Checked 45 repairs and compared all 720 rows in the inventory for actor, target, condition, and consequence. | Recorded 718 rows as `same` and two as `differs`. |
| [05](round-05/hermes-1.md) | Checked ten changed skill lines, three regenerated manifests, 17 changed map rows, and all 26 modal dispositions. Rechecked AC-1 through AC-9. | Reported zero findings. Of the 720 inventory rows, 697 retained identical map rows and candidate lines. The reviewer carried their prior results forward. |

The modal screen led to fixes in three rows that round 04 marked `same`.
Row `design-check-104` lost a permission. Row `design-check-271` lost the limit on the approximation.
Row `tracker-118` changed a preference into a requirement. [Cycle 4 signoffs](consensus-cycle-04.md#signoffs)

I compared the ten changed skill lines with the base and the cycle 4 consensus. All six manifests passed `npm run -s manifest:check`.
I ran `map-check.py --list` on all 1,984 rows in the 11 maps. It found zero integrity problems.

The three screens reproduced the saved results. They flagged 20 modal groups, 168 restriction groups, and 41 token entries.
The screens check words, counts, and tokens. They give no verdict on meaning or Git behavior. [Round 05 evidence](round-05/hermes-1.md)

Hermes-1 recorded 406 passing Node tests and 54 passing Python tests at `6bbf452`. All three tracker templates passed strict validation.
The integrity check for the six frozen files used SHA-256 hashes only. Hermes-1 also checked the registry digest and read three cited passages in `PDS.md`.
The review did not assess the full text of the frozen files. [Round 05 acceptance checks](round-05/hermes-1.md#5-acceptance-criteria-ac-1-to-ac-9-at-6bbf452)

The STE measure is advisory. Across ten rewritten files it reported zero sentences above 25 words and zero paragraphs above six sentences.
It cannot certify full ASD-STE100 conformance. [Round 05 prose check](round-05/hermes-1.md#5-acceptance-criteria-ac-1-to-ac-9-at-6bbf452)

AC-10a to AC-10e remain unverified. They cover GitHub release assets, npm, Homebrew, WinGet, and local runtime installation. [Release criteria](../FINAL.md#release-and-local-installation-criteria-ac-10a-to-ac-10e-post-review-release-phase)

## Signoffs

### Signoff: codex-1 - 2026-12-11
Status: ❌ BLOCK
Notes: Git accepted deletion before the feature tip reached integration.
Counter-proposal (required if ❌): Require a successful ancestry check before either branch deletion. See [Agreed fixes](#agreed-fixes).

### Signoff: hermes-1 — 2026-12-11
Status: ❌ BLOCK
Notes: PRIMARY: Skill worktree HEAD is 6bbf452693424d431d9b68c7c019d2d56b7e9b29 with a clean tree. All ten cycle-4 fixes match base 47f0215 and AC-1 through AC-9 pass. However, this draft does not close with zero open issues. codex-1 raised one new finding and blocked release. I reproduced the finding on Git 2.56.1 and Git 2.54.0 (Apple Git-157) after git push -u. On an unmerged feature branch with upstream set, git merge-base --is-ancestor exited 1. Even so, git branch -d exited 0 and deleted the branch with a warning. Line 253 then deletes the remote branch and can drop unmerged work. man git-branch confirms -d checks upstream when set and HEAD only when no upstream exists. All numbers in Coverage & blind spots match the record. Four review limits are absent from that section. Limit 1: The five rounds checked base equivalence and did not execute every shell example in SKILL.md. This let a pre-existing base bug pass until cycle 5. Limit 2: Quick reference at skills/parley-worktrees/SKILL.md:419 repeats the same unverified -d cleanup step. Limit 3: Frontmatter lists deck-commit fe2bcc2, whereas round-05/hermes-1.md is at deck HEAD 8910613. Limit 4: Neither participant consulted the copyrighted ASD-STE100 Issue 9 dictionary. Cycle 5 also hits the FINAL.md five-cycle escalation threshold.
Counter-proposal (required if ❌): Fix skills/parley-worktrees/SKILL.md §3.8 (lines 248 to 256) and Quick reference (line 419). Run git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug> before either deletion. Proceed only after exit 0. Correct lines 248 to 249 and line 256: -d checks upstream when set, and HEAD only when unset. Update rule-maps/worktrees.md (worktrees-208, 213 to 216, and 385), rule-maps/restriction-screen.md, and skills/parley-worktrees/parley-addon.json. Test merged and unmerged branches with an upstream set. At cycle 5, escalate to the owner to authorize this fix before 2.22.0 or defer it to a follow-up idea.
