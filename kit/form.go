package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type FormProps struct {
	gothic.Children
	OnSubmit   gothic.Msg
	NoValidate *bool     `gothic:"optional"`
	Action     *string   `gothic:"optional"`
	Method     *string   `gothic:"optional"`
	Class      string    `gothic:"optional"`
	Attrs      html.Attr `gothic:"optional"`
}

func Form(props FormProps, children ...gothic.Component) gothic.Component {
	return ui.Form(
		ui.FormProps{
			OnSubmit:   props.OnSubmit,
			NoValidate: props.NoValidate,
			Action:     props.Action,
			Method:     props.Method,
			Attrs: html.Attr{
				attr.Bind("class", "kit-form flex flex-col gap-4 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}
