# Repository map

The active project lives in two local repositories. Check them sequentially
with `scripts/check-all.sh` from `gothic`.

| Repository | Local path | Role | Check |
|---|---|---|---|
| gothic | `../gothic` | Core compiler, runtime, `html` views, `ui`, `browser`, `virtual`, `laravel`, `examples` | `mise run check` |
| gothic.run | `../gothic.run` | Documentation site | `mise run check` |

Frozen or archived repositories:

- `cathedral` is archived. Old pinned versions remain fetchable for consumers
  that still require it.
- `laravel-gothic` is archived after the adapter moved to `gothic/laravel`.
- `get-hired` and `sherpa` stay on their pinned gothic and Cathedral versions
  until their frameworks settle.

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
| `laravel/` | Laravel Go adapter nested module |
| `examples/` | Run examples using chi and standard `net/http` |

During local multi-repo development, use an untracked `go.work` file in each
consumer repository. Do not commit `replace github.com/metruzanca/gothic => ...`
lines in `go.mod`. Releases pin published versions after core and UI are tagged.
