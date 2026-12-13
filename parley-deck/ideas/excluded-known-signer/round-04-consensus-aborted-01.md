---
idea: excluded-known-signer
drafted-by: hermes-1
draft: 2
date: 2026-12-12
---

`PRIMARY` `parley protocol packet --dir . --phase 3 --track deliberation --idea excluded-known-signer` returned `context_mode: full` and zero `fallback_reason`.
`PRIMARY` Both `source_sha256` and `packet_sha256` equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`PRIMARY` `parley --version` returned `parley 1.57.0`.

## User direction

`PRIMARY` The owner answered two questions in `parley-deck/ideas/excluded-known-signer/00-prompt.md:47-60`.
`PRIMARY` The owner answered one scope question in `parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md:10-24`.
All three answers appear verbatim below with their translations:

1. Resolution of pull request 89 (`00-prompt.md:51-54`):

> Question: how to resolve the failing test on pull request 89. Answer: "Oprava v CLI (Recommended)".
> Translation: "Fix in the CLI (recommended)."

   Option summary (`00-prompt.md:54`): pull request 89 stays open until the CLI fix ships and passes verification.
   A new Parley idea makes an excluded participant a known signer in a hand-run idea.
   The first idea keeps its protocol-compliant record.

2. Implementer selection (`00-prompt.md:56-60`):

> Question: who implements the new idea, because the provider stopped codex-1 with a safety block earlier on that day. Answer: "Skúsiť codex-1".
> Translation: "Try codex-1."

   Option summary (`00-prompt.md:59-60`): the facilitator runs one readiness test for `codex-1`.
   If `codex-1` answers, `codex-1` implements and `hermes-1` reviews.
   If the provider blocks `codex-1` again, `claude-1` implements without a retry.
   `PRIMARY` `codex-1` answered `PONG` at `2026-12-12T16:39Z` (`organizer-notes.md:18`).

3. Scope of the fix (`parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md:12-24`):

> Question: "Codex-1 a hermes-1 sa zhodli na oprave CLI, ale je veľká: 7 súborov, asi 400–620 riadkov kódu, 260–400 riadkov testov a zmena CI (plná história Gitu na macOS a Ubuntu). Záznam o členstve sa má overovať prehrávaním histórie Gitu. Rieši to jeden reálny prípad zo 111 ideí (PR #89). V akom rozsahu mám pokračovať?"
> Selected: **"Plný návrh"**. The option read: "Konsenzus a FINAL na dohodnutom návrhu, potom implementácia codex-1 a recenzia hermes-1. Najsilnejšia ochrana kvóra. Cena: veľa nového kódu v ceste, ktorou prechádza každý konsenzus, pravdepodobne viac recenzných cyklov a veľa tokenov oboch agentov."

   Translation of the selection (`scope-ruling.md:17`): "Full design".
   Translation of the option (`scope-ruling.md:17`): "Consensus and FINAL on the agreed design, then implementation by codex-1 and review by hermes-1. The strongest protection of quorum. Cost: much new code in the path that each consensus uses, probably more review cycles, and many tokens of the two agents."
   `PRIMARY` The facilitator recommended "Štíhly návrh (Recommended)" (`scope-ruling.md:21,24`).
   The owner rejected both unselected options and selected the full design.

## Resolution of the blocked first draft

`PRIMARY` `codex-1` signed `❌ BLOCK` on consensus draft 1 (`round-03-consensus-aborted-01.md:593-596`).
Its counter-proposal splits into **13 numbered points** in `round-04/hermes-1.md`.
`DERIVED` `hermes-1` checked all 13 points against the codebase, Git history, and temporary fixtures under `/tmp`.
Twelve points are accepted as written, and one point (Point 7) is refined for prompts that omit `facilitator:`.
All first-draft `[CHECK FIRST — codex-1]` marks where `codex-1` did not object are removed.
Only text new in draft 2 carries `[CHECK FIRST — codex-1]`.

1. **Point 1 — Plain `Status: block` veto capture:** **Accept as written.**
   `PRIMARY` `internal/protocol/quota_retained.go:78` checks only `"❌"` or `"Status: BLOCK"`.
   `PRIMARY` `parley 1.57.0` on a `/tmp` fixture returned `triage: "blocked"` with zero errors for plain `Status: block`.
   Changed sections: 6, 7, 10B.
2. **Point 2 — CLI reopen archive suffix (`## Reopen reason`):** **Accept as written.**
   `PRIMARY` `internal/consensus/consensus.go:506` appends `\n\n## Reopen reason\n\n<reason>\n`.
   `PRIMARY` `parley consensus reopen` in `/tmp` and `protocol-generation-bias/round-03-consensus-aborted-01.md:245` confirm that exact suffix.
   Changed sections: 6, 7, 10B.
3. **Point 3 — Shared signoff byte parser below package `consensus`:** **Accept as written.**
   `PRIMARY` `internal/consensus/consensus.go:17` imports `internal/protocol` and `:569-575` reads from a path, so `internal/protocol` cannot call `consensus.parseDocument`.
   Changed sections: 4, 6, 7, 9.
4. **Point 4 — `completed-substitution` requires an accepted closing review:** **Accept as written.**
   `PRIMARY` On `addons-ste100`, `4425038:review/consensus.md` has `outstanding_agreed_fixes: 2` and a `❌ BLOCK` signoff by `claude-1`.
   `PRIMARY` `7231049:review/consensus.md` has `outstanding_agreed_fixes: 0`, `blocked: false`, and `✅ ACCEPT` from `hermes-1` and `claude-1` beside completed `IMPLEMENTATION.md`.
   Changed sections: 4, 10B, 12.
5. **Point 5 — Vote eligibility at first appearance (returns and zero-vote departures):** **Accept as written.**
   `PRIMARY` `internal/consensus/consensus.go:675-676` checks only final `known`.
   That left pre-admission votes, absence-period votes, and post-departure votes after a zero-vote departure unchecked in draft 1.
   Changed sections: 4, 6, 8, 10B.
6. **Point 6 — Strict commit order for `T`, `relay`, `P`, and evidence; prospective prompt bytes:** **Accept as written.**
   `PRIMARY` On `addons-ste100`, `git merge-base --is-ancestor` confirms `fcc759a < 4425038 < 7231049`.
   Deriving prospective prompt bytes from `T` avoids a `Passage` that references `P`.
   Changed sections: 2, 3, 4, 5, 8, 10A, 12.
7. **Point 7 — Relay recipient matched to facilitator at ruling `[CHECK FIRST — codex-1]`:** **Refined (exact fallback when `facilitator:` is omitted).**
   `PRIMARY` Across `parley-deck/ideas/*/00-prompt.md`, 12 of 110 prompts declare `facilitator:` (including `addons-ste100` at `91e2f2d..7231049`).
   `PRIMARY` 98 of 110 prompts omit `facilitator:` (`internal/protocol/facilitator.go:52-62`).
   Exact rule: when `00-prompt.md` at the ruling commit declares `facilitator: <id>`, require relay filename `<agent>` and `to:` to equal `<id>`.
   When `facilitator:` is absent at the ruling commit, require `<agent>` and `to:` to belong to `current` at that commit (`Change.before` for membership changes).
   Reject any other recipient with `manual membership: invalid owner authority`.
   Changed sections: 3, 4, 5, 10A.
8. **Point 8 — Full-history merge comparison of parent transition lists:** **Accept as written.**
   `PRIMARY` In a `/tmp` merge fixture (`e249888`) with divergent reversed transitions and equal final prompts, default `git log -- <path>` hid `branch-a`.
   `PRIMARY` `git log --full-history -- <path>` surfaced all five commits.
   Changed sections: 4, 5, 8, 10A.
9. **Point 9 — Pinned implementer for recorded standard and fast reviews:** **Accept as written.**
   `PRIMARY` In a `/tmp` `standard`-track fixture with only the implementer's signoff, editing worktree `IMPLEMENTATION.md` flipped `parley consensus status --review` from `partial` to `ready`.
   `PRIMARY` `internal/consensus/consensus.go:161-169,855-890` and `internal/protocol/implementer.go:136-183` read live disk files.
   Changed sections: 4, 8, 9, 10B.
10. **Point 10 — Exact JSON syntax/trailing-data and key diagnostics:** **Accept as written.**
    `PRIMARY` Draft 1 left `<field>` undefined for syntax and trailing-byte failures (`internal/quota/history.go:193-207`).
    Use literal `manual membership: invalid field <record>` for invalid syntax or trailing bytes, and report the exact key for duplicate, unknown, or wrong-case keys.
    Changed sections: 2, 8, 10A.
11. **Point 11 — Correct CLI verb `parley consensus signoff`:** **Accept as written.**
    `PRIMARY` `internal/app/app.go:565` and `parley consensus --help` define `signoff`, not `append`.
    Changed section: 1.
12. **Point 12 — Pre-release vs. post-release AC-5 sequence, dynamic path count, and fixture:** **Accept as written.**
    `PRIMARY` `addons-ste100` at `7231049` lacks `manual_membership_test.go`.
    `PRIMARY` The union of `24b0551` (89 paths) and `7231049` (89 paths) contains 90 distinct design `consensus.md` paths.
    Changed sections: 10B, 11, 12.
13. **Point 13 — `--exit-code` diffs, nine-slug AC-3 check, and bounded local Go flags:** **Accept as written.**
    `PRIMARY` `git diff --exit-code` exited `0` on `COOPERATION.md`, `consensus_gate_regression_test.go`, and all nine baseline malformed files.
    `PRIMARY` `sysctl vm.swapusage` showed `7800.56M` swap used on this host.
    Changed section: 11.

## Agreed decisions

`DERIVED` This section defines the complete v1 specification for implementation.
Items tagged **[CHECK FIRST — codex-1]** mark text new in consensus draft 2 (the Point 7 fallback rule).

### 1. Scope, protocol impact, and release rule

- `DERIVED` Use one append-only file (`parley-deck/ideas/<slug>/membership-history.json`) per hand-run idea that changes membership.
- `DERIVED` Leave `quota-kickoff.json` and `quota-history/` untouched for driver-run ideas.
  Preserve all existing quota behavior, errors, pending states, and tests (`00-prompt.md:67`).
- `DERIVED` Add zero new CLI subcommands in v1.
  Publish relays and `membership-history.json` through normal deck review.
  Existing commands (`parley consensus status`, `parley consensus signoff`, `parley consensus finalize`, `parley status`) read and enforce the record (`internal/app/app.go:561-572`).
- `PRIMARY` `parley-deck/COOPERATION.md:482-483,803,811,942-943` already state the membership rule.
  Immutable history supplies known signers, current `participants:` supplies required signers, and kickoff drops never become known signers.
  `excluded:` markers never derive membership.
  `DERIVED` Make zero edits to `parley-deck/COOPERATION.md`.
- `DERIVED` **Release rule (`00-prompt.md:77`):** The owner approves a release before it starts.
  A CLI release also ships the skill package (`parley-deck-skill`).
  No release runs in this idea without explicit owner approval.

