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

func TestRotateKeepsThePaletteAndMovesTheHue(t *testing.T) {
	const accent = "#4f9cf9" // starlight

	// No rotation is the same colour, up to the rounding of the round trip.
	same := Rotate(accent, 0)
	r1, g1, b1, _ := parseHex(accent)
	r2, g2, b2, ok := parseHex(same)
	if !ok {
		t.Fatalf("Rotate returned %q, which is not a colour", same)
	}
	if abs(r1-r2) > 1 || abs(g1-g2) > 1 || abs(b1-b2) > 1 {
		t.Errorf("Rotate(0) = %s, want %s", same, accent)
	}

	// A full turn comes back to the same place.
	if full := Rotate(accent, 360); full != same {
		t.Errorf("Rotate(360) = %s, want %s", full, same)
	}

	// Two names that rotate differently must not land on the same colour.
	if Rotate(accent, 40) == Rotate(accent, 200) {
		t.Error("different rotations produced the same colour")
	}

	// An unreadable input is returned untouched instead of guessed.
	if got := Rotate("not-a-colour", 90); got != "not-a-colour" {
		t.Errorf("Rotate(bad) = %q, want the input", got)
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func TestResolveCarriesTheFrame(t *testing.T) {
	base := ByName("tokyonight")
	inherited := Resolve(Theme{Name: "mine", Extends: "tokyonight"})
	if inherited.Border != base.Border {
		t.Errorf("an extended palette lost its frame: %q, want %q", inherited.Border, base.Border)
	}

	own := Resolve(Theme{Name: "mine", Extends: "starlight", Border: "ascii"})
	if own.Border != "ascii" {
		t.Errorf("a palette that names its frame should keep it, got %q", own.Border)
	}
}
