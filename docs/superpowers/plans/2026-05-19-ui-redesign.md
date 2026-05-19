# UI 視覺重設計 + Theme 切換 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 為 menu TUI 加入 5 套色系主題、脈動 glow 邊框動畫、分割面板佈局，以及按 T 鍵跳出的 theme picker（選完即時生效並寫回 config）。

**Architecture:** 新增 `style.Theme` struct 與 5 個預定義主題，全域 `Current` 追蹤當前主題；所有 lipgloss 樣式改為函式從 `Current` 讀色確保即時換色。`App` 加入 `GlowTickMsg` ticker 驅動邊框脈動。`ThemePicker` 作為新 view 推入 view stack，Esc 還原、Enter 確認並呼叫 `config.WriteTheme` 寫回 yaml。`MenuList` 改為左列表 + 右 preview 分割面板。

**Tech Stack:**
- `github.com/charmbracelet/bubbletea` — TUI runtime
- `github.com/charmbracelet/lipgloss` — Border、JoinHorizontal、動態配色
- `gopkg.in/yaml.v3` — config 讀寫

**Spec:** `docs/superpowers/specs/2026-05-19-ui-redesign-design.md`

---

## File Structure

| 路徑 | 變更 | 職責 |
|------|------|------|
| `internal/style/theme.go` | 新增 | Theme struct、5 個預定義主題、全域 Current、ApplyTheme |
| `internal/style/theme_test.go` | 新增 | ApplyTheme 單元測試 |
| `internal/style/style.go` | 修改 | 所有樣式改為函式，從 Current 讀色 |
| `internal/config/config.go` | 修改 | Config 加 `Theme string` 欄位 |
| `internal/config/write.go` | 新增 | WriteTheme：只更新 yaml theme 欄位 |
| `internal/config/write_test.go` | 新增 | WriteTheme 單元測試 |
| `internal/model/messages.go` | 修改 | 加 GlowTickMsg、ThemeChangedMsg |
| `internal/model/app.go` | 修改 | glowPhase、windowWidth、configPath、border 渲染、ThemeChangedMsg handler |
| `internal/model/app_test.go` | 修改 | 更新 newAppForTest 簽名 |
| `internal/model/menulist.go` | 修改 | 分割面板佈局、T 鍵推 ThemePicker、style 改函式呼叫 |
| `internal/model/menulist_test.go` | 修改 | T 鍵測試、style 函式呼叫相容 |
| `internal/model/form.go` | 修改 | style 改函式呼叫 |
| `internal/model/confirm.go` | 修改 | style 改函式呼叫 |
| `internal/model/theme_picker.go` | 新增 | ThemePicker view：列表、即時預覽、還原、確認 |
| `internal/model/theme_picker_test.go` | 新增 | ThemePicker 單元測試 |
| `cmd/menu/main.go` | 修改 | 傳 configPath 給 NewApp、啟動時套用 config.Theme |

---

### Task 1: Theme struct + 5 個預定義主題 + ApplyTheme

**Files:**
- Create: `internal/style/theme.go`
- Create: `internal/style/theme_test.go`

- [ ] **Step 1: 寫失敗測試**

```go
// internal/style/theme_test.go
package style

import "testing"

func TestApplyTheme_Valid(t *testing.T) {
	ApplyTheme("amber")
	if Current.Name != "amber" {
		t.Errorf("Current.Name = %q, want amber", Current.Name)
	}
	if Current.Primary != "#ff9500" {
		t.Errorf("Current.Primary = %q, want #ff9500", Current.Primary)
	}
}

func TestApplyTheme_Invalid_FallsBackToPurpleCyan(t *testing.T) {
	ApplyTheme("amber") // set something else first
	ApplyTheme("does-not-exist")
	if Current.Name != "purple-cyan" {
		t.Errorf("Current.Name = %q, want purple-cyan", Current.Name)
	}
}

func TestApplyTheme_AllThemesExist(t *testing.T) {
	for _, name := range []string{"purple-cyan", "cyan-purple", "amber", "green", "rose-mint"} {
		ApplyTheme(name)
		if Current.Name != name {
			t.Errorf("ApplyTheme(%q): Current.Name = %q", name, Current.Name)
		}
	}
}
```

