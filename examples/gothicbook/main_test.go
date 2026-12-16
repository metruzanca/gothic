package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/ui"
)

func getPage(t *testing.T, url string) string {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d", url, res.StatusCode)
	}
	return string(body)
}

func TestGothicbookDocument(t *testing.T) {
	ts := httptest.NewServer(newRouter(&counterStore{}))
	defer ts.Close()

	html := getPage(t, ts.URL+"/")
	for _, want := range []string{
		"<!doctype html>",
		`<title>Gothicbook</title>`,
		`<meta name="description" content="A tiny design system demo for the installable gothic UI kit.">`,
		`<meta property="og:title" content="Gothicbook">`,
		`<meta property="og:site_name" content="Gothic">`,
		`<meta property="og:image" content="` + ts.URL + `/og.png?v=`,
		`<link rel="icon" href="/gothic-mark.svg" type="image/svg+xml">`,
		`<link rel="stylesheet" href="/style.css?v=`,
		`<link rel="stylesheet" href="/_gothic/assets/kit.`,
		`data-theme-toggle`,
		`prefers-color-scheme: dark`,
		`A headless design system for gothic`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("document missing %q\n\n%s", want, html)
		}
	}
	for _, path := range []string{
		"/button", "/field", "/checkbox", "/switch", "/tabs", "/accordion",
		"/combobox", "/popover", "/dialog", "/menu", "/select", "/tooltip",
	} {
		if !strings.Contains(html, `href="`+path+`"`) {
			t.Errorf("overview missing link to %s", path)
		}
	}
	if strings.Contains(html, "gothic-ui.css") {
		t.Errorf("document should not load the removed UI stylesheet")
	}
}

func TestGothicbookPages(t *testing.T) {
	ts := httptest.NewServer(newRouter(&counterStore{}))
	defer ts.Close()

	pages := []struct {
		path string
		want []string
	}{
		{
			"/button",
			[]string{`<h1>Button</h1>`, `data-part="button"`, `data-variant="primary"`, `Server count:`, `focus-visible:ring`},
		},
		{
			"/field",
			[]string{`<h1>Field</h1>`, `data-part="field"`, `id="name-ui"`, `id="name-kit"`, `data-part="field-description"`, `flex flex-col gap-1.5`},
		},
		{
			"/checkbox",
			[]string{`<h1>Checkbox</h1>`, `data-part="checkbox"`, `data-part="checkbox-input"`, `id="done-ui"`, `id="done-kit"`},
		},
		{
			"/switch",
			[]string{`<h1>Switch</h1>`, `data-part="switch"`, `id="notify-ui"`, `id="notify-kit"`, `role="switch"`},
		},
		{
			"/tabs",
			[]string{`<h1>Tabs</h1>`, `role="tablist"`, `role="tab"`, `role="tabpanel"`, `id="tabs-ui-tab-profile"`, `id="tabs-kit-tab-profile"`},
		},
		{
			"/accordion",
			[]string{`<h1>Accordion</h1>`, `data-part="accordion"`, `id="accordion-ui-trigger-one"`, `id="accordion-kit-trigger-one"`, `aria-expanded="true"`},
		},
		{
			"/combobox",
			[]string{`<h1>Combobox</h1>`, `role="combobox"`, `aria-controls="fruit-ui-listbox"`, `aria-controls="fruit-kit-listbox"`, `name="fruit-ui"`, `name="fruit-kit"`, `data-part="combobox-chips"`, `Favourite fruits`},
		},
		{
			"/popover",
			[]string{`<h1>Popover</h1>`, `data-part="popover"`, `data-part="popover-trigger"`, `data-part="popover-content"`, `popover="auto"`},
		},
		{
			"/dialog",
			[]string{`<h1>Dialog</h1>`, `data-part="dialog"`, `data-part="dialog-trigger"`, `<dialog`, `data-part="dialog-panel"`, `data-part="dialog-title"`},
		},
		{
			"/menu",
			[]string{`<h1>Menu</h1>`, `data-part="menu"`, `data-part="menu-trigger"`, `role="menu"`, `role="menuitem"`, `data-gothic-roving`},
		},
		{
			"/select",
			[]string{`<h1>Select</h1>`, `data-part="select"`, `data-part="select-trigger"`, `id="select-ui-popup"`, `id="select-kit-popup"`, `role="listbox"`, `role="option"`},
		},
		{
			"/tooltip",
			[]string{`<h1>Tooltip</h1>`, `data-part="tooltip"`, `data-part="tooltip-trigger"`, `id="tooltip-ui-content"`, `id="tooltip-kit-content"`, `role="tooltip"`},
		},
	}
	for _, page := range pages {
		html := getPage(t, ts.URL+page.path)
		for _, want := range page.want {
			if !strings.Contains(html, want) {
				t.Errorf("GET %s missing %q", page.path, want)
			}
		}
		for _, want := range []string{
			`class="sidebar"`,
			`data-example="headless"`,
			`data-example="kit"`,
			`<h2>Headless ui</h2>`,
			`<h2>Styled kit</h2>`,
		} {
			if !strings.Contains(html, want) {
				t.Errorf("GET %s missing %q", page.path, want)
			}
		}
	}

	notFound := getPage(t, ts.URL+"/does-not-exist")
	if !strings.Contains(notFound, "Not found") || !strings.Contains(notFound, "No page matches") {
		t.Errorf("missing not found page\n\n%s", notFound)
	}
}

