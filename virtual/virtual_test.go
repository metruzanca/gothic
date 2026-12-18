package virtual

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

type fixedCase struct {
	Name           string `json:"name"`
	ScrollTop      int    `json:"scrollTop"`
	RowHeight      int    `json:"rowHeight"`
	ViewportHeight int    `json:"viewportHeight"`
	Total          int    `json:"total"`
	Want           Window `json:"want"`
}

type variableCase struct {
	Name           string         `json:"name"`
	Heights        map[string]int `json:"heights"`
	Estimate       int            `json:"estimate"`
	ScrollTop      int            `json:"scrollTop"`
	ViewportHeight int            `json:"viewportHeight"`
	Total          int            `json:"total"`
	Want           Window         `json:"want"`
}

type rowsCase struct {
	Name           string         `json:"name"`
	Heights        map[string]int `json:"heights"`
	RowHeight      int            `json:"rowHeight"`
	Estimate       int            `json:"estimate"`
	ScrollTop      int            `json:"scrollTop"`
	ViewportHeight int            `json:"viewportHeight"`
	Total          int            `json:"total"`
	Want           Window         `json:"want"`
}

type virtualCases struct {
	Fixed    []fixedCase    `json:"fixed"`
	Variable []variableCase `json:"variable"`
	Rows     []rowsCase     `json:"rows"`
}

func loadCases(t *testing.T) virtualCases {
	t.Helper()
	data, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases virtualCases
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func intHeights(t *testing.T, heights map[string]int) map[int]int {
	t.Helper()
	if heights == nil {
		return nil
	}
	out := make(map[int]int, len(heights))
	for key, value := range heights {
		index, err := strconv.Atoi(key)
		if err != nil {
			t.Fatalf("invalid height index %q: %v", key, err)
		}
		out[index] = value
	}
	return out
}

func TestWindowFor(t *testing.T) {
	for _, tc := range loadCases(t).Fixed {
		t.Run(tc.Name, func(t *testing.T) {
			if got := WindowFor(tc.ScrollTop, tc.RowHeight, tc.ViewportHeight, tc.Total); got != tc.Want {
				t.Fatalf("WindowFor(%d, %d, %d, %d) = %+v, want %+v", tc.ScrollTop, tc.RowHeight, tc.ViewportHeight, tc.Total, got, tc.Want)
			}
		})
	}
}

func TestVariableWindow(t *testing.T) {
	for _, tc := range loadCases(t).Variable {
		t.Run(tc.Name, func(t *testing.T) {
			heights := intHeights(t, tc.Heights)
			if got := VariableWindow(heights, tc.Estimate, tc.ScrollTop, tc.ViewportHeight, tc.Total); got != tc.Want {
				t.Fatalf("VariableWindow(%v, %d, %d, %d, %d) = %+v, want %+v", heights, tc.Estimate, tc.ScrollTop, tc.ViewportHeight, tc.Total, got, tc.Want)
			}
		})
	}
}

func TestWindowForRows(t *testing.T) {
	for _, tc := range loadCases(t).Rows {
		t.Run(tc.Name, func(t *testing.T) {
			heights := intHeights(t, tc.Heights)
			if got := WindowForRows(heights, tc.RowHeight, tc.Estimate, tc.ScrollTop, tc.ViewportHeight, tc.Total); got != tc.Want {
				t.Fatalf("WindowForRows(%v, %d, %d, %d, %d, %d) = %+v, want %+v", heights, tc.RowHeight, tc.Estimate, tc.ScrollTop, tc.ViewportHeight, tc.Total, got, tc.Want)
			}
		})
	}
}
