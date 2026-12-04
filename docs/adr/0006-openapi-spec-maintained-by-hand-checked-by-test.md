# The OpenAPI spec is written alongside the code and checked by a test

Go handlers are the source of truth for the API. `be/openapi.json` is written and updated (usually by AI) in the same change as any endpoint change. A test using only the standard library fails if the spec's routes or schema fields differ from the registered routes and the `json` tags of the request and response structs. The frontend generates its TypeScript types from the spec with `openapi-typescript`, a development-only tool. We chose this to keep the backend on plain `net/http` with no runtime dependency, while still catching a spec that has drifted from the code.

## Considered Options

- **Huma**: generates the spec from Go types so it can't drift, but adds a runtime dependency and its own handler style.
- **swag**: generates the spec from comments, which drift just like a hand-written spec, and by default produces the older Swagger 2.0 format.
- **Spec-first with generated code**: brings in code generators and puts the API's source of truth outside the Go code.
