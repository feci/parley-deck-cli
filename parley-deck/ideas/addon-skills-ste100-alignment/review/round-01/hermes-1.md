---
agent: hermes-1
idea: addon-skills-ste100-alignment
review-round: 1
date: 2026-12-11
reviewed-commit: e2e58c51e5c0007a7a3b073c6bc681fc01ccbb46
deck-commit: 0516bc1bed6d1799229b4ceb2cd4587ced21a58b
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

`PRIMARY` I ran `parley protocol packet --dir . --phase 6 --track deliberation --idea addon-skills-ste100-alignment --json` in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100`.
Observed output fields: `context_mode: full`, `source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`, `packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`, `fallback_reason: ""`.

## Summary

Commit `e2e58c5` passes every mechanical check (AC-1 through AC-7 and AC-9). It preserves all frozen references, `registry-digest`, and the five §15 blocks, and stays within both byte caps.
However, the independent AC-8 review found two `MAJOR` defects and five `MINOR` rule-loss defects across the five add-ons.
Fix those items and update the affected rule maps before release.

## Refutation attempts

`PRIMARY` All checks below ran against `parley-deck-skill` commit `e2e58c51e5c0007a7a3b073c6bc681fc01ccbb46` (base `47f021549cc0f9ccbda0a9918c574361b3376d8a`) and deck commit `0516bc1bed6d1799229b4ceb2cd4587ced21a58b`.

- **AC-1 (Protocol copies and `recommendedCli`: PASS).** `PRIMARY` Ran `shasum -a 256 skills/parley-deck/references/COOPERATION.md ../addons-ste100/{parley-deck,internal/protocol/defaults}/COOPERATION.md` and checked `compatibility.json`.
  Observed `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15` on `skills/parley-deck/references/COOPERATION.md` and `../addons-ste100/parley-deck/COOPERATION.md`.
  Observed `a89e3c559f1f56d9dddf3da1091d87f95c504b8e78da44132a4f500e4f284c04` on `../addons-ste100/internal/protocol/defaults/COOPERATION.md`.
  Observed `recommendedCli: ">=1.57.0"`.
- **AC-2 (Frozen design references and `registry-digest`: PASS).** `PRIMARY` Ran `shasum -a 256 skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md` and `grep -n "registry-digest" skills/parley-design/references/PDS.md`.
  Observed `0025a3406d388b849e13d1c102e9f2f75534e4cf028191e90118987b8b3430c2` (`PDS.md`), `b49ff596451f58f23212d3948d7a9bd311441be5a19833a4475513878c18b473` (`RULES.md`), and `b0598862744a62f0eb94cb6806849ea00f90b341371a76d44432a483502232c1` (`WEB-ANNEX.md`).
  Observed line 17 `registry-digest: b49ff596451f`.
- **AC-3 and AC-4 (New tests in `test/ste100.test.js`: PASS with mutation checks).** `PRIMARY` Ran `node --test --test-concurrency=1 test/ste100.test.js`. All 7 tests passed (exit 0).
  I copied `skills/` and `test/ste100.test.js` into a scratch directory under `/Users/tomasfecko/.hermes/cache/scratch` and ran five targeted mutations:
  1. Changed `including English answers` to `excluding English answers` in `skills/parley-bidding/SKILL.md`. Test 4 failed (`AssertionError`).
  2. Changed `Only a non-owner may give the verdict` to `Anyone may give the verdict` in `skills/parley-worktrees/SKILL.md`. Test 5 failed (`AssertionError`).
  3. Removed the `parley-tracker` bullet from `## Companion Add-Ons (on demand)` in `skills/parley-deck/SKILL.md`. Test 6 failed (`AssertionError`).
  4. Restored `Use when Codex needs` in `skills/parley-bidding/SKILL.md`. Test 7 failed (`AssertionError`).
  5. Added `version: 0.1.0` back to `skills/parley-worktrees/SKILL.md` frontmatter. Test 7 failed (`AssertionError`).
  All five §15 blocks in `e2e58c5` match `FINAL.md:85-146` byte-for-byte.
  However, exact text inspection against `FINAL.md:44-63` found one unagreed fourth paragraph in all five writing sections (see `[MAJOR] 1`).
