---
agent: hermes-1
idea: excluded-known-signer
round: 2
date: 2026-12-12
responding-to: [codex-1/round-01, codex-1/round-02]
---

## Position changes since round 1

`PRIMARY` I ran `parley protocol packet --dir . --phase 2 --track deliberation --idea excluded-known-signer` and read the packet.
The command returned `context_mode: full` and no fallback reason.
Both `source_sha256` and `packet_sha256` equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.

`DERIVED` I change four parts of my round-01 position after my review of `round-01/codex-1.md` and `round-02/codex-1.md`:

1. **Storage model:** I drop Design C (manual mode in `quota-kickoff.json` and `quota-history/`, plus two CLI commands).
   I adopt one idea-local `membership-history.json` file for a hand-run idea that changes membership.
   This store is smaller, touches fewer files, and adds zero exceptions to driver quota code.
2. **Retained obligations:** I withdraw my round-01 proposal to narrow `isConsensus` at `internal/protocol/quota_retained.go:55`.
   `PRIMARY` I ran the `CaptureQuotaObligations` rules on `addons-ste100` commit `9543d02` for `codex-1`.
   `PRIMARY` The scan returned the exact two hits that `codex-1` found: `review/consensus-cycle-05-blocked.md:90` (veto) and `round-01/codex-1.md:131` (dispute quotation).
   `DERIVED` A narrower filename filter can lose a real veto and still leaves line 131 unresolved.
   Keep full capture and record an evidenced disposition for each retained item.
3. **New-member admission:** I withdraw the general `Takeover` list on `RevisionDirective` and reject mutable `facilitator:` frontmatter as admission authority.
   Instead, require explicit per-member admission evidence (`catch-up` or `completed-substitution`) bound to the owner decision.
4. **Shallow-clone authority fallback:** I withdraw the round-01 fallback that checks a worktree inbox file against a digest in the same record without commit verification.
   Instead, keep `quota.ValidateAuthority` unchanged and verify manual records against the committed tree (or a checked archive manifest on non-Git exports).

`DERIVED` I disagree with `codex-1` on one major scope item: `parley-deck/meta/closed-quorums.json`, per-idea `closed-quorum.json`, and hard errors on bare closed copies.
My counter-proposal keeps those files out of v1.
It protects closed ideas through Git ancestry when Git exists, and it preserves non-Git fixtures and `repro.sh`.

## Responses to others

### @codex-1 — round-01

`PRIMARY` I checked every code and repository claim from `round-01/codex-1.md` that my position depends on:

- `PRIMARY` `git ls-tree -d --name-only bef2f57:parley-deck/ideas | wc -l` returns `110`.
  `ls -d parley-deck/ideas/*/ | wc -l` in this worktree returns `111`.
  `codex-1` caught a real count error in `source-context/evidence.md`, now corrected in section 7.
- `PRIMARY` `protocol-overlay-local-extension/00-prompt.md:5` lists `[claude-1, codex-1, hermes-1, kimi-1, opencode-1]`.
  `FINAL.md:6-7` lists `participants: [claude-1, codex-1, hermes-1, kimi-1]` and `absent: [opencode-1]`.
  I confirm `codex-1`'s refutation: `FINAL.md` alone drops a required participant.
- `PRIMARY` On `bef2f57`, I ran the first-`FINAL.md` check across all 110 ideas.
  Exactly 86 ideas have both `consensus.md` and `FINAL.md`.
  In all 86, `participants:` and `track:` at first `FINAL.md` match `bef2f57`.
  In 18 of those 86 commits, `00-prompt.md` still had `status: round-01`.
- `PRIMARY` On `addons-ste100`, I verified the full commit IDs: kickoff `91e2f2d04331d19c1192fd7fe7f543153c1d9186`, design close `80b4deceb3dff24e0371c400a4534d25451ddf9b`, pre-change `9543d02bd8e8622426a11f09e99b9209c823f2e5`, post-change `4425038cf0c043badfc4ae3074241d0b30bc1a84`, and head `7231049e6ce59f43075d3ef546450b41a925bd19`.
  `consensus.md` keeps blob `25a2a9a8caf60316c79c3805d72e1c53caea0eae` at both `80b4dec` and `7231049`.

`DERIVED` I agree with `codex-1`'s round-01 rejection of marker and round-file reconstruction (Approach B).
I also agree that `addon-skills-ste100-alignment` needs an immutable owner-backed record and yields `partial` on Phase 3 and `ready` on review.

### @codex-1 — round-02

#### 1. Store comparison (Facilitator Question 1)

