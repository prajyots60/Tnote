package app

import (
	"fmt"

	"github.com/prajyots60/tnote/internal/ui"
)

func (m Model) View() string {
	header := ui.HeaderStyle.Render("Welcome to Tnote 📝")
	help := ui.HelpStyle.Render("Ctrl+N: New | Ctrl+S: Save | Ctrl+L: List | Ctrl+D: Delete | Esc: Back")

	body := ""
	if m.ShowTitle {
		body = m.TitleInput.View()
	} else if m.CurrentFile != nil {
		body = m.TextArea.View()
	} else if m.ShowList {
		body = ui.DocStyle.Render(m.NoteList.View())
	}

	return fmt.Sprintf("\n%s\n\n%s\n\n%s", header, body, help)
}
