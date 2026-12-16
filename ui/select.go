package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type SelectState struct {
	ID    string
	Open  bool
	Value string
}

type SelectOpenChanged struct {
	ID   string
	Open bool
}

type SelectValueChanged struct {
	ID    string
	Value string
}

func NewSelectState(id string) SelectState {
	return SelectState{ID: id}
}

func (s SelectState) Update(msg gothic.Msg) (SelectState, gothic.Cmd) {
	switch msg := msg.(type) {
	case SelectOpenChanged:
		if msg.ID == s.ID {
			s.Open = msg.Open
		}
	case SelectValueChanged:
		if msg.ID == s.ID {
			s.Value = msg.Value
			s.Open = false
		}
	}
	return s, nil
}

type SelectProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type SelectTriggerProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type SelectValueProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type SelectPopupProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type SelectOptionProps struct {
	gothic.Children
	Value    string
	Disabled *bool     `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

func Select(state SelectState, props SelectProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "select"),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func SelectTrigger(state SelectState, props SelectTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "select-trigger"),
			attr.Attr("type", "button"),
			attr.Bind("id", state.ID+"-trigger"),
			attr.Attr("role", "combobox"),
			attr.Bind("aria-controls", state.ID+"-popup"),
			attr.Bind("aria-expanded", dom.If(state.Open, "true", "false")),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "anchor-name: --"+state.ID+"-anchor"),
			attr.Spread(props.Attrs),
			event.OnClick(SelectOpenChanged{ID: state.ID, Open: !state.Open}),
		},
		html.Children(children...),
	)
}

func SelectValue(state SelectState, props SelectValueProps, children ...gothic.Component) gothic.Component {
	return html.Span(
		html.Attr{
			attr.Attr("data-part", "select-value"),
			attr.Bind("data-value", state.Value),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func SelectPopup(state SelectState, props SelectPopupProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "select-popup"),
			attr.Bind("id", state.ID+"-popup"),
			attr.Attr("role", "listbox"),
			attr.Roving("[role=option]", false),
			attr.Bind("aria-labelledby", state.ID+"-trigger"),
			attr.Attr("popover", "auto"),
			attr.Popover(state.Open),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "position-anchor: --"+state.ID+"-anchor; position-area: bottom span-right; inset: auto"),
			attr.Spread(props.Attrs),
			event.OnFunc("toggle", func(e gothic.Event) gothic.Msg {
				return SelectOpenChanged{ID: state.ID, Open: e.NewState() == "open"}
			}),
		},
		html.Children(children...),
	)
}

func SelectOption(state SelectState, props SelectOptionProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "select-option"),
			attr.Attr("role", "option"),
			attr.Bind("data-value", props.Value),
			attr.Bind("aria-selected", dom.If(state.Value == props.Value, "true", "false")),
			attr.Bind("data-selected", dom.If(state.Value == props.Value, "true", "")),
			attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
			attr.Spread(props.Attrs),
			event.OnClick(SelectValueChanged{ID: state.ID, Value: props.Value}),
		},
		html.Children(children...),
	)
}
