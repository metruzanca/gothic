// Package goview translates plain Go view functions into gothic's parser
// templates so the JavaScript compiler can consume them. Server rendering runs
// the original Go functions directly.
package goview

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"

	"github.com/metruzanca/gothic/internal/analysis"
	"github.com/metruzanca/gothic/internal/attribute"
	"github.com/metruzanca/gothic/parser"
)

// ErrNoViews reports that a Go package has no view functions.
var ErrNoViews = errors.New("no view functions")

const (
	gothicImport = "github.com/metruzanca/gothic"
	htmlImport   = "github.com/metruzanca/gothic/html"
	attrImport   = "github.com/metruzanca/gothic/html/attr"
	eventImport  = "github.com/metruzanca/gothic/html/event"
)

// htmlNames are the exported helpers in the html package. They let a dot
// import resolve bare calls like Div(...) as html calls instead of component
// calls.
var htmlNames = map[string]bool{
	"Div": true, "Section": true, "Header": true, "Footer": true, "Ul": true,
	"Li": true, "P": true, "Span": true, "Strong": true, "H1": true,
	"Label": true, "A": true, "Button": true, "Input": true, "Textarea": true,
	"Select": true, "Option": true, "Form": true, "Details": true, "Summary": true, "Dialog": true,
	"Dl": true, "Dt": true, "Dd": true, "Br": true, "Main": true, "Article": true,
	"Nav": true, "Aside": true, "H2": true, "H3": true, "H4": true, "Img": true,
	"Ol": true, "Pre": true, "Code": true, "Em": true, "Blockquote": true,
	"Hr": true, "Table": true, "Thead": true, "Tbody": true, "Tr": true,
	"Th": true, "Td": true, "Static": true, "Children": true, "Group": true,
	"Slot": true, "Text": true, "Island": true,
	"IslandProps": true, "IslandNamed": true, "IslandPropsNamed": true, "Raw": true,
	"If": true, "For": true, "Keyed": true, "Emit": true, "Tag": true,
}

// attrNames are the exported helpers in the html/attr package.
var attrNames = map[string]bool{
	"Class": true, "ClassIf": true, "Attr": true, "Bind": true,
	"Value": true, "Checked": true, "Focus": true, "Scroll": true,
	"Route": true, "Visit": true, "Spread": true, "Popover": true, "Dialog": true, "Roving": true,
}

// eventNames are the exported helpers in the html/event package.
var eventNames = map[string]bool{
	"OnClick": true, "OnEnter": true, "OnEscape": true, "OnBlur": true,
	"OnDblClick": true, "OnFocus": true, "OnKeyNav": true, "OnKeyNavFunc": true, "OnSubmit": true,
	"OnScroll": true, "OnMouseEnter": true, "OnMouseLeave": true, "OnMouseDown": true,
	"OnChange": true, "OnChangeMsg": true, "OnInput": true, "OnInputMsg": true,
	"On": true, "OnFunc": true,
	"EventKey": true, "EventTargetValue": true, "EventTargetChecked": true,
	"EventTargetScrollTop": true, "EventNewState": true,
}

// File is one parsed Go source file.
type File struct {
	Path        string
	Src         []byte
	AST         *ast.File
	Fset        *token.FileSet
	GothicAlias string
	HTMLAlias   string
	EventAlias  string
	Imports     map[string]string
	DotImports  map[string]bool
	Analysis    *analysis.Package
	Resolver    *analysis.Resolver
}

// Result is the translated view package.
type Result struct {
	App        *parser.Template
	AppFile    *File
	Components []*parser.Template
	Files      []*File
	Templates  map[string]*parser.Template
	Analysis   *analysis.Package
	Resolver   *analysis.Resolver
}

type viewFunc struct {
	name     string
	decl     *ast.FuncDecl
	file     *File
	stateful bool
	root     bool
}

// LoadPackage translates every view in the Go package in dir. Model.View is the
// root view; pure and stateful components are optional.
func LoadPackage(dir string) (*Result, error) {
	return LoadPackageWithLoader(dir, analysis.NewLoader())
}

