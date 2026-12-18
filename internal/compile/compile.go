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
	"github.com/metruzanca/gothic/internal/analysis"
	statefulpkg "github.com/metruzanca/gothic/internal/stateful"
	"github.com/metruzanca/gothic/internal/typecheck"
	viewparser "github.com/metruzanca/gothic/parser"
)

// Options controls artifact generation.
type Options struct {
	// NoMinify writes readable JavaScript instead of minified JavaScript.
	NoMinify bool
}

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

func buildStateful(s *source, views []*viewparser.Template, registry viewparser.ComponentSet) ([]*statefulpkg.Stateful, error) {
	components := make([]*statefulpkg.Stateful, 0, len(views))
	for _, t := range views {
		comp, err := statefulpkg.Build(s.app, t, statefulpkg.Options{
			Components: registry,
			ModuleURL:  generator.ComponentsModuleURL(s.base),
		})
		if err != nil {
			return nil, err
		}
		components = append(components, comp)
	}
	return components, nil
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
// modules and small Go glue files. Generated JavaScript is minified unless
// opts disables minification.
func Generate(root string, out io.Writer, opts Options) error {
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
	loader := analysis.NewLoader()
	res := result{}
	var pending []pendingGroup
	for _, dir := range dirs {
		groups, sources, err := compileGoDir(dir, loader, opts)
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
