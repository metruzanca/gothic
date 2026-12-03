package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiffSnapshots(t *testing.T) {
	before := map[string]fileStamp{
		"a.gth": {mod: 1, size: 10},
		"b.go":  {mod: 2, size: 20},
		"c.gth": {mod: 3, size: 30},
	}
	after := map[string]fileStamp{
		"a.gth": {mod: 1, size: 10},
		"b.go":  {mod: 9, size: 20},
		"d.go":  {mod: 4, size: 40},
	}
	got := diffSnapshots(before, after)
	want := map[string]bool{"b.go": true, "c.gth": true, "d.go": true}
	if len(got) != len(want) {
		t.Fatalf("changed = %v, want %v", got, want)
	}
	for _, path := range got {
		if !want[path] {
			t.Fatalf("unexpected change %q", path)
		}
	}
}

func TestSkipRules(t *testing.T) {
	skipDirs := []string{".git", ".gothic", "node_modules", "vendor"}
	for _, name := range skipDirs {
		if !skipDir(name) {
			t.Fatalf("skipDir(%q) = false", name)
		}
	}
	if skipDir("examples") {
		t.Fatal("skipDir(examples) = true")
	}

	skipFiles := []string{"app_gothic.go", "app_gothic.js", "app_test.go", "todo.db", "todo.db-wal", "app.log", "x.tmp"}
	for _, name := range skipFiles {
		if !skipFile(name) {
			t.Fatalf("skipFile(%q) = false", name)
		}
	}
	if skipFile("app.gth") || skipFile("main.go") {
		t.Fatal("source files must not be skipped")
	}
}

func TestDisplayAddr(t *testing.T) {
	cases := map[string]string{
		":8080":          "localhost:8080",
		"0.0.0.0:8080":   "localhost:8080",
		"[::]:8080":      "localhost:8080",
		"127.0.0.1:81":   "127.0.0.1:81",
		"[::1]:8080":     "[::1]:8080",
		"not-an-address": "not-an-address",
	}
	for in, want := range cases {
		if got := displayAddr(in); got != want {
			t.Fatalf("displayAddr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestScanSkipsGeneratedAndDatabases(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("app.gth")
	write("main.go")
	write("app_gothic.js")
	write("app_gothic.go")
	write("todo.db")
	write("main_test.go")

	d := &dev{root: dir, cfg: devConfig{root: dir}}
	snap, err := d.scan()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"app.gth", "main.go"} {
		if _, ok := snap[filepath.Join(dir, name)]; !ok {
			t.Fatalf("snapshot missing %s", name)
		}
	}
	for _, name := range []string{"app_gothic.js", "app_gothic.go", "todo.db", "main_test.go"} {
		if _, ok := snap[filepath.Join(dir, name)]; ok {
			t.Fatalf("snapshot includes %s", name)
		}
	}
}

func TestNoteChangesNeedsGenerate(t *testing.T) {
	d := &dev{}
	d.noteChanges([]string{"main.go"})
	if d.needGenerate {
		t.Fatal("Go-only change should not require generation")
	}
	d.noteChanges([]string{"app.gth"})
	if !d.needGenerate {
		t.Fatal("gth change should require generation")
	}

	d = &dev{}
	d.noteChanges([]string{"ui/gothic.json"})
	if !d.needGenerate {
		t.Fatal("library config change should require generation")
	}
}

func TestNewBuildIDUnique(t *testing.T) {
	first := newBuildID()
	time.Sleep(time.Microsecond)
	second := newBuildID()
	if first == "" || second == "" || first == second {
		t.Fatalf("build ids = %q, %q", first, second)
	}
}
