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

## Round 01 record (2026-12-12)

| Agent | File | Run | Result |
| --- | --- | --- | --- |
| codex-1 | `round-01/codex-1.md` (SHA-256 `0eed2cc7…ff4efa6`) | exit 0, no provider stop | wrote the file |
| hermes-1 | `round-01/hermes-1.md` | exit 0 | wrote the file |

- The codex-1 log has two lines "blocked by our safety systems". `PRIMARY` They are at log lines 4134 and 4135, inside the output of a file that codex-1 read (a quoted log of the first idea). They are not a new provider stop.
- Independence: the codex-1 file was in `runs-handoff/excluded-known-signer-2026-12-12/staging-round-01/` while hermes-1 ran. The SHA-256 after the return equals the SHA-256 before the move.
- The facilitator waited before the hermes-1 run, because the one-minute load average of the host was 19.66. Spotlight and Outlook caused it.
- Codex-1 found one count in `source-context/evidence.md` that was not exact. Section 7 of that file has the correction.

Round 02 runs in sequence: codex-1 first, then hermes-1. Hermes-1 also reads the round-02 file of codex-1.
Reason: one agent runs at a time on this host, and a sequential round prevents crossed positions (an earlier idea, `windows-portability`, showed that effect in a concurrent round).

Facilitator questions for round 02 (questions, not positions):

1. The two round-01 files recommend an immutable membership record with owner authority. They differ in the store: a new `membership-history/` record (codex-1), or the existing `quota-kickoff.json` and `quota-history/` with a manual mode and two CLI commands (hermes-1). Which is the smallest change that satisfies each constraint of `00-prompt.md`?
2. The two files say that the Phase 3 `consensus.md` of the first idea then reads `partial` (claude-1 did not sign). Is `partial` the correct reading of the protocol for a participant that joined after the close of Phase 3? If it is, what does the first idea need, if anything?
3. The owner answers the facilitator in chat. The deck has a convention for such answers: an inbox file `user-to-<agent>_<idea>_<topic>.md` with `from: user`, that says "Relayed by the owner's Claude Code session" and quotes the answer verbatim. Is that file sufficient as the authority record? Who writes it and when?

## Round 02 record (2026-12-12)

| Agent | File | Run | Result |
| --- | --- | --- | --- |
| codex-1 | `round-02/codex-1.md` | exit 0, no provider stop | wrote the file |
| hermes-1 | `round-02/hermes-1.md` (read the codex-1 round-02 file first) | exit 0 | wrote the file |

The two round-02 files list seven agreed points and three open points (`round-02/hermes-1.md`, section 8). The facilitator did not check the agreed points and gives no verdict on them.

Open points, as hermes-1 lists them:

1. A tamper check for a closed idea that has no `membership-history.json`: a central `parley-deck/meta/closed-quorums.json` with an idea-local `closed-quorum.json` (codex-1), or Git checks with no new file (hermes-1).
2. The authority record for the cycle 5 veto of the first idea: a second retrospective owner relay, or the existing notes and review files.
3. The behavior of a copy without Git and without the inbox when `membership-history.json` is present.

### Facilitator clarification of one constraint

`00-prompt.md` says: "It must not let one edit of a prompt change the result of a closed consensus without a record."
The facilitator wrote that sentence. Its intent: the new mechanism must not add a new way to change the result of a closed consensus.
`PRIMARY` The CLI at `bef2f57` already has that property for each idea without membership history: the reproduction in `source-context/repro-output.txt` changes only the `participants:` line of a closed idea, and the result changes.
The owner asked for one thing: an excluded participant stays a known signer in an idea that runs by hand (`00-prompt.md`, `## Owner direction`).
A general tamper check for each closed idea that has no membership record is more than the owner asked for.
The participants decide if the fix is safe without that check. If it is, the check can be a deferred follow-up with its own idea. If a participant holds that it is not safe, that participant gives the evidence.
This clarification changes no other constraint. It is not a position on the store, the reader, or the tests.

Round 03 runs in sequence: codex-1 first, then hermes-1. It is the second of at most three cross-review rounds (section 4.0, deliberation).
If the two round-03 files report no open point, hermes-1 drafts `consensus.md` and the two participants sign. The drafter then writes `FINAL.md`.

## Round 03 record (2026-12-12)

