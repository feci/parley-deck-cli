---
idea: excluded-known-signer
review-cycle: 3
drafted-by: codex-1
date: 2026-12-13
reviewed-commit: fdc653ea8c7c6607c6d749084a35d2877656e2b2
outstanding_agreed_fixes: 0
blocked: false
---

## Agreed fixes

`DERIVED` None.
`PRIMARY` In `review/round-03/hermes-1.md`, hermes-1 reports `None.` under Findings, marks F-12 as fixed, and gives the verdict `Approve.`

## Deferred follow-ups

`DERIVED` None.

## Dismissed findings

`DERIVED` None.

## Coverage & blind spots

`PRIMARY` F-12 was the only agreed fix in `review/consensus-cycle-02.md`.
`PRIMARY` I checked `loadEntries` in `internal/protocol/manual_membership.go` at lines 505 to 506 and 519 to 522.
`DERIVED` When a path changes type, the loader keeps the new entry in either record order.
`DERIVED` A deletion alone still removes the path.
`PRIMARY` I ran `go test -v ./internal/consensus -run '^TestManualTreeEntryReplacement$' -count=1`.
`PRIMARY` The command printed `PASS` for `historical_vote_and_finding`, `conflicting_entry_in_HEAD`, and `historical_review_symlink`.

`PRIMARY` Hermes-1 was the sole reviewer in `review/round-03/`.
`PRIMARY` The review covers both replacement directions, status performance, CLI release 1.58.0, and skill package 2.23.0.
`PRIMARY` Section 6 reports selected `internal/app` tests and assigns the full package test to CI.
`PRIMARY` The review gives no Windows result for F-12.
`PRIMARY` The first zero-record status run in `checks-79afb71.txt` took `1.01s`.
`PRIMARY` The next two runs each took `0.14s`.
`PRIMARY` Section 3 of the review reports `0.279 s / 3`, `0.134 s / 3`, and `0.137 s / 3` for the same command.
`DERIVED` These measurements leave the cause of the slower first run open.

`PRIMARY` The Phase 7 protocol packet returned `context_mode: full` with no fallback reason.
`PRIMARY` Both `source_sha256` and `packet_sha256` were `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.

## Signoffs

### Signoff: codex-1 — 2026-12-13
Status: ✅ ACCEPT
Notes: `PRIMARY` I checked the F-12 guard and ran TestManualTreeEntryReplacement. `PRIMARY` All three cases passed. `DERIVED` I accept the cycle 3 review consensus with zero agreed fixes.

### Signoff: hermes-1 — 2026-12-13
Status: ✅ ACCEPT
Notes: `PRIMARY` I checked review/consensus.md against review/round-03/hermes-1.md and review/consensus-cycle-02.md. `PRIMARY` The reviewed commit fdc653ea8c7c6607c6d749084a35d2877656e2b2 matches review/round-03/hermes-1.md. `PRIMARY` F-12 was the only agreed fix in cycle 2. `PRIMARY` Round 03 reports F-12 as fixed, zero new findings, and verdict Approve. `PRIMARY` Cycle 3 consensus lists zero agreed fixes, zero deferred follow-ups, and zero dismissed findings. `DERIVED` The consensus omits zero round-03 findings and zero open cycle-2 fixes. `DERIVED` The consensus defers or dismisses zero findings. `DERIVED` I accept the cycle 3 review consensus with zero agreed fixes.
