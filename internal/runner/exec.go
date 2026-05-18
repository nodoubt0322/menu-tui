package runner

import (
	"errors"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

// ExecDoneMsg 由執行完成回呼送回 bubbletea。
type ExecDoneMsg struct {
	Err      error
	ExitCode int
}

// Executor 抽象「執行一個 exec.Cmd 並回報結果」。
type Executor interface {
	Exec(cmd *exec.Cmd) tea.Cmd
}

// Real 用 tea.ExecProcess 暫時把 tty 還給子程序。
type Real struct{}

func (Real) Exec(cmd *exec.Cmd) tea.Cmd {
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return ExecDoneMsg{Err: err, ExitCode: ExitCodeFromError(err)}
	})
}

// ExitCodeFromError 把錯誤映射成退出碼。
//
//	nil             → 0
//	*exec.ExitError → ProcessState.ExitCode()
//	找不到執行檔     → 127
//	其他            → 1
func ExitCodeFromError(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	var pe *exec.Error
	if errors.As(err, &pe) {
		return 127
	}
	if errors.Is(err, exec.ErrNotFound) {
		return 127
	}
	return 1
}