- [ ] **Step 2: 跑測試確認失敗**

```bash
go test ./internal/style/... -run TestApplyTheme -v
```
預期：`cannot find package` 或 `undefined: ApplyTheme`

- [ ] **Step 3: 實作 theme.go**

```go
// internal/style/theme.go
package style

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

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
```

- [ ] **Step 4: 跑測試確認通過**

```bash
go test ./internal/style/... -run TestApplyTheme -v
```
預期：全部 PASS

- [ ] **Step 5: Commit**

```bash
git add internal/style/theme.go internal/style/theme_test.go
git commit -m "feat(style): Theme struct + 5 個預定義主題 + ApplyTheme"
```

---

### Task 2: WriteTheme config 函式

**Files:**
- Modify: `internal/config/config.go`（加 Theme 欄位）
- Create: `internal/config/write.go`
- Create: `internal/config/write_test.go`

- [ ] **Step 1: 在 config.go 加 Theme 欄位**

在 `Config` struct 的 `Title` 欄位後加一行：

```go
type Config struct {
	Title string `yaml:"title,omitempty"`
	Theme string `yaml:"theme,omitempty"`
	Items []Item `yaml:"items"`
}
```

- [ ] **Step 2: 寫失敗測試**

```go
// internal/config/write_test.go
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
```

- [ ] **Step 3: 跑測試確認失敗**

```bash
go test ./internal/config/... -run TestWriteTheme -v
```
預期：`undefined: WriteTheme`

- [ ] **Step 4: 實作 write.go**

```go
// internal/config/write.go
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
```

- [ ] **Step 5: 跑測試確認通過**

```bash
go test ./internal/config/... -run TestWriteTheme -v
```
預期：全部 PASS

- [ ] **Step 6: 跑全部測試確認不 regression**

```bash
go test ./...
```
預期：全部 PASS

- [ ] **Step 7: Commit**

```bash
git add internal/config/config.go internal/config/write.go internal/config/write_test.go
git commit -m "feat(config): 加 Theme 欄位 + WriteTheme 函式"
```

---

### Task 3: style.go 樣式改函式 + 新增 Border/PreviewPanel

**Files:**
- Modify: `internal/style/style.go`

所有 `var XXX = lipgloss.NewStyle()...` 改為 `func XXX() lipgloss.Style { return ... }`，色值改從 `Current` 讀取。

- [ ] **Step 1: 改寫 style.go**

```go
// internal/style/style.go
package style

import "github.com/charmbracelet/lipgloss"

func Title() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Primary)
}

func Crumb() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Dim)
}

func ItemName() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Text)
}

func ItemDesc() lipgloss.Style {
	return lipgloss.NewStyle().Faint(true)
}

func SelectedItemName() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Primary)
}

func CmdPreview() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(Current.Surface).
		Foreground(Current.Dim).
		Padding(0, 1)
}

func FilterPrompt() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Dim)
}

func FilterMatch() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Primary).Bold(true)
}

func HelpBar() lipgloss.Style {
	return lipgloss.NewStyle().Faint(true).MarginTop(1)
}

func Cursor() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Primary).SetString("▸ ")
}

func NoCursor() lipgloss.Style {
	return lipgloss.NewStyle().SetString("  ")
}

func FormLabel() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(Current.Text)
}

func FormHint() lipgloss.Style {
	return lipgloss.NewStyle().Faint(true)
}

func FormChosen() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(Current.Primary).Bold(true)
}

func Error() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#ff4444"))
}

// BorderStyle 回傳 glow 邊框樣式，phase 決定邊框是 Primary 還是 Secondary 色。
func BorderStyle(phase bool) lipgloss.Style {
	color := Current.Primary
	if phase {
		color = Current.Secondary
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color)
}

// PreviewPanel 回傳右側預覽面板樣式。
func PreviewPanel() lipgloss.Style {
	return lipgloss.NewStyle().
		Width(28).
		Padding(0, 1).
		BorderLeft(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(Current.Dim)
}
```

- [ ] **Step 2: 更新 menulist.go 的 style 呼叫（變數 → 函式）**

在 `internal/model/menulist.go` 中，把所有 `style.XXX.Render(...)` 改為 `style.XXX().Render(...)`，把 `style.XXX.String()` 改為 `style.XXX().String()`：

