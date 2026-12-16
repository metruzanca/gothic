package kit

import (
	"strings"
	"testing"
)

func TestStylesheetURLAndEmbeddedCSS(t *testing.T) {
	url := StylesheetURL()
	if !strings.HasPrefix(url, "/_gothic/assets/kit.") || !strings.HasSuffix(url, ".css") {
		t.Fatalf("StylesheetURL = %q", url)
	}
	if len(kitCSS) == 0 {
		t.Fatal("embedded kit.css is empty")
	}
	css := string(kitCSS)
	for _, want := range []string{"--kit-primary", ".kit-checkbox", "inline-flex", "prefers-color-scheme"} {
		if !strings.Contains(css, want) {
			t.Errorf("kit.css missing %q", want)
		}
	}
}

func TestBuildCSSIncludesThemeOverride(t *testing.T) {
	css, err := BuildCSS(map[string]string{"--kit-primary": "#0f766e"}, []string{"bg-[var(--kit-primary)]"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--kit-primary: #0f766e", "bg-\\[var\\(--kit-primary\\)\\]"} {
		if !strings.Contains(string(css), want) {
			t.Errorf("custom CSS missing %q", want)
		}
	}
}
