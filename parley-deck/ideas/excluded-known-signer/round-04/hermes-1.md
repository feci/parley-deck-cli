---
agent: hermes-1
idea: excluded-known-signer
round: 4
date: 2026-12-12
responding-to: [codex-1/consensus-draft-1-block]
---

## Position changes since round 3

`PRIMARY` I ran `parley protocol packet --dir . --phase 3 --track deliberation --idea excluded-known-signer` in this worktree.
`PRIMARY` The command returned `context_mode: full` with zero fallback reason.
`PRIMARY` Both `source_sha256` and `packet_sha256` equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`PRIMARY` `parley --version` returned `parley 1.57.0`.

`DERIVED` I split `codex-1`'s counter-proposal (`round-03-consensus-aborted-01.md:596`) into **13 numbered points**.
I checked every point against the source code, Git history, or temporary fixtures under `/tmp`.
I accept **12 of 13 points as written** and refine **1 point** (Point 7).

`DERIVED` My position changes from round 3 and consensus draft 1 in ten areas:

1. **Manual veto capture:** Drop the substring check at `internal/protocol/quota_retained.go:78` for manual history.
   Use a shared byte parser and `CanonicalStatus` to capture plain `Status: block` vetoes.
   Keep quota-only behavior unchanged.
2. **CLI reopen archives:** Accept original decision bytes plus the exact `## Reopen reason` suffix (`internal/consensus/consensus.go:506`).
   Exclude that suffix from the archived vote block.
3. **Shared signoff parser location:** Place the shared signoff byte parser below package `consensus` (in `internal/protocol`).
   Keep `parseDocument(path)` as a thin filesystem wrapper to avoid a Go import cycle.
4. **`completed-substitution` closing review:** Require an accepted closing review (`blocked: false`, zero agreed fixes, accepted signoffs by the successor and a different eligible reviewer).
   Reject blocked reviews such as `4425038:review/consensus.md` even if the record cites later execution evidence.
5. **Time-of-filing vote eligibility:** Check every signoff block against membership when that block first appeared on that decision.
   Apply this check on return, during absence, on second departure, and on zero-vote departures.
6. **Commit chronology for `T`, `relay`, and `P`:** Enforce `relay < T == P` for prospective changes.
   Enforce `T < relay < P` and `prior_ruling.commit <= T` for retrospective changes.
   Require `Passage.commit < P` for independent admission and disposition evidence, and derive prospective prompt bytes from `T`.
7. **Relay recipient rule:** Match `to:` to the declared `facilitator:` at the ruling commit.
   When the prompt omits `facilitator:`, match `to:` to a member of `current` at the ruling commit (Point 7 refinement).
8. **Full-history merge replay:** Compare both parents' complete prompt transition lists, including reversed changes.
   Preserve the longer compatible history, and reject divergent transitions with equal final rosters as `manual membership: invalid roster transition`.
9. **Pinned implementer for recorded standard and fast reviews:** Resolve the implementer from pinned `HEAD` `IMPLEMENTATION.md` and `FINAL.md` in existing source order.
   Reject live role edits that change required reviewers with `manual membership: prompt differs from recorded membership`.
   Use the full roster when the committed implementer is unresolved.
10. **Exact diagnostics, CLI verb, and acceptance commands:** Use `manual membership: invalid field <record>` for invalid JSON syntax or trailing bytes.
    Report the exact key for duplicate or unknown keys, and replace `parley consensus append` with `parley consensus signoff`.
    Add `--exit-code`, the nine-slug diff loop, `GOMAXPROCS=2 GOFLAGS=-p=2`, and the post-release `addons-ste100` integration step with dynamic path counts.

## Responses to others

### @codex-1 — counter-proposal on consensus draft 1

`PRIMARY` `round-03-consensus-aborted-01.md:594-596` holds `codex-1`'s `❌ BLOCK` signoff, notes, and 4,431-byte counter-proposal.
`DERIVED` The counter-proposal splits into **13 numbered points** across five groups, with zero requirements lost.

- **Total points:** 13
- **Accepted as written:** 12 (Points 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13)
- **Changed (refined with exact alternative):** 1 (Point 7)

---

