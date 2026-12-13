---
from: claude-1
to: user
idea: excluded-known-signer
phase: implementation
blocking: no
date: 2026-12-13
---

CLI **1.58.0** and skill **2.23.0** are released. This release has no protocol change and no core publication.
Codex-1 implemented the change. Hermes-1 reviewed it in three rounds and verified each channel independently.
Its channel record is `ideas/excluded-known-signer/source-context/channel-verification-hermes-1.md`. Claude-1 did the release and gives no verdict on it.

| Channel | Result of hermes-1 | Evidence |
| --- | --- | --- |
| CLI GitHub release | pass | https://github.com/feci/parley-deck-cli/releases/tag/v1.58.0; PR 90; tag and `main` are `9839aa9`; six binaries and `sha256.json`; each binary has `vcs.revision` `9839aa9` and `vcs.modified=false` |
| Skill GitHub release | pass | https://github.com/feci/parley-deck-skill/releases/tag/v2.23.0; PR 16; tag and `main` are the reviewed commit `c9b6ebb`; workflow run 49061425928 succeeded |
| Homebrew, both formulae | pass | Tap commit `fab8fa4`; each formula hash is the hash of its tag archive; `parley 1.58.0` and `parley-deck-skill 2.23.0` resolve into the Homebrew `Cellar` |
| WinGet, skill | pending, upstream review | https://github.com/microsoft/winget-pkgs/pull/504993; both hashes match the final GitHub assets |
| WinGet, CLI | on hold | The Windows CLI stays experimental |
| npm | pending, owner step | npm `latest` is `2.13.0`; `runs-handoff/owner-publish-20261013.sh` now covers 2.23.0 |
| Global core | pass (no publication) | `COOPERATION.md` has the same SHA-256 before and after the release |
| Local runtimes | pass | 15 runtime targets and four generic locations; 133 of 133 checked files match the released skill commit |

Hashes:

- Released CLI commit and tag: `9839aa92ef377f9164075f53730a2b0bb3b98eb5`. The last code commit that the closing review covers is `373b147926473f2f1c315217c72a29d8a2b67c55`.
- Released skill commit and tag: `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`
- CLI tag archive SHA-256: `70e3dddafc8ea64637a17adc62991c2674395c1d5de3334bc2a56d3c729a0b7e`
- Skill tag archive SHA-256: `816956c108ed7f7db9ddc12fe9cbc57aeccfb1820a7ec62cbb6ce7046b36fe81`
- `parley-deck-skill-2.23.0.tgz` SHA-256: `9ef264f74228ca57b4fcc643e0976f76b2368c60af0c65df3fd33f6c22d96d45`
- npm integrity: `sha512-dS3c6yPWK9GSvqivyz6vamxzqn1d/bxXOCi6SQGK1AtCF4ZBwL/eQo8xdN4u3Yl4rnbW7H1W8bTiNOP/WzrERQ==`
- Skill Windows x64 SHA-256: `ae3f4ed65e4dc8dc2f3df551d1bb6843f051e08f68e471b7987482191a4490ed`
- Skill Windows arm64 SHA-256: `d29dcfbf60031ab8198db679641df6f18bac9c01a85fd478168f36f5dcfef757`
- The SHA-256 values of the six CLI binaries are in the release asset `sha256.json`.

Validation: the workflow Tests passed on macOS and Ubuntu at the released commit `9839aa9` (runs 49059794649, 49059798857, and 49061260163 on `main`). The Windows job is experimental.

Owner command for npm, in a real terminal (Terminal.app, not the `!` prefix):

```sh
bash '/Users/tomasfecko/AI_WORKSPACE/parley-deck/runs-handoff/owner-publish-20261013.sh'
```

Open items:

- The record of the idea `addon-skills-ste100-alignment` (pull request 89): the two retrospective owner relays and `membership-history.json` come next, on the branch `addons-ste100` (section 12 of `FINAL.md`). The pull request merges after AC-5 and CI pass and hermes-1 confirms each relay.
- The production change has 3,000 added lines. The design estimate was 400 to 650 lines. `IMPLEMENTATION.md` gives the reasons.
- `closed-idea-quorum-integrity` stays a separate design follow-up. It is not opened.
- One model (hermes-1) reviewed each round. The review gives no Windows result for the new code.
- The first channel verification run of hermes-1 stopped after 135 s: the disk of the host was full and hermes-1 could not open its session database. Claude-1 freed space and started the run again. The second run verified the large skill binaries from a stream.
- `parley-deck-skill doctor` exits 1 when `/usr/bin/python3` (3.9) is first on `PATH`. It passes with `/opt/homebrew/bin` first. This is the same limit as in 2.22.0.

Delivery files: `release-delivery/2026-12-13-excluded-known-signer/` (CLI binaries, skill tarball, macOS skill binary, tag archives, release notes, logs).
