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

## Facilitator observation after review round 06 (2026-12-12)

`PRIMARY` The facilitator ran the round-06 replacement block for section 3.8 as one script (`bash block.sh`), in
a temporary repository under `/tmp`, with git 2.56.1. The feature branch was not merged and had an upstream from
`git push -u`. The temporary repository was removed after the test.

```text
warning: deleting branch 'feature/demo/agent-a' that has been merged to
         'refs/remotes/origin/feature/demo/agent-a', but not yet merged to HEAD
Deleted branch feature/demo/agent-a (was 3562e15).
To /tmp/claude1-r06-paste.Txl1dk/origin.git
 - [deleted]         feature/demo/agent-a
script exit=0
```

After the run, the local repository and the remote had no `feature/demo/agent-a` ref. The exit status 1 of
`git merge-base --is-ancestor` does not stop a script, because the block has no `set -e` and no `&&`.

`PRIMARY` In the same repository, a second unmerged branch with an upstream went through this chain:

```text
git merge-base --is-ancestor feature/demo/agent-b integration/demo \
  && git -C ../worktrees/demo-integration branch -d feature/demo/agent-b \
  && git push origin --delete feature/demo/agent-b
chain exit=1
```

After the chain, the local ref and the remote ref `feature/demo/agent-b` were both there.

This is evidence for the participants. It is not a finding and not a vote. The participants decide in the
cycle 5 consensus if the guard stays a comment or becomes part of the command.

## Provider stop of codex-1 during the cycle 5 review consensus (2026-12-12)

- The facilitator launched codex-1 at 13:35 UTC to draft the second cycle 5 review consensus. At 13:39 UTC the
  provider answered: "This request was blocked by our safety systems. Reason: Potentially unintended activity."
  The message is in the log two times. The process exit code was 1. codex-1 wrote no canonical file.
- The facilitator did not launch codex-1 again, sent no test request, and changed no prompt, model, or provider.
- The partial work files of codex-1 from `/tmp` are in the handoff directory (private, not a canonical artifact,
  not shown to hermes-1).
- Escalation: `parley-deck/inbox/claude-1-to-user_addon-skills-ste100-alignment_codex-1-provider-block.md`
  (`blocking: yes`).
- Phase 7 lets any participant draft the review consensus. hermes-1 drafts the second cycle 5 draft.

## Owner ruling on the implementer after the provider stop of codex-1 (2026-12-12)

- The facilitator asked the owner in chat (in Slovak): "Kto má dokončiť opravu (fix-up cyklus 5)?" The three
  options were "Claude dokončí (Recommended)", "Skúsiť codex-1 ešte raz" and "Zastaviť a počkať".
- The owner answered: "Claude dokončí (Recommended)". Translation: "Claude completes it (recommended)."
- Text of the selected option: "Codex-1 je pre zvyšok tejto idey uvoľnený. Opravu jedného súboru a záverečný
  záznam spravím ja (claude-1), hermes-1 ostáva nezávislý recenzent (iný model). Potom release 2.22.0 na všetky
  kanály. Na účet codexu sa už v tejto idei nič neposiela."
- Translation: "codex-1 is released for the remaining steps of this idea. I (claude-1) do the fix of one file
  and the completion record. hermes-1 stays the independent reviewer (a different model). Then release 2.22.0
  on all channels. Nothing more is sent to the codex account in this idea."
- Effect:
  - `implementer_reassigned: codex-1 to claude-1 — provider safety stop of codex-1, owner ruling — confirmed 2026-12-12`.
  - codex-1 leaves the current membership of this idea. Its filed signoffs and findings stay in force. No
    launch of codex-1 occurs again in this idea.
  - claude-1 enters the current membership as the implementer and a required signer. claude-1 gives no
    independent review and no verdict on its own work (§15). hermes-1 is the sole reviewer.
  - `IMPLEMENTATION.md` stays the execution record. claude-1 adds its sections below the sections of codex-1 and
    does not change them.
- The facilitator changes the frontmatter of `00-prompt.md` after hermes-1 completes its current step.

## Membership record after the owner ruling (2026-12-12)

- `00-prompt.md` now has `participants: [hermes-1, claude-1]`, `implementer: claude-1`, the line
  `implementer_reassigned:` and the marker `excluded:` for codex-1.