func TestGothicbookAssetsAndModules(t *testing.T) {
	ts := httptest.NewServer(newRouter(&counterStore{}))
	defer ts.Close()

	for _, path := range []string{"/style.css", "/gothic-mark.svg", "/gothic-wordmark.svg", "/og.png"} {
		if getPage(t, ts.URL+path) == "" {
			t.Fatalf("%s is empty", path)
		}
	}

	home := getPage(t, ts.URL+"/")
	match := regexp.MustCompile(`<link rel="stylesheet" href="(/_gothic/assets/kit\.[^"]+\.css)">`).FindStringSubmatch(home)
	if len(match) != 2 {
		t.Fatalf("kit stylesheet link missing\n\n%s", home)
	}
	kitCSS := getPage(t, ts.URL+match[1])
	for _, want := range []string{"--kit-primary", ".kit-checkbox", "prefers-color-scheme"} {
		if !strings.Contains(kitCSS, want) {
			t.Errorf("kit CSS missing %q", want)
		}
	}

	appJS := getPage(t, ts.URL+gothic.ModuleURL("/_gothic/modules/app_gothic.js"))
	for _, want := range []string{
		`from "./ui_gothic.js"`,
		`mountCombobox`,
		`createCombobox`,
		`ComboboxValueChanged`,
		`DialogOpenChanged`,
		`MenuValueChanged`,
		`PopoverOpenChanged`,
		`SelectValueChanged`,
		`TooltipOpenChanged`,
		`IncrementClicked`,
		`LocationChanged`,
		`dispatch`,
	} {
		if !strings.Contains(appJS, want) {
			t.Errorf("app JS missing %q", want)
		}
	}
	if strings.Contains(appJS, "pageForPath") {
		t.Errorf("app JS calls a server-only helper")
	}
	for _, path := range []string{
		`case "/button":`, `case "/field":`, `case "/checkbox":`, `case "/switch":`,
		`case "/tabs":`, `case "/accordion":`, `case "/combobox":`, `case "/popover":`,
		`case "/dialog":`, `case "/menu":`, `case "/select":`, `case "/tooltip":`,
	} {
		if !strings.Contains(appJS, path) {
			t.Errorf("app JS LocationChanged missing %s", path)
		}
	}

	uiJS := getPage(t, ts.URL+gothic.ModuleURL("/_gothic/modules/ui_gothic.js"))
	for _, want := range []string{
		`export function mountCombobox`,
		`export function createCombobox`,
	} {
		if !strings.Contains(uiJS, want) {
			t.Errorf("UI JS missing %q", want)
		}
	}
}

func TestGothicbookServerState(t *testing.T) {
	ts := httptest.NewServer(newRouter(&counterStore{}))
	defer ts.Close()

	postRPC(t, ts.URL, "Increment", `[]`)
	page := getPage(t, ts.URL+"/button")
	stripped := regexp.MustCompile(`<!--.*?-->`).ReplaceAllString(page, "")
	if !strings.Contains(stripped, "Server count: 1") {
		t.Fatalf("server count did not update\n\n%s", stripped)
	}
}

func updateModel(t *testing.T, m Model, msg gothic.Msg) Model {
	t.Helper()
	next, _ := m.Update(msg)
	model, ok := next.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want Model", next)
	}
	return model
}

func TestGothicbookStateUpdates(t *testing.T) {
	m := NewModelAt("/", 0)

	m = updateModel(t, m, ui.TabsValueChanged{ID: "tabs-ui", Value: "billing"})
	if m.TabsUI.Value != "billing" || m.TabsKit.Value == "billing" {
		t.Fatalf("ui tabs state = %+v, kit tabs state = %+v", m.TabsUI, m.TabsKit)
	}
	m = updateModel(t, m, ui.TabsValueChanged{ID: "tabs-kit", Value: "notifications"})
	if m.TabsKit.Value != "notifications" {
		t.Fatalf("kit tabs state = %+v", m.TabsKit)
	}

	m = updateModel(t, m, ui.DialogOpenChanged{ID: "dialog-ui", Open: true})
	if !m.DialogUI.Open || m.DialogKit.Open {
		t.Fatalf("dialog states = %+v, %+v", m.DialogUI, m.DialogKit)
	}
	m = updateModel(t, m, ui.MenuValueChanged{ID: "menu-kit", Value: "copy"})
	if m.MenuKit.Value != "copy" || m.MenuUI.Value != "" {
		t.Fatalf("menu states = %+v, %+v", m.MenuUI, m.MenuKit)
	}
	m = updateModel(t, m, ui.SelectValueChanged{ID: "select-ui", Value: "cherry"})
	if m.SelectUI.Value != "cherry" || m.SelectKit.Value == "cherry" {
		t.Fatalf("select states = %+v, %+v", m.SelectUI, m.SelectKit)
	}
	m = updateModel(t, m, ui.PopoverOpenChanged{ID: "popover-kit", Open: true})
	if !m.PopoverKit.Open || m.PopoverUI.Open {
		t.Fatalf("popover states = %+v, %+v", m.PopoverUI, m.PopoverKit)
	}
	m = updateModel(t, m, ui.TooltipOpenChanged{ID: "tooltip-ui", Open: true})
	if !m.TooltipUI.Open || m.TooltipKit.Open {
		t.Fatalf("tooltip states = %+v, %+v", m.TooltipUI, m.TooltipKit)
	}
}

func postRPC(t *testing.T, base, name, args string) {
	t.Helper()
	body := fmt.Sprintf(`{"args":%s}`, args)
	res, err := http.Post(base+"/_gothic/rpc/"+name, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(res.Body)
		t.Fatalf("%s returned %d: %s", name, res.StatusCode, data)
	}
}
