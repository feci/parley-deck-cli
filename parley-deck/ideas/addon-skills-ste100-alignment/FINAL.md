---
idea: addon-skills-ste100-alignment
status: final
author: hermes-1
consensus-date: 2026-12-11
participants: [codex-1, hermes-1]
---

## Final plan / specification

Bring all five add-on skills in `parley-deck-skill` into line with the live Parley Deck protocol.
Add a binding ASD-STE100 Issue 9 writing rule and a §15 verification integrity rule to each add-on.
Rewrite all ten in-scope add-on markdown files in ASD-STE100 without rule loss.
Fix audit findings F1 through F7 and the worktree-refusal observation.

Compact `## File Ownership Model` in `skills/parley-deck/SKILL.md` so core names all five add-ons within 20,000 bytes.
Add four narrow structural tests to `test/ste100.test.js`.
Release `parley-deck-skill` `2.22.0` on all channels and install it into all detected local runtimes.

### Protocol context and Phase 4 verification

- Packet command: `parley protocol packet --dir . --phase 4 --track deliberation --idea addon-skills-ste100-alignment --json`
- `context_mode`: `full`
- `source_sha256`: `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`
- `packet_sha256`: `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`
- `fallback_reason`: `""`
- Packet body path: `.parley-runtime/protocol-packets/full-phase4-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`
- Phase 4 canonical-artifact check: verified on disk. Both active non-facilitator participants (`codex-1` and `hermes-1`) authored `round-01/<id>.md`, `round-02/<id>.md`, and `✅ ACCEPT` signoffs in `consensus.md`. `parley consensus status --dir . addon-skills-ste100-alignment` reports `Consensus: ready`.
- No protocol change occurs. No CLI release occurs. No global core release occurs.

### 1. STE100 writing rule in all five add-ons

Insert one `## Writing standard (ASD-STE100)` section into each add-on `SKILL.md` at these exact locations:

- `skills/parley-design/SKILL.md`: after the two intro paragraphs, before `## When to use this skill`.
- `skills/parley-design-check/SKILL.md`: after the intro, before `## When to use it`.
- `skills/parley-tracker/SKILL.md`: after `## Core Rule`, before `## When to use this skill`.
- `skills/parley-worktrees/SKILL.md`: after the intro paragraphs, before `## When to use this skill (trigger)`.
- `skills/parley-bidding/SKILL.md`: after `## Core rule`, before `## Start every engagement`.

Use this exact base text in all five files:

```markdown
## Writing standard (ASD-STE100)

Use ASD-STE100 Issue 9 for new English prose, including work outside a Parley idea.
In an idea, follow the live writing policy. Read Appendix B if the deck has adopted it.
Respect a documented working-language override. Apply any valid `ste_output: false` exception only to its idea.

Outside an idea, read `../parley-deck/references/STE100.md`.
If absent, use `skills/parley-deck/references/STE100.md` from the same package version.
Preserve all Appendix B exemptions, including quotations, code, required syntax, and tool output. Apply STE to the surrounding prose.
```

Append the matching add-on paragraph after one blank line:

| Add-on | Exact paragraph to append |
| --- | --- |
| `skills/parley-design/SKILL.md` | Use the product brief's language and voice for interface copy. Apply STE to the design rationale and findings. |
| `skills/parley-design-check/SKILL.md` | Preserve checker commands, reports, and verdict tokens. Apply STE to your explanation. |
| `skills/parley-tracker/SKILL.md` | Preserve ticket IDs, audience tags, `[NFR]`, required headings, and the `n/a (reason)` syntax. Keep Gherkin keywords (`Given`, `When`, `Then`) and `Verify:` commands exact. Apply STE to the clauses and ticket prose. |
| `skills/parley-worktrees/SKILL.md` | Preserve commands, branch names, paths, and allocation fields. Apply STE to integration notes. |
| `skills/parley-bidding/SKILL.md` | Use the tender language for buyer-facing text. The STE rule exempts all buyer-facing bid text, including English answers. Preserve official forms, legal clauses, tender quotations, and portal text. Apply STE to English working notes and Parley reviews. |

Apply these writing-policy boundaries:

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
Use these five exact texts and locations.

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

Apply these exact fixes:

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

**Exact `story.md` frontmatter `title` and H1 text** (62 characters):

