---
agent: hermes-1
idea: excluded-known-signer
review-round: 2
date: 2026-12-13
reviewed-commit: de8a789e45bd5fe3369138a1ffa72f2679a461d3
---

## Summary

`PRIMARY` All 12 agreed fixes from `review/consensus.md` (cycle 1) are fixed in `de8a789e45bd5fe3369138a1ffa72f2679a461d3` (code commit `dacfdbe2ce34707a5744c685cb7c3cfaa55ba7e9`, zero code diff between `dacfdbe` and `de8a789`).
`PRIMARY` Every fix-up regression test fails without its fix under `go test -overlay` and passes on `HEAD`.
`PRIMARY` Status sweep targets for F-02 pass with large margin: `3` Git subprocesses in `0.132 s` to `0.285 s` (human) and `0.121 s` to `0.127 s` (`--json`) on the zero-record deck, and `13` Git subprocesses in `0.324 s` to `0.384 s` (human) and `0.329 s` to `0.364 s` (`--json`) on the one-record `addon-skills-ste100-alignment` backfill.
`DERIVED` This review finds `1` new `CRITICAL` defect (**F-12**) introduced by the F-02 `diff-tree` loader in `internal/protocol/manual_membership.go:468-525`: when a commit replaces a directory with a regular file or symlink at the same path, `git diff-tree -r -t --raw` emits the addition (`A`) before the deletion (`D`), so `changes[commit][p]` lets `D` (`000000`) overwrite `A` and erases the new file from `c.entries` across all later commits.
`PRIMARY` In an isolated reproduction against `/tmp/parley-eks`, replacing `consensus.md/` and `review/round-01/c.md/` directories with regular files containing a departing participant's `❌ BLOCK` veto and `### [CRITICAL]` finding caused `parley consensus status` to return `triage: "ready"` with zero errors and zero `retained_obligations`.
`DERIVED` Verdict: **Request changes.** `1` `CRITICAL`, `0` `MAJOR`, `0` `MINOR`, `0` `NIT`.

## Refutation attempts

