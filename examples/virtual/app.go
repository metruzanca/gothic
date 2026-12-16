package main

import (
	"fmt"

	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/dom"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
	"github.com/metruzanca/gothic/virtual"
)

const (
	totalRows      = 5000
	rowsViewport   = 432
	rowHeight      = 36
	otherViewport  = 392
	otherRowHeight = 56
)

type RowData struct {
	Title  string
	Detail string
}

type OtherRowData struct {
	Name string
	Meta string
}

type Model struct {
	Rows      []RowData
	OtherRows []OtherRowData
	RowsWin   virtual.Window
	OtherWin  virtual.Window
}

type RowsScrolled struct{ Top int }
type OtherScrolled struct{ Top int }

func NewModel() Model {
	rows := make([]RowData, totalRows)
	for i := range rows {
		n := i + 1
		rows[i] = RowData{
			Title:  fmt.Sprintf("Row %d", n),
			Detail: fmt.Sprintf("Virtual row %d of %d", n, totalRows),
		}
	}
	other := make([]OtherRowData, 200)
	for i := range other {
		n := i + 1
		detail := fmt.Sprintf("Second list row %d", n)
		if n%3 == 0 {
			detail = detail + " with a longer description that wraps onto another line."
		}
		other[i] = OtherRowData{
			Name: fmt.Sprintf("Item %d", n),
			Meta: detail,
		}
	}
	model := Model{Rows: rows, OtherRows: other}
	model.RowsWin = virtual.WindowFor(0, rowHeight, rowsViewport, len(rows))
	model.OtherWin = virtual.WindowFor(0, otherRowHeight, otherViewport, len(other))
	return model
}

func (m Model) Init() gothic.Cmd {
	return nil
}

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case RowsScrolled:
		m.RowsWin = virtual.WindowFor(msg.Top, rowHeight, rowsViewport, len(m.Rows))
	case OtherScrolled:
		m.OtherWin = virtual.WindowFor(msg.Top, otherRowHeight, otherViewport, len(m.OtherRows))
	}
	return m, nil
}

func (model Model) View() gothic.Component {
	return html.Main(
		html.Attr{attr.Class("app")},
		html.H1(nil, html.Static("Virtualized list")),
		html.P(html.Attr{attr.Class("hint")}, html.Static("5,000 rows with only the visible window in the DOM. Scroll inside the list.")),
		html.Div(
			html.Attr{
				attr.Class("viewport"),
				attr.Bind("style", "height:"+dom.Px(rowsViewport)),
				event.OnScroll(func(e gothic.Event) gothic.Msg { return RowsScrolled{Top: e.TargetScrollTop()} }),
			},
			html.Div(html.Attr{attr.Bind("style", "height:"+dom.Px(model.RowsWin.Top))}),
			html.For(model.Rows[model.RowsWin.Start:model.RowsWin.Start+model.RowsWin.Count], func(row RowData, i int) gothic.Component {
				return html.Keyed(row.Title,
					html.Div(
						html.Attr{attr.Class("row")},
						html.Strong(html.Attr{attr.Class("title")}, html.Text(row.Title)),
						html.Span(html.Attr{attr.Class("detail")}, html.Text(row.Detail)),
					),
				)
			}),
			html.Div(html.Attr{attr.Bind("style", "height:"+dom.Px(model.RowsWin.Bottom))}),
		),
		html.H2(nil, html.Static("Second list")),
		html.P(html.Attr{attr.Class("hint")}, html.Static("The same helper drives a second list with different row markup and height.")),
		html.Div(
			html.Attr{
				attr.Class("viewport other"),
				attr.Bind("style", "height:"+dom.Px(otherViewport)),
				event.OnScroll(func(e gothic.Event) gothic.Msg { return OtherScrolled{Top: e.TargetScrollTop()} }),
			},
			html.Div(html.Attr{attr.Bind("style", "height:"+dom.Px(model.OtherWin.Top))}),
			html.For(model.OtherRows[model.OtherWin.Start:model.OtherWin.Start+model.OtherWin.Count], func(row OtherRowData, i int) gothic.Component {
				return html.Keyed(row.Name,
					html.Div(
						html.Attr{attr.Class("other-row")},
						html.Strong(nil, html.Text(row.Name)),
						html.Span(nil, html.Text(row.Meta)),
					),
				)
			}),
			html.Div(html.Attr{attr.Bind("style", "height:"+dom.Px(model.OtherWin.Bottom))}),
		),
	)
}
