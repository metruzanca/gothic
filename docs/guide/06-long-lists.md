# 06 Long lists

The `virtual` module provides headless window math for long lists. Views remain
ordinary Go functions using `html.For` and `html.Keyed`.

```go
func App(model Model) gothic.Component {
	rows := model.Rows[model.Win.Start : model.Win.Start+model.Win.Count]
	return html.Div(
		html.Attrs{
			html.Class("viewport"),
			html.Bind("style", "height:"+dom.Px(432)),
			html.OnScroll(func(e gothic.Event) gothic.Msg {
				return RowsScrolled{Top: e.TargetScrollTop()}
			}),
		},
		html.Div(html.Attrs{html.Bind("style", "height:"+dom.Px(model.Win.Top))}),
		html.For(rows, func(row RowData, i int) gothic.Component {
			return html.Keyed(row.ID, html.Div(html.Attrs{html.Class("row")}, html.Text(row.Title)))
		}),
		html.Div(html.Attrs{html.Bind("style", "height:"+dom.Px(model.Win.Bottom))}),
	)
}
```

Use `virtual.WindowFor`, `virtual.VariableWindow`, or `virtual.WindowForRows`
to calculate the visible window in `Update`.
