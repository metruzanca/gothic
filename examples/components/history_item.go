package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

func HistoryItem(props HistoryItemProps) gothic.Component {
	return html.Li(
		html.Attr{attr.Class("history")},
		html.Text(props.Text),
		html.Button(
			html.Attr{
				attr.Class("repeat"),
				event.OnClick(RepeatClicked{Text: props.Text}), //nolint:staticcheck // keep struct literal for gothic
			},
			html.Static("repeat"),
		),
	)
}
