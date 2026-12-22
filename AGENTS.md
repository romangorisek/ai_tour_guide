# AI Tour Guide

A mobile app: a **Traveler** photographs a **Sight**, the app identifies it and shows a **Description**, which it can also read aloud. Go REST API in `be/` (its rules are in `be/AGENTS.md`). Vue + Capacitor app in `fe/` (its rules are in `fe/AGENTS.md`).

## Domain language

`GLOSSARY.md` is the source of truth for naming. Read it before naming anything.

- Every type, table, column, route, file, store and variable that represents a domain concept uses the glossary term exactly (`Capture`, `Sight`, `SightKind`, `Identification`, `GuideLanguage`, `AiConnection`).
- A new domain concept gets its glossary entry first and its code name second.
- Exceptions are rare. Mark each one with a one-line comment giving the reason, such as an external API's own field name.

## Decisions

`docs/adr/` records why the architecture looks the way it does. Read the relevant ADR before changing these areas: who pays for AI and where AI calls run (0001, 0002), shared Descriptions and Sight matching (0003, 0004), migrations (0005), the OpenAPI spec (0006), auth tokens (0007). Record a new ADR when a decision is hard to reverse, surprising without context, and the result of a real trade-off.

## Dependencies

Dependencies are kept to a minimum. Development-only tools are acceptable. Each runtime dependency needs a clear reason: prefer the standard library and the platform, and write the small thing yourself.

## Comments

A comment says why: the reason the code is written this way, or the context behind a decision that the code itself can't show (a constraint, a trade-off, an external quirk). Most code needs no comment. A comment that only restates what the code does gets deleted, since the reader or an agent can read that from the code.

## Tests

Tests check what the app does, never how. A refactor that keeps the behavior changes no test.

- There are two seams: the HTTP API (`be/AGENTS.md`) and the UI (`fe/AGENTS.md`). Both are pre-agreed, so test there without asking.
- Ask only when a feature doesn't fit that standard flow, or when there is a really good case for a new exception. The agreed exceptions, listed in those files, are security-critical code, migrations and backups, deleting expired refresh tokens, the OpenAPI spec, and concurrent token refresh in the app.
- Functions, packages, stores and components get no tests of their own, apart from the agreed exceptions.
- Third-party services are faked at the network edge with recorded responses and assumed to work.
- Every test or test group starts from its own fresh database.

## Checks

- `make check` at the root runs `be/` (`make check`) and `fe/` (`npm run check`): formatting, vet/staticcheck, type checking, backend tests and the remaining Vitest tests.
- `make e2e` runs the Playwright flows separately.
- `make check` passes before every commit. `make e2e` also passes before a PR is opened.

## Git

- `main` is production. `dev` is integration.
- Work branches are `feat/<topic>`, `fix/<topic>` or `chore/<topic>`, created from `dev`, merged into `dev` by squash-merging a PR once checks pass and review approves.
- Approval to merge is the `merge-approved` label, added by a human to the PR. The `/merge-approved` skill merges labelled PRs and moves their linked issues along (see `docs/agents/issue-tracker.md`).
- Releases are a PR from `dev` to `main`, titled `chore(release): vX.Y.Z`, merged with a merge commit and tagged `vX.Y.Z` (semver, `0.x` until public launch). The same version goes into the iOS and Android builds.
- Hotfixes are `hotfix/<topic>`, created from `main`, merged into `main` by PR, then `main` is merged back into `dev`.
- Commit messages are Conventional Commits, with a glossary term or package as the scope: `feat(sight): match by wikidata id, then slug`. The body explains why when that isn't obvious.
- A commit contains one logical change, including the migration, `be/openapi.json` and the regenerated frontend types that the change needs.

## Agent skills

### Issue tracker

Issues live in GitHub Issues on `romangorisek/ai_tour_guide`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels are used as-is: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
