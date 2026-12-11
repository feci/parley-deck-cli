---
idea: addon-skills-ste100-alignment
drafted-by: hermes-1
date: 2026-12-11
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Protocol context

- Packet command: `parley protocol packet --dir . --phase 3 --track deliberation --idea addon-skills-ste100-alignment --json`
- `context_mode`: `full`
- `source_sha256`: `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`
- `packet_sha256`: `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`
- `fallback_reason`: `""`
- Packet body path: `.parley-runtime/protocol-packets/full-phase3-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`
- Deck commit at consensus draft: `4ae735f86593c162b18ba80211f5d96fec29b5dd`
- Skill base commit: `47f021549cc0f9ccbda0a9918c574361b3376d8a` (skill `2.21.0`)

## Agreed decisions

All items from round 1 and round 2 are settled.
Both participants converged on every exact text, location, budget, test, and acceptance criterion below.
Where round-01 texts differed, both round-02 files accepted `codex-1`'s round-02 text unless another source is named.

### 1. STE100 writing rule in all five add-ons

Insert one `## Writing standard (ASD-STE100)` section into each add-on `SKILL.md` at these exact locations.
Source: `round-01/hermes-1.md:36-42`, accepted in `round-02/codex-1.md:35-36` and `round-02/hermes-1.md:27,55`.

- `skills/parley-design/SKILL.md`: after the two intro paragraphs, before `## When to use this skill`.
- `skills/parley-design-check/SKILL.md`: after the intro, before `## When to use it`.
- `skills/parley-tracker/SKILL.md`: after `## Core Rule`, before `## When to use this skill`.
- `skills/parley-worktrees/SKILL.md`: after the intro paragraphs, before `## When to use this skill (trigger)`.
- `skills/parley-bidding/SKILL.md`: after `## Core rule`, before `## Start every engagement`.

Use this exact base text in all five files (source: `round-02/codex-1.md:38-48`, accepted in `round-02/hermes-1.md:27,55`):

```markdown
## Writing standard (ASD-STE100)

Use ASD-STE100 Issue 9 for new English prose, including work outside a Parley idea.
In an idea, follow the live writing policy. Read Appendix B if the deck has adopted it.
Respect a documented working-language override. Apply any valid `ste_output: false` exception only to its idea.

Outside an idea, read `../parley-deck/references/STE100.md`.
If absent, use `skills/parley-deck/references/STE100.md` from the same package version.
Preserve all Appendix B exemptions, including quotations, code, required syntax, and tool output. Apply STE to the surrounding prose.
```

Append the matching add-on paragraph after one blank line (source: `round-02/codex-1.md:50-58`, accepted in `round-02/hermes-1.md:27,55`):

| Add-on | Exact paragraph to append |
| --- | --- |
| `skills/parley-design/SKILL.md` | Use the product brief's language and voice for interface copy. Apply STE to the design rationale and findings. |
| `skills/parley-design-check/SKILL.md` | Preserve checker commands, reports, and verdict tokens. Apply STE to your explanation. |
| `skills/parley-tracker/SKILL.md` | Preserve ticket IDs, audience tags, `[NFR]`, required headings, and the `n/a (reason)` syntax. Keep Gherkin keywords (`Given`, `When`, `Then`) and `Verify:` commands exact. Apply STE to the clauses and ticket prose. |
| `skills/parley-worktrees/SKILL.md` | Preserve commands, branch names, paths, and allocation fields. Apply STE to integration notes. |
| `skills/parley-bidding/SKILL.md` | Use the tender language for buyer-facing text. The STE rule exempts all buyer-facing bid text, including English answers. Preserve official forms, legal clauses, tender quotations, and portal text. Apply STE to English working notes and Parley reviews. |

Agreed writing-policy boundaries (source: `round-02/codex-1.md:60-68`, accepted in `round-02/hermes-1.md:56-57`):

- Exempt all interface copy that `parley-design` specifies. Apply STE to design rationale and findings.
- Exempt all buyer-facing bid text in `parley-bidding`, including English bid answers. Apply STE to English working notes and Parley reviews.
- Outside a Parley idea, honor an explicit written user instruction for that task.
- Reserve `ste_output: false` for a Parley idea. Set it in `00-prompt.md` at kickoff with an English reason, or change it later by owner direction or consensus.
- Add no standalone configuration key.
- Keep non-English owner chat outside the English file rule.
- Do not copy `STE100.md` into any add-on directory.

### 2. Verification integrity (§15) blocks in all five add-ons

Keep PDS tiers (`T0` to `T3`), bid proof levels (`P0` to `P3`), and tracker checkmarks separate from §15 provenance tags.
Do not change tier or proof-level definitions.
Reference `SECONDARY`, `RECALL`, and `DISPUTED` through live `COOPERATION.md` §15 so local blocks stay short.
Use these five exact texts and locations (source: `round-02/codex-1.md:84-148`, accepted in `round-02/hermes-1.md:28,80-81`).

**1. `skills/parley-design/SKILL.md`:** insert before `## Dispatcher — fixed read sets`.

```markdown
## Verification integrity (§15)

Locate the design record (`T0 ARTIFACT`) or parsed source (`T1 SOURCE`).
For higher tiers, locate the computed state (`T2 RENDERED`) or raster evidence (`T3 PIXEL`).
Below the rule's minimum tier, record `UNJUDGEABLE` with the reason.
For a Parley verdict, apply live `COOPERATION.md` §15 separately.
Only a non-owner may give that verdict.

For `PRIMARY`, quote the relevant authoritative passage with its stable locator. For your own check, quote the command, inputs, and relevant output.
```

