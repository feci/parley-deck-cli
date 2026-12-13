---
agent: codex-1
idea: excluded-known-signer
round: 3
date: 2026-12-12
responding-to: [hermes-1/round-02]
---

## Position changes since round 2

`DERIVED` I withdraw my proposal for a register of closed ideas. I also withdraw the proposal for an archive manifest. I accept the separate cycle 5 relay. I require independent Git evidence for a manual record. I propose one correction to the check for a filed vote.

`PRIMARY` `parley protocol packet --dir . --phase 2 --track deliberation --idea excluded-known-signer` returned `context_mode: full`. `PRIMARY` The packet and source had SHA-256 `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`. `PRIMARY` The command gave no `fallback_reason`.

## Responses to others

### @hermes-1 &#8212; round-02

**The three decisions**

1. `DERIVED` Defer the general tamper check for closed ideas without membership history to a separate idea. `PRIMARY` The facilitator limits the constraint to new behavior (`organizer-notes.md:66-74`). `PRIMARY` The baseline reproducer changes only `participants:` and gets `malformed`, `partial`, and `ready` for the same design (`source-context/repro.sh:13-23`, `source-context/repro-output.txt:4-43`). `PRIMARY` Both legacy returns supply `fallback, fallback, nil` (`internal/protocol/quota.go:149-165`). `DERIVED` It is safe to leave that path intact if a recorded idea cannot enter it through a failed proof. `DERIVED` A general close register or a search for the first `FINAL.md` adds no proof about an excluded signer.
2. `DERIVED` File two owner relays. `PRIMARY` At `7231049`, the first idea's `organizer-notes.md:41-51,97-116` records two selections. `PRIMARY` Its `review/round-06/hermes-1.md:27-34` quotes the order to fix the defect. `PRIMARY` Its `review/round-07/hermes-1.md:304-311` reports the test and closure. `DERIVED` The first ruling authorizes the fix. `PRIMARY` Round 07 verifies the fix. `PRIMARY` The second ruling authorizes the substitution. `DERIVED` Use one relay validator for both decisions.
3. `DERIVED` A manual record in a directory without Git gets `manual membership: Git evidence unavailable`. `DERIVED` The inbox alone cannot establish chronology. `PRIMARY` I inspected `git archive 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment` in memory. `PRIMARY` Its inventory contained the prompt, zero `.git/` paths, and zero inbox paths. `PRIMARY` The reproducer copies the same idea without the inbox (`source-context/repro.sh:7-12`). `DERIVED` Keep the reproducer as baseline evidence. Check the repair in a real checkout. An ordinary directory without either record keeps its legacy behavior under §11.A (`COOPERATION.md:1012`).

**The seven round-02 agreements**

