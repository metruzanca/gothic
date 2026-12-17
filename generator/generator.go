// Package generator emits the small Go glue files for plain Go gothic views
// and provides stateful component metadata shared with the JavaScript compiler.
package generator

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/metruzanca/gothic/goapp"
	"github.com/metruzanca/gothic/parser"
)

// Stateful is a stateful component rendered as an island.
type Stateful struct {
	Name            string
	ViewName        string
	GoName          string
	MountFunc       string
	CreateFunc      string
	ModelType       string
	ModelJSON       string
	PropsType       string
	Args            []parser.Param
	Props           []parser.Param
	AcceptsChildren bool
	RendersChildren bool
	View            *parser.Template
	App             *goapp.App
	External        bool
	ImportAlias     string
	ImportPath      string
	ModuleURL       string
}

// ComponentName returns the unqualified name used in DOM attributes.
func (c *Stateful) ComponentName() string { return c.Name }

// PropsGoType returns the Go type used for the component props, qualified for
// external components.
func (c *Stateful) PropsGoType() string {
	if c.PropsType == "" {
		return ""
	}
	if c.External {
		return c.ImportAlias + "." + c.PropsType
	}
	return c.PropsType
}

// GoModelType returns the Go type used for the component model.
func (c *Stateful) GoModelType() string { return c.ModelType }

// ComponentsModuleFileName returns the generated JavaScript file name for app components.
func ComponentsModuleFileName(base string) string { return base + "_components_gothic.js" }

// ComponentsModuleURL returns the URL at which the app component module is served.
func ComponentsModuleURL(base string) string {
	return "/_gothic/modules/" + ComponentsModuleFileName(base)
}

// ModuleFileName returns the generated JavaScript file name for a base.
func ModuleFileName(base string) string { return base + "_gothic.js" }

// ModuleURL returns the URL at which the generated module is served.
func ModuleURL(base string) string { return "/_gothic/modules/" + ModuleFileName(base) }

type importSpec struct {
	Name string
	Path string
}

func writeImportBlock(b *strings.Builder, imports []importSpec) {
	if len(imports) == 0 {
		return
	}
	b.WriteString("import (\n")
	for _, imp := range imports {
		if imp.Name != "" {
			b.WriteString("\t" + imp.Name + " " + imp.Path + "\n")
		} else {
			b.WriteString("\t" + imp.Path + "\n")
		}
	}
	b.WriteString(")\n\n")
}

func sanitizeIdent(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsLetter(r) || r == '_' || (i > 0 && unicode.IsDigit(r)) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "Gothic"
	}
	return b.String()
}

