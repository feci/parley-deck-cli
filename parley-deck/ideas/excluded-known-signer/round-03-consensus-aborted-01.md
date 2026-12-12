---
idea: excluded-known-signer
drafted-by: hermes-1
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

## Agreed decisions

`DERIVED` This section defines the complete v1 specification for implementation.
Items tagged **[CHECK FIRST — codex-1]** introduce rules or text that `codex-1` did not yet see in a round file.
That tag also marks small differences reconciled between `round-03/codex-1.md` and `round-03/hermes-1.md`.
`codex-1` checks those items first before it signs.

### 1. Scope, protocol impact, and release rule

- `DERIVED` Use one append-only file (`parley-deck/ideas/<slug>/membership-history.json`) per hand-run idea that changes membership.
- `DERIVED` Leave `quota-kickoff.json` and `quota-history/` untouched for driver-run ideas.
  Preserve all existing quota behavior, errors, pending states, and tests (`00-prompt.md:67`).
- `DERIVED` Add zero new CLI subcommands in v1.
  Publish relays and `membership-history.json` through normal deck review.
  Existing commands (`parley consensus status`, `parley consensus append`, `parley consensus finalize`, `parley status`) read and enforce the record.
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
8. `Change.prior_ruling` **[CHECK FIRST — codex-1]**: optional `Passage` object.
   Require `prior_ruling` when `Change.authority.commit` is later than the prompt transition commit (retrospective relay), and allow omission otherwise.
   `round-03/codex-1.md:55,80` introduced `prior_ruling?: Passage` for retrospective relays.
   `round-03/hermes-1.md:127,210-211` added that `prior_ruling.commit` must equal or precede the transition commit on the idea lineage.
   `codex-1` confirms this boundary rule in its signoff.
9. `Change.admissions`: required JSON array of `Admission` objects (empty `[]` is valid when no agent joins).
10. `Authority`: required fields `path`, `commit`, `blob`, `sha256`, `quote`.
    `commit` and `blob` must be 40-char or 64-char lowercase hex Git object IDs.
    `sha256` must be 64 lowercase hex characters.
    `quote` must be non-empty after trim.
11. `Admission`: required fields `agent` (valid agent ID), `kind` (`"catch-up"` or `"completed-substitution"`), and `evidence` (non-empty array of `Passage` objects).
12. `Passage`: required fields `commit` (full 40-char or 64-char lowercase hex Git commit ID), `path`, and non-empty `text`.
13. `Disposition`: required fields `id` (`obligation-<64 lowercase hex>`), `kind` (`"owner-ruling"`, `"resolved"`, or `"quotation"`), non-empty `rationale`, and non-empty `evidence` (`[Passage]`).
    `authority` (`Authority`) is optional and is required when `kind == "owner-ruling"`.
14. **Strict JSON decode:** Reuse `quota.DecodeRevisionRequest` (`internal/quota/history.go:193-211,376-400`).
    Reject missing required fields, duplicate keys, unknown fields, case aliases, and trailing bytes.
    **[CHECK FIRST — codex-1]** Go `encoding/json` matches struct tags case-insensitively even with `DisallowUnknownFields()`.
    Both round-03 files require exact lowercase JSON keys (`round-03/codex-1.md:66,68`, `round-03/hermes-1.md:183`).
    Add an exact lowercase key check so case aliases like `"Idea"` fail with `manual membership: invalid field <field>`.
15. **Path safety:** Require clean, slash-normalized, deck-relative paths (`filepath.ToSlash(filepath.Clean(p)) == p`) without `..` escapes.
    Require regular Git blobs (mode `100644` or `100755`, never symlink `120000`).
    Restrict `Passage.path` to `parley-deck/ideas/<slug>/`.
    Restrict `Authority.path` to `parley-deck/inbox/user-to-<agent>_<slug>_<topic>.md` or `parley-deck/inbox/archived/user-to-<agent>_<slug>_<topic>.md`.
16. **Frontmatter duplicate check:** Reject duplicate authority frontmatter keys in `00-prompt.md` (`idea`, `participants`, `track`, `facilitator`, `implementer`).
    Ignore display-only `excluded:` and `implementer_reassigned:` markers as membership authority (`COOPERATION.md:483`).
17. **Derived data only:** Derive initial roster, effective track, prior prompt bytes, filed historical votes, and retained obligations from verified Git trees.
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
   - Require one labelled blockquote for the selected answer and option, and match `Authority.quote` verbatim inside it.
     Reject a `quote` confined to the question text or to an unselected option.
   - Decode the fenced JSON block strictly with exact lowercase keys and no duplicate or unknown keys.
     Match every field against `Change` (`idea`, ordered `before`, ordered `after`, exact `admissions`) or `Disposition` (`idea`, `id`).
   - Verify `Authority.commit` lies on the accepted idea lineage.
     Require `Authority.commit` to be a strict ancestor of the commit that first publishes that `Change` or `Disposition`.
   - For new decisions, commit the relay before the prompt change, then publish the prompt change and complete record together.
   - For a retrospective membership relay (`Authority.commit` is after the transition commit), require `Change.prior_ruling`.
     Verify `prior_ruling.commit` lies on the accepted idea lineage and equals or precedes the transition commit.
     Verify `prior_ruling.text` verbatim at `prior_ruling.commit:prior_ruling.path`.
     Verify that passage quotes the same owner selection and authorizes the same membership transition.
   - A later legitimate inbox archive or deletion never invalidates a committed relay (`internal/quota/authority.go:16-18`).
   - `PRIMARY` `quota.ValidateAuthority` checks attribution and committed content, not human identity or truth of testimony (`internal/quota/authority.go:16-18`).
     `DERIVED` Independent deck review still checks that the structured JSON matches the selected owner option.

### 4. Membership reader, check order, and legacy boundary

`DERIVED` Integrate the manual reader at `internal/protocol/quota.go`, `internal/protocol/workspace.go`, `internal/membership/revision.go`, and `internal/consensus/consensus.go`:

