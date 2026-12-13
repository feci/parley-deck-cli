---
idea: excluded-known-signer
status: complete
implementer: codex-1
started: 2026-12-12
branch: .#excluded-known-signer
head-commit: 373b147926473f2f1c315217c72a29d8a2b67c55
design-pr: n/a
implementation-pr: n/a
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Summary of work

The CLI reads manual membership from Git. It checks the original roster, each owner relay, and the evidence for each change. The consensus reader checks filed votes before it counts required signers. The append command checks the same evidence before it opens the file.

Codex-1 drafted consensus version 3 and implemented it. Hermes-1 owns the independent review.

## Implementation plan / checklist

- [x] Share the signoff parser. Check the CLI archive boundary with LF, CRLF, and an absent final newline.
- [x] Decode the record. Check the relay, Git history, transitions, admissions, and review evidence.
- [x] Connect quota, workspace, and mutation readers. Check mixed stores, canonical paths, and legacy behavior.
- [x] Check votes, archives, and dispositions on pinned trees. Check quorum and append failures on complete files.
- [x] Set the CI checkout depth. Add the section 10 Git fixtures and corpus tests.
- [x] Build and test each changed package after each step. Record AC-1 through AC-3. Record the CI and release gates.

## Deviations from FINAL.md

**Reviewer check 1. Returned signers.** Cycle 1 corrects the earlier interpretation. An eligible acceptance or reservation still counts after return. Only the disposed veto occurrence requires a fresh vote. The Phase 5 tests below record the earlier behavior. See F-07.

**Reviewer check 2. Archive delimiter.** FINAL.md lines 342 to 349 require a single boundary. A combined append and reopen can contain two possible delimiters after the committed base. The reader refuses that archive. A delimiter already inside the committed base stays part of the decision. `TestManualOpaqueReasonAndAmbiguousBoundary` and `TestManualSignoffArchiveBoundary` check both cases.

**Reviewer check 3. Removed directory.** FINAL.md lines 165 to 171 and 175 to 179 require directory lookup after record detection. A deleted directory has no live prompt row. The workspace reports the recorded basename with empty participants and a history error. A legacy alias cannot take its place. `TestManualRecordedSlugAfterDirectoryRemoval` covers this case. Cycle 1 applies the same error to draft, append, finalize, and reopen. See F-06.

**Reviewer check 4. Merge evidence.** FINAL.md lines 284 to 289 require one pre-change evidence tree and one publication history. On equal transition lists, the reader refuses a merge transition if the candidate idea trees differ. It also refuses identical entries first published at different commits on separate parents. Such an entry has two publication deadlines. Check `TestManualMergeParents` and `TestManualSeparateRecordPrefixes`.

**Reviewer check 5. Strict review evidence.** FINAL.md lines 236 to 240 require full-scope evidence at the reviewed revision. The reader checks the latest round, its independent reviewers, their scope, their findings, and the closing decision. A declared limited scope takes precedence over a reference to a future full review. The strict cases in `TestManualCompletedSubstitution` cover complete, limited-scope, stale-round, and unresolved-finding outcomes. Cycle 1 accepts explicit clean sections in the closing review. See F-10.

**Reviewer check 6. Obligation evidence.** FINAL.md lines 400 to 415 bind the ruling, quote, and repair to one issue. The reader checks committed passages, reviewer identity, issue references, and the recorded result. Independent review must still check the meaning of the selected option and evidence. See FINAL.md lines 155 to 157 and 866 to 868. The section 12 veto and dispute IDs keep their original values.

FINAL.md lines 405 to 415 require an independent author. The prompt designation and committed execution record can name different agents. The reader excludes both agents at the first filing of the evidence. It requires at least one source for the implementer. The `execution implementer` case in `TestManualFindingDisposition` checks this rule.

## Notes for reviewers

Use section 10 of FINAL.md as the test inventory. Check the first filing of each decision and the roster at that commit.
Check one-time use of each owner disposition against the earliest matching filing. The tests use local Git object IDs. `TestManualPublicationBoundary` checks equality with publication directly. A Git commit cannot contain its own final object ID.

Compare the first-idea fixture with the historical Git check under validation evidence. Review the parser for each form of owner selection used by the deck. Check the first filing when a relay repeats an earlier decision.

## Progress

- 2026-12-12 23:00Z. Recorded the plan and the three decisions before source edits.
- 2026-12-12 23:04Z. Shared the parser. The protocol and consensus tests passed.
- 2026-12-12 23:08Z. Started the record decoder. Two distinct filings produced the same disposition ID.
- 2026-12-12 23:13Z. Stopped implementation. The owner decision blocks the remaining items.

- Run 2. Withdrew the veto escalation after the reply from hermes-1.
- Run 2. Added record replay, admission proof, vote preservation, disposition checks, and pre-write validation.
- Run 2. Added Git fixtures and the live-deck tests. Set full checkout depth for macOS and Ubuntu.

- 2026-12-13 00:14Z. Completed the local checks. The host test and CI results remain open.

## Decision Log

Decisions by codex-1 on 2026-12-12 UTC:

1. Item 8. Keep historical vote checks on each signed FINAL. Use the collapsed target only for a recorded fast idea without design consensus. Require a signoff section. Finalize can validate an existing FINAL in place with the existing content checks.
2. Item 9. Resolve first filings on the accepted lineage. Use the cited snapshot to check the blob. An unchanged blob at a later commit can prove the content. The original filing supplies its date and roster.
3. Item 10. Track pre-existing archives separately from active decisions at departure. Preserve their complete normalized bytes at their paths. The original review tree already contains the five archives.

4. Run 2. Codex-1 and hermes-1 agree on path 0. Apply each verified owner disposition once to the earliest veto occurrence with that ID. Keep every later distinct occurrence open in `Summary.Retained`. Triage stays blocked. Reject duplicate disposition IDs with `manual membership: invalid disposition for <id>`. Version 1 has no second disposition for that ID.

## Surprises & Discoveries

The facilitator recorded release approval at 0d9b293. Release and PR 89 changes belong to later phases.

A round quoted `DISPUTED` with Markdown backticks. The independent design consensus also used backticks around the word. The quotation check accepts that rendering. It hashes the original line without an edit.

## Validation evidence

Each Go command used `GOCACHE=$PWD/.gocache`, `GOMAXPROCS=2`, and `GOFLAGS=-p=2`. Each command ran on its own.

**AC-1.** Build and vet exited 0 with empty output.

```bash
go build ./... && go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/...
```

**AC-2.** The verbose package command exited 1. The Darwin native crash test needs the host process check. The sandbox blocks that check. `PRIMARY` The host run at `2ce448f` passed all four AC-2 packages (`organizer-notes.md`, Phase 5, run 2). Both corpus tests passed across 89 design consensus files. They found zero status errors and the nine expected malformed ideas. The command output appears below.

```bash
go test -v ./internal/protocol ./internal/consensus ./internal/quota ./internal/membership -count=1 -p 2
```

**AC-3.** All ten protected-path diff commands exited 0 with empty output.

```bash
set -e
git diff --exit-code origin/main -- internal/consensus/consensus_gate_regression_test.go parley-deck/COOPERATION.md
for slug in integrate-parley-bidding-addon loop-engineering-research meta-protocol-change-devx-speed parley-design-skills protocol-restructure-appendices readme-skill-catalogue skills-cli-install-path sync-skill-protocol-fallback track-aware-driver; do
  git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"
done
```

`PRIMARY` **AC-4.** The checkout uses `fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}`. `PRIMARY` The push and pull request runs passed on macOS and Ubuntu.
`PRIMARY` The facilitator recorded both experimental Windows jobs in progress in `completion-evidence.txt`.

```text
run 49057321044 event=push headSha=fdc653ea8c7c6607c6d749084a35d2877656e2b2
  go build & test (windows-latest): status=in_progress conclusion= started=2026-12-13T02:37:41Z completed=0001-01-01T00:00:00Z
  go build & test (macos-latest): status=completed conclusion=success started=2026-12-13T02:37:42Z completed=2026-12-13T02:54:26Z
  go build & test (ubuntu-latest): status=completed conclusion=success started=2026-12-13T02:37:41Z completed=2026-12-13T02:42:37Z
run 49057325362 event=pull_request headSha=fdc653ea8c7c6607c6d749084a35d2877656e2b2
  go build & test (windows-latest): status=in_progress conclusion= started=2026-12-13T02:37:44Z completed=0001-01-01T00:00:00Z
  go build & test (macos-latest): status=completed conclusion=success started=2026-12-13T02:37:44Z completed=2026-12-13T02:55:03Z
  go build & test (ubuntu-latest): status=completed conclusion=success started=2026-12-13T02:37:44Z completed=2026-12-13T02:42:38Z
```

**AC-5.** The four checks on PR 89 are pending. They require the approved release and both backfill commits.

### Isolated historical check

A temporary repository used the original committed data at `7231049` and local fixture relays. The passages came from the section 12 Git objects. The new CLI produced these results. The temporary repository had its own index, branch state, and working files.

```text
exit 0
{'triage': 'partial', 'missing': ['claude-1'], 'errors': None, 'participants': ['hermes-1', 'claude-1'], 'retained_obligations': None}
exit 0
{'triage': 'ready', 'missing': None, 'errors': None, 'participants': ['hermes-1', 'claude-1'], 'retained_obligations': None}
```

### Regression checks

Before the cache fix, the same process reused shallow history after a full fetch. The regression test exited 1.

```text
--- FAIL: TestManualDiscoveryAfterUnshallow (0.34s)
    manual_membership_test.go:552: got [outsider], [outsider], <nil>; want manual membership: history changed
FAIL
FAIL	parley-deck-cli/internal/protocol	1.555s
FAIL
```

Before the independent-author check used the execution record, the implementer could resolve their own repair. The regression test exited 1.

```text
--- FAIL: TestManualFindingDisposition (0.30s)
    --- FAIL: TestManualFindingDisposition/execution_implementer (0.30s)
        manual_membership_test.go:927: <nil>
FAIL
FAIL	parley-deck-cli/internal/consensus	0.706s
FAIL
```

The reviewer-drift check ran with the previous consensus implementation through Go's `-overlay` option. It exited 1.

```text
--- FAIL: TestManualPinnedReviewers (0.74s)
    --- FAIL: TestManualPinnedReviewers/standard/IMPLEMENTATION.md (0.74s)
        manual_membership_test.go:581: <nil>
FAIL
FAIL	parley-deck-cli/internal/consensus	1.049s
FAIL
```

Before the membership-period check, the return test exited 1.

```text
--- FAIL: TestManualApprovalAfterReturn (0.68s)
    --- FAIL: TestManualApprovalAfterReturn/accept (0.34s)
        manual_membership_test.go:975: status: ready errors=[] missing=[] retained=[], err=<nil>; want partial
    --- FAIL: TestManualApprovalAfterReturn/reserve (0.34s)
        manual_membership_test.go:975: status: reserved errors=[] missing=[] retained=[], err=<nil>; want partial
FAIL
FAIL	parley-deck-cli/internal/consensus	1.153s
FAIL
```

### Parser checks

The parser test first failed to build (exit 1). The new package functions did not exist.

```text
# parley-deck-cli/internal/protocol [parley-deck-cli/internal/protocol.test]
internal/protocol/manual_membership_test.go:16:20: undefined: ArchivedDecision
internal/protocol/manual_membership_test.go:20:11: undefined: ParseSignoffDocument
internal/protocol/manual_membership_test.go:24:19: undefined: CanonicalStatus
internal/protocol/manual_membership_test.go:25:17: undefined: StatusBlock
internal/protocol/manual_membership_test.go:28:16: undefined: ArchivedDecision
FAIL	parley-deck-cli/internal/protocol [build failed]
FAIL
```

The package build and tests passed (exit 0).

```text
ok  	parley-deck-cli/internal/protocol	0.668s
ok  	parley-deck-cli/internal/consensus	6.302s
```

### AC-2 command output