`PRIMARY` Host checks before tests stayed under host limits (`18` load, `8 GB` swap):
- Before corpus tests: `uptime` `7.31 6.29 6.45`, `sysctl vm.swapusage` `total = 6144.00M  used = 5191.00M  free = 953.00M`.
- Before overlay tests: `uptime` `7.56 6.55 6.53` and `6.27 6.41 6.48`, swap `used = 5191.00M`.
- Before package suites: `uptime` `5.16 6.15 6.39` and `7.72 6.88 6.63`, swap `used = 5191.00M`.
`PRIMARY` All Go commands ran serially with `GOCACHE="$PWD/.gocache"`, `GOMAXPROCS=2`, and `GOFLAGS=-p=2`.
`PRIMARY` `parley protocol packet --dir . --phase 6 --track deliberation --idea excluded-known-signer` returned `context_mode: full` with `source_sha256` and `packet_sha256` equal to `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`PRIMARY` `go version -m /tmp/parley-eks` reported module version `v1.57.1-0.20261213013219-dacfdbe2ce34`; `git diff dacfdbe..HEAD -- . ':(exclude)parley-deck/'` returned empty output.

### 1. Verification of the 12 agreed fixes from cycle 1

| Fix | State | Evidence (`PRIMARY`) |
| --- | --- | --- |
| **F-01** Capture obligations on every applicable merge edge | **Fixed** | `internal/protocol/manual_membership.go:2015-2020` compares every parent roster with the child roster (`p.prompt != nil && !slices.Equal(p.roster, c.roster)`) instead of gating capture on `boundaries[c]`. Repeated round-01 reproduction against `/tmp/parley-eks` (merging `side` into `main-drop`): exit `0`, `triage: "blocked"`, `errors: null`, `retained_obligations` contains both `obligation-d7c20f0e196edc0532e8ed633d4ccda76757a94062bbaa87478e6afaf95b532d: veto from consensus-cycle-01.md` and `obligation-b6ddde9b92366dfc7a1cf38ab5c8ad395f153c7c8da4530ce557b13b0ab2b4fd: finding from review/round-01/c.md`. `TestManualMergeRetainsParentObligations` tests both parent orders (`departure first`, `review first`). |
| **F-02** Discover records once per status sweep | **Fixed** | `internal/protocol/workspace.go:341-523`, `internal/consensus/consensus.go:94-109,607-613`, `internal/app/app.go:752-816,1630-1674`, `internal/runstate/runstate.go:119-396`, `internal/runplan/runplan.go:35,129-149`, and `internal/protocol/manual_membership.go:380-525` pass one workspace read into consensus, run state, and run planning, combine Git probes, and remove the binary tree decoder. Independent measurements in section 3 below meet every target (`3` Git calls, `< 1.0 s` with `0` records; `< 1.5 s` with `1` record). The new `loadEntries` implementation introduces **F-12 [CRITICAL]** on directory-to-file replacement. |
| **F-03** Validate all bytes appended to a protected decision | **Fixed** | `internal/protocol/signoff_parse.go:123-160` adds `signoffFields`, validating every appended non-blank line against headers and non-duplicate `Status`, `Notes`, and `Counter-proposal` fields. Repeated round-01 reproduction against `/tmp/parley-eks`: appending `\n## Secret Addendum\nActually reverse everything!\n` or prose inside a signoff block both returned `triage: "malformed"` with `errors: ["line 7: unrecorded historical signoff for c"]`. `TestManualProtectedSuffixFields` and `TestManualProtectedSuffixRefusesAppend` cover active and archived decisions and unchanged file bytes after refusal. |
| **F-04** Accept separator whitespace after a protected vote | **Fixed** | `internal/protocol/signoff_parse.go:116-122` checks the line boundary and accepts `strings.Trim(added, " \t\n") == ""` after CRLF normalization while preserving the exact CLI reopen delimiter check. Repeated round-01 reproduction against `/tmp/parley-eks`: appending `\n` after `c`'s protected vote returned exit `0`, `triage: "partial"`, `errors: null`, `signoffs: 1`. `TestManualProtectedSeparator` and `TestManualBlankLineAfterVote` cover spaces, tabs, LF, CRLF, missing final newline, vertical tab refusal, and CLI archive refusal without a reason. |
| **F-05** Report syntax errors on the requested decision and identify the affected historical vote | **Fixed** | `internal/protocol/manual_membership.go:1835-1900,2343-2363` separates active-decision current-vote syntax checks (`checkStatus` is `false` for active consensus files) from protected-vote prefix checks, loops over every protected vote in `old.votes`, and restricts `m.Errors` syntax checks to historical documents or protected votes. Repeated round-01 reproduction against `/tmp/parley-eks`: `Status: bogus` in `consensus.md` with absent `review/consensus.md` returned `triage: "malformed"`, `errors: ["line 10: unknown signoff status \"bogus\""]` on design and exit `1` (`file does not exist`) on `--review`; `Status: bogus` in `review/consensus.md` with valid `consensus.md` returned `triage: "ready"` (`errors: null`) on design and `triage: "malformed"`, `errors: ["line 7: unknown signoff status \"bogus\""]` on `--review`. `TestManualSecondProtectedVote` checks both removal (`missing historical signoff for d`) and edit (`line N: unrecorded historical signoff for d`) of the second protected voter. |
| **F-06** Give mutations the same membership error as status | **Fixed** | `internal/protocol/manual_membership.go:2386-2399` adds `InspectMutationQuota`, used by `membership.RecordManual` (`internal/membership/revision.go:20,39`), `membership.ProjectionLock` (`internal/membership/lock.go:90`), and `consensus.FinalizeContext` (`internal/consensus/consensus.go:426`). Repeated round-01 reproduction against `/tmp/parley-eks`: with `00-prompt.md` removed, `status`, `signoff`, `finalize`, `draft`, and `reopen` all exited `1` with `manual membership: prompt differs from recorded membership`; with the idea directory removed, all five exited `1` with `manual membership: history changed`. `TestManualMutationWithMissingSource` checks identical trees after every refusal; `TestManualMixedStoreBeforeMutation` and quota suites pass. |
| **F-07** Preserve eligible votes when their author returns | **Fixed** | `internal/protocol/manual_membership.go:1700-1707,2296-2299,2355-2361` removes `lastAdmission` and admission-period duplicate grouping; `Effective` skips only `m.disposed[filed.origin]`. Repeated CLI reproduction against `/tmp/parley-eks`: after `c` signed `✅ ACCEPT`, left, and returned with valid catch-up evidence, `consensus status` returned exit `0`, `triage: "ready"`, `missing: null`, `signoffs: 3`; a second `consensus signoff` by `c` exited `1` with `participant c already signed` and left `consensus.md` byte-identical. `TestManualApprovalAfterReturn` checks both `accept` (`ready`) and `reserve` (`reserved`); `TestManualVetoOccurrenceAndReturn` keeps the disposed-veto control. |
| **F-08** Preserve the duplicate key in the committed implementer error | **Fixed** | `internal/protocol/manual_membership.go:1392-1398` returns `e` directly from `manualMeta` when `live == ""` and returns `manualDrift` only for live working-tree files. Repeated round-01 reproduction against `/tmp/parley-eks`: committed `IMPLEMENTATION.md` with two `implementer:` lines returned exit `1` with `manual membership: invalid field implementer`. `TestManualDuplicateReviewerRole` checks `implementer` and `drafted-by` in both `IMPLEMENTATION.md` and `FINAL.md` for live drift and committed errors. |
| **F-09** Exclude verified CLI reopen reasons from vote capture | **Fixed** | `internal/protocol/manual_membership.go:1852,1906-1914,1922-1924,2009-2013` verifies CLI archives at first appearance from pre-kickoff and unsigned active predecessors, keeps only verified decision bytes, and flags unprovable CLI archives that contain votes as `malformed` at the first vote at or after the marker line. Repeated round-01 reproductions against `/tmp/parley-eks`: a verified pre-kickoff CLI archive with a `BLOCK` inside `## Reopen reason` returned `triage: "ready"`, zero errors, and zero retained obligations; an unprovable kickoff archive with no predecessor returned `triage: "malformed"` with `line 11: unrecorded historical signoff for c` (fail closed). `TestManualReopenReasonAtFirstAppearance` covers `unsigned`, `before kickoff`, `unknown source`, and `signed veto` (with literal `## Reopen reason` inside signed text). |
| **F-10** Recognize explicit clean sections in a strict closing review | **Fixed** | `internal/protocol/manual_membership.go:1574,2041-2073` adds `strictReviewHasFinding`, accepting `### [<SEV>] None` / `None.` with an empty body or matching `No <sev> findings[.]` statement, and bare `<title>` template placeholders without substantive content, while keeping real findings, empty titles, and contradictory text blocking. `internal/protocol/quota_retained.go` stays unchanged. `TestManualCompletedSubstitution` covers `strict complete` (all four severities), `strict empty placeholder`, `strict detailed placeholder`, `strict contradictory`, `strict empty title`, and `strict unresolved`. |
| **F-11** Test the closing review bytes at execution | **Fixed** | `internal/consensus/manual_membership_test.go:147,309-311,367` adds `TestManualCompletedSubstitution/review_changed_before_E`, which leaves closing review `R` valid, changes only prose in `review/consensus.md` at `E`, and asserts `manual membership: invalid admission for claude-1`. Verified with overlay mutation below. |
| **Size item 2** Remove the free-text permanent-departure rule | **Fixed** | `internal/protocol/manual_membership.go:1195-1197,1245-1280` and `internal/quota/history.go:170-197` remove `permanentDeparture`, export `quota.ReplayHistory`, and check every prior ancestor quota store with `h.Dropped(id)` (failing closed on invalid or incomplete history). `TestManualEligibilityAcrossReturn/other_dropout` confirms that prose mentioning another agent's `participant-failure-v1` no longer blocks an authorized return; `TestManualReturnAfterQuotaHistory` covers `kickoff`, `downgrade`, `incomplete`, `unrelated identity`, and `missing authority`. |