1. **Where it runs:**
   - `protocol.QuotaMembers(ideaDir, fallback)` (`internal/protocol/quota.go:150-165`) returns `(current, known, err)` for `consensus.Status`, `consensus.findIdea`, `consensus.AppendSignoff`, and driver callers.
   - `protocol.readIdeas(path)` (`internal/protocol/workspace.go:334-380`) batches manual-record discovery once per workspace read.
     It sets `IdeaStatus.Participants = current` and surfaces manual errors into `IdeaStatus.QuotaPending`.
   - `membership.RecordManual` and `membership.Revise` (`internal/membership/revision.go:17-27,81-96`) check the mixed-store gate before any quota mutation or import.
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
     Walk the path history of `membership-history.json` along the idea lineage.
     Freeze `version`, `idea`, and `kickoff` at first publication.
     Require every later revision to keep prior `changes` and `dispositions` as exact ordered prefixes.
     Accept a byte-identical retry; reject edits, truncation, removal, or conflicting histories from two merge parents.
   - Step 4 (Strict JSON schema and syntax): Decode with strict lowercase exact-key validation.
     Verify field formats, unique IDs, paths, and hex digests.
   - Step 5 (Prompt lineage and transitions): Replay `00-prompt.md` from `kickoff` to `HEAD` along the accepted idea lineage.
     Enumerate every chronological commit that changes ordered `participants:` (even if a later commit reverses it).
     Match those transitions one-to-one with `changes`.
     Verify `Change.before == current`, `parentTree` prompt roster `== before`, and `transitionCommit` prompt roster `== after`.
     Reject an earlier prompt commit before `kickoff` with a different roster, an unrelated branch, or an unexplained `track:` change.
   - Step 6 (Owner authority): Verify `Change.authority` (and `Change.prior_ruling` when retrospective) with strict commit precedence.
   - Step 7 (Admissions): For every agent in `after` absent from `before`, verify one matching `Admission`.
     Reject extra admissions and prohibited §5 returns.
     Enforce the §5 solo exception if `len(after) < 2`.
     - `catch-up`: validate committed `round-01/<agent>.md` and bound prior rounds with `ValidateQuotaCatchup` (`internal/protocol/quota_manual.go:90-117`) on committed Git tree bytes.
     - `completed-substitution`: allow only an owner-approved, completed mid-idea replacement in a hand-run idea.
       Require the owner decision to name the departing implementer and the prior facilitator as successor.
       Verify passages from `parentTree:00-prompt.md` (old `implementer` and `facilitator`) and `transitionCommit:00-prompt.md` (reassigned `implementer`).
       Verify passages from `IMPLEMENTATION.md` (completed execution record) and `review/consensus.md` (original signoffs by the successor and a different eligible reviewer).
       Parse committed review bytes with `parseDocument` to avoid recursive membership checks.
       Grant zero automatic role, waiver, withdrawal, or single-reviewer exceptions.
   - Step 8 (Advance rosters and check live prompt): Set `current = after` and `known = union(known, after)`.
     Verify live `00-prompt.md` and `HEAD:00-prompt.md` match final `current`, `idea`, and effective `track` (ordinary `status:` updates remain valid).
     Pass the verified `current` roster and the same prompt bytes to `reviewConsensusVoters` (`internal/consensus/consensus.go:161-169`).
     A mutable `status:` never disables these checks.
   - Step 9 (Votes and obligations): Derive `FiledVote` entries and `CaptureQuotaObligations` items from each departing agent's `parentTree`.
     Then verify every `Disposition` entry.

### 5. Git evidence rules: strict predecessor, merges, non-Git copies, and shallow checkouts

- **Strict predecessor:** `Authority.commit` must be a strict ancestor of commit `P` that first publishes that `Change` or `Disposition`.
  That means `Authority.commit != P` and `Authority.commit` is an ancestor of `P`.
  `PRIMARY` `git merge-base --is-ancestor 7231049 7231049` exited `0`, whereas `7231049` against `7231049^` exited `1` (`round-03/codex-1.md:39`, `round-03/hermes-1.md:72`).
  `DERIVED` One commit that adds a relay and a record together fails with `manual membership: invalid owner authority`.
  Every evidence commit (`Passage.commit`, `Authority.commit`, `kickoff`, transitions) must lie on the accepted idea lineage.
  A merge of an unrelated branch cannot establish an earlier owner decision.
- **Merge commits with two parents** **[CHECK FIRST — codex-1]**:
  `PRIMARY` `git show --format="%P" -s d05158a` returns two parents (`604ccfc` mainline and `b1702cd` PR branch).
  `PRIMARY` `COOPERATION.md:1093-1100` integrates idea branches via `--no-ff` merges where the idea branch is the second parent (`round-03/hermes-1.md:150-155`).
  `DERIVED` Do NOT use `--first-parent` across integration merges.
  Follow the parent that supplies `parley-deck/ideas/<slug>/00-prompt.md` and `membership-history.json`:
  - If only one parent carries the idea files, follow that parent.
  - If both parents carry `membership-history.json`, accept identical history or a merge where one parent's record is an exact ordered prefix of the other's.
  - Refuse incompatible histories from two parents (`manual membership: history changed` for conflicting record prefixes; `manual membership: invalid roster transition` for conflicting prompt lineages).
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

### 6. Filed votes of a former member and pre-write check in `AppendSignoff`

`DERIVED` For every removed agent (`in Change.before`, absent from `Change.after`), derive `FiledVote` entries `{agent, document, source_blob, block_sha256}` from that transition's `parentTree`:

1. Inspect `consensus.md`, `review/consensus.md`, and `FINAL.md` in `parentTree`.
2. Use `parseDocument`'s signoff boundaries (`internal/consensus/consensus.go:588-628`).
   Normalize `\r\n` to `\n` and trim outer whitespace of each signoff block before the SHA-256 hash.
3. For an active consensus file that has historical votes from former members (`in known`, absent from `current`):
   - Normalize `\r\n` to `\n` for both the active file and the pre-change source bytes.
   - Require the active file to start with the complete normalized pre-change decision prefix through the last filed historical block.
   - After that prefix, permit only separator whitespace and complete signoff blocks from agents eligible at filing time.
   - Match each derived historical block for that document exactly once.
   - Validate multiple sequential departures against each departing member's own pre-change tree.
4. **Archived replacement draft:** A team can archive a blocked draft (such as `review/consensus-cycle-NN-blocked.md`) and write a fresh `review/consensus.md`.
   Accept that replacement ONLY when an archived file in the same idea preserves the exact pre-change decision bytes and filed votes.
   Reject any signoff by the former member in the fresh draft (`line N: unrecorded historical signoff for <agent>` and `malformed`).
   If a historical vote disappears and no archived file preserves the exact prior decision bytes, report `missing historical signoff for <agent>` and `malformed`.
5. **Pre-write check in `AppendSignoff`:**
   `PRIMARY` `AppendSignoff` validates at `internal/consensus/consensus.go:301-327`, opens the file at line `334`, writes at line `342`, and calls `Status` at line `345`.
   `DERIVED` Run the same historical-vote and decision-prefix check in `AppendSignoff` before line `334`.
   A corrupted or mismatched consensus file then fails with zero disk writes.
   Keep existing current-member append guards (`unknown participant %q` at `:279-281` and `unknown current participant %q` at `:305-307`).
   Keep existing finalization and driver gates (`internal/consensus/consensus.go:401-425`, `internal/driver/consensus.go:45-51`).
   Preserve all original signoff bytes in `Summary.Signoffs`.

### 7. Retained obligations and dispositions

