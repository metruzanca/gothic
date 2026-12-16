package kit

import (
	_ "embed"
	"strings"

	"github.com/andreyvit/rocketwind"
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/kit/internal/themecss"
)

//go:embed kit.css
var kitCSS []byte

const stylesheetPath = "/_gothic/assets/kit.css"

func init() {
	gothic.RegisterAsset(stylesheetPath, "text/css; charset=utf-8", kitCSS)
}

// StylesheetURL returns the content-hashed URL of the embedded kit stylesheet.
// Add it to gothic.Document.Styles.
func StylesheetURL() string {
	return gothic.AssetURL(stylesheetPath)
}

// BuildCSS compiles the kit's default utility classes plus extraClasses using
// rocketwind. theme entries override CSS custom properties in the :root block.
func BuildCSS(theme map[string]string, extraClasses []string) ([]byte, error) {
	var input strings.Builder
	input.WriteString("@import \"tailwindcss\";\n")
	input.WriteString(themecss.CSS())
	input.WriteString("\n:root {\n")
	for name, value := range theme {
		input.WriteString("  " + name + ": " + value + ";\n")
	}
	input.WriteString("}\n")
	compiler, err := rocketwind.Compile(input.String(), rocketwind.Config{})
	if err != nil {
		return nil, err
	}
	classes := append(append([]string{}, DefaultClasses...), extraClasses...)
	css, err := compiler.Build(classes)
	if err != nil {
		return nil, err
	}
	optimized, err := rocketwind.Optimize(css, rocketwind.OptimizeOptions{})
	if err != nil {
		return nil, err
	}
	return []byte(optimized), nil
}

// RegisterCSS compiles a custom kit stylesheet and registers it with the core
// asset registry. It returns the content-hashed URL.
func RegisterCSS(theme map[string]string, extraClasses []string) (string, error) {
	css, err := BuildCSS(theme, extraClasses)
	if err != nil {
		return "", err
	}
	path := "/_gothic/assets/kit-custom.css"
	gothic.RegisterAsset(path, "text/css; charset=utf-8", css)
	return gothic.AssetURL(path), nil
}
