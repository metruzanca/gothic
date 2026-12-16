package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/site/markdown"
)

type Model struct {
	Path        string
	DocTitle    string
	Description string
	Wordmark    string
	Doc         markdown.Document
	Nav         []NavGroup
	HomeActive  bool
	TOC         []TOCItem
	HasPrev     bool
	PrevLabel   string
	PrevHref    string
	HasNext     bool
	NextLabel   string
	NextHref    string
	HasEdit     bool
	EditURL     string
	HasDemo     bool
	DemoAfter   int
	Version     string
	VersionURL  string
	RepoURL     string
	NotFound    bool
}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	return m, nil
}

type MarkdownProps struct {
	Blocks    []markdown.Block
	HasDemo   bool
	DemoAfter int
}

type SpansProps struct {
	Spans []markdown.Span
}

func Markdown(props MarkdownProps) gothic.Component {
	return html.Article(
		html.Attrs{html.Class("markdown")},
		html.For(props.Blocks, func(block markdown.Block, i int) gothic.Component {
			return html.Keyed(i,
				html.Div(
					html.Attrs{html.Class("block")},
					html.If(block.Kind == "heading",
						html.If(block.Level == 1,
							html.H1(html.Attrs{html.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
							html.If(block.Level == 2,
								html.H2(html.Attrs{html.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
								html.If(block.Level == 3,
									html.H3(html.Attrs{html.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
									html.H4(html.Attrs{html.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
								),
							),
						),
						html.If(block.Kind == "paragraph",
							html.P(nil, Spans(SpansProps{Spans: block.Spans})),
							html.If(block.Kind == "code",
								html.Div(
									html.Attrs{html.Class("code")},
									html.Div(
										html.Attrs{html.Class("code-head")},
										html.Span(html.Attrs{html.Class("code-lang")}, html.Text(block.Lang)),
										html.Button(html.Attrs{
											html.Attr("type", "button"),
											html.Class("copy"),
											html.Attr("data-copy", ""),
											html.Attr("aria-label", "Copy code"),
										}, html.Static("Copy")),
									),
									html.Pre(nil, html.Code(html.Attrs{
										html.Class("chroma"),
										html.Bind("data-code", i),
									})),
								),
								html.If(block.Kind == "list",
									html.If(block.Ordered,
										html.Ol(nil, html.For(block.Items, func(item markdown.Item, j int) gothic.Component {
											return html.Keyed(j, html.Li(nil, Spans(SpansProps{Spans: item.Spans})))
										})),
										html.Ul(nil, html.For(block.Items, func(item markdown.Item, j int) gothic.Component {
											return html.Keyed(j, html.Li(nil, Spans(SpansProps{Spans: item.Spans})))
										})),
									),
									html.If(block.Kind == "table",
										html.Div(
											html.Attrs{html.Class("table-wrap")},
											html.Table(
												nil,
												html.Thead(
													nil,
													html.Tr(nil, html.For(block.Header, func(cell []markdown.Span, j int) gothic.Component {
														return html.Keyed(j, html.Th(nil, Spans(SpansProps{Spans: cell})))
													})),
												),
												html.Tbody(nil, html.For(block.Rows, func(row [][]markdown.Span, j int) gothic.Component {
													return html.Keyed(j, html.Tr(nil, html.For(row, func(cell []markdown.Span, k int) gothic.Component {
														return html.Keyed(k, html.Td(nil, Spans(SpansProps{Spans: cell})))
													})))
												})),
											),
										),
										html.If(block.Kind == "quote",
											html.Blockquote(nil, Spans(SpansProps{Spans: block.Spans})),
											html.If(block.Kind == "rule",
												html.Hr(nil),
												html.If(block.Kind == "image",
													html.P(
														html.Attrs{html.Class("hero")},
														html.Img(html.Attrs{
															html.Bind("src", block.Src),
															html.Bind("alt", block.Alt),
															html.Attr("loading", "lazy"),
														}),
													),
												),
											),
										),
									),
								),
							),
						),
					),
					html.If(props.HasDemo && i == props.DemoAfter,
						html.Div(
							html.Attrs{html.Class("demo")},
							html.Div(
								html.Attrs{html.Class("demo-head")},
								html.Span(nil, html.Static("Live preview")),
								html.A(
									html.Attrs{
										html.Class("demo-open"),
										html.Attr("href", "/taste"),
										html.Attr("target", "_blank"),
										html.Attr("rel", "noopener"),
									},
									html.Static("Open full page"),
								),
							),
							html.Tag("iframe", html.Attrs{
								html.Class("demo-frame"),
								html.Attr("src", "/taste"),
								html.Attr("title", "Live preview of the A taste app"),
								html.Attr("loading", "lazy"),
							}),
						),
					),
				),
			)
		}),
	)
}

func Spans(props SpansProps) gothic.Component {
	return html.Span(
		html.Attrs{html.Class("spans")},
		html.For(props.Spans, func(span markdown.Span, i int) gothic.Component {
			return html.Keyed(i,
				html.Span(
					html.Attrs{html.Class("s")},
					html.If(span.Image,
						html.Img(html.Attrs{
							html.Bind("src", span.Href),
							html.Bind("alt", span.Alt),
							html.Attr("loading", "lazy"),
						}),
						html.If(span.Strong,
							html.Strong(nil,
								html.If(span.Code,
									html.Code(nil, html.Text(span.Text)),
									html.If(len(span.Href) > 0,
										html.A(html.Attrs{html.Bind("href", span.Href)}, html.Text(span.Text)),
										html.Text(span.Text),
									),
								),
							),
							html.If(span.Code,
								html.If(span.Href != "",
									html.A(html.Attrs{html.Bind("href", span.Href)}, html.Code(nil, html.Text(span.Text))),
									html.Code(nil, html.Text(span.Text)),
								),
								html.If(len(span.Href) > 0,
									html.A(html.Attrs{html.Bind("href", span.Href)}, html.Text(span.Text)),
									html.If(span.Em,
										html.Em(nil, html.Text(span.Text)),
										html.Text(span.Text),
									),
								),
							),
						),
					),
				),
			)
		}),
	)
}

func (model Model) View() gothic.Component {
	return html.Div(
		html.Attrs{html.Class("shell")},
		html.A(html.Attrs{html.Class("skip"), html.Attr("href", "#content")}, html.Static("Skip to content")),
		html.Header(
			html.Attrs{html.Class("topbar")},
			html.Button(
				html.Attrs{
					html.Attr("type", "button"),
					html.Class("nav-toggle"),
					html.Attr("data-nav-toggle", ""),
					html.Attr("aria-label", "Toggle navigation"),
					html.Attr("aria-controls", "sidebar"),
					html.Attr("aria-expanded", "false"),
				},
				html.Span(html.Attrs{html.Attr("data-icon", "menu")}),
			),
			html.A(
				html.Attrs{html.Class("brand"), html.Attr("href", "/")},
				html.Img(html.Attrs{html.Class("brand-wordmark"), html.Bind("src", model.Wordmark), html.Attr("alt", "Gothic")}),
				html.Span(html.Attrs{html.Class("brand-suffix")}, html.Static("docs")),
			),
			html.Nav(
				html.Attrs{html.Class("topbar-links")},
				html.A(html.Attrs{html.Bind("href", model.RepoURL)}, html.Static("GitHub")),
				html.Button(html.Attrs{
					html.Attr("type", "button"),
					html.Class("theme"),
					html.Attr("data-theme-toggle", ""),
					html.Attr("aria-label", "Toggle color theme"),
				}, html.Static("Theme")),
			),
		),
		html.Div(
			html.Attrs{html.Class("columns")},
			html.Aside(
				html.Attrs{html.Class("sidebar"), html.Attr("id", "sidebar")},
				html.Nav(
					html.Attrs{html.Class("nav"), html.Attr("aria-label", "Documentation")},
					html.Ul(
						html.Attrs{html.Class("nav-home")},
						html.Li(nil, html.A(html.Attrs{
							html.Class("nav-link"),
							html.ClassIf(model.HomeActive, "active"),
							html.Attr("href", "/"),
						}, html.Static("Home"))),
					),
					html.For(model.Nav, func(group NavGroup, gi int) gothic.Component {
						return html.Keyed(group.Title,
							html.Div(
								html.Attrs{html.Class("nav-group")},
								html.P(html.Attrs{html.Class("nav-title")}, html.Text(group.Title)),
								html.Ul(nil, html.For(group.Items, func(item NavItem, ii int) gothic.Component {
									return html.Keyed(item.Href,
										html.Li(nil, html.A(html.Attrs{
											html.Class("nav-link"),
											html.ClassIf(item.Active, "active"),
											html.Bind("href", item.Href),
										}, html.Text(item.Label))),
									)
								})),
							),
						)
					}),
				),
				html.P(
					html.Attrs{html.Class("sidebar-foot")},
					html.Static("Docs for"), html.Static(" "),
					html.A(html.Attrs{html.Bind("href", model.VersionURL)}, html.Text(model.Version)),
				),
			),
			html.Main(
				html.Attrs{html.Class("main"), html.Attr("id", "content")},
				html.Div(
					html.Attrs{html.Class("page")},
					Markdown(MarkdownProps{
						Blocks:    model.Doc.Blocks,
						HasDemo:   model.HasDemo,
						DemoAfter: model.DemoAfter,
					}),
					html.If(model.HasPrev || model.HasNext,
						html.Nav(
							html.Attrs{html.Class("pager"), html.Attr("aria-label", "Pagination")},
							html.If(model.HasPrev,
								html.A(
									html.Attrs{html.Class("pager-link pager-prev"), html.Bind("href", model.PrevHref)},
									html.Span(html.Attrs{html.Class("pager-label")}, html.Static("Previous")),
									html.Strong(nil, html.Text(model.PrevLabel)),
								),
							),
							html.If(model.HasNext,
								html.A(
									html.Attrs{html.Class("pager-link pager-next"), html.Bind("href", model.NextHref)},
									html.Span(html.Attrs{html.Class("pager-label")}, html.Static("Next")),
									html.Strong(nil, html.Text(model.NextLabel)),
								),
							),
						),
					),
					html.Footer(
						html.Attrs{html.Class("page-foot")},
						html.If(model.HasEdit,
							html.A(html.Attrs{html.Bind("href", model.EditURL)}, html.Static("Edit this page on GitHub")),
						),
						html.Span(nil, html.Static("Gothic"), html.Static(" "), html.Text(model.Version)),
					),
				),
				html.If(len(model.TOC) > 0,
					html.Aside(
						html.Attrs{html.Class("toc")},
						html.P(html.Attrs{html.Class("toc-title")}, html.Static("On this page")),
						html.Ul(nil, html.For(model.TOC, func(item TOCItem, i int) gothic.Component {
							return html.Keyed(i,
								html.Li(
									html.Attrs{html.Class("toc-item"), html.ClassIf(item.Level >= 3, "toc-sub")},
									html.A(html.Attrs{html.Bind("href", item.Href)}, html.Text(item.Text)),
								),
							)
						})),
					),
				),
			),
		),
	)
}
