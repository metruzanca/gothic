package app

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
	"github.com/metruzanca/gothic/html/event"
)

func TodoItem(props TodoItemProps) gothic.Component {
	return html.Li(
		html.Attr{
			attr.ClassIf(props.Todo.Completed, "completed"),
			attr.ClassIf(props.Editing, "editing"),
			attr.ClassIf((props.Filter == "active" && props.Todo.Completed) || (props.Filter == "completed" && !props.Todo.Completed), "hidden"),
		},
		html.If(props.Editing,
			html.Input(html.Attr{
				attr.Class("edit"),
				attr.Value(props.EditText),
				attr.Focus(props.Editing),
				event.OnInput(func(e gothic.Event) gothic.Msg {
					return EditChanged{Text: e.TargetValue()}
				}),
				event.OnBlur(SaveEdit{ID: props.Todo.ID}),
				event.OnEnter(SaveEdit{ID: props.Todo.ID}),
				event.OnEscape(CancelEdit{ID: props.Todo.ID}),
			}),
			html.Div(
				html.Attr{attr.Class("view")},
				html.Input(html.Attr{
					attr.Class("toggle"),
					attr.Attr("type", "checkbox"),
					attr.Checked(props.Todo.Completed),
					event.OnChange(func(e gothic.Event) gothic.Msg {
						return ToggleClicked{ID: props.Todo.ID}
					}),
				}),
				html.Label(
					html.Attr{event.OnDblClick(StartEdit{ID: props.Todo.ID, Text: props.Todo.Title})},
					html.Text(props.Todo.Title),
				),
				html.Button(
					html.Attr{
						attr.Class("destroy"),
						event.OnClick(DeleteClicked{ID: props.Todo.ID}),
					},
				),
			),
		),
	)
}