`PRIMARY` My round-01 Design C needed nine production files, five test files, and two new CLI subcommands.
`PRIMARY` It also needed five special-case exceptions inside `internal/quota/record.go:64-69`, `internal/protocol/quota.go:94-122`, and `internal/membership/revision.go:81-103`.
`PRIMARY` `codex-1`'s round-02 single-file `membership-history.json` avoids every run-manifest, policy-field, receipt, and `manualQuotaRevision` exception.
`PRIMARY` It also leaves `RunID == "manual"` intact if a driver kickoff uses that run ID.

`DERIVED` **Answer to Facilitator Question 1:** One idea-local `membership-history.json` file outside `quota-kickoff.json` and `quota-history/` is smaller and safer.
I converge on `membership-history.json` with one refutation below: drop `closed-quorums.json` and `closed-quorum.json`, which add scope and break non-Git tests.

#### 2. Refutation of `closed-quorums.json`, `closed-quorum.json`, and hard errors on bare closed copies

`DERIVED` I tried to refute `codex-1`'s closed-quorum subsystem and found four defects:

1. **It breaks unit tests and `source-context/repro.sh` on bare non-Git directories.**
   `PRIMARY` `COOPERATION.md:1012` permits a non-Git local directory.
   `PRIMARY` `source-context/repro.sh:7-12` copies one closed idea (`status: final`, `FINAL.md` present) into a temporary directory with no `.git` and no `parley-deck/inbox/`.
   `PRIMARY` Tests in `internal/consensus/consensus_test.go:164-215`, `internal/app/app_test.go:940-980`, and `internal/driver/impl_test.go:140-189` create non-Git `t.TempDir()` fixtures with `FINAL.md` and `status: final`, then call `consensus.Status`.
   `DERIVED` Under `codex-1`'s hard error (`closed quorum evidence unavailable`), `repro.sh` fails on every run and those tests break unless each fixture adds extra close metadata.
2. **It misses ideas on `main` outside the 86-idea set and non-`final` closed statuses.**
   `PRIMARY` At `bef2f57`, 93 ideas have `FINAL.md`, not 86.
   `PRIMARY` Seven have `FINAL.md` without `consensus.md`, and `launch-orphan-hardening` has `FINAL.md` with no `00-prompt.md`.
   `PRIMARY` Five of the nine `malformed` ideas on `main` have `status: complete`, not `status: final` (`meta-protocol-change-devx-speed`, `protocol-restructure-appendices`, `readme-skill-catalogue`, `skills-cli-install-path`, `track-aware-driver`).
   `DERIVED` A 93-row `parley-deck/meta/closed-quorums.json` file is a central registry in the same writable repo.
   It drifts on every hand-closed idea and causes merge conflicts across concurrent PRs.
3. **An idea-local `closed-quorum.json` does not stop a single-commit tamper attack.**
   `DERIVED` In a bare directory or one unreviewed commit, an actor who edits `00-prompt.md` can edit `closed-quorum.json` at the same time.
   `DERIVED` Real tamper resistance comes from Git review, Git history, and an immutable `membership-history.json`, not from a duplicate mutable file.
4. **It widens scope past the constraints.**
   `PRIMARY` `00-prompt.md:65` states: "It must not let one edit of a prompt change the result of a closed consensus without a record."
   `PRIMARY` `00-prompt.md:68` states: "An idea without history and without an excluded signer must behave as it does now."
   `DERIVED` An ordinary closed idea without `membership-history.json` and without an excluded signer must keep its current behavior on non-Git copies and tests.
   In a Git repository, a read-only Git check catches an uncommitted or post-close `00-prompt.md` edit with no central database.

`DERIVED` **Counter-proposal for closed-prompt tamper protection:**

- Do NOT add `parley-deck/meta/closed-quorums.json` or idea-local `closed-quorum.json`.
- Do NOT edit `internal/consensus/consensus.go:436-463` or `internal/driver/consensus.go:45-74` to emit close rows.
- For an idea WITH `membership-history.json`: `ReadManualMembership` compares live `00-prompt.md` and `membership-history.json` against `HEAD` when Git exists.
  It also requires live `00-prompt.md` to match the final `after` list and `track`.
  One prompt edit on such an idea fails closed at once.
- For a closed idea WITHOUT `membership-history.json` (non-scaffold `FINAL.md` or `status: final|complete|closed`):
  - If `.git` exists and worktree `00-prompt.md` differs in `participants:` or `track:` from `HEAD:<prompt>`, fail closed with `closed idea prompt differs from committed HEAD`.
  - If the repo is not shallow (`git rev-parse --is-shallow-repository` is `false`) and `HEAD:<FINAL.md>` exists, find the first-parent commit that added `FINAL.md`.
    Run `git log --first-parent --reverse -n 1 --format=%H HEAD -- <FINAL.md>`.
    If that commit has `00-prompt.md` and its `participants:` or `track:` differs from live `00-prompt.md`, fail closed with `closed idea quorum differs from close commit without membership-history.json`.
  - On a shallow clone or a non-Git directory (such as `repro.sh` or `t.TempDir()` unit tests), skip the ancestor lookup and keep current `QuotaMembers` fallback behavior.
    Still run the `HEAD` worktree diff check whenever `.git` exists, even at depth 1.

