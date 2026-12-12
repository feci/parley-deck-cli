---
idea: excluded-known-signer
status: final
author: hermes-1
consensus-date: 2026-12-12
participants: [codex-1, hermes-1]
---

`PRIMARY` `parley protocol packet --dir . --phase 4 --track deliberation --idea excluded-known-signer` returned `context_mode: full` with zero fallback reason.
`PRIMARY` Both `source_sha256` and `packet_sha256` equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`PRIMARY` `parley --version` returned `parley 1.57.0`.
`PRIMARY` `parley consensus status --dir . --json excluded-known-signer` returned `triage: "reserved"`. `codex-1` signed `✅ ACCEPT`, `hermes-1` signed `🟡 ACCEPT-WITH-RESERVATIONS`, and no signoff is `BLOCK`.
`DERIVED` Drafter rule (Phase 4 of `parley-deck/COOPERATION.md`): `author:` is `user`, and `00-prompt.md` names `codex-1` as implementer. The protocol prefers a different drafter, so `hermes-1` writes `FINAL.md`.
`DERIVED` Token note: `consensus.md` uses angle-bracket metavariables for an idea slug and an agent ID. This file writes `<idea-slug>` and `<agent_id>` so `protocol.ValidateFinal` accepts it. Every literal string, hash, field name, and error message stays identical to `consensus.md`.

## Final plan / specification

`DERIVED` This specification is the single source of truth for `excluded-known-signer`. It copies sections 1 to 10, section 12, the trade-offs, and the deferred items from `consensus.md`. It adds the three reserved rules of `hermes-1`. Section 11 appears under `## Observable acceptance criteria` below.

### 1. Scope, protocol impact, and release rule

- `DERIVED` Use one append-only file (`parley-deck/ideas/<idea-slug>/membership-history.json`) per hand-run idea that changes membership.
- `DERIVED` Leave `quota-kickoff.json` and `quota-history/` untouched for driver-run ideas.
  `DERIVED` Preserve all existing quota behavior, errors, pending states, and tests (`00-prompt.md:67`).
- `DERIVED` Add zero new CLI subcommands in v1.
  `DERIVED` Publish relays and `membership-history.json` through normal deck review.
  `DERIVED` Existing commands (`parley consensus status`, `parley consensus signoff`, `parley consensus finalize`, `parley status`) read and enforce the record (`internal/app/app.go:561-572`).
- `PRIMARY` `parley-deck/COOPERATION.md:482-483,803,811,942-943` already state the membership rule.
  `DERIVED` Immutable history supplies known signers, current `participants:` supplies required signers, and kickoff drops never become known signers.
  `DERIVED` `excluded:` markers never derive membership.
  `DERIVED` Make zero edits to `parley-deck/COOPERATION.md`.
- `DERIVED` **Release rule (`00-prompt.md:77`):** The owner approves a release before it starts.
  `DERIVED` A CLI release also ships the skill package (`parley-deck-skill`).
  `DERIVED` No release runs in this idea without explicit owner approval.

### 2. Record schema and field rules (`parley-deck/ideas/<idea-slug>/membership-history.json`)

`DERIVED` Store the record at the fixed idea-relative path `parley-deck/ideas/<idea-slug>/membership-history.json`.
`DERIVED` Use this exact version-1 JSON schema (`?` denotes an optional field; `[]` denotes a JSON array; `id` denotes an agent ID):

```text
History     = {version, idea, kickoff, changes: [Change], dispositions: [Disposition]}
Change      = {before: [id], after: [id], authority: Authority, prior_ruling?: Passage, admissions: [Admission]}
Authority   = {path, commit, blob, sha256, quote}
Admission   = {agent, kind, evidence: [Passage]}
Passage     = {commit, path, text}
Disposition = {id, kind, rationale, evidence: [Passage], authority?: Authority}
```

`DERIVED` Enforce these exact field rules:

1. `DERIVED` `History.version`: integer, must equal `1`.
2. `DERIVED` **Part 9. Recorded idea identity.** Require `History.idea` to equal the directory slug and committed prompt identity.
   `DERIVED` Check live prompt identity separately under section 4. An edited slug cannot change the directory that supplies the evidence.
3. `DERIVED` `History.kickoff`: full lowercase hex Git commit ID (`^(?:[a-f0-9]{40}|[a-f0-9]{64})$`, `internal/quota/authority.go:27`).
   `DERIVED` It identifies the first accepted post-readiness `00-prompt.md` commit on the idea lineage.
4. `DERIVED` `History.changes`: required non-empty JSON array of `Change` objects.
5. `DERIVED` `History.dispositions`: required JSON array of `Disposition` objects (empty `[]` is valid).
6. `DERIVED` `Change.before` and `Change.after`: required non-empty ordered arrays of unique valid agent IDs (`internal/protocol/quota_manual.go:121`: `^[A-Za-z0-9][A-Za-z0-9._-]*$`).
   `DERIVED` Reject no-op transitions where `before` equals `after` in elements and order.
7. `DERIVED` `Change.authority`: required `Authority` object.
8. `DERIVED` **Parts 2 and 7. Original decisions.** `Change.prior_ruling` is an optional `Passage`.
   `DERIVED` Require `Change.prior_ruling` for a retrospective change. Use section 3 to identify its first filing.
   `DERIVED` Permit omission for a prospective change. Use the original membership relay in that case.
   `DERIVED` For a retrospective veto use `Disposition.evidence[0]` as specified in section 7.
9. `DERIVED` `Change.admissions`: required JSON array of `Admission` objects (empty `[]` is valid when no agent joins).
10. `DERIVED` `Authority`: required fields `path`, `commit`, `blob`, `sha256`, `quote`.
    `DERIVED` `commit` and `blob` must be 40-char or 64-char lowercase hex Git object IDs.
    `DERIVED` `sha256` must be 64 lowercase hex characters.
    `DERIVED` `quote` must be non-empty after trim.
11. `DERIVED` `Admission`: required fields `agent` (valid agent ID), `kind` (`"catch-up"` or `"completed-substitution"`), and `evidence` (non-empty array of `Passage` objects).
12. `DERIVED` `Passage`: required fields `commit` (full 40-char or 64-char lowercase hex Git commit ID), `path`, and non-empty `text`.
13. `DERIVED` `Disposition`: required fields `id` (`obligation-<64 lowercase hex>`), `kind` (`"owner-ruling"`, `"resolved"`, or `"quotation"`), non-empty `rationale`, and non-empty `evidence` (`[Passage]`).
    `DERIVED` `authority` (`Authority`) is optional and is required when `kind == "owner-ruling"`.
14. `DERIVED` **Strict JSON decode:** Reuse `quota.DecodeRevisionRequest` (`internal/quota/history.go:193-211,376-400`) with a raw JSON token walker that enforces exact lowercase keys and captures key names.
    `DERIVED` Reject invalid JSON syntax, non-object root, or trailing bytes with literal `manual membership: invalid field <record>`.
    `DERIVED` Reject duplicate keys, unknown keys, wrong-case aliases (such as `"Idea"`), or missing/invalid fields with `manual membership: invalid field <exact-key>`.
15. `DERIVED` **Path safety:** Require clean, slash-normalized, deck-relative paths (`filepath.ToSlash(filepath.Clean(p)) == p`) without `..` escapes.
    `DERIVED` Require regular Git blobs (mode `100644` or `100755`, never symlink `120000`).
    `DERIVED` Restrict `Passage.path` to `parley-deck/ideas/<idea-slug>/`.
    `DERIVED` Restrict `Authority.path` to `parley-deck/inbox/user-to-<agent_id>_<idea-slug>_<topic>.md` or `parley-deck/inbox/archived/user-to-<agent_id>_<idea-slug>_<topic>.md`.
16. `DERIVED` **Frontmatter duplicate check:** Reject duplicate authority frontmatter keys in `00-prompt.md` (`idea`, `participants`, `track`, `organizer`, `facilitator`, `implementer`).
    `DERIVED` Also reject duplicate `implementer` or `drafted-by` keys in committed `IMPLEMENTATION.md` and `FINAL.md` when read for review voters.
    `DERIVED` Ignore display-only `excluded:` and `implementer_reassigned:` markers as membership authority (`COOPERATION.md:483`).
   `DERIVED` **Part 1. Role declarations.**
   `DERIVED` Read only top-level scalar `facilitator` and `organizer` declarations for recipient authority.
   `DERIVED` Inspect keys before conversion to a map. Reject duplicate or conflicting facilitator or organizer declarations with `manual membership: invalid owner authority`.
   `DERIVED` Treat an empty or malformed declaration as a refusal. Treat `roles:` as advisory.
17. `DERIVED` **Derived data only:** Derive initial roster, effective track, transition prompts (from `parentTree` and `T`), historical votes, and retained obligations from Git trees.
    `DERIVED` Store no duplicate prompt snapshots (`membership-snapshots/`) and no duplicate inventories in `membership-history.json`.

### 3. Owner relay format and verification

`DERIVED` The facilitator who received the owner's chat answer files `parley-deck/inbox/user-to-<agent_id>_<idea-slug>_<topic>.md`:

1. `DERIVED` **Frontmatter:** Require `from: user`, matching `to: <agent_id>`, `idea: <idea-slug>`, and actual filing `date: YYYY-MM-DD`.
   `DERIVED` Never backdate a retrospective relay (`round-03/codex-1.md:70`, `round-03/hermes-1.md:197`).
2. `DERIVED` **Body and attribution:** State the relay attribution (`Relayed by the owner's Claude Code session` for the first idea).
   `DERIVED` Preserve the available verbatim question, selected answer, and selected option text inside one labelled blockquote.
   `DERIVED` Never reconstruct a missing verbatim question.
   `DERIVED` For a retrospective relay, cite the earlier committed decision record.
3. `DERIVED` **Structured decision block (outside the blockquote):**
   - `DERIVED` For a membership relay, include one fenced JSON object under `## Membership decision`:
     ```text
     {"idea": "<idea-slug>", "before": ["<id>", ...], "after": ["<id>", ...], "admissions": [{"agent": "<id>", "kind": "<kind>"}]}
     ```
   - `DERIVED` For a veto relay, include one fenced JSON object under `## Veto decision`:
     ```text
     {"idea": "<idea-slug>", "id": "obligation-<hex>"}
     ```
   - `DERIVED` Never place generated JSON inside the owner's blockquote.
4. `DERIVED` **Reader verification of `Authority`:**
   - `DERIVED` Validate path, commit, blob, SHA-256, `from: user`, `idea`, and verbatim `quote` with `quota.ValidateAuthority` (`internal/quota/authority.go:39-62,91-110`).
   - `DERIVED` Enforce the stricter path pattern (`parley-deck/inbox/[archived/]user-to-<agent_id>_<idea-slug>_<topic>.md`) and verify `<agent_id>` matches frontmatter `to:`.
     `DERIVED` **Parts 1, 2 and 7. Recipient at the original ruling.**
     `DERIVED` Locate the original filing on the accepted lineage under the chronology rules below.
     `DERIVED` For a prospective change use its original relay. For a retrospective change use the original `prior_ruling` passage.
     `DERIVED` For an owner disposition use the original ruling defined in section 7.
     `DERIVED` Read the regular prompt blob at that filing. Require the exact recipient ID in both the relay basename and `to:`.
     `DERIVED` If the prompt declares a facilitator, require that ID. If the prompt also declares an organizer, require the same ID.
     `DERIVED` A declared facilitator may be outside the participant roster.
     `DERIVED` With no facilitator, require one top-level `organizer: <id>`. Require that organizer in `participants:` at that ruling.
     `DERIVED` Never infer an organizer from a lens, the author, or roster order. Reject absent, duplicate, contradictory, or invalid proof with `manual membership: invalid owner authority`.
     `DERIVED` Apply this rule only to manual records.
   - `DERIVED` Require one labelled blockquote for the selected answer and option, and match `Authority.quote` verbatim inside it.
     `DERIVED` Reject a `quote` confined to the question text or to an unselected option.
   - `DERIVED` Decode the fenced JSON block strictly with exact lowercase keys and no duplicate, unknown, or trailing data.
     `DERIVED` Match `idea` to `History.idea`. Match ordered `before` and `after` to the change.
     `DERIVED` Match relay admissions to the ordered `{agent, kind}` projection of `Change.admissions`. Verify evidence separately in section 4.
     `DERIVED` For a veto relay match `id` to `Disposition.id`.
   - `DERIVED` **Commit chronology (`<` denotes strict ancestry on the accepted idea lineage):**
     `DERIVED` Let `T` identify the roster transition commit.
     `DERIVED` Let `P` identify the commit that first publishes that `Change` or `Disposition` entry in `membership-history.json`.
     - `DERIVED` Require `Authority.commit < P` for every `Change` and every `owner-ruling` `Disposition`.
     - `DERIVED` For a prospective `Change`: require `Authority.commit < T` and `T == P`.
     - `DERIVED` For a retrospective `Change`: require `T < Authority.commit < P`, require `Change.prior_ruling`, and require `prior_ruling.commit <= T` on the accepted idea lineage.
     - `DERIVED` Reject `Authority.commit == T` or `Authority.commit == P` with `manual membership: invalid owner authority`.
     - `DERIVED` For `prior_ruling`, verify `prior_ruling.text` verbatim at `prior_ruling.commit:prior_ruling.path`.
       `DERIVED` Verify that passage quotes the same owner selection and authorizes the same membership transition.
     `DERIVED` **Part 2. First filing and reuse.**
     `DERIVED` Identify the earliest introduction of the actual decision on the accepted lineage, including committed copies and archive moves.
     `DERIVED` For a prospective change bind the original relay at that filing. For a retrospective change bind the original passage at that filing.
     `DERIVED` Compare the attributed selection, its question or recorded context, and its authorized change. A later citation preserves the first filing.

     `DERIVED` A new filename, later commit, modified wrapper, or repeated relay of an old ruling supplies no new decision.
     `DERIVED` Require distinct evidence of a separate owner decision for each change. Equal answer text can occur in two separately documented decisions.
     `DERIVED` Bind the decision to its first-filed selection and context. If the record cannot distinguish the two occasions, refuse it.

     `DERIVED` For the first change require first filing at or after kickoff.
     `DERIVED` For later changes require first filing strictly after the previous transition on the accepted lineage.

     `DERIVED` Permit equality only if a separate decision there explicitly directs this next transition from the resulting roster.
     `DERIVED` Consume each verified decision once. Reject stale or reused authority with `manual membership: invalid owner authority`.
     `DERIVED` Keep the relay chronology above. Use `Authority.commit` wherever the text uses `relay` in a commit comparison.
   - `DERIVED` A later legitimate inbox archive or deletion never invalidates a committed relay (`internal/quota/authority.go:16-18`).
   - `PRIMARY` `quota.ValidateAuthority` checks attribution and committed content, not human identity or truth of testimony (`internal/quota/authority.go:16-18`).
     `DERIVED` Independent deck review still checks that the structured JSON matches the selected owner option.

