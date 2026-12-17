// Package typecheck validates the generated app with go/packages. It checks
// that procedure arguments and the state value can be encoded as JSON, and
// reports package type errors with their source positions.
package typecheck

import (
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"github.com/metruzanca/gothic/goapp"
	"golang.org/x/tools/go/packages"
)

// Dir type-checks the package in dir and validates app. It does nothing when
// the directory is not inside a Go module.
func Dir(dir string, app *goapp.App) error {
	if app == nil || !hasModule(dir) {
		return nil
	}
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedFiles,
		Dir:  dir,
	}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil
	}
	if len(pkgs) == 0 {
		return nil
	}
	pkg := pkgs[0]
	if len(pkg.Errors) > 0 {
		messages := make([]string, len(pkg.Errors))
		for i, pkgErr := range pkg.Errors {
			messages[i] = pkgErr.Error()
		}
		return fmt.Errorf("type check %s:\n%s", dir, strings.Join(messages, "\n"))
	}
	if err := checkProcedures(pkg, app); err != nil {
		return err
	}
	return checkState(pkg, app)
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

func checkProcedures(pkg *packages.Package, app *goapp.App) error {
	if app.ProceduresType == "" {
		return nil
	}
	obj := pkg.Types.Scope().Lookup(app.ProceduresType)
	if obj == nil {
		return nil
	}
	iface, ok := obj.Type().Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	for _, procedure := range app.Procedures {
		for i := 0; i < iface.NumMethods(); i++ {
			method := iface.Method(i)
			if method.Name() != procedure.Name {
				continue
			}
			sig, ok := method.Type().(*types.Signature)
			if !ok || sig.Params().Len() != 2 {
				continue
			}
			arg := sig.Params().At(1).Type()
			if !Serializable(arg) {
				return fmt.Errorf("%s: procedure %s argument %s cannot be encoded as JSON",
					pkg.Fset.Position(method.Pos()), procedure.Name, arg)
			}
			if procedure.Stream {
				ch, ok := sig.Results().At(0).Type().Underlying().(*types.Chan)
				if !ok || !Serializable(ch.Elem()) {
					return fmt.Errorf("%s: procedure %s stream element cannot be encoded as JSON",
						pkg.Fset.Position(method.Pos()), procedure.Name)
				}
			}
		}
	}
	return nil
}

func checkState(pkg *packages.Package, app *goapp.App) error {
	if app.ModelType == "" {
		return nil
	}
	obj := pkg.Types.Scope().Lookup(app.ModelType)
	if obj == nil {
		return nil
	}
	method, _, _ := types.LookupFieldOrMethod(obj.Type(), true, pkg.Types, "GothicState")
	fn, ok := method.(*types.Func)
	if !ok {
		return nil
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Results().Len() != 1 {
		return fmt.Errorf("%s: GothicState must return one value", pkg.Fset.Position(fn.Pos()))
	}
	if state := sig.Results().At(0).Type(); !Serializable(state) {
		return fmt.Errorf("%s: GothicState returns %s, which cannot be encoded as JSON",
			pkg.Fset.Position(fn.Pos()), state)
	}
	return nil
}

// Serializable reports whether encoding/json can encode and decode a value of
// type t.
func Serializable(t types.Type) bool {
	return serializable(t, map[types.Type]bool{})
}

func serializable(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	if seen[t] {
		return true
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch u.Kind() {
		case types.Invalid, types.Complex64, types.Complex128, types.UnsafePointer:
			return false
		}
		return true
	case *types.Pointer:
		return serializable(u.Elem(), seen)
	case *types.Slice:
		return serializable(u.Elem(), seen)
	case *types.Array:
		return serializable(u.Elem(), seen)
	case *types.Map:
		return jsonKey(u.Key()) && serializable(u.Elem(), seen)
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			field := u.Field(i)
			if !field.Exported() {
				continue
			}
			if !serializable(field.Type(), seen) {
				return false
			}
		}
		return true
	case *types.Interface:
		return true
	default:
		return false
	}
}

func jsonKey(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.String,
		types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64:
		return true
	}
	return false
}
