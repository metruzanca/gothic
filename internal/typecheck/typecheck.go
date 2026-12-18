// Package typecheck validates the generated app with go/packages. It checks
// that procedure arguments and the state value can be encoded as JSON, and
// reports package type errors with their source positions.
package typecheck

import (
	"fmt"
	"go/types"

	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/internal/analysis"
)

// Dir type-checks the package in dir and validates app. It does nothing when
// the directory is not inside a Go module.
func Dir(dir string, app *goapp.App) error {
	if app == nil || !analysis.HasModule(dir) {
		return nil
	}
	pkg, err := analysis.NewLoader().LoadDir(dir)
	if err != nil {
		return fmt.Errorf("type check %s: %w", dir, err)
	}
	if pkgErr := pkg.Err(); pkgErr != nil {
		return fmt.Errorf("type check %s:\n%w", dir, pkgErr)
	}
	if pkg.Types == nil {
		return fmt.Errorf("type check %s: package has no type information", dir)
	}
	if err := checkProcedures(pkg, app); err != nil {
		return err
	}
	return checkState(pkg, app)
}

func checkProcedures(pkg *analysis.Package, app *goapp.App) error {
	if app.ProceduresType == "" {
		return nil
	}
	obj := pkg.Types.Scope().Lookup(app.ProceduresType)
	if obj == nil {
		return fmt.Errorf("type check: procedure interface %s not found", app.ProceduresType)
	}
	iface, ok := obj.Type().Underlying().(*types.Interface)
	if !ok {
		return fmt.Errorf("type check: %s is not an interface", app.ProceduresType)
	}
	for _, procedure := range app.Procedures {
		var method *types.Func
		for i := 0; i < iface.NumMethods(); i++ {
			candidate := iface.Method(i)
			if candidate.Name() == procedure.Name {
				method = candidate
				break
			}
		}
		if method == nil {
			return fmt.Errorf("type check: procedure %s is not a method of %s", procedure.Name, app.ProceduresType)
		}
		sig, ok := method.Type().(*types.Signature)
		if !ok {
			return fmt.Errorf("%s: procedure %s is not a function", pkg.Fset.Position(method.Pos()), procedure.Name)
		}
		if sig.Variadic() {
			return fmt.Errorf("%s: procedure %s has variadic parameters", pkg.Fset.Position(method.Pos()), procedure.Name)
		}
		if sig.Params().Len() < 1 || !isContextType(sig.Params().At(0).Type()) {
			return fmt.Errorf("%s: procedure %s must take context.Context as its first parameter", pkg.Fset.Position(method.Pos()), procedure.Name)
		}
		for i := 1; i < sig.Params().Len(); i++ {
			arg := sig.Params().At(i).Type()
			if !Serializable(arg) {
				return fmt.Errorf("%s: procedure %s argument %s cannot be encoded as JSON",
					pkg.Fset.Position(method.Pos()), procedure.Name, arg)
			}
		}
		results := sig.Results()
		switch results.Len() {
		case 1:
			if !isErrorType(results.At(0).Type()) {
				return fmt.Errorf("%s: procedure %s must return (T, error) or error", pkg.Fset.Position(method.Pos()), procedure.Name)
			}
		case 2:
			if !isErrorType(results.At(1).Type()) {
				return fmt.Errorf("%s: procedure %s second result must be error", pkg.Fset.Position(method.Pos()), procedure.Name)
			}
			result := results.At(0).Type()
			if procedure.Stream {
				ch, ok := result.Underlying().(*types.Chan)
				if !ok || ch.Dir() == types.SendOnly {
					return fmt.Errorf("%s: procedure %s stream result must be a receive channel", pkg.Fset.Position(method.Pos()), procedure.Name)
				}
				if !Serializable(ch.Elem()) {
					return fmt.Errorf("%s: procedure %s stream element cannot be encoded as JSON",
						pkg.Fset.Position(method.Pos()), procedure.Name)
				}
			} else if !Serializable(result) {
				return fmt.Errorf("%s: procedure %s result %s cannot be encoded as JSON",
					pkg.Fset.Position(method.Pos()), procedure.Name, result)
			}
		default:
			return fmt.Errorf("%s: procedure %s must return (T, error) or error", pkg.Fset.Position(method.Pos()), procedure.Name)
		}
	}
	return nil
}

func isContextType(t types.Type) bool {
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == "context" && named.Obj().Name() == "Context"
}

func isErrorType(t types.Type) bool {
	errorType := types.Universe.Lookup("error").Type()
	return types.Identical(t, errorType)
}

func checkState(pkg *analysis.Package, app *goapp.App) error {
	models := []string{}
	if app.ModelType != "" {
		models = append(models, app.ModelType)
	}
	for _, comp := range app.Components {
		if comp.ModelType != "" && comp.ModelType != app.ModelType {
			models = append(models, comp.ModelType)
		}
	}
	for _, modelType := range models {
		obj := pkg.Types.Scope().Lookup(modelType)
		if obj == nil {
			continue
		}
		method, _, _ := types.LookupFieldOrMethod(obj.Type(), true, pkg.Types, "GothicState")
		fn, ok := method.(*types.Func)
		if !ok {
			continue
		}
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.Results().Len() != 1 {
			return fmt.Errorf("%s: GothicState must return one value", pkg.Fset.Position(fn.Pos()))
		}
		if state := sig.Results().At(0).Type(); !Serializable(state) {
			return fmt.Errorf("%s: GothicState returns %s, which cannot be encoded as JSON",
				pkg.Fset.Position(fn.Pos()), state)
		}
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