`DERIVED` This counter-proposal satisfies `00-prompt.md:65` in Git (one edit of a closed prompt cannot flip `partial` to `ready`).
It also satisfies `00-prompt.md:68` in shallow CI, non-Git directories, and all unit tests.
It cuts roughly 150 lines of close-row code and removes a 93-row central metadata file.

#### 3. Refinements to `membership-history.json` (`GitPrompt`, `FiledVote`, and retained obligations)

`DERIVED` `codex-1`'s round-02 schema is close to minimal, and three rules need exact specification:

1. **`GitPrompt` and historical prompt snapshots:**
   `DERIVED` Full commit IDs and blob IDs in `GitPrompt` are strong audit bindings.
   On a depth-1 CI checkout (`.github/workflows/tests.yml:39`), older commits (`91e2f2d`, `80b4dec`, `9543d02`) are absent from the local object store.
   `DERIVED` Store optional immutable prompt snapshots at `membership-snapshots/<sha256>.md` inside the idea directory when historical bytes no longer exist in live `00-prompt.md`.
   When a commit exists in Git, read `git show <commit>:<path>`, check the blob ID and SHA-256, and verify first-parent ancestry (`git merge-base --is-ancestor`).
   If a snapshot file also exists, reject any mismatch between snapshot bytes and `git show <commit>:<path>`.
   When the repo is shallow or non-Git, read `membership-snapshots/<sha256>.md` (or live `00-prompt.md` for `next_prompt`), verify its SHA-256, and check `idea`, `track`, and `participants`.
2. **`FiledVote` signoff block integrity:**
   `DERIVED` `codex-1`'s `FiledVote = {agent, document, source: Ref, block_sha256}` closes a real forgery vector that my round-01 proposal missed.
   Without `FiledVote`, an attacker can append a fake signoff by excluded `codex-1` to `review/consensus.md` because `codex-1` is in `known`.
   `DERIVED` I adopt `FiledVote` with one exact rule.
   Normalize line endings (`\r\n` to `\n`) and trim outer whitespace before the SHA-256 hash of each signoff block.
   Match each signoff by a former member (`in known` and not in `current`) against `FiledVote` for that document (`design`, `review`, or `final`).
   If no `FiledVote` matches `(agent, document, block_sha256)`, emit `line N: unrecorded historical signoff for <agent>` so `Triage` becomes `malformed`.
   If an actor alters an archived signoff block of a former member, its digest fails and `Triage` becomes `malformed`.
3. **Retained obligations and `review/consensus-cycle-05-blocked.md`:**
   `PRIMARY` I verified `codex-1`'s scan on `addons-ste100` commit `9543d02`: `CaptureQuotaObligations` finds two items for `codex-1`.
   Item 1 is a `veto` at `review/consensus-cycle-05-blocked.md:90` (`Status: ❌ BLOCK`, branch-deletion defect).
   Item 2 is a `dispute` hit at `round-01/codex-1.md:131` (protocol quotation of `DISPUTED`).
   `PRIMARY` I checked `review/round-06/hermes-1.md:27-32`, `review/round-07/hermes-1.md:306-311`, `review/consensus.md:24-35,55-60`, and `consensus.md:441`.
   Every citation from `codex-1` is exact.
   `DERIVED` `membership-history.json` must retain BOTH obligations and store their evidenced dispositions:
   - Dispose the cycle-5 veto as `owner-ruling`, bound to the separate cycle-5 owner decision plus `review/round-06/hermes-1.md:27-32` and `review/round-07/hermes-1.md:306-311`.
     I recommend a second retrospective `user-to-claude-1_...` inbox relay for the cycle-5 branch-deletion decision so every `owner-ruling` uses one uniform authority validator.
   - Dispose `round-01/codex-1.md:131` as `quotation`, bound to that exact line and `consensus.md:441` (`No DISPUTED claim remains.`).
   - Store dispositions inside `membership-history.json` rather than inside `consensus.md` or `review/consensus.md`, because `00-prompt.md:71` forbids edits to signed consensus files.

#### 4. Answer to Facilitator Question 2 (`partial` for Phase 3 `consensus.md`)

