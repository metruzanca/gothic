package themecss

import (
	_ "embed"
	"net/url"
	"strings"

	lucide "github.com/kaugesaar/lucide-go"
)

//go:embed theme.css
var baseCSS string

// CSS returns the base theme stylesheet with lucide-go icons encoded as masks.
func CSS() string {
	opts := lucide.Options{Size: 16, Color: "currentColor", StrokeWidth: 2}
	var b strings.Builder
	b.WriteString(baseCSS)
	b.WriteString("\n:root {\n")
	writeIcon := func(name string, svg string) {
		encoded := url.PathEscape(svg)
		b.WriteString("  --kit-icon-" + name + ": url(\"data:image/svg+xml," + encoded + "\");\n")
	}
	writeIcon("check", string(lucide.Check(opts)))
	writeIcon("chevron", string(lucide.ChevronDown(opts)))
	writeIcon("x", string(lucide.X(opts)))
	b.WriteString("}\n")
	return b.String()
}
