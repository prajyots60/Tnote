package app

import (
	"log"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/prajyots60/tnote/internal/config"
	"github.com/prajyots60/tnote/internal/notes"
	"github.com/prajyots60/tnote/internal/ui"
)

func (m Model) Init() tea.Cmd {
	return nil
}

func InitialModel() Model {
	if err := config.InitPaths(); err != nil {
		log.Fatal(err)
	}
	if err := notes.InitVault(); err != nil {
		log.Fatal(err)
	}

	ti := textinput.New()
	ti.Placeholder = "Give your note a title..."
	ti.Cursor.Style = ui.CursorStyle
	ti.Width = 50

	ta := textarea.New()
	ta.Placeholder = "Start writing..."

	l := list.New(notes.ListNotes(), list.NewDefaultDelegate(), 0, 0)
	l.Title = "My Notes 📒"

	return Model{
		TitleInput: ti,
		TextArea:   ta,
		NoteList:   l,
	}
}
