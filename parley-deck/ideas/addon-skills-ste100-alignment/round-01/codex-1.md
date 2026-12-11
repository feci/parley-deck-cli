---
agent: codex-1
idea: addon-skills-ste100-alignment
round: 1
date: 2026-12-11
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Summary

I propose one English writing rule in each add-on and one rule map for each file.
Keep product wording, ticket syntax, and verification evidence exact where their own contracts require it.
Use the existing design tiers and bid proof levels. Require a separate basis for each Parley verdict.

## Proposed approach

### Authority and scope

`PRIMARY` The packet command was `parley protocol packet --dir . --phase 1 --track deliberation --idea addon-skills-ste100-alignment --json`.
It returned `"context_mode": "full"`, the two hashes above, and no `fallback_reason` field.
The body was `.parley-runtime/protocol-packets/full-phase1-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.
I use an empty string for the absent reason.

`PRIMARY` In the deck and skill worktrees, `git rev-parse HEAD` returned `91e2f2d04331d19c1192fd7fe7f543153c1d9186` and `47f021549cc0f9ccbda0a9918c574361b3376d8a`, respectively.
Skill paths below refer to that skill commit. `git status --porcelain --untracked-files=no` there returned no text.
The idea prompt at the deck commit says `status: round-01` and “This idea releases no CLI version and no core version.”
All acceptance checks below concern the future implementation.

### Writing rule

`PRIMARY` The command `git grep -il -E 'ste-?100|Simplified Technical English|Appendix B' HEAD -- 'skills/*/SKILL.md'` returned only `HEAD:skills/parley-deck/SKILL.md`.
The portable summary says “Keep each exempt span exact; apply the rules to its surrounding explanation.”

Insert the next two paragraphs immediately after the H1 in each of the five add-on `SKILL.md` files.
Keep the frontmatter available for skill selection. Use the same rule for a report, ticket, template response, or other new English prose.

```markdown
Write new English prose in ASD-STE100 Issue 9, including work outside a Parley idea.
Before you write or review, read live Appendix B if the idea adopts it.
Outside an idea, read `../parley-deck/references/STE100.md`.
If the sibling file is absent, use the package copy in `skills/parley-deck/references/STE100.md`.
Use the documented working language. In an idea, the live policy controls adoption and exceptions.

