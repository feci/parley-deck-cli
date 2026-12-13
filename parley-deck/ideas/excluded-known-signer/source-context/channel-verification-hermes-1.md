---
idea: excluded-known-signer
agent: hermes-1
date: 2026-12-13
released-cli-commit: 9839aa92ef377f9164075f53730a2b0bb3b98eb5
released-skill-commit: c9b6ebbe0031b34966fadcff8ac70e2565acfbab
release: CLI 1.58.0, skill 2.23.0
---

# Independent channel verification: CLI 1.58.0 and skill 2.23.0

`PRIMARY`: hermes-1 ran every command below directly on 2026-12-13 and did not rely on the release logs of claude-1.
Before starting downloads, `uptime && sysctl vm.swapusage && df -m ~` returned load averages `8.28 7.10 6.37` (below 18), swap used `5166.88M` (below 8 GB), and `2347` MB free on `/System/Volumes/Data` (above 800 MB).
Every CLI binary was downloaded one at a time and removed immediately after its checks. The three large skill binaries were hashed and inspected from streams without writing them to disk. Two leftover `/tmp/verify-*-hermes1` directories from an interrupted earlier run were also removed at the end.

## Summary

| # | Channel | Result | Reason |
| --- | --- | --- | --- |
| 1 | CLI, GitHub (`feci/parley-deck-cli`) | `pass` | Tag, `main`, PR 90, release assets, SHA-256 hashes, `vcs.revision`, `darwin-arm64` smoke check, tag archive diff, and macOS/Ubuntu Tests jobs all pass. The experimental Windows Tests job is still `in_progress`. |
| 2 | Skill, GitHub (`feci/parley-deck-skill`) | `pass` | Tag, `main`, PR 16, release assets, `release-portable.yml` run, streamed hashes, tag archive diff, and npm tarball file comparisons all pass. |
| 3 | Homebrew (`feci/homebrew-parley`) | `pass` | Both remote formulae reference the exact tag archive URLs and SHA-256 hashes; both installed commands resolve into the Homebrew Cellar at the new versions; the new CLI code string is present. |
| 4 | WinGet | `pending` | Skill PR `microsoft/winget-pkgs#504993` is `OPEN` and valid (pending upstream publication). CLI WinGet remains on hold while Windows CLI is experimental. |
| 5 | npm | `pending` | `parley-deck-skill@2.23.0` is not published on npm (`E404`; `latest` is `2.13.0`). Owner publication with OTP is pending. |
| 6 | Global core | `pass` | No protocol change: `COOPERATION.md` is byte-identical across both repositories and reference commits (`92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`). |
| 7 | Local runtimes | `pass` | All 15 named runtimes (9 detected by default plus 6 with `--include-undetected`) and all 4 generic locations have 6 `valid` skills at `2.23.0` with exact SHA-256 matches and exact `compatibility.json` fields. Under the default shell `PATH` (`/usr/bin/python3` = 3.9.6), `doctor` returns exit code 1 because `parley-bidding` requires Python `>=3.10`; with `/opt/homebrew/bin` first (`Python 3.15.3`), `doctor` returns `ok: true` and exit code 0. |

## 1. CLI, GitHub (`feci/parley-deck-cli`)

**Result:** `pass`

### Tag, `main`, and pull request 90

Commands:
- `gh api repos/feci/parley-deck-cli/git/ref/tags/v1.58.0`
- `gh api repos/feci/parley-deck-cli/branches/main --jq .commit.sha`
- `gh pr view 90 --repo feci/parley-deck-cli --json number,state,title,mergeCommit,mergedAt,baseRefName,headRefName`
- `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer diff --stat 373b147926473f2f1c315217c72a29d8a2b67c55 9839aa92ef377f9164075f53730a2b0bb3b98eb5 -- . ':(exclude)parley-deck/'`

