// Package parser defines the view AST and component expansion used by the
// client compiler.
package parser

import (
	"go/ast"

	"github.com/metruzanca/gothic/internal/analysis"
	"github.com/metruzanca/gothic/internal/attribute"
)

// File is a translated view file.
type File struct {
	Package   string
	Templates []*Template
	Resolver  *analysis.Resolver
}

// Param is a named view parameter.
type Param struct {
	Name     string
	Type     string
	Optional bool
}

// Template is a view declared with view.
type Template struct {
	NodePosition
	Name      string
	Params    string
	ParamList []Param
	Children  []Node
	// Stateful is set by the compiler for component roots with their own model.
	Stateful bool
	// AcceptsChildren is set when the component props declare gothic.Children.
	AcceptsChildren bool
	// RendersChildren is set when the component view renders { props.Children }.
	RendersChildren bool
	// Resolver locates source positions for expressions in this view.
	Resolver *analysis.Resolver
}

// NodePosition is the source location of a view node.
type NodePosition struct {
	File   string
	Line   int
	Col    int
	Source string
}

// Position returns the source location of the node.
func (p NodePosition) Position() (string, int, int) {
	return p.File, p.Line, p.Col
}

// SourcePos returns the full source position, including the source line.
func (p NodePosition) SourcePos() NodePosition {
	return p
}

// Node is a template body node.
type Node interface {
	node()
	Position() (string, int, int)
	SourcePos() NodePosition
}

// Element is an HTML element.
type Element struct {
	NodePosition
	Name       string
	Key        ast.Expr
	Attributes []Attribute
	Children   []Node
}

func (*Element) node() {}

// Text is literal text.
type Text struct {
	NodePosition
	Value string
}

func (*Text) node() {}

// Raw is trusted static HTML markup.
type Raw struct {
	NodePosition
	Value string
}

func (*Raw) node() {}

// Interpolation is an inline { expression } node.
type Interpolation struct {
	NodePosition
	Expr ast.Expr
}

func (*Interpolation) node() {}

// For renders a list. X is a real Go expression, normally a state identifier.
type For struct {
	NodePosition
	Key      string
	Value    string
	X        ast.Expr
	Children []Node
}

func (*For) node() {}

// If renders one branch based on a Go condition.
type If struct {
	NodePosition
	Cond ast.Expr
	Then []Node
	Else []Node
}

func (*If) node() {}

// ChildContent marks where a pure component's children are inserted.
type ChildContent struct {
	NodePosition
}

func (*ChildContent) node() {}

// Fragment groups multiple sibling nodes without adding an element.
type Fragment struct {
	NodePosition
	Children []Node
}

func (*Fragment) node() {}

// ComponentCall invokes a component view with named props and optional children.
type ComponentCall struct {
	NodePosition
	Name           string
	Key            ast.Expr
	Args           []ast.Expr
	Props          []Prop
	Children       []Node
	SpreadChildren bool
}

func (*ComponentCall) node() {}

// Prop is a component prop.
type Prop struct {
	Name  string
	Value ast.Expr
	// Attrs is set when the prop value is an html.Attr literal translated at
	// the call site.
	Attrs []Attribute
}

// Attribute is an element attribute.
type Attribute interface {
	attr()
}

// ConstantAttr is a name or name="value" attribute.
type ConstantAttr struct {
	Name  string
	Value string
}

func (*ConstantAttr) attr() {}

// KeyAttr declares a list key for an element.
type KeyAttr struct {
	Expr ast.Expr
}

func (*KeyAttr) attr() {}

// EventAttr is an on<event>={ expression } attribute.
type EventAttr struct {
	Name string
	Expr ast.Expr
}

func (*EventAttr) attr() {}

// ExprAttr is a dynamic attribute such as value={ expr } or checked={ expr }.
type ExprAttr struct {
	Name string
	Kind attribute.Kind
	Expr ast.Expr
}

func (*ExprAttr) attr() {}

// ClassToggleAttr is a class:name={ expression } attribute.
type ClassToggleAttr struct {
	Name string
	Expr ast.Expr
}

func (*ClassToggleAttr) attr() {}

// RouteAttr marks an anchor for client-side navigation.
type RouteAttr struct{}

func (*RouteAttr) attr() {}

// VisitAttr marks an anchor for a soft server page visit.
type VisitAttr struct{}

func (*VisitAttr) attr() {}

// RovingAttr adds arrow-key roving focus inside an element.
type RovingAttr struct {
	Selector string
	Activate bool
}

func (*RovingAttr) attr() {}

// SpreadAttr expands an attribute list passed through component props.
// Expr names a prop field, such as props.Attrs.
type SpreadAttr struct {
	Expr ast.Expr
}

func (*SpreadAttr) attr() {}