`PRIMARY` `COOPERATION.md:811` states: "An excluded participant's filed signoffs, ❌s, `DISPUTED` claims and findings survive. It remains a known signer through immutable membership history; required signers follow the current `participants:`."
`PRIMARY` `internal/consensus/consensus.go:125-136,706-718` checks each `required` participant against `signed`.
It sets `Triage = TriagePartial` when `len(Errors) == 0`, `!hasBlock`, and `len(Missing) > 0`.

`DERIVED` **Answer to Facilitator Question 2:** Yes.
`partial` (zero errors, `Missing: [claude-1]`) is the exact protocol result for Phase 3 `consensus.md` after `claude-1` replaced `codex-1` in cycle 5.
`codex-1` remains a known signer, so `line 500: unknown participant codex-1` disappears and `Triage` is no longer `malformed`.
`required` follows current `participants:` (`[hermes-1, claude-1]`).
`claude-1` did not sign Phase 3 `consensus.md`, so `ready` would be false.

`DERIVED` **What the first idea needs:** Keep `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` untouched.
Add no retroactive signoff from `claude-1` and open no new design round.
Phase 3 closed at `80b4dec` under `[codex-1, hermes-1]`.
The branch `addons-ste100` needs only `membership-history.json`, the historical prompt snapshots under `membership-snapshots/`, and the retrospective inbox relay file(s).
`TestLiveDeckConsensusCorpusMalformedNotAboveBase` counts only `TriageMalformed`, so `partial` passes CI at `9 malformed (base 9)`.

#### 5. Answer to Facilitator Question 3 (Chat relay `user-to-<agent>_<idea>_<topic>.md`)

`PRIMARY` `COOPERATION.md:796-797` permits chat answers and requires the agent to quote the answer verbatim into the next artifact.
`PRIMARY` `parley-deck/inbox/archived/user-to-claude-1_meta-protocol-change-quota-auto-exclude_quota-answer.md:1-24` sets the deck format: `from: user`, `to: <agent>`, `idea: <slug>`, `Relayed by the owner's Claude Code session`, and the verbatim question, selection, and option text.
`PRIMARY` `internal/quota/authority.go:16-18` states the CLI boundary: "This checks attribution and content, not human identity or truth of testimony."

`DERIVED` **Answer to Facilitator Question 3:** Yes, that relay file is sufficient as the authority record under three rules:

1. **Who writes it and when:** The facilitator who received the chat answer writes `parley-deck/inbox/user-to-<agent>_<idea>_<topic>.md` when the answer arrives.
   The facilitator commits it before `membership-history.json` and before any `00-prompt.md` edit.
   For a retrospective backfill, the facilitator (`claude-1`) writes it with the actual date (`date: 2026-12-12`) and cites the earlier committed record (`organizer-notes.md:97-116`, `review/consensus-cycle-05.md:33-41`).
   Ask the owner again only if the answer or its membership effect is ambiguous.
2. **Exact separation of quote and interpretation:** Keep the verbatim question, selected option, and option text untouched under the relay header.
   Place the facilitator's structured interpretation in a separate `## Membership decision` fenced JSON block (`idea`, `before`, `after`, `admissions`) below the quote.
   Never place generated JSON inside the owner's quote block.
3. **Independent verification:** The CLI verifies path prefix, `user-to-` filename, `from: user`, `idea: <slug>`, SHA-256, verbatim `answer`/`option`, and exact JSON match.
   The non-facilitator reviewer (and the owner on PR review) checks that the JSON matches the option that the owner selected.

## New concerns / questions

1. **Non-Git `repro.sh` testability (open):**
   `PRIMARY` `source-context/repro.sh:7-12` copies `parley-deck/ideas/addon-skills-ste100-alignment` without `.git` and without `parley-deck/inbox/`.
   `DERIVED` With `membership-history.json` present, `repro.sh` will fail because the bound inbox relay is absent in the temp copy.
   Never weaken the reader to permit an absent relay; absent authority must always fail closed.
   Verify the repaired branch on a real checkout (or copy `parley-deck/inbox/` in any verification copy).
2. **Two separate owner decisions on `addon-skills-ste100-alignment` (open):**
   `PRIMARY` `organizer-notes.md:41-51` records the cycle-5 branch-deletion decision ("Opraviť v 2.22.0 (Recommended)").
   `PRIMARY` `organizer-notes.md:97-116` records the implementer substitution decision ("Claude dokončí (Recommended)").
   `DERIVED` Should `claude-1` file two retrospective inbox relays on `addons-ste100` (one per decision), or one relay for membership plus `organizer-notes.md:41-51` and `review/round-06/hermes-1.md:27-32` for the veto?
   Two small relays give every `owner-ruling` one uniform `Authority` check.
