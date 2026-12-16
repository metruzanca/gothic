package main

import (
	"context"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type Message struct {
	Text string
}

type EntryProps struct {
	Item Message
}

type Model struct {
	Draft    string
	Messages []Message
}

func NewModel(messages []Message) Model {
	return Model{Messages: messages}
}

type DraftChanged struct{ Text string }
type PostClicked struct{}
type Posted struct{ Message Message }
type PostFailed struct{ Message string }

type Procedures interface {
	gothic.RPCService
	Post(ctx context.Context, text string) (Message, error)
}

func (m Model) Init() gothic.Cmd {
	return nil
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case DraftChanged:
		m.Draft = msg.Text
	case PostClicked:
		text := m.Draft
		if text == "" {
			return m, nil
		}
		m.Draft = ""
		return m, func() gothic.Msg {
			posted, err := Post(text)
			if err != nil {
				return PostFailed{Message: err.Error()}
			}
			return Posted{Message: posted}
		}
	case Posted:
		m.Messages = append(m.Messages, msg.Message)
	case PostFailed:
		m.Messages = append(m.Messages, Message{Text: msg.Message})
	}
	return m, nil
}

func Entry(props EntryProps) gothic.Component {
	return html.Li(nil, html.Text(props.Item.Text))
}

func (model Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("app")},
		html.Input(html.Attr{
			attr.Value(model.Draft),
			event.OnInput(func(e gothic.Event) gothic.Msg {
				return DraftChanged{Text: e.TargetValue()}
			}),
			event.OnEnter(PostClicked{}),
			attr.Attr("placeholder", "Leave a message"),
		}),
		html.Button(html.Attr{
			event.OnClick(PostClicked{}),
		}, html.Static("Post")),
		html.If(len(model.Messages) == 0,
			html.P(nil, html.Static("No messages yet.")),
			html.Ul(nil,
				html.For(model.Messages, func(message Message, i int) gothic.Component {
					return html.Keyed(i, Entry(EntryProps{Item: message}))
				}),
			),
		),
	)
}
