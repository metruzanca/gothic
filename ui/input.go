package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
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
	Attrs        html.Attr `gothic:"optional"`
}

func Input(props InputProps) gothic.Component {
	return html.Input(html.Attr{
		attr.Attr("data-part", "input"),
		attr.Bind("id", props.ID),
		attr.Bind("name", dom.Str(props.Name)),
		attr.Bind("type", dom.StrOr(props.Type, "text")),
		attr.Bind("placeholder", dom.Str(props.Placeholder)),
		attr.Bind("autocomplete", dom.Str(props.Autocomplete)),
		attr.Value(dom.Str(props.Value)),
		attr.Bind("aria-invalid", dom.True(props.Invalid)),
		attr.Bind("aria-describedby", dom.Str(props.DescribedBy)),
		attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
		attr.Bind("required", props.Required != nil && *props.Required),
		attr.Bind("readonly", props.ReadOnly != nil && *props.ReadOnly),
		attr.Bind("data-invalid", dom.If(props.Invalid != nil && *props.Invalid, "true", "")),
		attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
		attr.Bind("data-required", dom.If(props.Required != nil && *props.Required, "true", "")),
		attr.Spread(props.Attrs),
	})
}