```go
// View() 中：
b.WriteString(style.Title().Render(m.title))
// ...
b.WriteString(style.FilterPrompt().Render("Filter: ") + m.filter + "\n\n")
// ...
cursor := style.NoCursor().String()
nameStyle := style.ItemName()
if i == m.cursor {
    cursor = style.Cursor().String()
    nameStyle = style.SelectedItemName()
}
left := nameStyle.Render(it.Name)
if it.Desc != "" {
    left += "  " + style.ItemDesc().Render(it.Desc)
}
right := style.CmdPreview().Render(cmdPreview(it))
// ...
b.WriteString(style.HelpBar().Render("↑↓/jk move · ⏎ select · ← back · / type to filter · q quit"))
```

- [ ] **Step 3: 更新 form.go 的 style 呼叫**

```go
// form.go View() 中：
b.WriteString(style.Title().Render(f.item.Name) + "\n")
b.WriteString(style.CmdPreview().Render(cmdPreview(f.item)) + "\n\n")
// ...
b.WriteString(style.FormLabel().Render(label) + "\n")
// select 段：
parts[j] = style.FormChosen().Render(marker + " " + o)
// ...
b.WriteString(style.HelpBar().Render("⏎ next/run · ⇧⏎ back · ←→ choose · Esc cancel"))
```

- [ ] **Step 4: 更新 confirm.go 的 style 呼叫**

```go
// confirm.go View() 中：
b.WriteString(style.Title().Render(c.item.Name) + "\n\n")
b.WriteString(style.CmdPreview().Render(rendered) + "\n\n")
b.WriteString(style.HelpBar().Render("[y] yes · [n/Esc] no"))
```

- [ ] **Step 5: 編譯確認**

```bash
go build ./...
```
預期：無 error

- [ ] **Step 6: 跑全部測試**

```bash
go test ./...
```
預期：全部 PASS

- [ ] **Step 7: Commit**

```bash
git add internal/style/style.go internal/model/menulist.go internal/model/form.go internal/model/confirm.go
git commit -m "refactor(style): 樣式改函式，從 Current 讀色"
```

---

### Task 4: messages.go 加 GlowTickMsg + ThemeChangedMsg

**Files:**
- Modify: `internal/model/messages.go`

- [ ] **Step 1: 加兩個訊息型別**

讀取目前的 `internal/model/messages.go`（現有內容：`PushViewMsg`、`PopViewMsg`、`RunCmdMsg`），在末尾加上：

```go
// GlowTickMsg 驅動邊框脈動動畫（每 600ms 觸發一次）。
type GlowTickMsg struct{}

// ThemeChangedMsg 由 ThemePicker 在確認選擇時送出。
type ThemeChangedMsg struct{ Theme string }
```

- [ ] **Step 2: 編譯確認**

```bash
go build ./...
```
預期：無 error

- [ ] **Step 3: Commit**

```bash
git add internal/model/messages.go
git commit -m "feat(model): 加 GlowTickMsg + ThemeChangedMsg"
```

---

### Task 5: App — glow border + configPath + ThemeChangedMsg handler

**Files:**
- Modify: `internal/model/app.go`
- Modify: `internal/model/app_test.go`
- Modify: `cmd/menu/main.go`

- [ ] **Step 1: 改寫 app.go**

