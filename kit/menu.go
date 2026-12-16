package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type MenuProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type MenuTriggerProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type MenuPopupProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type MenuItemProps struct {
	gothic.Children
	Value    string    `gothic:"optional"`
	Disabled *bool     `gothic:"optional"`
	Class    string    `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

func Menu(state ui.MenuState, props MenuProps, children ...gothic.Component) gothic.Component {
	return ui.Menu(
		state,
		ui.MenuProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-popover relative inline-block "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func MenuTrigger(state ui.MenuState, props MenuTriggerProps, children ...gothic.Component) gothic.Component {
	return ui.MenuTrigger(
		state,
		ui.MenuTriggerProps{
			Attrs: html.Attr{
				attr.Bind("class", "inline-flex h-9 items-center justify-center rounded-md border border-[var(--kit-border)] bg-[var(--kit-card)] px-3 text-sm font-medium text-[var(--kit-foreground)] hover:bg-[var(--kit-muted)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func MenuPopup(state ui.MenuState, props MenuPopupProps, children ...gothic.Component) gothic.Component {
	return ui.MenuPopup(
		state,
		ui.MenuPopupProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-popup min-w-44 rounded-lg border border-[var(--kit-border)] bg-[var(--kit-card)] p-1 text-sm text-[var(--kit-card-foreground)] shadow-lg outline-none "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func MenuItem(state ui.MenuState, props MenuItemProps, children ...gothic.Component) gothic.Component {
	return ui.MenuItem(
		state,
		ui.MenuItemProps{
			Value:    props.Value,
			Disabled: props.Disabled,
			Attrs: html.Attr{
				attr.Bind("class", "flex w-full items-center rounded-md px-2 py-1.5 text-left outline-none hover:bg-[var(--kit-muted)] focus:bg-[var(--kit-muted)] disabled:pointer-events-none disabled:opacity-50 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

type SelectProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type SelectTriggerProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type SelectValueProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type SelectPopupProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type SelectOptionProps struct {
	gothic.Children
	Value    string    `gothic:"optional"`
	Disabled *bool     `gothic:"optional"`
	Class    string    `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

func Select(state ui.SelectState, props SelectProps, children ...gothic.Component) gothic.Component {
	return ui.Select(
		state,
		ui.SelectProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-popover relative inline-block "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func SelectTrigger(state ui.SelectState, props SelectTriggerProps, children ...gothic.Component) gothic.Component {
	return ui.SelectTrigger(
		state,
		ui.SelectTriggerProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-icon-chevron inline-flex h-9 min-w-44 items-center justify-between gap-2 rounded-md border border-[var(--kit-border)] bg-[var(--kit-card)] px-3 text-sm font-medium text-[var(--kit-foreground)] hover:bg-[var(--kit-muted)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func SelectValue(state ui.SelectState, props SelectValueProps, children ...gothic.Component) gothic.Component {
	return ui.SelectValue(
		state,
		ui.SelectValueProps{
			Attrs: html.Attr{
				attr.Bind("class", props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func SelectPopup(state ui.SelectState, props SelectPopupProps, children ...gothic.Component) gothic.Component {
	return ui.SelectPopup(
		state,
		ui.SelectPopupProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-popup min-w-44 rounded-lg border border-[var(--kit-border)] bg-[var(--kit-card)] p-1 text-sm text-[var(--kit-card-foreground)] shadow-lg outline-none "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func SelectOption(state ui.SelectState, props SelectOptionProps, children ...gothic.Component) gothic.Component {
	return ui.SelectOption(
		state,
		ui.SelectOptionProps{
			Value:    props.Value,
			Disabled: props.Disabled,
			Attrs: html.Attr{
				attr.Bind("class", "flex w-full cursor-pointer items-center rounded-md px-2 py-1.5 text-left outline-none hover:bg-[var(--kit-muted)] focus:bg-[var(--kit-muted)] data-[selected=true]:bg-[var(--kit-muted)] data-[selected=true]:font-medium "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

type TooltipProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type TooltipTriggerProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type TooltipContentProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

func Tooltip(state ui.TooltipState, props TooltipProps, children ...gothic.Component) gothic.Component {
	return ui.Tooltip(
		state,
		ui.TooltipProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-popover relative inline-block "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func TooltipTrigger(state ui.TooltipState, props TooltipTriggerProps, children ...gothic.Component) gothic.Component {
	return ui.TooltipTrigger(
		state,
		ui.TooltipTriggerProps{
			Attrs: html.Attr{
				attr.Bind("class", "inline-flex items-center rounded-md px-1 py-0.5 text-sm text-[var(--kit-foreground)] underline decoration-dotted underline-offset-4 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func TooltipContent(state ui.TooltipState, props TooltipContentProps, children ...gothic.Component) gothic.Component {
	return ui.TooltipContent(
		state,
		ui.TooltipContentProps{
			Attrs: html.Attr{
				attr.Bind("class", "kit-tooltip w-auto max-w-xs rounded-md bg-[var(--kit-foreground)] px-2 py-1 text-xs text-[var(--kit-background)] shadow-md "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}
