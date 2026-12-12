---
agent: codex-1
idea: excluded-known-signer
round: 1
date: 2026-12-12
---

## Summary

PRIMARY: Without quota history, the normal `QuotaMembers` path returns `fallback, fallback, nil` (`internal/protocol/quota.go:149-165`).
DERIVED: Recognize former signers through an immutable record of an owner-confirmed membership change.
DERIVED: For the add-on, the design consensus should read `partial`, with only claude-1 missing.
DERIVED: The review consensus should read `ready`.

## Proposed approach

**A. Record the manual change. Recommended.**

1. Start with the accepted participant list after readiness. For a retrospective import, locate the same idea’s original prompt in accepted history. Check it against the prompt and signed artifacts at design close. Account for each intervening membership change.
2. Store one immutable record per change, for example `membership-history/000001.json`. Include the idea, track, revision, previous record digest, and ordered before and after lists. Bind the source paths and bytes to their digests.
3. Bind a separate owner decision to the exact transition. Use the existing decision if it establishes both lists. Otherwise obtain an attributable confirmation of those lists. Reject an option without its recorded selection.
4. Require the previous current list to equal the next before list. Form the known set from the union of the verified lists. Read current members from the unique `participants:` field in the prompt. Require exact agreement with the last approved list. Apply the existing track rule to current members to get required signers.
5. Reject gaps, duplicate keys or IDs, conflicting lists, wrong ideas, and missing evidence. Return a membership error before signoff or close. Name the failed check. Publish records exclusively on an explicit import. Accept an identical retry. Keep status read-only.

PRIMARY: Quota kickoff distinguishes actual participants from proposed candidates (`internal/quota/record.go:17-19`).
PRIMARY: Existing history starts with actual participants and accumulates each validated after list (`internal/quota/history.go:150-156,176-189`).

**Closed consensus without a manual transition.** Check membership and track against the prompt at accepted closure, or a portable verified copy of those fields. Locate closure through the filed final decision and signed artifact, independently of live `status:`. Require an unambiguous close on the accepted lineage. Preserve the ordinary result when the fields agree. Refuse an unexplained difference or missing proof. Never initialize a historical snapshot from today's prompt.

DERIVED: If A signed and B was also required, a prompt edit to `[A]` would fail the closure check.
DERIVED: Adding C to a marker, a round, or a signoff would supply no membership record for C.

**Quota history and callers.** Keep the existing path whenever quota kickoff exists, including kickoff with zero revisions. Propagate its errors and pending states. Use the new reader only after the quota check establishes absence. Distinguish an absent manual history from a missing file inside a declared history.

PRIMARY: `findIdea` installs current members, and `Status` passes known members to the validator (`internal/consensus/consensus.go:125-136,556-563`).
PRIMARY: `AppendSignoff` rejects an author outside current membership (`internal/consensus/consensus.go:279-281,301-307`).
PRIMARY: Driver draft selection and implementation dispatch take current members (`internal/app/driver_consensus.go:55-68,110-120`, `internal/app/quota_consumers.go:16-28`).
PRIMARY: Design and deliberation review require all current members, and other reviews use the reviewer calculation (`internal/consensus/consensus.go:161-169,855-872`).
PRIMARY: The validator applies an unresolved BLOCK from any known signer before it checks missing votes (`internal/consensus/consensus.go:672-721`).
DERIVED: Preserve historical reservations, vetoes, findings, and disputes. Grant former members no new append or withdrawal rights.

**B. Reconstruct membership from authors and markers. Reject.**

PRIMARY: At `bef2f57`, opencode-1 appears under `excluded:` and `roles:` but has no seat in `participants:` (`protocol-generation-bias/00-prompt.md:6-14`).
DERIVED: A union with these fields would admit opencode-1.
DERIVED: A union with signoff authors would let a signature establish its own eligibility.
PRIMARY: The protocol says “Never derive membership by subtraction of `excluded:` markers.” (`parley-deck/COOPERATION.md:482-483`).

