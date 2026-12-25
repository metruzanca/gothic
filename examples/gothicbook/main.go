//go:generate go tool gothic generate .

package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/metruzanca/gothic"
)

//go:embed style.css
var pageCSS []byte

//go:embed assets/gothic-mark.svg
var pageMark []byte

//go:embed assets/gothic-wordmark.svg
var pageWordmark []byte

//go:embed assets/og.png
var pageOG []byte

const defaultBaseURL = "https://ui.gothic.run"

// Asset URLs carry a content hash so a deploy is never served a stale
// stylesheet or social card from the Railway edge cache.
var (
	styleHref    = assetHref("/style.css", pageCSS)
	ogImageHref  = assetHref("/og.png", pageOG)
	wordmarkHref = assetHref("/gothic-wordmark.svg", pageWordmark)
)

func assetHref(path string, data []byte) string {
	sum := sha256.Sum256(data)
	return path + "?v=" + hex.EncodeToString(sum[:6])
}

// themeScript flips the color theme for the current page load. The choice is
// deliberately not stored, so a reload returns to the system setting.
const themeScript = `<script>
(() => {
	const root = document.documentElement;
	const media = window.matchMedia('(prefers-color-scheme: dark)');
	document.addEventListener('click', (event) => {
		if (!(event.target instanceof Element)) return;
		const button = event.target.closest('[data-theme-toggle]');
		if (!button) return;
		const current = root.dataset.theme || (media.matches ? 'dark' : 'light');
		root.dataset.theme = current === 'dark' ? 'light' : 'dark';
	});
})();
</script>`

func main() {
	out := flag.String("out", "out", "output directory for the static site")
	base := flag.String("base", defaultBaseURL, "public base URL for absolute metadata")
	flag.Parse()
	if err := buildSite(*out, *base); err != nil {
		log.Fatal(err)
	}
}

func buildSite(outDir, baseURL string) error {
	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for path, data := range map[string][]byte{
		"/style.css":           pageCSS,
		"/gothic-mark.svg":     pageMark,
		"/gothic-wordmark.svg": pageWordmark,
		"/og.png":              pageOG,
	} {
		if err := writeStaticFile(outDir, path, data); err != nil {
			return err
		}
	}
	for _, path := range []string{
		gothic.RuntimePath,
		gothic.ModuleURL("/_gothic/modules/app_gothic.js"),
		gothic.ModuleURL("/_gothic/modules/ui_gothic.js"),
	} {
		data, err := registeredAsset(path)
		if err != nil {
			return err
		}
		if err := writeStaticFile(outDir, path, data); err != nil {
			return err
		}
	}

	doc := gothic.Document{
		Title:       "Gothicbook",
		SiteName:    "Gothic",
		Description: "A tiny design system demo for the installable gothic UI kit.",
		Image:       ogImageHref,
		Icons:       []gothic.Icon{{Href: "/gothic-mark.svg", Type: "image/svg+xml"}},
		Styles:      []string{styleHref},
		ExtraHead:   themeScript,
	}
	app := gothic.NewAppFunc(func(r *http.Request) Model {
		return NewModelAt(r.URL.Path)
	})
	routes := []string{"/"}
	for _, page := range pages() {
		routes = append(routes, page.Path)
	}
	for _, route := range routes {
		html, err := renderRoute(app, doc, baseURL, route)
		if err != nil {
			return fmt.Errorf("render %s: %w", route, err)
		}
		if err := writeStaticFile(outDir, pageFile(route), html); err != nil {
			return err
		}
		if route != "/" {
			if err := writeStaticFile(outDir, strings.TrimPrefix(route, "/")+"/index.html", html); err != nil {
				return err
			}
		}
	}
	notFound, err := renderRoute(app, doc, baseURL, "/does-not-exist")
	if err != nil {
		return fmt.Errorf("render 404: %w", err)
	}
	return writeStaticFile(outDir, "404.html", notFound)
}

func pageFile(route string) string {
	if route == "/" {
		return "index.html"
	}
	return strings.TrimPrefix(route, "/") + ".html"
}

func renderRoute(app *gothic.App, doc gothic.Document, baseURL, route string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(baseURL, "/")+route, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Forwarded-Proto", req.URL.Scheme)
	var b bytes.Buffer
	if err := app.RenderDocument(&b, req, doc); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func writeStaticFile(outDir, urlPath string, data []byte) error {
	rel := strings.TrimPrefix(urlPath, "/")
	if rel == "" {
		return fmt.Errorf("empty output path")
	}
	target := filepath.Join(outDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

type assetResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *assetResponse) Header() http.Header {
	if r.header == nil {
		r.header = make(http.Header)
	}
	return r.header
}

func (r *assetResponse) WriteHeader(status int) {
	r.status = status
}

func (r *assetResponse) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(p)
}

func registeredAsset(urlPath string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, urlPath, nil)
	if err != nil {
		return nil, err
	}
	rec := &assetResponse{}
	gothic.Assets().ServeHTTP(rec, req)
	if rec.status != http.StatusOK {
		return nil, fmt.Errorf("get asset %s: status %d", urlPath, rec.status)
	}
	data, err := io.ReadAll(&rec.body)
	if err != nil {
		return nil, err
	}
	return data, nil
}
