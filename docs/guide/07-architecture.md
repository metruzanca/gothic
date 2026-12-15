# 07 Architecture

Gothic is a compiler and a small runtime.

## Pipeline

```
app.go
  |
gothic generate
  |-- app_gothic.js              compiled Init, Update, commands, render, and bindings
  |-- app_gothic.go              embed, module registration, procedures, client stubs
  |-- app_components_gothic.js   stateful component islands, when present
```

Server rendering executes the hand-written Go view functions directly. The
generator reads plain Go source, translates the view subset into the client
compiler AST, and emits JavaScript. Generated Go is small glue and embeds its
sibling JavaScript with `//go:embed`.

## Server rendering

The server renders the initial model to HTML, adds hydration markers, and writes
the model into a state script:

```html
<script type="application/json" data-gothic-state="app">...</script>
```

Stateful components each get a wrapper, a state script, and an island id.

## Hydration and updates

On load the client:

1. Reads the serialized state.
2. Adopts the server DOM instead of rebuilding it.
3. Binds events, attributes, classes, focus, branches, and lists.
4. Runs `Init`.
5. On a message, calls `Update`, replaces the model, patches the DOM, and runs
   the returned command.

Text updates use comment markers. Lists are adopted and reconciled by key.
Branches swap only when the condition changes. There is no virtual DOM.

## Modules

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

## Diagnostics

`go build`, `go vet`, and gopls check view functions as normal Go. The generator
reports subset or hydration errors with file, line, source excerpt, caret, and a
hint.

## Limits

- one app model and `App` per package
- view functions compile a Go subset for the browser
- no source maps or JavaScript minification
- no formatter for JS output
