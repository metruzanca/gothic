//go:generate go tool gothic generate .

package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/metruzanca/gothic"
	_ "modernc.org/sqlite"
)

//go:embed style.css
var styleCSS []byte

type store struct {
	db *sql.DB
}

func openStore(path string) (*store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			completed INTEGER NOT NULL DEFAULT 0
		)
	`); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &store{db: db}, nil
}

func (s *store) close() error {
	return s.db.Close()
}

func (s *store) list(ctx context.Context) (TodoData, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, title, completed FROM todos ORDER BY id`)
	if err != nil {
		return TodoData{}, err
	}
	defer func() { _ = rows.Close() }()

	todos := make([]Todo, 0)
	active := 0
	completed := 0
	for rows.Next() {
		var todo Todo
		var done int
		if err := rows.Scan(&todo.ID, &todo.Title, &done); err != nil {
			return TodoData{}, err
		}
		todo.Completed = done != 0
		if todo.Completed {
			completed++
		} else {
			active++
		}
		todos = append(todos, todo)
	}
	if err := rows.Err(); err != nil {
		return TodoData{}, err
	}

	word := "items"
	if active == 1 {
		word = "item"
	}
	return TodoData{
		Todos:          todos,
		ActiveCount:    active,
		CompletedCount: completed,
		HasTodos:       len(todos) > 0,
		HasCompleted:   completed > 0,
		AllDone:        len(todos) > 0 && active == 0,
		ItemWord:       word,
	}, nil
}

func (s *store) add(ctx context.Context, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("todo title is empty")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO todos(title, completed) VALUES(?, 0)`, title)
	return err
}

func (s *store) setTitle(ctx context.Context, id int64, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return s.delete(ctx, id)
	}
	_, err := s.db.ExecContext(ctx, `UPDATE todos SET title = ? WHERE id = ?`, title, id)
	return err
}

func (s *store) toggle(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE todos SET completed = CASE completed WHEN 0 THEN 1 ELSE 0 END WHERE id = ?`, id)
	return err
}

func (s *store) setAllCompleted(ctx context.Context, completed bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE todos SET completed = ?`, completed)
	return err
}

func (s *store) delete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM todos WHERE id = ?`, id)
	return err
}

func (s *store) clearCompleted(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM todos WHERE completed = 1`)
	return err
}

type procedures struct {
	store *store
}

func (p procedures) ListTodos(ctx context.Context) (TodoData, error) {
	return p.store.list(ctx)
}

func (p procedures) AddTodo(ctx context.Context, title string) error {
	return p.store.add(ctx, title)
}

func (p procedures) SetTodoTitle(ctx context.Context, args SetTodoTitleArgs) error {
	return p.store.setTitle(ctx, args.ID, args.Title)
}

func (p procedures) ToggleTodo(ctx context.Context, id int64) error {
	return p.store.toggle(ctx, id)
}

func (p procedures) SetAllCompleted(ctx context.Context, completed bool) error {
	return p.store.setAllCompleted(ctx, completed)
}

func (p procedures) DeleteTodo(ctx context.Context, id int64) error {
	return p.store.delete(ctx, id)
}

func (p procedures) ClearCompleted(ctx context.Context) error {
	return p.store.clearCompleted(ctx)
}

func main() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = ":memory:"
	}
	st, err := openStore(path)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = st.close() }()

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	log.Fatal(http.ListenAndServe(addr, newRouter(st)))
}

func newRouter(st *store) http.Handler {
	var registered gothic.ProcedureList
	RegisterProcedures(&registered, procedures{store: st})

	r := chi.NewRouter()
	r.Handle("/_gothic/*", gothic.Assets())
	r.Method(http.MethodPost, "/_gothic/rpc/{name}", gothic.RPC(registered))
	r.Get("/style.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write(styleCSS)
	})
	r.Handle("/*", gothic.PageHandler(
		gothic.NewAppFunc(func(r *http.Request) Model {
			data, err := st.list(r.Context())
			model := NewModelAt(data, r.URL.Path)
			if err != nil {
				model.Failure = err.Error()
			}
			return model
		}),
		gothic.Document{
			Title:  "Gothic TodoMVC",
			Styles: []string{"/style.css"},
		},
	))
	return r
}
