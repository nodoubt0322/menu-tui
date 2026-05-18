package style

import "github.com/charmbracelet/lipgloss"

var (
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("212"))

	Crumb = lipgloss.NewStyle().
		Foreground(lipgloss.Color("244"))

	ItemName = lipgloss.NewStyle().Bold(true)
	ItemDesc = lipgloss.NewStyle().Faint(true)

	SelectedItemName = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("212"))

	CmdPreview = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)

	FilterPrompt = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	FilterMatch  = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	HelpBar      = lipgloss.NewStyle().Faint(true).MarginTop(1)
	Cursor       = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).SetString("▸ ")
	NoCursor     = lipgloss.NewStyle().SetString("  ")

	FormLabel  = lipgloss.NewStyle().Bold(true)
	FormHint   = lipgloss.NewStyle().Faint(true)
	FormChosen = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)

	Error = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)