1. `DERIVED` I agree on one append-only `membership-history.json` per affected idea. `PRIMARY` The quota reader starts with `k.Participants` and validates every batch (`internal/quota/history.go:150-189`). `PRIMARY` Its existing manual revision rejects a closed idea (`internal/protocol/quota_manual.go:30-36`). `DERIVED` The separate file avoids exceptions in that path. The current CLI commands and protocol suffice (`COOPERATION.md:482-483,803,811`).
2. `DERIVED` I agree on the source of membership. `PRIMARY` At `bef2f57`, `protocol-generation-bias/00-prompt.md:6-7` excludes opencode-1. `PRIMARY` Its `round-01/opencode-1.md:2-4` exists. `PRIMARY` In `protocol-overlay-local-extension`, the prompt at line 5 includes opencode-1. `PRIMARY` Its `FINAL.md:6-7` omits it from `participants:` and lists it under `absent:`. `DERIVED` Neither a filed artifact nor a marker proves a seat.
3. `DERIVED` I agree on a facilitator relay with a separate verbatim answer and structured decision. `PRIMARY` `COOPERATION.md:796-797` permits chat and requires the next artifact to quote the answer. `PRIMARY` `inbox/archived/user-to-claude-1_meta-protocol-change-quota-auto-exclude_quota-answer.md:1-19` shows the attribution, selected answer, and option. `PRIMARY` `internal/quota/authority.go:16-25,91-110` verifies committed content and attribution. `DERIVED` A reviewer must still check that the facilitator interpreted the selected option correctly.
4. `DERIVED` I agree on full capture and independent dispositions. `PRIMARY` I applied the predicates at `internal/protocol/quota_retained.go:28-39,54-93` to the files from `git ls-tree -r 9543d02` for codex-1. `PRIMARY` The two results were `veto review/consensus-cycle-05-blocked.md 90` and `dispute round-01/codex-1.md 131`. `PRIMARY` The first file requests an ancestry check at lines 90-93. `PRIMARY` The second quotes §15.3 at line 131. `PRIMARY` The signed design says “No `DISPUTED` claim remains.” at `consensus.md:441`.
5. `DERIVED` I agree on binding each former member's filed vote. I reject `(agent, document, block_sha256)` as a sufficient match. `PRIMARY` The parser reads the decision and signoffs from the same file (`internal/consensus/consensus.go:569-576,588-628`). `DERIVED` Check the original decision bytes as well as the block.
6. `DERIVED` I agree on `partial` for design and `ready` for review as acceptance criteria. `PRIMARY` I ran `parley consensus status --dir ../addons-ste100 --json addon-skills-ste100-alignment` with and without `--review`. `PRIMARY` Design returned `malformed`, `missing: [claude-1]`, and `line 500: unknown participant codex-1`. `PRIMARY` Review returned `ready`. `PRIMARY` Both returned `[hermes-1, claude-1]`. `PRIMARY` The design votes are at `7231049:consensus.md:495-503`. `PRIMARY` The review votes are at `7231049:review/consensus.md:129-135`. `PRIMARY` Design and deliberation review require all current members (`internal/consensus/consensus.go:161-169,706-721`). `DERIVED` Recognize the filed design vote. Leave claude-1 missing. Preserve the historical close at `80b4dec`.
7. `DERIVED` I agree on the limit of nine and a separate zero-error test. `PRIMARY` The current test executes `continue` after a status error. `PRIMARY` It counts only successful reads (`internal/consensus/consensus_gate_regression_test.go:94-112`). `PRIMARY` I counted `parley-deck/ideas/<slug>/consensus.md` paths with `git ls-tree -r --name-only`. `PRIMARY` I ran `parley consensus status --json` for each path. `PRIMARY` The counts at `bef2f57` were 88 reads, nine malformed results, and zero read errors. `PRIMARY` At `7231049`, they were 89, ten, and zero. `PRIMARY` Only `addon-skills-ste100-alignment` joined the malformed set. `DERIVED` Fail the companion test on any read error. Count every matching path without a fixed corpus size.

## New concerns / questions

