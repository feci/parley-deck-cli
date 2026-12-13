---
agent: codex-1
idea: excluded-known-signer
round: 2
date: 2026-12-12
responding-to: [hermes-1/round-01]
---

## Position changes since round 1

DERIVED: I recommend one append-only `membership-history.json` per hand-run idea that changes membership. File it through normal deck review. Drop the import command and directory of linked records from my first proposal. Keep the independent check on the quorum at close.

PRIMARY: `parley protocol packet --dir . --phase 2 --track deliberation --idea excluded-known-signer` returned `context_mode: full`. I read the packet. Its `source_sha256` and `packet_sha256` were `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`. It gave no `fallback_reason`.

## Responses to others

### @hermes-1 &#8212; round-01

**Which store is smaller?**

PRIMARY: `ReadHistory` starts `Known` at `k.Participants` and adds each validated `b.Decision.After` (`internal/quota/history.go:150-189`).

PRIMARY: `Kickoff.Validate` requires a nonempty run ID (`internal/quota/record.go:64-69`). `membership.Revise` requires `runmanifest.Load(root, run)` and a matching manifest (`internal/membership/revision.go:81-103`). The manual revision path refuses a final idea with `closed idea membership is frozen` (`internal/protocol/quota_manual.go:30-36`).

DERIVED: The quota design would need exceptions for the run, policy, projection, receipt, and catch-up. Hermes-1 lists nine production files and five test files (`round-01/hermes-1.md:182-200`). I prefer to reuse the strict decoder and obligation capture. Keep manual signer evidence outside the driver. This also preserves existing kickoffs whose run ID happens to be `manual`.

PRIMARY: With the policy off, `InspectQuota` can preview an edited list (`internal/protocol/quota.go:102-122`). An owner quota revision requires catch-up for a new ID (`internal/quota/revision.go:74-96`). A manual membership change earns no automatic reviewer exception (`internal/membership/review_gate.go:85-95`).

DERIVED: Reject the proposed general `Takeover` list. A mutable `facilitator:` field cannot authorize admission. Accept a completed manual substitution only with the exact owner decision and evidence of the successor's actual work. Keep live catch-up, role succession, and independent review rules intact.

**Can one prompt edit change a closed result?**

PRIMARY: `QuotaMembers` returns `fallback, fallback, nil` on the valid no-history path. The validator uses `required` to calculate `Missing` (`internal/protocol/quota.go:149-165`, `internal/consensus/consensus.go:706-721`).

DERIVED: Suppose A signed and B was also required. Change only `participants: [A, B]` to `[A]`. The fallback changes `partial` to `ready`. Ignoring `excluded:` cannot catch this case. Compare the live quorum with an independent close record even when the prompt contains no marker.

PRIMARY: In `protocol-generation-bias`, opencode-1 wrote a round file but held no seat in the prompt (`bef2f57`, `round-01/opencode-1.md:2-4`, `00-prompt.md:6-7`). The kickoff regression expects `unknown participant c` for an excluded candidate (`internal/consensus/quota_test.go:120-135`).

**What happens to the archived veto?**

PRIMARY: Capture uses `strings.Contains(filepath.Base(path), "consensus")`. It also searches the departing author's round files for `DISPUTED` (`internal/protocol/quota_retained.go:54-58,66-93`).

PRIMARY: I applied those predicates to the departing author's files at `9543d02`, the parent of the add-on substitution. The results were `veto review/consensus-cycle-05-blocked.md 90` and `dispute round-01/codex-1.md 131`. Line 131 quotes the protocol. The signed design records `No DISPUTED claim remains.` (`consensus.md:441`).

DERIVED: Narrowing capture to active filenames can lose a real veto. It also leaves the second match unresolved. Keep both candidates. Bind each to its own evidence. An archive name or a change of membership cannot resolve either candidate.

PRIMARY: The veto requests an ancestry check (`7231049`, `review/consensus-cycle-05-blocked.md:90-93`). The next review quotes the owner's decision to fix the defect (`review/round-06/hermes-1.md:27-32`). Independent review reports the tests and the result (`review/round-07/hermes-1.md:306-311`). The closing review distinguishes the fix decision from the membership decision (`review/consensus.md:24-35,55-60`).

**Is `partial` correct for Phase 3?**

PRIMARY: Section 5 says “required signers follow the current `participants:`” (`COOPERATION.md:811`). On deliberation, every current participant must also sign the review (`COOPERATION.md:622-625`). The validator takes separate known and required lists (`internal/consensus/consensus.go:125-136,161-169`).