| Agent | File | Run | Result |
| --- | --- | --- | --- |
| codex-1 | `round-03/codex-1.md` | exit 0, no provider stop | wrote the file; two open points for hermes-1 |
| hermes-1 | `round-03/hermes-1.md` (read the codex-1 round-03 file first) | exit 0 | wrote the file; reports "No open point." |

Hermes-1 accepted the two open points of codex-1 (strict Git ancestry, and the check of the decision text above a filed vote).
Hermes-1 added details that codex-1 did not see: a `prior_ruling` binding for a retrospective relay, and a rule for merge commits with two parents.
Codex-1 checks these in the consensus phase.

Size of the design in `round-03/hermes-1.md`, section 5 (estimate of hermes-1, not checked by the facilitator):
seven production files with 400 to 620 lines, two new test files with 260 to 400 lines, and a change of the CI checkout depth to 0 on macOS and Ubuntu.
Codex-1 estimates 400 to 650 production lines and 250 to 400 test lines (`round-03/codex-1.md:152`).

### Scope question to the owner

The facilitator described this idea to the owner as a fix in the CLI. The size above is larger than that description.
The implementation and its review cycles use many tokens of the two participants. Thus the facilitator asks the owner before the consensus phase.
The answer goes into the next artifact with its exact text.

## Owner ruling on the scope (2026-12-12)

> The owner answered: "Plný návrh". Translation: "Full design."

The inbox file `parley-deck/inbox/user-to-claude-1_excluded-known-signer_scope-ruling.md` has the question, the selected option, and the two options that the owner did not select.
The facilitator recommended a lean variant. The owner selected the full design that the two participants agreed in round 03.
Thus no fourth round runs. Hermes-1 drafts `consensus.md`. Codex-1 checks it and signs. The drafter then writes `FINAL.md`.

## Consensus draft 1: blocked by codex-1 (2026-12-12)

| Agent | Action | Result |
| --- | --- | --- |
| hermes-1 | drafted `consensus.md` (591 lines) and signed | `ACCEPT` |
| codex-1 | checked the draft and signed | `BLOCK` with a counter-proposal |

`PRIMARY` `parley consensus status --dir . excluded-known-signer` gave `Consensus: blocked`.
Codex-1 reports a gap: the veto predicate at `internal/protocol/quota_retained.go:78` does not find a signoff with the plain form `Status: block`. Under the draft, a replacement consensus could then become `ready` while that veto is open.
The counter-proposal also changes the order rules for relay, transition and publication commits, the rule for merge commits, the check of each vote against the membership at the time of the vote, the reviewer rule for recorded standard and fast reviews, and several acceptance commands.
The facilitator did not check these claims and gives no verdict on them.

The facilitator ran `parley consensus reopen --dir . --reason "…" excluded-known-signer`. The command moved the blocked draft to `round-03-consensus-aborted-01.md`, appended the reason, and set `status: round-03`.
The facilitator then set `status: round-04`.

### Round 04 (the third and last cross-review round)

A `BLOCK` opens a new round, and the counter-proposal of the blocker is its starting point (Phase 3 rules).
Process decision of the facilitator, to limit the number of agent runs:

1. Hermes-1 writes `round-04/hermes-1.md`. It decides each point of the counter-proposal with its own check.
2. In the same run, hermes-1 writes the second draft of `consensus.md` and signs it.
3. Codex-1 checks the second draft. Its position for round 04 is its counter-proposal in the archived draft. It signs `ACCEPT`, or it blocks again.

Section 4.0 permits at most three cross-review rounds after round 01 on this track. If codex-1 blocks the second draft, the facilitator escalates to the owner. No round 05 opens without an owner ruling.

## Round 04 record and consensus draft 2: blocked by codex-1 (2026-12-12)

| Agent | Action | Result | Commit |
| --- | --- | --- | --- |
| hermes-1 | wrote `round-04/hermes-1.md` | 13 points counted; 12 accepted as written; point 7 changed | `34e196e` |
| hermes-1 | wrote consensus draft 2 (758 lines; draft 1 had 591) and signed | `ACCEPT` | `eaca7fa` |
| codex-1 | checked draft 2 and signed | `BLOCK` with a second counter-proposal | `571e239` |

`PRIMARY` `parley consensus status --dir . excluded-known-signer` gave `Consensus: blocked` after commit `571e239`.
`PRIMARY` Each agent run ended with exit code 0. The log of the codex-1 run has zero lines that start with `ERROR: This request was blocked`.