### 2. Record schema and field rules (`parley-deck/ideas/<slug>/membership-history.json`)

`DERIVED` Store the record at the fixed idea-relative path `parley-deck/ideas/<slug>/membership-history.json`.
Use this exact version-1 JSON schema (`?` denotes an optional field; `[]` denotes a JSON array; `id` denotes an agent ID):

```text
History     = {version, idea, kickoff, changes: [Change], dispositions: [Disposition]}
Change      = {before: [id], after: [id], authority: Authority, prior_ruling?: Passage, admissions: [Admission]}
Authority   = {path, commit, blob, sha256, quote}
Admission   = {agent, kind, evidence: [Passage]}
Passage     = {commit, path, text}
Disposition = {id, kind, rationale, evidence: [Passage], authority?: Authority}
```

`DERIVED` Enforce these exact field rules:

1. `History.version`: integer, must equal `1`.
2. `History.idea`: string, must equal the idea directory slug and `00-prompt.md` `idea:`.
3. `History.kickoff`: full lowercase hex Git commit ID (`^(?:[a-f0-9]{40}|[a-f0-9]{64})$`, `internal/quota/authority.go:27`).
   It identifies the first accepted post-readiness `00-prompt.md` commit on the idea lineage.
4. `History.changes`: required non-empty JSON array of `Change` objects.
5. `History.dispositions`: required JSON array of `Disposition` objects (empty `[]` is valid).
6. `Change.before` and `Change.after`: required non-empty ordered arrays of unique valid agent IDs (`internal/protocol/quota_manual.go:121`: `^[A-Za-z0-9][A-Za-z0-9._-]*$`).
   Reject no-op transitions where `before` equals `after` in elements and order.
7. `Change.authority`: required `Authority` object.
8. `Change.prior_ruling`: optional `Passage` object.
   Require `prior_ruling` for every retrospective change (`T < relay < P`), with `prior_ruling.commit <= T` on the accepted idea lineage.
   Allow omission for prospective changes (`relay < T == P`).
9. `Change.admissions`: required JSON array of `Admission` objects (empty `[]` is valid when no agent joins).
10. `Authority`: required fields `path`, `commit`, `blob`, `sha256`, `quote`.
    `commit` and `blob` must be 40-char or 64-char lowercase hex Git object IDs.
    `sha256` must be 64 lowercase hex characters.
    `quote` must be non-empty after trim.
11. `Admission`: required fields `agent` (valid agent ID), `kind` (`"catch-up"` or `"completed-substitution"`), and `evidence` (non-empty array of `Passage` objects).
12. `Passage`: required fields `commit` (full 40-char or 64-char lowercase hex Git commit ID), `path`, and non-empty `text`.
13. `Disposition`: required fields `id` (`obligation-<64 lowercase hex>`), `kind` (`"owner-ruling"`, `"resolved"`, or `"quotation"`), non-empty `rationale`, and non-empty `evidence` (`[Passage]`).
    `authority` (`Authority`) is optional and is required when `kind == "owner-ruling"`.
14. **Strict JSON decode:** Reuse `quota.DecodeRevisionRequest` (`internal/quota/history.go:193-211,376-400`) with a raw JSON token walker that enforces exact lowercase keys and captures key names.
    Reject invalid JSON syntax, non-object root, or trailing bytes with literal `manual membership: invalid field <record>`.
    Reject duplicate keys, unknown keys, wrong-case aliases (such as `"Idea"`), or missing/invalid fields with `manual membership: invalid field <exact-key>`.
15. **Path safety:** Require clean, slash-normalized, deck-relative paths (`filepath.ToSlash(filepath.Clean(p)) == p`) without `..` escapes.
    Require regular Git blobs (mode `100644` or `100755`, never symlink `120000`).
    Restrict `Passage.path` to `parley-deck/ideas/<slug>/`.
    Restrict `Authority.path` to `parley-deck/inbox/user-to-<agent>_<slug>_<topic>.md` or `parley-deck/inbox/archived/user-to-<agent>_<slug>_<topic>.md`.
16. **Frontmatter duplicate check:** Reject duplicate authority frontmatter keys in `00-prompt.md` (`idea`, `participants`, `track`, `facilitator`, `implementer`).
    Also reject duplicate `implementer` or `drafted-by` keys in committed `IMPLEMENTATION.md` and `FINAL.md` when read for review voters.
    Ignore display-only `excluded:` and `implementer_reassigned:` markers as membership authority (`COOPERATION.md:483`).
17. **Derived data only:** Derive initial roster, effective track, transition prompts (from `parentTree` and `T`), historical votes, and retained obligations from Git trees.
    Store no duplicate prompt snapshots (`membership-snapshots/`) and no duplicate inventories in `membership-history.json`.

### 3. Owner relay format and verification

`DERIVED` The facilitator who received the owner's chat answer files `parley-deck/inbox/user-to-<agent>_<slug>_<topic>.md`:

1. **Frontmatter:** Require `from: user`, matching `to: <agent>`, `idea: <slug>`, and actual filing `date: YYYY-MM-DD`.
   Never backdate a retrospective relay (`round-03/codex-1.md:70`, `round-03/hermes-1.md:197`).
2. **Body and attribution:** State the relay attribution (`Relayed by the owner's Claude Code session` for the first idea).
   Preserve the available verbatim question, selected answer, and selected option text inside one labelled blockquote.
   Never reconstruct a missing verbatim question.
   For a retrospective relay, cite the earlier committed decision record.
3. **Structured decision block (outside the blockquote):**
   - For a membership relay, include one fenced JSON object under `## Membership decision`:
     ```text
     {"idea": "<slug>", "before": ["<id>", ...], "after": ["<id>", ...], "admissions": [{"agent": "<id>", "kind": "<kind>"}]}
     ```
   - For a veto relay, include one fenced JSON object under `## Veto decision`:
     ```text
     {"idea": "<slug>", "id": "obligation-<hex>"}
     ```
   - Never place generated JSON inside the owner's blockquote.
4. **Reader verification of `Authority`:**
   - Validate path, commit, blob, SHA-256, `from: user`, `idea`, and verbatim `quote` with `quota.ValidateAuthority` (`internal/quota/authority.go:39-62,91-110`).
   - Enforce the stricter path pattern (`parley-deck/inbox/[archived/]user-to-<agent>_<slug>_<topic>.md`) and verify `<agent>` matches frontmatter `to:`.
   - **Relay recipient at ruling `[CHECK FIRST — codex-1]`:** Read `00-prompt.md` at the ruling commit.
     Use `relay.commit` for prospective changes and `prior_ruling.commit` for retrospective changes.
     For a veto `owner-ruling` disposition, use `authority.commit` (or the earliest cited ruling commit when retrospective).
     - If `00-prompt.md` at that ruling commit declares `facilitator: <id>` (`internal/protocol/facilitator.go:52-62`), require `<agent>` and `to:` to equal `<id>`.
     - If `00-prompt.md` omits `facilitator:`, require `<agent>` and `to:` to belong to `current` at that commit (`Change.before` for a membership change).
     - Reject any mismatched recipient with `manual membership: invalid owner authority`.
   - Require one labelled blockquote for the selected answer and option, and match `Authority.quote` verbatim inside it.
     Reject a `quote` confined to the question text or to an unselected option.
   - Decode the fenced JSON block strictly with exact lowercase keys and no duplicate, unknown, or trailing data.
     Match every field against `Change` (`idea`, ordered `before`, ordered `after`, exact `admissions`) or `Disposition` (`idea`, `id`).
   - **Commit chronology (`<` denotes strict ancestry on the accepted idea lineage):**
     Let `T` identify the roster transition commit.
     Let `P` identify the commit that first publishes that `Change` or `Disposition` entry in `membership-history.json`.
     - Require `Authority.commit < P` for every `Change` and every `owner-ruling` `Disposition`.
     - For a prospective `Change`: require `Authority.commit < T` and `T == P`.
     - For a retrospective `Change`: require `T < Authority.commit < P`, require `Change.prior_ruling`, and require `prior_ruling.commit <= T` on the accepted idea lineage.
     - Reject `Authority.commit == T` or `Authority.commit == P` with `manual membership: invalid owner authority`.
     - For `prior_ruling`, verify `prior_ruling.text` verbatim at `prior_ruling.commit:prior_ruling.path`.
       Verify that passage quotes the same owner selection and authorizes the same membership transition.
   - A later legitimate inbox archive or deletion never invalidates a committed relay (`internal/quota/authority.go:16-18`).
   - `PRIMARY` `quota.ValidateAuthority` checks attribution and committed content, not human identity or truth of testimony (`internal/quota/authority.go:16-18`).
     `DERIVED` Independent deck review still checks that the structured JSON matches the selected owner option.

### 4. Membership reader, check order, and legacy boundary

`DERIVED` Integrate the manual reader across `internal/protocol/signoff_parse.go`, `internal/protocol/manual_membership.go`, `internal/protocol/quota.go`, `internal/protocol/quota_retained.go`, `internal/protocol/workspace.go`, `internal/membership/revision.go`, and `internal/consensus/consensus.go`:

1. **Where it runs:**
   - `protocol.QuotaMembers(ideaDir, fallback)` (`internal/protocol/quota.go:150-165`) returns `(current, known, err)` for `consensus.Status`, `consensus.findIdea`, `consensus.AppendSignoff`, and driver callers.
   - `protocol.readIdeas(path)` (`internal/protocol/workspace.go:334-380`) batches manual-record discovery once per workspace read.
     It sets `IdeaStatus.Participants = current` and surfaces manual errors into `IdeaStatus.QuotaPending`.
   - `membership.RecordManual` and `membership.Revise` (`internal/membership/revision.go:17-27,81-96`) check the mixed-store gate before any quota mutation or import.
   - Shared byte-level signoff parsing and `CanonicalStatus` live below package `consensus` in `internal/protocol/signoff_parse.go` (`internal/consensus/consensus.go:17`).
     `consensus.parseDocument(path)` and `consensus.CanonicalStatus` wrap those shared helpers.
2. **Detection and no-fallback boundary:**
   - Detect `membership-history.json` in four places: working tree (regular file or symlink), Git index, `HEAD`, or accepted Git path history.
   - **Rule:** Once the reader detects `membership-history.json` in any of those four places, it NEVER returns `(fallback, fallback, nil)`.
     Every missing dependency, deletion, or validation error returns `(nil, nil, err)`.
   - If neither `quota-kickoff.json` / `quota-history/` nor `membership-history.json` exists anywhere, preserve both legacy returns (`fallback, fallback, nil` at `internal/protocol/quota.go:152-163`).
   - If only quota history exists, preserve all existing quota results, errors, and pending states unchanged.
