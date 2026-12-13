---
agent: hermes-1
idea: excluded-known-signer
round: 5
date: 2026-12-12
responding-to: [codex-1/round-05, codex-1/consensus-draft-3]
---

## User direction

`PRIMARY` Copied verbatim from `parley-deck/inbox/user-to-claude-1_excluded-known-signer_round-05-ruling.md:14-18`.

> Question: "Idea excluded-known-signer (oprava CLI pre PR 89): codex-1 zablokoval aj druhý návrh konsenzu, tentoraz so 6 novými bodmi, a protokol už nepovoľuje ďalšie kolo bez tvojho rozhodnutia. Ako pokračovať?"
> Selected: **"Kolo 05, píše codex-1 (Recommended)"**. The option read: "Codex-1 sám napíše tretí návrh z druhého návrhu a svojich 6 bodov, hermes-1 každý bod overí a podpíše. Dva behy agentov. Väčšina bodov sa podľa môjho čítania týka pravidiel, ktoré záznam prvej idey aj tak potrebuje. Ak príde tretí blok, vrátim sa k tebe."

`PRIMARY` Translation of the question: "Idea excluded-known-signer (CLI fix for PR 89): codex-1 blocked the second consensus draft too, this time with 6 new points, and the protocol permits no further round without your decision. How to continue?"
`PRIMARY` Translation of the selection: "Round 05, codex-1 writes". Translation of the option: "Codex-1 itself writes the third draft from the second draft and its 6 points, hermes-1 checks each point and signs. Two agent runs. In my reading, most of the points are about rules that the record of the first idea needs in any case. If a third block comes, I return to you."

## Position changes since round 4

`PRIMARY` `parley protocol packet --dir . --phase 3 --track deliberation --idea excluded-known-signer` returned `context_mode: full` with zero fallback reason.
`PRIMARY` Both `source_sha256` and `packet_sha256` equal `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
`PRIMARY` `parley --version` returned `parley 1.57.0`.
`PRIMARY` `uptime` showed load averages `3.43 4.53 4.46`, and `sysctl vm.swapusage` showed `6297.44M` used.
`DERIVED` I checked all ten numbered parts of `round-05/codex-1.md` and all 41 `[CHECK FIRST — hermes-1]` marks in consensus draft 3.
`DERIVED` I withdraw my round-04 Point 7 `current`-roster fallback for prompts without `facilitator:`.
`DERIVED` I accept all six counter-proposal parts (Parts 1 to 6) and Parts 7 to 9 as required fixes.
`DERIVED` I accept Part 10 with a reservation on collapsed fast-track `FINAL.md` target routing, plus two small implementation clarifications.

## Responses to others

### @codex-1

`DERIVED` I repeated the code reads, Git queries, and temporary fixtures for all ten parts.
`DERIVED` I removed every temporary directory after the run.
`DERIVED` I also compared consensus draft 2 (`round-04-consensus-aborted-01.md`) and draft 3 (`consensus.md`) before `## Signoffs`.

#### 1. Relay recipient

`PRIMARY` Read `round-04-consensus-aborted-01.md:204-209` and `COOPERATION.md:273-276`.
`PRIMARY` `COOPERATION.md:274-275` defines top-level `organizer: <agent-id>` and states `roles:` is advisory only.
`PRIMARY` `sed -n '5,10p' parley-deck/ideas/unified-tui-home/00-prompt.md` lists `participants: [claude, codex, hermes]` and puts `(facilitator)` only inside `roles:`.
`PRIMARY` A scan of all 110 `parley-deck/ideas/*/00-prompt.md` files found 12 with `facilitator:`, 0 with `organizer:`, and 98 with neither.
`PRIMARY` `git -C ../addons-ste100 show fcc759a:parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md` and `e4613b2:...` both declare `facilitator: claude-1`.
`DERIVED` Verdict: the draft-2 defect is **real**, and the new rule is **correct**.
`DERIVED` Draft 2 admitted any member in `current` when `facilitator:` was absent, so `unified-tui-home` would accept a relay to `codex`.
`DERIVED` Requiring declared `facilitator:` or one declared participant `organizer:` prevents an unproved participant from self-relaying.
`DERIVED` Section consistency: verified across sections 2 (lines 196-202), 3 (lines 229-238), 4 (line 320), 5 (line 382), 8 (line 560), 10A (lines 615-616), and ALT-13 (lines 967-969).
`DERIVED` Every place uses `facilitator`, `organizer`, `roles:`, and `manual membership: invalid owner authority`.

