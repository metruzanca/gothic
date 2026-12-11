package gothic

import "context"

// ProcedureFunc handles a server procedure call. body is the JSON request body
// sent by the client runtime.
type ProcedureFunc func(ctx context.Context, body []byte) (any, error)

// ProcedureRegistrar registers server procedures. Generated code accepts a
// registrar, so a host can mount procedures however it likes: on a gothic
// server, on a framework router, or as a test double.
type ProcedureRegistrar interface {
	RegisterProcedure(name string, fn ProcedureFunc)
}