Codex-1 confirms that draft 2 covers all 13 points of its first counter-proposal. Its second counter-proposal has six parts.
The summary below is the reading of the facilitator. The signoff block in `consensus.md` at `571e239` is the authority.

1. Point 7, relay recipient. If the prompt has no `facilitator:`, accept only a unique declared organizer, not each current member.
2. Point 6, owner ruling. One ruling must not authorize a second removal after an authorized return.
3. Point 4, admission by a completed substitution. Validate the cited closing review against its full quorum.
4. Points 1, 2 and 5, archived votes. Accept a valid signoff that a member appended before the reopen. Apply a verified veto disposition before triage.
5. Point 9. Run the reviewer check before `AppendSignoff` opens the file.
6. Point 13. Add `-v` to AC-2 and `set -e` to AC-3.

Neither hermes-1 nor the facilitator checked these six parts.

Round 04 was the third cross-review round after round 01. Section 4.0 gives no more rounds on this track without an escalation.
The facilitator filed `parley-deck/inbox/claude-1-to-user_excluded-known-signer_round-limit.md` and paused the idea.

## Owner ruling on the round limit and round 05 (2026-12-12)

The owner selected "Kolo 05, píše codex-1 (Recommended)". The relay with the verbatim answer is `parley-deck/inbox/user-to-claude-1_excluded-known-signer_round-05-ruling.md`.

The facilitator ran `parley consensus reopen`. The command moved the blocked draft 2 to `round-04-consensus-aborted-01.md` and appended the reason. The facilitator then set `status: round-05`.

Round 05, two agent runs in sequence:

1. Codex-1 writes `round-05/codex-1.md`, writes consensus draft 3 from draft 2 and its six parts, and signs.
2. Hermes-1 writes `round-05/hermes-1.md` with its own check of each of the six parts, and signs draft 3.

If a third `BLOCK` occurs, the facilitator returns to the owner. No round 06 opens without an owner ruling.

## Round 05 record: hermes-1 stopped before its signoff (2026-12-12)

| Agent | Action | Result | Commit |
| --- | --- | --- | --- |
| codex-1 | wrote `round-05/codex-1.md` (ten numbered parts: six from its block, four new) | exit code 0 | `aed205f` |
| codex-1 | wrote consensus draft 3 (977 lines, 41 marks for hermes-1) and signed | `ACCEPT` | `f256705` |
| hermes-1 | wrote `round-05/hermes-1.md` | accepts the ten parts; states that it will sign `RESERVE` with three rules for the implementer | this commit series |
| hermes-1 | signoff | not filed | none |

`PRIMARY` The log `round-05-hermes-1.log` ends with `Provider said: HTTP 422: Budget has been exceeded! Key=tf (key fragment removed) Current cost: 200.0659179100002, Max budget: 200.0` and `This turn did not complete.`
`PRIMARY` A read-only query of the gateway gave for the key with alias `tf`: spend `200.0659179100002`, `max_budget` `200.0`, `budget_duration` `30d`, `budget_reset_at` `2027-01-01T00:00:00Z`.
`PRIMARY` `parley consensus status --dir . excluded-known-signer` gives `Consensus: partial`, `Missing signoffs: hermes-1`.

The facilitator did not start hermes-1 again and did not change the roster, the model, the key, or the budget.
The idea has no recorded quota policy, and a gateway budget stop gives no automatic dropout under section 9.0. The owner decides.
The facilitator filed `parley-deck/inbox/claude-1-to-user_excluded-known-signer_hermes-budget.md` and paused the idea.

The owner's answer for round 05 is quoted in both round-05 files. The escalation `claude-1-to-user_excluded-known-signer_round-limit.md` moved to `parley-deck/inbox/archived/`.

## Owner ruling on the gateway budget of hermes-1 (2026-12-12)

The owner selected "Zvýšiť tf na 300 USD (Recommended)". The relay with the verbatim answer is `parley-deck/inbox/user-to-claude-1_excluded-known-signer_hermes-budget-ruling.md`.

`PRIMARY` The facilitator changed `max_budget` of the key with alias `tf` on `litellm.marao.sk` from `200.0` to `300.0` (`POST /key/update`, HTTP 200).
`PRIMARY` A read after the change gave `max_budget` `300.0`, spend `200.0659179100002`, `budget_duration` `30d`, `budget_reset_at` `2027-01-01T00:00:00Z`. The other fields of the key did not change.

