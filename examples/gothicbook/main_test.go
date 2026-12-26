package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/ui"
)

func buildTestSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := buildSite(dir, "https://example.test"); err != nil {
		t.Fatal(err)
	}
	return dir
}

func getSiteFile(t *testing.T, dir, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(rel, "/"))))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func getPage(t *testing.T, dir, route string) string {
	t.Helper()
	return getSiteFile(t, dir, pageFile(route))
}

func TestGothicbookDocument(t *testing.T) {
	dir := buildTestSite(t)

	html := getPage(t, dir, "/")
	for _, want := range []string{
		"<!doctype html>",
		`<title>Gothicbook</title>`,
		`<meta name="description" content="A tiny design system demo for the installable gothic UI kit.">`,
		`<meta property="og:title" content="Gothicbook">`,
		`<meta property="og:site_name" content="Gothic">`,
		`<meta property="og:image" content="https://example.test/og.png?v=`,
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
	dir := buildTestSite(t)

	pages := []struct {
		path string
		want []string
	}{
		{
			"/button",
			[]string{`<h1>Button</h1>`, `data-part="button"`, `data-variant="primary"`, `Count:`},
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
		html := getPage(t, dir, page.path)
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
		for _, want := range []string{`class="code-panel"`, `id="code-`, `class="code-toggle"`, `Show code`, `func (m Model) Update`} {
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

	notFound := getSiteFile(t, dir, "404.html")
	if !strings.Contains(notFound, "Not found") || !strings.Contains(notFound, "No page matches") {
		t.Errorf("missing not found page\n\n%s", notFound)
	}
}

func TestGothicbookAssetsAndModules(t *testing.T) {
	dir := buildTestSite(t)

	for _, path := range []string{"/style.css", "/gothic-mark.svg", "/gothic-wordmark.svg", "/og.png"} {
		if getSiteFile(t, dir, path) == "" {
			t.Fatalf("%s is empty", path)
		}
	}

	home := getPage(t, dir, "/")
	if strings.Contains(home, "/_gothic/assets/kit.") {
		t.Errorf("home should not load the kit stylesheet")
	}
	if strings.Contains(home, "/_gothic/rpc/") {
		t.Errorf("home should not reference server procedures")
	}
	if !strings.Contains(home, `type="importmap"`) || !strings.Contains(home, `/_gothic/modules/app_gothic.`) {
		t.Errorf("home should load the hashed client module\n\n%s", home)
	}

	appPath := gothic.ModuleURL("/_gothic/modules/app_gothic.js")
	appJS := getSiteFile(t, dir, appPath)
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
	for _, unwanted := range []string{"pageForPath", "kit_gothic", "Styled kit", "Headless ui", `rpc("Increment"`, "RegisterProcedures"} {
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

	uiPath := gothic.ModuleURL("/_gothic/modules/ui_gothic.js")
	uiJS := getSiteFile(t, dir, uiPath)
	for _, want := range []string{
		`mountCombobox`,
		`createCombobox`,
	} {
		if !strings.Contains(uiJS, want) {
			t.Errorf("UI JS missing %q", want)
		}
	}
	if getSiteFile(t, dir, gothic.RuntimePath) == "" {
		t.Fatal("runtime.js is empty")
	}
	if got := getSiteFile(t, dir, "button/index.html"); !strings.Contains(got, `<h1>Button</h1>`) {
		t.Errorf("directory index for /button missing page markup")
	}
	for _, rel := range []string{appPath, uiPath} {
		if getSiteFile(t, dir, rel) == "" {
			t.Errorf("%s is empty", rel)
		}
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
	m := NewModelAt("/")

	m = updateModel(t, m, IncrementClicked{})
	if m.Count != 1 {
		t.Fatalf("count = %d", m.Count)
	}
	m = updateModel(t, m, LocationChanged{Path: "/button/"})
	if m.Page != "button" || m.Path != "/button" {
		t.Fatalf("trailing slash location = path %q page %q", m.Path, m.Page)
	}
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
