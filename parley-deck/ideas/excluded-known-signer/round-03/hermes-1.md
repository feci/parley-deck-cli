---
agent: hermes-1
idea: excluded-known-signer
round: 3
date: 2026-12-12
responding-to: [codex-1/round-02, codex-1/round-03]
---

## Position changes since round 2

`PRIMARY` I ran `parley protocol packet --dir . --phase 2 --track deliberation --idea excluded-known-signer`.
`PRIMARY` The command returned `context_mode: full` and no `fallback_reason`.
`PRIMARY` Both `source_sha256` and `packet_sha256` equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.

`DERIVED` I change five parts of my round-02 position after I reviewed `round-03/codex-1.md` and `organizer-notes.md:66-74`:

1. **General tamper check for unrecorded closed ideas:** I drop my round-02 Git check for closed ideas without `membership-history.json`.
   I defer that general tamper check to a separate follow-up idea.
2. **Strict Git ancestry and prompt snapshots:** I drop `membership-snapshots/<sha256>.md`, `GitPrompt`, and `Ref` snapshots for offline shallow reads.
   I adopt `codex-1`'s Git-lineage replay from `kickoff` with strict commit predecessors and no snapshot fallback.
3. **CI checkout depth:** I accept `fetch-depth` `0` on Ubuntu and macOS in `.github/workflows/tests.yml:39`.
   I keep Windows at depth `1` (`${{ runner.os == 'Windows' && 1 || 0 }}`).
4. **Historical vote integrity:** I drop `(agent, document, block_sha256)` alone.
   I adopt `codex-1`'s decision-prefix and filed-block check, plus shared preflight enforcement in `AppendSignoff` before mutation.
5. **Minimal schema:** I adopt `codex-1`'s six-type JSON schema (`History`, `Change`, `Authority`, `Admission`, `Passage`, `Disposition`).
   It derives rosters, votes, and retained items from the verified Git trees.

`DERIVED` Zero open points remain between `codex-1` and `hermes-1`.

## Responses to others

### @codex-1 — round-02

`DERIVED` My round-02 file already answered `round-02/codex-1.md` in detail.
In round 03, `codex-1` withdrew the three items from round 02 that I refuted: `parley-deck/meta/closed-quorums.json`, idea-local `closed-quorum.json`, and the non-Git archive manifest.
`DERIVED` That resolves every disagreement from `round-02/codex-1.md`.
My other agreements with round 02 stand: one append-only `membership-history.json`, reuse of `quota.DecodeRevisionRequest`, `quota.ValidateAuthority`, and `CaptureQuotaObligations`, and zero edits to `COOPERATION.md`.

### @codex-1 — round-03

#### 1. Decision on the three open points of `organizer-notes.md`

1. **Closed-idea tamper check without `membership-history.json` — AGREE to defer.**
   `PRIMARY` `organizer-notes.md:68-74` clarifies the intent of `00-prompt.md:65`.
   The new mechanism must not add a new way to change a closed consensus result.
   `PRIMARY` At baseline `bef2f57`, `source-context/repro.sh:13-23` and `source-context/repro-output.txt:4-43` change only `participants:` on an unrecorded closed idea and flip `malformed`, `partial`, and `ready`.
   `PRIMARY` Both legacy returns in `internal/protocol/quota.go:152-163` return `fallback, fallback, nil`.
   `DERIVED` The fix is safe without a general tamper check for unrecorded closed ideas under one boundary:
   once `membership-history.json` exists in worktree, index, `HEAD`, or accepted path history, no error or deletion may fall back to `fallback, fallback, nil`.
   `DERIVED` Under that boundary, the fix adds zero prompt-edit bypasses and leaves unrecorded legacy ideas unchanged (`00-prompt.md:68`).
   `DERIVED` Defer a general tamper check for unrecorded closed ideas to a separate follow-up idea (`closed-idea-quorum-integrity`).

2. **Authority record for the cycle 5 veto of the first idea — AGREE on two retrospective owner relays.**
   `PRIMARY` In worktree `addons-ste100` commit `7231049`, `organizer-notes.md:41-51` records the cycle 5 branch-delete ruling ("Opraviť v 2.22.0 (Recommended)").
   `PRIMARY` In the same file, `organizer-notes.md:97-116` records the implementer ruling ("Claude dokončí (Recommended)").
   `PRIMARY` `git show --stat e4613b2 fcc759a` confirms two separate commits recorded those rulings on 2026-12-12.
   `PRIMARY` `review/round-06/hermes-1.md:27-34` quotes the branch-delete ruling verbatim.
   `PRIMARY` `review/round-07/hermes-1.md:306-311` closes both round-06 findings with test evidence.
   `DERIVED` Two retrospective `user-to-claude-1_...` relays keep one uniform `quota.ValidateAuthority` check for both membership changes and veto dispositions.