// LoadPackageWithLoader translates a package using a shared analysis loader.
func LoadPackageWithLoader(dir string, loader *analysis.Loader) (*Result, error) {
	pkg, err := loader.LoadDir(dir)
	if err != nil {
		if errors.Is(err, analysis.ErrNoGoFiles) {
			return nil, ErrNoViews
		}
		return nil, err
	}
	var files []*File
	for _, f := range pkg.Files {
		file := &File{
			Path:       f.Path,
			Src:        f.Src,
			AST:        f.AST,
			Fset:       pkg.Fset,
			Imports:    f.Imports,
			DotImports: f.DotImports,
			Analysis:   pkg,
			Resolver:   pkg.Resolver(),
		}
		for alias, path := range f.Imports {
			switch path {
			case gothicImport:
				file.GothicAlias = alias
			case htmlImport:
				file.HTMLAlias = alias
			case eventImport:
				file.EventAlias = alias
			}
		}
		if f.DotImports[gothicImport] && file.GothicAlias == "" {
			file.GothicAlias = "."
		}
		if f.DotImports[htmlImport] && file.HTMLAlias == "" {
			file.HTMLAlias = "."
		}
		if f.DotImports[eventImport] && file.EventAlias == "" {
			file.EventAlias = "."
		}
		files = append(files, file)
	}

	res := &Result{Files: files, Templates: map[string]*parser.Template{}, Analysis: pkg, Resolver: pkg.Resolver()}
	constructorNames := map[string]string{}
	for _, file := range files {
		for _, decl := range file.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || file.HTMLAlias == "" {
				continue
			}
			if model, name := islandConstructor(fn, file); model != "" {
				constructorNames[model] = name
			}
		}
	}
	var views []viewFunc
	for _, file := range files {
		for _, decl := range file.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || file.GothicAlias == "" {
				continue
			}
			if !returnsGothicComponent(fn, file) {
				continue
			}
			if fn.Recv != nil {
				recv := receiverTypeName(fn.Recv)
				if recv == "" || fn.Name.Name != "View" {
					continue
				}
				if recv == "Model" {
					views = append(views, viewFunc{name: "App", decl: fn, file: file, stateful: true, root: true})
					continue
				}
				name := constructorNames[recv]
				if name == "" {
					name = strings.TrimSuffix(recv, "Model")
				}
				views = append(views, viewFunc{name: name, decl: fn, file: file, stateful: true})
				continue
			}
			if isIslandConstructor(fn, file) || !looksLikeView(fn, file) {
				continue
			}
			if fn.Name.Name == "App" {
				return nil, fmt.Errorf("%s: define Model.View instead of a top-level App view", file.Path)
			}
			views = append(views, viewFunc{name: fn.Name.Name, decl: fn, file: file})
		}
	}
	if len(views) == 0 {
		return nil, ErrNoViews
	}
	for _, vf := range views {
		tr := &translator{file: vf.file}
		t, err := tr.translateTemplate(vf.name, vf.decl, vf.stateful)
		if err != nil {
			return nil, err
		}
		if vf.root {
			if res.App != nil {
				return nil, fmt.Errorf("%s: duplicate Model.View", vf.file.Path)
			}
			res.App = t
			res.AppFile = vf.file
		} else {
			res.Components = append(res.Components, t)
		}
		if _, exists := res.Templates[t.Name]; exists {
			return nil, fmt.Errorf("%s: duplicate view %s", vf.file.Path, t.Name)
		}
		res.Templates[t.Name] = t
	}
	return res, nil
}

// LoadDir translates a package and requires a Model.View root view.
func LoadDir(dir string) (*Result, error) {
	return LoadDirWithLoader(dir, analysis.NewLoader())
}

// LoadDirWithLoader translates a package with a shared analysis loader.
func LoadDirWithLoader(dir string, loader *analysis.Loader) (*Result, error) {
	res, err := LoadPackageWithLoader(dir, loader)
	if err != nil {
		return nil, err
	}
	if res.App == nil {
		return nil, fmt.Errorf("%s: no Model.View found", dir)
	}
	return res, nil
}

func receiverTypeName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	switch t := recv.List[0].Type.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

func looksLikeView(fn *ast.FuncDecl, file *File) bool {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	call, ok := ret.Results[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	if _, ok := file.htmlCallName(call); ok {
		return true
	}
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		if path, ok := file.Resolver.PackagePathForSelector(fun); ok && path == gothicImport {
			return false
		}
		return true
	}
	return false
}

func isIslandConstructor(fn *ast.FuncDecl, file *File) bool {
	for _, name := range []string{"Island", "IslandProps", "IslandNamed", "IslandPropsNamed"} {
		if fn.Body == nil || len(fn.Body.List) != 1 {
			return false
		}
		ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return false
		}
		call, ok := ret.Results[0].(*ast.CallExpr)
		if !ok {
			return false
		}
		if file.isHTMLCall(call, name) {
			return true
		}
	}
	return false
}

func islandConstructor(fn *ast.FuncDecl, file *File) (modelType, name string) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return "", ""
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return "", ""
	}
	call, ok := ret.Results[0].(*ast.CallExpr)
	if !ok {
		return "", ""
	}
	if file.isHTMLCall(call, "IslandNamed") || file.isHTMLCall(call, "IslandPropsNamed") {
		if len(call.Args) < 2 {
			return "", ""
		}
		tag, ok := call.Args[0].(*ast.BasicLit)
		if !ok || tag.Kind != token.STRING {
			return "", ""
		}
		parsed, err := strconv.Unquote(tag.Value)
		if err != nil {
			return "", ""
		}
		if lit, ok := call.Args[1].(*ast.CompositeLit); ok {
			if id, ok := lit.Type.(*ast.Ident); ok {
				return id.Name, parsed
			}
		}
	}
	if file.isHTMLCall(call, "Island") || file.isHTMLCall(call, "IslandProps") {
		if len(call.Args) >= 1 {
			if lit, ok := call.Args[0].(*ast.CompositeLit); ok {
				if id, ok := lit.Type.(*ast.Ident); ok {
					return id.Name, fn.Name.Name
				}
			}
		}
	}
	return "", ""
}

