---
idea: excluded-known-signer
review-cycle: 1
drafted-by: codex-1
date: 2026-12-13
reviewed-commit: e40bb0b75941723ae58a746d14e6a4749a85b3d9
outstanding_agreed_fixes: 12
blocked: false
---

## Agreed fixes

`PRIMARY` Source for F-01 through F-11 is `review/round-01/hermes-1.md`. Use the reviewed commit for all code locations.

- `DERIVED` **F-01 [CRITICAL] Capture obligations on every applicable merge edge.**
  `PRIMARY` In `internal/protocol/manual_membership.go:888-896,2070-2104`, `lineage` carries the longest transition list forward, but only `boundaries[c]` triggers capture.
  `DERIVED` An ordinary merge can therefore inherit the departure without checking the evidence from its other parent.
  `DERIVED` Compare each applicable parent's roster with the child roster. Capture each departing member's obligations from that parent's decision state before processing the child.
  `DERIVED` Keep protection for existing archives. Deduplicate the same filing across parents. Preserve distinct veto occurrences.

  `DERIVED` Use the two-parent fixture from F-01, with both current signers present and no disposition.
  `DERIVED` Assert `TriageBlocked`, no document errors, and exactly the expected veto and finding in `Summary.Retained`.
  `DERIVED` Check their IDs, kinds, and paths. Reverse the parent order and require the same result.
  `DERIVED` Run the new test against the reviewed code first. Require failure on the reported `ready` result, then require a pass with the fix.

- `DERIVED` **F-02 [CRITICAL] Discover records once per status sweep.**
  `PRIMARY` I timed `parley status --dir .` with `GIT_TRACE2_EVENT` on this deck with 111 idea directories and zero working records.
  `PRIMARY` Version 1.57.0 took 0.66 s with zero Git processes.
  `PRIMARY` The branch binary took 10.19 s with 1,393 Git processes.
  `PRIMARY` The trace contained 1,044 `rev-parse`, 348 `ls-files`, and one `log` command.
  `PRIMARY` The binary identified its revision as `2ce448f457eb15020570e65f6bcae14e114d4e90`.
  `PRIMARY` `git diff --name-only 2ce448f e40bb0b` lists only `organizer-notes.md`.
  `PRIMARY` The facilitator also counted 1,393 Git processes. See `organizer-notes.md:255-262`.

  `PRIMARY` `internal/protocol/manual_membership.go:321-358` runs four probes before a cache hit.
  `PRIMARY` `internal/consensus/consensus.go:114,601-621` reads the workspace again and calls `QuotaMembers` twice on the legacy path for a present decision.
  `PRIMARY` The status loop and run lookups also read the workspace. See `internal/app/app.go:740,797,816,1673-1675` and `internal/runstate/runstate.go:594-624`.
  `DERIVED` **Open question 1.** Use one workspace result per command or refresh. Pass its idea and membership data to consensus and run lookups.
  `DERIVED` Combine the repository probes. Query the index once and record path history once. Check working files directly.
  `DERIVED` Validate each recorded idea once per sweep. For a single idea, resolve the canonical recorded directory first, including deleted directories, then apply legacy alias lookup.

  `DERIVED` This choice requires small changes at the app and runstate callers beyond the file list in `FINAL.md` section 9.
  `DERIVED` Limit reuse to one sweep because a new read must see live edits at the same HEAD.
  `DERIVED` Start each mutation with fresh evidence and repeat the required checks under its lock.
  `PRIMARY` `openManualRepo` requests an unrestricted Git log (`internal/protocol/manual_membership.go:466-515`).
  `PRIMARY` `loadTrees` visits every commit and `tree` decodes raw Git tree entries (`internal/protocol/manual_membership.go:546-569,770-825`).
  `DERIVED` Remove the binary tree decoder. Use Git's path-limited tree or diff output for entries and modes. Keep batch reads for required blobs.
  `DERIVED` Read changed idea trees and relevant inbox evidence, including archived relays. Retain the actual parent graph, merge edges and cited commits for ancestry checks.
  `DERIVED` A path-simplified parent list cannot establish first filing or preserve all merge evidence under `FINAL.md:275-290`.

  `DERIVED` Measure fresh CLI processes on the same host. Count Git invocations and report elapsed time for three serial runs per deck.
  `DERIVED` Require at most three Git processes and less than 1.0 s per sweep on the zero-record deck.
  `DERIVED` Require less than 1.5 s per sweep with the single `addon-skills-ste100-alignment` backfill from review section 2.
  `DERIVED` Compare triages, signers, and errors before and after the optimization. Check index-only records, deletions, live edits, unshallowing, and third-parent history.
  `DERIVED` Run these checks through workspace status and single-idea status. Check a second refresh in the same process after a live edit.

