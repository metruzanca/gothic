package gothic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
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