**2. `skills/parley-design-check/SKILL.md`:** append at the end of `## Capability, and what it will not pretend`.

```markdown
### Verification integrity (§15)

For a Parley verdict, apply live `COOPERATION.md` §15.
Use the checker's `T0 ARTIFACT` or `T1 SOURCE` evidence. Preserve its report and each `UNJUDGEABLE` result.
Only a non-owner may give a Parley verdict on the claim.

For `PRIMARY`, quote the command you ran, its inputs, and the relevant output.
For an authoritative report, quote the relevant result with its stable locator.
Limit the verdict to the observed tier and the inputs that the checker could read.
```

**3. `skills/parley-bidding/SKILL.md`:** insert under `## Bind, stage, submit, and verify`, after the proof levels and their recovery instructions.

```markdown
### Verification integrity (§15)

For a Parley verdict, apply live `COOPERATION.md` §15. Only a non-owner may give that verdict.
Keep the proof level, adapter ceiling, approvals, and recovery state separate from the provenance tag.

For `PRIMARY`, quote the relevant authoritative passage with its stable locator. For your own check, quote the command, inputs, and relevant output.

- At P0, quote the human attestation. Limit the claim to what the operator attested.
- At P1, cite the portal success that the agent observed.
- At P2, cite the durable receipt or protocol with the submission identity and time.
- At P3, show the match between submitted bytes or unambiguous platform checksums and the frozen raw SHA-256 manifest.
```

**4. `skills/parley-tracker/SKILL.md`:** insert under `## Definition of Done = AC-id checklist`, after the Definition of Done checklist example.

```markdown
### Verification integrity (§15)

Keep the AC ID, `Verify:` command, and commit in the checklist.
A check mark records the implementer's report. For a Parley verdict, apply live `COOPERATION.md` §15.
Only a non-owner may give that verdict.
For `PRIMARY`, quote the command you ran, the inputs at that commit, and the relevant output.
You can also quote the relevant passage of an authoritative record with its stable locator.
```

**5. `skills/parley-worktrees/SKILL.md`:** insert in `## 5. Coordination manifest`, after the `## Integration log` example and outside its code fence.

```markdown
For a Parley verdict on a merge check, apply live `COOPERATION.md` §15.
Use the integration log to locate the merge commit and its check.
Only a non-owner may give the verdict in its own record.
For `PRIMARY`, quote your check command, its inputs at that commit, and the relevant output.
You can also quote the relevant passage of an authoritative record with its stable locator.
```

### 3. Core `skills/parley-deck/SKILL.md` compaction and add-ons list

Edit only two regions in `skills/parley-deck/SKILL.md`.
Leave `Startup Flow`, `Escalation To User`, `Automation Mode`, `References (on demand)`, and all other sections untouched.
Source: `round-02/codex-1.md:190-229`, accepted in `round-02/hermes-1.md:30,118-120`.

**Replacement of `## File Ownership Model`:** replace from `## File Ownership Model` up to `## Escalation To User` (1,389 B to 1,011 B, with one trailing blank line).

```markdown
## File Ownership Model

The named agent writes its file or signoff. Never edit another agent's file or signoff.

- The facilitator may create `00-prompt.md`, empty round/review directories, consensus drafts, `FINAL.md`, and orchestration inbox notes.
- Each participant writes only its own `round-NN/<agent-id>.md`.
- Each reviewer writes only its own `review/round-NN/<agent-id>.md`.
- Each signer appends only its own block to `consensus.md` or `review/consensus.md`.

Give each headless CLI participant one exact output path with workspace-write permission.
If it cannot write, stop. Report the blocker. Never write its file for it.

Participants may use subagents, retrieval, tools, scratchpads, or additional model calls.
The named participant remains accountable for its file and signoff.
A helper needs a listed `participants:` ID to own canonical rounds, reviews, consensus, or signoffs under that ID.
An internal helper has no participant seat, non-solo credit, file ownership, or signoff authority.
```

**Insertion of `## Companion Add-Ons (on demand)`:** insert directly before `## References (on demand)` (361 B, with one trailing blank line).

```markdown
## Companion Add-Ons (on demand)

Load by task.

- `parley-design` for design systems, rule changes, and interface audits.
- `parley-design-check` for design file and conformance checks.
- `parley-tracker` for canonical epics, stories, and subtasks.
- `parley-worktrees` for parallel edits and isolated tests.
- `parley-bidding` for software tenders and bids.
```

### 4. Fixes for findings F1 to F7 and audit observations

Apply these exact fixes (source: `round-02/codex-1.md:247-303`, accepted in `round-02/hermes-1.md:31-32,130-144`):