### 2. Overlay regression checks (confirming each fix-up test fails without its fix)

`PRIMARY` Ran `18` targeted `go test -overlay` runs in temporary directories under `/tmp` (zero edits to the worktree; all temporary directories removed):

| Fix | Mutation in overlay | Regression test targeted | Exit | Observed failure |
| --- | --- | --- | --- | --- |
| F-01 | Gate `capture` on `t.at == c && slices.Equal(p.changes, t.before.changes)` | `TestManualMergeRetainsParentObligations` | `1` | `departure_first`: `status: ready ... want blocked` |
| F-02 | Revert `app.go`, `trajectory_verify.go`, `runstate.go`, `runplan.go` to `e40bb0b` | `TestStatusDiscoversRecordsOnce` | `1` | `status [] started 27 Git processes, want at most 3`; `status [--json] started 21 Git processes` |
| F-02 | Duplicate `ls-files` probe in `manualRecords` | `TestManualWorkspaceRefresh` | `1` | `workspace index reads = 2` |
| F-02 | Disable `indexedQuota[r.slug]` check in `loadTrees` | `TestManualStatusDiscovery` | `1` | `index_mixed`: accepted recorded idea with empty `QuotaPending` |
| F-03 | Replace `signoffFields(extra)` with first-line header check | `TestManualProtectedSuffixFields` | `1` | `consensus.md` and archive `## Addendum` returned `valid=true` |
| F-03 | Replace `signoffFields(extra)` with first-line header check | `TestManualProtectedSuffixRefusesAppend` | `1` | `consensus.md/##_Addendum`: `status: partial ... want malformed` |
| F-04 | Remove `if extra == ""` separator branch in `appendedDecision` | `TestManualProtectedSeparator` | `1` | `end "\n" suffix "\n": valid=false`; `end "\n" suffix " \t": valid=false` |
| F-04 | Remove `if extra == ""` separator branch in `appendedDecision` | `TestManualBlankLineAfterVote` | `1` | `status: malformed [line 8: unrecorded historical signoff for codex-1] ... want blocked` |
| F-05 | Remove `(historical \|\| v.protected)` guard on syntax errors in `readRecordedMembership` | `TestManualSyntaxOnRequestedDecision` | `1` | `false_false`: added `line 11: unrecorded historical signoff for hermes-1` |
| F-05 | Restore single `first` protected-vote check in `advanceDocuments` | `TestManualSecondProtectedVote` | `1` | Reported `codex-1` instead of `missing historical signoff for d` and `line 11: ... d` |
| F-06 | Route `InspectMutationQuota` straight to `InspectQuota` | `TestManualMutationWithMissingSource` | `1` | `00-prompt.md`: `draft: open .../00-prompt.md: no such file or directory` |
| F-07 | Skip `filed.protected` votes in `Effective` | `TestManualApprovalAfterReturn` | `1` | `accept`: `status: partial ... missing=[codex-1] ... want ready` |
| F-08 | Return `manualDrift` for all `manualMeta` errors in `implementer` | `TestManualDuplicateReviewerRole` | `1` | `IMPLEMENTATION.md/implementer`: `manual membership: prompt differs from recorded membership` |
| F-09 | Disable zero-vote CLI archive matching and unprovable archive check | `TestManualReopenReasonAtFirstAppearance` | `1` | `unsigned`: `status: blocked` with spurious veto from `round-01-consensus-aborted-01.md` |
| F-10 | Replace `strictReviewHasFinding(raw)` with `retainedFinding.MatchString(raw)` | `TestManualCompletedSubstitution/strict_*` | `1` | `strict_complete`: `manual membership: invalid admission for claude-1; want partial` |
| F-11 | Disable `pinned != reviewRaw` in `admission` | `TestManualCompletedSubstitution/review_changed_before_E` | `1` | `accepted invalid evidence` |
| Item 2 | Disable `checkPriorDropout` call in `changes` | `TestManualReturnAfterQuotaHistory` | `1` | `kickoff`: `accepted return` |
| Item 2 | Restore English `participant-failure` regex match in `changes` | `TestManualEligibilityAcrossReturn/other_dropout` | `1` | `manual membership: invalid admission for codex-1; want partial` |

