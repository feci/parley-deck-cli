---
idea: excluded-known-signer
status: blocked
implementer: codex-1
started: 2026-12-12
branch: .#excluded-known-signer
head-commit: 0d9b293eb5b471b8b1b3dc0d82db68e6560b804e
design-pr: n/a
implementation-pr: n/a
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Summary of work

Codex-1 shared the signoff parser and started the strict record decoder. Codex-1 drafted consensus version 3 and implements it. Hermes-1 owns the independent review.

## Implementation plan / checklist

- [x] Share the signoff parser. Check the CLI archive boundary with LF, CRLF, and an absent final newline.
- [ ] Decode the record. Check the relay, Git history, transitions, admissions, and review evidence.
- [ ] Connect quota, workspace, and mutation readers. Check mixed stores, canonical paths, and legacy behavior.
- [ ] Check votes, archives, and dispositions on pinned trees. Check quorum and append failures on complete files.
- [ ] Set the CI checkout depth. Add the section 10 Git fixtures and corpus tests.
- [ ] Build and test each changed package after each step. Record AC-1 through AC-3. Record the CI and release gates.

## Deviations from FINAL.md

Codex-1 stopped before the obligation code. Sections 6 and 7 cannot represent two rulings for distinct filings with identical ID inputs.
The open [owner decision](../../inbox/codex-1-to-user_excluded-known-signer_veto-identity.md) gives the evidence and two options.

## Notes for reviewers

Use section 10 of FINAL.md as the test inventory. Check the first filing of each decision and the roster at that commit.
Resume with the strict decoder and Git replay after the owner resolves the veto ID conflict. The decoder has no production callers yet.

## Progress

- 2026-12-12 23:00Z. Recorded the plan and the three decisions before source edits.
- 2026-12-12 23:04Z. Shared the parser. The protocol and consensus tests passed.
- 2026-12-12 23:08Z. Started the record decoder. Two distinct filings produced the same disposition ID.
- 2026-12-12 23:13Z. Stopped implementation. The owner decision blocks the remaining items.

## Decision Log

Decisions by codex-1 on 2026-12-12 UTC:

1. Item 8. Keep historical vote checks on each signed FINAL. Use the collapsed target only for a recorded fast idea without design consensus. Require a signoff section. Finalize can validate an existing FINAL in place with the existing content checks.
2. Item 9. Resolve first filings on the accepted lineage. Use the cited snapshot to check the blob. An unchanged blob at a later commit can prove the content. The original filing supplies its date and roster.
3. Item 10. Track pre-existing archives separately from active decisions at departure. Preserve their complete normalized bytes at their paths. The original review tree already contains the five archives.

## Surprises & Discoveries

The facilitator added a release approval record at 0d9b293 during the initial read. This Phase 5 task ends before publication.

## Validation evidence

All Go commands used `GOCACHE=$PWD/.gocache`, `GOMAXPROCS=2`, and `GOFLAGS=-p=2`. Each command ran on its own.

**AC-1.** The following command exited 0 with empty output on the partial implementation.

```bash
go build ./... && go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/...
```

**AC-2.** The targeted test command exited 1. Protocol, consensus, and quota passed. The Darwin native crash test could not prove process death.
The Darwin probe reads `kern.boottime`. The sandbox refused that read. The facilitator can verify the native test outside this sandbox.
The section 10 test inventory also remains open. See the command output below.

```bash
go test -v ./internal/protocol ./internal/consensus ./internal/quota ./internal/membership -count=1 -p 2
```

The host probes for `vm.swapusage` and `kern.boottime` each exited 1 with the same output.

```text
sysctl: sysctl fmt -1 1024 1: Operation not permitted
```

**AC-3.** This block exited 0 with empty output.

