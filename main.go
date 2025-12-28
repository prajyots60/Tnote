package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	msg string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter", " ":
			m.msg = "You pressed " + msg.String()
		default:
			m.msg = "You pressed " + msg.String()
		}

	}
	return m, nil
}

func (m model) View() string {
	welcome := "Welcome to Tnote! 📝"
	return welcome
}

func initialModel() model {
	return model{
		msg: "👋 Hi there",
	}
}
func main() {
	p := tea.NewProgram(initialModel())
	if err := p.Start(); err != nil {
		fmt.Println("Error starting program:", err)
	}
}
