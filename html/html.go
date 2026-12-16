// Package html builds gothic views with ordinary Go function calls.
//
// Elements are values. Attr is the attribute list, built with helpers from
// html/attr and html/event, and children are variadic element values. The
// server renders the tree directly; gothic generate compiles the same calls to
// JavaScript for the browser.
package html

import (
	"context"
	"io"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/internal/attribute"
)

// Attr is the list of attributes for one element.
type Attr []attr.Attribute

// Element constructors. Each returns a gothic.Component that renders one HTML
// element with the given attributes and children.

type rawNode struct{ value string }

func (n *rawNode) Render(ctx context.Context, w io.Writer) error {
	_, err := io.WriteString(w, n.value)
	return err
}

// Raw renders trusted static HTML markup verbatim.
func Raw(markup string) gothic.Component { return &rawNode{value: markup} }

func element(tag string, attrs Attr, children ...gothic.Component) gothic.Component {
	return &elementNode{tag: tag, attrs: attribute.Flatten(attrs), children: children}
}

// Div renders a div element.
func Div(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("div", attrs, children...)
}

// Section renders a section element.
func Section(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("section", attrs, children...)
}

// Header renders a header element.
func Header(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("header", attrs, children...)
}

// Footer renders a footer element.
func Footer(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("footer", attrs, children...)
}

// Ul renders a ul element.
func Ul(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("ul", attrs, children...)
}

// Li renders a li element.
func Li(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("li", attrs, children...)
}

// P renders a p element.
func P(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("p", attrs, children...)
}

// Span renders a span element.
func Span(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("span", attrs, children...)
}

// Strong renders a strong element.
func Strong(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("strong", attrs, children...)
}

// H1 renders an h1 element.
func H1(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("h1", attrs, children...)
}

// Label renders a label element.
func Label(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("label", attrs, children...)
}

// A renders an anchor element.
func A(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("a", attrs, children...)
}

// Button renders a button element.
func Button(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("button", attrs, children...)
}

// Input renders an input element.
func Input(attrs Attr) gothic.Component {
	return element("input", attrs)
}

// Textarea renders a textarea element.
func Textarea(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("textarea", attrs, children...)
}

// Select renders a select element.
func Select(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("select", attrs, children...)
}

// Option renders an option element.
func Option(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("option", attrs, children...)
}

// Form renders a form element.
func Form(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("form", attrs, children...)
}

// Dialog renders a dialog element.
func Dialog(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("dialog", attrs, children...)
}

// Details renders a details element.
func Details(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("details", attrs, children...)
}

// Summary renders a summary element.
func Summary(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("summary", attrs, children...)
}

// Dl renders a dl element.
func Dl(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("dl", attrs, children...)
}

// Dt renders a dt element.
func Dt(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("dt", attrs, children...)
}

// Dd renders a dd element.
func Dd(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("dd", attrs, children...)
}

// Br renders a br element.
func Br(attrs ...Attr) gothic.Component {
	var a Attr
	if len(attrs) > 0 {
		a = attrs[0]
	}
	return element("br", a)
}

// Main renders a main element.
func Main(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("main", attrs, children...)
}

// Article renders an article element.
func Article(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("article", attrs, children...)
}

// Nav renders a nav element.
func Nav(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("nav", attrs, children...)
}

// Aside renders an aside element.
func Aside(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("aside", attrs, children...)
}

// H2 renders an h2 element.
func H2(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("h2", attrs, children...)
}

// H3 renders an h3 element.
func H3(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("h3", attrs, children...)
}

// H4 renders an h4 element.
func H4(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("h4", attrs, children...)
}

// Img renders an img element.
func Img(attrs Attr) gothic.Component {
	return element("img", attrs)
}

// Ol renders an ol element.
func Ol(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("ol", attrs, children...)
}

// Pre renders a pre element.
func Pre(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("pre", attrs, children...)
}

// Code renders a code element.
func Code(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("code", attrs, children...)
}

// Em renders an em element.
func Em(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("em", attrs, children...)
}

// Blockquote renders a blockquote element.
func Blockquote(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("blockquote", attrs, children...)
}

// Hr renders an hr element.
func Hr(attrs Attr) gothic.Component {
	return element("hr", attrs)
}

// Table renders a table element.
func Table(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("table", attrs, children...)
}

// Thead renders a thead element.
func Thead(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("thead", attrs, children...)
}

// Tbody renders a tbody element.
func Tbody(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("tbody", attrs, children...)
}

// Tr renders a tr element.
func Tr(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("tr", attrs, children...)
}

// Th renders a th element.
func Th(attrs Attr, children ...gothic.Component) gothic.Component {
	return element("th", attrs, children...)
}

// Td renders a td element.
func Td(attrs Attr, children ...gothic.Component) gothic.Component {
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
func Tag(tag string, attrs Attr, children ...gothic.Component) gothic.Component {
	return element(tag, attrs, children...)
}
