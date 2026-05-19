package model

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
)

func key(r rune) tea.KeyMsg            { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }
func keyType(t tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: t} }

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

func testNode() config.Item {
	return config.Item{
		Name: "root",
		Items: []config.Item{
			{Name: "Group", Items: []config.Item{
				{Name: "leaf-a", Cmd: config.CmdSpec{Argv: []string{"echo", "a"}}},
			}},
			{Name: "leaf-b", Cmd: config.CmdSpec{Argv: []string{"echo", "b"}}},
			{Name: "leaf-c", Cmd: config.CmdSpec{Argv: []string{"echo", "c"}}},
		},
	}
}

func TestMenuList_CursorMoves(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	m2, _ := m.Update(key('j'))
	if got := m2.(MenuList).cursor; got != 1 {
		t.Errorf("cursor after j = %d, want 1", got)
	}
	m3, _ := m2.Update(keyType(tea.KeyDown))
	if got := m3.(MenuList).cursor; got != 2 {
		t.Errorf("cursor after down = %d, want 2", got)
	}
	m4, _ := m3.Update(keyType(tea.KeyDown))
	if got := m4.(MenuList).cursor; got != 2 {
		t.Errorf("cursor at bottom = %d, want 2", got)
	}
	m5, _ := m4.Update(key('k'))
	if got := m5.(MenuList).cursor; got != 1 {
		t.Errorf("cursor after k = %d, want 1", got)
	}
}

func TestMenuList_EnterOnGroupPushes(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	_, cmd := m.Update(keyType(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("expected cmd, got nil")
	}
	msg := cmd()
	if push, ok := msg.(PushViewMsg); !ok {
		t.Errorf("got %T, want PushViewMsg", msg)
	} else if push.View.Title() != "Group" {
		t.Errorf("pushed view title = %q, want Group", push.View.Title())
	}
}

func TestMenuList_EnterOnLeafNoVarsRuns(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	m2, _ := m.Update(key('j'))
	_, cmd := m2.Update(keyType(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("expected cmd, got nil")
	}
	msg := cmd()
	run, ok := msg.(RunCmdMsg)
	if !ok {
		t.Fatalf("got %T, want RunCmdMsg", msg)
	}
	if !reflect.DeepEqual(run.Item.Cmd.Argv, []string{"echo", "b"}) {
		t.Errorf("ran %v, want [echo b]", run.Item.Cmd.Argv)
	}
}

func TestMenuList_EscPops(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	_, cmd := m.Update(keyType(tea.KeyEsc))
	if cmd == nil {
		t.Fatal("expected cmd, got nil")
	}
	if _, ok := cmd().(PopViewMsg); !ok {
		t.Errorf("got %T, want PopViewMsg", cmd())
	}
}

func TestMenuList_FilterFuzzy(t *testing.T) {
	m := NewMenuList("root", []config.Item{
		{Name: "list containers", Cmd: config.CmdSpec{Argv: []string{"a"}}},
		{Name: "logs container", Cmd: config.CmdSpec{Argv: []string{"b"}}},
		{Name: "restart nginx", Cmd: config.CmdSpec{Argv: []string{"c"}}},
	})
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("log")})
	ml := m2.(MenuList)
	if ml.filter != "log" {
		t.Errorf("filter = %q, want log", ml.filter)
	}
	visible := ml.visibleItems()
	if len(visible) != 1 || visible[0].Name != "logs container" {
		t.Errorf("visible = %+v, want [logs container]", visible)
	}
}

func TestMenuList_FilterClearsThenPops(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("le")})
	if m2.(MenuList).filter != "le" {
		t.Fatalf("filter = %q", m2.(MenuList).filter)
	}
	m3, cmd := m2.Update(keyType(tea.KeyEsc))
	if m3.(MenuList).filter != "" {
		t.Errorf("filter after esc = %q, want empty", m3.(MenuList).filter)
	}
	if cmd != nil {
		if _, ok := cmd().(PopViewMsg); ok {
			t.Error("got PopViewMsg while clearing filter, want nil cmd")
		}
	}
	_, cmd2 := m3.Update(keyType(tea.KeyEsc))
	if _, ok := cmd2().(PopViewMsg); !ok {
		t.Errorf("got %T after second esc, want PopViewMsg", cmd2())
	}
}

