//go:generate go tool gothic generate .

package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/metruzanca/gothic"
)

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
	r.Handle("/*", gothic.PageHandler(
		gothic.NewApp(NewModel()),
		gothic.Document{
			Title:       "Nested stateful components",
			Description: "Nested stateful components with local and shared state in gothic.",
		},
	))
	return r
}
