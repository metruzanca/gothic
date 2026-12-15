# Repository map

The gothic project spans several local repositories. Keep multi-repo changes on
matching branches and check them sequentially with `scripts/check-all.sh`.

| Repository | Local path | Role | Check |
|---|---|---|---|
| gothic | `../gothic` | Core compiler, runtime, `html` views, `ui`, `browser`, `virtual` | `mise run check` |
| cathedral | `../cathedral` | Reference server, sessions, auth, examples | `mise run check` |
| laravel-gothic | `../laravel-gothic` | Laravel Go integration and TodoMVC example | `mise run check` |
| gothic.run | `../gothic.run` | Documentation site | `mise run check` |
| gothic-todomvc | `../gothic-todomvc` | Standalone TodoMVC example | `go generate ./src && go test ./...` |
| get-hired | `../get-hired` | Personal job board app | `go generate ./... && go test ./...` |
| sherpa | `../sherpa` | Bot with gothic admin app | `go generate ./internal/admin && go test ./...` |

Generated view artifacts live beside the Go view package:

- `*_gothic.js` is the compiled client module.
- `*_gothic.go` embeds that module and holds procedure registration and client stubs.
- `*_components_gothic.js` holds stateful component islands.
- `ui/gothic-components.json` lists external stateful components.

Core source layout:

| Path | Purpose |
|---|---|
| `html/` | Plain Go view builder and server renderer |
| `internal/goview/` | Translates Go view functions into the client compiler AST |
| `internal/compile/` | Discovers Go view packages, emits JS and Go glue |
| `generator/appjs/` | Compiles the client Go subset and views into JavaScript |
| `client/runtime/` | Runtime helpers for text, lists, branches, attrs, events, RPC |
| `cmd/gothic/` | `gothic generate` and `gothic dev` |
| `gothic.go` | Model, Msg, Cmd, App, Component, documents, assets |
| `route/` | Path matching shared by server and client |
| `dom/` | Attribute formatting helpers |
| `browser/` | Curated browser APIs |
| `virtual/` | Long-list window math |
| `ui/` | Headless UI kit |

During local multi-repo development, use an untracked `go.work` file in each
consumer repository. Do not commit `replace github.com/metruzanca/gothic => ...`
lines in `go.mod`. Releases pin published versions after core and UI are tagged.

Cathedral owns server, session, auth, CSRF, and `gothicest`; those packages moved
out of core gothic. The Laravel integration and all example apps are consumers
of the core modules.