```bash
set -e
git diff --exit-code origin/main -- internal/consensus/consensus_gate_regression_test.go parley-deck/COOPERATION.md
for slug in integrate-parley-bidding-addon loop-engineering-research meta-protocol-change-devx-speed parley-design-skills protocol-restructure-appendices readme-skill-catalogue skills-cli-install-path sync-skill-protocol-fallback track-aware-driver; do
  git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"
done
```

**AC-4.** Pending. The CI change, completed branch, and GitHub Actions runs are required.

**AC-5.** Pending. All four checks require the release and the two backfill commits on addons-ste100.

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
--- PASS: TestActiveExecutionHistoryChainAndCorruption (0.05s)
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
--- PASS: TestInitWorkspaceAndStatus (0.00s)
=== RUN   TestInitWorkspaceWritesConsumerVersionMeta
--- PASS: TestInitWorkspaceWritesConsumerVersionMeta (0.01s)
=== RUN   TestCreateIdeaWithExclusionsRecordsExcluded
--- PASS: TestCreateIdeaWithExclusionsRecordsExcluded (0.01s)
=== RUN   TestCreateIdeaNoExclusionsOmitsExcludedLine
--- PASS: TestCreateIdeaNoExclusionsOmitsExcludedLine (0.01s)
=== RUN   TestTimestampedSlugShortensLongTask
--- PASS: TestTimestampedSlugShortensLongTask (0.00s)
=== RUN   TestTimestampedSlugFallsBackForEmptyTask
--- PASS: TestTimestampedSlugFallsBackForEmptyTask (0.00s)
=== RUN   TestInitWorkspaceWithTransportSeedsTransport
--- PASS: TestInitWorkspaceWithTransportSeedsTransport (0.03s)
PASS
ok  	parley-deck-cli/internal/protocol	0.501s
=== RUN   TestQuotaCycle3PendingDeclineDoesNotGrantMembership
--- PASS: TestQuotaCycle3PendingDeclineDoesNotGrantMembership (0.06s)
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
--- PASS: TestQuotaCycle3PendingDeclineBoundaries (0.31s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/accept (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/reserve (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/ordinary-block (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/quoted-note (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/mentioned-note (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/missing-counter (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/literal-status (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/outsider (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/review (0.03s)
    --- PASS: TestQuotaCycle3PendingDeclineBoundaries/policy-on (0.04s)
=== RUN   TestProtocolPhaseThreeTemplateConsensusReady
--- PASS: TestProtocolPhaseThreeTemplateConsensusReady (0.00s)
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
--- PASS: TestLiveDeckConsensusCorpusMalformedNotAboveBase (0.53s)
=== RUN   TestDraftAndAppendSignoffTriage
--- PASS: TestDraftAndAppendSignoffTriage (0.01s)
=== RUN   TestMalformedSignoffs
--- PASS: TestMalformedSignoffs (0.00s)
=== RUN   TestManualStatusAliasesAffectTriage
--- PASS: TestManualStatusAliasesAffectTriage (0.00s)
=== RUN   TestFinalizeCreatesFinalAndUpdatesStatus
--- PASS: TestFinalizeCreatesFinalAndUpdatesStatus (0.01s)
=== RUN   TestReservedFinalizeRequiresOpenItems
--- PASS: TestReservedFinalizeRequiresOpenItems (0.00s)
=== RUN   TestReservedFinalizeSucceedsWithOpenItems
--- PASS: TestReservedFinalizeSucceedsWithOpenItems (0.01s)
=== RUN   TestReopenBlockedConsensus
--- PASS: TestReopenBlockedConsensus (0.00s)
=== RUN   TestReviewDraftUsesReviewPath
--- PASS: TestReviewDraftUsesReviewPath (0.00s)
=== RUN   TestDraftSelectsLatestRoundNumerically
--- PASS: TestDraftSelectsLatestRoundNumerically (0.00s)
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final
=== RUN   TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all
--- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus (0.02s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/another_idea's_FINAL (0.01s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/status_is_not_final (0.01s)
    --- PASS: TestFinalizeRejectsASubstantiveFinalWithTheWrongSlugOrStatus/no_idea_slug_at_all (0.00s)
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
--- PASS: TestDropoutHistoricalBlockAndFindingsStayBinding (0.16s)
=== RUN   TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow
--- PASS: TestQuotaExcludedVetoRemainsBlockedKnownAndAppendGateNarrow (0.16s)
=== RUN   TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts
--- PASS: TestQuotaPendingBlocksSignoffAndCloseWithoutRewritingArtifacts (0.12s)
=== RUN   TestQuotaKickoffExcludedIdentityNeverKnown
--- PASS: TestQuotaKickoffExcludedIdentityNeverKnown (0.02s)
=== RUN   TestQuotaRetainedVetoOnlyOwnerRulingCanDispose
--- PASS: TestQuotaRetainedVetoOnlyOwnerRulingCanDispose (0.27s)
=== RUN   TestQuotaFixupReincludeWithdrawThenAppendSignoff
--- PASS: TestQuotaFixupReincludeWithdrawThenAppendSignoff (2.21s)
=== RUN   TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal
    quota_test.go:268: ordinary off-mode return imported without extra record; manual revision cannot authorize retained-veto withdrawal; original bytes preserved
--- PASS: TestQuotaFixupOffModeReturnCannotAuthorizeWithdrawal (0.27s)
=== RUN   TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto
--- PASS: TestQuotaFixupWithdrawalMatchesBlankLineSignoffAndNotNewVeto (1.26s)
=== RUN   TestBlankRoundArtifactDoesNotCountAsFiled
--- PASS: TestBlankRoundArtifactDoesNotCountAsFiled (0.01s)
=== RUN   TestFrontmatterOnlyArtifactDoesNotCountAsFiled
--- PASS: TestFrontmatterOnlyArtifactDoesNotCountAsFiled (0.01s)
=== RUN   TestHeadinglessArtifactDoesNotCountAsFiled
--- PASS: TestHeadinglessArtifactDoesNotCountAsFiled (0.00s)
=== RUN   TestAbsentArtifactStillReportsAsMissing
--- PASS: TestAbsentArtifactStillReportsAsMissing (0.00s)
=== RUN   TestWellFormedArtifactCounts
--- PASS: TestWellFormedArtifactCounts (0.01s)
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
--- PASS: TestFinalizeRejectsANonParticipantDrafter (0.01s)
=== RUN   TestReservationMustBeNamedInDeferredItems
--- PASS: TestReservationMustBeNamedInDeferredItems (0.00s)
=== RUN   TestConsensusDeclaringAnotherIdeaIsReported
--- PASS: TestConsensusDeclaringAnotherIdeaIsReported (0.00s)
=== RUN   TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff
--- PASS: TestStandardReviewConsensusDoesNotAwaitTheImplementersSignoff (0.01s)
=== RUN   TestReviewConsensusTemplateMatchesTheDriverSchema
--- PASS: TestReviewConsensusTemplateMatchesTheDriverSchema (0.01s)
=== RUN   TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited
--- PASS: TestTheImplementerMaySignAReviewConsensusEvenThoughItIsNotAwaited (0.02s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoReviewedCommit (0.02s)
=== RUN   TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection
--- PASS: TestManualReviewDraftRejectsAnArtifactWithNoRefutationSection (0.02s)
=== RUN   TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff
--- PASS: TestDeliberationReviewConsensusStillAwaitsTheImplementersSignoff (0.01s)
=== RUN   TestAbsentTrackReviewConsensusUsesTheStandardQuorum
--- PASS: TestAbsentTrackReviewConsensusUsesTheStandardQuorum (0.02s)
PASS
ok  	parley-deck-cli/internal/consensus	5.875s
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
--- PASS: TestQuotaBatchCommitFaultsAndTruncation (0.12s)
    --- PASS: TestQuotaBatchCommitFaultsAndTruncation/create (0.02s)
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
--- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding (0.44s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/live (0.21s)
    --- PASS: TestQuotaCycle4AuthorityWorkingCopiesOnlyGateBinding/archived (0.23s)
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote
=== RUN   TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob
--- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates (0.75s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-commit (0.17s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/blob (0.15s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/digest (0.15s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/quote (0.13s)
    --- PASS: TestQuotaCycle4AuthorityImmutableEvidenceStillGates/missing-blob (0.15s)
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-wrong-idea
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/fabricated-path
=== RUN   TestQuotaFixupAuthorityCommittedAttributionAndObjects/unquoted-content
--- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects (0.30s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/tree-not-commit (0.01s)
    --- PASS: TestQuotaFixupAuthorityCommittedAttributionAndObjects/committed-self-author (0.08s)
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
ok  	parley-deck-cli/internal/quota	1.880s
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing
=== RUN   TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/corrupt
--- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten (0.55s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/applied (0.18s)
    --- PASS: TestQuotaCycle2AppliedEditAndUnknownPendingNeverRewritten/missing (0.19s)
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
--- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay (0.83s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/dead (0.14s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-host (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/foreign-boot (0.06s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-host (0.07s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/unknown-boot (0.08s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/legacy (0.10s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-writer (0.10s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-supervisor (0.10s)
    --- PASS: TestQuotaCycle2CrashSettlementProofDurabilityAndReplay/live-group (0.10s)
=== RUN   TestQuotaCycle2NativeCrashWriter
    cycle2_test.go:213: unsettled writer for idea native-crash: 194b91a7-5aaf-4bb6-ad7f-2c267e8d072b: only proven-dead local supervisor, writer and process group may be settled; stop/verify the original host's supervisor and writer, then run parley quota recover; legacy or unknown identity requires restoration of authentic terminal evidence, never a fabricated settlement
--- FAIL: TestQuotaCycle2NativeCrashWriter (0.26s)
=== RUN   TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority
--- PASS: TestQuotaCycle2LegacyManualNoticePreservedWithoutAuthority (0.24s)
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/applied-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/before-notice
quota notice batch-6d4aa9d0fa3c8cdf02bbab0ac13be2bac4f729df075dc312258a71617530b512: publication diagnostic (non-blocking; delivery unconfirmed): checked interruption notice
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive
=== RUN   TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete
--- PASS: TestQuotaCycle3NoticeDeliveryRecovery (2.03s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-archive (0.29s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/applied-delete (0.30s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-archive (0.28s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-receipt-delete (0.28s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/before-notice (0.28s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-archive (0.28s)
    --- PASS: TestQuotaCycle3NoticeDeliveryRecovery/corrupt-receipt-delete (0.31s)
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive
=== RUN   TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/delete
--- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions (0.49s)
    --- PASS: TestQuotaCycle3HistoricalManualClarificationSurvivesInboxActions/archive (0.26s)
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
--- PASS: TestQuotaCycle4OwnerNoticeCopies (3.51s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/annotation (0.29s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/live/replacement (0.29s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/annotation (0.29s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/archived/replacement (0.27s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/annotation (0.31s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/applied/both/replacement (0.30s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/annotation (0.30s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/live/replacement (0.29s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/annotation (0.29s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/archived/replacement (0.29s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/annotation (0.30s)
    --- PASS: TestQuotaCycle4OwnerNoticeCopies/before-receipt/both/replacement (0.27s)
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/directory
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file
=== RUN   TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure
--- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic (1.52s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/symlink (0.22s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/directory (0.22s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archived-symlink (0.21s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-symlink (0.23s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/archive-dir-symlink (0.20s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/inbox-file (0.21s)
    --- PASS: TestQuotaCycle4UnsafePublicationIsDiagnostic/write-failure (0.22s)
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt
=== RUN   TestQuotaCycle4ReceiptAndHistoryStillGate/history
--- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate (0.72s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/symlink-receipt (0.19s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/directory-receipt (0.18s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/changed-receipt (0.20s)
    --- PASS: TestQuotaCycle4ReceiptAndHistoryStillGate/history (0.15s)
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice
quota notice batch-d61bf09f0770f925558ec7469411d3539e5d0bcf7e52cf00f0dd04a3a97ab9f7-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n3326201105/001/parley-deck/inbox/parley-to-user_batch-d61bf09f0770f925558ec7469411d3539e5d0bcf7e52cf00f0dd04a3a97ab9f7-manual-authority.md
quota notice batch-d61bf09f0770f925558ec7469411d3539e5d0bcf7e52cf00f0dd04a3a97ab9f7-manual-authority: publication diagnostic (non-blocking; delivery unconfirmed): unsafe quota notice destination: /var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaCycle4ManualClarificationOwnerCopiesAndReceiptunsafe-n3326201105/001/parley-deck/inbox/parley-to-user_batch-d61bf09f0770f925558ec7469411d3539e5d0bcf7e52cf00f0dd04a3a97ab9f7-manual-authority.md
=== RUN   TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt
--- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt (0.32s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-live (0.04s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/before-archive (0.05s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-live (0.07s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/after-archive (0.06s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-notice (0.04s)
    --- PASS: TestQuotaCycle4ManualClarificationOwnerCopiesAndReceipt/unsafe-receipt (0.06s)
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false
=== RUN   TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true
--- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites (0.21s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=false (0.04s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/deck/broken=true (0.03s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=false (0.03s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/ideas/broken=true (0.03s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=false (0.03s)
    --- PASS: TestQuotaCycle5AliasedScopeRefusesWithoutWrites/idea/broken=true (0.04s)
=== RUN   TestQuotaCycle5AncestorAliasSharesLease
--- PASS: TestQuotaCycle5AncestorAliasSharesLease (0.06s)
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off
=== RUN   TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only
--- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged (0.08s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/legacy (0.01s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/off (0.04s)
    --- PASS: TestQuotaCycle5AliasedOffScopeDrivingUnchanged/kickoff-only (0.03s)
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/false
=== RUN   TestQuotaCycle5ManualClarificationUnsafePath/true
--- PASS: TestQuotaCycle5ManualClarificationUnsafePath (0.14s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/false (0.06s)
    --- PASS: TestQuotaCycle5ManualClarificationUnsafePath/true (0.08s)
=== RUN   TestDropoutCrashDerivedProofNeverInventsTerminal
--- PASS: TestDropoutCrashDerivedProofNeverInventsTerminal (0.02s)
=== RUN   TestDropoutBlockingDecisionDeduplicatesAcrossRuns
--- PASS: TestDropoutBlockingDecisionDeduplicatesAcrossRuns (0.05s)
=== RUN   TestDropoutEveryReturnPathAfterDowngrade
--- PASS: TestDropoutEveryReturnPathAfterDowngrade (0.72s)
=== RUN   TestDropoutKickoffNoticeReceiptReplay
--- PASS: TestDropoutKickoffNoticeReceiptReplay (0.13s)
=== RUN   TestQuotaFixupProjectionWaitAndProcessExclusivity
    fixup_test.go:64: /private/var/folders/5c/z7k7jrsn7wj6dz706tjj1xzm0000gn/T/TestQuotaFixupProjectionWaitAndProcessExclusivity1316430568/001/.parley-runtime/membership/97d8a7cd7bf4c780ea800d122b7afb9b47791efa46db890dbc2bbcbceeb4d4a6/projection.lease: different-process refusal after bounded wait; waiter acquired after release
--- PASS: TestQuotaFixupProjectionWaitAndProcessExclusivity (2.13s)
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00
=== RUN   TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_
--- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections (0.61s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/#00 (0.31s)
    --- PASS: TestQuotaFixupCorruptReceiptRecoveryChecksAllProjections/wrong-transition_ (0.31s)
=== RUN   TestQuotaFixupReleasedContextCannotBeReused
--- PASS: TestQuotaFixupReleasedContextCannotBeReused (0.05s)
=== RUN   TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton
--- PASS: TestQuotaFixupLegacyHasNoLifetimeOrProjectionSingleton (0.00s)
=== RUN   TestQuotaTransitionReplayHistoryAndIncompletePreservation
--- PASS: TestQuotaTransitionReplayHistoryAndIncompletePreservation (0.29s)
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation
=== RUN   TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied
--- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery (0.92s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/prompt (0.20s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/manifest (0.24s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/evaluation (0.20s)
    --- PASS: TestQuotaProjectionFaultsPendingReadOnlyAndRecovery/applied (0.27s)
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin
=== RUN   TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter
--- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch (0.42s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/stub (0.10s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/designee (0.10s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/pin (0.11s)
    --- PASS: TestQuotaStubSurvivorAndProtectedRolesBlockWholeBatch/drafter (0.11s)
=== RUN   TestQuotaLifetimeLockDifferentRunAndOffScope
--- PASS: TestQuotaLifetimeLockDifferentRunAndOffScope (0.13s)
=== RUN   TestQuotaCrossProcessLease
--- PASS: TestQuotaCrossProcessLease (0.06s)
=== RUN   TestQuotaLaterRunReadsHistoryAndContradictionsBlock
--- PASS: TestQuotaLaterRunReadsHistoryAndContradictionsBlock (0.22s)
=== RUN   TestQuotaUnsettledWriterFromPriorRunBlocksRecovery
--- PASS: TestQuotaUnsettledWriterFromPriorRunBlocksRecovery (0.13s)
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity
=== RUN   TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor
--- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers (0.41s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/auto-two-reviewers (0.08s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/model-diversity (0.09s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/fast-diversity (0.08s)
    --- PASS: TestQuotaReviewDiversityAndStrictGatesOnProspectiveMembers/strict-retains-minor (0.16s)
=== RUN   TestOptionalParticipantsKeepTheSoleImplementer
--- PASS: TestOptionalParticipantsKeepTheSoleImplementer (0.16s)
=== RUN   TestOptionalParticipantsNeedV3AndProof
--- PASS: TestOptionalParticipantsNeedV3AndProof (0.13s)
=== RUN   TestOptionalParticipantsProofSurvivesPolicyOnlyRevision
--- PASS: TestOptionalParticipantsProofSurvivesPolicyOnlyRevision (0.52s)
=== RUN   TestReviewGateProspectiveCommitAndPolicyRevision
--- PASS: TestReviewGateProspectiveCommitAndPolicyRevision (0.93s)
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/#00
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/unknown
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/cli-default
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-A_
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a
=== RUN   TestReviewGateSnapshotModelsAndNoEvidence/_model-B_
--- PASS: TestReviewGateSnapshotModelsAndNoEvidence (0.74s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/#00 (0.10s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/unknown (0.10s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/cli-default (0.10s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/_model-A_ (0.11s)
    --- PASS: TestReviewGateSnapshotModelsAndNoEvidence/mOdEl-a (0.11s)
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
--- PASS: TestReviewGateProspectiveAdversarialEvidence (0.56s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/arbitrary-rule (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-agent (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/missing-attempt (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/duplicate-candidate (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/added-id (0.08s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/wrong-before (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/not-applied (0.04s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/protected (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/unknown-snapshot (0.05s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/pending (0.06s)
    --- PASS: TestReviewGateProspectiveAdversarialEvidence/corrupt (0.04s)
=== RUN   TestReviewGateKickoffAndLegacyRules
=== RUN   TestReviewGateKickoffAndLegacyRules/dropout
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1
=== RUN   TestReviewGateKickoffAndLegacyRules/test
--- PASS: TestReviewGateKickoffAndLegacyRules (0.40s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/dropout (0.07s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.named-reset-ge-60m.v1 (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.account-exhausted-no-reset.v1 (0.09s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/quota.allowance-ge-24h-no-reset.v1 (0.08s)
    --- PASS: TestReviewGateKickoffAndLegacyRules/test (0.08s)
=== RUN   TestReviewGateAbsentSnapshotCannotQualify
--- PASS: TestReviewGateAbsentSnapshotCannotQualify (0.17s)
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
--- PASS: TestReviewGateLegacyEvidenceNegatives (0.52s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/valid-boundary (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-adapter (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/wrong-provenance (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.named-reset-ge-60m.v1/reset-contradiction (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/valid-boundary (0.03s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/wrong-provenance (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.account-exhausted-no-reset.v1/reset-contradiction (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/valid-boundary (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-adapter (0.04s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/wrong-provenance (0.05s)
    --- PASS: TestReviewGateLegacyEvidenceNegatives/quota.allowance-ge-24h-no-reset.v1/reset-contradiction (0.04s)
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted
=== RUN   TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored
--- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority (1.48s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/missing (0.01s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-idea (0.10s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/wrong-quote (0.02s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/changed-hash (0.02s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/fabricated-blob (0.01s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/uncommitted (0.01s)
    --- PASS: TestQuotaFixupOwnerRevisionReturnPolicyCatchupAndAuthority/self-authored (0.06s)
=== RUN   TestQuotaFixupScopeWideningIsExplicit
--- PASS: TestQuotaFixupScopeWideningIsExplicit (0.43s)
=== RUN   TestQuotaFixupKnobOffRecordedManualChanges
--- PASS: TestQuotaFixupKnobOffRecordedManualChanges (0.21s)
=== RUN   TestQuotaFixupOffModeCatchupKeepsPreChangePath
    revision_test.go:195: off-mode catch-up: plain participants edit plus late round accepted through ordinary Before; immutable manual snapshot survives artifact cleanup
--- PASS: TestQuotaFixupOffModeCatchupKeepsPreChangePath (0.13s)
=== RUN   TestQuotaFixupClosedRevisionFrozen
--- PASS: TestQuotaFixupClosedRevisionFrozen (0.13s)
=== RUN   TestOwnerWideningFreezesRolesWithoutKickoffRewrite
--- PASS: TestOwnerWideningFreezesRolesWithoutKickoffRewrite (0.36s)
=== RUN   TestSuccessionSettlesWholeBatchAndRetainsFindings
--- PASS: TestSuccessionSettlesWholeBatchAndRetainsFindings (0.27s)
=== RUN   TestDraftArchiveReplayPreservesNewCanonical
--- PASS: TestDraftArchiveReplayPreservesNewCanonical (0.02s)
FAIL
FAIL	parley-deck-cli/internal/membership	24.834s
FAIL
```

## Outcomes & Retrospective

The parser builds. The signed record format requires an owner decision before implementation can continue.

## Commit handoff

The sandbox refused the index lock. The facilitator must record the commits.

```text
fatal: Unable to create '/Users/tomasfecko/AI_WORKSPACE/parley-deck/parley-deck-cli/.git/worktrees/excluded-known-signer/index.lock': Operation not permitted
```

- `[codex-1] excluded-known-signer: record implementation plan and reservation decisions` covers `parley-deck/ideas/excluded-known-signer/IMPLEMENTATION.md`.
- `[codex-1] excluded-known-signer: share the signoff parser and check archive boundaries` covers `internal/protocol/signoff_parse.go`, `internal/protocol/manual_membership_test.go`, and `internal/consensus/consensus.go`.
- `[codex-1] excluded-known-signer: start the strict manual record decoder` covers `internal/protocol/manual_membership.go`.
- `[codex-1] excluded-known-signer: report the duplicate veto ID conflict` covers `parley-deck/ideas/excluded-known-signer/IMPLEMENTATION.md` and `parley-deck/inbox/codex-1-to-user_excluded-known-signer_veto-identity.md`.

The ready-for-review commit requires a completed implementation.