### 4. Membership reader, check order, and legacy boundary

`DERIVED` Integrate the manual reader across `internal/protocol/signoff_parse.go`, `internal/protocol/manual_membership.go`, `internal/protocol/quota.go`, `internal/protocol/quota_retained.go`, `internal/protocol/workspace.go`, `internal/membership/revision.go`, and `internal/consensus/consensus.go`:

1. `DERIVED` **Where it runs:**
   - `DERIVED` `protocol.QuotaMembers(ideaDir, fallback)` (`internal/protocol/quota.go:150-165`) returns `(current, known, err)` for `consensus.Status`, `consensus.findIdea`, `consensus.AppendSignoff`, and driver callers.
   - `DERIVED` `protocol.readIdeas(path)` (`internal/protocol/workspace.go:334-380`) batches manual-record discovery once per workspace read.
     `DERIVED` It sets `IdeaStatus.Participants = current` and surfaces manual errors into `IdeaStatus.QuotaPending`.
     `DERIVED` **Part 9. Canonical directory lookup.**
     `DERIVED` Resolve the requested recorded directory by basename before searching live prompt slugs.
     `DERIVED` Index a detected manual idea by its directory name even when its live idea field differs.
     `DERIVED` In that case set `IdeaStatus.QuotaPending` to `manual membership: prompt differs from recorded membership`. Return no participant list.
     `DERIVED` Never select that directory under its edited alias or let a legacy alias shadow it.
     `DERIVED` Direct reads and mutations for the recorded slug return the same membership error.
   - `DERIVED` `membership.RecordManual` and `membership.Revise` (`internal/membership/revision.go:17-27,81-96`) check the mixed-store gate before any quota mutation or import.
   - `DERIVED` Shared byte-level signoff parsing and `CanonicalStatus` live below package `consensus` in `internal/protocol/signoff_parse.go` (`internal/consensus/consensus.go:17`).
     `DERIVED` `consensus.parseDocument(path)` and `consensus.CanonicalStatus` wrap those shared helpers.
2. `DERIVED` **Detection and no-fallback boundary:**
   - `DERIVED` Detect `membership-history.json` in four places: working tree (regular file or symlink), Git index, `HEAD`, or accepted Git path history.
   - `DERIVED` **Rule:** Once the reader detects `membership-history.json` in any of those four places, it NEVER returns `(fallback, fallback, nil)`.
     `DERIVED` Every missing dependency, deletion, or validation error returns `(nil, nil, err)`.
   - `DERIVED` If neither `quota-kickoff.json` / `quota-history/` nor `membership-history.json` exists anywhere, preserve both legacy returns (`fallback, fallback, nil` at `internal/protocol/quota.go:152-163`).
   - `DERIVED` If only quota history exists, preserve all existing quota results, errors, and pending states unchanged.
3. `DERIVED` **Exact order of checks for a detected manual record:**
   - `DERIVED` Step 1 (Mixed store): Refuse coexistence of `membership-history.json` with `quota-kickoff.json` or `quota-history/` (even an empty directory).
   - `DERIVED` Step 2 (Git availability): Verify a Git repository, pinned `HEAD`, and all required commits, blobs, and ancestry.
     `DERIVED` Never run `git fetch` on a read.
   - `DERIVED` Step 3 (Pinned working file and append-only prefix): Verify working `membership-history.json` is a regular file byte-equal to `HEAD:<path>`.
     `DERIVED` Reject worktree edits, symlinks, worktree deletions, or committed deletions.
     `DERIVED` Walk the full path history of `membership-history.json` along the idea lineage.
     `DERIVED` Freeze `version`, `idea`, and `kickoff` at first publication.
     `DERIVED` Require every later revision to keep prior `changes` and `dispositions` as exact ordered prefixes.
     `DERIVED` **Part 8. Record-prefix comparison.** For a malformed committed revision use the strict decoder diagnostics in step 4 before comparing its entries.
     `DERIVED` Accept a byte-identical retry; reject edits, truncation, removal, or conflicting record prefixes from any merge parent (`manual membership: history changed`).
   - `DERIVED` Step 4 (Strict JSON schema and syntax): Decode with strict lowercase exact-key validation.
     `DERIVED` Return `manual membership: invalid field <record>` on syntax or trailing-byte errors.
     `DERIVED` Return `manual membership: invalid field <exact-key>` on duplicate, unknown, wrong-case, or invalid keys.
     `DERIVED` Verify field formats, unique IDs, paths, and hex digests.
   - `DERIVED` Step 5 (Prompt lineage and transitions): Initialize `current` and `known` from the ordered `kickoff` roster (`kickoff:00-prompt.md`).
     `DERIVED` Replay `00-prompt.md` from `kickoff` to `HEAD` along the accepted idea lineage without Git's default history simplification (`--full-history` or explicit parent DAG replay).
     `DERIVED` Enumerate every chronological commit `T` that changes ordered `participants:`, including changes later reversed.
     `DERIVED` **Part 8. Parent histories.**
     `DERIVED` At each merge compare every parent history under section 5. Preserve the longest compatible history.
     `DERIVED` Return `manual membership: invalid roster transition` for divergent transitions, including those with equal final rosters.
     `DERIVED` Match transitions one-to-one with `changes`.
     `DERIVED` Verify `Change.before == current`, `parentTree` prompt roster `== before`, and `T` prompt roster `== after`.
     `DERIVED` Reject an earlier prompt commit before `kickoff` with a different roster, an unrelated branch, or an unexplained `track:` change.
   - `DERIVED` **Parts 1 and 2. Step 6, owner verification.** Apply section 3 to each change in transition order.
   - `DERIVED` Step 7 (Admissions): For every agent in `after` absent from `before`, verify one matching `Admission`.
     `DERIVED` Require every `Passage` in `Admission.evidence` to satisfy `Passage.commit < P` on the accepted idea lineage.
     `DERIVED` Derive pre-change and post-change prompt bytes directly from `parentTree:00-prompt.md` and `T:00-prompt.md` (no `Passage` references `P`).
     `DERIVED` Reject extra admissions and prohibited §5 returns.
     `DERIVED` Enforce the §5 solo exception if `len(after) < 2`.
     - `DERIVED` `catch-up`: validate committed `round-01/<agent_id>.md` (at a commit `< P`) and bound prior rounds with `ValidateQuotaCatchup` (`internal/protocol/quota_manual.go:90-117`) on committed Git tree bytes.
     - `DERIVED` `completed-substitution`: allow only an owner-approved, completed mid-idea replacement in a hand-run idea.
       `DERIVED` Require the owner decision to name the departing implementer and the prior facilitator as successor.
       `DERIVED` Verify old `implementer` and `facilitator` from `parentTree:00-prompt.md` and reassigned `implementer` from `T:00-prompt.md`.
       `DERIVED` **Part 3. Complete closing review.**
       `DERIVED` Read full regular blobs for the cited `review/consensus.md` and completed `IMPLEMENTATION.md` from the same idea.
       `DERIVED` Let R be the cited review commit and E the cited execution commit. Require `T <= R <= E < P` on the accepted lineage.

       `DERIVED` At E require `status: complete`, the successor as `implementer`, and completion evidence that identifies that review.
       `DERIVED` Require the same closing review blob at E. Check `review-status: complete` when the execution record declares review status.
       `DERIVED` Compare review `reviewed-commit` with execution `head-commit` when both fields exist. Reject a different cycle, draft, or reviewed revision.

       `DERIVED` Replay ordered prompt transitions through R. Provisionally include this admission from T solely for this check.
       `DERIVED` Use the pinned effective track, roster at R, and the per-commit filing rosters. Verify other admissions independently before relying on them.
       `DERIVED` Reject circular admission dependencies. Never call workspace `Status` or `QuotaMembers` recursively.

       `DERIVED` On deliberation require all current participants at R. On fast and standard use the pinned reviewer calculation in step 8 at R.
       `DERIVED` Require a valid ACCEPT or ACCEPT-WITH-RESERVATIONS from every required signer and from the successor.
       `DERIVED` Also require one such vote from a different eligible reviewer. The successor supplies no independent review.
       `DERIVED` Validate the whole document, including signer eligibility, duplicates, required notes, idea identity, and valid statuses.

       `DERIVED` Require zero missing signers, zero document errors, zero BLOCK votes and zero outstanding agreed fixes.
       `DERIVED` Require a valid numeric `outstanding_agreed_fixes`. Allow absent `blocked` or a valid false value. Reject duplicate or malformed gate fields.

       `DERIVED` Apply the existing hand-run close conditions at R. On a strict idea require the fresh full-scope clean review per Phase 8.
       `DERIVED` For a strict close, verify the cited closing round and its full-scope independent reviews at the reviewed revision.
       `DERIVED` Require the Phase 7 clean result. Reject an unresolved finding.
       `DERIVED` Where machine certification applies, require `strict_gate_clean: true` and `closing_review_round` equal to that round.
       `DERIVED` Require the closed review to have `ready` or `reserved` document triage at R. Check the existing close conditions against pinned evidence.

       `DERIVED` This admission check proves the historical review. It grants no disposition for a retained obligation.
       `DERIVED` Apply the independent manual obligation gate in step 9 after membership replay. An open obligation still blocks present-day close.
       `DERIVED` Use the shared byte parser below package `consensus`. Return `manual membership: invalid admission for <agent_id>` for failed admission proof.
       `DERIVED` Grant zero automatic role, waiver, withdrawal, or single-reviewer exceptions.
   - `DERIVED` Step 8 (Advance rosters, live prompt, and pinned review implementer): Set `current = after` and `known = union(known, after)`.
     `DERIVED` Verify live `00-prompt.md` and `HEAD:00-prompt.md` match final `current`, `idea`, and effective `track` (ordinary `status:` updates remain valid).
     `DERIVED` Pass the verified `current` roster and the same prompt bytes to `reviewConsensusVoters` (`internal/consensus/consensus.go:161-169`).
     `DERIVED` For recorded `standard` and `fast` reviews (`review == true`, track != `deliberation`), resolve the committed implementer from pinned `HEAD` regular blobs.
     `DERIVED` Read `HEAD:IMPLEMENTATION.md` (`implementer`), then `HEAD:FINAL.md` (`implementer`, `drafted-by`) in `LegacyImplementerCandidates()` order.
     `DERIVED` Derive committed required reviewers (`current` minus committed implementer, or full `current` when unresolved or empty).
     `DERIVED` Derive live required reviewers from the working tree in the same order.
     `DERIVED` If live required reviewers differ from committed required reviewers, fail closed with `manual membership: prompt differs from recorded membership`.
     `DERIVED` A mutable `status:` never disables these checks.
     `DERIVED` **Part 5. Reviewer preflight.** Use this same comparison in status and before any review signoff write.
   - `DERIVED` Step 9 (Votes and obligations): Derive per-commit active rosters along the accepted lineage, departing-member `FiledVote` entries, and manual `CaptureQuotaObligations` items from each departing agent's `parentTree`.
     `DERIVED` Then verify every `Disposition` entry (with every `Disposition.evidence` `Passage.commit < P` and every `owner-ruling` `Authority.commit < P`).
     `DERIVED` **Parts 4 and 10. Decision coverage.** Validate complete active and archived decisions under section 6. Include signed FINAL artifacts.

### 5. Git evidence rules: strict predecessor, merges, non-Git copies, and shallow checkouts

- `DERIVED` **Strict predecessor (`<`):** `<` means strict ancestry on the accepted idea lineage (`A != B` and `A` is an ancestor of `B`).
  `PRIMARY` `git merge-base --is-ancestor 7231049 7231049` exited `0`, whereas `7231049` against `7231049^` exited `1` (`round-03/codex-1.md:39`, `round-03/hermes-1.md:72`).
  `DERIVED` Let `T` be the transition commit and `P` be the first publication commit of that entry in `membership-history.json`.
  - `DERIVED` Prospective change: `relay < T` and `T == P`.
  - `DERIVED` Retrospective change: `T < relay < P` and `prior_ruling.commit <= T`.
  - `DERIVED` Reject `relay == T` or `relay == P` with `manual membership: invalid owner authority`.
  `DERIVED` **Parts 1 and 2. Occurrence of the change.** Apply section 3 at first filing. Check the recipient, previous transition, and unique decision.
  - `DERIVED` Independent admission and disposition evidence: `Passage.commit < P`, and for `owner-ruling` dispositions `Authority.commit < P`.
  - `DERIVED` Every evidence commit (`Passage.commit`, `Authority.commit`, `kickoff`, transitions) must lie on the accepted idea lineage.
    `DERIVED` A merge of an unrelated branch cannot establish an earlier owner decision.
