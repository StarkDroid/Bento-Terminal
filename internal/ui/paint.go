package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type piece struct {
	view  string
	width int
}

func pieceText(text string, fg, bg lipgloss.TerminalColor) piece {
	return piece{
		view:  lipgloss.NewStyle().Foreground(fg).Background(bg).Render(text),
		width: lipgloss.Width(text),
	}
}

func joinPieces(width int, bg lipgloss.TerminalColor, parts []piece) string {
	if width < 1 {
		return ""
	}
	var b strings.Builder
	used := 0
	for _, p := range parts {
		if p.width <= 0 || used >= width {
			continue
		}
		if used+p.width > width {
			remain := width - used
			b.WriteString(lipgloss.NewStyle().Background(bg).Width(remain).Render(""))
			used = width
			break
		}
		b.WriteString(p.view)
		used += p.width
	}
	if used < width {
		b.WriteString(lipgloss.NewStyle().Background(bg).Width(width - used).Render(""))
	}
	return b.String()
}

// joinLeftRight puts left parts at the start, right parts at the end, and fills
// the space between them. The gap collapses when the parts do not fit.
func joinLeftRight(width int, bg lipgloss.TerminalColor, left, right []piece) string {
	if width < 1 {
		return ""
	}
	used := 0
	for _, p := range left {
		used += p.width
	}
	for _, p := range right {
		used += p.width
	}
	gap := width - used
	if gap < 0 {
		gap = 0
	}
	parts := make([]piece, 0, len(left)+len(right)+1)
	parts = append(parts, left...)
	if gap > 0 {
		parts = append(parts, piece{
			view:  lipgloss.NewStyle().Background(bg).Width(gap).Render(""),
			width: gap,
		})
	}
	parts = append(parts, right...)
	return joinPieces(width, bg, parts)
}

// tabColors picks the text and fill for a tab. The active tab is the lighter
// chip, so it stands apart from both the title bar and the inactive tabs.
func tabColors(active, focused bool) (lipgloss.TerminalColor, lipgloss.TerminalColor) {
	switch {
	case active && focused:
		return colorLagoonBright, colorSelect
	case active:
		return colorSand, colorSelect
	default:
		return colorSandDim, colorSelectDim
	}
}

// chip wraps styled parts in one cell of fill on each side, so a run of text
// reads as a tab rather than as part of the title bar. Each part must already
// paint bg.
func chip(bg lipgloss.TerminalColor, parts []piece) piece {
	pad := lipgloss.NewStyle().Background(bg).Render(" ")
	var b strings.Builder
	width := 0
	b.WriteString(pad)
	width++
	for _, p := range parts {
		b.WriteString(p.view)
		width += p.width
	}
	b.WriteString(pad)
	width++
	return piece{view: b.String(), width: width}
}

// tabPiece draws one tab label for a pane title.
func tabPiece(label string, active, focused bool) piece {
	fg, bg := tabColors(active, focused)
	style := lipgloss.NewStyle().Foreground(fg).Background(bg)
	if active && focused {
		style = style.Bold(true)
	}
	return chip(bg, []piece{{view: style.Render(label), width: lipgloss.Width(label)}})
}

// tabPieceDisabled draws the + tab when the pane is too narrow for another
// tab. It keeps the same cell width as a normal tab so the title does not
// shift when the limit is reached.
func tabPieceDisabled(focused bool) piece {
	fg := colorMoss
	if focused {
		fg = colorSandDim
	}
	style := lipgloss.NewStyle().Foreground(fg).Background(colorPanel)
	return chip(colorPanel, []piece{{view: style.Render("+"), width: 1}})
}

func borderStyle(focused bool) lipgloss.Style {
	color := colorBorderDim
	if focused {
		color = colorLagoonBright
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color).
		BorderBackground(colorPanel).
		Background(colorPanel).
		Foreground(colorSand).
		Align(lipgloss.Left, lipgloss.Top)
}