### 3. F-02 performance measurements and triage parity

`PRIMARY` Measured fresh CLI processes with `GIT_TRACE2_EVENT` (counting `"event":"start"`) on two decks:
1. This worktree (`111` idea directories, `0` `membership-history.json` files), comparing installed `parley 1.57.0` with `/tmp/parley-eks` (`dacfdbe`).
2. An isolated temporary clone of `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100` at `7231049e6ce59f43075d3ef546450b41a925bd19` with the two section 12 backfill commits applied (`110` idea directories, `1` recorded idea, `1,236` commits), comparing a temporary build of `e40bb0b` (pre-optimization) with `/tmp/parley-eks`.

| Deck | Format | Baseline (`1.57.0` / `e40bb0b`), time / Git calls | Branch `/tmp/parley-eks`, 3 serial runs (time / Git calls) | Target | Pass |
| --- | --- | --- | --- | --- | --- |
| 0 records (`111` ideas) | human | `1.57.0`: `0.710 s / 0`, `0.630 s / 0`, `0.606 s / 0` | `0.285 s / 3`, `0.133 s / 3`, `0.132 s / 3` | `<= 3` calls, `< 1.0 s` | Yes |
| 0 records (`111` ideas) | `--json` | `1.57.0`: `0.078 s / 0`, `0.078 s / 0`, `0.079 s / 0` | `0.121 s / 3`, `0.127 s / 3`, `0.123 s / 3` | `<= 3` calls, `< 1.0 s` | Yes |
| 1 record (`110` ideas, `1,236` commits) | human | `e40bb0b`: `57.393 s / 2,749` | `0.384 s / 13`, `0.324 s / 13`, `0.383 s / 13` | `< 1.5 s` | Yes |
| 1 record (`110` ideas, `1,236` commits) | `--json` | `e40bb0b`: `6.487 s / 311` | `0.348 s / 13`, `0.364 s / 13`, `0.329 s / 13` | `< 1.5 s` | Yes |

