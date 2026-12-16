package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/ui"
)

type ComboboxProps struct {
	Items       []ui.ComboboxItem `gothic:"optional"`
	FieldLabel  *string           `gothic:"optional"`
	Multiple    *bool             `gothic:"optional"`
	AriaLabel   *string           `gothic:"optional"`
	Placeholder *string           `gothic:"optional"`
	EmptyText   *string           `gothic:"optional"`
	Name        *string           `gothic:"optional"`
	Disabled    *bool             `gothic:"optional"`
	Required    *bool             `gothic:"optional"`
	Invalid     *bool             `gothic:"optional"`
	Clearable   *bool             `gothic:"optional"`
	ClearLabel  *string           `gothic:"optional"`
	Class       string            `gothic:"optional"`
}

func Combobox(state ui.ComboboxState, props ComboboxProps) gothic.Component {
	return ui.Combobox(
		state,
		ui.ComboboxProps{
			Items:       props.Items,
			FieldLabel:  props.FieldLabel,
			Multiple:    props.Multiple,
			AriaLabel:   props.AriaLabel,
			Placeholder: props.Placeholder,
			EmptyText:   props.EmptyText,
			Name:        props.Name,
			Disabled:    props.Disabled,
			Required:    props.Required,
			Invalid:     props.Invalid,
			Clearable:   props.Clearable,
			ClearLabel:  props.ClearLabel,
			Class:       "flex flex-col gap-1.5 text-sm text-[var(--kit-foreground)] " + props.Class,
		},
	)
}
