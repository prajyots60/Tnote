package app

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/prajyots60/tnote/internal/config"
	"github.com/prajyots60/tnote/internal/notes"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

		listWidth := msg.Width - 4
		listHeight := msg.Height - 8

		if listWidth < 0 {
			listWidth = 0
		}
		if listHeight < 0 {
			listHeight = 0
		}

		m.NoteList.SetSize(listWidth, listHeight)
		m.TextArea.SetWidth(msg.Width - 4)
		m.TextArea.SetHeight(msg.Height - 8)

		return m, nil

	case tea.KeyMsg:
		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "ctrl+n":
			m.ShowTitle = true
			m.ShowList = false
			m.focusTitle()
			return m, nil

		case "ctrl+s":
			if m.CurrentFile == nil {
				return m, nil
			}

			if err := m.CurrentFile.Truncate(0); err != nil {
				log.Println(err)
				return m, nil
			}
			if _, err := m.CurrentFile.Seek(0, 0); err != nil {
				log.Println(err)
				return m, nil
			}

			_, err := m.CurrentFile.WriteString(m.TextArea.Value())
			if err != nil {
				log.Println(err)
			}

			m.CurrentFile.Close()
			m.CurrentFile = nil
			m.TextArea.SetValue("")

			return m, nil

		case "ctrl+l":
			m.NoteList.SetItems(notes.ListNotes())
			m.ShowList = true
			return m, nil

		case "ctrl+d":
			if !m.ShowList {
				return m, nil
			}

			item, ok := m.NoteList.SelectedItem().(notes.NoteItem)
			if !ok {
				return m, nil
			}

			if m.CurrentFile != nil && m.CurrentFile.Name() == item.Path {
				m.CurrentFile.Close()
				m.CurrentFile = nil
				m.TextArea.SetValue("")
			}

			if err := os.Remove(item.Path); err != nil {
				log.Println(err)
				return m, nil
			}

			m.NoteList.SetItems(notes.ListNotes())
			return m, nil

		case "esc":
			m.ShowList = false
			m.ShowTitle = false
			m.TitleInput.Blur()
			m.TextArea.Blur()

			if m.CurrentFile != nil {
				m.CurrentFile.Close()
				m.CurrentFile = nil
				m.TextArea.SetValue("")
			}
			return m, nil

		case "enter":
			// Input updates
			if m.ShowTitle {
				title := m.TitleInput.Value()
				if title == "" {
					return m, nil
				}

				path := fmt.Sprintf("%s/%s.md", config.VaultDir, title)

				if _, err := os.Stat(path); err == nil {
					log.Println("Note already exists")
					return m, nil
				}

				f, err := os.Create(path)
				if err != nil {
					log.Println(err)
					return m, nil
				}

				m.CurrentFile = f
				m.ShowTitle = false
				m.TitleInput.SetValue("")
				m.focusEditor()

				return m, nil
			}

			// Open note from list
			if m.ShowList {
				item, ok := m.NoteList.SelectedItem().(notes.NoteItem)
				if ok {
					f, err := os.OpenFile(item.Path, os.O_RDWR, 0644)
					if err != nil {
						log.Println(err)
						return m, nil
					}

					m.CurrentFile = f
					content, _ := os.ReadFile(item.Path)
					m.TextArea.SetValue(string(content))
					m.ShowList = false
					m.focusEditor()
				}
				return m, nil
			}

		}

		if m.ShowTitle {
			m.TitleInput, cmd = m.TitleInput.Update(msg)
		}

		if m.CurrentFile != nil {
			m.TextArea, cmd = m.TextArea.Update(msg)
		}

		if m.ShowList {
			m.NoteList, cmd = m.NoteList.Update(msg)
		}
	}

	return m, cmd
}