**Add-on record on `addons-ste100`**

PRIMARY: At `80b4dec`, both `addon-skills-ste100-alignment/00-prompt.md:7` and `FINAL.md:6` record `[codex-1, hermes-1]`.
PRIMARY: The design consensus has blob ID `25a2a9a8caf60316c79c3805d72e1c53caea0eae` at both `80b4dec` and `7231049` (`git rev-parse <commit>:parley-deck/ideas/addon-skills-ste100-alignment/consensus.md`).
PRIMARY: At `4425038`, `00-prompt.md:7` lists `[hermes-1, claude-1]`, and `organizer-notes.md:97-116` records the owner’s selection and its effect.
PRIMARY: Hermes-1 and codex-1 signed the design, and hermes-1 and claude-1 signed the review (`7231049`, `consensus.md:495-502`, `review/consensus.md:129-136`).
DERIVED: Import one transition on that branch. Bind the old and new prompt revisions and the ruling. Preserve the prompt and both signed files.
DERIVED: The known set is `{codex-1, hermes-1, claude-1}`, and both files require `[hermes-1, claude-1]`.
DERIVED: Codex-1’s ACCEPT cannot supply claude-1’s missing design signoff.

**Seven closed ideas.** Apply ordinary validation to their filed signoffs. Ignore all marker shapes as sources of membership.

PRIMARY: `git grep -l '^excluded:' bef2f57 -- ':(glob)parley-deck/ideas/*/00-prompt.md'` returns seven prompts, each with `status: final`.
PRIMARY: I obtained these results with `parley consensus status --dir . [--review] <idea>` on Parley 1.57.0.

| Idea at `bef2f57` | Design | Review |
|---|---|---|
| PRIMARY: meta-protocol-change-driver-unstall | ready | ready |
| PRIMARY: meta-protocol-change-participant-dropout-review-gate-timing | ready | ready |
| PRIMARY: meta-protocol-change-participant-dropout | ready | ready |
| PRIMARY: meta-protocol-change-participants-optional | partial | no file |
| PRIMARY: meta-protocol-change-quota-auto-exclude | ready | ready |
| PRIMARY: meta-protocol-change-ste100-output-format | ready | ready |
| PRIMARY: protocol-generation-bias | reserved | reserved |

**Files and tests.** Add `internal/protocol/manual_membership.go` for the history reader and closure check. Call it from `internal/protocol/quota.go`. Reuse strict decoding and exclusive writes from `internal/quota/history.go:193-216,251-259`. Add the add-on transition separately on its own branch.

Add the following cases in `internal/protocol/manual_membership_test.go` and `internal/consensus/manual_membership_test.go`.

- Check both add-on triages, both required lists, the exact missing signer, and zero errors through `Status`.
- Try an append by the former member. Check signed bytes before and after. Test historical BLOCK, reservation, duplicate signoff, and unknown signer.
- Change only a marker, the participant list, the track, or the prompt status. Test both a worktree edit and a committed edit. Reject a shorter quorum and an unauthorized extra member.
- Reject duplicate fields, a wrong-idea ruling, and a missing revision. Test a shallow checkout with a verified portable record and with missing evidence.
- Check all seven legacy results and an ordinary open manual idea. Exercise quota kickoff with zero revisions and with a later exclusion. Run existing tests for pending projection, retained veto, and closed revision.

PRIMARY: Relevant tests start at `internal/consensus/quota_test.go:54,87,120,138` and `internal/membership/revision_test.go:197`.
PRIMARY: The corpus test skips status errors at `internal/consensus/consensus_gate_regression_test.go:98-104`.
DERIVED: Require all 89 design reads to succeed on the repaired add-on branch. Check that the same nine ideas remain malformed. Preserve the existing corpus test and its limit.

**Protocol impact**

