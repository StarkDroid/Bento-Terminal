package ui

import (
	"encoding/base64"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// clipboardWrite is the copy hook. Tests replace it so they never touch the
// real clipboard.
var clipboardWrite = copyToClipboard

// copyToClipboard copies text with the platform clipboard tool, falling back
// to the OSC52 escape when no tool exists. Over SSH only the escape can reach
// the local clipboard, and the terminal app decides whether to honour it.
func copyToClipboard(text string) error {
	var candidates [][]string
	switch runtime.GOOS {
	case "darwin":
		candidates = [][]string{{"pbcopy"}}
	case "windows":
		candidates = [][]string{{"clip"}}
	default:
		candidates = [][]string{
			{"wl-copy"},
			{"xclip", "-selection", "clipboard"},
			{"xsel", "--clipboard", "--input"},
		}
	}
	for _, argv := range candidates {
		path, err := exec.LookPath(argv[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, argv[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	enc := base64.StdEncoding.EncodeToString([]byte(text))
	_, err := os.Stdout.WriteString("\x1b]52;c;" + enc + "\x07")
	return err
}
