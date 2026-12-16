//go:generate go tool gothic generate .

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/metruzanca/gothic"
)

// guestbook keeps every message in memory. All visitors share the list, and it
// resets when the process restarts.
type guestbook struct {
	mu       sync.Mutex
	messages []Message
}

func (g *guestbook) Messages() []Message {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]Message(nil), g.messages...)
}

func (g *guestbook) Post(ctx context.Context, text string) (Message, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Message{}, gothic.BadRequest("write something first")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	msg := Message{Text: text}
	g.messages = append(g.messages, msg)
	return msg, nil
}

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Fatal(http.ListenAndServe(addr, newRouter(&guestbook{})))
}

func newRouter(g *guestbook) http.Handler {
	var procedures gothic.ProcedureList
	RegisterProcedures(&procedures, g)

	r := chi.NewRouter()
	r.Handle("/_gothic/*", gothic.Assets())
	r.Method(http.MethodPost, "/_gothic/rpc/{name}", gothic.RPC(procedures))
	r.Handle("/*", gothic.PageHandler(
		gothic.NewAppFunc(func(r *http.Request) Model {
			return NewModel(g.Messages())
		}),
		gothic.Document{
			Title:       "Gothic guestbook",
			Description: "A tiny guestbook with typed server procedures in gothic.",
		},
	))
	return r
}
