package main

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

var (
	gothicComments = regexp.MustCompile(`<!--.*?-->`)
	gothicAttrs    = regexp.MustCompile(` data-gothic-[a-z0-9-]+="[^"]*"`)
)

// clean strips the hydration markers and bookkeeping attributes gothic adds so
// tests can assert on the markup a reader sees.
func clean(html string) string {
	html = gothicComments.ReplaceAllString(html, "")
	return gothicAttrs.ReplaceAllString(html, "")
}

var testSources = []Source{
	{Path: "README.md", Route: "/", Title: "Gothic"},
	{Path: "docs/guide/README.md", Route: "/guide", Title: "Guide", Nav: "Guide"},
	{Path: "docs/guide/01-quickstart.md", Route: "/guide/quickstart", Title: "Quickstart", Nav: "Guide"},
	{Path: "docs/guide/06-procedures.md", Route: "/guide/procedures", Title: "Procedures", Nav: "Guide"},
	{Path: "docs/guide/07-effects.md", Route: "/guide/effects", Title: "Effects and subscriptions", Nav: "Guide"},
	{Path: "docs/SYNTAX.md", Route: "/syntax", Title: "Syntax", Nav: "Reference"},
}

func testSite(t *testing.T) *Site {
	t.Helper()
	fsys, err := fs.Sub(contentFS, "content")
	if err != nil {
		t.Fatal(err)
	}
	site, err := newSite(fsys, testSources, "v0.4.0")
	if err != nil {
		t.Fatal(err)
	}
	return site
}

func testServer(t *testing.T, site *Site) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(newMux(site))
	t.Cleanup(ts.Close)
	return ts
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

func TestLanding(t *testing.T) {
	site := testSite(t)
	ts := testServer(t, site)
	status, html := get(t, ts.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	for _, want := range []string{
		"<!doctype html>",
		"<title>Gothic · the UI part of your Go app</title>",
		`<meta name="description" content="Gothic is for building frontends in Go`,
		`<meta property="og:image" content="` + ts.URL + `/og.png?v=`,
		`<link rel="icon" href="/gothic-mark.svg" type="image/svg+xml">`,
		`<link rel="stylesheet" href="/style.css?v=`,
		`class="hero"`,
		`src="/gothic-wordmark.svg?v=`,
		`id="goals"`,
		`Goals`,
		`href="/guide/quickstart"`,
		`href="/guide/procedures"`,
		`href="/guide/effects"`,
		`https://github.com/metruzanca/gothic/tree/v0.4.0`,
		`data-theme-toggle`,
		`data-copy`,
		`prefers-color-scheme: dark`,
		`class="nav-link active"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("landing missing %q", want)
		}
	}
	for _, unwanted := range []string{`id="a-taste"`, `id="development"`, `id="ui-kit"`, `href="/guide/long-lists"`, `href="/guide/architecture"`} {
		if strings.Contains(html, unwanted) {
			t.Errorf("landing still contains %q", unwanted)
		}
	}
}

func TestCheatsheets(t *testing.T) {
	site, err := loadSite(sources)
	if err != nil {
		t.Fatal(err)
	}
	ts := testServer(t, site)
	for _, sheet := range []struct {
		path     string
		docTitle string
		heading  string
		want     string
	}{
		{"/cheatsheets/react", "React and Redux", "For React and Redux developers", "counterReducer"},
		{"/cheatsheets/lustre", "Lustre", "For Lustre developers", "event.on_click"},
		{"/cheatsheets/bubbletea", "Bubble Tea", "For Bubble Tea developers", "tea.Model"},
	} {
		status, raw := get(t, ts.URL+sheet.path)
		if status != http.StatusOK {
			t.Fatalf("GET %s = %d", sheet.path, status)
		}
		html := clean(raw)
		for _, want := range []string{
			"<title>" + sheet.docTitle + " · Gothic Docs</title>",
			sheet.heading,
			sheet.want,
			`class="nav-link active"`,
		} {
			if !strings.Contains(html, want) {
				t.Errorf("%s missing %q", sheet.path, want)
			}
		}
	}
}

func TestProceduresGuide(t *testing.T) {
	ts := testServer(t, testSite(t))
	status, html := get(t, ts.URL+"/guide/procedures")
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	html = clean(html)
	for _, want := range []string{
		`<h1 id="06-procedures">`,
		`Declare procedures`,
		`Call from Update`,
		`Implement on the server`,
		`Wire the server`,
		`ProcedureList`,
		`same-origin`,
		`chi`,
		`Laravel guide`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("procedures guide missing %q", want)
		}
	}
}

func TestEffectsGuide(t *testing.T) {
	ts := testServer(t, testSite(t))
	status, html := get(t, ts.URL+"/guide/effects")
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	html = clean(html)
	for _, want := range []string{
		`<title>Effects and subscriptions · Gothic Docs</title>`,
		`<h1 id="07-effects-and-subscriptions">`,
		`Timers`,
		`gothic.Tick`,
		`gothic.Latest`,
		`Command failures`,
		`gothic.CommandFailed`,
		`Subscriptions`,
		`Global browser sources`,
		`gothic.OnResize`,
		`gothic.Resize`,
		`gothic.OnVisibility`,
		`gothic.OnOnline`,
		`gothic.Every`,
		`Watching the viewport with OnResize`,
		`Lifetimes and Destroy`,
		`gothic.CommandFailed`,
		`href="/guide/effects" class="nav-link active"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("effects guide missing %q", want)
		}
	}
}