- `DERIVED` **Part 8. Merges with any number of parents.**
  `PRIMARY` `git show --format="%P" -s d05158a` returns two parents (`604ccfc` mainline and `b1702cd` PR branch).
  `PRIMARY` `COOPERATION.md:1093-1100` integrates idea branches via `--no-ff` merges where the idea branch is the second parent.
  `PRIMARY` Default `git log -- <path>` applies history simplification that hides reversed transitions on a merged side branch (`round-04/hermes-1.md`, Point 8).
  `DERIVED` Do NOT use `--first-parent` and do NOT rely on default Git history simplification.
  `DERIVED` Walk the full DAG (`--full-history` or explicit parent comparison):
  `DERIVED` Apply the following rules to all parents, independent of parent order.
  `DERIVED` Ignore a parent that never carried the idea. Retain evidence of earlier deletions on each applicable parent.
  `DERIVED` Compare full transition lists by transition commit identity and ordered before/after rosters.
  `DERIVED` Require each list to be a prefix of one longest list. Conflicts give `manual membership: invalid roster transition`.
  `DERIVED` Carry that longest history into the merge. Use its terminal roster as the pre-merge roster.
  `DERIVED` If the merge tree changes that roster, replay one new transition at the merge.
  `DERIVED` Use the parent of the longest history for `parentTree`.
  `DERIVED` For a transition at the merge, equal candidate histories must agree on its pre-change evidence.
  `DERIVED` Reject ambiguous pre-change roster or evidence with `manual membership: invalid roster transition`.
  `DERIVED` Require a single maximal parent revision under section 4, step 3. Each other revision must prefix it in both arrays.
  `DERIVED` Require the merge result to extend that revision. Reject a union of incomparable parent revisions.
  `DERIVED` Preserve the ordered prefixes of both arrays, including changes later reversed. Incompatible, missing, or truncated prior records give `manual membership: history changed`.
  - `DERIVED` Limit the path-history discovery query to `membership-history.json` and batch it once per `readIdeas` call.
- `DERIVED` **Copy without Git:**
  `PRIMARY` `git -C ../addons-ste100 archive 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment` holds 87 entries, `00-prompt.md`, zero `.git/` entries, and zero `inbox/` entries (`round-03/hermes-1.md:62-63`).
  `DERIVED` If `membership-history.json` exists in a non-Git directory (even with a copied relay or manifest), return `manual membership: Git evidence unavailable` before quorum calculation.
  `DERIVED` An ordinary directory without `quota-kickoff.json`, `quota-history/`, or `membership-history.json` keeps legacy behavior under §11.A (`COOPERATION.md:1012`).
- `DERIVED` **Shallow checkout:**
  `DERIVED` Validate whenever required Git objects and ancestry exist locally.
  `DERIVED` Fail closed with `manual membership: Git evidence unavailable` when shallow history cuts any required commit, blob, or ancestry proof.
  `DERIVED` Never run `git fetch` on status or validation reads.
  `DERIVED` Acknowledge one limit (`round-03/codex-1.md:107`): a non-Git export without `membership-history.json` looks identical to an ordinary legacy copy.
  `DERIVED` A depth-1 clone can also hide a previously deleted record until full-history CI checks it.

### 6. Filed votes, time-of-filing eligibility, reopen archives, and pre-write check in `AppendSignoff`

`DERIVED` Enforce vote integrity with the shared byte-level parser (`internal/protocol/signoff_parse.go`) for every idea with a detected manual record:

1. `DERIVED` **Derive departing-member `FiledVote` entries:** For every removed agent (`in Change.before`, absent from `Change.after`), derive `FiledVote` entries `{agent, document, source_blob, block_sha256}` from that transition's `parentTree` across `consensus.md`, `review/consensus.md`, and `FINAL.md`.
   `DERIVED` Use the shared parser's `## Signoffs` and signoff-block boundaries (`internal/consensus/consensus.go:588-628`).
   `DERIVED` **Part 4. Verified suffix only.** Use the archive comparison below before excluding a CLI reopen suffix.
   `DERIVED` Normalize `\r\n` to `\n` and trim outer whitespace of each signoff block before hashing.
2. `DERIVED` **Time-of-filing eligibility for EVERY signoff block:**
   - `DERIVED` **Parts 4 and 10. Filing time for each decision.**
     `DERIVED` Check each block on the active decision, on its archive, and in a signed `FINAL.md`.
     `DERIVED` Trace a decision through its exact archive. A new decision at the original path starts a new vote history.
     `DERIVED` For each block locate its first filing on that decision, including later additions.
     `DERIVED` Require continuous preservation through the applicable history. A removed block that reappears starts a new occurrence.
     `DERIVED` Check all origins at a merge. An earlier eligible copy on another branch cannot validate an ineligible filing.
     `DERIVED` A working-tree append has final `current` at pinned HEAD. An appended block first published with an archive uses that publication roster.
     `DERIVED` Never move a filing date backward across a removal, admission, or return.
   - `DERIVED` Verify that `signoff.Agent` belonged to `current` at that first-appearance commit.
   - `DERIVED` A later admission never validates a pre-admission vote.
   - `DERIVED` A later return never validates a vote filed during absence.
   - `DERIVED` This check applies even when a departing member filed zero votes before leaving (blocking any post-departure forgery) and across multiple sequential departures and returns.
   - `DERIVED` If any block fails eligibility, report `line N: unrecorded historical signoff for <agent_id>` and `malformed`.
3. `DERIVED` **Decision-prefix and block preservation for historical votes:**
   - `DERIVED` For an active consensus file that carries historical votes from a departing member's `parentTree`:
     - `DERIVED` Normalize `\r\n` to `\n` for both the active file and the pre-change source bytes.
     - `DERIVED` Require the active file to start with the complete normalized pre-change decision prefix through the last filed historical block.
     - `DERIVED` After that prefix, permit only separator whitespace and complete signoff blocks from agents eligible at filing time.
     - `DERIVED` Match each derived historical occurrence once at its original position. Compare its entire normalized block.
     `DERIVED` Distinguish an independently filed later block by its position, decision, and first filing, even if its text is identical.
     - `DERIVED` Validate multiple sequential departures (including a second departure of a returned agent) against each departing member's own pre-change tree.
4. `DERIVED` **Part 4. Archive at reopen.**
   `DERIVED` Keep the normalized pre-departure prefix immutable. Retain each eligible complete signoff appended to that decision before reopen.
   `DERIVED` Identify the last active decision on the accepted lineage before removal or replacement. Bind the archive to that decision.
   `DERIVED` Compare the complete normalized bytes at reopen, including all intervening filed votes.
   `DERIVED` If a valid append and reopen share a commit, require the last active bytes plus only complete eligible appended blocks.
   `DERIVED` Check those additions at their first provable filing. Use the final current roster for unpublished live additions.
   `DERIVED` Require a regular archive in the decision's directory. Use a distinct archive in that directory linked by decision bytes and the replacement event.
   `DERIVED` For consensus archives use regular Markdown files with `consensus` in the basename. For a FINAL archive match the original FINAL bytes.
   `DERIVED` Require the file at the replacement boundary and preserve its verified bytes through the current tree. A later unrelated copy proves nothing.

   `DERIVED` For an ordinary archive require exact normalized equality. A CLI archive may append exactly `\n\n## Reopen reason\n\n<reason>\n`.
   `DERIVED` Accept that suffix only at the verified end of the decision on a CLI `round-NN-consensus-aborted-NN.md` path.
   `DERIVED` Require a nonempty trimmed reason, as in `consensus.go:506`. Treat the reason as opaque.
   `DERIVED` Keep any literal heading already present in the pinned base.
   `DERIVED` Never strip a heading inside a signed decision. Never count a vote inside a verified reason.

   `DERIVED` For a combined append and reopen, compare the pinned base first. Parse only whole appended blocks before the CLI delimiter.
   `DERIVED` Require one verified boundary between the decision and CLI suffix. An unproved boundary cannot preserve a missing vote.

   `DERIVED` A changed, duplicated, misplaced, or ineligible block gives `line N: unrecorded historical signoff for <agent_id>` and `malformed`.
   `DERIVED` Use the offending block's header line in its document. For a changed prefix use its first affected historical block.
   `DERIVED` A lost filed vote without a verified archive gives `missing historical signoff for <agent_id>` and `malformed`.
   `DERIVED` A replacement requires its own votes from eligible current signers. Prior votes supply no approval on the replacement.
5. `DERIVED` **Pre-write check in `AppendSignoff`:**
   `PRIMARY` `AppendSignoff` validates at `internal/consensus/consensus.go:301-327`, opens the file at line `334`, writes at line `342`, and calls `Status` at line `345`.
   `DERIVED` **Parts 4, 5 and 10. Validation before file open.**
   `DERIVED` Under the existing append lock, validate the recorded history, all protected votes, the target path, and the effective signoffs.
   `DERIVED` On a recorded review compare live and pinned required voters before `os.OpenFile`. Use the same pinned snapshot and track rule as status.
   `DERIVED` Return `manual membership: prompt differs from recorded membership` directly on reviewer drift. Leave the entire file byte-identical.
   `DERIVED` Keep the existing current-member append guards, `unknown participant %q` and `unknown current participant %q`.
   `DERIVED` For document errors use `cannot append to malformed consensus: %s`. For an effective duplicate use `participant %s already signed`.
   `DERIVED` Check duplicate current votes on the effective list.
   `DERIVED` Preserve the existing close gates. Return the original parsed signoffs in `Summary.Signoffs`.
6. `DERIVED` **Part 10. Signed FINAL.**
   `DERIVED` Include a signed or previously signed `FINAL.md` in the same filing, prefix, archive, and disposition checks.
   `DERIVED` An unsigned separate FINAL with no prior votes creates no extra vote requirement. A signed separate FINAL cannot supply missing votes for another decision.
   `DERIVED` For a recorded fast design without active design consensus, use the current collapsed FINAL with a signoff section as the design target.
   `DERIVED` Use that target for status, append, and the design signoff check in finalize. Keep the existing final-artifact content checks.
   `DERIVED` An unsigned collapsed target reports its missing required signers. Bind its first vote to that document.
   `DERIVED` Refuse lost historical votes even if the original file disappears. Do not select an arbitrary replacement by filename alone.
   `DERIVED` If a prior signed decision is missing, check its archive before opening a target.
   `DERIVED` For a lost vote, return the section 8 document result before a generic file-open error.

### 7. Retained obligations and dispositions

`DERIVED` Keep quota-only obligation capture (`CaptureQuotaObligations` at `internal/protocol/quota_retained.go:23-98`) unchanged for driver quota ideas.
`DERIVED` For manual membership history, share the participant `finding`/`dispute` predicates and `obligation-` ID hash (`internal/protocol/quota_retained.go:17-19,35-37,83-94`).
`DERIVED` Upgrade manual veto classification using the shared signoff parser:

1. `DERIVED` **Git-tree capture on each departing member's `parentTree`:**
   - `DERIVED` Scan every active and archived consensus file (`strings.Contains(base, "consensus") || base == "FINAL.md"`).
   - `DERIVED` **Part 4. Archive capture.** Use the shared parser and section 6 to recognize a CLI suffix.
   - `DERIVED` Capture valid BLOCK votes with the original trimmed block text. Bind each to its decision and filing occurrence.
     `DERIVED` This includes plain `Status: block` (with notes, plain counter-proposal, and no `❌`) as well as `Status: ❌ BLOCK`.
   - `DERIVED` Scan participant `round-NN/` and `review/round-NN/` files for `finding` and `dispute` with the existing regexes and `strict_gate` rule.
   - `DERIVED` Compute every ID with the exact existing formula `obligation-` + SHA-256(`kind + "\x00" + agent + "\x00" + path + "\x00" + text`).
2. `DERIVED` Every derived obligation starts `open`.
   `DERIVED` Exclusion alone disposes of nothing.
3. `DERIVED` Each `Disposition` in `History.dispositions` must match one derived obligation ID.
   `DERIVED` Reject duplicate IDs or IDs absent from the derived set.
   `DERIVED` Require every `Passage` in `Disposition.evidence` to satisfy `Passage.commit < P` (and `authority.commit < P` for `owner-ruling`) where `P` is the commit that first publishes that `Disposition` entry.
   `DERIVED` A later commit may append a new `Disposition` to `History.dispositions` with no new `Change`, if prior prefixes stay intact.