| Item | Target file(s) | Agreed fix |
| --- | --- | --- |
| F1 | `skills/parley-bidding/SKILL.md:3` | Replace `Use when Codex needs to discover or qualify` with `Use when an agent needs to discover or qualify`. Keep all other trigger phrases and `Never use it as authorization` exact. Leave `agents/openai.yaml` untouched. |
| F2 | `skills/parley-worktrees/SKILL.md:12` | Delete the frontmatter line `version: 0.1.0`. Use `package.json` as the release version. |
| F3 | `skills/parley-worktrees/SKILL.md`, `skills/parley-tracker/SKILL.md`, `skills/parley-tracker/templates/epic.md`, `skills/parley-deck/SKILL.md` | Do not edit `COOPERATION.md`. In `parley-worktrees` §9 use: `This add-on defines worktree allocation and integration. Keep canonical ownership in Parley Deck.` In `parley-tracker` core-relationship section use: `This add-on defines tracker mirrors. A core protocol change requires a separate §7 idea.` In `epic.md` use: `This add-on defines the ticket rules.` Preserve all local operational rules under those introductions. Add `## Companion Add-Ons (on demand)` to `parley-deck/SKILL.md`. |
| F4 | `skills/parley-worktrees/SKILL.md:36` | Replace the stale `English-only rule` reference with: `Read the live protocol first. Follow its transport, roster, and phase rules. Apply its writing policy under §6.6 and Appendix B where adopted.` |
| F5 | `skills/parley-tracker/SKILL.md` (`## Core Rule` and connector section) | State at first use and in the connector section: ``This package ships two ticket commands, `bin/validate.js` and `bin/claim.js`. File-to-tracker sync and `--pull` require a separate connector.`` Preserve one-way default sync, `mirror-owned`, default fields, conflict reporting, and fallback for unsupported fields. |
| F6 | `skills/parley-tracker/templates/{epic,story,subtask}.md` | Set `story.md` frontmatter `title` and H1 to the agreed imperative title below. Keep the user-story sentence in `## [B] Business`. Replace the `·`-joined `## At a glance` block in all three templates with the exact three-sentence blocks below. Keep the required HTML comment in each template. |
| F7 | All five add-on `SKILL.md` files | Insert the five exact §15 blocks in Section 2 above. |
| Observation 1 | `skills/parley-design/references/PDS.md` | Reject any edit. The file stays frozen and byte-identical. |
| Observation 2 | `skills/parley-worktrees/SKILL.md` §8 (stale-worktree bullet) | Append the exact worktree sentence below (`added-observation`). Keep the existing `git worktree prune` instruction separate. |

**Exact `story.md` frontmatter `title` and H1 text** (62 characters; source: `round-01/hermes-1.md:232` and `round-02/codex-1.md:262-266`, accepted in `round-02/hermes-1.md:31,133`):

```text
Claim a ticket with a readiness gate to prevent duplicate work
```

**Exact `## At a glance` blocks** (one source line per sentence, after the required template comment; source: `round-02/codex-1.md:268-290`, accepted in `round-02/hermes-1.md:31,133-135`):

`skills/parley-tracker/templates/story.md`:

```text
The author must be able to claim a ready ticket without duplicate work.
One claim runs the gap-scan and records the status and assignee.
A second claim on an in-progress ticket must fail with a non-zero exit.
```

`skills/parley-tracker/templates/epic.md`:

```text
Business readers, technical readers, and AI agents can use the same tickets.
The child stories and subtasks contain the implementation work.
The epic is complete when every child story is done and all epic acceptance criteria pass.
```

`skills/parley-tracker/templates/subtask.md`:

```text
The claim command must run the readiness scan before it writes a claim.
The change adds one command and preserves the templates and schema.
The command must claim a passing ticket and exit non-zero for a failing ticket.
```

**Exact worktree refusal sentence** (append to the stale-worktree bullet in `skills/parley-worktrees/SKILL.md` §8; source: `round-02/codex-1.md:299`, accepted in `round-02/hermes-1.md:32,142-144`):

```text
Launch-budget configuration can report `historical worktree is unavailable` for a missing directory that Git still lists.
```

### 5. STE rewrite scope, rule-map format, and location

Rewrite these ten files in ASD-STE100 Issue 9 without rule loss, plus the two edited core spans in `skills/parley-deck/SKILL.md`:

1. `skills/parley-design/SKILL.md`
2. `skills/parley-design-check/SKILL.md`
3. `skills/parley-tracker/SKILL.md`
4. `skills/parley-tracker/templates/epic.md`
5. `skills/parley-tracker/templates/story.md`
6. `skills/parley-tracker/templates/subtask.md`
7. `skills/parley-worktrees/SKILL.md`
8. `skills/parley-bidding/SKILL.md`
9. `skills/parley-bidding/assets/templates/qualification-brief.md`
10. `skills/parley-bidding/assets/templates/bid-book.md`
11. `skills/parley-deck/SKILL.md` (edited spans only: `## File Ownership Model` and `## Companion Add-Ons (on demand)`)

Keep `skills/parley-bidding/assets/templates/pricing-worksheet.csv` and `requirements-register.csv` untouched as inputs.
Keep `PDS.md`, `RULES.md`, `WEB-ANNEX.md`, and all three `COOPERATION.md` copies byte-identical.

**Rule-map location and count** (source: `round-01/hermes-1.md:119` and `round-02/codex-1.md:233-245`, accepted in `round-02/hermes-1.md:124-128`):

- Store 11 maps in `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/<file-slug>.md`, outside `skills/`.
- Link all 11 maps from `IMPLEMENTATION.md`.
- Split independent obligations into separate rows. Include warnings, exceptions, examples, table cells, and template comments.

**Exact rule-map table header** (source: `round-02/codex-1.md:237-240`, accepted in `round-02/hermes-1.md:127`):

```markdown
| Rule ID | Base commit, path, lines, exact text | Actor, action, condition, limit | Candidate commit, path, lines, exact text | Status |
| --- | --- | --- | --- | --- |
```