- `PRIMARY` Zero-record Git commands (`3`): `rev-parse --git-dir --verify HEAD^{commit}`, `ls-files -z`, and `log --full-history`.
- `PRIMARY` One-record Git commands (`13`): the `3` discovery calls, `4` repo/replay calls (`rev-parse`, `rev-list`, `diff-tree`, `cat-file --batch`), and `6` `quota.ValidateAuthority` calls (`cat-file -t`, `rev-parse --verify`, `show` for each of the two relays).
- `PRIMARY` Zero-record parity (`1.57.0` vs. `/tmp/parley-eks`): `--json` output is byte-identical after masking `last_event_age`; human output differs only in the `4` elapsed-age counters (`last event ... ago`) across all `111` idea lines and all run lines.
- `PRIMARY` One-record parity (`e40bb0b` vs. `/tmp/parley-eks`): all `110` idea status/triage lines match identically, full human output matches after masking elapsed ages, and full `--json` output matches after masking `last_event_age`.
- `PRIMARY` Backfilled single-idea checks on `/tmp/parley-eks`: design `consensus status` returned exit `0`, `triage: "partial"`, `participants: ["hermes-1", "claude-1"]`, `missing: ["claude-1"]`, `errors: null`, `retained_obligations: null`; `--review` returned exit `0`, `triage: "ready"`, `participants: ["hermes-1", "claude-1"]`, `missing: null`, `errors: null`, `retained_obligations: null`.

