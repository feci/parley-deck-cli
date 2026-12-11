---
agent: hermes-1
idea: addon-skills-ste100-alignment
review-round: 3
date: 2026-12-11
reviewed-commit: 975e6b9ee6b11350c67ffbf907db9d9e187879f8
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
prior-candidate: 888e2bb5672862b0fd2eb9a78af88260d1f5b665
deck-commit: 457e3e3e9b1474c46741028fc076228235647417
responding-to:
  - parley-deck/ideas/addon-skills-ste100-alignment/review/round-02/hermes-1.md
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
The packet returned `context_mode: full`, `source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`, `packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`, and `fallback_reason: ""`.
`body_path` is `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100/.parley-runtime/protocol-packets/full-phase6-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.

## Summary

Commit `975e6b9` closes all three round-02 findings and the `tracker-242` consensus repair byte for byte.
The candidate passes AC-1 through AC-7 and AC-9 under Python 3.15, with zero integrity errors across all 11 rule maps.
However, independent audit of `888e2bb..975e6b9`, all 193 rows of `rule-maps/restriction-screen.md`, and 36 unflagged rows found four AC-8 defects.
Two are `MINOR` rule overreaches or target drifts, and two are `NIT` wording overreaches that exceed the base rule.

## Refutation attempts

`PRIMARY` Before I ran the evidence script, `uptime` returned `load averages: 4.14 3.26 2.97` and `memory_pressure` returned `35%` free.
`sysctl vm.swapusage` returned `used = 11174.38M`.
I ran `PATH="/opt/homebrew/bin:$PATH" sh ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/ac-evidence.sh > /tmp/ac-evidence-review-03.txt 2>&1` once in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill`.
The script exited 0. I started no other heavy job during that run.

### Comparison with facilitator evidence (`ac-evidence-975e6b9.txt`)

`PRIMARY` I ran `diff -u /Users/tomasfecko/AI_WORKSPACE/parley-deck/runs-handoff/addons-ste100-2026-12-11/ac-evidence-975e6b9.txt /tmp/ac-evidence-review-03.txt`.
Every file SHA-256 hash, byte count, template validation line, and `ste-measure.py` row matched byte for byte.
Every Node test count, Python 3.15 count, manifest hash, cache count, and `map-check.py` row matched byte for byte.
The diff showed three metadata or timing differences:

1. `deck HEAD`: the facilitator file shows `7134e306886ce4879e37d8c0e5c9a601bffafd09`. My run shows `457e3e3e9b1474c46741028fc076228235647417`, recorded after the cycle-2 `IMPLEMENTATION.md` commit.
2. `date`: the facilitator file shows `2026-12-11T11:40:59Z`. My run shows `2026-12-11T11:42:51Z`.
3. `test/ste100.test.js` timing: the facilitator file shows `0.242ms` and `duration_ms 149.47275`. My run shows `0.179417ms` and `duration_ms 133.9335`.

### Acceptance criteria AC-1 to AC-9 at `975e6b9`

Every hash, byte count, and test total below comes verbatim from `/tmp/ac-evidence-review-03.txt`.

