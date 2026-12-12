---
agent: hermes-1
idea: addon-skills-ste100-alignment
review-round: 7
date: 2026-12-12
reviewed-commit: 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
prior-candidate: 6bbf452693424d431d9b68c7c019d2d56b7e9b29
deck-commit: e46c068705e0e229f4350d8170f8f953cc55d744
responding-to:
  - parley-deck/ideas/addon-skills-ste100-alignment/review/round-06/hermes-1.md
  - parley-deck/ideas/addon-skills-ste100-alignment/review/consensus.md
  - parley-deck/ideas/addon-skills-ste100-alignment/IMPLEMENTATION.md
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

`PRIMARY` I ran `parley protocol packet --dir . --phase 6 --track deliberation --idea addon-skills-ste100-alignment --json` in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100`.
I read the packet file at `body_path`.
The command returned `context_mode: full` and `fallback_reason: ""`.
`source_sha256` and `packet_sha256` both equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`body_path` is `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100/.parley-runtime/protocol-packets/full-phase6-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.

## Summary

Skill commit `6cdc6ed` and deck commits `cbbbe56` and `e46c068` close both round-06 findings.
Both replacement blocks in `skills/parley-worktrees/SKILL.md` and the `CHANGELOG.md` entry match `review/consensus.md` byte for byte.
Forty independent test runs on Git `2.56.1` and Apple Git `2.54.0` confirm that unmerged branches keep both refs in step and script modes.
All AC-1 through AC-9 checks, rule maps, screens, byte budgets, and frozen hashes verify, with zero findings that need a fix.

## Refutation attempts

### 0. Host load check, evidence script run, and comparison with `tools/ac-evidence-6cdc6ed.txt`

`PRIMARY` Before I ran the evidence script, I checked host load and read `tools/ac-evidence.sh` (`L1-23`).
`uptime` returned `load averages: 2.72 2.82 2.84`.
`memory_pressure -Q` returned `System-wide memory free percentage: 49%`.
`sysctl vm.swapusage` returned `total = 12288.00M  used = 10590.25M  free = 1697.75M  (encrypted)`.
I ran `PATH="/opt/homebrew/bin:$PATH" sh ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/ac-evidence.sh > /tmp/ac-evidence-review-07.txt 2>&1` once in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill`.
The script exited `0` (`ac-evidence exit=0`), and I started no other heavy job while it ran.

`PRIMARY` I ran `diff -u ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/ac-evidence-6cdc6ed.txt /tmp/ac-evidence-review-07.txt`.
Every SHA-256 hash, byte count, version output, strict template validation line, and `ste-measure.py` row matched byte for byte.
Every test total, manifest hash, cache count, and `map-check.py` row also matched byte for byte.
The diff showed four metadata or timing lines only:

```diff
--- ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/ac-evidence-6cdc6ed.txt	2026-12-12 15:16:05
+++ /tmp/ac-evidence-review-07.txt	2026-12-12 15:18:39
@@ -1,8 +1,8 @@
 # AC evidence
 skill HEAD: 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43
 skill tree clean: 0 changed paths
-deck HEAD: cbbbe560a8fa08dc21a1074635b4e1df706f582b
-date: 2026-12-12T14:14:48Z
+deck HEAD: e46c068705e0e229f4350d8170f8f953cc55d744
+date: 2026-12-12T14:18:18Z
 node: v26.15.0  python3: Python 3.15.3
 python3 path: /opt/homebrew/bin/python3
 
@@ -69,7 +69,7 @@
 [exit 0]
 
 $ node --test --test-concurrency=1 test/ste100.test.js 2>&1 | tail -9
-✔ bidding uses a neutral trigger and worktrees uses the package version (0.184375ms)
+✔ bidding uses a neutral trigger and worktrees uses the package version (0.179291ms)
 ℹ tests 7
 ℹ suites 0
 ℹ pass 7
@@ -77,7 +77,7 @@
 ℹ cancelled 0
 ℹ skipped 0
 ℹ todo 0
-ℹ duration_ms 109.846667
+ℹ duration_ms 103.785625
 [exit 0]
```

### 1. Skill diff (`6bbf452..6cdc6ed`) and exact match with `review/consensus.md`

`PRIMARY` I ran `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill status`, `git diff --stat 6bbf452 6cdc6ed`, `git diff --name-status 6bbf452 6cdc6ed`, and `git diff 6bbf452 6cdc6ed`.
The skill tree is clean at `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`.
The diff changes exactly 3 files (`15` insertions, `11` deletions):

```text
 CHANGELOG.md                              |  3 ++-
 skills/parley-worktrees/SKILL.md          | 19 +++++++++++--------
 skills/parley-worktrees/parley-addon.json |  4 ++--
 3 files changed, 15 insertions(+), 11 deletions(-)
