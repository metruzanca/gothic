//go:generate go tool gothic generate .

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/metruzanca/gothic"
)

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Fatal(http.ListenAndServe(addr, newRouter()))
}

type service struct{}

func (service) Search(ctx context.Context, query string) (string, error) {
	select {
	case <-time.After(150 * time.Millisecond):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return strings.ToUpper(query), nil
}

func (service) Check(ctx context.Context) error {
	return gothic.Internal("check failed", errors.New("simulated failure"))
}

func (service) Watch(ctx context.Context, label string) (<-chan StreamLine, error) {
	lines := make(chan StreamLine)
	go func() {
		defer close(lines)
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		for n := 1; ; n++ {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case lines <- StreamLine{Text: fmt.Sprintf("%s #%d", label, n)}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return lines, nil
}

func newRouter() http.Handler {
	var procedures gothic.ProcedureList
	RegisterProcedures(&procedures, service{})
	app := gothic.NewApp(Model{WatchLabel: "live"})
	doc := gothic.Document{
		Title:       "Gothic effects",
		Description: "Timers, cancellable commands, subscriptions, and command failures in gothic.",
		ExtraHead:   `<style>body{font-family:system-ui,sans-serif;max-width:40rem;margin:2rem auto;padding:0 1rem;line-height:1.5}section{margin:2rem 0}.status{color:#555}.error{color:#b00020}</style>`,
	}
	return gothic.Handler(app, procedures, doc)
}