3. **Exact order of checks for a detected manual record:**
   - Step 1 (Mixed store): Refuse coexistence of `membership-history.json` with `quota-kickoff.json` or `quota-history/` (even an empty directory).
   - Step 2 (Git availability): Verify a Git repository, pinned `HEAD`, and all required commits, blobs, and ancestry.
     Never run `git fetch` on a read.
   - Step 3 (Pinned working file and append-only prefix): Verify working `membership-history.json` is a regular file byte-equal to `HEAD:<path>`.
     Reject worktree edits, symlinks, worktree deletions, or committed deletions.
     Walk the full path history of `membership-history.json` along the idea lineage.
     Freeze `version`, `idea`, and `kickoff` at first publication.
     Require every later revision to keep prior `changes` and `dispositions` as exact ordered prefixes.
     Accept a byte-identical retry; reject edits, truncation, removal, or conflicting record prefixes from two merge parents (`manual membership: history changed`).
   - Step 4 (Strict JSON schema and syntax): Decode with strict lowercase exact-key validation.
     Return `manual membership: invalid field <record>` on syntax or trailing-byte errors.
     Return `manual membership: invalid field <exact-key>` on duplicate, unknown, wrong-case, or invalid keys.
     Verify field formats, unique IDs, paths, and hex digests.
   - Step 5 (Prompt lineage and transitions): Initialize `current` and `known` from the ordered `kickoff` roster (`kickoff:00-prompt.md`).
     Replay `00-prompt.md` from `kickoff` to `HEAD` along the accepted idea lineage without Git's default history simplification (`--full-history` or explicit parent DAG replay).
     Enumerate every chronological commit `T` that changes ordered `participants:`, including changes later reversed.
     At merge commits where both parents carry `00-prompt.md`, compare both parents' full transition lists and preserve the longer compatible history.
     Return `manual membership: invalid roster transition` for divergent transitions, even when final rosters are equal.
     Match transitions one-to-one with `changes`.
     Verify `Change.before == current`, `parentTree` prompt roster `== before`, and `T` prompt roster `== after`.
     Reject an earlier prompt commit before `kickoff` with a different roster, an unrelated branch, or an unexplained `track:` change.
   - Step 6 (Owner authority): Verify `Change.authority` (`relay < P`, `relay < T == P` prospective or `T < relay < P` with `prior_ruling.commit <= T` retrospective, and ruling recipient).
   - Step 7 (Admissions): For every agent in `after` absent from `before`, verify one matching `Admission`.
     Require every `Passage` in `Admission.evidence` to satisfy `Passage.commit < P` on the accepted idea lineage.
     Derive pre-change and post-change prompt bytes directly from `parentTree:00-prompt.md` and `T:00-prompt.md` (no `Passage` references `P`).
     Reject extra admissions and prohibited §5 returns.
     Enforce the §5 solo exception if `len(after) < 2`.
     - `catch-up`: validate committed `round-01/<agent>.md` (at a commit `< P`) and bound prior rounds with `ValidateQuotaCatchup` (`internal/protocol/quota_manual.go:90-117`) on committed Git tree bytes.
     - `completed-substitution`: allow only an owner-approved, completed mid-idea replacement in a hand-run idea.
       Require the owner decision to name the departing implementer and the prior facilitator as successor.
       Verify old `implementer` and `facilitator` from `parentTree:00-prompt.md` and reassigned `implementer` from `T:00-prompt.md`.
       Verify passages (at commits `< P`) from a completed `IMPLEMENTATION.md` naming the successor as `implementer`.
       Verify passages (at commits `< P`) from an accepted closing review (`review/consensus.md`) with `blocked: false` (or absent `blocked: true`) and `outstanding_agreed_fixes: 0`.
       Require zero `BLOCK` signoffs and valid `ACCEPT` or `ACCEPT-WITH-RESERVATIONS` signoffs by the successor and a different eligible reviewer.
       Parse committed review bytes with `internal/protocol/signoff_parse.go` to avoid recursive membership checks.
       Reject a blocked or non-closing review (such as `4425038:review/consensus.md`) even when paired with later execution evidence (`manual membership: invalid admission for <agent>`).
       Grant zero automatic role, waiver, withdrawal, or single-reviewer exceptions.
   - Step 8 (Advance rosters, live prompt, and pinned review implementer): Set `current = after` and `known = union(known, after)`.
     Verify live `00-prompt.md` and `HEAD:00-prompt.md` match final `current`, `idea`, and effective `track` (ordinary `status:` updates remain valid).
     Pass the verified `current` roster and the same prompt bytes to `reviewConsensusVoters` (`internal/consensus/consensus.go:161-169`).
     For recorded `standard` and `fast` reviews (`review == true`, track != `deliberation`), resolve the committed implementer from pinned `HEAD` regular blobs.
     Read `HEAD:IMPLEMENTATION.md` (`implementer`), then `HEAD:FINAL.md` (`implementer`, `drafted-by`) in `LegacyImplementerCandidates()` order.
     Derive committed required reviewers (`current` minus committed implementer, or full `current` when unresolved or empty).
     Derive live required reviewers from the working tree in the same order.
     If live required reviewers differ from committed required reviewers, fail closed with `manual membership: prompt differs from recorded membership`.
     A mutable `status:` never disables these checks.
   - Step 9 (Votes and obligations): Derive per-commit active rosters along the accepted lineage, departing-member `FiledVote` entries, and manual `CaptureQuotaObligations` items from each departing agent's `parentTree`.
     Then verify every `Disposition` entry (with every `Disposition.evidence` `Passage.commit < P` and every `owner-ruling` `Authority.commit < P`).

### 5. Git evidence rules: strict predecessor, merges, non-Git copies, and shallow checkouts

- **Strict predecessor (`<`):** `<` means strict ancestry on the accepted idea lineage (`A != B` and `A` is an ancestor of `B`).
  `PRIMARY` `git merge-base --is-ancestor 7231049 7231049` exited `0`, whereas `7231049` against `7231049^` exited `1` (`round-03/codex-1.md:39`, `round-03/hermes-1.md:72`).
  `DERIVED` Let `T` be the transition commit and `P` be the first publication commit of that entry in `membership-history.json`.
  - Prospective change: `relay < T` and `T == P`.
  - Retrospective change: `T < relay < P` and `prior_ruling.commit <= T`.
  - Reject `relay == T` or `relay == P` with `manual membership: invalid owner authority`.
  - Independent admission and disposition evidence: `Passage.commit < P`, and for `owner-ruling` dispositions `Authority.commit < P`.
  - Every evidence commit (`Passage.commit`, `Authority.commit`, `kickoff`, transitions) must lie on the accepted idea lineage.
    A merge of an unrelated branch cannot establish an earlier owner decision.
- **Merge commits with two parents:**
  `PRIMARY` `git show --format="%P" -s d05158a` returns two parents (`604ccfc` mainline and `b1702cd` PR branch).
  `PRIMARY` `COOPERATION.md:1093-1100` integrates idea branches via `--no-ff` merges where the idea branch is the second parent.
  `PRIMARY` Default `git log -- <path>` applies history simplification that hides reversed transitions on a merged side branch (`round-04/hermes-1.md`, Point 8).
  `DERIVED` Do NOT use `--first-parent` and do NOT rely on default Git history simplification.
  Walk the full DAG (`--full-history` or explicit parent comparison):
  - If only one parent carries `00-prompt.md` / `membership-history.json`, follow that parent.
  - If both parents carry `00-prompt.md`, compare both parents' complete transition lists (including changes later reversed).
    Require one parent's transition list to be an exact ordered prefix of the other's, and preserve the longer compatible history.
    Return `manual membership: invalid roster transition` for divergent transitions, even when both parents have identical final rosters.
  - If both parents carry `membership-history.json`, accept identical history or a merge where one parent's record is an exact ordered prefix of the other's.
    Return `manual membership: history changed` on conflicting record prefixes.
  - Limit the path-history discovery query to `membership-history.json` and batch it once per `readIdeas` call.
- **Copy without Git:**
  `PRIMARY` `git -C ../addons-ste100 archive 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment` holds 87 entries, `00-prompt.md`, zero `.git/` entries, and zero `inbox/` entries (`round-03/hermes-1.md:62-63`).
  `DERIVED` If `membership-history.json` exists in a non-Git directory (even with a copied relay or manifest), return `manual membership: Git evidence unavailable` before quorum calculation.
  An ordinary directory without `quota-kickoff.json`, `quota-history/`, or `membership-history.json` keeps legacy behavior under §11.A (`COOPERATION.md:1012`).
- **Shallow checkout:**
  Validate whenever required Git objects and ancestry exist locally.
  Fail closed with `manual membership: Git evidence unavailable` when shallow history cuts any required commit, blob, or ancestry proof.
  Never run `git fetch` on status or validation reads.
  Acknowledge one limit (`round-03/codex-1.md:107`): a non-Git export without `membership-history.json` looks identical to an ordinary legacy copy.
  A depth-1 clone can also hide a previously deleted record until full-history CI checks it.

### 6. Filed votes, time-of-filing eligibility, reopen archives, and pre-write check in `AppendSignoff`

`DERIVED` Enforce vote integrity with the shared byte-level parser (`internal/protocol/signoff_parse.go`) for every idea with a detected manual record:

1. **Derive departing-member `FiledVote` entries:** For every removed agent (`in Change.before`, absent from `Change.after`), derive `FiledVote` entries `{agent, document, source_blob, block_sha256}` from that transition's `parentTree` across `consensus.md`, `review/consensus.md`, and `FINAL.md`.
   Use the shared parser's `## Signoffs` and signoff-block boundaries (`internal/consensus/consensus.go:588-628`).
   Exclude any trailing `## Reopen reason` suffix appended by `Reopen` (`internal/consensus/consensus.go:506`) from the last signoff block.
   Normalize `\r\n` to `\n` and trim outer whitespace of each signoff block before hashing.
2. **Time-of-filing eligibility for EVERY signoff block:**
   - Inspect every signoff block in the active consensus file (`consensus.md` or `review/consensus.md`).
     Locate the first commit on the accepted idea lineage where that normalized block appeared on that decision.
     Treat an uncommitted block present only in the working tree as appearing at `HEAD` under final `current`.
   - Verify that `signoff.Agent` belonged to `current` at that first-appearance commit.
   - A later admission never validates a pre-admission vote.
   - A later return never validates a vote filed during absence.
   - This check applies even when a departing member filed zero votes before leaving (blocking any post-departure forgery) and across multiple sequential departures and returns.
   - If any block fails eligibility, report `line N: unrecorded historical signoff for <agent>` and `malformed`.
3. **Decision-prefix and block preservation for historical votes:**
   - For an active consensus file that carries historical votes from a departing member's `parentTree`:
     - Normalize `\r\n` to `\n` for both the active file and the pre-change source bytes.
     - Require the active file to start with the complete normalized pre-change decision prefix through the last filed historical block.
     - After that prefix, permit only separator whitespace and complete signoff blocks from agents eligible at filing time.
     - Match each derived historical block for that document exactly once.
     - Validate multiple sequential departures (including a second departure of a returned agent) against each departing member's own pre-change tree.