DERIVED: The proposed evidence format implements the existing membership rule and needs no change to `COOPERATION.md` (lines 482-483, 803, 811, 942-949).
DERIVED: A compulsory new file for every hand-run idea would require the separate §7 core process.

## Existing alternatives

PRIMARY: `manualQuotaRevision` takes prior history and rejects a closed idea with “closed idea membership is frozen” (`internal/protocol/quota_manual.go:18-35`).
PRIMARY: `membership.Revise` requires a kickoff and a matching run manifest (`internal/membership/revision.go:81-101`).
DERIVED: Retrofitting automatic quota records would require facts about a run that never occurred.
PRIMARY: `quota.ValidateAuthority` checks committed bytes, idea, attribution, and a verbatim quote from a `user-to-` inbox record (`internal/quota/authority.go:39-62,91-110`).
DERIVED: Reuse that binding when an owner answer has the required form.
DERIVED: The add-on’s `organizer-notes.md` does not meet the `user-to-` path check (`internal/quota/authority.go:39-43`).
PRIMARY: The frozen `protocol-overlay-local-extension/FINAL.md:6-7` lists opencode-1 as absent, although `00-prompt.md:5` includes it at `bef2f57`.
DERIVED: Using only FINAL would silently remove a required member.
DERIVED: Freezing the add-on quorum at design close would omit its new required signer.

## Concerns / open questions

DERIVED: A closed copy with only `[A]` cannot distinguish an original quorum of one from an edit that deleted B. Give quorum integrity priority if all independent evidence is lost. Return a missing-proof error in that case. Use ordinary membership for unaffected open manual ideas.

PRIMARY: At `bef2f57`, current membership and track matched the prompt at first FINAL publication for all 86 ideas with both files (`git log --diff-filter=A --format=%H bef2f57 -- <FINAL-path>`, `git show <commit>:<prompt-path>`).
DERIVED: These commits are candidates for an archive snapshot. Require independent close evidence for scaffolds and ambiguous publications.

PRIMARY: `sh parley-deck/ideas/excluded-known-signer/source-context/repro.sh ../addons-ste100 parley` reported design/review pairs `malformed/ready`, `partial/partial`, and `ready/malformed`, in script order.
PRIMARY: The first pair included `line 500: unknown participant codex-1` (same command).
PRIMARY: My `parley consensus status --dir <root> --json <slug>` sweep found nine malformed files among 88 here, and ten among 89 on `addons-ste100`.
PRIMARY: Both sweeps returned zero read errors with the same command.
PRIMARY: Jobs `150676707035` and `150676707312` reported “deck consensus corpus malformed count 10 exceeds the pre-idea base count 9” (`gh run view 48988279509 --repo feci/parley-deck-cli --job <id> --log-failed`).
PRIMARY: `git ls-tree -d --name-only bef2f57:parley-deck/ideas | wc -l` returned `110`.
PRIMARY: `ls -d parley-deck/ideas/*/ | wc -l` returned `111` in this worktree.
PRIMARY: `git ls-tree -r --name-only bef2f57 -- parley-deck/ideas` contained no quota kickoff or quota history paths.

## Risks

DERIVED: An invented decision can have a valid digest. Verify both the source decision and the exact transition at import.
DERIVED: A shallow checkout can lack the close commit. Ship verified closure snapshots with archives that lack ancestry. Use the same portable evidence in CI. Never let a status error stand in for a validated file.
PRIMARY: The add-on has an archived veto at `7231049:review/consensus-cycle-05-blocked.md:90-93` and a separate ruling on that defect at `organizer-notes.md:41-51`.
DERIVED: Keep that disposition separate from the membership decision. Require independent evidence before treating a veto as resolved.

PRIMARY: The Phase 1 packet returned `context_mode: full` with no fallback reason.
PRIMARY: Both `source_sha256` and `packet_sha256` were `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15` (`parley protocol packet --dir . --phase 1 --track deliberation --idea excluded-known-signer --json`).
