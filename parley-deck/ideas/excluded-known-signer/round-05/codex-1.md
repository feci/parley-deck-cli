---
agent: codex-1
idea: excluded-known-signer
round: 5
date: 2026-12-12
responding-to: [hermes-1/round-04, hermes-1/consensus-draft-2]
---

## User direction

`PRIMARY` The ruling in `parley-deck/inbox/user-to-claude-1_excluded-known-signer_round-05-ruling.md` records this selection.

> Question: "Idea excluded-known-signer (oprava CLI pre PR 89): codex-1 zablokoval aj druhý návrh konsenzu, tentoraz so 6 novými bodmi, a protokol už nepovoľuje ďalšie kolo bez tvojho rozhodnutia. Ako pokračovať?"
> Selected: **"Kolo 05, píše codex-1 (Recommended)"**. The option read: "Codex-1 sám napíše tretí návrh z druhého návrhu a svojich 6 bodov, hermes-1 každý bod overí a podpíše. Dva behy agentov. Väčšina bodov sa podľa môjho čítania týka pravidiel, ktoré záznam prvej idey aj tak potrebuje. Ak príde tretí blok, vrátim sa k tebe."

`PRIMARY` Translation of the question: "Idea excluded-known-signer (CLI fix for PR 89): codex-1 blocked the second consensus draft too, this time with 6 new points, and the protocol permits no further round without your decision. How to continue?"
`PRIMARY` Translation of the selection: "Round 05, codex-1 writes". Translation of the option: "Codex-1 itself writes the third draft from the second draft and its 6 points, hermes-1 checks each point and signs. Two agent runs. In my reading, most of the points are about rules that the record of the first idea needs in any case. If a third block comes, I return to you."

## Position changes since round 4

`PRIMARY` My BLOCK and counter-proposal appear in `round-04-consensus-aborted-01.md:760-763`.
`DERIVED` I retain the six parts in their original order.
`DERIVED` Parts 7 through 10 add decisions from my review of draft 2.
`PRIMARY` The Phase 3 deliberation packet returned `context_mode: full` with no fallback reason.
`PRIMARY` Its source and packet SHA-256 both equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`PRIMARY` I used the installed CLI, source reads, temporary fixtures, and committed Git objects for the checks below.
`DERIVED` I specify regression tests for implementation. The temporary fixtures exercise the current CLI and Git behavior.
`PRIMARY` The fixture CLI was `parley 1.57.0`.

## Responses to others

### @hermes-1

`PRIMARY` Your round-04 file accepted twelve points as written and revised point seven of thirteen.
`DERIVED` I accept the measured prevalence of prompts without a facilitator key. It does not establish the recipient of an individual ruling.
`DERIVED` I retain the shared parser, strict ancestry, historical vote checks, dedicated store, and the two post-release commits.
`DERIVED` Parts 1 through 6 resolve my second BLOCK. Parts 7 through 10 address further defects.
`DERIVED` Each section reference below names the archived second draft. First-idea paths next to commit IDs are relative to its idea directory.

#### 1. Relay recipient

`PRIMARY` Draft 2, section 3, lines 204-209, admits any current participant when the prompt omits `facilitator:`.
`PRIMARY` Read `COOPERATION.md:273-276`. It defines the top-level `organizer:` field and calls `roles:` advisory.
`PRIMARY` Run `sed -n '5,10p' parley-deck/ideas/unified-tui-home/00-prompt.md`. The prompt lists three participants and puts the facilitator label in a lens.
`DERIVED` A participant list or lens cannot prove who received the ruling. Use the committed top-level declarations for manual records.
`DERIVED` Match both the filename recipient and `to:` to the declared facilitator. If absent, require one declared organizer who belongs to the ruling-time roster.
`DERIVED` Reject missing proof, invalid IDs, duplicate declarations, or conflicting declarations with `manual membership: invalid owner authority`.
`DERIVED` Test an external declared facilitator, a matching participant organizer, a different current member, advisory text alone, duplicate keys, and conflicting IDs.
`PRIMARY` At `fcc759a:00-prompt.md` and `e4613b2:00-prompt.md`, the first idea declares `facilitator: claude-1`.
`DERIVED` Both first-idea relays need recipient verification. The fallback and its refusal cases protect other ideas.

#### 2. One decision for each roster change

