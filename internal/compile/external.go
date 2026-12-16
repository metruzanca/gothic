package compile

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"github.com/metruzanca/gothic/generator/appjs"
	"golang.org/x/tools/go/packages"
)

type pendingExternalCall struct {
	key string
	fn  *types.Func
}

type loadedExternalPackage struct {
	pkg   *packages.Package
	funcs map[string]*ast.FuncDecl
	types map[string]bool
}

func loadExternalCalls(dir string) (map[string]appjs.ExternalCall, map[string]bool, error) {
	if !hasModule(dir) {
		return nil, nil, nil
	}
	fset := token.NewFileSet()
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports,
		Dir:  dir,
		Fset: fset,
	}
	roots, err := packages.Load(cfg, ".")
	if err != nil || len(roots) == 0 {
		return nil, nil, nil
	}
	appPkg := roots[0]
	appPath := appPkg.PkgPath
	loaded := map[string]*loadedExternalPackage{}
	var queue []*packages.Package
	addPackage := func(pkg *packages.Package) {
		if pkg == nil || pkg.PkgPath == "" {
			return
		}
		if _, ok := loaded[pkg.PkgPath]; ok {
			return
		}
		lp := &loadedExternalPackage{
			pkg:   pkg,
			funcs: map[string]*ast.FuncDecl{},
			types: map[string]bool{},
		}
		for _, file := range pkg.Syntax {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Name == nil {
						continue
					}
					recv := ""
					if d.Recv != nil && len(d.Recv.List) > 0 {
						recv = astReceiverType(d.Recv.List[0].Type)
					}
					lp.funcs[recv+"."+d.Name.Name] = d
				case *ast.GenDecl:
					if d.Tok != token.TYPE {
						continue
					}
					for _, spec := range d.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if ok {
							lp.types[ts.Name.Name] = true
						}
					}
				}
			}
		}
		loaded[pkg.PkgPath] = lp
		queue = append(queue, pkg)
	}
	addPackage(appPkg)
	var pending []pendingExternalCall
	externalTypes := map[string]bool{}
	scan := func(call *ast.CallExpr, info *types.Info) {
		fn := externalCallTarget(call, info)
		if fn == nil || fn.Pkg() == nil {
			return
		}
		targetPath := fn.Pkg().Path()
		if targetPath == appPath || targetPath == "github.com/metruzanca/gothic" {
			return
		}
		if strings.HasPrefix(targetPath, "github.com/metruzanca/gothic/") &&
			!strings.HasPrefix(targetPath, "github.com/metruzanca/gothic/ui") &&
			!strings.HasPrefix(targetPath, "github.com/metruzanca/gothic/kit") {
			return
		}
		if !strings.Contains(strings.Split(targetPath, "/")[0], ".") {
			return
		}
		if _, ok := loaded[targetPath]; !ok {
			loadedPkgs, err := packages.Load(cfg, targetPath)
			if err != nil || len(loadedPkgs) == 0 {
				return
			}
			addPackage(loadedPkgs[0])
		}
		pending = append(pending, pendingExternalCall{
			key: externalCallKey(fset, call.Fun.Pos()),
			fn:  fn,
		})
	}
	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]
		if pkg.TypesInfo == nil {
			continue
		}
		for name := range loaded[pkg.PkgPath].types {
			externalTypes[name] = true
		}
		isRoot := pkg.PkgPath == appPath
		for _, file := range pkg.Syntax {
			if isRoot {
				for _, decl := range file.Decls {
					fn, ok := decl.(*ast.FuncDecl)
					if !ok || fn.Body == nil || fn.Name.Name == "View" {
						continue
					}
					ast.Inspect(fn.Body, func(n ast.Node) bool {
						if call, ok := n.(*ast.CallExpr); ok {
							scan(call, pkg.TypesInfo)
						}
						return true
					})
				}
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					scan(call, pkg.TypesInfo)
				}
				return true
			})
		}
	}
	calls := map[string]appjs.ExternalCall{}
	funcs := map[string]*appjs.ExternalFunc{}
	sourceCache := map[string][]byte{}
	for _, call := range pending {
		key := call.fn.Pkg().Path() + ":" + typesReceiverType(call.fn) + "." + call.fn.Name()
		target, ok := funcs[key]
		if !ok {
			lp := loaded[call.fn.Pkg().Path()]
			if lp == nil {
				continue
			}
			decl := lp.funcs[typesReceiverType(call.fn)+"."+call.fn.Name()]
			if decl == nil || decl.Body == nil {
				continue
			}
			pos := lp.pkg.Fset.Position(decl.Pos())
			src, ok := sourceCache[pos.Filename]
			if !ok {
				data, err := os.ReadFile(pos.Filename)
				if err != nil {
					return nil, nil, fmt.Errorf("read external function source %s: %w", pos.Filename, err)
				}
				src = data
				sourceCache[pos.Filename] = src
			}
			target = &appjs.ExternalFunc{
				Name:            externalFuncName(call.fn),
				Decl:            decl,
				Fset:            lp.pkg.Fset,
				Source:          src,
				Method:          decl.Recv != nil,
				PointerReceiver: isPointerReceiver(decl.Recv),
			}
			funcs[key] = target
		}
		calls[call.key] = appjs.ExternalCall{Target: target}
	}
	return calls, externalTypes, nil
}

func externalCallTarget(call *ast.CallExpr, info *types.Info) *types.Func {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		if sel := info.Selections[fun]; sel != nil {
			if fn, ok := sel.Obj().(*types.Func); ok {
				return fn
			}
		}
		if fn, ok := info.Uses[fun.Sel].(*types.Func); ok {
			return fn
		}
	case *ast.Ident:
		if fn, ok := info.Uses[fun].(*types.Func); ok {
			return fn
		}
	}
	return nil
}

func externalCallKey(fset *token.FileSet, pos token.Pos) string {
	p := fset.PositionFor(pos, false)
	file := p.Filename
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	return fmt.Sprintf("%s:%d:%d", filepath.Clean(file), p.Line, p.Column)
}

func externalFuncName(fn *types.Func) string {
	pkg := ""
	if fn.Pkg() != nil {
		pkg = fn.Pkg().Path()
	}
	parts := strings.Split(pkg, "/")
	base := parts[len(parts)-1]
	recv := typesReceiverType(fn)
	name := "ext_" + sanitizeIdent(base) + "_"
	if recv != "" {
		name += sanitizeIdent(recv) + "_"
	}
	name += sanitizeIdent(fn.Name())
	return name
}

func typesReceiverType(fn *types.Func) string {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return ""
	}
	t := sig.Recv().Type()
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if named, ok := t.(*types.Named); ok {
		return named.Obj().Name()
	}
	s := t.String()
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimPrefix(s, "*")
}

func astReceiverType(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return astReceiverType(t.X)
	case *ast.IndexExpr:
		return astReceiverType(t.X)
	case *ast.IndexListExpr:
		return astReceiverType(t.X)
	}
	return ""
}

func sanitizeIdent(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "x"
	}
	return b.String()
}

func isPointerReceiver(recv *ast.FieldList) bool {
	if recv == nil || len(recv.List) == 0 {
		return false
	}
	_, ok := recv.List[0].Type.(*ast.StarExpr)
	return ok
}

func hasModule(dir string) bool {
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
