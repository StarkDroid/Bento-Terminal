package ui

import (
	"strings"
	"testing"
)

func TestTermRowsWrapLongLines(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termLines = []string{strings.Repeat("a", 20) + "b", "short", ""}
	rows := m.termRows(10)
	if len(rows) != 5 {
		t.Fatalf("expected 3 wrapped rows plus a short and an empty one, got %d: %+v", len(rows), rows)
	}
	if rows[0].line != 0 || rows[0].start != 0 || rows[0].text != strings.Repeat("a", 10) {
		t.Fatalf("first row %+v", rows[0])
	}
	if rows[2].line != 0 || rows[2].start != 20 || rows[2].text != "b" {
		t.Fatalf("tail row %+v", rows[2])
	}
	if rows[3].text != "short" || rows[4].text != "" {
		t.Fatalf("following rows %+v %+v", rows[3], rows[4])
	}
}

func TestTerminalBlockShowsWrappedTail(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.width, m.height = 120, 32
	m.termLines = []string{strings.Repeat("x", 30) + "TAIL"}
	m.termFollow = true
	m.focus = PaneTerminal
	block := stripANSI(m.terminalBlock(10, 2))
	if !strings.Contains(block, "TAIL") {
		t.Fatalf("the end of a long line should be visible after wrapping:\n%s", block)
	}
}

func TestTerminalClearSequenceWipesBuffer(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termLines = []string{"before", "more"}
	m.termBlockStart = 0
	m = m.appendTerm("noise\x1b[2J")
	if len(m.termLines) != 0 {
		t.Fatalf("clear should wipe the buffer, got %#v", m.termLines)
	}
	m = m.appendTerm("before\x1b[2Jafter")
	if len(m.termLines) != 1 || m.termLines[0] != "after" {
		t.Fatalf("text after a clear should be kept, got %#v", m.termLines)
	}
	if m.termBlockStart != -1 {
		t.Fatalf("clear should reset the block, got %d", m.termBlockStart)
	}
}

func TestClearCommandDetection(t *testing.T) {
	for _, s := range []string{"clear", "cls", " clear "} {
		if !isClearCommand(s) {
			t.Fatalf("%q should clear", s)
		}
	}
	for _, s := range []string{"clear && ls", "echo clear", "cl"} {
		if isClearCommand(s) {
			t.Fatalf("%q should not clear", s)
		}
	}
}

func TestTerminalPgUpScrollsBack(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneTerminal
	for i := 0; i < 100; i++ {
		m.termLines = append(m.termLines, "line")
	}
	m.termFollow = true
	page := m.terminalPage()

	m = press(t, m, "pgup")
	if m.termFollow {
		t.Fatal("scrolling up should stop following")
	}
	rows := len(m.termRows(m.termBox().W - 2))
	maxOffset := rows - page
	if m.termScroll != maxOffset-page {
		t.Fatalf("scroll %d want %d", m.termScroll, maxOffset-page)
	}
	m = press(t, m, "pgdown")
	if !m.termFollow || m.termScroll != maxOffset {
		t.Fatalf("page down should return to the bottom, scroll=%d follow=%v", m.termScroll, m.termFollow)
	}
}

func TestTerminalScrollKeepsPositionAsOutputGrows(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.width, m.height = 120, 32
	for i := 0; i < 100; i++ {
		m.termLines = append(m.termLines, "line")
	}
	m.termFollow = true
	m = m.scrollTerminal(-5)
	before := m.termScroll
	m = m.appendTerm("new output")
	if m.termScroll != before {
		t.Fatalf("appending while scrolled should keep the view, %d -> %d", before, m.termScroll)
	}
}