4. `DERIVED` **Disposition kinds and required independent evidence:**
   - `DERIVED` **Part 7. Veto ruling and original evidence.**
     `DERIVED` Require a verified `owner-ruling` authority with `## Veto decision` and the exact `{idea, id}` object.
     `DERIVED` For a contemporaneous ruling use the first filing of the relay as the ruling commit.
     `DERIVED` When the relay attests an earlier ruling or the next quote predates the relay, require the retrospective path.
     `DERIVED` For a retrospective relay require the original decision as the first `Disposition.evidence` passage.
     `DERIVED` Bind that passage at first filing to the original owner's selected answer, issue, and action for this veto.
     `DERIVED` Check the relay recipient at that ruling under section 3. The later relay must attest that same decision.

     `DERIVED` Identify the first subsequent canonical independent round, review, or signed decision for this issue on the accepted lineage.
     `DERIVED` Require its ruling passage to quote `Authority.quote` verbatim. Check its first filing against the original ruling.
     `DERIVED` If a later echo is the only quote, refuse the disposition.
     `DERIVED` Require independent evidence for the authorized repair. The reviewer must differ from the implementer of that repair and the departing author.

     `DERIVED` Both artifacts may precede the retrospective relay. Each cited evidence commit must precede P.
     `DERIVED` For a query at an earlier snapshot, use first filings of the actual artifacts, never a later snapshot date as their creation date.
     `DERIVED` Reject a wrong recipient or selection with `manual membership: invalid owner authority`. Use section 8 for object and path failures.
     `DERIVED` Reject inadequate original, quote, order, independence, or repair evidence with `manual membership: invalid disposition for <id>`.
   - `DERIVED` `resolved` (for `finding` or genuine `dispute`): require non-empty `rationale` and exact `Passage` evidence (`commit < P`) from a canonical independent review or signed consensus.
     `DERIVED` Verify the evidence belongs to the same idea and its author differs from both the implementer and the departing author.
   - `DERIVED` `quotation` (for lexical `DISPUTED` hits): require `Passage` evidence for the original quoted line.
     `DERIVED` Also require an independently accepted disposition in the same idea (canonical independent review or signed consensus, at commit `< P`).
5. `DERIVED` **Triage effect:** Any open obligation populates `Summary.Retained` as `<id>: <kind> from <path>` and sets `TriageBlocked` unless `TriageMalformed` applies.
   `DERIVED` **Part 4. Effective votes before triage.**
   `DERIVED` Validate the raw history before removing any effect from a veto.
   `DERIVED` Match the derived obligation to its exact historical block, decision, source path at capture, and filing occurrence.
   `DERIVED` Apply a verified owner disposition once to that occurrence. Remove its vote from the effective list before quorum and veto triage.
   `DERIVED` Keep every original entry in `Summary.Signoffs`. Preserve the source bytes and the original status.
   `DERIVED` If the member returns, count a fresh eligible signoff only. The disposed BLOCK supplies no acceptance and creates no duplicate on fresh append.

   `DERIVED` A duplicate historical occurrence or a newly filed identical BLOCK cannot consume the earlier disposition.
   `DERIVED` Leave every other veto and reservation effective. Keep an open obligation in `Summary.Retained` with malformed precedence.

### 8. Exact error messages and triage results

`DERIVED` **Parts 1 through 5 and 7 through 10. Diagnostics.**
`DERIVED` Use the following strings. Angle brackets denote actual IDs, keys, or paths, except literal `<record>`.
`DERIVED` Return no signer lists on a membership error. Keep existing quota-only and document error formats.
`DERIVED` For a missing object or unprovable ancestry, report `manual membership: Git evidence unavailable`. A known non-ancestor fails its applicable chronology rule.
`DERIVED` With complete trees, an unsafe path, wrong file mode, digest mismatch, or absent cited text gives `manual membership: invalid evidence <path>`.
`DERIVED` Use the context-specific error for missing required proof, incorrect attribution, chronology, or failed validation of otherwise readable evidence.
`DERIVED` A failed substitution close check reports an admission error. A malformed signoff in the decision under status reports a document error.

| Condition | Exact message or triage result |
| --- | --- |
| Both stores exist (`quota-kickoff.json` or `quota-history/`, even empty, plus `membership-history.json`) | `conflicting membership stores: both quota history and membership-history.json exist` |
| Non-Git copy or unavailable required commit, blob, or ancestry proof, including a shallow boundary | `manual membership: Git evidence unavailable` |
| Working record differs from `HEAD`, deleted record (worktree or committed), symlinked record, or rewritten/conflicting record prefix | `manual membership: history changed` |
| Invalid JSON syntax, non-object root, or trailing bytes | `manual membership: invalid field <record>` |
| Duplicate key, unknown key, wrong-case key alias, missing/invalid field, version, list, or ID | `manual membership: invalid field <exact-key>` |
| Bad path, symlink, `..` escape, wrong file type, digest mismatch, or absent passage | `manual membership: invalid evidence <path>` |
| Wrong kickoff, omitted transition, unrelated history, inconsistent transition, or divergent or ambiguous merge history across any parent | `manual membership: invalid roster transition` |
| Missing, duplicate, contradictory, stale, reused, ambiguous, wrongly addressed, or mismatched ruling. Invalid selection, recipient, or authority chronology | `manual membership: invalid owner authority` |
| Invalid or extra admission, prohibited return, late evidence, incomplete closing quorum, malformed review, or failed execution or close proof | `manual membership: invalid admission for <agent_id>` |
| Live idea, roster, or effective track differs, or required reviewers differ. Includes lookup by recorded directory and the append check before file open | `manual membership: prompt differs from recorded membership` |
| Invalid, duplicate, unknown, late, or unverified disposition, including absent original retrospective veto evidence | `manual membership: invalid disposition for <id>` |
| Ineligible, altered, duplicated, or replayed historical block or altered decision prefix in an active decision, archive, or signed FINAL | `line N: unrecorded historical signoff for <agent_id>` and `malformed` |
| Lost historical vote in any protected decision without a verified archive of the complete decision at reopen | `missing historical signoff for <agent_id>` and `malformed` |
| Open retained obligation (including plain `Status: block` veto) | `blocked` with `<id>: <kind> from <path>` in `retained_obligations` |
| Direct `AppendSignoff` by a former member at initial lookup | `unknown participant %q` |
| Agent absent on the subsequent current-member check | `unknown current participant %q` |
| Append preflight finds document errors | `cannot append to malformed consensus: %s` |
| Current participant already has an effective vote | `participant %s already signed` |

### 9. Files to change

`DERIVED` Change the following eight implementation and CI files. Add the two listed test files.
`PRIMARY` Draft 2 estimated 500-750 implementation lines and 320-500 test lines. These are estimates.

`DERIVED` **Parts 1 through 5 and 7 through 10. File responsibilities.**

1. `DERIVED` `internal/protocol/signoff_parse.go` (new): shared byte-level signoff parser, `CanonicalStatus`, signoff block spans, and verified CLI archive suffix helper below package `consensus`.
2. `DERIVED` `internal/protocol/manual_membership.go` (new): JSON types, strict lowercase token-walk decode (`<record>` and exact-key errors), Git pin, and full-history multi-parent lineage replay.
   `DERIVED` Resolve the original ruling, recipient, all merge parents, admissions, signed decisions, dispositions, and pinned reviewers.
   `DERIVED` Expose a pinned, nonrecursive document/quorum validation path for historical review evidence.
3. `DERIVED` `internal/protocol/quota.go`: mixed-store refusal and `QuotaMembers` dispatch to `ReadManualMembership` with zero fallback once detected.
4. `DERIVED` `internal/protocol/quota_retained.go`: export/share participant `finding`/`dispute` predicates and `obligation-` ID hash while leaving quota-only capture behavior untouched.
5. `DERIVED` `internal/protocol/workspace.go`: batch `membership-history.json` detection once per `readIdeas` call (`:334-380`), resolve `current`, and set `IdeaStatus.QuotaPending` on errors. Index a detected manual record by its directory basename.
6. `DERIVED` `internal/consensus/consensus.go`: wrap the shared byte parser and canonical status.
   `DERIVED` Select the recorded decision path, including a collapsed signed FINAL. Apply verified dispositions before triage.
   `DERIVED` Share pinned reviewer selection and vote validation between status and append. Run append checks before file open.
   `DERIVED` Keep the original signoff list for display and the effective signoff list for quorum.
7. `DERIVED` `internal/membership/revision.go`: enforce the mixed-store check before `RecordManual` or `Revise` mutates quota state (`:17-27,81-96`).
8. `DERIVED` `.github/workflows/tests.yml` (at line `39`, `actions/checkout@v4`): add:
   ```yaml
   with:
     fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}
   ```
   `DERIVED` This gives Ubuntu and macOS full Git history and keeps experimental Windows at depth `1` (`00-prompt.md:83`).
   `DERIVED` Do not waive a depth-1 Windows failure if a manual record is present.
9. `DERIVED` `internal/protocol/manual_membership_test.go` (new): protocol, chronology, merge, recipient, decode, and Git-evidence unit tests.
10. `DERIVED` `internal/consensus/manual_membership_test.go` (new): consensus, signoff, plain-block veto, reopen archive, time-of-filing, pinned standard-review implementer, legacy compatibility, and live-deck corpus tests.

### 10. Required tests

`DERIVED` Implement every test case below across the two new test files, and keep all existing tests intact:

**A. `internal/protocol/manual_membership_test.go`:**

`DERIVED` **Parts 1 through 3 and 7 through 9. Protocol tests.**

1. `DERIVED` Valid replays: prospective publication (`relay < T == P`, prompt bytes derived from `T` with no self-referential `Passage`) and retrospective publication (`T < relay < P`, `prior_ruling.commit <= T`).
   `DERIVED` Also test two sequential transitions, identical retry, and a second-parent `--no-ff` integration merge.
2. `DERIVED` Authority and chronology refusals: `relay == T`, `relay == P`, `T < P` without retrospective relay, missing `prior_ruling`, and `prior_ruling.commit > T`.
   `DERIVED` Also test late admission or disposition evidence (`Passage.commit >= P`), wrong relay recipient (against declared `facilitator:` and omitted `facilitator:`), wrong-selection `quote`, mismatched JSON, and wrong `from:`/`to:`/`idea:`.
3. `DERIVED` Roster and admission refusals: outsider in the kickoff roster or `after`, kickoff drop with `round-01/` file, unauthorized signer removal, extra admission, and prohibited §5 return.
   `DERIVED` Also test `completed-substitution` rejecting a blocked review (like `4425038`) even with later execution evidence, and accepting a closing review (like `7231049`) with completed `IMPLEMENTATION.md`.
   `DERIVED` Test the declared facilitator and the participant organizer separately. Reject a different member, ambiguous roles, and no authority proof.
   `DERIVED` Include duplicate same-value keys, conflicting `facilitator` and `organizer`, and advisory lenses alone.
   `DERIVED` Test repeated before/after rosters after an authorized return. Reject reuse of original, archived, copied, or re-attested decisions.
   `DERIVED` Accept a distinct later ruling, including a repeated answer to a demonstrably new question. At the preceding transition require a separate ruling that explicitly authorizes this next change.
   `DERIVED` Test prospective and retrospective first filing. Reject a late snapshot of an old ruling.
   `DERIVED` Test a deliberation review with three required voters and two valid accepts. Require the admission error until the third signs.
   `DERIVED` Cover full quorum on standard and fast, the extra successor signature, and independent reviewer eligibility.
   `DERIVED` Reject partial, malformed, duplicate, blocked, nonzero-fix, mismatched execution, and failed strict-close evidence.
   `DERIVED` For a retrospective veto, test all three evidence roles. Reject a later echo as the original and a later artifact in place of the first quote.
   `DERIVED` Test a wrong recipient at the original ruling and unverified repair evidence. Verify section 8 diagnostics.
4. `DERIVED` Lineage and merge refusals: omitted reversed change, unexplained `track:` change, wrong `kickoff`, and unrelated-branch evidence commit.
   `DERIVED` Also test divergent merge transitions with equal final rosters (`manual membership: invalid roster transition`), a compatible merge preserving the longer history (valid), and conflicting record prefixes (`manual membership: history changed`).
   `DERIVED` Test a third parent with the only longer history. Include its removal and return in the replay.
   `DERIVED` Test divergent third-parent transitions, record loss, record prefix conflicts, and parent-order permutations.
5. `DERIVED` Mixed-store refusals: `quota-kickoff.json` + `membership-history.json`, and empty `quota-history/` + `membership-history.json` (`conflicting membership stores: both quota history and membership-history.json exist`), plus before `RecordManual` and `Revise`.
6. `DERIVED` Decode and path refusals: invalid JSON syntax and trailing bytes (`manual membership: invalid field <record>`), plus duplicate, unknown, and uppercase keys (`manual membership: invalid field <exact-key>`).
   `DERIVED` Also test duplicate authority keys in `00-prompt.md`, symlinks, `..` escapes, worktree edits, deletions, and live roster/track drift.
7. `DERIVED` Non-Git and shallow checkouts: ordinary non-Git legacy idea (unchanged), and recorded non-Git copy with and without relay (`manual membership: Git evidence unavailable`).
   `DERIVED` Also test depth-1 shallow clone (fails closed, zero `git fetch`) and unshallowed clone (passes).
8. `DERIVED` Workspace batching (`readIdeas`): surfaces manual membership error in `IdeaStatus.QuotaPending` without workspace read failure.
   `DERIVED` Change only the live slug of a recorded idea. Assert the canonical directory row, drift error, and empty participant list.
   `DERIVED` Add a legacy idea with a colliding alias. Request the recorded directory and check that its own validation still runs.

**B. `internal/consensus/manual_membership_test.go`:**

`DERIVED` **Parts 3 through 5, 7, 9 and 10. Consensus tests.**

