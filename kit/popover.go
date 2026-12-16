package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type PopoverProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type PopoverTriggerProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type PopoverContentProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

func Popover(state ui.PopoverState, props PopoverProps, children ...gothic.Component) gothic.Component {
	return ui.Popover(
		state,
		ui.PopoverProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-popover relative inline-block "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func PopoverTrigger(state ui.PopoverState, props PopoverTriggerProps, children ...gothic.Component) gothic.Component {
	return ui.PopoverTrigger(
		state,
		ui.PopoverTriggerProps{
			Attrs: html.Attr{
				attr.Bind("class", "inline-flex h-9 items-center justify-center rounded-md border border-[var(--kit-border)] bg-[var(--kit-card)] px-3 text-sm font-medium text-[var(--kit-foreground)] hover:bg-[var(--kit-muted)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func PopoverContent(state ui.PopoverState, props PopoverContentProps, children ...gothic.Component) gothic.Component {
	return ui.PopoverContent(
		state,
		ui.PopoverContentProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-popup w-72 rounded-lg border border-[var(--kit-border)] bg-[var(--kit-card)] p-4 text-sm text-[var(--kit-card-foreground)] shadow-lg outline-none "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

type DialogProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type DialogTriggerProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type DialogPanelProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type DialogTitleProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type DialogDescriptionProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type DialogCloseProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

func Dialog(state ui.DialogState, props DialogProps, children ...gothic.Component) gothic.Component {
	return ui.Dialog(
		state,
		ui.DialogProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-dialog "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func DialogTrigger(state ui.DialogState, props DialogTriggerProps, children ...gothic.Component) gothic.Component {
	return ui.DialogTrigger(
		state,
		ui.DialogTriggerProps{
			Attrs: html.Attr{
				attr.Bind("class", "inline-flex h-9 items-center justify-center rounded-md border border-[var(--kit-border)] bg-[var(--kit-card)] px-3 text-sm font-medium text-[var(--kit-foreground)] hover:bg-[var(--kit-muted)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func DialogPanel(state ui.DialogState, props DialogPanelProps, children ...gothic.Component) gothic.Component {
	return ui.DialogPanel(
		state,
		ui.DialogPanelProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-dialog-panel m-auto w-full max-w-md rounded-xl border border-[var(--kit-border)] bg-[var(--kit-card)] p-6 text-[var(--kit-card-foreground)] shadow-xl backdrop:bg-black/40 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func DialogTitle(state ui.DialogState, props DialogTitleProps, children ...gothic.Component) gothic.Component {
	return ui.DialogTitle(
		state,
		ui.DialogTitleProps{
			Attrs: html.Attr{
				attr.Bind("class", "text-lg font-semibold "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func DialogDescription(state ui.DialogState, props DialogDescriptionProps, children ...gothic.Component) gothic.Component {
	return ui.DialogDescription(
		state,
		ui.DialogDescriptionProps{
			Attrs: html.Attr{
				attr.Bind("class", "mt-2 text-sm text-[var(--kit-muted-foreground)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func DialogClose(state ui.DialogState, props DialogCloseProps, children ...gothic.Component) gothic.Component {
	return ui.DialogClose(
		state,
		ui.DialogCloseProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-icon-x inline-flex h-9 items-center justify-center rounded-md border border-[var(--kit-border)] bg-[var(--kit-card)] px-3 text-sm font-medium text-[var(--kit-foreground)] hover:bg-[var(--kit-muted)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}
