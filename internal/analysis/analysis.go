// Package analysis loads one Go package once and exposes the syntax, type
// information, import identity, and symbol resolution shared by the compiler.
package analysis

import (
	"errors"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"go/types"
	"os"
	pathpkg "path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// ErrNoGoFiles reports that a directory has no loadable Go source files.
var ErrNoGoFiles = errors.New("no Go files")

const sourceMode = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
	packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedModule

var canonicalPackages = map[string]string{
	"gothic":  "github.com/metruzanca/gothic",
	"html":    "github.com/metruzanca/gothic/html",
	"attr":    "github.com/metruzanca/gothic/html/attr",
	"event":   "github.com/metruzanca/gothic/html/event",
	"route":   "github.com/metruzanca/gothic/route",
	"dom":     "github.com/metruzanca/gothic/dom",
	"virtual": "github.com/metruzanca/gothic/virtual",
	"browser": "github.com/metruzanca/gothic/browser",
	"context": "context",
	"strings": "strings",
	"time":    "time",
}

// File is one Go source file in a loaded package.
type File struct {
	Path       string
	Src        []byte
	AST        *ast.File
	Imports    map[string]string
	DotImports map[string]bool
}

// Package is the syntax and typed analysis of one Go package.
type Package struct {
	Dir    string
	Path   string
	Name   string
	Fset   *token.FileSet
	Files  []*File
	Types  *types.Package
	Info   *types.Info
	Errors []string

	loader     *Loader
	uses       map[token.Pos]types.Object
	selections map[token.Pos]*types.Selection
}

// Loader shares one token.FileSet across every package it loads so positions
// remain unique across connected packages.
type Loader struct {
	fset      *token.FileSet
	files     map[*token.File]*fileRef
	typed     bool
	byPackage map[string]*Package
}

type fileRef struct {
	pkg  *Package
	file *File
}

// NewLoader creates an analysis loader with a shared file set.
func NewLoader() *Loader {
	return &Loader{
		fset:      token.NewFileSet(),
		files:     map[*token.File]*fileRef{},
		byPackage: map[string]*Package{},
	}
}

func (l *Loader) ensure() {
	if l.fset == nil {
		l.fset = token.NewFileSet()
	}
	if l.files == nil {
		l.files = map[*token.File]*fileRef{}
	}
	if l.byPackage == nil {
		l.byPackage = map[string]*Package{}
	}
}

// Typed reports whether any package loaded by this loader has type information.
func (l *Loader) Typed() bool {
	return l != nil && l.typed
}

// HasModule reports whether dir is inside a Go module.
func HasModule(dir string) bool {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

// LoadDir loads the package in dir. Inside a module it uses go/packages for
// syntax and type information; outside a module it falls back to syntax-only
// parsing with import alias resolution.
func (l *Loader) LoadDir(dir string) (*Package, error) {
	l.ensure()
	if HasModule(dir) {
		return l.loadPattern(dir, ".")
	}
	return l.loadSyntaxDir(dir)
}

// LoadImport loads an imported package by pattern relative to dir.
func (l *Loader) LoadImport(fromDir, pattern string) (*Package, error) {
	l.ensure()
	return l.loadPattern(fromDir, pattern)
}

// LoadSource parses one source file with syntax-only analysis.
func (l *Loader) LoadSource(name string, src []byte) (*Package, error) {
	l.ensure()
	f, err := goparser.ParseFile(l.fset, name, src, goparser.ParseComments)
	if err != nil {
		return nil, err
	}
	file := newFile(name, src, f)
	pkg := &Package{
		Dir:    filepath.Dir(name),
		Name:   f.Name.Name,
		Fset:   l.fset,
		Files:  []*File{file},
		loader: l,
	}
	l.finish(pkg)
	return pkg, nil
}

func (l *Loader) loadPattern(dir, pattern string) (*Package, error) {
	cfg := &packages.Config{Mode: sourceMode, Dir: dir, Fset: l.fset}
	pkgs, err := packages.Load(cfg, pattern)
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, ErrNoGoFiles
	}
	p := pkgs[0]
	if existing := l.byPackage[p.PkgPath]; existing != nil {
		return existing, nil
	}
	if len(p.Syntax) == 0 {
		if len(p.Errors) > 0 {
			return nil, errors.New(p.Errors[0].Error())
		}
		return nil, ErrNoGoFiles
	}
	l.typed = true
	var files []*File
	for _, f := range p.Syntax {
		filename := l.fset.Position(f.Pos()).Filename
		base := filepath.Base(filename)
		if strings.HasSuffix(base, "_test.go") || strings.HasSuffix(base, "_gothic.go") {
			continue
		}
		src, err := os.ReadFile(filename)
		if err != nil {
			return nil, err
		}
		files = append(files, newFile(filename, src, f))
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	errs := make([]string, len(p.Errors))
	for i, pkgErr := range p.Errors {
		errs[i] = pkgErr.Error()
	}
	pkg := &Package{
		Dir:    dir,
		Path:   p.PkgPath,
		Name:   p.Name,
		Fset:   l.fset,
		Files:  files,
		Types:  p.Types,
		Info:   p.TypesInfo,
		Errors: errs,
		loader: l,
	}
	l.byPackage[p.PkgPath] = pkg
	l.finish(pkg)
	return pkg, nil
}

func (l *Loader) loadSyntaxDir(dir string) (*Package, error) {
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
	if len(paths) == 0 {
		return nil, ErrNoGoFiles
	}
	sort.Strings(paths)
	var files []*File
	var pkgName string
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		f, err := goparser.ParseFile(l.fset, path, src, goparser.ParseComments)
		if err != nil {
			return nil, err
		}
		if pkgName == "" {
			pkgName = f.Name.Name
		}
		files = append(files, newFile(path, src, f))
	}
	pkg := &Package{
		Dir:    dir,
		Name:   pkgName,
		Fset:   l.fset,
		Files:  files,
		loader: l,
	}
	l.finish(pkg)
	return pkg, nil
}

func newFile(path string, src []byte, f *ast.File) *File {
	file := &File{
		Path:       path,
		Src:        src,
		AST:        f,
		Imports:    map[string]string{},
		DotImports: map[string]bool{},
	}
	for _, imp := range f.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		alias := pathpkg.Base(importPath)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		if alias == "." {
			file.DotImports[importPath] = true
			continue
		}
		if alias == "_" {
			continue
		}
		file.Imports[alias] = importPath
	}
	return file
}