4. **Archived replacement draft and CLI reopen archives:**
   - A team can archive a blocked draft (for example `review/consensus-cycle-NN-blocked.md` or `round-NN-consensus-aborted-NN.md`) and write a fresh consensus draft.
   - Accept that replacement ONLY when an archived file in the same idea preserves the exact normalized pre-change decision bytes and filed votes.
   - For a CLI reopen archive created by `parley consensus reopen` (`internal/consensus/consensus.go:503-514`), accept the exact original bytes followed by `\n\n## Reopen reason\n\n<reason>\n` (normalized line endings).
     Exclude that suffix from the last archived signoff block.
   - Reject any signoff by a departed member in the fresh replacement draft (`line N: unrecorded historical signoff for <agent>` and `malformed`).
   - If a historical vote disappears and no archived file preserves the exact prior decision bytes (with optional CLI `## Reopen reason` suffix), report `missing historical signoff for <agent>` and `malformed`.
5. **Pre-write check in `AppendSignoff`:**
   `PRIMARY` `AppendSignoff` validates at `internal/consensus/consensus.go:301-327`, opens the file at line `334`, writes at line `342`, and calls `Status` at line `345`.
   `DERIVED` Run the same time-of-filing, historical-vote, and decision-prefix checks in `AppendSignoff` before line `334`.
   A corrupted or mismatched consensus file then fails with zero disk writes.
   Keep existing current-member append guards (`unknown participant %q` at `:279-281` and `unknown current participant %q` at `:305-307`).
   Keep existing finalization and driver gates (`internal/consensus/consensus.go:401-425`, `internal/driver/consensus.go:45-51`).
   Preserve all original signoff bytes in `Summary.Signoffs`.

### 7. Retained obligations and dispositions

`DERIVED` Keep quota-only obligation capture (`CaptureQuotaObligations` at `internal/protocol/quota_retained.go:23-98`) unchanged for driver quota ideas.
For manual membership history, share the participant `finding`/`dispute` predicates and `obligation-` ID hash (`internal/protocol/quota_retained.go:17-19,35-37,83-94`).
Upgrade manual veto classification using the shared signoff parser:

1. **Git-tree capture on each departing member's `parentTree`:**
   - Scan every active and archived consensus file (`strings.Contains(base, "consensus") || base == "FINAL.md"`).
   - Parse each file with the shared byte-level signoff parser and `CanonicalStatus` (`internal/protocol/signoff_parse.go`), excluding any trailing `## Reopen reason` suffix (`internal/consensus/consensus.go:506`) from the last signoff block.
   - Capture every valid `BLOCK` signoff from a departing member using its original trimmed block text (without `## Reopen reason`).
     This includes plain `Status: block` (with notes, plain counter-proposal, and no `❌`) as well as `Status: ❌ BLOCK`.
   - Scan participant `round-NN/` and `review/round-NN/` files for `finding` and `dispute` with the existing regexes and `strict_gate` rule.
   - Compute every ID with the exact existing formula `obligation-` + SHA-256(`kind + "\x00" + agent + "\x00" + path + "\x00" + text`).
2. Every derived obligation starts `open`.
   Exclusion alone disposes of nothing.
3. Each `Disposition` in `History.dispositions` must match one derived obligation ID.
   Reject duplicate IDs or IDs absent from the derived set.
   Require every `Passage` in `Disposition.evidence` to satisfy `Passage.commit < P` (and `authority.commit < P` for `owner-ruling`) where `P` is the commit that first publishes that `Disposition` entry.
   A later commit may append a new `Disposition` to `History.dispositions` with no new `Change`, if prior prefixes stay intact.
4. **Disposition kinds and required independent evidence:**
   - `owner-ruling` (required to clear a `veto`): require `authority` (valid committed `from: user` relay with `## Veto decision` JSON `{idea, id}` and valid ruling recipient).
     Also require a `Passage` (at commit `< P`) with `authority.quote` verbatim in the next canonical independent artifact, plus independent `Passage` repair evidence (at commit `< P`).
   - `resolved` (for `finding` or genuine `dispute`): require non-empty `rationale` and exact `Passage` evidence (`commit < P`) from a canonical independent review or signed consensus.
     Verify the evidence belongs to the same idea and its author differs from both the implementer and the departing author.
   - `quotation` (for lexical `DISPUTED` hits): require `Passage` evidence for the original quoted line.
     Also require an independently accepted disposition in the same idea (canonical independent review or signed consensus, at commit `< P`).
5. **Triage effect:** Any open obligation populates `Summary.Retained` as `<id>: <kind> from <path>` and sets `TriageBlocked` unless `TriageMalformed` applies.
   Keep an active or archived veto in force (keeping replacement drafts `blocked`) until its exact identified block has a verified `owner-ruling` disposition.

### 8. Exact error messages and triage results

`DERIVED` Return these exact error strings at the membership boundary.
Angle brackets denote actual IDs, keys, or paths, except literal `<record>` for JSON syntax or trailing-byte errors.
Return no signer lists on any membership error, and keep all existing quota-only and document errors unchanged.

| Condition | Exact message or triage result |
| --- | --- |
| Both stores exist (`quota-kickoff.json` or `quota-history/`, even empty, plus `membership-history.json`) | `conflicting membership stores: both quota history and membership-history.json exist` |
| Non-Git copy, shallow clone, or missing Git commit/blob/ancestry | `manual membership: Git evidence unavailable` |
| Working record differs from `HEAD`, deleted record (worktree or committed), symlinked record, or rewritten/conflicting record prefix | `manual membership: history changed` |
| Invalid JSON syntax, non-object root, or trailing bytes | `manual membership: invalid field <record>` |
| Duplicate key, unknown key, wrong-case key alias, missing/invalid field, version, list, or ID | `manual membership: invalid field <exact-key>` |
| Bad path, symlink, `..` escape, wrong file type, digest mismatch, or absent passage | `manual membership: invalid evidence <path>` |
| Incomplete lineage, wrong kickoff, skipped/unexplained change, divergent merge transitions (even with equal final rosters), or inconsistent transition | `manual membership: invalid roster transition` |
| Missing, same-commit (`relay == T` or `relay == P`), wrong-order, wrong-recipient, wrong-selection, or mismatched owner relay (or missing/invalid `prior_ruling`) | `manual membership: invalid owner authority` |
| Invalid admission, extra admission, late evidence (`Passage.commit >= P`), incomplete or non-closing `completed-substitution`, or prohibited §5 return | `manual membership: invalid admission for <agent>` |
| Live `00-prompt.md` idea, roster, or effective track differs from final replay, or live `IMPLEMENTATION.md`/`FINAL.md` edit changes required reviewers on a recorded standard/fast review | `manual membership: prompt differs from recorded membership` |
| Invalid, duplicate, unknown-ID, late-evidence (`Passage.commit >= P`), or unverified obligation disposition | `manual membership: invalid disposition for <id>` |
| Ineligible (pre-admission, absence-period, or zero-vote post-departure), new, altered, duplicated, or replayed signoff (or altered decision prefix above a historical vote) | `line N: unrecorded historical signoff for <agent>` and `malformed` |
| Removed historical vote with no preserved archived decision (with optional CLI `## Reopen reason` suffix) | `missing historical signoff for <agent>` and `malformed` |
| Open retained obligation (including plain `Status: block` veto) | `blocked` with `<id>: <kind> from <path>` in `retained_obligations` |
| Direct `AppendSignoff` by a former member | existing `unknown participant %q` (`internal/consensus/consensus.go:279-281`) |

### 9. Files to change

`DERIVED` Change eight production files (~500-750 lines total) and add two test files (~320-500 lines total):

1. `internal/protocol/signoff_parse.go` (new): shared byte-level signoff parser, `CanonicalStatus`, signoff block spans, and trailing `## Reopen reason` suffix helper below package `consensus`.
2. `internal/protocol/manual_membership.go` (new): JSON types, strict lowercase token-walk decode (`<record>` and exact-key errors), Git pin, and full-history multi-parent lineage replay.
   Also `Authority`/`prior_ruling`/recipient checks, admission checks (with accepted closing-review check), time-of-filing vote checks, `FiledVote` derivation, manual Git-tree obligation capture, dispositions, and pinned review-implementer checks.
3. `internal/protocol/quota.go`: mixed-store refusal and `QuotaMembers` dispatch to `ReadManualMembership` with zero fallback once detected.
4. `internal/protocol/quota_retained.go`: export/share participant `finding`/`dispute` predicates and `obligation-` ID hash while leaving quota-only capture behavior untouched.
5. `internal/protocol/workspace.go`: batch `membership-history.json` detection once per `readIdeas` call (`:334-380`), resolve `current`, and set `IdeaStatus.QuotaPending` on errors.
6. `internal/consensus/consensus.go`: wrap `internal/protocol/signoff_parse.go` in `parseDocument` and `CanonicalStatus`.
   Enforce time-of-filing, decision-prefix, and `FiledVote` checks in `Status` and `AppendSignoff` before mutation (`:301-334`).
   Enforce pinned implementer checks in `reviewConsensusVoters` for recorded `standard`/`fast` reviews, and merge unresolved manual obligations into `Summary.Retained` and `TriageBlocked`.
7. `internal/membership/revision.go`: enforce the mixed-store check before `RecordManual` or `Revise` mutates quota state (`:17-27,81-96`).
8. `.github/workflows/tests.yml` (at line `39`, `actions/checkout@v4`): add:
   ```yaml
   with:
     fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}
   ```
   This gives Ubuntu and macOS full Git history and keeps experimental Windows at depth `1` (`00-prompt.md:83`).
   Do not waive a depth-1 Windows failure if a manual record is present.
9. `internal/protocol/manual_membership_test.go` (new): protocol, chronology, merge, recipient, decode, and Git-evidence unit tests.
10. `internal/consensus/manual_membership_test.go` (new): consensus, signoff, plain-block veto, reopen archive, time-of-filing, pinned standard-review implementer, legacy compatibility, and live-deck corpus tests.

### 10. Required tests

`DERIVED` Implement every test case below across the two new test files, and keep all existing tests intact:

**A. `internal/protocol/manual_membership_test.go`:**
1. Valid replays: prospective publication (`relay < T == P`, prompt bytes derived from `T` with no self-referential `Passage`) and retrospective publication (`T < relay < P`, `prior_ruling.commit <= T`).
   Also test two sequential transitions, identical retry, and a second-parent `--no-ff` integration merge.
2. Authority and chronology refusals: `relay == T`, `relay == P`, `T < P` without retrospective relay, missing `prior_ruling`, and `prior_ruling.commit > T`.
   Also test late admission or disposition evidence (`Passage.commit >= P`), wrong relay recipient (against declared `facilitator:` and omitted `facilitator:`), wrong-selection `quote`, mismatched JSON, and wrong `from:`/`to:`/`idea:`.
3. Roster and admission refusals: outsider in `initial` or `after`, kickoff drop with `round-01/` file, unauthorized signer removal, extra admission, and prohibited §5 return.
   Also test `completed-substitution` rejecting a blocked review (like `4425038`) even with later execution evidence, and accepting a closing review (like `7231049`) with completed `IMPLEMENTATION.md`.
4. Lineage and merge refusals: omitted reversed change, unexplained `track:` change, wrong `kickoff`, and unrelated-branch evidence commit.
   Also test divergent merge transitions with equal final rosters (`manual membership: invalid roster transition`), a compatible merge preserving the longer history (valid), and conflicting record prefixes (`manual membership: history changed`).
