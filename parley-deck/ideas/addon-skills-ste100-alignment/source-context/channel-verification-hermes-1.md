---
idea: addon-skills-ste100-alignment
agent: hermes-1
date: 2026-12-12
reviewed-commit: 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43
release: 2.22.0
---

# Independent channel verification of Parley Deck Skill 2.22.0

PRIMARY: I verified every channel independently on 2026-12-12 without reliance on claude-1 release logs.
PRIMARY: In `/Users/tomasfecko/AI_WORKSPACE/parley-deck/worktrees/addons-ste100-skill`, `git rev-parse HEAD` returned `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`.

## AC-10a — GitHub (`feci/parley-deck-skill`)

Result: `pass`

### Commands

```bash
gh api repos/feci/parley-deck-skill/git/ref/tags/v2.22.0
gh api repos/feci/parley-deck-skill/branches/main --jq .commit.sha
gh release view v2.22.0 --repo feci/parley-deck-skill --json isDraft,isPrerelease,name,tagName,targetCommitish,assets
gh api repos/feci/parley-deck-skill/releases/tags/v2.22.0 --jq '.assets[] | {name, size, digest, uploader: .uploader.login, updated_at}'
gh run list --repo feci/parley-deck-skill --workflow release-portable.yml --limit 5 --json databaseId,headSha,status,conclusion,event,displayTitle,headBranch,createdAt
gh run view 48987041481 --repo feci/parley-deck-skill --json databaseId,headSha,status,conclusion,event,displayTitle,jobs
gh release download v2.22.0 --repo feci/parley-deck-skill -p 'parley-deck-skill-v2.22.0-windows-x64.exe' -p 'parley-deck-skill-v2.22.0-windows-arm64.exe' -p 'parley-deck-skill-2.22.0.tgz' -D /tmp/hermes1-verify-2.22.0/assets
shasum -a 256 /tmp/hermes1-verify-2.22.0/assets/*
file /tmp/hermes1-verify-2.22.0/assets/*
echo "sha512-$(openssl dgst -sha512 -binary /tmp/hermes1-verify-2.22.0/assets/parley-deck-skill-2.22.0.tgz | openssl base64 -A)"
curl -sSL -o /tmp/hermes1-verify-2.22.0/v2.22.0.tar.gz https://github.com/feci/parley-deck-skill/archive/refs/tags/v2.22.0.tar.gz
shasum -a 256 /tmp/hermes1-verify-2.22.0/v2.22.0.tar.gz
diff -rq /tmp/hermes1-verify-2.22.0/tag-extract/parley-deck-skill-2.22.0 /tmp/hermes1-verify-2.22.0/git-extract
```

### Observed output and verification

- PRIMARY: `git/ref/tags/v2.22.0` returned `object.type: "commit"` and `object.sha: "6cdc6ed99831ffd4fbc27509a4663aff73d5ba43"`.
  That SHA matches the reviewed commit.
- PRIMARY: `branches/main` commit SHA is `6cdc6ed99831ffd4fbc27509a4663aff73d5ba43`.
- PRIMARY: Release `v2.22.0` has `name: "Parley Deck Skill 2.22.0"`, `isDraft: false`, and `isPrerelease: false`.
  It has `targetCommitish: "main"` and four uploaded assets.
- PRIMARY: Workflow `release-portable.yml` run `48987041481` (`event: "release"`, `headBranch: "v2.22.0"`) has `headSha: "6cdc6ed99831ffd4fbc27509a4663aff73d5ba43"`, `status: "completed"`, and `conclusion: "success"`.
  Both jobs succeeded: `macos-tests` (`150672802272`) and `windows` (`150673245034`).
- PRIMARY: The `windows` job ran `npm run build:portable:windows` and uploaded the output with `gh release upload "$TAG" dist/* --clobber`.
  GitHub reports `uploader: "github-actions[bot]"` and `updated_at: "2026-12-12T14:45:16Z"` for both Windows executables.
