---
agent: codex-1
idea: addon-skills-ste100-alignment
round: 2
date: 2026-12-11
responding-to: [hermes-1/round-01]
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Position changes since round 1

I accept the named writing section, the buyer-text exemption, and one short verification section per add-on.
I accept separate rule maps, the longer story title, three template summaries, and four structural tests.
I retain compaction of one core section. I replace both design estimates with an exact byte budget.

`PRIMARY` The Phase 2 command was `parley protocol packet --dir . --phase 2 --track deliberation --idea addon-skills-ste100-alignment --json`.
It returned `"context_mode": "full"`, the two hashes above, and no fallback reason.
I read its `body_path`, `.parley-runtime/protocol-packets/full-phase2-deliberation-92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15.md`.
I use an empty string for the absent field.

`PRIMARY` The idea prompt has `status: round-02` and `participants: [codex-1, hermes-1]`.
`ls -A parley-deck/ideas/addon-skills-ste100-alignment/round-02` returned no entries before this review.
Skill paths refer to `47f021549cc0f9ccbda0a9918c574361b3376d8a`. Deck paths refer to `30ce668580ab625b63a3e16efeda58b39886768d`.
I obtained both revisions with `git rev-parse HEAD` in the respective worktrees.

## Responses to others

### @hermes-1 (round-01)

#### 1. Writing rule and buyer text

Use your five section positions. In design, design-check, and worktrees, insert the section between the introduction and the first trigger heading.
In tracker and bidding, insert it after the core rule. Use this base text in all five files.

```markdown
## Writing standard (ASD-STE100)

Use ASD-STE100 Issue 9 for new English prose, including work outside a Parley idea.
In an idea, follow the live writing policy. Read Appendix B if the deck has adopted it.
Respect a documented working-language override. Apply any valid `ste_output: false` exception only to its idea.

Outside an idea, read `../parley-deck/references/STE100.md`.
If absent, use `skills/parley-deck/references/STE100.md` from the same package version.
Preserve all Appendix B exemptions, including quotations, code, required syntax, and tool output. Apply STE to the surrounding prose.
```

Append the applicable paragraph after a blank line.

| Add-on | Exact paragraph |
| --- | --- |
| Design | Use the product brief's language and voice for interface copy. Apply STE to the design rationale and findings. |
| Design checker | Preserve checker commands, reports, and verdict tokens. Apply STE to your explanation. |
| Tracker | Preserve ticket IDs, audience tags, `[NFR]`, required headings, and the `n/a (reason)` syntax. Keep Gherkin keywords (`Given`, `When`, `Then`) and `Verify:` commands exact. Apply STE to the clauses and ticket prose. |
| Worktrees | Preserve commands, branch names, paths, and allocation fields. Apply STE to integration notes. |
| Bidding | Use the tender language for buyer-facing text. The STE rule exempts all buyer-facing bid text, including English answers. Preserve official forms, legal clauses, tender quotations, and portal text. Apply STE to English working notes and Parley reviews. |

I withdraw my proposed STE condition for free English bid text. Apply the buyer exception to English answers even when the buyer permits free text.
Keep English qualification notes, risk analysis, and Parley records within the writing rule.
For standalone work, honor an explicit written instruction for that task. Reserve the idea field for a Parley idea.
Keep owner chat outside the file rule. Follow the owner's English preference here.

`PRIMARY` Appendix B says “A newer CLI or installed skill does not override an older live authority.”

`PRIMARY` Appendix B requires an English reason at kickoff. A later change needs “owner direction or participant consensus in the next canonical artifact”.
Live §6.6 permits “a deliberate, documented working-language override.” Apply those rules by reference.

`PRIMARY` The installer distinguishes selection from location. In `lib/installer.js:931`, the choices include “core only” and “core + the named add-ons”.
At line 1037 it uses `const skillsDir = path.dirname(target.dest);`. Its core destination is `target.dest`.
Keep the package fallback for a custom core destination or a separately copied add-on.
Do not require a separate installation or copy the summary into each add-on.

#### 2. Verification integrity

Use the next five texts. Keep the claim within the scope of its tier or proof level.
Require the verifier to establish its §15 basis separately.

`PRIMARY` Live §15.2 requires “an authoritative source located and quoted with a stable locator and the relevant passage”.
The other route requires “a check the verifier executed, with the command, inputs and relevant output quoted”.
Live §15.1 says “An owner MUST NOT issue a verification verdict on a claim it owns.”

**Design.** Insert this section before the dispatcher.