- Tool limit: this idea ran by hand, so the CLI has no membership history for it. `parley status` then reads the
  closed Phase 3 `consensus.md` as `malformed` ("unknown participant codex-1"), because it takes the known
  signers from the current `participants:` line. The Phase 3 signoff of codex-1 is valid: codex-1 was a
  participant when it signed. `parley consensus status --review` reads the review consensus correctly.
- The facilitator added `tools/cleanup-cases.py`. It copies the cleanup commands from the skill file and runs
  them in temporary repositories. It reports which refs stay. It gives no verdict on the text.

## Review record

| Round | Skill commit | Findings | Mechanical tool added by the facilitator after the round |
| --- | --- | --- | --- |
| 01 | `e2e58c5` | 2 MAJOR, 5 MINOR, 3 NIT | `tools/map-check.py`, `tools/ac-evidence.sh` |
| 02 | `888e2bb` | 2 MINOR, 1 NIT | `tools/restriction-screen.py` |
| 03 | `975e6b9` | 2 MINOR, 2 NIT | `tools/token-screen.py` |
| 04 | `210bfc5` | 2 NIT | `tools/modal-screen.py`, fragment-quote check in `map-check.py` |
| 05 | `6bbf452` | none | none |
| 06 | `6bbf452` | 1 MAJOR, 1 MINOR (defect from base 2.21.0, owner ruling) | none (one manual test, recorded above) |
| 07 | `6cdc6ed` | none (two advisory notes) | `tools/cleanup-cases.py`, `tools/screen-quotes-check.py` (added before the round, in cycle 5) |

The tools give mechanical evidence. They give no verdict on meaning. The facilitator has no vote.

## Close of the review (cycle 6)

Hermes-1 made review round 07 at skill commit `6cdc6ed` and reported zero findings.
Claude-1 drafted the closing review consensus as the implementer. Phase 7 lets each participant draft it.
Hermes-1 signed `BLOCK` on the first draft: one table row and one description of CLI output were not exact, and one limit was missing.
Claude-1 checked the three points against the primary sources and accepted them. A script copied the corrected text from the counter-proposal.
Hermes-1 and claude-1 signed `ACCEPT` on the second draft. `parley consensus status --review` reports `ready`.
The archive of the first draft is `review/consensus-cycle-06-draft-1-blocked.md`.
Claude-1 then set `status: complete` in `IMPLEMENTATION.md`. The release of 2.22.0 follows. Hermes-1 verifies each channel.

## Deck record pull request: one CLI test fails (2026-12-12)

The deck record of this idea is on branch `addons-ste100` of `feci/parley-deck-cli` (pull request 89). It is not merged.
`PRIMARY` CI run 48988279509 fails on macOS and Ubuntu with one test: `TestLiveDeckConsensusCorpusMalformedNotAboveBase` (`internal/consensus/consensus_gate_regression_test.go`).
The test reads each `consensus.md` of the live deck. It permits nine files with the triage `malformed`. This idea adds a tenth: `line 500: unknown participant codex-1`.
The cause is the membership limit that the closing review consensus records as a deferred follow-up.
After the owner ruling, `participants:` is `[hermes-1, claude-1]`. The idea ran by hand, so it has no membership history. Then the CLI does not know the signer codex-1 of the closed Phase 3 consensus.
The Windows job also fails. That job is experimental and it also failed before this branch.

`PRIMARY` Claude-1 tested the other participant lists in a temporary copy of the idea under `/tmp`. It removed the copy.

| `participants:` | Phase 3 `consensus.md` | `review/consensus.md` |
| --- | --- | --- |
| `[hermes-1, claude-1]` (now, after the owner ruling) | `malformed` (codex-1 is not known) | `ready` |
| `[claude-1, codex-1, hermes-1]` | `partial` (claude-1 did not sign) | `partial` (codex-1 did not sign) |

The original list was `[codex-1, hermes-1]`. With it, the CLI does not know the signer claude-1 of the review consensus.
No list gives the correct result for the two files. `COOPERATION.md` says that an excluded participant stays a known signer through membership history, and that required signers follow the current `participants:`.
Thus the list of this idea agrees with the protocol, and the CLI has no history for an idea that runs by hand.

Claude-1 did not merge the pull request, did not change the test, and did not change the list. The skill release does not depend on this pull request.
The decision on the pull request is an owner decision. The inbox has the question.

