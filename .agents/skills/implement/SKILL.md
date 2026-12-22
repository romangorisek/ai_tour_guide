---
name: implement
description: "Implement a piece of work based on a spec or set of tickets."
disable-model-invocation: true
---

Implement the work described by the user in the spec or tickets. Each run works on its own branch and ends with a PR.

## 1. Read the work

If the user passes a ticket reference, fetch it from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

## 2. Branch

Name the branch by the rules in `AGENTS.md` (Git): `feat/<topic>`, `fix/<topic>` or `chore/<topic>`, where `<topic>` is a short kebab-case slug of the ticket title using glossary terms (`feat/sight-matching`). A bug is `fix`, tooling and docs are `chore`, everything else is `feat`.

Branch from `dev` in the current checkout. Uncommitted changes come along, which is how glossary and ADR edits from an earlier grilling in this session land in the same PR:

```sh
git fetch origin
git checkout -b <type>/<topic> origin/dev
```

If the branch already exists, another session may own it: ask the user instead of reusing it.

Skip this step when the session is already on a work branch made for this ticket, such as in a worktree the user asked for. A fresh worktree has no dependencies installed: run `npm ci` in `fe/` before the first frontend check.

## 3. Build

Call the Skill tool with "tdd" where possible, at the seams in `AGENTS.md` (Tests).

Run typechecking regularly, single test files regularly, and the full test suite once at the end.

Once done, commit your work to the branch, following the commit rules in `AGENTS.md`.

Then call the Skill tool with "code-review" to review the work. Commit any fixes on top.

## 4. Open the PR

`make check` and `make e2e` pass first. Then push and open the PR against `dev`:

```sh
git push -u origin <type>/<topic>
gh pr create --base dev --title "<conventional commit title>" --body "<body>"
```

Write the body with the Skill tool "pr", and link every issue it touches, one per line: `Closes #<n>` when this PR finishes it, `Part of #<n>` when more work remains (`docs/agents/issue-tracker.md`, Issue lifecycle).

Never merge the PR: the human approves it with the `merge-approved` label. Report the PR URL, and the worktree path if the work ran in one.
