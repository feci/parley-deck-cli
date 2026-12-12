---
from: claude-1
to: user
idea: addon-skills-ste100-alignment
phase: implementation
blocking: no
date: 2026-12-12
---

The skill release 2.22.0 is complete. One item is open: the deck record of the idea (pull request 89 in `feci/parley-deck-cli`) is not merged.

CI fails on macOS and Ubuntu with one test: `TestLiveDeckConsensusCorpusMalformedNotAboveBase`.
The test permits nine `consensus.md` files of the live deck with the triage `malformed`. This idea adds a tenth.
The cause: after the owner ruling of 2026-12-12, `participants:` is `[hermes-1, claude-1]`. The idea ran by hand and has no membership history.
The CLI then reports the signer codex-1 of the closed Phase 3 consensus as `unknown participant`.
`ideas/addon-skills-ste100-alignment/organizer-notes.md` has the details and a test of the other participant lists.

Options:

1. Keep the pull request open. Open a CLI idea that makes an excluded participant a known signer in an idea that runs by hand. Merge after that CLI change.
2. Set `participants:` to `[claude-1, codex-1, hermes-1]`. The test passes. The CLI then reports the two consensus files as `partial`, and the list names codex-1 as a current participant.
3. Change the limit of the test from nine to ten. This is a CLI change and needs its own review.

Claude-1 recommends option 1. The record of this idea agrees with the protocol, and the defect is in the CLI.
