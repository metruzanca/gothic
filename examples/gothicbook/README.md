# Gothicbook

A small demo for the gothic UI primitives and the styled kit.

## Run

```sh
go generate
go run .
```

Open <http://localhost:8080>. Set `PORT` to change the port.

The example is a nested module pinned to gothic, ui, and kit. During deploy
the build updates all three to the deployed commit.

## Shows

Every primitive is shown twice: first as the headless `ui` component styled by
the demo's `style.css`, then as the styled `kit` component using the embedded
kit theme.

- `Button` with variants, sizes, and disabled states
- `Field` with a label, description, inline validation, and child input
- `Checkbox` and `Switch` as controlled primitives
- `Tabs` with roving keyboard navigation and app-owned active state
- `Accordion` with app-owned open state
- `Combobox` with local filtering, keyboard navigation, hover states, chips,
  and single or multiple selection
- `Popover`, `Dialog`, `Menu`, `Select`, and `Tooltip` popup and overlay parts
- a server-backed button that runs an RPC procedure
- client-side routing with server-rendered deep links
- a system-aware theme with a session-only manual toggle

The headless `ui` package ships no CSS. `style.css` styles the headless
example markup through `[data-part]` and `[data-*]` attributes. The `kit`
package includes its own embedded theme stylesheet through
`kit.StylesheetURL()`.

## Navigation and theme

The sidebar links to flat, deep-linkable paths:

- `/` overview
- `/button`, `/field`, `/checkbox`, `/switch`, `/tabs`, `/accordion`,
  `/combobox`, `/popover`, `/dialog`, `/menu`, `/select`, `/tooltip`

`NewModelAt` maps the request path to the initial page on the server, and a
`LocationChanged` handler does the same on the client. Links use the `route`
attribute, and the active item is marked with `class:active`.

The theme follows `prefers-color-scheme`. The sidebar toggle only sets a
`data-theme` attribute for the current page load. It is not stored anywhere, so
a reload returns to the system setting. The toggle is registered by a small
script set through the `ExtraHead` field of `gothic.WithDocument`.

## Social preview

The page is served by chi with `gothic.PageHandler`, so it ships a full
document: title, description, favicon links, OpenGraph tags, and an absolute
`og:image`. The 1200x630 card is `assets/og.png`, rendered from `assets/og.html`.

## Deploy

Railway deploys this folder as the `Gothic UI` service:

- repository `metruzanca/gothic`, branch `main`
- root directory `/examples/gothicbook`
- builder RAILPACK
- no dashboard build or start command

`railpack.json` owns the build. It installs `git`, then the build step fetches
the core, ui, and kit modules at the deployed commit. Checksum database lookup
is skipped for the gothic module family so a transient sum.golang.org error
does not fail the deploy.

The stylesheet, wordmark, and social card URLs carry a content hash (`?v=...`).
The Railway edge caches static assets for hours, so the hash ensures a deploy is
never served the previous file. Generated JavaScript modules and the runtime are
served with `Cache-Control: no-store`.

Do not add a `Dockerfile` to this folder. It would switch the service to the
Docker builder and bypass `railpack.json`.
