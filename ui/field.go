package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
)

type FieldProps struct {
	gothic.Children
	ID          string
	Label       string
	Description *string   `gothic:"optional"`
	Error       *string   `gothic:"optional"`
	Invalid     *bool     `gothic:"optional"`
	Required    *bool     `gothic:"optional"`
	Disabled    *bool     `gothic:"optional"`
	Attrs       html.Attr `gothic:"optional"`
}

func Field(props FieldProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "field"),
			attr.Bind("data-invalid", dom.If(props.Invalid != nil && *props.Invalid, "true", "")),
			attr.Bind("data-required", dom.If(props.Required != nil && *props.Required, "true", "")),
			attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.If(props.Label != "",
			html.Label(
				html.Attr{
					attr.Attr("data-part", "field-label"),
					attr.Bind("for", props.ID),
				},
				html.Text(props.Label),
			),
		),
		html.If(props.Description != nil && *props.Description != "",
			html.P(
				html.Attr{
					attr.Attr("data-part", "field-description"),
					attr.Bind("id", props.ID+"-description"),
				},
				html.Text(dom.Str(props.Description)),
			),
		),
		html.Children(children...),
		html.If(props.Error != nil && *props.Error != "",
			html.P(
				html.Attr{
					attr.Attr("data-part", "field-error"),
					attr.Bind("id", props.ID+"-error"),
					attr.Attr("role", "alert"),
				},
				html.Text(dom.Str(props.Error)),
			),
		),
	)
}
