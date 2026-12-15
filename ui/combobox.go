package ui

import (
	"strings"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
)

type ComboboxItem struct {
	Value string
	Label string
}

type ComboboxProps struct {
	ID          string
	Items       []ComboboxItem
	FieldLabel  *string
	Value       *string
	Label       *string
	Values      []string
	Multiple    *bool
	AriaLabel   *string
	Placeholder *string
	EmptyText   *string
	Name        *string
	Disabled    *bool
	Required    *bool
	Invalid     *bool
	Clearable   *bool
	ClearLabel  *string
}

type ComboboxModel struct {
	Query       string
	Value       string
	Label       string
	Multi       bool
	Selected    []ComboboxItem
	SelectedSet map[string]bool
	Open        bool
	Active      int
	Hovered     int
	Visible     []ComboboxItem
}

type ComboboxValueChanged struct {
	ID    string
	Value string
	Label string
}

type ComboboxValuesChanged struct {
	ID     string
	Values []string
	Labels []string
}

type ComboboxInput struct{ Text string }
type ComboboxKey struct{ Key string }
type ComboboxSelected struct{ Index int }
type ComboboxRemove struct{ Value string }
type ComboboxHovered struct{ Index int }
type ComboboxUnhovered struct{ Index int }
type ComboboxOpened struct{}
type ComboboxClosed struct{}
type ComboboxCleared struct{}

func (m ComboboxModel) Init() gothic.Cmd { return nil }

