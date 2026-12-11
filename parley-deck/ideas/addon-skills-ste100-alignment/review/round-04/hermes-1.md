---
agent: hermes-1
idea: addon-skills-ste100-alignment
review-round: 4
date: 2026-12-11
reviewed-commit: 210bfc5edd834ccd29ac5c0420d46ef17273e2a2
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
prior-candidate: 975e6b9ee6b11350c67ffbf907db9d9e187879f8
deck-commit: 527406cb20e87d29dd9abaded99d65fe52c63406
responding-to:
  - parley-deck/ideas/addon-skills-ste100-alignment/review/round-03/hermes-1.md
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

Commit `210bfc5` closes all four round-03 findings byte for byte.
It passes AC-1 through AC-7 and AC-9 under Python 3.15.3.
Independent verification of all 45 cycle-3 repairs, all new restriction-screen entries, and all 720 inventoried rows found two `NIT` AC-8 defects.
Finding 1 identifies a truncated candidate quote (`8.`) in `rule-maps/bidding.md` row `bidding-136`.
Finding 2 identifies a stale version-history claim in `skills/parley-worktrees/SKILL.md:401` (`worktrees-370`) that conflicts with F2.

## Refutation attempts

`PRIMARY` Before I ran the evidence script, `uptime` returned `load averages: 4.09 4.28 3.90` and `memory_pressure` returned `46%` free.
`sysctl vm.swapusage` returned `used = 11006.38M`.
I ran `PATH="/opt/homebrew/bin:$PATH" sh ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/tools/ac-evidence.sh > /tmp/ac-evidence-review-04.txt 2>&1` once in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill`.
The script exited 0. I started no other heavy job while it ran.

### Comparison with facilitator evidence (`ac-evidence-210bfc5.txt`)

`PRIMARY` I ran `diff -u /Users/tomasfecko/AI_WORKSPACE/parley-deck/runs-handoff/addons-ste100-2026-12-11/ac-evidence-210bfc5.txt /tmp/ac-evidence-review-04.txt`.
Every file SHA-256 hash, byte count, template validation line, and `ste-measure.py` row matched byte for byte.
Every Node test total, Python 3.15 total, manifest hash, cache count, and `map-check.py` row matched byte for byte.
The diff showed three metadata or timing differences:

1. `deck HEAD`: the facilitator file shows `c6a47d7c0135ffb08ba31fc6069d8bbec6b7ebcf`. My run shows `527406cb20e87d29dd9abaded99d65fe52c63406`, after the screen and row-extract commits.
2. `date`: the facilitator file shows `2026-12-11T12:24:11Z`. My run shows `2026-12-11T12:26:34Z`.
3. `test/ste100.test.js` timing: the facilitator file shows `0.201458ms` and `duration_ms 143.8745`. My run shows `0.203583ms` and `duration_ms 148.108208`.

### Acceptance criteria AC-1 to AC-9 at `210bfc5`

Every hash, byte count, and test total below comes verbatim from `/tmp/ac-evidence-review-04.txt`.

- **AC-1 (Protocol copies and `recommendedCli`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:9-13` and `:45-47`:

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

