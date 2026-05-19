package model

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/runner"
	"github.com/danielhuang/menu/internal/style"
)

type App struct {
	cfg         *config.Config
	exec        runner.Executor
	configPath  string
	stack       []View
	exitCode    int
	lastErr     error
	done        bool
	glowPhase   bool
	windowWidth int
}

func NewApp(cfg *config.Config, ex runner.Executor, configPath string) App {
	title := cfg.Title
	if title == "" {
		title = "menu"
	}
	root := NewMenuList(title, cfg.Items)
	return App{cfg: cfg, exec: ex, configPath: configPath, stack: []View{root}}
}

func (a App) ExitCode() int    { return a.exitCode }
func (a App) LastError() error { return a.lastErr }

func glowTick() tea.Cmd {
	return tea.Tick(600*time.Millisecond, func(_ time.Time) tea.Msg {
		return GlowTickMsg{}
	})
}

func (a App) Init() tea.Cmd {
	var cmds []tea.Cmd
	if len(a.stack) > 0 {
		cmds = append(cmds, a.stack[0].Init())
	}
	cmds = append(cmds, glowTick())
	return tea.Batch(cmds...)
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		a.windowWidth = m.Width
		return a, nil
	case GlowTickMsg:
		a.glowPhase = !a.glowPhase
		return a, glowTick()
	case PushViewMsg:
		a.stack = append(a.stack, m.View)
		return a, a.stack[len(a.stack)-1].Init()
	case PopViewMsg:
		if len(a.stack) > 0 {
			a.stack = a.stack[:len(a.stack)-1]
		}
		if len(a.stack) == 0 {
			return a, tea.Quit
		}
		return a, nil
	case ThemeChangedMsg:
		style.ApplyTheme(m.Theme)
		if a.configPath != "" {
			_ = config.WriteTheme(a.configPath, m.Theme)
		}
		if len(a.stack) > 0 {
			a.stack = a.stack[:len(a.stack)-1]
		}
		return a, nil
	case RunCmdMsg:
		if a.done {
			return a, nil
		}
		cmd, err := runner.Render(m.Item, m.Vars)
		if err != nil {
			a.lastErr = err
			a.exitCode = 1
			return a, tea.Quit
		}
		a.done = true
		return a, a.exec.Exec(cmd)
	case runner.ExecDoneMsg:
		a.exitCode = m.ExitCode
		a.lastErr = m.Err
		return a, tea.Quit
	}

	if a.done || len(a.stack) == 0 {
		return a, nil
	}
	top := a.stack[len(a.stack)-1]
	newTop, cmd := top.Update(msg)
	if v, ok := newTop.(View); ok {
		a.stack[len(a.stack)-1] = v
	}
	return a, cmd
}

func (a App) View() string {
	if len(a.stack) == 0 {
		return ""
	}
	var crumbs []string
	for _, v := range a.stack {
		crumbs = append(crumbs, v.Title())
	}
	header := style.Crumb().Render(strings.Join(crumbs, " › "))
	body := a.stack[len(a.stack)-1].View()
	content := header + "\n" + body

	if a.windowWidth >= 60 {
		return style.BorderStyle(a.glowPhase).
			Width(a.windowWidth - 2).
			Render(content)
	}
	return content
}
