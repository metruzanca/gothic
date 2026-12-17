package main

import (
	"context"
	"time"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

type Model struct {
	Query      string
	Result     string
	Searching  bool
	Error      string
	Ticking    bool
	Ticks      int
	Watching   bool
	WatchLabel string
	WatchCount int
	LastLine   string
}

type Procedures interface {
	gothic.RPCService
	Search(ctx context.Context, query string) (string, error)
	Check(ctx context.Context) error
	Watch(ctx context.Context, label string) (<-chan StreamLine, error)
}

type QueryChanged struct{ Query string }
type SearchRequested struct{ Query string }
type SearchLoaded struct {
	Query  string
	Result string
}
type SearchFailed struct{ Message string }
type ToggleTicking struct{}
type ClockTick struct{}
type ToggleWatching struct{}
type StreamLine struct{ Text string }
type CheckRequested struct{}
type CheckOK struct{}

func (m Model) Init() gothic.Cmd {
	return nil
}

func (m Model) Subscriptions() []gothic.Sub {
	if m.Ticking && m.Watching {
		return []gothic.Sub{
			gothic.Every(time.Second, ClockTick{}),
			gothic.OnStream(Watch(m.WatchLabel)),
		}
	}
	if m.Ticking {
		return []gothic.Sub{gothic.Every(time.Second, ClockTick{})}
	}
	if m.Watching {
		return []gothic.Sub{gothic.OnStream(Watch(m.WatchLabel))}
	}
	return nil
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case QueryChanged:
		m.Query = msg.Query
		m.Error = ""
		if msg.Query == "" {
			m.Result = ""
			m.Searching = false
			return m, nil
		}
		query := msg.Query
		m.Searching = true
		return m, gothic.Latest(gothic.Tick(300*time.Millisecond, SearchRequested{Query: query}))
	case SearchRequested:
		query := msg.Query
		return m, gothic.Latest(func() gothic.Msg {
			result, err := Search(query)
			if err != nil {
				return SearchFailed{Message: err.Error()}
			}
			return SearchLoaded{Query: query, Result: result}
		})
	case SearchLoaded:
		if msg.Query == m.Query {
			m.Result = msg.Result
			m.Searching = false
		}
	case SearchFailed:
		m.Error = msg.Message
		m.Searching = false
	case ToggleTicking:
		m.Ticking = !m.Ticking
	case ClockTick:
		m.Ticks++
	case ToggleWatching:
		m.Watching = !m.Watching
		m.LastLine = ""
	case StreamLine:
		m.LastLine = msg.Text
		m.WatchCount++
	case gothic.StreamFailed:
		m.Error = msg.Message
	case CheckRequested:
		return m, func() gothic.Msg {
			Check()
			return CheckOK{}
		}
	case CheckOK:
		m.Error = ""
	case gothic.CommandFailed:
		m.Error = msg.Message
	}
	return m, nil
}

func (m Model) View() gothic.Component {
	return html.Main(
		html.Attr{attr.Class("effects")},
		html.H1(nil, html.Static("Gothic effects")),
		html.Section(
			nil,
			html.H2(nil, html.Static("Debounced search")),
			html.P(nil, html.Static("Each keystroke restarts a 300ms gothic.Tick wrapped in gothic.Latest.")),
			html.Input(html.Attr{
				attr.Attr("id", "query"),
				attr.Attr("placeholder", "Type a word"),
				attr.Value(m.Query),
				event.OnInput(func(e gothic.Event) gothic.Msg {
					return QueryChanged{Query: e.TargetValue()}
				}),
			}),
			html.If(m.Searching,
				html.P(html.Attr{attr.Class("status")}, html.Static("Searching...")),
				html.P(html.Attr{attr.Class("status")}, html.Static("Result: "), html.Text(m.Result)),
			),
		),
		html.Section(
			nil,
			html.H2(nil, html.Static("Clock subscription")),
			html.P(nil, html.Static("Ticks: "), html.Text(m.Ticks)),
			html.Button(
				html.Attr{event.OnClick(ToggleTicking{})},
				html.If(m.Ticking, html.Static("Stop clock"), html.Static("Start clock")),
			),
		),
		html.Section(
			nil,
			html.H2(nil, html.Static("Streaming procedure")),
			html.P(nil, html.Static("A server channel streams lines into Update through gothic.OnStream.")),
			html.Button(
				html.Attr{event.OnClick(ToggleWatching{})},
				html.If(m.Watching, html.Static("Stop stream"), html.Static("Start stream")),
			),
			html.P(nil, html.Static("Lines: "), html.Text(m.WatchCount)),
			html.If(m.LastLine != "", html.P(html.Attr{attr.Class("status")}, html.Text(m.LastLine))),
		),
		html.Section(
			nil,
			html.H2(nil, html.Static("Command failure")),
			html.P(nil, html.Static("A failed procedure call becomes gothic.CommandFailed for Update.")),
			html.Button(html.Attr{event.OnClick(CheckRequested{})}, html.Static("Run failing check")),
			html.If(m.Error != "", html.P(html.Attr{attr.Class("error")}, html.Text(m.Error))),
		),
	)
}
