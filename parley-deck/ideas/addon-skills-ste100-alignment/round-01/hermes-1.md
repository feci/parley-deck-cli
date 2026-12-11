---
agent: hermes-1
idea: addon-skills-ste100-alignment
round: 1
date: 2026-12-11
---

## Protocol context

- `context_mode`: `full`
- `source_sha256`: `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`
- `packet_sha256`: `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`
- `fallback_reason`: empty

## Summary

This proposal aligns all five add-ons and the core `parley-deck/SKILL.md` with ASD-STE100 Issue 9, section 15, and findings F1 to F7. Each add-on gets one uniform STE100 section. That section applies inside and outside a Parley idea, links to the working summary, and defines domain exemptions. All in-scope files and templates receive an STE rewrite under a clause-level rule map with zero rule loss and zero budget increase.

Verified audit facts at HEAD (`PRIMARY`, skill worktree `47f021549cc0f9ccbda0a9918c574361b3376d8a`, deck worktree `91e2f2d04331d19c1192fd7fe7f543153c1d9186`):

- All four byte-identical SHA-256 hashes match `source-context/audit-2026-12-11.md` lines 107 to 110. Command: `shasum -a 256` on `PDS.md`, `RULES.md`, `WEB-ANNEX.md`, and both copies of `COOPERATION.md`.
- All nine file byte counts match lines 94 to 102 (`wc -c`). `parley-deck/SKILL.md` is 19,983 B, `parley-design/SKILL.md` is 6,519 B, and the four-file design total is 65,360 B of 65,536 B.
- `parley-deck-skill status --target all --json` reports nine runtimes. Each runtime (`codex`, `claude`, `agy`, `gemini`, `hermes`, `kimi`, `droid`, `vibe`, `zcode`) has six skills at `2.21.0` with state `valid`.
- `/usr/bin/grep -rIn -i -E 'STE100|STE-100|Simplified Technical English|Appendix B' skills/parley-*` matches only inside `skills/parley-deck/`. All five add-ons have zero matches.
- `ste-measure.py` reproduces every baseline sentence count in `source-context/ste-baseline-47f0215.txt`.
- `/usr/bin/grep -c -i -E 'worktree|tracker' skills/parley-deck/references/COOPERATION.md` returns `0`.
- `skills/parley-tracker/bin/` ships only `claim.js`, `claim.test.js`, `validate.js`, and `validate.test.js`.
- All three tracker templates pass `node skills/parley-tracker/bin/validate.js` with exit 0.

## Proposed approach

### 1. STE100 rule for the add-ons

#### Location in each add-on

Place one `## Writing standard (ASD-STE100)` section near the top of each add-on `SKILL.md`, right after its intro or core-rule section:

- `skills/parley-design/SKILL.md`: after the two intro paragraphs, before `## When to use this skill`.
- `skills/parley-design-check/SKILL.md`: after the intro, before `## When to use it`.
- `skills/parley-tracker/SKILL.md`: after `## Core Rule`, before `## When to use this skill`.
- `skills/parley-worktrees/SKILL.md`: after the intro paragraphs, before `## When to use this skill (trigger)`.
- `skills/parley-bidding/SKILL.md`: after `## Core rule`, before `## Start every engagement`.

#### Working-summary reference and standalone use

An add-on can run inside a Parley idea or standalone. Examples are the `parley-design` fast path, `parley-tracker` backlogs, `parley-worktrees`, and pre-challenge `parley-bidding`. The installer places `parley-deck` and every add-on as sibling directories in every target (`PRIMARY`: `lib/installer.js:18-90`). Thus `../parley-deck/references/STE100.md` resolves beside each installed add-on.

Therefore, each add-on rule must meet four requirements:

1. Bind new English output inside and outside a Parley idea.
2. Refer to both `COOPERATION.md` Appendix B (when a deck exists) and `../parley-deck/references/STE100.md` (when standalone). Do not copy `STE100.md` into add-ons, because `test/design-addons.test.js:30-50` fixes `parley-design` at four files and copies drift.
3. Preserve the Appendix B `ste_output: false` exception and any documented working-language override. Outside a Parley idea, an explicit written user instruction overrides STE for that task.
4. Keep non-English chat with the owner outside the English file rule.

#### Exact rule text and domain exemptions

Use one uniform base text across the add-ons. Add one domain exemption sentence where product or syntax text needs it.

Base text for `parley-design-check` and `parley-worktrees` (no extra domain exemption beyond Appendix B):

