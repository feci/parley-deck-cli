---
from: user
to: claude-1
idea: excluded-known-signer
phase: implementation
blocking: no
date: 2026-12-13
---

## Owner decision: release after completion

Relayed by the owner's Claude Code session. The owner wrote this message in the chat while codex-1 implemented `FINAL.md` (Phase 5). The owner's message, verbatim:

> ked to mas hotove, tak do deployni cez vsetky kanaly

Translation: "When you have it done, deploy it through all channels."

Reading of the facilitator:

- "Done" means that the idea is complete: implementation, review, each fix-up cycle, a review consensus with zero agreed fixes, and `IMPLEMENTATION.md` with `status: complete`.
- The message is the explicit owner approval that `FINAL.md` requires before a release tag, a binary build, or a publication of `parley-deck-skill` (section 1 and "Human gates").
- The approval is for this change only. It gives no approval to a different release.
- It does not remove a gate that only the owner can pass: the npm publication (one-time password), `parley protocol publish` (attended), and the CLI package for WinGet (held while the Windows CI job fails).
- An independent participant verifies each channel after the release.

Pull request 89: on 2026-12-12 the owner selected "Oprava v CLI (Recommended)". The text of that option said: "PR #89 ostane otvorený. Spustím novú Parley ideu na CLI: vylúčený účastník ostane známym podpisujúcim aj v ručne vedenej idei. Po vydaní opravy PR zlúčim. Záznam idey ostane v súlade s protokolom."
The facilitator reads that selection as the approval to merge pull request 89 after the release, when the conditions of `FINAL.md` section 12 hold.
