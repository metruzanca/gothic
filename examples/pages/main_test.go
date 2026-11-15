package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	s := gothic.NewServer()
	RegisterProcedures(s, procedures{})
	RegisterComponentLoaders(s)
	s.MountApp("/", gothic.NewAppFunc(func(r *http.Request) Model {
		return NewModel(r.URL.Path)
	}))
	return httptest.NewServer(s)
}

func get(t *testing.T, url string) string {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return string(body)
}

func TestPagesSSR(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	home := get(t, ts.URL+"/")
	for _, want := range []string{
		`data-gothic-component="HomePage"`,
		`class="draft"`,
		`Home`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home SSR missing %q", want)
		}
	}

	counter := get(t, ts.URL+"/counter")
	for _, want := range []string{
		`data-gothic-component="CounterPage"`,
		`Server start:`,
		`"ServerStart":10`,
	} {
		if !strings.Contains(counter, want) {
			t.Errorf("counter SSR missing %q\n\n%s", want, counter)
		}
	}

	profile := get(t, ts.URL+"/profile")
	for _, want := range []string{
		`data-gothic-component="ProfilePage"`,
		`class="name"`,
		`class="greet"`,
	} {
		if !strings.Contains(profile, want) {
			t.Errorf("profile SSR missing %q", want)
		}
	}
}

func TestPagesGeneratedModules(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	components := get(t, ts.URL+"/_gothic/modules/app_components_gothic.js")
	for _, want := range []string{
		`const Greeting = (...args) => rpc("Greeting", ...args);`,
		`text = await Greeting(name);`,
		`const loaded = await rpc("__gothic_load_CounterPage");`,
		`load().then(() => { if (alive) run(init()); });`,
	} {
		if !strings.Contains(components, want) {
			t.Errorf("component JS missing %q\n\n%s", want, components)
		}
	}

	app := get(t, ts.URL+"/_gothic/modules/app_gothic.js")
	for _, want := range []string{
		`ifBlock(root, "0",`,
		`mountHomePage`,
		`mountCounterPage`,
		`mountProfilePage`,
	} {
		if !strings.Contains(app, want) {
			t.Errorf("app JS missing %q", want)
		}
	}
}
