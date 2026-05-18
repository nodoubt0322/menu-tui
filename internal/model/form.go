package model

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/danielhuang/menu/internal/config"
	"github.com/danielhuang/menu/internal/style"
)

type Form struct {
	item    config.Item
	cur     int
	inputs  []textinput.Model
	selects []*int
}

func NewForm(item config.Item) Form {
	f := Form{item: item}
	f.inputs = make([]textinput.Model, len(item.Vars))
	f.selects = make([]*int, len(item.Vars))
	for i, v := range item.Vars {
		switch v.Type {
		case "input":
			ti := textinput.New()
			ti.Prompt = "> "
			ti.SetValue(v.Default)
			ti.Placeholder = v.Prompt
			if i == 0 {
				ti.Focus()
			}
			f.inputs[i] = ti
		case "select":
			idx := 0
			if v.Default != "" {
				for j, o := range v.Options {
					if o == v.Default {
						idx = j
						break
					}
				}
			}
			f.selects[i] = &idx
		}
	}
	return f
}

func (f Form) Title() string { return f.item.Name }
func (f Form) Init() tea.Cmd { return textinput.Blink }

func (f Form) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return f.updateField(msg)
	}
	switch k.Type {
	case tea.KeyEsc:
		return f, func() tea.Msg { return PopViewMsg{} }
	case tea.KeyCtrlC:
		return f, tea.Quit
	case tea.KeyTab, tea.KeyEnter:
		if f.cur < len(f.item.Vars)-1 {
			f = f.advance(1)
			return f, nil
		}
		return f, f.submit()
	case tea.KeyShiftTab, tea.KeyUp:
		if f.cur > 0 {
			f = f.advance(-1)
		}
		return f, nil
	case tea.KeyLeft:
		if f.isSelect(f.cur) {
			f = f.shiftSelect(-1)
			return f, nil
		}
		return f.updateField(msg)
	case tea.KeyRight:
		if f.isSelect(f.cur) {
			f = f.shiftSelect(1)
			return f, nil
		}
		return f.updateField(msg)
	}
	return f.updateField(msg)
}

func (f Form) updateField(msg tea.Msg) (tea.Model, tea.Cmd) {
	if f.isSelect(f.cur) {
		return f, nil
	}
	var cmd tea.Cmd
	f.inputs[f.cur], cmd = f.inputs[f.cur].Update(msg)
	return f, cmd
}

func (f Form) advance(delta int) Form {
	if !f.isSelect(f.cur) {
		f.inputs[f.cur].Blur()
	}
	f.cur += delta
	if !f.isSelect(f.cur) {
		f.inputs[f.cur].Focus()
	}
	return f
}

func (f Form) isSelect(i int) bool {
	return i < len(f.item.Vars) && f.item.Vars[i].Type == "select"
}

func (f Form) shiftSelect(d int) Form {
	idx := f.selects[f.cur]
	opts := f.item.Vars[f.cur].Options
	n := len(opts)
	if n == 0 {
		return f
	}
	v := (*idx + d + n) % n
	*idx = v
	return f
}

func (f Form) submit() tea.Cmd {
	vars := f.collect()
	if f.item.Confirm {
		v := newConfirmView(f.item, vars)
		return func() tea.Msg { return PushViewMsg{View: v} }
	}
	return func() tea.Msg { return RunCmdMsg{Item: f.item, Vars: vars} }
}

func (f Form) collect() map[string]string {
	out := make(map[string]string, len(f.item.Vars))
	for i, v := range f.item.Vars {
		switch v.Type {
		case "input":
			out[v.Name] = f.inputs[i].Value()
		case "select":
			idx := *f.selects[i]
			if idx >= 0 && idx < len(v.Options) {
				out[v.Name] = v.Options[idx]
			}
		}
	}
	return out
}

func (f Form) View() string {
	var b strings.Builder
	b.WriteString(style.Title.Render(f.item.Name) + "\n")
	b.WriteString(style.CmdPreview.Render(cmdPreview(f.item)) + "\n\n")
	for i, v := range f.item.Vars {
		label := v.Prompt
		if label == "" {
			label = v.Name
		}
		b.WriteString(style.FormLabel.Render(label) + "\n")
		switch v.Type {
		case "input":
			b.WriteString(f.inputs[i].View() + "\n\n")
		case "select":
			idx := *f.selects[i]
			parts := make([]string, len(v.Options))
			for j, o := range v.Options {
				marker := "( )"
				if j == idx {
					marker = "(•)"
				}
				if j == idx && i == f.cur {
					parts[j] = style.FormChosen.Render(marker + " " + o)
				} else {
					parts[j] = marker + " " + o
				}
			}
			b.WriteString("  " + strings.Join(parts, "    ") + "\n\n")
		}
	}
	b.WriteString(style.HelpBar.Render("⏎ next/run · ⇧⏎ back · ←→ choose · Esc cancel"))
	return b.String()
}