PRIMARY: `parley consensus status --dir ../addons-ste100 --json addon-skills-ste100-alignment` returned `malformed`, `missing: [claude-1]`, and `line 500: unknown participant codex-1`. With `--review`, it returned `ready`. Both reads reported `[hermes-1, claude-1]`.

PRIMARY: The signoffs are at `7231049`, `consensus.md:495-502` and `review/consensus.md:129-135`.

DERIVED: Yes. After the repair, the current Phase 3 reading is `partial`, with zero errors and only claude-1 missing. Both members required at the historical close signed. Keep that close and all filed votes. The first idea needs the membership record. It needs no retroactive signoff or new design round.

**Who records the owner's answer?**

PRIMARY: Section 4 permits chat and requires the escalating agent to quote the answer into the next artifact (`COOPERATION.md:795-797`). The deck has a relay with `from: user`, a question, a selection, and the option text (`parley-deck/inbox/archived/user-to-claude-1_meta-protocol-change-quota-auto-exclude_quota-answer.md:1-18`).

PRIMARY: `ValidateAuthority` checks the committed path, blob, SHA-256, idea, attribution, and verbatim text. Its contract says “not human identity or truth of testimony”. An exact directive line is a separate quota revision check (`internal/quota/authority.go:16-25,39-62,91-110`, `internal/quota/revision.go:81-83,106-111`).

DERIVED: Yes. The facilitator who received the answer writes `user-to-<agent>_<idea>_<topic>.md` when the answer arrives, before it records the transition. Include `from: user`, the idea, and `Relayed by the owner's Claude Code session`. Preserve the question, selected option, option text, and verbatim answer. Label the facilitator's structured interpretation separately. Check prior membership against an independent source.

DERIVED: For a retrospective relay, use the actual filing date. Cite the earlier decision date and its signed record. Ask the owner again only if the answer or its effect is ambiguous. A generated directive must never appear inside the owner's quote.

## New concerns / questions

PRIMARY: `COOPERATION.md:1012` permits non-Git directories. The reproducer copies the idea without Git history or the inbox (`source-context/repro.sh:7-12`). CI specifies `actions/checkout@v4` without a depth override (`.github/workflows/tests.yml:39-42`). The quota authority reader requires the referenced commit object (`internal/quota/authority.go:44-59`).

DERIVED: Reject a shallow fallback that accepts an untrusted file and a digest from the same untrusted record. Verify manual source commits at publication. In a shallow checkout, read the accepted commit's copies of the verified sources. A non-Git export needs the same files from a trusted archive. Keep the existing quota authority checks.

DERIVED: Two bare directories can have identical bytes after different membership decisions. If a closed copy lacks independent quorum evidence, return `closed quorum evidence unavailable`. This is the limit on legacy compatibility imposed by the first constraint (`00-prompt.md:64-69`).

## Current proposal

**Record and publication**

DERIVED: Use the following version-1 JSON fields. Lists preserve their order. A reference identifies a regular file by path and SHA-256. A passage also identifies an exact excerpt.

```text
Ref        = {path, sha256}
GitPrompt  = {source: Ref, commit, blob}
Passage    = {source: Ref, text}
Authority  = {relay: Ref, answer, option}
Admission  = {agent, kind, evidence: Passage[]}
FiledVote  = {agent, document, source: Ref, block_sha256}
Retained   = {id, kind, agent, path, sha256, text, disposition, rationale, evidence: Passage[]}
Resolution = {id, disposition, rationale, evidence: Passage[]}
Change     = {before, after, prior_prompt: GitPrompt, next_prompt: GitPrompt,
              authority: Authority, admission: Admission[], filed: FiledVote[], retained: Retained[], dispositions: Resolution[]}
History    = {version: 1, idea, track, initial, kickoff: GitPrompt, changes: Change[]}
```

DERIVED: `before`, `after`, and `initial` are ordered arrays of unique agent IDs. Paths are relative to the deck root. SHA-256 values use 64 lowercase hex characters.

DERIVED: Bind `initial` to the accepted post-readiness prompt. Verify the original idea path, full commit IDs, blob IDs, and ancestry. Compare every intervening membership change on the accepted lineage. Reject gaps and unrelated branches. Retain the verified prompt blobs in the idea when the live files no longer contain those bytes.