func writeAppRegistrar(b *strings.Builder, app *goapp.App) {
	iface := app.ProceduresType
	fmt.Fprintf(b, "// Register%s registers the declared procedures with reg.\n", iface)
	fmt.Fprintf(b, "func Register%s(reg gothic.ProcedureRegistrar, impl %s) {\n", iface, iface)
	for _, p := range app.Procedures {
		b.WriteString("\treg.RegisterProcedure(gothic.Procedure{\n")
		fmt.Fprintf(b, "\t\tName: %s,\n", strconv.Quote(p.Name))
		if p.Stream {
			b.WriteString("\t\tStream: true,\n")
		}
		if len(p.Params) > 0 {
			b.WriteString("\t\tBind: func(body []byte) (any, error) {\n")
			ptrs := make([]string, len(p.Params))
			for i, param := range p.Params {
				fmt.Fprintf(b, "\t\t\tvar arg%d %s\n", i, param.Type)
				ptrs[i] = fmt.Sprintf("&arg%d", i)
			}
			fmt.Fprintf(b, "\t\t\tif err := gothic.UnmarshalArgs(body, %s); err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}\n", strings.Join(ptrs, ", "))
			fmt.Fprintf(b, "\t\t\treturn []any{%s}, nil\n", func() string {
				vals := make([]string, len(p.Params))
				for i := range p.Params {
					vals[i] = fmt.Sprintf("arg%d", i)
				}
				return strings.Join(vals, ", ")
			}())
			b.WriteString("\t\t},\n")
		}
		b.WriteString("\t\tRun: func(ctx context.Context, args any) (any, error) {\n")
		call := "impl." + p.Name + "(ctx)"
		if len(p.Params) > 0 {
			var vals []string
			for i, param := range p.Params {
				vals = append(vals, fmt.Sprintf("args.([]any)[%d].(%s)", i, param.Type))
			}
			call = fmt.Sprintf("impl.%s(ctx, %s)", p.Name, strings.Join(vals, ", "))
		}
		if p.ResultType == "" {
			fmt.Fprintf(b, "\t\t\tif err := %s; err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}\n", call)
			b.WriteString("\t\t\treturn nil, nil\n")
		} else {
			fmt.Fprintf(b, "\t\t\treturn %s\n", call)
		}
		b.WriteString("\t\t},\n")
		b.WriteString("\t})\n")
	}
	b.WriteString("}\n")

	for _, p := range app.Procedures {
		sig := procedureArgsSig(p)
		if p.Stream {
			fmt.Fprintf(b, "\n// %s is the client-side stub for the streaming %s procedure.\n", p.Name, p.Name)
			fmt.Fprintf(b, "func %s(%s) gothic.Stream {\n", p.Name, sig)
			fmt.Fprintf(b, "\tpanic(%s)\n", strconv.Quote("gothic: "+p.Name+" is a client-only procedure"))
			b.WriteString("}\n")
			continue
		}
		fmt.Fprintf(b, "\n// %s is the client-side stub for the %s procedure.\n", p.Name, p.Name)
		if p.ResultType == "" {
			fmt.Fprintf(b, "func %s(%s) error {\n", p.Name, sig)
		} else {
			fmt.Fprintf(b, "func %s(%s) (%s, error) {\n", p.Name, sig, p.ResultType)
		}
		fmt.Fprintf(b, "\tpanic(%s)\n", strconv.Quote("gothic: "+p.Name+" is a client-only procedure"))
		b.WriteString("}\n")
	}
}

func writeComponentLoaders(b *strings.Builder, components []*Stateful) {
	var loads []*Stateful
	for _, comp := range components {
		if comp.External || comp.App == nil || comp.App.Load == nil {
			continue
		}
		loads = append(loads, comp)
	}
	if len(loads) == 0 {
		return
	}
	b.WriteString("\n// RegisterComponentLoaders registers server loaders for stateful components.\n")
	b.WriteString("func RegisterComponentLoaders(reg gothic.ProcedureRegistrar) {\n")
	for _, comp := range loads {
		b.WriteString("\treg.RegisterProcedure(gothic.Procedure{\n")
		fmt.Fprintf(b, "\t\tName: %q,\n", "__gothic_load_"+comp.Name)
		if comp.PropsType != "" {
			b.WriteString("\t\tBind: func(body []byte) (any, error) {\n")
			fmt.Fprintf(b, "\t\t\tvar props %s\n", comp.PropsGoType())
			b.WriteString("\t\t\tif err := gothic.UnmarshalArg(body, &props); err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}\n")
			b.WriteString("\t\t\treturn &props, nil\n")
			b.WriteString("\t\t},\n")
		}
		b.WriteString("\t\tRun: func(ctx context.Context, args any) (any, error) {\n")
		fmt.Fprintf(b, "\t\t\tvar model %s\n", comp.GoModelType())
		call := "ctx, gothic.Request(ctx)"
		if comp.PropsType != "" {
			call += ", *(args.(*" + comp.PropsGoType() + "))"
		}
		fmt.Fprintf(b, "\t\t\tloaded, err := model.Load(%s)\n", call)
		b.WriteString("\t\t\tif err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}\n")
		b.WriteString("\t\t\treturn loaded, nil\n")
		b.WriteString("\t\t},\n")
		b.WriteString("\t})\n")
	}
	b.WriteString("}\n")
}

func procedureArgsSig(p goapp.Procedure) string {
	if len(p.Params) == 0 {
		return ""
	}
	parts := make([]string, len(p.Params))
	for i, param := range p.Params {
		parts[i] = fmt.Sprintf("arg%d %s", i, param.Type)
	}
	return strings.Join(parts, ", ")
}