// callPackage resolves a call to its imported package path and function name.
func (f *File) callPackage(call *ast.CallExpr) (pkg, name string, ok bool) {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		if f.Resolver != nil {
			if pkg, ok := f.Resolver.PackagePathForSelector(fun); ok {
				return pkg, fun.Sel.Name, true
			}
		}
		if f.Resolver == nil || !f.Resolver.Typed() {
			id, ok := fun.X.(*ast.Ident)
			if !ok {
				return "", "", false
			}
			if pkg, ok := f.Imports[id.Name]; ok && pkg != "." {
				return pkg, fun.Sel.Name, true
			}
		}
	case *ast.Ident:
		if f.Resolver != nil {
			if pkg, ok := f.Resolver.PackagePathForIdent(fun); ok {
				return pkg, fun.Name, true
			}
		}
		if f.Resolver == nil || !f.Resolver.Typed() {
			for _, candidate := range []struct {
				path  string
				names map[string]bool
			}{
				{htmlImport, htmlNames},
				{attrImport, attrNames},
				{eventImport, eventNames},
			} {
				if f.DotImports[candidate.path] && candidate.names[fun.Name] {
					return candidate.path, fun.Name, true
				}
			}
		}
	}
	return "", "", false
}

// callName resolves a call to a package path and function name.
func (f *File) callName(call *ast.CallExpr) (pkg, name string, ok bool) {
	return f.callPackage(call)
}

// htmlCallName resolves calls into the html package.
func (f *File) htmlCallName(call *ast.CallExpr) (string, bool) {
	pkg, name, ok := f.callPackage(call)
	return name, ok && pkg == htmlImport
}

// attributeCallName resolves attribute and event calls.
func (f *File) attributeCallName(call *ast.CallExpr) (string, bool) {
	pkg, name, ok := f.callPackage(call)
	return name, ok && (pkg == attrImport || pkg == eventImport)
}

// eventCallName resolves calls into the html/event package.
func (f *File) eventCallName(call *ast.CallExpr) (string, bool) {
	pkg, name, ok := f.callPackage(call)
	return name, ok && pkg == eventImport
}

func (f *File) isHTMLCall(call *ast.CallExpr, name string) bool {
	got, ok := f.htmlCallName(call)
	return ok && got == name
}

func (f *File) isAttrLiteral(lit *ast.CompositeLit) bool {
	switch typ := lit.Type.(type) {
	case *ast.SelectorExpr:
		if f.Resolver != nil {
			if path, ok := f.Resolver.PackagePathForSelector(typ); ok {
				return path == htmlImport && typ.Sel.Name == "Attr"
			}
			if f.Resolver.Typed() {
				return false
			}
		}
		id, ok := typ.X.(*ast.Ident)
		return ok && f.Imports[id.Name] == htmlImport && typ.Sel.Name == "Attr"
	case *ast.Ident:
		if f.Resolver != nil {
			if path, ok := f.Resolver.PackagePathForIdent(typ); ok {
				return path == htmlImport && typ.Name == "Attr"
			}
			if f.Resolver.Typed() {
				return false
			}
		}
		return f.DotImports[htmlImport] && typ.Name == "Attr"
	default:
		return false
	}
}

func returnsGothicComponent(fn *ast.FuncDecl, file *File) bool {
	if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return false
	}
	switch t := fn.Type.Results.List[0].Type.(type) {
	case *ast.SelectorExpr:
		if file.Resolver != nil {
			if path, ok := file.Resolver.PackagePathForSelector(t); ok {
				return path == gothicImport && t.Sel.Name == "Component"
			}
		}
		id, ok := t.X.(*ast.Ident)
		return ok && id.Name == file.GothicAlias && t.Sel.Name == "Component"
	case *ast.Ident:
		return file.DotImports[gothicImport] && t.Name == "Component"
	}
	return false
}

type translator struct {
	file *File
}

func (t *translator) translateTemplate(name string, fn *ast.FuncDecl, stateful bool) (*parser.Template, error) {
	pos := t.pos(fn.Pos())
	var params []parser.Param
	if stateful {
		recvName := ""
		recvType := ""
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			recvType = receiverTypeName(fn.Recv)
			if len(fn.Recv.List[0].Names) > 0 {
				recvName = fn.Recv.List[0].Names[0].Name
			}
		}
		if recvName == "" {
			recvName = "model"
		}
		params = append(params, parser.Param{Name: recvName, Type: recvType})
	}
	if fn.Type.Params != nil {
		for _, field := range fn.Type.Params.List {
			if _, ok := field.Type.(*ast.Ellipsis); ok {
				continue
			}
			typ := formatExpr(field.Type)
			for _, n := range field.Names {
				params = append(params, parser.Param{Name: n.Name, Type: typ})
			}
		}
	}
	if len(params) == 0 {
		return nil, parser.PosError(pos, "a view takes one model or props parameter", "view %s must take one parameter", name)
	}
	if stateful && len(params) > 2 {
		return nil, parser.PosError(pos, "a stateful view takes a model and an optional props parameter", "stateful view %s must take at most two parameters", name)
	}
	paramText := "("
	for i, p := range params {
		if i > 0 {
			paramText += ", "
		}
		paramText += p.Name + " " + p.Type
	}
	paramText += ")"
	node, err := t.translateBody(fn.Body, name)
	if err != nil {
		return nil, err
	}
	tpl := &parser.Template{
		NodePosition: pos,
		Name:         name,
		Params:       paramText,
		ParamList:    params,
		Stateful:     stateful,
		Children:     []parser.Node{node},
		Resolver:     t.file.Resolver,
	}
	t.rewriteNodeExprs(tpl.Children)
	return tpl, nil
}