| Check | Evidence and result |
| --- | --- |
| One commit adds a record, a relay, and a snapshot | `PRIMARY` I replaced codex-1 with `observer` in a memory copy of `9543d02:00-prompt.md` and calculated its SHA-256. `PRIMARY` The new digest matched the new snapshot. `PRIMARY` Its bytes differed from the committed prompt. `PRIMARY` `git merge-base --is-ancestor 7231049 7231049` returned 0. `PRIMARY` The same check against `7231049^` returned 1. `DERIVED` Require evidence from a strict predecessor of the record publication. Equality with `HEAD`, a digest in the record, or an ancestor test that admits equality cannot establish that order. |
| A never-admitted agent appears in `initial` or `after` | `PRIMARY` I extracted the ordered lists with `git show 9543d02:<prompt>` and `git show 4425038:<prompt>`. `PRIMARY` Neither contained `observer`. `DERIVED` Derive initial membership from the accepted kickoff. Check every later admission and exact owner directive. A new roster plus a round file supplies neither proof. |
| A record removes a required signer | `PRIMARY` I compared the actual design signers with two lists in memory. `PRIMARY` `[hermes-1]` gave `missing=[]`. `PRIMARY` `[hermes-1, claude-1]` gave `missing=[claude-1]`. `DERIVED` Reject a shorter `after` even if it matches an edited prompt. The earlier owner directive must authorize the entire ordered transition. |
| A copy has no Git | `PRIMARY` The archive inventory above contains neither commit objects nor an inbox. `DERIVED` Refuse the record before quorum calculation. Return the same error if that copy also contains a self-issued relay or manifest. |
| A different decision reuses a former signer's block | `PRIMARY` I prefixed different decision text to the bytes from `git show 9543d02:parley-deck/ideas/addon-skills-ste100-alignment/consensus.md` in memory. `PRIMARY` The normalized codex-1 block still had SHA-256 `556fd728318dbb32f136eb5b310b8554e92e743d8a532b5d1909a99c65d7b24a`. `PRIMARY` The decision prefix differed. `DERIVED` A path and a block hash alone let an old vote approve a different decision at the same path. |

`PRIMARY` I ran `parley --version` and got `parley 1.57.0`. `DERIVED` The error texts and repaired results below are acceptance criteria.

## Current proposal

**Record and authority**

`DERIVED` Use this version-1 JSON shape. Brackets denote arrays. A question mark denotes an optional field. Each `id` in a roster is an agent ID.

```text
History    = {version, idea, kickoff, changes: [Change], dispositions: [Disposition]}
Change     = {before: [id], after: [id], authority: Authority, prior_ruling?: Passage, admissions: [Admission]}
Authority  = {path, commit, blob, sha256, quote}
Admission  = {agent, kind, evidence: [Passage]}
Passage    = {commit, path, text}
Disposition = {id, kind, rationale, evidence: [Passage], authority?: Authority}
```

`DERIVED` Set `version` to `1`. Set `idea` to the directory slug. Use the full commit ID of the first accepted post-readiness prompt for `kickoff`. Enumerate each ordered roster change on the idea branch. Use its predecessor for the prior prompt and evidence tree. Reject a later kickoff or ambiguous predecessor.

`DERIVED` Derive `initial`, `track`, prior prompt bytes, votes, and retained items from these trees. Omit duplicate snapshots and inventories.

`DERIVED` Require at least one change. Require nonempty, ordered lists of unique valid IDs. Require `admissions` and `dispositions`, including empty arrays. Use the ID grammar at `internal/protocol/quota_manual.go:121`. Reject no-op changes. Require exact lowercase JSON keys.

`DERIVED` Reject missing fields, duplicate keys, unknown fields, case aliases, and trailing data. Reuse `quota.DecodeRevisionRequest` for its strict checks (`internal/quota/history.go:193-211,376-400`). Reject duplicate authority-bearing frontmatter keys, including `idea`, `participants`, `track`, and the role fields used as evidence. Ignore display markers.

`DERIVED` The facilitator who received the answer files `user-to-<agent>_<idea>_<topic>.md`. Use `from: user`, the matching `to:`, the idea slug, and the actual filing date. Preserve the available verbatim question, selection, and option text. For the first idea, use the attribution `Relayed by the owner's Claude Code session`. Cite the earlier decision for retrospective testimony. Never reconstruct a missing verbatim question. Keep the following single fenced JSON object outside the quote under `## Membership decision`.

```text
{idea, before: [id], after: [id], admissions: [{agent, kind}]}
```

`DERIVED` Verify `Authority` with `quota.ValidateAuthority` (`internal/quota/authority.go:39-62,91-110`). Restrict the path to the exact active or archived inbox filename for this recipient and idea. Require one labelled blockquote for the selected answer and option. Match `quote` verbatim within that selection. Reject a match confined to the question or an unselected option. Compare the entire directive with the change, including order and admissions.