```

`PRIMARY` I checked Git blob hashes and compared every changed block byte for byte against `review/consensus.md` (`L141-163`, `L223-234`) in Python.

- `skills/parley-worktrees/SKILL.md` moved from blob `29d82ef8b3baa5505714896c06c2ebe9578aa5f8` (`422` lines, `23,392` B) to `19e288f1909ad58196ceac8bc89950b7fa8518e5` (`425` lines, `23,945` B).
  I applied Span 1 (`L248-256`) and Span 2 (`L418-419`) from `review/consensus.md` to `6bbf452`.
  The output matched `6cdc6ed` byte for byte (`True`), and zero unapproved lines changed.
- `CHANGELOG.md` moved from blob `fd0a5db67a977fe35bca2d75a36b1660a1fd6430` to `086dbc29d1b9b797b735ee60f8d76d4bb8827123`.
  I applied `review/consensus.md:226-233` to `6bbf452:L3-9`.
  The output matched `6cdc6ed` byte for byte (`True`), and the five earlier `2.22.0` bullets stayed byte-identical.
- `skills/parley-worktrees/parley-addon.json` moved from blob `70a6bbd65a9eaf2fdbc9f622c6e1e6dc5291053d` to `b8b0bd385240305d0634ef34f3b70db0a025638d`.
  Its keys are `['schema', 'files', 'aggregate']`, with no `version` key.
  `files["SKILL.md"]` equals `sha256:f82eb5d7a8e9c69fcb313c275704b7cc122960bd4f8b3055448f5a15344cf26d`, which matches `sha256(skills/parley-worktrees/SKILL.md)` (`True`).
  `aggregate` equals `sha256:65d675b3084240f024f7c458a2f60392ca91c66403b754bd79439e0db08aab7c`, and `npm run -s manifest:check` exits `0`.

### 2. Comparison of every changed line against base `47f0215`

`PRIMARY` I read the full base text of `skills/parley-worktrees/SKILL.md` at `47f0215:L278-308` (§3.8) and `47f0215:L525-531` (`## Quick reference`).
I compared each changed line against `6cdc6ed:L243-262` and `6cdc6ed:L419-425`:

| Span | Base `47f0215` | Candidate `6cdc6ed` | Actor, target, condition, and consequence check (`PRIMARY`) |
| --- | --- | --- | --- |
| §3.8 comments (`C:L248-249`) | `B:L283-284` claimed `-d` from the integration worktree confirms merge into integration. | `C:L248-249` states the ancestry check before either deletion and exit-0 stop condition. | Replaces only the false base safety claim with the agreed guard rule. Same actor (operator or agent) and targets (`feature/<slug>/<agent-id>`, `integration/<slug>`). |
| §3.8 commands (`C:L250-253`) | `B:L285-288` ran `git -C ... branch -d` then `git push origin --delete` without ancestry check or `&&`. | `C:L250-253` chains `git merge-base --is-ancestor` `&&` `git -C ... branch -d` `&&` `git push origin --delete`. | Preserves exact local and remote deletion commands, `${PARLEY_WORKTREES_DIR:-../worktrees}`, and branch targets. Adds only the agreed ancestry precondition and `&&` stop consequence. |
| §3.8 explanation (`C:L256`, `C:L258`) | `B:L291-299` claimed `-d` requires merge into checked-out branch, explained base-repo failure, and preferred `-d` from integration via `git -C` or `cd`. | `C:L256` states the ancestry check, exit-0 stop, `&&` chain, and non-zero fallback. `C:L258` splits upstream and no-upstream `-d` behavior, explains why §3.5 `git push -u` breaks `-d` as merge proof, limits base-repo failure to no-upstream, and retains preference for `-d` from integration via `git -C` or `cd` after exit `0`. | Retains every valid base rule (`integration/<slug>` target, base-repo failure, preferred `-d` from integration via `git -C` or `cd`). Replaces only the false upstream claim. `C:L260` (`-D` fallback) stays byte-identical to `6bbf452:L258`. |
| Quick reference (`C:L421-422`) | `B:L527-528` ran `git worktree remove` then local `git -C ../worktrees/<slug>-integration branch -d` (no remote delete). | `C:L420-422` runs `git worktree remove`, then `git merge-base --is-ancestor` `&&` local `git -C ../worktrees/<slug>-integration branch -d`. | Preserves exact local-only scope from base `47f0215` (deletes no remote branch). Adds only the agreed `&&` ancestry guard and inline comment (`# -d checks upstream when set; -D only after merge verified`). |

