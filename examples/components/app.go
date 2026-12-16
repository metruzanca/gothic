package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type StatusProps struct {
	Count int
}

type HistoryItemProps struct {
	Text string
}

type Model struct {
	Count   int
	History []string
}

func NewModel() Model {
	return Model{History: []string{"ready"}}
}

type AddClicked struct{}
type RepeatClicked struct{ Text string }

func (m Model) Init() gothic.Cmd {
	return nil
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case AddClicked:
		m.Count = m.Count + 1
		m.History = append(m.History, "tick")
	case RepeatClicked:
		m.Count = m.Count + 1
		m.History = append(m.History, msg.Text)
	}
	return m, nil
}

func Status(props StatusProps) gothic.Component {
	return html.P(html.Attr{attr.Class("count")}, html.Text(props.Count))
}

func (model Model) View() gothic.Component {
	return html.Div(
		html.Attr{attr.Class("app")},
		Status(StatusProps{Count: model.Count}),
		html.Button(html.Attr{attr.Class("add"), event.OnClick(AddClicked{})}, html.Static("Add")),
		html.Ul(
			nil,
			html.For(model.History, func(item string, i int) gothic.Component {
				return HistoryItem(HistoryItemProps{Text: item})
			}),
		),
	)
}
