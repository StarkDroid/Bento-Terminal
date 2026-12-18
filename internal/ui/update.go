package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/StarkDroid/Bento-Terminal/internal/build"
	"github.com/StarkDroid/Bento-Terminal/internal/git"
	"github.com/StarkDroid/Bento-Terminal/internal/syntax"
	upd "github.com/StarkDroid/Bento-Terminal/internal/update"
)

// clickStamp remembers the last mouse press so a second press on the same cell
// can be told apart as a double click.
type clickStamp struct {
	at   time.Time
	x, y int
	pane Pane
}

// doubleClickWindow is how long two presses on the same cell still count as
// one double click.
const doubleClickWindow = 400 * time.Millisecond

// isDoubleClick reports whether a press at the same cell and pane repeats the
// previous one quickly enough to be a double click.
func (m Model) isDoubleClick(p Pane, x, y int) bool {
	c := m.lastClick
	return c.pane == p && c.x == x && c.y == y && !c.at.IsZero() && time.Since(c.at) < doubleClickWindow
}

// toggleExpand maximizes the focused pane or restores the dashboard.
func (m Model) toggleExpand() Model {
	m.expanded = !m.expanded
	m.termNote = ""
	return m.reflowPreview(false)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.termNote = ""
		return m.reflowPreview(false), nil
	case tea.KeyMsg:
		return m.onKey(msg)
	case tea.MouseMsg:
		return m.onMouse(msg)
	case updateCheckedMsg:
		return m.onUpdateChecked(msg)
	case binaryVersionMsg:
		return m.onBinaryVersion(msg)
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		if m.running {
			return m, cmd
		}
		return m, nil
	case treeLoadedMsg:
		m.tree = msg.tree
		m.treeReady = true
		if msg.err != nil {
			m.treeErr = msg.err.Error()
		}
		m.fileCursor = 0
		if m.watch == nil && msg.tree != nil {
			return m, startWatchCmd(msg.tree.LoadedDirs())
		}
		return m, nil
	case treeWatchReadyMsg:
		if msg.err != nil || msg.tw == nil {
			// Without a watcher the 3 s tick keeps the tree fresh.
			return m, nil
		}
		m.watch = msg.tw
		return m, waitWatchCmd(msg.tw.events)
	case treeChangedMsg:
		m = m.refreshTree()
		if m.watch != nil && m.tree != nil {
			m.watch.add(m.tree.LoadedDirs())
		}
		return m, tea.Batch(loadGitCmd(m.root), m.waitForWatch())
	case gitLoadedMsg:
		m = m.applyGit(msg.snap)
		m, cmd := m.refreshDiff()
		return m, cmd
	case diffLoadedMsg:
		if m.previewKind != previewDiff || m.previewDiffPath != msg.path {
			return m, nil
		}
		if msg.err != nil {
			m.previewRaw = msg.err.Error()
		} else {
			m.previewRaw = msg.body
		}
		return m.reflowPreview(false), nil
	case buildLoadedMsg:
		m.autoCmds = msg.result.Auto
		m.manualCmds = msg.result.Manual
		m.systems = msg.result.Systems
		m.buildReady = true
		return m.clampCmd(), nil
	case agentsDetectedMsg:
		return m.onAgentsDetected(msg.found), nil
	case aiEventMsg:
		return m.onAIEvent(msg)
	case filesListedMsg:
		m.finderLoading = false
		m.finderErr = ""
		if msg.err != nil {
			m.finderErr = msg.err.Error()
		} else {
			m.finderReady = true
			m.finderFiles = msg.files
		}
		if m.finderOpen {
			m = m.rankFinder()
		}
		return m, nil
	case runStartedMsg:
		return m.onStarted(msg)
	case runLineMsg:
		if msg.id != m.runID {
			return m, nil
		}
		return m.appendRun(msg.line), listenCmd(msg.id, msg.events)
	case runDoneMsg:
		return m.onDone(msg)
	case refreshMsg:
		m = m.refreshTree()
		return m, tea.Batch(loadGitCmd(m.root), refreshCmd())
	default:
		return m, nil
	}
}

