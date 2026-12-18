package ui

import (
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
)

const projectURL = "https://github.com/StarkDroid/Bento-Terminal"

func browserCommand(url string) *exec.Cmd {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		return exec.Command("open", url)
	default:
		return exec.Command("xdg-open", url)
	}
}

var openURL = func(url string) tea.Cmd {
	return func() tea.Msg {
		if cmd := browserCommand(url); cmd != nil {
			_ = cmd.Run()
		}
		return nil
	}
}