```markdown
## Writing standard (ASD-STE100)

Write new English output in ASD-STE100 Issue 9. Read the working summary in `COOPERATION.md` Appendix B or in `../parley-deck/references/STE100.md`. This rule applies inside and outside a Parley idea.

Keep Appendix B exemptions exact. Preserve verbatim quotations, code, commands, paths, identifiers, URLs, logs, schema keys, and frontmatter. Preserve required headings, verdict tokens, and tool output. Apply STE to all surrounding text. Respect a documented working-language override or an explicit `ste_output: false` exception. Non-English owner chat stays outside this rule.
```

Exact text for `parley-design` (compact form for the 176-byte budget, with the interface-copy exemption):

```markdown
## Writing standard (ASD-STE100)

Write new English design prose, critiques, verdicts, and findings in ASD-STE100 Issue 9. Read `COOPERATION.md` Appendix B or `../parley-deck/references/STE100.md`. This rule applies inside a Parley idea and on the standalone fast path.

Keep Appendix B exemptions exact. Product interface copy, brand names, and UI microcopy that a design specifies are also exempt. Apply STE to surrounding rationale and reports. Respect a documented working-language override or an explicit `ste_output: false` exception.
```

Decision on `parley-design` interface copy: **Exempt**. UI labels, headings, and error strings serve brand voice and localization. If STE applies to product strings, it harms product voice. All design rationale, critiques, waiver reasons, and audit findings stay in STE.

Exact text for `parley-tracker` (base text plus ticket-syntax exemption):

```markdown
## Writing standard (ASD-STE100)

Write new English ticket prose in ASD-STE100 Issue 9. Read `COOPERATION.md` Appendix B or `../parley-deck/references/STE100.md`. This rule applies inside and outside a Parley idea.

Keep Appendix B exemptions exact. Ticket syntax is also exempt: frontmatter, IDs (`E-001`, `AC-1`), audience and `[NFR]` tags, and required headings. Keep `n/a (reason)` waivers, Gherkin keywords (`Given`, `When`, `Then`), and `Verify:` commands exact. Apply STE to prose inside `At a glance`, `[B]`, `[T]`, `[A]`, Gherkin clauses, `Non-goals`, and `Open questions`. Respect a documented working-language override or an explicit `ste_output: false` exception.
```

Decision on `parley-tracker` ticket syntax: **Exempt for syntax tokens; STE for prose payloads**. `validate.js` parses exact headings, YAML keys, `AC-N` IDs, audience tags, `[NFR]`, `Do not`, `Given`/`When`/`Then`, `Verify:`, and `n/a (reason)` (`PRIMARY`: `skills/parley-tracker/bin/validate.js:80-87,318-382,572-645`). Keep those tokens exact. Write the English clauses inside each section and Gherkin sentence in STE.

Exact text for `parley-bidding` (base text plus tender-language exemption):

```markdown
## Writing standard (ASD-STE100)

Write new English notes, qualification briefs, internal reviews, and reports in ASD-STE100 Issue 9. Read `COOPERATION.md` Appendix B or `../parley-deck/references/STE100.md`. This rule applies inside and outside a Parley idea.

Keep Appendix B exemptions exact. Buyer-facing bid text in the tender language, statutory forms, verbatim tender quotes, legal clauses, and portal text are also exempt. Apply STE to surrounding English analysis, risk notes, and Parley artifacts. Respect a documented working-language override or an explicit `ste_output: false` exception. Non-English owner chat stays outside this rule.
```

Decision on `parley-bidding` buyer-facing text: **Exempt**. Tender responses must match the buyer's language, statutory terms, and official forms. If STE applies to German or legal bid text, it risks formal exclusion. Internal English analysis, qualification briefs, and Parley artifacts stay in STE.

### 2. Rewrite method, rule map, byte plans, and pinned strings

#### Rewrite method without rule loss

For each file in scope, run five steps:

1. **Extract a baseline rule inventory** before any edit. List every normative rule, condition, number, command, warning, exemption, and edge case with line numbers.
2. **Freeze exempt spans.** List every test-pinned string, command, heading, frontmatter key, schema token, and path.
3. **Rewrite section by section in STE.** Keep procedural sentences at 20 words or less and descriptive sentences at 25 words or less. Limit paragraphs to six sentences. Use active voice where the actor is known, and avoid `-ing` verb forms.
4. **Complete the rule map.** Record the new line range and status for each old rule ID. Confirm zero unmapped old rules. Tag every intentional change (only F1 to F7) with its finding ID.
5. **Run checks.** Run `ste-measure.py`, check byte budgets, and run `npm test`. Target zero non-exempt sentences over 25 words and zero paragraphs over six sentences. Record any residual with its reason.

