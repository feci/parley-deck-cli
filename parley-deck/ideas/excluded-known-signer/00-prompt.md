---
idea: excluded-known-signer
author: user
created: 2026-12-12
track: deliberation
facilitator: claude-1
participants: [codex-1, hermes-1]
implementer: codex-1
roles:
  codex-1: implementer; membership history, consensus validator and tests
  hermes-1: independent reviewer; quorum integrity and refutation of the design
require_model_diversity: true
checks: go build ./... && go vet ./internal/consensus/... ./internal/protocol/... ./internal/quota/... && go test ./internal/consensus/... ./internal/protocol/... ./internal/quota/... -count=1 -p 2
status: round-05
---

## Problem / idea

The CLI does not know an excluded participant as a signer when an idea runs by hand.
Then it reports a closed and correct consensus as `malformed`.

The case that shows the defect is the idea `addon-skills-ste100-alignment` (branch `addons-ste100`, pull request 89 of `feci/parley-deck-cli`).

1. The facilitator created that idea by hand. It did not use `parley run`. Thus the idea has no `quota-kickoff.json` and no `quota-history/` directory.
2. The Phase 3 `consensus.md` has the signoffs of codex-1 and hermes-1. `participants:` was `[codex-1, hermes-1]`.
3. In fix-up cycle 5 the provider of codex-1 stopped codex-1. The owner released codex-1 from the idea and made claude-1 the implementer.
4. The facilitator changed the frontmatter to `participants: [hermes-1, claude-1]` and added an `excluded:` marker and an `implementer_reassigned:` marker for codex-1.
5. Now `parley consensus status --dir . addon-skills-ste100-alignment` prints `Consensus: malformed` and `line 500: unknown participant codex-1`.
6. CI then fails on macOS and Ubuntu. `TestLiveDeckConsensusCorpusMalformedNotAboveBase` permits nine `malformed` files in the live deck and finds ten.

`source-context/evidence.md` has the commands, the outputs, the code locations, and a table of what the CLI reports for each participant list.

The protocol already gives the rule. The CLI does not obey it for an idea without membership history (`parley-deck/COOPERATION.md:482-483,803,811`):

> Quorum = current `participants:` in `00-prompt.md`, reconciled with immutable §9.0 history.

> An excluded participant's filed signoffs, ❌s, `DISPUTED` claims and findings survive. It remains a known signer through immutable membership history; required signers follow the current `participants:`.

> Immutable history supplies known signers; current membership supplies required signers.
> Never derive membership by subtraction of `excluded:` markers.

The cause in the code: `protocol.QuotaMembers` returns the current `participants:` as the known signers when the idea has no history (`internal/protocol/quota.go:150-165`).
`consensus.Status` uses that list (`internal/consensus/consensus.go:125`), and `validateDocumentWithDecliners` reports each other signer as `unknown participant` (`internal/consensus/consensus.go:676`).

Find a design that lets the CLI read such an idea correctly. Each participant analyzes the problem independently in round 01.

## Owner direction

The owner answered two questions of the facilitator on 2026-12-12.

> Question: how to resolve the failing test on pull request 89. Answer: "Oprava v CLI (Recommended)".
> Translation: "Fix in the CLI (recommended)."

The text of that option: pull request 89 stays open. A new Parley idea on the CLI makes an excluded participant a known signer in an idea that runs by hand. The facilitator merges pull request 89 after the release of the fix. The record of the first idea stays in agreement with the protocol.

> Question: who implements the new idea, because the provider stopped codex-1 with a safety block earlier on that day. Answer: "Skúsiť codex-1".
> Translation: "Try codex-1."

The text of that option: the facilitator sends codex-1 one short readiness test. If codex-1 answers, it implements and hermes-1 reviews. If the provider blocks codex-1 again, the facilitator does not repeat the request and claude-1 implements.
Codex-1 answered `PONG` at 2026-12-12T16:39Z (`organizer-notes.md`).

## Constraints

- **Quorum integrity is the first constraint.** The change must not make a signer known when that agent was never a participant of the idea.
  It must not remove a required signer. It must not let one edit of a prompt change the result of a closed consensus without a record.
- Obey the three quoted protocol rules. Do not derive membership by subtraction of `excluded:` markers.
- An idea with `quota-kickoff.json` and `quota-history/` must behave as it does now. Show this with the existing tests.
- An idea without history and without an excluded signer must behave as it does now.
- Fail closed. If the record of an excluded signer is ambiguous or not complete, the CLI must not report `ready`.
- Do not change the limit of nine in `TestLiveDeckConsensusCorpusMalformedNotAboveBase`. Do not change that test to skip the idea.
- Do not edit the nine `consensus.md` files that are `malformed` on `main`. Do not edit a signed consensus of an idea.
- Target result for the first idea, on a branch that has its record: Phase 3 `consensus.md` is not `malformed`, the review consensus stays `ready`, and required signers stay `[hermes-1, claude-1]`.
  The record of that idea can get a new membership record, if the design needs one. It is not permitted to put codex-1 back in `participants:`.
- If the design needs a change of `COOPERATION.md`, say so in round 01. A protocol change needs a core release and the attended publication by the owner.
- Each claim about the code needs a command or a file and line (section 15). Write English output in ASD-STE100.
- Host limits: one heavy job at a time, at most four workers, and no full `go test ./...` on this machine. CI on GitHub runs the full suite on macOS and Ubuntu.
- The owner approves a release before it starts. A CLI release also ships the skill package.

## Non-goals

- No fix of the nine files that are `malformed` on `main`.
- No change of the automatic exclusion rules (`participant-failure-v1` to `v3`) and no change of role succession.
- No change to the Windows CI job. It is experimental.
- No work on the other deferred follow-up of the first idea (`addon-skills-shell-examples-audit`).
