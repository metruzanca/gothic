package main

import (
	"context"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type Item struct {
	ID   int64
	Text string
	Done bool
}

type Model struct {
	Items []Item
	Draft string
	Error string
}

type DraftChanged struct{ Text string }
type AddClicked struct{}
type Added struct{ Item Item }
type AddFailed struct{ Message string }
type ToggleClicked struct{ ID int64 }
type Toggled struct{ ID int64 }
type ToggleFailed struct{ Message string }

type AddArgs struct {
	Text string `json:"text"`
}

type ToggleArgs struct {
	ID int64 `json:"id"`
}

type Procedures interface {
	gothic.RPCService
	Add(ctx context.Context, args AddArgs) (Item, error)
	Toggle(ctx context.Context, args ToggleArgs) (int64, error)
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case DraftChanged:
		m.Draft = msg.Text
		m.Error = ""
	case AddClicked:
		text := m.Draft
		if text == "" {
			return m, nil
		}
		m.Draft = ""
		return m, func() gothic.Msg {
			item, err := Add(AddArgs{Text: text})
			if err != nil {
				return AddFailed{Message: err.Error()}
			}
			return Added{Item: item}
		}
	case Added:
		m.Items = append(m.Items, msg.Item)
	case AddFailed:
		m.Error = msg.Message
	case ToggleClicked:
		id := msg.ID
		return m, func() gothic.Msg {
			toggled, err := Toggle(ToggleArgs{ID: id})
			if err != nil {
				return ToggleFailed{Message: err.Error()}
			}
			return Toggled{ID: toggled}
		}
	case Toggled:
		for i := range m.Items {
			if m.Items[i].ID == msg.ID {
				m.Items[i].Done = !m.Items[i].Done
			}
		}
	case ToggleFailed:
		m.Error = msg.Message
	}
	return m, nil
}

func (model Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("todo")},
		html.Input(html.Attr{
			attr.Value(model.Draft),
			event.OnInput(func(e gothic.Event) gothic.Msg { return DraftChanged{Text: e.TargetValue()} }),
			event.OnEnter(AddClicked{}),
			attr.Attr("placeholder", "What needs doing?"),
		}),
		html.Button(html.Attr{event.OnClick(AddClicked{})}, html.Static("Add")),
		html.If(model.Error != "",
			html.P(html.Attr{attr.Class("error")}, html.Text(model.Error)),
		),
		html.Ul(nil, html.For(model.Items, func(item Item, i int) gothic.Component {
			return html.Keyed(item.ID, html.Li(nil,
				html.Button(
					html.Attr{event.OnClick(ToggleClicked{ID: item.ID})},
					html.If(item.Done,
						html.Span(nil, html.Static("done")),
						html.Span(nil, html.Static("todo")),
					),
				),
				html.Span(nil, html.Text(item.Text)),
			))
		})),
	)
}