Keep quotations exact in any language.
Preserve code, commands, paths, identifiers, URLs, logs, errors, schema keys, and frontmatter.
Preserve required headings, verdict tokens, signoff syntax, mechanically generated text, and validator output.
Apply STE to the explanation around each exempt span.
```

Append the text for each add-on to its writing rule.

| Add-on | Exact additional text |
| --- | --- |
| `parley-design` | Use the product brief's language and voice for user-visible interface copy. Apply STE to design instructions and review findings. |
| `parley-design-check` | Keep the checker's output exact. Apply STE to your explanation of its findings. |
| `parley-tracker` | Preserve Gherkin keywords, ticket IDs, audience tags, and `Verify:` commands. Apply STE to scenario steps and ticket prose. |
| `parley-worktrees` | Preserve shell commands, branch names, paths, and allocation fields. Apply STE to the integration notes. |
| `parley-bidding` | Use the tender language for buyer-facing text. Preserve prescribed wording and forms. Use STE for free English bid prose where the tender permits it. Apply STE to English working notes. |

Treat interface copy as product text, including English labels that appear inside a design specification.
Use STE for the accompanying rationale. Keep buyer language requirements local to the buyer deliverable.
A non-English quotation, product string, or form does not select a working language for the rest of the record.

`PRIMARY` Live §6.6 permits “a deliberate, documented working-language override.”
Appendix B says “Only an explicit false setting disables the default” and “A newer CLI or installed skill does not override an older live authority.”
Apply `ste_output: false` only to its idea. Require the English reason in `00-prompt.md` at kickoff.
After kickoff, require owner direction or participant consensus in the next canonical artifact.
Do not invent a standalone configuration key. Resolve the package pointer at the same skill version if the runtime selected one add-on.

### Findings at HEAD

| Finding | Evidence at the skill commit unless specified | Proposed disposition |
| --- | --- | --- |
| F1 | `PRIMARY` Bidding `SKILL.md:3` says “Use when Codex needs to discover or qualify an opportunity”. Root `package.json` says “vendor-neutral AI cooperation skill”. | Replace only `Use when Codex needs to` with `Use when an agent needs to`. Keep every other trigger and the authorization warning. |
| F2 | `PRIMARY` `rg -n '^version:' skills/*/SKILL.md` returned only `skills/parley-worktrees/SKILL.md:12:version: 0.1.0`. Root `package.json` has `"version": "2.21.0"`. | Delete that one frontmatter line. Use the package version and installed marker. |
| F3 | `PRIMARY` Worktrees §9 says “The core (a §6 conflict-avoidance / Phase-5 note) states only”. Tracker's core relationship section calls its note “a separate meta-protocol change”. The epic template says “the core protocol gets only a thin seam.” `git grep -i -e worktree -e tracker HEAD -- skills/parley-deck/references/COOPERATION.md` returned no lines. A search of the core entry point for the five add-on names also returned no lines. | State the worktree allocation, integration branch, canonical ownership, and tracker mirror rules as add-on instructions. Describe the tracker note as a proposal. Correct the epic template's attribution too. Add the load guidance below to the core skill. |
| F4 | `PRIMARY` Worktrees `SKILL.md:36` says “English-only rule.” Live §6.6 starts “English only; ASD-STE100 by default.” | Replace the stale reference with “Follow the active transport, roster, and phase rules. Apply the writing policy in live §6.6.” Keep the instruction to read the live protocol first in Parley work. |
| F5 | `PRIMARY` Tracker's Core Rule says “A `--pull` reconcile writes tracker-side edits back into the file”. Its connector section says “separate, separately-enabled component”. `git ls-files 'skills/parley-tracker/bin/*'` lists `claim.js`, `validate.js`, and their two test files. | At first use, say “A separate connector implements file-to-tracker sync and `--pull`. This package ships two ticket commands, `validate` and `claim`.” Repeat the connector boundary at the mapping and pitfalls. Preserve one-way default sync, `mirror-owned`, its default fields, conflict reporting, and fallback for unsupported fields. |
| F6 | `PRIMARY` Tracker `SKILL.md:123` specifies `title: <imperative, <=80 chars>`. Story line 4 says “As an author I claim a ticket so no implementer duplicates it” and “imperative, <=80 chars”. Story lines 31 to 33 join outcome, scope, and completion with `·`. | Keep the schema and comment. Set both the title and H1 to `Claim a ready ticket once`. Keep the user-story sentence under `## [B] Business`. Use the three lines below under `## At a glance`. |
| F7 | `PRIMARY` `git grep -i -e '§15' -e '§ 15' -e 'section 15' -e 'verification integrity' HEAD -- 'skills/*/SKILL.md'` returned no lines. PDS §6 has “Minimum tier binds.” Bidding lists `P0 operator-attested` to `P3 content-verified`. Tracker requires “its `Verify:` command and the commit that proved it”. Worktrees §5 records `checks: <command / result>`. | Add the local §15 instructions below to all five skills. Keep each tool's report and the ticket schema intact. |

Use these three source lines for the story summary.

```text
An author can claim a ready ticket once.
The claim runs the readiness check and records the status and assignee.
A second claim on an in-progress ticket must fail with a non-zero exit.
```

`PRIMARY` The AC3 advisory command reports a maximum of 56 words for `story.md`.
Its longest extracted sentence starts “Surface any constraint that materially alters the outcome. --> An author claims”.
The count includes the template comment. Use the joined reader-visible statements as the reason for F6.

### Verification text

Place this common text in each location in the table below. Append the indicated local text there.
Use the live §15 where the idea has adopted it. For standalone work, retain the evidence without claiming Parley verification.