**Allowed `Status` values** (source: `round-02/codex-1.md:242-243`, accepted in `round-02/hermes-1.md:128`):

`preserved`, `split`, `merged-unchanged`, `fixed-F1` through `fixed-F7`, `added-STE`, `added-S15`, `added-core-addons`, and `added-observation`.

### 6. Byte budgets

Do not raise any test byte ceiling.
Count each inserted block in UTF-8 with `len((text.rstrip("\n") + "\n\n").encode("utf-8"))`.
Verify final files with `wc -c`.
Source: `round-02/codex-1.md:168-185,225-228`, verified in `round-02/hermes-1.md:85-111`.

**`skills/parley-design/SKILL.md` budget** (binding 4-file cap: `65,536` B in `test/design-addons.test.js:28`; per-file cap `7,168` B):

| Budget item | Bytes |
| --- | ---: |
| Frozen references (`PDS.md` 25,594 + `RULES.md` 23,225 + `WEB-ANNEX.md` 10,022) | 58,841 |
| Maximum final `skills/parley-design/SKILL.md` (`65,536 - 58,841`) | 6,695 |
| Base `skills/parley-design/SKILL.md` at `47f0215` (max net growth `+176` B) | 6,519 |
| Writing section with interface-copy paragraph (with trailing blank line) | 715 |
| Verification section with PDS tiers (with trailing blank line) | 527 |
| Total new text (`715 + 527`) | 1,242 |
| Maximum for all rewritten existing material (`6,695 - 1,242`) | 5,453 |
| Minimum compaction saving from the 6,519-byte base (`6,519 - 5,453`) | 1,066 |

Keep verbatim frontmatter, the dispatcher table, every heading, all five invariants, and all WCAG numbers.
Keep both effect limits (`three per surface and one per element`), Signature rules, and reduced-motion.
Keep the full precedence chain with all three quoted examples, Named Rules syntax, and optional enforcement.

**`skills/parley-deck/SKILL.md` budget** (binding cap: `20,000` B in `test/lean-organizer.test.js:19`):

| Budget item | Bytes |
| --- | ---: |
| Base `skills/parley-deck/SKILL.md` at `47f0215` | 19,983 |
| Removed original `## File Ownership Model` span | -1,389 |
| Replacement `## File Ownership Model` (with trailing blank line) | +1,011 |
| Inserted `## Companion Add-Ons (on demand)` (with trailing blank line) | +361 |
| Projected final `skills/parley-deck/SKILL.md` (34 B slack) | 19,966 |

### 7. Test-pinned strings and protected invariants

Preserve every item below byte-for-byte during all rewrites.
Source: `round-01/codex-1.md:218-241` and `round-01/hermes-1.md:180-221`, confirmed in `round-02/codex-1.md:316-323`.

1. **`test/lean-organizer.test.js` (`skills/parley-deck/SKILL.md`):**
   - Size `<= 20,000` bytes.
   - Verbatim frontmatter `description:` line.
   - Verbatim `## Core Rule` heading and text, including `Act as the facilitator agent. Every participant writes its own protocol artifact`.
   - Driver commands: `parley run`, `parley continue`, `parley wait`, `parley status`, `parley consensus`, `parley preflight`.
   - All 8 `references/<name>` links: `ARTIFACT_TEMPLATES.md`, `COOPERATION.md`, `EXHAUSTION_AND_HANDOVER.md`, `HEADLESS_LAUNCH.md`, `ROSTER_AND_PROTOCOL.md`, `STE100.md`, `WORKED_EXAMPLES.md`, `compatibility.json`.
   - Core headings outside fences: `Core Rule`, `Non-Solo Requirement`, `Required Protocol Context`, `Automation Mode`, `Startup Flow`, `File Ownership Model`, `Escalation To User`, `Quality Gates`, plus `## Driver-First Operation`. Do not reintroduce relocated headings into core.
   - In `Driver-First Operation`: `pure organizer`, `parley organizer brief --idea <slug>`, and `RAW artifact` (`/raw artifact/i`).
2. **`test/ste100.test.js`:**
   - `skills/parley-deck/SKILL.md` includes `references/STE100.md`.
   - `skills/parley-deck/references/STE100.md` and `COOPERATION.md` Appendix B stay untouched and share one exact rule body.
3. **`test/design-addons.test.js`:**
   - `skills/parley-design/` has exactly four doctrine files plus `parley-addon.json`.
   - Per-file byte caps: `SKILL.md <= 7,168`, `PDS.md <= 25,600`, `RULES.md <= 24,576`, `WEB-ANNEX.md <= 11,264`, total `<= 65,536`.
   - Forbidden placeholders in `parley-design` and `parley-design-check`: `/<TODO>/i`, `/\bTBD\b/`, `/\bFIXME\b/`, `/XXX+/`, `/lorem ipsum/i`, `/goes here/i`.
   - `PDS.md` `registry-digest` matches the first 12 hex characters of `RULES.md` SHA-256 (`b49ff596451f`).
   - Every cited `(core|web):[a-z0-9][a-z0-9-]*` rule ID exists in `RULES.md`.
   - No `addons/` substring anywhere under `skills/`.
   - Keep published Node test commands (`node --test "skills/parley-design-check/test/*.test.js"`, `node --test "skills/parley-tracker/bin/*.test.js"`) inside clean code nodes.
   - Keep at least five published Python script commands inside clean code nodes. Preserve manifest build, ZIP build, ZIP diff, release lint, and completeness lint, with continuations.
   - Never put those command binaries and flags together in prose.
