# 05 Browser interop

The `browser` module is a curated, client-only surface:

```go
import "github.com/metruzanca/gothic/browser"

browser.Alert("Saved")
browser.Log("loaded", count)
browser.SetTitle("Todos")
browser.SetItem("theme", "dark")
theme := browser.GetItem("theme")
browser.RemoveItem("theme")
browser.Copy("text to copy")
browser.Focus("#search")
height := browser.ClientHeight("#rows")
browser.Reload()
```

Calls lower to browser APIs in generated JavaScript and are valid in `Init`,
`Update`, or commands. Calling them from a view is a compile error. The package
does not expose arbitrary `window` access.

## DOM event helpers

Event attributes dispatch message values. Handlers that need event data use a
closure receiving `gothic.Event`:

```go
event.OnInput(func(e gothic.Event) gothic.Msg {
	return DraftChanged{Text: e.TargetValue()}
})
event.OnChange(func(e gothic.Event) gothic.Msg {
	return Toggled{Checked: e.TargetChecked()}
})
event.OnScroll(func(e gothic.Event) gothic.Msg {
	return Scrolled{Top: e.TargetScrollTop()}
})
```

`OnEnter`, `OnEscape`, `OnKeyNav`, `OnBlur`, `OnFocus`, `OnClick`,
`OnMouseEnter`, `OnMouseLeave`, and `OnMouseDown` cover common events.

## DOM value helpers

`dom.Px`, `dom.Str`, `dom.StrOr`, `dom.True`, `dom.If`, `dom.ID`, `dom.Ptr`, and
`dom.BoolPtr` format values consistently on server and client.

## Send bridge

Each mounted app has a serialized send handle. Browser code that lives outside
Go event bindings can inject a message into the update loop:

```js
window.__gothicSend("app", { tag: "RefreshClicked" })
```

The first argument is the root id written on the server, normally the lowercase
view name (`"app"`). The second argument is the JSON shape of a Go message:
`tag` is the message type name and the remaining keys match its fields. Messages
injected this way go through the same queue, update, render, and lifetime
cleanup as view events. The handle is removed when the app is disposed.

Global browser events such as window resize, tab visibility, and online state
are declared from the model as subscriptions. See
[Effects and subscriptions](07-effects.md#global-browser-sources).
