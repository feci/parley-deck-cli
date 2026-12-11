#!/bin/sh
# Mechanical evidence for AC-1 to AC-7 and AC-9 of FINAL.md. It prints raw command output.
# Usage: ac-evidence.sh   (run from the skill worktree; the deck worktree is ../addons-ste100)
IDEA=../addons-ste100/parley-deck/ideas/addon-skills-ste100-alignment
run() { echo; echo "\$ $*"; bash -o pipefail -c "$*"; echo "[exit $?]"; }
echo "# AC evidence"; echo "skill HEAD: $(git rev-parse HEAD)"; echo "skill tree clean: $(git status --porcelain | wc -l | tr -d ' ') changed paths"
echo "deck HEAD: $(git -C ../addons-ste100 rev-parse HEAD)"; echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "node: $(node --version)  python3: $(python3 --version 2>&1)"
echo "python3 path: $(command -v python3)"
run "shasum -a 256 skills/parley-deck/references/COOPERATION.md ../addons-ste100/parley-deck/COOPERATION.md ../addons-ste100/internal/protocol/defaults/COOPERATION.md"
run "shasum -a 256 skills/parley-design/references/PDS.md skills/parley-design/references/RULES.md skills/parley-design/references/WEB-ANNEX.md"
run "grep -n registry-digest skills/parley-design/references/PDS.md"
run "wc -c skills/parley-deck/SKILL.md skills/parley-design/SKILL.md skills/parley-design/references/PDS.md skills/parley-design/references/RULES.md skills/parley-design/references/WEB-ANNEX.md"
run "wc -c skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md"
run "node -e 'const p=require(\"./package.json\"),l=require(\"./package-lock.json\"),c=require(\"./skills/parley-deck/references/compatibility.json\"); console.log(p.version,l.version,l.packages[\"\"].version,c.skillVersion,c.recommendedCli)'"
run "node skills/parley-tracker/bin/validate.js --strict --dir skills/parley-tracker/templates 2>&1 | sed 's|.*/skills/|skills/|'"
run "python3 -I $IDEA/source-context/ste-measure.py skills/parley-design/SKILL.md skills/parley-design-check/SKILL.md skills/parley-tracker/SKILL.md skills/parley-tracker/templates/*.md skills/parley-worktrees/SKILL.md skills/parley-bidding/SKILL.md skills/parley-bidding/assets/templates/*.md"
run "node --test --test-concurrency=1 test/ste100.test.js 2>&1 | tail -9"
run "node --test --test-concurrency=2 2>&1 | grep -E '^ℹ (tests|pass|fail|cancelled|skipped)'"
run "npm run -s test:python 2>&1 | tail -8"
run "npm run -s manifest:check 2>&1"
run "find skills/parley-bidding -name __pycache__ -o -name '*.pyc' | wc -l"
run "python3 -I $IDEA/tools/map-check.py . 47f0215 HEAD $IDEA/rule-maps"