- PRIMARY: Downloaded asset digests match the GitHub API `digest` fields:
  - `parley-deck-skill-v2.22.0-windows-x64.exe` (91,418,476 bytes).
    SHA-256: `b3232cb22fcf5147fee56d0a385aafa9bc4b75ae03703ef78fb8b7905447f724`.
    `file`: `PE32+ executable (console) x86-64, for MS Windows`.
  - `parley-deck-skill-v2.22.0-windows-arm64.exe` (85,831,532 bytes).
    SHA-256: `07b5b8da70a737fae28203c1729e89b34213f39eaf51d93c6ec74b6aeeb18e22`.
    `file`: `PE32+ executable (console) Aarch64, for MS Windows`.
  - `parley-deck-skill-2.22.0.tgz` (402,475 bytes).
    SHA-256: `b9601ca2a686b4914c1e7a898a71f777f3bbcc56e09984f246feaa1789cbf859`.
    SRI integrity: `sha512-I5efpsDi1BGRc4M1DtkrMYGARojmK7vCozqPz0PxK7pypf0DkYgo1qC2lmiCuorI+BiRrE/MNOwquFLeVnDaMQ==`.
    `file`: `gzip compressed data, max compression, original size modulo 2^32 1534976`.
  - GitHub API also lists `parley-deck-skill-v2.22.0-macos-arm64` (65,518,976 bytes, `uploader: "feci"`).
    Its reported digest is `sha256:e0d08c5c6690b2b4dac2760342fca70037a85d3efabd58993c78f70d4f2e4d00`.
- PRIMARY: Tag archive `https://github.com/feci/parley-deck-skill/archive/refs/tags/v2.22.0.tar.gz` has SHA-256 `e9d8481e4552a494ec7d40bc688a24c2f702f6d1ac8c319e36c7e7b4179966fc`.
  `diff -rq` between the extracted tag archive (242 files) and `git archive 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43` (242 files) returned zero differences.
- PRIMARY: All six `SKILL.md` files inside `parley-deck-skill-2.22.0.tgz` match `git show 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43:skills/<skill>/SKILL.md` by SHA-256:
  - `parley-deck`: `ed5cef7f9b886856d534e46809209ec1f743e5db560f788436dbeec48544f651`
  - `parley-bidding`: `ac61dcb7589cbbc92c0d7f17e5056101cc3cdd0d52223e9e535f6a7cd8e76e85`
  - `parley-design`: `94402f67f97fa85dfcc9f84d8571a970b9c53e3bd0a50e2a0599e0578e3e47a0`
  - `parley-design-check`: `8daa928a5566ed2296b8fd2e1a52f6b2b48dcd5bf4f39432e1a9ce4ce6350eee`
  - `parley-tracker`: `9638a32c511acfcccd8bf4a01eb27e9598c0527d53ba8f45d7216ccd34cb6c54`
  - `parley-worktrees`: `f82eb5d7a8e9c69fcb313c275704b7cc122960bd4f8b3055448f5a15344cf26d`

## AC-10b — npm

Result: `pending` (owner OTP publication is not complete yet)

### Commands

```bash
npm view parley-deck-skill@2.22.0 version dist.integrity --json
npm view parley-deck-skill dist-tags --json
```

### Observed output and verification

- PRIMARY: `npm view parley-deck-skill@2.22.0 version dist.integrity --json` exited `1` with `E404`.
  The error detail says `No match found for version 2.22.0`.
- PRIMARY: `npm view parley-deck-skill dist-tags --json` returned `{"latest": "2.13.0"}`.
- DERIVED: Use these AC-10a release tarball values for later comparison after owner publication:
  - Asset: `parley-deck-skill-2.22.0.tgz`
  - SHA-256: `b9601ca2a686b4914c1e7a898a71f777f3bbcc56e09984f246feaa1789cbf859`
  - SRI `dist.integrity`: `sha512-I5efpsDi1BGRc4M1DtkrMYGARojmK7vCozqPz0PxK7pypf0DkYgo1qC2lmiCuorI+BiRrE/MNOwquFLeVnDaMQ==`

## AC-10c — Homebrew (`feci/homebrew-parley`)

Result: `pass`

### Commands

```bash
gh api -H 'Accept: application/vnd.github.raw+json' repos/feci/homebrew-parley/contents/Formula/parley-deck-skill.rb
gh api repos/feci/homebrew-parley/branches/main --jq .commit.sha
brew info --json=v2 feci/parley/parley-deck-skill
which parley-deck-skill
parley-deck-skill --version
```

### Observed output and verification

- PRIMARY: `repos/feci/homebrew-parley/branches/main` HEAD SHA is `69321a4f68bdbeab66071924842ed5b85781a1f3`.
- PRIMARY: `Formula/parley-deck-skill.rb` sets:
  - `url "https://github.com/feci/parley-deck-skill/archive/refs/tags/v2.22.0.tar.gz"`
  - `sha256 "e9d8481e4552a494ec7d40bc688a24c2f702f6d1ac8c319e36c7e7b4179966fc"`
