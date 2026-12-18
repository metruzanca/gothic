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
	ts := httptest.NewServer(newRouter())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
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

	res, err = http.Get(ts.URL + gothic.ModuleURL("/_gothic/modules/app_components_gothic.js"))
	if err != nil {
		t.Fatal(err)
	}
	js, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	for _, want := range []string{
		`"PickedChild"`,
		`mountCounter`,
		`createCounter`,
		`mountPanel`,
		`createPanel`,
		`data-gothic-children`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("component JS missing %q\n\n%s", want, js)
		}
	}

	res, err = http.Get(ts.URL + gothic.ModuleURL("/_gothic/modules/app_gothic.js"))
	if err != nil {
		t.Fatal(err)
	}
	appJS, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	for _, want := range []string{
		`./app_components_gothic.js`,
		`mountDashboard`,
		`createDashboard`,
		`mountPanel`,
		`createPanel`,
		`data-gothic-component-id`,
		`Slotted panel`,
	} {
		if !strings.Contains(string(appJS), want) {
			t.Errorf("app JS missing %q\n\n%s", want, appJS)
		}
	}
}
