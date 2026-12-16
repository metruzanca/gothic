//go:generate go tool gothic generate .

package main

import (
	_ "embed"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/metruzanca/gothic"
)

//go:embed style.css
var pageCSS []byte

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Fatal(http.ListenAndServe(addr, newRouter()))
}

func newRouter() http.Handler {
	r := chi.NewRouter()
	r.Handle("/_gothic/*", gothic.Assets())
	r.Get("/style.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write(pageCSS)
	})
	r.Handle("/*", gothic.PageHandler(
		gothic.NewAppFunc(func(r *http.Request) Model {
			return NewModel(r.URL.Path)
		}),
		gothic.Document{
			Title:       "Gothic router",
			Description: "Client-side routing and server-rendered deep links in gothic.",
		},
	))
	return r
}
