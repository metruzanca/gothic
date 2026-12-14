// Package compile turns .gth sources into Go and JavaScript artifacts.
package compile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/metruzanca/gothic/generator"
	"github.com/metruzanca/gothic/generator/appjs"
	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/internal/typecheck"
	viewparser "github.com/metruzanca/gothic/parser"
)

type result struct {
	sources int
	written int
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
	Props     []libraryProp `json:"props"`
}

type libraryProp struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Overlay maps source paths to in-memory contents. Compile checks the overlay
// before reading a file from disk.
type Overlay map[string][]byte

// Artifact is one generated file.
type Artifact struct {
	Path string
	Data []byte
}

type artifactGroup struct {
	source    string
	artifacts []Artifact
	app       *goapp.App
}

func Generate(root string, out io.Writer) error {
	byDir := map[string][]string{}
	goDirs := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".gth") {
			dir := filepath.Dir(path)
			byDir[dir] = append(byDir[dir], path)
			legacy := filepath.Join(dir, strings.TrimSuffix(filepath.Base(path), ".gth")+"_app_gothic.go")
			if _, err := os.Stat(legacy); err == nil {
				_ = os.Remove(legacy)
			}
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

	dirs := make([]string, 0, len(byDir)+len(goDirs))
	seen := map[string]bool{}
	for dir := range byDir {
		dirs = append(dirs, dir)
		seen[dir] = true
	}
	for dir := range goDirs {
		if !seen[dir] {
			dirs = append(dirs, dir)
		}
	}
	sort.Strings(dirs)

	res := result{}
	for _, dir := range dirs {
		var groups []artifactGroup
		var sources int
		if len(byDir[dir]) > 0 {
			groups, sources, err = compileDir(dir, byDir[dir], nil)
		} else {
			groups, sources, err = compileGoDir(dir)
		}
		if err != nil {
			return err
		}
		for _, group := range groups {
			written, err := writeArtifacts(out, group.source, group.artifacts)
			if err != nil {
				return err
			}
			res.written += written
			if err := typecheck.Dir(dir, group.app); err != nil {
				return err
			}
		}
		res.sources += sources
	}
	switch {
	case res.sources == 0:
		_, _ = fmt.Fprintf(out, "gothic: no .gth files found under %s\n", root)
	case res.written == 0:
		_, _ = fmt.Fprintf(out, "gothic: %d source file(s) up to date\n", res.sources)
	default:
		_, _ = fmt.Fprintf(out, "gothic: wrote %d artifact(s) from %d source file(s)\n", res.written, res.sources)
	}
	return nil
}

// CompileDir compiles every .gth file in dir and returns the generated
// artifacts without writing them. Overlay supplies in-memory contents for open
// files keyed by path.
func CompileDir(dir string, overlay Overlay) ([]Artifact, error) {
	dir = filepath.Clean(dir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var paths []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".gth") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		paths = append(paths, path)
		seen[path] = true
	}
	for path := range overlay {
		if filepath.Dir(path) == dir && strings.HasSuffix(path, ".gth") && !seen[path] {
			paths = append(paths, path)
		}
	}
	groups, _, err := compileDir(dir, paths, overlay)
	if err != nil {
		return nil, err
	}
	var artifacts []Artifact
	for _, group := range groups {
		artifacts = append(artifacts, group.artifacts...)
	}
	return artifacts, nil
}

type source struct {
	path    string
	dir     string
	base    string
	src     []byte
	appFile *viewparser.AppFile
	app     *goapp.App
	view    *viewparser.File
}

func readSource(path string, overlay Overlay) ([]byte, error) {
	if overlay != nil {
		if src, ok := overlay[path]; ok {
			return src, nil
		}
	}
	return os.ReadFile(path)
}

