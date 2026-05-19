package model

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/danielhuang/menu/internal/style"
)

// ThemePicker 讓使用者在 TUI 內選擇色系主題。
type ThemePicker struct {
	cursor        int
	originalTheme string
}

func NewThemePicker() ThemePicker {
	cur := 0
	for i, t := range style.AllThemes {
		if t.Name == style.Current.Name {
			cur = i
			break
		}
	}
	return ThemePicker{cursor: cur, originalTheme: style.Current.Name}
}

func (tp ThemePicker) Title() string { return "THEME" }
func (tp ThemePicker) Init() tea.Cmd { return nil }

func (tp ThemePicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return tp, nil
	}
	switch k.Type {
	case tea.KeyDown:
		if tp.cursor < len(style.AllThemes)-1 {
			tp.cursor++
			style.ApplyTheme(style.AllThemes[tp.cursor].Name)
		}
		return tp, nil
	case tea.KeyUp:
		if tp.cursor > 0 {
			tp.cursor--
			style.ApplyTheme(style.AllThemes[tp.cursor].Name)
		}
		return tp, nil
	case tea.KeyEnter:
		selected := style.AllThemes[tp.cursor].Name
		return tp, func() tea.Msg { return ThemeChangedMsg{Theme: selected} }
	case tea.KeyEsc, tea.KeyCtrlC:
		style.ApplyTheme(tp.originalTheme)
		return tp, func() tea.Msg { return PopViewMsg{} }
	}
	return tp, nil
}

var themeDisplayNames = map[string]string{
	"purple-cyan": "紫 ↔ 青",
	"cyan-purple": "青 ↔ 紫",
	"amber":       "琥珀金",
	"green":       "電光綠",
	"rose-mint":   "玫瑰 ↔ 薄荷",
}

func (tp ThemePicker) View() string {
	var b strings.Builder
	b.WriteString(style.Title().Render("選擇色系") + "\n")
	b.WriteString(style.ItemDesc().Render("即時預覽 · ⏎ 套用寫入 · Esc 取消") + "\n\n")

	for i, t := range style.AllThemes {
		swatch1 := lipgloss.NewStyle().Foreground(t.Primary).Render("●")
		swatch2 := lipgloss.NewStyle().Foreground(t.Secondary).Render("●")
		name := themeDisplayNames[t.Name]
		if name == "" {
			name = t.Name
		}
		tag := ""
		if t.Name == tp.originalTheme {
			tag = "  " + style.ItemDesc().Render("[當前]")
		}
		var line string
		if i == tp.cursor {
			line = style.Cursor().String() + swatch1 + swatch2 + " " + style.SelectedItemName().Render(name) + tag
		} else {
			line = style.NoCursor().String() + swatch1 + swatch2 + " " + style.ItemName().Render(name) + tag
		}
		b.WriteString(line + "\n")
	}

	b.WriteString(style.HelpBar().Render("↑↓ 移動 · ⏎ 套用+寫入 · Esc 取消"))
	return b.String()
}
