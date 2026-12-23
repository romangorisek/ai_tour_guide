# Frontend (Vue + Capacitor)

A Vue 3 app, shipped to iOS and Android through Capacitor. Identification runs here: the app calls the **AI Provider** directly with the Traveler's own key, stored in secure storage on the device (ADR-0001, ADR-0002).

## Language and components

- TypeScript in `strict` mode.
- Components use `<script setup lang="ts">` and the Composition API.

## Folders

```
src/
  views/        route-level pages, which compose components and read stores
  components/   every reusable component, in one flat folder
  stores/       Pinia stores, one per domain concept (traveler.ts, captures.ts, sights.ts, guideLanguage.ts, …)
  services/     plain TypeScript with no Vue or Pinia imports
    ai/         one module per AI Provider behind a shared AiProvider interface
    native/     wrappers around @capacitor/* plugins (camera, secure storage, Read Aloud)
    identification.ts, wikidata.ts, slug.ts, …
  api/          client.ts (fetch wrapper, auth) + types generated from be/openapi.json
  i18n/         en.json, sl.json, …
  styles/       global CSS (see Styling)
```

How the layers call each other:

- Views and components read and act through stores.
- Stores call services and `api/`.
- Services hold no state.
- Native features go through the `@capacitor/*` plugin wrappers in `services/native/`, never directly from a component.

## API client and auth

- `api/client.ts` knows nothing about Pinia. `main.ts` wires it to the traveler store with `configureAuth({ getAccessToken, refresh, onTokensChanged, onSignedOut })`.
- Each request attaches the access token. On a 401, the client runs one shared refresh (concurrent 401s wait on the same one), retries the request once, and calls `onSignedOut` if that fails.
- The access token lives only in the Pinia store. The refresh token lives in `localStorage` for now (moving it to secure storage is a separate issue), and the app reads it at startup to refresh before the router decides where to go.
- Requests that must not trigger a refresh (Sign Up, Sign In, refresh, Sign Out) pass `auth: false`.
- RFC 9457 problem responses become a typed `ApiError`. Its `type` is the i18n key for the message shown to the Traveler. AI Provider failures, such as a bad key or used-up quota, are reported as errors in the Traveler's **AI Connection**.
- API types come from `openapi-typescript`. Regenerate them whenever `be/openapi.json` changes.

## i18n

- The **Guide Language** sets the app's own text as well as Insights and Read Aloud.
- App text comes from hand-written JSON files in `i18n/`, falling back to English for any language without a file.
- i18n keys use glossary terms; the English values use the plain screen words listed under Wording in `docs/design-system.md`.

## Styling

- `docs/design-system.md` records the type, colour, spacing, components and layout patterns, and when not to use each. Read it before styling anything.
- Styling is hand-written CSS with no framework.
- Global files live in `src/styles/`, and `app.css` only `@import`s them in this order: `variables.css`, `reset.css`, `typography.css`, `layout.css`, `buttons.css`, `forms.css`, `feedback.css`, `utilities.css`.
- Each file styles one family of elements. Add a new file for a new family.
- Component-specific styles go in `<style scoped>`.
- Colors, spacing, font sizes, radii, shadows and z-index come from `variables.css` custom properties.

## Tests

The only frontend tests are Playwright flows in `e2e/`, against the web build. A flow does what a Traveler does and checks what they then see: open the list → tap add → fill in the form → save → the list shows the new item.

- Import `test` from `e2e/fixtures.ts`, not from `@playwright/test`. It starts the real Go API for each test on its own fresh, migrated database.
- `test.use({ seed: "<name>.sql" })` fills that database for a test file or a `describe` group. The SQL sits next to the spec.
- AI Provider and Wikidata requests come from the app (ADR-0002), so tests answer them with `page.route` and recorded real responses saved as JSON fixtures. Each test can force Identified, Unidentified or Unsupported. A request to another host that no test fakes is blocked.
- Flows are described in glossary language and select elements by role or visible text.
- Assert through the UI.

Agreed exception: `src/api/client.test.ts` (Vitest) covers several requests sharing one token refresh. When a page sends several requests at once, move these cases to a flow and remove Vitest. Add no other Vitest tests.

## Tooling

`npm run check` runs `prettier --check`, `vue-tsc` and `vitest run`. `npm run e2e` builds the API and the app, then runs the Playwright flows. It needs Go, and `npx playwright install chromium` once.