func TestGuidePage(t *testing.T) {
	site := testSite(t)
	ts := testServer(t, site)
	status, raw := get(t, ts.URL+"/guide/quickstart")
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if strings.Contains(raw, "data-gothic-state") || strings.Contains(raw, "/_gothic/modules/") {
		t.Errorf("page still ships the gothic hydration payload")
	}
	if strings.Contains(raw, "<!--g:") || strings.Contains(raw, "data-gothic-") {
		t.Errorf("page still contains gothic hydration markers")
	}
	if strings.Contains(raw, "data-icon") {
		t.Errorf("page still contains an icon placeholder")
	}
	if strings.Contains(raw, "data-code") {
		t.Errorf("page still contains a code placeholder")
	}
	for _, want := range []string{
		`aria-controls="sidebar"`,
		`class="nav-toggle"`,
		`<svg xmlns="http://www.w3.org/2000/svg"`,
		`class="nav-icon"`,
		`Docs for <a href="https://github.com/metruzanca/gothic/tree/v0.4.0">v0.4.0</a>`,
		`<span>Gothic v0.4.0</span>`,
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("page missing %q", want)
		}
	}
	html := clean(raw)
	for _, want := range []string{
		"<title>Quickstart · Gothic Docs</title>",
		`<h1 id="01-quickstart">`,
		`01 Quickstart`,
		`<h2 id="create-a-project">`,
		`Create a project`,
		`On this page`,
		`What happened`,
		`no virtual DOM`,
		`gothic dev .`,
		`go get github.com/metruzanca/gothic`,
		`class="pager-link pager-prev"`,
		`class="pager-link pager-next"`,
		`Edit this page on GitHub`,
		`https://github.com/metruzanca/gothic/blob/v0.4.0/docs/guide/01-quickstart.md`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("guide missing %q", want)
		}
	}
	if strings.Count(html, `class="nav-link active"`) != 1 {
		t.Errorf("expected exactly one active nav link")
	}
	if !strings.Contains(html, `<a href="/guide/quickstart" class="nav-link active">`) {
		t.Errorf("quickstart is not the active nav item")
	}
}

func TestNotFound(t *testing.T) {
	ts := testServer(t, testSite(t))
	status, raw := get(t, ts.URL+"/does-not-exist")
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", status)
	}
	html := clean(raw)
	for _, want := range []string{
		"<title>Page not found · Gothic Docs</title>",
		`<h1 id="page-not-found">`,
		`Page not found`,
		`No page matches this path.`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("not found missing %q", want)
		}
	}
}

