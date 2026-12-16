//go:generate go tool gothic generate .

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kaugesaar/lucide-go"
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/site/taste"
)

//go:embed style.css
var baseCSS []byte

//go:embed taste/style.css
var tasteCSS []byte

//go:embed assets/gothic-wordmark.svg
var wordmarkSVG []byte

//go:embed assets/gothic-mark.svg
var markSVG []byte

//go:embed assets/og.png
var ogPNG []byte

// Asset URLs carry a content hash so a deploy is never served a stale
// stylesheet or social card from the Railway edge cache.
var (
	styleCSS       = append(append([]byte{}, chromaCSS()...), baseCSS...)
	styleHref      = assetHref("/style.css", styleCSS)
	tasteStyleHref = assetHref("/taste.css", tasteCSS)
	wordmarkHref   = assetHref("/gothic-wordmark.svg", wordmarkSVG)
	ogImageHref    = assetHref("/og.png", ogPNG)
)

func assetHref(path string, data []byte) string {
	sum := sha256.Sum256(data)
	return path + "?v=" + hex.EncodeToString(sum[:6])
}

// headScript boots the stored theme before first paint and delegates the few
// pieces of client behavior the docs need: theme toggle, copy buttons, and the
// mobile navigation drawer.
const headScript = `<script>
(() => {
	const root = document.documentElement;
	try {
		const saved = localStorage.getItem('gothic-theme');
		if (saved === 'light' || saved === 'dark') root.dataset.theme = saved;
	} catch (error) {}

	const media = window.matchMedia('(prefers-color-scheme: dark)');
	const setTheme = (value) => {
		root.dataset.theme = value;
		try { localStorage.setItem('gothic-theme', value); } catch (error) {}
		document.querySelectorAll('iframe').forEach((frame) => {
			try { frame.contentDocument.documentElement.dataset.theme = value; } catch (error) {}
		});
	};

	document.addEventListener('click', (event) => {
		if (!(event.target instanceof Element)) return;

		const themeButton = event.target.closest('[data-theme-toggle]');
		if (themeButton) {
			const current = root.dataset.theme || (media.matches ? 'dark' : 'light');
			setTheme(current === 'dark' ? 'light' : 'dark');
			return;
		}

		const copyButton = event.target.closest('[data-copy]');
		if (copyButton) {
			const block = copyButton.closest('.code');
			const code = block && block.querySelector('pre code');
			if (!code) return;
			const done = () => {
				copyButton.textContent = 'Copied';
				setTimeout(() => { copyButton.textContent = 'Copy'; }, 1500);
			};
			if (navigator.clipboard) {
				navigator.clipboard.writeText(code.textContent).then(done, () => {});
			}
			return;
		}

		const navButton = event.target.closest('[data-nav-toggle]');
		if (navButton) {
			const open = document.body.classList.toggle('nav-open');
			navButton.setAttribute('aria-expanded', open ? 'true' : 'false');
			return;
		}

		if (event.target.closest('.sidebar a')) {
			document.body.classList.remove('nav-open');
			const toggle = document.querySelector('[data-nav-toggle]');
			if (toggle) toggle.setAttribute('aria-expanded', 'false');
		}
	});

	document.addEventListener('keydown', (event) => {
		if (event.key !== 'Escape') return;
		document.body.classList.remove('nav-open');
		const toggle = document.querySelector('[data-nav-toggle]');
		if (toggle) toggle.setAttribute('aria-expanded', 'false');
	});

	const onReady = (fn) => {
		if (document.readyState === 'loading') {
			document.addEventListener('DOMContentLoaded', fn, { once: true });
		} else {
			fn();
		}
	};

	onReady(() => {
		const syncFrameTheme = (frame) => {
			try {
				const current = root.dataset.theme || (media.matches ? 'dark' : 'light');
				frame.contentDocument.documentElement.dataset.theme = current;
			} catch (error) {}
		};
		document.querySelectorAll('iframe').forEach((frame) => {
			frame.addEventListener('load', () => syncFrameTheme(frame));
			syncFrameTheme(frame);
		});

		const tocLinks = Array.from(document.querySelectorAll('.toc a[href^="#"]')).map((link) => {
			let id = link.getAttribute('href').slice(1);
			try { id = decodeURIComponent(id); } catch (error) {}
			return { link, heading: document.getElementById(id) };
		}).filter((item) => item.heading);

		if (!tocLinks.length) return;

		let scheduled = 0;
		const syncToc = () => {
			scheduled = 0;
			const atBottom = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2;
			let current = tocLinks[0];
			if (atBottom) {
				current = tocLinks[tocLinks.length - 1];
			} else {
				for (const item of tocLinks) {
					if (item.heading.getBoundingClientRect().top <= 112) current = item;
				}
			}
			for (const item of tocLinks) {
				const active = item === current;
				item.link.classList.toggle('active', active);
				if (active) {
					item.link.setAttribute('aria-current', 'location');
				} else {
					item.link.removeAttribute('aria-current');
				}
			}
		};
		const scheduleToc = () => {
			if (!scheduled) scheduled = requestAnimationFrame(syncToc);
		};
		window.addEventListener('scroll', scheduleToc, { passive: true });
		window.addEventListener('resize', scheduleToc);
		window.addEventListener('hashchange', scheduleToc);
		window.addEventListener('load', scheduleToc);
		syncToc();
	});
})();
</script>`

