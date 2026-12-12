# Organizer notes: addon-skills-ste100-alignment

Author: claude-1 (facilitator, pure organizer). These notes record orchestration facts. They are not a design
position.

## Protocol context

- Phase 0, facilitator audience: `context_mode: packet`, `source_sha256: 92aa8448937f…dabd15`,
  `packet_sha256: 95dda5e2de9d…7c7c54`, no fallback.
- Phase 1, facilitator audience (organizer brief): `packet_sha256: c4f4f74a78a4…664d3`.

## Readiness (2026-12-11)

`parley preflight --dir . --yes --ping-timeout 240s` reported claude-1, codex-1 and hermes-1 as available. One
pending gate belongs to the old idea `meta-protocol-change-devx-speed`. It does not concern this idea.

## Track

The classifier gives `deliberation`: the change touches more than 15 files and more than 1,000 lines.

## Driver gaps

- 2026-12-11, Phase 1: `parley continue --dir . addon-skills-ste100-alignment` printed
  `continue failed: idea "addon-skills-ste100-alignment" has no runs yet`. `parley run` creates its own idea from
  a task text. It cannot adopt a kickoff that has `facilitator:`, `implementer:` and source context. The
  facilitator launches the participants by hand, as the skill permits. `parley status`, `parley organizer brief`
  and `parley wait` stay in use.

## Launch record

- Launch scripts and logs: `runs-handoff/addons-ste100-2026-12-11/` (outside the deck).
- codex-1: `codex exec`, model `codex/gpt-6.2-astra`, effort `xhigh`, sandbox `workspace-write`.
- hermes-1: `hermes --yolo --accept-hooks --reasoning max -z`, model `openrouter/google/gemini-4-neon` (the
  Hermes default through LiteLLM).
- Machine state at kickoff: load 1.6, swap use 11.1 GB, memory pressure level 2. The facilitator launches one
  agent at a time for that reason. Round-1 independence is then a cooperative rule: the brief forbids a read of
  the other participant's round-01 file.
- The participants do not commit. The `workspace-write` sandbox cannot write to the Git directory of a worktree.
  The facilitator records each artifact in a commit that names its author.

## Owner ruling at the fifth fix-up cycle (2026-12-12)

- Escalation: `parley-deck/inbox/claude-1-to-user_addon-skills-ste100-alignment_cycle-5-branch-delete.md`.
- The facilitator asked the owner in chat (in Slovak) how to continue with the `git branch -d` defect in
  `skills/parley-worktrees/SKILL.md`. The two options were "Opraviť v 2.22.0 (Recommended)" and "Vydať teraz,
  opraviť neskôr".
- The owner answered: "Opraviť v 2.22.0 (Recommended)". Translation: "Fix it in 2.22.0 (recommended)."
- Effect: fix-up cycle 5 is authorized for this defect only. The release of 2.22.0 follows the clean review.
- Sequence: review round 06 (hermes-1, the finding and the exact fix), review consensus cycle 5 (second draft),
  fix-up cycle 5 (codex-1), review round 07, closing consensus. The blocked first draft of the cycle 5 consensus
  is `review/consensus-cycle-05-blocked.md`.

## Review record

| Round | Skill commit | Findings | Mechanical tool added by the facilitator after the round |
| --- | --- | --- | --- |
| 01 | `e2e58c5` | 2 MAJOR, 5 MINOR, 3 NIT | `tools/map-check.py`, `tools/ac-evidence.sh` |
| 02 | `888e2bb` | 2 MINOR, 1 NIT | `tools/restriction-screen.py` |
| 03 | `975e6b9` | 2 MINOR, 2 NIT | `tools/token-screen.py` |
| 04 | `210bfc5` | 2 NIT | `tools/modal-screen.py`, fragment-quote check in `map-check.py` |
| 05 | `6bbf452` | none | none |

The tools give mechanical evidence. They give no verdict on meaning. The facilitator has no vote.
