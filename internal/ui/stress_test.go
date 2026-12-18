package ui

import (
	"strings"
	"testing"
)

func TestTerminalBufferStaysCapped(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.width, m.height = 120, 32
	for i := 0; i < maxTermLines+5000; i++ {
		m = m.appendTerm("output line")
	}
	if len(m.termLines) != maxTermLines {
		t.Fatalf("terminal kept %d lines, cap is %d", len(m.termLines), maxTermLines)
	}
}

func TestBuildOutputStaysCapped(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.width, m.height = 120, 32
	for i := 0; i < maxOutLines+3000; i++ {
		m = m.appendOut("build line")
	}
	if len(m.outLines) != maxOutLines {
		t.Fatalf("build output kept %d lines, cap is %d", len(m.outLines), maxOutLines)
	}
}

func TestBuildOutputScrollFollows(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.width, m.height = 120, 32
	for i := 0; i < 100; i++ {
		m = m.appendOut("line")
	}
	m.follow = true
	page := m.outputPage()
	m = m.scrollOutput(-page)
	if m.follow {
		t.Fatal("scrolling up should stop following")
	}
	if want := max(0, 100-2*page); m.outScroll != want {
		t.Fatalf("scroll %d, want %d", m.outScroll, want)
	}
	m = m.scrollOutput(page)
	if !m.follow {
		t.Fatal("paging back down should follow again")
	}
}

func TestTermRowsNoAllocations(t *testing.T) {
	m := New(t.TempDir(), "test")
	line := strings.Repeat("hello world ", 8)
	for i := 0; i < 500; i++ {
		m.termLines = append(m.termLines, line)
	}
	allocs := testing.AllocsPerRun(10, func() {
		_ = m.termRows(80)
	})
	if allocs > 1500 {
		t.Fatalf("termRows allocated %.0f times, expected about one per row", allocs)
	}
}

func BenchmarkTerminalViewFullBuffer(b *testing.B) {
	m := New(b.TempDir(), "test")
	m.width, m.height = 120, 32
	m.focus = PaneTerminal
	for i := 0; i < maxTermLines; i++ {
		m.termLines = append(m.termLines, "a line of terminal output that is reasonably long")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}

func BenchmarkBuildOutputBlockFullBuffer(b *testing.B) {
	m := New(b.TempDir(), "test")
	m.width, m.height = 120, 32
	for i := 0; i < maxOutLines; i++ {
		m.outLines = append(m.outLines, "a line of build output that is reasonably long")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.outputBlock(58, 10)
	}
}
