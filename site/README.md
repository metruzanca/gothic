# gothic.run site

The documentation site for gothic, served at <https://gothic.run>. It is a
gothic app in the `github.com/metruzanca/gothic/site` module, mounted on a
plain `net/http` mux in `main.go`. It renders the repository's `README.md` and
`docs/` at startup and returns static HTML.

The site owns its beginner-facing markdown in `site/content/`. The repository
root `README.md` and `docs/` remain maintainer and developer documentation and
can evolve independently.

## Development

From `site/`:

```sh
mise run check       # format, lint, shellcheck, and test
mise run run         # generate and serve on :8080 (PORT=... to change)
mise run generate    # regenerate view artifacts from a clean state
mise run test        # generate and run tests
mise run check-live  # verify the deployed site
```

The markdown in `site/content/` is embedded into the binary with `//go:embed`,
so the built site has no runtime file dependency. Tests run against the embedded
content and use in-memory fixtures for isolated cases.

The landing page detects the code block under the `A taste` heading and embeds
the live `/taste` counter demo below it. The demo is a real gothic app in
`taste/`; docs pages stay static.

## Deployment

Railway builds the `Gothic Docs` service from `/site` with Railpack and
`site/railpack.json`. The service runs with serverless sleep enabled, listens on
`PORT`, serves `/healthz`, and is exposed at <https://gothic.run>.

After deploying, verify the latest Railway deployment reaches `SUCCESS`, then
run `mise run check-live` from `site/`.