4. **`test/bidding-addon.test.js` and `skills/parley-bidding/scripts/tests/test_skill_structure.py`:**
   - No `software-bidding` substring anywhere under `skills/parley-bidding/`.
   - `skills/parley-bidding/SKILL.md` has `<= 500` lines, no `[TODO:`, top-level `name: parley-bidding`, `"Never use it as authorization"`, and every `references/<name>.md` link.
   - `assets/templates/*` must not contain `DTVP`, `ELViS`, `Cosinex` (case-insensitive), or `BYTE`.
   - Keep this exact single-line E3b consent paragraph byte-identical in `skills/parley-bidding/SKILL.md` and `references/parley-integration.md`:

```text
Parley Deck's generic external-backend disclosure default never satisfies E3b. Before any tender-derived brief, excerpt, file or data class is sent, obtain tender-scoped E3b approval for the exact roster, providers, packet/allowlist, redactions and restrictions. No Parley consensus, signoff or default approval satisfies E3b, E5, E6, E7 or E8.
```

5. **`skills/parley-tracker/bin/validate.js`, `validate.test.js`, and `claim.test.js`:**
   - All three templates pass `validate.validateTicket()` and CLI exit 0. Each fails if a `<placeholder>` enters `^title:.*$`.
   - Preserve `Given`, `When`, `Then`, `Verify:`, and at least one `Do not` constraint.
   - Preserve `[NFR]`, audience tags, AC IDs, `COMMIT-SHA`, and all required body headings.
   - Preserve `## [B] Business` as `n/a (reason)` and `## Acceptance criteria` in `subtask.md`.
   - Preserve `BLOCKED:`, PDS verdicts, signoffs, command arguments, schema keys, and frontmatter except for F1, F2, and F6.
6. **`scripts/build-addon-manifest.js --check`:**
   - `compatibility.json` `skillVersion` equals `package.json` `version`.
   - `parley-addon.json` omits a top-level `version` key (`test/bidding-addon.test.js:177`) and matches regenerated payload hashes.

### 8. Four new structural tests in `test/ste100.test.js`

Add four narrow structural tests to `test/ste100.test.js`.
Do not add a prose linter or a dictionary gate.
Source: `round-02/codex-1.md:307-314`, accepted in `round-02/hermes-1.md:33,148-152`.

1. **Writing rule:** Use one table over all five add-ons (`parley-design`, `parley-design-check`, `parley-tracker`, `parley-worktrees`, `parley-bidding`). Read the body outside frontmatter. Require `## Writing standard (ASD-STE100)`, `ASD-STE100 Issue 9`, `outside a Parley idea`, `Appendix B`, and `ste_output: false`. Require `../parley-deck/references/STE100.md` and `skills/parley-deck/references/STE100.md`, and resolve the sibling path from each packaged add-on. Check domain tokens inside the writing section: `interface copy` (`parley-design`); `Given`, `When`, `Then`, and `Verify:` (`parley-tracker`); `tender language` and `including English answers` (`parley-bidding`).
2. **Verification rule:** Use one table over all five add-ons. Require `COOPERATION.md`, `§15`, `PRIMARY`, and `non-owner` together in each local verification section or paragraph. Require all four full PDS tier names (`T0 ARTIFACT`, `T1 SOURCE`, `T2 RENDERED`, `T3 PIXEL`) in `parley-design`. Require `P0`, `P1`, `P2`, `P3`, and `frozen raw SHA-256 manifest` in `parley-bidding`.
3. **Core load instructions:** Discover add-on directories from `skills/*/SKILL.md` and exclude `parley-deck`. Require each backticked add-on name on its own line under `## Companion Add-Ons (on demand)` in `skills/parley-deck/SKILL.md`.
4. **F1 and F2 guards:** In `skills/parley-bidding/SKILL.md` frontmatter `description`, require `Use when an agent needs to discover or qualify` and reject `Codex`. Reject a top-level `version:` key in `skills/parley-worktrees/SKILL.md` frontmatter. Scope F2 to `parley-worktrees` only so no unratified policy binds future skills.

### 9. Observable acceptance criteria and verification commands

Run commands in `../addons-ste100-skill` unless a row specifies another location.
Run one heavy job at a time and cap test workers at four, including child suites.
Check machine load, memory pressure, and swap before heavy runs.

**Baseline hashes for AC-1 and AC-2:**

```text
20745260c7c1afb05e6b20c90ee41f598ae029fd032db861d21acfc3fda4383c  skills/parley-design/references/PDS.md
b49ff596451f68746460316abe00da390d4ef7ab680c941f82eaf286b2718574  skills/parley-design/references/RULES.md
e09db667517dddfbe747509507c22f4b4117cba2358cf185c523829966cb01ce  skills/parley-design/references/WEB-ANNEX.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  skills/parley-deck/references/COOPERATION.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  ../addons-ste100/parley-deck/COOPERATION.md
a89e3c55fcd4754892868fa67cb44ba145200eba2dd1bfd2222186b53d7a3fd4  ../addons-ste100/internal/protocol/defaults/COOPERATION.md
```

**Source acceptance criteria (AC-1 to AC-9; source: `round-01/codex-1.md:250-260`, `round-01/hermes-1.md:313-324`, `round-02/codex-1.md:331-354`, accepted in `round-02/hermes-1.md:34,154-158`):**