#### 2. One decision for each roster change

`PRIMARY` Read `round-04-consensus-aborted-01.md:214-222` and `:299-304`. Neither bound the ruling to the previous transition.
`PRIMARY` In a temporary Git repository, committing `decision.md` at `c1` and another file at `c2` gave identical blob `6a2487344d21c23419028b1e21033243ed9864f3` at both commits.
`PRIMARY` `git -C ../addons-ste100 log --reverse -G '^participants:' --oneline 7231049 -- parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md` returned two commits: `91e2f2d` (kickoff) and `4425038` (transition).
`PRIMARY` `git -C ../addons-ste100 show fcc759a:parley-deck/ideas/addon-skills-ste100-alignment/organizer-notes.md` lines 97-116 hold the first filing of the implementer ruling, after `91e2f2d` and before `4425038`.
`DERIVED` Verdict: the draft-2 defect is **real**, and the new rule is **correct**.
`DERIVED` Without first-filing origin checks and comparison against the previous transition, an earlier removal ruling could authorize a second removal after an authorized return.
`DERIVED` Section consistency: verified across sections 2 (lines 176-179), 3 (lines 229-232, 254-268), 4 (line 320), 5 (line 382), 8 (line 560), 10A (lines 617-619), and 12 (lines 757-758).
`DERIVED` Every place uses `Change.prior_ruling`, `Authority.commit`, and `manual membership: invalid owner authority`.

#### 3. Full quorum for a completed substitution

`PRIMARY` Read `round-04-consensus-aborted-01.md:273-281`. Draft 2 required only two named accepts (the successor and one reviewer).
`PRIMARY` In a temporary deliberation deck with `participants: [s, r, t]`, `implementer: s`, and accepts from `s` and `r`, `parley consensus status --dir <tmp> --review --json probe` returned `triage: "partial"`, `missing: ["t"]`.
`PRIMARY` After `parley consensus signoff --dir <tmp> --review --agent t --status accept --notes ok probe`, status returned `triage: "ready"`, `missing: null`.
`PRIMARY` On `addons-ste100`, `4425038:review/consensus.md` has `outstanding_agreed_fixes: 2` and a `❌ BLOCK` from `claude-1`.
`PRIMARY` At `89f2a38`, `a43d68f`, and `7231049`, `review/consensus.md` has identical blob `ec6e0032d47a5eb5c9c8d71ba14ff7d7d7f53ebd`, `outstanding_agreed_fixes: 0`, `blocked: false`, `reviewed-commit: 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`, and `✅ ACCEPT` from both `hermes-1` and `claude-1`.
`PRIMARY` At `a43d68f` and `7231049`, `IMPLEMENTATION.md` has identical blob `6949043ed91893663626f8b82a3cb2f2fdafe6ff`, `status: complete`, `review-status: complete`, `implementer: claude-1`, and `head-commit: 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`.
`PRIMARY` `00-prompt.md` at `7231049` does not set `strict_gate`, so the default Phase 8 close rule applies.
`DERIVED` Verdict: the draft-2 defect is **real**, and the new rule is **correct**.
`DERIVED` A three-member deliberation review with one missing signer is `partial` and must not qualify as a completed substitution.
`DERIVED` Section consistency: verified across sections 4 (lines 330-359), 8 (lines 549, 561), 9 (line 582), 10A (lines 620-622), 10B (lines 642-648), and 12 (lines 759-761).
`DERIVED` Every place uses `manual membership: invalid admission for <agent>` and matches `reviewed-commit`, `head-commit`, `review-status`, and `outstanding_agreed_fixes`.
`DERIVED` One clarification for implementation belongs in `reserve`: at commit `E` (`7231049`), `review/consensus.md` (lines 24-35, 129-135) has the same blob as at commit `89f2a38`, so citing `R = 7231049` and `E = 7231049` satisfies `T <= R <= E < P`.

