---
idea: excluded-known-signer
review-cycle: 2
drafted-by: codex-1
date: 2026-12-13
reviewed-commit: de8a789e45bd5fe3369138a1ffa72f2679a461d3
outstanding_agreed_fixes: 1
blocked: false
---

## Agreed fixes

- `DERIVED` **F-12 [CRITICAL] Preserve the child tree entry when a path changes type.** From `review/round-02/hermes-1.md`, F-12.

  `PRIMARY` I compared two Git trees with a path named `guide`.
  `PRIMARY` In the child tree, `git ls-tree` gave mode `100644`.
  `PRIMARY` For that path, `git diff-tree -r -t --raw --no-abbrev --no-renames -z` gave `100644 A` before `000000 D`.
  `PRIMARY` In the reverse comparison, the same command gave `000000 D` before `040000 A`.
  `PRIMARY` At the reviewed commit, `internal/protocol/manual_membership.go:504` assigns `changes[commit][p] = manualEntry{fields[1], fields[3]}` for each record.
  `PRIMARY` Lines 516 and 517 delete the path when the stored mode is `000000`.
  `DERIVED` The reconstructed tree can therefore omit a committed file.
  `DERIVED` This can hide a veto or a critical finding when its author leaves.

  `DERIVED` Apply the guard proposed by hermes-1 in `loadEntries`.
  `DERIVED` Store the mode and object ID when `fields[1] != "000000" || changes[commit][p].mode == ""`.
  `DERIVED` This rule preserves the new entry in either record order.
  `DERIVED` A deletion alone still removes the path.

  `DERIVED` Add regression cases to `internal/consensus/manual_membership_test.go`. Check each replacement case from F-12.

  1. `DERIVED` Require `TriageMalformed` and `missing historical signoff for c` for the lost historical signoff. Require both retained obligations, the veto and the critical finding.
  2. `DERIVED` Require `conflicting membership stores: both quota history and membership-history.json exist` when the conflicting entry exists only in `HEAD`.
  3. `DERIVED` Require an invalid-evidence error with the historical `review` path when its replacement is a symlink.

  `DERIVED` The third assertion extends the proposed tests to cover the symlink impact in F-12. Verify each regression fails before the fix and passes afterward.

## Deferred follow-ups

`DERIVED` None.

## Dismissed findings

`DERIVED` None.

## Coverage & blind spots

`PRIMARY` Hermes-1 was the sole reviewer.
`PRIMARY` Section 1 of `review/round-02/hermes-1.md` marks all 12 cycle-1 fixes as fixed.
`PRIMARY` The verdict is `Request changes.`
`PRIMARY` F-12 is the only finding in round 02.
`PRIMARY` I checked the Git record order and read the loader at the reviewed commit.
`PRIMARY` Hermes-1 ran the end-to-end status checks.
`PRIMARY` Section 4 reports results from the proposed guard for the retained obligations and the mixed stores.
`PRIMARY` Section 4 gives no corresponding result for the symlink.
`PRIMARY` In `organizer-notes.md`, the facilitator records `success` for macOS and Ubuntu in CI run `49052669472` at `de8a789`, including `internal/app`.
`PRIMARY` The facilitator reports a Windows failure on the branch and on `main`.
`PRIMARY` The round 02 review gives no Windows-specific result for F-12.

`PRIMARY` The Phase 7 protocol packet returned `context_mode: full` with no fallback reason.
`PRIMARY` Both `source_sha256` and `packet_sha256` were `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.

## Signoffs

### Signoff: codex-1 — 2026-12-13
Status: ✅ ACCEPT
Notes: `DERIVED` I accept F-12 and the regression checks for retained obligations, conflicting membership stores, and historical symlink evidence.

### Signoff: hermes-1 — 2026-12-13
Status: ✅ ACCEPT
Notes: `PRIMARY` Checked `review/consensus.md` against `review/round-02/hermes-1.md`. `DERIVED` All 12 cycle-1 fixes are already confirmed fixed in round 02. `DERIVED` F-12 is the sole round-02 finding and appears under `## Agreed fixes`; none is deferred or dismissed. `DERIVED` The agreed guard in `loadEntries` matches my proposed fix. `DERIVED` The three regression cases cover retained obligations, conflicting membership stores in `HEAD`, and historical symlink replacement at `review`. `DERIVED` Fix-up proceeds in Phase 8; re-review checks the fix, tests, and CI.