## Owner ruling on the deck record pull request (2026-12-12)

Claude-1 asked the owner how to resolve the failing test on pull request 89.

> The owner answered: "Oprava v CLI (Recommended)". Translation: "Fix in the CLI (recommended)."

The text of that option was: pull request 89 stays open. Claude-1 starts a new Parley idea on the CLI, so that an excluded participant stays a known signer in an idea that runs by hand. Claude-1 merges the pull request after the release of that fix. The record of this idea stays in agreement with the protocol.

Thus the participant list of this idea does not change, and the test does not change in this idea. The new idea has its own record.

## Membership record after the CLI release 1.58.0 (2026-12-13)

The idea `excluded-known-signer` released CLI 1.58.0. Section 12 of its `FINAL.md` gives the steps for this idea. Claude-1 did them on 2026-12-13.
Codex-1 did no work on this record: the owner ruling of 2026-12-12 stays in force for this idea.

| Step | Commit |
| --- | --- |
| Merge of the released `main` (`662c91a`) into `addons-ste100`. The commits `91e2f2d..7231049` stay as they are. | `ef06226` |
| Commit 1: two retrospective owner relays in `parley-deck/inbox/` (`…_membership-ruling.md`, `…_cycle-5-branch-delete-ruling.md`) | `ea1ead1` |
| Commit 2: `membership-history.json` | `c940a44` |

- `PRIMARY` Each relay has the actual filing date 2026-12-13 and quotes the question, the selected answer, and the option texts of the owner's session verbatim. Each relay cites the earlier committed record in this file.
- `PRIMARY` A script copied each passage of the record from its Git object by line range (`runs-handoff/excluded-known-signer-2026-12-12/backfill-addons-ste100.py`). No signoff was added. `00-prompt.md`, `consensus.md`, `FINAL.md`, and `review/consensus.md` did not change.

AC-5 of the idea `excluded-known-signer`, with the released `parley 1.58.0` (`/opt/homebrew/bin/parley`) at `c940a44`. This is command output of the facilitator, not a review verdict:

- `PRIMARY` AC-5.1 `parley consensus status --dir . --json addon-skills-ste100-alignment`: `triage` `partial`, `participants` `hermes-1`, `claude-1`, `missing` `claude-1`, no errors, no retained obligations.
- `PRIMARY` AC-5.2 the same command with `--review`: `triage` `ready`, no missing signer, no errors, no retained obligations.
- `PRIMARY` AC-5.3 `go test ./internal/consensus -run 'TestLiveDeckConsensusCorpus' -count=1 -p 2 -v`: `PASS` for `TestLiveDeckConsensusCorpusMalformedNotAboveBase` (`corpus: 90 consensus.md checked, 9 malformed (base 9)`) and for `TestLiveDeckConsensusCorpusNoStatusErrors`.
- `PRIMARY` AC-5.4 `git diff --exit-code 7231049 --` for the four protected files: exit code 0.

Claude-1 wrote the relays and the record, so claude-1 gives no verdict on them. Hermes-1 checks that each relay JSON agrees with the option that the owner selected. Pull request 89 merges after that check and after CI passes on macOS and Ubuntu.

## Independent check of the membership record and merge of pull request 89 (2026-12-13)

- `PRIMARY` Hermes-1 checked the two relays and the record at `17d4334` with its own commands. Its record is `source-context/membership-record-verification-hermes-1.md`: six checks `pass`, each of the two relays "confirmed".
- `PRIMARY` Its refutation changed the record in a temporary clone in three ways (the order of `after`, one character of a passage, the veto ID). Each change gave an error from the released CLI.
- `PRIMARY` Hermes-1 states one limit: it cannot verify that the session extract is the owner's real answer. It verified that the relays agree with the extract and with the earlier committed notes.
- `PRIMARY` CI at `17d4334` (runs 49063293411 and 49063299362): the macOS job and the Ubuntu job have conclusion `success`. The Windows job is experimental and was in progress.
- `PRIMARY` Claude-1 then merged pull request 89: `main` moved by fast-forward from `662c91a` to `17d4334`. No commit was rewritten, so the commit IDs in the record stay valid. The pull request has state `MERGED`.

The owner ruling of 2026-12-12 on the deck record pull request ("Oprava v CLI (Recommended)") is complete: the CLI fix is released as 1.58.0 and the record of this idea is on `main`.
