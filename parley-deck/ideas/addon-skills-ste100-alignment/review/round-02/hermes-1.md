---
agent: hermes-1
idea: addon-skills-ste100-alignment
review-round: 2
date: 2026-12-11
reviewed-commit: 888e2bb5672862b0fd2eb9a78af88260d1f5b665
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
prior-candidate: e2e58c51e5c0007a7a3b073c6bc681fc01ccbb46
deck-commit: 8c0f35fb7827ed0363e56e0c6252bdf4ce37647b
responding-to:
  - parley-deck/ideas/addon-skills-ste100-alignment/review/round-01/hermes-1.md
  - parley-deck/ideas/addon-skills-ste100-alignment/review/consensus.md
  - parley-deck/ideas/addon-skills-ste100-alignment/IMPLEMENTATION.md
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

`PRIMARY` I ran `parley protocol packet --dir /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100 --phase 6 --track deliberation --idea addon-skills-ste100-alignment --json`.
I read the file at `body_path`.
The packet returned `context_mode: full`, `source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`, `packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`, and `fallback_reason: ""`.
`body_path` is `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100/.parley-runtime/protocol-packets/full-phase6-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.

## Summary

Commit `888e2bb` closes all eight agreed fixes from cycle 1 with zero deviations from `review/consensus.md`.
All five writing sections, all five §15 blocks, and both core edits match `FINAL.md` byte for byte.
The candidate passes AC-1 through AC-7 and AC-9 under Python 3.15. All 11 rule maps pass `map-check.py` with zero integrity problems.
However, the independent semantic audit found two `MINOR` restriction weakenings and one `NIT` typographic-quote defect that need fixes.

## Refutation attempts

`PRIMARY` I ran `sh ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/ac-evidence.sh > /tmp/ac-evidence-review-02.txt 2>&1` once in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill`.
Before that run, `uptime` reported `load averages: 3.69 2.97 2.84` and `memory_pressure` reported `42%` free.
`sysctl vm.swapusage` reported `used = 11120.25M` (above 8 GB).
I ran only that single bounded job and started no parallel heavy jobs.

### Comparison with facilitator evidence (`ac-evidence-888e2bb.txt`)

`PRIMARY` I ran `diff -u /Users/tomasfecko/AI_WORKSPACE/parley-deck/runs-handoff/addons-ste100-2026-12-11/ac-evidence-888e2bb.txt /tmp/ac-evidence-review-02.txt`.
Every file hash, byte count, validation line, and `ste-measure.py` row matched byte for byte.
Every Node test total, manifest hash, cache count, and `map-check.py` row also matched byte for byte.
The diff showed five environment or timestamp differences:

1. `deck HEAD`: the facilitator file shows `8a229d5ee9def0363f4a6ee1fce8a3d2fa36ecdd`. My run shows `8c0f35fb7827ed0363e56e0c6252bdf4ce37647b`, recorded after the cycle-1 `IMPLEMENTATION.md` commit.
2. `date`: the facilitator file shows `2026-12-11T11:01:34Z`. My run shows `2026-12-11T11:03:26Z`.
3. `python3`: the facilitator file shows `Python 3.15.3`. My default `PATH` resolved `/usr/bin/python3` (`Python 3.9.6`).
4. `test/ste100.test.js` duration: the facilitator file shows `0.210375ms` and `duration_ms 76.962417`. My run shows `0.182208ms` and `duration_ms 70.559291`.
5. `npm run -s test:python`: under default `PATH` (`/usr/bin/python3` 3.9.6), `run-python-tests.js` rejected the interpreter. It printed `python tests: python3 is 3.9, but the add-on declares >=3.10`.
   `ac-evidence.sh` pipes that command into `tail -8`, so `[exit 0]` came from `tail` rather than `npm`.
   I then ran `PATH="/opt/homebrew/bin:$PATH" npm run -s test:python` with `/opt/homebrew/bin/python3` (`Python 3.15.3`). That run exited 0 with 54 tests OK across 7 files. Its output matches the facilitator file verbatim.

### Acceptance criteria AC-1 to AC-9 at `888e2bb`

Every hash, byte count, and test total below comes directly from `/tmp/ac-evidence-review-02.txt` or the quoted Python 3.15 command.

