//go:generate go tool gothic generate .

// Command todomvc is a gothic TodoMVC running on Laravel Go.
package main

import (
	"context"
	"strings"
	"sync"

	gothiclaravel "github.com/metruzanca/gothic/laravel"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// store keeps one list per session. A real app would use Laravel models and
// the database; the example keeps the seam visible.
type store struct {
	mu    sync.Mutex
	next  int64
	items map[string][]Item
}

var todos = &store{items: map[string][]Item{}}

func (s *store) list(session string) []Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := s.items[session]
	out := make([]Item, len(items))
	copy(out, items)
	return out
}

func (s *store) add(session, text string) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	item := Item{ID: s.next, Text: text}
	s.items[session] = append(s.items[session], item)
	return item
}

func (s *store) toggle(session string, id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := s.items[session]
	for i := range items {
		if items[i].ID == id {
			items[i].Done = !items[i].Done
		}
	}
}

// procedures implements the Procedures interface declared in app.gth.
type procedures struct{}

func (f *AddArgs) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Text, rule.Required, rule.Max(200)))
}

func (procedures) Add(ctx context.Context, args AddArgs) (Item, error) {
	text := strings.TrimSpace(args.Text)
	if text == "" {
		return Item{}, gothiclaravel.Invalid("invalid_argument", "write something first", map[string]string{"text": "required"})
	}
	return todos.add(gothiclaravel.Session(ctx).ID(), text), nil
}

func (procedures) Toggle(ctx context.Context, args ToggleArgs) (int64, error) {
	todos.toggle(gothiclaravel.Session(ctx).ID(), args.ID)
	return args.ID, nil
}

func page(r *web.Request) *web.Response {
	head.Merge(r.Context(), head.Head{Title: "TodoMVC"})
	return gothiclaravel.Page(r, Model{Items: todos.list(r.Session().ID())})
}

func routes(route *routing.Router, _ *config.Config) {
	route.Get("/{path...}", page)
	RegisterProcedures(gothiclaravel.NewRegistrar(route), procedures{})
}

func main() {
	laravel.Run(laravel.Options{
		Packages: []laravel.Package{gothiclaravel.New()},
		Routes: laravel.Routes{
			Web:    routes,
			Health: "/up",
		},
	})
}
