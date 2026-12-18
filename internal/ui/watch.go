package ui

import (
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fsnotify/fsnotify"
)

const watchDebounce = 120 * time.Millisecond

type treeWatcher struct {
	w      *fsnotify.Watcher
	events chan struct{}
	dirs   map[string]bool
}

func relevantEvent(name string) bool {
	return !strings.Contains(name, string(filepath.Separator)+".")
}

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

func (tw *treeWatcher) close() {
	if tw == nil || tw.w == nil {
		return
	}
	_ = tw.w.Close()
}

func (m Model) closeWatch() Model {
	m.watch.close()
	m.watch = nil
	return m
}

type treeWatchReadyMsg struct {
	tw  *treeWatcher
	err error
}

type treeChangedMsg struct{}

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

func waitWatchCmd(events <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		if _, ok := <-events; !ok {
			return nil
		}
		return treeChangedMsg{}
	}
}

func (m Model) waitForWatch() tea.Cmd {
	if m.watch == nil {
		return nil
	}
	return waitWatchCmd(m.watch.events)
}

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