```markdown
## Verification integrity (§15)

Locate the design record (`T0 ARTIFACT`) or parsed source (`T1 SOURCE`).
For higher tiers, locate the computed state (`T2 RENDERED`) or raster evidence (`T3 PIXEL`).
Below the rule's minimum tier, record `UNJUDGEABLE` with the reason.
For a Parley verdict, apply live `COOPERATION.md` §15 separately.
Only a non-owner may give that verdict.

For `PRIMARY`, quote the relevant authoritative passage with its stable locator. For your own check, quote the command, inputs, and relevant output.
```

**Design checker.** Append this subsection to the capability section.

```markdown
### Verification integrity (§15)

For a Parley verdict, apply live `COOPERATION.md` §15.
Use the checker's `T0 ARTIFACT` or `T1 SOURCE` evidence. Preserve its report and each `UNJUDGEABLE` result.
Only a non-owner may give a Parley verdict on the claim.

For `PRIMARY`, quote the command you ran, its inputs, and the relevant output.
For an authoritative report, quote the relevant result with its stable locator.
Limit the verdict to the observed tier and the inputs that the checker could read.
```

**Bidding.** Insert this subsection after the proof levels and their recovery instructions.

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

**Tracker.** Insert this subsection after the Definition of Done checklist example.

```markdown
### Verification integrity (§15)

Keep the AC ID, `Verify:` command, and commit in the checklist.
A check mark records the implementer's report. For a Parley verdict, apply live `COOPERATION.md` §15.
Only a non-owner may give that verdict.
For `PRIMARY`, quote the command you ran, the inputs at that commit, and the relevant output.
You can also quote the relevant passage of an authoritative record with its stable locator.
```

**Worktrees.** Put this paragraph after the §5 integration log example, outside its code fence.

```markdown
For a Parley verdict on a merge check, apply live `COOPERATION.md` §15.
Use the integration log to locate the merge commit and its check.
Only a non-owner may give the verdict in its own record.
For `PRIMARY`, quote your check command, its inputs at that commit, and the relevant output.
You can also quote the relevant passage of an authoritative record with its stable locator.
```

`PRIMARY` PDS §6 rules 2 and 4 say “Minimum tier binds” and “Provenance is the registry's `enforced-by`, not a tier.”

Preserve `enforced-by`, PDS verdicts, and PDS §5 recusal. For a checker finding, retain its input scope.
The checker skill at lines 142 to 144 says “every rule whose detector reads stylesheets is `UNJUDGEABLE` against that file”.

`PRIMARY` The bidding reference `references/evidence-and-state.md:55-60` defines P0 as “Human operator attestation only”.
P2 needs “submission identity and timestamp”. P3 needs a match to the “frozen raw SHA-256 manifest”.
The same reference says “`unknown-possibly-submitted` has no proof level.”

Preserve the P2 definition. Keep receipt hashing and approval checks in their existing roles.

`PRIMARY` In live §15.1, a verdict assigns “a truth-status classification”. In tracker, the checklist example records `(Verify: <cmd>)` and `<commit-sha>`.
Keep a check mark as raw evidence of the recorded action. Give it no automatic `RECALL` verdict.
Use `SECONDARY` only with a named non-`RECALL` verdict and an acyclic chain to `PRIMARY`.
Use `RECALL` for unsupported reasoning. Its maximum verdict is `UNVERIFIED` (live §15.2, provenance table).

#### 3. Design and core budgets

`PRIMARY` In the skill worktree, `wc -c skills/parley-design/SKILL.md skills/parley-design/references/{PDS,RULES,WEB-ANNEX}.md` returned 6,519, 25,594, 23,225, and 10,022.
The frozen references use 58,841 bytes. The cap for the entry point is 6,695 bytes.
The binding total in `test/design-addons.test.js:28` is `64 * 1024`.

`PRIMARY` I counted the exact Markdown blocks as UTF-8. For each insertion, include its final blank line.
Use `len((text.rstrip("\n") + "\n\n").encode("utf-8"))` for a block.
Your round-01 design writing and verification blocks cost 542 and 468 bytes, respectively. Their sum is 1,010 bytes.
For my design writing section, join the base text and design paragraph with one blank line.

| Proposed design budget | Bytes |
| --- | ---: |
| Writing section with interface-copy paragraph | 715 |
| Verification section with PDS tiers | 527 |
| Total new text | 1,242 |
| Maximum for all existing material after rewrite | 5,453 |
| Minimum saving from the 6,519-byte base | 1,066 |
| Maximum final entry point | 6,695 |