func (m Model) onKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.updateOpen {
		return m.onUpdateKey(msg)
	}
	if m.restartOpen {
		return m.onRestartKey(msg)
	}
	if m.newFileOpen {
		return m.onNewFileKey(msg)
	}
	if m.fileOpOpen {
		return m.onFileOpKey(msg)
	}
	if m.finderOpen {
		return m.onFinderKey(msg)
	}
	if m.findOpen {
		return m.onFindKey(msg)
	}
	if m.recentOpen {
		return m.onRecentKey(msg)
	}
	// The ctrl+x chord jumps panes from anywhere, even while a text input or
	// an agent owns the keyboard. Alt+number stays as an alias.
	if !m.paletteOpen && !m.settingsOpen {
		if m.panePending {
			m.panePending = false
			if a, ok := paneDigit(msg); ok {
				return m.runAction(a.id)
			}
			if msg.Type == tea.KeyEsc {
				return m, nil
			}
		}
		if msg.Type == tea.KeyCtrlX {
			m.panePending = true
			return m, nil
		}
		if a, ok := altPaneJump(msg); ok {
			return m.runAction(a.id)
		}
	}
	// A running agent owns its panel's keys, but Bento keeps the keys that
	// leave the panel: tab, shift+tab, ctrl+z, and ctrl+a.
	if m.aiSession != nil && m.focus == PaneAI && !m.paletteOpen && !m.settingsOpen {
		if key.Matches(msg, m.keys.Next) {
			m.focus = m.nextPane(1)
			return m.reflowPreview(false), nil
		}
		if key.Matches(msg, m.keys.Prev) {
			m.focus = m.nextPane(-1)
			return m.reflowPreview(false), nil
		}
		if key.Matches(msg, m.keys.ToggleAI) {
			return m.toggleAI()
		}
		if key.Matches(msg, m.keys.Expand) {
			return m.toggleExpand(), nil
		}
		return m.onAISessionKey(msg)
	}
	if m.previewEditing {
		return m.onEditorKey(msg)
	}
	if !m.paletteOpen && !m.settingsOpen && m.focus == PaneTerminal {
		return m.onTerminalKey(msg)
	}
	if key.Matches(msg, m.keys.Quit) {
		m = m.stopRun().closeAISession().closeWatch()
		m.SaveState()
		return m, tea.Quit
	}
	if m.settingsOpen {
		if key.Matches(msg, m.keys.Close, m.keys.Settings) {
			m.settingsOpen = false
			return m, nil
		}
		if m.updateAvailable() && key.Matches(msg, m.keys.Update) {
			return m.startUpdate()
		}
		return m, nil
	}
	if m.paletteOpen {
		return m.onPaletteKey(msg)
	}
	if m.previewKind != previewNone && key.Matches(msg, m.keys.Close) &&
		(m.previewKind != previewFile || m.focus == PaneMain) {
		return m.closePreview(), nil
	}
	if key.Matches(msg, m.keys.Help) {
		return m.openPalette(), nil
	}
	for _, a := range m.actions() {
		if key.Matches(msg, a.binding) {
			return m.runAction(a.id)
		}
	}
	return m, nil
}

// onMouse focuses a pane on click and lets the pointer move the selection, fold
// a block, or scroll a list.
func (m Model) onMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.updateOpen {
		return m.onUpdateMouse(msg)
	}
	if m.restartOpen {
		return m.onRestartMouse(msg)
	}
	if m.settingsOpen {
		return m.settingsClick(msg)
	}
	if m.paletteOpen || m.newFileOpen || m.fileOpOpen || m.finderOpen || m.findOpen || m.recentOpen {
		return m, nil
	}
	lay := m.layout()
	if !lay.OK {
		return m, nil
	}
	pane, ok := paneAt(lay, msg.X, msg.Y, m.aiOpen)
	if !ok {
		return m, nil
	}
	if msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress {
		double := m.isDoubleClick(pane, msg.X, msg.Y)
		m.lastClick = clickStamp{at: time.Now(), x: msg.X, y: msg.Y, pane: pane}
		if double && (msg.Y == lay.bodyTop(pane)-1 || msg.Y == lay.paneTop(pane)) {
			m.focus = pane
			return m.toggleExpand(), nil
		}
		// A double click inside a pane body picks the word under the pointer.
		if double && msg.Y >= lay.bodyTop(pane) {
			switch {
			case pane == PaneTerminal:
				return m.termSelectWord(msg.X, msg.Y, lay), nil
			case pane == PaneAI && m.aiSession != nil:
				return m.aiSelectWord(msg.X, msg.Y, lay), nil
			}
		}
	}
	// A drag in the terminal output selects text; release copies it.
	if m.termDrag {
		switch msg.Action {
		case tea.MouseActionMotion:
			return m.termSelectExtend(msg.X, msg.Y, lay), nil
		case tea.MouseActionRelease:
			return m.termSelectFinish(), nil
		}
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if msg.Action == tea.MouseActionPress {
			if pane == PaneAI && m.aiSession != nil {
				return m.aiWheel(-3, msg.X, msg.Y)
			}
			return m.wheel(pane, -3), nil
		}
	case tea.MouseButtonWheelDown:
		if msg.Action == tea.MouseActionPress {
			if pane == PaneAI && m.aiSession != nil {
				return m.aiWheel(3, msg.X, msg.Y)
			}
			return m.wheel(pane, 3), nil
		}
	case tea.MouseButtonLeft:
		if pane == PaneAI && m.aiSession != nil {
			return m.aiMouse(msg, lay)
		}
		if msg.Action == tea.MouseActionPress {
			if pane == PaneTerminal && msg.Y >= lay.bodyTop(PaneTerminal) {
				return m.termSelectStart(msg.X, msg.Y, lay), nil
			}
			return m.click(pane, msg.X, msg.Y, lay)
		}
	}
	return m, nil
}

