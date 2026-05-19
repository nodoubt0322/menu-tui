package style

import "github.com/charmbracelet/lipgloss"

func Title() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Primary)
}

func Crumb() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Dim)
}

func ItemName() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Text)
}

func ItemDesc() lipgloss.Style {
	return lipgloss.NewStyle().Faint(true)
}

func SelectedItemName() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Primary)
}

func CmdPreview() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(Current.Surface).
		Foreground(Current.Dim).
		Padding(0, 1)
}

func FilterPrompt() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Dim)
}

func FilterMatch() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Primary).Bold(true)
}

func HelpBar() lipgloss.Style {
	return lipgloss.NewStyle().Faint(true).MarginTop(1)
}

func Cursor() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Primary).SetString("▸ ")
}

func NoCursor() lipgloss.Style {
	return lipgloss.NewStyle().SetString("  ")
}

func FormLabel() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Text)
}

func FormHint() lipgloss.Style {
	return lipgloss.NewStyle().Faint(true)
}

func FormChosen() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Primary).Bold(true)
}

func Error() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#ff4444"))
}

// BorderStyle 回傳 glow 邊框樣式，phase 決定邊框是 Primary 還是 Secondary 色。
func BorderStyle(phase bool) lipgloss.Style {
	color := Current.Primary
	if phase {
		color = Current.Secondary
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color)
}

// PreviewPanel 回傳右側預覽面板樣式。
func PreviewPanel() lipgloss.Style {
	return lipgloss.NewStyle().
		Width(28).
		Padding(0, 1).
		BorderLeft(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(Current.Dim)
}
