package compile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/metruzanca/gothic/generator"
	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/internal/typecheck"
	viewparser "github.com/metruzanca/gothic/parser"
)

type result struct {
	sources int
	written int
	removed int
}

type libraryConfig struct {
	Kind       string `json:"kind"`
	Package    string `json:"package"`
	Alias      string `json:"alias"`
	ModuleFile string `json:"module_file"`
	ModuleURL  string `json:"module_url"`
	GoFile     string `json:"go_file"`
	Manifest   string `json:"manifest"`
}

type libraryManifest struct {
	Package    string             `json:"package"`
	Alias      string             `json:"alias"`
	Module     string             `json:"module"`
	Components []libraryComponent `json:"components"`
}

type libraryComponent struct {
	Name      string        `json:"name"`
	Go        string        `json:"go"`
	Mount     string        `json:"mount"`
	Create    string        `json:"create"`
	PropsType string        `json:"props_type,omitempty"`
	Children  bool          `json:"children,omitempty"`
	Args      []libraryProp `json:"args,omitempty"`
	Props     []libraryProp `json:"props"`
}

type libraryProp struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional,omitempty"`
}

type Artifact struct {
	Path string
	Data []byte
}

type artifactGroup struct {
	source    string
	artifacts []Artifact
	app       *goapp.App
}

type source struct {
	path string
	dir  string
	base string
	app  *goapp.App
}

func propsTypesFromMessages(messages map[string][]goapp.Field) viewparser.PropsTypes {
	out := viewparser.PropsTypes{}
	for name, fields := range messages {
		params := make([]viewparser.Param, len(fields))
		for i, field := range fields {
			params[i] = viewparser.Param{Name: field.Name, Type: field.Type, Optional: field.Optional}
		}
		out[name] = viewparser.PropsType{Name: name, Fields: params}
	}
	return out
}

func usedPropsTypes(registry viewparser.ComponentSet, stateful []*generator.Stateful) map[string]bool {
	out := map[string]bool{}
	for _, comp := range stateful {
		if comp.PropsType != "" {
			out[comp.PropsType] = true
		}
	}
	for _, t := range registry {
		if len(t.ParamList) == 1 && t.ParamList[0].Name == "props" {
			out[t.ParamList[0].Type] = true
		}
	}
	return out
}

func validateComponentLoad(t *viewparser.Template, app *goapp.App, propsType string) error {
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
			return viewparser.PosError(t.NodePosition, "write Load(ctx context.Context, r *http.Request) (Model, error)", "stateful component %s: Load has %d parameters, want 2", t.Name, count)
		}
		return viewparser.PosError(t.NodePosition, "write Load(ctx context.Context, r *http.Request, props "+propsType+") (Model, error)", "stateful component %s: Load has %d parameters, want 3", t.Name, count)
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
		return viewparser.PosError(t.NodePosition, "return the model and an error", "stateful component %s: Load returns %d values, want (model, error)", t.Name, results)
	}
	return nil
}

func statefulAcceptsChildren(t *viewparser.Template, messages map[string][]goapp.Field) bool {
	if len(t.ParamList) < 2 {
		return false
	}
	for _, f := range messages[t.ParamList[1].Type] {
		if f.Type == "gothic.Children" {
			return true
		}
	}
	return false
}

func addComponent(registry viewparser.ComponentSet, t *viewparser.Template) error {
	if _, exists := registry[t.Name]; exists {
		return fmt.Errorf("duplicate component %q", t.Name)
	}
	if t.Name == "" || t.Name[0] < 'A' || t.Name[0] > 'Z' {
		return fmt.Errorf("component name %q must start with an uppercase letter", t.Name)
	}
	seen := map[string]bool{}
	for _, p := range t.ParamList {
		if !token.IsIdentifier(p.Name) {
			return fmt.Errorf("component %s: invalid prop name %q", t.Name, p.Name)
		}
		if p.Name == "emit" {
			return fmt.Errorf("component %s: prop %q is reserved", t.Name, p.Name)
		}
		if seen[p.Name] {
			return fmt.Errorf("component %s: duplicate prop %q", t.Name, p.Name)
		}
		seen[p.Name] = true
	}
	registry[t.Name] = t
	return nil
}