func (m Model) click(pane Pane, x, y int, lay layout) (tea.Model, tea.Cmd) {
	previewW := lay.Main.W
	if m.aiOpen {
		previewW, _ = lay.MainSplit()
	}
	left := lay.paneLeft(pane)
	top := lay.bodyTop(pane)
	if pane == PaneMain && y == top-1 && m.previewKind == previewFile && !m.previewEditing && m.newFileTabAt(x-1, previewW-2) {
		return m.openNewFile(), nil
	}
	if pane == PaneHistory && y == top-1 {
		if tab, ok := historyTabAt(x - (left + 1)); ok {
			m.focus = PaneHistory
			m.historyTab = tab
			return m.reflowPreview(false), nil
		}
	}
	if pane == PaneBuild && y == top-1 {
		if b := lay.paneBox(PaneBuild); x >= left && x < left+b.W {
			if tab, ok := m.buildTabAt(x - (left + 1)); ok {
				m.focus = PaneBuild
				m.buildTab = tab
				return m.syncSizes(), nil
			}
		}
	}
	if pane == PaneTerminal && y == top-1 {
		if index, plus, ok := m.terminalTabAt(x - (left + 1)); ok {
			if plus {
				return m.newTerminalTab()
			}
			return m.switchTerminalTab(index), nil
		}
	}
	m.focus = pane
	m = m.reflowPreview(false)
	switch pane {
	case PaneMain:
		if m.previewKind != previewFile || m.previewEditing {
			return m, nil
		}
		row := y - top + m.preview.YOffset
		if row < 0 || row >= len(m.previewRows) {
			return m, nil
		}
		line := m.previewRows[row].line
		m.previewCursor = line
		m.previewCol = 0
		if block, ok := syntax.BlockAt(m.previewBlocks, line); ok && block.Start == line {
			m.previewFolds[line] = !m.previewFolds[line]
		}
		return m.reflowPreview(false), nil
	case PaneFiles:
		rows := m.tree.Rows()
		row := y - top + m.fileWindow(len(rows), m.fileBodyHeight())
		if row < 0 || row >= len(rows) {
			return m, nil
		}
		m.fileCursor = row
		if rows[row].IsDir {
			m.tree.Toggle(row)
			return m, nil
		}
		return m.openSelection()
	case PaneHistory:
		if m.historyTab == histTabChanges {
			row := y - top + m.changeScroll
			if row < 0 || row >= len(m.gitSnap.Status.Files) {
				return m, nil
			}
			m.changeCursor = row
			return m.openChange()
		}
		row := y - top + m.commitScroll
		if row < 0 || row >= len(m.gitSnap.Commits) {
			return m, nil
		}
		m.commitCursor = row
		return m.openCommit()
	case PaneBuild:
		if m.buildTab != buildTabCommands {
			return m, nil
		}
		row := y - top + m.cmdScroll
		if row < 0 || row >= len(m.commands()) {
			return m, nil
		}
		m.cmdCursor = row
	case PaneAI:
		row := y - top + m.aiScroll
		if row < 0 || row >= len(m.aiRows()) {
			return m, nil
		}
		m.aiCursor = row
	}
	return m, nil
}