func paintTitle(text string, width int, focused bool) string {
	fg := colorSandDim
	if focused {
		fg = colorLagoonBright
	}
	style := lipgloss.NewStyle().Foreground(fg).Background(colorPanel).Width(width)
	if focused {
		style = style.Bold(true)
	}
	return style.Render(truncateCells(text, width))
}

func paintRow(label string, width int, selected, focused bool) string {
	if width < 1 {
		return ""
	}
	fg := colorSand
	bg := colorPanel
	style := lipgloss.NewStyle().Width(width)
	switch {
	case selected && focused:
		bg = colorSelect
		style = style.Bold(true)
	case selected:
		bg = colorSelectDim
	}
	return style.Foreground(fg).Background(bg).Render(truncateCells(label, width))
}

func noteLine(text string, width int) string {
	if width < 1 {
		return ""
	}
	return lipgloss.NewStyle().
		Foreground(colorSandDim).
		Background(colorPanel).
		Width(width).
		Render(truncateCells(text, width))
}

func sepLine(width int) string {
	if width < 1 {
		return ""
	}
	return lipgloss.NewStyle().
		Foreground(colorBorderDim).
		Background(colorPanel).
		Width(width).
		Render(strings.Repeat("─", width))
}

func fitBlock(body string, width, height int) string {
	if height <= 0 {
		return ""
	}
	blank := lipgloss.NewStyle().Width(width).Background(colorPanel).Render("")
	var lines []string
	if body != "" {
		lines = strings.Split(body, "\n")
	}
	out := make([]string, height)
	for i := 0; i < height; i++ {
		if i < len(lines) && lines[i] != "" {
			// A panel is a fixed grid: a long line must be cut here rather
			// than wrapped later, or the block would outgrow its box.
			out[i] = ansi.Truncate(lines[i], width, "")
			continue
		}
		if i < len(lines) {
			out[i] = blank
			continue
		}
		out[i] = blank
	}
	return strings.Join(out, "\n")
}

func renderPanel(titleLine, body string, width, height int, focused bool) string {
	st := borderStyle(focused)
	innerW := width - st.GetHorizontalBorderSize()
	innerH := height - st.GetVerticalBorderSize()
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}
	if lipgloss.Width(titleLine) != innerW {
		titleLine = paintTitle(titleLine, innerW, focused)
	}
	bodyH := innerH - 1
	content := titleLine
	if bodyH > 0 {
		content += "\n" + fitBlock(body, innerW, bodyH)
	}
	return st.Width(innerW).Height(innerH).Render(content)
}

func gapRow(width int) string {
	if width < 1 {
		width = 1
	}
	return lipgloss.NewStyle().Background(colorOcean).Width(width).Render("")
}

func gapCol(height int) string {
	if height < 1 {
		height = 1
	}
	line := lipgloss.NewStyle().Background(colorOcean).Width(1).Render("")
	lines := make([]string, height)
	for i := range lines {
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func windowLines(lines []string, offset, width, height int) string {
	if height <= 0 {
		return ""
	}
	blank := lipgloss.NewStyle().Width(width).Background(colorPanel).Render("")
	out := make([]string, height)
	for i := 0; i < height; i++ {
		idx := offset + i
		if idx >= 0 && idx < len(lines) && lines[idx] != "" {
			out[i] = lines[idx]
			continue
		}
		out[i] = blank
	}
	return strings.Join(out, "\n")
}

// windowStyled draws height styled rows starting at offset. Only the visible
// rows are styled, so a long buffer costs the same as a short one.
func windowStyled(lines []string, offset, width, height int) string {
	if height <= 0 {
		return ""
	}
	if width < 1 {
		width = 1
	}
	st := lipgloss.NewStyle().Foreground(colorSand).Background(colorPanel).Width(width)
	blank := lipgloss.NewStyle().Width(width).Background(colorPanel).Render("")
	out := make([]string, height)
	for i := 0; i < height; i++ {
		idx := offset + i
		if idx >= 0 && idx < len(lines) && lines[idx] != "" {
			out[i] = st.Render(truncateCells(lines[idx], width))
			continue
		}
		out[i] = blank
	}
	return strings.Join(out, "\n")
}
