package stateful_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/internal/goview"
	statefulpkg "github.com/metruzanca/gothic/internal/stateful"
	"github.com/metruzanca/gothic/parser"
)

type contractProp struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
}

type contractFixture struct {
	Name            string         `json:"name"`
	GoName          string         `json:"goName"`
	ViewName        string         `json:"viewName"`
	MountFunc       string         `json:"mountFunc"`
	CreateFunc      string         `json:"createFunc"`
	ModelType       string         `json:"modelType"`
	ModelJSON       string         `json:"modelJSON"`
	PropsType       string         `json:"propsType"`
	PropFields      []contractProp `json:"propFields"`
	AcceptsChildren bool           `json:"acceptsChildren"`
	RendersChildren bool           `json:"rendersChildren"`
	ModuleURL       string         `json:"moduleURL"`
	PropValues      struct {
		Label string  `json:"Label"`
		Hint  *string `json:"Hint"`
	} `json:"propValues"`
	SeededModel string `json:"seededModel"`
	LoadedModel string `json:"loadedModel"`
}

func loadContract(t *testing.T) contractFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture contractFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

const contractSource = `package app

import (
	"context"
	"net/http"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
)

type CounterModel struct {
	Count int
	Items []string
}

type CounterProps struct {
	gothic.Children
	Label string
	Hint  *string ` + "`gothic:\"optional\"`" + `
}

func (m CounterModel) Init() gothic.Cmd { return nil }

func (m CounterModel) Update(msg gothic.Msg, props CounterProps) (CounterModel, gothic.Cmd) {
	return m, nil
}

func (m CounterModel) Load(ctx context.Context, r *http.Request, props CounterProps) (CounterModel, error) {
	return CounterModel{Count: 7, Items: []string{props.Label + ":loaded"}}, nil
}

func (m CounterModel) View(props CounterProps, children ...gothic.Component) gothic.Component {
	return html.Div(html.Attr{}, html.Children(children...))
}
`

func TestBuildMatchesContractFixture(t *testing.T) {
	fixture := loadContract(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(contractSource), 0o644); err != nil {
		t.Fatal(err)
	}
	translated, err := goview.LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	template := translated.Templates[fixture.Name]
	if template == nil {
		t.Fatalf("template %s not found", fixture.Name)
	}
	app, err := goapp.ParseComponents("app.go", []byte(contractSource))
	if err != nil {
		t.Fatal(err)
	}
	component, err := statefulpkg.Build(app, template, statefulpkg.Options{ModuleURL: fixture.ModuleURL})
	if err != nil {
		t.Fatal(err)
	}
	if component.Name != fixture.Name || component.GoName != fixture.GoName ||
		component.ViewName != fixture.ViewName || component.MountFunc != fixture.MountFunc ||
		component.CreateFunc != fixture.CreateFunc || component.ModelType != fixture.ModelType ||
		component.ModelJSON != fixture.ModelJSON || component.PropsType != fixture.PropsType ||
		component.AcceptsChildren != fixture.AcceptsChildren ||
		component.RendersChildren != fixture.RendersChildren ||
		component.ModuleURL != fixture.ModuleURL ||
		component.External || component.View == nil || component.App == nil {
		t.Fatalf("component = %+v, fixture = %+v", component, fixture)
	}
	wantProps := make([]parser.Param, len(fixture.PropFields))
	for i, field := range fixture.PropFields {
		wantProps[i] = parser.Param{Name: field.Name, Type: field.Type, Optional: field.Optional}
	}
	if len(component.Props) != len(wantProps) {
		t.Fatalf("props = %+v, want %+v", component.Props, wantProps)
	}
	for i := range wantProps {
		if component.Props[i] != wantProps[i] {
			t.Fatalf("prop %d = %+v, want %+v", i, component.Props[i], wantProps[i])
		}
	}
}
