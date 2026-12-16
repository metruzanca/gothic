package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type TabsProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type TabsListProps struct {
	gothic.Children
	Label *string   `gothic:"optional"`
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type TabsTriggerProps struct {
	gothic.Children
	Value    string    `gothic:"optional"`
	Disabled *bool     `gothic:"optional"`
	Class    string    `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

type TabsPanelProps struct {
	gothic.Children
	Value string    `gothic:"optional"`
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

func Tabs(state ui.TabsState, props TabsProps, children ...gothic.Component) gothic.Component {
	return ui.Tabs(
		state,
		ui.TabsProps{
			Attrs: html.Attr{
				attr.Bind("class", "flex flex-col gap-2 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func TabsList(state ui.TabsState, props TabsListProps, children ...gothic.Component) gothic.Component {
	return ui.TabsList(
		state,
		ui.TabsListProps{
			Label: props.Label,
			Attrs: html.Attr{
				attr.Bind("class", "inline-flex items-center gap-1 rounded-lg bg-[var(--kit-muted)] p-1 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func TabsTrigger(state ui.TabsState, props TabsTriggerProps, children ...gothic.Component) gothic.Component {
	return ui.TabsTrigger(
		state,
		ui.TabsTriggerProps{
			Value:    props.Value,
			Disabled: props.Disabled,
			Attrs: html.Attr{
				attr.Bind("class", "inline-flex h-8 items-center justify-center rounded-md px-3 text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] data-[active=true]:bg-[var(--kit-background)] data-[active=true]:text-[var(--kit-foreground)] data-[active=true]:shadow-sm disabled:pointer-events-none disabled:opacity-50 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func TabsPanel(state ui.TabsState, props TabsPanelProps, children ...gothic.Component) gothic.Component {
	return ui.TabsPanel(
		state,
		ui.TabsPanelProps{
			Value: props.Value,
			Attrs: html.Attr{
				attr.Bind("class", "rounded-lg border border-[var(--kit-border)] bg-[var(--kit-card)] p-4 text-sm "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

type AccordionProps struct {
	gothic.Children
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type AccordionItemProps struct {
	gothic.Children
	Value string    `gothic:"optional"`
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

type AccordionTriggerProps struct {
	gothic.Children
	Value    string    `gothic:"optional"`
	Disabled *bool     `gothic:"optional"`
	Class    string    `gothic:"optional"`
	Attrs    html.Attr `gothic:"optional"`
}

type AccordionPanelProps struct {
	gothic.Children
	Value string    `gothic:"optional"`
	Class string    `gothic:"optional"`
	Attrs html.Attr `gothic:"optional"`
}

func Accordion(state ui.AccordionState, props AccordionProps, children ...gothic.Component) gothic.Component {
	return ui.Accordion(
		state,
		ui.AccordionProps{
			Attrs: html.Attr{
				attr.Bind("class", "flex flex-col divide-y divide-[var(--kit-border)] rounded-lg border border-[var(--kit-border)] bg-[var(--kit-card)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func AccordionItem(state ui.AccordionState, props AccordionItemProps, children ...gothic.Component) gothic.Component {
	return ui.AccordionItem(
		state,
		ui.AccordionItemProps{
			Value: props.Value,
			Attrs: html.Attr{
				attr.Bind("class", "px-4 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func AccordionTrigger(state ui.AccordionState, props AccordionTriggerProps, children ...gothic.Component) gothic.Component {
	return ui.AccordionTrigger(
		state,
		ui.AccordionTriggerProps{
			Value:    props.Value,
			Disabled: props.Disabled,
			Attrs: html.Attr{
				attr.Bind("class", "flex w-full items-center justify-between py-3 text-left text-sm font-medium text-[var(--kit-foreground)] hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] disabled:pointer-events-none disabled:opacity-50 "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}

func AccordionPanel(state ui.AccordionState, props AccordionPanelProps, children ...gothic.Component) gothic.Component {
	return ui.AccordionPanel(
		state,
		ui.AccordionPanelProps{
			Value: props.Value,
			Attrs: html.Attr{
				attr.Bind("class", "pb-4 text-sm text-[var(--kit-muted-foreground)] "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}
