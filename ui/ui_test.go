package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
)

func render(t *testing.T, c gothic.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestStateUpdatesMatchID(t *testing.T) {
	tabs := TabsState{ID: "settings", Value: "general"}
	tabs, _ = tabs.Update(TabsValueChanged{ID: "other", Value: "billing"})
	if tabs.Value != "general" {
		t.Fatalf("foreign tabs message changed state: %+v", tabs)
	}
	tabs, _ = tabs.Update(TabsValueChanged{ID: "settings", Value: "billing"})
	if tabs.Value != "billing" {
		t.Fatalf("tabs state = %+v", tabs)
	}

	acc := NewAccordionState("faq")
	acc, _ = acc.Update(AccordionValueChanged{ID: "faq", Value: "one"})
	if acc.Value != "one" {
		t.Fatalf("accordion state = %+v", acc)
	}

	cb := NewCheckboxState("done")
	cb, _ = cb.Update(CheckboxCheckedChanged{ID: "done", Checked: true})
	if !cb.Checked {
		t.Fatalf("checkbox state = %+v", cb)
	}

	sw := NewSwitchState("notify")
	sw, _ = sw.Update(SwitchCheckedChanged{ID: "notify", Checked: true})
	if !sw.Checked {
		t.Fatalf("switch state = %+v", sw)
	}

	pop := NewPopoverState("pop")
	pop, _ = pop.Update(PopoverOpenChanged{ID: "pop", Open: true})
	if !pop.Open {
		t.Fatalf("popover state = %+v", pop)
	}

	dlg := NewDialogState("dialog")
	dlg, _ = dlg.Update(DialogOpenChanged{ID: "dialog", Open: true})
	if !dlg.Open {
		t.Fatalf("dialog state = %+v", dlg)
	}

	menu := NewMenuState("menu")
	menu, _ = menu.Update(MenuOpenChanged{ID: "menu", Open: true})
	menu, _ = menu.Update(MenuValueChanged{ID: "menu", Value: "copy"})
	if menu.Value != "copy" || menu.Open {
		t.Fatalf("menu state = %+v", menu)
	}

	sel := NewSelectState("select")
	sel, _ = sel.Update(SelectOpenChanged{ID: "select", Open: true})
	sel, _ = sel.Update(SelectValueChanged{ID: "select", Value: "banana"})
	if sel.Value != "banana" || sel.Open {
		t.Fatalf("select state = %+v", sel)
	}

	tip := NewTooltipState("tip")
	tip, _ = tip.Update(TooltipOpenChanged{ID: "tip", Open: true})
	if !tip.Open {
		t.Fatalf("tooltip state = %+v", tip)
	}

	combo := NewComboboxState("fruit")
	combo, _ = combo.Update(ComboboxValueChanged{ID: "fruit", Value: "banana"})
	if combo.Value != "banana" {
		t.Fatalf("combobox state = %+v", combo)
	}
}

func TestTabsMarkup(t *testing.T) {
	state := TabsState{ID: "settings", Value: "general"}
	got := render(t, Tabs(
		state,
		TabsProps{Attrs: html.Attr{attr.Attr("data-test", "tabs")}},
		TabsList(
			state,
			TabsListProps{Label: dom.Ptr("Settings")},
			TabsTrigger(state, TabsTriggerProps{Value: "general"}, html.Static("General")),
			TabsTrigger(state, TabsTriggerProps{Value: "billing"}, html.Static("Billing")),
		),
		TabsPanel(state, TabsPanelProps{Value: "general"}, html.Static("General panel")),
		TabsPanel(state, TabsPanelProps{Value: "billing"}, html.Static("Billing panel")),
	))
	for _, want := range []string{
		`data-part="tabs"`,
		`data-test="tabs"`,
		`role="tablist"`,
		`aria-label="Settings"`,
		`id="settings-tab-general"`,
		`aria-selected="true"`,
		`id="settings-tab-billing"`,
		`aria-selected="false"`,
		`aria-controls="settings-panel-general"`,
		`id="settings-panel-general"`,
		`aria-labelledby="settings-tab-general"`,
		`data-gothic-roving="0"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("tabs markup missing %q\n\n%s", want, got)
		}
	}
	if strings.Count(got, ` role="tabpanel"`) != 2 {
		t.Fatalf("expected two tab panels\n\n%s", got)
	}
	if !strings.Contains(got, `id="settings-panel-billing" hidden`) && !strings.Contains(got, `hidden id="settings-panel-billing"`) {
		// attribute order is implementation detail; check the billing panel has hidden.
		for _, chunk := range strings.Split(got, `data-part="tabs-panel"`) {
			if strings.Contains(chunk, "Billing panel") && !strings.Contains(chunk, "hidden") {
				t.Errorf("inactive billing panel is not hidden: %s", chunk)
			}
		}
	}
}

func TestCheckboxAndAccordionMarkup(t *testing.T) {
	cb := render(t, Checkbox(
		CheckboxState{ID: "done", Checked: true},
		CheckboxProps{Name: dom.Ptr("done")},
		html.Static("Done"),
	))
	for _, want := range []string{`data-checked="true"`, `id="done"`, `checked`, `data-part="checkbox-input"`} {
		if !strings.Contains(cb, want) {
			t.Errorf("checkbox markup missing %q\n\n%s", want, cb)
		}
	}

	acc := AccordionState{ID: "faq", Value: "one"}
	got := render(t, Accordion(
		acc,
		AccordionProps{},
		AccordionItem(
			acc,
			AccordionItemProps{Value: "one"},
			AccordionTrigger(acc, AccordionTriggerProps{Value: "one"}, html.Static("One")),
			AccordionPanel(acc, AccordionPanelProps{Value: "one"}, html.Static("Body")),
		),
	))
	for _, want := range []string{
		`aria-expanded="true"`,
		`aria-controls="faq-panel-one"`,
		`id="faq-trigger-one"`,
		`id="faq-panel-one"`,
		`aria-labelledby="faq-trigger-one"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("accordion markup missing %q\n\n%s", want, got)
		}
	}
}

