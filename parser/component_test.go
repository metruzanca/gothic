package parser_test

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/metruzanca/gothic/internal/goview"
	"github.com/metruzanca/gothic/parser"
)

const componentDemo = `package views

func Status(props StatusProps) gothic.Component {
	return html.Tag("p", html.Attr{attr.Class("status")}, html.Text(props.Text))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Status(StatusProps{text: model.Status}))
}
`

func statusProps() parser.PropsTypes {
	return parser.PropsTypes{"StatusProps": {Name: "StatusProps", Fields: []parser.Param{
		{Name: "Text", Type: "string"},
	}}}
}

func TestParseComponentCall(t *testing.T) {
	f := parseViews(t, "component.go", componentDemo)
	if len(f.Templates) != 2 {
		t.Fatalf("views = %d", len(f.Templates))
	}
	status := f.Templates[0]
	if len(status.ParamList) != 1 || status.ParamList[0].Name != "props" || status.ParamList[0].Type != "StatusProps" {
		t.Fatalf("params = %#v", status.ParamList)
	}
	root := f.Templates[1].Children[0].(*parser.Element)
	call, ok := root.Children[0].(*parser.ComponentCall)
	if !ok {
		t.Fatalf("child = %T", root.Children[0])
	}
	if call.Name != "Status" || len(call.Props) != 1 || call.Props[0].Name != "text" {
		t.Fatalf("call = %#v", call)
	}
	if got := exprText(t, call.Props[0].Value); got != "model.Status" {
		t.Fatalf("prop = %q", got)
	}
}

func TestParseComponentBooleanAndEmptyChildren(t *testing.T) {
	src := `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("p", html.Attr{}, html.Text(props.Text))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{text: "x", active: true}))
}
`
	f := parseViews(t, "component.go", src)
	root := f.Templates[1].Children[0].(*parser.Element)
	call := root.Children[0].(*parser.ComponentCall)
	if len(call.Props) != 2 {
		t.Fatalf("props = %#v", call.Props)
	}
	if got := exprText(t, call.Props[1].Value); got != "true" {
		t.Fatalf("boolean prop = %q", got)
	}
}

func TestExpandAppSubstitutesProps(t *testing.T) {
	f := parseViews(t, "component.go", componentDemo)
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), statusProps())
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	p := root.Children[0].(*parser.Element)
	if p.Name != "p" {
		t.Fatalf("component root = %q", p.Name)
	}
	interp := p.Children[0].(*parser.Interpolation)
	got := exprText(t, interp.Expr)
	if got != "(model.Status)" {
		t.Fatalf("interpolation = %q", got)
	}
}

func TestExpandAppNestedComponents(t *testing.T) {
	src := `package views

func Label(props LabelProps) gothic.Component {
	return html.Tag("span", html.Attr{}, html.Text(props.Value))
}

func Card(props CardProps) gothic.Component {
	return html.Tag("section", html.Attr{}, Label(LabelProps{value: props.Item.Name}))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{item: model.Item}))
}
`
	f := parseViews(t, "component.go", src)
	props := parser.PropsTypes{
		"LabelProps": {Name: "LabelProps", Fields: []parser.Param{{Name: "Value", Type: "string"}}},
		"CardProps":  {Name: "CardProps", Fields: []parser.Param{{Name: "Item", Type: "Item"}}},
	}
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	section := root.Children[0].(*parser.Element)
	span := section.Children[0].(*parser.Element)
	interp := span.Children[0].(*parser.Interpolation)
	if got := exprText(t, interp.Expr); !strings.Contains(got, "model.Item") || !strings.Contains(got, "Name") {
		t.Fatalf("interpolation = %q", got)
	}
}

func TestExpandAppComponentRootComponent(t *testing.T) {
	src := `package views

func Badge(props BadgeProps) gothic.Component {
	return html.Tag("span", html.Attr{}, html.Text(props.Text))
}

func Wrapper(props WrapperProps) gothic.Component {
	return Badge(BadgeProps{text: props.Text})
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Wrapper(WrapperProps{text: "hello"}))
}
`
	f := parseViews(t, "component.go", src)
	props := parser.PropsTypes{
		"BadgeProps":   {Name: "BadgeProps", Fields: []parser.Param{{Name: "Text", Type: "string"}}},
		"WrapperProps": {Name: "WrapperProps", Fields: []parser.Param{{Name: "Text", Type: "string"}}},
	}
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	span := root.Children[0].(*parser.Element)
	if span.Name != "span" {
		t.Fatalf("root child = %q", span.Name)
	}
}

