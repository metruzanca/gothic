//go:generate go tool gothic generate .

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/metruzanca/gothic"
)

type procedures struct{}

func (procedures) Greeting(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "", errors.New("type a name first")
	}
	return "Hello, " + name, nil
}

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Fatal(http.ListenAndServe(addr, newRouter()))
}

func newRouter() http.Handler {
	var registered gothic.ProcedureList
	RegisterProcedures(&registered, procedures{})
	RegisterComponentLoaders(&registered)

	r := chi.NewRouter()
	r.Handle("/_gothic/*", gothic.Assets())
	r.Method(http.MethodPost, "/_gothic/rpc/{name}", gothic.RPC(registered))
	r.Get("/style.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(pageCSS))
	})
	r.Handle("/*", gothic.PageHandler(
		gothic.NewAppFunc(func(r *http.Request) Model {
			return NewModel(r.URL.Path)
		}),
		gothic.Document{
			Title:       "Gothic pages",
			Description: "Page-scoped state with nested page components.",
			Styles:      []string{"/style.css"},
		},
	))
	return r
}

const pageCSS = `
body { font-family: system-ui, sans-serif; margin: 0; background: #f7f6f3; color: #222; }
.app { max-width: 42rem; margin: 0 auto; padding: 2rem; }
.nav { display: flex; gap: 1rem; margin-bottom: 2rem; }
.nav a { color: #555; text-decoration: none; }
.nav a.active { color: #111; font-weight: 600; }
.page { background: white; border: 1px solid #e2ded6; border-radius: 12px; padding: 1.5rem; }
.page h1 { margin-top: 0; }
input { padding: 0.5rem; border: 1px solid #c9c3b8; border-radius: 6px; }
button { padding: 0.5rem 0.8rem; border: 1px solid #c9c3b8; border-radius: 6px; background: #fff; }
.meta { color: #777; font-size: 0.9rem; }
.notfound { color: #a33; }
`
