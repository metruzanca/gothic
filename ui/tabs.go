package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type TabsState struct {
	ID    string
	Value string
}

type TabsValueChanged struct {
	ID    string
	Value string
}

func NewTabsState(id string) TabsState {
	return TabsState{ID: id}
}

func (s TabsState) Update(msg gothic.Msg) (TabsState, gothic.Cmd) {
	switch msg := msg.(type) {
	case TabsValueChanged:
		if msg.ID == s.ID {
			s.Value = msg.Value
		}
	}
	return s, nil
}

type TabsProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type TabsListProps struct {
	gothic.Children
	Label *string   `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type TabsTriggerProps struct {
	gothic.Children
	Value    string
	Disabled *bool     `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

type TabsPanelProps struct {
	gothic.Children
	Value string
	Attrs html.Attr `gothic:"optional"`
}

func Tabs(state TabsState, props TabsProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "tabs"),
			attr.Bind("data-value", state.Value),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func TabsList(state TabsState, props TabsListProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "tabs-list"),
			attr.Attr("role", "tablist"),
			attr.Bind("aria-label", dom.Str(props.Label)),
			attr.Roving("[role=tab]", true),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func TabsTrigger(state TabsState, props TabsTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "tabs-trigger"),
			attr.Attr("type", "button"),
			attr.Attr("role", "tab"),
			attr.Bind("id", state.ID+"-tab-"+props.Value),
			attr.Bind("aria-controls", state.ID+"-panel-"+props.Value),
			attr.Bind("aria-selected", dom.If(state.Value == props.Value, "true", "false")),
			attr.Bind("data-active", dom.If(state.Value == props.Value, "true", "")),
			attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
			attr.Bind("tabindex", dom.If(state.Value == props.Value, "0", "-1")),
			attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
			attr.Spread(props.Attrs),
			event.OnClick(TabsValueChanged{ID: state.ID, Value: props.Value}),
		},
		html.Children(children...),
	)
}

func TabsPanel(state TabsState, props TabsPanelProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "tabs-panel"),
			attr.Attr("role", "tabpanel"),
			attr.Bind("id", state.ID+"-panel-"+props.Value),
			attr.Bind("aria-labelledby", state.ID+"-tab-"+props.Value),
			attr.Bind("data-active", dom.If(state.Value == props.Value, "true", "")),
			attr.Bind("hidden", state.Value != props.Value),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}
