package taste

import (
	"github.com/metruzanca/gothic"
	. "github.com/metruzanca/gothic/html" //nolint:staticcheck // Mirrors the README example.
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
		Attrs{Class("app")},
		H1(nil, Static("Hello, gothic")),
		Button(
			Attrs{OnClick(Increment{})},
			Static("Count: "), Text(m.Count),
		),
	)
}