func (t *translator) rewriteAttrList(attrs []parser.Attribute) {
	for _, attr := range attrs {
		switch a := attr.(type) {
		case *parser.EventAttr:
			a.Expr = t.rewriteEventHelpers(a.Expr)
		case *parser.ExprAttr:
			a.Expr = t.rewriteEventHelpers(a.Expr)
		case *parser.ClassToggleAttr:
			a.Expr = t.rewriteEventHelpers(a.Expr)
		}
	}
}

func (t *translator) rewriteNodeExprs(nodes []parser.Node) {
	for _, raw := range nodes {
		switch n := raw.(type) {
		case *parser.Element:
			n.Key = t.rewriteEventHelpers(n.Key)
			for _, attr := range n.Attributes {
				switch a := attr.(type) {
				case *parser.EventAttr:
					a.Expr = t.rewriteEventHelpers(a.Expr)
				case *parser.ExprAttr:
					a.Expr = t.rewriteEventHelpers(a.Expr)
				case *parser.ClassToggleAttr:
					a.Expr = t.rewriteEventHelpers(a.Expr)
				}
			}
			t.rewriteNodeExprs(n.Children)
		case *parser.Interpolation:
			n.Expr = t.rewriteEventHelpers(n.Expr)
		case *parser.If:
			n.Cond = t.rewriteEventHelpers(n.Cond)
			t.rewriteNodeExprs(n.Then)
			t.rewriteNodeExprs(n.Else)
		case *parser.For:
			n.X = t.rewriteEventHelpers(n.X)
			t.rewriteNodeExprs(n.Children)
		case *parser.ComponentCall:
			n.Key = t.rewriteEventHelpers(n.Key)
			for i := range n.Props {
				n.Props[i].Value = t.rewriteEventHelpers(n.Props[i].Value)
			}
			t.rewriteNodeExprs(n.Children)
		}
	}
}

func (t *translator) rewriteEventHelpers(expr ast.Expr) ast.Expr {
	if expr == nil || t.file.EventAlias == "" {
		return expr
	}
	out := astutil.Apply(expr, func(c *astutil.Cursor) bool {
		call, ok := c.Node().(*ast.CallExpr)
		if !ok {
			return true
		}
		name, ok := t.file.eventCallName(call)
		if !ok {
			return true
		}
		switch name {
		case "EventKey":
			c.Replace(selector(ast.NewIdent("event"), "key"))
			return false
		case "EventTargetValue":
			c.Replace(selector(selector(ast.NewIdent("event"), "target"), "value"))
			return false
		case "EventTargetChecked":
			c.Replace(selector(selector(ast.NewIdent("event"), "target"), "checked"))
			return false
		case "EventTargetScrollTop":
			c.Replace(selector(selector(ast.NewIdent("event"), "target"), "scrollTop"))
			return false
		case "EventNewState":
			c.Replace(selector(ast.NewIdent("event"), "newState"))
			return false
		}
		return true
	}, nil)
	if e, ok := out.(ast.Expr); ok {
		return e
	}
	return expr
}

func (t *translator) translateBody(body *ast.BlockStmt, name string) (parser.Node, error) {
	if len(body.List) != 1 {
		return nil, parser.PosError(t.pos(body.Pos()), "a view body is one return statement", "view %s body must be a single return statement", name)
	}
	ret, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, parser.PosError(t.pos(body.Pos()), "return one html element", "view %s body must return one html element", name)
	}
	return t.translateNode(ret.Results[0])
}