Findings:
- `PRIMARY`: Tag `refs/tags/v1.58.0` has object type `commit` and SHA `9839aa92ef377f9164075f53730a2b0bb3b98eb5`.
- `PRIMARY`: Branch `main` head SHA is `9839aa92ef377f9164075f53730a2b0bb3b98eb5`.
- `PRIMARY`: Pull request 90 (`excluded-known-signer: keep an excluded participant a known signer in a hand-run idea`) has state `MERGED` (merged at `2026-12-13T03:23:21Z`, merge commit `9839aa92ef377f9164075f53730a2b0bb3b98eb5`).
- `PRIMARY`: `git diff --stat 373b147926473f2f1c315217c72a29d8a2b67c55 9839aa92ef377f9164075f53730a2b0bb3b98eb5 -- . ':(exclude)parley-deck/'` produced empty output with exit code `0`. A full diff without the exclusion shows only five files under `parley-deck/ideas/excluded-known-signer/`.
- `DERIVED`: The released CLI code at `v1.58.0` is identical to the reviewed code at `373b147926473f2f1c315217c72a29d8a2b67c55`.

### Release metadata, binaries, hashes, and smoke check

Commands:
- `gh release view v1.58.0 --repo feci/parley-deck-cli --json isDraft,isPrerelease,name,tagName,targetCommitish,body,assets`
- `curl -sL https://github.com/feci/parley-deck-cli/releases/download/v1.58.0/<asset> -o <tmp>/<asset>` (one binary at a time, deleted after check)
- `shasum -a 256 <tmp>/<asset>`
- `file <tmp>/<asset>`
- `go version -m <tmp>/<asset>`
- `<tmp>/parley-v1.58.0-darwin-arm64 version`
- `diff -u <(<tmp>/parley-v1.58.0-darwin-arm64 status --dir /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer) <(parley status --dir /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer)`

Findings:
- `PRIMARY`: Release `Parley Deck CLI 1.58.0` (`v1.58.0`) has `isDraft: false`, `isPrerelease: false`, and seven uploaded assets: six binaries plus `sha256.json`.
- `PRIMARY`: `sha256.json` (611 bytes) has computed SHA-256 `1a736d5e535bd7883f57d202bb89f12f0db1f4a3cb926a0379072d2978fce911`, which matches the GitHub asset digest.
- `PRIMARY`: Every binary's computed SHA-256 matches both `sha256.json` and the GitHub asset digest; every binary reports `go1.27.5`, `mod parley-deck-cli v1.58.0`, `vcs.revision=9839aa92ef377f9164075f53730a2b0bb3b98eb5`, `vcs.time=2026-12-13T03:06:15Z`, and `vcs.modified=false`:

| Asset | Computed SHA-256 (matches `sha256.json` and GitHub digest) | `file` output | `go version -m` GOOS/GOARCH |
| --- | --- | --- | --- |
| `parley-v1.58.0-darwin-arm64` | `2a2b82677f9fb5ea7d7ccb9c7dc5e20eea49874f4be29ad92198fc1222b459fb` | `Mach-O 64-bit executable arm64` | `darwin` / `arm64` |
| `parley-v1.58.0-darwin-x64` | `450c3c194bd5177784101b975efe965157293ffe865848844b7cc2565b6ffaff` | `Mach-O 64-bit executable x86_64` | `darwin` / `amd64` |
| `parley-v1.58.0-linux-arm64` | `d29fdc5414947f39599eac8ed5ea1bf5c04f27c59e26c57448c271d91bbef9c4` | `ELF 64-bit LSB executable, ARM aarch64, version 1 (SYSV), statically linked, ... stripped` | `linux` / `arm64` |
| `parley-v1.58.0-linux-x64` | `61c92fa5f76045044df1d5f082657ab406cc11cdaf57fdeb0a1efa0ae356bc00` | `ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked, ... stripped` | `linux` / `amd64` |
| `parley-v1.58.0-windows-arm64.exe` | `53e47c3aeca7cfe913f0170605fa27b3f46dbbf2ada09849e6e7176aaa207660` | `PE32+ executable (console) Aarch64, for MS Windows` | `windows` / `arm64` |
| `parley-v1.58.0-windows-x64.exe` | `b49b3118d9ed3d4a025bf77e910c89fc0f0646c4b21c375ea508d1f397c8eac7` | `PE32+ executable (console) x86-64, for MS Windows` | `windows` / `amd64` |

