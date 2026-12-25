# Gothicbook

A fully static website for the headless gothic ui primitives.

## Run

```sh
go generate
go run .
python3 -m http.server --bind 0.0.0.0 --directory out 8080
```

`go run .` writes the static site into `out/`. Open <http://localhost:8080>.

The example is a nested module pinned to gothic and ui. During deploy the
build updates both to the deployed commit.

## Shows

- `Button` with primary, secondary, and disabled states, including a
  client-side counter
- `Field`, `Input`, and `Form` with validation and explicit ARIA wiring
- `Checkbox` and `Switch` as controlled primitives
- `Tabs` with roving keyboard navigation and app-owned active state
- `Accordion` with app-owned open state
- `Combobox` with local filtering, keyboard navigation, hover states, chips,
  and single or multiple selection
- `Popover`, `Dialog`, `Menu`, `Select`, and `Tooltip` popup and overlay parts
- client-side routing with pre-rendered static pages
- collapsible code snippets beside every example
- a system-aware theme with a session-only manual toggle

The headless `ui` package ships no CSS. `style.css` styles the demo markup
through `[data-part]` and `[data-*]` attributes.

## Static site

There is no server in this example. `go run .` pre-renders one HTML file per
route, copies the stylesheet, icons, social card, runtime, and hashed client
modules into `out/`, and exits. The generated app runs entirely in the browser;
its state and update loop are client-side.

## Navigation and theme

The sidebar links to flat, deep-linkable paths:

- `/` overview
- `/button`, `/field`, `/input`, `/form`, `/checkbox`, `/switch`, `/tabs`,
  `/accordion`, `/combobox`, `/popover`, `/dialog`, `/menu`, `/select`,
  `/tooltip`

`NewModelAt` maps the path to the initial page during static generation, and a
`LocationChanged` handler does the same on the client. Links use the `route`
attribute, and the active item is marked with `class:active`.

The theme follows `prefers-color-scheme`. The sidebar toggle only sets a
`data-theme` attribute for the current page load. It is not stored anywhere, so
a reload returns to the system setting. The toggle is registered by a small
script set through the `ExtraHead` field of `gothic.Document`.

## Social preview

Each page is a full static document with title, description, favicon links,
OpenGraph tags, and an absolute `og:image`. The 1200x630 card is
`assets/og.png`, rendered from `assets/og.html`.

## Deploy

Railway deploys this folder as the `Gothic UI` static website:

- repository `metruzanca/gothic`, branch `main`
- root directory `/examples/gothicbook`
- builder RAILPACK with `Staticfile` pointing at `out`

`railpack.json` owns the build. It installs Go and `git`, then the build step
fetches the core and ui modules at the deployed commit and runs `go run . -out
out`. Checksum database lookup is skipped for the gothic module family so a
transient sum.golang.org error does not fail the deploy.

The stylesheet, wordmark, and social card URLs carry a content hash (`?v=...`).
Generated JavaScript modules and the runtime also use content-hashed paths.

Do not add a `Dockerfile` to this folder. It would switch the service to the
Docker builder and bypass `railpack.json`.