func (t *translator) translateNode(expr ast.Expr) (parser.Node, error) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return nil, parser.PosError(t.pos(expr.Pos()), "use an html element call", "unsupported view expression %s", formatExpr(expr))
	}
	if t.isHTMLCall(call, "Raw") {
		value, ok := stringLit(call.Args, 0)
		if !ok || len(call.Args) != 1 {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal for html.Raw", "html.Raw expects one string literal")
		}
		return &parser.Raw{NodePosition: t.pos(call.Pos()), Value: value}, nil
	}
	if t.isHTMLCall(call, "Static") {
		value, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal for html.Static", "html.Static expects one string literal")
		}
		return &parser.Text{NodePosition: t.pos(call.Pos()), Value: value}, nil
	}
	if t.isHTMLCall(call, "Text") {
		if len(call.Args) != 1 {
			return nil, parser.PosError(t.pos(call.Pos()), "html.Text takes one value", "html.Text expects one argument")
		}
		return &parser.Interpolation{NodePosition: t.pos(call.Pos()), Expr: call.Args[0]}, nil
	}
	if t.isHTMLCall(call, "Children") || t.isHTMLCall(call, "Slot") {
		return &parser.ChildContent{NodePosition: t.pos(call.Pos())}, nil
	}
	if t.isHTMLCall(call, "Group") {
		frag := &parser.Fragment{NodePosition: t.pos(call.Pos())}
		for _, arg := range call.Args {
			child, err := t.translateNode(arg)
			if err != nil {
				return nil, err
			}
			frag.Children = append(frag.Children, child)
		}
		return frag, nil
	}
	if t.isHTMLCall(call, "Tag") {
		return t.translateTag(call)
	}
	if t.isHTMLCall(call, "If") {
		if len(call.Args) < 2 || len(call.Args) > 3 {
			return nil, parser.PosError(t.pos(call.Pos()), "html.If takes a condition, then branch, and optional else branch", "invalid html.If call")
		}
		thenNode, err := t.translateNode(call.Args[1])
		if err != nil {
			return nil, err
		}
		out := &parser.If{NodePosition: t.pos(call.Pos()), Cond: call.Args[0], Then: []parser.Node{thenNode}}
		if len(call.Args) == 3 {
			elseNode, err := t.translateNode(call.Args[2])
			if err != nil {
				return nil, err
			}
			out.Else = []parser.Node{elseNode}
		}
		return out, nil
	}
	if t.isHTMLCall(call, "For") {
		return t.translateFor(call)
	}
	if t.isHTMLCall(call, "Keyed") {
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "html.Keyed takes a key and a child", "invalid html.Keyed call")
		}
		child, err := t.translateNode(call.Args[1])
		if err != nil {
			return nil, err
		}
		switch c := child.(type) {
		case *parser.Element:
			c.Key = call.Args[0]
		case *parser.ComponentCall:
			c.Key = call.Args[0]
		default:
			return nil, parser.PosError(t.pos(call.Pos()), "wrap an element or component in html.Keyed", "html.Keyed must wrap an element or component")
		}
		return child, nil
	}
	if name, ok := t.file.htmlCallName(call); ok {
		return t.translateElement(call, name)
	}
	if pkg, _, ok := t.file.callName(call); ok && (pkg == attrImport || pkg == eventImport) {
		return nil, parser.PosError(t.pos(expr.Pos()), "put attributes and events inside html.Attr", "attribute and event helpers must be inside html.Attr")
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			if path, ok := t.file.Resolver.PackagePathForSelector(sel); ok && path != gothicImport {
				return t.translateComponentCall(call, id.Name+"."+sel.Sel.Name)
			}
			if t.file.Resolver == nil || !t.file.Resolver.Typed() {
				if _, imported := t.file.Imports[id.Name]; imported && id.Name != t.file.GothicAlias {
					return t.translateComponentCall(call, id.Name+"."+sel.Sel.Name)
				}
			}
		}
	}
	if id, ok := call.Fun.(*ast.Ident); ok {
		return t.translateComponentCall(call, id.Name)
	}
	return nil, parser.PosError(t.pos(expr.Pos()), "use an html element call or a component call", "unsupported view call %s", formatExpr(expr))
}

func (t *translator) translateFor(call *ast.CallExpr) (parser.Node, error) {
	if len(call.Args) != 2 {
		return nil, parser.PosError(t.pos(call.Pos()), "html.For takes a slice and a render closure", "invalid html.For call")
	}
	lit, ok := call.Args[1].(*ast.FuncLit)
	if !ok {
		return nil, parser.PosError(t.pos(call.Args[1].Pos()), "pass a closure to html.For", "html.For needs func(item T, i int) gothic.Component")
	}
	var valueName, keyName string
	if lit.Type.Params != nil {
		for _, field := range lit.Type.Params.List {
			for _, n := range field.Names {
				if valueName == "" {
					valueName = n.Name
				} else if keyName == "" {
					keyName = n.Name
				}
			}
		}
	}
	if valueName == "" {
		return nil, parser.PosError(t.pos(lit.Pos()), "name the item parameter", "html.For closure needs an item parameter")
	}
	body, err := t.translateBody(lit.Body, "html.For")
	if err != nil {
		return nil, err
	}
	return &parser.For{
		NodePosition: t.pos(call.Pos()),
		Key:          keyName,
		Value:        valueName,
		X:            call.Args[0],
		Children:     []parser.Node{body},
	}, nil
}

