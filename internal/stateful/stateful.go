// Package stateful owns the stateful component descriptor and validation shared
// by app and library compilation.
package stateful

import (
	"fmt"
	"strings"

	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/parser"
)

// Stateful is a stateful component rendered as an island.
type Stateful struct {
	Name            string
	ViewName        string
	GoName          string
	MountFunc       string
	CreateFunc      string
	ModelType       string
	ModelJSON       string
	PropsType       string
	Args            []parser.Param
	Props           []parser.Param
	AcceptsChildren bool
	RendersChildren bool
	View            *parser.Template
	App             *goapp.App
	External        bool
	ImportAlias     string
	ImportPath      string
	ModuleURL       string
}

// ComponentName returns the unqualified name used in DOM attributes.
func (c *Stateful) ComponentName() string { return c.Name }

// PropsGoType returns the Go type used for the component props, qualified for
// external components.
func (c *Stateful) PropsGoType() string {
	if c.PropsType == "" {
		return ""
	}
	if c.External {
		return c.ImportAlias + "." + c.PropsType
	}
	return c.PropsType
}

// GoModelType returns the Go type used for the component model.
func (c *Stateful) GoModelType() string { return c.ModelType }

// Options carries the package-specific naming and expansion context for Build.
type Options struct {
	GoName     string
	ModuleURL  string
	Args       []parser.Param
	Components parser.ComponentSet
	PropsTypes parser.PropsTypes
}

// Build constructs and validates one local stateful component descriptor.
func Build(app *goapp.App, t *parser.Template, opts Options) (*Stateful, error) {
	if len(t.ParamList) == 0 {
		return nil, parser.PosError(t.NodePosition, "declare the model as the first parameter", "stateful component %s must have a model parameter", t.Name)
	}
	modelType := t.ParamList[0].Type
	componentApp := app.ComponentApp(modelType)
	if componentApp == nil || componentApp.Update == nil {
		return nil, parser.PosError(t.NodePosition, "add an Update method to the model", "stateful component %s: model %s has no Update", t.Name, modelType)
	}
	propsType, props, acceptsChildren, err := propsOf(t, app.Messages)
	if err != nil {
		return nil, err
	}
	if err := validateLoad(t, componentApp, propsType); err != nil {
		return nil, err
	}
	rendersChildren := parser.MarkChildContent(t)
	if acceptsChildren && !rendersChildren {
		return nil, parser.PosError(t.NodePosition, "render props.Children in the component view", "stateful component %s declares gothic.Children; render props.Children in its view", t.Name)
	}
	if rendersChildren && !acceptsChildren {
		return nil, parser.PosError(t.NodePosition, "add gothic.Children to the props struct", "stateful component %s renders props.Children but its props struct does not declare gothic.Children", t.Name)
	}
	t.AcceptsChildren = acceptsChildren
	t.RendersChildren = rendersChildren
	propsTypes := opts.PropsTypes
	if propsTypes == nil {
		propsTypes = propsTypesFromMessages(app.Messages)
	}
	expanded, err := parser.ExpandTemplateWithProps(t, opts.Components, propsTypes)
	if err != nil {
		return nil, fmt.Errorf("stateful component %s: %w", t.Name, err)
	}
	if rendersChildren {
		if err := parser.ValidateStaticChildContent(expanded.Children); err != nil {
			return nil, fmt.Errorf("stateful component %s: %w", t.Name, err)
		}
	}
	if len(expanded.Children) != 1 {
		return nil, parser.PosError(t.NodePosition, "wrap the component in one root element", "stateful component %s must have one root element", t.Name)
	}
	if _, ok := expanded.Children[0].(*parser.Element); !ok {
		return nil, parser.PosError(t.NodePosition, "use an element as the component root", "stateful component %s root must be an element", t.Name)
	}
	modelJSON, err := zeroModelJSON(app.Messages[modelType])
	if err != nil {
		return nil, fmt.Errorf("stateful component %s: %w", t.Name, err)
	}
	name := t.Name
	goName := opts.GoName
	if goName == "" {
		goName = name
	}
	return &Stateful{
		Name:            name,
		GoName:          goName,
		ViewName:        "__gothic" + viewparserName(name) + "View",
		MountFunc:       "mount" + viewparserName(name),
		CreateFunc:      "create" + viewparserName(name),
		ModelType:       modelType,
		ModelJSON:       modelJSON,
		PropsType:       propsType,
		Args:            opts.Args,
		Props:           props,
		AcceptsChildren: acceptsChildren,
		RendersChildren: rendersChildren,
		View:            expanded,
		App:             componentApp,
		ModuleURL:       opts.ModuleURL,
	}, nil
}

// MarkChildren records whether a stateful template accepts and renders
// children before app-level component expansion runs.
func MarkChildren(t *parser.Template, messages map[string][]goapp.Field) (accepts, renders bool) {
	if len(t.ParamList) >= 2 {
		for _, field := range messages[t.ParamList[1].Type] {
			if field.Type == "gothic.Children" {
				accepts = true
				break
			}
		}
	}
	renders = parser.MarkChildContent(t)
	t.AcceptsChildren = accepts
	t.RendersChildren = renders
	return accepts, renders
}

// ExternalOptions describes a stateful component imported from a library manifest.
type ExternalOptions struct {
	Name            string
	GoName          string
	MountFunc       string
	CreateFunc      string
	PropsType       string
	AcceptsChildren bool
	Args            []parser.Param
	Props           []parser.Param
	ImportAlias     string
	ImportPath      string
	ModuleURL       string
}

