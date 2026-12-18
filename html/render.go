package html

import (
	"context"
	"encoding/json"
	"fmt"
	stdhtml "html"
	"io"
	"reflect"
	"strings"

	"github.com/metruzanca/gothic"
	internalattr "github.com/metruzanca/gothic/internal/attribute"
	"github.com/metruzanca/gothic/internal/hydration"
)

type elementNode struct {
	tag      string
	attrs    Attr
	children []gothic.Component
}

func (e *elementNode) Render(ctx context.Context, w io.Writer) error {
	if _, ok := gothic.AppRenderInfoFromContext(ctx); ok {
		_, err := renderRoot(e, ctx, w)
		return err
	}
	counts := &hydration.Allocator{}
	if err := numberNode(e, counts); err != nil {
		return err
	}
	return renderElement(ctx, w, e, counts, "", false, false)
}

type staticTextNode struct {
	value string
}

func (t *staticTextNode) Render(ctx context.Context, w io.Writer) error {
	_, err := io.WriteString(w, stdhtml.EscapeString(t.value))
	return err
}

type textNode struct {
	value  any
	marker int
}

func (t *textNode) Render(ctx context.Context, w io.Writer) error {
	counts := &hydration.Allocator{}
	if err := numberNode(t, counts); err != nil {
		return err
	}
	return renderNode(ctx, w, t, counts)
}

type ifNode struct {
	cond      bool
	then      gothic.Component
	otherwise gothic.Component
	marker    int
}

func (n *ifNode) Render(ctx context.Context, w io.Writer) error {
	counts := &hydration.Allocator{}
	if err := numberNode(n, counts); err != nil {
		return err
	}
	return renderNode(ctx, w, n, counts)
}

type listNode struct {
	count  int
	item   func(int) gothic.Component
	marker int
}

func (n *listNode) Render(ctx context.Context, w io.Writer) error {
	counts := &hydration.Allocator{}
	if err := numberNode(n, counts); err != nil {
		return err
	}
	return renderNode(ctx, w, n, counts)
}

type keyedNode struct {
	key   any
	child gothic.Component
}

func (n *keyedNode) Render(ctx context.Context, w io.Writer) error {
	return n.child.Render(ctx, w)
}

type childrenNode struct {
	children []gothic.Component
	slot     bool
}

func (n *childrenNode) Render(ctx context.Context, w io.Writer) error {
	counts := &hydration.Allocator{}
	if err := numberNode(n, counts); err != nil {
		return err
	}
	return renderNode(ctx, w, n, counts)
}

type islandNode struct {
	model     any
	props     any
	hasProps  bool
	children  []gothic.Component
	component string
	id        string
}

func (n *islandNode) Render(ctx context.Context, w io.Writer) error {
	counts := &hydration.Allocator{}
	if err := numberNode(n, counts); err != nil {
		return err
	}
	return renderNode(ctx, w, n, counts)
}

func numberNode(n gothic.Component, c *hydration.Allocator) error {
	switch n := n.(type) {
	case *elementNode:
		return numberElement(n, c)
	case *staticTextNode:
		return nil
	case *rawNode:
		return nil
	case *textNode:
		n.marker = c.Next(hydration.Text)
		return nil
	case *ifNode:
		n.marker = c.Next(hydration.If)
		if n.then != nil {
			if err := numberNode(n.then, c); err != nil {
				return err
			}
		}
		if n.otherwise != nil {
			if err := numberNode(n.otherwise, c); err != nil {
				return err
			}
		}
		return nil
	case *listNode:
		n.marker = c.Next(hydration.Each)
		return nil
	case *keyedNode:
		return numberNode(n.child, c)
	case *childrenNode:
		if n.slot {
			return nil
		}
		for _, child := range n.children {
			if err := numberNode(child, c); err != nil {
				return err
			}
		}
		return nil
	case *islandNode:
		for _, child := range n.children {
			if err := numberNode(child, c); err != nil {
				return err
			}
		}
		if n.component == "" {
			n.component = componentName(n.model)
		}
		n.id = hydration.ComponentID(c.Next(hydration.Component))
		return nil
	default:
		return fmt.Errorf("gothic/html: %T cannot be compiled for client hydration", n)
	}
}

