package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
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
		html.Attrs{
			html.Attr("data-part", "switch"),
			html.Bind("data-checked", dom.If(props.Checked, "true", "")),
			html.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
		},
		html.Input(html.Attrs{
			html.Attr("data-part", "switch-input"),
			html.Attr("type", "checkbox"),
			html.Attr("role", "switch"),
			html.Bind("id", props.ID),
			html.Bind("name", dom.Str(props.Name)),
			html.Bind("value", dom.Str(props.Value)),
			html.Checked(props.Checked),
			html.Bind("disabled", props.Disabled != nil && *props.Disabled),
			html.Bind("required", props.Required != nil && *props.Required),
			html.OnChangeMsg(props.Onchange),
		}),
		html.Span(html.Attrs{html.Attr("data-part", "switch-indicator"), html.Attr("aria-hidden", "true")}),
		html.Span(html.Attrs{html.Attr("data-part", "switch-label")}, html.Children(children...)),
	)
}
