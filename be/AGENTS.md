# Backend (Go)

A REST API built on plain `net/http` and sqlite. It stores **Travelers**, **Captures** (photos go in file storage) and shared **Sights** with their cached **Insights**. AI calls happen on the device, not here (ADR-0002).

## Packages

Packages are organized by domain concept, and each domain package's name is a glossary term. `server`, `db` and `mail` are the infrastructure around them, not domain concepts:

```
internal/traveler/   Travelers, Sign Up, Sign In and Sign Out (email+password), tokens, Verify Email
internal/mail/       the Mailer interface, its SMTP sender and the dev sender that only logs
internal/capture/    Captures and their photo files
internal/sight/      Sights, matching (ADR-0004), shared Insights
internal/server/     route wiring, middleware, error mapping, openapi.json test
internal/db/         sqlite connection, embedded migrations
```

A domain package holds its own types, SQL and HTTP handlers, and exposes a small API. Other packages call only that exported API. `server/` only wires things together.

A domain handler is a plain function of its decoded request body, such as `func (s *Service) SignUp(ctx, SignUpRequest) (TokenPair, error)`. It knows nothing of `net/http`. `server/handle.go` adapts it to HTTP: decoding the body, writing the status and JSON, and mapping errors in one place.

Each handler lives in its own file, together with its request and response types (`internal/capture/create.go`). `server/router.go` holds only the route table, which references the handlers and body types that the domain packages export.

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

Tokens follow ADR-0007. "Token" is not a glossary term: mark it as a commented exception where it names code, tables or routes.

- Access tokens are HS256 JWTs (`github.com/golang-jwt/jwt/v5`), valid 15 minutes, with `sub` set to the Traveler ID. Verification pins the algorithm with `jwt.WithValidMethods`. Requests are checked without a database read.
- The signing secret comes from `JWT_SECRET`, at least 32 bytes. `api serve` refuses to start without it.
- Refresh tokens are opaque random strings, valid 30 days. sqlite stores only their SHA-256 hashes, in `refresh_tokens`.
- Each Sign In starts a chain of refresh tokens for that device. Each refresh marks the presented token used and adds a new one to the chain.
- A used refresh token presented again was copied: the whole chain is deleted, so that device is signed out. Other devices stay signed in.
- Sign Out deletes the device's chain. Expired rows are deleted whenever tokens are issued.
- Sign In, refresh and Sign Out are the only requests that touch `refresh_tokens`.
- Passwords are 1 to 1,024 bytes with no other rules, hashed with argon2id (`golang.org/x/crypto/argon2`, m=64 MiB, t=3, p=1) in the encoded `$argon2id$v=19$m=…,t=…,p=…$salt$hash` format, so the parameters can be raised later.
- A failed Sign In always returns `invalid-credentials`.

### Verify Email

- Signed-in routes are closed to Unverified Travelers, who get 403 `email-not-verified`. A route opens to them with `allowUnverified` in `server/router.go`: so far `GET /travelers/me` and `POST /verification-links`. Sign Up, Sign In, refresh and Sign Out need no Sign In.
- The access token carries a `verified` claim, so this check needs no database read either. Tokens are issued with the Traveler's status at that moment: after Verify Email, the app refreshes its tokens to get in.
- Verification Links are valid 24 hours and single-use, and a new link deletes the Traveler's unused ones. sqlite stores only the SHA-256 hash of the secret, in `verification_links`.
- Sign Up sends the email before it commits, so a Sign Up whose email can't be sent (503 `email-not-sent`) saves nothing. The SMTP timeout is short (5 seconds) because the transaction stays open while it sends.
- Sign Up with an Unverified Traveler's email replaces that Traveler. Unverified Travelers older than 7 days are deleted whenever tokens are issued, together with expired refresh tokens.
- `api serve` needs `SMTP_URL` (`smtp://user:pass@host:587`, or `smtps://` for TLS from the start), `MAIL_FROM` and `PUBLIC_URL` (the API's public address, which links start with). With `APP_ENV=dev`, `MAIL_FROM` and `PUBLIC_URL` have local defaults, and without `SMTP_URL` emails are only logged.

## Errors and logging

- Domain packages return plain errors. Expected cases are sentinel errors (`sight.ErrNotFound`), and errors are wrapped with context: `fmt.Errorf("match sight %q: %w", slug, err)`.
- `server/` maps known errors to RFC 9457 problem responses `{type, title, status, detail}`. `type` is a stable kebab-case code that the frontend uses as its i18n key. An unknown error becomes a generic 500, and the real error is only logged.
- Logs use `log/slog` key-value pairs with a request ID. Logs exclude tokens, passwords and photo bytes.

## Tests

Tests send requests to the whole router through `httptest` and check the response. They live in `internal/server/<domain>_test.go` and use the standard `testing` package. `newAPI` gives each test its own migrated in-memory sqlite database, a clock it can move and a fake Mailer that records the emails it is given, so a test can open the Verification Link in one.

Each endpoint has:

- a test that good input returns the expected response
- a test that a missing or invalid access token is rejected, when the route needs Sign In
- one case per error it can return, including each input validation rule, checking the status and the problem `type`

Check an effect through another endpoint (after Sign Up, `GET /travelers/me` returns the Traveler), not by reading tables. Write rows directly only to set up a state that no endpoint can create.

Write each case before the code that makes it pass.

Agreed exceptions, tested directly:

- **Security-critical functions**, such as access token checks and password hashing (`internal/traveler/access_token_test.go`, `password_test.go`). These tests pin the standard itself (algorithm, expiry, hash parameters), so a rewrite to something insecure fails even when every endpoint still works. Endpoint tests then only check that a missing, invalid or expired token is rejected.
- **Migrations and backups** (`internal/db`): no endpoint shows a failed migration or a bad backup, and a bug there loses data.
- **Deleting expired refresh tokens and Unverified Travelers** (`internal/server/traveler_test.go`): the tests that count table rows. No endpoint shows whether an expired row is gone, and without the cleanup the tables grow forever.
- **`openapi_test.go`**: checks that the spec, and so the frontend's types, match the API (ADR-0006). It changes only when the API does.

## Tooling

`make check` runs the `gofmt` check, `go vet`, `go tool staticcheck ./...` (pinned as a tool in `go.mod`) and `go test ./...`.