func main() {
	site, err := loadSite(docsDir(), sources)
	if err != nil {
		log.Fatalf("load docs: %v\n\nRun `make docs` or set DOCS_DIR to a gothic checkout ending in README.md and docs/.", err)
	}

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Printf("gothic docs %s listening on %s (markdown from %s)", site.Ref, addr, docsDir())
	srv := &http.Server{
		Addr:              addr,
		Handler:           newMux(site),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

// newMux wires the site on a stdlib mux. gothic is the UI layer; the server is
// plain net/http, the same way any host mounts the gothic parts.
func newMux(site *Site) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	})
	mux.HandleFunc("GET /style.css", assetHandler("text/css; charset=utf-8", styleCSS))
	mux.HandleFunc("GET /taste.css", assetHandler("text/css; charset=utf-8", tasteCSS))
	mux.HandleFunc("GET /gothic-wordmark.svg", assetHandler("image/svg+xml", wordmarkSVG))
	mux.HandleFunc("GET /gothic-mark.svg", assetHandler("image/svg+xml", markSVG))
	mux.HandleFunc("GET /og.png", assetHandler("image/png", ogPNG))
	mux.Handle("GET /_gothic/{path...}", gothic.Assets())
	mux.HandleFunc("GET /taste", tasteHandler())
	mux.HandleFunc("GET /{path...}", pageHandler(site))
	return mux
}

func assetHandler(contentType string, data []byte) http.HandlerFunc {
	sum := sha256.Sum256(data)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}
}

func docsDir() string {
	if dir := os.Getenv("DOCS_DIR"); dir != "" {
		return dir
	}
	return ".."
}

func pageHandler(site *Site) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		model, found := site.ModelAt(r.URL.Path)
		header := w.Header()
		header.Set("Content-Type", "text/html; charset=utf-8")
		header.Set("Cache-Control", "no-cache")
		if !found {
			w.WriteHeader(http.StatusNotFound)
		}
		doc := gothic.Document{
			Title:       model.DocTitle,
			Description: model.Description,
			SiteName:    "Gothic",
			Image:       ogImageHref,
			Icons:       []gothic.Icon{{Href: "/gothic-mark.svg", Type: "image/svg+xml"}},
			Styles:      []string{styleHref},
			ExtraHead:   headScript,
		}
		if err := gothic.WriteDocument(w, r, doc, staticHTML(model.View(), site.CodeFor(r.URL.Path))); err != nil {
			log.Printf("render %s: %v", r.URL.Path, err)
		}
	}
}

// menuIcon is the lucide menu glyph used by the mobile navigation trigger.
var menuIcon = string(lucide.Menu(lucide.Options{Size: 20, Color: "currentColor", Class: "nav-icon"}))

var (
	stateScript     = regexp.MustCompile(`(?s)<script type="application/json" data-gothic-state="[^"]*">.*?</script>`)
	moduleScript    = regexp.MustCompile(`(?s)\n?<script type="module" src="[^"]*/_gothic/modules/[^"]+"></script>`)
	gothicMarker    = regexp.MustCompile(`(?s)<!--g:.*?-->`)
	gothicDataAttrs = regexp.MustCompile(` data-gothic-[a-z0-9-]+="[^"]*"`)
	codeSlot        = regexp.MustCompile(`(?s)<code[^>]*data-code="([0-9]+)"[^>]*></code>`)
)

const (
	tasteModuleURL = "/_gothic/modules/taste_gothic.js"
	tasteTheme     = `<script>
try {
	const saved = localStorage.getItem('gothic-theme');
	if (saved === 'light' || saved === 'dark') document.documentElement.dataset.theme = saved;
} catch (error) {}
</script>`
)

// tasteHandler serves the live A taste demo as a full gothic app. The docs page
// embeds it in an iframe, so only this route ships client state and the gothic
// runtime.
func tasteHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		model := taste.Model{}
		doc := gothic.Document{
			Title:       "A taste · Gothic",
			Description: "Live counter demo with client state.",
			SiteName:    "Gothic",
			Icons:       []gothic.Icon{{Href: "/gothic-mark.svg", Type: "image/svg+xml"}},
			Styles:      []string{styleHref, tasteStyleHref},
			ExtraHead:   tasteTheme,
		}
		body := gothic.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			ctx = gothic.WithAppRenderInfo(ctx, gothic.AppRenderInfo{
				Model:     model,
				ModuleURL: tasteModuleURL,
			})
			return model.View().Render(ctx, w)
		})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if err := gothic.WriteDocument(w, r, doc, body); err != nil {
			log.Printf("render /taste: %v", err)
		}
	}
}

// staticHTML renders a gothic view and removes the hydration payload, module
// script, and bookkeeping markers. The docs site has no client state, so every
// page is fully server rendered and ships no application JavaScript.
func staticHTML(view gothic.Component, code map[int]string) gothic.Component {
	return gothic.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var buf bytes.Buffer
		if err := view.Render(ctx, &buf); err != nil {
			return err
		}
		html := buf.String()
		html = stateScript.ReplaceAllString(html, "")
		html = moduleScript.ReplaceAllString(html, "")
		html = gothicMarker.ReplaceAllString(html, "")
		html = gothicDataAttrs.ReplaceAllString(html, "")
		html = strings.ReplaceAll(html, `<span data-icon="menu"></span>`, menuIcon)
		html = codeSlot.ReplaceAllStringFunc(html, func(tag string) string {
			match := codeSlot.FindStringSubmatch(tag)
			index, _ := strconv.Atoi(match[1])
			return `<code class="chroma">` + code[index] + `</code>`
		})
		_, err := io.WriteString(w, html)
		return err
	})
}
