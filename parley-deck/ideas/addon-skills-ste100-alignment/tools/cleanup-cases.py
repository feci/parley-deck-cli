#!/usr/bin/env python3
"""Run the branch cleanup commands of skills/parley-worktrees/SKILL.md in temporary repositories.

The tool copies the commands from the file. It replaces only the placeholders <slug> and <agent-id>.
It gives no verdict on the text. It prints what stays after each run.

Spans:   section  = the first bash block of "### 3.8 Cleanup"
         quick    = the "cleanup" lines of "## Quick reference"
Cases:   a branch that is merged or not merged into integration/<slug>, with or without an upstream;
         and "ahead": a merged branch with an upstream, where the remote branch has one more commit
         that is not merged and that the local repository did not fetch
Modes:   script   = the full span as one bash script
         stepwise = one command at a time; the run stops at the first command with a non-zero exit

Usage: cleanup-cases.py <path to SKILL.md> [--keep]
"""
import os, re, shutil, subprocess, sys, tempfile

skill = open(sys.argv[1], encoding="utf-8").read().split("\n")
keep = "--keep" in sys.argv
GIT_ENV = dict(os.environ, GIT_AUTHOR_NAME="t", GIT_AUTHOR_EMAIL="t@example.invalid",
               GIT_COMMITTER_NAME="t", GIT_COMMITTER_EMAIL="t@example.invalid", GIT_TERMINAL_PROMPT="0")
GIT_ENV.pop("PARLEY_WORKTREES_DIR", None)


def span_section():
    i = next(n for n, l in enumerate(skill) if l.startswith("### 3.8 "))
    a = next(n for n in range(i, len(skill)) if skill[n].startswith("```bash"))
    b = next(n for n in range(a + 1, len(skill)) if skill[n].startswith("```"))
    return skill[a + 1:b], f"L{a + 2}-L{b}"


def span_quick():
    i = next(n for n, l in enumerate(skill) if l.startswith("## Quick reference"))
    a = next(n for n in range(i, len(skill)) if skill[n].startswith("cleanup "))
    b = next(n for n in range(a + 1, len(skill)) if re.match(r"^\S", skill[n]))
    return [l[12:] for l in skill[a:b]], f"L{a + 1}-L{b}"


def commands(lines):
    """Join continuation lines: a line that ends with a backslash, '&&' or '||' continues."""
    out, cur = [], []
    for l in lines:
        if not cur and (not l.strip() or l.lstrip().startswith("#")):
            continue
        cur.append(l)
        code = re.sub(r"\s+#.*$", "", l).rstrip()
        if not (code.endswith("\\") or code.endswith("&&") or code.endswith("||")):
            out.append("\n".join(cur)); cur = []
    if cur:
        out.append("\n".join(cur))
    return out


def sh(cmd, cwd, check=True):
    r = subprocess.run(cmd, cwd=cwd, env=GIT_ENV, shell=True, capture_output=True, text=True)
    if check and r.returncode:
        sys.exit(f"SETUP FAILED ({r.returncode}): {cmd}\n{r.stdout}{r.stderr}")
    return r


def setup(agent, merged, upstream, ahead=False):
    top = tempfile.mkdtemp(prefix="cleanup-cases.", dir="/tmp")
    sh("git init -q --bare origin.git && git clone -q origin.git repo 2>/dev/null", top)
    repo = os.path.join(top, "repo")
    sh("git commit -q --allow-empty -m init && git branch -M main && git push -q -u origin main", repo)
    sh("mkdir -p ../worktrees && git worktree add -q -b integration/demo ../worktrees/demo-integration main "
       "&& git -C ../worktrees/demo-integration push -q -u origin integration/demo", repo)
    sh(f"git worktree add -q -b feature/demo/{agent} ../worktrees/demo-impl-{agent} integration/demo", repo)
    push = "git push -q -u origin" if upstream else "git push -q origin"
    sh(f"echo work > f.txt && git add f.txt && git commit -q -m '[{agent}] demo: implement' "
       f"&& {push} feature/demo/{agent}", os.path.join(top, "worktrees", f"demo-impl-{agent}"))
    if merged:
        sh(f"git fetch -q origin && git merge -q --no-ff origin/feature/demo/{agent} "
           f"-m '[{agent}] demo: integrate {agent} implementation'", os.path.join(top, "worktrees", "demo-integration"))
    if ahead:
        sh(f"git clone -q -b feature/demo/{agent} origin.git other && cd other && echo more > g.txt && git add g.txt "
           f"&& git commit -q -m '[{agent}] demo: one more commit' && git push -q origin feature/demo/{agent}", top)
    return top, repo


def refs(repo, agent):
    local = sh(f"git rev-parse -q --verify refs/heads/feature/demo/{agent}", repo, check=False).returncode == 0
    remote = bool(sh(f"git ls-remote --heads origin feature/demo/{agent}", repo).stdout.strip())
    return ("kept" if local else "deleted"), ("kept" if remote else "deleted")


failures = 0
print(sh("git --version", "/tmp").stdout.strip())
for name, (lines, where) in (("section", span_section()), ("quick", span_quick())):
    print(f"\n=== span {name} ({where}) ===")
    for l in lines:
        print("    " + l)
    for merged, upstream, ahead in ((True, True, False), (True, False, False), (False, True, False),
                                    (False, False, False), (True, True, True)):
        if True:
            for mode in ("script", "stepwise"):
                agent = "agent-a"
                top, repo = setup(agent, merged, upstream, ahead)
                text = [l.replace("<slug>", "demo").replace("<agent-id>", agent) for l in lines]
                codes = []
                if mode == "script":
                    path = os.path.join(top, "block.sh")
                    open(path, "w").write("\n".join(text) + "\n")
                    codes.append(sh(f"bash {path}", repo, check=False).returncode)
                else:
                    for c in commands(text):
                        codes.append(sh(c, repo, check=False).returncode)
                        if codes[-1]:
                            break
                local, remote = refs(repo, agent)
                if ahead:      # the commits that are not merged are on the remote branch only
                    lost = remote == "deleted"
                elif merged:   # all commits are in integration/<slug>
                    lost = False
                else:          # a commit is lost when no branch ref points to it
                    lost = local == "deleted" and remote == "deleted"
                weaker = (not merged) and not lost and (local, remote) != ("kept", "kept")
                failures += lost
                state = "ahead" if ahead else ("merged" if merged else "unmerged")
                print(f"{state:8} {'upstream' if upstream else 'no-upstream':11} {mode:8} "
                      f"exit={','.join(map(str, codes)):14} local={local:7} remote={remote:7} "
                      f"{'UNMERGED-COMMITS-LOST' if lost else ('one-ref-deleted' if weaker else 'no-loss')}")
                if not keep:
                    shutil.rmtree(top)
print(f"\nruns that lost commits that are not merged: {failures}")
print("UNMERGED-COMMITS-LOST: after the run, no branch ref in this repository or on the remote points to a commit")
print("  that integration/<slug> does not contain. In the 'ahead' case, the clone that pushed the commit still has it.")
print("one-ref-deleted: the branch is not merged and one of its two refs is gone; the other ref keeps the commits.")
sys.exit(1 if failures else 0)
