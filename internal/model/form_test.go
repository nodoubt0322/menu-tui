package model

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
)

func leafWithVars(vars ...config.Var) config.Item {
	return config.Item{
		Name: "leaf",
		Cmd:  config.CmdSpec{Argv: []string{"echo"}},
		Vars: vars,
	}
}

func typeRunes(m tea.Model, s string) tea.Model {
	for _, r := range s {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

func TestForm_InputCollectsAndRuns(t *testing.T) {
	it := leafWithVars(
		config.Var{Name: "a", Type: "input"},
		config.Var{Name: "b", Type: "input"},
	)
	f := NewForm(it)
	m := typeRunes(f, "x")
	m, _ = m.Update(keyType(tea.KeyEnter))
	m = typeRunes(m, "y")
	_, cmd := m.Update(keyType(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	run, ok := cmd().(RunCmdMsg)
	if !ok {
		t.Fatalf("got %T, want RunCmdMsg", cmd())
	}
	if run.Vars["a"] != "x" || run.Vars["b"] != "y" {
		t.Errorf("vars = %v", run.Vars)
	}
}

func TestForm_EscPops(t *testing.T) {
	it := leafWithVars(config.Var{Name: "a", Type: "input"})
	f := NewForm(it)
	_, cmd := f.Update(keyType(tea.KeyEsc))
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	if _, ok := cmd().(PopViewMsg); !ok {
		t.Errorf("got %T, want PopViewMsg", cmd())
	}
}

func TestForm_DefaultPrefilled(t *testing.T) {
	it := leafWithVars(config.Var{Name: "a", Type: "input", Default: "preset"})
	f := NewForm(it)
	_, cmd := f.Update(keyType(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	run, ok := cmd().(RunCmdMsg)
	if !ok {
		t.Fatalf("got %T, want RunCmdMsg", cmd())
	}
	if run.Vars["a"] != "preset" {
		t.Errorf("vars[a] = %q, want preset", run.Vars["a"])
	}
}

func TestForm_SelectAndCollect(t *testing.T) {
	it := leafWithVars(
		config.Var{Name: "env", Type: "select", Options: []string{"dev", "stg", "prod"}, Default: "stg"},
		config.Var{Name: "name", Type: "input", Default: "x"},
	)
	f := NewForm(it)
	m, _ := f.Update(keyType(tea.KeyRight))
	m, _ = m.Update(keyType(tea.KeyEnter))
	_, cmd := m.Update(keyType(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	run, ok := cmd().(RunCmdMsg)
	if !ok {
		t.Fatalf("got %T, want RunCmdMsg", cmd())
	}
	if run.Vars["env"] != "prod" {
		t.Errorf("env = %q, want prod", run.Vars["env"])
	}
	if run.Vars["name"] != "x" {
		t.Errorf("name = %q, want x", run.Vars["name"])
	}
}

func TestForm_SelectWrapsAround(t *testing.T) {
	it := leafWithVars(config.Var{Name: "e", Type: "select", Options: []string{"a", "b"}})
	f := NewForm(it)
	m, _ := f.Update(keyType(tea.KeyRight))
	m, _ = m.Update(keyType(tea.KeyRight))
	_, cmd := m.Update(keyType(tea.KeyEnter))
	run := cmd().(RunCmdMsg)
	if run.Vars["e"] != "a" {
		t.Errorf("e = %q, want a (wrapped)", run.Vars["e"])
	}
}