#### Rule-map format

Store rule maps under `parley-deck/ideas/addon-skills-ste100-alignment/rule-maps/<file-slug>.md` and link them from `IMPLEMENTATION.md`. Keep rule maps out of `skills/` so add-on payloads and budgets stay clean.

Use this exact table shape:

```markdown
# Rule map: <relative path in skill repo>

Base commit: `47f021549cc0f9ccbda0a9918c574361b3376d8a`

| Rule ID | Old lines | Rule summary (obligation, threshold, command, or warning) | New lines | Status | Notes |
|---|---|---|---|---|---|
| R-01 | L8-11 | Opt-in markdown-only add-on; no runtime, network, or framework | L8-10 | preserved | — |
| R-02 | L12 | Frontmatter `version: 0.1.0` | — | fixed-F2 | Removed per F2 |
```

Allowed `Status` values: `preserved`, `split`, `merged-unchanged`, `fixed-F1` to `fixed-F7`, `added-STE`, `added-S15`, and `added-core-addons`. The reviewer (`hermes-1`) verifies every row against `git diff` and confirms zero undocumented deletions.

#### Byte plan for `skills/parley-design/SKILL.md` (max +176 bytes)

Current sizes (`PRIMARY`, `wc -c` at `47f0215`):

- `SKILL.md`: 6,519 B (per-file threshold 7,168 B).
- `references/PDS.md`: 25,594 B (frozen, byte-identical).
- `references/RULES.md`: 23,225 B (frozen, byte-identical).
- `references/WEB-ANNEX.md`: 10,022 B (frozen, byte-identical).
- Current total: 65,360 B. Binding ceiling: 65,536 B (`test/design-addons.test.js:28`). Maximum net growth for `SKILL.md`: **+176 bytes** (cap 6,695 B).

New additions in `SKILL.md`:

- `## Writing standard (ASD-STE100)`: ~405 B.
- `## Verification integrity (§15)`: ~425 B.
- Gross addition: ~830 B.

Existing prose compaction must save at least **655 B** (target **750 B** for ~100 B of slack). A Python prototype (`PRIMARY`, run on `skills/parley-design/SKILL.md`) proved this budget. The STE rewrite of existing sections saved ~790 B with zero rule loss. The prototype measured 6,557 B (+38 B net; 65,398 B total; 138 B slack).

Savings targets inside `parley-design/SKILL.md`:

- Intro (L8-16): tighten verbose phrasing (~75 B saved).
- `## When to use this skill` and `## When NOT to use this skill` (L18-45): remove repeated clauses (~190 B saved).
- `## Invariants` (L46-74): convert long blocks into short STE sentences (~310 B saved). Keep all five invariants, WCAG numbers, effect limits, precedence chain, and Named Rules syntax.
- `## Dispatcher` prose and `## Enforcement` (L75-106): tighten prose around the unchanged read-set table (~175 B saved).
- Keep frontmatter `description` verbatim to protect trigger words.

#### Byte plan for core `skills/parley-deck/SKILL.md` (budget 20,000 bytes)

Current size: 19,983 B (`PRIMARY`, `wc -c` at `47f0215`). Remaining slack: 17 B (`test/lean-organizer.test.js:19`).

New addition: `## Companion Add-Ons (on demand)` (~637 B, exact text in Section 5).

Required compaction: at least **620 B**. Target **1,000+ B** to stay well under 20,000 B and reduce long sentences in edited sections.

Exact compaction targets (every `RELOCATION` heading stays exact; `description` and `Core Rule` stay verbatim):

1. `## Startup Flow` (L64-108, 4,138 B): tighten verbose sentences and merge the three transport bullets into one line. Keep all 10 steps and every command (~850 to 944 B saved in prototype).
2. `## File Ownership Model` (L195-208, 1,388 B): tighten the text and keep every ownership rule and helper limit (~280 to 305 B saved).
3. `## Escalation To User` (L209-235, 1,179 B): place the inbox path inline without a 3-line fence, and tighten the final lines. That saves ~200 to 220 B.
4. `## Automation Mode` (L58-63, 471 B): tighten the text (~110 to 129 B saved).
5. `## References (on demand)` (L258-271, 961 B): tighten descriptions and keep every `references/<file>` link exact (~150 to 183 B saved).

Total prototype savings across these five sections: 1,781 B (`PRIMARY`). After the 637 B add-on section is added, the file lands near 18,840 B (over 1,100 B of slack) with zero rule loss. Leave `description`, `## Core Rule`, `## Required Protocol Context`, `## Driver-First Operation`, and `## Automatic exclusion notices` untouched unless needed.

