package gothic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type markupModel struct {
	Text string
}

func (m markupModel) Init() Cmd { return nil }

func (m markupModel) Update(Msg) (Model, Cmd) { return m, nil }

func (m markupModel) View() Component {
	return ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div data-gothic-root="app">`+m.Text+`</div>`)
		return err
	})
}

func TestRenderWritesMarkupOnly(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	var b strings.Builder
	if err := NewApp(markupModel{Text: "hello"}).Render(&b, r); err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := b.String()
	if !strings.Contains(out, `<div data-gothic-root="app">hello</div>`) {
		t.Errorf("markup missing app view\n\n%s", out)
	}
	for _, unwanted := range []string{"<!doctype", "<html", "<head", "<body"} {
		if strings.Contains(strings.ToLower(out), unwanted) {
			t.Errorf("markup should not include %q\n\n%s", unwanted, out)
		}
	}
}

func TestRenderClientConfig(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	ctx := WithClientConfig(r.Context(), ClientConfig{
		BasePath:   "/admin",
		CSRFToken:  "token-1",
		CSRFHeader: "X-CSRF-TOKEN",
	})
	r = r.WithContext(ctx)
	var b strings.Builder
	if err := NewApp(markupModel{}).Render(&b, r); err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		`window.__gothic=Object.assign(window.__gothic||{},`,
		`"base":"/admin"`,
		`"csrf":"token-1"`,
		`"csrfHeader":"X-CSRF-TOKEN"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("config missing %q\n\n%s", want, out)
		}
	}
	if strings.Index(out, "window.__gothic") > strings.Index(out, "data-gothic-root") {
		t.Errorf("config script should come before the app markup\n\n%s", out)
	}
}

func TestRenderDocumentIncludesShellAndMarkup(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	ctx := WithClientConfig(r.Context(), ClientConfig{CSRFToken: "abc"})
	r = r.WithContext(ctx)
	var b strings.Builder
	if err := NewApp(markupModel{Text: "hi"}).RenderDocument(&b, r, Document{Title: "Laravel"}); err != nil {
		t.Fatalf("RenderDocument: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		"<!doctype html>",
		"<title>Laravel</title>",
		`<div data-gothic-root="app">hi</div>`,
		`"csrf":"abc"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("document missing %q\n\n%s", want, out)
		}
	}
	if strings.Count(out, "Object.assign(window.__gothic") != 1 {
		t.Errorf("config script written more than once\n\n%s", out)
	}
}

func TestRenderRequestScopedModel(t *testing.T) {
	app := NewAppFunc(func(r *http.Request) markupModel {
		return markupModel{Text: r.URL.Path}
	})
	r := httptest.NewRequest(http.MethodGet, "https://example.com/deep", nil)
	var b strings.Builder
	if err := app.Render(&b, r); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(b.String(), `<div data-gothic-root="app">/deep</div>`) {
		t.Errorf("request-scoped model not rendered\n\n%s", b.String())
	}
}

func TestAssetsServesRuntimeAndModules(t *testing.T) {
	RegisterModule("/_gothic/modules/test_assets.js", []byte("export const x = 1;"))
	r := httptest.NewRequest(http.MethodGet, "https://example.com/_gothic/runtime.js", nil)
	w := httptest.NewRecorder()
	Assets().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("runtime status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("runtime content type = %q", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("runtime cache-control = %q, want no-cache", cc)
	}
	etag := w.Header().Get("ETag")
	if etag == "" {
		t.Fatal("runtime has no ETag")
	}

	r = httptest.NewRequest(http.MethodGet, "https://example.com/_gothic/runtime.js", nil)
	r.Header.Set("If-None-Match", etag)
	w = httptest.NewRecorder()
	Assets().ServeHTTP(w, r)
	if w.Code != http.StatusNotModified {
		t.Fatalf("runtime conditional status = %d, want 304", w.Code)
	}

	logical := "/_gothic/modules/test_assets.js"
	hashed := ModuleURL(logical)
	if hashed == logical || !strings.Contains(hashed, "test_assets.") {
		t.Fatalf("module URL = %q, want a hashed URL", hashed)
	}
	r = httptest.NewRequest(http.MethodGet, "https://example.com/base"+hashed, nil)
	w = httptest.NewRecorder()
	Assets().ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "export const x") {
		t.Fatalf("module status = %d body = %q", w.Code, w.Body.String())
	}
	if cc := w.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("module cache-control = %q, want immutable", cc)
	}
}

func TestImportMapUsesHashedModuleURLs(t *testing.T) {
	logical := "/_gothic/modules/test_import_map.js"
	RegisterModule(logical, []byte("export const y = 2;"))
	hashed := ModuleURL(logical)
	if hashed == logical {
		t.Fatal("module was not hashed")
	}
	r := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	var b strings.Builder
	if err := NewApp(markupModel{}).Render(&b, r); err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, want := range []string{`<script type="importmap">`, `"` + logical + `"`, `"` + hashed + `"`} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("import map missing %q\n\n%s", want, b.String())
		}
	}
}

func TestAssetsUnknownPathAndMethod(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "https://example.com/_gothic/nope", nil)
	w := httptest.NewRecorder()
	Assets().ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unknown path status = %d, want 404", w.Code)
	}

	r = httptest.NewRequest(http.MethodPost, "https://example.com/_gothic/runtime.js", nil)
	w = httptest.NewRecorder()
	Assets().ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want 405", w.Code)
	}
}

type stateModel struct {
	Visible string
	Hidden  string
}

func (m stateModel) GothicState() any {
	return struct{ Visible string }{Visible: m.Visible}
}

func TestStateOfUsesGothicState(t *testing.T) {
	data, err := json.Marshal(StateOf(stateModel{Visible: "shown", Hidden: "server-only"}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "shown") {
		t.Errorf("state missing Visible: %s", data)
	}
	if strings.Contains(string(data), "server-only") {
		t.Errorf("state leaks Hidden: %s", data)
	}
}