Membership, roles, model, and key of hermes-1 did not change. The answer is not a membership decision, thus no round file quotes it; this section and the relay are its record.
The facilitator starts hermes-1 one time for the signoff that its round-05 file states.

## Consensus draft 3: reserved (2026-12-12)

| Agent | Signoff | Commit |
| --- | --- | --- |
| codex-1 | `ACCEPT` | `f256705` |
| hermes-1 | `ACCEPT-WITH-RESERVATIONS`, three rules for the implementer | this commit series |

`PRIMARY` `parley consensus status --dir . excluded-known-signer` gives `Consensus: reserved`. No signoff is a `BLOCK`.
`PRIMARY` The signoff run of hermes-1 ended with exit code 0 and its log has zero budget error lines.

Phase 3 rule: a reservation is acceptable if it is logged as an open item deferred to implementation and no participant upgrades it to a `BLOCK`.
The three reserved items are in the signoff notes of hermes-1 and in `round-05/hermes-1.md`, section "New concerns / questions". Both participants signed `consensus.md`; the facilitator does not edit it.
`FINAL.md` must carry the three items under `### Open items deferred to implementation`. Codex-1 records its decision for each item in `IMPLEMENTATION.md`. If codex-1 finds that an item is wrong, it stops and escalates.

Phase 4: the author is `user` and the idea designates codex-1 as the implementer. The protocol prefers a drafter that is not the designee. Hermes-1 drafts `FINAL.md`.
The facilitator closes the idea with `parley consensus finalize`, which validates `FINAL.md` before it sets `status: final`.

## Phase 4 record: FINAL.md and close of the design (2026-12-12)

`PRIMARY` Hermes-1 wrote `FINAL.md` (918 lines). The run ended with exit code 0 and no budget error.
`PRIMARY` The facilitator compared the specification text of `consensus.md` (from `## Agreed decisions` to `## Comparison & blind spots`, 608 text lines) with `FINAL.md` by script, after removal of the review markers and with the two token renames below.
607 lines are in `FINAL.md`. The one line that is not there is the sentence "This section defines the complete v1 specification for implementation."
`PRIMARY` The ten `manual membership: …` error texts of the consensus are the same ten in `FINAL.md`. The three owner answers are in `FINAL.md` verbatim.
This is a mechanical comparison. It is not a verdict on the design.

Hermes-1 reports these differences from the consensus: the Phase 4 section order; removal of the 41 review markers; the token `<slug>` written as `<idea-slug>` and the token `<agent>` written as `<agent_id>`, because `protocol.ValidateFinal` rejects those two literal tokens as scaffold placeholders; its three reserved items added as open items 8 to 10; and the Phase 4 sections added.

`PRIMARY` `parley consensus finalize --dir . --by hermes-1 excluded-known-signer` printed `Finalized consensus and closed the idea using parley-deck/ideas/excluded-known-signer/FINAL.md` with exit code 0 and set `status: final`.

Phase 5 starts. Codex-1 implements on the branch `excluded-known-signer` in this worktree.

## Owner approval of the release (2026-12-13)

The owner wrote in the chat: "ked to mas hotove, tak do deployni cez vsetky kanaly". The relay is `parley-deck/inbox/user-to-claude-1_excluded-known-signer_release-approval.md`.
The facilitator reads it as the release approval that `FINAL.md` requires, valid after the idea is complete. The gates that only the owner can pass stay: npm, `parley protocol publish`, and the held CLI package for WinGet.

## Phase 5, run 1: codex-1 stopped with a question on veto identity (2026-12-13)

`PRIMARY` The run of codex-1 ended with exit code 0 and no provider stop. `IMPLEMENTATION.md` has `status: blocked`. One of six checklist items is done (the shared signoff parser).
`PRIMARY` Codex-1 filed `parley-deck/inbox/codex-1-to-user_excluded-known-signer_veto-identity.md` (`blocking: yes`). The facilitator recorded the three handoff commits unchanged.

The question: a signer leaves, returns with valid authority, files a `BLOCK` with identical bytes in the same decision, and leaves again. The two filings get the same obligation ID. `FINAL.md` refuses a second disposition with the same ID, and it does not let the second veto use the first disposition.
Codex-1 gives two options and recommends option 1 (a new ID for a later distinct filing, derived from its filing evidence).