```markdown
For Parley verdicts, apply §15 of the live `parley-deck/COOPERATION.md`.
Only a non-owner may give a verdict on a claim. Record your verdict in your own protocol record.

For `PRIMARY`, quote an authoritative passage with its stable locator, or quote your own check.
For a check, quote the command, inputs, and relevant output.

For `SECONDARY`, name another participant's non-`RECALL` verdict. Its chain must reach `PRIMARY` without a cycle.
Use `RECALL` for memory or unsupported reasoning. Its highest verdict is `UNVERIFIED`.
```

| Add-on | Location | Exact local text |
| --- | --- | --- |
| `parley-design` | After the optional enforcement instructions | Use the PDS §6 tier for the evidence you examine. The tiers are `T0 ARTIFACT`, `T1 SOURCE`, `T2 RENDERED`, and `T3 PIXEL`. Keep the PDS minimum tier, verdict, and `enforced-by`. Assign §15 provenance separately. |
| `parley-design-check` | In “Capability, and what it will not pretend”, after the supported tiers | The checker obtains `T0 ARTIFACT` and `T1 SOURCE`. Record the command, inputs, and relevant output. Keep `UNJUDGEABLE` if the required tier is unavailable. A generated verdict alone supplies no independent Parley verdict. |
| `parley-bidding` | After the four proof levels under “Bind, stage, submit, and verify” | Use P0 for operator attestation and P1 for observed portal success. P2 requires a durable receipt with submission identity and time. P3 requires submitted bytes or unambiguous platform checksums that match the frozen raw SHA-256 manifest. Cite the item you examined. A proof level supplies no §15 tag or approval. Keep the adapter ceiling and recovery state. |
| `parley-tracker` | After the DoD checklist example | Record the AC ID, `Verify:` command, and commit. A command in a ticket describes a check. For a Parley verdict, quote the inputs and relevant output from the check you ran. The implementer's checked box records work. A non-owner verifies the claim. |
| `parley-worktrees` | Immediately after the §5 allocation and integration log example | Record the integration commit, check, and result. For a verdict on that result, use evidence from that commit. An implementer may log a result for a non-owner to verify. |

`PRIMARY` PDS §6 names “text, frontmatter, token graphs”, “Parsed implementation source”, “A running interface's computed state”, and “Raster evidence”.
It says “Declared here, not shipped in v1” for `T3 PIXEL`.
Bidding `references/evidence-and-state.md:55` begins “Human operator attestation only”. The same table ends with the frozen raw SHA-256 match.
Live §15.1 says “An owner MUST NOT issue a verification verdict on a claim it owns.”

For example, use a located P0 record to establish what the operator attested.
For P1, cite the portal state. For P2, cite the identified receipt. For P3, quote the matching hashes and the comparison inputs.
For `T0 ARTIFACT`, cite the artifact field. For `T1 SOURCE`, cite the parsed source. For `T2 RENDERED`, cite the observed computed state.
For `T3 PIXEL`, cite actual raster evidence if available. A source check alone cannot establish a pixel claim.
Require direct content evidence before a reviewer supports a P3 match.
Keep `DISPUTED` open under §15.3 when contrary evidence still applies. `PRIMARY` Live §15.3 says “Until that engagement resolves the conflict, the claim is `DISPUTED`.”
A non-owner can use `PRIMARY` or a valid `SECONDARY` chain for `CONFIRMED` or `WRONG`.
Treat an absent or malformed basis as `RECALL` under §15.2.
Record the verdict in the verifier's own round or review file, or its permitted fast-track signoff. (`PRIMARY`, live §15.1 and §15.2.)

### Rewrite and rule map

Start each file from the skill commit above. Inventory each obligation before you shorten its prose.
Use one row per rule, condition, threshold, exception, warning, or fixed span.
Split a sentence with two independent obligations into two rows. Include meaningful examples, comments, table cells, and template prompts.
Record the map by file in the idea's `IMPLEMENTATION.md`, outside the installed skills.