// newFileTabAt reports whether an inner title cell lands on the new-file tab.
// The tab sits directly after the file tab, so its range depends on the name.
// A long name can push the tab past the right edge; the clipped part is dead.
func (m Model) newFileTabAt(rel, width int) bool {
	start := m.fileTab(false).width
	end := start + m.newFileTab(false).width
	if end > width {
		end = width
	}
	return rel >= start && rel < end
}

// historyTabAt maps an inner title cell to a history tab. Tabs are drawn as
// " ⎇ " then " History " and " Changes ".
func historyTabAt(rel int) (historyTab, bool) {
	switch {
	case rel >= 3 && rel < 12:
		return histTabCommits, true
	case rel >= 13 && rel < 22:
		return histTabChanges, true
	}
	return 0, false
}

func (m Model) wheel(pane Pane, delta int) Model {
	m.focus = pane
	m = m.reflowPreview(false)
	switch pane {
	case PaneMain:
		m = m.syncSizes()
		if delta > 0 {
			m.preview.ScrollDown(delta)
		} else {
			m.preview.ScrollUp(-delta)
		}
	case PaneFiles:
		if m.tree != nil {
			// The tree and history move their selection rather than a
			// viewport, so the wheel is inverted to match the panes that
			// scroll content.
			m = m.moveFile(-delta)
		}
	case PaneHistory:
		m = m.moveHistory(-delta)
	case PaneBuild:
		if m.buildTab == buildTabOutput {
			m = m.scrollOutput(delta)
		} else {
			m = m.moveCmd(delta)
		}
	case PaneTerminal:
		m = m.scrollTerminal(delta)
	case PaneAI:
		m = m.moveAI(delta)
	}
	return m
}

func (m Model) openSelection() (tea.Model, tea.Cmd) {
	if m.tree == nil {
		return m, nil
	}
	rows := m.tree.Rows()
	if m.fileCursor < 0 || m.fileCursor >= len(rows) {
		return m, nil
	}
	row := rows[m.fileCursor]
	if row.IsDir {
		m.tree.Toggle(m.fileCursor)
		return m, nil
	}
	return m.openFile(row.Rel, row.Name), nil
}

func (m Model) openCommit() (tea.Model, tea.Cmd) {
	if !m.gitSnap.Repo || m.commitCursor < 0 || m.commitCursor >= len(m.gitSnap.Commits) {
		return m, nil
	}
	c := m.gitSnap.Commits[m.commitCursor]
	body, err := git.Show(m.root, c.Hash)
	m.previewKind = previewCommit
	m.previewTitle = c.Hash
	m.previewPath = ""
	m = m.resetPreviewState()
	if err != nil {
		m.previewRaw = err.Error()
	} else if strings.TrimSpace(body) == "" {
		m.previewRaw = c.Subject
	} else {
		m.previewRaw = body
	}
	m.preview.GotoTop()
	return m.reflowPreview(true), nil
}

// openChange previews the patch for the selected working-tree change.
func (m Model) openChange() (tea.Model, tea.Cmd) {
	files := m.gitSnap.Status.Files
	if !m.gitSnap.Repo || m.changeCursor < 0 || m.changeCursor >= len(files) {
		return m, nil
	}
	f := files[m.changeCursor]
	body, err := git.Diff(m.root, f)
	m.previewKind = previewDiff
	m.previewTitle = f.Path
	m.previewPath = ""
	m = m.resetPreviewState()
	m.previewDiffPath = f.Path
	if err != nil {
		m.previewRaw = err.Error()
	} else {
		m.previewRaw = body
	}
	m.preview.GotoTop()
	return m.reflowPreview(true), nil
}

// resetPreviewState clears the editor and language fields when a commit or a
// patch replaces a file in the preview.
func (m Model) resetPreviewState() Model {
	m.previewNumbered = false
	m.previewDiffPath = ""
	m.previewLang = syntax.Language{}
	m.previewSyntax = false
	m.previewEditing = false
	m.previewEditLines = nil
	m.previewDirty = false
	m.previewSaved = false
	m.previewSaveErr = false
	m.previewCursor = 0
	m.previewCol = 0
	m.previewFolds = map[int]bool{}
	m.previewBlocks = nil
	m.previewSpans = nil
	m.previewRows = nil
	m.previewVisible = nil
	return m
}

