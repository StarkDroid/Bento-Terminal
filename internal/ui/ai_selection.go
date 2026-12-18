package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// aiCellAt maps a screen cell to a cell on the agent's screen, 0-based.
func (m Model) aiCellAt(x, y int, lay layout) (termPos, bool) {
	if m.aiSession == nil {
		return termPos{}, false
	}
	col := x - (lay.paneLeft(PaneAI) + 1)
	row := y - lay.bodyTop(PaneAI)
	if col < 0 || row < 0 || m.aiCols < 1 || m.aiScreenH < 1 {
		return termPos{}, false
	}
	return termPos{line: clamp(row, 0, m.aiScreenH-1), col: clamp(col, 0, m.aiCols-1)}, true
}

// aiMouse handles a left button event on the agent screen. A drag selects text
// locally with cell precision and copies it on release; a plain click is still
// forwarded to the agent.
func (m Model) aiMouse(msg tea.MouseMsg, lay layout) (tea.Model, tea.Cmd) {
	switch msg.Action {
	case tea.MouseActionPress:
		pos, ok := m.aiCellAt(msg.X, msg.Y, lay)
		if !ok {
			return m.aiClick(msg, lay)
		}
		m.focus = PaneAI
		m.aiDrag = true
		m.aiPressed = true
		m.aiPressX, m.aiPressY = msg.X, msg.Y
		m.aiSel = termSelection{active: true, start: pos, end: pos}
		m.aiCopyFlash = false
		return m, nil
	case tea.MouseActionMotion:
		if m.aiDrag {
			if pos, ok := m.aiCellAt(msg.X, msg.Y, lay); ok {
				m.aiSel.end = pos
			}
		}
		return m, nil
	case tea.MouseActionRelease:
		if !m.aiDrag {
			return m.aiClick(msg, lay)
		}
		m.aiDrag = false
		if text := m.selectedAIText(); strings.TrimSpace(text) != "" {
			if err := clipboardWrite(text); err == nil {
				m.aiCopyFlash = true
			}
			return m, nil
		}
		// Nothing was selected: replay the click the agent never saw.
		if m.aiPressed {
			m.aiPressed = false
			press := tea.MouseMsg{X: m.aiPressX, Y: m.aiPressY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
			next, _ := m.aiClick(press, lay)
			m = next.(Model)
		}
		return m.aiClick(msg, lay)
	}
	return m, nil
}

// aiSelectWord selects and copies the word under a double click on the agent
// screen.
func (m Model) aiSelectWord(x, y int, lay layout) Model {
	pos, ok := m.aiCellAt(x, y, lay)
	if !ok {
		return m
	}
	m.focus = PaneAI
	emu := m.aiSession.Screen()
	if emu == nil {
		return m
	}
	emu.Lock()
	cols, rows := emu.Size()
	if pos.line >= rows {
		emu.Unlock()
		return m
	}
	line := make([]rune, cols)
	for c := 0; c < cols; c++ {
		cell := emu.Cell(c, pos.line)
		if cell.Char == 0 {
			line[c] = ' '
		} else {
			line[c] = cell.Char
		}
	}
	emu.Unlock()
	start, end := wordBounds(line, pos.col)
	m.aiSel = termSelection{active: true, start: termPos{line: pos.line, col: start}, end: termPos{line: pos.line, col: end}}
	m.aiDrag = false
	if text := m.selectedAIText(); text != "" {
		if err := clipboardWrite(text); err == nil {
			m.aiCopyFlash = true
		}
	}
	return m
}

// aiSelCols is the selected column range on a screen row, inclusive.
func (m Model) aiSelCols(row int) (int, int, bool) {
	if !m.aiSel.active {
		return 0, 0, false
	}
	a, b := m.aiSel.normalized()
	if row < a.line || row > b.line {
		return 0, 0, false
	}
	start, end := 0, m.aiCols-1
	if row == a.line {
		start = a.col
	}
	if row == b.line {
		// The moving end is a caret: the cell under it is not included.
		end = b.col - 1
	}
	if start > end {
		return 0, 0, false
	}
	return start, end, true
}

// selectedAIText is the agent screen text under the selection. Rows selected
// to their full width drop the trailing blanks; a selection that ends
// mid-row keeps exactly the cells under it.
func (m Model) selectedAIText() string {
	if !m.aiSel.active || m.aiSession == nil {
		return ""
	}
	emu := m.aiSession.Screen()
	if emu == nil {
		return ""
	}
	emu.Lock()
	defer emu.Unlock()
	cols, rows := emu.Size()
	a, b := m.aiSel.normalized()
	var lines []string
	for row := a.line; row <= b.line && row < rows; row++ {
		start, end := 0, cols-1
		if row == a.line {
			start = a.col
		}
		if row == b.line {
			end = b.col - 1
		}
		start = clamp(start, 0, cols-1)
		end = clamp(end, 0, cols-1)
		if start > end {
			continue
		}
		var sb strings.Builder
		for col := start; col <= end; col++ {
			cell := emu.Cell(col, row)
			if cell.Char == 0 {
				sb.WriteRune(' ')
			} else {
				sb.WriteRune(cell.Char)
			}
		}
		line := sb.String()
		if end == cols-1 {
			line = strings.TrimRight(line, " ")
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// clearAISelection drops the agent-screen selection.
func (m Model) clearAISelection() Model {
	m.aiSel = termSelection{}
	m.aiDrag = false
	m.aiCopyFlash = false
	return m
}
