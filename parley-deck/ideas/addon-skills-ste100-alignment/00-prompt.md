---
idea: addon-skills-ste100-alignment
author: user
created: 2026-12-11
track: deliberation
facilitator: claude-1
participants: [hermes-1, claude-1]
implementer: claude-1
implementer_reassigned: codex-1 to claude-1 — provider safety stop of codex-1, owner ruling — confirmed 2026-12-12
excluded: [codex-1 — provider safety stop of codex-1, owner ruling — confirmed 2026-12-12]
roles:
  claude-1: implementer from fix-up cycle 5 (owner ruling of 2026-12-12); no review of its own work
  hermes-1: independent reviewer; STE100 rules and the rule-loss check
require_model_diversity: true
checks: cd ../addons-ste100-skill && npm test
status: final
---

## Problem / idea

The package `parley-deck-skill` 2.21.0 contains six skills. Only the core skill `parley-deck` contains the
ASD-STE100 rule. The five add-ons do not contain it: `parley-design`, `parley-design-check`, `parley-tracker`,
`parley-worktrees` and `parley-bidding`. The add-on texts are not in STE. Some add-on texts are also stale.

Bring the add-ons in line with the current protocol. Each add-on must tell the agent to write English output in
STE. Each add-on `SKILL.md` and each template must be in STE.

## Owner direction

The owner wrote on 2026-12-11:

> "prejdi vsetky parley skills, ci nepotrebuju update, parley design, tracker a vsetky ostatne, chcem aby sa tam
> pouzival ASD STE100 a podobne"

Translation: "Go through all the Parley skills and check whether they need an update: parley design, tracker and
all the others. I want ASD STE100 and similar things to be used there."

The facilitator audited the six skills and showed the result. The owner then selected the scope:

> "Pravidlo + prepis SKILL.md (Recommended)"

Translation: "The rule plus a rewrite of SKILL.md." The selected option had this text. Each add-on gets a binding
STE100 rule with exemptions. The tracker templates, the bidding templates and all five add-on `SKILL.md` files
are rewritten in STE. `PDS.md`, `RULES.md` and `WEB-ANNEX.md` stay, because a rewrite of `RULES.md` changes the
registry digest.

For "and similar things", the owner selected three items:

> "Opravy nálezov (Recommended), Väzba na §15 overovanie, Jadro menuje addony"

Translation: "Fixes of the findings, a link to §15 verification, the core names the add-ons." The owner did not
select the fourth item, "Ponytail a antislop pravidlá". That item waits for the idea `ponytail-protocol`.

The owner's standing rule applies: release on all channels when no owner question is open.

## Scope

1. **STE100 rule in each add-on.** Add a short binding rule to each of the five add-ons. The rule must apply
   also when the add-on is in use outside a Parley idea. Point to the working summary. State the exemptions.
   Decide the exemptions for product text: interface copy that `parley-design` specifies, and bid text for a buyer
   in the tender language. Keep the exemptions of Appendix B. Keep a documented working-language override.
2. **STE rewrite.** Rewrite these files in STE without the loss of a rule:
   - `skills/parley-design/SKILL.md`
   - `skills/parley-design-check/SKILL.md`
   - `skills/parley-tracker/SKILL.md` and `skills/parley-tracker/templates/{epic,story,subtask}.md`
   - `skills/parley-worktrees/SKILL.md`
   - `skills/parley-bidding/SKILL.md` and `skills/parley-bidding/assets/templates/*.md`
3. **Fixes of the audit findings.** See `source-context/audit-2026-12-11.md`, findings F1 to F7.
4. **Link to §15.** Each add-on that records evidence or a verdict must refer to §15 (verification integrity).
   Map the design evidence tiers T0 to T3 and the bidding proof levels P0 to P3 to the §15 provenance rules. Do
   not change the definitions of the tiers and levels.
5. **The core names the add-ons.** The core `skills/parley-deck/SKILL.md` must tell the facilitator when to load
   each add-on.
6. **Release.** Skill 2.22.0 on all channels, and a local installation into all runtimes.

## Constraints

- **No protocol change.** All three copies of `COOPERATION.md` stay byte-identical. This idea releases no CLI
  version and no core version. `recommendedCli` stays `>=1.57.0`.
- **Design registry.** `skills/parley-design/references/PDS.md`, `RULES.md` and `WEB-ANNEX.md` stay
  byte-identical. Their SHA-256 values are in `source-context/audit-2026-12-11.md`. The `registry-digest` does not
  change.
- **Design byte budget.** The four doctrine files have a binding total of 65,536 bytes. They use 65,360 bytes
  now. Thus `skills/parley-design/SKILL.md` can grow by 176 bytes at most. Do not raise a budget.
- **Core byte budget.** The core `SKILL.md` has 19,983 of 20,000 bytes. Do not raise the budget. Make room by
  compaction without the loss of a rule.
- **No rule loss.** Each rule, condition, number, command and warning of the old text must stay in the new text
  with the same technical meaning. The implementer records a rule map for each rewritten file: old rule, new
  location. The reviewer verifies the map against both versions.
- **Exempt spans stay exact.** Do not change code, commands, paths, identifiers, schema keys, frontmatter keys,
  required headings, verdict tokens or test-pinned strings. A fix of a finding is the only exception.
- **Trigger text.** Each frontmatter `description` selects the skill in a runtime. Keep its trigger words. Change
  a description only for finding F1, or when a sentence is false.
- **Tests.** `npm test` must pass in the skill worktree. The tracker templates must pass `validate` with exit 0.
  Regenerate each `parley-addon.json` with `npm run manifest:addons`.
- **Measure.** `source-context/ste-measure.py` is an advisory measure, not a gate. The target for each rewritten
  file is zero non-exempt sentences above 25 words and zero paragraphs above six sentences. Report each residual
  with its reason. The measure does not replace the review.
- **Machine load.** Run one heavy job at a time. Use at most four test workers. The facilitator launches one
  agent at a time.
- **Writing standard.** Write all artifacts of this idea in ASD-STE100 (Appendix B).

## Non-goals

- No rewrite of `PDS.md`, `RULES.md`, `WEB-ANNEX.md`, or the core references (`ROSTER_AND_PROTOCOL.md`,
  `HEADLESS_LAUNCH.md` and the others).
- No change to `COOPERATION.md`. A core note about worktrees or trackers is a separate protocol-change idea.
- No Ponytail rules and no antislop rules.
- No prose linter as a gate, and no dictionary checker.
- No tracker connector, and no new tool behavior in `validate.js`, `claim.js` or the bidding scripts.

## Workspace

- Deck (this repository): the CLI worktree `worktrees/addons-ste100`, branch `addons-ste100`, from origin/main
  `bef2f57`.
- Implementation: the skill worktree `worktrees/addons-ste100-skill`, branch `addons-ste100`, from origin/main
  `47f0215` (skill 2.21.0). It is a sibling directory of the deck worktree.
- The idea `ponytail-protocol` is open in other worktrees. Do not touch its worktrees or branches.
