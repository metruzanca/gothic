# gothic.run site

The documentation site for gothic, served at <https://gothic.run>. It is a
gothic app in the `github.com/metruzanca/gothic/site` module, mounted on a
plain `net/http` mux in `main.go`. It renders the repository's `README.md` and
`docs/` at startup and returns static HTML.

The site lives inside the main gothic repository so docs and site stay in sync
without a copy or content sync step.

## Development

From `site/`:

```sh
mise run check       # format, lint, shellcheck, and test
mise run run         # generate and serve on :8080 (PORT=... to change)
mise run generate    # regenerate view artifacts from a clean state
mise run test        # generate and run tests
mise run check-live  # verify the deployed site
```

`make run` serves `README.md` and `docs/` from the repository root by default.
Set `DOCS_DIR` to serve a different directory. Tests use `testdata/content` for
isolated fixture cases and load the repository docs for real-content and link
checks.

The landing page detects the code block under the `A taste` heading and embeds
the live `/taste` counter demo below it. The demo is a real gothic app in
`taste/`; docs pages stay static.

## Deployment

Railway builds the repository-root `Dockerfile` for the `Gothic Docs` service,
which is connected to `metruzanca/gothic`. The image copies `README.md` and
`docs/` into `/app/content` and runs the site binary. The service listens on
`PORT`, serves `/healthz`, and is exposed at <https://gothic.run>.

After deploying, verify the latest Railway deployment reaches `SUCCESS`, then
run `mise run check-live` from `site/`.
