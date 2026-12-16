package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type MenuState struct {
	ID    string
	Open  bool
	Value string
}

type MenuOpenChanged struct {
	ID   string
	Open bool
}

type MenuValueChanged struct {
	ID    string
	Value string
}

func NewMenuState(id string) MenuState {
	return MenuState{ID: id}
}

func (s MenuState) Update(msg gothic.Msg) (MenuState, gothic.Cmd) {
	switch msg := msg.(type) {
	case MenuOpenChanged:
		if msg.ID == s.ID {
			s.Open = msg.Open
		}
	case MenuValueChanged:
		if msg.ID == s.ID {
			s.Value = msg.Value
			s.Open = false
		}
	}
	return s, nil
}

type MenuProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type MenuTriggerProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type MenuPopupProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type MenuItemProps struct {
	gothic.Children
	Value    string
	Disabled *bool     `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

func Menu(state MenuState, props MenuProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "menu"),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func MenuTrigger(state MenuState, props MenuTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "menu-trigger"),
			attr.Attr("type", "button"),
			attr.Bind("id", state.ID+"-trigger"),
			attr.Attr("aria-haspopup", "menu"),
			attr.Bind("aria-controls", state.ID+"-popup"),
			attr.Bind("aria-expanded", dom.If(state.Open, "true", "false")),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "anchor-name: --"+state.ID+"-anchor"),
			attr.Spread(props.Attrs),
			event.OnClick(MenuOpenChanged{ID: state.ID, Open: !state.Open}),
		},
		html.Children(children...),
	)
}

func MenuPopup(state MenuState, props MenuPopupProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "menu-popup"),
			attr.Bind("id", state.ID+"-popup"),
			attr.Attr("role", "menu"),
			attr.Roving("[role=menuitem]", false),
			attr.Bind("aria-labelledby", state.ID+"-trigger"),
			attr.Attr("popover", "auto"),
			attr.Popover(state.Open),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "position-anchor: --"+state.ID+"-anchor; position-area: bottom span-right; inset: auto"),
			attr.Spread(props.Attrs),
			event.OnFunc("toggle", func(e gothic.Event) gothic.Msg {
				return MenuOpenChanged{ID: state.ID, Open: e.NewState() == "open"}
			}),
		},
		html.Children(children...),
	)
}

func MenuItem(state MenuState, props MenuItemProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "menu-item"),
			attr.Attr("type", "button"),
			attr.Attr("role", "menuitem"),
			attr.Bind("data-value", props.Value),
			attr.Bind("data-selected", dom.If(state.Value == props.Value, "true", "")),
			attr.Bind("data-disabled", dom.If(props.Disabled != nil && *props.Disabled, "true", "")),
			attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
			attr.Spread(props.Attrs),
			event.OnClick(MenuValueChanged{ID: state.ID, Value: props.Value}),
		},
		html.Children(children...),
	)
}