1. `DERIVED` Build a self-contained `addon-skills-ste100-alignment` Git fixture with local commits and blob IDs.
   `DERIVED` Model kickoff, archived veto, original veto ruling, quoted round 06, original membership ruling, transition parent, transition, and completed review.
   `DERIVED` Then commit both relays and the record separately. Include signed design evidence, the initial lexical dispute passage, its disposition, and round 07 repair evidence.
   `DERIVED` Generate object IDs in the fixture. The real commit IDs in section 12 identify source facts and are not dependencies of the test.
   `DERIVED` `QuotaMembers` returns `current=[hermes-1, claude-1]` and `known=[codex-1, hermes-1, claude-1]`.
   `DERIVED` Design `Status` returns `partial` (`missing: [claude-1]`, zero errors); review `Status` returns `ready` (zero missing, zero errors).
   `DERIVED` Also test that substituting the blocked `4425038` review in `completed-substitution` fails with `manual membership: invalid admission for <agent_id>`. Substitute `claude-1` for `<agent_id>`.
2. `DERIVED` Time-of-filing and historical vote refusals: test pre-admission votes (`malformed`), valid post-admission votes (valid), absence-period votes followed by return (`malformed`), and a second departure after return.
   `DERIVED` Also test a post-departure forged vote after a zero-vote departure (`malformed`), an altered decision prefix, and an altered or duplicated historical block.
   `DERIVED` Test a removed vote without an archive (`missing historical signoff for <agent_id>` and `malformed`).
3. `DERIVED` Plain `Status: block` veto, reopen archives, and replacement drafts:
   - `DERIVED` Departing member files `Status: block` with notes, a plain `Counter-proposal:` line, and no `❌` symbol.
     `DERIVED` Archive that decision (including via `parley consensus reopen`, which appends `## Reopen reason`), and sign a fresh replacement draft with current members.
     `DERIVED` Verify `Status` stays `blocked` with the identified veto obligation until a verified `owner-ruling` disposition clears it.
   - `DERIVED` Save the departure bytes. Append an eligible vote before reopen and compare the archive to the complete decision plus the verified suffix.
     `DERIVED` Cover both a committed append and an append first committed with the archive. Test LF, CRLF, and an original file without a final newline.
     `DERIVED` Test ordinary archives, CLI archives, a literal heading in signed text, and a reason containing signoff-like lines.
     `DERIVED` Reject an altered vote, extra ineligible vote, missing vote, and truncated or ambiguous archive. Check the exact section 8 result.
   - `DERIVED` With all required members signed, verify an active historical veto blocks before disposition and clears after its verified disposition.
     `DERIVED` Require its original BLOCK in `Summary.Signoffs` in both cases. Add a second veto and verify it still blocks.
     `DERIVED` Return the signer with valid authority. Expect `partial` until a fresh eligible signoff. Verify a new BLOCK still blocks.
   - `DERIVED` Test an eligible append, a former member's refusal (`unknown participant %q`), and refusal before write for a corrupt decision.
     `DERIVED` Use full-byte comparison after refusal. Require finalize to reject blocked or malformed decisions.
4. `DERIVED` Pinned implementer on recorded standard and fast reviews:
   - `DERIVED` Standard review with two participants and only the implementer's signoff reads `partial`.
   - `DERIVED` Editing worktree `IMPLEMENTATION.md` alone (to swap `implementer:`) fails closed with `manual membership: prompt differs from recorded membership` and leaves the review unable to close.
   - `DERIVED` Unresolved committed implementer falls back to requiring the full `current` roster.
   - `DERIVED` Test both tracks with a current member eligible to append. Change the live role source so required voters differ.
     `DERIVED` Call review status and append. Require `manual membership: prompt differs from recorded membership` from both.
     `DERIVED` Compare the entire consensus file before and after the refused append. Exercise the `IMPLEMENTATION.md` and `FINAL.md` source paths.
     `DERIVED` Restore the role source. Check one valid append and its resulting status.
   - `DERIVED` Request the canonical recorded slug after a live slug edit. Check the drift error and byte-identical file on append.
   - `DERIVED` For a signed collapsed fast FINAL, exercise status and append on that decision, including signature validation before close.
     `DERIVED` For a separate signed FINAL, verify it cannot fill a missing design vote. Test an ineligible, modified, and lost FINAL vote.
     `DERIVED` An unsigned separate FINAL creates no extra missing vote. Test first append to an unsigned collapsed FINAL with a signoff section.
     `DERIVED` Test an archived signed FINAL and a legacy idea without the manual record.
5. `DERIVED` Obligations and tracks: test preserved historical reservation, open vs. disposed archived veto (`owner-ruling`), finding (`resolved`), and lexical `DISPUTED` hit (`quotation`).
   `DERIVED` Cover design, deliberation review, and standard review, and reject missing, late (`Passage.commit >= P`), or non-independent disposition evidence.
6. `DERIVED` Legacy no-store compatibility across all seven `excluded:` ideas on `main` (`bef2f57`):
   `PRIMARY` Baseline on `parley 1.57.0` (`round-01/codex-1.md:64-72`, `round-03/codex-1.md:154`): five read `ready`/`ready` (`meta-protocol-change-driver-unstall`, `meta-protocol-change-participant-dropout-review-gate-timing`, `meta-protocol-change-participant-dropout`, `meta-protocol-change-quota-auto-exclude`, `meta-protocol-change-ste100-output-format`).
   `DERIVED` `protocol-generation-bias` reads `reserved`/`reserved`, and `meta-protocol-change-participants-optional` reads `partial` with no review file.
7. `DERIVED` **Two live-deck corpus tests:**
   - `DERIVED` Keep `TestLiveDeckConsensusCorpusMalformedNotAboveBase` (`internal/consensus/consensus_gate_regression_test.go:88-113`) and `const baseMalformed = 9` untouched (`00-prompt.md:70`).
   - `DERIVED` Add `TestLiveDeckConsensusCorpusNoStatusErrors` in `internal/consensus/manual_membership_test.go`.
     `DERIVED` Sweep every `parley-deck/ideas/*/consensus.md` path in the checkout with no hardcoded total count, and fail on any non-nil `Status` error with its path.
     `DERIVED` Verify the exact nine baseline malformed identities:
     `PRIMARY` Verified on `e580294` (0 errors, 9 malformed): `integrate-parley-bidding-addon`, `loop-engineering-research`, `meta-protocol-change-devx-speed`, `parley-design-skills`, `protocol-restructure-appendices`, `readme-skill-catalogue`, `skills-cli-install-path`, `sync-skill-protocol-fallback`, `track-aware-driver`.

**C. Existing tests unchanged:**
- `DERIVED` `internal/consensus/quota_test.go` (`:54,87,120,138,171`) and `internal/membership/revision_test.go` (`:19,136,197`) pass with zero changes, confirming quota-only behavior is preserved.

### 12. Steps for `addon-skills-ste100-alignment` after the approved CLI release

`DERIVED` Execute these steps on branch `addons-ste100` (PR 89) only AFTER the owner approves the CLI and skill release and the new binary ships.
`DERIVED` Keep `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` byte-identical to `7231049e6ce59f43075d3ef546450b41a925bd19`, and add no retroactive signoff:

1. `DERIVED` **Integrate released `main` into `addons-ste100`:**
   `DERIVED` Merge the released `main` (new CLI source, both corpus tests, and `.github/workflows/tests.yml` `fetch-depth`) into `addons-ste100`, keeping commits `91e2f2d..7231049` intact.
   `PRIMARY` **Corpus file inventory.** At `7231049` the corpus regression file exists. The new `manual_membership_test.go` is absent.
2. `DERIVED` **Commit 1 (two retrospective owner relays by `claude-1`):**
   - `DERIVED` Add `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_membership-ruling.md` with `from: user`, `to: claude-1`, `idea: addon-skills-ste100-alignment`, actual filing date, and `Relayed by the owner's Claude Code session`.
     `DERIVED` Quote the verbatim Slovak question, selected answer ("Claude dokončí (Recommended)"), and option text from `fcc759a6e40578e17752a159456de87f74a91180:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:97-116`.
     `DERIVED` Cite `7231049e6ce59f43075d3ef546450b41a925bd19:parley-deck/ideas/addon-skills-ste100-alignment/review/consensus-cycle-05.md:33-43`, and add `## Membership decision` fenced JSON:
     ```json
     {"idea": "addon-skills-ste100-alignment", "before": ["codex-1", "hermes-1"], "after": ["hermes-1", "claude-1"], "admissions": [{"agent": "claude-1", "kind": "completed-substitution"}]}
     ```
   - `DERIVED` Add `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_cycle-5-branch-delete-ruling.md` with `from: user`, `to: claude-1`, `idea: addon-skills-ste100-alignment`, actual filing date, and `Relayed by the owner's Claude Code session`.
     `DERIVED` Quote the verbatim selection ("Opraviť v 2.22.0 (Recommended)") from `e4613b2cdc4dbe21cbf62645ef48d65b6b7f6cc9:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:41-51`.
     `DERIVED` Add `## Veto decision` fenced JSON (`PRIMARY` veto ID derived from `9543d02bd8e8622426a11f09e99b9209c823f2e5:review/consensus-cycle-05-blocked.md:90-93` via `internal/protocol/quota_retained.go:36`):
     ```json
     {"idea": "addon-skills-ste100-alignment", "id": "obligation-b25aae8e5cbe8a007e2ba9c9dc4505692813df2c29d445af45e403fd543ba0fb"}
     ```
   - `DERIVED` Commit both relay files first, so `T (4425038) < relay (Commit 1) < P (Commit 2)`.
3. `DERIVED` **Commit 2 (`membership-history.json`):**
   - `DERIVED` Add `parley-deck/ideas/addon-skills-ste100-alignment/membership-history.json` with:
     - `DERIVED` `version`: `1`, `idea`: `"addon-skills-ste100-alignment"`, `kickoff`: `"91e2f2d04331d19c1192fd7fe7f543153c1d9186"`.
     - `DERIVED` **Parts 1 through 4 and 7. First-idea bindings.**
       `DERIVED` One `Change`: `before: ["codex-1", "hermes-1"]`, `after: ["hermes-1", "claude-1"]`.
       `DERIVED` Bind `authority` to Commit 1's membership relay (`path`, `commit`, `blob`, `sha256`, `quote`; recipient `claude-1` matches `facilitator: claude-1` at `fcc759a`).
       `DERIVED` Bind `prior_ruling` to `fcc759a6e40578e17752a159456de87f74a91180:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:99-107` (`fcc759a <= 4425038`).
       `DERIVED` This passage first appears at the original filing after kickoff. It authorizes the single transition.
       `DERIVED` Use the complete closing review at the cited review commit. Deliberation requires both `hermes-1` and `claude-1`.
       `DERIVED` The execution record identifies that same closing review. The earlier blocked review cannot establish admission.
       `DERIVED` Bind `admissions` for `claude-1` (`completed-substitution`) to `7231049e6ce59f43075d3ef546450b41a925bd19:IMPLEMENTATION.md:2-9,4303-4319` and `7231049e6ce59f43075d3ef546450b41a925bd19:review/consensus.md:24-35,129-135` (both `< P`).
       `PRIMARY` The first cycle-5 veto archive and its pre-reopen review share blob `5272316ce53cc9ff50c8307ea060c45f0a4b66cb`.
       `DERIVED` Prompt roles derive directly from `9543d02:00-prompt.md` and `4425038:00-prompt.md`.
     - `DERIVED` Two `Dispositions`:
       1. `DERIVED` `id`: `"obligation-b25aae8e5cbe8a007e2ba9c9dc4505692813df2c29d445af45e403fd543ba0fb"`, `kind`: `"owner-ruling"`, bound to Commit 1's cycle-5 relay (`authority`, recipient `claude-1`) and the following passages.
          `DERIVED` Set `Authority.quote` to the verbatim selected answer `Opraviť v 2.22.0 (Recommended)`.
          `DERIVED` Use `Disposition.evidence[0]` for the original ruling from `e4613b2cdc4dbe21cbf62645ef48d65b6b7f6cc9:organizer-notes.md:41-51`.
          `DERIVED` Use the next independent quotation at its first filing, `09891059b83b7dc07ea50c386f8dc161caca24eb:review/round-06/hermes-1.md:27-34`.
          `DERIVED` Use `7231049e6ce59f43075d3ef546450b41a925bd19:review/round-07/hermes-1.md:304-311` for repair. Check first filing, exact selected text, and the independent reviewer in both reviews.
          `DERIVED` Use full deck-relative paths for all passages. In section 12, expand each abbreviated idea path under `parley-deck/ideas/addon-skills-ste100-alignment/`. The colon and line numbers above are source locators, outside the stored paths.
       2. `DERIVED` `id`: `"obligation-8ab536117b2e5fa89afcac47284b5eb1b55e7f77a04e036c3fca53a3c52b4bf8"` (`PRIMARY` from `9543d02:round-01/codex-1.md:131`), `kind`: `"quotation"`, bound to `9543d02bd8e8622426a11f09e99b9209c823f2e5:round-01/codex-1.md:131` and `9543d02bd8e8622426a11f09e99b9209c823f2e5:consensus.md:441`.
   - `DERIVED` Replay locates transition `T = 4425038cf0c043badfc4ae3074241d0b30bc1a84` (parent `9543d02bd8e8622426a11f09e99b9209c823f2e5`).
     `DERIVED` It derives `codex-1`'s design vote from `9543d02:consensus.md` (blob `25a2a9a8caf60316c79c3805d72e1c53caea0eae`, lines `500-503`, normalized block SHA-256 `556fd728318dbb32f136eb5b310b8554e92e743d8a532b5d1909a99c65d7b24a`).
4. `DERIVED` **Verify and merge PR 89:** Run AC-5 checks.
   `DERIVED` Have the independent reviewer confirm that each relay JSON matches the owner's selected option.
   `DERIVED` Merge pull request 89 only after CI passes on macOS and Ubuntu.

### Agreed trade-offs