3. **Copy without Git and without the inbox when `membership-history.json` exists — AGREE to fail closed with `manual membership: Git evidence unavailable`.**
   `PRIMARY` I ran `git -C ../addons-ste100 archive 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment` in Python (`tarfile`).
   `PRIMARY` The archive held 87 entries, `00-prompt.md`, zero `.git/` entries, and zero `inbox/` entries.
   `PRIMARY` `source-context/repro.sh:7-12` copies only the idea directory without `.git` or `parley-deck/inbox/`.
   `DERIVED` Without Git history, the CLI cannot verify commit chronology, prompt lineage, or a strict predecessor for a relay.
   Even with a relay or snapshot in a non-Git copy, return `manual membership: Git evidence unavailable`.
   `DERIVED` Ordinary ideas without `quota-kickoff.json`, `quota-history/`, or `membership-history.json` keep legacy behavior in non-Git directories (`COOPERATION.md:1012`).

#### 2. Review of `codex-1`'s two round-03 open points

1. **Strict Git ancestry, shallow checkouts, and CI depth — AGREE.**
   `PRIMARY` In worktree `addons-ste100`, `git merge-base --is-ancestor 7231049 7231049` exited `0`, while `git merge-base --is-ancestor 7231049 7231049^` exited `1`.
   `DERIVED` A snapshot digest inside `membership-history.json` cannot prove that a prompt or relay preceded the record.
   One commit can forge all three files together.
   Strict Git predecessor checks close that gap and remove the need for `membership-snapshots/` copies.
   `PRIMARY` `.github/workflows/tests.yml:19,39` runs `ubuntu-latest`, `windows-latest`, and `macos-latest` with `actions/checkout@v4` and default depth `1`.
   `DERIVED` Set `fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}` to supply full history on Ubuntu and macOS and leave Windows unchanged (`00-prompt.md:83`).
   A shallow checkout without the required commits fails closed with `manual membership: Git evidence unavailable` and never fetches on read.

2. **Decision-prefix check for historical signoffs — AGREE.**
   `PRIMARY` `internal/consensus/consensus.go:569-628` parses both decision text and `## Signoffs` from the same file.
   `PRIMARY` In Python on `9543d02:parley-deck/ideas/addon-skills-ste100-alignment/consensus.md`, `codex-1`'s signoff starts at line `500` with normalized SHA-256 `556fd728318dbb32f136eb5b310b8554e92e743d8a532b5d1909a99c65d7b24a`.
   `DERIVED` A check on `(agent, document, block_sha256)` alone lets an attacker replace the decision body above line `500` and keep the same block hash.
   A check on the complete normalized decision prefix through the last filed historical block closes that forgery vector.
   `PRIMARY` `internal/consensus/consensus.go:301-345` validates before line `333` and writes at line `342`.
   `DERIVED` Run the same historical-vote check in `AppendSignoff` before the write so a broken file never mutates.

#### 3. Re-verification of the seven round-02 agreed points

`DERIVED` I verified all seven points from `round-02/hermes-1.md:364-376`:

1. **Append-only `membership-history.json`, untouched quota store, no new CLI commands, no `COOPERATION.md` edit — CONFIRMED.**
   `PRIMARY` `internal/quota/history.go:150-189` replays `k.Participants` and batches.
   `PRIMARY` `internal/protocol/quota_manual.go:34-36` refuses closed ideas with `closed idea membership is frozen`.
   `PRIMARY` `COOPERATION.md:482-483,803,811` already specifies immutable history for known signers and current `participants:` for required signers.
2. **Reject `excluded:` markers and disk files (`round-01/`, `FINAL.md`) as membership authority — CONFIRMED.**
   `PRIMARY` `git show bef2f57:parley-deck/ideas/protocol-generation-bias/00-prompt.md` lists `participants: [claude-1, codex-1, hermes-1, kimi-1, zcode-1]` and `excluded: [opencode-1]` at lines `6-7`, while `round-01/opencode-1.md` exists (`lines 1-5`).
   `PRIMARY` `git show bef2f57:parley-deck/ideas/protocol-overlay-local-extension/00-prompt.md` lists `opencode-1` at line `5`, while `FINAL.md:6-7` omits `opencode-1` from `participants:` and places it in `absent:`.