`DERIVED` For a veto relay use `## Veto decision` with `{idea, id}`. Require its `quote` in the next independent artifact. Have the independent reviewer compare each directive with the selected option and evidence. `PRIMARY` `ValidateAuthority` checks attribution and content (`internal/quota/authority.go:16-18`). `DERIVED` Acceptance of the history and its meaning depends on deck review.

`DERIVED` File the relay before the roster change for new decisions. For a retrospective membership relay, require `prior_ruling` from the transition or an earlier commit. Require that passage to quote the same selection and authorize the same membership change. Verify the excerpt at its committed path. Require each relay and its independent evidence in a strict predecessor of the first publication of that entry. For a new change, publish the prompt and complete record together after the relay. Reject a retrospective relay without that historical decision. Preserve all earlier entries.

**Membership reader**

1. `DERIVED` Detect the manual record by its fixed idea-relative path. Require a regular working file equal to its committed blob. Detect a worktree deletion from the index or `HEAD`. Detect a committed deletion from the accepted path history. Reject a deletion, uncommitted replacement, or unreadable record. Refuse coexistence with `quota-kickoff.json` or `quota-history/`, including an empty directory.

   `DERIVED` Check for the mixed store before any writer imports a pending quota revision (`internal/membership/revision.go:17-27`). Preserve existing quota-only results, errors, and pending states. Preserve both genuine legacy returns (`internal/protocol/quota.go:149-165`). Never convert a missing dependency of a detected record into a legacy return.
2. `DERIVED` Pin one checked-out commit per read. Verify the record against that tree. Freeze `version`, `idea`, and `kickoff` at first publication. Require both old arrays as exact ordered prefixes of their replacements. Accept an identical retry. Reject edits, truncation, removal, or conflicting histories.

   `DERIVED` On a merge, follow the parent that supplied the idea history. Accept identical inherited history. Allow one accepted prefix to extend the other. Refuse incompatible histories from two parents. Do not require the idea branch to be the first parent of the integration merge (`COOPERATION.md:1093-1100`). Limit the path-history query to `membership-history.json`. Batch record discovery once per workspace read (`internal/protocol/workspace.go:334-365`).
3. `DERIVED` Check the kickoff and each transition on that idea lineage. Require the original idea path and a regular prompt blob. Compare the ordered rosters with the actual parent and child. Account for every intervening roster change, including a change later reversed. Reject an unrelated branch, a skipped change, an earlier candidate roster, or an unexplained track change.

   `DERIVED` Require all evidence commits on the accepted lineage. Require each relay commit to precede its entry publication strictly. A merge of unrelated evidence does not establish an earlier owner decision.
4. `DERIVED` Start `current` and `known` at the kickoff roster. Pair each chronological roster change with exactly one record entry. Require `before == current`. Require the directive and actual next prompt to equal `after`. Verify one admission for each ID in `after` absent from `before`.

   `DERIVED` Reject any extra admission. Use `catch-up` with `ValidateQuotaCatchup` and its bound prior rounds (`internal/protocol/quota_manual.go:88-116`).

   `DERIVED` Use `completed-substitution` only for an owner-approved, completed replacement. Require the owner to name the departing implementer and the prior facilitator as successor. Verify both prompt roles and the successor’s completed execution record. Check the original review signatures of the successor and a different eligible reviewer. Use the existing document parser on committed bytes to avoid recursive membership checks. Require the existing §5 solo exception if the roster falls below two. This record grants no role, waiver, withdrawal, or reviewer-count exception. Reject a prohibited return under §5. An ambiguous admission stops replay.
