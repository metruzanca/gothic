package hydration

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/metruzanca/gothic/internal/attribute"
)

func TestAllocatorSnapshotsAndRestores(t *testing.T) {
	var alloc Allocator
	if got := alloc.Next(Attr); got != 0 {
		t.Fatalf("first attr = %d, want 0", got)
	}
	if got := alloc.Next(Text); got != 0 {
		t.Fatalf("first text = %d, want 0", got)
	}
	snapshot := alloc.Snapshot()
	alloc.Reset()
	if got := alloc.Next(Attr); got != 0 {
		t.Fatalf("attr after reset = %d, want 0", got)
	}
	alloc.Restore(snapshot)
	if got := alloc.Next(Attr); got != 1 {
		t.Fatalf("attr after restore = %d, want 1", got)
	}
	if got := alloc.Next(Text); got != 1 {
		t.Fatalf("text after restore = %d, want 1", got)
	}
}

func TestMarkerFormatting(t *testing.T) {
	if got := MarkerDataName(Attr, 2); got != "data-gothic-attr-2" {
		t.Fatalf("attr marker = %q", got)
	}
	if got := MarkerDataName(Class, 3); got != "data-gothic-class-3" {
		t.Fatalf("class marker = %q", got)
	}
	if got := MarkerDataName(Focus, 4); got != "data-gothic-focus" {
		t.Fatalf("focus marker = %q", got)
	}
	if got := MarkerDataName(Event, 0); got != "data-gothic-on" {
		t.Fatalf("event marker = %q", got)
	}
	if got := CommentMarker(Text, 5, "open"); got != "g:text:5:open" {
		t.Fatalf("text comment = %q", got)
	}
	if got := CommentMarker(If, 6, "else"); got != "g:if:6:else" {
		t.Fatalf("if comment = %q", got)
	}
	if got := CommentMarker(Each, 7, "close"); got != "g:each:7:close" {
		t.Fatalf("each comment = %q", got)
	}
	if got := ComponentID(8); got != "c8" {
		t.Fatalf("component id = %q", got)
	}
}

func TestSlotForAttribute(t *testing.T) {
	for _, tc := range []struct {
		kind attribute.Kind
		want Slot
		ok   bool
	}{
		{attribute.Bind, Attr, true},
		{attribute.ClassToggle, Class, true},
		{attribute.Event, Event, true},
		{attribute.Route, Event, true},
		{attribute.Visit, Event, true},
		{attribute.Focus, Focus, true},
		{attribute.Scroll, Scroll, true},
		{attribute.Popover, Popover, true},
		{attribute.Dialog, Dialog, true},
		{attribute.Roving, Roving, true},
		{attribute.Static, 0, false},
		{attribute.Spread, 0, false},
	} {
		got, ok := SlotForAttribute(tc.kind)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("SlotForAttribute(%v) = %v, %v; want %v, %v", tc.kind, got, ok, tc.want, tc.ok)
		}
	}
}

func TestSharedAttributeContract(t *testing.T) {
	data, err := os.ReadFile("testdata/attributes.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Truthy []struct {
			Name  string `json:"name"`
			Value any    `json:"value"`
			Want  bool   `json:"want"`
		} `json:"truthy"`
		Attributes []struct {
			Name    string `json:"name"`
			Attr    string `json:"attr"`
			Value   any    `json:"value"`
			Present bool   `json:"present"`
			Bare    bool   `json:"bare"`
			Text    string `json:"text"`
		} `json:"attributes"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, tc := range fixture.Truthy {
		if got := Truthy(tc.Value); got != tc.Want {
			t.Errorf("Truthy(%s) = %v, want %v", tc.Name, got, tc.Want)
		}
	}
	for _, tc := range fixture.Attributes {
		present, bare, text := InitialAttribute(tc.Attr, tc.Value)
		if present != tc.Present || bare != tc.Bare || text != tc.Text {
			t.Errorf("%s: InitialAttribute(%q, %#v) = %v, %v, %q; want %v, %v, %q",
				tc.Name, tc.Attr, tc.Value, present, bare, text, tc.Present, tc.Bare, tc.Text)
		}
	}
}

func TestSnapshotIsAnIndependentValue(t *testing.T) {
	var alloc Allocator
	alloc.Next(Attr)
	snapshot := alloc.Snapshot()
	alloc.Next(Attr)
	alloc.Restore(snapshot)
	if got := alloc.Next(Attr); got != 1 {
		t.Fatalf("attr after restore = %d, want 1", got)
	}
	if reflect.DeepEqual(snapshot, alloc.Snapshot()) {
		t.Fatal("snapshot unexpectedly changed with allocator state")
	}
}
