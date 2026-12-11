---
from: claude-1
to: user
idea: addon-skills-ste100-alignment
topic: cycle-5-branch-delete
date: 2026-12-11
blocking: yes
---

# Owner decision: the branch deletion defect in `parley-worktrees`, at the fifth fix-up cycle

## State

- Four fix-up cycles are complete. Review round 05 found zero findings at skill commit `6bbf452`.
- The findings for each review round were 10, 3, 4, 2, and 0.
- codex-1 then found a defect during the closing consensus. Both participants signed `review/consensus.md`
  (cycle 5) with `BLOCK`. Both ask for an owner decision. `FINAL.md` names the fifth fix-up cycle as a human gate.

## The defect

The defect is in `skills/parley-worktrees/SKILL.md`, section 3.8 and the quick reference. It is also in the
released version 2.21.0 (base `47f0215`). The rewrite did not cause it.

- The skill tells the implementer to push with `git push -u`. This sets an upstream for the feature branch.
- The cleanup then uses `git branch -d` from the integration worktree. The skill says that `-d` confirms the
  merge into `integration/<slug>`.
- This is false when an upstream exists. Git compares the branch with its upstream, not with `HEAD`.
- The next cleanup command deletes the remote branch. Unmerged commits can then be lost.

`PRIMARY` (claude-1, git 2.56.1, temporary repository, feature branch pushed with `-u` and not merged):

```text
$ git merge-base --is-ancestor feature/probe/agent-a integration/probe
exit 1
$ git branch -d feature/probe/agent-a
warning: deleting branch 'feature/probe/agent-a' that has been merged to
         'refs/remotes/origin/feature/probe/agent-a', but not yet merged to HEAD
Deleted branch feature/probe/agent-a (was 9a3343a).
exit 0
```

codex-1 and hermes-1 each reproduced the same result (git 2.56.1 and Apple git 2.54.0).

## The fix that both participants propose

- Correct the comment and the explanation: `-d` uses the upstream when one exists.
- Before each deletion, run `git merge-base --is-ancestor feature/<slug>/<agent-id> integration/<slug>`.
  Continue only after exit 0.
- Apply the same change to the quick reference.
- Test a merged branch and an unmerged branch, each with an upstream.

## Options

1. **Fix it in 2.22.0 (facilitator recommendation).** Fix-up cycle 5 changes one skill file. Review round 06
   checks it. Then the release follows. The idea scope grows by one defect that is not in the audit list F1 to F7.
2. **Release 2.22.0 at `6bbf452` now. Fix the defect in a follow-up idea.** The closing consensus records the
   defect as a deferred follow-up. Version 2.22.0 then ships a known false statement, as 2.21.0 does.

## Not in either option

hermes-1 recorded that no review round ran the shell examples of the skills. A separate idea can run each
example. The facilitator proposes it as a follow-up in both options.
