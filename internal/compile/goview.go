package compile

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/metruzanca/gothic/generator"
	"github.com/metruzanca/gothic/generator/appjs"
	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/internal/goview"
	viewparser "github.com/metruzanca/gothic/parser"
)

func compileGoDir(dir string) ([]artifactGroup, int, error) {
	if cfg, ok, err := readLibraryConfig(dir); err != nil {
		return nil, 0, err
	} else if ok {
		groups, n, err := compileGoLibraryDir(dir, cfg)
		return groups, n, err
	}
	translated, err := goview.LoadDir(dir)
	if err != nil {
		if errors.Is(err, goview.ErrNoViews) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	app, err := parseGoPackageDecls(translated, true)
	if err != nil {
		return nil, 0, err
	}
	base := strings.TrimSuffix(filepath.Base(translated.AppFile.Path), ".go")
	s := &source{path: translated.AppFile.Path, dir: dir, base: base, app: app}

	registry := viewparser.ComponentSet{}
	var statefulViews []*viewparser.Template
	for _, t := range translated.Components {
		if isStatefulTemplate(t, app) {
			t.Stateful = true
			t.AcceptsChildren = statefulAcceptsChildren(t, app.Messages)
			t.RendersChildren = viewparser.MarkChildContent(t)
			statefulViews = append(statefulViews, t)
		}
		if err := addComponent(registry, t); err != nil {
			return nil, 0, err
		}
	}

	componentSrc, err := os.ReadFile(translated.AppFile.Path)
	if err != nil {
		return nil, 0, err
	}
	external, externalPure, externalProps, err := loadExternalGoComponents(s, componentSrc, registry)
	if err != nil {
		return nil, 0, wrapFile(translated.AppFile.Path, err)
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
	propsTypes := propsTypesFromMessages(app.Messages)
	for name, spec := range externalProps {
		propsTypes[name] = spec
	}
	appView := &viewparser.File{
		Package:   app.Package,
		Templates: []*viewparser.Template{translated.App},
	}
	expanded, err := viewparser.ExpandAppWithProps(appView, registry, propsTypes)
	if err != nil {
		return nil, 0, wrapFile(translated.AppFile.Path, err)
	}
	if err := validateApp(expanded); err != nil {
		return nil, 0, wrapFile(translated.AppFile.Path, err)
	}
	stateful, err := buildStateful(s, statefulViews, registry)
	if err != nil {
		return nil, 0, err
	}
	stateful = append(stateful, external...)
	propsTypeNames := usedPropsTypes(registry, stateful)
	externalCalls, externalTypes, err := loadExternalCalls(dir)
	if err != nil {
		return nil, 0, err
	}
	jsSrc, err := appjs.Generate(expanded, app, appjs.Options{
		FileName:            translated.AppFile.Path,
		RuntimeURL:          "../runtime.js",
		Stateful:            stateful,
		ComponentsModuleURL: generator.ComponentsModuleURL(base),
		PropsTypes:          propsTypeNames,
		ExternalCalls:       externalCalls,
		ExternalTypes:       externalTypes,
	})
	if err != nil {
		return nil, 0, err
	}
	artifacts := []Artifact{
		{Path: filepath.Join(dir, base+"_gothic.js"), Data: jsSrc},
	}
	localStateful := localStatefulComponents(stateful)
	if len(localStateful) > 0 {
		procedureNames := make(map[string]bool, len(app.Procedures))
		for _, p := range app.Procedures {
			procedureNames[p.Name] = true
		}
		compSrc, err := appjs.GenerateComponents(localStateful, appjs.Options{
			FileName:       translated.AppFile.Path,
			RuntimeURL:     "../runtime.js",
			Stateful:       stateful,
			AllStateful:    stateful,
			ProcedureNames: procedureNames,
			PropsTypes:     propsTypeNames,
		})
		if err != nil {
			return nil, 0, err
		}
		artifacts = append(artifacts, Artifact{Path: filepath.Join(dir, generator.ComponentsModuleFileName(base)), Data: compSrc})
	}
	goSrc, err := generator.GenerateGlue(generator.GlueOptions{
		FileName:   translated.AppFile.Path,
		Package:    app.Package,
		ModuleBase: base,
		App:        app,
		Stateful:   stateful,
	})
	if err != nil {
		return nil, 0, err
	}
	artifacts = append(artifacts, Artifact{Path: filepath.Join(dir, base+"_gothic.go"), Data: goSrc})
	return []artifactGroup{{source: translated.AppFile.Path, artifacts: artifacts, app: app}}, 1, nil
}

func localStatefulComponents(all []*generator.Stateful) []*generator.Stateful {
	var out []*generator.Stateful
	for _, comp := range all {
		if !comp.External {
			out = append(out, comp)
		}
	}
	return out
}

func isStatefulTemplate(t *viewparser.Template, app *goapp.App) bool {
	return t.Stateful
}

func parseGoPackageDecls(res *goview.Result, requireModel bool) (*goapp.App, error) {
	primary := (*goview.File)(nil)
	if requireModel {
		for _, f := range res.Files {
			for _, decl := range f.AST.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range gen.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if ok && ts.Name.Name == "Model" {
						primary = f
					}
				}
			}
			if primary != nil {
				break
			}
		}
	}
	if primary == nil {
		if res.AppFile != nil {
			primary = res.AppFile
		} else if len(res.Files) > 0 {
			primary = res.Files[0]
		}
	}
	if primary == nil {
		return nil, goview.ErrNoViews
	}
	var app *goapp.App
	var err error
	if requireModel {
		app, err = goapp.ParseSource(primary.Path, primary.Src)
	} else {
		app, err = goapp.ParseComponents(primary.Path, primary.Src)
	}
	if err != nil {
		return nil, err
	}
	for _, f := range res.Files {
		if f == primary {
			continue
		}
		other, err := goapp.ParseComponents(f.Path, f.Src)
		if err != nil {
			return nil, err
		}
		app.Merge(other)
	}
	return app, nil
}

