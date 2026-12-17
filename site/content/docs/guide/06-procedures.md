# 06 Procedures

Procedures are typed server functions called from the browser. They connect the
client update loop to your database, session, or service code without a hand-
written JSON endpoint.

## Declare procedures

Declare the app's procedures on one interface that embeds `gothic.RPCService`:

```go
type Procedures interface {
	gothic.RPCService
	IncrementServer(ctx context.Context) (int, error)
}
```

A procedure method takes a context and zero or one typed argument, and returns a
result and an error. The context is the server request context. The argument and
result are ordinary Go values encoded as JSON:

```go
type AddArgs struct {
	Text string `json:"text"`
}

type Procedures interface {
	gothic.RPCService
	Add(ctx context.Context, args AddArgs) (Item, error)
}
```

`gothic generate .` reads this interface and emits two things:

- A client stub such as `func IncrementServer() (int, error)` in the generated
  Go glue. Calling the stub in the browser sends a same-origin `POST` to
  `/_gothic/rpc/IncrementServer`.
- `RegisterProcedures(reg gothic.ProcedureRegistrar, impl Procedures)` in the
  generated Go glue. The host calls it to bind the interface to a server
  implementation.

Client stubs are browser-only. Calling one on the server panics.

## Call from Update

Call the generated stub inside a command returned from `Update` or `Init`, so
the browser stays responsive while the request runs:

```go
type ServerIncrementClicked struct{}
type ServerIncremented struct{ Count int }
type ServerFailed struct{ Message string }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case ServerIncrementClicked:
		return m, func() gothic.Msg {
			count, err := IncrementServer()
			if err != nil {
				return ServerFailed{Message: err.Error()}
			}
			return ServerIncremented{Count: count}
		}
	case ServerIncremented:
		m.ServerCount = msg.Count
	case ServerFailed:
		m.Error = msg.Message
	}
	return m, nil
}
```

Commands are `func() gothic.Msg` closures. Compose several with `gothic.Batch`
or `gothic.Sequence`, and return a message for every success and failure path.

Client procedure calls are bound to the command's lifetime. Disposing a
component or app, or replacing a previous `gothic.Latest` command, aborts the
HTTP request. If a command lets a procedure error escape instead of handling it,
the runtime dispatches `gothic.CommandFailed` with the procedure name, message,
and code.

## Streaming procedures

A procedure method can return a receive channel of a named message struct:

```go
type LogLine struct{ Text string }

type Procedures interface {
	gothic.RPCService
	Watch(ctx context.Context, label string) (<-chan LogLine, error)
}
```

The generated client stub returns `gothic.Stream`, which is passed to
`gothic.OnStream` in a model's `Subscriptions` method. Each channel element is
delivered to `Update` as a `LogLine` message. Streams use server-sent events on
the same `POST /_gothic/rpc/<name>` route, stop when the subscription is removed
or disposed, and report failures as `gothic.StreamFailed`.

The standard `gothic.RPC` and `gothic.Handler` hosts support streaming
procedures. The Laravel adapter does not yet stream channels and responds with
`streaming_not_supported`. See
[Effects and subscriptions](07-effects.md#streaming-procedures) for the full
pattern.

## Implement on the server

The implementation is ordinary Go on your host. It owns the database, session,
or shared state, and the context carries the request:

```go
type counter struct {
	mu    sync.Mutex
	count int
}

func (c *counter) IncrementServer(ctx context.Context) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
	return c.count, nil
}
```

Return `gothic.Error` or its helpers to choose the HTTP status, stable error
code, and per-field messages the client receives:

```go
type SetArgs struct {
	Count int `json:"count"`
}

func (c *counter) Set(ctx context.Context, args SetArgs) error {
	if args.Count < 0 {
		return gothic.Invalid("invalid_argument", "count must not be negative", map[string]string{
			"count": "must be zero or greater",
		})
	}
	return nil
}
```

Plain errors become internal server errors. Wrap sensitive causes with
`gothic.Internal` so the log keeps the cause and the client gets a safe message.

## Wire the server

The generated `RegisterProcedures` takes any `gothic.ProcedureRegistrar`. On a
plain `net/http` server, collect the generated procedures with
`gothic.ProcedureList` and mount the RPC handler:

```go
//go:generate go tool gothic generate .

func main() {
	counter := &counter{}
	var procedures gothic.ProcedureList
	RegisterProcedures(&procedures, counter)

	app := gothic.NewApp(Model{})
	mux := http.NewServeMux()
	mux.Handle("GET /_gothic/{path...}", gothic.Assets())
	mux.Handle("POST /_gothic/rpc/{name}", gothic.RPC(procedures))
	mux.Handle("GET /{path...}", gothic.PageHandler(app, gothic.Document{Title: "Counter"}))
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

`gothic.Handler(app, procedures, doc)` composes the page, assets, and RPC routes
on a stdlib mux when you do not need extra routes.

With chi, mount the same pieces on a router:

```go
r := chi.NewRouter()
r.Handle("/_gothic/*", gothic.Assets())
r.Method(http.MethodPost, "/_gothic/rpc/{name}", gothic.RPC(procedures))
r.Handle("/*", gothic.PageHandler(app, gothic.Document{Title: "Counter"}))
```

The examples under `examples/` use this shape.

With the Laravel adapter, register on the Laravel router so procedures run
through its session, CSRF, validation, and error handling:

```go
RegisterProcedures(gothiclaravel.NewRegistrar(route), procedures{})
```

See the [Laravel guide](https://gothic.run/guides/laravel) for the full host
setup.

`gothic.RPC` accepts JSON and enforces POST, JSON or form content type,
same-origin checks, and a request body limit. Hosts that own sessions or CSRF
should register procedures through their own registrar instead, as the Laravel
adapter does.

## Limits

- One `Procedures` interface per app.
- All apps share one procedure registry on the server, so page-specific
  procedures belong on the same interface with a naming convention.
- Pages and components can call app procedures, but cannot declare their own.

See [Views reference](../SYNTAX.md#procedures) for the reference summary.
