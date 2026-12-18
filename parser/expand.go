package parser

import (
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"strings"
)

// ComponentSet maps component names to their declarations.
type ComponentSet map[string]*Template

// PropsType describes a component props struct.
type PropsType struct {
	Name   string
	Fields []Param
}

// PropsTypes maps props type names to their fields.
type PropsTypes map[string]PropsType

// MarkChildContent replaces { props.Children } in a component view with an
// internal marker and reports whether one was found.
func MarkChildContent(t *Template) bool {
	return markChildContent(t.Children)
}

func markChildContent(nodes []Node) bool {
	found := false
	for i, node := range nodes {
		switch n := node.(type) {
		case *Interpolation:
			if isChildrenExpr(n.Expr) {
				nodes[i] = &ChildContent{NodePosition: n.NodePosition}
				found = true
			}
		case *ChildContent:
			found = true
		case *Element:
			found = markChildContent(n.Children) || found
		case *For:
			found = markChildContent(n.Children) || found
		case *If:
			found = markChildContent(n.Then) || found
			found = markChildContent(n.Else) || found
		case *Fragment:
			found = markChildContent(n.Children) || found
		}
	}
	return found
}

// ValidateStaticChildContent rejects { props.Children } inside conditionals or
// loops. Stateful components place children in one static region.
func ValidateStaticChildContent(nodes []Node) error {
	return validateStaticChildContent(nodes, false)
}

func validateStaticChildContent(nodes []Node, nested bool) error {
	for _, node := range nodes {
		switch n := node.(type) {
		case *ChildContent:
			if nested {
				return NodeError(n, "place { props.Children } outside conditionals and loops", "children must render in one static region")
			}
		case *Element:
			if err := validateStaticChildContent(n.Children, nested); err != nil {
				return err
			}
		case *For:
			if err := validateStaticChildContent(n.Children, true); err != nil {
				return err
			}
		case *If:
			if err := validateStaticChildContent(n.Then, true); err != nil {
				return err
			}
			if err := validateStaticChildContent(n.Else, true); err != nil {
				return err
			}
		}
	}
	return nil
}

func isChildrenExpr(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Children" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "props"
}

// ExpandApp returns a copy of f with only the App view, with component calls
// expanded inline.
func ExpandApp(f *File, components ComponentSet) (*File, error) {
	return ExpandAppWithProps(f, components, nil)
}

// ExpandAppWithProps is ExpandApp with props struct information.
func ExpandAppWithProps(f *File, components ComponentSet, propsTypes PropsTypes) (*File, error) {
	var app *Template
	for _, t := range f.Templates {
		if t.Name != "App" {
			continue
		}
		if app != nil {
			return nil, fmt.Errorf("duplicate App view")
		}
		app = t
	}
	if app == nil {
		return nil, fmt.Errorf("app view not found")
	}
	expanded, err := expandTemplate(app, nil, nil, nil, nil, components, propsTypes)
	if err != nil {
		return nil, err
	}
	return &File{
		Package:   f.Package,
		Templates: []*Template{expanded},
		Resolver:  f.Resolver,
	}, nil
}

func expandTemplate(t *Template, env map[string]ast.Expr, attrEnv map[string][]Attribute, forward []Node, stack []string, components ComponentSet, propsTypes PropsTypes) (*Template, error) {
	out := &Template{
		NodePosition:    t.NodePosition,
		Name:            t.Name,
		Params:          t.Params,
		ParamList:       append([]Param(nil), t.ParamList...),
		Stateful:        t.Stateful,
		AcceptsChildren: t.AcceptsChildren,
		RendersChildren: t.RendersChildren,
		Resolver:        t.Resolver,
	}
	for _, child := range t.Children {
		n, err := expandNode(child, env, attrEnv, forward, stack, components, propsTypes)
		if err != nil {
			return nil, err
		}
		if n != nil {
			out.Children = append(out.Children, n)
		}
	}
	return out, nil
}