5. Mixed-store refusals: `quota-kickoff.json` + `membership-history.json`, and empty `quota-history/` + `membership-history.json` (`conflicting membership stores: both quota history and membership-history.json exist`), plus before `RecordManual` and `Revise`.
6. Decode and path refusals: invalid JSON syntax and trailing bytes (`manual membership: invalid field <record>`), plus duplicate, unknown, and uppercase keys (`manual membership: invalid field <exact-key>`).
   Also test duplicate authority keys in `00-prompt.md`, symlinks, `..` escapes, worktree edits, deletions, and live roster/track drift.
7. Non-Git and shallow checkouts: ordinary non-Git legacy idea (unchanged), and recorded non-Git copy with and without relay (`manual membership: Git evidence unavailable`).
   Also test depth-1 shallow clone (fails closed, zero `git fetch`) and unshallowed clone (passes).
8. Workspace batching (`readIdeas`): surfaces manual membership error in `IdeaStatus.QuotaPending` without workspace read failure.

**B. `internal/consensus/manual_membership_test.go`:**
1. Self-contained `addon-skills-ste100-alignment` Git fixture (used in pre-release CI): replays `91e2f2d -> 9543d02 -> 4425038 -> 7231049 -> Commit 1 (relays) -> Commit 2 (record)`.
   `QuotaMembers` returns `current=[hermes-1, claude-1]` and `known=[codex-1, hermes-1, claude-1]`.
   Design `Status` returns `partial` (`missing: [claude-1]`, zero errors); review `Status` returns `ready` (zero missing, zero errors).
   Also test that substituting the blocked `4425038` review in `completed-substitution` fails with `manual membership: invalid admission for claude-1`.
2. Time-of-filing and historical vote refusals: test pre-admission votes (`malformed`), valid post-admission votes (valid), absence-period votes followed by return (`malformed`), and a second departure after return.
   Also test a post-departure forged vote after a zero-vote departure (`malformed`), an altered decision prefix, and an altered or duplicated historical block.
   Test a removed vote without an archive (`missing historical signoff for <agent>` and `malformed`).
3. Plain `Status: block` veto, reopen archives, and replacement drafts:
   - Departing member files `Status: block` with notes, a plain `Counter-proposal:` line, and no `❌` symbol.
     Archive that decision (including via `parley consensus reopen`, which appends `## Reopen reason`), and sign a fresh replacement draft with current members.
     Verify `Status` stays `blocked` with the identified veto obligation until a verified `owner-ruling` disposition clears it.
   - Verify CLI reopen archive matches the preserved pre-reopen bytes while excluding `## Reopen reason` from the archived vote block and obligation ID.
   - Verify current-member `AppendSignoff` succeeds, former-member `AppendSignoff` fails (`unknown participant`, zero writes), pre-write refusal on corrupted prefix/block fails with zero writes, and `Finalize` refuses `blocked` or `malformed`.
4. Pinned implementer on recorded standard and fast reviews:
   - Standard review with two participants and only the implementer's signoff reads `partial`.
   - Editing worktree `IMPLEMENTATION.md` alone (to swap `implementer:`) fails closed with `manual membership: prompt differs from recorded membership` and leaves the review unable to close.
   - Unresolved committed implementer falls back to requiring the full `current` roster.
5. Obligations and tracks: test preserved historical reservation, open vs. disposed archived veto (`owner-ruling`), finding (`resolved`), and lexical `DISPUTED` hit (`quotation`).
   Cover design, deliberation review, and standard review, and reject missing, late (`Passage.commit >= P`), or non-independent disposition evidence.
6. Legacy no-store compatibility across all seven `excluded:` ideas on `main` (`bef2f57`):
   `PRIMARY` Baseline on `parley 1.57.0` (`round-01/codex-1.md:64-72`, `round-03/codex-1.md:154`): five read `ready`/`ready` (`meta-protocol-change-driver-unstall`, `meta-protocol-change-participant-dropout-review-gate-timing`, `meta-protocol-change-participant-dropout`, `meta-protocol-change-quota-auto-exclude`, `meta-protocol-change-ste100-output-format`).
   `protocol-generation-bias` reads `reserved`/`reserved`, and `meta-protocol-change-participants-optional` reads `partial` with no review file.
7. **Two live-deck corpus tests:**
   - Keep `TestLiveDeckConsensusCorpusMalformedNotAboveBase` (`internal/consensus/consensus_gate_regression_test.go:88-113`) and `const baseMalformed = 9` untouched (`00-prompt.md:70`).
   - Add `TestLiveDeckConsensusCorpusNoStatusErrors` in `internal/consensus/manual_membership_test.go`.
     Sweep every `parley-deck/ideas/*/consensus.md` path in the checkout with no hardcoded total count, and fail on any non-nil `Status` error with its path.
     Verify the exact nine baseline malformed identities:
     `PRIMARY` Verified on `e580294` (0 errors, 9 malformed): `integrate-parley-bidding-addon`, `loop-engineering-research`, `meta-protocol-change-devx-speed`, `parley-design-skills`, `protocol-restructure-appendices`, `readme-skill-catalogue`, `skills-cli-install-path`, `sync-skill-protocol-fallback`, `track-aware-driver`.

**C. Existing tests unchanged:**
- `internal/consensus/quota_test.go` (`:54,87,120,138,171`) and `internal/membership/revision_test.go` (`:19,136,197`) pass with zero changes, confirming quota-only behavior is preserved.

### 11. Acceptance criteria

`DERIVED` AC-1 through AC-4 verify the implementation before release.
AC-5 verifies PR 89 (`addons-ste100`) only after the approved CLI and skill release.
Obey host limits on this Mac (`GOMAXPROCS=2 GOFLAGS=-p=2`); run full `go test ./...` on GitHub CI.

- **AC-1 (Build and vet — pre-release):**
  Command: `GOMAXPROCS=2 GOFLAGS=-p=2 go build ./... && GOMAXPROCS=2 GOFLAGS=-p=2 go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/...`
  Expected: exit `0`, zero warnings or errors.
- **AC-2 (Targeted package tests on host — pre-release):**
  Command: `GOMAXPROCS=2 GOFLAGS=-p=2 go test ./internal/protocol ./internal/consensus ./internal/quota ./internal/membership -count=1 -p 2`
  Expected: exit `0`; all new manual-membership tests (including the self-contained `addon-skills-ste100-alignment` Git fixture) and existing quota/revision tests pass.
  `TestLiveDeckConsensusCorpusMalformedNotAboveBase` and `TestLiveDeckConsensusCorpusNoStatusErrors` both print `PASS`, checking every design `consensus.md` path in this checkout with `0` status errors and the exact 9 baseline malformed identities.
- **AC-3 (Untouched constraints check — pre-release):**
  Commands:
  ```bash
  git diff --exit-code origin/main -- internal/consensus/consensus_gate_regression_test.go parley-deck/COOPERATION.md
  for slug in integrate-parley-bidding-addon loop-engineering-research meta-protocol-change-devx-speed parley-design-skills protocol-restructure-appendices readme-skill-catalogue skills-cli-install-path sync-skill-protocol-fallback track-aware-driver; do
    git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"
  done
  ```
  Expected: every command exits `0` with empty diff (zero changes to `const baseMalformed = 9`, `COOPERATION.md`, or the nine baseline malformed `consensus.md` files).
- **AC-4 (CI checkout and full suite on GitHub Actions — pre-release):**
  On PR CI for `excluded-known-signer`, `.github/workflows/tests.yml` uses `fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}`.
  Both `go build & test (ubuntu-latest)` and `go build & test (macos-latest)` pass `go test ./... -count=1 -timeout 45m` using the self-contained Git fixtures.
- **AC-5 (Post-release verification on repaired `addons-ste100` — after approved CLI release):**
  Prerequisite: merge the released `main` (released CLI source, both corpus tests, and `.github/workflows/tests.yml` checkout depth) into `addons-ste100`.
  Preserve all original `addon-skills-ste100-alignment` commits (`91e2f2d..7231049`), then add Commit 1 (relays) and Commit 2 (`membership-history.json`) per section 12.
  Commands on repaired `addons-ste100`:
  1. `parley consensus status --dir . --json addon-skills-ste100-alignment` -> `triage: "partial"`, `participants: ["hermes-1", "claude-1"]`, `missing: ["claude-1"]`, zero errors, zero retained obligations.
  2. `parley consensus status --dir . --review --json addon-skills-ste100-alignment` -> `triage: "ready"`, `participants: ["hermes-1", "claude-1"]`, zero missing, zero errors, zero open obligations.
  3. `GOMAXPROCS=2 GOFLAGS=-p=2 go test ./internal/consensus -run 'TestLiveDeckConsensusCorpus' -count=1 -p 2 -v` -> prints `PASS` for BOTH `TestLiveDeckConsensusCorpusMalformedNotAboveBase` and `TestLiveDeckConsensusCorpusNoStatusErrors`.
     Sweeps every design `consensus.md` path dynamically (90 distinct paths across both current trees), finds the exact 9 baseline malformed identities, and reports `0` status errors.
  4. `git diff --exit-code 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md parley-deck/ideas/addon-skills-ste100-alignment/consensus.md parley-deck/ideas/addon-skills-ste100-alignment/FINAL.md parley-deck/ideas/addon-skills-ste100-alignment/review/consensus.md` -> exit `0`, empty diff.

### 12. Steps for `addon-skills-ste100-alignment` after the approved CLI release

`DERIVED` Execute these steps on branch `addons-ste100` (PR 89) only AFTER the owner approves the CLI and skill release and the new binary ships.
Keep `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` byte-identical to `7231049e6ce59f43075d3ef546450b41a925bd19`, and add no retroactive signoff:

1. **Integrate released `main` into `addons-ste100`:**
   Merge the released `main` (new CLI source, both corpus tests, and `.github/workflows/tests.yml` `fetch-depth`) into `addons-ste100`, keeping commits `91e2f2d..7231049` intact.
   (`PRIMARY` At `7231049`, `internal/consensus/` contains only `consensus_gate_regression_test.go` and does not yet have `manual_membership_test.go`.)
