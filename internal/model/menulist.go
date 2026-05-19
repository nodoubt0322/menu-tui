package model

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/style"
)

var (
	newFormView    = func(it config.Item) View { return NewForm(it) }
	newConfirmView = func(it config.Item, vars map[string]string) View { return NewConfirm(it, vars) }
)

// MenuList 顯示一層 items。
type MenuList struct {
	title  string
	items  []config.Item
	cursor int
	filter string
}

func NewMenuList(title string, items []config.Item) MenuList {
	return MenuList{title: title, items: items}
}

func (m MenuList) Title() string { return m.title }
func (m MenuList) Init() tea.Cmd { return nil }

func (m MenuList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.Type {
	case tea.KeyDown:
		return m.moveCursor(1), nil
	case tea.KeyUp:
		return m.moveCursor(-1), nil
	case tea.KeyEsc:
		if m.filter != "" {
			m.filter = ""
			m.cursor = 0
			return m, nil
		}
		return m, func() tea.Msg { return PopViewMsg{} }
	case tea.KeyLeft:
		return m, func() tea.Msg { return PopViewMsg{} }
	case tea.KeyEnter, tea.KeyRight:
		return m, m.activate()
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyBackspace:
		if len(m.filter) > 0 {
			m.filter = m.filter[:len(m.filter)-1]
			m.cursor = 0
		}
		return m, nil
	case tea.KeyRunes:
		s := string(k.Runes)
		if m.filter == "" {
			switch s {
			case "j":
				return m.moveCursor(1), nil
			case "k":
				return m.moveCursor(-1), nil
			case "q":
				return m, tea.Quit
			case "T":
				tp := NewThemePicker()
				return m, func() tea.Msg { return PushViewMsg{View: tp} }
			}
		}
		m.filter += s
		m.cursor = 0
		return m, nil
	}
	return m, nil
}

func (m MenuList) View() string {
	var b strings.Builder
	b.WriteString(style.Title().Render(m.title))
	b.WriteString("\n\n")
	if m.filter != "" {
		b.WriteString(style.FilterPrompt().Render("Filter: ") + m.filter + "\n\n")
	}
	visible := m.visibleItems()
	if len(visible) == 0 {
		b.WriteString(style.HelpBar().Render("(no matches)\n"))
		b.WriteString(style.HelpBar().Render("↑↓/jk move · ⏎ select · ← back · / type to filter · T theme · q quit"))
		return b.String()
	}

	// 分割面板：左列表 + 右預覽
	const leftWidth = 38
	var listLines []string
	var previewContent string

	for i, it := range visible {
		cursor := style.NoCursor().String()
		nameStyle := style.ItemName()
		if i == m.cursor {
			cursor = style.Cursor().String()
			nameStyle = style.SelectedItemName()
			previewContent = cmdPreview(it)
		}
		left := nameStyle.Render(it.Name)
		if it.Desc != "" {
			left += "  " + style.ItemDesc().Render(it.Desc)
		}
		pad := leftWidth - lipgloss.Width(left)
		if pad < 0 {
			pad = 0
		}
		listLines = append(listLines, cursor+left+strings.Repeat(" ", pad))
	}

	listStr := strings.Join(listLines, "\n")
	previewStr := style.PreviewPanel().Render(
		style.FilterPrompt().Render("PREVIEW") + "\n" + previewContent,
	)
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, listStr, previewStr))
	b.WriteString("\n")
	b.WriteString(style.HelpBar().Render("↑↓/jk move · ⏎ select · ← back · / type to filter · T theme · q quit"))
	return b.String()
}

func cmdPreview(it config.Item) string {
	if len(it.Items) > 0 {
		return "▸ submenu"
	}
	if it.Cmd.IsString {
		return it.Cmd.String
	}
	return strings.Join(it.Cmd.Argv, " ")
}

func (m MenuList) visibleItems() []config.Item {
	if m.filter == "" {
		return m.items
	}
	names := make([]string, len(m.items))
	for i, it := range m.items {
		names[i] = it.Name
	}
	matches := fuzzy.Find(m.filter, names)
	out := make([]config.Item, 0, len(matches))
	for _, mt := range matches {
		out = append(out, m.items[mt.Index])
	}
	return out
}

func (m MenuList) moveCursor(d int) MenuList {
	n := len(m.visibleItems())
	if n == 0 {
		return m
	}
	c := m.cursor + d
	if c < 0 {
		c = 0
	}
	if c > n-1 {
		c = n - 1
	}
	m.cursor = c
	return m
}

func (m MenuList) activate() tea.Cmd {
	visible := m.visibleItems()
	if m.cursor >= len(visible) {
		return nil
	}
	it := visible[m.cursor]
	if len(it.Items) > 0 {
		child := NewMenuList(it.Name, it.Items)
		return func() tea.Msg { return PushViewMsg{View: child} }
	}
	if len(it.Vars) > 0 {
		v := newFormView(it)
		return func() tea.Msg { return PushViewMsg{View: v} }
	}
	if it.Confirm {
		v := newConfirmView(it, map[string]string{})
		return func() tea.Msg { return PushViewMsg{View: v} }
	}
	return func() tea.Msg { return RunCmdMsg{Item: it, Vars: map[string]string{}} }
}