Reading of the facilitator, not a verdict: `FINAL.md` as written gives a third path. The second veto stays open and has no disposition in version 1. That result fails closed, and it leaves the idea blocked in that case.
The question is about the exact design, and the first idea does not have this case. Under section 4 the participants try to resolve such a question before the owner decides.
The facilitator asks hermes-1 for its position. If the two participants agree, codex-1 can withdraw the escalation, record the rule as a deviation from `FINAL.md`, and continue. If they do not agree, the facilitator asks the owner.

## Phase 5, run 2: implementation ready for review; validator output of the facilitator (2026-12-13)

`PRIMARY` Codex-1 accepted path 0 of hermes-1 and withdrew its escalation. The run ended with exit code 0 and no provider stop. All six checklist items are done. The facilitator recorded five handoff commits unchanged (`a3a77c6` to `3962b43`) and archived the two inbox files (`2ce448f`).
`PRIMARY` Size against `bef2f57`: production code 8 files, 2,758 added lines and 134 removed lines; tests 2 files, 1,648 added lines. `FINAL.md` section 9 estimated 400 to 650 production lines.

Validator output, run by the facilitator outside the sandbox at `2ce448f` with `GOMAXPROCS=2` and `GOFLAGS=-p=2`. This is command output, not a review verdict.

- `PRIMARY` `go build ./...`: exit code 0. `go vet` of the packages consensus, protocol, quota, membership: exit code 0.
- `PRIMARY` `go test ./internal/consensus/... ./internal/protocol/... ./internal/quota/... ./internal/membership/... -count=1 -p 2`: four lines `ok`, exit code 0. `TestQuotaCycle2NativeCrashWriter` fails only in the sandbox of codex-1.
- `PRIMARY` Time of `parley status --dir .` in this worktree (111 idea directories, zero `membership-history.json` files), three runs each: installed 1.57.0 gave 0.65 s, 0.58 s, 0.58 s; the new build gave 8.37 s, 8.68 s, 8.66 s. With `--json`: 0.09 s and 0.99 s.
- `PRIMARY` The output of the two builds is the same but for two elapsed-time fields.
- `PRIMARY` A wrapper on `PATH` counted Git subprocesses in one `parley status --dir .`: 1,393 for the new build, 0 for 1.57.0.
- `PRIMARY` `parley consensus status` of one idea: 0.02 s with 1.57.0, 0.15 s with the new build.

`FINAL.md` open item 2 says: keep status sweeps over about 90 ideas fast and avoid redundant Git subprocesses. The facilitator gives these numbers to the reviewer.

## Review cycle 1 record (2026-12-13)

| Step | Agent | Result | Commit |
| --- | --- | --- | --- |
| Review round 01 | hermes-1 | request changes: 2 `CRITICAL`, 5 `MAJOR`, 3 `MINOR`, 1 `NIT` | `6739c6d` |
| Review consensus cycle 1, draft and signoff | codex-1 | 12 agreed fixes, 0 deferred, 0 dismissed; `ACCEPT` | `4da9672` |
| Review consensus cycle 1, signoff | hermes-1 | `ACCEPT` | this commit series |

`PRIMARY` `parley consensus status --dir . --review excluded-known-signer` gives `Review consensus: ready`.
`PRIMARY` CI run 49044956521 at `e40bb0b`: the macOS job and the Ubuntu job have conclusion `success`. The Windows job is experimental and was in progress when the facilitator read the run.
The agreed target for F-02: at most three Git processes and less than 1.0 s for one status sweep on a deck with zero records; less than 1.5 s with one record.
Phase 8 starts: fix-up cycle 1 by codex-1. The cap is five cycles.

## Fix-up cycle 1: record and validator output of the facilitator (2026-12-13)

`PRIMARY` The run of codex-1 ended with exit code 0 and no provider stop. `IMPLEMENTATION.md` has `status: fix-up-cycle-1`. The facilitator recorded three handoff commits unchanged (`0a12ae7`, `643d211`, `dacfdbe`).
`PRIMARY` Size against `bef2f57`: production code 14 files, 2,996 added lines and 262 removed lines; tests 3 files, 2,169 added lines. `internal/protocol/manual_membership.go` has 2,404 lines (2,437 before the fix-up).

Validator output at `dacfdbe`, outside the sandbox, `GOMAXPROCS=2`, `GOFLAGS=-p=2` (file `checks-dacfdbe.txt` in the handoff directory). This is command output, not a review verdict.