| Row ID | Base commit, path, lines and exact old span | Actor, action, condition and limit | Candidate commit, path, heading and exact new span | Disposition |
| --- | --- | --- | --- | --- |
| W-F2 | `47f0215:skills/parley-worktrees/SKILL.md:12`, `version: 0.1.0` | Per-skill version field | Record the candidate revision and adjacent frontmatter keys after removal. | Authorized deletion, F2 |
| D-EFFECT | `47f0215:skills/parley-design/SKILL.md:63-64`, “three per surface and one per element” | Both effect limits apply. | Locate both limits under the effect budget. Quote the final sentence after rewrite. | Preserve both limits. Map the Signature exception in its own row. |

Use exact-copy, equivalent prose, F1 through F7, or new requirement as the disposition.
For a repeated rule, map every old occurrence to a new location. Keep a warning at the action it protects.
Compare each old section to the map. Then compare each map row to the new file.
Reverse the check to find new restrictions or missing examples. Have a non-owner cite any discrepancy in its own review.

| File under `skills/` | Focus of the file review |
| --- | --- |
| `parley-design/SKILL.md` | Check every full and fast path condition, the L1 ceiling, all invariants, the fixed read sets, and optional enforcement. |
| `parley-design-check/SKILL.md` | Map exits 0 to 4, registry refusal, partial scans, unsupported evidence, waivers, conformance levels, fixtures, and command examples. |
| `parley-tracker/SKILL.md` | Keep separate rows for the machine schema, all gap checks, claim refusal, parent resolution, audience sections, DoD, and connector duties. |
| `parley-tracker/templates/{epic,story,subtask}.md` | Use a separate map per file. Preserve IDs, parent links, tags, headings, commands, checklist rows, and filled examples. Apply F3 to the epic and F6 to the story. |
| `parley-worktrees/SKILL.md` | Preserve each shell block, command sequence, allowed override, branch rule, cleanup warning, and integration check. Compare the prose before each destructive command. |
| `parley-bidding/SKILL.md` | Check each E0 through E8 effect, including E3a and E3b, each named approver, freeze invalidation, recovery state, and proof ceiling. |
| `parley-bidding/assets/templates/{qualification-brief,bid-book}.md` | Map each document separately. Retain decision tokens, checkbox conditions, blank fields, headings, and table columns. Short field labels can stay. |
| `parley-deck/SKILL.md` | Map the compacted ownership section and the five new load conditions. Preserve all remaining sections, links, triggers, and commands. |

`PRIMARY` The prompt limits bidding template edits to `assets/templates/*.md`. The two CSV files have schema rows that begin `price_id,lot,category` and `requirement_id,source_id,source_location`.
Keep those files as inputs. Review non-exempt prose inside Markdown tables even if the measure skips the table.

### Byte limits and exact strings

`PRIMARY` `wc -c skills/parley-design/SKILL.md skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md` gave 6,519, 25,594, 23,225, and 10,022 bytes.
The sum is 65,360. `test/design-addons.test.js` sets `TOTAL_BUDGET = 64 * 1024`.
The immutable references use 58,841 bytes. The design entry point therefore has 6,695 bytes, including newlines.

Reserve 1,600 bytes for the design writing rule, copy exception, §15 text, tier text, and separators.
Budget 5,095 bytes for the revised old content. Keep the frontmatter and dispatcher table.
Shorten the introduction, repeated fast-path explanation, taste and theme examples, invariant explanations, and final checker paragraph.
Retain each constraint and quoted example in its map. Count UTF-8 bytes after each insertion.
On overflow, shorten prose again. Keep the four-file total and every per-file test.

`PRIMARY` The core entry point has 19,983 bytes. Its `## File Ownership Model` section through the next heading boundary has 1,389 bytes.
`test/lean-organizer.test.js` sets `CORE_BUDGET = 20000`. Use the next replacement from that heading up to `## Escalation To User`.

```markdown
## File Ownership Model

The named agent writes its own file or signoff. Never edit another agent's file or signoff block.

- The facilitator may create `00-prompt.md`, empty round/review directories, consensus drafts, `FINAL.md`, and orchestration inbox notes.
- Each participant writes only its own `round-NN/<agent-id>.md`.
- Each reviewer writes only its own `review/round-NN/<agent-id>.md`.
- Each signer appends only its own block to `consensus.md` or `review/consensus.md`.

Give each headless CLI participant one exact output path and workspace-write permission there.
If it cannot write, stop. Report the blocker. Never write its file for it.

Participants may use subagents, retrieval, tools, scratchpads, or additional model calls.
The named participant remains accountable for its file and signoff.
Only an ID in `participants:` may own a canonical round, review, consensus, or signoff under that ID.
An internal helper has no participant seat, non-solo credit, file ownership, or signoff authority.
```

