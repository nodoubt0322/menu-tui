package config

import (
	"strings"
	"testing"
)

func loadOrFatal(t *testing.T, src string) *Config {
	t.Helper()
	cfg, err := LoadReader(strings.NewReader(src))
	if err != nil {
		t.Fatalf("LoadReader: %v", err)
	}
	return cfg
}

func TestValidate_Valid(t *testing.T) {
	cfg := loadOrFatal(t, `
items:
  - name: "G"
    items:
      - name: "Leaf"
        cmd: ["echo", "{{n}}"]
        vars:
          - {name: n, type: input}
`)
	if errs := Validate(cfg); len(errs) != 0 {
		t.Fatalf("Validate returned %v, want no errors", errs)
	}
}

func TestValidate_Errors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"depth too deep",
			`
items:
  - name: A
    items:
      - name: B
        items:
          - name: C
            items:
              - name: D
                cmd: ["echo"]
`,
			"nesting depth",
		},
		{
			"both items and cmd",
			`
items:
  - name: A
    cmd: ["echo"]
    items:
      - name: B
        cmd: ["echo"]
`,
			"cannot have both",
		},
		{
			"undeclared placeholder",
			`
items:
  - name: A
    cmd: ["echo", "{{x}}"]
`,
			"undeclared variable",
		},
		{
			"select without options",
			`
items:
  - name: A
    cmd: ["echo", "{{x}}"]
    vars:
      - {name: x, type: select}
`,
			"select var",
		},
		{
			"select default not in options",
			`
items:
  - name: A
    cmd: ["echo", "{{x}}"]
    vars:
      - {name: x, type: select, options: [a, b], default: c}
`,
			"default",
		},
		{
			"invalid var type",
			`
items:
  - name: A
    cmd: ["echo", "{{x}}"]
    vars:
      - {name: x, type: dropdown}
`,
			"var type",
		},
		{
			"empty name",
			`
items:
  - name: ""
    cmd: ["echo"]
`,
			"name",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := loadOrFatal(t, tc.src)
			errs := Validate(cfg)
			if len(errs) == 0 {
				t.Fatalf("Validate returned no errors, want one containing %q", tc.want)
			}
			joined := joinErrs(errs)
			if !strings.Contains(joined, tc.want) {
				t.Errorf("errors = %s, want substring %q", joined, tc.want)
			}
		})
	}
}

func TestValidate_AllErrorsListed(t *testing.T) {
	cfg := loadOrFatal(t, `
items:
  - name: ""
    cmd: ["echo"]
  - name: B
    cmd: ["echo", "{{x}}"]
`)
	errs := Validate(cfg)
	if len(errs) < 2 {
		t.Fatalf("got %d errors, want >=2: %v", len(errs), errs)
	}
}

func joinErrs(errs []error) string {
	parts := make([]string, len(errs))
	for i, e := range errs {
		parts[i] = e.Error()
	}
	return strings.Join(parts, "\n")
}
