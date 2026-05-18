package model

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/runner"
)

// 直接驅動 App.Update 跑端到端流程（filter → submenu → form → run）。
// 不走 teatest / tea.Program，避免與 bubbletea 內部 goroutine 在 -race 下競爭。
func TestE2E_FilterSelectFillRun(t *testing.T) {
	items := []config.Item{
		{Name: "Docker", Items: []config.Item{
			{Name: "list", Cmd: config.CmdSpec{Argv: []string{"docker", "ps"}}},
			{Name: "logs", Cmd: config.CmdSpec{Argv: []string{"docker", "logs", "-f", "{{c}}"}},
				Vars: []config.Var{{Name: "c", Type: "input"}}},
		}},
	}
	fx := &fakeExecutor{}
	var m tea.Model = newAppForTest(items, fx)

	m = send(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = send(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("log")})
	m = send(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	for _, r := range "my-app" {
		m = send(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	_ = send(t, m, tea.KeyMsg{Type: tea.KeyEnter})

	if fx.gotCmd == nil {
		t.Fatal("executor was not called")
	}
	got := fx.gotCmd.Args
	want := []string{"docker", "logs", "-f", "my-app"}
	if len(got) != len(want) {
		t.Fatalf("args = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("args[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// send 把 msg 餵給 App.Update。回傳的 cmd 若解出的是 App 自己關心的路由訊息
// （Push/Pop/Run/ExecDone），就再餵回 Update 形成完整 transition。其餘
// cmd（例如 textinput.Blink 的週期性 tick）忽略，避免無限遞迴。
func send(t *testing.T, m tea.Model, msg tea.Msg) tea.Model {
	t.Helper()
	m, cmd := m.Update(msg)
	for cmd != nil {
		next := cmd()
		if next == nil {
			return m
		}
		switch next.(type) {
		case PushViewMsg, PopViewMsg, RunCmdMsg, runner.ExecDoneMsg:
			m, cmd = m.Update(next)
		default:
			return m
		}
	}
	return m
}
