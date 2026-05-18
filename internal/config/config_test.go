package config

import (
	"strings"
	"testing"
)

func TestLoad_Simple(t *testing.T) {
	src := `
title: "Toolbox"
items:
  - name: "List containers"
    cmd: ["docker", "ps", "-a"]
  - name: "Disk usage"
    cmd: "du -sh * | sort -h"
    shell: true
`
	cfg, err := LoadReader(strings.NewReader(src))
	if err != nil {
		t.Fatalf("LoadReader: %v", err)
	}
	if cfg.Title != "Toolbox" {
		t.Errorf("Title = %q, want Toolbox", cfg.Title)
	}
	if len(cfg.Items) != 2 {
		t.Fatalf("len(Items) = %d, want 2", len(cfg.Items))
	}
	first := cfg.Items[0]
	if first.Cmd.IsString {
		t.Error("first item Cmd.IsString = true, want false")
	}
	if got := first.Cmd.Argv; len(got) != 3 || got[0] != "docker" {
		t.Errorf("Cmd.Argv = %v, want [docker ps -a]", got)
	}
	second := cfg.Items[1]
	if !second.Cmd.IsString {
		t.Error("second item Cmd.IsString = false, want true")
	}
	if !second.Shell {
		t.Error("second item Shell = false, want true")
	}
}

func TestLoad_Vars(t *testing.T) {
	src := `
items:
  - name: "Logs"
    cmd: ["docker", "logs", "-f", "{{c}}"]
    vars:
      - name: c
        prompt: "Container"
        type: input
      - name: shell
        type: select
        options: ["bash", "sh"]
        default: bash
`
	cfg, err := LoadReader(strings.NewReader(src))
	if err != nil {
		t.Fatalf("LoadReader: %v", err)
	}
	vars := cfg.Items[0].Vars
	if len(vars) != 2 {
		t.Fatalf("len(vars) = %d, want 2", len(vars))
	}
	if vars[0].Name != "c" || vars[0].Type != "input" {
		t.Errorf("vars[0] = %+v", vars[0])
	}
	if vars[1].Type != "select" || len(vars[1].Options) != 2 || vars[1].Default != "bash" {
		t.Errorf("vars[1] = %+v", vars[1])
	}
}