```go
// internal/model/app.go
package model

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/runner"
	"github.com/danielhuang/menu/internal/style"
)

type App struct {
	cfg        *config.Config
	exec       runner.Executor
	configPath string
	stack      []View
	exitCode   int
	lastErr    error
	done       bool
	glowPhase  bool
	windowWidth int
}

func NewApp(cfg *config.Config, ex runner.Executor, configPath string) App {
	title := cfg.Title
	if title == "" {
		title = "menu"
	}
	root := NewMenuList(title, cfg.Items)
	return App{cfg: cfg, exec: ex, configPath: configPath, stack: []View{root}}
}

func (a App) ExitCode() int    { return a.exitCode }
func (a App) LastError() error { return a.lastErr }

func glowTick() tea.Cmd {
	return tea.Tick(600*time.Millisecond, func(_ time.Time) tea.Msg {
		return GlowTickMsg{}
	})
}

func (a App) Init() tea.Cmd {
	var cmds []tea.Cmd
	if len(a.stack) > 0 {
		cmds = append(cmds, a.stack[0].Init())
	}
	cmds = append(cmds, glowTick())
	return tea.Batch(cmds...)
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		a.windowWidth = m.Width
		return a, nil
	case GlowTickMsg:
		a.glowPhase = !a.glowPhase
		return a, glowTick()
	case PushViewMsg:
		a.stack = append(a.stack, m.View)
		return a, a.stack[len(a.stack)-1].Init()
	case PopViewMsg:
		if len(a.stack) > 0 {
			a.stack = a.stack[:len(a.stack)-1]
		}
		if len(a.stack) == 0 {
			return a, tea.Quit
		}
		return a, nil
	case ThemeChangedMsg:
		style.ApplyTheme(m.Theme)
		if a.configPath != "" {
			_ = config.WriteTheme(a.configPath, m.Theme)
		}
		if len(a.stack) > 0 {
			a.stack = a.stack[:len(a.stack)-1]
		}
		return a, nil
	case RunCmdMsg:
		if a.done {
			return a, nil
		}
		cmd, err := runner.Render(m.Item, m.Vars)
		if err != nil {
			a.lastErr = err
			a.exitCode = 1
			return a, tea.Quit
		}
		a.done = true
		return a, a.exec.Exec(cmd)
	case runner.ExecDoneMsg:
		a.exitCode = m.ExitCode
		a.lastErr = m.Err
		return a, tea.Quit
	}

	if a.done || len(a.stack) == 0 {
		return a, nil
	}
	top := a.stack[len(a.stack)-1]
	newTop, cmd := top.Update(msg)
	if v, ok := newTop.(View); ok {
		a.stack[len(a.stack)-1] = v
	}
	return a, cmd
}

func (a App) View() string {
	if len(a.stack) == 0 {
		return ""
	}
	var crumbs []string
	for _, v := range a.stack {
		crumbs = append(crumbs, v.Title())
	}
	header := style.Crumb().Render(strings.Join(crumbs, " › "))
	body := a.stack[len(a.stack)-1].View()
	content := header + "\n" + body

	if a.windowWidth >= 60 {
		return style.BorderStyle(a.glowPhase).
			Width(a.windowWidth - 2).
			Render(content)
	}
	return content
}
```

- [ ] **Step 2: 更新 app_test.go 的 newAppForTest**

把 `newAppForTest` 改為傳入空 configPath：

```go
func newAppForTest(items []config.Item, ex runner.Executor) App {
	cfg := &config.Config{Title: "T", Items: items}
	return NewApp(cfg, ex, "")
}
```

- [ ] **Step 3: 更新 main.go — 傳 configPath + 套用 config.Theme**

```go
// cmd/menu/main.go — run() 函式中，在 cfg 載入後、建立 app 前加：
import "github.com/danielhuang/menu/internal/style"

// ... (原有的 LoadFile + Validate 之後)
style.ApplyTheme(cfg.Theme)

app := model.NewApp(cfg, runner.Real{}, path)
```

完整的 `run()` 函式：

```go
func run() int {
	configFlag := flag.String("config", "", "path to menu.yaml")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: menu [--config PATH]\n")
		fmt.Fprintf(os.Stderr, "Config lookup order: --config flag → $XDG_CONFIG_HOME/menu/menu.yaml → $HOME/.config/menu/menu.yaml\n")
	}
	flag.Parse()

	path, err := config.ResolveConfigPath(*configFlag)
	if err != nil {
		if errors.Is(err, config.ErrConfigNotFound) {
			flag.Usage()
			fmt.Fprintln(os.Stderr, "\nNo config found. See examples/menu.yaml in the source repo for a template.")
			return 2
		}
		fmt.Fprintf(os.Stderr, "menu: %v\n", err)
		return 2
	}

	cfg, err := config.LoadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "menu: %v\n", err)
		return 2
	}
	if errs := config.Validate(cfg); len(errs) > 0 {
		fmt.Fprintf(os.Stderr, "menu: config %s has errors:\n", path)
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "  - %v\n", e)
		}
		return 2
	}

	style.ApplyTheme(cfg.Theme)

	app := model.NewApp(cfg, runner.Real{}, path)
	finalModel, err := tea.NewProgram(app, tea.WithAltScreen()).Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "menu: tui error: %v\n", err)
		return 1
	}
	if a, ok := finalModel.(model.App); ok {
		if e := a.LastError(); e != nil && a.ExitCode() == 0 {
			fmt.Fprintf(os.Stderr, "menu: %v\n", e)
		}
		return a.ExitCode()
	}
	return 0
}
```

