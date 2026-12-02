module github.com/metruzanca/gothic/examples/gothicbook

go 1.26.0

require (
	github.com/metruzanca/gothic v0.5.0
	github.com/metruzanca/gothic/ui v0.4.0
)

require (
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/go-json-experiment/json v0.0.0-20260623181947-01eb4420fa68 // indirect
	go.lsp.dev/jsonrpc2 v1.0.1 // indirect
	go.lsp.dev/protocol v1.0.1 // indirect
	go.lsp.dev/uri v1.0.1 // indirect
)

// Local development builds against this checkout. The Railway build drops
// these replaces and fetches the core and UI modules at the deployed commit.
// See railpack.json and README.md.
replace github.com/metruzanca/gothic => ../..

replace github.com/metruzanca/gothic/ui => ../../ui

replace github.com/metruzanca/gothic/browser => ../../browser
