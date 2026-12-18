package gothiclaravel

import core "github.com/metruzanca/gothic"

// The gothic surface Laravel app code declares in its Go types and views.
// Importing this package gives a Laravel app one gothic identifier; the core
// package stays an implementation detail for generated code.
type (
	// Model is the app model, with Init, Update, and View.
	Model = core.Model
	// Msg is any value delivered to Update.
	Msg = core.Msg
	// Cmd performs work and returns a Msg.
	Cmd = core.Cmd
	// Component renders HTML.
	Component = core.Component
	// ComponentFunc adapts a function to a Component.
	ComponentFunc = core.ComponentFunc
	// RPCService marks an interface as the app's procedures.
	RPCService = core.RPCService
	// Children marks a props field that receives child markup.
	Children = core.Children
	// PropsChanged is delivered when a stateful component's props change.
	PropsChanged = core.PropsChanged
	// Error is the HTTP-aware error procedures return.
	Error = core.Error
	// ProcedureRegistrar mounts generated procedures.
	ProcedureRegistrar = core.ProcedureRegistrar
)

// Batch runs commands concurrently in the browser.
var Batch = core.Batch

// Sequence runs commands in order in the browser.
var Sequence = core.Sequence

// Emit sends a message from a stateful component to the app.
var Emit = core.Emit

// Invalid reports a validation failure with per-field messages.
var Invalid = core.Invalid

// Errorf builds an Error with a formatted message.
var Errorf = core.Errorf
