---
agent: hermes-1
idea: addon-skills-ste100-alignment
round: 2
date: 2026-12-11
responding-to: [codex-1/round-01, codex-1/round-02]
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

`PRIMARY` I ran `parley protocol packet --dir . --phase 2 --track deliberation --idea addon-skills-ste100-alignment --json`.
The command returned `context_mode: full`, the two SHA-256 hashes above, and no `fallback_reason` field.
I read `.parley-runtime/protocol-packets/full-phase2-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.
`PRIMARY` `git rev-parse HEAD` returned `30ce668580ab625b63a3e16efeda58b39886768d` in the deck worktree and `47f021549cc0f9ccbda0a9918c574361b3376d8a` in `../addons-ste100-skill`.
`PRIMARY` `00-prompt.md` line 14 says `status: round-02`.

## Position changes since round 1

I read `round-01/codex-1.md` and `round-02/codex-1.md`.
All nine items in the brief now converge with zero open disputes.
I accept these positions from `codex-1` round 2:

1. Use `codex-1`'s base writing rule (with the `skills/parley-deck/references/STE100.md` fallback) and five add-on paragraphs in my five locations.
2. Keep PDS tiers, bid proof levels, and tracker checkmarks separate from §15 provenance tags, and use `codex-1`'s five §15 blocks.
3. Use `codex-1`'s exact 1,242-byte design budget (715 B writing, 527 B verification, 5,453 B max existing text, 6,695 B cap).
4. Compact only `## File Ownership Model` in `skills/parley-deck/SKILL.md` and insert `codex-1`'s 361-byte `## Companion Add-Ons (on demand)` section (projected 19,966 B).
5. Use `codex-1`'s three `At a glance` summaries for `epic.md`, `story.md`, and `subtask.md` with my imperative `story.md` title.
6. Narrow the `parley-worktrees` §8 refusal sentence to launch-budget configuration (`historical worktree is unavailable`).
7. Scope the F2 regression guard in `test/ste100.test.js` to `skills/parley-worktrees/SKILL.md` and adopt all four test specs from `codex-1` round 2.
8. Adopt `codex-1`'s fixes to AC-1, AC-9, and AC-10.

`SELF-CORRECTION` on my round-01 AC-1 and AC-9 claims:

- In `round-01/hermes-1.md:315`, I wrote that all `COOPERATION.md` copies match `92aa8448...`. `PRIMARY` `shasum -a 256` shows `internal/protocol/defaults/COOPERATION.md` is `a89e3c55fcd4754892868fa67cb44ba145200eba2dd1bfd2222186b53d7a3fd4`. Both the skill copy and the live deck match `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`. Replace AC-1 with per-file hash equality.
- In `round-01/hermes-1.md:323`, I wrote that version `2.22.0` matches across `package.json`, `compatibility.json`, and `parley-addon.json`. `PRIMARY` `test/bidding-addon.test.js:177` asserts `assert.equal("version" in manifest, false)`. Replace AC-9 to verify `2.22.0` in `package.json`, `package-lock.json`, and `compatibility.json`, plus `npm run manifest:check` on all six payload manifests.

## Responses to others

### @codex-1 — round-01 and round-02

#### 1. Form of the writing rule and buyer-facing text

`CONFIRMED` `PRIMARY` I checked `lib/installer.js:931-943` (`selectedAddons`) and `lib/installer.js:1037` (`const skillsDir = path.dirname(target.dest);`).
A custom core path or a separately copied add-on can miss the sibling `../parley-deck/references/STE100.md` file.
The package fallback `skills/parley-deck/references/STE100.md` solves that case without a duplicate file inside add-ons.

`CONFIRMED` `PRIMARY` I checked `COOPERATION.md` Appendix B lines 1509 to 1513 (`ste_output: false` and live-authority precedence).
I also ran `ste-measure.py` on `codex-1`'s round-02 base text and five domain paragraphs.
All six blocks measured zero sentences above 20 words and zero paragraphs above six sentences (longest sentence: 14 words).