func loadSource(path string, overlay Overlay) (*source, error) {
	src, err := readSource(path, overlay)
	if err != nil {
		return nil, err
	}
	s := &source{
		path: path,
		dir:  filepath.Dir(path),
		base: strings.TrimSuffix(filepath.Base(path), ".gth"),
		src:  src,
	}
	appFile, err := viewparser.ParseApp(path, src)
	if err != nil {
		return nil, err
	}
	s.appFile = appFile
	s.view = appFile.View
	if app, err := goapp.ParseSource(path, appFile.GoSource); err == nil {
		s.app = app
	} else if hasAppView(s.view) {
		return nil, err
	}
	return s, nil
}

func propsTypesFromMessages(messages map[string][]goapp.Field) viewparser.PropsTypes {
	out := viewparser.PropsTypes{}
	for name, fields := range messages {
		params := make([]viewparser.Param, len(fields))
		for i, field := range fields {
			params[i] = viewparser.Param{Name: field.Name, Type: field.Type}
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

func hasAppView(f *viewparser.File) bool {
	for _, t := range f.Templates {
		if t.Name == "App" {
			return true
		}
	}
	return false
}

func compileDir(dir string, paths []string, overlay Overlay) ([]artifactGroup, int, error) {
	if cfg, ok, err := readLibraryConfig(dir); err != nil {
		return nil, 0, err
	} else if ok {
		return generateLibraryDir(dir, paths, cfg, overlay)
	}
	sort.Strings(paths)
	sources := make([]*source, 0, len(paths))
	var apps []*source
	for _, path := range paths {
		s, err := loadSource(path, overlay)
		if err != nil {
			return nil, 0, err
		}
		sources = append(sources, s)
		if s.app != nil {
			apps = append(apps, s)
		}
	}
	if len(apps) > 1 {
		return nil, 0, fmt.Errorf("%s: multiple app files found in one directory", dir)
	}
	if len(apps) == 0 {
		return nil, 0, fmt.Errorf("%s: no app file found", dir)
	}

	appSource := apps[0]
	registry := viewparser.ComponentSet{}
	statefulViews, err := addAppComponents(registry, appSource)
	if err != nil {
		return nil, 0, wrapFile(appSource.path, err)
	}

	for _, s := range sources {
		if s == appSource {
			continue
		}
		if s.appFile.Package != appSource.appFile.Package {
			return nil, 0, fmt.Errorf("%s: package %q does not match app package %q", s.path, s.appFile.Package, appSource.appFile.Package)
		}
		if err := packageOnly(s.appFile.GoSource); err != nil {
			return nil, 0, fmt.Errorf("%s: component files may only contain a package clause and views: %w", s.path, err)
		}
		if err := addComponents(registry, s.view); err != nil {
			return nil, 0, wrapFile(s.path, err)
		}
	}

	external, externalPure, externalProps, err := loadExternalComponents(appSource, registry)
	if err != nil {
		return nil, 0, wrapFile(appSource.path, err)
	}
	for _, ext := range external {
		registry[ext.Name] = &viewparser.Template{
			Name:            ext.Name,
			Stateful:        true,
			ParamList:       ext.Props,
			AcceptsChildren: ext.AcceptsChildren,
			RendersChildren: ext.RendersChildren,
		}
	}
	for name, t := range externalPure {
		if _, exists := registry[name]; exists {
			return nil, 0, fmt.Errorf("duplicate component %q", name)
		}
		registry[name] = t
	}
	if err := validateRegistry(registry); err != nil {
		return nil, 0, err
	}
	propsTypes := propsTypesFromMessages(appSource.app.Messages)
	for name, spec := range externalProps {
		propsTypes[name] = spec
	}
	expanded, err := viewparser.ExpandAppWithProps(appSource.view, registry, propsTypes)
	if err != nil {
		return nil, 0, wrapFile(appSource.path, err)
	}
	if err := validateApp(expanded); err != nil {
		return nil, 0, wrapFile(appSource.path, err)
	}
	stateful, err := buildStateful(appSource, statefulViews, registry)
	if err != nil {
		return nil, 0, wrapFile(appSource.path, err)
	}
	stateful = append(stateful, external...)
	propsTypeNames := usedPropsTypes(registry, stateful)
	artifacts, err := generateApp(appSource, expanded, stateful, propsTypeNames)
	if err != nil {
		return nil, 0, err
	}
	return []artifactGroup{{source: appSource.path, artifacts: artifacts, app: appSource.app}}, len(sources), nil
}

func addAppComponents(registry viewparser.ComponentSet, s *source) ([]*viewparser.Template, error) {
	appCount := 0
	var stateful []*viewparser.Template
	for _, t := range s.view.Templates {
		if t.Name == "App" {
			appCount++
			continue
		}
		if len(t.ParamList) > 0 {
			comp := s.app.Components[t.ParamList[0].Type]
			if comp != nil && comp.Init != nil && comp.Update != nil {
				t.Stateful = true
				t.AcceptsChildren = statefulAcceptsChildren(t, s.app.Messages)
				t.RendersChildren = viewparser.MarkChildContent(t)
				if err := addComponent(registry, t); err != nil {
					return nil, err
				}
				stateful = append(stateful, t)
				continue
			}
		}
		if err := addComponent(registry, t); err != nil {
			return nil, err
		}
	}
	if appCount == 0 {
		return nil, fmt.Errorf("no App view found")
	}
	if appCount > 1 {
		return nil, fmt.Errorf("duplicate App view")
	}
	return stateful, nil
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

func addComponents(registry viewparser.ComponentSet, f *viewparser.File) error {
	for _, t := range f.Templates {
		if t.Name == "App" {
			return fmt.Errorf("app view is only allowed in the app file")
		}
		if err := addComponent(registry, t); err != nil {
			return err
		}
	}
	return nil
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
		return fmt.Errorf("app must contain one App view")
	}
	app := f.Templates[0]
	if len(app.ParamList) != 1 {
		return viewparser.PosError(app.NodePosition, "declare exactly one model parameter: view App(model Model)", "App must have exactly one model parameter")
	}
	if len(app.Children) != 1 {
		return viewparser.PosError(app.NodePosition, "wrap the App view in one root element", "App must have exactly one root element")
	}
	if _, ok := app.Children[0].(*viewparser.Element); !ok {
		return viewparser.PosError(app.NodePosition, "use an element as the App root", "App root must be an element")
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
		props = append(props, viewparser.Param{Name: f.Name, Type: f.Type})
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
		if app == nil {
			return nil, viewparser.PosError(t.NodePosition, "add Init and Update methods to the model", "stateful component %s: model %s has no Init/Update", t.Name, modelType)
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

func generateLibraryDir(dir string, paths []string, cfg libraryConfig, overlay Overlay) ([]artifactGroup, int, error) {
	sort.Strings(paths)
	type libFile struct {
		path    string
		prelude []byte
		views   []*viewparser.Template
		app     *goapp.App
	}
	files := make([]libFile, 0, len(paths))
	for _, path := range paths {
		src, err := readSource(path, overlay)
		if err != nil {
			return nil, 0, err
		}
		appFile, err := viewparser.ParseApp(path, src)
		if err != nil {
			return nil, 0, err
		}
		app, err := goapp.ParseComponents(path, appFile.GoSource)
		if err != nil {
			return nil, 0, err
		}
		files = append(files, libFile{path: path, prelude: appFile.GoSource, views: appFile.View.Templates, app: app})
	}

	propsTypes := viewparser.PropsTypes{}
	for _, f := range files {
		for name, fields := range f.app.Messages {
			params := make([]viewparser.Param, len(fields))
			for i, field := range fields {
				params[i] = viewparser.Param{Name: field.Name, Type: field.Type}
			}
			propsTypes[name] = viewparser.PropsType{Name: name, Fields: params}
		}
	}

	pure := viewparser.ComponentSet{}
	type statefulView struct {
		t    *viewparser.Template
		app  *goapp.App
		file string
	}
	var statefulViews []statefulView
	for _, f := range files {
		for _, t := range f.views {
			var app *goapp.App
			if len(t.ParamList) > 0 {
				for _, candidate := range files {
					if candidate.app.Components[t.ParamList[0].Type] != nil {
						app = candidate.app
						break
					}
				}
			}
			if app == nil {
				if _, exists := pure[t.Name]; exists {
					return nil, 0, fmt.Errorf("duplicate library component %q", t.Name)
				}
				if len(t.Children) != 1 {
					return nil, 0, fmt.Errorf("library component %s must have one root element", t.Name)
				}
				pure[t.Name] = t
				continue
			}
			statefulViews = append(statefulViews, statefulView{t: t, app: app, file: f.path})
		}
	}

	for _, sv := range statefulViews {
		sv.t.AcceptsChildren = statefulAcceptsChildren(sv.t, sv.app.Messages)
		sv.t.RendersChildren = viewparser.MarkChildContent(sv.t)
	}
	stateful := make([]*generator.Stateful, 0, len(statefulViews))
	seenStateful := map[string]bool{}
	for _, sv := range statefulViews {
		t := sv.t
		if seenStateful[t.Name] {
			return nil, 0, fmt.Errorf("duplicate library component %q", t.Name)
		}
		seenStateful[t.Name] = true
		if _, exists := pure[t.Name]; exists {
			return nil, 0, fmt.Errorf("library component %q is both pure and stateful", t.Name)
		}
		comp := sv.app.Components[t.ParamList[0].Type]
		if comp.Init == nil || comp.Update == nil {
			return nil, 0, fmt.Errorf("library component %s: model %s needs Init and Update", t.Name, t.ParamList[0].Type)
		}
		compApp := sv.app.ComponentApp(t.ParamList[0].Type)
		modelJSON, err := zeroModelJSON(sv.app.Messages[t.ParamList[0].Type])
		if err != nil {
			return nil, 0, fmt.Errorf("library component %s: %w", t.Name, err)
		}
		propsType, props, acceptsChildren, err := statefulProps(t, sv.app.Messages)
		if err != nil {
			return nil, 0, err
		}
		if err := validateComponentLoad(t, compApp, propsType); err != nil {
			return nil, 0, err
		}
		rendersChildren := viewparser.MarkChildContent(t)
		if acceptsChildren && !rendersChildren {
			return nil, 0, fmt.Errorf("library component %s declares gothic.Children; render { props.Children } in its view", t.Name)
		}
		if rendersChildren && !acceptsChildren {
			return nil, 0, fmt.Errorf("library component %s renders props.Children but its props struct does not declare gothic.Children", t.Name)
		}
		t.AcceptsChildren = acceptsChildren
		t.RendersChildren = rendersChildren
		expanded, err := viewparser.ExpandTemplateWithProps(t, pure, propsTypes)
		if err != nil {
			return nil, 0, fmt.Errorf("library component %s: %w", t.Name, err)
		}
		if rendersChildren {
			if err := viewparser.ValidateStaticChildContent(expanded.Children); err != nil {
				return nil, 0, fmt.Errorf("library component %s: %w", t.Name, err)
			}
		}
		if len(expanded.Children) != 1 {
			return nil, 0, fmt.Errorf("library component %s must have one root element", t.Name)
		}
		if _, ok := expanded.Children[0].(*viewparser.Element); !ok {
			return nil, 0, fmt.Errorf("library component %s root must be an element", t.Name)
		}
		name := t.Name
		stateful = append(stateful, &generator.Stateful{
			Name:            name,
			GoName:          name,
			ViewName:        "__gothic" + viewparserName(name) + "View",
			MountFunc:       "mount" + viewparserName(name),
			CreateFunc:      "create" + viewparserName(name),
			ModelType:       t.ParamList[0].Type,
			ModelJSON:       modelJSON,
			PropsType:       propsType,
			Props:           props,
			AcceptsChildren: acceptsChildren,
			RendersChildren: rendersChildren,
			View:            expanded,
			App:             compApp,
			ModuleURL:       cfg.ModuleURL,
		})
	}

	var preludes [][]byte
	for _, f := range files {
		preludes = append(preludes, f.prelude)
	}

	goSrc, err := generator.GenerateLibrary(generator.LibraryOptions{
		FileName:   filepath.Join(dir, "library.gth"),
		Package:    "",
		ModuleFile: cfg.ModuleFile,
		ModuleURL:  cfg.ModuleURL,
		Preludes:   preludes,
		Stateful:   stateful,
	})
	if err != nil {
		return nil, 0, err
	}
	jsSrc, err := appjs.GenerateComponents(stateful, appjs.Options{
		FileName:    filepath.Join(dir, "library.gth"),
		RuntimeURL:  "../runtime.js",
		AllStateful: stateful,
		PropsTypes:  usedPropsTypes(pure, stateful),
	})
	if err != nil {
		return nil, 0, err
	}
	manifest := libraryManifest{Package: cfg.Package, Alias: cfg.Alias, Module: cfg.ModuleURL}
	for _, comp := range stateful {
		props := make([]libraryProp, len(comp.Props))
		for i, p := range comp.Props {
			props[i] = libraryProp{Name: p.Name, Type: p.Type}
		}
		manifest.Components = append(manifest.Components, libraryComponent{
			Name: comp.Name, Go: comp.GoName, Mount: comp.MountFunc, Create: comp.CreateFunc,
			PropsType: comp.PropsType, Children: comp.RendersChildren, Props: props,
		})
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, 0, err
	}
	manifestBytes = append(manifestBytes, '\n')
	artifacts := []Artifact{
		{Path: filepath.Join(dir, cfg.GoFile), Data: goSrc},
		{Path: filepath.Join(dir, cfg.ModuleFile), Data: jsSrc},
		{Path: filepath.Join(dir, cfg.Manifest), Data: manifestBytes},
	}
	return []artifactGroup{{source: filepath.Join(dir, "library.gth"), artifacts: artifacts}}, len(paths), nil
}

func loadExternalComponents(s *source, appRegistry viewparser.ComponentSet) ([]*generator.Stateful, viewparser.ComponentSet, viewparser.PropsTypes, error) {
	paths := componentDirectives(s.src)
	var out []*generator.Stateful
	pure := viewparser.ComponentSet{}
	propsTypes := viewparser.PropsTypes{}
	for _, path := range paths {
		cmd := exec.Command("go", "list", "-f", "{{.Dir}}", path)
		cmd.Dir = s.dir
		data, err := cmd.Output()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("resolve component package %s: %w", path, err)
		}
		pkgDir := strings.TrimSpace(string(data))
		manifestData, err := os.ReadFile(filepath.Join(pkgDir, "gothic-components.json"))
		if err != nil {
			return nil, nil, nil, fmt.Errorf("read component manifest for %s: %w", path, err)
		}
		var manifest libraryManifest
		if err := json.Unmarshal(manifestData, &manifest); err != nil {
			return nil, nil, nil, fmt.Errorf("parse component manifest for %s: %w", path, err)
		}
		if manifest.Alias == "" {
			return nil, nil, nil, fmt.Errorf("component package %s: missing alias in manifest", path)
		}
		statefulNames := map[string]bool{}
		for _, comp := range manifest.Components {
			statefulNames[comp.Name] = true
			props := make([]viewparser.Param, len(comp.Props))
			for i, p := range comp.Props {
				props[i] = viewparser.Param{Name: p.Name, Type: p.Type}
			}
			out = append(out, &generator.Stateful{
				Name:            manifest.Alias + "." + comp.Name,
				GoName:          comp.Go,
				MountFunc:       comp.Mount,
				CreateFunc:      comp.Create,
				PropsType:       comp.PropsType,
				Props:           props,
				AcceptsChildren: comp.Children,
				RendersChildren: comp.Children,
				External:        true,
				ImportAlias:     manifest.Alias,
				ImportPath:      manifest.Package,
				ModuleURL:       manifest.Module,
			})
		}

		entries, err := os.ReadDir(pkgDir)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("read component package %s: %w", path, err)
		}
		type pureFile struct {
			path    string
			appFile *viewparser.AppFile
			app     *goapp.App
		}
		var pureFiles []pureFile
		pkgProps := viewparser.PropsTypes{}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".gth") {
				continue
			}
			file := filepath.Join(pkgDir, entry.Name())
			src, err := os.ReadFile(file)
			if err != nil {
				return nil, nil, nil, err
			}
			appFile, err := viewparser.ParseApp(file, src)
			if err != nil {
				return nil, nil, nil, err
			}
			app, err := goapp.ParseComponents(file, appFile.GoSource)
			if err != nil {
				return nil, nil, nil, err
			}
			pureFiles = append(pureFiles, pureFile{path: file, appFile: appFile, app: app})
			for name, fields := range app.Messages {
				params := make([]viewparser.Param, len(fields))
				for i, field := range fields {
					params[i] = viewparser.Param{Name: field.Name, Type: field.Type}
				}
				pkgProps[name] = viewparser.PropsType{Name: name, Fields: params}
			}
		}
		for _, f := range pureFiles {
			for _, t := range f.appFile.View.Templates {
				if statefulNames[t.Name] {
					continue
				}
				for _, p := range t.ParamList {
					if p.Name == "emit" {
						return nil, nil, nil, fmt.Errorf("component %s: prop %q is reserved", t.Name, p.Name)
					}
				}
				if len(t.ParamList) == 1 && t.ParamList[0].Name == "props" {
					if spec, ok := pkgProps[t.ParamList[0].Type]; ok {
						qualified := manifest.Alias + "." + t.ParamList[0].Type
						t.ParamList[0].Type = qualified
						pkgProps[qualified] = viewparser.PropsType{Name: qualified, Fields: spec.Fields}
					}
				}
				name := manifest.Alias + "." + t.Name
				if _, exists := pure[name]; exists {
					return nil, nil, nil, fmt.Errorf("duplicate component %q", name)
				}
				pure[name] = t
			}
		}
		for name, spec := range pkgProps {
			propsTypes[name] = spec
		}
	}
	return out, pure, propsTypes, nil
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

func generateApp(s *source, expanded *viewparser.File, stateful []*generator.Stateful, propsTypes map[string]bool) ([]Artifact, error) {
	goSrc, err := generator.GenerateSingle(expanded, s.app, generator.Options{
		FileName:   s.path,
		ModuleBase: s.base,
		App:        s.app,
		Stateful:   stateful,
	})
	if err != nil {
		return nil, err
	}
	jsSrc, err := appjs.Generate(expanded, s.app, appjs.Options{
		FileName:            s.path,
		RuntimeURL:          "../runtime.js",
		Stateful:            stateful,
		ComponentsModuleURL: generator.ComponentsModuleURL(s.base),
		PropsTypes:          propsTypes,
	})
	if err != nil {
		return nil, err
	}
	artifacts := []Artifact{
		{Path: filepath.Join(s.dir, s.base+"_gothic.go"), Data: goSrc},
		{Path: filepath.Join(s.dir, s.base+"_gothic.js"), Data: jsSrc},
	}
	localStateful := make([]*generator.Stateful, 0, len(stateful))
	for _, comp := range stateful {
		if !comp.External {
			localStateful = append(localStateful, comp)
		}
	}
	if len(localStateful) > 0 {
		procedureNames := make(map[string]bool, len(s.app.Procedures))
		for _, p := range s.app.Procedures {
			procedureNames[p.Name] = true
		}
		compSrc, err := appjs.GenerateComponents(localStateful, appjs.Options{
			FileName:       s.path,
			RuntimeURL:     "../runtime.js",
			Stateful:       stateful,
			AllStateful:    stateful,
			ProcedureNames: procedureNames,
			PropsTypes:     propsTypes,
		})
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, Artifact{Path: filepath.Join(s.dir, generator.ComponentsModuleFileName(s.base)), Data: compSrc})
	}
	return artifacts, nil
}

func packageOnly(src []byte) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "prelude.go", src, 0)
	if err != nil {
		return err
	}
	if len(f.Imports) > 0 || len(f.Decls) > 0 {
		return fmt.Errorf("found declarations before the first view")
	}
	return nil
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