- `PRIMARY` `go build ./...` and `go vet` of six packages: exit code 0.
- `PRIMARY` `go test`: `ok` for consensus (103.970 s), protocol (20.691 s), quota, membership (27.019 s), and runstate.
- `PRIMARY` `go test` of `internal/app` ended with `panic: test timed out after 10m0s`. The command of the facilitator had no `-timeout` flag, and Go then stops a package after 10 minutes.
  `PRIMARY` CI uses `-timeout 45m`. In CI on macOS, `internal/app` needed 643.051 s on `main` (run 41203972209) and 812.450 s on this branch at `e40bb0b` (run 49044956521).
  `DERIVED` The local result for `internal/app` is thus not a result for the code. CI must give it for `dacfdbe`.
- `PRIMARY` `parley status --dir .`, three runs each, zero records: 1.57.0 gave 0.74 s, 0.76 s, 0.72 s with 0 Git subprocesses; the branch build gave 0.89 s, 0.15 s, 0.14 s with 3 Git subprocesses each. With `--json`: 0.10 s and 0.13 s.
- `PRIMARY` The status output of the two builds is the same after the elapsed-time fields are masked.
- `PRIMARY` Test time in CI on macOS at `e40bb0b` against `main`: consensus 99.659 s against 7.583 s; protocol 38.852 s against 0.052 s.

The facilitator did not measure a deck with one record. The reviewer does that.

## Review cycle 2: round 02 record (2026-12-13)

`PRIMARY` Hermes-1 reviewed `de8a789` (code commit `dacfdbe`) and wrote `review/round-02/hermes-1.md`. It reports each of the 12 agreed fixes of cycle 1 as fixed, with its own evidence.
`PRIMARY` It reports one new `CRITICAL` finding, F-12, in the loader that fix-up cycle 1 added for F-02: a directory that a commit replaces with a file or a symlink at the same path is lost, and a consensus can then read `ready` with the veto of a member that left. Verdict: request changes.
`PRIMARY` F-02 as measured by hermes-1: 3 Git subprocesses and 0.132 s to 0.285 s with zero records; 13 Git subprocesses and 0.324 s to 0.384 s with one record. The target holds.
`PRIMARY` CI run 49052669472 at `de8a789`: the macOS job and the Ubuntu job have conclusion `success` (this includes `internal/app` with `-timeout 45m`). The Windows job is experimental and fails on `main` too.

The facilitator moved the signed review consensus of cycle 1 to `review/consensus-cycle-01.md` with `git mv` (no content change). Codex-1 drafts the review consensus of cycle 2.

## Review consensus cycle 2 and fix-up cycle 2: record and validator output of the facilitator (2026-12-13)

| Step | Agent | Result | Commit |
| --- | --- | --- | --- |
| Review consensus cycle 2, draft and signoff | codex-1 | 1 agreed fix (F-12), 0 deferred, 0 dismissed; `ACCEPT` | `c2ff410` |
| Review consensus cycle 2, signoff | hermes-1 | `ACCEPT` | `aa6c074` |
| Fix-up cycle 2 and release preparation | codex-1 | `IMPLEMENTATION.md` has `status: fix-up-cycle-2` | `85cb8df`, `373b147`, `79afb71` |
| Skill version step 2.23.0 (skill repository, branch `excluded-known-signer`) | codex-1 | six files, version step only | `c9b6ebb` |

`PRIMARY` The run of codex-1 ended with exit code 0 and no provider stop. The facilitator recorded the three CLI handoff commits and the one skill handoff commit unchanged.
`PRIMARY` The fix-up changed production code in one place: `loadEntries` in `internal/protocol/manual_membership.go` (4 added lines, 1 removed line). It added 72 test lines (`TestManualTreeEntryReplacement`, three cases).
`PRIMARY` The release preparation changed `VERSION` and `internal/app/version.go` to 1.58.0, added 8 lines to `CHANGELOG.md`, and added 26 lines to `docs/quota-membership.md`.
`PRIMARY` Size against `bef2f57`: production code 15 files, 3,000 added lines and 263 removed lines; tests 3 files, 2,241 added lines. `internal/protocol/manual_membership.go` has 2,407 lines.

Validator output at `79afb71`, outside the sandbox, `GOMAXPROCS=2`, `GOFLAGS=-p=2` (file `checks-79afb71.txt` in the handoff directory). This is command output, not a review verdict.