#### Test-pinned strings and constraints

Verified across all test suites in `test/`, `skills/parley-bidding/scripts/tests/`, `skills/parley-tracker/bin/`, and `skills/parley-design-check/test/` (`PRIMARY`):

1. `test/lean-organizer.test.js`:
   - `skills/parley-deck/SKILL.md` size `<= 20000` bytes (L19, L81-84).
   - Exact verbatim frontmatter `description:` line in `skills/parley-deck/SKILL.md` (L86-93).
   - Exact heading `## Core Rule` and `Act as the facilitator agent. Every participant writes its own protocol artifact` (L95-98).
   - Six driver commands present: `parley run`, `parley continue`, `parley wait`, `parley status`, `parley consensus`, `parley preflight` (L100-104).
   - Every file under `skills/parley-deck/references/` linked as `references/<name>` (L106-110). Currently 8 files: `ARTIFACT_TEMPLATES.md`, `COOPERATION.md`, `EXHAUSTION_AND_HANDOVER.md`, `HEADLESS_LAUNCH.md`, `ROSTER_AND_PROTOCOL.md`, `STE100.md`, `WORKED_EXAMPLES.md`, `compatibility.json`.
   - Core `## ` headings outside fences must keep all 9 `RELOCATION` core headings plus `^## Driver-First Operation` (L23-53, L112-137). Required headings: `Core Rule`, `Non-Solo Requirement`, `Required Protocol Context`, `Automation Mode`, `Startup Flow`, `File Ownership Model`, `Escalation To User`, `Quality Gates`. No relocated heading may reappear in core.
   - Required strings in `Driver-First Operation`: `pure organizer`, `parley organizer brief --idea <slug>`, and `/raw artifact/i` (L133-136).
2. `test/ste100.test.js`:
   - `skills/parley-deck/SKILL.md` must include `references/STE100.md` (L54).
   - `skills/parley-deck/references/STE100.md` and `COOPERATION.md` Appendix B stay untouched and identical (L15-37).
3. `test/design-addons.test.js`:
   - `skills/parley-design/` has exactly four doctrine files plus `parley-addon.json` (L30-50).
   - Byte limits: `SKILL.md <= 7168`, `PDS.md <= 25600`, `RULES.md <= 24576`, `WEB-ANNEX.md <= 11264`, total `<= 65536` (L22-28, L52-65).
   - No placeholder regex in `parley-design` or `parley-design-check`: `/<TODO>/i`, `/\bTBD\b/`, `/\bFIXME\b/`, `/XXX+/`, `/lorem ipsum/i`, `/goes here/i` (L67-88).
   - `PDS.md` `registry-digest` matches the first 12 hex characters of `RULES.md` SHA-256 (L120-138).
   - Every `(core|web):[a-z0-9][a-z0-9-]*` rule ID cited in `parley-design` must exist in `RULES.md` (L140-159).
   - No `addons/` substring anywhere under `skills/` (L183-209).
   - Published Node test commands in `skills/**/*.md` must sit inside one clean code node (L256-1057). Each must match `SUPPORTED_COMMAND`, run cleanly, and pass more than zero tests. Never mention that binary and flag together in prose.
   - Published Python script commands in `skills/**/*.md` must sit inside a code node and match `PUBLISHED_PYTHON` (L1074-1175). Each named script must exist and compile cleanly. At least five commands must remain published (L1095).
4. `test/bidding-addon.test.js`:
   - No string `software-bidding` anywhere under `skills/parley-bidding/` (L200-216).
   - Exact verbatim E3b consent paragraph in `skills/parley-bidding/SKILL.md` and `references/parley-integration.md` (L218-229). Keep this exact single-line paragraph byte-identical:
     `"Parley Deck's generic external-backend disclosure default never satisfies E3b. Before any tender-derived brief, excerpt, file or data class is sent, obtain tender-scoped E3b approval for the exact roster, providers, packet/allowlist, redactions and restrictions. No Parley consensus, signoff or default approval satisfies E3b, E5, E6, E7 or E8."`
5. `skills/parley-bidding/scripts/tests/test_skill_structure.py`:
   - `skills/parley-bidding/SKILL.md` has 500 lines at most (L14).
   - Must not contain `[TODO:` (L15).
   - Must match `(?m)^name: parley-bidding$` (L16).
   - Must contain `"Never use it as authorization"` (L17).
   - Must link every `references/*.md` as `references/<name>` (L19-22).
   - `assets/templates/*` must not contain `DTVP`, `ELViS`, `Cosinex` (case-insensitive), or `BYTE` (L33-53).