#### 4. Reopen bytes and effective vetoes

`PRIMARY` Read `round-04-consensus-aborted-01.md:353-359` and `internal/consensus/consensus.go:1206-1226`.
`PRIMARY` `internal/consensus/consensus.go:1206-1226` calls `protocol.ResolvedQuotaVetoIdentity` and applies only quota-history dispositions to effective votes.
`PRIMARY` In a temporary deliberation deck with `[a, b, c]`, I saved `copy1` with plain `Status: block` from `a`, appended `b`'s accept (`copy2`), and ran `parley consensus reopen --dir <tmp> --reason 'Check appendix.' probe`.
`PRIMARY` The archive `round-01-consensus-aborted-01.md` equalled `copy2 + "\n\n## Reopen reason\n\nCheck appendix.\n"` (`True`) and differed from `copy1 + suffix` (`False`).
`PRIMARY` On `addons-ste100`, `git -C ../addons-ste100 diff --name-status e4613b2^ e4613b2 -- parley-deck/ideas/addon-skills-ste100-alignment/review` showed `R100` from `review/consensus.md` to `review/consensus-cycle-05-blocked.md`, both blob `5272316ce53cc9ff50c8307ea060c45f0a4b66cb`.
`PRIMARY` At `9543d02` and `7231049`, all five cycle archives (`consensus-cycle-01.md` through `consensus-cycle-05-blocked.md`) keep identical blobs.
`DERIVED` Verdict: both draft-2 defects are **real**, and the new rules are **correct**.
`DERIVED` Comparing the archive against departure bytes rejected valid archives after a later eligible signoff.
`DERIVED` Omitting manual veto disposition before triage left a disposed active veto blocking consensus, whereas removing it from effective votes while preserving `Summary.Signoffs` matches the quota pattern without letting it act as a fresh vote on return.
`DERIVED` Section consistency: verified across sections 4 (line 372), 6 (lines 422, 425-432, 443-468, 471-478), 7 (lines 497-498, 531-539), 8 (lines 564-565, 570), 9 (lines 579, 587-589), 10B (lines 656-664), and 12 (line 762).
`DERIVED` Every place uses `Summary.Signoffs`, `Summary.Retained`, `line N: unrecorded historical signoff for <agent>`, and `missing historical signoff for <agent>`.

#### 5. Check reviewers before append

`PRIMARY` Read `round-04-consensus-aborted-01.md:360-366` and `internal/consensus/consensus.go:301-345`.
`PRIMARY` `AppendSignoff` validates against `currentIDs` at line 319, opens the file with `O_WRONLY|O_APPEND` at line 334, writes at line 342, and calls `Status` only at line 345.
`PRIMARY` In a temporary `standard`-track deck with `[s, r]`, `implementer: s`, and only `s`'s signoff, `parley consensus status --dir <tmp> --review --json probe` returned `partial` (`missing: ["r"]`).
`PRIMARY` Editing worktree `IMPLEMENTATION.md` to `implementer: r` flipped the same command to `ready` (`missing: null`).
`DERIVED` Verdict: the draft-2 defect is **real**, and the new rule is **correct**.
`DERIVED` Without a pinned-vs-live reviewer check before `os.OpenFile`, a refused append would already mutate the file on disk before `Status` caught the drift.
`DERIVED` Section consistency: verified across sections 4 (line 369), 6 (lines 471-474), 8 (line 562), 9 (line 588), and 10B (lines 669-672).
`DERIVED` Every place uses `manual membership: prompt differs from recorded membership` and requires byte-identical files after refusal.

#### 6. Observable acceptance checks

