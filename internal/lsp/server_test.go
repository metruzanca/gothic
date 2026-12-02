package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestServerPublishesDiagnostics(t *testing.T) {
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

	serverIn, clientOut := io.Pipe()
	clientIn, serverOut := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, serverIn, serverOut)
	}()
	reader := bufio.NewReader(clientIn)
	messages := make(chan map[string]any)
	go func() {
		for {
			message, err := readMessage(reader)
			if err != nil {
				close(messages)
				return
			}
			messages <- message
		}
	}()

	send(t, clientOut, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"processId":    nil,
			"rootUri":      nil,
			"capabilities": map[string]any{},
		},
	})
	init := waitFor(t, messages, func(message map[string]any) bool {
		return message["id"] == float64(1)
	})
	result, ok := init["result"].(map[string]any)
	if !ok {
		t.Fatalf("initialize result = %v", init)
	}
	caps := result["capabilities"].(map[string]any)
	if caps["documentSymbolProvider"] != true {
		t.Fatalf("missing documentSymbolProvider: %v", caps)
	}

	send(t, clientOut, map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}})
	send(t, clientOut, map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":        "file://" + path,
				"languageId": "gothic",
				"version":    1,
				"text":       src,
			},
		},
	})

	diagnostics := waitFor(t, messages, func(message map[string]any) bool {
		return message["method"] == "textDocument/publishDiagnostics"
	})
	params := diagnostics["params"].(map[string]any)
	list := params["diagnostics"].([]any)
	if len(list) == 0 {
		t.Fatal("expected diagnostics")
	}
	first := list[0].(map[string]any)
	if first["severity"].(float64) != 1 {
		t.Fatalf("severity = %v", first["severity"])
	}

	send(t, clientOut, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "shutdown", "params": nil})
	waitFor(t, messages, func(message map[string]any) bool {
		return message["id"] == float64(2)
	})
	send(t, clientOut, map[string]any{"jsonrpc": "2.0", "method": "exit", "params": nil})
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
}

func waitFor(t *testing.T, messages <-chan map[string]any, match func(map[string]any) bool) map[string]any {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case message, ok := <-messages:
			if !ok {
				t.Fatal("server closed the connection")
			}
			if match(message) {
				return message
			}
		case <-deadline:
			t.Fatal("timed out waiting for a message")
		}
	}
}

func send(t *testing.T, w io.Writer, message any) {
	t.Helper()
	data, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
}

func readMessage(r *bufio.Reader) (map[string]any, error) {
	length := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = line[:len(line)-2]
		if line == "" {
			break
		}
		const prefix = "Content-Length: "
		if len(line) > len(prefix) && line[:len(prefix)] == prefix {
			length, err = strconv.Atoi(line[len(prefix):])
			if err != nil {
				return nil, err
			}
		}
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, err
	}
	var message map[string]any
	if err := json.Unmarshal(data, &message); err != nil {
		return nil, err
	}
	return message, nil
}