// closePreview drops the open file, commit, or patch from Main and returns to
// the home view.
func (m Model) closePreview() Model {
	m.previewKind = previewNone
	m.previewTitle = ""
	m.previewPath = ""
	m.previewRaw = ""
	m.previewLines = nil
	m.previewRows = nil
	m.previewVisible = nil
	m.preview.SetContent("")
	m = m.resetPreviewState()
	m = m.reflowPreview(true)
	m.SaveState()
	return m
}

// openHistorySelection opens a commit or a patch depending on the visible tab.
func (m Model) openHistorySelection() (tea.Model, tea.Cmd) {
	if m.historyTab == histTabChanges {
		return m.openChange()
	}
	return m.openCommit()
}

// switchHistoryTab flips between commits and changes; the direction is kept so
// the two tab keys stay symmetric.
func (m Model) switchHistoryTab(delta int) Model {
	if delta == 0 {
		return m
	}
	if m.historyTab == histTabCommits {
		m.historyTab = histTabChanges
	} else {
		m.historyTab = histTabCommits
	}
	return m
}

// moveHistory moves the cursor of the visible history tab.
func (m Model) moveHistory(delta int) Model {
	if m.historyTab == histTabChanges {
		return m.moveChange(delta)
	}
	return m.moveCommit(delta)
}

func (m Model) moveChange(delta int) Model {
	n := len(m.gitSnap.Status.Files)
	if n == 0 {
		m.changeCursor = 0
		return m
	}
	m.changeCursor = clamp(m.changeCursor+delta, 0, n-1)
	m.changeScroll = ensure(m.changeCursor, m.changeScroll, m.historyPage())
	return m
}

func (m Model) prepareBlocks() Model {
	m.previewBlocks = nil
	if !m.previewNumbered {
		return m
	}
	m.previewBlocks = syntax.Outline(m.previewLang, m.sourceLines())
	return m
}

func (m Model) movePreview(delta int) Model {
	if m.previewKind == previewCommit || m.previewKind == previewDiff {
		m = m.syncSizes()
		if delta > 0 {
			m.preview.ScrollDown(delta)
		} else {
			m.preview.ScrollUp(-delta)
		}
		return m
	}
	if m.previewKind != previewFile || len(m.previewVisible) == 0 {
		return m
	}
	pos := m.previewVisiblePos()
	next := clamp(pos+delta, 0, len(m.previewVisible)-1)
	if next == pos {
		return m
	}
	m.previewCursor = m.previewVisible[next]
	m = m.clampPreviewCol()
	m = m.reflowPreview(false)
	return m.scrollPreview()
}

// movePreviewCol moves the caret one character, wrapping at the ends of
// visible lines so arrow keys feel like a code editor.
func (m Model) movePreviewCol(delta int) Model {
	if m.previewKind != previewFile || len(m.previewVisible) == 0 {
		return m
	}
	lines := m.sourceLines()
	if m.previewCursor < 0 || m.previewCursor >= len(lines) {
		return m
	}
	pos := m.previewVisiblePos()
	n := len([]rune(lines[m.previewCursor]))
	col := clamp(m.previewCol, 0, n)
	switch {
	case delta < 0 && col == 0:
		if pos == 0 {
			return m
		}
		pos--
		m.previewCursor = m.previewVisible[pos]
		m.previewCol = len([]rune(lines[m.previewCursor]))
	case delta > 0 && col == n:
		if pos >= len(m.previewVisible)-1 {
			return m
		}
		pos++
		m.previewCursor = m.previewVisible[pos]
		m.previewCol = 0
	default:
		m.previewCol = clamp(col+delta, 0, n)
	}
	m = m.reflowPreview(false)
	return m.scrollPreview()
}

func (m Model) previewVisiblePos() int {
	pos := 0
	for i, line := range m.previewVisible {
		if line <= m.previewCursor {
			pos = i
		}
	}
	return pos
}

func (m Model) clampPreviewCol() Model {
	lines := m.sourceLines()
	if m.previewCursor < 0 || m.previewCursor >= len(lines) {
		m.previewCol = 0
		return m
	}
	m.previewCol = clamp(m.previewCol, 0, len([]rune(lines[m.previewCursor])))
	return m
}