注意：加了 `tea.WithAltScreen()` 讓 TUI 進入 alternate screen，才能取得 `tea.WindowSizeMsg`。

- [ ] **Step 4: 跑全部測試**

```bash
go test ./...
```
預期：全部 PASS

- [ ] **Step 5: Commit**

```bash
git add internal/model/app.go internal/model/app_test.go cmd/menu/main.go
git commit -m "feat(app): glow border 動畫 + configPath + ThemeChangedMsg handler"
```

---

### Task 6: ThemePicker view

**Files:**
- Create: `internal/model/theme_picker.go`
- Create: `internal/model/theme_picker_test.go`

> 注意：ThemePicker 必須在 Task 7（MenuList T 鍵）之前實作，否則 menulist.go 的 `NewThemePicker()` 呼叫無法編譯。

- [ ] **Step 1: 寫失敗測試**

```go
// internal/model/theme_picker_test.go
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
	if _, ok := cmd().(PopViewMsg); !ok {
		t.Fatalf("expected PopViewMsg, got %T", cmd())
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
```

- [ ] **Step 2: 跑測試確認失敗**

```bash
go test ./internal/model/... -run TestThemePicker -v
```
預期：`undefined: ThemePicker` 或 `undefined: NewThemePicker`

- [ ] **Step 3: 實作 theme_picker.go**

```go
// internal/model/theme_picker.go
package model

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/danielhuang/menu/internal/style"
)

type ThemePicker struct {
	cursor        int
	originalTheme string
}

func NewThemePicker() ThemePicker {
	cur := 0
	for i, t := range style.AllThemes {
		if t.Name == style.Current.Name {
			cur = i
			break
		}
	}
	return ThemePicker{cursor: cur, originalTheme: style.Current.Name}
}

func (tp ThemePicker) Title() string { return "THEME" }
func (tp ThemePicker) Init() tea.Cmd { return nil }

func (tp ThemePicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return tp, nil
	}
	switch k.Type {
	case tea.KeyDown:
		if tp.cursor < len(style.AllThemes)-1 {
			tp.cursor++
			style.ApplyTheme(style.AllThemes[tp.cursor].Name)
		}
		return tp, nil
	case tea.KeyUp:
		if tp.cursor > 0 {
			tp.cursor--
			style.ApplyTheme(style.AllThemes[tp.cursor].Name)
		}
		return tp, nil
	case tea.KeyEnter:
		selected := style.AllThemes[tp.cursor].Name
		return tp, func() tea.Msg { return ThemeChangedMsg{Theme: selected} }
	case tea.KeyEsc, tea.KeyCtrlC:
		style.ApplyTheme(tp.originalTheme)
		return tp, func() tea.Msg { return PopViewMsg{} }
	}
	return tp, nil
}

var themeDisplayNames = map[string]string{
	"purple-cyan": "紫 ↔ 青",
	"cyan-purple": "青 ↔ 紫",
	"amber":       "琥珀金",
	"green":       "電光綠",
	"rose-mint":   "玫瑰 ↔ 薄荷",
}

func (tp ThemePicker) View() string {
	var b strings.Builder
	b.WriteString(style.Title().Render("選擇色系") + "\n")
	b.WriteString(style.ItemDesc().Render("即時預覽 · ⏎ 套用寫入 · Esc 取消") + "\n\n")

	for i, t := range style.AllThemes {
		swatch1 := lipgloss.NewStyle().Foreground(t.Primary).Render("●")
		swatch2 := lipgloss.NewStyle().Foreground(t.Secondary).Render("●")
		name := themeDisplayNames[t.Name]
		if name == "" {
			name = t.Name
		}
		tag := ""
		if t.Name == tp.originalTheme {
			tag = "  " + style.ItemDesc().Render("[當前]")
		}
		var line string
		if i == tp.cursor {
			line = style.Cursor().String() + swatch1 + swatch2 + " " + style.SelectedItemName().Render(name) + tag
		} else {
			line = style.NoCursor().String() + swatch1 + swatch2 + " " + style.ItemName().Render(name) + tag
		}
		b.WriteString(line + "\n")
	}

	b.WriteString(style.HelpBar().Render("↑↓ 移動 · ⏎ 套用+寫入 · Esc 取消"))
	return b.String()
}
```

