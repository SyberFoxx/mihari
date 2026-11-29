package theme

import "testing"

func TestByNameFallsBackToTheFirstPalette(t *testing.T) {
	if got := ByName("does-not-exist"); got.Name != Builtin[0].Name {
		t.Errorf("got %q, want %q", got.Name, Builtin[0].Name)
	}
	if got := ByName("nord"); got.Name != "nord" {
		t.Errorf("got %q, want nord", got.Name)
	}
}

func TestNextCyclesAndWraps(t *testing.T) {
	last := Builtin[len(Builtin)-1].Name
	if got := Next(last); got.Name != Builtin[0].Name {
		t.Errorf("after the last palette, got %q, want %q", got.Name, Builtin[0].Name)
	}
	if got := Next("unknown"); got.Name != Builtin[0].Name {
		t.Errorf("unknown name should start at the first palette, got %q", got.Name)
	}
}

func TestEveryPaletteIsComplete(t *testing.T) {
	for _, p := range Builtin {
		if p.Name == "" {
			t.Error("a palette has no name")
		}
		for label, colour := range map[string]string{
			"accent": p.Accent, "accent2": p.Accent2, "dim": p.Dim, "text": p.Text,
			"ok": p.Ok, "warn": p.Warn, "bad": p.Bad, "selbg": p.SelBg, "selfg": p.SelFg,
		} {
			if len(colour) != 7 || colour[0] != '#' {
				t.Errorf("%s.%s = %q, want a #rrggbb colour", p.Name, label, colour)
			}
		}
	}
}