func TestHealth(t *testing.T) {
	ts := testServer(t, testSite(t))
	status, body := get(t, ts.URL+"/healthz")
	if status != http.StatusOK || !strings.Contains(body, `"status":"ok"`) {
		t.Fatalf("health = %d %s", status, body)
	}
}

func TestAssets(t *testing.T) {
	ts := testServer(t, testSite(t))
	for _, path := range []string{"/style.css", "/gothic-wordmark.svg", "/gothic-mark.svg", "/og.png"} {
		status, body := get(t, ts.URL+path)
		if status != http.StatusOK || body == "" {
			t.Errorf("GET %s = %d, %d bytes", path, status, len(body))
		}
	}
}

func TestHighlight(t *testing.T) {
	got := highlight("package main", "go")
	for _, want := range []string{`class="kn"`, `class="nx"`, "package", "main"} {
		if !strings.Contains(got, want) {
			t.Errorf("highlighted go missing %q: %s", want, got)
		}
	}
	if got := highlight("<div>", ""); got != "&lt;div&gt;" {
		t.Errorf("plain fallback = %q", got)
	}
	rendered := string(chromaCSS())
	for _, want := range []string{`.chroma`, `:root[data-theme="dark"] .chroma`, `prefers-color-scheme: dark`} {
		if !strings.Contains(rendered, want) {
			t.Errorf("chroma css missing %q", want)
		}
	}
}

func TestLinkResolution(t *testing.T) {
	site := testSite(t)
	cases := []struct {
		from, href, want string
	}{
		{"README.md", "docs/guide/01-quickstart.md", "/guide/quickstart"},
		{"README.md", "docs/SYNTAX.md#views", "/syntax#views"},
		{"docs/guide/01-quickstart.md", "README.md", "/guide"},
		{"docs/guide/01-quickstart.md", "../SYNTAX.md", "/syntax"},
		{"docs/guide/README.md", "07-effects.md", "/guide/effects"},
		{"README.md", "examples/guestbook", "https://github.com/metruzanca/gothic/tree/v0.4.0/examples/guestbook"},
		{"README.md", "CREDITS.md", "https://github.com/metruzanca/gothic/blob/v0.4.0/CREDITS.md"},
		{"README.md", "https://example.com/x", "https://example.com/x"},
		{"README.md", "#goals", "#goals"},
	}
	for _, c := range cases {
		if got := site.resolveHref(c.from, c.href); got != c.want {
			t.Errorf("resolveHref(%q, %q) = %q, want %q", c.from, c.href, got, c.want)
		}
	}
	if got := site.resolveImage("README.md", "assets/gothic-wordmark.svg"); got != "/gothic-wordmark.svg" {
		t.Errorf("wordmark image = %q", got)
	}
	if got := site.resolveImage("README.md", "assets/other.png"); got != "https://raw.githubusercontent.com/metruzanca/gothic/v0.4.0/assets/other.png" {
		t.Errorf("raw image = %q", got)
	}
}

func TestManifestRoutesAreUnique(t *testing.T) {
	routes := map[string]bool{}
	paths := map[string]bool{}
	for _, source := range sources {
		if routes[source.Route] {
			t.Errorf("duplicate route %q", source.Route)
		}
		if paths[source.Path] {
			t.Errorf("duplicate source %q", source.Path)
		}
		routes[source.Route] = true
		paths[source.Path] = true
	}
}

func TestRealContent(t *testing.T) {
	site, err := loadSite(sources)
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range site.Order {
		page := site.Pages[route]
		if len(page.Doc.Blocks) == 0 {
			t.Errorf("%s (%s) rendered no blocks", route, page.Source.Path)
		}
		for _, block := range page.Doc.Blocks {
			if block.Kind == "" {
				t.Errorf("%s has a block without a kind", route)
			}
		}
	}
}