3. **Facilitator `from: user` inbox relay with separate verbatim quote and structured JSON decision — CONFIRMED.**
   `PRIMARY` `COOPERATION.md:795-797` permits chat answers and requires a verbatim quote in the next artifact.
   `PRIMARY` `git show bef2f57:parley-deck/inbox/archived/user-to-claude-1_meta-protocol-change-quota-auto-exclude_quota-answer.md` uses `from: user`, `to: claude-1`, `idea:`, `Relayed by the owner's Claude Code session`, and a verbatim blockquote.
   `PRIMARY` `internal/quota/authority.go:16-25,91-110` verifies committed path, blob, SHA-256, `from: user`, `idea`, and verbatim quote.
4. **Keep full `CaptureQuotaObligations` scan and require independent evidenced disposition — CONFIRMED.**
   `PRIMARY` `internal/protocol/quota_retained.go:23-39,55-93` captures `veto`, `finding`, and `dispute`.
   `PRIMARY` On `addons-ste100` at `9543d02`, those rules match `review/consensus-cycle-05-blocked.md:90` (`Status: ❌ BLOCK`, ancestry check) and `round-01/codex-1.md:131` (quotation of `DISPUTED`).
   `PRIMARY` `consensus.md:441` states `No DISPUTED claim remains.`
5. **Bind each removed member's historical signoff — REVISED and CONFIRMED.**
   `DERIVED` Round-02 `(agent, document, block_sha256)` was incomplete because it did not protect the decision body.
   Require the normalized pre-change decision prefix through the last filed block plus exact block match.
6. **Target result for `addon-skills-ste100-alignment` (`partial` on design, `ready` on review, byte-identical signed files) — CONFIRMED.**
   `PRIMARY` `parley consensus status --dir ../addons-ste100 --json addon-skills-ste100-alignment` returned `triage: malformed`, `participants: [hermes-1, claude-1]`, `missing: [claude-1]`, `errors: ["line 500: unknown participant codex-1"]`.
   `PRIMARY` With `--review`, it returned `triage: ready`, `participants: [hermes-1, claude-1]`, zero missing, and zero errors.
   `PRIMARY` `internal/consensus/consensus.go:161-169,706-722` awaits all current participants on design and on deliberation review, so zero errors with `missing: [claude-1]` yields `partial`.
7. **Keep `const baseMalformed = 9` unchanged and add a separate zero-error corpus test — CONFIRMED.**
   `PRIMARY` `internal/consensus/consensus_gate_regression_test.go:94-112` sets `const baseMalformed = 9` and executes `continue` on `serr != nil`.
   `PRIMARY` On `bef2f57`, I ran `parley consensus status --json` on all 88 `consensus.md` files and got `88` reads, `9` malformed, and `0` errors.
   `PRIMARY` On `7231049`, the same sweep on all 89 `consensus.md` files gave `89` reads, `10` malformed (`addon-skills-ste100-alignment` plus the same 9), and `0` errors.

## New concerns / questions

`DERIVED` I tested the agreed design against five refutation attacks and one merge case:

1. **Forged `membership-history.json` in one commit (caught):**
   `PRIMARY` `git merge-base --is-ancestor 7231049 7231049` exits `0`, whereas `7231049` against `7231049^` exits `1`.
   `DERIVED` Require each `Authority.commit` to be a strict ancestor of the commit that first publishes that `Change` or `Disposition`.
   That rejects a single-commit forgery of record plus relay.
   For a retrospective relay, `prior_ruling.commit` must equal or precede the transition commit.
   One late commit then cannot invent a past ruling.
2. **Record with an agent that was never a participant (caught):**
   `PRIMARY` `git -C ../addons-ste100 log --format=%H -- parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md` returns five commits (`91e2f2d`, `30ce668`, `4ae735f`, `80b4dec`, `4425038`), with `4425038^1 == 9543d02`.
   `DERIVED` Derive `initial` from the committed `kickoff` prompt and every change from actual prompt commits.
   That blocks fabricated initial members.
   Any new member in `after` also needs both the exact owner directive and a verified `Admission` (`catch-up` or `completed-substitution`).
3. **Record that removes a required signer (caught):**
   `PRIMARY` On `7231049:consensus.md`, signers are `hermes-1` and `codex-1`; `[hermes-1]` yields zero missing signers, while `[hermes-1, claude-1]` yields `missing: [claude-1]`.
   `DERIVED` A transition that drops `claude-1` fails unless an earlier committed `from: user` relay has that exact `after` list under `## Membership decision`.
   `00-prompt.md` at the transition commit must match that list, and deck review verifies it against the owner's selected option.
4. **Copy of the idea without Git (caught):**
   `PRIMARY` `git archive 7231049` of the idea holds 87 files, zero `.git/` files, and zero `inbox/` files.
   `DERIVED` The reader detects `membership-history.json` on disk before Git lookup.
   A non-Git copy returns `manual membership: Git evidence unavailable` and never falls back to `fallback, fallback, nil`.
