// Package agent knows the coding-agent CLIs Bento can install and run.
package agent

import (
	"os/exec"
	"runtime"
)

type Provider struct {
	ID             string
	Name           string
	Command        string
	Install        string
	InstallWindows string
}

func (p Provider) InstallLine(goos string) string {
	if goos == "windows" && p.InstallWindows != "" {
		return p.InstallWindows
	}
	return p.Install
}

var providers = []Provider{
	{
		ID:      "claude",
		Name:    "Claude Code",
		Command: "claude",
		Install: "npm install -g @anthropic-ai/claude-code",
	},
	{
		ID:      "opencode",
		Name:    "OpenCode",
		Command: "opencode",
		Install: "npm i -g opencode-ai",
	},
	{
		ID:      "gemini",
		Name:    "Gemini CLI",
		Command: "gemini",
		Install: "npm install -g @google/gemini-cli",
	},
	{
		ID:      "codex",
		Name:    "Codex CLI",
		Command: "codex",
		Install: "npm install -g @openai/codex",
	},
	{
		ID:      "copilot",
		Name:    "GitHub Copilot CLI",
		Command: "copilot",
		Install: "npm install -g @github/copilot",
	},
	{
		ID:      "crush",
		Name:    "Crush",
		Command: "crush",
		Install: "go install github.com/charmbracelet/crush@latest",
	},
	{
		ID:             "aider",
		Name:           "Aider",
		Command:        "aider",
		Install:        "python3 -m pip install -U aider-chat",
		InstallWindows: "py -m pip install -U aider-chat",
	},
	{
		ID:             "cursor",
		Name:           "Cursor CLI",
		Command:        "cursor-agent",
		Install:        "curl -fsSL https://cursor.com/install | bash",
		InstallWindows: "powershell -NoProfile -Command \"irm https://cursor.com/install | iex\"",
	},
}

func All() []Provider {
	out := make([]Provider, len(providers))
	copy(out, providers)
	return out
}

func Find(id string) (Provider, bool) {
	for _, p := range providers {
		if p.ID == id {
			return p, true
		}
	}
	return Provider{}, false
}

func Installed(p Provider) (string, bool) {
	path, err := exec.LookPath(p.Command)
	if err != nil {
		return "", false
	}
	return path, true
}

func Detect() map[string]string {
	found := make(map[string]string, len(providers))
	for _, p := range providers {
		if path, ok := Installed(p); ok {
			found[p.ID] = path
		}
	}
	return found
}

func (p Provider) InstallCommand() string {
	return p.InstallLine(runtime.GOOS)
}