func (m ComboboxModel) Update(msg gothic.Msg, props ComboboxProps) (ComboboxModel, gothic.Cmd) {
	switch msg := msg.(type) {
	case gothic.PropsChanged:
		if msg.Initial {
			m.Multi = props.Multiple != nil && *props.Multiple
			m.Hovered = -1
			m.Visible = props.Items
			m.Active = 0
			m.SelectedSet = map[string]bool{}
			if m.Multi {
				for _, item := range props.Items {
					for _, value := range props.Values {
						if item.Value == value {
							m.Selected = append(m.Selected, item)
							m.SelectedSet[item.Value] = true
						}
					}
				}
			} else {
				if props.Value != nil {
					m.Value = *props.Value
					m.SelectedSet[m.Value] = true
				}
				if props.Label != nil {
					m.Label = *props.Label
				}
				m.Query = m.Label
				if m.Query == "" {
					m.Query = m.Value
				}
			}
		}
	case ComboboxInput:
		m.Query = msg.Text
		m.Open = true
		m.Visible = nil
		query := strings.ToLower(strings.TrimSpace(msg.Text))
		for _, item := range props.Items {
			if query == "" || strings.Contains(strings.ToLower(item.Label), query) {
				m.Visible = append(m.Visible, item)
			}
		}
		m.Active = 0
	case ComboboxOpened:
		m.Open = true
		if m.Multi {
			m.Query = ""
		} else if m.Query == m.Label {
			m.Query = ""
		}
		m.Visible = props.Items
		m.Active = 0
	case ComboboxClosed:
		m.Open = false
		if m.Multi {
			m.Query = ""
		} else {
			m.Query = m.Label
		}
	case ComboboxHovered:
		if msg.Index >= 0 {
			m.Hovered = msg.Index
			m.Active = msg.Index
		}
	case ComboboxUnhovered:
		if m.Hovered == msg.Index {
			m.Hovered = -1
		}
	case ComboboxKey:
		if !m.Open {
			if msg.Key == "ArrowDown" || msg.Key == "Enter" {
				m.Open = true
				m.Visible = props.Items
				m.Active = 0
			}
			return m, nil
		}
		switch msg.Key {
		case "ArrowDown":
			if len(m.Visible) > 0 {
				m.Active = (m.Active + 1) % len(m.Visible)
			}
		case "ArrowUp":
			if len(m.Visible) > 0 {
				m.Active = (m.Active - 1 + len(m.Visible)) % len(m.Visible)
			}
		case "Home":
			m.Active = 0
		case "End":
			if len(m.Visible) > 0 {
				m.Active = len(m.Visible) - 1
			}
		case "PageDown":
			if len(m.Visible) > 0 {
				m.Active = m.Active + 10
				if m.Active >= len(m.Visible) {
					m.Active = len(m.Visible) - 1
				}
			}
		case "PageUp":
			m.Active = m.Active - 10
			if m.Active < 0 {
				m.Active = 0
			}
		case "Enter":
			if len(m.Visible) > 0 && m.Active >= 0 && m.Active < len(m.Visible) {
				if m.Multi {
					item := m.Visible[m.Active]
					if m.SelectedSet[item.Value] {
						next := []ComboboxItem{}
						for _, selected := range m.Selected {
							if selected.Value != item.Value {
								next = append(next, selected)
							}
						}
						m.Selected = next
						delete(m.SelectedSet, item.Value)
					} else {
						m.Selected = append(m.Selected, item)
						m.SelectedSet[item.Value] = true
					}
					m.Query = ""
					m.Open = true
					m.Visible = props.Items
					m.Active = 0
					values := []string{}
					labels := []string{}
					for _, selected := range m.Selected {
						values = append(values, selected.Value)
						labels = append(labels, selected.Label)
					}
					return m, gothic.Emit(ComboboxValuesChanged{ID: props.ID, Values: values, Labels: labels})
				}
				item := m.Visible[m.Active]
				m.Value = item.Value
				m.Label = item.Label
				m.Query = item.Label
				m.Open = false
				m.SelectedSet = map[string]bool{item.Value: true}
				return m, gothic.Emit(ComboboxValueChanged{ID: props.ID, Value: m.Value, Label: m.Label})
			}
		case "Escape":
			m.Open = false
			if m.Multi {
				m.Query = ""
			} else {
				m.Query = m.Label
			}
		}
	case ComboboxSelected:
		if msg.Index >= 0 && msg.Index < len(m.Visible) {
			if m.Multi {
				item := m.Visible[msg.Index]
				if m.SelectedSet[item.Value] {
					next := []ComboboxItem{}
					for _, selected := range m.Selected {
						if selected.Value != item.Value {
							next = append(next, selected)
						}
					}
					m.Selected = next
					delete(m.SelectedSet, item.Value)
				} else {
					m.Selected = append(m.Selected, item)
					m.SelectedSet[item.Value] = true
				}
				m.Query = ""
				m.Open = true
				m.Visible = props.Items
				m.Active = 0
				values := []string{}
				labels := []string{}
				for _, selected := range m.Selected {
					values = append(values, selected.Value)
					labels = append(labels, selected.Label)
				}
				return m, gothic.Emit(ComboboxValuesChanged{ID: props.ID, Values: values, Labels: labels})
			}
			item := m.Visible[msg.Index]
			m.Value = item.Value
			m.Label = item.Label
			m.Query = item.Label
			m.Open = false
			m.SelectedSet = map[string]bool{item.Value: true}
			return m, gothic.Emit(ComboboxValueChanged{ID: props.ID, Value: m.Value, Label: m.Label})
		}
	case ComboboxRemove:
		next := []ComboboxItem{}
		for _, item := range m.Selected {
			if item.Value != msg.Value {
				next = append(next, item)
			}
		}
		m.Selected = next
		delete(m.SelectedSet, msg.Value)
		values := []string{}
		labels := []string{}
		for _, selected := range m.Selected {
			values = append(values, selected.Value)
			labels = append(labels, selected.Label)
		}
		return m, gothic.Emit(ComboboxValuesChanged{ID: props.ID, Values: values, Labels: labels})
	case ComboboxCleared:
		m.Query = ""
		m.Open = false
		if m.Multi {
			m.Selected = nil
			m.SelectedSet = map[string]bool{}
			return m, gothic.Emit(ComboboxValuesChanged{ID: props.ID})
		}
		m.Value = ""
		m.Label = ""
		m.SelectedSet = map[string]bool{}
		return m, gothic.Emit(ComboboxValueChanged{ID: props.ID, Value: "", Label: ""})
	}
	return m, nil
}

