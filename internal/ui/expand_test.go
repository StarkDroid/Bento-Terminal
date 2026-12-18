package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hinshun/vt10x"
)

func TestCtrlZExpandsFocusedPane(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneFiles

	m = press(t, m, "ctrl+z")
	if !m.expanded {
		t.Fatal("ctrl+z should expand the focused pane")
	}
	view := m.View()
	if w, h := lipgloss.Width(view), lipgloss.Height(view); w != 120 || h != 32 {
		t.Fatalf("expanded view is %dx%d", w, h)
	}
	plain := stripANSI(view)
	if !strings.Contains(plain, "≡ Files") {
		t.Fatalf("expanded view should show the files pane\n%s", plain)
	}
	if strings.Contains(plain, "Terminal") || strings.Contains(plain, "History") {
		t.Fatalf("expanded view should hide the other panes\n%s", plain)
	}

	m = press(t, m, "ctrl+z")
	if m.expanded {
		t.Fatal("ctrl+z should restore the dashboard")
	}
	if plain := stripANSI(m.View()); !strings.Contains(plain, "Terminal") || !strings.Contains(plain, "History") {
		t.Fatal("the dashboard should be back")
	}
}

func TestExpandFollowsFocus(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneFiles
	m = press(t, m, "ctrl+z")
	m = press(t, m, "tab")
	if !m.expanded {
		t.Fatal("changing focus should keep the expand")
	}
	if m.focus != PaneHistory {
		t.Fatalf("tab should move focus, got %d", m.focus)
	}
	plain := stripANSI(m.View())
	if !strings.Contains(plain, "History") || strings.Contains(plain, "≡ Files") {
		t.Fatalf("the expanded pane should be History\n%s", plain)
	}
}

func TestExpandFromTerminalKeepsInput(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneTerminal
	m.termInput = "echo hi"
	m = press(t, m, "ctrl+z")
	if !m.expanded || m.termInput != "echo hi" {
		t.Fatalf("expanded=%v input=%q", m.expanded, m.termInput)
	}
	if !strings.Contains(stripANSI(m.View()), "echo hi") {
		t.Fatal("the prompt should survive the expand")
	}
}

func TestDoubleClickTitleExpands(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	lay := m.layout()
	click := tea.MouseMsg{
		X:      lay.Main.W + 3,
		Y:      1,
		Action: tea.MouseActionPress,
		Button: tea.MouseButtonLeft,
	}
	next, _ := m.Update(click)
	m = next.(Model)
	if m.expanded {
		t.Fatal("one click should not expand")
	}
	next, _ = m.Update(click)
	m = next.(Model)
	if !m.expanded || m.focus != PaneFiles {
		t.Fatalf("double click should expand the files pane, expanded=%v focus=%d", m.expanded, m.focus)
	}
	next, _ = m.Update(click)
	m = next.(Model)
	if m.expanded {
		t.Fatal("a double click while expanded should restore the dashboard")
	}
}

func TestDoubleClickExpires(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.lastClick = clickStamp{at: time.Now().Add(-time.Second), x: 4, y: 1, pane: PaneFiles}
	if m.isDoubleClick(PaneFiles, 4, 1) {
		t.Fatal("a click a second later is a new click")
	}
	m.lastClick = clickStamp{at: time.Now(), x: 4, y: 1, pane: PaneFiles}
	if !m.isDoubleClick(PaneFiles, 4, 1) {
		t.Fatal("two quick clicks on one cell are a double click")
	}
	if m.isDoubleClick(PaneFiles, 5, 1) || m.isDoubleClick(PaneMain, 4, 1) {
		t.Fatal("a double click needs the same cell and pane")
	}
}

func TestExpandResizesAISession(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.aiOpen = true
	m.focus = PaneAI
	fake := &fakeSession{term: vt10x.New(vt10x.WithSize(40, 10))}
	m.aiSession = fake
	m.aiCols, m.aiScreenH = 40, 10

	m = m.toggleExpand()
	if !m.expanded {
		t.Fatal("expected expand")
	}
	if fake.lastW != 118 || fake.lastH != 28 {
		t.Fatalf("agent should fill the screen, resized to %dx%d", fake.lastW, fake.lastH)
	}
	m = m.toggleExpand()
	if fake.lastW != 37 || fake.lastH != 17 {
		t.Fatalf("agent should return to its panel, resized to %dx%d", fake.lastW, fake.lastH)
	}
}

func TestExpandLayoutMapping(t *testing.T) {
	l := computeLayout(100, 32).withExpand(PaneFiles, 100, 32)
	if b := l.paneBox(PaneFiles); b.W != 100 || b.H != 31 {
		t.Fatalf("expand box %+v", b)
	}
	if b := l.paneBox(PaneMain); b.W != 0 {
		t.Fatalf("hidden pane should have no box: %+v", b)
	}
	if p, ok := paneAt(l, 50, 10, false); !ok || p != PaneFiles {
		t.Fatalf("every cell belongs to the expanded pane, got %d %v", p, ok)
	}
	if _, ok := paneAt(l, 50, 31, false); ok {
		t.Fatal("the status bar is not part of the expanded pane")
	}

	ai := computeLayout(100, 32).withExpand(PaneAI, 100, 32)
	if previewW, aiW := ai.MainSplit(); previewW != 0 || aiW != 100 {
		t.Fatalf("expanded AI split %d %d", previewW, aiW)
	}
}
