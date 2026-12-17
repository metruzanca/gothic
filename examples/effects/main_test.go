package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
)

func TestEffectsPage(t *testing.T) {
	ts := httptest.NewServer(newRouter())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET / = %d", res.StatusCode)
	}
	for _, want := range []string{
		"<title>Gothic effects</title>",
		"Debounced search",
		"Clock subscription",
		"Streaming procedure",
		"Command failure",
	} {
		if !strings.Contains(string(body), want) {
			t.Errorf("page missing %q\n\n%s", want, body)
		}
	}

	res, err = http.Get(ts.URL + gothic.ModuleURL("/_gothic/modules/app_gothic.js"))
	if err != nil {
		t.Fatal(err)
	}
	module, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	js := string(module)
	for _, want := range []string{
		`function subscriptions(m) {`,
		`kind: "every", duration: 1000000000, msg: {tag: "ClockTick"}`,
		`__gothicTick: { duration: 300 * 1000000, msg: {tag: "SearchRequested", Query: query} }`,
		`__gothicLatest:`,
		`case "CommandFailed":`,
		`kind: "stream", stream: { __gothicStream: { procedure: "Watch", args: [m.WatchLabel], tag: "StreamLine" } }`,
		`subscriptionManager.sync(subscriptions(model));`,
		`registerApp(root,`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("module missing %q\n\n%s", want, js)
		}
	}
}
