# 07 Effects and subscriptions

Not every message comes from a DOM event. Timers, window resizes, tab
visibility, and network state also change what the app should show. In gothic
those sources are declared from model state, and the client runtime owns their
lifetimes.

The model stays the single owner of state. Effects deliver ordinary messages to
`Update`, and the runtime starts, stops, and cleans up the underlying browser
resources.

## Timers

`gothic.Tick` waits for a duration and then delivers a message:

```go
type SearchRequested struct{ Query string }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case QueryChanged:
		query := msg.Query
		return m, gothic.Tick(300*time.Millisecond, SearchRequested{Query: query})
	}
	return m, nil
}
```

Use Go duration constants such as `time.Millisecond`, `time.Second`, and
`time.Minute`. A timer is cancelled when the app or component that started it
is disposed or unmounted.

Use `Tick` for one-shot delays. For repeated work, declare an `Every`
subscription from `Subscriptions` instead of chaining ticks.

## Cancelling superseded commands

`gothic.Latest` cancels the previous command started from the same call site:

```go
case SearchRequested:
	query := msg.Query
	return m, gothic.Latest(func() gothic.Msg {
		result, err := Search(query)
		if err != nil {
			return SearchFailed{Message: err.Error()}
		}
		return SearchLoaded{Result: result}
	})
```

Use it for debouncing and for requests that must not overwrite newer state.
Combining the two helpers debounces input and cancels stale work:

```go
case QueryChanged:
	query := msg.Query
	return m, gothic.Latest(gothic.Tick(300*time.Millisecond, SearchRequested{Query: query}))
```

The previous `Latest` command is aborted when a new one starts at the same call
site. Aborted procedure calls and timers do not deliver messages.

## Command failures

A command that throws or rejects in the browser does not disappear. The runtime
catches it and delivers a built-in message to `Update`:

```go
case gothic.CommandFailed:
	m.Error = msg.Message
	// msg.Procedure is the RPC name when known.
	// msg.Code is the error code when known.
```

A procedure call whose error is not handled rejects the command and produces
`CommandFailed`. Commands that handle procedure errors themselves and return a
normal message continue to work unchanged. Intentional cancellation from
`Latest`, unmount, or dispose is not reported as a failure.

## Runtime and loader errors

If `Update` throws, the loop keeps running and dispatches a built-in message:

```go
case gothic.RuntimeError:
	m.Error = msg.Message
	// msg.Phase is "update".
```

If handling `RuntimeError` also throws, the runtime reports the error instead
of redispatching it forever. Errors thrown while rendering are reported the
same way: to the console and, in dev mode, in a page overlay. They do not wedge
the message queue.

A failed component `Load` keeps the initial model and still runs `Init`. It also
dispatches `gothic.LoadFailed` to the component so it can render an error or
retry state:

```go
case gothic.LoadFailed:
	m.LoadError = msg.Message
```

## Subscriptions

Declare external event sources with an optional `Subscriptions` method. The
runtime calls it after mount and after every update, diffs the returned list
against the active sources, and starts or stops sources as needed:

```go
type Model struct {
	Polling bool
	Polls   int
}

type Poll struct{}

func (m Model) Subscriptions() []gothic.Sub {
	if !m.Polling {
		return nil
	}
	return []gothic.Sub{
		gothic.Every(time.Second, Poll{}),
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case Poll:
		m.Polls++
	}
	return m, nil
}
```

Removing a source from the returned slice stops it immediately. Changing an
interval duration restarts the timer. Subscriptions are owned by the app or
component lifetime and stop when the app is replaced or the component unmounts.

Each subscription helper call is keyed by its call site. Return a fixed list of
helper calls instead of generating duplicate calls from a loop.

## Global browser sources

Gothic includes subscriptions for whole-window state. They work in the app
model and in stateful component models.

| Helper | Delivered message | When it fires |
|---|---|---|
| `gothic.Every(d, msg)` | `msg` | Delivers the message every interval while active |
| `gothic.OnVisibility()` | `gothic.VisibilityChanged{Visible bool}` | The tab becomes visible or hidden |
| `gothic.OnOnline()` | `gothic.OnlineChanged{Online bool}` | The browser goes online or offline |
| `gothic.OnResize()` | `gothic.Resize{Width, Height int}` | Once when started and again whenever the window resizes |

### Watching the viewport with OnResize

`gothic.OnResize()` reports window viewport dimensions. It emits an initial
`gothic.Resize` as soon as the source starts, so the first update does not wait
for the user to resize the window:

```go
type Model struct {
	Width   int
	Height  int
	Compact bool
}

func (m Model) Subscriptions() []gothic.Sub {
	return []gothic.Sub{
		gothic.OnResize(),
	}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case gothic.Resize:
		m.Width = msg.Width
		m.Height = msg.Height
		m.Compact = msg.Width < 640
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.ClassIf(m.Compact, "compact")},
		html.Text(m.Width),
		html.Static("x"),
		html.Text(m.Height),
	)
}
```

Resize events can fire rapidly. Keep `Update` cheap, skip unchanged dimensions,
or debounce expensive follow-up work with `Tick` and `Latest`:

```go
case gothic.Resize:
	if m.Width == msg.Width && m.Height == msg.Height {
		return m, nil
	}
	m.Width = msg.Width
	m.Height = msg.Height
	m.Compact = msg.Width < 640
```