5. **Reused former signoff under a replacement consensus draft (caught):**
   `PRIMARY` On `addons-ste100`, `git diff 9543d02 4425038 -- parley-deck/ideas/addon-skills-ste100-alignment/review/consensus.md` shows `hermes-1` signed `ACCEPT` at `9543d02` and `claude-1` appended `BLOCK` at `4425038`.
   `codex-1` had no signoff in that draft.
   `DERIVED` A departing member may have a signoff in `review/consensus.md` at a pre-change tree.
   Later, the team may archive that blocked draft (`review/consensus-cycle-NN-blocked.md`) and write a fresh `review/consensus.md`.
   `codex-1`'s rule handles that case. Require an archived file with the exact pre-change bytes. Reject any signoff by the departed author in the fresh draft.
   `PRIMARY` `internal/consensus/consensus.go:301-345` validates before line `333` and opens the file for append at line `334`.
   `DERIVED` Validate historical signoff integrity on `doc` in `AppendSignoff` before line `334`, so a corrupted file fails with zero disk writes.
6. **Multi-parent merge traversal (clarified):**
   `PRIMARY` `git show --format="%P" -s d05158a` returns two parents (`604ccfc` mainline and `b1702cd` PR branch).
   `PRIMARY` `COOPERATION.md:1093-1100` uses merge commits (`--no-ff`) where the idea branch is the second parent.
   `DERIVED` Do not use `--first-parent` across integration merges.
   Follow the parent that carries `parley-deck/ideas/<slug>/00-prompt.md` and `membership-history.json`.
   Accept identical history or a strict prefix extension on merge. Reject incompatible histories from two parents.

`DERIVED` No open point arises from these checks.

## Current proposal

`DERIVED` This is the complete, converged v1 design.
Every part maps directly to a constraint in `00-prompt.md`.
It omits `closed-quorums.json`, `closed-quorum.json`, `membership-snapshots/`, archive manifests, new CLI commands, and `COOPERATION.md` edits.

### 1. Record format (`parley-deck/ideas/<slug>/membership-history.json`)

```text
History     = {version, idea, kickoff, changes: [Change], dispositions: [Disposition]}
Change      = {before: [id], after: [id], authority: Authority, prior_ruling?: Passage, admissions: [Admission]}
Authority   = {path, commit, blob, sha256, quote}
Admission   = {agent, kind, evidence: [Passage]}
Passage     = {commit, path, text}
Disposition = {id, kind, rationale, evidence: [Passage], authority?: Authority}
```

`DERIVED` Field rules:

- `version` equals `1`. `idea` equals the directory slug and `00-prompt.md` `idea:`.
- `kickoff` is a full Git commit ID (`[a-f0-9]{40}` or `[a-f0-9]{64}`) for the first accepted post-readiness prompt commit.
- `changes` is non-empty. Every `before` and `after` is a non-empty ordered array of unique valid IDs (`internal/protocol/quota_manual.go:121`). Reject no-op changes (`before == after`).
- `admissions` and `dispositions` are required arrays (empty `[]` is valid).
- Decode strictly with `quota.DecodeRevisionRequest` (`internal/quota/history.go:193-211,376-400`).
  Reject missing required fields, duplicate keys, unknown fields, case aliases, and trailing bytes.
- Reject duplicate authority-bearing frontmatter keys in `00-prompt.md` (`idea`, `participants`, `track`, `facilitator`, `implementer`).
  Ignore display-only `excluded:` and `implementer_reassigned:` markers as membership authority.
- Every `Passage.path` and `Authority.path` is clean, slash-normalized, relative to deck root, non-symlinked, and free of `..` escapes.
  `Passage.path` stays inside `parley-deck/ideas/<slug>/`.
  `Authority.path` matches `parley-deck/inbox/user-to-<agent>_<slug>_<topic>.md` or `parley-deck/inbox/archived/user-to-<agent>_<slug>_<topic>.md`.
- Every `commit` and `blob` is a 40-char or 64-char lowercase hex Git object ID. Every `sha256` is 64 lowercase hex chars.
- Derive initial roster, effective track, prior prompt bytes, filed historical votes, and retained obligations from the verified Git trees.
  Store no duplicate snapshots or inventories.

### 2. Owner relay format and verification

`DERIVED` The facilitator who received the chat answer writes `parley-deck/inbox/user-to-<agent>_<idea>_<topic>.md`:

- Frontmatter has `from: user`, matching `to: <agent>`, `idea: <slug>`, and actual filing `date:`.
- The body states the relay attribution (`Relayed by the owner's Claude Code session` for the first idea).
  It preserves the available verbatim question, selected answer, and option text inside one labelled blockquote.
  For a retrospective relay, it cites the earlier decision commit.
