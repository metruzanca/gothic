package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type AccordionProps struct {
	gothic.Children
}

type AccordionItemProps struct {
	gothic.Children
	Open bool
}

type AccordionTriggerProps struct {
	gothic.Children
	ID       string
	Controls *string
	Expanded bool
	Onclick  gothic.Msg
}

type AccordionPanelProps struct {
	gothic.Children
	ID         string
	LabelledBy *string
	Expanded   bool
}

func Accordion(props AccordionProps, children ...gothic.Component) gothic.Component {
	return html.Div(html.Attr{attr.Attr("data-part", "accordion")}, html.Children(children...))
}

func AccordionItem(props AccordionItemProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "accordion-item"),
			attr.Bind("data-open", dom.If(props.Open, "true", "")),
		},
		html.Children(children...),
	)
}

func AccordionTrigger(props AccordionTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "accordion-trigger"),
			attr.Bind("data-expanded", dom.If(props.Expanded, "true", "")),
			attr.Attr("type", "button"),
			attr.Bind("id", props.ID),
			attr.Bind("aria-expanded", dom.If(props.Expanded, "true", "false")),
			attr.Bind("aria-controls", dom.Str(props.Controls)),
			event.OnClick(props.Onclick),
		},
		html.Children(children...),
	)
}

func AccordionPanel(props AccordionPanelProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "accordion-panel"),
			attr.Attr("role", "region"),
			attr.Bind("id", props.ID),
			attr.Bind("aria-labelledby", dom.Str(props.LabelledBy)),
			attr.Bind("hidden", !props.Expanded),
		},
		html.Children(children...),
	)
}