func expandNode(n Node, env map[string]ast.Expr, attrEnv map[string][]Attribute, forward []Node, stack []string, components ComponentSet, propsTypes PropsTypes) (Node, error) {
	switch n := n.(type) {
	case *Text:
		return &Text{NodePosition: n.NodePosition, Value: n.Value}, nil
	case *Raw:
		return &Raw{NodePosition: n.NodePosition, Value: n.Value}, nil
	case *Interpolation:
		return &Interpolation{NodePosition: n.NodePosition, Expr: substExpr(n.Expr, env)}, nil
	case *Element:
		el := &Element{NodePosition: n.NodePosition, Name: n.Name, Key: substExpr(n.Key, env)}
		for _, attr := range n.Attributes {
			switch a := attr.(type) {
			case *ConstantAttr:
				el.Attributes = append(el.Attributes, &ConstantAttr{Name: a.Name, Value: a.Value})
			case *EventAttr:
				el.Attributes = append(el.Attributes, &EventAttr{Name: a.Name, Expr: substExpr(a.Expr, env)})
			case *ExprAttr:
				el.Attributes = append(el.Attributes, &ExprAttr{Name: a.Name, Kind: a.Kind, Expr: substExpr(a.Expr, env)})
			case *ClassToggleAttr:
				el.Attributes = append(el.Attributes, &ClassToggleAttr{Name: a.Name, Expr: substExpr(a.Expr, env)})
			case *RouteAttr:
				el.Attributes = append(el.Attributes, &RouteAttr{})
			case *VisitAttr:
				el.Attributes = append(el.Attributes, &VisitAttr{})
			case *RovingAttr:
				el.Attributes = append(el.Attributes, &RovingAttr{Selector: a.Selector, Activate: a.Activate})
			case *SpreadAttr:
				key := attrRefKey(a.Expr)
				if key == "" {
					return nil, fmt.Errorf("html.Spread needs an html.Attr prop")
				}
				if attrs, ok := attrEnv[key]; ok {
					el.Attributes = append(el.Attributes, attrs...)
				}
			}
		}
		for _, child := range n.Children {
			expanded, err := expandNode(child, env, attrEnv, forward, stack, components, propsTypes)
			if err != nil {
				return nil, err
			}
			if expanded != nil {
				el.Children = append(el.Children, expanded)
			}
		}
		return el, nil
	case *For:
		childEnv := cloneEnv(env)
		delete(childEnv, n.Key)
		delete(childEnv, n.Value)
		loop := &For{
			NodePosition: n.NodePosition,
			Key:          n.Key,
			Value:        n.Value,
			X:            substExpr(n.X, env),
		}
		for _, child := range n.Children {
			expanded, err := expandNode(child, childEnv, attrEnv, forward, stack, components, propsTypes)
			if err != nil {
				return nil, err
			}
			if expanded != nil {
				loop.Children = append(loop.Children, expanded)
			}
		}
		return loop, nil
	case *ChildContent:
		return &ChildContent{NodePosition: n.NodePosition}, nil
	case *If:
		out := &If{NodePosition: n.NodePosition, Cond: substExpr(n.Cond, env)}
		for _, child := range n.Then {
			expanded, err := expandNode(child, env, attrEnv, forward, stack, components, propsTypes)
			if err != nil {
				return nil, err
			}
			if expanded != nil {
				out.Then = append(out.Then, expanded)
			}
		}
		for _, child := range n.Else {
			expanded, err := expandNode(child, env, attrEnv, forward, stack, components, propsTypes)
			if err != nil {
				return nil, err
			}
			if expanded != nil {
				out.Else = append(out.Else, expanded)
			}
		}
		return out, nil
	case *Fragment:
		out := &Fragment{NodePosition: n.NodePosition}
		for _, child := range n.Children {
			expanded, err := expandNode(child, env, attrEnv, forward, stack, components, propsTypes)
			if err != nil {
				return nil, err
			}
			if expanded != nil {
				out.Children = append(out.Children, expanded)
			}
		}
		return out, nil
	case *ComponentCall:
		if n.SpreadChildren {
			cp := *n
			cp.Children = append(append([]Node{}, n.Children...), forward...)
			n = &cp
		}
		return expandComponentCall(n, env, attrEnv, forward, stack, components, propsTypes)
	default:
		return nil, fmt.Errorf("unsupported node type %T", n)
	}
}