- Outside the quote block, include one fenced JSON object under `## Membership decision` for a membership relay:
  `{idea, before: [id], after: [id], admissions: [{agent, kind}]}`
  or under `## Veto decision` for a veto relay:
  `{idea, id}`.
- Validate `Authority` with `quota.ValidateAuthority` (`internal/quota/authority.go:39-62,91-110`), plus these rules:
  - exact active or archived inbox path for this recipient and idea;
  - `quote` appears verbatim inside the selected-answer/option blockquote, never confined to the question or an unselected option;
  - the fenced JSON block matches `Change` (exact `idea`, ordered `before`/`after`, `admissions`) or `Disposition` (`idea`, `id`);
  - `Authority.commit` is a strict ancestor of the commit that first publishes that `Change` or `Disposition`;
  - if `Authority.commit` is after the prompt transition commit (retrospective relay), require `prior_ruling` from the transition commit or an earlier commit on the idea lineage;
  - `prior_ruling` must quote the same selection and authorize the same membership change.
- A later permitted inbox archive or deletion never invalidates a committed relay (`internal/quota/authority.go:16-18`).

### 3. Membership replay, admissions, votes, and obligations

1. **Detection and mixed-store gate (`internal/protocol/quota.go`, `internal/membership/revision.go`):**
   - Check coexistence of `membership-history.json` with `quota-kickoff.json` or `quota-history/` (even an empty directory) before any read or `RecordManual` import. Refuse mixed stores.
   - Preserve all existing quota-only behavior, errors, and pending states unchanged.
   - If neither store exists in worktree, index, `HEAD`, or accepted path history, keep the existing `fallback, fallback, nil` returns (`internal/protocol/quota.go:152-163`).
   - Once `membership-history.json` is detected on disk, in index, in `HEAD`, or in accepted path history, never fall back to legacy returns.
2. **Git pin and append-only history check (`internal/protocol/manual_membership.go`):**
   - Require Git availability and all needed commits and ancestry. Never run `git fetch` on a read.
   - Pin `HEAD` for the read. Require regular working `membership-history.json` to equal `HEAD:<path>`. Reject worktree edits, symlinks, or worktree/committed deletions.
   - Walk the path history of `membership-history.json` along the idea lineage. Follow whichever merge parent carries the idea files; do not assume first-parent integration merges.
   - Freeze `version`, `idea`, and `kickoff` at first publication. Require each revision to preserve prior `changes` and `dispositions` as exact ordered prefixes.
   - Accept identical retries. Reject rewrites, truncation, deletions, or incompatible merge parents.
3. **Lineage replay and transitions:**
   - Walk `parley-deck/ideas/<slug>/00-prompt.md` from `kickoff` to `HEAD` along the accepted idea lineage.
   - Enumerate every commit where ordered `participants:` changes, even if a later commit reverses that change.
   - Reject an earlier prompt commit before `kickoff` with a different roster, an unexplained `track:` change, an unrelated branch, or a count mismatch with `changes`.
   - Start `current = kickoffRoster` and `known = kickoffRoster`.
   - For each chronological transition `(parentTree, transitionCommit)` and matching `Change`:
     - check `Change.before == current`, `parentTree` prompt roster equals `before`, and `transitionCommit` prompt roster equals `after`;
     - verify `Change.authority` (and `prior_ruling` when retrospective);
     - require one `Admission` per ID in `after` absent from `before`, and reject extra admissions;
     - for `catch-up`: validate committed `round-01/<agent>.md` and its bound priors with `ValidateQuotaCatchup` (`internal/protocol/quota_manual.go:90-117`);
     - for `completed-substitution`: allow only an owner-approved mid-idea hand-run replacement;
     - require evidence passages from `parentTree` prompt (old `implementer` and `facilitator`) and `transitionCommit` prompt (reassigned `implementer`);
     - require evidence passages from `IMPLEMENTATION.md` (completed execution) and `review/consensus.md` (original signoffs by the successor and a different eligible reviewer);
     - parse committed review bytes with `parseDocument` to avoid recursive membership calls;
     - grant zero role, waiver, or reviewer-count exception; enforce §5 solo exception if `len(after) < 2`, and reject prohibited returns under §5;
     - advance `current = after` and `known = union(known, after)`.
   - Verify live `00-prompt.md` and `HEAD:00-prompt.md` match final `current`, `idea`, and effective `track` (ordinary `status:` updates remain valid).
   - Batch path-history discovery once per `readIdeas` call (`internal/protocol/workspace.go:334-379`) and surface manual membership errors into `IdeaStatus.QuotaPending`.