- **AC-5 (Byte budgets: PASS).** `PRIMARY` Ran `wc -c skills/parley-{deck,design}/SKILL.md skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md` and `node --test --test-concurrency=1 test/lean-organizer.test.js test/design-addons.test.js`.
  Observed `skills/parley-deck/SKILL.md` at `19,966` B (`<= 20,000` B) and `skills/parley-design/SKILL.md` at `6,674` B (`<= 6,695` B).
  The four `parley-design` doctrine files total `65,515` B (`<= 65,536` B). All 22 tests passed (exit 0).
  Both edited regions in `skills/parley-deck/SKILL.md` match `FINAL.md:155-187` byte-for-byte. No other region changed.
- **AC-6 (F1 to F7, Observation 2, and strict tracker validation: PASS).** `PRIMARY` Ran `node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates`.
  Observed exit 0 (`3 files: 3 ok, 0 failed`).
  Verified exact matches for F1 (`Use when an agent needs to discover or qualify`, zero `Codex`), F2 (zero `version: 0.1.0`), F4, and F5 (both locations).
  Verified exact F3 lead sentences in `parley-worktrees`, `parley-tracker`, and `epic.md`, plus `## Companion Add-Ons (on demand)`.
  Verified exact matches for F6 (`story.md` title and H1 plus all three `## At a glance` blocks), F7 (all five §15 blocks), and Observation 2 (`historical worktree is unavailable`).
  Verified that `git diff --name-status 47f0215 e2e58c5` leaves all 8 out-of-scope files untouched.
  The 8 untouched files are `agents/openai.yaml`, both CSV templates, `PDS.md`, `RULES.md`, `WEB-ANNEX.md`, `COOPERATION.md`, and `STE100.md`.
- **AC-7 (Advisory `ste-measure.py`: PASS).** `PRIMARY` Ran `python3 ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py` on all 10 rewritten files.
  Observed `>25w = 0` and `par>6 = 0` on all 10 files.
  Only 7 sentences exceeded 20 words. One is the verbatim 24-word E3b consent paragraph in `skills/parley-bidding/SKILL.md:84` (`FINAL.md:340-344`).
  The other 6 come from tagged Gherkin `Given/When/Then` lines (`epic.md`, `story.md`) or HTML template comments that the heuristic joins with line 1 of `At a glance`.
- **AC-8 (Rule maps, word diff, and rule equivalence: FAIL).** `PRIMARY` Ran `git diff --word-diff=plain 47f0215 e2e58c5 -- 'skills/*/SKILL.md' 'skills/parley-tracker/templates/*.md' 'skills/parley-bidding/assets/templates/*.md'`.
  Observed 1,633 lines, 150,124 bytes, and SHA-256 `6ed42ce91cf1ef0d5c67ddfb0cc86630f9e998d758bb43be2bfc787b038091a4`, matching `IMPLEMENTATION.md:358`.
  I checked all 11 rule maps under `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/` (1,772 rows) and audited every diff hunk line-by-line against `47f0215` and `FINAL.md`.
  All 11 maps exist, link from `IMPLEMENTATION.md`, use the exact header from `FINAL.md:270`, and use only allowed status tags.
  However, the line-by-line audit found two `MAJOR` defects, five `MINOR` rule-loss defects, and three `NIT` items below.
- **AC-9 (Version `2.22.0`, manifests, and full test suites: PASS).** `PRIMARY` Verified `package.json`, `package-lock.json` (root and `packages[""]`), and `compatibility.json` (`skillVersion: "2.22.0"`, `recommendedCli: ">=1.57.0"`).
  Ran `npm run manifest:check` (exit 0) and `node --test --test-concurrency=1` (116/116 pass, exit 0).
  Ran `PATH="/opt/homebrew/bin:$PATH" npm run test:python` (38/38 pass, exit 0) and `npm run manifest:check` again (exit 0).
  Note on local Python: `/usr/bin/python3` on this host is Python 3.9 without `PyYAML`. Putting Homebrew `/opt/homebrew/bin/python3` (3.14 with `PyYAML`) first on `PATH` passes all 38 tests.

