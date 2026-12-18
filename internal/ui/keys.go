package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Next      key.Binding
	Prev      key.Binding
	Expand    key.Binding
	Up        key.Binding
	Down      key.Binding
	Left      key.Binding
	Right     key.Binding
	PageUp    key.Binding
	PageDown  key.Binding
	Enter     key.Binding
	Mode      key.Binding
	Rerun     key.Binding
	Cancel    key.Binding
	Syntax    key.Binding
	Fold      key.Binding
	Unfold    key.Binding
	Edit      key.Binding
	New       key.Binding
	Save      key.Binding
	FindFile  key.Binding
	FindText  key.Binding
	Recent    key.Binding
	ToggleAI  key.Binding
	Detach    key.Binding
	Interrupt key.Binding
	Settings  key.Binding
	Update    key.Binding
	NewTerm   key.Binding
	CloseTab  key.Binding
	NextTerm  key.Binding
	PrevTerm  key.Binding
	SendToAI  key.Binding
	Rename    key.Binding
	Delete    key.Binding
	Copy      key.Binding
	Move      key.Binding
	Help      key.Binding
	Close     key.Binding
	Quit      key.Binding
}

func newKeys() keyMap {
	return keyMap{
		Next:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next pane")),
		Prev:      key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous pane")),
		Expand:    key.NewBinding(key.WithKeys("ctrl+z"), key.WithHelp("ctrl+z", "expand pane")),
		Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "move up")),
		Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "move down")),
		Left:      key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "left")),
		Right:     key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "right")),
		PageUp:    key.NewBinding(key.WithKeys("pgup"), key.WithHelp("pgup", "page up")),
		PageDown:  key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("pgdown", "page down")),
		Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open or run")),
		Mode:      key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "auto or manual")),
		Rerun:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "rerun")),
		Cancel:    key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "cancel run")),
		Syntax:    key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "highlight")),
		Fold:      key.NewBinding(key.WithKeys("["), key.WithHelp("[", "fold")),
		Unfold:    key.NewBinding(key.WithKeys("]"), key.WithHelp("]", "unfold")),
		Edit:      key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		New:       key.NewBinding(key.WithKeys("n", "+"), key.WithHelp("n/+", "new file")),
		Save:      key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "save")),
		FindFile:  key.NewBinding(key.WithKeys("ctrl+p"), key.WithHelp("ctrl+p", "find file")),
		FindText:  key.NewBinding(key.WithKeys("ctrl+f"), key.WithHelp("ctrl+f", "find in file")),
		Recent:    key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("ctrl+r", "recent projects")),
		ToggleAI:  key.NewBinding(key.WithKeys("ctrl+a"), key.WithHelp("ctrl+a", "AI panel")),
		Detach:    key.NewBinding(key.WithKeys("ctrl+\\"), key.WithHelp("ctrl+\\", "detach")),
		Interrupt: key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "stop")),
		Settings:  key.NewBinding(key.WithKeys(","), key.WithHelp(",", "settings")),
		Update:    key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "update")),
		NewTerm:   key.NewBinding(key.WithKeys("ctrl+t"), key.WithHelp("ctrl+t", "new shell")),
		CloseTab:  key.NewBinding(key.WithKeys("ctrl+w"), key.WithHelp("ctrl+w", "close shell")),
		NextTerm:  key.NewBinding(key.WithKeys("ctrl+right", "ctrl+n"), key.WithHelp("ctrl+→/n", "next shell")),
		PrevTerm:  key.NewBinding(key.WithKeys("ctrl+left", "ctrl+p"), key.WithHelp("ctrl+←/p", "previous shell")),
		SendToAI:  key.NewBinding(key.WithKeys("ctrl+g"), key.WithHelp("ctrl+g", "send to AI")),
		Rename:    key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "rename")),
		Delete:    key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		Copy:      key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "copy")),
		Move:      key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "move")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "commands")),
		Close:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close commands")),
		Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}