func (l *Loader) finish(pkg *Package) {
	pkg.uses = map[token.Pos]types.Object{}
	pkg.selections = map[token.Pos]*types.Selection{}
	if pkg.Info != nil {
		for id, obj := range pkg.Info.Uses {
			if id != nil && id.Pos() != token.NoPos && obj != nil {
				pkg.uses[id.Pos()] = obj
			}
		}
		for sel, selection := range pkg.Info.Selections {
			if sel != nil && selection != nil {
				pkg.selections[sel.Sel.Pos()] = selection
			}
		}
	}
	for _, file := range pkg.Files {
		if tf := pkg.Fset.File(file.AST.Pos()); tf != nil {
			l.files[tf] = &fileRef{pkg: pkg, file: file}
		}
	}
}

// Resolver resolves imports, symbols, and call targets across every package
// loaded by its Loader.
type Resolver struct {
	loader *Loader
}

// Resolver returns a resolver backed by the package loader.
func (p *Package) Resolver() *Resolver {
	if p == nil || p.loader == nil {
		return nil
	}
	return &Resolver{loader: p.loader}
}

// Resolver returns a resolver for all packages loaded by l.
func (l *Loader) Resolver() *Resolver {
	return &Resolver{loader: l}
}

// Typed reports whether the resolver has type information available.
func (r *Resolver) Typed() bool {
	return r != nil && r.loader != nil && r.loader.typed
}

// FileAt returns the analyzed file containing pos.
func (r *Resolver) FileAt(pos token.Pos) *File {
	_, file, ok := r.fileForPos(pos)
	if !ok {
		return nil
	}
	return file
}

func (r *Resolver) fileForPos(pos token.Pos) (*Package, *File, bool) {
	if r == nil || r.loader == nil || r.loader.fset == nil || pos == token.NoPos {
		return nil, nil, false
	}
	tf := r.loader.fset.File(pos)
	if tf == nil {
		return nil, nil, false
	}
	ref := r.loader.files[tf]
	if ref == nil {
		return nil, nil, false
	}
	return ref.pkg, ref.file, true
}

// PackagePathForExpr resolves an expression's package path when it names a
// package or a dot-imported symbol.
func (r *Resolver) PackagePathForExpr(expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		return r.PackagePathForIdent(e)
	case *ast.SelectorExpr:
		return r.PackagePathForSelector(e)
	case *ast.ParenExpr:
		return r.PackagePathForExpr(e.X)
	}
	return "", false
}

