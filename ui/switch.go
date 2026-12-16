package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type SwitchProps struct {
	gothic.Children
	ID       string
	Checked  bool
	Name     *string
	Value    *string
	Disabled *bool
	Required *bool
	Onchange gothic.Msg
}

func Switch(props SwitchProps, children ...gothic.Component) gothic.Component {
	return html.Label(
		html.Attr{
			attr.Attr("data-part", "switch"),
			attr.Bind("data-checked", dom.If(props.Checked, "true", "")),
			attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
		},
		html.Input(html.Attr{
			attr.Attr("data-part", "switch-input"),
			attr.Attr("type", "checkbox"),
			attr.Attr("role", "switch"),
			attr.Bind("id", props.ID),
			attr.Bind("name", dom.Str(props.Name)),
			attr.Bind("value", dom.Str(props.Value)),
			attr.Checked(props.Checked),
			attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
			attr.Bind("required", props.Required != nil && *props.Required),
			event.OnChangeMsg(props.Onchange),
		}),
		html.Span(html.Attr{attr.Attr("data-part", "switch-indicator"), attr.Attr("aria-hidden", "true")}),
		html.Span(html.Attr{attr.Attr("data-part", "switch-label")}, html.Children(children...)),
	)
}
