# Examples

Working gothic apps live in this directory. Each example uses chi and standard
`net/http` unless noted. Most examples share the `github.com/metruzanca/gothic/examples`
module; Gothicbook is its own nested static-site module.

| Example | Shows | Run |
|---|---|---|
| [`guestbook`](guestbook) | Procedures, keyed list, request-scoped model | `cd guestbook && go run .` |
| [`components`](components) | Pure and stateful components | `cd components && go run .` |
| [`nested`](nested) | Nested islands, slots, and `html.Emit` | `cd nested && go run .` |
| [`pages`](pages) | Page-scoped state and loaders | `cd pages && go run .` |
| [`todomvc`](todomvc) | SQLite persistence, procedures, keyed editing | `cd todomvc && go run ./cmd/todomvc` |
| [`router`](router) | Client routing and deep links | `cd router && go run .` |
| [`virtual`](virtual) | Windowed long lists with `gothic/virtual` | `cd virtual && go run .` |
| [`effects`](effects) | Timers, latest commands, subscriptions, streams, command failures | `cd effects && go run .` |
| [`gothicbook`](gothicbook) | The headless UI kit static site | `cd gothicbook && go run .` |

From the repository root, `go generate ./examples/...` regenerates committed
view artifacts where needed. Set `PORT` to change the port from `8080`.
Gothicbook is a static site: `go run .` writes `out/` and exits. Preview it with
`python3 -m http.server --bind 0.0.0.0 --directory out 8080`.

## Railway services

The Gothic Railway project runs these services from this repository:

| Service | Repository path | Build |
|---|---|---|
| `Gothic Docs` | `/site` | Railpack, `site/railpack.json` |
| `Gothic UI` | `/examples/gothicbook` | Railpack, `gothicbook/railpack.json` |
| `todomvc` | `/examples` | Railpack, `examples/railpack.json` |

`Gothic Docs` serves <https://gothic.run>. Its markdown content is embedded from
`site/content/`, not from the repository-root `docs/`.
