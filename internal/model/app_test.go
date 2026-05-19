package model

import (
	"os/exec"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/runner"
)

type fakeExecutor struct {
	gotCmd *exec.Cmd
	reply  runner.ExecDoneMsg
}

func (f *fakeExecutor) Exec(cmd *exec.Cmd) tea.Cmd {
	f.gotCmd = cmd
	r := f.reply
	return func() tea.Msg { return r }
}

func newAppForTest(items []config.Item, ex runner.Executor) App {
	cfg := &config.Config{Title: "T", Items: items}
	return NewApp(cfg, ex, "")
}

func TestApp_PushPopRoutes(t *testing.T) {
	items := []config.Item{
		{Name: "G", Items: []config.Item{
			{Name: "leaf", Cmd: config.CmdSpec{Argv: []string{"echo"}}},
		}},
	}
	a := newAppForTest(items, &fakeExecutor{})
	if got := len(a.stack); got != 1 {
		t.Fatalf("initial stack size = %d, want 1", got)
	}
	m2, cmd := a.Update(keyType(tea.KeyEnter))
	m3, _ := m2.Update(cmd())
	a3 := m3.(App)
	if len(a3.stack) != 2 {
		t.Fatalf("stack after push = %d, want 2", len(a3.stack))
	}
	m4, cmd2 := a3.Update(keyType(tea.KeyEsc))
	m5, _ := m4.Update(cmd2())
	a5 := m5.(App)
	if len(a5.stack) != 1 {
		t.Errorf("stack after pop = %d, want 1", len(a5.stack))
	}
}

func TestApp_RunCmdMsgCallsExecutor(t *testing.T) {
	fx := &fakeExecutor{reply: runner.ExecDoneMsg{ExitCode: 0}}
	items := []config.Item{
		{Name: "leaf", Cmd: config.CmdSpec{Argv: []string{"echo", "hi"}}},
	}
	a := newAppForTest(items, fx)
	_, cmd := a.Update(keyType(tea.KeyEnter))
	run := cmd().(RunCmdMsg)
	_, cmd2 := a.Update(run)
	if cmd2 == nil {
		t.Fatal("expected exec cmd")
	}
	cmd2()
	if fx.gotCmd == nil {
		t.Fatal("executor was not called")
	}
	if got := fx.gotCmd.Args; len(got) != 2 || got[0] != "echo" || got[1] != "hi" {
		t.Errorf("cmd args = %v", got)
	}
}

func TestApp_ExecDoneRecordsExitCodeAndQuits(t *testing.T) {
	a := newAppForTest([]config.Item{{Name: "x", Cmd: config.CmdSpec{Argv: []string{"echo"}}}}, &fakeExecutor{})
	m, cmd := a.Update(runner.ExecDoneMsg{ExitCode: 17})
	if cmd == nil {
		t.Fatal("expected quit cmd")
	}
	if msg := cmd(); msg != tea.Quit() {
		t.Errorf("got %v, want tea.Quit", msg)
	}
	if got := m.(App).ExitCode(); got != 17 {
		t.Errorf("ExitCode = %d, want 17", got)
	}
}

func TestApp_PopLastQuits(t *testing.T) {
	a := newAppForTest([]config.Item{{Name: "x", Cmd: config.CmdSpec{Argv: []string{"echo"}}}}, &fakeExecutor{})
	_, cmd := a.Update(keyType(tea.KeyEsc))
	m, cmd2 := a.Update(cmd())
	if cmd2 == nil {
		t.Fatal("expected quit cmd after popping last view")
	}
	if msg := cmd2(); msg != tea.Quit() {
		t.Errorf("got %v, want tea.Quit", msg)
	}
	if got := len(m.(App).stack); got != 0 {
		t.Errorf("stack = %d, want 0", got)
	}
}
