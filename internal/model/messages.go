package model

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
)

// View 是堆疊內所有 sub-model 的共通介面。
type View interface {
	tea.Model
	Title() string
}

// PushViewMsg 推一個新 view 到堆疊頂端。
type PushViewMsg struct{ View View }

// PopViewMsg 彈出堆疊頂端的 view。
type PopViewMsg struct{}

// RunCmdMsg 表示「使用者確認執行這個 leaf，請拿去 ExecProcess」。
type RunCmdMsg struct {
	Item config.Item
	Vars map[string]string
}

// GlowTickMsg 驅動邊框脈動動畫（每 600ms 觸發一次）。
type GlowTickMsg struct{}

// ThemeChangedMsg 由 ThemePicker 在確認選擇時送出。
type ThemeChangedMsg struct{ Theme string }
