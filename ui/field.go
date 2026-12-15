package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
)

type FieldProps struct {
	gothic.Children
	ID          string
	Label       string
	Description *string
	Error       *string
	Invalid     *bool
	Required    *bool
	Disabled    *bool
}

func Field(props FieldProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attrs{
			html.Attr("data-part", "field"),
			html.Bind("data-invalid", dom.If(props.Invalid != nil && *props.Invalid, "true", "")),
			html.Bind("data-required", dom.If(props.Required != nil && *props.Required, "true", "")),
			html.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
		},
		html.Label(
			html.Attrs{
				html.Attr("data-part", "field-label"),
				html.Bind("for", props.ID),
			},
			html.Text(props.Label),
		),
		html.If(props.Description != nil && *props.Description != "",
			html.P(
				html.Attrs{
					html.Attr("data-part", "field-description"),
					html.Bind("id", props.ID+"-description"),
				},
				html.Text(dom.Str(props.Description)),
			),
		),
		html.Children(children...),
		html.If(props.Error != nil && *props.Error != "",
			html.P(
				html.Attrs{
					html.Attr("data-part", "field-error"),
					html.Bind("id", props.ID+"-error"),
				},
				html.Text(dom.Str(props.Error)),
			),
		),
	)
}