- `DERIVED` **Git-lineage proof vs. offline snapshot portability:** Full Git ancestry requires `fetch-depth: 0` on Ubuntu/macOS CI.
  `DERIVED` It also fails closed on non-Git copies or depth-1 clones with a manual record.
  `DERIVED` We accept this cost because a snapshot digest inside `membership-history.json` cannot stop a single-commit forgery of record, relay, and snapshot together.
  `DERIVED` The owner explicitly selected this full design over a lean variant without Git replay (`scope-ruling.md:15-17`).
- `DERIVED` **Dedicated `membership-history.json` vs. `quota-kickoff.json` / `quota-history/`:** A separate file adds a second membership store and a mixed-store check.
  `DERIVED` We accept this cost because it avoids five special-case exceptions in driver quota code and adds zero new CLI subcommands.
  `DERIVED` Every existing driver kickoff and test stays unchanged.
- `DERIVED` **Deferred unrecorded closed-idea check vs. `closed-quorums.json`:** Unrecorded legacy closed ideas keep existing `fallback, fallback, nil` behavior (`internal/protocol/quota.go:152-163`).
  `DERIVED` `source-context/repro.sh` can still flip an unrecorded closed prompt.
  `DERIVED` We accept this boundary because baseline `bef2f57` already behaves this way (`organizer-notes.md:66-74`), and detected records never fall back.
  `DERIVED` This also avoids a 93-row central registry and keeps non-Git unit tests intact.
- `DERIVED` **Honest `partial` design triage vs. retroactive signoff:** Phase 3 `consensus.md` of `addon-skills-ste100-alignment` reads `partial` (`missing: [claude-1]`) instead of `ready`.
  `DERIVED` We accept this because `COOPERATION.md:811` binds required signers to current `participants:`, `claude-1` did not sign Phase 3, and `00-prompt.md:71` forbids edits to signed files.
- `DERIVED` **Shared parser for manual veto capture vs. substring/active-only scan:** Manual capture parses active and archived consensus files with `CanonicalStatus`.
  `DERIVED` It captures plain `Status: block` and excludes `## Reopen reason`, while quota-only capture stays untouched.
  `DERIVED` We accept moving the parser below package `consensus` because a substring check misses plain-text blocks and `consensus` imports `protocol`.
- `DERIVED` **Time-of-filing vote checks and pinned review implementer vs. final-set checks:** Decision-history vote walks and pinned `HEAD` role reads add ~75-95 lines over draft 1.
  `DERIVED` We accept this cost because final `known` checks miss pre-admission, absence-period, and zero-vote-departure forgeries.
  `DERIVED` Live disk role reads also let one worktree edit self-approve a recorded standard or fast review.
- `DERIVED` **CI depth on Ubuntu/macOS vs. experimental Windows:** Only Ubuntu and macOS use `fetch-depth: 0`; Windows stays at depth `1` (`00-prompt.md:83`).
  `DERIVED` A depth-1 Windows run can fail `TestLiveDeckConsensusCorpusNoStatusErrors` once a manual record lands on `main`, and that error is not waived.

### Open items deferred to implementation

`DERIVED` **Round-05 implementation work.**
`DERIVED` The numbered decisions specify the behavior. Codex-1 owns the implementation. Hermes-1 checks it in Phase 6.

1. `DERIVED` **Deferred follow-up idea — `closed-idea-quorum-integrity`:** General tamper protection for closed ideas that have neither `quota-kickoff.json` nor `membership-history.json` (`organizer-notes.md:66-74`, `round-03/codex-1.md:21`, `round-03/hermes-1.md:343`).
   `DERIVED` Out of scope for this idea.
2. `DERIVED` **Git command batching and caching:** Exact `git log --full-history` / `git cat-file` invocation shape inside `internal/protocol/manual_membership.go` and `readIdeas` (`internal/protocol/workspace.go:334-380`).
   `DERIVED` Keep status sweeps over ~90 ideas fast and avoid redundant Git subprocesses.
3. `DERIVED` **Helper layout and signatures:** Exact exported API of `internal/protocol/signoff_parse.go`, `ReadManualMembership`, `UnresolvedManualObligations`, time-of-filing/prefix preflight helpers, and pinned review-implementer resolution across `internal/protocol` and `internal/consensus`.
4. `DERIVED` **Exact lowercase JSON token walker:** Inspect raw JSON token keys before or around `quota.DecodeRevisionRequest` so syntax/trailing bytes return `manual membership: invalid field <record>` and duplicate/unknown/wrong-case keys return `manual membership: invalid field <exact-key>`.
5. `DERIVED` Implement the pinned closing-review checks and execution binding in section 4. Use the complete blob and stable fields, independent of line numbers.
6. `DERIVED` Implement archive discovery and exact byte comparison under section 6. Verify all branches in section 10B.
7. `DERIVED` **Post-release PR 89 backfill execution:** Integrate released `main` into `addons-ste100`, then commit both relays and `membership-history.json` (section 12).
   `DERIVED` Run this step only after the owner approves and ships the CLI and skill release.

`DERIVED` Items 8 to 10 come verbatim from `round-05/hermes-1.md` (section "New concerns / questions") and match the `ACCEPT-WITH-RESERVATIONS` signoff in `consensus.md`. `hermes-1` owns each reservation. Codex-1 records each decision in `IMPLEMENTATION.md`, and stops and escalates if a rule is wrong (`organizer-notes.md:214`).

8. `DERIVED` **Reserved item (owner: `hermes-1`) — Part 10 collapsed fast-track `FINAL.md` scope and `Finalize` interaction:**
   `PRIMARY` `internal/consensus/consensus.go:401-467` runs `Status(root, ideaSlug, false)`, then reads or scaffolds `FINAL.md`, validates `FINAL.md` with `protocol.ValidateFinal`, and sets `status: final`.
   `DERIVED` Adding collapsed `FINAL.md` routing to `Status`, `AppendSignoff`, and `Finalize` is extra design not required by any `00-prompt.md` constraint.
   `DERIVED` Decision rule for the implementer: keep Half A mandatory (validate historical votes, prefixes, archives, and dispositions on any signed or formerly signed `FINAL.md` of a recorded idea). For Half B (collapsed fast-track `FINAL.md` target routing), either keep it strictly gated to recorded fast-track ideas with absent `consensus.md` and ensure `Finalize` validates the existing collapsed `FINAL.md` without overwriting it or rejecting a valid `status: final` collapsed file, or defer collapsed-FINAL target routing to a dedicated fast-track CLI idea if it conflicts with `Finalize`'s two-step scaffold contract.
   `DERIVED` This rule gives two permitted paths. Record the selection in `IMPLEMENTATION.md`.
9. `DERIVED` **Reserved item (owner: `hermes-1`) — Part 3 and Part 7 commit locators vs. first-filing resolution in Section 12:**
   `PRIMARY` Section 12 line 769 cites `7231049e6ce59f43075d3ef546450b41a925bd19:review/round-07/hermes-1.md:304-311`, whereas `review/round-07/hermes-1.md` was first committed at `50a6254e54a439599ebcc98f9729efab9a2da6a0` (identical blob `99009d969804e0a25f9b613a8cabd1171e9216ea`).
   `PRIMARY` Section 12 line 761 cites `7231049` for both `IMPLEMENTATION.md` (first complete at `a43d68f`, identical blob `6949043ed91893663626f8b82a3cb2f2fdafe6ff`) and `review/consensus.md` (signed at `89f2a38`, identical blob `ec6e0032d47a5eb5c9c8d71ba14ff7d7d7f53ebd`).
   `DERIVED` Decision rule for the implementer: resolve each cited artifact's first-filing commit from its Git blob history on the accepted lineage (`T <= R <= E < P` holds for both `89f2a38 <= a43d68f < P` and `7231049 <= 7231049 < P`, and `e4613b2 < 0989105 < 50a6254 < P`), so a later snapshot commit whose blob is unchanged from first filing passes cleanly, or cite the first-filing commits (`50a6254`, `89f2a38`, `a43d68f`) in the backfill record.
   `DERIVED` This rule gives two permitted paths. Record the selection in `IMPLEMENTATION.md`.
10. `DERIVED` **Reserved item (owner: `hermes-1`) — Part 4 archive scan interaction with pre-departure archived cycles:**
   `PRIMARY` On `addons-ste100`, `9543d02` already contains five archived review files (`consensus-cycle-01.md` through `consensus-cycle-05-blocked.md`) from before `codex-1`'s departure, all unchanged at `7231049`.
   `DERIVED` Decision rule for the implementer: when deriving `FiledVote` entries from `parentTree`, track active decisions (`consensus.md`, `review/consensus.md`, `FINAL.md`) separately from already-archived decisions in `parentTree` (`review/consensus-cycle-*.md`), requiring already-archived files to preserve their exact normalized bytes through `HEAD` without demanding a second replacement event for them.
   `DERIVED` Record how the implementation applies this rule in `IMPLEMENTATION.md`.

## Purpose / user-visible outcome

`DERIVED` The CLI recognizes an excluded participant as a known signer in a hand-run idea. An append-only, Git-verified `membership-history.json` record and committed owner relays document each membership change.

- `DERIVED` **Correct quorum on hand-run exclusions:** `protocol.QuotaMembers` returns the current roster as required signers. It returns the union of verified historical rosters as known signers. Filed signoffs, blocks, findings, and disputes of a former participant stay valid and cause zero false `unknown participant` errors.
- `DERIVED` **PR 89 (`addon-skills-ste100-alignment`) resolution after release:** Wait until the owner approves and ships the CLI and skill release. Branch `addons-ste100` then merges released `main` and adds its two commits. Phase 3 `consensus.md` then reads `partial` (`missing: [claude-1]`, zero errors, zero retained obligations). `review/consensus.md` reads `ready` with zero missing signers and zero errors. `TestLiveDeckConsensusCorpusMalformedNotAboveBase` passes at limit `9`, and `TestLiveDeckConsensusCorpusNoStatusErrors` reports zero status errors.
- `DERIVED` **Fail-closed quorum integrity:** Once `membership-history.json` exists in the working tree, index, `HEAD`, or Git history, the CLI never falls back to live `00-prompt.md` participants. Unauthorized roster edits, forged or ineligible-time votes, altered prefixes, and unarchived lost votes fail closed with exact diagnostics. Open plain `Status: block` vetoes, reviewer drift, mixed stores, and incomplete Git checkouts fail closed too.
- `DERIVED` **No change to existing ideas and commands:** Driver-run quota ideas and legacy hand-run ideas without a membership store keep their exact current behavior. The change adds zero CLI subcommands and makes zero edits to `parley-deck/COOPERATION.md`.

## Context & orientation

### Problem baseline and code locations

- `PRIMARY` Origin: `addon-skills-ste100-alignment` (branch `addons-ste100`, pull request 89, commit `7231049e6ce59f43075d3ef546450b41a925bd19`) ran by hand without `parley run`. It has no `quota-kickoff.json` and no `quota-history/` (`00-prompt.md:22-30`, `source-context/evidence.md:8-67`).
- `PRIMARY` In cycle 5, the owner released `codex-1` and made `claude-1` the implementer. `00-prompt.md` changed to `participants: [hermes-1, claude-1]`. `parley 1.57.0` then reports `Consensus: malformed` (`line 500: unknown participant codex-1`), which raises the corpus malformed count from `9` to `10` and fails CI (`source-context/evidence.md:16-25,71-81`).
- `PRIMARY` Root cause at `bef2f57`: `protocol.QuotaMembers` (`internal/protocol/quota.go:150-165`) returns `(fallback, fallback, nil)` with no quota history. `consensus.Status` (`internal/consensus/consensus.go:125`) uses that list as `known`, and `validateDocumentWithDecliners` (`internal/consensus/consensus.go:676`) rejects other signers as `unknown participant`.
- `PRIMARY` Deck counts (`source-context/evidence.md:93-109,125-130`): `bef2f57` has `110` idea directories (`111` in this worktree with `excluded-known-signer`). Zero have `quota-kickoff.json` or `quota-history/`. Seven ideas on `main` have `excluded:` lines and no membership history.
- `PRIMARY` Protocol rules (`parley-deck/COOPERATION.md:482-483,803,811`): immutable history supplies known signers, and current `participants:` supplies required signers. Filed artifacts of excluded participants survive, and `excluded:` markers never derive membership.
- `PRIMARY` Worktree and staffing (`organizer-notes.md:9-12`): track `deliberation`, worktree `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer`, branch `excluded-known-signer` from `origin/main` (`bef2f57`). Facilitator: `claude-1` (not in `participants:`). Implementer: `codex-1`. Independent reviewer: `hermes-1`. `require_model_diversity: true`.

### Owner directions

`PRIMARY` The owner answered two questions in `parley-deck/ideas/excluded-known-signer/00-prompt.md:47-60`.
`PRIMARY` The owner answered one scope question in `parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md:10-24`.
`PRIMARY` The following passages record the three decisions from draft 2.

1. `PRIMARY` Resolution of pull request 89 (`00-prompt.md:51-54`):

> Question: how to resolve the failing test on pull request 89. Answer: "Oprava v CLI (Recommended)".
> Translation: "Fix in the CLI (recommended)."

   `PRIMARY` Option summary (`00-prompt.md:54`): pull request 89 stays open until the CLI fix ships and passes verification.
   `PRIMARY` A new Parley idea makes an excluded participant a known signer in a hand-run idea.
   `PRIMARY` The first idea keeps its protocol-compliant record.

2. `PRIMARY` Implementer selection (`00-prompt.md:56-60`):