func loadExternalGoComponents(s *source, appSrc []byte, registry viewparser.ComponentSet) ([]*generator.Stateful, viewparser.ComponentSet, viewparser.PropsTypes, error) {
	paths := componentDirectives(appSrc)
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
		statefulNames := map[string]bool{}
		for _, comp := range manifest.Components {
			statefulNames[comp.Name] = true
			props := make([]viewparser.Param, len(comp.Props))
			for i, p := range comp.Props {
				props[i] = viewparser.Param{Name: p.Name, Type: p.Type, Optional: p.Optional}
			}
			args := make([]viewparser.Param, len(comp.Args))
			for i, p := range comp.Args {
				args[i] = viewparser.Param{Name: p.Name, Type: p.Type, Optional: p.Optional}
			}
			out = append(out, &generator.Stateful{
				Name:            manifest.Alias + "." + comp.Name,
				GoName:          comp.Go,
				MountFunc:       comp.Mount,
				CreateFunc:      comp.Create,
				PropsType:       comp.PropsType,
				Args:            args,
				Props:           props,
				AcceptsChildren: comp.Children,
				RendersChildren: comp.Children,
				External:        true,
				ImportAlias:     manifest.Alias,
				ImportPath:      manifest.Package,
				ModuleURL:       manifest.Module,
			})
		}
		lib, err := goview.LoadPackage(pkgDir)
		if err != nil {
			if errors.Is(err, goview.ErrNoViews) {
				continue
			}
			return nil, nil, nil, fmt.Errorf("load component package %s: %w", path, err)
		}
		pkgApp, err := parseGoPackageDecls(lib, false)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, t := range lib.Components {
			if statefulNames[t.Name] || isStatefulTemplate(t, pkgApp) {
				continue
			}
			propsIdx := -1
			for i := len(t.ParamList) - 1; i >= 0; i-- {
				if t.ParamList[i].Name == "props" {
					propsIdx = i
					break
				}
			}
			if propsIdx >= 0 {
				if spec, ok := pkgApp.Messages[t.ParamList[propsIdx].Type]; ok {
					orig := t.ParamList[propsIdx].Type
					qualified := manifest.Alias + "." + orig
					t.ParamList[propsIdx].Type = qualified
					fields := make([]viewparser.Param, len(spec))
					for i, field := range spec {
						fields[i] = viewparser.Param{Name: field.Name, Type: field.Type, Optional: field.Optional}
					}
					propsTypes[qualified] = viewparser.PropsType{Name: qualified, Fields: fields}
				}
			}
			name := manifest.Alias + "." + t.Name
			t.Name = name
			if _, exists := pure[name]; exists {
				return nil, nil, nil, fmt.Errorf("duplicate component %q", name)
			}
			pure[name] = t
		}
	}
	return out, pure, propsTypes, nil
}