| ID | Observable result | Verification command |
| --- | --- | --- |
| AC-1 | Each protocol copy matches its own baseline SHA-256 above (`92aa8448...` for skill reference and live deck; `a89e3c55...` for CLI defaults). `recommendedCli` is `>=1.57.0`. | `shasum -a 256 skills/parley-deck/references/COOPERATION.md ../addons-ste100/{parley-deck,internal/protocol/defaults}/COOPERATION.md && node -e 'const a=require("node:assert/strict"),c=require("./skills/parley-deck/references/compatibility.json"); a.equal(c.recommendedCli,">=1.57.0")'` |
| AC-2 | `PDS.md`, `RULES.md`, and `WEB-ANNEX.md` match their baseline SHA-256 hashes above. `registry-digest` stays `b49ff596451f`. | `shasum -a 256 skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md` |
| AC-3 | All five add-ons pass the writing-rule test (heading, Issue 9, standalone scope, Appendix B, `ste_output: false`, both summary paths, sibling resolution, domain exemptions). | `node --test --test-concurrency=1 test/ste100.test.js` |
| AC-4 | All five add-ons pass the §15 test (`COOPERATION.md`, `§15`, `PRIMARY`, `non-owner`, PDS tiers in design, P0 to P3 and frozen raw SHA-256 manifest in bidding) without redefining tiers or proof levels. | `node --test --test-concurrency=1 test/ste100.test.js` |
| AC-5 | Core `parley-deck/SKILL.md` names all five add-ons and stays `<= 20,000` B (projected 19,966 B). `parley-design/SKILL.md` stays `<= 6,695` B and the four design files stay `<= 65,536` B. | `wc -c skills/parley-{deck,design}/SKILL.md skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md && node --test --test-concurrency=1 test/lean-organizer.test.js test/design-addons.test.js` |
| AC-6 | Findings F1 to F7 and the worktree observation are fixed. Strict directory validation passes all three tracker templates with exit 0. | `node --test --test-concurrency=1 test/ste100.test.js && node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates` |
| AC-7 | Advisory `ste-measure.py` on all 10 rewritten files targets zero non-exempt sentences above 25 words and zero paragraphs above six sentences; every residual is logged with location and reason. Reviewer checks procedural 20-word limits, tables, template comments, and edited core spans manually. | `python3 ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md` |
| AC-8 | All 11 rule maps exist under `rule-maps/`, link from `IMPLEMENTATION.md`, and pass independent review by `hermes-1` against `git diff` with zero undocumented deletions or added restrictions. | `git diff --word-diff=plain 47f0215 -- 'skills/*/SKILL.md' 'skills/parley-tracker/templates/*.md' 'skills/parley-bidding/assets/templates/*.md'` with all 11 rule maps open |
| AC-9 | `package.json`, `package-lock.json`, and `compatibility.json` report `2.22.0` (`recommendedCli` `>=1.57.0`). All six regenerated `parley-addon.json` manifests verify. Full package suite exits 0. | `node -e 'const a=require("node:assert/strict"),p=require("./package.json"),l=require("./package-lock.json"),c=require("./skills/parley-deck/references/compatibility.json"); for(const v of [p.version,l.version,l.packages[""].version,c.skillVersion]) a.equal(v,"2.22.0"); a.equal(c.recommendedCli,">=1.57.0")' && npm run manifest:check && npm test` |

**Release and local installation criteria (AC-10a to AC-10e; source: `round-01/codex-1.md:289-299` and `round-02/codex-1.md:355-371`, accepted in `round-02/hermes-1.md:158`):**

Release roles follow `runs-handoff/addons-ste100-2026-12-11/round-02-brief.md`.
The facilitator executes the GitHub release, Homebrew tap update, WinGet PR, and local installation.
The owner publishes npm with a one-time password.
An independent participant verifies every channel.

| ID | Channel and actor | Observable result for `2.22.0` | Verification command |
| --- | --- | --- | --- |
| AC-10a | GitHub (facilitator publishes; non-owner verifies) | Tag `v2.22.0` resolves to the reviewed commit; release is not a draft; both Windows assets (`windows-x64.exe`, `windows-arm64.exe`) and digests match the successful asset workflow. | `gh release view v2.22.0 --repo feci/parley-deck-skill --json tagName,targetCommitish,isDraft,assets` |
| AC-10b | npm (owner publishes with OTP; non-owner verifies) | npm serves `2.22.0` with `dist.integrity` matching the reviewed tarball. | `npm view parley-deck-skill@2.22.0 version dist.integrity --json` |
| AC-10c | Homebrew (facilitator updates tap; non-owner verifies) | Stable formula names `2.22.0`; tag archive URL and SHA-256 match the independently computed GitHub tag archive hash. | `gh api -H 'Accept: application/vnd.github.raw+json' repos/feci/homebrew-parley/contents/Formula/parley-deck-skill.rb` |
| AC-10d | WinGet (facilitator opens upstream PR; non-owner verifies) | Both installer hashes match the final GitHub assets. Record an open upstream PR as pending publication until the catalog serves `2.22.0`. | `winget show --id Feci.ParleyDeckSkill --exact --version 2.22.0 --source winget` |
| AC-10e | Local runtimes (facilitator runs `install --target all`; non-owner verifies) | Every detected runtime (baseline inventory: `codex`, `claude`, `agy`, `gemini`, `hermes`, `kimi`, `droid`, `vibe`, `zcode`; log any new or missing target) has all six `valid` skills at `2.22.0`. | `parley-deck-skill status --target all --json && parley-deck-skill doctor --target all --json` |

