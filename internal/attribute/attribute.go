// Package attribute holds the shared representation of view attributes for
// the attr, event, and html packages.
package attribute

// Kind identifies how an attribute behaves during rendering and hydration.
type Kind uint8

const (
	Static Kind = iota
	Bind
	ClassToggle
	Event
	Focus
	Scroll
	Route
	Visit
)

// Attribute is one element attribute.
type Attribute struct {
	kind   Kind
	name   string
	value  any
	marker int
}

// New creates an attribute.
func New(kind Kind, name string, value any) *Attribute {
	return &Attribute{kind: kind, name: name, value: value}
}

// Inspect returns the attribute data. A nil attribute reports ok false.
func Inspect(a *Attribute) (kind Kind, name string, value any, ok bool) {
	if a == nil {
		return 0, "", nil, false
	}
	return a.kind, a.name, a.value, true
}

// Marker returns the renderer-assigned marker for the attribute.
func Marker(a *Attribute) int {
	if a == nil {
		return 0
	}
	return a.marker
}

// SetMarker assigns the renderer marker for the attribute.
func SetMarker(a *Attribute, marker int) {
	if a != nil {
		a.marker = marker
	}
}