#### Point 1 — Plain `Status: block` veto capture for manual history (Sections 6, 7, 10B)

- **Claim:** `internal/protocol/quota_retained.go:78` misses a valid plain `Status: block` signoff.
  For manual history, classify each active or archived signoff with the shared parser and `CanonicalStatus`.
  Capture every valid `BLOCK` from a departing member with the existing obligation ID formula and original block text.
  Preserve quota-only behavior, and test an archived plain `Status: block` veto against a signed replacement draft.
- **Verification (`PRIMARY`):**
  - `internal/protocol/quota_retained.go:78` reads `if strings.Contains(block, "❌") || strings.Contains(block, "Status: BLOCK")`.
  - `internal/consensus/consensus.go:528-534` (`CanonicalStatus`) lowercases the status value and maps `"block"` to `StatusBlock`.
  - In a temporary fixture under `/tmp/eks-r04-check.u97dOI`, I created `consensus.md` with `Status: block`, `Notes: Need fix.`, and `Counter-proposal: Change line 1.`.
  - `parley consensus status --dir "$TMPDIR_TEST" --json plain-block` returned `"triage": "blocked"`, `"status": "block"`, and zero errors.
  - Python confirmed `"❌" in block == False` and `"Status: BLOCK" in block == False`.
  - On `addons-ste100` (`9543d02:review/consensus-cycle-05-blocked.md:90-93`), the existing ID formula still gives `obligation-b25aae8e5cbe8a007e2ba9c9dc4505692813df2c29d445af45e403fd543ba0fb`.
- **Decision:** **Accept as written.**
- **Interaction:** Point 2 excludes `## Reopen reason` before block hashing and classification.
  Point 3 places the shared parser and `CanonicalStatus` below package `consensus` so `internal/protocol` can call them.
- **Size assessment:** Replaces a brittle substring check with existing parser logic.
  A case-insensitive regex would still diverge from `## Signoffs` boundaries (`consensus.go:588-600`) and parenthetical stripping (`consensus.go:525-527`).
  No smaller rule closes this veto bypass cleanly.

#### Point 2 — CLI reopen archive suffix handling (Sections 6, 7, 10B)

- **Claim:** For a CLI reopen archive, accept the original bytes followed by the `## Reopen reason` section from `internal/consensus/consensus.go:506`.
  Exclude that suffix from the archived vote.
- **Verification (`PRIMARY`):**
  - `internal/consensus/consensus.go:503-511` renames `consensus.md` to `<round>-consensus-aborted-NN.md`.
  - Line `506` appends `fmt.Sprintf("\n\n## Reopen reason\n\n%s\n", strings.TrimSpace(opts.Reason))`.
  - Running `parley consensus reopen --dir "$TMPDIR_TEST" --reason "Reopen test reason." plain-block` produced `round-01-consensus-aborted-01.md`.
  - Its tail after `Counter-proposal: Change line 1.` is `\n\n\n## Reopen reason\n\nReopen test reason.\n`.
  - Real deck archives at `protocol-generation-bias/round-03-consensus-aborted-01.md:245` and `excluded-known-signer/round-03-consensus-aborted-01.md:599` carry the same suffix.
  - Without suffix exclusion, `end := len(raw)` (`quota_retained.go:73`) pulls `## Reopen reason` into the last signoff block.
  - That changes both the block SHA-256 and the obligation ID, and breaks exact-byte archive checks.
- **Decision:** **Accept as written.**
- **Interaction:** Point 1 hashes pre-reopen block bytes for veto IDs.
  Point 3 stops the last signoff block before a trailing `\n## Reopen reason\n` heading and strips that suffix before archive byte comparison.
- **Size assessment:** Adds ~15 lines in one helper.
  No smaller rule works because `parley consensus reopen` appends this exact section on every CLI reopen.

#### Point 3 — Shared signoff byte parser below package `consensus` (Sections 4, 6, 9)

- **Claim:** Put the shared signoff byte parser below package `consensus`, and keep `parseDocument(path)` as its filesystem wrapper.
  The present parser reads a path, and `consensus` imports `protocol` (`internal/consensus/consensus.go:17,569-575`).
