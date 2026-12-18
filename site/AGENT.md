# gothic.run site

The documentation site for [gothic](https://github.com/metruzanca/gothic) lives
in `site/` in the main repository and is served at <https://gothic.run>. It is
a gothic app mounted on a plain `net/http` mux in `main.go`.

## Positioning

The landing page opens by framing gothic as a way to build frontends in Go with
a Model-View-Update pattern inspired by Charmbracelet's Bubble Tea. It shows a
small counter example, explains that the app renders on the server and compiles
to JavaScript for the browser (SSR and hydration), then briefly shows typed
server procedures. Keep the overview high level and link to the docs for
details; do not list expected pieces like documents or assets.

Name the two integration paths: Laravel Go through `gothic/laravel` when you
want sessions, auth, and framework conventions handled, or your own chi or
`net/http` backend when you want a minimal Go stack. Never describe gothic as
batteries-included or as a framework you swap your server for.

## Content

The site owns its beginner-facing markdown in `site/content/`, embedded into the
binary with `//go:embed`. The repository-root `README.md` and `docs/` are
maintainer and developer docs, including ADRs, and can differ from the site.

- `site/content/README.md` is the landing page.
- `site/content/docs/` holds the guide, reference pages, and integration guides:
  `docs/guides/backends.md` at `/guides/backends` and `docs/guides/laravel.md`
  at `/guides/laravel`.
- `site/content/docs/cheatsheets/` holds pages for developers coming from
  React/Redux (`/cheatsheets/react`), Lustre (`/cheatsheets/lustre`), and Bubble
  Tea (`/cheatsheets/bubbletea`). They are site-only and not mirrored to root
  `docs/`.
- The shared reference and guide pages (`SYNTAX.md`, `PITCH.md`, `MODULES.md`,
  `PLAN.md`, `RELEASING.md`, and `docs/guide/*.md`) mirror the repository
  `docs/` copies. Edit both; root `mise run check` diffs the pairs.
- `sources` in `content.go` maps each markdown file to a route, title, and
  sidebar group. Its order drives the sidebar and previous/next links.
- Edit links point at the main `gothic` repository. At deploy time the ref comes
  from `RAILWAY_GIT_COMMIT_SHA` when present, otherwise the module version.

The landing page embeds the live `/taste` counter demo below its first code
block. The demo is the real gothic app in `taste/` with a client counter; docs
pages stay static.

## Writing pages

- Use absolute site routes for internal links (`/guide/quickstart`, `/syntax`).
- Use `go` fences for gothic apps.
- Do not claim features that do not exist. Check snippets against the current
  gothic and Laravel adapter APIs before publishing.

## Verification

```sh
mise run check
```

The task formats with goimports, lints, shellchecks the live-check script, and
runs `make test`. `make generate` deletes generated view artifacts first so
checks match a clean Railpack build. Tests run against the embedded
`site/content/` and use in-memory fixtures for isolated cases.

## Deploy

A push to `main` deploys through Railway, which builds `/site` with Railpack and
`site/railpack.json`. Serverless sleep is enabled. The service listens on `PORT`
and serves `/healthz`.

After pushing, verify the latest Railway deployment reaches `SUCCESS`. If it
fails, check the build logs or deployment diagnosis. Then run:

```sh
mise run check-live
```

This checks `/healthz`, `/`, `/taste`, `/guide/quickstart`, and
`/guide/procedures` on the deployed site.

## Repository

One repository: [gothic](https://github.com/metruzanca/gothic), with the Laravel
adapter in `laravel/`, examples in `examples/`, and this site in `site/`.
