package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/model"
	"github.com/danielhuang/menu/internal/runner"
	"github.com/danielhuang/menu/internal/style"
)

func main() {
	os.Exit(run())
}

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