No changed line in `skills/parley-worktrees/SKILL.md` goes beyond the base rule plus the owner-authorized branch-deletion fix.

### 3. Executable cleanup test matrix (40 runs on two Git versions)

`PRIMARY` I copied the committed `§3.8` block (`L243-253`) and `Quick reference` cleanup lines (`L420-422`) from `skills/parley-worktrees/SKILL.md` in Python.
I replaced only `<slug>` (`demo`) and `<agent-id>` (`agent-a`).
I ran all five cases (`merged`, `unmerged`, each with and without upstream, plus `ahead`) in `stepwise` and `script` modes across both spans.
I ran all 20 cases in temporary `/tmp/hermes1-r07-cleanup.*` repositories on `/opt/homebrew/bin/git` (`git version 2.56.1`) and `/usr/bin/git` (`git version 2.54.0 (Apple Git-157)`).
Both Git binaries gave identical exit codes and ref outcomes (`Homebrew vs Apple Git identical matrix: True`).
I deleted every temporary repository on exit (`Leftover temp dirs in /tmp: []`).

| Case | Merged | Upstream | Remote ahead | Span and mode | Exits | Local refs that stay | Remote refs that stay |
| --- | --- | --- | --- | --- | ---: | --- | --- |
| 1 | Yes | Yes (`-u`) | No | §3.8 `stepwise` | `0,0,0,0` | `integration/demo`, `main` | `refs/heads/integration/demo`, `refs/heads/main` |
| 1 | Yes | Yes (`-u`) | No | §3.8 `script` | `0` | `integration/demo`, `main` | `refs/heads/integration/demo`, `refs/heads/main` |
| 2 | Yes | No | No | §3.8 `stepwise` | `0,0,0,0` | `integration/demo`, `main` | `refs/heads/integration/demo`, `refs/heads/main` |
| 2 | Yes | No | No | §3.8 `script` | `0` | `integration/demo`, `main` | `refs/heads/integration/demo`, `refs/heads/main` |
| 3 | No | Yes (`-u`) | No | §3.8 `stepwise` | `0,0,0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 3 | No | Yes (`-u`) | No | §3.8 `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 4 | No | No | No | §3.8 `stepwise` | `0,0,0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 4 | No | No | No | §3.8 `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | §3.8 `stepwise` | `0,0,0,0` | `integration/demo`, `main` | `refs/heads/integration/demo`, `refs/heads/main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | §3.8 `script` | `0` | `integration/demo`, `main` | `refs/heads/integration/demo`, `refs/heads/main` |
| 1 | Yes | Yes (`-u`) | No | Quick ref `stepwise` | `0,0` | `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 1 | Yes | Yes (`-u`) | No | Quick ref `script` | `0` | `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 2 | Yes | No | No | Quick ref `stepwise` | `0,0` | `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 2 | Yes | No | No | Quick ref `script` | `0` | `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 3 | No | Yes (`-u`) | No | Quick ref `stepwise` | `0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 3 | No | Yes (`-u`) | No | Quick ref `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 4 | No | No | No | Quick ref `stepwise` | `0,1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 4 | No | No | No | Quick ref `script` | `1` | `feature/demo/agent-a`, `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | Quick ref `stepwise` | `0,0` | `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |
| 5 (`ahead`) | Yes | Yes (`-u`) | Yes | Quick ref `script` | `0` | `integration/demo`, `main` | `refs/heads/feature/demo/agent-a`, `refs/heads/integration/demo`, `refs/heads/main` |

Representative command outputs from the Git `2.56.1` run:

```text
[merged   | upstream    | script  ] exit=0        local=deleted remote=deleted | local_refs=['integration/demo', 'main'] | remote_refs=['refs/heads/integration/demo', 'refs/heads/main']
    > Deleted branch feature/demo/agent-a (was 4d9566e).
    > To /private/tmp/hermes1-r07-cleanup.ohy6122v/origin.git
    >  - [deleted]         feature/demo/agent-a
[unmerged | upstream    | script  ] exit=1        local=kept    remote=kept    | local_refs=['feature/demo/agent-a', 'integration/demo', 'main'] | remote_refs=['refs/heads/feature/demo/agent-a', 'refs/heads/integration/demo', 'refs/heads/main']
[ahead    | upstream    | script  ] exit=0        local=deleted remote=deleted | local_refs=['integration/demo', 'main'] | remote_refs=['refs/heads/integration/demo', 'refs/heads/main'] | other_tip=c7e16c5
    > Deleted branch feature/demo/agent-a (was d3c8931).
    > To /private/tmp/hermes1-r07-cleanup.ijfj2oh6/origin.git
    >  - [deleted]         feature/demo/agent-a
[merged   | upstream    | script  ] (quick) exit=0 local=deleted remote=kept | local_refs=['integration/demo', 'main'] | remote_refs=['refs/heads/feature/demo/agent-a', 'refs/heads/integration/demo', 'refs/heads/main']
    > Deleted branch feature/demo/agent-a (was af45628).
[unmerged | upstream    | script  ] (quick) exit=1 local=kept    remote=kept | local_refs=['feature/demo/agent-a', 'integration/demo', 'main'] | remote_refs=['refs/heads/feature/demo/agent-a', 'refs/heads/integration/demo', 'refs/heads/main']
```

`PRIMARY` I also read `tools/cleanup-cases.py` (`L1-130`) and ran it directly on committed `skills/parley-worktrees/SKILL.md` on both Git binaries.
I then compared its output against `tools/cleanup-cases-6cdc6ed.txt`.
With Homebrew Git `2.56.1`, `cleanup-cases.py` exited `1` (`runs that lost commits that are not merged: 2`, for the two deferred `ahead` runs in §3.8).
All lines after the manual header line in `tools/cleanup-cases-6cdc6ed.txt` matched byte for byte (`True`).
With default `/usr/bin/git`, only the Git version line differed (`git version 2.54.0 (Apple Git-157)` vs. `git version 2.56.1`).
Every exit code, ref state, and verdict matched, and no `/tmp/cleanup-cases.*` directories remained.

### 4. Clause-map diff (`2e246de..HEAD`) in `rule-maps/worktrees.md`

`PRIMARY` I ran `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100 diff --name-only 2e246de HEAD -- parley-deck/ideas/addon-skills-ste100-alignment/rule-maps`.
Only two files changed in `rule-maps/`: `rule-maps/worktrees.md` and `rule-maps/restriction-screen.md`.
The other 10 clause maps are byte-identical between `2e246de` and `e46c068`.

`PRIMARY` I checked all `387` rows and all non-table lines of `rule-maps/worktrees.md` against `2e246de` and committed `6cdc6ed:skills/parley-worktrees/SKILL.md` in Python.

- Header blob hash (`L3`): updated to `19e288f1909ad58196ceac8bc89950b7fa8518e5`.
- Explanatory note (`L25-32`): added `### Cycle 5 fix (review round 06)`. It documents the ten `fixed-R06` rows, the `FINAL.md` section 5 deviation, and the `+2` and `+3` line shifts.
- Unchanged rows: `207` rows (`worktrees-001..207`) are byte-identical to `2e246de`.
- Shifted-only rows: `170` rows changed only their `C:L` line number (`0` other differences in any cell).
  Of those, `168` rows (`worktrees-217..384`) shifted by `+2` (`C:L258..C:L418` to `C:L260..C:L420`).
  The other `2` rows (`worktrees-386..387`) shifted by `+3` (`C:L420..C:L421` to `C:L423..C:L424`).
- Modified rows: exactly `10` rows (`worktrees-208` through `worktrees-216` and `worktrees-385`) have status `fixed-R06`.
  Across all 11 rule maps (`1,984` rows), no other row uses a status outside `FINAL.md:274-275`.
- Base quotes: every base quote in the 10 `fixed-R06` rows stayed byte-identical to `2e246de`.
- Candidate quotes: every candidate quote in the 10 `fixed-R06` rows matched committed `6cdc6ed:skills/parley-worktrees/SKILL.md` at its exact `C:L` locator.
  Rows `worktrees-208..213` and `worktrees-385` match full lines (`full_line_match=True`), and `worktrees-214..216` match exact sentences on `C:L258`.
  Zero candidate quotes are fragments (`fragment-cand-quotes=0`).
- Column-3 summaries: each column-3 summary accurately states the actor, action, condition, and limit of its candidate text (`S107` to `S113`, `S196`).

### 5. `rule-maps/restriction-screen.md` and independent runs of all four tools

`PRIMARY` I read `tools/map-check.py`, `tools/restriction-screen.py`, `tools/modal-screen.py`, `tools/token-screen.py`, and `tools/screen-quotes-check.py`.
I ran each tool myself at `6cdc6ed` and compared every output byte for byte against the saved `*-6cdc6ed.txt` files and `*-6bbf452.txt` baselines:

| Tool | My independent run (`PRIMARY`) | Matches saved `*-6cdc6ed.txt` | Matches `review/consensus.md` and `Cycle 5 results` |
| --- | --- | --- | --- |
| `map-check.py --list` | Exit `0`, `1,984` rows, `0` unparsed, `0` mismatches, `0` fragment quotes, `0` uncovered changed lines (`TOTAL integrity problems: 0`) | Yes | Yes |
| `restriction-screen.py --tier2` | Exit `0`, `TOTAL tier-1 groups: 117; tier-2 groups: 50` (`-1` T1 vs. `6bbf452`: `T1 ONLY worktrees-213..worktrees-214` no longer flags) | Identical (`diff -u` empty) | Yes |
| `modal-screen.py` | Exit `0`, `TOTAL groups: 21` (`+1` vs. `6bbf452`: new `PERMIT worktrees-209`, refreshed `PERMIT worktrees-208`, shifted `worktrees-278` to `C:L323` and `worktrees-361` to `C:L395`) | Identical (`diff -u` empty) | Yes |
| `token-screen.py` | Exit `0`, `TOTAL entries: 42` (`+1` vs. `6bbf452`: `NEW-CODE C:L256` `` `git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>` ``; `PRIMARY` shifted to `C:L305`; `historical worktree is unavailable` shifted to `C:L384`) | Identical (`diff -u` empty) | Yes |
| `screen-quotes-check.py --list` | Exit `0`, `TOTAL quote mismatches: 0; sections with a stale blob: 0` (`worktrees`: blob `19e288f1909a current; quotes=68 mismatches=0`) | Identical (`diff -u` empty) | Yes |

`PRIMARY` I checked `git diff 2e246de HEAD -- parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/restriction-screen.md` in Python.

- Restriction rows: the file keeps all `196` historical restriction rows (`old=196, new=196`).
  Only the `worktrees` section changed (`L218` blob updated to `19e288f1909ad58196ceac8bc89950b7fa8518e5`).
  Two entries changed in place to `fixed-R06`: `T1 ONLY worktrees-213..worktrees-214` (`L238`) and `T2 NEG worktrees-215` (`L239`).
  Twenty-seven rows shifted `41` `C:L` references `>= 258` by `+2` with zero other edits, and `12` rows `< 258` stayed unchanged.
- Modal rows: under `### Modal screen`, `26` historical rows stay and `1` new row (`worktrees-209`) brings the table to `27` entries.
  I inspected every new or changed flag in context:
- `worktrees-208` (`PERMIT`, `283–286 / 248–253`, `fixed-R06`): base `can confirm` was false. `C:L248` and `C:L250-253` enforce the ancestry check.
- `worktrees-209` (`PERMIT`, `284 / 249`, `fixed-R06`, new flag): base `can confirm` was the second line of that false comment.
  `C:L249` states `Proceed only after exit 0. On a non-zero exit, stop and keep both branches.`, and `C:L250-253` enforces it with `&&`.
- `worktrees-215` (`RECOMMEND`, `292–299 / 258–260`, `fixed-R06`): `C:L258` retains the `prefer` recommendation and limits base-repo failure to no-upstream. `C:L260` keeps `-D`.
- `worktrees-278` (`C:L321` to `C:L323`) and `worktrees-361` (`C:L393–395` to `C:L395–397`): line shift only, accurate.
- `## Cycle 5 results` (`L356-377`): blob hash, commit, row counts (`196`, `27`), screen totals (`117/50`, `21`, `42`), flag descriptions, and links all match my runs.
- Historical `### Modal screen` (`L316-320, L352-354`) stays under `## Cycle 4 results` with the cycle-4 total block (`TOTAL groups: 20`).
  `## Cycle 5 results` (`L363, L368`) records the updated `27` entries and `TOTAL groups: 21`. That matches how cycle 4 appended over earlier sections.

### 6. Audit of `IMPLEMENTATION.md` (`## Fix-up cycle 5`, `codex-1` preservation, and deviations)

`PRIMARY` I compared `IMPLEMENTATION.md` at `2e246de` (`4,052` lines) against current `HEAD` (`4,301` lines) line by line in Python.

- Across lines `1..4052`, exactly three frontmatter lines changed, matching `IMPLEMENTATION.md:4074`:
  `L3` (`status: fix-up-cycle-4` to `status: fix-up-cycle-5`), `L5` (`implementer: codex-1` to `implementer: claude-1`), and `L9` (`head-commit: pending` to `head-commit: 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`).
