# AI TOUR GUIDE APPLICATION

A Traveler points the camera at a Sight (a Landmark, Natural Site or Artwork). The app identifies it and shows a short Insight, a Detailed one when enough is known, and can read it aloud in the Traveler's chosen language. At launch, Travelers connect their own AI Provider key (Anthropic, Google or OpenAI).

- Domain language: [GLOSSARY.md](GLOSSARY.md)
- Decisions and why: [docs/adr/](docs/adr/)
- Coding standards: [AGENTS.md](AGENTS.md), [be/AGENTS.md](be/AGENTS.md), [fe/AGENTS.md](fe/AGENTS.md)

## Project structure

The goal is to have as few dependencies as possible.

### fe

Vue 3 + TypeScript + Vite + vue-router + Pinia, styled with hand-written CSS. Native iOS and Android apps are built with Capacitor (`fe/ios`, `fe/android`).

### be

REST API in Go on plain `net/http`. Data is stored in sqlite (`modernc.org/sqlite`) using hand-written SQL, and media files in simple file storage.


## Running locally

From the repo root:

```sh
make check                # be: gofmt, vet, staticcheck, tests; fe: prettier, vue-tsc, vitest
make e2e                  # Playwright flows (first run `npx playwright install chromium` in fe/)
```

### Docker

```sh
docker compose up --build # app on http://localhost:8000, API under /api (PORT=9000 to change)
docker compose down       # stop; the sqlite database stays in the `data` volume
docker compose down -v    # stop and delete the database
```

nginx serves the web build and proxies `/api/*` to the Go API, which migrates its database on startup (`APP_ENV=dev`). Emails, such as Verification Links, land in Mailpit's inbox on http://localhost:8025.

### be

Needs Go 1.26 (an older `go` downloads it automatically).

```sh
cd be
export JWT_SECRET=$(openssl rand -hex 32)  # required, at least 32 bytes
go run ./cmd/api          # local dev server on :8080: migrates data/app.db on startup, logs emails instead of sending them
curl localhost:8080/health
make check                # gofmt check, go vet, staticcheck, go test
```

In production, migrate and serve are separate steps:

```sh
api migrate               # backs up to backups/<timestamp>.db next to the database, then migrates
api serve                 # refuses to start while migrations are pending (APP_ENV=dev migrates instead)
```

Environment:

- `JWT_SECRET` (required, at least 32 bytes): signs access tokens.
- `SMTP_URL` (required): the email provider, as `smtp://user:pass@host:587` (STARTTLS) or `smtps://user:pass@host:465`.
- `MAIL_FROM` (required): the sender, such as `AI Tour Guide <noreply@example.com>`.
- `PUBLIC_URL` (required): the API's public address, such as `https://example.com/api`. Verification Links start with it.
- `ADDR` (default `:8080`), `DB_PATH` (default `data/app.db`).
- `APP_ENV=dev`: migrates on startup, gives `MAIL_FROM` and `PUBLIC_URL` local defaults, and without `SMTP_URL` only logs emails.

### fe

```sh
cd fe
npm install
npm run dev               # vite dev server (also reachable on your LAN)
npm run check             # prettier --check, vue-tsc, vitest run
npm run e2e               # Playwright flows; builds the API and the app first (needs Go)
npm run e2e:ui            # the same flows in a window: run one and step through what the page showed
npm run gen:api           # regenerate src/api/schema.d.ts after be/openapi.json changes
npm run build             # web build into dist/
npm run sync              # build + copy into ios/ and android/
npm run ios               # build, sync, run on iOS simulator/device (needs Xcode)
npm run android           # build, sync, run on Android emulator/device (needs Android Studio / JDK)
npm run open:ios          # open the native project in Xcode
```
