package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func wrappedLines(content string, width int) []string {
	if width < 1 {
		return nil
	}
	st := lipgloss.NewStyle().Foreground(colorSand).Background(colorPanel).Width(width)
	if strings.TrimSpace(content) == "" {
		return []string{st.Render("")}
	}
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if line == "" {
			out = append(out, st.Render(""))
			continue
		}
		for line != "" {
			head, rest := cutWidth(line, width)
			if head == "" {
				break
			}
			out = append(out, st.Render(head))
			if rest == "" || rest == line {
				break
			}
			line = rest
		}
	}
	if len(out) == 0 {
		out = []string{st.Render("")}
	}
	return out
}

// diffStat counts added and removed lines in a patch. The --- and +++ file
// headers are skipped so only real content lines are counted.
func diffStat(content string) (added, removed int) {
	for _, line := range strings.Split(content, "\n") {
		switch {
		case strings.HasPrefix(line, "--- "), strings.HasPrefix(line, "+++ "):
			continue
		case strings.HasPrefix(line, "+"):
			added++
		case strings.HasPrefix(line, "-"):
			removed++
		}
	}
	return added, removed
}

// diffLines colours a patch: additions palm, removals coral, hunks reef, and
// file headers moss.
func diffLines(content string, width int) []string {
	if width < 1 {
		return nil
	}
	raw := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if len(raw) > 1 && raw[len(raw)-1] == "" {
		raw = raw[:len(raw)-1]
	}
	out := make([]string, len(raw))
	for i, line := range raw {
		fg := colorSand
		switch {
		case strings.HasPrefix(line, "diff --git"),
			strings.HasPrefix(line, "index "),
			strings.HasPrefix(line, "--- "),
			strings.HasPrefix(line, "+++ "),
			strings.HasPrefix(line, "new file mode"),
			strings.HasPrefix(line, "deleted file mode"):
			fg = colorMoss
		case strings.HasPrefix(line, "@@"):
			fg = colorReef
		case strings.HasPrefix(line, "+"):
			fg = colorPalm
		case strings.HasPrefix(line, "-"):
			fg = colorCoral
		}
		out[i] = lipgloss.NewStyle().
			Foreground(fg).
			Background(colorPanel).
			Width(width).
			Render(truncateCells(line, width))
	}
	if len(out) == 0 {
		out = []string{noteLine("", width)}
	}
	return out
}
