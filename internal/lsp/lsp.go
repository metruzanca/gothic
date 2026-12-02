// Package lsp serves the Gothic language over the Language Server Protocol.
package lsp

import (
	"context"
	"errors"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"

	"github.com/metruzanca/gothic/internal/compile"
	viewparser "github.com/metruzanca/gothic/parser"
)

const debounce = 150 * time.Millisecond

// Run serves LSP over in and out until the client exits or the context is
// canceled.
func Run(ctx context.Context, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	server := &Server{
		cancel: cancel,
		docs:   map[uri.URI]*document{},
		seq:    map[uri.URI]uint64{},
	}
	ctx, conn, _ := protocol.NewServer(ctx, server, jsonrpc2.NewStream(readWriteCloser{Reader: in, Writer: out}))
	server.ctx = ctx
	server.client, _ = protocol.ClientFromContext(ctx)

	<-conn.Done()
	return conn.Err()
}

type readWriteCloser struct {
	io.Reader
	io.Writer
}

func (readWriteCloser) Close() error { return nil }

type document struct {
	uri     uri.URI
	path    string
	version int32
	text    string
}

type Server struct {
	protocol.UnimplementedServer

	ctx    context.Context
	client protocol.Client
	cancel context.CancelFunc

	mu    sync.Mutex
	docs  map[uri.URI]*document
	seq   map[uri.URI]uint64
	timer map[uri.URI]*time.Timer
}

func (s *Server) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	openClose := true
	change := protocol.TextDocumentSyncKindFull
	save := true
	return &protocol.InitializeResult{
		Capabilities: protocol.ServerCapabilities{
			TextDocumentSync: &protocol.TextDocumentSyncOptions{
				OpenClose: &openClose,
				Change:    &change,
				Save:      protocol.Boolean(save),
			},
			DocumentSymbolProvider: protocol.Boolean(true),
			FoldingRangeProvider:   protocol.Boolean(true),
		},
		ServerInfo: protocol.ServerInfo{Name: "gothic"},
	}, nil
}

func (s *Server) Initialized(context.Context, *protocol.InitializedParams) error {
	return nil
}

func (s *Server) Shutdown(context.Context) error {
	return nil
}

func (s *Server) Exit(context.Context) error {
	if s.cancel != nil {
		s.cancel()
	}
	return nil
}

func (s *Server) DidOpen(ctx context.Context, params *protocol.DidOpenTextDocumentParams) error {
	item := params.TextDocument
	s.put(item.URI, item.Version, item.Text)
	s.diagnose(item.URI, 0)
	return nil
}

func (s *Server) DidChange(ctx context.Context, params *protocol.DidChangeTextDocumentParams) error {
	u := params.TextDocument.URI
	s.mu.Lock()
	doc := s.docs[u]
	if doc != nil {
		for _, change := range params.ContentChanges {
			if whole, ok := change.(*protocol.TextDocumentContentChangeWholeDocument); ok {
				doc.text = whole.Text
			}
		}
		doc.version = params.TextDocument.Version
	}
	s.mu.Unlock()
	if doc == nil {
		return nil
	}
	s.diagnose(u, debounce)
	return nil
}

func (s *Server) DidSave(ctx context.Context, params *protocol.DidSaveTextDocumentParams) error {
	u := params.TextDocument.URI
	if params.Text != nil {
		s.mu.Lock()
		if doc := s.docs[u]; doc != nil {
			doc.text = *params.Text
		}
		s.mu.Unlock()
	}
	s.diagnose(u, 0)
	return nil
}

func (s *Server) DidClose(ctx context.Context, params *protocol.DidCloseTextDocumentParams) error {
	u := params.TextDocument.URI
	s.mu.Lock()
	delete(s.docs, u)
	if timer := s.timer[u]; timer != nil {
		timer.Stop()
		delete(s.timer, u)
	}
	s.seq[u]++
	s.mu.Unlock()
	s.publish(u, 0, nil)
	return nil
}