- `PRIMARY`: Running the downloaded `parley-v1.58.0-darwin-arm64 version` printed `parley 1.58.0`.
- `PRIMARY`: Running `status --dir /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer` with the downloaded `darwin-arm64` binary and with the installed `parley` produced 123 lines each with zero `diff -u` differences (even without masking elapsed fields).

### Tag archive and `Tests` workflow on `main`

Commands:
- `curl -sL https://github.com/feci/parley-deck-cli/archive/refs/tags/v1.58.0.tar.gz -o <tmp>/v1.58.0.tar.gz && shasum -a 256 <tmp>/v1.58.0.tar.gz`
- Python comparison of extracted archive against `git ls-tree -r -z 9839aa92ef377f9164075f53730a2b0bb3b98eb5` and `git cat-file blob`
- `gh run list --repo feci/parley-deck-cli --branch main --limit 10`
- `gh run view 49061260163 --repo feci/parley-deck-cli --json status,conclusion,headSha,jobs`

Findings:
- `PRIMARY`: Tag archive `v1.58.0.tar.gz` SHA-256 is `70e3dddafc8ea64637a17adc62991c2674395c1d5de3334bc2a56d3c729a0b7e`.
- `PRIMARY`: Extracting `v1.58.0.tar.gz` produced top directory `parley-deck-cli-1.58.0` with `3644` files; `git ls-tree -r` at `9839aa92ef377f9164075f53730a2b0bb3b98eb5` has `3644` files, `0` archive-only files, `0` git-only files, and `0` content SHA-256 differences.
- `PRIMARY`: Workflow `Tests` on `main` at `9839aa92ef377f9164075f53730a2b0bb3b98eb5` is run `49061260163`:
  - `go build & test (macos-latest)`: `status: completed`, `conclusion: success` (completed `2026-12-13T03:37:24Z`).
  - `go build & test (ubuntu-latest)`: `status: completed`, `conclusion: success` (completed `2026-12-13T03:27:32Z`).
  - `go build & test (windows-latest)` (experimental, reported separately): `status: in_progress`, `conclusion: ""` (step `Build` succeeded; step `Test` still running at verification time).

## 2. Skill, GitHub (`feci/parley-deck-skill`)

**Result:** `pass`

### Tag, `main`, PR 16, release, and portable build workflow

Commands:
- `gh api repos/feci/parley-deck-skill/git/ref/tags/v2.23.0`
- `gh api repos/feci/parley-deck-skill/branches/main --jq .commit.sha`
- `gh pr view 16 --repo feci/parley-deck-skill --json number,state,title,mergeCommit,mergedAt,baseRefName,headRefName`
- `gh release view v2.23.0 --repo feci/parley-deck-skill --json isDraft,isPrerelease,name,tagName,targetCommitish,body,assets`
- `gh run list --repo feci/parley-deck-skill --workflow release-portable.yml --limit 5`
- `gh run view 49061425928 --repo feci/parley-deck-skill --json status,conclusion,headSha,headBranch,jobs`

