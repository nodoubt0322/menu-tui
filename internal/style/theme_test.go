package style

import "testing"

func TestApplyTheme_Valid(t *testing.T) {
	ApplyTheme("amber")
	if Current.Name != "amber" {
		t.Errorf("Current.Name = %q, want amber", Current.Name)
	}
	if Current.Primary != "#ff9500" {
		t.Errorf("Current.Primary = %q, want #ff9500", Current.Primary)
	}
}

func TestApplyTheme_Invalid_FallsBackToPurpleCyan(t *testing.T) {
	ApplyTheme("amber")
	ApplyTheme("does-not-exist")
	if Current.Name != "purple-cyan" {
		t.Errorf("Current.Name = %q, want purple-cyan", Current.Name)
	}
}

func TestApplyTheme_AllThemesExist(t *testing.T) {
	for _, name := range []string{"purple-cyan", "cyan-purple", "amber", "green", "rose-mint"} {
		ApplyTheme(name)
		if Current.Name != name {
			t.Errorf("ApplyTheme(%q): Current.Name = %q", name, Current.Name)
		}
	}
}