`DERIVED` Share the `CaptureQuotaObligations` predicates and `obligation-` ID hash (`internal/protocol/quota_retained.go:23-39,54-93`) between the filesystem walker and the Git-tree walker:

1. Run capture on every departing member's `parentTree` and its archived consensus files (`strings.Contains(base, "consensus") || base == "FINAL.md"`).
   Scan participant `round-NN/` and `review/round-NN/` files for `finding` and `dispute`.
   Use the exact existing ID formula `obligation-` + SHA-256(`kind + "\x00" + agent + "\x00" + path + "\x00" + text`).
2. Every derived obligation starts `open`.
   Exclusion alone disposes of nothing.
3. Each `Disposition` in `History.dispositions` must match one derived obligation ID.
   Reject duplicate IDs or IDs absent from the derived set.
   A later commit may append a new `Disposition` to `History.dispositions` with no new `Change`, if prior prefixes stay intact.
4. **Disposition kinds and required independent evidence:**
   - `owner-ruling` (required to clear a `veto`): require `authority` (valid committed `from: user` relay with `## Veto decision` JSON `{idea, id}`).
     Also require a `Passage` with `authority.quote` verbatim in the next canonical independent artifact, plus independent `Passage` repair evidence.
   - `resolved` (for `finding` or genuine `dispute`): require non-empty `rationale` and exact `Passage` evidence from a canonical independent review or signed consensus in the same idea.
     Verify the evidence author differs from both the implementer and the departing author.
   - `quotation` (for lexical `DISPUTED` hits): require `Passage` evidence for the original quoted line.
     Also require an independently accepted disposition in the same idea (canonical independent review or signed consensus).
5. **Triage effect:** Any open obligation populates `Summary.Retained` as `<id>: <kind> from <path>` and sets `TriageBlocked` unless `TriageMalformed` applies.
   Keep an active veto in force until its exact identified block has a verified `owner-ruling` disposition.

### 8. Exact error messages, triage results, and round-03 reconciliations

`DERIVED` Return these exact error strings at the membership boundary (angle brackets denote actual IDs, field names, or paths).
Return no signer lists on any membership error.
Keep all existing quota-only and consensus document errors unchanged.

| Condition | Exact message or triage result |
| --- | --- |
| Both stores exist (`quota-kickoff.json` or `quota-history/`, even empty, plus `membership-history.json`) | `conflicting membership stores: both quota history and membership-history.json exist` |
| Non-Git copy, shallow clone, or missing Git commit/blob/ancestry | `manual membership: Git evidence unavailable` |
| Working record differs from `HEAD`, deleted record (worktree or committed), symlinked record, or rewritten/conflicting prefix | `manual membership: history changed` |
| Invalid JSON shape, duplicate/unknown key, case alias, trailing bytes, version, list, or ID | `manual membership: invalid field <field>` |
| Bad path, symlink, `..` escape, wrong file type, digest mismatch, or absent passage | `manual membership: invalid evidence <path>` |
| Incomplete lineage, wrong kickoff, skipped/unexplained change, conflicting prompt parent, or inconsistent transition | `manual membership: invalid roster transition` |
| Missing, same-publication, wrong-selection, or mismatched owner relay (or missing/invalid `prior_ruling`) | `manual membership: invalid owner authority` |
| Invalid admission, extra admission, incomplete `completed-substitution`, or prohibited §5 return | `manual membership: invalid admission for <agent>` |
| Live `00-prompt.md` idea, roster, or effective track differs from final replay | `manual membership: prompt differs from recorded membership` |
| Invalid, duplicate, unknown-ID, or unverified obligation disposition | `manual membership: invalid disposition for <id>` |
| New, altered, duplicated, or replayed former-member signoff (or altered decision prefix above it) | `line N: unrecorded historical signoff for <agent>` and `malformed` |
| Removed historical vote with no preserved archived decision | `missing historical signoff for <agent>` and `malformed` |
| Open retained obligation | `blocked` with `<id>: <kind> from <path>` in `retained_obligations` |
| Direct `AppendSignoff` by a former member | existing `unknown participant %q` (`internal/consensus/consensus.go:279-281`) |

**[CHECK FIRST — codex-1] Reconciled round-03 detail differences:**

1. **Merge-parent conflict errors (`manual membership: history changed` vs `manual membership: invalid roster transition`):**
   `round-03/codex-1.md:135,138` maps prefix rewrites to `manual membership: history changed` and conflicting parents to `manual membership: invalid roster transition`.
   This draft maps conflicting `membership-history.json` prefixes from two merge parents to `manual membership: history changed` (step 3).
   It maps conflicting `00-prompt.md` lineages from two merge parents to `manual membership: invalid roster transition` (step 5).
   Each error then matches the exact check step that fails.
2. **Exact `retained_obligations` entry format:**
   `round-03/codex-1.md:145` wrote "`blocked` with the obligation ID in `retained_obligations`".
   `round-03/hermes-1.md:281` wrote "`blocked` with `<id>: <kind> from <path>` in `retained_obligations`", which matches `internal/consensus/consensus.go:143`.
   This draft selects `<id>: <kind> from <path>` so manual and quota retained obligations share one format.
3. **Line range for `review/round-07/hermes-1.md` on `addons-ste100`:**
   `round-03/codex-1.md:22` cited `304-311`; `round-03/hermes-1.md:58` cited `306-311` and `:332` cited `304-311`.
   `PRIMARY` On `7231049`, line `304` is `### 10. Closure of round-06 findings` and lines `306-311` are the closure prose and table.
   This draft selects `304-311` to include the section heading and full table.
