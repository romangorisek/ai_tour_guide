---
name: implement
description: "Implement a piece of work based on a spec or set of tickets."
disable-model-invocation: true
---

Implement the work described by the user in the spec or tickets. Each run works in its own git worktree on its own branch and ends with a PR, so several sessions can implement different tickets at once without touching each other or the main checkout.

## 1. Read the work

If the user passes a ticket reference, fetch it from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

## 2. Branch in a new worktree

Name the branch by the rules in `AGENTS.md` (Git): `feat/<topic>`, `fix/<topic>` or `chore/<topic>`, where `<topic>` is a short kebab-case slug of the ticket title using glossary terms (`feat/sight-matching`). A bug is `fix`, tooling and docs are `chore`, everything else is `feat`.

```sh
git fetch origin
git worktree add .claude/worktrees/<type>-<topic> -b <type>/<topic> origin/dev
```

Then call the EnterWorktree tool with `path` set to that directory, so every later step runs inside it. If the branch or directory already exists, another session may own it: ask the user instead of reusing it.

Skip this step only when the session is already in a linked worktree on a work branch made for this ticket.

A fresh worktree has no dependencies installed: run `npm ci` in `fe/` before the first frontend check.

## 3. Build

Call the Skill tool with "tdd" where possible, at pre-agreed seams.

Run typechecking regularly, single test files regularly, and the full test suite once at the end.

Once done, commit your work to the worktree's branch, following the commit rules in `AGENTS.md`.

Then call the Skill tool with "code-review" to review the work. Commit any fixes on top.

## 4. Open the PR

`make check` passes first. Then push and open the PR against `dev`:

```sh
git push -u origin <type>/<topic>
gh pr create --base dev --title "<conventional commit title>" --body "<body>"
```

Write the body with the Skill tool "pr", and link every issue it touches, one per line: `Closes #<n>` when this PR finishes it, `Part of #<n>` when more work remains (`docs/agents/issue-tracker.md`, Issue lifecycle).

Never merge the PR: the human approves it with the `merge-approved` label. Leave the worktree in place and report the PR URL and the worktree path.