func TestComboboxMultipleSelectionUpdates(t *testing.T) {
	items := []ComboboxItem{
		{Value: "apple", Label: "Apple"},
		{Value: "fig", Label: "Fig"},
		{Value: "grape", Label: "Grape"},
	}
	props := ComboboxProps{
		Items:    items,
		Multiple: dom.BoolPtr(true),
		State:    ComboboxState{ID: "fruits", Values: []string{"apple", "fig"}},
	}
	m, _ := (ComboboxModel{}).Update(gothic.PropsChanged{Initial: true}, props)
	if len(m.Selected) != 2 || !m.SelectedSet["apple"] || !m.SelectedSet["fig"] {
		t.Fatalf("initial selection = %+v", m.Selected)
	}

	m, _ = m.Update(ComboboxRemove{Value: "apple"}, props)
	if len(m.Selected) != 1 || m.Selected[0].Value != "fig" || m.SelectedSet["apple"] {
		t.Fatalf("after remove = %+v set=%v", m.Selected, m.SelectedSet)
	}

	m, _ = m.Update(ComboboxSelected{Index: 2}, props)
	if len(m.Selected) != 2 || !m.SelectedSet["grape"] {
		t.Fatalf("after add = %+v set=%v", m.Selected, m.SelectedSet)
	}

	props.State = ComboboxState{ID: "fruits", Values: []string{"grape"}}
	m, _ = m.Update(gothic.PropsChanged{}, props)
	if len(m.Selected) != 1 || m.Selected[0].Value != "grape" {
		t.Fatalf("after sync = %+v set=%v", m.Selected, m.SelectedSet)
	}
}

func TestComboboxMultipleMarkup(t *testing.T) {
	items := []ComboboxItem{{Value: "apple", Label: "Apple"}, {Value: "fig", Label: "Fig"}}
	props := ComboboxProps{
		Items:      items,
		Multiple:   dom.BoolPtr(true),
		FieldLabel: dom.Ptr("Fruits"),
		Clearable:  dom.BoolPtr(true),
		State:      ComboboxState{ID: "fruits", Values: []string{"apple", "fig"}},
	}
	m, _ := (ComboboxModel{}).Update(gothic.PropsChanged{Initial: true}, props)
	m.Open = true
	markup := render(t, m.View(props))
	control := strings.Index(markup, `data-part="combobox-control"`)
	chips := strings.Index(markup, `data-part="combobox-chips"`)
	input := strings.Index(markup, `data-part="combobox-input"`)
	if control < 0 || chips < 0 || input < 0 || !(control < chips && chips < input) {
		t.Fatalf("chips are not inside the control before the input\n\n%s", markup)
	}
	for _, want := range []string{
		`data-part="combobox-chip"`,
		`aria-label="Remove Apple"`,
		`data-selected="true"`,
		`data-part="combobox-clear"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("multiple combobox markup missing %q\n\n%s", want, markup)
		}
	}
}

func TestFormFieldAndInputMarkup(t *testing.T) {
	form := render(t, Form(
		FormProps{OnSubmit: struct{ Submitted bool }{Submitted: true}},
		Field(
			FieldProps{
				ID:          "email",
				Label:       "Email",
				Description: dom.Ptr("We never share it."),
				Error:       dom.Ptr("Enter an email."),
				Invalid:     dom.BoolPtr(true),
				Required:    dom.BoolPtr(true),
			},
			Input(InputProps{
				ID:          "email",
				Name:        dom.Ptr("email"),
				Type:        dom.Ptr("email"),
				Value:       dom.Ptr("ada@example.com"),
				Placeholder: dom.Ptr("you@example.com"),
				Invalid:     dom.BoolPtr(true),
				Required:    dom.BoolPtr(true),
				DescribedBy: dom.Ptr("email-description email-error"),
			}),
		),
	))
	for _, want := range []string{
		`data-part="form"`,
		`data-part="field"`,
		`data-part="field-label"`,
		`for="email"`,
		`data-part="field-description"`,
		`id="email-description"`,
		`data-part="field-error"`,
		`id="email-error"`,
		`data-part="input"`,
		`type="email"`,
		`name="email"`,
		`value="ada@example.com"`,
		`placeholder="you@example.com"`,
		`aria-invalid="true"`,
		`aria-describedby="email-description email-error"`,
		`data-invalid="true"`,
		`data-required="true"`,
	} {
		if !strings.Contains(form, want) {
			t.Errorf("form markup missing %q\n\n%s", want, form)
		}
	}
	empty := uiRenderFieldWithoutLabel(t)
	if strings.Contains(empty, `data-part="field-label"`) {
		t.Errorf("empty field label should be omitted\n\n%s", empty)
	}
}

func uiRenderFieldWithoutLabel(t *testing.T) string {
	t.Helper()
	return render(t, Field(FieldProps{ID: "name"}, Input(InputProps{ID: "name"})))
}