func TestSourceEditURL(t *testing.T) {
	fsys := fstest.MapFS{
		"README.md": &fstest.MapFile{Data: []byte("# Test\n")},
	}
	site, err := newSite(fsys, []Source{
		{Path: "README.md", Route: "/docs"},
	}, "v0.4.0")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := site.Pages["/docs"].EditURL, repoURL+"/blob/v0.4.0/README.md"; got != want {
		t.Errorf("edit URL = %q, want %q", got, want)
	}
}

var internalHref = regexp.MustCompile(`href="(/[^"#]*)"`)

func TestInternalLinks(t *testing.T) {
	site, err := loadSite(sources)
	if err != nil {
		t.Fatal(err)
	}
	ts := testServer(t, site)
	seen := map[string]bool{}
	for _, route := range site.Order {
		status, html := get(t, ts.URL+route)
		if status != http.StatusOK {
			t.Errorf("page %s status = %d", route, status)
			continue
		}
		for _, match := range internalHref.FindAllStringSubmatch(html, -1) {
			href := match[1]
			if seen[href] {
				continue
			}
			seen[href] = true
			if code, _ := get(t, ts.URL+href); code != http.StatusOK {
				t.Errorf("%s links to %s, status %d", route, href, code)
			}
		}
	}
}

func TestTasteDemo(t *testing.T) {
	site := testSite(t)
	ts := testServer(t, site)
	status, home := get(t, ts.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("landing status = %d", status)
	}
	if !strings.Contains(home, `class="demo"`) || !strings.Contains(home, `src="/taste"`) {
		t.Fatalf("landing missing live demo embed")
	}
	codeAt := strings.Index(home, `class="code"`)
	demoAt := strings.Index(home, `class="demo"`)
	proceduresAt := strings.Index(home, `id="procedures"`)
	if codeAt < 0 || demoAt < codeAt || (proceduresAt >= 0 && demoAt > proceduresAt) {
		t.Errorf("demo is not rendered below the first example code block")
	}
	if strings.Contains(home, `<script type="module"`) {
		t.Errorf("docs landing page should not ship a gothic module script")
	}

	status, demo := get(t, ts.URL+"/taste")
	if status != http.StatusOK {
		t.Fatalf("taste status = %d", status)
	}
	for _, want := range []string{
		`<!doctype html>`,
		`data-gothic-state="app"`,
		`<script type="module" src="/_gothic/modules/taste_gothic.`,
		`class="app"`,
		`Count: `,
		`Hello, gothic`,
	} {
		if !strings.Contains(demo, want) {
			t.Errorf("taste page missing %q", want)
		}
	}
	moduleSrc := regexp.MustCompile(`<script type="module" src="([^"]+)"`).FindStringSubmatch(demo)
	if moduleSrc == nil {
		t.Fatal("taste page missing module script")
	}
	status, js := get(t, ts.URL+moduleSrc[1])
	if status != http.StatusOK {
		t.Fatalf("taste module status = %d", status)
	}
	for _, want := range []string{
		`dispatch({tag: "Increment"})`,
		`case "Increment"`,
		`__bind.text("0", m.Count)`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("taste module missing %q", want)
		}
	}
	for _, path := range []string{"/_gothic/runtime.js", "/taste.css"} {
		if status, body := get(t, ts.URL+path); status != http.StatusOK || body == "" {
			t.Errorf("GET %s = %d, %d bytes", path, status, len(body))
		}
	}
}

func TestTOCSpy(t *testing.T) {
	ts := testServer(t, testSite(t))
	status, html := get(t, ts.URL+"/guide/quickstart")
	if status != http.StatusOK {
		t.Fatalf("guide status = %d", status)
	}
	for _, want := range []string{
		`document.querySelectorAll('.toc a[href^="#"]')`,
		`classList.toggle('active', active)`,
		`aria-current`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page missing TOC spy %q", want)
		}
	}
	_, css := get(t, ts.URL+"/style.css")
	if !strings.Contains(css, `.toc-item a.active`) {
		t.Errorf("stylesheet missing active TOC style")
	}
}