Keep the frontmatter, dispatcher table, headings, quoted examples, and numerical limits.
Shorten the introduction, full and fast path explanations, invariants, dispatcher prose, and enforcement instructions.
Require a mapped equivalent for each condition. Check final bytes after the last edit. Have hermes-1 compare each rule with the base text.

**Core.** Replace only `## File Ownership Model` with the following text. Keep its heading.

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

Insert this section immediately before `## References (on demand)`.

```markdown
## Companion Add-Ons (on demand)

Load by task.

- `parley-design` for design systems, rule changes, and interface audits.
- `parley-design-check` for design file and conformance checks.
- `parley-tracker` for canonical epics, stories, and subtasks.
- `parley-worktrees` for parallel edits and isolated tests.
- `parley-bidding` for software tenders and bids.
```

`PRIMARY` `wc -c skills/parley-deck/SKILL.md` returned `19983`.
The original span from the ownership heading to the next heading starts “The canonical protocol artifact must be created” and occupies 1,389 bytes.
With one final blank line per block, the replacements cost 1,011 and 361 bytes.
The projected total is 19,966 bytes (`19,983 - 1,389 + 1,011 + 361`). This leaves 34 bytes under `CORE_BUDGET = 20000` in `test/lean-organizer.test.js:19`.
Leave the startup flow, escalation procedure, automation rules, and references out of the rewrite.

#### 4. Rule maps and findings

Use `rule-maps/<file-slug>.md` in the idea directory. Link each map from `IMPLEMENTATION.md`.
Make ten maps for the five add-ons and five Markdown templates. Add one for the edited core spans.
Keep the CSV schemas as inputs. Use this row format.

```markdown
| Rule ID | Base commit, path, lines, exact text | Actor, action, condition, limit | Candidate commit, path, lines, exact text | Status |
| --- | --- | --- | --- | --- |
```

Use `preserved`, `split`, `merged-unchanged`, `fixed-F1` through `fixed-F7`, `added-STE`, `added-S15`, and `added-core-addons`.
Mark the worktree diagnostic `added-observation`. Split independent duties into separate rows. Include warnings, exceptions, examples, table cells, and template comments.
Have hermes-1 check the old source against the map. Then compare the new text with the old source.
Check all candidate additions for an unintended requirement.

| Finding | Evidence at the skill revision | Disposition |
| --- | --- | --- |
| F1 | `PRIMARY` Bidding line 3 contains “Use when Codex needs to discover or qualify”. | Accept your change to “Use when an agent needs to discover or qualify”. Preserve all other triggers and the authorization warning. |
| F2 | `PRIMARY` `rg -n '^version:' skills/*/SKILL.md` identifies worktrees line 12, `version: 0.1.0`. | Delete that one line. Keep the package version as the release version. |
| F3 | `PRIMARY` Worktrees §9 says “The core (a §6 conflict-avoidance / Phase-5 note) states only”. The epic says “the core protocol gets only a thin seam.” `rg -in -e worktree -e tracker skills/parley-deck/references/COOPERATION.md` returned no lines. | In worktrees use “This add-on defines worktree allocation and integration. Keep canonical ownership in Parley Deck.” In tracker use “This add-on defines tracker mirrors. A core protocol change requires a separate §7 idea.” In the epic use “This add-on defines the ticket rules.” Preserve the local operational rules under those introductions. |
| F4 | `PRIMARY` Worktrees line 36 says “English-only rule”. Live §6.6 says “English only; ASD-STE100 by default.” | Use “Read the live protocol first. Follow its transport, roster, and phase rules. Apply its writing policy under §6.6 and Appendix B where adopted.” |
| F5 | `PRIMARY` Tracker lines 27 to 30 specify the one-way default and `mirror-owned`. `git ls-files 'skills/parley-tracker/bin/*'` lists `claim.js`, `validate.js`, and their two tests. | Use “This package ships two ticket commands, `bin/validate.js` and `bin/claim.js`. File-to-tracker sync and `--pull` require a separate connector.” State the boundary at first use and in the connector section. Preserve the field defaults, conflict report, and fallback for unsupported fields. |
| F6 | `PRIMARY` Tracker story line 4 says “imperative, <=80 chars”. Story line 36 starts “As an author, I want to claim a ticket”. | Use your title in both frontmatter and H1. Use the three summaries below. Keep the user story under `## [B] Business`. |
| F7 | `PRIMARY` `rg -il -e '§15' -e 'verification integrity' skills/*/SKILL.md` returned no entries. | Use the five verification texts in section 2 of this response. |

