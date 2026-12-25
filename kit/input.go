package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type InputProps struct {
	ID           string    `gothic:"optional"`
	Name         *string   `gothic:"optional"`
	Type         *string   `gothic:"optional"`
	Value        *string   `gothic:"optional"`
	Placeholder  *string   `gothic:"optional"`
	Autocomplete *string   `gothic:"optional"`
	Disabled     *bool     `gothic:"optional"`
	Required     *bool     `gothic:"optional"`
	ReadOnly     *bool     `gothic:"optional"`
	Invalid      *bool     `gothic:"optional"`
	DescribedBy  *string   `gothic:"optional"`
	Class        string    `gothic:"optional"`
	Attrs        html.Attr `gothic:"optional"`
}

func Input(props InputProps) gothic.Component {
	return ui.Input(ui.InputProps{
		ID:           props.ID,
		Name:         props.Name,
		Type:         props.Type,
		Value:        props.Value,
		Placeholder:  props.Placeholder,
		Autocomplete: props.Autocomplete,
		Disabled:     props.Disabled,
		Required:     props.Required,
		ReadOnly:     props.ReadOnly,
		Invalid:      props.Invalid,
		DescribedBy:  props.DescribedBy,
		Attrs: html.Attr{
			attr.Bind("class", "kit-input "+props.Class),
			attr.Spread(props.Attrs),
		},
	})
}