func numberElement(e *elementNode, c *hydration.Allocator) error {
	for _, raw := range e.attrs {
		kind, _, _, ok := internalattr.Inspect(raw)
		if !ok {
			continue
		}
		slot, ok := hydration.SlotForAttribute(kind)
		if !ok {
			continue
		}
		internalattr.SetMarker(raw, c.Next(slot))
	}
	for _, child := range e.children {
		if err := numberNode(child, c); err != nil {
			return err
		}
	}
	return nil
}

func renderRoot(component gothic.Component, ctx context.Context, w io.Writer) (bool, error) {
	e, ok := component.(*elementNode)
	if !ok {
		return false, fmt.Errorf("gothic/html: app view root must be an element, got %T", component)
	}
	counts := &hydration.Allocator{}
	if err := numberNode(e, counts); err != nil {
		return false, err
	}
	if err := renderElement(ctx, w, e, counts, "", true, false); err != nil {
		return true, err
	}
	if info, ok := gothic.AppRenderInfoFromContext(ctx); ok && info.ModuleURL != "" {
		src := gothic.BasePath(ctx) + gothic.ModuleURL(info.ModuleURL)
		if _, err := fmt.Fprintf(w, "\n<script type=\"module\" src=\"%s\"></script>\n", stdhtml.EscapeString(src)); err != nil {
			return true, err
		}
	}
	return true, nil
}

func renderNode(ctx context.Context, w io.Writer, n gothic.Component, c *hydration.Allocator) error {
	return renderNodeKey(ctx, w, n, c, "")
}

func renderNodeKey(ctx context.Context, w io.Writer, n gothic.Component, c *hydration.Allocator, key string) error {
	switch n := n.(type) {
	case *elementNode:
		return renderElement(ctx, w, n, c, key, false, key != "")
	case *staticTextNode:
		_, err := io.WriteString(w, stdhtml.EscapeString(n.value))
		return err
	case *rawNode:
		_, err := io.WriteString(w, n.value)
		return err
	case *textNode:
		if _, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.Text, n.marker, "open")+"-->"); err != nil {
			return err
		}
		if _, err := io.WriteString(w, stdhtml.EscapeString(fmt.Sprint(n.value))); err != nil {
			return err
		}
		_, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.Text, n.marker, "close")+"-->")
		return err
	case *childrenNode:
		if n.slot {
			if _, err := io.WriteString(w, `<div data-gothic-children>`); err != nil {
				return err
			}
		}
		for _, child := range n.children {
			if err := renderNode(ctx, w, child, c); err != nil {
				return err
			}
		}
		if n.slot {
			_, err := io.WriteString(w, "</div>")
			return err
		}
		return nil
	case *islandNode:
		return renderIsland(ctx, w, n, key)
	case *ifNode:
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.If, n.marker, "open")+"-->"); err != nil {
			return err
		}
		if n.cond {
			if _, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.If, n.marker, "then")+"-->"); err != nil {
				return err
			}
			if n.then != nil {
				if err := renderNode(ctx, w, n.then, c); err != nil {
					return err
				}
			}
		} else {
			if _, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.If, n.marker, "else")+"-->"); err != nil {
				return err
			}
			if n.otherwise != nil {
				if err := renderNode(ctx, w, n.otherwise, c); err != nil {
					return err
				}
			}
		}
		_, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.If, n.marker, "close")+"-->")
		return err
	case *listNode:
		if _, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.Each, n.marker, "open")+"-->"); err != nil {
			return err
		}
		for i := 0; i < n.count; i++ {
			item := n.item(i)
			key := ""
			hasKey := false
			for {
				if k, ok := item.(*keyedNode); ok {
					key = fmt.Sprint(k.key)
					hasKey = true
					item = k.child
					continue
				}
				break
			}
			itemCounts := &hydration.Allocator{}
			if err := numberNode(item, itemCounts); err != nil {
				return err
			}
			if err := renderNodeKey(ctx, w, item, itemCounts, keyOrEmpty(hasKey, key)); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, "<!--"+hydration.CommentMarker(hydration.Each, n.marker, "close")+"-->")
		return err
	default:
		return fmt.Errorf("gothic/html: unsupported node %T", n)
	}
}