6. `skills/parley-tracker/bin/validate.test.js` and `claim.test.js`:
   - All three shipped templates (`epic.md`, `story.md`, `subtask.md`) must pass `validate.validateTicket()` and CLI exit 0 (L437-461).
   - `subtask.md` must keep `## [B] Business` as `n/a (reason)` (L640-645) and keep `## Acceptance criteria` (`claim.test.js:83`).
   - If a test re-injects a `<placeholder>` into `^title:.*$`, each template must fail validation (L433-454).
7. `scripts/build-addon-manifest.js --check`:
   - `compatibility.json` `skillVersion` must match `package.json` `version` (L89-97).
   - Every skill's `parley-addon.json` must match regenerated payload hashes (L151-175).

### 3. Findings F1 to F7

| Finding | Verdict | Action and evidence |
|---|---|---|
| F1 | Confirmed (`PRIMARY`, `skills/parley-bidding/SKILL.md:3`) | Change `"Use when Codex needs to discover or qualify"` to `"Use when an agent needs to discover or qualify"`. Keep all other trigger phrases and `"Never use it as authorization"` exact. Leave `agents/openai.yaml` untouched (Codex UI metadata per `ROSTER_AND_PROTOCOL.md:10`). |
| F2 | Confirmed (`PRIMARY`, `skills/parley-worktrees/SKILL.md:12`; grep across `skills/*/SKILL.md` finds no other `version:` line) | Remove `version: 0.1.0` from `skills/parley-worktrees/SKILL.md`. `package.json` owns the sole package version (`test/bidding-addon.test.js:176-178`). |
| F3 | Confirmed (`PRIMARY`, `grep -c -i -E 'worktree\|tracker' skills/parley-deck/references/COOPERATION.md` = `0`; `parley-worktrees/SKILL.md:491-510`; `parley-tracker/SKILL.md:393-405`) | Do not edit `COOPERATION.md`. Rewrite both add-on sections to state true facts: `COOPERATION.md` currently holds no worktree or tracker seam note; this add-on holds all operational rules without changing `FINAL.md` or `IMPLEMENTATION.md` ownership; any future core seam needs a section 7 idea. Add `## Companion Add-Ons (on demand)` to `parley-deck/SKILL.md`. |
| F4 | Confirmed (`PRIMARY`, `skills/parley-worktrees/SKILL.md:36` cites `"English-only rule"`; `COOPERATION.md:828` states `"English only; ASD-STE100 by default."`) | Update `parley-worktrees/SKILL.md` line 36 to cite `"the English and ASD-STE100 rule (§6.6 and Appendix B)"` and add `## Writing standard (ASD-STE100)`. |
| F5 | Confirmed (`PRIMARY`, `skills/parley-tracker/SKILL.md:27-34,381-391`; `skills/parley-tracker/bin/` ships only `validate.js`, `claim.js`, and tests) | State explicitly in `## Core Rule` and `## Vendor-neutrality and the opt-in connector` that this package ships only `bin/validate.js` and `bin/claim.js`. State that one-way sync and `--pull` reconcile are contract rules for a separate connector not shipped here. |
| F6 | Confirmed (`PRIMARY`, `skills/parley-tracker/templates/story.md:4,21,31-33`; same `·` pattern in `epic.md:30-32` and `subtask.md:31-33`) | Change `story.md` frontmatter `title` and H1 to an imperative title (`<= 80` chars): `"Claim a ticket with a readiness gate to prevent duplicate work"` (62 chars). Keep the user-story line in `## [B] Business`. Split `## At a glance` in all three templates into three short STE sentences (outcome, scope, done-when). Confirm `validate.js` exits 0. |
| F7 | Confirmed (`PRIMARY`, grep for `§15\|15\.\|verification integrity` across all five add-ons returns 0 matches) | Add explicit §15 links and provenance mappings in `parley-design`, `parley-design-check`, `parley-tracker`, `parley-bidding`, and a short note in `parley-worktrees`. Exact text and locations are in Section 4. |

Disposition of the two non-finding audit observations (`source-context/audit-2026-12-11.md:70-77`):

1. `PDS.md` agent IDs: **Reject** any change. `PDS.md` is frozen and byte-identical.
2. CLI refusal `historical worktree is unavailable` (`PRIMARY`, `internal/budget/binding.go:194,204` in the deck worktree): **Adopt** as one sentence in `parley-worktrees/SKILL.md` section 8 (`Stale worktree after a manual rm -rf`). It names a real CLI failure when a worktree directory disappears without `git worktree prune`.

### 4. Link to §15 (verification integrity)