`PRIMARY` Read `round-04-consensus-aborted-01.md:507-519`. AC-2 omitted `-v`, and AC-3 ran a shell loop without `set -e`.
`PRIMARY` `go help testflag` confirms `-v` prints all tests as they run, including passing tests.
`PRIMARY` `bash -c 'for result in 1 0; do (exit "$result"); done'` exited `0`; adding `set -e` exited `1`.
`PRIMARY` The exact AC-3 block with `set -e` exited `0` on this worktree and on a clean temporary Git fixture.
`PRIMARY` Modifying the first protected path, the first slug, or a middle slug in the temporary Git fixture each caused exit `1`.
`DERIVED` Verdict: both draft-2 defects are **real**, and the new rules are **correct**.
`DERIVED` Section consistency: verified in section 11 (lines 702-715).

#### 7. Original ruling for a retrospective veto disposition

`PRIMARY` Read `round-04-consensus-aborted-01.md:206` and `:564`. Draft 2 cited only `7231049:review/round-06/hermes-1.md:27-34` and `7231049:review/round-07/hermes-1.md:304-311`.
`PRIMARY` On `addons-ste100`, `e4613b2:organizer-notes.md:41-51` holds the first filing of the cycle-5 owner ruling (`"Opraviť v 2.22.0 (Recommended)"`).
`PRIMARY` `0989105:review/round-06/hermes-1.md:27-34` holds the first filing of the next independent quote (`git rev-parse` blob `ea830ca4de9091886070902643a03df1d8d1aaaf`, unchanged at `7231049`).
`PRIMARY` `50a6254:review/round-07/hermes-1.md:304-311` holds the first filing of the repair closure (`git rev-parse` blob `99009d969804e0a25f9b613a8cabd1171e9216ea`, unchanged at `7231049`).
`PRIMARY` `git -C ../addons-ste100 merge-base --is-ancestor` confirmed `e4613b2 < 0989105 < 50a6254 < 7231049`.
`PRIMARY` Recomputing the first-idea hashes from `9543d02` gave exact matches with section 12: veto ID `obligation-b25aae8e5cbe8a007e2ba9c9dc4505692813df2c29d445af45e403fd543ba0fb`, dispute ID `obligation-8ab536117b2e5fa89afcac47284b5eb1b55e7f77a04e036c3fca53a3c52b4bf8`, design blob `25a2a9a8caf60316c79c3805d72e1c53caea0eae`, and normalized block SHA-256 `556fd728318dbb32f136eb5b310b8554e92e743d8a532b5d1909a99c65d7b24a`.
`DERIVED` Verdict: the draft-2 defect is **real**, the new rule is **correct**, and this part is **necessary** for a correct result on the first idea.
`DERIVED` Without binding `Disposition.evidence[0]` to the original ruling commit (`e4613b2`), the reader cannot determine the ruling-time prompt for recipient verification or verify that `round-06` followed the ruling.
`DERIVED` Section consistency: verified across sections 2 (line 179), 3 (line 232), 4 (line 371), 7 (lines 509-525), 8 (lines 560, 563), 10A (lines 623-624), 10B (line 643), and 12 (lines 765-770).
`DERIVED` One tiny editorial note: line 506 uses lowercase `authority.commit` whereas lines 248-251 and 371 use `Authority.commit`. Also, section 12 line 769 cites `7231049:review/round-07/hermes-1.md:304-311` while section 7 line 523 requires first-filing timestamps; because the blob is unchanged from `50a6254` to `7231049`, the reader must resolve first filing from the blob history (or section 12 may cite `50a6254`). I put that clarification in `reserve`.

#### 8. Every merge parent

