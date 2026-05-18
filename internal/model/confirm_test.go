package model

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
)

func TestConfirm_YRuns(t *testing.T) {
	it := config.Item{Name: "x", Cmd: config.CmdSpec{Argv: []string{"echo", "{{a}}"}}}
	c := NewConfirm(it, map[string]string{"a": "v"})
	_, cmd := c.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	run, ok := cmd().(RunCmdMsg)
	if !ok {
		t.Fatalf("got %T, want RunCmdMsg", cmd())
	}
	if run.Vars["a"] != "v" {
		t.Errorf("vars = %v", run.Vars)
	}
}

func TestConfirm_NPops(t *testing.T) {
	it := config.Item{Name: "x", Cmd: config.CmdSpec{Argv: []string{"echo"}}}
	c := NewConfirm(it, nil)
	_, cmd := c.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	if _, ok := cmd().(PopViewMsg); !ok {
		t.Errorf("got %T, want PopViewMsg", cmd())
	}
}

func TestConfirm_EscPops(t *testing.T) {
	it := config.Item{Name: "x", Cmd: config.CmdSpec{Argv: []string{"echo"}}}
	c := NewConfirm(it, nil)
	_, cmd := c.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if _, ok := cmd().(PopViewMsg); !ok {
		t.Errorf("got %T, want PopViewMsg", cmd())
	}
}
