package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
)

func HistoryItem(props HistoryItemProps) gothic.Component {
	return html.Li(
		html.Attrs{html.Class("history")},
		html.Text(props.Text),
		html.Button(
			html.Attrs{
				html.Class("repeat"),
				html.OnClick(RepeatClicked{Text: props.Text}), //nolint:staticcheck // keep struct literal for gothic
			},
			html.Static("repeat"),
		),
	)
}
