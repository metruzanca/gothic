package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type SwitchState struct {
	ID      string
	Checked bool
}

type SwitchCheckedChanged struct {
	ID      string
	Checked bool
}

func NewSwitchState(id string) SwitchState {
	return SwitchState{ID: id}
}

func (s SwitchState) Update(msg gothic.Msg) (SwitchState, gothic.Cmd) {
	switch msg := msg.(type) {
	case SwitchCheckedChanged:
		if msg.ID == s.ID {
			s.Checked = msg.Checked
		}
	}
	return s, nil
}

type SwitchProps struct {
	gothic.Children
	Name     *string   `gothic:"optional"`
	Value    *string   `gothic:"optional"`
	Disabled *bool     `gothic:"optional"`
	Required *bool     `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

func Switch(state SwitchState, props SwitchProps, children ...gothic.Component) gothic.Component {
	return html.Label(
		html.Attr{
			attr.Attr("data-part", "switch"),
			attr.Bind("data-checked", dom.If(state.Checked, "true", "")),
			attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.Input(html.Attr{
			attr.Attr("data-part", "switch-input"),
			attr.Attr("type", "checkbox"),
			attr.Attr("role", "switch"),
			attr.Bind("id", state.ID),
			attr.Bind("name", dom.Str(props.Name)),
			attr.Bind("value", dom.Str(props.Value)),
			attr.Checked(state.Checked),
			attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
			attr.Bind("required", props.Required != nil && *props.Required),
			event.OnChange(func(e gothic.Event) gothic.Msg {
				return SwitchCheckedChanged{ID: state.ID, Checked: e.TargetChecked()}
			}),
		}),
		html.Span(html.Attr{attr.Attr("data-part", "switch-indicator"), attr.Attr("aria-hidden", "true")}),
		html.Span(html.Attr{attr.Attr("data-part", "switch-label")}, html.Children(children...)),
	)
}
