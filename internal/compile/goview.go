package compile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/metruzanca/gothic/generator"
	"github.com/metruzanca/gothic/generator/appjs"
	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/internal/goview"
	viewparser "github.com/metruzanca/gothic/parser"
)

func compileGoDir(dir string) ([]artifactGroup, int, error) {
	translated, err := goview.LoadDir(dir)
	if err != nil {
		if errors.Is(err, goview.ErrNoViews) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	src, err := os.ReadFile(translated.AppFile.Path)
	if err != nil {
		return nil, 0, err
	}
	app, err := goapp.ParseSource(translated.AppFile.Path, src)
	if err != nil {
		return nil, 0, err
	}
	registry := viewparser.ComponentSet{}
	for _, t := range translated.Components {
		if _, exists := registry[t.Name]; exists {
			return nil, 0, errors.New("duplicate component " + t.Name)
		}
		registry[t.Name] = t
	}
	propsTypes := propsTypesFromMessages(app.Messages)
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
	propsTypeNames := usedPropsTypes(registry, nil)
	base := strings.TrimSuffix(filepath.Base(translated.AppFile.Path), ".go")
	jsSrc, err := appjs.Generate(expanded, app, appjs.Options{
		FileName:   translated.AppFile.Path,
		RuntimeURL: "../runtime.js",
		PropsTypes: propsTypeNames,
	})
	if err != nil {
		return nil, 0, err
	}
	goSrc, err := generator.GenerateGlue(generator.GlueOptions{
		FileName:   translated.AppFile.Path,
		Package:    app.Package,
		ModuleBase: base,
		App:        app,
	})
	if err != nil {
		return nil, 0, err
	}
	artifacts := []Artifact{
		{Path: filepath.Join(dir, base+"_gothic.go"), Data: goSrc},
		{Path: filepath.Join(dir, base+"_gothic.js"), Data: jsSrc},
	}
	return []artifactGroup{{source: translated.AppFile.Path, artifacts: artifacts, app: app}}, 1, nil
}