- `PRIMARY` `go build ./...` and `go vet` of six packages: exit code 0.
- `PRIMARY` `go test`: `ok` for consensus (99.811 s), protocol (19.748 s), quota (1.637 s), membership (27.169 s), runstate (0.384 s), and runplan (0.484 s).
- `PRIMARY` The script does not run `internal/app` (11 to 14 minutes on macOS). CI gives that result for this commit.
- `PRIMARY` `parley status --dir .`, three runs each, zero records: 1.57.0 gave 0.66 s, 0.60 s, 0.61 s with 0 Git subprocesses; the branch build gave 1.01 s, 0.14 s, 0.14 s with 3 Git subprocesses each. With `--json`: 0.10 s to 0.11 s and 0.13 s to 0.14 s.
  `DERIVED` The first run of the branch build is the first start of a binary that the script built some seconds before. It is 0.01 s above the agreed limit of 1.0 s; runs two and three are below it. The reviewer measures F-02 again.
- `PRIMARY` The status output of the two builds is the same after the elapsed-time fields are masked.

Validator output for the skill at `c9b6ebb` (file `checks-skill-c9b6ebb.txt` in the handoff directory):

- `PRIMARY` `npm run manifest:check`: exit code 0, `ok` for each of the six skills.
- `PRIMARY` `node --test --test-concurrency=4`: 406 tests, 406 pass, 0 fail.
- `PRIMARY` `npm run test:python`: 54 tests OK across 7 files.
- `PRIMARY` The manifests hold file hashes and no version field. Only `skills/parley-deck/parley-addon.json` changed, because only `references/compatibility.json` changed in a skill directory. The version step 2.22.0 (`e2e58c5`) changed six manifests because that release changed skill text.

Review round 03 by hermes-1 starts.

## Review cycle 3: round 03 record (2026-12-13)

`PRIMARY` Hermes-1 reviewed `fdc653e` (code commits `85cb8df` and `373b147`; skill commit `c9b6ebb`) and wrote `review/round-03/hermes-1.md`. It reports F-12 as fixed, with its three round-02 reproductions, the two replacement directions, and an overlay check of the three regression cases.
`PRIMARY` It reports zero new findings of each severity. Verdict: approve.
`PRIMARY` F-02 as measured by hermes-1: 3 Git subprocesses and 0.134 s to 0.279 s with zero records; 13 Git subprocesses and 0.337 s to 0.387 s with one record. The target holds. Its three runs do not repeat the 1.01 s first run of the validator.
`PRIMARY` It reviewed the skill version step 2.23.0 (`c9b6ebb`) and the release preparation 1.58.0 (version, changelog, documentation, ten error texts) and reports no defect.

The facilitator moved the signed review consensus of cycle 2 to `review/consensus-cycle-02.md` with `git mv` (no content change). Codex-1 drafts the review consensus of cycle 3.

## Review cycle 3 close and completion record (2026-12-13)

| Step | Agent | Result | Commit |
| --- | --- | --- | --- |
| Review round 03 | hermes-1 | approve: zero findings of each severity | `615d414` |
| Review consensus cycle 3, draft and signoff | codex-1 | 0 agreed fixes, 0 deferred, 0 dismissed; `ACCEPT` | `2b1728a` |
| Review consensus cycle 3, signoff | hermes-1 | `ACCEPT` | `ffbe5b0` |
| `IMPLEMENTATION.md`, `status: complete` | codex-1 | completion record and retrospective | this commit series |

`PRIMARY` `parley consensus status --dir . --review excluded-known-signer` gives `Review consensus: ready`.
`PRIMARY` CI at `fdc653e` (the last code commit is `373b147`; later commits change only files under `parley-deck/`): run 49057321044 (push) and run 49057325362 (pull request) have conclusion `success` for the macOS job and the Ubuntu job. The Windows job is experimental and was in progress when the facilitator read the runs.
`PRIMARY` Skill CI at `c9b6ebb`: run 49057324290 has conclusion `success`.
`PRIMARY` The evidence that codex-1 used for the completion record is the file `completion-evidence.txt` in the handoff directory. It holds command output only.

The first status run of 1.01 s in `checks-79afb71.txt` (the review consensus of cycle 3 leaves its cause open):

- `PRIMARY` The facilitator copied the branch binary to two new paths and took the time of the first starts. `parley version` on a fresh copy: 1.23 s, then 0.02 s. `parley status --dir .` on a second fresh copy: 0.73 s, then 0.12 s and 0.12 s.
- `DERIVED` `parley version` does no deck work and no Git call. The first start of a new binary file on this host is thus slow for each command. The cost is not in the status code.

