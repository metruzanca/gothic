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
	attrVisit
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

// Scroll scrolls the element into view when value becomes true.
func Scroll(value any) Attribute {
	return &attribute{kind: attrScroll, name: "scroll", value: value}
}

// Route makes an anchor use client-side navigation.
func Route() Attribute { return &attribute{kind: attrRoute} }

// Visit makes an anchor fetch the next page and swap the app without a full load.
func Visit() Attribute { return &attribute{kind: attrVisit} }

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

// OnFocus dispatches msg on focus.
func OnFocus(msg gothic.Msg) Attribute { return eventAttr("onfocus", msg) }

// OnKeyNav dispatches msg for navigation keys.
func OnKeyNav(msg gothic.Msg) Attribute { return eventAttr("onkeynav", msg) }

// OnKeyNavFunc dispatches the message returned by fn for navigation keys.
func OnKeyNavFunc(fn func(gothic.Event) gothic.Msg) Attribute { return eventAttr("onkeynav", fn) }

// OnScroll dispatches the message returned by fn on scroll.
func OnScroll(fn func(gothic.Event) gothic.Msg) Attribute { return eventAttr("onscroll", fn) }

// OnMouseEnter dispatches msg when the pointer enters the element.
func OnMouseEnter(msg gothic.Msg) Attribute { return eventAttr("onmouseenter", msg) }

// OnMouseLeave dispatches msg when the pointer leaves the element.
func OnMouseLeave(msg gothic.Msg) Attribute { return eventAttr("onmouseleave", msg) }

// OnMouseDown dispatches msg when the pointer is pressed on the element.
func OnMouseDown(msg gothic.Msg) Attribute { return eventAttr("onmousedown", msg) }

// OnChange dispatches the message returned by fn on change.
func OnChange(fn func(gothic.Event) gothic.Msg) Attribute { return eventAttr("onchange", fn) }

// OnChangeMsg dispatches msg on change.
func OnChangeMsg(msg gothic.Msg) Attribute { return eventAttr("onchange", msg) }

// OnInput dispatches the message returned by fn on input.
func OnInput(fn func(gothic.Event) gothic.Msg) Attribute { return eventAttr("oninput", fn) }

// OnInputMsg dispatches msg on input.
func OnInputMsg(msg gothic.Msg) Attribute { return eventAttr("oninput", msg) }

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

// Textarea renders a textarea element.
func Textarea(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("textarea", attrs, children...)
}

// Select renders a select element.
func Select(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("select", attrs, children...)
}

// Option renders an option element.
func Option(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("option", attrs, children...)
}

// Form renders a form element.
func Form(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("form", attrs, children...)
}

// Details renders a details element.
func Details(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("details", attrs, children...)
}

// Summary renders a summary element.
func Summary(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("summary", attrs, children...)
}

// Dl renders a dl element.
func Dl(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("dl", attrs, children...)
}

// Dt renders a dt element.
func Dt(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("dt", attrs, children...)
}

// Dd renders a dd element.
func Dd(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("dd", attrs, children...)
}

// Br renders a br element.
func Br(attrs ...Attrs) gothic.Component {
	var a Attrs
	if len(attrs) > 0 {
		a = attrs[0]
	}
	return element("br", a)
}

// Main renders a main element.
func Main(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("main", attrs, children...)
}

// Article renders an article element.
func Article(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("article", attrs, children...)
}

// Nav renders a nav element.
func Nav(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("nav", attrs, children...)
}

// Aside renders an aside element.
func Aside(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("aside", attrs, children...)
}

// H2 renders an h2 element.
func H2(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("h2", attrs, children...)
}

// H3 renders an h3 element.
func H3(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("h3", attrs, children...)
}

// H4 renders an h4 element.
func H4(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("h4", attrs, children...)
}

// Img renders an img element.
func Img(attrs Attrs) gothic.Component {
	return element("img", attrs)
}

// Ol renders an ol element.
func Ol(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("ol", attrs, children...)
}

// Pre renders a pre element.
func Pre(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("pre", attrs, children...)
}

// Code renders a code element.
func Code(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("code", attrs, children...)
}

// Em renders an em element.
func Em(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("em", attrs, children...)
}

// Blockquote renders a blockquote element.
func Blockquote(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("blockquote", attrs, children...)
}

// Hr renders an hr element.
func Hr(attrs Attrs) gothic.Component {
	return element("hr", attrs)
}

// Table renders a table element.
func Table(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("table", attrs, children...)
}

// Thead renders a thead element.
func Thead(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("thead", attrs, children...)
}

// Tbody renders a tbody element.
func Tbody(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("tbody", attrs, children...)
}

// Tr renders a tr element.
func Tr(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("tr", attrs, children...)
}

// Th renders a th element.
func Th(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("th", attrs, children...)
}

// Td renders a td element.
func Td(attrs Attrs, children ...gothic.Component) gothic.Component {
	return element("td", attrs, children...)
}

// Static renders constant text with no client binding.
func Static(text string) gothic.Component {
	return &staticTextNode{value: text}
}

// Children renders child components inline in a pure component.
func Children(children ...gothic.Component) gothic.Component {
	return &childrenNode{children: children}
}

// Group renders multiple components as one component expression.
func Group(children ...gothic.Component) gothic.Component {
	return &childrenNode{children: children}
}

// On binds an event by DOM event name or shortcut (click, input, enter, escape,
// keynav) to a message value.
func On(event string, msg gothic.Msg) Attribute {
	return eventAttr("on"+event, msg)
}

// OnFunc binds an event to a handler that receives the browser event.
func OnFunc(event string, fn func(gothic.Event) gothic.Msg) Attribute {
	return eventAttr("on"+event, fn)
}

// Slot renders the children region of a stateful component.
func Slot(children ...gothic.Component) gothic.Component {
	return &childrenNode{children: children, slot: true}
}

// Text renders dynamic text. The value is escaped on the server and tracked
// through a text marker for client updates.
func Text(value any) gothic.Component {
	return &textNode{value: value}
}

// Island wraps a stateful component model without props.
func Island[M any](model M, children ...gothic.Component) gothic.Component {
	return &islandNode{model: model, children: children}
}

// IslandProps wraps a stateful component model with props.
func IslandProps[M any, P any](model M, props P, children ...gothic.Component) gothic.Component {
	return &islandNode{model: model, props: props, hasProps: true, children: children}
}

// IslandNamed wraps a stateful component model without props under an explicit
// component name.
func IslandNamed(name string, model any, children ...gothic.Component) gothic.Component {
	return &islandNode{model: model, component: name, children: children}
}

// IslandPropsNamed wraps a stateful component model with props under an
// explicit component name.
func IslandPropsNamed(name string, model any, props any, children ...gothic.Component) gothic.Component {
	return &islandNode{model: model, props: props, hasProps: true, component: name, children: children}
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

// Emit sends msg to the parent app from a stateful component event.
func Emit(msg gothic.Msg) gothic.Msg {
	return msg
}

// Tag renders a custom element by tag name.
func Tag(tag string, attrs Attrs, children ...gothic.Component) gothic.Component {
	return element(tag, attrs, children...)
}

// EventKey returns the keyboard key for an event expression passed through a
// component prop. It is compiled to event.key in the browser.
func EventKey() string { return "" }

// EventTargetValue returns the event target value in the browser.
func EventTargetValue() string { return "" }

// EventTargetChecked returns the event target checked state in the browser.
func EventTargetChecked() bool { return false }

// EventTargetScrollTop returns the event target scroll position in the browser.
func EventTargetScrollTop() int { return 0 }