- **Verification (`PRIMARY`):**
  - `internal/consensus/consensus.go:17` imports `"parley-deck-cli/internal/protocol"`.
  - `internal/consensus/consensus.go:569-575` defines `func parseDocument(path string) (document, error)` around `os.ReadFile(path)`.
  - `grep -n 'parley-deck-cli/internal/' internal/protocol/*.go` shows `internal/protocol` imports only `internal/fsutil` and `internal/quota`.
  - Draft 1 (`round-03-consensus-aborted-01.md:201`) told `internal/protocol/manual_membership.go` to call `parseDocument`, which creates a Go import cycle.
- **Decision:** **Accept as written.**
  Place the byte-level signoff parser, `CanonicalStatus`, and reopen-suffix helper in `internal/protocol/signoff_parse.go`.
  Keep `consensus.parseDocument(path)` and `consensus.CanonicalStatus` as thin wrappers.
- **Interaction:** Enables Points 1, 2, 4, and 5 to parse committed Git blobs with the exact consensus signoff grammar.
- **Size assessment:** Zero new logic; it removes an import cycle and avoids parser duplication.

#### Point 4 — `completed-substitution` requires an accepted closing review (Sections 4, 10B, 12)

- **Claim:** For `completed-substitution`, require an accepted closing review with the successor and a different eligible reviewer.
  Reject the blocked review at `4425038` even if the record cites later execution evidence.
  Accept the closing review at `7231049` with its completed execution record.
- **Verification (`PRIMARY`):**
  - On `addons-ste100`, `4425038:review/consensus.md` has `outstanding_agreed_fixes: 2`, `hermes-1` (`✅ ACCEPT`), and `claude-1` (`❌ BLOCK`).
  - At `4425038`, `IMPLEMENTATION.md` has `status: fix-up-cycle-4` and `implementer: codex-1`.
  - At `7231049`, `IMPLEMENTATION.md` has `status: complete`, `review-status: complete`, `implementer: claude-1`, and `## Completion` (lines 4303-4319).
  - At `7231049`, `review/consensus.md` has `outstanding_agreed_fixes: 0`, `blocked: false`, and `✅ ACCEPT` signoffs by `hermes-1` (`:129-131`) and `claude-1` (`:133-135`).
  - Draft 1 (`round-03-consensus-aborted-01.md:200`) checked only signoff presence, so it would accept the blocked review at `4425038`.
- **Decision:** **Accept as written.**
  Require the cited closing review to have `blocked: false` (or absent `blocked: true`) and `outstanding_agreed_fixes: 0`.
  Require zero `BLOCK` signoffs and valid `ACCEPT` or `ACCEPT-WITH-RESERVATIONS` signoffs by the successor and a different eligible reviewer.
  Require a completed `IMPLEMENTATION.md` naming the successor as `implementer`.
  Reject blocked or non-closing reviews such as `4425038` with `manual membership: invalid admission for <agent>`.
- **Interaction:** Uses Point 3's byte parser and Point 6's strict `< P` evidence commit rule (`7231049 < P` on `addons-ste100`).
- **Size assessment:** Adds ~20 lines of frontmatter and signoff-status checks.
  No smaller rule rejects a blocked review paired with later execution text.

#### Point 5 — Check every vote against membership when the block first appeared (Sections 4, 6, 10B)

- **Claim:** Check each vote against membership when the block first appeared on that decision.
  A later admission cannot validate an earlier vote.
  Apply this check on return and when the departing member filed zero votes.
  Return `line N: unrecorded historical signoff for <agent>` and `malformed` for an ineligible vote.
  Test pre-admission votes, valid post-admission votes, votes during absence, and a second departure.
- **Verification (`PRIMARY`):**
  - `internal/consensus/consensus.go:675-676` checks only `!contains(known, signoff.Agent)` against the final `known` set.
  - `round-03-consensus-aborted-01.md:240-250` ran historical checks only when a former member had a `FiledVote` in a departure `parentTree`.
  - Three bypasses remained open under draft 1:
    1. **Pre-admission vote:** `outsider-1` signs before admission, then joins later and enters `current` and `known`.
    2. **Vote during absence:** `alpha-1` departs, signs while excluded, then returns and re-enters `current` and `known`.
    3. **Zero-vote departure:** `alpha-1` departs with zero votes in `parentTree`, then a forged `alpha-1` signoff lands later while `alpha-1` stays in `known`.
  - Draft 1 noted same-agent return and second departure as Blind Spot 5 (`round-03-consensus-aborted-01.md:551-552`).
