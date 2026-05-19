package model

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/style"
)

func TestThemePicker_CursorMoves(t *testing.T) {
	style.ApplyTheme("purple-cyan")
	tp := NewThemePicker()
	m2, _ := tp.Update(keyType(tea.KeyDown))
	if got := m2.(ThemePicker).cursor; got != 1 {
		t.Errorf("cursor after Down = %d, want 1", got)
	}
	m3, _ := m2.Update(keyType(tea.KeyUp))
	if got := m3.(ThemePicker).cursor; got != 0 {
		t.Errorf("cursor after Up = %d, want 0", got)
	}
}

func TestThemePicker_CursorClamps(t *testing.T) {
	style.ApplyTheme("purple-cyan")
	tp := NewThemePicker()
	for i := 0; i < 10; i++ {
		m, _ := tp.Update(keyType(tea.KeyDown))
		tp = m.(ThemePicker)
	}
	if tp.cursor >= len(style.AllThemes) {
		t.Errorf("cursor = %d, should be < %d", tp.cursor, len(style.AllThemes))
	}
}

func TestThemePicker_EnterSendsThemeChangedMsg(t *testing.T) {
	style.ApplyTheme("purple-cyan")
	tp := NewThemePicker()
	m2, _ := tp.Update(keyType(tea.KeyDown)) // 移到 cyan-purple
	_, cmd := m2.Update(keyType(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("expected cmd from Enter, got nil")
	}
	msg := cmd()
	changed, ok := msg.(ThemeChangedMsg)
	if !ok {
		t.Fatalf("expected ThemeChangedMsg, got %T", msg)
	}
	if changed.Theme != "cyan-purple" {
		t.Errorf("Theme = %q, want cyan-purple", changed.Theme)
	}
}

func TestThemePicker_EscRestoresAndPops(t *testing.T) {
	style.ApplyTheme("purple-cyan")
	tp := NewThemePicker()
	m2, _ := tp.Update(keyType(tea.KeyDown))
	m3, _ := m2.Update(keyType(tea.KeyDown)) // 移到 amber
	_, cmd := m3.Update(keyType(tea.KeyEsc))
	if cmd == nil {
		t.Fatal("expected cmd from Esc, got nil")
	}
	msg := cmd()
	if _, ok := msg.(PopViewMsg); !ok {
		t.Fatalf("expected PopViewMsg, got %T", msg)
	}
	if style.Current.Name != "purple-cyan" {
		t.Errorf("theme after Esc = %q, want purple-cyan", style.Current.Name)
	}
}

func TestThemePicker_LivePreviewOnCursorMove(t *testing.T) {
	style.ApplyTheme("purple-cyan")
	tp := NewThemePicker()
	m2, _ := tp.Update(keyType(tea.KeyDown)) // 移到 cyan-purple
	_ = m2
	if style.Current.Name != "cyan-purple" {
		t.Errorf("live preview: Current.Name = %q, want cyan-purple", style.Current.Name)
	}
}
