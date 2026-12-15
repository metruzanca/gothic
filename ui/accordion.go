package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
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
	return html.Div(html.Attrs{html.Attr("data-part", "accordion")}, html.Children(children...))
}

func AccordionItem(props AccordionItemProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attrs{
			html.Attr("data-part", "accordion-item"),
			html.Bind("data-open", dom.If(props.Open, "true", "")),
		},
		html.Children(children...),
	)
}

func AccordionTrigger(props AccordionTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attrs{
			html.Attr("data-part", "accordion-trigger"),
			html.Bind("data-expanded", dom.If(props.Expanded, "true", "")),
			html.Attr("type", "button"),
			html.Bind("id", props.ID),
			html.Bind("aria-expanded", dom.If(props.Expanded, "true", "false")),
			html.Bind("aria-controls", dom.Str(props.Controls)),
			html.OnClick(props.Onclick),
		},
		html.Children(children...),
	)
}

func AccordionPanel(props AccordionPanelProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attrs{
			html.Attr("data-part", "accordion-panel"),
			html.Attr("role", "region"),
			html.Bind("id", props.ID),
			html.Bind("aria-labelledby", dom.Str(props.LabelledBy)),
			html.Bind("hidden", !props.Expanded),
		},
		html.Children(children...),
	)
}
