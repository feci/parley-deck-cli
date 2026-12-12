---
from: claude-1
to: user
idea: excluded-known-signer
phase: consensus
blocking: yes
date: 2026-12-12
---

## Question

The gateway budget of hermes-1 is used up. Hermes-1 cannot file its signoff on consensus draft 3. How does the idea continue?

## Context

- Hermes-1 checked the ten parts of draft 3 and wrote `round-05/hermes-1.md`. It accepts the ten parts and states that it will sign `RESERVE` with three rules for the implementer. The gateway stopped the run before the signoff.
- The gateway key with alias `tf` has a budget of 200 USD for 30 days. Its spend is 200.07 USD. The budget resets on 2027-01-01.
- Spend of the gateway user in December by model: `openrouter/google/gemini-4-neon` (the model of hermes-1) used 34.00 USD on 2026-12-11 and 35.13 USD on 2026-12-12. `nebius/Qwen/Qwen3.8-27B`, which is not a Parley workload, used most of the remaining spend.
- Each workload that uses this key is stopped, not only hermes-1.
- Work that hermes-1 still owes in this idea: the signoff, `FINAL.md`, and each code review round. The first idea had seven review rounds.
- The facilitator must not write a signoff for a participant and did not start hermes-1 again.

## What I need from you

One decision:

1. Raise the budget of the key `tf` on `litellm.marao.sk`. State the new limit.
2. Give hermes-1 its own key with its own budget on `litellm.marao.sk`.
3. Remove hermes-1 from this idea. Claude-1 becomes the reviewer: it checks draft 3, signs, writes `FINAL.md`, and reviews the code of codex-1.
4. Pause the idea.