func (t *translator) translateElement(call *ast.CallExpr, name string) (parser.Node, error) {
	if len(call.Args) == 0 {
		return nil, parser.PosError(t.pos(call.Pos()), "pass html.Attr as the first argument", "html.%s needs an attributes argument", name)
	}
	el := &parser.Element{NodePosition: t.pos(call.Pos()), Name: strings.ToLower(name)}
	attrs, err := t.translateAttrs(call.Args[0])
	if err != nil {
		return nil, err
	}
	el.Attributes = attrs
	for _, arg := range call.Args[1:] {
		child, err := t.translateNode(arg)
		if err != nil {
			return nil, err
		}
		el.Children = append(el.Children, child)
	}
	return el, nil
}

func (t *translator) translateTag(call *ast.CallExpr) (parser.Node, error) {
	if len(call.Args) < 2 {
		return nil, parser.PosError(t.pos(call.Pos()), "html.Tag takes a tag name and attributes", "html.Tag expects a tag name and attributes")
	}
	tag, ok := stringLit(call.Args, 0)
	if !ok {
		return nil, parser.PosError(t.pos(call.Pos()), "use a string literal for html.Tag", "html.Tag expects a string literal tag name")
	}
	el := &parser.Element{NodePosition: t.pos(call.Pos()), Name: tag}
	attrs, err := t.translateAttrs(call.Args[1])
	if err != nil {
		return nil, err
	}
	el.Attributes = attrs
	for _, arg := range call.Args[2:] {
		child, err := t.translateNode(arg)
		if err != nil {
			return nil, err
		}
		el.Children = append(el.Children, child)
	}
	return el, nil
}

func (t *translator) translateComponentCall(call *ast.CallExpr, name string) (parser.Node, error) {
	cc := &parser.ComponentCall{NodePosition: t.pos(call.Pos()), Name: name}
	propsIndex := -1
	for i, arg := range call.Args {
		if _, ok := arg.(*ast.CompositeLit); ok {
			propsIndex = i
			break
		}
	}
	index := 0
	if propsIndex >= 0 {
		for i := 0; i < propsIndex; i++ {
			cc.Args = append(cc.Args, call.Args[i])
		}
		lit := call.Args[propsIndex].(*ast.CompositeLit)
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				return nil, parser.PosError(t.pos(elt.Pos()), "name every props field", "component %s props must use named fields", name)
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				return nil, parser.PosError(t.pos(kv.Key.Pos()), "use a field name", "invalid component prop")
			}
			if lit, ok := kv.Value.(*ast.CompositeLit); ok && t.file.isAttrLiteral(lit) {
				attrs, err := t.translateAttrs(kv.Value)
				if err != nil {
					return nil, err
				}
				t.rewriteAttrList(attrs)
				cc.Props = append(cc.Props, parser.Prop{Name: key.Name, Attrs: attrs})
				continue
			}
			cc.Props = append(cc.Props, parser.Prop{Name: key.Name, Value: kv.Value})
		}
		index = propsIndex + 1
	}
	end := len(call.Args)
	if call.Ellipsis.IsValid() && end > index {
		if id, ok := call.Args[end-1].(*ast.Ident); ok && id.Name == "children" {
			cc.SpreadChildren = true
			end--
		}
	}
	for _, arg := range call.Args[index:end] {
		child, err := t.translateNode(arg)
		if err != nil {
			return nil, err
		}
		cc.Children = append(cc.Children, child)
	}
	return cc, nil
}

func (t *translator) translateAttrs(expr ast.Expr) ([]parser.Attribute, error) {
	if id, ok := expr.(*ast.Ident); ok && id.Name == "nil" {
		return nil, nil
	}
	lit, ok := expr.(*ast.CompositeLit)
	if !ok || !t.file.isAttrLiteral(lit) {
		return nil, parser.PosError(t.pos(expr.Pos()), "use an html.Attr literal", "attributes must be an html.Attr literal")
	}
	var out []parser.Attribute
	for _, elt := range lit.Elts {
		call, ok := elt.(*ast.CallExpr)
		if !ok {
			return nil, parser.PosError(t.pos(elt.Pos()), "use an attr or event helper", "unsupported attribute %s", formatExpr(elt))
		}
		name, ok := t.file.attributeCallName(call)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use an attr or event helper", "unsupported attribute call")
		}
		attr, err := t.translateAttrCall(call, name)
		if err != nil {
			return nil, err
		}
		if attr != nil {
			out = append(out, attr)
		}
	}
	return out, nil
}