- **AC-1 (Protocol copies and `recommendedCli`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:9-13` and `:45-47`:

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

- **AC-2 (Frozen design references and `registry-digest`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:15-26`:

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

- **AC-3 and AC-4 (Writing sections, §15 blocks, and `test/ste100.test.js`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:71-81`:

```text
$ node --test --test-concurrency=1 test/ste100.test.js 2>&1 | tail -9
✔ bidding uses a neutral trigger and worktrees uses the package version (0.179417ms)
ℹ tests 7
ℹ suites 0
ℹ pass 7
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 133.9335
[exit 0]
```

  `PRIMARY` I compared all five writing sections, all five §15 blocks, and both core spans against `FINAL.md` at `975e6b9`.
  The Python check over `git show 975e6b9:<path>` exited 0 and matched every span byte for byte:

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
CORE File Ownership Model: match=True bytes=1011
CORE Companion Add-Ons: match=True bytes=361
```

  All five writing sections match `FINAL.md:44-63` byte for byte. All five verification blocks match `FINAL.md:85-146` byte for byte.

- **AC-5 (Byte budgets and core edits: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:28-43`:

```text
$ wc -c skills/parley-deck/SKILL.md skills/parley-design/SKILL.md skills/parley-design/references/PDS.md skills/parley-design/references/RULES.md skills/parley-design/references/WEB-ANNEX.md
   19966 skills/parley-deck/SKILL.md
    6671 skills/parley-design/SKILL.md
   25594 skills/parley-design/references/PDS.md
   23225 skills/parley-design/references/RULES.md
   10022 skills/parley-design/references/WEB-ANNEX.md
   85478 total
[exit 0]

$ wc -c skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md
   21889 skills/parley-design-check/SKILL.md
   19183 skills/parley-tracker/SKILL.md
   22951 skills/parley-worktrees/SKILL.md
   14326 skills/parley-bidding/SKILL.md
   78349 total
[exit 0]
```

  `skills/parley-design/SKILL.md` uses `6,671` B (`<= 6,695` B), with 24 B slack.
  The four design doctrine files total `65,512` B (`6,671 + 25,594 + 23,225 + 10,022 <= 65,536` B), with 24 B slack.
  Core `skills/parley-deck/SKILL.md` uses `19,966` B (`<= 20,000` B), with 34 B slack.

- **AC-6 (F1 to F7, Observation 2, and strict validation: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:49-55`:

```text
$ node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates 2>&1 | sed 's|.*/skills/|skills/|'
skills/parley-tracker/templates/epic.md
skills/parley-tracker/templates/story.md
skills/parley-tracker/templates/subtask.md

All 3 ticket(s) passed validation.
[exit 0]
```

  `test/ste100.test.js` passes all 7 tests, and `validate.js --strict` passes all three tracker templates with exit 0.

- **AC-7 (Advisory `ste-measure.py` and STE check on changed prose: PASS with advisory notes).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:57-69`:

```text
$ python3 -I ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md
file                                                        sent  >20w  >25w  %>25  max par>6 emdash  semi  pass ing/100w
skills/parley-design/SKILL.md                                 83     0     0     0   19     0      0     0     0      1.9
skills/parley-design-check/SKILL.md                          235     0     0     0   19     0      0     0     2      2.2
skills/parley-tracker/SKILL.md                               214     0     0     0   20     0      3     0     0      0.8
skills/parley-tracker/templates/epic.md                       43     2     0     0   23     0      4     0     0      1.5
skills/parley-tracker/templates/story.md                      52     3     0     0   23     0      3     0     1      1.8
skills/parley-tracker/templates/subtask.md                    48     1     0     0   22     0      3     0     1      2.7
skills/parley-worktrees/SKILL.md                             192     0     0     0   18     0      0     0     4      1.7
skills/parley-bidding/SKILL.md                               166     1     0     0   24     0      7    12     1      1.4
skills/parley-bidding/assets/templates/bid-book.md            16     0     0     0    7     0      0     0     0      2.4
lls/parley-bidding/assets/templates/qualification-brief.md    12     0     0     0   15     0      0     0     0      1.7
[exit 0]
```

  All ten files report `>25w = 0` and `par>6 = 0`.
  I checked all 32 changed Markdown lines in `git diff 888e2bb 975e6b9` sentence by sentence.
  Every changed sentence stays at or below 19 words, and every changed paragraph stays at or below 6 sentences.
  All changed verbs use active voice and permitted tenses, with no `-ing` verb forms.
  See the separate advisory prose-style notes below for non-blocking style observations.

- **AC-8 (Rule maps, restriction screen, and semantic audit: FAIL, four defects found).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:115-128`:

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

  All 11 clause maps pass `map-check.py` with zero integrity errors and match the candidate Git blob SHA-1 at `975e6b9`.
  Independent semantic verification of `888e2bb..975e6b9`, all 193 rows of `rule-maps/restriction-screen.md`, and 36 unflagged rows found four defects.
  Findings 1 and 2 are `MINOR`. Findings 3 and 4 are `NIT`.

- **AC-9 (Version `2.22.0`, manifests, and full suite: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-03.txt:45-47` and `:83-113`:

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
parley-bidding: ok (47 files, sha256:e7717985b682360ebb598e1b45be0a40626725c1d88e4a07e1a351488f5c4dce)
parley-deck: ok (11 files, sha256:d54558dc7fca11022543b91dc7943fa39ecd15e092c2ace8c303425e489e9192)
parley-design: ok (4 files, sha256:1183277b59c8b6199c9227c33ef811cd69bfe2c7ba3dc3aba0e4d8b1ae82c2bc)
parley-design-check: ok (126 files, sha256:36989be842b596faa71886151f550506eb4f1c4ea4767ec2df7fca703fa5b6cc)
parley-tracker: ok (8 files, sha256:dc7979940a2032a40a8ade47a3646e80359c041ddce5e8d495dd423cbb681ca1)
parley-worktrees: ok (1 files, sha256:0123d5c857bc369dfcf07c345f7e478315a14b822f35048b11f06b4fe1277db1)
[exit 0]

$ find skills/parley-bidding -name __pycache__ -o -name '*.pyc' | wc -l
       0
[exit 0]
```

  Node ran 406 tests with 0 failures. Python 3.15.3 ran 54 tests across 7 files with 0 failures.
  All six `parley-addon.json` manifests verified, and zero `__pycache__` or `.pyc` files remain under `skills/parley-bidding`.

### Audit of round-02 findings and cycle-2 consensus fixes

`PRIMARY` I inspected `git -C ../addons-ste100-skill diff 888e2bb 975e6b9` (10 files, 42 insertions, 42 deletions).
I compared each agreed fix in `review/consensus.md` against `git show 975e6b9:<path>` and the named clause-map rows.
Every agreed fix matches the consensus text byte for byte, with zero deviations.

| Round-02 item | Status | Verification against `review/consensus.md` and `975e6b9` (`PRIMARY`) |
| --- | --- | --- |
| Finding 1 [MINOR] Design-check substitute judgment | Closed | `skills/parley-design-check/SKILL.md:35` matches `review/consensus.md:29` byte for byte. `design-check-031` to `design-check-033` updated. |
| Finding 2 [MINOR] Tracker authority and minimum counts | Closed | `skills/parley-tracker/SKILL.md:16` matches `review/consensus.md:38` byte for byte. `SKILL.md:180` matches `review/consensus.md:46` byte for byte. `tracker-018`, `tracker-181`, and `tracker-182` updated. |
| Finding 3 [NIT] Tracker ASCII quotation marks | Closed | `skills/parley-tracker/SKILL.md:94` matches `review/consensus.md:58` byte for byte. `SKILL.md:223` matches `review/consensus.md:59` byte for byte. `tracker-094` and `tracker-243` updated. |
| AC-8 `tracker-242` both rewrite checks | Closed | `skills/parley-tracker/SKILL.md:223` matches `review/consensus.md:72` byte for byte. `tracker-242` to `tracker-244` updated. |
| AC-8 7-step screen procedure | Partially closed | `rule-maps/restriction-screen.md` reconciles all 191 saved entries and 2 new entries (`193` rows, `274` verified candidate quotes). Three repairs overreach base rules (Findings 1, 3, and 4). |

### Audit of the 27 non-consensus changed lines in `888e2bb..975e6b9`

`PRIMARY` Besides the 5 consensus lines and 10 manifest lines, `888e2bb..975e6b9` edits 27 Markdown lines across 6 files.
I compared every changed line against the full base paragraph at `47f0215`.
Twenty-four lines restore the base rule with no added scope. Three lines add or broaden a rule beyond base (Findings 1, 3, and 4).
Specifically for the four brief test cases:

1. `Require exactly one rule ID.` (`design-check:191`): adds a standalone rule beyond base `when it names more than one rule through a wildcard` (Finding 4).
2. `Copy the checklist.` (`tracker:209`): matches base `B:L292` (`copy it and fill <cmd>/<commit-sha>`). It adds no rule.
3. `record worktree: { path, branch, base } on every subtask ticket` (`worktrees:315`): adds a mandatory rule absent from base `B:L376` and contradicts `worktree: n/a` in `parley-tracker` (Finding 1).
4. `Only the registry defines the ban list.` (`design-check:181`): broadens base `B:L275-276` (`not configured here: it is derived from the registry, as RULES.md derives it`) into global exclusivity (Finding 3).

| Candidate line (`975e6b9`) | Base (`47f0215`) | Assessment against base rule |
| --- | --- | --- |
| `skills/parley-design-check/SKILL.md:68` | `B:L66-69` | Restores `conformance failure and exit 4` for missing level evidence. Matches base; no added rule. |
| `skills/parley-design-check/SKILL.md:85` | `B:L93-97` | Restores `The scanner accounts for every CSS §4 output token.` Matches base `Every §4 output token is accounted for`; no added rule. |
| `skills/parley-design-check/SKILL.md:91` | `B:L117-119` | Restores `Only when a rule is innermost`. Matches base `only where the innermost open block is a rule`; no added rule. |
| `skills/parley-design-check/SKILL.md:95` | `B:L126-127` | Restores `Every detector` and `Each message shows the original spelling beside the decoded form.` Matches base; no added rule. |
| `skills/parley-design-check/SKILL.md:99` | `B:L137-140` | Restores separate `unmatched closing brace` and `unclosed block` causes. Matches base; no added rule. |
| `skills/parley-design-check/SKILL.md:107` | `B:L152-154` | Restores `This failure never enters not-inspected`. Matches base `never demoted to not-inspected`; no added rule. |
| `skills/parley-design-check/SKILL.md:124` | `B:L187-188` | Restores `generates its entire capability declaration`. Matches base `generated by scanning; nothing about it is hand-maintained`; no added rule. |
| `skills/parley-design-check/SKILL.md:156` | `B:L227-229` | Restores `Only the filename identifies the claimed author. It has no signature.` Matches base `nothing beneath the file name is checked`; no added rule. |
| `skills/parley-design-check/SKILL.md:174` | `B:L257-258` | Restores `These conventions do not change the doctrine.` Matches base `none of them changes the doctrine`; no added rule. |
| `skills/parley-design-check/SKILL.md:181` | `B:L275-276` | OVERREACH (Finding 3): `Only the registry defines the ban list.` broadens base (`not configured here: it is derived from the registry, as RULES.md derives it`). |
| `skills/parley-design-check/SKILL.md:184` | `B:L287-289` | Restores `Every rejection produces a waiver rejected: line with both IDs.` Matches base `so no waiver is ever dropped silently`; no added rule. |
| `skills/parley-design-check/SKILL.md:191` | `B:L301-303` | OVERREACH (Finding 4): adds standalone `Require exactly one rule ID.` beyond base (`when it names more than one rule through a wildcard`). |
| `skills/parley-design-check/SKILL.md:213` | `B:L334-336` | Restores `The checker never counts this entry as a finding.` Matches base `It is not a finding`; no added rule. |
| `skills/parley-design-check/SKILL.md:243` | `B:L375-378` | Restores `the fixture pair for every detector`. Matches base `every detector's fixture pair`; no added rule. |
| `skills/parley-design/SKILL.md:41` | `B:L43-44` | Restores `This add-on never owns Phase 5 implementation code.` Matches base `It does not own implementation code`; no added rule. |
| `skills/parley-design/SKILL.md:90` | `B:L105-106` | Restores `and never passes them`. Matches base `rather than passing`; no added rule. |
| `skills/parley-tracker/SKILL.md:45` | `B:L51-52` | Restores `for each ticket`. Matches base `each item's scope (its files set)`; no added rule. |
| `skills/parley-tracker/SKILL.md:121` | `B:L148-149` | Restores `and cannot use n/a`. Matches base `(not n/a)`; no added rule. |
| `skills/parley-tracker/SKILL.md:147` | `B:L177-179` | Restores `Keep implementation details that business readers cannot understand out of Given.` Matches base; no added rule. |
| `skills/parley-tracker/SKILL.md:209` | `B:L291-292` | Restores `Copy the checklist.` Matches base `copy it and fill <cmd>/<commit-sha>`; no added rule. |
| `skills/parley-tracker/SKILL.md:222` | `B:L301-303` | Restores `Only its parent story delivers independent end-to-end value.` Matches base `not independently end-to-end valuable (its parent story is)`; no added rule. |
| `skills/parley-tracker/SKILL.md:234` | `B:L328` | Restores `These responsibilities do not overlap.` Matches base `no overlap`; no added rule. |
| `skills/parley-tracker/templates/story.md:52` | `B:L68` | Restores `to state the business value explicitly`. Matches base `so the business value is explicit, not implied`; no added rule. |
| `skills/parley-tracker/templates/subtask.md:40` | `B:L48` | Restores `The list of likely allowed files is not exhaustive.` Matches base `(likely, not exhaustive)`; no added rule. |
| `skills/parley-worktrees/SKILL.md:256` | `B:L291-292` | Restores `Here, -d requires a merge into the currently checked-out branch.` Matches base `only succeeds when the branch is merged into the currently checked-out branch`; no added rule. |
| `skills/parley-worktrees/SKILL.md:315` | `B:L376-379` | OVERREACH (Finding 1): turns descriptive `each subtask ticket carries a worktree field` into mandatory `record worktree: { path, branch, base } on every subtask ticket`, conflicting with `worktree: n/a`. |
| `skills/parley-worktrees/SKILL.md:321` | `B:L386-387` | Restores `Intersecting sets cannot guarantee a conflict-free merge.` Matches base `Two boundaries whose file sets intersect cannot.`; no added rule. |

### Row-by-row verification of `rule-maps/restriction-screen.md` (all 193 rows)

`PRIMARY` I ran `python3 -I tools/restriction-screen.py rule-maps --tier2` and reconciled its output (`TOTAL tier-1 groups: 118; tier-2 groups: 50`) with `tools/restriction-screen-888e2bb.txt` (`138` tier 1, `53` tier 2) and `rule-maps/restriction-screen.md`.
All 191 saved entries and both new tier-2 entries (`design-check-125..design-check-128` and `design-check-129..design-check-130`) appear in `restriction-screen.md`.
The report holds `193` rows total (`126` `kept`, `34` `repaired`, `18` `rationale`, and `15` `fixed-F<n>`).
All 9 section blob hashes match `git rev-parse 975e6b9:<path>`.
All 274 candidate quotes match their exact cited `C:L<n>` line at `975e6b9` with zero quote or locator errors.

I read the complete base paragraph at `47f0215` and candidate paragraph at `975e6b9` for all 193 rows, file by file.
I verified every `fixed-F<n>` row against `FINAL.md` section 4 (`L196-199`).
Result: `189` `agree` and `4` `disagree`.
Three disagreements mark repairs that exceed the base rule (Findings 1, 3, and 4).
One disagreement (`T1 worktrees-002..worktrees-003 (NEG)`) mislabels an unchanged frontmatter description as `rationale` instead of `kept`. That label needs no skill-file edit.

#### `skills/parley-bidding/SKILL.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 1 | `T1 bidding-009 (NEG)` | `kept` | `agree` |  |
| 2 | `T1 bidding-020 (NEG)` | `kept` | `agree` |  |
| 3 | `T1 bidding-085..bidding-087 (NEG)` | `kept` | `agree` |  |

#### `skills/parley-deck/SKILL.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 4 | `T2 deck-012..deck-015 (NEG)` | `kept` | `agree` |  |

#### `skills/parley-design-check/SKILL.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 5 | `T2 design-check-008..design-check-009 (NEG)` | `kept` | `agree` |  |
| 6 | `T2 design-check-010 (NEG)` | `kept` | `agree` |  |
| 7 | `T2 design-check-031..design-check-033 (NEG)` | `repaired` | `agree` |  |
| 8 | `T2 design-check-061..design-check-062 (NEG)` | `kept` | `agree` |  |
| 9 | `T2 design-check-063..design-check-065 (NEG)` | `repaired` | `agree` |  |
| 10 | `T1 design-check-063..design-check-065 (ALL)` | `kept` | `agree` |  |
| 11 | `T2 design-check-066 (NEG)` | `kept` | `agree` |  |
| 12 | `T2 design-check-083..design-check-084 (NEG)` | `kept` | `agree` |  |
| 13 | `T1 design-check-087 (ALL)` | `rationale` | `agree` |  |
| 14 | `T1 design-check-088..design-check-089 (NEG)` | `rationale` | `agree` |  |
| 15 | `T1 design-check-091..design-check-093 (ALL)` | `repaired` | `agree` |  |
| 16 | `T1 design-check-095..design-check-099 (NEG)` | `rationale` | `agree` |  |
| 17 | `T2 design-check-105..design-check-106 (ALL)` | `kept` | `agree` |  |
| 18 | `T1 design-check-107 (NEG)` | `kept` | `agree` |  |
| 19 | `T1 design-check-107 (ONLY)` | `kept` | `agree` |  |
| 20 | `T1 design-check-108..design-check-109 (ALL)` | `repaired` | `agree` |  |
| 21 | `T1 design-check-115..design-check-380 (ALL)` | `repaired` | `agree` |  |
| 22 | `T2 design-check-117..design-check-119 (NEG)` | `kept` | `agree` |  |
| 23 | `T1 design-check-124 (NEG)` | `kept` | `agree` |  |
| 24 | `T1 design-check-125..design-check-128 (NEG)` | `repaired` | `agree` |  |
| 25 | `T1 design-check-127 (NEG)` | `rationale` | `agree` |  |
| 26 | `T1 design-check-129..design-check-130 (NEG)` | `kept` | `agree` |  |
| 27 | `T1 design-check-132..design-check-133 (NEG)` | `kept` | `agree` |  |
| 28 | `T1 design-check-134 (NEG)` | `kept` | `agree` |  |
| 29 | `T2 design-check-136..design-check-137 (NEG)` | `kept` | `agree` |  |
| 30 | `T2 design-check-139 (NEG)` | `repaired` | `agree` |  |
| 31 | `T2 design-check-141..design-check-142 (NEG)` | `kept` | `agree` |  |
| 32 | `T1 design-check-141..design-check-142 (ALL)` | `kept` | `agree` |  |
| 33 | `T2 design-check-153 (NEG)` | `kept` | `agree` |  |
| 34 | `T2 design-check-155..design-check-156 (NEG)` | `kept` | `agree` |  |
| 35 | `T2 design-check-157..design-check-158 (NEG)` | `kept` | `agree` |  |
| 36 | `T1 design-check-159..design-check-160 (NEG)` | `rationale` | `agree` |  |
| 37 | `T1 design-check-163 (NEG)` | `kept` | `agree` |  |
| 38 | `T1 design-check-165..design-check-167 (NEG)` | `repaired` | `agree` |  |
| 39 | `T1 design-check-168 (NEG)` | `kept` | `agree` |  |
| 40 | `T1 design-check-174 (NEG)` | `kept` | `agree` |  |
| 41 | `T1 design-check-175 (NEG)` | `kept` | `agree` |  |
| 42 | `T1 design-check-188 (NEG)` | `rationale` | `agree` |  |
| 43 | `T2 design-check-203..design-check-205 (NEG)` | `kept` | `agree` |  |
| 44 | `T2 design-check-206..design-check-208 (ALL)` | `kept` | `agree` |  |
| 45 | `T1 design-check-209..design-check-211 (NEG)` | `kept` | `agree` |  |
| 46 | `T1 design-check-215..design-check-217 (NEG)` | `kept` | `agree` |  |
| 47 | `T2 design-check-218..design-check-220 (NEG)` | `kept` | `agree` |  |
| 48 | `T1 design-check-221 (NEG)` | `rationale` | `agree` |  |
| 49 | `T1 design-check-222 (NEG)` | `repaired` | `agree` |  |
| 50 | `T2 design-check-223 (NEG)` | `kept` | `agree` |  |
| 51 | `T1 design-check-224..design-check-225 (ALL)` | `rationale` | `agree` |  |
| 52 | `T2 design-check-227 (NEG)` | `kept` | `agree` |  |
| 53 | `T1 design-check-227 (ALL)` | `kept` | `agree` |  |
| 54 | `T2 design-check-228..design-check-229 (NEG)` | `kept` | `agree` |  |
| 55 | `T1 design-check-233 (NEG)` | `kept` | `agree` |  |
| 56 | `T1 design-check-233 (ALL)` | `kept` | `agree` |  |
| 57 | `T1 design-check-242..design-check-243 (NEG)` | `repaired` | `agree` |  |
| 58 | `T2 design-check-246 (NEG)` | `kept` | `agree` |  |
| 59 | `T1 design-check-260 (NEG)` | `repaired` | `disagree` | Repair broadens base local derivation into global exclusivity (Finding 3). |
| 60 | `T1 design-check-261..design-check-262 (ONLY)` | `kept` | `agree` |  |
| 61 | `T2 design-check-266 (NEG)` | `kept` | `agree` |  |
| 62 | `T1 design-check-267 (NEG)` | `kept` | `agree` |  |
| 63 | `T2 design-check-268..design-check-269 (NEG)` | `repaired` | `agree` |  |
| 64 | `T1 design-check-276..design-check-277 (ONLY)` | `kept` | `agree` |  |
| 65 | `T1 design-check-278 (NEG)` | `kept` | `agree` |  |
| 66 | `T1 design-check-279..design-check-382 (BOUND)` | `repaired` | `disagree` | Repair adds standalone cardinality rule beyond base wildcard clause (Finding 4). |
| 67 | `T2 design-check-286 (NEG)` | `kept` | `agree` |  |
| 68 | `T2 design-check-289..design-check-290 (NEG)` | `kept` | `agree` |  |
| 69 | `T2 design-check-317..design-check-324 (NEG)` | `kept` | `agree` |  |
| 70 | `T1 design-check-325..design-check-326 (NEG)` | `kept` | `agree` |  |
| 71 | `T2 design-check-327..design-check-331 (NEG)` | `kept` | `agree` |  |
| 72 | `T1 design-check-329..design-check-330 (NEG)` | `kept` | `agree` |  |
| 73 | `T2 design-check-334..design-check-336 (NEG)` | `repaired` | `agree` |  |
| 74 | `T1 design-check-338 (NEG)` | `rationale` | `agree` |  |
| 75 | `T1 design-check-354..design-check-355 (NEG)` | `kept` | `agree` |  |
| 76 | `T2 design-check-365..design-check-367 (NEG)` | `kept` | `agree` |  |
| 77 | `T1 design-check-365..design-check-367 (ALL)` | `repaired` | `agree` |  |
| 78 | `T1 design-check-381 (NEG)` | `kept` | `agree` |  |

#### `skills/parley-design/SKILL.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 79 | `T2 design-006..design-007 (NEG)` | `kept` | `agree` |  |
| 80 | `T2 design-008..design-010 (NEG)` | `kept` | `agree` |  |
| 81 | `T1 design-025 (NEG)` | `kept` | `agree` |  |
| 82 | `T1 design-028..design-030 (ALL)` | `kept` | `agree` |  |
| 83 | `T1 design-031 (NEG)` | `kept` | `agree` |  |
| 84 | `T2 design-032..design-033 (NEG)` | `kept` | `agree` |  |
| 85 | `T2 design-035 (NEG)` | `kept` | `agree` |  |
| 86 | `T2 design-038..design-040 (NEG)` | `kept` | `agree` |  |
| 87 | `T2 design-041..design-043 (NEG)` | `kept` | `agree` |  |
| 88 | `T2 design-044..design-045 (NEG)` | `repaired` | `agree` |  |
| 89 | `T2 design-048..design-049 (NEG)` | `kept` | `agree` |  |
| 90 | `T1 design-053 (NEG)` | `rationale` | `agree` |  |
| 91 | `T1 design-111 (ONLY)` | `kept` | `agree` |  |
| 92 | `T2 design-112..design-113 (NEG)` | `repaired` | `agree` |  |

#### `skills/parley-tracker/templates/epic.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 93 | `T1 tracker-epic-026..tracker-epic-028 (NEG)` | `fixed-F6` | `agree` |  |
| 94 | `T1 tracker-epic-038 (ONLY)` | `fixed-F3` | `agree` |  |
| 95 | `T1 tracker-epic-052 (NEG)` | `kept` | `agree` |  |
| 96 | `T2 tracker-epic-058 (NEG)` | `kept` | `agree` |  |
| 97 | `T1 tracker-epic-069..tracker-epic-071 (NEG)` | `kept` | `agree` |  |

#### `skills/parley-tracker/templates/story.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 98 | `T1 tracker-story-003 (NEG)` | `fixed-F6` | `agree` |  |
| 99 | `T1 tracker-story-018 (NEG)` | `fixed-F6` | `agree` |  |
| 100 | `T1 tracker-story-032..tracker-story-034 (NEG)` | `kept` | `agree` |  |
| 101 | `T1 tracker-story-039..tracker-story-042 (NEG)` | `kept` | `agree` |  |
| 102 | `T1 tracker-story-053..tracker-story-054 (NEG)` | `kept` | `agree` |  |
| 103 | `T1 tracker-story-055 (NEG)` | `kept` | `agree` |  |
| 104 | `T1 tracker-story-067 (NEG)` | `repaired` | `agree` |  |

#### `skills/parley-tracker/templates/subtask.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 105 | `T1 tracker-subtask-019..tracker-subtask-021 (NEG)` | `kept` | `agree` |  |
| 106 | `T2 tracker-subtask-028..tracker-subtask-030 (NEG)` | `fixed-F6` | `agree` |  |
| 107 | `T1 tracker-subtask-039..tracker-subtask-041 (NEG)` | `kept` | `agree` |  |
| 108 | `T1 tracker-subtask-046 (NEG)` | `repaired` | `agree` |  |
| 109 | `T1 tracker-subtask-047 (NEG)` | `kept` | `agree` |  |
| 110 | `T1 tracker-subtask-051 (NEG)` | `kept` | `agree` |  |
| 111 | `T1 tracker-subtask-052 (NEG)` | `kept` | `agree` |  |

#### `skills/parley-tracker/SKILL.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 112 | `T1 tracker-008..tracker-009 (NEG)` | `kept` | `agree` |  |
| 113 | `T1 tracker-010..tracker-026 (NEG)` | `kept` | `agree` |  |
| 114 | `T1 tracker-017..tracker-018 (NEG)` | `repaired` | `agree` |  |
| 115 | `T2 tracker-024..tracker-025 (NEG)` | `kept` | `agree` |  |
| 116 | `T1 tracker-027..tracker-028 (ONLY)` | `kept` | `agree` |  |
| 117 | `T1 tracker-048 (NEG)` | `kept` | `agree` |  |
| 118 | `T1 tracker-051 (ALL)` | `repaired` | `agree` |  |
| 119 | `T1 tracker-078 (NEG)` | `kept` | `agree` |  |
| 120 | `T1 tracker-079 (ALL)` | `rationale` | `agree` |  |
| 121 | `T1 tracker-090..tracker-091 (NEG)` | `kept` | `agree` |  |
| 122 | `T1 tracker-119 (NEG)` | `repaired` | `agree` |  |
| 123 | `T2 tracker-120..tracker-121 (NEG)` | `kept` | `agree` |  |
| 124 | `T1 tracker-138..tracker-139 (NEG)` | `repaired` | `agree` |  |
| 125 | `T2 tracker-144 (NEG)` | `kept` | `agree` |  |
| 126 | `T2 tracker-151..tracker-153 (NEG)` | `rationale` | `agree` |  |
| 127 | `T1 tracker-160..tracker-161 (NEG)` | `kept` | `agree` |  |
| 128 | `T1 tracker-162..tracker-163 (ONLY)` | `kept` | `agree` |  |
| 129 | `T1 tracker-164 (ALL)` | `kept` | `agree` |  |
| 130 | `T1 tracker-173..tracker-174 (NEG)` | `kept` | `agree` |  |
| 131 | `T1 tracker-181..tracker-182 (BOUND)` | `repaired` | `agree` |  |
| 132 | `T1 tracker-185 (NEG)` | `kept` | `agree` |  |
| 133 | `T1 tracker-186 (NEG)` | `kept` | `agree` |  |
| 134 | `T1 tracker-188 (NEG)` | `rationale` | `agree` |  |
| 135 | `T1 tracker-188 (ONLY)` | `rationale` | `agree` |  |
| 136 | `T1 tracker-191..tracker-192 (ONLY)` | `kept` | `agree` |  |
| 137 | `T2 tracker-218 (ALL)` | `repaired` | `agree` |  |
| 138 | `T1 tracker-235..tracker-236 (NEG)` | `repaired` | `agree` |  |
| 139 | `T1 tracker-240 (NEG)` | `kept` | `agree` |  |
| 140 | `T1 tracker-242 (NEG)` | `repaired` | `agree` |  |
| 141 | `T2 tracker-243..tracker-244 (NEG)` | `repaired` | `agree` |  |
| 142 | `T1 tracker-249..tracker-250 (NEG)` | `repaired` | `agree` |  |
| 143 | `T1 tracker-256 (NEG)` | `repaired` | `agree` |  |
| 144 | `T1 tracker-287 (NEG)` | `kept` | `agree` |  |
| 145 | `T1 tracker-288..tracker-289 (NEG)` | `kept` | `agree` |  |
| 146 | `T1 tracker-297 (NEG)` | `kept` | `agree` |  |
| 147 | `T1 tracker-300..tracker-301 (NEG)` | `fixed-F3` | `agree` |  |
| 148 | `T1 tracker-300..tracker-301 (ONLY)` | `fixed-F3` | `agree` |  |
| 149 | `T1 tracker-305..tracker-306 (ALL)` | `kept` | `agree` |  |
| 150 | `T1 tracker-318..tracker-319 (ONLY)` | `kept` | `agree` |  |
| 151 | `T1 tracker-320..tracker-321 (NEG)` | `kept` | `agree` |  |

#### `skills/parley-worktrees/SKILL.md`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 152 | `T1 worktrees-002..worktrees-003 (NEG)` | `rationale` | `disagree` | Frontmatter description is verbatim from 47f0215 with `without collisions` at C:L5-6; disposition should be `kept`, not `rationale`. |
| 153 | `T1 worktrees-013..worktrees-014 (NEG)` | `rationale` | `agree` |  |
| 154 | `T1 worktrees-013..worktrees-014 (ALL)` | `rationale` | `agree` |  |
| 155 | `T1 worktrees-015..worktrees-018 (NEG)` | `kept` | `agree` |  |
| 156 | `T1 worktrees-019..worktrees-022 (NEG)` | `kept` | `agree` |  |
| 157 | `T1 worktrees-021 (NEG)` | `kept` | `agree` |  |
| 158 | `T1 worktrees-023 (ONLY)` | `fixed-F3` | `agree` |  |
| 159 | `T1 worktrees-024..worktrees-028 (ALL)` | `fixed-F4` | `agree` |  |
| 160 | `T1 worktrees-065 (ONLY)` | `kept` | `agree` |  |
| 161 | `T1 worktrees-083 (ALL)` | `kept` | `agree` |  |
| 162 | `T2 worktrees-084..worktrees-085 (NEG)` | `kept` | `agree` |  |
| 163 | `T1 worktrees-091 (ALL)` | `kept` | `agree` |  |
| 164 | `T1 worktrees-161..worktrees-163 (NEG)` | `kept` | `agree` |  |
| 165 | `T1 worktrees-161..worktrees-163 (ONLY)` | `kept` | `agree` |  |
| 166 | `T1 worktrees-175..worktrees-176 (ALL)` | `kept` | `agree` |  |
| 167 | `T1 worktrees-189 (NEG)` | `kept` | `agree` |  |
| 168 | `T1 worktrees-213..worktrees-214 (ONLY)` | `repaired` | `agree` |  |
| 169 | `T2 worktrees-215 (NEG)` | `kept` | `agree` |  |
| 170 | `T1 worktrees-220 (ONLY)` | `kept` | `agree` |  |
| 171 | `T2 worktrees-231 (NEG)` | `kept` | `agree` |  |
| 172 | `T2 worktrees-234 (NEG)` | `kept` | `agree` |  |
| 173 | `T1 worktrees-236 (NEG)` | `kept` | `agree` |  |
| 174 | `T1 worktrees-271..worktrees-272 (ALL)` | `repaired` | `disagree` | Repair turns schema description into a mandatory `worktree` object on every subtask, conflicting with `worktree: n/a` (Finding 1). |
| 175 | `T1 worktrees-279 (NEG)` | `repaired` | `agree` |  |
| 176 | `T1 worktrees-284 (ALL)` | `kept` | `agree` |  |
| 177 | `T2 worktrees-288..worktrees-290 (NEG)` | `kept` | `agree` |  |
| 178 | `T1 worktrees-329 (NEG)` | `rationale` | `agree` |  |
| 179 | `T1 worktrees-330 (NEG)` | `kept` | `agree` |  |
| 180 | `T1 worktrees-335 (ALL)` | `kept` | `agree` |  |
| 181 | `T1 worktrees-337 (NEG)` | `kept` | `agree` |  |
| 182 | `T1 worktrees-342 (NEG)` | `kept` | `agree` |  |
| 183 | `T1 worktrees-343 (BOUND)` | `kept` | `agree` |  |
| 184 | `T1 worktrees-355 (NEG)` | `kept` | `agree` |  |
| 185 | `T1 worktrees-356 (NEG)` | `kept` | `agree` |  |
| 186 | `T1 worktrees-357..worktrees-358 (NEG)` | `fixed-F3` | `agree` |  |
| 187 | `T1 worktrees-359..worktrees-360 (ONLY)` | `fixed-F3` | `agree` |  |
| 188 | `T1 worktrees-359..worktrees-360 (ALL)` | `fixed-F3` | `agree` |  |
| 189 | `T1 worktrees-363 (ONLY)` | `fixed-F3` | `agree` |  |
| 190 | `T1 worktrees-367..worktrees-368 (NEG)` | `fixed-F3` | `agree` |  |
| 191 | `T1 worktrees-369 (NEG)` | `fixed-F3` | `agree` |  |

#### `skills/parley-design-check/SKILL.md (new entries after repair)`

| # | Row ID | Disposition | Verdict | Reason |
| ---: | --- | --- | --- | --- |
| 192 | `T2 design-check-125..design-check-128 (NEG)` | `repaired` | `agree` |  |
| 193 | `T2 design-check-129..design-check-130 (NEG)` | `kept` | `agree` |  |

### Search for actor, condition, or consequence drift in 36 unflagged rule-map rows

`PRIMARY` The mechanical screen checks only restriction-word counts. It misses changes in actor, condition, target, or consequence.
I scanned all 619 unflagged rewritten rows (`length >= 35`) across all 11 maps for actor, condition, target, or consequence shifts.
I inspected 36 substantive unflagged rows across all 11 files against full base (`47f0215`) and candidate (`975e6b9`) paragraphs.
In this 36-row check, 35 rows preserve actor, condition, and consequence. One row (`bidding-106`) introduces a target-file drift that tells the agent to edit a packaged template directly (Finding 2).

| # | File | Rule ID | Base (`47f0215`) | Candidate (`975e6b9`) | Actor, condition, consequence check |
| ---: | --- | --- | --- | --- | --- |
| 1 | `skills/parley-deck/SKILL.md` | `deck-002` | `B:L197` `The canonical protocol artifact must be created by the agent whose ID appears in the file path or signoff block.` | `C:L197` `The named agent writes its file or signoff.` | Intact: actor, condition, and consequence match base. |
| 2 | `skills/parley-deck/SKILL.md` | `deck-008` | `B:L205` `For headless CLI participants, give the agent one exact output path and enough workspace-write permission to create that file.` | `C:L204` `Give each headless CLI participant one exact output path with workspace-write permission.` | Intact: actor, condition, and consequence match base. |
| 3 | `skills/parley-deck/SKILL.md` | `deck-009` | `B:L205` `If the CLI cannot write the file, stop and report the blocker instead of silently writing the participant file yourself.` | `C:L205` `If it cannot write, stop.` | Intact: actor, condition, and consequence match base. |
| 4 | `skills/parley-design/SKILL.md` | `design-027` | `B:L24` `- An existing interface must be audited against a contract rather than against opinion.` | `C:L30` `- An existing interface needs an audit against a contract.` | Intact: actor, condition, and consequence match base. |
| 5 | `skills/parley-design/SKILL.md` | `design-056` | `B:L58` `This floor is **system-blind** — widening the ratified ramp does not satisfy it, because an implementer will otherwise legalise its own output by editing the system.` | `C:L49` `Changing the ratified ramp cannot excuse low contrast.` | Intact: actor, condition, and consequence match base. |
| 6 | `skills/parley-design/SKILL.md` | `design-060` | `B:L64` `Anything above budget MUST be named and motivated in the direction's Signature.` | `C:L51` `Name and justify each excess in the direction's Signature.` | Intact: actor, condition, and consequence match base. |
| 7 | `skills/parley-design/SKILL.md` | `design-077` | `B:L77` `Read exactly the set for the phase you are in, so every participant loads identical bytes.` | `C:L69` `Read only the set for your phase.` | Intact in context: `Read only the set for your phase.` plus `Each participant reads identical bytes.` matches base `Read exactly the set ... Do not read the rest.`; minor lower-bound nuance noted as advisory. |
| 8 | `skills/parley-design-check/SKILL.md` | `design-check-086` | `B:L86` `One requirement runs through the scanner: the file the browser applies and the file the checker reads have to be one file, or a declaration below the defect ships unjudged.` | `C:L83` `The scanner must read the declarations that the browser applies, including declarations below a syntax defect.` | Intact: actor, condition, and consequence match base. |
| 9 | `skills/parley-design-check/SKILL.md` | `design-check-104` | `B:L110` `So each token type has exactly one consumer, named in the table at the head of `lib/css.js` beside the passes that call it, and the rule that table encodes is: **a pass may decide what a token means for its own purpose, and may never decide where that token ends.** A second reading of a token is the defect, not the disagreement it produces.` | `C:L89` `Each pass interprets the token for its own purpose. A pass must never decide where a token ends.` | Intact: actor, condition, and consequence match base. |
| 10 | `skills/parley-design-check/SKILL.md` | `design-check-148` | `B:L162` `L1 claims the canonical subset, so a key the subset does not admit — an `x-` extension key included — is a violation of it rather than a construct the checker privately tolerates.` | `C:L111` `L1 rejects all keys outside the subset, including `x-` extension keys.` | Intact: actor, condition, and consequence match base. |
| 11 | `skills/parley-design-check/SKILL.md` | `design-check-192` | `B:L214` `\| recusal (§5 rule 2) \| the critique's **artifact path**, not its `agent` field; a declared agent that disagrees with the file it is written in fails on its own, and an id minted from a proposer's own fails where it critiques that proposer's direction \|` | `C:L143` `The critique's artifact path identifies its author.` | Intact: actor, condition, and consequence match base. |
| 12 | `skills/parley-design-check/SKILL.md` | `design-check-359` | `B:L364` `A detector must ship a fixture that fails and a fixture that passes, under `test/fixtures/<detector-name>/{fail,pass}`.` | `C:L235` `Supply failing and passing fixtures under `test/fixtures/<detector-name>/{fail,pass}`.` | Intact: actor, condition, and consequence match base. |
| 13 | `skills/parley-tracker/SKILL.md` | `tracker-021` | `B:L27` `- Sync is **one-way (file → tracker)** by default.` | `C:L20` `- The default sync direction is file to tracker.` | Intact: actor, condition, and consequence match base. |
| 14 | `skills/parley-tracker/SKILL.md` | `tracker-082` | `B:L100` `It must surface any constraint that materially alters the outcome, because a stakeholder may read only this block.` | `C:L85` `Include any constraint that materially changes the outcome.` | Intact: actor, condition, and consequence match base. |
| 15 | `skills/parley-tracker/SKILL.md` | `tracker-150` | `B:L195` `- **NFR ACs are required** where the item touches perf, security, or availability, and are **forbidden from being implied** — write them as measurable bullets with `Verify:`.` | `C:L154` `If the item affects performance, security, or availability, include a measurable NFR bullet with `Verify:`. Never leave a required NFR implicit.` | Intact: actor, condition, and consequence match base. |
| 16 | `skills/parley-tracker/SKILL.md` | `tracker-203` | `B:L270` `- **Epic DoD:** all child stories are `done`; all epic ACs pass their `Verify:`; non-goals respected (no scope-creep commits in the diff).` | `C:L195` `The epic cannot be complete if its diff contains a commit outside the stated scope.` | Intact: actor, condition, and consequence match base. |
| 17 | `skills/parley-tracker/SKILL.md` | `tracker-274` | `B:L359` `Map the neutral schema to the target tracker at the edge — for example:` | `C:L263` `The connector maps the neutral fields to the tracker.` | Intact: C:L263 names the connector explicitly as actor; matches base connector boundary. |
| 18 | `skills/parley-tracker/templates/epic.md` | `tracker-epic-043` | `B:L49` `Do not: implement mechanics in the core protocol — that belongs in the skill.` | `C:L38` `Do not implement ticket mechanics in the core protocol.` | Intact: actor, condition, and consequence match base. |
| 19 | `skills/parley-tracker/templates/epic.md` | `tracker-epic-045` | `B:L51` `Assumption policy: if a required behaviour, schema, or interface is missing, stop and ask through the configured Parley/tracker channel — never invent it.` | `C:L40` `If a required behaviour, schema, or interface is missing, stop.` | Intact: actor, condition, and consequence match base. |
| 20 | `skills/parley-tracker/templates/story.md` | `tracker-story-041` | `B:L44` `Dependencies: validate must exit 0 before a claim is written.` | `C:L35` `Validation must exit 0 before the command writes one atomic frontmatter edit.` | Intact: actor, condition, and consequence match base. |
| 21 | `skills/parley-tracker/templates/story.md` | `tracker-story-052` | `B:L55` `Read the whole ticket before claiming, then run the gap-scan; if any required slot is missing and not `n/a`, do NOT claim — return `BLOCKED: <slot>`.` | `C:L43` `If a required slot lacks a value or `n/a`, refuse the claim. Return `BLOCKED: <slot>`.` | Intact: actor, condition, and consequence match base. |
| 22 | `skills/parley-tracker/templates/subtask.md` | `tracker-subtask-038` | `B:L41` `on fail, exit non-zero and write nothing.` | `C:L35` `On failure, exit non-zero without a write.` | Intact: actor, condition, and consequence match base. |
| 23 | `skills/parley-tracker/templates/subtask.md` | `tracker-subtask-053` | `B:L56` `- broaden the `files` scope beyond this subtask without recording it in IMPLEMENTATION.md` | `C:L49` `- Record an expansion of the `files` scope in `IMPLEMENTATION.md` before work outside this subtask.` | Intact: actor, condition, and consequence match base. |
| 24 | `skills/parley-worktrees/SKILL.md` | `worktrees-051` | `B:L55` `The add-on **REFUSES** (or warns and requires an explicit, recorded override) when two concurrent sessions declare **intersecting file sets**.` | `C:L52` `Before concurrent sessions start, check their declared file sets. For an intersection, refuse or warn and require an explicit recorded override (§6).` | Intact: actor, condition, and consequence match base. |
| 25 | `skills/parley-worktrees/SKILL.md` | `worktrees-149` | `B:L188` `> **Existing-or-create pattern.** Apply this same form > (`git worktree add "<path>" <branch> 2>/dev/null \|\| git worktree add -b <branch> "<path>" <base>`) > anywhere a worktree is added for a branch another agent or the runtime may have already > created — the integration branch, a per-implementer feature branch, and the round > sub-branches in §3.2.` | `C:L165` `Use this pattern for integration, implementer, and optional round branches (§3.2).` | Intact: C:L165 keeps the `when a branch may already exist` condition and lists all three branch classes. |
| 26 | `skills/parley-worktrees/SKILL.md` | `worktrees-240` | `B:L335` `A repo MAY map this onto its existing branch convention; if it does, record the mapping in `IMPLEMENTATION.md` so every agent sees the same base.` | `C:L278` `Record that mapping in `IMPLEMENTATION.md` so all agents use the same base.` | Intact in context: C:L278 `A repository may use its own branch convention. Record that mapping ...` keeps optionality and conditional trigger. |
| 27 | `skills/parley-worktrees/SKILL.md` | `worktrees-263` | `B:L361` `A `paused` status is allowed when an agent must stop mid-build but keep its worktree alive (it holds the claim without consuming active build resources).` | `C:L306` `Use `paused` to retain the claim and worktree during a build interruption without active build resources.` | Intact: C:L306 preserves the actor, condition (`during a build interruption`), and claim-retention effect. |
| 28 | `skills/parley-worktrees/SKILL.md` | `worktrees-265` | `B:L367` `- An agent claims by editing **only its own row, or an `open` row** — never another agent's `claimed`/`in-progress` row.` | `C:L310` `- Claim only your own row or an `open` row.` | Intact: C:L310 pairs `Claim only your own row or an open row.` with `Leave another agent's claimed or in-progress row alone.` |
| 29 | `skills/parley-bidding/SKILL.md` | `bidding-054` | `B:L37` `Stop on hard eligibility, deadline, authority, signature, or mandatory-evidence failure unless a human explicitly chooses `pursue-with-conditions`.` | `C:L49` `Stop for a hard eligibility, deadline, authority, signature, or mandatory-evidence failure.` | Intact: C:L49 keeps all five failure conditions and mandatory stop. |
| 30 | `skills/parley-bidding/SKILL.md` | `bidding-055` | `B:L37` `Stop on hard eligibility, deadline, authority, signature, or mandatory-evidence failure unless a human explicitly chooses `pursue-with-conditions`.` | `C:L49` `Continue only if a human explicitly selects `pursue-with-conditions`.` | Intact: C:L49 keeps human actor and exact `pursue-with-conditions` override. |
| 31 | `skills/parley-bidding/SKILL.md` | `bidding-104` | `B:L72` `A platform adapter may impose stricter gates but never weaker ones.` | `C:L84` `It cannot weaken one.` | Intact: actor, condition, and consequence match base. |
| 32 | `skills/parley-bidding/SKILL.md` | `bidding-106` | `B:L76` `Build an atomic requirements register from `assets/templates/requirements-register.csv`.` | `C:L88` `Record each requirement separately in `assets/templates/requirements-register.csv`.` | DRIFT (Finding 2): changes source template (`from`) into direct edit target (`in`), instructing agents to write into the packaged template instead of `work/requirements-register.csv`. |
| 33 | `skills/parley-bidding/SKILL.md` | `bidding-152` | `B:L136` `the state tool fails closed if it cannot prove that no other bid is in the irreversible window.` | `C:L148` `The state tool refuses entry unless it can exclude another bid in that window.` | Intact: C:L148 preserves fail-closed refusal by the state tool. |
| 34 | `skills/parley-bidding/assets/templates/qualification-brief.md` | `qualification-brief-008` | `B:L12` `- [ ] Mandatory evidence available by deadline` | `C:L12` `- [ ] Confirm that mandatory evidence is available by the deadline.` | Intact: actor, condition, and consequence match base. |
| 35 | `skills/parley-bidding/assets/templates/qualification-brief.md` | `qualification-brief-011` | `B:L15` `- [ ] Mandatory delivery, hosting, location, security, and third-party constraints feasible` | `C:L15` `- [ ] Confirm that delivery can meet mandatory delivery, hosting, location, security, and third-party constraints.` | Intact: actor, condition, and consequence match base. |
| 36 | `skills/parley-bidding/assets/templates/bid-book.md` | `bid-book-036` | `B:L37` `- Portal operator / click approver:` | `C:L37` `- Portal operator and approver for the click:` | Intact: actor, condition, and consequence match base. |

## Findings

### [MINOR] 1. Repair mandates a `worktree` object on every subtask ticket (`skills/parley-worktrees/SKILL.md:315`)

- **Criteria:** AC-8 (`rule-maps/worktrees.md` `worktrees-271` to `worktrees-272`, `rule-maps/restriction-screen.md:244`).
- **File and line:** `skills/parley-worktrees/SKILL.md:315` (`PRIMARY`, `git show 975e6b9:skills/parley-worktrees/SKILL.md`).
- **Base text (`47f0215:skills/parley-worktrees/SKILL.md:376-379`):**

```text
When the companion `parley-tracker` add-on is in use, each subtask ticket carries a
`worktree: { path, branch, base }` field; claiming the ticket (a frontmatter
`status`/`assignee`/`worktree` edit) is the same act as claiming a row here, expressed
at the ticket layer. The set of subtask files plays the role of the lock manifest. No
```

- **New text (`975e6b9:skills/parley-worktrees/SKILL.md:315`):**

```text
With `parley-tracker`, record `worktree: { path, branch, base }` on every subtask ticket. The `status`, `assignee`, and `worktree` edit records the equivalent claim in the ticket. The subtask files serve as the lock manifest. Neither form needs a claim server.
```

- **Defect:** Base describes the schema slot that each subtask carries. The cycle-2 repair converts that description into an imperative rule that requires a `{ path, branch, base }` object on every subtask ticket. That adds a rule absent from base. It also conflicts with `parley-tracker`, where `worktree: n/a` is valid without an isolated worktree (`skills/parley-tracker/SKILL.md:110`, `skills/parley-tracker/templates/subtask.md:14`).
- **Proposed fix:** Replace `skills/parley-worktrees/SKILL.md:315` with:

```markdown
With `parley-tracker`, each subtask ticket carries a `worktree: { path, branch, base }` field. The `status`, `assignee`, and `worktree` edit records the equivalent claim in the ticket. The subtask files serve as the lock manifest. Neither form needs a claim server.
```

  Update `worktrees-271` and `worktrees-272` in `rule-maps/worktrees.md`, update row `T1 worktrees-271..worktrees-272 (ALL)` in `rule-maps/restriction-screen.md`, and regenerate `skills/parley-worktrees/parley-addon.json`.

### [MINOR] 2. Rewrite changes source template into direct edit target (`skills/parley-bidding/SKILL.md:88`)

- **Criteria:** AC-8 (`rule-maps/bidding.md` `bidding-106`, unflagged by `restriction-screen.py`).
- **File and line:** `skills/parley-bidding/SKILL.md:88` (`PRIMARY`, `git show 975e6b9:skills/parley-bidding/SKILL.md`).
- **Base text (`47f0215:skills/parley-bidding/SKILL.md:76`):**

```text
Build an atomic requirements register from `assets/templates/requirements-register.csv`. Separate:
```

- **New text (`975e6b9:skills/parley-bidding/SKILL.md:88`):**

```text
Record each requirement separately in `assets/templates/requirements-register.csv`. Keep these distinctions.
```

- **Defect:** The change from `Build ... from` to `Record ... in` shifts the target from a workspace copy to the packaged template file. `scripts/init_bid_workspace.py:124` copies `requirements-register.csv` to `<workspace>/work/requirements-register.csv`, and `scripts/completeness_lint.py:118` reads `<workspace>/work/requirements-register.csv`. Direct edits to `assets/templates/requirements-register.csv` mutate the skill package, break `parley-addon.json` verification, and leave the workspace register empty.
- **Proposed fix:** Replace `skills/parley-bidding/SKILL.md:88` with:

```markdown
Build an atomic requirements register from `assets/templates/requirements-register.csv`. Keep these distinctions.
```

  Update `bidding-106` in `rule-maps/bidding.md` and regenerate `skills/parley-bidding/parley-addon.json`.

### [NIT] 3. Ban-list repair broadens local non-configuration rule into global exclusivity (`skills/parley-design-check/SKILL.md:181`)

- **Criteria:** AC-8 (`rule-maps/design-check.md` `design-check-260`, `rule-maps/restriction-screen.md:87`).
- **File and line:** `skills/parley-design-check/SKILL.md:181` (`PRIMARY`, `git show 975e6b9:skills/parley-design-check/SKILL.md`).
- **Base text (`47f0215:skills/parley-design-check/SKILL.md:275-276`):**

```text
  the gate entry because the canonical frontmatter subset stops one level above that. The
  ban list is not configured here: it is derived from the registry, as `RULES.md` derives it.
```

- **New text (`975e6b9:skills/parley-design-check/SKILL.md:181`):**

```text
- Any run artifact can declare `g1-signatures`. Use one `{direction: <handle>, fires: [...]}` entry per direction. Write each fired ID as `rule-id=the declared value that evidenced it`. A flat list fits the canonical frontmatter depth limit. Only the registry defines the ban list.
```

- **Defect:** Base states two facts. The checker does not configure the ban list locally. Instead, it derives it from the registry as `RULES.md` does (`class: slop`, `tier: T0`). `Only the registry defines the ban list.` omits the local non-configuration rule and drops the `RULES.md` derivation method. It also reads as an exclusivity claim over who defines the ban list rather than how the checker derives it.
- **Proposed fix:** Replace `skills/parley-design-check/SKILL.md:181` with:

```markdown
- Any run artifact can declare `g1-signatures`. Use one `{direction: <handle>, fires: [...]}` entry per direction. Write each fired ID as `rule-id=the declared value that evidenced it`. A flat list fits the canonical frontmatter depth limit. Never configure the ban list here. Derive it from the registry as `RULES.md` does.
```

  Update `design-check-260` in `rule-maps/design-check.md`, update row `T1 design-check-260 (NEG)` in `rule-maps/restriction-screen.md`, and regenerate `skills/parley-design-check/parley-addon.json`.

### [NIT] 4. Waiver repair adds a standalone rule beyond the base wildcard clause (`skills/parley-design-check/SKILL.md:191`)

- **Criteria:** AC-8 (`rule-maps/design-check.md` `design-check-279` to `design-check-382`, `rule-maps/restriction-screen.md:94`).
- **File and line:** `skills/parley-design-check/SKILL.md:191` (`PRIMARY`, `git show 975e6b9:skills/parley-design-check/SKILL.md`).
- **Base text (`47f0215:skills/parley-design-check/SKILL.md:301-304`):**

```text
entry cannot mean the narrowest scope in one place and any scope at all in the other. An
entry is rejected, and its finding stays in the ledger, when it names more than one rule through a
wildcard, scopes wider than a path, has expired, names no grantor, or carries a
counter-signature whose independence the checker cannot establish — including the grantor's
```

- **New text (`975e6b9:skills/parley-design-check/SKILL.md:191`):**

```text
Require exactly one rule ID. Reject wildcard IDs, scopes wider than a path, expired entries, and entries without a grantor. Reject a waiver if the checker cannot establish countersignature independence. Every rejected waiver leaves its finding open in the ledger.
```

- **Defect:** Line 189 already states `Each entry needs a rule ID`. Base line 302 rejects an entry that `names more than one rule through a wildcard` (`lib/engine.js:280` checks `/[*?]/`). A separate imperative `Require exactly one rule ID.` duplicates line 189 and shifts the rule from wildcard rejection to a cardinality requirement.
- **Proposed fix:** Replace `skills/parley-design-check/SKILL.md:191` with:

```markdown
Reject an entry that names more than one rule through a wildcard. Reject scopes wider than a path, expired entries, and entries without a grantor. Reject a waiver if the checker cannot establish countersignature independence. Every rejected waiver leaves its finding open in the ledger.
```

  Update `design-check-279` in `rule-maps/design-check.md`, update row `T1 design-check-279..design-check-382 (BOUND)` in `rule-maps/restriction-screen.md`, and regenerate `skills/parley-design-check/parley-addon.json`.

## Advisory prose-style notes (Appendix B, non-blocking)

These notes are advisory per Appendix B and do not block close or release.

1. **`skills/parley-design-check/SKILL.md:91` (inverted word order):** `Only when a rule is innermost can { open a rule, } close one, or ; end a declaration.` (19 words). Standard subject-first order reads more directly in STE (`{ opens a rule, } closes one, and ; ends a declaration only when a rule is innermost.`).
2. **`skills/parley-tracker/SKILL.md:147` (compound imperative):** `Put those details in [T] and reference that section.` (9 words). Two short imperatives share one sentence. Split them into two sentences if you edit this line again.
3. **`skills/parley-design/SKILL.md:69` (phase read-set wording):** `Read only the set for your phase.` conveys the upper bound (`Do not read the rest.`), while base `B:L77` says `Read exactly the set`. Together with `Each participant reads identical bytes.` the meaning holds, and the file has only 24 B of budget slack.
4. **`rule-maps/restriction-screen.md:222` (screen disposition label):** Row `T1 worktrees-002..worktrees-003 (NEG)` records `rationale`. However, the frontmatter description (`C:L3-6`) stays verbatim from `47f0215` and retains `without collisions` at `C:L5-6`. Change that disposition to `kept` during the next map refresh.

## Open questions

1. Should `codex-1` apply Findings 1 through 4 in fix-up cycle 3? Those edits touch three manifests (`parley-worktrees`, `parley-bidding`, and `parley-design-check`) and keep `skills/parley-design/SKILL.md` untouched within its 6,695-byte cap.

## Verdict

**Fixes required.** Two `MINOR` AC-8 defects (Findings 1 and 2) and two `NIT` overreaches (Findings 3 and 4) stay open at `975e6b9`.