Place this section before `## References (on demand)`.

```markdown
## Add-ons

Load the skill for the task.

- `parley-design` for design systems, rule changes, and audits.
- `parley-design-check` for checks of design files and conformance levels.
- `parley-tracker` for canonical epics, stories, and subtasks.
- `parley-worktrees` for parallel edits and isolated tests.
- `parley-bidding` for software tenders and bids.
```

Use one blank line between sections. `PRIMARY` The two proposed blocks above contain 1,013 and 355 UTF-8 bytes with those separators.
The projected core size is 19,962 bytes. Verify the actual checkout at implementation.

Retain these strings and structures.

- `PRIMARY` Core test `test/lean-organizer.test.js`, “frontmatter description is verbatim” and “Core Rule heading and text are verbatim”.
  Freeze the complete original description and `## Core Rule`, including `Act as the facilitator agent. Every participant writes its own protocol artifact`.
  Preserve the entire Core Rule block.
- `PRIMARY` The same test lists `parley run`, `parley continue`, `parley wait`, `parley status`, `parley consensus`, and `parley preflight`.
  It checks `## Driver-First Operation`, `pure organizer`, `parley organizer brief --idea <slug>`, and `/raw artifact/i`. Retain the source spelling `RAW artifact`.
  Keep the headings in `RELOCATION` at their assigned locations.
  The core entries are `Core Rule`, `Non-Solo Requirement`, `Required Protocol Context`, `Automation Mode`, `Startup Flow`, `File Ownership Model`, `Escalation To User`, and `Quality Gates`.
- `PRIMARY` Its reference test says “every reference file is linked from core”. Preserve the `references/` prefix for these eight names.
  `ARTIFACT_TEMPLATES.md`, `COOPERATION.md`, `EXHAUSTION_AND_HANDOVER.md`, `HEADLESS_LAUNCH.md`, `ROSTER_AND_PROTOCOL.md`, `STE100.md`, `WORKED_EXAMPLES.md`, and `compatibility.json`.
- `PRIMARY` Bidding `scripts/tests/test_skill_structure.py` requires `name: parley-bidding`, `Never use it as authorization`, and every `references/<name>.md` link.
  It sets `len(skill.splitlines()), 500` as the upper bound. It forbids `[TODO:`.
- `PRIMARY` `test/bidding-addon.test.js:217` checks the same E3b paragraph in the skill and `references/parley-integration.md`. Keep this exact paragraph on one line:

> Parley Deck's generic external-backend disclosure default never satisfies E3b. Before any tender-derived brief, excerpt, file or data class is sent, obtain tender-scoped E3b approval for the exact roster, providers, packet/allowlist, redactions and restrictions. No Parley consensus, signoff or default approval satisfies E3b, E5, E6, E7 or E8.

- `PRIMARY` `test/design-addons.test.js` requires published commands to occupy a code node.
  Preserve `node --test "skills/parley-design-check/test/*.test.js"` and `node --test "skills/parley-tracker/bin/*.test.js"`.
  Preserve the bidding command blocks for manifest build, ZIP build, ZIP diff, release lint, and completeness lint, including continuations.
- `PRIMARY` Tracker `bin/validate.js` requires “at least one "Do not" constraint”.
  Its template tests require `PASS` and reject a reinserted placeholder.
  Keep `Given`, `When`, `Then`, `Verify:`, `Do not`, `[NFR]`, audience tags, AC IDs, `COMMIT-SHA`, and the required body headings.
  Preserve `BLOCKED:`, PDS verdicts, signoffs, command arguments, schema keys, and frontmatter except for the explicit finding fixes.

### Acceptance checks