- [ ] **Step 4: 跑測試確認通過**

```bash
go test ./internal/model/... -run TestThemePicker -v
```
預期：全部 PASS

- [ ] **Step 5: Commit**

```bash
git add internal/model/theme_picker.go internal/model/theme_picker_test.go
git commit -m "feat(model): ThemePicker view — 即時預覽 + Esc 還原 + Enter 寫入"
```

---

### Task 7: MenuList — 分割面板佈局 + T 鍵推 ThemePicker

**Files:**
- Modify: `internal/model/menulist.go`
- Modify: `internal/model/menulist_test.go`

- [ ] **Step 1: 加 T 鍵測試**

在 `internal/model/menulist_test.go` 末尾加：

```go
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
```

- [ ] **Step 2: 跑測試確認失敗**

```bash
go test ./internal/model/... -run TestMenuList_TKey -v
```
預期：FAIL（T 鍵尚未處理）

- [ ] **Step 3: 改寫 menulist.go View() 為分割面板 + 加 T 鍵處理**

```go
// internal/model/menulist.go
package model

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/style"
)

var (
	newFormView    = func(it config.Item) View { return NewForm(it) }
	newConfirmView = func(it config.Item, vars map[string]string) View { return NewConfirm(it, vars) }
)

type MenuList struct {
	title  string
	items  []config.Item
	cursor int
	filter string
}

func NewMenuList(title string, items []config.Item) MenuList {
	return MenuList{title: title, items: items}
}

func (m MenuList) Title() string { return m.title }
func (m MenuList) Init() tea.Cmd { return nil }

func (m MenuList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.Type {
	case tea.KeyDown:
		return m.moveCursor(1), nil
	case tea.KeyUp:
		return m.moveCursor(-1), nil
	case tea.KeyEsc:
		if m.filter != "" {
			m.filter = ""
			m.cursor = 0
			return m, nil
		}
		return m, func() tea.Msg { return PopViewMsg{} }
	case tea.KeyLeft:
		return m, func() tea.Msg { return PopViewMsg{} }
	case tea.KeyEnter, tea.KeyRight:
		return m, m.activate()
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyBackspace:
		if len(m.filter) > 0 {
			m.filter = m.filter[:len(m.filter)-1]
			m.cursor = 0
		}
		return m, nil
	case tea.KeyRunes:
		s := string(k.Runes)
		if m.filter == "" {
			switch s {
			case "j":
				return m.moveCursor(1), nil
			case "k":
				return m.moveCursor(-1), nil
			case "q":
				return m, tea.Quit
			case "T":
				tp := NewThemePicker()
				return m, func() tea.Msg { return PushViewMsg{View: tp} }
			}
		}
		m.filter += s
		m.cursor = 0
		return m, nil
	}
	return m, nil
}

func (m MenuList) View() string {
	var b strings.Builder
	b.WriteString(style.Title().Render(m.title))
	b.WriteString("\n\n")
	if m.filter != "" {
		b.WriteString(style.FilterPrompt().Render("Filter: ") + m.filter + "\n\n")
	}
	visible := m.visibleItems()
	if len(visible) == 0 {
		b.WriteString(style.HelpBar().Render("(no matches)\n"))
		b.WriteString(style.HelpBar().Render("↑↓/jk move · ⏎ select · ← back · / type to filter · T theme · q quit"))
		return b.String()
	}

	// 分割面板：左列表 + 右預覽
	var listLines []string
	var previewContent string
	const leftWidth = 38

	for i, it := range visible {
		cursor := style.NoCursor().String()
		nameStyle := style.ItemName()
		if i == m.cursor {
			cursor = style.Cursor().String()
			nameStyle = style.SelectedItemName()
			previewContent = cmdPreview(it)
		}
		left := nameStyle.Render(it.Name)
		if it.Desc != "" {
			left += "  " + style.ItemDesc().Render(it.Desc)
		}
		pad := leftWidth - lipgloss.Width(left)
		if pad < 0 {
			pad = 0
		}
		listLines = append(listLines, cursor+left+strings.Repeat(" ", pad))
	}

	listStr := strings.Join(listLines, "\n")
	previewStr := style.PreviewPanel().Render(
		style.FilterPrompt().Render("PREVIEW") + "\n" + previewContent,
	)
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, listStr, previewStr))
	b.WriteString("\n")
	b.WriteString(style.HelpBar().Render("↑↓/jk move · ⏎ select · ← back · / type to filter · T theme · q quit"))
	return b.String()
}

func cmdPreview(it config.Item) string {
	if len(it.Items) > 0 {
		return "▸ submenu"
	}
	if it.Cmd.IsString {
		return it.Cmd.String
	}
	return strings.Join(it.Cmd.Argv, " ")
}

func (m MenuList) visibleItems() []config.Item {
	if m.filter == "" {
		return m.items
	}
	names := make([]string, len(m.items))
	for i, it := range m.items {
		names[i] = it.Name
	}
	matches := fuzzy.Find(m.filter, names)
	out := make([]config.Item, 0, len(matches))
	for _, mt := range matches {
		out = append(out, m.items[mt.Index])
	}
	return out
}

func (m MenuList) moveCursor(d int) MenuList {
	n := len(m.visibleItems())
	if n == 0 {
		return m
	}
	c := m.cursor + d
	if c < 0 {
		c = 0
	}
	if c > n-1 {
		c = n - 1
	}
	m.cursor = c
	return m
}

func (m MenuList) activate() tea.Cmd {
	visible := m.visibleItems()
	if m.cursor >= len(visible) {
		return nil
	}
	it := visible[m.cursor]
	if len(it.Items) > 0 {
		child := NewMenuList(it.Name, it.Items)
		return func() tea.Msg { return PushViewMsg{View: child} }
	}
	if len(it.Vars) > 0 {
		v := newFormView(it)
		return func() tea.Msg { return PushViewMsg{View: v} }
	}
	if it.Confirm {
		v := newConfirmView(it, map[string]string{})
		return func() tea.Msg { return PushViewMsg{View: v} }
	}
	return func() tea.Msg { return RunCmdMsg{Item: it, Vars: map[string]string{}} }
}
```