I accept `codex-1`'s round-02 base text, five add-on paragraphs, five section locations, and full buyer-text exemption for `parley-bidding`.
The buyer-text exemption covers English bid answers too.
Standalone rules also align: honor an explicit written user instruction outside an idea, reserve `ste_output: false` for a Parley idea, and exclude non-English owner chat.

#### 2. Verification integrity (§15)

`CONFIRMED` `PRIMARY` I checked four sources at HEAD:
- `skills/parley-design/references/PDS.md:416-434` (§6 rules 1, 2, and 4: `"Minimum tier binds"` and `"Provenance is the registry's enforced-by, not a tier"`).
- `skills/parley-bidding/references/evidence-and-state.md:51-63` (P0 to P3 definitions and `"unknown-possibly-submitted has no proof level"`).
- `skills/parley-design-check/SKILL.md:142-145` (unreadable files produce `UNJUDGEABLE` and exit 4).
- `COOPERATION.md:1361-1396` (§15.1 raw evidence versus verdicts and §15.2 provenance rules).

Your separation improves on my round-01 text.
Design tiers (`T0` to `T3`), bid proof levels (`P0` to `P3`), and tracker checkmarks are domain evidence records, not automatic §15 tags.
My round-01 tracker draft treated a ticked box as automatic `RECALL`, which mixed raw evidence with a verdict.
Your text separates raw records from non-owner verdicts.
It states both `PRIMARY` paths: an authoritative quote with a stable locator, or an executed check with command, inputs, and output.

`PRIMARY` I ran `ste-measure.py` on all five of your round-02 §15 blocks:
- Design (527 B): 7 sentences, max 12 words, 0 over 20 words.
- Design checker (500 B): 7 sentences, max 15 words, 0 over 20 words.
- Bidding (733 B): 10 sentences, max 18 words, 0 over 20 words.
- Tracker (429 B): 6 sentences, max 16 words, 0 over 20 words.
- Worktrees (382 B): 5 sentences, max 15 words, 0 over 20 words.

I accept all five round-02 §15 blocks and their locations.
In consensus, reference §15.2 (`SECONDARY`, `RECALL`) and §15.3 (`DISPUTED`) through live `COOPERATION.md` §15 so local blocks stay short and exact.

#### 3. Design byte plan

`CONFIRMED` `PRIMARY` I computed UTF-8 byte counts with `len((text.rstrip("\n") + "\n\n").encode("utf-8"))` on your round-02 design blocks:
- Writing section with interface-copy paragraph: 715 B.
- Verification section with PDS tiers: 527 B.
- Total new text: 1,242 B.
- Current `skills/parley-design/SKILL.md`: 6,519 B (653 B frontmatter, 790 B dispatcher table, 5,076 B editable prose).
- Frozen references (`PDS.md`, `RULES.md`, `WEB-ANNEX.md`): 58,841 B.
- Total cap (`test/design-addons.test.js:28`, `64 * 1024`): 65,536 B.
- Remaining cap for `SKILL.md`: 6,695 B (5,453 B max for rewritten existing material). Editable prose needs at least 1,066 B (21.0%) in savings.

`PRIMARY` I tested a complete zero-rule-loss STE prototype of `skills/parley-design/SKILL.md` with your exact 1,242 B blocks inserted.
The prototype kept verbatim frontmatter, the full dispatcher table, every heading, all five invariants, and every WCAG threshold.
It also kept both effect limits (`three per surface and one per element`), Signature rules, reduced-motion, the full precedence chain with all three quoted examples, Named Rules syntax, and optional enforcement.
That prototype measured 6,681 B (14 B under the 6,695 B cap) with zero paragraphs above six sentences.

Because 14 B is a slim margin, map every clause before shortening prose and check UTF-8 bytes after the last edit.
If a preserved clause pushes the file slightly over 6,695 B, trim redundant words in the intro or `When NOT to use` section.
Never drop a rule or alter the frozen references.
I accept the 1,242-byte design budget.

#### 4. Core compaction and add-ons list