func (t *translator) translateAttrCall(call *ast.CallExpr, name string) (parser.Attribute, error) {
	switch name {
	case "Class":
		value, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal for a static class", "attr.Class expects a string literal")
		}
		return &parser.ConstantAttr{Name: "class", Value: value}, nil
	case "ClassIf":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "attr.ClassIf takes a condition and class name", "invalid attr.ClassIf call")
		}
		value, ok := stringLit(call.Args, 1)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal for a class name", "attr.ClassIf expects a string literal name")
		}
		return &parser.ClassToggleAttr{Name: value, Expr: call.Args[0]}, nil
	case "Attr":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "attr.Attr takes a name and value", "invalid attr.Attr call")
		}
		attrName, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal attribute name", "attr.Attr expects a string literal name")
		}
		if value, ok := stringLit(call.Args, 1); ok {
			return &parser.ConstantAttr{Name: attrName, Value: value}, nil
		}
		return &parser.ExprAttr{Name: attrName, Kind: attribute.Bind, Expr: call.Args[1]}, nil
	case "Bind":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "attr.Bind takes a name and value", "invalid attr.Bind call")
		}
		attrName, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal attribute name", "attr.Bind expects a string literal name")
		}
		return &parser.ExprAttr{Name: attrName, Kind: attribute.Bind, Expr: call.Args[1]}, nil
	case "Value":
		return &parser.ExprAttr{Name: "value", Kind: attribute.Bind, Expr: firstArg(call)}, nil
	case "Checked":
		return &parser.ExprAttr{Name: "checked", Kind: attribute.Bind, Expr: firstArg(call)}, nil
	case "Focus":
		return &parser.ExprAttr{Name: "focus", Kind: attribute.Focus, Expr: firstArg(call)}, nil
	case "Scroll":
		return &parser.ExprAttr{Name: "scroll", Kind: attribute.Scroll, Expr: firstArg(call)}, nil
	case "Route":
		return &parser.RouteAttr{}, nil
	case "Visit":
		return &parser.VisitAttr{}, nil
	case "Spread":
		if len(call.Args) != 1 {
			return nil, parser.PosError(t.pos(call.Pos()), "attr.Spread takes one attribute list", "invalid attr.Spread call")
		}
		return &parser.SpreadAttr{Expr: call.Args[0]}, nil
	case "Popover":
		return &parser.ExprAttr{Name: "popover", Kind: attribute.Popover, Expr: firstArg(call)}, nil
	case "Dialog":
		return &parser.ExprAttr{Name: "dialog", Kind: attribute.Dialog, Expr: firstArg(call)}, nil
	case "Roving":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "attr.Roving takes a selector and activate boolean", "invalid attr.Roving call")
		}
		selector, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal selector", "attr.Roving expects a string literal selector")
		}
		activate := true
		if id, ok := call.Args[1].(*ast.Ident); ok && id.Name == "false" {
			activate = false
		} else if id, ok := call.Args[1].(*ast.Ident); !ok || id.Name != "true" {
			return nil, parser.PosError(t.pos(call.Pos()), "use true or false", "attr.Roving activate must be a boolean literal")
		}
		return &parser.RovingAttr{Selector: selector, Activate: activate}, nil
	case "On":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "event.On takes an event name and message", "invalid event.On call")
		}
		event, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal event name", "event.On expects a string literal event name")
		}
		return &parser.EventAttr{Name: "on" + event, Expr: t.rewriteEmit(call.Args[1])}, nil
	case "OnFunc":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "event.OnFunc takes an event name and closure", "invalid event.OnFunc call")
		}
		event, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal event name", "event.OnFunc expects a string literal event name")
		}
		expr, err := t.eventClosureAt(call, 1)
		if err != nil {
			return nil, err
		}
		return &parser.EventAttr{Name: "on" + event, Expr: expr}, nil
	case "OnClick":
		return &parser.EventAttr{Name: "onclick", Expr: t.eventMessage(call)}, nil
	case "OnEnter":
		return &parser.EventAttr{Name: "onenter", Expr: t.eventMessage(call)}, nil
	case "OnEscape":
		return &parser.EventAttr{Name: "onescape", Expr: t.eventMessage(call)}, nil
	case "OnBlur":
		return &parser.EventAttr{Name: "onblur", Expr: t.eventMessage(call)}, nil
	case "OnDblClick":
		return &parser.EventAttr{Name: "ondblclick", Expr: t.eventMessage(call)}, nil
	case "OnSubmit":
		return &parser.EventAttr{Name: "onsubmit", Expr: t.eventMessage(call)}, nil
	case "OnFocus":
		return &parser.EventAttr{Name: "onfocus", Expr: t.eventMessage(call)}, nil
	case "OnKeyNav":
		return &parser.EventAttr{Name: "onkeynav", Expr: t.eventMessage(call)}, nil
	case "OnKeyNavFunc":
		expr, err := t.eventClosure(call)
		if err != nil {
			return nil, err
		}
		return &parser.EventAttr{Name: "onkeynav", Expr: expr}, nil
	case "OnScroll":
		expr, err := t.eventClosure(call)
		if err != nil {
			return nil, err
		}
		return &parser.EventAttr{Name: "onscroll", Expr: expr}, nil
	case "OnMouseEnter":
		return &parser.EventAttr{Name: "onmouseenter", Expr: t.eventMessage(call)}, nil
	case "OnMouseLeave":
		return &parser.EventAttr{Name: "onmouseleave", Expr: t.eventMessage(call)}, nil
	case "OnMouseDown":
		return &parser.EventAttr{Name: "onmousedown", Expr: t.eventMessage(call)}, nil
	case "OnInput":
		expr, err := t.eventClosure(call)
		if err != nil {
			return nil, err
		}
		return &parser.EventAttr{Name: "oninput", Expr: expr}, nil
	case "OnInputMsg":
		return &parser.EventAttr{Name: "oninput", Expr: t.eventMessage(call)}, nil
	case "OnChange":
		expr, err := t.eventClosure(call)
		if err != nil {
			return nil, err
		}
		return &parser.EventAttr{Name: "onchange", Expr: expr}, nil
	case "OnChangeMsg":
		return &parser.EventAttr{Name: "onchange", Expr: t.eventMessage(call)}, nil
	default:
		return nil, parser.PosError(t.pos(call.Pos()), "use a supported html attribute helper", "unsupported html attribute helper %s", name)
	}
}

