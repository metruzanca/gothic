package ui

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type DialogState struct {
	ID   string
	Open bool
}

type DialogOpenChanged struct {
	ID   string
	Open bool
}

func NewDialogState(id string) DialogState {
	return DialogState{ID: id}
}

func (s DialogState) Update(msg gothic.Msg) (DialogState, gothic.Cmd) {
	switch msg := msg.(type) {
	case DialogOpenChanged:
		if msg.ID == s.ID {
			s.Open = msg.Open
		}
	}
	return s, nil
}

type DialogProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type DialogTriggerProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type DialogPanelProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type DialogTitleProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type DialogDescriptionProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

type DialogCloseProps struct {
	gothic.Children
	Attrs html.Attr `gothic:"optional"`
}

func Dialog(state DialogState, props DialogProps, children ...gothic.Component) gothic.Component {
	return html.Div(
		html.Attr{
			attr.Attr("data-part", "dialog"),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func DialogTrigger(state DialogState, props DialogTriggerProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "dialog-trigger"),
			attr.Attr("type", "button"),
			attr.Bind("id", state.ID+"-trigger"),
			attr.Bind("aria-haspopup", "dialog"),
			attr.Bind("aria-expanded", dom.If(state.Open, "true", "false")),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Spread(props.Attrs),
			event.OnClick(DialogOpenChanged{ID: state.ID, Open: true}),
		},
		html.Children(children...),
	)
}

func DialogPanel(state DialogState, props DialogPanelProps, children ...gothic.Component) gothic.Component {
	return html.Dialog(
		html.Attr{
			attr.Attr("data-part", "dialog-panel"),
			attr.Bind("id", state.ID+"-panel"),
			attr.Bind("aria-labelledby", state.ID+"-title"),
			attr.Dialog(state.Open),
			attr.Bind("data-open", dom.If(state.Open, "true", "")),
			attr.Spread(props.Attrs),
			event.On("cancel", DialogOpenChanged{ID: state.ID, Open: false}),
			event.On("close", DialogOpenChanged{ID: state.ID, Open: false}),
		},
		html.Children(children...),
	)
}

func DialogTitle(state DialogState, props DialogTitleProps, children ...gothic.Component) gothic.Component {
	return html.H2(
		html.Attr{
			attr.Attr("data-part", "dialog-title"),
			attr.Bind("id", state.ID+"-title"),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func DialogDescription(state DialogState, props DialogDescriptionProps, children ...gothic.Component) gothic.Component {
	return html.P(
		html.Attr{
			attr.Attr("data-part", "dialog-description"),
			attr.Bind("id", state.ID+"-description"),
			attr.Spread(props.Attrs),
		},
		html.Children(children...),
	)
}

func DialogClose(state DialogState, props DialogCloseProps, children ...gothic.Component) gothic.Component {
	return html.Button(
		html.Attr{
			attr.Attr("data-part", "dialog-close"),
			attr.Attr("type", "button"),
			attr.Spread(props.Attrs),
			event.OnClick(DialogOpenChanged{ID: state.ID, Open: false}),
		},
		html.Children(children...),
	)
}
