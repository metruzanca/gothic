package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
)

func TestNestedApp(t *testing.T) {
	s := gothic.NewServer()
	s.MountApp("/", gothic.NewApp(NewModel()))
	ts := httptest.NewServer(s)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	for _, want := range []string{
		`data-gothic-root="app"`,
		`"ShowDashboard":true`,
		`data-gothic-component="Dashboard"`,
		`"ShowBranch":false,"Items":["alpha","beta"]`,
		`data-gothic-component="Counter"`,
		`>static<`,
		`>alpha<`,
		`>beta<`,
		`"Count":0`,
		`Nested dashboard`,
		`data-gothic-component="Panel"`,
		`data-gothic-children`,
		`class="panel-input"`,
		`class="panel-text"`,
		`Slotted panel`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("SSR missing %q\n\n%s", want, html)
		}
	}

	res, err = http.Get(ts.URL + "/_gothic/modules/app_components_gothic.js")
	if err != nil {
		t.Fatal(err)
	}
	js, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, want := range []string{
		`const c0 = mountCounter(c0Node, {Label: "static", OnPick: {tag: "PickedChild", Label: "static"}}, emit);`,
		`createCounter("c1", {Label: "branch", OnPick: {tag: "PickedChild", Label: "branch"}})`,
		`listLocal(root, "0",`,
		`mountCounter(node, {Label: item, OnPick: {tag: "PickedChild", Label: item}}, emit);`,
		`export function mountPanel(root, props, __gothicParentDispatch, children) {`,
		`export function createPanel(id, props, children) {`,
		`if (children) children.build(e4);`,
		`const childrenRegion = root.querySelector('[data-gothic-children]'); if (childrenRegion && children) children.bind(childrenRegion);`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("component JS missing %q\n\n%s", want, js)
		}
	}

	res, err = http.Get(ts.URL + "/_gothic/modules/app_gothic.js")
	if err != nil {
		t.Fatal(err)
	}
	appJS, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, want := range []string{
		`from "./app_components_gothic.js"`,
		`mountDashboard`,
		`createDashboard`,
		`mountPanel`,
		`createPanel`,
		`const children0 = {`,
		`mountPanel(root.querySelector('[data-gothic-component-id="c0"]'), {Title: "Slotted panel"}, dispatch, children0);`,
		`c0.updateProps({Title: "Slotted panel"}, children0);`,
	} {
		if !strings.Contains(string(appJS), want) {
			t.Errorf("app JS missing %q\n\n%s", want, appJS)
		}
	}
}
