# gothic: the UI part of a full-stack Go app

> Status: proof of concept. The model is Model-View-Update inspired by
> [Bubble Tea](https://github.com/charmbracelet/bubbletea). Application logic is
> ordinary Go. Views are `.gth` files and can be composed from pure and
> stateful components. An optional UI kit ships separately.
>
> Scope: gothic is the UI part of a full-stack Go app. It renders on the server, hydrates
> in the browser, and owns the update loop. A backend host is required: Laravel
> Go through
> [laravel-gothic](https://github.com/metruzanca/laravel-gothic),
> [Cathedral](https://github.com/metruzanca/cathedral), or any chi or `net/http`
> server. The chi server, middleware, CSRF, health checks, HTTP helpers,
> sessions, auth, test server, and runnable examples live in Cathedral.

## Overview

gothic uses a superset of Go, similar to templ, to add syntax sugar for views
and state. It compiles a Go application and its `.gth` views into:

- Go server code that renders the initial HTML, and
- JavaScript that dispatches messages, runs `Update`, and patches the DOM
  directly.

The goals:

- Fill the biggest gap in HTMX-style workflows: client state, events, and
  asynchronous server calls without leaving Go.
- Keep server rendering and hydration.
- Avoid a virtual DOM.
- Compile to Go and JavaScript, never WebAssembly, with no npm or bundler on
  the happy path.
- Stay host-agnostic: render a fragment, serve assets, and let the host route
  and authenticate.
- Stay readable to both people and AI agents: plain Go, explicit data flow, and
  compiler errors with source context and hints.

## Why not a hard fork of templ

The original plan called for a hard fork of templ. That is no longer the chosen
path.

- gothic's application model is Bubble Tea-style MVU, not templ's component
  model.
- Embedded Go is parsed with `go/ast`, which is a better fit for a two-target
  compiler than raw Go strings.
- A hard fork of an active upstream means freezing or maintaining merges.
- The compiler needs full control of the Go and JavaScript walkers, hydration,
  and the client runtime.

gothic keeps a bootstrap compiler and may vendor small, attributed pieces of
templ code under MIT where they save real work, especially HTML escaping,
whitespace, and raw-text element handling. Revisit the fork only if templ source
compatibility or a full LSP is required sooner than gothic can build it.

## Application model

Following Bubble Tea:

```go
type Msg = any
type Cmd func() Msg

type Model interface {
	Init() Cmd
	Update(Msg) (Model, Cmd)
	View() Component
}
```

- Messages are any Go values and are handled with a type switch.
- Commands perform work and return a message.
- The model owns `Update`. There is one transition method per model, not one per
  message.
- `Init` returns an optional command.
- The `.gth` view is the source of `View()`. The generator emits the method.

A component can live in the app file or in a separate `.gth` file in the same
package.

```go
// main.go, in the host
app := gothic.NewApp(NewModel())
err := app.RenderDocument(w, r, gothic.Document{})
```

The host routes requests, owns the session and auth, and registers generated
procedures through `gothic.ProcedureRegistrar`.

See [SYNTAX.md](SYNTAX.md) for the current grammar and limits.

## Pipeline

```
pingpong.gth + main.go
    |
gothic generate
    |-- pingpong_gothic.go   prelude + SSR + View method + registrar + client stubs
    |-- pingpong_gothic.js   compiled Init/Update/commands + render + dispatch
    |
go build / go run
    |-- the host serves HTML, the runtime, generated modules, and procedure routes
    |-- embeds the runtime and generated modules with go:embed
```

No npm is required. The generated JavaScript ships as ES modules from the host
binary.

## Runtime loop

Server:

1. Read the initial model.
2. Render `model.View()`.
3. Serialize the model into the page.

Client:

1. Read the serialized model.
2. Adopt the server-rendered DOM.
3. Bind events and lists.
4. Run `Init`.
5. On a message, call `Update(model, msg)`.
6. Replace the model, render directly to the DOM, then run the returned command.
7. When a command returns a message, dispatch it.

Rendering is compiled and direct. Static DOM is created once. Lists are adopted
from the server and reconciled. There is no virtual DOM.

## Current implementation

| Path | Purpose |
|---|---|
| `parser/` | Splits the Go prelude from the views, parses markup and Go expressions, and expands components. |
| `goapp/` | Extracts `Model`, messages, `Init`, `Update`, commands, and the procedure interface from the Go prelude. |
| `generator/` | Emits Go SSR code, the generated `View` method, registrars, and client stubs. |
| `generator/appjs/` | Compiles the supported Go subset and the view into a JavaScript module. |
| `client/runtime/` | Embedded runtime helpers: `list`, `ifBlock`, `text`, `attr`, `classToggle`, `focus`, `on`, `readState`, `rpc`. |
| `client/dev/` | The development overlay client. |
| `cmd/gothic/` | The `gothic generate`, `gothic dev`, and `gothic lsp` CLI. |
| `internal/lsp/` | The language server. |
| `internal/compile/` | The shared compile pipeline. |
| `gothic.go` | `RPCService`, `Msg`, `Cmd`, `Model`, `App`, `Component`, request-scoped app models, and the module registry. |
| `markup.go` | Markup and document rendering, client config, and base paths. |
| `document.go` | The HTML document, metadata, icons, and stylesheets. |
| `assets.go` | The runtime, module, and dev client handler. |
| `procedure.go` | The procedure contract hosts register. |
| `error.go` | Typed errors procedures return to the client. |
| `http.go` | JSON content type and body limit shared with hosts. |
| `scope.go` | The mount base path shared by the server render and the client. |
| `dev.go` | Dev mode, the dev client paths, and the dev scripts. |
| `csrf.go` | The client CSRF header name. |
| `route/` | Path pattern matching shared by the host and the client. |
| `dom/` | Pixel and DOM attribute formatting shared by the server and client. |
| `browser/` | Curated browser APIs, shipped as its own module. |
| `virtual/` | Long-list window math, shipped as its own module. |
| `ui/` | Headless UI kit, shipped as its own module. |

The CLI detects an app file when the `.gth` file has a valid Go prelude with a
`Model` type and a view whose start line begins with `view`.

## Supported now

- one application model per package,
- one `App` view with a single model parameter,
- pure components with a props struct,
- stateful components with a props struct,
- named tag props mapped case-insensitively to struct fields,
- optional pointer props with nil and null semantics,
- props in component `Update`,
- compile-time component expansion and nested pure components,
- children through `gothic.Children` in pure and stateful components,
- stateful components inside children,
- self-contained stateful components with their own model, Init, Update, and view,
- stateful components in static positions, conditional branches, and keyed lists,
- stateful components with internal loops and conditionals as list items,
- stateful components unmount and reset when a branch or list item leaves,
- nested stateful components in static positions, branches, and keyed lists,
- component Update and Init receive the props struct,
- component Init runs once on mount,
- `PropsChanged{Initial: true}` seeds initial state from props,
- component Init and Update commands with an unmount guard,
- components are destroyed before their branch or list item leaves the DOM,
- precompiled external components from installable packages,
- the independently versioned gothic UI kit,
- `Msg = any` with messages as ordinary Go structs,
- `Update` with type and value switches,
- indexing, two-index slicing, map literals, `len`, and `delete`,
- compound assignment and `++`/`--`,
- range loops over slices and maps with `break` and `continue`,
- `append`, field access, assignments, `if err != nil`, and returns,
- commands as functions or closures returning messages,
- `gothic.Batch` and `gothic.Sequence` command composition,
- procedure calls inside commands, awaited in JavaScript,
- typed procedure arguments decoded from JSON,
- direct procedure calls without an `api.` namespace,
- lists over a model field with server-side adoption,
- keyed list reconciliation by `key={ expr }`,
- headless long-list windows through the separate `virtual` module,
- `if`, `else if`, and `else` in views, including inside loops and pure components,
- `for` loops directly inside conditional branches when the body is one element,
- `len` in conditions with null-safe client lowering,
- dynamic attributes, class toggles, and focus bindings,
- message-valued event bindings and event values,
- path, query, and hash state through `LocationChanged`,
- path pattern matching, optional and wildcard segments, and `route.Build`
  through the `route` package,
- `route` links, pushState, replaceState, back, and popstate,
- request-scoped app models,
- curated browser interop through the `browser` module,
- component-to-parent action messages through `emit`,
- App-owned procedures passed to components as action props,
- SSR, model serialization, hydration, and client-side dispatch,
- error handling through messages,
- procedure contracts through an interface embedding `gothic.RPCService`,
- a generated client-only Go stub for each procedure,
- source-context parse and compiler errors with hints,
- a mountable markup, document, asset, and procedure surface for any host,
- a `gothic.Handler` composition of the page, asset, and RPC handlers,
- `PageProps` for naming a page and carrying typed props,
- soft server page visits with `<a visit>`, including back and forward,
- `GothicState` and `StateOf` for choosing the model fields serialized to the
  client,
- a `go/packages` type check of the generated package, procedure arguments,
  and `GothicState`,
- url-encoded procedure calls for no-JS forms, with host redirects and flashed
  validation errors,
- content-hashed module URLs, immutable caching, and an import map for
  component modules,
- a test server in Cathedral for full HTTP tests.

## Not supported yet

- component-declared procedures; procedures are declared once by the app,
- address-of expressions in views,
- controlled components and function-valued props,
- multiple app models,
- Go-callable component functions,
- `switch` in views,
- multiple `App` parameters,
- message serialization beyond JSON,
- `go/packages` type information,
- typed procedure argument validation,
- arbitrary browser globals outside the `browser` module,
- reverse URL building from a pattern outside `route.Build`,
- `gothic:json` manifests,
- formatter and source maps,
- a server-routed page mode for hosts that want Inertia-style page visits.

## Next steps

1. `go/packages` type information inside the view compiler and language
   server.
2. A manifest for hosts that copy or preload modules.
3. Formatter and source maps.
4. Selective vendoring of templ's HTML and whitespace handling with tests.

## Risks

- The Go-to-JavaScript compiler subset grows with every app feature. Map reads,
  map key order, integer division, and slice aliasing differ from Go.
- Client-only Go stubs for procedures are a prototype shortcut.
- `Msg = any` gives up compile-time exhaustiveness. Bubble Tea accepts this; we
  can add optional validation later.
- Pure components are compile-time expanded, so reuse duplicates generated
  markup and components are not callable from Go.
- Stateful component support is still narrow: no declared procedures, and
  children must render in a static region. Prop change detection is
  reference-based. Props seed state through `PropsChanged{Initial: true}`, not a
  constructor. Commands are guarded after unmount, but there is no general
  cancellation.
- The external UI manifest and generated UI module must stay in sync.
- Conditional branches and keyed list removal rebuild DOM, destroy component
  instances, and reset component state. State held only in the DOM, such as
  caret position, is lost. Destroy guards late command results but does not
  cancel the work.
- The `browser` module is deliberately small. Any new browser API is a design
  decision, not an arbitrary escape hatch.
- The model is serialized whole unless it implements `GothicState`.
- Markup correctness is now ours. Selective vendoring and golden tests are the
  mitigation.
- The client runtime is revalidated rather than hashed, and generated
  JavaScript is not yet minimized.
- The type check runs after generation and needs a Go module; an app outside a
  module skips it.
- Form calls are url-encoded only and need a struct argument; multipart uploads
  are not handled.
- Errors stop at the first failure. Hints are hand-written and need coverage as
  new checks are added.

## Prior art

- **Bubble Tea**: the direct model for `Msg`, `Cmd`, `Init`, `Update`, and
  model-owned transitions.
- **Lustre**: MVU in a non-JavaScript language, with managed effects. It uses a
  virtual DOM; gothic borrows the architecture, not the rendering.
- **templ**: the inspiration for the view language and the source of selective
  vendoring ideas.
- **Svelte**, **Solid**, **Gea**: compile-time direct DOM updates.
- **huma**, **Fuego**, **chi**: OpenAPI and routing on `net/http`.
