package ui

import (
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
)

// termPos is a point in the terminal buffer: a logical line and a rune offset
// in it.
type termPos struct {
	line int
	col  int
}

// before reports whether p comes before q in the buffer.
func (p termPos) before(q termPos) bool {
	return p.line < q.line || (p.line == q.line && p.col < q.col)
}

// termSelection is text dragged in the terminal. start is the anchor and end
// follows the pointer; either may come first.
type termSelection struct {
	active bool
	start  termPos
	end    termPos
}

// normalized returns the selection corners in buffer order.
func (s termSelection) normalized() (termPos, termPos) {
	if s.end.before(s.start) {
		return s.end, s.start
	}
	return s.start, s.end
}

// termPosAt maps a screen cell to a point in the terminal buffer. Cells past
// the end of the buffer clamp to its last row so a drag can run off the edge.
func (m Model) termPosAt(x, y int, lay layout) (termPos, bool) {
	b := lay.paneBox(PaneTerminal)
	top := lay.bodyTop(PaneTerminal)
	height := b.H - 5
	if height < 1 || y < top || y >= top+height {
		return termPos{}, false
	}
	width := b.W - 2
	if width < 1 {
		width = 1
	}
	rows := m.termRows(width)
	if len(rows) == 0 {
		return termPos{}, false
	}
	idx := y - top + m.termWindow(len(rows), height)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(rows) {
		row := rows[len(rows)-1]
		return termPos{line: row.line, col: row.start + len([]rune(row.text))}, true
	}
	row := rows[idx]
	col := clamp(x-(lay.paneLeft(PaneTerminal)+1), 0, len([]rune(row.text)))
	return termPos{line: row.line, col: row.start + col}, true
}

// termSelectStart anchors a selection at the pressed cell.
func (m Model) termSelectStart(x, y int, lay layout) Model {
	m.focus = PaneTerminal
	m = m.reflowPreview(false)
	pos, ok := m.termPosAt(x, y, lay)
	if !ok {
		m.termDrag = false
		return m
	}
	m.termDrag = true
	m.termSel = termSelection{active: true, start: pos, end: pos}
	return m
}

// termSelectExtend drags the selection to the pointer.
func (m Model) termSelectExtend(x, y int, lay layout) Model {
	pos, ok := m.termPosAt(x, y, lay)
	if !ok {
		return m
	}
	m.termSel.end = pos
	return m
}

// termSelectFinish ends the drag and copies the selected text.
func (m Model) termSelectFinish() Model {
	m.termDrag = false
	if !m.termSel.active {
		return m
	}
	text := m.selectedTermText()
	if strings.TrimSpace(text) == "" {
		return m
	}
	if err := clipboardWrite(text); err != nil {
		m.termNote = "copy failed"
	} else {
		m.termNote = "copied"
	}
	return m
}

// termSelectWord selects and copies the word under a double click, so a path
// or identifier can be picked without dragging every rune.
func (m Model) termSelectWord(x, y int, lay layout) Model {
	m.focus = PaneTerminal
	m = m.reflowPreview(false)
	pos, ok := m.termPosAt(x, y, lay)
	if !ok || pos.line < 0 || pos.line >= len(m.termLines) {
		return m
	}
	start, end := wordBounds([]rune(m.termLines[pos.line]), pos.col)
	m.termSel = termSelection{active: true, start: termPos{line: pos.line, col: start}, end: termPos{line: pos.line, col: end}}
	m.termDrag = false
	if text := m.selectedTermText(); text != "" {
		if err := clipboardWrite(text); err == nil {
			m.termNote = "copied"
		}
	}
	return m
}

// wordRune reports whether r belongs to a word, identifier, or path.
func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_-.~/", r)
}

// wordBounds expands a rune offset to the word around it. A non-word rune
// selects just itself.
func wordBounds(line []rune, col int) (int, int) {
	if len(line) == 0 {
		return 0, 0
	}
	col = clamp(col, 0, len(line)-1)
	if !wordRune(line[col]) {
		return col, col + 1
	}
	start, end := col, col+1
	for start > 0 && wordRune(line[start-1]) {
		start--
	}
	for end < len(line) && wordRune(line[end]) {
		end++
	}
	return start, end
}

// clearTermSelection drops a finished or abandoned selection.
func (m Model) clearTermSelection() Model {
	m.termSel = termSelection{}
	m.termDrag = false
	return m
}

// selectedTermText is the buffer text under the selection, with wrapped rows
// joined back into their original lines.
func (m Model) selectedTermText() string {
	if !m.termSel.active || len(m.termLines) == 0 {
		return ""
	}
	a, b := m.termSel.normalized()
	a.line = clamp(a.line, 0, len(m.termLines)-1)
	b.line = clamp(b.line, 0, len(m.termLines)-1)
	lineRunes := func(i int) []rune { return []rune(m.termLines[i]) }
	first := lineRunes(a.line)
	if a.line == b.line {
		return string(first[clamp(a.col, 0, len(first)):clamp(b.col, 0, len(first))])
	}
	parts := []string{string(first[clamp(a.col, 0, len(first)):])}
	for i := a.line + 1; i < b.line; i++ {
		parts = append(parts, m.termLines[i])
	}
	last := lineRunes(b.line)
	parts = append(parts, string(last[:clamp(b.col, 0, len(last))]))
	return strings.Join(parts, "\n")
}

// termSelSpan is the highlighted rune span of a display row, as offsets into
// the row text.
func (m Model) termSelSpan(row termRow) (int, int, bool) {
	if !m.termSel.active {
		return 0, 0, false
	}
	a, b := m.termSel.normalized()
	if row.line < a.line || row.line > b.line {
		return 0, 0, false
	}
	n := len([]rune(m.termLines[row.line]))
	lo, hi := 0, n
	if row.line == a.line {
		lo = clamp(a.col, 0, n)
	}
	if row.line == b.line {
		hi = clamp(b.col, 0, n)
	}
	rowStart := row.start
	rowEnd := row.start + len([]rune(row.text))
	start := max(rowStart, lo)
	end := min(rowEnd, hi)
	if start >= end {
		return 0, 0, false
	}
	return start - rowStart, end - rowStart, true
}

// termPayload is the content sent to the agent: the mouse selection when
// there is one, otherwise the most recent command block with its output.
func (m Model) termPayload() string {
	if text := m.selectedTermText(); strings.TrimSpace(text) != "" {
		return text
	}
	start := m.termBlockStart
	if start < 0 || start >= len(m.termLines) {
		return ""
	}
	lines := append([]string(nil), m.termLines[start:]...)
	for len(lines) > 0 {
		switch lines[len(lines)-1] {
		case "✓ done", "✗ cancelled":
			lines = lines[:len(lines)-1]
			continue
		}
		break
	}
	return strings.Join(lines, "\n")
}

// sendTermToAI writes the terminal payload into the running agent, wrapped as
// a bracketed paste when the agent asked for one. It never submits the text:
// the agent keeps it in its input for review.
func (m Model) sendTermToAI() (tea.Model, tea.Cmd) {
	if m.aiSession == nil {
		m.termNote = "start an AI agent first"
		return m, nil
	}
	text := m.termPayload()
	if strings.TrimSpace(text) == "" {
		m.termNote = "nothing to send"
		return m, nil
	}
	data := text
	if m.aiSession.BracketedPaste() {
		data = "\x1b[200~" + text + "\x1b[201~"
	}
	_ = m.aiSession.Write([]byte(data))
	m.focus = PaneAI
	m.termNote = "sent to AI"
	return m.reflowPreview(false), nil
}
