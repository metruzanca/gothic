package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type TabsProps struct {
	gothic.Children
}

type TabsListProps struct {
	gothic.Children
	Label    *string
	Onkeynav gothic.Msg
}

type TabsTriggerProps struct {
	gothic.Children
	ID       string
	Controls *string
	Active   bool
	Onclick  gothic.Msg
}

type TabsPanelProps struct {
	gothic.Children
	ID         string
	LabelledBy *string
	Active     bool
}

func Tabs(props TabsProps, children ...gothic.Component) gothic.Component {
	return html.Div(html.Attr{attr.Attr("data-part", "tabs")}, html.Children(children...))
}

func TabsList(props TabsListProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "tabs-list"),
			attr.Attr("role", "tablist"),
			attr.Bind("aria-label", dom.Str(props.Label)),
			event.OnKeyNav(props.Onkeynav),
		},
		html.Children(children...),
	)
}

func TabsTrigger(props TabsTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "tabs-trigger"),
			attr.Bind("data-active", dom.If(props.Active, "true", "")),
			attr.Attr("type", "button"),
			attr.Attr("role", "tab"),
			attr.Bind("id", props.ID),
			attr.Bind("aria-selected", dom.If(props.Active, "true", "false")),
			attr.Bind("aria-controls", dom.Str(props.Controls)),
			attr.Bind("tabindex", dom.If(props.Active, "0", "-1")),
			event.OnClick(props.Onclick),
		},
		html.Children(children...),
	)
}

func TabsPanel(props TabsPanelProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "tabs-panel"),
			attr.Bind("data-active", dom.If(props.Active, "true", "")),
			attr.Attr("role", "tabpanel"),
			attr.Bind("id", props.ID),
			attr.Bind("aria-labelledby", dom.Str(props.LabelledBy)),
			attr.Bind("hidden", !props.Active),
		},
		html.Children(children...),
	)
}
