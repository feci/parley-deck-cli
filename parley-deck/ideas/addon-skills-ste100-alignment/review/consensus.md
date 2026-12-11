---
idea: addon-skills-ste100-alignment
review-cycle: 4
drafted-by: codex-1
date: 2026-12-11
reviewed-commit: 210bfc5edd834ccd29ac5c0420d46ef17273e2a2
base-commit: 47f021549cc0f9ccbda0a9918c574361b3376d8a
outstanding_agreed_fixes: 10
blocked: false
context_mode: full
source_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
packet_sha256: 92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15
fallback_reason: ""
---

## Agreed fixes

I compared the skill files with `git show` at base `47f0215` (B) and candidate `210bfc5` (C).
The row IDs identify the files in [the rule maps](../rule-maps/).
Finding numbers and advisory note numbers refer to the [round 04 review by hermes-1](round-04/hermes-1.md#findings).

- **Finding 1 [NIT]. Restore the evidence for reopening a workstream.**
  In the bidding skill, B121 gives two effects of a material change. C133 retains both.
  Row `bidding-135` quotes the stale freeze. Row `bidding-136` quotes only the list number `8.`.

  Use this exact row in `rule-maps/bidding.md`.

  ```markdown
  | bidding-136 | B:L121 <code>Any material file, price, authority, supplier, assumption, delivery-model, deadline, or binding-document change marks the freeze stale and reopens affected workstreams.</code> | S083. Such a change reopens affected workstreams. | C:L133 <code>Such a change reopens affected workstreams.</code> | split |
  ```

- **Finding 2 [NIT]. Correct the version statement in the worktrees skill.**
  At B507–510, the worktree procedures reside in the add-on. The base calls them “independently versioned”.

  C401 claims a separate version history. F2 removed the add-on version at B12.
  The release version comes from `package.json`, which gives `2.22.0` at C. [F2 in FINAL.md](../FINAL.md#4-fixes-for-findings-f1-to-f7-and-audit-observations)

  Replace only the last sentence at C401 with the two sentences below. Update the description and quote in `worktrees-370`.
  In the restriction screen, refresh the C401 quotes for `worktrees-023`, `worktrees-359..worktrees-360` (ALL), and `worktrees-369`.

  ```text
  This keeps the core protocol short. The worktree procedures can change independently of the core protocol.
  ```

- **Map check. Quote the L2 obligation in each of two rows.**
  Design-check B323 assigns the G2 checks and the crossed transitions to L2. C206 and C207 put both in the correct table rows.
  Each map quote gives only `L2`. Replace the candidate cells in `rule-maps/design-check.md` as follows.
  Each quote includes the level and the first complete instruction or statement in its evidence cell.

  | Rule ID | Exact candidate cell in the map |
  | --- | --- |
  | `design-check-307` | `C:L206 <code>&#124; L2 &#124; G2 requires one winner and bounded grafts that name its existing tokens.</code>` |
  | `design-check-312` | `C:L207 <code>&#124; L2 &#124; Record each crossed §3 transition.</code>` |

- **Advisory note 1. Identify PDS as the authority for three rules.**
  This is a defect of meaning. PDS §1 maps round files to agents. Protocol §1 defines scope.

  The frozen `skills/parley-design/references/PDS.md` gives the three targets at lines 60–65, 310–314, and 459–464.
  Replace the sentence that contains the reference at each design-check line.

  | B | C | Map row | Exact new text |
  | --- | --- | --- | --- |
  | 244–247 | 159 | `design-check-233` | For PDS §8 rule 2, the checker can verify that the grantor and countersigner have distinct IDs in the run's roster. |
  | 305–306 | 193 | `design-check-282` | Under PDS §1, the agent ID in a round filename identifies the author of that file. |
  | 338–341 | 215 | `design-check-341` | PDS §3 specifies the canonical format of gate messages. The exact output can differ. |

  Refresh the restriction-screen quotes for `design-check-221`, both entries for `design-check-233`, and `design-check-279..design-check-382` (BOUND).

- **Modal screen, token interpretation.** At design-check C89, restore the permission in B110–113. Update `design-check-104`.
- **Modal screen, effect budget.** At design-check C185, restore the scope of the approximation in B290–291. Update `design-check-271`.
- **Modal screen, missing tracker values.** At tracker C121, restore the preference in B149. Retain the required-field rule from B144–148. Update `tracker-118`.
- **Modal screen, tracker placeholders.** At tracker C176, restore the alternative in B228–230. Update `tracker-174` and the restriction-screen quote for `tracker-173..tracker-174`.
- **Modal screen, worktree isolation.** Describe the procedure and its effects at worktrees C18, as in B22–26. Update `worktrees-015` through `worktrees-018` where their quotes or descriptions change. Refresh the C18 restriction-screen quotes for `worktrees-013..worktrees-014` (NEG and ALL) and `worktrees-015..worktrees-018` (NEG).
- **Modal screen, branch deletion.** At worktrees C256, restore the usual failure at B292–294 and the preferred method at B297–299. Update `worktrees-213`, `worktrees-215`, and the description for `worktrees-216`. Refresh the restriction-screen quotes for `worktrees-213..worktrees-214` and `worktrees-215`. C258 retains the checks for forced deletion.

The modal screen table below gives the exact text for these edits.

## Deferred follow-ups

None.

## Dismissed findings

None.

## Coverage & blind spots

**Open question 1.** Yes. After both participants sign, codex-1 will apply findings 1 and 2 with the other agreed fixes in cycle 4.
The skill edits affect `parley-design-check`, `parley-tracker`, and `parley-worktrees`. Regenerate the manifests with `npm run manifest:addons` after the skill edits.

**Advisory notes.** Note 1 has an agreed fix above. The other three notes have these dispositions.

2. Keep `bidding-015` and `bidding-016`. B12 supplies “Never” for B17. C17 preserves that prohibition and its raw-byte condition. Both rows point to that sentence.
3. Keep story template C53–54. The Gherkin scenarios describe claim results. Both meet the 25-word descriptive limit with their required tokens.
4. Keep design-check C199. B314–316 and C199 identify the checker as the actor for both verbs. If that sentence changes later, use “The checker declares each obligation before it tests that obligation.”

**Map check.** I ran the following command at C. It reported three fragment quotes and exited 1.

```sh
python3 -I parley-deck/ideas/addon-skills-ste100-alignment/tools/map-check.py ../addons-ste100-skill 47f0215 HEAD parley-deck/ideas/addon-skills-ste100-alignment/rule-maps --list
```

The three rows are `bidding-136`, `design-check-307`, and `design-check-312`. Each has a map repair above.

**Modal screen.** I reproduced all 26 groups in the [saved output](../tools/modal-screen-210bfc5.txt).
I read each complete base sentence and candidate paragraph, including the list or table that governs it.
The screen identifies words for comparison. These decisions come from the source text.
For each agreed fix, replace only the cited sentence unless the row specifies another edit.

| Screen group | B / C lines | Disposition and evidence or exact new text |
| --- | --- | --- |
| `design-check-010` | 16–18 / 14 | **rationale**. “can fall out of step” explains why a vendored copy could become stale. C states “It checks token structure without a vendored schema.” |
| `design-check-046..design-check-047` | 49–51 / 54 | **kept**. “Supply files or directories.” Either input type satisfies the command. |
| `design-check-095..design-check-099` | 102–108 / 87 | **rationale**. “can disagree” describes an observed scanner failure. C reports the different string boundaries and the incorrect L3 result. |
| `design-check-102..design-check-104` | 110–113 / 89 | **Agreed fix**. Replace “Each pass interprets the token for its own purpose.” with “A pass may interpret the token for its own purpose.” Only the consumer determines the boundary. |
| `design-check-127` | 136–140 / 99–103 | **rationale**. “could not read” identifies a scanner failure. C99 lists the unreadable conditions. C101 requires the report entry. |
| `design-check-132..design-check-133` | 143–144 / 102 | **kept**. “Each stylesheet detector reports `UNJUDGEABLE` for its rule against that file.” That result excludes a pass. “An affected `system` rule leaves L3 unverified.” |
| `design-check-218..design-check-220` | 223 / 152 | **rationale**. “nobody can read” describes the file condition. C requires a report for the named unreadable file and distinguishes it from an omitted file. |
| `design-check-233` | 244–247 / 159 | **Agreed fix** (advisory note 1). “For PDS §8 rule 2, the checker can verify that the grantor and countersigner have distinct IDs in the run's roster.” The ledger records the judgment about motivation. |
| `design-check-270..design-check-271` | 290–291 / 185 | **Agreed fix**. C retains one surface per stylesheet but drops “the one place”. Replace the last sentence with “This approximation is the only case where the checker trades precision for a result it can compute.” |
| `design-031` | 26–28 / 32 | **kept**. “Greenfield work requires the full process.” This excludes the fast path for greenfield work. |
| `design-065..design-067` | 72–73 / 55 | **rationale**. The base explains the purpose of a name. C says “A name lets readers cite or contest a rule or identify a violation.” |
| `tracker-epic-042` | 48 / 38 | **kept**. “Keep child tickets' `files` sets disjoint for parallel work.” Parallel work remains possible. Only the file boundary is mandatory. |
| `tracker-story-027..tracker-story-029` | 31–33 / 27–29 | **kept**. “The author must be able to claim a ready ticket without duplicate work.” The second claim “must fail with a non-zero exit.” |
| `tracker-029` | 36–39 / 24 | **kept**. “cannot silently change a requirement” preserves the prohibition for a tracker comment, status change, or acceptance edit. |
| `tracker-051` | 51–52 / 45 | **rationale**. “can be split” explains the need for a file boundary. C identifies the purpose with “to avoid collisions.” |
| `tracker-118` | 144–149 / 121 | **Agreed fix**. Replace “Supply values” through “silently.” with these two sentences. “Give each required slot a value or, where allowed, an explicit `n/a (reason)`. Prefer an explicit `n/a (reason)` to silent omission of a slot.” |
| `tracker-173..tracker-174` | 228–230 / 176 | **Agreed fix**. Replace “Use `n/a (reason)` where applicable.” with “Where applicable, a slot may contain an explicit `n/a (reason)`.” The first sentence still requires removal of placeholders. |
| `tracker-191..tracker-192` | 252–259 / 187 | **kept**. The whole-tree scan runs “with the sibling tickets.” Single-file mode “checks only the syntax of a non-empty parent reference other than `n/a`.” |
| `tracker-240` | 303–307 / 222 | **kept**. “Give each subtask a disjoint `files` set to prevent conflicts during parallel work.” B303 already requires disjoint sets. Parallel execution remains optional. |
| `worktrees-002..worktrees-003` | 3–6 / 3–6 | **kept**. Both descriptions say “can work over one repository without” at line 5 and “collisions.” at line 6. |
| `worktrees-013..worktrees-014` | 17–20 / 16 | **kept**. “It supports concurrent Parley sessions and Phase 5 implementers in one repository.” C18 describes the isolation. |
| `worktrees-015..worktrees-018` | 22–26 / 18 | **Agreed fix**. Replace the paragraph with “In this worktree procedure, each implementer has a separate branch, worktree, and file boundary. This isolates untracked runtime files and exposes concurrent edits as ordinary merge conflicts. The integration branch owner tests the merged changes before they reach the default branch.” B234–235 identifies the owner and the test order. |
| `worktrees-208` | 283–286 / 248–251 | **kept**. The next comment line in both commits says “so `-d` can confirm the feature branch is merged into integration”. The command follows it. |
| `worktrees-215` | 292–299 / 256–258 | **Agreed fix**. Replace the first instruction with “After the merge, prefer `git branch -d` from the integration worktree.” Replace the sentence about the base repository with “The merge target is `integration/<slug>`. The base repository's HEAD can differ, so `-d` there usually fails with "not fully merged".” |
| `worktrees-278` | 386–387 / 321 | **kept**. “Separate worktrees with disjoint file sets have no file merge conflicts.” The next sentence preserves the limit for intersecting sets. |
| `worktrees-361` | 493–496 / 393–395 | **rationale**. “should say” describes a proposed core note. F3 assigns the procedures to the add-on. C states “A core change requires a separate protocol-change idea.” |

**Review round 05.** Hermes-1 recorded 718 `same` and two `differs` results for the 720 inventoried rows at C.
The two findings and the new map check concern AC-8. Finding 2 also concerns the meaning of F2 under AC-6.

This is cycle 4 of 5. During fix-up, codex-1 will refresh the affected map descriptions, quotes, locators, and blob IDs.
Hermes-1 will perform the following independent checks in round 05.

1. Review every changed line in the cycle 4 diff from `210bfc5`. Compare each skill edit with B and the agreed text. Check each regenerated manifest against its files.
2. Check each changed clause-map and restriction-screen row against both commits. Check its blob IDs, locators, quotes, and meaning. Run `map-check.py --list` on all 11 maps. Require zero integrity problems.
3. Check every modal disposition above against B and the new candidate. Run the modal, token, and tier 2 restriction screens again. Examine new flags in context. Check that the restriction screen retains its 195 historical entries.
4. Verify AC-1 through AC-9 at the new commit. Record the commands, results, skill commit, and deck revision in the review. Use the checks in [FINAL.md](../FINAL.md#observable-acceptance-criteria).
5. Carry forward each round 04 row result whose base text, candidate text, and map evidence stay the same. Recheck each changed map quote even when the skill line stays the same. Hermes-1 can report any further defect.

## Signoffs

### Signoff: codex-1 - 2026-12-11
Status: ✅ ACCEPT

### Signoff: hermes-1 — 2026-12-11
Status: ✅ ACCEPT
Notes: I verified all ten agreed fixes, all 26 modal-screen dispositions, and the round 05 scope against base 47f0215, candidate 210bfc5, PDS.md, FINAL.md, and ASD-STE100. Each replacement matches the base meaning, adds no rule, parses as valid Markdown, and meets STE100 limits. Three rows that round 04 marked same now receive agreed fixes: design-check-104 (permission), design-check-271 (unique-approximation scope), and tracker-118 (preference). All 26 modal groups and all round 05 checks are present. In cycle 4 fix-up, append the new flag T1 ALL design-check-102..design-check-104 to rule-maps/restriction-screen.md after C89 changes Each to A. Also keep the historical 195 rows in rule-maps/restriction-screen.md and regenerate all three affected manifests with npm run manifest:addons.
