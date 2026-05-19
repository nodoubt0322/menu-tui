package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteTheme_OverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "menu.yaml")
	os.WriteFile(path, []byte("title: T\ntheme: amber\nitems: []\n"), 0644)
	if err := WriteTheme(path, "green"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "theme: green") {
		t.Errorf("expected 'theme: green' in file, got:\n%s", data)
	}
	if strings.Contains(string(data), "theme: amber") {
		t.Error("old theme value still present")
	}
}

func TestWriteTheme_AppendsWhenMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "menu.yaml")
	os.WriteFile(path, []byte("title: T\nitems: []\n"), 0644)
	if err := WriteTheme(path, "rose-mint"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "theme: rose-mint") {
		t.Errorf("expected 'theme: rose-mint' in file, got:\n%s", data)
	}
}

func TestWriteTheme_NonexistentPath_ReturnsError(t *testing.T) {
	err := WriteTheme("/nonexistent/path/menu.yaml", "amber")
	if err == nil {
		t.Error("expected error for nonexistent path, got nil")
	}
}