> Question: who implements the new idea, because the provider stopped codex-1 with a safety block earlier on that day. Answer: "Skúsiť codex-1".
> Translation: "Try codex-1."

   `PRIMARY` Option summary (`00-prompt.md:59-60`): the facilitator runs one readiness test for `codex-1`.
   `PRIMARY` If `codex-1` answers, `codex-1` implements and `hermes-1` reviews.
   `PRIMARY` If the provider blocks `codex-1` again, `claude-1` implements without a retry.
   `PRIMARY` `codex-1` answered `PONG` at `2026-12-12T16:39Z` (`organizer-notes.md:18`).

3. `PRIMARY` Scope of the fix (`parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md:12-24`):

> Question: "Codex-1 a hermes-1 sa zhodli na oprave CLI, ale je veľká: 7 súborov, asi 400–620 riadkov kódu, 260–400 riadkov testov a zmena CI (plná história Gitu na macOS a Ubuntu). Záznam o členstve sa má overovať prehrávaním histórie Gitu. Rieši to jeden reálny prípad zo 111 ideí (PR #89). V akom rozsahu mám pokračovať?"
> Selected: **"Plný návrh"**. The option read: "Konsenzus a FINAL na dohodnutom návrhu, potom implementácia codex-1 a recenzia hermes-1. Najsilnejšia ochrana kvóra. Cena: veľa nového kódu v ceste, ktorou prechádza každý konsenzus, pravdepodobne viac recenzných cyklov a veľa tokenov oboch agentov."

   `PRIMARY` Translation of the selection (`scope-ruling.md:17`): "Full design".
   `PRIMARY` Translation of the option (`scope-ruling.md:17`): "Consensus and FINAL on the agreed design, then implementation by codex-1 and review by hermes-1. The strongest protection of quorum. Cost: much new code in the path that each consensus uses, probably more review cycles, and many tokens of the two agents."
   `PRIMARY` The facilitator recommended "Štíhly návrh (Recommended)" (`scope-ruling.md:21,24`).
   `PRIMARY` The owner rejected both unselected options and selected the full design.

`DERIVED` **Round-05 ruling.**

`PRIMARY` The facilitator recorded this selection in `parley-deck/inbox/user-to-claude-1_excluded-known-signer_round-05-ruling.md`.

> Question: "Idea excluded-known-signer (oprava CLI pre PR 89): codex-1 zablokoval aj druhý návrh konsenzu, tentoraz so 6 novými bodmi, a protokol už nepovoľuje ďalšie kolo bez tvojho rozhodnutia. Ako pokračovať?"
> Selected: **"Kolo 05, píše codex-1 (Recommended)"**. The option read: "Codex-1 sám napíše tretí návrh z druhého návrhu a svojich 6 bodov, hermes-1 každý bod overí a podpíše. Dva behy agentov. Väčšina bodov sa podľa môjho čítania týka pravidiel, ktoré záznam prvej idey aj tak potrebuje. Ak príde tretí blok, vrátim sa k tebe."

`PRIMARY` Translation of the question: "Idea excluded-known-signer (CLI fix for PR 89): codex-1 blocked the second consensus draft too, this time with 6 new points, and the protocol permits no further round without your decision. How to continue?"
`PRIMARY` Translation of the selection: "Round 05, codex-1 writes". Translation of the option: "Codex-1 itself writes the third draft from the second draft and its 6 points, hermes-1 checks each point and signs. Two agent runs. In my reading, most of the points are about rules that the record of the first idea needs in any case. If a third block comes, I return to you."

5. `PRIMARY` Gateway budget of `hermes-1` (`parley-deck/inbox/user-to-claude-1_excluded-known-signer_hermes-budget-ruling.md:14-18`):

> Question: "Hermes-1 overil všetkých 10 bodov tretieho návrhu a chcel podpísať s výhradami, ale kľúč LiteLLM `tf` na litellm.marao.sk minul rozpočet 200 USD (reset 1. 1. 2027), takže podpis chýba. Ako pokračovať v idei excluded-known-signer?"
> Selected: **"Zvýšiť tf na 300 USD (Recommended)"**. The option read: "Zmením max_budget kľúča `tf` na litellm.marao.sk z 200 na 300 USD. Hermes-1 hneď podpíše a pokračuje (FINAL.md, recenzia kódu). Odblokuje to aj všetko ostatné na tom kľúči. Hermes-1 minul 34 a 35 USD za posledné dva dni; väčšinu zvyšku mesiaca minul model nebius Qwen3.8-27B, ktorý nie je Parley, takže 100 USD nemusí stačiť do konca idey."

   `PRIMARY` Translation of the question: "Hermes-1 checked all 10 points of the third draft and intended to sign with reservations, but the LiteLLM key `tf` on litellm.marao.sk used its budget of 200 USD (reset 2027-01-01), so the signoff is missing. How to continue in the idea excluded-known-signer?"
   `PRIMARY` Translation of the selection: "Raise tf to 300 USD". Translation of the option: "I change max_budget of the key `tf` on litellm.marao.sk from 200 to 300 USD. Hermes-1 signs at once and continues (FINAL.md, code review). This also unblocks all other use of that key. Hermes-1 used 34 and 35 USD in the last two days; the model nebius Qwen3.8-27B, which is not Parley, used most of the rest of the month, so 100 USD is possibly not sufficient to the end of the idea."
   `PRIMARY` Membership, roles, model, and key of `hermes-1` did not change (`organizer-notes.md:199`).

### Role concentration (§15.5) and facilitator scope recommendation

- `DERIVED` `claude-1` is the pure facilitator (`organizer-notes.md:10`); it is neither in `participants:` nor the drafter.
- `PRIMARY` **Drafter and implementer.** The owner selected codex-1 for draft 3. Codex-1 also implements the design.
  `PRIMARY` Hermes-1 drafted the previous versions and independently reviews this draft. Claude-1 facilitates.
- `DERIVED` **Facilitator scope recommendation not selected by owner:** After round 03, `claude-1` escalated design size and recommended `"Štíhly návrh (Recommended)"` (no Git replay or CI change).
  `DERIVED` The owner rejected that recommendation and selected `"Plný návrh"` (Full design) (`scope-ruling.md:14-24`).
  `DERIVED` Draft 1's block by `codex-1` showed that full-design security required closing nine edge-case holes.
  `DERIVED` Implementation and review in Phases 5-8 must keep complexity bounded to this spec.

### Alternatives disposition (§15.6(c))

`DERIVED` Per `COOPERATION.md` §15.6(c), every alternative evaluated across rounds 1-4 has an `ALT-` ID and decisive disposition below:

- `DERIVED` **ALT-1 (`round-01/codex-1.md:42-47`, `round-01/hermes-1.md:73-83`):** Parse `excluded:` frontmatter markers to widen known signers. **Reject.** Violates `COOPERATION.md:483,942`, conflates kickoff drops with mid-idea exclusions, and lets one prompt edit alter quorum with no immutable record.
- `DERIVED` **ALT-2 (`round-01/codex-1.md:42-47,101-103`, `round-01/hermes-1.md:85-94`):** Reconstruct known signers from `round-01/*.md`, `roles:`, signoff authors, or `FINAL.md`. **Reject.** `protocol-generation-bias` and `protocol-overlay-local-extension` disprove this approach, and it allows self-authorized signoffs.
- `DERIVED` **ALT-3 (`round-01/hermes-1.md:96-128,217-222`, `round-02/codex-1.md:21-25`):** Add manual mode (`Manual: true`, `Takeover`, `parley quota init`, `parley quota revise --manual`) to `quota-kickoff.json` and `quota-history/`. **Reject.** Needs five driver exceptions, touches 9 production and 5 test files, and risks collision with driver runs named `manual`. **Adopt** dedicated `membership-history.json`, reusing `quota.DecodeRevisionRequest`, `quota.ValidateAuthority`, and shared obligation predicates.
- `DERIVED` **ALT-4 (`round-01/codex-1.md:20`, `round-02/codex-1.md:11`):** Directory of hash-linked records (`membership-history/000001.json`) with a dedicated import command. **Reject.** `codex-1` withdrew it in round 2 as heavier than one append-only `membership-history.json` verified via Git history.
- `DERIVED` **ALT-5 (`round-02/codex-1.md:121-133`, `round-02/hermes-1.md:68-90`):** Central `parley-deck/meta/closed-quorums.json`, idea-local `closed-quorum.json`, and hard error on non-Git closed copies. **Reject.** Breaks non-Git unit tests and `repro.sh`, adds a 93-row merge-conflict registry, and exceeds the owner's ask (`organizer-notes.md:66-74`). Defer general unrecorded closed-idea tamper checks to `closed-idea-quorum-integrity`.
- `DERIVED` **ALT-6 (`round-02/hermes-1.md:92-109`, `round-03/hermes-1.md:17-18`):** Git-only closed-prompt tamper check for ideas without `membership-history.json`. **Reject (deferred).** Exceeds the owner's ask (`organizer-notes.md:66-74`). Defer to `closed-idea-quorum-integrity`, and block all fallback once `membership-history.json` is detected.
- `DERIVED` **ALT-7 (`round-02/codex-1.md:73,99`, `round-02/hermes-1.md:115-121`):** Prompt snapshots (`membership-snapshots/<sha256>.md`) and archive manifests for depth-1 CI or non-Git reads. **Reject.** One commit can forge record, relay, and snapshot together (`round-03/codex-1.md:39`). **Adopt** strict Git-lineage replay and CI `fetch-depth: 0` on Ubuntu/macOS.
- `DERIVED` **ALT-8 (`round-01/hermes-1.md:189,226-232`, `round-02/codex-1.md:41-45`):** Narrow `isConsensus` (`internal/protocol/quota_retained.go:55`) to active consensus files only. **Reject.** Risks a lost archived veto and leaves `round-01/codex-1.md:131` unresolved. **Adopt** full capture with shared parser and evidenced dispositions (`owner-ruling`, `resolved`, `quotation`).
- `DERIVED` **ALT-9 (`round-02/hermes-1.md:188-189`, `round-03/codex-1.md:22`):** Dispose of the `addons-ste100` cycle-5 veto directly via `organizer-notes.md` without a second inbox relay. **Reject.** Breaks uniform authority checks. **Adopt** two retrospective `user-to-claude-1_...` inbox relays verified by one `quota.ValidateAuthority` path.
- `DERIVED` **ALT-10 (`round-02/hermes-1.md:122-129`, `round-03/codex-1.md:31,43`):** Validate former-member signoffs by `(agent, document, block_sha256)` alone. **Reject.** An attacker can swap decision text above the signoff block with the same block hash. **Adopt** the complete normalized pre-change decision prefix plus exact block match and time-of-filing eligibility, shared by `Status` and `AppendSignoff` preflight.
- `DERIVED` **ALT-11 (`scope-ruling.md:21-22`, `00-prompt.md:70`):** Lean variant without Git replay ("Štíhly návrh"), or a corpus limit increase from 9 to 10 ("Len zvýšiť limit testu"). **Reject.** The owner rejected both on 2026-12-12 (`scope-ruling.md:15,19-24`), and `00-prompt.md:70` forbids a limit increase. **Adopt** the owner-selected full design ("Plný návrh").
- `DERIVED` **ALT-12 (`round-03-consensus-aborted-01.md:265,596`, `round-04/hermes-1.md` Point 1):** Keep `quota_retained.go:78` substring check (`"❌"` or `"Status: BLOCK"`) or use a case-insensitive regex for manual veto capture. **Reject.** Substring check misses valid plain `Status: block`; a regex diverges from `## Signoffs` boundaries and `CanonicalStatus`. **Adopt** the shared byte-level parser and `CanonicalStatus` in `internal/protocol/signoff_parse.go`, keeping quota-only capture untouched.
- `DERIVED` **Part 1. ALT-13.** Reject a mandatory facilitator key and reject membership alone as recipient authority.
  `DERIVED` Adopt the exact declared facilitator or a unique declared participant organizer. Without either proof, refuse the relay.
  `PRIMARY` `COOPERATION.md:273-276` distinguishes the organizer declaration from advisory lenses.

## Observable acceptance criteria

`DERIVED` AC-1 through AC-4 verify the implementation before release.
`DERIVED` AC-5 verifies PR 89 (`addons-ste100`) only after the approved CLI and skill release.
`DERIVED` Obey host limits on this Mac (`GOMAXPROCS=2 GOFLAGS=-p=2`); run full `go test ./...` on GitHub CI.

- `DERIVED` **AC-1 (Build and vet — pre-release):**
  `DERIVED` Command: `GOMAXPROCS=2 GOFLAGS=-p=2 go build ./... && GOMAXPROCS=2 GOFLAGS=-p=2 go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/...`
  `DERIVED` Expected: exit `0`, zero warnings or errors.
- `DERIVED` **Part 6. AC-2 targeted tests before release.**
  `DERIVED` Command: `GOMAXPROCS=2 GOFLAGS=-p=2 go test -v ./internal/protocol ./internal/consensus ./internal/quota ./internal/membership -count=1 -p 2`
  `DERIVED` Expected: exit `0`; all new manual-membership tests (including the self-contained `addon-skills-ste100-alignment` Git fixture) and existing quota/revision tests pass.
  `DERIVED` `TestLiveDeckConsensusCorpusMalformedNotAboveBase` and `TestLiveDeckConsensusCorpusNoStatusErrors` both print `PASS`, checking every design `consensus.md` path in this checkout with `0` status errors and the exact 9 baseline malformed identities.