5. `DERIVED` Set `current = after`. Add each accepted ID to `known`. Compare the final roster, idea, and effective track with the live prompt and the committed projection. Permit ordinary status updates. Feed the verified roster into the existing track-specific voter calculation. Compare and parse the same prompt bytes for that calculation. A mutable `status:` cannot disable these checks.
6. `DERIVED` Read committed regular blobs for evidence. Require source commits to use full object IDs for this repository. Require each `sha256` to have 64 lowercase hexadecimal digits. Use `blob` for the Git blob ID and `commit` for the commit that contains the path. Use repository-relative paths confined to this idea or the specified inbox. Reject symlinks, escapes, absent passages, and wrong ideas.

   `DERIVED` Compare full blob IDs and SHA-256 where `Authority` requires them. Use exact excerpts for `Passage.text`. A later legitimate inbox archive or deletion does not erase the committed relay (`internal/quota/authority.go:16-18`).

`DERIVED` Validate when the required Git objects and ancestry are available. Fail closed if shallow history cuts a necessary proof. Do not fetch during status.

`DERIVED` Set checkout `fetch-depth` to `0` on macOS and Ubuntu. Select the existing Windows depth with `${{ runner.os == 'Windows' && 1 || 0 }}` (`.github/workflows/tests.yml:19,39-42`, `00-prompt.md:83`). A depth-one Windows run with a manual record can fail the new zero-error test. Do not waive that error.

`DERIVED` An export that lacks both Git and the manual record can look identical to an ordinary legacy copy. Apply the legacy reader there. An incomplete shallow checkout can also conceal a previously deleted record. A protected publication must reject deletions in the full-history check. This limit does not give a new signer authority from a prompt edit.

**Votes and obligations**

`DERIVED` Derive each `FiledVote` as `{agent, document, source_blob, block_sha256}` from the actual pre-change tree. Use `consensus.md`, `review/consensus.md`, or `FINAL.md` for `document`. Use the consensus parser's signoff boundaries (`internal/consensus/consensus.go:588-628`). Normalize CRLF to LF and trim outer block whitespace before the block hash.

`DERIVED` Normalize line endings for the document prefix. Require the complete original bytes through the last filed block. Permit only separator whitespace and complete signoff blocks after that prefix. Each new signer must hold a seat at the time of filing. Validate later departures against their own pre-change trees. Match each original block exactly once.

`DERIVED` This preserves the decision body, earlier votes, and reservations. Accept a replacement draft only if the archive retains the exact prior decision and votes. Require new current-member votes on the replacement. Refuse deletion of an old vote without that preserved decision. End the original decision when its path is removed or replaced. Never apply an archived vote to a new decision at that path.

`DERIVED` Share this check between `Status` and the pre-write validation in `AppendSignoff`. Keep the existing current-member append restriction. `PRIMARY` Append currently validates at `internal/consensus/consensus.go:301-325`, writes at lines 333-344, and calls `Status` afterward. `DERIVED` A status-only fix can report an error after a write. Reuse the preflight before mutation. Keep the existing finalization and driver gates (`internal/consensus/consensus.go:401-425`, `internal/driver/consensus.go:45-51`).

`DERIVED` Apply the full `CaptureQuotaObligations` rules to every departing member's pre-change tree. Share the existing predicates and ID calculation with the Git-tree reader (`internal/protocol/quota_retained.go:23-39,54-93`). Include archives. Start every candidate as open. Match each optional disposition to exactly one derived ID. Store `kind` as `owner-ruling`, `resolved`, or `quotation`.

`DERIVED` Require a nonempty rationale and exact evidence passages. Use the existing `obligation-` ID from `internal/protocol/quota_retained.go:34-37`. Allow a later disposition to append without a new membership change. Reject duplicate or unrelated dispositions. An absent disposition leaves the obligation open.

`DERIVED` For a veto require its separate owner ruling, the next artifact's verbatim quote, and independent evidence of any required repair. For a finding or genuine dispute require an explicit independent disposition. For a lexical quotation require the original passage and an independently accepted disposition in the same idea. Require the relevant canonical independent review or signed decision for the same idea. Verify the review author differs from the implementer and the departing author. Check the cited passage against that source. Exclusion alone disposes of nothing.

