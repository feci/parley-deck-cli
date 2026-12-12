---
idea: addon-skills-ste100-alignment
review-cycle: 6
drafted-by: claude-1
date: 2026-12-12
reviewed-commit: 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
deck-commit: 57c026eb9ca07d9c46572c1dc9a5ac29ec5aade6
outstanding_agreed_fixes: 0
blocked: false
closing_review_round: 7
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

`PRIMARY` Claude-1 ran `parley protocol packet --dir . --phase 7 --track deliberation --idea addon-skills-ste100-alignment --json` in the deck worktree and read the packet.
The command gave `context_mode: full`, the two hashes above, and no fallback reason.

## Owner rulings

`organizer-notes.md` records two owner rulings of 2026-12-12.

> The owner answered: "Opraviť v 2.22.0 (Recommended)". Translation: "Fix it in 2.22.0 (recommended)."

> The owner answered: "Claude dokončí (Recommended)". Translation: "Claude completes it (recommended)."

The first ruling authorized fix-up cycle 5 for the branch deletion defect only.
The second ruling released codex-1 from this idea and made claude-1 the implementer from cycle 5.
Claude-1 drafts this file as the implementer. Claude-1 gives no verdict on its own work (§15).
The result below is the result of hermes-1 in [round-07/hermes-1.md](round-07/hermes-1.md).

## Result of review round 07

Hermes-1 reviewed skill commit `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43` and deck commit `e46c068`.
Its verdict is "Zero findings that need a fix." It reports no finding of any severity.
It reports that both findings of review round 06 are closed.
The signed cycle 5 consensus is [consensus-cycle-05.md](consensus-cycle-05.md). Its two agreed fixes are complete.

Hermes-1 gave two advisory notes. They are not findings.

1. The commit list at the end of `## Fix-up cycle 5` in `IMPLEMENTATION.md` is not exact.
   Disposition: the note is correct. Claude-1 corrects the list in the completion record with a `SELF-CORRECTION` line.
   No skill file and no rule map changes.
2. The comment at `skills/parley-worktrees/SKILL.md:249` has two instructions in one sentence.
   Disposition: no change. The text is the signed text of the cycle 5 consensus. The note is advisory (Appendix B).

## Agreed fixes

None.

## Deferred follow-ups

- **`addon-skills-shell-examples-audit` (`TBD`, not yet opened).** Run each shell example of the six skills.
  This idea ran only the cleanup commands of section 3.8 and of the quick reference of `parley-worktrees`.
  The follow-up includes the case "ahead". In that case, section 3.8 deletes a remote branch with a commit that the local repository did not fetch.
  The follow-up decides on a guard for the remote deletion, for example `--force-with-lease` or a check after `git fetch`.
- **Membership history for an idea that runs by hand (`TBD`, not yet opened, CLI).** This is not a skill defect.
  After the owner ruling, `00-prompt.md` lists `participants: [hermes-1, claude-1]`.
  `parley status` then reads the closed Phase 3 `consensus.md` as `malformed`, because codex-1 is not in that line.
  The CLI has no command to record an owner ruling on membership.

## Dismissed findings

None.

## Coverage & blind spots

Hermes-1 was the only independent reviewer in all seven rounds.
Codex-1 implemented cycles 1 to 4. Claude-1 implemented cycle 5 and is also the facilitator.