// PackagePathForSelector resolves a package-qualified selector.
func (r *Resolver) PackagePathForSelector(sel *ast.SelectorExpr) (string, bool) {
	if sel == nil {
		return "", false
	}
	pkg, file, ok := r.fileForPos(sel.Pos())
	if !ok {
		return "", false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	if pkg.Info != nil {
		if obj := pkg.uses[id.Pos()]; obj != nil {
			if name, ok := obj.(*types.PkgName); ok {
				return name.Imported().Path(), true
			}
			return "", false
		}
		return "", false
	}
	if path, ok := file.Imports[id.Name]; ok {
		return path, true
	}
	if path, ok := canonicalPackages[id.Name]; ok {
		return path, true
	}
	return "", false
}

// PackagePathForIdent resolves a dot-imported identifier to its package path.
func (r *Resolver) PackagePathForIdent(id *ast.Ident) (string, bool) {
	if id == nil {
		return "", false
	}
	pkg, file, ok := r.fileForPos(id.Pos())
	if !ok {
		return "", false
	}
	if pkg.Info != nil {
		obj := pkg.uses[id.Pos()]
		if obj == nil || obj.Pkg() == nil || obj.Pkg().Path() == pkg.Path {
			return "", false
		}
		return obj.Pkg().Path(), true
	}
	if path, ok := file.Imports[id.Name]; ok {
		return path, true
	}
	if path, ok := canonicalPackages[id.Name]; ok {
		return path, true
	}
	return "", false
}

// Call is a resolved function or method call target.
type Call struct {
	PackagePath string
	Name        string
	Func        *types.Func
}

// CallTarget resolves a call expression to its function target.
func (r *Resolver) CallTarget(call *ast.CallExpr) (Call, bool) {
	if call == nil {
		return Call{}, false
	}
	pkg, _, ok := r.fileForPos(call.Pos())
	if !ok || pkg.Info == nil {
		return Call{}, false
	}
	var obj types.Object
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		obj = pkg.uses[fun.Pos()]
	case *ast.SelectorExpr:
		if selection := pkg.selections[fun.Sel.Pos()]; selection != nil {
			obj = selection.Obj()
		} else {
			obj = pkg.uses[fun.Sel.Pos()]
		}
	}
	fn, ok := obj.(*types.Func)
	if !ok {
		return Call{}, false
	}
	path := ""
	if fn.Pkg() != nil {
		path = fn.Pkg().Path()
	}
	return Call{PackagePath: path, Name: fn.Name(), Func: fn}, true
}

// ObjectAt returns the typed object at pos, when type information is present.
func (r *Resolver) ObjectAt(pos token.Pos) types.Object {
	if r == nil || r.loader == nil {
		return nil
	}
	for _, pkg := range r.loader.byPackage {
		if obj := pkg.uses[pos]; obj != nil {
			return obj
		}
	}
	// Syntax fallback packages are not indexed in byPackage; locate directly.
	pkg, _, ok := r.fileForPos(pos)
	if !ok {
		return nil
	}
	return pkg.uses[pos]
}

// SourceLine returns the source position and line text for pos.
func (r *Resolver) SourceLine(pos token.Pos) (file string, line, col int, source string) {
	if r == nil || r.loader == nil || r.loader.fset == nil {
		return "", 0, 0, ""
	}
	position := r.loader.fset.Position(pos)
	pkg, f, ok := r.fileForPos(pos)
	if !ok || pkg == nil || f == nil {
		return position.Filename, position.Line, position.Column, ""
	}
	return position.Filename, position.Line, position.Column, sourceLine(f.Src, position.Line)
}

func sourceLine(src []byte, line int) string {
	if line <= 0 {
		return ""
	}
	lines := strings.Split(string(src), "\n")
	if line > len(lines) {
		return ""
	}
	return strings.TrimRight(lines[line-1], "\r")
}

// Position returns the token position for pos.
func (r *Resolver) Position(pos token.Pos) token.Position {
	if r == nil || r.loader == nil || r.loader.fset == nil {
		return token.Position{}
	}
	return r.loader.fset.Position(pos)
}

// TypeOf returns the type of expr when type information is available.
func (r *Resolver) TypeOf(expr ast.Expr) types.Type {
	if expr == nil || r == nil || r.loader == nil {
		return nil
	}
	pkg, _, ok := r.fileForPos(expr.Pos())
	if !ok || pkg.Info == nil {
		return nil
	}
	if t := pkg.Info.TypeOf(expr); t != nil {
		return t
	}
	// Expanded template expressions may be fresh nodes with preserved positions.
	info := pkg.Info
	for exprNode, t := range info.Types {
		if exprNode.Pos() == expr.Pos() && exprNode.End() == expr.End() {
			return t.Type
		}
	}
	return nil
}

// TypeInfoError reports whether the package load carried errors.
func (p *Package) Err() error {
	if p == nil || len(p.Errors) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(p.Errors, "\n"))
}