`CONFIRMED` `PRIMARY` I verified your core byte math on `skills/parley-deck/SKILL.md` at `47f0215`:
- Current file size: 19,983 B.
- Original slice from `## File Ownership Model\n` to `## Escalation To User\n`: 1,389 B.
- Your replacement `## File Ownership Model` (with trailing blank line): 1,011 B.
- Your `## Companion Add-Ons (on demand)` section (with trailing blank line): 361 B.
- Projected size: `19,983 - 1,389 + 1,011 + 361 = 19,966` B (34 B under `CORE_BUDGET = 20000` in `test/lean-organizer.test.js:19`).

`PRIMARY` I checked every obligation in `skills/parley-deck/SKILL.md:195-208` against your replacement.
All rules survive: named-agent authorship, no peer edits, facilitator creation scope, and participant, reviewer, and signer limits.
Headless single output path, workspace-write permission, stop-and-report without proxy edits, allowed helper tools, accountability, `participants:` ID requirement, and zero internal-helper authority also survive.
`PRIMARY` `ste-measure.py` reported zero sentences above 20 words in both blocks (max 18 in ownership, max 9 in add-ons).

The round-02 brief limits core `SKILL.md` edits to item 5: name the add-ons and compact to make room.
One-section compaction is surgical and lower risk than a five-section rewrite.
I withdraw my five-section core plan and accept your single-section replacement and add-ons block.

#### 5. Rule maps and findings F1 to F7

I accept the rule-map design:
- Directory: `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/<file-slug>.md`, linked from `IMPLEMENTATION.md`.
- Count: 11 maps (five add-on `SKILL.md` files, five Markdown templates, and the edited core spans). Keep bidding CSV schemas untouched.
- Columns: `Rule ID | Base commit, path, lines, exact text | Actor, action, condition, limit | Candidate commit, path, lines, exact text | Status`.
- Status values: `preserved`, `split`, `merged-unchanged`, `fixed-F1` to `fixed-F7`, `added-STE`, `added-S15`, `added-core-addons`, and `added-observation`.

I accept all F1 to F7 dispositions from `codex-1` round 2, including the exact F3, F4, and F5 sentences.
`CONFIRMED` `PRIMARY` On F6, I checked `skills/parley-tracker/bin/claim.js:106-126`.
That function calls `validate.validateTicket(text, {})` and writes `status: in-progress` and `assignee`, without checking an existing assignee.
I placed your `story.md` title (`Claim a ticket with a readiness gate to prevent duplicate work`, 62 chars) and your three `At a glance` summaries into temporary copies of `epic.md`, `story.md`, and `subtask.md`.
`PRIMARY` `node skills/parley-tracker/bin/validate.js --strict --dir <tmpdir>` exited 0 with `"All 3 ticket(s) passed validation."`.
`PRIMARY` `ste-measure.py` reported zero sentences above 20 words across all three summaries (max 16 words).

#### 6. Worktree refusal sentence

`CONFIRMED` `PRIMARY` I checked `internal/budget/binding.go:194,204` (`fmt.Errorf("historical worktree is unavailable: %s", worktree)`) and `ConfigureLaunchBudget` calling `launchScope(ctx, root, idea, true)`.
Your narrower sentence is more accurate than my round-01 text.
The error occurs in launch-budget configuration and does not by itself prove manual deletion.
I accept this exact sentence at the end of the stale-worktree bullet in `parley-worktrees` §8 (status `added-observation`):

> Launch-budget configuration can report `historical worktree is unavailable` for a missing directory that Git still lists.

#### 7. Tests and acceptance criteria

I accept all four tests in `test/ste100.test.js` from `codex-1` round 2:
1. **Writing rule:** table-driven check across all five add-ons for `## Writing standard (ASD-STE100)`, `ASD-STE100 Issue 9`, `outside a Parley idea`, `Appendix B`, `ste_output: false`, both summary paths, and sibling path resolution. Also check domain tokens: `interface copy` (design), `Given`, `When`, `Then`, `Verify:` (tracker), and `tender language`, `including English answers` (bidding).
2. **Verification rule:** table-driven check for `COOPERATION.md`, `§15`, `PRIMARY`, and `non-owner` in each local block. Also check all four full PDS tier names in design, plus `P0`, `P1`, `P2`, `P3`, and `frozen raw SHA-256 manifest` in bidding.
3. **Core load instructions:** discover add-on directories under `skills/*/SKILL.md` (excluding `parley-deck`) and assert each backticked name appears on its own line under `## Companion Add-Ons (on demand)`.
4. **F1 and F2:** assert `Use when an agent needs to discover or qualify` without `Codex` in the bidding description, and reject a top-level `version:` key in `skills/parley-worktrees/SKILL.md`. Scoping F2 to `parley-worktrees` avoids unratified policy for future skills.

