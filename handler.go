package gothic

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
)

// RPCOption configures the standalone procedure handler.
type RPCOption func(*rpcHandler)

// WithRPCBodyLimit sets the maximum procedure request body. A value at or
// below zero keeps DefaultMaxBodyBytes.
func WithRPCBodyLimit(n int64) RPCOption {
	return func(h *rpcHandler) {
		if n > 0 {
			h.maxBodyBytes = n
		}
	}
}

// RPC returns a handler that serves procedure calls at /_gothic/rpc/<name>.
//
// It performs the checks a standalone host needs: POST only, JSON content,
// same-origin, and a body limit. Hosts that own sessions or CSRF should mount
// procedures through their own registrar instead.
func RPC(procedures []Procedure, opts ...RPCOption) http.Handler {
	h := &rpcHandler{
		procedures:   map[string]Procedure{},
		maxBodyBytes: DefaultMaxBodyBytes,
	}
	for _, procedure := range procedures {
		h.procedures[procedure.Name] = procedure
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

type rpcHandler struct {
	procedures   map[string]Procedure
	maxBodyBytes int64
}

func (h *rpcHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeProcedureError(w, Errorf(http.StatusMethodNotAllowed, "method_not_allowed", "procedure calls require POST"))
		return
	}
	isForm := IsFormContentType(r.Header.Get("Content-Type"))
	if !IsJSONContentType(r.Header.Get("Content-Type")) && !isForm {
		writeProcedureError(w, Errorf(http.StatusUnsupportedMediaType, "unsupported_media_type", "expected application/json or a form"))
		return
	}
	if !sameOrigin(r) {
		writeProcedureError(w, Forbidden("cross-origin procedure calls are not allowed"))
		return
	}
	name := strings.TrimPrefix(r.URL.Path, FrameworkPrefix+"/rpc/")
	if name == "" || strings.Contains(name, "/") {
		writeProcedureError(w, NotFound("unknown procedure"))
		return
	}
	procedure, ok := h.procedures[name]
	if !ok {
		writeProcedureError(w, NotFound("unknown procedure"))
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.maxBodyBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeProcedureError(w, Errorf(http.StatusRequestEntityTooLarge, "body_too_large", "request body exceeds %d bytes", h.maxBodyBytes))
			return
		}
		writeProcedureError(w, BadRequest(err.Error()))
		return
	}
	argBody := body
	if isForm {
		argBody, err = FormArgs(body)
		if err != nil {
			writeProcedureFailure(w, err, true)
			return
		}
	}
	var args any
	if procedure.Bind != nil {
		args, err = procedure.Bind(argBody)
		if err != nil {
			writeProcedureFailure(w, err, isForm)
			return
		}
	}
	if procedure.Stream {
		if isForm {
			writeProcedureError(w, Errorf(http.StatusUnsupportedMediaType, "unsupported_media_type", "streaming procedures require JSON"))
			return
		}
		serveProcedureStream(w, r, procedure, args)
		return
	}
	result, err := procedure.Run(WithRequest(r.Context(), r), args)
	if err != nil {
		writeProcedureFailure(w, err, isForm)
		return
	}
	if isForm {
		http.Redirect(w, r, FormRedirect(r, body), http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": result})
}

func serveProcedureStream(w http.ResponseWriter, r *http.Request, procedure Procedure, args any) {
	result, err := procedure.Run(WithRequest(r.Context(), r), args)
	if err != nil {
		writeProcedureError(w, err)
		return
	}
	value := reflect.ValueOf(result)
	if !value.IsValid() || value.Kind() != reflect.Chan || value.Type().ChanDir() == reflect.SendDir {
		writeProcedureError(w, Internal("streaming procedure did not return a receive channel", nil))
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeProcedureError(w, Internal("streaming is not supported by this response writer", nil))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, ": connected\n\n")
	flusher.Flush()

	cases := []reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(r.Context().Done())},
		{Dir: reflect.SelectRecv, Chan: value},
	}
	for {
		chosen, recv, ok := reflect.Select(cases)
		if chosen == 0 || !ok {
			return
		}
		data, err := json.Marshal(recv.Interface())
		if err != nil {
			return
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return
		}
		flusher.Flush()
	}
}

// PageHandler renders app for GET requests with doc. Hosts that own the shell
// call App.Render instead.
func PageHandler(app *App, doc Document) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		var page bytes.Buffer
		if err := app.RenderDocument(&page, r, doc); err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page.Bytes())
	})
}

// Handler composes the app page, assets, and procedures on a stdlib mux. The
// app answers every GET path, assets live under /_gothic/, and procedures
// answer POST /_gothic/rpc/<name>.
func Handler(app *App, procedures []Procedure, doc Document) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET "+FrameworkPrefix+"/{path...}", Assets())
	mux.Handle("POST "+FrameworkPrefix+"/rpc/{name}", RPC(procedures))
	mux.Handle("GET /{path...}", PageHandler(app, doc))
	return mux
}

func writeProcedureFailure(w http.ResponseWriter, err error, form bool) {
	if !form {
		writeProcedureError(w, err)
		return
	}
	status := http.StatusInternalServerError
	message := "internal server error"
	var ge *Error
	if errors.As(err, &ge) {
		if ge.Status != 0 {
			status = ge.Status
		}
		if ge.Message != "" {
			message = ge.Message
		}
	}
	http.Error(w, message, status)
}

func writeProcedureError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal"
	message := "internal server error"
	var fields map[string]string
	var ge *Error
	if errors.As(err, &ge) {
		if ge.Status != 0 {
			status = ge.Status
		}
		if ge.Code != "" {
			code = ge.Code
		}
		if ge.Message != "" {
			message = ge.Message
		}
		fields = ge.Fields
	}
	detail := map[string]any{"code": code, "message": message}
	if len(fields) > 0 {
		detail["fields"] = fields
	}
	writeJSON(w, status, map[string]any{"error": detail})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func sameOrigin(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
	default:
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}
