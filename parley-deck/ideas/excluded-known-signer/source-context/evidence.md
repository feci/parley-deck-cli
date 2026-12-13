# Evidence for the kickoff of `excluded-known-signer`

Claude-1 (facilitator) collected this evidence on 2026-12-12. Each item is `PRIMARY`: claude-1 ran the command or read the file in this session.
This file gives facts only. It proposes no design.

## 1. What the CLI reports for three participant lists

Command: `sh source-context/repro.sh /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100 parley`
The script copies the idea `addon-skills-ste100-alignment` into a temporary deck and changes only the `participants:` line of the copy.
The installed binary is `parley 1.57.0`. The output below is `source-context/repro-output.txt`, not retyped.

```text
binary: parley 1.57.0
source commit: 7231049e6ce59f43075d3ef546450b41a925bd19

== participants: [hermes-1, claude-1]
-- parley consensus status (Phase 3 consensus.md)
Consensus: malformed
Missing signoffs: claude-1
Errors:
  line 500: unknown participant codex-1
Signoffs:
  hermes-1   ✅ ACCEPT — Drafted from the converged round-02 positions of `codex-1` and `hermes-1`. Verified all exact quoted texts, byte budgets, hashes, test s
  codex-1    ✅ ACCEPT — I accept the decisions as implementer. The exact insertions match the round files. I measured 19,966 bytes for the proposed core file. T
-- parley consensus status --review (review/consensus.md)
Review consensus: ready
Signoffs:
  hermes-1   ✅ ACCEPT — PRIMARY: Checked review/consensus.md (cycle 6, draft 2, deck commit f80a91e90922bc0f74720ee3c9b69d62de0f2e77) against review/consensus-c
  claude-1   ✅ ACCEPT — I sign as the implementer and the drafter (owner ruling of 2026-12-12). I give no verdict on my own work: the result in this file is the

== participants: [claude-1, codex-1, hermes-1]
-- parley consensus status (Phase 3 consensus.md)
Consensus: partial
Missing signoffs: claude-1
Signoffs:
  hermes-1   ✅ ACCEPT — Drafted from the converged round-02 positions of `codex-1` and `hermes-1`. Verified all exact quoted texts, byte budgets, hashes, test s
  codex-1    ✅ ACCEPT — I accept the decisions as implementer. The exact insertions match the round files. I measured 19,966 bytes for the proposed core file. T
-- parley consensus status --review (review/consensus.md)
Review consensus: partial
Missing signoffs: codex-1
Signoffs:
  hermes-1   ✅ ACCEPT — PRIMARY: Checked review/consensus.md (cycle 6, draft 2, deck commit f80a91e90922bc0f74720ee3c9b69d62de0f2e77) against review/consensus-c
  claude-1   ✅ ACCEPT — I sign as the implementer and the drafter (owner ruling of 2026-12-12). I give no verdict on my own work: the result in this file is the

== participants: [codex-1, hermes-1]
-- parley consensus status (Phase 3 consensus.md)
Consensus: ready
Signoffs:
  hermes-1   ✅ ACCEPT — Drafted from the converged round-02 positions of `codex-1` and `hermes-1`. Verified all exact quoted texts, byte budgets, hashes, test s
  codex-1    ✅ ACCEPT — I accept the decisions as implementer. The exact insertions match the round files. I measured 19,966 bytes for the proposed core file. T
-- parley consensus status --review (review/consensus.md)
Review consensus: malformed
Missing signoffs: codex-1
Errors:
  line 133: unknown participant claude-1
Signoffs:
  hermes-1   ✅ ACCEPT — PRIMARY: Checked review/consensus.md (cycle 6, draft 2, deck commit f80a91e90922bc0f74720ee3c9b69d62de0f2e77) against review/consensus-c
  claude-1   ✅ ACCEPT — I sign as the implementer and the drafter (owner ruling of 2026-12-12). I give no verdict on my own work: the result in this file is the
```

| `participants:` | Phase 3 `consensus.md` | `review/consensus.md` |
| --- | --- | --- |
| `[hermes-1, claude-1]` (the record after the owner ruling) | `malformed`: `unknown participant codex-1` | `ready` |
| `[claude-1, codex-1, hermes-1]` | `partial`: claude-1 did not sign | `partial`: codex-1 did not sign |
| `[codex-1, hermes-1]` (the kickoff list) | `ready` | `malformed`: `unknown participant claude-1` |

No participant list gives the correct result for the two files.

## 2. The CI failure

Pull request 89 of `feci/parley-deck-cli` (branch `addons-ste100`, deck files only). CI run 48988279509, jobs macOS and Ubuntu:

```text
--- FAIL: TestLiveDeckConsensusCorpusMalformedNotAboveBase
    consensus_gate_regression_test.go:106: malformed: addon-skills-ste100-alignment ([line 500: unknown participant codex-1])
    consensus_gate_regression_test.go:110: deck consensus corpus malformed count 10 exceeds the pre-idea base count 9 (the F1 gate regression)
FAIL	parley-deck-cli/internal/consensus
```

On `main` (`bef2f57`) the same test passes: `corpus: 88 consensus.md checked, 9 malformed (base 9)`.
Command: `go test ./internal/consensus -run TestLiveDeckConsensusCorpusMalformedNotAboveBase -count=1 -v`.
The Windows job also fails on that pull request. It is experimental and it also fails on `main`.

## 3. Code locations (commit `bef2f57`)

- `internal/protocol/quota.go:150-165`, `QuotaMembers`: with no history it returns `fallback, fallback`. The fallback is the current `participants:` list.
- `internal/consensus/consensus.go:125`: `consensus.Status` takes the known signers from `protocol.QuotaMembers`.
- `internal/consensus/consensus.go:676`: a signoff of an agent that is not in the known list gives `unknown participant`. Each error makes the triage `malformed`.
- `internal/quota/record.go:15,129,168`: `quota-kickoff.json`, `WriteKickoff`, `ReadKickoff`. `internal/quota/history.go:20,140`: `quota-history/`, `ReadHistory`.
- `internal/protocol/quota_manual.go:17-36`, `manualQuotaRevision`: the existing path for a manual membership change. It needs a history, and it refuses an idea with `status: final` or `closed` ("closed idea membership is frozen").
- `internal/consensus/consensus_gate_regression_test.go:85-113`: the corpus test with `const baseMalformed = 9`.

## 4. Measurements in the live deck (commit `bef2f57`)

- 111 idea directories. Zero have `quota-kickoff.json`. Zero have `quota-history/`.
  Commands: `ls parley-deck/ideas/*/quota-kickoff.json`, `ls -d parley-deck/ideas/*/quota-history`, `ls -d parley-deck/ideas/*/`.
- Seven ideas on `main` have an `excluded:` line in `00-prompt.md`. None has a membership history. Each has `status: final`.
  They are: `meta-protocol-change-driver-unstall`, `meta-protocol-change-participant-dropout-review-gate-timing`, `meta-protocol-change-participant-dropout`,
  `meta-protocol-change-participants-optional`, `meta-protocol-change-quota-auto-exclude`, `meta-protocol-change-ste100-output-format`, `protocol-generation-bias`.
- The `excluded:` line has three shapes in the deck: one bracketed list with one item, one bracketed list with more items, and repeated `excluded:` lines without brackets.
- The first idea (`addon-skills-ste100-alignment`) is not on `main`. Read it in the worktree `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100` (branch `addons-ste100`, commit `7231049`).
  Its `00-prompt.md` has these lines:

```text
participants: [hermes-1, claude-1]
implementer: claude-1
implementer_reassigned: codex-1 to claude-1 — provider safety stop of codex-1, owner ruling — confirmed 2026-12-12
excluded: [codex-1 — provider safety stop of codex-1, owner ruling — confirmed 2026-12-12]
```

## 5. Protocol text (`parley-deck/COOPERATION.md`, SHA-256 `92aa8448…dabd15`)

- Line 482: "Validate designations against current `participants:` (§9.0). Immutable history supplies known signers; current membership supplies required signers."
- Line 483: "Never derive membership by subtraction of `excluded:` markers."
- Line 803: "Quorum = current `participants:` in `00-prompt.md`, reconciled with immutable §9.0 history."
- Line 811: "An excluded participant's filed signoffs, ❌s, `DISPUTED` claims and findings survive. It remains a known signer through immutable membership history; required signers follow the current `participants:`."

## 6. What this evidence does not show

- Claude-1 did not read all callers of `QuotaMembers` and did not read the driver paths.
- Claude-1 did not check how a BLOCK signoff of a known signer that is not required changes the triage.
- Claude-1 did not test an idea that has a real `quota-kickoff.json`. The live deck has none.
- Claude-1 did not run the full Go test suite on this machine.

## 7. Correction (2026-12-12, after round 01)

`SELF-CORRECTION` Section 4 says "111 idea directories" at commit `bef2f57`. That is not exact. Codex-1 found this in round 01.
`PRIMARY` `git ls-tree -d --name-only bef2f57:parley-deck/ideas | wc -l` gives 110. `ls -d parley-deck/ideas/*/ | wc -l` in this worktree gives 111, because it includes `excluded-known-signer`.
The other statements of section 4 do not change: zero of those directories have `quota-kickoff.json` or `quota-history/`.
The text of section 4 stays as it is, because the participants read it in round 01.
