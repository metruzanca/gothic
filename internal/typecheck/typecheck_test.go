package typecheck

import (
	"go/token"
	"go/types"
	"testing"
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