## Agreed trade-offs

- **Tight design byte margin (`6,695` B cap; prototype reached `6,681` B).** The shared writing rule and 527-byte §15 block add 1,242 bytes to `skills/parley-design/SKILL.md`. We compact existing prose by at least 1,066 bytes. We do not raise the 65,536-byte limit or shorten the shared rule.
- **Surgical core edit instead of full core rewrite.** We replace only `## File Ownership Model`, so older prose in other core sections stays untouched and outside scope. In return, the core diff stays small and 34 bytes below `CORE_BUDGET = 20000`.
- **Full exemption for buyer-facing bid text.** We exempt English bid answers as well as non-English tenders. That trades STE uniformity inside buyer prose for formal compliance with tender rules and buyer forms.
- **Advisory measurement and structural tests instead of a prose linter.** Tests guard rule presence, paths, domain tokens, and F1/F2 regressions. Semantic equivalence and STE quality rely on the 11 rule maps and independent review.
- **Scoped F2 guard.** The `version:` rejection test covers only `skills/parley-worktrees/SKILL.md`. That stops F2 regressions and sets no unratified policy for future skills.
- **WinGet catalog timing.** External maintainers review WinGet PRs. Thus AC-10d records verified hashes and PR state until catalog publication completes.

## Open items deferred to implementation

No design decision remains open.
Implementation (`codex-1`) and independent review (`hermes-1`) complete these execution items:

1. Build all 11 clause-level rule maps under `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/` and link them from `IMPLEMENTATION.md`.
2. Rewrite the 10 in-scope files in ASD-STE100 and apply the two core `SKILL.md` edits. Keep `skills/parley-design/SKILL.md <= 6,695` B (trim intro or `When NOT to use` phrasing if needed, never drop a rule). Keep every published Node and Python command strictly inside code nodes.
3. Implement the four tests in `test/ste100.test.js`. Update versions to `2.22.0` in `package.json`, `package-lock.json`, and `compatibility.json`. Regenerate all six `parley-addon.json` manifests with `npm run manifest:addons`, then run AC-1 through AC-9.
4. Record advisory `ste-measure.py` outputs and any residuals with line numbers and reasons in `IMPLEMENTATION.md`.
5. After independent review passes, run the `2.22.0` release steps. The facilitator handles GitHub, Homebrew, the WinGet PR, and local install; the owner handles npm OTP. Then run independent channel verification (AC-10a through AC-10e).

## Comparison & blind spots

### Agreement, partial coverage, and unique insights

- **Converged core:** Both participants independently confirmed findings F1 to F7 against HEAD. Both agreed to keep `PDS.md`, `RULES.md`, `WEB-ANNEX.md`, and `COOPERATION.md` byte-identical. Both agreed to link `../parley-deck/references/STE100.md` without duplication, and to use clause-level rule maps plus structural tests.
- **Unique insights from `codex-1`:** `codex-1` verified the CLI default `COOPERATION.md` hash (`a89e3c55...`). It caught `test/bidding-addon.test.js:177`, which forbids a top-level `version` key in `parley-addon.json`. It found the `skills/parley-deck/references/STE100.md` fallback (`lib/installer.js:931,1037`), separated domain evidence from §15 tags, and kept core edits to `## File Ownership Model`.
- **Unique insights from `hermes-1`:** `hermes-1` set the five `## Writing standard (ASD-STE100)` positions and proved `skills/parley-design/SKILL.md` fits `<= 6,695` B (6,681 B prototype). It spotted F6's `·`-joined `At a glance` pattern in `epic.md` and `subtask.md`. It surfaced the published-command code-node trap (`test/design-addons.test.js:980-1175`) and the `internal/budget/binding.go` worktree refusal (narrowed by `codex-1`).
- **Verdict conflicts (§15.3):** None. `hermes-1` withdrew its two round-01 errors (AC-1 CLI default hash and AC-9 `parley-addon.json` `version` field) by `SELF-CORRECTION` in `round-02/hermes-1.md:36-39`. No `DISPUTED` claim remains.

### Role concentration (§15.5)

The declared facilitator (`claude-1`) is a pure organizer and is neither a participant nor the drafter.
`hermes-1` is a participant, consensus drafter, proposed `FINAL.md` drafter, and Phase 6 independent reviewer.
`codex-1` is a participant and designated Phase 5 implementer (`00-prompt.md:6-11`).
No facilitator-drafter concentration exists, and the drafter and implementer roles stay separate.
Per §15.5, this file still includes `## Drafter position changes` so every shift since round 1 stays auditable.

### Correlated agreement and falsifiers (§15.6(b))

Unanimity between `codex-1` (`codex/gpt-6.2-astra`) and `hermes-1` (`openrouter/google/gemini-4-neon`) is a shared prior among related models, not independent evidence.
Two participants who run in sequence can also anchor on the same framing.

What would make the agreed design wrong:

