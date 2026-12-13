package gothic

// StateOf returns the value serialized into the page for hydration. A model can
// implement GothicState() any to choose the fields the client receives,
// excluding large or server-only state.
func StateOf(model any) any {
	if state, ok := model.(interface{ GothicState() any }); ok {
		return state.GothicState()
	}
	return model
}
