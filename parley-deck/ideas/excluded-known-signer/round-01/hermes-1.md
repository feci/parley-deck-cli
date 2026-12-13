---
agent: hermes-1
idea: excluded-known-signer
round: 1
date: 2026-12-12
---

## Summary

`PRIMARY` Without `quota-kickoff.json`, `protocol.QuotaMembers` returns current `participants:` as both required signers and known signers (`internal/protocol/quota.go:150-165`, `internal/consensus/consensus.go:125`).
`DERIVED` A manual idea with a mid-idea owner membership change then fails `parley consensus status` on its closed Phase 3 `consensus.md`.
`DERIVED` I recommend Design C: add an explicit manual mode to immutable `quota-kickoff.json` and `quota-history/`, plus CLI commands to record kickoff and revisions.
`DERIVED` Design C obeys all three quoted protocol rules, needs no `COOPERATION.md` edit, keeps all existing ideas intact, and closes every quorum bypass.

## Proposed approach

### Independent check of `evidence.md` and callers

`PRIMARY` I ran `sh parley-deck/ideas/excluded-known-signer/source-context/repro.sh /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100 parley`.
`PRIMARY` The binary was `parley 1.57.0` and the source commit was `7231049e6ce59f43075d3ef546450b41a925bd19`.
`PRIMARY` The output matched `source-context/evidence.md:12-67` for all three participant lists.

`PRIMARY` With `[hermes-1, claude-1]`, Phase 3 `consensus.md` reads `malformed` with `line 500: unknown participant codex-1` and `Missing signoffs: claude-1`.
`PRIMARY` With the same list, `review/consensus.md` reads `ready`.
`PRIMARY` With `[claude-1, codex-1, hermes-1]`, both files read `partial`.
`PRIMARY` With `[codex-1, hermes-1]`, Phase 3 reads `ready` and `review/consensus.md` reads `malformed` (`line 133: unknown participant claude-1`).

`PRIMARY` I ran `go test ./internal/consensus -run TestLiveDeckConsensusCorpusMalformedNotAboveBase -count=1 -p 2 -v`.
`PRIMARY` It exited 0 and printed `corpus: 88 consensus.md checked, 9 malformed (base 9)`.
`PRIMARY` I ran `ls -d parley-deck/ideas/*/ | wc -l`, `ls parley-deck/ideas/*/quota-kickoff.json`, and `ls -d parley-deck/ideas/*/quota-history`.
`PRIMARY` The live deck has 111 idea directories, 0 `quota-kickoff.json` files, and 0 `quota-history/` directories.

`PRIMARY` I scanned every `00-prompt.md` on `main` for `quota_` keys and `excluded:` lines.
`PRIMARY` Zero ideas on `main` have a `quota_` key.
`PRIMARY` Seven closed ideas (`status: final`) have an `excluded:` line.
`PRIMARY` I ran `parley consensus status` on all seven ideas.
`PRIMARY` None of the seven ideas has a signoff from an excluded agent, so zero of them are `malformed`.
`PRIMARY` `meta-protocol-change-participants-optional` reads `partial`, `protocol-generation-bias` reads `reserved`, and the other five read `ready`.

`PRIMARY` I inspected all six non-test callers of `protocol.QuotaMembers` across `internal/`:

- `internal/consensus/consensus.go:125` (`Status`) reads `known` only.
- `internal/consensus/consensus.go:558` (`findIdea`) reads `current` and sets `idea.Participants = current`.
- `internal/consensus/consensus.go:301` (`AppendSignoff`) reads `currentIDs` and `known`, and rejects any signer outside `currentIDs` (`:305-307`).
- `internal/app/driver_consensus.go:57,110` (`Draft`, `runDrafter`) and `internal/app/quota_consumers.go:17` (`quotaCurrent`) read `current` only.

`PRIMARY` I checked how a `❌ BLOCK` signoff from a non-required `known` signer changes triage in `internal/consensus/consensus.go:672-723`.
`PRIMARY` Line 696 sets `hasBlock = true` for every `StatusBlock` signoff by any `known` signer.
`PRIMARY` Lines 714 to 715 set `Triage = TriageBlocked` unless `quotaEffectiveSignoffs` (`:1206-1228`) marks that historical veto resolved.
`PRIMARY` `UnresolvedQuotaObligations` (`internal/protocol/quota_retained.go:105-128`) also forces `TriageBlocked` for any unresolved retained veto, finding, or dispute (`internal/consensus/consensus.go:138-147`).