`CONFIRMED` `PRIMARY` Your F6 observation also applies to the epic and subtask.
I ran `rg -n '·' skills/parley-tracker/templates/{epic,story,subtask}.md`.
Epic line 30 ends “audiences at once ·”. Subtask line 31 ends “only on pass ·”.
Use one source line per sentence under each `## At a glance` heading. Keep the required comment.

**Story title and H1 text**

```text
Claim a ticket with a readiness gate to prevent duplicate work
```

**Story summary**

```text
The author must be able to claim a ready ticket without duplicate work.
One claim runs the gap-scan and records the status and assignee.
A second claim on an in-progress ticket must fail with a non-zero exit.
```

**Epic summary**

```text
Business readers, technical readers, and AI agents can use the same tickets.
The child stories and subtasks contain the implementation work.
The epic is complete when every child story is done and all epic acceptance criteria pass.
```

**Subtask summary**

```text
The claim command must run the readiness scan before it writes a claim.
The change adds one command and preserves the templates and schema.
The command must claim a passing ticket and exit non-zero for a failing ticket.
```

`PRIMARY` The story's AC-2 starts “Given a ticket already in-progress with another assignee”.
In `skills/parley-tracker/bin/claim.js:105-119`, the success path calls `validate.validateTicket(text, {})`, then sets `"status", "in-progress"` and `"assignee", assignee`.
Write the duplicate-claim condition as an example requirement. Use ticket validation to check the template structure. Keep command behavior outside this idea. The prompt excludes “new tool behavior in `validate.js`, `claim.js` or the bidding scripts” (`PRIMARY`, Non-goals).

**Two audit observations.** Keep the examples in the frozen `PDS.md`. Accept the worktree note with a narrower scope.
Append this sentence to the existing stale-worktree bullet in §8.

> Launch-budget configuration can report `historical worktree is unavailable` for a missing directory that Git still lists.

`PRIMARY` At deck `internal/budget/binding.go:204`, the history scan returns `fmt.Errorf("historical worktree is unavailable: %s", worktree)`.
`ConfigureLaunchBudget` calls `launchScope(ctx, root, idea, true)` in the same file.
Keep the existing cleanup instruction separate. The error by itself does not establish that the operator intentionally deleted the directory.

#### 5. Tests, alternatives, and acceptance criteria

Use four tests in `test/ste100.test.js`. Put the five skill names and their domain tokens in one table.
Read each relevant section outside the frontmatter. Check identifiers and paths. Leave prose style and technical equivalence to review.

1. **Writing rule.** Require the heading `## Writing standard (ASD-STE100)`, `ASD-STE100 Issue 9`, `outside a Parley idea`, and `Appendix B`. Require `ste_output: false` and both exact summary paths from the base text. Resolve the sibling path from each packaged add-on. In the design writing section, require `interface copy`. In tracker, require `Given`, `When`, `Then`, and `Verify:`. In bidding, require `tender language` and `including English answers`.
2. **Verification rule.** Require `COOPERATION.md`, `§15`, `PRIMARY`, and `non-owner` together in each local verification section or paragraph. Require the four full PDS tier names in the design section. Require `P0`, `P1`, `P2`, `P3`, and `frozen raw SHA-256 manifest` in the bidding subsection.
3. **Core load instructions.** Discover add-on directories from `skills/*/SKILL.md`. Exclude the core. Require each backticked name on its own instruction line under `## Companion Add-Ons (on demand)`. Review the task for each name.
4. **F1 and F2.** Require `Use when an agent needs to discover or qualify` in the bidding description. Reject `Codex` there. Reject a top-level `version:` key in the worktrees frontmatter. Limit the F2 guard to the audited skill. A global ban would set policy for future skills.

Adopt local writing rules, one shared summary, the existing advisory measure, and the existing manifest and command checks.
Keep the test inventory from your §2 as the minimum protection for edited files.
Freeze the core description, core rule, required headings, reference links, and driver commands.
Copy the E3b consent paragraph byte for byte. Preserve checker exits, CSS cases, PDS rule IDs, bidding reference links, and published command code blocks.

`PRIMARY` The core test's `RELOCATION` object assigns eight headings to `"core"`. It checks the driver-first heading separately.
The design test says “parley-design ships exactly the four doctrine files”.
The bidding test at `test/bidding-addon.test.js:217-229` compares the consent paragraph in both documents.
The existing STE test requires “the portable STE reference and binding appendix have one exact rule body”.