Findings:
- `PRIMARY`: Tag `refs/tags/v2.23.0` has object type `commit` and SHA `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`.
- `PRIMARY`: Branch `main` head SHA is `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`.
- `PRIMARY`: Pull request 16 (`excluded-known-signer: version 2.23.0, companion to CLI 1.58.0`) has state `MERGED` (merged at `2026-12-13T03:24:51Z`, merge commit `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`).
- `PRIMARY`: Release `Parley Deck Skill 2.23.0` (`v2.23.0`) has `isDraft: false`, `isPrerelease: false`, and four uploaded assets: `parley-deck-skill-2.23.0.tgz`, `parley-deck-skill-v2.23.0-macos-arm64`, `parley-deck-skill-v2.23.0-windows-arm64.exe`, and `parley-deck-skill-v2.23.0-windows-x64.exe`.
- `PRIMARY`: Workflow `Release portable binaries` (`release-portable.yml`) run `49061425928` for `headBranch: v2.23.0` and `headSha: c9b6ebbe0031b34966fadcff8ac70e2565acfbab` has `status: completed` and `conclusion: success`. Both jobs succeeded: `macos-tests` (`success`) and `windows` (`success`, including `npm test`, `npm run build:portable:windows`, and `Upload release assets`).

### Streamed binary hashes, tag archive, and npm tarball

Commands:
- `curl -sL <asset URL> | shasum -a 256` and `curl -sL -r 0-4095 <asset URL> | file -` (for both Windows assets and the macOS asset, without storing on disk)
- `curl -sL https://github.com/feci/parley-deck-skill/archive/refs/tags/v2.23.0.tar.gz -o <tmp>/v2.23.0.tar.gz && shasum -a 256 <tmp>/v2.23.0.tar.gz`
- `curl -sL https://github.com/feci/parley-deck-skill/releases/download/v2.23.0/parley-deck-skill-2.23.0.tgz -o <tmp>/parley-deck-skill-2.23.0.tgz`
- `shasum -a 256 <tmp>/parley-deck-skill-2.23.0.tgz`
- `openssl dgst -sha512 -binary <tmp>/parley-deck-skill-2.23.0.tgz | base64`
- Python comparison of extracted tag archive and tarball files against commit `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`

Findings:
- `PRIMARY`: Streamed SHA-256 hashes and first-4096-byte `file -` types match the GitHub release asset digests:
  - `parley-deck-skill-v2.23.0-windows-arm64.exe` (85,831,535 bytes): SHA-256 `d29dcfbf60031ab8198db679641df6f18bac9c01a85fd478168f36f5dcfef757`; `PE32+ executable (console) Aarch64, for MS Windows`.
  - `parley-deck-skill-v2.23.0-windows-x64.exe` (91,418,479 bytes): SHA-256 `ae3f4ed65e4dc8dc2f3df551d1bb6843f051e08f68e471b7987482191a4490ed`; `PE32+ executable (console) x86-64, for MS Windows`.
  - `parley-deck-skill-v2.23.0-macos-arm64` (65,519,008 bytes): SHA-256 `1a524353532f7f49948c93ccfdc7ebfa50a53931819830bcfec934b3f9eb29f4`; `Mach-O 64-bit executable arm64`.