### 4. New-code audit and adversarial probes

- `PRIMARY` **Directory-to-file replacement in `loadEntries` (`internal/protocol/manual_membership.go:468-525`):** Tested `git diff-tree --stdin --root -r -t --raw --no-abbrev --no-renames -z` on directory-to-file and directory-to-symlink transitions. Git emits the added file/symlink entry (`:000000 100644 ... A`) BEFORE the deleted directory entry (`:040000 000000 ... D`) at the same path `p`. Because line `504` writes `changes[commit][p] = manualEntry{fields[1], fields[3]}` unconditionally, the `D` (`000000`) overwrites the `A` (`100644` / `120000`), and lines `516-517` delete `p` from `c.entries`.
  - `PRIMARY` Reproduced three concrete security impacts against `/tmp/parley-eks`:
    1. Replacing `consensus.md/` and `review/round-01/c.md/` directories with regular files containing `c`'s `❌ BLOCK` veto and `### [CRITICAL] Data corruption` finding, then removing `c` and overwriting `consensus.md` with `a` and `b` acceptances, produced exit `0`, `triage: "ready"`, zero errors, and zero `retained_obligations`.
    2. Replacing a `quota-history/` directory with a regular file `quota-history` in `HEAD` (then removing it from the working tree and index) bypassed `loadTrees` mixed-store detection at `HEAD` and returned exit `0`, `triage: "partial"` instead of `conflicting membership stores`.
    3. Replacing a `review/` directory with a symlink `review -> /etc/passwd` in history bypassed symlink evidence rejection because the symlink entry was deleted from `c.entries`.
  - `PRIMARY` Confirmed the exact two-line guard (`if fields[1] != "000000" || changes[commit][p].mode == ""`) via a temporary `-overlay` build: reproduction 1 flipped to `triage: "malformed"` with `errors: ["missing historical signoff for c"]` and both retained obligations (veto and `CRITICAL` finding), and reproduction 2 flipped to exit `1` (`conflicting membership stores: both quota history and membership-history.json exist`).
  - `DERIVED` This refutation attempt triggers **F-12 [CRITICAL]**.
- `PRIMARY` **Stale-cache and live-edit check:** `manualDiscovery` global cache was removed; `ReadWorkspaceStatus` and `ReadIdeaStatus` always invoke `manualRecords` fresh, and each mutation (`Draft`, `AppendSignoff`, `FinalizeContext`, `Reopen`) calls `InspectMutationQuota` and `findIdea` fresh rather than reusing a prior workspace snapshot. Verified with `TestManualWorkspaceRefresh` and live-edit probes.
- `PRIMARY` **Unborn `HEAD` and non-Git directory check (`internal/protocol/workspace.go:353-386`):** Probed `git rev-parse --git-dir --verify HEAD^{commit}` on a fresh `git init` repository (exit `128`, stdout `".git\n"`), a subdirectory of an unborn repo (exit `128`, stdout `".../.git\n"`), and a plain non-Git directory (exit `128`, empty stdout). A staged `membership-history.json` in an unborn repo returned exit `1` (`manual membership: Git evidence unavailable`).
- `PRIMARY` **Subdirectory deck check (`r.prefix != ""`):** Probed `ls-files`, `ls-tree`, `log`, and `diff-tree` from `sub/` with `parley-deck/ideas/...` and `parley-deck/inbox/...` (live and archived). `TestManualStatusDiscovery/subdirectory` passes.
- `PRIMARY` **Live `parley consensus reopen` with a signoff block in `--reason`:** Reproduced against `/tmp/parley-eks` after a departing member's `BLOCK` veto. `reopen` exited `0`, and `consensus status` preserved the original veto without duplicating a vote from `## Reopen reason`.

### 5. Package tests, corpus gate, and AC-3 checks