```text
=== RUN   TestEmbeddedDefaultMatchesLiveDeck
--- PASS: TestEmbeddedDefaultMatchesLiveDeck (0.00s)
=== RUN   TestDefaultCooperationForInit
--- PASS: TestDefaultCooperationForInit (0.00s)
=== RUN   TestNoSection2AsAStoreInstructions
    drift_test.go:346: skipping bundled skill protocol: open ../../../parley-deck-skill/skills/parley-deck/references/COOPERATION.md: no such file or directory (sibling checkout not present)
    drift_test.go:346: skipping skill SKILL.md: open ../../../parley-deck-skill/skills/parley-deck/SKILL.md: no such file or directory (sibling checkout not present)
    drift_test.go:355: NOTE: checked 2 of 4 surfaces — the bundled skill protocol and SKILL.md live in the sibling parley-deck-skill checkout and were not readable here; they are NOT enforced by this run
--- PASS: TestNoSection2AsAStoreInstructions (0.00s)
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/the_hand-written_literal
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/what_roster_render_emits
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/tight_padding,_no_State
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/wildly_padded
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/a_renamed_column_is_NOT_this_table
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/a_shorter_header_is_NOT_this_table
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/prose_that_mentions_the_columns
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/the_host-handle_table_is_a_different_table
--- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/the_hand-written_literal (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/what_roster_render_emits (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/tight_padding,_no_State (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/wildly_padded (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/a_renamed_column_is_NOT_this_table (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/a_shorter_header_is_NOT_this_table (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/prose_that_mentions_the_columns (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/the_host-handle_table_is_a_different_table (0.00s)
=== RUN   TestActiveExecutionHistoryChainAndCorruption
--- PASS: TestActiveExecutionHistoryChainAndCorruption (0.03s)
=== RUN   TestDraftRecoveryIntegrityAndExactBinding
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/consensus.md
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/FINAL.md
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/review/consensus.md
--- PASS: TestDraftRecoveryIntegrityAndExactBinding (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/consensus.md (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/FINAL.md (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/review/consensus.md (0.00s)
=== RUN   TestImplementerDesignationFourStates
=== RUN   TestImplementerDesignationFourStates/key_absent
=== RUN   TestImplementerDesignationFourStates/present_empty
=== RUN   TestImplementerDesignationFourStates/present_whitespace
=== RUN   TestImplementerDesignationFourStates/none
=== RUN   TestImplementerDesignationFourStates/none_any_casing
=== RUN   TestImplementerDesignationFourStates/none_padded
=== RUN   TestImplementerDesignationFourStates/id
=== RUN   TestImplementerDesignationFourStates/double-quoted_id
=== RUN   TestImplementerDesignationFourStates/single-quoted_id
=== RUN   TestImplementerDesignationFourStates/malformed_inline_comment_never_repaired
--- PASS: TestImplementerDesignationFourStates (0.00s)
    --- PASS: TestImplementerDesignationFourStates/key_absent (0.00s)
    --- PASS: TestImplementerDesignationFourStates/present_empty (0.00s)
    --- PASS: TestImplementerDesignationFourStates/present_whitespace (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none_any_casing (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none_padded (0.00s)
    --- PASS: TestImplementerDesignationFourStates/id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/double-quoted_id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/single-quoted_id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/malformed_inline_comment_never_repaired (0.00s)
=== RUN   TestReadImplementerDesignationBareKeyIsPresentEmpty
--- PASS: TestReadImplementerDesignationBareKeyIsPresentEmpty (0.00s)
=== RUN   TestResolveImplementerChain
--- PASS: TestResolveImplementerChain (0.00s)
=== RUN   TestImplementerSourceDistinctions
--- PASS: TestImplementerSourceDistinctions (0.00s)
=== RUN   TestDesignationRecordsRequireConfirmation
--- PASS: TestDesignationRecordsRequireConfirmation (0.00s)
=== RUN   TestConfirmationRecordsAreFailClosed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/control:_confirmed_waiver
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/control:_marker_any_casing
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/zcode_case:_negated_marker
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/negated_reason_with_valid_tail
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/unconfirmed_reason_with_valid_tail
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/claude_MAJOR-3:_waiver_naming_kimi-10_against_kimi-1
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/claude_B5:_prefix_collision_zz-impl-2_vs_zz-impl
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/VC-D:_invalid_calendar_date
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/missing_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/empty_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-yet-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_hyphenated_un-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_space-separated_un_confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_cased_UN-Confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_cannot-confirmed_is_not_a_negation
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_unconfirmedness_is_not_the_enumerated_negation
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_run_confirmed_stays_a_plain_reason
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_em-dash_detail_is_not_a_separator_(NIT-2(a))
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/control:_confirmed_pair
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/zcode_case:_negated_marker
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/VC-D:_invalid_calendar_date
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/missing_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/same-id_tier_change_(the_documented_exit)
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-yet-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_hyphenated_un-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_space-separated_un_confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_boundary:_cannot-confirmed_is_not_a_negation
--- PASS: TestConfirmationRecordsAreFailClosed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/control:_confirmed_waiver (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/control:_marker_any_casing (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/zcode_case:_negated_marker (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/negated_reason_with_valid_tail (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/unconfirmed_reason_with_valid_tail (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/claude_MAJOR-3:_waiver_naming_kimi-10_against_kimi-1 (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/claude_B5:_prefix_collision_zz-impl-2_vs_zz-impl (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/VC-D:_invalid_calendar_date (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/missing_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/empty_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-yet-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_hyphenated_un-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_space-separated_un_confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_cased_UN-Confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_cannot-confirmed_is_not_a_negation (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_unconfirmedness_is_not_the_enumerated_negation (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_run_confirmed_stays_a_plain_reason (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_em-dash_detail_is_not_a_separator_(NIT-2(a)) (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/control:_confirmed_pair (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/zcode_case:_negated_marker (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/VC-D:_invalid_calendar_date (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/missing_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/same-id_tier_change_(the_documented_exit) (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-yet-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_hyphenated_un-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_space-separated_un_confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_boundary:_cannot-confirmed_is_not_a_negation (0.00s)
=== RUN   TestInitFillsWorkspaceAndCreatedDate
--- PASS: TestInitFillsWorkspaceAndCreatedDate (0.00s)
=== RUN   TestStaticBootstrapTemplateKeepsItsPlaceholders
--- PASS: TestStaticBootstrapTemplateKeepsItsPlaceholders (0.00s)
=== RUN   TestManualSignoffArchiveBoundary
--- PASS: TestManualSignoffArchiveBoundary (0.00s)
=== RUN   TestManualReplay
=== RUN   TestManualReplay/facilitator
=== RUN   TestManualReplay/organizer
=== RUN   TestManualReplay/no_authority
=== RUN   TestManualReplay/different_facilitator
=== RUN   TestManualReplay/wrong_organizer
=== RUN   TestManualReplay/nonparticipant_organizer
=== RUN   TestManualReplay/duplicate_facilitator
=== RUN   TestManualReplay/conflicting_roles
=== RUN   TestManualReplay/lenses
=== RUN   TestManualReplay/bad_role
=== RUN   TestManualReplay/duplicate_roster
=== RUN   TestManualReplay/no-op
=== RUN   TestManualReplay/extra_admission
=== RUN   TestManualReplay/outsider_initial
=== RUN   TestManualReplay/outsider_after
=== RUN   TestManualReplay/omitted_reversal
=== RUN   TestManualReplay/track_drift
=== RUN   TestManualReplay/wrong_kickoff
=== RUN   TestManualReplay/worktree_edit
=== RUN   TestManualReplay/worktree_delete
=== RUN   TestManualReplay/committed_delete
=== RUN   TestManualReplay/symlink
=== RUN   TestManualReplay/index_only
=== RUN   TestManualReplay/retry
=== RUN   TestManualReplay/unrelated_commit
=== RUN   TestManualReplay/wrong_selection
=== RUN   TestManualReplay/same_P
=== RUN   TestManualReplay/relay_after_T
=== RUN   TestManualReplay/relay_at_T
=== RUN   TestManualReplay/escape
=== RUN   TestManualReplay/wrong_mode
=== RUN   TestManualReplay/wrong_blob
=== RUN   TestManualReplay/bad_digest
=== RUN   TestManualReplay/alias
=== RUN   TestManualReplay/non-Git
=== RUN   TestManualReplay/shallow
=== RUN   TestManualReplay/live_roster
=== RUN   TestManualReplay/live_track
=== RUN   TestManualReplay/committed_roster_divergence
=== RUN   TestManualReplay/unknown_key
=== RUN   TestManualReplay/malformed_predecessor
=== RUN   TestManualReplay/truncation
=== RUN   TestManualReplay/rewrite
=== RUN   TestManualReplay/wrong_from
=== RUN   TestManualReplay/wrong_to
=== RUN   TestManualReplay/wrong_idea
=== RUN   TestManualReplay/mismatched_JSON
--- PASS: TestManualReplay (12.62s)
    --- PASS: TestManualReplay/facilitator (0.23s)
    --- PASS: TestManualReplay/organizer (0.24s)
    --- PASS: TestManualReplay/no_authority (0.26s)
    --- PASS: TestManualReplay/different_facilitator (0.24s)
    --- PASS: TestManualReplay/wrong_organizer (0.25s)
    --- PASS: TestManualReplay/nonparticipant_organizer (0.23s)
    --- PASS: TestManualReplay/duplicate_facilitator (0.20s)
    --- PASS: TestManualReplay/conflicting_roles (0.21s)
    --- PASS: TestManualReplay/lenses (0.23s)
    --- PASS: TestManualReplay/bad_role (0.21s)
    --- PASS: TestManualReplay/duplicate_roster (0.30s)
    --- PASS: TestManualReplay/no-op (0.20s)
    --- PASS: TestManualReplay/extra_admission (0.21s)
    --- PASS: TestManualReplay/outsider_initial (0.20s)
    --- PASS: TestManualReplay/outsider_after (0.20s)
    --- PASS: TestManualReplay/omitted_reversal (0.27s)
    --- PASS: TestManualReplay/track_drift (0.24s)
    --- PASS: TestManualReplay/wrong_kickoff (0.20s)
    --- PASS: TestManualReplay/worktree_edit (0.20s)
    --- PASS: TestManualReplay/worktree_delete (0.26s)
    --- PASS: TestManualReplay/committed_delete (0.30s)
    --- PASS: TestManualReplay/symlink (0.24s)
    --- PASS: TestManualReplay/index_only (0.28s)
    --- PASS: TestManualReplay/retry (0.29s)
    --- PASS: TestManualReplay/unrelated_commit (0.25s)
    --- PASS: TestManualReplay/wrong_selection (0.29s)
    --- PASS: TestManualReplay/same_P (0.28s)
    --- PASS: TestManualReplay/relay_after_T (0.30s)
    --- PASS: TestManualReplay/relay_at_T (0.26s)
    --- PASS: TestManualReplay/escape (0.22s)
    --- PASS: TestManualReplay/wrong_mode (0.40s)
    --- PASS: TestManualReplay/wrong_blob (0.24s)
    --- PASS: TestManualReplay/bad_digest (0.23s)
    --- PASS: TestManualReplay/alias (0.38s)
    --- PASS: TestManualReplay/non-Git (0.25s)
    --- PASS: TestManualReplay/shallow (0.42s)
    --- PASS: TestManualReplay/live_roster (0.25s)
    --- PASS: TestManualReplay/live_track (0.26s)
    --- PASS: TestManualReplay/committed_roster_divergence (0.28s)
    --- PASS: TestManualReplay/unknown_key (0.29s)
    --- PASS: TestManualReplay/malformed_predecessor (0.30s)
    --- PASS: TestManualReplay/truncation (0.30s)
    --- PASS: TestManualReplay/rewrite (0.30s)
    --- PASS: TestManualReplay/wrong_from (0.37s)
    --- PASS: TestManualReplay/wrong_to (0.33s)
    --- PASS: TestManualReplay/wrong_idea (0.37s)
    --- PASS: TestManualReplay/mismatched_JSON (0.35s)
=== RUN   TestManualStrictJSON
--- PASS: TestManualStrictJSON (0.17s)
=== RUN   TestManualMergeParents
=== RUN   TestManualMergeParents/false/compatible
=== RUN   TestManualMergeParents/false/second_parent
=== RUN   TestManualMergeParents/false/divergent
=== RUN   TestManualMergeParents/false/rewritten
=== RUN   TestManualMergeParents/false/record_loss
=== RUN   TestManualMergeParents/false/incomparable
=== RUN   TestManualMergeParents/false/new_transition
=== RUN   TestManualMergeParents/false/ambiguous_evidence
=== RUN   TestManualMergeParents/true/compatible
=== RUN   TestManualMergeParents/true/second_parent
=== RUN   TestManualMergeParents/true/divergent
=== RUN   TestManualMergeParents/true/rewritten
=== RUN   TestManualMergeParents/true/record_loss
=== RUN   TestManualMergeParents/true/incomparable
=== RUN   TestManualMergeParents/true/new_transition
=== RUN   TestManualMergeParents/true/ambiguous_evidence
--- PASS: TestManualMergeParents (6.34s)
    --- PASS: TestManualMergeParents/false/compatible (0.36s)
    --- PASS: TestManualMergeParents/false/second_parent (0.42s)
    --- PASS: TestManualMergeParents/false/divergent (0.35s)
    --- PASS: TestManualMergeParents/false/rewritten (0.46s)
    --- PASS: TestManualMergeParents/false/record_loss (0.35s)
    --- PASS: TestManualMergeParents/false/incomparable (0.39s)
    --- PASS: TestManualMergeParents/false/new_transition (0.36s)
    --- PASS: TestManualMergeParents/false/ambiguous_evidence (0.41s)
    --- PASS: TestManualMergeParents/true/compatible (0.37s)
    --- PASS: TestManualMergeParents/true/second_parent (0.37s)
    --- PASS: TestManualMergeParents/true/divergent (0.38s)
    --- PASS: TestManualMergeParents/true/rewritten (0.41s)
    --- PASS: TestManualMergeParents/true/record_loss (0.41s)
    --- PASS: TestManualMergeParents/true/incomparable (0.44s)
    --- PASS: TestManualMergeParents/true/new_transition (0.39s)
    --- PASS: TestManualMergeParents/true/ambiguous_evidence (0.46s)
=== RUN   TestManualPublicationBoundary
--- PASS: TestManualPublicationBoundary (0.30s)
=== RUN   TestManualSnapshotsWithCompatibleThirdParent
--- PASS: TestManualSnapshotsWithCompatibleThirdParent (0.90s)
=== RUN   TestManualSeparateRecordPrefixes
--- PASS: TestManualSeparateRecordPrefixes (0.59s)
=== RUN   TestManualStoreInPinnedTree
--- PASS: TestManualStoreInPinnedTree (0.38s)
=== RUN   TestManualRecordedSlugAfterDirectoryRemoval
--- PASS: TestManualRecordedSlugAfterDirectoryRemoval (0.26s)
=== RUN   TestManualDiscoveryAfterUnshallow
--- PASS: TestManualDiscoveryAfterUnshallow (0.54s)
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/extra_admission
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/missing_admission
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/unrelated_evidence
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/missing_blob
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/path_traversal
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/late_authority
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/same_transition
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/unpublished_prior
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/retro_without_prior
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/copied_original
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/symlinked_prior
--- PASS: TestManualOwnerAuthorityAndAdmissionErrors (5.61s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/extra_admission (0.52s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/missing_admission (0.59s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/unrelated_evidence (0.61s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/missing_blob (0.51s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/path_traversal (0.47s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/late_authority (0.37s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/same_transition (0.38s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/unpublished_prior (0.61s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/retro_without_prior (0.48s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/copied_original (0.49s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/symlinked_prior (0.58s)
=== RUN   TestReadRosterIDs
--- PASS: TestReadRosterIDs (0.00s)
=== RUN   TestReadRosterIDsMissing
--- PASS: TestReadRosterIDsMissing (0.00s)
=== RUN   TestCreateIdeaFullProvenanceOutsideFence
--- PASS: TestCreateIdeaFullProvenanceOutsideFence (0.00s)
=== RUN   TestValidateRoundOneArtifactRequiresExistingAlternatives
--- PASS: TestValidateRoundOneArtifactRequiresExistingAlternatives (0.00s)
=== RUN   TestValidateRoundOneArtifactUnreadable
--- PASS: TestValidateRoundOneArtifactUnreadable (0.00s)
=== RUN   TestReadFrontmatter
--- PASS: TestReadFrontmatter (0.00s)
=== RUN   TestInitWorkspaceAndStatus
--- PASS: TestInitWorkspaceAndStatus (0.01s)
=== RUN   TestInitWorkspaceWritesConsumerVersionMeta
--- PASS: TestInitWorkspaceWritesConsumerVersionMeta (0.00s)
=== RUN   TestCreateIdeaWithExclusionsRecordsExcluded
--- PASS: TestCreateIdeaWithExclusionsRecordsExcluded (0.00s)
=== RUN   TestCreateIdeaNoExclusionsOmitsExcludedLine
--- PASS: TestCreateIdeaNoExclusionsOmitsExcludedLine (0.00s)
=== RUN   TestTimestampedSlugShortensLongTask
--- PASS: TestTimestampedSlugShortensLongTask (0.00s)
=== RUN   TestTimestampedSlugFallsBackForEmptyTask
--- PASS: TestTimestampedSlugFallsBackForEmptyTask (0.00s)
=== RUN   TestInitWorkspaceWithTransportSeedsTransport
--- PASS: TestInitWorkspaceWithTransportSeedsTransport (0.01s)
PASS
ok  	parley-deck-cli/internal/protocol	28.031s
=== RUN   TestQuotaCycle3PendingDeclineDoesNotGrantMembership
--- PASS: TestQuotaCycle3PendingDeclineDoesNotGrantMembership (0.38s)
=== RUN   TestQuotaCycle3PendingDeclineBoundaries
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/accept
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/reserve
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/ordinary-block
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/quoted-note
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/mentioned-note
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/missing-counter
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/literal-status
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/outsider
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/review
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/policy-on
--- PASS: TestQuotaCycle3PendingDeclineBoundaries (0.75s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/accept (0.08s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/reserve (0.08s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/ordinary-block (0.08s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/quoted-note (0.08s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/mentioned-note (0.08s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/missing-counter (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/literal-status (0.07s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/outsider (0.07s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/review (0.08s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/policy-on (0.06s)
=== RUN   TestProtocolPhaseThreeTemplateConsensusReady
--- PASS: TestProtocolPhaseThreeTemplateConsensusReady (0.02s)
=== RUN   TestLiveDeckConsensusCorpusMalformedNotAboveBase
    consensus_gate_regression_test.go:106: malformed: integrate-parley-bidding-addon ([line 163: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: loop-engineering-research ([line 135: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS line 149: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: meta-protocol-change-devx-speed ([line 121: unknown signoff status "✅ ACCEPT — design is unanimous (✅ ×4, zero reservations). Owner approved the"])
    consensus_gate_regression_test.go:106: malformed: parley-design-skills ([line 405: duplicate signoff for codex-1 line 444: duplicate signoff for codex-1])
    consensus_gate_regression_test.go:106: malformed: protocol-restructure-appendices ([line 74: unknown signoff status "✅ ACCEPT — unanimous ✅ ×4. Proceeding to Phase 6 review of the reorder."])
    consensus_gate_regression_test.go:106: malformed: readme-skill-catalogue ([line 152: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: skills-cli-install-path ([line 151: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS line 156: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: sync-skill-protocol-fallback ([line 84: unknown signoff status "✅ ACCEPT — body verbatim + patch bump as I proposed; I accept the neutral-header" line 89: unknown signoff status "✅ ACCEPT — this is exactly the narrow hybrid I recommended (body verbatim, neutral" line 93: unknown signoff status "🟡 ACCEPT-WITH-RESERVATIONS — agrees body-verbatim + neutral header + patch. Reserves" line 99: unknown signoff status "✅ ACCEPT — recommended pure (A); the neutral-header exception is within my \"placeholder"])
    consensus_gate_regression_test.go:106: malformed: track-aware-driver ([line 108: unknown signoff status "✅ ACCEPT — unanimous on substance (2×✅, 1×🟡 whose reservation the test plan resolves)."])
    consensus_gate_regression_test.go:112: corpus: 89 consensus.md checked, 9 malformed (base 9)
--- PASS: TestLiveDeckConsensusCorpusMalformedNotAboveBase (8.39s)
=== RUN   TestDraftAndAppendSignoffTriage
--- PASS: TestDraftAndAppendSignoffTriage (0.19s)
=== RUN   TestMalformedSignoffs
--- PASS: TestMalformedSignoffs (0.03s)
=== RUN   TestManualStatusAliasesAffectTriage
--- PASS: TestManualStatusAliasesAffectTriage (0.03s)
=== RUN   TestFinalizeCreatesFinalAndUpdatesStatus
--- PASS: TestFinalizeCreatesFinalAndUpdatesStatus (0.26s)
=== RUN   TestReservedFinalizeRequiresOpenItems
--- PASS: TestReservedFinalizeRequiresOpenItems (0.16s)
=== RUN   TestReservedFinalizeSucceedsWithOpenItems
--- PASS: TestReservedFinalizeSucceedsWithOpenItems (0.23s)
=== RUN   TestReopenBlockedConsensus
--- PASS: TestReopenBlockedConsensus (0.05s)
=== RUN   TestReviewDraftUsesReviewPath
--- PASS: TestReviewDraftUsesReviewPath (0.05s)
=== RUN   TestDraftSelectsLatestRoundNumerically
--- PASS: TestDraftSelectsLatestRoundNumerically (0.05s)
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all
--- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus (0.63s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL (0.21s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final (0.21s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all (0.21s)
=== RUN   TestReviewExclusionReadsThePinNotTheDesignation
--- PASS: TestReviewExclusionReadsThePinNotTheDesignation (0.00s)
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/design_round
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_unresolvable
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_FINAL_drafter
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_pin
--- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/design_round (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_unresolvable (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_FINAL_drafter (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_pin (0.00s)
=== RUN   TestDropoutHistoricalBlockAndFindingsStayBinding
--- PASS: TestDropoutHistoricalBlockAndFindingsStayBinding (0.25s)
=== RUN   TestManualCompletedSubstitution
=== RUN   TestManualCompletedSubstitution/complete
=== RUN   TestManualCompletedSubstitution/blocked
=== RUN   TestManualCompletedSubstitution/missing_voter
=== RUN   TestManualCompletedSubstitution/duplicate
=== RUN   TestManualCompletedSubstitution/fixes
=== RUN   TestManualCompletedSubstitution/wrong_revision
=== RUN   TestManualCompletedSubstitution/wrong_draft
=== RUN   TestManualCompletedSubstitution/no_repair
=== RUN   TestManualCompletedSubstitution/wrong_recipient
=== RUN   TestManualCompletedSubstitution/later_quote
=== RUN   TestManualCompletedSubstitution/missing_original
=== RUN   TestManualCompletedSubstitution/bad_original
=== RUN   TestManualCompletedSubstitution/late_evidence
=== RUN   TestManualCompletedSubstitution/unknown_disposition
=== RUN   TestManualCompletedSubstitution/quotation_only
=== RUN   TestManualCompletedSubstitution/unrelated_repair
=== RUN   TestManualCompletedSubstitution/absent_selection
=== RUN   TestManualCompletedSubstitution/late_echo
=== RUN   TestManualCompletedSubstitution/late_change
=== RUN   TestManualCompletedSubstitution/three_voters
=== RUN   TestManualCompletedSubstitution/third_voter_missing
=== RUN   TestManualCompletedSubstitution/standard_complete
=== RUN   TestManualCompletedSubstitution/fast_complete
=== RUN   TestManualCompletedSubstitution/successor_absent
=== RUN   TestManualCompletedSubstitution/independent_absent
=== RUN   TestManualCompletedSubstitution/strict_complete
=== RUN   TestManualCompletedSubstitution/strict_unresolved
=== RUN   TestManualCompletedSubstitution/strict_limited_scope
=== RUN   TestManualCompletedSubstitution/strict_old_round
=== RUN   TestManualCompletedSubstitution/malformed_count
=== RUN   TestManualCompletedSubstitution/duplicate_gate
=== RUN   TestManualCompletedSubstitution/blocked_gate
=== RUN   TestManualCompletedSubstitution/absent_count
=== RUN   TestManualCompletedSubstitution/invalid_status
=== RUN   TestManualCompletedSubstitution/missing_notes
=== RUN   TestManualCompletedSubstitution/wrong_original_recipient
=== RUN   TestManualCompletedSubstitution/repair_by_implementer
=== RUN   TestManualCompletedSubstitution/unrelated_verified_repair
=== RUN   TestManualCompletedSubstitution/admission_at_P
=== RUN   TestManualCompletedSubstitution/wrong_prior_selection
--- PASS: TestManualCompletedSubstitution (42.04s)
    --- PASS: TestManualCompletedSubstitution/complete (1.10s)
    --- PASS: TestManualCompletedSubstitution/blocked (0.87s)
    --- PASS: TestManualCompletedSubstitution/missing_voter (0.91s)
    --- PASS: TestManualCompletedSubstitution/duplicate (0.80s)
    --- PASS: TestManualCompletedSubstitution/fixes (0.83s)
    --- PASS: TestManualCompletedSubstitution/wrong_revision (0.86s)
    --- PASS: TestManualCompletedSubstitution/wrong_draft (0.87s)
    --- PASS: TestManualCompletedSubstitution/no_repair (0.94s)
    --- PASS: TestManualCompletedSubstitution/wrong_recipient (0.94s)
    --- PASS: TestManualCompletedSubstitution/later_quote (0.93s)
    --- PASS: TestManualCompletedSubstitution/missing_original (0.87s)
    --- PASS: TestManualCompletedSubstitution/bad_original (0.85s)
    --- PASS: TestManualCompletedSubstitution/late_evidence (0.92s)
    --- PASS: TestManualCompletedSubstitution/unknown_disposition (0.86s)
    --- PASS: TestManualCompletedSubstitution/quotation_only (0.83s)
    --- PASS: TestManualCompletedSubstitution/unrelated_repair (0.92s)
    --- PASS: TestManualCompletedSubstitution/absent_selection (0.91s)
    --- PASS: TestManualCompletedSubstitution/late_echo (0.89s)
    --- PASS: TestManualCompletedSubstitution/late_change (0.92s)
    --- PASS: TestManualCompletedSubstitution/three_voters (1.08s)
    --- PASS: TestManualCompletedSubstitution/third_voter_missing (0.91s)
    --- PASS: TestManualCompletedSubstitution/standard_complete (1.44s)
    --- PASS: TestManualCompletedSubstitution/fast_complete (1.75s)
    --- PASS: TestManualCompletedSubstitution/successor_absent (1.37s)
    --- PASS: TestManualCompletedSubstitution/independent_absent (1.85s)
    --- PASS: TestManualCompletedSubstitution/strict_complete (1.70s)
    --- PASS: TestManualCompletedSubstitution/strict_unresolved (1.19s)
    --- PASS: TestManualCompletedSubstitution/strict_limited_scope (1.68s)
    --- PASS: TestManualCompletedSubstitution/strict_old_round (1.72s)
    --- PASS: TestManualCompletedSubstitution/malformed_count (1.44s)
    --- PASS: TestManualCompletedSubstitution/duplicate_gate (0.70s)
    --- PASS: TestManualCompletedSubstitution/blocked_gate (0.77s)
    --- PASS: TestManualCompletedSubstitution/absent_count (0.63s)
    --- PASS: TestManualCompletedSubstitution/invalid_status (0.62s)
    --- PASS: TestManualCompletedSubstitution/missing_notes (0.95s)
    --- PASS: TestManualCompletedSubstitution/wrong_original_recipient (1.18s)
    --- PASS: TestManualCompletedSubstitution/repair_by_implementer (1.24s)
    --- PASS: TestManualCompletedSubstitution/unrelated_verified_repair (1.17s)
    --- PASS: TestManualCompletedSubstitution/admission_at_P (0.84s)
    --- PASS: TestManualCompletedSubstitution/wrong_prior_selection (0.78s)
=== RUN   TestManualMixedStoreBeforeMutation
=== RUN   TestManualMixedStoreBeforeMutation/quota-kickoff.json
=== RUN   TestManualMixedStoreBeforeMutation/quota-history
--- PASS: TestManualMixedStoreBeforeMutation (0.22s)
    --- PASS: TestManualMixedStoreBeforeMutation/quota-kickoff.json (0.09s)
    --- PASS: TestManualMixedStoreBeforeMutation/quota-history (0.13s)
=== RUN   TestLiveDeckConsensusCorpusNoStatusErrors
--- PASS: TestLiveDeckConsensusCorpusNoStatusErrors (8.22s)
=== RUN   TestManualLegacyExcludedIdeas
--- PASS: TestManualLegacyExcludedIdeas (1.26s)
=== RUN   TestManualArchiveAndAppend
=== RUN   TestManualArchiveAndAppend/active
=== RUN   TestManualArchiveAndAppend/ordinary
=== RUN   TestManualArchiveAndAppend/cli
=== RUN   TestManualArchiveAndAppend/combined_cli
=== RUN   TestManualArchiveAndAppend/combined_ordinary
=== RUN   TestManualArchiveAndAppend/crlf
=== RUN   TestManualArchiveAndAppend/no_final_newline
=== RUN   TestManualArchiveAndAppend/literal_heading
=== RUN   TestManualArchiveAndAppend/reason_with_vote
=== RUN   TestManualArchiveAndAppend/altered_vote
=== RUN   TestManualArchiveAndAppend/missing_vote
=== RUN   TestManualArchiveAndAppend/missing_archive
=== RUN   TestManualArchiveAndAppend/altered_archive
=== RUN   TestManualArchiveAndAppend/truncated_archive
=== RUN   TestManualArchiveAndAppend/wrong_archive
=== RUN   TestManualArchiveAndAppend/extra_former_vote
=== RUN   TestManualArchiveAndAppend/late_copy
=== RUN   TestManualArchiveAndAppend/forged_vote
=== RUN   TestManualArchiveAndAppend/altered_prefix
=== RUN   TestManualArchiveAndAppend/duplicate
=== RUN   TestManualArchiveAndAppend/live_append
=== RUN   TestManualArchiveAndAppend/former_append
--- PASS: TestManualArchiveAndAppend (8.29s)
    --- PASS: TestManualArchiveAndAppend/active (0.48s)
    --- PASS: TestManualArchiveAndAppend/ordinary (0.32s)
    --- PASS: TestManualArchiveAndAppend/cli (0.33s)
    --- PASS: TestManualArchiveAndAppend/combined_cli (0.29s)
    --- PASS: TestManualArchiveAndAppend/combined_ordinary (0.28s)
    --- PASS: TestManualArchiveAndAppend/crlf (0.29s)
    --- PASS: TestManualArchiveAndAppend/no_final_newline (0.28s)
    --- PASS: TestManualArchiveAndAppend/literal_heading (0.28s)
    --- PASS: TestManualArchiveAndAppend/reason_with_vote (0.28s)
    --- PASS: TestManualArchiveAndAppend/altered_vote (0.57s)
    --- PASS: TestManualArchiveAndAppend/missing_vote (0.58s)
    --- PASS: TestManualArchiveAndAppend/missing_archive (0.30s)
    --- PASS: TestManualArchiveAndAppend/altered_archive (0.30s)
    --- PASS: TestManualArchiveAndAppend/truncated_archive (0.34s)
    --- PASS: TestManualArchiveAndAppend/wrong_archive (0.34s)
    --- PASS: TestManualArchiveAndAppend/extra_former_vote (0.35s)
    --- PASS: TestManualArchiveAndAppend/late_copy (0.39s)
    --- PASS: TestManualArchiveAndAppend/forged_vote (0.26s)
    --- PASS: TestManualArchiveAndAppend/altered_prefix (0.65s)
    --- PASS: TestManualArchiveAndAppend/duplicate (0.64s)
    --- PASS: TestManualArchiveAndAppend/live_append (0.44s)
    --- PASS: TestManualArchiveAndAppend/former_append (0.28s)
=== RUN   TestManualPinnedReviewers
=== RUN   TestManualPinnedReviewers/standard/FINAL.md
=== RUN   TestManualPinnedReviewers/standard/IMPLEMENTATION.md
=== RUN   TestManualPinnedReviewers/fast/FINAL.md
=== RUN   TestManualPinnedReviewers/fast/IMPLEMENTATION.md
--- PASS: TestManualPinnedReviewers (3.65s)
    --- PASS: TestManualPinnedReviewers/standard/FINAL.md (0.91s)
    --- PASS: TestManualPinnedReviewers/standard/IMPLEMENTATION.md (0.93s)
    --- PASS: TestManualPinnedReviewers/fast/FINAL.md (0.93s)
    --- PASS: TestManualPinnedReviewers/fast/IMPLEMENTATION.md (0.88s)
=== RUN   TestManualFinalVotes
=== RUN   TestManualFinalVotes/collapsed
=== RUN   TestManualFinalVotes/separate
=== RUN   TestManualFinalVotes/unsigned_separate
=== RUN   TestManualFinalVotes/ineligible
=== RUN   TestManualFinalVotes/changed
=== RUN   TestManualFinalVotes/lost
=== RUN   TestManualFinalVotes/archived
=== RUN   TestManualFinalVotes/missing_consensus
=== RUN   TestManualFinalVotes/legacy
--- PASS: TestManualFinalVotes (5.77s)
    --- PASS: TestManualFinalVotes/collapsed (1.34s)
    --- PASS: TestManualFinalVotes/separate (0.40s)
    --- PASS: TestManualFinalVotes/unsigned_separate (0.42s)
    --- PASS: TestManualFinalVotes/ineligible (0.39s)
    --- PASS: TestManualFinalVotes/changed (0.38s)
    --- PASS: TestManualFinalVotes/lost (0.38s)
    --- PASS: TestManualFinalVotes/archived (0.44s)
    --- PASS: TestManualFinalVotes/missing_consensus (1.75s)
    --- PASS: TestManualFinalVotes/legacy (0.26s)
=== RUN   TestManualVetoOccurrenceAndReturn
--- PASS: TestManualVetoOccurrenceAndReturn (1.85s)
=== RUN   TestManualEligibilityAcrossReturn
=== RUN   TestManualEligibilityAcrossReturn/before_admission
=== RUN   TestManualEligibilityAcrossReturn/during_absence
=== RUN   TestManualEligibilityAcrossReturn/fresh_vote
=== RUN   TestManualEligibilityAcrossReturn/reservation
=== RUN   TestManualEligibilityAcrossReturn/consensus_reopen
=== RUN   TestManualEligibilityAcrossReturn/changed_slug
=== RUN   TestManualEligibilityAcrossReturn/permanent
=== RUN   TestManualEligibilityAcrossReturn/reused_ruling
=== RUN   TestManualEligibilityAcrossReturn/archived_ruling
=== RUN   TestManualEligibilityAcrossReturn/copied_ruling
=== RUN   TestManualEligibilityAcrossReturn/reattested_ruling
=== RUN   TestManualEligibilityAcrossReturn/fresh_removal
=== RUN   TestManualEligibilityAcrossReturn/explicit_next_decision
=== RUN   TestManualEligibilityAcrossReturn/ambiguous_next_decision
--- PASS: TestManualEligibilityAcrossReturn (7.84s)
    --- PASS: TestManualEligibilityAcrossReturn/before_admission (0.48s)
    --- PASS: TestManualEligibilityAcrossReturn/during_absence (0.49s)
    --- PASS: TestManualEligibilityAcrossReturn/fresh_vote (0.72s)
    --- PASS: TestManualEligibilityAcrossReturn/reservation (0.31s)
    --- PASS: TestManualEligibilityAcrossReturn/consensus_reopen (0.62s)
    --- PASS: TestManualEligibilityAcrossReturn/changed_slug (0.40s)
    --- PASS: TestManualEligibilityAcrossReturn/permanent (0.44s)
    --- PASS: TestManualEligibilityAcrossReturn/reused_ruling (0.51s)
    --- PASS: TestManualEligibilityAcrossReturn/archived_ruling (0.61s)
    --- PASS: TestManualEligibilityAcrossReturn/copied_ruling (0.61s)
    --- PASS: TestManualEligibilityAcrossReturn/reattested_ruling (0.62s)
    --- PASS: TestManualEligibilityAcrossReturn/fresh_removal (0.58s)
    --- PASS: TestManualEligibilityAcrossReturn/explicit_next_decision (0.71s)
    --- PASS: TestManualEligibilityAcrossReturn/ambiguous_next_decision (0.73s)
=== RUN   TestManualFindingDisposition
=== RUN   TestManualFindingDisposition/open
=== RUN   TestManualFindingDisposition/resolved
=== RUN   TestManualFindingDisposition/independent
=== RUN   TestManualFindingDisposition/execution_implementer
=== RUN   TestManualFindingDisposition/unsupported
=== RUN   TestManualFindingDisposition/negated
=== RUN   TestManualFindingDisposition/other_finding
--- PASS: TestManualFindingDisposition (2.24s)
    --- PASS: TestManualFindingDisposition/open (0.30s)
    --- PASS: TestManualFindingDisposition/resolved (0.36s)
    --- PASS: TestManualFindingDisposition/independent (0.33s)
    --- PASS: TestManualFindingDisposition/execution_implementer (0.32s)
    --- PASS: TestManualFindingDisposition/unsupported (0.31s)
    --- PASS: TestManualFindingDisposition/negated (0.30s)
    --- PASS: TestManualFindingDisposition/other_finding (0.33s)
=== RUN   TestManualValidCollapsedFinalize
--- PASS: TestManualValidCollapsedFinalize (0.53s)
=== RUN   TestManualDuplicateOwnerAndKickoffDrop
--- PASS: TestManualDuplicateOwnerAndKickoffDrop (0.28s)
=== RUN   TestManualOpaqueReasonAndAmbiguousBoundary
--- PASS: TestManualOpaqueReasonAndAmbiguousBoundary (0.30s)
=== RUN   TestManualApprovalAfterReturn
=== RUN   TestManualApprovalAfterReturn/accept
=== RUN   TestManualApprovalAfterReturn/reserve
--- PASS: TestManualApprovalAfterReturn (1.50s)
    --- PASS: TestManualApprovalAfterReturn/accept (0.76s)
    --- PASS: TestManualApprovalAfterReturn/reserve (0.74s)
=== RUN   TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow
--- PASS: TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow (0.23s)
=== RUN   TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts
--- PASS: TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts (0.14s)
=== RUN   TestQuotaKickoffExcludedIdentityNeverKnown
--- PASS: TestQuotaKickoffExcludedIdentityNeverKnown (0.04s)
=== RUN   TestQuotaRetainedVetoOnlyOwnerRulingCanDispose
--- PASS: TestQuotaRetainedVetoOnlyOwnerRulingCanDispose (0.37s)
=== RUN   TestQuotaFixupReincludeWithdrawThenAppendSignoff
--- PASS: TestQuotaFixupReincludeWithdrawThenAppendSignoff (2.93s)
=== RUN   TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal
    quota_test.go:268: ordinary off-mode return imported without extra record; manual revision cannot authorize retained-veto withdrawal; original bytes preserved
--- PASS: TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal (0.23s)
=== RUN   TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto
--- PASS: TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto (1.52s)
=== RUN   TestBlankRoundArtifactDoesNotCountAsFiled
--- PASS: TestBlankRoundArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestFrontmatterOnlyArtifactDoesNotCountAsFiled
--- PASS: TestFrontmatterOnlyArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestHeadinglessArtifactDoesNotCountAsFiled
--- PASS: TestHeadinglessArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestAbsentArtifactStillReportsAsMissing
--- PASS: TestAbsentArtifactStillReportsAsMissing (0.00s)
=== RUN   TestWellFormedArtifactCounts
--- PASS: TestWellFormedArtifactCounts (0.00s)
=== RUN   TestReviewRoundDoesNotExpectTheImplementersFile
--- PASS: TestReviewRoundDoesNotExpectTheImplementersFile (0.00s)
=== RUN   TestUnresolvableImplementerExpectsEveryone
--- PASS: TestUnresolvableImplementerExpectsEveryone (0.00s)
=== RUN   TestFinalDrafterIsTheFallbackImplementer
--- PASS: TestFinalDrafterIsTheFallbackImplementer (0.00s)
=== RUN   TestSignoffsBeforeTheSignoffsHeadingDoNotCount
--- PASS: TestSignoffsBeforeTheSignoffsHeadingDoNotCount (0.00s)
=== RUN   TestSignoffsUnderLaterHeadingsStillCount
--- PASS: TestSignoffsUnderLaterHeadingsStillCount (0.00s)
=== RUN   TestFinalizeRejectsANonParticipantDrafter
--- PASS: TestFinalizeRejectsANonParticipantDrafter (0.11s)
=== RUN   TestReservationMustBeNamedInDeferredItems
--- PASS: TestReservationMustBeNamedInDeferredItems (0.00s)
=== RUN   TestConsensusDeclaringAnotherIdeaIsReported
--- PASS: TestConsensusDeclaringAnotherIdeaIsReported (0.00s)
=== RUN   TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff
--- PASS: TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff (0.11s)
=== RUN   TestReviewConsensusTemplateMatchesTheDriverSchema
--- PASS: TestReviewConsensusTemplateMatchesTheDriverSchema (0.04s)
=== RUN   TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited
--- PASS: TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited (0.16s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit (0.02s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection (0.02s)
=== RUN   TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff
--- PASS: TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff (0.18s)
=== RUN   TestAbsentTrackReviewConsensusUsesTheStandardQuorum
--- PASS: TestAbsentTrackReviewConsensusUsesTheStandardQuorum (0.11s)
PASS
ok  	parley-deck-cli/internal/consensus	101.962s
=== RUN   TestDropoutPolicyLegacyBytesAndStrictExtension
--- PASS: TestDropoutPolicyLegacyBytesAndStrictExtension (0.00s)
=== RUN   TestDropoutProofAndEvidenceBackedImplementerFloor
--- PASS: TestDropoutProofAndEvidenceBackedImplementerFloor (0.00s)
=== RUN   TestDropoutPermanentAcrossPolicyDowngradeAndKickoff
--- PASS: TestDropoutPermanentAcrossPolicyDowngradeAndKickoff (0.00s)
=== RUN   TestExhaustionPolicyDoesNotWidenSavedBytes
--- PASS: TestExhaustionPolicyDoesNotWidenSavedBytes (0.00s)
=== RUN   TestOptionalParticipantPolicyIsNewAndExplicit
--- PASS: TestOptionalParticipantPolicyIsNewAndExplicit (0.00s)
=== RUN   TestQuotaBatchCommitFaultsAndTruncation
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/create
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/write
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/sync
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/publish
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/directory-sync
--- PASS: TestQuotaBatchCommitFaultsAndTruncation (0.20s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/create (0.03s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/write (0.05s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/sync (0.04s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/publish (0.05s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/directory-sync (0.03s)
=== RUN   TestQuotaPolicyJSONRequiresPresenceAndHistoryRejectsDuplicateKeys
--- PASS: TestQuotaPolicyJSONRequiresPresenceAndHistoryRejectsDuplicateKeys (0.01s)
=== RUN   TestQuotaNewScopeAndOldScopeImmutable
--- PASS: TestQuotaNewScopeAndOldScopeImmutable (0.02s)
=== RUN   TestQuotaBatchPermutations
--- PASS: TestQuotaBatchPermutations (0.00s)
=== RUN   TestQuotaFloorRolesAndSuccess
=== RUN   TestQuotaFloorRolesAndSuccess/three-to-one
=== RUN   TestQuotaFloorRolesAndSuccess/two
=== RUN   TestQuotaFloorRolesAndSuccess/duplicate
=== RUN   TestQuotaFloorRolesAndSuccess/unresolved
=== RUN   TestQuotaFloorRolesAndSuccess/facilitator
=== RUN   TestQuotaFloorRolesAndSuccess/designee
=== RUN   TestQuotaFloorRolesAndSuccess/pin
=== RUN   TestQuotaFloorRolesAndSuccess/drafter
=== RUN   TestQuotaFloorRolesAndSuccess/global-default-unpinned
--- PASS: TestQuotaFloorRolesAndSuccess (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/three-to-one (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/two (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/duplicate (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/unresolved (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/facilitator (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/designee (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/pin (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/drafter (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/global-default-unpinned (0.00s)
=== RUN   TestQuotaFrozenKickoffAndTruncation
--- PASS: TestQuotaFrozenKickoffAndTruncation (0.01s)
=== RUN   TestQuotaPolicyAndHints
--- PASS: TestQuotaPolicyAndHints (0.00s)
=== RUN   TestOwnerSuccessionOrder
=== RUN   TestOwnerSuccessionOrder/participant
=== RUN   TestOwnerSuccessionOrder/organizer
=== RUN   TestOwnerSuccessionOrder/implementer
=== RUN   TestOwnerSuccessionOrder/both
=== RUN   TestOwnerSuccessionOrder/simultaneous_third_loss
=== RUN   TestOwnerSuccessionOrder/do_not_skip_first_survivor
=== RUN   TestOwnerSuccessionOrder/do_not_replace_counterpart
--- PASS: TestOwnerSuccessionOrder (0.00s)
    --- PASS: TestOwnerSuccessionOrder/participant (0.00s)
    --- PASS: TestOwnerSuccessionOrder/organizer (0.00s)
    --- PASS: TestOwnerSuccessionOrder/implementer (0.00s)
    --- PASS: TestOwnerSuccessionOrder/both (0.00s)
    --- PASS: TestOwnerSuccessionOrder/simultaneous_third_loss (0.00s)
    --- PASS: TestOwnerSuccessionOrder/do_not_skip_first_survivor (0.00s)
    --- PASS: TestOwnerSuccessionOrder/do_not_replace_counterpart (0.00s)
=== RUN   TestExhaustionRoleBatchFloorAndExternalFacilitator
--- PASS: TestExhaustionRoleBatchFloorAndExternalFacilitator (0.00s)
=== RUN   TestRoleFieldsDoNotChangeLegacySerialization
--- PASS: TestRoleFieldsDoNotChangeLegacySerialization (0.00s)
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default_and_exhausted_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/exhausted_organizer_and_ordinary_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/both_roles_and_ordinary_first_survivor
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/unusable_ordinary_counterpart
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_pinned_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_designated_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default_and_exhausted_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/exhausted_organizer_and_ordinary_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/both_roles_and_ordinary_first_survivor
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/unusable_ordinary_counterpart
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_pinned_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_designated_implementer
--- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default_and_exhausted_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/exhausted_organizer_and_ordinary_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/both_roles_and_ordinary_first_survivor (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/unusable_ordinary_counterpart (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_pinned_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_designated_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default_and_exhausted_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/exhausted_organizer_and_ordinary_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/both_roles_and_ordinary_first_survivor (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/unusable_ordinary_counterpart (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_pinned_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_designated_implementer (0.00s)
=== RUN   TestOptionalParticipantFloorCountsTheRoleHolder
--- PASS: TestOptionalParticipantFloorCountsTheRoleHolder (0.00s)
=== RUN   TestOptionalParticipantFacilitatorWithoutRoleIsNoHolder
--- PASS: TestOptionalParticipantFacilitatorWithoutRoleIsNoHolder (0.00s)
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/live
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/archived
--- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding (0.47s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/live (0.23s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/archived (0.24s)
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob
--- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates (0.65s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit (0.12s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob (0.13s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest (0.14s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote (0.13s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob (0.13s)
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-wrong-idea
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/fabricated-path
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/unquoted-content
--- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects (0.41s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit (0.02s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author (0.12s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-wrong-idea (0.10s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/fabricated-path (0.00s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/unquoted-content (0.02s)
=== RUN   TestQuotaFixupNoticeNamesRemainingGates
--- PASS: TestQuotaFixupNoticeNamesRemainingGates (0.00s)
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/valid-recorded-confirmation
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/fabricated-body-confirmation
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-current-set
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-idea
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/invalid-date
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/policy-widening
--- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/valid-recorded-confirmation (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/fabricated-body-confirmation (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-current-set (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-idea (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/invalid-date (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/policy-widening (0.00s)
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//excluded:_new_—_unavailable_—_confirmed_2026-10-04_
--- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot// (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
PASS
ok  	parley-deck-cli/internal/quota	1.879s
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/corrupt
--- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten (0.52s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied (0.17s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing (0.18s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/corrupt (0.17s)
=== RUN   TestQuotaCycle2MissingManifestBeforeManualCommitAndCheckedRecovery
--- PASS: TestQuotaCycle2MissingManifestBeforeManualCommitAndCheckedRecovery (0.18s)
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/dead
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-host
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-boot
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-host
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-boot
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/legacy
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-writer
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-supervisor
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-group
--- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay (0.64s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/dead (0.14s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-host (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-boot (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-host (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-boot (0.07s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/legacy (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-writer (0.07s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-supervisor (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-group (0.05s)
=== RUN   TestQuotaCycle2NativeCrashWriter
    cycle2_test.go:213: unsettled writer for idea native-crash: 0aaa95d5-2a88-4a13-8376-f0a0d050a1a3: only proven-dead local supervisor, writer and process group may be settled; stop/verify the original host's supervisor and writer, then run parley quota recover; legacy or unknown identity requires restoration of authentic terminal evidence, never a fabricated settlement
--- FAIL: TestQuotaCycle2NativeCrashWriter (0.24s)
=== RUN   TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority
--- PASS: TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority (0.32s)
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-notice
quota notice batch-0e061add55811d0e2215defaf7eb03102047f95a88159f3cc7e1845c8d9b183e: publication diagnostic (non-blocking; delivery unconfirmed): checked interruption notice
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete
--- PASS: TestQuotaCycle3NoticeDeliveryRecovery (2.25s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-archive (0.33s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-delete (0.33s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive (0.34s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete (0.28s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-notice (0.32s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive (0.32s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete (0.33s)
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/delete
--- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions (0.56s)
    --- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive (0.33s)
    --- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/delete (0.23s)
=== RUN   TestQuotaCycle4OwnerNoticeCopies
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/live/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/live/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/archived/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/archived/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/both/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/both/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/replacement
--- PASS: TestQuotaCycle4OwnerNoticeCopies (5.02s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/annotation (0.46s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/replacement (0.43s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/annotation (0.46s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/replacement (0.45s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/annotation (0.45s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/replacement (0.43s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/annotation (0.41s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/replacement (0.42s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/annotation (0.38s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/replacement (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/annotation (0.37s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/replacement (0.40s)
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/directory
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure
--- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic (2.17s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink (0.35s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/directory (0.25s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink (0.29s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink (0.31s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink (0.35s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file (0.30s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure (0.31s)
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/history
--- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate (1.10s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt (0.26s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt (0.32s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt (0.30s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/history (0.22s)
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice
quota notice batch-838c676975ec92f85978e6ee2b91fbc2bde5254f0e1e1a1c83856ba3f2331ced-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n1330764962/001/parley-deck/inbox/parley-to-user_batch-838c676975ec92f85978e6ee2b91fbc2bde5254f0e1e1a1c83856ba3f2331ced-manual-authority.md
quota notice batch-838c676975ec92f85978e6ee2b91fbc2bde5254f0e1e1a1c83856ba3f2331ced-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n1330764962/001/parley-deck/inbox/parley-to-user_batch-838c676975ec92f85978e6ee2b91fbc2bde5254f0e1e1a1c83856ba3f2331ced-manual-authority.md
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt
--- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt (0.57s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live (0.12s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive (0.06s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live (0.11s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive (0.10s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice (0.12s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt (0.07s)
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true
--- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites (0.33s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true (0.07s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false (0.08s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true (0.07s)
=== RUN   TestQuotaCycle5AncestorAliasSharesLease
--- PASS: TestQuotaCycle5AncestorAliasSharesLease (0.06s)
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only
--- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged (0.09s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy (0.00s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off (0.04s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only (0.04s)
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/false
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/true
--- PASS: TestQuotaCycle5ManualClarificationUnsafePath (0.15s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/false (0.07s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/true (0.08s)
=== RUN   TestDropoutCrashDerivedProofNeverInventsTerminal
--- PASS: TestDropoutCrashDerivedProofNeverInventsTerminal (0.02s)
=== RUN   TestDropoutBlockingDecisionDeduplicatesAcrossRuns
--- PASS: TestDropoutBlockingDecisionDeduplicatesAcrossRuns (0.05s)
=== RUN   TestDropoutEveryReturnPathAfterDowngrade
--- PASS: TestDropoutEveryReturnPathAfterDowngrade (0.85s)
=== RUN   TestDropoutKickoffNoticeReceiptReplay
--- PASS: TestDropoutKickoffNoticeReceiptReplay (0.13s)
=== RUN   TestQuotaFixupProjectionWaitAndProcessExclusivity
    fixup_test.go:64: /private/var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaFixupProjectionWaitAndProcessExclusivity2176227600/001/.parley-runtime/membership/42841a62160ae5a61aa43bdcb5315642d73d8debf2d2412baed480ae555bf764/projection.lease: different-process refusal after bounded wait; waiter acquired after release
--- PASS: TestQuotaFixupProjectionWaitAndProcessExclusivity (2.19s)
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_
--- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections (0.65s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00 (0.32s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_ (0.33s)
=== RUN   TestQuotaFixupReleasedContextCannotBeReused
--- PASS: TestQuotaFixupReleasedContextCannotBeReused (0.05s)
=== RUN   TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton
--- PASS: TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton (0.00s)
=== RUN   TestQuotaTransitionReplayHistoryAndIncompletePreservation
--- PASS: TestQuotaTransitionReplayHistoryAndIncompletePreservation (0.31s)
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied
--- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery (1.15s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt (0.24s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest (0.25s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation (0.30s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied (0.36s)
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter
--- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch (0.50s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub (0.14s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee (0.11s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin (0.12s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter (0.12s)
=== RUN   TestQuotaLifetimeLockDifferentRunAndOffScope
--- PASS: TestQuotaLifetimeLockDifferentRunAndOffScope (0.21s)
=== RUN   TestQuotaCrossProcessLease
--- PASS: TestQuotaCrossProcessLease (0.06s)
=== RUN   TestQuotaLaterRunReadsHistoryAndContradictionsBlock
--- PASS: TestQuotaLaterRunReadsHistoryAndContradictionsBlock (0.25s)
=== RUN   TestQuotaUnsettledWriterFromPriorRunBlocksRecovery
--- PASS: TestQuotaUnsettledWriterFromPriorRunBlocksRecovery (0.15s)
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor
--- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers (0.46s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity (0.10s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity (0.10s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor (0.17s)
=== RUN   TestOptionalParticipantsKeepTheSoleImplementer
--- PASS: TestOptionalParticipantsKeepTheSoleImplementer (0.16s)
=== RUN   TestOptionalParticipantsNeedV3AndProof
--- PASS: TestOptionalParticipantsNeedV3AndProof (0.15s)
=== RUN   TestOptionalParticipantsProofSurvivesPolicyOnlyRevision
--- PASS: TestOptionalParticipantsProofSurvivesPolicyOnlyRevision (0.59s)
=== RUN   TestReviewGateProspectiveCommitAndPolicyRevision
--- PASS: TestReviewGateProspectiveCommitAndPolicyRevision (1.14s)
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/#00
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/unknown
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/cli-default
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-A_
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-B_
--- PASS: TestReviewGateSnapshotModelsAndNoEvidence (0.77s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/#00 (0.13s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/unknown (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/cli-default (0.10s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/_model-A_ (0.10s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a (0.12s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/_model-B_ (0.17s)
=== RUN   TestReviewGateProspectiveAdversarialEvidence
=== RUN   TestReviewGateProspectiveAdversarialEvidence/arbitrary-rule
=== RUN   TestReviewGateProspectiveAdversarialEvidence/wrong-agent
=== RUN   TestReviewGateProspectiveAdversarialEvidence/missing-attempt
=== RUN   TestReviewGateProspectiveAdversarialEvidence/duplicate-candidate
=== RUN   TestReviewGateProspectiveAdversarialEvidence/added-id
=== RUN   TestReviewGateProspectiveAdversarialEvidence/wrong-before
=== RUN   TestReviewGateProspectiveAdversarialEvidence/not-applied
=== RUN   TestReviewGateProspectiveAdversarialEvidence/protected
=== RUN   TestReviewGateProspectiveAdversarialEvidence/unknown-snapshot
=== RUN   TestReviewGateProspectiveAdversarialEvidence/pending
=== RUN   TestReviewGateProspectiveAdversarialEvidence/corrupt
--- PASS: TestReviewGateProspectiveAdversarialEvidence (0.54s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/arbitrary-rule (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-agent (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/missing-attempt (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/duplicate-candidate (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/added-id (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-before (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/not-applied (0.03s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/protected (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/unknown-snapshot (0.06s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/pending (0.07s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/corrupt (0.07s)
=== RUN   TestReviewGateKickoffAndLegacyRules
=== RUN   TestReviewGateKickoffAndLegacyRules/dropout
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/test
--- PASS: TestReviewGateKickoffAndLegacyRules (0.40s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/dropout (0.12s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1 (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1 (0.07s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1 (0.07s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/test (0.06s)
=== RUN   TestReviewGateAbsentSnapshotCannotQualify
--- PASS: TestReviewGateAbsentSnapshotCannotQualify (0.16s)
=== RUN   TestReviewGateLegacyEvidenceNegatives
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/reset-contradiction
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/reset-contradiction
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/reset-contradiction
--- PASS: TestReviewGateLegacyEvidenceNegatives (0.48s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/valid-boundary (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-provenance (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/reset-contradiction (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/valid-boundary (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-provenance (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/reset-contradiction (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/valid-boundary (0.03s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-provenance (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/reset-contradiction (0.04s)
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored
--- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority (1.88s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing (0.05s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea (0.15s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote (0.05s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash (0.05s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob (0.04s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted (0.03s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored (0.10s)
=== RUN   TestQuotaFixupScopeWideningIsExplicit
--- PASS: TestQuotaFixupScopeWideningIsExplicit (0.56s)
=== RUN   TestQuotaFixupKnobOffRecordedManualChanges
--- PASS: TestQuotaFixupKnobOffRecordedManualChanges (0.26s)
=== RUN   TestQuotaFixupOffModeCatchupKeepsPreChangePath
    revision_test.go:195: off-mode catch-up: plain participants edit plus late round accepted through ordinary Before; immutable manual snapshot survives artifact cleanup
--- PASS: TestQuotaFixupOffModeCatchupKeepsPreChangePath (0.13s)
=== RUN   TestQuotaFixupClosedRevisionFrozen
--- PASS: TestQuotaFixupClosedRevisionFrozen (0.16s)
=== RUN   TestOwnerWideningFreezesRolesWithoutKickoffRewrite
--- PASS: TestOwnerWideningFreezesRolesWithoutKickoffRewrite (0.52s)
=== RUN   TestSuccessionSettlesWholeBatchAndRetainsFindings
--- PASS: TestSuccessionSettlesWholeBatchAndRetainsFindings (0.25s)
=== RUN   TestDraftArchiveReplayPreservesNewCanonical
--- PASS: TestDraftArchiveReplayPreservesNewCanonical (0.02s)
FAIL
FAIL	parley-deck-cli/internal/membership	29.625s
FAIL
```