```text
Claim a ticket with a readiness gate to prevent duplicate work
```

**Exact `## At a glance` blocks** (one source line per sentence, after the required template comment):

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

**Exact worktree refusal sentence** (append to the stale-worktree bullet in `skills/parley-worktrees/SKILL.md` §8):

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
Do not rewrite `skills/parley-bidding/references/*.md`, core `references/*.md`, or other files outside scope.

Store 11 clause-level rule maps in `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/<file-slug>.md`, outside `skills/`.
Link all 11 maps from `IMPLEMENTATION.md`.
Split independent obligations into separate rows.
Include warnings, exceptions, examples, table cells, and template comments.

Use this exact rule-map table header:

```markdown
| Rule ID | Base commit, path, lines, exact text | Actor, action, condition, limit | Candidate commit, path, lines, exact text | Status |
| --- | --- | --- | --- | --- |
```

Use only these `Status` values:
`preserved`, `split`, `merged-unchanged`, `fixed-F1` through `fixed-F7`, `added-STE`, `added-S15`, `added-core-addons`, and `added-observation`.

### 6. Byte budgets

Do not raise any test byte ceiling.
Count each inserted block in UTF-8 with `len((text.rstrip("\n") + "\n\n").encode("utf-8"))`.
Verify final files with `wc -c`.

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
If margin is tight, trim intro or `When NOT to use` phrasing without rule loss.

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

1. **Writing rule:** Use one table over all five add-ons (`parley-design`, `parley-design-check`, `parley-tracker`, `parley-worktrees`, `parley-bidding`). Read the body outside frontmatter. Require `## Writing standard (ASD-STE100)`, `ASD-STE100 Issue 9`, `outside a Parley idea`, `Appendix B`, and `ste_output: false`. Require `../parley-deck/references/STE100.md` and `skills/parley-deck/references/STE100.md`, and resolve the sibling path from each packaged add-on. Check domain tokens inside the writing section: `interface copy` (`parley-design`); `Given`, `When`, `Then`, and `Verify:` (`parley-tracker`); `tender language` and `including English answers` (`parley-bidding`).
2. **Verification rule:** Use one table over all five add-ons. Require `COOPERATION.md`, `§15`, `PRIMARY`, and `non-owner` together in each local verification section or paragraph. Require all four full PDS tier names (`T0 ARTIFACT`, `T1 SOURCE`, `T2 RENDERED`, `T3 PIXEL`) in `parley-design`. Require `P0`, `P1`, `P2`, `P3`, and `frozen raw SHA-256 manifest` in `parley-bidding`.
3. **Core load instructions:** Discover add-on directories from `skills/*/SKILL.md` and exclude `parley-deck`. Require each backticked add-on name on its own line under `## Companion Add-Ons (on demand)` in `skills/parley-deck/SKILL.md`.
4. **F1 and F2 guards:** In `skills/parley-bidding/SKILL.md` frontmatter `description`, require `Use when an agent needs to discover or qualify` and reject `Codex`. Reject a top-level `version:` key in `skills/parley-worktrees/SKILL.md` frontmatter. Scope F2 to `parley-worktrees` only so no unratified policy binds future skills.

### 9. Release version, manifests, and release notes

Bump `parley-deck-skill` to `2.22.0` in `package.json`, `package-lock.json` (root and `packages[""]`), and `skills/parley-deck/references/compatibility.json` (`skillVersion`).
Keep `recommendedCli` at `>=1.57.0`.
Update `CHANGELOG.md` and `README.md` (`Output text` version header and summary) for `2.22.0` in ASD-STE100.
Regenerate all six `parley-addon.json` files with `npm run manifest:addons` and verify with `npm run manifest:check`.

## Purpose / user-visible outcome

Every packaged Parley skill shares one clear English writing rule based on ASD-STE100 Issue 9.
That rule applies inside and outside a Parley idea.
Domain interface copy and buyer-facing bid text stay exempt, so product voice and formal tender answers stay intact.
Every add-on that records evidence or verdicts links to live `COOPERATION.md` §15 without a change to PDS tiers or proof levels.
Core `parley-deck/SKILL.md` tells facilitators when to load each companion add-on within its 20,000-byte limit.
Release `2.22.0` resolves all seven audit findings and the worktree-refusal gap across all channels and local runtimes.

