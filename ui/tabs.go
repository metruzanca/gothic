package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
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
	return html.Div(html.Attrs{html.Attr("data-part", "tabs")}, html.Children(children...))
}

func TabsList(props TabsListProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attrs{
			html.Attr("data-part", "tabs-list"),
			html.Attr("role", "tablist"),
			html.Bind("aria-label", dom.Str(props.Label)),
			html.OnKeyNav(props.Onkeynav),
		},
		html.Children(children...),
	)
}

func TabsTrigger(props TabsTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attrs{
			html.Attr("data-part", "tabs-trigger"),
			html.Bind("data-active", dom.If(props.Active, "true", "")),
			html.Attr("type", "button"),
			html.Attr("role", "tab"),
			html.Bind("id", props.ID),
			html.Bind("aria-selected", dom.If(props.Active, "true", "false")),
			html.Bind("aria-controls", dom.Str(props.Controls)),
			html.Bind("tabindex", dom.If(props.Active, "0", "-1")),
			html.OnClick(props.Onclick),
		},
		html.Children(children...),
	)
}

func TabsPanel(props TabsPanelProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attrs{
			html.Attr("data-part", "tabs-panel"),
			html.Bind("data-active", dom.If(props.Active, "true", "")),
			html.Attr("role", "tabpanel"),
			html.Bind("id", props.ID),
			html.Bind("aria-labelledby", dom.Str(props.LabelledBy)),
			html.Bind("hidden", !props.Active),
		},
		html.Children(children...),
	)
}