4. **Line range for `review/round-06/hermes-1.md` on `addons-ste100`:**
   `round-03/codex-1.md:22` and `round-03/hermes-1.md:57` both cited `27-34`.
   `PRIMARY` On `7231049`, line `27` is `## User direction`, line `31` is the verbatim quote, and line `34` ends the concurrence.
   This draft selects `27-34` (instead of `round-02/hermes-1.md:134`'s `27-32`).
5. **Size estimate range (`400-650` vs `400-620`, `250-400` vs `260-400`):**
   `round-03/codex-1.md:152` estimated `400-650` production lines and `250-400` test lines; `round-03/hermes-1.md:289,299` estimated `400-620` and `260-400`.
   This draft records the wider range (`400-650` production lines and `250-400` test lines) as an estimate, not a hard limit.
6. **Explicit 7-file production list (`internal/membership/revision.go`):**
   `round-03/codex-1.md:86` required the mixed-store check at `internal/membership/revision.go:17-27` and named six other files at `:151`.
   `round-03/hermes-1.md:296` listed `internal/membership/revision.go` explicitly as file 6 of 7.
   This draft lists all 7 production files explicitly.

### 9. Files to change

`DERIVED` Change seven production files (~400-650 lines total) and add two test files (~250-400 lines total):

1. `internal/protocol/manual_membership.go` (new): JSON types, strict lowercase decode, Git pin, and multi-parent history and prompt replay.
   Also `Authority` and `prior_ruling` checks, admission checks, `FiledVote` derivation, retained-obligation Git-tree capture, and disposition checks.
2. `internal/protocol/quota.go`: mixed-store refusal and `QuotaMembers` dispatch to `ReadManualMembership` with zero fallback once detected.
3. `internal/protocol/quota_retained.go`: factor shared capture predicates and `obligation-` ID hash for both filesystem and Git-tree walkers.
4. `internal/protocol/workspace.go`: batch `membership-history.json` detection once per `readIdeas` call (`:334-380`), resolve `current`, and set `IdeaStatus.QuotaPending` on errors.
5. `internal/consensus/consensus.go`: enforce decision-prefix and `FiledVote` block checks in `Status` and in `AppendSignoff` before mutation (`:301-334`).
   Also merge unresolved manual obligations into `Summary.Retained` and `TriageBlocked`.
6. `internal/membership/revision.go`: enforce the mixed-store check before `RecordManual` or `Revise` mutates quota state (`:17-27,81-96`).
7. `.github/workflows/tests.yml` (at line `39`, `actions/checkout@v4`): add:
   ```yaml
   with:
     fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}
   ```
   This gives Ubuntu and macOS full Git history and keeps experimental Windows at depth `1` (`00-prompt.md:83`).
   Do not waive a depth-1 Windows failure if a manual record is present.
8. `internal/protocol/manual_membership_test.go` (new): protocol and Git-evidence unit tests.
9. `internal/consensus/manual_membership_test.go` (new): consensus, signoff, obligation, legacy compatibility, and live-deck corpus tests.

### 10. Required tests

`DERIVED` Implement every test case below across the two new test files, and keep all existing tests intact:

**A. `internal/protocol/manual_membership_test.go`:**
1. Valid replays: normal publication (relay strictly precedes prompt + record), retrospective publication with `prior_ruling`, two sequential transitions, identical retry, and second-parent integration merge.
2. Authority refusals: same-commit relay + record (`manual membership: invalid owner authority`), retrospective relay without `prior_ruling`, `quote` in question or unselected option, mismatched JSON block, and wrong `to:`/`from:`/`idea:`.
3. Roster and admission refusals: outsider in `initial` or `after`, kickoff drop with `round-01/` file, unauthorized signer removal, incomplete `completed-substitution`, extra admission, and prohibited §5 return.
4. Lineage refusals: omitted reversed change, unexplained `track:` change, wrong `kickoff`, conflicting merge prefixes, and unrelated-branch evidence commit.
5. Mixed-store refusals: `quota-kickoff.json` + `membership-history.json`, and empty `quota-history/` + `membership-history.json` (`conflicting membership stores: both quota history and membership-history.json exist`), plus before `RecordManual` and `Revise`.
6. Decode and path refusals: duplicate JSON keys, unknown fields, uppercase key aliases, trailing bytes, and duplicate authority keys in `00-prompt.md`.
   Also test symlinks, `..` escapes, worktree edits, deletions, and live roster/track drift.
7. Non-Git and shallow checkouts: ordinary non-Git legacy idea (unchanged), and recorded non-Git copy with and without relay (`manual membership: Git evidence unavailable`).
   Also test depth-1 shallow clone (fails closed, zero `git fetch`) and unshallowed clone (passes).
8. Workspace batching (`readIdeas`): surfaces manual membership error in `IdeaStatus.QuotaPending` without workspace read failure.

**B. `internal/consensus/manual_membership_test.go`:**
1. `addon-skills-ste100-alignment` Git fixture: `QuotaMembers` returns `current=[hermes-1, claude-1]` and `known=[codex-1, hermes-1, claude-1]`.
   Design `Status` returns `partial` (`missing: [claude-1]`, zero errors); review `Status` returns `ready` (zero missing, zero errors).
2. Historical vote refusals: forged former signoff in `review/consensus.md`, altered decision prefix above a filed signoff, altered signoff block, and duplicated historical block.
   Also test a removed historical vote without an archive (`malformed` with exact error texts).
3. Replacement and pre-write checks: archived blocked draft plus clean fresh replacement draft (valid), current-member `AppendSignoff` (valid), and former-member `AppendSignoff` (`unknown participant`, zero writes).
   Also pre-write refusal in `AppendSignoff` on corrupted historical prefix/block (zero writes), and `Finalize` refusal when `blocked` or `malformed`.
4. Obligations and tracks: preserved historical reservation, open vs. disposed archived veto (`owner-ruling`), finding (`resolved`), and lexical `DISPUTED` hit (`quotation`).
   Cover design, deliberation review, and standard review, and reject missing or non-independent disposition evidence.
5. Legacy no-store compatibility across all seven `excluded:` ideas on `main` (`bef2f57`):
   `PRIMARY` Baseline on `parley 1.57.0` (`round-01/codex-1.md:64-72`, `round-03/codex-1.md:154`): five read `ready`/`ready` (`meta-protocol-change-driver-unstall`, `meta-protocol-change-participant-dropout-review-gate-timing`, `meta-protocol-change-participant-dropout`, `meta-protocol-change-quota-auto-exclude`, `meta-protocol-change-ste100-output-format`).
   `protocol-generation-bias` reads `reserved`/`reserved`, and `meta-protocol-change-participants-optional` reads `partial` with no review file.
6. **Two live-deck corpus tests:**
   - Keep `TestLiveDeckConsensusCorpusMalformedNotAboveBase` (`internal/consensus/consensus_gate_regression_test.go:88-113`) and `const baseMalformed = 9` untouched (`00-prompt.md:70`).
   - Add `TestLiveDeckConsensusCorpusNoStatusErrors` in `internal/consensus/manual_membership_test.go`.
     Sweep every `parley-deck/ideas/*/consensus.md` with no hardcoded total count, and fail on any non-nil `Status` error with its path.
     Verify the exact nine baseline malformed identities on `main`:
     `PRIMARY` Verified on `e580294` (88 files, 0 errors, 9 malformed): `integrate-parley-bidding-addon`, `loop-engineering-research`, `meta-protocol-change-devx-speed`, `parley-design-skills`, `protocol-restructure-appendices`, `readme-skill-catalogue`, `skills-cli-install-path`, `sync-skill-protocol-fallback`, `track-aware-driver`.

**C. Existing tests unchanged:**
- `internal/consensus/quota_test.go` (`:54,87,120,138,171`) and `internal/membership/revision_test.go` (`:19,136,197`) pass with zero changes.

### 11. Acceptance criteria

`DERIVED` Implementation completes only when every check below passes (obey host limits on this Mac; run full `go test ./...` on GitHub CI):

- **AC-1 (Build and vet):**
  Command: `go build ./... && go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/...`
  Expected: exit `0`, zero warnings or errors.
- **AC-2 (Targeted package tests on host, bounded parallelism):**
  Command: `go test ./internal/protocol ./internal/consensus ./internal/quota ./internal/membership -count=1 -p 2`
  Expected: exit `0`; all new manual-membership tests and existing quota/revision tests pass.
  `TestLiveDeckConsensusCorpusMalformedNotAboveBase` passes (`88` checked on `main`, `9` malformed, base `9`), and `TestLiveDeckConsensusCorpusNoStatusErrors` passes (`0` errors, exact 9 baseline malformed identities).
- **AC-3 (Untouched constraints check):**
  Command: `git diff origin/main -- internal/consensus/consensus_gate_regression_test.go parley-deck/COOPERATION.md`
  Expected: empty diff.
  Zero changes to `const baseMalformed = 9`, `COOPERATION.md`, or the nine baseline malformed `consensus.md` files.
- **AC-4 (CI checkout and full suite on GitHub Actions):**
  On PR CI for `excluded-known-signer`, `.github/workflows/tests.yml` uses `fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}`.
  Both `go build & test (ubuntu-latest)` and `go build & test (macos-latest)` pass `go test ./... -count=1 -timeout 45m`.
- **AC-5 (Post-release verification on repaired `addons-ste100` — after approved CLI release):**
  Commands on repaired `addons-ste100`:
  1. `parley consensus status --dir . --json addon-skills-ste100-alignment` -> `triage: "partial"`, `participants: ["hermes-1", "claude-1"]`, `missing: ["claude-1"]`, zero errors, zero retained obligations.
  2. `parley consensus status --dir . --review --json addon-skills-ste100-alignment` -> `triage: "ready"`, `participants: ["hermes-1", "claude-1"]`, zero missing, zero errors, zero open obligations.
  3. `go test ./internal/consensus -run 'TestLiveDeckConsensusCorpus' -count=1 -p 2 -v` -> both corpus tests pass (`89` checked, `9` malformed, exact baseline 9, `0` status errors).
  4. `git diff 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md parley-deck/ideas/addon-skills-ste100-alignment/consensus.md parley-deck/ideas/addon-skills-ste100-alignment/FINAL.md parley-deck/ideas/addon-skills-ste100-alignment/review/consensus.md` -> empty diff.

### 12. Steps for `addon-skills-ste100-alignment` after the approved CLI release

`DERIVED` Execute these steps on branch `addons-ste100` (PR 89) only AFTER the owner approves the CLI and skill release and the new binary ships.
Keep `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` byte-identical to `7231049e6ce59f43075d3ef546450b41a925bd19`, and add no retroactive signoff:

1. **Commit 1 (two retrospective owner relays by `claude-1`):**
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
   - Commit both relay files first, so Commit 1 is a strict predecessor of the `membership-history.json` commit.
2. **Commit 2 (`membership-history.json`):**
   - Add `parley-deck/ideas/addon-skills-ste100-alignment/membership-history.json` with:
     - `version`: `1`, `idea`: `"addon-skills-ste100-alignment"`, `kickoff`: `"91e2f2d04331d19c1192fd7fe7f543153c1d9186"`.
     - One `Change`: `before: ["codex-1", "hermes-1"]`, `after: ["hermes-1", "claude-1"]`.
       Bind `authority` to Commit 1's membership relay (`path`, `commit`, `blob`, `sha256`, `quote`).
       Bind `prior_ruling` to `fcc759a6e40578e17752a159456de87f74a91180:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md:99-107`.
       Bind `admissions` for `claude-1` (`completed-substitution`) to `9543d02bd8e8622426a11f09e99b9209c823f2e5:00-prompt.md`, `4425038cf0c043badfc4ae3074241d0b30bc1a84:00-prompt.md`, `7231049e6ce59f43075d3ef546450b41a925bd19:IMPLEMENTATION.md:2-9,4303-4319`, and `7231049e6ce59f43075d3ef546450b41a925bd19:review/consensus.md:24-35,129-135`.
     - Two `Dispositions`:
       1. `id`: `"obligation-b25aae8e5cbe8a007e2ba9c9dc4505692813df2c29d445af45e403fd543ba0fb"`, `kind`: `"owner-ruling"`, bound to Commit 1's cycle-5 relay (`authority`), `7231049e6ce59f43075d3ef546450b41a925bd19:review/round-06/hermes-1.md:27-34`, and `7231049e6ce59f43075d3ef546450b41a925bd19:review/round-07/hermes-1.md:304-311`.
       2. `id`: `"obligation-8ab536117b2e5fa89afcac47284b5eb1b55e7f77a04e036c3fca53a3c52b4bf8"` (`PRIMARY` from `9543d02:round-01/codex-1.md:131`), `kind`: `"quotation"`, bound to `9543d02bd8e8622426a11f09e99b9209c823f2e5:round-01/codex-1.md:131` and `9543d02bd8e8622426a11f09e99b9209c823f2e5:consensus.md:441`.
   - Replay locates transition `4425038cf0c043badfc4ae3074241d0b30bc1a84` (parent `9543d02bd8e8622426a11f09e99b9209c823f2e5`).
     It derives `codex-1`'s design vote from `9543d02:consensus.md` (blob `25a2a9a8caf60316c79c3805d72e1c53caea0eae`, lines `500-503`, normalized block SHA-256 `556fd728318dbb32f136eb5b310b8554e92e743d8a532b5d1909a99c65d7b24a`).
3. **Verify and merge PR 89:** Run AC-5 checks.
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
- `DERIVED` **Full retained-obligation scan vs. active-file-only scan:** Archived consensus files stay in `CaptureQuotaObligations`, so `addons-ste100` needs two dispositions and a second retrospective relay.
  We accept this cost because a narrower filter risks a lost veto and still leaves lexical `DISPUTED` hits open.
- `DERIVED` **CI depth on Ubuntu/macOS vs. experimental Windows:** Only Ubuntu and macOS use `fetch-depth: 0`; Windows stays at depth `1` (`00-prompt.md:83`).
  A depth-1 Windows run can fail `TestLiveDeckConsensusCorpusNoStatusErrors` once a manual record lands on `main`, and that error is not waived.

## Open items deferred to implementation

`DERIVED` No design decision remains open.
One follow-up is deferred to a separate idea, and these implementation details remain for `codex-1` (verified by `hermes-1` in Phase 6):

1. **Deferred follow-up idea — `closed-idea-quorum-integrity`:** General tamper protection for closed ideas that have neither `quota-kickoff.json` nor `membership-history.json` (`organizer-notes.md:66-74`, `round-03/codex-1.md:21`, `round-03/hermes-1.md:343`).
   Out of scope for this idea.
2. **Git command batching and caching:** Exact `git log` / `git cat-file` invocation shape inside `internal/protocol/manual_membership.go` and `readIdeas` (`internal/protocol/workspace.go:334-380`).
   Keep status sweeps over ~90 ideas fast and avoid redundant Git subprocesses.
3. **Helper layout and signatures:** Exact structure of `ReadManualMembership`, `UnresolvedManualObligations`, historical-vote preflight helpers, and shared `CaptureQuotaObligations` predicates across `internal/protocol` and `internal/consensus`.
4. **Exact lowercase JSON key check:** Inspect raw JSON token keys in a wrapper around `quota.DecodeRevisionRequest` or in a helper inside `internal/protocol/manual_membership.go`.
   Ensure uppercase key aliases fail with `manual membership: invalid field <field>`.
5. **Exact `completed-substitution` passage checks:** Exact substring and frontmatter checks over `parentTree:00-prompt.md`, `transitionCommit:00-prompt.md`, `IMPLEMENTATION.md`, and `review/consensus.md`.
   Accept valid substitutions without brittle line-number coupling.
6. **Archived replacement-draft discovery scope:** Define the scan rule inside the idea directory (`review/` or idea root).
   Use it when the reader checks that an archived file preserves a replaced vote byte-for-byte.
7. **Post-release PR 89 backfill execution:** Write the two retrospective relays and `membership-history.json` on `addons-ste100` (section 12).
   Run this step only after the owner approves and ships the CLI and skill release.

## Comparison & blind spots

### Coverage, contradictions, and unique insights

- **Converged core:** Both participants independently confirmed the root cause (`internal/protocol/quota.go:150-165`, `internal/consensus/consensus.go:125,676`).
  Both rejected `excluded:` markers, disk-file inference, and `COOPERATION.md` edits.
  Both converged on `membership-history.json`, strict Git-lineage replay, decision-prefix + block-hash vote checks, full obligation capture, `partial`/`ready` targets, and `TestLiveDeckConsensusCorpusNoStatusErrors`.
- **Contradictions resolved:** Round 1 diverged on storage (`membership-history/` by `codex-1` vs. manual `quota-kickoff.json` by `hermes-1`); `hermes-1` withdrew manual quota mode in round 2.
  Round 2 diverged on unrecorded closed-idea tamper checks (`closed-quorums.json` by `codex-1` vs. Git-only check by `hermes-1`) and shallow offline snapshots.
  Both withdrew those mechanisms in round 3 after `organizer-notes.md:66-74` and `codex-1`'s single-commit forgery proof.
  No verdict conflict (§15.3) or `DISPUTED` claim exists.
- **Covered only by `codex-1`:**
  - Caught the `110` vs `111` directory count error in `source-context/evidence.md` (`round-01/codex-1.md:117-118`, corrected in `evidence.md:125-130`).
  - Found that `protocol-overlay-local-extension/FINAL.md:6-7` omits `opencode-1` from `participants:` (`round-01/codex-1.md:101`).
  - Identified that `CaptureQuotaObligations` matches BOTH `review/consensus-cycle-05-blocked.md:90` and `round-01/codex-1.md:131` (`round-02/codex-1.md:43`).
  - Proved the single-commit snapshot forgery attack and the decision-prefix forgery attack against `(agent, document, block_sha256)` alone (`round-03/codex-1.md:39,43`).
  - Spotted the write-before-status hazard in `AppendSignoff` (`internal/consensus/consensus.go:301-345`) and the mixed-store check before `membership.RecordManual` (`internal/membership/revision.go:17-27`).
- **Covered only by `hermes-1`:**
  - Audited all six non-test callers of `protocol.QuotaMembers` and traced how a non-required `known` signer's `❌ BLOCK` sets `hasBlock` (`round-01/hermes-1.md:40-50`).
  - Refuted `closed-quorums.json` / `closed-quorum.json` against non-Git unit tests (`consensus_test.go:164-215`, `app_test.go:940-980`, `impl_test.go:140-189`), `repro.sh`, the 93 vs. 86 `FINAL.md` count, and five `status: complete` malformed ideas (`round-02/hermes-1.md:72-85`).
  - Surfaced `readIdeas` error propagation into `IdeaStatus.QuotaPending` (`internal/protocol/workspace.go:358-365`) and multi-parent `--no-ff` merge traversal (`d05158a`, `COOPERATION.md:1093-1100`, `round-03/hermes-1.md:150-155`).
  - Derived the exact `obligation-` SHA-256 IDs for both `addons-ste100` retained obligations via `internal/protocol/quota_retained.go:36`.

### Role concentration (§15.5) and facilitator scope recommendation

- `claude-1` is the pure facilitator (`organizer-notes.md:10`); it is neither in `participants:` nor the drafter.
- `hermes-1` is a participant, consensus drafter, and Phase 6 independent reviewer; `codex-1` is a participant and Phase 5 implementer (`00-prompt.md:7-11`).
  No facilitator-drafter concentration exists, and drafter and implementer stay separate.
  This file still includes `## Drafter position changes` below per the brief and §15.5 discipline.
- **Facilitator scope recommendation not selected by owner:** After round 03, `claude-1` escalated the design size (7 files, ~400-620 production lines, ~260-400 test lines, CI change).
  `claude-1` recommended `"Štíhly návrh (Recommended)"` (a lean variant with no Git replay and no CI change).
  The owner did not select that recommendation and explicitly chose `"Plný návrh"` (Full design) (`scope-ruling.md:14-24`).
  Both participants and the facilitator must track implementation size and review cost in Phases 5-8 so complexity stays bounded to the agreed spec.

### Correlated agreement and falsifiers (§15.6(b))

- **Shared-prior warning:** Both participants (`codex-1` and `hermes-1`) are large language models of a similar kind of training.
  Unanimity between them is a shared prior, not independent proof of correctness.
  Sequential cross-review in rounds 2 and 3 (`codex-1` first, then `hermes-1`) also increases anchoring on the first author's framing and schema.
- **What would make the agreed design wrong:**
  1. **Unexercised Git-replay edge cases:** Rebased branches, octopus merges, rename commits (`git mv`), cherry-picks, or root-commit prompts can break parent traversal.
     Neither participant tested those topologies in code.
  2. **Performance regression in `readIdeas` / corpus sweeps:** Per-commit `git show` or `git log` subprocesses across long history can slow down `parley status` and CI runs.
  3. **Semantic gap in owner relay verification:** `quota.ValidateAuthority` proves committed bytes and attribution, not accurate interpretation of an ambiguous Slovak chat option.
     If deck review misses a semantic mismatch between the quote and `## Membership decision`, the CLI accepts it.
  4. **Over-strict `prior_ruling` or `completed-substitution` coupling:** Tight text checks on historical files (`organizer-notes.md`, `IMPLEMENTATION.md`, `review/consensus.md`) can make future hand-run substitutions brittle.
  5. **Unexpected interaction with existing `quota` callers:** A subtle change to `QuotaMembers` or `findIdea` error paths can break an untested `parley status`, `parley doctor`, or driver recovery path.

### Blind spots (what NO participant addressed)

1. **No participant ran the design as code:** Every check in rounds 1-3 used file reads, isolated `git` commands, or small Python scripts on existing files.
   No prototype of `internal/protocol/manual_membership.go`, the Git-replay walker, or the modified `AppendSignoff` preflight compiled or ran under `go test`.
2. **Git worktree and submodule path edge cases:** Neither participant tested `git -C` in a linked worktree (`.git` as a file) or a bare-repo worktree.
   Subdirectory checkouts with non-root `deckRoot` are also untested.
3. **Subprocess performance and CI timeout budget:** Neither participant measured the wall-clock cost of `fetch-depth: 0` plus Git replay across `go test ./...` on CI runners.
4. **Windows CI failure policy:** The design leaves Windows at `fetch-depth: 1` (`00-prompt.md:83`), where a manual record can fail `TestLiveDeckConsensusCorpusNoStatusErrors`.
   Neither participant defined how release checks separate that expected depth-1 error from real Windows portability regressions.
5. **Same-agent return and second departure:** Neither participant traced `FiledVote` decision-prefix checks across a full return cycle.
   That cycle covers departure in transition 1, return in transition 2, a new signoff, and a second departure in transition 3.
6. **CRLF and trailing-newline edge cases:** Neither participant tested byte-prefix checks after a Windows editor saves CRLF over an LF historical vote.
   Missing trailing newlines before `AppendSignoff` are also untested.

## Drafter position changes

`DERIVED` Position changes of `hermes-1` since `round-03/hermes-1.md` (the drafter's most recent round file): **None.**

`DERIVED` For audit completeness, all earlier shifts from `round-01/hermes-1.md` and `round-02/hermes-1.md` already appear in `round-02/hermes-1.md:15-29` and `round-03/hermes-1.md:15-27`:

1. `round-01/hermes-1.md:12,96-128` -> `round-02/hermes-1.md:17-19`: dropped manual mode inside `quota-kickoff.json` / `quota-history/` and two new CLI commands; adopted one idea-local `membership-history.json`.
2. `round-01/hermes-1.md:189,226-232` -> `round-02/hermes-1.md:20-24`: dropped the narrow `isConsensus` filter in `internal/protocol/quota_retained.go:55`; kept full obligation capture with independent dispositions.
3. `round-01/hermes-1.md:124,243-246` -> `round-02/hermes-1.md:25-26`: dropped `Takeover` on `RevisionDirective` and `facilitator:` authority; adopted per-member `Admission` (`catch-up` or `completed-substitution`).
4. `round-01/hermes-1.md:123,256-265` -> `round-02/hermes-1.md:27-28` -> `round-03/hermes-1.md:19-22`: dropped worktree inbox fallback and `membership-snapshots/` offline snapshots; adopted strict Git-lineage replay and CI `fetch-depth: 0` on Ubuntu/macOS.
5. `round-02/hermes-1.md:92-109` -> `round-03/hermes-1.md:17-18`: dropped the round-02 Git tamper check on unrecorded closed ideas; deferred it to `closed-idea-quorum-integrity`.
6. `round-02/hermes-1.md:122-129` -> `round-03/hermes-1.md:23-26`: dropped `(agent, document, block_sha256)` alone; adopted `codex-1`'s normalized decision-prefix check, shared `AppendSignoff` preflight, and six-type minimal schema.

## Alternatives disposition

`DERIVED` Per `COOPERATION.md` §15.6(c), every alternative evaluated across rounds 1-3 has an `ALT-` ID and decisive disposition below:

- **ALT-1 (`round-01/codex-1.md:42-47`, `round-01/hermes-1.md:73-83`):** Parse `excluded:` frontmatter markers to widen known signers. **Reject.** That violates `COOPERATION.md:483,942`, conflates kickoff drops with mid-idea exclusions, and lets one prompt edit alter quorum with no immutable record.
- **ALT-2 (`round-01/codex-1.md:42-47,101-103`, `round-01/hermes-1.md:85-94`):** Reconstruct known signers from `round-01/*.md`, `roles:`, signoff authors, or `FINAL.md`. **Reject.** `protocol-generation-bias` and `protocol-overlay-local-extension` disprove this approach, and it allows self-authorized signoffs.
- **ALT-3 (`round-01/hermes-1.md:96-128,217-222`, `round-02/codex-1.md:21-25`):** Add manual mode (`Manual: true`, `Takeover`, `parley quota init`, `parley quota revise --manual`) to `quota-kickoff.json` and `quota-history/`. **Reject.** That needs five driver exceptions, touches 9 production and 5 test files, and risks a collision with driver runs named `manual`. **Adopt** dedicated `membership-history.json`, and reuse `quota.DecodeRevisionRequest`, `quota.ValidateAuthority`, and `CaptureQuotaObligations` predicates.
- **ALT-4 (`round-01/codex-1.md:20`, `round-02/codex-1.md:11`):** Directory of hash-linked records (`membership-history/000001.json`) with a dedicated import command. **Reject.** `codex-1` withdrew it in round 2 as heavier than a single append-only `membership-history.json` verified via Git history.
- **ALT-5 (`round-02/codex-1.md:121-133`, `round-02/hermes-1.md:68-90`):** Central `parley-deck/meta/closed-quorums.json`, idea-local `closed-quorum.json`, and hard error on non-Git closed copies. **Reject.** That breaks non-Git unit tests and `repro.sh`, adds a 93-row merge-conflict registry, and exceeds the owner's ask (`organizer-notes.md:66-74`). Defer general unrecorded closed-idea tamper checks to `closed-idea-quorum-integrity`.
- **ALT-6 (`round-02/hermes-1.md:92-109`, `round-03/hermes-1.md:17-18`):** Git-only closed-prompt tamper check for ideas without `membership-history.json`. **Reject (deferred).** That exceeds the owner's ask (`organizer-notes.md:66-74`). Defer to `closed-idea-quorum-integrity`, and block all fallback once `membership-history.json` is detected.
- **ALT-7 (`round-02/codex-1.md:73,99`, `round-02/hermes-1.md:115-121`):** Prompt snapshots (`membership-snapshots/<sha256>.md`) and archive manifests for depth-1 CI or non-Git reads. **Reject.** One commit can forge record, relay, and snapshot together (`round-03/codex-1.md:39`). **Adopt** strict Git-lineage replay and CI `fetch-depth: 0` on Ubuntu/macOS.
- **ALT-8 (`round-01/hermes-1.md:189,226-232`, `round-02/codex-1.md:41-45`):** Narrow `isConsensus` (`internal/protocol/quota_retained.go:55`) to active consensus files only. **Reject.** That risks a lost archived veto and leaves `round-01/codex-1.md:131` unresolved. **Adopt** full capture with evidenced dispositions (`owner-ruling`, `resolved`, `quotation`).
- **ALT-9 (`round-02/hermes-1.md:188-189`, `round-03/codex-1.md:22`):** Dispose of the `addons-ste100` cycle-5 veto directly via `organizer-notes.md` without a second inbox relay. **Reject.** That breaks uniform authority checks. **Adopt** two retrospective `user-to-claude-1_...` inbox relays verified by one `quota.ValidateAuthority` path.
- **ALT-10 (`round-02/hermes-1.md:122-129`, `round-03/codex-1.md:31,43`):** Validate former-member signoffs by `(agent, document, block_sha256)` alone. **Reject.** An attacker can swap decision text above the signoff block with the same block hash. **Adopt** the complete normalized pre-change decision prefix plus exact block match, shared by `Status` and `AppendSignoff` preflight.
- **ALT-11 (`scope-ruling.md:21-22`, `00-prompt.md:70`):** Lean variant without Git replay ("Štíhly návrh"), or a corpus limit increase from 9 to 10 ("Len zvýšiť limit testu"). **Reject.** The owner rejected both on 2026-12-12 (`scope-ruling.md:15,19-24`), and `00-prompt.md:70` forbids a limit increase. **Adopt** the owner-selected full design ("Plný návrh").

## Signoffs

<!-- Each agent APPENDS their signoff block. Do NOT edit others' blocks. -->

### Signoff: hermes-1 — 2026-12-12
Status: ✅ ACCEPT
Notes: PRIMARY: Drafted consensus.md from the converged round-03 design of codex-1 and hermes-1, organizer-notes.md, 00-prompt.md, and parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md (owner selected full design). Verified protocol packet context_mode full (source_sha256 and packet_sha256 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15), all three verbatim owner quotes with translations, all seven addons-ste100 Git hashes, both obligation IDs, and all exact error strings against primary sources. Marked every addition and reconciled detail with [CHECK FIRST — codex-1] for codex-1 review.

### Signoff: codex-1 — 2026-12-12
Status: ❌ BLOCK
Notes: PRIMARY: All three owner quotes match 00-prompt.md and the scope ruling. PRIMARY: Git places fcc759a before transition 4425038 and the idea prompt on parent two of d05158a. PRIMARY: In a temporary fixture, parley 1.57.0 returned blocked for `Status: block` with zero errors. PRIMARY: The veto predicate at internal/protocol/quota_retained.go:78 missed that block. DERIVED: Under sections 6 and 7, a replacement draft can reach ready with that veto still open. PRIMARY: The full Phase 3 packet had source_sha256 and packet_sha256 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15 and no fallback.
Counter-proposal (required if ❌): Sections 6, 7 and 10B. For manual history, classify each active or archived signoff with the consensus parser and CanonicalStatus. Capture every valid BLOCK from a departing member. Use the existing obligation ID formula and original block text. Preserve quota-only behavior. Test `Status: block` with notes, a plain counter-proposal and no cross symbol. Archive that decision and sign a replacement. Require blocked until the identified veto has a verified owner disposition. For a CLI reopen archive, accept the original bytes followed by the Reopen reason section from consensus.go:506. Exclude that suffix from the archived vote. Sections 4, 6 and 9. Put the shared signoff byte parser below package consensus. Keep parseDocument(path) as its filesystem wrapper. The present parser reads a path, and consensus imports protocol (consensus.go:17,569–575). For completed-substitution, require an accepted closing review with the successor and a different eligible reviewer. Reject the blocked review at 4425038 even if the record also cites later execution evidence. Accept the closing review at 7231049 with its completed execution record. Check each vote against membership when the block first appeared on that decision. A later admission cannot validate an earlier vote. Apply this check on return and when the departing member filed zero votes. For an ineligible vote, return `line N: unrecorded historical signoff for <agent>` and `malformed`. Test pre-admission votes, valid post-admission votes, votes during absence, and a second departure. Sections 2 through 5 and 10A. Initialize current and known from the ordered kickoff roster. Let T identify the roster transition and P identify the first publication of its entry. Require the relay before P. For prospective changes, require the relay before T and require T = P. For retrospective changes, require T < relay < P and prior_ruling.commit at or before T. Here < means strict ancestry on the accepted idea lineage. Reject relay = T with `manual membership: invalid owner authority`. Match the relay recipient to the facilitator at the ruling. Require independent admission and disposition evidence before P, as specified in round-03/codex-1.md:80. Derive prospective transition prompt bytes from T without a Passage that references its own publication commit. Test equal commits, a different recipient, and late evidence. At a merge, compare both parents’ transition histories, including changes later reversed. Require the merge to preserve the longer compatible history. Return `manual membership: invalid roster transition` for divergent transitions with equal final rosters. Keep `manual membership: history changed` for conflicting record prefixes. Test both outcomes and a second-parent integration. Sections 4, 8 and 10B. For recorded standard and fast reviews, resolve the implementer from pinned IMPLEMENTATION.md and FINAL.md using the existing source order. Reject a live role edit that changes the required reviewers with `manual membership: prompt differs from recorded membership`. Use the full roster if the committed role is unresolved. Test a standard review with two participants and only the implementer’s signature. A worktree edit to IMPLEMENTATION.md alone must leave that review unable to close. For invalid JSON syntax or trailing data, use the literal `manual membership: invalid field <record>`. For a duplicate or unknown key, report the exact key. Sections 1 and 10 through 12. Use `parley consensus signoff`, the verb at internal/app/app.go:565. AC-1 through AC-4 verify the implementation before release. AC-5 verifies PR 89 after the approved release. Before AC-5, integrate the released source, both corpus tests and the CI checkout change into addons-ste100. Preserve the original idea commits. At 7231049, only the old corpus test exists. Require AC-5.3 to show PASS for both named tests. Count every design path in that checkout. The current two trees together contain 90 distinct design paths. Keep the nine listed malformed identities and zero status errors. Use a self-contained Git fixture in pre-release CI. For AC-3, add `--exit-code` to the diff. For each of the nine slugs in section 10B.6, also run `git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"`. Use `--exit-code` for AC-5.4. Apply `GOMAXPROCS=2` and `GOFLAGS=-p=2` to each local Go command in AC-1 and AC-2.


## Reopen reason

codex-1 signed BLOCK on 2026-12-12 with a counter-proposal. The block opens round 04, the third and last cross-review round. The counter-proposal of codex-1 in this file is the starting point of that round.