`PDS.md` stays byte-identical. Do not change tier or level definitions. Place the §15 link in the add-on `SKILL.md` files that record evidence or verdicts.

#### `skills/parley-design/SKILL.md` — new section `## Verification integrity (§15)` (before `## Dispatcher — fixed read sets`)

```markdown
## Verification integrity (§15)

Relate PDS §6 tiers to `COOPERATION.md` §15 and do not change tier definitions. `T0 ARTIFACT`, `T1 SOURCE`, `T2 RENDERED`, and `T3 PIXEL` qualify as `PRIMARY` only with a stable locator or reproducible command and output. Unlocated claims or memory stay `RECALL` (`UNVERIFIED`). Evidence below a rule's minimum tier stays `UNJUDGEABLE` (PDS §6 rule 2). An author must not issue a verdict on its own work (§15.1; PDS §5 rule 2).
```

#### `skills/parley-design-check/SKILL.md` — new subsection `### Verification integrity (§15)` at the end of `## Capability, and what it will not pretend`

```markdown
### Verification integrity (§15)

Checker output at `T0 ARTIFACT` or `T1 SOURCE` supports `PRIMARY` under `COOPERATION.md` §15.2. Quote the exact command, inputs, and output (or report path and registry digest). Raw checker output without a truth status is evidence, not a verdict (§15.1). Never upgrade `UNJUDGEABLE` results to `CONFIRMED` or `PASS`. That covers missing contracts, unreadable stylesheets, and `T2 RENDERED` or `T3 PIXEL` rules. An author must not self-certify its own work; an independent verifier issues any verdict (§15.1).
```

#### `skills/parley-bidding/SKILL.md` — new subsection `### Verification integrity (§15)` at the end of `## Bind, stage, submit, and verify`

```markdown
### Verification integrity (§15)

In a Parley run, map P0 to P3 and bid claims to `COOPERATION.md` §15. Do not change P0 to P3 definitions:

- `P0 operator-attested`: human testimony. It supports `PRIMARY` only for the attestation locator, not independent technical submission proof.
- `P1 portal-visible`: `PRIMARY` for an observed screen with timestamp, binding, and quoted evidence. It proves visibility, not receipt.
- `P2 submission-confirmed`: `PRIMARY` for confirmed submission with an archived durable receipt locator and hash.
- `P3 content-verified`: `PRIMARY` for submitted content identity with quoted byte or checksum checks against the frozen SHA-256 manifest.

Model inference or memory stays `RECALL` (`UNVERIFIED`) and never closes a mandatory requirement. Never issue a self-verdict on your own bid claim or release check (§15.1). An independent participant must verify it.
```

#### `skills/parley-tracker/SKILL.md` — new subsection `### Verification integrity (§15)` under `## Definition of Done = AC-id checklist` (after `### The ## Definition of Done / Verification checklist`)

```markdown
### Verification integrity (§15)

In a Parley idea, a `Verify:` command plus commit SHA is raw evidence, not a verdict (`COOPERATION.md` §15.1). Quote the exact `Verify:` command, relevant output, and commit SHA to support `PRIMARY` (§15.2). A ticked box without quoted output is `RECALL` (`UNVERIFIED`). The implementer records evidence; a non-owner reviewer issues the verification verdict (§15.1).
```

#### `skills/parley-worktrees/SKILL.md` — short note in `## 5. Coordination manifest` (after `## Integration log`)

```markdown
An `## Integration log` entry records raw merge and check evidence (`COOPERATION.md` §15.1). Quote the command and output to support `PRIMARY` (§15.2). The implementer must not issue a final verdict on its own merge.
```

### 5. The core names the add-ons

Add `## Companion Add-Ons (on demand)` to `skills/parley-deck/SKILL.md` directly above `## References (on demand)`. `test/lean-organizer.test.js:112-130` verifies that core keeps its `RELOCATION` headings and excludes relocated ones. A new heading (`Companion Add-Ons (on demand)`) passes that test.

Exact text (637 bytes including leading blank lines):

```markdown
## Companion Add-Ons (on demand)

Load an add-on alongside `parley-deck` when its task applies:

- `parley-design` — create a visual system, change a ratified design rule, or audit an interface (`PDS/1.0`).
- `parley-design-check` — run mechanical `PDS/1.0` rule and conformance checks on files on disk.
- `parley-tracker` — author canonical tickets (`epic`, `story`, `subtask`) with gap-scan validation.
- `parley-worktrees` — isolate parallel sessions or Phase-5 implementers in worktrees with disjoint file sets.
- `parley-bidding` — run evidence-backed, human-controlled software procurement bidding and Parley challenge.
```