`PRIMARY` Draft 2, section 3, lines 214-222, tests ancestry against the current change. Section 5, lines 299-304, omits the preceding change.
`PRIMARY` In a temporary Git repository I committed an owner passage, a removal, an authorized return, and an unchanged copy in a later tree.
`PRIMARY` Comparing `git rev-parse <first>:decision.md` and `git rev-parse <later>:decision.md` returned the same blob.
`DERIVED` Use the first filing of the distinct owner decision on the accepted lineage. A copy, archive, later citation, or new relay of that decision retains its origin.
`DERIVED` For the first change, permit a ruling at or after kickoff. For each later change, require a ruling after the preceding transition.
`DERIVED` Permit equality only for a distinct ruling at that transition that explicitly authorizes the next change from its resulting roster.
`DERIVED` For retrospective entries, apply this test to the original selection. Keep the existing relay and publication order.
`DERIVED` Reject ambiguous origin, stale authority, and reuse with `manual membership: invalid owner authority`.
`DERIVED` Test removal, authorized return, and another removal. Try the original ruling directly, at a later tree, and in a new relay.
`DERIVED` Accept a fresh matching decision, including identical words in a separately documented ruling. Test both outcomes at the preceding transition.
`PRIMARY` In the first idea, `git log --reverse -G '^participants:' 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md` identifies kickoff and one change.
`DERIVED` The first record uses the original ruling at `fcc759a`. Repeated removal needs a separate fixture.

#### 3. Full quorum for a completed substitution

`PRIMARY` Draft 2, section 4, lines 273-281, accepts two named votes without testing the entire review quorum.
`PRIMARY` In a temporary deck I copied `parley-deck/COOPERATION.md` and created `ideas/probe` under that deck.
`PRIMARY` The `00-prompt.md` for `probe` declared deliberation and participants `[s, r, t]`. The execution record named `s` as implementer.
`PRIMARY` The review had `idea: probe`, `blocked: false`, zero outstanding agreed fixes, and ACCEPT blocks for `s` and `r` under `## Signoffs`.
`PRIMARY` I ran `parley consensus status --dir "$root" --review --json probe`. It returned `partial` with `missing: ["t"]`.
`PRIMARY` After `parley consensus signoff --dir "$root" --review --agent t --status accept probe`, status returned `ready`.
`DERIVED` Read both complete committed artifacts. Compute the required voters from the review tree and the provisional admission at the transition.
`DERIVED` Require every track-required vote plus the successor and a different eligible reviewer. Apply filing eligibility, document validation, and applicable hand-run close conditions.
`DERIVED` Use only pinned data. Grant membership after the check. Reject partial, malformed, blocked, unrelated, or non-closing evidence with `manual membership: invalid admission for <agent>`.
`DERIVED` Test the three-signer fixture, all tracks, duplicate votes, open fixes, the strict close gate, and mismatched execution evidence.
`PRIMARY` In the first idea, `4425038:review/consensus.md` has two outstanding fixes and a BLOCK. At `7231049` both required participants accept the closing review.
`DERIVED` The first record needs this admission. A third required signer is a separate regression.

#### 4. Reopen bytes and effective vetoes

`PRIMARY` Draft 2, section 6, lines 353-359, compares the archive to the departure. Section 7, lines 394-395, omits the active vote after disposition.
`PRIMARY` In the same temporary layout I used a design prompt with `[a, b, c]`. I saved a decision with a valid plain BLOCK from `a`.
`PRIMARY` I appended with `parley consensus signoff --dir "$root" --agent b --status accept probe` and saved the resulting bytes.
`PRIMARY` I ran `parley consensus reopen --dir "$root" --reason 'Check appendix.' probe`. The archive equalled the second copy plus the CLI suffix.
`PRIMARY` The first copy plus that suffix differed. `internal/consensus/consensus.go:1206-1226` applies only quota dispositions to effective votes.
`DERIVED` Verify the departure prefix, every later block at filing, and the complete decision at reopen. Compare normalized bytes before stripping a verified CLI suffix.
`DERIVED` Keep the historical decision separate from its replacement. Apply each verified manual veto disposition to its exact historical occurrence before triage.
`DERIVED` Keep original signoffs in `Summary.Signoffs`. A disposed veto supplies no vote for a returned member.
`DERIVED` A changed, ineligible, or replayed block gives `line N: unrecorded historical signoff for <agent>`. A lost vote gives `missing historical signoff for <agent>`.
`DERIVED` Both results are `malformed`. An unverified disposition entry gives `manual membership: invalid disposition for <id>`. An open veto gives `blocked`.
`DERIVED` Test a later eligible append, changed or missing bytes, a forged suffix, an active disposed veto, a fresh vote after return, and a second independent veto.
`PRIMARY` Run `git -C ../addons-ste100 diff --name-status e4613b2^ e4613b2 -- parley-deck/ideas/addon-skills-ste100-alignment/review`. It shows an exact archive rename.
`PRIMARY` The first idea already archived the veto before departure. Its source and archive have blob `5272316ce53cc9ff50c8307ea060c45f0a4b66cb`.
`DERIVED` The first record needs archive capture and disposition. It has neither the later append after departure nor a disposed active veto.