func (m ComboboxModel) View(props ComboboxProps) gothic.Component {
	return html.Div(
		html.Attrs{
			html.Attr("data-part", "combobox"),
			html.Bind("data-open", dom.If(m.Open, "true", "")),
			html.Bind("data-invalid", dom.If(props.Invalid != nil && *props.Invalid, "true", "")),
			html.Bind("data-multiple", dom.If(m.Multi, "true", "")),
		},
		html.If(props.FieldLabel != nil,
			html.Label(
				html.Attrs{
					html.Attr("data-part", "combobox-label"),
					html.Bind("for", props.ID),
				},
				html.Text(dom.Str(props.FieldLabel)),
			),
		),
		html.If(m.Multi && len(m.Selected) > 0,
			html.Div(
				html.Attrs{html.Attr("data-part", "combobox-chips")},
				html.For(m.Selected, func(item ComboboxItem, i int) gothic.Component {
					return html.Keyed(item.Value,
						html.Span(
							html.Attrs{html.Attr("data-part", "combobox-chip")},
							html.Span(html.Attrs{html.Attr("data-part", "combobox-chip-label")}, html.Text(item.Label)),
							html.Button(
								html.Attrs{
									html.Attr("data-part", "combobox-chip-remove"),
									html.Attr("type", "button"),
									html.Bind("aria-label", "Remove "+item.Label),
									html.OnClick(ComboboxRemove{Value: item.Value}),
								},
								html.Static("×"),
							),
						),
					)
				}),
			),
		),
		html.Div(
			html.Attrs{html.Attr("data-part", "combobox-control")},
			html.Input(html.Attrs{
				html.Attr("data-part", "combobox-input"),
				html.Bind("id", props.ID),
				html.Attr("role", "combobox"),
				html.Bind("aria-expanded", dom.If(m.Open, "true", "false")),
				html.Bind("aria-controls", props.ID+"-listbox"),
				html.Attr("aria-autocomplete", "list"),
				html.Bind("aria-activedescendant", dom.If(m.Open && len(m.Visible) > 0, dom.ID(props.ID+"-option", m.Active), "")),
				html.Bind("aria-label", dom.Str(props.AriaLabel)),
				html.Bind("aria-invalid", dom.True(props.Invalid)),
				html.Attr("autocomplete", "off"),
				html.Bind("placeholder", dom.Str(props.Placeholder)),
				html.Value(m.Query),
				html.Bind("disabled", props.Disabled != nil && *props.Disabled),
				html.Bind("required", props.Required != nil && *props.Required),
				html.OnInput(func(e gothic.Event) gothic.Msg {
					return ComboboxInput{Text: e.TargetValue()}
				}),
				html.OnFocus(ComboboxOpened{}),
				html.OnBlur(ComboboxClosed{}),
				html.OnKeyNavFunc(func(e gothic.Event) gothic.Msg {
					return ComboboxKey{Key: e.Key()}
				}),
			}),
			html.If(props.Clearable != nil && *props.Clearable && ((m.Multi && len(m.Selected) > 0) || (!m.Multi && m.Value != "")),
				html.Button(
					html.Attrs{
						html.Attr("data-part", "combobox-clear"),
						html.Attr("type", "button"),
						html.Bind("aria-label", dom.StrOr(props.ClearLabel, "Clear")),
						html.OnClick(ComboboxCleared{}),
					},
					html.Static("×"),
				),
			),
		),
		html.If(m.Open,
			html.Ul(
				html.Attrs{
					html.Attr("data-part", "combobox-listbox"),
					html.Bind("id", props.ID+"-listbox"),
					html.Attr("role", "listbox"),
					html.Bind("aria-multiselectable", dom.If(m.Multi, "true", "false")),
				},
				html.If(len(m.Visible) == 0,
					html.Li(html.Attrs{html.Attr("data-part", "combobox-empty")}, html.Text(dom.StrOr(props.EmptyText, "No results"))),
				),
				html.For(m.Visible, func(item ComboboxItem, i int) gothic.Component {
					return html.Li(
						html.Attrs{
							html.Attr("data-part", "combobox-option"),
							html.Bind("id", dom.ID(props.ID+"-option", i)),
							html.Attr("role", "option"),
							html.Bind("aria-selected", dom.If(m.SelectedSet[item.Value], "true", "false")),
							html.Bind("data-highlighted", dom.If(i == m.Active, "true", "")),
							html.Bind("data-hovered", dom.If(i == m.Hovered, "true", "")),
							html.Scroll(i == m.Active),
							html.OnMouseEnter(ComboboxHovered{Index: i}),
							html.OnMouseLeave(ComboboxUnhovered{Index: i}),
							html.OnMouseDown(ComboboxSelected{Index: i}),
						},
						html.Text(item.Label),
					)
				}),
			),
		),
		html.If(props.Name != nil,
			html.If(m.Multi,
				html.Div(
					html.Attrs{},
					html.For(m.Selected, func(item ComboboxItem, i int) gothic.Component {
						return html.Input(html.Attrs{
							html.Attr("type", "hidden"),
							html.Bind("name", dom.Str(props.Name)),
							html.Value(item.Value),
						})
					}),
				),
				html.Input(html.Attrs{
					html.Attr("type", "hidden"),
					html.Bind("name", dom.Str(props.Name)),
					html.Value(m.Value),
				}),
			),
		),
	)
}

func Combobox(props ComboboxProps) gothic.Component {
	return html.IslandProps(ComboboxModel{}, props)
}
