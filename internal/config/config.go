package config

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Title string `yaml:"title,omitempty"`
	Theme string `yaml:"theme,omitempty"`
	Items []Item `yaml:"items"`
}

type Item struct {
	Name    string  `yaml:"name"`
	Desc    string  `yaml:"desc,omitempty"`
	Items   []Item  `yaml:"items,omitempty"`
	Cmd     CmdSpec `yaml:"cmd,omitempty"`
	Shell   bool    `yaml:"shell,omitempty"`
	Cwd     string  `yaml:"cwd,omitempty"`
	Confirm bool    `yaml:"confirm,omitempty"`
	Vars    []Var   `yaml:"vars,omitempty"`

	Line int `yaml:"-"`
}

type Var struct {
	Name    string   `yaml:"name"`
	Prompt  string   `yaml:"prompt,omitempty"`
	Type    string   `yaml:"type"`
	Default string   `yaml:"default,omitempty"`
	Options []string `yaml:"options,omitempty"`
}

type CmdSpec struct {
	IsString bool
	String   string
	Argv     []string
}

func (c *CmdSpec) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		c.IsString = true
		c.String = node.Value
		return nil
	case yaml.SequenceNode:
		c.IsString = false
		return node.Decode(&c.Argv)
	default:
		return fmt.Errorf("line %d: cmd must be string or list", node.Line)
	}
}

func (c CmdSpec) IsZero() bool { return !c.IsString && len(c.Argv) == 0 }

func LoadReader(r io.Reader) (*Config, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err == nil {
		stampLines(&root, cfg.Items)
	}
	return &cfg, nil
}

func LoadFile(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return LoadReader(f)
}

func stampLines(root *yaml.Node, items []Item) {
	itemsNode := findKey(root, "items")
	if itemsNode == nil {
		return
	}
	stampItems(itemsNode, items)
}

func findKey(n *yaml.Node, key string) *yaml.Node {
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		return findKey(n.Content[0], key)
	}
	if n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func stampItems(seq *yaml.Node, items []Item) {
	if seq.Kind != yaml.SequenceNode {
		return
	}
	for i := 0; i < len(seq.Content) && i < len(items); i++ {
		items[i].Line = seq.Content[i].Line
		if child := findKey(seq.Content[i], "items"); child != nil {
			stampItems(child, items[i].Items)
		}
	}
}