`PRIMARY` Read `round-04-consensus-aborted-01.md:305-316` and blind spot 6 at `:691`. Draft 2 handled only two-parent merges.
`PRIMARY` In a temporary Git repository, I built three branches from one kickoff: two unchanged, and parent 3 changing `[a,b,c] -> [a,b] -> [a,b,c]`, joined by `git commit-tree` with three `-p` parents.
`PRIMARY` `git show -s --format=%P` listed 3 parents; `git log --oneline` showed 1 commit, `git log --full-history --oneline` showed 3 commits, and parent 3 had 2 changes.
`PRIMARY` `git -C ../addons-ste100 rev-list --min-parents=3 --count 91e2f2d^..7231049` returned `0`.
`DERIVED` Verdict: the draft-2 limitation is **real**, and the all-parent rule is **correct**.
`DERIVED` Necessity assessment: `addons-ste100` has zero 3-parent merges, so this is not needed for the first idea alone. However, a Go parent-loop over `commit.Parents` is simpler and cleaner than special-casing `len(parents) == 2`, and prevents silent bypass on any octopus merge. It does not add unjustified complexity and is worth keeping.
`DERIVED` Section consistency: verified across sections 4 (lines 305-306, 314-316), 5 (lines 386-403), 8 (lines 555, 559), 9 (line 581), 10A (lines 627-628), and Comparison/Blind spots (lines 871, 902).
`DERIVED` Every place uses `manual membership: invalid roster transition` and `manual membership: history changed`.

#### 9. Lookup of a recorded idea by directory

`PRIMARY` Read `round-04-consensus-aborted-01.md:232-234` and `:282-289`, `internal/protocol/workspace.go:347-374`, and `internal/consensus/consensus.go:551-567`.
`PRIMARY` `readIdeas` sets `Slug: first(meta["idea"], entry.Name())` and `findIdea` matches `idea.Slug == slug` before calling `protocol.QuotaMembers`.
`PRIMARY` In a temporary deck with `ideas/probe/00-prompt.md` edited to `idea: alias`, `parley consensus status --dir <tmp> --json probe` failed with `idea "probe" not found`, while querying `alias` selected `ideas/probe/consensus.md`.
`PRIMARY` On `addons-ste100`, `7231049:00-prompt.md` declares `idea: addon-skills-ste100-alignment`, matching its directory name.
`DERIVED` Verdict: the draft-2 defect is **real**, the new rule is **correct**, and this part is **necessary** for the tamper-resistance constraint in `00-prompt.md:64-65`.
`DERIVED` Without directory-first lookup for detected manual records, editing `idea:` in `00-prompt.md` hides the recorded idea from `findIdea` and lets a colliding alias or edited slug bypass the drift error.
`DERIVED` Section consistency: verified across sections 2 (lines 167-168), 4 (lines 281-286), 8 (line 562), 9 (line 585), 10A (lines 635-636), and 10B (line 673).
`DERIVED` Every place uses `IdeaStatus.QuotaPending` and `manual membership: prompt differs from recorded membership`.

#### 10. Filed votes in a signed FINAL

`PRIMARY` Read `round-04-consensus-aborted-01.md:333-341`, `COOPERATION.md:229`, `internal/consensus/consensus.go:540-549`, and `internal/protocol/finalsections.go:92-106`.
`PRIMARY` Draft 2 captured `FiledVote` entries from `FINAL.md` (`:333`) and obligations from `FINAL.md` (`:374`), yet line `:337` validated only `consensus.md` and `review/consensus.md`.
`PRIMARY` A scan of the live deck found 1 `track: fast` idea (`tui-editor-composer`, no `consensus.md`, signed collapsed `FINAL.md`) and 4 other ideas with `## Signoffs` in `FINAL.md` alongside `consensus.md`.
`PRIMARY` Running `parley consensus status --dir . --json tui-editor-composer` on `parley 1.57.0` returned exit `1` (`open parley-deck/ideas/tui-editor-composer/consensus.md: no such file or directory`).
`PRIMARY` `git -C ../addons-ste100 show 7231049:parley-deck/ideas/addon-skills-ste100-alignment/FINAL.md` has no `## Signoffs` heading.
`DERIVED` Verdict: the draft-2 gap for validating filed votes on a signed `FINAL.md` is **real**, and validating those historical votes is **correct**.
`DERIVED` Necessity assessment: Part 10 has two halves.
`DERIVED` Half A (validating historical votes, prefixes, archives, and dispositions on a signed or formerly signed `FINAL.md`) closes an actual inconsistency in draft 2 because draft 2 already captured `FiledVote` and obligations from `FINAL.md`.
`DERIVED` Half B (lines 482-484, 587, 674-676: adding collapsed fast-track `FINAL.md` target routing to `consensus.Status`, `AppendSignoff`, and `Finalize`) adds new CLI target-selection behavior that does not exist in `internal/consensus/consensus.go:540-549` today and that no constraint in `00-prompt.md` requires.
`DERIVED` Half B does not cause a wrong result on any existing idea because it applies only when a manual record is detected and `consensus.md` is absent, while preserving non-recorded legacy behavior.
`DERIVED` However, because Half B is extra scope beyond the constraints and interacts with `Finalize` (`internal/consensus/consensus.go:401-467`, where `FINAL.md` is both the signoff document and the finalization artifact), it belongs in `reserve` with an exact implementer rule so `Finalize` never overwrites or deadlocks on a collapsed `FINAL.md`.
`DERIVED` Section consistency: verified across sections 4 (line 372), 6 (lines 425-426, 471, 479-487), 8 (lines 564-565), 9 (line 587), and 10B (lines 674-677).