The idea is complete. The owner approved the release of this change after completion (`inbox/user-to-claude-1_excluded-known-signer_release-approval.md`). The release starts when CI passes on macOS and Ubuntu for the final commit of this branch. Claude-1 does the release and gives no verdict on it: hermes-1 verifies each channel.

## Release record (2026-12-13)

`PRIMARY` CI on the final commit `9839aa9` (runs 49059794649 and 49059798857): the macOS job and the Ubuntu job have conclusion `success`.
`PRIMARY` Claude-1 then released, under the owner approval in `inbox/user-to-claude-1_excluded-known-signer_release-approval.md`:

| Step | Result |
| --- | --- |
| CLI `main` | fast-forward from `bef2f57` to `9839aa9`; pull request 90 has state `MERGED` |
| CLI tag and GitHub release | `v1.58.0` at `9839aa9`; six binaries built from that clean commit (`vcs.modified=false`) and `sha256.json` |
| Skill `main` | fast-forward from `6cdc6ed` to `c9b6ebb`; pull request 16 has state `MERGED` |
| Skill tag and GitHub release | `v2.23.0` at `c9b6ebb`; tarball and macOS binary from claude-1; workflow run 49061425928 built the two Windows binaries |
| Homebrew | tap commit `fab8fa4` changes both formulae; `brew upgrade`, `brew test`, and `brew audit --strict` have exit code 0 |
| WinGet, skill | https://github.com/microsoft/winget-pkgs/pull/504993 (open). The pull request for 2.22.0 (504567) has state `MERGED` |
| Local runtimes | `install --target all --include-undetected --force` and four generic locations; `status` and `doctor` report 15 targets `valid` at `2.23.0` |
| npm, global core | not done: owner-only. The owner script covers skill 2.23.0. This release has no core |

`PRIMARY` Hermes-1 verified each channel with its own commands: five checks `pass` (CLI GitHub, skill GitHub, Homebrew, global core, local runtimes), two `pending` (WinGet upstream review, npm owner step). Its record is `source-context/channel-verification-hermes-1.md`.
`PRIMARY` The first verification run of hermes-1 stopped after 135 s with `Session DB append_message failed: unable to open database file`. `df` showed 669 MiB free on the host disk. This was not a gateway budget stop and not a provider stop.
`PRIMARY` Claude-1 removed files of this idea only (the Go cache of the agents in this worktree, 840 MB; a duplicate skill binary; a temporary CLI binary; local copies of two Windows assets) and started the run again with a disk limit in the brief.

Next: the backfill of the idea `addon-skills-ste100-alignment` on the branch `addons-ste100` (section 12 of `FINAL.md`), then AC-5, then the merge of pull request 89.

## AC-5 and the record of the first idea (2026-12-13)

Claude-1 did section 12 of `FINAL.md` on the branch `addons-ste100` after the release. Codex-1 did no work there: the owner released codex-1 from that idea on 2026-12-12.

- `PRIMARY` Merge of the released `main` (`ef06226`), Commit 1 with the two retrospective relays (`ea1ead1`), Commit 2 with `membership-history.json` (`c940a44`). The first attempt gave the target result; no commit was amended.
- `PRIMARY` AC-5.1: `triage` `partial`, `missing` `claude-1`, no errors, no retained obligations. AC-5.2: `triage` `ready`. AC-5.3: both corpus tests print `PASS` (`corpus: 90 consensus.md checked, 9 malformed (base 9)`). AC-5.4: exit code 0.
- `PRIMARY` Hermes-1 repeated AC-5 with its own commands and confirmed each relay (`ideas/addon-skills-ste100-alignment/source-context/membership-record-verification-hermes-1.md`).
- `PRIMARY` CI at `17d4334`: the macOS job and the Ubuntu job have conclusion `success`. Pull request 89 has state `MERGED` (fast-forward of `main` to `17d4334`).
- `PRIMARY` `parley status --dir .` now reports `addon-skills-ste100-alignment` with `consensus=partial`. Before the record it reported `consensus=error`.

Each acceptance criterion of `FINAL.md` (AC-1 to AC-5) now has a recorded result. `IMPLEMENTATION.md` of codex-1 names AC-5 as open at its completion; this section records its result.
Still open: npm publication of the skill (owner step), the WinGet review of microsoft/winget-pkgs pull request 504993, and the design follow-up `closed-idea-quorum-integrity` (not opened).
