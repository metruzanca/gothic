# gothic.run site

The documentation site for [gothic](https://github.com/metruzanca/gothic) lives
in `site/` in the main repository and is served at <https://gothic.run>. It is
a gothic app mounted on a plain `net/http` mux in `main.go`.

## Positioning

The landing page must make the integration model obvious before anything else:
gothic is the UI part of a full-stack Go app, the pieces you would otherwise
use Next.js for (server rendering, hydration, client state, typed server
functions, documents, assets), and you add it to the backend you already run.
Name the two paths: Laravel Go through `gothic/laravel` when you want sessions,
auth, and framework conventions handled, or your own chi or `net/http` backend
when you want a minimal Go stack. Never describe gothic as batteries-included or
as a framework you swap your server for.

## Content

The site reads the repository directly. There is no content sync step.

- `../README.md` is the landing page.
- `../docs/` holds the guide, reference pages, and integration guides under
  `docs/guides/`: `backends.md` at `/guides/backends` and `laravel.md` at
  `/guides/laravel`.
- `sources` in `content.go` maps each markdown file to a route, title, and
  sidebar group. Its order drives the sidebar and previous/next links.
- Edit links point at the main `gothic` repository. At deploy time the ref comes
  from `RAILWAY_GIT_COMMIT_SHA` when present, otherwise the module version.

The landing page detects the code block under the `A taste` heading and embeds
the live `/taste` counter demo below it. The demo is the real gothic app in
`taste/` with a client counter; docs pages stay static.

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
checks match a clean Docker build. Tests use `testdata/content` for isolated
fixtures and load `../README.md` and `../docs` for real-content and internal-link
checks.

## Deploy

A push to `main` deploys through Railway, which builds the repository-root
`Dockerfile`. The service listens on `PORT` and serves `/healthz`.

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
