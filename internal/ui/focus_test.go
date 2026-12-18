package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCycleFocus(t *testing.T) {
	order := []Pane{PaneMain, PaneAI, PaneFiles, PaneHistory, PaneBuild, PaneTerminal}
	p := PaneMain
	for i := 0; i < len(order)*2; i++ {
		want := order[(i+1)%len(order)]
		p = Cycle(p, 1)
		if p != want {
			t.Fatalf("step %d: got %d want %d", i, p, want)
		}
	}
	if Cycle(PaneMain, -1) != PaneTerminal {
		t.Fatal("shift-tab from main should land on terminal")
	}
	if Cycle(PaneFiles, -1) != PaneAI {
		t.Fatal("shift-tab from files should land on the AI panel")
	}
}

func TestNextPaneSkipsClosedAI(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.focus = PaneMain
	if got := m.nextPane(1); got != PaneFiles {
		t.Fatalf("closed AI should be skipped, got %d", got)
	}
	if got := m.nextPane(-1); got != PaneTerminal {
		t.Fatalf("closed AI should be skipped backwards, got %d", got)
	}
	m.aiOpen = true
	if got := m.nextPane(1); got != PaneAI {
		t.Fatalf("open AI should take focus, got %d", got)
	}
}

func TestTabCyclesFocus(t *testing.T) {
	m := New(t.TempDir(), "test")
	if m.Focus() != PaneFiles {
		t.Fatalf("initial focus %d", m.Focus())
	}
	want := []Pane{PaneHistory, PaneBuild, PaneTerminal, PaneMain, PaneFiles}
	for i, pane := range want {
		next, _ := m.Update(keyMsg("tab"))
		m = next.(Model)
		if m.Focus() != pane {
			t.Fatalf("tab %d: got %d want %d", i, m.Focus(), pane)
		}
	}
	next, _ := m.Update(keyMsg("shift+tab"))
	m = next.(Model)
	if m.Focus() != PaneMain {
		t.Fatalf("shift+tab got %d", m.Focus())
	}
}

func TestPaletteBlocksFocusCycle(t *testing.T) {
	m := New(t.TempDir(), "test")
	next, _ := m.Update(keyMsg("?"))
	m = next.(Model)
	if !m.paletteOpen {
		t.Fatal("command list should open")
	}
	focus := m.Focus()
	next, _ = m.Update(keyMsg("tab"))
	m = next.(Model)
	if m.Focus() != focus || !m.paletteOpen {
		t.Fatal("tab should not move focus while the command list is open")
	}
	next, _ = m.Update(keyMsg("esc"))
	m = next.(Model)
	if m.paletteOpen {
		t.Fatal("esc should close the command list")
	}
}

func TestQuit(t *testing.T) {
	m := New(t.TempDir(), "test")
	_, cmd := m.Update(keyMsg("q"))
	if cmd == nil {
		t.Fatal("expected quit command")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("got %T", msg)
	}
}

func keyMsg(s string) tea.KeyMsg {
	switch s {
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "home":
		return tea.KeyMsg{Type: tea.KeyHome}
	case "end":
		return tea.KeyMsg{Type: tea.KeyEnd}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "delete":
		return tea.KeyMsg{Type: tea.KeyDelete}
	case "space":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
	case "ctrl+s":
		return tea.KeyMsg{Type: tea.KeyCtrlS}
	case "ctrl+p":
		return tea.KeyMsg{Type: tea.KeyCtrlP}
	case "ctrl+f":
		return tea.KeyMsg{Type: tea.KeyCtrlF}
	case "ctrl+z":
		return tea.KeyMsg{Type: tea.KeyCtrlZ}
	case "ctrl+x":
		return tea.KeyMsg{Type: tea.KeyCtrlX}
	case "ctrl+g":
		return tea.KeyMsg{Type: tea.KeyCtrlG}
	case "pgup":
		return tea.KeyMsg{Type: tea.KeyPgUp}
	case "pgdown":
		return tea.KeyMsg{Type: tea.KeyPgDown}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case "ctrl+a":
		return tea.KeyMsg{Type: tea.KeyCtrlA}
	case "ctrl+\\":
		return tea.KeyMsg{Type: tea.KeyCtrlBackslash}
	default:
		if rest, ok := strings.CutPrefix(s, "alt+"); ok && rest != "" {
			return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(rest), Alt: true}
		}
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}
