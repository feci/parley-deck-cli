---
agent: hermes-1
idea: addon-skills-ste100-alignment
review-round: 5
date: 2026-12-11
reviewed-commit: 6bbf452693424d431d9b68c7c019d2d56b7e9b29
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
prior-candidate: 210bfc5edd834ccd29ac5c0420d46ef17273e2a2
deck-commit: fe2bcc2c36a2e70a51569fdc9a1812f611235b61
responding-to:
  - parley-deck/ideas/addon-skills-ste100-alignment/review/round-04/hermes-1.md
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

Commit `6bbf452` and deck commit `fe2bcc2` close both round-04 findings.
They apply all ten agreed cycle-4 fixes byte for byte.
Every changed skill line matches its base rule at `47f0215`.
Every changed map row and screen disposition verifies, and AC-1 through AC-9 pass.
Independent checks found zero defects that require a fix.

## Refutation attempts

`PRIMARY` Before I ran the evidence script, `uptime` returned `load averages: 3.16 2.98 3.34` and `memory_pressure` returned `48%` free.
`sysctl vm.swapusage` returned `used = 10998.38M`.
I ran `PATH="/opt/homebrew/bin:$PATH" sh ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/ac-evidence.sh > /tmp/ac-evidence-review-05.txt 2>&1` once in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill`.
The script exited 0. I started no other heavy job while it ran.

### Comparison with facilitator evidence (`ac-evidence-6bbf452.txt`)

`PRIMARY` I ran `diff -u /Users/tomasfecko/AI_WORKSPACE/parley-deck/runs-handoff/addons-ste100-2026-12-11/ac-evidence-6bbf452.txt /tmp/ac-evidence-review-05.txt`.
Every file SHA-256 hash, byte count, template validation line, and `ste-measure.py` row matched byte for byte.
Every Node test total, Python 3.15 total, manifest hash, cache count, and `map-check.py` row matched byte for byte.
The diff showed three metadata or timing differences:

1. `deck HEAD`: the facilitator file shows `9a3b1e55bd49f31fb73bc8d53f511085dfbe1cc7`. My run shows `fe2bcc2c36a2e70a51569fdc9a1812f611235b61`, after the cycle-4 map, `IMPLEMENTATION.md`, and screen commits.
2. `date`: the facilitator file shows `2026-12-11T13:07:33Z`. My run shows `2026-12-11T13:08:58Z`.
3. `test/ste100.test.js` timing: the facilitator file shows `0.190541ms` and `duration_ms 113.885541`. My run shows `0.174ms` and `duration_ms 104.980042`.

### 1. Skill diff (`210bfc5..6bbf452`) against `review/consensus.md` and base (`47f0215`)

`PRIMARY` I ran `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill diff --stat 210bfc5 6bbf452` and `git diff 210bfc5 6bbf452`.
The diff changes 6 files (`16` insertions, `16` deletions).
It edits 3 Markdown skill files (`10` changed lines) and 3 regenerated `parley-addon.json` manifests (`6` changed lines).
I applied only the 11 consensus text replacements from `review/consensus.md` to the `210bfc5` files in Python.
The output matched `git show 6bbf452:<path>` byte for byte for all three skill files.
Zero unapproved lines changed in any skill file.

`PRIMARY` I verified every SHA-256 entry in all three regenerated manifests against `git show 6bbf452:<path>`.
All three manifests had `0` file-hash mismatches:

- `skills/parley-design-check/parley-addon.json` (`126` files): `SKILL.md` is `sha256:8daa928a5566ed2296b8fd2e1a52f6b2b48dcd5bf4f39432e1a9ce4ce6350eee`. `aggregate` is `sha256:c1471e8e450b388d31e229440cfb39c095b85b8d3ea13b3e2f0f00be2045ce3f`.
- `skills/parley-tracker/parley-addon.json` (`8` files): `SKILL.md` is `sha256:9638a32c511acfcccd8bf4a01eb27e9598c0527d53ba8f45d7216ccd34cb6c54`. `aggregate` is `sha256:b8f79b4a3d93ba36728df984eeeee6c17270fe382a737e8b832d4a8a0707ca8c`.
- `skills/parley-worktrees/parley-addon.json` (`1` file): `SKILL.md` is `sha256:fe199652cb449073c0e7a042ee4fc62c5a312f3b024438ad130e9172333a27ca`. `aggregate` is `sha256:968e316574455d281a920056c4cc608d782311be0b1df62e1afad41fac0e6b6d`.

`PRIMARY` For each of the 10 changed skill lines, I read the full base paragraph at `47f0215` and candidate paragraph at `6bbf452`.
I also read the three cited passages in frozen `skills/parley-design/references/PDS.md` (`L60-65`, `L310-314`, `L459-464`).
Each changed line states the base rule and no more than the base rule across actor, target, condition, and consequence:

| # | Consensus item | File and line (`6bbf452`) | Base (`47f0215`) | Consensus match and base comparison (`PRIMARY`) |
| --- | --- | --- | --- | --- |
| 1 | Token interpretation (`design-check-104`) | `skills/parley-design-check/SKILL.md:89` | `B:L110-113` | Exact match with `consensus.md:115`. Restores `A pass may interpret` permission. Keeps boundary prohibition and adds no rule. |
| 2 | Advisory note 1 and modal (`design-check-233`) | `skills/parley-design-check/SKILL.md:159` | `B:L244-247` | Exact match with `consensus.md:63,119`. Names `PDS §8 rule 2` (`PDS.md:459-464`) and restores `can verify` limit. Adds no rule. |
| 3 | Effect budget (`design-check-271`) | `skills/parley-design-check/SKILL.md:185` | `B:L290-291` | Exact match with `consensus.md:120`. Restores unique-approximation scope (`only case`). Adds no rule. |
| 4 | Advisory note 1 (`design-check-282`) | `skills/parley-design-check/SKILL.md:193` | `B:L305-306` | Exact match with `consensus.md:64`. Names `PDS §1` (`PDS.md:60-65`) for round-filename authorship. Adds no rule. |
| 5 | Advisory note 1 (`design-check-341`) | `skills/parley-design-check/SKILL.md:215` | `B:L338-341` | Exact match with `consensus.md:65`. Names `PDS §3` (`PDS.md:310-314`) for canonical gate message format. States exact output can differ. Adds no rule. |
| 6 | Missing tracker values (`tracker-118`) | `skills/parley-tracker/SKILL.md:121` | `B:L144-149` | Exact match with `consensus.md:127`. Retains required-slot rule (`B:L144-148`) and restores `Prefer an explicit` preference (`B:L149`). Adds no rule. |
| 7 | Tracker placeholders (`tracker-174`) | `skills/parley-tracker/SKILL.md:176` | `B:L228-230` | Exact match with `consensus.md:128`. Keeps placeholder removal and restores `a slot may contain` alternative. Adds no rule. |
| 8 | Worktree isolation (`worktrees-015..018`) | `skills/parley-worktrees/SKILL.md:18` | `B:L22-26`, `B:L234-235` | Exact match with `consensus.md:133`. Describes the procedure and effects. Names the integration branch owner and test order from `B:L234-235`. Adds no rule. |
| 9 | Branch deletion (`worktrees-213..216`) | `skills/parley-worktrees/SKILL.md:256` | `B:L291-299` | Exact match with `consensus.md:135`. Restores `prefer git branch -d`, merge target `integration/<slug>`, and usual failure. `C:L258` keeps `-D` checks. Adds no rule. |
| 10 | Finding 2 version statement (`worktrees-370`) | `skills/parley-worktrees/SKILL.md:401` | `B:L507-510` | Exact match with `consensus.md:42`. Removes false version-history claim and aligns with F2 (`2.22.0`). Keeps core-independence meaning and adds no rule. |

### 2. Round-04 findings closure

`PRIMARY` Commits `6bbf452` and `fe2bcc2` close both round-04 `NIT` findings and both cycle-4 map-check defects:

| Round-04 item | Status | Verification (`PRIMARY`) |
| --- | --- | --- |
| Finding 1 [NIT] Truncated `bidding-136` quote | Closed | `rule-maps/bidding.md:158` matches `review/consensus.md:29` byte for byte (`C:L133 <code>Such a change reopens affected workstreams.</code>`). |
| Finding 2 [NIT] Stale version claim (`worktrees-370`) | Closed | `skills/parley-worktrees/SKILL.md:401` matches `review/consensus.md:42` byte for byte. Map, screen, and manifest match. |
| Map check (`design-check-307`, `design-check-312`) | Closed | `rule-maps/design-check.md` matches `review/consensus.md:52-53` byte for byte. `map-check.py --list` reports `0` fragment quotes. |
| Advisory note 1 (PDS citations) | Closed | `skills/parley-design-check/SKILL.md:159, 193, 215` match `review/consensus.md:63-65` byte for byte. |
| Advisory notes 2, 3, 4 | Disposed | Kept as signed in `review/consensus.md:93-95`. |

### 3. Clause-map diff (`9a3b1e5..fe2bcc2`) and byte-identical carry-forward check

`PRIMARY` I ran `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100 diff 9a3b1e5 HEAD -- parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/`.
The diff modifies 5 files (`100` insertions, `40` deletions): `bidding.md`, `design-check.md`, `tracker.md`, `worktrees.md`, and `restriction-screen.md`.
All 11 clause maps (`1,984` total rows) match `git rev-parse 6bbf452:<path>` in their header blob hashes.
All 12 section blob hashes in `rule-maps/restriction-screen.md` also match `git rev-parse 6bbf452:<path>`.
Every `Status` value across all 11 maps belongs to the allowed vocabulary in `FINAL.md:274-275`.

`PRIMARY` I ran `python3 -I parley-deck/ideas/addon-skills-ste100-alignment/tools/map-check.py ../addons-ste100-skill 47f0215 HEAD parley-deck/ideas/addon-skills-ste100-alignment/rule-maps --list`.
It exited 0 with `fragment-cand-quotes=0` and `TOTAL integrity problems (mismatches + unparsed + fragment quotes + uncovered changed lines): 0`.

`PRIMARY` Exactly `17` clause-map rows changed between `9a3b1e5` and `fe2bcc2`:

- `rule-maps/bidding.md` (`1` row): `bidding-136` (`C:L133`). Complete sentence (`43` chars), exact consensus match.
- `rule-maps/design-check.md` (`7` rows): `design-check-104` (`C:L89`), `design-check-233` (`C:L159`), `design-check-271` (`C:L185`), `design-check-282` (`C:L193`), `design-check-307` (`C:L206`), `design-check-312` (`C:L207`), `design-check-341` (`C:L215`). Every quote is a complete clause or table cell with an exact locator and zero fragments.
- `rule-maps/tracker.md` (`2` rows): `tracker-118` (`C:L121`), `tracker-174` (`C:L176`). Complete sentences with exact locators and zero fragments.
- `rule-maps/worktrees.md` (`7` rows): `worktrees-015`, `worktrees-017`, `worktrees-018` (`C:L18`); `worktrees-213`, `worktrees-215`, `worktrees-216` (`C:L256`); `worktrees-370` (`C:L401`). Complete sentences with exact locators and zero fragments. Row `worktrees-216` updates its description for the preferred method and keeps its exact `C:L256` quote (`review/consensus.md:74`).

`PRIMARY` I checked all other `1,967` unchanged clause-map rows in Python against `210bfc5` and `6bbf452`.
Every one of those `1,967` map rows is byte-identical between `9a3b1e5` and `fe2bcc2`.
Each base quote and candidate quote exists byte-identically at both `210bfc5` and `6bbf452`.
Twenty of those `1,967` rows sit on lines where another sentence changed in cycle 4.
I confirmed that each quoted sentence stays byte-identical at `210bfc5` and `6bbf452` and keeps its base meaning:

- `design-check.md` (`11` rows): `design-check-102`, `103`, `234`, `235`, `270`, `281`, `283`, `338`, `339`, `340`, `381`.
- `tracker.md` (`6` rows): `tracker-115`, `116`, `117`, `119`, `173`, `175`.
- `worktrees.md` (`3` rows): `worktrees-016`, `214`, `369`.

`PRIMARY` For the `720` round-04 inventoried rows, `10` changed in cycle 4 and passed recheck above.
Another `13` sit on shared changed lines with byte-identical quotes.
The other `697` rows have byte-identical map rows and full candidate lines at `210bfc5` and `6bbf452`.
Those unchanged rows keep their round-04 `same` result.

### 4. Modal, restriction (`--tier2`), and token screens at `6bbf452`

`PRIMARY` I ran all three screens independently at `6bbf452`.
I compared each output with `diff -u` against the committed files in `tools/`:

- `modal-screen.py rule-maps`: exited `0`, `TOTAL groups: 20`. Byte-identical (`diff` exit `0`) to `tools/modal-screen-6bbf452.txt`. Six of the `26` round-04 groups cleared after repair (`design-check-102..104`, `design-check-233`, `design-check-270..271`, `tracker-118`, `tracker-173..174`, `worktrees-215`). Zero new groups appeared.
- `restriction-screen.py rule-maps --tier2`: exited `0`, `TOTAL tier-1 groups: 118; tier-2 groups: 50` (`168` live groups). Byte-identical (`diff` exit `0`) to `tools/restriction-screen-6bbf452.txt`. One group joined (`T1 ALL design-check-102..design-check-104`, after `Each pass` became `A pass`). One group cleared (`T2 NEG worktrees-215`, after `"not fully merged"` restored `usually fails`).
- `token-screen.py ../addons-ste100-skill 47f0215 6bbf452 rule-maps`: exited `0`, `TOTAL entries: 41`. Byte-identical (`diff` exit `0`) to `tools/token-screen-6bbf452.txt`. Entry `NEW-NUM C:L159 8` cleared because `Section 8 rule 2` became `PDS §8 rule 2`.

`PRIMARY` I audited `rule-maps/restriction-screen.md` in Python against `6bbf452` and the live screen outputs:

- All `195` historical restriction entries from `9a3b1e5` stay present (`0` missing).
- One new entry (`T1 ALL design-check-102..design-check-104`, line 312) raises the recorded total to `196`.
- All `196` restriction entries have `0` quote or locator errors against `6bbf452`.
- All `168` live entries from `restriction-screen.py --tier2` have a disposition (`0` undisposed).
- All `20` live entries from `modal-screen.py` have a disposition in the 26-row modal table (`0` undisposed).
- `worktrees-015..worktrees-018` stays flagged only because base `B:L22` quotes `"agents can use worktrees"` in a rejected contrast. `C:L18` states the descriptive procedure and test order accurately.
- Every stale cycle-3 phrase from the 10 edited skill lines disappeared from `rule-maps/restriction-screen.md` (`0` stale quotes found).

`PRIMARY` I checked all `26` modal dispositions in `rule-maps/restriction-screen.md:324-349`.
I read the complete base sentences at `47f0215` and complete candidate paragraphs at `6bbf452`.
Every disposition (`7` `repaired`, `12` `kept`, `7` `rationale`) matches `review/consensus.md` and the source text:

| # | Modal group | Class | B / C lines | Recorded disposition | Verification against `47f0215` and `6bbf452` (`PRIMARY`) |
| --- | --- | --- | --- | --- | --- |
| 1 | `design-check-010` | PERMIT | 16–18 / 14 | `rationale` | Valid. Base explains why no vendored schema prevents upstream drift. `C:L14` keeps the structural-check rule. |
| 2 | `design-check-046..design-check-047` | PERMIT | 49–51 / 54 | `kept` | Valid. `Supply files or directories.` keeps both input types optional. |
| 3 | `design-check-095..design-check-099` | PERMIT | 102–108 / 87 | `rationale` | Valid. `can disagree` describes the historical scanner bug. `C:L87` keeps the full example. |
| 4 | `design-check-102..design-check-104` | PERMIT | 110–113 / 89 | `repaired` | Valid. `C:L89` restores `A pass may interpret` and clears the screen. |
| 5 | `design-check-127` | PERMIT | 136–140 / 99–103 | `rationale` | Valid. `could not read` defines the unreadable condition. `C:L99,101` keep conditions and report entry. |
| 6 | `design-check-132..design-check-133` | PERMIT | 143–144 / 102 | `kept` | Valid. Mandatory `UNJUDGEABLE` excludes a pass and leaves L3 unverified. |
| 7 | `design-check-218..design-check-220` | PERMIT | 223 / 152 | `rationale` | Valid. `nobody can read` describes the unreadable file. `C:L152` keeps reporting and non-omission rules. |
| 8 | `design-check-233` | PERMIT | 244–247 / 159 | `repaired` | Valid. `C:L159` restores `can verify` and `PDS §8 rule 2`, clearing the screen. |
| 9 | `design-check-270..design-check-271` | PERMIT | 290–291 / 185 | `repaired` | Valid. `C:L185` restores `the only case` and `can compute`, clearing the screen. |
| 10 | `design-031` | PERMIT | 26–28 / 32 | `kept` | Valid. `Greenfield work requires the full process.` keeps the fast-path ban. |
| 11 | `design-065..design-067` | PERMIT | 72–73 / 55 | `rationale` | Valid. `can be cited` explains why rules have names. `C:L55` keeps that purpose (`lets readers`). |
| 12 | `tracker-epic-042` | PERMIT | 48 / 38 | `kept` | Valid. Base requires disjoint `files` sets. Parallel work stays optional. |
| 13 | `tracker-story-027..tracker-story-029` | PERMIT | 31–33 / 27–29 | `kept` | Valid. Matches exact F6 text in `FINAL.md:215-217`. |
| 14 | `tracker-029` | PERMIT | 36–39 / 24 | `kept` | Valid. `cannot silently change a requirement` keeps the base prohibition. |
| 15 | `tracker-051` | PERMIT | 51–52 / 45 | `rationale` | Valid. `can be split` gives rationale for explicit `files` boundaries. `C:L45` keeps `to avoid collisions`. |
| 16 | `tracker-118` | RECOMMEND | 144–149 / 121 | `repaired` | Valid. `C:L121` restores `Prefer an explicit` preference, clearing the screen. |
| 17 | `tracker-173..tracker-174` | PERMIT | 228–230 / 176 | `repaired` | Valid. `C:L176` restores `may contain`, clearing the screen. |
| 18 | `tracker-191..tracker-192` | PERMIT | 252–259 / 187 | `kept` | Valid. `C:L187` keeps sibling-ticket resolution and single-file syntax limit. |
| 19 | `tracker-240` | PERMIT | 303–307 / 222 | `kept` | Valid. Base `B:L303-304` already mandates disjoint `files` sets. Parallel work remains optional. |
| 20 | `worktrees-002..worktrees-003` | PERMIT | 3–6 / 3–6 | `kept` | Valid. Frontmatter lines 3–6 are byte-identical in `47f0215` and `6bbf452`. |
| 21 | `worktrees-013..worktrees-014` | PERMIT | 17–20 / 16 | `kept` | Valid. `C:L16` keeps concurrent session support. `C:L18` states isolation effects. |
| 22 | `worktrees-015..worktrees-018` | PERMIT | 22–26 / 18 | `repaired` | Valid. `C:L18` describes the branch, worktree, and file-boundary discipline, isolation, and test order. |
| 23 | `worktrees-208` | PERMIT | 283–286 / 248–251 | `kept` | Valid. Comment lines `C:L248-249` are byte-identical to `B:L283-284` (`so -d can confirm`). |
| 24 | `worktrees-215` | RECOMMEND | 292–299 / 256–258 | `repaired` | Valid. `C:L256` restores `prefer` and `usually fails`, clearing both modal and T2 restriction flags. |
| 25 | `worktrees-278` | PERMIT | 386–387 / 321 | `kept` | Valid. `C:L321` preserves zero-conflict guarantee for disjoint sets and caveat for intersecting sets. |
| 26 | `worktrees-361` | RECOMMEND | 493–496 / 393–395 | `rationale` | Valid. `should say` described a hypothetical core seam. F3 keeps worktree rules in the add-on. |

### 5. Acceptance criteria AC-1 to AC-9 at `6bbf452`

Every hash, byte count, and test total below comes verbatim from `/tmp/ac-evidence-review-05.txt`.

- **AC-1 (Protocol copies and `recommendedCli`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:9-13` and `:45-47`:

```text
$ shasum -a 256 skills/parley-deck/references/COOPERATION.md ../addons-ste100/parley-deck/COOPERATION.md ../addons-ste100/internal/protocol/defaults/COOPERATION.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  skills/parley-deck/references/COOPERATION.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  ../addons-ste100/parley-deck/COOPERATION.md
a89e3c55fcd4754892868fa67cb44ba145200eba2dd1bfd2222186b53d7a3fd4  ../addons-ste100/internal/protocol/defaults/COOPERATION.md
[exit 0]

$ node -e 'const p=require("./package.json"),l=require("./package-lock.json"),c=require("./skills/parley-deck/references/compatibility.json"); console.log(p.version,l.version,l.packages[""].version,c.skillVersion,c.recommendedCli)'
2.22.0 2.22.0 2.22.0 2.22.0 >=1.57.0
[exit 0]
```

  All three SHA-256 hashes match `FINAL.md:404-406`. `recommendedCli` equals `>=1.57.0`.

- **AC-2 (Frozen design references and `registry-digest`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:15-26`:

```text
$ shasum -a 256 skills/parley-design/references/PDS.md skills/parley-design/references/RULES.md skills/parley-design/references/WEB-ANNEX.md
20745260c7c1afb05e6b20c90ee41f598ae029fd032db861d21acfc3fda4383c  skills/parley-design/references/PDS.md
b49ff596451f68746460316abe00da390d4ef7ab680c941f82eaf286b2718574  skills/parley-design/references/RULES.md
e09db667517dddfbe747509507c22f4b4117cba2358cf185c523829966cb01ce  skills/parley-design/references/WEB-ANNEX.md
[exit 0]

$ grep -n registry-digest skills/parley-design/references/PDS.md
6:registry-digest: b49ff596451f
273:| `implements` / `registry-digest` | `PDS/1.0`; digest of the registry read (§11 rule 3). |
282:registry-digest: 9f2c41ab77de
504:3. **Digest maintenance.** `registry-digest` is the first twelve hex characters of sha256
[exit 0]
```

  All three hashes match `FINAL.md:401-403`. Line 6 of `PDS.md` retains `registry-digest: b49ff596451f`.

- **AC-3 and AC-4 (Writing sections, §15 blocks, and `test/ste100.test.js`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:71-81`:

```text
$ node --test --test-concurrency=1 test/ste100.test.js 2>&1 | tail -9
✔ bidding uses a neutral trigger and worktrees uses the package version (0.174ms)
ℹ tests 7
ℹ suites 0
ℹ pass 7
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 104.980042
[exit 0]
```

  `PRIMARY` I checked all five writing sections, all five §15 blocks, both core spans, and the E3b paragraph against `FINAL.md`.
  The Python check over `git show 6bbf452:<path>` matched every block byte for byte.
  It also reconstructed `skills/parley-deck/SKILL.md` exactly from `47f0215` plus the two `FINAL.md` spans:

```text
WRITING skills/parley-design/SKILL.md: match=True bytes=715
WRITING skills/parley-design-check/SKILL.md: match=True bytes=691
WRITING skills/parley-tracker/SKILL.md: match=True bytes=820
WRITING skills/parley-worktrees/SKILL.md: match=True bytes=699
WRITING skills/parley-bidding/SKILL.md: match=True bytes=857
VERIF   skills/parley-design/SKILL.md: match=True (eof_or_nl=True) bytes=527
VERIF   skills/parley-design-check/SKILL.md: match=True (eof_or_nl=True) bytes=500
VERIF   skills/parley-bidding/SKILL.md: match=True (eof_or_nl=True) bytes=733
VERIF   skills/parley-tracker/SKILL.md: match=True (eof_or_nl=True) bytes=429
VERIF   skills/parley-worktrees/SKILL.md: match=True (eof_or_nl=True) bytes=382
CORE File Ownership Model: match=True bytes=1011
CORE Companion Add-Ons: match=True bytes=361
CORE exact reconstruction from 47f0215 + 2 FINAL.md spans: match=True
E3b in bidding SKILL.md: True; in parley-integration.md: True
```

- **AC-5 (Byte budgets and core edits: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:28-43`:

```text
$ wc -c skills/parley-deck/SKILL.md skills/parley-design/SKILL.md skills/parley-design/references/PDS.md skills/parley-design/references/RULES.md skills/parley-design/references/WEB-ANNEX.md
   19966 skills/parley-deck/SKILL.md
    6691 skills/parley-design/SKILL.md
   25594 skills/parley-design/references/PDS.md
   23225 skills/parley-design/references/RULES.md
   10022 skills/parley-design/references/WEB-ANNEX.md
   85498 total
[exit 0]

$ wc -c skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md
   22267 skills/parley-design-check/SKILL.md
   19366 skills/parley-tracker/SKILL.md
   23392 skills/parley-worktrees/SKILL.md
   14418 skills/parley-bidding/SKILL.md
   79443 total
[exit 0]
```

  `skills/parley-design/SKILL.md` uses `6,691` B (`<= 6,695` B; 4 B slack).
  The four design doctrine files total `65,532` B (`<= 65,536` B; 4 B slack).
  Core `skills/parley-deck/SKILL.md` uses `19,966` B (`<= 20,000` B; 34 B slack).

- **AC-6 (F1 to F7, Observation 2, and strict validation: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:49-55`:

```text
$ node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates 2>&1 | sed 's|.*/skills/|skills/|'
skills/parley-tracker/templates/epic.md
skills/parley-tracker/templates/story.md
skills/parley-tracker/templates/subtask.md

All 3 ticket(s) passed validation.
[exit 0]
```

  `PRIMARY` I verified F1 through F7 and Observation 2 against `FINAL.md:194-240` at `6bbf452` via Python over `git show 6bbf452:<path>`.
  F1 keeps the neutral trigger without `Codex` in frontmatter, and F2 omits `version:` from `parley-worktrees`.
  F3 keeps the exact introductions in `parley-worktrees`, `parley-tracker`, and `epic.md`.
  F4 keeps the exact protocol reference in `parley-worktrees`, and F5 keeps the exact two-command notice twice in `parley-tracker`.
  F6 keeps the exact `story.md` title and H1, F7 matches all five §15 blocks, and Observation 2 keeps the exact refusal sentence.

  `test/ste100.test.js` passes all 7 tests, and `validate.js --strict --dir` passes all 3 templates with exit 0.

- **AC-7 (Advisory `ste-measure.py` and STE check on changed prose: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:57-69`:

```text
$ python3 -I ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md
file                                                        sent  >20w  >25w  %>25  max par>6 emdash  semi  pass ing/100w
skills/parley-design/SKILL.md                                 84     0     0     0   19     0      0     0     0      1.8
skills/parley-design-check/SKILL.md                          238     1     0     0   21     0      0     0     1      2.1
skills/parley-tracker/SKILL.md                               215     0     0     0   20     0      3     0     0      0.8
skills/parley-tracker/templates/epic.md                       43     2     0     0   23     0      4     0     0      1.5
skills/parley-tracker/templates/story.md                      52     3     0     0   24     0      3     0     1      1.8
skills/parley-tracker/templates/subtask.md                    48     1     0     0   22     0      3     0     1      2.7
skills/parley-worktrees/SKILL.md                             195     0     0     0   19     0      0     0     4      1.7
skills/parley-bidding/SKILL.md                               166     1     0     0   24     0      7    12     1      1.3
skills/parley-bidding/assets/templates/bid-book.md            16     0     0     0    7     0      0     0     0      2.4
lls/parley-bidding/assets/templates/qualification-brief.md    12     0     0     0   15     0      0     0     0      1.7
[exit 0]
```

  `PRIMARY` All ten files report `>25w = 0` and `par>6 = 0`.
  I inspected all 10 changed lines in `git diff 210bfc5 6bbf452` sentence by sentence for Appendix B rules.
  Every procedural sentence uses at most 18 words (`<= 20` words).
  The longest changed descriptive sentence is `skills/parley-design-check/SKILL.md:159`, with `21` words (`23` words with the bold lead-in, `<= 25` words).
  All other changed sentences use `5` to `17` words, and every edited paragraph uses `2` to `6` sentences.
  Every changed sentence uses active voice, permitted tenses, zero `-ing` verb forms, and at most one instruction.

- **AC-8 (Rule maps, integrity check, and screens: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:115-128`:

```text
$ python3 -I ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/map-check.py . 47f0215 HEAD ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/rule-maps
bid-book.md: path=skills/parley-bidding/assets/templates/bid-book.md rows=71 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
bidding.md: path=skills/parley-bidding/SKILL.md rows=193 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=25 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
deck.md: path=skills/parley-deck/SKILL.md rows=244 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=7 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=24/24
design-check.md: path=skills/parley-design-check/SKILL.md rows=379 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=20 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
design.md: path=skills/parley-design/SKILL.md rows=113 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=20 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
qualification-brief.md: path=skills/parley-bidding/assets/templates/qualification-brief.md rows=30 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker-epic.md: path=skills/parley-tracker/templates/epic.md rows=78 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker-story.md: path=skills/parley-tracker/templates/story.md rows=88 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker-subtask.md: path=skills/parley-tracker/templates/subtask.md rows=79 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker.md: path=skills/parley-tracker/SKILL.md rows=322 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=20 rows-without-cand=0 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
worktrees.md: path=skills/parley-worktrees/SKILL.md rows=387 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=18 rows-without-cand=1 fragment-cand-quotes=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
TOTAL integrity problems (mismatches + unparsed + fragment quotes + uncovered changed lines): 0
[exit 0]
```

  All 11 rule maps exist under `rule-maps/` and link from `IMPLEMENTATION.md`.
  `map-check.py --list` exits 0 with `0` integrity problems and `0` fragment quotes.
  All 17 cycle-4 map edits, all 26 modal dispositions, all 196 restriction entries, and all carry-forward rows pass independent verification.

- **AC-9 (Version `2.22.0`, manifests, and full suite: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-05.txt:45-47` and `:83-113`:

```text
$ node -e 'const p=require("./package.json"),l=require("./package-lock.json"),c=require("./skills/parley-deck/references/compatibility.json"); console.log(p.version,l.version,l.packages[""].version,c.skillVersion,c.recommendedCli)'
2.22.0 2.22.0 2.22.0 2.22.0 >=1.57.0
[exit 0]

$ node --test --test-concurrency=2 2>&1 | grep -E '^ℹ (tests|pass|fail|cancelled|skipped)'
ℹ tests 406
ℹ pass 406
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
[exit 0]

$ npm run -s test:python 2>&1 | tail -8
  test_adapter_validate.py: 4 tests OK
  test_bid_state.py: 20 tests OK
  test_end_to_end.py: 2 tests OK
  test_init_workspace.py: 3 tests OK
  test_linters.py: 15 tests OK
  test_manifest.py: 3 tests OK
  test_skill_structure.py: 7 tests OK
python 3.15: 54 tests OK across 7 files
[exit 0]

$ npm run -s manifest:check 2>&1
parley-bidding: ok (47 files, sha256:6c3fbe0e6f3cc922910e2c95af31d119946d3a2ed277b7f4a2660f32a62feeaa)
parley-deck: ok (11 files, sha256:d54558dc7fca11022543b91dc7943fa39ecd15e092c2ace8c303425e489e9192)
parley-design: ok (4 files, sha256:1cf3b42132026874858e598505e9fa737916face3268d155e2873b3dfdf27de1)
parley-design-check: ok (126 files, sha256:c1471e8e450b388d31e229440cfb39c095b85b8d3ea13b3e2f0f00be2045ce3f)
parley-tracker: ok (8 files, sha256:b8f79b4a3d93ba36728df984eeeee6c17270fe382a737e8b832d4a8a0707ca8c)
parley-worktrees: ok (1 files, sha256:968e316574455d281a920056c4cc608d782311be0b1df62e1afad41fac0e6b6d)
[exit 0]

$ find skills/parley-bidding -name __pycache__ -o -name '*.pyc' | wc -l
       0
[exit 0]
```

  Node ran `406` tests with `0` failures. Python `3.15.3` ran `54` tests across `7` files with `0` failures.
  All six `parley-addon.json` manifests verified. Zero `__pycache__` or `.pyc` files remain under `skills/parley-bidding`.

## Findings

None.

### [CRITICAL] None

No critical findings.

### [MAJOR] None

No major findings.

### [MINOR] None

No minor findings.

### [NIT] None

No nit findings.

## Advisory prose-style notes (Appendix B, non-blocking)

None for the cycle-4 edits.

## Open questions

None.

## Verdict

**Zero findings that need a fix.**
Commit `6bbf452` and deck commit `fe2bcc2` close both round-04 findings and apply all ten agreed cycle-4 fixes byte for byte.
All base rules stay intact, and AC-1 through AC-9 pass.