3. **`parley status` visibility of manual history errors:**
   `PRIMARY` `internal/protocol/workspace.go:358-365` catches `InspectQuota` errors into `IdeaStatus.QuotaPending` and leaves `current` from `00-prompt.md`.
   `DERIVED` Propagate `ReadManualMembership` errors into `IdeaStatus.QuotaPending` in `readIdeas`, so `parley status` always reports a broken `membership-history.json`.

## Current proposal

`DERIVED` Below is one complete, minimal design ready to build.
It converges with `codex-1`'s round-02 `membership-history.json` store.
It drops `closed-quorums.json` and `closed-quorum.json`, and it fixes the shallow-clone snapshot and `FiledVote` rules.

### 1. Record format (`parley-deck/ideas/<slug>/membership-history.json`)

`DERIVED` Store one append-only JSON file per hand-run idea that changes membership.
Ideas with no membership change have no `membership-history.json`.
Ideas with `quota-kickoff.json` or `quota-history/` must never carry `membership-history.json` (mixed stores fail closed).

```text
Ref        = {path, sha256}
GitPrompt  = {source: Ref, commit, blob, snapshot?: Ref}
Passage    = {source: Ref, text}
Authority  = {relay: Ref, answer, option}
Admission  = {agent, kind, evidence: Passage[]}
FiledVote  = {agent, document, source: Ref, block_sha256}
Retained   = {id, kind, agent, source: Ref, text, disposition, rationale, evidence: Passage[], authority?: Authority}
Resolution = {id, disposition, rationale, evidence: Passage[], authority?: Authority}
Change     = {before, after, prior_prompt: GitPrompt, next_prompt: GitPrompt,
              authority: Authority, admissions: Admission[], filed: FiledVote[],
              retained: Retained[], dispositions?: Resolution[]}
History    = {version: 1, idea, track, initial, kickoff: GitPrompt, changes: Change[]}
```

`DERIVED` Field rules:

- `version` equals `1`. `idea` equals the directory slug and `00-prompt.md` `idea:`. `track` equals normalized `00-prompt.md` `track:` (`fast`, `standard`, or `deliberation`).
- `initial`, `before`, and `after` are non-empty ordered arrays of unique agent IDs (`^[A-Za-z0-9][A-Za-z0-9._-]*$`).
- `changes` is non-empty, and every change alters membership (`!reflect.DeepEqual(before, after)`).
- Every `Ref.path` is clean, slash-normalized, relative to deck root, non-symlinked, and non-escaping.
  Idea files must stay under `parley-deck/ideas/<slug>/`.
  Relays must stay under `parley-deck/inbox/user-to-*.md` or `parley-deck/inbox/archived/user-to-*.md`.
- Every `sha256` and `block_sha256` is 64 lowercase hex characters. Every `commit` and `blob` is 40 or 64 lowercase hex characters.
- `GitPrompt.snapshot` is optional. When present, its path lives under `parley-deck/ideas/<slug>/membership-snapshots/<sha256>.md` and its bytes match `GitPrompt.source.sha256`.
  Use `snapshot` when `kickoff` or `prior_prompt` bytes no longer exist in live `00-prompt.md`.
  This lets shallow CI (`fetch-depth: 1`) and verified archives parse historical prompts offline.
- `Authority.relay` has frontmatter `from: user` and `idea: <slug>`.
  Its body contains `Authority.answer` and `Authority.option` verbatim, plus a `## Membership decision` fenced JSON block (`idea`, `before`, `after`, `admissions`) that matches the `Change` entry.
- `admissions` has one entry per agent in `after` not yet in `known`:
  - `kind: "catch-up"` requires `evidence` for `round-01/<agent>.md` that passes `ValidateQuotaCatchup`.
  - `kind: "completed-substitution"` applies only to an owner-approved mid-idea replacement in a hand-run idea.
    It requires `evidence` passages from four files: `prior_prompt` (old implementer/facilitator), `next_prompt` (reassigned implementer), `IMPLEMENTATION.md` (successor execution record), and `review/consensus.md` (signed review).
    It grants no automatic single-reviewer exception and no extra role rights.
- `filed` records every signoff by a former agent (in `before`, absent from `after`) in pre-change consensus files (`consensus.md`, `review/consensus.md`, `FINAL.md`).
  `document` is `"design"`, `"review"`, or `"final"`.
  `block_sha256` is the SHA-256 of the normalized signoff block (`\r\n` to `\n`, outer whitespace trimmed).