## Findings

### [MAJOR] 1. Unagreed fourth paragraph in `## Writing standard (ASD-STE100)` across all five add-ons

**Criteria:** AC-3, AC-5, AC-8 (`FINAL.md:41-74`, `FINAL.md:283-295`).

`FINAL.md:41-64` defines the exact text of `## Writing standard (ASD-STE100)`. It gives two base paragraphs (`FINAL.md:44-53`) plus one exact per-add-on paragraph (`FINAL.md:57-63`).
In commit `e2e58c5`, all five add-on `SKILL.md` files append an extra, unagreed 214-byte fourth paragraph:

- `skills/parley-design/SKILL.md:24`
- `skills/parley-design-check/SKILL.md:28`
- `skills/parley-tracker/SKILL.md:38`
- `skills/parley-worktrees/SKILL.md:36`
- `skills/parley-bidding/SKILL.md:36`

> `Outside an idea, follow explicit written user instructions for the task. At kickoff, record an idea exception and its English reason in 00-prompt.md. Later changes need owner direction or participant consensus.`

All five rule maps tag those three sentences `added-STE` with source `FINAL.md §1, writing-policy boundaries.` (`design-114..116`, `design-check-377..379`, `tracker-322..324`, `worktrees-388..390`, `bidding-194..196`).
Those bullets in `FINAL.md:65-73` state the design policy behind the agreed text. They are not a fourth paragraph to paste into every add-on.
Three problems follow:

1. **Undisclosed deviation from exact agreed text and byte budget.** `FINAL.md:41-63` fixes the exact wording, and `FINAL.md:290` budgets the `parley-design` writing section at `715` bytes (`base + interface-copy paragraph + trailing blank line`). The extra paragraph raises that section to `929` bytes (+214 B) and cuts `skills/parley-design/SKILL.md` slack to 21 B instead of 235 B. `IMPLEMENTATION.md` does not disclose this deviation.
2. **Dangerous overscoping of the standalone override.** In `FINAL.md:69`, the standalone bullet refers only to the writing policy. As a detached sentence inside `parley-design` or `parley-bidding`, `"Outside an idea, follow explicit written user instructions for the task."` reads like a general override of skill invariants. That conflicts with the `parley-design` precedence chain (`skills/parley-design/SKILL.md:55`) and `parley-bidding` human approval gates (`skills/parley-bidding/SKILL.md:10`).
3. **Unnecessary duplication of core rules.** `00-prompt.md` kickoff rules already live in `COOPERATION.md` Appendix B and `skills/parley-deck/references/STE100.md`, which paragraphs 1 and 2 already cite.

**Suggested fix:** Delete that fourth paragraph from all five add-on `SKILL.md` files. Remove the 15 extra rows (`design-114..116`, `design-check-377..379`, `tracker-322..324`, `worktrees-388..390`, `bidding-194..196`) from the five rule maps.
That restores 214 bytes of headroom in `skills/parley-design/SKILL.md` (`6,674` B to `6,460` B).

---

### [MAJOR] 2. Contradictory `--pull` pitfall in `skills/parley-tracker/SKILL.md:300`

**Criteria:** AC-8 (`rule-maps/tracker.md:315-316`, `tracker-308` and `tracker-309`).

Base `47f0215:skills/parley-tracker/SKILL.md:408-410`:

> `- **Tracker becomes a second source of truth.** If comments or status flips drift back into the file un-gated, the canonical model is broken. Keep --pull restricted to mirror-owned fields; surface any other divergence as a conflict.`

Candidate `e2e58c5:skills/parley-tracker/SKILL.md:300`:

> `- Restrict --pull to mirror-owned fields. Report other differences as conflicts, including changes from comments or status edits.`

This contradicts `skills/parley-tracker/SKILL.md:21`:

> `- On --pull, copy only fields listed in mirror-owned from the tracker into the file. The default is [status, assignee]. Report other differences as conflicts.`

