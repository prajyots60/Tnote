package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	vaultDir    string
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
)

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error getting user home directory:", err)
		os.Exit(1)
	}
	vaultDir = fmt.Sprintf("%s/.tnote", homeDir)
}

type model struct {
	titleInput         textinput.Model
	isTextInputVisible bool
	currentFile        *os.File
	noteTextArea       textarea.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {

	case tea.KeyMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "ctrl+n":
			m.isTextInputVisible = true
			return m, nil

		case "ctrl+s":
			if m.currentFile == nil {
				break
			}

			if err := m.currentFile.Truncate(0); err != nil {
				fmt.Println("Error truncating file:", err)
				return m, nil
			}
			if _, err := m.currentFile.Seek(0, 0); err != nil {
				fmt.Println("Error seeking file:", err)
				return m, nil
			}

			noteContent := m.noteTextArea.Value()
			_, err := m.currentFile.WriteString(noteContent)
			if err != nil {
				fmt.Println("Error saving note:", err)
			} else {
				fmt.Println("Note saved successfully.")
			}
			m.currentFile.Close()
			m.currentFile = nil
			m.noteTextArea.SetValue("")
			return m, nil

		case "enter":
			if m.currentFile != nil {
				break
			}

			noteTitle := m.titleInput.Value()

			if noteTitle != "" {
				noteFilePath := fmt.Sprintf("%s/%s.md", vaultDir, noteTitle)

				if _, err := os.Stat(noteFilePath); err == nil {
					fmt.Println("A note with this title already exists. Please choose a different title.", err)
					return m, nil
				}
				noteFile, err := os.Create(noteFilePath)
				if err != nil {
					fmt.Println("Error creating note file:", err)
					return m, nil
				}
				m.currentFile = noteFile
				m.isTextInputVisible = false
				m.titleInput.SetValue("")
				fmt.Printf("Note '%s' created successfully at %s\n", noteTitle, noteFilePath)
			}

			return m, nil

		}

		if m.isTextInputVisible {
			m.titleInput, cmd = m.titleInput.Update(msg)
		}

		if m.currentFile != nil {
			m.noteTextArea, cmd = m.noteTextArea.Update(msg)
		}

	}
	return m, cmd
}

func (m model) View() string {
	var style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("16")).
		Background(lipgloss.Color("205")).
		PaddingLeft(2).
		PaddingRight(2)

	var styleHelp = lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		PaddingLeft(2).
		PaddingRight(2)

	welcome := style.Render("Welcome to Tnote! 📝")

	helpKeys := styleHelp.Render("Ctrl+N: New Note | Ctrl+L: List | Esc: back/save | Ctrl+Q: Quit ")

	view := ""
	if m.isTextInputVisible {
		view = m.titleInput.View()
	}

	if m.currentFile != nil {
		view = m.noteTextArea.View()
	}
	return fmt.Sprintf("\n%s\n\n%s\n\n%s", welcome, view, helpKeys)
}

func initialModel() model {
	err := os.MkdirAll(vaultDir, os.ModePerm) // ModePerm -> 0777
	if err != nil {
		fmt.Println("Error creating vault directory:", err)
		os.Exit(1)
	}

	// Initialize text input for note title
	ti := textinput.New()
	ti.Placeholder = "Give your note a title..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50
	ti.Cursor.Style = cursorStyle
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("200"))
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)

	ta := textarea.New()
	ta.Placeholder = "Start writing your note here..."
	ta.Focus()

	return model{
		titleInput:         ti,
		isTextInputVisible: false,
		noteTextArea:       ta,
	}
}
func main() {
	p := tea.NewProgram(initialModel())
	if err := p.Start(); err != nil {
		fmt.Println("Error starting program:", err)
	}
}
