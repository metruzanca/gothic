package main

import (
	"github.com/metruzanca/gothic"
	"github.com/metruzanca/gothic/html"
	"github.com/metruzanca/gothic/html/attr"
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
		html.Attr{attr.Class("markdown")},
		html.For(props.Blocks, func(block markdown.Block, i int) gothic.Component {
			return html.Keyed(i,
				html.Div(
					html.Attr{attr.Class("block")},
					html.If(block.Kind == "heading",
						html.If(block.Level == 1,
							html.H1(html.Attr{attr.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
							html.If(block.Level == 2,
								html.H2(html.Attr{attr.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
								html.If(block.Level == 3,
									html.H3(html.Attr{attr.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
									html.H4(html.Attr{attr.Bind("id", block.ID)}, Spans(SpansProps{Spans: block.Spans})),
								),
							),
						),
						html.If(block.Kind == "paragraph",
							html.P(nil, Spans(SpansProps{Spans: block.Spans})),
							html.If(block.Kind == "code",
								html.Div(
									html.Attr{attr.Class("code")},
									html.Div(
										html.Attr{attr.Class("code-head")},
										html.Span(html.Attr{attr.Class("code-lang")}, html.Text(block.Lang)),
										html.Button(html.Attr{
											attr.Attr("type", "button"),
											attr.Class("copy"),
											attr.Attr("data-copy", ""),
											attr.Attr("aria-label", "Copy code"),
										}, html.Static("Copy")),
									),
									html.Pre(nil, html.Code(html.Attr{
										attr.Class("chroma"),
										attr.Bind("data-code", i),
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
											html.Attr{attr.Class("table-wrap")},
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
														html.Attr{attr.Class("hero")},
														html.Img(html.Attr{
															attr.Bind("src", block.Src),
															attr.Bind("alt", block.Alt),
															attr.Attr("loading", "lazy"),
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
							html.Attr{attr.Class("demo")},
							html.Div(
								html.Attr{attr.Class("demo-head")},
								html.Span(nil, html.Static("Live preview")),
								html.A(
									html.Attr{
										attr.Class("demo-open"),
										attr.Attr("href", "/taste"),
										attr.Attr("target", "_blank"),
										attr.Attr("rel", "noopener"),
									},
									html.Static("Open full page"),
								),
							),
							html.Tag("iframe", html.Attr{
								attr.Class("demo-frame"),
								attr.Attr("src", "/taste"),
								attr.Attr("title", "Live preview of the A taste app"),
								attr.Attr("loading", "lazy"),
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
		html.Attr{attr.Class("spans")},
		html.For(props.Spans, func(span markdown.Span, i int) gothic.Component {
			return html.Keyed(i,
				html.Span(
					html.Attr{attr.Class("s")},
					html.If(span.Image,
						html.Img(html.Attr{
							attr.Bind("src", span.Href),
							attr.Bind("alt", span.Alt),
							attr.Attr("loading", "lazy"),
						}),
						html.If(span.Strong,
							html.Strong(nil,
								html.If(span.Code,
									html.Code(nil, html.Text(span.Text)),
									html.If(len(span.Href) > 0,
										html.A(html.Attr{attr.Bind("href", span.Href)}, html.Text(span.Text)),
										html.Text(span.Text),
									),
								),
							),
							html.If(span.Code,
								html.If(span.Href != "",
									html.A(html.Attr{attr.Bind("href", span.Href)}, html.Code(nil, html.Text(span.Text))),
									html.Code(nil, html.Text(span.Text)),
								),
								html.If(len(span.Href) > 0,
									html.A(html.Attr{attr.Bind("href", span.Href)}, html.Text(span.Text)),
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
		html.Attr{attr.Class("shell")},
		html.A(html.Attr{attr.Class("skip"), attr.Attr("href", "#content")}, html.Static("Skip to content")),
		html.Header(
			html.Attr{attr.Class("topbar")},
			html.Button(
				html.Attr{
					attr.Attr("type", "button"),
					attr.Class("nav-toggle"),
					attr.Attr("data-nav-toggle", ""),
					attr.Attr("aria-label", "Toggle navigation"),
					attr.Attr("aria-controls", "sidebar"),
					attr.Attr("aria-expanded", "false"),
				},
				html.Span(html.Attr{attr.Attr("data-icon", "menu")}),
			),
			html.A(
				html.Attr{attr.Class("brand"), attr.Attr("href", "/")},
				html.Img(html.Attr{attr.Class("brand-wordmark"), attr.Bind("src", model.Wordmark), attr.Attr("alt", "Gothic")}),
				html.Span(html.Attr{attr.Class("brand-suffix")}, html.Static("docs")),
			),
			html.Nav(
				html.Attr{attr.Class("topbar-links")},
				html.A(html.Attr{attr.Bind("href", model.RepoURL)}, html.Static("GitHub")),
				html.Button(html.Attr{
					attr.Attr("type", "button"),
					attr.Class("theme"),
					attr.Attr("data-theme-toggle", ""),
					attr.Attr("aria-label", "Toggle color theme"),
				}, html.Static("Theme")),
			),
		),
		html.Div(
			html.Attr{attr.Class("columns")},
			html.Aside(
				html.Attr{attr.Class("sidebar"), attr.Attr("id", "sidebar")},
				html.Nav(
					html.Attr{attr.Class("nav"), attr.Attr("aria-label", "Documentation")},
					html.Ul(
						html.Attr{attr.Class("nav-home")},
						html.Li(nil, html.A(html.Attr{
							attr.Class("nav-link"),
							attr.ClassIf(model.HomeActive, "active"),
							attr.Attr("href", "/"),
						}, html.Static("Home"))),
					),
					html.For(model.Nav, func(group NavGroup, gi int) gothic.Component {
						return html.Keyed(group.Title,
							html.Div(
								html.Attr{attr.Class("nav-group")},
								html.P(html.Attr{attr.Class("nav-title")}, html.Text(group.Title)),
								html.Ul(nil, html.For(group.Items, func(item NavItem, ii int) gothic.Component {
									return html.Keyed(item.Href,
										html.Li(nil, html.A(html.Attr{
											attr.Class("nav-link"),
											attr.ClassIf(item.Active, "active"),
											attr.Bind("href", item.Href),
										}, html.Text(item.Label))),
									)
								})),
							),
						)
					}),
				),
				html.P(
					html.Attr{attr.Class("sidebar-foot")},
					html.Static("Docs for"), html.Static(" "),
					html.A(html.Attr{attr.Bind("href", model.VersionURL)}, html.Text(model.Version)),
				),
			),
			html.Main(
				html.Attr{attr.Class("main"), attr.Attr("id", "content")},
				html.Div(
					html.Attr{attr.Class("page")},
					Markdown(MarkdownProps{
						Blocks:    model.Doc.Blocks,
						HasDemo:   model.HasDemo,
						DemoAfter: model.DemoAfter,
					}),
					html.If(model.HasPrev || model.HasNext,
						html.Nav(
							html.Attr{attr.Class("pager"), attr.Attr("aria-label", "Pagination")},
							html.If(model.HasPrev,
								html.A(
									html.Attr{attr.Class("pager-link pager-prev"), attr.Bind("href", model.PrevHref)},
									html.Span(html.Attr{attr.Class("pager-label")}, html.Static("Previous")),
									html.Strong(nil, html.Text(model.PrevLabel)),
								),
							),
							html.If(model.HasNext,
								html.A(
									html.Attr{attr.Class("pager-link pager-next"), attr.Bind("href", model.NextHref)},
									html.Span(html.Attr{attr.Class("pager-label")}, html.Static("Next")),
									html.Strong(nil, html.Text(model.NextLabel)),
								),
							),
						),
					),
					html.Footer(
						html.Attr{attr.Class("page-foot")},
						html.If(model.HasEdit,
							html.A(html.Attr{attr.Bind("href", model.EditURL)}, html.Static("Edit this page on GitHub")),
						),
						html.Span(nil, html.Static("Gothic"), html.Static(" "), html.Text(model.Version)),
					),
				),
				html.If(len(model.TOC) > 0,
					html.Aside(
						html.Attr{attr.Class("toc")},
						html.P(html.Attr{attr.Class("toc-title")}, html.Static("On this page")),
						html.Ul(nil, html.For(model.TOC, func(item TOCItem, i int) gothic.Component {
							return html.Keyed(i,
								html.Li(
									html.Attr{attr.Class("toc-item"), attr.ClassIf(item.Level >= 3, "toc-sub")},
									html.A(html.Attr{attr.Bind("href", item.Href)}, html.Text(item.Text)),
								),
							)
						})),
					),
				),
			),
		),
	)
}
