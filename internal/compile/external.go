package compile

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/metruzanca/gothic/generator/appjs"
	"github.com/metruzanca/gothic/internal/analysis"
)

type pendingExternalCall struct {
	call *ast.CallExpr
	fn   *types.Func
}

func loadExternalCalls(appPkg *analysis.Package, loader *analysis.Loader) (map[token.Pos]appjs.ExternalCall, map[string]bool, error) {
	if appPkg == nil || !analysis.HasModule(appPkg.Dir) {
		return nil, nil, nil
	}
	resolver := appPkg.Resolver()
	appPath := appPkg.Path
	loaded := map[string]*analysis.Package{appPath: appPkg}
	var queue []*analysis.Package
	queue = append(queue, appPkg)
	externalTypes := map[string]bool{}
	addedTypes := map[string]bool{}
	var pending []pendingExternalCall
	collectTypes := func(pkg *analysis.Package) {
		for _, file := range pkg.Files {
			for _, decl := range file.AST.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}
				for _, spec := range genDecl.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok {
						externalTypes[ts.Name.Name] = true
					}
				}
			}
		}
	}
	collectTypes(appPkg)

	scanFile := func(file *analysis.File, root bool) {
		ast.Inspect(file.AST, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if ok {
				if root && fn.Name.Name == "View" {
					return false
				}
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			target, ok := resolver.CallTarget(call)
			if !ok || target.Func == nil || target.Func.Pkg() == nil {
				return true
			}
			targetPath := target.Func.Pkg().Path()
			if targetPath == appPath || targetPath == "github.com/metruzanca/gothic" {
				return true
			}
			if strings.HasPrefix(targetPath, "github.com/metruzanca/gothic/") &&
				!strings.HasPrefix(targetPath, "github.com/metruzanca/gothic/ui") &&
				!strings.HasPrefix(targetPath, "github.com/metruzanca/gothic/kit") {
				return true
			}
			if !strings.Contains(strings.Split(targetPath, "/")[0], ".") {
				return true
			}
			if _, ok := loaded[targetPath]; !ok {
				pkg, err := loader.LoadImport(appPkg.Dir, targetPath)
				if err != nil || pkg == nil {
					return true
				}
				loaded[targetPath] = pkg
				queue = append(queue, pkg)
			}
			pending = append(pending, pendingExternalCall{call: call, fn: target.Func})
			return true
		})
	}

	for _, file := range appPkg.Files {
		scanFile(file, true)
	}
	// Scan newly loaded packages for nested external calls and type names.
	scanned := map[string]bool{appPath: true}
	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]
		if scanned[pkg.Path] {
			continue
		}
		scanned[pkg.Path] = true
		if !addedTypes[pkg.Path] {
			addedTypes[pkg.Path] = true
			collectTypes(pkg)
		}
		for _, file := range pkg.Files {
			// scanFile always scans appPkg with root=false unless this is appPkg.
			scanFile(file, false)
		}
	}

	calls := map[token.Pos]appjs.ExternalCall{}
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
			decl, file := findFuncDecl(lp, call.fn)
			if decl == nil || decl.Body == nil || file == nil {
				continue
			}
			src, ok := sourceCache[file.Path]
			if !ok {
				src = file.Src
				sourceCache[file.Path] = src
			}
			target = &appjs.ExternalFunc{
				Name:            externalFuncName(call.fn),
				Decl:            decl,
				Fset:            lp.Fset,
				Source:          src,
				Method:          decl.Recv != nil,
				PointerReceiver: isPointerReceiver(decl.Recv),
			}
			funcs[key] = target
		}
		calls[call.call.Fun.Pos()] = appjs.ExternalCall{Target: target}
	}
	return calls, externalTypes, nil
}

func findFuncDecl(pkg *analysis.Package, fn *types.Func) (*ast.FuncDecl, *analysis.File) {
	recvType := typesReceiverType(fn)
	for _, file := range pkg.Files {
		for _, decl := range file.AST.Decls {
			fnDecl, ok := decl.(*ast.FuncDecl)
			if !ok || fnDecl.Name == nil || fnDecl.Name.Name != fn.Name() {
				continue
			}
			recv := ""
			if fnDecl.Recv != nil && len(fnDecl.Recv.List) > 0 {
				recv = astReceiverType(fnDecl.Recv.List[0].Type)
			}
			if recv == recvType {
				return fnDecl, file
			}
		}
	}
	return nil, nil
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