- `PRIMARY` Corpus tests: `go test -v ./internal/consensus -run 'TestLiveDeckConsensusCorpus' -count=1 -p 2` passed (`TestLiveDeckConsensusCorpusMalformedNotAboveBase` `8.79s`, `89` files, `9` malformed matching `base 9`; `TestLiveDeckConsensusCorpusNoStatusErrors` `9.05s`).
- `PRIMARY` Changed package tests (all exit `0`):
  - `internal/protocol`: `ok` (`27.120s`)
  - `internal/quota`: `ok` (`2.084s`)
  - `internal/runstate`: `ok` (`0.344s`)
  - `internal/runplan`: `ok` (`0.366s`)
  - `internal/app -run '^TestStatusDiscoversRecordsOnce$'`: `ok` (`0.584s`)
  - `internal/consensus -run '^(TestManual|TestLiveDeck|TestQuota)'`: `ok` (`128.611s`)
  - `internal/membership`: `ok` (`39.201s`, including `TestQuotaCycle2NativeCrashWriter` outside the sandbox)
- `PRIMARY` Full `internal/app` suite was not run locally because it exceeds Go's default 10-minute timeout (`checks-dacfdbe.txt:17-70`; CI runs `-timeout 45m`). CI confirmation of `internal/app` remains pending push.
- `PRIMARY` AC-3 protected files: all `10` `git diff --exit-code origin/main -- ...` checks exited `0` with empty output.

### 6. Scope and size assessment

`PRIMARY` Diff stats for fix-up cycle 1 (`git diff --numstat e40bb0b..HEAD -- . ':(exclude)parley-deck/'`):
- Production (`11` files): `+599 / -489` (net `+110` lines):
  - `internal/app/app.go`: `+14 / -23` (F-02)
  - `internal/app/trajectory_verify.go`: `+1 / -1` (F-02, shared `WorkspaceStatus.FindIdea`)
  - `internal/consensus/consensus.go`: `+25 / -35` (F-02, F-06, F-07)
  - `internal/membership/lock.go`: `+1 / -1` (F-06)
  - `internal/membership/revision.go`: `+2 / -8` (F-06)
  - `internal/protocol/manual_membership.go`: `+276 / -309` (F-01, F-02, F-05, F-06, F-07, F-08, F-09, F-10, Size item 2)
  - `internal/protocol/signoff_parse.go`: `+35 / -4` (F-03, F-04, F-05)
  - `internal/protocol/workspace.go`: `+179 / -55` (F-02, F-06)
  - `internal/quota/history.go`: `+7 / -2` (Size item 2, `ReplayHistory`)
  - `internal/runplan/runplan.go`: `+21 / -16` (F-02)
  - `internal/runstate/runstate.go`: `+38 / -35` (F-02)
- Tests (`3` files): `+540 / -19` (net `+521` lines):
  - `internal/app/app_test.go`: `+43 / -0` (F-02)
  - `internal/consensus/manual_membership_test.go`: `+454 / -18` (F-01 through F-11, Size item 2)
  - `internal/protocol/manual_membership_test.go`: `+43 / -1` (F-03, F-04)

`PRIMARY` Full branch diff against `bef2f57` (`git diff --numstat bef2f57..HEAD -- . ':(exclude)parley-deck/'`):
- Production + CI (`14` files): `+2,996 / -262` (net `+2,734` lines; up from `8` files, `+2,758 / -134` at `e40bb0b` because F-02 moved `manualRecords` into `workspace.go` and plumbed `WorkspaceStatus` into `app`, `runstate`, `runplan`, and `quota`).
- Tests (`3` files): `+2,169 / -0` (up from `2` files, `+1,648`).
- `internal/protocol/manual_membership.go`: `2,404` lines (`wc -l`, down `33` lines from `2,437`).

`DERIVED` Every changed line in `e40bb0b..HEAD` traces directly to one of the 12 agreed fixes in `review/consensus.md` (cycle 1). No out-of-scope refactors or unrelated edits appear.

## Findings

### [CRITICAL] F-12: `loadEntries` loses files and symlinks that replace a directory at the same path, allowing silent veto/finding erasure and mixed-store bypass

