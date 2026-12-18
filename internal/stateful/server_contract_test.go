package stateful_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
)

type serverProps struct {
	gothic.Children
	Label string
	Hint  *string
}

type loadedCounterModel struct {
	Count int
	Items []string
}

func (m loadedCounterModel) Update(msg gothic.Msg, props serverProps) (loadedCounterModel, gothic.Cmd) {
	return m, nil
}

func (m loadedCounterModel) Load(ctx context.Context, r *http.Request, props serverProps) (loadedCounterModel, error) {
	return loadedCounterModel{Count: 7, Items: []string{props.Label + ":loaded"}}, nil
}

func (m loadedCounterModel) View(props serverProps, children ...gothic.Component) gothic.Component {
	return html.Div(html.Attr{}, html.Children(children...))
}

type seededCounterModel struct {
	Count int
	Items []string
}

func (m seededCounterModel) Update(msg gothic.Msg, props serverProps) (seededCounterModel, gothic.Cmd) {
	if changed, ok := msg.(gothic.PropsChanged); ok && changed.Initial {
		m.Count = len(props.Label)
		m.Items = []string{props.Label}
	}
	return m, nil
}

func (m seededCounterModel) View(props serverProps, children ...gothic.Component) gothic.Component {
	return html.Div(html.Attr{}, html.Children(children...))
}

func renderIsland(t *testing.T, component gothic.Component, r *http.Request) string {
	t.Helper()
	var b strings.Builder
	ctx := gothic.WithRequest(context.Background(), r)
	if err := component.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestServerReflectionUsesContract(t *testing.T) {
	fixture := loadContract(t)
	props := serverProps{Label: fixture.PropValues.Label, Hint: fixture.PropValues.Hint}
	request := httptest.NewRequest("GET", "/", nil)

	loaded := html.IslandProps(loadedCounterModel{}, props, html.Static("child"))
	htmlLoaded := renderIsland(t, loaded, request)
	if !strings.Contains(htmlLoaded, "<script type=\"application/json\" data-gothic-component-state>"+fixture.LoadedModel+"</script>") {
		t.Fatalf("loaded island state does not match fixture:\n%s", htmlLoaded)
	}
	if !strings.Contains(htmlLoaded, "child") {
		t.Fatalf("loaded island did not render children:\n%s", htmlLoaded)
	}

	seeded := html.IslandProps(seededCounterModel{}, props)
	htmlSeeded := renderIsland(t, seeded, request)
	if !strings.Contains(htmlSeeded, "<script type=\"application/json\" data-gothic-component-state>"+fixture.SeededModel+"</script>") {
		t.Fatalf("seeded island state does not match fixture:\n%s", htmlSeeded)
	}
}