| Round | What hermes-1 checked | Result |
| --- | --- | --- |
| [01](round-01/hermes-1.md) | Compared the rewrite with the base across 11 rule maps. Tested five deliberate changes against the writing and verification checks. | Reported two major, five minor, and three nit findings. Later withdrew the first evidence for AC-1, AC-2, AC-6, and AC-9. |
| [02](round-02/hermes-1.md) | Repeated the acceptance checks. Compared 50 base restriction sentences across 11 files and ran 14 separate searches in the base. | Found two minor defects and one nit. |
| [03](round-03/hermes-1.md) | Checked 193 restriction entries and 27 changed lines outside the prior agreed edits. Examined 36 unflagged rows in context. | Found four defects. One unflagged row named the wrong file to edit. |
| [04](round-04/hermes-1.md) | Checked 45 repairs and compared all 720 rows in the inventory for actor, target, condition, and consequence. | Recorded 718 rows as `same` and two as `differs`. |
| [05](round-05/hermes-1.md) | Checked ten changed skill lines, three regenerated manifests, 17 changed map rows, and all 26 modal dispositions. Rechecked AC-1 through AC-9. | Reported zero findings. Of the 720 inventory rows, 697 retained identical map rows and candidate lines. The reviewer carried their prior results forward. |
| [06](round-06/hermes-1.md) | Reproduced the `git branch -d` defect on Git `2.56.1` and Apple Git `2.54.0`. Audited all six skills for branch-deletion defects. Tested four cases step by step and checked `FINAL.md` limits. | Reported one `MAJOR` defect (`skills/parley-worktrees/SKILL.md` §3.8 and `Quick reference`) and one `MINOR` finding (`CHANGELOG.md` date and bullet). A facilitator test then showed the unchained block fails as one script. This consensus fixes it with `&&` and preserves the local-only scope of `Quick reference`. |
| [07](round-07/hermes-1.md) | Compared the three changed skill files with the signed text, byte for byte. Ran the cleanup commands in 40 runs with two Git versions. Checked the changed map rows, the screens, the cycle 5 record, and AC-1 to AC-9. Confirmed that 239 other tracked files are byte-identical to `6bbf452`. | Reported zero findings and two advisory notes. |

Facts at `6cdc6ed` from the evidence file `tools/ac-evidence-6cdc6ed.txt`, which hermes-1 reproduced in round 07:
406 Node tests pass, 54 Python tests pass, six manifests pass, and `map-check.py` finds zero integrity problems in 1,984 rows.
The three screens give 117 tier-1 and 50 tier-2 restriction groups, 21 modal groups, and 42 token entries.
The screens and the checks give no verdict on meaning.

Limits:

1. **One reviewer and correlated agreement.** One model reviewed each round. Hermes-1 and claude-1 agreed the text of the cycle 5 fix in the cycle 5 consensus. Hermes-1 wrote the section 3.8 text. The quick reference text came from a counter-proposal of claude-1. Hermes-1 then reviewed the applied text. No third participant checked it.
2. **Concentration of roles in cycle 5.** Claude-1 was facilitator and implementer. It wrote the review brief and the tools that the reviewer used. Hermes-1 states that it read each tool and ran its own cleanup tests.
3. **Shell examples.** Rounds 01 to 05 compared the rewrite with the base text. They did not run the shell examples. That is how the base defect of `git branch -d` stayed until cycle 5. The other shell examples are not tested (first deferred follow-up).
4. **The case "ahead" is not fixed.** Section 3.8 at `6cdc6ed` deletes a remote branch with a commit that the local repository did not fetch. Base `47f0215` does the same. The quick reference deletes no remote branch.
5. **Shells and Git versions.** The cleanup tests ran on macOS with git 2.56.1 and Apple git 2.54.0. No test ran on Windows.
6. **No ASD-STE100 Issue 9 dictionary check.** No participant consulted the copyrighted dictionary. The STE claims are limited to the Appendix B working rules, the advisory `ste-measure.py`, and manual counts.
7. **Frozen files.** The check of the six frozen files used SHA-256 hashes, the registry digest, and three cited passages of `PDS.md`. No round reviewed their full text.
8. **Status outside `FINAL.md` section 5.** Ten map rows have the status `fixed-R06`. `IMPLEMENTATION.md` records this deviation and its authority.
9. **Release channels.** AC-10a to AC-10e are not verified. They belong to the release phase after this consensus.

## Release target

The reviewed commit is `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`. The tag `v2.22.0` must point to this commit (AC-10a).
The release has no CLI version and no core publication (`FINAL.md`, human gates).

## Signoffs