- [ ] **Step 4: 跑測試確認通過**

```bash
go test ./internal/model/... -run TestMenuList -v
```
預期：全部 PASS（包含 T 鍵測試）

- [ ] **Step 5: 跑全部測試**

```bash
go test ./...
```
預期：全部 PASS

- [ ] **Step 6: Commit**

```bash
git add internal/model/menulist.go internal/model/menulist_test.go
git commit -m "feat(menulist): 分割面板佈局 + T 鍵推 ThemePicker"
```

---

### Task 8: Build + 手動驗收

- [ ] **Step 1: Build**

```bash
go build -o menu ./cmd/menu
```

- [ ] **Step 2: 啟動並手動驗收以下行為**

```bash
./menu
```

驗收清單：
- [ ] 畫面有 glow 邊框，邊框顏色在兩色之間緩慢脈動
- [ ] 游標移動時右側 PREVIEW 面板即時顯示對應指令
- [ ] 按 `T` 鍵跳出 ThemePicker，顯示 5 個主題 + 色票
- [ ] ThemePicker 上下移動時整個 UI 即時換色
- [ ] ThemePicker 按 Esc → 還原原本色系
- [ ] ThemePicker 按 Enter → 套用並寫回 config，下次啟動沿用
- [ ] 選 leaf 後正常執行指令，exit code 正確傳遞

- [ ] **Step 3: 安裝**

```bash
go install ./cmd/menu
```

- [ ] **Step 4: Commit（若 Step 2 需要 bugfix，先 fix 再 commit）**

```bash
git add -A
git commit -m "build: 最終手動驗收通過"
```