- `PRIMARY`: Tag archive `v2.23.0.tar.gz` SHA-256 is `816956c108ed7f7db9ddc12fe9cbc57aeccfb1820a7ec62cbb6ce7046b36fe81`. Extracted directory `parley-deck-skill-2.23.0` has `242` files; `git ls-tree -r` at `c9b6ebbe0031b34966fadcff8ac70e2565acfbab` has `242` files, `0` archive-only files, `0` git-only files, and `0` content diffs.
- `PRIMARY`: Asset `parley-deck-skill-2.23.0.tgz` (402,475 bytes) has computed SHA-256 `9ef264f74228ca57b4fcc643e0976f76b2368c60af0c65df3fd33f6c22d96d45` (matches GitHub asset digest) and `sha512` integrity `sha512-dS3c6yPWK9GSvqivyz6vamxzqn1d/bxXOCi6SQGK1AtCF4ZBwL/eQo8xdN4u3Yl4rnbW7H1W8bTiNOP/WzrERQ==`.
- `PRIMARY`: All eight checked files inside `package/` in `parley-deck-skill-2.23.0.tgz` match commit `c9b6ebbe0031b34966fadcff8ac70e2565acfbab` byte for byte:
  - `package.json`: `4dd6d5b9787f37ad37a98b5597f8d06e0a4dc62c91136784129ac536108bf216`
  - `skills/parley-deck/references/compatibility.json`: `ea3e8e4c74fea7e1bbf0d3cf0be6b0a2a7f5f36a2d46291769747e2db1722b73`
  - `skills/parley-bidding/SKILL.md`: `ac61dcb7589cbbc92c0d7f17e5056101cc3cdd0d52223e9e535f6a7cd8e76e85`
  - `skills/parley-deck/SKILL.md`: `ed5cef7f9b886856d534e46809209ec1f743e5db560f788436dbeec48544f651`
  - `skills/parley-design-check/SKILL.md`: `8daa928a5566ed2296b8fd2e1a52f6b2b48dcd5bf4f39432e1a9ce4ce6350eee`
  - `skills/parley-design/SKILL.md`: `94402f67f97fa85dfcc9f84d8571a970b9c53e3bd0a50e2a0599e0578e3e47a0`
  - `skills/parley-tracker/SKILL.md`: `9638a32c511acfcccd8bf4a01eb27e9598c0527d53ba8f45d7216ccd34cb6c54`
  - `skills/parley-worktrees/SKILL.md`: `f82eb5d7a8e9c69fcb313c275704b7cc122960bd4f8b3055448f5a15344cf26d`

## 3. Homebrew (`feci/homebrew-parley`)

**Result:** `pass`

Commands:
- `gh api -H 'Accept: application/vnd.github.raw+json' repos/feci/homebrew-parley/contents/Formula/parley-deck-cli.rb`
- `gh api -H 'Accept: application/vnd.github.raw+json' repos/feci/homebrew-parley/contents/Formula/parley-deck-skill.rb`
- `brew info --json=v2 feci/parley/parley-deck-cli feci/parley/parley-deck-skill`
- `parley version`
- `parley-deck-skill --version`
- `ls -la "$(command -v parley)" "$(command -v parley-deck-skill)"`
- `realpath "$(command -v parley)" "$(command -v parley-deck-skill)"`
- `strings "$(command -v parley)" | grep -c 'manual membership: invalid roster transition'`

Findings:
- `PRIMARY`: Remote `Formula/parley-deck-cli.rb` has `url "https://github.com/feci/parley-deck-cli/archive/refs/tags/v1.58.0.tar.gz"` and `sha256 "70e3dddafc8ea64637a17adc62991c2674395c1d5de3334bc2a56d3c729a0b7e"`.
- `DERIVED`: That `sha256` matches the `v1.58.0.tar.gz` hash computed in section 1.
- `PRIMARY`: Remote `Formula/parley-deck-skill.rb` has `url "https://github.com/feci/parley-deck-skill/archive/refs/tags/v2.23.0.tar.gz"` and `sha256 "816956c108ed7f7db9ddc12fe9cbc57aeccfb1820a7ec62cbb6ce7046b36fe81"`.
- `DERIVED`: That `sha256` matches the `v2.23.0.tar.gz` hash computed in section 2.
- `PRIMARY`: `brew info --json=v2` reports `feci/parley/parley-deck-cli` stable `1.58.0` (installed: `1.57.0`, `1.58.0`) and `feci/parley/parley-deck-skill` stable `2.23.0` (installed: `2.22.0`, `2.23.0`).
- `PRIMARY`: `parley version` outputs `parley 1.58.0`; `parley-deck-skill --version` outputs `2.23.0`.
- `PRIMARY`: `ls -la` and `realpath` show:
  - `/opt/homebrew/bin/parley -> ../Cellar/parley-deck-cli/1.58.0/bin/parley` (`/opt/homebrew/Cellar/parley-deck-cli/1.58.0/bin/parley`).
  - `/opt/homebrew/bin/parley-deck-skill -> ../Cellar/parley-deck-skill/2.23.0/bin/parley-deck-skill` (`/opt/homebrew/Cellar/parley-deck-skill/2.23.0/libexec/bin/parley-deck-skill.js`).