4. **Historical signoff verification (`internal/consensus/consensus.go`):**
   - For each removed agent (`in before`, absent from `after`), derive `FiledVote` entries `{agent, document, source_blob, block_sha256}` from `parentTree` for `consensus.md`, `review/consensus.md`, and `FINAL.md`.
   - Use `parseDocument` signoff boundaries (`internal/consensus/consensus.go:588-628`), normalize CRLF to LF, and trim outer block whitespace before the hash.
   - Run the historical-vote check in both `Status` and `AppendSignoff` before `AppendSignoff` opens the file for append (`internal/consensus/consensus.go:301-334`):
     - when a former member has a historical vote for the active document, normalize CRLF to LF;
     - require the active file to start with the exact pre-change decision prefix through the last filed historical block;
     - allow only separator whitespace and complete signoff blocks from eligible members after that prefix, and match each historical block once;
     - allow a fresh replacement draft only when an archived file holds the exact pre-change decision bytes and votes;
     - reject any signoff by the former member in that fresh draft;
     - keep the existing `unknown participant %q` guard (`internal/consensus/consensus.go:279-281`) so a former member can never append.
5. **Retained obligations (`internal/protocol/quota_retained.go`, `internal/consensus/consensus.go`):**
   - Run the shared `CaptureQuotaObligations` predicates and `obligation-` ID hash (`internal/protocol/quota_retained.go:23-39,54-93`) over each departing agent's `parentTree` and its archives.
   - Start every captured obligation as open. Match each `Disposition` in `History.dispositions` to one derived ID; reject duplicate or unknown IDs.
   - `owner-ruling` (required to dispose of a `veto`): requires `authority` (valid `from: user` relay with `## Veto decision` JSON).
     It also requires a verbatim quote of `authority.quote` in the next canonical independent artifact and independent repair evidence.
   - `resolved` (for `finding` or `dispute`): requires non-empty `rationale` and exact `Passage` evidence from a canonical independent review or signed consensus.
     The evidence author must differ from both the implementer and the departing agent.
   - `quotation` (for lexical `dispute` hits): requires `Passage` evidence for the original quoted line and an independently accepted disposition in the same idea.
   - Any open obligation populates `Summary.Retained` and sets `TriageBlocked` unless `TriageMalformed` applies. Keep active vetoes in force until a verified disposition clears them.

### 4. Exact error messages and triage results

| Condition | Exact message or triage result |
| --- | --- |
| Both stores exist (`quota-kickoff.json` or `quota-history/` plus `membership-history.json`) | `conflicting membership stores: both quota history and membership-history.json exist` |
| Non-Git copy, shallow clone, or missing commit/object/ancestry | `manual membership: Git evidence unavailable` |
| Worktree record differs from `HEAD`, deleted record, or rewritten prefix | `manual membership: history changed` |
| Invalid JSON shape, duplicate/unknown key, version, list, or ID | `manual membership: invalid field <field>` |
| Bad path, symlink, escape, wrong file type, digest, or missing passage | `manual membership: invalid evidence <path>` |
| Wrong kickoff, skipped/unexplained change, incompatible merge parent, or inconsistent transition | `manual membership: invalid roster transition` |
| Missing, same-commit, wrong-selection, or mismatched owner relay (or missing `prior_ruling`) | `manual membership: invalid owner authority` |
| Invalid admission, extra admission, or prohibited return | `manual membership: invalid admission for <agent>` |
| Live `00-prompt.md` idea, roster, or track differs from final replay | `manual membership: prompt differs from recorded membership` |
| Invalid, duplicate, unknown-ID, or unverified obligation disposition | `manual membership: invalid disposition for <id>` |
| New, altered, duplicated, or replayed former-member signoff | `line N: unrecorded historical signoff for <agent>` and `malformed` |
| Removed historical vote with no preserved archived decision | `missing historical signoff for <agent>` and `malformed` |
| Open retained obligation | `blocked` with `<id>: <kind> from <path>` in `retained_obligations` |
| Direct append by a former member | existing `unknown participant %q` (`internal/consensus/consensus.go:279-281`) |

`DERIVED` Check order for a detected manual record: mixed store first, then Git availability (`manual membership: Git evidence unavailable`), then pinned history/prefix.
Then check schema, lineage, authority, admissions, and dispositions. Never return signer lists on error.

### 5. Files to change, tests, and size estimate

`DERIVED` Production files (7 files, ~400-620 lines total):

