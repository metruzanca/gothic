package taste

import (
	"github.com/metruzanca/gothic"
	. "github.com/metruzanca/gothic/html" //nolint:staticcheck // Mirrors the README example.
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type Model struct {
	Count int
}

type Increment struct{}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg.(type) {
	case Increment:
		m.Count++
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return Main(
		Attr{attr.Class("app")},
		H1(nil, Static("Hello, gothic")),
		Button(
			Attr{event.OnClick(Increment{})},
			Static("Count: "), Text(m.Count),
		),
	)
}
