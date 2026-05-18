package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveConfigPath_ExplicitWins(t *testing.T) {
	dir := t.TempDir()
	xdg := filepath.Join(dir, "xdg")
	home := filepath.Join(dir, "home")
	mkfile(t, filepath.Join(xdg, "menu", "menu.yaml"))
	mkfile(t, filepath.Join(home, ".config", "menu", "menu.yaml"))
	explicit := filepath.Join(dir, "explicit.yaml")
	mkfile(t, explicit)

	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", home)

	got, err := ResolveConfigPath(explicit)
	if err != nil {
		t.Fatalf("ResolveConfigPath: %v", err)
	}
	if got != explicit {
		t.Errorf("got %q, want %q", got, explicit)
	}
}

func TestResolveConfigPath_XDGThenHome(t *testing.T) {
	dir := t.TempDir()
	xdg := filepath.Join(dir, "xdg")
	home := filepath.Join(dir, "home")
	homePath := filepath.Join(home, ".config", "menu", "menu.yaml")
	mkfile(t, homePath)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", home)

	got, err := ResolveConfigPath("")
	if err != nil {
		t.Fatalf("ResolveConfigPath: %v", err)
	}
	if got != homePath {
		t.Errorf("got %q, want %q", got, homePath)
	}

	xdgPath := filepath.Join(xdg, "menu", "menu.yaml")
	mkfile(t, xdgPath)
	got, err = ResolveConfigPath("")
	if err != nil {
		t.Fatalf("ResolveConfigPath: %v", err)
	}
	if got != xdgPath {
		t.Errorf("got %q, want %q (xdg should win)", got, xdgPath)
	}
}

func TestResolveConfigPath_NoneFound(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))
	t.Setenv("HOME", filepath.Join(dir, "home"))
	if _, err := ResolveConfigPath(""); err == nil {
		t.Fatal("expected error when no config found")
	}
}

func mkfile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("items: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
