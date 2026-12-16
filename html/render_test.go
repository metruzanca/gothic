package html_test

import (
	"context"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

func TestRenderMarkers(t *testing.T) {
	view := html.Div(
		html.Attr{attr.Class("app"), attr.ClassIf(true, "ready")},
		html.Input(html.Attr{
			attr.Value("draft"),
			attr.Attr("placeholder", "Write"),
			event.OnInput(func(e gothic.Event) gothic.Msg { return gothic.Msg(nil) }),
		}),
		html.If(true,
			html.P(nil, html.Static("yes")),
			html.P(nil, html.Text("no")),
		),
		html.Ul(nil,
			html.For([]string{"a", "b"}, func(s string, i int) gothic.Component {
				return html.Keyed(i, html.Li(nil, html.Text(s)))
			}),
		),
	)
	ctx := gothic.WithAppRenderInfo(context.Background(), gothic.AppRenderInfo{
		Model:     struct{ Count int }{Count: 2},
		ModuleURL: "/_gothic/modules/test_gothic.js",
	})
	var b strings.Builder
	if err := view.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	for _, want := range []string{
		`<div data-gothic-root="app" data-gothic-class-0="ready" class="app ready">`,
		`<script type="application/json" data-gothic-state="app">{"Count":2}</script>`,
		`data-gothic-attr-0="value" value="draft"`,
		`data-gothic-on="0"`,
		`<!--g:if:0:open--><!--g:if:0:then--><p>yes</p><!--g:if:0:close-->`,
		`<!--g:each:0:open-->`,
		`<li data-gothic-scope="item" data-gothic-key="0"><!--g:text:0:open-->a<!--g:text:0:close--></li>`,
		`<li data-gothic-scope="item" data-gothic-key="1"><!--g:text:0:open-->b<!--g:text:0:close--></li>`,
		`<script type="module" src="/_gothic/modules/test_gothic.js"></script>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered HTML missing %q\n\n%s", want, got)
		}
	}
	if strings.Contains(got, `<!--g:text:0:open-->no`) || strings.Contains(got, `<!--g:if:0:else-->`) {
		t.Errorf("rendered HTML included the inactive branch\n\n%s", got)
	}
}

func TestRenderSpreadAttrsMergesClasses(t *testing.T) {
	extra := html.Attr{attr.Class("extra"), attr.Attr("data-x", "y")}
	comp := html.Span(
		html.Attr{attr.Class("chip"), attr.Spread(extra)},
		html.Static("hi"),
	)
	var b strings.Builder
	if err := comp.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	for _, want := range []string{`class="chip extra"`, `data-x="y"`} {
		if !strings.Contains(got, want) {
			t.Errorf("render missing %q: %s", want, got)
		}
	}
}