func (m Model) scrollPreview() Model {
	m = m.syncSizes()
	row := -1
	for i, r := range m.previewRows {
		if r.line == m.previewCursor {
			row = i
			break
		}
	}
	if row < 0 {
		return m
	}
	m.preview.SetYOffset(ensure(row, m.preview.YOffset, m.preview.Height))
	return m
}

func (m Model) setFold(collapse bool) Model {
	if m.previewKind != previewFile {
		return m
	}
	block, ok := syntax.BlockAt(m.previewBlocks, m.previewCursor)
	if !ok {
		return m
	}
	if m.previewFolds == nil {
		m.previewFolds = map[int]bool{}
	}
	if collapse {
		m.previewFolds[block.Start] = true
	} else {
		delete(m.previewFolds, block.Start)
	}
	m.previewCursor = block.Start
	m.previewCol = 0
	m = m.reflowPreview(false)
	return m.scrollPreview()
}

func (m Model) toggleFold() Model {
	block, ok := syntax.BlockAt(m.previewBlocks, m.previewCursor)
	if !ok {
		return m
	}
	return m.setFold(!m.previewFolds[block.Start])
}

func (m Model) toggleSyntax() Model {
	if m.previewKind != previewFile || !m.previewNumbered || !m.previewLang.Detected() {
		return m
	}
	m.previewSyntax = !m.previewSyntax
	m = m.refreshSpans()
	return m.reflowPreview(false)
}

func (m Model) moveFile(delta int) Model {
	n := 0
	if m.tree != nil {
		n = len(m.tree.Rows())
	}
	if n == 0 {
		m.fileCursor = 0
		return m
	}
	m.fileCursor = clamp(m.fileCursor+delta, 0, n-1)
	return m
}

// fileBodyHeight is the number of visible rows in the files list.
func (m Model) fileBodyHeight() int {
	h := m.layout().paneBox(PaneFiles).H - 4
	if h < 0 {
		h = 0
	}
	return h
}

// fileWindow is the first visible row of the files list. The selection stays
// near the middle of the pane, so a deep tree keeps its context in view.
func (m Model) fileWindow(rows, height int) int {
	if height < 1 || rows <= height {
		return 0
	}
	return clamp(m.fileCursor-height/2, 0, rows-height)
}

func (m Model) moveCommit(delta int) Model {
	n := len(m.gitSnap.Commits)
	if n == 0 {
		m.commitCursor = 0
		return m
	}
	m.commitCursor = clamp(m.commitCursor+delta, 0, n-1)
	m.commitScroll = ensure(m.commitCursor, m.commitScroll, m.historyPage())
	return m
}

func (m Model) switchBuildTab(delta int) Model {
	if delta == 0 {
		return m
	}
	if m.buildTab == buildTabCommands {
		m.buildTab = buildTabOutput
	} else {
		m.buildTab = buildTabCommands
	}
	return m.syncSizes()
}

func (m Model) moveCmd(delta int) Model {
	n := len(m.commands())
	if n == 0 {
		m.cmdCursor = 0
		return m
	}
	m.cmdCursor = clamp(m.cmdCursor+delta, 0, n-1)
	m.cmdScroll = ensure(m.cmdCursor, m.cmdScroll, m.commandPage())
	return m
}

func (m Model) commands() []build.Command {
	if m.mode == build.ModeManual {
		return m.manualCmds
	}
	return m.autoCmds
}

func (m Model) toggleMode() Model {
	if m.mode == build.ModeAuto {
		m.mode = build.ModeManual
	} else {
		m.mode = build.ModeAuto
	}
	m.cmdCursor = 0
	m.cmdScroll = 0
	return m.clampCmd()
}

func (m Model) clampCmd() Model {
	n := len(m.commands())
	if n == 0 {
		m.cmdCursor = 0
		return m
	}
	m.cmdCursor = clamp(m.cmdCursor, 0, n-1)
	m.cmdScroll = ensure(m.cmdCursor, m.cmdScroll, m.commandPage())
	return m
}

func (m Model) launch(c build.Command) (tea.Model, tea.Cmd) {
	m = m.stopRun()
	m.cancelRequested = false
	m.runID++
	id := m.runID
	m.running = true
	m.runTarget = targetBuild
	m.buildState = stateRunning
	m.follow = true
	copied := c
	m.last = &copied
	m.outLines = nil
	m.outScroll = 0
	m.buildTab = buildTabOutput
	m = m.appendRun("$ " + c.Name)
	m = m.syncSizes()
	return m, tea.Batch(startCmd(id, m.root, c), m.spinner.Tick)
}

