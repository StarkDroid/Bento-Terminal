package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/StarkDroid/Bento-Terminal/internal/agent"
	"github.com/StarkDroid/Bento-Terminal/internal/build"
	"github.com/StarkDroid/Bento-Terminal/internal/files"
	"github.com/StarkDroid/Bento-Terminal/internal/git"
	upd "github.com/StarkDroid/Bento-Terminal/internal/update"
)

type treeLoadedMsg struct {
	tree *files.Tree
	err  error
}

type gitLoadedMsg struct {
	snap git.Snapshot
}

type diffLoadedMsg struct {
	path string
	body string
	err  error
}

// binaryVersionMsg is the version reported by the binary on disk after an
// update command finishes.
type binaryVersionMsg struct {
	version string
	err     error
}

type buildLoadedMsg struct {
	result build.Result
}

type filesListedMsg struct {
	files []string
	err   error
}

type agentsDetectedMsg struct {
	found map[string]string
}

func detectAgentsCmd() tea.Cmd {
	return func() tea.Msg {
		return agentsDetectedMsg{found: agent.Detect()}
	}
}

func waitAICmd(events <-chan aiEvent) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-events
		if !ok {
			return nil
		}
		return aiEventMsg{event: event}
	}
}

type runStartedMsg struct {
	id     int
	cancel func()
	events <-chan build.Event
	err    error
}

type runLineMsg struct {
	id     int
	line   string
	events <-chan build.Event
}

type runDoneMsg struct {
	id  int
	err error
}

type refreshMsg struct{}

func loadTreeCmd(root string) tea.Cmd {
	return func() tea.Msg {
		tree, err := files.Load(root)
		return treeLoadedMsg{tree: tree, err: err}
	}
}

func loadGitCmd(root string) tea.Cmd {
	return func() tea.Msg {
		return gitLoadedMsg{snap: git.Load(root)}
	}
}

// checkBinaryVersionCmd runs the binary that a restart would execute, so the
// UI can tell an actual update from a package manager that did nothing.
func checkBinaryVersionCmd(path string) tea.Cmd {
	return func() tea.Msg {
		version, err := upd.InstalledVersion(path)
		return binaryVersionMsg{version: version, err: err}
	}
}

func loadDiffCmd(root string, f git.FileStatus) tea.Cmd {
	return func() tea.Msg {
		body, err := git.Diff(root, f)
		return diffLoadedMsg{path: f.Path, body: body, err: err}
	}
}

func loadFilesListCmd(root string) tea.Cmd {
	return func() tea.Msg {
		files, err := files.List(root)
		return filesListedMsg{files: files, err: err}
	}
}

func loadBuildCmd(root string) tea.Cmd {
	return func() tea.Msg {
		return buildLoadedMsg{result: build.Inspect(root)}
	}
}

func refreshCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return refreshMsg{}
	})
}

func startCmd(id int, root string, c build.Command) tea.Cmd {
	return func() tea.Msg {
		cancel, events, err := build.Start(root, c.Argv)
		return runStartedMsg{id: id, cancel: cancel, events: events, err: err}
	}
}

func listenCmd(id int, events <-chan build.Event) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-events
		if !ok {
			return nil
		}
		if ev.Done {
			return runDoneMsg{id: id, err: ev.Err}
		}
		return runLineMsg{id: id, line: ev.Line, events: events}
	}
}
