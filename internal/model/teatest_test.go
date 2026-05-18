package model

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"

	"github.com/danielhuang/menu/internal/config"
)

func TestE2E_FilterSelectFillRun(t *testing.T) {
	items := []config.Item{
		{Name: "Docker", Items: []config.Item{
			{Name: "list", Cmd: config.CmdSpec{Argv: []string{"docker", "ps"}}},
			{Name: "logs", Cmd: config.CmdSpec{Argv: []string{"docker", "logs", "-f", "{{c}}"}},
				Vars: []config.Var{{Name: "c", Type: "input"}}},
		}},
	}
	fx := &fakeExecutor{}
	app := newAppForTest(items, fx)

	tm := teatest.NewTestModel(t, app, teatest.WithInitialTermSize(120, 40))

	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("log")})
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	for _, r := range "my-app" {
		tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})

	tm.WaitFinished(t, teatest.WithFinalTimeout(5*time.Second))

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