- **AC-1 (Protocol copies and `recommendedCli`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:8-12` and `:44-46`:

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

- **AC-2 (Frozen design references and `registry-digest`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:14-25`:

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

- **AC-3 and AC-4 (Writing sections, §15 blocks, and `test/ste100.test.js`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:70-80`:

```text
$ node --test --test-concurrency=1 test/ste100.test.js 2>&1 | tail -9
✔ bidding uses a neutral trigger and worktrees uses the package version (0.182208ms)
ℹ tests 7
ℹ suites 0
ℹ pass 7
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 70.559291
[exit 0]
```

  `PRIMARY` I also compared all five writing sections and all five verification blocks against `FINAL.md` byte for byte.
  The Python check ran over `git show 888e2bb:<path>` and exited 0:

```text
WRITING skills/parley-design/SKILL.md: match=True bytes=715
WRITING skills/parley-design-check/SKILL.md: match=True bytes=691
WRITING skills/parley-tracker/SKILL.md: match=True bytes=820
WRITING skills/parley-worktrees/SKILL.md: match=True bytes=699
WRITING skills/parley-bidding/SKILL.md: match=True bytes=857
VERIF   skills/parley-design/SKILL.md: match=True bytes=527
VERIF   skills/parley-design-check/SKILL.md: match=True bytes=500
VERIF   skills/parley-bidding/SKILL.md: match=True bytes=733
VERIF   skills/parley-tracker/SKILL.md: match=True bytes=429
VERIF   skills/parley-worktrees/SKILL.md: match=True bytes=382
```

  Every writing section matches `FINAL.md:44-63` byte for byte up to the next heading.
  Every verification block matches `FINAL.md:85-146` byte for byte.

- **AC-5 (Byte budgets and core edits: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:27-42`:

```text
$ wc -c skills/parley-deck/SKILL.md skills/parley-design/SKILL.md skills/parley-design/references/PDS.md skills/parley-design/references/RULES.md skills/parley-design/references/WEB-ANNEX.md
   19966 skills/parley-deck/SKILL.md
    6644 skills/parley-design/SKILL.md
   25594 skills/parley-design/references/PDS.md
   23225 skills/parley-design/references/RULES.md
   10022 skills/parley-design/references/WEB-ANNEX.md
   85451 total
[exit 0]

$ wc -c skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md
   21498 skills/parley-design-check/SKILL.md
   18952 skills/parley-tracker/SKILL.md
   22909 skills/parley-worktrees/SKILL.md
   14326 skills/parley-bidding/SKILL.md
   77685 total
[exit 0]
```

  Core `skills/parley-deck/SKILL.md` uses `19,966` B (`<= 20,000` B).
  `git diff 47f0215 888e2bb -- skills/parley-deck/SKILL.md` touches only `## File Ownership Model` (1,011 B) and `## Companion Add-Ons (on demand)` (361 B). Both spans match `FINAL.md:155-187` byte for byte.
  `skills/parley-design/SKILL.md` uses `6,644` B (`<= 6,695` B), with 51 B slack.
  The four design doctrine files total `65,485` B (`6,644 + 25,594 + 23,225 + 10,022 <= 65,536` B).

- **AC-6 (F1 to F7, Observation 2, and strict validation: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:48-54`:

```text
$ node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates 2>&1 | sed 's|.*/skills/|skills/|'
skills/parley-tracker/templates/epic.md
skills/parley-tracker/templates/story.md
skills/parley-tracker/templates/subtask.md

All 3 ticket(s) passed validation.
[exit 0]
```

  Direct inspection of `git show 888e2bb:<path>` confirms F1, F2, F3, F4, and both F5 sites.
  It also confirms F6 (`story.md` title, H1, and all three `## At a glance` blocks), F7, and Observation 2.

- **AC-7 (Advisory `ste-measure.py` and manual STE check: PASS with advisory notes).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:56-68`:

```text
$ python3 -I ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md
file                                                        sent  >20w  >25w  %>25  max par>6 emdash  semi  pass ing/100w
skills/parley-design/SKILL.md                                 83     0     0     0   19     0      0     0     0      1.9
skills/parley-design-check/SKILL.md                          231     0     0     0   19     0      0     0     2      2.1
skills/parley-tracker/SKILL.md                               210     0     0     0   20     0      3     0     0      0.9
skills/parley-tracker/templates/epic.md                       43     2     0     0   23     0      4     0     0      1.5
skills/parley-tracker/templates/story.md                      52     3     0     0   23     0      3     0     1      1.8
skills/parley-tracker/templates/subtask.md                    48     1     0     0   22     0      3     0     1      3.0
skills/parley-worktrees/SKILL.md                             192     0     0     0   18     0      0     0     4      1.7
skills/parley-bidding/SKILL.md                               166     1     0     0   24     0      7    12     1      1.4
skills/parley-bidding/assets/templates/bid-book.md            16     0     0     0    7     0      0     0     0      2.4
lls/parley-bidding/assets/templates/qualification-brief.md    12     0     0     0   15     0      0     0     0      1.7
[exit 0]
```

  All ten files report `>25w = 0` and `par>6 = 0`.
  Seven sentences exceed 20 words: the verbatim 24-word E3b consent line (`skills/parley-bidding/SKILL.md:82`) and six tracker-template lines.
  Those six lines are three Gherkin criteria (`epic.md:44`, `story.md:53-54`) and three HTML-comment joins (`epic.md:26`, `story.md:26`, `subtask.md:26`).
  I reviewed all 65 Markdown diff hunks from `e2e58c5..888e2bb` manually. Zero changed sentences exceed 20 words, and zero paragraphs exceed six sentences.
  See the separate advisory STE notes below for minor style suggestions.

- **AC-8 (Rule maps and semantic audit: FAIL, three minor or nit defects found).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:107-120`:

```text
$ python3 -I ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/map-check.py . 47f0215 HEAD ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/rule-maps
bid-book.md: path=skills/parley-bidding/assets/templates/bid-book.md rows=71 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
bidding.md: path=skills/parley-bidding/SKILL.md rows=193 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=25 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
deck.md: path=skills/parley-deck/SKILL.md rows=244 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=7 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=24/24
design-check.md: path=skills/parley-design-check/SKILL.md rows=379 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=20 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
design.md: path=skills/parley-design/SKILL.md rows=113 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=20 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
qualification-brief.md: path=skills/parley-bidding/assets/templates/qualification-brief.md rows=30 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker-epic.md: path=skills/parley-tracker/templates/epic.md rows=78 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker-story.md: path=skills/parley-tracker/templates/story.md rows=88 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker-subtask.md: path=skills/parley-tracker/templates/subtask.md rows=79 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=0 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
tracker.md: path=skills/parley-tracker/SKILL.md rows=322 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=20 rows-without-cand=0 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
worktrees.md: path=skills/parley-worktrees/SKILL.md rows=387 unparsed=0 base-mismatch=0 cand-mismatch=0 rows-without-base=18 rows-without-cand=1 changed-base-lines-uncovered=0 changed-cand-lines-uncovered=0 identical-lines-uncovered=0/0
TOTAL integrity problems (mismatches + unparsed + uncovered changed lines): 0
[exit 0]
```

  All 11 maps use the exact `FINAL.md:270` header and allowed `Status` values. Each map header matches the candidate Git blob SHA-1 at `888e2bb`.
  `worktrees.md` has `rows-without-cand=1` solely for `worktrees-011` (`fixed-F2`, deleted `version: 0.1.0`).
  `deck.md` has `identical-lines-uncovered=24/24` solely for untouched headings, `name: parley-deck`, and reference bullets outside the two edited spans.
  However, the semantic audit across all 1,984 rows and the 50-sentence sample found three defects. Two are `MINOR` restriction weakenings and one is a `NIT` typographic-quote defect (Findings 1 to 3).

- **AC-9 (Version `2.22.0`, manifests, and full suite: PASS with Python 3.15).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-02.txt:44-46`, `:82-88`, and `:94-105`:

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

$ npm run -s manifest:check 2>&1
parley-bidding: ok (47 files, sha256:e7717985b682360ebb598e1b45be0a40626725c1d88e4a07e1a351488f5c4dce)
parley-deck: ok (11 files, sha256:d54558dc7fca11022543b91dc7943fa39ecd15e092c2ace8c303425e489e9192)
parley-design: ok (4 files, sha256:02300f859de29f9b381ec9eb2c56855b9f1b9256b71996ccc32f084add8bce13)
parley-design-check: ok (126 files, sha256:9ecbb31d576a9033f9a35f4a77d749d2a29bb5e269e83a431a3ae7569299d688)
parley-tracker: ok (8 files, sha256:480774e8e45527f8ffc5beaebeddfbb1df03fc45e9277c5a28833a1557785685)
parley-worktrees: ok (1 files, sha256:9182aaae19b16e5722f5f285198d29520cd21e5d27956f87206391d1d480dd13)
[exit 0]

$ find skills/parley-bidding -name __pycache__ -o -name '*.pyc' | wc -l
       0
[exit 0]
```

  `PRIMARY` Because default `PATH` had `/usr/bin/python3` (3.9.6), I ran `PATH="/opt/homebrew/bin:$PATH" npm run -s test:python` with `Python 3.15.3`:

```text
  test_adapter_validate.py: 4 tests OK
  test_bid_state.py: 20 tests OK
  test_end_to_end.py: 2 tests OK
  test_init_workspace.py: 3 tests OK
  test_linters.py: 15 tests OK
  test_manifest.py: 3 tests OK
  test_skill_structure.py: 7 tests OK
python 3.15: 54 tests OK across 7 files
py_exit=0
```

  Post-run `find skills/parley-bidding -name __pycache__ -o -name '*.pyc' | wc -l` returned `0`.

### Audit of round-01 findings and cycle-1 agreed fixes (1 to 8)

`PRIMARY` I checked `git -C ../addons-ste100-skill diff e2e58c5 888e2bb` (14 files, 100 insertions, 96 deletions).
I compared each fix against `review/consensus.md`.
All eight agreed fixes match the exact consensus text with zero deviations.
Both dismissed round-01 NITs remain closed.

| Round-01 item | Status | Verification against `review/consensus.md` and `888e2bb` (`PRIMARY`) |
| --- | --- | --- |
| Finding 1 [MAJOR] Extra fourth writing paragraph | Closed | Removed from all five add-ons (`design:24`, `design-check:28`, `tracker:38`, `worktrees:36`, `bidding:36`). All 15 extra map rows removed. All five writing sections match `FINAL.md` byte for byte. |
| Finding 2 [MAJOR] Tracker `--pull` pitfall | Closed | `skills/parley-tracker/SKILL.md:300` matches `review/consensus.md:54` byte for byte. |
| Finding 3 [MINOR] Design-check rules (5 edits) | Closed | `C:L191`, `C:L193` (new paragraph), `C:L195`, `C:L152`, `C:L89`, and `C:L204-207` (all four rows labeled `L2`) match `review/consensus.md:59-65` byte for byte. |
| Finding 4 [MINOR] Tracker and template rules (7 edits) | Closed | `tracker/SKILL.md` (`C:L193`, `C:L209`, `C:L154`, `C:L121`, `C:L287`), `epic.md:40` (new paragraph), and `subtask.md:50` match `review/consensus.md:69-77` byte for byte. |
| Finding 5 [MINOR] Bidding restrictions (4 edits) | Closed | `skills/parley-bidding/SKILL.md` (`C:L98`, `C:L54`, `C:L132`, `C:L133`) matches `review/consensus.md:84-89` byte for byte. |
| Finding 6 [MINOR] Worktree restrictions (3 edits) | Closed | `skills/parley-worktrees/SKILL.md` (`C:L22`, `C:L219` with new paragraph at `C:L221`, `C:L282`) matches `review/consensus.md:93-97` byte for byte. |
| Finding 7 [MINOR] Design core dependency | Closed | `skills/parley-design/SKILL.md:10` matches `review/consensus.md:101` byte for byte. |
| Finding 8 [NIT] Tracker section reference | Closed | `skills/parley-tracker/SKILL.md:24` matches `review/consensus.md:105` byte for byte. |
| Finding 9 [NIT] Changelog heading | Closed (dismissed) | Dismissed in `review/consensus.md:132-135`; no change required. |
| Finding 10 [NIT] Extra test tokens | Closed (dismissed) | Dismissed in `review/consensus.md:136-140`; no change required. |

### Audit of extra restriction-audit changes in `e2e58c5..888e2bb`

`PRIMARY` I inspected every other changed Markdown hunk in `git diff e2e58c5 888e2bb` against base `47f0215`.
All four changes named in `IMPLEMENTATION.md:2523-2526` accurately restore their base rules:

1. **Effect budget per stylesheet (`skills/parley-design-check/SKILL.md:185` vs `B:L290-291`).**
   Base says `One stylesheet is one surface for the effect budget.`
   `e2e58c5` inverted that rule to `The effect budget uses one stylesheet per surface.`
   `888e2bb` restores `For the effect budget, the checker treats each stylesheet as one surface.` That restores the exact base limit and actor.
2. **Story template stop rule (`skills/parley-tracker/templates/story.md:49` vs `B:L63-64`).**
   Base says `if any required endpoint, schema, UX state, or error behaviour is missing, stop and ask`.
   `e2e58c5` omitted `required`.
   `888e2bb` restores `If a required endpoint, schema, UX state, or error behaviour is missing, stop.` That restores the exact base condition.
3. **Qualification brief hard gates (`skills/parley-bidding/assets/templates/qualification-brief.md:12-16` vs `B:L12-16`).**
   Base states hard-gate assertions (`Mandatory evidence available by deadline`, and four peers).
   `e2e58c5` weakened those five items to `Check ...`.
   `888e2bb` restores `Confirm ...` on all five items, which aligns with line 11 and the hard-gate semantics.
4. **Epic completion (`skills/parley-tracker/SKILL.md:195` vs `B:L270-271`).**
   Base says `non-goals respected (no scope-creep commits in the diff).`
   `888e2bb` matches `review/consensus.md:118` verbatim: `The epic cannot be complete if its diff contains a commit outside the stated scope.`

All other non-consensus hunks in `e2e58c5..888e2bb` restore base restrictions without rule additions or actor, condition, or limit drift:

- `skills/parley-design-check/SKILL.md` (part 1): `C:L68` (`B:L69-70`), `C:L97` (`B:L129-133`), `C:L109-111` (`B:L159-162`), `C:L129` (`B:L195`), `C:L143` (`B:L214`), `C:L148` (`B:L219`).
- `skills/parley-design-check/SKILL.md` (part 2): `C:L150` (`B:L221`), `C:L184` (`B:L302-303`), `C:L199` (`B:L314-318`), `C:L204` (`B:L323`), `C:L211` (`B:L330`).
- `skills/parley-design/SKILL.md`: `C:L39` (`B:L38-39`), `C:L40` (`B:L40`), `C:L51` (`B:L62`), `C:L53` (`B:L70`).
- `skills/parley-tracker/SKILL.md`: `C:L77-79` (`B:L87-91`), `C:L156` (`B:L199-201`), `C:L222-223` (`B:L304-312`), `C:L227-228` (`B:L316-318`), `C:L263` (`B:L358-359`), `C:L303` (`B:L416-418`).
- `skills/parley-tracker/templates/epic.md`, `story.md`, `subtask.md`: template comments (`B:L23-27`, `story B:L69`, `subtask B:L62`), `story.md:35` (`B:L46`), `subtask.md:37` (`B:L42`), `subtask.md:45` (`B:L53`).
- `skills/parley-worktrees/SKILL.md`: `C:L48` (`B:L50`), `C:L52` (`B:L55-56`), `C:L69` (`B:L80`), `C:L93` (`B:L108`), `C:L270` (`B:L318-319`), `C:L274` (`B:L325-327`), `C:L310` (`B:L367`), `C:L384` (`B:L474`).

### Restriction audit: 50-sentence semantic sample across all 11 files

`PRIMARY` I sampled 50 base restriction sentences across all 11 files.
The sample takes 6 sentences from core `skills/parley-deck/SKILL.md` and 3 to 6 from each other file.
For each row, I compared the exact base sentence at `47f0215` with the candidate sentence at `888e2bb`.
In this sample, 48 of 50 restrictions stay intact.
Two rows weaken the base restriction (`design-check-031` and `tracker-018`, reported in Findings 1 and 2).

| # | File and rule ID | Base (`47f0215`) | Candidate (`888e2bb`) | Restriction intact? |
| --- | --- | --- | --- | --- |
| 1 | `skills/parley-deck/SKILL.md` (`deck-002`) | `B:L197` `The canonical protocol artifact must be created by the agent whose ID appears in the file path or signoff block.` | `C:L197` `The named agent writes its file or signoff.` | intact |
| 2 | `skills/parley-deck/SKILL.md` (`deck-004`) | `B:L200` ``- A participant writes only its own `round-NN/<agent-id>.md` file.`` | `C:L200` ``- Each participant writes only its own `round-NN/<agent-id>.md`.`` | intact |
| 3 | `skills/parley-deck/SKILL.md` (`deck-007`) | `B:L203` `- No agent edits another agent's file or signoff block.` | `C:L197` `Never edit another agent's file or signoff.` | intact |
| 4 | `skills/parley-deck/SKILL.md` (`deck-011`) | `B:L205` `If the CLI cannot write the file, stop and report the blocker instead of silently writing the participant file yourself.` | `C:L205` `Never write its file for it.` | intact |
| 5 | `skills/parley-deck/SKILL.md` (`deck-015`) | `B:L207` `Those helpers are not Parley Deck participants, do not satisfy the non-solo requirement, do not sign off, and do not own protocol files.` | `C:L210` `An internal helper has no participant seat, non-solo credit, file ownership, or signoff authority.` | intact |
| 6 | `skills/parley-deck/SKILL.md` (`deck-026`) | `B:L10` `The facilitator prepares directories, discovers agent capabilities, prompts agents, and verifies outputs; it must not proxy-write another participant's round, review, or signoff content as the normal path.` | `C:L10` `The facilitator prepares directories, discovers agent capabilities, prompts agents, and verifies outputs; it must not proxy-write another participant's round, review, or signoff content as the normal path.` | intact |
| 7 | `skills/parley-design/SKILL.md` (`design-008`) | `B:L13` ``Load it **alongside** `parley-deck`, never instead of it.`` | `C:L10` ``Load this skill alongside `parley-deck`. Never use it in place of `parley-deck`.`` | intact |
| 8 | `skills/parley-design/SKILL.md` (`design-031`) | `B:L28` `Greenfield work can never use the fast path.` | `C:L32` `Greenfield work requires the full process.` | intact |
| 9 | `skills/parley-design/SKILL.md` (`design-041`) | `B:L40` `- **Not as a theme catalogue.** It ships invariants, never a house look.` | `C:L40` `- Apply invariants. Never prescribe a house look.` | intact |
| 10 | `skills/parley-design/SKILL.md` (`design-061`) | `B:L65` `Motion ships with a reduced-motion path or it does not ship.` | `C:L51` `Ship motion only with a reduced-motion path.` | intact |
| 11 | `skills/parley-design/SKILL.md` (`design-063`) | `B:L68` `The top two are **not** bypassable by "preserve structural parity", "mirror this reference", or "match the prior build".` | `C:L53` `"preserve structural parity", "mirror this reference", and "match the prior build" apply only below the first two levels. This limit applies to every match request.` | intact |
| 12 | `skills/parley-design-check/SKILL.md` (`design-check-031`) | `B:L29` `Do not use it as a substitute for judgement.` | `C:L35` `Review the design as well.` | WEAKENED (Finding 1) |
| 13 | `skills/parley-design-check/SKILL.md` (`design-check-066`) | `B:L69` `CI gates on the process code, never on a later reading of the JSON, so "the checker checked nothing" must not leave a green tick behind.` | `C:L68` `CI must use the process exit code. A later reading of the JSON cannot change the gate result.` | intact |
| 14 | `skills/parley-design-check/SKILL.md` (`design-check-104`) | `B:L110` ``So each token type has exactly one consumer, named in the table at the head of `lib/css.js` beside the passes that call it, and the rule that table encodes is: **a pass may decide what a token means for its own purpose, and may never decide where that token ends.** A second reading of a token is the defect, not the disagreement it produces.`` | `C:L89` `Each pass interprets the token for its own purpose. A pass must never decide where a token ends.` | intact |
| 15 | `skills/parley-design-check/SKILL.md` (`design-check-120`) | `B:L129` ``A string's contents are decoded only where the escape spells an ident code point or a space (`"\49 nter"` is the face `Inter`)`` | `C:L97` `In strings, the scanner decodes escapes only for ident code points or spaces.` | intact |
| 16 | `skills/parley-design-check/SKILL.md` (`design-check-220`) | `B:L223` `the file being there and readable; naming a file nobody can read is not the state of naming no file, and it is reported rather than read as one` | `C:L152` `Never treat a missing or unreadable named waiver file as an omitted file.` | intact |
| 17 | `skills/parley-design-check/SKILL.md` (`design-check-281`) | `B:L301` `An entry is rejected, and its finding stays in the ledger, when it names more than one rule through a wildcard, scopes wider than a path, has expired, names no grantor, or carries a counter-signature whose independence the checker cannot establish — including the grantor's own signature, which is not a counter-signature` | `C:L193` `A grantor cannot countersign.` | intact |
| 18 | `skills/parley-tracker/SKILL.md` (`tracker-018`) | `B:L23` `A tracker (Jira, Linear, GitHub Issues, GitLab, Trello, …) is a downstream *projection* of that file, never a source of truth.` | `C:L16` `Trackers display a projection of that file.` | WEAKENED (Finding 2) |
| 19 | `skills/parley-tracker/SKILL.md` (`tracker-025`) | `B:L29` `Any field not listed is never written back` | `C:L21` ``- On `--pull`, copy only fields listed in `mirror-owned` from the tracker into the file.`` | intact |
| 20 | `skills/parley-tracker/SKILL.md` (`tracker-118`) | `B:L149` ``Prefer an explicit `n/a (reason)` over silently omitting a slot.`` | `C:L121` ``Supply values or an explicit `n/a (reason)` where allowed. Never omit a required slot silently.`` | intact |
| 21 | `skills/parley-tracker/SKILL.md` (`tracker-150`) | `B:L195` ``- **NFR ACs are required** where the item touches perf, security, or availability, and are **forbidden from being implied** — write them as measurable bullets with `Verify:`.`` | `C:L154` ``If the item affects performance, security, or availability, include a measurable NFR bullet with `Verify:`. Never leave a required NFR implicit.`` | intact |
| 22 | `skills/parley-tracker/SKILL.md` (`tracker-203`) | `B:L270` ``- **Epic DoD:** all child stories are `done`; all epic ACs pass their `Verify:`; non-goals respected (no scope-creep commits in the diff).`` | `C:L195` `The epic cannot be complete if its diff contains a commit outside the stated scope.` | intact |
| 23 | `skills/parley-tracker/SKILL.md` (`tracker-296`) | `B:L387` `**No authentication or credentials live in the core skill** — the connector is a separate, separately-enabled component.` | `C:L287` `The core skill must never perform authentication or hold credentials.` | intact |
| 24 | `skills/parley-tracker/templates/epic.md` (`tracker-epic-001`) | `B:L2` `id: E-001 # immutable, never reused` | `C:L2` `id: E-001 # immutable, never reused` | intact |
| 25 | `skills/parley-tracker/templates/epic.md` (`tracker-epic-043`) | `B:L49` `Do not: implement mechanics in the core protocol — that belongs in the skill.` | `C:L38` `Do not implement ticket mechanics in the core protocol.` | intact |
| 26 | `skills/parley-tracker/templates/epic.md` (`tracker-epic-078`) | `B:L51` `Assumption policy: if a required behaviour, schema, or interface is missing, stop and ask through the configured Parley/tracker channel — never invent it.` | `C:L40` `Never invent the missing information.` | intact |
| 27 | `skills/parley-tracker/templates/story.md` (`tracker-story-001`) | `B:L2` `id: S-001 # immutable, never reused` | `C:L2` `id: S-001 # immutable, never reused` | intact |
| 28 | `skills/parley-tracker/templates/story.md` (`tracker-story-041`) | `B:L44` `Dependencies: validate must exit 0 before a claim is written.` | `C:L35` `Validation must exit 0 before the command writes one atomic frontmatter edit.` | intact |
| 29 | `skills/parley-tracker/templates/story.md` (`tracker-story-052`) | `B:L55` ``Read the whole ticket before claiming, then run the gap-scan; if any required slot is missing and not `n/a`, do NOT claim — return `BLOCKED: <slot>`.`` | `C:L43` ``If a required slot lacks a value or `n/a`, refuse the claim. Return `BLOCKED: <slot>`.`` | intact |
| 30 | `skills/parley-tracker/templates/story.md` (`tracker-story-060`) | `B:L63` `Assumption policy: if any required endpoint, schema, UX state, or error behaviour is missing, stop and ask through the configured Parley/tracker channel.` | `C:L49` `If a required endpoint, schema, UX state, or error behaviour is missing, stop.` | intact |
| 31 | `skills/parley-tracker/templates/subtask.md` (`tracker-subtask-001`) | `B:L2` `id: T-001 # immutable, never reused` | `C:L2` `id: T-001 # immutable, never reused` | intact |
| 32 | `skills/parley-tracker/templates/subtask.md` (`tracker-subtask-038`) | `B:L41` `on fail, exit non-zero and write nothing.` | `C:L35` `On failure, exit non-zero without a write.` | intact |
| 33 | `skills/parley-tracker/templates/subtask.md` (`tracker-subtask-053`) | `B:L56` ``- broaden the `files` scope beyond this subtask without recording it in IMPLEMENTATION.md`` | `C:L49` ``- Record an expansion of the `files` scope in `IMPLEMENTATION.md` before work outside this subtask.`` | intact |
| 34 | `skills/parley-tracker/templates/subtask.md` (`tracker-subtask-079`) | `B:L58` `Assumption policy: if a required behaviour is undefined, stop and ask — never invent it.` | `C:L50` `Never invent the behaviour.` | intact |
| 35 | `skills/parley-worktrees/SKILL.md` (`worktrees-024`) | `B:L34` ``This skill is loaded **alongside** `parley-deck`, never instead of it.`` | `C:L22` ``Load this skill alongside `parley-deck`. Never use it in place of `parley-deck`.`` | intact |
| 36 | `skills/parley-worktrees/SKILL.md` (`worktrees-064`) | `B:L74` `- **One branch CANNOT be checked out in two worktrees at once.** Give every agent a unique branch.` | `C:L67` `Git permits only one checkout of a branch at a time.` | intact |
| 37 | `skills/parley-worktrees/SKILL.md` (`worktrees-187`) | `B:L252` ``If the active Parley transport is PR/MR-based, the merge to the default branch is normally a **PR/MR from** `integration/<slug>`, not a local fast-forward.`` | `C:L219` ``For PR/MR transport, normally open a request from `integration/<slug>` to the default branch. The normal PR/MR procedure excludes a local fast-forward to the default branch.`` | intact |
| 38 | `skills/parley-worktrees/SKILL.md` (`worktrees-265`) | `B:L367` ``- An agent claims by editing **only its own row, or an `open` row** — never another agent's `claimed`/`in-progress` row.`` | `C:L310` ``- Claim only your own row or an `open` row.`` | intact |
| 39 | `skills/parley-worktrees/SKILL.md` (`worktrees-328`) | `B:L454` `Do **not** create a second worktree for the same branch.` | `C:L372` `Never create a second worktree for that branch.` | intact |
| 40 | `skills/parley-bidding/SKILL.md` (`bidding-010`) | `B:L14` `- request, inspect, store, or transmit passwords, cookies, tokens, MFA codes, browser storage, or private keys;` | `C:L14` `- Never request, inspect, store, or transmit passwords, cookies, tokens, MFA codes, browser storage, or private keys.` | intact |
| 41 | `skills/parley-bidding/SKILL.md` (`bidding-058`) | `B:L42` `Use only the canonical states and transitions in [evidence-and-state.md](references/evidence-and-state.md):` | `C:L54` `Use only the canonical states and transitions in [evidence-and-state.md](references/evidence-and-state.md).` | intact |
| 42 | `skills/parley-bidding/SKILL.md` (`bidding-102`) | `B:L72` `Invalidate them after any relevant payload, manifest, price, authority, target, deadline, adapter, account, session, or portal-state change.` | `C:L84` `Invalidate it after a relevant payload, manifest, price, authority, target, deadline, adapter, account, session, or portal-state change.` | intact |
| 43 | `skills/parley-bidding/SKILL.md` (`bidding-117`) | `B:L86` `Agents analyze artifacts only; they never operate the portal.` | `C:L98` `They must never operate the portal.` | intact |
| 44 | `skills/parley-bidding/SKILL.md` (`bidding-133`) | `B:L120` `Freeze only through an E2 approval by the named commercial approver, bound to the exact manifest and release ID.` | `C:L132` `Freeze only with E2 approval from the named commercial approver.` | intact |
| 45 | `skills/parley-bidding/assets/templates/qualification-brief.md` (`qualification-brief-007`) | `B:L11` `- [ ] Bidder/consortium eligible` | `C:L11` `- [ ] Confirm bidder or consortium eligibility.` | intact |
| 46 | `skills/parley-bidding/assets/templates/qualification-brief.md` (`qualification-brief-008`) | `B:L12` `- [ ] Mandatory evidence available by deadline` | `C:L12` `- [ ] Confirm that mandatory evidence is available by the deadline.` | intact |
| 47 | `skills/parley-bidding/assets/templates/qualification-brief.md` (`qualification-brief-011`) | `B:L15` `- [ ] Mandatory delivery, hosting, location, security, and third-party constraints feasible` | `C:L15` `- [ ] Confirm that delivery can meet mandatory delivery, hosting, location, security, and third-party constraints.` | intact |
| 48 | `skills/parley-bidding/assets/templates/bid-book.md` (`bid-book-011`) | `B:L13` `- Binding period:` | `C:L13` `- Binding period:` | intact |
| 49 | `skills/parley-bidding/assets/templates/bid-book.md` (`bid-book-064`) | `B:L73` `- E5 approval:` | `C:L73` `- E5 approval:` | intact |
| 50 | `skills/parley-bidding/assets/templates/bid-book.md` (`bid-book-066`) | `B:L75` `- E6 approval:` | `C:L75` `- E6 approval:` | intact |

### Restriction audit: 14 independent base searches checked against the rule maps

`PRIMARY` I searched the 11 base files at `47f0215` directly with regular expressions for 14 independent restrictions.
I then checked whether the rule maps contain each restriction.
All 14 base restrictions appear in their rule maps with accurate base and candidate line locators.
Search #6 (`design-check.md` `B:L29`) exposed Finding 1.

| # | Base file and line | Base restriction text | Map and rule ID | Mapped candidate text |
| --- | --- | --- | --- | --- |
| 1 | `skills/parley-deck/SKILL.md` `B:L10` | `The facilitator prepares directories, discovers agent capabilities, prompts agents, and verifies outputs; it must not proxy-write another participant's round, review, or signoff content as the normal path.` | `deck.md` (`deck-026`, `deck-027`) | `C:L10` `The facilitator prepares directories, discovers agent capabilities, prompts agents, and verifies outputs; it must not proxy-write another participant's round, review, or signoff content as the normal path.` |
| 2 | `skills/parley-deck/SKILL.md` `B:L245` | `Never call a solo checklist Parley.` | `deck.md` (`deck-225`) | `C:L248` `Never call a solo checklist Parley.` |
| 3 | `skills/parley-deck/SKILL.md` `B:L203` | `- No agent edits another agent's file or signoff block.` | `deck.md` (`deck-007`) | `C:L197` `Never edit another agent's file or signoff.` |
| 4 | `skills/parley-design/SKILL.md` `B:L28` | `Greenfield work can never use the fast path.` | `design.md` (`design-031`) | `C:L32` `Greenfield work requires the full process.` |
| 5 | `skills/parley-design-check/SKILL.md` `B:L81` | `A file the checker did not read is never counted as a file that passed.` | `design-check.md` (`design-check-084`) | `C:L79` `An unread file cannot pass.` |
| 6 | `skills/parley-design-check/SKILL.md` `B:L29` | `Do not use it as a substitute for judgement.` | `design-check.md` (`design-check-031`) | `C:L35` `Review the design as well.` |
| 7 | `skills/parley-tracker/SKILL.md` `B:L243` | `**It never proceeds by guessing.**` | `tracker.md` (`tracker-184`) | `C:L182` `Never guess.` |
| 8 | `skills/parley-tracker/templates/epic.md` `B:L50` | `Do not: treat a tracker edit as authoritative over the canonical file.` | `tracker-epic.md` (`tracker-epic-044`) | `C:L38` `Do not let a tracker edit override the canonical file.` |
| 9 | `skills/parley-tracker/templates/story.md` `B:L84` | `- No locking server or distributed coordination — the claim is a file edit.` | `tracker-story.md` (`tracker-story-081`, `tracker-story-082`) | `C:L65` `- The claim uses a file edit.` |
| 10 | `skills/parley-tracker/templates/subtask.md` `B:L57` | `- weaken validation or security behaviour` | `tracker-subtask.md` (`tracker-subtask-054`) | `C:L50` `- Do not weaken validation or security behaviour.` |
| 11 | `skills/parley-worktrees/SKILL.md` `B:L454` | `Do **not** create a second worktree for the same branch.` | `worktrees.md` (`worktrees-328`) | `C:L372` `Never create a second worktree for that branch.` |
| 12 | `skills/parley-bidding/SKILL.md` `B:L145` | ``If expected receipt or content verification fails, set `verification-failed`; never silently downgrade the claim.`` | `bidding.md` (`bidding-160`, `bidding-161`) | `C:L157` ``If expected receipt or content verification fails, set `verification-failed`.`` |
| 13 | `skills/parley-bidding/assets/templates/qualification-brief.md` `B:L12` | `- [ ] Mandatory evidence available by deadline` | `qualification-brief.md` (`qualification-brief-008`) | `C:L12` `- [ ] Confirm that mandatory evidence is available by the deadline.` |
| 14 | `skills/parley-bidding/assets/templates/bid-book.md` `B:L75` | `- E6 approval:` | `bid-book.md` (`bid-book-066`) | `C:L75` `- E6 approval:` |

## Findings

### [MINOR] 1. Dropped prohibition against substitute judgment (`skills/parley-design-check/SKILL.md:35`)

- **Criteria:** AC-8 (`rule-maps/design-check.md`, `design-check-031` to `design-check-033`).
- **File and line:** `skills/parley-design-check/SKILL.md:35` (`PRIMARY`, `git show 888e2bb:skills/parley-design-check/SKILL.md`).
- **Base text (`47f0215:skills/parley-design-check/SKILL.md:29-30`):**
  > `Do not use it as a substitute for judgement. Most of what makes work read as machine-made is not decidable from source, and this tool says so rather than passing it.`
- **New text (`888e2bb:skills/parley-design-check/SKILL.md:35`):**
  > `Review the design as well. Source alone cannot establish most judgments about a machine-made appearance. The checker reports those limits.`
- **Defect:** The change from `Do not use it as a substitute for judgement.` to `Review the design as well.` removes an explicit prohibition. It weakens the warning to a reminder. The third sentence also drops `rather than passing it`, so the non-pass rule becomes implicit here.
- **Proposed fix:** Replace `skills/parley-design-check/SKILL.md:35` with:
  `Never use the checker as a substitute for human judgment. Source alone cannot decide most machine-made defects. The checker reports those limits rather than passing them.`
  Update `design-check-031` through `design-check-033` in `rule-maps/design-check.md`. Regenerate `skills/parley-design-check/parley-addon.json`.

### [MINOR] 2. Weakened source-of-truth prohibition and AC minimum count (`skills/parley-tracker/SKILL.md:16, 180`)

- **Criteria:** AC-8 (`rule-maps/tracker.md`, `tracker-018`, `tracker-181`, `tracker-182`).
- **File and lines:** `skills/parley-tracker/SKILL.md:16` and `skills/parley-tracker/SKILL.md:180` (`PRIMARY`, `git show 888e2bb:skills/parley-tracker/SKILL.md`).
- **Base text 1 (`47f0215:skills/parley-tracker/SKILL.md:23-25`):**
  > `A tracker (Jira, Linear, GitHub Issues, GitLab, Trello, …) is a downstream *projection* of that file, never a source of truth.`
- **New text 1 (`888e2bb:skills/parley-tracker/SKILL.md:16`):**
  > `Trackers display a projection of that file.`
- **Base text 2 (`47f0215:skills/parley-tracker/SKILL.md:238-239`):**
  > `10. **At least one happy-path (non-edge) AC** AND **at least one edge / error / offline AC** (or an explicit n/a (reason)).`
- **New text 2 (`888e2bb:skills/parley-tracker/SKILL.md:180`):**
  > `10. Include a happy-path AC. Include an edge, error, or offline AC, or state n/a (reason) for that category.`
- **Defect:** At `C:L16`, the rewrite drops the explicit prohibition `never a source of truth` from the Core Rule body. At `C:L180`, the rewrite softens the minimum bound `At least one` to `a` and `an` in the gap-scan list. Fix-up cycle 1 restored `at least one` in `story.md:52` and `subtask.md:53`, but missed this parallel rule at `SKILL.md:180`.
- **Proposed fix:**
  1. At `skills/parley-tracker/SKILL.md:16`, change `Trackers display a projection of that file.` to `Trackers display a projection of that file. Never treat a tracker as a source of truth.`
  2. At `skills/parley-tracker/SKILL.md:180`, use this exact text:

```markdown
10. Include at least one happy-path AC. Include at least one edge, error, or offline AC, or state `n/a (reason)` for that category.
```

  3. Update `tracker-018`, `tracker-181`, and `tracker-182` in `rule-maps/tracker.md`. Regenerate `skills/parley-tracker/parley-addon.json`.

### [NIT] 3. Remaining typographic curly quotes introduced by the rewrite (`skills/parley-tracker/SKILL.md:94, 223`)

- **Criteria:** AC-8 (`rule-maps/tracker.md`, `tracker-094`, `tracker-243`).
- **File and lines:** `skills/parley-tracker/SKILL.md:94` and `skills/parley-tracker/SKILL.md:223` (`PRIMARY`, `git show 888e2bb:skills/parley-tracker/SKILL.md`).
- **Base text (`47f0215:skills/parley-tracker/SKILL.md:117` and `:310`):**
  > `the edge (see "Generic field schema → tracker mapping").`
  > `"improve", "support", "handle", or "integrate" with no observable criteria —`
- **New text (`888e2bb:skills/parley-tracker/SKILL.md:94` and `:223`):**
  > `The schema defines the machine contract. See “Generic field schema → tracker mapping” for tracker-specific mappings.`
  > `The readiness check rejects “improve”, “support”, “handle”, or “integrate” alone without an observable criterion.`
- **Defect:** Base `47f0215` used straight ASCII quotes on both lines. The rewrite introduced Unicode curly quotes (`“`, `”`) in three places in this file. Cycle 1 fixed only line 24 (round-01 Finding 8). Every other rewritten file uses straight ASCII quotes.
- **Proposed fix:** Replace the curly quotes at `skills/parley-tracker/SKILL.md:94` and `:223` with straight ASCII quotes. Line 94 may also use a Markdown link. Update `tracker-094` and `tracker-243` in `rule-maps/tracker.md`. Regenerate `skills/parley-tracker/parley-addon.json`.

## Advisory prose-style notes (Appendix B, non-blocking)

These notes are advisory per Appendix B and do not block close or release.

1. **`skills/parley-design-check/SKILL.md:97` (two actions in one sentence):** `If an escaped code point affects later parsing, preserve the string as written and mark the file unreadable.` (18 words). Split into two sentences or use descriptive voice (`the scanner preserves ...`) to match the paragraph.
2. **`skills/parley-design-check/SKILL.md:211` (passive participle):** `A finding suppressed by a valid waiver is closed.` Consider active voice: `A valid waiver suppresses and closes its finding.`
3. **`skills/parley-worktrees/SKILL.md:52` and `:274` (compound imperative):** `For an intersection, refuse or warn and require an explicit recorded override (§6).` Consider two short sentences if edited again.
4. **`skills/parley-tracker/SKILL.md:223` (`-ing` gerund):** `Rewrite vague tickets before marking them ready.` Consider `Rewrite vague tickets before you mark them ready.`

## Open questions

1. Should `codex-1` apply Findings 1 through 3 in fix-up cycle 2? Only two manifests (`parley-design-check` and `parley-tracker`) would change.
2. Note on `ac-evidence.sh`: `ac-evidence.sh:19` pipes `npm run -s test:python` into `tail -8`, so `[exit 0]` hides a non-zero exit under Python 3.9.6. This helper lives outside the skill package. It does not affect the release candidate when AC-9 runs under Python `>=3.10`.

## Verdict

**Fixes required.** Two `MINOR` restriction weakenings (Findings 1 and 2) and one `NIT` typographic-quote defect (Finding 3) remain open at commit `888e2bb`.
