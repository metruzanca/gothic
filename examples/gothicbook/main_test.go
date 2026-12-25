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
		`data-theme-toggle`,
		`prefers-color-scheme: dark`,
		`A headless design system for gothic`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("document missing %q\n\n%s", want, html)
		}
	}
	for _, path := range []string{
		"/button", "/field", "/input", "/form", "/checkbox", "/switch", "/tabs", "/accordion",
		"/combobox", "/popover", "/dialog", "/menu", "/select", "/tooltip",
	} {
		if !strings.Contains(html, `href="`+path+`"`) {
			t.Errorf("overview missing link to %s", path)
		}
	}
	for _, unwanted := range []string{"gothic-ui.css", "/_gothic/assets/kit.", "--kit-", "Styled kit"} {
		if strings.Contains(html, unwanted) {
			t.Errorf("document should not contain %q", unwanted)
		}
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
			[]string{`<h1>Button</h1>`, `data-part="button"`, `data-variant="primary"`, `Server count:`},
		},
		{
			"/field",
			[]string{`<h1>Field</h1>`, `data-part="field"`, `id="name"`, `id="name-description"`, `data-part="field-description"`, `data-part="input"`, `aria-describedby="name-description name-error"`},
		},
		{
			"/input",
			[]string{`<h1>Input</h1>`, `data-part="input"`, `id="input-email"`, `type="email"`, `name="email"`, `aria-describedby="input-email-description"`, `data-disabled="true"`, `data-invalid="true"`},
		},
		{
			"/form",
			[]string{`<h1>Form</h1>`, `data-part="form"`, `data-part="field"`, `id="form-name"`, `id="form-email"`, `type="submit"`},
		},
		{
			"/checkbox",
			[]string{`<h1>Checkbox</h1>`, `data-part="checkbox"`, `data-part="checkbox-input"`, `id="done"`},
		},
		{
			"/switch",
			[]string{`<h1>Switch</h1>`, `data-part="switch"`, `id="notify"`, `role="switch"`},
		},
		{
			"/tabs",
			[]string{`<h1>Tabs</h1>`, `role="tablist"`, `role="tab"`, `role="tabpanel"`, `id="settings-tab-profile"`, `aria-selected="true"`},
		},
		{
			"/accordion",
			[]string{`<h1>Accordion</h1>`, `data-part="accordion"`, `id="faq-trigger-one"`, `id="faq-panel-one"`, `aria-expanded="true"`},
		},
		{
			"/combobox",
			[]string{`<h1>Combobox</h1>`, `role="combobox"`, `aria-controls="fruit-listbox"`, `aria-controls="fruits-multi-listbox"`, `name="fruit"`, `name="fruits"`, `data-part="combobox-chips"`, `Favourite fruits`},
		},
		{
			"/popover",
			[]string{`<h1>Popover</h1>`, `data-part="popover"`, `data-part="popover-trigger"`, `data-part="popover-content"`, `id="popover-trigger"`, `id="popover-content"`, `popover="auto"`},
		},
		{
			"/dialog",
			[]string{`<h1>Dialog</h1>`, `data-part="dialog"`, `data-part="dialog-trigger"`, `<dialog`, `data-part="dialog-panel"`, `data-part="dialog-title"`, `id="dialog-panel"`},
		},
		{
			"/menu",
			[]string{`<h1>Menu</h1>`, `data-part="menu"`, `data-part="menu-trigger"`, `data-part="menu-popup"`, `role="menu"`, `role="menuitem"`, `data-gothic-roving`},
		},
		{
			"/select",
			[]string{`<h1>Select</h1>`, `data-part="select"`, `data-part="select-trigger"`, `data-part="select-popup"`, `data-part="select-option"`, `id="select-popup"`, `role="listbox"`, `role="option"`},
		},
		{
			"/tooltip",
			[]string{`<h1>Tooltip</h1>`, `data-part="tooltip"`, `data-part="tooltip-trigger"`, `data-part="tooltip-content"`, `id="tooltip-content"`, `role="tooltip"`},
		},
	}
	for _, page := range pages {
		html := getPage(t, ts.URL+page.path)
		for _, want := range page.want {
			if !strings.Contains(html, want) {
				t.Errorf("GET %s missing %q", page.path, want)
			}
		}
		wantDemos := 1
		if page.path == "/combobox" {
			wantDemos = 2
		}
		if got := strings.Count(html, `class="demo"`); got != wantDemos {
			t.Errorf("GET %s has %d demo sections, want %d", page.path, got, wantDemos)
		}
		for _, want := range []string{`class="code-panel"`, `id="code-`, `class="code-toggle"`, `Show code`} {
			if !strings.Contains(html, want) {
				t.Errorf("GET %s missing %q", page.path, want)
			}
		}
		for _, unwanted := range []string{"data-example", "Styled kit", "Headless ui", "--kit-"} {
			if strings.Contains(html, unwanted) {
				t.Errorf("GET %s should not contain %q", page.path, unwanted)
			}
		}
		if !strings.Contains(html, `class="sidebar"`) {
			t.Errorf("GET %s missing the sidebar", page.path)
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
	if strings.Contains(home, "/_gothic/assets/kit.") {
		t.Errorf("home should not load the kit stylesheet")
	}

	appJS := getPage(t, ts.URL+gothic.ModuleURL("/_gothic/modules/app_gothic.js"))
	for _, want := range []string{
		`./ui_gothic.js`,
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
		`registerApp`,
	} {
		if !strings.Contains(appJS, want) {
			t.Errorf("app JS missing %q", want)
		}
	}
	for _, unwanted := range []string{"pageForPath", "kit_gothic", "Styled kit", "Headless ui"} {
		if strings.Contains(appJS, unwanted) {
			t.Errorf("app JS should not contain %q", unwanted)
		}
	}
	for _, path := range []string{
		`/button`, `/field`, `/input`, `/form`, `/checkbox`, `/switch`,
		`/tabs`, `/accordion`, `/combobox`, `/popover`,
		`/dialog`, `/menu`, `/select`, `/tooltip`,
	} {
		if !strings.Contains(appJS, path) {
			t.Errorf("app JS LocationChanged missing %s", path)
		}
	}

	uiJS := getPage(t, ts.URL+gothic.ModuleURL("/_gothic/modules/ui_gothic.js"))
	for _, want := range []string{
		`mountCombobox`,
		`createCombobox`,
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

	m = updateModel(t, m, ui.CheckboxCheckedChanged{ID: "done", Checked: true})
	if !m.Done.Checked {
		t.Fatalf("checkbox state = %+v", m.Done)
	}
	m = updateModel(t, m, ui.SwitchCheckedChanged{ID: "notify", Checked: true})
	if !m.Notify.Checked {
		t.Fatalf("switch state = %+v", m.Notify)
	}
	m = updateModel(t, m, ui.TabsValueChanged{ID: "settings", Value: "billing"})
	if m.TabsState.Value != "billing" {
		t.Fatalf("tabs state = %+v", m.TabsState)
	}
	m = updateModel(t, m, ui.AccordionValueChanged{ID: "faq", Value: "two"})
	if m.AccordionState.Value != "two" {
		t.Fatalf("accordion state = %+v", m.AccordionState)
	}
	m = updateModel(t, m, ui.ComboboxValueChanged{ID: "fruit", Value: "cherry"})
	if m.Fruit.Value != "cherry" {
		t.Fatalf("combobox state = %+v", m.Fruit)
	}
	m = updateModel(t, m, ui.PopoverOpenChanged{ID: "popover", Open: true})
	if !m.Popover.Open {
		t.Fatalf("popover state = %+v", m.Popover)
	}
	m = updateModel(t, m, ui.DialogOpenChanged{ID: "dialog", Open: true})
	if !m.Dialog.Open {
		t.Fatalf("dialog state = %+v", m.Dialog)
	}
	m = updateModel(t, m, ui.MenuValueChanged{ID: "menu", Value: "copy"})
	if m.Menu.Value != "copy" {
		t.Fatalf("menu state = %+v", m.Menu)
	}
	m = updateModel(t, m, ui.SelectValueChanged{ID: "select", Value: "cherry"})
	if m.Select.Value != "cherry" {
		t.Fatalf("select state = %+v", m.Select)
	}
	m = updateModel(t, m, ui.TooltipOpenChanged{ID: "tooltip", Open: true})
	if !m.Tooltip.Open {
		t.Fatalf("tooltip state = %+v", m.Tooltip)
	}
	m = updateModel(t, m, CodeToggled{ID: "combobox-multiple"})
	if !m.CodeOpen["combobox-multiple"] {
		t.Fatalf("code state = %+v", m.CodeOpen)
	}
	m = updateModel(t, m, CodeToggled{ID: "combobox-multiple"})
	if m.CodeOpen["combobox-multiple"] {
		t.Fatalf("code state after hide = %+v", m.CodeOpen)
	}
	m = updateModel(t, m, InputChanged{Text: "grace@example.com"})
	if m.InputValue != "grace@example.com" {
		t.Fatalf("input value = %q", m.InputValue)
	}
	m = updateModel(t, m, FormSubmitted{})
	if !m.FormSubmitted || m.FormNameError != "" || m.FormEmailError != "" {
		t.Fatalf("valid form state = %+v", m)
	}
	m = updateModel(t, m, FormNameChanged{Text: " "})
	m = updateModel(t, m, FormEmailChanged{Text: "invalid"})
	m = updateModel(t, m, FormSubmitted{})
	if m.FormSubmitted || m.FormNameError == "" || m.FormEmailError == "" {
		t.Fatalf("invalid form state = %+v", m)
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