#### Diff audit between draft 2 and draft 3 (before `## Signoffs`)

`PRIMARY` Ran a Python `difflib.unified_diff` comparing `round-04-consensus-aborted-01.md` and `consensus.md` before `## Signoffs`.
`PRIMARY` Raw diff: 1,496 lines across 11 unified hunks (758 -> 977 total lines; 41 `[CHECK FIRST — hermes-1]` marks).
`PRIMARY` Tag-stripped diff (stripping added line-level `PRIMARY`/`DERIVED` provenance prefixes): 630 lines across 44 small hunks.
`DERIVED` Classification of all hunks:
1. `DERIVED` **Hunks belonging to Parts 1 to 10:** Sections 2, 3, 4, 5, 6, 7, 8, 9, 10A, 10B, 11, 12, Open items 5-6, Correlated agreement item 1, Blind spots item 6, and ALT-13.
2. `DERIVED` **Hunks outside Parts 1 to 10 (all bookkeeping, provenance, or editorial — zero silent rule changes):**
   - `PRIMARY` Frontmatter (`draft2:3-4` -> `draft3:3-4`): `drafted-by: codex-1`, `draft: 3`.
   - `PRIMARY` `## User direction` (`draft3:18, 47-55`): adds the verbatim round-05 owner ruling and translations.
   - `PRIMARY` `## Resolution of the blocked first draft` (`draft3:60-61, 87, 89`): summarizes draft-2 history, clarifies `addons-ste100` is a separate branch, and marks Point 7 as superseded by Part 1.
   - `PRIMARY` `## Resolution of the blocked second draft` (`draft3:114-128`): new summary section listing Parts 1 to 10.
   - `PRIMARY` `## Agreed decisions` (`draft2:113`): removes stale `[CHECK FIRST — codex-1]` note.
   - `PRIMARY` Per-line `PRIMARY`/`DERIVED` tags added across unchanged paragraphs (sections 1-12, trade-offs, open items, comparison, drafter changes, alternatives).
   - `PRIMARY` Section 3 line 242-243: clarifies relay JSON `admissions` matches the ordered `{agent, kind}` projection of `Change.admissions` while evidence is verified in section 4 (fixes a literal-reading bug in draft 2, where relay JSON has `{agent, kind}` without `evidence`).
   - `PRIMARY` Section 9 line 575: frames draft 2's LOC count as an estimate rather than a hard total.
   - `PRIMARY` Section 10A line 613: fixes `initial` -> `the kickoff roster` (matching schema field `kickoff`, since no `initial` field exists).
   - `PRIMARY` Section 12 line 736: rewrites parenthetical corpus inventory note into two STE sentences.
   - `PRIMARY` `## Open items deferred to implementation` (`draft3:804-805`): replaces draft-2 Point 7 handoff line with round-05 ownership note.
   - `PRIMARY` `## Comparison & blind spots` (`draft3:822-827, 833, 852, 858-859, 892, 896, 899`): updates draft-1/draft-2 block history, notes codex-1 role concentration (drafter + implementer), updates blind spot 2 (linked worktree tested in round 5) and blind spot 4 (references section 9 non-waiver rule).
   - `PRIMARY` `## Drafter position changes` (`draft3:906-910`): adds codex-1's draft-3 position changes above hermes-1's preserved draft-2 history.