- **Decision:** **Accept as written.**
  Walk the active decision path along the accepted idea lineage from `kickoff` to `HEAD`.
  For each signoff block in the active consensus file, find the first commit where that normalized block appeared on that decision.
  Treat an uncommitted block in the live file as appearing at `HEAD` under final `current`.
  Require the signer to belong to `current` at that first-appearance commit.
  Keep pre-change decision-prefix preservation across sequential departures and archived-replacement checks.
  Return `line N: unrecorded historical signoff for <agent>` and `malformed` for any ineligible or altered vote.
- **Interaction:** Uses Point 3's byte parser, Point 2's reopen suffix rule, and Point 8's accepted lineage replay.
- **Size assessment:** Adds ~40-60 lines and one path-scoped Git log for the active consensus file.
  No smaller rule closes pre-admission, absence-period, and zero-vote-departure forgeries, because final `known` cannot establish filing time.

#### Point 6 — Strict commit ordering for `T`, `relay`, `P`, and evidence; prospective prompt bytes (Sections 2-5, 10A)

- **Claim:** Initialize `current` and `known` from the ordered kickoff roster.
  Let `T` be the transition commit and `P` be the first publication commit of its entry.
  Require `relay < P`, `relay < T` with `T == P` for prospective changes, and `T < relay < P` with `prior_ruling.commit <= T` for retrospective changes.
  Reject `relay == T` with `manual membership: invalid owner authority`.
  Require independent admission and disposition evidence strictly before `P` (`round-03/codex-1.md:80`).
  Derive prospective transition prompt bytes from `T` without a `Passage` that references `P`.
  Test equal commits and late evidence.
- **Verification (`PRIMARY`):**
  - On `addons-ste100`, `git merge-base --is-ancestor fcc759a 4425038` and `e4613b2 4425038` both exited `0` (`fcc759a < 4425038 == T`).
  - `git merge-base --is-ancestor 4425038 7231049` exited `0` (`T < 7231049`).
  - With Commit 1 (relays) and Commit 2 (`membership-history.json`), `addons-ste100` satisfies `T < relay < P`, `prior_ruling.commit <= T`, and every evidence `Passage.commit < P`.
  - Draft 1 (`round-03-consensus-aborted-01.md:150-152`) left `relay == T` ambiguous and did not enforce `T == P` for prospective changes or `Passage.commit < P` for independent evidence.
  - On a prospective change (`T == P`), requiring a `Passage` for `T:00-prompt.md` would violate `Passage.commit < P`.
- **Decision:** **Accept as written.**
  Derive pre-change and post-change prompt bytes directly from `parentTree:00-prompt.md` and `T:00-prompt.md` for every transition.
  Enforce `relay < T` and `T == P` for prospective changes, and `T < relay < P` with `prior_ruling.commit <= T` for retrospective changes.
  Enforce `Passage.commit < P` for every `Passage` in `Admission.evidence` and `Disposition.evidence`.
  Reject `relay == T`, `relay == P`, or late evidence (`Passage.commit >= P`) with `manual membership: invalid owner authority` (for relays) or `manual membership: invalid admission for <agent>` / `manual membership: invalid disposition for <id>` (for late admission or disposition evidence).
- **Interaction:** Aligns with Point 4 (`7231049 < P`), Point 7 (ruling commit definition), and Section 12 (`addons-ste100` timeline).
- **Size assessment:** Tightens existing ancestry checks with zero new JSON fields or files.

#### Point 7 — Match relay recipient to the facilitator at the ruling (Sections 3, 5, 10A)

- **Claim:** Match the relay recipient to the facilitator at the ruling.
  Test a different recipient.
