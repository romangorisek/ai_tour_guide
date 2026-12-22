---
name: merge-approved
description: Merge the open PRs labelled merge-approved and move their linked issues along.
disable-model-invocation: true
---

The `merge-approved` label on a PR is the human's approval. This skill acts only on PRs carrying it, merges each by the rules in `AGENTS.md` (Git), and moves the linked issues along the lifecycle in `docs/agents/issue-tracker.md` (Issue lifecycle). Run it to the end, then report.

## 1. Collect

`git fetch origin`, then list the queue: `gh pr list --label merge-approved --state open --json number,title,baseRefName,headRefName,headRefOid,body`.

Sort each PR into one branch:

- **Work PR**: base `dev`, head `feat/*`, `fix/*` or `chore/*`.
- **Release PR**: base `main`, head `dev`, title `chore(release): vX.Y.Z`.
- Anything else: skip it, reason "not a work or release PR".

Done when every PR in the queue is sorted. Process them in the order: work PRs by number, then release PRs, so a release carries everything approved alongside it.

## 2. Gate each PR

A PR merges only when all three hold. On the first that fails, skip the PR and record the reason; leave its label on.

- **Fresh approval**: in `gh api repos/{owner}/{repo}/issues/<n>/timeline --paginate`, the newest `labeled` event for `merge-approved` is later than every `committed` and `head_ref_force_pushed` event. The approval covers the diff the human read.
- **Green**: `gh pr checks <n>` passes every check. When the repo reports no checks, run `make check` and `make e2e` on the PR head in a temporary worktree (`git worktree add`, then `npm ci` and `npx playwright install chromium` in `fe/`; removed afterwards); when there is no root `Makefile` yet, record "no checks available" and continue.
- **Mergeable**: `gh pr view <n> --json mergeable` is `MERGEABLE`.

## 3. Merge

- **Work PR**: `gh pr merge <n> --squash --delete-branch`.
- **Release PR**: `gh pr merge <n> --merge` (keep `dev`), then tag the merge commit: `git fetch origin && git tag vX.Y.Z <merge commit> && git push origin vX.Y.Z`.

**After a work PR**, remove the local worktree for its branch, if there is one. Find it in `git worktree list --porcelain` by the line `branch refs/heads/<head>`. Remove it only when both hold, else leave it and record why:

- `git -C <path> status --porcelain` prints nothing (no uncommitted work).
- `git -C <path> rev-parse HEAD` equals the PR's `headRefOid` (no commits that missed the merge).

Then `git worktree remove <path>` and `git branch -D <head>` (`-D`, because a squash-merged branch never looks merged). When no worktree has the branch but it exists locally, apply the second check to the branch and delete it the same way.

## 4. Move the linked issues

The PR body links issues with `Closes #n` (finishes it) or `Part of #n` (advances it), as `docs/agents/issue-tracker.md` defines.

**After a work PR**, for each linked issue:

- `Closes #n`: comment `Merged to dev in #<pr>: <one-line summary of what landed>`, then add the `merged-to-dev` label. The issue stays open.
- `Part of #n`: comment the same line, and tick the issue's checklist item this PR covers, if there is one. No label.

**After a release PR**, for each open issue labelled `merged-to-dev`: find its closing PR in the `Merged to dev in #<pr>` comment, read that PR's merge commit (`gh pr view <pr> --json mergeCommit`), and confirm it is on main with `git merge-base --is-ancestor <sha> origin/main`. When it is: comment `Released in vX.Y.Z`, remove `merged-to-dev`, close the issue. Then, when the closed issue is a sub-issue and every sibling is closed, close the parent the same way.

Done when every linked issue of every merged PR carries its comment, and after a release, no issue on main still carries `merged-to-dev`.

## 5. Report

One line per PR: merged, or skipped with its reason. Under each merged PR, one line per issue and what changed on it, and one line for its worktree: removed, or kept and why.
