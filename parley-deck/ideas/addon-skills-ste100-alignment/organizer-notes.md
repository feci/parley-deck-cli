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