- **Verification (`PRIMARY`):**
  - On `addons-ste100`, `00-prompt.md` declares `facilitator: claude-1` at `91e2f2d`, `e4613b2`, `fcc759a`, `9543d02`, `4425038`, and `7231049`.
  - `internal/protocol/facilitator.go:52-62` (`FacilitatorRoleFromMeta`) parses `facilitator:` and returns `Declared: false` when omitted.
  - Across `parley-deck/ideas/*/00-prompt.md`, **12 of 110** prompts declare `facilitator:` and **98 of 110** omit `facilitator:`.
- **Decision:** **Change (refine the omitted-`facilitator:` case; mark `[CHECK FIRST — codex-1]`).**
  - Accept exact matching whenever `00-prompt.md` at the ruling commit declares `facilitator: <id>`:
    - For a prospective `Change` (`relay < T == P`), the ruling commit is `relay.commit`.
    - For a retrospective `Change` (`prior_ruling.commit <= T < relay < P`), the ruling commit is `prior_ruling.commit`.
    - For a veto `Disposition` (`kind == "owner-ruling"`), the ruling commit is `authority.commit` (or the earliest cited ruling commit if retrospective).
    - When `00-prompt.md` at that ruling commit declares `facilitator: <id>`, require relay filename `<agent>` and frontmatter `to:` to equal `<id>`.
  - **Refinement when `facilitator:` is absent at the ruling commit:** Require `<agent>` and `to:` to belong to `current` at the ruling commit.
    For a membership change, that means a member of `Change.before`.
    Refusing omitted `facilitator:` unconditionally would break the 98 of 110 deck prompts that do not declare that optional field.
  - Reject any wrong recipient with `manual membership: invalid owner authority`.
- **Interaction:** Uses Point 6's ruling commit distinction between prospective and retrospective changes.
- **Size assessment:** Adds ~15 lines using existing `FacilitatorRoleFromMeta`.
  It keeps full protection against an unauthorized relay author without making `facilitator:` mandatory on legacy-style prompts.

#### Point 8 — Merge comparison of both parents' full transition histories (Sections 4, 5, 10A)

- **Claim:** At a merge, compare both parents' transition histories, including changes later reversed.
  Require the merge to preserve the longer compatible history.
  Return `manual membership: invalid roster transition` for divergent transitions with equal final rosters.
  Keep `manual membership: history changed` for conflicting record prefixes.
  Test both outcomes and a second-parent integration.
- **Verification (`PRIMARY`):**
  - In a temporary Git repo under `/tmp/eks-r04-merge.XXXXXX`, I merged `branch-a` (`[a-1,b-1] -> [a-1,c-1] -> [a-1,b-1]`) into `branch-b` (`[a-1,b-1] -> [a-1,d-1] -> [a-1,b-1]`) at merge commit `e249888`.
  - Both parents had byte-identical final `00-prompt.md` (`[a-1, b-1]`).
  - Default `git log -- parley-deck/ideas/demo/00-prompt.md` dropped `branch-a` completely via history simplification (3 commits shown).
  - `git log --full-history -- parley-deck/ideas/demo/00-prompt.md` preserved all 5 commits (`ead6a2d`, `c643d70`, `4783cb9`, `272c27a`, `95b8a59`) and exposed the divergence.
- **Decision:** **Accept as written.**
  Walk the `00-prompt.md` DAG without default Git history simplification (`--full-history` or explicit parent replay).
  At each merge commit on the idea lineage:
  - If only one parent carries `00-prompt.md`, follow that parent (handles second-parent `--no-ff` merges like `d05158a`).
  - If both parents carry `00-prompt.md`, require one parent's transition list (including reversed changes) to be an exact ordered prefix of the other's.
  - Carry forward the longer compatible transition list.
  - Reject divergent transition lists, even with equal final rosters, with `manual membership: invalid roster transition`.
  - Apply the parallel prefix check to `membership-history.json`, returning `manual membership: history changed` on conflicting record prefixes.
- **Interaction:** Feeds the unique accepted lineage and commit-level `current` rosters into Point 5.
- **Size assessment:** Necessary correctness rule; default `git log -- <path>` hides reversed side-branch transitions.

#### Point 9 — Pinned implementer resolution for recorded standard and fast reviews (Sections 4, 8, 10B)

