# Backend (Go)

A REST API built on plain `net/http` and sqlite. It stores **Travelers**, **Captures** (photos go in file storage) and shared **Sights** with their cached **Descriptions**. AI calls happen on the device, not here (ADR-0002).

## Packages

Packages are organized by domain concept, and each package name is a glossary term:

```
internal/traveler/   accounts, sign-in (email+password, Apple, Google), tokens
internal/capture/    Captures and their photo files
internal/sight/      Sights, matching (ADR-0004), shared Descriptions
internal/server/     route wiring, middleware, error mapping, openapi.json test
internal/db/         sqlite connection, embedded migrations
```

A domain package holds its own types, SQL and HTTP handlers, and exposes a small API. Other packages call only that exported API. `server/` only wires things together.

Each HTTP handler lives in its own file, together with its request and response types (`internal/capture/create.go`). `server/router.go` holds only the route table, which references the handlers and body types that the domain packages export.

## Data

- The sqlite driver is `modernc.org/sqlite` (pure Go, no cgo).
- Queries are hand-written SQL through `database/sql`.
- Migrations are numbered files in `internal/db/migrations/NNNN_<topic>.sql`, embedded and applied in order (ADR-0005).
  - They only roll forward.
  - A migration that has run anywhere outside your machine is never edited: fix it with a new migration.
  - Destructive changes take two releases: first stop using the column, then drop it.
- `api migrate` backs up with `VACUUM INTO backups/<timestamp>.db`, then migrates. `api serve` refuses to start while migrations are pending, except in local development, where it migrates on startup.
- Tables and columns use snake_case glossary terms (`captures`, `sight_kind`, `guide_language`).

## API

- JSON fields are camelCase.
- Routes are glossary nouns (`POST /captures`, `GET /sights/{id}/descriptions`).
- `openapi.json` describes every route and every request and response schema. Update it in the same change as the handler. The server test fails when it differs from the registered routes or the structs' `json` tags (ADR-0006).

## Auth

Tokens follow ADR-0007.

- Access tokens are signed JWTs (15 min) carrying the Traveler's ID. Requests are checked without a database read.
- Refresh tokens (30 days) are random strings. sqlite stores only their hashes, in `refresh_tokens`.
- Each refresh replaces the refresh token with a new one.
- Sign In, refresh and Sign Out are the only requests that touch `refresh_tokens`. Sign Out deletes that device's refresh token.
- Passwords are hashed with `golang.org/x/crypto` (bcrypt or argon2id).

## Errors and logging

- Domain packages return plain errors. Expected cases are sentinel errors (`sight.ErrNotFound`), and errors are wrapped with context: `fmt.Errorf("match sight %q: %w", slug, err)`.
- `server/` maps known errors to RFC 9457 problem responses `{type, title, status, detail}`. `type` is a stable kebab-case code that the frontend uses as its i18n key. An unknown error becomes a generic 500, and the real error is only logged.
- Logs use `log/slog` key-value pairs with a request ID. Logs exclude tokens, passwords and photo bytes.

## Tests

- Tests use the standard `testing` package with table-driven cases.
- Tests go through a package's exported API against a real in-memory sqlite database with all migrations applied.
- Handlers are tested with `httptest`.
- Domain logic (Sight matching, Identification outcomes, migrations, auth) is written test-first.

## Tooling

`make check` runs the `gofmt` check, `go vet`, `go tool staticcheck ./...` (pinned as a tool in `go.mod`) and `go test ./...`.
