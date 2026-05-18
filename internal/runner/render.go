package runner

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"

	shellwords "github.com/mattn/go-shellwords"

	"github.com/danielhuang/menu/internal/config"
)

var placeholderRe = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*\}\}`)

// Render 把 item + 變數值產出 *exec.Cmd，但不執行。
func Render(it config.Item, vars map[string]string) (*exec.Cmd, error) {
	values := resolveValues(it.Vars, vars)

	var cmd *exec.Cmd
	switch {
	case it.Shell:
		s := it.Cmd.String
		if !it.Cmd.IsString {
			s = strings.Join(it.Cmd.Argv, " ")
		}
		expanded, err := expandShell(s, values)
		if err != nil {
			return nil, err
		}
		cmd = exec.Command("bash", "-c", expanded)
	case !it.Cmd.IsString:
		argv := make([]string, len(it.Cmd.Argv))
		for i, tok := range it.Cmd.Argv {
			x, err := expandLiteral(tok, values)
			if err != nil {
				return nil, err
			}
			argv[i] = x
		}
		if len(argv) == 0 {
			return nil, fmt.Errorf("empty command")
		}
		cmd = exec.Command(argv[0], argv[1:]...)
	default:
		tokens, err := shellwords.Parse(it.Cmd.String)
		if err != nil {
			return nil, fmt.Errorf("parse cmd string: %w", err)
		}
		for i, tok := range tokens {
			x, err := expandLiteral(tok, values)
			if err != nil {
				return nil, err
			}
			tokens[i] = x
		}
		if len(tokens) == 0 {
			return nil, fmt.Errorf("empty command")
		}
		cmd = exec.Command(tokens[0], tokens[1:]...)
	}

	if it.Cwd != "" {
		dir, err := expandHome(it.Cwd)
		if err != nil {
			return nil, err
		}
		cmd.Dir = dir
	}
	return cmd, nil
}

func resolveValues(declared []config.Var, supplied map[string]string) map[string]string {
	out := make(map[string]string, len(declared))
	for _, v := range declared {
		if val, ok := supplied[v.Name]; ok {
			out[v.Name] = val
		} else if v.Default != "" {
			out[v.Name] = v.Default
		} else {
			out[v.Name] = ""
		}
	}
	return out
}

// expandLiteral 把字串中的 {{var}} 換成 raw 變數值（不做 shell escape）。
func expandLiteral(s string, vars map[string]string) (string, error) {
	var missing string
	out := placeholderRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := placeholderRe.FindStringSubmatch(m)
		name := sub[1]
		val, ok := vars[name]
		if !ok {
			missing = name
			return m
		}
		return val
	})
	if missing != "" {
		return "", fmt.Errorf("undeclared variable %q at render time", missing)
	}
	return out, nil
}

// expandShell 把字串中的 {{var}} 換成 shell-quoted 值。
func expandShell(s string, vars map[string]string) (string, error) {
	var missing string
	out := placeholderRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := placeholderRe.FindStringSubmatch(m)
		name := sub[1]
		val, ok := vars[name]
		if !ok {
			missing = name
			return m
		}
		return shellQuote(val)
	})
	if missing != "" {
		return "", fmt.Errorf("undeclared variable %q at render time", missing)
	}
	return out, nil
}

// shellQuote 對任意字串做 POSIX shell single-quote escape。
func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func expandHome(p string) (string, error) {
	if !strings.HasPrefix(p, "~") {
		return p, nil
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		home := os.Getenv("HOME")
		if home == "" {
			u, err := user.Current()
			if err != nil {
				return "", err
			}
			home = u.HomeDir
		}
		if p == "~" {
			return home, nil
		}
		return filepath.Join(home, p[2:]), nil
	}
	rest := p[1:]
	slash := strings.Index(rest, "/")
	var name, tail string
	if slash < 0 {
		name = rest
	} else {
		name = rest[:slash]
		tail = rest[slash+1:]
	}
	u, err := user.Lookup(name)
	if err != nil {
		return "", err
	}
	if tail == "" {
		return u.HomeDir, nil
	}
	return filepath.Join(u.HomeDir, tail), nil
}