- Every section authored by `codex-1` (`L14..4052`) is byte-identical to `2e246de`.
- Every pasted command output block in `## Fix-up cycle 5` (`L4096-4258`) matches its source file (`tools/cleanup-cases-6cdc6ed.txt`, `tools/ac-evidence-6cdc6ed.txt`, `git diff --stat`) verbatim.
- Every numerical claim verified true: `15` insertions, `11` deletions, `170` shifted `worktrees.md` refs, and `41` shifted `restriction-screen.md` refs.
  `tools/cleanup-cases-6bbf452.txt` contains `4` loss runs and `3` `one-ref-deleted` runs. `FINAL.md` section 5 lists `14` statuses, and the `6cdc6ed` commit subject matches verbatim.
- The `FINAL.md` section 5 deviation (`L4116-4121`) cites the 2026-12-12 owner ruling and signed cycle-5 consensus (point 2), as required by `review/consensus.md:64,187`.

`PRIMARY` I inspected all four items that `IMPLEMENTATION.md:4109-4114` flags as outside `review/consensus.md`.
I accept all four as benign documentation or mechanical tooling with zero effect on skill files:

1. `rule-maps/restriction-screen.md:1` title updated to `fix-up cycles 2 to 5`: accurate for the file contents.
2. `rule-maps/worktrees.md:25-32` short note `### Cycle 5 fix (review round 06)`: accurate audit context for the ten `fixed-R06` rows.
3. `rule-maps/restriction-screen.md:346` modal row `worktrees-208` lists candidate lines `248–253` instead of `C:L248` alone.
   This matches the cycle-4 range style (`283–286 / 248–251`) because the evidence cites both `C248` and the `C250-253` command chain.
4. `tools/` additions: `tools/cleanup-cases.py` (`4425038`) and `tools/screen-quotes-check.py` (`2e246de`) landed in earlier commits before cycle 5.
   Commit `cbbbe56` added the three one-time scripts (`apply-consensus-cycle5.py`, `cycle5-update-worktrees-map.py`, `cycle5-update-restriction-screen.py`) and saved outputs.
   All five scripts sit outside `skills/` and provide reproducible audit evidence.

`PRIMARY` I found one minor editorial inaccuracy in the commit-list note at `IMPLEMENTATION.md:4290,4299-4301`.
Commit `e46c068` also updated one line of `tools/cycle5-update-restriction-screen.py` for the `worktrees-215` line-range alignment (`258–260`), beyond the four paths listed under `Final deck commit`.
Commit `cbbbe56` did not touch `tools/cleanup-cases.py` or `tools/screen-quotes-check.py`, which `L4290` describes parenthetically as "also in earlier facilitator commits".
Both points affect only the non-normative commit file list and cause no defect in skill content, evidence, or acceptance criteria (recorded under Advisory notes below).

### 7. Acceptance criteria AC-1 through AC-9 at `6cdc6ed`

`PRIMARY` All source acceptance criteria in `FINAL.md:424-434` pass at `6cdc6ed` from `/tmp/ac-evidence-review-07.txt` and direct Python and Node checks:

| AC | Result (`PRIMARY`) | Observed output / check |
| --- | --- | --- |
| AC-1 | Pass | All three `COOPERATION.md` SHA-256 hashes match `FINAL.md:404-406` (`92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15` x2, `a89e3c55fcd4754892868fa67cb44ba145200eba2dd1bfd2222186b53d7a3fd4`). `compatibility.json` `recommendedCli` is `>=1.57.0`. |
| AC-2 | Pass | `PDS.md` (`20745260c7c1afb05e6b20c90ee41f598ae029fd032db861d21acfc3fda4383c`), `RULES.md` (`b49ff596451f68746460316abe00da390d4ef7ab680c941f82eaf286b2718574`), and `WEB-ANNEX.md` (`e09db667517dddfbe747509507c22f4b4117cba2358cf185c523829966cb01ce`) match `FINAL.md:401-403`. `PDS.md:6` `registry-digest: b49ff596451f`. |
| AC-3 | Pass | All five `## Writing standard (ASD-STE100)` sections match `FINAL.md:43-63` byte for byte (`exact_byte_match=True` x5). `node --test --test-concurrency=1 test/ste100.test.js`: `7/7` pass, exit `0`. |
| AC-4 | Pass | All five `Verification integrity (§15)` blocks match `FINAL.md:84-146` byte for byte (`exact_byte_match=True` x5). `test/ste100.test.js`: `7/7` pass, exit `0`. |
| AC-5 | Pass | `skills/parley-deck/SKILL.md`: `19,966` B (`<= 20,000` B, `34` B slack); both edited core spans match `FINAL.md:155-186` byte for byte. `skills/parley-design/SKILL.md`: `6,691` B (`<= 6,695` B, `4` B slack). Four design doctrine files: `6,691 + 25,594 + 23,225 + 10,022 = 65,532` B (`<= 65,536` B, `4` B slack). `node --test --test-concurrency=1 test/lean-organizer.test.js test/design-addons.test.js`: `22/22` pass, exit `0`. |
| AC-6 | Pass | `test/ste100.test.js`: `7/7` pass. `node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates`: `All 3 ticket(s) passed validation.`, exit `0`. |
| AC-7 | Pass | `ste-measure.py` across all 10 rewritten files reports `>25w = 0` and `par>6 = 0` in every file. `skills/parley-worktrees/SKILL.md` reports `198` sentences, `>20w = 0`, `>25w = 0`, `max = 19`, `par>6 = 0`, `emdash = 0`, `semi = 0`. `ste-measure.py` on `CHANGELOG.md:3-10` reports `11` sentences, `>20w = 0`, `>25w = 0`, `max = 13`, `par>6 = 0`. Manual STE check below passes. |
| AC-8 | Pass | All 11 clause maps exist, link from `IMPLEMENTATION.md`, and pass `map-check.py --list` (`1,984` rows, `0` integrity problems). Cycle-5 changes and `fixed-R06` deviation verified above. |
| AC-9 | Pass | Versions read `2.22.0 2.22.0 2.22.0 2.22.0 >=1.57.0`. `node --test --test-concurrency=2`: `406/406` pass (`0` fail). `npm run -s test:python`: `54` tests OK across `7` files (`Python 3.15.3`). `npm run -s manifest:check`: all 6 manifests `ok`, exit `0`. `find skills/parley-bidding -name __pycache__ -o -name '*.pyc'`: `0`. |

### 8. Manual ASD-STE100 check of changed prose

`PRIMARY` I counted words, sentences, voice, and instruction count manually on every changed prose line in `skills/parley-worktrees/SKILL.md` and `CHANGELOG.md`.

- `SKILL.md:L248` (comment 1): 1 procedural sentence (`11` words, `<= 20`), imperative, active voice, one instruction.
- `SKILL.md:L249` (comment 2): 2 procedural sentences (`5` words and `9` words, `<= 20`), imperative, active voice.
  Sentence 2 pairs two closely coupled stop actions (`stop and keep both branches`) as signed in `review/consensus.md:145`.
- `SKILL.md:L256` (blockquote paragraph 1): 4 procedural sentences after `**Branch deletion.**` (`<= 6` sentences), all active imperative:
  Sentence 1 has `5` prose words (`9` raw, `<= 20`). Sentence 2 has `5` words (`<= 20`).
  Sentence 3 has `14` words (`<= 20`). Sentence 4 has `13` words (`<= 20`, one conditional choice).
- `SKILL.md:L258` (blockquote paragraph 2): 4 sentences (`<= 6` sentences), all active voice:
  Sentence 1 has `12` prose words (`14` raw, descriptive `<= 25`). Sentence 2 has `16` prose words (`18` raw, descriptive `<= 25`).
  Sentence 3 has `18` words (descriptive `<= 25`). Sentence 4 has `13` prose words (`17` raw, procedural `<= 20`, imperative).
- `SKILL.md:L422` (inline comment in code table): `# -d checks upstream when set; -D only after merge verified` (concise inline code comment).
- `CHANGELOG.md:L10`: 2 descriptive sentences (`13` prose / `15` raw words, and `11` prose / `13` raw words).
  Both stay within `25` words and use active voice, simple present, zero `-ing` verbs, zero em-dashes, and zero semicolons.

### 9. Carry-forward byte-identity check (`6bbf452` vs. `6cdc6ed` and `2e246de` vs. `e46c068`)

`PRIMARY` I compared `git ls-tree -r 6bbf452` against `git ls-tree -r 6cdc6ed` in the skill worktree (`242` tracked files in each commit).
Exactly `3` tracked files differ (`CHANGELOG.md`, `skills/parley-worktrees/SKILL.md`, `skills/parley-worktrees/parley-addon.json`).
All `239` other tracked files keep identical Git blob hashes at `6bbf452` and `6cdc6ed`.
That unchanged set includes the 9 other rewritten files, `skills/parley-deck/SKILL.md`, all 5 other `parley-addon.json` manifests, all frozen files, `package.json`, `package-lock.json`, `README.md`, and `test/ste100.test.js`.

