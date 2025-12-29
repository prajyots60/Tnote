package app

import (
	"os"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
)

type Model struct {
	TitleInput  textinput.Model
	TextArea    textarea.Model
	NoteList    list.Model
	CurrentFile *os.File
	ShowList    bool
	ShowTitle   bool
	Width       int
	Height      int
}

func (m *Model) focusTitle() {
	m.TitleInput.Focus()
	m.TextArea.Blur()
}

func (m *Model) focusEditor() {
	m.TextArea.Focus()
	m.TitleInput.Blur()
}
