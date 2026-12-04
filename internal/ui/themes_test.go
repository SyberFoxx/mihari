package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/theme"
)

func TestRepoAccentIsStableAndFollowsThePalette(t *testing.T) {
	theme.Reset()
	setTheme(theme.ByName("starlight"))
	defer setTheme(theme.Builtin[0])

	const name = "downlink"
	first := repoAccentHex(name)
	if first != repoAccentHex(name) {
		t.Fatalf("the same name wore two colours: %s then %s", first, repoAccentHex(name))
	}
	if len(first) != 7 || !strings.HasPrefix(first, "#") {
		t.Fatalf("repoAccentHex(%q) = %q, want #rrggbb", name, first)
	}

	// A realistic list must not collapse into one colour.
	seen := map[string]bool{}
	for _, repo := range []string{
		"downlink", "mihari", "nerea", "gamehost", "novela-repo", "ascii-wall",
		"portfolio", "SyberFoxx", "kdashboard", "osrs_exchange", "ibori_quickshell",
		"GERA-LINK", "mh-overlay", "orbita", "tinta", "Aether_Strike",
	} {
		seen[repoAccentHex(repo)] = true
	}
	if len(seen) < 10 {
		t.Errorf("16 repositories produced only %d colours", len(seen))
	}

	// The hue belongs to the palette: another theme paints another colour.
	setTheme(theme.ByName("gruvbox"))
	if repoAccentHex(name) == first {
		t.Error("the accent did not follow the palette")
	}
}

func TestThemePickerPreviewsAndOnlySavesOnEnter(t *testing.T) {
	theme.Reset()
	setTheme(theme.ByName("starlight"))
	defer setTheme(theme.Builtin[0])

	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{w: 110, h: 30, states: demoStates(now), fetchedAt: now}
	saved := ""
	m.onTheme = func(name string) { saved = name }

	next, _ := m.Update(press("t"))
	m = next.(Model)
	if m.mode != modeThemes {
		t.Fatalf("t should open the picker, mode = %d", m.mode)
	}
	if Current.Name != "starlight" {
		t.Fatalf("opening the picker changed the palette to %q", Current.Name)
	}

	// Moving the selection previews, without writing the config.
	next, _ = m.Update(press("down"))
	preview := next.(Model)
	if preview.mode != modeThemes {
		t.Errorf("previewing should keep the picker open, mode = %d", preview.mode)
	}
	if Current.Name == "starlight" {
		t.Error("moving the selection did not preview the next palette")
	}
	if saved != "" {
		t.Errorf("previewing saved the palette %q", saved)
	}

	// esc restores what was active and writes nothing.
	next, _ = preview.Update(press("esc"))
	if got := next.(Model); got.mode != modeNormal {
		t.Errorf("esc should close the picker, mode = %d", got.mode)
	}
	if Current.Name != "starlight" {
		t.Errorf("esc left the palette at %q, want starlight", Current.Name)
	}
	if saved != "" {
		t.Errorf("esc saved the palette %q", saved)
	}

	// enter keeps the previewed palette and persists it once.
	next, _ = m.Update(press("down"))
	m = next.(Model)
	want := Current.Name
	next, _ = m.Update(press("enter"))
	if got := next.(Model); got.mode != modeNormal {
		t.Errorf("enter should close the picker, mode = %d", got.mode)
	}
	if Current.Name != want {
		t.Errorf("enter changed the preview from %q to %q", want, Current.Name)
	}
	if saved != want {
		t.Errorf("enter saved %q, want %q", saved, want)
	}
}

func TestThemePickerKeepsTheFrameWidth(t *testing.T) {
	theme.Reset()
	defer setTheme(theme.Builtin[0])

	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	for _, width := range []int{140, 120, 100} {
		m := Model{w: width, h: 30, states: demoStates(now), fetchedAt: now, mode: modeThemes}
		lines := strings.Split(m.View(), "\n")
		if len(lines) != m.h {
			t.Fatalf("w=%d: %d lines, want %d", width, len(lines), m.h)
		}
		for i, line := range lines[:len(lines)-1] {
			if got := lipgloss.Width(line); got != width {
				t.Errorf("w=%d line %d: width %d, want %d", width, i, got, width)
			}
		}
	}
}

func TestPickerAsksForFreshThemes(t *testing.T) {
	theme.Reset()
	setTheme(theme.Builtin[0])
	defer func() {
		SetThemeSource(nil)
		theme.Reset()
		setTheme(theme.Builtin[0])
	}()

	calls := 0
	SetThemeSource(func() {
		calls++
		theme.Register(theme.Theme{Name: "probe", Extends: "starlight", Accent: "#123456"})
	})

	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{w: 110, h: 30, states: demoStates(now), fetchedAt: now}
	next, _ := m.Update(press("t"))
	m = next.(Model)

	if calls != 1 {
		t.Errorf("the picker should reload once, got %d", calls)
	}
	if !theme.Exists("probe") {
		t.Error("a palette added while running never reached the registry")
	}
	if m.mode != modeThemes {
		t.Errorf("mode = %d, want the picker", m.mode)
	}
}

func TestBorderFollowsThePaletteUntilTheConfigSaysOtherwise(t *testing.T) {
	theme.Reset()
	defer func() {
		SetBorder("")
		setTheme(theme.Builtin[0])
	}()

	SetBorder("auto")
	setTheme(theme.ByName("tokyonight"))
	if currentBorder != bordersHeavy {
		t.Errorf("tokyonight should bring the heavy frame, got %+v", currentBorder)
	}

	setTheme(theme.ByName("starlight"))
	if currentBorder != bordersRounded {
		t.Errorf("starlight should bring rounded borders, got %+v", currentBorder)
	}

	// An explicit config value wins over the palette.
	SetBorder("ascii")
	setTheme(theme.ByName("tokyonight"))
	if currentBorder != bordersASCII {
		t.Errorf("an explicit ascii border should survive a theme change, got %+v", currentBorder)
	}
}

func TestOverlaysSitOnAShadow(t *testing.T) {
	theme.Reset()
	setTheme(theme.Builtin[0])
	defer setTheme(theme.Builtin[0])

	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{w: 110, h: 30, states: demoStates(now), fetchedAt: now, toast: "palette · nord · saved"}

	toast := m.toastBox()
	if len(toast) != 2 {
		t.Fatalf("a toast with a shadow should be two rows, got %d", len(toast))
	}
	if visibleWidth(toast[1]) != visibleWidth(toast[0])+1 {
		t.Errorf("the shadow row should be one cell wider: %d vs %d",
			visibleWidth(toast[1]), visibleWidth(toast[0]))
	}

	box := m.themeBox()
	if len(box) < 3 {
		t.Fatalf("the picker box is too small: %d rows", len(box))
	}
	last := box[len(box)-1]
	if visibleWidth(last) != visibleWidth(box[0])+1 {
		t.Errorf("the bottom shadow should be one cell wider: %d vs %d",
			visibleWidth(last), visibleWidth(box[0]))
	}
}
