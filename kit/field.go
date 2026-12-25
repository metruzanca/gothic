package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type FieldProps struct {
	gothic.Children
	ID          string    `gothic:"optional"`
	Label       string    `gothic:"optional"`
	Description *string   `gothic:"optional"`
	Error       *string   `gothic:"optional"`
	Invalid     *bool     `gothic:"optional"`
	Required    *bool     `gothic:"optional"`
	Disabled    *bool     `gothic:"optional"`
	Class       string    `gothic:"optional"`
	Attrs       html.Attr `gothic:"optional"`
}

func Field(props FieldProps, children ...gothic.Component) gothic.Component {
	return ui.Field(
		ui.FieldProps{
			ID:          props.ID,
			Label:       props.Label,
			Description: props.Description,
			Error:       props.Error,
			Invalid:     props.Invalid,
			Required:    props.Required,
			Disabled:    props.Disabled,
			Attrs: html.Attr{
				attr.Bind("class", "kit-field flex flex-col gap-1.5 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}
