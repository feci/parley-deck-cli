# Organizer notes: excluded-known-signer

Facilitator: claude-1. These notes record facts and process decisions. They give no verdict on a participant artifact.

## Kickoff (2026-12-12)

- Origin: deferred follow-up of `addon-skills-ste100-alignment` (membership history for an idea that runs by hand), and the failing test on pull request 89.
- Owner rulings: quoted in `00-prompt.md` under `## Owner direction`.
- Track: `deliberation`. Reason: the change is in the consensus validator, which decides quorum and the close gate. On doubt the stricter track applies (section 4.0).
- Roster: claude-1 organizes, codex-1 implements, hermes-1 reviews (owner roles of 2026-11-24). Claude-1 is the facilitator and is not in `participants:`.
- Worktree: `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer`, branch `excluded-known-signer` from `origin/main` (`bef2f57`).
- The idea runs by hand: the facilitator starts one agent at a time. The host has high swap use.

## Readiness (section 9.0)

| Agent | Test | Result |
| --- | --- | --- |
| codex-1 | one prompt "reply PONG", read-only sandbox, 2026-12-12T16:39Z | `PONG`, exit 0 |
| hermes-1 | one prompt "reply PONG", 2026-12-12T16:45Z | `PONG`, exit 0 |

The owner approved exactly one readiness test of codex-1 after the provider stop of that day. The test passed.
Observation: the codex-1 log prints `Failed to refresh token: Your access token could not be refreshed. Please log out and sign in again.` several times. The request still completed.
If the provider stops codex-1 again, the facilitator does not repeat the request. Claude-1 then implements (owner ruling).

## Round-01 independence

The agents run one after the other in one worktree. To keep round 01 independent, the facilitator moves the first round-01 file to a staging directory
outside the worktree before the second agent starts. It puts the file back after the second agent finishes and compares the SHA-256 values.