func expandComponentCall(call *ComponentCall, env map[string]ast.Expr, attrEnv map[string][]Attribute, forward []Node, stack []string, components ComponentSet, propsTypes PropsTypes) (Node, error) {
	component, ok := components[call.Name]
	if !ok {
		return nil, fmt.Errorf("unknown component %s", call.Name)
	}
	if component.Stateful {
		props := make([]Prop, len(call.Props))
		for i, prop := range call.Props {
			if len(prop.Attrs) > 0 {
				return nil, fmt.Errorf("stateful component %s props cannot include html.Attr", call.Name)
			}
			props[i] = Prop{Name: prop.Name, Value: substExpr(prop.Value, env)}
		}
		children, err := expandNodes(call.Children, env, attrEnv, forward, stack, components, propsTypes)
		if err != nil {
			return nil, err
		}
		if len(children) > 0 {
			if !component.AcceptsChildren {
				return nil, fmt.Errorf("stateful component %s does not accept children; add gothic.Children to its props struct", call.Name)
			}
			if !component.RendersChildren {
				return nil, fmt.Errorf("stateful component %s declares gothic.Children; render { props.Children } in its view", call.Name)
			}
		}
		args := make([]ast.Expr, len(call.Args))
		for i, arg := range call.Args {
			args[i] = substExpr(arg, env)
		}
		return &ComponentCall{NodePosition: call.NodePosition, Name: call.Name, Key: substExpr(call.Key, env), Args: args, Props: props, Children: children, SpreadChildren: call.SpreadChildren}, nil
	}
	for _, name := range stack {
		if name == call.Name {
			return nil, fmt.Errorf("component cycle: %s", componentCycle(stack, call.Name))
		}
	}
	if len(component.Children) != 1 {
		return nil, fmt.Errorf("component %s must have exactly one root element", call.Name)
	}

	propsIndex := -1
	for i := len(component.ParamList) - 1; i >= 0; i-- {
		if _, ok := propsTypes[component.ParamList[i].Type]; ok {
			propsIndex = i
			break
		}
	}
	if propsIndex < 0 {
		if len(component.ParamList) == 1 && component.ParamList[0].Name == "props" {
			return nil, fmt.Errorf("component %s: props type %s not found", call.Name, component.ParamList[0].Type)
		}
		return nil, fmt.Errorf("component %s must take one props struct", call.Name)
	}
	leading := component.ParamList[:propsIndex]
	if len(call.Args) != len(leading) {
		return nil, fmt.Errorf("component %s: got %d leading arguments, want %d", call.Name, len(call.Args), len(leading))
	}
	spec := propsTypes[component.ParamList[propsIndex].Type]
	callWithEnv := *call
	callWithEnv.Props = make([]Prop, len(call.Props))
	for i, prop := range call.Props {
		prop.Value = substExpr(prop.Value, env)
		prop.Attrs = substAttrs(prop.Attrs, env, attrEnv)
		callWithEnv.Props[i] = prop
	}
	literal, fieldValues, attrValues, err := propsStructLiteral(component, spec, &callWithEnv, env, attrEnv)
	if err != nil {
		return nil, err
	}
	childEnv := map[string]ast.Expr{"props": literal}
	for i, param := range leading {
		childEnv[param.Name] = substExpr(call.Args[i], env)
	}
	for name, value := range fieldValues {
		childEnv["props."+name] = value
	}
	childAttrEnv := map[string][]Attribute{}
	for name, attrs := range attrValues {
		childAttrEnv["props."+name] = attrs
	}

	children, err := expandNodes(call.Children, env, attrEnv, forward, stack, components, propsTypes)
	if err != nil {
		return nil, err
	}
	childrenAllowed := false
	for _, field := range spec.Fields {
		if field.Type == "gothic.Children" {
			childrenAllowed = true
		}
	}
	found := MarkChildContent(component) || templateForwardsChildren(component)
	if found && !childrenAllowed {
		return nil, fmt.Errorf("component %s renders props.Children but its props struct does not declare gothic.Children", call.Name)
	}
	if childrenAllowed && !found {
		return nil, fmt.Errorf("component %s declares gothic.Children; render { props.Children } in its view", call.Name)
	}
	if len(children) > 0 && !childrenAllowed {
		return nil, fmt.Errorf("component %s does not accept children; add gothic.Children to its props struct", call.Name)
	}
	expanded, err := expandTemplate(component, childEnv, childAttrEnv, children, append(stack, call.Name), components, propsTypes)
	if err != nil {
		return nil, err
	}
	childCount := 0
	nodes := insertChildren(expanded.Children, children, &childCount)
	if childCount > 1 {
		return nil, fmt.Errorf("component %s must render { props.Children } once, found %d", call.Name, childCount)
	}
	if childCount == 0 && len(children) > 0 && !templateForwardsChildren(component) {
		return nil, fmt.Errorf("component %s does not accept children; add gothic.Children and { props.Children }", call.Name)
	}
	expanded.Children = nodes
	if len(expanded.Children) != 1 {
		return nil, fmt.Errorf("component %s must expand to one root element", call.Name)
	}
	switch root := expanded.Children[0].(type) {
	case *Element:
		if call.Key != nil {
			root.Key = substExpr(call.Key, env)
		}
		return root, nil
	case *ComponentCall:
		if call.Key != nil {
			root.Key = substExpr(call.Key, env)
		}
		return root, nil
	default:
		return nil, fmt.Errorf("component %s root must be an element", call.Name)
	}
}

