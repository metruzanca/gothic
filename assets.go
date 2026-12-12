package gothic

import (
	"net/http"
	"strings"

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
			serveJS(w, runtimeclient.RuntimeJS)
		case DevMode() && path == DevClientPath:
			serveJS(w, devclient.DevJS)
		case DevMode() && path == DevStatusPath:
			serveDevStatus(w)
		case strings.HasPrefix(path, ModulesPrefix):
			data, ok := lookupModule(path)
			if !ok {
				http.NotFound(w, r)
				return
			}
			serveJS(w, data)
		default:
			http.NotFound(w, r)
		}
	})
}

// serveJS writes a JavaScript module response.
func serveJS(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}