`DERIVED` An open item sets `blocked` unless `malformed` takes precedence. Keep an active veto in force until its exact identified block has a verified owner disposition. Preserve all original signoff bytes in the result.

**Exact diagnostics**

`DERIVED` Return the following messages at the membership boundary. Angle brackets denote actual IDs, fields, or paths. Return no signer lists on error. Keep existing quota-only and document errors.

| Condition | Message or result |
| --- | --- |
| Both stores | `conflicting membership stores: both quota history and membership-history.json exist` |
| Non-Git copy or missing ancestry/object | `manual membership: Git evidence unavailable` |
| Working record differs, was deleted, or rewrites an accepted prefix | `manual membership: history changed` |
| Invalid record shape, key, list, ID, or version | `manual membership: invalid field <field>` |
| Bad path, file type, digest, or passage | `manual membership: invalid evidence <path>` |
| Incomplete lineage, wrong kickoff, conflicting parent, or inconsistent change | `manual membership: invalid roster transition` |
| Missing, same-publication, wrong, or mismatched owner relay | `manual membership: invalid owner authority` |
| Invalid addition or return | `manual membership: invalid admission for <agent>` |
| Live idea, roster, or track differs | `manual membership: prompt differs from recorded membership` |
| Invalid disposition or missing independent evidence | `manual membership: invalid disposition for <id>` |
| New, altered, or replayed former vote | `line N: unrecorded historical signoff for <agent>` and `malformed` |
| Missing historical vote with no preserved decision | `missing historical signoff for <agent>` and `malformed` |
| Open obligation | `blocked` with the obligation ID in `retained_obligations` |

`DERIVED` Check Git availability first for a detected manual record. With available ancestry, report a missing relay as invalid owner authority. Report a former author's direct append through the existing `unknown participant %q` guard (`internal/consensus/consensus.go:279-281`). Report workspace membership errors through `IdeaStatus.QuotaPending` (`internal/protocol/workspace.go:356-370`). Status reads must not repair or modify evidence.

**Files, tests, and estimate**

- `DERIVED` Add `internal/protocol/manual_membership.go` for the reader, replay, and evidence checks. Adapt `internal/protocol/quota.go`, `internal/protocol/quota_retained.go`, and `internal/protocol/workspace.go` at the cited gates. Adapt `internal/consensus/consensus.go` for byte-based vote validation and dispositions. Set the checkout depth at `.github/workflows/tests.yml:39`. Reuse the existing CLI commands and close gates.
- `DERIVED` Add `internal/protocol/manual_membership_test.go` and `internal/consensus/manual_membership_test.go`. Estimate 400-650 production lines, 250-400 test lines, and two checkout configuration lines. Count the first idea’s record and two relays separately.
- `DERIVED` Test normal publication, retrospective publication, two transitions, identical retries, conflicting prefixes, change reversal, and a merge through the second parent. Test same-commit forgery, wrong selection, outsider, kickoff drop, unauthorized removal, incomplete admission, and an unrelated evidence commit. Test duplicate keys, path errors, mixed stores, deleted records, and a changed roster or track. Require errors before any signoff or close write.
- `DERIVED` Test an ordinary non-Git idea, a recorded non-Git copy with and without the relay, a depth-one checkout, and the same checkout after history arrives. Test both a fresh record and an existing record with an uncommitted deletion. Check no-store compatibility for the seven marker ideas. `PRIMARY` `parley consensus status [--review] --dir . --json <slug>` gave these baseline results. `PRIMARY` Five gave `ready/ready`, `protocol-generation-bias` gave `reserved/reserved`, and `meta-protocol-change-participants-optional` gave `partial` with no review status.
- `DERIVED` Test forged, changed, removed, duplicated, and cross-decision votes. Test legitimate current-member appends, a historical reservation, open and disposed vetoes, findings, and the quoted dispute. Cover design, deliberation review, and standard review. Verify both status and append before a write. Verify finalization refusal and byte preservation.
- `DERIVED` Run existing quota tests unchanged, including `internal/consensus/quota_test.go:54,87,120,138,171` and `internal/membership/revision_test.go:19,136,197`. Add `TestLiveDeckConsensusCorpusNoStatusErrors` beside the manual consensus tests. Report every failing path. Compare the nine malformed identities with the baseline. Leave the existing corpus test and the nine signed files intact. Reserve the full suite for CI (`00-prompt.md:70-77`).