2. **Commit 1 (two retrospective owner relays by `claude-1`):**
   - Add `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_membership-ruling.md` with `from: user`, `to: claude-1`, `idea: addon-skills-ste100-alignment`, actual filing date, and `Relayed by the owner's Claude Code session`.
     Quote the verbatim Slovak question, selected answer ("Claude dokončí (Recommended)"), and option text from `fcc759a6e40578e17752a159456de87f74a91180:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:97-116`.
     Cite `7231049e6ce59f43075d3ef546450b41a925bd19:parley-deck/ideas/addon-skills-ste100-alignment/review/consensus-cycle-05.md:33-43`, and add `## Membership decision` fenced JSON:
     ```json
     {"idea": "addon-skills-ste100-alignment", "before": ["codex-1", "hermes-1"], "after": ["hermes-1", "claude-1"], "admissions": [{"agent": "claude-1", "kind": "completed-substitution"}]}
     ```
   - Add `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_cycle-5-branch-delete-ruling.md` with `from: user`, `to: claude-1`, `idea: addon-skills-ste100-alignment`, actual filing date, and `Relayed by the owner's Claude Code session`.
     Quote the verbatim selection ("Opraviť v 2.22.0 (Recommended)") from `e4613b2cdc4dbe21cbf62645ef48d65b6b7f6cc9:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:41-51`.
     Add `## Veto decision` fenced JSON (`PRIMARY` veto ID derived from `9543d02bd8e8622426a11f09e99b9209c823f2e5:review/consensus-cycle-05-blocked.md:90-93` via `internal/protocol/quota_retained.go:36`):
     ```json
     {"idea": "addon-skills-ste100-alignment", "id": "obligation-b25aae8e5cbe8a007e2ba9c9dc4505692813df2c29d445af45e403fd543ba0fb"}
     ```
   - Commit both relay files first, so `T (4425038) < relay (Commit 1) < P (Commit 2)`.
3. **Commit 2 (`membership-history.json`):**
   - Add `parley-deck/ideas/addon-skills-ste100-alignment/membership-history.json` with:
     - `version`: `1`, `idea`: `"addon-skills-ste100-alignment"`, `kickoff`: `"91e2f2d04331d19c1192fd7fe7f543153c1d9186"`.
     - One `Change`: `before: ["codex-1", "hermes-1"]`, `after: ["hermes-1", "claude-1"]`.
       Bind `authority` to Commit 1's membership relay (`path`, `commit`, `blob`, `sha256`, `quote`; recipient `claude-1` matches `facilitator: claude-1` at `fcc759a`).
       Bind `prior_ruling` to `fcc759a6e40578e17752a159456de87f74a91180:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:99-107` (`fcc759a <= 4425038`).
       Bind `admissions` for `claude-1` (`completed-substitution`) to `7231049e6ce59f43075d3ef546450b41a925bd19:IMPLEMENTATION.md:2-9,4303-4319` and `7231049e6ce59f43075d3ef546450b41a925bd19:review/consensus.md:24-35,129-135` (both `< P`).
       Prompt roles derive directly from `9543d02:00-prompt.md` and `4425038:00-prompt.md`.
     - Two `Dispositions`:
       1. `id`: `"obligation-b25aae8e5cbe8a007e2ba9c9dc4505692813df2c29d445af45e403fd543ba0fb"`, `kind`: `"owner-ruling"`, bound to Commit 1's cycle-5 relay (`authority`, recipient `claude-1`), `7231049e6ce59f43075d3ef546450b41a925bd19:review/round-06/hermes-1.md:27-34`, and `7231049e6ce59f43075d3ef546450b41a925bd19:review/round-07/hermes-1.md:304-311`.
       2. `id`: `"obligation-8ab536117b2e5fa89afcac47284b5eb1b55e7f77a04e036c3fca53a3c52b4bf8"` (`PRIMARY` from `9543d02:round-01/codex-1.md:131`), `kind`: `"quotation"`, bound to `9543d02bd8e8622426a11f09e99b9209c823f2e5:round-01/codex-1.md:131` and `9543d02bd8e8622426a11f09e99b9209c823f2e5:consensus.md:441`.
   - Replay locates transition `T = 4425038cf0c043badfc4ae3074241d0b30bc1a84` (parent `9543d02bd8e8622426a11f09e99b9209c823f2e5`).
     It derives `codex-1`'s design vote from `9543d02:consensus.md` (blob `25a2a9a8caf60316c79c3805d72e1c53caea0eae`, lines `500-503`, normalized block SHA-256 `556fd728318dbb32f136eb5b310b8554e92e743d8a532b5d1909a99c65d7b24a`).
4. **Verify and merge PR 89:** Run AC-5 checks.
   Have the independent reviewer confirm that each relay JSON matches the owner's selected option.
   Merge pull request 89 only after CI passes on macOS and Ubuntu.

## Agreed trade-offs

- `DERIVED` **Git-lineage proof vs. offline snapshot portability:** Full Git ancestry requires `fetch-depth: 0` on Ubuntu/macOS CI.
  It also fails closed on non-Git copies or depth-1 clones with a manual record.
  We accept this cost because a snapshot digest inside `membership-history.json` cannot stop a single-commit forgery of record, relay, and snapshot together.
  The owner explicitly selected this full design over a lean variant without Git replay (`scope-ruling.md:15-17`).
- `DERIVED` **Dedicated `membership-history.json` vs. `quota-kickoff.json` / `quota-history/`:** A separate file adds a second membership store and a mixed-store check.
  We accept this cost because it avoids five special-case exceptions in driver quota code and adds zero new CLI subcommands.
  Every existing driver kickoff and test stays unchanged.
- `DERIVED` **Deferred unrecorded closed-idea check vs. `closed-quorums.json`:** Unrecorded legacy closed ideas keep existing `fallback, fallback, nil` behavior (`internal/protocol/quota.go:152-163`).
  `source-context/repro.sh` can still flip an unrecorded closed prompt.
  We accept this boundary because baseline `bef2f57` already behaves this way (`organizer-notes.md:66-74`), and detected records never fall back.
  This also avoids a 93-row central registry and keeps non-Git unit tests intact.
- `DERIVED` **Honest `partial` design triage vs. retroactive signoff:** Phase 3 `consensus.md` of `addon-skills-ste100-alignment` reads `partial` (`missing: [claude-1]`) instead of `ready`.
  We accept this because `COOPERATION.md:811` binds required signers to current `participants:`, `claude-1` did not sign Phase 3, and `00-prompt.md:71` forbids edits to signed files.
- `DERIVED` **Shared parser for manual veto capture vs. substring/active-only scan:** Manual capture parses active and archived consensus files with `CanonicalStatus`.
  It captures plain `Status: block` and excludes `## Reopen reason`, while quota-only capture stays untouched.
  We accept moving the parser below package `consensus` because a substring check misses plain-text blocks and `consensus` imports `protocol`.
- `DERIVED` **Time-of-filing vote checks and pinned review implementer vs. final-set checks:** Decision-history vote walks and pinned `HEAD` role reads add ~75-95 lines over draft 1.
  We accept this cost because final `known` checks miss pre-admission, absence-period, and zero-vote-departure forgeries.
  Live disk role reads also let one worktree edit self-approve a recorded standard or fast review.
- `DERIVED` **CI depth on Ubuntu/macOS vs. experimental Windows:** Only Ubuntu and macOS use `fetch-depth: 0`; Windows stays at depth `1` (`00-prompt.md:83`).
  A depth-1 Windows run can fail `TestLiveDeckConsensusCorpusNoStatusErrors` once a manual record lands on `main`, and that error is not waived.

## Open items deferred to implementation

`DERIVED` One refinement (`[CHECK FIRST — codex-1]`) awaits `codex-1`'s signoff check: Point 7's `current`-roster fallback when `00-prompt.md` omits `facilitator:`.
One follow-up is deferred to a separate idea, and these implementation details remain for `codex-1` (verified by `hermes-1` in Phase 6):

1. **Deferred follow-up idea — `closed-idea-quorum-integrity`:** General tamper protection for closed ideas that have neither `quota-kickoff.json` nor `membership-history.json` (`organizer-notes.md:66-74`, `round-03/codex-1.md:21`, `round-03/hermes-1.md:343`).
   Out of scope for this idea.
2. **Git command batching and caching:** Exact `git log --full-history` / `git cat-file` invocation shape inside `internal/protocol/manual_membership.go` and `readIdeas` (`internal/protocol/workspace.go:334-380`).
   Keep status sweeps over ~90 ideas fast and avoid redundant Git subprocesses.
3. **Helper layout and signatures:** Exact exported API of `internal/protocol/signoff_parse.go`, `ReadManualMembership`, `UnresolvedManualObligations`, time-of-filing/prefix preflight helpers, and pinned review-implementer resolution across `internal/protocol` and `internal/consensus`.
4. **Exact lowercase JSON token walker:** Inspect raw JSON token keys before or around `quota.DecodeRevisionRequest` so syntax/trailing bytes return `manual membership: invalid field <record>` and duplicate/unknown/wrong-case keys return `manual membership: invalid field <exact-key>`.
5. **Exact `completed-substitution` passage checks:** Exact substring and frontmatter checks over `parentTree:00-prompt.md`, `T:00-prompt.md`, completed `IMPLEMENTATION.md`, and accepted closing `review/consensus.md` without brittle line-number coupling.
6. **Archived replacement-draft discovery scope:** Define the scan rule inside `review/` or the idea root when verifying preserved archived bytes (with optional trailing `## Reopen reason`).
7. **Post-release PR 89 backfill execution:** Integrate released `main` into `addons-ste100`, then commit both relays and `membership-history.json` (section 12).
   Run this step only after the owner approves and ships the CLI and skill release.

## Comparison & blind spots

### Coverage, contradictions, and unique insights

- **Converged core:** Both participants independently confirmed the root cause (`internal/protocol/quota.go:150-165`, `internal/consensus/consensus.go:125,676`).
  Both rejected `excluded:` markers, disk-file inference, and `COOPERATION.md` edits.
  Both converged on `membership-history.json`, strict Git-lineage replay, full-history merge checks, shared byte-level signoff parsing, and time-of-filing vote checks.
  Both also agreed on decision-prefix preservation, pinned review-implementer checks, plain `Status: block` veto capture, `partial`/`ready` targets, and `TestLiveDeckConsensusCorpusNoStatusErrors`.
- **Contradictions and block resolved:** Round 1 diverged on storage; `hermes-1` withdrew manual quota mode in round 2.
  Round 2 diverged on unrecorded closed-idea tamper checks and offline snapshots; both withdrew those in round 3.
  `codex-1` blocked consensus draft 1 (`round-03-consensus-aborted-01.md:593-596`) with 13 concrete counter-proposal points.
  In round 4 (`round-04/hermes-1.md`), `hermes-1` verified all 13 points, accepted 12 verbatim, and refined Point 7 for prompts that omit `facilitator:`.
  No verdict conflict (§15.3) or `DISPUTED` claim exists.
- **Covered only by `codex-1`:**
  - Caught the `110` vs `111` directory count error in `source-context/evidence.md` (`round-01/codex-1.md:117-118`, corrected in `evidence.md:125-130`).
  - Found that `protocol-overlay-local-extension/FINAL.md:6-7` omits `opencode-1` from `participants:` (`round-01/codex-1.md:101`).
  - Identified that `CaptureQuotaObligations` matches BOTH `review/consensus-cycle-05-blocked.md:90` and `round-01/codex-1.md:131` (`round-02/codex-1.md:43`).
  - Proved the single-commit snapshot forgery attack and the decision-prefix forgery attack against `(agent, document, block_sha256)` alone (`round-03/codex-1.md:39,43`).
  - Spotted the write-before-status hazard in `AppendSignoff` (`internal/consensus/consensus.go:301-345`) and the mixed-store check before `membership.RecordManual` (`internal/membership/revision.go:17-27`).
  - Caught nine functional defects in consensus draft 1 (`round-03-consensus-aborted-01.md:594-596`): plain `Status: block` missed by `quota_retained.go:78`, CLI `## Reopen reason` suffix (`consensus.go:506`), and the `consensus` -> `protocol` import cycle.
    Also caught blocked-review acceptance in `completed-substitution`, time-of-filing vote bypasses, `relay == T` and prospective `Passage.commit == P` conflicts, divergent reversed-transition merges, and live `IMPLEMENTATION.md` self-approval on standard/fast reviews.
    Also caught the `<record>` JSON literal, `parley consensus signoff` verb, AC-5 integration/90-path count, `--exit-code`, and `GOMAXPROCS=2 GOFLAGS=-p=2`.