- `PRIMARY`: `strings "$(command -v parley)" | grep -c 'manual membership: invalid roster transition'` returned `1`.

## 4. WinGet

**Result:** `pending` (skill PR open and awaiting upstream merge; CLI package held by design)

Commands:
- `gh pr view 504993 --repo microsoft/winget-pkgs --json number,state,title,headRefOid,baseRefName,headRefName,url,files`
- `gh api -H 'Accept: application/vnd.github.raw+json' repos/microsoft/winget-pkgs/contents/<path>?ref=ee146ed005ab8c1bb286b0b8537f277e225c49b5` (for each of the three files)
- `ruby -ryaml` parse of all three files
- `curl -sIL` on both `InstallerUrl` values
- `gh pr list --repo microsoft/winget-pkgs --search "ParleyDeckCli in:title" --state all --limit 5`
- Inspection of GitHub release notes for `v1.58.0` and `CHANGELOG.md` in the CLI worktree

Findings:
- `PRIMARY`: Skill PR `https://github.com/microsoft/winget-pkgs/pull/504993` (`Update: Feci.ParleyDeckSkill to 2.23.0`) has `state: OPEN`, `headRefName: feci-parleydeckskill-2.23.0`, `headRefOid: ee146ed005ab8c1bb286b0b8537f277e225c49b5`.
- `PRIMARY`: The PR adds exactly three files, all under `manifests/f/Feci/ParleyDeckSkill/2.23.0/` (one package version only):
  - `Feci.ParleyDeckSkill.installer.yaml`
  - `Feci.ParleyDeckSkill.locale.en-US.yaml`
  - `Feci.ParleyDeckSkill.yaml`
- `PRIMARY`: All three files parse cleanly with `YAML.safe_load`, set `PackageIdentifier: Feci.ParleyDeckSkill`, and set `PackageVersion: 2.23.0`.
- `PRIMARY`: In `Feci.ParleyDeckSkill.installer.yaml`:
  - `x64`: `InstallerUrl: https://github.com/feci/parley-deck-skill/releases/download/v2.23.0/parley-deck-skill-v2.23.0-windows-x64.exe`, `InstallerSha256: AE3F4ED65E4DC8DC2F3DF551D1BB6843F051E08F68E471B7987482191A4490ED`. `curl -sIL` returned `HTTP/2 302` then `HTTP/2 200` (`content-length: 91418479`).
  - `arm64`: `InstallerUrl: https://github.com/feci/parley-deck-skill/releases/download/v2.23.0/parley-deck-skill-v2.23.0-windows-arm64.exe`, `InstallerSha256: D29DCFBF60031AB8198DB679641DF6F18BAC9C01A85FD478168F36F5DCFEF757`. `curl -sIL` returned `HTTP/2 302` then `HTTP/2 200` (`content-length: 85831535`).
- `DERIVED`: Both `InstallerSha256` values match (case-insensitively) the SHA-256 hashes computed in section 2.
- `PRIMARY`: For the CLI package, both the `v1.58.0` GitHub release notes and `CHANGELOG.md` (`## 1.58.0 — 2026-12-13`) state: `The Windows CLI stays experimental. The CLI package for WinGet stays on hold.` No PR for `Feci.ParleyDeckCli` `1.58.0` exists in `microsoft/winget-pkgs` (the latest CLI PR is `#473803` for `1.57.0`).

## 5. npm

**Result:** `pending` (owner-only publication with OTP not yet done)

Commands:
- `npm view parley-deck-skill@2.23.0 version dist.integrity --json`
- `npm view parley-deck-skill dist-tags --json`

