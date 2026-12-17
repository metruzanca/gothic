package gothic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func echoProcedure() Procedure {
	return Procedure{
		Name: "Echo",
		Bind: func(body []byte) (any, error) {
			var text string
			if err := UnmarshalArg(body, &text); err != nil {
				return nil, err
			}
			return &text, nil
		},
		Run: func(ctx context.Context, args any) (any, error) {
			return *(args.(*string)) + "!", nil
		},
	}
}

func TestRPCHandler(t *testing.T) {
	h := RPC([]Procedure{echoProcedure()})
	req := httptest.NewRequest(http.MethodPost, "https://example.com/_gothic/rpc/Echo", strings.NewReader(`{"args":["hi"]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"result":"hi!"`) {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestProcedureList(t *testing.T) {
	var procedures ProcedureList
	procedures.RegisterProcedure(echoProcedure())

	h := RPC(procedures)
	req := httptest.NewRequest(http.MethodPost, "https://example.com/_gothic/rpc/Echo", strings.NewReader(`{"args":["hi"]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"result":"hi!"`) {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestRPCRejects(t *testing.T) {
	h := RPC([]Procedure{echoProcedure()})
	cases := []struct {
		name   string
		method string
		path   string
		body   string
		header string
		origin string
		want   int
	}{
		{"method", http.MethodGet, "/_gothic/rpc/Echo", "", "application/json", "", http.StatusMethodNotAllowed},
		{"content type", http.MethodPost, "/_gothic/rpc/Echo", `{}`, "text/plain", "", http.StatusUnsupportedMediaType},
		{"unknown", http.MethodPost, "/_gothic/rpc/Nope", `{"args":[]}`, "application/json", "", http.StatusNotFound},
		{"cross origin", http.MethodPost, "/_gothic/rpc/Echo", `{"args":[]}`, "application/json", "https://evil.example", http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(c.method, "https://example.com"+c.path, strings.NewReader(c.body))
			req.Header.Set("Content-Type", c.header)
			if c.origin != "" {
				req.Header.Set("Origin", c.origin)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != c.want {
				t.Fatalf("status = %d, want %d, body = %s", w.Code, c.want, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), `"error"`) {
				t.Errorf("body missing the error envelope: %s", w.Body.String())
			}
		})
	}
}

func TestHandlerComposesPageAssetsAndProcedures(t *testing.T) {
	app := NewApp(markupModel{Text: "hello"})
	h := Handler(app, []Procedure{echoProcedure()}, Document{Title: "Test"})

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://example.com/about", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `<div data-gothic-root="app">hello</div>`) {
		t.Fatalf("page status = %d, body = %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://example.com/_gothic/runtime.js", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "export") {
		t.Fatalf("asset status = %d, body = %s", w.Code, w.Body.String())
	}

	req := httptest.NewRequest(http.MethodPost, "https://example.com/_gothic/rpc/Echo", strings.NewReader(`{"args":["hi"]}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"result":"hi!"`) {
		t.Fatalf("rpc status = %d, body = %s", w.Code, w.Body.String())
	}
}

type formTextArgs struct {
	Text string `json:"text"`
}

func formEchoProcedure() Procedure {
	return Procedure{
		Name: "FormEcho",
		Bind: func(body []byte) (any, error) {
			var args formTextArgs
			if err := UnmarshalArg(body, &args); err != nil {
				return nil, err
			}
			return &args, nil
		},
		Run: func(ctx context.Context, args any) (any, error) {
			return args.(*formTextArgs).Text, nil
		},
	}
}

func TestRPCFormRedirect(t *testing.T) {
	h := RPC([]Procedure{formEchoProcedure()})
	form := url.Values{"text": {"hi"}, "_token": {"x"}, "_redirect": {"/done"}}
	req := httptest.NewRequest(http.MethodPost, "https://example.com/_gothic/rpc/FormEcho", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Location"); got != "/done" {
		t.Fatalf("location = %q, want /done", got)
	}
}

func TestRPCStreamProcedure(t *testing.T) {
	stream := Procedure{
		Name:   "Watch",
		Stream: true,
		Bind: func(body []byte) (any, error) {
			var label string
			if err := UnmarshalArg(body, &label); err != nil {
				return nil, err
			}
			return &label, nil
		},
		Run: func(ctx context.Context, args any) (any, error) {
			label := *(args.(*string))
			ch := make(chan string, 2)
			ch <- label + " 1"
			ch <- label + " 2"
			close(ch)
			return (<-chan string)(ch), nil
		},
	}
	h := RPC([]Procedure{stream})
	req := httptest.NewRequest(http.MethodPost, "https://example.com/_gothic/rpc/Watch", strings.NewReader(`{"args":["live"]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content type = %q", ct)
	}
	body := w.Body.String()
	for _, want := range []string{
		": connected\n\n",
		`data: "live 1"` + "\n\n",
		`data: "live 2"` + "\n\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("stream body missing %q\n\n%s", want, body)
		}
	}
}

func TestRPCStreamCancellation(t *testing.T) {
	stream := Procedure{
		Name:   "Watch",
		Stream: true,
		Run: func(ctx context.Context, args any) (any, error) {
			return (<-chan string)(make(chan string)), nil
		},
	}
	h := RPC([]Procedure{stream})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "https://example.com/_gothic/rpc/Watch", strings.NewReader(`{"args":[]}`)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		h.ServeHTTP(w, req)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stream handler did not stop after request cancellation")
	}
}
