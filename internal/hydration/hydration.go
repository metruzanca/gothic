// Package hydration owns the marker protocol and attribute behavior shared by
// server rendering and generated client bindings.
package hydration

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/metruzanca/gothic/internal/attribute"
)

// Slot identifies one numbered hydration binding stream.
type Slot uint8

const (
	Attr Slot = iota
	Class
	Event
	Focus
	Scroll
	Popover
	Dialog
	Roving
	Text
	If
	Each
	Component
	slotCount
)

// SlotForAttribute returns the hydration slot for an attribute kind.
func SlotForAttribute(kind attribute.Kind) (Slot, bool) {
	switch kind {
	case attribute.Bind:
		return Attr, true
	case attribute.ClassToggle:
		return Class, true
	case attribute.Event, attribute.Route, attribute.Visit:
		return Event, true
	case attribute.Focus:
		return Focus, true
	case attribute.Scroll:
		return Scroll, true
	case attribute.Popover:
		return Popover, true
	case attribute.Dialog:
		return Dialog, true
	case attribute.Roving:
		return Roving, true
	default:
		return 0, false
	}
}

// SlotName returns the stable name used in marker strings and generated code.
func SlotName(slot Slot) string {
	switch slot {
	case Attr:
		return "attr"
	case Class:
		return "class"
	case Event:
		return "event"
	case Focus:
		return "focus"
	case Scroll:
		return "scroll"
	case Popover:
		return "popover"
	case Dialog:
		return "dialog"
	case Roving:
		return "roving"
	case Text:
		return "text"
	case If:
		return "if"
	case Each:
		return "each"
	case Component:
		return "component"
	default:
		return ""
	}
}

// Allocator hands out sequential marker numbers per slot.
type Allocator struct {
	counts [slotCount]int
}

// Snapshot captures all slot counters for a local scope.
type Snapshot struct {
	counts [slotCount]int
}

// Next returns the next marker number for slot and advances it.
func (a *Allocator) Next(slot Slot) int {
	index := a.counts[slot]
	a.counts[slot]++
	return index
}

// Snapshot returns the current counters.
func (a *Allocator) Snapshot() Snapshot {
	return Snapshot{counts: a.counts}
}

// Restore replaces the current counters with a saved snapshot.
func (a *Allocator) Restore(snapshot Snapshot) {
	a.counts = snapshot.counts
}

// Reset zeroes every slot counter.
func (a *Allocator) Reset() {
	a.counts = [slotCount]int{}
}

// MarkerDataName returns the marker attribute name for slot and marker.
func MarkerDataName(slot Slot, marker int) string {
	switch slot {
	case Attr:
		return "data-gothic-attr-" + MarkerValue(marker)
	case Class:
		return "data-gothic-class-" + MarkerValue(marker)
	case Event:
		return "data-gothic-on"
	case Focus:
		return "data-gothic-focus"
	case Scroll:
		return "data-gothic-scroll"
	case Popover:
		return "data-gothic-popover"
	case Dialog:
		return "data-gothic-dialog"
	case Roving:
		return "data-gothic-roving"
	default:
		return ""
	}
}

// MarkerValue formats a marker number.
func MarkerValue(marker int) string {
	return strconv.Itoa(marker)
}

// CommentMarker formats an HTML comment marker without its delimiters.
func CommentMarker(slot Slot, marker int, part string) string {
	return fmt.Sprintf("g:%s:%d:%s", SlotName(slot), marker, part)
}

// ComponentID formats a generated component instance id.
func ComponentID(index int) string {
	return "c" + strconv.Itoa(index)
}

// Truthy applies the shared attribute truthiness rule. False, nil, null,
// undefined, zero, empty strings, and the string "false" are false.
func Truthy(value any) bool {
	if isNil(value) {
		return false
	}
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return v != "" && v != "false"
	case int:
		return v != 0
	case int8:
		return v != 0
	case int16:
		return v != 0
	case int32:
		return v != 0
	case int64:
		return v != 0
	case uint:
		return v != 0
	case uint8:
		return v != 0
	case uint16:
		return v != 0
	case uint32:
		return v != 0
	case uint64:
		return v != 0
	case float32:
		return v != 0 && !math.IsNaN(float64(v))
	case float64:
		return v != 0 && !math.IsNaN(v)
	default:
		text := fmt.Sprint(value)
		return text != "" && text != "false"
	}
}

// Stringify formats a value for an attribute or property.
func Stringify(value any) string {
	if isNil(value) {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(value)
	}
}

// IsBooleanAttribute reports whether name is rendered as a boolean attribute.
func IsBooleanAttribute(name string) bool {
	switch name {
	case "checked", "disabled", "selected", "readonly", "required", "multiple",
		"autofocus", "hidden", "open", "inert", "novalidate", "formnovalidate":
		return true
	default:
		return false
	}
}

// IsTokenAttribute reports whether name is an aria-* or data-* attribute.
func IsTokenAttribute(name string) bool {
	return strings.HasPrefix(name, "aria-") || strings.HasPrefix(name, "data-")
}

// InitialAttribute returns the server-rendered form of a bound attribute.
// Present false means omitted. Bare true means an attribute without a value.
func InitialAttribute(name string, value any) (present, bare bool, text string) {
	if name == "value" {
		return true, false, Stringify(value)
	}
	if IsBooleanAttribute(name) {
		if !Truthy(value) {
			return false, false, ""
		}
		return true, true, ""
	}
	if IsTokenAttribute(name) {
		if isNil(value) || Stringify(value) == "" {
			return false, false, ""
		}
		return true, false, Stringify(value)
	}
	if isNil(value) {
		return false, false, ""
	}
	return true, false, Stringify(value)
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}
