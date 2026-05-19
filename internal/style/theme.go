package style

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

// Theme 定義一套配色方案的所有色彩變數。
type Theme struct {
	Name       string
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Background lipgloss.Color
	Surface    lipgloss.Color
	Dim        lipgloss.Color
	Text       lipgloss.Color
}

var allThemes = map[string]Theme{
	"purple-cyan": {
		Name: "purple-cyan", Primary: "#b44fff", Secondary: "#00d4ff",
		Background: "#0a0a12", Surface: "#1a0033", Dim: "#333344", Text: "#e8e8f0",
	},
	"cyan-purple": {
		Name: "cyan-purple", Primary: "#00d4ff", Secondary: "#b44fff",
		Background: "#080c14", Surface: "#001a33", Dim: "#223344", Text: "#e8f4f8",
	},
	"amber": {
		Name: "amber", Primary: "#ff9500", Secondary: "#ffcc00",
		Background: "#0c0900", Surface: "#1a1000", Dim: "#332200", Text: "#ffe8c0",
	},
	"green": {
		Name: "green", Primary: "#00ff88", Secondary: "#00ffcc",
		Background: "#030d08", Surface: "#0a2a18", Dim: "#0a2a18", Text: "#ccffe8",
	},
	"rose-mint": {
		Name: "rose-mint", Primary: "#ff4488", Secondary: "#44eebb",
		Background: "#100810", Surface: "#2a1020", Dim: "#2a1020", Text: "#ffe0ee",
	},
}

// AllThemes 是有序的主題清單，供 ThemePicker 使用。
var AllThemes = []Theme{
	allThemes["purple-cyan"],
	allThemes["cyan-purple"],
	allThemes["amber"],
	allThemes["green"],
	allThemes["rose-mint"],
}

// Current 是目前生效的主題，預設 purple-cyan。
var Current = allThemes["purple-cyan"]

// ApplyTheme 更新 Current；名稱無效時降回 purple-cyan 並印警告。
func ApplyTheme(name string) {
	t, ok := allThemes[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "menu: unknown theme %q, using purple-cyan\n", name)
		t = allThemes["purple-cyan"]
	}
	Current = t
}