func (s *Server) DocumentSymbol(ctx context.Context, params *protocol.DocumentSymbolParams) (protocol.DocumentSymbolResult, error) {
	s.mu.Lock()
	doc := s.docs[params.TextDocument.URI]
	s.mu.Unlock()
	if doc == nil {
		return protocol.DocumentSymbolSlice{}, nil
	}
	return protocol.DocumentSymbolSlice(symbols(doc.path, doc.text)), nil
}

func (s *Server) FoldingRanges(ctx context.Context, params *protocol.FoldingRangeParams) ([]protocol.FoldingRange, error) {
	s.mu.Lock()
	doc := s.docs[params.TextDocument.URI]
	s.mu.Unlock()
	if doc == nil {
		return nil, nil
	}
	return foldings(doc.path, doc.text), nil
}

func (s *Server) put(u uri.URI, version int32, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.docs[u] = &document{uri: u, path: u.FsPath(), version: version, text: text}
	s.seq[u]++
}

func (s *Server) diagnose(u uri.URI, delay time.Duration) {
	s.mu.Lock()
	if timer := s.timer[u]; timer != nil {
		timer.Stop()
		delete(s.timer, u)
	}
	s.seq[u]++
	seq := s.seq[u]
	doc := s.docs[u]
	if doc == nil {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	run := func() {
		s.mu.Lock()
		if s.seq[u] != seq {
			s.mu.Unlock()
			return
		}
		dir := filepath.Dir(doc.path)
		overlay := compile.Overlay{}
		for du, d := range s.docs {
			if filepath.Dir(d.path) == dir {
				overlay[d.path] = []byte(d.text)
			}
			_ = du
		}
		s.mu.Unlock()

		_, err := compile.CompileDir(dir, overlay)

		s.mu.Lock()
		if s.seq[u] != seq {
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()

		if err == nil {
			s.publishAll(dir, nil)
			return
		}
		s.publishAll(dir, diagnostics(err, u, doc.version))
	}

	if delay <= 0 {
		go run()
		return
	}
	s.mu.Lock()
	s.timer[u] = time.AfterFunc(delay, run)
	s.mu.Unlock()
}

func (s *Server) publishAll(dir string, diags map[uri.URI][]protocol.Diagnostic) {
	s.mu.Lock()
	type openDoc struct {
		u       uri.URI
		version int32
	}
	var docs []openDoc
	for u, doc := range s.docs {
		if filepath.Dir(doc.path) == dir {
			docs = append(docs, openDoc{u: u, version: doc.version})
		}
	}
	s.mu.Unlock()
	for _, doc := range docs {
		s.publish(doc.u, doc.version, diags[doc.u])
	}
	if diags != nil {
		for u, list := range diags {
			if s.isOpen(u) {
				continue
			}
			s.publish(u, 0, list)
		}
	}
}

func (s *Server) isOpen(u uri.URI) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.docs[u]
	return ok
}

func (s *Server) publish(u uri.URI, version int32, diags []protocol.Diagnostic) {
	if s.client == nil {
		return
	}
	params := &protocol.PublishDiagnosticsParams{
		URI:         u,
		Diagnostics: diags,
	}
	if version != 0 {
		params.Version = protocol.NewOptional(version)
	}
	_ = s.client.PublishDiagnostics(context.Background(), params)
}

func diagnostics(err error, trigger uri.URI, version int32) map[uri.URI][]protocol.Diagnostic {
	var pe *viewparser.Error
	if errors.As(err, &pe) {
		u := uri.File(pe.File)
		return map[uri.URI][]protocol.Diagnostic{
			u: {{
				Range:    pointRange(pe.Line, pe.Col),
				Severity: protocol.DiagnosticSeverityError,
				Source:   protocol.NewOptional("gothic"),
				Message:  protocol.String(diagnosticMessage(pe)),
			}},
		}
	}

	msg := err.Error()
	for _, line := range strings.Split(msg, "\n") {
		for _, prefix := range pathPrefixes(line) {
			u := uri.File(prefix)
			if u != trigger {
				continue
			}
			return map[uri.URI][]protocol.Diagnostic{
				u: {{
					Range:    pointRange(1, 1),
					Severity: protocol.DiagnosticSeverityError,
					Source:   protocol.NewOptional("gothic"),
					Message:  protocol.String(msg),
				}},
			}
		}
	}
	return map[uri.URI][]protocol.Diagnostic{
		trigger: {{
			Range:    pointRange(1, 1),
			Severity: protocol.DiagnosticSeverityError,
			Source:   protocol.NewOptional("gothic"),
			Message:  protocol.String(msg),
		}},
	}
}

func diagnosticMessage(pe *viewparser.Error) string {
	msg := pe.Message
	if pe.Hint != "" {
		msg += "\n\nhint: " + pe.Hint
	}
	return msg
}

func pathPrefixes(line string) []string {
	parts := strings.SplitN(line, ":", 4)
	if len(parts) < 2 || !strings.HasSuffix(parts[0], ".gth") {
		return nil
	}
	return []string{parts[0]}
}

func pointRange(line, col int) protocol.Range {
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	start := protocol.Position{Line: uint32(line - 1), Character: uint32(col - 1)}
	end := protocol.Position{Line: uint32(line - 1), Character: uint32(col)}
	return protocol.Range{Start: start, End: end}
}

func symbols(path, text string) []protocol.DocumentSymbol {
	appFile, err := viewparser.ParseApp(path, []byte(text))
	if err != nil {
		return nil
	}
	var out []protocol.DocumentSymbol
	lines := strings.Split(text, "\n")

	fset := token.NewFileSet()
	if file, err := goparser.ParseFile(fset, path, appFile.GoSource, goparser.ParseComments); err == nil {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				kind := protocol.SymbolKindFunction
				if decl.Recv != nil {
					kind = protocol.SymbolKindMethod
				}
				out = append(out, protocol.DocumentSymbol{
					Name:           decl.Name.Name,
					Kind:           kind,
					Range:          nodeRange(fset, decl, lines),
					SelectionRange: nodeRange(fset, decl.Name, lines),
				})
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						kind := protocol.SymbolKindClass
						var children []protocol.DocumentSymbol
						switch t := spec.Type.(type) {
						case *ast.StructType:
							kind = protocol.SymbolKindStruct
							children = fieldSymbols(fset, t.Fields, lines)
						case *ast.InterfaceType:
							kind = protocol.SymbolKindInterface
						}
						out = append(out, protocol.DocumentSymbol{
							Name:           spec.Name.Name,
							Kind:           kind,
							Range:          nodeRange(fset, spec, lines),
							SelectionRange: nodeRange(fset, spec.Name, lines),
							Children:       children,
						})
					case *ast.ValueSpec:
						kind := protocol.SymbolKindVariable
						if decl.Tok == token.CONST {
							kind = protocol.SymbolKindConstant
						}
						for _, name := range spec.Names {
							out = append(out, protocol.DocumentSymbol{
								Name:           name.Name,
								Kind:           kind,
								Range:          nodeRange(fset, spec, lines),
								SelectionRange: nodeRange(fset, name, lines),
							})
						}
					}
				}
			}
		}
	}

	for _, template := range appFile.View.Templates {
		detail := "view " + template.Name
		if strings.TrimSpace(template.Params) != "" {
			detail += "(" + strings.TrimSpace(template.Params) + ")"
		}
		start := protocol.Position{Line: uint32(max(template.Line-1, 0)), Character: uint32(max(template.Col-1, 0))}
		selection := start
		if template.Line-1 < len(lines) && template.Col-1 < len(lines[template.Line-1]) {
			if offset := strings.Index(lines[template.Line-1][template.Col-1:], template.Name); offset >= 0 {
				selection.Character += uint32(utf16Length(lines[template.Line-1][template.Col-1 : template.Col-1+offset]))
			}
		}
		selectionEnd := selection
		selectionEnd.Character += uint32(utf16Length(template.Name))
		endLine := braceEndLine(text, template.Line)
		end := protocol.Position{Line: uint32(max(endLine-1, 0)), Character: uint32(utf16Length(lines[max(endLine-1, 0)]))}
		out = append(out, protocol.DocumentSymbol{
			Name:           template.Name,
			Detail:         &detail,
			Kind:           protocol.SymbolKindFunction,
			Range:          protocol.Range{Start: start, End: end},
			SelectionRange: protocol.Range{Start: selection, End: selectionEnd},
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Range.Start.Line != out[j].Range.Start.Line {
			return out[i].Range.Start.Line < out[j].Range.Start.Line
		}
		return out[i].Range.Start.Character < out[j].Range.Start.Character
	})
	return out
}