## Context & orientation

### Worktrees and base commits

- Deck worktree: `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100` on branch `addons-ste100` (origin/main `bef2f57`; consensus base commit `4ae735f86593c162b18ba80211f5d96fec29b5dd`).
- Skill worktree: `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill` on branch `addons-ste100` (origin/main `47f021549cc0f9ccbda0a9918c574361b3376d8a`, version `2.21.0`).
- Idea directory: `parley-deck/ideas/addon-skills-ste100-alignment/` inside the deck worktree.
- Do not touch any worktree or branch of the open `ponytail-protocol` idea.

### Phase roles

- `codex-1`: Phase 5 implementer in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill`. Writes the edits, four tests, `IMPLEMENTATION.md`, and 11 rule maps under `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/`. Does not review its own work.
- `hermes-1`: Phase 6 independent reviewer. Verifies every rule map against `git diff` and checks STE quality and protected invariants. Runs independent checks and verifies release channels as a non-owner.
- `claude-1`: Facilitator (pure organizer). Sets `status: final` in `00-prompt.md`, records commits, and manages handoffs. Runs the GitHub release, Homebrew tap update, WinGet PR, and local install. Reviews nothing and holds no participant vote.
- Owner: Runs the attended npm publication step with OTP.

### Baseline SHA-256 hashes (must stay unchanged)

```text
20745260c7c1afb05e6b20c90ee41f598ae029fd032db861d21acfc3fda4383c  skills/parley-design/references/PDS.md
b49ff596451f68746460316abe00da390d4ef7ab680c941f82eaf286b2718574  skills/parley-design/references/RULES.md
e09db667517dddfbe747509507c22f4b4117cba2358cf185c523829966cb01ce  skills/parley-design/references/WEB-ANNEX.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  skills/parley-deck/references/COOPERATION.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  ../addons-ste100/parley-deck/COOPERATION.md
a89e3c55fcd4754892868fa67cb44ba145200eba2dd1bfd2222186b53d7a3fd4  ../addons-ste100/internal/protocol/defaults/COOPERATION.md
```

### Key out-of-scope boundaries

- No changes to `COOPERATION.md` (all three copies stay byte-identical), no CLI release, and no global core release.
- No edits to `PDS.md`, `RULES.md`, `WEB-ANNEX.md`, core references, or bidding CSV templates.
- No Ponytail rules, no antislop rules, no prose linter gate, no dictionary checker, and no tracker connector.

## Observable acceptance criteria

Run commands in `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill` unless a row specifies another location.
Run one heavy job at a time.
Check `uptime`, `memory_pressure`, and `sysctl vm.swapusage` before heavy runs.
Cap test workers at four, including child suites that `test/design-addons.test.js` spawns.

### Source criteria (AC-1 to AC-9, Phase 5 and Phase 6)

| ID | Observable result | Verification command |
| --- | --- | --- |
| AC-1 | Each protocol copy matches its baseline SHA-256 above (`92aa8448...` for skill reference and live deck; `a89e3c55...` for CLI defaults). `recommendedCli` is `>=1.57.0`. | `shasum -a 256 skills/parley-deck/references/COOPERATION.md ../addons-ste100/{parley-deck,internal/protocol/defaults}/COOPERATION.md && node -e 'const a=require("node:assert/strict"),c=require("./skills/parley-deck/references/compatibility.json"); a.equal(c.recommendedCli,">=1.57.0")'` |
| AC-2 | `PDS.md`, `RULES.md`, and `WEB-ANNEX.md` match their baseline SHA-256 hashes above. `registry-digest` stays `b49ff596451f`. | `shasum -a 256 skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md` |
| AC-3 | All five add-ons pass the writing-rule test (heading, Issue 9, standalone scope, Appendix B, `ste_output: false`, both summary paths, sibling resolution, domain exemptions). | `node --test --test-concurrency=1 test/ste100.test.js` |
| AC-4 | All five add-ons pass the §15 test (`COOPERATION.md`, `§15`, `PRIMARY`, `non-owner`, PDS tiers in design, P0 to P3 and frozen raw SHA-256 manifest in bidding) without redefining tiers or proof levels. | `node --test --test-concurrency=1 test/ste100.test.js` |
| AC-5 | Core `parley-deck/SKILL.md` names all five add-ons and stays `<= 20,000` B (projected 19,966 B). `parley-design/SKILL.md` stays `<= 6,695` B and the four design files stay `<= 65,536` B. | `wc -c skills/parley-{deck,design}/SKILL.md skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md && node --test --test-concurrency=1 test/lean-organizer.test.js test/design-addons.test.js` |
| AC-6 | Findings F1 to F7 and the worktree observation are fixed. Strict directory validation passes all three tracker templates with exit 0. | `node --test --test-concurrency=1 test/ste100.test.js && node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates` |
| AC-7 | Advisory `ste-measure.py` on all 10 rewritten files targets zero non-exempt sentences above 25 words and zero paragraphs above six sentences; every residual is logged with location and reason. Reviewer checks procedural 20-word limits, tables, template comments, and edited core spans manually. | `python3 ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md` |
| AC-8 | All 11 rule maps exist under `rule-maps/`, link from `IMPLEMENTATION.md`, and pass independent review by `hermes-1` against `git diff` with zero undocumented deletions or added restrictions. | `git diff --word-diff=plain 47f0215 -- 'skills/*/SKILL.md' 'skills/parley-tracker/templates/*.md' 'skills/parley-bidding/assets/templates/*.md'` with all 11 rule maps open |
| AC-9 | `package.json`, `package-lock.json`, and `compatibility.json` report `2.22.0` (`recommendedCli` `>=1.57.0`). All six regenerated `parley-addon.json` manifests verify. The full package suite (Node tests, Python suite, and manifest check) exits 0 under bounded outer and nested test concurrency (`<= 4` workers). | `node -e 'const a=require("node:assert/strict"),p=require("./package.json"),l=require("./package-lock.json"),c=require("./skills/parley-deck/references/compatibility.json"); for(const v of [p.version,l.version,l.packages[""].version,c.skillVersion]) a.equal(v,"2.22.0"); a.equal(c.recommendedCli,">=1.57.0")' && npm run manifest:check && node --test --test-concurrency=2 && npm run test:python && npm run manifest:check` |

Note on AC-9 concurrency: `package.json`'s `npm test` runs bare `node --test`.
Inside that run, `test/design-addons.test.js` also spawns nested `node --test` suites via `/bin/sh` (`skills/parley-design-check/test/*.test.js` and `skills/parley-tracker/bin/*.test.js`).
Keep outer concurrency at `--test-concurrency=1` or `2`.
Run `test/design-addons.test.js` sequentially or in a bounded runner so outer plus nested workers stay at or below four.
Before release, verify that all three legs of `npm test` (`node --test`, `npm run test:python`, `npm run manifest:check`) exit 0.

### Release and local installation criteria (AC-10a to AC-10e, post-review release phase)

Release roles follow the owner's standing release rule and phase split.
`claude-1` executes the GitHub release, Homebrew tap update, WinGet PR, and local installation.
The owner publishes npm with a one-time password.
An independent participant (`hermes-1`) verifies every channel as a non-owner.

| ID | Channel and actor | Observable result for `2.22.0` | Verification command |
| --- | --- | --- | --- |
| AC-10a | GitHub (`claude-1` publishes; `hermes-1` verifies) | Tag `v2.22.0` points to the reviewed commit (checked separately from `targetCommitish`). Release is not a draft. The `Release portable binaries` workflow run for `v2.22.0` succeeded. Both versioned Windows assets (`parley-deck-skill-v2.22.0-windows-x64.exe`, `parley-deck-skill-v2.22.0-windows-arm64.exe`) and their digests match that workflow output. | `gh api repos/feci/parley-deck-skill/git/ref/tags/v2.22.0 && gh release view v2.22.0 --repo feci/parley-deck-skill --json tagName,targetCommitish,isDraft,assets && gh run list --repo feci/parley-deck-skill --workflow release-portable.yml --limit 5 --json databaseId,headSha,status,conclusion,event,displayTitle` |
| AC-10b | npm (owner publishes with OTP; `hermes-1` verifies) | npm serves `2.22.0` with `dist.integrity` matching the reviewed tarball. | `npm view parley-deck-skill@2.22.0 version dist.integrity --json` |
| AC-10c | Homebrew (`claude-1` updates tap; `hermes-1` verifies) | Stable formula names `2.22.0`. Tag archive URL and SHA-256 match the independently computed GitHub tag archive hash. | `gh api -H 'Accept: application/vnd.github.raw+json' repos/feci/homebrew-parley/contents/Formula/parley-deck-skill.rb` |
| AC-10d | WinGet (`claude-1` opens upstream PR; `hermes-1` verifies) | Both installer hashes match the final GitHub assets (`parley-deck-skill-v2.22.0-windows-x64.exe` and `parley-deck-skill-v2.22.0-windows-arm64.exe`). Record an open upstream PR as pending publication until the catalog serves `2.22.0`. | `winget show --id Feci.ParleyDeckSkill --exact --version 2.22.0 --source winget` (and PR manifest hash check while open) |
| AC-10e | Local runtimes (`claude-1` runs `install --target all`; `hermes-1` verifies) | Every detected runtime (baseline inventory: `codex`, `claude`, `agy`, `gemini`, `hermes`, `kimi`, `droid`, `vibe`, `zcode`; log any new or missing target) has all six `valid` skills at `2.22.0`. | `parley-deck-skill status --target all --json && parley-deck-skill doctor --target all --json` |

Note on AC-10a tag resolution: `gh release view --json targetCommitish` returns a branch or ref name (`main`), not the resolved commit SHA.
Check `git/ref/tags/v2.22.0` directly.
If it returns an annotated tag (`object.type == "tag"`), dereference it with `gh api repos/feci/parley-deck-skill/git/tags/<sha>`.
Confirm that the commit SHA matches both the reviewed commit and the successful `release-portable.yml` run's `headSha`.

## Idempotence & recovery

### State that matters

- Deck worktree: `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100` on branch `addons-ste100`. Holds canonical deliberation files (`00-prompt.md`, `round-01/`, `round-02/`, `consensus.md`, `FINAL.md`), `IMPLEMENTATION.md`, `rule-maps/*.md`, and `review/`.
- Skill worktree: `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill` on branch `addons-ste100` from `47f0215`. Holds all skill edits, test edits, version bumps, and regenerated `parley-addon.json` manifests.
- Frozen baselines: the six SHA-256 hashes under `## Context & orientation` (`PDS.md`, `RULES.md`, `WEB-ANNEX.md`, and all three `COOPERATION.md` copies).
- External release state (after source review passes): git tag `v2.22.0` and the GitHub release on `feci/parley-deck-skill`. It also includes npm `parley-deck-skill@2.22.0`, `feci/homebrew-parley` `Formula/parley-deck-skill.rb`, the upstream WinGet PR, and local runtime skill trees.
- Machine load state: run one heavy job at a time and cap test workers at four. If load exceeds 18, memory pressure is high, or swap exceeds 8 GB, wait or reduce concurrency.

### Safe to rerun

- Read-only repo and protocol checks: `shasum`, `wc -c`, `git diff`, `git status`, `parley status`, `parley consensus status`, and `parley protocol packet`.
- Read-only skill and channel checks: `ste-measure.py`, `validate.js --strict`, `npm run manifest:check`, `npm pack --dry-run`, `gh release view`, `gh run list`, `gh api`, `npm view`, `parley-deck-skill status`, and `parley-deck-skill doctor`.
- Bounded test runs: `node --test --test-concurrency=1` (or `2`) and `npm run test:python`. Confirm no stray `__pycache__` or `.pyc` files remain under `skills/parley-bidding/`.
- Manifest regeneration: `npm run manifest:addons` is deterministic and safe to rerun after any skill edit.
- Source edits in Phase 5 or Phase 8: safe to amend before merge or tag. Keep byte budgets and rule maps in sync, and never modify peer artifacts.
- Local runtime install: `parley-deck-skill install --target all` is safe to rerun one at a time. Never run two installer processes together; wait for one to finish first.

### Resume rules

- On resume in Phase 5, check `git status` and `git diff 47f0215` in `../addons-ste100-skill`, read `IMPLEMENTATION.md`, and inspect `rule-maps/*.md` first. Do not overwrite verified work without cause.
- Never edit another agent's canonical artifact or signoff block (`round-NN/`, `consensus.md`, `review/round-NN/`, `review/consensus.md`).
- Keep source verification (AC-1 through AC-9) separate from release verification (AC-10a through AC-10e). Do not tag or publish before Phase 6/7 review consensus passes cleanly.
- If tag `v2.22.0` or the GitHub release already exists, check its commit SHA and workflow run first. Never delete or replace a published tag or asset from another attempt without explicit owner approval.
- If a Homebrew update or WinGet PR already exists for `2.22.0`, check its commit SHA and asset hashes first. Do not open a duplicate PR.

### Human gates (attended owner steps)

- **npm publication (`AC-10b`):** Publication of `parley-deck-skill@2.22.0` to npm requires a human one-time password (OTP). Never run unattended `npm publish` or ask for OTP codes in chat. Deliver the verified tarball hash and exact owner command.
- **Scope, budget, or release conflict:** Stop and escalate to the owner via `parley-deck/inbox/` if any blocker occurs. Examples: `skills/parley-design/SKILL.md` exceeds `6,695` bytes, a frozen hash drifts, tag `v2.22.0` conflicts, or fix-up reaches five cycles.
- **No core or CLI release:** Do not run `parley protocol publish` or cut a CLI release under this idea.
- **Pre-authorized facilitator release steps:** After Phase 6/7 review passes with no open owner question, the standing release rule applies. `claude-1` may merge, publish GitHub release `v2.22.0`, update `feci/homebrew-parley`, open the WinGet PR, and install locally. `hermes-1` then verifies every channel independently.

## Known risks / de-risking

- **Tight design byte margin (`6,695` B ceiling).** The 1,242 bytes of new text require at least 1,066 bytes of compaction in `skills/parley-design/SKILL.md`. Both `hermes-1` (6,681 B prototype) and `codex-1` (in-memory draft) showed that the file fits. Write the rule map first, keep all invariants and WCAG numbers, and verify with `wc -c` and `test/design-addons.test.js`.
- **Silent rule loss under rewrite.** The rewrite of 49 long sentences in `parley-design-check/SKILL.md` and nine other files can drop a condition or limit. Mitigate with all 11 clause-level rule maps, exact `git diff --word-diff=plain` review by `hermes-1`, and zero undocumented deletions.
- **Published-command scanner regressions.** `test/design-addons.test.js` parses every markdown file under `skills/`. It fails if a `node --test` or `python3 scripts/*.py` command enters prose or loses code-node provenance. Keep every published command inside a clean code span or fenced block. Never combine those command binaries and flags in prose.
- **Nested test concurrency on the shared host.** Bare `npm test` plus nested `node --test` invocations inside `test/design-addons.test.js` can exceed four workers. Check host load first. Run outer and nested test suites with at most four total workers.
- **Standalone add-on installs without sibling core.** An add-on without `../parley-deck/references/STE100.md` falls back to `skills/parley-deck/references/STE100.md` from the same package version. Custom installs that strip both paths lack a local summary file. Standard packaged installs pass the sibling resolution test.
- **Full ASD-STE100 dictionary conformance.** Neither participant checked rewritten text against the copyrighted ASD-STE100 Issue 9 dictionary. Conformance claims stay limited to Appendix B working rules, advisory `ste-measure.py` output, and manual review.
- **Correlated agreement (§15.6(b)).** `codex-1` (`codex/gpt-6.2-astra`) and `hermes-1` (`openrouter/google/gemini-4-neon`) reached unanimity in sequence. Unanimity is a shared prior, not independent proof. Phase 6 review must test the actual diff against every falsifier above rather than rely on prior agreement.
- **External WinGet review timing and untouched prose.** External maintainers control WinGet PR merge timing, so AC-10d tracks verified manifest hashes and PR state until catalog publication. Unedited core sections outside `## File Ownership Model`, frozen design references, and bidding `references/*.md` remain intentionally out of scope.

## References

- Prompt: ./00-prompt.md
- Consensus: ./consensus.md
- Rounds: ./round-01/ (`codex-1.md`, `hermes-1.md`), ./round-02/ (`codex-1.md`, `hermes-1.md`)
- Audit and baselines: ./source-context/audit-2026-12-11.md, ./source-context/ste-baseline-47f0215.txt, ./source-context/ste-measure.py
- Organizer notes: ./organizer-notes.md
- Rule maps (Phase 5 deliverable): ./rule-maps/