func matchPropField(fields []Param, tag string) (Param, bool, error) {
	var match Param
	found := 0
	for _, f := range fields {
		if strings.EqualFold(f.Name, tag) {
			match = f
			found++
		}
	}
	if found > 1 {
		return Param{}, false, fmt.Errorf("ambiguous prop %q", tag)
	}
	return match, found == 1, nil
}

func substAttrs(attrs []Attribute, env map[string]ast.Expr, attrEnv map[string][]Attribute) []Attribute {
	out := make([]Attribute, 0, len(attrs))
	for _, attr := range attrs {
		switch a := attr.(type) {
		case *ConstantAttr:
			cp := *a
			out = append(out, &cp)
		case *EventAttr:
			cp := *a
			cp.Expr = substExpr(a.Expr, env)
			out = append(out, &cp)
		case *ExprAttr:
			cp := *a
			cp.Expr = substExpr(a.Expr, env)
			out = append(out, &cp)
		case *ClassToggleAttr:
			cp := *a
			cp.Expr = substExpr(a.Expr, env)
			out = append(out, &cp)
		case *RouteAttr:
			out = append(out, &RouteAttr{})
		case *VisitAttr:
			out = append(out, &VisitAttr{})
		case *RovingAttr:
			out = append(out, &RovingAttr{Selector: a.Selector, Activate: a.Activate})
		case *SpreadAttr:
			if key := attrRefKey(a.Expr); key != "" {
				if nested, ok := attrEnv[key]; ok {
					out = append(out, nested...)
				}
			}
		}
	}
	return out
}

func propsStructLiteral(component *Template, spec PropsType, call *ComponentCall, env map[string]ast.Expr, attrEnv map[string][]Attribute) (ast.Expr, map[string]ast.Expr, map[string][]Attribute, error) {
	values := map[string]ast.Expr{}
	attrValues := map[string][]Attribute{}
	for _, prop := range call.Props {
		field, ok, err := matchPropField(spec.Fields, prop.Name)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("component %s: %v", call.Name, err)
		}
		if !ok {
			return nil, nil, nil, fmt.Errorf("component %s: unknown prop %q", call.Name, prop.Name)
		}
		if _, exists := values[field.Name]; exists {
			return nil, nil, nil, fmt.Errorf("component %s: duplicate prop %q", call.Name, prop.Name)
		}
		if _, exists := attrValues[field.Name]; exists {
			return nil, nil, nil, fmt.Errorf("component %s: duplicate prop %q", call.Name, prop.Name)
		}
		if len(prop.Attrs) > 0 {
			attrValues[field.Name] = prop.Attrs
			continue
		}
		value := substExpr(prop.Value, env)
		if key := attrRefKey(value); key != "" {
			if attrs, ok := attrEnv[key]; ok {
				attrValues[field.Name] = attrs
			}
		}
		values[field.Name] = value
	}
	elts := make([]ast.Expr, 0, len(spec.Fields))
	for _, field := range spec.Fields {
		if field.Type == "gothic.Children" {
			continue
		}
		value, ok := values[field.Name]
		if _, hasAttrs := attrValues[field.Name]; hasAttrs && !ok {
			value = ast.NewIdent("nil")
			ok = true
		}
		if !ok {
			if field.Optional {
				value = zeroPropExpr(field.Type)
			} else if strings.HasPrefix(field.Type, "*") {
				typeExpr, err := goparser.ParseExpr(field.Type)
				if err != nil {
					return nil, nil, nil, fmt.Errorf("component %s: invalid prop type %s", call.Name, field.Type)
				}
				value = &ast.CallExpr{
					Fun:  &ast.ParenExpr{X: typeExpr},
					Args: []ast.Expr{ast.NewIdent("nil")},
				}
			} else {
				return nil, nil, nil, fmt.Errorf("component %s: missing prop %q", call.Name, field.Name)
			}
		}
		values[field.Name] = value
		elts = append(elts, &ast.KeyValueExpr{Key: ast.NewIdent(field.Name), Value: value})
	}
	return &ast.CompositeLit{Type: ast.NewIdent(spec.Name), Elts: elts}, values, attrValues, nil
}