func (m Model) rerun() (tea.Model, tea.Cmd) {
	if m.last == nil {
		return m, nil
	}
	return m.launch(*m.last)
}

func (m Model) stopRun() Model {
	if m.cancel == nil {
		return m
	}
	m.cancelRequested = true
	cancel := m.cancel
	m.cancel = nil
	cancel()
	return m
}

func (m Model) onStarted(msg runStartedMsg) (tea.Model, tea.Cmd) {
	if msg.id != m.runID {
		if msg.cancel != nil {
			msg.cancel()
		}
		return m, nil
	}
	if msg.err != nil {
		m.running = false
		m = m.setRunState(stateFailed)
		m.cancel = nil
		m = m.appendRun("✗ " + msg.err.Error())
		return m.updateStartFailed(), nil
	}
	m.cancel = msg.cancel
	m.running = true
	if msg.events == nil {
		m.running = false
		m = m.setRunState(stateFailed)
		return m.updateStartFailed(), nil
	}
	return m, listenCmd(msg.id, msg.events)
}

func (m Model) onDone(msg runDoneMsg) (tea.Model, tea.Cmd) {
	if msg.id != m.runID {
		return m, nil
	}
	m.running = false
	m.cancel = nil
	switch {
	case m.cancelRequested:
		m = m.setRunState(stateCanceled)
		m = m.appendRun("✗ cancelled")
	case msg.err == nil:
		m = m.setRunState(stateOK)
		// The terminal already shows the command's output; a done marker
		// there would only add noise after every run.
		if m.runTarget != targetTerminal {
			m = m.appendRun("✓ done")
		}
	default:
		m = m.setRunState(stateFailed)
		m = m.appendRun("✗ " + msg.err.Error())
	}
	if m.runTarget == targetTerminal && m.updateRunning {
		m.updateRunning = false
		switch {
		case m.cancelRequested:
			m = m.appendTerm("✗ Update cancelled.")
		case msg.err != nil:
			m = m.appendTerm("✗ Update failed. Run the command manually in the terminal.")
		default:
			// The command exited zero; confirm the binary on disk actually
			// changed before offering a restart.
			m.updateVerifying = true
			return m, checkBinaryVersionCmd(upd.LaunchPath())
		}
	}
	if m.runTarget == targetAI {
		return m, detectAgentsCmd()
	}
	return m, nil
}

// maxOutLines bounds the build output scrollback.
const maxOutLines = 4000

func (m Model) appendOut(line string) Model {
	clean := sanitizeLine(line)
	if line != "" && clean == "" {
		// The command wrote nothing but control sequences.
		return m
	}
	m.outLines = append(m.outLines, clean)
	if len(m.outLines) > maxOutLines {
		drop := len(m.outLines) - maxOutLines
		m.outLines = m.outLines[drop:]
		if !m.follow {
			m.outScroll = max(0, m.outScroll-drop)
		}
	}
	return m
}

// outOffset is the first visible build output row.
func (m Model) outOffset(rows, height int) int {
	maxOffset := max(0, rows-height)
	if m.follow {
		return maxOffset
	}
	return clamp(m.outScroll, 0, maxOffset)
}

// refreshDiff reloads an open patch after the git snapshot changes, so the
// diff keeps following edits made while it is on screen. When the path is no
// longer modified it falls back to the same empty state git.Diff uses.
func (m Model) refreshDiff() (Model, tea.Cmd) {
	if m.previewKind != previewDiff || m.previewDiffPath == "" {
		return m, nil
	}
	for _, f := range m.gitSnap.Status.Files {
		if f.Path == m.previewDiffPath {
			return m, loadDiffCmd(m.root, f)
		}
	}
	m.previewRaw = "(no changes to show)"
	return m.reflowPreview(false), nil
}

