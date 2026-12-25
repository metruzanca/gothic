package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type FormProps struct {
	gothic.Children
	OnSubmit   gothic.Msg
	NoValidate *bool     `gothic:"optional"`
	Action     *string   `gothic:"optional"`
	Method     *string   `gothic:"optional"`
	Attrs      html.Attr `gothic:"optional"`
}

func Form(props FormProps, children ...gothic.Component) gothic.Component {
	return html.Form(
		html.Attr{
			attr.Attr("data-part", "form"),
			attr.Bind("action", dom.Str(props.Action)),
			attr.Bind("method", dom.Str(props.Method)),
			attr.Bind("novalidate", props.NoValidate != nil && *props.NoValidate),
			attr.Spread(props.Attrs),
			event.OnSubmit(props.OnSubmit),
		},
		html.Children(children...),
	)
}