`PRIMARY` Inside `skills/parley-worktrees/SKILL.md`, lines `1-247`, `257-418` (`259-420` at `6cdc6ed`), and `420-422` (`423-425` at `6cdc6ed`) are byte-identical to `6bbf452`.
Inside `rule-maps/`, 10 of 11 clause maps are byte-identical between `2e246de` and `e46c068`.
In `rule-maps/worktrees.md`, 377 of 387 rows keep identical text, with 170 line-number shifts only.
Under `review/consensus.md:513`, round-05 results carry forward for all untouched files and unchanged rows.

### 10. Closure of round-06 findings

`PRIMARY` Both findings from `review/round-06/hermes-1.md` are closed:

| Round-06 finding | Severity | Status | Evidence (`PRIMARY`) |
| --- | --- | --- | --- |
| `parley-worktrees` cleanup relies on `git branch -d` as merge proof after `git push -u`, allowing loss of unmerged work | `MAJOR` | **Closed** | `skills/parley-worktrees/SKILL.md:248-258,421-422` matches `review/consensus.md` (blob `19e288f1909ad58196ceac8bc89950b7fa8518e5`). All 4 non-`ahead` cases pass step and script modes on Git `2.56.1` and Apple Git `2.54.0` with zero ref loss on unmerged branches. `Quick reference` deletes no remote branch. Manifest, clause map (`10` `fixed-R06` rows), and restriction/modal records verified. |
| `CHANGELOG.md` `2.22.0` entry has a stale date (`2026-12-11`) and omits the branch-deletion fix | `MINOR` | **Closed** | `CHANGELOG.md:3-10` (`086dbc29d1b9b797b735ee60f8d76d4bb8827123`) matches `review/consensus.md:226-233` byte for byte (`## 2.22.0 (2026-12-12)` plus the new branch-deletion bullet). |

## Findings

### [CRITICAL] None

No critical findings.

### [MAJOR] None

No major findings.

### [MINOR] None

No minor findings.

### [NIT] None

No nit findings.

## Advisory notes (non-blocking, Appendix B and editorial)

1. `IMPLEMENTATION.md:4290,4299-4301` commit-list summary: under `Final deck commit` (`e46c068`), the bullet list omits `tools/cycle5-update-restriction-screen.py`, which also received a one-line alignment edit in `e46c068`.
   Under `cbbbe56`, the bullet for `tools/cleanup-cases.py` and `tools/screen-quotes-check.py` notes they were "also in earlier facilitator commits".
   Commits `4425038` and `2e246de` added those two files, and `cbbbe56` did not touch them.
   Neither note affects skill content, evidence integrity, or acceptance criteria.
2. ASD-STE100 style note (`skills/parley-worktrees/SKILL.md:249`): `On a non-zero exit, stop and keep both branches.` combines two coupled imperatives (`stop` and `keep`) in one 9-word sentence.
   This matches the signed consensus text (`review/consensus.md:145`) and is advisory only.

## What this round did not check

- ASD-STE100 Issue 9 copyrighted dictionary: I did not consult the copyrighted ASD-STE100 Issue 9 dictionary.
  Prose checks stay limited to Appendix B working rules, advisory `ste-measure.py`, and manual counts.
- Other shell examples across all six skills: I did not run shell examples outside `§3.8` and `Quick reference` cleanup.
  Sections `§3.1–§3.6`, `§3.9`, `§6.1`, optional `§3.2` cleanup, and snippets in the other five skills defer to `addon-skills-shell-examples-audit`.
- Remote-ahead (`ahead`) remediation: I reproduced `ahead` on Git `2.56.1` and Apple Git `2.54.0` and confirmed the documented behavior.
  Section `§3.8` deletes the remote branch with an unfetched commit, while `Quick reference` keeps the remote branch.
  Fixing `ahead` defers to `addon-skills-shell-examples-audit` per the owner ruling and signed consensus.
- Re-reading untouched files from round 05: per `review/consensus.md:513`, I verified byte-identity across all `239` untouched skill files and all `10` untouched rule maps.
  I carried forward round-05 semantic results without re-auditing unchanged prose.
- Post-review release channels (AC-10a to AC-10e): GitHub release assets, npm, Homebrew, WinGet, and local runtime installs remain out of scope for round 07.
  They belong to the post-review release phase.

## Open questions

None.

## Verdict

**Zero findings that need a fix.**
Both round-06 findings are closed, and all AC-1 through AC-9 checks pass at `6cdc6ed` (`e46c068`).
Fix-up cycle 5 stays within the owner ruling and signed consensus.
