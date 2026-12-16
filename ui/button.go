package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type ButtonProps struct {
	gothic.Children
	Type      *string
	Variant   *string
	Disabled  *bool
	AriaLabel *string
	Onclick   gothic.Msg
}

func Button(props ButtonProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "button"),
			attr.Bind("data-variant", dom.Str(props.Variant)),
			attr.Bind("type", dom.StrOr(props.Type, "button")),
			attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
			attr.Bind("aria-label", dom.Str(props.AriaLabel)),
			event.OnClick(props.Onclick),
		},
		html.Children(children...),
	)
}