- `retained` records every item from `CaptureQuotaObligations` for removed agents on the pre-change tree (vetoes, findings, `DISPUTED` lines).
  Valid `disposition` values are `"open"`, `"resolved"`, `"owner-ruling"`, and `"quotation"`.
  - Default is `"open"`. Every `"open"` item blocks consensus (`TriageBlocked`).
  - `"owner-ruling"` (required to clear a `"veto"`) requires `authority` (valid `from: user` relay) and independent non-implementer `evidence` passages.
  - `"resolved"` (for `"finding"` or `"dispute"`) requires independent non-author, non-implementer `evidence` passages.
  - `"quotation"` (for lexical `"dispute"` hits) requires `evidence` with the exact quoted line and an independently signed disposition passage.
  - Later resolution of an `"open"` item appends a `Resolution` entry to `dispositions` keyed by `id`. Never edit the original `Retained` entry.

### 2. Reader and integration

`DERIVED` Add `internal/protocol/manual_membership.go` and connect it in `internal/protocol/quota.go`, `internal/protocol/workspace.go`, and `internal/consensus/consensus.go`:

1. **Store precedence (`internal/protocol/quota.go`):**
   - Run `quota.ReadHistory(ideaDir)` first.
   - If `quota-kickoff.json` or `quota-history/` AND `membership-history.json` both exist, return error `conflicting membership stores: both quota history and membership-history.json exist`.
   - If `quota` history exists, keep all current behavior unchanged.
   - If `quota` history is absent and `membership-history.json` exists, validate with `ReadManualMembership(ideaDir)` and return `(m.Current, m.Known, nil)`.
   - If neither store exists, run the Git closed-prompt tamper check (section 4, items 11-12); if clean or non-Git, return `(fallback, fallback, nil)`.
2. **Strict decode and validation (`ReadManualMembership`):**
   - Decode with `quota.DecodeRevisionRequest` (rejects duplicate keys, unknown fields, and trailing bytes).
   - Reject duplicate `participants:` or `track:` keys in `00-prompt.md` (`internal/protocol/quota.go:43-57`).
   - Check every `Ref` path, symlink prohibition, and SHA-256 digest.
   - Parse each `GitPrompt` from `git show <commit>:<path>` when the commit is present in Git, else from `snapshot` or live `source`.
     On non-shallow Git repos, also check commit type, blob ID, first-parent ancestry (`kickoff -> prior_prompt -> next_prompt`), and byte equality with any `snapshot`.
   - Replay `current = initial` and `known = initial`.
     For each change, check `before == current`, `prior_prompt`, `next_prompt`, `authority`, `admissions`, `filed`, `retained`, and `dispositions`.
     Advance `current = after` and `known = union(known, after)`.
   - Check that live `00-prompt.md` matches final `current` and `History.track`.
   - In a Git repo, verify that `HEAD:membership-history.json` and `HEAD:00-prompt.md` match the worktree for closed ideas.
3. **Consensus signoff and obligation gate (`internal/consensus/consensus.go`):**
   - `Status` (`:125`) reads `current` (via `findIdea`) and `known` from `protocol.QuotaMembers`.
   - For manual-history ideas, match every signoff by a former member (`in known`, not in `current`) against `m.FiledVotes` for the active document.
     If no `FiledVote` matches `(agent, document, block_sha256)`, add error `line N: unrecorded historical signoff for <agent>` (`TriageMalformed`).
   - Call `protocol.UnresolvedManualObligations(idea.Path)` alongside `UnresolvedQuotaObligations`.
     Any unresolved obligation populates `result.Retained` and sets `TriageBlocked` unless already `TriageMalformed`.
   - `AppendSignoff` (`:279-307`) keeps `contains(currentIDs, opts.Agent)`, so former members cannot append new signoffs.
   - `readIdeas` (`internal/protocol/workspace.go:358-365`) surfaces `ReadManualMembership` errors into `IdeaStatus.QuotaPending`.

### 3. CLI commands and protocol impact

`DERIVED` No new CLI subcommands are needed in v1.
- Hand-run ideas commit `membership-history.json` and the relay through normal deck review.
- `parley consensus status [--review] [--json]`, `parley status`, and `parley consensus append/finalize` validate `membership-history.json` automatically.
- `parley-deck/COOPERATION.md` needs zero changes (implements lines 482-483, 803, 811, 942-943).

### 4. Fail-closed cases

`DERIVED` Each case below returns an error from `QuotaMembers` (or `malformed`/`blocked` from `Status`) and never reports `ready`:

1. Both `quota-kickoff.json` (or `quota-history/`) and `membership-history.json` exist.
2. Corrupt, truncated, unknown-field, duplicate-key, or trailing-byte JSON in `membership-history.json`.
3. Symlink, absolute path, `..` segment, or path outside `parley-deck/ideas/<slug>/` or `parley-deck/inbox/[archived/]user-to-*.md`.
4. SHA-256 mismatch on any `Ref`, `GitPrompt`, `snapshot`, `Passage`, or `Authority.relay`.
5. Absent `Authority.relay`, `from:` not `user`, wrong `idea:`, absent verbatim `answer` or `option`, or mismatched `## Membership decision` JSON.
6. Absent or invalid `Admission` for a new identity (for example a kickoff drop with a `round-01/` file, or incomplete substitution evidence).
7. Broken chain (`before != current`), empty `changes`, no-op change, duplicate IDs, or live `00-prompt.md` mismatch against final `current` or `track`.
8. Duplicate `participants:` or `track:` keys in `00-prompt.md`.
9. Unrecorded or altered signoff block from a former member (`FiledVote` mismatch or wrong document) -> `malformed`.
10. Unresolved (`open`) or unverified `Retained` obligation -> `blocked`.
11. Uncommitted edit to `00-prompt.md` (`participants:` or `track:`) or `membership-history.json` on a closed idea in Git -> error.
12. Post-close committed edit to `00-prompt.md` (`participants:` or `track:`) on a closed idea in a non-shallow Git repo without `membership-history.json` -> error.
13. Git commit, blob, or first-parent ancestry mismatch on `GitPrompt` in a non-shallow Git repo -> error.

### 5. Tests

`DERIVED` Add two focused test files:

1. `internal/protocol/manual_membership_test.go`:
   - Valid one-change and two-change histories (`current` and `known` replay).
   - Mixed-store refusal (`quota-kickoff.json` + `membership-history.json`).
   - Strict JSON rejections, path traversal, symlink refusal, SHA-256 mismatch, and duplicate prompt keys.
   - Authority rejections (wrong `from`, wrong `idea`, absent verbatim text, mismatched `## Membership decision` JSON).
   - Admission rejections (kickoff drop with a `round-01/` file, incomplete substitution evidence).
   - Retained obligations (`open`, `owner-ruling`, `resolved`, `quotation`) and absent independent evidence refusal.
   - Full-Git ancestry check, shallow-clone snapshot check, uncommitted prompt-edit refusal, and post-close committed prompt-edit refusal without `membership-history.json`.
   - Non-Git closed idea without `membership-history.json` preserves current behavior.
2. `internal/consensus/manual_membership_test.go`:
   - `addon-skills-ste100-alignment` end-to-end fixture: Phase 3 reads `partial` (`Missing: [claude-1]`, zero errors) and review reads `ready`.
   - Former member `AppendSignoff` refused; signed bytes stay identical.
   - Forged historical signoff in `review/consensus.md` or edited signoff in `consensus.md` reads `malformed`.
   - Unresolved archived veto or `DISPUTED` item sets `blocked`; valid evidenced disposition clears it.
   - Single prompt edit on a closed idea (`[A, B]` to `[A]`) fails closed in Git; an `excluded:` marker alone grants zero signer rights.
   - All seven legacy `excluded:` ideas on `main` keep identical design and review triages.
   - Existing `internal/consensus/quota_test.go` and `internal/membership/revision_test.go` pass unchanged.
   - Separate live-deck test (`TestLiveDeckConsensusCorpusNoStatusErrors`) checks zero `Status` errors across all live `consensus.md` files.
     Keep `TestLiveDeckConsensusCorpusMalformedNotAboveBase` and `const baseMalformed = 9` unchanged.

### 6. Files to change and size estimate

`DERIVED` Production files (4 files, ~300-380 lines):

1. `internal/protocol/manual_membership.go` (new, ~250-300 lines) — schema types, strict decode, ref/passage/authority/admission/obligation checks, Git checks, and closed-prompt tamper check.
2. `internal/protocol/quota.go` (~20-25 lines) — mixed-store check, call `ReadManualMembership` when `quota` history is absent, and run closed-prompt Git check on fallback.
3. `internal/protocol/workspace.go` (~10 lines) — surface `ReadManualMembership` errors and `current` participants in `readIdeas`.
4. `internal/consensus/consensus.go` (~35-45 lines) — enforce `FiledVote` block digest for former members and call `protocol.UnresolvedManualObligations` in `Status`.

`DERIVED` Test files (2 files, ~250-320 lines):

1. `internal/protocol/manual_membership_test.go` (new, ~130-170 lines).
2. `internal/consensus/manual_membership_test.go` (new, ~120-150 lines).

`DERIVED` Zero new central metadata files (`no parley-deck/meta/closed-quorums.json`), zero `COOPERATION.md` edits, and zero edits to `internal/quota/` or `internal/driver/`.

### 7. Steps for `addon-skills-ste100-alignment` (on branch `addons-ste100`, after CLI release)

`DERIVED` Keep `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` byte-identical:

1. Have `claude-1` file two retrospective inbox relays with `date: 2026-12-12`, `from: user`, `idea: addon-skills-ste100-alignment`, and `Relayed by the owner's Claude Code session`:
   - `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_membership-ruling.md` with verbatim text from `organizer-notes.md:97-116` and the `## Membership decision` JSON (`before: ["codex-1", "hermes-1"]`, `after: ["hermes-1", "claude-1"]`, `admissions: [{"agent": "claude-1", "kind": "completed-substitution"}]`).
   - `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_cycle-5-branch-delete-ruling.md` with verbatim text from `organizer-notes.md:41-51`.
2. Add immutable prompt snapshots under `parley-deck/ideas/addon-skills-ste100-alignment/membership-snapshots/<sha256>.md`.
   Store the kickoff prompt (`91e2f2d04331d19c1192fd7fe7f543153c1d9186`, blob `ccbce3b18490a77e153255b10fa4ebe220524403`) and pre-change prompt (`9543d02bd8e8622426a11f09e99b9209c823f2e5`, blob `3a7a4e68a7e175c19a90f9578bf09b027db75799`).
3. Add `parley-deck/ideas/addon-skills-ste100-alignment/membership-history.json`.
   Bind kickoff `91e2f2d...`, prior prompt `9543d02...`, next prompt `4425038...`, the membership relay, `completed-substitution` evidence (`IMPLEMENTATION.md:2-9`, `review/consensus.md:129-135`), and `FiledVote` for `codex-1` in `consensus.md:500-503`.
   Record both retained obligations: `review/consensus-cycle-05-blocked.md:90` as `owner-ruling` (cycle-5 relay, `review/round-06/hermes-1.md:27-32`, `review/round-07/hermes-1.md:306-311`) and `round-01/codex-1.md:131` as `quotation` (`consensus.md:441`).
4. Run `parley consensus status --dir . addon-skills-ste100-alignment` (expect `partial`, zero errors, `Missing: [claude-1]`).
   Run `parley consensus status --dir . --review addon-skills-ste100-alignment` (expect `ready`).
   Run `go test ./internal/consensus -run 'TestLiveDeckConsensusCorpus' -count=1 -p 2 -v` (expect 89 checked, 9 malformed, 0 errors).

### 8. Agreed vs. open points

`DERIVED` **Agreed between `codex-1` and `hermes-1`:**

1. Use one append-only idea-local `membership-history.json` for hand-run ideas that change membership.
   Keep `quota-kickoff.json` and `quota-history/` driver-only, add no new CLI commands, and make zero edits to `COOPERATION.md`.
2. Reject marker parsing (`excluded:`) and disk inference (`round-01/`, `FINAL.md`) as membership authority.
3. Require a `from: user` inbox relay (`user-to-<agent>_<idea>_<topic>.md`) written by the facilitator who received the chat answer.
   Separate the verbatim owner quote from the facilitator's `## Membership decision` JSON block.
4. Keep full retained-obligation capture (`review/consensus-cycle-05-blocked.md:90` veto and `round-01/codex-1.md:131` quotation) and require independent evidenced disposition for each item.
5. Bind each removed member's historical signoff (`FiledVote` with document and block SHA-256) so former signers cannot forge or alter signoffs.
6. Phase 3 `consensus.md` of `addon-skills-ste100-alignment` reads `partial` (`Missing: [claude-1]`, zero errors) and `review/consensus.md` reads `ready`.
   Keep `00-prompt.md` and signed consensus files byte-identical.
7. Keep `TestLiveDeckConsensusCorpusMalformedNotAboveBase` and `const baseMalformed = 9` unchanged, and add a separate live-deck zero-error test.

`DERIVED` **Open points for consensus or round 3 (if needed):**

1. **Closed-idea tamper check without `membership-history.json`:** `codex-1` proposes `parley-deck/meta/closed-quorums.json`, idea-local `closed-quorum.json`, and hard error `closed quorum evidence unavailable` on bare copies.
   `hermes-1` counter-proposes Git-native checks (`HEAD` worktree diff at any depth plus first-`FINAL.md` commit check on non-shallow Git repos).
   This avoids a 93-row central registry and keeps `repro.sh` and non-Git unit tests intact.
2. **Retrospective relay for the cycle-5 branch-delete veto on `addons-ste100`:** Decide how `owner-ruling` binds authority.
   `hermes-1` recommends a second retrospective `user-to-claude-1_...` inbox relay so every `owner-ruling` uses one uniform validator.
   The alternative binds directly to `organizer-notes.md:41-51` and `review/round-06/hermes-1.md:27-32`.
3. **Non-Git `repro.sh` copy expectations:** Confirm that an absent relay always fails closed when `membership-history.json` exists, and that `repro.sh` never weakens relay verification.
