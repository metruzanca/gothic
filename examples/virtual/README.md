# Virtualized list

A 5,000 row list built with the headless `github.com/metruzanca/gothic/virtual`
package. Only the visible window exists in the DOM.

The app owns the scroll offset and asks `virtual.WindowFor` for the window:

```go
m.RowsWin = virtual.WindowFor(msg.Top, rowHeight, rowsViewport, len(m.Rows))
```

The view renders two spacers and the visible slice:

```go
func (model Model) View() gothic.Component {
	return html.Main(
		html.Attr{attr.Class("app")},
		html.H1(nil, html.Static("Virtualized list")),
		html.Div(
			html.Attr{
				attr.Class("viewport"),
				attr.Bind("style", "height:"+dom.Px(rowsViewport)),
				event.OnScroll(func(e gothic.Event) gothic.Msg {
					return RowsScrolled{Top: e.TargetScrollTop()}
				}),
			},
			html.Div(html.Attr{attr.Bind("style", "height:"+dom.Px(model.RowsWin.Top))}),
			html.For(model.Rows[model.RowsWin.Start:model.RowsWin.Start+model.RowsWin.Count], func(row RowData, i int) gothic.Component {
				return html.Keyed(row.Title,
					html.Div(
						html.Attr{attr.Class("row")},
						html.Strong(html.Attr{attr.Class("title")}, html.Text(row.Title)),
						html.Span(html.Attr{attr.Class("detail")}, html.Text(row.Detail)),
					),
				)
			}),
			html.Div(html.Attr{attr.Bind("style", "height:"+dom.Px(model.RowsWin.Bottom))}),
		),
	)
}
```

A second list on the same page uses a different row height and markup. Both
use the same helper, so the window has the same shape on the server and in the
browser.

Run it:

```sh
go run .
```

Then open <http://localhost:8080> and scroll inside either list.

Limits:

- fixed row height,
- fixed viewport height,
- the full item list still lives in the client model,
- rows outside the window are not kept alive.