#### 5. Check reviewers before append

`PRIMARY` Draft 2, section 6, lines 360-366, lists the pre-write checks but omits section 4's reviewer comparison.
`PRIMARY` Read `internal/consensus/consensus.go:318-345`. The append validates with `currentIDs`, opens the file, writes the block, and then calls `Status`.
`PRIMARY` In a standard-track temporary deck, the roster was `[s, r]`, the implementer was `s`, and only `s` signed.
`PRIMARY` The installed CLI returned `partial` with `r` missing. Changing only the live implementer to `r` yielded `ready`.
`DERIVED` Run the same pinned-versus-live voter comparison in status and append. In append, check under the append lock before opening the consensus for writing.
`DERIVED` Return `manual membership: prompt differs from recorded membership` directly. Require byte-identical consensus content after refusal.
`DERIVED` Test standard and fast reviews, both implementer sources, and the unresolved-implementer fallback. Compare all bytes before and after each refused append.
`PRIMARY` The first idea declares `track: deliberation` at `7231049:00-prompt.md`.
`DERIVED` The reviewer-drift refusal protects standard and fast reviews.

#### 6. Observable acceptance checks

`PRIMARY` Draft 2, section 11, lines 507-519, expects named PASS output and can return success after an earlier failed diff.
`PRIMARY` Run `go help testflag` and read `-v`. It enables output for passing tests.
`PRIMARY` For a shell-only fixture, run `bash -c 'for result in 1 0; do (exit "$result"); done'`. I observed exit 0.
`PRIMARY` After I added `set -e` before the loop, the same shell returned exit 1.
`DERIVED` Add `-v` to AC-2. Run the entire AC-3 script in one shell with `set -e` as its first command.
`DERIVED` These changes add no CLI diagnostic. Require both named PASS lines and exit 0 for AC-2.
`DERIVED` Require exit 0 and empty diff output for AC-3. A changed path causes a nonzero exit at that diff.
`PRIMARY` I ran the exact AC-3 block on the worktree and a clean temporary Git fixture. Both returned 0.
`PRIMARY` Edits to the first protected path, first slug, and a non-final slug each returned 1.
`DERIVED` Test a change to the first protected path, a change to a non-final slug, and a clean tree.
`DERIVED` These checks protect implementation acceptance and PR 89 verification. They do not add fields to the first record.

#### 7. Original ruling for a retrospective veto disposition

`PRIMARY` Draft 2, section 3, line 206, refers to an earlier ruling. Section 12, line 564, supplies only two later review passages.
`PRIMARY` Use `git -C ../addons-ste100 show e4613b2:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md`, lines 41-51, for the original selection.
`PRIMARY` The next independent review appears at `0989105:review/round-06/hermes-1.md:27-34`. The repair evidence appears in round 07.
`PRIMARY` The proposed relay follows both reviews. A snapshot of both reviews at `7231049` establishes their content but does not identify the original ruling commit.
`DERIVED` Use the existing `Disposition.evidence` array. For a retrospective veto, bind its first passage to the original ruling at first filing.
`DERIVED` Check the receiver at that commit. Bind the next independent artifact and repair proof separately. A retrospective relay can follow those artifacts.
`DERIVED` Reject absent or mismatched original, quote, order, or independent proof with `manual membership: invalid disposition for <id>`.
`DERIVED` Reject an invalid relay recipient or selected answer with `manual membership: invalid owner authority`.
`DERIVED` Test the first record with all three passages. Remove the original, substitute a later echo, change the recipient, and omit repair evidence separately.
`DERIVED` The first idea needs this rule for its archived cycle-5 veto. The ordinary prospective veto path still uses the original relay.

