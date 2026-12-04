# AI TOUR GUIDE APPLICATION

A Traveler points the camera at a Sight (a Landmark, Natural Site or Artwork). The app identifies it and shows a short Description, a Detailed one when enough is known, and can read it aloud in the Traveler's chosen language. At launch, Travelers connect their own AI Provider key (Anthropic, Google or OpenAI).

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

### be

```sh
cd be
go run ./cmd/api          # listens on :8080 (override with ADDR=:9000)
curl localhost:8080/health
go test ./...
```

### fe

```sh
cd fe
npm install
npm run dev               # vite dev server (also reachable on your LAN)
npm run build             # web build into dist/
npm run sync              # build + copy into ios/ and android/
npm run ios               # build, sync, run on iOS simulator/device (needs Xcode)
npm run android           # build, sync, run on Android emulator/device (needs Android Studio / JDK)
npm run open:ios          # open the native project in Xcode
```