func fieldSymbols(fset *token.FileSet, fields *ast.FieldList, lines []string) []protocol.DocumentSymbol {
	if fields == nil {
		return nil
	}
	var out []protocol.DocumentSymbol
	for _, field := range fields.List {
		kind := protocol.SymbolKindField
		for _, name := range field.Names {
			out = append(out, protocol.DocumentSymbol{
				Name:           name.Name,
				Kind:           kind,
				Range:          nodeRange(fset, field, lines),
				SelectionRange: nodeRange(fset, name, lines),
			})
		}
	}
	return out
}

func nodeRange(fset *token.FileSet, node ast.Node, lines []string) protocol.Range {
	start := fset.Position(node.Pos())
	end := fset.Position(node.End())
	return protocol.Range{
		Start: protocol.Position{Line: uint32(max(start.Line-1, 0)), Character: utf16Column(lines, start.Line, start.Column)},
		End:   protocol.Position{Line: uint32(max(end.Line-1, 0)), Character: utf16Column(lines, end.Line, end.Column)},
	}
}

func utf16Column(lines []string, line, byteColumn int) uint32 {
	if line < 1 || line > len(lines) {
		return uint32(max(byteColumn-1, 0))
	}
	text := lines[line-1]
	if byteColumn-1 > len(text) {
		byteColumn = len(text) + 1
	}
	return uint32(utf16Length(text[:max(byteColumn-1, 0)]))
}