func (t *translator) eventClosure(call *ast.CallExpr) (ast.Expr, error) {
	return t.eventClosureAt(call, 0)
}

func (t *translator) eventClosureAt(call *ast.CallExpr, argIndex int) (ast.Expr, error) {
	if len(call.Args) <= argIndex {
		return nil, parser.PosError(t.pos(call.Pos()), "pass a handler closure", "event helper expects func(gothic.Event) gothic.Msg")
	}
	lit, ok := call.Args[argIndex].(*ast.FuncLit)
	if !ok || len(lit.Body.List) != 1 {
		return nil, parser.PosError(t.pos(call.Args[argIndex].Pos()), "pass func(e gothic.Event) gothic.Msg with a single return", "event handler must be a closure with a single return")
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, parser.PosError(t.pos(lit.Pos()), "return one message expression", "event handler closure must return one message")
	}
	param := ""
	if lit.Type.Params != nil {
		for _, field := range lit.Type.Params.List {
			if len(field.Names) > 0 {
				param = field.Names[0].Name
				break
			}
		}
	}
	expr := ret.Results[0]
	if param != "" {
		expr = rewriteEvent(expr, param)
	}
	return t.rewriteEmit(expr), nil
}

func (t *translator) eventMessage(call *ast.CallExpr) ast.Expr {
	return t.rewriteEmit(firstArg(call))
}

func (t *translator) rewriteEmit(expr ast.Expr) ast.Expr {
	if expr == nil || t.file.HTMLAlias == "" {
		return expr
	}
	out := astutil.Apply(expr, func(c *astutil.Cursor) bool {
		call, ok := c.Node().(*ast.CallExpr)
		if !ok {
			return true
		}
		if !t.file.isHTMLCall(call, "Emit") {
			return true
		}
		call.Fun = ast.NewIdent("emit")
		return false
	}, nil)
	if e, ok := out.(ast.Expr); ok {
		return e
	}
	return expr
}

func rewriteEvent(expr ast.Expr, param string) ast.Expr {
	out := astutil.Apply(expr, func(c *astutil.Cursor) bool {
		call, ok := c.Node().(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != param {
			return true
		}
		switch sel.Sel.Name {
		case "TargetValue":
			c.Replace(selector(selector(ast.NewIdent("event"), "target"), "value"))
			return false
		case "TargetChecked":
			c.Replace(selector(selector(ast.NewIdent("event"), "target"), "checked"))
			return false
		case "Key":
			c.Replace(selector(ast.NewIdent("event"), "key"))
			return false
		case "TargetScrollTop":
			c.Replace(selector(selector(ast.NewIdent("event"), "target"), "scrollTop"))
			return false
		case "NewState":
			c.Replace(selector(ast.NewIdent("event"), "newState"))
			return false
		case "PreventDefault":
			c.Replace(&ast.CallExpr{Fun: selector(ast.NewIdent("event"), "preventDefault")})
			return false
		}
		return true
	}, nil)
	if out == nil {
		return expr
	}
	if e, ok := out.(ast.Expr); ok {
		return e
	}
	return expr
}

func selector(x ast.Expr, name string) ast.Expr {
	return &ast.SelectorExpr{X: x, Sel: ast.NewIdent(name)}
}

func firstArg(call *ast.CallExpr) ast.Expr {
	if len(call.Args) == 0 {
		return ast.NewIdent("")
	}
	return call.Args[0]
}

func stringLit(args []ast.Expr, i int) (string, bool) {
	if i >= len(args) {
		return "", false
	}
	lit, ok := args[i].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return value, true
}

func (t *translator) isHTMLCall(call *ast.CallExpr, name string) bool {
	return t.file.isHTMLCall(call, name)
}

func (t *translator) pos(p token.Pos) parser.NodePosition {
	position := t.file.Fset.Position(p)
	return parser.NodePosition{
		File:   t.file.Path,
		Line:   position.Line,
		Col:    position.Column,
		Source: sourceLine(t.file.Src, position.Line),
	}
}

func sourceLine(src []byte, line int) string {
	lines := bytes.Split(src, []byte("\n"))
	if line < 1 || line > len(lines) {
		return ""
	}
	return strings.TrimRight(string(lines[line-1]), "\r")
}

func formatExpr(e ast.Expr) string {
	var b bytes.Buffer
	if err := format.Node(&b, token.NewFileSet(), e); err != nil {
		return ""
	}
	return b.String()
}