Because `status` belongs to default `mirror-owned`, `--pull` copies status edits by default. It does not treat them as "other differences".
The base text warned against **un-gated** drift from comments or status flips (outside `--pull` or outside `mirror-owned`).
Listing `status edits` as an example of `other differences` reverses the default behaviour.

**Suggested fix:** Rewrite `skills/parley-tracker/SKILL.md:300` as:
`- Restrict --pull to mirror-owned fields. Never let comments or un-gated status edits overwrite the file. Report any change outside mirror-owned as a conflict.`
Update `rule-maps/tracker.md` (`tracker-308`, `tracker-309`).

---

### [MINOR] 3. Rule loss and precision drift in `skills/parley-design-check/SKILL.md`

**Criteria:** AC-8 (`rule-maps/design-check.md`).

Four clauses lost precision or dropped explicit prohibitions:

1. **Waiver rejection scope and open-finding guarantee (`C:L191-193` vs `B:L301-308`, `design-check-279..285`).**
   - Base `B:L301-308` says:
     > `An entry is rejected, and its finding stays in the ledger, when it names more than one rule through a wildcard, scopes wider than a path, has expired, names no grantor, or carries a counter-signature whose independence the checker cannot establish — including ... a signer the run records only through an artifact that signer wrote itself; and any pair of ids in a run that names no participants to check them against.`
   - Candidate `C:L191` says `Reject wildcard rule sets, scopes wider than a path, expired entries, and entries without a grantor. Keep the finding open if independence is unknown.` That attaches `Keep the finding open` only to unknown independence instead of every rejected waiver entry.
   - Candidate `C:L193` says `Reject a signer recorded only by its own artifact. Reject any pair of IDs if the run has no participant roster.` Standing apart from the countersignature clause, those sentences read like general run rejections rather than waiver independence rejections.
   - **Fix:** State that every rejected waiver entry leaves its finding open in the ledger. Bind the two `C:L193` conditions directly to waiver countersignature independence: `A rejected waiver leaves its finding open in the ledger. Reject a waiver if a signer appears only in its own artifact, or if the run has no participant roster to check both IDs.`
2. **Named waiver file prohibition (`C:L152` vs `B:L223`, `design-check-219..220`).**
   - Base `B:L223` says `naming a file nobody can read is not the state of naming no file, and it is reported rather than read as one`.
   - Candidate `C:L152` says `Report a missing or unreadable file when a CONTRACT names it. A contract may omit the filename.`
   - The second sentence replaces the prohibition against silent fallback with a permissive note.
   - **Fix:** Replace `A contract may omit the filename.` with `Never treat a missing or unreadable named file as an omitted file.`
3. **Single-consumer CSS token prohibition (`C:L91` vs `B:L110-113`, `design-check-102..104`).**
   - Base `B:L111-113` says `a pass may decide what a token means for its own purpose, and may never decide where that token ends. A second reading of a token is the defect, not the disagreement it produces.`
   - Candidate `C:L91` says `Only that consumer determines where the token ends. Each pass interprets the token for its own purpose.`
   - **Fix:** Restore the explicit prohibition: `A pass must never decide where a token ends. A second consumer is itself a defect.`
4. **Pseudo-level labels in the Conformance levels table (`C:L202-205` vs `B:L323`).**
   - Candidate splits `L2` into four rows labeled `L2`, `L2 gates`, `L2 verdict`, and `L2 transitions`.
   - The obligations match `B:L323`, so no rule dropped. However, the `Level` column now lists three labels that are not valid PDS levels or `--level` arguments.
   - **Fix:** Rename the column header to `Level / scope` or label those rows `L2 (gates)`, `L2 (verdict)`, and `L2 (transitions)`.

---

### [MINOR] 4. Dropped prohibitions in `skills/parley-tracker/SKILL.md` and templates

**Criteria:** AC-8 (`rule-maps/tracker.md`, `rule-maps/tracker-epic.md`, `rule-maps/tracker-subtask.md`).

Six prohibitions from `47f0215` dropped or softened:

1. **`never prose` on DoD (`C:L193` vs `B:L267`, `tracker-200`).**
   - Base `B:L267`: `DoD is a checklist of **AC ids**, never prose, so it is mechanically verifiable.`
   - Candidate `C:L193`: `The dod field lists the AC IDs that must pass. Use a checklist of those IDs for each ticket type.`
   - **Fix:** Restore `Use a checklist of AC IDs, never prose.`
2. **`never up front` on DoD checkboxes (`C:L209` vs `B:L290`, `tracker-220`).**
   - Base `B:L290`: `the boxes are filled as the work lands, never up front.`
   - Candidate `C:L209`: `Mark each box when the work lands.`
   - **Fix:** Restore `Mark each box only when the work lands, never up front.`
3. **Required NFRs and ban on implied NFRs (`C:L154` vs `B:L195-197`, `tracker-150`).**
   - Base `B:L195-197`: `**NFR ACs are required** where the item touches perf, security, or availability, and are **forbidden from being implied** — write them as measurable bullets with Verify:.`
   - Candidate `C:L154`: `Give explicit measurable NFRs with Verify: when the item affects performance, security, or availability.`
   - **Fix:** Restore `Require measurable NFRs with Verify: when the item affects performance, security, or availability. Never leave NFRs implied.`
4. **No silent slot omission (`C:L121` vs `B:L149`, `tracker-118`).**
   - Base `B:L149`: `Prefer an explicit n/a (reason) over silently omitting a slot.`
   - Candidate `C:L121`: `Supply values or an explicit n/a (reason) where allowed.`
   - **Fix:** Append `Never omit a required slot silently.`
5. **No authentication in core skill (`C:L287` vs `B:L387`, `tracker-296`).**
   - Base `B:L387`: `**No authentication or credentials live in the core skill** — the connector is a separate, separately-enabled component.`
   - Candidate `C:L287`: `The core skill holds no credentials.`
   - **Fix:** Restore `The core skill holds no authentication or credentials.`
6. **`never invent it` dropped from `epic.md` and `subtask.md` (`tracker-epic-045..046`, `tracker-subtask-054..055`).**
   - Base `epic.md:51-52`: `Assumption policy: if a required behaviour, schema, or interface is missing, stop and ask through the configured Parley/tracker channel — never invent it.`
   - Candidate `epic.md:38` drops `never invent it`.
   - Base `subtask.md:58`: `Assumption policy: if a required behaviour is undefined, stop and ask — never invent it.`
   - Candidate `subtask.md:48` drops `never invent it`.
   - `story.md:45` kept the ban (`Never invent missing behaviour.`).
   - **Fix:** Append `Never invent it.` to `epic.md:38` and `subtask.md:48`.

---

### [MINOR] 5. Narrowed scope and dropped `only` in `skills/parley-bidding/SKILL.md`

**Criteria:** AC-8 (`rule-maps/bidding.md`).

Three constraints weakened in `skills/parley-bidding/SKILL.md`:

1. **`Agents` narrowed to `Review agents` (`C:L100` vs `B:L86`, `bidding-116`).**
   - Base `B:L86`: `For material bids, use Parley as described in parley-integration.md. Agents analyze artifacts only; they never operate the portal.`
   - Candidate `C:L100`: `For material bids, follow parley-integration.md. Review agents analyze artifacts only. They never operate the portal.`
   - Adding `Review` narrows a prohibition that covers all Parley agents, including the facilitator and participants.
   - **Fix:** Restore `Parley agents analyze artifacts only. They never operate the portal.`
2. **`only` dropped from canonical states (`C:L56` vs `B:L42`, `bidding-058`).**
   - Base `B:L42`: `Use only the canonical states and transitions in evidence-and-state.md:`
   - Candidate `C:L56`: `Use the canonical states and transitions in evidence-and-state.md.`
   - **Fix:** Restore `Use only the canonical states and transitions in evidence-and-state.md.`
3. **`only` dropped from E2 freeze and `close-workstream` gates (`C:L134-135` vs `B:L120-121`, `bidding-137`).**
   - Base `B:L120`: `Freeze only through an E2 approval by the named commercial approver, bound to the exact manifest and release ID.`
   - Base `B:L121`: `Close each workstream only with named-owner evidence through bid_state.py close-workstream`
   - Candidate `C:L134-135` omits `only` in both places.
   - **Fix:** Restore `only` in both sentences (`Freeze only after E2 approval...` and `Close each affected workstream only through bid_state.py close-workstream with named-owner evidence.`).