- `DERIVED` **F-03 [MAJOR] Validate all bytes appended to a protected decision.**
  `PRIMARY` `ArchivedDecision` checks the first added header and parsed vote fields, but the parser skips unrecognized lines (`internal/protocol/signoff_parse.go:52-83,111-128`).
  `DERIVED` Parse the entire suffix at a protected append or reopen. Allow separators, valid headers, and their defined fields.
  `DERIVED` Reject stray text, new sections, duplicate fields, and incomplete blocks. Check eligibility at filing and preserve the ordinary legacy parser.
  `DERIVED` Test valid consecutive signoffs, a later heading, prose inside a block, and a repeated status field.
  `DERIVED` Exercise active and archived decisions. Require `malformed` on each invalid suffix and byte-identical files after append refusal.

- `DERIVED` **F-04 [MAJOR] Accept separator whitespace after a protected vote.**
  `PRIMARY` At `internal/protocol/signoff_parse.go:111-120`, a nonempty whitespace suffix becomes an empty header and fails `signoffHeader.MatchString`.
  `DERIVED` After newline normalization, allow a whitespace-only suffix at a legal line boundary. Keep the exact CLI reason delimiter check.
  `DERIVED` Append one blank line to the filed vote. Require the same triage, signoffs, and retained obligations as before.
  `DERIVED` Cover spaces, tabs, LF, CRLF, and a base without a final newline. Reject additions that extend the last field on its line.

- `DERIVED` **F-05 [MAJOR] Report syntax errors on the requested decision and identify the affected historical vote.**
  `PRIMARY` `advanceDocuments` uses the first protected vote to identify the voter in a changed document (`internal/protocol/manual_membership.go:1898-1905,1971-1984`).
  `PRIMARY` Lines 2384-2416 put syntax errors for all decisions in `m.Errors`.
  `PRIMARY` `recordedStatus` applies that list to either target (`internal/consensus/consensus.go:153-179`).
  `DERIVED` Validate syntax on the requested decision with the existing document validator. Preserve the correct line and the status, notes, or counter-proposal diagnostic.
  `DERIVED` Compare every protected occurrence at its original position. Report the first affected block for a changed prefix and name each lost vote without a verified archive.
  `DERIVED` Keep genuine historical integrity errors effective across protected decisions, including signed FINAL. Check for a lost vote before returning a missing-file error.

  `DERIVED` Put an invalid current signoff in each target in turn. Require its normal syntax error only on that target.
  `DERIVED` Check the other target both present and absent. An untouched historical voter must receive no error.
  `DERIVED` Remove the second of two protected voters. Require `missing historical signoff for d`. Alter its block separately and require its header line and ID.

- `DERIVED` **F-06 [MAJOR] Give mutations the same membership error as status.**
  `PRIMARY` Draft, append, finalize, and reopen call `RecordManual` before `findIdea` (`internal/consensus/consensus.go:216,297,417,534`).
  `PRIMARY` `RecordManual`, `ProjectionLock`, and finalize call `InspectQuota`, which opens the prompt (`internal/membership/revision.go:20-26`, `internal/membership/lock.go:89-97`, `internal/protocol/quota.go:29-41`).
  `DERIVED` Apply mixed-store detection first. Route a detected manual record through manual validation before quota import, projection locking, or quota close checks.
  `DERIVED` Include the projection lock in this fix. It repeats the same prompt read after the import check.
  `DERIVED` Test all four mutations against status with the prompt removed, then with the directory removed.
  `DERIVED` Require `manual membership: prompt differs from recorded membership` and `manual membership: history changed`, respectively. Compare the tree before and after each refusal.
  `DERIVED` Retest quota-only mutations and mixed-store refusal.

