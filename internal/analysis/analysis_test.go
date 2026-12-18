package analysis

import (
	"go/ast"
	"os"
	"path/filepath"
	"testing"
)

func TestTypedResolverResolvesAliasesAndShadowing(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/alias\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := `package alias

import s "strings"

type helper struct{}

func (helper) Build() string { return "" }

func aliasCall() string { return s.ToLower("A") }

func shadowCall() string {
	route := helper{}
	return route.Build()
}
`
	if err := os.WriteFile(filepath.Join(dir, "alias.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	loader := NewLoader()
	pkg, err := loader.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	resolver := pkg.Resolver()
	if !resolver.Typed() {
		t.Fatal("typed package did not enable the typed resolver")
	}
	var aliasSel, shadowSel *ast.SelectorExpr
	ast.Inspect(pkg.Files[0].AST, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		switch sel.Sel.Name {
		case "ToLower":
			aliasSel = sel
		case "Build":
			shadowSel = sel
		}
		return true
	})
	if aliasSel == nil || shadowSel == nil {
		t.Fatalf("selectors not found: alias=%v shadow=%v", aliasSel, shadowSel)
	}
	if path, ok := resolver.PackagePathForSelector(aliasSel); !ok || path != "strings" {
		t.Fatalf("aliased selector resolved to %q, %v; want strings", path, ok)
	}
	if path, ok := resolver.PackagePathForSelector(shadowSel); ok {
		t.Fatalf("shadowed selector resolved to package %q", path)
	}
	call, ok := resolver.CallTarget(&ast.CallExpr{Fun: aliasSel})
	if !ok || call.PackagePath != "strings" || call.Name != "ToLower" {
		t.Fatalf("aliased call target = %+v, %v", call, ok)
	}
	if _, ok := resolver.CallTarget(&ast.CallExpr{Fun: shadowSel}); !ok {
		t.Fatal("method call target was not resolved")
	}
}

func TestSyntaxResolverUsesImportAliasesAndCanonicalPackages(t *testing.T) {
	loader := NewLoader()
	pkg, err := loader.LoadSource("view.go", []byte(`package app

import (
	s "strings"
	"github.com/metruzanca/gothic/route"
)

func view() string {
	return s.ToLower(route.Params("/", "/")["id"])
}
`))
	if err != nil {
		t.Fatal(err)
	}
	resolver := pkg.Resolver()
	if resolver.Typed() {
		t.Fatal("syntax-only source should not be typed")
	}
	var aliasSel, canonicalSel *ast.SelectorExpr
	ast.Inspect(pkg.Files[0].AST, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if sel.Sel.Name == "ToLower" {
			aliasSel = sel
		}
		if sel.Sel.Name == "Params" {
			canonicalSel = sel
		}
		return true
	})
	if aliasSel == nil || canonicalSel == nil {
		t.Fatal("selectors not found")
	}
	if path, ok := resolver.PackagePathForSelector(aliasSel); !ok || path != "strings" {
		t.Fatalf("import alias resolved to %q, %v", path, ok)
	}
	if path, ok := resolver.PackagePathForSelector(canonicalSel); !ok || path != "github.com/metruzanca/gothic/route" {
		t.Fatalf("canonical selector resolved to %q, %v", path, ok)
	}
}
