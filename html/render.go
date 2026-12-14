package html

import (
	"context"
	"encoding/json"
	"fmt"
	stdhtml "html"
	"io"
	"strings"

	"github.com/metruzanca/gothic"
)

type elementNode struct {
	tag      string
	attrs    Attrs
	children []gothic.Component
}

func (e *elementNode) Render(ctx context.Context, w io.Writer) error {
	if _, ok := gothic.AppRenderInfoFromContext(ctx); ok {
		_, err := renderRoot(e, ctx, w)
		return err
	}
	counts := &counts{}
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
	counts := &counts{}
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
	counts := &counts{}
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
	counts := &counts{}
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

type counts struct {
	eventN  int
	attrN   int
	classN  int
	focusN  int
	scrollN int
	textN   int
	ifN     int
	eachN   int
}

func numberNode(n gothic.Component, c *counts) error {
	switch n := n.(type) {
	case *elementNode:
		return numberElement(n, c)
	case *staticTextNode:
		return nil
	case *textNode:
		n.marker = c.textN
		c.textN++
		return nil
	case *ifNode:
		n.marker = c.ifN
		c.ifN++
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
		n.marker = c.eachN
		c.eachN++
		return nil
	case *keyedNode:
		return numberNode(n.child, c)
	default:
		return fmt.Errorf("gothic/html: %T cannot be compiled for client hydration", n)
	}
}

func numberElement(e *elementNode, c *counts) error {
	for _, raw := range e.attrs {
		a, ok := raw.(*attribute)
		if !ok {
			continue
		}
		switch a.kind {
		case attrEvent, attrRoute:
			a.marker = c.eventN
			c.eventN++
		case attrBind:
			a.marker = c.attrN
			c.attrN++
		case attrClassToggle:
			a.marker = c.classN
			c.classN++
		case attrFocus:
			a.marker = c.focusN
			c.focusN++
		case attrScroll:
			a.marker = c.scrollN
			c.scrollN++
		}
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
	counts := &counts{}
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

func renderNode(ctx context.Context, w io.Writer, n gothic.Component, c *counts) error {
	switch n := n.(type) {
	case *elementNode:
		return renderElement(ctx, w, n, c, "", false, false)
	case *staticTextNode:
		_, err := io.WriteString(w, stdhtml.EscapeString(n.value))
		return err
	case *textNode:
		if _, err := io.WriteString(w, fmt.Sprintf("<!--g:text:%d:open-->", n.marker)); err != nil {
			return err
		}
		if _, err := io.WriteString(w, stdhtml.EscapeString(fmt.Sprint(n.value))); err != nil {
			return err
		}
		_, err := io.WriteString(w, fmt.Sprintf("<!--g:text:%d:close-->", n.marker))
		return err
	case *ifNode:
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "<!--g:if:%d:open-->", n.marker); err != nil {
			return err
		}
		if n.cond {
			if _, err := fmt.Fprintf(w, "<!--g:if:%d:then-->", n.marker); err != nil {
				return err
			}
			if n.then != nil {
				if err := renderNode(ctx, w, n.then, c); err != nil {
					return err
				}
			}
		} else {
			if _, err := fmt.Fprintf(w, "<!--g:if:%d:else-->", n.marker); err != nil {
				return err
			}
			if n.otherwise != nil {
				if err := renderNode(ctx, w, n.otherwise, c); err != nil {
					return err
				}
			}
		}
		_, err := fmt.Fprintf(w, "<!--g:if:%d:close-->", n.marker)
		return err
	case *listNode:
		if _, err := fmt.Fprintf(w, "<!--g:each:%d:open-->", n.marker); err != nil {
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
			itemCounts := &counts{}
			if err := numberNode(item, itemCounts); err != nil {
				return err
			}
			if el, ok := item.(*elementNode); ok {
				if err := renderElement(ctx, w, el, itemCounts, keyOrEmpty(hasKey, key), false, true); err != nil {
					return err
				}
			} else if err := renderNode(ctx, w, item, itemCounts); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintf(w, "<!--g:each:%d:close-->", n.marker)
		return err
	default:
		return fmt.Errorf("gothic/html: unsupported node %T", n)
	}
}

func keyOrEmpty(has bool, key string) string {
	if !has {
		return ""
	}
	return key
}

func renderElement(ctx context.Context, w io.Writer, e *elementNode, c *counts, key string, root bool, scoped bool) error {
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
	var classToggles []*attribute
	classValue := ""
	hasClass := false

	for _, raw := range e.attrs {
		a, ok := raw.(*attribute)
		if !ok {
			continue
		}
		switch a.kind {
		case attrStatic:
			if a.name == "class" {
				classValue = fmt.Sprint(a.value)
				hasClass = true
				continue
			}
			value := fmt.Sprint(a.value)
			if value == "" {
				b.WriteString(" " + a.name)
			} else {
				b.WriteString(" " + a.name + `="` + stdhtml.EscapeString(value) + `"`)
			}
		case attrBind:
			fmt.Fprintf(&b, ` data-gothic-attr-%d=%q`, a.marker, a.name)
			switch a.name {
			case "value":
				b.WriteString(` value="` + stdhtml.EscapeString(fmt.Sprint(a.value)) + `"`)
			case "checked", "disabled", "selected", "readonly", "required", "multiple", "autofocus", "hidden", "open", "inert", "novalidate", "formnovalidate":
				if truthy(a.value) {
					b.WriteString(" " + a.name)
				}
			default:
				value := fmt.Sprint(a.value)
				if strings.HasPrefix(a.name, "aria-") || strings.HasPrefix(a.name, "data-") {
					if value != "" {
						b.WriteString(" " + a.name + `="` + stdhtml.EscapeString(value) + `"`)
					}
				} else {
					b.WriteString(" " + a.name + `="` + stdhtml.EscapeString(value) + `"`)
				}
			}
		case attrClassToggle:
			fmt.Fprintf(&b, ` data-gothic-class-%d=%q`, a.marker, a.name)
			classToggles = append(classToggles, a)
		case attrFocus:
			fmt.Fprintf(&b, ` data-gothic-focus="%d"`, a.marker)
		case attrScroll:
			fmt.Fprintf(&b, ` data-gothic-scroll="%d"`, a.marker)
		case attrEvent:
			eventMarkers = append(eventMarkers, fmt.Sprintf("%d", a.marker))
		case attrRoute:
			eventMarkers = append(eventMarkers, fmt.Sprintf("%d", a.marker))
		}
	}
	if len(eventMarkers) > 0 {
		fmt.Fprintf(&b, ` data-gothic-on="%s"`, strings.Join(eventMarkers, " "))
	}
	if hasClass || len(classToggles) > 0 {
		b.WriteString(` class="` + stdhtml.EscapeString(classValue))
		for _, a := range classToggles {
			if truthy(a.value) {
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

func truthy(v any) bool {
	switch v := v.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case int:
		return v != 0
	case int64:
		return v != 0
	default:
		return fmt.Sprint(v) != "" && fmt.Sprint(v) != "false"
	}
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
