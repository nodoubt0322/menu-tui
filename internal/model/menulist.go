package model

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/style"
)

// 工廠：之後 task 替換為真實 form/confirm。
var (
	newFormView    = func(it config.Item) View { return stubView{title: it.Name} }
	newConfirmView = func(it config.Item, vars map[string]string) View { return stubView{title: it.Name} }
)

type stubView struct{ title string }

func (s stubView) Init() tea.Cmd                       { return nil }
func (s stubView) Update(tea.Msg) (tea.Model, tea.Cmd) { return s, nil }
func (s stubView) View() string                        { return s.title }
func (s stubView) Title() string                       { return s.title }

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
	b.WriteString(style.Title.Render(m.title))
	b.WriteString("\n\n")
	if m.filter != "" {
		b.WriteString(style.FilterPrompt.Render("Filter: ") + m.filter + "\n\n")
	}
	visible := m.visibleItems()
	if len(visible) == 0 {
		b.WriteString(style.HelpBar.Render("(no matches)\n"))
	}
	for i, it := range visible {
		cursor := style.NoCursor.String()
		nameStyle := style.ItemName
		if i == m.cursor {
			cursor = style.Cursor.String()
			nameStyle = style.SelectedItemName
		}
		left := nameStyle.Render(it.Name)
		if it.Desc != "" {
			left += "  " + style.ItemDesc.Render(it.Desc)
		}
		right := style.CmdPreview.Render(cmdPreview(it))
		b.WriteString(fmt.Sprintf("%s%-40s  %s\n", cursor, left, right))
	}
	b.WriteString(style.HelpBar.Render("↑↓/jk move · ⏎ select · ← back · / type to filter · q quit"))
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
