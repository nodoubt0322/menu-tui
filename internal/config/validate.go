package config

import (
	"fmt"
	"regexp"
)

const maxDepth = 3

var placeholderRe = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*\}\}`)

// Validate 一次列出所有錯誤；空 slice = 全部通過。
func Validate(cfg *Config) []error {
	var errs []error
	walk(cfg.Items, 1, &errs)
	return errs
}

func walk(items []Item, depth int, errs *[]error) {
	for i := range items {
		it := &items[i]
		if it.Name == "" {
			*errs = append(*errs, fmt.Errorf("line %d: item name is required", it.Line))
		}
		hasChildren := len(it.Items) > 0
		hasCmd := !it.Cmd.IsZero()
		switch {
		case hasChildren && hasCmd:
			*errs = append(*errs, fmt.Errorf("line %d: item %q cannot have both items and cmd", it.Line, it.Name))
		case !hasChildren && !hasCmd:
			*errs = append(*errs, fmt.Errorf("line %d: item %q must have either items or cmd", it.Line, it.Name))
		}
		if hasChildren {
			if it.Shell || it.Confirm || it.Cwd != "" || len(it.Vars) > 0 {
				*errs = append(*errs, fmt.Errorf("line %d: group %q must not set shell/confirm/cwd/vars", it.Line, it.Name))
			}
			if depth+1 > maxDepth {
				*errs = append(*errs, fmt.Errorf("line %d: nesting depth exceeds %d at %q", it.Line, maxDepth, it.Name))
			} else {
				walk(it.Items, depth+1, errs)
			}
			continue
		}
		validateLeaf(it, errs)
	}
}

func validateLeaf(it *Item, errs *[]error) {
	declared := make(map[string]bool, len(it.Vars))
	for _, v := range it.Vars {
		if v.Name == "" {
			*errs = append(*errs, fmt.Errorf("line %d: var name is required in %q", it.Line, it.Name))
			continue
		}
		if declared[v.Name] {
			*errs = append(*errs, fmt.Errorf("line %d: duplicate var %q in %q", it.Line, v.Name, it.Name))
		}
		declared[v.Name] = true
		switch v.Type {
		case "input":
			// ok
		case "select":
			if len(v.Options) == 0 {
				*errs = append(*errs, fmt.Errorf("line %d: select var %q must list options in %q", it.Line, v.Name, it.Name))
			} else if v.Default != "" && !contains(v.Options, v.Default) {
				*errs = append(*errs, fmt.Errorf("line %d: var %q default %q not in options in %q", it.Line, v.Name, v.Default, it.Name))
			}
		default:
			*errs = append(*errs, fmt.Errorf("line %d: var %q has invalid var type %q (want input|select)", it.Line, v.Name, v.Type))
		}
	}
	used := collectPlaceholders(it.Cmd)
	for name := range used {
		if !declared[name] {
			*errs = append(*errs, fmt.Errorf("line %d: %q references undeclared variable %q", it.Line, it.Name, name))
		}
	}
}

func collectPlaceholders(c CmdSpec) map[string]struct{} {
	out := map[string]struct{}{}
	scan := func(s string) {
		for _, m := range placeholderRe.FindAllStringSubmatch(s, -1) {
			out[m[1]] = struct{}{}
		}
	}
	if c.IsString {
		scan(c.String)
	} else {
		for _, a := range c.Argv {
			scan(a)
		}
	}
	return out
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