func (m Model) applyGit(snap git.Snapshot) Model {
	var keep string
	if m.commitCursor >= 0 && m.commitCursor < len(m.gitSnap.Commits) {
		keep = m.gitSnap.Commits[m.commitCursor].Hash
	}
	var keepChange string
	if m.changeCursor >= 0 && m.changeCursor < len(m.gitSnap.Status.Files) {
		keepChange = m.gitSnap.Status.Files[m.changeCursor].Path
	}
	m.gitSnap = snap
	m.gitReady = true
	m.commitCursor = 0
	if keep != "" {
		for i, c := range snap.Commits {
			if c.Hash == keep {
				m.commitCursor = i
				break
			}
		}
	}
	if n := len(snap.Commits); n > 0 {
		m.commitCursor = clamp(m.commitCursor, 0, n-1)
	}
	m.commitScroll = ensure(m.commitCursor, m.commitScroll, m.historyPage())
	m.changeCursor = 0
	if keepChange != "" {
		for i, f := range snap.Status.Files {
			if f.Path == keepChange {
				m.changeCursor = i
				break
			}
		}
	}
	if n := len(snap.Status.Files); n > 0 {
		m.changeCursor = clamp(m.changeCursor, 0, n-1)
	}
	m.changeScroll = ensure(m.changeCursor, m.changeScroll, m.historyPage())
	return m
}

func (m Model) syncSizes() Model {
	lay := m.layout()
	if !lay.OK {
		return m
	}
	mainBox := lay.paneBox(PaneMain)
	buildBox := lay.paneBox(PaneBuild)
	if mainBox.W < 3 {
		mainBox = lay.Main
	}
	if buildBox.W < 3 {
		buildBox = lay.Build
	}
	previewW := mainBox.W
	if m.aiOpen {
		previewW, _ = lay.MainSplit()
	}
	m.preview.Width = previewW - 2
	m.preview.Height = mainBox.H - 4
	if m.preview.Width < 1 {
		m.preview.Width = 1
	}
	if m.preview.Height < 1 {
		m.preview.Height = 1
	}
	if m.restoreScrollSet {
		m.preview.SetYOffset(m.restoreScroll)
		m.restoreScrollSet = false
	}
	if m.aiSession != nil && (!lay.Expanded || lay.Expand == PaneAI) {
		w, h := m.aiSessionSize()
		if w != m.aiCols || h != m.aiScreenH {
			_ = m.aiSession.Resize(w, h)
			m.aiCols, m.aiScreenH = w, h
		}
	}
	return m
}

func (m Model) reflowPreview(reset bool) Model {
	m = m.syncSizes()
	y := m.preview.YOffset
	switch {
	case m.previewKind == previewNone:
		m.previewLines = nil
		m.previewRows = nil
		m.previewVisible = nil
		m.preview.SetContent("")
	case m.previewNumbered:
		m.previewRows, m.previewVisible = m.buildCode()
		m.previewLines = make([]string, len(m.previewRows))
		for i, row := range m.previewRows {
			m.previewLines[i] = row.text
		}
		m.preview.SetContent(strings.Join(m.previewLines, "\n"))
	default:
		if m.previewKind == previewDiff {
			m.previewLines = diffLines(m.previewRaw, m.preview.Width)
		} else {
			m.previewLines = wrappedLines(m.previewRaw, m.preview.Width)
		}
		m.previewRows = nil
		m.previewVisible = nil
		m.preview.SetContent(strings.Join(m.previewLines, "\n"))
	}
	if reset {
		m.preview.GotoTop()
	} else {
		m.preview.SetYOffset(y)
	}
	return m
}

func (m Model) filePage() int {
	h := m.layout().paneBox(PaneFiles).H - 4
	if h < 1 {
		return 1
	}
	return h
}

func (m Model) historyPage() int {
	h := m.layout().paneBox(PaneHistory).H - 4
	if h < 1 {
		return 1
	}
	return h
}

func (m Model) commandPage() int {
	h := m.layout().paneBox(PaneBuild).H - 4
	if h < 1 {
		return 1
	}
	return h
}

func (m Model) previewPage() int {
	h := m.layout().paneBox(PaneMain).H - 4
	if h < 1 {
		return 1
	}
	return h
}

func (m Model) outputPage() int {
	h := m.layout().paneBox(PaneBuild).H - 4
	if h < 1 {
		return 1
	}
	return h
}

func (m Model) scrollOutput(delta int) Model {
	page := m.outputPage()
	rows := len(m.outLines)
	maxOffset := max(0, rows-page)
	m.outScroll = clamp(m.outOffset(rows, page)+delta, 0, maxOffset)
	m.follow = m.outScroll >= maxOffset
	return m
}
