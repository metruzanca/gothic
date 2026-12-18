package route

import (
	"encoding/json"
	"os"
	"testing"
)

type paramsCase struct {
	Name    string            `json:"name"`
	Pattern string            `json:"pattern"`
	Path    string            `json:"path"`
	Matched bool              `json:"matched"`
	Want    map[string]string `json:"want"`
}

type buildCase struct {
	Name    string   `json:"name"`
	Pattern string   `json:"pattern"`
	Pairs   []string `json:"pairs"`
	Want    string   `json:"want"`
	Error   bool     `json:"error"`
}

type routeCases struct {
	Params []paramsCase `json:"params"`
	Build  []buildCase  `json:"build"`
}

func loadCases(t *testing.T) routeCases {
	t.Helper()
	data, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases routeCases
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func TestParams(t *testing.T) {
	for _, c := range loadCases(t).Params {
		t.Run(c.Name, func(t *testing.T) {
			got := Params(c.Pattern, c.Path)
			if !c.Matched {
				if got != nil {
					t.Fatalf("Params(%q, %q) = %v, want nil", c.Pattern, c.Path, got)
				}
				return
			}
			if got == nil {
				t.Fatalf("Params(%q, %q) = nil, want %v", c.Pattern, c.Path, c.Want)
			}
			if len(got) != len(c.Want) {
				t.Fatalf("Params(%q, %q) = %v, want %v", c.Pattern, c.Path, got, c.Want)
			}
			for k, v := range c.Want {
				if got[k] != v {
					t.Fatalf("Params(%q, %q)[%q] = %q, want %q", c.Pattern, c.Path, k, got[k], v)
				}
			}
		})
	}
}

func TestBuild(t *testing.T) {
	for _, c := range loadCases(t).Build {
		t.Run(c.Name, func(t *testing.T) {
			got, err := Build(c.Pattern, c.Pairs...)
			if c.Error {
				if err == nil {
					t.Fatalf("Build(%q, %v) = %q, want an error", c.Pattern, c.Pairs, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Build(%q, %v): %v", c.Pattern, c.Pairs, err)
			}
			if got != c.Want {
				t.Fatalf("Build(%q, %v) = %q, want %q", c.Pattern, c.Pairs, got, c.Want)
			}
		})
	}
}