func TestExpandAppLoopVariableShadowsProp(t *testing.T) {
	src := `package views

func Item(props ItemProps) gothic.Component {
	return html.Tag("span", html.Attr{}, html.Text(props.Value))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.For(model.Items, func(item, _ int) gothic.Component { return Item(ItemProps{value: item}) }))
}
`
	f := parseViews(t, "component.go", src)
	props := parser.PropsTypes{"ItemProps": {Name: "ItemProps", Fields: []parser.Param{{Name: "Value", Type: "string"}}}}
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	loop := root.Children[0].(*parser.For)
	span := loop.Children[0].(*parser.Element)
	interp := span.Children[0].(*parser.Interpolation)
	if got := exprText(t, interp.Expr); got != "(item)" {
		t.Fatalf("interpolation = %q", got)
	}
}

func TestExpandAppErrors(t *testing.T) {
	props := parser.PropsTypes{"CardProps": {Name: "CardProps", Fields: []parser.Param{{Name: "Text", Type: "string"}}}}
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "missing prop",
			src: `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("p", html.Attr{}, html.Text(props.Text))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card())
}
`,
			want: "missing prop",
		},
		{
			name: "unknown prop",
			src: `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("p", html.Attr{}, html.Text(props.Text))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{text: "x", other: "y"}))
}
`,
			want: "unknown prop",
		},
		{
			name: "duplicate prop",
			src: `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("p", html.Attr{}, html.Text(props.Text))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{text: "x", text: "y"}))
}
`,
			want: "duplicate prop",
		},
		{
			name: "unknown component",
			src: `package views

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Missing())
}
`,
			want: "unknown component",
		},
		{
			name: "individual props",
			src: `package views

func Card(text string) gothic.Component {
	return html.Tag("p", html.Attr{}, html.Text(text))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{text: "x"}))
}
`,
			want: "must take one props struct",
		},
		{
			name: "cycle",
			src: `package views

func A(props AProps) gothic.Component {
	return html.Tag("div", html.Attr{}, B(BProps{value: props.Value}))
}

func B(props BProps) gothic.Component {
	return html.Tag("div", html.Attr{}, A(AProps{value: props.Value}))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, A(AProps{value: "x"}))
}
`,
			want: "component cycle",
		},
	}
	cycleProps := parser.PropsTypes{
		"CardProps": {Name: "CardProps", Fields: []parser.Param{{Name: "Text", Type: "string"}}},
		"AProps":    {Name: "AProps", Fields: []parser.Param{{Name: "Value", Type: "string"}}},
		"BProps":    {Name: "BProps", Fields: []parser.Param{{Name: "Value", Type: "string"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := parseViews(t, "component.go", tt.src)
			if tt.name == "cycle" {
				props = cycleProps
			}
			_, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func componentsOf(f *parser.File) parser.ComponentSet {
	set := parser.ComponentSet{}
	for _, t := range f.Templates {
		if t.Name != "App" {
			set[t.Name] = t
		}
	}
	return set
}

func exprText(t *testing.T, e ast.Expr) string {
	t.Helper()
	var b bytes.Buffer
	if err := format.Node(&b, token.NewFileSet(), e); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestParseListKey(t *testing.T) {
	src := `package views

func Item(props ItemProps) gothic.Component {
	return html.Tag("li", html.Attr{}, html.Text(props.Item.Name))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.For(model.Items, func(item, _ int) gothic.Component { return html.Keyed(item.ID, Item(ItemProps{item: item})) }))
}
`
	f := parseViews(t, "component.go", src)
	root := f.Templates[1].Children[0].(*parser.Element)
	loop := root.Children[0].(*parser.For)
	call := loop.Children[0].(*parser.ComponentCall)
	if got := exprText(t, call.Key); got != "item.ID" {
		t.Fatalf("key = %q", got)
	}
	if len(call.Props) != 1 || call.Props[0].Name != "item" {
		t.Fatalf("props = %#v", call.Props)
	}
}

func TestExpandComponentKey(t *testing.T) {
	src := `package views

func Item(props ItemProps) gothic.Component {
	return html.Tag("li", html.Attr{}, html.Text(props.Item.Name))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.For(model.Items, func(item, _ int) gothic.Component { return html.Keyed(item.ID, Item(ItemProps{item: item})) }))
}
`
	f := parseViews(t, "component.go", src)
	props := parser.PropsTypes{"ItemProps": {Name: "ItemProps", Fields: []parser.Param{{Name: "Item", Type: "Model"}}}}
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	loop := root.Children[0].(*parser.For)
	li := loop.Children[0].(*parser.Element)
	if got := exprText(t, li.Key); got != "item.ID" {
		t.Fatalf("expanded key = %q", got)
	}
}

func TestParseDynamicAttributes(t *testing.T) {
	src := `package views

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, html.Tag("input", html.Attr{attr.Value(model.Draft), attr.Checked(model.Done), attr.Focus(model.Editing)}), html.Tag("li", html.Attr{attr.ClassIf(model.Done, "completed"), attr.ClassIf(model.Hidden, "hidden")}))
}
`
	f := parseViews(t, "attrs.go", src)
	root := f.Templates[0].Children[0].(*parser.Element)
	input := root.Children[0].(*parser.Element)
	if len(input.Attributes) != 3 {
		t.Fatalf("input attrs = %#v", input.Attributes)
	}
	for i, name := range []string{"value", "checked", "focus"} {
		attr, ok := input.Attributes[i].(*parser.ExprAttr)
		if !ok || attr.Name != name {
			t.Fatalf("attr %d = %#v", i, input.Attributes[i])
		}
	}
	li := root.Children[1].(*parser.Element)
	if len(li.Attributes) != 2 {
		t.Fatalf("li attrs = %#v", li.Attributes)
	}
	for i, name := range []string{"completed", "hidden"} {
		attr, ok := li.Attributes[i].(*parser.ClassToggleAttr)
		if !ok || attr.Name != name {
			t.Fatalf("class attr %d = %#v", i, li.Attributes[i])
		}
	}
}

func TestExpandConditionalInsideComponent(t *testing.T) {
	src := `package views

func Badge(props BadgeProps) gothic.Component {
	return html.Tag("span", html.Attr{}, html.If(props.Active, html.Tag("b", html.Attr{attr.Class("on")}, html.Text(props.Text)), html.Tag("i", html.Attr{attr.Class("off")}, html.Text(props.Text))))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Badge(BadgeProps{text: model.Text, active: model.Active}))
}
`
	f := parseViews(t, "cond.go", src)
	props := parser.PropsTypes{"BadgeProps": {Name: "BadgeProps", Fields: []parser.Param{
		{Name: "Text", Type: "string"},
		{Name: "Active", Type: "bool"},
	}}}
	app, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
	if err != nil {
		t.Fatal(err)
	}
	root := app.Templates[0].Children[0].(*parser.Element)
	wrapper := root.Children[0].(*parser.Element)
	cond, ok := wrapper.Children[0].(*parser.If)
	if !ok {
		t.Fatalf("expanded child = %T", wrapper.Children[0])
	}
	if got := exprText(t, cond.Cond); !strings.Contains(got, "model.Active") {
		t.Fatalf("condition = %q", got)
	}
	if len(cond.Then) != 1 || len(cond.Else) != 1 {
		t.Fatalf("branches = %d %d", len(cond.Then), len(cond.Else))
	}
}

func TestExpandComponentChildren(t *testing.T) {
	src := `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("section", html.Attr{}, html.Tag("h2", html.Attr{}, html.Text(props.Text)), html.Children())
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{text: "Hello"}, html.Tag("p", html.Attr{attr.Class("body")}, html.Static("Child"))))
}
`
	f := parseViews(t, "children.go", src)
	props := parser.PropsTypes{"CardProps": {Name: "CardProps", Fields: []parser.Param{
		{Name: "Children", Type: "gothic.Children"},
		{Name: "Text", Type: "string"},
	}}}
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	section := root.Children[0].(*parser.Element)
	if section.Name != "section" || len(section.Children) != 2 {
		t.Fatalf("section = %#v", section)
	}
	p, ok := section.Children[1].(*parser.Element)
	if !ok || p.Name != "p" {
		t.Fatalf("child = %#v", section.Children[1])
	}
}

func TestExpandNestedComponentChildren(t *testing.T) {
	src := `package views

func Box(props BoxProps) gothic.Component {
	return html.Tag("div", html.Attr{attr.Class("box")}, html.Children())
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Box(Box(html.Tag("p", html.Attr{}, html.Static("nested")))))
}
`
	f := parseViews(t, "children.go", src)
	props := parser.PropsTypes{"BoxProps": {Name: "BoxProps", Fields: []parser.Param{
		{Name: "Children", Type: "gothic.Children"},
	}}}
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), props)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	outer := root.Children[0].(*parser.Element)
	inner := outer.Children[0].(*parser.Element)
	if inner.Name != "div" {
		t.Fatalf("inner = %#v", inner)
	}
	if p, ok := inner.Children[0].(*parser.Element); !ok || p.Name != "p" {
		t.Fatalf("nested child = %#v", inner.Children[0])
	}
}

func TestExpandRejectsChildrenWithoutChildrenProp(t *testing.T) {
	src := `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("p", html.Attr{}, html.Text(props.Text))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{text: "x"}, html.Tag("span", html.Attr{}, html.Static("hi"))))
}
`
	f := parseViews(t, "children.go", src)
	props := parser.PropsTypes{"CardProps": {Name: "CardProps", Fields: []parser.Param{
		{Name: "Text", Type: "string"},
	}}}
	if _, err := parser.ExpandAppWithProps(f, componentsOf(f), props); err == nil || !strings.Contains(err.Error(), "does not accept children") {
		t.Fatalf("error = %v", err)
	}
}

func TestExpandRejectsMultipleChildren(t *testing.T) {
	src := `package views

func Box(props BoxProps) gothic.Component {
	return html.Tag("div", html.Attr{}, html.Children(), html.Children())
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Box(html.Tag("p", html.Attr{}, html.Static("x"))))
}
`
	f := parseViews(t, "children.go", src)
	props := parser.PropsTypes{"BoxProps": {Name: "BoxProps", Fields: []parser.Param{
		{Name: "Children", Type: "gothic.Children"},
	}}}
	if _, err := parser.ExpandAppWithProps(f, componentsOf(f), props); err == nil || !strings.Contains(err.Error(), "must render { props.Children } once") {
		t.Fatalf("error = %v", err)
	}
}

func TestExpandRejectsStatefulChildrenWithoutChildrenProp(t *testing.T) {
	src := `package views

func (model TabsModel) View() gothic.Component {
	return html.Tag("div", html.Attr{})
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Tabs(html.Tag("p", html.Attr{}, html.Static("x"))))
}
`
	f := parseViews(t, "children.go", src)
	components := componentsOf(f)
	components["Tabs"].Stateful = true
	if _, err := parser.ExpandApp(f, components); err == nil || !strings.Contains(err.Error(), "stateful component Tabs does not accept children") {
		t.Fatalf("error = %v", err)
	}
}

func TestExpandStatefulChildren(t *testing.T) {
	src := `package views

func Tabs(props TabsProps) gothic.Component {
	return html.Tag("div", html.Attr{}, html.Children())
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Tabs(html.Tag("p", html.Attr{}, html.Static("panel"))))
}
`
	f := parseViews(t, "children.go", src)
	components := componentsOf(f)
	components["Tabs"].Stateful = true
	if !parser.MarkChildContent(components["Tabs"]) {
		t.Fatal("expected child content marker")
	}
	components["Tabs"].AcceptsChildren = true
	components["Tabs"].RendersChildren = true
	expanded, err := parser.ExpandApp(f, components)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	call, ok := root.Children[0].(*parser.ComponentCall)
	if !ok {
		t.Fatalf("child = %T", root.Children[0])
	}
	if len(call.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(call.Children))
	}
	if _, ok := call.Children[0].(*parser.Element); !ok {
		t.Fatalf("child = %T, want element", call.Children[0])
	}
}

func TestValidateStaticChildContent(t *testing.T) {
	src := `package views

func Panel(props PanelProps) gothic.Component {
	return html.Tag("section", html.Attr{}, html.If(props.Open, html.Children()))
}
`
	f := parseViews(t, "children.go", src)
	tpl := f.Templates[0]
	parser.MarkChildContent(tpl)
	err := parser.ValidateStaticChildContent(tpl.Children)
	if err == nil || !strings.Contains(err.Error(), "static region") {
		t.Fatalf("error = %v", err)
	}
}

func TestExpandPurePropsStruct(t *testing.T) {
	src := `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("section", html.Attr{}, html.Tag("h2", html.Attr{}, html.Text(props.Title)), html.If(props.Body != nil, html.Tag("p", html.Attr{}, html.Text(*props.Body))))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card(CardProps{title: "Hello"}))
}
`
	f := parseViews(t, "props.go", src)
	propsTypes := parser.PropsTypes{
		"CardProps": {
			Name: "CardProps",
			Fields: []parser.Param{
				{Name: "Title", Type: "string"},
				{Name: "Body", Type: "*string"},
			},
		},
	}
	expanded, err := parser.ExpandAppWithProps(f, componentsOf(f), propsTypes)
	if err != nil {
		t.Fatal(err)
	}
	root := expanded.Templates[0].Children[0].(*parser.Element)
	section := root.Children[0].(*parser.Element)
	h2 := section.Children[0].(*parser.Element)
	interp := h2.Children[0].(*parser.Interpolation)
	if got := exprText(t, interp.Expr); got != `("Hello")` {
		t.Fatalf("title expression = %q", got)
	}
	cond, ok := section.Children[1].(*parser.If)
	if !ok {
		t.Fatalf("conditional = %T", section.Children[1])
	}
	if got := exprText(t, cond.Cond); got != "((*string)(nil)) != nil" {
		t.Fatalf("condition = %q", got)
	}
}

func TestExpandPurePropsStructRequiredField(t *testing.T) {
	src := `package views

func Card(props CardProps) gothic.Component {
	return html.Tag("section", html.Attr{}, html.Text(props.Title))
}

func (model Model) View() gothic.Component {
	return html.Tag("div", html.Attr{}, Card())
}
`
	f := parseViews(t, "props.go", src)
	propsTypes := parser.PropsTypes{"CardProps": {Name: "CardProps", Fields: []parser.Param{{Name: "Title", Type: "string"}}}}
	if _, err := parser.ExpandAppWithProps(f, componentsOf(f), propsTypes); err == nil || !strings.Contains(err.Error(), `missing prop "Title"`) {
		t.Fatalf("error = %v", err)
	}
}

func parseViews(t *testing.T, name, src string) *parser.File {
	t.Helper()
	f, err := loadGoView(name, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func loadGoView(name string, src []byte) (*parser.File, error) {
	text := string(src)
	line, rest, ok := strings.Cut(text, "\n")
	if ok && strings.HasPrefix(line, "package ") {
		text = line + `; import ("github.com/metruzanca/gothic"; "github.com/metruzanca/gothic/html"; "github.com/metruzanca/gothic/html/attr"; "github.com/metruzanca/gothic/html/event")` + "\n" + rest
	}
	dir, err := os.MkdirTemp("", "gothic-view-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	filename := filepath.Base(name)
	if filepath.Ext(filename) != ".go" {
		filename = strings.TrimSuffix(filename, filepath.Ext(filename)) + ".go"
	}
	if err := os.WriteFile(filepath.Join(dir, filename), []byte(text), 0o644); err != nil {
		return nil, err
	}
	res, err := goview.LoadPackage(dir)
	if err != nil {
		return nil, err
	}
	templates := make([]*parser.Template, 0, len(res.Components)+1)
	if res.App != nil {
		templates = append(templates, res.App)
	}
	templates = append(templates, res.Components...)
	sort.SliceStable(templates, func(i, j int) bool {
		if templates[i].Line == templates[j].Line {
			return templates[i].Col < templates[j].Col
		}
		return templates[i].Line < templates[j].Line
	})
	pkg := ""
	if len(res.Files) > 0 && res.Files[0].AST != nil && res.Files[0].AST.Name != nil {
		pkg = res.Files[0].AST.Name.Name
	}
	return &parser.File{Package: pkg, Templates: templates}, nil
}