Run the commands in the skill worktree unless a row specifies a different location. Use one heavy job at a time.
For the local suite, limit every Node test invocation, including nested test commands, to at most four workers.
On a shared Mac, check load, memory pressure, and swap before and during the suite.
A two-vCPU macOS build VM can run the exact package command with bounded CPU capacity.

| ID | Observable result | Verification command |
| --- | --- | --- |
| AC1 | Each of the five add-on bodies has the writing rule, standalone scope, working summary, and §15 reference. Each sibling reference resolves in the package. The core lists all five exact names with load conditions. | `node --test --test-concurrency=1 test/ste100.test.js` after the test addition below |
| AC2 | A non-owner accounts for all old rules and protected spans in all 11 maps. Only mapped findings change old requirements. F1 through F7 have specific locations and dispositions. | `git diff --word-diff=plain 47f0215 -- 'skills/*/SKILL.md' 'skills/parley-tracker/templates/*.md' 'skills/parley-bidding/assets/templates/*.md'` with the maps open |
| AC3 | For each rewritten file, record the counts and each residual with its location and reason. Aim for zero non-exempt descriptions over 25 words and zero paragraphs over six sentences. Manually check the 20-word procedural limit, exempt spans, ambiguity, and table prose. | `python3 ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/*/SKILL.md skills/parley-tracker/templates/*.md skills/parley-bidding/assets/templates/*.md` |
| AC4 | Design stays at or below 6,695 bytes. Its four doctrine files total at most 65,536 bytes. Core stays at or below 20,000 bytes. | `wc -c skills/parley-{deck,design}/SKILL.md skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md` |
| AC5 | Each protected file matches its own baseline hash below. The registry digest stays `b49ff596451f`. | `shasum -a 256 skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md skills/parley-deck/references/COOPERATION.md ../addons-ste100/{parley-deck,internal/protocol/defaults}/COOPERATION.md` |
| AC6 | The strict tracker check reports all three file names, three passes, and exit 0. | `node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates` |
| AC7 | All six generated manifests match the final payload bytes. Set package, lockfile, and compatibility skill version before regeneration. Run `npm run manifest:addons` once after the last payload change. | `npm run manifest:check` |
| AC8 | The full Node suite, Python suite, and manifest check pass. Require the full output and exit 0. Run one suite at a time. | `npm test` |
| AC9 | Skill release metadata says 2.22.0. The CLI recommendation is exactly `>=1.57.0`. | `node -e 'const a=require("node:assert/strict"),p=require("./package.json"),l=require("./package-lock.json"),c=require("./skills/parley-deck/references/compatibility.json"); for(const v of [p.version,l.version,l.packages[""].version,c.skillVersion]) a.equal(v,"2.22.0"); a.equal(c.recommendedCli,">=1.57.0")'` |

`PRIMARY` AC5 values come from the `shasum -a 256` command in that row. The deck default has its own workspace header and roster.
The two workspace fields contain `<workspace-name>` and `parley-deck`, respectively. Compare each file to its own bytes.

```text
20745260c7c1afb05e6b20c90ee41f598ae029fd032db861d21acfc3fda4383c  skills/parley-design/references/PDS.md
b49ff596451f68746460316abe00da390d4ef7ab680c941f82eaf286b2718574  skills/parley-design/references/RULES.md
e09db667517dddfbe747509507c22f4b4117cba2358cf185c523829966cb01ce  skills/parley-design/references/WEB-ANNEX.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  skills/parley-deck/references/COOPERATION.md
92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15  ../addons-ste100/parley-deck/COOPERATION.md
a89e3c55fcd4754892868fa67cb44ba145200eba2dd1bfd2222186b53d7a3fd4  ../addons-ste100/internal/protocol/defaults/COOPERATION.md
```

Add one table-driven test in `test/ste100.test.js`. For each named add-on, inspect the body after the frontmatter.
Require the binding sentence, the summary path, standalone scope, and §15 pointer. Resolve the summary relative to each skill root.
Check the five backticked names inside the new core section. Keep semantic review of exemptions and load conditions with the reviewer.

