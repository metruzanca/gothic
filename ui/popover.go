package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type PopoverState struct {
	ID   string
	Open bool
}

type PopoverOpenChanged struct {
	ID   string
	Open bool
}

func NewPopoverState(id string) PopoverState {
	return PopoverState{ID: id}
}

func (s PopoverState) Update(msg gothic.Msg) (PopoverState, gothic.Cmd) {
	switch msg := msg.(type) {
	case PopoverOpenChanged:
		if msg.ID == s.ID {
			s.Open = msg.Open
		}
	}
	return s, nil
}

type PopoverProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type PopoverTriggerProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type PopoverContentProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

func Popover(state PopoverState, props PopoverProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "popover"),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func PopoverTrigger(state PopoverState, props PopoverTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "popover-trigger"),
			attr.Attr("type", "button"),
			attr.Bind("id", state.ID+"-trigger"),
			attr.Bind("popovertarget", state.ID+"-content"),
			attr.Bind("aria-expanded", dom.If(state.Open, "true", "false")),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "anchor-name: --"+state.ID+"-anchor"),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func PopoverContent(state PopoverState, props PopoverContentProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "popover-content"),
			attr.Bind("id", state.ID+"-content"),
			attr.Attr("popover", "auto"),
			attr.Popover(state.Open),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "position-anchor: --"+state.ID+"-anchor; position-area: bottom span-right; inset: auto"),
			attr.Spread(props.Attrs),
			event.OnFunc("toggle", func(e gothic.Event) gothic.Msg {
				return PopoverOpenChanged{ID: state.ID, Open: e.NewState() == "open"}
			}),
		},
		html.Children(children...),
	)
}
