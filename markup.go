package gothic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ClientConfig carries the values the client runtime reads from the page.
// A host that owns the HTML shell sets it on the request context so the
// runtime knows where framework URLs resolve and how to send the CSRF token.
type ClientConfig struct {
	// BasePath is the URL prefix the app is mounted under. It defaults to
	// BasePath from the context.
	BasePath string
	// CSRFToken is sent with procedure calls when set.
	CSRFToken string
	// CSRFHeader is the request header that carries the token. It defaults to
	// DefaultCSRFHeader.
	CSRFHeader string
}

type clientConfigKey struct{}

// WithClientConfig returns a context that carries the client runtime config.
// Render reads it from the request context.
func WithClientConfig(ctx context.Context, cfg ClientConfig) context.Context {
	return context.WithValue(ctx, clientConfigKey{}, cfg)
}

func clientConfigFor(r *http.Request) ClientConfig {
	var cfg ClientConfig
	if r != nil {
		cfg, _ = r.Context().Value(clientConfigKey{}).(ClientConfig)
		if cfg.BasePath == "" {
			cfg.BasePath = BasePath(r.Context())
		}
	}
	if cfg.CSRFHeader == "" {
		cfg.CSRFHeader = DefaultCSRFHeader
	}
	return cfg
}

// Render writes the app's markup fragment: the client config, the app view
// with its state script, and the generated module script. It writes no HTML
// shell, so a host that owns html, head, and body can render the app inside
// its own layout.
func (a *App) Render(w io.Writer, r *http.Request) error {
	model, view, err := a.view(r)
	if err != nil {
		return err
	}
	var head strings.Builder
	writeClientConfig(&head, clientConfigFor(r))
	head.WriteString(ImportMap())
	if _, err := io.WriteString(w, head.String()); err != nil {
		return err
	}
	if view != nil {
		ctx := WithAppRenderInfo(requestContext(r), AppRenderInfo{Model: model, ModuleURL: AppModule()})
		if err := view.Render(ctx, w); err != nil {
			return err
		}
	}
	if DevMode() {
		var dev strings.Builder
		writeDevScripts(&dev, r)
		if _, err := io.WriteString(w, dev.String()); err != nil {
			return err
		}
	}
	return nil
}

// RenderDocument writes a full HTML document around the app using doc. Use
// Render when the host owns the shell.
func (a *App) RenderDocument(w io.Writer, r *http.Request, doc Document) error {
	return writeDocument(w, r, doc, func(ctx context.Context, out io.Writer) error {
		return a.Render(out, r)
	})
}

// requestContext returns the context a view renders with, carrying the
// request so Load functions can read it.
func requestContext(r *http.Request) context.Context {
	if r == nil {
		return context.Background()
	}
	return WithRequest(r.Context(), r)
}

func writeClientConfig(b *strings.Builder, cfg ClientConfig) {
	payload := map[string]string{}
	if cfg.BasePath != "" {
		payload["base"] = cfg.BasePath
	}
	if cfg.CSRFToken != "" {
		payload["csrf"] = cfg.CSRFToken
		if cfg.CSRFHeader != DefaultCSRFHeader {
			payload["csrfHeader"] = cfg.CSRFHeader
		}
	}
	if len(payload) == 0 {
		return
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(b, "<script>window.__gothic=Object.assign(window.__gothic||{},%s)</script>\n", data)
}