---

### [MINOR] 6. Dropped prohibitions in `skills/parley-worktrees/SKILL.md`

**Criteria:** AC-8 (`rule-maps/worktrees.md`).

Three explicit prohibitions from `47f0215` dropped:

1. **`never instead of it` (`C:L22` vs `B:L34`, `worktrees-024`).**
   - Base `B:L34`: `This skill is loaded **alongside** parley-deck, never instead of it.`
   - Candidate `C:L22`: `Load this skill alongside parley-deck.`
   - **Fix:** Restore `Load this skill alongside parley-deck, never instead of it.`
2. **`not a local fast-forward` (`C:L221` vs `B:L253`, `worktrees-187`).**
   - Base `B:L252-254`: `If the active Parley transport is PR/MR-based, the merge to the default branch is normally a **PR/MR from** integration/<slug>, not a local fast-forward.`
   - Candidate `C:L221`: `For PR/MR transport, normally open a request from integration/<slug> to the default branch.`
   - **Fix:** Add `Do not use a local fast-forward.`
3. **`Do NOT invent a new claim document` (`C:L282` vs `B:L340`, `worktrees-245..246`).**
   - Base `B:L340`: `Do **NOT** invent a new claim document — Parley already has IMPLEMENTATION.md.`
   - Candidate `C:L282`: `Add the allocation table to the idea's IMPLEMENTATION.md. Use it as the lock manifest. Keep claims in that record.`
   - **Fix:** Add `Do not create a separate claim document.`

---

### [MINOR] 7. Dropped `never instead of it` in `skills/parley-design/SKILL.md:10`

**Criteria:** AC-8 (`rule-maps/design.md:15`, `design-008`).

Base `47f0215:skills/parley-design/SKILL.md:13` says `Load it **alongside** parley-deck, never instead of it.`
Candidate `e2e58c5:skills/parley-design/SKILL.md:10` says `Load this skill with parley-deck.`
Removing the unagreed 214-byte paragraph in Finding 1 leaves 235 bytes of slack below `6,695` B.
Restore `Load this skill alongside parley-deck, never instead of it.`

---

### [NIT] 8. Typographic quotes in `skills/parley-tracker/SKILL.md:24`

`skills/parley-tracker/SKILL.md:24` ends with curly quotes: `See “Relationship to Parley Deck core.”`.
Every other rewritten file uses straight ASCII quotes.
Replace `“Relationship to Parley Deck core.”` with `"Relationship to Parley Deck core."`.

---

### [NIT] 9. `CHANGELOG.md:3` heading format differs from prior entries

`CHANGELOG.md:3` writes `## 2.22.0 (2026-12-11)`. Existing entries (`CHANGELOG.md:11`) write `## 2.21.0 — 2026-10-31`.
This does not block release and avoids an em dash in new text. Check whether release scripts parse changelog headings before tagging.

---

### [NIT] 10. Extra domain tokens in `test/ste100.test.js`

`test/ste100.test.js` covers every item in `FINAL.md:361-364`. It also checks `verdict tokens` in `parley-design-check` and `allocation fields` in `parley-worktrees`.
Both extra checks pass and respond to mutations. No change is required.

## Open questions

1. For Finding 1, should `codex-1` remove the unagreed fourth paragraph from all five add-ons as recommended? Keeping any part of `FINAL.md:69-70` inside the add-ons would require revising `FINAL.md` §1 and §6. Removing it matches `FINAL.md:41-63` verbatim, eliminates the precedence conflict in `parley-design` and `parley-bidding`, and restores 214 bytes of slack in `skills/parley-design/SKILL.md`.
2. In Phase 8, `codex-1` should apply the agreed fixes and regenerate the six `parley-addon.json` manifests. Then `hermes-1` should re-verify AC-3 through AC-9 on the new commit before `claude-1` starts AC-10a through AC-10e.
