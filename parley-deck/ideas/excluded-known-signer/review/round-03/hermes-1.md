---
agent: hermes-1
idea: excluded-known-signer
review-round: 3
date: 2026-12-13
reviewed-commit: fdc653ea8c7c6607c6d749084a35d2877656e2b2
---

## Summary

`PRIMARY` The sole agreed fix of cycle 2 (**F-12**) is fixed at `fdc653ea8c7c6607c6d749084a35d2877656e2b2` (code commits `85cb8df` for F-12 and `373b147` for release 1.58.0; zero code diff between `79afb71` and `fdc653e`).
`PRIMARY` All three round-02 reproductions of F-12 and both replacement directions (directory to file or symlink, and file to directory) now pass on `/tmp/parley-eks` (`v1.57.1-0.20261213023436-79afb71b2b55`, `parley 1.58.0`).
`PRIMARY` All three subtests of `TestManualTreeEntryReplacement` fail without the fix under `go test -overlay` against `dacfdbe` and pass on `HEAD`.
`PRIMARY` F-02 status sweeps meet all targets: `3` Git subprocesses in `0.134 s` to `0.279 s` (human) and `0.117 s` to `0.123 s` (`--json`) on this zero-record deck (`111` ideas), and `13` Git subprocesses in `0.337 s` to `0.387 s` (human) and `0.361 s` to `0.402 s` (`--json`) on the backfilled one-record deck (`111` ideas, `1,236` commits).
`PRIMARY` Release 1.58.0 (`VERSION`, `internal/app/version.go`, `CHANGELOG.md`, `docs/quota-membership.md`) and companion skill package 2.23.0 (`c9b6ebb` in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer-skill`) match the code, `FINAL.md`, and all manifest and test checks (`406` pass, `0` fail).
`DERIVED` This review finds `0` `CRITICAL`, `0` `MAJOR`, `0` `MINOR`, and `0` `NIT` defects.
`DERIVED` Verdict: **Approve.**

## Refutation attempts

`PRIMARY` `parley protocol packet --dir . --phase 6 --track deliberation --idea excluded-known-signer` returned `context_mode: full` with `source_sha256` and `packet_sha256` equal to `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`PRIMARY` Host checks before every test run stayed below host limits (`18` load, `8 GB` swap):
- Before overlay tests: `uptime` `5.79 7.17 7.31`, `sysctl vm.swapusage` `used = 5191.00M`.
- Before F-02 measurements: `uptime` `6.55 7.15 7.29`, swap `used = 5191.00M`.
- Before skill tests: `uptime` `7.18 7.27 7.33`, swap `used = 5191.00M`.
- Before Go build/vet and app tests: `uptime` `8.46 7.79 7.53`, swap `used = 5191.00M`.
- Before corpus, `internal/protocol`, and `internal/consensus` suites: `uptime` `8.90`, `8.04`, and `7.67`, swap `used = 5191.00M`.
`PRIMARY` All Go commands ran serially with `GOCACHE="$PWD/.gocache"`, `GOMAXPROCS=2`, and `GOFLAGS=-p=2`. All temporary directories were deleted after each probe.
`PRIMARY` `git diff 79afb71..HEAD -- . ':(exclude)parley-deck/'` returned empty output; `go version -m /tmp/parley-eks` confirmed `vcs.revision=79afb71b2b55557d0077e4aac3d3215ca13b605f` and `vcs.modified=false`.

### 1. Verification of the cycle 2 agreed fix (F-12) and loader edge cases

| Fix | State | Evidence (`PRIMARY`) |
| --- | --- | --- |
| **F-12** Preserve the child tree entry when a path changes type | **Fixed** | `internal/protocol/manual_membership.go:504-507` guards the assignment in `loadEntries` with `if fields[1] != "000000" \|\| changes[commit][p].mode == ""`. A deletion record (`000000`) never overwrites a non-deletion entry for the same `(commit, p)` pair, while a non-deletion entry overwrites an earlier deletion record and a sole deletion still deletes `p` at lines `519-520`. |

`PRIMARY` Repeated all three round-02 reproductions and tested both replacement directions against `/tmp/parley-eks`:
1. **Directory replaced by file (`consensus.md/` and `review/round-01/c.md/` -> regular files with `c`'s `BLOCK` veto and `CRITICAL` finding, then `c` dropped and `consensus.md` overwritten):** Exit `0`, `triage: "malformed"`, `errors: ["missing historical signoff for c"]`, and both retained obligations present (`obligation-d79b6840310af94e6d19425395646d4eda4ae98c535246efe698b3f671087f40: veto from consensus.md` and `obligation-b44a6e6a5ce52a3a3aa2c6096f4c54069eca4e14dfb708bd1c595449a61ac325: finding from review/round-01/c.md`).
2. **Directory replaced by file (`quota-history/` -> regular file in `HEAD`, removed from working tree and index):** Exit `1`, stderr `consensus status failed: conflicting membership stores: both quota history and membership-history.json exist`.
3. **Directory replaced by symlink (`review/` -> symlink `/etc/passwd` in history):** Exit `1`, stderr `consensus status failed: manual membership: invalid evidence parley-deck/ideas/probe/review`.
4. **Reverse direction — file replaced by directory:**
   - Regular file `review/round-01` replaced by directory `review/round-01/` containing `c.md` with a `CRITICAL` finding: exit `0`, `triage: "blocked"`, `retained_obligations: ["obligation-3f943aee891d0d842a0b4cdd0000fc7a6604e8ea500ce92035bda69b8d422203: finding from review/round-01/c.md"]`.
   - Regular file `review` replaced by directory `review/`: fails closed with `manual membership: invalid evidence parley-deck/ideas/probe/review` because the earlier commit had a non-directory entry at `review`.
   - Regular file `quota-history` replaced by directory `quota-history/` in `HEAD` only (removed from working tree and index): exit `1`, `conflicting membership stores: both quota history and membership-history.json exist`.

`PRIMARY` Searched `loadEntries` (`internal/protocol/manual_membership.go:468-528`) for the same class of defect across five boundary classes, comparing reconstructed maps directly against `git ls-tree -r -t -z`:
- **Two records for one path in one commit (all pairwise type changes):** Tested `dir -> file`, `file -> dir`, `file -> symlink`, `dir -> symlink`, `symlink -> dir`, `symlink -> file`, `file -> submodule`, `submodule -> dir`, `dir -> submodule`, `submodule -> file`, `100644 -> 100755`, and whole-directory `d -> file -> d`. Reconstructed entry sets matched `git ls-tree -r -t -z` with `0` mismatches across all `7` commits.
- **Renames and copies (`diff.renames = copies` in Git config):** `--no-renames` forces plain `D` + `A` pairs; `fields` always has `5` fields and never emits `R`/`C` two-path records.
- **Submodule entries (`160000` gitlinks):** Replaced `review/` directory with a `160000` gitlink against `/tmp/parley-eks`; exit `1`, stderr `consensus status failed: manual membership: invalid evidence parley-deck/ideas/probe/review` (`r.files` visits `ent.mode != "040000"`, `r.blob` rejects modes other than `100644`/`100755`).
- **Paths with unusual bytes:** Tested spaces, tabs, double quotes, backslashes, brackets/globs (`[glob]*?.md`), newlines (`line1\nline2.md`), UTF-8 (`český-řádek.md`), leading colons (`:weird`), and raw non-UTF-8 (`0xff`) via `git mktree -z` / `update-index --cacheinfo` with `core.quotePath = true`. Because `-z` emits unquoted raw bytes terminated by `\x00` and `name` is always consumed unconditionally after each `:...` header token, none of these paths confuses the parser.
- **Subdirectory decks (`r.prefix != ""`) and empty trees:** Verified `rev-parse --show-prefix` and `diff-tree` from a UTF-8 subdirectory (`sub-č/`) and with both root and subdirectory decks; empty tree entries (`4b825dc...`) still appear under `-r -t`.

### 2. Overlay regression check for F-12

`PRIMARY` Ran `go test -v ./internal/consensus -run '^TestManualTreeEntryReplacement$' -count=1` with a temporary Go `-overlay` in `/tmp` replacing `internal/protocol/manual_membership.go` with `dacfdbe:internal/protocol/manual_membership.go` (worktree untouched; temporary directory removed):
- **Without the fix (`dacfdbe` overlay):** Exit `1`. All three subtests failed:
  - `historical_vote_and_finding`: `status: ready errors=[] missing=[] retained=[], err=<nil>; want malformed`
  - `conflicting_entry_in_HEAD`: `unexpected status error: <nil>`
  - `historical_review_symlink`: `unexpected status error: <nil>`
- **With the fix (`HEAD`):** Exit `0` (`1.468 s`). All three subtests passed.

### 3. F-02 measurements, skill package 2.23.0, and release 1.58.0 preparation

#### F-02 status sweep measurements

`PRIMARY` Measured three serial runs in fresh CLI processes with `GIT_TRACE2_EVENT` (counting `"event":"start"`):

| Deck | Format | Baseline (`parley 1.57.0`), 3 runs | Branch (`/tmp/parley-eks`, `1.58.0`), 3 runs | Target | Pass |
| --- | --- | --- | --- | --- | --- |
| 0 records (this worktree, `111` ideas) | human | `0.789 s / 0`, `0.707 s / 0`, `0.719 s / 0` | `0.279 s / 3`, `0.134 s / 3`, `0.137 s / 3` | `<= 3` Git calls, `< 1.0 s` | Yes |
| 0 records (this worktree, `111` ideas) | `--json` | `0.085 s / 0`, `0.079 s / 0`, `0.080 s / 0` | `0.117 s / 3`, `0.119 s / 3`, `0.123 s / 3` | `<= 3` Git calls, `< 1.0 s` | Yes |
| 1 record (`addons-ste100` backfill, `111` ideas, `1,236` commits) | human | n/a | `0.387 s / 13`, `0.337 s / 13`, `0.355 s / 13` | `< 1.5 s` | Yes |
| 1 record (`addons-ste100` backfill, `111` ideas, `1,236` commits) | `--json` | n/a | `0.361 s / 13`, `0.386 s / 13`, `0.402 s / 13` | `< 1.5 s` | Yes |

- `PRIMARY` Zero-record Git commands (`3`): `rev-parse --git-dir --verify HEAD^{commit}`, `ls-files -z`, and `log --full-history`.
- `PRIMARY` One-record Git commands (`13`): the `3` discovery calls, `4` repo/replay calls (`rev-parse --show-prefix`, `rev-list`, `diff-tree`, `cat-file --batch`), and `6` `quota.ValidateAuthority` calls (`3` per relay).
- `PRIMARY` On the backfilled copy, single-idea `consensus status --json addon-skills-ste100-alignment` returned `triage: "partial"`, `participants: ["hermes-1", "claude-1"]`, `missing: ["claude-1"]`, `errors: null`, `retained_obligations: null`; `--review` returned `triage: "ready"`, `missing: null`, `errors: null`, `retained_obligations: null`.
- `DERIVED` The `1.01 s` first run in `checks-79afb71.txt` was macOS cold-binary startup on a freshly compiled executable; all three independent runs here completed in `0.134 s` to `0.279 s`.

#### Skill package 2.23.0 (`/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer-skill`)

- `PRIMARY` `git -C .../excluded-known-signer-skill rev-parse HEAD` is `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`; `git status` is clean.
- `PRIMARY` `git diff --name-only 6cdc6ed..HEAD` changed `6` files (`+14 / -8` lines): `CHANGELOG.md`, `README.md`, `package.json`, `package-lock.json`, `skills/parley-deck/references/compatibility.json`, and `skills/parley-deck/parley-addon.json`.
- `DERIVED` This is a version step only, matching the version-step file set of `e2e58c5` (the other `5` add-on manifests stayed unchanged because no file inside those add-on directories changed; `e2e58c5` updated all `6` manifests because 2.22.0 edited skill content).
- `PRIMARY` `package.json`, `package-lock.json`, and `compatibility.json` state `2.23.0`; `compatibility.json` sets `"recommendedCli": ">=1.58.0"`. Zero `SKILL.md` files changed.
- `PRIMARY` Bundled protocol snapshot `skills/parley-deck/references/COOPERATION.md` has SHA-256 `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`, identical to `parley-deck/COOPERATION.md`.
- `PRIMARY` `PATH=/opt/homebrew/bin:$PATH npm run manifest:check`: exit `0`; all `6` skills reported `ok` (`parley-deck`: `11 files, sha256:33f4ceaa7f24658bbf27c9490c34ff7a1235e73f1e63f6981713baca8900e3e2`).
- `PRIMARY` `PATH=/opt/homebrew/bin:$PATH node --test --test-concurrency=4`: exit `0`; `406` tests, `406` pass, `0` fail, `0` skipped (`33,871.91 ms`).

#### Release 1.58.0 preparation

- `PRIMARY` `VERSION` contains `1.58.0`; `internal/app/version.go:3` sets `const version = "1.58.0"`; `/tmp/parley-eks version` and `/tmp/parley-eks --version` both print `parley 1.58.0`.
- `PRIMARY` `go test -v ./internal/app -run '^(TestVersion|TestStatusDiscoversRecordsOnce)' -count=1` passed all `7` tests (`1.589 s`), including `TestVersionFileMatchesBinaryVersion`.
- `PRIMARY` Checked every bullet of the `## 1.58.0 — 2026-12-13` entry in `CHANGELOG.md:3-9` against the code and repository state:
  1. `membership-history.json` for hand-run ideas and former participant staying a known signer: matches `internal/protocol/manual_membership.go` and `FINAL.md` §1.
  2. Ideas without a record keep existing behavior; zero new CLI commands; zero protocol change: matches `internal/protocol/quota.go`, `internal/app/app.go`, and empty diff on `parley-deck/COOPERATION.md`.
  3. Full Git history in CI on macOS and Ubuntu: matches `.github/workflows/tests.yml:41` (`fetch-depth: ${{ runner.os == 'Windows' && 1 || 0 }}`).
  4. Companion skill version `2.23.0`: matches skill branch `c9b6ebb`.
  5. Windows CLI experimental, WinGet package on hold, npm and global core owner-only: matches `organizer-notes.md:236` and prior changelog entries (`1.57.0`).
- `PRIMARY` Checked `docs/quota-membership.md:346-370` (`## Manual membership record (hand-run ideas)`) against `FINAL.md` and `internal/protocol/manual_membership.go`:
  - Record path (`parley-deck/ideas/<idea-slug>/membership-history.json`), append order, relay path (`parley-deck/inbox/user-to-<agent_id>_<idea-slug>_<topic>.md`), committing the relay before publishing the change, relative link `[FINAL.md](../parley-deck/ideas/excluded-known-signer/FINAL.md)` (sections 2 and 3), non-Git and shallow-copy error behavior, and the repeated-identical-veto rule (path 0 from Phase 5) all match `FINAL.md` and the code.
  - Programmatically extracted all `10` error strings from `docs/quota-membership.md:357-366` and compared them against `internal/protocol/manual_membership.go:70-85`: `10/10` exact byte-for-byte match in identical order.

### 4. New-code audit and cache check

- `PRIMARY` Inspected the sole production logic change (`internal/protocol/manual_membership.go:504-507`). It executes inside `loadEntries`, which builds per-commit maps from `git diff-tree` during a fresh `openManualRepo` call. No global cache exists.
- `PRIMARY` Live-edit and new-commit check against `/tmp/parley-eks`: clean recorded repo returned `triage: "partial"`, editing `00-prompt.md` participants immediately failed with exit `1` (`manual membership: prompt differs from recorded membership`), and restoring `00-prompt.md` and committing valid signoffs immediately returned `triage: "ready"`.
- `DERIVED` The guard cannot produce a wrong `ready` or a lost veto: it prevents deletion records from discarding newly added entries at the same path while still applying pure deletions and type transitions in both orders.

### 5. Scope and size

`PRIMARY` Cycle 2 diff (`git diff --numstat dacfdbe..HEAD -- . ':(exclude)parley-deck/'`, `6` files, `+112 / -3`):
- F-12 fix (`2` files): `internal/protocol/manual_membership.go` (`+4 / -1`), `internal/consensus/manual_membership_test.go` (`+72 / -0`).
- Release 1.58.0 preparation (`4` files): `VERSION` (`+1 / -1`), `internal/app/version.go` (`+1 / -1`), `CHANGELOG.md` (`+8 / -0`), `docs/quota-membership.md` (`+26 / -0`).

`PRIMARY` Full branch diff against `bef2f57` (`git diff --numstat bef2f57..HEAD -- . ':(exclude)parley-deck/'`):
- Go + CI production (`15` files): `+3,000 / -263` (net `+2,737` lines).
- Release and documentation (`3` files: `VERSION`, `CHANGELOG.md`, `docs/quota-membership.md`): `+35 / -1` (net `+34` lines).
- Combined non-test (`18` files): `+3,035 / -264` (net `+2,771` lines).
- Tests (`3` files): `+2,241 / -0`.
- `internal/protocol/manual_membership.go`: `2,407` lines (`wc -l`, up `3` lines from `2,404`).

`DERIVED` Every changed line traces directly to F-12 or release 1.58.0 preparation.

### 6. Unrecorded-idea parity, corpus gate, and package verification

- `PRIMARY` Zero-record status parity (`parley 1.57.0` vs. `/tmp/parley-eks` on this worktree, `111` ideas): human output is identical after masking elapsed event ages, and `--json` output is identical after masking `last_event_age`.
- `PRIMARY` Corpus and legacy tests: `go test -v ./internal/consensus -run '^(TestLiveDeckConsensusCorpus|TestManualLegacyExcludedIdeas)' -count=1` passed (`TestLiveDeckConsensusCorpusMalformedNotAboveBase`: `89` files, `9` malformed matching `base 9`, `8.30 s`; `TestLiveDeckConsensusCorpusNoStatusErrors`: `7.91 s`; `TestManualLegacyExcludedIdeas`: `1.35 s`).
- `PRIMARY` AC-3 protected files: all `10` `git diff --exit-code origin/main -- ...` commands exited `0` with empty output.
- `PRIMARY` Build, vet, and changed packages (all exit `0`):
  - `go build ./...` and `go vet ./internal/protocol/... ./internal/consensus/... ./internal/app/... ./internal/quota/... ./internal/membership/...`
  - `go test ./internal/protocol -count=1`: `ok` (`26.909 s`)
  - `go test ./internal/consensus -count=1`: `ok` (`127.903 s`)
  - `go test -v ./internal/app -run '^(TestVersion|TestStatusDiscoversRecordsOnce)' -count=1`: `ok` (`1.589 s`)
- `PRIMARY` Facilitator validator output (`checks-79afb71.txt`) also reports `ok` for `internal/quota`, `internal/membership`, `internal/runstate`, and `internal/runplan`; full `internal/app` runs in CI with `-timeout 45m`.

## Findings

`DERIVED` None.

## Open questions

`DERIVED` None.

## Verdict

**Approve.** `0` `CRITICAL`, `0` `MAJOR`, `0` `MINOR`, `0` `NIT`. **F-12** is fixed and verified by reproduction and overlay mutation, F-02 status sweeps meet every target, release 1.58.0 and skill package 2.23.0 match the code and pass all checks, and ideas without a record behave identically to `1.57.0`.
