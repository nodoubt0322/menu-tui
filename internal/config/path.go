package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrConfigNotFound = errors.New("no config file found")

// ResolveConfigPath 依優先順序回傳第一個存在的 config 路徑。
//  1. explicit（--config flag）
//  2. $XDG_CONFIG_HOME/menu/menu.yaml
//  3. $HOME/.config/menu/menu.yaml
func ResolveConfigPath(explicit string) (string, error) {
	if explicit != "" {
		if !fileExists(explicit) {
			return "", fmt.Errorf("config not found: %s", explicit)
		}
		return explicit, nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		p := filepath.Join(xdg, "menu", "menu.yaml")
		if fileExists(p) {
			return p, nil
		}
	}
	if home := os.Getenv("HOME"); home != "" {
		p := filepath.Join(home, ".config", "menu", "menu.yaml")
		if fileExists(p) {
			return p, nil
		}
	}
	return "", ErrConfigNotFound
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