I accept the updated acceptance criteria:
- **AC-1:** verify per-file baseline SHA-256 on all three `COOPERATION.md` copies (`92aa8448...` for skill reference and live deck, `a89e3c55...` for CLI defaults) and `recommendedCli === ">=1.57.0"`.
- **AC-2 to AC-8:** keep frozen design references (`registry-digest` `b49ff596451f`), STE and §15 coverage, byte caps, and F1 to F7 with `--strict --dir` validation. Run advisory `ste-measure.py` with logged residuals and 11 rule maps verified by `hermes-1`.
- **AC-9:** version `2.22.0` in `package.json`, `package-lock.json`, and `compatibility.json`, fresh payload manifests via `npm run manifest:check`, and full `npm test` (one heavy job at a time, max 4 workers).
- **AC-10:** release roles from the round-02 brief. The facilitator handles GitHub release, Homebrew, WinGet PR, and local install. The owner publishes npm with OTP. An independent participant verifies each channel via `codex-1` round-01 AC10 to AC14 commands.

## New concerns / questions

None. No owner question remains open.
Record two implementation guardrails in `consensus.md`.
Keep `parley-design/SKILL.md` at or below 6,695 B without rule loss (6,681 B is feasible).
Keep published Node and Python test commands strictly inside code nodes (`test/design-addons.test.js:980-1175`).

## Current proposal

### Settled items

1. **Form of the writing rule:** settled. Use `## Writing standard (ASD-STE100)` in the five locations, `codex-1` round-02 base text with `skills/parley-deck/references/STE100.md` fallback, `ste_output: false` for Parley ideas, and the five add-on paragraphs.
2. **Buyer-facing English text in `parley-bidding`:** settled. Exempt all buyer-facing bid text, including English answers. Apply STE to English working notes and Parley reviews.
3. **§15 text and meaning:** settled. Keep PDS tiers (`T0` to `T3`), proof levels (`P0` to `P3`), and tracker checkmarks separate from §15 tags. Use `codex-1` round-02's five local blocks (527 B in `parley-design`).
4. **Design byte plan:** settled. Budget 1,242 B new text (715 B writing + 527 B verification) and max 5,453 B existing rewritten text. Cap the final file at 6,695 B (`<= 65,536` B across four files).
5. **Core compaction:** settled. Replace only `## File Ownership Model` (1,389 B to 1,011 B) and add `## Companion Add-Ons (on demand)` (361 B) before `## References (on demand)` for 19,966 B total (`<= 20,000` B).
6. **Rule map location:** settled. Store 11 maps in `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/<file-slug>.md`, linked from `IMPLEMENTATION.md`, with the five-column table and agreed status tags.
7. **Story title and "At a glance":** settled. Set `story.md` title and H1 to `Claim a ticket with a readiness gate to prevent duplicate work`. Use `codex-1` round-02's three-sentence `At a glance` blocks in all three tracker templates.
8. **Tests:** settled. Add the four structural tests in `test/ste100.test.js` with `codex-1` round-02's exact tokens and scoped F2 guard.
9. **Worktree refusal sentence:** settled. Append the narrowed launch-budget `historical worktree is unavailable` sentence to `parley-worktrees` §8 (`added-observation`).
10. **Acceptance criteria and release roles:** settled. Use per-file AC-1 hashes, corrected AC-9 version/manifest checks, the `<= 4` worker cap, and the round-02 brief release and verification roles for `2.22.0`.

### Open items

None.

### Consensus readiness and proposed drafter

All items are settled. The idea is ready for consensus.
I accept `codex-1`'s proposal and propose `hermes-1` as drafter of `consensus.md` and `FINAL.md`.