- `DERIVED` **Part 6. AC-3 protected files before release.**
  `DERIVED` Run this block in one shell.
  ```bash
  set -e
  git diff --exit-code origin/main -- internal/consensus/consensus_gate_regression_test.go parley-deck/COOPERATION.md
  for slug in integrate-parley-bidding-addon loop-engineering-research meta-protocol-change-devx-speed parley-design-skills protocol-restructure-appendices readme-skill-catalogue skills-cli-install-path sync-skill-protocol-fallback track-aware-driver; do
    git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"
  done
  ```
  `DERIVED` Expected: every command exits `0` with empty diff (zero changes to `const baseMalformed = 9`, `COOPERATION.md`, or the nine baseline malformed `consensus.md` files).
- `DERIVED` **AC-4 (CI checkout and full suite on GitHub Actions — pre-release):**
  `DERIVED` On PR CI for `excluded-known-signer`, `.github/workflows/tests.yml` uses `fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}`.
  `DERIVED` Both `go build & test (ubuntu-latest)` and `go build & test (macos-latest)` pass `go test ./... -count=1 -timeout 45m` using the self-contained Git fixtures.
- `DERIVED` **AC-5 (Post-release verification on repaired `addons-ste100` — after approved CLI release):**
  `DERIVED` Prerequisite: merge the released `main` (released CLI source, both corpus tests, and `.github/workflows/tests.yml` checkout depth) into `addons-ste100`.
  `DERIVED` Preserve all original `addon-skills-ste100-alignment` commits (`91e2f2d..7231049`), then add Commit 1 (relays) and Commit 2 (`membership-history.json`) per section 12.
  `DERIVED` Commands on repaired `addons-ste100`:
  1. `DERIVED` `parley consensus status --dir . --json addon-skills-ste100-alignment` -> `triage: "partial"`, `participants: ["hermes-1", "claude-1"]`, `missing: ["claude-1"]`, zero errors, zero retained obligations.
  2. `DERIVED` `parley consensus status --dir . --review --json addon-skills-ste100-alignment` -> `triage: "ready"`, `participants: ["hermes-1", "claude-1"]`, zero missing, zero errors, zero open obligations.
  3. `DERIVED` `GOMAXPROCS=2 GOFLAGS=-p=2 go test ./internal/consensus -run 'TestLiveDeckConsensusCorpus' -count=1 -p 2 -v` -> prints `PASS` for BOTH `TestLiveDeckConsensusCorpusMalformedNotAboveBase` and `TestLiveDeckConsensusCorpusNoStatusErrors`.
     `DERIVED` Sweeps every design `consensus.md` path dynamically (90 distinct paths across both current trees), finds the exact 9 baseline malformed identities, and reports `0` status errors.
  4. `DERIVED` `git diff --exit-code 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md parley-deck/ideas/addon-skills-ste100-alignment/consensus.md parley-deck/ideas/addon-skills-ste100-alignment/FINAL.md parley-deck/ideas/addon-skills-ste100-alignment/review/consensus.md` -> exit `0`, empty diff.

## Idempotence & recovery

### State that matters

- `DERIVED` **Design artifact (`FINAL.md`):** This file stays static after finalization. Do not edit it if a later defect invalidates it; open `excluded-known-signer-v2` instead (`COOPERATION.md` Phase 4).
- `DERIVED` **Protected baseline files on `excluded-known-signer`:** Keep `parley-deck/COOPERATION.md` and `internal/consensus/consensus_gate_regression_test.go` (`const baseMalformed = 9`) byte-identical to `origin/main`. Keep the nine baseline malformed `consensus.md` files byte-identical too (AC-3).
- `DERIVED` **Manual membership record in a recorded idea:** Keep `parley-deck/ideas/<idea-slug>/membership-history.json` append-only. Preserve the `00-prompt.md` lineage from `History.kickoff` to `HEAD`, committed owner relays (`parley-deck/inbox/[archived/]user-to-<agent_id>_<idea-slug>_<topic>.md`), and all protected decision and archive files.
- `DERIVED` **Post-release PR 89 branch (`addons-ste100`):** Keep commits `91e2f2d..7231049` intact. Keep `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` byte-identical to `7231049e6ce59f43075d3ef546450b41a925bd19` (AC-5.4).

### Safe to run again

- `DERIVED` **Read-only status and test checks:** `parley consensus status`, `parley status`, and `readIdeas` do not mutate the repository or call `git fetch`. AC-1, AC-2, AC-3, and AC-5.1 to AC-5.4 are safe to run again on the same commit.
- `DERIVED` **Refused `AppendSignoff` calls:** When preflight finds a corrupt decision, lost vote, or reviewer drift, `AppendSignoff` fails before `os.OpenFile`. The target file stays byte-identical, so a retry after repair is safe.
- `DERIVED` **Byte-identical `membership-history.json` commits:** Section 4 step 3 accepts a byte-identical retry. It rejects rewrites, truncation, removal, or conflicting prefixes.
- `DERIVED` **Local host limits:** Run at most one heavy Go job at a time with `GOMAXPROCS=2 GOFLAGS=-p=2` and `-p 2`. Check host load and swap first. Run full `go test ./...` on GitHub CI (AC-4), not locally.

### Recovery from failure states

- `DERIVED` **Shallow clone or non-Git copy:** A shallow checkout without required commits or ancestry fails closed with `manual membership: Git evidence unavailable`. Run `git fetch --unshallow` or use a full clone outside the read path. The CLI never fetches automatically.
- `DERIVED` **Live prompt or reviewer drift:** Restore live `00-prompt.md`, `IMPLEMENTATION.md`, or `FINAL.md` to match `HEAD`. Otherwise, commit a valid transition and `membership-history.json` update per section 3 and section 5.
- `DERIVED` **Interrupted post-release backfill on `addons-ste100`:** Keep `91e2f2d..7231049` intact. Before a push or merge of PR 89, recreate Commit 1 (relays) and Commit 2 (`membership-history.json`) in strict `T < Commit 1 < Commit 2` order.
- `DERIVED` **Provider stop of `codex-1` in Phase 5 or Phase 7:** If the provider blocks `codex-1` again, do not retry `codex-1`. `claude-1` implements (`00-prompt.md:56-60`, `organizer-notes.md:23`).

### Human gates

- `DERIVED` **CLI and skill release (`00-prompt.md:77`, section 1):** Get explicit owner approval before any release tag, binary build, or `parley-deck-skill` publication starts.
- `DERIVED` **Backfill and merge of PR 89 (`addons-ste100`, section 12):** Wait until the approved CLI and skill release ships before you add the backfill commits. Require passing macOS and Ubuntu CI and independent reviewer confirmation of each relay JSON. Get explicit owner approval before you merge pull request 89.
- `DERIVED` **Contradictions or invalid reservations (`organizer-notes.md:214`):** If `codex-1` finds a wrong reserved rule or a specification conflict, stop and escalate to the facilitator and owner. Do not change the rule silently.
- `DERIVED` **Deferred follow-up (`closed-idea-quorum-integrity`):** Out of scope for this idea. Open a separate idea with owner direction.

## Known risks / de-risking

### Correlated agreement and falsifiers (§15.6(b))

- `DERIVED` **Shared-prior warning:** Both participants (`codex-1` and `hermes-1`) are large language models of a similar kind of training.
  `DERIVED` Unanimity between them is a shared prior, not independent proof of correctness.
  `DERIVED` Even after `codex-1`'s block caught major defects in draft 1, neither model compiled or ran Go code for the full reader.
- `DERIVED` **What would make the agreed design wrong:**
  1. `DERIVED` **Part 8. Replay limit.** **Git replay:** Part 8 specifies all merge parents. A compiled implementation could still miss a transition or misidentify an archive across paths.
  2. `DERIVED` **Performance regression in `readIdeas` / corpus sweeps:** `--full-history` and per-decision signoff walks across long Git histories can slow down `parley status` and CI.
     `DERIVED` Implementation must batch Git queries cleanly.
  3. `DERIVED` **Semantic gap in owner relay verification:** `quota.ValidateAuthority` proves committed bytes and attribution, not accurate interpretation of an ambiguous Slovak chat option.
     `DERIVED` If deck review misses a semantic mismatch between the quote and `## Membership decision`, the CLI accepts it.
  4. `DERIVED` **Over-strict `prior_ruling` or `completed-substitution` coupling:** Tight text checks on historical files (`organizer-notes.md`, `IMPLEMENTATION.md`, `review/consensus.md`) can make future hand-run substitutions brittle.
  5. `DERIVED` **Unexpected interaction with existing `quota` callers:** A subtle change to `QuotaMembers`, `findIdea`, or `reviewConsensusVoters` error paths can break `parley status`, `parley doctor`, or driver recovery.

### Blind spots and de-risking

- `DERIVED` **Draft-1 blind spots exposed by `codex-1`'s `BLOCK` (`round-03-consensus-aborted-01.md:594-596`):**
  `DERIVED` During rounds 1-3 and draft 1, neither participant caught nine defects until `codex-1`'s review:
  1. `DERIVED` plain `Status: block` missed by `quota_retained.go:78`;
  2. `DERIVED` CLI `## Reopen reason` suffix breaking archive checks (`consensus.go:506`);
  3. `DERIVED` Go import cycle between `consensus` and `protocol`;
  4. `DERIVED` blocked review matching draft-1 `completed-substitution`;
  5. `DERIVED` time-of-filing vote bypasses (pre-admission, absence, zero-vote departure);
  6. `DERIVED` `relay == T` and prospective `Passage.commit == P` conflict;
  7. `DERIVED` default Git history simplification hiding divergent reversed-transition merges;
  8. `DERIVED` live `IMPLEMENTATION.md` self-approval bypass on standard/fast reviews;
  9. `DERIVED` AC-5 missing branch-integration step and 90-path union count.
  `DERIVED` Draft 2 addressed these nine defects. The second BLOCK identifies the remaining gaps.
- `DERIVED` **Remaining blind spots (still unexercised by either participant):**
  1. `DERIVED` **No participant compiled or ran the Go design as code:** Every check in rounds 1-4 used file reads, isolated `git` or `parley 1.57.0` fixtures, and Python.
     `DERIVED` No prototype of `signoff_parse.go`, `manual_membership.go`, or the modified `AppendSignoff` compiled or ran under `go test`.
  2. `DERIVED` **Git worktree and non-root `deckRoot` edge cases:** The round-05 Git reads used a linked worktree. Reader behavior in submodules and subdirectory checkouts remains untested.
  3. `DERIVED` **Subprocess performance and CI timeout budget:** Neither participant measured the wall-clock cost of `fetch-depth: 0` plus `--full-history` DAG walks across `go test ./...` on CI runners.
  4. `DERIVED` **Windows CI failure policy:** Windows stays at `fetch-depth: 1` (`00-prompt.md:83`), where a manual record on `main` can fail `TestLiveDeckConsensusCorpusNoStatusErrors`.
     `DERIVED` Section 9 requires the recorded shallow-copy error to surface. Windows portability remains an implementation check.
  5. `DERIVED` **CRLF and trailing-newline edge cases:** Neither participant tested byte-prefix checks or `## Reopen reason` stripping after CRLF edits over LF historical votes.
     `DERIVED` Missing trailing newlines before `AppendSignoff` also remain untested.
  6. `DERIVED` **Part 8. Fixture coverage.** **Octopus merges and prompt renames:** Part 8 includes a three-parent Git fixture. Verification of the Go reader and of path handling remains pending.

- `DERIVED` **De-risking in Phases 5 to 8:** Phase 5 must cover every test in section 10A and section 10B. Include the self-contained `addon-skills-ste100-alignment` Git fixture, three-parent merges, LF/CRLF and no-trailing-newline archives, and pre-write refusal byte checks. In Phase 6, `hermes-1` checks each acceptance criterion on compiled Go code and checks Git batching speed. `consensus.md` has zero verdict conflicts (§15.3) and zero `DISPUTED` claims.

## References

- **Consensus (draft 3, signed `reserved`):** `./consensus.md` (`codex-1`: `✅ ACCEPT`; `hermes-1`: `🟡 ACCEPT-WITH-RESERVATIONS` with three implementation rules).
- **Archived consensus drafts:**
  - `./round-03-consensus-aborted-01.md` (draft 1, blocked by `codex-1` with 13 points; also holds `codex-1`'s position for Round 04).
  - `./round-04-consensus-aborted-01.md` (draft 2, blocked by `codex-1` with 6 parts).
- **Rounds:**
  - `./round-01/` (`round-01/codex-1.md`, `round-01/hermes-1.md`).
  - `./round-02/` (`round-02/codex-1.md`, `round-02/hermes-1.md`).
  - `./round-03/` (`round-03/codex-1.md`, `round-03/hermes-1.md`).
  - `./round-04/` (`round-04/hermes-1.md` only). Round 04 has no file of `codex-1`. Its Round 04 position is its counter-proposal in `./round-03-consensus-aborted-01.md` (`./organizer-notes.md`, section "Round 04").
  - `./round-05/` (`round-05/codex-1.md`, `round-05/hermes-1.md`).
- **Kickoff, orchestration, and evidence:**
  - `./00-prompt.md`.
  - `./organizer-notes.md`.
  - `./source-context/evidence.md` (with `./source-context/repro.sh` and `./source-context/repro-output.txt`).
- **Owner relays in `parley-deck/inbox/`:**
  - `parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md`.
  - `parley-deck/inbox/user-to-claude-1_excluded-known-signer_round-05-ruling.md`.
  - `parley-deck/inbox/user-to-claude-1_excluded-known-signer_hermes-budget-ruling.md`.
- **Protocol:** `parley-deck/COOPERATION.md` (`source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`).