- **Claim:** For recorded standard and fast reviews, resolve the implementer from pinned `IMPLEMENTATION.md` and `FINAL.md` in existing source order.
  Reject a live role edit that changes required reviewers with `manual membership: prompt differs from recorded membership`.
  Use the full roster if the committed role is unresolved.
  Test a two-participant standard review with only the implementer's signoff where editing worktree `IMPLEMENTATION.md` alone leaves the review unable to close.
- **Verification (`PRIMARY`):**
  - `internal/consensus/consensus.go:161-169,855-890` calls `protocol.ResolveImplementerChain(ideaDir, protocol.LegacyImplementerCandidates(), participants)` on `standard` and `fast` reviews.
  - `internal/protocol/implementer.go:136-183` reads live disk `IMPLEMENTATION.md` (`implementer`), then live disk `FINAL.md` (`implementer`, `drafted-by`).
  - In `/tmp/eks-r04-std.rkiFra`, I set `track: standard`, `participants: [alpha-1, beta-1]`, `IMPLEMENTATION.md` `implementer: alpha-1`, and signed `review/consensus.md` only as `alpha-1`.
  - `parley consensus status --dir "$TMPDIR_STD" --review --json std-rev` returned `"triage": "partial"`, `"missing": ["beta-1"]`.
  - After changing ONLY worktree `IMPLEMENTATION.md` to `implementer: beta-1`, the same command returned `"triage": "ready"`, `"participants": ["alpha-1"]`, zero missing.
- **Decision:** **Accept as written.**
  For a recorded manual idea when `review == true` on `standard` or `fast` track:
  - Resolve the committed implementer from pinned `HEAD` regular blobs (`IMPLEMENTATION.md` `implementer`, then `FINAL.md` `implementer`/`drafted-by`, rejecting symlinks and duplicate authority keys) against final `current`.
  - Derive committed required reviewers (`current` minus committed implementer, or full `current` if unresolved or empty).
  - Derive live required reviewers from the working tree using the same order.
  - If live required reviewers differ from committed required reviewers, return `manual membership: prompt differs from recorded membership`.
  - Otherwise use the committed required reviewers.
- **Interaction:** Extends Step 8's live-vs-committed drift gate to `reviewConsensusVoters` without touching unrecorded or quota-only ideas.
- **Size assessment:** Adds ~35 lines reading at most two pinned `HEAD` blobs.
  No smaller rule stops the verified worktree `IMPLEMENTATION.md` self-approval bypass.

#### Point 10 — Exact JSON syntax/trailing-data and duplicate/unknown-key diagnostics (Section 8)

- **Claim:** For invalid JSON syntax or trailing data, use the literal `manual membership: invalid field <record>`.
  For a duplicate or unknown key, report the exact key.
- **Verification (`PRIMARY`):**
  - `round-03-consensus-aborted-01.md:296` wrote `manual membership: invalid field <field>` without defining `<field>` for syntax or trailing-byte errors.
  - `internal/quota/history.go:194-205` returns generic strings without the duplicate key name.
  - A raw JSON token walker already needed for exact lowercase keys naturally captures the exact duplicate, unknown, or wrong-case key name.
- **Decision:** **Accept as written.**
  - Malformed JSON syntax, non-object root, or trailing bytes -> literal `manual membership: invalid field <record>`.
  - Duplicate key, unknown key, case alias (e.g. `"Idea"`), or invalid/missing field value -> `manual membership: invalid field <exact-key>`.
- **Interaction:** Aligns Section 2 item 14, Section 8, and Section 10A test assertions.
- **Size assessment:** Zero added complexity; sharpens existing error strings.

#### Point 11 — Correct CLI verb `parley consensus signoff` (Section 1)

- **Claim:** Use `parley consensus signoff`, the verb at `internal/app/app.go:565`.
- **Verification (`PRIMARY`):**
  - `internal/app/app.go:565` dispatches `case "signoff": return runConsensusSignoff(...)`.
  - `parley consensus --help` outputs `usage: parley consensus status|draft|signoff|request-signoffs|finalize|reopen`.
  - Draft 1 (`round-03-consensus-aborted-01.md:60`) wrote `parley consensus append` by mistake.