func compileGoLibraryDir(dir string, cfg libraryConfig) ([]artifactGroup, int, error) {
	translated, err := goview.LoadPackage(dir)
	if err != nil {
		if errors.Is(err, goview.ErrNoViews) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	app, err := parseGoPackageDecls(translated, false)
	if err != nil {
		return nil, 0, err
	}
	propsTypes := propsTypesFromMessages(app.Messages)
	pure := viewparser.ComponentSet{}
	var statefulViews []*viewparser.Template
	for _, t := range translated.Components {
		if isStatefulTemplate(t, app) {
			t.Stateful = true
			t.AcceptsChildren = statefulAcceptsChildren(t, app.Messages)
			t.RendersChildren = viewparser.MarkChildContent(t)
			statefulViews = append(statefulViews, t)
		} else {
			if err := addComponent(pure, t); err != nil {
				return nil, 0, err
			}
		}
	}
	var stateful []*generator.Stateful
	for _, t := range statefulViews {
		modelType := t.ParamList[0].Type
		compApp := app.ComponentApp(modelType)
		if compApp == nil || compApp.Update == nil {
			return nil, 0, viewparser.PosError(t.NodePosition, "add an Update method to the model", "stateful component %s: model %s has no Update", t.Name, modelType)
		}
		propsType, props, acceptsChildren, err := statefulProps(t, app.Messages)
		if err != nil {
			return nil, 0, err
		}
		if err := validateComponentLoad(t, compApp, propsType); err != nil {
			return nil, 0, err
		}
		rendersChildren := viewparser.MarkChildContent(t)
		if acceptsChildren && !rendersChildren {
			return nil, 0, fmt.Errorf("library component %s declares children but does not render html.Slot", t.Name)
		}
		if rendersChildren && !acceptsChildren {
			return nil, 0, fmt.Errorf("library component %s renders html.Slot but props do not declare gothic.Children", t.Name)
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
			return nil, 0, viewparser.PosError(t.NodePosition, "wrap the component in one root element", "stateful component %s must have one root element", t.Name)
		}
		if _, ok := expanded.Children[0].(*viewparser.Element); !ok {
			return nil, 0, viewparser.PosError(t.NodePosition, "use an element as the component root", "stateful component %s root must be an element", t.Name)
		}
		modelJSON, err := zeroModelJSON(app.Messages[modelType])
		if err != nil {
			return nil, 0, fmt.Errorf("library component %s: %w", t.Name, err)
		}
		name := t.Name
		stateful = append(stateful, &generator.Stateful{
			Name:            name,
			GoName:          name,
			ViewName:        "__gothic" + viewparserName(name) + "View",
			MountFunc:       "mount" + viewparserName(name),
			CreateFunc:      "create" + viewparserName(name),
			ModelType:       modelType,
			ModelJSON:       modelJSON,
			PropsType:       propsType,
			Args:            componentConstructorArgs(translated, name),
			Props:           props,
			AcceptsChildren: acceptsChildren,
			RendersChildren: rendersChildren,
			View:            expanded,
			App:             compApp,
			ModuleURL:       cfg.ModuleURL,
		})
	}
	jsSrc, err := appjs.GenerateComponents(stateful, appjs.Options{
		FileName:    filepath.Join(dir, "library.go"),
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
			props[i] = libraryProp{Name: p.Name, Type: p.Type, Optional: p.Optional}
		}
		args := make([]libraryProp, len(comp.Args))
		for i, p := range comp.Args {
			args[i] = libraryProp{Name: p.Name, Type: p.Type, Optional: p.Optional}
		}
		manifest.Components = append(manifest.Components, libraryComponent{
			Name: comp.Name, Go: comp.GoName, Mount: comp.MountFunc, Create: comp.CreateFunc,
			PropsType: comp.PropsType, Children: comp.RendersChildren, Args: args, Props: props,
		})
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, 0, err
	}
	manifestBytes = append(manifestBytes, '\n')
	goSrc, err := generator.GenerateLibraryGlue(generator.LibraryGlueOptions{
		FileName:   filepath.Join(dir, cfg.GoFile),
		Package:    app.Package,
		ModuleFile: cfg.ModuleFile,
		ModuleURL:  cfg.ModuleURL,
		EmbedName:  cfg.Alias + "ComponentsJS",
	})
	if err != nil {
		return nil, 0, err
	}
	artifacts := []Artifact{
		{Path: filepath.Join(dir, cfg.GoFile), Data: goSrc},
		{Path: filepath.Join(dir, cfg.ModuleFile), Data: jsSrc},
		{Path: filepath.Join(dir, cfg.Manifest), Data: manifestBytes},
	}
	return []artifactGroup{{source: filepath.Join(dir, "library.go"), artifacts: artifacts}}, 1, nil
}

// componentConstructorArgs returns the leading parameters of a library
// component constructor before its props parameter.
func componentConstructorArgs(res *goview.Result, name string) []viewparser.Param {
	for _, file := range res.Files {
		for _, decl := range file.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != name || fn.Type.Params == nil {
				continue
			}
			var fields []viewparser.Param
			for _, field := range fn.Type.Params.List {
				if _, ok := field.Type.(*ast.Ellipsis); ok {
					continue
				}
				typ := simpleTypeText(field.Type)
				for _, ident := range field.Names {
					fields = append(fields, viewparser.Param{Name: ident.Name, Type: typ})
				}
			}
			if len(fields) == 0 {
				return nil
			}
			// The props parameter is the final named parameter.
			if fields[len(fields)-1].Name == "props" {
				return fields[:len(fields)-1]
			}
			return nil
		}
	}
	return nil
}

func simpleTypeText(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + simpleTypeText(t.X)
	case *ast.SelectorExpr:
		return simpleTypeText(t.X) + "." + t.Sel.Name
	case *ast.ArrayType:
		return "[]" + simpleTypeText(t.Elt)
	}
	return "any"
}