- **AC-2 (Frozen design references and `registry-digest`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:15-26`:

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

- **AC-3 and AC-4 (Writing sections, §15 blocks, and `test/ste100.test.js`: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:71-81`:

```text
$ node --test --test-concurrency=1 test/ste100.test.js 2>&1 | tail -9
✔ bidding uses a neutral trigger and worktrees uses the package version (0.203583ms)
ℹ tests 7
ℹ suites 0
ℹ pass 7
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 148.108208
[exit 0]
```

  `PRIMARY` I compared all five writing sections, all five §15 blocks, and both core spans against `FINAL.md` at `210bfc5`.
  The Python check over `git show 210bfc5:<path>` matched every block byte for byte.
  It also reconstructed `skills/parley-deck/SKILL.md` exactly from `47f0215` plus the two `FINAL.md` spans:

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
CORE exact reconstruction: match=True
```

  `PRIMARY` The exact E3b paragraph in `FINAL.md:343` matches `skills/parley-bidding/SKILL.md` and `references/parley-integration.md` byte for byte.

- **AC-5 (Byte budgets and core edits: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:28-43`:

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
   22125 skills/parley-design-check/SKILL.md
   19291 skills/parley-tracker/SKILL.md
   23199 skills/parley-worktrees/SKILL.md
   14418 skills/parley-bidding/SKILL.md
   79033 total
[exit 0]
```

  `skills/parley-design/SKILL.md` uses `6,691` B (`<= 6,695` B), with 4 B slack.
  The four design doctrine files total `65,532` B (`<= 65,536` B), with 4 B slack.
  Core `skills/parley-deck/SKILL.md` uses `19,966` B (`<= 20,000` B), with 34 B slack.

- **AC-6 (F1 to F7, Observation 2, and strict validation: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:49-55`:

```text
$ node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates 2>&1 | sed 's|.*/skills/|skills/|'
skills/parley-tracker/templates/epic.md
skills/parley-tracker/templates/story.md
skills/parley-tracker/templates/subtask.md

All 3 ticket(s) passed validation.
[exit 0]
```

  `test/ste100.test.js` passes all 7 tests.
  `validate.js --strict --dir` passes all three tracker templates with exit 0.

- **AC-7 (Advisory `ste-measure.py` and STE check on changed prose: PASS with advisory notes).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:57-69`:

```text
$ python3 -I ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md
file                                                        sent  >20w  >25w  %>25  max par>6 emdash  semi  pass ing/100w
skills/parley-design/SKILL.md                                 84     0     0     0   19     0      0     0     0      1.8
skills/parley-design-check/SKILL.md                          237     0     0     0   19     0      0     0     1      2.1
skills/parley-tracker/SKILL.md                               215     0     0     0   20     0      3     0     0      0.8
skills/parley-tracker/templates/epic.md                       43     2     0     0   23     0      4     0     0      1.5
skills/parley-tracker/templates/story.md                      52     3     0     0   24     0      3     0     1      1.8
skills/parley-tracker/templates/subtask.md                    48     1     0     0   22     0      3     0     1      2.7
skills/parley-worktrees/SKILL.md                             193     0     0     0   19     0      0     0     4      1.7
skills/parley-bidding/SKILL.md                               166     1     0     0   24     0      7    12     1      1.3
skills/parley-bidding/assets/templates/bid-book.md            16     0     0     0    7     0      0     0     0      2.4
lls/parley-bidding/assets/templates/qualification-brief.md    12     0     0     0   15     0      0     0     0      1.7
[exit 0]
```

  All ten files report `>25w = 0` and `par>6 = 0`.
  I checked all 45 changed Markdown lines in `git diff 975e6b9 210bfc5` sentence by sentence.
  Every changed prose sentence stays at or below 19 words, and every changed paragraph stays at or below 6 sentences.
  Only the two Gherkin criteria in `skills/parley-tracker/templates/story.md:53-54` exceed 20 words (`22` and `24` words with required tokens).
  All changed verbs use active voice and permitted tenses, with zero `-ing` verb forms.
  See the separate advisory prose-style notes below for non-blocking observations.

- **AC-8 (Rule maps, restriction screen, token screen, and complete 720-row audit: FAIL, two `NIT` defects found).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:115-128`:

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

  `PRIMARY` Every blob hash in the 11 clause maps and `rule-maps/restriction-screen.md` matches `git rev-parse 210bfc5:<path>`.
  `PRIMARY` I ran `token-screen.py ../addons-ste100-skill 47f0215 210bfc5 parley-deck/ideas/addon-skills-ste100-alignment/rule-maps`.
  Its output matched `tools/token-screen-210bfc5.txt` byte for byte (`54` lines, `42` entries).
  Independent review of all 720 inventoried rows and all 45 cycle-3 repairs found two `NIT` defects (Findings 1 and 2).

- **AC-9 (Version `2.22.0`, manifests, and full suite: PASS).** `PRIMARY` Copied verbatim from `/tmp/ac-evidence-review-04.txt:45-47` and `:83-113`:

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
parley-design-check: ok (126 files, sha256:4641003c0d54acc79ea694078a0c6bccd37881aa1792bc142d333e264a312898)
parley-tracker: ok (8 files, sha256:a3e2c42d58fe73304747e1ae31eff30f54d0f150099100bfa672b1d206463a59)
parley-worktrees: ok (1 files, sha256:42b442d4c8e6548c2cc5ac8907d161c679068dddec0e40f4af284eda0f3de146)
[exit 0]

$ find skills/parley-bidding -name __pycache__ -o -name '*.pyc' | wc -l
       0
[exit 0]
```

  Node ran 406 tests with 0 failures. Python 3.15.3 ran 54 tests across 7 files with 0 failures.
  All six `parley-addon.json` manifests verified. Zero `__pycache__` or `.pyc` files remain under `skills/parley-bidding`.

### Audit of round-03 findings and cycle-3 consensus fixes

`PRIMARY` I ran `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill diff 975e6b9 210bfc5`.
The diff modifies 12 files (`57` insertions, `57` deletions): 7 Markdown files (`45` lines) and 5 `parley-addon.json` manifests (`12` lines).
I compared each agreed fix in `review/consensus.md` against `git show 210bfc5:<path>`, the named clause-map rows, and `rule-maps/restriction-screen.md`.
All four round-03 findings match the consensus text byte for byte with zero differences.
`rule-maps/restriction-screen.md:222` applies advisory note 4 and changes `T1 worktrees-002..worktrees-003 (NEG)` from `rationale` to `kept`.

| Round-03 item | Status | Verification against `review/consensus.md` and `210bfc5` (`PRIMARY`) |
| --- | --- | --- |
| Finding 1 [MINOR] Subtask `worktree` field | Closed | `skills/parley-worktrees/SKILL.md:315` matches `review/consensus.md:30` byte for byte. `worktrees-271`, `worktrees-272`, and `restriction-screen.md:244` updated. |
| Finding 2 [MINOR] Bidding template as source | Closed | `skills/parley-bidding/SKILL.md:88` matches `review/consensus.md:46` byte for byte. `bidding-106` updated. |
| Finding 3 [NIT] Design-check ban-list rule | Closed | `skills/parley-design-check/SKILL.md:181` matches `review/consensus.md:56` byte for byte. `design-check-260` and `restriction-screen.md:87` updated. |
| Finding 4 [NIT] Design-check wildcard condition | Closed | `skills/parley-design-check/SKILL.md:191` matches `review/consensus.md:69` byte for byte. `design-check-279` and `restriction-screen.md:94` updated; `design-check-280` and `design-check-382` keep countersignature and ledger rules. |
| AC-8 complete unflagged comparison | Partially closed | All 720 inventoried rows checked independently below (`718` `same`, `2` `differs`). Two `NIT` defects remain (Findings 1 and 2). |

### Audit of all 45 cycle-3 repairs (`975e6b9..210bfc5`)

`PRIMARY` All 45 changed Markdown lines in `git diff 975e6b9 210bfc5` match the 45 entries in `IMPLEMENTATION.md` under `### Repairs by row`.
Those 45 entries cover `52` map rows (`48` inventoried rows and `4` screen-group rows).
I compared every changed line against its complete base paragraph at `47f0215`.
None of the 45 skill edits adds a rule beyond base.
The five brief test cases verify as follows:

- `Never treat a browser click as proof.` (`skills/parley-bidding/SKILL.md:16`): matches `47f0215:12,16` (`Never: ... - treat upload as submission or a browser click as proof;`). Adds no rule.
- `Name the decision maker for each.` (`skills/parley-bidding/SKILL.md:105`): matches `47f0215:93` (`Record named human decisions for ...`). Adds no rule.
- `Use --strict --dir for backlog readiness.` (`skills/parley-tracker/SKILL.md:187`): matches `47f0215:258-259` (`Use --strict --dir for the readiness gate over a backlog.`). Adds no rule.
- The two rewritten Gherkin lines (`skills/parley-tracker/templates/story.md:53-54`): match `47f0215:70-73` (`passes the gap-scan`, `the file shows`, `a second claim is attempted`). Neither adds a rule.
- `the losing writer reads the current file` (`skills/parley-worktrees/SKILL.md:313`): matches `47f0215:373-374` (`the losing writer re-reads, picks an unclaimed boundary, and retries.`). Adds no rule.

| # | Map rows | Candidate line (`210bfc5`) | Base (`47f0215`) | Assessment against base rule |
| --- | --- | --- | --- | --- |
| 1 | `worktrees-271`, `worktrees-272` | `skills/parley-worktrees/SKILL.md:315` | `B:L376-379` | Restores description of `worktree` field (Finding 1). Matches base and consensus byte for byte; adds no rule. |
| 2 | `bidding-106` | `skills/parley-bidding/SKILL.md:88` | `B:L76` | Restores `Build ... from` template as source (Finding 2). Matches base and consensus byte for byte; adds no rule. |
| 3 | `design-check-260` | `skills/parley-design-check/SKILL.md:181` | `B:L275-276` | Restores local non-configuration rule and `RULES.md` derivation (Finding 3). Matches consensus byte for byte; adds no rule. |
| 4 | `design-check-279` | `skills/parley-design-check/SKILL.md:191` | `B:L301-304` | Restores wildcard rejection condition (Finding 4). Matches consensus byte for byte; `design-check-280` and `design-check-382` stay intact. |
| 5 | `design-005` | `skills/parley-design/SKILL.md:8` | `B:L8-10` | Restores `Bind it as the contract. Apply it. Audit the result against it.` Matches base targets; adds no rule. |
| 6 | `design-026` | `skills/parley-design/SKILL.md:29` | `B:L23` | Restores `The work changes` verbatim from base; removes broader `affects`; adds no rule. |
| 7 | `design-067` | `skills/parley-design/SKILL.md:55` | `B:L72-73` | Restores descriptive purpose of Named Rules; removes added reporting imperative from `975e6b9`; adds no rule. |
| 8 | `design-104`, `design-105` | `skills/parley-design/SKILL.md:84` | `B:L94-96` | Restores one fence per rule and general absence of generated copies; matches base; adds no rule. |
| 9 | `bidding-014` | `skills/parley-bidding/SKILL.md:16` | `B:L12, L16` | Restores `Never treat a browser click as proof.` under base `Never:` list; removes narrowed `neither`; adds no rule. |
| 10 | `bidding-015`, `bidding-016` | `skills/parley-bidding/SKILL.md:17` | `B:L12, L17` | Restores `When raw bytes are available, never identify content by filename alone.` Removes unrequested positive method; adds no rule. |
| 11 | `bidding-041` | `skills/parley-bidding/SKILL.md:39` | `B:L27` | Restores `as separate fields too` across all five identity fields; matches base; adds no rule. |
| 12 | `bidding-055` | `skills/parley-bidding/SKILL.md:49` | `B:L37` | Restores `After such a failure` condition before `continue only if`; prevents global override scope; adds no rule. |
| 13 | `bidding-115` | `skills/parley-bidding/SKILL.md:98` | `B:L86` | Restores verbatim base `For material bids, use Parley as described in [parley-integration.md](references/parley-integration.md).`; adds no rule. |
| 14 | `bidding-122` | `skills/parley-bidding/SKILL.md:105` | `B:L93` | Restores `named human decisions` across all six decision areas via `Name the decision maker for each.`; matches base; adds no rule. |
| 15 | `bidding-123` | `skills/parley-bidding/SKILL.md:106` | `B:L94` | Restores `Create an exact candidate directory with only the intended submission files.`; matches base; adds no rule. |
| 16 | `bidding-135`, `bidding-136` | `skills/parley-bidding/SKILL.md:133` | `B:L121` | Skill line restores listed material-change condition and reopening effect; adds no rule. Map row `bidding-136` is truncated to `8.` (Finding 1). |
| 17 | `bidding-150` | `skills/parley-bidding/SKILL.md:146` | `B:L134` | Restores verbatim base `Then request one fresh approval that names the irreversible effect and exact target.`; adds no rule. |
| 18 | `design-check-030` | `skills/parley-design-check/SKILL.md:33` | `B:L27` | Restores `as the gate` for pre-commit or CI exit code; matches base; adds no rule. |
| 19 | `design-check-154` | `skills/parley-design-check/SKILL.md:117` | `B:L174` | Restores risk rationale of a bundled copy; removes unstated claim `All checks use the ratified rules.`; adds no rule. |
| 20 | `design-check-176` | `skills/parley-design-check/SKILL.md:133` | `B:L202-203` | Restores scope to a source file that the rule uses; matches base; adds no rule. |
| 21 | `design-check-201` | `skills/parley-design-check/SKILL.md:146` | `B:L217` | Restores `valid, unexpired entry with an independent countersignature`; fixes modifier target; adds no rule. |
| 22 | `design-check-244` | `skills/parley-design-check/SKILL.md:176` | `B:L260-262` | Restores `In the token document` destination for pairings; matches base; adds no rule. |
| 23 | `design-check-252` | `skills/parley-design-check/SKILL.md:179` | `B:L268-269` | Restores `The checker reads` actor and target; matches base; adds no rule. |
| 24 | `design-check-288` | `skills/parley-design-check/SKILL.md:199` | `B:L314-316` | Restores `A level consists of obligations. The checker declares each obligation before it tests it.`; removes user imperative; adds no rule. |
| 25 | `tracker-030` | `skills/parley-tracker/SKILL.md:24` | `B:L37-39` | Restores `found in a tracker` condition and `new` round qualifier; matches base; adds no rule. |
| 26 | `tracker-172` | `skills/parley-tracker/SKILL.md:175` | `B:L227` | Restores unconditional `each of files, apis, and arch`; removes `applicable` loophole; adds no rule. |
| 27 | `tracker-191`, `tracker-194` | `skills/parley-tracker/SKILL.md:187` | `B:L252-259` | Restores whole-tree scan (`--dir` or `<glob>`) and base sentence `Use --strict --dir for backlog readiness.`; matches base; adds no rule. |
| 28 | `tracker-234` | `skills/parley-tracker/SKILL.md:222` | `B:L299-301` | Restores `observable` qualifier on story behaviour; matches base; adds no rule. |
| 29 | `tracker-248` | `skills/parley-tracker/SKILL.md:228` | `B:L317-318` | Restores `vertical, end-to-end story`; removes added `through all layers` requirement; adds no rule. |
| 30 | `tracker-story-070` | `skills/parley-tracker/templates/story.md:53` | `B:L70-71` | Restores `gap-scan`, `an author`, and `the file records`; matches base behaviour; adds no rule. |
| 31 | `tracker-story-071` | `skills/parley-tracker/templates/story.md:54` | `B:L72-73` | Restores `When an author attempts a second claim` on a ticket held by another assignee; matches base; adds no rule. |
| 32 | `worktrees-121`, `worktrees-122` | `skills/parley-worktrees/SKILL.md:135` | `B:L156-157` | Restores `checked out` condition and concurrent second-worktree restriction; matches base; adds no rule. |
| 33 | `worktrees-165` | `skills/parley-worktrees/SKILL.md:187` | `B:L217-218` | Restores `If agents edit submodule branches, give each agent its own branch in the submodule.`; matches base; adds no rule. |
| 34 | `worktrees-227` | `skills/parley-worktrees/SKILL.md:270` | `B:L317-320` | Restores `when sessions touch the same repository concurrently` trigger; matches base; adds no rule. |
| 35 | `worktrees-268` | `skills/parley-worktrees/SKILL.md:312` | `B:L370-372` | Restores `If two agents need the same files, split their boundaries` (not splitting files); matches base; adds no rule. |
| 36 | `worktrees-270` | `skills/parley-worktrees/SKILL.md:313` | `B:L373-374` | Restores `the losing writer` actor from `B:L373`; matches base; adds no rule. |
| 37 | `worktrees-319` | `skills/parley-worktrees/SKILL.md:366` | `B:L443` | Restores `and report their intersection`; matches base; adds no rule. |
| 38 | `worktrees-331` | `skills/parley-worktrees/SKILL.md:376` | `B:L460-461` | Restores `in the manifest` destination; matches base; adds no rule. |
| 39 | `tracker-story-052` | `skills/parley-tracker/templates/story.md:43` | `B:L55-56` | Restores `neither a value nor n/a` and binds `BLOCKED: <slot>` to the refusal; matches base; adds no rule. |
| 40 | `tracker-subtask-039` | `skills/parley-tracker/templates/subtask.md:37` | `B:L42` | Restores descriptive NFR example `uses one invocation and no network access`; matches base; adds no rule. |
| 41 | `tracker-subtask-053` | `skills/parley-tracker/templates/subtask.md:49` | `B:L56` | Restores conditional recording of `files` scope expansion in `IMPLEMENTATION.md`; removes added prior-timing rule; adds no rule. |
| 42 | `worktrees-056` | `skills/parley-worktrees/SKILL.md:56` | `B:L61-62` | Restores `its own` and `checked-out branch`; matches base; adds no rule. |
| 43 | `worktrees-263` | `skills/parley-worktrees/SKILL.md:306` | `B:L361-363` | Restores optionality (`can retain`) for `paused` status; removes imperative `Use paused`; adds no rule. |
| 44 | `tracker-007` | `skills/parley-tracker/SKILL.md:10` | `B:L12-15` | Restores optional connector mapping (`A connector can map`) and example status (`such as`); matches base; adds no rule. |
| 45 | `tracker-297`, `tracker-298` | `skills/parley-tracker/SKILL.md:288` | `B:L389-391` | Restores `in the mirror and outside the canonical file`; matches base; adds no rule. |

### Audit of restriction screen changes (`--tier2`)

`PRIMARY` I ran `python3 -I parley-deck/ideas/addon-skills-ste100-alignment/tools/restriction-screen.py parley-deck/ideas/addon-skills-ste100-alignment/rule-maps --tier2`.
The output matched `tools/restriction-screen-210bfc5.txt` byte for byte (`TOTAL tier-1 groups: 117; tier-2 groups: 51`).
I ran `diff -u tools/restriction-screen-975e6b9.txt /tmp/restriction-screen-r04.txt`.
Three entries changed since `975e6b9`:

- **Removed flag:** `T1 BOUND design-check design-check-279..design-check-382` cleared after Finding 4 restored the base wildcard wording. `rule-maps/restriction-screen.md:94` retains the historical row with the updated quote.
- **Tier change (new at T2):** `T2 NEG tracker-subtask tracker-subtask-039..tracker-subtask-041` (`B:L42` to `C:L37`). Base says `runs as one command, no network.` Candidate says `The command uses one invocation and no network access.` It matches base, adds no rule, and appears as `repaired` at `rule-maps/restriction-screen.md:292`.
- **New flag (T1):** `T1 NEG tracker-subtask tracker-subtask-053` (`B:L56` to `C:L49`). Base says `Do not ... broaden the files scope beyond this subtask without recording it in IMPLEMENTATION.md`. Candidate says `If you expand the files scope beyond this subtask, record the change in IMPLEMENTATION.md.` It matches base, adds no rule, and appears as `repaired` at `rule-maps/restriction-screen.md:293`.

All 193 prior rows in `rule-maps/restriction-screen.md` stay present.
The 2 cycle-3 entries raise the table total to 195 rows.

### Complete independent comparison of the 720 inventoried rows (AC-8)

`PRIMARY` I verified that `tools/round-04-rows.txt` lists the exact 720 row IDs from `IMPLEMENTATION.md` under `### AC-8 inventory before repair`.
For each row across all 11 files, I read the full base sentence at `47f0215` and the full candidate sentence at `210bfc5`.
I also read each governing paragraph, list lead-in, or table header.
I compared four items per row: actor, target (source, destination, file, field), condition, and consequence.
I checked prepositions, direction words, modal verbs, and quantifiers.
Each file table below gives one line per row ID.


#### `skills/parley-bidding/assets/templates/bid-book.md` (16 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `bid-book-006` | `B:L8` | `C:L8` | `same` | — |
| `bid-book-007` | `B:L9` | `C:L9` | `same` | — |
| `bid-book-008` | `B:L10` | `C:L10` | `same` | — |
| `bid-book-009` | `B:L11` | `C:L11` | `same` | — |
| `bid-book-010` | `B:L12` | `C:L12` | `same` | — |
| `bid-book-029` | `B:L30` | `C:L30` | `same` | — |
| `bid-book-033` | `B:L34` | `C:L34` | `same` | — |
| `bid-book-035` | `B:L36` | `C:L36` | `same` | — |
| `bid-book-036` | `B:L37` | `C:L37` | `same` | — |
| `bid-book-043` | `B:L46` | `C:L46` | `same` | — |
| `bid-book-044` | `B:L47` | `C:L47` | `same` | — |
| `bid-book-045` | `B:L48` | `C:L48` | `same` | — |
| `bid-book-053` | `B:L58` | `C:L58` | `same` | — |
| `bid-book-065` | `B:L74` | `C:L74` | `same` | — |
| `bid-book-067` | `B:L76` | `C:L76` | `same` | — |
| `bid-book-069` | `B:L78` | `C:L78` | `same` | — |

#### `skills/parley-bidding/SKILL.md` (108 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `bidding-002` | `B:L3` | `C:L3` | `same` | — |
| `bidding-006` | `B:L10` | `C:L10` | `same` | — |
| `bidding-007` | `B:L10` | `C:L10` | `same` | — |
| `bidding-008` | `B:L10` | `C:L10` | `same` | — |
| `bidding-010` | `B:L14` | `C:L14` | `same` | — |
| `bidding-011` | `B:L15` | `C:L15` | `same` | — |
| `bidding-012` | `B:L15` | `C:L15` | `same` | — |
| `bidding-013` | `B:L16` | `C:L16` | `same` | — |
| `bidding-014` | `B:L16` | `C:L16` | `same` | — |
| `bidding-015` | `B:L17` | `C:L17` | `same` | — |
| `bidding-016` | `B:L17` | `C:L17` | `same` | — |
| `bidding-017` | `B:L18` | `C:L18` | `same` | — |
| `bidding-018` | `B:L19` | `C:L19` | `same` | — |
| `bidding-019` | `B:L20` | `C:L20` | `same` | — |
| `bidding-021` | `B:L22` | `C:L22` | `same` | — |
| `bidding-037` | `B:L26` | `C:L38` | `same` | — |
| `bidding-038` | `B:L26` | `C:L38` | `same` | — |
| `bidding-039` | `B:L26` | `C:L38` | `same` | — |
| `bidding-040` | `B:L27` | `C:L39` | `same` | — |
| `bidding-041` | `B:L27` | `C:L39` | `same` | — |
| `bidding-043` | `B:L29` | `C:L41` | `same` | — |
| `bidding-050` | `B:L36` | `C:L48` | `same` | — |
| `bidding-051` | `B:L36` | `C:L48` | `same` | — |
| `bidding-052` | `B:L36` | `C:L48` | `same` | — |
| `bidding-053` | `B:L37` | `C:L49` | `same` | — |
| `bidding-054` | `B:L37` | `C:L49` | `same` | — |
| `bidding-055` | `B:L37` | `C:L49` | `same` | — |
| `bidding-058` | `B:L42` | `C:L54` | `same` | — |
| `bidding-065` | `B:L53` | `C:L65` | `same` | — |
| `bidding-066` | `B:L53` | `C:L65` | `same` | — |
| `bidding-068` | `B:L57` | `C:L69` | `same` | — |
| `bidding-069` | `B:L59` | `C:L71` | `same` | — |
| `bidding-070` | `B:L59` | `C:L71` | `same` | — |
| `bidding-071` | `B:L60` | `C:L72` | `same` | — |
| `bidding-072` | `B:L60` | `C:L72` | `same` | — |
| `bidding-073` | `B:L61` | `C:L73` | `same` | — |
| `bidding-074` | `B:L61` | `C:L73` | `same` | — |
| `bidding-075` | `B:L61` | `C:L73` | `same` | — |
| `bidding-076` | `B:L62` | `C:L74` | `same` | — |
| `bidding-077` | `B:L62` | `C:L74` | `same` | — |
| `bidding-078` | `B:L62` | `C:L74` | `same` | — |
| `bidding-079` | `B:L63` | `C:L75` | `same` | — |
| `bidding-080` | `B:L63` | `C:L75` | `same` | — |
| `bidding-081` | `B:L63` | `C:L75` | `same` | — |
| `bidding-082` | `B:L64` | `C:L76` | `same` | — |
| `bidding-083` | `B:L64` | `C:L76` | `same` | — |
| `bidding-084` | `B:L64` | `C:L76` | `same` | — |
| `bidding-088` | `B:L66` | `C:L78` | `same` | — |
| `bidding-089` | `B:L66` | `C:L78` | `same` | — |
| `bidding-090` | `B:L66` | `C:L78` | `same` | — |
| `bidding-091` | `B:L67` | `C:L79` | `same` | — |
| `bidding-092` | `B:L67` | `C:L79` | `same` | — |
| `bidding-093` | `B:L67` | `C:L79` | `same` | — |
| `bidding-094` | `B:L68` | `C:L80` | `same` | — |
| `bidding-095` | `B:L68` | `C:L80` | `same` | — |
| `bidding-100` | `B:L72` | `C:L84` | `same` | — |
| `bidding-101` | `B:L72` | `C:L84` | `same` | — |
| `bidding-102` | `B:L72` | `C:L84` | `same` | — |
| `bidding-103` | `B:L72` | `C:L84` | `same` | — |
| `bidding-104` | `B:L72` | `C:L84` | `same` | — |
| `bidding-106` | `B:L76` | `C:L88` | `same` | — |
| `bidding-107` | `B:L76` | `C:L88` | `same` | — |
| `bidding-108` | `B:L78` | `C:L90` | `same` | — |
| `bidding-109` | `B:L79` | `C:L91` | `same` | — |
| `bidding-110` | `B:L80` | `C:L92` | `same` | — |
| `bidding-111` | `B:L81` | `C:L93` | `same` | — |
| `bidding-112` | `B:L82` | `C:L94` | `same` | — |
| `bidding-114` | `B:L84` | `C:L96` | `same` | — |
| `bidding-115` | `B:L86` | `C:L98` | `same` | — |
| `bidding-116` | `B:L86` | `C:L98` | `same` | — |
| `bidding-117` | `B:L86` | `C:L98` | `same` | — |
| `bidding-118` | `B:L88` | `C:L100` | `same` | — |
| `bidding-119` | `B:L88` | `C:L100` | `same` | — |
| `bidding-121` | `B:L92` | `C:L104` | `same` | — |
| `bidding-122` | `B:L93` | `C:L105` | `same` | — |
| `bidding-123` | `B:L94` | `C:L106` | `same` | — |
| `bidding-132` | `B:L120` | `C:L132` | `same` | — |
| `bidding-133` | `B:L120` | `C:L132` | `same` | — |
| `bidding-134` | `B:L120` | `C:L132` | `same` | — |
| `bidding-135` | `B:L121` | `C:L133` | `same` | — |
| `bidding-136` | `B:L121` | `C:L133` | `differs` | map-quote truncation: `rule-maps/bidding.md:158` quotes `C:L133` as `8.` instead of `Such a change reopens affected workstreams.` The skill sentence at `C:L133` matches `B:L121`, but the clause-map row omits the reopening clause (Finding 1). |
| `bidding-137` | `B:L121` | `C:L133` | `same` | — |
| `bidding-138` | `B:L121` | `C:L133` | `same` | — |
| `bidding-139` | `B:L122` | `C:L134` | `same` | — |
| `bidding-140` | `B:L122` | `C:L134` | `same` | — |
| `bidding-143` | `B:L128` | `C:L140` | `same` | — |
| `bidding-144` | `B:L129` | `C:L141` | `same` | — |
| `bidding-145` | `B:L130` | `C:L142` | `same` | — |
| `bidding-146` | `B:L130` | `C:L142` | `same` | — |
| `bidding-147` | `B:L132` | `C:L144` | `same` | — |
| `bidding-148` | `B:L132` | `C:L144` | `same` | — |
| `bidding-149` | `B:L134` | `C:L146` | `same` | — |
| `bidding-150` | `B:L134` | `C:L146` | `same` | — |
| `bidding-151` | `B:L136` | `C:L148` | `same` | — |
| `bidding-152` | `B:L136` | `C:L148` | `same` | — |
| `bidding-153` | `B:L138` | `C:L150` | `same` | — |
| `bidding-154` | `B:L140` | `C:L152` | `same` | — |
| `bidding-155` | `B:L141` | `C:L153` | `same` | — |
| `bidding-156` | `B:L142` | `C:L154` | `same` | — |
| `bidding-157` | `B:L143` | `C:L155` | `same` | — |
| `bidding-158` | `B:L145` | `C:L157` | `same` | — |
| `bidding-159` | `B:L145` | `C:L157` | `same` | — |
| `bidding-160` | `B:L145` | `C:L157` | `same` | — |
| `bidding-161` | `B:L145` | `C:L157` | `same` | — |
| `bidding-181` | `B:L157` | `C:L181` | `same` | — |
| `bidding-182` | `B:L157` | `C:L181` | `same` | — |
| `bidding-184` | `B:L161` | `C:L185` | `same` | — |
| `bidding-193` | `B:L172` | `C:L196` | `same` | — |

#### `skills/parley-deck/SKILL.md` (9 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `deck-002` | `B:L197` | `C:L197` | `same` | — |
| `deck-004` | `B:L200` | `C:L200` | `same` | — |
| `deck-005` | `B:L201` | `C:L201` | `same` | — |
| `deck-006` | `B:L202` | `C:L202` | `same` | — |
| `deck-007` | `B:L203` | `C:L197` | `same` | — |
| `deck-008` | `B:L205` | `C:L204` | `same` | — |
| `deck-009` | `B:L205` | `C:L205` | `same` | — |
| `deck-010` | `B:L205` | `C:L205` | `same` | — |
| `deck-011` | `B:L205` | `C:L205` | `same` | — |

#### `skills/parley-design-check/SKILL.md` (167 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `design-check-004` | `B:L8` | `C:L8` | `same` | — |
| `design-check-005` | `B:L8` | `C:L8` | `same` | — |
| `design-check-006` | `B:L8` | `C:L8` | `same` | — |
| `design-check-011` | `B:L18` | `C:L14` | `same` | — |
| `design-check-012` | `B:L18` | `C:L14` | `same` | — |
| `design-check-026` | `B:L23` | `C:L30` | `same` | — |
| `design-check-027` | `B:L23` | `C:L30` | `same` | — |
| `design-check-028` | `B:L25` | `C:L31` | `same` | — |
| `design-check-029` | `B:L26` | `C:L32` | `same` | — |
| `design-check-030` | `B:L27` | `C:L33` | `same` | — |
| `design-check-031` | `B:L29` | `C:L35` | `same` | — |
| `design-check-032` | `B:L29` | `C:L35` | `same` | — |
| `design-check-033` | `B:L29` | `C:L35` | `same` | — |
| `design-check-044` | `B:L49` | `C:L54` | `same` | — |
| `design-check-045` | `B:L49` | `C:L54` | `same` | — |
| `design-check-046` | `B:L50` | `C:L54` | `same` | — |
| `design-check-047` | `B:L50` | `C:L54` | `same` | — |
| `design-check-086` | `B:L86` | `C:L83` | `same` | — |
| `design-check-090` | `B:L91` | `C:L83` | `same` | — |
| `design-check-091` | `B:L93` | `C:L85` | `same` | — |
| `design-check-092` | `B:L93` | `C:L85` | `same` | — |
| `design-check-093` | `B:L93` | `C:L85` | `same` | — |
| `design-check-094` | `B:L99` | `C:L87` | `same` | — |
| `design-check-100` | `B:L99` | `C:L87` | `same` | — |
| `design-check-101` | `B:L107` | `C:L87` | `same` | — |
| `design-check-102` | `B:L110` | `C:L89` | `same` | — |
| `design-check-103` | `B:L110` | `C:L89` | `same` | — |
| `design-check-104` | `B:L110` | `C:L89` | `same` | — |
| `design-check-110` | `B:L121` | `C:L93` | `same` | — |
| `design-check-111` | `B:L123` | `C:L93` | `same` | — |
| `design-check-112` | `B:L123` | `C:L93` | `same` | — |
| `design-check-113` | `B:L123` | `C:L93` | `same` | — |
| `design-check-114` | `B:L123` | `C:L93` | `same` | — |
| `design-check-115` | `B:L126` | `C:L95` | `same` | — |
| `design-check-116` | `B:L126` | `C:L95` | `same` | — |
| `design-check-120` | `B:L129` | `C:L97` | `same` | — |
| `design-check-121` | `B:L129` | `C:L97` | `same` | — |
| `design-check-122` | `B:L129` | `C:L97` | `same` | — |
| `design-check-123` | `B:L130` | `C:L97` | `same` | — |
| `design-check-131` | `B:L142` | `C:L101` | `same` | — |
| `design-check-135` | `B:L147` | `C:L105` | `same` | — |
| `design-check-138` | `B:L151` | `C:L107` | `same` | — |
| `design-check-139` | `B:L152` | `C:L107` | `same` | — |
| `design-check-140` | `B:L154` | `C:L107` | `same` | — |
| `design-check-143` | `B:L157` | `C:L109` | `same` | — |
| `design-check-144` | `B:L157` | `C:L109` | `same` | — |
| `design-check-145` | `B:L157` | `C:L109` | `same` | — |
| `design-check-146` | `B:L159` | `C:L111` | `same` | — |
| `design-check-147` | `B:L159` | `C:L111` | `same` | — |
| `design-check-148` | `B:L162` | `C:L111` | `same` | — |
| `design-check-150` | `B:L168` | `C:L115` | `same` | — |
| `design-check-151` | `B:L168` | `C:L115` | `same` | — |
| `design-check-152` | `B:L168` | `C:L115` | `same` | — |
| `design-check-154` | `B:L174` | `C:L117` | `same` | — |
| `design-check-161` | `B:L182` | `C:L120` | `same` | — |
| `design-check-162` | `B:L182` | `C:L120` | `same` | — |
| `design-check-169` | `B:L194` | `C:L128` | `same` | — |
| `design-check-170` | `B:L195` | `C:L129` | `same` | — |
| `design-check-171` | `B:L196` | `C:L130` | `same` | — |
| `design-check-172` | `B:L196` | `C:L130` | `same` | — |
| `design-check-173` | `B:L196` | `C:L130` | `same` | — |
| `design-check-176` | `B:L202` | `C:L133` | `same` | — |
| `design-check-177` | `B:L205` | `C:L135` | `same` | — |
| `design-check-178` | `B:L205` | `C:L135` | `same` | — |
| `design-check-189` | `B:L212` | `C:L141` | `same` | — |
| `design-check-190` | `B:L212` | `C:L141` | `same` | — |
| `design-check-191` | `B:L214` | `C:L143` | `same` | — |
| `design-check-192` | `B:L214` | `C:L143` | `same` | — |
| `design-check-193` | `B:L214` | `C:L143` | `same` | — |
| `design-check-194` | `B:L214` | `C:L143` | `same` | — |
| `design-check-195` | `B:L215` | `C:L144` | `same` | — |
| `design-check-196` | `B:L215` | `C:L144` | `same` | — |
| `design-check-197` | `B:L216` | `C:L145` | `same` | — |
| `design-check-198` | `B:L216` | `C:L145` | `same` | — |
| `design-check-199` | `B:L216` | `C:L145` | `same` | — |
| `design-check-200` | `B:L217` | `C:L146` | `same` | — |
| `design-check-201` | `B:L217` | `C:L146` | `same` | — |
| `design-check-202` | `B:L217` | `C:L146` | `same` | — |
| `design-check-212` | `B:L221` | `C:L150` | `same` | — |
| `design-check-213` | `B:L221` | `C:L150` | `same` | — |
| `design-check-214` | `B:L221` | `C:L150` | `same` | — |
| `design-check-222` | `B:L227` | `C:L156` | `same` | — |
| `design-check-223` | `B:L229` | `C:L156` | `same` | — |
| `design-check-226` | `B:L234` | `C:L158` | `same` | — |
| `design-check-230` | `B:L241` | `C:L158` | `same` | — |
| `design-check-231` | `B:L241` | `C:L158` | `same` | — |
| `design-check-232` | `B:L234` | `C:L158` | `same` | — |
| `design-check-234` | `B:L246` | `C:L159` | `same` | — |
| `design-check-235` | `B:L246` | `C:L159` | `same` | — |
| `design-check-236` | `B:L250` | `C:L160` | `same` | — |
| `design-check-237` | `B:L248` | `C:L160` | `same` | — |
| `design-check-238` | `B:L248` | `C:L160` | `same` | — |
| `design-check-239` | `B:L252` | `C:L160` | `same` | — |
| `design-check-240` | `B:L252` | `C:L160` | `same` | — |
| `design-check-242` | `B:L257` | `C:L174` | `same` | — |
| `design-check-243` | `B:L257` | `C:L174` | `same` | — |
| `design-check-244` | `B:L260` | `C:L176` | `same` | — |
| `design-check-245` | `B:L260` | `C:L176` | `same` | — |
| `design-check-247` | `B:L264` | `C:L177` | `same` | — |
| `design-check-248` | `B:L264` | `C:L177` | `same` | — |
| `design-check-249` | `B:L266` | `C:L178` | `same` | — |
| `design-check-250` | `B:L266` | `C:L178` | `same` | — |
| `design-check-251` | `B:L266` | `C:L178` | `same` | — |
| `design-check-252` | `B:L268` | `C:L179` | `same` | — |
| `design-check-253` | `B:L268` | `C:L179` | `same` | — |
| `design-check-254` | `B:L270` | `C:L180` | `same` | — |
| `design-check-255` | `B:L270` | `C:L180` | `same` | — |
| `design-check-256` | `B:L272` | `C:L181` | `same` | — |
| `design-check-257` | `B:L272` | `C:L181` | `same` | — |
| `design-check-258` | `B:L272` | `C:L181` | `same` | — |
| `design-check-259` | `B:L274` | `C:L181` | `same` | — |
| `design-check-260` | `B:L275` | `C:L181` | `same` | — |
| `design-check-263` | `B:L280` | `C:L183` | `same` | — |
| `design-check-264` | `B:L282` | `C:L184` | `same` | — |
| `design-check-265` | `B:L282` | `C:L184` | `same` | — |
| `design-check-270` | `B:L290` | `C:L185` | `same` | — |
| `design-check-271` | `B:L290` | `C:L185` | `same` | — |
| `design-check-273` | `B:L295` | `C:L189` | `same` | — |
| `design-check-274` | `B:L295` | `C:L189` | `same` | — |
| `design-check-275` | `B:L296` | `C:L189` | `same` | — |
| `design-check-282` | `B:L305` | `C:L193` | `same` | — |
| `design-check-283` | `B:L305` | `C:L193` | `same` | — |
| `design-check-284` | `B:L306` | `C:L195` | `same` | — |
| `design-check-285` | `B:L307` | `C:L195` | `same` | — |
| `design-check-288` | `B:L314` | `C:L199` | `same` | — |
| `design-check-291` | `B:L314` | `C:L199` | `same` | — |
| `design-check-292` | `B:L320` | `C:L201` | `same` | — |
| `design-check-293` | `B:L320` | `C:L201` | `same` | — |
| `design-check-295` | `B:L322` | `C:L203` | `same` | — |
| `design-check-297` | `B:L323` | `C:L204` | `same` | — |
| `design-check-298` | `B:L323` | `C:L204` | `same` | — |
| `design-check-299` | `B:L323` | `C:L204` | `same` | — |
| `design-check-300` | `B:L323` | `C:L204` | `same` | — |
| `design-check-301` | `B:L323` | `C:L204` | `same` | — |
| `design-check-302` | `B:L323` | `C:L204` | `same` | — |
| `design-check-304` | `B:L323` | `C:L205` | `same` | — |
| `design-check-305` | `B:L323` | `C:L205` | `same` | — |
| `design-check-306` | `B:L323` | `C:L205` | `same` | — |
| `design-check-307` | `B:L323` | `C:L206` | `same` | — |
| `design-check-308` | `B:L323` | `C:L206` | `same` | — |
| `design-check-309` | `B:L323` | `C:L206` | `same` | — |
| `design-check-310` | `B:L323` | `C:L206` | `same` | — |
| `design-check-311` | `B:L323` | `C:L206` | `same` | — |
| `design-check-312` | `B:L323` | `C:L207` | `same` | — |
| `design-check-313` | `B:L323` | `C:L207` | `same` | — |
| `design-check-314` | `B:L323` | `C:L207` | `same` | — |
| `design-check-315` | `B:L323` | `C:L207` | `same` | — |
| `design-check-316` | `B:L323` | `C:L207` | `same` | — |
| `design-check-332` | `B:L332` | `C:L213` | `same` | — |
| `design-check-333` | `B:L332` | `C:L213` | `same` | — |
| `design-check-334` | `B:L334` | `C:L213` | `same` | — |
| `design-check-335` | `B:L334` | `C:L213` | `same` | — |
| `design-check-336` | `B:L334` | `C:L213` | `same` | — |
| `design-check-337` | `B:L332` | `C:L213` | `same` | — |
| `design-check-339` | `B:L339` | `C:L215` | `same` | — |
| `design-check-340` | `B:L339` | `C:L215` | `same` | — |
| `design-check-341` | `B:L339` | `C:L215` | `same` | — |
| `design-check-343` | `B:L345` | `C:L219` | `same` | — |
| `design-check-344` | `B:L345` | `C:L219` | `same` | — |
| `design-check-356` | `B:L360` | `C:L233` | `same` | — |
| `design-check-357` | `B:L360` | `C:L233` | `same` | — |
| `design-check-358` | `B:L360` | `C:L233` | `same` | — |
| `design-check-359` | `B:L364` | `C:L235` | `same` | — |
| `design-check-360` | `B:L365` | `C:L235` | `same` | — |
| `design-check-361` | `B:L365` | `C:L235` | `same` | — |
| `design-check-362` | `B:L365` | `C:L235` | `same` | — |
| `design-check-380` | `B:L126` | `C:L95` | `same` | — |

#### `skills/parley-design/SKILL.md` (36 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `design-004` | `B:L8` | `C:L8` | `same` | — |
| `design-005` | `B:L8` | `C:L8` | `same` | — |
| `design-024` | `B:L20` | `C:L26` | `same` | — |
| `design-026` | `B:L23` | `C:L29` | `same` | — |
| `design-027` | `B:L24` | `C:L30` | `same` | — |
| `design-036` | `B:L37` | `C:L38` | `same` | — |
| `design-037` | `B:L37` | `C:L38` | `same` | — |
| `design-050` | `B:L52` | `C:L47` | `same` | — |
| `design-051` | `B:L52` | `C:L47` | `same` | — |
| `design-052` | `B:L53` | `C:L47` | `same` | — |
| `design-054` | `B:L57` | `C:L49` | `same` | — |
| `design-055` | `B:L58` | `C:L49` | `same` | — |
| `design-056` | `B:L58` | `C:L49` | `same` | — |
| `design-057` | `B:L62` | `C:L51` | `same` | — |
| `design-058` | `B:L63` | `C:L51` | `same` | — |
| `design-060` | `B:L64` | `C:L51` | `same` | — |
| `design-061` | `B:L65` | `C:L51` | `same` | — |
| `design-062` | `B:L67` | `C:L53` | `same` | — |
| `design-063` | `B:L68` | `C:L53` | `same` | — |
| `design-064` | `B:L70` | `C:L53` | `same` | — |
| `design-065` | `B:L72` | `C:L55` | `same` | — |
| `design-066` | `B:L72` | `C:L55` | `same` | — |
| `design-067` | `B:L72` | `C:L55` | `same` | — |
| `design-077` | `B:L77` | `C:L69` | `same` | — |
| `design-078` | `B:L77` | `C:L69` | `same` | — |
| `design-079` | `B:L78` | `C:L69` | `same` | — |
| `design-080` | `B:L78` | `C:L69` | `same` | — |
| `design-103` | `B:L94` | `C:L84` | `same` | — |
| `design-104` | `B:L94` | `C:L84` | `same` | — |
| `design-105` | `B:L95` | `C:L84` | `same` | — |
| `design-107` | `B:L100` | `C:L88` | `same` | — |
| `design-108` | `B:L100` | `C:L88` | `same` | — |
| `design-109` | `B:L103` | `C:L90` | `same` | — |
| `design-110` | `B:L103` | `C:L90` | `same` | — |
| `design-112` | `B:L105` | `C:L90` | `same` | — |
| `design-113` | `B:L105` | `C:L90` | `same` | — |

#### `skills/parley-bidding/assets/templates/qualification-brief.md` (10 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `qualification-brief-003` | `B:L5` | `C:L5` | `same` | — |
| `qualification-brief-004` | `B:L6` | `C:L6` | `same` | — |
| `qualification-brief-005` | `B:L7` | `C:L7` | `same` | — |
| `qualification-brief-007` | `B:L11` | `C:L11` | `same` | — |
| `qualification-brief-008` | `B:L12` | `C:L12` | `same` | — |
| `qualification-brief-009` | `B:L13` | `C:L13` | `same` | — |
| `qualification-brief-010` | `B:L14` | `C:L14` | `same` | — |
| `qualification-brief-011` | `B:L15` | `C:L15` | `same` | — |
| `qualification-brief-012` | `B:L16` | `C:L16` | `same` | — |
| `qualification-brief-030` | `B:L35` | `C:L35` | `same` | — |

#### `skills/parley-tracker/templates/epic.md` (27 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `tracker-epic-019` | `B:L23` | `C:L23` | `same` | — |
| `tracker-epic-020` | `B:L23` | `C:L23` | `same` | — |
| `tracker-epic-021` | `B:L23` | `C:L23` | `same` | — |
| `tracker-epic-022` | `B:L25` | `C:L23` | `same` | — |
| `tracker-epic-030` | `B:L35` | `C:L32` | `same` | — |
| `tracker-epic-031` | `B:L36` | `C:L32` | `same` | — |
| `tracker-epic-032` | `B:L37` | `C:L32` | `same` | — |
| `tracker-epic-034` | `B:L40` | `C:L35` | `same` | — |
| `tracker-epic-035` | `B:L41` | `C:L35` | `same` | — |
| `tracker-epic-036` | `B:L42` | `C:L35` | `same` | — |
| `tracker-epic-037` | `B:L43` | `C:L35` | `same` | — |
| `tracker-epic-039` | `B:L41` | `C:L35` | `same` | — |
| `tracker-epic-041` | `B:L47` | `C:L38` | `same` | — |
| `tracker-epic-042` | `B:L48` | `C:L38` | `same` | — |
| `tracker-epic-043` | `B:L49` | `C:L38` | `same` | — |
| `tracker-epic-044` | `B:L50` | `C:L38` | `same` | — |
| `tracker-epic-045` | `B:L51` | `C:L40` | `same` | — |
| `tracker-epic-046` | `B:L51` | `C:L40` | `same` | — |
| `tracker-epic-047` | `B:L47` | `C:L38` | `same` | — |
| `tracker-epic-049` | `B:L55` | `C:L43` | `same` | — |
| `tracker-epic-050` | `B:L55` | `C:L43` | `same` | — |
| `tracker-epic-051` | `B:L55` | `C:L43` | `same` | — |
| `tracker-epic-053` | `B:L57` | `C:L44` | `same` | — |
| `tracker-epic-056` | `B:L61` | `C:L47` | `same` | — |
| `tracker-epic-061` | `B:L67` | `C:L52` | `same` | — |
| `tracker-epic-062` | `B:L67` | `C:L52` | `same` | — |
| `tracker-epic-078` | `B:L51` | `C:L40` | `same` | — |

#### `skills/parley-tracker/templates/story.md` (39 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `tracker-story-019` | `B:L23` | `C:L23` | `same` | — |
| `tracker-story-020` | `B:L23` | `C:L23` | `same` | — |
| `tracker-story-021` | `B:L25` | `C:L23` | `same` | — |
| `tracker-story-022` | `B:L25` | `C:L23` | `same` | — |
| `tracker-story-023` | `B:L26` | `C:L23` | `same` | — |
| `tracker-story-027` | `B:L31` | `C:L27` | `same` | — |
| `tracker-story-028` | `B:L31` | `C:L28` | `same` | — |
| `tracker-story-029` | `B:L31` | `C:L29` | `same` | — |
| `tracker-story-033` | `B:L38` | `C:L32` | `same` | — |
| `tracker-story-036` | `B:L41` | `C:L35` | `same` | — |
| `tracker-story-037` | `B:L43` | `C:L35` | `same` | — |
| `tracker-story-038` | `B:L45` | `C:L35` | `same` | — |
| `tracker-story-040` | `B:L42` | `C:L35` | `same` | — |
| `tracker-story-041` | `B:L44` | `C:L35` | `same` | — |
| `tracker-story-043` | `B:L47` | `C:L36` | `same` | — |
| `tracker-story-046` | `B:L50` | `C:L39` | `same` | — |
| `tracker-story-047` | `B:L51` | `C:L40` | `same` | — |
| `tracker-story-049` | `B:L54` | `C:L43` | `same` | — |
| `tracker-story-050` | `B:L55` | `C:L43` | `same` | — |
| `tracker-story-051` | `B:L55` | `C:L43` | `same` | — |
| `tracker-story-052` | `B:L55` | `C:L43` | `same` | — |
| `tracker-story-056` | `B:L60` | `C:L49` | `same` | — |
| `tracker-story-057` | `B:L60` | `C:L49` | `same` | — |
| `tracker-story-058` | `B:L61` | `C:L49` | `same` | — |
| `tracker-story-059` | `B:L62` | `C:L49` | `same` | — |
| `tracker-story-060` | `B:L63` | `C:L49` | `same` | — |
| `tracker-story-061` | `B:L63` | `C:L49` | `same` | — |
| `tracker-story-062` | `B:L61` | `C:L49` | `same` | — |
| `tracker-story-064` | `B:L67` | `C:L52` | `same` | — |
| `tracker-story-065` | `B:L67` | `C:L52` | `same` | — |
| `tracker-story-066` | `B:L67` | `C:L52` | `same` | — |
| `tracker-story-068` | `B:L69` | `C:L52` | `same` | — |
| `tracker-story-069` | `B:L69` | `C:L52` | `same` | — |
| `tracker-story-070` | `B:L70` | `C:L53` | `same` | — |
| `tracker-story-071` | `B:L72` | `C:L54` | `same` | — |
| `tracker-story-075` | `B:L78` | `C:L59` | `same` | — |
| `tracker-story-076` | `B:L78` | `C:L59` | `same` | — |
| `tracker-story-081` | `B:L84` | `C:L65` | `same` | — |
| `tracker-story-082` | `B:L84` | `C:L65` | `same` | — |

#### `skills/parley-tracker/templates/subtask.md` (30 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `tracker-subtask-022` | `B:L25` | `C:L23` | `same` | — |
| `tracker-subtask-023` | `B:L25` | `C:L23` | `same` | — |
| `tracker-subtask-024` | `B:L26` | `C:L23` | `same` | — |
| `tracker-subtask-032` | `B:L36` | `C:L32` | `same` | — |
| `tracker-subtask-033` | `B:L36` | `C:L32` | `same` | — |
| `tracker-subtask-035` | `B:L39` | `C:L35` | `same` | — |
| `tracker-subtask-036` | `B:L40` | `C:L35` | `same` | — |
| `tracker-subtask-037` | `B:L41` | `C:L35` | `same` | — |
| `tracker-subtask-038` | `B:L41` | `C:L35` | `same` | — |
| `tracker-subtask-040` | `B:L43` | `C:L37` | `same` | — |
| `tracker-subtask-043` | `B:L46` | `C:L40` | `same` | — |
| `tracker-subtask-044` | `B:L47` | `C:L40` | `same` | — |
| `tracker-subtask-045` | `B:L47` | `C:L40` | `same` | — |
| `tracker-subtask-046` | `B:L48` | `C:L40` | `same` | — |
| `tracker-subtask-048` | `B:L51` | `C:L44` | `same` | — |
| `tracker-subtask-049` | `B:L52` | `C:L45` | `same` | — |
| `tracker-subtask-050` | `B:L52` | `C:L45` | `same` | — |
| `tracker-subtask-053` | `B:L56` | `C:L49` | `same` | — |
| `tracker-subtask-054` | `B:L57` | `C:L50` | `same` | — |
| `tracker-subtask-055` | `B:L58` | `C:L50` | `same` | — |
| `tracker-subtask-057` | `B:L61` | `C:L53` | `same` | — |
| `tracker-subtask-058` | `B:L61` | `C:L53` | `same` | — |
| `tracker-subtask-059` | `B:L61` | `C:L53` | `same` | — |
| `tracker-subtask-060` | `B:L62` | `C:L53` | `same` | — |
| `tracker-subtask-061` | `B:L62` | `C:L53` | `same` | — |
| `tracker-subtask-062` | `B:L63` | `C:L54` | `same` | — |
| `tracker-subtask-063` | `B:L65` | `C:L55` | `same` | — |
| `tracker-subtask-067` | `B:L71` | `C:L60` | `same` | — |
| `tracker-subtask-068` | `B:L71` | `C:L60` | `same` | — |
| `tracker-subtask-079` | `B:L58` | `C:L50` | `same` | — |

#### `skills/parley-tracker/SKILL.md` (155 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `tracker-004` | `B:L8` | `C:L8` | `same` | — |
| `tracker-005` | `B:L8` | `C:L8` | `same` | — |
| `tracker-006` | `B:L12` | `C:L10` | `same` | — |
| `tracker-007` | `B:L12` | `C:L10` | `same` | — |
| `tracker-011` | `B:L12` | `C:L10` | `same` | — |
| `tracker-015` | `B:L22` | `C:L16` | `same` | — |
| `tracker-016` | `B:L22` | `C:L16` | `same` | — |
| `tracker-017` | `B:L23` | `C:L16` | `same` | — |
| `tracker-018` | `B:L23` | `C:L16` | `same` | — |
| `tracker-019` | `B:L261` | `C:L18` | `same` | — |
| `tracker-020` | `B:L386` | `C:L18` | `same` | — |
| `tracker-021` | `B:L27` | `C:L20` | `same` | — |
| `tracker-022` | `B:L28` | `C:L21` | `same` | — |
| `tracker-023` | `B:L28` | `C:L21` | `same` | — |
| `tracker-029` | `B:L36` | `C:L24` | `same` | — |
| `tracker-030` | `B:L37` | `C:L24` | `same` | — |
| `tracker-031` | `B:L37` | `C:L24` | `same` | — |
| `tracker-047` | `B:L45` | `C:L42` | `same` | — |
| `tracker-049` | `B:L49` | `C:L44` | `same` | — |
| `tracker-050` | `B:L49` | `C:L44` | `same` | — |
| `tracker-051` | `B:L51` | `C:L45` | `same` | — |
| `tracker-052` | `B:L54` | `C:L47` | `same` | — |
| `tracker-053` | `B:L54` | `C:L47` | `same` | — |
| `tracker-055` | `B:L59` | `C:L51` | `same` | — |
| `tracker-059` | `B:L67` | `C:L59` | `same` | — |
| `tracker-063` | `B:L75` | `C:L67` | `same` | — |
| `tracker-069` | `B:L86` | `C:L77` | `same` | — |
| `tracker-070` | `B:L86` | `C:L77` | `same` | — |
| `tracker-071` | `B:L86` | `C:L77` | `same` | — |
| `tracker-072` | `B:L89` | `C:L79` | `same` | — |
| `tracker-073` | `B:L89` | `C:L79` | `same` | — |
| `tracker-074` | `B:L89` | `C:L79` | `same` | — |
| `tracker-076` | `B:L95` | `C:L83` | `same` | — |
| `tracker-077` | `B:L95` | `C:L83` | `same` | — |
| `tracker-080` | `B:L99` | `C:L85` | `same` | — |
| `tracker-081` | `B:L99` | `C:L85` | `same` | — |
| `tracker-082` | `B:L100` | `C:L85` | `same` | — |
| `tracker-083` | `B:L100` | `C:L85` | `same` | — |
| `tracker-086` | `B:L106` | `C:L88` | `same` | — |
| `tracker-087` | `B:L107` | `C:L88` | `same` | — |
| `tracker-088` | `B:L110` | `C:L90` | `same` | — |
| `tracker-089` | `B:L110` | `C:L90` | `same` | — |
| `tracker-093` | `B:L116` | `C:L94` | `same` | — |
| `tracker-094` | `B:L116` | `C:L94` | `same` | — |
| `tracker-113` | `B:L143` | `C:L120` | `same` | — |
| `tracker-114` | `B:L143` | `C:L120` | `same` | — |
| `tracker-115` | `B:L144` | `C:L121` | `same` | — |
| `tracker-116` | `B:L144` | `C:L121` | `same` | — |
| `tracker-117` | `B:L144` | `C:L121` | `same` | — |
| `tracker-118` | `B:L149` | `C:L121` | `same` | — |
| `tracker-119` | `B:L148` | `C:L121` | `same` | — |
| `tracker-135` | `B:L174` | `C:L145` | `same` | — |
| `tracker-136` | `B:L174` | `C:L145` | `same` | — |
| `tracker-137` | `B:L175` | `C:L145` | `same` | — |
| `tracker-138` | `B:L177` | `C:L147` | `same` | — |
| `tracker-139` | `B:L177` | `C:L147` | `same` | — |
| `tracker-140` | `B:L178` | `C:L147` | `same` | — |
| `tracker-141` | `B:L185` | `C:L148` | `same` | — |
| `tracker-142` | `B:L180` | `C:L148` | `same` | — |
| `tracker-143` | `B:L182` | `C:L148` | `same` | — |
| `tracker-145` | `B:L185` | `C:L148` | `same` | — |
| `tracker-146` | `B:L188` | `C:L147` | `same` | — |
| `tracker-150` | `B:L195` | `C:L154` | `same` | — |
| `tracker-154` | `B:L203` | `C:L158` | `same` | — |
| `tracker-165` | `B:L221` | `C:L172` | `same` | — |
| `tracker-166` | `B:L221` | `C:L172` | `same` | — |
| `tracker-167` | `B:L223` | `C:L173` | `same` | — |
| `tracker-168` | `B:L224` | `C:L173` | `same` | — |
| `tracker-169` | `B:L224` | `C:L173` | `same` | — |
| `tracker-170` | `B:L226` | `C:L174` | `same` | — |
| `tracker-171` | `B:L226` | `C:L174` | `same` | — |
| `tracker-172` | `B:L227` | `C:L175` | `same` | — |
| `tracker-175` | `B:L230` | `C:L176` | `same` | — |
| `tracker-176` | `B:L232` | `C:L177` | `same` | — |
| `tracker-177` | `B:L232` | `C:L177` | `same` | — |
| `tracker-178` | `B:L234` | `C:L178` | `same` | — |
| `tracker-179` | `B:L235` | `C:L179` | `same` | — |
| `tracker-180` | `B:L236` | `C:L179` | `same` | — |
| `tracker-181` | `B:L238` | `C:L180` | `same` | — |
| `tracker-182` | `B:L238` | `C:L180` | `same` | — |
| `tracker-183` | `B:L241` | `C:L182` | `same` | — |
| `tracker-184` | `B:L243` | `C:L182` | `same` | — |
| `tracker-187` | `B:L248` | `C:L186` | `same` | — |
| `tracker-189` | `B:L250` | `C:L186` | `same` | — |
| `tracker-190` | `B:L251` | `C:L186` | `same` | — |
| `tracker-193` | `B:L256` | `C:L187` | `same` | — |
| `tracker-194` | `B:L258` | `C:L187` | `same` | — |
| `tracker-195` | `B:L261` | `C:L189` | `same` | — |
| `tracker-196` | `B:L261` | `C:L189` | `same` | — |
| `tracker-198` | `B:L268` | `C:L193` | `same` | — |
| `tracker-199` | `B:L268` | `C:L193` | `same` | — |
| `tracker-200` | `B:L267` | `C:L193` | `same` | — |
| `tracker-201` | `B:L270` | `C:L195` | `same` | — |
| `tracker-202` | `B:L270` | `C:L195` | `same` | — |
| `tracker-203` | `B:L270` | `C:L195` | `same` | — |
| `tracker-204` | `B:L272` | `C:L196` | `same` | — |
| `tracker-205` | `B:L272` | `C:L196` | `same` | — |
| `tracker-206` | `B:L273` | `C:L196` | `same` | — |
| `tracker-207` | `B:L272` | `C:L196` | `same` | — |
| `tracker-208` | `B:L274` | `C:L197` | `same` | — |
| `tracker-209` | `B:L274` | `C:L197` | `same` | — |
| `tracker-210` | `B:L274` | `C:L197` | `same` | — |
| `tracker-211` | `B:L274` | `C:L197` | `same` | — |
| `tracker-213` | `B:L279` | `C:L201` | `same` | — |
| `tracker-214` | `B:L279` | `C:L201` | `same` | — |
| `tracker-219` | `B:L292` | `C:L209` | `same` | — |
| `tracker-220` | `B:L289` | `C:L209` | `same` | — |
| `tracker-229` | `B:L296` | `C:L221` | `same` | — |
| `tracker-230` | `B:L296` | `C:L221` | `same` | — |
| `tracker-231` | `B:L296` | `C:L221` | `same` | — |
| `tracker-232` | `B:L296` | `C:L221` | `same` | — |
| `tracker-233` | `B:L299` | `C:L222` | `same` | — |
| `tracker-234` | `B:L299` | `C:L222` | `same` | — |
| `tracker-235` | `B:L301` | `C:L222` | `same` | — |
| `tracker-236` | `B:L301` | `C:L222` | `same` | — |
| `tracker-237` | `B:L303` | `C:L222` | `same` | — |
| `tracker-238` | `B:L306` | `C:L222` | `same` | — |
| `tracker-239` | `B:L303` | `C:L222` | `same` | — |
| `tracker-241` | `B:L306` | `C:L222` | `same` | — |
| `tracker-242` | `B:L312` | `C:L223` | `same` | — |
| `tracker-246` | `B:L316` | `C:L227` | `same` | — |
| `tracker-247` | `B:L316` | `C:L227` | `same` | — |
| `tracker-248` | `B:L317` | `C:L228` | `same` | — |
| `tracker-249` | `B:L319` | `C:L229` | `same` | — |
| `tracker-250` | `B:L319` | `C:L222` | `same` | — |
| `tracker-251` | `B:L322` | `C:L230` | `same` | — |
| `tracker-252` | `B:L322` | `C:L230` | `same` | — |
| `tracker-254` | `B:L327` | `C:L234` | `same` | — |
| `tracker-255` | `B:L327` | `C:L234` | `same` | — |
| `tracker-256` | `B:L328` | `C:L234` | `same` | — |
| `tracker-270` | `B:L351` | `C:L257` | `same` | — |
| `tracker-272` | `B:L357` | `C:L263` | `same` | — |
| `tracker-273` | `B:L357` | `C:L263` | `same` | — |
| `tracker-274` | `B:L359` | `C:L263` | `same` | — |
| `tracker-291` | `B:L261` | `C:L284` | `same` | — |
| `tracker-292` | `B:L386` | `C:L284` | `same` | — |
| `tracker-293` | `B:L383` | `C:L286` | `same` | — |
| `tracker-294` | `B:L384` | `C:L286` | `same` | — |
| `tracker-295` | `B:L386` | `C:L287` | `same` | — |
| `tracker-296` | `B:L387` | `C:L287` | `same` | — |
| `tracker-298` | `B:L390` | `C:L288` | `same` | — |
| `tracker-302` | `B:L398` | `C:L294` | `same` | — |
| `tracker-303` | `B:L398` | `C:L294` | `same` | — |
| `tracker-304` | `B:L398` | `C:L294` | `same` | — |
| `tracker-308` | `B:L409` | `C:L300` | `same` | — |
| `tracker-309` | `B:L410` | `C:L300` | `same` | — |
| `tracker-310` | `B:L408` | `C:L300` | `same` | — |
| `tracker-311` | `B:L411` | `C:L301` | `same` | — |
| `tracker-312` | `B:L411` | `C:L301` | `same` | — |
| `tracker-313` | `B:L414` | `C:L302` | `same` | — |
| `tracker-314` | `B:L414` | `C:L302` | `same` | — |
| `tracker-315` | `B:L417` | `C:L303` | `same` | — |
| `tracker-316` | `B:L417` | `C:L303` | `same` | — |
| `tracker-317` | `B:L416` | `C:L303` | `same` | — |
| `tracker-325` | `B:L216` | `C:L169` | `same` | — |

#### `skills/parley-worktrees/SKILL.md` (123 rows)

| Row ID | Base | Candidate | Verdict | Difference (exact text) |
| --- | --- | --- | --- | --- |
| `worktrees-020` | `B:L29` | `C:L20` | `same` | — |
| `worktrees-042` | `B:L40` | `C:L38` | `same` | — |
| `worktrees-047` | `B:L48` | `C:L46` | `same` | — |
| `worktrees-048` | `B:L50` | `C:L48` | `same` | — |
| `worktrees-051` | `B:L55` | `C:L52` | `same` | — |
| `worktrees-052` | `B:L56` | `C:L52` | `same` | — |
| `worktrees-055` | `B:L61` | `C:L56` | `same` | — |
| `worktrees-056` | `B:L61` | `C:L56` | `same` | — |
| `worktrees-057` | `B:L62` | `C:L56` | `same` | — |
| `worktrees-060` | `B:L70` | `C:L63` | `same` | — |
| `worktrees-063` | `B:L74` | `C:L67` | `same` | — |
| `worktrees-064` | `B:L74` | `C:L67` | `same` | — |
| `worktrees-066` | `B:L77` | `C:L68` | `same` | — |
| `worktrees-067` | `B:L79` | `C:L69` | `same` | — |
| `worktrees-068` | `B:L79` | `C:L69` | `same` | — |
| `worktrees-069` | `B:L80` | `C:L69` | `same` | — |
| `worktrees-072` | `B:L84` | `C:L73` | `same` | — |
| `worktrees-073` | `B:L84` | `C:L73` | `same` | — |
| `worktrees-086` | `B:L107` | `C:L93` | `same` | — |
| `worktrees-087` | `B:L107` | `C:L93` | `same` | — |
| `worktrees-088` | `B:L108` | `C:L93` | `same` | — |
| `worktrees-092` | `B:L114` | `C:L97` | `same` | — |
| `worktrees-093` | `B:L115` | `C:L97` | `same` | — |
| `worktrees-100` | `B:L129` | `C:L110` | `same` | — |
| `worktrees-101` | `B:L129` | `C:L110` | `same` | — |
| `worktrees-102` | `B:L129` | `C:L110` | `same` | — |
| `worktrees-121` | `B:L156` | `C:L135` | `same` | — |
| `worktrees-122` | `B:L157` | `C:L135` | `same` | — |
| `worktrees-124` | `B:L161` | `C:L139` | `same` | — |
| `worktrees-125` | `B:L161` | `C:L139` | `same` | — |
| `worktrees-146` | `B:L188` | `C:L165` | `same` | — |
| `worktrees-147` | `B:L192` | `C:L165` | `same` | — |
| `worktrees-148` | `B:L192` | `C:L165` | `same` | — |
| `worktrees-149` | `B:L188` | `C:L165` | `same` | — |
| `worktrees-164` | `B:L217` | `C:L187` | `same` | — |
| `worktrees-165` | `B:L217` | `C:L187` | `same` | — |
| `worktrees-166` | `B:L218` | `C:L187` | `same` | — |
| `worktrees-186` | `B:L252` | `C:L219` | `same` | — |
| `worktrees-187` | `B:L252` | `C:L219` | `same` | — |
| `worktrees-188` | `B:L255` | `C:L221` | `same` | — |
| `worktrees-190` | `B:L257` | `C:L221` | `same` | — |
| `worktrees-191` | `B:L255` | `C:L221` | `same` | — |
| `worktrees-192` | `B:L255` | `C:L223` | `same` | — |
| `worktrees-193` | `B:L255` | `C:L223` | `same` | — |
| `worktrees-195` | `B:L262` | `C:L227` | `same` | — |
| `worktrees-203` | `B:L275` | `C:L240` | `same` | — |
| `worktrees-204` | `B:L275` | `C:L240` | `same` | — |
| `worktrees-216` | `B:L294` | `C:L256` | `same` | — |
| `worktrees-217` | `B:L294` | `C:L258` | `same` | — |
| `worktrees-218` | `B:L294` | `C:L258` | `same` | — |
| `worktrees-219` | `B:L294` | `C:L258` | `same` | — |
| `worktrees-227` | `B:L317` | `C:L270` | `same` | — |
| `worktrees-228` | `B:L318` | `C:L270` | `same` | — |
| `worktrees-229` | `B:L318` | `C:L270` | `same` | — |
| `worktrees-230` | `B:L319` | `C:L270` | `same` | — |
| `worktrees-232` | `B:L323` | `C:L272` | `same` | — |
| `worktrees-233` | `B:L323` | `C:L272` | `same` | — |
| `worktrees-235` | `B:L327` | `C:L274` | `same` | — |
| `worktrees-237` | `B:L331` | `C:L276` | `same` | — |
| `worktrees-238` | `B:L334` | `C:L278` | `same` | — |
| `worktrees-239` | `B:L335` | `C:L278` | `same` | — |
| `worktrees-240` | `B:L335` | `C:L278` | `same` | — |
| `worktrees-243` | `B:L341` | `C:L282` | `same` | — |
| `worktrees-244` | `B:L340` | `C:L282` | `same` | — |
| `worktrees-245` | `B:L340` | `C:L282` | `same` | — |
| `worktrees-246` | `B:L340` | `C:L282` | `same` | — |
| `worktrees-261` | `B:L360` | `C:L306` | `same` | — |
| `worktrees-262` | `B:L360` | `C:L306` | `same` | — |
| `worktrees-263` | `B:L361` | `C:L306` | `same` | — |
| `worktrees-265` | `B:L367` | `C:L310` | `same` | — |
| `worktrees-266` | `B:L367` | `C:L310` | `same` | — |
| `worktrees-267` | `B:L369` | `C:L311` | `same` | — |
| `worktrees-268` | `B:L370` | `C:L312` | `same` | — |
| `worktrees-269` | `B:L373` | `C:L313` | `same` | — |
| `worktrees-270` | `B:L373` | `C:L313` | `same` | — |
| `worktrees-271` | `B:L376` | `C:L315` | `same` | — |
| `worktrees-272` | `B:L376` | `C:L315` | `same` | — |
| `worktrees-273` | `B:L379` | `C:L315` | `same` | — |
| `worktrees-274` | `B:L379` | `C:L315` | `same` | — |
| `worktrees-277` | `B:L384` | `C:L319` | `same` | — |
| `worktrees-278` | `B:L386` | `C:L321` | `same` | — |
| `worktrees-279` | `B:L387` | `C:L321` | `same` | — |
| `worktrees-280` | `B:L389` | `C:L323` | `same` | — |
| `worktrees-281` | `B:L391` | `C:L325` | `same` | — |
| `worktrees-282` | `B:L393` | `C:L326` | `same` | — |
| `worktrees-283` | `B:L394` | `C:L326` | `same` | — |
| `worktrees-285` | `B:L399` | `C:L328` | `same` | — |
| `worktrees-286` | `B:L400` | `C:L328` | `same` | — |
| `worktrees-287` | `B:L400` | `C:L328` | `same` | — |
| `worktrees-292` | `B:L409` | `C:L334` | `same` | — |
| `worktrees-293` | `B:L410` | `C:L334` | `same` | — |
| `worktrees-294` | `B:L410` | `C:L334` | `same` | — |
| `worktrees-319` | `B:L443` | `C:L366` | `same` | — |
| `worktrees-320` | `B:L444` | `C:L366` | `same` | — |
| `worktrees-323` | `B:L449` | `C:L370` | `same` | — |
| `worktrees-324` | `B:L450` | `C:L370` | `same` | — |
| `worktrees-325` | `B:L452` | `C:L372` | `same` | — |
| `worktrees-326` | `B:L452` | `C:L372` | `same` | — |
| `worktrees-327` | `B:L452` | `C:L372` | `same` | — |
| `worktrees-328` | `B:L454` | `C:L372` | `same` | — |
| `worktrees-331` | `B:L460` | `C:L376` | `same` | — |
| `worktrees-332` | `B:L460` | `C:L376` | `same` | — |
| `worktrees-336` | `B:L466` | `C:L380` | `same` | — |
| `worktrees-338` | `B:L468` | `C:L381` | `same` | — |
| `worktrees-339` | `B:L469` | `C:L382` | `same` | — |
| `worktrees-340` | `B:L470` | `C:L382` | `same` | — |
| `worktrees-344` | `B:L474` | `C:L384` | `same` | — |
| `worktrees-345` | `B:L474` | `C:L384` | `same` | — |
| `worktrees-346` | `B:L474` | `C:L384` | `same` | — |
| `worktrees-347` | `B:L476` | `C:L385` | `same` | — |
| `worktrees-348` | `B:L476` | `C:L385` | `same` | — |
| `worktrees-349` | `B:L478` | `C:L386` | `same` | — |
| `worktrees-350` | `B:L479` | `C:L386` | `same` | — |
| `worktrees-351` | `B:L481` | `C:L387` | `same` | — |
| `worktrees-352` | `B:L481` | `C:L387` | `same` | — |
| `worktrees-353` | `B:L484` | `C:L388` | `same` | — |
| `worktrees-354` | `B:L485` | `C:L388` | `same` | — |
| `worktrees-361` | `B:L494` | `C:L393` | `same` | — |
| `worktrees-362` | `B:L496` | `C:L393` | `same` | — |
| `worktrees-364` | `B:L500` | `C:L397` | `same` | — |
| `worktrees-365` | `B:L501` | `C:L398` | `same` | — |
| `worktrees-366` | `B:L502` | `C:L398` | `same` | — |
| `worktrees-370` | `B:L509` | `C:L401` | `differs` | consequence: `B:L509` says `independently versioned`; `C:L401` says `These mechanics have their own version history.` Under F2 (`FINAL.md:195`), `parley-worktrees` dropped `version: 0.1.0` and shares the `package.json` release version (`2.22.0`), so `C:L401` conflicts with F2 and states a separate version history that does not exist (Finding 2). |

#### Inventory reconciliation

| File | Inventory count | Checked count | `same` | `differs` |
| --- | ---: | ---: | ---: | ---: |
| `skills/parley-bidding/assets/templates/bid-book.md` | 16 | 16 | 16 | 0 |
| `skills/parley-bidding/SKILL.md` | 108 | 108 | 107 | 1 |
| `skills/parley-deck/SKILL.md` | 9 | 9 | 9 | 0 |
| `skills/parley-design-check/SKILL.md` | 167 | 167 | 167 | 0 |
| `skills/parley-design/SKILL.md` | 36 | 36 | 36 | 0 |
| `skills/parley-bidding/assets/templates/qualification-brief.md` | 10 | 10 | 10 | 0 |
| `skills/parley-tracker/templates/epic.md` | 27 | 27 | 27 | 0 |
| `skills/parley-tracker/templates/story.md` | 39 | 39 | 39 | 0 |
| `skills/parley-tracker/templates/subtask.md` | 30 | 30 | 30 | 0 |
| `skills/parley-tracker/SKILL.md` | 155 | 155 | 155 | 0 |
| `skills/parley-worktrees/SKILL.md` | 123 | 123 | 122 | 1 |
| **Total** | **720** | **720** | **718** | **2** |

The per-file counts match the inventory (`16, 108, 9, 167, 36, 10, 27, 39, 30, 155, 123`, total `720`).
Rows `bidding-136` and `worktrees-370` show objective differences recorded as Findings 1 and 2 below.
All other 718 rows preserve actor, target, condition, and consequence relative to `47f0215` and `FINAL.md`.

## Findings

### [NIT] 1. Truncated candidate quote in `rule-maps/bidding.md` row `bidding-136`

- **Criteria:** AC-8 (`FINAL.md:262-275`, `FINAL.md:433`, `review/consensus.md:90`).
- **File and line:** `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/bidding.md:158` (`PRIMARY`, read on disk at deck commit `527406c`).
- **Base text (`47f0215:skills/parley-bidding/SKILL.md:121`):**

```text
8. Any material file, price, authority, supplier, assumption, delivery-model, deadline, or binding-document change marks the freeze stale and reopens affected workstreams.
```

- **Current text (`527406c:parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/bidding.md:158`):**

```text
| bidding-136 | B:L121 <code>Any material file, price, authority, supplier, assumption, delivery-model, deadline, or binding-document change marks the freeze stale and reopens affected workstreams.</code> | S083. 8. | C:L133 <code>8.</code> | split |
```

- **Defect:** During the cycle-3 map refresh, `bidding-136` replaced its candidate quote with `8.` instead of `Such a change reopens affected workstreams.`.
  The skill file at `210bfc5:skills/parley-bidding/SKILL.md:133` still has the full sentence, so the skill text needs no edit.
  `map-check.py` missed this truncation because `8.` occurs as a literal substring of `C:L133`.
  As a result, `rule-maps/bidding.md` never quotes the workstream-reopening sentence in any row.
- **Proposed fix:** Replace `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/bidding.md:158` with:

```markdown
| bidding-136 | B:L121 <code>Any material file, price, authority, supplier, assumption, delivery-model, deadline, or binding-document change marks the freeze stale and reopens affected workstreams.</code> | S083. Such a change reopens affected workstreams. | C:L133 <code>Such a change reopens affected workstreams.</code> | split |
```

  Then run `map-check.py` and `restriction-screen.py --tier2`.

### [NIT] 2. Stale independent-version claim contradicts F2 (`skills/parley-worktrees/SKILL.md:401`)

- **Criteria:** AC-6 (F2, `FINAL.md:195`) and AC-8 (`rule-maps/worktrees.md` row `worktrees-370`).
- **File and line:** `skills/parley-worktrees/SKILL.md:401` (`PRIMARY`, `git show 210bfc5:skills/parley-worktrees/SKILL.md`).
- **Base text (`47f0215:skills/parley-worktrees/SKILL.md:507-510`):**

```text
Everything operational — the commands, naming, integration pattern, sparse-checkout and
submodule handling, env isolation, claim/disjointness rules, and troubleshooting — lives
**here**, in `parley-worktrees`, not in the core. This keeps the core thin and the
mechanics independently versioned.
```

- **New text (`210bfc5:skills/parley-worktrees/SKILL.md:401`):**

```text
This add-on defines commands, naming, integration, sparse-checkout, submodules, environment isolation, claims, file sets, and troubleshooting. These mechanics have their own version history.
```

- **Defect:** F2 (`FINAL.md:195`) removed `version: 0.1.0` from `skills/parley-worktrees/SKILL.md` so the add-on uses the `package.json` version (`2.22.0`).
  Base `B:L509-510` meant that worktree mechanics evolve separately from `COOPERATION.md`, not with a separate add-on version history.
  `These mechanics have their own version history.` conflicts with F2 and is factually false for the shipped `parley-deck-skill` package.
- **Proposed fix:** Replace `skills/parley-worktrees/SKILL.md:401` with:

```markdown
This add-on defines commands, naming, integration, sparse-checkout, submodules, environment isolation, claims, file sets, and troubleshooting. That separation keeps the core protocol thin and lets these mechanics evolve outside it.
```

  Update `worktrees-370` in `rule-maps/worktrees.md` and regenerate `skills/parley-worktrees/parley-addon.json`.

## Advisory prose-style notes (Appendix B, non-blocking)

These notes are advisory per Appendix B and do not block close or release.

- **`skills/parley-design-check/SKILL.md:159, 193, 215` (external section references):** The lines write `Section 8 rule 2`, `Section 1`, and `Section 3` without `PDS`. Base writes `§8 rule 2`, `§1's naming`, and `§3's strings`. Use `PDS §1`, `PDS §3`, and `PDS §8 rule 2` to avoid confusion with local sections.
- **`skills/parley-bidding/SKILL.md:17` (`rule-maps/bidding.md:37-38`):** Rows `bidding-015` and `bidding-016` stay marked `split` and both quote the same sentence at `C:L17`. The skill text matches base. The duplicate map row is cosmetic.
- **`skills/parley-tracker/templates/story.md:53-54` (Gherkin word counts):** Both lines use 22 and 24 words with required `AC-N`, audience tags, and Gherkin keywords. Without those required tokens, they use 17 and 19 words and stay within the descriptive limit.
- **`skills/parley-design-check/SKILL.md:199` (`C:L199`):** `The checker declares each obligation before it tests it.` uses `it` for two different antecedents. Replace the second `it` with `that obligation` if you edit this line again.

## Open questions

1. Should `codex-1` apply Findings 1 and 2 in fix-up cycle 4? Finding 1 edits `rule-maps/bidding.md:158`. Finding 2 edits `skills/parley-worktrees/SKILL.md:401`, `rule-maps/worktrees.md`, and `skills/parley-worktrees/parley-addon.json`. Neither edit touches `skills/parley-design/SKILL.md` or `skills/parley-deck/SKILL.md`.

## Verdict

**Fixes required.** Two `NIT` defects remain open at `210bfc5` and deck commit `527406c` (Finding 1 in `rule-maps/bidding.md:158` and Finding 2 in `skills/parley-worktrees/SKILL.md:401`). Commit `210bfc5` closes all four round-03 findings, and 718 of the 720 inventoried rows match base and `FINAL.md`.
