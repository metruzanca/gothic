package lsp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"

	"github.com/metruzanca/gothic/internal/compile"
)

const appSource = `package main

type Message struct {
	Text string
}

type Model struct {
	Draft    string
	Messages []Message
}

type DraftChanged struct{ Text string }

func (m Model) Init() Cmd { return nil }

func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }

view Entry(props Message) {
	<li>{ props.Text }</li>
}

view App(model Model) {
	<div>
		<input value={ model.Draft } oninput={ DraftChanged{Text: event.target.value} } />
		<ul>
			for _, message := range model.Messages {
				<Entry key={ message.Text } Message={ message } />
			}
		</ul>
	</div>
}
`

func TestSymbols(t *testing.T) {
	got := symbols("app.gth", appSource)
	var names []string
	for _, symbol := range got {
		names = append(names, symbol.Name)
	}
	for _, want := range []string{"Message", "Model", "DraftChanged", "Init", "Update", "Entry", "App"} {
		if !contains(names, want) {
			t.Errorf("symbols missing %q: %v", want, names)
		}
	}
}

func TestFoldings(t *testing.T) {
	got := foldings("app.gth", appSource)
	if len(got) == 0 {
		t.Fatal("expected folding ranges")
	}
	for _, folding := range got {
		if folding.EndLine <= folding.StartLine {
			t.Errorf("invalid folding range: %+v", folding)
		}
	}
}

func TestDiagnosticsUseParserPosition(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.gth")
	src := `package main

type Model struct{}

func (m Model) Init() Cmd { return nil }
func (m Model) Update(msg Msg) (Model, Cmd) { return m, nil }

view App(model Model) {
	<div>
		if model.Show {
			<p>hi</p>
	</div>
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := compile.CompileDir(dir, nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	got := diagnostics(err, uri.File(path), 1)
	list := got[uri.File(path)]
	if len(list) != 1 {
		t.Fatalf("diagnostics = %v", got)
	}
	if list[0].Range.Start.Line == 0 {
		t.Fatalf("diagnostic should use the parser line: %+v", list[0].Range)
	}
	msg := string(list[0].Message.(protocol.String))
	if !strings.Contains(msg, "missing a closing") {
		t.Fatalf("unexpected diagnostic message: %q", msg)
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
