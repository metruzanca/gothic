package gothic

import (
	"context"
	"encoding/json"
	"fmt"
)

// Procedure describes one generated server procedure.
type Procedure struct {
	// Name is the RPC name the client calls.
	Name string
	// Stream reports that Run returns a receive channel of events that the RPC
	// handler serializes as server-sent events.
	Stream bool
	// Bind decodes the request arguments into a pointer to the typed value.
	// It is nil for a procedure without arguments.
	Bind func(body []byte) (args any, err error)
	// Run calls the implementation with the bound arguments.
	Run func(ctx context.Context, args any) (result any, err error)
}

// ProcedureRegistrar registers server procedures. Generated code accepts a
// registrar, so a host can mount procedures however it likes: on a gothic
// server, on a framework router, or as a test double.
type ProcedureRegistrar interface {
	RegisterProcedure(p Procedure)
}

// ProcedureList collects procedures passed to a generated RegisterProcedures
// function. Pass it to RPC or Handler when a stdlib host mounts procedures.
type ProcedureList []Procedure

// RegisterProcedure appends p to the list.
func (l *ProcedureList) RegisterProcedure(p Procedure) {
	*l = append(*l, p)
}

// UnmarshalArg decodes the single argument sent by the client runtime into dst.
func UnmarshalArg(body []byte, dst any) error {
	var payload struct {
		Args []json.RawMessage `json:"args"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return BadRequest(fmt.Sprintf("gothic: decode arguments: %v", err))
	}
	if len(payload.Args) != 1 {
		return BadRequest(fmt.Sprintf("gothic: got %d arguments, want 1", len(payload.Args)))
	}
	if err := json.Unmarshal(payload.Args[0], dst); err != nil {
		return BadRequest(fmt.Sprintf("gothic: argument 0: %v", err))
	}
	return nil
}