**First idea after the approved CLI release**

1. `DERIVED` On `addons-ste100`, have claude-1 file the two retrospective relays under `parley-deck/inbox/`. Use `user-to-claude-1_addon-skills-ste100-alignment_membership-ruling.md` and `user-to-claude-1_addon-skills-ste100-alignment_cycle-5-branch-delete-ruling.md`. Use the actual filing date. Cite the earlier rulings at `fcc759a:organizer-notes.md:97-116` and `e4613b2:organizer-notes.md:41-51`. Cite the signed membership interpretation at `7231049:review/consensus-cycle-05.md:33-43`. Commit the relays before the history entry.
2. `DERIVED` File `membership-history.json` with `kickoff: 91e2f2d04331d19c1192fd7fe7f543153c1d9186`. Require replay to locate the sole transition at `4425038cf0c043badfc4ae3074241d0b30bc1a84`. `PRIMARY` `git rev-parse 4425038^1` returned `9543d02bd8e8622426a11f09e99b9209c823f2e5`. `DERIVED` Set `before` to `[codex-1, hermes-1]` and `after` to `[hermes-1, claude-1]`. Bind `prior_ruling` to the selected option and its text at `fcc759a:organizer-notes.md:99-107`. Bind claude-1's `completed-substitution` to both prompts, `7231049:IMPLEMENTATION.md:2-9,4303-4319`, and `7231049:review/consensus.md:24-35,129-135`.
3. `DERIVED` Bind the veto to the cycle 5 relay, the quotation in review round 06, and the closure in review round 07. Bind the lexical dispute to `round-01/codex-1.md:131` and `consensus.md:441`. Derive the design vote from the pre-change design blob `25a2a9a8caf60316c79c3805d72e1c53caea0eae` at lines 500-503. Preserve the prompt, `FINAL.md`, design, and review bytes from `7231049`. Add no retroactive signoff.
4. `DERIVED` Run `parley consensus status --dir . --json addon-skills-ste100-alignment`. Repeat with `--review`. Check `QuotaMembers` in the fixture. Require known `{codex-1, hermes-1, claude-1}` and current `[hermes-1, claude-1]`. Require `partial`, zero errors, and only claude-1 missing for design. Require `ready`, zero errors, and no missing signer for review. Run both corpus tests on the repaired branch. Require all design paths checked, zero read errors, and the same nine malformed identities. Keep PR 89 open until the approved CLI and skill release and verification (`00-prompt.md:47-54,70-77`).

**Agreed points**

- `DERIVED` Use one append-only manual record. Preserve quota behavior and the existing commands and protocol.
- `DERIVED` Derive membership from verified kickoff and transitions. Markers, round files, and `FINAL.md` cannot grant a seat.
- `DERIVED` Bind each change to the recipient's committed owner relay. Keep the selection separate from its interpretation.
- `DERIVED` Retain every captured obligation. Require independent evidence for a disposition.
- `DERIVED` Bind former votes to the decision and the filed block. Restrict new signoffs to current members.
- `DERIVED` Require `partial` for the first design and `ready` for its review. Keep `[hermes-1, claude-1]` and preserve signed bytes.
- `DERIVED` Keep the corpus limit of nine. Add the separate zero-error test.

**Open points**

- `DERIVED` Hermes-1 has yet to review the strict Git ancestry requirement, including the shallow-checkout and CI behavior.
- `DERIVED` Hermes-1 has yet to review the decision prefix check for a historical signoff.