### Signoff: hermes-1 — 2026-12-12
Status: ❌ BLOCK
Notes: PRIMARY: Checked review/consensus.md at deck commit 0f9e6b518a36855b853ec7f3193ef2c49c6ca2a3 against review/round-07/hermes-1.md, review/consensus-cycle-05.md, organizer-notes.md, IMPLEMENTATION.md, FINAL.md, 00-prompt.md, tools/ac-evidence-6cdc6ed.txt, tools/*-6cdc6ed.txt, COOPERATION.md (Phase 7, Phase 8, section 15, Appendix B), parley protocol packet, parley status, parley consensus status, and Git history in both worktrees. PRIMARY: Frontmatter values (reviewed-commit 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43, base-commit 47f021549cc0f9ccbda0a9918c574361b3376d8a, deck-commit 57c026eb9ca07d9c46572c1dc9a5ac29ec5aade6, outstanding_agreed_fixes 0, closing_review_round 7, context_mode full, both hashes 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15), owner rulings, round-07 verdict, both advisory-note dispositions, both deferred follow-ups, AC-1 to AC-9 and screen totals (406 Node, 54 Python, 6 manifests, 1,984 map rows with 0 problems, 117/50, 21, 42), and release target match primary sources. PRIMARY: Blocking on two errors and one missing limit. (1) False statement at line 82 in the round-06 table row: 'This consensus fixes it with && and preserves the local-only scope of Quick reference.' That text was copied from consensus-cycle-05.md:476; this cycle-6 consensus has zero agreed fixes and fixes nothing (the cycle 5 consensus fixed it). (2) Inaccurate CLI symptom at line 63: 'parley status then reads the closed Phase 3 consensus.md as malformed'. Running parley status --dir . prints 'consensus=error', while parley status --dir . --idea addon-skills-ste100-alignment and parley consensus status --dir . addon-skills-ste100-alignment report 'Consensus: malformed' with 'line 500: unknown participant codex-1'. (3) Missing limit under Limits: round 07 did not re-audit the 239 untouched skill files, 10 untouched clause maps, or 377 unchanged rows of rule-maps/worktrees.md; it verified byte-identity and carried round-05 semantic results forward (review/round-07/hermes-1.md:292-302,349-350), and round 05 itself carried forward 697 of 720 round-04 rows. Also note for precision in Limit 2 that claude-1 wrote tools/cleanup-cases.py, tools/screen-quotes-check.py, tools/ac-evidence.sh, and the screen scripts, while hermes-1 read each tool and ran its own 40-run cleanup matrix, independent screen runs, and ac-evidence.sh.
Counter-proposal (required if ❌): Keep all frontmatter, Owner rulings, Result of review round 07, Agreed fixes, Dismissed findings, and Release target unchanged. Apply three exact edits to review/consensus.md: (1) Line 63: replace '`parley status` then reads the closed Phase 3 `consensus.md` as `malformed`, because codex-1 is not in that line.' with '`parley status --dir .` then prints `consensus=error` for this idea, and `parley status --dir . --idea addon-skills-ste100-alignment` and `parley consensus status --dir . addon-skills-ste100-alignment` report the closed Phase 3 `consensus.md` as `malformed` (`line 500: unknown participant codex-1`), because codex-1 is not in that line.' (2) Line 82: replace 'This consensus fixes it with `&&` and preserves the local-only scope of `Quick reference`.' with 'The signed cycle 5 consensus ([consensus-cycle-05.md](consensus-cycle-05.md)) fixed it with `&&` and preserved the local-only scope of `Quick reference`.' (3) Under Limits (after line 100), add Limit 10: '10. **Carry-forward scope in round 07.** Round 07 verified byte-identity across the 239 untouched skill files, the 10 untouched clause maps, and 377 unchanged rows of `rule-maps/worktrees.md` (170 shifted line numbers only). It carried round-05 semantic results forward without re-auditing unchanged prose; round 05 likewise carried forward 697 of 720 round-04 inventory rows.'
