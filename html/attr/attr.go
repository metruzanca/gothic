// Package attr builds element attributes for gothic views.
package attr

import "github.com/metruzanca/gothic/internal/attribute"

// Attribute is one element attribute.
type Attribute = *attribute.Attribute

// Class adds a static class name.
func Class(name string) Attribute {
	return attribute.New(attribute.Static, "class", name)
}

// ClassIf adds name to the class list when cond is true.
func ClassIf(cond bool, name string) Attribute {
	return attribute.New(attribute.ClassToggle, name, cond)
}

// Attr adds a static attribute. An empty value renders a bare attribute.
func Attr(name, value string) Attribute {
	return attribute.New(attribute.Static, name, value)
}

// Bind binds an attribute to a dynamic value.
func Bind(name string, value any) Attribute {
	return attribute.New(attribute.Bind, name, value)
}

// Value binds the value attribute.
func Value(value any) Attribute { return Bind("value", value) }

// Checked binds the checked attribute.
func Checked(value any) Attribute { return Bind("checked", value) }

// Focus focuses the element when value is true.
func Focus(value any) Attribute {
	return attribute.New(attribute.Focus, "focus", value)
}

// Scroll scrolls the element into view when value becomes true.
func Scroll(value any) Attribute {
	return attribute.New(attribute.Scroll, "scroll", value)
}

// Route makes an anchor use client-side navigation.
func Route() Attribute { return attribute.New(attribute.Route, "", nil) }

// Visit makes an anchor fetch the next page and swap the app without a full load.
func Visit() Attribute { return attribute.New(attribute.Visit, "", nil) }

// Spread expands another attribute list into the current one.
func Spread(attrs []Attribute) Attribute {
	return attribute.SpreadAttrs(attrs)
}

// Popover syncs a native popover element with an open boolean.
func Popover(open any) Attribute { return attribute.New(attribute.Popover, "", open) }

// Dialog syncs a native dialog element with an open boolean.
func Dialog(open any) Attribute { return attribute.New(attribute.Dialog, "", open) }

// Roving adds arrow-key roving focus for matching descendants or the element.
func Roving(selector string, activate bool) Attribute {
	return attribute.New(attribute.Roving, selector, activate)
}