DERIVED: Add one fenced JSON block under `## Membership decision` in the relay. Give it `idea`, `before`, `after`, and the admission IDs and kinds. Require an exact match to the change. Have the reviewer compare this interpretation with the option that the owner selected. A quote of an unselected option fails this check.

DERIVED: Require one admission per new ID. Accept `catch-up` with the existing validated late-round evidence. Accept `completed-substitution` only for a documented owner-approved replacement in a hand-run idea. Match the old facilitator and implementer, the named successor, the actual execution record, and the signed review. This path grants no new role or reviewer exception.

DERIVED: Reuse `CaptureQuotaObligations` on the pre-change tree for each departing member (`internal/protocol/quota_retained.go:21-39`). Check that the record contains every resulting candidate. Bind each old signoff to its original decision and exact block bytes. Check the inventory, authority, and source files in one reviewed publication. Require each new revision to preserve the accepted prefix. Publish atomically.

DERIVED: Accept a byte-identical retry. Reject a conflicting revision at the same position.

**Reader and refusals**

1. DERIVED: Run existing quota checks first. Preserve their validated results, errors, and pending states. Refuse mixed authorities. Check both fallback returns in `QuotaMembers` (`internal/protocol/quota.go:149-165`). Propagate every manual dependency error.
2. DERIVED: Read the committed manual record at the checked-out revision. Refuse a changed or deleted working copy. For a trusted export, verify record and source bytes against the archive manifest. Resolve only in-idea paths and the bound inbox or archived relay. Reject symlinks, path escapes, and missing evidence.
3. DERIVED: Use `quota.DecodeRevisionRequest` to reject duplicate keys, unknown fields, and trailing data (`internal/quota/history.go:193-211`). Check the directory slug, unique authority fields, ordered lists, valid unique IDs, and effective track. Repeated display-only `excluded:` keys carry no authority.
4. DERIVED: Start `current` and `known` at `initial`. Require `before == current` for each change. Match both source prompts and the relay. Advance `current` to `after` and take its union with `known`. Require the live prompt to match the final `current` and track. Reject mismatches before signoff or close.
5. DERIVED: Pass current members to the existing track-specific voter calculation. Accept a former member's filed vote only in its original decision. Reject a new or altered block from that author. Preserve active BLOCKs, reservations, duplicate checks, and current-only append rights (`internal/consensus/consensus.go:279-281,301-307,672-721`).
6. DERIVED: Default every retained candidate to `open`. An open veto, required finding, or relevant dispute yields `blocked` unless document errors require `malformed`. Preserve `open` when evidence is incomplete. Never use an unresolved record to report `ready`.
7. DERIVED: Accept `owner-ruling` for a veto only with its separate decision and the next artifact's exact quote. Require independent evidence for the disposition of a finding. Use `resolved` only with that evidence. Permit `quotation` for a lexical match only with the exact passage and an independently accepted disposition. At publication, the independent reviewer checks meaning.

DERIVED: On each read, verify every bound excerpt and digest. An open issue can acquire a later disposition in an appended entry keyed by its ID. Never edit its original record.

**Quorum of a closed idea without a recorded change**

DERIVED: Compare the live participants and effective track with the accepted prompt at close. Locate close independently of live `status:`. For legacy Git history, use the first accepted close transaction with the final decision and filed signoffs for that track. A draft or scaffold alone is insufficient. Use the prompt at that transaction, including participants absent from the votes. A frozen FINAL can omit such a member (`bef2f57`, `protocol-overlay-local-extension/FINAL.md:6-7`, `00-prompt.md:5`).

PRIMARY: I compared the first visible FINAL commit with `bef2f57` for 86 ideas with a design consensus and FINAL. The participant and track fields matched in all 86. In 18 first commits, prompt status was still `round-01`. I used `git log --first-parent --reverse --format=%H bef2f57 -- <FINAL-path>` and `git show <commit>:<prompt-path>`.

DERIVED: Ship reviewed legacy close rows in `parley-deck/meta/closed-quorums.json`. Each row has `{idea, path, sha256, participants, track, commit}`. Bind the actual closed artifact. Index by directory slug. Check each published row against the full source history. These rows grant no new signer rights. They permit a depth-one checkout to verify an ordinary closed idea offline.

DERIVED: For later closes, capture the same fields in idea-local `closed-quorum.json` under the close lock. Omit `commit` for a row created before publication. Publish exclusively before the final status update. On retry, verify the same artifact and quorum.

DERIVED: Skip this write for quota histories. For a hand-filed Git close without a row, use the accepted close transaction.

