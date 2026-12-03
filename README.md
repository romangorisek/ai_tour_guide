# AI TOUR GUIDE APPLICATION

Point of the application is a simple interface that allows travelers to capture a scene with a camera an AI will recognize what is on the picture and offer some info about it.
There could be some option to show like a short wiki, or even have an AI voice guide that tells you about the thing you are looking at.

## Project structure and technical decisions

The goal is to have as little dependencies as possible.

### fe

Front end folder. Plain Vue 3 + Vite + vue-router, styled with hand-written CSS. Native iOS and Android apps are built with Capacitor (`fe/ios`, `fe/android`).

### be

Backend rest api written in Go, plain net/http. Uses a sqlite db to store data. Simple file storage to store the media files.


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
