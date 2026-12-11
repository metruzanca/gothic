package gothic

import (
	"net/http"
	"strings"

	devclient "github.com/metruzanca/gothic/client/dev"
	runtimeclient "github.com/metruzanca/gothic/client/runtime"
)

// FrameworkPrefix is the URL prefix for the client runtime, generated modules,
// and procedure calls. The generated client resolves them from this prefix, so
// a host must serve Assets where it applies.
const FrameworkPrefix = frameworkPrefix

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