func utf16Length(text string) int {
	return len(utf16.Encode([]rune(text)))
}

func foldings(path, text string) []protocol.FoldingRange {
	appFile, err := viewparser.ParseApp(path, []byte(text))
	if err != nil {
		return nil
	}
	var out []protocol.FoldingRange
	for _, template := range appFile.View.Templates {
		end := braceEndLine(text, template.Line)
		if end > template.Line {
			out = append(out, protocol.FoldingRange{
				StartLine: uint32(template.Line - 1),
				EndLine:   uint32(end - 1),
				Kind:      "region",
			})
		}
	}

	fset := token.NewFileSet()
	if file, err := goparser.ParseFile(fset, path, appFile.GoSource, 0); err == nil {
		for _, decl := range file.Decls {
			start := fset.Position(decl.Pos()).Line
			end := fset.Position(decl.End()).Line
			if end > start {
				out = append(out, protocol.FoldingRange{
					StartLine: uint32(start - 1),
					EndLine:   uint32(end - 1),
					Kind:      "region",
				})
			}
		}
	}
	return out
}

// braceEndLine returns the 1-based line of the brace that closes the block
// opened at or after startLine. It returns startLine when no block is found.
func braceEndLine(text string, startLine int) int {
	offset := offsetAtLine(text, startLine)
	inBlockComment := false
	depth := 0
	seenOpen := false
	line := startLine
	for i := offset; i < len(text); i++ {
		c := text[i]
		if c == '\n' {
			line++
			continue
		}
		if inBlockComment {
			if c == '*' && i+1 < len(text) && text[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(text) {
			if text[i+1] == '/' {
				for i < len(text) && text[i] != '\n' {
					i++
				}
				line++
				continue
			}
			if text[i+1] == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		switch c {
		case '"', '\'':
			for i++; i < len(text); i++ {
				if text[i] == '\\' {
					i++
					continue
				}
				if text[i] == c {
					break
				}
			}
		case '`':
			for i++; i < len(text) && text[i] != '`'; i++ {
				if text[i] == '\n' {
					line++
				}
			}
		case '{':
			seenOpen = true
			depth++
		case '}':
			if seenOpen {
				depth--
				if depth == 0 {
					return line
				}
			}
		}
	}
	return startLine
}

func offsetAtLine(text string, line int) int {
	if line <= 1 {
		return 0
	}
	cur := 1
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			cur++
			if cur == line {
				return i + 1
			}
		}
	}
	return len(text)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
