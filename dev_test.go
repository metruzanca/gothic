package gothic

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteDocumentInjectsDevClient(t *testing.T) {
	t.Setenv("GOTHIC_DEV", "1")
	t.Setenv("GOTHIC_DEV_BUILD", "build-1")

	var out strings.Builder
	body := ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div data-gothic-root="app">hello</div>`)
		return err
	})
	if err := WriteDocument(&out, httptest.NewRequest("GET", "/", nil), DefaultDocument(), body); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<script>window.__gothicDev=Object.assign(window.__gothicDev||{},{build:"build-1"})</script>`,
		`<script type="module" src="/_gothic/dev/client.js"></script>`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("document missing %q:\n%s", want, html)
		}
	}
	if strings.Index(html, "hello") > strings.Index(html, "window.__gothicDev") {
		t.Fatalf("dev script appears before body content:\n%s", html)
	}
}

func TestWriteDocumentSkipsDevClientWhenOff(t *testing.T) {
	t.Setenv("GOTHIC_DEV", "")

	var out strings.Builder
	if err := WriteDocument(&out, httptest.NewRequest("GET", "/", nil), DefaultDocument(), nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "__gothicDev") {
		t.Fatalf("document should not include the dev client:\n%s", out.String())
	}
}

func TestServeDevStatusReadsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "status.json")
	if err := os.WriteFile(path, []byte(`{"build":"file-build","error":"boom"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOTHIC_DEV_BUILD", "env-build")
	t.Setenv("GOTHIC_DEV_STATUS", path)

	rec := httptest.NewRecorder()
	serveDevStatus(rec)
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("cache-control = %q, want no-store", got)
	}
	var status devStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Build != "file-build" || status.Error != "boom" {
		t.Fatalf("status = %+v", status)
	}
}

func TestServeDevStatusFallsBackToEnv(t *testing.T) {
	t.Setenv("GOTHIC_DEV_BUILD", "env-build")
	t.Setenv("GOTHIC_DEV_STATUS", filepath.Join(t.TempDir(), "missing.json"))

	rec := httptest.NewRecorder()
	serveDevStatus(rec)
	var status devStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Build != "env-build" {
		t.Fatalf("build = %q, want env-build", status.Build)
	}
}

func TestWriteDevReady(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ready.json")
	t.Setenv("GOTHIC_DEV_READY_FILE", path)
	writeDevReady("127.0.0.1:8080")

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var ready map[string]string
	if err := json.Unmarshal(data, &ready); err != nil {
		t.Fatal(err)
	}
	if ready["addr"] != "127.0.0.1:8080" {
		t.Fatalf("addr = %q", ready["addr"])
	}
}

func TestDevRoutesRequireDevMode(t *testing.T) {
	t.Setenv("GOTHIC_DEV", "")
	s := NewServer()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", DevClientPath, nil))
	if rec.Code != 404 {
		t.Fatalf("dev client status = %d, want 404", rec.Code)
	}

	t.Setenv("GOTHIC_DEV", "1")
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", DevClientPath, nil))
	if rec.Code != 200 {
		t.Fatalf("dev client status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "STATUS_URL") {
		t.Fatalf("dev client body = %q", rec.Body.String())
	}
}