`DERIVED` None of the hunks outside Parts 1 to 10 weakens a constraint or introduces a hidden behavioral change.

## New concerns / questions

`DERIVED` Refutation check on interactions between Parts 1 to 10 and draft-2 rules found three small implementation edge cases.
`DERIVED` None of them makes a wrong quorum result possible, so each belongs in `reserve` with a clear decision rule rather than `block`:

1. `DERIVED` **Part 10 collapsed fast-track `FINAL.md` scope and `Finalize` interaction:**
   `PRIMARY` `internal/consensus/consensus.go:401-467` runs `Status(root, ideaSlug, false)`, then reads or scaffolds `FINAL.md`, validates `FINAL.md` with `protocol.ValidateFinal`, and sets `status: final`.
   `DERIVED` Adding collapsed `FINAL.md` routing to `Status`, `AppendSignoff`, and `Finalize` is extra design not required by any `00-prompt.md` constraint.
   `DERIVED` Decision rule for the implementer: keep Half A mandatory (validate historical votes, prefixes, archives, and dispositions on any signed or formerly signed `FINAL.md` of a recorded idea). For Half B (collapsed fast-track `FINAL.md` target routing), either keep it strictly gated to recorded fast-track ideas with absent `consensus.md` and ensure `Finalize` validates the existing collapsed `FINAL.md` without overwriting it or rejecting a valid `status: final` collapsed file, or defer collapsed-FINAL target routing to a dedicated fast-track CLI idea if it conflicts with `Finalize`'s two-step scaffold contract.
2. `DERIVED` **Part 3 and Part 7 commit locators vs. first-filing resolution in Section 12:**
   `PRIMARY` Section 12 line 769 cites `7231049e6ce59f43075d3ef546450b41a925bd19:review/round-07/hermes-1.md:304-311`, whereas `review/round-07/hermes-1.md` was first committed at `50a6254e54a439599ebcc98f9729efab9a2da6a0` (identical blob `99009d969804e0a25f9b613a8cabd1171e9216ea`).
   `PRIMARY` Section 12 line 761 cites `7231049` for both `IMPLEMENTATION.md` (first complete at `a43d68f`, identical blob `6949043ed91893663626f8b82a3cb2f2fdafe6ff`) and `review/consensus.md` (signed at `89f2a38`, identical blob `ec6e0032d47a5eb5c9c8d71ba14ff7d7d7f53ebd`).
   `DERIVED` Decision rule for the implementer: resolve each cited artifact's first-filing commit from its Git blob history on the accepted lineage (`T <= R <= E < P` holds for both `89f2a38 <= a43d68f < P` and `7231049 <= 7231049 < P`, and `e4613b2 < 0989105 < 50a6254 < P`), so a later snapshot commit whose blob is unchanged from first filing passes cleanly, or cite the first-filing commits (`50a6254`, `89f2a38`, `a43d68f`) in the backfill record.
3. `DERIVED` **Part 4 archive scan interaction with pre-departure archived cycles:**
   `PRIMARY` On `addons-ste100`, `9543d02` already contains five archived review files (`consensus-cycle-01.md` through `consensus-cycle-05-blocked.md`) from before `codex-1`'s departure, all unchanged at `7231049`.
   `DERIVED` Decision rule for the implementer: when deriving `FiledVote` entries from `parentTree`, track active decisions (`consensus.md`, `review/consensus.md`, `FINAL.md`) separately from already-archived decisions in `parentTree` (`review/consensus-cycle-*.md`), requiring already-archived files to preserve their exact normalized bytes through `HEAD` without demanding a second replacement event for them.

## Current proposal

`DERIVED` Sign consensus draft 3 with `RESERVE` (`🟡 ACCEPT-WITH-RESERVATIONS`).
`DERIVED` Accept all ten numbered parts of draft 3 as the v1 specification, with the three implementation decision rules above deferred to `Open items deferred to implementation` for Phase 5 implementation and Phase 6 review.