`OnResize` measures the window viewport, not an individual element. For
element measurements, use CSS or a browser measurement helper.

When several components need the same dimensions, subscribe once in the root
model and pass the values down through props or messages. Declare `OnResize` in
a component when that component alone needs the viewport size.

### Pausing work when hidden or offline

Global state combines well with conditional subscriptions:

```go
func (m Model) Subscriptions() []gothic.Sub {
	subs := []gothic.Sub{
		gothic.OnVisibility(),
		gothic.OnOnline(),
	}
	if m.Visible && m.Online {
		return append(subs, gothic.Every(time.Second, Poll{}))
	}
	return subs
}
```

Handle `gothic.VisibilityChanged` and `gothic.OnlineChanged` in `Update` to
update `m.Visible` and `m.Online`. While either is false, the polling source is
not returned, so the runtime stops the interval and restarts it when conditions
allow.

## Component subscriptions

Stateful components use the same `Subscriptions` method. Each mounted instance
owns its own subscriptions, commands, and timers:

```go
func (m ClockModel) Subscriptions() []gothic.Sub {
	if !m.Running {
		return nil
	}
	return []gothic.Sub{gothic.Every(time.Second, Tick{})}
}
```

Unmounting a component clears its timers, stops its subscriptions, aborts its
in-flight commands and loaders, and delivers `gothic.CommandFailed` for rejected
commands to the component's `Update`. See [Components](03-components.md) for the
component model and `PropsChanged` lifecycle.

## Lifetimes and Destroy

Commands, timers, procedures, subscriptions, and loaders belong to the app or
component lifetime. The runtime disposes that lifetime when a component
unmounts, when a client navigation replaces the app, or when the page unloads.
Disposal aborts in-flight work with an `AbortSignal`, clears timers, stops
subscriptions, and ignores late results.

Define an optional `Destroy` method for resources the runtime does not manage:

```go
func (m Model) Destroy() {
	// Runs once after automatic cleanup on dispose.
}
```

`Destroy` runs after the runtime has already disposed commands, timers, and
subscriptions. Use it for user-owned cleanup that does not belong to a
subscription.

## Sending messages from browser code

When browser code outside Go event bindings needs to notify the app, inject a
message through the send bridge described in
[Browser interop](05-browser.md#send-bridge). Injected messages go through the
same queue and lifetime cleanup as view events.

## Streaming procedures

A procedure can return a receive channel instead of one result. Gothic streams
each channel element to the client and feeds it into the message loop as a
subscription.

Declare a channel result on the procedure interface:

```go
type LogLine struct{ Text string }

type Procedures interface {
	gothic.RPCService
	Watch(ctx context.Context, label string) (<-chan LogLine, error)
}
```

The generated client stub returns `gothic.Stream`. Subscribe to it from
`Subscriptions` with `gothic.OnStream`:

```go
func (m Model) Subscriptions() []gothic.Sub {
	if !m.Watching {
		return nil
	}
	return []gothic.Sub{gothic.OnStream(Watch(m.WatchLabel))}
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case LogLine:
		m.LastLine = msg.Text
	case gothic.StreamFailed:
		m.Error = msg.Message
	}
	return m, nil
}
```

The channel element must be a named message struct that `Update` can type
switch on. The server-side handler ranges the channel using the request context,
so cancelling the subscription closes the request and lets your producer stop:

```go
func (s *service) Watch(ctx context.Context, label string) (<-chan LogLine, error) {
	lines := make(chan LogLine)
	go func() {
		defer close(lines)
		for next := range source(ctx) {
			select {
			case lines <- LogLine{Text: next}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return lines, nil
}
```

Streams travel as server-sent events over the same `POST /_gothic/rpc/<name>`
route as ordinary procedures. Removing the subscription, changing its
arguments, or disposing the lifetime aborts the request. A failed stream
delivers `gothic.StreamFailed{Procedure, Message, Code}` to `Update`.

The standard `gothic.RPC` and `gothic.Handler` hosts support streams. The
Laravel adapter currently answers streaming procedures with
`streaming_not_supported`.

## Headless tests

Generated app modules can run without a DOM for deterministic tests. Loaded
without `document`, the module skips rendering and exposes `__gothicTest`:

```js
globalThis.__gothicTestModel = { Count: 0 }
const mod = await import("./app_gothic.js")
const app = mod.__gothicTest

app.send({ tag: "Clicked" })
app.flush()
console.log(app.model.Count)
app.dispose()
```

`send` injects a message, `model` reads the current model, `flush` runs the
render callback and drains the queue, and `dispose` runs lifetime cleanup. Stub
`globalThis.fetch` to provide procedure responses, and use Node mock timers for
`Tick` and `Every`. See
[`examples/effects/headless.test.mjs`](https://github.com/metruzanca/gothic/tree/main/examples/effects/headless.test.mjs)
for tick, command failure, and SSE stream coverage.

## Complete example

The [`examples/effects`](https://github.com/metruzanca/gothic/tree/main/examples/effects)
app combines debounced search with `Latest` and `Tick`, a toggled clock
subscription with `Every`, a streaming procedure with `OnStream`, and
`CommandFailed` handling.