func wrapFile(file string, err error) error {
	var pe *viewparser.Error
	if errors.As(err, &pe) {
		return err
	}
	return fmt.Errorf("%s: %w", file, err)
}

func validateRegistry(registry viewparser.ComponentSet) error {
	for name, t := range registry {
		if t.Stateful && len(t.Children) == 0 {
			continue
		}
		if len(t.Children) != 1 {
			return viewparser.PosError(t.NodePosition, "wrap the component in one root element", "component %s must have exactly one root element", name)
		}
		switch t.Children[0].(type) {
		case *viewparser.Element, *viewparser.ComponentCall:
		default:
			return viewparser.PosError(t.NodePosition, "use an element as the component root", "component %s root must be an element", name)
		}
	}
	return nil
}

func validateApp(f *viewparser.File) error {
	if len(f.Templates) != 1 || f.Templates[0].Name != "App" {
		return fmt.Errorf("app must contain one root view")
	}
	app := f.Templates[0]
	if len(app.ParamList) != 1 {
		return viewparser.PosError(app.NodePosition, "declare a View method on Model", "Model.View must have exactly one model parameter")
	}
	if len(app.Children) != 1 {
		return viewparser.PosError(app.NodePosition, "wrap Model.View in one root element", "Model.View must have exactly one root element")
	}
	if _, ok := app.Children[0].(*viewparser.Element); !ok {
		return viewparser.PosError(app.NodePosition, "use an element as the Model.View root", "Model.View root must be an element")
	}
	return nil
}

func statefulProps(t *viewparser.Template, messages map[string][]goapp.Field) (string, []viewparser.Param, bool, error) {
	if len(t.ParamList) == 1 {
		return "", nil, false, nil
	}
	if len(t.ParamList) != 2 {
		return "", nil, false, viewparser.PosError(t.NodePosition, "declare only a model and an optional props struct", "stateful component %s must take a model and one props struct", t.Name)
	}
	p := t.ParamList[1]
	if p.Name != "props" {
		return "", nil, false, viewparser.PosError(t.NodePosition, "name the props parameter props", "stateful component %s: props parameter must be named props, got %s", t.Name, p.Name)
	}
	fields, ok := messages[p.Type]
	if !ok {
		return "", nil, false, viewparser.PosError(t.NodePosition, "define type "+p.Type+" struct{...} above the component", "stateful component %s: props type %s not found", t.Name, p.Type)
	}
	var props []viewparser.Param
	acceptsChildren := false
	for _, f := range fields {
		if f.Type == "gothic.Children" {
			acceptsChildren = true
			continue
		}
		if f.Embedded {
			return "", nil, false, viewparser.PosError(t.NodePosition, "use gothic.Children for child content", "stateful component %s: unsupported embedded props field %s", t.Name, f.Type)
		}
		if strings.EqualFold(f.Name, "key") {
			return "", nil, false, viewparser.PosError(t.NodePosition, "rename the Key field", "stateful component %s: props field Key is reserved for list keys", t.Name)
		}
		for _, prev := range props {
			if strings.EqualFold(prev.Name, f.Name) {
				return "", nil, false, viewparser.PosError(t.NodePosition, "rename one of the ambiguous fields", "stateful component %s: props fields %s and %s differ only by case", t.Name, prev.Name, f.Name)
			}
		}
		props = append(props, viewparser.Param{Name: f.Name, Type: f.Type, Optional: f.Optional})
	}
	return p.Type, props, acceptsChildren, nil
}

