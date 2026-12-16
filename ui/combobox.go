package ui

import (
	"strings"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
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
		html.Attr{
			attr.Attr("data-part", "combobox"),
			attr.Bind("data-open", dom.If(m.Open, "true", "")),
			attr.Bind("data-invalid", dom.If(props.Invalid != nil && *props.Invalid, "true", "")),
			attr.Bind("data-multiple", dom.If(m.Multi, "true", "")),
		},
		html.If(props.FieldLabel != nil,
			html.Label(
				html.Attr{
					attr.Attr("data-part", "combobox-label"),
					attr.Bind("for", props.ID),
				},
				html.Text(dom.Str(props.FieldLabel)),
			),
		),
		html.If(m.Multi && len(m.Selected) > 0,
			html.Div(
				html.Attr{attr.Attr("data-part", "combobox-chips")},
				html.For(m.Selected, func(item ComboboxItem, i int) gothic.Component {
					return html.Keyed(item.Value,
						html.Span(
							html.Attr{attr.Attr("data-part", "combobox-chip")},
							html.Span(html.Attr{attr.Attr("data-part", "combobox-chip-label")}, html.Text(item.Label)),
							html.Button(
								html.Attr{
									attr.Attr("data-part", "combobox-chip-remove"),
									attr.Attr("type", "button"),
									attr.Bind("aria-label", "Remove "+item.Label),
									event.OnClick(ComboboxRemove{Value: item.Value}),
								},
								html.Static("×"),
							),
						),
					)
				}),
			),
		),
		html.Div(
			html.Attr{attr.Attr("data-part", "combobox-control")},
			html.Input(html.Attr{
				attr.Attr("data-part", "combobox-input"),
				attr.Bind("id", props.ID),
				attr.Attr("role", "combobox"),
				attr.Bind("aria-expanded", dom.If(m.Open, "true", "false")),
				attr.Bind("aria-controls", props.ID+"-listbox"),
				attr.Attr("aria-autocomplete", "list"),
				attr.Bind("aria-activedescendant", dom.If(m.Open && len(m.Visible) > 0, dom.ID(props.ID+"-option", m.Active), "")),
				attr.Bind("aria-label", dom.Str(props.AriaLabel)),
				attr.Bind("aria-invalid", dom.True(props.Invalid)),
				attr.Attr("autocomplete", "off"),
				attr.Bind("placeholder", dom.Str(props.Placeholder)),
				attr.Value(m.Query),
				attr.Bind("disabled", props.Disabled != nil && *props.Disabled),
				attr.Bind("required", props.Required != nil && *props.Required),
				event.OnInput(func(e gothic.Event) gothic.Msg {
					return ComboboxInput{Text: e.TargetValue()}
				}),
				event.OnFocus(ComboboxOpened{}),
				event.OnBlur(ComboboxClosed{}),
				event.OnKeyNavFunc(func(e gothic.Event) gothic.Msg {
					return ComboboxKey{Key: e.Key()}
				}),
			}),
			html.If(props.Clearable != nil && *props.Clearable && ((m.Multi && len(m.Selected) > 0) || (!m.Multi && m.Value != "")),
				html.Button(
					html.Attr{
						attr.Attr("data-part", "combobox-clear"),
						attr.Attr("type", "button"),
						attr.Bind("aria-label", dom.StrOr(props.ClearLabel, "Clear")),
						event.OnClick(ComboboxCleared{}),
					},
					html.Static("×"),
				),
			),
		),
		html.If(m.Open,
			html.Ul(
				html.Attr{
					attr.Attr("data-part", "combobox-listbox"),
					attr.Bind("id", props.ID+"-listbox"),
					attr.Attr("role", "listbox"),
					attr.Bind("aria-multiselectable", dom.If(m.Multi, "true", "false")),
				},
				html.If(len(m.Visible) == 0,
					html.Li(html.Attr{attr.Attr("data-part", "combobox-empty")}, html.Text(dom.StrOr(props.EmptyText, "No results"))),
				),
				html.For(m.Visible, func(item ComboboxItem, i int) gothic.Component {
					return html.Li(
						html.Attr{
							attr.Attr("data-part", "combobox-option"),
							attr.Bind("id", dom.ID(props.ID+"-option", i)),
							attr.Attr("role", "option"),
							attr.Bind("aria-selected", dom.If(m.SelectedSet[item.Value], "true", "false")),
							attr.Bind("data-highlighted", dom.If(i == m.Active, "true", "")),
							attr.Bind("data-hovered", dom.If(i == m.Hovered, "true", "")),
							attr.Scroll(i == m.Active),
							event.OnMouseEnter(ComboboxHovered{Index: i}),
							event.OnMouseLeave(ComboboxUnhovered{Index: i}),
							event.OnMouseDown(ComboboxSelected{Index: i}),
						},
						html.Text(item.Label),
					)
				}),
			),
		),
		html.If(props.Name != nil,
			html.If(m.Multi,
				html.Div(
					html.Attr{},
					html.For(m.Selected, func(item ComboboxItem, i int) gothic.Component {
						return html.Input(html.Attr{
							attr.Attr("type", "hidden"),
							attr.Bind("name", dom.Str(props.Name)),
							attr.Value(item.Value),
						})
					}),
				),
				html.Input(html.Attr{
					attr.Attr("type", "hidden"),
					attr.Bind("name", dom.Str(props.Name)),
					attr.Value(m.Value),
				}),
			),
		),
	)
}

func Combobox(props ComboboxProps) gothic.Component {
	return html.IslandProps(ComboboxModel{}, props)
}
