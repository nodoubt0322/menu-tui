package model

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/runner"
	"github.com/danielhuang/menu/internal/style"
)

type Confirm struct {
	item config.Item
	vars map[string]string
}

func NewConfirm(item config.Item, vars map[string]string) Confirm {
	if vars == nil {
		vars = map[string]string{}
	}
	return Confirm{item: item, vars: vars}
}

func (c Confirm) Title() string { return c.item.Name }
func (c Confirm) Init() tea.Cmd { return nil }

func (c Confirm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return c, nil
	}
	switch k.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		return c, func() tea.Msg { return PopViewMsg{} }
	case tea.KeyRunes:
		switch strings.ToLower(string(k.Runes)) {
		case "y":
			it, vars := c.item, c.vars
			return c, func() tea.Msg { return RunCmdMsg{Item: it, Vars: vars} }
		case "n":
			return c, func() tea.Msg { return PopViewMsg{} }
		}
	}
	return c, nil
}

func (c Confirm) View() string {
	rendered := "(could not render)"
	if cmd, err := runner.Render(c.item, c.vars); err == nil {
		rendered = strings.Join(cmd.Args, " ")
	}
	var b strings.Builder
	b.WriteString(style.Title().Render(c.item.Name) + "\n\n")
	b.WriteString("Run this command?\n")
	b.WriteString(style.CmdPreview().Render(rendered) + "\n\n")
	b.WriteString(style.HelpBar().Render("[y] yes · [n/Esc] no"))
	return b.String()
}
