package ui

import (
	"fmt"
	"strings"
	"testing"
)

func TestCtrlXChordJumpsPanes(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneTerminal

	m = press(t, m, "ctrl+x")
	if !m.panePending {
		t.Fatal("ctrl+x should start the pane chord")
	}
	m = press(t, m, "3")
	if m.focus != PaneFiles {
		t.Fatalf("3 after ctrl+x should focus Files, got %d", m.focus)
	}
	if m.panePending {
		t.Fatal("the chord should end after the number")
	}
}

func TestCtrlXChordInAgentSession(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.aiOpen = true
	m.focus = PaneAI
	fake := &fakeSession{}
	m.aiSession = fake
	m.aiSessionID = "claude"
	m.aiCols, m.aiScreenH = 40, 10

	m = press(t, m, "ctrl+x")
	m = press(t, m, "1")
	if m.focus != PaneMain {
		t.Fatalf("the chord should leave the agent, got %d", m.focus)
	}
	if fake.written.Len() != 0 {
		t.Fatalf("the chord should not reach the agent: %q", fake.written.String())
	}
}

func TestCtrlXChordFallsThrough(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneTerminal
	m = press(t, m, "ctrl+x")
	m = press(t, m, "q")
	if m.termInput != "q" {
		t.Fatalf("a non-number after the chord is handled normally, input=%q", m.termInput)
	}
}

func TestCtrlXEscCancels(t *testing.T) {
	m, _ := previewSample(t)
	m.focus = PaneFiles
	m = press(t, m, "ctrl+x")
	m = press(t, m, "esc")
	if m.panePending {
		t.Fatal("esc should cancel the chord")
	}
	if m.focus != PaneFiles {
		t.Fatalf("esc should not change focus, got %d", m.focus)
	}
}

func TestCtrlZExpandsAgentSession(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.aiOpen = true
	m.focus = PaneAI
	fake := &fakeSession{}
	m.aiSession = fake
	m.aiSessionID = "claude"
	m.aiCols, m.aiScreenH = 40, 10

	m = press(t, m, "ctrl+z")
	if !m.expanded {
		t.Fatal("ctrl+z should expand the AI panel instead of reaching the agent")
	}
	if fake.written.Len() != 0 {
		t.Fatalf("ctrl+z should not reach the agent: %q", fake.written.String())
	}
}

func TestPaneTitlesShowJumpHint(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m.focus = PaneFiles
	m = press(t, m, "ctrl+z")
	lines := strings.Split(stripANSI(m.View()), "\n")
	if len(lines) < 2 || !strings.Contains(lines[1], " 3 ") {
		t.Fatalf("the Files title should carry its number:\n%s", lines[0])
	}
}

func TestPaneJumpHelpIsPlatformSpecific(t *testing.T) {
	for n := 1; n <= 6; n++ {
		help := paneJumpHelp(n)
		if !strings.HasSuffix(help, fmt.Sprintf("%d", n)) {
			t.Fatalf("help %q should end with the pane number", help)
		}
		if !strings.Contains(help, "alt") && !strings.Contains(help, "ctrl+x") {
			t.Fatalf("help %q should name a chord", help)
		}
	}
}

func TestLeaderHintInStatusBar(t *testing.T) {
	m, _ := previewSample(t)
	m.width, m.height = 120, 32
	m = press(t, m, "ctrl+x")
	if plain := stripANSI(m.View()); !strings.Contains(plain, "1–6 pane") {
		t.Fatalf("the status bar should hint the chord:\n%s", plain)
	}
}