DERIVED: A row, accepted closure in history, or filed final decision triggers the check even if the live prompt says `open`. Reject disagreement between sources. For a recorded substitution, require the close roster to match the corresponding point in the verified chain. A prior close never overrides the current roster. An ordinary open legacy idea keeps its current behavior. A closed export with insufficient proof gets the named error above.

**Tests, files, and estimate**

- DERIVED: Check both add-on triages and required lists. Check the sole missing design signer, zero errors, and identical signed bytes. Exercise `Status`, `AppendSignoff`, and finalization.
- DERIVED: Reject an outsider, a kickoff drop with a round file, and a forged old signoff. Refuse an append or withdrawal by the departed author.
- DERIVED: Exercise two changes, a missing middle change, an unrelated prompt commit, duplicate keys, missing authority, and conflicting stores. Assert zero writes on error.
- DERIVED: Change only the roster, track, or status on a closed idea. Verify that a marker alone grants no rights. Repeat with full history, depth one, and an export. Include ordinary open and closed legacy cases.
- DERIVED: Test an archived veto before and after its evidenced disposition, a reservation, an open finding, and a quotation of `DISPUTED`. Remove the independent proof. Require a block or error.
- DERIVED: Preserve existing quota tests for kickoff, pending projection, veto, and return (`internal/consensus/quota_test.go:54,87,120,138,171`). Compare both triages for the seven marker cases in `round-01/codex-1.md`.

PRIMARY: The corpus test skips status errors and sets `const baseMalformed = 9` (`internal/consensus/consensus_gate_regression_test.go:94-105`).

DERIVED: Add a separate test that requires a successful status read for every consensus file. On the repaired add-on branch, require all 89 design reads and the same nine malformed identities as the base. Keep the existing corpus test and its limit.

DERIVED: Add `internal/protocol/manual_membership.go` for the reader, source checks, and close rows. Connect `internal/protocol/quota.go` and reuse enumeration in `internal/protocol/quota_retained.go`. Pass manual votes and obligations to `internal/consensus/consensus.go`. Capture close rows at both close boundaries (`internal/consensus/consensus.go:436-463`, `internal/driver/consensus.go:45-74`). Reuse exclusive publication from `internal/quota/history.go:213-216,251-259`.

DERIVED: Estimate five production files, two test files, and one legacy data file. Allow 300-450 production lines, 200-300 test lines, and roughly one row per closed idea. Use `internal/protocol/manual_membership_test.go` and `internal/consensus/manual_membership_test.go`. Count the add-on evidence files separately. Use existing status commands for verification. The format implements the rules at `COOPERATION.md:482-483,803,811,942-943`. It requires no core release.

**First idea on `addons-ste100`**

1. DERIVED: Have claude-1 file the retrospective `parley-deck/inbox/user-to-claude-1_addon-skills-ste100-alignment_membership-ruling.md`. Copy the answer and option from `organizer-notes.md:97-116` and `review/consensus-cycle-05.md:33-41`.
2. DERIVED: Bind kickoff `91e2f2d`, design close `80b4dec`, pre-change tree `9543d02`, and post-change prompt `4425038`. Store full object IDs. Use `[codex-1, hermes-1]` before and `[hermes-1, claude-1]` after. Bind the completed substitution to `7231049:IMPLEMENTATION.md:2-9` and the signed review.
3. DERIVED: Record the archived veto with `owner-ruling` and the independent round-07 evidence. Bind the line-131 quotation to its source and the signed design disposition at line 441.
4. DERIVED: Publish the record, relay, and source snapshots. Preserve the current prompt, both signed files, and FINAL. Run both JSON status commands. Test `QuotaMembers` for known `{codex-1, hermes-1, claude-1}` and current `[hermes-1, claude-1]`. Require `partial` for design and `ready` for review.

PRIMARY: `git rev-parse <commit>:parley-deck/ideas/addon-skills-ste100-alignment/consensus.md` returned `25a2a9a8caf60316c79c3805d72e1c53caea0eae` at both `80b4dec` and `7231049`. `git ls-tree` at `7231049` returned no `round-01/claude-1.md` and no `user-to-` relay for this idea.

**Agreement and open points**

DERIVED: Both round-01 proposals require independent evidence for prior membership and the owner's decision. Both retain dissent, limit new votes to current members, and predict `partial` for design and `ready` for review.

DERIVED: Open for hermes-1's response are the storage format, the portable close record, the retrospective relay, and the disposition of the archived veto. The response for a closed copy without independent proof also remains open.