- **Location:** `internal/protocol/manual_membership.go:468-525` (`loadEntries`), specifically line `504` (`changes[commit][p] = manualEntry{fields[1], fields[3]}`).
- **Evidence:** `PRIMARY` When commit `C` replaces a directory at path `p` (mode `040000`) with a regular file (`100644` / `100755`) or symlink (`120000`) at the same path `p`, `git diff-tree --stdin --root -r -t --raw --no-abbrev --no-renames -z` emits TWO records for `p` in this exact order:
  1. `:000000 100644 0000... <blob-sha> A\x00<p>\x00` (or `120000` for a symlink)
  2. `:040000 000000 <tree-sha> 0000... D\x00<p>\x00`
  `PRIMARY` Line `504` overwrites `changes[commit][p]` with the second record (`mode = "000000"`). Lines `516-517` then run `delete(c.entries, p)`. The newly added file is absent from `c.entries` at `C` and stays absent in every descendant commit until another commit modifies `p`.
  `PRIMARY` Reproduced against `/tmp/parley-eks` (`dacfdbe`):
  1. **Veto and `CRITICAL` finding erasure (`ready` with open veto):** Kickoff commit (`[a, b, c]`) had placeholder directories `consensus.md/` and `review/round-01/c.md/`. Commit 2 replaced both directories with regular files (`git ls-tree -r` confirmed `100644 blob` for both): `consensus.md` contained `c`'s `❌ BLOCK` veto and `review/round-01/c.md` contained `### [CRITICAL] Data corruption`. Commit 4 dropped `c` and replaced `consensus.md` with `a` and `b` acceptances. `/tmp/parley-eks consensus status --dir <repo> --json probe` returned exit `0`, `triage: "ready"`, `errors: null`, and `retained_obligations: null`.
  2. **Mixed-store bypass at `HEAD`:** Replaced `quota-history/` directory with regular file `quota-history` before dropping `c`, then removed `quota-history` from the working tree and index while `git ls-tree HEAD -- parley-deck/ideas/probe/quota-history` still showed `100644 blob`. `/tmp/parley-eks consensus status` returned exit `0`, `triage: "partial"` instead of `conflicting membership stores`.
  3. **Symlink evidence bypass:** Replaced `review/` directory with symlink `review -> /etc/passwd` in history; the symlink vanished from `c.entries` and caused zero evidence error.
  `PRIMARY` Confirmed that this defect was introduced in fix-up cycle 1 (`0a12ae7`, replacing `r.tree` with `diff-tree --raw`).
- **Why it blocks:** Breaks the release-blocking quorum invariant that a consensus never reads `ready` with an erased departing-member veto or `CRITICAL` finding, and allows bypassing `HEAD` mixed-store and non-regular-file evidence gates.
- **Exact fix:** In `internal/protocol/manual_membership.go:504` (`loadEntries`), never let a deletion record (`fields[1] == "000000"`) overwrite a non-deletion record already parsed for the same `(commit, p)` pair:
  ```go
  if fields[1] != "000000" || changes[commit][p].mode == "" {
      changes[commit][p] = manualEntry{fields[1], fields[3]}
  }
  ```
  (The reverse transition, file-to-directory, emits `D` before `A`, so `fields[1] != "000000"` overwrites `D` with `040000` and preserves both transition directions accurately.) Add a regression test in `internal/consensus/manual_membership_test.go` covering directory-to-file replacement for a departing member's veto/finding (asserting `TriageMalformed` / retained obligations, not `TriageReady`) and for a `HEAD` mixed-store file (asserting `conflicting membership stores`).

## Open questions

`DERIVED` None.

## Verdict

**Request changes.** `1` `CRITICAL` (**F-12**), `0` `MAJOR`, `0` `MINOR`, `0` `NIT`. All 12 cycle-1 agreed fixes are verified fixed. Fix **F-12** in `internal/protocol/manual_membership.go:504`, add its regression test, and obtain CI pass for `internal/app` before approval.