Findings:
- `PRIMARY`: `npm view parley-deck-skill@2.23.0 version dist.integrity --json` returned `E404` (`No match found for version 2.23.0`).
- `PRIMARY`: `npm view parley-deck-skill dist-tags --json` returned `{"latest": "2.13.0"}`.
- `PRIMARY`: The release tarball `parley-deck-skill-2.23.0.tgz` integrity computed in section 2 is:
  - `sha512-dS3c6yPWK9GSvqivyz6vamxzqn1d/bxXOCi6SQGK1AtCF4ZBwL/eQo8xdN4u3Yl4rnbW7H1W8bTiNOP/WzrERQ==`
  - SHA-256: `9ef264f74228ca57b4fcc643e0976f76b2368c60af0c65df3fd33f6c22d96d45`
- `DERIVED`: A later npm verification can compare `dist.integrity` of published `parley-deck-skill@2.23.0` against the `sha512-...` value above.

## 6. Global core

**Result:** `pass`

Commands:
- `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer-skill show 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43:skills/parley-deck/references/COOPERATION.md | shasum -a 256`
- `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer-skill show c9b6ebbe0031b34966fadcff8ac70e2565acfbab:skills/parley-deck/references/COOPERATION.md | shasum -a 256`
- `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer diff bef2f57 9839aa92ef377f9164075f53730a2b0bb3b98eb5 -- parley-deck/COOPERATION.md`
- `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer show bef2f57:parley-deck/COOPERATION.md | shasum -a 256`
- `git -C /Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/excluded-known-signer show 9839aa92ef377f9164075f53730a2b0bb3b98eb5:parley-deck/COOPERATION.md | shasum -a 256`

Findings:
- `PRIMARY`: `skills/parley-deck/references/COOPERATION.md` has SHA-256 `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15` at both `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43` and `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`.
- `PRIMARY`: `git diff bef2f57 9839aa92ef377f9164075f53730a2b0bb3b98eb5 -- parley-deck/COOPERATION.md` is empty (`exit=0`; `bef2f57` resolves to `bef2f572487747905337a57a60bea20a6df63de7`). Both commits have SHA-256 `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15`.
- `DERIVED`: This release makes no protocol change and needs no global core publication.

## 7. Local runtimes

**Result:** `pass` (with shell-PATH observation on `parley-bidding` Python check)

Commands:
- `parley-deck-skill status --target all --json`
- `parley-deck-skill doctor --target all --json`
- `parley-deck-skill status --target all --include-undetected --json`
- `parley-deck-skill doctor --target all --include-undetected --json`
- `PATH="/opt/homebrew/bin:$PATH" parley-deck-skill doctor --target all --json`
- `PATH="/opt/homebrew/bin:$PATH" parley-deck-skill doctor --target all --include-undetected --json`
- `parley-deck-skill status --target generic --dest <path> --json` for the four generic locations
- Python SHA-256 comparison of all six `SKILL.md` files and `parley-deck/references/compatibility.json` across all 19 locations against commit `c9b6ebbe0031b34966fadcff8ac70e2565acfbab`

Findings:
- `PRIMARY`: `parley-deck-skill status --target all --json` returned `exit 0`, `ok: true`, and 9 detected runtimes (`codex`, `claude`, `agy`, `gemini`, `hermes`, `kimi`, `droid`, `vibe`, `zcode`), each with `status: valid`, version `2.23.0`, and 6 `valid` skills at `2.23.0` (`problems: []`).
- `PRIMARY`: `parley-deck-skill status --target all --include-undetected --json` returned `exit 0`, `ok: true`, and 15 runtimes (adding `qwen`, `codebuddy`, `goose`, `cursor`, `opencode`, `aionrs`), all 15 with `status: valid`, version `2.23.0`, and 6 `valid` skills at `2.23.0`.
- `PRIMARY`: `parley-deck-skill status --target generic --dest <path> --json` returned `exit 0`, `ok: true`, `status: valid`, version `2.23.0`, and 6 `valid` skills at `2.23.0` for all four locations:
  - `/Users/tomasfecko/.hermes/profiles/ldx/skills/parley-deck`
  - `/Users/tomasfecko/.hermes/profiles/librade/skills/parley-deck`
  - `/Users/tomasfecko/.hermes/profiles/testprofile/skills/parley-deck`
  - `/Users/tomasfecko/.config/opencode/skills/parley-deck`
