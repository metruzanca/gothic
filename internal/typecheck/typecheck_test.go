package typecheck

import (
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/metruzanca/gothic/goapp"
)

func TestSerializable(t *testing.T) {
	funcType := types.NewSignatureType(nil, nil, nil, types.NewTuple(), types.NewTuple(), false)
	structType := types.NewStruct(
		[]*types.Var{
			types.NewField(token.NoPos, nil, "Name", types.Typ[types.String], false),
			types.NewField(token.NoPos, nil, "Items", types.NewSlice(types.Typ[types.Int]), false),
		},
		[]string{"", ""},
	)
	badStruct := types.NewStruct(
		[]*types.Var{
			types.NewField(token.NoPos, nil, "Run", funcType, false),
		},
		[]string{""},
	)
	hiddenBadStruct := types.NewStruct(
		[]*types.Var{
			types.NewField(token.NoPos, nil, "run", funcType, false),
		},
		[]string{""},
	)
	cases := []struct {
		name string
		typ  types.Type
		want bool
	}{
		{"string", types.Typ[types.String], true},
		{"int", types.Typ[types.Int], true},
		{"complex", types.Typ[types.Complex128], false},
		{"pointer", types.NewPointer(types.Typ[types.String]), true},
		{"slice", types.NewSlice(types.Typ[types.Int]), true},
		{"map string", types.NewMap(types.Typ[types.String], types.Typ[types.Int]), true},
		{"map bool", types.NewMap(types.Typ[types.Bool], types.Typ[types.Int]), false},
		{"chan", types.NewChan(types.SendRecv, types.Typ[types.Int]), false},
		{"func", funcType, false},
		{"struct", structType, true},
		{"struct func field", badStruct, false},
		{"struct hidden func field", hiddenBadStruct, true},
		{"interface", types.NewInterfaceType(nil, nil), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Serializable(c.typ); got != c.want {
				t.Errorf("Serializable(%s) = %v, want %v", c.typ, got, c.want)
			}
		})
	}
}

func writeTypecheckModule(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/typecheck\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDirValidatesAllProcedureShapes(t *testing.T) {
	dir := writeTypecheckModule(t, `package app

import "context"

type Model struct{}

type Procedures interface {
	Zero(ctx context.Context) error
	Multi(ctx context.Context, id int, label string) (string, error)
}
`)
	app := &goapp.App{
		ModelType:      "Model",
		ProceduresType: "Procedures",
		Procedures: []goapp.Procedure{
			{Name: "Zero"},
			{Name: "Multi", Params: []goapp.Param{{Name: "id", Type: "int"}, {Name: "label", Type: "string"}}, ResultType: "string"},
		},
	}
	if err := Dir(dir, app); err != nil {
		t.Fatalf("valid procedures failed: %v", err)
	}
}

func TestDirRejectsInvalidProcedureArgumentAndResult(t *testing.T) {
	dir := writeTypecheckModule(t, `package app

import "context"

type Model struct{}

type Procedures interface {
	BadArg(ctx context.Context, fn func()) error
	BadResult(ctx context.Context) (func(), error)
}
`)
	for _, name := range []string{"BadArg", "BadResult"} {
		app := &goapp.App{ModelType: "Model", ProceduresType: "Procedures", Procedures: []goapp.Procedure{{Name: name}}}
		if err := Dir(dir, app); err == nil {
			t.Errorf("procedure %s passed typecheck", name)
		}
	}
}

func TestDirRejectsInvalidGothicState(t *testing.T) {
	dir := writeTypecheckModule(t, `package app

type Model struct{}

func (Model) GothicState() func() { return nil }
`)
	app := &goapp.App{ModelType: "Model"}
	if err := Dir(dir, app); err == nil {
		t.Fatal("invalid GothicState passed typecheck")
	}
}

func TestDirRejectsPackageTypeErrors(t *testing.T) {
	dir := writeTypecheckModule(t, `package app

type Model struct{}

func broken() { missing() }
`)
	if err := Dir(dir, &goapp.App{ModelType: "Model"}); err == nil {
		t.Fatal("package with type errors passed typecheck")
	}
}