func buildStateful(s *source, views []*viewparser.Template, registry viewparser.ComponentSet) ([]*generator.Stateful, error) {
	components := make([]*generator.Stateful, 0, len(views))
	for _, t := range views {
		if len(t.ParamList) == 0 {
			return nil, viewparser.PosError(t.NodePosition, "declare the model as the first parameter", "stateful component %s must have a model parameter", t.Name)
		}
		modelType := t.ParamList[0].Type
		app := s.app.ComponentApp(modelType)
		if app == nil || app.Update == nil {
			return nil, viewparser.PosError(t.NodePosition, "add an Update method to the model", "stateful component %s: model %s has no Update", t.Name, modelType)
		}
		propsType, props, acceptsChildren, err := statefulProps(t, s.app.Messages)
		if err != nil {
			return nil, err
		}
		if err := validateComponentLoad(t, app, propsType); err != nil {
			return nil, err
		}
		rendersChildren := viewparser.MarkChildContent(t)
		if acceptsChildren && !rendersChildren {
			return nil, viewparser.PosError(t.NodePosition, "render { props.Children } once in the component view", "stateful component %s declares gothic.Children; render { props.Children } in its view", t.Name)
		}
		if rendersChildren && !acceptsChildren {
			return nil, viewparser.PosError(t.NodePosition, "add gothic.Children to the props struct", "stateful component %s renders props.Children but its props struct does not declare gothic.Children", t.Name)
		}
		t.AcceptsChildren = acceptsChildren
		t.RendersChildren = rendersChildren
		expanded, err := viewparser.ExpandTemplateWithProps(t, registry, propsTypesFromMessages(s.app.Messages))
		if err != nil {
			return nil, fmt.Errorf("stateful component %s: %w", t.Name, err)
		}
		if rendersChildren {
			if err := viewparser.ValidateStaticChildContent(expanded.Children); err != nil {
				return nil, fmt.Errorf("stateful component %s: %w", t.Name, err)
			}
		}
		if len(expanded.Children) != 1 {
			return nil, viewparser.PosError(t.NodePosition, "wrap the component in one root element", "stateful component %s must have one root element", t.Name)
		}
		if _, ok := expanded.Children[0].(*viewparser.Element); !ok {
			return nil, viewparser.PosError(t.NodePosition, "use an element as the component root", "stateful component %s root must be an element", t.Name)
		}
		modelJSON, err := zeroModelJSON(s.app.Messages[modelType])
		if err != nil {
			return nil, fmt.Errorf("stateful component %s: %w", t.Name, err)
		}
		name := t.Name
		components = append(components, &generator.Stateful{
			Name:            name,
			GoName:          "__gothic" + viewparserName(name) + "Component",
			ViewName:        "__gothic" + viewparserName(name) + "View",
			MountFunc:       "mount" + viewparserName(name),
			CreateFunc:      "create" + viewparserName(name),
			ModelType:       modelType,
			ModelJSON:       modelJSON,
			PropsType:       propsType,
			Props:           props,
			AcceptsChildren: acceptsChildren,
			RendersChildren: rendersChildren,
			View:            expanded,
			App:             app,
			ModuleURL:       generator.ComponentsModuleURL(s.base),
		})
	}
	return components, nil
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

func readLibraryConfig(dir string) (libraryConfig, bool, error) {
	var cfg libraryConfig
	data, err := os.ReadFile(filepath.Join(dir, "gothic.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, false, nil
		}
		return cfg, false, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, false, fmt.Errorf("%s: %w", filepath.Join(dir, "gothic.json"), err)
	}
	if cfg.Kind != "library" {
		return cfg, false, nil
	}
	return cfg, true, nil
}

func componentDirectives(src []byte) []string {
	var paths []string
	for _, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "//gothic:components") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			paths = append(paths, parts[1])
		}
	}
	return paths
}

func writeArtifacts(out io.Writer, source string, artifacts []Artifact) (int, error) {
	_, _ = fmt.Fprintf(out, "gothic: %s\n", source)
	written := 0
	for _, a := range artifacts {
		changed, err := writeIfChanged(a.Path, a.Data)
		if err != nil {
			return written, err
		}
		if changed {
			written++
			_, _ = fmt.Fprintf(out, "  -> %s\n", a.Path)
		} else {
			_, _ = fmt.Fprintf(out, "  = %s (unchanged)\n", a.Path)
		}
	}
	return written, nil
}