`PRIMARY` The existing STE test checks “one exact rule body” between the reference and Appendix B. Its installation test uses `--no-addons`.
Tracker `bin/validate.test.js` already tests each filled template and the failure case.
The AC6 command at HEAD returned “All 3 ticket(s) passed validation.”
Reuse those tests. Keep the sentence measure advisory.

### Release evidence

`PRIMARY` The idea prompt requires “Skill 2.22.0 on all channels, and a local installation into all runtimes.”
The skill repository's `RELEASING.md` names npm, the GitHub tag, portable assets, WinGet, and the Homebrew tap.
Its Windows filenames end in `windows-x64.exe` and `windows-arm64.exe`. The installer README uses `--target all` for detected runtimes.

| ID | Observable result after release | Verification command |
| --- | --- | --- |
| AC10 | The GitHub release has tag `v2.22.0` and both Windows assets with recorded digests. Resolve the tag to the reviewed commit. Record the successful asset workflow. | `gh release view v2.22.0 --repo feci/parley-deck-skill --json tagName,targetCommitish,isDraft,assets` |
| AC11 | npm serves version 2.22.0 with the integrity value of the reviewed tarball. | `npm view parley-deck-skill@2.22.0 version dist.integrity --json` |
| AC12 | The tap's stable formula names 2.22.0. Compare its published SHA-256 with the independently computed GitHub tag archive hash. | `gh api -H 'Accept: application/vnd.github.raw+json' repos/feci/homebrew-parley/contents/Formula/parley-deck-skill.rb` |
| AC13 | On Windows, the catalog lists version 2.22.0. Compare the manifest hashes with both final GitHub assets. Record an open upstream PR as pending publication. | `winget show --id Feci.ParleyDeckSkill --exact --version 2.22.0 --source winget` |
| AC14 | The local installation covers every detected runtime. Each target has all six valid skills and each marker says 2.22.0. Compare target names with the release inventory. | `parley-deck-skill doctor --target all --json` |

`PRIMARY` My baseline `parley-deck-skill doctor --target all --json` showed six `valid` markers at `2.21.0` on each target.
The targets were `codex`, `claude`, `agy`, `gemini`, `hermes`, `kimi`, `droid`, `vibe`, and `zcode`.
Use the reviewed installer with `install --target all` after release. Record any new or missing target by name.

## Existing alternatives

| Mechanism | Existing alternative and evidence | Position |
| --- | --- | --- |
| Local writing rule | `PRIMARY` Live Appendix B and the core reference share the rule body. The existing STE test requires “the portable STE reference and binding appendix have one exact rule body”. | Reuse the summary. The prompt requires the short local rule in each add-on. |
| Rule map and review | `PRIMARY` The prompt requires “a rule map for each rewritten file: old rule, new location.” Git supplies the old blob through `git show 47f0215:skills/parley-design/SKILL.md`. | The map is required. Reuse Git for comparison and the existing implementation record for storage. |
| Policy presence test | `PRIMARY` `test/ste100.test.js` imports `node:test` and `node:assert/strict`. Its current tests cover the appendix, core templates, and core-only install. | Extend that file. A structural test can detect deletion of a local rule. Review the meaning manually. |
| Measurement and packaging | `PRIMARY` The idea supplies `source-context/ste-measure.py`. Root `package.json` supplies `manifest:addons`, `manifest:check`, and `test`. | Reuse these commands. The six manifest updates are required. Use independent review for prose and rule preservation. |

## Concerns / open questions

I have no question that requires an owner decision. I interpret the byte freeze as a per-file requirement.
I propose the imperative story title because it preserves the existing schema.
I interpret local installation as all detected runtimes under the installer's documented `--target all` selection.

## Risks

- The design rewrite could lose a conjunction while it saves bytes. Map both numerical limits and each exception before shortening the explanation.
- A paraphrase of E3b could change tender consent. Copy the protected paragraph directly from the base revision.
- A reviewer could confuse access to evidence with its scope. A located receipt can support receipt identity. Test the submitted content separately for P3.
- A length check could hide important text. Inspect each table, template comment, preserved command, and required heading during independent review.
