package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type CheckboxProps struct {
	gothic.Children
	Name     *string   `gothic:"optional"`
	Value    *string   `gothic:"optional"`
	Disabled *bool     `gothic:"optional"`
	Required *bool     `gothic:"optional"`
	Class    string    `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

func Checkbox(state ui.CheckboxState, props CheckboxProps, children ...gothic.Component) gothic.Component {
	return ui.Checkbox(
		state,
		ui.CheckboxProps{
			Name:     props.Name,
			Value:    props.Value,
			Disabled: props.Disabled,
			Required: props.Required,
			Attrs: html.Attr{
				attr.Bind("class", "kit-checkbox inline-flex items-center gap-2 text-sm text-[var(--kit-foreground)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

type SwitchProps struct {
	gothic.Children
	Name     *string   `gothic:"optional"`
	Value    *string   `gothic:"optional"`
	Disabled *bool     `gothic:"optional"`
	Required *bool     `gothic:"optional"`
	Class    string    `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

func Switch(state ui.SwitchState, props SwitchProps, children ...gothic.Component) gothic.Component {
	return ui.Switch(
		state,
		ui.SwitchProps{
			Name:     props.Name,
			Value:    props.Value,
			Disabled: props.Disabled,
			Required: props.Required,
			Attrs: html.Attr{
				attr.Bind("class", "kit-switch inline-flex items-center gap-2 text-sm text-[var(--kit-foreground)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}