- **Covered only by `hermes-1`:**
  - Audited all six non-test callers of `protocol.QuotaMembers` and traced how a non-required `known` signer's `❌ BLOCK` sets `hasBlock` (`round-01/hermes-1.md:40-50`).
  - Refuted `closed-quorums.json` / `closed-quorum.json` against non-Git unit tests, `repro.sh`, the 93 vs. 86 `FINAL.md` count, and five `status: complete` malformed ideas (`round-02/hermes-1.md:72-85`).
  - Surfaced `readIdeas` error propagation into `IdeaStatus.QuotaPending` (`internal/protocol/workspace.go:358-365`) and multi-parent `--no-ff` merge traversal (`d05158a`, `COOPERATION.md:1093-1100`).
  - Derived the exact `obligation-` SHA-256 IDs for both `addons-ste100` retained obligations via `internal/protocol/quota_retained.go:36`.
  - Measured in round 4 that 98 of 110 live deck prompts omit `facilitator:` (`round-04/hermes-1.md`, Point 7), supplying the `current`-roster fallback.
    Also verified via a `/tmp` merge fixture that default `git log -- <path>` hides reversed side-branch transitions while `--full-history` preserves them.

### Role concentration (§15.5) and facilitator scope recommendation

- `claude-1` is the pure facilitator (`organizer-notes.md:10`); it is neither in `participants:` nor the drafter.
- `hermes-1` is a participant, consensus drafter, and Phase 6 independent reviewer; `codex-1` is a participant and Phase 5 implementer (`00-prompt.md:7-11`).
  No facilitator-drafter concentration exists, and drafter and implementer stay separate.
  This file still includes `## Drafter position changes` below per the brief and §15.5 discipline.
- **Facilitator scope recommendation not selected by owner:** After round 03, `claude-1` escalated design size and recommended `"Štíhly návrh (Recommended)"` (no Git replay or CI change).
  The owner rejected that recommendation and selected `"Plný návrh"` (Full design) (`scope-ruling.md:14-24`).
  Draft 1's block by `codex-1` showed that full-design security required closing nine edge-case holes.
  Implementation and review in Phases 5-8 must keep complexity bounded to this spec.

### Correlated agreement and falsifiers (§15.6(b))

- **Shared-prior warning:** Both participants (`codex-1` and `hermes-1`) are large language models of a similar kind of training.
  Unanimity between them is a shared prior, not independent proof of correctness.
  Even after `codex-1`'s block caught major defects in draft 1, neither model compiled or ran Go code for the full reader.
- **What would make the agreed design wrong:**
  1. **Unexercised Git-replay topologies:** Octopus merges (3+ parents), rename commits (`git mv`), cherry-picks, or root-commit prompts can break two-parent DAG replay.
     Neither participant tested those topologies in compiled Go code.
  2. **Performance regression in `readIdeas` / corpus sweeps:** `--full-history` and per-decision signoff walks across long Git histories can slow down `parley status` and CI.
     Implementation must batch Git queries cleanly.
  3. **Semantic gap in owner relay verification:** `quota.ValidateAuthority` proves committed bytes and attribution, not accurate interpretation of an ambiguous Slovak chat option.
     If deck review misses a semantic mismatch between the quote and `## Membership decision`, the CLI accepts it.
  4. **Over-strict `prior_ruling` or `completed-substitution` coupling:** Tight text checks on historical files (`organizer-notes.md`, `IMPLEMENTATION.md`, `review/consensus.md`) can make future hand-run substitutions brittle.
  5. **Unexpected interaction with existing `quota` callers:** A subtle change to `QuotaMembers`, `findIdea`, or `reviewConsensusVoters` error paths can break `parley status`, `parley doctor`, or driver recovery.

### Blind spots (what NO participant addressed, plus draft-1 block record)

- **Draft-1 blind spots exposed by `codex-1`'s `BLOCK` (`round-03-consensus-aborted-01.md:594-596`):**
  During rounds 1-3 and draft 1, neither participant caught nine defects until `codex-1`'s review:
  1. plain `Status: block` missed by `quota_retained.go:78`;
  2. CLI `## Reopen reason` suffix breaking archive checks (`consensus.go:506`);
  3. Go import cycle between `consensus` and `protocol`;
  4. blocked review matching draft-1 `completed-substitution`;
  5. time-of-filing vote bypasses (pre-admission, absence, zero-vote departure);
  6. `relay == T` and prospective `Passage.commit == P` conflict;
  7. default Git history simplification hiding divergent reversed-transition merges;
  8. live `IMPLEMENTATION.md` self-approval bypass on standard/fast reviews;
  9. AC-5 missing branch-integration step and 90-path union count.
  All nine defects are resolved in draft 2.
- **Remaining blind spots (still unexercised by either participant):**
  1. **No participant compiled or ran the Go design as code:** Every check in rounds 1-4 used file reads, isolated `git` or `parley 1.57.0` fixtures, and Python.
     No prototype of `signoff_parse.go`, `manual_membership.go`, or the modified `AppendSignoff` compiled or ran under `go test`.
  2. **Git worktree and non-root `deckRoot` edge cases:** Neither participant tested `git -C` path resolution inside a linked worktree (`.git` file), submodule, or subdirectory checkout.
  3. **Subprocess performance and CI timeout budget:** Neither participant measured the wall-clock cost of `fetch-depth: 0` plus `--full-history` DAG walks across `go test ./...` on CI runners.
  4. **Windows CI failure policy:** Windows stays at `fetch-depth: 1` (`00-prompt.md:83`), where a manual record on `main` can fail `TestLiveDeckConsensusCorpusNoStatusErrors`.
     Neither participant defined how release checks separate that expected depth-1 error from real Windows portability regressions.
  5. **CRLF and trailing-newline edge cases:** Neither participant tested byte-prefix checks or `## Reopen reason` stripping after CRLF edits over LF historical votes.
     Missing trailing newlines before `AppendSignoff` also remain untested.
  6. **Octopus merges and prompt renames:** Draft 2 defines two-parent merge comparison; neither participant traced 3-parent octopus merges or `git mv` across idea slugs.

## Drafter position changes

