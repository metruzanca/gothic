package gothic

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Development paths. They are only served when GOTHIC_DEV is set.
const (
	DevClientPath = frameworkPrefix + "/dev/client.js"
	DevStatusPath = frameworkPrefix + "/dev/status"
)

// DevMode reports whether the process was started by "gothic dev".
func DevMode() bool {
	return os.Getenv("GOTHIC_DEV") == "1"
}

type devStatus struct {
	Build string   `json:"build"`
	Error string   `json:"error,omitempty"`
	At    string   `json:"at,omitempty"`
	Files []string `json:"files,omitempty"`
}

// serveDevStatus returns the last build result written by the dev supervisor.
func serveDevStatus(w http.ResponseWriter) {
	status := devStatus{Build: os.Getenv("GOTHIC_DEV_BUILD")}
	if path := os.Getenv("GOTHIC_DEV_STATUS"); path != "" {
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, &status)
		}
	}
	if status.Build == "" {
		status.Build = os.Getenv("GOTHIC_DEV_BUILD")
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(status)
}

// writeDevReady announces a listening address to the dev supervisor.
func writeDevReady(addr string) {
	path := os.Getenv("GOTHIC_DEV_READY_FILE")
	if path == "" {
		return
	}
	data, err := json.Marshal(map[string]string{"addr": addr})
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o644)
}

// writeDevScripts appends the dev flag and the dev client to the document.
func writeDevScripts(b *strings.Builder, r *http.Request) {
	fmt.Fprintf(b, "<script>window.__gothicDev=Object.assign(window.__gothicDev||{},{build:%q})</script>\n", os.Getenv("GOTHIC_DEV_BUILD"))
	src := DevClientPath
	if r != nil {
		if base := BasePath(r.Context()); base != "" {
			src = strings.TrimSuffix(base, "/") + src
		}
	}
	fmt.Fprintf(b, "<script type=\"module\" src=%q></script>\n", src)
}

// devNoStore keeps dev responses from being cached across rebuilds.
func devNoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
