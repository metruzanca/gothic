// Package html builds gothic views with ordinary Go function calls.
//
// Elements are values. Attributes are a separate list, and children are
// variadic element values. The server renders the tree directly; gothic
// generate compiles the same calls to JavaScript for the browser.
package html

import "github.com/metruzanca/gothic"

// Attrs is a list of element attributes.
type Attrs []Attribute

// Attribute is one element attribute.
type Attribute interface {
	attr()
}

type attrKind int

const (
	attrStatic attrKind = iota
	attrBind
	attrClassToggle
	attrEvent
	attrFocus
	attrScroll
	attrRoute
)

type attribute struct {
	kind   attrKind
	name   string
	value  any
	marker int
}

func (*attribute) attr() {}

// Class adds a static class name.
func Class(name string) Attribute {
	return &attribute{kind: attrStatic, name: "class", value: name}
}

// ClassIf adds name to the class list when cond is true.
func ClassIf(cond bool, name string) Attribute {
	return &attribute{kind: attrClassToggle, name: name, value: cond}
}

// Attr adds a static attribute. An empty value renders a bare attribute.
func Attr(name, value string) Attribute {
	return &attribute{kind: attrStatic, name: name, value: value}
}

// Bind binds an attribute to a dynamic value.
func Bind(name string, value any) Attribute {
	return &attribute{kind: attrBind, name: name, value: value}
}

// Value binds the value attribute.
func Value(value any) Attribute { return Bind("value", value) }

// Checked binds the checked attribute.
func Checked(value any) Attribute { return Bind("checked", value) }

// Focus focuses the element when value is true.
func Focus(value any) Attribute {
	return &attribute{kind: attrFocus, name: "focus", value: value}
}

// Route makes an anchor use client-side navigation.
func Route() Attribute { return &attribute{kind: attrRoute} }

// OnClick dispatches msg on click.
func OnClick(msg gothic.Msg) Attribute { return eventAttr("onclick", msg) }

// OnEnter dispatches msg on Enter keydown.
func OnEnter(msg gothic.Msg) Attribute { return eventAttr("onenter", msg) }

// OnEscape dispatches msg on Escape keydown.
func OnEscape(msg gothic.Msg) Attribute { return eventAttr("onescape", msg) }

// OnBlur dispatches msg on blur.
func OnBlur(msg gothic.Msg) Attribute { return eventAttr("onblur", msg) }

// OnDblClick dispatches msg on double click.
func OnDblClick(msg gothic.Msg) Attribute { return eventAttr("ondblclick", msg) }

// OnChange dispatches the message returned by fn on change.
func OnChange(fn func(gothic.Event) gothic.Msg) Attribute { return eventAttr("onchange", fn) }

// OnInput dispatches the message returned by fn on input.
func OnInput(fn func(gothic.Event) gothic.Msg) Attribute { return eventAttr("oninput", fn) }

func eventAttr(name string, value any) Attribute {
	return &attribute{kind: attrEvent, name: name, value: value}
}

// Element constructors. Each returns a gothic.Component that renders one HTML
// element with the given attributes and children.

func element(tag string, attrs Attrs, children ...gothic.Component) gothic.Component {
	return &elementNode{tag: tag, attrs: attrs, children: children}
}

// Div renders a div element.
func Div(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("div", attrs, children...)
}

// Section renders a section element.
func Section(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("section", attrs, children...)
}

// Header renders a header element.
func Header(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("header", attrs, children...)
}

// Footer renders a footer element.
func Footer(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("footer", attrs, children...)
}

// Ul renders a ul element.
func Ul(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("ul", attrs, children...)
}

// Li renders a li element.
func Li(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("li", attrs, children...)
}

// P renders a p element.
func P(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("p", attrs, children...)
}

// Span renders a span element.
func Span(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("span", attrs, children...)
}

// Strong renders a strong element.
func Strong(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("strong", attrs, children...)
}

// H1 renders an h1 element.
func H1(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("h1", attrs, children...)
}

// Label renders a label element.
func Label(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("label", attrs, children...)
}

// A renders an anchor element.
func A(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("a", attrs, children...)
}

// Button renders a button element.
func Button(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("button", attrs, children...)
}

// Input renders an input element.
func Input(attrs Attrs) gothic.Component {
	return element("input", attrs)
}

// Static renders constant text with no client binding.
func Static(text string) gothic.Component {
	return &staticTextNode{value: text}
}

// Text renders dynamic text. The value is escaped on the server and tracked
// through a text marker for client updates.
func Text(value any) gothic.Component {
	return &textNode{value: value}
}

// If renders then when cond is true, otherwise else.
func If(cond bool, then gothic.Component, otherwise ...gothic.Component) gothic.Component {
	n := &ifNode{cond: cond, then: then}
	if len(otherwise) > 0 {
		n.otherwise = otherwise[0]
	}
	return n
}

// For renders one item per slice entry. The render callback receives the item
// and its index.
func For[T any](items []T, render func(T, int) gothic.Component) gothic.Component {
	return &listNode{
		count: len(items),
		item: func(i int) gothic.Component {
			return render(items[i], i)
		},
	}
}

// Keyed gives a list item its reconciliation key.
func Keyed(key any, child gothic.Component) gothic.Component {
	return &keyedNode{key: key, child: child}
}

// Tag renders a custom element by tag name.
func Tag(tag string, attrs Attrs, children ...gothic.Component) gothic.Component {
	return element(tag, attrs, children...)
}
