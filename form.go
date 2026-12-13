package gothic

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// FormArgs converts a url-encoded form body into the JSON argument envelope
// the procedure contract expects. Fields whose names start with "_" are
// reserved for tokens and redirects and are not part of the argument object.
func FormArgs(body []byte) ([]byte, error) {
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, BadRequest("gothic: decode form: " + err.Error())
	}
	args := map[string]any{}
	for key, list := range values {
		if strings.HasPrefix(key, "_") || len(list) == 0 {
			continue
		}
		args[key] = list[0]
	}
	return json.Marshal(map[string]any{"args": []any{args}})
}

// FormRedirect returns where a successful form procedure call should go: the
// _redirect field when it is a local path, else the same-origin Referer, else
// "/".
func FormRedirect(r *http.Request, body []byte) string {
	if values, err := url.ParseQuery(string(body)); err == nil {
		if target := values.Get("_redirect"); strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//") {
			return target
		}
	}
	if r != nil {
		if ref := r.Referer(); ref != "" {
			if u, err := url.Parse(ref); err == nil && (u.Host == "" || strings.EqualFold(u.Host, r.Host)) {
				if u.Path != "" {
					return u.RequestURI()
				}
			}
		}
	}
	return "/"
}
