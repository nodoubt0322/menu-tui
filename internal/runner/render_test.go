package runner

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielhuang/menu/internal/config"
)

func argvItem(cmd []string, vars ...config.Var) config.Item {
	return config.Item{Name: "x", Cmd: config.CmdSpec{Argv: cmd}, Vars: vars}
}

func TestRender_ArgvInterpolation(t *testing.T) {
	it := argvItem([]string{"docker", "logs", "-f", "{{c}}"}, config.Var{Name: "c", Type: "input"})
	cmd, err := Render(it, map[string]string{"c": "my-app"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := []string{"docker", "logs", "-f", "my-app"}
	got := cmd.Args
	if len(got) != len(want) {
		t.Fatalf("args = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("args[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestRender_ArgvIsShellSafe(t *testing.T) {
	it := argvItem([]string{"echo", "{{v}}"}, config.Var{Name: "v", Type: "input"})
	cmd, err := Render(it, map[string]string{"v": "; rm -rf /"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(cmd.Args) != 2 {
		t.Fatalf("args = %v, want 2 elements", cmd.Args)
	}
	if cmd.Args[1] != "; rm -rf /" {
		t.Errorf("args[1] = %q, want literal", cmd.Args[1])
	}
}

func TestRender_StringNotShell(t *testing.T) {
	it := config.Item{
		Name: "x",
		Cmd:  config.CmdSpec{IsString: true, String: "echo  hello  {{w}}"},
		Vars: []config.Var{{Name: "w", Type: "input"}},
	}
	cmd, err := Render(it, map[string]string{"w": "world"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := []string{"echo", "hello", "world"}
	if strings.Join(cmd.Args, "|") != strings.Join(want, "|") {
		t.Errorf("args = %v, want %v", cmd.Args, want)
	}
}

func TestRender_ShellMode(t *testing.T) {
	it := config.Item{
		Name:  "x",
		Cmd:   config.CmdSpec{IsString: true, String: "du -sh * | sort -h {{filter}}"},
		Shell: true,
		Vars:  []config.Var{{Name: "filter", Type: "input"}},
	}
	cmd, err := Render(it, map[string]string{"filter": "K"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if filepath.Base(cmd.Args[0]) != "bash" {
		t.Errorf("argv[0] = %q, want bash", cmd.Args[0])
	}
	if cmd.Args[1] != "-c" {
		t.Errorf("argv[1] = %q, want -c", cmd.Args[1])
	}
	if !strings.Contains(cmd.Args[2], "du -sh") || !strings.Contains(cmd.Args[2], "K") {
		t.Errorf("argv[2] = %q", cmd.Args[2])
	}
}

func TestRender_ShellEscapesValues(t *testing.T) {
	it := config.Item{
		Name:  "x",
		Cmd:   config.CmdSpec{IsString: true, String: "echo {{v}}"},
		Shell: true,
		Vars:  []config.Var{{Name: "v", Type: "input"}},
	}
	cmd, err := Render(it, map[string]string{"v": "$(rm -rf /)"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	// 期待 shellQuote 把值包成 single-quoted；不應出現裸 $( 序列
	if !strings.Contains(cmd.Args[2], "'$(rm -rf /)'") {
		t.Errorf("shell mode should single-quote value, got %q", cmd.Args[2])
	}
}

func TestRender_CwdTildeExpansion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	it := config.Item{
		Name: "x",
		Cmd:  config.CmdSpec{Argv: []string{"pwd"}},
		Cwd:  "~/sub",
	}
	cmd, err := Render(it, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := filepath.Join(home, "sub")
	if cmd.Dir != want {
		t.Errorf("cmd.Dir = %q, want %q", cmd.Dir, want)
	}
}

func TestRender_CwdNotCheckedForExistence(t *testing.T) {
	it := config.Item{
		Name: "x",
		Cmd:  config.CmdSpec{Argv: []string{"pwd"}},
		Cwd:  "/definitely/does/not/exist",
	}
	if _, err := Render(it, nil); err != nil {
		t.Errorf("Render returned err for missing cwd, want nil: %v", err)
	}
}

func TestRender_DefaultsApplied(t *testing.T) {
	it := argvItem([]string{"echo", "{{w}}"}, config.Var{Name: "w", Type: "input", Default: "hi"})
	cmd, err := Render(it, map[string]string{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if cmd.Args[1] != "hi" {
		t.Errorf("args[1] = %q, want hi", cmd.Args[1])
	}
}