`PRIMARY` I inspected `addon-skills-ste100-alignment` in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100`.
`PRIMARY` Its `00-prompt.md` has `status: final`, `facilitator: claude-1`, `participants: [hermes-1, claude-1]`, `implementer: claude-1`, `implementer_reassigned:`, and `excluded:`.
`PRIMARY` Its Git log shows `participants: [codex-1, hermes-1]` at commit `80b4dece` and `[hermes-1, claude-1]` at commit `4425038c`.
`PRIMARY` Its `review/consensus-cycle-05-blocked.md:90-91` holds a `❌ BLOCK` signoff by `codex-1` (`2026-12-11`).
`PRIMARY` Its `parley-deck/inbox/` has no `user-to-*` file for the owner ruling.
`PRIMARY` `.github/workflows/tests.yml:39` runs `actions/checkout@v4` with no `fetch-depth` setting, which defaults to shallow depth 1.

### Design comparison

`DERIVED` I compare three designs against quorum integrity and `parley-deck/COOPERATION.md:482-483,803,811,942`.

| Dimension | Design A: Parse `excluded:` lines | Design B: Infer from disk files | Design C (Recommended): Immutable manual history |
| --- | --- | --- | --- |
| Known signers | Current `participants:` plus `excluded:` IDs | Current `participants:` plus `round-01/*.md` or `FINAL.md` | Immutable `quota-kickoff.json` plus `quota-history/*.json` |
| Required signers | `00-prompt.md` `participants:` | `00-prompt.md` `participants:` | `h.Current`, reconciled with `00-prompt.md` `participants:` |
| Blocks kickoff-dropped outsider? | No | No | Yes |
| Blocks one-edit closed consensus rewrite? | No | No | Yes |
| Obeys §5 and §9.0 immutable history rule? | No | No | Yes |
| Preserves retained vetoes and findings? | No | No | Yes |
| Needs `COOPERATION.md` change? | Yes | Yes | No |

#### Refutation of Design A (parse `excluded:` markers)

`PRIMARY` `COOPERATION.md:942` states: "Immutable kickoff/revisions distinguish current and known membership; kickoff drops never became known signers."

`PRIMARY` `internal/consensus/quota_test.go:120-136` (`TestQuotaKickoffExcludedIdentityNeverKnown`) enforces this exact rule for kickoff-excluded agents.
`PRIMARY` `internal/quota/quota.go:2` states: "Exclusion markers are display records; they are never membership authority."

`DERIVED` Design A cannot separate a kickoff drop from a mid-idea exclusion because both write the same `excluded:` syntax.
`DERIVED` On the seven closed ideas on `main`, Design A would wrongly make kickoff-dropped agents known signers.
`DERIVED` Worse, one edit to `00-prompt.md` removes a required signer and adds an `excluded:` line with no immutable record.
`DERIVED` A strict `confirmed YYYY-MM-DD` check does not stop that attack because any editor can type that date string.

#### Refutation of Design B (infer from `round-01/*.md` or `FINAL.md`)

`DERIVED` Design B reads `round-01/<id>.md` files or `FINAL.md` `participants:` to widen `known` when no `quota-kickoff.json` exists.
`PRIMARY` `parley-deck/ideas/protocol-generation-bias/` disproves the `round-01/` heuristic directly.
`PRIMARY` In that idea, `00-prompt.md:7` excludes `opencode-1`, yet `round-01/opencode-1.md` exists from a late post-exclusion filing.

`DERIVED` Design B would wrongly make `opencode-1` a known signer even though it was never in quorum.
`DERIVED` Any writer can also create `round-01/ghost.md` or edit `FINAL.md` to mint a known signer with no owner authority.
`DERIVED` Design B still lets one edit to `00-prompt.md` remove a required signer, because no frozen kickoff binds `participants:`.
`DERIVED` `FINAL.md` also does not exist before Phase 4, so Design B fails on mid-deliberation exclusions.

### Recommended design: Design C (Immutable manual membership history)

`DERIVED` Reuse the existing immutable store (`quota-kickoff.json`, `quota-history/NNNNNN.json`, `quota-applied/<id>`) for hand-run ideas through an explicit manual mode.

#### Where known signers and required signers come from

`DERIVED` When `quota-kickoff.json` exists, `known` comes strictly from `quota.ReadHistory(ideaDir)` (`internal/quota/history.go:156,187`).
`DERIVED` `h.Known` starts with `h.Kickoff.Participants` only, so kickoff-dropped agents never enter `h.Known`.
`DERIVED` Each validated revision in `quota-history/NNNNNN.json` appends `b.Decision.After` to `h.Known` and never removes a prior member.
`DERIVED` When no `quota-kickoff.json` and no `quota-history/` exist, `QuotaMembers` keeps current behavior and returns `fallback, fallback, nil` (`internal/protocol/quota.go:161-163`).

`DERIVED` When `quota-kickoff.json` exists, `current` (required signers) is `h.Current` from `quota.ReadHistory`.
`PRIMARY` `InspectQuota` (`internal/protocol/quota.go:68-122`) reconciles `00-prompt.md` `participants:` with `h.Current`.
`PRIMARY` `consensus.Status` (`internal/consensus/consensus.go:125,135-136,558-563`) passes `h.Current` into `reviewConsensusVoters` as `required` and passes `h.Known` as `known`.
`PRIMARY` `consensus.AppendSignoff` (`internal/consensus/consensus.go:301-307`) requires the signer to belong to `h.Current`, so excluded signers cannot append new signoffs.

#### Exact manual mode rules

`PRIMARY` Today, `quota.Kickoff.Validate` (`internal/quota/record.go:65`) requires `RunID != ""`, and `membership.Revise` (`internal/membership/revision.go:96-102`) requires a `parley-deck/runs/<run>/run.json` manifest.
`PRIMARY` Today, `InspectQuota` (`internal/protocol/quota.go:94-101`) rejects `quota-kickoff.json` unless `00-prompt.md` carries `quota_auto_exclude:` and `quota_auto_exclude_scope:`.
`DERIVED` Design C adds a narrow manual mode with these exact rules:

1. Add `Manual bool` (`json:"manual,omitempty"`) to `quota.Kickoff`. Omit it on driver-run kickoffs so existing JSON bytes stay identical.
2. Require `Manual: true` kickoffs to hold `Policy == {Enabled: false, Scope: "kickoff-only", Trigger: ""}`, `RunID == "manual"`, `Transition == nil`, and `Roles == nil`. Reject `RunID == "manual"` when `Manual` is false.
3. In `InspectQuota`, allow absent `quota_auto_exclude:` and `quota_auto_exclude_scope:` in `00-prompt.md` when `h.Kickoff.Manual` is true. If either key is present, require exact match to `false` and `kickoff-only`.
4. In `InspectQuota` line 102, add `!h.Kickoff.Manual` so manual-history ideas NEVER enter the unverified `manualQuotaRevision` prompt-edit preview path.
5. Require every `quota-history/NNNNNN.json` batch on a `Manual: true` history to carry `Owner.Authority != nil` with an exact `RevisionDirective` line. Reject `ManualPrompt` on `Manual: true` histories.
6. Support shallow Git checkouts (`actions/checkout@v4`, `.github/workflows/tests.yml:39`). Bind `Authority` to `Commit`, `Blob`, and `SHA256` of `parley-deck/inbox/user-to-*.md`. When a shallow clone lacks `Commit`, verify `SHA256` against the live file in `parley-deck/inbox/` or `parley-deck/inbox/archived/`. Reject any file whose hash differs from `Authority.SHA256`.
7. Add an optional `Takeover []string` field to `RevisionDirective`. Omit it when empty. Permit a `Takeover` identity to join without `round-01/<id>.md` only under two checks. First, `Owner.Authority` must authorize that exact `Takeover` list. Second, `00-prompt.md` must carry matching `implementer_reassigned:` or `facilitator:` metadata.
8. Add two CLI subcommands under `parley quota` (`internal/app/quota_revision.go`):
   - `parley quota init --dir DIR --idea SLUG --participants ID,... [--retroactive --kickoff-commit SHA --request FILE]`: write immutable `quota-kickoff.json` (`manual: true`) with exclusive durable write. Without `--retroactive`, require `status: round-01`, no `consensus.md`, no `FINAL.md`, and `--participants` equal to `00-prompt.md` `participants:`. With `--retroactive`, require committed `Authority` plus a verified `kickoff-commit` whose `00-prompt.md` had that exact `participants:` list.
   - `parley quota revise --dir DIR --idea SLUG --manual [--backfill-closed] --request FILE`: commit `quota-history/NNNNNN.json` without a `run.json` manifest, capture retained obligations, write `quota-applied/<id>`, and reconcile `00-prompt.md` if open. With `--backfill-closed` on `status: final`, require `00-prompt.md` `participants:` to match the directive already, and write zero bytes to `00-prompt.md`.

#### Fail-closed behavior on ambiguous or incomplete records

`DERIVED` Each condition below returns a non-nil error from `InspectQuota` and `QuotaMembers`.
`DERIVED` `consensus.Status`, `AppendSignoff`, and `Finalize` then refuse and never report `ready`:

- `quota-history/` or `quota-applied/` contains entries while `quota-kickoff.json` is absent (`internal/quota/history.go:150-153`, extended to `quota-applied/`).
- Corrupt, truncated, unknown-field, or duplicate-key JSON in `quota-kickoff.json` or `quota-history/*.json` (`internal/quota/history.go:193-207`).
- A revision sequence gap or unexpected file in `quota-history/` (`internal/quota/history.go:162-171`).
- A missing, symlinked, or truncated `quota-applied/<batch-id>` receipt (`internal/protocol/quota.go:72-83,158-160`).
- `00-prompt.md` `participants:` does not match `h.Current` on a manual-history idea (`internal/protocol/quota.go:120-122`).
- Duplicate `participants:` keys in `00-prompt.md` (`internal/protocol/quota.go:53-57`).
- Missing, wrong-idea, non-`user`, unquoted, or hash-mismatched `Owner.Authority` (`internal/quota/authority.go:91-111`).
- A `Manual: true` kickoff with `Policy.Enabled == true`, non-`"manual"` `RunID`, `Trigger`, `Transition`, or `Roles`.
- A `Takeover` identity not authorized by the exact `RevisionDirective` line in `Owner.Authority.Quote`.

#### How Design C prevents all three wrong results

1. **An agent that was never a participant becomes a known signer.**
   `DERIVED` `h.Known` contains only `h.Kickoff.Participants` plus `b.Decision.After` from validated revisions.
   `DERIVED` Kickoff-excluded agents never enter `h.Kickoff.Participants`.
   `DERIVED` Retroactive kickoff initialization verifies the exact `participants:` line in the committed `kickoff-commit` snapshot of `00-prompt.md`.
   `DERIVED` Stray `excluded:` lines and stray `round-01/*.md` files add zero entries to `h.Known`.

2. **A required signer is removed.**
   `DERIVED` Once `quota-kickoff.json` exists, `InspectQuota` rejects any `00-prompt.md` whose `participants:` differs from `h.Current`.
   `DERIVED` `InspectQuota` skips `manualQuotaRevision` for `Manual: true`, so an edit to `00-prompt.md` plus an `excluded:` line cannot shrink `h.Current`.
   `DERIVED` Only a committed `from: user` inbox file with the exact `RevisionDirective` JSON can commit a new `h.Current`.

3. **One prompt edit changes a closed consensus with no record.**
   `DERIVED` On an idea with manual history, an unrecorded `00-prompt.md` edit fails closed in `InspectQuota`.
   `DERIVED` On a closed idea without history, Design C ignores `excluded:` lines, so a new `excluded:` line never widens `known`.
   `DERIVED` `parley quota init` never edits `00-prompt.md`. `parley quota revise --manual --backfill-closed` also refuses to edit `00-prompt.md`.

#### Impact on existing ideas

1. **Ideas with `quota-kickoff.json` (driver-run ideas).**
   `DERIVED` Existing kickoffs have `Manual == false`, so every driver validation, lease, manifest, recovery, and review-gate path runs unchanged.
   `PRIMARY` `membership.SingleReviewerAfterDropout` (`internal/membership/review_gate.go:92-94`) returns `false, nil` when the latest membership-changing batch has `b.Owner != nil`.
   `DERIVED` Manual owner revisions therefore never earn the automatic single-reviewer exception.

2. **The seven closed ideas on `main` with `excluded:` lines.**
   `PRIMARY` None of the seven ideas has `quota-kickoff.json` or `quota-history/`. None has a signoff from an excluded agent.
   `DERIVED` Design C returns `fallback, fallback, nil` for all seven, with zero changes to their files or triage.
   `DERIVED` `TestLiveDeckConsensusCorpusMalformedNotAboveBase` remains at `9 malformed (base 9)`.

#### Protocol impact, files to change, and tests to add

`DERIVED` Design C needs no change to `COOPERATION.md`.
`PRIMARY` `COOPERATION.md:482-483,803,811,942` already state the full membership contract.
`PRIMARY` Immutable §9.0 history supplies known signers, and current `participants:` supplies required signers.
`PRIMARY` Kickoff drops never become known signers, and exclusion markers never derive membership.
`DERIVED` Design C implements this existing contract for manual ideas, so it needs no core release and no attended protocol publication.

`DERIVED` **Files to change:**

1. `internal/quota/record.go` — add `Manual` and optional `KickoffCommit` on `Kickoff`; enforce manual invariants in `Kickoff.Validate`.
2. `internal/quota/history.go` — fail closed in `ReadHistory` on orphan `quota-applied/` entries without `quota-kickoff.json`; validate `KickoffCommit` when present.
3. `internal/quota/authority.go` — add shallow-clone fallback to exact-SHA256 committed inbox copies and add `ValidateKickoffCommit`.
4. `internal/quota/revision.go` — require committed `Authority` on `Manual: true` histories; add optional `Takeover` list to `RevisionDirective`.
5. `internal/protocol/quota.go` — allow absent `quota_auto_exclude*` prompt keys on `Manual: true` kickoffs; skip `manualQuotaRevision` when `h.Kickoff.Manual` is true.
6. `internal/protocol/quota_retained.go` — restrict `isConsensus` (`:55`) to active canonical files (`consensus.md`, `review/consensus.md`, `FINAL.md`), not archived blocked drafts.
7. `internal/membership/revision.go` — add `InitManual` and `ReviseManual` with exclusive durable writes, retained-obligation capture, receipts, and `--backfill-closed` read-only prompt verification.
8. `internal/app/quota_revision.go` — add `parley quota init` and `parley quota revise --manual [--backfill-closed]`.
9. `internal/app/quota.go` — ensure `quotaSurface` prints manual history clearly without automatic-exclusion labels.

`DERIVED` **Tests to add:**

1. `internal/quota/manual_history_test.go` — test `Manual: true` validation, `KickoffCommit`, `ManualPrompt` refusal, `Takeover` binding, and shallow-clone authority fallback.
2. `internal/protocol/quota_manual_history_test.go` — test multi-revision `(current, known)` plus refusal on drift, bad receipts, orphan `quota-applied/`, and duplicate `participants:`. Confirm no-history and driver-history ideas stay unchanged.
3. `internal/consensus/manual_history_test.go` — test the two-file `addon-skills-ste100-alignment` case, excluded `AppendSignoff` refusal, and surviving `❌ BLOCK`. Also test ignored archived blocked drafts, kickoff-excluded `malformed`, and prompt-edit refusal.
4. `internal/membership/manual_revision_test.go` — test `InitManual` and `ReviseManual` durability, idempotence, kickoff overwrite refusal, closed-prompt immutability, and `SingleReviewerAfterDropout == false`.
5. `internal/app/quota_manual_cli_test.go` — test CLI verbs `parley quota init`, `parley quota revise --manual`, `parley status`, and `parley consensus status`.

#### What `addon-skills-ste100-alignment` needs

`DERIVED` On branch `addons-ste100`, keep `00-prompt.md` (`participants: [hermes-1, claude-1]`), `consensus.md`, `FINAL.md`, and `review/consensus.md` untouched:

1. Commit `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_membership-ruling.md` (`from: user`, `idea: addon-skills-ste100-alignment`). Quote the 2026-12-12 owner ruling verbatim and include the exact `Quota revision:` JSON directive for `[hermes-1, claude-1]` with `takeover: ["claude-1"]`.
2. Run `parley quota init --dir . --idea addon-skills-ste100-alignment --retroactive --participants codex-1,hermes-1 --kickoff-commit 80b4deceb3dff24e0371c400a4534d25451ddf9b --request <init.json>` to write `quota-kickoff.json`.
3. Run `parley quota revise --dir . --idea addon-skills-ste100-alignment --manual --backfill-closed --request <rev.json>` to write `quota-history/000001.json` and `quota-applied/<batch-id>`.
4. Verify `parley consensus status --dir . addon-skills-ste100-alignment` reports zero errors (triage `partial`, not `malformed`) and `--review` reports `ready`.

## Existing alternatives

`PRIMARY` I searched `internal/quota/`, `internal/protocol/`, `internal/membership/`, `internal/consensus/`, and `internal/app/`.

| Mechanism | Shipped in toolchain vs built by hand | Locator | Status |
| --- | --- | --- | --- |
| Immutable kickoff and JSON revision chain | Already shipped (`quota-kickoff.json`, `quota-history/NNNNNN.json`, `strictDecode`, `DurableWrite`) | `internal/quota/record.go:15,129,168`, `internal/quota/history.go:20,140,193,216,318` | Constraint-forced reuse |
| Committed Git owner authority binding | Already shipped (`Authority`, `BindAuthority`, `ValidateAuthority`, `RevisionDirective`) | `internal/quota/authority.go:19-111`, `internal/quota/revision.go:22-31,115-123` | Constraint-forced reuse |
| Applied-transition receipt check | Already shipped (`quota-applied/<id>`, `ReadApplied`) | `internal/quota/receipt.go:13-33`, `internal/protocol/quota.go:72-83` | Constraint-forced reuse |
| Policy-off manual prompt import | Already shipped (`manualQuotaRevision`, `RecordManual`), but needs existing kickoff and `run.json`, blocks `status: final`, and trusts prompt text | `internal/protocol/quota_manual.go:18-86`, `internal/membership/revision.go:19-76` | Inherited; do not weaken |
| CLI owner revision verb | Already shipped (`parley quota revise`), but requires `--run` manifest and open status | `internal/app/quota_revision.go:18-95`, `internal/membership/revision.go:81-187` | Constraint-forced extension |
| Manual kickoff init and manifest-free revision | Not shipped in CLI; must be built | `internal/app/quota_revision.go`, `internal/membership/revision.go` | Constraint-forced new code |

## Concerns / open questions

### 1. Archived `review/consensus-cycle-05-blocked.md` would poison retained obligations

`PRIMARY` `internal/protocol/quota_retained.go:55` matches every markdown file whose basename contains `"consensus"`.
`PRIMARY` In `addon-skills-ste100-alignment`, `review/consensus-cycle-05-blocked.md:90-91` has `### Signoff: codex-1 - 2026-12-11` and `Status: ❌ BLOCK`.
`DERIVED` As written, `CaptureQuotaObligations` captures that superseded cycle-5 veto into `000001.json`.
`PRIMARY` `UnresolvedQuotaObligations` (`internal/protocol/quota_retained.go:105-128`) and `consensus.Status` (`internal/consensus/consensus.go:138-147`) then force `review/consensus.md` to `blocked` instead of `ready`.
`DERIVED` We must narrow `isConsensus` at `internal/protocol/quota_retained.go:55` to active `consensus.md`, `review/consensus.md`, and `FINAL.md`.

### 2. Phase 3 `consensus.md` reads `partial`, not `ready`, after mid-idea replacement

`PRIMARY` `internal/consensus/consensus.go:706-718` checks every `required` participant against `signed`.
`DERIVED` With `known = [codex-1, hermes-1, claude-1]` and `required = [hermes-1, claude-1]`, Phase 3 `consensus.md` has zero `Errors` and `Missing: [claude-1]`, so its triage is `partial`.
`PRIMARY` `00-prompt.md:72` already specifies "Phase 3 `consensus.md` is not `malformed`, the review consensus stays `ready`, and required signers stay `[hermes-1, claude-1]`."

`DERIVED` Confirm in Round 2 that `partial` is the intended, honest triage for a pre-replacement closed Phase 3 file.

### 3. Role takeover without a Phase 1 catch-up file

`PRIMARY` `internal/quota/revision.go:84-97` requires a `round-01/<id>.md` catch-up file for every new identity outside `h.Known`.
`PRIMARY` In `addon-skills-ste100-alignment`, `claude-1` took over implementation in cycle 5 and has no `round-01/claude-1.md`.
`DERIVED` Confirm in Round 2 whether the `Takeover` field in `RevisionDirective` (bound to committed `Authority` and `00-prompt.md` metadata) is the narrowest safe exit.

### 4. Corpus test skips `consensus.Status` errors

`PRIMARY` `internal/consensus/consensus_gate_regression_test.go:99-102` runs `if serr != nil { continue }`.
`DERIVED` A corrupt `quota-kickoff.json` or failed `ValidateAuthority` on a live deck idea would silently skip in that test instead of a CI failure.
`DERIVED` Confirm in Round 2 whether to add a separate live-deck test that fails on any `QuotaMembers` error without a change to `TestLiveDeckConsensusCorpusMalformedNotAboveBase`.

## Risks

1. **GitHub Actions shallow clone breaks `quota.ValidateAuthority` (HIGH).**
   `PRIMARY` `.github/workflows/tests.yml:39` uses `actions/checkout@v4` with default `fetch-depth: 1`.
   `PRIMARY` `internal/quota/authority.go:44-62` runs `git cat-file -t` and `git show <commit>:<path>` on every `ReadHistory` call.
   `DERIVED` Once a newer commit lands on `main`, a depth-1 CI checkout lacks older commit objects, so `ValidateAuthority` fails on every run.
   `DERIVED` Mitigation: when `git cat-file` misses an old commit in a shallow clone, check `SHA256` against the tracked `parley-deck/inbox/` or `parley-deck/inbox/archived/` copy. Alternatively, set `fetch-depth: 0` in CI and keep the inbox fallback for non-Git copies.

2. **Temporary non-Git copies fail Git authority checks (MEDIUM).**
   `PRIMARY` `source-context/repro.sh:7-12` copies one idea into a temporary directory with no `.git` directory.
   `DERIVED` `ValidateAuthority` fails in non-Git copies unless it can verify the exact SHA-256 of the copied `parley-deck/inbox/user-to-*.md` file or `repro.sh` copies a Git checkout.
   `DERIVED` Decide in Round 2 whether `ValidateAuthority` permits exact-SHA256 inbox fallback on shallow or non-Git trees. Keep full Git commit verification mandatory at `BindAuthority` write time.

3. **Prompt-edit bypass through `manualQuotaRevision` (HIGH if missed).**
   `PRIMARY` `internal/protocol/quota.go:102` enters `manualQuotaRevision` whenever `!h.Policy().Enabled`.
   `DERIVED` Because `Manual: true` kickoffs have `Enabled: false`, an absent `!h.Kickoff.Manual` guard at line 102 would let one prompt edit bypass owner authority.
   `DERIVED` Add the explicit `!h.Kickoff.Manual` guard and a negative test.

4. **Retroactive kickoff abuse (MEDIUM).**
   `DERIVED` An unconstrained `--retroactive` flag could invent fake historical participants.
   `DERIVED` Require both committed `Owner.Authority` and a verified `kickoff-commit` whose `00-prompt.md` matches the kickoff participant list.

5. **False retained veto from archived blocked drafts (HIGH if missed).**
   `PRIMARY` `internal/protocol/quota_retained.go:55` matches any filename that contains `"consensus"`.
   `DERIVED` Restrict line 55 to active `consensus.md`, `review/consensus.md`, and `FINAL.md`. Then archived drafts like `review/consensus-cycle-05-blocked.md` cannot block a clean closing consensus.
