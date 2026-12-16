package kit

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/ui"
)

type ButtonProps struct {
	gothic.Children
	Variant   ButtonVariant `gothic:"optional"`
	Size      Size          `gothic:"optional"`
	Type      *string       `gothic:"optional"`
	Disabled  *bool         `gothic:"optional"`
	AriaLabel *string       `gothic:"optional"`
	Onclick   gothic.Msg    `gothic:"optional"`
	Class     string        `gothic:"optional"`
	Attrs     html.Attr     `gothic:"optional"`
}

func Button(props ButtonProps, children ...gothic.Component) gothic.Component {
	return ui.Button(
		ui.ButtonProps{
			Type:      props.Type,
			Disabled:  props.Disabled,
			AriaLabel: props.AriaLabel,
			Onclick:   props.Onclick,
			Attrs: html.Attr{
				attr.Bind("class", "inline-flex items-center justify-center gap-2 rounded-md font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--kit-ring)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--kit-background)] disabled:pointer-events-none disabled:opacity-50 "+
					dom.If(props.Variant == "secondary", "border border-[var(--kit-border)] bg-[var(--kit-secondary)] text-[var(--kit-secondary-foreground)] hover:bg-[var(--kit-secondary-hover)]",
						dom.If(props.Variant == "ghost", "bg-transparent text-[var(--kit-foreground)] hover:bg-[var(--kit-muted)]",
							dom.If(props.Variant == "danger", "bg-[var(--kit-danger)] text-[var(--kit-danger-foreground)] hover:bg-[var(--kit-danger-hover)]",
								"bg-[var(--kit-primary)] text-[var(--kit-primary-foreground)] hover:bg-[var(--kit-primary-hover)]")))+" "+
					dom.If(props.Size == "sm", "h-8 px-3 text-sm",
						dom.If(props.Size == "lg", "h-11 px-6 text-base",
							"h-9 px-4 text-sm"))+" "+props.Class),
				attr.Spread(props.Attrs),
			},
		},
		children...,
	)
}
