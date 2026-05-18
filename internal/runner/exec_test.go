package runner

import (
	"errors"
	"os/exec"
	"testing"
)

func TestExitCodeFromError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"nil err", nil, 0},
		{"generic err", errors.New("boom"), 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ExitCodeFromError(tc.err); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestExitCodeFromError_ExitErrUsesProcessState(t *testing.T) {
	cmd := exec.Command("bash", "-c", "exit 17")
	err := cmd.Run()
	if got := ExitCodeFromError(err); got != 17 {
		t.Errorf("got %d, want 17", got)
	}
}

func TestExecNotFound(t *testing.T) {
	cmd := exec.Command("definitely-not-a-real-command-xyz")
	err := cmd.Start()
	if err == nil {
		t.Skip("environment somehow has this command")
	}
	if got := ExitCodeFromError(err); got != 127 {
		t.Errorf("got %d, want 127", got)
	}
}
