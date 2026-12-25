# gothic kit

Styled components for gothic built on `github.com/metruzanca/gothic/ui`.
`kit` owns the built-in theme, Tailwind utility classes compiled with
[rocketwind](https://github.com/andreyvit/rocketwind), and default icons from
[lucide-go](https://github.com/kaugesaar/lucide-go).

Add both component packages to an app prelude:

```go
//gothic:components github.com/metruzanca/gothic/ui
//gothic:components github.com/metruzanca/gothic/kit
```

Include the embedded stylesheet in the document:

```go
doc := gothic.DefaultDocument()
doc.Styles = []string{kit.StylesheetURL()}
```

`kit.StylesheetURL()` is served by `gothic.Assets()` through the core asset
registry with immutable caching.

## Using components

`kit` consumes `ui` state types and messages directly. Apps import `ui` for
state constructors and change messages and `kit` for styled components:

```go
kit.Button(kit.ButtonProps{Variant: kit.ButtonPrimary, Onclick: Saved{}}, html.Static("Save"))

kit.Tabs(
	m.Tabs,
	kit.TabsProps{},
	kit.TabsList(m.Tabs, kit.TabsListProps{Label: dom.Ptr("Settings")}, /* ... */),
)

kit.Checkbox(m.Done, kit.CheckboxProps{}, html.Static("Done"))
```

Styled props are self-contained structs. Common visual axes use typed Go enums
such as `kit.ButtonPrimary`, `kit.ButtonSecondary`, `kit.ButtonGhost`,
`kit.ButtonDanger`, and `kit.SizeSmall`, `kit.SizeMedium`, `kit.SizeLarge`.
Every component also accepts `Class` and `Attrs` escape hatches.

See the component files for the full list: Button, Field, Input, Form,
Checkbox, Switch, Tabs, Accordion, Combobox, Popover, Dialog, Menu, Select, and
Tooltip.

## Theme

The default stylesheet defines semantic CSS custom properties on `:root` and
switches them with `prefers-color-scheme: dark` or an explicit `data-theme`
attribute:

```css
:root[data-theme="dark"] { --kit-primary: #3b82f6; }
```

Override tokens in your own CSS, or compile a custom stylesheet with rocketwind:

```go
css, err := kit.BuildCSS(map[string]string{
	"--kit-primary": "#0f766e",
}, []string{"bg-[var(--kit-primary)]"})

url, err := kit.RegisterCSS(map[string]string{
	"--kit-primary": "#0f766e",
}, []string{"bg-[var(--kit-primary)]"})
```

`BuildCSS` compiles the kit's class manifest plus your extra classes.
`RegisterCSS` registers the result with the core asset registry and returns its
hashed URL.

## Icons and stylesheet generation

Icons in the default theme are rendered from `lucide-go` into CSS mask data
URIs by `kit/internal/themecss`; the base CSS and utility classes are compiled
by `kit/cmd/genkitcss`.

Regenerate the committed `kit.css` and `classes.go` from the `kit` directory:

```sh
go run ./cmd/genkitcss
```

Regenerate the library manifest and glue from the repository root:

```sh
go run ./cmd/gothic generate ./kit
```