func TestMenuList_FilterBackspace(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("ab")})
	m3, _ := m2.Update(keyType(tea.KeyBackspace))
	if m3.(MenuList).filter != "a" {
		t.Errorf("filter = %q, want a", m3.(MenuList).filter)
	}
}

func TestMenuList_FilterEnterRunsVisible(t *testing.T) {
	m := NewMenuList("root", []config.Item{
		{Name: "alpha", Cmd: config.CmdSpec{Argv: []string{"a"}}},
		{Name: "beta", Cmd: config.CmdSpec{Argv: []string{"b"}}},
		{Name: "gamma", Cmd: config.CmdSpec{Argv: []string{"g"}}},
	})
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("bet")})
	_, cmd := m2.Update(keyType(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	run, ok := cmd().(RunCmdMsg)
	if !ok {
		t.Fatalf("got %T, want RunCmdMsg", cmd())
	}
	if run.Item.Name != "beta" {
		t.Errorf("ran %q, want beta", run.Item.Name)
	}
}

func TestMenuList_ViewShowsItemNameAndCmd(t *testing.T) {
	items := []config.Item{
		{Name: "List containers", Cmd: config.CmdSpec{Argv: []string{"docker", "ps", "-a"}}},
		{Name: "Logs", Cmd: config.CmdSpec{Argv: []string{"docker", "logs", "-f", "{{c}}"}}},
	}
	m := NewMenuList("Docker", items)
	// cursor=0: 預覽顯示第一個 item 的 cmd
	v := m.View()
	for _, want := range []string{"Docker", "List containers", "docker ps -a", "Logs"} {
		if !strings.Contains(stripANSI(v), want) {
			t.Errorf("view missing %q\n--\n%s", want, v)
		}
	}
	// cursor=1: 預覽切換到第二個 item 的 cmd
	m2, _ := m.Update(keyType(tea.KeyDown))
	v2 := m2.(MenuList).View()
	if !strings.Contains(stripANSI(v2), "{{c}}") {
		t.Errorf("view missing {{c}} when cursor on Logs\n--\n%s", v2)
	}
}

func TestMenuList_ViewShowsFilter(t *testing.T) {
	m := NewMenuList("Docker", testNode().Items)
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("le")})
	v := m2.(MenuList).View()
	if !strings.Contains(stripANSI(v), "le") {
		t.Errorf("view missing filter %q\n--\n%s", "le", v)
	}
}

func TestMenuList_EnterOnLeafWithVarsPushes(t *testing.T) {
	items := []config.Item{
		{Name: "logs", Cmd: config.CmdSpec{Argv: []string{"echo", "{{c}}"}}, Vars: []config.Var{{Name: "c", Type: "input"}}},
	}
	m := NewMenuList("x", items)
	_, cmd := m.Update(keyType(tea.KeyEnter))
	msg := cmd()
	push, ok := msg.(PushViewMsg)
	if !ok {
		t.Fatalf("got %T, want PushViewMsg", msg)
	}
	if push.View.Title() != "logs" {
		t.Errorf("title = %q, want logs", push.View.Title())
	}
}

func TestMenuList_EnterOnLeafWithConfirmPushes(t *testing.T) {
	items := []config.Item{
		{Name: "restart", Cmd: config.CmdSpec{Argv: []string{"sudo", "reboot"}}, Confirm: true},
	}
	m := NewMenuList("x", items)
	_, cmd := m.Update(keyType(tea.KeyEnter))
	msg := cmd()
	if _, ok := msg.(PushViewMsg); !ok {
		t.Errorf("got %T, want PushViewMsg", msg)
	}
}

func TestMenuList_TKeyPushesThemePicker(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	_, cmd := m.Update(key('T'))
	if cmd == nil {
		t.Fatal("expected cmd from T key, got nil")
	}
	msg := cmd()
	push, ok := msg.(PushViewMsg)
	if !ok {
		t.Fatalf("expected PushViewMsg, got %T", msg)
	}
	if _, ok := push.View.(ThemePicker); !ok {
		t.Errorf("expected ThemePicker in push, got %T", push.View)
	}
}

func TestMenuList_TKeyIgnoredWhenFiltering(t *testing.T) {
	m := NewMenuList("root", testNode().Items)
	m2, _ := m.Update(key('l')) // 開始過濾
	_, cmd := m2.Update(key('T'))
	if cmd != nil {
		if _, ok := cmd().(PushViewMsg); ok {
			t.Error("T key should not push view while filter is active")
		}
	}
}
