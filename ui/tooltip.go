package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type TooltipState struct {
	ID   string
	Open bool
}

type TooltipOpenChanged struct {
	ID   string
	Open bool
}

func NewTooltipState(id string) TooltipState {
	return TooltipState{ID: id}
}

func (s TooltipState) Update(msg gothic.Msg) (TooltipState, gothic.Cmd) {
	switch msg := msg.(type) {
	case TooltipOpenChanged:
		if msg.ID == s.ID {
			s.Open = msg.Open
		}
	}
	return s, nil
}

type TooltipProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type TooltipTriggerProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type TooltipContentProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

func Tooltip(state TooltipState, props TooltipProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "tooltip"),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func TooltipTrigger(state TooltipState, props TooltipTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "tooltip-trigger"),
			attr.Attr("type", "button"),
			attr.Bind("id", state.ID+"-trigger"),
			attr.Bind("aria-describedby", state.ID+"-content"),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "anchor-name: --"+state.ID+"-anchor"),
			attr.Spread(props.Attrs),
			event.OnMouseEnter(TooltipOpenChanged{ID: state.ID, Open: true}),
			event.OnMouseLeave(TooltipOpenChanged{ID: state.ID, Open: false}),
			event.OnFocus(TooltipOpenChanged{ID: state.ID, Open: true}),
			event.OnBlur(TooltipOpenChanged{ID: state.ID, Open: false}),
			event.OnEscape(TooltipOpenChanged{ID: state.ID, Open: false}),
		},
		html.Children(children...),
	)
}

func TooltipContent(state TooltipState, props TooltipContentProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "tooltip-content"),
			attr.Bind("id", state.ID+"-content"),
			attr.Attr("role", "tooltip"),
			attr.Attr("popover", "manual"),
			attr.Popover(state.Open),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Bind("style", "position-anchor: --"+state.ID+"-anchor; position-area: top span-right; inset: auto"),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}