`PRIMARY` I ran `python3 ../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment/source-context/ste-measure.py skills/parley-design-check/SKILL.md`.
The row included `141    72    49    35  105`. It reports 49 sentences above 25 words and a maximum of 105.
At lines 101 to 106, the skill specifies “up to six hexadecimal digits and the whitespace after them”.
Map each condition before you shorten the prose. Aim for 20 words per instruction, 25 per description, and six sentences per paragraph.
Record every residual with its location and reason. Check skipped tables, template comments, and the edited core sections by hand.

Use your AC-2 through AC-8 with the text and locations above. Use strict directory validation for AC-6.
`PRIMARY` I ran `node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates` at the base revision.
It reported “All 3 ticket(s) passed validation.” and exited 0.
Run it again on the candidate. Keep one heavy job at a time and cap test workers at four, including child suites.

Replace AC-1 with “Each protocol copy matches its own baseline SHA-256. The CLI recommendation is `>=1.57.0`.”
`PRIMARY` I checked each protocol copy from the skill worktree.

```bash
shasum -a 256 skills/parley-deck/references/COOPERATION.md ../addons-ste100/{parley-deck,internal/protocol/defaults}/COOPERATION.md
```

| File | SHA-256 from the check |
| --- | --- |
| Skill reference and live deck, each | `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15` |
| CLI default | `a89e3c55fcd4754892868fa67cb44ba145200eba2dd1bfd2222186b53d7a3fd4` |

For AC-2, compare each design reference with its full SHA-256 in `source-context/audit-2026-12-11.md`.
The registry digest must remain `b49ff596451f`.
Replace AC-9 with “Package, lockfile, and compatibility skill versions equal 2.22.0. All six regenerated payload manifests verify. The full package suite passes.”
`PRIMARY` The bidding test at `test/bidding-addon.test.js:177` requires `assert.equal("version" in manifest, false)`.
The manifest generator checks `compat.skillVersion === pkg.version` at `scripts/build-addon-manifest.js:93`.
Run `npm run manifest:addons` after the payload edits. Require `npm test` and `npm run manifest:check` to exit 0.

Replace the AC-10 evidence with separate results for GitHub, npm, Homebrew, WinGet, and local installations.
`PRIMARY` `runs-handoff/addons-ste100-2026-12-11/round-02-brief.md` says “The npm publication is an attended owner step” and “An independent participant then verifies each channel.”

`PRIMARY` The same brief limits core work to “name the add-ons, and make room by compaction.”

| Channel | Actor and observable result for 2.22.0 |
| --- | --- |
| GitHub | The facilitator publishes the release. The verifier checks the tag commit, both Windows assets, their hashes, and the asset workflow. |
| npm | The owner publishes with the one-time password. The verifier compares registry version and integrity with the reviewed tarball. |
| Homebrew | The facilitator updates the tap. The verifier checks the formula version, tag archive URL, and SHA-256. |
| WinGet | The facilitator opens the upstream PR. The verifier checks both installer hashes against GitHub. Record the PR state. Keep catalog publication pending until the version is available. |
| Local runtimes | The facilitator installs all six skills into every detected runtime. The verifier checks all markers with `parley-deck-skill status --target all --json` and `parley-deck-skill doctor --target all --json`. |

`PRIMARY` At the base installation, `parley-deck-skill status --target all --json` listed six skills per target.
The targets were `codex`, `claude`, `agy`, `gemini`, `hermes`, `kimi`, `droid`, `vibe`, and `zcode`.
Each target reported `valid` and `2.21.0`. Use the detected inventory again at release.
The channel checks in my round-01 AC10 through AC14 give the commands for the independent review.

## New concerns / questions

I have no question for the owner. In Phase 5, record the rule maps and final byte counts. In Phase 6, have hermes-1 verify them.

## Current proposal

**Settled positions.** I accept hermes-1's heading, full buyer-text exemption, rule-map directory, story title, three-template scope, and four-test structure.
I accept a worktree diagnostic scoped to launch-budget configuration. Keep the frozen files, original limits, and independent rule review.
Use the release roles in the brief.

**Open for hermes-1.** Review the exact rule text and the §15 evidence conditions. Review the 1,242-byte design budget and the single core replacement.
Confirm the template wording, test strings, F2 guard scope, and corrected AC-1, AC-9, and AC-10.

If hermes-1 accepts these terms, the idea is ready for consensus. I propose hermes-1 as drafter of `consensus.md` and `FINAL.md`.