1. `internal/protocol/manual_membership.go` (new, ~300-460 lines) — JSON types, strict decode, Git pin, multi-parent lineage walk, authority/relay check, admission check, filed-vote derivation, and disposition checks.
2. `internal/protocol/quota.go` (~25-35 lines) — mixed-store refusal and `QuotaMembers` dispatch to `ReadManualMembership` with no fallback once detected.
3. `internal/protocol/quota_retained.go` (~25-35 lines) — factor shared capture predicates and ID hash so filesystem walk and Git-tree walk reuse the same rules.
4. `internal/protocol/workspace.go` (~15-25 lines) — batch manual-record detection once per `readIdeas`, resolve `current`, and surface errors in `IdeaStatus.QuotaPending`.
5. `internal/consensus/consensus.go` (~45-60 lines) — enforce decision-prefix and historical-block checks in `Status` and `AppendSignoff` before write, and merge unresolved manual obligations into `Summary.Retained` and `TriageBlocked`.
6. `internal/membership/revision.go` (~10 lines) — check mixed-store refusal before `RecordManual` or `Revise` mutates quota state.
7. `.github/workflows/tests.yml` (2 lines at `:39`) — add `with: fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}` to `actions/checkout@v4`.

`DERIVED` Test files (2 new files, ~260-400 lines total):

1. `internal/protocol/manual_membership_test.go`:
   - Valid single-transition, two-transition, retrospective publication, identical retry, and second-parent integration merge.
   - Same-commit forgery (relay and record in one commit), missing `prior_ruling`, wrong-selection quote, and mismatched JSON block.
   - Outsider in `initial` or `after`, kickoff drop with round file, unauthorized signer removal, incomplete `completed-substitution`, change reversal, and unrelated evidence commit.
   - Mixed store (even empty `quota-history/`), duplicate JSON keys, unknown fields, duplicate prompt keys, symlinks, path escapes, worktree edits, committed deletion, and live roster/track drift.
   - Ordinary non-Git legacy idea (unchanged), recorded non-Git copy with and without relay (`manual membership: Git evidence unavailable`), shallow depth-1 checkout (fails closed), and unshallowed checkout (passes).
2. `internal/consensus/manual_membership_test.go`:
   - `addon-skills-ste100-alignment` Git fixture: `QuotaMembers` returns `current=[hermes-1, claude-1]`, `known=[codex-1, hermes-1, claude-1]`; design reads `partial` (`missing: [claude-1]`, zero errors); review reads `ready` (zero errors).
   - Forged signoff in `review/consensus.md`, altered decision prefix above historical signoff, altered signoff block, duplicated historical block, and removed historical signoff without preserved archive -> `malformed`.
   - Archived blocked draft plus fresh clean replacement draft (valid), current-member append (valid), former-member append (`unknown participant`, zero writes), and pre-write refusal on corrupted file (zero writes).
   - Open vs. disposed archived veto, finding, reservation, and `DISPUTED` quotation across design, deliberation review, and standard review; finalization refusal when blocked or malformed.
   - No-store compatibility across all seven legacy `excluded:` ideas on `main` (five `ready/ready`, `protocol-generation-bias` `reserved/reserved`, `meta-protocol-change-participants-optional` `partial`/no review).
   - `TestLiveDeckConsensusCorpusNoStatusErrors`: sweeps every `parley-deck/ideas/*/consensus.md`, fails on any `Status` error, and asserts the exact nine baseline malformed identities on `main`.
     Keep `TestLiveDeckConsensusCorpusMalformedNotAboveBase` and `const baseMalformed = 9` untouched.
   - Existing `internal/consensus/quota_test.go` and `internal/membership/revision_test.go` pass unchanged.

### 6. Steps for `addon-skills-ste100-alignment` (on branch `addons-ste100`, after approved CLI release)

`DERIVED` Keep `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` byte-identical to `7231049`, and add no retroactive signoff:

1. Have `claude-1` commit two retrospective inbox relays under `parley-deck/inbox/` before the commit that adds `membership-history.json`:
   - `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_membership-ruling.md` (`from: user`, `to: claude-1`, `idea: addon-skills-ste100-alignment`, actual filing date, `Relayed by the owner's Claude Code session`).
     Include verbatim Slovak question, selection, and option text from `fcc759a:organizer-notes.md:97-116`, cite `7231049:review/consensus-cycle-05.md:33-43`, and add `## Membership decision` fenced JSON `{idea: "addon-skills-ste100-alignment", before: ["codex-1", "hermes-1"], after: ["hermes-1", "claude-1"], admissions: [{"agent": "claude-1", "kind": "completed-substitution"}]}`.
   - `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_cycle-5-branch-delete-ruling.md` (`from: user`, `to: claude-1`, `idea: addon-skills-ste100-alignment`, actual filing date, `Relayed by the owner's Claude Code session`).
     Include verbatim selection from `e4613b2:organizer-notes.md:41-51` and `## Veto decision` fenced JSON `{idea: "addon-skills-ste100-alignment", id: "<derived-veto-obligation-id>"}`.
