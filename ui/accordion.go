package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type AccordionState struct {
	ID    string
	Value string
}

type AccordionValueChanged struct {
	ID    string
	Value string
}

func NewAccordionState(id string) AccordionState {
	return AccordionState{ID: id}
}

func (s AccordionState) Update(msg gothic.Msg) (AccordionState, gothic.Cmd) {
	switch msg := msg.(type) {
	case AccordionValueChanged:
		if msg.ID == s.ID {
			s.Value = msg.Value
		}
	}
	return s, nil
}

type AccordionProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type AccordionItemProps struct {
	gothic.Children
	Value string
	Attrs html.Attr `gothic:"optional"`
}

type AccordionTriggerProps struct {
	gothic.Children
	Value    string
	Disabled *bool     `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

type AccordionPanelProps struct {
	gothic.Children
	Value string
	Attrs html.Attr `gothic:"optional"`
}

func Accordion(state AccordionState, props AccordionProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "accordion"),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func AccordionItem(state AccordionState, props AccordionItemProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "accordion-item"),
			attr.Bind("data-value", props.Value),
			attr.Bind("data-open", dom.If(state.Value == props.Value, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func AccordionTrigger(state AccordionState, props AccordionTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "accordion-trigger"),
			attr.Attr("type", "button"),
			attr.Bind("id", state.ID+"-trigger-"+props.Value),
			attr.Bind("aria-controls", state.ID+"-panel-"+props.Value),
			attr.Bind("aria-expanded", dom.If(state.Value == props.Value, "true", "false")),
			attr.Bind("data-expanded", dom.If(state.Value == props.Value, "true", "")),
			attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
			attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
			attr.Spread(props.Attrs),
			event.OnClick(AccordionValueChanged{
				ID:    state.ID,
				Value: dom.If(state.Value == props.Value, "", props.Value),
			}),
		},
		html.Children(children...),
	)
}

func AccordionPanel(state AccordionState, props AccordionPanelProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "accordion-panel"),
			attr.Attr("role", "region"),
			attr.Bind("id", state.ID+"-panel-"+props.Value),
			attr.Bind("aria-labelledby", state.ID+"-trigger-"+props.Value),
			attr.Bind("data-open", dom.If(state.Value == props.Value, "true", "")),
			attr.Bind("hidden", state.Value != props.Value),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}