// External constructs a descriptor for a component imported from a manifest.
func External(opts ExternalOptions) (*Stateful, error) {
	if opts.Name == "" {
		return nil, fmt.Errorf("external stateful component is missing its name")
	}
	if opts.MountFunc == "" || opts.CreateFunc == "" {
		return nil, fmt.Errorf("external stateful component %s is missing its mount or create function", opts.Name)
	}
	if opts.ModuleURL == "" {
		return nil, fmt.Errorf("external stateful component %s is missing its module URL", opts.Name)
	}
	return &Stateful{
		Name:            opts.Name,
		GoName:          opts.GoName,
		MountFunc:       opts.MountFunc,
		CreateFunc:      opts.CreateFunc,
		PropsType:       opts.PropsType,
		Args:            opts.Args,
		Props:           opts.Props,
		AcceptsChildren: opts.AcceptsChildren,
		RendersChildren: opts.AcceptsChildren,
		External:        true,
		ImportAlias:     opts.ImportAlias,
		ImportPath:      opts.ImportPath,
		ModuleURL:       opts.ModuleURL,
	}, nil
}

func propsTypesFromMessages(messages map[string][]goapp.Field) parser.PropsTypes {
	out := parser.PropsTypes{}
	for name, fields := range messages {
		params := make([]parser.Param, len(fields))
		for i, field := range fields {
			params[i] = parser.Param{Name: field.Name, Type: field.Type, Optional: field.Optional}
		}
		out[name] = parser.PropsType{Name: name, Fields: params}
	}
	return out
}

func validateLoad(t *parser.Template, app *goapp.App, propsType string) error {
	if app == nil || app.Load == nil {
		return nil
	}
	want := 2
	if propsType != "" {
		want = 3
	}
	count := 0
	if app.Load.Type.Params != nil {
		for _, field := range app.Load.Type.Params.List {
			if len(field.Names) == 0 {
				count++
			} else {
				count += len(field.Names)
			}
		}
	}
	if count != want {
		if propsType == "" {
			return parser.PosError(t.NodePosition, "write Load(ctx context.Context, r *http.Request) (Model, error)", "stateful component %s: Load has %d parameters, want 2", t.Name, count)
		}
		return parser.PosError(t.NodePosition, "write Load(ctx context.Context, r *http.Request, props "+propsType+") (Model, error)", "stateful component %s: Load has %d parameters, want 3", t.Name, count)
	}
	results := 0
	if app.Load.Type.Results != nil {
		for _, field := range app.Load.Type.Results.List {
			if len(field.Names) == 0 {
				results++
			} else {
				results += len(field.Names)
			}
		}
	}
	if results != 2 {
		return parser.PosError(t.NodePosition, "return the model and an error", "stateful component %s: Load returns %d values, want (model, error)", t.Name, results)
	}
	return nil
}

func propsOf(t *parser.Template, messages map[string][]goapp.Field) (string, []parser.Param, bool, error) {
	if len(t.ParamList) == 1 {
		return "", nil, false, nil
	}
	if len(t.ParamList) != 2 {
		return "", nil, false, parser.PosError(t.NodePosition, "declare only a model and an optional props struct", "stateful component %s must take a model and one props struct", t.Name)
	}
	p := t.ParamList[1]
	if p.Name != "props" {
		return "", nil, false, parser.PosError(t.NodePosition, "name the props parameter props", "stateful component %s: props parameter must be named props, got %s", t.Name, p.Name)
	}
	fields, ok := messages[p.Type]
	if !ok {
		return "", nil, false, parser.PosError(t.NodePosition, "define type "+p.Type+" struct{...} above the component", "stateful component %s: props type %s not found", t.Name, p.Type)
	}
	var props []parser.Param
	acceptsChildren := false
	for _, f := range fields {
		if f.Type == "gothic.Children" {
			acceptsChildren = true
			continue
		}
		if f.Embedded {
			return "", nil, false, parser.PosError(t.NodePosition, "use gothic.Children for child content", "stateful component %s: unsupported embedded props field %s", t.Name, f.Type)
		}
		if strings.EqualFold(f.Name, "key") {
			return "", nil, false, parser.PosError(t.NodePosition, "rename the Key field", "stateful component %s: props field Key is reserved for list keys", t.Name)
		}
		for _, prev := range props {
			if strings.EqualFold(prev.Name, f.Name) {
				return "", nil, false, parser.PosError(t.NodePosition, "rename one of the ambiguous fields", "stateful component %s: props fields %s and %s differ only by case", t.Name, prev.Name, f.Name)
			}
		}
		props = append(props, parser.Param{Name: f.Name, Type: f.Type, Optional: f.Optional})
	}
	return p.Type, props, acceptsChildren, nil
}

func viewparserName(name string) string {
	var b strings.Builder
	for i, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || (i > 0 && r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}

func zeroModelJSON(fields []goapp.Field) (string, error) {
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		if f.Embedded {
			return "", fmt.Errorf("embedded fields are not supported in component models")
		}
		var zero string
		switch {
		case f.Type == "string":
			zero = `""`
		case f.Type == "bool":
			zero = "false"
		case strings.HasPrefix(f.Type, "[]"):
			zero = "[]"
		case strings.HasPrefix(f.Type, "map["):
			zero = "{}"
		case strings.HasPrefix(f.Type, "*"):
			zero = "null"
		case f.Type == "int" || f.Type == "int8" || f.Type == "int16" || f.Type == "int32" || f.Type == "int64" ||
			f.Type == "uint" || f.Type == "uint8" || f.Type == "uint16" || f.Type == "uint32" || f.Type == "uint64" ||
			f.Type == "float32" || f.Type == "float64":
			zero = "0"
		default:
			return "", fmt.Errorf("unsupported model field type %s for %s", f.Type, f.Name)
		}
		parts = append(parts, fmt.Sprintf("%q:%s", f.Name, zero))
	}
	return "{" + strings.Join(parts, ",") + "}", nil
}