## Outcomes & Retrospective

`PRIMARY` The CLI verifies an append-only `membership-history.json` and committed owner relays for a hand-run idea.
`PRIMARY` The current roster supplies the quorum.
`PRIMARY` The CLI recognizes former members as signers of votes they filed while eligible.
`PRIMARY` It retains their open vetoes, findings, and disputes and refuses changes that lack Git evidence.

`PRIMARY` In the isolated section 12 fixture, design consensus was `partial` with only `claude-1` missing, and review consensus was `ready`.
`PRIMARY` Both results had zero errors and zero open obligations.
`PRIMARY` Round 03 confirmed the legacy status output, the 9 baseline malformed ideas, and zero corpus status errors.

### Size

`PRIMARY` Codex-1 estimated 400 to 650 production lines in `round-03/codex-1.md`.
`PRIMARY` The facilitator recorded these counts against `bef2f57` in `completion-evidence.txt`.
`DERIVED` Production grew by 2,737 lines after deletions.

```text
production (no tests, no docs, no version files): 15 files, +3000 -263
tests: 3 files, +2241 -0
wc -l internal/protocol/manual_membership.go: 2407
```

`PRIMARY` Section 7 of the first review dates the estimate before the detailed round-05 rules.
`PRIMARY` Those rules required checks on all merge parents, votes at their original filing, archive contents, and the closing review for a substitute.
`PRIMARY` Fix-up cycle 1 removed the binary Git tree parser, the vote filter for returning members, and the English keyword test for permanent departure.
`PRIMARY` F-02 also required changes outside the original file list so that status and run planning could share one workspace read.

### Lessons from review

- `PRIMARY` **Round 01, F-01.** A merge lost a veto and a critical finding from the parent that still included the departing signer.
  `DERIVED` Put the departure and the filings on separate parents.
  `DERIVED` Test both parent orders and check the retained IDs and paths as well as triage.
- `PRIMARY` **Round 01, F-02.** A status sweep on a deck without manual records started 1,393 Git processes and still returned the expected output.
  `DERIVED` Measure the full command on decks with zero and one record.
  `DERIVED` Count Git processes, time fresh runs, and compare the results.
- `PRIMARY` **Round 02, F-12.** Git reported an addition and a deletion for the same path.
  `PRIMARY` The loader could discard the child entry and lose a filed veto.
  `DERIVED` Test both directions of a path type change and compare the entries with `git ls-tree`.
  `DERIVED` Check retained obligations, conflicting stores, and historical symlinks through consensus status.
- `PRIMARY` **Round 03.** Hermes-1 confirmed both replacement directions.
  `PRIMARY` All three regression cases failed without the fix and passed with it.
  `PRIMARY` The round reported zero new findings.

### Open work

- `PRIMARY` **Release.** The owner approved CLI 1.58.0 and skill 2.23.0 for release after implementation, review, all fixes, and completion of this record.
  `PRIMARY` AC-1 through AC-4 are the pre-release checks in `FINAL.md`.
  `PRIMARY` The facilitator still has to commit the completed record and merge PR 90 before release.
  `PRIMARY` An independent participant must verify each channel after publication. [Owner relay](../../inbox/user-to-claude-1_excluded-known-signer_release-approval.md)
- `PRIMARY` **Release channels.** GitHub release assets, the Homebrew formulas, and the skill WinGet package still need publication and independent checks.
  `PRIMARY` The skill release guide requires WinGet manifest hashes from the published GitHub assets.
- `PRIMARY` **Owner actions.** The owner controls npm publication with a one-time password and any attended `parley protocol publish`.
  `PRIMARY` This change requires no core publication.
  `PRIMARY` The CLI WinGet package stays on hold while Windows CI fails.
- `PRIMARY` **Backfill on `addons-ste100` (FINAL.md item 7 and section 12).** After the CLI and skill ship, the facilitator merges released `main` and preserves `91e2f2d..7231049`.
  `PRIMARY` The facilitator commits both owner relays together, then commits `membership-history.json` separately.
- `PRIMARY` **AC-5 on PR 89.** Check design `partial` with only `claude-1` missing and review `ready` with both current signers.
  `PRIMARY` Both results must list `hermes-1` and `claude-1`, with zero errors and zero open obligations.
  `PRIMARY` Both corpus tests must pass with the 9 baseline malformed ideas and zero status errors.
  `PRIMARY` Compare the prompt, design consensus, FINAL, and review consensus against `7231049`.
  `PRIMARY` Each diff must be empty.
- `PRIMARY` **PR 89 merge.** An independent reviewer must confirm that each relay JSON matches the owner's selected option.
  `PRIMARY` The owner relay permits the facilitator to merge after release, AC-5, and successful macOS and Ubuntu CI on that PR.
- `PRIMARY` **Design follow-up.** `FINAL.md` item 1 defers `closed-idea-quorum-integrity` to a separate idea under owner direction.
  `PRIMARY` It covers tamper protection for closed ideas without a quota or manual membership record.
- `PRIMARY` **Timing observation.** The cause of the facilitator's first `1.01s` status run stays open in `review/consensus.md`.
  `PRIMARY` The reviewer's three runs met the limit.
- `PRIMARY` **Deferred review follow-ups.** Each signed review consensus lists `None.` under `Deferred follow-ups`.

## Phase 5 commit handoff

The facilitator can record these commits in order. Each file occurs once.

1. `[codex-1] excluded-known-signer: withdraw the veto identity escalation`
   - `parley-deck/inbox/codex-1-to-user_excluded-known-signer_veto-identity.md`
2. `[codex-1] excluded-known-signer: verify manual membership and filed votes against Git history`
   - `internal/protocol/manual_membership.go`
   - `internal/protocol/manual_membership_test.go`
   - `internal/protocol/quota.go`
   - `internal/protocol/quota_retained.go`
   - `internal/protocol/signoff_parse.go`
   - `internal/protocol/workspace.go`
3. `[codex-1] excluded-known-signer: enforce recorded membership before consensus and quota writes`
   - `internal/consensus/consensus.go`
   - `internal/consensus/manual_membership_test.go`
   - `internal/membership/revision.go`
4. `[codex-1] excluded-known-signer: check full Git history on macOS and Ubuntu`
   - `.github/workflows/tests.yml`
5. `[codex-1] excluded-known-signer: IMPLEMENTATION.md — ready for review`
   - `parley-deck/ideas/excluded-known-signer/IMPLEMENTATION.md`

## Fix-up cycle 1

Codex-1 applied fix-up cycle 1 on 2026-12-13.

Codex-1 used the signed cycle 1 review. Both participants signed ACCEPT. The worktree starts at `94940795041e6a66fc09927ceaa8985a39b445b0`. `PRIMARY` The facilitator recorded the code in `0a12ae7`, `643d211` and the execution record in `dacfdbe`.

The Phase 8 protocol packet used `context_mode: full`. Both hashes equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`. The fallback reason is empty.

### Fixes applied

**F-01. Retain obligations at merges.** The reader compares each parent roster with the child roster. Both parent orders retain the same veto and finding. The test checks both IDs and paths.

Code and tests appear at `internal/protocol/manual_membership.go:1998`, `internal/consensus/manual_membership_test.go:1019`.

```text
manual_membership_test.go:1022: status: ready errors=[] missing=[] retained=[], err=<nil>; want blocked
ok  	parley-deck-cli/internal/consensus	1.101s
```

**F-02. Read membership once per status sweep.** Workspace status supplies the same membership to consensus, run lookup, and the next-action planner. A new read checks Git and the working files again. Git supplies changed paths and modes. A separate parent graph preserves every edge. The reader batches blob reads.

Code and tests appear at `internal/protocol/workspace.go:341`, `internal/protocol/manual_membership.go:468`, `internal/consensus/consensus.go:94`, `internal/runstate/runstate.go:320`, `internal/runplan/runplan.go:55`, `internal/app/app_test.go:1854`, `internal/consensus/manual_membership_test.go:1054`, `internal/consensus/manual_membership_test.go:1373`.

```text
app_test.go:1883: status [] started 29 Git processes, want at most 3
ok  	parley-deck-cli/internal/app	0.452s
ok  	parley-deck-cli/internal/protocol	14.732s
ok  	parley-deck-cli/internal/consensus	1.272s
```

**F-03. Check every appended field.** The reader checks each suffix line in active and archived decisions. It rejects extra prose, headings, duplicate fields, and incomplete votes. An append refusal preserves both files.

Code and tests appear at `internal/protocol/signoff_parse.go:139`, `internal/protocol/manual_membership_test.go:649`, `internal/consensus/manual_membership_test.go:1083`.

```text
manual_membership_test.go:667: consensus.md suffix "\n### Signoff: b - 2026-12-12\nStatus: accept\n## Addendum\n": valid=true
ok  	parley-deck-cli/internal/protocol	0.347s
ok  	parley-deck-cli/internal/consensus	2.766s
```

**F-04. Accept separator whitespace.** The reader accepts spaces, tabs, LF, and normalized CRLF at a line boundary. CLI archives require the exact reason delimiter.

Code and tests appear at `internal/protocol/signoff_parse.go:95`, `internal/protocol/manual_membership_test.go:673`, `internal/consensus/manual_membership_test.go:1108`.

```text
manual_membership_test.go:683: end "\n" suffix "\n": valid=false
ok  	parley-deck-cli/internal/protocol	0.380s
ok  	parley-deck-cli/internal/consensus	0.738s
```

**F-05. Report the affected decision and vote.** The requested decision supplies its current signoff syntax errors. The reader checks each protected occurrence and reports the affected voter. A lost vote still takes precedence over a missing target.

Code and tests appear at `internal/protocol/manual_membership.go:1811`, `internal/consensus/consensus.go:153`, `internal/consensus/manual_membership_test.go:1122`, `internal/consensus/manual_membership_test.go:1163`.

```text
manual_membership_test.go:1128: [line 11: unknown signoff status "bogus" line 8: unrecorded historical signoff for codex-1 line 11: unrecorded historical signoff for hermes-1]
ok  	parley-deck-cli/internal/consensus	2.760s
```

**F-06. Check manual membership before mutation.** Quota import, the projection lock, and finalize use the manual store gate. All four mutations return the status error for a missing prompt or directory. The test compares the tree after each refusal.

Code and tests appear at `internal/protocol/manual_membership.go:2386`, `internal/membership/revision.go:19`, `internal/membership/lock.go:89`, `internal/consensus/consensus.go:426`, `internal/consensus/manual_membership_test.go:1193`.

```text
manual_membership_test.go:1200: draft: open /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestManualMutationWithMissingSource00-prompt.md97884894/001/parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md: no such file or directory, want manual membership: prompt differs from recorded membership and identical tree
ok  	parley-deck-cli/internal/consensus	1.463s
```

**F-07. Preserve an eligible vote after return.** The reader removes only a disposed veto from effective votes. A duplicate append leaves the file intact. The veto control also checks a second veto at a new position.

Code and tests appear at `internal/protocol/manual_membership.go:1700`, `internal/consensus/manual_membership_test.go:997`, `internal/consensus/manual_membership_test.go:710`.

```text
manual_membership_test.go:991: status: partial errors=[] missing=[codex-1] retained=[], err=<nil>; want ready
ok  	parley-deck-cli/internal/consensus	8.471s
```

**F-08. Identify duplicate committed role keys.** The committed parser returns the key name. A duplicate key in the working file returns the prompt drift error.

Code and tests appear at `internal/protocol/manual_membership.go:1361`, `internal/consensus/manual_membership_test.go:1229`.

```text
manual_membership_test.go:1217: manual membership: prompt differs from recorded membership
ok  	parley-deck-cli/internal/consensus	1.453s
```

**F-09. Prove the CLI archive boundary.** The reader carries the source decision through the replacement edge, including an unsigned source or an archive before kickoff. A reason supplies no votes. An ambiguous vote produces a diagnostic at its header.

Code and tests appear at `internal/protocol/manual_membership.go:1811`, `internal/protocol/manual_membership.go:1998`, `internal/consensus/manual_membership_test.go:1248`, `internal/consensus/manual_membership_test.go:985`.

```text
manual_membership_test.go:1267: status: blocked errors=[] missing=[] retained=[obligation-e392204423de3fd98677bdfced88f8cbc6db59229ff7d39a1ecf3af9dbcba172: veto from round-01-consensus-aborted-01.md], err=<nil>; want ready
ok  	parley-deck-cli/internal/consensus	10.033s
```

**F-10. Accept explicit clean review sections.** The strict close check accepts the four historical clean sections and an empty template. A real finding, a contradictory body, or an empty severity title prevents admission.

Code and tests appear at `internal/protocol/manual_membership.go:2041`, `internal/consensus/manual_membership_test.go:146`.

```text
manual_membership_test.go:375: status:  errors=[] missing=[] retained=[], err=manual membership: invalid admission for claude-1; want partial
ok  	parley-deck-cli/internal/consensus	4.966s
```

**Size item 2. Remove the free-text departure rule.** The reader checks prior quota snapshots for the same idea. It applies the quota history validator and History.Dropped to the named agent. An incomplete history prevents admission. A ruling about another agent permits an authorized return.

Code and tests appear at `internal/protocol/manual_membership.go:1245`, `internal/quota/history.go:170`, `internal/consensus/manual_membership_test.go:1300`, `internal/consensus/manual_membership_test.go:762`.

```text
manual_membership_test.go:1355: accepted return
ok  	parley-deck-cli/internal/consensus	7.310s
ok  	parley-deck-cli/internal/quota	0.442s
```

**F-11. Pin the closing review at execution.** The test changes only review prose at execution. The original closing review remains valid. The mutant disabled only the pinned-byte comparison. The production comparison and its identical-blob control passed.

Code and tests appear at `internal/protocol/manual_membership.go:1461`, `internal/consensus/manual_membership_test.go:309`.

```text
manual_membership_test.go:363: accepted invalid evidence
ok  	parley-deck-cli/internal/consensus	1.621s
```

### F-02 measurements

A wrapper on `PATH` counted each Git invocation. Each cell has three serial runs in fresh CLI processes. Each figure gives elapsed seconds and Git calls. Both binaries used the same wrapper, checkout, and output destination. The baseline binary includes F-01. It predates the status changes.

The zero-record deck has 111 idea directories. The one-record fixture uses `7231049e6ce59f43075d3ef546450b41a925bd19` and the two section 12 fixture commits. The fixture has its own index, branches, and working files.

| Records | Status format | Before, seconds / calls | After, seconds / calls |
|---:|---|---|---|
| 0 | human | 14.483 / 1393, 12.534 / 1393, 12.382 / 1393 | 0.537 / 3, 0.129 / 3, 0.131 / 3 |
| 0 | json | 1.502 / 157, 1.525 / 157, 1.535 / 157 | 0.126 / 3, 0.125 / 3, 0.128 / 3 |
| 1 | human | 47.263 / 2749, 50.078 / 2749, 54.925 / 2749 | 0.428 / 13, 0.374 / 13, 0.372 / 13 |
| 1 | json | 7.003 / 311, 7.625 / 311, 6.602 / 311 | 0.369 / 13, 0.371 / 13, 0.348 / 13 |


The full status JSON matched after exclusion of `last_event_age`. The human output matched after exclusion of elapsed event ages. The single-idea results matched for both decisions on each deck. Each of the four JSON summaries preserved both signoffs and all error fields.

```text
zero False {'triage': 'reserved', 'missing': None, 'errors': None, 'participants': ['codex-1', 'hermes-1'], 'retained_obligations': None}
zero True {'triage': 'ready', 'missing': None, 'errors': None, 'participants': ['codex-1', 'hermes-1'], 'retained_obligations': None}
one False {'triage': 'partial', 'missing': ['claude-1'], 'errors': None, 'participants': ['hermes-1', 'claude-1'], 'retained_obligations': None}
one True {'triage': 'ready', 'missing': None, 'errors': None, 'participants': ['hermes-1', 'claude-1'], 'retained_obligations': None}
```

### Scope and size

Cycle 1 removes the binary Git tree decoder, HEAD cache, admission-period vote filter, and English permanent-departure rule. The run planner also needed the workspace result. It previously opened consensus again for each completed round. The trajectory verifier uses the shared workspace lookup.

`internal/protocol/manual_membership.go` has 2,404 lines. The reviewed file had 2,437 lines. The code and test diff against the handoff HEAD follows.

```text
14	23	internal/app/app.go
43	0	internal/app/app_test.go
1	1	internal/app/trajectory_verify.go
25	35	internal/consensus/consensus.go
454	18	internal/consensus/manual_membership_test.go
1	1	internal/membership/lock.go
2	8	internal/membership/revision.go
276	309	internal/protocol/manual_membership.go
43	1	internal/protocol/manual_membership_test.go
35	4	internal/protocol/signoff_parse.go
179	55	internal/protocol/workspace.go
7	2	internal/quota/history.go
21	16	internal/runplan/runplan.go
38	35	internal/runstate/runstate.go
```

### Validation evidence for cycle 1

Go commands ran one at a time with `GOCACHE=$PWD/.gocache`, `GOMAXPROCS=2`, and `GOFLAGS=-p=2`. The host checks reported load below 18 and available memory. The sandbox refused `sysctl vm.swapusage` with `sysctl: sysctl fmt -1 1024 1: Operation not permitted`.

**AC-1.** Build and vet each exited 0 with empty output.

```sh
go build ./...
go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/... ./internal/app/... ./internal/runstate/... ./internal/runplan/...
```

**AC-2.** The protocol, consensus, and quota packages passed. Both corpus tests passed. `PRIMARY` The host run at `dacfdbe` passed `internal/membership` (`checks-dacfdbe.txt`). The package command exited 1.

```sh
go test -v ./internal/protocol ./internal/consensus ./internal/quota ./internal/membership -count=1 -p 2
```

```text
ok  	parley-deck-cli/internal/protocol	19.913s
--- PASS: TestLiveDeckConsensusCorpusMalformedNotAboveBase (8.69s)
--- PASS: TestLiveDeckConsensusCorpusNoStatusErrors (8.20s)
ok  	parley-deck-cli/internal/consensus	98.638s
ok  	parley-deck-cli/internal/quota	1.565s
    cycle2_test.go:213: unsettled writer for idea native-crash: c10ad9d8-3d2c-4b97-b614-59f3d8f49de2: only proven-dead local supervisor, writer and process group may be settled; stop/verify the original host's supervisor and writer, then run parley quota recover; legacy or unknown identity requires restoration of authentic terminal evidence, never a fabricated settlement
--- FAIL: TestQuotaCycle2NativeCrashWriter (0.24s)
FAIL	parley-deck-cli/internal/membership	27.368s
```

<details>
<summary>Full AC-2 command output</summary>

```text
=== RUN   TestEmbeddedDefaultMatchesLiveDeck
--- PASS: TestEmbeddedDefaultMatchesLiveDeck (0.00s)
=== RUN   TestDefaultCooperationForInit
--- PASS: TestDefaultCooperationForInit (0.00s)
=== RUN   TestNoSection2AsAStoreInstructions
    drift_test.go:346: skipping bundled skill protocol: open ../../../parley-deck-skill/skills/parley-deck/references/COOPERATION.md: no such file or directory (sibling checkout not present)
    drift_test.go:346: skipping skill SKILL.md: open ../../../parley-deck-skill/skills/parley-deck/SKILL.md: no such file or directory (sibling checkout not present)
    drift_test.go:355: NOTE: checked 2 of 4 surfaces — the bundled skill protocol and SKILL.md live in the sibling parley-deck-skill checkout and were not readable here; they are NOT enforced by this run