// attrRefKey returns the dotted name of an attribute prop reference such as
// props.Attrs.
func attrRefKey(e ast.Expr) string {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Name != "props" {
		return ""
	}
	return "props." + sel.Sel.Name
}

func expandNodes(nodes []Node, env map[string]ast.Expr, attrEnv map[string][]Attribute, forward []Node, stack []string, components ComponentSet, propsTypes PropsTypes) ([]Node, error) {
	out := make([]Node, 0, len(nodes))
	for _, node := range nodes {
		expanded, err := expandNode(node, env, attrEnv, forward, stack, components, propsTypes)
		if err != nil {
			return nil, err
		}
		if expanded != nil {
			out = append(out, expanded)
		}
	}
	return out, nil
}

func templateForwardsChildren(t *Template) bool {
	for _, node := range t.Children {
		if nodeForwardsChildren(node) {
			return true
		}
	}
	return false
}

func nodeForwardsChildren(n Node) bool {
	switch n := n.(type) {
	case *ComponentCall:
		if n.SpreadChildren {
			return true
		}
		for _, child := range n.Children {
			if nodeForwardsChildren(child) {
				return true
			}
		}
	case *Element:
		for _, child := range n.Children {
			if nodeForwardsChildren(child) {
				return true
			}
		}
	case *If:
		for _, child := range n.Then {
			if nodeForwardsChildren(child) {
				return true
			}
		}
		for _, child := range n.Else {
			if nodeForwardsChildren(child) {
				return true
			}
		}
	case *For:
		for _, child := range n.Children {
			if nodeForwardsChildren(child) {
				return true
			}
		}
	case *Fragment:
		for _, child := range n.Children {
			if nodeForwardsChildren(child) {
				return true
			}
		}
	}
	return false
}

func insertChildren(nodes []Node, children []Node, count *int) []Node {
	out := make([]Node, 0, len(nodes))
	for _, node := range nodes {
		switch n := node.(type) {
		case *ChildContent:
			*count = *count + 1
			out = append(out, children...)
		case *Element:
			n.Children = insertChildren(n.Children, children, count)
			out = append(out, n)
		case *For:
			n.Children = insertChildren(n.Children, children, count)
			out = append(out, n)
		case *If:
			n.Then = insertChildren(n.Then, children, count)
			n.Else = insertChildren(n.Else, children, count)
			out = append(out, n)
		case *Fragment:
			n.Children = insertChildren(n.Children, children, count)
			out = append(out, n)
		default:
			out = append(out, node)
		}
	}
	return out
}

func componentCycle(stack []string, name string) string {
	out := ""
	for _, item := range stack {
		if out != "" {
			out += " -> "
		}
		out += item
	}
	if out != "" {
		out += " -> "
	}
	return out + name
}

func cloneEnv(env map[string]ast.Expr) map[string]ast.Expr {
	out := make(map[string]ast.Expr, len(env))
	for k, v := range env {
		out[k] = v
	}
	return out
}

