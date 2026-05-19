package config

import (
	"os"
	"regexp"
)

var themeLineRe = regexp.MustCompile(`(?m)^theme:.*$`)

// WriteTheme 只更新 yaml 的 theme 欄位，保留其他內容不變。
func WriteTheme(path, theme string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	line := "theme: " + theme
	var updated []byte
	if themeLineRe.Match(data) {
		updated = themeLineRe.ReplaceAll(data, []byte(line))
	} else {
		updated = append(data, '\n')
		updated = append(updated, []byte(line+"\n")...)
	}
	return os.WriteFile(path, updated, 0644)
}
