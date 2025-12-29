package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	vaultDir    string
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	docStyle    = lipgloss.NewStyle().Margin(1, 2)
)

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Error getting user home directory: %v", err)
	}
	vaultDir = fmt.Sprintf("%s/.tnote", homeDir)
}

type model struct {
	titleInput         textinput.Model
	isTextInputVisible bool
	currentFile        *os.File
	noteTextArea       textarea.Model
	noteList           list.Model
	showList           bool
	width              int
	height             int
}

type noteItem struct {
	title string
	desc  string
	path  string
}

func (n noteItem) Title() string       { return n.title }
func (n noteItem) Description() string { return n.desc }
func (n noteItem) FilterValue() string { return n.title }

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Account for docStyle margins (Margin(1,2) => vertical: 2, horizontal: 4)
		listWidth := msg.Width - 4
		listHeight := msg.Height - 8 // leave room for header/help
		if listWidth < 0 {
			listWidth = 0
		}
		if listHeight < 0 {
			listHeight = 0
		}
		m.noteList.SetSize(listWidth, listHeight)

		// Also size the note text area so editing uses full space
		m.noteTextArea.SetWidth(msg.Width - 4)
		m.noteTextArea.SetHeight(msg.Height - 8)
		return m, nil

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
				log.Printf("Error truncating file: %v", err)
				return m, nil
			}
			if _, err := m.currentFile.Seek(0, 0); err != nil {
				log.Printf("Error seeking file: %v", err)
				return m, nil
			}

			noteContent := m.noteTextArea.Value()
			_, err := m.currentFile.WriteString(noteContent)
			if err != nil {
				log.Printf("Error saving note: %v", err)
			}
			m.currentFile.Close()
			m.currentFile = nil
			m.noteTextArea.SetValue("")
			return m, nil

		case "ctrl+l":
			noteListItems := listNotes()
			m.noteList.SetItems(noteListItems)
			m.showList = true
			return m, nil

		case "esc":
			if m.showList {
				m.showList = false
				return m, nil
			}

			if m.isTextInputVisible {
				m.isTextInputVisible = false
				m.titleInput.SetValue("")
				return m, nil
			}

			if m.currentFile != nil {
				// Close current note WITHOUT saving.
				if err := m.currentFile.Close(); err != nil {
					log.Printf("Error closing file: %v", err)
				}
				m.currentFile = nil
				m.noteTextArea.SetValue("")
				return m, nil
			}
		case "enter":
			if m.currentFile != nil {
				m.noteTextArea.SetValue("")
				m.currentFile = nil
			}

			if m.showList {
				selectedItem, ok := m.noteList.SelectedItem().(noteItem)
				if ok {
					noteFile, err := os.OpenFile(selectedItem.path, os.O_RDWR, 0644)
					if err != nil {
						log.Printf("Error opening note file: %v", err)
						return m, nil
					}
					m.currentFile = noteFile

					content, err := os.ReadFile(selectedItem.path)
					if err != nil {
						log.Printf("Error reading note file: %v", err)
						return m, nil
					}
					m.noteTextArea.SetValue(string(content))
					m.showList = false
				}
				return m, nil

			}

			noteTitle := m.titleInput.Value()

			if noteTitle != "" {
				noteFilePath := fmt.Sprintf("%s/%s.md", vaultDir, noteTitle)

				if _, err := os.Stat(noteFilePath); err == nil {
					log.Printf("A note with this title already exists. Please choose a different title. %v", err)
					return m, nil
				}
				noteFile, err := os.Create(noteFilePath)
				if err != nil {
					log.Printf("Error creating note file: %v", err)
					return m, nil
				}
				m.currentFile = noteFile
				m.isTextInputVisible = false
				m.titleInput.SetValue("")

			}

			return m, nil

		}

		if m.isTextInputVisible {
			m.titleInput, cmd = m.titleInput.Update(msg)
		}

		if m.currentFile != nil {
			m.noteTextArea, cmd = m.noteTextArea.Update(msg)
		}

		if m.showList {
			var listCmd tea.Cmd
			m.noteList, listCmd = m.noteList.Update(msg)

			switch msg.String() {
			case "enter":
				selectedItem, ok := m.noteList.SelectedItem().(noteItem)
				if ok {
					noteFile, err := os.OpenFile(selectedItem.path, os.O_RDWR, 0644)
					if err != nil {
						log.Printf("Error opening note file: %v", err)
						return m, nil
					}
					m.currentFile = noteFile

					content, err := os.ReadFile(selectedItem.path)
					if err != nil {
						log.Printf("Error reading note file: %v", err)
						return m, nil
					}
					m.noteTextArea.SetValue(string(content))
					m.showList = false
				}
			case "esc":
				m.showList = false
			}

			return m, listCmd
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

	helpKeys := styleHelp.Render("Ctrl+N: New Note | Ctrl+S: Save | Ctrl+L: List | Esc: back | Ctrl+Q: Quit ")

	view := ""
	if m.isTextInputVisible {
		view = m.titleInput.View()
	}

	if m.currentFile != nil {
		view = m.noteTextArea.View()
	}

	if m.showList {
		view = docStyle.Render(m.noteList.View())
	}

	return fmt.Sprintf("\n%s\n\n%s\n\n%s", welcome, view, helpKeys)
}

func initialModel() model {
	err := os.MkdirAll(vaultDir, os.ModePerm)
	if err != nil {
		log.Printf("Error creating vault directory: %v", err)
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

	items := listNotes()
	finalList := list.New(items, list.NewDefaultDelegate(), 0, 0)
	finalList.Title = "My Notes 📒"
	finalList.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("16")).
		Background(lipgloss.Color("254")).
		Bold(true).
		PaddingLeft(2).
		PaddingRight(2)

	return model{
		titleInput:         ti,
		isTextInputVisible: false,
		noteTextArea:       ta,
		noteList:           finalList,
	}
}
func main() {

	p := tea.NewProgram(initialModel())
	if err := p.Start(); err != nil {
		log.Printf("Error starting program: %v", err)
	}
}

func listNotes() []list.Item {
	items := []list.Item{}

	files, err := os.ReadDir(vaultDir)
	if err != nil {
		log.Printf("Error reading vault directory: %v", err)
		return items
	}

	for _, file := range files {
		if !file.IsDir() {
			fileInfo, err := file.Info()
			if err != nil {
				log.Printf("Error getting file info: %v", err)
				continue
			}
			modTime := fileInfo.ModTime().Format("2006-01-02 15:04:05")
			note := noteItem{
				title: file.Name(),
				desc:  fmt.Sprintf("Last modified: %s", modTime),
				path:  fmt.Sprintf("%s/%s", vaultDir, file.Name()),
			}
			items = append(items, note)
		}
	}

	return items
}