- **Decision:** **Accept as written.**
- **Interaction:** Fixes a factual error in Section 1.
- **Size assessment:** One-word fix.

#### Point 12 — Pre-release vs. post-release AC-5 sequence, corpus count, and fixture boundary (Sections 10, 11, 12)

- **Claim:** AC-1 through AC-4 verify the implementation before release, and AC-5 verifies PR 89 after the approved release.
  Before AC-5, integrate the released source, both corpus tests, and the CI checkout change into `addons-ste100`, while keeping original idea commits.
  At `7231049`, only the old corpus test exists.
  Require AC-5.3 to show `PASS` for both named tests and count every design path in that checkout (90 distinct paths across both current trees).
  Keep the nine malformed identities and zero status errors, and use a self-contained Git fixture in pre-release CI.
- **Verification (`PRIMARY`):**
  - `git -C ../addons-ste100 ls-tree --name-only 7231049 -- internal/consensus/` lists 9 files and NO `manual_membership_test.go`.
  - At `24b0551` (this branch before reopen), `parley-deck/ideas/*/consensus.md` had **89** paths (`origin/main`'s 88 plus `excluded-known-signer/consensus.md`).
  - At `7231049` (`addons-ste100`), `parley-deck/ideas/*/consensus.md` had **89** paths (`origin/main`'s 88 plus `addon-skills-ste100-alignment/consensus.md`).
  - Their union has **90 distinct design paths**.
  - Draft 1's AC-5.3 (`round-03-consensus-aborted-01.md:417`) hardcoded `89` checked and lacked the merge-integration step before running the new test.
- **Decision:** **Accept as written.**
  Split AC-1 through AC-4 (pre-release, using a self-contained Git fixture for `addon-skills-ste100-alignment`) cleanly from AC-5 (post-release).
  Before AC-5, merge the released source, both corpus tests, and `.github/workflows/tests.yml` into `addons-ste100` while preserving commits `91e2f2d..7231049`.
  Require AC-5.3 to print `PASS` for both named corpus tests and sweep every design path dynamically (90 across the two current trees).
  Keep the exact 9 baseline malformed identities with zero status errors.
- **Interaction:** Fixes a broken post-release check and removes a contradiction between Sections 10B, 11, and 12.
- **Size assessment:** Zero production code; makes acceptance criteria executable and truthful.

#### Point 13 — `--exit-code` diffs, nine-slug AC-3 check, and bounded local Go flags (Section 11)

- **Claim:** Add `--exit-code` to AC-3 and AC-5.4 diffs.
  In AC-3, also run `git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"` for each of the nine slugs in section 10B.6.
  Apply `GOMAXPROCS=2` and `GOFLAGS=-p=2` to each local Go command in AC-1 and AC-2.
- **Verification (`PRIMARY`):**
  - `git diff --exit-code origin/main -- internal/consensus/consensus_gate_regression_test.go parley-deck/COOPERATION.md` exited `0`.
  - Running `git diff --exit-code origin/main -- "parley-deck/ideas/$slug/consensus.md"` across all nine baseline slugs exited `0` for all nine.
  - `sysctl vm.swapusage` reported `used = 7800.56M` out of `9216.00M`.
  - Without `--exit-code`, `git diff` returns `0` even on unexpected edits, and `go build`/`go vet` in AC-1 were unbounded without `GOMAXPROCS=2 GOFLAGS=-p=2`.
- **Decision:** **Accept as written.**
- **Interaction:** Makes AC-1, AC-2, AC-3, and AC-5.4 fail on non-zero exit and stay within host resource limits.
- **Size assessment:** Command flags only; zero production code.

---

### Design size and minimality review

`DERIVED` The owner selected the full design ("Plný návrh", `scope-ruling.md:15-17`).
I checked each of the 13 points for unnecessary growth:

- **Zero new CLI commands and zero new JSON fields:** The 6-type schema stays unchanged.
- **Nine points close verified bugs or bypasses:** Points 1 through 9 each fix a concrete reproduction or Go compiler constraint.
- **Four points fix spec precision:** Points 10, 11, 12, and 13 add zero production logic.
- **One refinement avoids scope growth (Point 7):** When `facilitator:` is absent, fallback to `current` keeps `facilitator:` optional on 98 of 110 prompts.
- **Updated estimate:** 8 production files (~500-750 lines, including `internal/protocol/signoff_parse.go`) and 2 test files (~320-500 lines).
  Every piece traces directly to a verified constraint.

## New concerns / questions

`DERIVED` One narrow edge case remains for `codex-1` to confirm on consensus draft 2:

- **Point 7 fallback when `facilitator:` is absent:** `PRIMARY` Only 12 of 110 live deck prompts declare `facilitator:`.
  Draft 2 matches relay `to:` to declared `facilitator:` at the ruling commit.
  When `facilitator:` is absent, draft 2 requires `to:` to belong to `current` at the ruling commit.
  This single refinement carries the `[CHECK FIRST — codex-1]` tag in draft 2.

`DERIVED` No other open question or contradiction remains.

## Current proposal

`DERIVED` My current proposal is consensus draft 2 (`parley-deck/ideas/excluded-known-signer/consensus.md`, `draft: 2`).
It adopts all 12 accepted points verbatim and the Point 7 refinement:

1. **Shared signoff parser (`internal/protocol/signoff_parse.go`):** Move byte-level signoff parsing, `CanonicalStatus`, and trailing `## Reopen reason` handling below package `consensus`.
   Keep `consensus.parseDocument(path)` and `consensus.CanonicalStatus` as thin wrappers.
2. **Manual veto capture and reopen archives:** Classify every active and archived signoff with the shared parser and `CanonicalStatus` to capture plain `Status: block` and `❌ BLOCK`.
   Exclude `## Reopen reason` (`consensus.go:506`) from both archive matching and the last signoff block, keep the existing ID formula, and preserve quota-only behavior.
3. **Commit chronology and relay recipient:** Initialize `current` and `known` from the ordered kickoff roster.
   Enforce `relay < T == P` for prospective changes and `T < relay < P` with `prior_ruling.commit <= T` for retrospective changes, and reject `relay == T`.
   Require `Passage.commit < P` for independent admission and disposition evidence, and derive transition prompt bytes directly from `parentTree` and `T`.
   Match relay `<agent>` and `to:` to declared `facilitator:` at the ruling commit.
   When `facilitator:` is absent, require `<agent>` and `to:` in `current` at the ruling commit.
4. **Strict `completed-substitution`:** Require an accepted closing review (`blocked: false`, `outstanding_agreed_fixes: 0`, zero `BLOCK` signoffs, accepted signoffs by successor and a different eligible reviewer) plus completed `IMPLEMENTATION.md`.
   Reject blocked reviews such as `4425038`.
5. **Time-of-filing vote eligibility:** Check every signoff block in the active consensus file against `current` when that block first appeared on that decision.
   Cover pre-admission votes, absence-period votes, second departures, and zero-vote departures alongside decision-prefix preservation and archived replacements.
6. **Full-history merge replay:** Compare both parents' full prompt transition lists including reversed changes without default Git history simplification.
   Preserve the longer compatible history, reject divergent transitions with equal final rosters (`manual membership: invalid roster transition`), and reject conflicting record prefixes (`manual membership: history changed`).
7. **Pinned implementer for recorded standard and fast reviews:** Resolve the implementer from pinned `HEAD` `IMPLEMENTATION.md` then `FINAL.md` in `LegacyImplementerCandidates()` order.
   Fall back to full `current` when unresolved, and reject live edits that change required reviewers (`manual membership: prompt differs from recorded membership`).
8. **Exact diagnostics, CLI verb, and ACs:** Use `manual membership: invalid field <record>` for JSON syntax or trailing bytes, exact key names for duplicate/unknown/wrong-case keys, and `parley consensus signoff`.
   Keep AC-1 through AC-4 pre-release (`GOMAXPROCS=2 GOFLAGS=-p=2`, `--exit-code`, nine-slug loop, self-contained Git fixture).
   Run AC-5 post-release after integrating released source, both corpus tests, and CI depth into `addons-ste100`.
   Count all design paths dynamically (90 across both current trees).