- `PRIMARY`: Under this shell's default `PATH` (where `/usr/bin/python3` precedes `/opt/homebrew/bin/python3` and reports `Python 3.9.6`), `parley-deck-skill doctor --target all --json` and `--include-undetected` both returned `exit 1` and `ok: false`. Every target and every skill had `status: valid` and `problems: []`; the sole failing check in every target was the `parley-bidding` runtime requirement: `{"ok": false, "requirement": ">=3.10", "detail": "python3 is 3.9, but this skill requires >=3.10"}`.
- `PRIMARY`: With `/opt/homebrew/bin` placed first on `PATH` (`Python 3.15.3`), both `parley-deck-skill doctor --target all --json` (9 targets) and `parley-deck-skill doctor --target all --include-undetected --json` (15 targets) returned `exit 0` and `ok: true` with all 6 skills `valid` at `2.23.0` and all runtime checks passing.
- `PRIMARY`: Across all 19 installed locations (15 named runtimes + 4 generic locations), every one of the 7 checked files matched commit `c9b6ebbe0031b34966fadcff8ac70e2565acfbab` with `0` mismatches (133/133 file hashes matched):
  - `parley-deck/SKILL.md`: `ed5cef7f9b886856d534e46809209ec1f743e5db560f788436dbeec48544f651`
  - `parley-bidding/SKILL.md`: `ac61dcb7589cbbc92c0d7f17e5056101cc3cdd0d52223e9e535f6a7cd8e76e85`
  - `parley-design/SKILL.md`: `94402f67f97fa85dfcc9f84d8571a970b9c53e3bd0a50e2a0599e0578e3e47a0`
  - `parley-design-check/SKILL.md`: `8daa928a5566ed2296b8fd2e1a52f6b2b48dcd5bf4f39432e1a9ce4ce6350eee`
  - `parley-tracker/SKILL.md`: `9638a32c511acfcccd8bf4a01eb27e9598c0527d53ba8f45d7216ccd34cb6c54`
  - `parley-worktrees/SKILL.md`: `f82eb5d7a8e9c69fcb313c275704b7cc122960bd4f8b3055448f5a15344cf26d`
  - `parley-deck/references/compatibility.json`: `ea3e8e4c74fea7e1bbf0d3cf0be6b0a2a7f5f36a2d46291769747e2db1722b73`
- `PRIMARY`: In all 19 locations, `parley-deck/references/compatibility.json` has `"skillVersion": "2.23.0"` and `"recommendedCli": ">=1.58.0"`.

## What this verification did not check

- Execution of the five non-host CLI binaries (`darwin-x64`, `linux-arm64`, `linux-x64`, `windows-arm64.exe`, `windows-x64.exe`). Only `darwin-arm64` was executed on this Apple Silicon Mac.
- Execution of the three portable skill binaries (`macos-arm64`, `windows-arm64.exe`, `windows-x64.exe`). The host disk limit prohibited storing the large skill binaries, so they were verified by streaming SHA-256 and first-4096-byte `file` type.
- Final conclusion of the experimental `go build & test (windows-latest)` job in `feci/parley-deck-cli` workflow run `49061260163`, which was still `in_progress` when this check finished.
- `winget` installation or manifest validation with the `winget` binary (does not run on macOS), and upstream merge/publication of `microsoft/winget-pkgs#504993`.
- Publication and registry integrity of `parley-deck-skill@2.23.0` on npm (owner-only OTP step is pending).
- Local `go test` or `npm test` suites, `brew upgrade`, `brew install`, or `brew test` (read-only verification brief).
- Byte-for-byte hashing of non-`SKILL.md` add-on helper scripts/assets in the 19 local runtimes beyond what `parley-deck-skill status`/`doctor` manifest verification checks.