func componentName(model any) string {
	t := reflect.TypeOf(model)
	if t == nil {
		return "Component"
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	name := t.Name()
	name = strings.TrimSuffix(name, "Model")
	if name == "" {
		name = "Component"
	}
	return name
}

type islandRenderState struct {
	model    reflect.Value
	props    reflect.Value
	hasProps bool
}

func initIsland(ctx context.Context, n *islandNode) (islandRenderState, error) {
	rv := reflect.ValueOf(n.model)
	if !rv.IsValid() {
		return islandRenderState{}, fmt.Errorf("gothic/html: stateful component %s has nil model", n.component)
	}
	var props reflect.Value
	if n.hasProps {
		props = reflect.ValueOf(n.props)
	}
	model := rv
	if load := model.MethodByName("Load"); load.IsValid() {
		var args []reflect.Value
		args = append(args, reflect.ValueOf(ctx))
		req := gothic.Request(ctx)
		args = append(args, reflect.ValueOf(req))
		if load.Type().NumIn() >= 3 && n.hasProps {
			args = append(args, props)
		}
		out := load.Call(args)
		if errVal := out[1].Interface(); errVal != nil {
			return islandRenderState{}, errVal.(error)
		}
		model = out[0]
	} else if n.hasProps {
		if update := model.MethodByName("Update"); update.IsValid() && update.Type().NumIn() >= 2 {
			out := update.Call([]reflect.Value{reflect.ValueOf(gothic.PropsChanged{Initial: true}), props})
			model = out[0]
		}
	}
	return islandRenderState{model: model, props: props, hasProps: n.hasProps}, nil
}

func callIslandView(state islandRenderState, children []gothic.Component) (gothic.Component, error) {
	view := state.model.MethodByName("View")
	if !view.IsValid() {
		return nil, fmt.Errorf("gothic/html: stateful component model %s has no View method", state.model.Type())
	}
	var args []reflect.Value
	if view.Type().NumIn() >= 1 && state.hasProps {
		args = append(args, state.props)
	}
	if view.Type().IsVariadic() {
		for _, child := range children {
			args = append(args, reflect.ValueOf(child))
		}
	} else if len(children) > 0 {
		return nil, fmt.Errorf("gothic/html: stateful component View must accept variadic children")
	}
	out := view.Call(args)
	if len(out) != 1 {
		return nil, fmt.Errorf("gothic/html: stateful component View must return one component")
	}
	comp, _ := out[0].Interface().(gothic.Component)
	return comp, nil
}

func renderIsland(ctx context.Context, w io.Writer, n *islandNode, key string) error {
	state, err := initIsland(ctx, n)
	if err != nil {
		return err
	}
	stateJSON, err := json.Marshal(gothic.StateOf(state.model.Interface()))
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, `<div data-gothic-component=%q data-gothic-component-id=%q`, n.component, n.id); err != nil {
		return err
	}
	if key != "" {
		if _, err := io.WriteString(w, ` data-gothic-key="`+stdhtml.EscapeString(key)+`"`); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(w, `><script type="application/json" data-gothic-component-state>`); err != nil {
		return err
	}
	if _, err := w.Write(stateJSON); err != nil {
		return err
	}
	if _, err := io.WriteString(w, "</script>\n"); err != nil {
		return err
	}
	view, err := callIslandView(state, n.children)
	if err != nil {
		return err
	}
	viewCounts := &hydration.Allocator{}
	if err := numberNode(view, viewCounts); err != nil {
		return err
	}
	if err := renderNodeKey(ctx, w, view, viewCounts, ""); err != nil {
		return err
	}
	_, err = io.WriteString(w, "</div>")
	return err
}

func keyOrEmpty(has bool, key string) string {
	if !has {
		return ""
	}
	return key
}

func renderElement(ctx context.Context, w io.Writer, e *elementNode, c *hydration.Allocator, key string, root bool, scoped bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := io.WriteString(w, "<"+e.tag); err != nil {
		return err
	}
	if root {
		if _, err := io.WriteString(w, ` data-gothic-root="app"`); err != nil {
			return err
		}
	}
	if scoped {
		if _, err := io.WriteString(w, ` data-gothic-scope="item"`); err != nil {
			return err
		}
	}

	var b strings.Builder
	var eventMarkers []string
	type classToggle struct {
		name  string
		value any
	}
	var classToggles []classToggle
	classValue := ""
	hasClass := false

	for _, raw := range e.attrs {
		kind, name, value, ok := internalattr.Inspect(raw)
		if !ok {
			continue
		}
		marker := internalattr.Marker(raw)
		switch kind {
		case internalattr.Static:
			if name == "class" {
				if v := fmt.Sprint(value); v != "" {
					if hasClass && classValue != "" {
						classValue += " " + v
					} else {
						classValue = v
					}
				}
				hasClass = true
				continue
			}
			attrValue := fmt.Sprint(value)
			if attrValue == "" {
				b.WriteString(" " + name)
			} else {
				b.WriteString(" " + name + `="` + stdhtml.EscapeString(attrValue) + `"`)
			}
		case internalattr.Bind:
			fmt.Fprintf(&b, " %s=%q", hydration.MarkerDataName(hydration.Attr, marker), name)
			if present, bare, text := hydration.InitialAttribute(name, value); present {
				if bare {
					b.WriteString(" " + name)
				} else {
					b.WriteString(" " + name + `="` + stdhtml.EscapeString(text) + `"`)
				}
			}
		case internalattr.ClassToggle:
			fmt.Fprintf(&b, " %s=%q", hydration.MarkerDataName(hydration.Class, marker), name)
			classToggles = append(classToggles, classToggle{name: name, value: value})
		case internalattr.Focus:
			fmt.Fprintf(&b, ` %s="%s"`, hydration.MarkerDataName(hydration.Focus, marker), hydration.MarkerValue(marker))
		case internalattr.Scroll:
			fmt.Fprintf(&b, ` %s="%s"`, hydration.MarkerDataName(hydration.Scroll, marker), hydration.MarkerValue(marker))
		case internalattr.Popover:
			fmt.Fprintf(&b, ` %s="%s"`, hydration.MarkerDataName(hydration.Popover, marker), hydration.MarkerValue(marker))
		case internalattr.Dialog:
			fmt.Fprintf(&b, ` %s="%s"`, hydration.MarkerDataName(hydration.Dialog, marker), hydration.MarkerValue(marker))
			if hydration.Truthy(value) {
				b.WriteString(" open")
			}
		case internalattr.Roving:
			fmt.Fprintf(&b, ` %s="%s"`, hydration.MarkerDataName(hydration.Roving, marker), hydration.MarkerValue(marker))
		case internalattr.Event, internalattr.Route, internalattr.Visit:
			eventMarkers = append(eventMarkers, hydration.MarkerValue(marker))
		}
	}
	if len(eventMarkers) > 0 {
		fmt.Fprintf(&b, ` %s="%s"`, hydration.MarkerDataName(hydration.Event, 0), strings.Join(eventMarkers, " "))
	}
	if hasClass || len(classToggles) > 0 {
		b.WriteString(` class="` + stdhtml.EscapeString(classValue))
		for _, a := range classToggles {
			if hydration.Truthy(a.value) {
				b.WriteString(" " + a.name)
			}
		}
		b.WriteString(`"`)
	}
	if key != "" {
		b.WriteString(` data-gothic-key="` + stdhtml.EscapeString(key) + `"`)
	}
	b.WriteString(">")
	if _, err := io.WriteString(w, b.String()); err != nil {
		return err
	}

	if root {
		if info, ok := gothic.AppRenderInfoFromContext(ctx); ok {
			stateJSON, err := json.Marshal(gothic.StateOf(info.Model))
			if err != nil {
				return err
			}
			if _, err := io.WriteString(w, `<script type="application/json" data-gothic-state="app">`); err != nil {
				return err
			}
			if _, err := w.Write(stateJSON); err != nil {
				return err
			}
			if _, err := io.WriteString(w, "</script>\n"); err != nil {
				return err
			}
		}
	}

	if isVoid(e.tag) {
		return nil
	}
	for _, child := range e.children {
		if err := renderNode(ctx, w, child, c); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "</"+e.tag+">")
	return err
}

func isVoid(tag string) bool {
	switch tag {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return true
	}
	return false
}

// RequireRoot checks that c is an html element. It is used by the plain Go
// render path.
func RequireRoot(c gothic.Component) (*elementNode, bool) {
	e, ok := c.(*elementNode)
	return e, ok
}
