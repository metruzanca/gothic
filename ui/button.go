package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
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
		html.Attrs{
			html.Attr("data-part", "button"),
			html.Bind("data-variant", dom.Str(props.Variant)),
			html.Bind("type", dom.StrOr(props.Type, "button")),
			html.Bind("disabled", props.Disabled != nil && *props.Disabled),
			html.Bind("aria-label", dom.Str(props.AriaLabel)),
			html.OnClick(props.Onclick),
		},
		html.Children(children...),
	)
}
