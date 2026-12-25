// Package event builds DOM event bindings for gothic views.
package event

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/internal/attribute"
)

func bind(name string, value any) attr.Attribute {
	return attribute.New(attribute.Event, name, value)
}

// OnClick dispatches msg on click.
func OnClick(msg gothic.Msg) attr.Attribute { return bind("onclick", msg) }

// OnEnter dispatches msg on Enter keydown.
func OnEnter(msg gothic.Msg) attr.Attribute { return bind("onenter", msg) }

// OnEscape dispatches msg on Escape keydown.
func OnEscape(msg gothic.Msg) attr.Attribute { return bind("onescape", msg) }

// OnBlur dispatches msg on blur.
func OnBlur(msg gothic.Msg) attr.Attribute { return bind("onblur", msg) }

// OnDblClick dispatches msg on double click.
func OnDblClick(msg gothic.Msg) attr.Attribute { return bind("ondblclick", msg) }

// OnSubmit dispatches msg on form submit after preventing the default navigation.
func OnSubmit(msg gothic.Msg) attr.Attribute { return bind("onsubmit", msg) }

// OnFocus dispatches msg on focus.
func OnFocus(msg gothic.Msg) attr.Attribute { return bind("onfocus", msg) }

// OnKeyNav dispatches msg for navigation keys.
func OnKeyNav(msg gothic.Msg) attr.Attribute { return bind("onkeynav", msg) }

// OnKeyNavFunc dispatches the message returned by fn for navigation keys.
func OnKeyNavFunc(fn func(gothic.Event) gothic.Msg) attr.Attribute { return bind("onkeynav", fn) }

// OnScroll dispatches the message returned by fn on scroll.
func OnScroll(fn func(gothic.Event) gothic.Msg) attr.Attribute { return bind("onscroll", fn) }

// OnMouseEnter dispatches msg when the pointer enters the element.
func OnMouseEnter(msg gothic.Msg) attr.Attribute { return bind("onmouseenter", msg) }

// OnMouseLeave dispatches msg when the pointer leaves the element.
func OnMouseLeave(msg gothic.Msg) attr.Attribute { return bind("onmouseleave", msg) }

// OnMouseDown dispatches msg when the pointer is pressed on the element.
func OnMouseDown(msg gothic.Msg) attr.Attribute { return bind("onmousedown", msg) }

// OnChange dispatches the message returned by fn on change.
func OnChange(fn func(gothic.Event) gothic.Msg) attr.Attribute { return bind("onchange", fn) }

// OnChangeMsg dispatches msg on change.
func OnChangeMsg(msg gothic.Msg) attr.Attribute { return bind("onchange", msg) }

// OnInput dispatches the message returned by fn on input.
func OnInput(fn func(gothic.Event) gothic.Msg) attr.Attribute { return bind("oninput", fn) }

// OnInputMsg dispatches msg on input.
func OnInputMsg(msg gothic.Msg) attr.Attribute { return bind("oninput", msg) }

// On binds an event by DOM event name or shortcut (click, input, enter, escape,
// keynav) to a message value.
func On(name string, msg gothic.Msg) attr.Attribute {
	return bind("on"+name, msg)
}

// OnFunc binds an event to a handler that receives the browser event.
func OnFunc(name string, fn func(gothic.Event) gothic.Msg) attr.Attribute {
	return bind("on"+name, fn)
}

// EventKey returns the keyboard key for an event expression passed through a
// component prop. It is compiled to event.key in the browser.
func EventKey() string { return "" }

// EventTargetValue returns the event target value in the browser.
func EventTargetValue() string { return "" }

// EventTargetChecked returns the event target checked state in the browser.
func EventTargetChecked() bool { return false }

// EventTargetScrollTop returns the event target scroll position in the browser.
func EventTargetScrollTop() int { return 0 }

// EventNewState returns newState for a native popover toggle event.
func EventNewState() string { return "" }
