package ui

import "github.com/charmbracelet/lipgloss"

var (
	CursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	DocStyle = lipgloss.NewStyle().Margin(1, 2)

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("16")).
			Background(lipgloss.Color("205")).
			Padding(0, 2)

	HelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Padding(0, 2)
)
