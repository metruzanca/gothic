package gothic

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssetsServesRegisteredAssets(t *testing.T) {
	logical := "/_gothic/assets/test_styles.css"
	RegisterAsset(logical, "text/css; charset=utf-8", []byte("body{margin:0}"))

	hashed := AssetURL(logical)
	if hashed == logical || !strings.Contains(hashed, "test_styles.") || !strings.HasSuffix(hashed, ".css") {
		t.Fatalf("asset URL = %q, want a hashed CSS URL", hashed)
	}

	r := httptest.NewRequest(http.MethodGet, "https://example.com/base"+hashed, nil)
	w := httptest.NewRecorder()
	Assets().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("asset status = %d, want 200", w.Code)
	}
	if got := w.Body.String(); got != "body{margin:0}" {
		t.Fatalf("asset body = %q", got)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Fatalf("asset content type = %q", ct)
	}
	if cc := w.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("asset cache-control = %q, want immutable", cc)
	}
}

func TestAssetURLUnregisteredReturnsLogicalPath(t *testing.T) {
	logical := "/_gothic/assets/missing.css"
	if got := AssetURL(logical); got != logical {
		t.Fatalf("AssetURL = %q, want %q", got, logical)
	}
}

func TestRegisterAssetDefaultsContentType(t *testing.T) {
	logical := "/_gothic/assets/test_blob.bin"
	RegisterAsset(logical, "", []byte("blob"))

	r := httptest.NewRequest(http.MethodGet, "https://example.com"+AssetURL(logical), nil)
	w := httptest.NewRecorder()
	Assets().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("asset status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Fatalf("asset content type = %q", ct)
	}
}
