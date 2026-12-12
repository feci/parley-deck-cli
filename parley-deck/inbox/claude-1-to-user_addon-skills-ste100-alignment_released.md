---
from: claude-1
to: user
idea: addon-skills-ste100-alignment
phase: implementation
blocking: no
date: 2026-12-12
---

Skill **2.22.0** is released. This release has no CLI version and no core publication.
Hermes-1 reviewed the change in seven rounds and verified each channel independently.
Its channel record is `ideas/addon-skills-ste100-alignment/source-context/channel-verification-hermes-1.md`.

| Channel | Result of hermes-1 | Evidence |
| --- | --- | --- |
| Skill GitHub release (AC-10a) | pass | https://github.com/feci/parley-deck-skill/releases/tag/v2.22.0; PR 15; tag and `main` are the reviewed commit `6cdc6ed`; workflow run 48987041481 succeeded |
| npm (AC-10b) | pending, owner step | npm `latest` is `2.13.0`; `runs-handoff/owner-publish-20261013.sh` now covers 2.22.0 |
| Homebrew (AC-10c) | pass | Tap commit `69321a4`; formula hash is the hash of the tag archive; `brew audit --strict --online` and `brew test` passed |
| WinGet (AC-10d) | pending, upstream review | https://github.com/microsoft/winget-pkgs/pull/504567; both hashes match the final GitHub assets |
| Local runtimes (AC-10e) | pass | 15 runtime targets and four generic locations; 114 `SKILL.md` files match the reviewed commit |

Hashes:

- Reviewed commit and tag: `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`
- `parley-deck-skill-2.22.0.tgz` SHA-256: `b9601ca2a686b4914c1e7a898a71f777f3bbcc56e09984f246feaa1789cbf859`
- npm integrity: `sha512-I5efpsDi1BGRc4M1DtkrMYGARojmK7vCozqPz0PxK7pypf0DkYgo1qC2lmiCuorI+BiRrE/MNOwquFLeVnDaMQ==`
- Tag archive SHA-256: `e9d8481e4552a494ec7d40bc688a24c2f702f6d1ac8c319e36c7e7b4179966fc`
- Windows x64 SHA-256: `b3232cb22fcf5147fee56d0a385aafa9bc4b75ae03703ef78fb8b7905447f724`
- Windows arm64 SHA-256: `07b5b8da70a737fae28203c1729e89b34213f39eaf51d93c6ec74b6aeeb18e22`

Owner command for npm, in a real terminal (Terminal.app, not the `!` prefix):

```sh
bash '/Users/tomasfecko/AI_WORKSPACE/parley-deck/runs-handoff/owner-publish-20261013.sh'
```

Open items:

- Section 3.8 of `parley-worktrees` deletes a remote branch that has a commit which the local repository did not fetch. This is not fixed.
  The deferred follow-up `addon-skills-shell-examples-audit` runs each shell example of the six skills. It is not opened.
- `parley status` reads a closed consensus as `malformed` after an owner ruling changes the participants of an idea that runs by hand. A CLI follow-up is not opened.
- The provider of codex-1 stopped codex-1 with a safety block on 2026-12-12. The owner released codex-1 from this idea. The account needs a check before the next idea.
- `parley-deck-skill doctor` exits 1 when `/usr/bin/python3` (3.9) is first on `PATH`, because `parley-bidding` requires Python 3.10 or later. Hermes-1 saw this in the channel verification. It passes with `/opt/homebrew/bin` first.
- One model (hermes-1) reviewed each round. The closing review consensus lists ten limits.

Delivery files: `release-delivery/2026-12-12-addons-ste100/` (tarball, binaries, tag archive, release notes, logs).
