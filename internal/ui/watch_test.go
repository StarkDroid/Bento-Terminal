package ui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRefreshTreeKeepsSelection(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := readyEmpty(dir)
	rows := m.tree.Rows()
	for i, r := range rows {
		if r.Name == "a.txt" {
			m.fileCursor = i
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = m.refreshTree()
	rows = m.tree.Rows()
	if m.fileCursor < 0 || m.fileCursor >= len(rows) || rows[m.fileCursor].Name != "a.txt" {
		t.Fatalf("cursor moved off a.txt: cursor=%d rows=%+v", m.fileCursor, rows)
	}
	found := false
	for _, r := range rows {
		if r.Name == "b.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the new file should appear: %+v", rows)
	}
}

func TestTreeWatcherSignalsChanges(t *testing.T) {
	dir := t.TempDir()
	msg := execCmd(t, startWatchCmd([]string{dir}))
	ready, ok := msg.(treeWatchReadyMsg)
	if !ok || ready.err != nil || ready.tw == nil {
		t.Fatalf("watcher did not start: %#v", msg)
	}
	defer ready.tw.close()

	if err := os.WriteFile(filepath.Join(dir, "created.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed := execCmd(t, waitWatchCmd(ready.tw.events))
	if _, ok := changed.(treeChangedMsg); !ok {
		t.Fatalf("expected a change signal, got %#v", changed)
	}
}
