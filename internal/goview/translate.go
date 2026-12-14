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
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"

	"github.com/metruzanca/gothic/parser"
)

// ErrNoViews reports that a Go package has no view functions.
var ErrNoViews = errors.New("no view functions")

const gothicImport = "github.com/metruzanca/gothic"
const htmlImport = "github.com/metruzanca/gothic/html"

// File is one parsed Go source file.
type File struct {
	Path        string
	Src         []byte
	AST         *ast.File
	Fset        *token.FileSet
	GothicAlias string
	HTMLAlias   string
}

// Result is the translated view package.
type Result struct {
	App        *parser.Template
	AppFile    *File
	Components []*parser.Template
	Files      []*File
	Templates  map[string]*parser.Template
}

type viewFunc struct {
	name string
	decl *ast.FuncDecl
	file *File
}

// LoadDir finds and translates every view function in the Go package in dir.
func LoadDir(dir string) (*Result, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_gothic.go") {
			continue
		}
		paths = append(paths, filepath.Join(dir, name))
	}
	var files []*File
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		fset := token.NewFileSet()
		f, err := goparser.ParseFile(fset, path, src, goparser.ParseComments)
		if err != nil {
			return nil, err
		}
		file := &File{Path: path, Src: src, AST: f, Fset: fset}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			alias := ""
			if imp.Name != nil {
				alias = imp.Name.Name
			} else {
				alias = filepath.Base(p)
			}
			switch p {
			case gothicImport:
				file.GothicAlias = alias
			case htmlImport:
				file.HTMLAlias = alias
			}
		}
		files = append(files, file)
	}

	res := &Result{Files: files, Templates: map[string]*parser.Template{}}
	var views []viewFunc
	for _, file := range files {
		for _, decl := range file.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || file.GothicAlias == "" {
				continue
			}
			if !returnsGothicComponent(fn, file.GothicAlias) {
				continue
			}
			views = append(views, viewFunc{name: fn.Name.Name, decl: fn, file: file})
		}
	}
	if len(views) == 0 {
		return nil, ErrNoViews
	}
	for _, vf := range views {
		tr := &translator{file: vf.file}
		t, err := tr.translateTemplate(vf.name, vf.decl)
		if err != nil {
			return nil, err
		}
		if t.Name == "App" {
			if res.App != nil {
				return nil, fmt.Errorf("%s: duplicate App view", vf.file.Path)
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
	if res.App == nil {
		return nil, fmt.Errorf("%s: no App view found", dir)
	}
	return res, nil
}

func returnsGothicComponent(fn *ast.FuncDecl, alias string) bool {
	if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return false
	}
	sel, ok := fn.Type.Results.List[0].Type.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == alias && sel.Sel.Name == "Component"
}

type translator struct {
	file *File
}

func (t *translator) translateTemplate(name string, fn *ast.FuncDecl) (*parser.Template, error) {
	pos := t.pos(fn.Pos())
	var params []parser.Param
	if fn.Type.Params != nil {
		for _, field := range fn.Type.Params.List {
			typ := formatExpr(field.Type)
			for _, n := range field.Names {
				params = append(params, parser.Param{Name: n.Name, Type: typ})
			}
		}
	}
	if len(params) == 0 {
		return nil, parser.PosError(pos, "a view takes one model or props parameter", "view %s must take one parameter", name)
	}
	paramText := "(" + params[0].Name + " " + params[0].Type + ")"
	if len(params) > 1 {
		return nil, parser.PosError(pos, "a view takes one model or props parameter", "view %s must take one parameter", name)
	}
	node, err := t.translateBody(fn.Body, name)
	if err != nil {
		return nil, err
	}
	return &parser.Template{
		NodePosition: pos,
		Name:         name,
		Params:       paramText,
		ParamList:    params,
		Children:     []parser.Node{node},
	}, nil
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
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok && t.file.HTMLAlias != "" && id.Name == t.file.HTMLAlias {
			return t.translateElement(call, sel.Sel.Name)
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
		return nil, parser.PosError(t.pos(call.Pos()), "pass html.Attrs as the first argument", "html.%s needs an attributes argument", name)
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

func (t *translator) translateComponentCall(call *ast.CallExpr, name string) (parser.Node, error) {
	if len(call.Args) != 1 {
		return nil, parser.PosError(t.pos(call.Pos()), "pass one props struct literal", "component %s expects one props argument", name)
	}
	lit, ok := call.Args[0].(*ast.CompositeLit)
	if !ok {
		return nil, parser.PosError(t.pos(call.Args[0].Pos()), "pass a props struct literal", "component %s expects a props struct literal", name)
	}
	cc := &parser.ComponentCall{NodePosition: t.pos(call.Pos()), Name: name}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return nil, parser.PosError(t.pos(elt.Pos()), "name every props field", "component %s props must use named fields", name)
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return nil, parser.PosError(t.pos(kv.Key.Pos()), "use a field name", "invalid component prop")
		}
		cc.Props = append(cc.Props, parser.Prop{Name: key.Name, Value: kv.Value})
	}
	return cc, nil
}

func (t *translator) translateAttrs(expr ast.Expr) ([]parser.Attribute, error) {
	if id, ok := expr.(*ast.Ident); ok && id.Name == "nil" {
		return nil, nil
	}
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return nil, parser.PosError(t.pos(expr.Pos()), "use an html.Attrs literal", "attributes must be an html.Attrs literal")
	}
	var out []parser.Attribute
	for _, elt := range lit.Elts {
		call, ok := elt.(*ast.CallExpr)
		if !ok {
			return nil, parser.PosError(t.pos(elt.Pos()), "use an html attribute helper", "unsupported attribute %s", formatExpr(elt))
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use an html attribute helper", "unsupported attribute call")
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || t.file.HTMLAlias == "" || id.Name != t.file.HTMLAlias {
			return nil, parser.PosError(t.pos(call.Pos()), "use an html attribute helper", "unsupported attribute call")
		}
		attr, err := t.translateAttrCall(call, sel.Sel.Name)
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
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal for a static class", "html.Class expects a string literal")
		}
		return &parser.ConstantAttr{Name: "class", Value: value}, nil
	case "ClassIf":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "html.ClassIf takes a condition and class name", "invalid html.ClassIf call")
		}
		value, ok := stringLit(call.Args, 1)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal for a class name", "html.ClassIf expects a string literal name")
		}
		return &parser.ClassToggleAttr{Name: value, Expr: call.Args[0]}, nil
	case "Attr":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "html.Attr takes a name and value", "invalid html.Attr call")
		}
		attrName, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal attribute name", "html.Attr expects a string literal name")
		}
		if value, ok := stringLit(call.Args, 1); ok {
			return &parser.ConstantAttr{Name: attrName, Value: value}, nil
		}
		return &parser.ExprAttr{Name: attrName, Expr: call.Args[1]}, nil
	case "Bind":
		if len(call.Args) != 2 {
			return nil, parser.PosError(t.pos(call.Pos()), "html.Bind takes a name and value", "invalid html.Bind call")
		}
		attrName, ok := stringLit(call.Args, 0)
		if !ok {
			return nil, parser.PosError(t.pos(call.Pos()), "use a string literal attribute name", "html.Bind expects a string literal name")
		}
		return &parser.ExprAttr{Name: attrName, Expr: call.Args[1]}, nil
	case "Value":
		return &parser.ExprAttr{Name: "value", Expr: firstArg(call)}, nil
	case "Checked":
		return &parser.ExprAttr{Name: "checked", Expr: firstArg(call)}, nil
	case "Focus":
		return &parser.ExprAttr{Name: "focus", Expr: firstArg(call)}, nil
	case "Route":
		return &parser.RouteAttr{}, nil
	case "OnClick":
		return &parser.EventAttr{Name: "onclick", Expr: firstArg(call)}, nil
	case "OnEnter":
		return &parser.EventAttr{Name: "onenter", Expr: firstArg(call)}, nil
	case "OnEscape":
		return &parser.EventAttr{Name: "onescape", Expr: firstArg(call)}, nil
	case "OnBlur":
		return &parser.EventAttr{Name: "onblur", Expr: firstArg(call)}, nil
	case "OnDblClick":
		return &parser.EventAttr{Name: "ondblclick", Expr: firstArg(call)}, nil
	case "OnInput":
		expr, err := t.eventClosure(call)
		if err != nil {
			return nil, err
		}
		return &parser.EventAttr{Name: "oninput", Expr: expr}, nil
	case "OnChange":
		expr, err := t.eventClosure(call)
		if err != nil {
			return nil, err
		}
		return &parser.EventAttr{Name: "onchange", Expr: expr}, nil
	default:
		return nil, parser.PosError(t.pos(call.Pos()), "use a supported html attribute helper", "unsupported html attribute helper %s", name)
	}
}

func (t *translator) eventClosure(call *ast.CallExpr) (ast.Expr, error) {
	if len(call.Args) != 1 {
		return nil, parser.PosError(t.pos(call.Pos()), "pass a handler closure", "event helper expects func(gothic.Event) gothic.Msg")
	}
	lit, ok := call.Args[0].(*ast.FuncLit)
	if !ok || len(lit.Body.List) != 1 {
		return nil, parser.PosError(t.pos(call.Args[0].Pos()), "pass func(e gothic.Event) gothic.Msg with a single return", "event handler must be a closure with a single return")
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
	return expr, nil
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
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && t.file.HTMLAlias != "" && id.Name == t.file.HTMLAlias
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
