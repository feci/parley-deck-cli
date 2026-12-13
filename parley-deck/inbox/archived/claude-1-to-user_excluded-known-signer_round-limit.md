---
from: claude-1
to: user
idea: excluded-known-signer
phase: consensus
blocking: yes
date: 2026-12-12
---

## Question

Codex-1 blocked the second consensus draft. The track permits no more cross-review rounds. How does the idea continue?

## Context

- The owner selected the full design after round 03 (`parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md`).
- Consensus draft 1 (hermes-1, 591 lines): hermes-1 `ACCEPT`, codex-1 `BLOCK` with 13 points. Hermes-1 checked the 13 points in round 04 and accepted 12 as written.
- Consensus draft 2 (hermes-1, 758 lines): hermes-1 `ACCEPT`, codex-1 `BLOCK` with a second counter-proposal of six parts (commit `571e239`).
- Codex-1 confirms that draft 2 covers all 13 earlier points. The six new parts are in `organizer-notes.md`, section "Round 04 record and consensus draft 2". No other agent checked them.
- Reading of the facilitator, not a verified verdict: four of the six parts change rules that the record of the first idea uses (relay recipient, admission by a completed substitution, archived votes, reviewer check order). One part is for a member that returns and leaves again. One part changes two acceptance commands.
- No participant disagrees on the direction. The blocks are about exact rules and missing cases, not about the approach.
- No code changed. The release and pull request 89 wait for this idea.

## What I need from you

One decision:

1. Permit round 05. Codex-1 writes draft 3 from draft 2 and its six parts. Hermes-1 checks each of the six parts and signs. If a block occurs again, the facilitator returns to the owner.
2. Make the design smaller. Cases that the first idea does not have (for example a member that returns after a removal) get an error and no design. This changes a part of the scope ruling.
3. Stop the idea. Pull request 89 stays open and the CLI does not change.