- `DERIVED` **F-07 [MAJOR] Preserve eligible votes when their author returns.**
  `PRIMARY` `Effective` filters by last admission and the duplicate check groups votes by admission period (`internal/protocol/manual_membership.go:1779-1795,2337-2343,2401-2412`).
  `PRIMARY` `TestManualApprovalAfterReturn` expects an extra acceptance on the same decision (`internal/consensus/manual_membership_test.go:979-1001`).
  `PRIMARY` `FINAL.md:417-426` says “Apply a verified owner disposition once to that occurrence” and “Leave every other veto and reservation effective.”
  `PRIMARY` `COOPERATION.md:811` says “An excluded participant's filed signoffs, ❌s, `DISPUTED` claims and findings survive.”
  `DERIVED` **Open question 2. SELF-CORRECTION.** I withdraw “The reader counts votes from the current membership period” in `IMPLEMENTATION.md:33`.
  `DERIVED` The fresh-signoff requirement applies to a disposed veto.
  `DERIVED` A valid acceptance or reservation still counts on its original decision after return.

  `DERIVED` Remove `lastAdmission` and the admission-period duplicate exception. Exclude only the disposed veto occurrence from effective votes. Keep filing-time eligibility and all raw signoffs.
  `DERIVED` Change the return test to require `ready` for the acceptance and `reserved` for the reservation. Require duplicate append refusal without a byte change.
  `DERIVED` Keep the disposed-veto control in `TestManualVetoOccurrenceAndReturn`. Require `partial` until a fresh eligible vote and `blocked` for a new veto.
  `DERIVED` Keep the absence-period and pre-admission refusal tests.

- `DERIVED` **F-08 [MINOR] Preserve the duplicate key in the committed implementer error.**
  `PRIMARY` `implementer` converts the duplicate-key error `manualField(k)` from `manualMeta` to `manualDrift` for both sources (`internal/protocol/manual_membership.go:612-638,1429-1463`).
  `DERIVED` Return the committed parse error directly. Use the drift diagnostic for a bad live projection after the committed source passes.
  `DERIVED` Test duplicate `implementer` and `drafted-by` in the selected committed `IMPLEMENTATION.md` and fallback `FINAL.md`.
  `DERIVED` Require `manual membership: invalid field implementer` or `manual membership: invalid field drafted-by`. Repeat with a live-only edit and require the drift error.

- `DERIVED` **F-09 [MINOR] Exclude verified CLI reopen reasons from vote capture.**
  `PRIMARY` `decisionFiles` parses the entire archive and `advanceDocuments` skips unsigned predecessors before it checks replacement bytes (`internal/protocol/manual_membership.go:1818-1822,1917-1923,1946-1969`).
  `DERIVED` Verify CLI archives at first appearance, including replacements of unsigned decisions. Capture votes only from the verified decision bytes.
  `DERIVED` For an archive present at kickoff, seek its committed source and check the exact suffix against that source.
  `PRIMARY` `FINAL.md:342-349` requires one verified boundary and protects literal headings inside a signed decision.
  `DERIVED` A unique heading alone cannot prove where signed text ends.
  `DERIVED` If the boundary affects a vote and lacks proof, require `malformed` and identify the ambiguous block at its header line.
  `DERIVED` Test an unsigned predecessor and a verified pre-existing archive with signoff text in the reason. Require no veto from either reason.
  `DERIVED` Test a kickoff archive without a provable boundary, a literal heading in signed text, and a genuine veto before a verified delimiter.

- `DERIVED` **F-10 [MINOR] Recognize explicit clean sections in a strict closing review.**
  `PRIMARY` `admission` uses `retainedFinding.MatchString(raw)`, which accepts any title after a severity tag (`internal/protocol/manual_membership.go:1648`, `internal/protocol/quota_retained.go:19`).
  `PRIMARY` At `7231049`, `addon-skills-ste100-alignment/review/round-07/hermes-1.md:315-317` contains `### [CRITICAL] None` and `No critical findings.`
  `PRIMARY` The driver ignores a bare `<title>` placeholder but treats `None` as a concrete title (`internal/driver/impl.go:525-530`).
  `DERIVED` For manual strict-close evidence, read the heading and its section body. Accept explicit `None` or `None.` with an empty body or a matching no-findings statement.
  `DERIVED` Ignore a bare template placeholder with no substantive content. Keep empty severity titles and sections with substantive findings blocking.
  `DERIVED` Test the four clean sections from the historical file. Add controls for a real NIT, a placeholder with issue details, and contradictory text under `None`.
  `DERIVED` Keep the existing quota capture predicate.

- `DERIVED` **F-11 [NIT] Test the closing review bytes at execution.**
  `PRIMARY` `admission` tests `pinned != reviewRaw` (`internal/protocol/manual_membership.go:1522-1528`).
  `PRIMARY` `TestManualCompletedSubstitution` writes only the execution record between R and E (`internal/consensus/manual_membership_test.go:284-298`).
  `PRIMARY` Its `blocked` case selects an earlier invalid review as R.
  `DERIVED` Keep the closing review at commit R valid. At completion commit E, change only its prose and preserve valid signoffs and closing metadata.
  `DERIVED` Require `manual membership: invalid admission for claude-1`. Accept the identical-blob control. Disable only the equality check and require the new test to fail.