2. In a later commit (so both relays are strict predecessors), add `parley-deck/ideas/addon-skills-ste100-alignment/membership-history.json`:
   - Set `version: 1`, `idea: "addon-skills-ste100-alignment"`, and `kickoff: "91e2f2d04331d19c1192fd7fe7f543153c1d9186"`.
   - Add one `Change` with `before: ["codex-1", "hermes-1"]` and `after: ["hermes-1", "claude-1"]`.
     Bind `authority` to the membership relay commit, blob, SHA-256, and quote, and bind `prior_ruling` to `fcc759a:organizer-notes.md:99-107`.
     Bind `admissions` for `claude-1` (`completed-substitution`) to `9543d02:00-prompt.md`, `4425038:00-prompt.md`, `7231049:IMPLEMENTATION.md:2-9,4303-4319`, and `7231049:review/consensus.md:24-35,129-135`.
   - Add two `Dispositions`:
     - veto (`review/consensus-cycle-05-blocked.md:90`) as `owner-ruling`, bound to the cycle-5 relay, `7231049:review/round-06/hermes-1.md:27-34`, and `7231049:review/round-07/hermes-1.md:304-311`;
     - dispute (`round-01/codex-1.md:131`) as `quotation`, bound to `9543d02:round-01/codex-1.md:131` and `9543d02:consensus.md:441`.
   - Replay derives transition `4425038` (parent `9543d02`) and `codex-1`'s design vote from `9543d02:consensus.md` (blob `25a2a9a8caf60316c79c3805d72e1c53caea0eae`, lines `500-503`, block SHA-256 `556fd728318dbb32f136eb5b310b8554e92e743d8a532b5d1909a99c65d7b24a`).
3. Verify on the repaired `addons-ste100` checkout:
   - `parley consensus status --dir . --json addon-skills-ste100-alignment` -> `triage: "partial"`, `participants: ["hermes-1", "claude-1"]`, `missing: ["claude-1"]`, zero errors;
   - `parley consensus status --dir . --review --json addon-skills-ste100-alignment` -> `triage: "ready"`, `participants: ["hermes-1", "claude-1"]`, zero missing, zero errors;
   - `go test ./internal/consensus -run 'TestLiveDeckConsensusCorpus' -count=1 -p 2 -v` -> 89 checked, 9 malformed (exact baseline set), 0 read errors.
4. Merge pull request 89 only after the owner approves the CLI and skill release and CI passes.

### 7. Deferred follow-up

- `closed-idea-quorum-integrity`: general tamper check for closed ideas that have neither `quota-kickoff.json` nor `membership-history.json`.
  Deferred per `organizer-notes.md:66-74` because the current fix adds no new bypass path.

## Agreed points

- `DERIVED` Use one append-only `membership-history.json` per hand-run idea with a membership change. Keep `quota-kickoff.json` and `quota-history/` untouched, add no new CLI subcommands, and make zero edits to `COOPERATION.md`.
- `DERIVED` Derive initial and transition rosters from verified Git prompt lineage from `kickoff`, and follow the idea parent across merges. Reject `excluded:` markers, round files, and `FINAL.md` as membership authority.
- `DERIVED` Require Git evidence with strict commit predecessors for every manual record, and fail closed (`manual membership: Git evidence unavailable`) on non-Git copies and shallow checkouts. Set CI `fetch-depth` to `0` on Ubuntu and macOS and `1` on Windows.
- `DERIVED` Bind each membership change and veto ruling to a committed `from: user` inbox relay written by the recipient facilitator. Keep the verbatim selection separate from the structured JSON block, require `prior_ruling` for retrospective relays, and file two relays on `addons-ste100`.
- `DERIVED` Run full `CaptureQuotaObligations` predicates on pre-change Git trees and require independent evidenced dispositions (`owner-ruling`, `resolved`, or `quotation`).
- `DERIVED` Bind former members' filed votes to the complete normalized pre-change decision prefix and exact block SHA-256. Enforce this check in `Status` and `AppendSignoff` before mutation, and restrict new signoffs to current members.
- `DERIVED` Defer a general tamper check for unrecorded closed ideas to a separate follow-up idea (`closed-idea-quorum-integrity`). Guarantee zero fallback to legacy returns once `membership-history.json` is detected.
- `DERIVED` Target result on `addons-ste100`: Phase 3 `consensus.md` reads `partial` (`missing: [claude-1]`, zero errors), `review/consensus.md` reads `ready`, required signers stay `[hermes-1, claude-1]`, and signed bytes remain identical.
- `DERIVED` Keep `TestLiveDeckConsensusCorpusMalformedNotAboveBase` (`const baseMalformed = 9`) untouched and add a separate zero-error corpus test (`TestLiveDeckConsensusCorpusNoStatusErrors`).

## Open points

No open point.
