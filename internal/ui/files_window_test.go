package ui

import (
	"strings"
	"testing"

	"github.com/StarkDroid/Bento-Terminal/internal/files"
)

func TestFileWindowCentersSelection(t *testing.T) {
	cases := []struct {
		cursor, rows, height, want int
	}{
		{0, 100, 10, 0},
		{50, 100, 10, 45},
		{99, 100, 10, 90},
		{3, 4, 10, 0}, // everything fits
		{5, 100, 1, 5},
		{5, 100, 0, 0},
	}
	for _, c := range cases {
		if got := (Model{fileCursor: c.cursor}).fileWindow(c.rows, c.height); got != c.want {
			t.Fatalf("cursor=%d rows=%d height=%d: got %d want %d", c.cursor, c.rows, c.height, got, c.want)
		}
	}
}

func TestShiftLabelKeepsTheName(t *testing.T) {
	if got := shiftLabel("abc", 5); got != "abc" {
		t.Fatalf("a short label is unchanged, got %q", got)
	}
	if got := shiftLabel("abcdef", 4); got != "…def" {
		t.Fatalf("got %q", got)
	}
	if got := shiftLabel("abcdef", 1); got != "…" {
		t.Fatalf("got %q", got)
	}
}

func TestFileLineShowsDeepName(t *testing.T) {
	m := New(t.TempDir(), "test")
	row := files.Row{Name: "file.go", Rel: "a/b/c/d/e/file.go", Depth: 5}
	line := stripANSI(m.fileLine(row, 16, true))
	if !strings.Contains(line, "file.go") {
		t.Fatalf("the file name should stay visible: %q", line)
	}
	if !strings.Contains(line, "…") {
		t.Fatalf("the cut should be marked: %q", line)
	}
}
