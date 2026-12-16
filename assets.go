package gothic

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	devclient "github.com/metruzanca/gothic/client/dev"
	runtimeclient "github.com/metruzanca/gothic/client/runtime"
)

// Framework paths. The generated client resolves them relative to the
// runtime, so a host must serve Assets at this prefix.
const (
	frameworkPrefix = "/_gothic"

	// FrameworkPrefix is the URL prefix for the client runtime, generated
	// modules, and procedure calls.
	FrameworkPrefix = frameworkPrefix

	// RuntimePath is where the client runtime is served.
	RuntimePath = frameworkPrefix + "/runtime.js"

	// ModulesPrefix is where generated modules are served.
	ModulesPrefix = frameworkPrefix + "/modules/"

	// AssetsPrefix is where static assets registered with RegisterAsset are
	// served.
	AssetsPrefix = frameworkPrefix + "/assets/"
)

// Assets returns a handler that serves the client runtime, the generated
// modules, and the development client. Mount it at the framework prefix under
// the app's base path, for example at /_gothic/.
//
// The handler accepts the path with or without the /_gothic prefix, so hosts
// may mount it on a prefix-stripping router or pass the request through
// unchanged.
func Assets() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		path := r.URL.Path
		if i := strings.LastIndex(path, frameworkPrefix+"/"); i >= 0 {
			path = path[i:]
		}
		switch {
		case path == RuntimePath:
			serveRuntime(w, r, runtimeclient.RuntimeJS)
		case DevMode() && path == DevClientPath:
			serveJS(w, devclient.DevJS)
		case DevMode() && path == DevStatusPath:
			serveDevStatus(w)
		case strings.HasPrefix(path, ModulesPrefix) || strings.HasPrefix(path, AssetsPrefix):
			asset, ok := lookupAsset(path)
			if !ok {
				http.NotFound(w, r)
				return
			}
			serveImmutable(w, asset)
		default:
			http.NotFound(w, r)
		}
	})
}

// serveJS writes an uncached JavaScript response for development.
func serveJS(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// serveImmutable writes a content-hashed asset that never changes under its
// URL.
func serveImmutable(w http.ResponseWriter, asset registeredAsset) {
	w.Header().Set("Content-Type", asset.contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(asset.data)
}

// serveRuntime writes the stable runtime URL with an ETag so browsers
// revalidate it instead of caching it forever.
func serveRuntime(w http.ResponseWriter, r *http.Request, data []byte) {
	sum := sha256.Sum256(data)
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:8])+`"`)
	http.ServeContent(w, r, "runtime.js", time.Time{}, bytes.NewReader(data))
}