1. **Silent rule loss under compression.** A 1,066-byte compaction in `skills/parley-design/SKILL.md` could drop a limit or exception. A split of 49 long sentences in `parley-design-check/SKILL.md` carries the same risk.
2. **Unreachable STE summary in custom installs.** A runtime that installs an add-on alone could miss `../parley-deck/references/STE100.md`. If that runtime lacks package files, the package fallback also fails.
3. **Hidden test or validator regressions.** Rewrites could trip the published-command scanner (`test/design-addons.test.js:980-1175`) or alter a `validate.js` match. Exact text insertions could also push `parley-design/SKILL.md` past 6,695 bytes.
4. **Full STE vocabulary conformance.** Neither participant checked rewritten text against the copyrighted ASD-STE100 Issue 9 dictionary. Conformance rests on Appendix B and manual review.

### Blind spots (what neither participant addressed in depth)

- **Older decks without Appendix B:** An installed 2.22.0 add-on defers to live deck policy. Neither participant tested how an agent resolves mixed guidance when an older deck states "English only" in §6.6.
- **Unedited core prose and out-of-scope references:** `parley-deck/SKILL.md` keeps 14 baseline sentences over 25 words outside `## File Ownership Model`. Bidding `references/*.md` and frozen design references also stay outside this scope.
- **F1 trigger recall across runtimes:** Neither participant tested skill-selection recall across all nine runtimes after the F1 edit (`Codex` to `an agent`) in `parley-bidding`.

## Drafter position changes

Since `round-02/hermes-1.md` (the drafter's most recent round file): **None.**

All shifts from `round-01/hermes-1.md` already appeared in `round-02/hermes-1.md:21-40`.
There, `hermes-1` adopted `codex-1`'s round-02 base writing text, five add-on paragraphs, five §15 blocks, and 1,242-byte design budget.
It also adopted single-section core compaction, three `At a glance` summaries, and the narrowed worktree refusal.
Finally, it adopted the four test specs with a scoped F2 guard and the fixed AC-1, AC-9, and AC-10.

## Alternatives disposition

Per `COOPERATION.md` §15.6(c), every alternative from both round-01 `## Existing alternatives` tables has a disposition below:

- **ALT-1 (`round-01/hermes-1.md:341`, `round-01/codex-1.md:305`):** Rely only on `parley-deck/SKILL.md` and `COOPERATION.md` §6.6. **Reject.** Add-ons also run outside Parley ideas, so core alone misses standalone runs.
- **ALT-2 (`round-01/hermes-1.md:342`, `round-01/codex-1.md:305`):** Copy `STE100.md` into each add-on. **Reject.** A duplicate file breaks `parley-design`'s four-file limit (`test/design-addons.test.js:30-50`) and creates drift. **Adopt** links to Appendix B, sibling `../parley-deck/references/STE100.md`, and package fallback `skills/parley-deck/references/STE100.md`.
- **ALT-3 (`round-01/hermes-1.md:343`, `round-01/codex-1.md:308`):** Build a prose linter or dictionary gate. **Reject.** Explicit non-goal in `00-prompt.md`. **Adopt** advisory `source-context/ste-measure.py` and independent review.
- **ALT-4 (`round-01/hermes-1.md:344`, `round-01/codex-1.md:308`):** Hand-check hashes and published commands. **Reject.** **Adopt** existing `scripts/build-addon-manifest.js`, `test/design-addons.test.js`, `test/lean-organizer.test.js`, `test/bidding-addon.test.js`, and `skills/parley-tracker/bin/validate.js`.
- **ALT-5 (`round-01/codex-1.md:306`, `round-01/hermes-1.md:119`):** Inline rule maps inside `IMPLEMENTATION.md`. **Reject.** **Adopt** 11 files in `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/<file-slug>.md`, linked from `IMPLEMENTATION.md`, with Git `47f0215` for diffs.
- **ALT-6 (`round-01/codex-1.md:307`, `round-01/hermes-1.md:328-333`):** Extend `test/ste100.test.js` with four structural tests. **Adopt.** That extension guards rule presence, paths, §15 links, core add-on names, and F1/F2 without a style gate.
- **ALT-7 (`round-01/hermes-1.md:162-178`, `round-01/codex-1.md:179-216`):** Compact five sections of `skills/parley-deck/SKILL.md`. **Reject.** **Adopt** single-section replacement of `## File Ownership Model` (19,966 B total, inside scope).
- **ALT-8 (`round-01/codex-1.md:61`, `round-01/hermes-1.md:100-103`):** Apply STE to free English bid prose in `parley-bidding`. **Reject.** **Adopt** full buyer-text exemption, including English bid answers, to protect formal tender deliverables.

## Signoffs

<!-- Each agent APPENDS their signoff block. Do NOT edit others' blocks. -->

### Signoff: hermes-1 — 2026-12-11
Status: ✅ ACCEPT
Drafter: yes
Notes: Drafted from the converged round-02 positions of `codex-1` and `hermes-1`. Verified all exact quoted texts, byte budgets, hashes, test specifications, and acceptance criteria against the round files. Ready for `codex-1` signoff and `FINAL.md`.

### Signoff: codex-1 — 2026-12-11
Status: ✅ ACCEPT
Notes: I accept the decisions as implementer. The exact insertions match the round files. I measured 19,966 bytes for the proposed core file. The two design additions use 1,242 bytes. An in-memory design draft fit the 6,695-byte limit. All six baseline hashes matched. The tracker validator accepted the three proposed template summaries. For AC-9, use a runner that bounds the outer and nested test suites. For AC-10a, match the versioned Windows filenames and check the tag commit and workflow run separately. Candidate tests and release checks belong to their stated phases.
Protocol context: `context_mode: full`. Both `source_sha256` and `packet_sha256` were `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`. The renderer returned no `fallback_reason`.
