# Repository map

The active project lives in one repository: `gothic`. Run `mise run check`
from its root. That check covers core, nested modules, examples, Laravel, and
the documentation site.

Archived repositories:

- `cathedral`, `laravel-gothic`, and `gothic-todomvc` are archived. Their code
  lives here in `examples/`, `laravel/`, and `examples/todomvc/`.
- `get-hired` and `sherpa` stay frozen on their pinned gothic and Cathedral
  versions until their frameworks settle.

User-facing reference and guide pages are mirrored between `docs/` and
`site/content/docs/`: `SYNTAX.md`, `PITCH.md`, `MODULES.md`, `PLAN.md`,
`RELEASING.md`, and `docs/guide/*.md`. `mise run check` fails when a mirrored
pair differs. Maintainer-only pages such as this one and
`docs/KNOWN_LIMITATIONS.md` live only in `docs/`.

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
| `site/` | Documentation site served at gothic.run, with its own markdown in `site/content/` |

## Adding a client feature

Client-side behavior crosses several layers. Check each one when adding a
method, message, helper, or runtime primitive:

- `goapp/goapp.go` parses model methods (`Init`, `Update`, `Load`,
  `Subscriptions`, `Destroy`) and the `Procedures` interface.
- `internal/goview/translate.go` translates Go view functions into parser
  templates.
- `internal/compile/` discovers view packages, wires procedures and loaders, and
  type-checks generated Go glue.
- `generator/appjs/appjs.go` compiles the client Go subset, views, commands,
  and `gothic.*` or `time.*` helpers to JavaScript.
- `client/runtime/gothic.js` holds the loop, lifetimes, subscriptions, RPC,
  rendering helpers, and browser integration.
- `client/runtime/gothic.test.js` tests runtime behavior. `generator/appjs`
  tests readable generated JavaScript. Example tests assert served modules and
  rendered behavior. `examples/effects/headless.test.mjs` exercises a minified
  generated module without a DOM through its `__gothicTest` surface.
- Streaming procedures cross `goapp` channel parsing, `generator` glue stubs,
  `handler.go` server-sent events, and the runtime stream subscription.
- Run `mise run generate` to update committed artifacts, then `mise run check`.

During local multi-repo development, use an untracked `go.work` file in each
consumer repository. Do not commit `replace github.com/metruzanca/gothic => ...`
lines in `go.mod`. Releases pin published versions after core and UI are tagged.
