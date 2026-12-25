package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
)

func renderKit(t *testing.T, c gothic.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestFormFieldInputMarkup(t *testing.T) {
	got := renderKit(t, Form(
		FormProps{OnSubmit: struct{ Submitted bool }{Submitted: true}},
		Field(
			FieldProps{ID: "email", Label: "Email", Description: dom.Ptr("Help"), Error: dom.Ptr("Bad"), Invalid: dom.BoolPtr(true)},
			Input(InputProps{ID: "email", Name: dom.Ptr("email"), Type: dom.Ptr("email"), Invalid: dom.BoolPtr(true), Required: dom.BoolPtr(true)}),
		),
	))
	for _, want := range []string{
		`data-part="form"`,
		`class="kit-form flex flex-col gap-4 "`,
		`class="kit-field flex flex-col gap-1.5 "`,
		`data-part="field-label"`,
		`data-part="field-description"`,
		`data-part="field-error"`,
		`data-part="input"`,
		`class="kit-input "`,
		`type="email"`,
		`aria-invalid="true"`,
		`data-invalid="true"`,
		`data-required="true"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("kit form markup missing %q\n\n%s", want, got)
		}
	}
}

func TestFieldEmptyLabelIsOmitted(t *testing.T) {
	got := renderKit(t, Field(FieldProps{ID: "name"}, Input(InputProps{ID: "name"})))
	if strings.Contains(got, `data-part="field-label"`) {
		t.Errorf("empty field label should be omitted\n\n%s", got)
	}
}