- `DERIVED` **Review size assessment, item 2 [MINOR, assigned by codex-1]. Remove the free-text permanent-departure rule.**
  `PRIMARY` `changes` applies one English phrase match to each departing ID mentioned in the decision (`internal/protocol/manual_membership.go:1285-1294,1342`).
  `PRIMARY` The manual change schema contains no permanence field (`FINAL.md:39-47`).
  `PRIMARY` Section 5 establishes permanent dropout from recorded participant failure (`COOPERATION.md:811`).
  `PRIMARY` `quota.History.Dropped` checks the candidate ID and recorded rule in kickoff or automatic batches (`internal/quota/dropout.go:64-96`).
  `DERIVED` Remove `permanentDeparture` and its prose-derived state. Refuse mixed stores first.
  `DERIVED` Check the accepted lineage for prior quota dropout evidence. Apply `History.Dropped` to validated history for the same idea and agent.
  `DERIVED` Reject the return if that history proves permanent dropout. Reject an incomplete history that cannot establish eligibility.
  `DERIVED` Require distinct owner authority and valid admission evidence for an ordinary manual return.
  `PRIMARY` `FINAL.md:155-157` assigns the meaning of the selected option to independent review.
  `DERIVED` Replace the keyword fixture with an authorized manual return whose earlier ruling mentions another agent's dropout. Require successful admission.
  `DERIVED` Test refusal of a proved permanent dropout after policy downgrade and at kickoff. Check mixed-store refusal and a return with missing authority.

`PRIMARY` `git diff --numstat bef2f57..e40bb0b -- internal/ .github/` reports `2437 0` for `internal/protocol/manual_membership.go`.
`DERIVED` Reduce that file through F-02, F-05, F-07, F-09, and the free-text rule removal. Put suffix parsing beside the shared signoff parser.
`DERIVED` Keep strict decode, authority chronology, and all-parent lineage checks in the file assigned by `FINAL.md` section 9.
`DERIVED` Report the resulting size and diff in the fix-up. A file split alone would retain the same excess work.

## Deferred follow-ups

`DERIVED` None.

## Dismissed findings

`DERIVED` None.

## Coverage & blind spots

`PRIMARY` `git ls-files parley-deck/ideas/excluded-known-signer/review/round-01` lists only `hermes-1.md`.
`PRIMARY` Hermes-1 was the sole reviewer for F-01 through F-11.
`PRIMARY` As implementer, I traced each finding in the reviewed source and repeated the zero-record status measurement.
`PRIMARY` Review sections 1 through 4 record targeted package tests, a historical backfill, merge cases, and selected test mutations.
`PRIMARY` Review section 2 records a one-record status time of 53.53 s on the backfill fixture specified in F-02.
`PRIMARY` The review records no timed TUI refresh, concurrent-edit test during refresh, or Windows runner result.
`DERIVED` The Phase 8 checks must distinguish a clean result from stale evidence and verify the F-01 and F-11 tests against the unfixed behavior.

`PRIMARY` `parley protocol packet --dir . --phase 7 --track deliberation --idea excluded-known-signer` returned `context_mode: full` with no fallback reason.
`PRIMARY` Both `source_sha256` and `packet_sha256` were `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.

## Signoffs

### Signoff: codex-1 — 2026-12-13
Status: ✅ ACCEPT
Notes: `DERIVED` I accept the 12 fixes for cycle 1. This includes preservation of eligible votes after return and the measured status targets.

### Signoff: hermes-1 — 2026-12-13
Status: ✅ ACCEPT
Notes: `PRIMARY` Checked F-01 through F-11, the two out-of-spec additions, and section 7 size items in `review/consensus.md` against `review/round-01/hermes-1.md`, `FINAL.md:417-426`, and `COOPERATION.md:811`. `DERIVED` All 11 findings and item 2 of section 7 appear under `## Agreed fixes`; none is deferred or dismissed. `DERIVED` F-02 sets exact targets: at most 3 Git processes and under 1.0 s on zero records, and under 1.5 s on the one-record backfill. `DERIVED` F-07 withdraws Reviewer check 1 and preserves eligible votes after return. `DERIVED` Agreed fixes for F-01, F-03 through F-06, F-08 through F-11, and permanent-dropout removal match or exceed the review protections. `DERIVED` Fix-up proceeds in Phase 8; re-review checks the resulting code and measurements.