func writeIfChanged(path string, data []byte) (bool, error) {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		return false, nil
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// Generate compiles every plain Go view package under root into JavaScript
// modules and small Go glue files.
func Generate(root string, out io.Writer) error {
	goDirs := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		name := filepath.Base(path)
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(name, "_test.go") && !strings.HasSuffix(name, "_gothic.go") {
			goDirs[filepath.Dir(path)] = true
		}
		return nil
	})
	if err != nil {
		return err
	}
	dirs := make([]string, 0, len(goDirs))
	for dir := range goDirs {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	type pendingGroup struct {
		dir   string
		group artifactGroup
	}
	res := result{}
	var pending []pendingGroup
	for _, dir := range dirs {
		groups, sources, err := compileGoDir(dir)
		if err != nil {
			return err
		}
		for _, group := range groups {
			written, err := writeArtifacts(out, group.source, group.artifacts)
			if err != nil {
				return err
			}
			res.written += written
			pending = append(pending, pendingGroup{dir: dir, group: group})
		}
		res.sources += sources
	}
	emitted := map[string]bool{}
	for _, item := range pending {
		for _, artifact := range item.group.artifacts {
			abs, err := filepath.Abs(artifact.Path)
			if err != nil {
				return err
			}
			emitted[filepath.Clean(abs)] = true
		}
	}
	removed, err := removeStaleArtifacts(root, emitted)
	if err != nil {
		return err
	}
	res.removed = len(removed)
	for _, path := range removed {
		rel := path
		if absRoot, err := filepath.Abs(root); err == nil {
			if r, err := filepath.Rel(absRoot, path); err == nil {
				rel = r
			}
		}
		_, _ = fmt.Fprintf(out, "  - %s (removed)\n", rel)
	}
	// Generate every package before type checking so a package can import
	// generated symbols from another view package in the same module.
	for _, item := range pending {
		if err := typecheck.Dir(item.dir, item.group.app); err != nil {
			return err
		}
	}
	switch {
	case res.sources == 0:
		_, _ = fmt.Fprintf(out, "gothic: no Go view packages found under %s\n", root)
	case res.written == 0 && res.removed == 0:
		_, _ = fmt.Fprintf(out, "gothic: %d view package(s) up to date\n", res.sources)
	case res.removed == 0:
		_, _ = fmt.Fprintf(out, "gothic: wrote %d artifact(s) from %d view package(s)\n", res.written, res.sources)
	default:
		_, _ = fmt.Fprintf(out, "gothic: wrote %d artifact(s), removed %d stale artifact(s) from %d view package(s)\n", res.written, res.removed, res.sources)
	}
	return nil
}

func removeStaleArtifacts(root string, emitted map[string]bool) ([]string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var removed []string
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != absRoot && (d.Name() == ".git" || d.Name() == ".gothic" || d.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || emitted[filepath.Clean(path)] {
			return nil
		}
		name := d.Name()
		generated := false
		switch {
		case name == "gothic-components.json":
			ok, err := isGeneratedManifest(path)
			if err != nil {
				return err
			}
			generated = ok
		case strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".js"):
			ok, err := hasGothicGeneratedHeader(path)
			if err != nil {
				return err
			}
			generated = ok
		}
		if !generated {
			return nil
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		removed = append(removed, path)
		return nil
	})
	return removed, err
}

func hasGothicGeneratedHeader(path string) (bool, error) {
	const prefix = "// Code generated by gothic"
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, len(prefix))
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, err
	}
	return bytes.HasPrefix(buf[:n], []byte(prefix)), nil
}

func isGeneratedManifest(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return false, nil
	}
	for _, key := range []string{"package", "alias", "module", "components"} {
		if _, ok := raw[key]; !ok {
			return false, nil
		}
	}
	return true, nil
}
