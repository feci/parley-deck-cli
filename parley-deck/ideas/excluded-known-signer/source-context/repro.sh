#!/bin/sh
# Usage: repro.sh <deck-root-that-has-addon-skills-ste100-alignment> [parley-binary]
# Copies that idea into a temporary deck. Prints what the CLI reports for three participant lists.
# It changes only the temporary copy and removes it at the end.
set -eu
SRC="$1"; PARLEY="${2:-parley}"
T=$(mktemp -d "${TMPDIR:-/tmp}/eks-repro.XXXXXX"); trap 'rm -rf "$T"' EXIT
mkdir -p "$T/parley-deck/ideas"
cp "$SRC/parley-deck/COOPERATION.md" "$T/parley-deck/"
[ -d "$SRC/parley-deck/meta" ] && cp -R "$SRC/parley-deck/meta" "$T/parley-deck/"
[ -f "$SRC/parley-deck/agents.toml" ] && cp "$SRC/parley-deck/agents.toml" "$T/parley-deck/"
cp -R "$SRC/parley-deck/ideas/addon-skills-ste100-alignment" "$T/parley-deck/ideas/"
P="$T/parley-deck/ideas/addon-skills-ste100-alignment/00-prompt.md"
echo "binary: $("$PARLEY" --version 2>&1 | head -1)"
echo "source commit: $(git -C "$SRC" rev-parse HEAD)"
for LIST in "[hermes-1, claude-1]" "[claude-1, codex-1, hermes-1]" "[codex-1, hermes-1]"; do
  sed -i.bak "s/^participants: .*/participants: $LIST/" "$P" && rm -f "$P.bak"
  echo; echo "== participants: $LIST"
  echo "-- parley consensus status (Phase 3 consensus.md)"
  "$PARLEY" consensus status --dir "$T" addon-skills-ste100-alignment 2>&1 | grep -v '^Path:' | cut -c1-160 | head -8 || true
  echo "-- parley consensus status --review (review/consensus.md)"
  "$PARLEY" consensus status --dir "$T" --review addon-skills-ste100-alignment 2>&1 | grep -v '^Path:' | cut -c1-160 | head -8 || true
done