--- PASS: TestNoSection2AsAStoreInstructions (0.00s)
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/the_hand-written_literal
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/what_roster_render_emits
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/tight_padding,_no_State
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/wildly_padded
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/a_renamed_column_is_NOT_this_table
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/a_shorter_header_is_NOT_this_table
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/prose_that_mentions_the_columns
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/the_host-handle_table_is_a_different_table
--- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/the_hand-written_literal (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/what_roster_render_emits (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/tight_padding,_no_State (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/wildly_padded (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/a_renamed_column_is_NOT_this_table (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/a_shorter_header_is_NOT_this_table (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/prose_that_mentions_the_columns (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/the_host-handle_table_is_a_different_table (0.00s)
=== RUN   TestActiveExecutionHistoryChainAndCorruption
--- PASS: TestActiveExecutionHistoryChainAndCorruption (0.03s)
=== RUN   TestDraftRecoveryIntegrityAndExactBinding
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/consensus.md
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/FINAL.md
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/review/consensus.md
--- PASS: TestDraftRecoveryIntegrityAndExactBinding (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/consensus.md (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/FINAL.md (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/review/consensus.md (0.00s)
=== RUN   TestImplementerDesignationFourStates
=== RUN   TestImplementerDesignationFourStates/key_absent
=== RUN   TestImplementerDesignationFourStates/present_empty
=== RUN   TestImplementerDesignationFourStates/present_whitespace
=== RUN   TestImplementerDesignationFourStates/none
=== RUN   TestImplementerDesignationFourStates/none_any_casing
=== RUN   TestImplementerDesignationFourStates/none_padded
=== RUN   TestImplementerDesignationFourStates/id
=== RUN   TestImplementerDesignationFourStates/double-quoted_id
=== RUN   TestImplementerDesignationFourStates/single-quoted_id
=== RUN   TestImplementerDesignationFourStates/malformed_inline_comment_never_repaired
--- PASS: TestImplementerDesignationFourStates (0.00s)
    --- PASS: TestImplementerDesignationFourStates/key_absent (0.00s)
    --- PASS: TestImplementerDesignationFourStates/present_empty (0.00s)
    --- PASS: TestImplementerDesignationFourStates/present_whitespace (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none_any_casing (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none_padded (0.00s)
    --- PASS: TestImplementerDesignationFourStates/id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/double-quoted_id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/single-quoted_id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/malformed_inline_comment_never_repaired (0.00s)
=== RUN   TestReadImplementerDesignationBareKeyIsPresentEmpty
--- PASS: TestReadImplementerDesignationBareKeyIsPresentEmpty (0.00s)
=== RUN   TestResolveImplementerChain
--- PASS: TestResolveImplementerChain (0.00s)
=== RUN   TestImplementerSourceDistinctions
--- PASS: TestImplementerSourceDistinctions (0.00s)
=== RUN   TestDesignationRecordsRequireConfirmation
--- PASS: TestDesignationRecordsRequireConfirmation (0.00s)
=== RUN   TestConfirmationRecordsAreFailClosed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/control:_confirmed_waiver
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/control:_marker_any_casing
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/zcode_case:_negated_marker
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/negated_reason_with_valid_tail
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/unconfirmed_reason_with_valid_tail
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/claude_MAJOR-3:_waiver_naming_kimi-10_against_kimi-1
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/claude_B5:_prefix_collision_zz-impl-2_vs_zz-impl
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/VC-D:_invalid_calendar_date
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/missing_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/empty_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-yet-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_hyphenated_un-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_space-separated_un_confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_cased_UN-Confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_cannot-confirmed_is_not_a_negation
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_unconfirmedness_is_not_the_enumerated_negation
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_run_confirmed_stays_a_plain_reason
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_em-dash_detail_is_not_a_separator_(NIT-2(a))
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/control:_confirmed_pair
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/zcode_case:_negated_marker
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/VC-D:_invalid_calendar_date
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/missing_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/same-id_tier_change_(the_documented_exit)
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-yet-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_hyphenated_un-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_space-separated_un_confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_boundary:_cannot-confirmed_is_not_a_negation
--- PASS: TestConfirmationRecordsAreFailClosed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/control:_confirmed_waiver (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/control:_marker_any_casing (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/zcode_case:_negated_marker (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/negated_reason_with_valid_tail (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/unconfirmed_reason_with_valid_tail (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/claude_MAJOR-3:_waiver_naming_kimi-10_against_kimi-1 (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/claude_B5:_prefix_collision_zz-impl-2_vs_zz-impl (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/VC-D:_invalid_calendar_date (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/missing_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/empty_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-yet-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_hyphenated_un-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_space-separated_un_confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_cased_UN-Confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_cannot-confirmed_is_not_a_negation (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_unconfirmedness_is_not_the_enumerated_negation (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_run_confirmed_stays_a_plain_reason (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_em-dash_detail_is_not_a_separator_(NIT-2(a)) (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/control:_confirmed_pair (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/zcode_case:_negated_marker (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/VC-D:_invalid_calendar_date (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/missing_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/same-id_tier_change_(the_documented_exit) (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-yet-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_hyphenated_un-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_space-separated_un_confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_boundary:_cannot-confirmed_is_not_a_negation (0.00s)
=== RUN   TestInitFillsWorkspaceAndCreatedDate
--- PASS: TestInitFillsWorkspaceAndCreatedDate (0.00s)
=== RUN   TestStaticBootstrapTemplateKeepsItsPlaceholders
--- PASS: TestStaticBootstrapTemplateKeepsItsPlaceholders (0.00s)
=== RUN   TestManualSignoffArchiveBoundary
--- PASS: TestManualSignoffArchiveBoundary (0.00s)
=== RUN   TestManualReplay
=== RUN   TestManualReplay/facilitator
=== RUN   TestManualReplay/organizer
=== RUN   TestManualReplay/no_authority
=== RUN   TestManualReplay/different_facilitator
=== RUN   TestManualReplay/wrong_organizer
=== RUN   TestManualReplay/nonparticipant_organizer
=== RUN   TestManualReplay/duplicate_facilitator
=== RUN   TestManualReplay/conflicting_roles
=== RUN   TestManualReplay/lenses
=== RUN   TestManualReplay/bad_role
=== RUN   TestManualReplay/duplicate_roster
=== RUN   TestManualReplay/no-op
=== RUN   TestManualReplay/extra_admission
=== RUN   TestManualReplay/outsider_initial
=== RUN   TestManualReplay/outsider_after
=== RUN   TestManualReplay/omitted_reversal
=== RUN   TestManualReplay/track_drift
=== RUN   TestManualReplay/wrong_kickoff
=== RUN   TestManualReplay/worktree_edit
=== RUN   TestManualReplay/worktree_delete
=== RUN   TestManualReplay/committed_delete
=== RUN   TestManualReplay/symlink
=== RUN   TestManualReplay/index_only
=== RUN   TestManualReplay/retry
=== RUN   TestManualReplay/unrelated_commit
=== RUN   TestManualReplay/wrong_selection
=== RUN   TestManualReplay/same_P
=== RUN   TestManualReplay/relay_after_T
=== RUN   TestManualReplay/relay_at_T
=== RUN   TestManualReplay/escape
=== RUN   TestManualReplay/wrong_mode
=== RUN   TestManualReplay/wrong_blob
=== RUN   TestManualReplay/bad_digest
=== RUN   TestManualReplay/alias
=== RUN   TestManualReplay/non-Git
=== RUN   TestManualReplay/shallow
=== RUN   TestManualReplay/live_roster
=== RUN   TestManualReplay/live_track
=== RUN   TestManualReplay/committed_roster_divergence
=== RUN   TestManualReplay/unknown_key
=== RUN   TestManualReplay/malformed_predecessor
=== RUN   TestManualReplay/truncation
=== RUN   TestManualReplay/rewrite
=== RUN   TestManualReplay/wrong_from
=== RUN   TestManualReplay/wrong_to
=== RUN   TestManualReplay/wrong_idea
=== RUN   TestManualReplay/mismatched_JSON
--- PASS: TestManualReplay (9.84s)
    --- PASS: TestManualReplay/facilitator (0.20s)
    --- PASS: TestManualReplay/organizer (0.20s)
    --- PASS: TestManualReplay/no_authority (0.22s)
    --- PASS: TestManualReplay/different_facilitator (0.20s)
    --- PASS: TestManualReplay/wrong_organizer (0.19s)
    --- PASS: TestManualReplay/nonparticipant_organizer (0.20s)
    --- PASS: TestManualReplay/duplicate_facilitator (0.18s)
    --- PASS: TestManualReplay/conflicting_roles (0.18s)
    --- PASS: TestManualReplay/lenses (0.20s)
    --- PASS: TestManualReplay/bad_role (0.18s)
    --- PASS: TestManualReplay/duplicate_roster (0.18s)
    --- PASS: TestManualReplay/no-op (0.17s)
    --- PASS: TestManualReplay/extra_admission (0.20s)
    --- PASS: TestManualReplay/outsider_initial (0.18s)
    --- PASS: TestManualReplay/outsider_after (0.18s)
    --- PASS: TestManualReplay/omitted_reversal (0.24s)
    --- PASS: TestManualReplay/track_drift (0.21s)
    --- PASS: TestManualReplay/wrong_kickoff (0.18s)
    --- PASS: TestManualReplay/worktree_edit (0.18s)
    --- PASS: TestManualReplay/worktree_delete (0.22s)
    --- PASS: TestManualReplay/committed_delete (0.27s)
    --- PASS: TestManualReplay/symlink (0.19s)
    --- PASS: TestManualReplay/index_only (0.21s)
    --- PASS: TestManualReplay/retry (0.23s)
    --- PASS: TestManualReplay/unrelated_commit (0.21s)
    --- PASS: TestManualReplay/wrong_selection (0.20s)
    --- PASS: TestManualReplay/same_P (0.23s)
    --- PASS: TestManualReplay/relay_after_T (0.25s)
    --- PASS: TestManualReplay/relay_at_T (0.24s)
    --- PASS: TestManualReplay/escape (0.18s)
    --- PASS: TestManualReplay/wrong_mode (0.21s)
    --- PASS: TestManualReplay/wrong_blob (0.18s)
    --- PASS: TestManualReplay/bad_digest (0.18s)
    --- PASS: TestManualReplay/alias (0.25s)
    --- PASS: TestManualReplay/non-Git (0.21s)
    --- PASS: TestManualReplay/shallow (0.32s)
    --- PASS: TestManualReplay/live_roster (0.21s)
    --- PASS: TestManualReplay/live_track (0.21s)
    --- PASS: TestManualReplay/committed_roster_divergence (0.21s)
    --- PASS: TestManualReplay/unknown_key (0.21s)
    --- PASS: TestManualReplay/malformed_predecessor (0.21s)
    --- PASS: TestManualReplay/truncation (0.21s)
    --- PASS: TestManualReplay/rewrite (0.21s)
    --- PASS: TestManualReplay/wrong_from (0.23s)
    --- PASS: TestManualReplay/wrong_to (0.24s)
    --- PASS: TestManualReplay/wrong_idea (0.23s)
    --- PASS: TestManualReplay/mismatched_JSON (0.23s)
=== RUN   TestManualStrictJSON
--- PASS: TestManualStrictJSON (0.11s)
=== RUN   TestManualMergeParents
=== RUN   TestManualMergeParents/false/compatible
=== RUN   TestManualMergeParents/false/second_parent
=== RUN   TestManualMergeParents/false/divergent
=== RUN   TestManualMergeParents/false/rewritten
=== RUN   TestManualMergeParents/false/record_loss
=== RUN   TestManualMergeParents/false/incomparable
=== RUN   TestManualMergeParents/false/new_transition
=== RUN   TestManualMergeParents/false/ambiguous_evidence
=== RUN   TestManualMergeParents/true/compatible
=== RUN   TestManualMergeParents/true/second_parent
=== RUN   TestManualMergeParents/true/divergent
=== RUN   TestManualMergeParents/true/rewritten
=== RUN   TestManualMergeParents/true/record_loss
=== RUN   TestManualMergeParents/true/incomparable
=== RUN   TestManualMergeParents/true/new_transition
=== RUN   TestManualMergeParents/true/ambiguous_evidence
--- PASS: TestManualMergeParents (4.02s)
    --- PASS: TestManualMergeParents/false/compatible (0.24s)
    --- PASS: TestManualMergeParents/false/second_parent (0.29s)
    --- PASS: TestManualMergeParents/false/divergent (0.25s)
    --- PASS: TestManualMergeParents/false/rewritten (0.26s)
    --- PASS: TestManualMergeParents/false/record_loss (0.23s)
    --- PASS: TestManualMergeParents/false/incomparable (0.26s)
    --- PASS: TestManualMergeParents/false/new_transition (0.24s)
    --- PASS: TestManualMergeParents/false/ambiguous_evidence (0.26s)
    --- PASS: TestManualMergeParents/true/compatible (0.24s)
    --- PASS: TestManualMergeParents/true/second_parent (0.25s)
    --- PASS: TestManualMergeParents/true/divergent (0.25s)
    --- PASS: TestManualMergeParents/true/rewritten (0.26s)
    --- PASS: TestManualMergeParents/true/record_loss (0.24s)
    --- PASS: TestManualMergeParents/true/incomparable (0.27s)
    --- PASS: TestManualMergeParents/true/new_transition (0.23s)
    --- PASS: TestManualMergeParents/true/ambiguous_evidence (0.26s)
=== RUN   TestManualPublicationBoundary
--- PASS: TestManualPublicationBoundary (0.17s)
=== RUN   TestManualSnapshotsWithCompatibleThirdParent
--- PASS: TestManualSnapshotsWithCompatibleThirdParent (0.56s)
=== RUN   TestManualSeparateRecordPrefixes
--- PASS: TestManualSeparateRecordPrefixes (0.30s)
=== RUN   TestManualStoreInPinnedTree
--- PASS: TestManualStoreInPinnedTree (0.21s)
=== RUN   TestManualRecordedSlugAfterDirectoryRemoval
--- PASS: TestManualRecordedSlugAfterDirectoryRemoval (0.18s)
=== RUN   TestManualDiscoveryAfterUnshallow
--- PASS: TestManualDiscoveryAfterUnshallow (0.35s)
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/extra_admission
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/missing_admission
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/unrelated_evidence
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/missing_blob
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/path_traversal
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/late_authority
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/same_transition
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/unpublished_prior
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/retro_without_prior
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/copied_original
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/symlinked_prior
--- PASS: TestManualOwnerAuthorityAndAdmissionErrors (3.72s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/extra_admission (0.33s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/missing_admission (0.37s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/unrelated_evidence (0.38s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/missing_blob (0.34s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/path_traversal (0.31s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/late_authority (0.27s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/same_transition (0.27s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/unpublished_prior (0.37s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/retro_without_prior (0.34s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/copied_original (0.33s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/symlinked_prior (0.43s)
=== RUN   TestManualProtectedSuffixFields
--- PASS: TestManualProtectedSuffixFields (0.00s)
=== RUN   TestManualProtectedSeparator
--- PASS: TestManualProtectedSeparator (0.00s)
=== RUN   TestReadRosterIDs
--- PASS: TestReadRosterIDs (0.00s)
=== RUN   TestReadRosterIDsMissing
--- PASS: TestReadRosterIDsMissing (0.00s)
=== RUN   TestCreateIdeaFullProvenanceOutsideFence
--- PASS: TestCreateIdeaFullProvenanceOutsideFence (0.00s)
=== RUN   TestValidateRoundOneArtifactRequiresExistingAlternatives
--- PASS: TestValidateRoundOneArtifactRequiresExistingAlternatives (0.00s)
=== RUN   TestValidateRoundOneArtifactUnreadable
--- PASS: TestValidateRoundOneArtifactUnreadable (0.00s)
=== RUN   TestReadFrontmatter
--- PASS: TestReadFrontmatter (0.00s)
=== RUN   TestInitWorkspaceAndStatus
--- PASS: TestInitWorkspaceAndStatus (0.01s)
=== RUN   TestInitWorkspaceWritesConsumerVersionMeta
--- PASS: TestInitWorkspaceWritesConsumerVersionMeta (0.00s)
=== RUN   TestCreateIdeaWithExclusionsRecordsExcluded
--- PASS: TestCreateIdeaWithExclusionsRecordsExcluded (0.00s)
=== RUN   TestCreateIdeaNoExclusionsOmitsExcludedLine
--- PASS: TestCreateIdeaNoExclusionsOmitsExcludedLine (0.00s)
=== RUN   TestTimestampedSlugShortensLongTask
--- PASS: TestTimestampedSlugShortensLongTask (0.00s)
=== RUN   TestTimestampedSlugFallsBackForEmptyTask
--- PASS: TestTimestampedSlugFallsBackForEmptyTask (0.00s)
=== RUN   TestInitWorkspaceWithTransportSeedsTransport
--- PASS: TestInitWorkspaceWithTransportSeedsTransport (0.01s)
PASS
ok  	parley-deck-cli/internal/protocol	19.913s
=== RUN   TestQuotaCycle3PendingDeclineDoesNotGrantMembership
--- PASS: TestQuotaCycle3PendingDeclineDoesNotGrantMembership (0.27s)
=== RUN   TestQuotaCycle3PendingDeclineBoundaries
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/accept
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/reserve
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/ordinary-block
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/quoted-note
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/mentioned-note
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/missing-counter
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/literal-status
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/outsider
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/review
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/policy-on
--- PASS: TestQuotaCycle3PendingDeclineBoundaries (0.57s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/accept (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/reserve (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/ordinary-block (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/quoted-note (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/mentioned-note (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/missing-counter (0.05s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/literal-status (0.05s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/outsider (0.05s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/review (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/policy-on (0.05s)
=== RUN   TestProtocolPhaseThreeTemplateConsensusReady
--- PASS: TestProtocolPhaseThreeTemplateConsensusReady (0.01s)
=== RUN   TestLiveDeckConsensusCorpusMalformedNotAboveBase
    consensus_gate_regression_test.go:106: malformed: integrate-parley-bidding-addon ([line 163: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: loop-engineering-research ([line 135: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS line 149: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: meta-protocol-change-devx-speed ([line 121: unknown signoff status "✅ ACCEPT — design is unanimous (✅ ×4, zero reservations). Owner approved the"])
    consensus_gate_regression_test.go:106: malformed: parley-design-skills ([line 405: duplicate signoff for codex-1 line 444: duplicate signoff for codex-1])
    consensus_gate_regression_test.go:106: malformed: protocol-restructure-appendices ([line 74: unknown signoff status "✅ ACCEPT — unanimous ✅ ×4. Proceeding to Phase 6 review of the reorder."])
    consensus_gate_regression_test.go:106: malformed: readme-skill-catalogue ([line 152: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: skills-cli-install-path ([line 151: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS line 156: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: sync-skill-protocol-fallback ([line 84: unknown signoff status "✅ ACCEPT — body verbatim + patch bump as I proposed; I accept the neutral-header" line 89: unknown signoff status "✅ ACCEPT — this is exactly the narrow hybrid I recommended (body verbatim, neutral" line 93: unknown signoff status "🟡 ACCEPT-WITH-RESERVATIONS — agrees body-verbatim + neutral header + patch. Reserves" line 99: unknown signoff status "✅ ACCEPT — recommended pure (A); the neutral-header exception is within my \"placeholder"])
    consensus_gate_regression_test.go:106: malformed: track-aware-driver ([line 108: unknown signoff status "✅ ACCEPT — unanimous on substance (2×✅, 1×🟡 whose reservation the test plan resolves)."])
    consensus_gate_regression_test.go:112: corpus: 89 consensus.md checked, 9 malformed (base 9)
--- PASS: TestLiveDeckConsensusCorpusMalformedNotAboveBase (8.69s)
=== RUN   TestDraftAndAppendSignoffTriage
--- PASS: TestDraftAndAppendSignoffTriage (0.11s)
=== RUN   TestMalformedSignoffs
--- PASS: TestMalformedSignoffs (0.01s)
=== RUN   TestManualStatusAliasesAffectTriage
--- PASS: TestManualStatusAliasesAffectTriage (0.01s)
=== RUN   TestFinalizeCreatesFinalAndUpdatesStatus
--- PASS: TestFinalizeCreatesFinalAndUpdatesStatus (0.15s)
=== RUN   TestReservedFinalizeRequiresOpenItems
--- PASS: TestReservedFinalizeRequiresOpenItems (0.08s)
=== RUN   TestReservedFinalizeSucceedsWithOpenItems
--- PASS: TestReservedFinalizeSucceedsWithOpenItems (0.11s)
=== RUN   TestReopenBlockedConsensus
--- PASS: TestReopenBlockedConsensus (0.02s)
=== RUN   TestReviewDraftUsesReviewPath
--- PASS: TestReviewDraftUsesReviewPath (0.02s)
=== RUN   TestDraftSelectsLatestRoundNumerically
--- PASS: TestDraftSelectsLatestRoundNumerically (0.03s)
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all
--- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus (0.35s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL (0.11s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final (0.11s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all (0.12s)
=== RUN   TestReviewExclusionReadsThePinNotTheDesignation
--- PASS: TestReviewExclusionReadsThePinNotTheDesignation (0.00s)
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/design_round
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_unresolvable
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_FINAL_drafter
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_pin
--- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/design_round (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_unresolvable (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_FINAL_drafter (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_pin (0.00s)
=== RUN   TestDropoutHistoricalBlockAndFindingsStayBinding
--- PASS: TestDropoutHistoricalBlockAndFindingsStayBinding (0.21s)
=== RUN   TestManualCompletedSubstitution
=== RUN   TestManualCompletedSubstitution/complete
=== RUN   TestManualCompletedSubstitution/review_changed_before_E
=== RUN   TestManualCompletedSubstitution/blocked
=== RUN   TestManualCompletedSubstitution/missing_voter
=== RUN   TestManualCompletedSubstitution/duplicate
=== RUN   TestManualCompletedSubstitution/fixes
=== RUN   TestManualCompletedSubstitution/wrong_revision
=== RUN   TestManualCompletedSubstitution/wrong_draft
=== RUN   TestManualCompletedSubstitution/no_repair
=== RUN   TestManualCompletedSubstitution/wrong_recipient
=== RUN   TestManualCompletedSubstitution/later_quote
=== RUN   TestManualCompletedSubstitution/missing_original
=== RUN   TestManualCompletedSubstitution/bad_original
=== RUN   TestManualCompletedSubstitution/late_evidence
=== RUN   TestManualCompletedSubstitution/unknown_disposition
=== RUN   TestManualCompletedSubstitution/quotation_only
=== RUN   TestManualCompletedSubstitution/unrelated_repair
=== RUN   TestManualCompletedSubstitution/absent_selection
=== RUN   TestManualCompletedSubstitution/late_echo
=== RUN   TestManualCompletedSubstitution/late_change
=== RUN   TestManualCompletedSubstitution/three_voters
=== RUN   TestManualCompletedSubstitution/third_voter_missing
=== RUN   TestManualCompletedSubstitution/standard_complete
=== RUN   TestManualCompletedSubstitution/fast_complete
=== RUN   TestManualCompletedSubstitution/successor_absent
=== RUN   TestManualCompletedSubstitution/independent_absent
=== RUN   TestManualCompletedSubstitution/strict_complete
=== RUN   TestManualCompletedSubstitution/strict_empty_placeholder
=== RUN   TestManualCompletedSubstitution/strict_detailed_placeholder
=== RUN   TestManualCompletedSubstitution/strict_contradictory
=== RUN   TestManualCompletedSubstitution/strict_empty_title
=== RUN   TestManualCompletedSubstitution/strict_unresolved
=== RUN   TestManualCompletedSubstitution/strict_limited_scope
=== RUN   TestManualCompletedSubstitution/strict_old_round
=== RUN   TestManualCompletedSubstitution/malformed_count
=== RUN   TestManualCompletedSubstitution/duplicate_gate
=== RUN   TestManualCompletedSubstitution/blocked_gate
=== RUN   TestManualCompletedSubstitution/absent_count
=== RUN   TestManualCompletedSubstitution/invalid_status
=== RUN   TestManualCompletedSubstitution/missing_notes
=== RUN   TestManualCompletedSubstitution/wrong_original_recipient
=== RUN   TestManualCompletedSubstitution/repair_by_implementer
=== RUN   TestManualCompletedSubstitution/unrelated_verified_repair
=== RUN   TestManualCompletedSubstitution/admission_at_P
=== RUN   TestManualCompletedSubstitution/wrong_prior_selection
--- PASS: TestManualCompletedSubstitution (33.35s)
    --- PASS: TestManualCompletedSubstitution/complete (0.70s)
    --- PASS: TestManualCompletedSubstitution/review_changed_before_E (0.53s)
    --- PASS: TestManualCompletedSubstitution/blocked (0.53s)
    --- PASS: TestManualCompletedSubstitution/missing_voter (0.52s)
    --- PASS: TestManualCompletedSubstitution/duplicate (0.52s)
    --- PASS: TestManualCompletedSubstitution/fixes (0.54s)
    --- PASS: TestManualCompletedSubstitution/wrong_revision (0.53s)
    --- PASS: TestManualCompletedSubstitution/wrong_draft (0.50s)
    --- PASS: TestManualCompletedSubstitution/no_repair (0.50s)
    --- PASS: TestManualCompletedSubstitution/wrong_recipient (0.53s)
    --- PASS: TestManualCompletedSubstitution/later_quote (0.54s)
    --- PASS: TestManualCompletedSubstitution/missing_original (0.55s)
    --- PASS: TestManualCompletedSubstitution/bad_original (0.55s)
    --- PASS: TestManualCompletedSubstitution/late_evidence (0.57s)
    --- PASS: TestManualCompletedSubstitution/unknown_disposition (0.54s)
    --- PASS: TestManualCompletedSubstitution/quotation_only (0.55s)
    --- PASS: TestManualCompletedSubstitution/unrelated_repair (0.67s)
    --- PASS: TestManualCompletedSubstitution/absent_selection (0.59s)
    --- PASS: TestManualCompletedSubstitution/late_echo (0.56s)
    --- PASS: TestManualCompletedSubstitution/late_change (0.48s)
    --- PASS: TestManualCompletedSubstitution/three_voters (1.06s)
    --- PASS: TestManualCompletedSubstitution/third_voter_missing (0.78s)
    --- PASS: TestManualCompletedSubstitution/standard_complete (1.11s)
    --- PASS: TestManualCompletedSubstitution/fast_complete (1.30s)
    --- PASS: TestManualCompletedSubstitution/successor_absent (1.07s)
    --- PASS: TestManualCompletedSubstitution/independent_absent (0.95s)
    --- PASS: TestManualCompletedSubstitution/strict_complete (1.12s)
    --- PASS: TestManualCompletedSubstitution/strict_empty_placeholder (1.04s)
    --- PASS: TestManualCompletedSubstitution/strict_detailed_placeholder (0.92s)
    --- PASS: TestManualCompletedSubstitution/strict_contradictory (0.94s)
    --- PASS: TestManualCompletedSubstitution/strict_empty_title (0.97s)
    --- PASS: TestManualCompletedSubstitution/strict_unresolved (0.96s)
    --- PASS: TestManualCompletedSubstitution/strict_limited_scope (0.85s)
    --- PASS: TestManualCompletedSubstitution/strict_old_round (0.64s)
    --- PASS: TestManualCompletedSubstitution/malformed_count (0.59s)
    --- PASS: TestManualCompletedSubstitution/duplicate_gate (0.58s)
    --- PASS: TestManualCompletedSubstitution/blocked_gate (0.52s)
    --- PASS: TestManualCompletedSubstitution/absent_count (0.71s)
    --- PASS: TestManualCompletedSubstitution/invalid_status (0.87s)
    --- PASS: TestManualCompletedSubstitution/missing_notes (0.93s)
    --- PASS: TestManualCompletedSubstitution/wrong_original_recipient (1.04s)
    --- PASS: TestManualCompletedSubstitution/repair_by_implementer (0.94s)
    --- PASS: TestManualCompletedSubstitution/unrelated_verified_repair (0.71s)
    --- PASS: TestManualCompletedSubstitution/admission_at_P (0.67s)
    --- PASS: TestManualCompletedSubstitution/wrong_prior_selection (1.06s)
=== RUN   TestManualMixedStoreBeforeMutation
=== RUN   TestManualMixedStoreBeforeMutation/quota-kickoff.json
=== RUN   TestManualMixedStoreBeforeMutation/quota-history
--- PASS: TestManualMixedStoreBeforeMutation (0.24s)
    --- PASS: TestManualMixedStoreBeforeMutation/quota-kickoff.json (0.13s)
    --- PASS: TestManualMixedStoreBeforeMutation/quota-history (0.11s)
=== RUN   TestLiveDeckConsensusCorpusNoStatusErrors
--- PASS: TestLiveDeckConsensusCorpusNoStatusErrors (8.20s)
=== RUN   TestManualLegacyExcludedIdeas
--- PASS: TestManualLegacyExcludedIdeas (1.17s)
=== RUN   TestManualArchiveAndAppend
=== RUN   TestManualArchiveAndAppend/active
=== RUN   TestManualArchiveAndAppend/ordinary
=== RUN   TestManualArchiveAndAppend/cli
=== RUN   TestManualArchiveAndAppend/combined_cli
=== RUN   TestManualArchiveAndAppend/combined_ordinary
=== RUN   TestManualArchiveAndAppend/crlf
=== RUN   TestManualArchiveAndAppend/no_final_newline
=== RUN   TestManualArchiveAndAppend/literal_heading
=== RUN   TestManualArchiveAndAppend/reason_with_vote
=== RUN   TestManualArchiveAndAppend/altered_vote
=== RUN   TestManualArchiveAndAppend/missing_vote
=== RUN   TestManualArchiveAndAppend/missing_archive
=== RUN   TestManualArchiveAndAppend/altered_archive
=== RUN   TestManualArchiveAndAppend/truncated_archive
=== RUN   TestManualArchiveAndAppend/wrong_archive
=== RUN   TestManualArchiveAndAppend/extra_former_vote
=== RUN   TestManualArchiveAndAppend/late_copy
=== RUN   TestManualArchiveAndAppend/forged_vote
=== RUN   TestManualArchiveAndAppend/altered_prefix
=== RUN   TestManualArchiveAndAppend/duplicate
=== RUN   TestManualArchiveAndAppend/live_append
=== RUN   TestManualArchiveAndAppend/former_append
--- PASS: TestManualArchiveAndAppend (8.13s)
    --- PASS: TestManualArchiveAndAppend/active (0.49s)
    --- PASS: TestManualArchiveAndAppend/ordinary (0.24s)
    --- PASS: TestManualArchiveAndAppend/cli (0.23s)
    --- PASS: TestManualArchiveAndAppend/combined_cli (0.20s)
    --- PASS: TestManualArchiveAndAppend/combined_ordinary (0.21s)
    --- PASS: TestManualArchiveAndAppend/crlf (0.24s)
    --- PASS: TestManualArchiveAndAppend/no_final_newline (0.23s)
    --- PASS: TestManualArchiveAndAppend/literal_heading (0.26s)
    --- PASS: TestManualArchiveAndAppend/reason_with_vote (0.23s)
    --- PASS: TestManualArchiveAndAppend/altered_vote (0.75s)
    --- PASS: TestManualArchiveAndAppend/missing_vote (0.85s)
    --- PASS: TestManualArchiveAndAppend/missing_archive (0.27s)
    --- PASS: TestManualArchiveAndAppend/altered_archive (0.28s)
    --- PASS: TestManualArchiveAndAppend/truncated_archive (0.27s)
    --- PASS: TestManualArchiveAndAppend/wrong_archive (0.28s)
    --- PASS: TestManualArchiveAndAppend/extra_former_vote (0.27s)
    --- PASS: TestManualArchiveAndAppend/late_copy (0.31s)
    --- PASS: TestManualArchiveAndAppend/forged_vote (0.21s)
    --- PASS: TestManualArchiveAndAppend/altered_prefix (0.80s)
    --- PASS: TestManualArchiveAndAppend/duplicate (0.80s)
    --- PASS: TestManualArchiveAndAppend/live_append (0.42s)
    --- PASS: TestManualArchiveAndAppend/former_append (0.30s)
=== RUN   TestManualPinnedReviewers
=== RUN   TestManualPinnedReviewers/standard/FINAL.md
=== RUN   TestManualPinnedReviewers/standard/IMPLEMENTATION.md
=== RUN   TestManualPinnedReviewers/fast/FINAL.md
=== RUN   TestManualPinnedReviewers/fast/IMPLEMENTATION.md
--- PASS: TestManualPinnedReviewers (3.61s)
    --- PASS: TestManualPinnedReviewers/standard/FINAL.md (0.86s)
    --- PASS: TestManualPinnedReviewers/standard/IMPLEMENTATION.md (0.89s)
    --- PASS: TestManualPinnedReviewers/fast/FINAL.md (0.92s)
    --- PASS: TestManualPinnedReviewers/fast/IMPLEMENTATION.md (0.94s)
=== RUN   TestManualFinalVotes
=== RUN   TestManualFinalVotes/collapsed
=== RUN   TestManualFinalVotes/separate
=== RUN   TestManualFinalVotes/unsigned_separate
=== RUN   TestManualFinalVotes/ineligible
=== RUN   TestManualFinalVotes/changed
=== RUN   TestManualFinalVotes/lost
=== RUN   TestManualFinalVotes/archived
=== RUN   TestManualFinalVotes/missing_consensus
=== RUN   TestManualFinalVotes/legacy
--- PASS: TestManualFinalVotes (4.09s)
    --- PASS: TestManualFinalVotes/collapsed (1.31s)
    --- PASS: TestManualFinalVotes/separate (0.22s)
    --- PASS: TestManualFinalVotes/unsigned_separate (0.22s)
    --- PASS: TestManualFinalVotes/ineligible (0.21s)
    --- PASS: TestManualFinalVotes/changed (0.22s)
    --- PASS: TestManualFinalVotes/lost (0.22s)
    --- PASS: TestManualFinalVotes/archived (0.27s)
    --- PASS: TestManualFinalVotes/missing_consensus (1.33s)
    --- PASS: TestManualFinalVotes/legacy (0.09s)
=== RUN   TestManualVetoOccurrenceAndReturn
--- PASS: TestManualVetoOccurrenceAndReturn (1.04s)
=== RUN   TestManualEligibilityAcrossReturn
=== RUN   TestManualEligibilityAcrossReturn/before_admission
=== RUN   TestManualEligibilityAcrossReturn/during_absence
=== RUN   TestManualEligibilityAcrossReturn/fresh_vote
=== RUN   TestManualEligibilityAcrossReturn/reservation
=== RUN   TestManualEligibilityAcrossReturn/consensus_reopen
=== RUN   TestManualEligibilityAcrossReturn/changed_slug
=== RUN   TestManualEligibilityAcrossReturn/other_dropout
=== RUN   TestManualEligibilityAcrossReturn/reused_ruling
=== RUN   TestManualEligibilityAcrossReturn/archived_ruling
=== RUN   TestManualEligibilityAcrossReturn/copied_ruling
=== RUN   TestManualEligibilityAcrossReturn/reattested_ruling
=== RUN   TestManualEligibilityAcrossReturn/fresh_removal
=== RUN   TestManualEligibilityAcrossReturn/explicit_next_decision
=== RUN   TestManualEligibilityAcrossReturn/ambiguous_next_decision
--- PASS: TestManualEligibilityAcrossReturn (6.00s)
    --- PASS: TestManualEligibilityAcrossReturn/before_admission (0.34s)
    --- PASS: TestManualEligibilityAcrossReturn/during_absence (0.35s)
    --- PASS: TestManualEligibilityAcrossReturn/fresh_vote (0.67s)
    --- PASS: TestManualEligibilityAcrossReturn/reservation (0.22s)
    --- PASS: TestManualEligibilityAcrossReturn/consensus_reopen (0.52s)
    --- PASS: TestManualEligibilityAcrossReturn/changed_slug (0.21s)
    --- PASS: TestManualEligibilityAcrossReturn/other_dropout (0.31s)
    --- PASS: TestManualEligibilityAcrossReturn/reused_ruling (0.40s)
    --- PASS: TestManualEligibilityAcrossReturn/archived_ruling (0.46s)
    --- PASS: TestManualEligibilityAcrossReturn/copied_ruling (0.47s)
    --- PASS: TestManualEligibilityAcrossReturn/reattested_ruling (0.47s)
    --- PASS: TestManualEligibilityAcrossReturn/fresh_removal (0.43s)
    --- PASS: TestManualEligibilityAcrossReturn/explicit_next_decision (0.57s)
    --- PASS: TestManualEligibilityAcrossReturn/ambiguous_next_decision (0.58s)
=== RUN   TestManualFindingDisposition
=== RUN   TestManualFindingDisposition/open
=== RUN   TestManualFindingDisposition/resolved
=== RUN   TestManualFindingDisposition/independent
=== RUN   TestManualFindingDisposition/execution_implementer
=== RUN   TestManualFindingDisposition/unsupported
=== RUN   TestManualFindingDisposition/negated
=== RUN   TestManualFindingDisposition/other_finding
--- PASS: TestManualFindingDisposition (2.00s)
    --- PASS: TestManualFindingDisposition/open (0.24s)
    --- PASS: TestManualFindingDisposition/resolved (0.32s)
    --- PASS: TestManualFindingDisposition/independent (0.32s)
    --- PASS: TestManualFindingDisposition/execution_implementer (0.30s)
    --- PASS: TestManualFindingDisposition/unsupported (0.25s)
    --- PASS: TestManualFindingDisposition/negated (0.27s)
    --- PASS: TestManualFindingDisposition/other_finding (0.30s)
=== RUN   TestManualValidCollapsedFinalize
--- PASS: TestManualValidCollapsedFinalize (0.64s)
=== RUN   TestManualDuplicateOwnerAndKickoffDrop
--- PASS: TestManualDuplicateOwnerAndKickoffDrop (0.23s)
=== RUN   TestManualOpaqueReasonAndAmbiguousBoundary
--- PASS: TestManualOpaqueReasonAndAmbiguousBoundary (0.27s)
=== RUN   TestManualApprovalAfterReturn
=== RUN   TestManualApprovalAfterReturn/accept
=== RUN   TestManualApprovalAfterReturn/reserve
--- PASS: TestManualApprovalAfterReturn (1.49s)
    --- PASS: TestManualApprovalAfterReturn/accept (0.75s)
    --- PASS: TestManualApprovalAfterReturn/reserve (0.75s)
=== RUN   TestManualMergeRetainsParentObligations
=== RUN   TestManualMergeRetainsParentObligations/departure_first
=== RUN   TestManualMergeRetainsParentObligations/review_first
--- PASS: TestManualMergeRetainsParentObligations (0.62s)
    --- PASS: TestManualMergeRetainsParentObligations/departure_first (0.33s)
    --- PASS: TestManualMergeRetainsParentObligations/review_first (0.29s)
=== RUN   TestManualWorkspaceRefresh
--- PASS: TestManualWorkspaceRefresh (0.36s)
=== RUN   TestManualProtectedSuffixRefusesAppend
=== RUN   TestManualProtectedSuffixRefusesAppend/consensus.md/##_Addendum
=== RUN   TestManualProtectedSuffixRefusesAppend/consensus.md/Extra_text.
=== RUN   TestManualProtectedSuffixRefusesAppend/consensus.md/Status:_accept
=== RUN   TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/##_Addendum
=== RUN   TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Extra_text.
=== RUN   TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Status:_accept
--- PASS: TestManualProtectedSuffixRefusesAppend (2.55s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/consensus.md/##_Addendum (0.42s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/consensus.md/Extra_text. (0.42s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/consensus.md/Status:_accept (0.41s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/##_Addendum (0.44s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Extra_text. (0.43s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Status:_accept (0.43s)
=== RUN   TestManualBlankLineAfterVote
--- PASS: TestManualBlankLineAfterVote (0.26s)
=== RUN   TestManualSyntaxOnRequestedDecision
=== RUN   TestManualSyntaxOnRequestedDecision/false_false
=== RUN   TestManualSyntaxOnRequestedDecision/false_true
=== RUN   TestManualSyntaxOnRequestedDecision/true_false
=== RUN   TestManualSyntaxOnRequestedDecision/true_true
--- PASS: TestManualSyntaxOnRequestedDecision (2.04s)
    --- PASS: TestManualSyntaxOnRequestedDecision/false_false (0.53s)
    --- PASS: TestManualSyntaxOnRequestedDecision/false_true (0.51s)
    --- PASS: TestManualSyntaxOnRequestedDecision/true_false (0.51s)
    --- PASS: TestManualSyntaxOnRequestedDecision/true_true (0.49s)
=== RUN   TestManualSecondProtectedVote
--- PASS: TestManualSecondProtectedVote (0.36s)
=== RUN   TestManualMutationWithMissingSource
=== RUN   TestManualMutationWithMissingSource/00-prompt.md
=== RUN   TestManualMutationWithMissingSource/directory
--- PASS: TestManualMutationWithMissingSource (0.94s)
    --- PASS: TestManualMutationWithMissingSource/00-prompt.md (0.47s)
    --- PASS: TestManualMutationWithMissingSource/directory (0.48s)
=== RUN   TestManualDuplicateReviewerRole
=== RUN   TestManualDuplicateReviewerRole/IMPLEMENTATION.md/implementer
=== RUN   TestManualDuplicateReviewerRole/IMPLEMENTATION.md/drafted-by
=== RUN   TestManualDuplicateReviewerRole/FINAL.md/implementer
=== RUN   TestManualDuplicateReviewerRole/FINAL.md/drafted-by
--- PASS: TestManualDuplicateReviewerRole (1.01s)
    --- PASS: TestManualDuplicateReviewerRole/IMPLEMENTATION.md/implementer (0.27s)
    --- PASS: TestManualDuplicateReviewerRole/IMPLEMENTATION.md/drafted-by (0.26s)
    --- PASS: TestManualDuplicateReviewerRole/FINAL.md/implementer (0.24s)
    --- PASS: TestManualDuplicateReviewerRole/FINAL.md/drafted-by (0.25s)
=== RUN   TestManualReopenReasonAtFirstAppearance
=== RUN   TestManualReopenReasonAtFirstAppearance/unsigned
=== RUN   TestManualReopenReasonAtFirstAppearance/before_kickoff
=== RUN   TestManualReopenReasonAtFirstAppearance/unknown_source
=== RUN   TestManualReopenReasonAtFirstAppearance/signed_veto
--- PASS: TestManualReopenReasonAtFirstAppearance (1.04s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/unsigned (0.24s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/before_kickoff (0.27s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/unknown_source (0.27s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/signed_veto (0.25s)
=== RUN   TestManualReturnAfterQuotaHistory
=== RUN   TestManualReturnAfterQuotaHistory/kickoff
=== RUN   TestManualReturnAfterQuotaHistory/downgrade
=== RUN   TestManualReturnAfterQuotaHistory/incomplete
=== RUN   TestManualReturnAfterQuotaHistory/unrelated_identity
=== RUN   TestManualReturnAfterQuotaHistory/missing_authority
--- PASS: TestManualReturnAfterQuotaHistory (1.96s)
    --- PASS: TestManualReturnAfterQuotaHistory/kickoff (0.37s)
    --- PASS: TestManualReturnAfterQuotaHistory/downgrade (0.46s)
    --- PASS: TestManualReturnAfterQuotaHistory/incomplete (0.38s)
    --- PASS: TestManualReturnAfterQuotaHistory/unrelated_identity (0.37s)
    --- PASS: TestManualReturnAfterQuotaHistory/missing_authority (0.37s)
=== RUN   TestManualStatusDiscovery
=== RUN   TestManualStatusDiscovery/index_only
=== RUN   TestManualStatusDiscovery/index_mixed
=== RUN   TestManualStatusDiscovery/deleted
=== RUN   TestManualStatusDiscovery/unshallow
=== RUN   TestManualStatusDiscovery/third_parent
=== RUN   TestManualStatusDiscovery/subdirectory
--- PASS: TestManualStatusDiscovery (1.59s)
    --- PASS: TestManualStatusDiscovery/index_only (0.21s)
    --- PASS: TestManualStatusDiscovery/index_mixed (0.22s)
    --- PASS: TestManualStatusDiscovery/deleted (0.25s)
    --- PASS: TestManualStatusDiscovery/unshallow (0.38s)
    --- PASS: TestManualStatusDiscovery/third_parent (0.30s)
    --- PASS: TestManualStatusDiscovery/subdirectory (0.24s)
=== RUN   TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow
--- PASS: TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow (0.21s)
=== RUN   TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts
--- PASS: TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts (0.16s)
=== RUN   TestQuotaKickoffExcludedIdentityNeverKnown
--- PASS: TestQuotaKickoffExcludedIdentityNeverKnown (0.02s)
=== RUN   TestQuotaRetainedVetoOnlyOwnerRulingCanDispose
--- PASS: TestQuotaRetainedVetoOnlyOwnerRulingCanDispose (0.28s)
=== RUN   TestQuotaFixupReincludeWithdrawThenAppendSignoff
--- PASS: TestQuotaFixupReincludeWithdrawThenAppendSignoff (1.87s)
=== RUN   TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal
    quota_test.go:268: ordinary off-mode return imported without extra record; manual revision cannot authorize retained-veto withdrawal; original bytes preserved
--- PASS: TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal (0.24s)
=== RUN   TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto
--- PASS: TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto (1.16s)
=== RUN   TestBlankRoundArtifactDoesNotCountAsFiled
--- PASS: TestBlankRoundArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestFrontmatterOnlyArtifactDoesNotCountAsFiled
--- PASS: TestFrontmatterOnlyArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestHeadinglessArtifactDoesNotCountAsFiled
--- PASS: TestHeadinglessArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestAbsentArtifactStillReportsAsMissing
--- PASS: TestAbsentArtifactStillReportsAsMissing (0.00s)
=== RUN   TestWellFormedArtifactCounts
--- PASS: TestWellFormedArtifactCounts (0.00s)
=== RUN   TestReviewRoundDoesNotExpectTheImplementersFile
--- PASS: TestReviewRoundDoesNotExpectTheImplementersFile (0.00s)
=== RUN   TestUnresolvableImplementerExpectsEveryone
--- PASS: TestUnresolvableImplementerExpectsEveryone (0.00s)
=== RUN   TestFinalDrafterIsTheFallbackImplementer
--- PASS: TestFinalDrafterIsTheFallbackImplementer (0.00s)
=== RUN   TestSignoffsBeforeTheSignoffsHeadingDoNotCount
--- PASS: TestSignoffsBeforeTheSignoffsHeadingDoNotCount (0.00s)
=== RUN   TestSignoffsUnderLaterHeadingsStillCount
--- PASS: TestSignoffsUnderLaterHeadingsStillCount (0.00s)
=== RUN   TestFinalizeRejectsANonParticipantDrafter
--- PASS: TestFinalizeRejectsANonParticipantDrafter (0.09s)
=== RUN   TestReservationMustBeNamedInDeferredItems
--- PASS: TestReservationMustBeNamedInDeferredItems (0.00s)
=== RUN   TestConsensusDeclaringAnotherIdeaIsReported
--- PASS: TestConsensusDeclaringAnotherIdeaIsReported (0.00s)
=== RUN   TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff
--- PASS: TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff (0.08s)
=== RUN   TestReviewConsensusTemplateMatchesTheDriverSchema
--- PASS: TestReviewConsensusTemplateMatchesTheDriverSchema (0.03s)
=== RUN   TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited
--- PASS: TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited (0.10s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit (0.02s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection (0.02s)
=== RUN   TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff
--- PASS: TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff (0.11s)
=== RUN   TestAbsentTrackReviewConsensusUsesTheStandardQuorum
--- PASS: TestAbsentTrackReviewConsensusUsesTheStandardQuorum (0.08s)
PASS
ok  	parley-deck-cli/internal/consensus	98.638s
=== RUN   TestDropoutPolicyLegacyBytesAndStrictExtension
--- PASS: TestDropoutPolicyLegacyBytesAndStrictExtension (0.00s)
=== RUN   TestDropoutProofAndEvidenceBackedImplementerFloor
--- PASS: TestDropoutProofAndEvidenceBackedImplementerFloor (0.00s)
=== RUN   TestDropoutPermanentAcrossPolicyDowngradeAndKickoff
--- PASS: TestDropoutPermanentAcrossPolicyDowngradeAndKickoff (0.00s)
=== RUN   TestExhaustionPolicyDoesNotWidenSavedBytes
--- PASS: TestExhaustionPolicyDoesNotWidenSavedBytes (0.00s)
=== RUN   TestOptionalParticipantPolicyIsNewAndExplicit
--- PASS: TestOptionalParticipantPolicyIsNewAndExplicit (0.00s)
=== RUN   TestQuotaBatchCommitFaultsAndTruncation
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/create
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/write
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/sync
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/publish
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/directory-sync
--- PASS: TestQuotaBatchCommitFaultsAndTruncation (0.11s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/create (0.03s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/write (0.02s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/sync (0.02s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/publish (0.03s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/directory-sync (0.02s)
=== RUN   TestQuotaPolicyJSONRequiresPresenceAndHistoryRejectsDuplicateKeys
--- PASS: TestQuotaPolicyJSONRequiresPresenceAndHistoryRejectsDuplicateKeys (0.01s)
=== RUN   TestQuotaNewScopeAndOldScopeImmutable
--- PASS: TestQuotaNewScopeAndOldScopeImmutable (0.02s)
=== RUN   TestQuotaBatchPermutations
--- PASS: TestQuotaBatchPermutations (0.00s)
=== RUN   TestQuotaFloorRolesAndSuccess
=== RUN   TestQuotaFloorRolesAndSuccess/three-to-one
=== RUN   TestQuotaFloorRolesAndSuccess/two
=== RUN   TestQuotaFloorRolesAndSuccess/duplicate
=== RUN   TestQuotaFloorRolesAndSuccess/unresolved
=== RUN   TestQuotaFloorRolesAndSuccess/facilitator
=== RUN   TestQuotaFloorRolesAndSuccess/designee
=== RUN   TestQuotaFloorRolesAndSuccess/pin
=== RUN   TestQuotaFloorRolesAndSuccess/drafter
=== RUN   TestQuotaFloorRolesAndSuccess/global-default-unpinned
--- PASS: TestQuotaFloorRolesAndSuccess (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/three-to-one (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/two (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/duplicate (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/unresolved (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/facilitator (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/designee (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/pin (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/drafter (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/global-default-unpinned (0.00s)
=== RUN   TestQuotaFrozenKickoffAndTruncation
--- PASS: TestQuotaFrozenKickoffAndTruncation (0.01s)
=== RUN   TestQuotaPolicyAndHints
--- PASS: TestQuotaPolicyAndHints (0.00s)
=== RUN   TestOwnerSuccessionOrder
=== RUN   TestOwnerSuccessionOrder/participant
=== RUN   TestOwnerSuccessionOrder/organizer
=== RUN   TestOwnerSuccessionOrder/implementer
=== RUN   TestOwnerSuccessionOrder/both
=== RUN   TestOwnerSuccessionOrder/simultaneous_third_loss
=== RUN   TestOwnerSuccessionOrder/do_not_skip_first_survivor
=== RUN   TestOwnerSuccessionOrder/do_not_replace_counterpart
--- PASS: TestOwnerSuccessionOrder (0.00s)
    --- PASS: TestOwnerSuccessionOrder/participant (0.00s)
    --- PASS: TestOwnerSuccessionOrder/organizer (0.00s)
    --- PASS: TestOwnerSuccessionOrder/implementer (0.00s)
    --- PASS: TestOwnerSuccessionOrder/both (0.00s)
    --- PASS: TestOwnerSuccessionOrder/simultaneous_third_loss (0.00s)
    --- PASS: TestOwnerSuccessionOrder/do_not_skip_first_survivor (0.00s)
    --- PASS: TestOwnerSuccessionOrder/do_not_replace_counterpart (0.00s)
=== RUN   TestExhaustionRoleBatchFloorAndExternalFacilitator
--- PASS: TestExhaustionRoleBatchFloorAndExternalFacilitator (0.00s)
=== RUN   TestRoleFieldsDoNotChangeLegacySerialization
--- PASS: TestRoleFieldsDoNotChangeLegacySerialization (0.00s)
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default_and_exhausted_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/exhausted_organizer_and_ordinary_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/both_roles_and_ordinary_first_survivor
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/unusable_ordinary_counterpart
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_pinned_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_designated_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default_and_exhausted_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/exhausted_organizer_and_ordinary_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/both_roles_and_ordinary_first_survivor
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/unusable_ordinary_counterpart
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_pinned_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_designated_implementer
--- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default_and_exhausted_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/exhausted_organizer_and_ordinary_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/both_roles_and_ordinary_first_survivor (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/unusable_ordinary_counterpart (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_pinned_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_designated_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default_and_exhausted_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/exhausted_organizer_and_ordinary_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/both_roles_and_ordinary_first_survivor (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/unusable_ordinary_counterpart (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_pinned_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_designated_implementer (0.00s)
=== RUN   TestOptionalParticipantFloorCountsTheRoleHolder
--- PASS: TestOptionalParticipantFloorCountsTheRoleHolder (0.00s)
=== RUN   TestOptionalParticipantFacilitatorWithoutRoleIsNoHolder
--- PASS: TestOptionalParticipantFacilitatorWithoutRoleIsNoHolder (0.00s)
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/live
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/archived
--- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding (0.35s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/live (0.18s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/archived (0.17s)
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob
--- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates (0.49s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit (0.09s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob (0.10s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest (0.10s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote (0.10s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob (0.10s)
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-wrong-idea
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/fabricated-path
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/unquoted-content
--- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects (0.23s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit (0.01s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author (0.05s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-wrong-idea (0.05s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/fabricated-path (0.00s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/unquoted-content (0.02s)
=== RUN   TestQuotaFixupNoticeNamesRemainingGates
--- PASS: TestQuotaFixupNoticeNamesRemainingGates (0.00s)
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/valid-recorded-confirmation
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/fabricated-body-confirmation
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-current-set
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-idea
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/invalid-date
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/policy-widening
--- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/valid-recorded-confirmation (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/fabricated-body-confirmation (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-current-set (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-idea (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/invalid-date (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/policy-widening (0.00s)
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//excluded:_new_—_unavailable_—_confirmed_2026-10-04_
--- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot// (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
PASS
ok  	parley-deck-cli/internal/quota	1.565s
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/corrupt
--- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten (0.50s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied (0.17s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing (0.17s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/corrupt (0.16s)
=== RUN   TestQuotaCycle2MissingManifestBeforeManualCommitAndCheckedRecovery
--- PASS: TestQuotaCycle2MissingManifestBeforeManualCommitAndCheckedRecovery (0.17s)
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/dead
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-host
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-boot
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-host
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-boot
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/legacy
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-writer
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-supervisor
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-group
--- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay (0.55s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/dead (0.12s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-host (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-boot (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-host (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-boot (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/legacy (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-writer (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-supervisor (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-group (0.05s)
=== RUN   TestQuotaCycle2NativeCrashWriter
    cycle2_test.go:213: unsettled writer for idea native-crash: c10ad9d8-3d2c-4b97-b614-59f3d8f49de2: only proven-dead local supervisor, writer and process group may be settled; stop/verify the original host's supervisor and writer, then run parley quota recover; legacy or unknown identity requires restoration of authentic terminal evidence, never a fabricated settlement
--- FAIL: TestQuotaCycle2NativeCrashWriter (0.24s)
=== RUN   TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority
--- PASS: TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority (0.25s)
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-notice
quota notice batch-e7b3a5f3cac7a24236787a75b928c81b7ea9e49c95b29b7947191964efc3a3db: publication diagnostic (non-blocking; delivery unconfirmed): checked interruption notice
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete
--- PASS: TestQuotaCycle3NoticeDeliveryRecovery (2.48s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-archive (0.32s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-delete (0.36s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive (0.33s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete (0.35s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-notice (0.36s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive (0.40s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete (0.36s)
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/delete
--- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions (0.59s)
    --- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive (0.32s)
    --- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/delete (0.27s)
=== RUN   TestQuotaCycle4OwnerNoticeCopies
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/live/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/live/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/archived/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/archived/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/both/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/both/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/replacement
--- PASS: TestQuotaCycle4OwnerNoticeCopies (4.26s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/annotation (0.36s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/replacement (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/annotation (0.36s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/replacement (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/annotation (0.36s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/replacement (0.36s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/annotation (0.39s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/replacement (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/annotation (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/replacement (0.33s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/annotation (0.34s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/replacement (0.35s)
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/directory
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure
--- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic (1.75s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink (0.24s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/directory (0.25s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink (0.25s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink (0.25s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink (0.26s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file (0.25s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure (0.25s)
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/history
--- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate (0.84s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt (0.22s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt (0.22s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt (0.23s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/history (0.18s)
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice
quota notice batch-601fdc544b1583443834ae1904202f73574cc005dc5ab340d3a0ec35f71a045b-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n3749570593/001/parley-deck/inbox/parley-to-user_batch-601fdc544b1583443834ae1904202f73574cc005dc5ab340d3a0ec35f71a045b-manual-authority.md
quota notice batch-601fdc544b1583443834ae1904202f73574cc005dc5ab340d3a0ec35f71a045b-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n3749570593/001/parley-deck/inbox/parley-to-user_batch-601fdc544b1583443834ae1904202f73574cc005dc5ab340d3a0ec35f71a045b-manual-authority.md
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt
--- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt (0.37s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live (0.06s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive (0.06s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live (0.07s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive (0.07s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice (0.06s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt (0.06s)
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true
--- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites (0.27s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false (0.05s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true (0.05s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false (0.05s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true (0.04s)
=== RUN   TestQuotaCycle5AncestorAliasSharesLease
--- PASS: TestQuotaCycle5AncestorAliasSharesLease (0.07s)
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only
--- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged (0.08s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy (0.00s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off (0.04s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only (0.04s)
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/false
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/true
--- PASS: TestQuotaCycle5ManualClarificationUnsafePath (0.14s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/false (0.07s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/true (0.07s)
=== RUN   TestDropoutCrashDerivedProofNeverInventsTerminal
--- PASS: TestDropoutCrashDerivedProofNeverInventsTerminal (0.02s)
=== RUN   TestDropoutBlockingDecisionDeduplicatesAcrossRuns
--- PASS: TestDropoutBlockingDecisionDeduplicatesAcrossRuns (0.04s)
=== RUN   TestDropoutEveryReturnPathAfterDowngrade
--- PASS: TestDropoutEveryReturnPathAfterDowngrade (0.76s)
=== RUN   TestDropoutKickoffNoticeReceiptReplay
--- PASS: TestDropoutKickoffNoticeReceiptReplay (0.13s)
=== RUN   TestQuotaFixupProjectionWaitAndProcessExclusivity
    fixup_test.go:64: /private/var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaFixupProjectionWaitAndProcessExclusivity140099583/001/.parley-runtime/membership/7021ca2a73250882105a09d0c8c550e3b9b285cbcdac27ecbb79fb8b96261e93/projection.lease: different-process refusal after bounded wait; waiter acquired after release
--- PASS: TestQuotaFixupProjectionWaitAndProcessExclusivity (2.15s)
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_
--- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections (0.68s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00 (0.34s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_ (0.34s)
=== RUN   TestQuotaFixupReleasedContextCannotBeReused
--- PASS: TestQuotaFixupReleasedContextCannotBeReused (0.04s)
=== RUN   TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton
--- PASS: TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton (0.01s)
=== RUN   TestQuotaTransitionReplayHistoryAndIncompletePreservation
--- PASS: TestQuotaTransitionReplayHistoryAndIncompletePreservation (0.30s)
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied
--- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery (1.05s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt (0.24s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest (0.25s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation (0.27s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied (0.28s)
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter
--- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch (0.48s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub (0.12s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee (0.12s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin (0.12s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter (0.12s)
=== RUN   TestQuotaLifetimeLockDifferentRunAndOffScope
--- PASS: TestQuotaLifetimeLockDifferentRunAndOffScope (0.12s)
=== RUN   TestQuotaCrossProcessLease
--- PASS: TestQuotaCrossProcessLease (0.06s)
=== RUN   TestQuotaLaterRunReadsHistoryAndContradictionsBlock
--- PASS: TestQuotaLaterRunReadsHistoryAndContradictionsBlock (0.27s)
=== RUN   TestQuotaUnsettledWriterFromPriorRunBlocksRecovery
--- PASS: TestQuotaUnsettledWriterFromPriorRunBlocksRecovery (0.14s)
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor
--- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers (0.43s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor (0.16s)
=== RUN   TestOptionalParticipantsKeepTheSoleImplementer
--- PASS: TestOptionalParticipantsKeepTheSoleImplementer (0.17s)
=== RUN   TestOptionalParticipantsNeedV3AndProof
--- PASS: TestOptionalParticipantsNeedV3AndProof (0.14s)
=== RUN   TestOptionalParticipantsProofSurvivesPolicyOnlyRevision
--- PASS: TestOptionalParticipantsProofSurvivesPolicyOnlyRevision (0.56s)
=== RUN   TestReviewGateProspectiveCommitAndPolicyRevision
--- PASS: TestReviewGateProspectiveCommitAndPolicyRevision (0.98s)
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/#00
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/unknown
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/cli-default
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-A_
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-B_
--- PASS: TestReviewGateSnapshotModelsAndNoEvidence (0.75s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/#00 (0.10s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/unknown (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/cli-default (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/_model-A_ (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/_model-B_ (0.17s)
=== RUN   TestReviewGateProspectiveAdversarialEvidence
=== RUN   TestReviewGateProspectiveAdversarialEvidence/arbitrary-rule
=== RUN   TestReviewGateProspectiveAdversarialEvidence/wrong-agent
=== RUN   TestReviewGateProspectiveAdversarialEvidence/missing-attempt
=== RUN   TestReviewGateProspectiveAdversarialEvidence/duplicate-candidate
=== RUN   TestReviewGateProspectiveAdversarialEvidence/added-id
=== RUN   TestReviewGateProspectiveAdversarialEvidence/wrong-before
=== RUN   TestReviewGateProspectiveAdversarialEvidence/not-applied
=== RUN   TestReviewGateProspectiveAdversarialEvidence/protected
=== RUN   TestReviewGateProspectiveAdversarialEvidence/unknown-snapshot
=== RUN   TestReviewGateProspectiveAdversarialEvidence/pending
=== RUN   TestReviewGateProspectiveAdversarialEvidence/corrupt
--- PASS: TestReviewGateProspectiveAdversarialEvidence (0.49s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/arbitrary-rule (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-agent (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/missing-attempt (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/duplicate-candidate (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/added-id (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-before (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/not-applied (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/protected (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/unknown-snapshot (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/pending (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/corrupt (0.04s)
=== RUN   TestReviewGateKickoffAndLegacyRules
=== RUN   TestReviewGateKickoffAndLegacyRules/dropout
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/test
--- PASS: TestReviewGateKickoffAndLegacyRules (0.37s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/dropout (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1 (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1 (0.07s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1 (0.07s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/test (0.07s)
=== RUN   TestReviewGateAbsentSnapshotCannotQualify
--- PASS: TestReviewGateAbsentSnapshotCannotQualify (0.18s)
=== RUN   TestReviewGateLegacyEvidenceNegatives
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/reset-contradiction
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/reset-contradiction
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/reset-contradiction
--- PASS: TestReviewGateLegacyEvidenceNegatives (0.51s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/valid-boundary (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-provenance (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/reset-contradiction (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/valid-boundary (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-provenance (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/reset-contradiction (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/valid-boundary (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-provenance (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/reset-contradiction (0.04s)
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored
--- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority (1.70s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing (0.03s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea (0.12s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote (0.04s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash (0.04s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob (0.03s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted (0.02s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored (0.08s)
=== RUN   TestQuotaFixupScopeWideningIsExplicit
--- PASS: TestQuotaFixupScopeWideningIsExplicit (0.52s)
=== RUN   TestQuotaFixupKnobOffRecordedManualChanges
--- PASS: TestQuotaFixupKnobOffRecordedManualChanges (0.30s)
=== RUN   TestQuotaFixupOffModeCatchupKeepsPreChangePath
    revision_test.go:195: off-mode catch-up: plain participants edit plus late round accepted through ordinary Before; immutable manual snapshot survives artifact cleanup
--- PASS: TestQuotaFixupOffModeCatchupKeepsPreChangePath (0.15s)
=== RUN   TestQuotaFixupClosedRevisionFrozen
--- PASS: TestQuotaFixupClosedRevisionFrozen (0.15s)
=== RUN   TestOwnerWideningFreezesRolesWithoutKickoffRewrite
--- PASS: TestOwnerWideningFreezesRolesWithoutKickoffRewrite (0.44s)
=== RUN   TestSuccessionSettlesWholeBatchAndRetainsFindings
--- PASS: TestSuccessionSettlesWholeBatchAndRetainsFindings (0.30s)
=== RUN   TestDraftArchiveReplayPreservesNewCanonical
--- PASS: TestDraftArchiveReplayPreservesNewCanonical (0.02s)
FAIL
FAIL	parley-deck-cli/internal/membership	27.368s
FAIL
```

</details>

**Other changed packages.** The runstate and runplan tests passed. `PRIMARY` The host run reached its time limit. `PRIMARY` CI run `49052669472` at `de8a789` passed `internal/app` on macOS and Ubuntu. The sandbox refused writes to the macOS budget-lock directory. The app suite also reported missing evidence after setup failures. The command exited 1.

```sh
go test ./internal/app ./internal/runstate ./internal/runplan -count=1 -p 2
```

```text
budget_action_test.go:25: open /Users/tomasfecko/Library/Caches/parley/budget-locks/.lock-identity-1754597082: operation not permitted
FAIL	parley-deck-cli/internal/app	192.617s
ok  	parley-deck-cli/internal/runstate	0.379s
ok  	parley-deck-cli/internal/runplan	0.400s
```

The status regression and its existing CLI controls passed in a separate run.

```text
ok  	parley-deck-cli/internal/app	0.663s
```

**AC-3.** All ten protected-path commands from FINAL.md exited 0 with empty output. This includes the corpus gate, the protocol, and the nine signed consensus files.

### Deviations from agreed fixes

The implementation follows all 12 agreed fixes. `PRIMARY` The host run passed AC-2 at `dacfdbe`. `PRIMARY` Run `49052669472` passed AC-4 on macOS and Ubuntu.
`PRIMARY` Hermes-1 confirmed all 12 fixes in `review/round-02/hermes-1.md`. AC-5 requires the approved release and backfill.

## Cycle 1 commit handoff

Each file appears in one commit.

1. `[codex-1] excluded-known-signer: validate recorded membership and preserve filed decisions`
   - `internal/consensus/consensus.go`
   - `internal/consensus/manual_membership_test.go`
   - `internal/membership/lock.go`
   - `internal/membership/revision.go`
   - `internal/protocol/manual_membership.go`
   - `internal/protocol/manual_membership_test.go`
   - `internal/protocol/signoff_parse.go`
   - `internal/protocol/workspace.go`
   - `internal/quota/history.go`
2. `[codex-1] excluded-known-signer: reuse workspace membership in status and run planning`
   - `internal/app/app.go`
   - `internal/app/app_test.go`
   - `internal/app/trajectory_verify.go`
   - `internal/runplan/runplan.go`
   - `internal/runstate/runstate.go`
3. `[codex-1] excluded-known-signer: IMPLEMENTATION.md fix-up cycle 1 — ready for re-review`
   - `parley-deck/ideas/excluded-known-signer/IMPLEMENTATION.md`

## Fix-up cycle 2

On 2026-12-13, codex-1 applied F-12. Both participants accepted the fix without reservations. `PRIMARY` The worktree started at CLI commit `aa6c074741d8ea892779a7837b05edee99c12fd7`.
The Phase 8 protocol packet used full context. Both hashes match the frontmatter. The packet reported no fallback.

### Fixes applied

**F-12. Preserve the child entry when a Git path changes type.**
In `internal/protocol/manual_membership.go:505`, `loadEntries` keeps the child's mode and object ID when Git also reports a deletion.
A deletion alone still removes the path. The rule accepts either record order.

`TestManualTreeEntryReplacement` checks consensus status in three temporary Git repositories.

| Test location in `internal/consensus/manual_membership_test.go` | Required result |
|---|---|
| Line 1440. Historical vote and finding | Status is `malformed` with `missing historical signoff for c`. Both original obligation IDs remain, one for the veto and one for the critical finding. |
| Line 1477. Conflicting entry in `HEAD` | Status returns the exact mixed-store error when only the committed tree has the conflicting entry. |
| Line 1493. Historical review symlink | Status reports invalid evidence at the full historical `review` path. The symlink exists only in Git history. |

The initial regression test ran before the production edit. All three cases failed.
The final fixture also commits the missing vote at the roster change. The same three cases failed with the original loader.

```sh
go test -v ./internal/consensus -run '^TestManualTreeEntryReplacement$' -count=1
```

Initial run before the fix, exit 1.

```text
=== RUN   TestManualTreeEntryReplacement
=== RUN   TestManualTreeEntryReplacement/historical_vote_and_finding
    manual_membership_test.go:1461: status: ready errors=[] missing=[] retained=[], err=<nil>; want malformed
=== RUN   TestManualTreeEntryReplacement/conflicting_entry_in_HEAD
    manual_membership_test.go:1488: unexpected status error: <nil>
=== RUN   TestManualTreeEntryReplacement/historical_review_symlink
    manual_membership_test.go:1505: unexpected status error: <nil>
--- FAIL: TestManualTreeEntryReplacement (0.70s)
    --- FAIL: TestManualTreeEntryReplacement/historical_vote_and_finding (0.26s)
    --- FAIL: TestManualTreeEntryReplacement/conflicting_entry_in_HEAD (0.24s)
    --- FAIL: TestManualTreeEntryReplacement/historical_review_symlink (0.21s)
FAIL
FAIL	parley-deck-cli/internal/consensus	1.065s
FAIL
```

Final fixture with the original loader from `aa6c074` via `go test -overlay`, exit 1.

```text
=== RUN   TestManualTreeEntryReplacement
=== RUN   TestManualTreeEntryReplacement/historical_vote_and_finding
    manual_membership_test.go:1462: status: ready errors=[] missing=[] retained=[], err=<nil>; want malformed
=== RUN   TestManualTreeEntryReplacement/conflicting_entry_in_HEAD
    manual_membership_test.go:1489: unexpected status error: <nil>
=== RUN   TestManualTreeEntryReplacement/historical_review_symlink
    manual_membership_test.go:1506: unexpected status error: <nil>
--- FAIL: TestManualTreeEntryReplacement (0.77s)
    --- FAIL: TestManualTreeEntryReplacement/historical_vote_and_finding (0.27s)
    --- FAIL: TestManualTreeEntryReplacement/conflicting_entry_in_HEAD (0.25s)
    --- FAIL: TestManualTreeEntryReplacement/historical_review_symlink (0.24s)
FAIL
FAIL	parley-deck-cli/internal/consensus	1.512s
FAIL
```

Final fixture with the fix, exit 0.

```text
=== RUN   TestManualTreeEntryReplacement
=== RUN   TestManualTreeEntryReplacement/historical_vote_and_finding
=== RUN   TestManualTreeEntryReplacement/conflicting_entry_in_HEAD
=== RUN   TestManualTreeEntryReplacement/historical_review_symlink
--- PASS: TestManualTreeEntryReplacement (0.76s)
    --- PASS: TestManualTreeEntryReplacement/historical_vote_and_finding (0.27s)
    --- PASS: TestManualTreeEntryReplacement/conflicting_entry_in_HEAD (0.24s)
    --- PASS: TestManualTreeEntryReplacement/historical_review_symlink (0.25s)
PASS
ok  	parley-deck-cli/internal/consensus	1.166s
```

### Status measurements

Each run used a fresh CLI process. A wrapper on `PATH` counted each Git invocation.
The zero-record run used the CLI worktree. The one-record run used a separate Git fixture.
Its 1,236 commits include `7231049e6ce59f43075d3ef546450b41a925bd19` and the two section 12 fixture commits.
Each deck had 110 prompts. Each run wrote its output to a file.

| Records | Command | Seconds for runs 1, 2, 3 | Git processes per run | Cycle 1 limit |
|---:|---|---|---:|---|
| 0 | `parley status --dir .` | 0.132, 0.129, 0.126 | 3 | At most 3 processes and under 1.0 s |
| 0 | `parley status --dir . --json` | 0.113, 0.110, 0.108 | 3 | At most 3 processes and under 1.0 s |
| 1 | `parley status --dir .` | 0.369, 0.365, 0.371 | 13 | Under 1.5 s |
| 1 | `parley status --dir . --json` | 0.401, 0.359, 0.364 | 13 | Under 1.5 s |

All 12 commands exited 0. On the fixture, design status returned `partial` and review status returned `ready`.
Both status results had zero errors.

### Release preparation

The owner relay authorizes release preparation. This work falls outside the agreed fix.
The facilitator handles release after the idea is complete. [Owner relay](../../inbox/user-to-claude-1_excluded-known-signer_release-approval.md)

The CLI version file and constant now state 1.58.0. The CLI changelog records the user-visible changes and release limits.
The manual membership guide links to the schema and relay format. Its ten diagnostic strings come from the Go source.
This command selects the strings in source order.

```sh
sed -n '/manualTransitionError *= errors.New/,/^\/\/ Check keys/p' internal/protocol/manual_membership.go | sed -nE 's/.*(errors.New|fmt.Errorf)\("([^"]+)".*/\2/p'
```

The local test binary printed `parley 1.58.0`. The six version tests exited 0.

```text
=== RUN   TestVersionCommandPrintsSemanticVersion
--- PASS: TestVersionCommandPrintsSemanticVersion (0.00s)
=== RUN   TestVersionAllJSONIncludesSkillStatus
--- PASS: TestVersionAllJSONIncludesSkillStatus (0.49s)
=== RUN   TestVersionAllUsesDirFlagForProjectStatus
--- PASS: TestVersionAllUsesDirFlagForProjectStatus (0.35s)
=== RUN   TestVersionAllFallsBackToLegacySkillVersion
--- PASS: TestVersionAllFallsBackToLegacySkillVersion (0.40s)
=== RUN   TestVersionAllMissingSkillErrorIsNotDuplicated
--- PASS: TestVersionAllMissingSkillErrorIsNotDuplicated (0.00s)
=== RUN   TestVersionFileMatchesBinaryVersion
--- PASS: TestVersionFileMatchesBinaryVersion (0.00s)
PASS
ok  	parley-deck-cli/internal/app	1.815s
```

The skill package and lockfile now state 2.23.0. The compatibility file recommends CLI `>=1.58.0`.
The README has one current version reference. The package changelog links to the CLI release notes.
The generator wrote all six manifests. Only the core manifest has a new digest.
It covers the new compatibility file. The other five outputs match their Git blobs.

Each skill check used `PATH=/opt/homebrew/bin:$PATH`. The test suites ran one at a time.

| Command | Exit | Result |
|---|---:|---|
| `npm run manifest:addons` | 0 | Wrote six manifests |
| `npm run manifest:check` | 0 | Checked six manifests before the tests |
| `node --test --test-concurrency=4` | 0 | 406 passed, zero skipped |
| `node scripts/run-python-tests.js` | 0 | 54 passed across seven files |
| `npm run manifest:check` | 0 | Checked six manifests after the tests |

```text
ℹ tests 406
ℹ pass 406
ℹ fail 0
ℹ skipped 0
test_adapter_validate.py: 4 tests OK
  test_bid_state.py: 20 tests OK
  test_end_to_end.py: 2 tests OK
  test_init_workspace.py: 3 tests OK
  test_linters.py: 15 tests OK
  test_manifest.py: 3 tests OK
  test_skill_structure.py: 7 tests OK
python 3.15: 54 tests OK across 7 files
> parley-deck-skill@2.23.0 manifest:check
> node scripts/build-addon-manifest.js --check

parley-bidding: ok (47 files, sha256:6c3fbe0e6f3cc922910e2c95af31d119946d3a2ed277b7f4a2660f32a62feeaa)
parley-deck: ok (11 files, sha256:33f4ceaa7f24658bbf27c9490c34ff7a1235e73f1e63f6981713baca8900e3e2)
parley-design: ok (4 files, sha256:1cf3b42132026874858e598505e9fa737916face3268d155e2873b3dfdf27de1)
parley-design-check: ok (126 files, sha256:c1471e8e450b388d31e229440cfb39c095b85b8d3ea13b3e2f0f00be2045ce3f)
parley-tracker: ok (8 files, sha256:b8f79b4a3d93ba36728df984eeeee6c17270fe382a737e8b832d4a8a0707ca8c)
parley-worktrees: ok (1 files, sha256:65d675b3084240f024f7c458a2f60392ca91c66403b754bd79439e0db08aab7c)
```

The CLI authority and the bundled skill snapshot have the required SHA-256.

```text
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  parley-deck/COOPERATION.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  ../excluded-known-signer-skill/skills/parley-deck/references/COOPERATION.md
```

### Validation evidence for cycle 2

Go used `GOCACHE=$PWD/.gocache`, `GOMAXPROCS=2`, and `GOFLAGS=-p=2`.
The host checks showed load below 18 and 6 GiB total swap file capacity.
The sandbox returned `sysctl: sysctl fmt -1 1024 1: Operation not permitted` for `sysctl vm.swapusage`.

**AC-1.** Build and vet each exited 0 with empty output. Vet also checked the CLI app package.

```sh
go build ./...
go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/...
go vet ./internal/app/...
```

**AC-2.** Consensus, protocol, and quota passed. Both corpus tests passed.
The only failure in the four-package command was the Darwin native crash writer test.
`PRIMARY` The facilitator recorded the host results at `79afb71` in `completion-evidence.txt`.

```text
== go build ./...
exit=0
== go vet
exit=0
== go test
ok  	parley-deck-cli/internal/consensus	99.811s
ok  	parley-deck-cli/internal/protocol	19.748s
ok  	parley-deck-cli/internal/quota	1.637s
ok  	parley-deck-cli/internal/membership	27.169s
ok  	parley-deck-cli/internal/runstate	0.384s
ok  	parley-deck-cli/internal/runplan	0.484s
exit=0
```

```sh
go test -v ./internal/protocol ./internal/consensus ./internal/quota ./internal/membership -count=1 -p 2
```

```text
ok  	parley-deck-cli/internal/protocol	19.573s
    consensus_gate_regression_test.go:112: corpus: 89 consensus.md checked, 9 malformed (base 9)
--- PASS: TestLiveDeckConsensusCorpusMalformedNotAboveBase (8.74s)
--- PASS: TestLiveDeckConsensusCorpusNoStatusErrors (9.76s)
ok  	parley-deck-cli/internal/consensus	103.781s
ok  	parley-deck-cli/internal/quota	1.633s
    cycle2_test.go:213: unsettled writer for idea native-crash: c3698590-8ab2-49dc-bfe0-bea9642d68f0: only proven-dead local supervisor, writer and process group may be settled; stop/verify the original host's supervisor and writer, then run parley quota recover; legacy or unknown identity requires restoration of authentic terminal evidence, never a fabricated settlement
--- FAIL: TestQuotaCycle2NativeCrashWriter (0.25s)
FAIL	parley-deck-cli/internal/membership	27.229s
```

<details>
<summary>Full AC-2 command output, exit 1</summary>

```text
=== RUN   TestEmbeddedDefaultMatchesLiveDeck
--- PASS: TestEmbeddedDefaultMatchesLiveDeck (0.00s)
=== RUN   TestDefaultCooperationForInit
--- PASS: TestDefaultCooperationForInit (0.00s)
=== RUN   TestNoSection2AsAStoreInstructions
    drift_test.go:346: skipping bundled skill protocol: open ../../../parley-deck-skill/skills/parley-deck/references/COOPERATION.md: no such file or directory (sibling checkout not present)
    drift_test.go:346: skipping skill SKILL.md: open ../../../parley-deck-skill/skills/parley-deck/SKILL.md: no such file or directory (sibling checkout not present)
    drift_test.go:355: NOTE: checked 2 of 4 surfaces — the bundled skill protocol and SKILL.md live in the sibling parley-deck-skill checkout and were not readable here; they are NOT enforced by this run
--- PASS: TestNoSection2AsAStoreInstructions (0.00s)
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/the_hand-written_literal
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/what_roster_render_emits
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/tight_padding,_no_State
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/wildly_padded
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/a_renamed_column_is_NOT_this_table
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/a_shorter_header_is_NOT_this_table
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/prose_that_mentions_the_columns
=== RUN   TestDriftAnchorsAcceptTheGeneratedRosterTable/the_host-handle_table_is_a_different_table
--- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/the_hand-written_literal (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/what_roster_render_emits (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/tight_padding,_no_State (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/wildly_padded (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/a_renamed_column_is_NOT_this_table (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/a_shorter_header_is_NOT_this_table (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/prose_that_mentions_the_columns (0.00s)
    --- PASS: TestDriftAnchorsAcceptTheGeneratedRosterTable/the_host-handle_table_is_a_different_table (0.00s)
=== RUN   TestActiveExecutionHistoryChainAndCorruption
--- PASS: TestActiveExecutionHistoryChainAndCorruption (0.03s)
=== RUN   TestDraftRecoveryIntegrityAndExactBinding
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/consensus.md
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/FINAL.md
=== RUN   TestDraftRecoveryIntegrityAndExactBinding/review/consensus.md
--- PASS: TestDraftRecoveryIntegrityAndExactBinding (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/consensus.md (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/FINAL.md (0.00s)
    --- PASS: TestDraftRecoveryIntegrityAndExactBinding/review/consensus.md (0.00s)
=== RUN   TestImplementerDesignationFourStates
=== RUN   TestImplementerDesignationFourStates/key_absent
=== RUN   TestImplementerDesignationFourStates/present_empty
=== RUN   TestImplementerDesignationFourStates/present_whitespace
=== RUN   TestImplementerDesignationFourStates/none
=== RUN   TestImplementerDesignationFourStates/none_any_casing
=== RUN   TestImplementerDesignationFourStates/none_padded
=== RUN   TestImplementerDesignationFourStates/id
=== RUN   TestImplementerDesignationFourStates/double-quoted_id
=== RUN   TestImplementerDesignationFourStates/single-quoted_id
=== RUN   TestImplementerDesignationFourStates/malformed_inline_comment_never_repaired
--- PASS: TestImplementerDesignationFourStates (0.00s)
    --- PASS: TestImplementerDesignationFourStates/key_absent (0.00s)
    --- PASS: TestImplementerDesignationFourStates/present_empty (0.00s)
    --- PASS: TestImplementerDesignationFourStates/present_whitespace (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none_any_casing (0.00s)
    --- PASS: TestImplementerDesignationFourStates/none_padded (0.00s)
    --- PASS: TestImplementerDesignationFourStates/id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/double-quoted_id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/single-quoted_id (0.00s)
    --- PASS: TestImplementerDesignationFourStates/malformed_inline_comment_never_repaired (0.00s)
=== RUN   TestReadImplementerDesignationBareKeyIsPresentEmpty
--- PASS: TestReadImplementerDesignationBareKeyIsPresentEmpty (0.00s)
=== RUN   TestResolveImplementerChain
--- PASS: TestResolveImplementerChain (0.00s)
=== RUN   TestImplementerSourceDistinctions
--- PASS: TestImplementerSourceDistinctions (0.00s)
=== RUN   TestDesignationRecordsRequireConfirmation
--- PASS: TestDesignationRecordsRequireConfirmation (0.00s)
=== RUN   TestConfirmationRecordsAreFailClosed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/control:_confirmed_waiver
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/control:_marker_any_casing
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/zcode_case:_negated_marker
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/negated_reason_with_valid_tail
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/unconfirmed_reason_with_valid_tail
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/claude_MAJOR-3:_waiver_naming_kimi-10_against_kimi-1
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/claude_B5:_prefix_collision_zz-impl-2_vs_zz-impl
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/VC-D:_invalid_calendar_date
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/missing_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/empty_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-yet-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_hyphenated_un-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_space-separated_un_confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_cased_UN-Confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_cannot-confirmed_is_not_a_negation
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_unconfirmedness_is_not_the_enumerated_negation
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_run_confirmed_stays_a_plain_reason
=== RUN   TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_em-dash_detail_is_not_a_separator_(NIT-2(a))
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/control:_confirmed_pair
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/zcode_case:_negated_marker
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/VC-D:_invalid_calendar_date
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/missing_reason_segment
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/same-id_tier_change_(the_documented_exit)
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-yet-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_hyphenated_un-confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_space-separated_un_confirmed
=== RUN   TestConfirmationRecordsAreFailClosed/reassignment/AF-15_boundary:_cannot-confirmed_is_not_a_negation
--- PASS: TestConfirmationRecordsAreFailClosed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/control:_confirmed_waiver (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/control:_marker_any_casing (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/zcode_case:_negated_marker (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/negated_reason_with_valid_tail (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/unconfirmed_reason_with_valid_tail (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/claude_MAJOR-3:_waiver_naming_kimi-10_against_kimi-1 (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/claude_B5:_prefix_collision_zz-impl-2_vs_zz-impl (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/VC-D:_invalid_calendar_date (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/missing_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/empty_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-yet-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15:_hyphenated_not-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_hyphenated_un-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_space-separated_un_confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_(a):_cased_UN-Confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_cannot-confirmed_is_not_a_negation (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_unconfirmedness_is_not_the_enumerated_negation (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_run_confirmed_stays_a_plain_reason (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/waiver/AF-15_boundary:_em-dash_detail_is_not_a_separator_(NIT-2(a)) (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/control:_confirmed_pair (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/zcode_case:_negated_marker (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/VC-D:_invalid_calendar_date (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/missing_reason_segment (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/same-id_tier_change_(the_documented_exit) (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-yet-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15:_hyphenated_not-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_hyphenated_un-confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_(a):_space-separated_un_confirmed (0.00s)
    --- PASS: TestConfirmationRecordsAreFailClosed/reassignment/AF-15_boundary:_cannot-confirmed_is_not_a_negation (0.00s)
=== RUN   TestInitFillsWorkspaceAndCreatedDate
--- PASS: TestInitFillsWorkspaceAndCreatedDate (0.00s)
=== RUN   TestStaticBootstrapTemplateKeepsItsPlaceholders
--- PASS: TestStaticBootstrapTemplateKeepsItsPlaceholders (0.00s)
=== RUN   TestManualSignoffArchiveBoundary
--- PASS: TestManualSignoffArchiveBoundary (0.00s)
=== RUN   TestManualReplay
=== RUN   TestManualReplay/facilitator
=== RUN   TestManualReplay/organizer
=== RUN   TestManualReplay/no_authority
=== RUN   TestManualReplay/different_facilitator
=== RUN   TestManualReplay/wrong_organizer
=== RUN   TestManualReplay/nonparticipant_organizer
=== RUN   TestManualReplay/duplicate_facilitator
=== RUN   TestManualReplay/conflicting_roles
=== RUN   TestManualReplay/lenses
=== RUN   TestManualReplay/bad_role
=== RUN   TestManualReplay/duplicate_roster
=== RUN   TestManualReplay/no-op
=== RUN   TestManualReplay/extra_admission
=== RUN   TestManualReplay/outsider_initial
=== RUN   TestManualReplay/outsider_after
=== RUN   TestManualReplay/omitted_reversal
=== RUN   TestManualReplay/track_drift
=== RUN   TestManualReplay/wrong_kickoff
=== RUN   TestManualReplay/worktree_edit
=== RUN   TestManualReplay/worktree_delete
=== RUN   TestManualReplay/committed_delete
=== RUN   TestManualReplay/symlink
=== RUN   TestManualReplay/index_only
=== RUN   TestManualReplay/retry
=== RUN   TestManualReplay/unrelated_commit
=== RUN   TestManualReplay/wrong_selection
=== RUN   TestManualReplay/same_P
=== RUN   TestManualReplay/relay_after_T
=== RUN   TestManualReplay/relay_at_T
=== RUN   TestManualReplay/escape
=== RUN   TestManualReplay/wrong_mode
=== RUN   TestManualReplay/wrong_blob
=== RUN   TestManualReplay/bad_digest
=== RUN   TestManualReplay/alias
=== RUN   TestManualReplay/non-Git
=== RUN   TestManualReplay/shallow
=== RUN   TestManualReplay/live_roster
=== RUN   TestManualReplay/live_track
=== RUN   TestManualReplay/committed_roster_divergence
=== RUN   TestManualReplay/unknown_key
=== RUN   TestManualReplay/malformed_predecessor
=== RUN   TestManualReplay/truncation
=== RUN   TestManualReplay/rewrite
=== RUN   TestManualReplay/wrong_from
=== RUN   TestManualReplay/wrong_to
=== RUN   TestManualReplay/wrong_idea
=== RUN   TestManualReplay/mismatched_JSON
--- PASS: TestManualReplay (9.36s)
    --- PASS: TestManualReplay/facilitator (0.19s)
    --- PASS: TestManualReplay/organizer (0.19s)
    --- PASS: TestManualReplay/no_authority (0.25s)
    --- PASS: TestManualReplay/different_facilitator (0.18s)
    --- PASS: TestManualReplay/wrong_organizer (0.17s)
    --- PASS: TestManualReplay/nonparticipant_organizer (0.17s)
    --- PASS: TestManualReplay/duplicate_facilitator (0.16s)
    --- PASS: TestManualReplay/conflicting_roles (0.18s)
    --- PASS: TestManualReplay/lenses (0.21s)
    --- PASS: TestManualReplay/bad_role (0.19s)
    --- PASS: TestManualReplay/duplicate_roster (0.19s)
    --- PASS: TestManualReplay/no-op (0.19s)
    --- PASS: TestManualReplay/extra_admission (0.21s)
    --- PASS: TestManualReplay/outsider_initial (0.19s)
    --- PASS: TestManualReplay/outsider_after (0.19s)
    --- PASS: TestManualReplay/omitted_reversal (0.25s)
    --- PASS: TestManualReplay/track_drift (0.23s)
    --- PASS: TestManualReplay/wrong_kickoff (0.20s)
    --- PASS: TestManualReplay/worktree_edit (0.19s)
    --- PASS: TestManualReplay/worktree_delete (0.21s)
    --- PASS: TestManualReplay/committed_delete (0.25s)
    --- PASS: TestManualReplay/symlink (0.19s)
    --- PASS: TestManualReplay/index_only (0.22s)
    --- PASS: TestManualReplay/retry (0.22s)
    --- PASS: TestManualReplay/unrelated_commit (0.20s)
    --- PASS: TestManualReplay/wrong_selection (0.19s)
    --- PASS: TestManualReplay/same_P (0.21s)
    --- PASS: TestManualReplay/relay_after_T (0.24s)
    --- PASS: TestManualReplay/relay_at_T (0.21s)
    --- PASS: TestManualReplay/escape (0.17s)
    --- PASS: TestManualReplay/wrong_mode (0.20s)
    --- PASS: TestManualReplay/wrong_blob (0.15s)
    --- PASS: TestManualReplay/bad_digest (0.15s)
    --- PASS: TestManualReplay/alias (0.24s)
    --- PASS: TestManualReplay/non-Git (0.18s)
    --- PASS: TestManualReplay/shallow (0.28s)
    --- PASS: TestManualReplay/live_roster (0.18s)
    --- PASS: TestManualReplay/live_track (0.18s)
    --- PASS: TestManualReplay/committed_roster_divergence (0.19s)
    --- PASS: TestManualReplay/unknown_key (0.19s)
    --- PASS: TestManualReplay/malformed_predecessor (0.18s)
    --- PASS: TestManualReplay/truncation (0.18s)
    --- PASS: TestManualReplay/rewrite (0.19s)
    --- PASS: TestManualReplay/wrong_from (0.20s)
    --- PASS: TestManualReplay/wrong_to (0.20s)
    --- PASS: TestManualReplay/wrong_idea (0.20s)
    --- PASS: TestManualReplay/mismatched_JSON (0.21s)
=== RUN   TestManualStrictJSON
--- PASS: TestManualStrictJSON (0.10s)
=== RUN   TestManualMergeParents
=== RUN   TestManualMergeParents/false/compatible
=== RUN   TestManualMergeParents/false/second_parent
=== RUN   TestManualMergeParents/false/divergent
=== RUN   TestManualMergeParents/false/rewritten
=== RUN   TestManualMergeParents/false/record_loss
=== RUN   TestManualMergeParents/false/incomparable
=== RUN   TestManualMergeParents/false/new_transition
=== RUN   TestManualMergeParents/false/ambiguous_evidence
=== RUN   TestManualMergeParents/true/compatible
=== RUN   TestManualMergeParents/true/second_parent
=== RUN   TestManualMergeParents/true/divergent
=== RUN   TestManualMergeParents/true/rewritten
=== RUN   TestManualMergeParents/true/record_loss
=== RUN   TestManualMergeParents/true/incomparable
=== RUN   TestManualMergeParents/true/new_transition
=== RUN   TestManualMergeParents/true/ambiguous_evidence
--- PASS: TestManualMergeParents (4.09s)
    --- PASS: TestManualMergeParents/false/compatible (0.21s)
    --- PASS: TestManualMergeParents/false/second_parent (0.24s)
    --- PASS: TestManualMergeParents/false/divergent (0.25s)
    --- PASS: TestManualMergeParents/false/rewritten (0.30s)
    --- PASS: TestManualMergeParents/false/record_loss (0.24s)
    --- PASS: TestManualMergeParents/false/incomparable (0.28s)
    --- PASS: TestManualMergeParents/false/new_transition (0.24s)
    --- PASS: TestManualMergeParents/false/ambiguous_evidence (0.26s)
    --- PASS: TestManualMergeParents/true/compatible (0.25s)
    --- PASS: TestManualMergeParents/true/second_parent (0.25s)
    --- PASS: TestManualMergeParents/true/divergent (0.25s)
    --- PASS: TestManualMergeParents/true/rewritten (0.27s)
    --- PASS: TestManualMergeParents/true/record_loss (0.25s)
    --- PASS: TestManualMergeParents/true/incomparable (0.29s)
    --- PASS: TestManualMergeParents/true/new_transition (0.24s)
    --- PASS: TestManualMergeParents/true/ambiguous_evidence (0.26s)
=== RUN   TestManualPublicationBoundary
--- PASS: TestManualPublicationBoundary (0.17s)
=== RUN   TestManualSnapshotsWithCompatibleThirdParent
--- PASS: TestManualSnapshotsWithCompatibleThirdParent (0.57s)
=== RUN   TestManualSeparateRecordPrefixes
--- PASS: TestManualSeparateRecordPrefixes (0.35s)
=== RUN   TestManualStoreInPinnedTree
--- PASS: TestManualStoreInPinnedTree (0.25s)
=== RUN   TestManualRecordedSlugAfterDirectoryRemoval
--- PASS: TestManualRecordedSlugAfterDirectoryRemoval (0.20s)
=== RUN   TestManualDiscoveryAfterUnshallow
--- PASS: TestManualDiscoveryAfterUnshallow (0.33s)
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/extra_admission
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/missing_admission
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/unrelated_evidence
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/missing_blob
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/path_traversal
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/late_authority
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/same_transition
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/unpublished_prior
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/retro_without_prior
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/copied_original
=== RUN   TestManualOwnerAuthorityAndAdmissionErrors/symlinked_prior
--- PASS: TestManualOwnerAuthorityAndAdmissionErrors (3.73s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/extra_admission (0.35s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/missing_admission (0.38s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/unrelated_evidence (0.39s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/missing_blob (0.34s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/path_traversal (0.31s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/late_authority (0.26s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/same_transition (0.25s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/unpublished_prior (0.36s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/retro_without_prior (0.33s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/copied_original (0.34s)
    --- PASS: TestManualOwnerAuthorityAndAdmissionErrors/symlinked_prior (0.42s)
=== RUN   TestManualProtectedSuffixFields
--- PASS: TestManualProtectedSuffixFields (0.00s)
=== RUN   TestManualProtectedSeparator
--- PASS: TestManualProtectedSeparator (0.00s)
=== RUN   TestReadRosterIDs
--- PASS: TestReadRosterIDs (0.00s)
=== RUN   TestReadRosterIDsMissing
--- PASS: TestReadRosterIDsMissing (0.00s)
=== RUN   TestCreateIdeaFullProvenanceOutsideFence
--- PASS: TestCreateIdeaFullProvenanceOutsideFence (0.00s)
=== RUN   TestValidateRoundOneArtifactRequiresExistingAlternatives
--- PASS: TestValidateRoundOneArtifactRequiresExistingAlternatives (0.00s)
=== RUN   TestValidateRoundOneArtifactUnreadable
--- PASS: TestValidateRoundOneArtifactUnreadable (0.00s)
=== RUN   TestReadFrontmatter
--- PASS: TestReadFrontmatter (0.00s)
=== RUN   TestInitWorkspaceAndStatus
--- PASS: TestInitWorkspaceAndStatus (0.01s)
=== RUN   TestInitWorkspaceWritesConsumerVersionMeta
--- PASS: TestInitWorkspaceWritesConsumerVersionMeta (0.00s)
=== RUN   TestCreateIdeaWithExclusionsRecordsExcluded
--- PASS: TestCreateIdeaWithExclusionsRecordsExcluded (0.00s)
=== RUN   TestCreateIdeaNoExclusionsOmitsExcludedLine
--- PASS: TestCreateIdeaNoExclusionsOmitsExcludedLine (0.00s)
=== RUN   TestTimestampedSlugShortensLongTask
--- PASS: TestTimestampedSlugShortensLongTask (0.00s)
=== RUN   TestTimestampedSlugFallsBackForEmptyTask
--- PASS: TestTimestampedSlugFallsBackForEmptyTask (0.00s)
=== RUN   TestInitWorkspaceWithTransportSeedsTransport
--- PASS: TestInitWorkspaceWithTransportSeedsTransport (0.01s)
PASS
ok  	parley-deck-cli/internal/protocol	19.573s
=== RUN   TestQuotaCycle3PendingDeclineDoesNotGrantMembership
--- PASS: TestQuotaCycle3PendingDeclineDoesNotGrantMembership (0.26s)
=== RUN   TestQuotaCycle3PendingDeclineBoundaries
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/accept
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/reserve
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/ordinary-block
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/quoted-note
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/mentioned-note
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/missing-counter
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/literal-status
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/outsider
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/review
=== RUN   TestQuotaCycle3PendingDeclineBoundaries/policy-on
--- PASS: TestQuotaCycle3PendingDeclineBoundaries (0.54s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/accept (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/reserve (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/ordinary-block (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/quoted-note (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/mentioned-note (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/missing-counter (0.05s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/literal-status (0.05s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/outsider (0.05s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/review (0.06s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/policy-on (0.04s)
=== RUN   TestProtocolPhaseThreeTemplateConsensusReady
--- PASS: TestProtocolPhaseThreeTemplateConsensusReady (0.01s)
=== RUN   TestLiveDeckConsensusCorpusMalformedNotAboveBase
    consensus_gate_regression_test.go:106: malformed: integrate-parley-bidding-addon ([line 163: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: loop-engineering-research ([line 135: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS line 149: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: meta-protocol-change-devx-speed ([line 121: unknown signoff status "✅ ACCEPT — design is unanimous (✅ ×4, zero reservations). Owner approved the"])
    consensus_gate_regression_test.go:106: malformed: parley-design-skills ([line 405: duplicate signoff for codex-1 line 444: duplicate signoff for codex-1])
    consensus_gate_regression_test.go:106: malformed: protocol-restructure-appendices ([line 74: unknown signoff status "✅ ACCEPT — unanimous ✅ ×4. Proceeding to Phase 6 review of the reorder."])
    consensus_gate_regression_test.go:106: malformed: readme-skill-catalogue ([line 152: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: skills-cli-install-path ([line 151: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS line 156: notes are required for 🟡 ACCEPT-WITH-RESERVATIONS])
    consensus_gate_regression_test.go:106: malformed: sync-skill-protocol-fallback ([line 84: unknown signoff status "✅ ACCEPT — body verbatim + patch bump as I proposed; I accept the neutral-header" line 89: unknown signoff status "✅ ACCEPT — this is exactly the narrow hybrid I recommended (body verbatim, neutral" line 93: unknown signoff status "🟡 ACCEPT-WITH-RESERVATIONS — agrees body-verbatim + neutral header + patch. Reserves" line 99: unknown signoff status "✅ ACCEPT — recommended pure (A); the neutral-header exception is within my \"placeholder"])
    consensus_gate_regression_test.go:106: malformed: track-aware-driver ([line 108: unknown signoff status "✅ ACCEPT — unanimous on substance (2×✅, 1×🟡 whose reservation the test plan resolves)."])
    consensus_gate_regression_test.go:112: corpus: 89 consensus.md checked, 9 malformed (base 9)
--- PASS: TestLiveDeckConsensusCorpusMalformedNotAboveBase (8.74s)
=== RUN   TestDraftAndAppendSignoffTriage
--- PASS: TestDraftAndAppendSignoffTriage (0.10s)
=== RUN   TestMalformedSignoffs
--- PASS: TestMalformedSignoffs (0.01s)
=== RUN   TestManualStatusAliasesAffectTriage
--- PASS: TestManualStatusAliasesAffectTriage (0.01s)
=== RUN   TestFinalizeCreatesFinalAndUpdatesStatus
--- PASS: TestFinalizeCreatesFinalAndUpdatesStatus (0.13s)
=== RUN   TestReservedFinalizeRequiresOpenItems
--- PASS: TestReservedFinalizeRequiresOpenItems (0.08s)
=== RUN   TestReservedFinalizeSucceedsWithOpenItems
--- PASS: TestReservedFinalizeSucceedsWithOpenItems (0.12s)
=== RUN   TestReopenBlockedConsensus
--- PASS: TestReopenBlockedConsensus (0.03s)
=== RUN   TestReviewDraftUsesReviewPath
--- PASS: TestReviewDraftUsesReviewPath (0.02s)
=== RUN   TestDraftSelectsLatestRoundNumerically
--- PASS: TestDraftSelectsLatestRoundNumerically (0.03s)
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all
--- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus (0.34s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL (0.11s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final (0.11s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all (0.11s)
=== RUN   TestReviewExclusionReadsThePinNotTheDesignation
--- PASS: TestReviewExclusionReadsThePinNotTheDesignation (0.00s)
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/design_round
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_unresolvable
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_FINAL_drafter
=== RUN   TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_pin
--- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/design_round (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_unresolvable (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_FINAL_drafter (0.00s)
    --- PASS: TestExpectedRoundParticipantsUnaffectedByDesignation/review_round,_pin (0.00s)
=== RUN   TestDropoutHistoricalBlockAndFindingsStayBinding
--- PASS: TestDropoutHistoricalBlockAndFindingsStayBinding (0.21s)
=== RUN   TestManualCompletedSubstitution
=== RUN   TestManualCompletedSubstitution/complete
=== RUN   TestManualCompletedSubstitution/review_changed_before_E
=== RUN   TestManualCompletedSubstitution/blocked
=== RUN   TestManualCompletedSubstitution/missing_voter
=== RUN   TestManualCompletedSubstitution/duplicate
=== RUN   TestManualCompletedSubstitution/fixes
=== RUN   TestManualCompletedSubstitution/wrong_revision
=== RUN   TestManualCompletedSubstitution/wrong_draft
=== RUN   TestManualCompletedSubstitution/no_repair
=== RUN   TestManualCompletedSubstitution/wrong_recipient
=== RUN   TestManualCompletedSubstitution/later_quote
=== RUN   TestManualCompletedSubstitution/missing_original
=== RUN   TestManualCompletedSubstitution/bad_original
=== RUN   TestManualCompletedSubstitution/late_evidence
=== RUN   TestManualCompletedSubstitution/unknown_disposition
=== RUN   TestManualCompletedSubstitution/quotation_only
=== RUN   TestManualCompletedSubstitution/unrelated_repair
=== RUN   TestManualCompletedSubstitution/absent_selection
=== RUN   TestManualCompletedSubstitution/late_echo
=== RUN   TestManualCompletedSubstitution/late_change
=== RUN   TestManualCompletedSubstitution/three_voters
=== RUN   TestManualCompletedSubstitution/third_voter_missing
=== RUN   TestManualCompletedSubstitution/standard_complete
=== RUN   TestManualCompletedSubstitution/fast_complete
=== RUN   TestManualCompletedSubstitution/successor_absent
=== RUN   TestManualCompletedSubstitution/independent_absent
=== RUN   TestManualCompletedSubstitution/strict_complete
=== RUN   TestManualCompletedSubstitution/strict_empty_placeholder
=== RUN   TestManualCompletedSubstitution/strict_detailed_placeholder
=== RUN   TestManualCompletedSubstitution/strict_contradictory
=== RUN   TestManualCompletedSubstitution/strict_empty_title
=== RUN   TestManualCompletedSubstitution/strict_unresolved
=== RUN   TestManualCompletedSubstitution/strict_limited_scope
=== RUN   TestManualCompletedSubstitution/strict_old_round
=== RUN   TestManualCompletedSubstitution/malformed_count
=== RUN   TestManualCompletedSubstitution/duplicate_gate
=== RUN   TestManualCompletedSubstitution/blocked_gate
=== RUN   TestManualCompletedSubstitution/absent_count
=== RUN   TestManualCompletedSubstitution/invalid_status
=== RUN   TestManualCompletedSubstitution/missing_notes
=== RUN   TestManualCompletedSubstitution/wrong_original_recipient
=== RUN   TestManualCompletedSubstitution/repair_by_implementer
=== RUN   TestManualCompletedSubstitution/unrelated_verified_repair
=== RUN   TestManualCompletedSubstitution/admission_at_P
=== RUN   TestManualCompletedSubstitution/wrong_prior_selection
--- PASS: TestManualCompletedSubstitution (33.88s)
    --- PASS: TestManualCompletedSubstitution/complete (0.72s)
    --- PASS: TestManualCompletedSubstitution/review_changed_before_E (0.54s)
    --- PASS: TestManualCompletedSubstitution/blocked (0.56s)
    --- PASS: TestManualCompletedSubstitution/missing_voter (0.56s)
    --- PASS: TestManualCompletedSubstitution/duplicate (0.56s)
    --- PASS: TestManualCompletedSubstitution/fixes (0.53s)
    --- PASS: TestManualCompletedSubstitution/wrong_revision (0.54s)
    --- PASS: TestManualCompletedSubstitution/wrong_draft (0.56s)
    --- PASS: TestManualCompletedSubstitution/no_repair (0.57s)
    --- PASS: TestManualCompletedSubstitution/wrong_recipient (0.53s)
    --- PASS: TestManualCompletedSubstitution/later_quote (0.56s)
    --- PASS: TestManualCompletedSubstitution/missing_original (0.54s)
    --- PASS: TestManualCompletedSubstitution/bad_original (0.55s)
    --- PASS: TestManualCompletedSubstitution/late_evidence (0.55s)
    --- PASS: TestManualCompletedSubstitution/unknown_disposition (0.54s)
    --- PASS: TestManualCompletedSubstitution/quotation_only (0.56s)
    --- PASS: TestManualCompletedSubstitution/unrelated_repair (0.65s)
    --- PASS: TestManualCompletedSubstitution/absent_selection (0.58s)
    --- PASS: TestManualCompletedSubstitution/late_echo (0.59s)
    --- PASS: TestManualCompletedSubstitution/late_change (0.94s)
    --- PASS: TestManualCompletedSubstitution/three_voters (0.97s)
    --- PASS: TestManualCompletedSubstitution/third_voter_missing (0.96s)
    --- PASS: TestManualCompletedSubstitution/standard_complete (1.13s)
    --- PASS: TestManualCompletedSubstitution/fast_complete (1.21s)
    --- PASS: TestManualCompletedSubstitution/successor_absent (0.92s)
    --- PASS: TestManualCompletedSubstitution/independent_absent (0.92s)
    --- PASS: TestManualCompletedSubstitution/strict_complete (1.16s)
    --- PASS: TestManualCompletedSubstitution/strict_empty_placeholder (1.16s)
    --- PASS: TestManualCompletedSubstitution/strict_detailed_placeholder (1.01s)
    --- PASS: TestManualCompletedSubstitution/strict_contradictory (0.94s)
    --- PASS: TestManualCompletedSubstitution/strict_empty_title (0.89s)
    --- PASS: TestManualCompletedSubstitution/strict_unresolved (0.60s)
    --- PASS: TestManualCompletedSubstitution/strict_limited_scope (0.52s)
    --- PASS: TestManualCompletedSubstitution/strict_old_round (0.53s)
    --- PASS: TestManualCompletedSubstitution/malformed_count (0.52s)
    --- PASS: TestManualCompletedSubstitution/duplicate_gate (0.60s)
    --- PASS: TestManualCompletedSubstitution/blocked_gate (0.98s)
    --- PASS: TestManualCompletedSubstitution/absent_count (0.83s)
    --- PASS: TestManualCompletedSubstitution/invalid_status (0.96s)
    --- PASS: TestManualCompletedSubstitution/missing_notes (0.89s)
    --- PASS: TestManualCompletedSubstitution/wrong_original_recipient (0.80s)
    --- PASS: TestManualCompletedSubstitution/repair_by_implementer (0.75s)
    --- PASS: TestManualCompletedSubstitution/unrelated_verified_repair (0.82s)
    --- PASS: TestManualCompletedSubstitution/admission_at_P (1.03s)
    --- PASS: TestManualCompletedSubstitution/wrong_prior_selection (1.03s)
=== RUN   TestManualMixedStoreBeforeMutation
=== RUN   TestManualMixedStoreBeforeMutation/quota-kickoff.json
=== RUN   TestManualMixedStoreBeforeMutation/quota-history
--- PASS: TestManualMixedStoreBeforeMutation (0.10s)
    --- PASS: TestManualMixedStoreBeforeMutation/quota-kickoff.json (0.05s)
    --- PASS: TestManualMixedStoreBeforeMutation/quota-history (0.05s)
=== RUN   TestLiveDeckConsensusCorpusNoStatusErrors
--- PASS: TestLiveDeckConsensusCorpusNoStatusErrors (9.76s)
=== RUN   TestManualLegacyExcludedIdeas
--- PASS: TestManualLegacyExcludedIdeas (1.51s)
=== RUN   TestManualArchiveAndAppend
=== RUN   TestManualArchiveAndAppend/active
=== RUN   TestManualArchiveAndAppend/ordinary
=== RUN   TestManualArchiveAndAppend/cli
=== RUN   TestManualArchiveAndAppend/combined_cli
=== RUN   TestManualArchiveAndAppend/combined_ordinary
=== RUN   TestManualArchiveAndAppend/crlf
=== RUN   TestManualArchiveAndAppend/no_final_newline
=== RUN   TestManualArchiveAndAppend/literal_heading
=== RUN   TestManualArchiveAndAppend/reason_with_vote
=== RUN   TestManualArchiveAndAppend/altered_vote
=== RUN   TestManualArchiveAndAppend/missing_vote
=== RUN   TestManualArchiveAndAppend/missing_archive
=== RUN   TestManualArchiveAndAppend/altered_archive
=== RUN   TestManualArchiveAndAppend/truncated_archive
=== RUN   TestManualArchiveAndAppend/wrong_archive
=== RUN   TestManualArchiveAndAppend/extra_former_vote
=== RUN   TestManualArchiveAndAppend/late_copy
=== RUN   TestManualArchiveAndAppend/forged_vote
=== RUN   TestManualArchiveAndAppend/altered_prefix
=== RUN   TestManualArchiveAndAppend/duplicate
=== RUN   TestManualArchiveAndAppend/live_append
=== RUN   TestManualArchiveAndAppend/former_append
--- PASS: TestManualArchiveAndAppend (8.63s)
    --- PASS: TestManualArchiveAndAppend/active (0.76s)
    --- PASS: TestManualArchiveAndAppend/ordinary (0.33s)
    --- PASS: TestManualArchiveAndAppend/cli (0.33s)
    --- PASS: TestManualArchiveAndAppend/combined_cli (0.28s)
    --- PASS: TestManualArchiveAndAppend/combined_ordinary (0.27s)
    --- PASS: TestManualArchiveAndAppend/crlf (0.31s)
    --- PASS: TestManualArchiveAndAppend/no_final_newline (0.30s)
    --- PASS: TestManualArchiveAndAppend/literal_heading (0.29s)
    --- PASS: TestManualArchiveAndAppend/reason_with_vote (0.27s)
    --- PASS: TestManualArchiveAndAppend/altered_vote (0.77s)
    --- PASS: TestManualArchiveAndAppend/missing_vote (0.81s)
    --- PASS: TestManualArchiveAndAppend/missing_archive (0.32s)
    --- PASS: TestManualArchiveAndAppend/altered_archive (0.30s)
    --- PASS: TestManualArchiveAndAppend/truncated_archive (0.26s)
    --- PASS: TestManualArchiveAndAppend/wrong_archive (0.26s)
    --- PASS: TestManualArchiveAndAppend/extra_former_vote (0.25s)
    --- PASS: TestManualArchiveAndAppend/late_copy (0.29s)
    --- PASS: TestManualArchiveAndAppend/forged_vote (0.20s)
    --- PASS: TestManualArchiveAndAppend/altered_prefix (0.69s)
    --- PASS: TestManualArchiveAndAppend/duplicate (0.65s)
    --- PASS: TestManualArchiveAndAppend/live_append (0.38s)
    --- PASS: TestManualArchiveAndAppend/former_append (0.29s)
=== RUN   TestManualPinnedReviewers
=== RUN   TestManualPinnedReviewers/standard/FINAL.md
=== RUN   TestManualPinnedReviewers/standard/IMPLEMENTATION.md
=== RUN   TestManualPinnedReviewers/fast/FINAL.md
=== RUN   TestManualPinnedReviewers/fast/IMPLEMENTATION.md
--- PASS: TestManualPinnedReviewers (3.13s)
    --- PASS: TestManualPinnedReviewers/standard/FINAL.md (0.78s)
    --- PASS: TestManualPinnedReviewers/standard/IMPLEMENTATION.md (0.76s)
    --- PASS: TestManualPinnedReviewers/fast/FINAL.md (0.77s)
    --- PASS: TestManualPinnedReviewers/fast/IMPLEMENTATION.md (0.83s)
=== RUN   TestManualFinalVotes
=== RUN   TestManualFinalVotes/collapsed
=== RUN   TestManualFinalVotes/separate
=== RUN   TestManualFinalVotes/unsigned_separate
=== RUN   TestManualFinalVotes/ineligible
=== RUN   TestManualFinalVotes/changed
=== RUN   TestManualFinalVotes/lost
=== RUN   TestManualFinalVotes/archived
=== RUN   TestManualFinalVotes/missing_consensus
=== RUN   TestManualFinalVotes/legacy
--- PASS: TestManualFinalVotes (3.81s)
    --- PASS: TestManualFinalVotes/collapsed (1.23s)
    --- PASS: TestManualFinalVotes/separate (0.20s)
    --- PASS: TestManualFinalVotes/unsigned_separate (0.21s)
    --- PASS: TestManualFinalVotes/ineligible (0.20s)
    --- PASS: TestManualFinalVotes/changed (0.22s)
    --- PASS: TestManualFinalVotes/lost (0.21s)
    --- PASS: TestManualFinalVotes/archived (0.24s)
    --- PASS: TestManualFinalVotes/missing_consensus (1.21s)
    --- PASS: TestManualFinalVotes/legacy (0.09s)
=== RUN   TestManualVetoOccurrenceAndReturn
--- PASS: TestManualVetoOccurrenceAndReturn (1.08s)
=== RUN   TestManualEligibilityAcrossReturn
=== RUN   TestManualEligibilityAcrossReturn/before_admission
=== RUN   TestManualEligibilityAcrossReturn/during_absence
=== RUN   TestManualEligibilityAcrossReturn/fresh_vote
=== RUN   TestManualEligibilityAcrossReturn/reservation
=== RUN   TestManualEligibilityAcrossReturn/consensus_reopen
=== RUN   TestManualEligibilityAcrossReturn/changed_slug
=== RUN   TestManualEligibilityAcrossReturn/other_dropout
=== RUN   TestManualEligibilityAcrossReturn/reused_ruling
=== RUN   TestManualEligibilityAcrossReturn/archived_ruling
=== RUN   TestManualEligibilityAcrossReturn/copied_ruling
=== RUN   TestManualEligibilityAcrossReturn/reattested_ruling
=== RUN   TestManualEligibilityAcrossReturn/fresh_removal
=== RUN   TestManualEligibilityAcrossReturn/explicit_next_decision
=== RUN   TestManualEligibilityAcrossReturn/ambiguous_next_decision
--- PASS: TestManualEligibilityAcrossReturn (5.49s)
    --- PASS: TestManualEligibilityAcrossReturn/before_admission (0.32s)
    --- PASS: TestManualEligibilityAcrossReturn/during_absence (0.32s)
    --- PASS: TestManualEligibilityAcrossReturn/fresh_vote (0.61s)
    --- PASS: TestManualEligibilityAcrossReturn/reservation (0.20s)
    --- PASS: TestManualEligibilityAcrossReturn/consensus_reopen (0.49s)
    --- PASS: TestManualEligibilityAcrossReturn/changed_slug (0.19s)
    --- PASS: TestManualEligibilityAcrossReturn/other_dropout (0.31s)
    --- PASS: TestManualEligibilityAcrossReturn/reused_ruling (0.38s)
    --- PASS: TestManualEligibilityAcrossReturn/archived_ruling (0.42s)
    --- PASS: TestManualEligibilityAcrossReturn/copied_ruling (0.44s)
    --- PASS: TestManualEligibilityAcrossReturn/reattested_ruling (0.43s)
    --- PASS: TestManualEligibilityAcrossReturn/fresh_removal (0.38s)
    --- PASS: TestManualEligibilityAcrossReturn/explicit_next_decision (0.49s)
    --- PASS: TestManualEligibilityAcrossReturn/ambiguous_next_decision (0.50s)
=== RUN   TestManualFindingDisposition
=== RUN   TestManualFindingDisposition/open
=== RUN   TestManualFindingDisposition/resolved
=== RUN   TestManualFindingDisposition/independent
=== RUN   TestManualFindingDisposition/execution_implementer
=== RUN   TestManualFindingDisposition/unsupported
=== RUN   TestManualFindingDisposition/negated
=== RUN   TestManualFindingDisposition/other_finding
--- PASS: TestManualFindingDisposition (1.98s)
    --- PASS: TestManualFindingDisposition/open (0.22s)
    --- PASS: TestManualFindingDisposition/resolved (0.28s)
    --- PASS: TestManualFindingDisposition/independent (0.29s)
    --- PASS: TestManualFindingDisposition/execution_implementer (0.30s)
    --- PASS: TestManualFindingDisposition/unsupported (0.30s)
    --- PASS: TestManualFindingDisposition/negated (0.30s)
    --- PASS: TestManualFindingDisposition/other_finding (0.29s)
=== RUN   TestManualValidCollapsedFinalize
--- PASS: TestManualValidCollapsedFinalize (0.53s)
=== RUN   TestManualDuplicateOwnerAndKickoffDrop
--- PASS: TestManualDuplicateOwnerAndKickoffDrop (0.22s)
=== RUN   TestManualOpaqueReasonAndAmbiguousBoundary
--- PASS: TestManualOpaqueReasonAndAmbiguousBoundary (0.25s)
=== RUN   TestManualApprovalAfterReturn
=== RUN   TestManualApprovalAfterReturn/accept
=== RUN   TestManualApprovalAfterReturn/reserve
--- PASS: TestManualApprovalAfterReturn (1.56s)
    --- PASS: TestManualApprovalAfterReturn/accept (0.71s)
    --- PASS: TestManualApprovalAfterReturn/reserve (0.85s)
=== RUN   TestManualMergeRetainsParentObligations
=== RUN   TestManualMergeRetainsParentObligations/departure_first
=== RUN   TestManualMergeRetainsParentObligations/review_first
--- PASS: TestManualMergeRetainsParentObligations (0.69s)
    --- PASS: TestManualMergeRetainsParentObligations/departure_first (0.35s)
    --- PASS: TestManualMergeRetainsParentObligations/review_first (0.34s)
=== RUN   TestManualWorkspaceRefresh
--- PASS: TestManualWorkspaceRefresh (0.46s)
=== RUN   TestManualProtectedSuffixRefusesAppend
=== RUN   TestManualProtectedSuffixRefusesAppend/consensus.md/##_Addendum
=== RUN   TestManualProtectedSuffixRefusesAppend/consensus.md/Extra_text.
=== RUN   TestManualProtectedSuffixRefusesAppend/consensus.md/Status:_accept
=== RUN   TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/##_Addendum
=== RUN   TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Extra_text.
=== RUN   TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Status:_accept
--- PASS: TestManualProtectedSuffixRefusesAppend (3.13s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/consensus.md/##_Addendum (0.53s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/consensus.md/Extra_text. (0.52s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/consensus.md/Status:_accept (0.53s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/##_Addendum (0.53s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Extra_text. (0.51s)
    --- PASS: TestManualProtectedSuffixRefusesAppend/round-01-consensus-aborted-01.md/Status:_accept (0.51s)
=== RUN   TestManualBlankLineAfterVote
--- PASS: TestManualBlankLineAfterVote (0.32s)
=== RUN   TestManualSyntaxOnRequestedDecision
=== RUN   TestManualSyntaxOnRequestedDecision/false_false
=== RUN   TestManualSyntaxOnRequestedDecision/false_true
=== RUN   TestManualSyntaxOnRequestedDecision/true_false
=== RUN   TestManualSyntaxOnRequestedDecision/true_true
--- PASS: TestManualSyntaxOnRequestedDecision (2.11s)
    --- PASS: TestManualSyntaxOnRequestedDecision/false_false (0.60s)
    --- PASS: TestManualSyntaxOnRequestedDecision/false_true (0.51s)
    --- PASS: TestManualSyntaxOnRequestedDecision/true_false (0.50s)
    --- PASS: TestManualSyntaxOnRequestedDecision/true_true (0.51s)
=== RUN   TestManualSecondProtectedVote
--- PASS: TestManualSecondProtectedVote (0.37s)
=== RUN   TestManualMutationWithMissingSource
=== RUN   TestManualMutationWithMissingSource/00-prompt.md
=== RUN   TestManualMutationWithMissingSource/directory
--- PASS: TestManualMutationWithMissingSource (1.01s)
    --- PASS: TestManualMutationWithMissingSource/00-prompt.md (0.50s)
    --- PASS: TestManualMutationWithMissingSource/directory (0.51s)
=== RUN   TestManualDuplicateReviewerRole
=== RUN   TestManualDuplicateReviewerRole/IMPLEMENTATION.md/implementer
=== RUN   TestManualDuplicateReviewerRole/IMPLEMENTATION.md/drafted-by
=== RUN   TestManualDuplicateReviewerRole/FINAL.md/implementer
=== RUN   TestManualDuplicateReviewerRole/FINAL.md/drafted-by
--- PASS: TestManualDuplicateReviewerRole (1.10s)
    --- PASS: TestManualDuplicateReviewerRole/IMPLEMENTATION.md/implementer (0.29s)
    --- PASS: TestManualDuplicateReviewerRole/IMPLEMENTATION.md/drafted-by (0.28s)
    --- PASS: TestManualDuplicateReviewerRole/FINAL.md/implementer (0.27s)
    --- PASS: TestManualDuplicateReviewerRole/FINAL.md/drafted-by (0.27s)
=== RUN   TestManualReopenReasonAtFirstAppearance
=== RUN   TestManualReopenReasonAtFirstAppearance/unsigned
=== RUN   TestManualReopenReasonAtFirstAppearance/before_kickoff
=== RUN   TestManualReopenReasonAtFirstAppearance/unknown_source
=== RUN   TestManualReopenReasonAtFirstAppearance/signed_veto
--- PASS: TestManualReopenReasonAtFirstAppearance (1.05s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/unsigned (0.25s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/before_kickoff (0.30s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/unknown_source (0.27s)
    --- PASS: TestManualReopenReasonAtFirstAppearance/signed_veto (0.23s)
=== RUN   TestManualReturnAfterQuotaHistory
=== RUN   TestManualReturnAfterQuotaHistory/kickoff
=== RUN   TestManualReturnAfterQuotaHistory/downgrade
=== RUN   TestManualReturnAfterQuotaHistory/incomplete
=== RUN   TestManualReturnAfterQuotaHistory/unrelated_identity
=== RUN   TestManualReturnAfterQuotaHistory/missing_authority
--- PASS: TestManualReturnAfterQuotaHistory (2.14s)
    --- PASS: TestManualReturnAfterQuotaHistory/kickoff (0.39s)
    --- PASS: TestManualReturnAfterQuotaHistory/downgrade (0.48s)
    --- PASS: TestManualReturnAfterQuotaHistory/incomplete (0.41s)
    --- PASS: TestManualReturnAfterQuotaHistory/unrelated_identity (0.40s)
    --- PASS: TestManualReturnAfterQuotaHistory/missing_authority (0.47s)
=== RUN   TestManualStatusDiscovery
=== RUN   TestManualStatusDiscovery/index_only
=== RUN   TestManualStatusDiscovery/index_mixed
=== RUN   TestManualStatusDiscovery/deleted
=== RUN   TestManualStatusDiscovery/unshallow
=== RUN   TestManualStatusDiscovery/third_parent
=== RUN   TestManualStatusDiscovery/subdirectory
--- PASS: TestManualStatusDiscovery (2.30s)
    --- PASS: TestManualStatusDiscovery/index_only (0.31s)
    --- PASS: TestManualStatusDiscovery/index_mixed (0.32s)
    --- PASS: TestManualStatusDiscovery/deleted (0.35s)
    --- PASS: TestManualStatusDiscovery/unshallow (0.58s)
    --- PASS: TestManualStatusDiscovery/third_parent (0.40s)
    --- PASS: TestManualStatusDiscovery/subdirectory (0.32s)
=== RUN   TestManualTreeEntryReplacement
=== RUN   TestManualTreeEntryReplacement/historical_vote_and_finding
=== RUN   TestManualTreeEntryReplacement/conflicting_entry_in_HEAD
=== RUN   TestManualTreeEntryReplacement/historical_review_symlink
--- PASS: TestManualTreeEntryReplacement (1.02s)
    --- PASS: TestManualTreeEntryReplacement/historical_vote_and_finding (0.39s)
    --- PASS: TestManualTreeEntryReplacement/conflicting_entry_in_HEAD (0.32s)
    --- PASS: TestManualTreeEntryReplacement/historical_review_symlink (0.31s)
=== RUN   TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow
--- PASS: TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow (0.24s)
=== RUN   TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts
--- PASS: TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts (0.17s)
=== RUN   TestQuotaKickoffExcludedIdentityNeverKnown
--- PASS: TestQuotaKickoffExcludedIdentityNeverKnown (0.03s)
=== RUN   TestQuotaRetainedVetoOnlyOwnerRulingCanDispose
--- PASS: TestQuotaRetainedVetoOnlyOwnerRulingCanDispose (0.34s)
=== RUN   TestQuotaFixupReincludeWithdrawThenAppendSignoff
--- PASS: TestQuotaFixupReincludeWithdrawThenAppendSignoff (2.17s)
=== RUN   TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal
    quota_test.go:268: ordinary off-mode return imported without extra record; manual revision cannot authorize retained-veto withdrawal; original bytes preserved
--- PASS: TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal (0.26s)
=== RUN   TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto
--- PASS: TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto (1.40s)
=== RUN   TestBlankRoundArtifactDoesNotCountAsFiled
--- PASS: TestBlankRoundArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestFrontmatterOnlyArtifactDoesNotCountAsFiled
--- PASS: TestFrontmatterOnlyArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestHeadinglessArtifactDoesNotCountAsFiled
--- PASS: TestHeadinglessArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestAbsentArtifactStillReportsAsMissing
--- PASS: TestAbsentArtifactStillReportsAsMissing (0.00s)
=== RUN   TestWellFormedArtifactCounts
--- PASS: TestWellFormedArtifactCounts (0.00s)
=== RUN   TestReviewRoundDoesNotExpectTheImplementersFile
--- PASS: TestReviewRoundDoesNotExpectTheImplementersFile (0.00s)
=== RUN   TestUnresolvableImplementerExpectsEveryone
--- PASS: TestUnresolvableImplementerExpectsEveryone (0.00s)
=== RUN   TestFinalDrafterIsTheFallbackImplementer
--- PASS: TestFinalDrafterIsTheFallbackImplementer (0.00s)
=== RUN   TestSignoffsBeforeTheSignoffsHeadingDoNotCount
--- PASS: TestSignoffsBeforeTheSignoffsHeadingDoNotCount (0.00s)
=== RUN   TestSignoffsUnderLaterHeadingsStillCount
--- PASS: TestSignoffsUnderLaterHeadingsStillCount (0.00s)
=== RUN   TestFinalizeRejectsANonParticipantDrafter
--- PASS: TestFinalizeRejectsANonParticipantDrafter (0.11s)
=== RUN   TestReservationMustBeNamedInDeferredItems
--- PASS: TestReservationMustBeNamedInDeferredItems (0.00s)
=== RUN   TestConsensusDeclaringAnotherIdeaIsReported
--- PASS: TestConsensusDeclaringAnotherIdeaIsReported (0.00s)
=== RUN   TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff
--- PASS: TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff (0.09s)
=== RUN   TestReviewConsensusTemplateMatchesTheDriverSchema
--- PASS: TestReviewConsensusTemplateMatchesTheDriverSchema (0.04s)
=== RUN   TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited
--- PASS: TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited (0.14s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit (0.03s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection (0.03s)
=== RUN   TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff
--- PASS: TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff (0.14s)
=== RUN   TestAbsentTrackReviewConsensusUsesTheStandardQuorum
--- PASS: TestAbsentTrackReviewConsensusUsesTheStandardQuorum (0.09s)
PASS
ok  	parley-deck-cli/internal/consensus	103.781s
=== RUN   TestDropoutPolicyLegacyBytesAndStrictExtension
--- PASS: TestDropoutPolicyLegacyBytesAndStrictExtension (0.00s)
=== RUN   TestDropoutProofAndEvidenceBackedImplementerFloor
--- PASS: TestDropoutProofAndEvidenceBackedImplementerFloor (0.00s)
=== RUN   TestDropoutPermanentAcrossPolicyDowngradeAndKickoff
--- PASS: TestDropoutPermanentAcrossPolicyDowngradeAndKickoff (0.00s)
=== RUN   TestExhaustionPolicyDoesNotWidenSavedBytes
--- PASS: TestExhaustionPolicyDoesNotWidenSavedBytes (0.00s)
=== RUN   TestOptionalParticipantPolicyIsNewAndExplicit
--- PASS: TestOptionalParticipantPolicyIsNewAndExplicit (0.00s)
=== RUN   TestQuotaBatchCommitFaultsAndTruncation
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/create
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/write
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/sync
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/publish
=== RUN   TestQuotaBatchCommitFaultsAndTruncation/directory-sync
--- PASS: TestQuotaBatchCommitFaultsAndTruncation (0.11s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/create (0.03s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/write (0.02s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/sync (0.02s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/publish (0.02s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/directory-sync (0.02s)
=== RUN   TestQuotaPolicyJSONRequiresPresenceAndHistoryRejectsDuplicateKeys
--- PASS: TestQuotaPolicyJSONRequiresPresenceAndHistoryRejectsDuplicateKeys (0.01s)
=== RUN   TestQuotaNewScopeAndOldScopeImmutable
--- PASS: TestQuotaNewScopeAndOldScopeImmutable (0.02s)
=== RUN   TestQuotaBatchPermutations
--- PASS: TestQuotaBatchPermutations (0.00s)
=== RUN   TestQuotaFloorRolesAndSuccess
=== RUN   TestQuotaFloorRolesAndSuccess/three-to-one
=== RUN   TestQuotaFloorRolesAndSuccess/two
=== RUN   TestQuotaFloorRolesAndSuccess/duplicate
=== RUN   TestQuotaFloorRolesAndSuccess/unresolved
=== RUN   TestQuotaFloorRolesAndSuccess/facilitator
=== RUN   TestQuotaFloorRolesAndSuccess/designee
=== RUN   TestQuotaFloorRolesAndSuccess/pin
=== RUN   TestQuotaFloorRolesAndSuccess/drafter
=== RUN   TestQuotaFloorRolesAndSuccess/global-default-unpinned
--- PASS: TestQuotaFloorRolesAndSuccess (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/three-to-one (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/two (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/duplicate (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/unresolved (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/facilitator (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/designee (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/pin (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/drafter (0.00s)
    --- PASS: TestQuotaFloorRolesAndSuccess/global-default-unpinned (0.00s)
=== RUN   TestQuotaFrozenKickoffAndTruncation
--- PASS: TestQuotaFrozenKickoffAndTruncation (0.01s)
=== RUN   TestQuotaPolicyAndHints
--- PASS: TestQuotaPolicyAndHints (0.00s)
=== RUN   TestOwnerSuccessionOrder
=== RUN   TestOwnerSuccessionOrder/participant
=== RUN   TestOwnerSuccessionOrder/organizer
=== RUN   TestOwnerSuccessionOrder/implementer
=== RUN   TestOwnerSuccessionOrder/both
=== RUN   TestOwnerSuccessionOrder/simultaneous_third_loss
=== RUN   TestOwnerSuccessionOrder/do_not_skip_first_survivor
=== RUN   TestOwnerSuccessionOrder/do_not_replace_counterpart
--- PASS: TestOwnerSuccessionOrder (0.00s)
    --- PASS: TestOwnerSuccessionOrder/participant (0.00s)
    --- PASS: TestOwnerSuccessionOrder/organizer (0.00s)
    --- PASS: TestOwnerSuccessionOrder/implementer (0.00s)
    --- PASS: TestOwnerSuccessionOrder/both (0.00s)
    --- PASS: TestOwnerSuccessionOrder/simultaneous_third_loss (0.00s)
    --- PASS: TestOwnerSuccessionOrder/do_not_skip_first_survivor (0.00s)
    --- PASS: TestOwnerSuccessionOrder/do_not_replace_counterpart (0.00s)
=== RUN   TestExhaustionRoleBatchFloorAndExternalFacilitator
--- PASS: TestExhaustionRoleBatchFloorAndExternalFacilitator (0.00s)
=== RUN   TestRoleFieldsDoNotChangeLegacySerialization
--- PASS: TestRoleFieldsDoNotChangeLegacySerialization (0.00s)
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default_and_exhausted_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/exhausted_organizer_and_ordinary_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/both_roles_and_ordinary_first_survivor
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/unusable_ordinary_counterpart
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_pinned_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_designated_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default_and_exhausted_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/exhausted_organizer_and_ordinary_peer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/both_roles_and_ordinary_first_survivor
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/unusable_ordinary_counterpart
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_pinned_implementer
=== RUN   TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_designated_implementer
--- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_default_and_exhausted_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/exhausted_organizer_and_ordinary_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/both_roles_and_ordinary_first_survivor (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/unusable_ordinary_counterpart (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_pinned_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/legacy/ordinary_designated_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_default_and_exhausted_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/exhausted_organizer_and_ordinary_peer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/both_roles_and_ordinary_first_survivor (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/unusable_ordinary_counterpart (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_pinned_implementer (0.00s)
    --- PASS: TestExhaustionSuccessionUsesNativeRoleLossAndWholeBatch/global-default/ordinary_designated_implementer (0.00s)
=== RUN   TestOptionalParticipantFloorCountsTheRoleHolder
--- PASS: TestOptionalParticipantFloorCountsTheRoleHolder (0.00s)
=== RUN   TestOptionalParticipantFacilitatorWithoutRoleIsNoHolder
--- PASS: TestOptionalParticipantFacilitatorWithoutRoleIsNoHolder (0.00s)
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/live
=== RUN   TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/archived
--- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding (0.38s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/live (0.19s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/archived (0.18s)
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob
--- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates (0.52s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit (0.09s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob (0.10s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest (0.11s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote (0.12s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob (0.11s)
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-wrong-idea
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/fabricated-path
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/unquoted-content
--- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects (0.26s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit (0.01s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author (0.06s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-wrong-idea (0.06s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/fabricated-path (0.00s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/unquoted-content (0.02s)
=== RUN   TestQuotaFixupNoticeNamesRemainingGates
--- PASS: TestQuotaFixupNoticeNamesRemainingGates (0.00s)
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/valid-recorded-confirmation
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/fabricated-body-confirmation
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-current-set
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-idea
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/invalid-date
=== RUN   TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/policy-widening
--- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/valid-recorded-confirmation (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/fabricated-body-confirmation (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-current-set (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/wrong-idea (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/invalid-date (0.00s)
    --- PASS: TestQuotaFixupHistoryRevalidatesManualAndCatchupSnapshots/policy-widening (0.00s)
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/excluded:_new_—_unavailable_—_confirmed_2026-10-04_
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//
=== RUN   TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//excluded:_new_—_unavailable_—_confirmed_2026-10-04_
--- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-01/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/round-02/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/consensus/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/final/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot/closed/excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot// (0.00s)
    --- PASS: TestQuotaCycle4ManualRoundOneHistoryUsesOnlySnapshot//excluded:_new_—_unavailable_—_confirmed_2026-10-04_ (0.00s)
PASS
ok  	parley-deck-cli/internal/quota	1.633s
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/corrupt
--- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten (0.52s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied (0.18s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing (0.17s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/corrupt (0.17s)
=== RUN   TestQuotaCycle2MissingManifestBeforeManualCommitAndCheckedRecovery
--- PASS: TestQuotaCycle2MissingManifestBeforeManualCommitAndCheckedRecovery (0.17s)
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/dead
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-host
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-boot
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-host
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-boot
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/legacy
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-writer
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-supervisor
=== RUN   TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-group
--- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay (0.55s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/dead (0.12s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-host (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-boot (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-host (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-boot (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/legacy (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-writer (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-supervisor (0.05s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-group (0.05s)
=== RUN   TestQuotaCycle2NativeCrashWriter
    cycle2_test.go:213: unsettled writer for idea native-crash: c3698590-8ab2-49dc-bfe0-bea9642d68f0: only proven-dead local supervisor, writer and process group may be settled; stop/verify the original host's supervisor and writer, then run parley quota recover; legacy or unknown identity requires restoration of authentic terminal evidence, never a fabricated settlement
--- FAIL: TestQuotaCycle2NativeCrashWriter (0.25s)
=== RUN   TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority
--- PASS: TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority (0.25s)
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-notice
quota notice batch-b566c1b4689e05e93bb1fee38cd67eb06fd47c9628d2270e658b30d5386a59ef: publication diagnostic (non-blocking; delivery unconfirmed): checked interruption notice
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete
--- PASS: TestQuotaCycle3NoticeDeliveryRecovery (2.20s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-archive (0.32s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-delete (0.33s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive (0.31s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete (0.33s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-notice (0.33s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive (0.31s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete (0.27s)
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/delete
--- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions (0.58s)
    --- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive (0.29s)
    --- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/delete (0.28s)
=== RUN   TestQuotaCycle4OwnerNoticeCopies
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/live/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/live/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/archived/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/archived/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/both/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/applied/both/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/replacement
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/annotation
=== RUN   TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/replacement
--- PASS: TestQuotaCycle4OwnerNoticeCopies (4.05s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/annotation (0.32s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/replacement (0.31s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/annotation (0.33s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/replacement (0.34s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/annotation (0.30s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/replacement (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/annotation (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/replacement (0.35s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/annotation (0.37s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/replacement (0.36s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/annotation (0.30s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/replacement (0.37s)
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/directory
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure
--- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic (1.64s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink (0.23s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/directory (0.23s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink (0.21s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink (0.26s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink (0.26s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file (0.25s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure (0.22s)
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/history
--- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate (0.80s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt (0.21s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt (0.21s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt (0.21s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/history (0.17s)
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice
quota notice batch-44ebdfd5719251b7b29505ff464c47d1360ff2c9ca06e0f2a41eba7ec405bd5e-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n1642556503/001/parley-deck/inbox/parley-to-user_batch-44ebdfd5719251b7b29505ff464c47d1360ff2c9ca06e0f2a41eba7ec405bd5e-manual-authority.md
quota notice batch-44ebdfd5719251b7b29505ff464c47d1360ff2c9ca06e0f2a41eba7ec405bd5e-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n1642556503/001/parley-deck/inbox/parley-to-user_batch-44ebdfd5719251b7b29505ff464c47d1360ff2c9ca06e0f2a41eba7ec405bd5e-manual-authority.md
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt
--- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt (0.36s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live (0.05s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive (0.06s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live (0.07s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive (0.07s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice (0.06s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt (0.05s)
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true
--- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites (0.24s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false (0.05s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true (0.04s)
=== RUN   TestQuotaCycle5AncestorAliasSharesLease
--- PASS: TestQuotaCycle5AncestorAliasSharesLease (0.05s)
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only
--- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged (0.07s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy (0.00s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off (0.04s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only (0.03s)
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/false
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/true
--- PASS: TestQuotaCycle5ManualClarificationUnsafePath (0.14s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/false (0.07s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/true (0.07s)
=== RUN   TestDropoutCrashDerivedProofNeverInventsTerminal
--- PASS: TestDropoutCrashDerivedProofNeverInventsTerminal (0.02s)
=== RUN   TestDropoutBlockingDecisionDeduplicatesAcrossRuns
--- PASS: TestDropoutBlockingDecisionDeduplicatesAcrossRuns (0.04s)
=== RUN   TestDropoutEveryReturnPathAfterDowngrade
--- PASS: TestDropoutEveryReturnPathAfterDowngrade (0.69s)
=== RUN   TestDropoutKickoffNoticeReceiptReplay
--- PASS: TestDropoutKickoffNoticeReceiptReplay (0.13s)
=== RUN   TestQuotaFixupProjectionWaitAndProcessExclusivity
    fixup_test.go:64: /private/var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaFixupProjectionWaitAndProcessExclusivity4194596659/001/.parley-runtime/membership/40fd2b0134f0c4f317f0678cfeaa1fd0cd7153f10195139d7172bb95f68f444f/projection.lease: different-process refusal after bounded wait; waiter acquired after release
--- PASS: TestQuotaFixupProjectionWaitAndProcessExclusivity (2.15s)
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_
--- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections (0.66s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00 (0.33s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_ (0.33s)
=== RUN   TestQuotaFixupReleasedContextCannotBeReused
--- PASS: TestQuotaFixupReleasedContextCannotBeReused (0.05s)
=== RUN   TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton
--- PASS: TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton (0.01s)
=== RUN   TestQuotaTransitionReplayHistoryAndIncompletePreservation
--- PASS: TestQuotaTransitionReplayHistoryAndIncompletePreservation (0.28s)
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied
--- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery (1.00s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt (0.23s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest (0.24s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation (0.25s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied (0.28s)
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter
--- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch (0.47s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub (0.12s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee (0.13s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin (0.12s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter (0.11s)
=== RUN   TestQuotaLifetimeLockDifferentRunAndOffScope
--- PASS: TestQuotaLifetimeLockDifferentRunAndOffScope (0.12s)
=== RUN   TestQuotaCrossProcessLease
--- PASS: TestQuotaCrossProcessLease (0.06s)
=== RUN   TestQuotaLaterRunReadsHistoryAndContradictionsBlock
--- PASS: TestQuotaLaterRunReadsHistoryAndContradictionsBlock (0.25s)
=== RUN   TestQuotaUnsettledWriterFromPriorRunBlocksRecovery
--- PASS: TestQuotaUnsettledWriterFromPriorRunBlocksRecovery (0.14s)
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor
--- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers (0.44s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor (0.17s)
=== RUN   TestOptionalParticipantsKeepTheSoleImplementer
--- PASS: TestOptionalParticipantsKeepTheSoleImplementer (0.18s)
=== RUN   TestOptionalParticipantsNeedV3AndProof
--- PASS: TestOptionalParticipantsNeedV3AndProof (0.15s)
=== RUN   TestOptionalParticipantsProofSurvivesPolicyOnlyRevision
--- PASS: TestOptionalParticipantsProofSurvivesPolicyOnlyRevision (0.59s)
=== RUN   TestReviewGateProspectiveCommitAndPolicyRevision
--- PASS: TestReviewGateProspectiveCommitAndPolicyRevision (1.19s)
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/#00
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/unknown
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/cli-default
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-A_
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-B_
--- PASS: TestReviewGateSnapshotModelsAndNoEvidence (0.74s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/#00 (0.12s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/unknown (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/cli-default (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/_model-A_ (0.09s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a (0.10s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/_model-B_ (0.18s)
=== RUN   TestReviewGateProspectiveAdversarialEvidence
=== RUN   TestReviewGateProspectiveAdversarialEvidence/arbitrary-rule
=== RUN   TestReviewGateProspectiveAdversarialEvidence/wrong-agent
=== RUN   TestReviewGateProspectiveAdversarialEvidence/missing-attempt
=== RUN   TestReviewGateProspectiveAdversarialEvidence/duplicate-candidate
=== RUN   TestReviewGateProspectiveAdversarialEvidence/added-id
=== RUN   TestReviewGateProspectiveAdversarialEvidence/wrong-before
=== RUN   TestReviewGateProspectiveAdversarialEvidence/not-applied
=== RUN   TestReviewGateProspectiveAdversarialEvidence/protected
=== RUN   TestReviewGateProspectiveAdversarialEvidence/unknown-snapshot
=== RUN   TestReviewGateProspectiveAdversarialEvidence/pending
=== RUN   TestReviewGateProspectiveAdversarialEvidence/corrupt
--- PASS: TestReviewGateProspectiveAdversarialEvidence (0.53s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/arbitrary-rule (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-agent (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/missing-attempt (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/duplicate-candidate (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/added-id (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-before (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/not-applied (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/protected (0.06s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/unknown-snapshot (0.06s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/pending (0.06s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/corrupt (0.05s)
=== RUN   TestReviewGateKickoffAndLegacyRules
=== RUN   TestReviewGateKickoffAndLegacyRules/dropout
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/test
--- PASS: TestReviewGateKickoffAndLegacyRules (0.40s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/dropout (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1 (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1 (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1 (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/test (0.07s)
=== RUN   TestReviewGateAbsentSnapshotCannotQualify
--- PASS: TestReviewGateAbsentSnapshotCannotQualify (0.19s)
=== RUN   TestReviewGateLegacyEvidenceNegatives
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/reset-contradiction
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/reset-contradiction
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/valid-boundary
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-adapter
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-provenance
=== RUN   TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/reset-contradiction
--- PASS: TestReviewGateLegacyEvidenceNegatives (0.54s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/valid-boundary (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-adapter (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-provenance (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/reset-contradiction (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/valid-boundary (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-provenance (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/reset-contradiction (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/valid-boundary (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-provenance (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/reset-contradiction (0.04s)
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored
--- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority (2.03s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing (0.03s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea (0.14s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote (0.05s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash (0.04s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob (0.04s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted (0.03s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored (0.09s)
=== RUN   TestQuotaFixupScopeWideningIsExplicit
--- PASS: TestQuotaFixupScopeWideningIsExplicit (0.60s)
=== RUN   TestQuotaFixupKnobOffRecordedManualChanges
--- PASS: TestQuotaFixupKnobOffRecordedManualChanges (0.28s)
=== RUN   TestQuotaFixupOffModeCatchupKeepsPreChangePath
    revision_test.go:195: off-mode catch-up: plain participants edit plus late round accepted through ordinary Before; immutable manual snapshot survives artifact cleanup
--- PASS: TestQuotaFixupOffModeCatchupKeepsPreChangePath (0.14s)
=== RUN   TestQuotaFixupClosedRevisionFrozen
--- PASS: TestQuotaFixupClosedRevisionFrozen (0.17s)
=== RUN   TestOwnerWideningFreezesRolesWithoutKickoffRewrite
--- PASS: TestOwnerWideningFreezesRolesWithoutKickoffRewrite (0.47s)
=== RUN   TestSuccessionSettlesWholeBatchAndRetainsFindings
--- PASS: TestSuccessionSettlesWholeBatchAndRetainsFindings (0.27s)
=== RUN   TestDraftArchiveReplayPreservesNewCanonical
--- PASS: TestDraftArchiveReplayPreservesNewCanonical (0.02s)
FAIL
FAIL	parley-deck-cli/internal/membership	27.229s
FAIL
```

</details>

**AC-3.** All ten commands from FINAL.md exited 0 with empty output.

```sh
set -e
git diff --exit-code origin/main -- internal/consensus/consensus_gate_regression_test.go parley-deck/COOPERATION.md
for slug in integrate-parley-bidding-addon loop-engineering-research meta-protocol-change-devx-speed parley-design-skills protocol-restructure-appendices readme-skill-catalogue skills-cli-install-path sync-skill-protocol-fallback track-aware-driver; do
  git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"
done
```

**Full app package.** The command ran all 455 top-level tests. It reported 369 passes, 85 failures, and one optional skip.
The sandbox refused writes to the Darwin budget-lock cache. Tests that need the resulting evidence files also reported missing files.
`PRIMARY` Pull request run `49057325362` passed the full suite, including `internal/app`, on macOS and Ubuntu.

```sh
go test -v ./internal/app -count=1 -p 2 -timeout 45m
```

```text
    budget_action_test.go:25: open /Users/tomasfecko/Library/Caches/parley/budget-locks/.lock-identity-2126802753: operation not permitted
    driver_checks_test.go:88: structured pass should return true: contract: evidence-write failure (publication guard): evidence publication guard: open /Users/tomasfecko/Library/Caches/parley/budget-locks/.lock-identity-634273448: operation not permitted
FAIL	parley-deck-cli/internal/app	194.466s
```

The full suite exited 1. A separate baseline run repeated the 85 failing tests.
A Go overlay selected both original production files from `aa6c074`.
The baseline run also exited 1. The sets of failed test names matched exactly.

```text
FAIL	parley-deck-cli/internal/app	23.040s
```

### Deviations from agreed fixes

Codex-1 applied F-12 as signed. The fix changes none of the six design decisions under Deviations from FINAL.md.
`PRIMARY` Pull request run `49057325362` passed AC-4 on the reviewed tree. AC-5 requires the release and the two backfill commits.

## Commit handoff

`PRIMARY` The facilitator recorded `85cb8df`, `373b147`, `79afb71` in the order below on `excluded-known-signer`.

1. `[codex-1] excluded-known-signer: preserve child entries when Git paths change type`
   - `internal/protocol/manual_membership.go`
   - `internal/consensus/manual_membership_test.go`
2. `[codex-1] excluded-known-signer: prepare release 1.58.0 (version, changelog, documentation)`
   - `VERSION`
   - `internal/app/version.go`
   - `CHANGELOG.md`
   - `docs/quota-membership.md`
3. `[codex-1] excluded-known-signer: IMPLEMENTATION.md fix-up cycle 2 — ready for re-review`
   - `parley-deck/ideas/excluded-known-signer/IMPLEMENTATION.md`

### Commit handoff, skill repository

The skill branch starts at `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`.
`PRIMARY` The facilitator recorded `c9b6ebbe0031b34966fadcff8ac70e2565acfbab` on the skill branch `excluded-known-signer`.
`PRIMARY` The skill push passed the Tests workflow.

```text
run 49057324290 event=push headSha=c9b6ebbe0031b34966fadcff8ac70e2565acfbab status=completed conclusion=success
```

1. `[codex-1] excluded-known-signer: prepare version 2.23.0 for CLI 1.58.0 and regenerate the manifests`
   - `package.json`
   - `package-lock.json`
   - `skills/parley-deck/references/compatibility.json`
   - `CHANGELOG.md`
   - `README.md`
   - `skills/parley-deck/parley-addon.json`

## Completion record

`PRIMARY` Hermes-1 completed 3 review rounds.
`PRIMARY` Codex-1 completed 2 fix-up cycles.
`PRIMARY` Cycle 3 reviewed `fdc653ea8c7c6607c6d749084a35d2877656e2b2`.
`PRIMARY` The last CLI code commit it covers is `373b147926473f2f1c315217c72a29d8a2b67c55`.
`PRIMARY` The closing signoffs in `review/consensus.md` are codex-1 (`✅ ACCEPT`) and hermes-1 (`✅ ACCEPT`).
`PRIMARY` The review consensus is `ready` with 0 agreed fixes.

| Round | Reviewed commit | New findings | Verdict | Agreed fixes |
| --- | --- | --- | --- | --- |
| `PRIMARY` 1 | `e40bb0b75941723ae58a746d14e6a4749a85b3d9` | 11 (2 CRITICAL, 5 MAJOR, 3 MINOR, 1 NIT) | Request changes | 12, including the permanent-departure rule from the size review |
| `PRIMARY` 2 | `de8a789e45bd5fe3369138a1ffa72f2679a461d3` | 1 CRITICAL (F-12) | Request changes | 1 |
| `PRIMARY` 3 | `fdc653ea8c7c6607c6d749084a35d2877656e2b2` | 0 | Approve | 0 |

### Recorded commits

`PRIMARY` The facilitator's `completion-evidence.txt` lists the following CLI and skill commits.

**Initial implementation**

`PRIMARY` The CLI code commits follow in order.
`PRIMARY` The initial execution record is `3962b43`.
`PRIMARY` The skill log lists no commit for this phase.

```text
741e8d3 [codex-1] excluded-known-signer: share the signoff parser and check archive boundaries
e60f3d3 [codex-1] excluded-known-signer: start the strict manual record decoder
f7a60e5 [codex-1] excluded-known-signer: verify manual membership and filed votes against Git history
124a1ca [codex-1] excluded-known-signer: enforce recorded membership before consensus and quota writes
8a6824a [codex-1] excluded-known-signer: check full Git history on macOS and Ubuntu
```

**Fix-up cycle 1**

`PRIMARY` The CLI code commits follow in order.
`PRIMARY` The execution record is `dacfdbe`.
`PRIMARY` The skill log lists no commit for this cycle.

```text
0a12ae7 [codex-1] excluded-known-signer: validate recorded membership and preserve filed decisions
643d211 [codex-1] excluded-known-signer: reuse workspace membership in status and run planning
```

**Fix-up cycle 2**

`PRIMARY` The CLI commits cover F-12 and release preparation.
`PRIMARY` The execution record is `79afb71`.

```text
85cb8df [codex-1] excluded-known-signer: preserve child entries when Git paths change type
373b147 [codex-1] excluded-known-signer: prepare release 1.58.0 (version, changelog, documentation)
```

`PRIMARY` The skill repository records one companion package commit.

```text
c9b6ebbe0031b34966fadcff8ac70e2565acfbab [codex-1] excluded-known-signer: prepare version 2.23.0 for CLI 1.58.0 and regenerate the manifests
```