Compaction plan: apply the five-section STE compaction from Section 2 (`Startup Flow`, `File Ownership Model`, `Escalation To User`, `Automation Mode`, `References (on demand)`). That frees 1,590 to 1,781 bytes. The file stays roughly 1,000 bytes below the 20,000-byte ceiling with zero rule loss.

### 6. Acceptance criteria and tests

#### Observable acceptance criteria

| ID | Criterion | Verification command (run in skill worktree unless noted) |
|---|---|---|
| AC-1 | No protocol change: all `COOPERATION.md` copies match `92aa8448...` and `recommendedCli` stays `>=1.57.0`. | `shasum -a 256 ../addons-ste100/parley-deck/COOPERATION.md skills/parley-deck/references/COOPERATION.md && node -e "const c=require('./skills/parley-deck/references/compatibility.json'); if(c.recommendedCli!=='>=1.57.0') process.exit(1)"` |
| AC-2 | Frozen design registry files (`PDS.md`, `RULES.md`, `WEB-ANNEX.md`) stay byte-identical. | `shasum -a 256 skills/parley-design/references/PDS.md skills/parley-design/references/RULES.md skills/parley-design/references/WEB-ANNEX.md` |
| AC-3 | Every add-on `SKILL.md` contains `## Writing standard (ASD-STE100)`, points to `Appendix B` and `STE100.md`, states standalone use, and states domain exemptions. | `node --test test/ste100.test.js` |
| AC-4 | Every add-on that records evidence or verdicts links `§15` and maps its tiers, levels, or records (`T0` to `T3`, `P0` to `P3`, `Verify:`) without redefining them. | `node --test test/ste100.test.js` |
| AC-5 | Core `parley-deck/SKILL.md` names all five add-ons within `20,000` bytes; `parley-design` doctrine stays within `65,536` bytes. | `node --test test/lean-organizer.test.js test/design-addons.test.js` |
| AC-6 | Findings F1 to F7 are fixed and all three tracker templates pass validation. | `node --test test/ste100.test.js && node skills/parley-tracker/bin/validate.js skills/parley-tracker/templates/epic.md skills/parley-tracker/templates/story.md skills/parley-tracker/templates/subtask.md` |
| AC-7 | Advisory `ste-measure.py` on all 10 rewritten files reaches 0 non-exempt sentences over 25 words and 0 paragraphs over 6 sentences, or logs every residual with its reason. | `python3 ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md` |
| AC-8 | Complete rule maps exist for all rewritten files (including compacted core sections) and pass independent review against `git diff`. | Independent diff check by `hermes-1` against `git diff 47f0215..HEAD` |
| AC-9 | Full package suite passes, manifests are fresh, and version `2.22.0` matches across `package.json`, `compatibility.json`, and `parley-addon.json`. | `npm test` (single heavy job, at most 4 workers) |
| AC-10 | All release channels ship `2.22.0` and all local runtimes report `2.22.0` and `valid`. | `parley-deck-skill status --target all --json && parley-deck-skill doctor --target all --json` |

#### New tests to add in `test/ste100.test.js`

Add four narrow structural tests to `test/ste100.test.js` (no prose linter and no dictionary gate):

1. **Add-on STE100 coverage:** check all five add-ons (`parley-design`, `parley-design-check`, `parley-tracker`, `parley-worktrees`, `parley-bidding`). Assert each `SKILL.md` contains `ASD-STE100`, `Appendix B`, `STE100.md`, and `ste_output: false`. Also assert the domain exemption terms: interface copy in `parley-design`, `Verify:` and `Given` in `parley-tracker`, and tender language in `parley-bidding`.
2. **Add-on §15 coverage:** assert all five add-ons reference `§15` and `PRIMARY`. Assert `parley-design` names `T0 ARTIFACT` through `T3 PIXEL` and `parley-bidding` names `P0` through `P3`.
3. **Core names every shipped add-on:** derive add-ons dynamically from `skills/*/SKILL.md` excluding `parley-deck` (same pattern as `scripts/build-addon-manifest.js:49-61`). Assert `skills/parley-deck/SKILL.md` contains every add-on name.
4. **F1 and F2 guards:** assert `skills/parley-bidding/SKILL.md` frontmatter `description` does not contain `Codex`. Assert no `skills/*/SKILL.md` frontmatter contains a `version:` line.

## Existing alternatives

Per `COOPERATION.md` §15.6(a), this proposal builds two mechanisms by hand. It adds an explicit STE100 section to each add-on `SKILL.md`, and it adds structural tests in `test/ste100.test.js` plus manual rule maps.

