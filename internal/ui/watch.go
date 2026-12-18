package ui

import (
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fsnotify/fsnotify"
)

// watchDebounce is how long the watcher waits for the event stream to go
// quiet, so one save that touches several files reloads the tree once.
const watchDebounce = 120 * time.Millisecond

// treeWatcher follows the project directories with fsnotify and signals
// debounced changes on events.
type treeWatcher struct {
	w      *fsnotify.Watcher
	events chan struct{}
	dirs   map[string]bool
}

// relevantEvent drops hidden paths: the tree skips dotfiles and .git churn,
// and git itself writes there on every command.
func relevantEvent(name string) bool {
	return !strings.Contains(name, string(filepath.Separator)+".")
}

// run forwards one signal per quiet period to events.
func (tw *treeWatcher) run() {
	defer close(tw.events)
	for {
		select {
		case ev, ok := <-tw.w.Events:
			if !ok {
				return
			}
			if !relevantEvent(ev.Name) {
				continue
			}
			tw.settle()
			select {
			case tw.events <- struct{}{}:
			default:
			}
		case _, ok := <-tw.w.Errors:
			if !ok {
				return
			}
		}
	}
}

// settle swallows events until the stream has been quiet for the debounce
// window.
func (tw *treeWatcher) settle() {
	for {
		select {
		case _, ok := <-tw.w.Events:
			if !ok {
				return
			}
		case <-time.After(watchDebounce):
			return
		}
	}
}

// add starts watching dirs that are not watched yet. A directory that has
// been removed fails to add, which is fine: its parent reports the change.
func (tw *treeWatcher) add(dirs []string) {
	if tw == nil || tw.w == nil {
		return
	}
	for _, dir := range dirs {
		if tw.dirs[dir] {
			continue
		}
		if err := tw.w.Add(dir); err == nil {
			tw.dirs[dir] = true
		}
	}
}

// close stops the watcher.
func (tw *treeWatcher) close() {
	if tw == nil || tw.w == nil {
		return
	}
	_ = tw.w.Close()
}

// closeWatch stops the project watcher, if one is running.
func (m Model) closeWatch() Model {
	m.watch.close()
	m.watch = nil
	return m
}

// treeWatchReadyMsg carries the started watcher back to the model.
type treeWatchReadyMsg struct {
	tw  *treeWatcher
	err error
}

// treeChangedMsg says the watched directories changed.
type treeChangedMsg struct{}

// startWatchCmd creates a watcher on dirs and keeps it running in the
// background.
func startWatchCmd(dirs []string) tea.Cmd {
	return func() tea.Msg {
		w, err := fsnotify.NewWatcher()
		if err != nil {
			return treeWatchReadyMsg{err: err}
		}
		tw := &treeWatcher{w: w, events: make(chan struct{}, 1), dirs: map[string]bool{}}
		tw.add(dirs)
		go tw.run()
		return treeWatchReadyMsg{tw: tw}
	}
}

// waitWatchCmd blocks until the watcher reports a change.
func waitWatchCmd(events <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		if _, ok := <-events; !ok {
			return nil
		}
		return treeChangedMsg{}
	}
}

// waitForWatch re-arms the watch command when a watcher is running.
func (m Model) waitForWatch() tea.Cmd {
	if m.watch == nil {
		return nil
	}
	return waitWatchCmd(m.watch.events)
}

// refreshTree re-reads the loaded directories and keeps the selected row, so
// a change elsewhere in the project does not move the cursor.
func (m Model) refreshTree() Model {
	if m.tree == nil {
		return m
	}
	var keep string
	if rows := m.tree.Rows(); m.fileCursor >= 0 && m.fileCursor < len(rows) {
		keep = rows[m.fileCursor].Rel
	}
	_ = m.tree.Refresh()
	rows := m.tree.Rows()
	m.fileCursor = 0
	if keep != "" {
		for i, r := range rows {
			if r.Rel == keep {
				m.fileCursor = i
				break
			}
		}
	}
	if n := len(rows); n > 0 {
		m.fileCursor = clamp(m.fileCursor, 0, n-1)
	}
	return m
}
