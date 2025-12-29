package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/prajyots60/tnote/internal/app"
)

func main() {
	p := tea.NewProgram(app.InitialModel())
	if err := p.Start(); err != nil {
		log.Fatal(err)
	}
}