| Mechanism | Existing toolchain or platform alternative checked | Locator | Disposition |
|---|---|---|---|
| Propagating STE100 to add-ons | Relying only on `skills/parley-deck/SKILL.md` and `COOPERATION.md` §6.6 | `skills/parley-deck/SKILL.md:14`, `COOPERATION.md:828-832` | Constraint-forced: add-ons run outside Parley ideas too, so core alone misses standalone runs. |
| Sharing the STE100 summary | Copying `STE100.md` into each add-on | `skills/parley-deck/references/STE100.md`, `test/design-addons.test.js:30-50` | Rejected: breaks `parley-design` four-file limit and creates six copies that drift. Linking `../parley-deck/references/STE100.md` and Appendix B avoids copies. |
| Measuring sentence limits | Building a new prose linter or dictionary gate | `source-context/ste-measure.py`, `00-prompt.md` Non-goals | Existing `ste-measure.py` stays advisory; a gating linter is an explicit non-goal. |
| Manifest and command verification | Hand-checking hashes and published commands | `scripts/build-addon-manifest.js`, `test/design-addons.test.js:980-1175`, `test/lean-organizer.test.js` | Reused directly; no duplicate validator code built. |

## Concerns / open questions

1. **Release channel access.** `00-prompt.md` line 52 applies the standing release rule for all channels. `RELEASING.md` lists npm, GitHub tag/release, WinGet (`microsoft/winget-pkgs` PR), and Homebrew (`feci/homebrew-parley`). Confirm in Phase 5 whether the implementer has credentials for each channel or needs an attended owner publish step.
2. **Core `SKILL.md` STE scope.** `00-prompt.md` Scope item 2 lists the five add-ons and templates for STE rewrite. Item 5 asks to compact core `SKILL.md` to name the add-ons. Baseline `ste-measure.py` shows 14 sentences over 25 words and 6 paragraphs over 6 sentences in `parley-deck/SKILL.md` (`PRIMARY`). My plan compacts five core sections into STE and leaves dense test-pinned sections intact. In Round 2, confirm whether core stays scoped to those five sections or rewrites all non-pinned core sections.
3. **`parley-design-check/SKILL.md` rewrite complexity.** This file is 27,111 bytes with 49 sentences over 25 words (longest 105 words) (`PRIMARY`, `ste-measure.py`). It encodes exact rules on CSS tokenization, frontmatter syntax, and L1 to L4 conformance. A split of those sentences carries the highest rule-loss risk, so the clause-level rule map is mandatory.
4. **Published-command guard interaction.** `test/design-addons.test.js:980-1175` scans all `skills/**/*.md` files for Node test and Python script commands in code and prose. Keep every published command inside one clean code node in `parley-design-check/SKILL.md`, `parley-tracker/templates/subtask.md`, and `parley-bidding/SKILL.md`. Never mention those command tokens in prose.

No open question requires an owner decision right now. `00-prompt.md` already settles all scope choices.

## Risks

1. **Silent rule loss in large rewrites.** `parley-design-check/SKILL.md` (27.1 KB), `parley-worktrees/SKILL.md` (25.8 KB), and `parley-tracker/SKILL.md` (21.6 KB) contain dense edge cases. Mitigation: require clause-level rule maps and verify every row against `git diff`.
2. **Overflow of the `parley-design` 65,536-byte ceiling.** Only 176 bytes of slack exist today. Mitigation: compact existing `parley-design/SKILL.md` prose by at least 700 bytes and verify with `test/design-addons.test.js`.
3. **Break of verbatim test assertions.** An edit to the E3b paragraph in `parley-bidding/SKILL.md` or `description`/`Core Rule` in `parley-deck/SKILL.md` breaks tests. Mitigation: freeze every pinned string from Section 2 before any rewrite.
4. **Break of `validate.js` on tracker templates.** A change to `story.md` title or `At a glance` can drop a required keyword or leak `<...>`. Mitigation: run `validate.js`, `validate.test.js`, and `claim.test.js` after each template edit.
5. **Stale manifests or version drift.** A missed `npm run manifest:addons` run or a `compatibility.json` mismatch fails `npm test` and blocks install. Mitigation: update `package.json` and `compatibility.json` together, regenerate manifests, then run `npm test`.
6. **Over-broad STE rule on product or tender text.** Without domain exemptions, an agent could apply STE to UI strings or German tender answers. Mitigation: state explicit exemptions in `parley-design`, `parley-tracker`, and `parley-bidding`, and test them in `test/ste100.test.js`.
