package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hinshun/vt10x"
)

func aiScreenSample(t *testing.T) (Model, layout) {
	t.Helper()
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.aiOpen = true
	m.focus = PaneAI
	emu := vt10x.New(vt10x.WithSize(40, 10))
	if _, err := emu.Write([]byte("hello agent world\r\nline two")); err != nil {
		t.Fatal(err)
	}
	m.aiSession = &fakeSession{term: emu}
	m.aiSessionID = "claude"
	m.aiCols, m.aiScreenH = 40, 10
	return m, m.layout()
}

func TestAIDragSelectsCellRange(t *testing.T) {
	got := captureClipboard(t)
	m, lay := aiScreenSample(t)
	x0 := lay.paneLeft(PaneAI) + 1
	y0 := lay.bodyTop(PaneAI)
	send := func(msg tea.MouseMsg) {
		t.Helper()
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	send(tea.MouseMsg{X: x0 + 2, Y: y0, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	send(tea.MouseMsg{X: x0 + 6, Y: y0, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
	if *got != "" {
		t.Fatalf("nothing is copied before the release: %q", *got)
	}
	send(tea.MouseMsg{X: x0 + 6, Y: y0, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft})
	if *got != "llo " {
		t.Fatalf("copied %q", *got)
	}
	if !m.aiCopyFlash {
		t.Fatal("the status bar should confirm the copy")
	}
	if plain := stripANSI(m.View()); !strings.Contains(plain, "copied") {
		t.Fatal("the copy note should be visible")
	}
}

func TestAISelectionSpansRows(t *testing.T) {
	m, _ := aiScreenSample(t)
	m.aiSel = termSelection{active: true, start: termPos{line: 0, col: 4}, end: termPos{line: 1, col: 4}}
	if got := m.selectedAIText(); got != "o agent world\nline" {
		t.Fatalf("selection %q", got)
	}
}

func TestAIDoubleClickSelectsWord(t *testing.T) {
	got := captureClipboard(t)
	m, lay := aiScreenSample(t)
	x := lay.paneLeft(PaneAI) + 1 + 8
	y := lay.bodyTop(PaneAI)
	next, _ := m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	next, _ = m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if *got != "agent" {
		t.Fatalf("copied %q", *got)
	}
}

func TestAIKeyClearsSelection(t *testing.T) {
	m, _ := aiScreenSample(t)
	m.aiSel = termSelection{active: true, start: termPos{}, end: termPos{line: 0, col: 3}}
	next, _ := m.Update(keyMsg("a"))
	m = next.(Model)
	if m.aiSel.active {
		t.Fatal("typing into the agent should drop the selection")
	}
}