- DERIVED: The formula URL and SHA-256 match the `v2.22.0` tag archive hash computed in AC-10a.
- PRIMARY: `brew info --json=v2 feci/parley/parley-deck-skill` reports `versions.stable: "2.22.0"` and `installed[0].version: "2.22.0"`.
  It also reports `linked_keg: "2.22.0"`, `outdated: false`, and `tap_git_head: "69321a4f68bdbeab66071924842ed5b85781a1f3"`.
- PRIMARY: `which parley-deck-skill` returned `/opt/homebrew/bin/parley-deck-skill`.
  `parley-deck-skill --version` returned `2.22.0`.

## AC-10d — WinGet (`microsoft/winget-pkgs` PR #504567)

Result: `pending` (upstream PR #504567 is `OPEN`, and `winget` does not run on macOS)

### Commands

```bash
gh pr view 504567 --repo microsoft/winget-pkgs --json state,title,headRefOid,url,files
gh api -H 'Accept: application/vnd.github.raw+json' "repos/microsoft/winget-pkgs/contents/manifests/f/Feci/ParleyDeckSkill/2.22.0/<file>?ref=caa71d22c275294e7b02a4d60fce44aeaa5a251c"
ruby -ryaml -e '...'
curl -sIL https://github.com/feci/parley-deck-skill/releases/download/v2.22.0/parley-deck-skill-v2.22.0-windows-x64.exe
curl -sIL https://github.com/feci/parley-deck-skill/releases/download/v2.22.0/parley-deck-skill-v2.22.0-windows-arm64.exe
```

### Observed output and verification

- PRIMARY: PR `https://github.com/microsoft/winget-pkgs/pull/504567` has `state: "OPEN"` and `headRefOid: "caa71d22c275294e7b02a4d60fce44aeaa5a251c"`.
  Its title is `Update: Feci.ParleyDeckSkill to 2.22.0`.
- PRIMARY: The PR adds three files under `manifests/f/Feci/ParleyDeckSkill/2.22.0/` and changes no other package or version:
  - `manifests/f/Feci/ParleyDeckSkill/2.22.0/Feci.ParleyDeckSkill.yaml` (`ADDED`, 6 lines)
  - `manifests/f/Feci/ParleyDeckSkill/2.22.0/Feci.ParleyDeckSkill.installer.yaml` (`ADDED`, 15 lines)
  - `manifests/f/Feci/ParleyDeckSkill/2.22.0/Feci.ParleyDeckSkill.locale.en-US.yaml` (`ADDED`, 27 lines)
- PRIMARY: `ruby -ryaml` parsed all three files as valid YAML.
  Each file sets `PackageIdentifier: Feci.ParleyDeckSkill` and `PackageVersion: 2.22.0`.
- PRIMARY: `Feci.ParleyDeckSkill.installer.yaml` declares two installers:
  - `x64`: `https://github.com/feci/parley-deck-skill/releases/download/v2.22.0/parley-deck-skill-v2.22.0-windows-x64.exe`.
    `InstallerSha256`: `B3232CB22FCF5147FEE56D0A385AAFA9BC4B75AE03703EF78FB8B7905447F724`.
  - `arm64`: `https://github.com/feci/parley-deck-skill/releases/download/v2.22.0/parley-deck-skill-v2.22.0-windows-arm64.exe`.
    `InstallerSha256`: `07B5B8DA70A737FAE28203C1729E89B34213F39EAF51D93C6EC74B6AEEB18E22`.
- DERIVED: Both `InstallerSha256` values match the Windows asset hashes computed in AC-10a (case-insensitive hex).
- PRIMARY: `curl -sIL` on both URLs returned `HTTP/2 302` followed by `HTTP/2 200` with `content-type: application/octet-stream`.
  The returned `content-length` headers match the release sizes (`91418476` for `x64`, `85831532` for `arm64`).

## AC-10e — Local runtimes

Result: `pass` (with a shell PATH note for `doctor` below)

### Commands

```bash
parley-deck-skill status --target all --json
parley-deck-skill doctor --target all --json
PATH="/opt/homebrew/bin:$PATH" parley-deck-skill doctor --target all --json
parley-deck-skill status --target all --include-undetected --json
parley-deck-skill doctor --target all --include-undetected --json
PATH="/opt/homebrew/bin:$PATH" parley-deck-skill doctor --target all --include-undetected --json
parley-deck-skill status --target generic --dest <path> --json
```

### Observed output and verification

- PRIMARY: `parley-deck-skill status --target all --json` exited `0` with `ok: true` and `installer.version: "2.22.0"`.
  It detected 9 runtimes: `codex`, `claude`, `agy`, `gemini`, `hermes`, `kimi`, `droid`, `vibe`, `zcode`.
- DERIVED: The detected runtime list matches the 9-target baseline in `FINAL.md` (`AC-10e`).
  No new target appeared, and no baseline target is absent.
- PRIMARY: Every detected runtime reports `status: "valid"` for all 6 skills at `marker.version: "2.22.0"`.
  Every skill reports `missing: []` and `problems: []`.
- PRIMARY: `parley-deck-skill status --target all --include-undetected --json` exited `0` with `ok: true` and reported 15 targets.
  The 6 additional targets (`qwen`, `codebuddy`, `goose`, `cursor`, `opencode`, `aionrs`) also report 6 `valid` skills at `2.22.0`.
- PRIMARY: `parley-deck-skill status --target generic --dest <path> --json` exited `0` with `ok: true` for all four locations.
  Each location has 6 `valid` skills at `2.22.0`:
  - `/Users/tomasfecko/.hermes/profiles/ldx/skills/parley-deck`
  - `/Users/tomasfecko/.hermes/profiles/librade/skills/parley-deck`
  - `/Users/tomasfecko/.hermes/profiles/testprofile/skills/parley-deck`
  - `/Users/tomasfecko/.config/opencode/skills/parley-deck`
- PRIMARY: Direct SHA-256 checks covered all 114 installed `SKILL.md` files (15 runtime targets plus 4 generic locations, 6 skills each).
  Every file matched `git show 6cdc6ed99831ffd4fbc27509a4663aff73d5ba43:skills/<skill>/SKILL.md` with zero mismatches.
- PRIMARY: Under the default shell `PATH`, `/usr/bin/python3` (`Python 3.9.6`) precedes `/opt/homebrew/bin/python3` (`Python 3.15.3`).
  Because of that `PATH` order, `doctor --target all --json` and `doctor --target all --include-undetected --json` exited `1` with `ok: false`.
  Every target still showed `status: "valid"` and 6 `valid` skills with `missing: []` and `problems: []`.
  The only failed check on every target was `parley-bidding.runtime`: `{"ok": false, "requirement": ">=3.10", "detail": "python3 is 3.9, but this skill requires >=3.10"}`.
  With `PATH="/opt/homebrew/bin:$PATH"`, `doctor --target all --json` (9 targets) and `doctor --target all --include-undetected --json` (15 targets) exited `0` with `ok: true`.
  Under that same `PATH`, `doctor --target generic --dest <path> --json` exited `0` with `ok: true` on all four generic locations.
- PRIMARY: `status` also noted `compatibility.status: "warning"` (`project-metadata-stale`) for the deck worktree `parley-deck/meta/version.json` (`protocolRole: "source"`, `deckVersion: "2.19.0"`).
  Live `parley-deck/COOPERATION.md` and packaged `COOPERATION.md` share SHA-256 `92aa8448937fb73270ebbd313b3980e670be808b897408a2a05db34f92dabd15` (`protocolMatchesPackaged: true`).

## What this verification did not check

- PRIMARY: I did not download or run `parley-deck-skill-v2.22.0-macos-arm64`.
  I did not run either Windows `.exe` binary on Windows.
- PRIMARY: I did not verify npm package contents or npm `dist.integrity` from the registry.
  `parley-deck-skill@2.22.0` is not on npm yet.
- PRIMARY: I did not run `winget show` or install through WinGet.
  `winget` does not run on macOS, and PR #504567 is still open.
- PRIMARY: I did not run `brew install`, `brew upgrade`, `brew test`, or `parley-deck-skill install`.
  This verification is read-only.
- PRIMARY: I did not hash non-`SKILL.md` files inside `parley-deck-skill-2.22.0.tgz` or inside the 19 local skill trees individually.
  Local payload verification used `parley-deck-skill` manifest checks plus direct SHA-256 comparison of all 114 `SKILL.md` files.
- PRIMARY: I did not run the repository test suite (`npm test` or `test:python`).
  The brief forbade test runs because of host swap use.