func substExpr(e ast.Expr, env map[string]ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	if len(env) == 0 {
		return e
	}
	switch e := e.(type) {
	case *ast.Ident:
		if value, ok := env[e.Name]; ok {
			return &ast.ParenExpr{Lparen: e.Pos(), X: value, Rparen: e.End()}
		}
		return &ast.Ident{NamePos: e.NamePos, Name: e.Name}
	case *ast.BasicLit:
		return &ast.BasicLit{ValuePos: e.ValuePos, Kind: e.Kind, Value: e.Value}
	case *ast.SelectorExpr:
		if id, ok := e.X.(*ast.Ident); ok {
			if value, ok := env[id.Name+"."+e.Sel.Name]; ok {
				return &ast.ParenExpr{Lparen: e.Pos(), X: value, Rparen: e.End()}
			}
		}
		return &ast.SelectorExpr{X: substExpr(e.X, env), Sel: &ast.Ident{NamePos: e.Sel.NamePos, Name: e.Sel.Name}}
	case *ast.CallExpr:
		args := make([]ast.Expr, len(e.Args))
		for i, arg := range e.Args {
			args[i] = substExpr(arg, env)
		}
		return &ast.CallExpr{Fun: substExpr(e.Fun, env), Lparen: e.Lparen, Args: args, Ellipsis: e.Ellipsis, Rparen: e.Rparen}
	case *ast.BinaryExpr:
		return &ast.BinaryExpr{X: substExpr(e.X, env), OpPos: e.OpPos, Op: e.Op, Y: substExpr(e.Y, env)}
	case *ast.UnaryExpr:
		return &ast.UnaryExpr{OpPos: e.OpPos, Op: e.Op, X: substExpr(e.X, env)}
	case *ast.ParenExpr:
		return &ast.ParenExpr{Lparen: e.Lparen, X: substExpr(e.X, env), Rparen: e.Rparen}
	case *ast.StarExpr:
		return &ast.StarExpr{Star: e.Star, X: substExpr(e.X, env)}
	case *ast.IndexExpr:
		return &ast.IndexExpr{X: substExpr(e.X, env), Lbrack: e.Lbrack, Index: substExpr(e.Index, env), Rbrack: e.Rbrack}
	case *ast.SliceExpr:
		return &ast.SliceExpr{
			X:      substExpr(e.X, env),
			Lbrack: e.Lbrack,
			Low:    substExpr(e.Low, env),
			High:   substExpr(e.High, env),
			Max:    substExpr(e.Max, env),
			Slice3: e.Slice3,
			Rbrack: e.Rbrack,
		}
	case *ast.TypeAssertExpr:
		return &ast.TypeAssertExpr{X: substExpr(e.X, env), Lparen: e.Lparen, Type: e.Type, Rparen: e.Rparen}
	case *ast.CompositeLit:
		elts := make([]ast.Expr, len(e.Elts))
		for i, elt := range e.Elts {
			elts[i] = substExpr(elt, env)
		}
		return &ast.CompositeLit{Type: e.Type, Lbrace: e.Lbrace, Elts: elts, Rbrace: e.Rbrace, Incomplete: e.Incomplete}
	case *ast.KeyValueExpr:
		key := e.Key
		if _, ok := e.Key.(*ast.Ident); !ok {
			key = substExpr(e.Key, env)
		}
		return &ast.KeyValueExpr{Key: key, Colon: e.Colon, Value: substExpr(e.Value, env)}
	case *ast.FuncLit:
		return e
	default:
		return e
	}
}

// ExpandTemplate expands pure component calls in one template. Stateful calls
// are left intact.
func ExpandTemplate(t *Template, components ComponentSet) (*Template, error) {
	return ExpandTemplateWithProps(t, components, nil)
}

// ExpandTemplateWithProps expands pure component calls with props structs.
func ExpandTemplateWithProps(t *Template, components ComponentSet, propsTypes PropsTypes) (*Template, error) {
	return expandTemplate(t, nil, nil, nil, nil, components, propsTypes)
}

func zeroPropExpr(typ string) ast.Expr {
	switch typ {
	case "string":
		return &ast.BasicLit{Kind: token.STRING, Value: `""`}
	case "bool":
		return ast.NewIdent("false")
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64":
		return &ast.BasicLit{Kind: token.INT, Value: "0"}
	}
	if strings.HasPrefix(typ, "*") {
		if typeExpr, err := goparser.ParseExpr(typ); err == nil {
			return &ast.CallExpr{Fun: &ast.ParenExpr{X: typeExpr}, Args: []ast.Expr{ast.NewIdent("nil")}}
		}
	}
	return ast.NewIdent("nil")
}
