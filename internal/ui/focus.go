package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type Pane int

const (
	PaneMain Pane = iota
	PaneAI
	PaneFiles
	PaneHistory
	PaneBuild
	PaneTerminal
	paneCount
)

func Cycle(p Pane, delta int) Pane {
	n := int(paneCount)
	d := delta % n
	if d < 0 {
		d += n
	}
	return Pane((int(p) + d) % n)
}

func (m Model) nextPane(delta int) Pane {
	for i := 0; i < int(paneCount); i++ {
		p := Cycle(m.focus, delta*(i+1))
		if p == PaneAI && !m.aiOpen {
			continue
		}
		return p
	}
	return m.focus
}

func (m Model) jumpPane(p Pane) (tea.Model, tea.Cmd) {
	if p == PaneAI && !m.aiOpen {
		return m.toggleAI()
	}
	m.focus = p
	return m.reflowPreview(false), nil
}

func altPaneJump(msg tea.KeyMsg) (action, bool) {
	if !msg.Alt {
		return action{}, false
	}
	for _, a := range paneJumpActions() {
		if key.Matches(msg, a.binding) {
			return a, true
		}
	}
	return action{}, false
}

func paneDigit(msg tea.KeyMsg) (action, bool) {
	if msg.Type != tea.KeyRunes || len(msg.Runes) != 1 {
		return action{}, false
	}
	n := int(msg.Runes[0] - '1')
	list := paneJumpActions()
	if n < 0 || n >= len(list) {
		return action{}, false
	}
	return list[n], true
}