#### 8. Every merge parent

`PRIMARY` Draft 2, section 5, lines 305-316, compares two parents. Its blind-spots list identifies three-parent merges at line 691.
`PRIMARY` I used `git commit-tree` to make three children of one kickoff. Two branches preserved the roster.
`PRIMARY` The third changed `[a,b,c]` to `[a,b]` and back in separate commits. I created a merge with one `-p` per branch tip.
`PRIMARY` `git show -s --format=%P` listed three parents. A path log from kickoff to the third tip counted two changes.
`DERIVED` Compare all parent histories that carry the idea, including prior record deletions. Require one compatible maximal history across all parents.
`DERIVED` Check the merge result against it. Include a new transition at the merge itself when the merged roster changes.
`DERIVED` Reject divergent prompt histories with `manual membership: invalid roster transition`. Reject record prefix conflicts or loss with `manual membership: history changed`.
`DERIVED` Test unique history on parent three, divergence only on parent three, and loss of its record. Reorder the parents and require the same result.
`PRIMARY` `git -C ../addons-ste100 rev-list --min-parents=3 --count 91e2f2d^..7231049` returned `0`.
`DERIVED` This protects other Git histories.

#### 9. Lookup of a recorded idea by directory

`PRIMARY` Draft 2, section 4, lines 232-234 and 282-289, requires a live slug check but leaves selection by the live slug in place.
`PRIMARY` Read `internal/protocol/workspace.go:347-371` and `internal/consensus/consensus.go:551-564`. They select the prompt slug before the membership read.
`PRIMARY` In a temporary deck I set `ideas/probe/00-prompt.md` to `idea: alias` and created an empty signoff section in `ideas/probe/consensus.md`.
`PRIMARY` The installed CLI returned `idea "probe" not found` for `probe` and selected `ideas/probe/consensus.md` for `alias`.
`DERIVED` For a detected manual record, resolve the canonical directory before a legacy slug lookup. Use its basename in the workspace error row.
`DERIVED` Refuse a live slug mismatch with `manual membership: prompt differs from recorded membership`. Expose no participants on error.
`DERIVED` Test lookup by the real slug, a duplicate legacy alias, and a worktree edit to a valid record's prompt. Check the workspace row and zero writes. The recorded directory takes precedence over any legacy alias.
`PRIMARY` In the first idea the slug at `7231049:00-prompt.md` matches its directory.
`DERIVED` Directory-based refusal protects other snapshots and future edits.

#### 10. Filed votes in a signed FINAL

`PRIMARY` Draft 2, section 6, lines 333-341, captures votes in `FINAL.md` and then validates only two consensus paths.
`PRIMARY` `COOPERATION.md:229` specifies a signed, collapsed FINAL on the fast track. `internal/consensus/consensus.go:540-548` selects only the two consensus paths.
`PRIMARY` `internal/protocol/finalsections.go:92-105` checks the FINAL header and content. It does not check signoff eligibility.
`DERIVED` Apply the historical vote checks to a recorded idea's signed FINAL. Also check a formerly signed FINAL when its votes disappear.
`DERIVED` Keep evidence and votes separate for each physical decision. In a recorded fast idea, use the collapsed FINAL with a signoff section when the design consensus path is absent.
`DERIVED` Reject an ineligible or changed block with `line N: unrecorded historical signoff for <agent>`. Report a lost vote as `missing historical signoff for <agent>`.
`DERIVED` Both results are `malformed`. Test signed, unsigned, missing, and separate FINAL artifacts. Check the first append to a collapsed FINAL. Require the existing non-recorded behavior.
`PRIMARY` `git -C ../addons-ste100 show 7231049:parley-deck/ideas/addon-skills-ste100-alignment/FINAL.md` has no signoff header.
`DERIVED` This protects other ideas with a signed FINAL.

## New concerns / questions

`DERIVED` Parts 7 through 10 arose during this review. Their tests distinguish the first idea from other supported records.
`DERIVED` Runtime cost and the behavior of the proposed Go reader still need implementation evidence.
`PRIMARY` The owner assigned the independent round-05 check to hermes-1.

## Current proposal

`DERIVED` Adopt the ten decisions in draft 3. Use the existing record fields for all ten.
`DERIVED` Preserve the first idea's signed files and the existing corpus limit.
`DERIVED` Check each marked decision and its tests before the second signoff.
