package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hinshun/vt10x"
)

func captureClipboard(t *testing.T) *string {
	t.Helper()
	var got string
	old := clipboardWrite
	clipboardWrite = func(text string) error {
		got = text
		return nil
	}
	t.Cleanup(func() { clipboardWrite = old })
	return &got
}

func TestSelectedTermText(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termLines = []string{"first line", "second", "third line"}
	m.termSel = termSelection{active: true, start: termPos{line: 0, col: 6}, end: termPos{line: 2, col: 5}}
	if got := m.selectedTermText(); got != "line\nsecond\nthird" {
		t.Fatalf("selection %q", got)
	}
	// Dragging upwards selects the same text.
	m.termSel = termSelection{active: true, start: termPos{line: 2, col: 5}, end: termPos{line: 0, col: 6}}
	if got := m.selectedTermText(); got != "line\nsecond\nthird" {
		t.Fatalf("reversed selection %q", got)
	}
	m.termSel = termSelection{active: true, start: termPos{line: 1, col: 0}, end: termPos{line: 1, col: 3}}
	if got := m.selectedTermText(); got != "sec" {
		t.Fatalf("single line selection %q", got)
	}
}

func TestTermPayloadPrefersSelection(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termLines = []string{"old noise", "$ echo hi", "hi"}
	m.termBlockStart = 1
	if got := m.termPayload(); got != "$ echo hi\nhi" {
		t.Fatalf("block payload %q", got)
	}
	m.termSel = termSelection{active: true, start: termPos{line: 2, col: 0}, end: termPos{line: 2, col: 2}}
	if got := m.termPayload(); got != "hi" {
		t.Fatalf("selection should win, got %q", got)
	}
}

func TestTermPayloadDropsStatusTail(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termLines = []string{"$ false", "✗ exit status 1", "✗ cancelled"}
	m.termBlockStart = 0
	if got := m.termPayload(); got != "$ false\n✗ exit status 1" {
		t.Fatalf("payload %q", got)
	}
}

func TestTermPayloadWithoutBlock(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termBlockStart = -1
	if got := m.termPayload(); got != "" {
		t.Fatalf("nothing has run, payload %q", got)
	}
}

func TestSendToAIWrapsBracketedPaste(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.width, m.height = 120, 32
	fake := &fakeSession{bracketed: true, term: vt10x.New(vt10x.WithSize(40, 10))}
	m.aiSession = fake
	m.termLines = []string{"$ echo hi", "hi"}
	m.termBlockStart = 0

	next, _ := m.sendTermToAI()
	m = next.(Model)
	want := "\x1b[200~$ echo hi\nhi\x1b[201~"
	if fake.written.String() != want {
		t.Fatalf("written %q want %q", fake.written.String(), want)
	}
	if m.focus != PaneAI {
		t.Fatalf("sending should focus the agent, focus=%d", m.focus)
	}
}

func TestSendToAIRawWithoutBracketedPaste(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.width, m.height = 120, 32
	fake := &fakeSession{term: vt10x.New(vt10x.WithSize(40, 10))}
	m.aiSession = fake
	m.termLines = []string{"$ pwd", "/tmp"}
	m.termBlockStart = 0

	next, _ := m.sendTermToAI()
	if next.(Model).focus != PaneAI {
		t.Fatal("expected the AI pane")
	}
	if fake.written.String() != "$ pwd\n/tmp" {
		t.Fatalf("written %q", fake.written.String())
	}
}

func TestSendToAINeedsAgent(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termLines = []string{"$ pwd", "/tmp"}
	m.termBlockStart = 0
	next, _ := m.sendTermToAI()
	m = next.(Model)
	if m.termNote != "start an AI agent first" {
		t.Fatalf("note %q", m.termNote)
	}
	if m.focus == PaneAI {
		t.Fatal("no agent to focus")
	}
}

func TestTermBlockSurvivesTabSwitch(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termTabs = []terminalTab{
		{title: "shell 1", histPos: -1, blockStart: -1},
		{title: "shell 2", histPos: -1, blockStart: -1},
	}
	m.termIndex = 0
	m.termBlockStart = 3
	m = m.switchTerminalTab(1)
	if m.termBlockStart != -1 {
		t.Fatalf("second tab has no block yet, got %d", m.termBlockStart)
	}
	m = m.switchTerminalTab(0)
	if m.termBlockStart != 3 {
		t.Fatalf("the first tab should keep its block, got %d", m.termBlockStart)
	}
}

func TestClearResetsBlockAndSelection(t *testing.T) {
	m := New(t.TempDir(), "test")
	m.termLines = []string{"$ ls", "a", "b"}
	m.termBlockStart = 0
	m.termSel = termSelection{active: true, start: termPos{}, end: termPos{line: 1, col: 1}}
	m = m.appendTerm("\x1b[2J")
	if len(m.termLines) != 0 || m.termBlockStart != -1 || m.termSel.active {
		t.Fatalf("clear left lines=%v block=%d sel=%+v", m.termLines, m.termBlockStart, m.termSel)
	}
}

func TestDoubleClickSelectsTerminalWord(t *testing.T) {
	got := captureClipboard(t)
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneTerminal
	m.termLines = []string{"go test ./internal/ui"}
	m.termFollow = true
	lay := m.layout()
	x := lay.paneLeft(PaneTerminal) + 1 + 10
	y := lay.bodyTop(PaneTerminal)
	next, _ := m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	next, _ = m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if *got != "./internal/ui" {
		t.Fatalf("copied %q", *got)
	}
	if m.termNote != "copied" {
		t.Fatalf("note %q", m.termNote)
	}
}

func TestDragSelectCopiesTerminalText(t *testing.T) {
	got := captureClipboard(t)
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneTerminal
	m.termLines = []string{"hello world"}
	m.termFollow = true
	lay := m.layout()
	x := lay.paneLeft(PaneTerminal) + 1
	y := lay.bodyTop(PaneTerminal)

	send := func(msg tea.MouseMsg) {
		t.Helper()
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	send(tea.MouseMsg{X: x + 2, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	send(tea.MouseMsg{X: x + 6, Y: y, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
	send(tea.MouseMsg{X: x + 6, Y: y, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft})

	if *got != "llo " {
		t.Fatalf("copied %q", *got)
	}
	if m.termNote != "copied" {
		t.Fatalf("note %q", m.termNote)
	}
	if plain := stripANSI(m.View()); strings.Contains(plain, "copied") == false {
		t.Fatal("the copy note should be visible in the footer")
	}
}