`DERIVED` Position changes of `hermes-1` since consensus draft 1 (`round-03-consensus-aborted-01.md`, following `codex-1`'s `BLOCK` and `round-04/hermes-1.md`):

1. **Manual veto capture (`round-03-consensus-aborted-01.md:265-268` -> draft 2 section 7):**
   Prior: reused `quota_retained.go:78` substring check (`"❌"` or `"Status: BLOCK"`) directly.
   New: classify manual active and archived signoffs with a shared byte-level parser and `CanonicalStatus` to capture plain `Status: block` while preserving quota-only capture (`round-04/hermes-1.md`, Point 1).
2. **CLI reopen archive suffix (`round-03-consensus-aborted-01.md:251-254` -> draft 2 sections 6, 7):**
   Prior: required exact pre-change decision bytes in an archive with no allowance for `## Reopen reason`.
   New: accept exact pre-change bytes plus the trailing `## Reopen reason` suffix from `consensus.go:506`, and exclude that suffix from the archived signoff block (`round-04/hermes-1.md`, Point 2).
3. **Shared signoff parser package placement (`round-03-consensus-aborted-01.md:201,339` -> draft 2 sections 4, 9):**
   Prior: instructed `internal/protocol/manual_membership.go` to call `consensus.parseDocument`.
   New: place the shared byte parser, `CanonicalStatus`, and reopen-suffix helper in `internal/protocol/signoff_parse.go`, wrapped by `consensus.parseDocument` (`round-04/hermes-1.md`, Point 3).
4. **`completed-substitution` review bar (`round-03-consensus-aborted-01.md:200` -> draft 2 sections 4, 10B, 12):**
   Prior: required signoffs by the successor and a different eligible reviewer in `review/consensus.md`.
   New: require an accepted closing review (`blocked: false`, `outstanding_agreed_fixes: 0`, zero `BLOCK` signoffs) plus completed `IMPLEMENTATION.md`, rejecting blocked reviews such as `4425038` (`round-04/hermes-1.md`, Point 4).
5. **Time-of-filing vote eligibility (`round-03-consensus-aborted-01.md:240-250` -> draft 2 sections 6, 10B):**
   Prior: checked historical votes only when a departing member had a `FiledVote` in `parentTree`.
   New: check every signoff block in the active decision against `current` when that block first appeared on that decision.
   This covers pre-admission votes, absence-period votes, second departures, and zero-vote departures (`round-04/hermes-1.md`, Point 5).
6. **Commit order and prospective prompt derivation (`round-03-consensus-aborted-01.md:150-155,212-217` -> draft 2 sections 2-5, 10A, 12):**
   Prior: enforced `relay < P` and checked `relay > T` for `prior_ruling`, leaving `relay == T` and prospective `Passage.commit == P` underspecified.
   New: enforce `relay < T == P` (prospective), `T < relay < P` with `prior_ruling.commit <= T` (retrospective), `Passage.commit < P` for independent evidence, and direct prompt derivation from `parentTree` and `T` (`round-04/hermes-1.md`, Point 6).
7. **Relay recipient rule (`round-03-consensus-aborted-01.md:144` -> draft 2 sections 3, 5, 10A):**
   Prior: checked only that filename `<agent>` matched frontmatter `to:`.
   New: match `<agent>` and `to:` to declared `facilitator:` at the ruling commit.
   When `facilitator:` is omitted, require `<agent>` and `to:` in `current` at the ruling commit (`round-04/hermes-1.md`, Point 7).
8. **Full-history merge comparison (`round-03-consensus-aborted-01.md:218-226` -> draft 2 sections 4, 5, 10A):**
   Prior: stated compatible prefix merging without guarding against default Git history simplification on divergent reversed transitions with equal final rosters.
   New: walk full transition histories (`--full-history` or explicit parent replay) and preserve the longer compatible history.
   Reject divergent transitions with equal final rosters as `manual membership: invalid roster transition` (`round-04/hermes-1.md`, Point 8).
9. **Pinned review implementer (`round-03-consensus-aborted-01.md:204-205` -> draft 2 sections 4, 8, 10B):**
   Prior: checked only live `00-prompt.md` against `HEAD:00-prompt.md` and passed `current` into `reviewConsensusVoters`.
   New: for recorded `standard` and `fast` reviews, resolve the committed implementer from pinned `HEAD` `IMPLEMENTATION.md`/`FINAL.md`, using full `current` when unresolved.
   Reject live edits that change required reviewers with `manual membership: prompt differs from recorded membership` (`round-04/hermes-1.md`, Point 9).
10. **Exact diagnostics, CLI verb, and AC precision (`round-03-consensus-aborted-01.md:60,296,399-418` -> draft 2 sections 1, 8, 11, 12):**
    Prior: wrote `parley consensus append`, undefined `<field>` syntax errors, unguarded diffs, unbounded `go build`/`go vet`, and `89` checked in AC-5.3 without integrating `main`.
    New: use `parley consensus signoff`, `<record>` and exact-key errors, `GOMAXPROCS=2 GOFLAGS=-p=2`, `--exit-code` with the nine-slug loop, and post-release `addons-ste100` integration with dynamic path counting (`round-04/hermes-1.md`, Points 10-13).

`DERIVED` Earlier shifts across rounds 1-3 appear in `round-02/hermes-1.md:15-29`, `round-03/hermes-1.md:15-27`, and `round-03-consensus-aborted-01.md:562-567`.

## Alternatives disposition

`DERIVED` Per `COOPERATION.md` §15.6(c), every alternative evaluated across rounds 1-4 has an `ALT-` ID and decisive disposition below:

- **ALT-1 (`round-01/codex-1.md:42-47`, `round-01/hermes-1.md:73-83`):** Parse `excluded:` frontmatter markers to widen known signers. **Reject.** Violates `COOPERATION.md:483,942`, conflates kickoff drops with mid-idea exclusions, and lets one prompt edit alter quorum with no immutable record.
- **ALT-2 (`round-01/codex-1.md:42-47,101-103`, `round-01/hermes-1.md:85-94`):** Reconstruct known signers from `round-01/*.md`, `roles:`, signoff authors, or `FINAL.md`. **Reject.** `protocol-generation-bias` and `protocol-overlay-local-extension` disprove this approach, and it allows self-authorized signoffs.
- **ALT-3 (`round-01/hermes-1.md:96-128,217-222`, `round-02/codex-1.md:21-25`):** Add manual mode (`Manual: true`, `Takeover`, `parley quota init`, `parley quota revise --manual`) to `quota-kickoff.json` and `quota-history/`. **Reject.** Needs five driver exceptions, touches 9 production and 5 test files, and risks collision with driver runs named `manual`. **Adopt** dedicated `membership-history.json`, reusing `quota.DecodeRevisionRequest`, `quota.ValidateAuthority`, and shared obligation predicates.
- **ALT-4 (`round-01/codex-1.md:20`, `round-02/codex-1.md:11`):** Directory of hash-linked records (`membership-history/000001.json`) with a dedicated import command. **Reject.** `codex-1` withdrew it in round 2 as heavier than one append-only `membership-history.json` verified via Git history.
- **ALT-5 (`round-02/codex-1.md:121-133`, `round-02/hermes-1.md:68-90`):** Central `parley-deck/meta/closed-quorums.json`, idea-local `closed-quorum.json`, and hard error on non-Git closed copies. **Reject.** Breaks non-Git unit tests and `repro.sh`, adds a 93-row merge-conflict registry, and exceeds the owner's ask (`organizer-notes.md:66-74`). Defer general unrecorded closed-idea tamper checks to `closed-idea-quorum-integrity`.
- **ALT-6 (`round-02/hermes-1.md:92-109`, `round-03/hermes-1.md:17-18`):** Git-only closed-prompt tamper check for ideas without `membership-history.json`. **Reject (deferred).** Exceeds the owner's ask (`organizer-notes.md:66-74`). Defer to `closed-idea-quorum-integrity`, and block all fallback once `membership-history.json` is detected.
- **ALT-7 (`round-02/codex-1.md:73,99`, `round-02/hermes-1.md:115-121`):** Prompt snapshots (`membership-snapshots/<sha256>.md`) and archive manifests for depth-1 CI or non-Git reads. **Reject.** One commit can forge record, relay, and snapshot together (`round-03/codex-1.md:39`). **Adopt** strict Git-lineage replay and CI `fetch-depth: 0` on Ubuntu/macOS.
- **ALT-8 (`round-01/hermes-1.md:189,226-232`, `round-02/codex-1.md:41-45`):** Narrow `isConsensus` (`internal/protocol/quota_retained.go:55`) to active consensus files only. **Reject.** Risks a lost archived veto and leaves `round-01/codex-1.md:131` unresolved. **Adopt** full capture with shared parser and evidenced dispositions (`owner-ruling`, `resolved`, `quotation`).
- **ALT-9 (`round-02/hermes-1.md:188-189`, `round-03/codex-1.md:22`):** Dispose of the `addons-ste100` cycle-5 veto directly via `organizer-notes.md` without a second inbox relay. **Reject.** Breaks uniform authority checks. **Adopt** two retrospective `user-to-claude-1_...` inbox relays verified by one `quota.ValidateAuthority` path.
- **ALT-10 (`round-02/hermes-1.md:122-129`, `round-03/codex-1.md:31,43`):** Validate former-member signoffs by `(agent, document, block_sha256)` alone. **Reject.** An attacker can swap decision text above the signoff block with the same block hash. **Adopt** the complete normalized pre-change decision prefix plus exact block match and time-of-filing eligibility, shared by `Status` and `AppendSignoff` preflight.
- **ALT-11 (`scope-ruling.md:21-22`, `00-prompt.md:70`):** Lean variant without Git replay ("Štíhly návrh"), or a corpus limit increase from 9 to 10 ("Len zvýšiť limit testu"). **Reject.** The owner rejected both on 2026-12-12 (`scope-ruling.md:15,19-24`), and `00-prompt.md:70` forbids a limit increase. **Adopt** the owner-selected full design ("Plný návrh").
- **ALT-12 (`round-03-consensus-aborted-01.md:265,596`, `round-04/hermes-1.md` Point 1):** Keep `quota_retained.go:78` substring check (`"❌"` or `"Status: BLOCK"`) or use a case-insensitive regex for manual veto capture. **Reject.** Substring check misses valid plain `Status: block`; a regex diverges from `## Signoffs` boundaries and `CanonicalStatus`. **Adopt** the shared byte-level parser and `CanonicalStatus` in `internal/protocol/signoff_parse.go`, keeping quota-only capture untouched.
- **ALT-13 (`round-04/hermes-1.md` Point 7):** Require a declared `facilitator:` frontmatter key on every idea that uses a manual relay. **Reject.** 98 of 110 live deck prompts omit `facilitator:`. **Adopt** exact `facilitator:` matching when declared at the ruling commit, and `current`-roster matching when `facilitator:` is omitted.

## Signoffs

<!-- Each agent APPENDS their signoff block. Do NOT edit others' blocks. -->

### Signoff: hermes-1 — 2026-12-12
Status: ✅ ACCEPT
Notes: PRIMARY: Checked all 13 points of codex-1's counter-proposal in round-03-consensus-aborted-01.md:594-596 against code, Git history, and /tmp fixtures (round-04/hermes-1.md). PRIMARY: Confirmed plain Status: block veto missed by internal/protocol/quota_retained.go:78, CLI Reopen reason suffix at internal/consensus/consensus.go:506, consensus-to-protocol import direction at internal/consensus/consensus.go:17, blocked review at 4425038 vs closing review at 7231049, default git log hiding divergent reversed merge transitions, worktree IMPLEMENTATION.md flipping standard-track review from partial to ready, parley consensus signoff at internal/app/app.go:565, 90 distinct design paths across 24b0551 and 7231049, and 12 of 110 prompts declaring facilitator:. DERIVED: Accepted 12 of 13 points as written and refined Point 7 for prompts that omit facilitator: (marked [CHECK FIRST — codex-1]). Full Phase 3 packet context_mode full, source_sha256 and packet_sha256 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.

### Signoff: codex-1 — 2026-12-12
Status: ❌ BLOCK
Notes: PRIMARY Draft 2 covers all 13 points from round-03-consensus-aborted-01.md:596. PRIMARY The three owner quotations match the prompt and scope ruling. PRIMARY unified-tui-home/00-prompt.md:5-9 names claude as facilitator and lists codex as a participant. DERIVED Section 3 would accept a relay to codex there. PRIMARY In a three-person deliberation fixture, the successor and one reviewer signed. PRIMARY parley consensus status --review reported partial with one missing signer. PRIMARY In a second check, reopening after another valid signoff preserved that later vote. DERIVED Section 6 rejects that valid archive. DERIVED Sections 3 and 5 also permit reuse of the first removal ruling after an authorized return. PRIMARY internal/consensus/consensus.go:1213-1226 resolves active vetoes through quota history. PRIMARY The Phase 3 packet used context_mode full with no fallback. PRIMARY source_sha256 and packet_sha256 both equal 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.
Counter-proposal (required if ❌): Sections 2, 3 and 10A (Point 7). Match both the relay filename and its to field to the facilitator at the ruling. When facilitator is absent, accept a unique declared participant organizer at that commit. Reject duplicate or conflicting role declarations. If the recipient role is unproven, return `manual membership: invalid owner authority`. Apply this rule only to manual records. Test a relay to a different current member and an omitted role with no proof. Sections 3 to 5 and 10A (Point 6). Bind each change to a distinct owner decision for that occurrence of the before roster. Use the first filing of the ruling on the accepted lineage. Require that filing after the preceding roster transition, or at that transition if the ruling explicitly authorizes the next change. For retrospective changes, apply this check to the original ruling. Reject reuse after an authorized return with `manual membership: invalid owner authority`. Sections 4 and 10A (Point 4). Validate the cited closing review against the full track-specific quorum at its commit. Use pinned evidence and the proposed admission without a recursive membership read. Require valid signoffs from every required signer, the successor, and a different eligible reviewer. Apply the existing close conditions to the cited review. Reject partial or malformed evidence with `manual membership: invalid admission for <agent>`. Test three required signers with one missing. Sections 6, 7 and 10B (Points 1, 2 and 5). Match the archive to the complete decision at reopen, including any verified signoffs appended after departure. Preserve the normalized pre-departure prefix. Validate each later block at filing. Exclude only the verified CLI suffix from the archived votes. Test a later eligible append before reopen and reject a changed vote. Apply verified manual veto dispositions to effective votes before triage. Preserve the original signoff in Summary.Signoffs. A disposed historical veto supplies no fresh vote after return. Test an active veto before and after disposition with every required signer present. Sections 6 and 10B (Point 9). Run the live-versus-pinned reviewer check before AppendSignoff opens the file. Test that reviewer drift leaves the file byte-identical. Section 11 (Point 13). Add `-v` to AC-2 for named PASS output. Run the entire AC-3 block under `set -e` so an earlier difference fails the check.


## Reopen reason

codex-1 signed BLOCK on consensus draft 2 on 2026-12-12 with a counter-proposal of six parts. The owner permitted round 05 (parley-deck/inbox/user-to-claude-1_excluded-known-signer_round-05-ruling.md). Codex-1 writes draft 3 from draft 2 and its counter-proposal in this file.
